package mihomo

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const mrsHeader = "\x28\xb5\x2f\xfd\x00"

func TestRouteShapeDecodesMRSProvider(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geosite-private.mrs")
	if err := os.WriteFile(path, []byte(mrsHeader), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"rules": []any{"RULE-SET,geosite-private,DIRECT"},
		"rule-providers": map[string]any{
			"geosite-private": map[string]any{"path": path, "behavior": "domain", "format": "mrs"},
		},
	}
	called := false
	shape, err := RouteShapeWithDecoder(context.Background(), cfg, dir, func(_ context.Context, format string, body []byte) ([]byte, error) {
		called = true
		if format != "mrs" || string(body) != mrsHeader {
			t.Fatalf("decoder got %q %q", format, body)
		}
		return []byte("+.private.test\n"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("mrs 规则集没有走解码器")
	}
	sets := shape["route"].(map[string]any)["rule_set"].([]any)
	if len(sets) != 1 {
		t.Fatalf("rule_set = %v", sets)
	}
	set := sets[0].(map[string]any)
	if set["tag"] != "geosite-private" || set["type"] != "inline" {
		t.Fatalf("set = %v", set)
	}
	if got := set["rules"].([]any); !reflect.DeepEqual(got, []any{map[string]any{"domain_suffix": []any{"private.test"}}}) {
		t.Fatalf("解码后的规则 = %v", got)
	}
	// 没接解码器时仍是「配置里没有规则集」,不能把二进制当文本读。
	shape, err = RouteShape(cfg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if sets := shape["route"].(map[string]any)["rule_set"].([]any); len(sets) != 0 {
		t.Fatalf("没有解码器时不该登记 mrs: %v", sets)
	}
}

func TestDNSShapeTranslatesMihomoPolicy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geosite-private.txt")
	if err := os.WriteFile(path, []byte("+.private.test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"dns": map[string]any{
			"enhanced-mode":       "fake-ip",
			"fake-ip-filter-mode": "rule",
			"fake-ip-filter":      []any{"RULE-SET,geosite-cn,real-ip", "MATCH,fake-ip"},
			"nameserver":          []any{"udp://223.5.5.5:53"},
			"nameserver-policy": map[string]any{
				"+.baidu.com":              "udp://223.5.5.5:53",
				"rule-set:geosite-private": "udp://1.1.1.1:53#RULES,disable-ipv6=true",
			},
		},
		"proxy-groups": []any{map[string]any{"name": "其他", "type": "selector"}},
		"rule-providers": map[string]any{
			"geosite-private": map[string]any{"path": path, "behavior": "domain", "format": "text"},
		},
	}
	shape, err := DNSShape(context.Background(), cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	dns := shape["dns"].(map[string]any)
	if dns["final"] != "dns-direct" {
		t.Fatalf("final = %v", dns["final"])
	}
	servers := map[string]map[string]any{}
	for _, e := range dns["servers"].([]any) {
		m := e.(map[string]any)
		servers[m["tag"].(string)] = m
	}
	if _, ok := servers["dns-direct"]; !ok {
		t.Fatalf("没有直连解析器: %v", servers)
	}
	if p, ok := servers["dns-proxy"]; !ok || p["detour"] != "其他" {
		t.Fatalf("代理解析器 detour = %v", servers["dns-proxy"])
	}
	if _, ok := servers["dns-fakeip"]; !ok {
		t.Fatalf("没有 fakeip 解析器: %v", servers)
	}
	var suffix, ruleSet, fake int
	for _, e := range dns["rules"].([]any) {
		m := e.(map[string]any)
		if v, ok := m["domain_suffix"].([]any); ok && len(v) == 1 && v[0] == "baidu.com" && m["server"] == "dns-direct" {
			suffix++
		}
		if v, ok := m["rule_set"].([]any); ok && len(v) == 1 && v[0] == "geosite-private" && m["server"] == "dns-proxy" {
			ruleSet++
		}
		if m["server"] == "dns-fakeip" {
			fake++
		}
	}
	if suffix != 1 || ruleSet != 1 || fake == 0 {
		t.Fatalf("规则不对: suffix=%d ruleSet=%d fake=%d rules=%v", suffix, ruleSet, fake, dns["rules"])
	}
	sets := shape["route"].(map[string]any)["rule_set"].([]any)
	if len(sets) != 1 {
		t.Fatalf("DNS 推算没有登记规则集: %v", sets)
	}
}

func TestDNSShapeRequiresDNS(t *testing.T) {
	if _, err := DNSShape(context.Background(), map[string]any{}, "", nil); err == nil {
		t.Fatal("没有 dns 段应报错")
	}
}
