package dnssync

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

type fakeTaker struct {
	onCall     func()
	calls      []string
	syncErrs   []error // 依次返回;用完后返回 nil
	changed    bool
	revertErr  error
	recoverErr error
}

func (f *fakeTaker) Sync(ctx context.Context, mode string) (bool, error) {
	if f.onCall != nil {
		f.onCall()
	}
	f.calls = append(f.calls, "sync:"+mode)
	if len(f.syncErrs) > 0 {
		e := f.syncErrs[0]
		f.syncErrs = f.syncErrs[1:]
		if e != nil {
			return false, e
		}
	}
	return f.changed, nil
}

// SyncBeforeRestart 与 Sync 走同一条路,只是事件名不同:测试按它核对「接管发生在重启之前」。
func (f *fakeTaker) SyncBeforeRestart(ctx context.Context, mode string) (bool, error) {
	if f.onCall != nil {
		f.onCall()
	}
	f.calls = append(f.calls, "sync-before-restart:"+mode)
	if len(f.syncErrs) > 0 {
		e := f.syncErrs[0]
		f.syncErrs = f.syncErrs[1:]
		if e != nil {
			return false, e
		}
	}
	return f.changed, nil
}
func (f *fakeTaker) Revert(ctx context.Context) error {
	f.calls = append(f.calls, "revert")
	return f.revertErr
}
func (f *fakeTaker) Recover(ctx context.Context) error {
	f.calls = append(f.calls, "recover")
	return f.recoverErr
}

func mode(m string, err error) func(context.Context) (string, error) {
	return func(context.Context) (string, error) { return m, err }
}

func newC(tk *fakeTaker, m string) *Coordinator {
	return &Coordinator{Taker: tk, Mode: mode(m, nil), Wait: 200 * time.Millisecond, Poll: 2 * time.Millisecond}
}

func TestBeforeKernelStop(t *testing.T) {
	tk := &fakeTaker{}
	if err := newC(tk, "dnsmasq").BeforeKernelStop(context.Background()); err != nil || fmt.Sprint(tk.calls) != "[revert]" {
		t.Fatalf("%v %v", err, tk.calls)
	}
	tk = &fakeTaker{revertErr: errors.New("删不掉")}
	err := newC(tk, "dnsmasq").BeforeKernelStop(context.Background())
	if err == nil || !strings.Contains(err.Error(), "撤销 DNS 接管失败") || !strings.Contains(err.Error(), "删不掉") {
		t.Fatalf("撤销失败必须报出来,调用方才知道不能再动内核: %v", err)
	}
}

func TestAfterKernelStartModes(t *testing.T) {
	for _, m := range []string{"dnsmasq", "hijack", "off"} {
		tk := &fakeTaker{changed: true}
		res, err := newC(tk, m).AfterKernelStart(context.Background())
		if err != nil || res.Mode != m || !res.Changed || fmt.Sprint(tk.calls) != "[sync:"+m+"]" {
			t.Fatalf("%s: %+v %v %v", m, res, err, tk.calls)
		}
	}
}

func TestAfterKernelStartWaitsForKernelDNS(t *testing.T) {
	down := fmt.Errorf("内核没应答: %w", system.ErrKernelDNSDown)
	tk := &fakeTaker{syncErrs: []error{down, down, nil}, changed: true}
	res, err := newC(tk, "dnsmasq").AfterKernelStart(context.Background())
	if err != nil || !res.Changed || len(tk.calls) != 3 {
		t.Fatalf("内核入站没起来时应重试直到成功: %+v %v %v", res, err, tk.calls)
	}
}

func TestAfterKernelStartGivesUpWhenKernelNeverAnswers(t *testing.T) {
	down := fmt.Errorf("内核没应答: %w", system.ErrKernelDNSDown)
	tk := &fakeTaker{}
	for i := 0; i < 1000; i++ {
		tk.syncErrs = append(tk.syncErrs, down)
	}
	c := newC(tk, "dnsmasq")
	c.Wait = 30 * time.Millisecond
	_, err := c.AfterKernelStart(context.Background())
	if !errors.Is(err, system.ErrKernelDNSDown) {
		t.Fatalf("等不到要把原因交回去: %v", err)
	}
	if len(tk.calls) < 2 || len(tk.calls) > 100 {
		t.Fatalf("应在时限内重试,不是一次就放弃也不是无限: %d 次", len(tk.calls))
	}
}

