package profile

import (
	"strings"
	"testing"
)

func TestCheckDNSRewrite(t *testing.T) {
	ok := map[string]any{"dns": map[string]any{"rewrite": map[string]any{
		"enabled": true,
		"rules": []any{
			map[string]any{"source": "*.googleapis.cn", "domain": "*.googleapis.com"},
			map[string]any{"source": "a.com", "addresses": []any{"1.1.1.1"}},
		},
	}}}
	if err := Check(ok); err != nil {
		t.Fatalf("合法重写被拒: %v", err)
	}
	bad := []map[string]any{
		{"dns": map[string]any{"rewrite": "x"}},
		{"dns": map[string]any{"rewrite": map[string]any{"rules": []any{map[string]any{"source": "a.com"}}}}},
		{"dns": map[string]any{"rewrite": map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "b.com", "addresses": []any{"1.1.1.1"}}}}}},
		{"dns": map[string]any{"rewrite": map[string]any{"rules": []any{map[string]any{"source": "a.com", "domain": "a.com"}}}}},
	}
	for i, p := range bad {
		err := Check(p)
		if err == nil {
			t.Errorf("bad[%d] 没被拦下", i)
			continue
		}
		if !strings.Contains(err.Error(), "DNS 重写") && !strings.Contains(err.Error(), "dns.rewrite") {
			t.Errorf("bad[%d] 错误文案不对: %v", i, err)
		}
	}
}
