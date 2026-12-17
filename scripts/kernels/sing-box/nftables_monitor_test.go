//go:build linux

package nftables

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdlayher/netlink"
	"github.com/mdlayher/netlink/nltest"
	"golang.org/x/sys/unix"
)

func openBoxMonitorFixture(t *testing.T, fn nltest.Func, options ...MonitorOption) (*Monitor, <-chan struct{}, *atomic.Int32) {
	t.Helper()
	m := NewMonitor(options...)
	m.conn = nltest.Dial(fn)
	closes := new(atomic.Int32)
	m.closer = func() error { closes.Add(1); return m.conn.Close() }
	done := make(chan struct{})
	go func() { m.monitor(); close(done) }()
	t.Cleanup(func() { _ = m.Close(); _ = m.conn.Close() })
	return m, done, closes
}

func openBoxMonitorEvent(t *testing.T, m *Monitor) *MonitorEvents {
	t.Helper()
	select {
	case event, ok := <-m.eventCh:
		if !ok {
			t.Fatal("monitor closed before the expected event")
		}
		return event
	case <-time.After(time.Second):
		t.Fatal("monitor stopped delivering events")
		return nil
	}
}

func TestOpenBoxMonitorRecoversAfterOverflow(t *testing.T) {
	var calls atomic.Int32
	m, done, closes := openBoxMonitorFixture(t, func([]netlink.Message) ([]netlink.Message, error) {
		switch calls.Add(1) {
		case 1:
			return nil, os.NewSyscallError("recvmsg", unix.ENOBUFS)
		case 2:
			return []netlink.Message{{Header: netlink.Header{Type: genHeaderType}, Data: make([]byte, 4)}}, nil
		default:
			return nil, unix.EPERM
		}
	}, WithMonitorEventBuffer(4), WithMonitorObject(MonitorObjectRuleset))
	if event := openBoxMonitorEvent(t, m); !errors.Is(event.GeneratedBy.Error, unix.ENOBUFS) {
		t.Fatal("overflow was hidden", event)
	}
	if event := openBoxMonitorEvent(t, m); event.GeneratedBy.Error != nil || event.GeneratedBy.Type != MonitorEventType(unix.NFT_MSG_NEWGEN) {
		t.Fatal("monitor did not resume after overflow", event)
	}
	if event := openBoxMonitorEvent(t, m); !errors.Is(event.GeneratedBy.Error, unix.EPERM) {
		t.Fatal("fatal error was hidden", event)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("fatal monitor did not exit")
	}
	if closes.Load() != 1 {
		t.Fatal("monitor socket was not closed exactly once", closes.Load())
	}
	_ = m.Close()
	if closes.Load() != 1 {
		t.Fatal("closed socket was closed again", closes.Load())
	}
}

func TestOpenBoxMonitorFatalErrorClosesSocket(t *testing.T) {
	m, done, closes := openBoxMonitorFixture(t, func([]netlink.Message) ([]netlink.Message, error) {
		return nil, unix.EPERM
	}, WithMonitorEventBuffer(1))
	_ = openBoxMonitorEvent(t, m)
	<-done
	if closes.Load() != 1 {
		t.Fatal("fatal receive leaked the monitor connection", closes.Load())
	}
}

func TestOpenBoxMonitorCloseReleasesBackpressure(t *testing.T) {
	var calls atomic.Int32
	var closeOnce sync.Once
	closed := make(chan struct{})
	m := NewMonitor(WithMonitorEventBuffer(1), WithMonitorObject(MonitorObjectRuleset))
	m.conn = nltest.Dial(func([]netlink.Message) ([]netlink.Message, error) {
		if calls.Add(1) == 1 {
			message := netlink.Message{Header: netlink.Header{Type: genHeaderType}, Data: make([]byte, 4)}
			return []netlink.Message{message, message}, nil
		}
		<-closed
		return nil, os.ErrClosed
	})
	m.closer = func() error { closeOnce.Do(func() { close(closed) }); return m.conn.Close() }
	done := make(chan struct{})
	go func() { m.monitor(); close(done) }()
	t.Cleanup(func() {
		_ = m.Close()
		// Also release the old implementation after its expected red test.
		for range m.eventCh {
		}
	})
	for deadline := time.Now().Add(time.Second); len(m.eventCh) == 0 && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
	}
	if len(m.eventCh) == 0 {
		t.Fatal("fixture did not fill its output queue")
	}
	_ = m.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("closed monitor remained blocked on a slow consumer")
	}
}

