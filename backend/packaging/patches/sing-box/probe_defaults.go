package urltest

import (
	"context"
	"sync/atomic"
	"time"
)

// Shared by scheduled URLTest checks, failure confirmations and load balancing.
// Explicit manual probe timeouts and application dialing keep their own budgets.
const BackgroundProbeTimeout = 5 * time.Second

var defaultProbeTimeoutNs atomic.Int64

func init() {
	defaultProbeTimeoutNs.Store(int64(BackgroundProbeTimeout))
}

func DefaultProbeTimeout() time.Duration {
	if ns := defaultProbeTimeoutNs.Load(); ns > 0 {
		return time.Duration(ns)
	}
	return BackgroundProbeTimeout
}

func SetDefaultProbeTimeout(d time.Duration) {
	if d >= time.Second && d <= 60*time.Second {
		defaultProbeTimeoutNs.Store(int64(d))
	}
}

type bandwidthResolverKey struct{}

func WithBandwidthResolver(ctx context.Context, resolve func()) context.Context {
	if resolve == nil {
		return ctx
	}
	return context.WithValue(ctx, bandwidthResolverKey{}, resolve)
}

func ResolveBandwidthContext(ctx context.Context) {
	if ctx == nil {
		return
	}
	if resolve, ok := ctx.Value(bandwidthResolverKey{}).(func()); ok && resolve != nil {
		resolve()
	}
}
