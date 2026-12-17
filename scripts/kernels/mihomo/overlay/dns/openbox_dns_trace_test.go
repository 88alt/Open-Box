package dns

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/mihomo/common/lru"
	"github.com/metacubex/mihomo/component/fakeip"
	"github.com/metacubex/mihomo/component/resolver"
	"github.com/metacubex/mihomo/component/trie"
	C "github.com/metacubex/mihomo/constant"
	icontext "github.com/metacubex/mihomo/context"
	"github.com/metacubex/mihomo/log"
	R "github.com/metacubex/mihomo/rules"
	RC "github.com/metacubex/mihomo/rules/common"
	D "github.com/miekg/dns"
)

type traceStubDNSClient struct {
	addr     string
	answer   string
	ttl      uint32
	err      error
	dial     *resolver.DNSDialTrace
	calls    int
	mu       sync.Mutex
}

func (c *traceStubDNSClient) ExchangeContext(ctx context.Context, m *D.Msg) (*D.Msg, error) {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	if c.dial != nil {
		resolver.ReportDNSDialTrace(ctx, *c.dial)
	}
	if c.err != nil {
		return nil, c.err
	}
	resp := new(D.Msg).SetReply(m)
	q := m.Question[0]
	if q.Qtype == D.TypeA && c.answer != "" {
		ip := net.ParseIP(c.answer).To4()
		ttl := c.ttl
		if ttl == 0 {
			ttl = 120
		}
		resp.Answer = []D.RR{&D.A{
			Hdr: D.RR_Header{Name: q.Name, Rrtype: D.TypeA, Class: D.ClassINET, Ttl: ttl},
			A:   ip,
		}}
	}
	return resp, nil
}

func (c *traceStubDNSClient) Address() string { return c.addr }
func (c *traceStubDNSClient) ResetConnection() {}
func (c *traceStubDNSClient) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

type fakeDomainMatcher struct {
	match func(string) bool
}

func (f fakeDomainMatcher) MatchDomain(domain string) bool { return f.match(domain) }
func (f fakeDomainMatcher) Name() string                   { return "fake-rule-set" }

func mustParseDomainRule(t *testing.T, line string) C.Rule {
	t.Helper()
	kind, value, _, params := RC.ParseRulePayload(line, false)
	rule, err := R.ParseRule(kind, value, "", params, nil)
	if err != nil {
		t.Fatalf("parse rule %q: %v", line, err)
	}
	return rule
}

func newTestFakeEnhancer(t *testing.T, filterLines []string) *ResolverEnhancer {
	t.Helper()
	pool, err := fakeip.New(fakeip.Options{
		IPNet: netip.MustParsePrefix("198.18.0.0/16"),
		Size:  64,
	})
	if err != nil {
		t.Fatalf("fakeip.New: %v", err)
	}
	var rules []C.Rule
	for _, line := range filterLines {
		kind, value, target, params := RC.ParseRulePayload(line, true)
		r, err := R.ParseRule(kind, value, target, params, nil)
		if err != nil {
			t.Fatalf("parse fake-ip-filter %q: %v", line, err)
		}
		rules = append(rules, r)
	}
	return NewEnhancer(EnhancerConfig{
		IPv6:         false,
		EnhancedMode: C.DNSFakeIP,
		FakeIPPool:   pool,
		FakeIPSkipper: &fakeip.Skipper{
			Mode:  C.FilterRule,
			Rules: rules,
		},
		FakeIPTTL: 1,
	})
}

func newTestResolverWithPolicies(mainClient dnsClient, policies []dnsPolicy) *Resolver {
	return &Resolver{
		ipv6:       false,
		main:       []dnsClient{mainClient},
		cache:      Config{CacheMaxSize: 128}.newCache(),
		traceCache: lru.New(lru.WithSize[string, openBoxCachedTrace](128)),
		policy:     policies,
	}
}

