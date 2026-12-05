package system

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
)

// 装了、status 说在跑 → 报冲突;装了没跑不算;没装的一条命令都不跑。
func TestFindConflictsOpenWrt(t *testing.T) {
	var ran []string
	installed := map[string]bool{
		"/etc/init.d/openclash": true, "/etc/init.d/passwall": true,
		"/etc/init.d/nikki": true, "/etc/init.d/sing-box": true,
	}
	run := func(_ context.Context, name string, args ...string) (RunResult, error) {
		ran = append(ran, name+" "+strings.Join(args, " "))
		if name == "/etc/init.d/openclash" || name == "/etc/init.d/nikki" {
			return RunResult{Stdout: "running"}, nil
		}
		return RunResult{Code: 1}, nil
	}
	d := &ConflictDetector{
		Svc:    &Services{Kind: InitOpenWrt, Run: run},
		Exists: func(p string) bool { return installed[p] },
	}
	got, err := d.Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (Conflict{"openclash", "OpenClash", true}) || got[1].ID != "nikki" {
		t.Fatalf("%+v", got)
	}
	// 只问装了的三个,而且只问 status(不动任何东西);没装的 homeproxy 一条命令都不跑。
	// 有一个 status 说没跑,于是按上游的做法读一次进程表(多一条 sh -c 的调用)。
	statusCalls := 0
	for _, r := range ran {
		if strings.HasSuffix(r, " status") {
			statusCalls++
		} else if !strings.HasPrefix(r, "sh -c ") {
			t.Errorf("不该跑的命令: %s", r)
		}
	}
	if statusCalls != 3 {
		t.Fatalf("应只查装了的那三个: %v", ran)
	}
}

// 「active with no instances」(崩溃后 procd 放弃重启)不算在跑。
func TestFindConflictsIgnoresNoInstances(t *testing.T) {
	run := func(_ context.Context, name string, _ ...string) (RunResult, error) {
		if name == "/etc/init.d/openclash" {
			return RunResult{Stdout: "running with no instances"}, nil
		}
		return RunResult{Stdout: "running"}, nil
	}
	d := &ConflictDetector{
		Svc:    &Services{Kind: InitOpenWrt, Run: run},
		Exists: func(p string) bool { return p == "/etc/init.d/openclash" || p == "/etc/init.d/nikki" },
	}
	got, _ := d.Find(context.Background())
	if len(got) != 1 || got[0].ID != "nikki" {
		t.Fatalf("%+v", got)
	}
}

// status 说没跑,但进程表里有插件的运行目录 → 照样算冲突(PassWall 自己起进程,init.d 认不出)。
func TestFindConflictsFallsBackToProcesses(t *testing.T) {
	run := func(_ context.Context, name string, _ ...string) (RunResult, error) {
		if name == "sh" {
			return RunResult{Stdout: "/tmp/etc/passwall/bin/sing-box\n-n\n"}, nil
		}
		return RunResult{Code: 1}, nil
	}
	d := &ConflictDetector{
		Svc:    &Services{Kind: InitOpenWrt, Run: run},
		Exists: func(p string) bool { return p == "/etc/init.d/passwall" || p == "/etc/init.d/openclash" },
	}
	got, _ := d.Find(context.Background())
	if len(got) != 1 || got[0].ID != "passwall" {
		t.Fatalf("%+v", got)
	}
}

// 只匹配运行目录,不认脚本目录:插件关着时它的界面脚本也会从 /usr/share/passwall 跑。
func TestFindConflictsIgnoresScriptDir(t *testing.T) {
	run := func(_ context.Context, name string, _ ...string) (RunResult, error) {
		if name == "sh" {
			return RunResult{Stdout: "/bin/sh\n/usr/share/passwall/app.sh\n"}, nil
		}
		return RunResult{Code: 1}, nil
	}
	d := &ConflictDetector{
		Svc:    &Services{Kind: InitOpenWrt, Run: run},
		Exists: func(p string) bool { return p == "/etc/init.d/passwall" },
	}
	if got, _ := d.Find(context.Background()); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
}

