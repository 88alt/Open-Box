package penetration

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"testing"
)

// 入口预判的规则形状取自 core 的 BuildRoute(首包预判放行):不带出口的 bypass + 取反条件。
// 正面条件是节点服务器地址(ip_cidr / 规则集)或直连终端的来源,取反挂着走代理 / 拒绝的网段、规则集、端口。
const preMatchRules = `[
 {"type":"logical","mode":"and","action":"bypass","rules":[
   {"ip_cidr":["203.0.113.9/32","10.0.0.0/8"]},
   {"ip_cidr":["10.0.0.0/8"]},
   {"port":[53],"port_range":["8000:8100"]}
 ]},
 {"type":"logical","mode":"and","action":"bypass","rules":[
   {"source_ip_cidr":["192.168.1.5/32"]},
   {"ip_cidr":["10.0.0.0/8"]}
 ]},
 {"rule_set":["geosite-openai"],"outbound":"AI"}
]`

func preMatchInput(t *testing.T) PreMatchInput {
	t.Helper()
	var rules []any
	if err := json.Unmarshal([]byte(preMatchRules), &rules); err != nil {
		t.Fatal(err)
	}
	return PreMatchInput{Rules: rules}
}

// 只按 IP 判的假规则集:给这个地址就算命中(用来测 rule_set 那两条分支)。
type cidrSets map[string][]string

func (s cidrSets) Match(_ context.Context, _ string, _ string) (bool, error) {
	return false, nil
}

func (s cidrSets) MatchIP(_ context.Context, tag string, ip netip.Addr) (bool, error) {
	list, ok := s[tag]
	if !ok {
		return false, errors.New("规则集读不到")
	}
	for _, c := range list {
		if p, err := netip.ParsePrefix(c); err == nil && p.Contains(ip) {
			return true, nil
		}
	}
	return false, nil
}

func TestPreMatchVerdict(t *testing.T) {
	cases := []struct {
		name string
		mod  func(*PreMatchInput)
		want *PreMatch
	}{
		// 节点服务器地址、取反条件都不沾:入口放行
		{"节点服务器放行", func(in *PreMatchInput) { in.TargetIP = "203.0.113.9" },
			&PreMatch{Verdict: "bypass", Kind: "nodes"}},
		// 取反的网段命中:照常进内核,把那条网段写给界面
		{"取反网段命中", func(in *PreMatchInput) { in.TargetIP = "10.1.2.3" },
			&PreMatch{Verdict: "kernel", Kind: "nodes", Reason: "ip", CIDR: "10.0.0.0/8"}},
		// 取反的端口命中(查询带了端口才判)
		{"取反端口命中", func(in *PreMatchInput) { in.TargetIP = "203.0.113.9"; in.Port = 53; in.HasPort = true },
			&PreMatch{Verdict: "kernel", Kind: "nodes", Reason: "port", Port: 53}},
		{"取反端口范围命中", func(in *PreMatchInput) { in.TargetIP = "203.0.113.9"; in.Port = 8050; in.HasPort = true },
			&PreMatch{Verdict: "kernel", Kind: "nodes", Reason: "port", Port: 8050}},
		// 查询没带端口:端口条件不判,照常放行
		{"没带端口就按放行", func(in *PreMatchInput) { in.TargetIP = "203.0.113.9"; in.Port = 53 },
			&PreMatch{Verdict: "bypass", Kind: "nodes"}},
		// 目标地址不知道(域名没解析到)、来源是直连终端:放行结论要标 ipUnknown
		{"目标地址未知", func(in *PreMatchInput) { in.SourceIP = "192.168.1.5" },
			&PreMatch{Verdict: "bypass", Kind: "terminal", IPUnknown: true}},
		// 目标地址不知道、来源也不沾:节点服务器那条判不了目标,不下结论
		{"目标未知且来源不沾", func(in *PreMatchInput) {}, nil},
		// 直连终端:来源命中就放行
		{"直连终端放行", func(in *PreMatchInput) { in.SourceIP = "192.168.1.5" },
			&PreMatch{Verdict: "bypass", Kind: "terminal", IPUnknown: true}},
		// 直连终端 + 占位地址:这次要进内核
		{"直连终端拿到占位地址", func(in *PreMatchInput) { in.SourceIP = "192.168.1.5"; in.FakeIP = true },
			&PreMatch{Verdict: "kernel", Kind: "terminal", Reason: "fakeip"}},
		// 来源没命中、目标也不是节点服务器:一条都不沾
		{"都不沾", func(in *PreMatchInput) { in.TargetIP = "198.51.100.7"; in.SourceIP = "192.168.1.9" }, nil},
		// 拿到占位地址时目标是域名,节点服务器那条规则不判(进内核后按域名找回目标)
		{"占位地址不判节点服务器", func(in *PreMatchInput) { in.FakeIP = true }, nil},
	}
	for _, c := range cases {
		in := preMatchInput(t)
		c.mod(&in)
		got := PreMatchVerdict(context.Background(), in)
		if (got == nil) != (c.want == nil) {
			t.Errorf("%s: got %+v,要 %+v", c.name, got, c.want)
			continue
		}
		if got != nil && *got != *c.want {
			t.Errorf("%s: got %+v,要 %+v", c.name, got, c.want)
		}
	}
}

