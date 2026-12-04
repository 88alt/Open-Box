package singbox

import (
	"reflect"
	"testing"
)

func TestCoreNodeDNS(t *testing.T) {
	cases := []struct {
		name string
		in   map[string]any
		want map[string]any
	}{
		{"https 不动", map[string]any{"url": "https://1.1.1.1/dns-query"}, map[string]any{"url": "https://1.1.1.1/dns-query"}},
		{"tls IP 默认端口", map[string]any{"url": "tls://1.1.1.1"}, map[string]any{"protocol": "tls", "server": "1.1.1.1"}},
		{"tls 域名 + 端口 + bootstrap", map[string]any{"url": "tls://dns.example:8853", "bootstrap": "8.8.8.8"},
			map[string]any{"protocol": "tls", "server": "dns.example", "port": float64(8853), "bootstrap": "8.8.8.8"}},
		{"tls IPv6", map[string]any{"url": "tls://[2001:db8::1]:853"}, map[string]any{"protocol": "tls", "server": "2001:db8::1", "port": float64(853)}},
		{"大小写", map[string]any{"url": "TLS://1.1.1.1"}, map[string]any{"protocol": "tls", "server": "1.1.1.1"}},
		{"tcp 不动", map[string]any{"url": "tcp://8.8.8.8"}, map[string]any{"url": "tcp://8.8.8.8"}},
		{"已是 core 写法", map[string]any{"protocol": "tls", "server": "1.1.1.1", "url": "tls://x"}, map[string]any{"protocol": "tls", "server": "1.1.1.1", "url": "tls://x"}},
	}
	for _, c := range cases {
		if got := coreNodeDNS(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:got %v,want %v", c.name, got, c.want)
		}
	}
}

func TestSubsForCoreDoesNotMutate(t *testing.T) {
	orig := map[string]any{"id": "a", "nodeDns": map[string]any{"url": "tls://1.1.1.1"}}
	out := subsForCore([]any{orig, "x", map[string]any{"id": "b"}})
	if orig["nodeDns"].(map[string]any)["url"] != "tls://1.1.1.1" {
		t.Fatal("改了传入的 map")
	}
	got := out[0].(map[string]any)["nodeDns"].(map[string]any)
	if got["protocol"] != "tls" || got["server"] != "1.1.1.1" {
		t.Fatalf("没转换:%v", got)
	}
	if out[1] != "x" || out[2].(map[string]any)["id"] != "b" {
		t.Fatalf("其它项被改动:%v", out)
	}
}
