package routing

import (
	"bytes"
	"testing"
)

// 站点集端口:合法项保留、非法项丢弃、重复去重、顺序不变。
func TestNormalizePolicyPorts(t *testing.T) {
	got := normalizePolicyPorts([]any{"51820", "1000-2000", "51820", "abc", "70000", "", "443"})
	want := []string{"51820", "1000-2000", "443"}
	if len(got) != len(want) {
		t.Fatalf("端口整理结果不对: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 项应为 %s,实际 %s(全部 %v)", i, want[i], got[i], got)
		}
	}
}

// 全非法或没有端口时返回 nil(JSON 里不出现 ports 字段)。
func TestNormalizePolicyPortsNil(t *testing.T) {
	if got := normalizePolicyPorts([]any{"abc", "0", "70000"}); got != nil {
		t.Fatalf("全非法应为 nil: %v", got)
	}
	if got := normalizePolicyPorts(nil); got != nil {
		t.Fatalf("没有端口应为 nil: %v", got)
	}
}

// 端口条件让站点集「有内容」——否则整条策略会被当成空条件丢掉。
func TestPolicyHasConditionWithPorts(t *testing.T) {
	p := Policy{Ports: []string{"51820"}}
	if !p.hasCondition() {
		t.Fatal("只有端口也算有条件")
	}
}

// 没有端口时指纹与以前一致(老档案不能被误判成「改过」)。
func TestPolicyFingerprintUnaffectedWithoutPorts(t *testing.T) {
	base := Policy{ID: "p1", Name: "组", Domain: []string{"a.com"}}
	withEmpty := base
	withEmpty.Ports = nil
	if policyJSON(base) != policyJSON(withEmpty) {
		t.Fatal("ports 为 nil 时指纹输出应完全相同")
	}
	// 有端口时必须变
	withPorts := base
	withPorts.Ports = []string{"51820"}
	if policyJSON(base) == policyJSON(withPorts) {
		t.Fatal("加了端口指纹必须变")
	}
}

// policyJSON 用指纹那套写法序列化一份策略,便于比较。
func policyJSON(p Policy) string {
	var b bytes.Buffer
	writePolicy(&b, p)
	return b.String()
}

// 端到端:带端口的站点集必须产出带 port / port_range 的路由规则,且「有无域名」两种情况都发。
func TestPolicyPortsEmitRouteRules(t *testing.T) {
	dom, ip, port := policyRouteMatches(Policy{Ports: []string{"51820", "1000-2000"}}, nil)
	if dom != nil || ip != nil {
		t.Fatalf("只有端口时不该有域名 / IP 条件: %v %v", dom, ip)
	}
	if port == nil {
		t.Fatal("应产出端口条件")
	}
	ports, ok := port["port"].([]int)
	if !ok || len(ports) != 1 || ports[0] != 51820 {
		t.Fatalf("单个端口不对: %v", port["port"])
	}
	ranges, ok := port["port_range"].([]string)
	if !ok || len(ranges) != 1 || ranges[0] != "1000:2000" {
		t.Fatalf("端口段不对: %v", port["port_range"])
	}
}

// 端口条件只带 port / port_range 两个键 —— mihomo 侧 convert 认这两个(生成 DST-PORT),
// 多带别的键会被忽略,少带则规则不完整。
func TestPolicyPortsConditionShape(t *testing.T) {
	_, _, port := policyRouteMatches(Policy{Ports: []string{"51820", "1000-2000"}}, nil)
	if port == nil {
		t.Fatal("应产出端口条件")
	}
	if len(port) != 2 {
		t.Fatalf("端口条件应只有两个键: %v", port)
	}
	if _, ok := port["port"]; !ok {
		t.Fatal("缺 port")
	}
	if _, ok := port["port_range"]; !ok {
		t.Fatal("缺 port_range")
	}
}
