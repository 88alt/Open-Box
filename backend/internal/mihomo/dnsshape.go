package mihomo

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// DNSShape 把 mihomo.yaml 的 DNS 段翻成 DNS 推算(dnsdecide)认的 sing-box 形状。
//
// 只翻译「这个域名问哪台解析器」这一层,不改 mihomo 配置本身。mihomo 的 nameserver-policy 是
// DNS 规则的权威来源;这里把它拆成 dns.rules,把里面的 URL 拆成 dns.servers,并把规则集登记进
// route.rule_set(traffic 的 RouteShape 也用同一套登记,保证两个推算看到的是同一份集合)。
//
// 判断不了的一律不猜:没有 DNS 段 / 没有可用上游时返回 error,由接口把原因写进 dns.error;
// 规则集解不开时照常登记,推算层会把它记成前提,而不是当成没命中。
func DNSShape(ctx context.Context, cfg map[string]any, home string, decode RulesetDecoder) (map[string]any, error) {
	return DNSShapeWithOrder(ctx, cfg, home, decode, nil)
}

// DNSShapeWithOrder 同 DNSShape,另外按 policyKeys 给出的顺序排 nameserver-policy 的条目。
//
// 口径对齐上游 v0.1.511(2026-12-11 在 .5 真机上逐条核过):
//   - ruleIndex 是 nameserver-policy 里的下标(按配置文件里的先后,不重排):.5 上 geosite-google 是 81、
//     geosite-cn 是 87、ob-dns-7b70fdeb57a1ec7f 是 16,和 mihomo.yaml 里这三项的位置一模一样;
//   - 命中时带 ruleKey(那一项的键原文,如 "rule-set:geosite-cn"、".google.cn");
//   - fakeIpRule 是 fake-ip-filter 里的下标(同样是文件里的位置),只在 fake-ip-filter 判成 fake-ip 时给;
//   - server 不带 detour(`#RULES` 表示「按分流规则走」,上游给的是空串),port 是 null。
//
// policyKeys 为空时退回按「精确 → 规则集 → 长后缀」排(旧行为,只给读不到原文顺序时用)。
func DNSShapeWithOrder(ctx context.Context, cfg map[string]any, home string, decode RulesetDecoder, policyKeys []string) (map[string]any, error) {
	dns, _ := cfg["dns"].(map[string]any)
	if dns == nil {
		return nil, errors.New("mihomo 配置里没有 dns 段")
	}
	outbounds := shapeOutbounds(cfg)

	servers := []any{}
	seen := map[string]bool{}
	addServer := func(raw string) string {
		s := parseDNSURL(raw)
		if s.Tag == "" || seen[s.Tag] {
			return s.Tag
		}
		seen[s.Tag] = true
		servers = append(servers, s.Server)
		return s.Tag
	}

	// 兜底服务器(nameserver):mihomo 把这一组当竞速 / 备份,推算层只要知道最终走哪一侧。
	final := ""
	if list, _ := dns["nameserver"].([]any); len(list) > 0 {
		if s, ok := list[0].(string); ok {
			final = addServer(s)
		}
	}
	// 策略里的 URL 也要登记:命中后 dnsdecide 按 tag 找服务器。
	policy, _ := dns["nameserver-policy"].(map[string]any)
	keys := make([]string, 0, len(policy))
	if len(policyKeys) > 0 {
		// 按配置文件里的先后(上游的 ruleIndex 就是这个下标);map 里多出来的键(理论上没有)补在后面
		inPolicy := map[string]bool{}
		for _, k := range policyKeys {
			if _, ok := policy[k]; ok && !inPolicy[k] {
				keys = append(keys, k)
				inPolicy[k] = true
			}
		}
		for k := range policy {
			if !inPolicy[k] {
				keys = append(keys, k)
			}
		}
	} else {
		for k := range policy {
			keys = append(keys, k)
		}
		// 读不到原文顺序时退回旧行为:mihomo 按最长匹配取策略,这里按「精确 → 规则集 → 长后缀」排
		sort.Slice(keys, func(i, j int) bool {
			ri, rj := dnsKeyRank(keys[i]), dnsKeyRank(keys[j])
			if ri != rj {
				return ri < rj
			}
			if len(keys[i]) != len(keys[j]) {
				return len(keys[i]) > len(keys[j])
			}
			return keys[i] < keys[j]
		})
	}

	// fake-ip-filter:单独成表(dns.fakeip_rules),下标就是它在 filter 里的位置——上游的 fakeIpRule
	// 给的就是这个下标(2026-12-11 真机:geosite-google 是 81、ob-dns-7b70fdeb57a1ec7f 是 16,
	// 和 mihomo.yaml 里这两项的位置一致)。认不出的条目不能丢:丢了下标就全错位,给一条永不命中的占位规则。
	fakeIPRules := []any{}
	if filter, _ := dns["fake-ip-filter"].([]any); len(filter) > 0 {
		for _, raw := range filter {
			s, ok := raw.(string)
			if !ok {
				fakeIPRules = append(fakeIPRules, neverMatchCond(""))
				continue
			}
			cond, action := fakeIPFilterRule(s)
			if cond == nil {
				fakeIPRules = append(fakeIPRules, neverMatchCond(action))
				continue
			}
			cond["action"] = action
			fakeIPRules = append(fakeIPRules, cond)
		}
	}

	rules := []any{}
	for _, key := range keys {
		cond := dnsPolicyCond(key)
		if cond == nil {
			// 认不出的键同样占位:ruleIndex 要和上游一样指向 nameserver-policy 里的位置
			rules = append(rules, neverMatchCond(key))
			continue
		}
		cond["ruleKey"] = key
		tag := ""
		reject := false
		for _, raw := range dnsURLValues(policy[key]) {
			s := parseDNSURL(raw)
			if s.Reject {
				reject = true
				continue
			}
			id := addServer(raw)
			if tag == "" {
				tag = id
			}
		}
		if reject {
			cond["action"] = "reject"
		} else if tag != "" {
			cond["server"] = tag
		} else {
			rules = append(rules, neverMatchCond(key))
			continue
		}
		rules = append(rules, cond)
	}

	if len(servers) == 0 {
		return nil, errors.New("mihomo 配置里没有可用的 DNS 上游")
	}
	shape := map[string]any{
		"dns":       map[string]any{"rules": rules, "fakeip_rules": fakeIPRules, "servers": servers},
		"outbounds": outbounds,
		"route":     map[string]any{"rule_set": providerSets(ctx, cfg, home, decode)},
	}
	if final != "" {
		shape["dns"].(map[string]any)["final"] = final
	}
	return shape, nil
}