func TestAfterKernelStartDoesNotRetryOtherErrors(t *testing.T) {
	for _, e := range []error{
		fmt.Errorf("%w:dnsmasq 没在运行", system.ErrTakeoverUnsupported),
		errors.New("接管后 dnsmasq 不再应答 DNS(已自动撤销)"),
	} {
		tk := &fakeTaker{syncErrs: []error{e}}
		_, err := newC(tk, "dnsmasq").AfterKernelStart(context.Background())
		if err == nil || len(tk.calls) != 1 {
			t.Fatalf("不是「内核还没起来」就别重试: %v %v", err, tk.calls)
		}
	}
}

func TestAfterKernelStartModeUnreadableTouchesNothing(t *testing.T) {
	tk := &fakeTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("", errors.New("档案坏了"))}
	_, err := c.AfterKernelStart(context.Background())
	if err == nil || !strings.Contains(err.Error(), "没有改 DNS") || len(tk.calls) != 0 {
		t.Fatalf("读不到模式时不能猜: %v %v", err, tk.calls)
	}
}

func TestAfterKernelStartContextCancelStopsWaiting(t *testing.T) {
	down := fmt.Errorf("x: %w", system.ErrKernelDNSDown)
	tk := &fakeTaker{}
	for i := 0; i < 1000; i++ {
		tk.syncErrs = append(tk.syncErrs, down)
	}
	c := newC(tk, "dnsmasq")
	c.Wait, c.Poll = time.Minute, 50*time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.AfterKernelStart(ctx)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 2*time.Second {
		t.Fatalf("取消后要马上停: %v %v", err, time.Since(start))
	}
}

func TestRecoverOnlyLogs(t *testing.T) {
	tk := &fakeTaker{recoverErr: errors.New("清不掉")}
	newC(tk, "dnsmasq").Recover(context.Background()) // 失败不 panic、不返回,只记日志
	if fmt.Sprint(tk.calls) != "[recover]" {
		t.Fatal(tk.calls)
	}
}

func TestNote(t *testing.T) {
	cases := []struct {
		res  Result
		err  error
		want string // 子串;空 = 必须返回空串
	}{
		{Result{Mode: "dnsmasq", Changed: true}, nil, "转发给内核"},
		{Result{Mode: "hijack", Changed: true}, nil, "已撤销"},
		{Result{Mode: "dnsmasq"}, nil, ""},
		{Result{Mode: "off"}, nil, ""},
		{Result{Mode: "dnsmasq"}, errors.New("没找到 conf-dir"), "没找到 conf-dir"},
	}
	for i, c := range cases {
		got := Note(c.res, c.err)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("#%d: %q 想要含 %q", i, got, c.want)
		}
	}
	if !strings.Contains(Note(Result{}, errors.New("x")), "DNS 保持原样") {
		t.Error("失败的话要明说 DNS 没动")
	}
}

func TestModeFromProfile(t *testing.T) {
	get := func(p map[string]any, err error) func(context.Context) (map[string]any, error) {
		return func(context.Context) (map[string]any, error) { return p, err }
	}
	for _, m := range []string{"dnsmasq", "hijack", "off"} {
		got, err := ModeFromProfile(get(map[string]any{"dns": map[string]any{"mode": m}}, nil))(context.Background())
		if err != nil || got != m {
			t.Fatalf("%s: %q %v", m, got, err)
		}
	}
	for name, g := range map[string]func(context.Context) (map[string]any, error){
		"读档案失败":      get(nil, errors.New("坏了")),
		"没有 dns":     get(map[string]any{}, nil),
		"没有 mode":    get(map[string]any{"dns": map[string]any{}}, nil),
		"mode 为空":    get(map[string]any{"dns": map[string]any{"mode": ""}}, nil),
		"mode 不是字符串": get(map[string]any{"dns": map[string]any{"mode": 3}}, nil),
	} {
		if got, err := ModeFromProfile(g)(context.Background()); err == nil || got != "" {
			t.Errorf("%s: 不确定就不动,必须返回错误: %q %v", name, got, err)
		}
	}
}

