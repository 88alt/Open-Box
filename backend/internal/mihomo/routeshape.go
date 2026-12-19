package mihomo

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
)

// 把已部署的 mihomo.yaml 翻译成路由推算(routedecide / dnsdecide 规则集)认的形状:sing-box 配置里的
// outbounds / route.rules / route.rule_set / route.final。只翻译「去哪个出站」这一层,DNS 段不翻译。
//
// 原则:翻译不了的条件不猜。mihomo 规则里推算层表达不了的类型(PROCESS-NAME / SUB-RULE …),
// 翻成一条引用「不存在的规则集」的条件:推算时会停在这条规则上、报「没能检查」,而不是当成没命中悄悄往下走。
// 二进制的 mrs 规则集接了解码器就解码后登记;没接或解不开,同样不登记,不猜。
// GEOIP / GEOSITE 翻成随包规则库里的 geoip-<分类> / geosite-<分类>(与 sing-box 内核同一套语义),
// 这些集合由 RouteShapeWithSets 从规则库补登记;补不到时不登记,推算会明确说缺哪个集合。

// RulesetDecoder 把二进制 rule-provider 载荷解成文本名单。format 目前只有 "mrs"(mihomo 的 .mrs);
// 返回 nil 表示没有接入解码器,这类 provider 不登记、推算时报「配置里没有规则集」而不猜。
// 由调用方注入,避免 mihomo 包反过来依赖 rulelist / 内核路径。
type RulesetDecoder func(ctx context.Context, format string, body []byte) ([]byte, error)

// RouteShape 翻译一份已解析的 mihomo 配置。home 是 mihomo 的 -d 目录(provider 的相对路径以它为基准)。
func RouteShape(cfg map[string]any, home string) (map[string]any, error) {
	return RouteShapeWithDecoder(context.Background(), cfg, home, nil)
}

// RouteShapeWithDecoder 与 RouteShape 一样,额外接一个 .mrs 解码器。
func RouteShapeWithDecoder(ctx context.Context, cfg map[string]any, home string, decode RulesetDecoder) (map[string]any, error) {
	rules, _ := cfg["rules"].([]any)
	if rules == nil {
		return nil, errors.New("mihomo 配置里没有 rules")
	}
	outbounds := []any{
		map[string]any{"type": "direct", "tag": "DIRECT"},
		map[string]any{"type": "block", "tag": "REJECT"},
	}
	for _, key := range []string{"proxies", "proxy-groups"} {
		list, _ := cfg[key].([]any)
		for _, e := range list {
			m, _ := e.(map[string]any)
			name, _ := m["name"].(string)
			if name == "" {
				continue
			}
			typ, _ := m["type"].(string)
			outbounds = append(outbounds, map[string]any{"type": outboundType(key, typ), "tag": name})
		}
	}

	var out []any
	final := ""
	for _, r := range rules {
		s, _ := r.(string)
		if strings.TrimSpace(s) == "" {
			continue
		}
		rule, isFinal, target := translateRule(s)
		if isFinal {
			final = target
			break // MATCH 之后的规则 mihomo 也不会再看
		}
		out = append(out, rule)
	}

	sets := providerSets(ctx, cfg, home, decode)
	route := map[string]any{"rules": out, "rule_set": sets}
	if final != "" {
		route["final"] = final
	}
	shape := map[string]any{"outbounds": outbounds, "route": route}
	if in := tunShape(cfg, sets); in != nil {
		shape["inbounds"] = []any{in}
	}
	return shape, nil
}

// FilledSetKey 标记入口旁路用的规则集确实装着网段(不是空占位),给 penetration 的入口层判断用。
const FilledSetKey = "openbox_filled"

