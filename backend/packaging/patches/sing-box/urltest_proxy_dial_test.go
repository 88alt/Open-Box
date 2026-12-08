package urltest

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type slowDialOutbound struct {
	outboundType string
	tag          string
	address      string
	dialDelay    time.Duration
}

func (o *slowDialOutbound) Type() string          { return o.outboundType }
func (o *slowDialOutbound) Tag() string           { return o.tag }
func (o *slowDialOutbound) Network() []string     { return []string{N.NetworkTCP} }
func (o *slowDialOutbound) Dependencies() []string { return nil }

func (o *slowDialOutbound) DialContext(ctx context.Context, network string, _ M.Socksaddr) (net.Conn, error) {
	select {
	case <-time.After(o.dialDelay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return (&net.Dialer{}).DialContext(ctx, network, o.address)
}

func (*slowDialOutbound) ListenPacket(context.Context, M.Socksaddr) (net.PacketConn, error) {
	return nil, errors.New("unexpected UDP probe")
}

type slowDialGroup struct {
	tag      string
	selected adapter.Outbound
}

func (g *slowDialGroup) Type() string          { return C.TypeSelector }
func (g *slowDialGroup) Tag() string           { return g.tag }
func (g *slowDialGroup) Network() []string     { return []string{N.NetworkTCP} }
func (g *slowDialGroup) Dependencies() []string { return []string{g.selected.Tag()} }
func (g *slowDialGroup) All() []string         { return []string{g.selected.Tag()} }
func (g *slowDialGroup) Selected(string) adapter.Outbound {
	return g.selected
}
func (g *slowDialGroup) AttachConnection(io.Closer) func() { return func() {} }
func (g *slowDialGroup) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	return g.selected.DialContext(ctx, network, destination)
}
func (g *slowDialGroup) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return g.selected.ListenPacket(ctx, destination)
}

// TestOpenBoxURLTestProxyDialExcludesChainHandshake aligns sing-box URLTest
// timing with Open-Box mihomo: non-direct proxy outbounds (including SOCKS5 /
// HTTP chain proxies whose handshake completes inside DialContext) exclude dial
// and handshake setup from reported delay, while direct outbounds keep it.
func TestOpenBoxURLTestProxyDialExcludesChainHandshake(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(15 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	socksChain := &slowDialOutbound{
		outboundType: C.TypeSOCKS,
		tag:          "socks-chain-proxy",
		address:      srv.Listener.Addr().String(),
		dialDelay:    220 * time.Millisecond,
	}
	delay, err := URLTest(ctx, srv.URL, socksChain)
	if err != nil {
		t.Fatalf("socks chain URLTest failed: %v", err)
	}
	if delay >= 150 {
		t.Fatalf("socks chain URLTest included 220ms dial/handshake delay: got %dms", delay)
	}

	direct := &slowDialOutbound{
		outboundType: C.TypeDirect,
		tag:          "direct",
		address:      srv.Listener.Addr().String(),
		dialDelay:    120 * time.Millisecond,
	}
	directDelay, err := URLTest(ctx, srv.URL, direct)
	if err != nil {
		t.Fatalf("direct URLTest failed: %v", err)
	}
	if directDelay < 120 {
		t.Fatalf("direct URLTest should retain dial delay (>=120ms), got %dms", directDelay)
	}

	directGroup := &slowDialGroup{tag: "direct-group", selected: direct}
	directGroupDelay, err := URLTest(ctx, srv.URL, directGroup)
	if err != nil {
		t.Fatalf("direct group URLTest failed: %v", err)
	}
	if directGroupDelay < 120 {
		t.Fatalf("direct group URLTest should retain dial delay (>=120ms), got %dms", directGroupDelay)
	}

	proxyGroup := &slowDialGroup{tag: "proxy-group", selected: socksChain}
	proxyGroupDelay, err := URLTest(ctx, srv.URL, proxyGroup)
	if err != nil {
		t.Fatalf("proxy group URLTest failed: %v", err)
	}
	if proxyGroupDelay >= 150 {
		t.Fatalf("proxy group URLTest included 220ms dial/handshake delay: got %dms", proxyGroupDelay)
	}
}

func TestOpenBoxURLTestProxyDialHeadFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Connection", "close")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		time.Sleep(15 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	socksChain := &slowDialOutbound{
		outboundType: C.TypeSOCKS,
		tag:          "socks-chain-head-fallback",
		address:      srv.Listener.Addr().String(),
		dialDelay:    220 * time.Millisecond,
	}
	delay, err := URLTest(ctx, srv.URL, socksChain)
	if err != nil {
		t.Fatalf("HEAD->GET fallback URLTest failed: %v", err)
	}
	if delay >= 150 {
		t.Fatalf("HEAD->GET fallback included 220ms dial/handshake delay: got %dms", delay)
	}
}
