package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

func metaHash16(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		b = []byte(fmt.Sprintf("%#v", v))
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

func metaSlice(v any) []any {
	if s, ok := v.([]any); ok && s != nil {
		return s
	}
	return []any{}
}

func ipv6ModeOf(profile map[string]any) string {
	if on, _ := profile["ipv6"].(bool); !on {
		return "off"
	}
	if p, _ := profile["ipv6Proxy"].(string); p == "ipv4" || p == "bypass" {
		return p
	}
	return "node"
}

func buildRestartSnapshot(profile map[string]any, filterKey, routingHash string) map[string]any {
	directBypass := true
	if b, ok := profile["directBypass"].(bool); ok {
		directBypass = b
	}
	directForNodes := true
	if b, ok := profile["directForNodes"].(bool); ok {
		directForNodes = b
	}
	rejectQuic, _ := profile["rejectQuic"].(bool)
	ipv6, _ := profile["ipv6"].(bool)
	ipv6Mode := ipv6ModeOf(profile)
	dns, _ := profile["dns"].(map[string]any)
	dnsMode := "hijack"
	if m, _ := dns["mode"].(string); m != "" {
		dnsMode = m
	}
	fakeIP, _ := dns["fakeIpForProxy"].(bool)
	fakeRange, _ := dns["fakeIpRange"].(string)
	listen53, _ := dns["listen53"].(bool)
	filterEnabled := false
	if f, _ := dns["filter"].(map[string]any); f != nil {
		filterEnabled, _ = f["enabled"].(bool)
	}
	// 已知与 511 一致：chainProxies/clientRoutes/servers/tun 等是规范化 JSON 的 sha256 前 16 位。
	snapshot := map[string]any{
		"chainProxies":       metaHash16(metaSlice(profile["chainProxies"])),
		"clientRoutes":       metaHash16(metaSlice(profile["clientRoutes"])),
		"servers":            metaHash16(metaSlice(profile["servers"])),
		"tun":                metaHash16(profile["tun"]),
		"bypassPorts":        metaHash16(map[string]any{"bypassPorts": profile["bypassPorts"], "bypassPortsMode": profile["bypassPortsMode"], "bypassPortsWhitelist": profile["bypassPortsWhitelist"]}),
		"directBypass":       fmt.Sprintf("%v", directBypass),
		"directForNodes":     fmt.Sprintf("%v", directForNodes),
		"rejectQuic":         fmt.Sprintf("%v", rejectQuic),
		"dnsMode":            dnsMode,
		"dnsListen53":        fmt.Sprintf("%v", listen53),
		"dnsFakeIp":          fmt.Sprintf("%v|%s", fakeIP, fakeRange),
		"dnsDomainUpstreams": "off",
		"dnsFilter":          fmt.Sprintf("%v|%s", filterEnabled, filterKey),
		"dnsRewrite":         metaHash16(dns["rewrite"]),
		"dnsUpstreams":       metaHash16(dnsUpstreamPart(dns)),
		"ipv6":               fmt.Sprintf("%v|%s", ipv6, ipv6Mode),
		"mihomoSniffPorts":   fmt.Sprint(profile["mihomoTlsSniffPorts"]),
		"routingPolicies":    routingHash,
		"routingRuleLists":   metaHash16(map[string]any{}),
	}
	if snapshot["mihomoSniffPorts"] == "<nil>" {
		snapshot["mihomoSniffPorts"] = ""
	}
	return snapshot
}

func dnsUpstreamPart(dns map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range dns {
		switch k {
		case "mode", "fakeIpForProxy", "fakeIpRange", "fakeIpFilter", "rewrite", "filter", "domainUpstreams":
			continue
		}
		out[k] = v
	}
	return out
}
