package clientbuild

import (
	"encoding/json"
	"testing"
)

// 档案补丁:手机上不成立的东西一律关掉(终端分流 / 共享网络入站 / 入口旁路 / IPv6 / auto_redirect /
// DNS 重写与过滤),dns.mode 一律 hijack。对齐上游 clientProfilePatch。
func TestPatchDisablesRouterOnlyThings(t *testing.T) {
	prof := map[string]any{
		"ipv6":         true,
		"directBypass": true,
		"tun":          map[string]any{"autoRedirect": true, "stack": "gvisor"},
		"dns": map[string]any{
			"mode":    "dnsmasq",
			"rewrite": map[string]any{"enabled": true, "rules": []any{map[string]any{"from": "a"}}},
			"filter":  map[string]any{"enabled": true, "sets": []any{"ad"}},
			"direct":  "223.5.5.5",
		},
	}
	p := Patch(prof)
	if p["clientRoutes"] == nil || p["servers"] == nil || p["directBypass"] != false || p["ipv6"] != false {
		t.Fatalf("补丁: %+v", p)
	}
	tun, _ := p["tun"].(map[string]any)
	if tun["autoRedirect"] != false || tun["stack"] != "gvisor" {
		t.Fatalf("tun 应只改 autoRedirect: %+v", tun)
	}
	dns, _ := p["dns"].(map[string]any)
	if dns["mode"] != "hijack" || dns["direct"] != "223.5.5.5" {
		t.Fatalf("dns 应改 mode、保留其余: %+v", dns)
	}
	rewrite, _ := dns["rewrite"].(map[string]any)
	if rewrite["enabled"] != false {
		t.Fatalf("rewrite 应关: %+v", rewrite)
	}
	filter, _ := dns["filter"].(map[string]any)
	if filter["enabled"] != false {
		t.Fatalf("filter 应关: %+v", filter)
	}
	// 不改入参
	if prof["ipv6"] != true {
		t.Fatal("不该改到档案")
	}
}

// 开关开着(默认):dns-direct 换成 {type: local} = 用手机此刻网络的系统 DNS;关着:原样保留。
// FakeIP 一律换成客户端的段。对齐上游 toClientTemplate + clientSystemDns。
func TestTemplateDNS(t *testing.T) {
	cfg := map[string]any{
		"dns": map[string]any{"servers": []any{
			map[string]any{"tag": "dns-direct", "type": "udp", "server": "223.5.5.5"},
			map[string]any{"tag": "dns-proxy", "type": "udp", "server": "1.1.1.1"},
			map[string]any{"tag": "fakeip", "type": "fakeip", "inet4_range": "198.19.0.0/16"},
		}},
	}
	for _, tc := range []struct {
		name       string
		keepDirect bool
		wantDirect map[string]any
	}{
		{"开着", false, map[string]any{"type": "local", "tag": "dns-direct"}},
		{"关着", true, map[string]any{"tag": "dns-direct", "type": "udp", "server": "223.5.5.5"}},
	} {
		out, _, _, err := Template(cfg, TemplateOptions{KeepDirect: tc.keepDirect})
		if err != nil {
			t.Fatal(err)
		}
		dns, _ := out["dns"].(map[string]any)
		servers, _ := dns["servers"].([]any)
		if len(servers) != 3 {
			t.Fatalf("%s: %+v", tc.name, servers)
		}
		direct, _ := servers[0].(map[string]any)
		for k, want := range tc.wantDirect {
			if direct[k] != want {
				t.Fatalf("%s: dns-direct 的 %s 应是 %v,得到 %+v", tc.name, k, want, direct)
			}
		}
		if tc.keepDirect {
			if _, ok := direct["server"]; !ok {
				t.Fatalf("%s: 关着时应保留原上游: %+v", tc.name, direct)
			}
		}
		fake, _ := servers[2].(map[string]any)
		if fake["inet4_range"] != ClientFakeIPV4 {
			t.Fatalf("%s: fakeip 段: %+v", tc.name, fake)
		}
		proxy, _ := servers[1].(map[string]any)
		if proxy["server"] != "1.1.1.1" {
			t.Fatalf("%s: 代理侧不该动: %+v", tc.name, proxy)
		}
	}
}