// 部署路径:先写服务脚本的开机状态(上游第 4 步「落盘」里 config.meta.json 和配置一起写),
// 再在重启内核之前接管 DNS(第 5 步)。
func TestBeforeRestartPreparesThenSyncs(t *testing.T) {
	tk := &fakeTaker{changed: true}
	var prepared []string
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Prepare: func(_ context.Context, m string) error {
		prepared = append(prepared, m)
		return nil
	}}
	res, err := c.BeforeRestart(context.Background())
	if err != nil || !res.Changed || res.Mode != "dnsmasq" {
		t.Fatalf("%+v %v", res, err)
	}
	if fmt.Sprint(tk.calls) != "[sync-before-restart:dnsmasq]" {
		t.Fatalf("应当走重启前的那条接管路径: %v", tk.calls)
	}
	if fmt.Sprint(prepared) != "[dnsmasq]" {
		t.Fatalf("开机状态要按 dns.mode 写: %v", prepared)
	}
}

// 顺序:meta 先落盘,再接管 DNS(上游第 4 步 → 第 5 步)。
func TestBeforeRestartOrderMatchesUpstream(t *testing.T) {
	var order []string
	tk := &fakeTaker{changed: true, onCall: func() { order = append(order, "dns") }}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Prepare: func(context.Context, string) error {
		order = append(order, "prepare")
		return nil
	}}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(order) != "[prepare dns]" {
		t.Fatalf("顺序不对: %v", order)
	}
}

// 接管失败要如实返回错误,由调用方回滚到直连;meta 早在接管之前就落了盘(上游同一顺序),
// 所以这里不再要求「失败就不写开机状态」。
func TestBeforeRestartErrorIsReturned(t *testing.T) {
	tk := &fakeTaker{syncErrs: []error{errors.New("dnsmasq 起不来")}}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Prepare: func(context.Context, string) error { return nil }}
	if _, err := c.BeforeRestart(context.Background()); err == nil {
		t.Fatal("接管失败必须返回错误")
	}
}

// 读不到 dns.mode:不动 DNS。
func TestBeforeRestartNoMode(t *testing.T) {
	tk := &fakeTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("", errors.New("档案读不到"))}
	if _, err := c.BeforeRestart(context.Background()); err == nil || len(tk.calls) != 0 {
		t.Fatalf("%v %v", err, tk.calls)
	}
}

// ---- 转发计划:有计划来源时走 ApplyWith(上游 applyDnsTakeover 的 opts),没有才全量转发 ----

type planTaker struct {
	fakeTaker
	inputs []system.TakeoverInput
	res    system.TakeoverResult
	err    error
}

func (p *planTaker) ApplyWith(_ context.Context, in system.TakeoverInput) (system.TakeoverResult, error) {
	p.inputs = append(p.inputs, in)
	p.calls = append(p.calls, "apply-with:"+in.Mode)
	return p.res, p.err
}

func planOf(domains []string, sources []string) func(context.Context) (PlanResult, error) {
	return func(context.Context) (PlanResult, error) {
		return PlanResult{
			Input: system.TakeoverInput{
				Forward:        &system.TakeoverPlan{Mode: "domains", Domains: domains},
				RewriteSources: sources,
				QueryLog:       true,
			},
			Planned: system.TakeoverPlan{Mode: "domains", Domains: domains},
		}, nil
	}
}

func TestPlanIsHandedToTakeover(t *testing.T) {
	tk := &planTaker{res: system.TakeoverResult{Changed: true}}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: planOf([]string{"a.com"}, []string{"*.nas.lan"})}
	res, err := c.BeforeRestart(context.Background())
	if err != nil || !res.Changed || res.Mode != "dnsmasq" {
		t.Fatalf("BeforeRestart = %+v, %v", res, err)
	}
	if len(tk.inputs) != 1 || tk.inputs[0].Mode != "dnsmasq" || tk.inputs[0].Forward == nil ||
		len(tk.inputs[0].Forward.Domains) != 1 || tk.inputs[0].Forward.Domains[0] != "a.com" ||
		len(tk.inputs[0].RewriteSources) != 1 || !tk.inputs[0].QueryLog {
		t.Fatalf("ApplyWith 收到的请求不对:%+v", tk.inputs)
	}
	if len(tk.calls) != 1 || tk.calls[0] != "apply-with:dnsmasq" {
		t.Fatalf("不该再走全量转发:%v", tk.calls)
	}
	// 起内核之后对齐也用同一份计划
	if _, err := c.AfterKernelStart(context.Background()); err != nil || len(tk.inputs) != 2 {
		t.Fatalf("AfterKernelStart = %v, inputs=%d", err, len(tk.inputs))
	}
}

