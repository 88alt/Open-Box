package deployflow

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

type fakeSvc struct {
	calls    []string
	fail     string
	failCode int
}

func (f *fakeSvc) Do(_ context.Context, name, action string) (system.ActionResult, error) {
	f.calls = append(f.calls, name+":"+action)
	if action == f.fail {
		return system.ActionResult{OK: false, Code: f.failCode, Stderr: "boom"}, nil
	}
	return system.ActionResult{OK: true}, nil
}

// 回滚到直连:停内核 → 还原 DNS → 撤防火墙,每一步都做。
func TestRollbackRunsAllSteps(t *testing.T) {
	svc := &fakeSvc{}
	var order []string
	r := &RollbackToDirect{
		Service: svc, ServiceName: "openbox",
		DNS:      func(context.Context) error { order = append(order, "dns"); return nil },
		Firewall: func(context.Context) error { order = append(order, "fw"); return nil },
	}
	res := r.Run(context.Background())
	if !res.OK {
		t.Fatalf("%+v", res)
	}
	if strings.Join(svc.calls, ",") != "openbox:stop" {
		t.Fatalf("先停内核: %v", svc.calls)
	}
	if strings.Join(order, ",") != "dns,fw" {
		t.Fatalf("再还原 DNS、撤防火墙: %v", order)
	}
	if res.Summary() != "已恢复直连" {
		t.Fatalf("%q", res.Summary())
	}
}

// 一步失败不拦着后面,但要把失败如实汇总(界面不能说「已恢复直连」)。
func TestRollbackReportsFailuresButKeepsGoing(t *testing.T) {
	svc := &fakeSvc{}
	ran := false
	r := &RollbackToDirect{
		Service: svc, ServiceName: "openbox",
		DNS:      func(context.Context) error { return errors.New("dnsmasq 没应答") },
		Firewall: func(context.Context) error { ran = true; return nil },
	}
	res := r.Run(context.Background())
	if res.OK || !ran {
		t.Fatalf("%+v ran=%v", res, ran)
	}
	got := res.Summary()
	if !strings.HasPrefix(got, "恢复直连未完成") || !strings.Contains(got, "restore-dns") || !strings.Contains(got, "dnsmasq 没应答") {
		t.Fatalf("%q", got)
	}
}

// 没有 DNS / 防火墙钩子时只停内核,照样算成功。
func TestRollbackWithoutHooks(t *testing.T) {
	svc := &fakeSvc{}
	r := &RollbackToDirect{Service: svc, ServiceName: "openbox"}
	if res := r.Run(context.Background()); !res.OK || res.Summary() != "已恢复直连" {
		t.Fatalf("%+v", res)
	}
}

// 停内核自身失败也要报出来(此时内核可能还在跑一份坏配置)。
func TestRollbackStopFailure(t *testing.T) {
	svc := &fakeSvc{fail: "stop", failCode: 1}
	r := &RollbackToDirect{Service: svc, ServiceName: "openbox"}
	res := r.Run(context.Background())
	if res.OK || !strings.Contains(res.Summary(), "boom") {
		t.Fatalf("%+v %q", res, res.Summary())
	}
}

// 失败汇总的格式与上游逐字一致:「恢复直连未完成（step: 原因; step: 原因）」。
func TestRollbackSummaryFormatMatchesUpstream(t *testing.T) {
	svc := &fakeSvc{fail: "stop", failCode: 1}
	r := &RollbackToDirect{
		Service: svc, ServiceName: "openbox",
		DNS:      func(context.Context) error { return errors.New("dnsmasq 没应答") },
		Firewall: func(context.Context) error { return nil },
	}
	res := r.Run(context.Background())
	want := "恢复直连未完成（stop-core: boom; restore-dns: dnsmasq 没应答）"
	if got := res.Summary(); got != want {
		t.Fatalf("\n got %q\nwant %q", got, want)
	}
	if strings.Join(res.Actions, ",") != "remove-firewall" {
		t.Fatalf("成功的那几步要记进 actions: %v", res.Actions)
	}
}

// systemd(Debian 等)没有 dnsmasq 接管和 uci 防火墙:只停内核,不跑那两步。
func TestRollbackSkipsDNSAndFirewallOnSystemd(t *testing.T) {
	ran := false
	r := &RollbackToDirect{
		Service: &fakeSvc{}, ServiceName: "openbox", Kind: system.InitSystemd,
		DNS:      func(context.Context) error { ran = true; return nil },
		Firewall: func(context.Context) error { ran = true; return nil },
	}
	res := r.Run(context.Background())
	if !res.OK || ran {
		t.Fatalf("%+v ran=%v", res, ran)
	}
	if strings.Join(res.Actions, ",") != "stop-core" {
		t.Fatalf("%v", res.Actions)
	}
}
