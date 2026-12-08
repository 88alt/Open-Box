package hotswap

import (
	"encoding/json"
	"strings"
	"testing"
)

func tagsOf(list []any) []string {
	out := make([]string, 0, len(list))
	for _, e := range list {
		m, _ := e.(map[string]any)
		tag, _ := m["tag"].(string)
		out = append(out, tag)
	}
	return out
}

func idx(list []string, want string) int {
	for i, s := range list {
		if s == want {
			return i
		}
	}
	return -1
}

func mustJSON(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("测试数据不是合法 JSON: %v", err)
	}
	return m
}

// 端口与上游 hot-apply.test.mjs 第一条:节点换了密码 → 节点先建,拿着它的组、拿着组的站点集一起重建;
// selector 只有 default 不同不算变。
func TestPlanRebuildsGroupsAndSiteSets(t *testing.T) {
	deployed := mustJSON(t, `{"outbounds":[
		{"type":"shadowsocks","tag":"HK","server":"x","server_port":8388,"password":"old"},
		{"type":"shadowsocks","tag":"US","server":"x","server_port":8388,"password":"same"},
		{"type":"selector","tag":"手动","outbounds":["HK","US"]},
		{"type":"urltest","tag":"自动","outbounds":["HK","US"]},
		{"type":"selector","tag":"站点集","outbounds":["自动","手动"]}
	],"route":{"final":"站点集"}}`)
	fresh := mustJSON(t, `{"outbounds":[
		{"type":"shadowsocks","tag":"HK","server":"x","server_port":8388,"password":"new"},
		{"type":"shadowsocks","tag":"US","server":"x","server_port":8388,"password":"same"},
		{"type":"selector","tag":"手动","outbounds":["HK","US"],"default":"US"},
		{"type":"urltest","tag":"自动","outbounds":["HK","US"]},
		{"type":"selector","tag":"站点集","outbounds":["自动","手动"]}
	],"route":{"final":"站点集"}}`)

	plan, err := PlanOutboundUpdate(deployed, fresh)
	if err != nil {
		t.Fatalf("不该判成没法换: %v", err)
	}
	tags := tagsOf(plan.Outbounds)
	if tags[0] != "HK" {
		t.Fatalf("被依赖的节点应排最前,实际 %v", tags)
	}
	if idx(tags, "US") >= 0 {
		t.Fatalf("没变的节点不该动: %v", tags)
	}
	for _, group := range []string{"自动", "手动", "站点集"} {
		if idx(tags, group) < 0 {
			t.Fatalf("%s 拿着换掉的节点,要重建: %v", group, tags)
		}
	}
	if !(idx(tags, "自动") > idx(tags, "HK") && idx(tags, "站点集") > idx(tags, "自动")) {
		t.Fatalf("顺序应是节点 → 组 → 拿着组的站点集: %v", tags)
	}
	if len(plan.Remove) != 0 || len(plan.Created) != 0 {
		t.Fatalf("没有新增、没有删除: %v / %v", plan.Created, plan.Remove)
	}
}

// selector 只有 default 不同(生成时跟着此刻的选择走)不算变。
func TestPlanIgnoresSelectorDefault(t *testing.T) {
	a := mustJSON(t, `{"outbounds":[{"type":"selector","tag":"G","outbounds":["A"],"default":"A"}]}`)
	b := mustJSON(t, `{"outbounds":[{"type":"selector","tag":"G","outbounds":["A"],"default":"B"}]}`)
	plan, err := PlanOutboundUpdate(a, b)
	if err != nil {
		t.Fatalf("不该报错: %v", err)
	}
	if plan.Total() != 0 {
		t.Fatalf("只换选择时什么都不用换,实际 %+v", plan)
	}
}

// 新增算 created;删掉的节点在组重建之后删;删掉的组里还有要删的成员,组先删。
func TestPlanCreateRemoveOrder(t *testing.T) {
	deployed := mustJSON(t, `{"outbounds":[
		{"type":"shadowsocks","tag":"A","server":"a","server_port":1},
		{"type":"shadowsocks","tag":"B","server":"b","server_port":1},
		{"type":"urltest","tag":"G","outbounds":["A","B"]},
		{"type":"selector","tag":"H","outbounds":["B"]},
		{"type":"selector","tag":"P","outbounds":["G","H"]}
	]}`)
	fresh := mustJSON(t, `{"outbounds":[
		{"type":"shadowsocks","tag":"A","server":"a","server_port":1},
		{"type":"shadowsocks","tag":"C","server":"c","server_port":1},
		{"type":"urltest","tag":"G","outbounds":["A","C"]},
		{"type":"selector","tag":"P","outbounds":["G"]}
	]}`)
	plan, err := PlanOutboundUpdate(deployed, fresh)
	if err != nil {
		t.Fatalf("不该报错: %v", err)
	}
	if got, want := strings.Join(tagsOf(plan.Outbounds), ","), "C,G,P"; got != want {
		t.Fatalf("要建的顺序: %s,实际 %s", want, got)
	}
	if got, want := strings.Join(plan.Created, ","), "C"; got != want {
		t.Fatalf("created: %s,实际 %s", want, got)
	}
	if got, want := strings.Join(plan.Replaced, ","), "G,P"; got != want {
		t.Fatalf("replaced: %s,实际 %s", want, got)
	}
	if got, want := strings.Join(plan.Remove, ","), "H,B"; got != want {
		t.Fatalf("删除顺序(H 拿着 B,先删 H): %s,实际 %s", want, got)
	}
}

