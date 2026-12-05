package singbox

// 与上游 system/deploy.test.mjs 逐条对跑的用例,只覆盖这次验收的五个环节在部署流程里的落点:
// 冲突检测(第 1 步)、DNS 接管时机(第 5 步)、防火墙(第 6 步)、重启前预检(第 7 步)、
// 失败回滚语义(rollbackToDirect)。每条都对应上游同名场景。

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

// 冲突时不改系统:不写配置、不重启、提示里说是哪个代理工具。
func TestDeployConflictTouchesNothing(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Conflicts = func(context.Context) ([]string, error) { return []string{"OpenClash"}, nil }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageConflict {
		t.Fatalf("%+v", res)
	}
	if !strings.HasPrefix(res.Message, "检测到 OpenClash 正在运行。") {
		t.Fatalf("提示文案不对:%q", res.Message)
	}
	if ev.String() != "" {
		t.Fatalf("冲突时不该动服务: %s", ev)
	}
	if b, _ := os.ReadFile(d.configPath()); !strings.Contains(string(b), `"old"`) {
		t.Fatalf("冲突时不该写配置:%s", b)
	}
}

// 二进制在校验之后、重启之前消失 → 预检拦截:stage=start、归因到 sing-box、不尝试重启、回滚停内核。
//
// 二进制一开始就不在的话走不到这里:第 3 步的 sing-box check 就 ENOENT 了(上游同样如此),
// 所以用一个「校验时还在、预检时不在」的窗口来覆盖第 7 步。
func TestDeployPrecheckBinaryMissingStopsWithoutRestart(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	bin := d.SingBox
	d.Firewall = func(context.Context, string) error { return os.Remove(bin) }
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageStart {
		t.Fatalf("%+v", res)
	}
	if !strings.Contains(res.Message, "sing-box 二进制或配置文件缺失") {
		t.Fatalf("归因不对:%q", res.Message)
	}
	if strings.Contains(ev.String(), "restart") {
		t.Fatalf("二进制缺失时不该尝试重启: %s", ev)
	}
	if !strings.Contains(ev.String(), "stop") {
		t.Fatalf("预检失败也要回滚到直连(停内核): %s", ev)
	}
}

// tun 设备不存在且 modprobe 之后还没有 → 明说要装 kmod-tun,并回滚直连。
func TestDeployPrecheckTunMissingSaysInstallKmod(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Precheck = func(context.Context) error {
		return errors.New("系统没有 tun 设备（/dev/net/tun 不存在）,内核起不来。请安装 kmod-tun（opkg install kmod-tun）后重试")
	}
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageStart {
		t.Fatalf("%+v", res)
	}
	if !strings.Contains(res.Message, "kmod-tun") || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%q", res.Message)
	}
}

// 防火墙失败 → stage=error、回滚到直连(停内核 + 撤代理规则),不能报成功。
func TestDeployFirewallFailureIsFatal(t *testing.T) {
	ev := &events{}
	svc := recSvc(ev, true)
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Firewall = func(context.Context, string) error {
		return errors.New("firewall reload 失败(code 1):fw4: syntax error")
	}
	res := d.Deploy(context.Background())
	if res.OK || res.Stage != StageError || !res.RolledBack {
		t.Fatalf("%+v", res)
	}
	if !strings.Contains(res.Message, "firewall reload 失败") || !strings.Contains(res.Message, "已恢复直连") {
		t.Fatalf("%q", res.Message)
	}
	if !strings.Contains(ev.String(), "stop") {
		t.Fatalf("要点停内核回滚: %s", ev)
	}
}

// 失败提示的尾巴与上游同形:「<原因>,已恢复直连」/「<原因>,恢复直连未完成（步骤: 原因）」。
func TestDeployRollbackMessageShapeMatchesUpstream(t *testing.T) {
	// 成功
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Rollback = func(context.Context) (string, bool) { return "已恢复直连", true }
	d.Firewall = func(context.Context, string) error { return errors.New("boom") }
	if res := d.Deploy(context.Background()); !strings.HasSuffix(res.Message, ",已恢复直连") {
		t.Fatalf("%q", res.Message)
	}
	// 没恢复成
	svc2 := &fakeSvc{running: true}
	d2 := newDP(t, map[string]any{"marker": "new"}, svc2)
	writeCfg(t, d2, "old")
	d2.Rollback = func(context.Context) (string, bool) {
		return "恢复直连未完成（remove-firewall: firewall reload 失败(code 1):fw4 broken）", false
	}
	d2.Firewall = func(context.Context, string) error { return errors.New("boom") }
	res := d2.Deploy(context.Background())
	if !strings.HasSuffix(res.Message, ",恢复直连未完成（remove-firewall: firewall reload 失败(code 1):fw4 broken）") {
		t.Fatalf("%q", res.Message)
	}
}

// DNS 接管失败 → 回滚到直连,提示同样带逗号接的尾巴(第 5 步出错的处理)。
func TestDeployDNSFailureMessageShape(t *testing.T) {
	svc := &fakeSvc{running: true}
	d := newDP(t, map[string]any{"marker": "new"}, svc)
	writeCfg(t, d, "old")
	d.Rollback = func(context.Context) (string, bool) { return "已恢复直连", true }
	d.AfterWrite = func(context.Context) error { return errors.New("dnsmasq 重启 失败") }
	res := d.Deploy(context.Background())
	if res.Stage != StageError || !strings.HasSuffix(res.Message, ",已恢复直连") {
		t.Fatalf("%+v", res)
	}
	if !strings.HasPrefix(res.Message, "接管 DNS 失败:") {
		t.Fatalf("%q", res.Message)
	}
}
