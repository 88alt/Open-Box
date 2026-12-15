package deploystate

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/deploycancel"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

func newSvc(t *testing.T, res singbox.DeployResult) (*Service, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	// 测试结束关掉共享连接:Windows 上不关会让 t.TempDir 清理撞上文件占用
	t.Cleanup(func() { _ = st.Close() })
	at := time.UnixMilli(1_700_000_000_123)
	return &Service{Store: st, Deploy: func(context.Context) singbox.DeployResult { return res }, Now: func() time.Time { return at }}, dir
}

func TestStateIdleWhenNeverDeployed(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{})
	st, err := s.State()
	if err != nil || st.Stage != StageIdle || st.At != 0 || st.Message != "" || st.BadTags == nil {
		t.Fatalf("%+v %v", st, err)
	}
}

func TestRunRecordsSuccessAndFailure(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning, Message: "已应用并正常运行", BadTags: []string{}})
	if res := s.Run(context.Background()); !res.OK {
		t.Fatalf("%+v", res)
	}
	st, _ := s.State()
	if st.Stage != "running" || st.Message != "已应用并正常运行" || st.At != 1_700_000_000_123 || len(st.BadTags) != 0 {
		t.Fatalf("%+v", st)
	}

	// 失败覆盖成功,带 badTags 和回滚说明
	s.Deploy = func(context.Context) singbox.DeployResult {
		return singbox.DeployResult{Stage: singbox.StageValidate, Message: "配置引用的规则集还没准备好,未应用", BadTags: []string{"geosite-x"}}
	}
	if res := s.Run(context.Background()); res.OK {
		t.Fatal("应该失败")
	}
	st, _ = s.State()
	if st.Stage != "validate" || len(st.BadTags) != 1 || st.BadTags[0] != "geosite-x" {
		t.Fatalf("%+v", st)
	}
	// 失败结果里 nil 的 BadTags 存成 []
	s.Deploy = func(context.Context) singbox.DeployResult {
		return singbox.DeployResult{Stage: singbox.StageStart, Message: "x"}
	}
	s.Run(context.Background())
	if st, _ = s.State(); st.BadTags == nil {
		t.Fatal("badTags 不能是 null")
	}
}

func TestBusyNotRecorded(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning})
	s.Run(context.Background())
	s.Deploy = func(context.Context) singbox.DeployResult {
		return singbox.DeployResult{Stage: singbox.StageError, Message: "已有一次部署正在进行,请稍后再试", Busy: true}
	}
	if res := s.Run(context.Background()); !res.Busy {
		t.Fatalf("%+v", res)
	}
	if st, _ := s.State(); st.Stage != "running" {
		t.Fatalf("什么都没做的结果不该盖掉上一次的记录: %+v", st)
	}
}

func TestLongMessageTruncated(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{Stage: singbox.StageValidate, Message: strings.Repeat("长", 5000)})
	s.Run(context.Background())
	st, _ := s.State()
	if n := len([]rune(st.Message)); n != maxMsgLen+1 || !strings.HasSuffix(st.Message, "…") {
		t.Fatalf("长度 %d", n)
	}
}

// 后台盯防:晚崩的结果要写回状态,但「用户手动停了内核」之后就作废。
func TestWatchResultIsRecordedAndInvalidateCancelsIt(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning, Message: "已应用并正常运行"})

	// 盯防跑起来、卡在「等一段时间」上,直到 ctx 被取消
	started := make(chan struct{})
	s.Deploy = func(context.Context) singbox.DeployResult {
		return singbox.DeployResult{OK: true, Stage: singbox.StageRunning, Message: "已应用并正常运行",
			Watch: func(ctx context.Context) *singbox.DeployResult {
				close(started)
				<-ctx.Done() // Invalidate 会取消它 —— 之后不该再写状态
				return &singbox.DeployResult{Stage: singbox.StageVerify, Message: "内核启动后未在运行,已恢复直连"}
			}}
	}
	s.Run(context.Background())
	<-started
	s.Invalidate()

	// 等一下让 goroutine 走完(它不会写状态,因为 ctx 被取消、且代次已变)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if st, _ := s.State(); st.Message != "已应用并正常运行" {
			t.Fatalf("手动停了内核,状态不该被改写成失败: %+v", st)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPersistsAcrossInstancesAndCorruptFileIsAnError(t *testing.T) {
	s, dir := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning, Message: "ok"})
	s.Run(context.Background())
	st2, _ := store.Open(dir)
	s2 := &Service{Store: st2}
	if got, err := s2.State(); err != nil || got.Stage != "running" || got.Message != "ok" {
		t.Fatalf("重新打开后应该还在: %+v %v", got, err)
	}
	if err := store.PutRaw(dir, fileName, "{坏了"); err != nil {
		t.Fatal(err)
	}
	if _, err := s2.State(); err == nil {
		t.Fatal("文件坏了应该报错而不是当成 idle")
	}
}

