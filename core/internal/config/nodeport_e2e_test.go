package config

import (
	"strings"
	"testing"
)

// 端到端:真实档案形状 + nodePorts,检查生成的 sing-box 配置里
//   - 入站写对了(类型/标签/监听/端口)
//   - 路由规则按 inbound 匹配并指向目标节点
//   - 规则排在全局 sniff 之后(FakeIP 场景要靠嗅探还原域名)
func TestNodePortsEndToEnd(t *testing.T) {
	nodes := []string{
		sk("n1", "1.2.3.4", 8388),
		sk("n2", "1.2.3.5", 8388),
	}
	np := `"nodePorts":{"enabled":true,"listen":"127.0.0.1","type":"mixed","udp":true,` +
		`"entries":[{"tag":"n1","port":8001,"enabled":true},{"tag":"n2","port":8002,"enabled":true}]}`
	res := bhMust(t, npArgs(np, nodes...))
	cfg := bhCfg(res)

	// ---- 入站 ----
	inbounds, ok := cfg["inbounds"].([]any)
	if !ok {
		t.Fatalf("没有 inbounds:%v", cfg["inbounds"])
	}
	var n1In map[string]any
	for _, it := range inbounds {
		m, _ := it.(map[string]any)
		if m == nil {
			continue
		}
		if m["tag"] == "n1_p" {
			n1In = m
		}
	}
	if n1In == nil {
		t.Fatalf("没找到 n1_p 入站:%s", bhJSON(t, inbounds))
	}
	if n1In["type"] != "mixed" {
		t.Errorf("入站 type = %v", n1In["type"])
	}
	if n1In["listen"] != "127.0.0.1" {
		t.Errorf("入站 listen = %v", n1In["listen"])
	}
	if n1In["listen_port"] != float64(8001) {
		t.Errorf("入站 listen_port = %v", n1In["listen_port"])
	}

	// ---- 路由规则 ----
	route, _ := cfg["route"].(map[string]any)
	rules, _ := route["rules"].([]any)
	sniffIdx, n1Idx := -1, -1
	for i, r := range rules {
		m, _ := r.(map[string]any)
		if m == nil {
			continue
		}
		if m["action"] == "sniff" && sniffIdx < 0 {
			sniffIdx = i
		}
		if m["outbound"] == "n1" && m["action"] == "route" {
			n1Idx = i
		}
	}
	if sniffIdx < 0 {
		t.Fatal("配置里没有 sniff 动作,基准不成立")
	}
	if n1Idx < 0 {
		t.Fatalf("没有指向 n1 的路由规则:%s", bhJSON(t, rules))
	}
	if n1Idx < sniffIdx {
		t.Errorf("节点端口规则在第 %d 条,sniff 在第 %d 条——必须在 sniff 之后", n1Idx, sniffIdx)
	}

	// 规则要按 inbound 匹配
	rule := rules[n1Idx].(map[string]any)
	inb, _ := rule["inbound"].([]any)
	if len(inb) != 1 || inb[0] != "n1_p" {
		t.Errorf("规则的 inbound = %v,应为 [n1_p]", rule["inbound"])
	}
}

// 节点名对不上时跳过,配置仍要能生成(不能因为一个失效条目就整份失败)。
func TestNodePortsEndToEndSkipsUnknownNode(t *testing.T) {
	np := `"nodePorts":{"enabled":true,"listen":"127.0.0.1","type":"mixed","udp":true,` +
		`"entries":[{"tag":"ghost","port":8001,"enabled":true}]}`
	res := bhMust(t, npArgs(np, sk("n1", "1.2.3.4", 8388)))
	cfg := bhCfg(res)
	inbounds, _ := cfg["inbounds"].([]any)
	for _, it := range inbounds {
		m, _ := it.(map[string]any)
		if m != nil && m["tag"] == "ghost_p" {
			t.Fatal("失效节点不该写入站")
		}
	}
}

// 总开关关掉时,配置里不该出现节点端口入站。
func TestNodePortsEndToEndMasterOff(t *testing.T) {
	nodes := []string{sk("n1", "1.2.3.4", 8388)}
	base := bhMust(t, npArgs("", nodes...))
	off := bhMust(t, npArgs(`"nodePorts":{"enabled":false,"entries":[{"tag":"n1","port":8001,"enabled":true}]}`, nodes...))

	countWith := func(res map[string]any) int {
		n := 0
		inbounds, _ := bhCfg(res)["inbounds"].([]any)
		for _, it := range inbounds {
			m, _ := it.(map[string]any)
			if m != nil && strings.HasSuffix(strOf(m["tag"]), "_p") {
				n++
			}
		}
		return n
	}
	if countWith(base) != 0 {
		t.Errorf("没配 nodePorts 时不该有 _p 入站,实际 %d", countWith(base))
	}
	if countWith(off) != 0 {
		t.Errorf("总开关关掉时不该有 _p 入站,实际 %d", countWith(off))
	}
}

func strOf(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// npArgs 构造入参:nodePorts 必须放在 profile 里(bhArgs 的 extra 是拼在顶层的)。
func npArgs(nodePorts string, nodes ...string) string {
	n := strings.Join(nodes, ",")
	prof := `"dns":{}`
	if nodePorts != "" {
		prof += "," + nodePorts
	}
	return `{"nodes":[` + n + `],"profile":{` + prof + `}}`
}
