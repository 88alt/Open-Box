package singbox

import (
	"context"
	"net/netip"
	"testing"
)

type noSets struct{}

func (noSets) Match(context.Context, string, string) (bool, error)       { return false, nil }
func (noSets) MatchIP(context.Context, string, netip.Addr) (bool, error) { return false, nil }

func TestFixProxyDetour(t *testing.T) {
	cfg := map[string]any{
		"outbounds": []any{
			map[string]any{"type": "direct", "tag": "直连"},
			map[string]any{"type": "block", "tag": "拒绝"},
			map[string]any{"type": "selector", "tag": "国外"},
			map[string]any{"type": "selector", "tag": "国内"},
		},
		"route": map[string]any{
			"final": "其他",
			"rules": []any{
				map[string]any{"ip_cidr": []any{"1.1.1.0/24"}, "outbound": "国外"},
				map[string]any{"ip_is_private": true, "outbound": "直连"},
				map[string]any{"domain": []any{"dns.google"}, "outbound": "Google"},
				map[string]any{"action": "reject", "ip_cidr": []any{"198.18.0.0/16"}},
			},
		},
		"dns": map[string]any{"servers": []any{
			map[string]any{"type": "tcp", "tag": "dns-proxy", "server": "1.1.1.1", "detour": "其他"},
			map[string]any{"type": "tcp", "tag": "dns-proxy__alt1", "server": "223.5.5.5", "detour": "其他"},
			map[string]any{"type": "tcp", "tag": "dns-proxy__alt2", "server": "192.168.2.1", "detour": "其他"},
			map[string]any{"type": "tcp", "tag": "dns-proxy__alt3", "server": "198.18.0.1", "detour": "其他"},
			map[string]any{"type": "tls", "tag": "dns-proxy__alt4", "server": "dns.google", "detour": "其他"},
		}},
	}
	warns := FixProxyDetour(context.Background(), cfg, noSets{})
	if len(warns) != 0 {
		t.Fatalf("不该有 warning: %v", warns)
	}
	got := map[string]any{}
	for _, item := range cfg["dns"].(map[string]any)["servers"].([]any) {
		s := item.(map[string]any)
		got[s["tag"].(string)] = s["detour"]
	}
	want := map[string]any{
		"dns-proxy":       "国外",     // 命中 ip_cidr → 国外
		"dns-proxy__alt1": "其他",     // 没命中 → final 其他
		"dns-proxy__alt2": nil,      // 私网 → 内置直连,删 detour
		"dns-proxy__alt3": "拒绝",     // 命中 reject → 内置拒绝
		"dns-proxy__alt4": "Google", // 域名规则命中
	}
	for tag, w := range want {
		if got[tag] != w {
			t.Errorf("%s detour=%v,期望 %v", tag, got[tag], w)
		}
	}
	// 直连直接写在内置出站上(不是选择器)也要删 detour
	cfg2 := map[string]any{
		"outbounds": []any{map[string]any{"type": "direct", "tag": "直连"}, map[string]any{"type": "block", "tag": "拒绝"}},
		"route":     map[string]any{"final": "直连", "rules": []any{}},
		"dns":       map[string]any{"servers": []any{map[string]any{"type": "udp", "tag": "dns-proxy", "server": "9.9.9.9", "detour": "其他"}}},
	}
	FixProxyDetour(context.Background(), cfg2, noSets{})
	if d := cfg2["dns"].(map[string]any)["servers"].([]any)[0].(map[string]any)["detour"]; d != nil {
		t.Fatalf("final=直连 时应删 detour,得到 %v", d)
	}
}

// 切换内核时生成器给的是 []map[string]any(没有 JSON 往返),detour 也必须能改到。
func TestFixProxyDetourTypedServers(t *testing.T) {
	cfg := map[string]any{
		"outbounds": []map[string]any{
			{"type": "direct", "tag": "直连"},
			{"type": "selector", "tag": "国外"},
		},
		"route": map[string]any{
			"final": "其他",
			"rules": []map[string]any{
				{"ip_cidr": []string{"1.1.1.0/24"}, "outbound": "国外"},
			},
		},
		"dns": map[string]any{"servers": []map[string]any{
			{"type": "tcp", "tag": "dns-proxy", "server": "1.1.1.1", "detour": "其他"},
		}},
	}
	FixProxyDetour(context.Background(), cfg, noSets{})
	s := cfg["dns"].(map[string]any)["servers"].([]any)[0].(map[string]any)
	if s["detour"] != "国外" {
		t.Fatalf("detour = %v, want 国外", s["detour"])
	}
}