// neverMatchCond 给认不出的 nameserver-policy / fake-ip-filter 条目占位:条件永远不成立,
// 但下标还在(上游的 ruleIndex / fakeIpRule 指的是配置里的位置,少一条后面的全错位)。
func neverMatchCond(ruleKey string) map[string]any {
	cond := map[string]any{"domain_keyword": []any{"\x00"}}
	if ruleKey != "" {
		cond["ruleKey"] = ruleKey
	}
	return cond
}

// DNSPolicyKeyOrder 从 mihomo.yaml 原文里取 dns.nameserver-policy 的键顺序(文件里的先后)。
// 两种写法都认:自研写的缩进式 YAML,和上游面板写的单行 JSON。取不到就返回 nil(调用方退回排序)。
func DNSPolicyKeyOrder(raw []byte) []string {
	text := strings.TrimPrefix(string(raw), "\ufeff")
	if t := strings.TrimSpace(text); strings.HasPrefix(t, "{") {
		return jsonNameserverPolicyKeys(t)
	}
	var keys []string
	indent := -1
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		cur := len(l) - len(strings.TrimLeft(l, " "))
		if indent < 0 {
			if t == "nameserver-policy:" {
				indent = cur
			}
			continue
		}
		if cur <= indent {
			break
		}
		if strings.HasPrefix(t, "- ") {
			continue // 竞速 / 备份列表里的 URL
		}
		// 键里的冒号不切开(rule-set:ob-dns-xxx):分隔符是第一个「: 」或行尾的「:」
		idx := strings.Index(t, ": ")
		if idx < 0 {
			if !strings.HasSuffix(t, ":") {
				continue
			}
			idx = len(t) - 1
		}
		key := strings.Trim(strings.TrimSpace(t[:idx]), `"'`)
		if key != "" {
			keys = append(keys, key)
		}
	}
	return keys
}

