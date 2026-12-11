package routetest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsdecide"
	"github.com/timeflysoon/Open-Box/backend/internal/dnsrewrite"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

const maxConfigBytes = 16 << 20

// DNSPredictor 读已部署的配置,按它的 DNS 规则预测一个域名的 A 查询走向(见 dnsdecide)。
// 只读配置文件和规则集文件,不碰内核、不联网;内核的代理列表只用来补「代理侧此刻实际经过哪条线路」,读不到就不补。
type DNSPredictor struct {
	ConfigFile string // 已部署的 config.json
	SingBox    string // 解二进制规则集用的 sing-box
	TmpDir     string
	// Proxies 读内核的代理列表(节点组当前选中的节点);nil 或返回 error = 不补运行时线路。
	Proxies func(ctx context.Context) ([]singbox.KernelProxy, error)

	// Rewrites 读档案里已启用的 DNS 重写规则,预测命中重写服务器时补上 rewrite;nil = 不补。
	Rewrites func(ctx context.Context) ([]dnsrewrite.Rule, error)

	// Config 非 nil 时用它取配置,不再读 ConfigFile(mihomo 下 DNS 段没有翻译,由它返回「不支持」的说明)。
	Config func() (map[string]any, error)

	sets dnsdecide.FileSets // 只用它的解码缓存
}

// maxChain 是跟着「当前选中」往下走的最大层数,防止配置写出环。
const maxChain = 8

// ReadConfig 读已部署的 config.json 并解成 map。读不到、太大、不是 JSON 都返回面向用户的 error。
func ReadConfig(file string) (map[string]any, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, errors.New("读不到当前配置(还没有部署过?)")
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if err != nil || len(b) > maxConfigBytes {
		return nil, errors.New("读不全当前配置")
	}
	var cfg map[string]any
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, errors.New("当前配置不是合法 JSON")
	}
	return cfg, nil
}

// Predict 返回 domain 的预测(「真实路由」用:命中代理侧解析器时补上内核此刻的实际线路)。
// 读不到或解不开当前配置时返回 error(调用方写进 dns.error)。
func (p *DNSPredictor) Predict(ctx context.Context, domain string) (*dnsdecide.Decision, error) {
	return p.predict(ctx, domain, nil, true)
}

// PredictPlain 同 Predict,但不补 runtimeChain / runtimeLeaf——「规则路由」(penetration)用:
// 上游 v0.1.511 的 penetration 响应里没有这两个键(2026-12-11 真机逐字段核过),route-test 才有。
func (p *DNSPredictor) PredictPlain(ctx context.Context, domain string) (*dnsdecide.Decision, error) {
	return p.predict(ctx, domain, nil, false)
}

// PredictFrom 同 Predict,另外按查询来源(src)判断 source_* 条件;src 为 nil 时与 Predict 一样。
func (p *DNSPredictor) PredictFrom(ctx context.Context, domain string, src *dnsdecide.Source) (*dnsdecide.Decision, error) {
	return p.predict(ctx, domain, src, true)
}

func (p *DNSPredictor) predict(ctx context.Context, domain string, src *dnsdecide.Source, runtime bool) (*dnsdecide.Decision, error) {
	read := func() (map[string]any, error) { return ReadConfig(p.ConfigFile) }
	if p.Config != nil {
		read = p.Config
	}
	cfg, err := read()
	if err != nil {
		return nil, err
	}
	v, err := dnsdecide.FromConfig(cfg)
	if err != nil {
		return nil, err
	}
	p.sets.SingBox, p.sets.TmpDir = p.SingBox, p.TmpDir
	d := dnsdecide.DecideFrom(ctx, v, p.sets.Bind(dnsdecide.SetDefsFromConfig(cfg)), domain, "A", src)
	p.annotateRewrite(ctx, d, domain)
	if runtime && d.Server != nil && p.Proxies != nil {
		if proxies, err := p.Proxies(ctx); err == nil && d.Server.Detour != "" {
			p.fillRuntime(d, v, proxies)
		}
	}
	return d, nil
}