func newTestTriePolicy(t *testing.T, entries map[string]dnsClient) dnsPolicy {
	t.Helper()
	tr := trie.New[openBoxPolicyEntry]()
	for k, c := range entries {
		if err := tr.Insert(k, openBoxPolicyEntry{key: k, clients: []dnsClient{c}}); err != nil {
			t.Fatalf("trie insert %q: %v", k, err)
		}
	}
	tr.Optimize()
	return domainTriePolicy{tr}
}

func collectTraceLines(t *testing.T, fn func()) []openBoxDNSTracePayload {
	t.Helper()
	sub := log.Subscribe()
	var unsubOnce sync.Once
	unsub := func() { unsubOnce.Do(func() { log.UnSubscribe(sub) }) }
	defer unsub()
	var traces []openBoxDNSTracePayload
	done := make(chan struct{})
	go func() {
		defer close(done)
		for ev := range sub {
			if after, ok := strings.CutPrefix(ev.Payload, "[OpenBox DNS Trace] "); ok {
				var p openBoxDNSTracePayload
				if err := json.Unmarshal([]byte(after), &p); err == nil {
					traces = append(traces, p)
				}
			}
		}
	}()
	fn()
	time.Sleep(30 * time.Millisecond)
	unsub()
	<-done
	return traces
}

func queryA(t *testing.T, svc *Service, src, domain string) *D.Msg {
	t.Helper()
	ctx := context.Background()
	if src != "" {
		ctx = resolver.WithDNSSource(ctx, netip.MustParseAddr(src))
	}
	resp, err := svc.ServeMsg(ctx, new(D.Msg).SetQuestion(D.Fqdn(domain), D.TypeA))
	if err != nil {
		t.Fatalf("ServeMsg(%s, %s) failed: %v", src, domain, err)
	}
	return resp
}

func firstA(msg *D.Msg) string {
	if msg == nil {
		return ""
	}
	for _, rr := range msg.Answer {
		if a, ok := rr.(*D.A); ok {
			return a.A.String()
		}
	}
	return ""
}

