package penetration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsforward"
	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
)

func TestNewFirstLayerFromDeployedConfig(t *testing.T) {
	// 入口旁路是否生效要看集合文件里有没有真实网段(占位 .srs 只有一百多字节),
	// 这里造一份「已填充」的本地规则集。
	filled := writeSetFile(t, 4096)
	cfg := map[string]any{
		"inbounds": []any{map[string]any{"type": "tun", "route_exclude_address_set": []any{"obflip-byp-geoip-cn"}}},
		"outbounds": []any{
			map[string]any{"tag": "direct", "type": "direct"},
			map[string]any{"tag": "AI", "type": "selector"},
		},
		"route": map[string]any{
			"rules": []any{
				map[string]any{"ip_cidr": []any{"10.0.0.0/8"}, "outbound": "direct"},
				map[string]any{"rule_set": []any{"geosite-openai"}, "outbound": "AI"},
			},
			"rule_set": []any{map[string]any{"tag": "obflip-byp-geoip-cn", "type": "local", "format": "binary", "path": filled}},
		},
		"dns": map[string]any{"rules": []any{map[string]any{"rule_set": []any{"geosite-cn"}, "server": "dns-direct"}}},
	}
	profile := map[string]any{
		"directBypass": true,
		"ipv6":         true,
		"dns":          map[string]any{"mode": "hijack", "fakeIpForProxy": true},
	}
	fl := NewFirstLayer(
		func() (map[string]any, error) { return cfg, nil },
		func(context.Context) (map[string]any, error) { return profile, nil },
		func(context.Context) (string, error) { return "hijack", nil },
		func(context.Context) *dnsforward.Result { return &dnsforward.Result{Plan: "all"} },
	)(context.Background())
	if fl == nil {
		t.Fatal("firstLayer 不该为空")
	}
	if fl.DNSMode != "hijack" || fl.DNSForward != "none" || fl.DNSForwardReason == "" {
		t.Fatalf("%+v", fl)
	}
	if !fl.NativeBypass.Enabled || len(fl.NativeBypass.Sets) != 1 || fl.NativeBypass.Sets[0] != "geoip-cn" || fl.NativeBypass.Via != "route" {
		t.Fatalf("nativeBypass = %+v", fl.NativeBypass)
	}
	if !fl.DNSSourceRules || fl.DirectIPBypassCount != 1 || fl.IPv6 != "node" || fl.FakeIP == nil || !*fl.FakeIP {
		t.Fatalf("%+v", fl)
	}
	off := map[string]any{"directBypass": false, "ipv6": false, "dns": map[string]any{"mode": "dnsmasq"}}
	fl2 := NewFirstLayer(
		func() (map[string]any, error) { return cfg, nil },
		func(context.Context) (map[string]any, error) { return off, nil },
		func(context.Context) (string, error) { return "dnsmasq", nil },
		func(context.Context) *dnsforward.Result { return &dnsforward.Result{Plan: "all"} },
	)(context.Background())
	if fl2.DNSForward != "all" || !strings.Contains(fl2.NativeBypass.Reason, "关闭") || fl2.FakeIP != nil || fl2.IPv6 != "off" {
		t.Fatalf("%+v", fl2)
	}
}

// 集合文件还是空占位(或根本没落盘)时不能报「已生效」:老版本就是这么误报的,
// 面板显示旁路开着,直连目标其实照样进内核。
func TestNativeBypassNotEnabledOnPlaceholder(t *testing.T) {
	small := writeSetFile(t, 128)
	for _, tc := range []struct {
		name string
		cfg  map[string]any
	}{
		{"占位集合", map[string]any{
			"inbounds": []any{map[string]any{"type": "tun", "route_exclude_address_set": []any{"obflip-byp-geoip-cn"}}},
			"route":    map[string]any{"rule_set": []any{map[string]any{"tag": "obflip-byp-geoip-cn", "type": "local", "path": small}}},
		}},
		{"文件没落盘", map[string]any{
			"inbounds": []any{map[string]any{"type": "tun", "route_exclude_address_set": []any{"obflip-byp-geoip-cn"}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := nativeBypassOf(tc.cfg, map[string]any{"directBypass": true})
			if got.Enabled || len(got.Sets) != 0 {
				t.Fatalf("不该算生效: %+v", got)
			}
			if !strings.Contains(got.Reason, "空占位") {
				t.Errorf("原因要说清: %q", got.Reason)
			}
		})
	}
}

// writeSetFile 造一份指定大小的规则集文件,返回路径。
func writeSetFile(t *testing.T, size int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "set.srs")
	if err := os.WriteFile(p, make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestQueryCarriesFirstLayerAndPreMatch(t *testing.T) {
	s := svc(t, proxies, nil)
	fl := &FirstLayer{DNSMode: "hijack", FakeIP: func() *bool { v := true; return &v }()}
	s.FirstLayer = func(context.Context) *FirstLayer { return fl }
	s.PreMatch = func(_ context.Context, t routedecide.Target, d *routedecide.Decision, _ *Resolved) *PreMatch {
		return PreMatchFor(t, d, fl, &Resolved{FakeIP: true, Addresses: []string{"198.18.0.9"}})
	}
	r, err := s.Query(context.Background(), "chat.openai.com")
	if err != nil {
		t.Fatal(err)
	}
	if r.FirstLayer != fl {
		t.Fatalf("firstLayer 没进结果: %+v", r)
	}
	if r.PreMatch == nil || r.PreMatch.Verdict != "kernel" || r.PreMatch.Reason != "fakeip" {
		t.Fatalf("preMatch = %+v", r.PreMatch)
	}
	b, _ := json.Marshal(r)
	if !strings.Contains(string(b), `"firstLayer"`) || !strings.Contains(string(b), `"preMatch"`) {
		t.Fatalf("JSON 没带字段: %s", b)
	}
}
