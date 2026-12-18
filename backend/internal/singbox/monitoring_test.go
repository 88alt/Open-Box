package singbox

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMonitoringSnapshot(t *testing.T) {
	cfg := map[string]any{
		"dns": map[string]any{
			"servers": []any{
				map[string]any{"type": "udp", "server": "223.5.5.5", "tag": "dns-direct"},
				map[string]any{"type": "fakeip", "tag": "dns-fakeip", "inet4_range": "198.19.0.0/16"},
			},
		},
		"outbounds": []any{
			map[string]any{"tag": "直连", "type": "direct"},
			map[string]any{"tag": "所有-手动", "type": "selector", "default": "直连", "outbounds": []any{"直连"}},
			map[string]any{"tag": "Speed", "type": "selector", "default": "所有-手动", "outbounds": []any{"直连"}},
			map[string]any{"tag": "节点A", "type": "anytls", "server": "a.example",
				"domain_resolver": map[string]any{"server": "dns-sub-x", "strategy": "prefer_ipv4"}},
			map[string]any{"tag": "dnsmasq", "type": "direct", "bind_interface": "lo"},
		},
		"route": map[string]any{
			"default_domain_resolver": "dns-direct",
			"final":                   "其他",
		},
	}
	groups := []any{
		map[string]any{"name": "直连"},
		map[string]any{"name": "所有-手动"},
	}
	nodes := []any{map[string]any{"tag": "节点A"}}
	got := MonitoringSnapshot(cfg, groups, nodes)
	raw, _ := json.Marshal(got)
	want := `{"dns":{"servers":[{"server":"223.5.5.5","tag":"dns-direct","type":"udp"},{"inet4_range":"198.19.0.0/16","tag":"dns-fakeip","type":"fakeip"}]},` +
		`"outbounds":[{"tag":"直连","type":"direct"},{"outbounds":["直连"],"tag":"所有-手动","type":"selector"},` +
		`{"domain_resolver":"dns-sub-x","server":"a.example","tag":"节点A","type":"anytls"}],` +
		`"route":{"default_domain_resolver":"dns-direct"}}`
	var wantAny map[string]any
	if err := json.Unmarshal([]byte(want), &wantAny); err != nil {
		t.Fatal(err)
	}
	var gotAny map[string]any
	_ = json.Unmarshal(raw, &gotAny)
	if !reflect.DeepEqual(gotAny, wantAny) {
		t.Fatalf("monitoring 投影不符:\n got=%s\nwant=%s", raw, want)
	}
}
