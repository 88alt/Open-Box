package singbox

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// 部署的运行时顺序(上游 v0.1.462 system/deploy.mjs 第 4~8 步):
// 落盘 → 接管 DNS(第 5 步)→ 防火墙(第 6 步)→ 重启前预检(第 7 步)→ 重启 → 健康检查 → 开自启。
// 钩子和服务动作都记进同一份事件,按它核对先后。

type events struct{ list []string }

func (e *events) add(s string)   { e.list = append(e.list, s) }
func (e *events) String() string { return strings.Join(e.list, ",") }

// recSvc 把服务调用也记进同一份事件。
func recSvc(ev *events, running bool) *fakeSvc {
	svc := &fakeSvc{running: running}
	svc.doFn = func(action string, n int) (r system.ActionResult, err error, handled bool) {
		ev.add(action)
		return r, nil, false
	}
	return svc
}

func TestDeployOrderMatchesUpstream(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.AfterWrite = func(context.Context) error { ev.add("接管DNS"); return nil }
	d.Firewall = func(context.Context, string) error { ev.add("防火墙"); return nil }
	d.Precheck = func(context.Context) error { ev.add("预检"); return nil }
	res := d.Deploy(context.Background())
	if !res.OK || ev.String() != "接管DNS,防火墙,预检,restart,enable" {
		t.Fatalf("顺序应是 接管DNS → 防火墙 → 预检 → 重启 → 自启:得到 %s %+v", ev, res)
	}
}

// 防火墙要拿到这份配置的 tun 接口名(forward / input 两条规则按它写)。
func TestDeployPassesTunDeviceToFirewall(t *testing.T) {
	cfg := map[string]any{"marker": "new", "inbounds": []any{
		map[string]any{"type": "mixed", "listen_port": float64(7891)},
		map[string]any{"type": "tun", "interface_name": "openbox-tun"},
	}}
	svc := &fakeSvc{running: true}
	d := newDP(t, cfg, svc)
	writeCfg(t, d, "old")
	var got string
	d.Firewall = func(_ context.Context, dev string) error { got = dev; return nil }
	if res := d.Deploy(context.Background()); !res.OK {
		t.Fatalf("%+v", res)
	}
	if got != "openbox-tun" {
		t.Fatalf("防火墙拿到的 tun 设备名 = %q", got)
	}
}

// 接管 DNS 失败 → 回滚到直连(上游:第 5 步出错就走 rollbackToDirect)。
func TestDeployAfterWriteFailureRollsBackToDirect(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.AfterWrite = func(context.Context) error { ev.add("接管DNS"); return errors.New("dnsmasq 起不来") }
	d.Rollback = func(context.Context) (string, bool) { ev.add("回滚"); return "已恢复直连", true }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageError || !res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if ev.String() != "接管DNS,回滚" {
		t.Fatalf("接管失败后应当直接回滚,不再碰防火墙 / 内核: %s", ev)
	}
	if !strings.Contains(res.Message, "接管 DNS 失败") || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%q", res.Message)
	}
}

// 防火墙对齐失败 → 回滚到直连。
func TestDeployFirewallFailureRollsBackToDirect(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.AfterWrite = func(context.Context) error { ev.add("接管DNS"); return nil }
	d.Firewall = func(context.Context, string) error { ev.add("防火墙"); return errors.New("uci commit 失败") }
	d.Rollback = func(context.Context) (string, bool) { ev.add("回滚"); return "已恢复直连", true }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageError || ev.String() != "接管DNS,防火墙,回滚" {
		t.Fatalf("%+v %s", res, ev)
	}
}

// 重启前预检没过(缺 tun 设备)→ 不重启,直接回滚到直连。
func TestDeployPrecheckFailureRollsBackToDirect(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Precheck = func(context.Context) error { ev.add("预检"); return errors.New("系统没有 tun 设备") }
	d.Rollback = func(context.Context) (string, bool) { ev.add("回滚"); return "已恢复直连", true }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageStart || !res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if ev.String() != "预检,回滚" {
		t.Fatalf("预检没过就不该重启: %s", ev)
	}
	if !strings.Contains(res.Message, "tun 设备") {
		t.Fatalf("%q", res.Message)
	}
}

