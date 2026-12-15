package singbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/kernelwatch"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// ---------- 假的服务管理与配置生成 ----------

type fakeSvc struct {
	mu        sync.Mutex
	running   bool
	calls     []string
	statusErr error
	// doFn 非空时先问它:返回 handled=true 就用它的结果,不改 running
	doFn func(action string, n int) (res system.ActionResult, err error, handled bool)
	// alive 非空时覆盖 Status 的 Running(参数是第几次 Status)
	alive   func(n int) bool
	statusN int
}

func (f *fakeSvc) Status(ctx context.Context, name string) (system.ServiceInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statusN++
	if f.statusErr != nil {
		return system.ServiceInfo{}, f.statusErr
	}
	r := f.running
	if f.alive != nil {
		r = f.alive(f.statusN)
	}
	return system.ServiceInfo{Running: r}, nil
}

func (f *fakeSvc) Do(ctx context.Context, name, action string) (system.ActionResult, error) {
	f.mu.Lock()
	f.calls = append(f.calls, action)
	n := len(f.calls)
	do := f.doFn
	f.mu.Unlock()
	if do != nil {
		if res, err, handled := do(action, n); handled {
			return res, err
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	// enable / disable 只登记开机自启,不改变运行状态(真机上也不会拉起或停掉进程)
	if action != "enable" && action != "disable" {
		f.running = action != "stop"
	}
	return system.ActionResult{OK: true}, nil
}

func (f *fakeSvc) callList() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.calls, ",")
}

type fakeBuild struct {
	built *Built
	err   error
	gate  chan struct{} // 非空时 Build 等它关闭
}

func (b *fakeBuild) Build(ctx context.Context) (*Built, error) {
	if b.gate != nil {
		<-b.gate
	}
	return b.built, b.err
}

func markerHealth(ctx context.Context, cfg map[string]any) error {
	if cfg["marker"] == "bad" {
		return errors.New("控制接口还连不上")
	}
	return nil
}

func newDP(t *testing.T, cfg map[string]any, svc *fakeSvc) *Deployer {
	t.Helper()
	return &Deployer{
		Build:         &fakeBuild{built: &Built{Config: cfg}},
		SingBox:       fakeSingBox(t),
		ConfigDir:     t.TempDir(),
		Service:       svc,
		ServiceName:   "sing-box",
		Health:        markerHealth,
		HealthTimeout: 60 * time.Millisecond, StableFor: 5 * time.Millisecond, Poll: 2 * time.Millisecond,
		VerifySettle: 5 * time.Millisecond,
		// 读节点选择最多等 5 毫秒:测试里不该白等 511 那 30 秒
		NodeSelectionTimeout: 5 * time.Millisecond,
	}
}

// statusSeq 让 Status 按给定序列回答(第 n 次调用返回 seq[n-1],超出取最后一个)。
// 部署按顺序问:第 1 次是部署前的现状,第 2、3 次是起完后的两眼 —— 所以
// statusSeq(svc, true, true, false) 是「部署前在跑、第二眼发现它崩了」;
// statusSeq(svc, false, true, false) 是「部署前没在跑、起完第二眼又崩了」。
func statusSeq(svc *fakeSvc, seq ...bool) {
	svc.alive = func(i int) bool {
		if i >= 1 && i <= len(seq) {
			return seq[i-1]
		}
		return seq[len(seq)-1]
	}
}

// crashAt 第二眼发现内核崩了(部署前在跑)。
func crashAt(svc *fakeSvc, n int) { statusSeq(svc, true, true, false) }

func writeCfg(t *testing.T, d *Deployer, marker string) []byte {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"marker": marker})
	if err := os.WriteFile(d.configPath(), b, 0o600); err != nil {
		t.Fatal(err)
	}
	return b
}

