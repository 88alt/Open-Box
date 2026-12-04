package mihomo

import (
	"context"
	"os"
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
	fs := newMemFS()
	res, err := BuildConfig(context.Background(), minimalInput(), BuildDeps{
		FS: fs, Compiler: NewCompiler(minimalCall(t).call),
		RulesDir: "/d/mihomo/rules", MihomoDir: "/d/mihomo",
	})
	if err != nil {
		t.Fatal(err)
	}
	yaml, err := MarshalYAML(res.Config)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(yaml), flipSetMarker) || strings.Contains(res.Entry, flipSetMarker) {
		t.Errorf("配置 / 入口 nft 里出现了 sing-box 的 flip 集合")
	}
	if len(fs.files) == 0 {
		t.Log("这次装配没写文件,只校验了内存里的配置")
	}
	for path, data := range fs.files {
		if strings.Contains(string(data), flipSetMarker) {
			t.Errorf("%s 里出现了 sing-box 的 flip 集合", path)
		}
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
