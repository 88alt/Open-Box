package dns

import (
	"context"
	"encoding/json"
	"math"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/metacubex/mihomo/component/resolver"
	"github.com/metacubex/mihomo/log"
	D "github.com/miekg/dns"
)

type openBoxDNSTraceKey struct{}
type openBoxClientWinnerKey struct{}

type openBoxClientWinner struct {
	upstream  string
	proxyName string
	dial      resolver.DNSDialTrace
	hasDial   bool
}

type openBoxCachedTrace struct {
	upstream string
	viaProxy bool
	outbound string
	chain    []string
}

type openBoxDNSTracePayload struct {
	Domain   string   `json:"domain"`
	QType    string   `json:"qtype"`
	Source   string   `json:"source,omitempty"`
	Stage    string   `json:"stage,omitempty"`
	Rule     string   `json:"rule,omitempty"`
	Upstream string   `json:"upstream,omitempty"`
	ViaProxy bool     `json:"viaProxy,omitempty"`
	Outbound string   `json:"outbound,omitempty"`
	Chain    []string `json:"chain,omitempty"`
	Result   string   `json:"result,omitempty"`
	Action   string   `json:"action,omitempty"`
	RCode    string   `json:"rcode,omitempty"`
	TTL      *uint32  `json:"ttl,omitempty"`
	Answers  []string `json:"answers,omitempty"`
	MS       float64  `json:"ms"`
	Error    string   `json:"error,omitempty"`
}

type openBoxDNSTrace struct {
	mu       sync.Mutex
	started  time.Time
	domain   string
	qtype    string
	source   string
	stage    string
	rule     string
	upstream string
	viaProxy bool
	outbound string
	chain    []string
	result   string
	action   string
}

func newOpenBoxDNSTrace(ctx context.Context, msg *D.Msg) *openBoxDNSTrace {
	if !log.DebugEnabled() || msg == nil || len(msg.Question) == 0 {
		return nil
	}
	q := msg.Question[0]
	qtype := D.TypeToString[q.Qtype]
	if qtype == "" {
		qtype = strconv.Itoa(int(q.Qtype))
	}
	source := ""
	if addr := resolver.DNSSource(ctx); addr.IsValid() {
		source = addr.String()
	}
	return &openBoxDNSTrace{
		started: time.Now(),
		domain:  strings.ToLower(strings.TrimSuffix(q.Name, ".")),
		qtype:   qtype,
		source:  source,
	}
}

func withOpenBoxDNSTrace(ctx context.Context, trace *openBoxDNSTrace) context.Context {
	if trace == nil {
		return ctx
	}
	return context.WithValue(ctx, openBoxDNSTraceKey{}, trace)
}

func openBoxDNSTraceFromContext(ctx context.Context) *openBoxDNSTrace {
	if ctx == nil {
		return nil
	}
	trace, _ := ctx.Value(openBoxDNSTraceKey{}).(*openBoxDNSTrace)
	return trace
}

func withOpenBoxClientWinner(ctx context.Context, fn func(openBoxClientWinner)) context.Context {
	return context.WithValue(ctx, openBoxClientWinnerKey{}, fn)
}

func openBoxReportClientWinner(ctx context.Context, c dnsClient, dial resolver.DNSDialTrace, hasDial bool) {
	if ctx == nil || c == nil {
		return
	}
	fn, ok := ctx.Value(openBoxClientWinnerKey{}).(func(openBoxClientWinner))
	if !ok || fn == nil {
		return
	}
	fn(openBoxClientWinner{
		upstream:  c.Address(),
		proxyName: clientProxyName(c),
		dial:      dial,
		hasDial:   hasDial,
	})
}

func (t *openBoxDNSTrace) setStage(stage string) {
	t.mu.Lock()
	t.stage = stage
	t.mu.Unlock()
}

func (t *openBoxDNSTrace) setStageIfEmpty(stage string) {
	t.mu.Lock()
	if t.stage == "" {
		t.stage = stage
	}
	t.mu.Unlock()
}

func (t *openBoxDNSTrace) setRule(rule string) {
	t.mu.Lock()
	t.rule = rule
	t.mu.Unlock()
}

func (t *openBoxDNSTrace) setResult(result string) {
	t.mu.Lock()
	t.result = result
	t.mu.Unlock()
}

