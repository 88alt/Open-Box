package dns

import (
	"net/netip"
	"slices"
	"strings"

	"github.com/metacubex/mihomo/component/openbox"
	"github.com/metacubex/mihomo/component/resolver"
	C "github.com/metacubex/mihomo/constant"
	icontext "github.com/metacubex/mihomo/context"
	D "github.com/miekg/dns"
)

type TerminalDNSRule struct {
	Sources     []netip.Prefix
	MACs        []string
	IPv6Only    bool
	IPv4Only    bool
	Action      string
	Bypass      bool
	Strict      bool
	NameServers []NameServer
	Bootstrap   []NameServer
}

type TerminalDNSConfig struct {
	Rules           []TerminalDNSRule
	DomainUpstreams []C.Rule
	Exempt          []C.Rule
	Rewrite         []C.Rule
	Direct          *Resolver
	Proxy           *Resolver
	Local           *Resolver
	Custom          []resolver.Resolver
}

func terminalDomainMatches(rules []C.Rule, host string) bool {
	metadata := &C.Metadata{Host: host}
	for _, rule := range rules {
		if matched, _ := rule.Match(metadata, C.RuleMatchHelper{}); matched {
			return true
		}
	}
	return false
}

func terminalLocalName(host string) bool {
	if !strings.Contains(host, ".") {
		return true
	}
	for _, suffix := range []string{".lan", ".local", ".home", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func (c *TerminalDNSConfig) wrap(next handler, mapper *ResolverEnhancer) handler {
	direct := withResolver(c.Direct, mapper.ipv6)
	proxy := withResolver(c.Proxy, mapper.ipv6)
	if mapper.mode == C.DNSFakeIP {
		// Reuse the TUN's FakeIP pools. A separate DNS process would
		// allocate addresses this tunnel cannot map back to a hostname.
		proxy = withFakeIP(nil, mapper.fakeIPPool, mapper.fakeIPPool6, mapper.fakeIPTTL, mapper.openboxRealIPv6)(proxy)
	}
	local := withResolver(c.Local, mapper.ipv6)
	custom := make([]handler, len(c.Rules))
	for i, r := range c.Custom {
		if r == nil {
			continue
		}
		h := withResolver(r, mapper.ipv6)
		if mapper.mode != C.DNSNormal {
			h = withMapping(mapper.mapping)(h)
		}
		if c.Rules[i].Action == "proxy" && mapper.mode == C.DNSFakeIP {
			h = withFakeIP(nil, mapper.fakeIPPool, mapper.fakeIPPool6, mapper.fakeIPTTL, mapper.openboxRealIPv6)(h)
		}
		custom[i] = h
	}
	return func(ctx *icontext.DNSContext, msg *D.Msg) (*D.Msg, error) {
		source := resolver.DNSSource(ctx)
		if !source.IsValid() {
			return next(ctx, msg)
		}
		host := strings.ToLower(strings.TrimSuffix(msg.Question[0].Name, "."))
		for i, rule := range c.Rules {
			if rule.IPv6Only && !source.Unmap().Is6() {
				continue
			}
			matched := false
			for _, prefix := range rule.Sources {
				if prefix.Contains(source) {
					matched = true
					break
				}
			}
			if !matched && len(rule.MACs) > 0 {
				matched = slices.Contains(rule.MACs, openbox.TerminalMAC(source))
			}
			if !matched {
				continue
			}
			if rule.Action == "reject" {
				if c.Local != nil && terminalLocalName(host) {
					if t := openBoxDNSTraceFromContext(ctx); t != nil {
						t.setStage("local")
					}
					return local(ctx, msg)
				}
				if t := openBoxDNSTraceFromContext(ctx); t != nil {
					t.setStage("terminal")
					t.setAction("reject")
				}
				reply := new(D.Msg).SetRcode(msg, D.RcodeRefused)
				return reply, nil
			}
			if !rule.Strict && terminalDomainMatches(c.Rewrite, host) {
				return next(ctx, msg)
			}
			if terminalDomainMatches(c.DomainUpstreams, host) {
				return next(ctx, msg)
			}
			if c.Local != nil && terminalLocalName(host) {
				if t := openBoxDNSTraceFromContext(ctx); t != nil {
					t.setStage("local")
				}
				return local(ctx, msg)
			}
			if !rule.Bypass && !rule.Strict && terminalDomainMatches(c.Exempt, host) {
				return next(ctx, msg)
			}
			if rule.IPv4Only && msg.Question[0].Qtype == D.TypeAAAA {
				if t := openBoxDNSTraceFromContext(ctx); t != nil {
					t.setStage("terminal")
					t.setResult("rejected")
					t.setAction("ipv4-only")
				}
				return new(D.Msg).SetReply(msg), nil
			}
			if t := openBoxDNSTraceFromContext(ctx); t != nil {
				t.setStage("terminal")
			}
			switch rule.Action {
			case "custom":
				if custom[i] != nil {
					return custom[i](ctx, msg)
				}
				return new(D.Msg).SetRcode(msg, D.RcodeServerFailure), nil
			case "direct":
				return direct(ctx, msg)
			case "proxy":
				if custom[i] != nil {
					return custom[i](ctx, msg)
				}
				return proxy(ctx, msg)
			}
		}
		return next(ctx, msg)
	}
}
