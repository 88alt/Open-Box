package dns

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	mDNS "github.com/miekg/dns"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	L "github.com/sagernet/sing/common/logger"
)

type openboxCNAMECacheTransport struct {
	fakeDNSTransport
	count     atomic.Int32
	partialAt int32
	rcode     int
	soa       bool
}

func (t *openboxCNAMECacheTransport) Exchange(_ context.Context, request *mDNS.Msg) (*mDNS.Msg, error) {
	count := t.count.Add(1)
	response := new(mDNS.Msg)
	response.SetReply(request)
	response.Rcode = t.rcode
	q := request.Question[0]
	response.Answer = []mDNS.RR{&mDNS.CNAME{Hdr: mDNS.RR_Header{Name: q.Name, Rrtype: mDNS.TypeCNAME, Class: mDNS.ClassINET, Ttl: 30}, Target: "alias.test."}}
	if t.soa {
		response.Ns = []mDNS.RR{&mDNS.SOA{Hdr: mDNS.RR_Header{Name: "test.", Rrtype: mDNS.TypeSOA, Class: mDNS.ClassINET, Ttl: 30}, Ns: "ns.test.", Mbox: "hostmaster.test.", Minttl: 30}}
	} else if count != t.partialAt && q.Qtype != mDNS.TypeCNAME {
		if q.Qtype == mDNS.TypeAAAA {
			response.Answer = append(response.Answer, &mDNS.AAAA{Hdr: mDNS.RR_Header{Name: "alias.test.", Rrtype: mDNS.TypeAAAA, Class: mDNS.ClassINET, Ttl: 30}, AAAA: net.ParseIP("2001:db8::7")})
		} else {
			response.Answer = append(response.Answer, &mDNS.A{Hdr: mDNS.RR_Header{Name: "alias.test.", Rrtype: mDNS.TypeA, Class: mDNS.ClassINET, Ttl: 30}, A: net.ParseIP("198.51.100.7")})
		}
	}
	return response, nil
}

func (t *openboxCNAMECacheTransport) ExchangeAsync(ctx context.Context, message *mDNS.Msg, callback func(*mDNS.Msg, error)) {
	callback(t.Exchange(ctx, message))
}

func openboxCNAMECacheClient() *Client {
	return NewClient(ClientOptions{Context: context.Background(), Logger: log.NewNOPFactory().Logger()})
}

func TestOpenBoxCNAMEOnlyDoesNotPoisonAddressCache(t *testing.T) {
	for _, typ := range []uint16{mDNS.TypeA, mDNS.TypeAAAA} {
		t.Run(mDNS.TypeToString[typ], func(t *testing.T) {
			client := openboxCNAMECacheClient()
			transport := &openboxCNAMECacheTransport{fakeDNSTransport: fakeDNSTransport{tag: "upstream"}, partialAt: 1}
			request := new(mDNS.Msg)
			request.SetQuestion("device.test.", typ)
			for i := 0; i < 3; i++ {
				response, err := client.Exchange(context.Background(), transport, request, adapter.DNSQueryOptions{}, nil)
				if err != nil {
					t.Fatal(err)
				}
				want := 2
				if i == 0 {
					want = 1
				}
				if len(response.Answer) != want {
					t.Fatalf("query %d: answers=%d, want %d", i, len(response.Answer), want)
				}
				if i == 0 && response.Answer[0].Header().Ttl != 0 {
					t.Fatal("partial address answer remained cacheable by downstream clients")
				}
			}
			if transport.count.Load() != 2 {
				t.Fatalf("upstream queries=%d, want partial+complete then cache hit", transport.count.Load())
			}
		})
	}
}

func TestOpenBoxCNAMECacheKeepsExplicitAliasAndNegativeAnswers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		typ   uint16
		rcode int
		soa   bool
	}{
		{"explicit CNAME", mDNS.TypeCNAME, mDNS.RcodeSuccess, false},
		{"NODATA with SOA", mDNS.TypeA, mDNS.RcodeSuccess, true},
		{"NXDOMAIN with alias", mDNS.TypeA, mDNS.RcodeNameError, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := openboxCNAMECacheClient()
			transport := &openboxCNAMECacheTransport{fakeDNSTransport: fakeDNSTransport{tag: "upstream"}, partialAt: 1, rcode: tc.rcode, soa: tc.soa}
			request := new(mDNS.Msg)
			request.SetQuestion("device.test.", tc.typ)
			for i := 0; i < 2; i++ {
				response, err := client.Exchange(context.Background(), transport, request, adapter.DNSQueryOptions{}, nil)
				if err != nil || response.Rcode != tc.rcode || len(response.Answer) != 1 {
					t.Fatalf("response=%v, error=%v", response, err)
				}
			}
			if transport.count.Load() != 1 {
				t.Fatalf("valid alias/negative answer stopped caching: %d", transport.count.Load())
			}
		})
	}
}

