package config

import (
	"strings"
	"testing"
)

func npProfile(entries []any, extra map[string]any) map[string]any {
	m := map[string]any{
		"enabled": true, "listen": "127.0.0.1", "type": "mixed", "udp": true,
		"entries": entries,
	}
	for k, v := range extra {
		m[k] = v
	}
	return map[string]any{"nodePorts": m}
}

func npExists(names ...string) func(string) bool {
	set := map[string]bool{}
	for _, n := range names {
		set[n] = true
	}
	return func(t string) bool { return set[t] }
}

func TestBuildNodePortInbounds(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
	}, nil)
	in, rules, _ := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(in) != 1 || len(rules) != 1 {
		t.Fatalf("入站 %v 规则 %v", in, rules)
	}
	one := in[0].(map[string]any)
	if one["tag"] != "n1_p" {
		t.Errorf("tag = %v", one["tag"])
	}
	if one["listen_port"] != float64(8001) {
		t.Errorf("listen_port = %v", one["listen_port"])
	}
	if one["type"] != "mixed" {
		t.Errorf("type = %v", one["type"])
	}
	r := rules[0].(map[string]any)
	if r["outbound"] != "n1" || r["action"] != "route" {
		t.Errorf("规则 = %v", r)
	}
	inb, _ := r["inbound"].([]any)
	if len(inb) != 1 || inb[0] != "n1_p" {
		t.Errorf("inbound = %v", r["inbound"])
	}
}

// 节点名找不到时跳过,不能让整份配置失败。
func TestBuildNodePortInboundsSkipsUnknown(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
		map[string]any{"tag": "ghost", "port": float64(8002), "enabled": true},
	}, nil)
	in, rules, _ := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(in) != 1 || len(rules) != 1 {
		t.Fatalf("只该留 1 条:入站 %v 规则 %v", in, rules)
	}
}

// 停用的条目不渲染。
func TestBuildNodePortInboundsDisabledEntry(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": false},
	}, nil)
	in, rules, _ := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(in) != 0 || len(rules) != 0 {
		t.Fatalf("停用条目不该渲染:%v %v", in, rules)
	}
}

// 总开关关掉时一条都不渲染。
func TestBuildNodePortInboundsMasterOff(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
	}, map[string]any{"enabled": false})
	in, rules, _ := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(in) != 0 || len(rules) != 0 {
		t.Fatalf("总开关关掉不该渲染:%v %v", in, rules)
	}
}

// udp 关掉时:入站上不能有 network 字段(sing-box 不认),而是在转发规则前加一条拒绝该入站 UDP 的规则。
func TestBuildNodePortInboundsUDPOff(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
	}, map[string]any{"udp": false})
	in, rules, _ := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(in) != 1 {
		t.Fatalf("入站 = %v", in)
	}
	if _, has := in[0].(map[string]any)["network"]; has {
		t.Errorf("入站不能带 network 字段:%v", in[0])
	}
	if len(rules) != 2 {
		t.Fatalf("应有 拒绝UDP + 转发 两条规则,得到 %v", rules)
	}
	rej := rules[0].(map[string]any)
	if rej["action"] != "reject" || rej["network"] != "udp" {
		t.Errorf("第一条应是拒绝 UDP:%v", rej)
	}
	if rt := rules[1].(map[string]any); rt["action"] != "route" || rt["outbound"] != "n1" {
		t.Errorf("第二条应是转发到节点:%v", rt)
	}
}

// udp 开着(默认)时只有一条转发规则,和之前一致。
func TestBuildNodePortInboundsUDPOnSingleRule(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
	}, nil)
	_, rules, _ := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(rules) != 1 {
		t.Errorf("UDP 开着应只有 1 条规则,得到 %v", rules)
	}
}

// 没有 nodePorts 时返回空。
func TestBuildNodePortInboundsAbsent(t *testing.T) {
	in, rules, _ := buildNodePortInbounds(map[string]any{}, npExists("n1"), nil)
	if in != nil || rules != nil {
		t.Errorf("没有配置时不该产出:%v %v", in, rules)
	}
}

