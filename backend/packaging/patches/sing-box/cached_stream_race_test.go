package bufio

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"

	"github.com/sagernet/sing/common/buf"
)

type openBoxEOFConn struct{ net.Conn }

func (openBoxEOFConn) Read([]byte) (int, error) { return 0, io.EOF }
func (openBoxEOFConn) Close() error             { return nil }

func TestOpenBoxCachedStreamConcurrentClose(t *testing.T) {
	for _, reader := range []bool{false, true} {
		for i := 0; i < 300; i++ {
			buffer := buf.As([]byte("cached"))
			var c interface {
				Read([]byte) (int, error)
				Close() error
				ReadCached() *buf.Buffer
				ReaderReplaceable() bool
			}
			if reader {
				c = NewCachedReader(bytes.NewReader(nil), buffer)
			} else {
				c = NewCachedConn(openBoxEOFConn{}, buffer)
			}
			var wg sync.WaitGroup
			wg.Add(3)
			go func() { defer wg.Done(); _, _ = c.Read(make([]byte, 2)); _ = c.ReaderReplaceable() }()
			go func() {
				defer wg.Done()
				if b := c.ReadCached(); b != nil {
					b.Release()
				}
			}()
			go func() { defer wg.Done(); _ = c.Close() }()
			wg.Wait()
		}
	}
}

func TestOpenBoxCachedStreamWriteToConsumesBuffer(t *testing.T) {
	for _, reader := range []bool{false, true} {
		buffer := buf.As([]byte("cached"))
		var c interface {
			WriteTo(io.Writer) (int64, error)
			Close() error
			ReadCached() *buf.Buffer
		}
		if reader {
			c = NewCachedReader(bytes.NewReader(nil), buffer)
		} else {
			c = NewCachedConn(openBoxEOFConn{}, buffer)
		}
		var output bytes.Buffer
		_, _ = c.WriteTo(&output)
		if got := output.String(); got != "cached" {
			t.Fatalf("got %q", got)
		}
		if b := c.ReadCached(); b != nil {
			b.Release()
			t.Fatal("WriteTo left an already written buffer cached")
		}
		_ = c.Close()
	}
}
