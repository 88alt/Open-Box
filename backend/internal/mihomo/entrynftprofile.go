package mihomo

import "errors"

// BuildEntryNftFromProfile 按档案生成入口 nft，供 sing-box 部署使用。
//
// 为什么放在这个包：nft 正文只有一份实现（entrynft.go，逐字对上游 mu），两个内核共用。
// mihomo 包反过来依赖 singbox（Built / ListedBuilder），singbox 不能 import 这里，
// 所以由 main 把本函数注入 singbox.System.EntryNft。
//
// 只写与内核无关的两类规则：端口放行、不进内核 / 只决定谁进内核的终端。
// 直连段交给 sing-box 自己的 route_exclude_address_set，终端 DNS 交给 tun 的 dns_mode=hijack，
// 在 nft 里再写一份只会重复占内存。
func BuildEntryNftFromProfile(profile, config map[string]any, lanIfaces []string, directAnswered bool) (string, error) {
	ports := BypassPortsOf(profile)
	auto := tunAutoRedirect(config)

	// 白名单端口、或有「只决定谁进内核」的终端时，规则要带 iifname；
	// 缺接口名生成的是一份不生效的规则，宁可让部署失败。
	if ports.Mode == "whitelist" && NormalizePorts(ports.Ports) != "" && len(lanIfaces) == 0 {
		return "", errors.New("找不到可应用端口白名单的局域网接口")
	}
	if auto && len(AdmitLists(profile["clientRoutes"]).IPs) > 0 && len(lanIfaces) == 0 {
		return "", errors.New("找不到可应用终端白名单的局域网接口")
	}

	return BuildEntryNft(EntryNftInput{
		Ports:            ports.Ports,
		PortsMode:        ports.Mode,
		ClientRoutes:     profile["clientRoutes"],
		AutoRedirect:     auto,
		PureTun:          !auto,
		LANIfaces:        lanIfaces,
		DirectAnswered:   directAnswered,
		FallbackKeepIPv4: []string{},
		DirectIPCidrs:    nil,
		// tcpMss 两个内核都靠入口 nft 钳制:sing-box 的 tun 没有这个选项,
		// 由 core/config/tunoptions.go 的 TunTCPMss 负责取值,与 mihomo 的 TunOf 同源。
		TCPMss:          TunOf(profile).TCPMSS,
		TerminalDNS:     TerminalSet{},
		FakeIPCidrs:     FakeIPCidrs{},
		TunDNSAddresses: TunDNS{},
		ProtectTunDNS:   false,
	}), nil
}

// tunAutoRedirect 报告这份配置的 tun 入站是不是 auto_redirect。
// 找不到 tun 入站按「不是」处理：走纯 TUN，入口只保留端口与终端规则。
func tunAutoRedirect(cfg map[string]any) bool {
	inbounds, _ := cfg["inbounds"].([]any)
	for _, o := range inbounds {
		m, _ := o.(map[string]any)
		if m == nil || m["type"] != "tun" {
			continue
		}
		on, _ := m["auto_redirect"].(bool)
		return on
	}
	return false
}
