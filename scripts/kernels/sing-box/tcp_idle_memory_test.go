//go:build !windows

package bufio

import (
	"errors"
	"io"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
	"weak"

	"github.com/sagernet/sing/common/buf"
	N "github.com/sagernet/sing/common/network"
	"golang.org/x/sys/unix"
)

type openBoxTCPObservedRawConn struct {
	syscall.RawConn
	after func(bool)
}

func (c openBoxTCPObservedRawConn) Read(f func(uintptr) bool) error {
	return c.RawConn.Read(func(fd uintptr) bool {
		done := f(fd)
		c.after(done)
		return done
	})
}

type openBoxTCPFailedRawConn struct {
	syscall.RawConn
	readError error
}

func (c openBoxTCPFailedRawConn) Read(f func(uintptr) bool) error {
	if c.readError != nil {
		return c.readError
	}
	f(^uintptr(0)) // Invalid fd: exercise the actual readv errno path.
	return nil
}

func openBoxTCPAssertReleased(t *testing.T, w *vectorisedSyscallReadWaiter) {
	t.Helper()
	for i := range w.buffers {
		if w.buffers[i] != nil || w.iovecList[i].Base != nil || w.iovecList[i].Len != 0 {
			t.Errorf("slot %d still retains a buffer or iovec", i)
		}
	}
}

// Poll only in the test so that the second read is deterministically ready.
// A scheduler delay must not turn the continuous-read reuse check into an idle read.
func openBoxTCPReadable(t *testing.T, raw syscall.RawConn) {
	t.Helper()
	var pollErr error
	var n int
	err := raw.Control(func(fd uintptr) {
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, pollErr = unix.Poll(fds, 1000)
	})
	if err != nil || pollErr != nil || n != 1 {
		t.Fatalf("wait for queued TCP payload: control=%v poll=%v ready=%d", err, pollErr, n)
	}
}

func TestOpenBoxTCPIdleReleasesOnlyUnownedBuffers(t *testing.T) {
	sender, receiver := TCPPipe(t)
	w, ok := createVectorisedSyscallReadWaiter(receiver)
	if !ok {
		t.Fatal("no syscall read waiter")
	}
	w.InitializeReadWaiter(N.ReadWaitOptions{BatchSize: DefaultBatchSize, IncreaseBuffer: true, FrontHeadroom: 13, RearHeadroom: 11})
	raw := w.rawConn
	if _, err := sender.Write([]byte{'a'}); err != nil {
		t.Fatal(err)
	}
	openBoxTCPReadable(t, raw)
	first, err := w.WaitReadBuffers()
	if err != nil || len(first) != 1 {
		t.Fatalf("first read: buffers=%d err=%v", len(first), err)
	}
	defer buf.ReleaseMulti(first)
	if w.iovecList[0].Base != nil {
		t.Error("iovec retains a handed-off buffer")
	}
	unused := append([]*buf.Buffer(nil), w.buffers[1:]...)
	retained := weak.Make(&w.buffers[1].FreeBytes()[0])
	if _, err = sender.Write([]byte{'b'}); err != nil {
		t.Fatal(err)
	}
	openBoxTCPReadable(t, raw)
	second, err := w.WaitReadBuffers()
	if err != nil || len(second) != 1 {
		t.Fatalf("second read: buffers=%d err=%v", len(second), err)
	}
	defer buf.ReleaseMulti(second)
	for i, previous := range unused {
		if previous == nil || w.buffers[i+1] != previous {
			t.Fatalf("continuous readable slot %d was not reused", i+1)
		}
	}
	idle := make(chan struct{}, 1)
	w.rawConn = openBoxTCPObservedRawConn{RawConn: raw, after: func(done bool) {
		if !done {
			openBoxTCPAssertReleased(t, w)
			select {
			case idle <- struct{}{}:
			default:
			}
		}
	}}
	finished := make(chan error, 1)
	var readers sync.WaitGroup
	readers.Add(1)
	go func() {
		defer readers.Done()
		buffers, readErr := w.WaitReadBuffers()
		buf.ReleaseMulti(buffers)
		finished <- readErr
	}()
	t.Cleanup(func() { receiver.Close(); readers.Wait() })
	select {
	case <-idle:
	case <-time.After(2 * time.Second):
		t.Fatal("reader did not enter netpoll wait")
	}
	// Release returns arrays to sync.Pool. A first GC may retain the victim pool;
	// two collections must drop unused arrays while this waiter remains alive.
	runtime.GC()
	runtime.GC()
	if retained.Value() != nil {
		t.Error("idle batch array remains live after two GCs")
	}
	if string(first[0].Bytes()) != "a" || string(second[0].Bytes()) != "b" {
		t.Fatal("idle cleanup released a buffer already handed to the caller")
	}
	receiver.Close()
	select {
	case readErr := <-finished:
		if readErr == nil {
			t.Error("closed reader returned success")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not unblock the idle reader")
	}
	openBoxTCPAssertReleased(t, w)
	runtime.KeepAlive(w)
}

func TestOpenBoxTCPReadErrorsReleaseUnusedBuffers(t *testing.T) {
	for _, mode := range []string{"eof", "raw-error", "syscall-error"} {
		t.Run(mode, func(t *testing.T) {
			sender, receiver := TCPPipe(t)
			w, ok := createVectorisedSyscallReadWaiter(receiver)
			if !ok {
				t.Fatal("no syscall read waiter")
			}
			w.InitializeReadWaiter(N.ReadWaitOptions{BatchSize: DefaultBatchSize, IncreaseBuffer: true})
			if _, err := sender.Write([]byte{'x'}); err != nil {
				t.Fatal(err)
			}
			openBoxTCPReadable(t, w.rawConn)
			delivered, err := w.WaitReadBuffers()
			if err != nil || len(delivered) != 1 {
				t.Fatalf("initial read: buffers=%d err=%v", len(delivered), err)
			}
			defer buf.ReleaseMulti(delivered)
			var expected error
			switch mode {
			case "eof":
				sender.Close()
				expected = io.EOF
			case "raw-error":
				expected = errors.New("raw read failed")
				w.rawConn = openBoxTCPFailedRawConn{RawConn: w.rawConn, readError: expected}
			case "syscall-error":
				expected = syscall.EBADF
				w.rawConn = openBoxTCPFailedRawConn{RawConn: w.rawConn}
			}
			buffers, err := w.WaitReadBuffers()
			if !errors.Is(err, expected) || len(buffers) != 0 {
				t.Fatalf("error read: buffers=%d err=%v want=%v", len(buffers), err, expected)
			}
			openBoxTCPAssertReleased(t, w)
			if string(delivered[0].Bytes()) != "x" {
				t.Fatal("error cleanup released a handed-off buffer")
			}
		})
	}
}
