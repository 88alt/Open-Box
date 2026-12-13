package dnsfilter

import "testing"

func TestRuleHasRegex(t *testing.T) {
	if !RuleHasRegex(map[string]any{TypeDomainRegex: []string{"^a"}}) {
		t.Fatal("直接正则应命中")
	}
	if !RuleHasRegex(map[string]any{"type": "logical", "rules": []any{map[string]any{TypeDomainRegex: []string{"^a"}}}}) {
		t.Fatal("logical 子规则应命中")
	}
	if RuleHasRegex(map[string]any{TypeDomain: []string{"a.com"}}) {
		t.Fatal("普通域名不应命中")
	}
}