func TestOpenBoxTerminalDNSDomainUpstreamsBypassStrictAndLocal(t *testing.T) {
	duClient := &traceStubDNSClient{addr: "udp://223.5.5.5:53", answer: "104.21.4.134", ttl: 275}
	localDuClient := &traceStubDNSClient{addr: "udp://10.0.0.53:53", answer: "10.0.0.88", ttl: 60}
	rewriteClient := &traceStubDNSClient{addr: "udp://127.0.0.1:7854", answer: "10.0.0.99", ttl: 30}
	customProxyClient := &traceStubDNSClient{addr: "tcp://1.1.1.1:53", answer: "9.9.9.9", ttl: 60}
	defaultProxyClient := &traceStubDNSClient{addr: "tcp://1.1.1.1:53", answer: "8.8.8.8", ttl: 60}
	termDirectClient := &traceStubDNSClient{addr: "udp://114.114.114.114:53", answer: "114.1.1.1", ttl: 60}
	termLocalClient := &traceStubDNSClient{addr: "udp://127.0.0.1:53", answer: "192.168.3.1", ttl: 60}
	strictProxyClient := &traceStubDNSClient{addr: "tcp://8.8.8.8:53", answer: "8.8.4.4", ttl: 60}

	triePol := newTestTriePolicy(t, map[string]dnsClient{
		"override.lan": rewriteClient,
		"+.topip.sbs":  duClient,
		"+.corp.lan":   localDuClient,
	})
	mainRes := newTestResolverWithPolicies(defaultProxyClient, []dnsPolicy{
		triePol,
		domainMatcherPolicy{
			key:        "rule-set:custom-proxy",
			matcher:    fakeDomainMatcher{match: func(d string) bool { return d == "custom-proxy.example" }},
			dnsClients: []dnsClient{customProxyClient},
		},
	})
	mapper := newTestFakeEnhancer(t, []string{
		"DOMAIN,override.lan,real-ip",
		"DOMAIN-SUFFIX,topip.sbs,real-ip",
		"DOMAIN-SUFFIX,corp.lan,real-ip",
		"DOMAIN,custom-proxy.example,fake-ip",
		"MATCH,fake-ip",
	})

	terminal := &TerminalDNSConfig{
		Rules: []TerminalDNSRule{
			{Sources: []netip.Prefix{netip.MustParsePrefix("192.168.3.10/32")}, Action: "direct", Bypass: true},
			{Sources: []netip.Prefix{netip.MustParsePrefix("192.168.3.20/32")}, Action: "proxy", Strict: true},
			{Sources: []netip.Prefix{netip.MustParsePrefix("192.168.3.30/32")}, Action: "direct"},
			{Sources: []netip.Prefix{netip.MustParsePrefix("192.168.3.40/32")}, Action: "reject"},
		},
		Rewrite: []C.Rule{mustParseDomainRule(t, "DOMAIN,override.lan")},
		DomainUpstreams: []C.Rule{
			mustParseDomainRule(t, "DOMAIN-SUFFIX,topip.sbs"),
			mustParseDomainRule(t, "DOMAIN-SUFFIX,corp.lan"),
		},
		Exempt: []C.Rule{
			mustParseDomainRule(t, "DOMAIN-SUFFIX,topip.sbs"),
			mustParseDomainRule(t, "DOMAIN-SUFFIX,corp.lan"),
			mustParseDomainRule(t, "DOMAIN,custom-proxy.example"),
		},
		Direct: NewResolverFromClient(termDirectClient),
		Proxy:  NewResolverFromClient(strictProxyClient),
		Local:  NewResolverFromClient(termLocalClient),
	}
	svc := NewService(mainRes, mapper, terminal, nil)

	// 1. bypass terminal: domainUpstreams (public & local) win, rewrite wins, custom proxy exempt does NOT leak FakeIP
	if got := firstA(queryA(t, svc, "192.168.3.10", "topip.sbs")); got != "104.21.4.134" {
		t.Fatalf("bypass terminal topip.sbs = %q, want 104.21.4.134 (domainUpstreams direct real IP)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.10", "app.corp.lan")); got != "10.0.0.88" {
		t.Fatalf("bypass terminal app.corp.lan = %q, want 10.0.0.88 (domainUpstreams before local)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.10", "override.lan")); got != "10.0.0.99" {
		t.Fatalf("bypass terminal override.lan = %q, want 10.0.0.99 (rewrite)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.10", "printer.lan")); got != "192.168.3.1" {
		t.Fatalf("bypass terminal printer.lan = %q, want 192.168.3.1 (local fallback)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.10", "custom-proxy.example")); got != "114.1.1.1" {
		t.Fatalf("bypass terminal custom-proxy.example = %q, want 114.1.1.1 (must not leak FakeIP from custom proxy rule)", got)
	}

	// 2. strict proxy terminal: domainUpstreams (public & local) win with real IP; other domains still get FakeIP/local
	if got := firstA(queryA(t, svc, "192.168.3.20", "www.topip.sbs")); got != "104.21.4.134" {
		t.Fatalf("strict terminal www.topip.sbs = %q, want 104.21.4.134 (domainUpstreams real IP)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.20", "nas.corp.lan")); got != "10.0.0.88" {
		t.Fatalf("strict terminal nas.corp.lan = %q, want 10.0.0.88 (domainUpstreams before local)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.20", "router.lan")); got != "192.168.3.1" {
		t.Fatalf("strict terminal router.lan = %q, want 192.168.3.1 (local)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.20", "google.com")); !strings.HasPrefix(got, "198.18.") {
		t.Fatalf("strict terminal google.com = %q, want FakeIP 198.18.x.x", got)
	}

	// 3. ordinary direct terminal: rewrite > domainUpstreams > local > exempt
	if got := firstA(queryA(t, svc, "192.168.3.30", "db.corp.lan")); got != "10.0.0.88" {
		t.Fatalf("direct terminal db.corp.lan = %q, want 10.0.0.88 (domainUpstreams before local)", got)
	}
	if got := firstA(queryA(t, svc, "192.168.3.30", "other.lan")); got != "192.168.3.1" {
		t.Fatalf("direct terminal other.lan = %q, want 192.168.3.1 (local)", got)
	}

	// 4. reject terminal: local hostname resolves, domainUpstreams/internet refused
	if got := firstA(queryA(t, svc, "192.168.3.40", "router.lan")); got != "192.168.3.1" {
		t.Fatalf("reject terminal router.lan = %q, want 192.168.3.1 (local allowed)", got)
	}
	if resp := queryA(t, svc, "192.168.3.40", "topip.sbs"); resp.Rcode != D.RcodeRefused {
		t.Fatalf("reject terminal topip.sbs rcode = %d, want REFUSED", resp.Rcode)
	}
}

