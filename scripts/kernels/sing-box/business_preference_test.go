package group

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func businessPrefersBackup(p *businessPreference, key businessTarget, a, b adapter.Outbound, now time.Time) bool {
	return p.choose(key, a, b, now) != businessOriginal
}

func TestOpenBoxBusinessPreferenceScopeAndExpiry(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	now := time.Now()
	key := businessTarget{M.ParseSocksaddr("chat.example:443"), 4}
	other := businessTarget{M.ParseSocksaddr("video.example:443"), 4}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	p.record(key, b, now.Add(-20*time.Second), 90*time.Millisecond)
	p.record(key, a, now.Add(-10*time.Second), 0)
	if businessPrefersBackup(p, key, a, b, now) {
		t.Fatal("one failure changed selection")
	}
	p.record(key, a, now.Add(-time.Second), 0)
	if p.choose(key, a, b, now) != businessReliability || businessPrefersBackup(p, other, a, b, now) {
		t.Fatal("confirmed fault did not stay scoped to the target")
	}
	if businessPrefersBackup(p, businessTarget{key.address, 6}, a, b, now) {
		t.Fatal("IPv4 business evidence changed IPv6")
	}
	replacement := &recoveryLeaf{tag: "b"}
	// A replacement can rescue a target-confirmed failure using its own fresh
	// generic health eligibility, but must not inherit the old leaf's samples.
	if reason := p.choose(key, a, replacement, now); reason == businessPerformance || p.targets[key].member(replacement) != nil {
		t.Fatal("replacement inherited business evidence from the old leaf")
	}
	if businessPrefersBackup(p, key, a, b, now.Add(8*time.Hour)) {
		t.Fatal("expired evidence changed selection")
	}
	if len(p.targets) != 0 {
		t.Fatal("expired targets were not released")
	}
}

func TestOpenBoxBusinessPreferenceReliabilityDecaysIndependently(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	key := businessTarget{M.ParseSocksaddr("reliability.example:443"), 0}
	now := time.Now()
	long := newBusinessPreference(nil, 168)
	short := newBusinessPreference(&option.BusinessPreferenceOptions{ReliabilityHalfLifeMinutes: 1, PerformanceTTLSeconds: 60}, 0)
	for _, p := range []*businessPreference{long, short} {
		p.record(key, a, now.Add(-75*time.Second), 0)
		p.record(key, b, now.Add(-10*time.Second), 120*time.Millisecond)
		p.record(key, a, now.Add(-5*time.Second), 0)
	}
	if !businessPrefersBackup(long, key, a, b, now.Add(time.Minute)) || businessPrefersBackup(short, key, a, b, now) {
		t.Fatal("failure evidence did not decay by its own half-life")
	}
	long.record(key, a, now, time.Millisecond)
	if businessPrefersBackup(long, key, a, b, now) {
		t.Fatal("successful response did not reset consecutive failure evidence")
	}
}

func TestOpenBoxBusinessPreferenceRequiresFreshIndependentFlows(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	key := businessTarget{M.ParseSocksaddr("compare.example:443"), 0}
	now := time.Now()
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	short := newBusinessPreference(&option.BusinessPreferenceOptions{PerformanceTTLSeconds: 15}, 0)
	for _, seconds := range []int{100, 80, 45, 30} {
		at := now.Add(-time.Duration(seconds) * time.Second)
		for _, preference := range []*businessPreference{p, short} {
			preference.record(key, a, at, 220*time.Millisecond)
			preference.record(key, b, at, 140*time.Millisecond)
		}
	}
	if p.choose(key, a, b, now) != businessPerformance {
		t.Fatal("candidate with clear repeatable advantage was held")
	}
	if businessPrefersBackup(short, key, a, b, now) {
		t.Fatal("stale comparison promoted a new winner")
	}
	if !businessPrefersBackup(p, key, a, b, now.Add(30*time.Second)) {
		t.Fatal("healthy incumbent was discarded merely because comparison evidence expired")
	}
	sparse := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	sparse.record(key, a, now.Add(-3*time.Minute), 220*time.Millisecond)
	sparse.record(key, b, now.Add(-3*time.Minute), 100*time.Millisecond)
	for _, seconds := range []int{45, 44, 43} {
		at := now.Add(-time.Duration(seconds) * time.Second)
		sparse.record(key, a, at, 220*time.Millisecond)
		sparse.record(key, b, at, 100*time.Millisecond)
	}
	if businessPrefersBackup(sparse, key, a, b, now) {
		t.Fatal("sparse comparison replaced a healthy node")
	}
}

func TestOpenBoxBusinessPreferenceTrialBudgetAndStorage(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	now := time.Now()
	key := businessTarget{M.ParseSocksaddr("trial.example:443"), 0}
	p.record(key, a, now, 40*time.Millisecond)
	trials := 0
	for i := 0; i < 128; i++ {
		if p.choose(key, a, b, now.Add(time.Second)) == businessTrial {
			trials++
		}
	}
	if trials != 1 {
		t.Fatalf("got %d trials within the rate limit", trials)
	}
	for i := 1; i <= businessTargetLimit+2; i++ {
		address := M.ParseSocksaddr("example.org:443")
		address.Port = uint16(i)
		p.record(businessTarget{address, 0}, a, now.Add(time.Duration(i)*time.Second), time.Millisecond)
	}
	if len(p.targets) != businessTargetLimit {
		t.Fatalf("target cache grew to %d", len(p.targets))
	}
}

func TestOpenBoxBusinessPreferenceKeepsComparableEvidenceForBusyTargets(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	key := businessTarget{M.ParseSocksaddr("busy.example:443"), 0}
	now := time.Now()
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	for seconds := 110; seconds > 0; seconds-- {
		at := now.Add(-time.Duration(seconds) * time.Second)
		p.record(key, a, at, 220*time.Millisecond)
		if seconds%25 == 0 {
			p.record(key, b, at, 120*time.Millisecond)
		}
	}
	if !businessPrefersBackup(p, key, a, b, now) {
		t.Fatal("dense incumbent traffic displaced the prior comparison window")
	}
}

func TestOpenBoxBusinessPreferenceCountsIncompleteProxyHandshake(t *testing.T) {
	if !businessDialFailure(io.ErrUnexpectedEOF) || businessDialFailure(context.Canceled) {
		t.Fatal("incomplete proxy handshake and canceled client were not distinguished")
	}
}

