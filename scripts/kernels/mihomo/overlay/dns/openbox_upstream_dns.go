package dns

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"github.com/metacubex/mihomo/component/resolver"
	C "github.com/metacubex/mihomo/constant"
	icontext "github.com/metacubex/mihomo/context"
	D "github.com/miekg/dns"
)

const openboxBootstrapParam = "openbox-bootstrap"
const openboxRaceParam = "openbox-race"

// ParseOpenboxBootstrap accepts only a directly dialable UDP or TCP endpoint.
func ParseOpenboxBootstrap(raw string) (NameServer, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "udp" && u.Scheme != "tcp") || u.User != nil ||
		u.Path != "" || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery {
		return NameServer{}, errors.New("expected a UDP or TCP DNS URL")
	}
	ip, err := netip.ParseAddr(u.Hostname())
	if err != nil || ip.IsUnspecified() || ip.Zone() != "" {
		return NameServer{}, errors.New("bootstrap endpoint requires an IP address")
	}
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	if err != nil || port == 0 {
		return NameServer{}, errors.New("invalid bootstrap port")
	}
	netType := ""
	if u.Scheme == "tcp" {
		netType = "tcp"
	}
	return NameServer{Net: netType, Addr: net.JoinHostPort(ip.String(), u.Port())}, nil
}

func openboxBootstrap(raw string) resolver.Resolver {
	// The config parser validates the endpoint before any client is built.
	bootstrap, _ := ParseOpenboxBootstrap(raw)
	return &Resolver{main: transform([]NameServer{bootstrap}, nil), cache: Config{CacheMaxSize: 256}.newCache()}
}

type openboxRaceClient struct{ dnsClient }

func (c openboxRaceClient) Unwrap() dnsClient { return c.dnsClient }

type openboxDNSResult struct {
	index    int
	client   dnsClient
	dial     resolver.DNSDialTrace
	hasDial  bool
	msg      *D.Msg
	err      error
}

// On a positive DNS exchange accept the first NOERROR, including a NODATA
// answer. When all exchanges fail that test, return whatever the primary
// server answered, including an authoritative NXDOMAIN.
func openboxRaceExchange(ctx context.Context, clients []dnsClient, query *D.Msg) (*D.Msg, error) {
	raceCtx, cancel := context.WithTimeout(ctx, resolver.DefaultDNSTimeout)
	defer cancel()
	results := make(chan openboxDNSResult, len(clients))
	for index, client := range clients {
		// Prepare private copies before dispatching clients that may mutate them.
		request := query.Copy()
		go func(index int, client dnsClient, request *D.Msg) {
			var dialInfo resolver.DNSDialTrace
			var hasDial bool
			cCtx := resolver.WithDNSDialTrace(raceCtx, func(info resolver.DNSDialTrace) {
				dialInfo = info
				hasDial = true
			})
			msg, err := client.ExchangeContext(cCtx, request)
			results <- openboxDNSResult{index: index, client: client, dial: dialInfo, hasDial: hasDial, msg: msg, err: err}
		}(index, client, request)
	}
	report := func(res openboxDNSResult) {
		if res.client == nil {
			return
		}
		openBoxReportClientWinner(ctx, res.client, res.dial, res.hasDial)
	}
	primary := openboxDNSResult{err: context.DeadlineExceeded}
	for range clients {
		select {
		case result := <-results:
			if result.err == nil && result.msg != nil && result.msg.Rcode == D.RcodeSuccess {
				report(result)
				return result.msg, nil
			}
			if result.index == 0 {
				primary = result
			}
		case <-raceCtx.Done():
			report(primary)
			if primary.msg == nil {
				return nil, raceCtx.Err()
			}
			return primary.msg, primary.err
		}
	}
	report(primary)
	if primary.msg == nil && primary.err == nil {
		return nil, errors.New("no response from primary DNS upstream")
	}
	return primary.msg, primary.err
}

// Give excluded LAN terminals real addresses, using the same hosts, rewrite,
// per-domain direct upstreams, and filtering rules as ordinary DNS, without
// FakeIP or proxy routing.
func NewOpenboxAdmitDNS(direct *Resolver, mapper *ResolverEnhancer, policy *OpenBoxDNSPolicy, local string, mainResolver *Resolver, domainUpstreams []C.Rule) *Service {
	h := withResolver(direct, mapper.ipv6)
	var localNS, rewriteNS []NameServer
	if ParseNameServer != nil {
		localNS, _ = ParseNameServer([]string{local})
		rewriteNS, _ = ParseNameServer([]string{"udp://127.0.0.1:7854"})
	}
	localDNS := withResolver(NewResolver(Config{Main: localNS, IPv6: mapper.ipv6}).Resolver, mapper.ipv6)
	rewriteDNS := withResolver(NewResolver(Config{Main: rewriteNS, IPv6: mapper.ipv6}).Resolver, mapper.ipv6)
	upstream := h
	h = func(ctx *icontext.DNSContext, msg *D.Msg) (*D.Msg, error) {
		host := strings.ToLower(strings.TrimSuffix(msg.Question[0].Name, "."))
		if policy != nil && policy.matchesRewrite(host) {
			if t := openBoxDNSTraceFromContext(ctx); t != nil {
				t.setStage("rewrite")
			}
			return rewriteDNS(ctx, msg)
		}
		if mainResolver != nil && terminalDomainMatches(domainUpstreams, host) {
			if resp, matched, err := mainResolver.exchangeDirectPolicy(ctx, msg, mapper.ipv6); matched {
				return resp, err
			}
		}
		if terminalLocalName(host) {
			if t := openBoxDNSTraceFromContext(ctx); t != nil {
				t.setStage("local")
			}
			return localDNS(ctx, msg)
		}
		if t := openBoxDNSTraceFromContext(ctx); t != nil {
			t.setStage("admit")
		}
		return upstream(ctx, msg)
	}
	if policy != nil {
		h = policy.wrap(h)
	}
	if mapper.useHosts {
		h = withHosts(nil)(h)
	}
	return &Service{handler: h}
}