func TestOpenBoxAdmitDNSUsesDomainUpstreamsWithoutProxyLeak(t *testing.T) {
	duClient := &traceStubDNSClient{addr: "udp://223.5.5.5:53", answer: "104.21.4.134", ttl: 200}
	localDuClient := &traceStubDNSClient{addr: "udp://10.0.0.53:53", answer: "10.0.0.55", ttl: 60}
	proxyPolicyClient := &client{host: "1.1.1.1", port: "53", schema: "tcp", dialer: newDNSDialer(nil, nil, RespectRules, nil)}
	directClient := &traceStubDNSClient{addr: "udp://114.114.114.114:53", answer: "114.1.2.3", ttl: 60}

	triePol := newTestTriePolicy(t, map[string]dnsClient{
		"+.topip.sbs":     duClient,
		"+.corp.internal": localDuClient,
		"proxied.example": proxyPolicyClient,
	})
	mainRes := newTestResolverWithPolicies(proxyPolicyClient, []dnsPolicy{
		triePol,
		domainMatcherPolicy{
			key:        "rule-set:proxy-sites",
			matcher:    fakeDomainMatcher{match: func(d string) bool { return d == "google.com" || d == "orphan.example" }},
			dnsClients: []dnsClient{proxyPolicyClient},
		},
	})
	directRes := NewResolverFromClient(directClient)
	mapper := NewEnhancer(EnhancerConfig{IPv6: false, EnhancedMode: C.DNSNormal})
	policy, err := NewOpenBoxDNSPolicy(OpenBoxDNSPolicyOptions{
		Local:         false,
		SuppressHTTPS: true,
		Rewrite:       []string{"DOMAIN,override.lan"},
		LocalDomains:  []string{"DOMAIN-SUFFIX,corp.internal"},
	})
	if err != nil {
		t.Fatalf("NewOpenBoxDNSPolicy: %v", err)
	}
	domainUpstreams := []C.Rule{
		mustParseDomainRule(t, "DOMAIN-SUFFIX,topip.sbs"),
		mustParseDomainRule(t, "DOMAIN-SUFFIX,corp.internal"),
		mustParseDomainRule(t, "DOMAIN,proxied.example"),
		mustParseDomainRule(t, "DOMAIN,orphan.example"),
	}
	admitSvc := NewOpenboxAdmitDNS(directRes, mapper, policy, "udp://127.0.0.1:53", mainRes, domainUpstreams)

	traces := collectTraceLines(t, func() {
		// 1. Public domainUpstream hits 223.5.5.5 directly
		if got := firstA(queryA(t, admitSvc, "192.168.3.99", "topip.sbs")); got != "104.21.4.134" {
			t.Errorf("admit topip.sbs = %q, want 104.21.4.134", got)
		}
		// 2. Local suffix domainUpstream hits 10.0.0.53 BEFORE local DNS
		if got := firstA(queryA(t, admitSvc, "192.168.3.99", "app.corp.internal")); got != "10.0.0.55" {
			t.Errorf("admit app.corp.internal = %q, want 10.0.0.55", got)
		}
		// 3. Normal internet domain (in proxy rule-set) must NOT touch proxy DNS, falls back to directResolver
		if got := firstA(queryA(t, admitSvc, "192.168.3.99", "google.com")); got != "114.1.2.3" {
			t.Errorf("admit google.com = %q, want 114.1.2.3 (direct fallback)", got)
		}
		// 4. Even if domainUpstreams accidentally references a proxied trie entry or rule-set-only domain, admit rejects proxy & falls back to direct
		if got := firstA(queryA(t, admitSvc, "192.168.3.99", "proxied.example")); got != "114.1.2.3" {
			t.Errorf("admit proxied.example = %q, want 114.1.2.3 (must never use proxied client)", got)
		}
		if got := firstA(queryA(t, admitSvc, "192.168.3.99", "orphan.example")); got != "114.1.2.3" {
			t.Errorf("admit orphan.example = %q, want 114.1.2.3 (must never use rule-set matcher)", got)
		}
	})
	if len(traces) < 3 {
		t.Fatalf("expected admit trace events, got %+v", traces)
	}
	if traces[0].Stage != "policy" || traces[0].Rule != "+.topip.sbs" || traces[0].Upstream != "udp://223.5.5.5:53" || traces[0].ViaProxy {
		t.Fatalf("unexpected admit domainUpstream trace[0]: %+v", traces[0])
	}
	if traces[2].Stage != "admit" || traces[2].Upstream != "udp://114.114.114.114:53" || traces[2].ViaProxy {
		t.Fatalf("unexpected admit direct fallback trace[2]: %+v", traces[2])
	}
}