func (t *openBoxDNSTrace) setAction(action string) {
	t.mu.Lock()
	t.action = action
	if t.result == "" {
		t.result = "action"
	}
	t.mu.Unlock()
}

func (t *openBoxDNSTrace) setExchange(stage, rule string, meta openBoxCachedTrace, result string) {
	t.mu.Lock()
	if t.stage == "" && stage != "" {
		t.stage = stage
	}
	if t.rule == "" && rule != "" {
		t.rule = rule
	}
	if meta.upstream != "" {
		t.upstream = meta.upstream
	}
	t.viaProxy = meta.viaProxy
	t.outbound = meta.outbound
	if len(meta.chain) > 0 {
		t.chain = append([]string(nil), meta.chain...)
	} else {
		t.chain = nil
	}
	if t.result == "" && result != "" {
		t.result = result
	}
	t.mu.Unlock()
}

func classifyOpenBoxDNSStage(ruleKey, upstream string) string {
	if upstream == "udp://127.0.0.1:7854" {
		return "rewrite"
	}
	if ruleKey == "rule-set:ob-local-dns" {
		return "local"
	}
	if ruleKey != "" {
		return "policy"
	}
	return "default"
}

func unwrapRawDNSClient(c dnsClient) dnsClient {
	for c != nil {
		u, ok := c.(interface{ Unwrap() dnsClient })
		if !ok {
			break
		}
		c = u.Unwrap()
	}
	return c
}

func clientProxyName(c dnsClient) string {
	switch raw := unwrapRawDNSClient(c).(type) {
	case *client:
		if raw.dialer != nil {
			return raw.dialer.ProxyName()
		}
	case *dnsOverHTTPS:
		if raw.dialer != nil {
			return raw.dialer.ProxyName()
		}
	case *dnsOverTLS:
		if raw.dialer != nil {
			return raw.dialer.ProxyName()
		}
	case *dnsOverQUIC:
		if raw.dialer != nil {
			return raw.dialer.ProxyName()
		}
	}
	return ""
}

func clientsUseProxy(clients []dnsClient) bool {
	for _, c := range clients {
		if clientProxyName(c) != "" {
			return true
		}
	}
	return false
}

func defaultMetaFromClients(clients []dnsClient) openBoxCachedTrace {
	if len(clients) == 0 {
		return openBoxCachedTrace{}
	}
	c := clients[0]
	pn := clientProxyName(c)
	return openBoxCachedTrace{
		upstream: c.Address(),
		viaProxy: pn != "" && !strings.EqualFold(pn, "DIRECT"),
	}
}

func metaFromWinner(w openBoxClientWinner, fallbackClients []dnsClient) openBoxCachedTrace {
	if w.upstream == "" {
		return defaultMetaFromClients(fallbackClients)
	}
	meta := openBoxCachedTrace{upstream: w.upstream}
	if w.hasDial {
		meta.viaProxy = w.dial.ViaProxy
		meta.outbound = w.dial.Outbound
		if len(w.dial.Chain) > 0 {
			meta.chain = append([]string(nil), w.dial.Chain...)
		}
	} else {
		meta.viaProxy = w.proxyName != "" && !strings.EqualFold(w.proxyName, "DIRECT")
	}
	return meta
}

func extractOpenBoxDNSAnswers(reply *D.Msg) ([]string, *uint32) {
	if reply == nil {
		return nil, nil
	}
	var answers []string
	var minTTL uint32
	hasTTL := false
	for _, rr := range reply.Answer {
		if hdr := rr.Header(); hdr != nil {
			if !hasTTL || hdr.Ttl < minTTL {
				minTTL = hdr.Ttl
				hasTTL = true
			}
		}
		switch v := rr.(type) {
		case *D.A:
			if ip, ok := netip.AddrFromSlice(v.A); ok {
				answers = append(answers, ip.Unmap().String())
			}
		case *D.AAAA:
			if ip, ok := netip.AddrFromSlice(v.AAAA); ok {
				answers = append(answers, ip.Unmap().String())
			}
		}
	}
	var ttlPtr *uint32
	if hasTTL {
		ttlPtr = &minTTL
	}
	return answers, ttlPtr
}

