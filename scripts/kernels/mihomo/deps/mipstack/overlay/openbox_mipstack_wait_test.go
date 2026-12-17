package mipstack

import (
	"net/netip"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestOpenBoxWaitReadIdleAndClose(t *testing.T) {
	stack, err := New(Config{
		LocalAddresses: []netip.Prefix{netip.MustParsePrefix("10.0.0.2/24")},
		MTU:            1408,
	})
	if err != nil {
		t.Fatalf("mipstack.New: %v", err)
	}
	if err := stack.Start(); err != nil {
		t.Fatalf("stack.Start: %v", err)
	}

	var idleCalls atomic.Int32
	done := make(chan error, 1)
	go func() {
		done <- stack.WaitRead(func() {
			idleCalls.Add(1)
		})
	}()

	deadline := time.Now().Add(500 * time.Millisecond)
	for idleCalls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if idleCalls.Load() != 1 {
		t.Fatalf("expected onIdle called once while empty, got %d", idleCalls.Load())
	}

	// Enqueue one outbound packet and confirm WaitRead unblocks without losing it.
	slot, ok := stack.outbound.tryReserve()
	if !ok {
		t.Fatal("tryReserve failed")
	}
	pkt := make([]byte, 20)
	if !stack.outbound.enqueueReservedPacket(slot, pkt, false, true) {
		t.Fatal("enqueueReservedPacket failed")
	}

	select {
	case werr := <-done:
		if werr != nil {
			t.Fatalf("WaitRead failed after enqueue: %v", werr)
		}
	case <-time.After(time.Second):
		t.Fatal("WaitRead did not wake up after packet enqueue")
	}

	bufs := [][]byte{make([]byte, 64)}
	sizes := make([]int, 1)
	n, rerr := stack.Read(bufs, sizes, 0)
	if rerr != nil || n != 1 || sizes[0] != len(pkt) {
		t.Fatalf("Read after WaitRead got n=%d sizes=%v err=%v", n, sizes, rerr)
	}

	// Empty again -> blocking WaitRead returns os.ErrClosed immediately on Close.
	closedDone := make(chan error, 1)
	go func() {
		closedDone <- stack.WaitRead(func() { idleCalls.Add(1) })
	}()
	time.Sleep(20 * time.Millisecond)
	_ = stack.Close()

	select {
	case werr := <-closedDone:
		if werr != os.ErrClosed {
			t.Fatalf("expected os.ErrClosed on Close, got %v", werr)
		}
	case <-time.After(time.Second):
		t.Fatal("WaitRead blocked after Close")
	}
}
