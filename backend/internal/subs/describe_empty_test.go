package subs

import (
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

func TestDescribeEmptyGroupsReasons(t *testing.T) {
	got := describeEmpty(&sub.Result{Format: "clash", Skipped: []sub.Skipped{
		{Type: "vless", Reason: "unsupported-transport", Detail: "unsupported transport: xhttp"},
		{Type: "vless", Reason: "unsupported-transport", Detail: "unsupported transport: xhttp"},
		{Type: "ss", Reason: "unsupported-plugin", Detail: "shadow-tls"},
		{Type: "trojan", Reason: "invalid"},
	}})
	for _, want := range []string{"2 个 vless（XHTTP 传输", "1 个 ss（shadow-tls 插件不支持）", "1 个 trojan（链接或字段写法不对）"} {
		if !strings.Contains(got, want) {
			t.Errorf("缺少 %q: %s", want, got)
		}
	}
}