// 链式代理的上游一起换时上游在前;同名从 endpoint 变成出站、endpoint 依赖这次要换的出站都交给重启。
func TestPlanDetourAndEndpointLimits(t *testing.T) {
	plan, err := PlanOutboundUpdate(mustJSON(t, `{"outbounds":[
		{"type":"shadowsocks","tag":"UP","server":"u","server_port":1},
		{"type":"socks","tag":"CHAIN","server":"c","server_port":2,"detour":"UP"}
	]}`), mustJSON(t, `{"outbounds":[
		{"type":"socks","tag":"CHAIN","server":"c","server_port":3,"detour":"UP"},
		{"type":"shadowsocks","tag":"UP","server":"u","server_port":1,"password":"q"}
	]}`))
	if err != nil {
		t.Fatalf("不该报错: %v", err)
	}
	if got, want := strings.Join(tagsOf(plan.Outbounds), ","), "UP,CHAIN"; got != want {
		t.Fatalf("上游在前: %s,实际 %s", want, got)
	}

	_, err = PlanOutboundUpdate(
		mustJSON(t, `{"outbounds":[],"endpoints":[{"type":"wireguard","tag":"W"}]}`),
		mustJSON(t, `{"outbounds":[{"type":"shadowsocks","tag":"W","server":"u","server_port":1}]}`))
	if err == nil || !strings.Contains(err.Error(), "endpoint 和普通出站之间") {
		t.Fatalf("同名换种类应交给重启,实际 %v", err)
	}

	_, err = PlanOutboundUpdate(
		mustJSON(t, `{"outbounds":[{"type":"shadowsocks","tag":"UP","server":"u","server_port":1}],"endpoints":[{"type":"wireguard","tag":"W"}]}`),
		mustJSON(t, `{"outbounds":[{"type":"shadowsocks","tag":"UP","server":"u","server_port":1,"password":"z"}],"endpoints":[{"type":"wireguard","tag":"W","detour":"UP"}]}`))
	if err == nil || !strings.Contains(err.Error(), "endpoint「W」依赖") {
		t.Fatalf("endpoint 依赖要换的出站应交给重启,实际 %v", err)
	}
}

// 依赖成环要报出来(不能死循环)。
func TestPlanCycle(t *testing.T) {
	_, err := PlanOutboundUpdate(
		mustJSON(t, `{"outbounds":[]}`),
		mustJSON(t, `{"outbounds":[{"type":"selector","tag":"A","outbounds":["B"],"default":"B"},{"type":"selector","tag":"B","outbounds":["A"],"default":"A"}]}`))
	if err == nil || !strings.Contains(err.Error(), "成环") {
		t.Fatalf("应报成环,实际 %v", err)
	}
}

// 只换出站,别的原样;新配置没有 endpoint 就一并去掉。
func TestWithOutbounds(t *testing.T) {
	deployed := mustJSON(t, `{"log":{"level":"warn"},"dns":{"x":1},"outbounds":[{"tag":"a"}],"route":{"final":"a"},"endpoints":[{"tag":"w"}]}`)
	fresh := mustJSON(t, `{"outbounds":[{"tag":"b"}]}`)
	next := WithOutbounds(deployed, fresh)
	if _, ok := next["endpoints"]; ok {
		t.Fatal("新配置没有 endpoint,旧的要去掉")
	}
	if Canonical(next["outbounds"]) != `[{"tag":"b"}]` {
		t.Fatalf("出站要换成新的: %v", next["outbounds"])
	}
	if Canonical(next["dns"]) != Canonical(deployed["dns"]) || Canonical(next["route"]) != Canonical(deployed["route"]) {
		t.Fatal("dns / route 必须原样")
	}

	withEnd := WithOutbounds(mustJSON(t, `{"outbounds":[]}`), mustJSON(t, `{"outbounds":[],"endpoints":[{"tag":"w2"}]}`))
	if Canonical(withEnd["endpoints"]) != `[{"tag":"w2"}]` {
		t.Fatalf("新配置有 endpoint 时要带上: %v", withEnd["endpoints"])
	}
}

// 出站之外的差别才算要重启,并归到 dns / route / inbounds / system。
func TestConfigRestartKeysAndReasons(t *testing.T) {
	deployed := mustJSON(t, `{"dns":{"mode":"hijack"},"route":{"rules":[1]},"inbounds":[{"type":"tun"}],"outbounds":[{"tag":"a"},{"tag":"g","type":"selector","outbounds":["a"]}]}`)
	fresh := mustJSON(t, `{"dns":{"mode":"hijack"},"route":{"rules":[1]},"inbounds":[{"type":"tun"}],"outbounds":[{"tag":"a2"},{"tag":"g","type":"selector","outbounds":["a2"]}]}`)
	if keys := ConfigRestartKeys(deployed, fresh); len(keys) != 0 {
		t.Fatalf("只有出站变了不算要重启: %v", keys)
	}

	fresh["dns"] = map[string]any{"mode": "off"}
	fresh["route"] = map[string]any{"rules": []any{2}}
	fresh["inbounds"] = []any{map[string]any{"type": "mixed"}}
	fresh["log"] = map[string]any{"level": "debug"}
	if got, want := strings.Join(RestartReasons(deployed, fresh), ","), "dns,route,inbounds,system"; got != want {
		t.Fatalf("原因顺序: %s,实际 %s", want, got)
	}
}

// 请求体只带内核认的三个键,空列表也要是 [] 而不是 null。
func TestPlanBody(t *testing.T) {
	p := Plan{Endpoints: nil, Outbounds: []any{map[string]any{"tag": "a"}}, Remove: nil}
	got := string(p.Body())
	want := `{"endpoints":[],"outbounds":[{"tag":"a"}],"remove":[]}`
	if got != want {
		t.Fatalf("请求体: %s,实际 %s", want, got)
	}
}
