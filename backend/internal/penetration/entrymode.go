package penetration

import (
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

// 入口模式的两种取值(对齐上游 engine/routing-model.mjs 的 ENTRY_MODE_*):
//
//	blacklist 默认进内核,只有此刻走直连的站点集引用的 IP 集合在入口放走;
//	whitelist 默认放行,只有「必须进内核」的目标进内核(FakeIP 占位池 + 走代理 / 拒绝的 IP 集合与手写网段)。
const (
	EntryModeBlacklist = "blacklist"
	EntryModeWhitelist = "whitelist"
)

// pureTunEntryReason / directBypassOffReason 与上游逐字一致。
const (
	pureTunEntryReason       = "没有 nft 重定向(纯 tun),入口名单不能在线换,只用黑名单"
	directBypassOffReason    = "后端设置里关掉了「直连不进内核」:所有流量都进内核,入口不放行"
	proxySentinel            = "proxy"
	entryWhitelistReason     = "FakeIP 开着、兜底直连:入口默认放行,只有 FakeIP 占位池和走代理 / 拒绝的 IP 集合进内核"
	entryNoFakeIpReason      = "没开 FakeIP:走代理的域名解析出来是真实 IP,入口分不出它和直连目标,不能默认放行"
	entryDNSOffReason        = "DNS 禁用模式下终端的查询不一定经内核,走代理的域名拿不到占位地址,不能默认放行"
	entryFallbackProxyFmt    = "兜底「%s」走代理:没命中的目标都要进内核,入口没法默认放行"
	entryTerminalProxyReason = "有终端被指定走代理,该终端的全部流量都要进内核"
	entryCustomPortFmt       = "前置自定义分流「%s」按端口分流,入口按 IP 判不了"
	entryCustomRulesetFmt    = "前置自定义分流「%s」是规则集链接 / 规则集,里面有没有 IP 段说不清"
)

// EntryModeInput 是算入口默认走法要用的输入:规整后的分流、此刻的选择、内置出站名、终端分流、FakeIP / DNS 模式,
// 以及 tun.autoRedirect 与「直连不进内核」开关。对齐上游 entryModePlan 的入参。
type EntryModeInput struct {
	Model        mihomo.RoutingModel
	Selections   map[string]any
	Members      []string
	Builtin      mihomo.BuiltinNames
	ClientRoutes []mihomo.ClientRoute
	FakeIP       bool
	DNSMode      string
	AutoRedirect bool
	Enabled      bool
}

// EntryModePlan 算入口默认走法(上游 entryModePlan 的移植)。少一个前提就退回黑名单,原因写清楚。
func EntryModePlan(in EntryModeInput) EntryMode {
	if in.Builtin.Direct == "" {
		in.Builtin.Direct = "direct"
	}
	if in.Builtin.Block == "" {
		in.Builtin.Block = "block"
	}
	domainSafe := in.FakeIP && in.DNSMode != "off"
	black := func(reason string) EntryMode {
		return EntryMode{Mode: EntryModeBlacklist, Reason: reason, DirectAnswer: directAnswerAllowed(in, domainSafe)}
	}
	// 上游 currentEntryMode:auto_redirect 且 DNS 不是 off 才算「入口名单能在线换」,否则一律黑名单。
	// DNS 禁用模式下 auto_redirect 起不来,原因按「纯 tun」说(不是按「DNS 禁用」说)。
	if !in.AutoRedirect || in.DNSMode == "off" {
		return black(pureTunEntryReason)
	}
	if !in.Enabled {
		return black(directBypassOffReason)
	}
	if !in.FakeIP {
		return black(entryNoFakeIpReason)
	}
	if !in.goesDirect(in.Model.Fallback.Name, in.Model.Fallback.Default) {
		return black(strings.Replace(entryFallbackProxyFmt, "%s", in.Model.Fallback.Name, 1))
	}
	for _, r := range in.ClientRoutes {
		if r.Outbound != "" && r.Outbound != in.Builtin.Direct {
			return black(entryTerminalProxyReason)
		}
	}
	needSets := []string{}
	needCidrs := []string{}
	addSet := func(tag string) {
		for _, s := range needSets {
			if s == tag {
				return
			}
		}
		needSets = append(needSets, tag)
	}
	if customActive(in.Model.Custom) {
		for _, rule := range in.Model.Custom.Rules {
			target := customOutboundTag(rule.Outbound, in.Builtin)
			if target == in.Builtin.Direct {
				continue
			}
			switch rule.Type {
			case "port":
				return black(strings.Replace(entryCustomPortFmt, "%s", rule.Value, 1))
			case "ruleUrl", "ruleset":
				return black(strings.Replace(entryCustomRulesetFmt, "%s", rule.Value, 1))
			case "ipCidr":
				needCidrs = append(needCidrs, rule.Value)
			case "geoip":
				addSet("geoip-" + rule.Value)
			}
		}
	}
	for _, p := range in.Model.ActivePolicies {
		if in.goesDirect(p.Name, p.Default) {
			continue
		}
		for _, tag := range p.Rulesets {
			if strings.HasPrefix(tag, "geoip-") {
				addSet(tag)
			}
		}
		for _, c := range p.IPCidr {
			dup := false
			for _, x := range needCidrs {
				if x == c {
					dup = true
					break
				}
			}
			if !dup {
				needCidrs = append(needCidrs, c)
			}
		}
	}
	return EntryMode{
		Mode:         EntryModeWhitelist,
		Reason:       entryWhitelistReason,
		NeedSets:     needSets,
		NeedCidrs:    len(needCidrs),
		DirectAnswer: true,
	}
}

// goesDirect 报告这个站点集(或兜底)此刻是不是落到内置直连出站:选过就顺着 selector 链找叶子,没选过按档案默认。
func (in EntryModeInput) goesDirect(name, def string) bool {
	cur := name
	if _, ok := in.Selections[name]; ok {
		seen := map[string]bool{}
		for i := 0; i < 16 && !seen[cur]; i++ {
			seen[cur] = true
			v, ok := in.Selections[cur].(string)
			if !ok || v == "" {
				break
			}
			cur = v
		}
	} else {
		cur = effectiveOutbound(def, in.Members, in.Builtin)
	}
	return cur == in.Builtin.Direct
}

// effectiveOutbound 是档案默认出口落到哪个出站(上游 effectiveOutbound):default 空着或指向已删的组时,
// 内核会落到成员表的第一项,这里跟着算同一个结果。
func effectiveOutbound(def string, members []string, b mihomo.BuiltinNames) string {
	want := def
	switch def {
	case "direct":
		want = b.Direct
	case "block":
		want = b.Block
	}
	for _, m := range members {
		if m == want {
			return want
		}
	}
	if def == proxySentinel {
		for _, m := range members {
			if m != b.Direct && m != b.Block {
				return m
			}
		}
	}
	if len(members) > 0 {
		return members[0]
	}
	return want
}

func customActive(c *mihomo.CustomPolicy) bool {
	return c != nil && (c.Enabled == nil || *c.Enabled) && len(c.Rules) > 0
}

func customOutboundTag(outbound string, b mihomo.BuiltinNames) string {
	switch outbound {
	case "direct":
		return b.Direct
	case "block":
		return b.Block
	}
	return outbound
}

// directAnswerAllowed 是「直连应答放行」:FakeIP 开着、查询经内核、没有被指定走代理的终端,
// 前置自定义分流里也没有按端口走代理 / 拒绝的行(入口按地址放走的连接,内核的端口规则就管不到了)。
func directAnswerAllowed(in EntryModeInput, domainSafe bool) bool {
	if !in.Enabled || !domainSafe {
		return false
	}
	for _, r := range in.ClientRoutes {
		if r.Outbound != "" && r.Outbound != in.Builtin.Direct {
			return false
		}
	}
	if customActive(in.Model.Custom) {
		for _, rule := range in.Model.Custom.Rules {
			if rule.Type == "port" && customOutboundTag(rule.Outbound, in.Builtin) != in.Builtin.Direct {
				return false
			}
		}
	}
	return true
}
