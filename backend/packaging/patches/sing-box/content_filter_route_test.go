package route

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type openBoxScriptRouter struct{}

func (openBoxScriptRouter) RouteConnectionEx(ctx context.Context, conn net.Conn, metadata adapter.InboundContext, close N.CloseHandlerFunc) {
	defer close(nil)
	var b [1]byte
	if _, err := conn.Read(b[:]); err == nil {
		_, _ = conn.Write(b[:])
	}
}

func TestOpenBoxScriptDialDoesNotWaitForFirstPacket(t *testing.T) {
	u := &openboxFilterUpstream{router: openBoxScriptRouter{}}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	conn, err := u.ScriptDialContext(ctx, "tcp", "example.test:443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if time.Since(start) > 100*time.Millisecond {
		t.Fatal("script dial waited for data before returning the writer")
	}
	go func() { _, _ = conn.Write([]byte("x")) }()
	var got [1]byte
	if _, err := io.ReadFull(conn, got[:]); err != nil || got[0] != 'x' {
		t.Fatalf("routed exchange: %q %v", got, err)
	}
}

type openBoxFilterDialer struct {
	adapter.Outbound
	want netip.Addr
}

func (d openBoxFilterDialer) DialContext(ctx context.Context, network string, addr M.Socksaddr) (net.Conn, error) {
	meta := adapter.ContextFrom(ctx)
	meta.Domain = "dial mutated metadata"
	if addr.Addr != d.want {
		return nil, io.ErrUnexpectedEOF
	}
	return nil, io.EOF
}

func TestOpenBoxFilterDialPreservesAddressesAndMetadata(t *testing.T) {
	address := netip.MustParseAddr("203.0.113.7")
	u := &openboxFilterUpstream{outbound: openBoxFilterDialer{want: address}, metadata: adapter.InboundContext{Domain: "original", Destination: M.ParseSocksaddr("example.test:443"), DestinationAddresses: []netip.Addr{address}}}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := u.DialContext(context.Background(), nil); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if !errors.Is(err, io.EOF) {
			t.Fatalf("resolved address was discarded: %v", err)
		}
	}
	if u.metadata.Domain != "original" {
		t.Fatal("parallel dials mutated shared metadata")
	}
}

type openBoxFilterFallback struct {
	adapter.Outbound
	called bool
}
type openBoxFilterBudgetKey struct{}

func (g *openBoxFilterFallback) DialFallbackContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, openBoxFilterBudgetKey{}, true)
}
func (g *openBoxFilterFallback) DialContextWithFallback(ctx context.Context, network string, addr M.Socksaddr, leaf adapter.Outbound) (net.Conn, error) {
	g.called = true
	if ctx.Value(openBoxFilterBudgetKey{}) != true {
		return nil, io.ErrUnexpectedEOF
	}
	return nil, io.EOF
}
func TestOpenBoxFilterDialUsesURLTestFallback(t *testing.T) {
	group := new(openBoxFilterFallback)
	leaf := openBoxFilterDialer{want: netip.MustParseAddr("203.0.113.7")}
	u := &openboxFilterUpstream{outbound: leaf, metadata: adapter.InboundContext{Destination: M.ParseSocksaddr("example.test:443"), OutboundChain: []adapter.Outbound{group, leaf}}}
	_, err := u.DialContext(context.Background(), nil)
	if !group.called || !errors.Is(err, io.EOF) {
		t.Fatal("filter bypassed bounded URLTest fallback", err)
	}
}
