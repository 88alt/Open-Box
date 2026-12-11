package dnsforward

import (
	"context"
	"errors"
	"testing"
)

func svc(mode string, modeErr error, st Status) *Service {
	return &Service{
		Mode:       func(context.Context) (string, error) { return mode, modeErr },
		Status:     func(context.Context) Status { return st },
		KernelAddr: "127.0.0.1:7853",
	}
}

const conf = "server=/google/127.0.0.1#7853\nserver=/.youtube.com/127.0.0.1#7853\nserver=/baidu.jp/127.0.0.1#7853\n"

func TestForwardForMatchesUpstream(t *testing.T) {
	// 上游 system/lan-probe.test.mjs 的四条断言
	if f, s, to := ForwardFor(conf, "www.google"); f != "kernel" || s != "google" || to != "127.0.0.1#7853" {
		t.Errorf("www.google = %s/%s/%s", f, s, to)
	}
	if f, _, _ := ForwardFor(conf, "m.youtube.com"); f != "kernel" {
		t.Errorf("m.youtube.com = %s", f)
	}
	if f, _, _ := ForwardFor(conf, "www.baidu.com"); f != "upstream" {
		t.Errorf("www.baidu.com = %s", f)
	}
	if f, _, _ := ForwardFor(conf, "notbaidu.jp"); f != "upstream" {
		t.Errorf("notbaidu.jp = %s", f)
	}
}

func TestDescribeFollowsEffectivePlan(t *testing.T) {
	all := svc("dnsmasq", nil, Status{Applied: true, Plan: "all"})
	if got := all.Describe(context.Background(), "example.com"); got == nil || got.Forward != "kernel" || got.Plan != "all" || got.To != "127.0.0.1#7853" {
		t.Fatalf("all:%+v", got)
	}
	none := svc("dnsmasq", nil, Status{Applied: true, Plan: "none"})
	if got := none.Describe(context.Background(), "example.com"); got == nil || got.Forward != "upstream" || got.Plan != "none" {
		t.Fatalf("none:%+v", got)
	}
	dom := svc("dnsmasq", nil, Status{Applied: true, Plan: "domains"})
	dom.ForwardConf = func() (string, error) { return conf, nil }
	got := dom.Describe(context.Background(), "www.google")
	if got == nil || got.Forward != "kernel" || got.Suffix != "google" || got.To != "127.0.0.1#7853" {
		t.Fatalf("domains 命中:%+v", got)
	}
	if got := dom.Describe(context.Background(), "www.baidu.com"); got == nil || got.Forward != "upstream" || got.Suffix != "" {
		t.Fatalf("domains 未命中:%+v", got)
	}
	// 清单读不到:如实说不知道,不猜
	dom.ForwardConf = func() (string, error) { return "", errors.New("没有") }
	if got := dom.Describe(context.Background(), "www.google"); got == nil || got.Forward != "unknown" || got.Plan != "domains" {
		t.Fatalf("清单读不到:%+v", got)
	}
}

func TestDescribeUnsureCasesReturnNil(t *testing.T) {
	applied := Status{Applied: true, Plan: "all"}
	cases := map[string]*Service{
		"模式 off":      svc("off", nil, applied),
		"模式 hijack":   svc("hijack", nil, applied),
		"未知模式":        svc("whatever", nil, applied),
		"模式为空":        svc("", nil, applied),
		"接管没生效":       svc("dnsmasq", nil, Status{Plan: "all"}),
		"档案读不到":       svc("", errors.New("boom"), applied),
		"没接 Mode":     {Status: func(context.Context) Status { return applied }},
		"没接 Status":   {Mode: func(context.Context) (string, error) { return "dnsmasq", nil }},
		"nil Service": nil,
		// all 形态下 dnsmasq 还有别的全局上游:不能说「全部查询交给内核」
		"有别的上游": svc("dnsmasq", nil, Status{Applied: true, Plan: "all", Competing: 1}),
	}
	for name, s := range cases {
		if got := s.Describe(context.Background(), "example.com"); got != nil {
			t.Errorf("%s:拿不准要返回 nil,得到 %+v", name, got)
		}
	}
}

func TestDescribeDoesNotAskTakeoverWhenModeIsNotDnsmasq(t *testing.T) {
	asked := false
	s := &Service{
		Mode:   func(context.Context) (string, error) { return "off", nil },
		Status: func(context.Context) Status { asked = true; return Status{Applied: true, Plan: "all"} },
	}
	if s.Describe(context.Background(), "example.com") != nil || asked {
		t.Fatal("模式不是 dnsmasq 就不用去查接管现状")
	}
}

// ---- 部署元数据优先(上游 terminal-test 读 config.meta.json 的 firstLayer) ----

func TestDeployedPlanWins(t *testing.T) {
	s := &Service{
		Mode:     func(context.Context) (string, error) { return "dnsmasq", nil },
		Status:   func(context.Context) Status { return Status{Applied: true, Plan: "all"} },
		Deployed: func(context.Context) (string, string, bool) { return "dnsmasq", "domains", true },
	}
	if p, ok := s.Plan(context.Background()); !ok || p != "domains" {
		t.Fatalf("应以部署记录为准:%q %v", p, ok)
	}
	// 部署记录说不是 dnsmasq:不参与转发,拿不准
	s.Deployed = func(context.Context) (string, string, bool) { return "hijack", "all", true }
	if _, ok := s.Plan(context.Background()); ok {
		t.Fatal("非 dnsmasq 不该给计划")
	}
	// 老部署没有这份记录:退回读接管现状
	s.Deployed = func(context.Context) (string, string, bool) { return "", "", false }
	if p, ok := s.Plan(context.Background()); !ok || p != "all" {
		t.Fatalf("应退回接管现状:%q %v", p, ok)
	}
}

func TestDescribeUsesDeployedPlan(t *testing.T) {
	s := &Service{
		Mode:        func(context.Context) (string, error) { return "dnsmasq", nil },
		Status:      func(context.Context) Status { return Status{Applied: true, Plan: "all"} },
		ForwardConf: func() (string, error) { return "server=/a.com/127.0.0.1#7853\n", nil },
		KernelAddr:  "127.0.0.1:7853",
		Deployed:    func(context.Context) (string, string, bool) { return "dnsmasq", "domains", true },
	}
	got := s.Describe(context.Background(), "www.a.com")
	if got == nil || got.Plan != "domains" || got.Forward != "kernel" || got.Suffix != "a.com" {
		t.Fatalf("%+v", got)
	}
	if got = s.Describe(context.Background(), "b.com"); got == nil || got.Forward != "upstream" {
		t.Fatalf("%+v", got)
	}
}
