package routetest

import (
	"net/netip"
	"strings"
)

// Owner 是命中那条规则的「主人」,与前端 OpenboxRuleOwner 同形(规则路由的推算结果里也有同一个字段)。
//
// 上游 v0.1.511 的「真实路由」在 exit 里带它,取值是按链路的**第一跳**定的:
//   - 第一跳是站点集(策略组)→ {kind:"policy", name: 那个组名};
//   - 第一跳就是内置的直连 / 拒绝 → {kind:"builtin", name: 内置规则类别}。
//
// 内置类别与规则路由那边同一套文案键(private / ntp / nodes / clients / kernel / other):
// 2026-12-11 在上游真机(511, mihomo 与 sing-box 各一轮)上核到的对应关系:
//
//	命中拒绝(链路只有「拒绝」)                → kernel
//	命中私有 / 本地地址直连(GEOIP,lan、ip_is_private)→ private
//	其余内置直连                              → other
//
// ntp / nodes / clients 这三类在真机上没撞到样本(探测目标不会命中它们),这里按规则本身能认出的
// 特征给;认不出的如实给 other,不猜。
type Owner struct {
	Kind string `json:"kind"` // policy | custom | builtin
	Name string `json:"name"`
}

// ownerOf 按链路第一跳与命中的规则给出归属;认不出(没有链)返回 nil。
// raw 是内核原来的第一跳名字(DIRECT / REJECT),head 是换成配置里的名字之后的。
func ownerOf(raw, head, rule, payload string, cfg ViewConfig) *Owner {
	if head == "" {
		return nil
	}
	builtin, block := cfg.headBuiltin(raw, head)
	if !builtin {
		return &Owner{Kind: "policy", Name: head}
	}
	if block {
		return &Owner{Kind: "builtin", Name: "kernel"}
	}
	return &Owner{Kind: "builtin", Name: builtinOwnerName(rule, payload)}
}

// builtinOwnerName 把「内置直连」再按命中的规则分一次类。
func builtinOwnerName(rule, payload string) string {
	text := strings.ToLower(rule + " " + payload)
	switch {
	case isPrivateRule(text, payload):
		return "private"
	case strings.Contains(text, "123") && (strings.Contains(text, "port") || strings.Contains(text, "dst-port")):
		return "ntp"
	case strings.Contains(text, "src-ip") || strings.Contains(text, "source_ip") ||
		strings.Contains(text, "source_mac") || strings.Contains(text, "in-name") || strings.Contains(text, "in-user"):
		return "clients"
	}
	return "other"
}

// isPrivateRule 判断这条规则是不是「私有 / 本地地址直连」那一类。
func isPrivateRule(text, payload string) bool {
	if strings.Contains(text, "private") || strings.Contains(text, "geoip(lan)") ||
		strings.Contains(text, "geoip,lan") || strings.Contains(text, "geosite-private") {
		return true
	}
	// mihomo 的 IP-CIDR / 规则集里直接写私网网段的也归这一类。
	for _, f := range strings.FieldsFunc(payload, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		p := strings.TrimSpace(f)
		if p == "" || !strings.Contains(p, "/") {
			continue
		}
		if pre, err := netip.ParsePrefix(p); err == nil && pre.Addr().IsPrivate() {
			return true
		}
	}
	return false
}
