package route

import (
	"context"
	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
	"net"
	"testing"
)

type businessFallbackOwner struct {
	adapter.Outbound
	enabled bool
}

func (o *businessFallbackOwner) BusinessPreferenceEnabled() bool                         { return o.enabled }
func (o *businessFallbackOwner) DialFallbackContext(ctx context.Context) context.Context { return ctx }
func (o *businessFallbackOwner) DialContextWithFallback(context.Context, string, M.Socksaddr, adapter.Outbound) (net.Conn, error) {
	return nil, nil
}
func TestOpenBoxBusinessPreferenceNestedOwner(t *testing.T) {
	outer, inner := &businessFallbackOwner{}, &businessFallbackOwner{enabled: true}
	for _, tc := range []struct {
		outer, inner bool
		owner        *businessFallbackOwner
	}{{false, true, inner}, {true, true, outer}, {false, false, outer}} {
		outer.enabled, inner.enabled = tc.outer, tc.inner
		dialer := urlTestFallbackDialer(nil, []adapter.Outbound{outer, inner}).(*fallbackDialer)
		if dialer.group != tc.owner {
			t.Fatal("nested enabled business policy swallowed or multiple budget owners")
		}
	}
}
