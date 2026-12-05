package singbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// flipCfg 造一份只带两个开关文件和一个普通规则集的已部署配置。
func flipCfg(dir string) map[string]any {
	set := func(tag, name, format string) any {
		return map[string]any{"type": "local", "tag": tag, "format": format, "path": filepath.Join(dir, name)}
	}
	return map[string]any{"route": map[string]any{"rule_set": []any{
		set("obflip-aaa", "obflip-aaa.json", "source"),
		set("obflip-fallback", "obflip-fallback.json", "source"),
		set("geosite-cn", "geosite-cn.srs", "binary"),
	}}}
}

func readFlag(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSelectionsOfOnlyKeepsSelectors(t *testing.T) {
	got := selectionsOf([]KernelProxy{
		{Name: "Google", Type: "Selector", Now: "自有节点"},
		{Name: "自有节点", Type: "Selector", Now: "台湾01"},
		{Name: "自动", Type: "URLTest", Now: "香港01"},
		{Name: "直连", Type: "Direct"},
		{Name: "空组", Type: "Selector"},
	})
	if len(got) != 2 || got["Google"] != "自有节点" || got["自有节点"] != "台湾01" {
		t.Fatalf("selections = %v", got)
	}
}

func TestWriteFlipFlagsOnlyTouchesFlags(t *testing.T) {
	dir := t.TempDir()
	cfg := flipCfg(dir)
	geo := filepath.Join(dir, "geosite-cn.srs")
	if err := os.WriteFile(geo, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, err := (Files{}).WriteFlipFlags(cfg, map[string]bool{"obflip-aaa": true, "obflip-fallback": false})
	if err != nil || len(changed) != 2 {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if readFlag(t, dir, "obflip-aaa.json") != flipFlagOnSource || readFlag(t, dir, "obflip-fallback.json") != flipFlagOffSource {
		t.Fatal("开关内容不对")
	}
	if b, _ := os.ReadFile(geo); string(b) != "keep" {
		t.Fatal("不该动普通规则集")
	}
	// 内容没变:不改写
	changed, err = (Files{}).WriteFlipFlags(cfg, map[string]bool{"obflip-aaa": true, "obflip-fallback": false})
	if err != nil || len(changed) != 0 {
		t.Fatalf("第二次不该改写: changed=%v err=%v", changed, err)
	}
	// flips 里没有的 tag 不动(不知道状态就不猜)
	changed, _ = (Files{}).WriteFlipFlags(cfg, map[string]bool{"obflip-aaa": false})
	if len(changed) != 1 || readFlag(t, dir, "obflip-fallback.json") != flipFlagOffSource {
		t.Fatalf("changed=%v", changed)
	}
}

type flipFixture struct {
	dir     string
	sel     map[string]any
	selErr  error
	flags   map[string]bool
	builds  int
	flushed int
	now     time.Time
}

func (f *flipFixture) syncer() *FlipSyncer {
	return &FlipSyncer{
		Selections: func(context.Context) (map[string]any, error) { return f.sel, f.selErr },
		Build: func(context.Context) (*Built, error) {
			f.builds++
			return &Built{FlipFlags: f.flags}, nil
		},
		Config:      func() (map[string]any, error) { return flipCfg(f.dir), nil },
		AfterChange: func(context.Context) { f.flushed++ },
		now:         func() time.Time { return f.now },
	}
}

func TestFlipSyncerFollowsSelectionChange(t *testing.T) {
	f := &flipFixture{dir: t.TempDir(), now: time.Unix(1000, 0),
		sel:   map[string]any{"Google": "直连"},
		flags: map[string]bool{"obflip-aaa": false, "obflip-fallback": false}}
	s := f.syncer()
	ctx := context.Background()

	s.Tick(ctx) // 第一次:写出初始状态
	if f.builds != 1 || readFlag(t, f.dir, "obflip-aaa.json") != flipFlagOffSource || f.flushed != 1 {
		t.Fatalf("builds=%d flushed=%d", f.builds, f.flushed)
	}
	s.Tick(ctx) // 选择没变:不再装配
	if f.builds != 1 {
		t.Fatalf("选择没变不该重新装配: %d", f.builds)
	}
	// 用户在代理页把 Google 改成走节点:开关翻成「开」,并清一次缓存
	f.sel = map[string]any{"Google": "自有节点"}
	f.flags = map[string]bool{"obflip-aaa": true, "obflip-fallback": false}
	s.Tick(ctx)
	if f.builds != 2 || readFlag(t, f.dir, "obflip-aaa.json") != flipFlagOnSource || f.flushed != 2 {
		t.Fatalf("builds=%d flushed=%d flag=%s", f.builds, f.flushed, readFlag(t, f.dir, "obflip-aaa.json"))
	}
	// 选择变了但开关结果相同(换了个节点):装配了,但没有文件被改写,不清缓存
	f.sel = map[string]any{"Google": "自有节点", "自有节点": "台湾02"}
	s.Tick(ctx)
	if f.builds != 3 || f.flushed != 2 {
		t.Fatalf("builds=%d flushed=%d", f.builds, f.flushed)
	}
}

func TestFlipSyncerResyncsAfterKernelRestart(t *testing.T) {
	f := &flipFixture{dir: t.TempDir(), now: time.Unix(1000, 0),
		sel: map[string]any{"Google": "自有节点"}, flags: map[string]bool{"obflip-aaa": true, "obflip-fallback": false}}
	s := f.syncer()
	ctx := context.Background()
	s.Tick(ctx)
	f.selErr = errors.New("内核没在跑")
	s.Tick(ctx) // 内核停了:不装配
	if f.builds != 1 {
		t.Fatalf("builds=%d", f.builds)
	}
	f.selErr = nil
	s.Tick(ctx) // 内核起来(选择相同):也要重新对一次,开关文件可能是部署时按默认写的
	if f.builds != 2 {
		t.Fatalf("内核重启后应重新同步: builds=%d", f.builds)
	}
}

func TestFlipSyncerBackoffAfterFailure(t *testing.T) {
	f := &flipFixture{dir: t.TempDir(), now: time.Unix(1000, 0), sel: map[string]any{"a": "b"}}
	fails := 0
	s := f.syncer()
	s.Build = func(context.Context) (*Built, error) { fails++; return nil, errors.New("core 不可用") }
	ctx := context.Background()
	s.Tick(ctx)
	s.Tick(ctx) // 退避期内不重试
	if fails != 1 {
		t.Fatalf("fails=%d", fails)
	}
	f.now = f.now.Add(31 * time.Second)
	s.Tick(ctx)
	if fails != 2 {
		t.Fatalf("退避过后应重试: fails=%d", fails)
	}
}

func TestFlipSyncerInactiveAndNoFlipFlags(t *testing.T) {
	f := &flipFixture{dir: t.TempDir(), now: time.Unix(1000, 0), sel: map[string]any{"a": "b"}}
	s := f.syncer()
	s.Active = func() bool { return false }
	s.Tick(context.Background())
	if f.builds != 0 {
		t.Fatal("非 sing-box 内核不该装配")
	}
	s.Active = nil
	f.flags = nil // core 没给 flipFlags:不写
	s.Tick(context.Background())
	if f.flushed != 0 {
		t.Fatal("没有 flipFlags 不该清缓存")
	}
	if _, err := os.Stat(filepath.Join(f.dir, "obflip-aaa.json")); err == nil {
		t.Fatal("没有 flipFlags 不该写文件")
	}
}
