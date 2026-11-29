package mihomo

import "testing"

// 组改名后,快照里的旧组名要迁到新组名,节点名保留。
func TestRenameSelectionsMovesKey(t *testing.T) {
	sel := map[string]any{"旧组名": "节点A", "别的组": "节点B"}
	got := RenameSelections(sel, [][2]string{{"旧组名", "新组名"}})
	if got == nil {
		t.Fatal("应该发生迁移")
	}
	if v, ok := got["新组名"]; !ok || v != "节点A" {
		t.Fatalf("新组名没拿到原选择: %v", got)
	}
	if _, ok := got["旧组名"]; ok {
		t.Fatalf("旧组名应被删除: %v", got)
	}
	if v := got["别的组"]; v != "节点B" {
		t.Fatalf("无关组不该被动: %v", got)
	}
}

// 新组名已经有选择时,不覆盖用户在新名字下选过的值。
func TestRenameSelectionsKeepsExistingTarget(t *testing.T) {
	sel := map[string]any{"旧组名": "节点A", "新组名": "用户后来选的"}
	got := RenameSelections(sel, [][2]string{{"旧组名", "新组名"}})
	if got == nil {
		t.Fatal("旧键应被删除(也算变化)")
	}
	if v := got["新组名"]; v != "用户后来选的" {
		t.Fatalf("不该覆盖已有值: %v", v)
	}
	if _, ok := got["旧组名"]; ok {
		t.Fatal("旧组名应被删除")
	}
}

// 链式改名 a→b、b→c:值要一路带到 c。
func TestRenameSelectionsChained(t *testing.T) {
	sel := map[string]any{"a": "节点X"}
	got := RenameSelections(sel, [][2]string{{"a", "b"}, {"b", "c"}})
	if got == nil {
		t.Fatal("应该发生迁移")
	}
	if v := got["c"]; v != "节点X" {
		t.Fatalf("链式改名没带到最终名字: %v", got)
	}
	if _, ok := got["a"]; ok {
		t.Fatal("a 应被删除")
	}
	if _, ok := got["b"]; ok {
		t.Fatal("b 应被删除(已迁到 c)")
	}
}

// 没有任何匹配 / 空输入 / 同进同出 —— 不应该报「有变化」。
func TestRenameSelectionsNoChange(t *testing.T) {
	if got := RenameSelections(map[string]any{"x": "n"}, [][2]string{{"没这个组", "新"}}); got != nil {
		t.Fatalf("没匹配不该返回结果: %v", got)
	}
	if got := RenameSelections(nil, [][2]string{{"a", "b"}}); got != nil {
		t.Fatalf("空快照不该有变化: %v", got)
	}
	if got := RenameSelections(map[string]any{"a": "n"}, nil); got != nil {
		t.Fatalf("没有改名不该有变化: %v", got)
	}
	if got := RenameSelections(map[string]any{"a": "n"}, [][2]string{{"a", "a"}}); got != nil {
		t.Fatalf("同名不该算变化: %v", got)
	}
}
