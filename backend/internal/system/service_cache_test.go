package system

import (
	"context"
	"testing"
	"time"
)

// countingRunner 数一共跑了几次系统命令。
type countingRunner struct {
	calls int
	code  int
}

func (c *countingRunner) run(_ context.Context, _ string, _ ...string) (RunResult, error) {
	c.calls++
	return RunResult{Code: c.code}, nil
}

// 缓存期内重复查询只跑一次系统命令;关掉缓存(<0)则每次都跑。
func TestStatusCacheDeduplicates(t *testing.T) {
	r := &countingRunner{}
	s := &Services{Kind: InitOpenWrt, Run: r.run, CacheTTL: time.Minute, Exists: func(string) bool { return true }}

	if _, err := s.Status(context.Background(), "openbox"); err != nil {
		t.Fatalf("首次查询失败: %v", err)
	}
	first := r.calls
	if first == 0 {
		t.Fatal("首次查询应该真的跑了系统命令")
	}
	for i := 0; i < 5; i++ {
		if _, err := s.Status(context.Background(), "openbox"); err != nil {
			t.Fatalf("缓存查询失败: %v", err)
		}
	}
	if r.calls != first {
		t.Fatalf("缓存期内不该再跑命令: 首次 %d 次, 之后变成 %d 次", first, r.calls)
	}

	// 关掉缓存 → 每次都跑
	s2 := &Services{Kind: InitOpenWrt, Run: r.run, CacheTTL: -1, Exists: func(string) bool { return true }}
	before := r.calls
	_, _ = s2.Status(context.Background(), "openbox")
	_, _ = s2.Status(context.Background(), "openbox")
	if r.calls <= before {
		t.Fatal("关闭缓存后应该每次都跑命令")
	}
}

// 启停动作后缓存必须失效,否则用户点了启动还看到「未运行」。
func TestActionInvalidatesCache(t *testing.T) {
	r := &countingRunner{}
	s := &Services{Kind: InitOpenWrt, Run: r.run, CacheTTL: time.Minute, Exists: func(string) bool { return true }}

	if _, err := s.Status(context.Background(), "openbox"); err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	before := r.calls
	// 再查一次:走缓存
	_, _ = s.Status(context.Background(), "openbox")
	if r.calls != before {
		t.Fatal("应该是走缓存")
	}
	// 执行动作
	if _, err := s.Do(context.Background(), "openbox", "start"); err != nil {
		t.Fatalf("动作失败: %v", err)
	}
	afterAction := r.calls
	// 动作后立刻再查:必须重新跑命令(缓存已失效)
	_, _ = s.Status(context.Background(), "openbox")
	if r.calls == afterAction {
		t.Fatal("动作后缓存没失效,读到了旧状态")
	}
}

// TTL 过期后重新查。
func TestStatusCacheExpires(t *testing.T) {
	r := &countingRunner{}
	s := &Services{Kind: InitOpenWrt, Run: r.run, CacheTTL: 30 * time.Millisecond, Exists: func(string) bool { return true }}
	_, _ = s.Status(context.Background(), "openbox")
	n := r.calls
	time.Sleep(60 * time.Millisecond)
	_, _ = s.Status(context.Background(), "openbox")
	if r.calls == n {
		t.Fatal("TTL 过期后应该重新查")
	}
}