// 一台插件都没装:一条命令都不跑。
func TestFindConflictsNothingInstalled(t *testing.T) {
	ran := 0
	run := func(_ context.Context, _ string, _ ...string) (RunResult, error) {
		ran++
		return RunResult{}, nil
	}
	d := &ConflictDetector{Svc: &Services{Kind: InitOpenWrt, Run: run}, Exists: func(string) bool { return false }}
	if got, err := d.Find(context.Background()); err != nil || len(got) != 0 || ran != 0 {
		t.Fatalf("%+v %v %d", got, err, ran)
	}
}

// Debian / Docker 没有这些 init 脚本:什么都不报。
func TestFindConflictsNonOpenWrt(t *testing.T) {
	ran := 0
	run := func(_ context.Context, _ string, _ ...string) (RunResult, error) { ran++; return RunResult{}, nil }
	d := &ConflictDetector{Svc: &Services{Kind: InitSystemd, Run: run}, Exists: func(string) bool { return true }}
	if got, _ := d.Find(context.Background()); len(got) != 0 || ran != 0 {
		t.Fatalf("%+v %d", got, ran)
	}
}

func TestFindConflictsNilDetector(t *testing.T) {
	for _, d := range []*ConflictDetector{nil, {}, {Svc: &Services{Kind: InitNone}}} {
		if got, err := d.Find(context.Background()); err != nil || len(got) != 0 {
			t.Fatalf("%+v %v", got, err)
		}
	}
}

// 查询被取消:把取消错误带出去,不吞。
func TestFindConflictsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	run := func(context.Context, string, ...string) (RunResult, error) { cancel(); return RunResult{}, ctx.Err() }
	d := &ConflictDetector{Svc: &Services{Kind: InitOpenWrt, Run: run}, Exists: func(string) bool { return true }}
	if _, err := d.Find(ctx); err == nil {
		t.Fatal("取消时应当返回错误")
	}
}

// ---- 与上游 conflicts.test.mjs 逐条对跑的用例 ----

// 清单就是六个已知插件(顺序即返回顺序),每个都按 init 脚本认。
func TestConflictKnownServicesMatchUpstream(t *testing.T) {
	want := []string{"openclash", "nikki", "passwall", "passwall2", "shadowsocksr", "homeproxy"}
	if len(ConflictKnownServices) != len(want) {
		t.Fatalf("清单条数 %d", len(ConflictKnownServices))
	}
	for i, c := range ConflictKnownServices {
		if c.ID != want[i] {
			t.Fatalf("第 %d 条是 %q,上游是 %q", i, c.ID, want[i])
		}
		if !strings.HasPrefix(c.Initd, "/etc/init.d/") {
			t.Fatalf("%s 的 initd = %q", c.ID, c.Initd)
		}
		if c.Process == nil {
			t.Fatalf("%s 没有进程正则", c.ID)
		}
	}
}

// 运行目录才认:关着时插件界面 / 定时任务临时跑的脚本目录(/usr/share/passwall)不算;
// 旧版的 /var/etc 也算;PassWall2 归 PassWall2;Open-Box 自己的 sing-box 不算。
func TestConflictProcessPatternsMatchUpstream(t *testing.T) {
	find := func(id string) *regexp.Regexp {
		for _, c := range ConflictKnownServices {
			if c.ID == id {
				return c.Process
			}
		}
		t.Fatalf("没有 %s", id)
		return nil
	}
	passwall := find("passwall")
	for _, c := range []struct {
		path string
		want bool
	}{
		{"/tmp/etc/passwall/bin/xray", true},
		{"/var/etc/passwall/haproxy.cfg", true},
		{"/usr/share/passwall/subscribe.lua", false},
		{"/tmp/etc/passwall2/bin/xray", false},
	} {
		if got := passwall.MatchString(c.path); got != c.want {
			t.Errorf("passwall 正则对 %q = %v", c.path, got)
		}
	}
	if !find("passwall2").MatchString("/tmp/etc/passwall2/bin/xray") {
		t.Error("passwall2 该认出自己")
	}
	if !find("homeproxy").MatchString("/var/run/homeproxy/sing-box-c.json") {
		t.Error("homeproxy 该认出自己")
	}
	if !find("shadowsocksr").MatchString("/var/etc/ssrplus/tcp-only-ssr-retcp.json") {
		t.Error("shadowsocksr 该认出 ssrplus")
	}
	for _, c := range ConflictKnownServices {
		if c.Process.MatchString("/opt/open-box/bin/sing-box") {
			t.Errorf("%s 把 Open-Box 自己当成冲突了", c.ID)
		}
	}
}