// 「停止」把代次加一之后,正在跑的那次部署必须在下一个检查点收手;WaitIdle 要等它真的退出。
// 对应上游 stopGeneration / isCancelled:不然停止报成功,部署随后把内核又拉起来。
func TestInvalidateCancelsRunningDeployAndWaitIdleWaits(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning})
	started := make(chan struct{})
	release := make(chan struct{})
	sawCancelled := make(chan bool, 1)
	s.Deploy = func(ctx context.Context) singbox.DeployResult {
		close(started)
		<-release // 模拟部署跑到一半(比如正在校验 / 起内核)
		sawCancelled <- deploycancel.Cancelled(ctx)
		return singbox.DeployResult{OK: false, Stage: singbox.StageCancelled, Message: "部署被「停止」取消,没有改动系统"}
	}

	done := make(chan singbox.DeployResult, 1)
	go func() { done <- s.Run(context.Background()) }()
	<-started

	if idle := s.WaitIdle(context.Background(), 10*time.Millisecond); idle {
		t.Fatal("部署还在跑,WaitIdle 不该说空出来了")
	}
	s.Invalidate()
	close(release)
	if got := <-sawCancelled; !got {
		t.Fatal("Invalidate 之后部署里的取消判定该是真的")
	}
	<-done
	if idle := s.WaitIdle(context.Background(), time.Second); !idle {
		t.Fatal("部署已经退出,WaitIdle 该说空出来了")
	}
	// 收手的那次结果照样记下来(用户能在面板上看到「被停止取消,没有改动系统」)
	if st, _ := s.State(); st.Stage != singbox.StageCancelled {
		t.Fatalf("%+v", st)
	}
}

// Invalidate 只加代次:之后新起的那次部署不该被上一次的取消牵连。
func TestInvalidateDoesNotCancelLaterDeploy(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning})
	s.Invalidate()
	got := true
	s.Deploy = func(ctx context.Context) singbox.DeployResult {
		got = deploycancel.Cancelled(ctx)
		return singbox.DeployResult{OK: true, Stage: singbox.StageRunning}
	}
	s.Run(context.Background())
	if got {
		t.Fatal("新部署不该继承上一次的取消状态")
	}
}

// 511 实测:sing-box 降级的 state message 记 warning;mihomo 降级后仍是空串(响应 warning 字段才有)。
func TestWarningGoesToMessageOnlyForSingBox(t *testing.T) {
	s, _ := newSvc(t, singbox.DeployResult{OK: true, Stage: singbox.StageRunning, Warning: "降级说明", BadTags: []string{}})
	s.Run(context.Background())
	if st, _ := s.State(); st.Message != "降级说明" {
		t.Fatalf("sing-box 降级 state message 应为 warning: %+v", st)
	}
	s.Deploy = func(context.Context) singbox.DeployResult {
		return singbox.DeployResult{OK: true, Stage: singbox.StageRunning, Warning: "降级说明", Kernel: "mihomo", BadTags: []string{}}
	}
	s.Run(context.Background())
	if st, _ := s.State(); st.Message != "" {
		t.Fatalf("mihomo 降级 state message 应为空串: %+v", st)
	}
}