// 第二眼发现内核崩了 → 回滚到直连(不是换回旧配置)。
func TestDeployCrashAtSecondLookRollsBackToDirect(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	crashAt(svc, 3)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Rollback = func(context.Context) (string, bool) { ev.add("回滚"); return "已恢复直连", true }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageVerify || !res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if got := marker(readCfg(t, d)); got != "new" {
		t.Fatalf("回滚是「回直连」,不换回旧配置(上游同一语义): %s", got)
	}
	if ev.String() != "restart,回滚" {
		t.Fatalf("%s", ev)
	}
}

// 回滚没成功时如实说清是哪一步(不能说「已恢复直连」)。
func TestDeployRollbackFailureIsReported(t *testing.T) {
	svc := &fakeSvc{running: true}
	crashAt(svc, 3)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Rollback = func(context.Context) (string, bool) {
		return "恢复直连未完成（restore-dns: dnsmasq 没应答）", false
	}
	res := d.Deploy(context.Background())
	if res.OK || !strings.Contains(res.Message, "恢复直连未完成") || !strings.Contains(res.Message, "dnsmasq 没应答") {
		t.Fatalf("%q", res.Message)
	}
}

// 校验没过:一个文件都不写、内核不动、也不回滚(上游同样在落盘之前返回)。
func TestDeployValidateFailureNoHooksOrRollback(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "BAD"}, svc) // 假 sing-box 见到 BAD 校验失败
	writeCfg(t, d, "old")
	d.AfterWrite = func(context.Context) error { ev.add("接管DNS"); return nil }
	d.Rollback = func(context.Context) (string, bool) { ev.add("回滚"); return "已恢复直连", true }
	res := d.Deploy(context.Background())
	if res.Stage != StageValidate || res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if ev.String() != "" {
		t.Fatalf("校验没过就什么都没碰,不该接管 DNS、也不该回滚: %s", ev)
	}
	if got := marker(readCfg(t, d)); got != "old" {
		t.Fatalf("配置不能被改: %s", got)
	}
}

// 冲突检测无条件执行:内核自己在跑时也照样拦(上游第 1 步)。
func TestDeployConflictCheckRunsEvenWhenRunning(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Conflicts = func(context.Context) ([]string, error) { return []string{"OpenClash"}, nil }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageConflict {
		t.Fatalf("%+v", res)
	}
	if ev.String() != "" {
		t.Fatalf("冲突时不该动服务: %s", ev)
	}
	if !strings.Contains(res.Message, "OpenClash") {
		t.Fatalf("%q", res.Message)
	}
}

// 没有回滚器时至少把内核停掉,并把结果说清楚。
func TestDeployWithoutRollbackStopsKernel(t *testing.T) {
	svc := &fakeSvc{running: true}
	crashAt(svc, 3)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%q", res.Message)
	}
	if !strings.HasSuffix(svc.callList(), "stop") {
		t.Fatalf("至少要停内核: %s", svc.callList())
	}
}

// 配置在「校验过了、还没重启」这段里消失(被清理脚本删了、盘满了写回失败):重启前就报出来,
// procd 会把 start 的返回码吞掉,不主动看一眼只会在 verify 阶段报「内核起不来」。
func TestDeployPrecheckMissingConfig(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Rollback = func(context.Context) (string, bool) { return "已恢复直连", true }
	// 第 6 步(防火墙)紧跟第 7 步(预检):借它把配置删掉,模拟这段窗口里文件没了
	d.Firewall = func(context.Context, string) error { return os.Remove(d.configPath()) }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageStart || !strings.Contains(res.Message, "二进制或配置文件缺失") {
		t.Fatalf("%+v", res)
	}
	if svc.callList() != "" {
		t.Fatalf("缺配置文件就不该重启: %s", svc.callList())
	}
	if !res.RolledBack {
		t.Fatalf("预检失败也要回滚: %+v", res)
	}
}

// 首次部署(没有旧配置)也走同一套顺序。
func TestDeployFirstTimeOrder(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, false)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.AfterWrite = func(context.Context) error { ev.add("接管DNS"); return nil }
	res := d.Deploy(context.Background())
	if !res.OK || ev.String() != "接管DNS,start,enable" {
		t.Fatalf("%s %+v", ev, res)
	}
	if _, err := os.Stat(d.PrevPath()); !os.IsNotExist(err) {
		t.Fatalf("没有旧配置就不该写备份: %v", err)
	}
}
