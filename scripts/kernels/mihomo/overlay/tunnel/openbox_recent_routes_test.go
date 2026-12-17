package tunnel

import (
	"context"
	"errors"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	OB "github.com/metacubex/mihomo/component/openbox"
	C "github.com/metacubex/mihomo/constant"
)

type stubRecentRule struct {
	tp      C.RuleType
	payload string
	adapter string
}

func (r stubRecentRule) RuleType() C.RuleType { return r.tp }
func (r stubRecentRule) Match(*C.Metadata, C.RuleMatchHelper) (bool, string) {
	return true, r.adapter
}
func (r stubRecentRule) Adapter() string      { return r.adapter }
func (r stubRecentRule) Payload() string      { return r.payload }
func (r stubRecentRule) ShouldResolveIP() bool { return false }
func (r stubRecentRule) ShouldFindProcess() bool {
	return false
}
func (r stubRecentRule) ProviderNames() []string { return nil }

type stubRecentProxy struct {
	C.Proxy
	name string
	tp   C.AdapterType
	next C.Proxy
}

func (p *stubRecentProxy) Name() string                      { return p.name }
func (p *stubRecentProxy) Type() C.AdapterType               { return p.tp }
func (p *stubRecentProxy) Unwrap(*C.Metadata, bool) C.Proxy  { return p.next }
func (p *stubRecentProxy) DialContext(context.Context, *C.Metadata) (C.Conn, error) {
	return nil, nil
}

type stubRecentConn struct {
	chains    C.Chain
	remoteDst string
}

func (c stubRecentConn) Chains() C.Chain                 { return c.chains }
func (c stubRecentConn) ProviderChains() C.Chain         { return nil }
func (c stubRecentConn) AppendToChains(C.ProxyAdapter)   {}
func (c stubRecentConn) RemoteDestination() string       { return c.remoteDst }

func TestOpenBoxRecentRoutesUnwrapLifecycleAndRingBounds(t *testing.T) {
	var ring openBoxRecentRouteRing
	now := time.Now()

	direct := &stubRecentProxy{name: "__openbox_builtin_DIRECT", tp: C.Direct}
	reject := &stubRecentProxy{name: "__openbox_builtin_REJECT", tp: C.Reject}
	groupProxy := &stubRecentProxy{name: "国外", tp: C.Selector, next: direct}

	// 1. INNER connections must not enter the recent routes buffer.
	innerMeta := &C.Metadata{
		NetWork: C.TCP,
		Type:    C.INNER,
		SrcIP:   netip.MustParseAddr("127.0.0.1"),
		DstIP:   netip.MustParseAddr("1.1.1.1"),
		SrcPort: 10000,
		DstPort: 443,
	}
	ring.begin(now, uuid.Nil, innerMeta, innerMeta.DstIP, groupProxy, nil)
	if got := ring.snapshot(now); len(got) != 0 {
		t.Fatalf("expected INNER metadata to be ignored, got %d", len(got))
	}

	// 2. FakeIP cleared DstIP preserves OriginDstIP and unwraps chains immediately in "dialing" state.
	id1, _ := uuid.NewV4()
	fakeOrig := netip.MustParseAddr("198.18.0.42")
	meta1 := &C.Metadata{
		NetWork: C.TCP,
		Type:    C.REDIR,
		SrcIP:   netip.MustParseAddr("10.0.0.160"),
		DstIP:   netip.Addr{}, // cleared by preHandleMetadata for FakeIP
		SrcPort: 51234,
		DstPort: 443,
		Host:    "example.com",
		DNSMode: C.DNSFakeIP,
	}
	rule1 := stubRecentRule{tp: C.DomainSuffix, payload: "example.com", adapter: "国外"}
	h1 := ring.begin(now, id1, meta1, fakeOrig, groupProxy, rule1)
	snap := ring.snapshot(now)
	if len(snap) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(snap))
	}
	if snap[0].DialState != "dialing" {
		t.Fatalf("expected dialing state, got %q", snap[0].DialState)
	}
	if snap[0].Metadata.DstIP != "" || snap[0].Metadata.OriginDstIP != "198.18.0.42" {
		t.Fatalf("unexpected FakeIP dst metadata: %+v", snap[0].Metadata)
	}
	if len(snap[0].Chains) != 2 || snap[0].Chains[0] != "__openbox_builtin_DIRECT" || snap[0].Chains[1] != "国外" {
		t.Fatalf("unexpected unwrapped chains: %v", snap[0].Chains)
	}

	// Transition to failed state.
	h1.finish(412*time.Millisecond, nil, meta1, meta1, errors.New("dial tcp: i/o timeout"))
	snap = ring.snapshot(now)
	if snap[0].DialState != "failed" || snap[0].DialMs != 412 || snap[0].DialError != "dial tcp: i/o timeout" {
		t.Fatalf("unexpected failed entry: %+v", snap[0])
	}

	// 3. Reject leaf marks dialState="rejected" even when DialContext returns nil error.
	groupReject := &stubRecentProxy{name: "国外", tp: C.Selector, next: reject}
	id2, _ := uuid.NewV4()
	meta2 := &C.Metadata{
		NetWork: C.TCP,
		Type:    C.HTTP,
		SrcIP:   netip.MustParseAddr("127.0.0.1"),
		DstIP:   netip.MustParseAddr("2001:4860:4860::8888"),
		SrcPort: 52000,
		DstPort: 443,
	}
	h2 := ring.begin(now.Add(time.Millisecond), id2, meta2, meta2.DstIP, groupReject, stubRecentRule{tp: C.IPCIDR, payload: "::/0", adapter: reject.Name()})
	h2.finish(2*time.Millisecond, stubRecentConn{chains: C.Chain{reject.Name(), "国外"}}, meta2, meta2, nil)
	snap = ring.snapshot(now.Add(2 * time.Millisecond))
	if len(snap) != 2 || snap[0].ID != id2.String() || snap[0].DialState != "rejected" {
		t.Fatalf("expected newest entry rejected, got %+v", snap[0])
	}

	// 4. Established connection records runtime chains, proxyHops, and remoteDestination.
	id3, _ := uuid.NewV4()
	meta3 := meta1.Clone()
	h3 := ring.begin(now.Add(3*time.Millisecond), id3, meta3, fakeOrig, direct, rule1)
	meta3.ProxyHops = C.Chain{"Relay-JP"}
	dialedMeta := meta3.Clone()
	dialedMeta.DstIP = netip.MustParseAddr("93.184.216.34")
	h3.finish(85*time.Millisecond, stubRecentConn{
		chains:    C.Chain{"HK-01", "香港自动", "国外"},
		remoteDst: "93.184.216.34",
	}, meta3, dialedMeta, nil)
	snap = ring.snapshot(now.Add(4 * time.Millisecond))
	if snap[0].DialState != "established" || snap[0].DialMs != 85 || snap[0].Metadata.DstIP != "93.184.216.34" || snap[0].Metadata.RemoteDst != "93.184.216.34" {
		t.Fatalf("unexpected established entry: %+v", snap[0])
	}
	if len(snap[0].Metadata.ProxyHops) != 1 || snap[0].Metadata.ProxyHops[0] != "Relay-JP" {
		t.Fatalf("unexpected proxyHops: %v", snap[0].Metadata.ProxyHops)
	}
	if len(snap[0].Chains) != 3 || snap[0].Chains[0] != "HK-01" || snap[0].Chains[2] != "国外" {
		t.Fatalf("unexpected runtime chains: %v", snap[0].Chains)
	}

	// 5. Ring wrap-around & TTL expiration.
	base := now.Add(10 * time.Second)
	for i := range openBoxRecentRoutesLimit + 20 {
		m := &C.Metadata{
			NetWork: C.TCP,
			Type:    C.REDIR,
			SrcIP:   netip.MustParseAddr("10.0.0.160"),
			DstIP:   netip.MustParseAddr("8.8.8.8"),
			SrcPort: uint16(30000 + i),
			DstPort: 443,
		}
		ring.begin(base.Add(time.Duration(i)*time.Millisecond), uuid.Nil, m, m.DstIP, direct, nil)
	}
	wrapped := ring.snapshot(base.Add(time.Second))
	if len(wrapped) != openBoxRecentRoutesLimit {
		t.Fatalf("expected %d entries after wrap, got %d", openBoxRecentRoutesLimit, len(wrapped))
	}
	lastPort := strconv.Itoa(30000 + openBoxRecentRoutesLimit + 19)
	if wrapped[0].Metadata.SrcPort != lastPort {
		t.Fatalf("expected newest srcPort %s, got %s", lastPort, wrapped[0].Metadata.SrcPort)
	}
	expired := ring.snapshot(base.Add(openBoxRecentRouteMaxAge + time.Minute))
	if len(expired) != 0 {
		t.Fatalf("expected expired entries to be filtered out, got %d", len(expired))
	}
}

