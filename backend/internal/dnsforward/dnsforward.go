// Package dnsforward 回答 terminal-test 的 dnsForward 与 firstLayer:LAN 里的终端问 dnsmasq 域名时,
// dnsmasq 是把查询交给内核 DNS,还是自己直接问上游。
//
// 对齐上游 v0.1.462 的 Node 明文后端:
//   - api/terminal-test.mjs:按**生效的转发计划**分三态——all → 交给内核;domains → 读转发清单
//     (system/lan-probe.mjs 的 dnsmasqForwardFor)看这个域名在不在名单里;none → 直接问上游;
//   - 计划本身优先取部署元数据(config.meta.json 的 firstLayer.dnsForward,上游 terminal-test 读的就是它);
//     老部署没有这份记录时退回接管状态文件(system.DNSTakeover.Status 的 Plan)。两者都不是「我们打算怎么配」。
//
// 拿不准就如实说拿不准:模式不是 dnsmasq、接管没生效、转发清单读不到,都不猜。
package dnsforward

import (
	"context"
	"net"
	"os"
	"regexp"
	"strings"
)

// Result 对应前端 dnsForward 里的 forward / plan / to / suffix。
type Result struct {
	Forward string // "kernel" / "upstream" / "unknown"
	Plan    string // "all" / "domains" / "none"
	To      string // 内核 DNS 入站的地址,例如 127.0.0.1:7853
	Suffix  string // 按清单转发时命中的是哪一条后缀
}

// Status 是本包用到的接管现状(与 system.TakeoverStatus 的同名字段同义,避免两个包互相 import)。
type Status struct {
	Applied   bool
	Plan      string
	Competing int
}

// Service 读档案模式、接管现状和转发清单。零值字段都当作「不知道」。
type Service struct {
	// Mode 返回档案的 dns.mode(dnssync.ModeFromProfile 的结果);读不到返回 error。
	Mode func(ctx context.Context) (string, error)
	// Status 返回接管现状(system.DNSTakeover.Status);为空 = 不知道。
	Status func(ctx context.Context) Status
	// ForwardConf 读转发清单的正文(开机重放用的那份副本);为空 = 读不到。
	ForwardConf func() (string, error)
	// KernelAddr 是内核 DNS 入站的地址,接管文件里转发到它。
	KernelAddr string
	// Deployed 返回部署元数据里记下的转发判定(system.ReadForwardMeta:config.meta.json 的
	// firstLayer.dnsMode / dnsForward),拿不到 ok=false。
	//
	// 上游 api/terminal-test.mjs 的 firstLayer 与 dnsForward 都读这份部署记录(「这次部署时怎么定的」),
	// 不是此刻推算;给了它就以它为准。老部署没有这份记录(升级上来还没重新部署)时退回读接管现状。
	Deployed func(ctx context.Context) (mode, plan string, ok bool)
}

// Plan 只回答「此刻生效的是哪种转发计划」:读不到 / 没接管返回 ok=false,不猜。
func (s *Service) Plan(ctx context.Context) (string, bool) {
	if s == nil {
		return "", false
	}
	if s.Deployed != nil {
		if mode, plan, ok := s.Deployed(ctx); ok {
			if mode != "dnsmasq" {
				return "", false
			}
			return plan, true
		}
	}
	if s.Mode == nil || s.Status == nil {
		return "", false
	}
	mode, err := s.Mode(ctx)
	if err != nil || mode != "dnsmasq" {
		return "", false
	}
	st := s.Status(ctx)
	if !st.Applied || st.Plan == "" {
		return "", false
	}
	// all 形态下 dnsmasq 还有别的全局上游时,不能说「全部查询交给内核」
	if st.Plan == "all" && st.Competing > 0 {
		return "", false
	}
	return st.Plan, true
}

// Describe 返回此刻的 dnsmasq 转发说明;不确定返回 nil。domain 是终端这次问的域名
// (空串 = 只知道计划,按清单转发时给 forward: "unknown")。
func (s *Service) Describe(ctx context.Context, domain string) *Result {
	plan, ok := s.Plan(ctx)
	if !ok {
		return nil
	}
	switch plan {
	case "all":
		return &Result{Forward: "kernel", Plan: plan, To: kernelAddrText(s.KernelAddr)}
	case "domains":
		if s.ForwardConf == nil {
			return &Result{Forward: "unknown", Plan: plan}
		}
		text, err := s.ForwardConf()
		if err != nil {
			return &Result{Forward: "unknown", Plan: plan}
		}
		forward, suffix, to := ForwardFor(text, domain)
		if to == "" {
			to = kernelAddrText(s.KernelAddr)
		}
		return &Result{Forward: forward, Plan: plan, To: to, Suffix: suffix}
	default:
		return &Result{Forward: "upstream", Plan: plan}
	}
}

// kernelAddrText 把内核 DNS 入站地址写成 dnsmasq 转发清单里的写法(127.0.0.1:7853 → 127.0.0.1#7853):
// 界面上那句「把它交给内核 DNS {to}」直接照抄清单,和接管文件里那一行对得上(上游 terminal-test.mjs
// 返回的 to 就是清单里的原文)。
func kernelAddrText(addr string) string {
	if addr == "" || strings.Contains(addr, "#") {
		return addr
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host + "#" + port
}

// serverLineRe 对应上游 `/^server=\/([^/]+)\/(\S+)/`。
var serverLineRe = regexp.MustCompile(`^server=/([^/]+)/(\S+)`)

// ForwardFor 是上游 system/lan-probe.mjs 的 dnsmasqForwardFor:转发清单(server=/后缀/127.0.0.1#7853)里
// 有没有这个域名——有就是交给内核 DNS,没有就直接问上游。dnsmasq 的 server=/x/ 匹配 x 本身和它的所有子域。
//
// 返回 (forward, suffix, to);没命中时 suffix / to 为空。
//
// 注意:上游只去掉后缀前面的 `.`,不去掉 `*.`。所以名单里 `*.ggpht.com` 这种「只匹配子域」的条目
// (规则集里带点的 domain_suffix 展出来就是这种写法)在这里匹配不上——和上游一致,不在这里「顺手修好」。
func ForwardFor(confText, domain string) (string, string, string) {
	d := strings.TrimSuffix(strings.ToLower(domain), ".")
	for _, raw := range strings.Split(confText, "\n") {
		m := serverLineRe.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil {
			continue
		}
		suffix := strings.TrimPrefix(strings.ToLower(m[1]), ".")
		if d == suffix || strings.HasSuffix(d, "."+suffix) {
			return "kernel", suffix, m[2]
		}
	}
	return "upstream", "", ""
}

// ReadConf 读转发清单的正文(给 main 接 ForwardConf 用)。
func ReadConf(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
