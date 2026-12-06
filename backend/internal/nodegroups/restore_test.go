package nodegroups

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
	"github.com/timeflysoon/Open-Box/backend/internal/sub"
	"github.com/timeflysoon/Open-Box/backend/internal/subs"
)

// fakeCore 不改动输入(规范化是核心的事,这里只测服务层的流程);dropped 可以注入。
type fakeCore struct {
	dropped []Dropped
	normErr error
}

func (f fakeCore) NormalizeGroups(_ context.Context, g []any) ([]any, error) { return g, f.normErr }
func (f fakeCore) EmitGroups(context.Context, []any, []any) ([]Dropped, error) {
	return f.dropped, nil
}

type fakeCat struct{ nodes []string }

func (f fakeCat) Catalog(context.Context) ([]subs.Record, []subs.CatalogNode, error) {
	out := []subs.CatalogNode{}
	for _, n := range f.nodes {
		out = append(out, subs.CatalogNode{SubscriptionID: "s", SubscriptionName: "S", Node: sub.Node{Tag: n}})
	}
	return []subs.Record{{ID: "s", Name: "S", Enabled: true}}, out, nil
}

func grp(id, name string, members ...any) map[string]any {
	if members == nil {
		members = []any{}
	}
	return map[string]any{"id": id, "name": name, "type": "selector", "mode": "static", "members": members, "enabled": true}
}

func newRestoreSvc(t *testing.T, core Core, nodes ...string) (*Service, *store.Store) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// 测试结束关掉共享连接:Windows 上不关会让 t.TempDir 清理撞上文件占用
	t.Cleanup(func() { _ = st.Close() })
	return New(st, core, fakeCat{nodes: nodes}, nil), st
}

func TestCheckRestoreValidatesWithoutWriting(t *testing.T) {
	s, st := newRestoreSvc(t, fakeCore{})
	tags := map[string]bool{"节点甲": true}
	if _, err := s.CheckRestore(context.Background(), []any{grp("g1", "组一", "节点甲")}, tags); err != nil {
		t.Fatal(err)
	}
	if ok, _ := st.Load(fileGroups, &groupsFile{}); ok {
		t.Fatal("CheckRestore 不该写盘")
	}
	cases := map[string][]any{
		"组名为空":     {grp("g1", "  ")},
		"组名重复":     {grp("g1", "A"), grp("g2", "A")},
		"与节点重名":    {grp("g1", "节点甲")},
		"组名太长":     {grp("g1", strings.Repeat("长", MaxNameRunes+1))},
		"不是对象":     {"x"},
		"组太多":      make([]any, MaxGroups+1),
		"组里混进了非对象": {grp("g1", "ok"), 5},
	}
	for name, in := range cases {
		if name == "组太多" {
			for i := range in {
				in[i] = grp("g", "x")
			}
		}
		_, err := s.CheckRestore(context.Background(), in, tags)
		var ie *InputError
		if !errors.As(err, &ie) {
			t.Errorf("%s: 应是 InputError,得到 %v", name, err)
		}
	}
}

func TestCheckRestoreWithoutCoreIsUnavailable(t *testing.T) {
	s, _ := newRestoreSvc(t, nil)
	if _, err := s.CheckRestore(context.Background(), []any{}, nil); !errors.Is(err, ErrCoreUnavailable) {
		t.Fatalf("没有核心应报 ErrCoreUnavailable: %v", err)
	}
	if _, err := s.Restore(context.Background(), []any{}); !errors.Is(err, ErrCoreUnavailable) {
		t.Fatalf("Restore 也一样: %v", err)
	}
}