func TestOpenBoxDNSPolicyLocalDomainsExemptHTTPSAndFilterWhenLocalFalse(t *testing.T) {
	doc := filterDocument{
		Sets: map[string][]filterRule{
			"block": {{Suffix: []string{"corp.internal", "nas.lan", "home.arpa", "topip.sbs"}}},
		},
		Rules: []filterRule{
			{Sets: []string{"block"}, Action: "predefined", Rcode: "NXDOMAIN"},
		},
		Names: map[string]string{"block": "TestBlock"},
	}
	tmpDir := t.TempDir()
	origHome := C.Path.HomeDir()
	C.SetHomeDir(tmpDir)
	defer C.SetHomeDir(origHome)
	file := filepath.Join(tmpDir, "filter.json")
	raw, _ := json.Marshal(doc)
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	policy, err := NewOpenBoxDNSPolicy(OpenBoxDNSPolicyOptions{
		Filter:        file,
		Local:         false, // e.g., OpenWrt dnsmasq / systemd listen53 / Docker lanDNS53
		SuppressHTTPS: true,
		LocalDomains: []string{
			"DOMAIN,nas.lan",
			"DOMAIN-SUFFIX,corp.internal",
			`DOMAIN-REGEX,^.+\.home\.arpa$`,
		},
	})
	if err != nil {
		t.Fatalf("NewOpenBoxDNSPolicy: %v", err)
	}
	called := 0
	h := policy.wrap(func(_ *icontext.DNSContext, msg *D.Msg) (*D.Msg, error) {
		called++
		return new(D.Msg).SetReply(msg), nil
	})
	ask := func(host string, qtype uint16) int {
		r, err := h(icontext.NewDNSContext(context.Background()), new(D.Msg).SetQuestion(D.Fqdn(host), qtype))
		if err != nil {
			t.Fatal(err)
		}
		return r.Rcode
	}

	// Local domainUpstreams must pass BOTH A (bypass filter) and HTTPS/SVCB (bypass suppress-https)
	for _, tc := range []struct {
		host  string
		qtype uint16
	}{
		{"nas.lan", D.TypeA},
		{"nas.lan", D.TypeHTTPS},
		{"app.corp.internal", D.TypeA},
		{"app.corp.internal", D.TypeSVCB},
		{"gw.home.arpa", D.TypeA},
		{"gw.home.arpa", D.TypeHTTPS},
	} {
		before := called
		if code := ask(tc.host, tc.qtype); code != D.RcodeSuccess || called != before+1 {
			t.Fatalf("%s/%d: expected pass-through (NOERROR + next called), got rcode=%d calledDelta=%d", tc.host, tc.qtype, code, called-before)
		}
	}

	// Non-local domain (topip.sbs) still gets HTTPS suppressed and A blocked by filter
	before := called
	if code := ask("topip.sbs", D.TypeHTTPS); code != D.RcodeSuccess || called != before {
		t.Fatalf("topip.sbs/HTTPS: expected suppress-https without calling next, got rcode=%d calledDelta=%d", code, called-before)
	}
	if code := ask("topip.sbs", D.TypeA); code != D.RcodeNameError || called != before {
		t.Fatalf("topip.sbs/A: expected NXDOMAIN from filter, got rcode=%d calledDelta=%d", code, called-before)
	}
}

