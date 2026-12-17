package system

import (
	"context"
	"errors"
	"fmt"
	"time"

	"net"
)

// WaitLocalDNSReady 等本机 DNS(通常 dnsmasq)重新开始应答。
//
// 内核切换会先撤 DNS 接管再在新内核起来后重新接管;接管里的 `/etc/init.d/dnsmasq restart`
// 只等 procd 受理,进程监听 127.0.0.1:53 会晚几十到几百毫秒。返回接口给用户时若这里还没起,
// 用户点「刷新订阅」会看到 DNS 解析失败,而 1 秒后再点又正常。切完等服务能应答再返回。
func WaitLocalDNSReady(ctx context.Context, addr string, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	deadline := time.Now().Add(timeout)
	var last error
	for {
		err := probeLocalDNS(ctx, addr)
		if err == nil {
			return nil
		}
		last = err
		if time.Now().After(deadline) {
			return fmt.Errorf("本机 DNS 尚未就绪(%s): %w", addr, last)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// probeLocalDNS 发一个最小 DNS 查询并只要收到同 ID 的应答,不依赖上游是否能解析目标域名。
// 查询名 localhost. 通常由 dnsmasq 的 /etc/hosts 直接应答;就算配置了 no-hosts,只要监听开始
// 也会回 NXDOMAIN/SERVFAIL 或转给上游,收到报文就证明端口已经可用了。
func probeLocalDNS(ctx context.Context, addr string) error {
	d := net.Dialer{Timeout: 250 * time.Millisecond}
	conn, err := d.DialContext(ctx, "udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(250 * time.Millisecond))
	query := []byte{
		0x13, 0x37, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		9, 'l', 'o', 'c', 'a', 'l', 'h', 'o', 's', 't',
		0, 0x00, 0x01, 0x00, 0x01,
	}
	if _, err := conn.Write(query); err != nil {
		return err
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		return err
	}
	if n < 12 || buf[0] != 0x13 || buf[1] != 0x37 {
		return errors.New("DNS 应答不是本机 DNS 返回的")
	}
	return nil
}