func TestPlanOnlyForDnsmasqMode(t *testing.T) {
	tk := &planTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("hijack", nil), Plan: planOf([]string{"a.com"}, nil)}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(tk.inputs) != 0 {
		t.Fatalf("非 dnsmasq 模式不该按计划接管:%+v", tk.inputs)
	}
	if len(tk.calls) != 1 || tk.calls[0] != "sync-before-restart:hijack" {
		t.Fatalf("应走老口径:%v", tk.calls)
	}
}

func TestPlanFailureFallsBackToFullForward(t *testing.T) {
	tk := &planTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: func(context.Context) (PlanResult, error) {
		return PlanResult{}, errors.New("算不出来")
	}}
	res, err := c.BeforeRestart(context.Background())
	if err != nil {
		t.Fatalf("计划算不出来不该让部署失败:%v", err)
	}
	if res.Mode != "dnsmasq" || len(tk.inputs) != 0 {
		t.Fatalf("应退回全量转发:%+v / %+v", res, tk.inputs)
	}
	if len(tk.calls) != 1 || tk.calls[0] != "sync-before-restart:dnsmasq" {
		t.Fatalf("应走老口径:%v", tk.calls)
	}
}

func TestNoPlanSourceKeepsFullForward(t *testing.T) {
	tk := &planTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil)}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(tk.inputs) != 0 || tk.calls[0] != "sync-before-restart:dnsmasq" {
		t.Fatalf("没有计划来源时应全量转发:%v / %+v", tk.calls, tk.inputs)
	}
}

// ---- 部署元数据:记下实际执行的那份计划(上游 dnsForwardMeta) ----

type recordCall struct {
	mode             string
	planned, applied system.TakeoverPlan
}

func recorder(calls *[]recordCall) func(context.Context, string, system.TakeoverPlan, system.TakeoverPlan) error {
	return func(_ context.Context, mode string, planned, applied system.TakeoverPlan) error {
		*calls = append(*calls, recordCall{mode: mode, planned: planned, applied: applied})
		return nil
	}
}

func TestRecordWritesPlannedAndApplied(t *testing.T) {
	tk := &planTaker{res: system.TakeoverResult{Changed: true, Effective: system.TakeoverPlan{Mode: "domains", Domains: []string{"a.com"}}}}
	var calls []recordCall
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: planOf([]string{"a.com"}, nil), Record: recorder(&calls)}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].mode != "dnsmasq" {
		t.Fatalf("记录:%+v", calls)
	}
	if calls[0].planned.Mode != "domains" || calls[0].applied.Mode != "domains" || len(calls[0].applied.Domains) != 1 {
		t.Fatalf("计划 / 实际:%+v", calls[0])
	}
}

func TestRecordUsesEffectiveWhenDegraded(t *testing.T) {
	// 接管应用时把计划降级成 all(名单写不进 dnsmasq / 路由器没有可用上游):元数据必须记实际执行的
	tk := &planTaker{res: system.TakeoverResult{Changed: true, Effective: system.TakeoverPlan{Mode: "all", Reason: "路由器自己没有可用的 DNS 上游"}}}
	var calls []recordCall
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: planOf([]string{"a.com"}, nil), Record: recorder(&calls)}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].applied.Mode != "all" || calls[0].applied.Reason == "" ||
		len(calls[0].applied.Domains) != 0 || len(calls[0].applied.Expanded) != 0 || len(calls[0].applied.Superset) != 0 {
		t.Fatalf("降级后:%+v", calls)
	}
	if calls[0].planned.Mode != "domains" {
		t.Fatalf("计划阶段仍应是 domains:%+v", calls[0].planned)
	}
}