func TestOpenBoxDNSTraceLogsAllStages(t *testing.T) {
	duClient := &traceStubDNSClient{addr: "udp://223.5.5.5:53", answer: "104.21.4.134", ttl: 275}
	rewriteClient := &traceStubDNSClient{addr: "udp://127.0.0.1:7854", answer: "10.0.0.7", ttl: 60}
	localClient := &traceStubDNSClient{addr: "udp://127.0.0.1:53", answer: "192.168.3.1", ttl: 60}
	proxyDial := &resolver.DNSDialTrace{ViaProxy: true, Outbound: "hk-02", Chain: []string{"香港-负载", "hk-02"}}
	proxyClient := &traceStubDNSClient{addr: "tcp://1.1.1.1:53", answer: "1.2.3.4", ttl: 60, dial: proxyDial}
	failClient := &traceStubDNSClient{addr: "udp://198.51.100.1:53", err: errors.New("i/o timeout")}

	triePol := newTestTriePolicy(t, map[string]dnsClient{
		"+.topip.sbs":    duClient,
		"rewrite.lan":    rewriteClient,
		"fail.example":   failClient,
	})
	mainRes := newTestResolverWithPolicies(proxyClient, []dnsPolicy{
		triePol,
		domainMatcherPolicy{
			key:        "rule-set:ob-local-dns",
			matcher:    fakeDomainMatcher{match: func(d string) bool { return d == "router.lan" }},
			dnsClients: []dnsClient{localClient},
		},
	})
	mapper := newTestFakeEnhancer(t, []string{
		"DOMAIN-SUFFIX,topip.sbs,real-ip",
		"DOMAIN,rewrite.lan,real-ip",
		"DOMAIN,router.lan,real-ip",
		"DOMAIN,proxied.example,real-ip",
		"DOMAIN,fail.example,real-ip",
		"MATCH,fake-ip",
	})
	policy, err := NewOpenBoxDNSPolicy(OpenBoxDNSPolicyOptions{SuppressHTTPS: true})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(mainRes, mapper, nil, policy)

	traces := collectTraceLines(t, func() {
		// 1. policy exchange
		_ = queryA(t, svc, "127.0.0.1", "topip.sbs")
		// 2. policy cache hit
		_ = queryA(t, svc, "127.0.0.1", "topip.sbs")
		// 3. fakeip hit
		_ = queryA(t, svc, "192.168.3.162", "google.com")
		// 4. rewrite
		_ = queryA(t, svc, "127.0.0.1", "rewrite.lan")
		// 5. local rule-set
		_ = queryA(t, svc, "127.0.0.1", "router.lan")
		// 6. default proxied upstream with outbound & chain
		_ = queryA(t, svc, "127.0.0.1", "proxied.example")
		// 7. HTTPS suppressed by filter policy
		_, _ = svc.ServeMsg(resolver.WithDNSSource(context.Background(), netip.MustParseAddr("127.0.0.1")), new(D.Msg).SetQuestion("topip.sbs.", D.TypeHTTPS))
		// 8. failed exchange
		_, _ = svc.ServeMsg(resolver.WithDNSSource(context.Background(), netip.MustParseAddr("127.0.0.1")), new(D.Msg).SetQuestion("fail.example.", D.TypeA))
	})

	if len(traces) != 8 {
		t.Fatalf("expected 8 trace events, got %d: %+v", len(traces), traces)
	}
	// 1. policy exchanged
	if traces[0].Domain != "topip.sbs" || traces[0].Stage != "policy" || traces[0].Rule != "+.topip.sbs" ||
		traces[0].Upstream != "udp://223.5.5.5:53" || traces[0].ViaProxy || traces[0].Result != "exchanged" ||
		len(traces[0].Answers) != 1 || traces[0].Answers[0] != "104.21.4.134" || traces[0].TTL == nil || *traces[0].TTL != 275 {
		t.Fatalf("unexpected trace[0] (policy exchanged): %+v", traces[0])
	}
	// 2. policy cached
	if traces[1].Stage != "policy" || traces[1].Rule != "+.topip.sbs" || traces[1].Upstream != "udp://223.5.5.5:53" || traces[1].Result != "cached" {
		t.Fatalf("unexpected trace[1] (policy cached): %+v", traces[1])
	}
	// 3. fakeip
	if traces[2].Stage != "fakeip" || traces[2].Source != "192.168.3.162" || traces[2].Result != "exchanged" ||
		len(traces[2].Answers) != 1 || !strings.HasPrefix(traces[2].Answers[0], "198.18.") {
		t.Fatalf("unexpected trace[2] (fakeip): %+v", traces[2])
	}
	// 4. rewrite
	if traces[3].Stage != "rewrite" || traces[3].Upstream != "udp://127.0.0.1:7854" || traces[3].Result != "exchanged" {
		t.Fatalf("unexpected trace[3] (rewrite): %+v", traces[3])
	}
	// 5. local
	if traces[4].Stage != "local" || traces[4].Rule != "rule-set:ob-local-dns" || traces[4].Upstream != "udp://127.0.0.1:53" {
		t.Fatalf("unexpected trace[4] (local): %+v", traces[4])
	}
	// 6. default proxied
	if traces[5].Stage != "default" || traces[5].Upstream != "tcp://1.1.1.1:53" || !traces[5].ViaProxy ||
		traces[5].Outbound != "hk-02" || len(traces[5].Chain) != 2 || traces[5].Chain[0] != "香港-负载" {
		t.Fatalf("unexpected trace[5] (default proxy): %+v", traces[5])
	}
	// 7. filter HTTPS suppress
	if traces[6].Stage != "filter" || traces[6].Result != "action" || traces[6].Action != "predefined" || traces[6].QType != "HTTPS" {
		t.Fatalf("unexpected trace[6] (filter suppress): %+v", traces[6])
	}
	// 8. failed
	if traces[7].Stage != "policy" || traces[7].Rule != "fail.example" || traces[7].Result != "failed" || traces[7].Error == "" {
		t.Fatalf("unexpected trace[7] (failed): %+v", traces[7])
	}
}

