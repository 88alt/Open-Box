// Package directhosts 收集「订阅和节点站点直连」要用的主机:订阅链接的主机名、各节点的服务器地址、
// 登录来源订阅的官网地址(上游 v0.1.509 的「官网直连」),一律直连,不看站点集(对应旧 Node 的
// engine/direct-hosts.mjs;462 只有前两类,官网是 509 补的)。域名进 domains,IP 进 cidrs(/32、/128)。
// 三个开关 directWebsite / directSubscription / directNodes 在这里生效,与 Mihomo 一侧的 HostsOf 同一口径。
//
// 订阅链接的主机取 new URL(...).hostname,按 WHATWG 规则实现,见 internal/urlx。
package directhosts

import (
	"regexp"
	"strings"

	"github.com/timeflysoon/Open-Box/core/internal/jsx"
	"github.com/timeflysoon/Open-Box/core/internal/urlx"
)

var (
	v4Re     = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
	v6Re     = regexp.MustCompile(`(?i)^[0-9a-f:.]+$`)
	domainRe = regexp.MustCompile(`^[a-z0-9.-]+$`)
)

type Hosts struct {
	Domains []string `json:"domains"`
	Cidrs   []string `json:"cidrs"`
}

type ordered struct {
	list []string
	set  map[string]bool
}

func (o *ordered) add(v string) {
	if !o.set[v] {
		o.set[v] = true
		o.list = append(o.list, v)
	}
}

func Collect(nodes, subscriptions any) Hosts {
	domains := &ordered{set: map[string]bool{}}
	cidrs := &ordered{set: map[string]bool{}}
	add := func(host any) {
		s := ""
		if jsx.Truthy(host) {
			s = jsx.ToString(host)
		}
		h := strings.ToLower(jsx.Trim(s))
		h = strings.TrimPrefix(h, "[")
		h = strings.TrimSuffix(h, "]")
		if h == "" || h == "localhost" {
			return
		}
		switch {
		case v4Re.MatchString(h):
			cidrs.add(h + "/32")
		case strings.Contains(h, ":") && v6Re.MatchString(h):
			cidrs.add(h + "/128")
		case domainRe.MatchString(h) && strings.Contains(h, "."):
			domains.add(h)
		}
	}
	// directWebsite / directSubscription / directNodes 是订阅上的三个开关,没设置(或不是 false)都按开。
	// directNodes 关了的订阅,它名下节点的服务器地址不进直连。
	noDirectNodes := map[string]bool{}
	if arr, ok := subscriptions.([]any); ok {
		for _, s := range arr {
			if jsx.Get(s, "directNodes") == false {
				if id, ok := jsx.Get(s, "id").(string); ok && id != "" {
					noDirectNodes[id] = true
				}
			}
		}
	}
	if arr, ok := nodes.([]any); ok {
		for _, n := range arr {
			if id, ok := jsx.Get(n, "subscriptionId").(string); ok && noDirectNodes[id] {
				continue
			}
			add(jsx.Get(n, "server"))
		}
	}
	// 一条订阅一条订阅地加:链接主机(受 directSubscription 管)在前、官网地址(受 directWebsite 管)在后,
	// 顺序固定,同样的输入永远得到同样的列表。
	if arr, ok := subscriptions.([]any); ok {
		for _, s := range arr {
			if jsx.Get(s, "directSubscription") != false {
				// 一条订阅可以有多个地址:有 urlEntries 就只取启用的;否则看 urls,老记录只有 url
				urls := []any{jsx.Get(s, "url")}
				if l, ok := jsx.Get(s, "urls").([]any); ok && len(l) > 0 {
					urls = l
				}
				if l, ok := jsx.Get(s, "urlEntries").([]any); ok && len(l) > 0 {
					urls = urls[:0:0]
					for _, e := range l {
						if jsx.Get(e, "enabled") != false {
							urls = append(urls, jsx.Get(e, "url"))
						}
					}
				}
				for _, raw := range urls {
					str, isStr := raw.(string)
					if !isStr {
						continue
					}
					rawURL := jsx.Trim(str)
					if rawURL == "" {
						continue
					}
					if h, ok := urlx.Hostname(rawURL); ok {
						add(h)
					}
				}
			}
			// 官网直连(上游 v0.1.509):登录来源的站点地址(account.url)也进直连,识别出 API 源时连 apiOrigin 一起。
			// 官网和面板登录用的是同一个站,域名被代理掉时登录 / 看套餐会绕一圈;默认跟另外两个开关一样开着。
			// 与 Mihomo 一侧的 HostsOf 取同一组主机,两个内核直连的域名必须一样。
			if jsx.Get(s, "directWebsite") == false {
				continue
			}
			acc := jsx.Get(s, "account")
			for _, key := range []string{"url", "apiOrigin"} {
				raw, isStr := jsx.Get(acc, key).(string)
				if !isStr {
					continue
				}
				if rawURL := jsx.Trim(raw); rawURL != "" {
					if h, ok := urlx.Hostname(rawURL); ok {
						add(h)
					}
				}
			}
		}
	}
	out := Hosts{Domains: domains.list, Cidrs: cidrs.list}
	if out.Domains == nil {
		out.Domains = []string{}
	}
	if out.Cidrs == nil {
		out.Cidrs = []string{}
	}
	return out
}