func readCfg(t *testing.T, d *Deployer) []byte {
	t.Helper()
	b, err := os.ReadFile(d.configPath())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func marker(b []byte) string {
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	s, _ := m["marker"].(string)
	return s
}

// ---------- 当前内核不是 sing-box 时拒绝部署 ----------

// 真机联调(2026-11-25)发现:设备上 router-kernel = mihomo 时点「部署」,这条流程会写 sing-box 的
// config.json、重启服务,健康检查打到 mihomo 的控制接口(密钥不同)必然 401,回滚还要再重启一次内核,
// 把正在用的连接打断。所以先看当前内核,不是 sing-box 就直接拒绝,一个文件都不动、服务一次都不重启。
func TestDeployRefusesWhenKernelIsMihomo(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.RouterKernel = func() (string, error) { return system.KernelMihomo, nil }
	old := writeCfg(t, d, "old")

	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageError || res.RolledBack {
		t.Fatalf("应当拒绝: %+v", res)
	}
	if !strings.Contains(res.Message, "mihomo") {
		t.Fatalf("原因里要说明当前内核: %s", res.Message)
	}
	if got := marker(readCfg(t, d)); got != "old" {
		t.Fatalf("配置不能被改: %s", got)
	}
	if calls := svc.callList(); calls != "" {
		t.Fatalf("服务不能被碰: %s", calls)
	}
	if _, err := os.Stat(d.PrevPath()); !os.IsNotExist(err) {
		t.Fatalf("不该写备份: %v", err)
	}
	if old != nil && marker(old) != "old" {
		t.Fatal("测试自身写错了")
	}
}

// 读不到内核选择文件时同样拒绝(读不出就不猜)。
func TestDeployRefusesWhenKernelUnreadable(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.RouterKernel = func() (string, error) { return "", errors.New("权限不足") }

	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageError {
		t.Fatalf("应当拒绝: %+v", res)
	}
	if !strings.Contains(res.Message, "权限不足") {
		t.Fatalf("要带上原因: %s", res.Message)
	}
	if calls := svc.callList(); calls != "" {
		t.Fatalf("服务不能被碰: %s", calls)
	}
}

// 选中 sing-box 时照常部署(默认值是 sing-box,文件不存在也是 sing-box)。
func TestDeployProceedsWhenKernelIsSingBox(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.RouterKernel = func() (string, error) { return system.KernelSingBox, nil }
	writeCfg(t, d, "old")

	res := d.Deploy(context.Background())
	if !res.OK || svc.callList() != "restart,enable" || marker(readCfg(t, d)) != "new" {
		t.Fatalf("%+v %s", res, svc.callList())
	}
}

// ---------- 流程 ----------

func TestDeployFirstTime(t *testing.T) {
	svc := &fakeSvc{}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	res := d.Deploy(context.Background())
	if !res.OK || res.Stage != StageRunning || res.BadTags == nil {
		t.Fatalf("%+v", res)
	}
	if marker(readCfg(t, d)) != "new" || svc.callList() != "start,enable" {
		t.Fatalf("配置 / 调用不对: %s %s", readCfg(t, d), svc.callList())
	}
	if fi, _ := os.Stat(d.configPath()); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 { // Windows 没有 Unix 权限位
		t.Fatalf("配置里有密钥,权限必须 0600: %v", fi.Mode())
	}
	if _, err := os.Stat(d.PrevPath()); !os.IsNotExist(err) {
		t.Fatalf("第一次部署没有旧配置可备份: %v", err)
	}
}

func TestDeployReplacesAndKeepsBackup(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	old := writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if !res.OK || svc.callList() != "restart,enable" || marker(readCfg(t, d)) != "new" {
		t.Fatalf("%+v %s", res, svc.callList())
	}
	prev, err := os.ReadFile(d.PrevPath())
	if err != nil || !bytes.Equal(prev, old) {
		t.Fatalf("旧配置应备份: %s %v", prev, err)
	}
	if !strings.HasSuffix(d.PrevPath(), "config.prev.json") {
		t.Fatal(d.PrevPath())
	}
}

func TestDeployValidateFailureTouchesNothing(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "BAD"}, svc) // 假 sing-box 见到 BAD 就校验失败
	old := writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageValidate || !strings.Contains(res.Message, "校验未通过") || res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if !bytes.Equal(readCfg(t, d), old) || svc.callList() != "" {
		t.Fatalf("校验没过不能碰正式配置和服务: %s %q", readCfg(t, d), svc.callList())
	}
	if _, err := os.Stat(d.PrevPath()); !os.IsNotExist(err) {
		t.Fatal("没到替换那一步,不该产生备份")
	}
}

