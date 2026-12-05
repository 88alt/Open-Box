package mihomo

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func cfgWith(proxies ...map[string]any) map[string]any {
	list := make([]any, 0, len(proxies))
	for _, p := range proxies {
		list = append(list, p)
	}
	return map[string]any{"proxies": list}
}

func node(tag, sub, orig string) map[string]any {
	return map[string]any{"tag": tag, "subscriptionId": sub, "originalTag": orig}
}

var testSubs = []map[string]any{{"id": "s1", "name": "机场A"}}

func TestDescribeConfigErrorByIndex(t *testing.T) {
	cfg := cfgWith(
		map[string]any{"name": "US-01", "type": "ss", "server": "1.1.1.1"},
		map[string]any{"name": "HK-01", "type": "ss", "server": "2.2.2.2"},
	)
	nodes := []map[string]any{node("US-01", "s1", "US 01"), node("HK-01", "s1", "HK 01")}
	// mihomo 的编号是 YAML 里 proxies 的零基索引
	got := DescribeConfigError("FATA[0000] proxy 1: missing password", cfg, nodes, testSubs, nil)
	if !got.Located || len(got.BadTags) != 1 || got.BadTags[0] != "HK-01" {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.Message, "节点「HK-01」") || !strings.Contains(got.Message, "订阅「机场A」") ||
		!strings.Contains(got.Message, "原名「HK 01」") || !strings.Contains(got.Message, "missing password") {
		t.Fatalf("文案:%s", got.Message)
	}
}

func TestDescribeConfigErrorByName(t *testing.T) {
	cfg := cfgWith(
		map[string]any{"name": "HK-01", "type": "ss"},
		map[string]any{"name": "HK-01", "type": "ss"},
	)
	nodes := []map[string]any{node("HK-01", "s1", "")}
	for _, msg := range []string{
		"proxy HK-01 is the duplicate name",
		"proxy [HK-01] dialer-proxy [UP] not found",
		"proxy [HK-01] has circular dialer-proxy dependency",
	} {
		got := DescribeConfigError(msg, cfg, nodes, testSubs, nil)
		if !got.Located || len(got.BadTags) != 1 || got.BadTags[0] != "HK-01" {
			t.Fatalf("%s → %+v", msg, got)
		}
	}
}

func TestDescribeConfigErrorGroupIsNotANode(t *testing.T) {
	cfg := cfgWith(map[string]any{"name": "HK-01", "type": "ss"})
	cfg["proxy-groups"] = []any{
		map[string]any{"name": "PROXY", "type": "select"},
		map[string]any{"name": "自动", "type": "url-test"},
	}
	nodes := []map[string]any{node("HK-01", "s1", "")}
	// 组报错不是节点问题:定位到了(不用逐节点探测),但 badTags 里没有节点
	got := DescribeConfigError("proxy group[1]: `use` and `proxies` cannot be used at the same time", cfg, nodes, testSubs, nil)
	if !got.Located || len(got.BadTags) != 0 {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.Message, "组「自动」") {
		t.Fatalf("文案:%s", got.Message)
	}
}

func TestDescribeConfigErrorFallsBackToBadTags(t *testing.T) {
	cfg := cfgWith(map[string]any{"name": "HK-01", "type": "ss"}, map[string]any{"name": "US-02", "type": "ss"})
	nodes := []map[string]any{node("HK-01", "s1", ""), node("US-02", "s1", "")}
	got := DescribeConfigError("initial proxy error", cfg, nodes, testSubs, []string{"US-02", "HK-01", "US-02"})
	if got.Located || len(got.BadTags) != 2 || got.BadTags[0] != "US-02" || got.BadTags[1] != "HK-01" {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.Message, "节点「US-02」") || !strings.Contains(got.Message, "节点「HK-01」") ||
		!strings.Contains(got.Message, "订阅「机场A」") {
		t.Fatalf("文案:%s", got.Message)
	}
	// 什么都定位不到、也没有探测结果:就是内核原话
	got = DescribeConfigError("initial proxy error", cfg, nodes, testSubs, nil)
	if got.Located || len(got.BadTags) != 0 || got.Message != "initial proxy error" {
		t.Fatalf("%+v", got)
	}
}