func TestRecordOnFullForwardFallback(t *testing.T) {
	// 没有计划来源 / 计划算不出来:实际执行的是全量转发,元数据记 all 并写明原因
	for name, plan := range map[string]func(context.Context) (PlanResult, error){
		"没有来源": nil,
		"算不出来": func(context.Context) (PlanResult, error) { return PlanResult{}, errors.New("x") },
	} {
		tk := &planTaker{}
		var calls []recordCall
		c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: plan, Record: recorder(&calls)}
		if _, err := c.BeforeRestart(context.Background()); err != nil {
			t.Fatalf("%s:%v", name, err)
		}
		if len(calls) != 1 || calls[0].applied.Mode != "all" || calls[0].applied.Reason == "" {
			t.Fatalf("%s:%+v", name, calls)
		}
	}
}

func TestRecordForNonDnsmasqModes(t *testing.T) {
	tk := &planTaker{}
	var calls []recordCall
	c := &Coordinator{Taker: tk, Mode: mode("hijack", nil), Plan: planOf([]string{"a.com"}, nil), Record: recorder(&calls)}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatal(err)
	}
	// 非 dnsmasq 模式也记:hijack → all 由 system.DNSForwardMeta 按 mode 算,这里只保证走到了
	if len(calls) != 1 || calls[0].mode != "hijack" {
		t.Fatalf("记录:%+v", calls)
	}
}

func TestRecordFailureDoesNotFailDeploy(t *testing.T) {
	tk := &planTaker{res: system.TakeoverResult{Changed: true}}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: planOf([]string{"a.com"}, nil),
		Record: func(context.Context, string, system.TakeoverPlan, system.TakeoverPlan) error {
			return errors.New("写不进去")
		}}
	if _, err := c.BeforeRestart(context.Background()); err != nil {
		t.Fatalf("元数据写不成不该让部署失败:%v", err)
	}
}

// ---- 翻面之后重算转发名单(热切换):只和元数据里计划阶段的形态比,有变化才应用 ----

// plannedOf 造一个只到计划阶段(规则集还没展开)的计划来源:计划阶段是 plannedMode,
// 交给接管的那份是展开之后的样子(两者不同,用来证明比较的是计划阶段)。
func plannedOf(plannedMode string, domains []string) func(context.Context) (PlanResult, error) {
	return func(context.Context) (PlanResult, error) {
		return PlanResult{
			Input: system.TakeoverInput{
				Forward:  &system.TakeoverPlan{Mode: plannedMode, Domains: domains},
				QueryLog: true,
			},
			Planned: system.TakeoverPlan{Mode: plannedMode, Domains: domains},
		}, nil
	}
}

func recordedOf(planned string, ok bool) func() (string, bool) {
	return func() (string, bool) { return planned, ok }
}

func TestReflowAppliesWhenPlannedChanged(t *testing.T) {
	tk := &planTaker{res: system.TakeoverResult{Changed: true}}
	var calls []recordCall
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: plannedOf("domains", []string{"a.com"}),
		Recorded: recordedOf("none", true), Record: recorder(&calls)}
	changed, err := c.Reflow(context.Background())
	if err != nil || !changed {
		t.Fatalf("计划阶段从 none 变成 domains,应当应用:%v %v", changed, err)
	}
	if len(tk.inputs) != 1 || tk.inputs[0].Mode != "dnsmasq" || tk.inputs[0].Forward == nil ||
		len(tk.inputs[0].Forward.Domains) != 1 {
		t.Fatalf("ApplyWith 收到的请求不对:%+v", tk.inputs)
	}
	// 应用之后元数据要更新,下一次翻面才拿得到新的基准
	if len(calls) != 1 || calls[0].planned.Mode != "domains" {
		t.Fatalf("记录:%+v", calls)
	}
}

func TestReflowDoesNothingWhenPlannedUnchanged(t *testing.T) {
	tk := &planTaker{res: system.TakeoverResult{Changed: true}}
	var calls []recordCall
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: plannedOf("domains", []string{"a.com"}),
		Recorded: recordedOf("domains", true), Record: recorder(&calls)}
	changed, err := c.Reflow(context.Background())
	if err != nil || changed {
		t.Fatalf("计划阶段没变,什么都不该动:%v %v", changed, err)
	}
	if len(tk.inputs) != 0 || len(tk.calls) != 0 || len(calls) != 0 {
		t.Fatalf("不该碰接管、不该写元数据:%+v / %+v / %+v", tk.inputs, tk.calls, calls)
	}
}

