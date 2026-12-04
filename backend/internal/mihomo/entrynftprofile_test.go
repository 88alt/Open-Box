package mihomo

import (
	"strings"
	"testing"
)

func tunCfg(auto bool) map[string]any {
	m := map[string]any{"type": "tun"}
	if auto {
		m["auto_redirect"] = true
	}
	return map[string]any{"inbounds": []any{m}}
}

// 进内核前放行的端口:黑名单要把「去程与回程」都打上放行位,本机发出的也要打。
func TestEntryNftFromProfilePorts(t *testing.T) {
	profile := map[string]any{"bypassPorts": "22,3389"}
	out, err := BuildEntryNftFromProfile(profile, tunCfg(true), []string{"br-lan"}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"chain entry_bypass_in", "chain entry_bypass_out",
		"th dport { 22, 3389 }", "th sport { 22, 3389 }", "0x02000000",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("缺 %q:\n%s", want, out)
		}
	}
}

// 端口白名单要按局域网口写;拿不到接口名时宁可报错,也不要生成一份不生效的规则。
func TestEntryNftFromProfileWhitelistNeedsLAN(t *testing.T) {
	profile := map[string]any{"bypassPortsWhitelist": "443", "bypassPortsMode": "whitelist"}
	if _, err := BuildEntryNftFromProfile(profile, tunCfg(true), nil, false); err == nil {
		t.Fatal("没有局域网口应当报错")
	}
	out, err := BuildEntryNftFromProfile(profile, tunCfg(true), []string{"br-lan"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `iifname { "br-lan" }`) || !strings.Contains(out, "th dport != { 443 }") {
		t.Errorf("白名单规则不对:\n%s", out)
	}
}

// 纯 TUN(没有 auto_redirect)靠连接跟踪的应答方向放行。
func TestEntryNftFromProfilePureTun(t *testing.T) {
	profile := map[string]any{"bypassPorts": "22"}
	out, err := BuildEntryNftFromProfile(profile, tunCfg(false), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "ct direction reply meta mark set meta mark or 0x02000000") {
		t.Errorf("纯 TUN 缺应答方向放行:\n%s", out)
	}
}

// 不进内核的终端:按来源地址打放行位。
func TestEntryNftFromProfileBypassTerminal(t *testing.T) {
	profile := map[string]any{"clientRoutes": []any{
		map[string]any{"enabled": true, "bypass": true, "match": "ip", "sources": []any{"192.168.1.50"}},
	}}
	out, err := BuildEntryNftFromProfile(profile, tunCfg(true), []string{"br-lan"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "ip saddr { 192.168.1.50/32 }") {
		t.Errorf("缺终端放行:\n%s", out)
	}
}

// TUN 的 tcpMss 两个内核都靠入口 nft 实现(sing-box 的 tun 没有这个选项)。
func TestEntryNftFromProfileTCPMss(t *testing.T) {
	profile := map[string]any{"tun": map[string]any{"tcpMss": float64(1400)}}
	out, err := BuildEntryNftFromProfile(profile, tunCfg(true), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "chain tcp_mss_out") || !strings.Contains(out, "maxseg size set 1400") {
		t.Errorf("缺 MSS 钳制:\n%s", out)
	}
}

// 什么都没有时不该产出规则(否则会白建一张 nft 表)。
func TestEntryNftFromProfileEmpty(t *testing.T) {
	out, err := BuildEntryNftFromProfile(map[string]any{}, tunCfg(true), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf("空档案不该产出规则:\n%s", out)
	}
}