func TestOpenBoxBusinessPreferenceDialsChosenLeafAndObservesResponse(t *testing.T) {
	a := &recoveryLeaf{tag: "a"}
	b := &recoveryLeaf{tag: "b", dial: func(context.Context) (net.Conn, error) {
		left, right := net.Pipe()
		go func() {
			defer right.Close()
			if _, err := io.ReadFull(right, make([]byte, 1)); err == nil {
				_, _ = right.Write([]byte{1})
			}
		}()
		return left, nil
	}}
	g := recoveryGroup(t, a, b)
	seedRecovery(g, "a", g.group.ProbeLink())
	seedRecovery(g, "b", g.group.ProbeLink())
	g.business = newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	dst := M.ParseSocksaddr("business.example:443")
	key := businessTarget{dst, 0}
	now := time.Now()
	g.business.record(key, b, now.Add(-20*time.Second), 90*time.Millisecond)
	g.business.record(key, a, now.Add(-10*time.Second), 0)
	g.business.record(key, a, now.Add(-time.Second), 0)
	meta := adapter.InboundContext{Inbound: "tun-in", OutboundChain: []adapter.Outbound{g, a}}
	conn, err := g.DialContextWithFallback(adapter.WithContext(context.Background(), &meta), N.NetworkTCP, dst, a)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err = conn.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if status := g.business.snapshot(time.Now()); status.Reliability != 0 || status.Last != nil || !status.Ready {
		t.Fatalf("dial without an application reply counted as a hit: %+v", status)
	}
	if _, err = io.ReadFull(conn, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	if a.calls.Load() != 0 || b.calls.Load() != 1 || meta.OutboundChain[1] != b || g.Selected(N.NetworkTCP) != a {
		t.Fatal("target choice did not preserve the group-wide incumbent")
	}
	if got := len(g.business.targets[key].member(b).samples); got != 2 {
		t.Fatalf("got %d business samples; want 2", got)
	}
	status := g.business.snapshot(time.Now())
	if status.Reliability != 1 || status.Performance != 0 || status.Last == nil ||
		status.Last.From != "a" || status.Last.To != "b" || status.Last.Reason != businessReliability {
		t.Fatalf("successful reselection missing or incorrectly classified: %+v", status)
	}
}

func TestOpenBoxBusinessPreferenceStatusCountsOnlyConfirmedChoices(t *testing.T) {
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	leaf := &recoveryLeaf{tag: "b"}
	now := time.Now().Truncate(time.Minute)
	sent := now.Add(-time.Millisecond)
	for _, reason := range []businessChoice{businessOriginal, businessTrial, businessPerformance} {
		conn := &businessConn{preference: p, leaf: leaf, choice: reason, from: "a"}
		conn.sent.Store(&sent)
		conn.received.Store(&now)
		conn.observe()
		conn.observe()
	}
	status := p.snapshot(now)
	if status.Reliability != 0 || status.Performance != 1 || status.Last == nil || status.Last.Reason != businessPerformance {
		t.Fatalf("unexpected hit counts: %+v", status)
	}
	if expired := p.snapshot(now.Add(time.Hour)); expired.Performance != 0 || expired.Last != nil {
		t.Fatalf("expired hit still shown: %+v", expired)
	}
}

func TestOpenBoxBusinessPreferenceThirdCandidateAndWinnerLifetime(t *testing.T) {
	a, b, c := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}, &recoveryLeaf{tag: "c"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("three.example:443"), 4}
	now := time.Now()
	for _, seconds := range []int{40, 20} {
		at := now.Add(-time.Duration(seconds) * time.Second)
		p.record(key, a, at, 220*time.Millisecond)
		p.record(key, b, at, 200*time.Millisecond)
		p.record(key, c, at, 60*time.Millisecond)
	}
	pool := []adapter.Outbound{a, b, c}
	if selected, reason := p.chooseCandidates(key, a, pool, now); selected != c || reason != businessPerformance {
		t.Fatal("third candidate not considered", selected, reason)
	}
	for _, seconds := range []int{10, 30, 50, 70} {
		p.record(key, c, now.Add(time.Duration(seconds)*time.Second), 60*time.Millisecond)
	}
	if selected, _ := p.chooseCandidates(key, a, pool, now.Add(80*time.Second)); selected != c {
		t.Fatal("serving winner expired with the unused baseline")
	}
	if selected, _ := p.chooseCandidates(key, a, []adapter.Outbound{a, b}, now.Add(81*time.Second)); selected != a {
		t.Fatal("winner bypassed eligibility/capacity")
	}
	if selected, _ := p.chooseCandidates(key, a, pool, now.Add(82*time.Second)); selected != c {
		t.Fatal("temporary capacity tier erased target winner")
	}
	if selected, _ := p.chooseCandidates(key, a, pool, now.Add(7*time.Minute)); selected != a {
		t.Fatal("idle winner held indefinitely")
	}
}

func TestOpenBoxBusinessPreferenceCreditsSurviveNewTargets(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	hot := businessTarget{M.ParseSocksaddr("hot.example:443"), 4}
	now := time.Now()
	trials := 0
	for i := 1; i <= 160; i++ {
		at := now.Add(time.Duration(i) * time.Second)
		key := hot
		if i%16 == 0 {
			key = businessTarget{M.ParseSocksaddr(fmt.Sprintf("new-%d.example:443", i)), 4}
		} else {
			p.record(hot, a, at.Add(-time.Millisecond), 220*time.Millisecond)
		}
		leaf, reason := p.chooseCandidates(key, a, []adapter.Outbound{a, b}, at)
		if reason == businessTrial {
			trials++
		}
		p.record(key, leaf, at, 220*time.Millisecond)
	}
	if trials == 0 || trials > 10 || p.credits > businessCreditLimit {
		t.Fatalf("lost or unbounded trial credits: %d credits=%d", trials, p.credits)
	}
}

func TestOpenBoxBusinessPreferenceLearnsMultipleTargetsFromRealSchedule(t *testing.T) {
	a, b, c := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}, &recoveryLeaf{tag: "c"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	keys := []businessTarget{{M.ParseSocksaddr("one.example:443"), 4}, {M.ParseSocksaddr("two.example:443"), 4}}
	pool := []adapter.Outbound{a, b, c}
	now := time.Now()
	trials := [2]int{}
	promoted := [2]bool{}
	for i := 0; i < 360; i++ {
		index := i % 2
		key := keys[index]
		at := now.Add(time.Duration(i) * time.Second)
		leaf, reason, lease := p.chooseAttempt(key, a, pool, at)
		delay := 220 * time.Millisecond
		if leaf == b {
			delay = 200 * time.Millisecond
		}
		if leaf == c {
			delay = 60 * time.Millisecond
		}
		p.record(key, leaf, at.Add(time.Millisecond), delay)
		p.finishAttempt(key, leaf, lease)
		if reason == businessTrial {
			trials[index]++
		}
		if leaf == c && reason == businessPerformance {
			promoted[index] = true
		}
	}
	if trials[0] == 0 || trials[1] == 0 || !promoted[0] || !promoted[1] {
		t.Fatalf("did not learn both targets from bounded scheduling: trials=%v promoted=%v", trials, promoted)
	}
	if trials[0]+trials[1] > 360/16 {
		t.Fatal("optional work exceeded earned budget")
	}
}

func TestOpenBoxBusinessPreferenceTrialLeaseCannotReleaseNewAttempt(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("lease.example:443"), 4}
	now := time.Now()
	p.record(key, a, now, time.Millisecond)
	p.credits = 2
	_, reason, old := p.chooseAttempt(key, a, []adapter.Outbound{a, b}, now)
	if reason != businessTrial || old == 0 {
		t.Fatal("missing first lease")
	}
	at := now.Add(businessTrialLease + time.Second)
	p.record(key, a, at, time.Millisecond)
	_, reason, next := p.chooseAttempt(key, a, []adapter.Outbound{a, b}, at)
	if reason != businessTrial || next == old || next == 0 {
		t.Fatal("missing new lease")
	}
	p.finishAttempt(key, b, old)
	p.record(key, b, at.Add(time.Millisecond), time.Millisecond)
	if p.targets[key].trialLease != next || p.targets[key].trialLeaf != b {
		t.Fatal("old completion released new lease")
	}
	p.finishAttempt(key, b, next)
	if p.targets[key].trialLeaf != nil {
		t.Fatal("owner did not release lease")
	}
}

