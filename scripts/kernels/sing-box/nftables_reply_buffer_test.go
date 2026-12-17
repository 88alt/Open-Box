package nftables

import (
	"testing"

	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

// Open-Box tcp17(sagernet-nftables-reply-buffer.patch):Flush 发之前按条数放大接收缓冲区,确认不再塞爆它(ENOBUFS)。
// 不要 root:没有 CAP_NET_ADMIN 时 SO_RCVBUFFORCE 设不进去,退回 SO_RCVBUF,最多到 rmem_max;root 下要到足量
func TestOpenBoxReplyBufferGrows(t *testing.T) {
	conn, err := netlink.Dial(unix.NETLINK_NETFILTER, nil)
	if err != nil {
		t.Skipf("netlink: %v", err)
	}
	defer conn.Close()
	raw, err := conn.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	read := func() (n int) {
		_ = raw.Control(func(fd uintptr) { n, _ = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_RCVBUF) })
		return n
	}
	_ = raw.Control(func(fd uintptr) { _ = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_RCVBUF, 4096) })
	small := read()

	const messages = 2000
	openBoxGrowReplyBuffer(conn, messages)
	grown := read()
	if grown <= small {
		t.Fatalf("receive buffer not grown: %d -> %d", small, grown)
	}
	if unix.Geteuid() == 0 && grown/2 < messages*openBoxReplyBytesPerMessage {
		t.Fatalf("as root SO_RCVBUFFORCE should give %d, got %d", messages*openBoxReplyBytesPerMessage, grown/2)
	}

	// 已经够大就不动(只放大不缩小)
	openBoxGrowReplyBuffer(conn, 1)
	if again := read(); again != grown {
		t.Fatalf("receive buffer changed for a small batch: %d -> %d", grown, again)
	}
}
