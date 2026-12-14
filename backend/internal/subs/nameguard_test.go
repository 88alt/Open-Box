package subs

import (
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

func TestNameConflictAgainstGroupsAndPolicies(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s := New(st, nil)
	if err := st.Save("groups", []any{map[string]any{"name": "香港-自动"}}); err != nil {
		t.Fatal(err)
	}
	if err := st.Save("profile", map[string]any{"routing": map[string]any{
		"policies": []any{map[string]any{"name": "AI"}}, "fallbackName": "其他",
	}}); err != nil {
		t.Fatal(err)
	}
	nodes := []sub.Node{{Tag: "AI"}}
	if err := s.nameConflict(nodes, "机场", "save"); err == nil {
		t.Fatal("撞站点集应报错")
	}
	nodes = []sub.Node{{Tag: "香港-自动"}}
	if err := s.nameConflict(nodes, "机场", "save"); err == nil {
		t.Fatal("撞节点组应报错")
	}
	nodes = []sub.Node{{Tag: "普通节点"}}
	if err := s.nameConflict(nodes, "机场", "save"); err != nil {
		t.Fatalf("不该报错: %v", err)
	}
}
