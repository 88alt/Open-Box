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
func PreMatchFor(t routedecide.Target, d *routedecide.Decision, fl *FirstLayer, resolved *Resolved) *PreMatch {
	if t.IsIP() {
		if d != nil && d.MatchError == "" && d.Index != nil {
			ip := t.IP.String()
			if usesNodeSet(d.Rule) {
				return &PreMatch{Verdict: "bypass", Kind: "nodes", Reason: "ip", CIDR: ip}
			}
			if hasKey(d.Rule, "source_ip_cidr") {
				return &PreMatch{Verdict: "bypass", Kind: "terminal", Reason: "ip", CIDR: ip}
			}
			if fl != nil && fl.NativeBypass.Enabled && ruleHitsSets(d.Rule, fl.NativeBypass.Sets) {
				return &PreMatch{Verdict: "bypass", Kind: "nodes", Reason: "ip", CIDR: ip}
			}
			return &PreMatch{Verdict: "kernel", Reason: "ip", CIDR: ip}
		}
		return nil
	}
	// 域名总是先按名字进内核,由内核 DNS 决定解析方式;开了 FakeIP 时首包拿到占位地址更明显。
	if fl != nil && fl.FakeIP != nil && *fl.FakeIP {
		_ = resolved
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