func TestDeployValidateFailureKeepsRejectedConfig(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "BAD"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageValidate || !strings.Contains(res.Message, d.RejectedPath()) {
		t.Fatalf("消息应指出被拒绝配置的位置: %+v", res)
	}
	if !strings.HasSuffix(d.RejectedPath(), "config.rejected.json") {
		t.Fatal(d.RejectedPath())
	}
	got, err := os.ReadFile(d.RejectedPath())
	if err != nil || !strings.Contains(string(got), "BAD") {
		t.Fatalf("应留下被拒绝的那份配置: %s %v", got, err)
	}
	if fi, err := os.Stat(d.RejectedPath()); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600) { // Windows 没有 Unix 权限位
		t.Fatalf("应为 0600: %v %v", fi, err)
	}

	// 下一次配置合法、校验通过:旧的被拒绝配置要清掉
	d2 := newDP(t, map[string]any{"marker": "new"}, &fakeSvc{running: true})
	if err := os.WriteFile(d2.RejectedPath(), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeCfg(t, d2, "old")
	d2.Deploy(context.Background())
	if _, err := os.Stat(d2.RejectedPath()); !os.IsNotExist(err) {
		t.Fatalf("校验通过后应删掉旧的被拒绝配置: %v", err)
	}
}

func TestDeployMissingRuleSets(t *testing.T) {
	svc := &fakeSvc{running: true}
	dir := t.TempDir()
	cfg := map[string]any{"marker": "new", "route": map[string]any{"rule_set": []any{
		map[string]any{"type": "local", "tag": "geosite-cn", "format": "binary", "path": filepath.Join(dir, "geosite-cn.srs")},
	}}}
	d := newDP(t, cfg, svc)
	old := writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageValidate || len(res.BadTags) != 1 || res.BadTags[0] != "geosite-cn" || !strings.Contains(res.Message, "规则集") {
		t.Fatalf("%+v", res)
	}
	if !bytes.Equal(readCfg(t, d), old) || svc.callList() != "" {
		t.Fatal("规则集没就位不能应用")
	}
}

func TestDeployBuildFailure(t *testing.T) {
	d := newDP(t, nil, &fakeSvc{})
	d.Build = &fakeBuild{err: ErrCoreUnavailable}
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageValidate || !strings.Contains(res.Message, "openbox-core") {
		t.Fatalf("%+v", res)
	}
}

func TestDeployNoSingBox(t *testing.T) {
	d := newDP(t, map[string]any{"marker": "new"}, &fakeSvc{})
	d.SingBox = "/nonexistent/sing-box"
	if res := d.Deploy(context.Background()); res.OK || res.Stage != StageValidate || !strings.Contains(res.Message, "sing-box") {
		t.Fatalf("%+v", res)
	}
}

func TestDeployStatusUnknownDoesNothing(t *testing.T) {
	svc := &fakeSvc{statusErr: system.ErrNoInit}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	old := writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageError || !bytes.Equal(readCfg(t, d), old) || svc.callList() != "" {
		t.Fatalf("读不到服务状态就不动: %+v", res)
	}
}

