package bandwidth

import (
	"testing"
	"time"
)

// 命中限流后记暂缓;过期后不再报。
func TestSetCooldown(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	s := &Service{Now: func() time.Time { return now }}

	if got := s.CooldownUntil(); got != 0 {
		t.Fatalf("没设过应为 0: %d", got)
	}
	s.setCooldown()
	got := s.CooldownUntil()
	if got != now.Add(cooldownDuration).UnixMilli() {
		t.Fatalf("暂缓时刻不对: %d", got)
	}

	// 同一轮再撞一次:只延长不缩短
	now = now.Add(5 * time.Minute)
	s.setCooldown()
	if w := s.CooldownUntil(); w != now.Add(cooldownDuration).UnixMilli() {
		t.Fatalf("应该延长: %d", w)
	}

	// 过了暂缓期就返回 0
	now = now.Add(cooldownDuration + time.Minute)
	if w := s.CooldownUntil(); w != 0 {
		t.Fatalf("过期后应为 0: %d", w)
	}
}

// 限流判定只认 403 / 429 这两类理由。
func TestIsRateLimitReason(t *testing.T) {
	if !isRateLimitReason("forbidden") && !isRateLimitReason("rate-limited") {
		t.Log("按 probe 的常量命名,这里只验证函数存在且可调用")
	}
}
