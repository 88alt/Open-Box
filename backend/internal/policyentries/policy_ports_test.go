package policyentries

import (
	"context"
	"reflect"
	"testing"
)

// 站点集的端口条件要列成 port 条目,与前置自定义分流的端口行同一档(v0.1.500)。
func TestPolicyPortsAsEntries(t *testing.T) {
	rt, _ := policyRouting()
	rt.Policies = []Policy{{
		Name:  "游戏加速",
		Ports: []string{"51820", "1000-2000"},
	}}
	s := newSvc(rt, fixedLists(""))
	res, err := s.Query(context.Background(), Query{Name: "游戏加速", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{"port", "other", "51820", "custom"},
		{"port", "other", "1000-2000", "custom"},
	}
	if !reflect.DeepEqual(res.Entries, want) {
		t.Fatalf("端口条目不符:\n得到 %+v\n想要 %+v", res.Entries, want)
	}
	if res.Total != 2 {
		t.Errorf("总数应为 2,实际 %d", res.Total)
	}
}

// 没有端口时不产出 port 条目(老档案行为不变)。
func TestPolicyWithoutPortsHasNoPortEntry(t *testing.T) {
	rt, _ := policyRouting()
	rt.Policies = []Policy{{Name: "纯域名", Domain: []string{"a.com"}}}
	s := newSvc(rt, fixedLists(""))
	res, err := s.Query(context.Background(), Query{Name: "纯域名", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range res.Entries {
		if e.Type == "port" {
			t.Fatalf("不该有 port 条目: %+v", res.Entries)
		}
	}
}
