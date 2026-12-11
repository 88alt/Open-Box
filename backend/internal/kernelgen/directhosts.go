package kernelgen

import (
	"context"
	"net"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"
)

// lookupDirectHosts 是上游 system/resolve-hosts.mjs 的 resolveHostsToCidrs 的 Go 版:
// 把「订阅和节点站点直连」里的域名在部署时解析成 IP,一并写进直连规则的 ip_cidr。
//
// 直连规则按域名匹配靠的是嗅出来的域名(TLS SNI / HTTP Host / QUIC);按裸 IP 连节点服务器的客户端
// 没有域名可嗅,不写 IP 的话这些连接会落进兜底走代理。解析直接问直连侧的上游 DNS(servers,
// 见 mihomo.upstreamServersForLookup),不走路由器的系统 resolver;失败 / 超时的域名跳过,
// 一个域名都解析不出来也只是不写 IP,不让部署失败。
func lookupDirectHosts(ctx context.Context, hosts []string, servers []any) ([]string, error) {
	upstreams := resolverServers(servers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[string]bool{}
	cidrs := []string{}
	add := func(ip netip.Addr) {
		bits := 32
		if ip.Is6() {
			bits = 128
		}
		c := netip.PrefixFrom(ip, bits).String()
		mu.Lock()
		if !seen[c] {
			seen[c] = true
			cidrs = append(cidrs, c)
		}
		mu.Unlock()
	}
	for _, h := range hosts {
		host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(h)), ".")
		if host == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			if len(upstreams) == 0 {
				// 没有上游:退回系统 resolver(上游 dns.lookup 同款退路)
				addrs, err := net.DefaultResolver.LookupNetIP(cctx, "ip", host)
				if err != nil {
					return
				}
				for _, a := range addrs {
					if a.IsValid() && !a.IsUnspecified() {
						add(a)
					}
				}
				return
			}
			var sw sync.WaitGroup
			for _, server := range upstreams {
				srv := server
				sw.Add(1)
				go func() {
					defer sw.Done()
					r := &net.Resolver{PreferGo: true, Dial: func(dctx context.Context, _, _ string) (net.Conn, error) {
						var d net.Dialer
						return d.DialContext(dctx, "udp", srv)
					}}
					addrs, err := r.LookupNetIP(cctx, "ip", host)
					if err != nil {
						return
					}
					for _, a := range addrs {
						if a.IsValid() && !a.IsUnspecified() {
							add(a)
						}
					}
				}()
			}
			sw.Wait()
		}()
	}
	wg.Wait()
	sort.Strings(cidrs)
	return cidrs, nil
}

// resolverServers 把直连上游 DNS 的写法(裸 IP、ip:port、[ipv6]:port、udp://…、tcp://…)规整成
// net.Resolver.Dial 要的 host:port;带 zone 的地址(fe80::1%wan6)和不认得的写法跳过,不让它把部署搞挂。
func resolverServers(servers []any) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, raw := range servers {
		s, _ := raw.(string)
		s = strings.TrimSpace(s)
		if i := strings.Index(s, "://"); i >= 0 {
			s = s[i+3:]
			if j := strings.IndexAny(s, "/#"); j >= 0 {
				s = s[:j]
			}
		}
		if s == "" || strings.Contains(s, "%") {
			continue
		}
		if !strings.Contains(s, "]:") && strings.Count(s, ":") == 0 {
			s = net.JoinHostPort(s, "53")
		}
		host, port, err := net.SplitHostPort(s)
		if err != nil || port == "" {
			continue
		}
		if _, err := netip.ParseAddr(host); err != nil {
			continue
		}
		addr := net.JoinHostPort(host, port)
		if !seen[addr] {
			seen[addr] = true
			out = append(out, addr)
		}
	}
	return out
}

// 编译期确认签名与 mihomo.BuildDeps.LookupHost 一致。
var _ func(context.Context, []string, []any) ([]string, error) = lookupDirectHosts
