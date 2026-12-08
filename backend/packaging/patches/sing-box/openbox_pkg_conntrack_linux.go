//go:build linux

package openbox

import (
	"errors"
	"net"
	"net/netip"

	"github.com/sagernet/netlink"
	"golang.org/x/sys/unix"
)

type markFilter struct {
	mark uint32
}

func (f markFilter) MatchConntrackFlow(flow *netlink.ConntrackFlow) bool {
	return flow.Mark == f.mark
}

var conntrackFamilies = []netlink.InetFamily{netlink.InetFamily(unix.AF_INET), netlink.InetFamily(unix.AF_INET6)}

// FlushTunFlows 删掉连接跟踪表里所有带 tun 标记的记录:它们之后的包会按此刻的入口规则重新判,不再沿用
// 当初「送进 tun」的决定。返回删掉的条数
func FlushTunFlows() (uint, error) {
	filter := markFilter{mark: TunInputMark()}
	var (
		total uint
		errs  error
	)
	for _, family := range conntrackFamilies {
		deleted, err := netlink.ConntrackDeleteFilter(netlink.ConntrackTable, family, filter)
		total += deleted
		errs = errors.Join(errs, err)
	}
	return total, errs
}

// ForgetFlow 删掉一条连接在连接跟踪表里的记录(按原方向的五元组)。network 是 tcp / udp
func ForgetFlow(network string, source netip.AddrPort, destination netip.AddrPort) (uint, error) {
	if !source.IsValid() || !destination.IsValid() {
		return 0, nil
	}
	sourceAddr := source.Addr().Unmap()
	destinationAddr := destination.Addr().Unmap()
	if sourceAddr.Is4() != destinationAddr.Is4() {
		return 0, nil
	}
	var protocol uint8
	switch network {
	case "tcp":
		protocol = unix.IPPROTO_TCP
	case "udp":
		protocol = unix.IPPROTO_UDP
	default:
		return 0, nil
	}
	filter := &netlink.ConntrackFilter{}
	if err := filter.AddProtocol(protocol); err != nil {
		return 0, err
	}
	if err := filter.AddIP(netlink.ConntrackOrigSrcIP, net.IP(sourceAddr.AsSlice())); err != nil {
		return 0, err
	}
	if err := filter.AddIP(netlink.ConntrackOrigDstIP, net.IP(destinationAddr.AsSlice())); err != nil {
		return 0, err
	}
	if err := filter.AddPort(netlink.ConntrackOrigSrcPort, source.Port()); err != nil {
		return 0, err
	}
	if err := filter.AddPort(netlink.ConntrackOrigDstPort, destination.Port()); err != nil {
		return 0, err
	}
	family := netlink.InetFamily(unix.AF_INET)
	if !sourceAddr.Is4() {
		family = netlink.InetFamily(unix.AF_INET6)
	}
	return netlink.ConntrackDeleteFilter(netlink.ConntrackTable, family, filter)
}
