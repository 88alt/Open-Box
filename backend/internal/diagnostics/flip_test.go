package diagnostics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildKernelFlip(t *testing.T) {
	dir := t.TempDir()
	if got := BuildKernelFlip(nil, dir); len(got) != 0 {
		t.Fatalf("无元数据应为空: %v", got)
	}
	if got := BuildKernelFlip(map[string]any{}, dir); len(got) != 0 {
		t.Fatalf("mihomo 元数据应为空: %v", got)
	}
	// 开/关文件与旁路文件存在时的诊断形状。
	if err := os.WriteFile(filepath.Join(dir, "obflip-aaa.json"), []byte(`{"version":3,"rules":[{"domain":["obflip-off.invalid"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "obflip-bbb.json"), []byte(`{"version":3,"rules":[{"network":["tcp","udp"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "obflip-byp-geoip-cn.srs"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	meta := map[string]any{"flip": map[string]any{
		"names":         map[string]any{"AI": "obflip-aaa", "其他": "obflip-bbb"},
		"flags":         map[string]any{"obflip-aaa": false, "obflip-bbb": true},
		"bypass":        map[string]any{"geoip-cn": true},
		"bypassContent": map[string]any{"geoip-cn": "trimmed"},
		"bypassMode":    "static",
		"mode":          "hot",
	}}
	got := BuildKernelFlip(meta, dir)
	if got["bypassMode"] != "static" || got["mode"] != "hot" || got["entryMode"] != "" {
		t.Fatalf("标量不对: %v", got)
	}
	flags := got["flags"].([]any)
	if len(flags) != 2 {
		t.Fatalf("flags=%v", flags)
	}
	for _, x := range flags {
		m := x.(map[string]any)
		if m["policy"] == "AI" && (m["meta"] != "off" || m["file"] != "off") {
			t.Fatalf("AI: %v", m)
		}
		if m["policy"] == "其他" && (m["meta"] != "on" || m["file"] != "on") {
			t.Fatalf("其他: %v", m)
		}
	}
	by := got["bypass"].([]any)
	if len(by) != 1 || by[0].(map[string]any)["fileExists"] != true || by[0].(map[string]any)["meta"] != "trimmed" {
		t.Fatalf("bypass=%v", by)
	}
}
