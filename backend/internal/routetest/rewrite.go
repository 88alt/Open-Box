package routetest

import (
	"context"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsdecide"
	"github.com/timeflysoon/Open-Box/backend/internal/dnsrewrite"
)

// matchRewrite 把命中的规则转成响应里的 rewrite(规则的匹配语义见 dnsrewrite.Match)。
// 泛域名目标(*.google.com)要按命中的域名展开成实际域名(www.google.cn → www.google.com),
// 和上游 v0.1.511 的 aa(rule, domain) 一致;没命中时给空形状(上游同样给 {source:"",domain:"",addresses:[]})。
func matchRewrite(rules []dnsrewrite.Rule, domain string) *dnsdecide.RewriteHit {
	r := dnsrewrite.Match(rules, domain)
	if r == nil {
		return &dnsdecide.RewriteHit{Addresses: []string{}}
	}
	addrs := r.Addresses
	if addrs == nil {
		addrs = []string{}
	}
	target := r.Domain
	if strings.HasPrefix(target, "*.") {
		target = strings.TrimSuffix(domain, r.Source[1:]) + target[1:]
	}
	return &dnsdecide.RewriteHit{Source: r.Source, Domain: target, Addresses: addrs}
}

// annotateRewrite 在预测命中重写服务器时补上是哪条规则。档案读不到、或档案里已经没有这条规则(配置之后又改了)时不补。
func (p *DNSPredictor) annotateRewrite(ctx context.Context, d *dnsdecide.Decision, domain string) {
	if p.Rewrites == nil || d.Server == nil || d.Server.Tag != dnsrewrite.Tag {
		return
	}
	// mihomo 的 openbox-dns-policy.rewrite 只记匹配表达式,不带目标地址,所以先读档案;
	// 档案读不到才退回已部署配置里的这些表达式(老版本生成的配置里只有它们)。
	rules, err := p.Rewrites(ctx)
	if err == nil {
		d.Rewrite = matchRewrite(rules, domain)
	}
}
