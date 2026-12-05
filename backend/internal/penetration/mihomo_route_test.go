package penetration

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsdecide"
	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
)

type fixedResolver struct {
	fake  bool
	addrs []string
}

func (f fixedResolver) ResolveName(context.Context, string) (bool, []string, string) {
	return f.fake, f.addrs, ""
}

// 按 core 生成的 mihomo 规则形状推算:内建私网规则(GEOIP,LAN)、占位段、QUIC 拒绝、站点集。
func mihomoService(t *testing.T, r Resolver) *Service {
	t.Helper()
	cfg := map[string]any{
		"proxy-groups": []any{
			map[string]any{"name": "国内", "type": "select"},
			map[string]any{"name": "国外", "type": "select"},
		},
		"rules": []any{
			"IP-CIDR,198.19.0.0/16,REJECT,no-resolve",
			"GEOIP,LAN,DIRECT,no-resolve",
			"AND,((NETWORK,UDP),(DST-PORT,123)),DIRECT",
			"AND,((NETWORK,udp),(DST-PORT,443),(DOMAIN-SUFFIX,google.com)),REJECT",
			"DOMAIN-SUFFIX,google.com,国外",
			"DOMAIN-SUFFIX,baidu.com,国内",
			"MATCH,国外",
		},
	}
	shape := func() (map[string]any, error) {
		// 规则库里没有 geoip-lan:走内建兜底
		return mihomo.RouteShapeWithSets(context.Background(), cfg, t.TempDir(), nil, func(context.Context, string) []any { return nil })
	}
	files := &dnsdecide.FileSets{}
	return &Service{
		Config:   shape,
		Sets:     func(c map[string]any) routedecide.Sets { return files.Bind(dnsdecide.SetDefsFromConfig(c)) },
		Resolver: r,
	}
}

func TestMihomoRealAddressDomainPassesBuiltinLANRule(t *testing.T) {
	res, err := mihomoService(t, fixedResolver{addrs: []string{"223.109.82.16"}}).Query(context.Background(), "www.baidu.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.MatchError != "" || res.Matched == nil || res.Matched.Outbound != "国内" {
		t.Fatalf("应命中国内: matchError=%q matched=%+v", res.MatchError, res.Matched)
	}
}

func TestMihomoPrivateAddressHitsBuiltinLANRule(t *testing.T) {
	res, err := mihomoService(t, fixedResolver{addrs: []string{"192.168.2.1"}}).Query(context.Background(), "router.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Matched == nil || res.Matched.Outbound != "DIRECT" {
		t.Fatalf("私有地址应命中内建直连: %+v %q", res.Matched, res.MatchError)
	}
}

func TestMihomoFakeIPSkipsNoResolveRules(t *testing.T) {
	res, err := mihomoService(t, fixedResolver{fake: true, addrs: []string{"198.18.0.13"}}).Query(context.Background(), "www.google.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Matched == nil || res.Matched.Outbound != "国外" {
		t.Fatalf("应命中国外: %+v %q", res.Matched, res.MatchError)
	}
	for _, a := range res.Assumed {
		for _, n := range a.Needs {
			if n == routedecide.NeedDestIP {
				t.Errorf("no-resolve 的 IP 规则对占位地址一定不命中,不该列成前提: %+v", a)
			}
		}
		// AND 规则要摊平成顶层条件,界面才能写出端口
		if a.Rule["port"] == nil {
			t.Errorf("端口前提应在规则顶层带 port: %+v", a.Rule)
		}
		for k := range a.Rule {
			if strings.HasPrefix(k, "openbox") {
				t.Errorf("内部标记不能出现在响应里: %s", k)
			}
		}
	}
	if len(res.Assumed) != 2 {
		t.Errorf("只剩两条按端口的前提: %+v", res.Assumed)
	}
}

func TestPreMatchSaysFakeIPOnlyWhenKernelReturnedOne(t *testing.T) {
	on := true
	fl := &FirstLayer{FakeIP: &on}
	t1 := routedecide.Target{Domain: "www.baidu.com"}
	if p := PreMatchFor(t1, &routedecide.Decision{}, fl, &Resolved{Addresses: []string{"223.109.82.16"}}); p != nil {
		t.Errorf("解析到真实地址不能说拿到占位地址: %+v", p)
	}
	if p := PreMatchFor(t1, &routedecide.Decision{}, fl, &Resolved{FakeIP: true}); p == nil || p.Reason != "fakeip" {
		t.Errorf("拿到占位地址: %+v", p)
	}
}

func TestMihomoEntryBypassSetShowsInFirstLayer(t *testing.T) {
	cfg := map[string]any{
		"rules": []any{"MATCH,DIRECT"},
		"tun":   map[string]any{"route-exclude-address-set": []any{"ob-entry-direct"}},
		"rule-providers": map[string]any{"ob-entry-direct": map[string]any{
			"type": "file", "behavior": "ipcidr", "format": "text", "path": "d.txt"}},
	}
	home := t.TempDir()
	writeFile(t, home+"/d.txt", "223.109.0.0/16\n")
	shape, err := mihomo.RouteShape(cfg, home)
	if err != nil {
		t.Fatal(err)
	}
	if b := nativeBypassOf(shape, map[string]any{}); !b.Enabled || len(b.Sets) != 1 {
		t.Errorf("mihomo 的入口旁路集合应认出来: %+v", b)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
