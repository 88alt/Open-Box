package bandwidth

import (
	"encoding/json"
	"testing"
)

func TestSettingsJSONOnlyExplicitUnitAndStartHour(t *testing.T) {
	s, err := NormalizeSettings(map[string]any{
		"intervalHours": float64(12), "maxDownloadMB": float64(64), "endpoint": "cloudflare",
	})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(s)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if _, has := m["intervalUnit"]; has {
		t.Fatalf("未显式给出 intervalUnit 不应输出默认: %s", b)
	}
	if _, has := m["startHour"]; has {
		t.Fatalf("未显式给出 startHour 不应输出默认: %s", b)
	}
	s2, err := NormalizeSettings(map[string]any{
		"intervalHours": float64(24), "intervalUnit": "days", "startHour": float64(4),
	})
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := json.Marshal(s2)
	var m2 map[string]any
	_ = json.Unmarshal(b2, &m2)
	if m2["intervalUnit"] != "days" || m2["startHour"] != float64(4) {
		t.Fatalf("显式字段应输出: %s", b2)
	}
}
