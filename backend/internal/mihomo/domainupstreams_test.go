package mihomo

import "testing"

func duProfile(enabled bool, rules ...any) map[string]any {
	return map[string]any{"dns": map[string]any{
		"domainUpstreams": map[string]any{"enabled": enabled, "rules": rules},
	}}
}

func duRule(matchType string, domains []any, server, proto string, port float64) map[string]any {
	return map[string]any{"enabled": true, "matchType": matchType, "domains": domains,
		"server": server, "protocol": proto, "port": port}
}

// 精确匹配写裸域名、后缀匹配写 +.domain,上游写成 协议://主机:端口。
func TestDomainUpstreamsPolicyBasics(t *testing.T) {
	p := duProfile(true,
		duRule("domain", []any{"exact.test"}, "1.1.1.1", "udp", 53),
		duRule("domainSuffix", []any{"suffix.test"}, "8.8.8.8", "tls", 853),
	)
	got := domainUpstreamsPolicy(p)
	if got["exact.test"] != "udp://1.1.1.1:53" {
		t.Fatalf("精确匹配不对: %v", got)
	}
	if got["+.suffix.test"] != "tls://8.8.8.8:853" {
		t.Fatalf("后缀匹配不对: %v", got)
	}
}

// 总开关关着 → 整块不生效。
func TestDomainUpstreamsDisabled(t *testing.T) {
	p := duProfile(false, duRule("domain", []any{"a.test"}, "1.1.1.1", "udp", 53))
	if got := domainUpstreamsPolicy(p); len(got) != 0 {
		t.Fatalf("总开关关着不该有策略: %v", got)
	}
}

// 单条规则 enabled=false → 跳过。
func TestDomainUpstreamsRuleDisabled(t *testing.T) {
	r := duRule("domain", []any{"a.test"}, "1.1.1.1", "udp", 53)
	r["enabled"] = false
	p := duProfile(true, r)
	if got := domainUpstreamsPolicy(p); len(got) != 0 {
		t.Fatalf("停用的规则不该生效: %v", got)
	}
}

// IPv6 上游要加方括号;域名前的 *. 与尾部点要规整。
func TestDomainUpstreamsNormalization(t *testing.T) {
	p := duProfile(true, duRule("domainSuffix", []any{"*.Example.Test."}, "2001:db8::1", "udp", 53))
	got := domainUpstreamsPolicy(p)
	if got["+.example.test"] != "udp://[2001:db8::1]:53" {
		t.Fatalf("规整或 V6 方括号不对: %v", got)
	}
}

// mergedPolicy 不能覆盖已有键(站点集策略优先)。
func TestMergedPolicyKeepsExisting(t *testing.T) {
	policy := NewOrdered()
	policy.Set("+.suffix.test", []string{"tls://existing:853"})
	p := duProfile(true, duRule("domainSuffix", []any{"suffix.test"}, "8.8.8.8", "udp", 53))
	merged := mergedPolicy(policy, p)
	v, ok := merged.Get("+.suffix.test")
	if !ok {
		t.Fatal("已有键应保留")
	}
	if list, isList := v.([]string); !isList || len(list) != 1 || list[0] != "tls://existing:853" {
		t.Fatalf("已有键被覆盖了: %v", v)
	}
}

// 没有 domainUpstreams 时 mergedPolicy 原样返回(不 panic、不新增键)。
func TestMergedPolicyNoop(t *testing.T) {
	policy := NewOrdered()
	policy.Set("rule-set:x", "udp://1.1.1.1:53")
	merged := mergedPolicy(policy, map[string]any{})
	if _, ok := merged.Get("rule-set:x"); !ok {
		t.Fatal("原有键丢了")
	}
}

// 端到端:BuildDNSConfig 出来的 nameserver-policy 里必须真的有「指定域名 DNS」的条目。
// 这是 v0.1.496 修的那个缺陷的回归测试——改之前 mihomo 一侧完全不读 domainUpstreams。
func TestBuildDNSConfigIncludesDomainUpstreams(t *testing.T) {
	profile := duProfile(true,
		duRule("domainSuffix", []any{"upstream.test"}, "9.9.9.9", "udp", 53),
	)
	// 补齐 BuildDNSConfig 需要的最小档案(照 dnsconfig_test.go 的既有写法)
	profile["ipv6"] = false
	profile["dns"].(map[string]any)["mode"] = "hijack"
	profile["dns"].(map[string]any)["split"] = false
	fs := newMemFS()
	res, err := BuildDNSConfig(fs, "/d/mihomo/rules", DNSBuildInput{
		Profile: profile, Upstreams: dnsTestUpstreams(), IPv6Mode: "off", Platform: "linux",
	})
	if err != nil {
		t.Fatalf("生成 DNS 配置失败: %v", err)
	}
	policy, ok := res.Config.Get("nameserver-policy")
	if !ok {
		t.Fatal("没有 nameserver-policy")
	}
	om, ok := policy.(*OrderedMap)
	if !ok {
		t.Fatalf("nameserver-policy 类型不对: %T", policy)
	}
	v, ok := om.Get("+.upstream.test")
	if !ok {
		t.Fatal("domainUpstreams 的条目没进 nameserver-policy")
	}
	if s, _ := v.(string); s != "udp://9.9.9.9:53" {
		t.Fatalf("条目值不对: %v", v)
	}
}

// 同一域名被多条规则覆盖时只保留一条(先到先得),不产生重复上游。
// 对应 v0.1.496「修正同一 IP 不同协议/端口或引导 DNS 的上游去重冲突」:
// 若把同一地址按不同协议重复写进同一个域名条目,Mihomo 会当成重复上游。
func TestDomainUpstreamsNoDuplicatePerDomain(t *testing.T) {
	p := duProfile(true,
		duRule("domainSuffix", []any{"dup.test"}, "1.1.1.1", "udp", 53),
		duRule("domainSuffix", []any{"dup.test"}, "1.1.1.1", "tcp", 53),
		duRule("domain", []any{"dup.test"}, "1.1.1.1", "tls", 853),
	)
	got := domainUpstreamsPolicy(p)
	// 后缀与精确是两个不同的键,各自只保留第一条
	if v := got["+.dup.test"]; v != "udp://1.1.1.1:53" {
		t.Fatalf("后缀键应只保留第一条规则: %v", v)
	}
	if v := got["dup.test"]; v != "tls://1.1.1.1:853" {
		t.Fatalf("精确键应只保留第一条规则: %v", v)
	}
	if len(got) != 2 {
		t.Fatalf("不该产生多余键: %v", got)
	}
}
