package singbox

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 入口旁路文件必须和配置一起生效:服务脚本在内核启动前读它。
func TestDeployWritesEntryBypass(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.EntryFile = filepath.Join(d.ConfigDir, "entry-bypass.nft")
	d.Build = &fakeBuild{built: &Built{Config: map[string]any{"marker": "new"},
		Entry: "chain entry_bypass_in {\n\tmeta l4proto { tcp, udp } th dport { 22 } meta mark set meta mark or 0x02000000\n}"}}

	res := d.Deploy(context.Background())
	if !res.OK {
		t.Fatalf("部署应当成功: %+v", res)
	}
	b, err := os.ReadFile(d.EntryFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "entry_bypass_in") || !strings.HasSuffix(string(b), "\n") {
		t.Fatalf("入口规则内容不对: %q", b)
	}
	if !strings.Contains(svc.callList(), "restart") {
		t.Errorf("应当重启内核: %s", svc.callList())
	}
}

// 这份配置不需要入口规则(没有端口/终端/直连应答)时,旧文件要删掉;
// 留着会让服务脚本下一次启动把上一份规则装回去。
func TestDeployRemovesEntryWhenEmpty(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.EntryFile = filepath.Join(d.ConfigDir, "entry-bypass.nft")
	if err := os.WriteFile(d.EntryFile, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if res := d.Deploy(context.Background()); !res.OK {
		t.Fatalf("部署应当成功: %+v", res)
	}
	if _, err := os.Stat(d.EntryFile); !os.IsNotExist(err) {
		t.Fatalf("空规则应当删掉旧文件: %v", err)
	}
}

// 内核起不来回滚时,入口规则也要换回旧的,不能留下「新规则 + 旧配置」半套。
func TestDeployRollbackRestoresEntry(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "bad"}, svc)
	d.EntryFile = filepath.Join(d.ConfigDir, "entry-bypass.nft")
	if err := os.WriteFile(d.EntryFile, []byte("old-entry\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeCfg(t, d, "old")
	d.Build = &fakeBuild{built: &Built{Config: map[string]any{"marker": "bad"}, Entry: "new-entry"}}

	res := d.Deploy(context.Background())
	if res.OK || !res.RolledBack {
		t.Fatalf("应当回滚: %+v", res)
	}
	b, err := os.ReadFile(d.EntryFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "old-entry\n" {
		t.Fatalf("入口规则没换回去: %q", b)
	}
}

// 部署前没有入口规则,回滚时也不能把这次新写的留在盘上。
func TestDeployRollbackRemovesNewEntry(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "bad"}, svc)
	d.EntryFile = filepath.Join(d.ConfigDir, "entry-bypass.nft")
	writeCfg(t, d, "old")
	d.Build = &fakeBuild{built: &Built{Config: map[string]any{"marker": "bad"}, Entry: "new-entry"}}

	if res := d.Deploy(context.Background()); res.OK || !res.RolledBack {
		t.Fatalf("应当回滚: %+v", res)
	}
	if _, err := os.Stat(d.EntryFile); !os.IsNotExist(err) {
		t.Fatalf("新的入口规则应当删掉: %v", err)
	}
}