// 取反的规则集命中:报出是哪个集合(界面写「{tag} 命中前置自定义分流」)。
func TestPreMatchVerdictByRuleSet(t *testing.T) {
	var rules []any
	if err := json.Unmarshal([]byte(`[{"type":"logical","mode":"and","action":"bypass","rules":[
	  {"ip_cidr":["203.0.113.9/32"]},
	  {"rule_set":["geosite-blocked"]}]}]`), &rules); err != nil {
		t.Fatal(err)
	}
	in := PreMatchInput{Rules: rules, TargetIP: "203.0.113.9", Sets: cidrSets{"geosite-blocked": {"203.0.113.0/24"}}}
	got := PreMatchVerdict(context.Background(), in)
	if got == nil || got.Verdict != "kernel" || got.Reason != "set" || got.Tag != "geosite-blocked" {
		t.Fatalf("%+v", got)
	}
	// 规则集读不出来:如实说判不了,不给放行结论
	in.Sets = cidrSets{}
	got = PreMatchVerdict(context.Background(), in)
	if got == nil || got.Verdict != "unknown" || got.Reason != "error" || got.Error == "" {
		t.Fatalf("%+v", got)
	}
	// 没接规则集:同样不下放行结论
	in.Sets = nil
	got = PreMatchVerdict(context.Background(), in)
	if got == nil || got.Verdict != "unknown" {
		t.Fatalf("%+v", got)
	}
	// 目标不在那个集合里:照常放行
	in.Sets = cidrSets{"geosite-blocked": {"198.51.100.0/24"}}
	if got = PreMatchVerdict(context.Background(), in); got == nil || got.Verdict != "bypass" {
		t.Fatalf("%+v", got)
	}
}

// 正面条件写成规则集(部署的配置里节点服务器地址在规则集里):按 IP 判命中才认。
func TestPreMatchVerdictNodeSet(t *testing.T) {
	var rules []any
	if err := json.Unmarshal([]byte(`[{"type":"logical","mode":"and","action":"bypass","rules":[
	  {"rule_set":["obnode-direct"]}]}]`), &rules); err != nil {
		t.Fatal(err)
	}
	in := PreMatchInput{Rules: rules, TargetIP: "203.0.113.9", Sets: cidrSets{"obnode-direct": {"203.0.113.9/32"}}}
	if got := PreMatchVerdict(context.Background(), in); got == nil || got.Verdict != "bypass" || got.Kind != "nodes" {
		t.Fatalf("%+v", got)
	}
	in.TargetIP = "198.51.100.7"
	if got := PreMatchVerdict(context.Background(), in); got != nil {
		t.Fatalf("不在节点集合里不该下结论: %+v", got)
	}
}

// 带出口的 bypass(内核正常路由时跳过)和别的动作都不参与预判。
func TestPreMatchVerdictIgnoresOtherRules(t *testing.T) {
	var rules []any
	if err := json.Unmarshal([]byte(`[
	  {"type":"logical","mode":"and","action":"bypass","outbound":"direct","rules":[{"ip_cidr":["203.0.113.9/32"]}]},
	  {"ip_cidr":["203.0.113.9/32"],"action":"reject"},
	  {"ip_cidr":["203.0.113.9/32"],"outbound":"AI"}
	]`), &rules); err != nil {
		t.Fatal(err)
	}
	in := PreMatchInput{Rules: rules, TargetIP: "203.0.113.9"}
	if got := PreMatchVerdict(context.Background(), in); got != nil {
		t.Fatalf("%+v", got)
	}
}