func TestOpenBoxDNSTraceSkippedWhenDebugDisabled(t *testing.T) {
	prevLevel := log.Level()
	log.SetLevel(log.WARNING)
	defer log.SetLevel(prevLevel)

	msg := new(D.Msg).SetQuestion("example.com.", D.TypeA)
	if log.DebugEnabled() {
		t.Fatal("expected DebugEnabled=false at WARNING level without subscribers")
	}
	if tr := newOpenBoxDNSTrace(context.Background(), msg); tr != nil {
		t.Fatalf("expected nil trace when debug is disabled, got %+v", tr)
	}

	// Non-debug subscriber (INFO) must keep debug trace disabled.
	infoSub := log.SubscribeLevel(log.INFO)
	defer log.UnSubscribe(infoSub)
	if log.DebugEnabled() {
		t.Fatal("INFO subscriber must not enable DNS trace")
	}
	if tr := newOpenBoxDNSTrace(context.Background(), msg); tr != nil {
		t.Fatalf("expected nil trace with only INFO subscriber, got %+v", tr)
	}

	// Explicit DEBUG level enables trace construction.
	log.SetLevel(log.DEBUG)
	if tr := newOpenBoxDNSTrace(context.Background(), msg); tr == nil || tr.domain != "example.com" {
		t.Fatalf("expected trace when level=DEBUG, got %+v", tr)
	}
}
