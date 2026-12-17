package group

import (
	"context"
	"errors"
	"github.com/sagernet/sing-box/adapter"
	O "github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/common/interrupt"
	"github.com/sagernet/sing-box/common/urltest"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

type recoveryLeaf struct {
	adapter.Outbound
	tag   string
	calls atomic.Int32
	dial  func(context.Context) (net.Conn, error)
}

func (o *recoveryLeaf) Tag() string       { return o.tag }
func (o *recoveryLeaf) Type() string      { return "shadowsocks" }
func (o *recoveryLeaf) Network() []string { return []string{N.NetworkTCP} }
func (o *recoveryLeaf) DialContext(ctx context.Context, _ string, _ M.Socksaddr) (net.Conn, error) {
	o.calls.Add(1)
	return o.dial(ctx)
}
func recoveryGroup(t *testing.T, leaves ...*recoveryLeaf) *URLTest {
	t.Helper()
	h := urltest.NewHistoryStorage()
	t.Cleanup(func() { h.Close() })
	m := &isolationManager{leaves: map[string]adapter.Outbound{}}
	g := &URLTestGroup{history: h, outbound: m, link: "http://probe.example/test", interval: time.Hour, interruptGroup: interrupt.NewGroup()}
	for _, o := range leaves {
		m.leaves[o.tag] = o
		g.outbounds = append(g.outbounds, o)
	}
	g.selectedOutboundTCP = leaves[0]
	g.selectedOutboundUDP = leaves[0]
	return &URLTest{Adapter: O.NewAdapter("urltest", "test", []string{N.NetworkTCP}, nil), group: g, logger: log.NewNOPFactory().NewLogger("test")}
}
func seedRecovery(g *URLTest, tag string, link string) {
	g.group.history.Probe(context.Background(), tag, link, time.Hour, true, func(context.Context) (uint16, error) { return 30, nil })
}
func downRecovery(context.Context) (net.Conn, error) { return nil, errors.New("connection refused") }
func TestOpenBoxDialFallbackOneRequest(t *testing.T) {
	a := &recoveryLeaf{tag: "a", dial: downRecovery}
	var held context.Context
	peer := make(chan net.Conn, 1)
	b := &recoveryLeaf{tag: "b", dial: func(ctx context.Context) (net.Conn, error) { held = ctx; x, y := net.Pipe(); peer <- y; return x, nil }}
	g := recoveryGroup(t, a, b)
	seedRecovery(g, "b", g.group.ProbeLink())
	metadata := adapter.InboundContext{OutboundChain: []adapter.Outbound{g, a}}
	ctx := adapter.WithContext(context.Background(), &metadata)
	old := dialFallbackTimeout
	dialFallbackTimeout = 60 * time.Millisecond
	t.Cleanup(func() { dialFallbackTimeout = old })
	conn, err := g.DialContext(ctx, N.NetworkTCP, M.ParseSocksaddr("example.org:443"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	remote := <-peer
	defer remote.Close()
	result := make(chan string, 1)
	go func() {
		buf := make([]byte, 4)
		_, err := io.ReadFull(remote, buf)
		if err != nil {
			result <- err.Error()
		} else {
			result <- string(buf)
		}
	}()
	time.Sleep(80 * time.Millisecond)
	if held.Err() != nil {
		t.Fatal("successful lazy connection was cancelled", held.Err())
	}
	if _, err = conn.Write([]byte("once")); err != nil {
		t.Fatal(err)
	}
	if got := <-result; got != "once" {
		t.Fatal(got)
	}
	if a.calls.Load() != 1 || b.calls.Load() != 1 || g.Selected(N.NetworkTCP) != a {
		t.Fatal("unbounded attempts or premature global switch")
	}
	if metadata.OutboundChain[len(metadata.OutboundChain)-1] != b {
		t.Fatal("connection reports the failed primary")
	}
	conn.Close() // twice must not detach nested registrations twice
}
func TestOpenBoxDialFallbackBounds(t *testing.T) {
	old := dialFallbackTimeout
	dialFallbackTimeout = 80 * time.Millisecond
	t.Cleanup(func() { dialFallbackTimeout = old })
	wait := func(ctx context.Context) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }
	a, b := &recoveryLeaf{tag: "a", dial: wait}, &recoveryLeaf{tag: "b", dial: wait}
	g := recoveryGroup(t, a, b)
	seedRecovery(g, "b", g.group.ProbeLink())
	start := time.Now()
	ctx := g.DialFallbackContext(context.Background())
	_, err := g.DialContextWithFallback(ctx, N.NetworkTCP, M.ParseSocksaddr("example.org:443"), a)
	if err == nil || time.Since(start) > 300*time.Millisecond || a.calls.Load() != 1 || b.calls.Load() != 1 {
		t.Fatal("attempt/deadline bound failed", err, a.calls.Load(), b.calls.Load())
	}
	_, _ = g.DialContextWithFallback(ctx, N.NetworkTCP, M.ParseSocksaddr("192.0.2.2:443"), a)
	if a.calls.Load() != 1 || b.calls.Load() != 1 {
		t.Fatal("address fallback multiplied retry budget")
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _ = g.DialContext(cancelCtx, N.NetworkTCP, M.ParseSocksaddr("example.org:443"))
	if a.calls.Load() != 1 {
		t.Fatal("cancelled caller dialled")
	}
}
func TestOpenBoxDialFallbackExactConditionAndSaturation(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a", dial: downRecovery}, &recoveryLeaf{tag: "b", dial: downRecovery}
	g := recoveryGroup(t, a, b)
	seedRecovery(g, "b", "http://other.example/test")
	_, _ = g.DialContext(context.Background(), N.NetworkTCP, M.ParseSocksaddr("example.org:443"))
	if b.calls.Load() != 0 {
		t.Fatal("different test URL proved backup eligibility")
	}
	seedRecovery(g, "b", g.group.ProbeLink())
	for i := 0; i < cap(fallbackDialSlots); i++ {
		fallbackDialSlots <- struct{}{}
	}
	defer func() {
		for i := 0; i < cap(fallbackDialSlots); i++ {
			<-fallbackDialSlots
		}
	}()
	_, _ = g.DialContext(context.Background(), N.NetworkTCP, M.ParseSocksaddr("example.org:443"))
	if b.calls.Load() != 0 {
		t.Fatal("fallback exceeded its own concurrency cap")
	}
}
func TestOpenBoxDialMissingHistoryReselect(t *testing.T) {
	old := urltest.ConfirmDelay
	urltest.ConfirmDelay = 25 * time.Millisecond
	t.Cleanup(func() { urltest.ConfirmDelay = old })
	a, b := &recoveryLeaf{tag: "a", dial: downRecovery}, &recoveryLeaf{tag: "b", dial: downRecovery}
	g := recoveryGroup(t, a, b)
	seedRecovery(g, "b", g.group.ProbeLink())
	defer g.group.history.RegisterGroup(g.group)()
	// Exercise a real failure notification, not the /delay API's update defer.
	g.ConfirmFailure(a, N.NetworkTCP)
	if g.Selected(N.NetworkTCP) != a {
		t.Fatal("transient failure switched immediately")
	}
	deadline := time.Now().Add(3 * time.Second)
	for g.group.history.Confirming("a", g.group.ProbeLink()) && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if g.Selected(N.NetworkTCP) != b || a.calls.Load() != 1 {
		t.Fatal("missing scoped history did not complete confirmation/reselection", a.calls.Load())
	}
	snap := g.group.history.Snapshot([]urltest.ProbeCondition{{Tag: "a", URL: g.group.link}})
	c := snap.Results[0].Confirmation
	if c == nil || c.Stage != "done" || c.Outcome != "failed" || c.StartedAt == 0 || c.FinishedAt < c.StartedAt {
		t.Fatal("missing confirmation lifecycle", c)
	}
}

func TestOpenBoxDialReplacedLeafCannotConfirm(t *testing.T) {
	old := &recoveryLeaf{tag: "a", dial: downRecovery}
	fresh := &recoveryLeaf{tag: "a", dial: downRecovery}
	g := recoveryGroup(t, old)
	seedRecovery(g, "a", g.group.ProbeLink())
	defer g.group.history.RegisterGroup(g.group)()
	g.group.outbound.(*isolationManager).leaves["a"] = fresh
	g.ConfirmFailure(old, N.NetworkTCP)
	if g.group.history.Confirming("a", g.group.ProbeLink()) {
		t.Fatal("old dial scheduled confirmation for replacement")
	}
}

func TestOpenBoxDialFallbackFreshWindowAndThirdBackup(t *testing.T) {
	a := &recoveryLeaf{tag: "a", dial: downRecovery}
	b := &recoveryLeaf{tag: "b", dial: downRecovery}
	c := &recoveryLeaf{tag: "c", dial: func(context.Context) (net.Conn, error) { x, y := net.Pipe(); y.Close(); return x, nil }}
	g := recoveryGroup(t, a, b, c)
	g.group.interval = 60 * time.Second
	g.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	// Seed histories slightly older than 1*interval (75s ago), still within 2*interval.
	now := time.Now()
	staleButUsable := now.Add(-75 * time.Second)
	for _, leaf := range []*recoveryLeaf{a, b, c} {
		g.group.history.Probe(context.Background(), leaf.tag, g.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) { return 30, nil })
		if h := g.group.history.LoadProbeHistory(leaf.tag, g.group.ProbeLink()); h != nil {
			h.Time = staleButUsable
		}
	}
	dst := M.ParseSocksaddr("third-backup.example:443")
	key := businessTarget{dst, 0}
	// Mark primary a down in business preference and b as preferred, then fail b on dial.
	g.business.record(key, a, now.Add(-2*time.Second), 0)
	g.business.record(key, a, now.Add(-time.Second), 0)
	g.business.record(key, b, now.Add(-time.Second), 50*time.Millisecond)
	meta := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g, a}}
	conn, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta), N.NetworkTCP, dst, a)
	if err != nil {
		t.Fatalf("expected fallback to healthy third backup c, got err=%v", err)
	}
	conn.Close()
	if a.calls.Load() != 0 || b.calls.Load() != 1 || c.calls.Load() != 1 {
		t.Fatalf("expected b then c without retrying excluded a, got a=%d b=%d c=%d", a.calls.Load(), b.calls.Load(), c.calls.Load())
	}
}