// isMihomoDNSShape 报告这份 DNS 配置是不是 mihomo.yaml 翻过来的(见 mihomo.DNSShapeWithOrder):
// 只有它带 dns.fakeip_rules 这一项。
func isMihomoDNSShape(cfg map[string]any) bool {
	dns, _ := cfg["dns"].(map[string]any)
	if dns == nil {
		return false
	}
	_, ok := dns["fakeip_rules"]
	return ok
}

// fillRuntime 从 detour 出发,沿着内核此刻「当前选中」的节点一路走到末尾,得到实际线路(runtimeChain /
// runtimeLeaf,给界面说明「这条查询此刻经哪条线」)。
//
// 注意:它只补这两个字段,不改 viaProxy。viaProxy 按解析器 tag 判(engine/dns.mjs 的 isProxyResolverTag,
// 见 dnsdecide.IsProxyResolverTag):解析器本身就是代理侧那一台,不管它此刻 detour 落到节点还是直连,
// 界面上都叫「代理 DNS」。上游就是这么分的,别按运行时叶子改写——否则同一份配置在两台机上会显示成两种。
func (p *DNSPredictor) fillRuntime(d *dnsdecide.Decision, v *dnsdecide.View, proxies []singbox.KernelProxy) {
	now := make(map[string]string, len(proxies))
	known := make(map[string]bool, len(proxies))
	for _, x := range proxies {
		now[x.Name], known[x.Name] = x.Now, true
	}
	name := d.Server.Detour
	if !known[name] {
		return // 内核里没有这个出站:不知道,不填
	}
	chain := []string{name}
	for i := 0; i < maxChain; i++ {
		next := now[name]
		if next == "" || !known[next] {
			if next != "" {
				chain = append(chain, next) // 选中的是内核代理列表里没有的叶子(内置直连等)
			}
			break
		}
		chain = append(chain, next)
		name = next
	}
	d.RuntimeChain, d.RuntimeLeaf = chain, chain[len(chain)-1]
}

// cachedMaxMS:代理侧解析在这么多毫秒内就回来了,就当答案来自内核缓存——经线路去问至少要一个来回,不会这么快。
// 与上游 api/route-test.mjs 第 353 行同一个阈值(ms < 20)、同一组条件(解析器带 detour + 有答案)。
// 是经验阈值,没有在真机上标定过。
const cachedMaxMS = 20

// annotateResolve 按 DNS 判定给 resolve 补两项(判定没有、或算不出服务器是否走代理时都不补,不猜):
//   - fakeIpFrom:答案是占位地址、又不是内核自己发的,而这台服务器走代理,就是 detour 此刻落到的那个节点截下查询并应答的;
//   - cached:解析器带 detour(走代理问)、有答案、几十毫秒内就回来了。拿到占位地址也算——内核自己的 FakeIP
//     答案同样进缓存,上游这一项不看是不是占位地址(以前按「真实地址」才标,于是 .6 上那一步显示成「1.1.1.1 应答」,
//     上游显示「命中内核缓存」)。
func annotateResolve(r *Resolve, dns any) {
	d, ok := dns.(*dnsdecide.Decision)
	if r == nil || !ok {
		return
	}
	if r.FakeIP && !r.FakeIPLocal && d.ViaProxy != nil && *d.ViaProxy {
		r.FakeIPFrom = d.RuntimeLeaf
	}
	if r.OK && len(r.Answers) > 0 && r.MS < cachedMaxMS && d.Server.Detour != "" {
		r.Cached = true
	}
}

// predictDNS 给响应里的 dns:IP 目标不需要 DNS 判定;域名目标按预测器算,没接预测器或算不出就如实写 error。
func (s *Service) predictDNS(ctx context.Context, in Input) any {
	if isIP(in.Target) {
		return map[string]any{"skipped": true}
	}
	if s.DNS == nil {
		return map[string]any{"error": "DNS 判定没有接入"}
	}
	var src *dnsdecide.Source
	if in.SourceIP != "" {
		src = &dnsdecide.Source{IP: in.SourceIP}
		if s.NeighborMAC != nil {
			src.MAC = s.NeighborMAC(ctx, in.SourceIP)
		}
	}
	d, err := s.DNS.PredictFrom(ctx, in.Target, src)
	if err != nil {
		return map[string]any{"error": fmt.Sprintf("DNS 判定失败: %v", err)}
	}
	return d
}
