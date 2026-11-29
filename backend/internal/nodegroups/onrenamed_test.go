package nodegroups

import "testing"

// 回调必须是「设置之后才生效」且可被替换;不设置时行为与以前一致(为 nil)。
// 这里只验接线本身——真正的保存/改名流程依赖 Core 的 EmitGroups,由 mihomo 侧的
// RenameSelections 测试覆盖迁移逻辑。
func TestSetOnRenamed(t *testing.T) {
	s := &Service{}
	if s.onRenamed != nil {
		t.Fatal("新建时应该是 nil(不影响既有行为)")
	}
	var got []Renamed
	s.SetOnRenamed(func(r []Renamed) { got = r })
	if s.onRenamed == nil {
		t.Fatal("设置后应非 nil")
	}
	s.onRenamed([]Renamed{{From: "a", To: "b"}})
	if len(got) != 1 || got[0].From != "a" || got[0].To != "b" {
		t.Fatalf("回调没被正确调用: %+v", got)
	}
}
