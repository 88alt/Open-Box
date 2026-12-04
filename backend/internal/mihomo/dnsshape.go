package mihomo

import (
	"context"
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
	dns, _ := cfg["dns"].(map[string]any)
	if dns == nil {
		return nil, errors.New("mihomo 配置里没有 dns 段")
	}
	outbounds := shapeOutbounds(cfg)
	proxyOutbound := proxyOutboundOf(outbounds)

	servers := []any{}
	seen := map[string]bool{}
	addServer := func(raw string) string {
		s := parseDNSURL(raw, proxyOutbound)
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
	for k := range policy {
		keys = append(keys, k)
	}
	// mihomo 是按最长匹配取策略的;map 丢了原顺序,这里按「精确 → 规则集 → 长后缀」排,
	// 让翻出来的 rules 仍能得到同样的命中结果。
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

	rules := []any{}
	// FakeIP:rule 模式下,MATCH / 名单里标 fake-ip 的域名先拿占位地址;A 查询拿到 fakeIpRule
	// 后 dnsdecide 继续往下找真解析器,和内核的行为一致。集合模式不猜,直接跳过。
	if mode, _ := dns["fake-ip-filter-mode"].(string); mode == "rule" || (mode == "" && dns["enhanced-mode"] == "fake-ip") {
		filter, _ := dns["fake-ip-filter"].([]any)
		if len(filter) > 0 {
			seen["dns-fakeip"] = true
			servers = append(servers, map[string]any{"tag": "dns-fakeip", "type": "fakeip"})
		}
		for _, raw := range filter {
			s, ok := raw.(string)
			if !ok {
				continue
			}
			cond, action := fakeIPFilterRule(s)
			if cond == nil || action != "fake-ip" {
				continue
			}
			cond["server"] = "dns-fakeip"
			rules = append(rules, cond)
		}
	}

	for _, key := range keys {
		cond := dnsPolicyCond(key)
		if cond == nil {
			continue
		}
		tag := ""
		reject := false
		for _, raw := range dnsURLValues(policy[key]) {
			s := parseDNSURL(raw, proxyOutbound)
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
			continue
		}
		rules = append(rules, cond)
	}

	if len(servers) == 0 {
		return nil, errors.New("mihomo 配置里没有可用的 DNS 上游")
	}
	shape := map[string]any{
		"dns":       map[string]any{"rules": rules, "servers": servers},
		"outbounds": outbounds,
		"route":     map[string]any{"rule_set": providerSets(ctx, cfg, home, decode)},
	}
	if final != "" {
		shape["dns"].(map[string]any)["final"] = final
	}
	return shape, nil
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

func parseDNSURL(raw string, proxyOutbound string) parsedDNSURL {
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
	port, _ := strconv.Atoi(u.Port())
	if scheme == "system" || scheme == "dhcp" || scheme == "local" {
		scheme = "udp"
	}
	srv := map[string]any{"tag": tag, "type": scheme, "server": u.Hostname(), "server_port": port}
	if tag == "dns-proxy" && proxyOutbound != "" {
		srv["detour"] = proxyOutbound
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
