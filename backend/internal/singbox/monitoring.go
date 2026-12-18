package singbox

// MonitoringSnapshot 按上游 v0.1.511 config.meta.json 的 monitoring 段构造配置监控快照。
//
// 511 的 monitoring 是内核配置的裁剪视图(engine.compileMihomoGroups 产出):
//   - dns.servers:内核配置里的 DNS 服务器原样带上;
//   - outbounds:只保留节点组(直连 / 所有-自动 / 所有-手动 / 拒绝)与节点出站,
//     不含 routing.policies 编译出的策略组,也不含 dnsmasq 这类内部出站;
//     其中 selector 的 default 被去掉,节点的 domain_resolver 由对象归一为 server 名字符串;
//   - route:只有 default_domain_resolver 一项。
func MonitoringSnapshot(cfg map[string]any, groups, nodes []any) map[string]any {
	keep := make(map[string]bool, len(groups)+len(nodes))
	for _, g := range groups {
		if m, ok := g.(map[string]any); ok {
			if name, _ := m["name"].(string); name != "" {
				keep[name] = true
			}
		}
	}
	for _, n := range nodes {
		if m, ok := n.(map[string]any); ok {
			if tag, _ := m["tag"].(string); tag != "" {
				keep[tag] = true
			}
		}
	}
	outbounds := []any{}
	if raw, ok := cfg["outbounds"].([]any); ok {
		for _, o := range raw {
			m, ok := o.(map[string]any)
			if !ok {
				continue
			}
			tag, _ := m["tag"].(string)
			if !keep[tag] {
				continue
			}
			c := make(map[string]any, len(m))
			for k, v := range m {
				c[k] = v
			}
			delete(c, "default")
			if dr, ok := c["domain_resolver"].(map[string]any); ok {
				if srv, _ := dr["server"].(string); srv != "" {
					c["domain_resolver"] = srv
				} else {
					delete(c, "domain_resolver")
				}
			}
			outbounds = append(outbounds, c)
		}
	}
	servers := []any{}
	if dns, ok := cfg["dns"].(map[string]any); ok {
		if s, ok := dns["servers"].([]any); ok && s != nil {
			servers = s
		}
	}
	ddr := "dns-direct"
	if route, ok := cfg["route"].(map[string]any); ok {
		if s, _ := route["default_domain_resolver"].(string); s != "" {
			ddr = s
		}
	}
	return map[string]any{
		"dns":       map[string]any{"servers": servers},
		"outbounds": outbounds,
		"route":     map[string]any{"default_domain_resolver": ddr},
	}
}
