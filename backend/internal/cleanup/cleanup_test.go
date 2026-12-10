package cleanup

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

type fakeCtl struct {
	statusErr error
	doErr     error
	doRes     system.ActionResult
	// running 是当前状态;stop 成功后置 false
	running bool
	// stick 为真时 stop 之后仍报 running(模拟停不下来)
	stick bool
	// stopClears 为真时,即使 doRes.OK 为假也把 running 置 false。
	// 对应真机:stop 因 procd_kill 的 "ubus call service delete" 返回 "Not found" 而非 0,
	// 但内核本来就不在跑(或已经被停掉)。
	stopClears bool
	// afterStop 是 stop 之后各次状态查询依次返回的值(最后一个值会重复),
	// 用来模拟「内核还在拆表/删路由,查几次才变 inactive」。
	afterStop []bool
	stopped   bool
	calls     []string
	// invalidations 记录被要求清缓存的次数
	invalidations int
}

func (f *fakeCtl) Status(context.Context, string) (system.ServiceInfo, error) {
	if f.statusErr != nil {
		return system.ServiceInfo{}, f.statusErr
	}
	if f.stopped && len(f.afterStop) > 0 {
		v := f.afterStop[0]
		if len(f.afterStop) > 1 {
			f.afterStop = f.afterStop[1:]
		}
		return system.ServiceInfo{Running: v}, nil
	}
	return system.ServiceInfo{Running: f.running}, nil
}

func (f *fakeCtl) Do(_ context.Context, name, action string) (system.ActionResult, error) {
	f.calls = append(f.calls, name+":"+action)
	if f.doErr != nil {
		return system.ActionResult{}, f.doErr
	}
	if action == "stop" {
		f.stopped = true
		if (f.doRes.OK || f.stopClears) && !f.stick {
			f.running = false
		}
	}
	return f.doRes, nil
}

func (f *fakeCtl) InvalidateStatus(string) { f.invalidations++ }

type fakeDNS struct {
	err   error
	calls int
}

func (f *fakeDNS) BeforeKernelStop(context.Context) error {
	f.calls++
	return f.err
}

type fakeVTerm struct {
	err   error
	calls int
	// gotCanceled 记录 Teardown 拿到的 ctx 是否已经被取消。
	// 卸载脚本(timeout 90)与 procd 都是先取消 ctx 再杀进程,这一步不能跟着一起死。
	gotCanceled error
}

func (f *fakeVTerm) Teardown(ctx context.Context) error {
	f.calls++
	f.gotCanceled = ctx.Err()
	return f.err
}

func TestRunStopsEverything(t *testing.T) {
	ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}}
	dns := &fakeDNS{}
	vt := &fakeVTerm{}

	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: dns, VTerm: vt, StopTimeout: -1}).Run(context.Background())
	if err != nil {
		t.Fatalf("不该失败:%v", err)
	}
	if !res.Managed || !res.KernelWasRunning || !res.KernelStopped || !res.DNSReverted || !res.TerminalRemoved {
		t.Fatalf("结果不对:%+v", res)
	}
	if len(ctl.calls) != 1 || ctl.calls[0] != "openbox:stop" {
		t.Fatalf("应该只停一次内核:%v", ctl.calls)
	}
	if dns.calls != 1 || vt.calls != 1 {
		t.Fatalf("DNS 撤销 %d 次、拆终端 %d 次,都该是 1", dns.calls, vt.calls)
	}
}

// 内核本来就没跑:不发 stop,但 DNS 接管仍然要撤(dnsmasq 可能还指着内核)
func TestRunRevertsDNSWhenKernelAlreadyStopped(t *testing.T) {
	ctl := &fakeCtl{running: false}
	dns := &fakeDNS{}

	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: dns, StopTimeout: -1}).Run(context.Background())
	if err != nil {
		t.Fatalf("不该失败:%v", err)
	}
	if res.KernelWasRunning || !res.KernelStopped || !res.DNSReverted {
		t.Fatalf("结果不对:%+v", res)
	}
	if len(ctl.calls) != 0 {
		t.Fatalf("内核没跑就不该发命令:%v", ctl.calls)
	}
	if dns.calls != 1 {
		t.Fatalf("DNS 该撤销 1 次,实际 %d", dns.calls)
	}
}

