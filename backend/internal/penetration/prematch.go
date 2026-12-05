package penetration

import "github.com/timeflysoon/Open-Box/backend/internal/routedecide"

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

// PreMatchFor 按推算出来的命中规则给入口预判。前端只在给了 preMatch 时用它,否则退回 firstLayer。
//   - IP 目标:命中节点服务器 / 直连终端 / 入口旁路集合的在入口放行;其余不下结论;
//   - 域名目标:只有内核 DNS 这次确实给了占位地址(resolved.FakeIP),才能说首包拿占位地址进内核。
//     解析到真实地址的域名走不走内核取决于入口旁路名单,档案开了 FakeIP 不代表这个域名拿的是占位地址。
func PreMatchFor(t routedecide.Target, d *routedecide.Decision, fl *FirstLayer, resolved *Resolved) *PreMatch {
	if t.IsIP() {
		if d == nil || d.MatchError != "" || d.Index == nil {
			return nil
		}
		ip := t.IP.String()
		switch {
		case usesNodeSet(d.Rule):
			return &PreMatch{Verdict: "bypass", Kind: "nodes", Reason: "ip", CIDR: ip}
		case hasKey(d.Rule, "source_ip_cidr"):
			return &PreMatch{Verdict: "bypass", Kind: "terminal", Reason: "ip", CIDR: ip}
		case fl != nil && fl.NativeBypass.Enabled && ruleHitsSets(d.Rule, fl.NativeBypass.Sets):
			return &PreMatch{Verdict: "bypass", Kind: "nodes", Reason: "ip", CIDR: ip}
		}
		return nil
	}
	if resolved != nil && resolved.FakeIP {
		return &PreMatch{Verdict: "kernel", Reason: "fakeip"}
	}
	return nil
}

func ruleHitsSets(rule map[string]any, sets []string) bool {
	if rule == nil || len(sets) == 0 {
		return false
	}
	want := map[string]bool{}
	for _, s := range sets {
		want[s] = true
	}
	var tags []string
	switch x := rule["rule_set"].(type) {
	case string:
		tags = append(tags, x)
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok {
				tags = append(tags, s)
			}
		}
	}
	for _, t := range tags {
		if want[t] {
			return true
		}
	}
	subs, _ := rule["rules"].([]any)
	for _, e := range subs {
		if m, ok := e.(map[string]any); ok && ruleHitsSets(m, sets) {
			return true
		}
	}
	return false
}
