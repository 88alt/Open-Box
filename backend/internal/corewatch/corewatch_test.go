package corewatch

import (
	"context"
	"testing"
	"time"
)

type fakeCtl struct {
	running bool
	uptime  *time.Duration
	calls   int
}

func (f *fakeCtl) Running(context.Context) (bool, *time.Duration, error) {
	f.calls++
	return f.running, f.uptime, nil
}

func dur(d time.Duration) *time.Duration { return &d }

// 连续崩溃到阈值就 tripped;稳定运行够久会清零并解除。
func TestWatchdogTripsAndRecovers(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	ctl := &fakeCtl{running: true, uptime: dur(time.Minute)}
	s := New(ctl, Options{Threshold: 3, Window: 5 * time.Minute, ShortRun: 30 * time.Second})
	s.now = func() time.Time { return now }

	// 先跑一次:在跑且够久 → 计数清零
	s.check(context.Background())
	if st := s.Status(); st.Tripped || st.Crashes != 0 {
		t.Fatalf("初始不该触发: %+v", st)
	}

	// 连续三次「上次在跑、这次不在」→ 第 3 次触发
	for i := 0; i < 3; i++ {
		s.lastSeen = true // 模拟上一轮在跑
		ctl.running = false
		s.check(context.Background())
		now = now.Add(10 * time.Second)
	}
	st := s.Status()
	if !st.Tripped || st.Crashes != 3 {
		t.Fatalf("应在 3 次后触发: %+v", st)
	}
	if st.LastError == "" {
		t.Fatal("触发时要给出可读原因")
	}

	// 恢复:跑够 ShortRun
	ctl.running = true
	ctl.uptime = dur(time.Minute)
	s.check(context.Background())
	if st := s.Status(); st.Tripped || st.Crashes != 0 {
		t.Fatalf("稳定运行后应解除: %+v", st)
	}
}

// 停着不动时不该一直累加(只有「上次在跑」才算一次崩溃)。
func TestWatchdogDoesNotCountWhenStopped(t *testing.T) {
	ctl := &fakeCtl{running: false}
	s := New(ctl, Options{Threshold: 2})
	for i := 0; i < 5; i++ {
		s.check(context.Background())
	}
	if st := s.Status(); st.Crashes != 0 || st.Tripped {
		t.Fatalf("一直停着不该累加: %+v", st)
	}
}

// 运行不到 ShortRun 就又没了,仍计入崩溃(起来就崩的情况)。
func TestWatchdogCountsShortRuns(t *testing.T) {
	ctl := &fakeCtl{running: true, uptime: dur(2 * time.Second)}
	s := New(ctl, Options{Threshold: 3, ShortRun: 30 * time.Second})
	// 短运行不满足「稳定」,不清零
	s.check(context.Background())
	if st := s.Status(); st.Crashes != 0 {
		t.Fatalf("短运行不该清零: %+v", st)
	}
	// 反复短运行后崩掉
	for i := 0; i < 3; i++ {
		s.lastSeen = true
		ctl.running = false
		s.check(context.Background())
		ctl.running = true
		ctl.uptime = dur(2 * time.Second)
		s.check(context.Background())
	}
	if st := s.Status(); !st.Tripped {
		t.Fatalf("反复短运行应触发: %+v", st)
	}
}

// Reset 能手动解除。
func TestWatchdogReset(t *testing.T) {
	ctl := &fakeCtl{running: false}
	s := New(ctl, Options{Threshold: 1})
	s.lastSeen = true
	s.check(context.Background())
	if !s.Status().Tripped {
		t.Fatal("阈值 1 应立即触发")
	}
	s.Reset()
	if st := s.Status(); st.Tripped || st.Crashes != 0 {
		t.Fatalf("Reset 后应清空: %+v", st)
	}
}

// ctl 为空时 Run 直接返回,不 panic。
func TestRunWithoutController(t *testing.T) {
	s := New(nil, Options{})
	done := make(chan struct{})
	go func() { defer close(done); s.Run(context.Background()) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("没有 ctl 时 Run 应立即返回")
	}
}