func TestDeployStartFailureRollsBack(t *testing.T) {
	svc := &fakeSvc{running: true}
	svc.doFn = func(action string, n int) (system.ActionResult, error, bool) {
		if n == 1 { // 第一次(用新配置)重启失败;回滚只停内核,不再重启
			return system.ActionResult{OK: false, Code: 1, Stderr: "Command failed"}, nil, true
		}
		return system.ActionResult{}, nil, false
	}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageStart || !res.RolledBack || !strings.Contains(res.Message, "Command failed") || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%+v", res)
	}
	// 回滚是「回直连」:停内核,不换回旧配置(旧配置留在 .prev 供人工恢复)
	if b := readCfg(t, d); !bytes.Contains(b, []byte(`"new"`)) {
		t.Fatalf("配置不该换回旧的: %s", b)
	}
	if svc.callList() != "restart,stop" || svc.running {
		t.Fatalf("回滚后内核应当停下: %s running=%v", svc.callList(), svc.running)
	}
}

// 第二眼发现内核崩了 → 回滚到直连(511 实测:0/1/2 秒崩都是 verify 回滚)。
func TestDeployCrashAtSecondLookRollsBack(t *testing.T) {
	svc := &fakeSvc{running: true}
	crashAt(svc, 3)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageVerify || !res.RolledBack ||
		!strings.Contains(res.Message, "内核启动后未在运行") || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%+v", res)
	}
	if b := readCfg(t, d); !bytes.Contains(b, []byte(`"new"`)) {
		t.Fatalf("配置不该换回旧的: %s", b)
	}
	if svc.callList() != "restart,stop" || svc.running {
		t.Fatalf("%s running=%v", svc.callList(), svc.running)
	}
}

// 控制接口读不到(511 只拿它恢复节点选择)不影响部署成功:只记一行日志,内核在跑就是 running。
func TestDeployNodeSelectionFailureKeepsRunning(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "bad"}, svc) // 假健康探针见到 bad 永远失败
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if !res.OK || res.Stage != StageRunning || res.RolledBack {
		t.Fatalf("读不到节点选择不该让部署失败: %+v", res)
	}
	if svc.callList() != "restart,enable" || !svc.running {
		t.Fatalf("不该回滚、不该停内核: %s running=%v", svc.callList(), svc.running)
	}
}

func TestDeployCrashFirstTimeKeepsConfig(t *testing.T) {
	svc := &fakeSvc{}
	statusSeq(svc, false, true, false) // 部署前没在跑 → start;第二眼崩了
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageVerify || !res.RolledBack || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%+v", res)
	}
	// 回直连不删配置:写进去的就是这次要部署的那份,留着下次排查(上游 rollbackToDirect 也不动配置)
	if _, err := os.Stat(d.configPath()); err != nil {
		t.Fatalf("配置应当留在盘上: %v", err)
	}
	if svc.callList() != "start,stop" || svc.running {
		t.Fatalf("应停回去: %s", svc.callList())
	}
}

func TestDeployStoppedBeforeStaysStoppedAfterRollback(t *testing.T) {
	svc := &fakeSvc{running: false}
	statusSeq(svc, false, true, false)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || !res.RolledBack || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%+v", res)
	}
	if svc.callList() != "start,stop" || svc.running {
		t.Fatalf("部署前没在跑,回滚后也不能留着在跑: %s", svc.callList())
	}
}

// 回滚自己（停内核）也失败:如实说「恢复直连未完成」并带上步骤名与原因,不能报成已恢复。
func TestDeployRollbackStopAlsoFails(t *testing.T) {
	svc := &fakeSvc{running: true}
	crashAt(svc, 3)
	svc.doFn = func(action string, n int) (system.ActionResult, error, bool) {
		if n == 2 {
			return system.ActionResult{OK: false, Code: 3, Stderr: "boom"}, nil, true
		}
		return system.ActionResult{}, nil, false
	}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(context.Background())
	if res.OK || !res.RolledBack || !strings.Contains(res.Message, "恢复直连未完成（stop-core: ") || !strings.Contains(res.Message, "boom") {
		t.Fatalf("回滚也失败要明说: %+v", res)
	}
	if res.Stage != StageVerify {
		t.Fatalf("失败阶段还是 verify: %+v", res)
	}
}

