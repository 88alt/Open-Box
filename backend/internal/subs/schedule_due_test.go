package subs

import "testing"

func TestDueNowMatchesUpstreamWindows(t *testing.T) {
	daily := map[string]any{"enabled": true, "days": float64(1), "hour": float64(4)}
	// 上次 20:00,今天 4:00 只过了 8 小时,不够 12 小时,不拉。
	rec := recOf("a", at(2026, 10, 28, 20, 0), daily)
	if dueNow(rec, at(2026, 10, 29, 4, 0), cst) {
		t.Fatal("按天计划不该在 8 小时后就拉")
	}
	// 上次 15:00,今天 4:00 过了 13 小时,到点。
	rec = recOf("a", at(2026, 10, 28, 15, 0), daily)
	if !dueNow(rec, at(2026, 10, 29, 4, 0), cst) {
		t.Fatal("按天计划 13 小时后应到点")
	}
	// 不在设定小时不拉。
	if dueNow(rec, at(2026, 10, 29, 5, 0), cst) {
		t.Fatal("只在 4 点看")
	}
	// 按小时:差 1 分钟内也算到点。
	hourly := map[string]any{"enabled": true, "mode": "hours", "hours": float64(6)}
	rec = recOf("a", at(2026, 10, 28, 10, 0), hourly)
	if !dueNow(rec, at(2026, 10, 28, 15, 59), cst) {
		t.Fatal("提前 1 分钟应到点")
	}
	if dueNow(rec, at(2026, 10, 28, 15, 58), cst) {
		t.Fatal("还差 2 分钟不该拉")
	}
}
