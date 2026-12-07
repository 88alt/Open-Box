package clientapp

import (
	"testing"
	"time"
)

func TestSyncLockDoublesAndCaps(t *testing.T) {
	var l syncLimiter
	now := time.UnixMilli(1)
	for i := 0; i < syncFreeFails; i++ {
		l.fail("ip", now)
	}
	if d := l.blocked("ip", now); d != syncBaseLock {
		t.Fatalf("第一次锁 %v", d)
	}
	l.fail("ip", now)
	if d := l.blocked("ip", now); d != 2*syncBaseLock {
		t.Fatalf("第二次锁 %v", d)
	}
	for i := 0; i < 20; i++ {
		l.fail("ip", now)
	}
	if d := l.blocked("ip", now); d != syncMaxLock {
		t.Fatalf("封顶 %v", d)
	}
	// 隔了很久没有新失败,清零
	later := now.Add(syncForget + time.Hour)
	l.fail("ip", later)
	if d := l.blocked("ip", later); d != 0 {
		t.Fatalf("应已清零: %v", d)
	}
}

func TestSyncLimiterBoundedTable(t *testing.T) {
	var l syncLimiter
	now := time.UnixMilli(1)
	for i := 0; i < syncMaxTracked*3; i++ {
		l.fail(string(rune('a'+i%26))+string(rune(i)), now)
	}
	if len(l.entries) > syncMaxTracked {
		t.Fatalf("表不能无限增长: %d", len(l.entries))
	}
}
