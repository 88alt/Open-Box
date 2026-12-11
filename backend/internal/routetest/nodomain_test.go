package routetest

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// 规则原文里的两段前提要按上游的写法摘掉(见 nodomain.go):
// 「连接没有域名」改成 noDomain 标记,「入站不是共享网络」直接丢。
func TestStripRuleGuards(t *testing.T) {
	const guard = " && !(domain_regex=^[^:]*[a-z][^:]*$)"
	for _, c := range []struct {
		name, rule, want string
		noDomain         bool
	}{
		{
			"IP 规则集带「没有域名」前提",
			"rule_set=[geoip-cloudflare geoip-google]" + guard + " => route(国外)",
			"rule_set=[geoip-cloudflare geoip-google] => route(国外)",
			true,
		},
		{
			"只有前提也认",
			"ip_cidr=1.1.1.1/32" + guard + " => route(x)",
			"ip_cidr=1.1.1.1/32 => route(x)",
			true,
		},
		{
			"纯 IP 规则没有前提:不标 noDomain(上游同此)",
			"ip_is_private=true => route(直连)",
			"ip_is_private=true => route(直连)",
			false,
		},
		{
			"共享网络前提直接丢掉",
			"domain=[a.test]" + guard + " && !(inbound=share-lan) => route(x)",
			"domain=[a.test] => route(x)",
			true,
		},
		{
			"多条入站写法",
			"domain=[a.test] && !(inbound=[share-1 share-2]) => route(x)",
			"domain=[a.test] => route(x)",
			false,
		},
		{"别的入站名不算共享网络", "domain=[a.test] && !(inbound=lan) => route(x)", "domain=[a.test] && !(inbound=lan) => route(x)", false},
		{"域名规则", "rule_set=[geosite-cn] => route(国内)", "rule_set=[geosite-cn] => route(国内)", false},
		{"兜底", "final", "final", false},
		{"空", "", "", false},
	} {
		got, noDomain := stripRuleGuards(c.rule)
		if got != c.want || noDomain != c.noDomain {
			t.Errorf("%s: stripRuleGuards = %q,%v; 想要 %q,%v", c.name, got, noDomain, c.want, c.noDomain)
		}
	}
}

// 端到端:命中带前提的规则时,exit.rule 里看不到那串正则,noDomain 标出来。
func TestRunMarksNoDomain(t *testing.T) {
	port, tlsCfg, up := tlsServer(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	p := newFakeProxy(t, 200, up)
	rule := "rule_set=[geoip-cn] && !(domain_regex=^[^:]*[a-z][^:]*$) => route(国内)"
	s := &Service{
		ProxyAddr: p.addr(), TLSConfig: tlsCfg, Timeout: 3 * time.Second,
		Snapshot: snapshotFor(p, &singbox.KernelConn{
			ID: "1", Chains: []string{"直连"}, DestIP: "127.0.0.3", Rule: rule,
		}, "直连"),
	}
	res, err := s.Run(context.Background(), Input{Target: "127.0.0.1", Port: port})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Exit.NoDomain {
		t.Fatalf("noDomain 应该是 true: %+v", res.Exit)
	}
	if res.Exit.Rule != "rule_set=[geoip-cn] => route(国内)" {
		t.Fatalf("rule 里的前提没摘掉: %q", res.Exit.Rule)
	}
	b, _ := json.Marshal(res.Exit)
	if !strings.Contains(string(b), `"noDomain":true`) {
		t.Fatalf("JSON 里少了 noDomain: %s", b)
	}
}
