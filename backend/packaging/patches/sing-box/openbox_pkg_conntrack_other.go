//go:build !linux

package openbox

import "net/netip"

// 只有 Linux 有 netfilter 连接跟踪
func FlushTunFlows() (uint, error) { return 0, nil }

func ForgetFlow(network string, source netip.AddrPort, destination netip.AddrPort) (uint, error) {
	return 0, nil
}
