package rule

import "github.com/sagernet/sing-box/option"

func mapDomainRules(rules []option.HeadlessRule, dir string) {
	for _, r := range rules {
		if m := r.DefaultOptions.DomainMatcher; m != nil {
			_ = m.MapReadOnly(dir)
		}
		mapDomainRules(r.LogicalOptions.Rules, dir)
	}
}
