package singbox

import (
	"context"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/deploycancel"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// 取消判定:hook 里把 flag 打开,后面每个检查点都会看到「被取消」。
type cancelFlag struct{ on bool }

func cancelledCtx(f *cancelFlag) context.Context {
	return deploycancel.With(context.Background(), func() bool { return f.on })
}

// 校验通过、还没动系统时被停止:一个文件都不写,内核不动,也不需要回滚(上游 deploy.mjs 第 3 步
// 之后那个检查点:message 是「部署被「停止」取消,没有改动系统」)。
func TestDeployCancelledBeforeWriteLeavesSystemAlone(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	prev := writeCfg(t, d, "old")
	flag := &cancelFlag{}
	d.Conflicts = func(context.Context) ([]string, error) {
		// 冲突检测之后、校验之前把「停止」按下去:真实场景是停止和部署并发
		flag.on = true
		return nil, nil
	}

	res := d.Deploy(cancelledCtx(flag))
	if res.OK || res.Stage != StageCancelled {
		t.Fatalf("该报 cancelled:%+v", res)
	}
	if res.Message != "部署被「停止」取消,没有改动系统" {
		t.Fatalf("文案要与上游一致:%s", res.Message)
	}
	if res.RolledBack {
		t.Fatal("还没动系统,不该回滚")
	}
	if got := marker(readCfg(t, d)); got != "old" {
		t.Fatalf("正式配置被写了:%s", got)
	}
	if string(prev) == "" {
		t.Fatal("没用上旧配置")
	}
	if c := svc.callList(); c != "" {
		t.Fatalf("内核一步都不该动,实际:%s", c)
	}
}

// DNS / 防火墙已经按新配置改过、内核还没起时被停止:要回滚到直连,不能留半接管状态
// (上游第 6 步之后:message 是「部署被「停止」取消,<rollbackSummary>」)。
func TestDeployCancelledAfterFirewallRollsBack(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	flag := &cancelFlag{}
	firewall := 0
	d.Firewall = func(context.Context, string) error {
		firewall++
		flag.on = true // 防火墙刚对齐完,用户按了停止
		return nil
	}
	rolled := 0
	d.Rollback = func(context.Context) (string, bool) {
		rolled++
		return "已恢复直连", true
	}

	res := d.Deploy(cancelledCtx(flag))
	if res.OK || res.Stage != StageCancelled || !res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if res.Message != "部署被「停止」取消,已恢复直连" {
		t.Fatalf("文案要与上游一致:%s", res.Message)
	}
	if firewall != 1 || rolled != 1 {
		t.Fatalf("防火墙 %d 次、回滚 %d 次", firewall, rolled)
	}
	// 内核一次都没起过(回滚走的是注入的 Rollback,不碰 Service.Do)
	if c := svc.callList(); c != "" {
		t.Fatalf("内核一步都不该动,实际:%s", c)
	}
}

// 内核已经起来之后被停止:不报成功、不开自启、不回滚 —— 内核交给排在后面的停止动作处理
// (上游验证循环里的检查点)。
func TestDeployCancelledAfterStartLeavesKernelToStop(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	flag := &cancelFlag{}
	d.Firewall = func(context.Context, string) error { return nil }
	rolled := 0
	d.Rollback = func(context.Context) (string, bool) {
		rolled++
		return "已恢复直连", true
	}
	// 重启成功后就按下停止:验证循环的第一眼就会看到取消
	svc.doFn = func(action string, _ int) (res system.ActionResult, err error, handled bool) {
		if action == "restart" || action == "start" {
			flag.on = true
		}
		return res, err, false
	}

	res := d.Deploy(cancelledCtx(flag))
	if res.OK || res.Stage != StageCancelled {
		t.Fatalf("%+v", res)
	}
	if res.Message != "部署被「停止」取消,内核由随后的停止动作处理" {
		t.Fatalf("文案要与上游一致:%s", res.Message)
	}
	if rolled != 0 {
		t.Fatalf("内核已经起了,不该回滚(%d 次)", rolled)
	}
	for _, c := range strings.Split(svc.callList(), ",") {
		if c == "enable" {
			t.Fatal("被取消的部署不该打开开机自启")
		}
	}
}
