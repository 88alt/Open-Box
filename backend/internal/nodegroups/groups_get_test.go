package nodegroups

import (
	"context"
	"testing"
)

func TestGetFillsBuiltinDefaultsWithoutSaving(t *testing.T) {
	s, st := newRestoreSvc(t, fakeCore{})
	stored := []any{
		map[string]any{"id": "builtin-direct", "name": "直连", "kind": "direct", "type": "selector", "enabled": true, "members": []any{}},
		map[string]any{"id": "g1", "name": "组一", "type": "selector", "iconScale": 5, "keywordMode": "and", "enabled": true, "members": []any{}},
	}
	if err := st.Save(fileGroups, stored); err != nil {
		t.Fatal(err)
	}
	p, err := s.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Groups) != 2 {
		t.Fatalf("groups=%v", p.Groups)
	}
	g0 := p.Groups[0].(map[string]any)
	if g0["iconScale"] != 0 || g0["keywordMode"] != "or" {
		t.Fatalf("缺省内置组应补默认: %v", g0)
	}
	g1 := p.Groups[1].(map[string]any)
	if g1["iconScale"] != float64(5) || g1["keywordMode"] != "and" {
		t.Fatalf("已有值不应被覆盖: %v", g1)
	}
	var raw []any
	if ok, _ := st.Load(fileGroups, &raw); !ok || len(raw) != 2 {
		t.Fatalf("raw=%v", raw)
	}
	m := raw[0].(map[string]any)
	if _, has := m["iconScale"]; has {
		t.Fatalf("Get 不应改写存储: %v", m)
	}
}
