package dnsdecide

import "context"

// 节点直连两份规则集的 tag(与 core 的 directhosts.NodeDirectDomainTag / NodeDirectIPTag 一致)。
const (
	NodeDirectDomainTag = "obnode-direct"
	NodeDirectIPTag     = "obnode-direct-ip"
)

// InlineNodeDirect 把 route.rules 里引用节点直连规则集(obnode-direct / obnode-direct-ip)的规则改成
// 直接写地址(domain / ip_cidr),规则集引用去掉。
//
// 上游 v0.1.462 / v0.1.511 的规则路由推算不读已部署配置里的规则集,而是按当前设置重新生成规则表并传
// inlineDirectHosts: 'aligned'(api/penetration.mjs:「订阅和节点站点直连的地址直接写进推算用的规则」)。
// 2026-12-11 真机核过:查节点服务器域名,上游 v0.1.511 的 matched.rule 是
// {"domain":[…],"ip_cidr":[…],"outbound":"直连"},entries 的 source 是 custom;main 原来给的是
// {"outbound":"直连","rule_set":["obnode-direct","obnode-direct-ip"]}、entries 的 source 是 obnode-direct,
// 并且解析失败的域名会多出一条「缺目标 IP」的前提(上游 0 条)。
//
// direct 非空时用它给这次部署现查的 IP 段替换 obnode-direct-ip 的内容(见上)。
// 规则集读不出来、或形状不是纯地址条件(logical / 取反 / 带端口等)时原样保留引用,不猜。
func (f *FileSets) InlineNodeDirect(ctx context.Context, cfg map[string]any, direct map[string]any) {
	route, _ := cfg["route"].(map[string]any)
	if route == nil {
		return
	}
	rules, _ := route["rules"].([]any)
	if len(rules) == 0 {
		return
	}
	b := f.Bind(SetDefsFromConfig(cfg))
	cache := map[string][]Entry{}
	bad := map[string]bool{}
	// direct 是这次部署时现查的节点 IP 段(mihomo 装配时写进 config.meta.json 的 nodeDirectResolution):
	// 上游是「按当前设置重新生成规则表」,IP 用的是现查的这份,不是 sing-box 那份规则集文件里的旧地址。
	// 给了它就用它替换 obnode-direct-ip;没有(老部署 / sing-box)照旧读规则集文件。
	if direct != nil {
		var entries []Entry
		if list, ok := direct["cidrs"].([]string); ok {
			for _, c := range list {
				entries = append(entries, Entry{Type: "ip_cidr", Value: c})
			}
		}
		cache[NodeDirectIPTag] = entries
	}
	list := func(tag string) ([]Entry, bool) {
		if e, ok := cache[tag]; ok {
			return e, !bad[tag]
		}
		e, err := b.ListEntries(ctx, tag)
		if err != nil {
			cache[tag], bad[tag] = nil, true
			return nil, false
		}
		cache[tag] = e
		return e, true
	}
	for i, r := range rules {
		if m, ok := r.(map[string]any); ok {
			rules[i] = inlineNodeDirectRule(m, list)
		}
	}
}

// inlineNodeDirectRule 递归处理一条规则(逻辑规则的子规则也处理)。没有可内联的引用时原样返回。
func inlineNodeDirectRule(rule map[string]any, list func(string) ([]Entry, bool)) map[string]any {
	if subs, ok := rule["rules"].([]any); ok {
		for i, s := range subs {
			if m, ok := s.(map[string]any); ok {
				subs[i] = inlineNodeDirectRule(m, list)
			}
		}
	}
	tags := strs(rule["rule_set"])
	if len(tags) == 0 {
		return rule
	}
	var keep []string
	var entries []Entry
	changed := false
	for _, t := range tags {
		if t != NodeDirectDomainTag && t != NodeDirectIPTag {
			keep = append(keep, t)
			continue
		}
		e, ok := list(t)
		if !ok {
			keep = append(keep, t) // 读不出来:原样保留,推算照旧按规则集判断
			continue
		}
		entries = append(entries, e...)
		changed = true
	}
	if !changed {
		return rule
	}
	out := make(map[string]any, len(rule)+2)
	for k, v := range rule {
		out[k] = v
	}
	if len(keep) == 0 {
		delete(out, "rule_set")
	} else {
		anyKeep := make([]any, len(keep))
		for i, t := range keep {
			anyKeep[i] = t
		}
		out["rule_set"] = anyKeep
	}
	for _, e := range entries {
		var cur []any
		switch x := out[e.Type].(type) {
		case nil:
		case []any:
			cur = x
		default:
			cur = []any{x}
		}
		out[e.Type] = append(cur, e.Value)
	}
	return out
}
