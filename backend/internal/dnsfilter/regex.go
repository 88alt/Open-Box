package dnsfilter

// RuleHasRegex 判断一条规则(含 logical 子规则)是否用到 domain_regex。
// 对应旧 Node engine/dns-filter.mjs 的 ruleHasRegex:内核按正则匹配名单会慢,
// 调用方据此决定要不要提醒或换写法。
func RuleHasRegex(rule map[string]any) bool {
	if rule == nil {
		return false
	}
	if _, ok := rule[TypeDomainRegex]; ok {
		return true
	}
	for _, key := range []string{"rules", "sub_rules"} {
		arr, _ := rule[key].([]any)
		for _, it := range arr {
			if m, ok := it.(map[string]any); ok && RuleHasRegex(m) {
				return true
			}
		}
	}
	return false
}
