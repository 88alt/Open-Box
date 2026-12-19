package dnsrewrite

import (
	"strings"
	"testing"
)

func manyRules(n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = map[string]any{"source": "x" + strings.Repeat("a", i%20) + ".com", "domain": "t.com"}
	}
	return out
}

func TestValidateConfig(t *testing.T) {
	ok := []any{
		nil,
		map[string]any{},
		map[string]any{"enabled": false},
		map[string]any{"rules": []any{}},
		map[string]any{"rules": []any{map[string]any{"source": "services.googleapis.cn", "domain": "services.googleapis.com"}}},
		map[string]any{"rules": []any{map[string]any{"source": "*.googleapis.cn", "domain": "*.googleapis.com"}}},
		map[string]any{"rules": []any{map[string]any{"source": "A.com.", "addresses": []any{"1.1.1.1", " ::1 ", ""}}}},
	}
	for i, raw := range ok {
		if err := ValidateConfig(raw); err != nil {
			t.Errorf("ok[%d]: %v", i, err)
		}
	}
	bad := []struct {
		raw  any
		want string
	}{
		{[]any{}, "must be an object"},
		{map[string]any{"enabled": "true"}, "enabled"},
		{map[string]any{"rules": "x"}, "rules must be an array"},
		{map[string]any{"rules": manyRules(MaxRules + 1)}, "最多"},
		{map[string]any{"rules": []any{"x"}}, "不是对象"},
		{map[string]any{"rules": []any{map[string]any{"source": "-bad.com", "domain": "x.com"}}}, "源域名不合法"},
		{map[string]any{"rules": []any{
			map[string]any{"source": "a.com", "domain": "b.com"},
			map[string]any{"source": "A.com.", "domain": "c.com"},
		}}, "源域名重复"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "addresses": "1.1.1.1"}}}, "addresses 必须是数组"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "b.com", "addresses": []any{"1.1.1.1"}}}}, "只能填"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com"}}}, "至少一个地址"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "-bad.com"}}}, "目标域名不合法"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "a.com"}}}, "目标不能是它自己"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "addresses": []any{"999.1.1.1"}}}}, "地址不合法"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "addresses": []any{"1.1.1.1", "2.2.2.2", "3.3.3.3", "4.4.4.4", "5.5.5.5", "6.6.6.6", "7.7.7.7", "8.8.8.8", "9.9.9.9", "10.10.10.10", "11.11.11.11", "12.12.12.12", "13.13.13.13", "14.14.14.14", "15.15.15.15", "16.16.16.16", "17.17.17.17"}}}}, "最多"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "b.com", "enabled": 1}}}, "enabled"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "b.com", "note": 1}}}, "备注"},
		{map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "b.com", "id": 1}}}, "id"},
	}
	for i, c := range bad {
		err := ValidateConfig(c.raw)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("bad[%d] = %v, want %q", i, err, c.want)
		}
	}
}
