package mihomo

import (
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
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
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: profile, Config: tunCfg(true), LANIfaces: []string{"br-lan"}})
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
	if _, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: profile, Config: tunCfg(true)}); err == nil {
		t.Fatal("没有局域网口应当报错")
	}
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: profile, Config: tunCfg(true), LANIfaces: []string{"br-lan"}})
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
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: profile, Config: tunCfg(false)})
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
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: profile, Config: tunCfg(true), LANIfaces: []string{"br-lan"}})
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
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: profile, Config: tunCfg(true)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "chain tcp_mss_out") || !strings.Contains(out, "maxseg size set 1400") {
		t.Errorf("缺 MSS 钳制:\n%s", out)
	}
}

// 什么都没有时不该产出规则(否则会白建一张 nft 表)。
func TestEntryNftFromProfileEmpty(t *testing.T) {
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{Profile: map[string]any{}, Config: tunCfg(true)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf("空档案不该产出规则:\n%s", out)
	}
}

// 端口放行必须排除 FakeIP 占位池(上游 GitHub #572 / #517):占位地址只有内核认得,
// 放走之后从 WAN 发出去哪都到不了。sing-box 的池是 core 随配置给的,不能靠猜。
func TestEntryNftFromProfileExcludesFakeIPPool(t *testing.T) {
	profile := map[string]any{"bypassPorts": "443"}
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{
		Profile: profile, Config: tunCfg(true), LANIfaces: []string{"br-lan"},
		FakeIPPools: []string{"198.19.0.0/16", "fc00::/18"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"meta nfproto ipv4 ip daddr != { 198.19.0.0/16 }",
		"meta nfproto ipv6 ip6 daddr != { fc00::/18 }",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("端口放行没排除 FakeIP 池,缺 %q:/n%s", want, out)
		}
	}
}

// 终端分流「直连」的终端:查询在 dnsmasq 之前改道进内核 DNS 入站(7853),
// 否则 dnsmasq 转发的来源都是本机,内核按终端答解析的那部分失效。
func TestEntryNftFromProfileTerminalDNS(t *testing.T) {
	profile := map[string]any{
		"dns": map[string]any{"split": true, "mode": "dnsmasq"},
		"clientRoutes": []any{
			map[string]any{"enabled": true, "match": "ip", "sources": []any{"192.168.1.50"}, "outbound": "direct"},
		},
	}
	out, err := BuildEntryNftFromProfile(singbox.EntryNftRequest{
		Profile: profile, Config: tunCfg(true), LANIfaces: []string{"br-lan"},
		Builtin: singbox.BuiltinTags{Direct: "direct", Block: "block"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "chain terminal_dns") || !strings.Contains(out, "redirect to :7853") {
		t.Errorf("缺终端 DNS 改道:\n%s", out)
	}
}
