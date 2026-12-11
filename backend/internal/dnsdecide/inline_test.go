package dnsdecide

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// 内联节点直连:引用 obnode-direct / obnode-direct-ip 的规则改成直接写 domain / ip_cidr,
// 逻辑规则的子规则同样处理;别的规则集不动;读不出来或形状不是纯地址条件的原样保留。
func TestInlineNodeDirect(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	dom := write("obnode-direct.json", `{"version":3,"rules":[{"domain":["a.example","b.example"]}]}`)
	ip := write("obnode-direct-ip.json", `{"version":3,"rules":[{"ip_cidr":["1.2.3.4/32","2001:db8::1/128"]}]}`)
	cn := write("geosite-cn.json", `{"rules":[{"domain_suffix":["baidu.com"]}]}`)
	odd := write("odd.json", `{"rules":[{"type":"logical","mode":"and","rules":[{"domain":["x.example"]}]}]}`)
	cfg := map[string]any{"route": map[string]any{
		"rule_set": []any{
			map[string]any{"tag": NodeDirectDomainTag, "type": "local", "format": "source", "path": dom},
			map[string]any{"tag": NodeDirectIPTag, "type": "local", "format": "source", "path": ip},
			map[string]any{"tag": "geosite-cn", "type": "local", "format": "source", "path": cn},
			map[string]any{"tag": "obnode-odd", "type": "local", "format": "source", "path": odd},
			map[string]any{"tag": "obnode-missing", "type": "local", "format": "source", "path": filepath.Join(dir, "none.json")},
		},
		"rules": []any{
			// 首包预判放行:子规则里引用 IP 那份
			map[string]any{"action": "bypass", "type": "logical", "mode": "and", "rules": []any{
				map[string]any{"rule_set": []any{NodeDirectIPTag}},
			}},
			map[string]any{"outbound": "直连", "rule_set": []any{NodeDirectDomainTag, NodeDirectIPTag}},
			map[string]any{"outbound": "国内", "rule_set": []any{"geosite-cn"}},
			// 形状不是纯地址条件:原样保留
			map[string]any{"outbound": "直连", "rule_set": []any{"obnode-odd"}},
			// 读不出来:原样保留
			map[string]any{"outbound": "直连", "rule_set": []any{"obnode-missing"}},
			// 和别的规则集混在一起:只内联节点那一份
			map[string]any{"outbound": "直连", "rule_set": []any{"geosite-cn", NodeDirectDomainTag}},
		},
	}}
	(&FileSets{}).InlineNodeDirect(context.Background(), cfg, nil)
	rules := cfg["route"].(map[string]any)["rules"].([]any)

	sub := rules[0].(map[string]any)["rules"].([]any)[0].(map[string]any)
	if _, has := sub["rule_set"]; has {
		t.Fatalf("子规则该去掉 rule_set: %v", sub)
	}
	if b, _ := json.Marshal(sub); string(b) != `{"ip_cidr":["1.2.3.4/32","2001:db8::1/128"]}` {
		t.Fatalf("子规则内联后: %s", b)
	}

	if b, _ := json.Marshal(rules[1]); string(b) != `{"domain":["a.example","b.example"],"ip_cidr":["1.2.3.4/32","2001:db8::1/128"],"outbound":"直连"}` {
		t.Fatalf("节点直连规则内联后: %s", b)
	}
	if b, _ := json.Marshal(rules[2]); string(b) != `{"outbound":"国内","rule_set":["geosite-cn"]}` {
		t.Fatalf("别的规则集不该动: %s", b)
	}
	for _, i := range []int{3, 4} {
		if b, _ := json.Marshal(rules[i]); string(b) == "" || !jsonHasRuleSet(rules[i]) {
			t.Fatalf("第 %d 条读不出 / 形状复杂,应原样保留: %s", i, b)
		}
	}
	if b, _ := json.Marshal(rules[5]); string(b) != `{"domain":["a.example","b.example"],"outbound":"直连","rule_set":["geosite-cn"]}` {
		t.Fatalf("混着别的规则集时只内联节点那一份: %s", b)
	}
}

func jsonHasRuleSet(v any) bool {
	m, _ := v.(map[string]any)
	_, ok := m["rule_set"]
	return ok
}

// 部署时现查的 IP 段(nodeDirectResolution)优先于规则集文件里的旧地址:
// mihomo 的 config.json 是切内核之前生成的,里面的 obnode-direct-ip 可能还是上一次的解析结果。
func TestInlineNodeDirectUsesResolvedCIDRs(t *testing.T) {
	dir := t.TempDir()
	ip := filepath.Join(dir, "obnode-direct-ip.json")
	if err := os.WriteFile(ip, []byte(`{"version":3,"rules":[{"ip_cidr":["192.0.2.255/32"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{"route": map[string]any{
		"rule_set": []any{map[string]any{"tag": NodeDirectIPTag, "type": "local", "format": "source", "path": ip}},
		"rules":    []any{map[string]any{"outbound": "直连", "rule_set": []any{NodeDirectIPTag}}},
	}}
	(&FileSets{}).InlineNodeDirect(context.Background(), cfg, map[string]any{"key": "k", "cidrs": []string{"42.200.177.31/32"}})
	rule := cfg["route"].(map[string]any)["rules"].([]any)[0]
	b, _ := json.Marshal(rule)
	if string(b) != `{"ip_cidr":["42.200.177.31/32"],"outbound":"直连"}` {
		t.Fatalf("该用现查的 IP 段: %s", b)
	}
	// 没有记录时退回读文件
	cfg2 := map[string]any{"route": map[string]any{
		"rule_set": []any{map[string]any{"tag": NodeDirectIPTag, "type": "local", "format": "source", "path": ip}},
		"rules":    []any{map[string]any{"outbound": "直连", "rule_set": []any{NodeDirectIPTag}}},
	}}
	(&FileSets{}).InlineNodeDirect(context.Background(), cfg2, nil)
	b, _ = json.Marshal(cfg2["route"].(map[string]any)["rules"].([]any)[0])
	if string(b) != `{"ip_cidr":["192.0.2.255/32"],"outbound":"直连"}` {
		t.Fatalf("没有记录该退回规则集文件: %s", b)
	}
}