// 部署期 auto_redirect 起不来:原样再起一次仍崩(带 auto-redirect FATAL)就关掉 auto_redirect
// 重新生成、落盘、重启一次,降级成纯 tun;成功返回 running + warning(511 实测),message 为空。
func TestDeployAutoRedirectDegradeDuringDeploy(t *testing.T) {
	svc := &fakeSvc{running: true}
	// 部署前 true;第 1 次重启:true→false(崩);重试重启:true→false(仍崩);
	// 降级重启:true→true(稳)。
	statusSeq(svc, true, true, false, true, false, true, true)
	d := newDP(t, map[string]any{"marker": "new", "inbounds": []any{
		map[string]any{"type": "tun", "interface_name": "openbox-tun", "auto_redirect": true},
	}}, svc)
	writeCfg(t, d, "old")
	logCalls := 0
	d.KernelLog = func(context.Context) []string {
		// 第一次读是重启前的标记(还没有新日志);之后每次崩都留下一行 auto-redirect 的 FATAL(换 pid 表示新进程)
		logCalls++
		if logCalls == 1 {
			return nil
		}
		return []string{fmt.Sprintf(`Fri Dec  4 21:35:08 2026 daemon.err sing-box[%d]: FATAL[0000] auto-redirect: setup nftables: exit status 1`, 300+logCalls)}
	}
	rebuilt := 0
	d.Rebuild = func(_ context.Context, patch map[string]any) (*Built, error) {
		rebuilt++
		tun, _ := patch["tun"].(map[string]any)
		if tun["autoRedirect"] != false {
			t.Fatalf("降级 patch 应关掉 auto_redirect: %v", patch)
		}
		return &Built{Config: map[string]any{"marker": "new"}}, nil
	}
	old := kernelwatch.StartRetrySettle
	kernelwatch.StartRetrySettle = time.Millisecond
	t.Cleanup(func() { kernelwatch.StartRetrySettle = old })

	res := d.Deploy(context.Background())
	if !res.OK || res.Stage != StageRunning {
		t.Fatalf("降级成功应是 running: %+v", res)
	}
	if rebuilt != 1 {
		t.Fatalf("应重新生成纯 tun 配置一次,实际 %d 次", rebuilt)
	}
	if res.Message != "" {
		t.Fatalf("511 成功响应 message 为空: %q", res.Message)
	}
	if !strings.Contains(res.Warning, "纯 tun") {
		t.Fatalf("降级说明应放在 warning 字段: %+v", res)
	}
	// 原样再起一次:restart(新配置)→ restart(重试)→ restart(降级)→ enable(开自启)
	if svc.callList() != "restart,restart,restart,enable" {
		t.Fatalf("调用序列:%s", svc.callList())
	}
}

func TestDeployConcurrentRejected(t *testing.T) {
	svc := &fakeSvc{}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	gate := make(chan struct{})
	d.Build = &fakeBuild{built: &Built{Config: map[string]any{"marker": "new"}}, gate: gate}
	done := make(chan DeployResult)
	go func() { done <- d.Deploy(context.Background()) }()
	time.Sleep(30 * time.Millisecond)
	if res := d.Deploy(context.Background()); res.OK || res.Stage != StageError || !res.Busy || !strings.Contains(res.Message, "正在进行") {
		t.Fatalf("%+v", res)
	}
	close(gate)
	if res := <-done; !res.OK {
		t.Fatalf("%+v", res)
	}
}

// 客户端断开(ctx 取消)发生在重启失败的同时:回滚仍要做完。
func TestDeployRollbackSurvivesCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	svc := &fakeSvc{running: true}
	svc.doFn = func(action string, n int) (system.ActionResult, error, bool) {
		if n == 1 {
			cancel()
			return system.ActionResult{OK: false, Code: 1, Stderr: "x"}, nil, true
		}
		return system.ActionResult{}, nil, false
	}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	res := d.Deploy(ctx)
	// 请求断开不能让系统停在半截:回滚照样停内核
	if !res.RolledBack || svc.callList() != "restart,stop" || svc.running || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%+v %s", res, svc.callList())
	}
}

