package singbox

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 入口旁路文件必须和配置一起生效:服务脚本在内核启动前读它。
//
// 回滚不碰它:上游 rollbackToDirect 只停内核、还原 dnsmasq、撤代理侧防火墙,入口规则和配置
// 一起留在盘上(同样留新的),下次启动仍是配套的一对。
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