// jsonNameserverPolicyKeys 在单行 JSON 的 mihomo 配置里按原文顺序取 dns.nameserver-policy 的键。
func jsonNameserverPolicyKeys(raw string) []string {
	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil
	}
	for dec.More() { // 顶层:dns
		kt, err := dec.Token()
		if err != nil {
			return nil
		}
		key, _ := kt.(string)
		if key != "dns" {
			if skipJSONValue(dec) != nil {
				return nil
			}
			continue
		}
		t2, err := dec.Token()
		if err != nil || t2 != json.Delim('{') {
			return nil
		}
		for dec.More() { // dns 段:nameserver-policy
			k2, err := dec.Token()
			if err != nil {
				return nil
			}
			name, _ := k2.(string)
			if name != "nameserver-policy" {
				if skipJSONValue(dec) != nil {
					return nil
				}
				continue
			}
			t3, err := dec.Token()
			if err != nil || t3 != json.Delim('{') {
				return nil
			}
			var keys []string
			for dec.More() {
				k3, err := dec.Token()
				if err != nil {
					return nil
				}
				n3, _ := k3.(string)
				keys = append(keys, n3)
				if skipJSONValue(dec) != nil {
					return nil
				}
			}
			return keys
		}
		return nil
	}
	return nil
}

// skipJSONValue 跳过一个完整的 JSON 值(对象 / 数组 / 标量)。
func skipJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok || (d != '{' && d != '[') {
		return nil
	}
	depth := 1
	for depth > 0 {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		if dd, ok := t.(json.Delim); ok {
			switch dd {
			case '{', '[':
				depth++
			case '}', ']':
				depth--
			}
		}
	}
	return nil
}

