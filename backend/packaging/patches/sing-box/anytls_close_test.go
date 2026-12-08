package session

import (
	"context"
	"net"
	"runtime"
	"testing"
	"time"

	"github.com/sagernet/sing/common"
)

func TestOpenBoxAnyTLSIdleRetention(t *testing.T) {
	c := NewClient(context.Background(), nil, nil, nil, 0, 0, 0)
	defer c.Close()
	expected := 30 * time.Second
	if common.LowMemory {
		expected = 10 * time.Second
	}
	if c.checkInterval != expected || c.idleSessionTimeout != expected {
		t.Fatal("unexpected idle defaults")
	}
	custom := NewClient(context.Background(), nil, nil, nil, time.Minute, 2*time.Minute, 1)
	defer custom.Close()
	if custom.checkInterval != time.Minute || custom.idleSessionTimeout != 2*time.Minute || custom.minIdleSession != 1 {
		t.Fatal("explicit pool policy changed")
	}
	newSession := func(seq uint64) *Session {
		conn, peer := net.Pipe()
		t.Cleanup(func() { peer.Close() })
		s := NewClientSession(conn, nil, nil)
		s.seq = seq
		c.sessions[seq] = s
		t.Cleanup(func() { s.Close() })
		return s
	}
	old, recent, active := newSession(1), newSession(2), newSession(3)
	old.idleSince = time.Now().Add(-time.Minute)
	recent.idleSince = time.Now()
	c.idleSession.Insert(1, old)
	c.idleSession.Insert(2, recent)
	c.idleCleanup()
	if !old.IsClosed() || recent.IsClosed() || active.IsClosed() {
		t.Fatal("idle cleanup affected recent or active session")
	}
}

func TestOpenBoxAnyTLSCloseReleasesWorkers(t *testing.T) {
	baseline := runtime.NumGoroutine()
	clients := make([]*Client, 64)
	for i := range clients {
		clients[i] = NewClient(context.Background(), nil, nil, nil, time.Hour, time.Hour, 0)
		clients[i].sessionsLock.Lock()
		clients[i].startCleanupLocked()
		clients[i].sessionsLock.Unlock()
	}
	for _, c := range clients {
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > baseline+2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > baseline+2 {
		t.Fatalf("closed pools retained their workers: before %d, after %d", baseline, n)
	}
}

func TestOpenBoxAnyTLSUnusedPoolHasNoWorker(t *testing.T) {
	c := NewClient(context.Background(), nil, nil, nil, time.Hour, time.Hour, 0)
	defer c.Close()
	if c.cleanupRunning {
		t.Fatal("unused pool created a worker")
	}
}

func TestOpenBoxAnyTLSCleanupStopsWhenEmpty(t *testing.T) {
	c := NewClient(context.Background(), nil, nil, nil, time.Hour, time.Hour, 0)
	defer c.Close()
	c.checkInterval = time.Millisecond
	c.sessionsLock.Lock()
	c.startCleanupLocked()
	c.sessionsLock.Unlock()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		c.sessionsLock.Lock()
		running := c.cleanupRunning
		c.sessionsLock.Unlock()
		if !running {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("empty pool kept its worker")
}