// 节点端口规则必须排在全局 sniff 之后:否则 TUN+FakeIP 下拿到假 IP 就直接出站了。
func TestInsertAfterSniff(t *testing.T) {
	existing := []any{
		map[string]any{"action": "sniff"},
		map[string]any{"outbound": "MATCH"},
	}
	rules := []any{map[string]any{"inbound": []any{"n1_p"}, "action": "route", "outbound": "n1"}}
	out := insertAfterSniff(existing, rules)
	if len(out) != 3 {
		t.Fatalf("条数 = %d", len(out))
	}
	if out[0].(map[string]any)["action"] != "sniff" {
		t.Errorf("第 1 条应是 sniff:%v", out[0])
	}
	if out[1].(map[string]any)["outbound"] != "n1" {
		t.Errorf("第 2 条应是节点端口规则:%v", out[1])
	}
	if out[2].(map[string]any)["outbound"] != "MATCH" {
		t.Errorf("第 3 条应还是 MATCH:%v", out[2])
	}
}

// 没有 sniff 动作时退化成放最前面,至少不丢规则。
func TestInsertAfterSniffNoSniff(t *testing.T) {
	existing := []any{map[string]any{"outbound": "MATCH"}}
	rules := []any{map[string]any{"outbound": "n1"}}
	out := insertAfterSniff(existing, rules)
	if len(out) != 2 || out[0].(map[string]any)["outbound"] != "n1" {
		t.Fatalf("退化结果 = %v", out)
	}
}

// 端口与本机已占用端口冲突时必须跳过并记警告:
// sing-box 会因端口被占用整个起不来,不能让一条失效的节点端口把整份配置拖垮。
func TestBuildNodePortInboundsSkipsTakenPort(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(7853), "enabled": true},
		map[string]any{"tag": "n2", "port": float64(8001), "enabled": true},
	}, nil)
	in, rules, warn := buildNodePortInbounds(profile, npExists("n1", "n2"),
		map[int]string{7853: "DNS 入站"})
	if len(in) != 1 {
		t.Fatalf("撞固定端口的那条该被跳过,入站 = %v", in)
	}
	if in[0].(map[string]any)["tag"] != "n2_p" {
		t.Errorf("留下的应是 n2_p:%v", in[0])
	}
	if len(rules) != 1 {
		t.Errorf("规则也该只剩 n2 的:%v", rules)
	}
	if len(warn) != 1 || !strings.Contains(warn[0], "7853") || !strings.Contains(warn[0], "DNS 入站") {
		t.Errorf("警告要说明端口和冲突对象:%v", warn)
	}
}

// 同批条目之间端口重复也要跳过:take 之后后来的那条要检测到。
func TestBuildNodePortInboundsSkipsDuplicatePortInBatch(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
		map[string]any{"tag": "n2", "port": float64(8001), "enabled": true},
	}, nil)
	in, _, warn := buildNodePortInbounds(profile, npExists("n1", "n2"), nil)
	if len(in) != 1 {
		t.Fatalf("同批重复端口只留一条,入站 = %v", in)
	}
	if len(warn) != 1 || !strings.Contains(warn[0], "冲突") {
		t.Errorf("应有一条冲突警告:%v", warn)
	}
}

// 节点改名/被删时跳过并记警告:不能静默,否则用户只看到端口凭空消失。
func TestBuildNodePortInboundsWarnsOnMissingNode(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "ghost", "port": float64(8001), "enabled": true},
	}, nil)
	in, rules, warn := buildNodePortInbounds(profile, npExists("n1"), nil)
	if len(in) != 0 || len(rules) != 0 {
		t.Fatalf("失效节点不该产出:%v %v", in, rules)
	}
	if len(warn) != 1 || !strings.Contains(warn[0], "ghost") {
		t.Errorf("警告要带节点名:%v", warn)
	}
	if !strings.Contains(warn[0], "找不到") {
		t.Errorf("警告要说明原因:%v", warn)
	}
}
