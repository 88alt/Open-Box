package mihomo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 双内核的入口机制方向相反,这里锁住「不要把 sing-box 的 flip 集合接到 mihomo 上」:
//
//   - sing-box:tun 的 route_address_set 列 obflip-need-all / -fakeip / -cidr / -<tag>,
//     nft prematch 是 `ip daddr != @inet4_route_address_set return`——只让集合内的目标进内核;
//   - mihomo:tun 全收(auto-route),入口 nft 反过来给「不该进内核」的终端 / 直连段打记号放走,
//     再加 tun 的 route-exclude-address-set 排除直连段。
//
// 把 obflip-need-* 接过来不会有任何好处:那些文件是 sing-box 的二进制 rule-set,而 mihomo 只认
// provider;一旦被当成「要进内核的集合」写进配置,还会把该进内核的目标在入口放走。
//
// 三层检查(产物 → 整份配置 → 源码),任何一层出现这些名字都算接错。

const flipSetMarker = "obflip"

// entryNftWorstCase 是最「满」的入口入参:自动重定向、局域网口、直连段、兜底保留段、
// 白名单端口、代理终端、假 IP 池、独立 DNS 端口全开,把 BuildEntryNft 的每条分支都走到。
func entryNftWorstCase() EntryNftInput {
	return EntryNftInput{
		Ports:            "22,80,443",
		PortsMode:        "whitelist",
		AutoRedirect:     true,
		LANIfaces:        []string{"br-lan"},
		DirectAnswered:   true,
		DirectIPCidrs:    []string{"1.2.3.0/24", "2001:db8::/32"},
		FallbackKeepIPv4: []string{"10.0.0.0/8"},
		TCPMss:           1400,
		TerminalDNS:      TerminalSet{IPs: []string{"192.168.1.50"}, Macs: []string{"aa:bb:cc:dd:ee:ff"}},
		DNSPort:          53,
		DNSV6:            true,
		FakeIPCidrs:      FakeIPCidrs{V4: []string{mihomoPoolV4, mihomoRejectV4}, V6: []string{mihomoPoolV6, mihomoRejectV6}},
		AdmitDNSPort:     mihomoAdmitDNSPort,
		ProxyTerminals:   TerminalSet{IPs: []string{"192.168.1.60"}, Macs: []string{"11:22:33:44:55:66"}},
		DNSUpstreamIPs:   []string{"223.5.5.5"},
		TunDNSAddresses:  defaultTunDNS,
		ProtectTunDNS:    true,
	}
}

// TestEntryNftNeverReferencesFlipSets 检查入口 nft 的产物。
func TestEntryNftNeverReferencesFlipSets(t *testing.T) {
	got := BuildEntryNft(entryNftWorstCase())
	if got == "" {
		t.Fatal("最满的入参应该产出入口 nft")
	}
	// 先确认这份入参确实产出了入口规则,否则「没有 obflip」是空断言。
	if !strings.Contains(got, "direct_ip4") || !strings.Contains(got, "fallback_keep4") {
		t.Fatalf("入参没走到直连段 / 兜底分支,断言失去意义:\n%s", got)
	}
	if strings.Contains(got, flipSetMarker) {
		t.Errorf("入口 nft 里出现了 sing-box 的 flip 集合:\n%s", got)
	}
}

