package log

import (
	"context"
	"net/netip"
)

type routeChainKey struct{}
type routeSourceKey struct{}
type nodeProbeKey struct{}

func ContextWithNodeProbe(ctx context.Context) context.Context {
	return context.WithValue(ctx, nodeProbeKey{}, true)
}

func IsNodeProbe(ctx context.Context) bool {
	return ctx != nil && ctx.Value(nodeProbeKey{}) == true
}

// Chains use the Clash API order (leaf first) and are immutable once attached.
func ContextWithRouteChain(ctx context.Context, chains []string) context.Context {
	return context.WithValue(ctx, routeChainKey{}, chains)
}

func RouteChainFromContext(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	chains, _ := ctx.Value(routeChainKey{}).([]string)
	return chains
}

func ContextWithRouteSource(ctx context.Context, source netip.Addr) context.Context {
	source = source.Unmap()
	if !source.IsValid() || source.IsUnspecified() {
		return ctx
	}
	return context.WithValue(ctx, routeSourceKey{}, source)
}

func RouteSourceFromContext(ctx context.Context) string {
	if ctx != nil {
		if source, ok := ctx.Value(routeSourceKey{}).(netip.Addr); ok {
			return source.String()
		}
	}
	return ""
}

// Each concurrent dial attempt has its own snapshot. A background probe
// without a routed connection must not acquire a target routing chain.
func ContextWithRouteLeaf(ctx context.Context, leaf string) context.Context {
	chains := RouteChainFromContext(ctx)
	if len(chains) == 0 {
		return ctx
	}
	return ContextWithRouteChain(ctx, append([]string{leaf}, chains...))
}
