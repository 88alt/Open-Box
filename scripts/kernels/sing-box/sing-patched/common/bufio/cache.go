package bufio

import (
	"io"
	"net"
	"sync"
	"sync/atomic"

	"github.com/sagernet/sing/common/buf"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type CachedConn struct {
	access sync.Mutex
	net.Conn
	taken  atomic.Bool
	buffer *buf.Buffer
}

func NewCachedConn(conn net.Conn, buffer *buf.Buffer) *CachedConn {
	buffer.IncRef()
	return &CachedConn{
		Conn:   conn,
		buffer: buffer,
	}
}

func (c *CachedConn) ReadCached() *buf.Buffer {
	c.access.Lock()
	defer c.access.Unlock()
	if !c.taken.CompareAndSwap(false, true) {
		return nil
	}
	buffer := c.buffer
	c.buffer = nil
	if buffer != nil {
		buffer.DecRef()
	}
	return buffer
}

func (c *CachedConn) Read(p []byte) (n int, err error) {
	c.access.Lock()
	if c.buffer != nil {
		n, err = c.buffer.Read(p)
		if err == nil {
			c.access.Unlock()
			return
		}
		c.buffer.DecRef()
		c.buffer.Release()
		c.buffer = nil
		c.taken.Store(true)
	}
	c.access.Unlock()
	return c.Conn.Read(p)
}

func (c *CachedConn) WriteTo(w io.Writer) (n int64, err error) {
	if buffer := c.ReadCached(); buffer != nil {
		defer buffer.Release()
		wn, writeErr := w.Write(buffer.Bytes())
		n = int64(wn)
		if writeErr != nil {
			return n, writeErr
		}
		if wn != buffer.Len() {
			return n, io.ErrShortWrite
		}
	}
	cn, err := Copy(w, c.Conn)
	return n + cn, err
}

func (c *CachedConn) ReadFrom(r io.Reader) (n int64, err error) {
	return Copy(c.Conn, r)
}

func (c *CachedConn) Upstream() any {
	return c.Conn
}

func (c *CachedConn) ReaderReplaceable() bool {
	c.access.Lock()
	defer c.access.Unlock()
	return c.buffer == nil
}

func (c *CachedConn) WriterReplaceable() bool {
	return true
}

func (c *CachedConn) Close() error {
	c.access.Lock()
	defer c.access.Unlock()
	if c.taken.CompareAndSwap(false, true) {
		if buffer := c.buffer; buffer != nil {
			c.buffer = nil
			buffer.DecRef()
			buffer.Release()
		}
	}
	return c.Conn.Close()
}

type CachedReader struct {
	access   sync.Mutex
	upstream io.Reader
	taken    atomic.Bool
	buffer   *buf.Buffer
}

func NewCachedReader(upstream io.Reader, buffer *buf.Buffer) *CachedReader {
	buffer.IncRef()
	return &CachedReader{
		upstream: upstream,
		buffer:   buffer,
	}
}

func (r *CachedReader) ReadCached() *buf.Buffer {
	r.access.Lock()
	defer r.access.Unlock()
	if !r.taken.CompareAndSwap(false, true) {
		return nil
	}
	buffer := r.buffer
	r.buffer = nil
	if buffer != nil {
		buffer.DecRef()
	}
	return buffer
}

func (r *CachedReader) Read(p []byte) (n int, err error) {
	r.access.Lock()
	if r.buffer != nil {
		n, err = r.buffer.Read(p)
		if err == nil {
			r.access.Unlock()
			return
		}
		r.buffer.DecRef()
		r.buffer.Release()
		r.buffer = nil
		r.taken.Store(true)
	}
	r.access.Unlock()
	return r.upstream.Read(p)
}

func (r *CachedReader) WriteTo(w io.Writer) (n int64, err error) {
	if buffer := r.ReadCached(); buffer != nil {
		defer buffer.Release()
		wn, writeErr := w.Write(buffer.Bytes())
		n = int64(wn)
		if writeErr != nil {
			return n, writeErr
		}
		if wn != buffer.Len() {
			return n, io.ErrShortWrite
		}
	}
	cn, err := Copy(w, r.upstream)
	return n + cn, err
}

func (r *CachedReader) Upstream() any {
	return r.upstream
}

func (r *CachedReader) ReaderReplaceable() bool {
	r.access.Lock()
	defer r.access.Unlock()
	return r.buffer == nil
}

func (r *CachedReader) Close() error {
	r.access.Lock()
	defer r.access.Unlock()
	if r.taken.CompareAndSwap(false, true) {
		if buffer := r.buffer; buffer != nil {
			r.buffer = nil
			buffer.DecRef()
			buffer.Release()
		}
	}
	return nil
}

type CachedPacketConn struct {
	N.PacketConn
	taken       atomic.Bool
	buffer      *buf.Buffer
	destination M.Socksaddr
}

func NewCachedPacketConn(conn N.PacketConn, buffer *buf.Buffer, destination M.Socksaddr) *CachedPacketConn {
	buffer.IncRef()
	return &CachedPacketConn{
		PacketConn:  conn,
		buffer:      buffer,
		destination: destination,
	}
}

func (c *CachedPacketConn) ReadPacket(buffer *buf.Buffer) (destination M.Socksaddr, err error) {
	// 缓存包只能被取走一次,而且必须和 ReadCachedPacket 互斥:原来这里是裸检查 c.buffer != nil
	// 再 DecRef,与 ReadCachedPacket 的 c.buffer = nil 并发时,会在空指针上做 refs.Add(-1)
	// (sing-box 崩溃栈:sync/atomic.(*Int32).Add ← buf.(*Buffer).DecRef ← CachedPacketConn.ReadPacket),
	// 偶尔还会踩到已经 Release 回收的内存(slice bounds out of range ... with capacity 0)。
	// 用已有的 taken 原子标志把这一段变成"谁抢到谁处理",裸检查那条竞态就没了。
	if c.taken.CompareAndSwap(false, true) {
		cached := c.buffer
		c.buffer = nil
		if cached != nil {
			_, err = buffer.ReadOnceFrom(cached)
			cached.DecRef()
			cached.Release()
			if err != nil {
				return M.Socksaddr{}, err
			}
			return c.destination, nil
		}
	}
	return c.PacketConn.ReadPacket(buffer)
}

func (c *CachedPacketConn) ReadCachedPacket() *N.PacketBuffer {
	if !c.taken.CompareAndSwap(false, true) {
		return nil
	}
	buffer := c.buffer
	c.buffer = nil
	if buffer != nil {
		buffer.DecRef()
	}
	packet := N.NewPacketBuffer()
	*packet = N.PacketBuffer{
		Buffer:      buffer,
		Destination: c.destination,
	}
	return packet
}

func (c *CachedPacketConn) Upstream() any {
	return c.PacketConn
}

func (c *CachedPacketConn) ReaderReplaceable() bool {
	return c.buffer == nil
}

func (c *CachedPacketConn) WriterReplaceable() bool {
	return true
}

func (c *CachedPacketConn) Close() error {
	if c.taken.CompareAndSwap(false, true) {
		if buffer := c.buffer; buffer != nil {
			c.buffer = nil
			buffer.DecRef()
			buffer.Release()
		}
	}
	return c.PacketConn.Close()
}
