package box

import (
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
)

// 依赖库 sing v0.9.4 的 CachedPacketConn 有一处竞态:缓存包本该只被取走一次,但两个取走点
// 用了两套同步 —— ReadCachedPacket 用原子标志 taken,ReadPacket 用裸检查 c.buffer != nil。
// 并发时 ReadPacket 检查完还没 DecRef,缓存就被置 nil,refs.Add(-1) 打在空指针上。
// GitHub #203 的用户一天崩 7 次,栈就是 sync/atomic.(*Int32).Add ← DecRef ← ReadPacket。
// 补丁(sing-cached-packet-race.patch)让 ReadPacket 也走同一个原子标志。
//
// 这里的判据不依赖 -race,也不靠撞运气:取走一次之后,另一条路必须认账。

// 底层连接:缓存被取走之后才会落到这里,直接回错,不能阻塞(否则测试挂死)
type eofPacketConn struct{ net.PacketConn }

func (eofPacketConn) ReadPacket(buffer *buf.Buffer) (M.Socksaddr, error) {
	return M.Socksaddr{}, io.EOF
}
func (eofPacketConn) WritePacket(buffer *buf.Buffer, destination M.Socksaddr) error { return nil }
func (eofPacketConn) Close() error                                                  { return nil }
func (eofPacketConn) LocalAddr() net.Addr                                           { return nil }
func (eofPacketConn) SetDeadline(t time.Time) error                                 { return nil }
func (eofPacketConn) SetReadDeadline(t time.Time) error                             { return nil }
func (eofPacketConn) SetWriteDeadline(t time.Time) error                            { return nil }

func newCached(t *testing.T) *bufio.CachedPacketConn {
	t.Helper()
	cached := buf.NewSize(64)
	if _, err := cached.Write([]byte("hello")); err != nil {
		t.Fatalf("写缓存失败: %v", err)
	}
	return bufio.NewCachedPacketConn(eofPacketConn{}, cached, M.Socksaddr{Port: 53})
}

func TestOpenBoxCachedPacketTakenOnce(t *testing.T) {
	// ReadPacket 先取走 → ReadCachedPacket 必须认账返回 nil。
	// 打补丁前它会赢下 CAS,把一个 Buffer 已经是 nil 的包交给调用方(又一处空指针)。
	c := newCached(t)
	out := buf.NewSize(64)
	defer out.Release()
	destination, err := c.ReadPacket(out)
	if err != nil {
		t.Fatalf("第一次 ReadPacket 应当拿到缓存包: %v", err)
	}
	if destination.Port != 53 {
		t.Fatalf("目的地址不对: %v", destination)
	}
	if got := string(out.Bytes()); got != "hello" {
		t.Fatalf("缓存内容不对: %q", got)
	}
	if packet := c.ReadCachedPacket(); packet != nil {
		t.Fatalf("缓存已经被 ReadPacket 取走,ReadCachedPacket 必须返回 nil,实际拿到 %+v", packet)
	}
}

func TestOpenBoxCachedPacketTakenOnceReverse(t *testing.T) {
	// 反过来:ReadCachedPacket 先取走 → ReadPacket 落到底层(这里是 EOF),不能再碰那块缓存
	c := newCached(t)
	packet := c.ReadCachedPacket()
	if packet == nil || packet.Buffer == nil {
		t.Fatalf("第一次 ReadCachedPacket 应当拿到缓存包")
	}
	packet.Buffer.Release()
	out := buf.NewSize(64)
	defer out.Release()
	if _, err := c.ReadPacket(out); err != io.EOF {
		t.Fatalf("缓存已被取走,ReadPacket 应当落到底层连接(EOF),实际: %v", err)
	}
}

func TestOpenBoxCachedPacketConcurrent(t *testing.T) {
	// 两条路并发跑:不许 panic,而且缓存包总共只能被交付一次。
	// (窗口很窄,这条主要是回归兜底;竞态本身由 Go 竞态检测器坐实,见补丁说明)
	for i := 0; i < 2000; i++ {
		c := newCached(t)
		var (
			wg        sync.WaitGroup
			mu        sync.Mutex
			delivered int
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("ReadCachedPacket 崩了: %v", r)
				}
			}()
			if packet := c.ReadCachedPacket(); packet != nil {
				if packet.Buffer != nil {
					packet.Buffer.Release()
				}
				mu.Lock()
				delivered++
				mu.Unlock()
			}
		}()
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("ReadPacket 崩了: %v", r)
				}
			}()
			out := buf.NewSize(64)
			defer out.Release()
			if _, err := c.ReadPacket(out); err == nil {
				mu.Lock()
				delivered++
				mu.Unlock()
			}
		}()
		wg.Wait()
		if t.Failed() {
			return
		}
		if delivered != 1 {
			t.Fatalf("第 %d 轮:缓存包应当只被交付一次,实际 %d 次", i, delivered)
		}
	}
}
