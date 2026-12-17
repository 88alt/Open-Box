package session

import (
	"context"
	"net"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/transport/anytls/padding"
)

func TestOpenBoxAnyTLSLazyIdlePool(t *testing.T) {
	var pad atomic.Pointer[padding.PaddingFactory]
	padding.UpdatePaddingScheme(padding.DefaultPaddingScheme, &pad)

	runtime.GC()
	baseGoroutines := runtime.NumGoroutine()

	clients := make([]*Client, 200)
	for i := range clients {
		clients[i] = NewClient(
			context.Background(),
			func(context.Context) (net.Conn, error) {
				c, s := net.Pipe()
				srv := NewServerSession(s, func(st *Stream) { _ = st.Close() }, &pad)
				go srv.Run()
				return c, nil
			},
			&pad,
			"",
			0,
			0,
			0,
			false,
		)
		if clients[i].idleSession != nil || clients[i].cleanupStarted {
			t.Fatalf("client %d initialized idle pool eagerly", i)
		}
	}
	t.Cleanup(func() {
		for _, c := range clients {
			if c != nil {
				_ = c.Close()
			}
		}
	})

	if delta := runtime.NumGoroutine() - baseGoroutines; delta > 4 {
		t.Fatalf("200 idle NewClient spawned %d goroutines (expected <= 4)", delta)
	}

	active := clients[0]
	stream1, err := active.CreateStream(context.Background())
	if err != nil {
		t.Fatalf("CreateStream 1: %v", err)
	}
	_ = stream1.Close()

	active.idleSessionLock.Lock()
	initialized := active.idleSession != nil && active.cleanupStarted
	poolLen := 0
	if active.idleSession != nil {
		poolLen = active.idleSession.Len()
	}
	active.idleSessionLock.Unlock()
	if !initialized || poolLen != 1 {
		t.Fatalf("expected lazy idle pool initialized with 1 session, init=%v len=%d", initialized, poolLen)
	}

	// Second CreateStream reuses the idle session without dialing a second connection.
	stream2, err := active.CreateStream(context.Background())
	if err != nil {
		t.Fatalf("CreateStream 2: %v", err)
	}
	if active.sessionCounter.Load() != 1 {
		t.Fatalf("expected session reuse (counter=1), got %d", active.sessionCounter.Load())
	}
	_ = stream2.Close()

	// Expired idle session is cleaned up by idleCleanupExpTime.
	active.idleCleanupExpTime(time.Now().Add(time.Minute))
	active.idleSessionLock.Lock()
	afterCleanLen := active.idleSession.Len()
	active.idleSessionLock.Unlock()
	if afterCleanLen != 0 {
		t.Fatalf("expected expired idle session removed, got len=%d", afterCleanLen)
	}

	_ = active.Close()
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= baseGoroutines+2 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("goroutines did not settle after Close(): base=%d now=%d", baseGoroutines, runtime.NumGoroutine())
}
