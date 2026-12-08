package device

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/sagernet/wireguard-go/conn"
	"github.com/sagernet/wireguard-go/tun"
)

// The receiver must own no packet buffers while its readiness waiter blocks,
// including after a receive error. Consecutive readable batches must reuse the
// still-owned buffers without returning them to the pool. A handed-off handshake
// remains owned by its queue until that consumer returns it; the receiver must
// not put it.
func TestOpenBoxWireGuardReceiveIdleBuffers(t *testing.T) {
	for _, scenario := range []string{"discard", "handshake", "error"} {
		t.Run(scenario, func(t *testing.T) {
			const batch = 128
			d := &Device{log: NewLogger(LogLevelSilent, "")}
			d.queue.decryption = &inboundQueue{}
			d.queue.decryption.wg.Add(1)
			d.queue.handshake = &handshakeQueue{c: make(chan QueueHandshakeElement, 1)}
			d.queue.handshake.wg.Add(1)
			d.net.stopping.Add(1)
			var allocated []weak.Pointer[[MaxMessageSize]byte]
			d.pool.messageBuffers = NewWaitPool(batch+1, func() any {
				buffer := new([MaxMessageSize]byte)
				allocated = append(allocated, weak.Make(buffer))
				return buffer
			})
			entered := make(chan struct{}, 1)
			wake := make(chan struct{})
			done := make(chan struct{})
			waitCalls, receiveCalls := 0, 0
			firstBuffers := make([]weak.Pointer[byte], batch)
			wait := func(onIdle func()) error {
				waitCalls++
				if waitCalls == 2 && scenario != "error" {
					// Another batch is already readable: do not call onIdle.
					// Checking outstanding ownership detects Put/Get churn even
					// when sync.Pool would return the very same allocations.
					if got := countOpenBoxOutstanding(d); got != batch {
						t.Errorf("readable receiver prematurely returned buffers: outstanding %d, want %d", got, batch)
					}
					return nil
				}
				onIdle()
				onIdle() // A spurious readiness wake may encounter EAGAIN again.
				entered <- struct{}{}
				if _, ok := <-wake; !ok {
					return net.ErrClosed
				}
				return nil
			}
			receive := func(bufs [][]byte, sizes []int, _ []conn.Endpoint) (int, error) {
				if len(bufs) != batch || len(sizes) != batch {
					t.Errorf("receive capacity changed: %d / %d", len(bufs), len(sizes))
				}
				receiveCalls++
				for i, buffer := range bufs {
					if len(buffer) != MaxMessageSize {
						t.Errorf("short receive buffer: %d", len(buffer))
					}
					if receiveCalls == 1 {
						firstBuffers[i] = weak.Make(&buffer[0])
					} else {
						wantSame := scenario != "handshake" || i != 0
						if same := firstBuffers[i].Value() == &buffer[0]; same != wantSame {
							t.Errorf("buffer %d reuse=%v, want %v (handoff must retain ownership)", i, same, wantSame)
						}
					}
				}
				if scenario == "error" {
					return 0, errors.New("temporary receive failure")
				}
				sizes[0] = 1 // Discarded before message parsing.
				if scenario == "handshake" && receiveCalls == 1 {
					binary.LittleEndian.PutUint32(bufs[0], MessageInitiationType)
					sizes[0] = MessageInitiationSize
					bufs[0][MessageInitiationSize-1] = 0x75
				}
				return 1, nil
			}
			go func() {
				defer close(done)
				d.routineReceiveIncoming(batch, receive, wait)
			}()
			t.Cleanup(func() {
				close(wake)
				select {
				case <-done:
				case <-time.After(3 * time.Second):
					t.Error("receiver did not exit after readiness close")
				}
			})
			awaitOpenBoxWait(t, entered)
			if len(allocated) != 0 {
				t.Fatalf("idle receiver preallocated %d packet buffers", len(allocated))
			}
			wake <- struct{}{}
			awaitOpenBoxWait(t, entered)
			wantAllocated := batch
			if scenario == "handshake" {
				wantAllocated++ // Only the handed-off slot needs a replacement.
			}
			if len(allocated) != wantAllocated {
				t.Fatalf("allocated %d packet buffers, want %d", len(allocated), wantAllocated)
			}
			// sync.Pool is allowed to cache a returned batch until subsequent GC.
			runtime.GC()
			runtime.GC()
			wantRetained := 0
			if scenario == "handshake" {
				wantRetained = 1
			}
			if outstanding := countOpenBoxOutstanding(d); outstanding != uint32(wantRetained) {
				t.Fatalf("idle pool accounts for %d buffers, want %d in-flight", outstanding, wantRetained)
			}
			if retained := countOpenBoxBuffers(allocated); retained != wantRetained {
				t.Fatalf("idle receiver retained %d buffers, want only %d in-flight", retained, wantRetained)
			}
			if scenario == "handshake" {
				returnOpenBoxHandshake(t, d)
				if outstanding := countOpenBoxOutstanding(d); outstanding != 0 {
					t.Fatalf("consumed handshake left %d outstanding buffers", outstanding)
				}
				runtime.GC()
				runtime.GC()
				if retained := countOpenBoxBuffers(allocated); retained != 0 {
					t.Fatalf("consumed handshake retained %d buffers", retained)
				}
			}
		})
	}
}

