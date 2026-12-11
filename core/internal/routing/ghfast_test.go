package routing

import (
	"encoding/json"
	"testing"
)

func jstr(v any) string { b, _ := json.Marshal(v); return string(b) }

// ghfastDirect(上游 v0.1.509 写死):路由一条「直连」、DNS 一条 dns-direct,位置都在订阅/节点直连之后、
// 站点集之前;默认关(历史 golden 不受影响),生产装配由 args.ghfastDirect 打开。
func TestGhfastDirectRules(t *testing.T) {
	route, _ := BuildRoute(obj{}, "", RouteOptions{
		DNSMode: "hijack", DirectTag: "direct", BlockTag: "block", GhfastDirect: true,
		DirectHosts: &DirectHosts{Domains: []string{"node.example"}},
	})
	rules, _ := route["rules"].([]any)
	idxHosts, idxGhfast := -1, -1
	for i, r := range rules {
		switch jstr(r) {
		case `{"domain":["node.example"],"outbound":"direct"}`:
			idxHosts = i
		case `{"domain":["ghfast.top","gh-proxy.com","gh.llkk.cc"],"outbound":"direct"}`:
			idxGhfast = i
		}
	}
	if idxHosts < 0 || idxGhfast != idxHosts+1 {
		t.Fatalf("ghfast 应紧跟订阅/节点直连之后: hosts=%d ghfast=%d", idxHosts, idxGhfast)
	}

	prof := obj{"dns": obj{"split": true, "mode": "hijack", "direct": "223.5.5.5"}}
	res, err := BuildDNS(prof, DNSOptions{GhfastDirect: true, DirectDomains: []string{"node.example"}})
	if err != nil {
		t.Fatalf("BuildDNS: %v", err)
	}
	dnsRules, _ := res.DNS["rules"].([]any)
	idxHosts, idxGhfast = -1, -1
	for i, r := range dnsRules {
		switch jstr(r) {
		case `{"domain":["node.example"],"server":"dns-direct"}`:
			idxHosts = i
		case `{"domain":["ghfast.top","gh-proxy.com","gh.llkk.cc"],"server":"dns-direct"}`:
			idxGhfast = i
		}
	}
	if idxHosts < 0 || idxGhfast != idxHosts+1 {
		t.Fatalf("dns 里 ghfast 应紧跟直连解析规则: hosts=%d ghfast=%d rules=%v", idxHosts, idxGhfast, dnsRules)
	}
}
