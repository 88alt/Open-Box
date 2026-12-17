package clashapi

import (
	stdjson "encoding/json"

	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
	"github.com/sagernet/sing/common/json"
)

// The panel sends the complete rule arrays together with outbound changes.
// Transports, rule-set definitions, listeners and TUN remain untouched.
type openboxRuntimeRequest struct {
	RouteRules stdjson.RawMessage `json:"routeRules"`
	DNSRules   stdjson.RawMessage `json:"dnsRules"`
}

func openboxPrepareRuntime(server *Server, request *openboxRuntimeRequest) (func() error, func(), error) {
	noop := func() {}
	if request == nil {
		return func() error { return nil }, noop, nil
	}
	router, ok := server.router.(interface {
		OpenboxPrepareRules([]option.Rule) (func(), func(), error)
		OpenboxValidateDNSRules([]option.DNSRule) error
	})
	if !ok {
		return nil, noop, E.New("routing rules cannot be hot loaded")
	}
	dnsRouter, ok := server.dnsRouter.(interface {
		OpenboxPrepareRules([]option.DNSRule) (func() error, func(), error)
	})
	if !ok {
		return nil, noop, E.New("DNS rules cannot be hot loaded")
	}
	routeRules, err := json.UnmarshalExtendedContext[[]option.Rule](server.ctx, request.RouteRules)
	if err != nil {
		return nil, noop, E.Cause(err, "invalid routeRules")
	}
	if routeRules == nil {
		return nil, noop, E.New("routeRules must be an array")
	}
	dnsRules, err := json.UnmarshalExtendedContext[[]option.DNSRule](server.ctx, request.DNSRules)
	if err != nil {
		return nil, noop, E.Cause(err, "invalid dnsRules")
	}
	if dnsRules == nil {
		return nil, noop, E.New("dnsRules must be an array")
	}
	if err = router.OpenboxValidateDNSRules(dnsRules); err != nil {
		return nil, noop, err
	}
	commitRoute, discardRoute, err := router.OpenboxPrepareRules(routeRules)
	if err != nil {
		return nil, noop, err
	}
	commitDNS, discardDNS, err := dnsRouter.OpenboxPrepareRules(dnsRules)
	if err != nil {
		discardRoute()
		return nil, noop, err
	}
	return func() error {
		if err := commitDNS(); err != nil {
			return err
		}
		commitRoute()
		return nil
	}, func() { discardRoute(); discardDNS() }, nil
}
