package device

import (
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	wgdevice "github.com/metacubex/wireguard-go/device"
	"github.com/metacubex/wireguard-go/tun"
)

type openBoxAmneziaIdleMockTUN struct {
	batchSize int
	events    chan tun.Event
	wake      chan []byte
	closeCh   chan struct{}
	closeOnce sync.Once
	idleCalls atomic.Int32
}

func (m *openBoxAmneziaIdleMockTUN) File() *os.File                 { return nil }
func (m *openBoxAmneziaIdleMockTUN) Write([][]byte, int) (int, error) { return 0, nil }
func (m *openBoxAmneziaIdleMockTUN) MTU() (int, error)              { return 1408, nil }
func (m *openBoxAmneziaIdleMockTUN) Name() (string, error)          { return "mock0", nil }
func (m *openBoxAmneziaIdleMockTUN) Events() <-chan tun.Event       { return m.events }
func (m *openBoxAmneziaIdleMockTUN) BatchSize() int                 { return m.batchSize }
func (m *openBoxAmneziaIdleMockTUN) Close() error {
	m.closeOnce.Do(func() { close(m.closeCh) })
	return nil
}
func (m *openBoxAmneziaIdleMockTUN) WaitRead(onIdle func()) error {
	select {
	case pkt := <-m.wake:
		m.wake <- pkt
		return nil
	case <-m.closeCh:
		return os.ErrClosed
	default:
	}
	if onIdle != nil {
		onIdle()
		m.idleCalls.Add(1)
	}
	select {
	case pkt := <-m.wake:
		m.wake <- pkt
		return nil
	case <-m.closeCh:
		return os.ErrClosed
	}
}
func (m *openBoxAmneziaIdleMockTUN) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	select {
	case pkt := <-m.wake:
		sizes[0] = copy(bufs[0][offset:], pkt)
		return 1, nil
	case <-m.closeCh:
		return 0, os.ErrClosed
	}
}

func TestOpenBoxAmneziaWGIdleBufferRelease(t *testing.T) {
	mock := &openBoxAmneziaIdleMockTUN{
		batchSize: 64,
		events:    make(chan tun.Event),
		wake:      make(chan []byte, 4),
		closeCh:   make(chan struct{}),
	}
	dev := &Device{
		log:    wgdevice.NewLogger(wgdevice.LogLevelSilent, ""),
		closed: make(chan struct{}),
	}
	dev.tun.device = mock
	dev.queue.encryption = &outboundQueue{
		c: make(chan *QueueOutboundElementsContainer, QueueOutboundSize),
	}
	dev.PopulatePools()
	dev.state.stopping.Add(1)
	dev.queue.encryption.wg.Add(1)

	done := make(chan struct{})
	go func() {
		dev.RoutineReadFromTUN()
		close(done)
	}()

	deadline := time.Now().Add(time.Second)
	for mock.idleCalls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if mock.idleCalls.Load() == 0 {
		t.Fatal("expected WaitRead onIdle callback while idle")
	}

	dev.pool.messageBuffers.lock.Lock()
	outstandingIdle := dev.pool.messageBuffers.count
	dev.pool.messageBuffers.lock.Unlock()
	if outstandingIdle != 0 {
		t.Fatalf("expected 0 outstanding message buffers while idle, got %d", outstandingIdle)
	}

	beforeSecondIdle := mock.idleCalls.Load()
	pkt := make([]byte, 20)
	pkt[0] = 0x45
	mock.wake <- pkt

	deadlineAfter := time.Now().Add(time.Second)
	for time.Now().Before(deadlineAfter) {
		if mock.idleCalls.Load() > beforeSecondIdle {
			dev.pool.messageBuffers.lock.Lock()
			cnt := dev.pool.messageBuffers.count
			dev.pool.messageBuffers.lock.Unlock()
			if cnt == 0 {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}

	dev.pool.messageBuffers.lock.Lock()
	outstandingAfter := dev.pool.messageBuffers.count
	dev.pool.messageBuffers.lock.Unlock()
	if mock.idleCalls.Load() <= beforeSecondIdle || outstandingAfter != 0 {
		t.Fatalf("expected 0 outstanding message buffers after packet read returned to idle (idleCalls=%d->%d, outstanding=%d)",
			beforeSecondIdle, mock.idleCalls.Load(), outstandingAfter)
	}

	dev.state.state.Store(uint32(deviceStateClosed))
	_ = mock.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("RoutineReadFromTUN did not exit on Close")
	}
}