func TestOpenBoxOptimisticRefreshDoesNotReplaceCompleteWithCNAMEOnly(t *testing.T) {
	client := openboxCNAMECacheClient()
	transport := &openboxCNAMECacheTransport{fakeDNSTransport: fakeDNSTransport{tag: "upstream"}, partialAt: 2}
	request := new(mDNS.Msg)
	request.SetQuestion("device.test.", mDNS.TypeA)
	if _, err := client.Exchange(context.Background(), transport, request, adapter.DNSQueryOptions{}, nil); err != nil {
		t.Fatal(err)
	}
	key := client.newCacheKey(transport, request.Question[0], request, adapter.DNSQueryOptions{})
	client.backgroundRefreshDNS(transport, key, request, adapter.DNSQueryOptions{}, nil)
	deadline := time.Now().Add(time.Second)
	for {
		_, running := client.backgroundRefresh.Load(key)
		if !running && transport.count.Load() >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("refresh did not finish")
		}
		time.Sleep(time.Millisecond)
	}
	value, loaded := client.cache.Get(key)
	if !loaded || len(value.Answer) != 2 {
		t.Fatalf("complete cache entry replaced by partial response: %v", value)
	}
}

func TestOpenBoxDNSZeroTTLIsNotRaisedByCNAME(t *testing.T) {
	alias := &mDNS.CNAME{Hdr: mDNS.RR_Header{Name: "device.test.", Rrtype: mDNS.TypeCNAME, Class: mDNS.ClassINET, Ttl: 30}, Target: "alias.test."}
	address := &mDNS.A{Hdr: mDNS.RR_Header{Name: "alias.test.", Rrtype: mDNS.TypeA, Class: mDNS.ClassINET, Ttl: 0}, A: net.ParseIP("198.51.100.7")}
	for _, answer := range [][]mDNS.RR{{alias, address}, {address, alias}} {
		response := &mDNS.Msg{Answer: answer}
		if got := computeTimeToLive(response); got != 0 {
			t.Fatalf("zero TTL became %d", got)
		}
	}
	response := &mDNS.Msg{Answer: []mDNS.RR{alias}, Extra: []mDNS.RR{&mDNS.OPT{Hdr: mDNS.RR_Header{Name: ".", Rrtype: mDNS.TypeOPT, Class: 1232}}}}
	if got := computeTimeToLive(response); got != 30 {
		t.Fatalf("OPT flags were mistaken for TTL: %d", got)
	}
}

type openboxLegacyDNSCache struct {
	adapter.DNSCacheStore
	access sync.Mutex
	raw    []byte
}

func (s *openboxLegacyDNSCache) LoadDNSCache(string, string, uint16) ([]byte, time.Time, bool) {
	s.access.Lock()
	defer s.access.Unlock()
	return append([]byte(nil), s.raw...), time.Now().Add(time.Minute), len(s.raw) > 0
}
func (s *openboxLegacyDNSCache) SaveDNSCacheAsync(_ string, _ string, _ uint16, raw []byte, _ time.Time, _ L.Logger) {
	s.access.Lock()
	defer s.access.Unlock()
	s.raw = append([]byte(nil), raw...)
}

func TestOpenBoxCNAMEOnlyLegacyCacheIsIgnoredWithoutGlobalFlush(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		for _, disableExpire := range []bool{false, true} {
			t.Run(fmt.Sprintf("persistent=%v/disableExpire=%v", persistent, disableExpire), func(t *testing.T) {
				client := openboxCNAMECacheClient()
				client.disableExpire = disableExpire
				transport := &openboxCNAMECacheTransport{fakeDNSTransport: fakeDNSTransport{tag: "upstream"}}
				request := new(mDNS.Msg)
				request.SetQuestion("device.test.", mDNS.TypeA)
				key := client.newCacheKey(transport, request.Question[0], request, adapter.DNSQueryOptions{})
				partial := new(mDNS.Msg)
				partial.SetReply(request)
				partial.Answer = []mDNS.RR{&mDNS.CNAME{Hdr: mDNS.RR_Header{Name: "device.test.", Rrtype: mDNS.TypeCNAME, Class: mDNS.ClassINET, Ttl: 30}, Target: "alias.test."}}
				if persistent {
					raw, err := partial.Pack()
					if err != nil {
						t.Fatal(err)
					}
					client.dnsCache = &openboxLegacyDNSCache{raw: raw}
				} else {
					client.cache.AddWithLifetime(key, partial, time.Minute)
				}
				response, err := client.Exchange(context.Background(), transport, request, adapter.DNSQueryOptions{}, nil)
				if err != nil || len(response.Answer) != 2 || transport.count.Load() != 1 {
					t.Fatalf("legacy partial cache was served: response=%v, error=%v, queries=%d", response, err, transport.count.Load())
				}
			})
		}
	}
}