// 比较的是计划阶段,不是展开后的形态:展开后降级成 all、计划阶段仍是 domains 时,
// 基准是 domains 就该算「没变」。
func TestReflowComparesPlannedNotExpanded(t *testing.T) {
	tk := &planTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil),
		Plan: func(context.Context) (PlanResult, error) {
			return PlanResult{
				Input:   system.TakeoverInput{Forward: &system.TakeoverPlan{Mode: "all", Reason: "展不开"}},
				Planned: system.TakeoverPlan{Mode: "domains", Domains: []string{"a.com"}},
			}, nil
		},
		Recorded: recordedOf("domains", true)}
	if changed, err := c.Reflow(context.Background()); err != nil || changed || len(tk.inputs) != 0 {
		t.Fatalf("计划阶段没变就不该动:%v %v %+v", changed, err, tk.inputs)
	}
	// 基准是 all(上一次计划阶段就是 all)时才算变了
	c.Recorded = recordedOf("all", true)
	if _, err := c.Reflow(context.Background()); err != nil || len(tk.inputs) != 1 {
		t.Fatalf("计划阶段从 all 变成 domains,应当应用:%v %+v", err, tk.inputs)
	}
}

func TestReflowSkipsWhenNothingToCompare(t *testing.T) {
	// 非 dnsmasq 模式 / 没有计划来源 / 读不到元数据 / 读不到 dns.mode:都不动系统
	cases := map[string]*Coordinator{
		"非 dnsmasq": {Taker: &planTaker{}, Mode: mode("hijack", nil), Plan: plannedOf("domains", nil), Recorded: recordedOf("none", true)},
		"没有计划来源":    {Taker: &planTaker{}, Mode: mode("dnsmasq", nil), Recorded: recordedOf("none", true)},
		"读不到元数据":    {Taker: &planTaker{}, Mode: mode("dnsmasq", nil), Plan: plannedOf("domains", nil), Recorded: recordedOf("", false)},
		"没有元数据读法":   {Taker: &planTaker{}, Mode: mode("dnsmasq", nil), Plan: plannedOf("domains", nil)},
		"读不到模式":     {Taker: &planTaker{}, Mode: mode("", errors.New("档案坏了")), Plan: plannedOf("domains", nil), Recorded: recordedOf("none", true)},
	}
	for name, c := range cases {
		changed, err := c.Reflow(context.Background())
		if err != nil || changed || len(c.Taker.(*planTaker).inputs) != 0 || len(c.Taker.(*planTaker).calls) != 0 {
			t.Errorf("%s:不该动系统:%v %v %+v", name, changed, err, c.Taker.(*planTaker).calls)
		}
	}
}

func TestReflowPlanErrorTouchesNothing(t *testing.T) {
	// 计划算不出来:翻面这条路上不退回全量转发(那会把名单换成「全部转发」),如实报错、什么都不动
	tk := &planTaker{}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil),
		Plan:     func(context.Context) (PlanResult, error) { return PlanResult{}, errors.New("core 不可用") },
		Recorded: recordedOf("none", true)}
	if _, err := c.Reflow(context.Background()); err == nil {
		t.Fatal("算不出计划要如实报错")
	}
	if len(tk.inputs) != 0 || len(tk.calls) != 0 {
		t.Fatalf("不该碰接管:%+v / %+v", tk.inputs, tk.calls)
	}
}

func TestReflowApplyErrorIsReturned(t *testing.T) {
	tk := &planTaker{err: errors.New("dnsmasq 起不来")}
	c := &Coordinator{Taker: tk, Mode: mode("dnsmasq", nil), Plan: plannedOf("domains", nil), Recorded: recordedOf("none", true)}
	if _, err := c.Reflow(context.Background()); err == nil || !strings.Contains(err.Error(), "dnsmasq 起不来") {
		t.Fatalf("应用失败要如实返回:%v", err)
	}
}