// 没有服务管理器(开发机 / 容器):跳过内核那两步,不算失败,DNS 与虚拟终端照做
func TestRunWithoutInit(t *testing.T) {
	ctl := &fakeCtl{statusErr: system.ErrNoInit}
	dns := &fakeDNS{}
	vt := &fakeVTerm{}

	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: dns, VTerm: vt, StopTimeout: -1}).Run(context.Background())
	if err != nil {
		t.Fatalf("没有服务管理器不该算失败:%v", err)
	}
	if res.Managed || res.KernelStopped {
		t.Fatalf("管不了内核时这两个应为 false:%+v", res)
	}
	if !res.DNSReverted || !res.TerminalRemoved {
		t.Fatalf("DNS 与终端仍该处理:%+v", res)
	}
	if len(ctl.calls) != 0 {
		t.Fatalf("不该发命令:%v", ctl.calls)
	}
}

// DNS 撤销失败:内核照停、终端照拆,原因合并上报。
// 旧写法在这里直接 return,拆终端被跳过,正好留下 netns/veth——本子命令存在的理由。
func TestRunKeepsGoingAfterDNSFailure(t *testing.T) {
	ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}}
	dns := &fakeDNS{err: errors.New("dnsmasq 起不来")}
	vt := &fakeVTerm{}

	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: dns, VTerm: vt, StopTimeout: -1}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "dnsmasq 起不来") {
		t.Fatalf("应该带着原因失败,实际 %v", err)
	}
	if res.DNSReverted {
		t.Fatalf("DNS 没撤成功不该置 true:%+v", res)
	}
	if len(ctl.calls) != 1 || ctl.calls[0] != "openbox:stop" {
		t.Fatalf("DNS 失败也要停内核:%v", ctl.calls)
	}
	if vt.calls != 1 || !res.TerminalRemoved {
		t.Fatalf("DNS 失败也必须拆终端,实际拆了 %d 次:%+v", vt.calls, res)
	}
}

// 内核停不下来(等满预算仍 running):终端照样拆,两个错误一起报
func TestRunTearsDownTerminalWhenKernelStuck(t *testing.T) {
	ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}, stick: true}
	vt := &fakeVTerm{}

	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, VTerm: vt, StopTimeout: 100 * time.Millisecond}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "仍在运行") {
		t.Fatalf("应该报仍在运行,实际 %v", err)
	}
	if vt.calls != 1 || !res.TerminalRemoved {
		t.Fatalf("内核停不下来也要拆终端,实际拆了 %d 次:%+v", vt.calls, res)
	}
}

// 调用方的 ctx 已经取消:拆终端仍要拿到一个没被取消的 ctx(卸载侧 timeout 90 会先取消再杀进程)
func TestRunTearsDownTerminalAfterContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	vt := &fakeVTerm{}

	res, _ := (&Service{DNS: &fakeDNS{}, VTerm: vt, StopTimeout: -1}).Run(ctx)
	if vt.calls != 1 || !res.TerminalRemoved {
		t.Fatalf("ctx 取消了也要拆终端,实际拆了 %d 次:%+v", vt.calls, res)
	}
	if vt.gotCanceled != nil {
		t.Fatalf("拆终端拿到的 ctx 不该是已取消的:%v", vt.gotCanceled)
	}
}

func TestRunStopFailures(t *testing.T) {
	t.Run("命令根本起不来", func(t *testing.T) {
		ctl := &fakeCtl{running: true, doErr: errors.New("init.d 不存在")}
		_, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, StopTimeout: -1}).Run(context.Background())
		if err == nil || !strings.Contains(err.Error(), "停止内核失败") {
			t.Fatalf("应该报停止失败,实际 %v", err)
		}
	})
	// 真机 2026-12-03:stop 走 procd_kill -> `ubus call service delete`,内核没注册时返回
	// "Command failed: Not found",退出码非 0,但内核本来就不在跑。这种不能算失败:
	// 旧代码在这里直接中止,导致卸载脚本连虚拟终端都不拆。
	t.Run("退出码非 0 但内核确实停了", func(t *testing.T) {
		ctl := &fakeCtl{running: true, stopClears: true, doRes: system.ActionResult{Code: 1, Stderr: "Command failed: Not found"}}
		res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, VTerm: &fakeVTerm{}, StopTimeout: -1}).Run(context.Background())
		if err != nil {
			t.Fatalf("内核已停就不该失败:%v", err)
		}
		if !res.KernelStopped || !res.TerminalRemoved {
			t.Fatalf("后续步骤应该照做:%+v", res)
		}
	})
	t.Run("停了还在跑", func(t *testing.T) {
		ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}, stick: true}
		_, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, StopTimeout: -1}).Run(context.Background())
		if err == nil || !strings.Contains(err.Error(), "仍在运行") {
			t.Fatalf("应该报仍在运行,实际 %v", err)
		}
	})
}