func TestDeployNotConfigured(t *testing.T) {
	if res := (&Deployer{}).Deploy(context.Background()); res.OK || res.Stage != StageError {
		t.Fatalf("%+v", res)
	}
}

// ---------- 默认健康检查 ----------

func TestDialAddr(t *testing.T) {
	for in, want := range map[string]string{
		"127.0.0.1:9090": "127.0.0.1:9090", "0.0.0.0:9090": "127.0.0.1:9090", ":9090": "127.0.0.1:9090",
		"[::]:9090": "127.0.0.1:9090", "192.168.1.1:80": "192.168.1.1:80", "": "", "nonsense": "", "host:": "",
	} {
		if got := dialAddr(in); got != want {
			t.Errorf("dialAddr(%q) = %q, 想要 %q", in, got, want)
		}
	}
}

func TestDefaultHealth(t *testing.T) {
	var gotAuth string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/version" || gotAuth != "Bearer s3" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`{"version":"x"}`))
	}))
	defer api.Close()
	addr := api.Listener.Addr().String()
	cfg := func(secret string) map[string]any {
		return map[string]any{"experimental": map[string]any{"clash_api": map[string]any{"external_controller": addr, "secret": secret}}}
	}
	ctx := context.Background()
	if err := DefaultHealth(ctx, cfg("s3")); err != nil || gotAuth != "Bearer s3" {
		t.Fatalf("%v %q", err, gotAuth)
	}
	if err := DefaultHealth(ctx, cfg("wrong")); err == nil || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "wrong") {
		t.Fatalf("鉴权不过应报错且不带密钥: %v", err)
	}
	// 控制接口关了
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	dead := l.Addr().String()
	l.Close()
	c := cfg("s3")
	c["experimental"].(map[string]any)["clash_api"].(map[string]any)["external_controller"] = dead
	if err := DefaultHealth(ctx, c); err == nil || !strings.Contains(err.Error(), "控制接口") {
		t.Fatalf("%v", err)
	}
	// 没有控制接口也没有入站:没什么可查,通过
	if err := DefaultHealth(ctx, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	// 入站:监听着的通过,没监听的报错;tun 之类没端口的跳过
	in, _ := net.Listen("tcp", "127.0.0.1:0")
	defer in.Close()
	port := float64(in.Addr().(*net.TCPAddr).Port)
	ok := map[string]any{"inbounds": []any{
		map[string]any{"type": "mixed", "tag": "m", "listen": "127.0.0.1", "listen_port": port},
		map[string]any{"type": "tun", "tag": "t"},
		map[string]any{"type": "direct", "tag": "d", "listen_port": float64(1)}, // 不在检查的类型里
	}}
	if err := DefaultHealth(ctx, ok); err != nil {
		t.Fatal(err)
	}
	deadPort := l.Addr().(*net.TCPAddr).Port
	bad := map[string]any{"inbounds": []any{map[string]any{"type": "mixed", "tag": "m2", "listen": "127.0.0.1", "listen_port": float64(deadPort)}}}
	if err := DefaultHealth(ctx, bad); err == nil || !strings.Contains(err.Error(), "m2") {
		t.Fatalf("%v", err)
	}
}

// ---------- 真实 sing-box ----------

// procSvc 用真实的 sing-box 进程充当服务管理:start / restart 起进程,stop 杀掉。
type procSvc struct {
	bin, cfg string
	mu       sync.Mutex
	cmd      *exec.Cmd
	done     chan struct{}
}

func (p *procSvc) kill() {
	if p.cmd != nil {
		_ = p.cmd.Process.Kill()
		<-p.done
		p.cmd = nil
	}
}