func TestOpenBoxDialFallbackPostDialFailureTriggersConfirm(t *testing.T) {
	old := urltest.ConfirmDelay
	urltest.ConfirmDelay = 25 * time.Millisecond
	t.Cleanup(func() { urltest.ConfirmDelay = old })
	a := &recoveryLeaf{tag: "a", dial: func(context.Context) (net.Conn, error) {
		left, right := net.Pipe()
		go func() {
			defer right.Close()
			_, _ = io.ReadFull(right, make([]byte, 1))
		}()
		return left, nil
	}}
	b := &recoveryLeaf{tag: "b", dial: downRecovery}
	g := recoveryGroup(t, a, b)
	seedRecovery(g, "a", g.group.ProbeLink())
	seedRecovery(g, "b", g.group.ProbeLink())
	g.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	defer g.group.history.RegisterGroup(g.group)()
	dst := M.ParseSocksaddr("deferred-eof.example:443")
	meta := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g, a}}
	conn, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta), N.NetworkTCP, dst, a)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(time.Second))
	if _, err = conn.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	_, _ = conn.Read(make([]byte, 1))
	conn.Close()
	if !g.group.history.Confirming("a", g.group.ProbeLink()) {
		t.Fatal("post-dial pre-response EOF did not trigger URLTest confirmation")
	}
}