// 停止要等内核真的退出:procd 收到 delete 只发 SIGTERM 就返回,内核还在拆 nft 表、
// 删路由和 tun 网卡。查一次就判「仍在运行」是误判。
func TestRunWaitsForKernelToExit(t *testing.T) {
	ctl := &fakeCtl{
		running:   true,
		doRes:     system.ActionResult{OK: true},
		afterStop: []bool{true, true, false}, // 前两次还在收尾,第三次才退出
	}
	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, StopTimeout: time.Second}).Run(context.Background())
	if err != nil {
		t.Fatalf("等到了就不该失败:%v", err)
	}
	if !res.KernelStopped {
		t.Fatalf("应该确认内核已停:%+v", res)
	}
	if ctl.invalidations == 0 {
		t.Fatalf("核对前必须清状态缓存,否则会读到停止前的旧值")
	}
}

// 等满预算仍是 running 才报错(真的停不下来)
func TestRunKernelStuckAfterWaiting(t *testing.T) {
	ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}, stick: true}
	_, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, StopTimeout: 300 * time.Millisecond}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "仍在运行") {
		t.Fatalf("应该报仍在运行,实际 %v", err)
	}
}

// ctx 先到期:不该白等到预算用尽,也不该把它当成功
func TestRunStopRespectsContextDeadline(t *testing.T) {
	ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}, stick: true}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := (&Service{Services: ctl, CoreService: "openbox", DNS: &fakeDNS{}, StopTimeout: 30 * time.Second}).Run(ctx)
	if err == nil {
		t.Fatalf("内核没停就应该报错")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("ctx 到期后不该继续等,实际等了 %s", elapsed)
	}
}

// 拆终端失败:前面两步已经做了,如实报错
func TestRunTerminalFailure(t *testing.T) {
	ctl := &fakeCtl{running: true, doRes: system.ActionResult{OK: true}}
	dns := &fakeDNS{}
	vt := &fakeVTerm{err: errors.New("ip 命令失败")}

	res, err := (&Service{Services: ctl, CoreService: "openbox", DNS: dns, VTerm: vt, StopTimeout: -1}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "ip 命令失败") {
		t.Fatalf("应该带着原因失败,实际 %v", err)
	}
	if !res.DNSReverted || !res.KernelStopped {
		t.Fatalf("失败前做过的事要如实反映:%+v", res)
	}
}

// 什么都不接(纯本地跑):不 panic、不报错
func TestRunNothingConfigured(t *testing.T) {
	res, err := (&Service{StopTimeout: -1}).Run(context.Background())
	if err != nil {
		t.Fatalf("不该失败:%v", err)
	}
	if res.Managed || res.DNSReverted || res.TerminalRemoved {
		t.Fatalf("什么都没接时结果应为空:%+v", res)
	}
}

type hangDNS struct{ release chan struct{} }

// 故意无视 ctx:模拟被取消后仍不返回的外部命令。
func (h hangDNS) BeforeKernelStop(context.Context) error { <-h.release; return nil }

// DNS 那一步卡死且不理会取消:仍然要走到拆终端。
func TestRunTearsDownTerminalWhenDNSHangs(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	vt := &fakeVTerm{}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	res, err := (&Service{DNS: hangDNS{release}, VTerm: vt}).Run(ctx)
	if err == nil || res.DNSReverted {
		t.Fatalf("卡死的 DNS 步骤应当报错:res=%+v err=%v", res, err)
	}
	if vt.calls != 1 || !res.TerminalRemoved || vt.gotCanceled != nil {
		t.Fatalf("拆终端没有照常执行:calls=%d ctxErr=%v", vt.calls, vt.gotCanceled)
	}
}

// 各步预算之和必须小于卸载脚本的 timeout 90:没有 timeout 命令的系统上,
// 只有这一步能保证 cleanup 在脚本放弃之前把终端拆掉。
func TestStepBudgetsFitScriptTimeout(t *testing.T) {
	sum := statusBudget + dnsBudget + kernelBudget + teardownBudget + 3*stepGrace
	if sum >= 90*time.Second {
		t.Fatalf("各步预算合计 %v 已够到脚本的 90 秒上限", sum)
	}
}
