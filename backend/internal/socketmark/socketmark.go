// Package socketmark 给面板进程自己发起的直连解析/拨号打上内核出站标记。
//
// 路由器开着 sing-box / mihomo 的 tun 时,面板进程发起的 DNS 查询如果不打标记,会被
// 内核再次抓进 tun,并在 /connections 里留下 UDP 记录;刷新几次订阅后右下角「连接数」
// 就会一直叠加。内核自己的出站标记是 0x02000024,打上它的连接在策略路由里直接跳过 tun。
//
// 这里只用于「面板自己访问外网」的解析,不改动内核里的代理分流;非 Linux 平台不设置
// SO_MARK,行为与以前一致。
package socketmark

import (
	"context"
	"net"
	"net/netip"
)

// KernelEgressMark 与两个内核的 routing-mark / default_mark 一致(0x02000024)。
const KernelEgressMark = 0x02000024

// LookupIP 先用带出站标记的直连上游 DNS 解析;没有可用的直连上游或解析失败时,
// 退回系统 resolver(保留内网域名/本地 DNS 的解析能力)。
func LookupIP(ctx context.Context, host string) ([]netip.Addr, error) {
	if r := directResolver(); r != nil {
		if addrs, err := r.LookupNetIP(ctx, "ip", host); err == nil && len(addrs) > 0 {
			return addrs, nil
		}
	}
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// DialContext 给 http.Transport 用:域名先经 LookupIP 解析(打标记、不进 tun),
// TCP 连接本身仍交给普通 dialer,保持面板原有的直连/分流路径不变。
func DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	d := &net.Dialer{}
	if net.ParseIP(host) != nil {
		return d.DialContext(ctx, network, addr)
	}
	addrs, err := LookupIP(ctx, host)
	if err != nil || len(addrs) == 0 {
		return d.DialContext(ctx, network, addr)
	}
	var lastErr error
	for _, ip := range addrs {
		conn, dialErr := d.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	if lastErr == nil {
		lastErr = &net.AddrError{Err: "no address", Addr: host}
	}
	return nil, lastErr
}
