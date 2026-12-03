package store

import (
	"encoding/json"
	"testing"
)

// 用户特别点名的两块数据都住在档案(profile)里:
//   - 「节点端口」    profile.nodePorts
//   - 「不进 FakeIP 的域名」 profile.dns.fakeIpFilter
//
// 这份测试证明它们经 app_storage 存取一轮之后原样还在,
// 而且和官方的 key 是同一个(openbox/profile)。
func TestProfileKeepsNodePortsAndFakeIPFilter(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	// 形状取自真机上官方写的档案结构
	profile := map[string]any{
		"mode": "tun",
		"dns": map[string]any{
			"mode": "fake-ip",
			"fakeIpFilter": map[string]any{
				"enabled": true,
				"mode":    "rule",
				"entries": []any{"example.com", "*.intranet", "10.0.0.0/8"},
			},
		},
		"nodePorts": []any{
			map[string]any{"enabled": true, "node": "🇭🇰香港hkt1-原生", "port": float64(20001), "protocol": "socks"},
			map[string]any{"enabled": false, "node": "🇯🇵日本-谷歌AI", "port": float64(20002), "protocol": "http"},
		},
	}
	if err := s.Save("profile", profile); err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	found, err := s.Load("profile", &got)
	if err != nil || !found {
		t.Fatalf("读回失败: found=%v err=%v", found, err)
	}

	// 节点端口:条目、启用状态、端口号都要在
	ports, ok := got["nodePorts"].([]any)
	if !ok || len(ports) != 2 {
		t.Fatalf("nodePorts 丢了: %#v", got["nodePorts"])
	}
	first, _ := ports[0].(map[string]any)
	if first["node"] != "🇭🇰香港hkt1-原生" || first["port"] != float64(20001) || first["enabled"] != true {
		t.Fatalf("nodePorts 内容不对: %#v", first)
	}
	second, _ := ports[1].(map[string]any)
	if second["enabled"] != false || second["protocol"] != "http" {
		t.Fatalf("nodePorts 第二条不对: %#v", second)
	}

	// 不进 FakeIP 的域名:三层结构都要在
	dns, ok := got["dns"].(map[string]any)
	if !ok {
		t.Fatalf("dns 丢了: %#v", got["dns"])
	}
	filter, ok := dns["fakeIpFilter"].(map[string]any)
	if !ok {
		t.Fatalf("dns.fakeIpFilter 丢了: %#v", dns)
	}
	if filter["enabled"] != true || filter["mode"] != "rule" {
		t.Fatalf("fakeIpFilter 开关/模式不对: %#v", filter)
	}
	entries, _ := filter["entries"].([]any)
	if len(entries) != 3 || entries[0] != "example.com" || entries[2] != "10.0.0.0/8" {
		t.Fatalf("fakeIpFilter.entries 不对: %#v", entries)
	}

	// 落在官方那个 key 上:官方面板读得到 main 存的这两块数据
	raw := RawValue(dir, "profile")
	if raw == "" {
		t.Fatal("openbox/profile 里应该有内容")
	}
	var asMap map[string]any
	if err := json.Unmarshal([]byte(raw), &asMap); err != nil {
		t.Fatalf("openbox/profile 不是合法 JSON: %v", err)
	}
	if _, ok := asMap["nodePorts"]; !ok {
		t.Fatal("openbox/profile 里没有 nodePorts")
	}

	// 档案是覆盖写的:再存一次(不带 nodePorts)也不该留下旧值
	if err := s.Save("profile", map[string]any{"mode": "tun"}); err != nil {
		t.Fatal(err)
	}
	var after map[string]any
	if _, err := s.Load("profile", &after); err != nil {
		t.Fatal(err)
	}
	if _, ok := after["nodePorts"]; ok {
		t.Fatal("整体替换后不该还留着 nodePorts")
	}
}