// 装了但 status 说 Syntax(退出码非 0)→ 不算在跑;进程表只读一次(#426)。
func TestFindConflictsProcessTableReadOnce(t *testing.T) {
	shCalls := 0
	run := func(_ context.Context, name string, args ...string) (RunResult, error) {
		if name == "sh" {
			shCalls++
			return RunResult{Stdout: "/sbin/procd\n/tmp/etc/passwall/bin/sing-box\n/opt/open-box/bin/sing-box\n"}, nil
		}
		return RunResult{Code: 1, Stdout: "Syntax: /etc/init.d/passwall [command]"}, nil
	}
	d := &ConflictDetector{
		Svc: &Services{Kind: InitOpenWrt, Run: run},
		Exists: func(p string) bool {
			return p == "/etc/init.d/passwall" || p == "/etc/init.d/passwall2" || p == "/etc/init.d/openclash"
		},
	}
	got, err := d.Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "passwall" {
		t.Fatalf("%+v", got)
	}
	if shCalls != 1 {
		t.Fatalf("进程表该只读一次,读了 %d 次", shCalls)
	}
}

// 谁占着 53:上游 netstat 那份样例 —— dnsmasq 是自己人,22 端口的不算。
func TestDetectDNSHoldersNetstatUpstreamCase(t *testing.T) {
	netstat := strings.Join([]string{
		"Active Internet connections (only servers)",
		"udp        0      0 0.0.0.0:53              0.0.0.0:*                           2531/AdGuardHome",
		"tcp        0      0 127.0.0.1:53            0.0.0.0:*               LISTEN      1102/dnsmasq",
		"tcp        0      0 0.0.0.0:22              0.0.0.0:*               LISTEN      900/dropbear",
	}, "\n")
	svc := &Services{Kind: InitOpenWrt, Run: func(_ context.Context, name string, _ ...string) (RunResult, error) {
		if name == "ss" {
			return RunResult{Code: 1, Stderr: "not found"}, nil
		}
		return RunResult{Stdout: netstat}, nil
	}}
	got := svc.DetectDNSHolders(context.Background())
	if len(got) != 1 || got[0].Process != "AdGuardHome" {
		t.Fatalf("%+v", got)
	}
}

// ss 的写法:users:(("AdGuardHome",pid=2531,fd=7))。
func TestDetectDNSHoldersSSUpstreamCase(t *testing.T) {
	ssOut := `udp   UNCONN 0  0   0.0.0.0:53   0.0.0.0:*    users:(("AdGuardHome",pid=2531,fd=7))`
	svc := &Services{Kind: InitOpenWrt, Run: func(_ context.Context, name string, _ ...string) (RunResult, error) {
		if name == "ss" {
			return RunResult{Stdout: ssOut}, nil
		}
		return RunResult{Code: 1}, nil
	}}
	if got := svc.DetectDNSHolders(context.Background()); len(got) != 1 || got[0].Process != "AdGuardHome" {
		t.Fatalf("%+v", got)
	}
}

// 两个命令都用不了:返回空,不能炸。
func TestDetectDNSHoldersBothMissing(t *testing.T) {
	svc := &Services{Kind: InitOpenWrt, Run: func(context.Context, string, ...string) (RunResult, error) {
		return RunResult{}, errors.New("no such command")
	}}
	if got := svc.DetectDNSHolders(context.Background()); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
}