func TestOpenBoxMonitorFilteredGeneration(t *testing.T) {
	var calls atomic.Int32
	m, _, _ := openBoxMonitorFixture(t, func([]netlink.Message) ([]netlink.Message, error) {
		if calls.Add(1) == 1 {
			return []netlink.Message{{Header: netlink.Header{Type: genHeaderType}, Data: make([]byte, 4)}}, nil
		}
		return nil, unix.EPERM
	}, WithMonitorEventBuffer(2), WithMonitorObject(MonitorObjectRules))
	if event := openBoxMonitorEvent(t, m); event.GeneratedBy.Error != nil || event.GeneratedBy.Type != MonitorEventType(unix.NFT_MSG_NEWGEN) {
		t.Fatal("object filter suppressed the generation boundary", event)
	}
}

func TestOpenBoxMonitorRealOverflow(t *testing.T) {
	if os.Getenv("OPENBOX_NFT_LIVE") != "1" {
		t.Skip("opt-in isolated Linux network namespace")
	}
	self, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		t.Fatal(err)
	}
	init, err := os.Readlink("/proc/1/ns/net")
	if err != nil || self == init {
		t.Fatal("refusing to flood the host network namespace", self, init, err)
	}
	conn, err := New(WithSockOptions(func(c *netlink.Conn) error { return c.SetReadBuffer(4096) }))
	if err != nil {
		t.Fatal(err)
	}
	m := NewMonitor(WithMonitorEventBuffer(1), WithMonitorObject(MonitorObjectRuleset))
	events, err := conn.AddGenerationalMonitor(m)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close(); _ = m.conn.Close() })
	raw, err := m.conn.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var size int
	if err = raw.Control(func(fd uintptr) {
		size, err = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_RCVBUF)
	}); err != nil {
		t.Fatal(err)
	}
	if size/2 < 1<<20 {
		t.Fatal("monitor socket did not receive its own 1 MiB buffer", size)
	}
	// Force the real kernel to lose multicast messages while the consumer is
	// stalled. This affects only this test socket, never a system sysctl.
	var optionErr error
	if err = raw.Control(func(fd uintptr) {
		optionErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_RCVBUF, 4096)
	}); err != nil || optionErr != nil {
		t.Fatal(err, optionErr)
	}
	generator, err := New()
	if err != nil {
		t.Fatal(err)
	}
	table := generator.AddTable(&Table{Family: TableFamilyIPv4, Name: fmt.Sprintf("openbox_b42_%d", os.Getpid())})
	if err = generator.Flush(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { generator.DelTable(table); _ = generator.Flush() })
	for i := 0; i < 256; i++ {
		chain := generator.AddChain(&Chain{Table: table, Name: fmt.Sprintf("burst_%d", i)})
		generator.DelChain(chain)
		if err = generator.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	lost := false
	for deadline := time.After(3 * time.Second); !lost; {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("monitor closed during real overflow")
			}
			lost = event.GeneratedBy != nil && errors.Is(event.GeneratedBy.Error, unix.ENOBUFS)
		case <-deadline:
			t.Fatal("fixture did not produce a real ENOBUFS")
		}
	}
	marker := generator.AddChain(&Chain{Table: table, Name: "after_overflow"})
	if err = generator.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err = generator.ListChain(table, marker.Name); err != nil {
		t.Fatal("fixture marker was not committed", err)
	}
	found := false
	for deadline := time.After(3 * time.Second); !found; {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("monitor closed instead of recovering")
			}
			t.Logf("after loss: generation=%+v changes=%d", event.GeneratedBy, len(event.Changes))
			for _, change := range event.Changes {
				t.Logf("change: type=%d data=%+v error=%v", change.Type, change.Data, change.Error)
				if chain, ok := change.Data.(*Chain); ok && chain.Name == marker.Name {
					found = true
				}
			}
		case <-deadline:
			t.Fatal("real nftables events did not resume after overflow")
		}
	}
	t.Log("real kernel ENOBUFS reported and subsequent nftables generation received")
}