func TestOpenBoxBusinessPreferenceStatusWaitsForInitialSelection(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a", dial: downRecovery}, &recoveryLeaf{tag: "b", dial: downRecovery}
	g := recoveryGroup(t, a, b)
	g.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	seedRecovery(g, "a", g.group.ProbeLink())
	seedRecovery(g, "b", g.group.ProbeLink())
	g.group.selectedOutboundTCP = nil
	if status := g.BusinessPreferenceStatus(time.Now()); status.HasBackup {
		t.Fatal("HasBackup reported true before initial selection settled")
	}
	g.group.selectedOutboundTCP = a
	g.group.history.DeleteURLTestHistory("a")
	if status := g.BusinessPreferenceStatus(time.Now()); !status.HasBackup {
		t.Fatal("HasBackup reported false when selected primary lost history but healthy backup exists")
	}
}

func TestOpenBoxDialFallbackRespectsNodeScoreAndTier(t *testing.T) {
	okDial := func(context.Context) (net.Conn, error) { x, y := net.Pipe(); y.Close(); return x, nil }
	primary := &recoveryLeaf{tag: "primary", dial: downRecovery}
	failedBW := &recoveryLeaf{tag: "failed-bw", dial: okDial}
	unmLow := &recoveryLeaf{tag: "unm-low", dial: okDial}
	unmHigh := &recoveryLeaf{tag: "unm-high", dial: okDial}
	measLow := &recoveryLeaf{tag: "meas-low", dial: okDial}
	measHigh := &recoveryLeaf{tag: "meas-high", dial: okDial}
	// Place lowest-latency failed/unmeasured/low-score nodes first so config order or delay cannot win.
	g := recoveryGroup(t, primary, failedBW, unmLow, unmHigh, measLow, measHigh)
	g.bandwidthEnabled = true
	g.group.bandwidthEnabled = true
	g.group.history.Bandwidth().Enable()
	seedSeries := func(tag string, delays ...uint16) {
		for _, d := range delays {
			delay := d
			g.group.history.Probe(context.Background(), tag, g.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) { return delay, nil })
		}
	}
	seedSeries("primary", 20, 20)
	seedSeries("failed-bw", 10, 10)    // lowest delay, download failed
	seedSeries("unm-low", 25, 115, 25) // 25ms last delay, huge jitter -> lower score
	seedSeries("unm-high", 40, 42, 40) // steady -> score 70
	seedSeries("meas-low", 30, 32)     // 30ms, 5 Mbps -> lower measured score
	seedSeries("meas-high", 150, 152)  // 150ms, 300 Mbps -> higher measured score

	now := time.Now()
	bw := g.group.history.Bandwidth()
	bw.Replace(map[string]urltest.BandwidthSample{
		"primary":   {Mbps: 300, At: now.UnixMilli(), PeriodMs: 7200000},
		"meas-low":  {Mbps: 5, At: now.UnixMilli(), PeriodMs: 7200000},
		"meas-high": {Mbps: 300, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	bw.SetFailed(map[string]urltest.BandwidthSample{
		"failed-bw": {At: now.UnixMilli(), PeriodMs: 7200000},
	})

	// Tier 1: dial fallback chooses highest-scoring measured backup (meas-high), not 10ms failed-bw or 30ms meas-low.
	meta := adapter.InboundContext{OutboundChain: []adapter.Outbound{g, primary}}
	conn, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta), N.NetworkTCP, M.ParseSocksaddr("score-backup.example:443"), primary)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if measHigh.calls.Load() != 1 || failedBW.calls.Load() != 0 || measLow.calls.Load() != 0 || unmHigh.calls.Load() != 0 {
		t.Fatalf("expected dial fallback to pick meas-high, calls: measHigh=%d measLow=%d unmHigh=%d failedBW=%d",
			measHigh.calls.Load(), measLow.calls.Load(), unmHigh.calls.Load(), failedBW.calls.Load())
	}

	// Tier 2: excluding measured backups picks highest-scoring unmeasured node (unm-high) ahead of unm-low and failed-bw.
	if backup := g.group.dialBackupExcluding("primary", "meas-high", "meas-low"); backup != unmHigh {
		t.Fatalf("expected Tier 2 dial backup unm-high, got %v", backup)
	}
	// Tier 3: when only failed-bw remains, it still acts as last-resort backup.
	if backup := g.group.dialBackupExcluding("primary", "meas-high", "meas-low", "unm-high", "unm-low"); backup != failedBW {
		t.Fatalf("expected Tier 3 dial backup failed-bw, got %v", backup)
	}
	// Disabled node scoring restores lowest-delay backup (failed-bw, 10ms).
	g.group.bandwidthEnabled = false
	if backup := g.group.dialBackupExcluding("primary"); backup != failedBW {
		t.Fatalf("expected unscored dial backup to choose lowest delay failed-bw, got %v", backup)
	}
}

