package system

import (
	"context"
	"os"
	"strings"
	"testing"
)

// fakeFirewall 是一个只有 firewall 配置的假 uci + nft。
type fakeFirewall struct {
	sections   map[string]map[string]string
	calls      []string
	reloadCode int
	reloadOut  string
	nftOutput  string
}

func newFakeFirewall() *fakeFirewall {
	return &fakeFirewall{sections: map[string]map[string]string{}}
}

func (f *fakeFirewall) run(_ context.Context, name string, args ...string) (RunResult, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	switch name {
	case "uci":
		a := args
		if len(a) > 0 && a[0] == "-q" {
			a = a[1:]
		}
		if len(a) == 0 {
			return RunResult{Code: 1}, nil
		}
		switch a[0] {
		case "show":
			if len(a) < 2 {
				return RunResult{Code: 1}, nil
			}
			if a[1] != "firewall" {
				opts, ok := f.sections[a[1]]
				if !ok {
					return RunResult{Code: 1}, nil
				}
				var b strings.Builder
				b.WriteString(a[1] + "=rule\n")
				for k, v := range opts {
					b.WriteString(a[1] + "." + k + "='" + v + "'\n")
				}
				return RunResult{Stdout: b.String()}, nil
			}
			var b strings.Builder
			for sec, opts := range f.sections {
				b.WriteString(sec + "=rule\n")
				for k, v := range opts {
					b.WriteString(sec + "." + k + "='" + v + "'\n")
				}
			}
			return RunResult{Stdout: b.String()}, nil
		case "delete":
			sec := a[1]
			if _, ok := f.sections[sec]; ok {
				delete(f.sections, sec)
			}
			return RunResult{}, nil
		case "set":
			kv := strings.SplitN(a[1], "=", 2)
			idx := strings.LastIndex(kv[0], ".")
			if idx < 0 {
				f.sections[kv[0]] = map[string]string{}
				return RunResult{}, nil
			}
			sec, key := kv[0][:idx], kv[0][idx+1:]
			if f.sections[sec] == nil {
				f.sections[sec] = map[string]string{}
			}
			f.sections[sec][key] = kv[1]
			return RunResult{}, nil
		case "commit":
			return RunResult{}, nil
		}
		return RunResult{Code: 1}, nil
	case "/etc/init.d/firewall":
		return RunResult{Code: f.reloadCode, Stdout: f.reloadOut}, nil
	case "nft":
		return RunResult{Stdout: f.nftOutput}, nil
	}
	return RunResult{Code: 127}, nil
}

func (f *fakeFirewall) reloads() int {
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "/etc/init.d/firewall reload") {
			n++
		}
	}
	return n
}

func (f *fakeFirewall) svc() *Services { return &Services{Kind: InitOpenWrt, Run: f.run} }

// 六类规则一次写齐,只 reload 一次;第二次一条都不改。
func TestApplyFirewallWritesOnce(t *testing.T) {
	f := newFakeFirewall()
	s := f.svc()
	spec := FirewallSpec{
		PanelPort: 2026,
		TunDevice: "openbox-tun",
		IPv6Block: true,
		Servers: []map[string]any{
			{"id": "s1", "name": "朋友", "protocol": "shadowsocks", "port": float64(8388)},
			{"id": "m1", "name": "局域网", "protocol": "mixed", "port": float64(7080)},
		},
	}
	res, err := s.ApplyFirewall(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changed) != 6 || !res.Reloaded {
		t.Fatalf("%+v", res)
	}
	if f.reloads() != 1 {
		t.Fatalf("只该 reload 一次: %v", f.calls)
	}
	if got := f.sections[firewallPanelSection]["dest_port"]; got != "2026" {
		t.Fatalf("面板端口 %q", got)
	}
	if got := f.sections[firewallDNSSection]["dest_port"]; got != "7853" {
		t.Fatalf("DNS 端口 %q", got)
	}
	if got := f.sections[firewallTunFwdSection]["device"]; got != "openbox-tun" {
		t.Fatalf("tun forward %q", f.sections[firewallTunFwdSection])
	}
	if got := f.sections[firewallTunInSection]["direction"]; got != "in" {
		t.Fatalf("tun input %q", f.sections[firewallTunInSection])
	}
	if got := f.sections[firewallV6BlockSection]["target"]; got != "REJECT" {
		t.Fatalf("v6 拦截 %q", f.sections[firewallV6BlockSection])
	}
	// 共享网络:SS 是 tcp+udp,mixed 不放 WAN(一个没认证的明文代理开到公网就是给全世界开出口)
	ss := f.sections["firewall.openbox_srv_s1"]
	if ss["proto"] != "tcp udp" || ss["dest_port"] != "8388" || ss["src"] != "wan" {
		t.Fatalf("SS 放行 %q", ss)
	}
	if _, ok := f.sections["firewall.openbox_srv_m1"]; ok {
		t.Fatal("mixed 不该放行 WAN")
	}

	f.calls = nil
	res, err = s.ApplyFirewall(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changed) != 0 || f.reloads() != 0 {
		t.Fatalf("已经一致时不该再动: %+v %v", res, f.calls)
	}
}

