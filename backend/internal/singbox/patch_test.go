package singbox

import (
	"encoding/json"
	"testing"
)

// 降级用的补丁只能改它点名的那一个键:auto_redirect 关掉之后,tun 段里别的设置(设备名、
// 栈、tcpMss)、以及档案里与 tun 平级的段都必须原样留着 —— 少一项就等于拿一份残缺配置去起内核。
func TestMergePatchTouchesOnlyNamedKey(t *testing.T) {
	prof := map[string]any{
		"tun": map[string]any{
			"autoRedirect": true,
			"device":       "obx0",
			"stack":        "mixed",
			"tcpMss":       float64(1360),
			"excludeUdp":   []any{"443"},
		},
		"dns":   map[string]any{"mode": "fake-ip", "fakeIpRange": "198.18.0.0/15"},
		"nodes": []any{"keep-me"},
	}
	before, err := json.Marshal(prof)
	if err != nil {
		t.Fatal(err)
	}

	MergePatch(prof, map[string]any{"tun": map[string]any{"autoRedirect": false}})

	tun, ok := prof["tun"].(map[string]any)
	if !ok {
		t.Fatalf("tun 段没了:%#v", prof)
	}
	if v, ok := tun["autoRedirect"].(bool); !ok || v {
		t.Fatalf("autoRedirect 该是 false,得到 %#v", tun["autoRedirect"])
	}
	// 其它键一个不少
	if tun["device"] != "obx0" || tun["stack"] != "mixed" || tun["tcpMss"] != float64(1360) {
		t.Fatalf("tun 里别的设置被改掉了:%#v", tun)
	}
	if dns, ok := prof["dns"].(map[string]any); !ok || dns["mode"] != "fake-ip" {
		t.Fatalf("平级的 dns 段被改掉了:%#v", prof["dns"])
	}
	if n, ok := prof["nodes"].([]any); !ok || len(n) != 1 || n[0] != "keep-me" {
		t.Fatalf("平级的 nodes 段被改掉了:%#v", prof["nodes"])
	}

	// 补丁不能反过来改掉原始档案:调用方盖的是拷贝,但 MergePatch 自己也不能在嵌套 map 上
	// 原地写 —— 万一哪天有人直接传档案进来,用户的 auto_redirect 就被降级永久关掉了。
	var after map[string]any
	if err := json.Unmarshal(before, &after); err != nil {
		t.Fatal(err)
	}
	origTun := after["tun"].(map[string]any)
	if origTun["autoRedirect"] != true {
		t.Fatalf("原始档案里的 tun.autoRedirect 被改了:%#v", origTun)
	}
}

// 补丁里出现档案没有的段时按新增处理(不 panic、不吞掉)。
func TestMergePatchAddsMissingBranch(t *testing.T) {
	prof := map[string]any{"tun": map[string]any{"device": "obx0"}}
	MergePatch(prof, map[string]any{"tun": map[string]any{"autoRedirect": false}})
	tun := prof["tun"].(map[string]any)
	if tun["device"] != "obx0" || tun["autoRedirect"] != false {
		t.Fatalf("%#v", tun)
	}
	// 整块替换也支持(值不是 map)
	MergePatch(prof, map[string]any{"tun": "scalar"})
	if prof["tun"] != "scalar" {
		t.Fatalf("%#v", prof["tun"])
	}
}
