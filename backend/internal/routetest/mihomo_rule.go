package routetest

import "strings"

// mihomo 的 Clash API 与 sing-box 的形状一样,但 rule / rulePayload 的写法不一样:
//
//	rule="RuleSet"  rulePayload="geosite-cn"                 简单规则:rule 只有类型名,内容在 payload 里
//	rule="Domain"   rulePayload="speed.cloudflare.com"
//	rule="IPCIDR"   rulePayload="198.19.0.0/16"
//	rule="Match"    rulePayload=""                           兜底规则:payload 是空的
//	rule="AND"      rulePayload="((NOT,(!(DomainRegex,^.+$))) && (RuleSet,geoip-cloudflare))"
//	                                                         逻辑规则:payload 是内核自己渲染的表达式
//
// 界面上要看的是一句能读懂的话,所以拼成 sing-box 那种 `类型(内容)` 的写法(上游 v0.1.511 同一口径;
// v0.1.462 在 mihomo 下只会给出 "RuleSet" 这种类型名,这里按 511)。
//
// 逻辑规则里那段 `(NOT,(!(DomainRegex,^.+$)))` 是「这条规则只管没有域名的连接」的前提(配置里写的是
// `AND,((NOT,((DOMAIN-REGEX,^.+$))),...)`),属于实现细节:去掉它,把剩下的那条条件拼成 `类型(内容)`,
// 同时记下 noDomain 让界面写一句说明——和 sing-box 那边 stripNoDomainGuardText 的处理一致。
func mihomoRuleText(rule, payload string) (text string, noDomain bool) {
	rule = strings.TrimSpace(rule)
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return rule, false
	}
	if !strings.HasPrefix(payload, "(") {
		return rule + "(" + payload + ")", false // 简单规则:类型(内容)
	}
	ops, ok := splitRuleExpr(payload)
	if !ok {
		return rule, false // 认不出的表达式:宁可只说类型,也不编一句
	}
	kept := make([]string, 0, len(ops))
	for _, op := range ops {
		if isNoDomainGuard(op) {
			noDomain = true
			continue
		}
		kept = append(kept, op)
	}
	if len(kept) == 1 {
		if typ, val, ok := parseRuleAtom(kept[0]); ok {
			if val == "" {
				return typ, noDomain
			}
			return typ + "(" + val + ")", noDomain
		}
	}
	return rule, noDomain
}

// mihomoIPKind 判断这次命中的是不是看目标 IP 的规则(IP-CIDR / geoip-* 规则集):
// 这样的规则只在连接没有域名时才靠得上(等价于配置里的 no-resolve / 上游那段「没有域名」的 AND)。
// 规则集内容看不到域名还是 IP,只认得出名字的那一类(geoip-*)。
func mihomoIPKind(rule, payload string) bool {
	switch strings.ToUpper(strings.TrimSpace(rule)) {
	case "IPCIDR", "IPCIDR6", "GEOIP", "IP-ASN", "IPSUFFIX":
		return true
	case "RULESET":
		return strings.HasPrefix(strings.ToLower(strings.TrimSpace(payload)), "geoip-")
	}
	return false
}

// splitRuleExpr 拆开内核渲染的逻辑表达式:先去掉最外一层括号,再按顶层的 ` && ` / ` || ` 拆。
// 只认同一种连接符并且至少两项的写法;嵌套括号、混合连接符一律返回 false。
func splitRuleExpr(s string) ([]string, bool) {
	inner, ok := stripRuleParens(s)
	if !ok {
		return nil, false
	}
	for _, sep := range []string{" && ", " || "} {
		if !strings.Contains(inner, sep) {
			continue
		}
		parts := strings.Split(inner, sep)
		if strings.Contains(inner, " && ") && strings.Contains(inner, " || ") {
			return nil, false
		}
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				return nil, false
			}
			out = append(out, p)
		}
		if len(out) < 2 {
			return nil, false
		}
		return out, true
	}
	return nil, false
}

// stripRuleParens 去掉一对把整段包住的最外层括号;不是整段包住就原样返回。
func stripRuleParens(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
		return s, true
	}
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(s)-1 {
				return s, true // 第一个括号很早就闭合了:整段没被包住
			}
		}
	}
	if depth != 0 {
		return s, false
	}
	return strings.TrimSpace(s[1 : len(s)-1]), true
}

// parseRuleAtom 拆一条内核写法的条件 `(类型,内容)`。内容里还有括号(嵌套规则)时不算单条条件。
func parseRuleAtom(s string) (typ, val string, ok bool) {
	inner, ok := stripRuleParens(s)
	if !ok || strings.ContainsAny(inner, "()") {
		return "", "", false
	}
	t, v, found := strings.Cut(inner, ",")
	t, v = strings.TrimSpace(t), strings.TrimSpace(v)
	if !found || t == "" {
		return "", "", false
	}
	return t, v, true
}

// isNoDomainGuard 认「这条规则只管没有域名的连接」那段前提。配置里写的是
// `(NOT,((DOMAIN-REGEX,^.+$)))`,内核渲染出来是 `(NOT,(!(DomainRegex,^.+$)))`(negate 前后各一层),
// 两种写法都认。
func isNoDomainGuard(op string) bool {
	s := strings.ToUpper(strings.ReplaceAll(op, " ", ""))
	if !strings.Contains(s, "NOT,") {
		return false
	}
	if !strings.Contains(s, "DOMAINREGEX") && !strings.Contains(s, "DOMAIN-REGEX") {
		return false
	}
	return strings.Contains(s, "^.+$")
}
