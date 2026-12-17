//go:build linux

package tun

import (
	"bytes"
	"errors"
	"testing"

	"github.com/mdlayher/netlink"
	"github.com/mdlayher/netlink/nltest"
	"github.com/sagernet/nftables"
	"golang.org/x/sys/unix"
)

func TestOpenBoxNFTQueueProbeAtomicAndUnreachable(t *testing.T) {
	for _, errno := range []int{0, int(unix.ENOENT), int(unix.EOPNOTSUPP), int(unix.EPERM)} {
		t.Run(unix.Errno(errno).Error(), func(t *testing.T) {
			var sent []netlink.Message
			conn, err := nftables.New(nftables.WithTestDial(func(req []netlink.Message) ([]netlink.Message, error) {
				if len(req) == 0 {
					return nil, nil
				}
				sent = append(sent, req...)
				// ACK the whole batch, or reject the queue rule as an unsupported kernel would.
				var replies []netlink.Message
				for _, m := range req {
					if m.Header.Flags&netlink.Acknowledge == 0 {
						continue
					}
					code := 0
					if int(m.Header.Type)&0xff == unix.NFT_MSG_NEWRULE {
						code = errno
					}
					ack, _ := nltest.Error(code, []netlink.Message{m})
					replies = append(replies, ack...)
				}
				return replies, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			err = probeNFTQueue(conn, "openbox_queue_probe_test", 100)
			if errno == 0 && err != nil || errno != 0 && !errors.Is(err, unix.Errno(errno)) {
				t.Fatalf("probe result %v, want errno %d", err, errno)
			}
			var types []int
			for _, m := range sent {
				if int(m.Header.Type)>>8 != unix.NFNL_SUBSYS_NFTABLES {
					continue // atomic batch begin / end
				}
				typ := int(m.Header.Type) & 0xff
				types = append(types, typ)
				attrs, err := netlink.UnmarshalAttributes(m.Data[4:])
				if err != nil {
					t.Fatal(err)
				}
				if typ == unix.NFT_MSG_NEWCHAIN {
					for _, attr := range attrs {
						if attr.Type&0x3fff == unix.NFTA_CHAIN_HOOK {
							t.Fatal("capability probe must not hook live traffic")
						}
					}
				}
				if typ == unix.NFT_MSG_NEWRULE && !bytes.Contains(m.Data, []byte("queue\x00")) {
					t.Fatal("probe must exercise the actual nft queue expression")
				}
			}
			want := []int{unix.NFT_MSG_NEWTABLE, unix.NFT_MSG_NEWCHAIN, unix.NFT_MSG_NEWRULE, unix.NFT_MSG_DELTABLE}
			if len(types) != len(want) {
				t.Fatalf("batch operations: %v", types)
			}
			for i := range want {
				if types[i] != want[i] {
					t.Fatalf("batch operations: %v, want %v", types, want)
				}
			}
		})
	}
}
