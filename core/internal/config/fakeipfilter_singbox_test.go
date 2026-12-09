package config

import (
	"encoding/json"
	"strings"
	"testing"
)

// 「不进 FakeIP 的域名」(档案 dns.fakeIpFilter)是 main 独有的功能,只对 mihomo 生效:
// sing-box 的配置里不该出现 fake-ip-filter / 这些条目,也不该因此多出规则集或警告。
//
// 真机(2026-12-09,自研 v1.1.523 / .6):
//   - sing-box 内核下打开这张卡,sing-box 的 config.json 里一条都没有(与这里的断言一致);
//   - 切到 mihomo 后写进 dns.fake-ip-filter(见 backend/internal/mihomo 的 TestUserFakeIPFilter*)。
//
// 之前只有 mihomo 一侧的渲染测试,没有「sing-box 侧不写」这条,容易被后来的改动顺手补进去。
func TestFakeIPFilterNeverReachesSingbox(t *testing.T) {
	args := baseArgs(t)
	profile, _ := args["profile"].(map[string]any)
	if profile == nil {
		t.Fatalf("金标准用例里没有 profile:%v", args)
	}
	dns, _ := profile["dns"].(map[string]any)
	if dns == nil {
		dns = map[string]any{}
		profile["dns"] = dns
	}
	// 三种模式 + 三种写法都塞一遍:域名、关键字、正则,外加一条规则集引用(要是真被渲染出来,
	// sing-box 会因为引用了没声明的规则集而整份配置非法)
	dns["fakeIpForProxy"] = true
	dns["fakeIpFilter"] = map[string]any{
		"enabled": true,
		"mode":    "rule",
		"entriesByMode": map[string]any{
			"blacklist": []any{"black.example.com"},
			"whitelist": []any{"white.example.com"},
			"rule": []any{
				"DOMAIN-SUFFIX,rule.example.com,real-ip",
				"DOMAIN-KEYWORD,keywordonly,real-ip",
				"DOMAIN-REGEX,^regex[0-9]+\\.example\\.net$,fake-ip",
				"RULE-SET,geosite-cn,fake-ip",
			},
		},
	}

	out, err := BuildDetailed(args)
	if err != nil {
		t.Fatal(err)
	}
	cfg := toAny(out["config"]).(map[string]any)

	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"fake-ip-filter", "black.example.com", "white.example.com",
		"rule.example.com", "keywordonly", "regex[0-9]", "fake-ip",
	} {
		if strings.Contains(text, needle) {
			t.Errorf("sing-box 配置里不该出现 %q", needle)
		}
	}

	// 警告里也不该提这些条目(它们不该被 sing-box 这一侧处理)。
	for _, w := range asList(out["warnings"]) {
		s, _ := w.(string)
		if strings.Contains(s, "fake-ip") || strings.Contains(s, "example.com") {
			t.Errorf("不该有与 dns.fakeIpFilter 有关的警告:%q", s)
		}
	}
}

// 同一份档案在 fakeIpFilter 打开 / 关闭时,sing-box 的配置必须逐字节相同
// (它只影响 mihomo 的 dns.fake-ip-filter 与 dns.fake-ip-filter-mode)。
func TestFakeIPFilterDoesNotChangeSingboxConfig(t *testing.T) {
	args := baseArgs(t)
	profile, _ := args["profile"].(map[string]any)
	if profile == nil {
		t.Fatal("金标准用例里没有 profile")
	}
	dns, _ := profile["dns"].(map[string]any)
	if dns == nil {
		dns = map[string]any{}
		profile["dns"] = dns
	}
	dns["fakeIpForProxy"] = true
	dns["fakeIpFilter"] = map[string]any{"enabled": false}

	before, err := BuildDetailed(args)
	if err != nil {
		t.Fatal(err)
	}
	dns["fakeIpFilter"] = map[string]any{
		"enabled": true,
		"mode":    "blacklist",
		"entriesByMode": map[string]any{
			"blacklist": []any{"one.example.com", "two.example.com"},
			"rule":      []any{},
			"whitelist": []any{},
		},
	}
	after, err := BuildDetailed(args)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(before["config"])
	a, _ := json.Marshal(after["config"])
	if string(a) != string(b) {
		t.Fatalf("打开 dns.fakeIpFilter 改变了 sing-box 配置\nbefore: %s\nafter:  %s", b, a)
	}
}
