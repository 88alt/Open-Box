package terminaltest

import (
	"context"
	"net"
	"os/exec"
	"time"
)

// singboxNftTable 是 sing-box 自己建的 nft 表(auto_redirect 的 redirect / 旁路集合都在这里)。
const singboxNftTable = "sing-box"

// bypassSetHas 报告目标地址是不是在入口旁路集合里(上游 system/lan-probe.mjs 的 bypassSetHas):
//   - 集合不存在(纯 tun、没开直连不进内核、老部署)→ set 为空串,hit 为 false;
//   - 集合在:IPv4 看 inet4_route_exclude_address_set,IPv6 看 inet6_...;hit 表示这个地址在不在里面。
//
// 这条只是旁路判定的补充证据:拿不到 nft(没有命令、不是 root)就按「没有集合」回,不报错。
func bypassSetHas(ctx context.Context, ip string) (string, bool) {
	addr := net.ParseIP(ip)
	if addr == nil {
		return "", false
	}
	set := "inet4_route_exclude_address_set"
	if addr.To4() == nil {
		set = "inet6_route_exclude_address_set"
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := exec.CommandContext(cctx, "nft", "list", "set", "inet", singboxNftTable, set).Run(); err != nil {
		return "", false
	}
	if err := exec.CommandContext(cctx, "nft", "get", "element", "inet", singboxNftTable, set, "{ "+ip+" }").Run(); err != nil {
		return set, false
	}
	return set, true
}

// deviceAddresses 取设备上的全部地址(上游用 `ip -o addr` 里这个设备的所有地址):
// masquerade 判的是「回包发往的地址是不是这块设备上路由器自己的地址」,所以要全部,不只是第一条。
func deviceAddresses(dev string) []string {
	if dev == "" {
		return nil
	}
	ifi, err := net.InterfaceByName(dev)
	if err != nil {
		return nil
	}
	list, err := ifi.Addrs()
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, a := range list {
		if ipn, ok := a.(*net.IPNet); ok {
			out = append(out, ipn.IP.String())
		}
	}
	return out
}
