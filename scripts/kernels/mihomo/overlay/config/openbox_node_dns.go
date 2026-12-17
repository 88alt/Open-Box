package config

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strconv"

	"github.com/metacubex/mihomo/dns"
)

type openboxNodeDNS struct {
	nameserver string
	bootstrap  string
}

func parseOpenboxNodeDNS(raw any) (openboxNodeDNS, error) {
	fields, ok := raw.(map[string]any)
	if !ok {
		return openboxNodeDNS{}, errors.New("expected an object")
	}
	spec := openboxNodeDNS{}
	for key, value := range fields {
		text, ok := value.(string)
		if !ok {
			return openboxNodeDNS{}, errors.New("expected a DNS URL string")
		}
		switch key {
		case "nameserver":
			spec.nameserver = text
		case "bootstrap":
			spec.bootstrap = text
		default:
			return openboxNodeDNS{}, errors.New("unexpected DNS option")
		}
	}
	return spec, nil
}

func openboxNameServer(raw string) (dns.NameServer, bool, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return dns.NameServer{}, false, errors.New("invalid DNS URL")
	}
	_, ipErr := netip.ParseAddr(u.Hostname())
	needsBootstrap := ipErr != nil
	var netType, port string
	switch u.Scheme {
	case "udp", "tcp", "tls":
		if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery {
			return dns.NameServer{}, false, errors.New("unexpected DNS path or query")
		}
		netType, port = u.Scheme, "53"
		if u.Scheme == "tls" {
			port = "853"
		} else if needsBootstrap {
			return dns.NameServer{}, false, errors.New("plain DNS requires an IP address")
		}
	case "https":
		netType, port = "https", "443"
	default:
		return dns.NameServer{}, false, errors.New("unsupported DNS scheme")
	}
	if u.Port() != "" {
		port = u.Port()
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return dns.NameServer{}, false, errors.New("invalid DNS port")
	}
	server := dns.NameServer{Net: netType, Addr: net.JoinHostPort(u.Hostname(), port)}
	if u.Scheme == "https" {
		// Match the existing subscription's DoH wire method and preserve its URL.
		u.Host = server.Addr
		server.Addr = u.String()
		server.Params = map[string]string{"openbox-node-post": "true"}
	}
	return server, needsBootstrap, nil
}

func (spec openboxNodeDNS) resolver(ipv6 bool) (*dns.Resolver, error) {
	upstream, needsBootstrap, err := openboxNameServer(spec.nameserver)
	if err != nil {
		return nil, err
	}
	config := dns.Config{Main: []dns.NameServer{upstream}, IPv6: ipv6, CacheMaxSize: 256}
	if needsBootstrap || spec.bootstrap != "" {
		bootstrap, bootstrapNeedsDNS, err := openboxNameServer(spec.bootstrap)
		if err != nil || bootstrapNeedsDNS || bootstrap.Net != "udp" {
			return nil, errors.New("bootstrap must be a UDP DNS URL with an IP address")
		}
		config.Default = []dns.NameServer{bootstrap}
	}
	return dns.NewResolver(config).Resolver, nil
}