// tunShape 把 mihomo 的 tun.route-exclude-address-set(入口直接放行、不进内核的网段)翻成 sing-box tun 入站的
// route_exclude_address_set;只列读得出内容的集合,并在登记上打 FilledSetKey。没有可列的返回 nil。
func tunShape(cfg map[string]any, sets []any) map[string]any {
	tun, _ := cfg["tun"].(map[string]any)
	list, _ := tun["route-exclude-address-set"].([]any)
	var names []any
	for _, e := range list {
		name, _ := e.(string)
		for _, s := range sets {
			m, _ := s.(map[string]any)
			if m == nil || m["tag"] != name {
				continue
			}
			if rules, _ := m["rules"].([]any); len(rules) > 0 {
				m[FilledSetKey] = true
				names = append(names, name)
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	return map[string]any{"type": "tun", "route_exclude_address_set": names}
}

// GeoSetResolver 按规则集名(geoip-cn / geosite-private)取规则集源码规则;返回空表示规则库里没有这个分类。
// GEOIP / GEOSITE 规则引用的分类在推算层要靠随包规则库判断,由调用方注入,
// 避免 mihomo 包反过来依赖规则库与内核路径。
type GeoSetResolver func(ctx context.Context, tag string) []any

// RouteShapeWithSets 在 RouteShapeWithDecoder 的基础上,把规则里引用、但配置没登记的 geoip-* / geosite-*
// 从规则库补登记成 inline 规则集。补不到的仍不登记,推算会明确报「配置里没有规则集 <名字>」。
func RouteShapeWithSets(ctx context.Context, cfg map[string]any, home string, decode RulesetDecoder, geo GeoSetResolver) (map[string]any, error) {
	shape, err := RouteShapeWithDecoder(ctx, cfg, home, decode)
	if err != nil || geo == nil {
		return shape, err
	}
	route, _ := shape["route"].(map[string]any)
	if route == nil {
		return shape, nil
	}
	sets, _ := route["rule_set"].([]any)
	have := make(map[string]bool, len(sets))
	for _, s := range sets {
		if m, ok := s.(map[string]any); ok {
			if tag, _ := m["tag"].(string); tag != "" {
				have[tag] = true
			}
		}
	}
	// 只补随包规则库的分类名;用户规则集链接(list-*)仍在 provider 里,不在这里补。
	seen := map[string]bool{}
	var missing []string
	rules, _ := route["rules"].([]any)
	collectRuleSets(rules, func(tag string) {
		if have[tag] || seen[tag] || !librarySet(tag) {
			return
		}
		seen[tag] = true
		missing = append(missing, tag)
	})
	for _, tag := range missing {
		rs := geo(ctx, tag)
		if len(rs) == 0 {
			// 规则库没有这个分类时,几个内核内建的分类仍然能算:它们不需要数据文件,
			// 语义是固定的(mihomo 的 GEOIP,private / GEOSITE,private 就是内建的)。
			rs = nativeSet(tag)
		}
		if len(rs) > 0 {
			sets = append(sets, map[string]any{"tag": tag, "type": "inline", "rules": rs})
		}
	}
	route["rule_set"] = sets
	return shape, nil
}

// collectRuleSets 递归收集规则(含 logical 的子规则)里引用的规则集名。
func collectRuleSets(rules []any, fn func(string)) {
	for _, r := range rules {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		if list, ok := m["rule_set"].([]any); ok {
			for _, e := range list {
				if s, ok := e.(string); ok && s != "" {
					fn(s)
				}
			}
		}
		if subs, ok := m["rules"].([]any); ok {
			collectRuleSets(subs, fn)
		}
	}
}

// librarySet 判断是不是随包规则库的分类名(geoip-* / geosite-*),避免去补不存在的名字。
func librarySet(tag string) bool {
	return strings.HasPrefix(tag, "geoip-") || strings.HasPrefix(tag, "geosite-")
}

// nativeSet 是内核内建、不依赖任何数据文件的分类。
//
// mihomo 的 `GEOIP,private` 读的是它自己 geoip.dat 里内建的「私有地址」段,`GEOSITE,private`
// 同理是内建的本地域名段;随包规则库(<geo-dir>/*.srs)是按公开分类编译的,不一定有同名文件。
// 真机上第一版补丁就卡在这里:报「配置里没有规则集 geoip-private」——那不是配置缺规则集,
// 而是这两类本来就不该去查规则库。这里按语义直接给出等价条件,和内核行为一致:
//
//	GEOIP,private  → ip_is_private(RFC1918 / 回环 / 链路本地),不需要名单
//	GEOSITE,private→ 本地域名后缀
func nativeSet(tag string) []any {
	switch tag {
	case "geoip-private", "geoip-lan":
		return []any{map[string]any{"ip_is_private": true}}
	case "geosite-private":
		return []any{map[string]any{"domain_suffix": []any{
			"local", "localhost", "localdomain", "lan", "home.arpa", "internal", "intranet", "corp",
		}}}
	}
	return nil
}

func outboundType(key, typ string) string {
	if key == "proxy-groups" {
		switch typ {
		case "url-test", "fallback", "load-balance":
			return "urltest"
		}
		return "selector"
	}
	return typ
}

// translateRule 翻一条 mihomo 规则字符串。MATCH 返回 isFinal=true 与它的目标。
func translateRule(s string) (rule map[string]any, isFinal bool, target string) {
	parts := splitTop(s)
	if len(parts) == 0 {
		return unsupported("空规则"), false, ""
	}
	typ := strings.ToUpper(strings.TrimSpace(parts[0]))
	if typ == "MATCH" {
		if len(parts) < 2 {
			return nil, true, ""
		}
		return nil, true, strings.TrimSpace(parts[1])
	}
	var cond map[string]any
	switch typ {
	case "AND", "OR", "NOT":
		if len(parts) < 3 {
			return unsupported(typ), false, ""
		}
		cond = logicalCond(typ, parts[1])
		if typ == "AND" {
			cond = flattenAnd(cond)
		}
		target = strings.TrimSpace(parts[2])
	default:
		if len(parts) < 3 {
			return unsupported(typ), false, ""
		}
		val := strings.TrimSpace(parts[1])
		target = strings.TrimSpace(parts[2])
		cond = simpleCond(typ, val)
		markNoResolve(cond, parts[3:])
	}
	if strings.HasPrefix(strings.ToUpper(target), "REJECT") {
		cond["action"] = "reject"
	} else {
		cond["outbound"] = target
	}
	return cond, false, target
}

func logicalCond(op, group string) map[string]any {
	group = strings.TrimSpace(group)
	inner := group
	if strings.HasPrefix(group, "(") && strings.HasSuffix(group, ")") {
		inner = group[1 : len(group)-1]
	}
	var subs []any
	for _, g := range splitTop(inner) {
		g = strings.TrimSpace(g)
		if !(strings.HasPrefix(g, "(") && strings.HasSuffix(g, ")")) {
			return unsupported(op)
		}
		body := g[1 : len(g)-1]
		parts := splitTop(body)
		if len(parts) == 0 {
			return unsupported(op)
		}
		t := strings.ToUpper(strings.TrimSpace(parts[0]))
		switch t {
		case "AND", "OR", "NOT":
			if len(parts) < 2 {
				return unsupported(op)
			}
			subs = append(subs, logicalCond(t, parts[1]))
		default:
			if len(parts) < 2 {
				return unsupported(t)
			}
			c := simpleCond(t, strings.TrimSpace(parts[1]))
			markNoResolve(c, parts[2:])
			subs = append(subs, c)
		}
	}
	switch op {
	case "OR":
		return map[string]any{"type": "logical", "mode": "or", "rules": subs}
	case "NOT":
		return map[string]any{"type": "logical", "mode": "and", "rules": subs, "invert": true}
	}
	return map[string]any{"type": "logical", "mode": "and", "rules": subs}
}

// markNoResolve 把规则尾部的 no-resolve 记进条件里(见 routedecide.NoResolveKey)。
func markNoResolve(cond map[string]any, params []string) {
	for _, p := range params {
		if strings.EqualFold(strings.TrimSpace(p), "no-resolve") {
			cond[routedecide.NoResolveKey] = true
		}
	}
}

// flattenAnd 把「几个互不重叠的简单条件相与」写成一条普通规则(sing-box 同一条规则里不同条件本来就是「且」):
// 界面按规则顶层的 port / network / rule_set 说明这条规则看什么,套在 logical 里会显示成空白。
// 有子逻辑、取反、条件重名、两种域名条件(在一条规则里会变成「或」)、或两个以上的目的条件
// (domain 组 / ip_cidr / ip_is_private / rule_set:推算层按「或」算,压平就把「且」改成了「或」)时保持原样。
func flattenAnd(cond map[string]any) map[string]any {
	subs, _ := cond["rules"].([]any)
	if cond["type"] != "logical" || cond["mode"] != "and" || cond["invert"] == true || len(subs) == 0 {
		return cond
	}
	out := map[string]any{}
	domains := 0
	dests := 0
	for _, s := range subs {
		m, _ := s.(map[string]any)
		if m == nil || m["type"] == "logical" {
			return cond
		}
		dest := false
		for k := range m {
			switch k {
			case "domain", "domain_suffix", "domain_keyword", "domain_regex", "ip_cidr", "ip_is_private", "rule_set":
				dest = true
			}
		}
		if dest {
			dests++
		}
		for k, v := range m {
			if k == routedecide.NoResolveKey {
				out[k] = v
				continue
			}
			if strings.HasPrefix(k, "domain") {
				domains++
			}
			if _, dup := out[k]; dup {
				return cond
			}
			out[k] = v
		}
	}
	if domains > 1 || dests > 1 {
		return cond
	}
	return out
}

var wildcardChars = regexp.MustCompile(`[.+?^${}()|\[\]\\]`)

func simpleCond(typ, val string) map[string]any {
	switch typ {
	case "DOMAIN":
		return map[string]any{"domain": []any{val}}
	case "DOMAIN-SUFFIX":
		return map[string]any{"domain_suffix": []any{val}}
	case "DOMAIN-KEYWORD":
		return map[string]any{"domain_keyword": []any{val}}
	case "DOMAIN-REGEX":
		return map[string]any{"domain_regex": []any{val}}
	case "DOMAIN-WILDCARD":
		return map[string]any{"domain_regex": []any{wildcardRegex(val)}}
	case "IP-CIDR", "IP-CIDR6":
		return map[string]any{"ip_cidr": []any{val}}
	case "SRC-IP-CIDR":
		return map[string]any{"source_ip_cidr": []any{val}}
	case "NETWORK":
		return map[string]any{"network": []any{strings.ToLower(val)}}
	case "DST-PORT":
		return portCond("port", "port_range", val)
	case "SRC-PORT":
		return portCond("source_port", "source_port_range", val)
	case "RULE-SET":
		return map[string]any{"rule_set": []any{val}}
	case "GEOIP":
		// mihomo 的 GEOIP,CN / GEOIP,private 读它自己的 geoip 库;推算层用随包规则库里的
		// geoip-cn / geoip-private 判断,集合由 RouteShapeWithSets 补登记。
		return map[string]any{"rule_set": []any{"geoip-" + strings.ToLower(val)}}
	case "GEOSITE":
		return map[string]any{"rule_set": []any{"geosite-" + strings.ToLower(val)}}
	case "IN-NAME", "IN-PORT", "IN-TYPE", "IN-USER":
		return map[string]any{"inbound": []any{val}} // 描述连接来历:推算层按「不命中」处理
	}
	return unsupported(typ)
}

func portCond(single, ranged, val string) map[string]any {
	if i := strings.Index(val, "-"); i > 0 {
		return map[string]any{ranged: []any{val[:i] + ":" + val[i+1:]}}
	}
	if n, err := strconv.Atoi(val); err == nil {
		return map[string]any{single: []any{float64(n)}}
	}
	return unsupported("端口 " + val)
}

func wildcardRegex(w string) string {
	esc := wildcardChars.ReplaceAllStringFunc(strings.ToLower(w), func(c string) string { return `\` + c })
	esc = strings.ReplaceAll(esc, `*`, `[^.]+`)
	return "^" + esc + "$"
}

// unsupported 翻成一条引用不存在规则集的条件,让推算停在这里并说明原因。
func unsupported(what string) map[string]any {
	return map[string]any{"rule_set": []any{"mihomo 规则类型 " + what + " 还不能推算"}}
}

// splitTop 按顶层逗号拆(括号里的逗号不拆)。
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// ---- rule-providers ----

type setKey struct {
	path   string
	size   int64
	mod    int64
	format string
}

var (
	setCacheMu sync.Mutex
	setCache   = map[setKey][]any{}
)

// 单个规则集文件的大小上限;超过就不登记(推算时报「没有规则集」),不去读半个文件。
const maxProviderFile = 32 << 20

func providerSets(ctx context.Context, cfg map[string]any, home string, decode RulesetDecoder) []any {
	providers, _ := cfg["rule-providers"].(map[string]any)
	tags := make([]string, 0, len(providers))
	for tag := range providers {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	var sets []any
	for _, tag := range tags {
		p, _ := providers[tag].(map[string]any)
		typ, _ := p["type"].(string)
		behavior, _ := p["behavior"].(string)
		if typ == "inline" {
			lines := []string{}
			switch x := p["payload"].(type) {
			case []any:
				for _, it := range x {
					if s, ok := it.(string); ok {
						lines = append(lines, s)
					}
				}
			case []string:
				lines = append(lines, x...)
			}
			rules := payloadRules(strings.Join(lines, "\n"), behavior)
			sets = append(sets, map[string]any{"tag": tag, "type": "inline", "rules": rules})
			continue
		}
		path, _ := p["path"].(string)
		format, _ := p["format"].(string)
		if path == "" || (format == "mrs" && decode == nil) {
			continue
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(home, path)
		}
		rules, ok := providerRules(ctx, path, behavior, format, decode)
		if !ok {
			continue
		}
		sets = append(sets, map[string]any{"tag": tag, "type": "inline", "rules": rules})
	}
	return sets
}
func providerRules(ctx context.Context, path, behavior, format string, decode RulesetDecoder) ([]any, bool) {
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxProviderFile {
		return nil, false
	}
	key := setKey{path + "|" + behavior, fi.Size(), fi.ModTime().UnixNano(), format}
	setCacheMu.Lock()
	if r, ok := setCache[key]; ok {
		setCacheMu.Unlock()
		return r, true
	}
	setCacheMu.Unlock()
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	text := raw
	if format == "mrs" && isMRSBinary(raw) {
		if decode == nil {
			return nil, false
		}
		text, err = decode(ctx, "mrs", raw)
		if err != nil || len(text) == 0 {
			return nil, false
		}
	}
	rules := payloadRules(string(text), behavior)
	setCacheMu.Lock()
	if len(setCache) > 64 {
		setCache = map[setKey][]any{}
	}
	setCache[key] = rules
	setCacheMu.Unlock()
	return rules, true
}

// isMRSBinary 认 zstd 帧头(.mrs 的格式)。写成文本的 rule-provider 即使标了 format: mrs 也直接按文本读。
func isMRSBinary(b []byte) bool {
	return len(b) > 4 && b[0] == 0x28 && b[1] == 0xB5 && b[2] == 0x2F && b[3] == 0xFD
}

// payloadRules 把 provider 载荷(`payload:` 下一行一条,或纯文本一行一条)翻成规则集源码里的规则。
// 域名类与 IP 类分成不同的规则:推算层对「域名和 IP 混在一条里」的规则判断不了。
func payloadRules(text, behavior string) []any {
	var exact, suffix, keyword, regex, cidr []any
	var odd []any // 推算层表达不了的行:登记成带 logical 的规则,让它被标成「判断不了」
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		item := strings.TrimSpace(stripYAMLComment(line))
		if item == "" || item == "payload:" {
			continue
		}
		item = strings.TrimSpace(strings.TrimPrefix(item, "- "))
		if v, err := unquoteScalar(item); err == nil {
			if s, ok := v.(string); ok {
				item = s
			}
		}
		if item == "" {
			continue
		}
		switch behavior {
		case "ipcidr":
			cidr = append(cidr, item)
		case "classical":
			parts := splitTop(item)
			if len(parts) < 2 {
				odd = append(odd, true)
				continue
			}
			t, v := strings.ToUpper(strings.TrimSpace(parts[0])), strings.TrimSpace(parts[1])
			switch t {
			case "DOMAIN":
				exact = append(exact, v)
			case "DOMAIN-SUFFIX":
				suffix = append(suffix, v)
			case "DOMAIN-KEYWORD":
				keyword = append(keyword, v)
			case "DOMAIN-REGEX":
				regex = append(regex, v)
			case "DOMAIN-WILDCARD":
				regex = append(regex, wildcardRegex(v))
			case "IP-CIDR", "IP-CIDR6":
				cidr = append(cidr, v)
			default:
				odd = append(odd, true)
			}
		default: // domain
			switch {
			case strings.HasPrefix(item, "+."):
				suffix = append(suffix, item[2:])
			case strings.HasPrefix(item, "."):
				suffix = append(suffix, item)
			case strings.Contains(item, "*"):
				regex = append(regex, wildcardRegex(item))
			default:
				exact = append(exact, item)
			}
		}
	}
	var rules []any
	add := func(key string, vals []any) {
		if len(vals) > 0 {
			rules = append(rules, map[string]any{key: vals})
		}
	}
	add("domain", exact)
	add("domain_suffix", suffix)
	add("domain_keyword", keyword)
	add("domain_regex", regex)
	add("ip_cidr", cidr)
	if len(odd) > 0 {
		// 带 invert 的规则在 dnsdecide.compile 里一律记为「判断不了」(partial)
		rules = append(rules, map[string]any{"type": "logical", "mode": "and", "rules": []any{}, "invert": true})
	}
	return rules
}
