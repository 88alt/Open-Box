package dnsrewrite

import (
	"fmt"
	"net/netip"
	"strings"
)

// 保存档案前的校验上限与 462/511 的 dns-rewrite.mjs 一致。
const (
	MaxRules     = 200
	MaxAddresses = 16
)

// NormalizeDomain 与上游 normalizeDomain 同义:去空白、小写、去末尾的点;
// allowWildcard 时接受前导 "*."。非法返回空串。
func NormalizeDomain(raw any, allowWildcard bool) string {
	s, ok := raw.(string)
	if !ok {
		return ""
	}
	d := strings.TrimRight(strings.ToLower(strings.TrimSpace(s)), ".")
	wildcard := false
	if allowWildcard && strings.HasPrefix(d, "*.") {
		wildcard, d = true, d[2:]
	}
	if d == "" || len(d) > 253 || strings.Contains(d, "*") {
		return ""
	}
	for _, label := range strings.Split(d, ".") {
		if len(label) < 1 || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return ""
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
				return ""
			}
		}
	}
	if wildcard {
		return "*." + d
	}
	return d
}

func normalizeAddress(raw any) string {
	s, ok := raw.(string)
	if !ok {
		return ""
	}
	a := strings.ToLower(strings.TrimSpace(s))
	addr, err := netip.ParseAddr(a)
	if err != nil || addr.Zone() != "" {
		return ""
	}
	return a
}

// ValidateConfig 对应上游 validateDnsRewrite:写入前校验 dns.rewrite,
// 合法返回 nil;不合法返回具体文案。nil / 不存在表示不修改。
func ValidateConfig(raw any) error {
	if raw == nil {
		return nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("dns.rewrite must be an object")
	}
	if v, has := m["enabled"]; has && v != nil {
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("dns.rewrite.enabled must be a boolean")
		}
	}
	v, has := m["rules"]
	if !has {
		return nil
	}
	rules, ok := v.([]any)
	if !ok {
		return fmt.Errorf("dns.rewrite.rules must be an array")
	}
	if len(rules) > MaxRules {
		return fmt.Errorf("DNS 重写最多 %d 条", MaxRules)
	}
	seen := map[string]bool{}
	for i, item := range rules {
		r, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("DNS 重写第 %d 条不是对象", i+1)
		}
		source, ok := r["source"].(string)
		if !ok {
			source = ""
		}
		src := NormalizeDomain(source, true)
		if src == "" {
			return fmt.Errorf("DNS 重写第 %d 条的源域名不合法:「%s」（精确域名或 *.example.com）", i+1, source)
		}
		if seen[src] {
			return fmt.Errorf("DNS 重写的源域名重复:%s", src)
		}
		seen[src] = true

		hasDomain := false
		domainRaw := ""
		if d, exists := r["domain"]; exists && d != nil {
			domainRaw, _ = d.(string)
			hasDomain = strings.TrimSpace(domainRaw) != ""
		}
		var addrs []any
		if a, exists := r["addresses"]; exists && a != nil {
			var isArr bool
			addrs, isArr = a.([]any)
			if !isArr {
				return fmt.Errorf("DNS 重写「%s」的 addresses 必须是数组", src)
			}
		}
		nonEmpty := make([]any, 0, len(addrs))
		for _, a := range addrs {
			if s, ok := a.(string); ok && strings.TrimSpace(s) != "" {
				nonEmpty = append(nonEmpty, a)
			}
		}
		if hasDomain && len(nonEmpty) > 0 {
			return fmt.Errorf("DNS 重写「%s」只能填目标域名或固定地址中的一种", src)
		}
		if !hasDomain && len(nonEmpty) == 0 {
			return fmt.Errorf("DNS 重写「%s」要填目标域名或至少一个地址", src)
		}
		if hasDomain {
			// 511 的默认项用泛域名目标(*.googleapis.com);校验按 511 允许。
			dom := NormalizeDomain(domainRaw, true)
			if dom == "" {
				return fmt.Errorf("DNS 重写「%s」的目标域名不合法:「%s」", src, domainRaw)
			}
			if dom == src {
				return fmt.Errorf("DNS 重写「%s」的目标不能是它自己", src)
			}
		} else {
			if len(nonEmpty) > MaxAddresses {
				return fmt.Errorf("DNS 重写「%s」最多 %d 个地址", src, MaxAddresses)
			}
			for _, a := range nonEmpty {
				if normalizeAddress(a) == "" {
					return fmt.Errorf("DNS 重写「%s」的地址不合法:「%v」", src, a)
				}
			}
		}
		if v, exists := r["enabled"]; exists && v != nil {
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("DNS 重写「%s」的 enabled 必须是开 / 关", src)
			}
		}
		if v, exists := r["note"]; exists && v != nil {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("DNS 重写「%s」的备注必须是文本", src)
			}
		}
		if v, exists := r["id"]; exists && v != nil {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("DNS 重写「%s」的 id 不合法", src)
			}
		}
	}
	return nil
}
