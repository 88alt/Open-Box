package config

import "testing"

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
	in, rules := buildNodePortInbounds(profile, npExists("n1"))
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
	in, rules := buildNodePortInbounds(profile, npExists("n1"))
	if len(in) != 1 || len(rules) != 1 {
		t.Fatalf("只该留 1 条:入站 %v 规则 %v", in, rules)
	}
}

// 停用的条目不渲染。
func TestBuildNodePortInboundsDisabledEntry(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": false},
	}, nil)
	in, rules := buildNodePortInbounds(profile, npExists("n1"))
	if len(in) != 0 || len(rules) != 0 {
		t.Fatalf("停用条目不该渲染:%v %v", in, rules)
	}
}

// 总开关关掉时一条都不渲染。
func TestBuildNodePortInboundsMasterOff(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
	}, map[string]any{"enabled": false})
	in, rules := buildNodePortInbounds(profile, npExists("n1"))
	if len(in) != 0 || len(rules) != 0 {
		t.Fatalf("总开关关掉不该渲染:%v %v", in, rules)
	}
}

// udp 关掉时:入站上不能有 network 字段(sing-box 不认),而是在转发规则前加一条拒绝该入站 UDP 的规则。
func TestBuildNodePortInboundsUDPOff(t *testing.T) {
	profile := npProfile([]any{
		map[string]any{"tag": "n1", "port": float64(8001), "enabled": true},
	}, map[string]any{"udp": false})
	in, rules := buildNodePortInbounds(profile, npExists("n1"))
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
	_, rules := buildNodePortInbounds(profile, npExists("n1"))
	if len(rules) != 1 {
		t.Errorf("UDP 开着应只有 1 条规则,得到 %v", rules)
	}
}

// 没有 nodePorts 时返回空。
func TestBuildNodePortInboundsAbsent(t *testing.T) {
	in, rules := buildNodePortInbounds(map[string]any{}, npExists("n1"))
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