// dnsURLValues 取策略项:可以是单个 URL 字符串,也可以是一组竞速 / 备份 URL。
func dnsURLValues(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			if s, ok := e.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

type parsedDNSURL struct {
	Tag    string
	Reject bool
	Server map[string]any
}

func parseDNSURL(raw string) parsedDNSURL {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return parsedDNSURL{}
	}
	u, err := url.Parse(raw)
	if err != nil {
		return parsedDNSURL{}
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "rcode" {
		return parsedDNSURL{Tag: "dns-reject", Reject: true}
	}
	tag := "dns-direct"
	opts := u.Fragment
	switch {
	case strings.HasPrefix(raw, "udp://127.0.0.1:7854") || strings.HasPrefix(raw, "tcp://127.0.0.1:7854"):
		tag = "dns-rewrite"
	case scheme == "system" || scheme == "dhcp" || scheme == "local":
		tag = "dns-local"
	case strings.Contains(opts, "RULES"):
		tag = "dns-proxy"
	}
	if scheme == "system" || scheme == "dhcp" || scheme == "local" {
		scheme = "udp"
	}
	// 不写 detour:`#RULES` 的意思是「按分流规则走」,没有固定的 detour;上游 v0.1.511 在 mihomo 下给的
	// server 就是 detour 空串(2026-12-11 真机核过)。以前这里把 `#RULES` 翻成兜底组「其他」当 detour,
	// 于是推算层多出了 runtimeChain / stale,解析结果也被标成「命中内核缓存」——上游都没有。
	// port 也只在重写服务上给(上游给它 7854,给上游 DNS 的是 null)。
	srv := map[string]any{"tag": tag, "type": scheme, "server": u.Hostname()}
	if tag == "dns-rewrite" {
		if port, err := strconv.Atoi(u.Port()); err == nil {
			srv["server_port"] = port
		}
	}
	return parsedDNSURL{Tag: tag, Server: srv}
}

// proxyOutboundOf 找一条能当 DNS 代理 detour 的出站:core 的兜底组「其他」优先,
// 其次是第一个 selector / url-test 组;找不到就不写 detour,推算层据实说「不知道走不走代理」。
func proxyOutboundOf(outbounds []any) string {
	for _, e := range outbounds {
		m, _ := e.(map[string]any)
		tag, _ := m["tag"].(string)
		if tag == "其他" {
			return tag
		}
	}
	for _, e := range outbounds {
		m, _ := e.(map[string]any)
		tag, _ := m["tag"].(string)
		typ, _ := m["type"].(string)
		if tag == "" || tag == "DIRECT" || tag == "REJECT" {
			continue
		}
		switch strings.ToLower(typ) {
		case "selector", "urltest", "loadbalance":
			return tag
		}
	}
	return ""
}

func shapeOutbounds(cfg map[string]any) []any {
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
	return outbounds
}

func dnsKeyRank(key string) int {
	switch {
	case strings.HasPrefix(key, "rule-set:"):
		return 1
	case strings.HasPrefix(key, "+.") || strings.HasPrefix(key, "."):
		return 2
	default:
		return 0
	}
}

func dnsPolicyCond(key string) map[string]any {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	if rest, ok := strings.CutPrefix(key, "rule-set:"); ok && rest != "" {
		return map[string]any{"rule_set": []any{rest}}
	}
	if rest, ok := strings.CutPrefix(key, "geosite:"); ok && rest != "" {
		return map[string]any{"rule_set": []any{"geosite-" + rest}}
	}
	if rest, ok := strings.CutPrefix(key, "+."); ok && rest != "" {
		return map[string]any{"domain_suffix": []any{rest}}
	}
	if strings.HasPrefix(key, ".") && len(key) > 1 {
		return map[string]any{"domain_suffix": []any{key[1:]}}
	}
	if strings.HasPrefix(key, "domain:") {
		key = strings.TrimPrefix(key, "domain:")
	}
	if key == "" {
		return nil
	}
	return map[string]any{"domain": []any{key}}
}

// fakeIPFilterRule 翻一条 mihomo fake-ip-filter 规则,只取域名类条件;动作由调用方判断。
func fakeIPFilterRule(line string) (map[string]any, string) {
	parts := splitTop(line)
	if len(parts) < 2 {
		return nil, ""
	}
	typ := strings.ToUpper(strings.TrimSpace(parts[0]))
	action := strings.ToLower(strings.TrimSpace(parts[len(parts)-1]))
	if typ == "MATCH" {
		return map[string]any{}, action
	}
	val := strings.TrimSpace(parts[1])
	switch typ {
	case "DOMAIN":
		return map[string]any{"domain": []any{val}}, action
	case "DOMAIN-SUFFIX":
		return map[string]any{"domain_suffix": []any{val}}, action
	case "DOMAIN-KEYWORD":
		return map[string]any{"domain_keyword": []any{val}}, action
	case "DOMAIN-REGEX":
		return map[string]any{"domain_regex": []any{val}}, action
	case "RULE-SET":
		return map[string]any{"rule_set": []any{val}}, action
	}
	return nil, ""
}

// isFakeIPAddr 给调用方判断解析结果是不是 mihomo 默认占位段(198.18.0.0/15)。
func isFakeIPAddr(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && netip.MustParsePrefix("198.18.0.0/15").Contains(a.Unmap())
}
