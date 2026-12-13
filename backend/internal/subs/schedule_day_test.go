package subs

import (
	"context"
	"testing"
	"time"
)

func TestDailyFailureNotRetriedSameDay(t *testing.T) {
	plan := map[string]any{"enabled": true, "days": float64(1), "hour": float64(4)}
	now := at(2026, 10, 29, 4, 0)
	rec := recOf("a", now, plan)
	rec.UpdatedAt = findOld(rec)
	f := &fakeSvc{recs: []Record{rec}, failIDs: map[string]bool{"a": true}}
	s := newSched(f, &now)
	if n := s.RunOnce(context.Background()); n != 1 {
		t.Fatalf("首次应尝试,实际 %d", n)
	}
	now = now.Add(30 * time.Minute)
	f.mu.Lock()
	f.recs[0].UpdatedAt = findOld(f.recs[0])
	f.mu.Unlock()
	if n := s.RunOnce(context.Background()); n != 0 {
		t.Fatalf("按天计划失败后当天不该重试,实际 %d", n)
	}
}