func TestOpenBoxAutomaticConnectionsVersionGated(t *testing.T) {
	prevStatus := Status()
	prevSpacing := OB.ProbeSpacing
	OB.ProbeSpacing = 0
	OB.Reset(nil)
	OB.SetGroupInspector(func(any, OB.ProbeCondition) (bool, bool) { return true, false })
	defer func() {
		status.Store(prevStatus)
		OB.SetGroupInspector(nil)
		OB.Reset(nil)
		OB.ProbeSpacing = prevSpacing
	}()

	status.Store(Running)
	v0 := OB.ConfirmedFailureVersion()
	// Steady state: unchanged version is skipped immediately without advancing.
	if got := pollOpenBoxAutomaticConnections(v0); got != v0 {
		t.Fatalf("steady state version changed: got %d want %d", got, v0)
	}

	// Trigger a new confirmed failure while tunnel is NOT Running: must not consume version.
	status.Store(Suspend)
	c := OB.Condition(t.Name()+"-leaf", "http://conn-ver.invalid", "")
	_, _ = OB.Probe(context.Background(), "leaf-id", c, func(context.Context) (uint16, error) {
		return 0, errors.New("dial failed")
	})
	v1 := OB.ConfirmedFailureVersion()
	if v1 <= v0 {
		t.Fatalf("expected ConfirmedFailureVersion bump, got v0=%d v1=%d", v0, v1)
	}
	if got := pollOpenBoxAutomaticConnections(v0); got != v0 {
		t.Fatalf("non-running status unexpectedly consumed version: got %d want %d", got, v0)
	}

	// Once Running, poll processes the new version and advances lastVersion.
	status.Store(Running)
	if got := pollOpenBoxAutomaticConnections(v0); got != v1 {
		t.Fatalf("running poll did not advance version: got %d want %d", got, v1)
	}
	// Repeated failure on same already-confirmed leaf keeps version steady (O(1) skip).
	_, _ = OB.Probe(OB.WithProbeOptions(context.Background(), OB.ProbeOptions{Force: true}), "leaf-id", c, func(context.Context) (uint16, error) {
		return 0, errors.New("still failing")
	})
	if got := pollOpenBoxAutomaticConnections(v1); got != v1 || OB.ConfirmedFailureVersion() != v1 {
		t.Fatalf("steady-state repeated failure bumped version: got=%d current=%d want=%d", got, OB.ConfirmedFailureVersion(), v1)
	}
}