func TestOpenBoxBusinessPreferenceObservesPostDialFailures(t *testing.T) {
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	a := &recoveryLeaf{tag: "a"}
	key := businessTarget{M.ParseSocksaddr("eof.example:443"), 4}
	for i := 0; i < 2; i++ {
		left, right := net.Pipe()
		done := make(chan struct{})
		go func() { defer close(done); _, _ = io.ReadFull(right, make([]byte, 1)); _ = right.Close() }()
		conn := p.wrapConn(context.Background(), left, key, a, businessOriginal, "a", time.Now(), 0)
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		if _, err := conn.Write([]byte{1}); err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Read(make([]byte, 1)); err != io.EOF {
			t.Fatal(err)
		}
		_ = conn.Close()
		<-done
	}
	if !p.excluded(key, a, time.Now()) {
		t.Fatal("post-write EOFs did not enter reliability evidence")
	}
	for _, cancellation := range []bool{false, true} {
		other := businessTarget{M.ParseSocksaddr(fmt.Sprintf("idle-%t.example:443", cancellation)), 4}
		ctx, cancel := context.WithCancel(context.Background())
		if cancellation {
			cancel()
		}
		defer cancel()
		conn := &businessConn{preference: p, target: other, leaf: a, ctx: ctx}
		if cancellation {
			conn.attempted.Store(true)
		}
		conn.failure(io.EOF)
		if p.targets[other] != nil {
			t.Fatal("idle/server-first EOF or caller cancellation poisoned reliability")
		}
	}
}

type businessErrorConn struct {
	net.Conn
	err error
}

func (c *businessErrorConn) Write([]byte) (int, error) { return 0, c.err }
func (c *businessErrorConn) Close() error              { return nil }
func TestOpenBoxBusinessPreferenceDeferredWriteFailureAndSetup(t *testing.T) {
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	a := &recoveryLeaf{tag: "a"}
	key := businessTarget{M.ParseSocksaddr("write.example:443"), 4}
	for i := 0; i < 2; i++ {
		conn := p.wrapConn(context.Background(), &businessErrorConn{err: syscall.ECONNRESET}, key, a, businessOriginal, "a", time.Now(), 0)
		if _, err := conn.Write([]byte{1}); !errors.Is(err, syscall.ECONNRESET) {
			t.Fatal(err)
		}
		_ = conn.Close()
	}
	if !p.excluded(key, a, time.Now()) {
		t.Fatal("deferred first-write failures missing")
	}
	other := businessTarget{M.ParseSocksaddr("setup.example:443"), 4}
	at := time.Now()
	conn := p.wrapConn(context.Background(), nil, other, a, businessOriginal, "a", at.Add(-600*time.Millisecond), 0).(*businessConn)
	sent, received := at.Add(time.Hour), at.Add(time.Hour+30*time.Millisecond)
	conn.sent.Store(&sent)
	conn.received.Store(&received)
	conn.observe()
	sample := p.targets[other].member(a).samples[0]
	if sample.response < 630*time.Millisecond || sample.response > 650*time.Millisecond {
		t.Fatal("setup excluded or client idle counted", sample.response)
	}
}

func TestOpenBoxBusinessPreferenceRecoveryIsTargetAndFamilyScoped(t *testing.T) {
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	a := &recoveryLeaf{tag: "a"}
	now := time.Now()
	key := businessTarget{M.ParseSocksaddr("recovery.example:443"), 4}
	other := businessTarget{key.address, 6}
	for _, k := range []businessTarget{key, other} {
		p.record(k, a, now.Add(-time.Second), 0)
		p.record(k, a, now, 0)
	}
	p.recovered(key, a)
	if p.excluded(key, a, now) || !p.excluded(other, a, now) || p.targets[key].member(a) != nil {
		t.Fatal("recovery invented success or crossed family")
	}
}

func TestOpenBoxBusinessPreferenceCapacityChoiceCannotReplaceHeldWinner(t *testing.T) {
	a, b, c := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}, &recoveryLeaf{tag: "c"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("capacity.example:443"), 4}
	now := time.Now()
	for _, age := range []int{20, 10} {
		at := now.Add(-time.Duration(age) * time.Second)
		p.record(key, a, at, 400*time.Millisecond)
		p.record(key, b, at, 200*time.Millisecond)
		p.record(key, c, at, 60*time.Millisecond)
	}
	if leaf, _ := p.chooseCandidates(key, a, []adapter.Outbound{a, b, c}, now); leaf != c {
		t.Fatal("missing initial winner")
	}
	if leaf, _ := p.chooseCandidates(key, a, []adapter.Outbound{a, b}, now.Add(time.Second)); leaf != b {
		t.Fatal("temporary tier was not optimized")
	}
	if p.targets[key].winner != c {
		t.Fatal("temporary capacity choice overwrote held winner")
	}
	if leaf, _ := p.chooseCandidates(key, a, []adapter.Outbound{a, b, c}, now.Add(90*time.Second)); leaf != c {
		t.Fatal("eligible winner lost after comparison TTL")
	}
}

func TestOpenBoxBusinessPreferenceLongFirstWriteTimeout(t *testing.T) {
	for _, elapsed := range []time.Duration{10 * time.Millisecond, 2 * time.Second} {
		p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
		a := &recoveryLeaf{tag: "a"}
		key := businessTarget{M.ParseSocksaddr("write-timeout.example:443"), 4}
		conn := &businessConn{preference: p, target: key, leaf: a, ctx: context.Background()}
		started := time.Now().Add(-elapsed)
		conn.writeStarted.Store(&started)
		conn.attempted.Store(true)
		conn.failure(&net.OpError{Op: "write", Net: "tcp", Err: context.DeadlineExceeded})
		if (p.targets[key] != nil) != (elapsed >= time.Second) {
			t.Fatalf("wrong first-write timeout classification at %s", elapsed)
		}
	}
}

func TestOpenBoxBusinessPreferenceRecoveryTrialIsBounded(t *testing.T) {
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	key := businessTarget{M.ParseSocksaddr("recovery-trial.example:443"), 4}
	now := time.Now()
	for _, leaf := range []adapter.Outbound{a, b} {
		p.record(key, leaf, now.Add(-2*time.Second), 0)
		p.record(key, leaf, now, 0)
	}
	if p.recoveryDue(key, a, now.Add(30*time.Second)) {
		t.Fatal("recovery retried too soon")
	}
	at := now.Add(time.Minute)
	if !p.recoveryDue(key, a, at) {
		t.Fatal("target cannot be recovered by real work")
	}
	leaf, reason, lease := p.chooseAttempt(key, a, []adapter.Outbound{a, b}, at)
	if reason != businessTrial || lease == 0 {
		t.Fatal("recovery attempt has no lease")
	}
	p.finishAttempt(key, leaf, lease)
	if p.recoveryDue(key, b, at.Add(time.Second)) {
		t.Fatal("another node bypassed per-target recovery cooldown")
	}
	p.record(key, leaf, at.Add(2*time.Second), time.Millisecond)
	if p.excluded(key, leaf, at.Add(3*time.Second)) {
		t.Fatal("successful real recovery did not clear failures")
	}
}

