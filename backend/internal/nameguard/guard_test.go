package nameguard

import "testing"

func TestCheck(t *testing.T) {
	groups := []any{map[string]any{"name": "香港-自动"}}
	profile := map[string]any{
		"chainProxies": []any{map[string]any{"name": "住宅", "enabled": true}},
		"routing": map[string]any{
			"policies":     []any{map[string]any{"name": "AI"}},
			"fallbackName": "其他",
		},
	}
	cases := []struct {
		name  string
		prof  map[string]any
		nodes []string
		ok    bool
	}{
		{"无冲突", profile, []string{"HK-01"}, true},
		{"链撞节点", profile, []string{"住宅"}, false},
		{"链撞组", map[string]any{"chainProxies": []any{map[string]any{"name": "香港-自动"}}}, nil, false},
		{"站点集撞节点放行", profile, []string{"AI"}, true},
		{"站点集撞链", profile, nil, true}, // AI 与 住宅不撞
	}
	for _, c := range cases {
		if err := Check(c.prof, c.nodes, groups); (err == nil) != c.ok {
			t.Errorf("%s: err=%v", c.name, err)
		}
	}
	// 站点集撞节点组仍要拒绝。
	if err := Check(profile, nil, []any{map[string]any{"name": "AI"}}); err == nil {
		t.Fatal("站点集撞节点组应报错")
	}
	// 链式代理和站点集互撞。
	prof := map[string]any{
		"chainProxies": []any{map[string]any{"name": "X"}},
		"routing":      map[string]any{"policies": []any{map[string]any{"name": "X"}}},
	}
	if err := Check(prof, nil, nil); err == nil {
		t.Fatal("链式代理与站点集同名应报错")
	}
}