func (t *openBoxDNSTrace) emit(reply *D.Msg, err error) {
	if t == nil || !log.DebugEnabled() {
		return
	}
	t.mu.Lock()
	p := openBoxDNSTracePayload{
		Domain:   t.domain,
		QType:    t.qtype,
		Source:   t.source,
		Stage:    t.stage,
		Rule:     t.rule,
		Upstream: t.upstream,
		ViaProxy: t.viaProxy,
		Outbound: t.outbound,
		Chain:    t.chain,
		Result:   t.result,
		Action:   t.action,
		MS:       math.Round(float64(time.Since(t.started).Microseconds())/100) / 10,
	}
	t.mu.Unlock()

	if err != nil {
		p.Result = "failed"
		p.Error = err.Error()
	} else if reply != nil {
		if rcode, ok := D.RcodeToString[reply.Rcode]; ok {
			p.RCode = rcode
		} else {
			p.RCode = strconv.Itoa(reply.Rcode)
		}
		p.Answers, p.TTL = extractOpenBoxDNSAnswers(reply)
		if strings.HasPrefix(p.Upstream, "rcode://") && p.Result != "action" {
			p.Result = "action"
			if p.Action == "" {
				p.Action = "reject"
			}
		}
		if p.Result == "" {
			p.Result = "exchanged"
		}
	}
	body, mErr := json.Marshal(p)
	if mErr != nil {
		return
	}
	log.Debugln("[OpenBox DNS Trace] %s", body)
}

func (r *Resolver) matchDirectPolicy(m *D.Msg) ([]dnsClient, string) {
	if r == nil || r.policy == nil {
		return nil, ""
	}
	domain := msgToDomain(m)
	if domain == "" {
		return nil, ""
	}
	for _, policy := range r.policy {
		tp, ok := policy.(domainTriePolicy)
		if !ok {
			continue
		}
		clients, key := tp.MatchWithKey(domain)
		if len(clients) == 0 {
			continue
		}
		if clientsUseProxy(clients) {
			continue
		}
		return clients, key
	}
	return nil, ""
}

func (r *Resolver) exchangeDirectPolicy(ctx context.Context, m *D.Msg, ipv6 bool) (*D.Msg, bool, error) {
	if r == nil || m == nil || len(m.Question) == 0 {
		return nil, false, nil
	}
	clients, ruleKey := r.matchDirectPolicy(m)
	if len(clients) == 0 {
		return nil, false, nil
	}
	q := m.Question[0]
	if !ipv6 && q.Qtype == D.TypeAAAA {
		if t := openBoxDNSTraceFromContext(ctx); t != nil {
			t.setExchange(classifyOpenBoxDNSStage(ruleKey, clients[0].Address()), ruleKey, defaultMetaFromClients(clients), "rejected")
		}
		return handleMsgWithEmptyAnswer(m), true, nil
	}
	if r.cache != nil {
		if cached, expireTime, hit := getMsgFromCache(r.cache, q); hit {
			now := time.Now()
			if expireTime.Before(now) {
				setMsgTTL(cached, 1)
			} else {
				updateMsgTTL(cached, uint32(time.Until(expireTime).Seconds()))
			}
			cached.SetRcode(m, cached.Rcode)
			cached.Authoritative = true
			if t := openBoxDNSTraceFromContext(ctx); t != nil {
				meta, ok := r.getCachedTrace(q)
				if !ok {
					meta = defaultMetaFromClients(clients)
				}
				t.setExchange(classifyOpenBoxDNSStage(ruleKey, meta.upstream), ruleKey, meta, "cached")
			}
			return cached, true, nil
		}
	}
	var winner openBoxClientWinner
	exCtx := withOpenBoxClientWinner(ctx, func(w openBoxClientWinner) {
		winner = w
	})
	resp, cacheable, err := batchExchange(exCtx, clients, m)
	meta := metaFromWinner(winner, clients)
	if err != nil {
		if t := openBoxDNSTraceFromContext(ctx); t != nil {
			t.setExchange(classifyOpenBoxDNSStage(ruleKey, meta.upstream), ruleKey, meta, "failed")
		}
		return resp, true, err
	}
	if cacheable && r.cache != nil {
		putMsgToCache(r.cache, q, resp)
		r.setCachedTrace(q, meta)
	}
	resp.SetRcode(m, resp.Rcode)
	resp.Authoritative = true
	if t := openBoxDNSTraceFromContext(ctx); t != nil {
		t.setExchange(classifyOpenBoxDNSStage(ruleKey, meta.upstream), ruleKey, meta, "exchanged")
	}
	return resp, true, nil
}
