package log

import "context"

type proxyTransportKey struct{}

// A detour dials a proxy server while carrying the original routing context.
func ContextWithProxyTransport(ctx context.Context) context.Context {
	return context.WithValue(ctx, proxyTransportKey{}, true)
}

func IsProxyTransport(ctx context.Context) bool {
	return ctx != nil && ctx.Value(proxyTransportKey{}) == true
}
