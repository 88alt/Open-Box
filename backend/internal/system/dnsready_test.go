package system

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestWaitLocalDNSReady(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 512)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if n < 12 {
				continue
			}
			resp := make([]byte, 12)
			copy(resp, buf[:12])
			resp[2], resp[3] = 0x81, 0x80
			_, _ = pc.WriteTo(resp, addr)
		}
	}()
	if err := WaitLocalDNSReady(context.Background(), pc.LocalAddr().String(), time.Second); err != nil {
		t.Fatalf("应答中的 DNS 应通过: %v", err)
	}
	_ = pc.Close()
	<-done
	// 关闭后应在超时内返回错误,而不是卡住。
	if err := WaitLocalDNSReady(context.Background(), pc.LocalAddr().String(), 150*time.Millisecond); err == nil {
		t.Fatal("没有监听时应当超时报错")
	}
}
