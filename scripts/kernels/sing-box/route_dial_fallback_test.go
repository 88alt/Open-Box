package route

import (
	"context"
	"net"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
)

type fallbackOwnerStub struct {
	adapter.Outbound
}

func (o *fallbackOwnerStub) DialFallbackContext(ctx context.Context) context.Context { return ctx }
func (o *fallbackOwnerStub) DialContextWithFallback(context.Context, string, M.Socksaddr, adapter.Outbound) (net.Conn, error) {
	return nil, nil
}

func TestOpenBoxURLTestFallbackNestedOwner(t *testing.T) {
	outer, inner := &fallbackOwnerStub{}, &fallbackOwnerStub{}
	dialer := urlTestFallbackDialer(nil, []adapter.Outbound{outer, inner}).(*fallbackDialer)
	if dialer.group != outer {
		t.Fatal("outer URLTest fallback owner was not kept")
	}
}
