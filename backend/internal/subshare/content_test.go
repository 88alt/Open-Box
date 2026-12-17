package subshare

import (
	"context"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/sub"
)

func TestDetectFormatEx511(t *testing.T) {
	cases := []struct {
		format, ua string
		want       string
		explicit   bool
	}{
		{"", "clash.meta", "clash", false},
		{"", "mihomo-party", "clash", false},
		{"", "Mihomo/1.18", "clash", false},
		{"", "meta", "default", false},
		{"", "sing-box", "default", false},
		{"", "", "default", false},
		{"clash", "sing-box", "clash", true},
		{"mihomo", "", "clash", true},
		{"singbox", "clash", "clash", true},
		{"sing-box", "sing-box", "singbox", true},
		{"sfa", "", "default", true},
		{"base64", "", "base64", true},
		{"v2ray", "", "default", true},
		{"zzz", "", "default", true},
	}
	for _, c := range cases {
		got, ex := DetectFormatEx(c.format, c.ua)
		if got != c.want || ex != c.explicit {
			t.Errorf("DetectFormatEx(%q,%q)=%q,%v want %q,%v", c.format, c.ua, got, ex, c.want, c.explicit)
		}
	}
}

func TestRewriteClashReferences(t *testing.T) {
	in := `proxies:
  - name: HK
    type: ss
    dialer-proxy: Manual
proxy-groups:
  - name: Manual
    type: select
    proxies:
      - HK
rules:
  - DOMAIN-SUFFIX,example.com,Manual,no-resolve
  - MATCH,HK
sub-rules:
  sub1:
    - DOMAIN,foo.com,HK,no-resolve
`
	out := rewriteClash(in, map[string]string{"HK": "香港-01", "Manual": "手动"})
	for _, want := range []string{"dialer-proxy: 手动", "- 香港-01", "DOMAIN-SUFFIX,example.com,手动,no-resolve", "MATCH,香港-01", "DOMAIN,foo.com,香港-01,no-resolve"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestRewriteSingboxReferences(t *testing.T) {
	in := `{"outbounds":[{"type":"selector","tag":"Manual","outbounds":["HK"]},{"type":"shadowsocks","tag":"HK"}],"route":{"rules":[{"outbound":"Manual"}],"final":"HK"},"dns":{"servers":[{"detour":"Manual"}]}}`
	out := rewriteSingbox(in, map[string]string{"HK": "香港-01", "Manual": "手动"})
	for _, want := range []string{`"tag": "手动"`, `"香港-01"`, `"outbound": "手动"`, `"final": "香港-01"`, `"detour": "手动"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestRewriteLinks(t *testing.T) {
	out := rewriteLinks("ss://abc@1.2.3.4:8388#HK\n", map[string]string{"HK": "香港-01"})
	if !strings.Contains(out, "#%E9%A6%99%E6%B8%AF-01") {
		t.Fatalf("link name not rewritten: %s", out)
	}
}

func TestSourceBodyClashAndJSON(t *testing.T) {
	nodes := []sub.Node{
		{Tag: "zz | 香港-01", OriginalTag: "HK", SubscriptionID: "s1", Type: "shadowsocks", Server: "1.2.3.4", ServerPort: 8388, Fields: map[string]any{"method": "aes-128-gcm", "password": "p"}},
	}
	p := &Public{Sources: func(context.Context, []string) ([]Source, error) {
		return []Source{{ID: "s1", Content: "proxies:\n  - name: HK\n    type: ss\n    dialer-proxy: Manual\nproxy-groups:\n  - name: Manual\n    proxies: [HK]\nrules:\n  - MATCH,HK\n"}}, nil
	}}
	body, ct, err := p.sourceBody(context.Background(), Share{SubscriptionIDs: []string{"s1"}}, nodes)
	if err != nil {
		t.Fatal(err)
	}
	if ct != "text/plain; charset=utf-8" || !strings.Contains(string(body), "dialer-proxy: Manual") || !strings.Contains(string(body), "MATCH,zz | 香港-01") {
		t.Fatalf("clash source: %s %s", ct, body)
	}
}