func TestFirstLinePrefersFatal(t *testing.T) {
	if got := FirstLine("warn: x\nFATA[0000] proxy 1: bad\nmore"); got != "FATA[0000] proxy 1: bad" {
		t.Fatalf("%q", got)
	}
	if got := FirstLine("\x1b[31mFATA[0000] boom\x1b[0m"); got != "FATA[0000] boom" {
		t.Fatalf("%q", got)
	}
	if got := FirstLine(""); got != "" {
		t.Fatalf("%q", got)
	}
}

func TestAttributeBadNodes(t *testing.T) {
	cfg := cfgWith(
		map[string]any{"name": "US-01", "type": "ss", "password": "x"},
		map[string]any{"name": "HK-01", "type": "ss"}, // 缺 password
		map[string]any{"name": "JP-01", "type": "ss"}, // 缺 password
	)
	// 探测配置里只有 proxies;按 name 认出坏的
	check := func(_ context.Context, raw []byte) error {
		text := string(raw)
		if strings.Contains(text, "HK-01") || strings.Contains(text, "JP-01") {
			return &CheckError{Output: "proxy 0: missing password"}
		}
		return nil
	}
	bad, checked := attributeBadNodes(context.Background(), cfg, check)
	if checked != 3 || len(bad) != 2 || bad[0] != "HK-01" || bad[1] != "JP-01" {
		t.Fatalf("bad=%v checked=%d", bad, checked)
	}
}

func TestAttributeBadNodesStopsOnEnvironmentError(t *testing.T) {
	cfg := cfgWith(
		map[string]any{"name": "US-01", "type": "ss"},
		map[string]any{"name": "HK-01", "type": "ss"},
		map[string]any{"name": "JP-01", "type": "ss"},
	)
	// 找不到 mihomo / 超时:不是「配置不合法」,停下,不能把剩下的节点都算成坏节点
	check := func(_ context.Context, raw []byte) error {
		if strings.Contains(string(raw), "US-01") {
			return errors.New("运行 mihomo 失败:exec: \"mihomo\": executable file not found")
		}
		return &CheckError{Output: "proxy 0: bad"}
	}
	bad, checked := attributeBadNodes(context.Background(), cfg, check)
	if len(bad) != 0 || checked != 1 {
		t.Fatalf("bad=%v checked=%d", bad, checked)
	}
}

func TestAttributeBadNodesKeepsDialerChain(t *testing.T) {
	cfg := cfgWith(
		map[string]any{"name": "落地", "type": "ss", "dialer-proxy": "前置"},
		map[string]any{"name": "前置", "type": "ss"},
	)
	// 探测「落地」时必须把「前置」一并带上,否则会因为找不到前跳而误报成坏节点
	var seen []string
	check := func(_ context.Context, raw []byte) error {
		text := string(raw)
		seen = append(seen, text)
		if !strings.Contains(text, "前置") {
			return &CheckError{Output: "proxy [落地] dialer-proxy [前置] not found"}
		}
		return nil
	}
	bad, checked := attributeBadNodes(context.Background(), cfg, check)
	if checked != 2 || len(bad) != 0 {
		t.Fatalf("bad=%v checked=%d seen=%v", bad, checked, seen)
	}
	// 成环也不会死循环
	cfg = cfgWith(
		map[string]any{"name": "a", "type": "ss", "dialer-proxy": "b"},
		map[string]any{"name": "b", "type": "ss", "dialer-proxy": "a"},
	)
	if bad, checked = attributeBadNodes(context.Background(), cfg, func(context.Context, []byte) error { return nil }); checked != 2 || len(bad) != 0 {
		t.Fatalf("成环:bad=%v checked=%d", bad, checked)
	}
}

func TestAttributeBadNodesSkipsNonNodeTypes(t *testing.T) {
	cfg := cfgWith(
		map[string]any{"name": "DIRECT", "type": "direct"},
		map[string]any{"name": "HK-01", "type": "ss"},
	)
	bad, checked := attributeBadNodes(context.Background(), cfg, func(context.Context, []byte) error { return nil })
	if checked != 1 || len(bad) != 0 {
		t.Fatalf("bad=%v checked=%d", bad, checked)
	}
}
