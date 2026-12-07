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
		for k := range a.Rule {
			if strings.HasPrefix(k, "openbox") {
				t.Errorf("内部标记不能出现在响应里: %s", k)
			}
		}
	}
	// mihomo 内建规则里按端口的两条(NTP 123、屏蔽 QUIC 的 UDP 443)都是 network:"udp":
	// 推算的是 TCP 连接,整条跳过,不该出现在前提里(上游同样跳过)
	if len(res.Assumed) != 0 {
		t.Errorf("只管 UDP 的规则不该进前提: %+v", res.Assumed)
	}
}

func TestPreMatchSaysFakeIPOnlyWhenKernelReturnedOne(t *testing.T) {
	// 只有「直连终端」那条规则才按占位地址下结论:终端拿到占位地址就说明它这次要进内核,
	// 入口不能按 IP 把它放走。目标是节点服务器时,拿到占位地址意味着目标 IP 不知道,同样不下 bypass 结论
	rules := []any{map[string]any{
		"type": "logical", "mode": "and", "action": "bypass",
		"rules": []any{map[string]any{"source_ip_cidr": []any{"192.168.1.5/32"}}},
	}}
	base := PreMatchInput{Rules: rules, SourceIP: "192.168.1.5"}
	in := base
	in.TargetIP = "223.109.82.16"
	if p := PreMatchVerdict(context.Background(), in); p == nil || p.Verdict != "bypass" || p.Kind != "terminal" {
		t.Errorf("真实地址、来源命中: %+v", p)
	}
	in = base
	in.FakeIP = true
	if p := PreMatchVerdict(context.Background(), in); p == nil || p.Reason != "fakeip" || p.Verdict != "kernel" {
		t.Errorf("拿到占位地址: %+v", p)
	}
	// 来源没命中(没给来源 IP):这条规则不沾,入口那一步没有可说的
	in = base
	in.SourceIP = ""
	in.FakeIP = true
	if p := PreMatchVerdict(context.Background(), in); p != nil {
		t.Errorf("来源没命中不该下结论: %+v", p)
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