func TestOpenBoxBusinessPreferenceFlappingWinnerYields(t *testing.T) {
	a, b := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("flapping.example:443"), 4}
	now := time.Now()
	// Make b an initial winner, then make b flap 50% (ok, fail, ok, fail, ok).
	p.record(key, a, now.Add(-60*time.Second), 200*time.Millisecond)
	p.record(key, a, now.Add(-40*time.Second), 200*time.Millisecond)
	p.record(key, b, now.Add(-60*time.Second), 60*time.Millisecond)
	p.record(key, b, now.Add(-40*time.Second), 60*time.Millisecond)
	if chosen, reason := p.chooseCandidates(key, a, []adapter.Outbound{a, b}, now.Add(-35*time.Second)); chosen != b || reason != businessPerformance {
		t.Fatalf("expected b to become winner, got %v %v", chosen, reason)
	}
	p.record(key, b, now.Add(-30*time.Second), 0)
	p.record(key, b, now.Add(-20*time.Second), 60*time.Millisecond)
	p.record(key, b, now.Add(-10*time.Second), 0)
	p.record(key, b, now.Add(-2*time.Second), 60*time.Millisecond)
	if chosen, _ := p.chooseCandidates(key, a, []adapter.Outbound{a, b}, now); chosen != a {
		t.Fatalf("flapping winner b kept lock instead of yielding to healthy baseline a: %v", chosen.Tag())
	}
}

func TestOpenBoxBusinessPreferenceEvictionPreservesDownMembers(t *testing.T) {
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("evict.example:443"), 4}
	now := time.Now()
	bad := &recoveryLeaf{tag: "bad"}
	p.record(key, bad, now.Add(-20*time.Second), 0)
	p.record(key, bad, now.Add(-19*time.Second), 0)
	for i := 0; i < businessMemberLimit+2; i++ {
		leaf := &recoveryLeaf{tag: fmt.Sprintf("ok-%d", i)}
		p.record(key, leaf, now.Add(-time.Duration(18-i)*time.Second), 50*time.Millisecond)
	}
	if !p.excluded(key, bad, now) {
		t.Fatal("confirmed down member was evicted by healthy members")
	}
}

func TestOpenBoxBusinessPreferenceScoredPerformanceGatesLowScoreWhileReliabilityEscapes(t *testing.T) {
	high, peer, throttled := &recoveryLeaf{tag: "high"}, &recoveryLeaf{tag: "peer"}, &recoveryLeaf{tag: "throttled"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("video.example:443"), 4}
	now := time.Now()
	scores := map[string]float64{"high": 96, "peer": 84, "throttled": 58}
	// Seed faster first-byte observations on throttled (30ms) and peer (80ms) vs high (220ms).
	for _, age := range []int{25, 10} {
		at := now.Add(-time.Duration(age) * time.Second)
		p.record(key, high, at, 220*time.Millisecond)
		p.record(key, peer, at, 80*time.Millisecond)
		p.record(key, throttled, at, 30*time.Millisecond)
	}
	// Policy 3: throttled (gap 38 > 15) must NOT win performance promotion over high;
	// peer (gap 12 <= 15) IS eligible and wins performance promotion.
	chosen, reason := p.chooseCandidatesScored(key, high, []adapter.Outbound{high, peer, throttled}, scores, now)
	if chosen != peer || reason != businessPerformance {
		t.Fatalf("expected peer-tier candidate to win performance while blocking low-score node, got %v (%v)", chosen.Tag(), reason)
	}
	// Even when only high and throttled are candidates, throttled cannot overthrow high on performance or exploration trial.
	p.credits = 2
	chosen2, reason2, lease2 := p.chooseAttemptScored(key, high, []adapter.Outbound{high, throttled}, scores, now.Add(20*time.Second))
	p.finishAttempt(key, chosen2, lease2)
	if chosen2 != high || reason2 != businessOriginal {
		t.Fatalf("low-score throttled node overthrew high-score primary: %v (%v)", chosen2.Tag(), reason2)
	}
	// Fault escape (businessReliability) remains unrestricted across all healthy nodes!
	failKey := businessTarget{M.ParseSocksaddr("blocked-on-high.example:443"), 4}
	p.record(failKey, high, now.Add(-4*time.Second), 0)
	p.record(failKey, high, now.Add(-2*time.Second), 0)
	p.record(failKey, throttled, now.Add(-2*time.Second), 90*time.Millisecond)
	escaped, escapeReason := p.chooseCandidatesScored(failKey, high, []adapter.Outbound{high, throttled}, scores, now)
	if escaped != throttled || escapeReason != businessReliability {
		t.Fatalf("reliability escape was blocked by node quality score: %v (%v)", escaped.Tag(), escapeReason)
	}
	if !p.hasActiveWinner(throttled, now) {
		t.Fatal("active reliability winner was not reported by hasActiveWinner")
	}
}

func TestOpenBoxBusinessPreferenceUnmeasuredAndFailedScoredPolicy(t *testing.T) {
	measuredA := &recoveryLeaf{tag: "measured-a"}
	measuredB := &recoveryLeaf{tag: "measured-b"}
	unmeasured := &recoveryLeaf{tag: "unmeasured"}
	failedBW := &recoveryLeaf{tag: "failed-bw"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("unmeasured-gate.example:443"), 4}
	now := time.Now()

	// Unmeasured node has much lower first-byte RTT (20ms vs 220ms) and initially wins
	// performance before bandwidth scores exist.
	for _, age := range []int{25, 10} {
		at := now.Add(-time.Duration(age) * time.Second)
		p.record(key, measuredA, at, 220*time.Millisecond)
		p.record(key, unmeasured, at, 20*time.Millisecond)
	}
	pool := []adapter.Outbound{measuredA, unmeasured, failedBW, measuredB}
	if chosen, reason := p.chooseCandidatesScored(key, measuredA, pool, nil, now); chosen != unmeasured || reason != businessPerformance {
		t.Fatalf("without scores expected unmeasured to win performance, got %v (%v)", chosen.Tag(), reason)
	}

	// Once measured nodes have scores (omitting unmeasured and failed-bw), the stale
	// performance winner on unmeasured is revoked and unmeasured cannot win trials or performance.
	scores := map[string]float64{"measured-a": 88, "measured-b": 85}
	p.credits = 2
	chosen, reason, lease := p.chooseAttemptScored(key, measuredA, []adapter.Outbound{measuredA, unmeasured, failedBW}, scores, now.Add(5*time.Second))
	p.finishAttempt(key, chosen, lease)
	if chosen != measuredA || reason != businessOriginal {
		t.Fatalf("unmeasured/failed node overthrew scored baseline: %v (%v)", chosen.Tag(), reason)
	}

	// Fault escape (businessReliability): if measured-a fails while measured-b is still healthy,
	// escape prefers scored measured-b even when unmeasured appears earlier in candidates.
	failKey := businessTarget{M.ParseSocksaddr("escape-order.example:443"), 4}
	p.record(failKey, measuredA, now.Add(-4*time.Second), 0)
	p.record(failKey, measuredA, now.Add(-2*time.Second), 0)
	if escaped, escReason := p.chooseCandidatesScored(failKey, measuredA, pool, scores, now); escaped != measuredB || escReason != businessReliability {
		t.Fatalf("expected reliability escape to prefer healthy scored measured-b over unmeasured, got %v (%v)", escaped.Tag(), escReason)
	}

	// If ALL measured nodes fail on the target, healthy unmeasured node MUST still rescue it.
	p.record(failKey, measuredB, now.Add(-3*time.Second), 0)
	p.record(failKey, measuredB, now.Add(-time.Second), 0)
	if escaped, escReason := p.chooseCandidatesScored(failKey, measuredA, pool, scores, now); escaped != unmeasured || escReason != businessReliability {
		t.Fatalf("expected reliability escape to rescue via healthy unmeasured node when all measured nodes fail, got %v (%v)", escaped.Tag(), escReason)
	}
	if !p.hasActiveWinner(unmeasured, now) {
		// Record a successful response so the reliability winner stays active.
		p.record(failKey, unmeasured, now, 40*time.Millisecond)
		if !p.hasActiveWinner(unmeasured, now) {
			t.Fatal("active unmeasured reliability escape winner not tracked")
		}
	}
	// Subsequent request while measured nodes remain down continues using unmeasured reliability winner.
	if kept, keptReason := p.chooseCandidatesScored(failKey, measuredA, pool, scores, now.Add(time.Second)); kept != unmeasured || keptReason != businessReliability {
		t.Fatalf("unmeasured reliability winner was dropped despite scores: %v (%v)", kept.Tag(), keptReason)
	}
}

