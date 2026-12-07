package penetration

import (
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

func entryModel() mihomo.RoutingModel {
	return mihomo.RoutingModel{
		ActivePolicies: []mihomo.RoutingPolicy{
			{Name: "国内", Default: "direct", Rulesets: []string{"geosite-cn"}, IPCidr: []string{"10.0.0.0/8"}},
			{Name: "国外", Default: "proxy", Rulesets: []string{"geoip-google", "geosite-google"}, IPCidr: []string{"172.16.0.0/12"}},
		},
		Fallback: mihomo.RoutingFallback{Name: "其他", Default: "direct"},
	}
}

func baseEntry() EntryModeInput {
	return EntryModeInput{
		Model:        entryModel(),
		Selections:   map[string]any{"国外": "香港"},
		Members:      []string{"direct", "block", "香港"},
		Builtin:      mihomo.BuiltinNames{Direct: "direct", Block: "block"},
		FakeIP:       true,
		DNSMode:      "dnsmasq",
		AutoRedirect: true,
		Enabled:      true,
	}
}

// 兜底直连 + FakeIP 开着:入口默认放行,进内核的只有走代理那几个站点集的 geoip 集合和手写网段。
func TestEntryModePlanWhitelist(t *testing.T) {
	em := EntryModePlan(baseEntry())
	if em.Mode != EntryModeWhitelist {
		t.Fatalf("%+v", em)
	}
	if !em.DirectAnswer || em.NeedCidrs != 1 || len(em.NeedSets) != 1 || em.NeedSets[0] != "geoip-google" {
		t.Fatalf("%+v", em)
	}
	if !strings.Contains(em.Reason, "入口默认放行") {
		t.Fatalf("reason = %q", em.Reason)
	}
}

// 兜底走代理、没开 FakeIP、纯 tun、关掉直连不进内核:都退回黑名单,并写明原因。
func TestEntryModePlanFallsBackToBlacklist(t *testing.T) {
	cases := []struct {
		name string
		mod  func(*EntryModeInput)
		want string
	}{
		{"兜底走代理", func(in *EntryModeInput) {
			in.Model.Fallback.Default = "proxy"
			in.Selections = map[string]any{"国外": "香港", "其他": "香港"}
		}, "兜底「其他」走代理"},
		{"没开 FakeIP", func(in *EntryModeInput) { in.FakeIP = false }, "没开 FakeIP"},
		{"纯 tun", func(in *EntryModeInput) { in.AutoRedirect = false }, "纯 tun"},
		{"关掉直连不进内核", func(in *EntryModeInput) { in.Enabled = false }, "直连不进内核"},
		{"DNS 禁用", func(in *EntryModeInput) { in.DNSMode = "off" }, "纯 tun"},
		{"终端被指定走代理", func(in *EntryModeInput) {
			in.ClientRoutes = []mihomo.ClientRoute{{ID: "t1", Outbound: "香港"}}
		}, "有终端被指定走代理"},
		{"自定义分流按端口", func(in *EntryModeInput) {
			enabled := true
			in.Model.Custom = &mihomo.CustomPolicy{Enabled: &enabled, Rules: []mihomo.CustomRule{{Type: "port", Value: "443", Outbound: "香港"}}}
		}, "按端口分流"},
	}
	for _, c := range cases {
		in := baseEntry()
		c.mod(&in)
		em := EntryModePlan(in)
		if em.Mode != EntryModeBlacklist || !strings.Contains(em.Reason, c.want) {
			t.Errorf("%s: %+v", c.name, em)
		}
		if em.NeedSets != nil || em.NeedCidrs != 0 {
			t.Errorf("%s: 黑名单不该带名单 %+v", c.name, em)
		}
	}
}

// 自定义分流里走代理的 IP 段 / geoip 也要进「必须进内核」的名单。
func TestEntryModePlanCustomRules(t *testing.T) {
	in := baseEntry()
	enabled := true
	in.Model.Custom = &mihomo.CustomPolicy{Enabled: &enabled, Rules: []mihomo.CustomRule{
		{Type: "ipCidr", Value: "100.64.0.0/10", Outbound: "香港"},
		{Type: "geoip", Value: "cn", Outbound: "香港"},
		{Type: "domain", Value: "intranet.test", Outbound: "direct"},
	}}
	em := EntryModePlan(in)
	if em.Mode != EntryModeWhitelist {
		t.Fatalf("%+v", em)
	}
	if em.NeedCidrs != 2 || len(em.NeedSets) != 2 || em.NeedSets[0] != "geoip-cn" || em.NeedSets[1] != "geoip-google" {
		t.Fatalf("%+v", em)
	}
}