func TestOpenBoxDialFallbackSkipsBusinessExcludedBackups(t *testing.T) {
	okDial := func(context.Context) (net.Conn, error) { x, y := net.Pipe(); y.Close(); return x, nil }
	a := &recoveryLeaf{tag: "a", dial: downRecovery}
	b := &recoveryLeaf{tag: "b", dial: okDial}
	c := &recoveryLeaf{tag: "c", dial: downRecovery}
	d := &recoveryLeaf{tag: "d", dial: okDial}
	g := recoveryGroup(t, a, b, c, d)
	g.bandwidthEnabled = true
	g.group.bandwidthEnabled = true
	g.group.history.Bandwidth().Enable()
	g.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	for tag, delay := range map[string]uint16{"a": 20, "b": 30, "c": 40, "d": 50} {
		dd := delay
		g.group.history.Probe(context.Background(), tag, g.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) { return dd, nil })
	}
	now := time.Now()
	g.group.history.Bandwidth().Replace(map[string]urltest.BandwidthSample{
		"a": {Mbps: 300, At: now.UnixMilli(), PeriodMs: 7200000},
		"b": {Mbps: 250, At: now.UnixMilli(), PeriodMs: 7200000},
		"c": {Mbps: 200, At: now.UnixMilli(), PeriodMs: 7200000},
		"d": {Mbps: 150, At: now.UnixMilli(), PeriodMs: 7200000},
	})

	// Case 1: A and B are both business-excluded on target1; business picks C, C fails dial -> fallback skips A and B and picks D.
	dst1 := M.ParseSocksaddr("skip-ab.example:443")
	key1 := businessTarget{dst1, 0}
	g.business.record(key1, a, now.Add(-4*time.Second), 0)
	g.business.record(key1, a, now.Add(-2*time.Second), 0)
	g.business.record(key1, b, now.Add(-4*time.Second), 0)
	g.business.record(key1, b, now.Add(-2*time.Second), 0)
	meta1 := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g, a}}
	conn1, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta1), N.NetworkTCP, dst1, a)
	if err != nil {
		t.Fatal(err)
	}
	conn1.Close()
	if a.calls.Load() != 0 || b.calls.Load() != 0 || c.calls.Load() != 1 || d.calls.Load() != 1 {
		t.Fatalf("expected C then D skipping business-excluded A/B, got a=%d b=%d c=%d d=%d",
			a.calls.Load(), b.calls.Load(), c.calls.Load(), d.calls.Load())
	}

	// Case 2: A is baseline (not excluded) and fails dial, while highest-score backup B is business-excluded -> fallback skips B and picks C (okDial).
	c.dial = okDial
	g.group.history.Probe(context.Background(), "c", g.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) { return 40, nil })
	c.calls.Store(0)
	d.calls.Store(0)
	dst2 := M.ParseSocksaddr("skip-b.example:443")
	key2 := businessTarget{dst2, 0}
	g.business.record(key2, b, now.Add(-4*time.Second), 0)
	g.business.record(key2, b, now.Add(-2*time.Second), 0)
	meta2 := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g, a}}
	conn2, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta2), N.NetworkTCP, dst2, a)
	if err != nil {
		t.Fatal(err)
	}
	conn2.Close()
	if a.calls.Load() != 1 || b.calls.Load() != 0 || c.calls.Load() != 1 || d.calls.Load() != 0 {
		t.Fatalf("expected A fail -> C skipping business-excluded B, got a=%d b=%d c=%d d=%d",
			a.calls.Load(), b.calls.Load(), c.calls.Load(), d.calls.Load())
	}
}

