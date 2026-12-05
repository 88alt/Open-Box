package mihomo

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/deploycancel"
)

type cancelFlag struct{ on bool }

func cancelledCtx(f *cancelFlag) context.Context {
	return deploycancel.With(context.Background(), func() bool { return f.on })
}

// 校验通过、还没动系统时被停止:一个文件都不写、内核不动、不回滚
// (与 sing-box 那条同文同义,上游 deploy.mjs 第 3 步之后的检查点)。
func TestMihomoDeployCancelledBeforeWriteLeavesSystemAlone(t *testing.T) {
	_, addr := fakeController(t, "s")
	svc := &fakeSvc{running: true}
	d := newDep(t, svc, testResult(addr, "s"))
	flag := &cancelFlag{}
	old := []byte("old: true\n")
	if err := os.WriteFile(d.Paths.Config, old, 0o600); err != nil {
		t.Fatal(err)
	}
	d.Build = gateBuild{res: testResult(addr, "s"), before: func() { flag.on = true }}

	res := d.Deploy(cancelledCtx(flag))
	if res.OK || res.Stage != MihomoStageCancelled {
		t.Fatalf("%+v", res)
	}
	if res.Message != "部署被「停止」取消,没有改动系统" {
		t.Fatalf("文案要与上游一致:%s", res.Message)
	}
	got, err := os.ReadFile(d.Paths.Config)
	if err != nil || string(got) != string(old) {
		t.Fatalf("正式配置被写了:%s %v", got, err)
	}
	if c := svc.callList(); c != "" {
		t.Fatalf("内核一步都不该动,实际:%s", c)
	}
}

// 防火墙已对齐、内核还没起时被停止:回滚到直连,不留半接管状态。
func TestMihomoDeployCancelledAfterFirewallRollsBack(t *testing.T) {
	_, addr := fakeController(t, "s")
	svc := &fakeSvc{running: true}
	d := newDep(t, svc, testResult(addr, "s"))
	flag := &cancelFlag{}
	rolled := 0
	d.Rollback = func(context.Context) (string, bool) { rolled++; return "已恢复直连", true }
	d.Firewall = func(context.Context, string) error { flag.on = true; return nil }

	res := d.Deploy(cancelledCtx(flag))
	if res.OK || res.Stage != MihomoStageCancelled || !res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if res.Message != "部署被「停止」取消,已恢复直连" {
		t.Fatalf("文案要与上游一致:%s", res.Message)
	}
	if rolled != 1 {
		t.Fatalf("该回滚一次,实际 %d", rolled)
	}
}

// 内核起来之后被停止:不报成功、不开自启、不回滚。
func TestMihomoDeployCancelledAfterStartLeavesKernelToStop(t *testing.T) {
	_, addr := fakeController(t, "s")
	svc := &fakeSvc{running: true}
	d := newDep(t, svc, testResult(addr, "s"))
	flag := &cancelFlag{}
	svc.afterStart = func() { flag.on = true }
	rolled := 0
	d.Rollback = func(context.Context) (string, bool) { rolled++; return "已恢复直连", true }

	res := d.Deploy(cancelledCtx(flag))
	if res.OK || res.Stage != MihomoStageCancelled {
		t.Fatalf("%+v", res)
	}
	if res.Message != "部署被「停止」取消,内核由随后的停止动作处理" {
		t.Fatalf("文案要与上游一致:%s", res.Message)
	}
	if rolled != 0 {
		t.Fatalf("内核已经起了,不该回滚(%d 次)", rolled)
	}
	if strings.Contains(svc.callList(), "enable") {
		t.Fatalf("被取消的部署不该打开开机自启:%s", svc.callList())
	}
}

// gateBuild 在 Build 返回前做一件事(把取消按下),用来模拟「校验前后来了停止」。
type gateBuild struct {
	res    *BuildResult
	before func()
}

func (b gateBuild) BuildMihomo(ctx context.Context) (*BuildResult, error) {
	if b.before != nil {
		b.before()
	}
	return b.res, nil
}