// 关掉 IPv6、没有 tun:两条规则删掉。
func TestApplyFirewallRemovesDisabledRules(t *testing.T) {
	f := newFakeFirewall()
	s := f.svc()
	if _, err := s.ApplyFirewall(context.Background(), FirewallSpec{PanelPort: 2026, TunDevice: "openbox-tun", IPv6Block: true}); err != nil {
		t.Fatal(err)
	}
	res, err := s.ApplyFirewall(context.Background(), FirewallSpec{PanelPort: 2026})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changed) != 3 { // tun_forward / tun_input / v6block
		t.Fatalf("%+v", res)
	}
	if _, ok := f.sections[firewallV6BlockSection]; ok {
		t.Fatal("v6 规则应被删掉")
	}
}

// 服务器下线:对应的 WAN 放行要删掉。
func TestApplyFirewallRemovesStaleServerRules(t *testing.T) {
	f := newFakeFirewall()
	s := f.svc()
	keep := map[string]any{"id": "a", "name": "A", "protocol": "vless", "port": float64(443)}
	gone := map[string]any{"id": "b-2", "name": "B", "protocol": "tuic", "port": float64(8443)}
	if _, err := s.ApplyFirewall(context.Background(), FirewallSpec{PanelPort: 2026, Servers: []map[string]any{keep, gone}}); err != nil {
		t.Fatal(err)
	}
	if f.sections["firewall.openbox_srv_b_2"]["proto"] != "udp" {
		t.Fatalf("tuic 是 UDP: %q", f.sections["firewall.openbox_srv_b_2"])
	}
	if _, err := s.ApplyFirewall(context.Background(), FirewallSpec{PanelPort: 2026, Servers: []map[string]any{keep}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.sections["firewall.openbox_srv_b_2"]; ok {
		t.Fatal("停用的服务器,放行规则要删掉")
	}
	if _, ok := f.sections["firewall.openbox_srv_a"]; !ok {
		t.Fatal("还在用的不能动")
	}
}

// reload 非 0,但规则确实在内核里(别的软件包的坏配置段让它非 0):只当警告,不挡部署。
func TestCommitFirewallToleratesReloadFailureWhenRulesInEffect(t *testing.T) {
	f := newFakeFirewall()
	f.reloadCode = 1
	f.reloadOut = "Ruleset contains a broken include from another package"
	f.nftOutput = `chain forward {
		tcp dport 2026 counter accept comment "!fw4: Open-Box Panel (LAN)"
	}`
	f.sections[firewallPanelSection] = map[string]string{
		"name": "Open-Box Panel (LAN)", "src": "lan", "proto": "tcp", "dest_port": "2026", "target": "ACCEPT",
	}
	if err := f.svc().CommitFirewall(context.Background()); err != nil {
		t.Fatalf("规则已生效时不该报错: %v", err)
	}
}

// reload 非 0、规则也没生效:如实报错。
func TestCommitFirewallReportsReloadFailure(t *testing.T) {
	f := newFakeFirewall()
	f.reloadCode = 1
	f.nftOutput = "table inet fw4 { }"
	f.sections[firewallPanelSection] = map[string]string{"name": "Open-Box Panel (LAN)", "dest_port": "2026"}
	if err := f.svc().CommitFirewall(context.Background()); err == nil {
		t.Fatal("规则没生效就该报错")
	}
}

// uci commit 失败(闪存写满会静默失败)直接报错。
func TestCommitFirewallReportsCommitFailure(t *testing.T) {
	svc := &Services{Kind: InitOpenWrt, Run: func(_ context.Context, name string, args ...string) (RunResult, error) {
		if name == "uci" && len(args) > 0 && args[0] == "commit" {
			return RunResult{Code: 1, Stderr: "I/O error"}, nil
		}
		return RunResult{}, nil
	}}
	if err := svc.CommitFirewall(context.Background()); err == nil || !strings.Contains(err.Error(), "I/O error") {
		t.Fatalf("%v", err)
	}
}

// 回滚只撤代理相关规则,面板 LAN 放行必须留着(否则用户回不到恢复界面)。
func TestRemoveProxyFirewallRulesKeepsPanel(t *testing.T) {
	f := newFakeFirewall()
	s := f.svc()
	spec := FirewallSpec{PanelPort: 2026, TunDevice: "openbox-tun", IPv6Block: true,
		Servers: []map[string]any{{"id": "a", "name": "A", "protocol": "vless", "port": float64(443)}}}
	if _, err := s.ApplyFirewall(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveProxyFirewallRules(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.sections[firewallPanelSection]; !ok {
		t.Fatal("面板放行不能删")
	}
	for _, sec := range []string{firewallV6BlockSection, firewallTunFwdSection, firewallTunInSection, firewallDNSSection, "firewall.openbox_srv_a"} {
		if _, ok := f.sections[sec]; ok {
			t.Fatalf("%s 应被删掉", sec)
		}
	}
}

// Debian / Docker 没有 fw4:一条都不写。
func TestApplyFirewallSkipsNonOpenWrt(t *testing.T) {
	f := newFakeFirewall()
	s := &Services{Kind: InitSystemd, Run: f.run}
	res, err := s.ApplyFirewall(context.Background(), FirewallSpec{PanelPort: 2026, IPv6Block: true})
	if err != nil || len(res.Changed) != 0 || len(f.calls) != 0 {
		t.Fatalf("%+v %v %v", res, err, f.calls)
	}
}

// IPv6 关着时:第一次写规则并 reload,第二次什么都不做;打开就删掉。
func TestEnsureIPv6Block(t *testing.T) {
	f := newFakeFirewall()
	s := f.svc()
	changed, err := s.EnsureIPv6Block(context.Background(), true)
	if err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	if got := f.sections[firewallV6BlockSection]; got["family"] != "ipv6" || got["target"] != "REJECT" {
		t.Fatalf("%q", got)
	}
	if f.reloads() != 1 {
		t.Fatalf("应当 reload 一次: %v", f.calls)
	}
	f.calls = nil
	if changed, err = s.EnsureIPv6Block(context.Background(), true); err != nil || changed || f.reloads() != 0 {
		t.Fatalf("已经一致时不该动: %v %v %v", changed, err, f.calls)
	}
	if changed, err = s.EnsureIPv6Block(context.Background(), false); err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	if _, ok := f.sections[firewallV6BlockSection]; ok {
		t.Fatal("应删掉")
	}
}

// 非法的 tun 接口名不写进 uci(名字会拼进选项)。
func TestApplyFirewallRejectsBadTunName(t *testing.T) {
	f := newFakeFirewall()
	if _, err := f.svc().ApplyFirewall(context.Background(), FirewallSpec{PanelPort: 2026, TunDevice: "a b;rm -rf /"}); err == nil {
		t.Fatal("非法接口名应当被拒绝")
	}
	if len(f.sections) != 0 {
		t.Fatalf("拒绝时不该写任何规则: %v", f.sections)
	}
}

// 给 init 脚本的那份受管规则:uci import 认的格式,且只含这次真正想要的段。
func TestApplyFirewallWritesStartupConf(t *testing.T) {
	f := newFakeFirewall()
	path := t.TempDir() + "/firewall-startup.conf"
	spec := FirewallSpec{PanelPort: 2026, TunDevice: "openbox-tun", StartupFile: path}
	if _, err := f.svc().ApplyFirewall(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{
		"config rule 'openbox_panel'",
		"\toption dest_port '2026'",
		"config rule 'openbox_dns'",
		"\toption dest_port '7853'",
		"config rule 'openbox_tun_forward'",
		"\toption device 'openbox-tun'",
		"config rule 'openbox_tun_input'",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺 %q:/n%s", want, text)
		}
	}
	if strings.Contains(text, "openbox_v6block") {
		t.Fatalf("IPv6 开着时不该有拦截规则:\n%s", text)
	}
}

// ---- 与上游 firewall.test.mjs 逐条对跑的用例 ----

// 上游 ensureRule 只比 desired 里的选项:段里多一个旧版本留下的 option 也算「已经是目标状态」,
// 不重写、不 commit、不 reload。
func TestEnsureFirewallRuleIgnoresExtraOptions(t *testing.T) {
	f := newFakeFirewall()
	f.sections[firewallPanelSection] = map[string]string{
		"name": "Open-Box Panel (LAN)", "src": "lan", "proto": "tcp",
		"dest_port": "2026", "target": "ACCEPT",
		"stale_option": "1", // 旧版本留下的
	}
	changed, err := f.svc().ensureFirewallRule(context.Background(), firewallPanelSection, panelLanRule(2026))
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("多出来的选项不该触发重写")
	}
	if len(f.calls) != 1 { // 只有读那一次
		t.Fatalf("不该有任何写操作: %v", f.calls)
	}
}

// 删除总是发一次 uci -q delete(幂等、便宜),但段本来就不存在时不算「变了」。
func TestEnsureFirewallRuleAlwaysDeletes(t *testing.T) {
	f := newFakeFirewall()
	changed, err := f.svc().ensureFirewallRule(context.Background(), firewallDNSSection, nil)
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("段不存在时不该算变了")
	}
	found := false
	for _, c := range f.calls {
		if c == "uci -q delete "+firewallDNSSection {
			found = true
		}
	}
	if !found {
		t.Fatalf("应当照样发一次 delete: %v", f.calls)
	}
}

// 六条规则的选项集与上游逐字一致(名字也一致,initd / 卸载脚本按名字对)。
func TestFirewallRuleOptionsMatchUpstream(t *testing.T) {
	ctx := context.Background()
	f := newFakeFirewall()
	s := f.svc()
	spec := FirewallSpec{PanelPort: 2026, TunDevice: "tun0", IPv6Block: true}
	if _, err := s.ApplyFirewall(ctx, spec); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]string{
		firewallPanelSection:   {"name": "Open-Box Panel (LAN)", "src": "lan", "proto": "tcp", "dest_port": "2026", "target": "ACCEPT"},
		firewallDNSSection:     {"name": "Open-Box DNS (LAN)", "src": "lan", "proto": "tcp udp", "dest_port": "7853", "target": "ACCEPT"},
		firewallTunFwdSection:  {"name": "Open-Box TUN (LAN)", "src": "lan", "dest": "*", "device": "tun0", "direction": "out", "proto": "all", "target": "ACCEPT"},
		firewallTunInSection:   {"name": "Open-Box TUN (input)", "src": "*", "device": "tun0", "direction": "in", "proto": "all", "target": "ACCEPT"},
		firewallV6BlockSection: {"name": "Open-Box Block IPv6 Leak", "src": "lan", "dest": "wan", "family": "ipv6", "target": "REJECT"},
	}
	for section, opts := range want {
		got := f.sections[section]
		if len(got) != len(opts) {
			t.Fatalf("%s 选项集不对(多/少): %v", section, got)
		}
		for k, v := range opts {
			if got[k] != v {
				t.Fatalf("%s.%s = %q,上游是 %q", section, k, got[k], v)
			}
		}
	}
	// input 规则没有 dest(上游测试专门盯着这一条)
	if _, ok := f.sections[firewallTunInSection]["dest"]; ok {
		t.Fatal("input 规则不该有 dest")
	}
}

// 共享网络:每台一条,SS「tcp udp」、HY2「udp」、mixed 不放 WAN,全部改完只 commit + reload 一次。
func TestServerFirewallRulesProtos(t *testing.T) {
	f := newFakeFirewall()
	spec := FirewallSpec{Servers: []map[string]any{
		{"id": "ab-1", "name": "SS", "protocol": "shadowsocks", "port": float64(8388)},
		{"id": "hy", "name": "HY", "protocol": "hysteria2", "port": float64(8446)},
		{"id": "mx", "name": "MX", "protocol": "mixed", "port": float64(7080)},
		{"id": "off", "name": "停用的", "protocol": "ss", "port": float64(1234), "enabled": false},
	}}
	if _, err := f.svc().ApplyFirewall(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	ss := f.sections["firewall.openbox_srv_ab_1"]
	if ss["proto"] != "tcp udp" || ss["dest_port"] != "8388" || ss["src"] != "wan" || ss["name"] != "Open-Box Share SS" {
		t.Fatalf("SS 放行 %v", ss)
	}
	hy := f.sections["firewall.openbox_srv_hy"]
	if hy["proto"] != "udp" || hy["dest_port"] != "8446" {
		t.Fatalf("HY2 放行 %v", hy)
	}
	if _, ok := f.sections["firewall.openbox_srv_mx"]; ok {
		t.Fatal("mixed 不该放行 WAN")
	}
	if _, ok := f.sections["firewall.openbox_srv_off"]; ok {
		t.Fatal("停用的服务器不该放行")
	}
	if f.reloads() != 1 {
		t.Fatalf("只该 reload 一次: %v", f.calls)
	}
}

// reload 报非 0,uci 里是 2027、内核里还是 2026(改了端口没落地):必须报错,不能只看名字。
func TestCommitFirewallReloadFailureOnStalePort(t *testing.T) {
	f := newFakeFirewall()
	f.reloadCode, f.reloadOut = 1, "fw4: syntax error"
	f.sections[firewallPanelSection] = map[string]string{
		"name": "Open-Box Panel (LAN)", "src": "lan", "proto": "tcp", "dest_port": "2027", "target": "ACCEPT",
	}
	f.nftOutput = `tcp dport 2026 counter packets 3 bytes 180 accept comment "!fw4: Open-Box Panel (LAN)"`
	err := f.svc().CommitFirewall(context.Background())
	if err == nil {
		t.Fatal("端口没落地时不能当成已生效")
	}
}

// 读不到 nft(没装 / 输出为空):看不见就按失败处理,不放行。
func TestCommitFirewallReloadFailureWithoutNFT(t *testing.T) {
	f := newFakeFirewall()
	f.reloadCode, f.reloadOut = 1, "fw4: I/O error"
	f.sections[firewallDNSSection] = map[string]string{
		"name": "Open-Box DNS (LAN)", "src": "lan", "proto": "tcp udp", "dest_port": "7853", "target": "ACCEPT",
	}
	f.nftOutput = ""
	if err := f.svc().CommitFirewall(context.Background()); err == nil {
		t.Fatal("读不到 nft 时应当报错")
	}
}

// removeProxyRules 保留面板放行,DNS / tun / v6 / 共享网络全删,并且无条件 commit + reload 一次。
func TestRemoveProxyFirewallRulesDeletesAllProxyRules(t *testing.T) {
	f := newFakeFirewall()
	f.sections[firewallPanelSection] = map[string]string{"dest_port": "2026"}
	f.sections[firewallDNSSection] = map[string]string{"dest_port": "7853"}
	f.sections[firewallTunFwdSection] = map[string]string{"device": "tun0"}
	f.sections[firewallTunInSection] = map[string]string{"device": "tun0"}
	f.sections[firewallV6BlockSection] = map[string]string{"target": "REJECT"}
	f.sections["firewall.openbox_srv_x"] = map[string]string{"dest_port": "8388"}
	if err := f.svc().RemoveProxyFirewallRules(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, sec := range []string{firewallDNSSection, firewallTunFwdSection, firewallTunInSection, firewallV6BlockSection, "firewall.openbox_srv_x"} {
		if _, ok := f.sections[sec]; ok {
			t.Fatalf("%s 应当删掉", sec)
		}
	}
	if _, ok := f.sections[firewallPanelSection]; !ok {
		t.Fatal("面板放行不能删(回滚后用户还得能进来)")
	}
	if f.reloads() != 1 {
		t.Fatalf("应当 reload 一次: %v", f.calls)
	}
}

// 卸载用的 removeOpenBoxRules 连面板放行一起删。
func TestRemoveAllFirewallRulesDeletesPanel(t *testing.T) {
	f := newFakeFirewall()
	f.sections[firewallPanelSection] = map[string]string{"dest_port": "2026"}
	f.sections[firewallV6BlockSection] = map[string]string{"target": "REJECT"}
	if err := f.svc().RemoveAllFirewallRules(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.sections[firewallPanelSection]; ok {
		t.Fatal("面板放行也要删")
	}
	if f.reloads() != 1 {
		t.Fatalf("应当 reload 一次: %v", f.calls)
	}
}
