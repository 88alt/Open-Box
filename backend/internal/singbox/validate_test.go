package singbox

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func cfgOf(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// 节点 / 订阅形状与 gen.go 装配时的一致(tag、subscriptionId、originalTag;订阅 id、name)。
var (
	nodes = []any{
		map[string]any{"tag": "HK-01", "subscriptionId": "s1", "originalTag": "HK 01"},
		map[string]any{"tag": "US-02", "subscriptionId": "s2"},
	}
	subList = []any{
		map[string]any{"id": "s1", "name": "机场A"},
		map[string]any{"id": "s2", "name": "机场B"},
	}
)

const cfgText = `{"outbounds":[
  {"type":"direct","tag":"direct"},
  {"type":"selector","tag":"国内"},
  {"type":"vless","tag":"HK-01"},
  {"type":"trojan","tag":"US-02"}
],"endpoints":[{"type":"wireguard","tag":"WG-1"}]}`

func TestDescribeConfigErrorByIndex(t *testing.T) {
	cfg := cfgOf(t, cfgText)
	// 内核编号是生成配置的零基索引
	d := DescribeConfigError("FATAL[0000] initialize outbound[2]: unknown transport", cfg, nodes, subList, nil)
	if !d.Located {
		t.Fatal("按编号应能定位")
	}
	if !reflect.DeepEqual(d.BadTags, []string{"HK-01"}) {
		t.Errorf("badTags = %v", d.BadTags)
	}
	if !strings.HasPrefix(d.Message, "节点「HK-01」，订阅「机场A」，原名「HK 01」：") {
		t.Errorf("message = %q", d.Message)
	}
	// endpoints[0]
	d = DescribeConfigError("FATAL[0000] initialize endpoint[0]: bad key", cfg, nodes, subList, nil)
	if !d.Located || !reflect.DeepEqual(d.BadTags, []string{"WG-1"}) || !strings.HasPrefix(d.Message, "出站「WG-1」：") {
		t.Errorf("endpoint 按编号:%+v", d)
	}
	// 另一种编号写法 outbound.3:
	d = DescribeConfigError("FATAL outbound.3: something", cfg, nodes, subList, nil)
	if !d.Located || !reflect.DeepEqual(d.BadTags, []string{"US-02"}) {
		t.Errorf("outbound.3:%+v", d)
	}
}

func TestDescribeConfigErrorByTag(t *testing.T) {
	cfg := cfgOf(t, cfgText)
	d := DescribeConfigError("FATAL[0000] initialize outbound/vless[HK-01]: invalid uuid", cfg, nodes, subList, nil)
	if !d.Located || !reflect.DeepEqual(d.BadTags, []string{"HK-01"}) {
		t.Errorf("按名字定位:%+v", d)
	}
}

func TestDescribeConfigErrorNotLocatedUsesBadTags(t *testing.T) {
	cfg := cfgOf(t, cfgText)
	// 定位不到:用逐节点探测出来的 badTags
	d := DescribeConfigError("FATAL[0000] decode config: unexpected EOF", cfg, nodes, subList, []string{"US-02", "HK-01", "US-02"})
	if d.Located {
		t.Fatal("不该算定位到")
	}
	if !reflect.DeepEqual(d.BadTags, []string{"US-02", "HK-01"}) {
		t.Errorf("badTags 应去重保序:%v", d.BadTags)
	}
	if !strings.HasPrefix(d.Message, "节点「US-02」，订阅「机场B」；节点「HK-01」，订阅「机场A」，原名「HK 01」：") {
		t.Errorf("message = %q", d.Message)
	}
	// 什么都没给:原话
	d = DescribeConfigError("FATAL[0000] decode config: unexpected EOF", cfg, nodes, subList, nil)
	if d.Message != "FATAL[0000] decode config: unexpected EOF" || len(d.BadTags) != 0 || d.Located {
		t.Errorf("无归因:%+v", d)
	}
}

func TestDescribeConfigErrorSkipsNonNodeTypes(t *testing.T) {
	cfg := cfgOf(t, cfgText)
	// 定位到的是 selector(不是节点):不进 badTags
	d := DescribeConfigError("FATAL initialize outbound[1]: bad member", cfg, nodes, subList, nil)
	if !d.Located || len(d.BadTags) != 0 {
		t.Errorf("非节点类型不该进 badTags:%+v", d)
	}
	// 索引越界:定位不到,退回 badTags
	d = DescribeConfigError("FATAL initialize outbound[9]: x", cfg, nodes, subList, []string{"HK-01"})
	if d.Located || !reflect.DeepEqual(d.BadTags, []string{"HK-01"}) {
		t.Errorf("越界应退回 badTags:%+v", d)
	}
}

func TestFirstLine(t *testing.T) {
	if got := FirstLine("\x1b[31mFATAL[0000] boom\x1b[0m\nsecond"); got != "FATAL[0000] boom" {
		t.Errorf("应取 FATAL 那行并去色码:%q", got)
	}
	if got := FirstLine("\n  \nfirst\nsecond"); got != "first" {
		t.Errorf("应取第一行有内容的:%q", got)
	}
	if got := FirstLine("   "); got != "" {
		t.Errorf("全空应回空串:%q", got)
	}
}

func TestAttributeBadNodes(t *testing.T) {
	cfg := cfgOf(t, cfgText)
	// 只有 HK-01 单独校验不过
	bad, checked := attributeBadNodes(context.Background(), cfg, func(_ context.Context, data []byte) error {
		var probe struct {
			Outbounds []map[string]any `json:"outbounds"`
			Endpoints []map[string]any `json:"endpoints"`
		}
		if err := json.Unmarshal(data, &probe); err != nil {
			return err
		}
		for _, o := range probe.Outbounds {
			if o["tag"] == "HK-01" {
				return &CheckError{Output: "FATAL initialize outbound[1]: bad"}
			}
		}
		for _, e := range probe.Endpoints {
			if e["tag"] == "WG-1" {
				return &CheckError{Output: "FATAL initialize endpoint[0]: bad"}
			}
		}
		return nil
	})
	// direct / selector 不是节点,不探测
	if checked != 3 {
		t.Errorf("应探测 3 个(两个节点出站 + 一个 endpoint),得到 %d", checked)
	}
	if !reflect.DeepEqual(bad, []string{"HK-01", "WG-1"}) {
		t.Errorf("badTags = %v", bad)
	}
}

func TestAttributeBadNodesStopsOnEnvironmentError(t *testing.T) {
	cfg := cfgOf(t, cfgText)
	// 找不到 sing-box / 超时这类环境错:不能把剩下的节点一律算成坏节点
	bad, checked := attributeBadNodes(context.Background(), cfg, func(context.Context, []byte) error {
		return errors.New("运行 sing-box 失败")
	})
	if len(bad) != 0 || checked != 1 {
		t.Errorf("环境错应停下:bad=%v checked=%d", bad, checked)
	}
}