func TestRestoreWritesWholeFileWithoutRenameMigration(t *testing.T) {
	s, _ := newRestoreSvc(t, fakeCore{dropped: []Dropped{{Name: "环", Reason: "cycle"}}}, "节点甲")
	ctx := context.Background()
	// 旧档:g1 叫「旧名」。Save 会因为 g1 改名而把别的组里的「旧名」改成新名;Restore 不该这么做。
	if _, err := s.Save(ctx, []any{grp("g1", "旧名"), grp("g2", "二", "旧名")}); err != nil {
		t.Fatal(err)
	}
	file := []any{grp("g1", "新名"), grp("g2", "二", "旧名", "节点甲", "不存在的")}
	res, err := s.Restore(ctx, file)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := s.Groups(ctx)
	if !reflect.DeepEqual(got, file) {
		t.Fatalf("应原样整份写入: %v", got)
	}
	if len(res.Renamed) != 0 {
		t.Fatalf("Restore 不做改名迁移: %+v", res.Renamed)
	}
	if len(res.Dropped) != 1 || res.Dropped[0].Name != "环" {
		t.Fatalf("被丢弃的组要如实报告: %+v", res.Dropped)
	}
	if len(res.Dangling) != 1 || res.Dangling[0].Name != "二" || !reflect.DeepEqual(res.Dangling[0].Members, []string{"旧名", "不存在的"}) {
		t.Fatalf("悬空成员要如实报告(旧名既不是节点也不是组了): %+v", res.Dangling)
	}
}

func TestRestoreRejectedChangesNothing(t *testing.T) {
	s, _ := newRestoreSvc(t, fakeCore{}, "节点甲")
	ctx := context.Background()
	if _, err := s.Save(ctx, []any{grp("g1", "原有")}); err != nil {
		t.Fatal(err)
	}
	_, err := s.Restore(ctx, []any{grp("g9", "节点甲")}) // 与现有节点重名
	var ie *InputError
	if !errors.As(err, &ie) {
		t.Fatalf("应被拒绝: %v", err)
	}
	got, _ := s.Groups(ctx)
	if len(got) != 1 || got[0].(map[string]any)["name"] != "原有" {
		t.Fatalf("被拒绝后原有节点组不该变: %v", got)
	}
}

func TestSaveStillMigratesRenames(t *testing.T) {
	s, _ := newRestoreSvc(t, fakeCore{})
	ctx := context.Background()
	if _, err := s.Save(ctx, []any{grp("g1", "旧名"), grp("g2", "二", "旧名")}); err != nil {
		t.Fatal(err)
	}
	res, err := s.Save(ctx, []any{grp("g1", "新名"), grp("g2", "二", "旧名")})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Renamed) != 1 || res.Renamed[0].To != "新名" {
		t.Fatalf("Save 应继续做改名迁移: %+v", res.Renamed)
	}
	if m := res.Groups[1].(map[string]any)["members"].([]any); len(m) != 1 || m[0] != "新名" {
		t.Fatalf("g2 里的引用应跟着改: %v", m)
	}
}

// 全新安装第一次读节点组:把上游的默认组(所有-自动 / 所有-手动 + 内置直连 / 拒绝)
// 规范化后落盘,而不是每次现编。与上游 store/openbox-store.mjs 的 getGroups 一致。
func TestFirstGetSeedsDefaultGroups(t *testing.T) {
	s, st := newRestoreSvc(t, fakeCore{}, "节点甲")
	ctx := context.Background()
	if ok, _ := st.Load(fileGroups, &groupsFile{}); ok {
		t.Fatal("一开始不该有存档")
	}
	got, err := s.Groups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, g := range got {
		names = append(names, g.(map[string]any)["name"].(string))
	}
	if len(names) != 2 || names[0] != "所有-自动" || names[1] != "所有-手动" {
		t.Fatalf("默认组应是上游那两条,得到 %v", names)
	}
	var disk []any
	if ok, _ := st.Load(fileGroups, &disk); !ok {
		t.Fatal("第一次读之后应把默认组落盘(上游 getGroups 就是第一次读取时写回)")
	}
	// JSON 往返会把 int 变成 float64,tolerance 之类不能直接 DeepEqual。
	a, _ := json.Marshal(disk)
	b, _ := json.Marshal(got)
	if string(a) != string(b) {
		t.Fatalf("落盘内容应与返回的一致:\n disk=%s\n got=%s", a, b)
	}
}
