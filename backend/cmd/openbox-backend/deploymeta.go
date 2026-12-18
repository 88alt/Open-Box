package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsrewrite"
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
		"bypassPorts":        bypassPortsSnapshotHash(profile),
		"directBypass":       fmt.Sprintf("%v", directBypass),
		"directForNodes":     fmt.Sprintf("%v", directForNodes),
		"rejectQuic":         fmt.Sprintf("%v", rejectQuic),
		"dnsMode":            dnsMode,
		"dnsListen53":        fmt.Sprintf("%v", listen53),
		"dnsFakeIp":          fmt.Sprintf("%v|%s", fakeIP, fakeRange),
		"dnsDomainUpstreams": "off",
		"dnsFilter":          fmt.Sprintf("%v|%s", filterEnabled, filterKey),
		"dnsRewrite":         dnsRewriteSnapshotHash(profile),
		"dnsUpstreams":       metaHash16(dnsUpstreamPart(dns)),
		"ipv6":               fmt.Sprintf("%v|%s", ipv6, ipv6Mode),
		"mihomoSniffPorts":   strings.TrimSpace(asStringMeta(profile["mihomoTlsSniffPorts"])),
		"routingPolicies":    routingHash,
		"routingRuleLists":   metaHash16(map[string]any{}),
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

// asStringMeta 对应上游 kernel.asString:非字符串一律当空串(nil/数字/数组不 fmt 成文本)。
func asStringMeta(v any) string {
	s, _ := v.(string)
	return s
}

// bypassPortsSnapshotHash 对齐 511 kernel.ActiveBypassPorts + hashRestartCanonical。
// 白名单模式取 bypassPortsWhitelist + portsMode="whitelist";其它一律取 bypassPorts + "blacklist"。
func bypassPortsSnapshotHash(profile map[string]any) string {
	ports, mode := activeBypassPortsOf(profile)
	return metaHash16(struct {
		Ports     string `json:"ports"`
		PortsMode string `json:"portsMode"`
	}{Ports: ports, PortsMode: mode})
}

// dnsRewriteSnapshotHash 对齐 511 kernel.dnsRewriteSnapshotHash:
// 重写总开关关闭返回 "off";否则把启用规则的规范化 source 去重排序后做规范化 JSON 哈希。
func dnsRewriteSnapshotHash(profile map[string]any) string {
	dns, _ := profile["dns"].(map[string]any)
	rw, _ := dns["rewrite"].(map[string]any)
	if on, ok := rw["enabled"].(bool); ok && !on {
		return "off"
	}
	srcs := []string{}
	for _, r := range dnsrewrite.RulesFromProfile(profile) {
		if r.Source != "" {
			srcs = append(srcs, r.Source)
		}
	}
	sort.Strings(srcs)
	out := make([]string, 0, len(srcs))
	for _, s := range srcs {
		if len(out) == 0 || out[len(out)-1] != s {
			out = append(out, s)
		}
	}
	return metaHash16(out)
}

// dnsRewriteSources 返回启用重写规则的 source 列表(保持档案顺序,不排序不去重)。
// 511 sing-box config.meta.json 的 dnsRewrite 就是这份列表。
func dnsRewriteSources(profile map[string]any) []string {
	out := []string{}
	for _, r := range dnsrewrite.RulesFromProfile(profile) {
		if r.Source != "" {
			out = append(out, r.Source)
		}
	}
	return out
}

// activeBypassPortsOf 对应上游 kernel.ActiveBypassPorts:白名单模式取 bypassPortsWhitelist+whitelist,
// 其它一律 bypassPorts+blacklist。
func activeBypassPortsOf(profile map[string]any) (ports, mode string) {
	ports, mode = asStringMeta(profile["bypassPorts"]), "blacklist"
	if asStringMeta(profile["bypassPortsMode"]) == "whitelist" {
		ports, mode = asStringMeta(profile["bypassPortsWhitelist"]), "whitelist"
	}
	return ports, mode
}