func countOpenBoxOutstanding(d *Device) uint32 {
	d.pool.messageBuffers.lock.Lock()
	defer d.pool.messageBuffers.lock.Unlock()
	return d.pool.messageBuffers.count
}

func countOpenBoxBuffers(buffers []weak.Pointer[[MaxMessageSize]byte]) int {
	count := 0
	for _, buffer := range buffers {
		if buffer.Value() != nil {
			count++
		}
	}
	return count
}

func returnOpenBoxHandshake(t *testing.T, d *Device) {
	t.Helper()
	elem := <-d.queue.handshake.c
	if elem.msgType != MessageInitiationType || len(elem.packet) != MessageInitiationSize || elem.packet[len(elem.packet)-1] != 0x75 {
		t.Fatal("handed-off handshake changed while receiver returned its other buffers")
	}
	d.PutMessageBuffer(elem.buffer)
}

func awaitOpenBoxWait(t *testing.T, entered <-chan struct{}) {
	t.Helper()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("receiver did not return to its readiness wait")
	}
}

type openboxBatchBind struct{ conn.Bind }

func (*openboxBatchBind) BatchSize() int { return 128 }
func (*openboxBatchBind) Close() error   { return nil }

type openboxSingleTUN struct {
	tun.Device
	done   chan struct{}
	events chan tun.Event
	reads  chan int
	once   sync.Once
}

func (*openboxSingleTUN) BatchSize() int             { return 1 }
func (*openboxSingleTUN) MTU() (int, error)          { return 1408, nil }
func (t *openboxSingleTUN) Events() <-chan tun.Event { return t.events }
func (t *openboxSingleTUN) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	t.reads <- len(bufs)
	<-t.done
	return 0, os.ErrClosed
}
func (t *openboxSingleTUN) Close() error {
	t.once.Do(func() {
		close(t.done)
		close(t.events)
	})
	return nil
}

func TestOpenBoxWireGuardTUNUsesItsOwnBatchSize(t *testing.T) {
	virtualTUN := &openboxSingleTUN{
		done: make(chan struct{}), events: make(chan tun.Event), reads: make(chan int, 1),
	}
	d := NewDevice(context.Background(), virtualTUN, &openboxBatchBind{}, NewLogger(LogLevelSilent, ""), 1)
	defer d.Close()
	select {
	case got := <-virtualTUN.reads:
		if got != 1 {
			t.Fatalf("single-packet TUN received %d buffers from the network batch", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("TUN read did not start")
	}
	if got := d.BatchSize(); got != 128 {
		t.Fatalf("device network/pool maximum batch changed to %d", got)
	}
}