func TestOpenBoxBusinessPreferenceTrialOrderByScoreAndNoRepeat(t *testing.T) {
	base := &recoveryLeaf{tag: "base"}
	lowPeer := &recoveryLeaf{tag: "low-peer"}
	midPeer := &recoveryLeaf{tag: "mid-peer"}
	highPeer := &recoveryLeaf{tag: "high-peer"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("score-order.example:443"), 4}
	now := time.Now()
	// Intentionally pass candidates in ascending score order (opposite of desired order).
	pool := []adapter.Outbound{base, lowPeer, midPeer, highPeer}
	scores := map[string]float64{"base": 95, "low-peer": 81, "mid-peer": 88, "high-peer": 92}
	p.record(key, base, now, 220*time.Millisecond)

	var trialOrder []string
	stepAt := now
	for step := 1; step <= 6; step++ {
		stepAt = now.Add(time.Duration(step*16) * time.Second)
		p.record(key, base, stepAt.Add(-time.Second), 220*time.Millisecond)
		p.credits = 1
		leaf, reason, lease := p.chooseAttemptScored(key, base, pool, scores, stepAt)
		p.finishAttempt(key, leaf, lease)
		if reason != businessTrial {
			t.Fatalf("step %d expected businessTrial, got %v (%v)", step, leaf.Tag(), reason)
		}
		trialOrder = append(trialOrder, leaf.Tag())
		// high-peer and mid-peer are NOT faster (210ms vs 220ms); low-peer IS much faster (60ms).
		resp := 210 * time.Millisecond
		if leaf == lowPeer {
			resp = 60 * time.Millisecond
		}
		p.record(key, leaf, stepAt.Add(time.Millisecond), resp)
	}
	want := []string{"high-peer", "high-peer", "mid-peer", "mid-peer", "low-peer", "low-peer"}
	if len(trialOrder) != len(want) {
		t.Fatalf("trialOrder=%v want=%v", trialOrder, want)
	}
	for i := range want {
		if trialOrder[i] != want[i] {
			t.Fatalf("trial order did not follow score descending without repeats: got %v want %v", trialOrder, want)
		}
	}
	if chosen, reason := p.chooseCandidatesScored(key, base, pool, scores, stepAt.Add(time.Second)); chosen != lowPeer || reason != businessPerformance {
		t.Fatalf("expected low-peer promoted after trials, got %v (%v)", chosen.Tag(), reason)
	}
}

func TestOpenBoxBusinessPreferenceConsecutiveReliabilityEscapeToWinner(t *testing.T) {
	a := &recoveryLeaf{tag: "a"}
	b := &recoveryLeaf{tag: "b"}
	c := &recoveryLeaf{tag: "c"}
	d := &recoveryLeaf{tag: "d"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("chain-escape.example:443"), 4}
	now := time.Now()
	// Unsorted candidate order: scores determine escape order b(90) -> c(85) -> d(70).
	pool := []adapter.Outbound{a, d, c, b}
	scores := map[string]float64{"a": 96, "b": 90, "c": 85, "d": 70}

	// A fails twice -> switches to highest-scoring backup B.
	p.record(key, a, now.Add(-4*time.Second), 0)
	p.record(key, a, now.Add(-2*time.Second), 0)
	chosen1, reason1 := p.chooseCandidatesScored(key, a, pool, scores, now)
	if chosen1 != b || reason1 != businessReliability {
		t.Fatalf("expected A fail -> B(90), got %v (%v)", chosen1.Tag(), reason1)
	}
	// B fails -> records failure and moves immediately to next highest-scoring candidate C(85).
	p.record(key, b, now.Add(time.Second), 0)
	chosen2, reason2 := p.chooseCandidatesScored(key, a, pool, scores, now.Add(2*time.Second))
	if chosen2 != c || reason2 != businessReliability {
		t.Fatalf("expected B fail -> C(85), got %v (%v)", chosen2.Tag(), reason2)
	}
	// C connects and receives first byte -> becomes remembered winner for subsequent requests.
	p.record(key, c, now.Add(3*time.Second), 70*time.Millisecond)
	chosen3, reason3 := p.chooseCandidatesScored(key, a, pool, scores, now.Add(5*time.Second))
	if chosen3 != c || reason3 != businessReliability || p.targets[key].winner != c {
		t.Fatalf("expected C to remain remembered winner, got %v (%v) winner=%v", chosen3.Tag(), reason3, p.targets[key].winner)
	}
	// If C later fails twice as well (and B also confirmed down), escapes onward to D(70).
	p.record(key, b, now.Add(6*time.Second), 0)
	p.record(key, c, now.Add(7*time.Second), 0)
	p.record(key, c, now.Add(8*time.Second), 0)
	chosen4, reason4 := p.chooseCandidatesScored(key, a, pool, scores, now.Add(9*time.Second))
	if chosen4 != d || reason4 != businessReliability {
		t.Fatalf("expected C confirmed down -> D(70), got %v (%v)", chosen4.Tag(), reason4)
	}
}

