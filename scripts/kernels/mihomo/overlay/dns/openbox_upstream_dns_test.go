package dns

import (
	"context"
	"testing"

	icontext "github.com/metacubex/mihomo/context"
	D "github.com/miekg/dns"
)

type openboxTestDNSClient struct {
	exchange func(context.Context, *D.Msg) (*D.Msg, error)
}

func (c openboxTestDNSClient) ExchangeContext(ctx context.Context, msg *D.Msg) (*D.Msg, error) {
	return c.exchange(ctx, msg)
}

func (openboxTestDNSClient) Address() string  { return "fixture" }
func (openboxTestDNSClient) ResetConnection() {}

func TestOpenboxUpstreamDNSRacePrefersNoError(t *testing.T) {
	q := new(D.Msg).SetQuestion("race.example.", D.TypeA)
	for _, tc := range []struct {
		name    string
		altCode int
		code    int
	}{
		{"successful secondary", D.RcodeSuccess, D.RcodeSuccess},
		{"mixed failures keep primary NXDOMAIN", D.RcodeRefused, D.RcodeNameError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			primaryAnswered := make(chan struct{})
			primary := openboxTestDNSClient{func(_ context.Context, msg *D.Msg) (*D.Msg, error) {
				defer close(primaryAnswered)
				return new(D.Msg).SetRcode(msg, D.RcodeNameError), nil
			}}
			secondary := openboxTestDNSClient{func(ctx context.Context, msg *D.Msg) (*D.Msg, error) {
				select {
				case <-primaryAnswered:
					return new(D.Msg).SetRcode(msg, tc.altCode), nil
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}}
			clients := []dnsClient{openboxRaceClient{primary}, openboxRaceClient{secondary}}
			msg, cache, err := batchExchange(context.Background(), clients, q)
			if err != nil || msg == nil || msg.Rcode != tc.code || !cache {
				t.Fatalf("expected cacheable %s, got %v (cache %v, error %v)", D.RcodeToString[tc.code], msg, cache, err)
			}
		})
	}
}

func TestOpenboxUpstreamDNSParsesIndependentBootstrap(t *testing.T) {
	for _, tc := range []struct{ raw, net, addr string }{
		{"udp://192.0.2.17:5300", "", "192.0.2.17:5300"},
		{"tcp://[2001:db8::1]:53", "tcp", "[2001:db8::1]:53"},
	} {
		ns, err := ParseOpenboxBootstrap(tc.raw)
		if err != nil || ns.Net != tc.net || ns.Addr != tc.addr {
			t.Fatalf("%s: got %+v (%v)", tc.raw, ns, err)
		}
	}
	for _, invalid := range []string{"tcp://bootstrap.example:53", "udp://0.0.0.0:53", "udp://[::]:53", "tls://192.0.2.17:53", "udp://192.0.2.17:53/path"} {
		if _, err := ParseOpenboxBootstrap(invalid); err == nil {
			t.Errorf("accepted invalid bootstrap URL %q", invalid)
		}
	}
}

func TestOpenboxUpstreamDNSBypassReturnsRealAAAA(t *testing.T) {
	q := new(D.Msg).SetQuestion("ipv6.example.", D.TypeAAAA)
	for _, realIPv6 := range []bool{false, true} {
		called := false
		h := withFakeIP(nil, nil, nil, 0, realIPv6)(func(_ *icontext.DNSContext, msg *D.Msg) (*D.Msg, error) {
			called = true
			return new(D.Msg).SetReply(msg), nil
		})
		msg, err := h(icontext.NewDNSContext(context.Background()), q)
		if err != nil || msg.Rcode != D.RcodeSuccess || called != realIPv6 {
			t.Fatalf("real IPv6 %v: forwarded %v, response %v, error %v", realIPv6, called, msg, err)
		}
	}
}
