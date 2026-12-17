package config

import (
	"net"
	"net/netip"
	"strings"
	"testing"

	C "github.com/metacubex/mihomo/constant"
	D "github.com/miekg/dns"
)

func TestOpenboxNodeDNSAddress(t *testing.T) {
	for _, tc := range []struct {
		url, netType, addr string
		needsBootstrap     bool
	}{
		{"udp://[2001:db8::53]", "udp", "[2001:db8::53]:53", false},
		{"tcp://192.0.2.53:5353", "tcp", "192.0.2.53:5353", false},
		{"tls://resolver.invalid:8853", "tls", "resolver.invalid:8853", true},
		{"https://resolver.invalid/dns%2Fpath?token=some%2Bvalue", "https", "https://resolver.invalid:443/dns%2Fpath?token=some%2Bvalue", true},
	} {
		t.Run(tc.url, func(t *testing.T) {
			upstream, needsBootstrap, err := openboxNameServer(tc.url)
			if err != nil || upstream.Net != tc.netType || upstream.Addr != tc.addr || needsBootstrap != tc.needsBootstrap {
				t.Fatalf("unexpected resolver transport: %+v, bootstrap: %v, error: %v", upstream, needsBootstrap, err)
			}
		})
	}
}

func TestOpenboxNodeDNSRejectsInvalidSettings(t *testing.T) {
	for _, spec := range []openboxNodeDNS{
		{nameserver: "udp://resolver.invalid"},
		{nameserver: "tls://resolver.invalid"},
		{nameserver: "tls://resolver.invalid", bootstrap: "tcp://192.0.2.53"},
		{nameserver: "http://192.0.2.53/private-token"},
		{nameserver: "https://192.0.2.53/private-token#RULES"},
		{nameserver: "https://192.0.2.53:0/private-token"},
	} {
		if _, err := spec.resolver(false); err == nil || strings.Contains(err.Error(), "private-token") {
			t.Errorf("expected a safe configuration error, got %v", err)
		}
	}
}

func TestOpenboxNodeDNSSameHostUsesIndependentUDPUpstreams(t *testing.T) {
	newServer := func(addr string) string {
		t.Helper()
		packetConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ready := make(chan struct{})
		server := &D.Server{
			PacketConn:        packetConn,
			NotifyStartedFunc: func() { close(ready) },
			Handler: D.HandlerFunc(func(w D.ResponseWriter, query *D.Msg) {
				answer := new(D.Msg).SetReply(query)
				answer.Answer = []D.RR{&D.A{
					Hdr: D.RR_Header{Name: query.Question[0].Name, Rrtype: D.TypeA, Class: D.ClassINET, Ttl: 60},
					A:   net.ParseIP(addr),
				}}
				_ = w.WriteMsg(answer)
			}),
		}
		done := make(chan error, 1)
		go func() { done <- server.ActivateAndServe() }()
		t.Cleanup(func() { _ = server.Shutdown() })
		select {
		case <-ready:
		case err := <-done:
			t.Fatal(err)
		}
		return "udp://" + packetConn.LocalAddr().String()
	}

	for _, addr := range []string{"192.0.2.10", "192.0.2.20"} {
		t.Run(addr, func(t *testing.T) {
			upstream := newServer(addr)
			resolver, err := (openboxNodeDNS{nameserver: upstream}).resolver(false)
			if err != nil {
				t.Fatal(err)
			}
			ips, err := resolver.LookupIPv4(t.Context(), "entry.invalid")
			if err != nil || len(ips) != 1 || ips[0] != netip.MustParseAddr(addr) {
				t.Fatalf("got %v, error %v; want %s", ips, err, addr)
			}
		})
	}
}

func TestOpenboxNodeDNSRejectsInvalidSettingsInProxyConfig(t *testing.T) {
	config := DefaultRawConfig()
	config.Proxy = []map[string]any{{
		"name": "HTTP test", "type": "http", "server": "entry.invalid", "port": 443,
		"openbox-node-dns": map[string]any{"nameserver": "tls://resolver.invalid"},
	}}
	if _, _, err := parseProxies(config); err == nil || !strings.Contains(err.Error(), "openbox-node-dns") {
		t.Fatalf("expected an error from node DNS parsing, got %v", err)
	}
	config.Proxy[0]["openbox-node-dns"] = map[string]any{"nameserver": "tcp://192.0.2.53"}
	proxies, _, err := parseProxies(config)
	if err != nil {
		t.Fatal(err)
	}
	proxy := proxies["HTTP test"]
	if proxy.Type() != C.Http || proxy.Addr() != "entry.invalid:443" {
		t.Fatalf("unexpected proxy from node settings: %v %v", proxy.Type(), proxy.Addr())
	}
}
