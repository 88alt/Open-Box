package penetration

import (
	"context"
	"net/netip"
	"strconv"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/routedecide"
)

// PreMatch 对应前端 OpenboxPenetrationResult.preMatch:新连接首包在「进内核之前」的预判结果。
// 只有能从目标本身和已部署配置确实判出来时才给;拿不准返回 nil,让前端按 firstLayer 的配置状态说。
type PreMatch struct {
	Verdict   string `json:"verdict"` // bypass / kernel / unknown
	Kind      string `json:"kind,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Port      int    `json:"port,omitempty"`
	CIDR      string `json:"cidr,omitempty"`
	Tag       string `json:"tag,omitempty"`
	IPUnknown bool   `json:"ipUnknown,omitempty"`
	Error     string `json:"error,omitempty"`
}

// HasPreMatchBypass 报告已部署配置里有没有「首包预判放行」规则(不带出口的 bypass)。
// 没有这种规则时入口没有可预判的东西,响应不带 preMatch(上游同样只在有这类规则时才预判,
// 其余情况由前端按 firstLayer 的入口模式说)。
func HasPreMatchBypass(cfg map[string]any) bool {
	route, _ := cfg["route"].(map[string]any)
	rules, _ := route["rules"].([]any)
	return hasPreMatchRules(rules)
}

// hasPreMatchRules 是 HasPreMatchBypass 的纯函数核心。
func hasPreMatchRules(rules []any) bool {
	for _, r := range rules {
		rule, _ := r.(map[string]any)
		if rule == nil || rule["action"] != "bypass" {
			continue
		}
		if out, _ := rule["outbound"].(string); out == "" {
			return true
		}
	}
	return false
}

// PreMatchInput 是入口预判的输入(上游 api/penetration.mjs 的 preMatchVerdict 入参):
// 已部署配置里的规则表,加上这次查询知道的目标 / 来源 / 端口。查询没给的东西留空,对应条件就不判。
type PreMatchInput struct {
	Rules     []any
	SourceIP  string
	SourceMac string
	// TargetIP 是目标此刻的地址:IP 目标就是它自己,域名目标是这次解析出来的那个(占位地址时为空)。
	TargetIP string
	Port     int
	HasPort  bool
	// FakeIP 是这次拿到的是占位地址:连接进内核后按域名找回目标,入口分不出它是不是节点服务器。
	FakeIP bool
	// Sets 判规则集里有没有这个 IP(拿不到就 nil:碰到要按规则集判的地方如实回 unknown)。
	Sets routedecide.Sets
}

// PreMatchVerdict 是上游 preMatchVerdict 的移植。
//
// 内核在入口放行的规则是「不带出口的 bypass + 取反条件」:正面条件是节点服务器地址(ip_cidr / 规则集)
// 或直连终端的来源地址,取反挂着前置自定义分流里走代理 / 拒绝的网段、规则集、端口,以及内置的 DNS 端口 /
// tun 网段。按内核的顺序判这条连接:
//
//	verdict bypass  在入口放行(ipUnknown:目标地址不知道,命中取反的条件时照常进内核);
//	verdict kernel  照常进内核,reason 说为什么:fakeip / port / ip / set;
//	verdict unknown 规则集判不了;
//	nil             一条预判规则都不沾,入口这一步没有可说的(前端按 firstLayer 说)。
//
// 取反条件命中的那一条不放行,内核接着往下比;后面那条的取反条件一样,结论相同,所以记下第一条就够。
func PreMatchVerdict(ctx context.Context, in PreMatchInput) *PreMatch {
	var excluded *PreMatch
	for i, raw := range in.Rules {
		r, _ := raw.(map[string]any)
		if r == nil || r["action"] != "bypass" {
			continue
		}
		if out, _ := r["outbound"].(string); out != "" {
			continue
		}
		if typ, _ := r["type"].(string); typ != "logical" {
			continue
		}
		subs, _ := r["rules"].([]any)
		if len(subs) == 0 {
			continue
		}
		head, _ := subs[0].(map[string]any)
		if head == nil {
			continue
		}
		kind := ""
		switch {
		case isStringList(head["ip_cidr"]):
			// 节点服务器:目标是 IP 才对得上(拿到占位地址的域名进内核后按规则走)
			if in.FakeIP || in.TargetIP == "" || !cidrListContains(head["ip_cidr"], in.TargetIP) {
				continue
			}
			kind = "nodes"
		case isStringList(head["rule_set"]):
			// 部署的配置里节点服务器的地址在规则集文件里
			if in.FakeIP || in.TargetIP == "" {
				continue
			}
			hit, tag, err := matchSetsByIP(ctx, in.Sets, head["rule_set"], in.TargetIP)
			if err != "" {
				return &PreMatch{Verdict: "unknown", Kind: "nodes", Reason: "error", Error: err}
			}
			if !hit {
				continue
			}
			_ = tag
			kind = "nodes"
		default:
			hit := false
			if list := strList(head["source_ip_cidr"]); len(list) > 0 {
				hit = in.SourceIP != "" && cidrListContains(head["source_ip_cidr"], in.SourceIP)
			} else if list := strList(head["source_mac_address"]); len(list) > 0 {
				if in.SourceMac != "" {
					for _, m := range list {
						if strings.EqualFold(m, in.SourceMac) {
							hit = true
							break
						}
					}
				}
			}
			if !hit {
				continue
			}
			kind = "terminal"
			if in.FakeIP {
				return &PreMatch{Verdict: "kernel", Kind: kind, Reason: "fakeip"}
			}
		}
		// 取反的那几条:命中任何一条就说明这条连接该照常进内核
		var why *PreMatch
		for _, kraw := range subs[1:] {
			k, _ := kraw.(map[string]any)
			if k == nil {
				continue
			}
			if in.HasPort && (k["port"] != nil || k["port_range"] != nil) {
				if portListContains(k["port"], in.Port) || portRangeContains(k["port_range"], in.Port) {
					why = &PreMatch{Verdict: "kernel", Kind: kind, Reason: "port", Port: in.Port}
					break
				}
			}
			if k["ip_cidr"] != nil && in.TargetIP != "" {
				if c := cidrFirstMatch(k["ip_cidr"], in.TargetIP); c != "" {
					why = &PreMatch{Verdict: "kernel", Kind: kind, Reason: "ip", CIDR: c}
					break
				}
			}
			if k["rule_set"] != nil && in.TargetIP != "" {
				hit, tag, err := matchSetsByIP(ctx, in.Sets, k["rule_set"], in.TargetIP)
				if err != "" {
					return &PreMatch{Verdict: "unknown", Kind: kind, Reason: "error", Error: err}
				}
				if hit {
					why = &PreMatch{Verdict: "kernel", Kind: kind, Reason: "set", Tag: tag}
					break
				}
			}
		}
		if why == nil {
			return &PreMatch{Verdict: "bypass", Kind: kind, IPUnknown: in.TargetIP == ""}
		}
		if excluded == nil {
			excluded = why
		}
		_ = i
	}
	return excluded
}

// matchSetsByIP 问规则集里有没有这个地址:多个 tag 任一命中即算命中,命中时回那个 tag。
// 拿不到规则集(没有 Sets)或读不出来,回 error 文字让调用方如实说「判不了」。
func matchSetsByIP(ctx context.Context, sets routedecide.Sets, val any, ip string) (bool, string, string) {
	tags := strList(val)
	if len(tags) == 0 {
		return false, "", ""
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return false, "", ""
	}
	if sets == nil {
		return false, "", "规则集没有接入,判不了"
	}
	for _, tag := range tags {
		hit, err := sets.MatchIP(ctx, tag, addr.Unmap())
		if err != nil {
			return false, "", err.Error()
		}
		if hit {
			return true, tag, ""
		}
	}
	return false, "", ""
}

// strList 把「一个字符串 / 字符串数组」统一成数组。
func strList(v any) []string {
	switch x := v.(type) {
	case string:
		if x == "" {
			return nil
		}
		return []string{x}
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			if s, ok := e.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return x
	}
	return nil
}

func isStringList(v any) bool { return len(strList(v)) > 0 }

func cidrListContains(v any, ip string) bool { return cidrFirstMatch(v, ip) != "" }

// cidrFirstMatch 回第一条包含这个地址的网段(上游取反条件命中时把那条网段写给界面看)。
func cidrFirstMatch(v any, ip string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	for _, s := range strList(v) {
		if pfx, err := netip.ParsePrefix(s); err == nil && pfx.Contains(addr) {
			return s
		}
		if a, err := netip.ParseAddr(s); err == nil && a.Unmap() == addr {
			return s
		}
	}
	return ""
}

func portListContains(v any, port int) bool {
	for _, s := range strList(v) {
		if n, err := strconv.Atoi(s); err == nil && n == port {
			return true
		}
	}
	// 配置里的端口也可能是数字(不是字符串)
	if list, ok := v.([]any); ok {
		for _, e := range list {
			switch n := e.(type) {
			case float64:
				if int(n) == port {
					return true
				}
			case int:
				if n == port {
					return true
				}
			}
		}
	}
	return false
}

// portRangeContains 判 "a:b" 形式的端口范围(两端都含)。
func portRangeContains(v any, port int) bool {
	for _, s := range strList(v) {
		a, b, ok := strings.Cut(s, ":")
		if !ok {
			continue
		}
		lo, err1 := strconv.Atoi(strings.TrimSpace(a))
		hi, err2 := strconv.Atoi(strings.TrimSpace(b))
		if err1 == nil && err2 == nil && port >= lo && port <= hi {
			return true
		}
	}
	return false
}
