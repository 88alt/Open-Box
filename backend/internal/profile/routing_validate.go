package profile

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

var routeTagRe = regexp.MustCompile(`^[A-Za-z0-9._!@-]+$`)

var policyListFields = []string{"domain", "domainSuffix", "domainKeyword", "ipCidr"}

var customRuleTypes = []string{"domainSuffix", "domain", "domainKeyword", "ipCidr", "geosite", "geoip", "ruleUrl", "ruleset", "port"}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func plainObj(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok && m != nil
}

func isStringArray(v any) bool {
	list, ok := v.([]any)
	if !ok {
		return false
	}
	for _, it := range list {
		if _, ok := it.(string); !ok {
			return false
		}
	}
	return true
}

func isIconScaleValid(v any) bool {
	f, ok := v.(float64)
	if !ok {
		if n, ok := v.(int); ok {
			f = float64(n)
		} else {
			return false
		}
	}
	return !math.IsNaN(f) && !math.IsInf(f, 0) && f == math.Trunc(f) && math.Abs(f) <= 20
}

// checkPolicyRuleUrls 对应 462/511 validateProfilePatch 中提前执行的 ruleUrls 校验。
func checkPolicyRuleUrls(p map[string]any) error {
	routing, ok := p["routing"].(map[string]any)
	if !ok || routing == nil {
		return nil
	}
	list, ok := routing["policies"].([]any)
	if !ok {
		return nil
	}
	for _, it := range list {
		pol, ok := it.(map[string]any)
		if !ok || pol == nil {
			continue
		}
		raw, has := pol["ruleUrls"]
		if !has {
			continue
		}
		arr, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("routing.policies[].ruleUrls must be an array")
		}
		for _, u := range arr {
			s, ok := u.(string)
			if !ok {
				return fmt.Errorf("routing.policies[].ruleUrls must be http(s) URLs")
			}
			s = strings.TrimSpace(s)
			ls := strings.ToLower(s)
			if !(strings.HasPrefix(ls, "http://") || strings.HasPrefix(ls, "https://")) || strings.ContainsAny(s, " \t\r\n") {
				return fmt.Errorf("routing.policies[].ruleUrls must be http(s) URLs")
			}
		}
	}
	return nil
}

func validateCustomPolicy(v any) error {
	custom, ok := plainObj(v)
	if !ok {
		return fmt.Errorf("routing.custom must be an object")
	}
	if x, has := custom["name"]; has {
		s, ok := x.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return fmt.Errorf("routing.custom.name must be a non-empty string")
		}
	}
	if x, has := custom["icon"]; has {
		if _, ok := x.(string); !ok {
			return fmt.Errorf("routing.custom.icon must be a string")
		}
	}
	if x, has := custom["iconScale"]; has {
		if !isIconScaleValid(x) {
			return fmt.Errorf("routing.custom.iconScale must be an integer within ±20")
		}
	}
	if x, has := custom["enabled"]; has {
		if _, ok := x.(bool); !ok {
			return fmt.Errorf("routing.custom.enabled must be a boolean")
		}
	}
	raw, has := custom["rules"]
	if !has {
		return nil
	}
	if _, ok := raw.([]any); !ok {
		return fmt.Errorf("routing.custom.rules must be an array")
	}
	for _, it := range raw.([]any) {
		r, ok := plainObj(it)
		if !ok {
			return fmt.Errorf("routing.custom.rules entries must be objects")
		}
		typ, _ := r["type"].(string)
		if !containsStr(customRuleTypes, typ) {
			return fmt.Errorf("routing.custom.rules[].type must be one of %s", strings.Join(customRuleTypes, ", "))
		}
		val, ok := r["value"].(string)
		if !ok || strings.TrimSpace(val) == "" {
			return fmt.Errorf("routing.custom.rules[].value is required")
		}
		out, ok := r["outbound"].(string)
		if !ok || strings.TrimSpace(out) == "" {
			return fmt.Errorf("routing.custom.rules[].outbound is required")
		}
		if x, has := r["note"]; has {
			if _, ok := x.(string); !ok {
				return fmt.Errorf("routing.custom.rules[].note must be a string")
			}
		}
		if typ == "ruleUrl" {
			ls := strings.ToLower(strings.TrimSpace(val))
			if !(strings.HasPrefix(ls, "http://") || strings.HasPrefix(ls, "https://")) {
				return fmt.Errorf("routing.custom.rules[].value must be an http(s) URL when type is ruleUrl")
			}
		}
		if typ == "port" {
			if !validPortSpec(val) {
				return fmt.Errorf("routing.custom.rules[].value must be ports like 51820 or 1000-2000 (comma separated) when type is port")
			}
		}
		if typ == "geosite" || typ == "geoip" || typ == "ruleset" {
			tag := typ + "-" + strings.TrimSpace(val)
			if typ == "ruleset" {
				tag = strings.TrimSpace(val)
			}
			if !routeTagRe.MatchString(tag) {
				return fmt.Errorf("routing.custom.rules[] ruleset name must match /^[A-Za-z0-9._-]+$/")
			}
		}
	}
	return nil
}

