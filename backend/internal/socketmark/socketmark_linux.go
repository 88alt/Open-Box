//go:build linux

package socketmark

import (
	"bufio"
	"context"
	"net"
	"net/netip"
	"os"
	"strings"
	"syscall"
)

// NewDialer 返回给 socket 打上 KernelEgressMark 的 dialer(Linux 专用)。
func NewDialer() *net.Dialer {
	d := &net.Dialer{}
	d.Control = func(_, _ string, c syscall.RawConn) error {
		var setErr error
		if err := c.Control(func(fd uintptr) {
			setErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_MARK, KernelEgressMark)
		}); err != nil {
			return err
		}
		return setErr
	}
	return d
}

// directResolver 在 OpenWrt 上绕过只监听回环的 dnsmasq,直接问 WAN 上游 DNS。
// /etc/resolv.conf 只写 127.0.0.1/::1 时,查询本身虽不进 tun,但 dnsmasq 转发上游的
// UDP 没打标记,仍会在 /connections 留下记录;读 OpenWrt 的 resolv.conf.auto 取得真实
// WAN DNS 并打标记直连即可避免。其它 Linux(容器/服务)没有该文件时按 resolv.conf
// 的非回环 nameserver 使用,仍不可用就返回 nil 让调用方退回系统 resolver。
func directResolver() *net.Resolver {
	server := firstUpstreamServer()
	if server == "" {
		return nil
	}
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return NewDialer().DialContext(ctx, network, net.JoinHostPort(server, "53"))
		},
	}
}

func firstUpstreamServer() string {
	for _, path := range []string{"/tmp/resolv.conf.d/resolv.conf.auto", "/etc/resolv.conf"} {
		if server := firstNameserver(path); server != "" {
			return server
		}
	}
	return ""
}

func firstNameserver(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 || fields[0] != "nameserver" {
			continue
		}
		ip, err := netip.ParseAddr(fields[1])
		if err != nil || ip.IsLoopback() || ip.IsUnspecified() || ip.Zone() != "" {
			continue
		}
		return ip.Unmap().String()
	}
	return ""
}