// 规则集路径改写与热切换开关表:flip → flip/<tag>.json 并记进 flags;node-direct → rulesets/<tag>.json;
// local → rulesets/<tag>.srs 并记进 ruleSets;入站 / experimental / log 整段删掉。
func TestTemplateRewritesRuleSets(t *testing.T) {
	cfg := map[string]any{
		"inbounds":     []any{map[string]any{"type": "tun", "tag": "tun-in"}, map[string]any{"type": "mixed", "tag": "mixed-in"}},
		"experimental": map[string]any{"clash_api": map[string]any{"secret": "s"}},
		"log":          map[string]any{"level": "info"},
		"outbounds": []any{
			map[string]any{"type": "selector", "tag": "国内", "outbounds": []any{"direct", "节点"}},
			map[string]any{"type": "direct", "tag": "direct"},
		},
		"route": map[string]any{
			"rule_set": []any{
				map[string]any{"type": "local", "tag": "geosite-cn", "path": "/geo/geosite-cn.srs"},
				map[string]any{"type": "local", "tag": "obflip-0123456789ab", "path": "/flip/x.json"},
				map[string]any{"type": "local", "tag": "obnode-direct", "format": "source", "path": "/rules/obnode-direct.json"},
				map[string]any{"type": "local", "tag": "list-0123abcd", "path": "/rules/list-0123abcd.srs"},
			},
			"rules": []any{
				map[string]any{"inbound": []any{"dns-in"}, "protocol": "dns", "action": "hijack-dns"},
				map[string]any{"inbound": []any{"tun-in"}, "rule_set": []any{"geosite-cn"}, "outbound": "direct"},
				map[string]any{"inbound": []any{"mixed-in", "tun-in"}, "rule_set": []any{"geosite-cn"}, "outbound": "direct"},
				map[string]any{"rule_set": []any{"geosite-cn"}, "outbound": "节点"},
			},
		},
	}
	out, flags, ruleSets, err := Template(cfg, TemplateOptions{
		Selections:    map[string]any{"国内": "节点"},
		FlagState:     map[string]bool{"obflip-0123456789ab": true},
		FlagSelectors: map[string]string{"obflip-0123456789ab": "国内"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := out["inbounds"]; ok {
		t.Fatal("inbounds 应删掉")
	}
	if _, ok := out["experimental"]; ok {
		t.Fatal("experimental 应删掉")
	}
	if _, ok := out["log"]; ok {
		t.Fatal("log 应删掉")
	}
	outs, _ := out["outbounds"].([]any)
	sel, _ := outs[0].(map[string]any)
	if sel["default"] != "节点" {
		t.Fatalf("selector 的默认应跟路由器此刻的选择: %+v", sel)
	}
	route, _ := out["route"].(map[string]any)
	if route["auto_detect_interface"] != true {
		t.Fatalf("应开 auto_detect_interface: %+v", route)
	}
	rules, _ := route["rules"].([]any)
	// 只对路由器自己的入站生效的规则删掉(dns-in 那条和 tun-in 那条),两条入站都有的那条留着
	if len(rules) != 2 {
		t.Fatalf("入站规则应删掉两条,剩 %d: %+v", len(rules), rules)
	}
	sets, _ := route["rule_set"].([]any)
	paths := map[string]string{}
	for _, it := range sets {
		m, _ := it.(map[string]any)
		tag, _ := m["tag"].(string)
		paths[tag], _ = m["path"].(string)
	}
	if paths["geosite-cn"] != "rulesets/geosite-cn.srs" || paths["list-0123abcd"] != "rulesets/list-0123abcd.srs" {
		t.Fatalf("本地规则集路径: %+v", paths)
	}
	if paths["obflip-0123456789ab"] != "flip/obflip-0123456789ab.json" {
		t.Fatalf("热切换开关文件: %+v", paths)
	}
	if paths["obnode-direct"] != "rulesets/obnode-direct.json" {
		t.Fatalf("节点直连规则集: %+v", paths)
	}
	if len(flags) != 1 || flags[0].Tag != "obflip-0123456789ab" || flags[0].Selector != "国内" || !flags[0].On {
		t.Fatalf("flags: %+v", flags)
	}
	if len(ruleSets) != 2 || ruleSets[0] != "geosite-cn" || ruleSets[1] != "list-0123abcd" {
		t.Fatalf("ruleSets: %+v", ruleSets)
	}
	// 不改入参
	if cfg["route"].(map[string]any)["auto_detect_interface"] != nil {
		t.Fatal("不该改到入参")
	}
}

// 入口旁路 / 白名单的动态集只在 auto_redirect 下生成:出现了就是补丁漏了,直接报错(对齐上游抛错)。
func TestTemplateRejectsEntryDynamicSets(t *testing.T) {
	for _, tag := range []string{"obflip-byp-geoip-us", "obflip-need-all"} {
		cfg := map[string]any{"route": map[string]any{
			"rule_set": []any{map[string]any{"type": "local", "tag": tag, "path": "/x"}},
		}}
		if _, _, _, err := Template(cfg, TemplateOptions{}); err == nil {
			t.Fatalf("%s 应报错", tag)
		}
	}
}

// 两份节点直连规则集的内容:没有地址时是空规则集。
func TestNodeDirectSources(t *testing.T) {
	got := NodeDirectSources(map[string]any{
		"domains": []any{"hk.example"},
		"cidrs":   []any{"1.2.3.4/32"},
	})
	raw, _ := json.Marshal(got)
	want := `{"obnode-direct":{"rules":[{"domain":["hk.example"]}],"version":3},"obnode-direct-ip":{"rules":[{"ip_cidr":["1.2.3.4/32"]}],"version":3}}`
	if string(raw) != want {
		t.Fatalf("\n得到 %s\n想要 %s", raw, want)
	}
	empty := NodeDirectSources(nil)
	raw, _ = json.Marshal(empty)
	if string(raw) != `{"obnode-direct":{"rules":[],"version":3},"obnode-direct-ip":{"rules":[],"version":3}}` {
		t.Fatalf("没有地址时: %s", raw)
	}
}

// 开关 tag 只由站点集 id(没有就用名字)算,改名不变、调序不变;对齐上游 flipFlagTag。
func TestFlipTagStable(t *testing.T) {
	a := FlipTag("p1", "国内")
	if a != FlipTag("p1", "改过名") {
		t.Fatal("按 id 算,改名不该变")
	}
	if a == FlipTag("", "国内") {
		t.Fatal("没有 id 时按名字算")
	}
	if len(a) != len("obflip-")+12 {
		t.Fatalf("长度: %s", a)
	}
}