func TestOpenBoxBusinessPreferenceSlowAcceleratesTrialWithoutBreakingNormalThrottle(t *testing.T) {
	base := &recoveryLeaf{tag: "base"}
	peer := &recoveryLeaf{tag: "peer"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	now := time.Now()
	scores := map[string]float64{"base": 95, "peer": 88}
	pool := []adapter.Outbound{base, peer}

	// Normal 220ms response with 0 credits must NOT trigger trial before 16 starts.
	normalKey := businessTarget{M.ParseSocksaddr("normal-rtt.example:443"), 4}
	p.record(normalKey, base, now, 220*time.Millisecond)
	if chosen, reason := p.chooseCandidatesScored(normalKey, base, pool, scores, now.Add(time.Second)); chosen != base || reason != businessOriginal {
		t.Fatalf("normal 220ms bypassed 16-connection credit throttle: %v (%v)", chosen.Tag(), reason)
	}

	// Slow 600ms (>= 500ms) response with 0 credits accelerates trial immediately.
	slowKey := businessTarget{M.ParseSocksaddr("slow-rtt.example:443"), 4}
	p.record(slowKey, base, now, 600*time.Millisecond)
	leaf, reason, lease := p.chooseAttemptScored(slowKey, base, pool, scores, now.Add(2*time.Second))
	p.finishAttempt(slowKey, leaf, lease)
	if leaf != peer || reason != businessTrial {
		t.Fatalf("slow >=500ms did not accelerate trial to peer: got %v (%v)", leaf.Tag(), reason)
	}
	// Still respects per-target 15s cooldown immediately after.
	if again, againReason := p.chooseCandidatesScored(slowKey, base, pool, scores, now.Add(5*time.Second)); again != base || againReason != businessOriginal {
		t.Fatalf("accelerated slow trial bypassed per-target cooldown: %v (%v)", again.Tag(), againReason)
	}
}

func TestOpenBoxBusinessPreferenceSevereSlowRelaxesMarginByScoreAndTier(t *testing.T) {
	high := &recoveryLeaf{tag: "high"}
	peer := &recoveryLeaf{tag: "peer"}
	mid := &recoveryLeaf{tag: "mid"}
	low := &recoveryLeaf{tag: "low"}
	unm := &recoveryLeaf{tag: "unm"}
	failedBW := &recoveryLeaf{tag: "failed-bw"}
	freshHigh := &recoveryLeaf{tag: "fresh-high"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	now := time.Now()

	scoreCtx := businessScoreContext{
		scores:       map[string]float64{"high": 96, "peer": 85, "mid": 65, "low": 45},
		fallback:     map[string]float64{"high": 96, "peer": 85, "mid": 65, "low": 45, "unm": 68, "failed-bw": 70},
		downloadFail: map[string]bool{"failed-bw": true},
	}
	pool := []adapter.Outbound{high, failedBW, unm, low, mid, peer}

	// Moderate slow (800ms < 1500ms) keeps 15-pt margin strictly enforced even when only low-score candidate exists.
	modKey := businessTarget{M.ParseSocksaddr("moderate-slow.example:443"), 4}
	p.record(modKey, high, now.Add(-20*time.Second), 800*time.Millisecond)
	p.record(modKey, high, now.Add(-10*time.Second), 800*time.Millisecond)
	p.record(modKey, mid, now.Add(-20*time.Second), 50*time.Millisecond)
	p.record(modKey, mid, now.Add(-10*time.Second), 50*time.Millisecond)
	p.credits = 2
	if chosen, reason, lease := p.chooseAttemptWithScores(modKey, high, []adapter.Outbound{high, mid, unm, failedBW}, scoreCtx, now); chosen != high || reason != businessOriginal {
		p.finishAttempt(modKey, chosen, lease)
		t.Fatalf("moderate 800ms relaxed 15-pt margin prematurely: %v (%v)", chosen.Tag(), reason)
	}

	// Single 2000ms spike (only 1 sample) must NOT relax 15-pt margin.
	spikeKey := businessTarget{M.ParseSocksaddr("single-spike.example:443"), 4}
	p.record(spikeKey, high, now.Add(-5*time.Second), 2000*time.Millisecond)
	p.credits = 2
	if chosen, reason, lease := p.chooseAttemptWithScores(spikeKey, high, []adapter.Outbound{high, mid}, scoreCtx, now); chosen != high || reason != businessOriginal {
		p.finishAttempt(spikeKey, chosen, lease)
		t.Fatalf("single 2000ms spike relaxed 15-pt margin without spaced confirmation: %v (%v)", chosen.Tag(), reason)
	}

	// Confirmed severe slow (>= 1500ms across >= 2 spaced samples):
	// 1. Tries peer-tier candidate (peer=85) FIRST before relaxing margin.
	sevKey := businessTarget{M.ParseSocksaddr("severe-slow.example:443"), 4}
	p.record(sevKey, high, now.Add(-25*time.Second), 1800*time.Millisecond)
	p.record(sevKey, high, now.Add(-10*time.Second), 1900*time.Millisecond)
	at := now
	for i := range 2 {
		at = now.Add(time.Duration(i*16) * time.Second)
		p.record(sevKey, high, at.Add(-time.Second), 1850*time.Millisecond)
		leaf, reason, lease := p.chooseAttemptWithScores(sevKey, high, pool, scoreCtx, at)
		p.finishAttempt(sevKey, leaf, lease)
		if leaf != peer || reason != businessTrial {
			t.Fatalf("expected peer-tier candidate tried first (try %d), got %v (%v)", i+1, leaf.Tag(), reason)
		}
		// Peer is also slow (1780ms, not faster than 1850ms).
		p.record(sevKey, peer, at.Add(time.Millisecond), 1780*time.Millisecond)
	}
	// 2. Peer-tier exhausted -> relaxes margin and picks highest-score remaining measured node mid(65) ahead of low(45)/unm/failed-bw!
	for i := range 2 {
		at = at.Add(16 * time.Second)
		p.record(sevKey, high, at.Add(-time.Second), 1850*time.Millisecond)
		leaf, reason, lease := p.chooseAttemptWithScores(sevKey, high, pool, scoreCtx, at)
		p.finishAttempt(sevKey, leaf, lease)
		if leaf != mid || reason != businessTrial {
			t.Fatalf("expected relaxed trial to pick mid(65) before low(45)/unm/failed-bw (try %d), got %v (%v)", i+1, leaf.Tag(), reason)
		}
		p.record(sevKey, mid, at.Add(time.Millisecond), 75*time.Millisecond)
	}
	// 3. mid(65) is dramatically faster with zero failures -> promoted to winner and retained while high stays baseline.
	at = at.Add(time.Second)
	if chosen, reason, lease := p.chooseAttemptWithScores(sevKey, high, pool, scoreCtx, at); chosen != mid || reason != businessPerformance {
		p.finishAttempt(sevKey, chosen, lease)
		t.Fatalf("expected mid(65) promoted under severe-slow relaxation, got %v (%v)", chosen.Tag(), reason)
	}
	if kept, keptReason, lease := p.chooseAttemptWithScores(sevKey, high, pool, scoreCtx, at.Add(5*time.Second)); kept != mid || keptReason != businessPerformance {
		p.finishAttempt(sevKey, kept, lease)
		t.Fatalf("relaxed severe-slow winner was dropped on next request: %v (%v)", kept.Tag(), keptReason)
	}
	// 4. If the group switches baseline to a brand-new healthy high-score node, release relaxed low-score lock.
	newScores := businessScoreContext{
		scores:       map[string]float64{"fresh-high": 97, "high": 96, "peer": 85, "mid": 65, "low": 45},
		fallback:     map[string]float64{"fresh-high": 97, "high": 96, "peer": 85, "mid": 65, "low": 45, "unm": 68, "failed-bw": 70},
		downloadFail: map[string]bool{"failed-bw": true},
	}
	if chosen, reason, lease := p.chooseAttemptWithScores(sevKey, freshHigh, []adapter.Outbound{freshHigh, high, mid}, newScores, at.Add(6*time.Second)); chosen != freshHigh || reason != businessOriginal {
		p.finishAttempt(sevKey, chosen, lease)
		t.Fatalf("relaxed low-score winner blocked fresh baseline node: %v (%v)", chosen.Tag(), reason)
	}

	// 5. Tier ordering when all measured nodes are severely slow: unmeasured beats download-failed!
	p2 := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	tierKey := businessTarget{M.ParseSocksaddr("severe-tier.example:443"), 4}
	p2.record(tierKey, high, now.Add(-25*time.Second), 2000*time.Millisecond)
	p2.record(tierKey, high, now.Add(-10*time.Second), 2000*time.Millisecond)
	p2.record(tierKey, failedBW, now.Add(-25*time.Second), 30*time.Millisecond)
	p2.record(tierKey, failedBW, now.Add(-10*time.Second), 30*time.Millisecond)
	// Even though failedBW already has 30ms samples, unmeasured (untried Tier 2) MUST be tried before failedBW (Tier 3) can take over.
	chosenTier, tierReason, tierLease := p2.chooseAttemptWithScores(tierKey, high, []adapter.Outbound{high, failedBW, unm}, scoreCtx, now)
	p2.finishAttempt(tierKey, chosenTier, tierLease)
	if chosenTier != unm || tierReason != businessTrial {
		t.Fatalf("expected untried unmeasured node to be tried ahead of download-failed node, got %v (%v)", chosenTier.Tag(), tierReason)
	}
	// Once unmeasured is exhausted (also slow), failedBW can finally rescue as last resort when no other choice exists.
	p2.record(tierKey, unm, now.Add(time.Second), 1950*time.Millisecond)
	chosenTier2, tierReason2, tierLease2 := p2.chooseAttemptWithScores(tierKey, high, []adapter.Outbound{high, failedBW, unm}, scoreCtx, now.Add(16*time.Second))
	p2.finishAttempt(tierKey, chosenTier2, tierLease2)
	if chosenTier2 != unm || tierReason2 != businessTrial {
		t.Fatalf("expected unmeasured 2nd training attempt, got %v (%v)", chosenTier2.Tag(), tierReason2)
	}
	p2.record(tierKey, unm, now.Add(17*time.Second), 1950*time.Millisecond)
	p2.record(tierKey, high, now.Add(17*time.Second), 2000*time.Millisecond)
	p2.record(tierKey, failedBW, now.Add(17*time.Second), 30*time.Millisecond)
	chosenLast, lastReason, lastLease := p2.chooseAttemptWithScores(tierKey, high, []adapter.Outbound{high, failedBW, unm}, scoreCtx, now.Add(18*time.Second))
	p2.finishAttempt(tierKey, chosenLast, lastLease)
	if chosenLast != failedBW || lastReason != businessPerformance {
		t.Fatalf("expected failed-bw as last resort after all higher tiers exhausted, got %v (%v)", chosenLast.Tag(), lastReason)
	}
}

func TestOpenBoxBusinessPreferenceMultiActiveLoadBalanceDynamicSlotsAndConvergence(t *testing.T) {
	nodes := make([]adapter.Outbound, 15)
	for i := range nodes {
		nodes[i] = &recoveryLeaf{tag: fmt.Sprintf("lb-%02d", i)}
	}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	keyA := businessTarget{M.ParseSocksaddr("aaa.example:443"), 4}
	keyB := businessTarget{M.ParseSocksaddr("bbb.example:443"), 4}
	now := time.Now()

	// Cold round 1: rotating baseline across all 15 nodes must keep every member
	// (dynamic memberLimit >= 15, no 8-slot LRU eviction loop).
	for i := 0; i < 15; i++ {
		at := now.Add(time.Duration(i) * 100 * time.Millisecond)
		leaf, _, lease := p.chooseAttemptForBalanceWithScores(keyA, nodes[i], nodes, businessScoreContext{}, at, false)
		p.finishAttempt(keyA, leaf, lease)
		resp := 200 * time.Millisecond
		if leaf == nodes[3] {
			resp = 40 * time.Millisecond
		} else if leaf == nodes[7] {
			resp = 80 * time.Millisecond
		}
		p.record(keyA, leaf, at.Add(time.Millisecond), resp)

		leafB, _, leaseB := p.chooseAttemptForBalanceWithScores(keyB, nodes[i], nodes, businessScoreContext{}, at, false)
		p.finishAttempt(keyB, leafB, leaseB)
		respB := 200 * time.Millisecond
		if leafB == nodes[11] {
			respB = 40 * time.Millisecond
		}
		p.record(keyB, leafB, at.Add(time.Millisecond), respB)
	}
	if got := len(p.targets[keyA].members); got != 15 {
		t.Fatalf("15-node LoadBalance pool evicted members: got %d slots, want 15", got)
	}
	if got := len(p.targets[keyB].members); got != 15 {
		t.Fatalf("15-node LoadBalance pool evicted keyB members: got %d slots, want 15", got)
	}

	// Round 2 (>= 5s later for all 15 nodes): only nodes[0] (200ms) and nodes[3] (40ms) get a 2nd sample.
	// Even when the rotating baseline is nodes[14] (only 1 sample!), multi-active
	// comparison must still promote nodes[3] and mark ready=true.
	round2 := now.Add(7 * time.Second)
	p.record(keyA, nodes[0], round2, 200*time.Millisecond)
	p.record(keyA, nodes[3], round2.Add(10*time.Millisecond), 40*time.Millisecond)
	p.record(keyA, nodes[7], round2.Add(20*time.Millisecond), 80*time.Millisecond)
	chosenA, reasonA, leaseA := p.chooseAttemptForBalanceWithScores(keyA, nodes[14], nodes, businessScoreContext{}, round2.Add(50*time.Millisecond), false)
	p.finishAttempt(keyA, chosenA, leaseA)
	if chosenA != nodes[3] || reasonA != businessPerformance {
		t.Fatalf("expected nodes[3] promoted over rotating baseline nodes[14], got %v (%v)", chosenA.Tag(), reasonA)
	}
	if st := p.snapshot(round2.Add(50 * time.Millisecond)); !st.Ready {
		t.Fatalf("expected ready=true after multi-active comparison, got %+v", st)
	}

	// Overflow when winner nodes[3] is occupied: preserves nodes[3] as s.winner
	// while picking 2nd-fastest healthy node nodes[7] (80ms vs 200ms).
	overflowPool := append(append([]adapter.Outbound(nil), nodes[:3]...), nodes[4:]...)
	over, overReason, overLease := p.chooseAttemptForBalanceWithScores(keyA, nodes[14], overflowPool, businessScoreContext{}, round2.Add(100*time.Millisecond), false)
	p.finishAttempt(keyA, over, overLease)
	if over != nodes[7] || overReason != businessPerformance {
		t.Fatalf("expected overflow to pick 2nd-fastest nodes[7], got %v (%v)", over.Tag(), overReason)
	}
	if p.targets[keyA].winner != nodes[3] {
		t.Fatalf("overflow overwrote held winner: got %v, want nodes[3]", p.targets[keyA].winner)
	}

	// KeyB converges independently to nodes[11].
	p.record(keyB, nodes[0], round2, 200*time.Millisecond)
	p.record(keyB, nodes[11], round2.Add(10*time.Millisecond), 40*time.Millisecond)
	chosenB, reasonB, leaseB := p.chooseAttemptForBalanceWithScores(keyB, nodes[2], nodes, businessScoreContext{}, round2.Add(120*time.Millisecond), false)
	p.finishAttempt(keyB, chosenB, leaseB)
	if chosenB != nodes[11] || reasonB != businessPerformance {
		t.Fatalf("expected keyB to converge to nodes[11], got %v (%v)", chosenB.Tag(), reasonB)
	}

	// Rotating baseline must NOT clear s.tried or reset s.trainingAttempts.
	trialKey := businessTarget{M.ParseSocksaddr("trial-rotate.example:443"), 4}
	p.record(trialKey, nodes[0], round2, 600*time.Millisecond)
	t1, r1, l1 := p.chooseAttemptForBalanceWithScores(trialKey, nodes[0], nodes[:4], businessScoreContext{}, round2.Add(20*time.Second), false)
	p.finishAttempt(trialKey, t1, l1)
	if r1 != businessTrial {
		t.Fatalf("expected trial on slow target, got %v (%v)", t1.Tag(), r1)
	}
	// Rotate baseline to nodes[2] — must NOT wipe training/trainingAttempts.
	_, _, l2 := p.chooseAttemptForBalanceWithScores(trialKey, nodes[2], nodes[:4], businessScoreContext{}, round2.Add(22*time.Second), false)
	p.finishAttempt(trialKey, nodes[2], l2)
	if p.targets[trialKey].training != t1 || p.targets[trialKey].trainingAttempts != 1 {
		t.Fatalf("baseline rotation wiped training state: training=%v attempts=%d", p.targets[trialKey].training, p.targets[trialKey].trainingAttempts)
	}
}

func TestOpenBoxBusinessPreferenceMultiActiveLoadBalanceHedgeOnlySelection(t *testing.T) {
	a, b, c := &recoveryLeaf{tag: "a"}, &recoveryLeaf{tag: "b"}, &recoveryLeaf{tag: "c"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("hedge-lb.example:443"), 4}
	now := time.Now()
	for _, ago := range []int{25, 10} {
		at := now.Add(-time.Duration(ago) * time.Second)
		p.record(key, a, at, 220*time.Millisecond)
		p.record(key, b, at, 90*time.Millisecond)
		p.record(key, c, at, 40*time.Millisecond)
	}
	// Promote c as winner on normal request.
	w, r, l := p.chooseAttemptForBalanceWithScores(key, a, []adapter.Outbound{a, b, c}, businessScoreContext{}, now, false)
	p.finishAttempt(key, w, l)
	if w != c || r != businessPerformance {
		t.Fatalf("expected c winner, got %v (%v)", w.Tag(), r)
	}
	// Hedge leg (c already in-flight/tried): must select 2nd-fastest b with
	// businessPerformance WITHOUT advancing starts, consuming credits, taking a lease, or overwriting winner c.
	p.credits = 2
	startsBefore := p.starts
	creditsBefore := p.credits
	hw, hr, hl := p.chooseAttemptForBalanceWithScores(key, a, []adapter.Outbound{a, b}, businessScoreContext{}, now.Add(time.Second), true)
	if hw != b || hr != businessPerformance || hl != 0 {
		t.Fatalf("expected hedge leg to select b with businessPerformance and zero lease, got %v (%v) lease=%d", hw.Tag(), hr, hl)
	}
	if p.starts != startsBefore || p.credits != creditsBefore || p.targets[key].winner != c {
		t.Fatalf("hedgeOnly mutated budget or winner: starts %d->%d credits %d->%d winner=%v", startsBefore, p.starts, creditsBefore, p.credits, p.targets[key].winner)
	}
}

type businessZeroAllocMockConn struct {
	net.Conn
	readErr  atomic.Pointer[error]
	writeErr atomic.Pointer[error]
}

func (m *businessZeroAllocMockConn) Read(b []byte) (int, error) {
	if ep := m.readErr.Load(); ep != nil {
		return 0, *ep
	}
	if len(b) > 0 {
		b[0] = 1
		return 1, nil
	}
	return 0, nil
}

func (m *businessZeroAllocMockConn) Write(b []byte) (int, error) {
	if ep := m.writeErr.Load(); ep != nil {
		return 0, *ep
	}
	return len(b), nil
}

func (m *businessZeroAllocMockConn) Close() error { return nil }

func TestOpenBoxBusinessPreferenceConnFastPathZeroAllocAndSemantics(t *testing.T) {
	leaf := &recoveryLeaf{tag: "fast-leaf"}
	p := newBusinessPreference(&option.BusinessPreferenceOptions{}, 0)
	key := businessTarget{M.ParseSocksaddr("fastpath.example:443"), 4}

	// 1. First write + first read record initial timestamps and exactly one observation.
	mock := &businessZeroAllocMockConn{}
	var failedCalls atomic.Int32
	conn := p.wrapConnWithFailure(context.Background(), mock, key, leaf, businessOriginal, "fast-leaf", time.Now().Add(-10*time.Millisecond), 0, func() {
		failedCalls.Add(1)
	})
	bc := conn.(*businessConn)
	buf := make([]byte, 8)
	if n, err := conn.Write(buf); err != nil || n != len(buf) {
		t.Fatalf("first Write failed: n=%d err=%v", n, err)
	}
	if bc.writeStarted.Load() == nil || bc.sent.Load() == nil {
		t.Fatal("first Write did not stamp writeStarted and sent")
	}
	if n, err := conn.Read(buf); err != nil || n != 1 {
		t.Fatalf("first Read failed: n=%d err=%v", n, err)
	}
	if bc.received.Load() == nil || !bc.recorded.Load() {
		t.Fatal("first Read did not stamp received or record observation")
	}
	if got := len(p.targets[key].member(leaf).samples); got != 1 {
		t.Fatalf("expected 1 recorded sample, got %d", got)
	}

	// 2. Subsequent steady-state Read/Write calls must perform 0 heap allocations.
	writeAllocs := testing.AllocsPerRun(500, func() {
		_, _ = conn.Write(buf)
	})
	readAllocs := testing.AllocsPerRun(500, func() {
		_, _ = conn.Read(buf)
	})
	if writeAllocs != 0 || readAllocs != 0 {
		t.Fatalf("steady-state businessConn allocated on hot path: write=%.2f read=%.2f", writeAllocs, readAllocs)
	}

	// 3. Post-response error on Write/Read must NOT trigger failure callback or overwrite observation.
	resetErr := error(syscall.ECONNRESET)
	mock.writeErr.Store(&resetErr)
	mock.readErr.Store(&resetErr)
	_, _ = conn.Write(buf)
	_, _ = conn.Read(buf)
	if failedCalls.Load() != 0 {
		t.Fatalf("post-response error falsely triggered onFailure: %d", failedCalls.Load())
	}
	_ = conn.Close()

	// 4. Pre-response error on second Write (sent != nil, received == nil) MUST still report failure.
	mock2 := &businessZeroAllocMockConn{}
	var failedCalls2 atomic.Int32
	conn2 := p.wrapConnWithFailure(context.Background(), mock2, key, leaf, businessOriginal, "fast-leaf", time.Now(), 0, func() {
		failedCalls2.Add(1)
	})
	if _, err := conn2.Write(buf); err != nil {
		t.Fatal(err)
	}
	mock2.writeErr.Store(&resetErr)
	if _, err := conn2.Write(buf); !errors.Is(err, syscall.ECONNRESET) {
		t.Fatalf("expected ECONNRESET on second write, got %v", err)
	}
	if failedCalls2.Load() != 1 {
		t.Fatalf("pre-response error on fast-path Write did not trigger failure: got %d want 1", failedCalls2.Load())
	}
	_ = conn2.Close()

	// 5. Concurrent Read and Write racing on initial observation are race-free.
	mock3 := &businessZeroAllocMockConn{}
	conn3 := p.wrapConnWithFailure(context.Background(), mock3, key, leaf, businessOriginal, "fast-leaf", time.Now(), 0, nil)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		local := make([]byte, 4)
		for i := 0; i < 200; i++ {
			_, _ = conn3.Write(local)
		}
	}()
	go func() {
		defer wg.Done()
		local := make([]byte, 4)
		for i := 0; i < 200; i++ {
			_, _ = conn3.Read(local)
		}
	}()
	wg.Wait()
	_ = conn3.Close()
}