func TestOpenBoxDialFallbackLargeGroupAntiStarvationFreshWindow(t *testing.T) {
	oldSpacing := urltest.ProbeSpacing
	urltest.ProbeSpacing = 250 * time.Millisecond
	t.Cleanup(func() { urltest.ProbeSpacing = oldSpacing })

	okDial := func(context.Context) (net.Conn, error) { x, y := net.Pipe(); y.Close(); return x, nil }
	head := &recoveryLeaf{tag: "hk-head", dial: okDial}
	low := &recoveryLeaf{tag: "hk-low", dial: okDial}
	leaves := make([]*recoveryLeaf, 0, 300)
	leaves = append(leaves, head, low)
	for i := 2; i < 300; i++ {
		leaves = append(leaves, &recoveryLeaf{tag: "pad-" + time.Duration(i).String(), dial: okDial})
	}
	g := recoveryGroup(t, leaves...)
	g.group.interval = 60 * time.Second
	g.bandwidthEnabled = true
	g.group.bandwidthEnabled = true
	g.group.history.Bandwidth().Enable()

	now := time.Now()
	seed := func(tag string, delay uint16, age time.Duration) {
		g.group.history.Probe(context.Background(), tag, g.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) { return delay, nil })
		if h := g.group.history.LoadProbeHistory(tag, g.group.ProbeLink()); h != nil {
			h.Time = now.Add(-age)
		}
	}
	// Head node was probed 150s ago (> 120s static window) while 300-node group cycles;
	// low node was probed 10s ago. Head node MUST remain selected and healthy.
	seed("hk-head", 30, 150*time.Second)
	seed("hk-low", 250, 10*time.Second)
	g.group.history.Bandwidth().Replace(map[string]urltest.BandwidthSample{
		"hk-head": {Mbps: 300, At: now.UnixMilli(), PeriodMs: 7200000},
		"hk-low":  {Mbps: 10, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	g.group.selectedOutboundTCP = nil
	if got, ok := g.group.Select(N.NetworkTCP); !ok || got.Tag() != "hk-head" {
		t.Fatalf("large-group URLTest falsely evicted 150s-old healthy head node: got=%v ok=%v", got, ok)
	}
	if !g.BandwidthHealthy("hk-head") {
		t.Fatal("URLTest.BandwidthHealthy rejected 150s-old healthy head node in 300-node group")
	}
	if backup := g.group.dialBackupExcluding("hk-low"); backup != head {
		t.Fatalf("URLTest dialBackupExcluding dropped 150s-old healthy head node: got %v", backup)
	}

	// Real probe failure must immediately evict hk-head despite expanded freshWindow.
	g.group.history.Probe(context.Background(), "hk-head", g.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) {
		return 0, errors.New("unreachable")
	})
	if got, ok := g.group.Select(N.NetworkTCP); !ok || got.Tag() != "hk-low" {
		t.Fatalf("confirmed failed head node survived under expanded freshWindow: got=%v ok=%v", got, ok)
	}
}

func TestOpenBoxDialFallbackLazyBackupAndSinglePassScan(t *testing.T) {
	okDial := func(context.Context) (net.Conn, error) { x, y := net.Pipe(); y.Close(); return x, nil }
	primary := &recoveryLeaf{tag: "primary", dial: okDial}
	leaves := make([]*recoveryLeaf, 0, 250)
	leaves = append(leaves, primary)
	for i := 1; i < 250; i++ {
		leaves = append(leaves, &recoveryLeaf{tag: "n-" + time.Duration(i).String(), dial: okDial})
	}
	g := recoveryGroup(t, leaves...)
	g.group.interval = 60 * time.Second
	g.bandwidthEnabled = true
	g.group.bandwidthEnabled = true
	g.group.history.Bandwidth().Enable()
	g.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)

	// Cold-start pool (250 unprobed nodes with download scoring enabled): previously
	// freshDialBackup called EffectiveFreshWindow + maxKnownTierForBackup on every
	// node in the loop (O(M^2)). Verify single-pass scan stays fast and selects cleanly.
	meta := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g, primary}}
	start := time.Now()
	conn, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta), N.NetworkTCP, M.ParseSocksaddr("cold-fast.example:443"), primary)
	if err != nil {
		t.Fatalf("cold-start dial failed: %v", err)
	}
	conn.Close()
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("250-node cold-start dial took too long (possible O(M^2) regression): %v", elapsed)
	}

	// Verify lazy backup still reserves half the dial budget when primary hangs
	// and falls back cleanly to the highest-scoring healthy backup.
	old := dialFallbackTimeout
	dialFallbackTimeout = 100 * time.Millisecond
	t.Cleanup(func() { dialFallbackTimeout = old })
	hang := &recoveryLeaf{tag: "hang", dial: func(ctx context.Context) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }}
	low := &recoveryLeaf{tag: "low", dial: okDial}
	high := &recoveryLeaf{tag: "high", dial: okDial}
	g2 := recoveryGroup(t, hang, low, high)
	g2.bandwidthEnabled = true
	g2.group.bandwidthEnabled = true
	g2.group.history.Bandwidth().Enable()
	seedRecovery(g2, "low", g2.group.ProbeLink())
	seedRecovery(g2, "high", g2.group.ProbeLink())
	now := time.Now()
	g2.group.history.Bandwidth().Replace(map[string]urltest.BandwidthSample{
		"low":  {Mbps: 10, At: now.UnixMilli(), PeriodMs: 7200000},
		"high": {Mbps: 300, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	meta2 := adapter.InboundContext{OutboundChain: []adapter.Outbound{g2, hang}}
	conn2, err := g2.DialContextWithFallback(adapter.WithContext(context.Background(), &meta2), N.NetworkTCP, M.ParseSocksaddr("lazy-fb.example:443"), hang)
	if err != nil {
		t.Fatalf("lazy backup fallback failed when primary hung: %v", err)
	}
	conn2.Close()
	if high.calls.Load() != 1 || low.calls.Load() != 0 {
		t.Fatalf("expected lazy fallback to pick high-score backup, calls: high=%d low=%d", high.calls.Load(), low.calls.Load())
	}

	// Edge case: observe && len(leaves) == 2 && primaryFrozen != baseline where
	// baseline A is stale, B is the only fresh node (and chosen by business), and
	// C is an unprobed cold-bandwidth node (excluded from leaves because B had
	// maxKnownTier >= 0). When B hangs, hasBackup must still detect C via
	// hasDialBackup(B) and split the budget so fallback reaches C.
	staleBase := &recoveryLeaf{tag: "stale-a", dial: okDial}
	freshHang := &recoveryLeaf{tag: "fresh-b", dial: func(ctx context.Context) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }}
	coldC := &recoveryLeaf{tag: "cold-c", dial: okDial}
	g3 := recoveryGroup(t, staleBase, freshHang, coldC)
	g3.group.interval = 60 * time.Second
	g3.bandwidthEnabled = true
	g3.group.bandwidthEnabled = true
	g3.group.history.Bandwidth().Enable()
	g3.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	seedRecovery(g3, "fresh-b", g3.group.ProbeLink())
	// staleBase has expired probe history; coldC has no probe history (IsProbeUnknown == true).
	g3.group.history.Probe(context.Background(), "stale-a", g3.group.ProbeLink(), time.Hour, true, func(context.Context) (uint16, error) { return 20, nil })
	if h := g3.group.history.LoadProbeHistory("stale-a", g3.group.ProbeLink()); h != nil {
		h.Time = now.Add(-time.Hour)
	}
	g3.group.history.Bandwidth().Replace(map[string]urltest.BandwidthSample{
		"fresh-b": {Mbps: 200, At: now.UnixMilli(), PeriodMs: 7200000},
		"cold-c":  {Mbps: 250, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	edgeDst := M.ParseSocksaddr("cold-edge-fb.example:443")
	edgeKey := businessTarget{edgeDst, 0}
	g3.business.record(edgeKey, staleBase, now.Add(-4*time.Second), 0)
	g3.business.record(edgeKey, staleBase, now.Add(-2*time.Second), 0)
	g3.business.record(edgeKey, freshHang, now.Add(-time.Second), 40*time.Millisecond)
	meta3 := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g3, staleBase}}
	conn3, err := g3.DialContextWithFallback(adapter.WithContext(context.Background(), &meta3), N.NetworkTCP, edgeDst, staleBase)
	if err != nil {
		t.Fatalf("cold-bandwidth backup C was missed when business switched to sole fresh node B: %v", err)
	}
	conn3.Close()
	if freshHang.calls.Load() != 1 || coldC.calls.Load() != 1 || staleBase.calls.Load() != 0 {
		t.Fatalf("expected fresh-b hang -> cold-c fallback, got a=%d b=%d c=%d", staleBase.calls.Load(), freshHang.calls.Load(), coldC.calls.Load())
	}
}
