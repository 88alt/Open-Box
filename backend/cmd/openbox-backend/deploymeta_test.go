package main

import "testing"

func TestBypassPortsSnapshotHash(t *testing.T) {
	// 值来自上游 v0.1.511 的 config.meta.json(.5):空 blacklist 档案。
	got := bypassPortsSnapshotHash(map[string]any{
		"bypassPortsMode":      "blacklist",
		"bypassPorts":          "",
		"bypassPortsWhitelist": "",
	})
	if got != "3d3e7714d76ad51b" {
		t.Fatalf("blacklist 口径不一致: %s", got)
	}
	// 白名单模式必须切到 whitelist 字段与 portsMode。
	w := bypassPortsSnapshotHash(map[string]any{
		"bypassPortsMode":      "whitelist",
		"bypassPorts":          "80,443",
		"bypassPortsWhitelist": "53,853",
	})
	bl := bypassPortsSnapshotHash(map[string]any{
		"bypassPortsMode":      "blacklist",
		"bypassPorts":          "53,853",
		"bypassPortsWhitelist": "80,443",
	})
	if w == bl || w == "" {
		t.Fatalf("白名单/黑名单不应同哈希: %s %s", w, bl)
	}
}

func TestDNSRewriteSnapshotHash(t *testing.T) {
	// 值来自上游 v0.1.511 的 config.meta.json(.5):两条默认重写规则。
	got := dnsRewriteSnapshotHash(map[string]any{
		"dns": map[string]any{
			"rewrite": map[string]any{
				"rules": []any{
					map[string]any{"source": "*.googleapis.cn", "domain": "*.googleapis.com", "enabled": true},
					map[string]any{"source": "*.google.cn", "domain": "*.google.com", "enabled": true},
					map[string]any{"source": "off.example", "addresses": []any{"1.2.3.4"}, "enabled": false},
				},
			},
		},
	})
	if got != "add71e6051e02d74" {
		t.Fatalf("启用规则 source 口径不一致: %s", got)
	}
	if off := dnsRewriteSnapshotHash(map[string]any{
		"dns": map[string]any{"rewrite": map[string]any{"enabled": false}},
	}); off != "off" {
		t.Fatalf("关闭应返回 off: %s", off)
	}
	if empty := dnsRewriteSnapshotHash(map[string]any{}); empty != "4f53cda18c2baa0c" {
		t.Fatalf("无 dns 段应哈希空数组: %s", empty)
	}
}