// TestBuildConfigNeverReferencesFlipSets 检查整份配置与写到磁盘上的所有文件。
func TestBuildConfigNeverReferencesFlipSets(t *testing.T) {
	cases := []struct {
		name string
		// 自动重定向才会走「入口旁路 + 直连 IP 段」那条装配路径(emitGroups / bypassPlan / entryPlan),
		// 纯 TUN 只出终端的 DNS 改道。两条都跑一遍,免得只锁住了简单那一半。
		stub    stubCall
		profile func(map[string]any)
		// wantInEntry 说明这条 case 声称覆盖到的入口分支,产物里必须真有这些片段,
		// 否则「配置里没有 flip 集合」只是没扫到东西而已。
		wantInEntry []string
	}{
		{name: "纯 TUN", wantInEntry: []string{"terminal_dns"}},
		{
			name: "自动重定向 + 代理终端",
			stub: stubCall{
				"emitGroups": `{"publicTags":["n1"],"outbounds":[]}`,
				"bypassPlan": `{"enabled":false,"sets":[],"pending":[],"fakeIp":false,"reason":"桩"}`,
				"entryPlan":  `{"mode":"blacklist","reason":"桩","fakeIp":false,"needSets":[],"needCidrs":[],"directAnswer":false}`,
			},
			profile: func(p map[string]any) {
				// 有终端被指定走代理:入口要把它的来源 return 掉(不进旁路),这段规则里最容易混进集合名。
				p["clientRoutes"] = []any{
					map[string]any{"match": "ip", "outbound": "PROXY", "sources": []any{"192.168.1.50"}},
				}
			},
			wantInEntry: []string{"192.168.1.50"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub := minimalCall(t)
			for k, v := range c.stub {
				stub[k] = v
			}
			in := minimalInput()
			in.LanIfaces = []string{"br-lan"}
			in.Profile["tun"] = map[string]any{"stack": "mixed", "autoRedirect": c.name != "纯 TUN"}
			if c.profile != nil {
				c.profile(in.Profile)
			}
			fs := newMemFS()
			res, err := BuildConfig(context.Background(), in, BuildDeps{
				FS: fs, Compiler: NewCompiler(stub.call),
				RulesDir: "/d/mihomo/rules", MihomoDir: "/d/mihomo",
			})
			if err != nil {
				t.Fatal(err)
			}
			yaml, err := MarshalYAML(res.Config)
			if err != nil {
				t.Fatal(err)
			}
			if res.Entry == "" {
				t.Error("入口 nft 不该是空串,否则这条断言没有覆盖入口")
			}
			for _, want := range c.wantInEntry {
				if !strings.Contains(res.Entry, want) {
					t.Errorf("入口 nft 里没有 %q,这条 case 没覆盖到声称的分支:\n%s", want, res.Entry)
				}
			}
			if strings.Contains(string(yaml), flipSetMarker) || strings.Contains(res.Entry, flipSetMarker) {
				t.Errorf("配置 / 入口 nft 里出现了 sing-box 的 flip 集合")
			}
			for path, data := range fs.files {
				if strings.Contains(string(data), flipSetMarker) {
					t.Errorf("%s 里出现了 sing-box 的 flip 集合", path)
				}
			}
			t.Logf("写入文件 %d 份,入口 nft %d 字节", len(fs.files), len(res.Entry))
		})
	}
}

// TestMihomoSourceHasNoFlipSetLiterals 是源码层护栏:上面两条只能发现「已经进产物」的引用,
// 走不到的分支(比如某个白名单模式)仍然可能藏着一句拼接。这里直接查字符串字面量,
// 注释里说明「不要接 obflip」不算违规,所以只认带引号的形式。
func TestMihomoSourceHasNoFlipSetLiterals(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, lit := range []string{`"obflip`, "`" + `obflip`} {
			if strings.Contains(string(raw), lit) {
				t.Errorf("%s 里出现了 flip 集合名(%s):那套集合属于 sing-box tun 的 route_address_set,"+
					"mihomo 的入口方向相反,不该引用", name, lit)
			}
		}
	}
	if checked == 0 {
		t.Fatal("没扫到任何源文件,cwd 可能不对")
	}
}

// TestEntryBypassHasOneImplementation 锁住「两个内核的入口旁路只有一份实现」:
//
//	上游把这件事放在唯一的 system/native-bypass.mjs 里,部署时同一份结论既喂 sing-box 的
//	tun route_exclude_address_set,也喂 mihomo 的 route-exclude-address-set 与入口 nft。
//	main 把它放在 internal/entrybypass,mihomo 与 singbox 都只转调,不各写一份。
//
// 以前 sing-box 侧没有接这条链路,自己按「候选集合一律写满网段」实现;mihomo 侧扣得干净,于是同一个
// 档案在 mihomo 下正常、在 sing-box 下把 FakeIP 占位地址放走。两边一旦各写一份,这种分叉就会再出现。
func TestEntryBypassHasOneImplementation(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	bridge, checked := 0, 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		src := string(raw)
		if strings.Contains(src, "entrybypass.Build(") {
			bridge++
			if name != "entrybypass.go" {
				t.Errorf("%s 直接调了 entrybypass.Build;mihomo 只能经 BuildEntryBypass 转调(它负责补默认池)", name)
			}
		}
		// 本地又写一份区间 / 扣除实现,就是分叉的开始。
		for _, def := range []string{"func subtractRanges(", "func cidrsToRanges(", "func mergeRanges(", "func cidrsToFakeIP"} {
			if strings.Contains(src, def) {
				t.Errorf("%s 里又定义了一份网段运算(%s):入口旁路只能有 internal/entrybypass 一份", name, def)
			}
		}
	}
	if checked == 0 || bridge != 1 {
		t.Fatalf("扫描了 %d 个文件,转调点 %d 个;应当只有 entrybypass.go 这一处", checked, bridge)
	}
	// sing-box 侧必须经同一个包:ResolveBypass 是它唯一的入口。
	raw, err := os.ReadFile(filepath.Join("..", "singbox", "rulefiles.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "entrybypass.Build(") {
		t.Error("singbox 的 ResolveBypass 没有转调 entrybypass.Build,两个内核又分叉了")
	}
}