func (p *procSvc) Status(ctx context.Context, name string) (system.ServiceInfo, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil {
		return system.ServiceInfo{}, nil
	}
	select {
	case <-p.done:
		return system.ServiceInfo{}, nil
	default:
		return system.ServiceInfo{Running: true}, nil
	}
}

func (p *procSvc) Do(ctx context.Context, name, action string) (system.ActionResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// enable / disable 只动开机自启登记,不碰进程。真机上 /etc/init.d/<name> enable
	// 也只建/删 rc.d 链接;这里若也走下面的重启分支,部署成功后的 enable 会把
	// 刚起来的内核杀掉再拉一次,配合健康检查就会误判。
	if action == "enable" || action == "disable" {
		return system.ActionResult{OK: true}, nil
	}
	p.kill()
	if action == "stop" {
		return system.ActionResult{OK: true}, nil
	}
	cmd := exec.Command(p.bin, "run", "-c", p.cfg)
	if err := cmd.Start(); err != nil {
		return system.ActionResult{OK: false, Code: -1, Stderr: err.Error()}, nil
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	p.cmd, p.done = cmd, done
	return system.ActionResult{OK: true}, nil
}

func freeTCP(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func realCfg(inPort, apiPort int) map[string]any {
	return map[string]any{
		"log":       map[string]any{"level": "error"},
		"inbounds":  []any{map[string]any{"type": "mixed", "tag": "in", "listen": "127.0.0.1", "listen_port": inPort}},
		"outbounds": []any{map[string]any{"type": "direct", "tag": "direct"}},
		"experimental": map[string]any{"clash_api": map[string]any{
			"external_controller": "127.0.0.1:" + strconv.Itoa(apiPort), "secret": "s3cret",
		}},
	}
}

// 真实内核:第一次部署成功;第二次的配置能通过 check、但入站端口被占,内核起不来 → 自动回滚到第一份并恢复运行。
func TestDeployRealSingBox(t *testing.T) {
	bin, err := exec.LookPath("sing-box")
	if err != nil {
		t.Skip("没有 sing-box,跳过(云端 Actions 里装好后跑)")
	}
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	svc := &procSvc{bin: bin, cfg: cfgPath}
	t.Cleanup(func() { svc.mu.Lock(); svc.kill(); svc.mu.Unlock() })
	build := &fakeBuild{}
	d := &Deployer{
		Build: build, SingBox: bin, ConfigDir: dir, Service: svc, ServiceName: "sing-box",
		HealthTimeout: 4 * time.Second, StableFor: 300 * time.Millisecond, Poll: 100 * time.Millisecond,
	}

	good := realCfg(freeTCP(t), freeTCP(t))
	build.built = &Built{Config: good}
	res := d.Deploy(context.Background())
	if !res.OK {
		t.Fatalf("第一次部署应成功: %+v", res)
	}
	first := readCfg(t, d)

	// 第二份:端口被测试占着。sing-box check 不会真去绑定端口,所以校验能过,只有启动时才失败
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	build.built = &Built{Config: realCfg(busy.Addr().(*net.TCPAddr).Port, freeTCP(t))}
	res = d.Deploy(context.Background())
	// 回滚是「回直连」(上游 deploy.mjs 的 rollbackToDirect):停内核,不换回旧配置。
	if res.OK || res.Stage != StageVerify || !res.RolledBack || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("端口被占应在 verify 阶段失败并回滚到直连: %+v", res)
	}
	if st, _ := svc.Status(context.Background(), "sing-box"); st.Running {
		t.Fatal("回滚到直连后内核应当停下")
	}
	_ = first

	// 第三份:合法,换一组端口,应从头起来并真正生效
	next := realCfg(freeTCP(t), freeTCP(t))
	build.built = &Built{Config: next}
	if res = d.Deploy(context.Background()); !res.OK {
		t.Fatalf("%+v", res)
	}
	if err := DefaultHealth(context.Background(), next); err != nil {
		t.Fatal(err)
	}
}

// ---------- 冲突 ----------

func TestDeployConflictBlocksStartFromStopped(t *testing.T) {
	svc := &fakeSvc{}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	d.Conflicts = func(context.Context) ([]string, error) { return []string{"OpenClash", "PassWall"}, nil }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageConflict || res.Busy || res.BadTags == nil ||
		!strings.Contains(res.Message, "OpenClash、PassWall") {
		t.Fatalf("%+v", res)
	}
	if svc.callList() != "" {
		t.Fatalf("冲突时不能碰服务: %s", svc.callList())
	}
	if _, err := os.Stat(d.configPath()); !os.IsNotExist(err) {
		t.Fatalf("冲突时不能写配置: %v", err)
	}
}

// 内核已经在跑时也要查(上游 deploy.mjs 第 1 步无条件检测):两边都要接管防火墙、DNS 和路由。
func TestDeployConflictBlocksRestartOfRunning(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Conflicts = func(context.Context) ([]string, error) { return []string{"OpenClash"}, nil }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageConflict || !strings.Contains(res.Message, "检测到 OpenClash 正在运行") {
		t.Fatalf("%+v", res)
	}
	if svc.callList() != "" {
		t.Fatalf("冲突时不能碰服务: %s", svc.callList())
	}
}

func TestDeployConflictCheckFailureOrNoneDoesNotBlock(t *testing.T) {
	for name, fn := range map[string]func(context.Context) ([]string, error){
		"检测失败": func(context.Context) ([]string, error) { return nil, errors.New("读不到") },
		"没有冲突": func(context.Context) ([]string, error) { return nil, nil },
	} {
		svc := &fakeSvc{}
		d := newDP(t, map[string]any{"marker": "new"}, svc)
		d.Conflicts = fn
		if res := d.Deploy(context.Background()); !res.OK || svc.callList() != "start,enable" {
			t.Errorf("%s 不该拦: %+v %s", name, res, svc.callList())
		}
	}
}

// ---------- 故障转移计划 ----------

func TestDeploySavesFailoverPlanOnlyOnSuccess(t *testing.T) {
	var saved []any
	d := newDP(t, map[string]any{"marker": "new"}, &fakeSvc{})
	d.Build = &fakeBuild{built: &Built{Config: map[string]any{"marker": "new"}, Failover: []any{"plan-1"}}}
	d.SavePlan = func(v any) error { saved = append(saved, v); return nil }
	if res := d.Deploy(context.Background()); !res.OK || len(saved) != 1 {
		t.Fatalf("成功的部署应存一次计划: %+v saved=%v", res, saved)
	}

	// 第二眼发现内核崩了 → 回滚,旧配置对应的旧计划还在,不能存新的
	saved = nil
	svc2 := &fakeSvc{running: true}
	crashAt(svc2, 3)
	d2 := newDP(t, map[string]any{"marker": "new"}, svc2)
	d2.Build = &fakeBuild{built: &Built{Config: map[string]any{"marker": "new"}, Failover: []any{"plan-2"}}}
	d2.SavePlan = func(v any) error { saved = append(saved, v); return nil }
	writeCfg(t, d2, "old")
	if res := d2.Deploy(context.Background()); res.OK || len(saved) != 0 {
		t.Fatalf("回滚的部署不该存计划: %+v saved=%v", res, saved)
	}
}

func TestDeploySavePlanFailureKeepsOKAndSaysSo(t *testing.T) {
	d := newDP(t, map[string]any{"marker": "new"}, &fakeSvc{})
	d.SavePlan = func(any) error { return errors.New("磁盘满了") }
	res := d.Deploy(context.Background())
	if !res.OK || !strings.Contains(res.Message, "故障转移计划没保存成功") || !strings.Contains(res.Message, "磁盘满了") {
		t.Fatalf("内核是好的,部署仍算成功,但要把计划没存上说出来: %+v", res)
	}
}