func validPortSpec(s string) bool {
	tokens := splitPortTokens(s)
	if len(tokens) == 0 {
		return false
	}
	for _, tok := range tokens {
		lo, hi, hasRange := strings.Cut(tok, "-")
		a, err := parsePort(lo)
		if err != nil {
			return false
		}
		if hasRange {
			b, err := parsePort(hi)
			if err != nil || a > b {
				return false
			}
		}
	}
	return true
}

func validatePolicies(v any, fallbackName string, reserved []string) error {
	list, ok := v.([]any)
	if !ok {
		return fmt.Errorf("routing.policies must be an array")
	}
	resSet := map[string]bool{}
	for _, r := range reserved {
		resSet[r] = true
	}
	seen := map[string]bool{}
	for _, it := range list {
		p, ok := plainObj(it)
		if !ok {
			return fmt.Errorf("routing.policies entries must be objects")
		}
		name, ok := p["name"].(string)
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return fmt.Errorf("routing.policies[].name is required")
		}
		if seen[name] {
			return fmt.Errorf("routing.policies[].name %q is duplicated", name)
		}
		seen[name] = true
		if resSet[name] {
			return fmt.Errorf("routing.policies[].name %q collides with a node group / built-in outbound name", name)
		}
		if name == "其他" || (fallbackName != "" && name == fallbackName) {
			return fmt.Errorf("routing.policies[].name %q is reserved for the built-in fallback", name)
		}
		if x, has := p["enabled"]; has {
			if _, ok := x.(bool); !ok {
				return fmt.Errorf("routing.policies[].enabled must be a boolean")
			}
		}
		if x, has := p["default"]; has {
			if _, ok := x.(string); !ok {
				return fmt.Errorf("routing.policies[].default must be a string")
			}
		}
		if x, has := p["icon"]; has {
			if _, ok := x.(string); !ok {
				return fmt.Errorf("routing.policies[].icon must be a string")
			}
		}
		if x, has := p["iconScale"]; has {
			if !isIconScaleValid(x) {
				return fmt.Errorf("routing.policies[].iconScale must be an integer within ±20")
			}
		}
		if x, has := p["rulesets"]; has {
			if !isStringArray(x) {
				return fmt.Errorf("routing.policies[].rulesets must be an array of strings")
			}
			for _, u := range x.([]any) {
				if !routeTagRe.MatchString(u.(string)) {
					return fmt.Errorf("routing.policies[].rulesets entries must match /^[A-Za-z0-9._-]+$/")
				}
			}
		}
		for _, field := range policyListFields {
			if x, has := p[field]; has {
				if !isStringArray(x) {
					return fmt.Errorf("routing.policies[].%s must be an array of strings", field)
				}
			}
		}
		if x, has := p["notes"]; has {
			notes, ok := x.(map[string]any)
			if !ok || notes == nil {
				return fmt.Errorf("routing.policies[].notes must be an object of strings")
			}
			for _, val := range notes {
				if _, ok := val.(string); !ok {
					return fmt.Errorf("routing.policies[].notes must be an object of strings")
				}
			}
		}
	}
	return nil
}
