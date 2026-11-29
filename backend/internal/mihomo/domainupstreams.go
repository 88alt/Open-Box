package mihomo

import (
	"strings"
)

// domainUpstreamsPolicy 把档案里的「指定域名 DNS」(dns.domainUpstreams)翻译成 Mihomo 的
// nameserver-policy 条目(对齐上游 v0.1.496)。
//
// **这是 v0.1.496 修的一个真缺陷**:在此之前 mihomo 一侧完全不读 dns.domainUpstreams,
// 面板上配了「指定域名 DNS」、配置也写进档案,但 mihomo 的配置里没有对应策略,
// 于是「白名单终端的 7855 入站」和普通 7853 入站都会绕过这套策略——配了等于没配。
//
// 翻译口径:
//   - matchType=domain       → `+.example.com` 的精确写法在 Mihomo 里是裸域名 `example.com`
//   - matchType=domainSuffix → `+.example.com`(子域通配,包含自身由 Mihomo 处理)
//   - 每台上游写成 `协议://主机:端口`(复用 ServerURL,V6 地址自动加方括号)
//   - 同一台上游带 bootstrap 时不额外加参数(该字段在 nameserver 里才有意义)
//
// 返回的是要并入 policy 的 map(键是域名模式,值是 URL 或其列表);没有启用规则时返回空 map。
// 与上游一致:总开关关着就整块不生效;单条规则 enabled=false 时跳过。
func domainUpstreamsPolicy(profile map[string]any) map[string]any {
	out := map[string]any{}
	dns, _ := profile["dns"].(map[string]any)
	if dns == nil {
		return out
	}
	du, _ := dns["domainUpstreams"].(map[string]any)
	if du == nil {
		return out
	}
	if on, ok := du["enabled"].(bool); ok && !on {
		return out
	}
	rules, _ := du["rules"].([]any)
	for _, raw := range rules {
		r, _ := raw.(map[string]any)
		if r == nil {
			continue
		}
		if on, ok := r["enabled"].(bool); ok && !on {
			continue
		}
		matchType, _ := r["matchType"].(string)
		server, _ := r["server"].(string)
		server = strings.TrimSpace(server)
		if server == "" {
			continue
		}
		proto, _ := r["protocol"].(string)
		if proto == "" {
			proto = "udp"
		}
		port := 53
		switch p := r["port"].(type) {
		case float64:
			if p > 0 {
				port = int(p)
			}
		case int:
			if p > 0 {
				port = p
			}
		}
		url := ServerURL(DNSServer{Protocol: strings.ToLower(proto), Server: server, Port: port})

		for _, d := range domainListOf(r["domains"]) {
			key := mihomoDomainKey(matchType, d)
			if key == "" {
				continue
			}
			// 先到先得:同一个域名被多条规则覆盖时,按规则顺序取第一条(与面板列表顺序一致)
			if _, exists := out[key]; !exists {
				out[key] = url
			}
		}
	}
	return out
}

// domainListOf 把规则里的 domains 读成规范化域名列表。
func domainListOf(v any) []string {
	raw, _ := v.([]any)
	out := make([]string, 0, len(raw))
	for _, x := range raw {
		s, ok := x.(string)
		if !ok {
			continue
		}
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.TrimSuffix(s, ".")
		s = strings.TrimPrefix(s, "*.")
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// mihomoDomainKey 把 (matchType, domain) 翻成 Mihomo nameserver-policy 的域名模式。
// 精确匹配写裸域名;后缀匹配写 `+.domain`(Mihomo 的通配写法)。
func mihomoDomainKey(matchType, domain string) string {
	switch matchType {
	case "domain":
		return domain
	case "domainSuffix":
		return "+." + domain
	default:
		return ""
	}
}

// mergedPolicy 把 domainUpstreams 的条目并入已有的 policy,并返回被解析成字符串列表的最终形态。
// 冲突处理:已有键(站点集策略)优先保留,domainUpstreams 只补空缺——避免上游规则被自研项覆盖。
func mergedPolicy(policy *OrderedMap, profile map[string]any) *OrderedMap {
	extra := domainUpstreamsPolicy(profile)
	if len(extra) == 0 {
		return policy
	}
	for k, v := range extra {
		if _, exists := policy.Get(k); exists {
			continue
		}
		policy.Set(k, v)
	}
	return policy
}
