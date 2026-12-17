package urltest

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func withPacing(t *testing.T, concurrency int, spacing time.Duration) {
	oldN, oldS := ProbeConcurrency, ProbeSpacing
	ProbeConcurrency, ProbeSpacing = concurrency, spacing
	t.Cleanup(func() { ProbeConcurrency, ProbeSpacing = oldN, oldS })
}

// probeOrder records which member's probe actually started, in order.
type probeOrder struct {
	access sync.Mutex
	order  []string
}

func (o *probeOrder) run(tag string, hold <-chan struct{}) func(context.Context) (uint16, error) {
	return func(context.Context) (uint16, error) {
		o.access.Lock()
		o.order = append(o.order, tag)
		o.access.Unlock()
		if hold != nil {
			<-hold
		}
		return 50, nil
	}
}

func (o *probeOrder) get() []string {
	o.access.Lock()
	defer o.access.Unlock()
	return append([]string(nil), o.order...)
}

func waitQueued(t *testing.T, s *HistoryStorage, want ProbeQueue) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		q := s.ProbeQueue()
		if q.Running == want.Running && q.Critical == want.Critical && q.Interactive == want.Interactive && q.Background == want.Background {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("probe queue is %+v, want %+v", q, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Probes never run more than ProbeConcurrency at a time and start at least
// ProbeSpacing apart, whoever starts them.
func TestOpenBoxProbeBudget(t *testing.T) {
	withPacing(t, 2, 30*time.Millisecond)
	s := NewHistoryStorage()
	var running, peak atomic.Int32
	var access sync.Mutex
	var starts []time.Time
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		tag := string(rune('a' + i))
		ctx := context.Background()
		if i%2 == 1 {
			ctx = WithPriority(ctx, PriorityInteractive)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Probe(ctx, tag, "http://test", time.Minute, true, func(context.Context) (uint16, error) {
				access.Lock()
				starts = append(starts, time.Now())
				access.Unlock()
				n := running.Add(1)
				for {
					p := peak.Load()
					if n <= p || peak.CompareAndSwap(p, n) {
						break
					}
				}
				time.Sleep(60 * time.Millisecond)
				running.Add(-1)
				return 50, nil
			})
		}()
	}
	wg.Wait()
	if peak.Load() > 2 {
		t.Fatal("more probes in flight than the budget: ", peak.Load())
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i].Before(starts[j]) })
	for i := 1; i < len(starts); i++ {
		if gap := starts[i].Sub(starts[i-1]); gap < 25*time.Millisecond {
			t.Fatal("probes started too close together: ", gap)
		}
	}
	if q := s.ProbeQueue(); q.Running != 0 || q.Critical != 0 || q.Interactive != 0 || q.Background != 0 {
		t.Fatal("budget not released: ", q)
	}
}

// A freed slot goes to a waiting interactive probe before any background one;
// background probes keep their order.
func TestOpenBoxProbePriority(t *testing.T) {
	withPacing(t, 1, 0)
	s := NewHistoryStorage()
	o := &probeOrder{}
	hold := make(chan struct{})
	var wg sync.WaitGroup
	start := func(ctx context.Context, tag string, h <-chan struct{}) {
		wg.Add(1)
		go func() { defer wg.Done(); s.Probe(ctx, tag, "http://test", time.Minute, true, o.run(tag, h)) }()
	}
	start(context.Background(), "holder", hold)
	waitQueued(t, s, ProbeQueue{Running: 1})
	start(context.Background(), "bg1", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 1})
	start(context.Background(), "bg2", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 2})
	start(WithPriority(context.Background(), PriorityInteractive), "manual", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Interactive: 1, Background: 2})
	close(hold)
	wg.Wait()
	got := o.get()
	want := []string{"holder", "manual", "bg1", "bg2"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatal("probe order ", got, " want ", want)
		}
	}
}

// An interactive caller joining a member that a background batch has queued moves
// that queued probe up, instead of waiting behind the whole background queue.
func TestOpenBoxProbeUpgrade(t *testing.T) {
	withPacing(t, 1, 0)
	s := NewHistoryStorage()
	o := &probeOrder{}
	hold := make(chan struct{})
	var wg sync.WaitGroup
	start := func(ctx context.Context, tag string, h <-chan struct{}) {
		wg.Add(1)
		go func() { defer wg.Done(); s.Probe(ctx, tag, "http://test", time.Minute, false, o.run(tag, h)) }()
	}
	start(context.Background(), "holder", hold)
	waitQueued(t, s, ProbeQueue{Running: 1})
	start(context.Background(), "bg1", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 1})
	start(context.Background(), "shared", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 2})
	joined := make(chan ProbeResult, 1)
	go func() {
		joined <- s.Probe(WithPriority(context.Background(), PriorityInteractive), "shared", "http://test", time.Minute, false, o.run("shared-dup", nil))
	}()
	waitQueued(t, s, ProbeQueue{Running: 1, Interactive: 1, Background: 1})
	close(hold)
	wg.Wait()
	r := <-joined
	if !r.Reused || r.Err != nil {
		t.Fatal("the interactive caller should share the queued probe's result", r)
	}
	got := o.get()
	want := []string{"holder", "shared", "bg1"}
	if len(got) != len(want) {
		t.Fatal("probe order ", got, " want ", want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal("probe order ", got, " want ", want)
		}
	}
}

// A large background batch never holds every slot: one stays free, so a manual
// test or a recheck starts at once instead of waiting behind it.
func TestOpenBoxProbeBackgroundLeavesSlot(t *testing.T) {
	withPacing(t, 4, 0)
	s := NewHistoryStorage()
	hold := make(chan struct{})
	var wg sync.WaitGroup
	defer func() { close(hold); wg.Wait() }()
	o := &probeOrder{}
	for i := 0; i < 5; i++ {
		tag := string(rune('a' + i))
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Probe(context.Background(), tag, "http://test", time.Minute, true, o.run(tag, hold))
		}()
	}
	waitQueued(t, s, ProbeQueue{Running: 3, Background: 2})
	done := make(chan ProbeResult, 1)
	go func() {
		done <- s.Probe(WithPriority(context.Background(), PriorityInteractive), "manual", "http://test", time.Minute, true, func(context.Context) (uint16, error) { return 30, nil })
	}()
	select {
	case r := <-done:
		if r.Err != nil {
			t.Fatal(r.Err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("a manual test waited behind a background batch")
	}
}

// Critical comes first, then interactive, then background; critical still takes a
// slot (it is inside the budget, not around it).
func TestOpenBoxProbeCriticalFirst(t *testing.T) {
	withPacing(t, 1, 0)
	s := NewHistoryStorage()
	o := &probeOrder{}
	hold := make(chan struct{})
	var wg sync.WaitGroup
	start := func(ctx context.Context, tag string, h <-chan struct{}) {
		wg.Add(1)
		go func() { defer wg.Done(); s.Probe(ctx, tag, "http://test", time.Minute, true, o.run(tag, h)) }()
	}
	start(WithPriority(context.Background(), PriorityInteractive), "holder", hold)
	waitQueued(t, s, ProbeQueue{Running: 1})
	start(context.Background(), "bg", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 1})
	start(WithPriority(context.Background(), PriorityInteractive), "manual", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Interactive: 1, Background: 1})
	start(WithPriority(context.Background(), PriorityCritical), "recheck", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Critical: 1, Interactive: 1, Background: 1})
	close(hold)
	wg.Wait()
	got := o.get()
	want := []string{"holder", "recheck", "manual", "bg"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatal("probe order ", got, " want ", want)
		}
	}
}

// A recheck of a member that a background batch has queued moves that queued probe
// to the front instead of waiting behind the background queue.
func TestOpenBoxProbeCriticalUpgrade(t *testing.T) {
	withPacing(t, 1, 0)
	s := NewHistoryStorage()
	o := &probeOrder{}
	hold := make(chan struct{})
	var wg sync.WaitGroup
	start := func(ctx context.Context, tag string, h <-chan struct{}) {
		wg.Add(1)
		go func() { defer wg.Done(); s.Probe(ctx, tag, "http://test", time.Minute, false, o.run(tag, h)) }()
	}
	start(context.Background(), "holder", hold)
	waitQueued(t, s, ProbeQueue{Running: 1})
	start(context.Background(), "bg1", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 1})
	start(context.Background(), "node", nil)
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 2})
	joined := make(chan ProbeResult, 1)
	go func() {
		joined <- s.Probe(WithPriority(context.Background(), PriorityCritical), "node", "http://test", time.Minute, true, o.run("node-dup", nil))
	}()
	waitQueued(t, s, ProbeQueue{Running: 1, Critical: 1, Background: 1})
	close(hold)
	wg.Wait()
	if r := <-joined; !r.Reused {
		t.Fatal("the recheck should share the queued probe", r)
	}
	got := o.get()
	want := []string{"holder", "node", "bg1"}
	if len(got) != len(want) {
		t.Fatal("probe order ", got, " want ", want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal("probe order ", got, " want ", want)
		}
	}
}

// Waiting for a slot does not count against a probe's own timeout (the Clash API
// sets the timeout inside run), and a queued member whose request already ended
// still gets its turn instead of being recorded as failed.
func TestOpenBoxProbeQueueNotTimeout(t *testing.T) {
	withPacing(t, 1, 0)
	s := NewHistoryStorage()
	hold := make(chan struct{})
	go s.Probe(context.Background(), "holder", "http://test", time.Minute, true, (&probeOrder{}).run("holder", hold))
	waitQueued(t, s, ProbeQueue{Running: 1})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan ProbeResult, 1)
	go func() {
		done <- s.Probe(ctx, "queued", "http://test", time.Minute, true, func(ctx context.Context) (uint16, error) {
			probeCtx, cancelProbe := context.WithTimeout(context.WithoutCancel(ctx), 50*time.Millisecond)
			defer cancelProbe()
			select {
			case <-probeCtx.Done():
				return 0, probeCtx.Err()
			case <-time.After(10 * time.Millisecond):
				return 60, nil
			}
		})
	}()
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 1})
	cancel()
	time.Sleep(150 * time.Millisecond)
	close(hold)
	select {
	case r := <-done:
		if r.Err != nil || r.Delay != 60 {
			t.Fatal("queueing counted against the probe or the cancelled request failed it", r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("queued probe never ran")
	}
	if h := s.LoadURLTestHistory("queued"); h == nil || h.Delay != 60 {
		t.Fatal("queued probe result not recorded", h)
	}
}

// Each kernel (history storage) has its own budget.
func TestOpenBoxProbeBudgetPerStorage(t *testing.T) {
	withPacing(t, 1, time.Second)
	a, b := NewHistoryStorage(), NewHistoryStorage()
	hold := make(chan struct{})
	defer close(hold)
	go a.Probe(context.Background(), "x", "http://test", time.Minute, true, (&probeOrder{}).run("x", hold))
	waitQueued(t, a, ProbeQueue{Running: 1})
	done := make(chan struct{})
	go func() {
		b.Probe(context.Background(), "y", "http://test", time.Minute, true, func(context.Context) (uint16, error) { return 1, nil })
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("two kernels shared one probe budget")
	}
}

// Multi-group reuse after queue wait must anchor startedAt to execution start
// (not enqueue time), and active/short-interval groups must run ahead of large
// idle bulk groups without starving them completely.
func TestOpenBoxProbeAntiStarvationReuseAndPriority(t *testing.T) {
	withPacing(t, 1, 0)
	s := NewHistoryStorage()
	defer s.Close()

	// 1. Execution-start reuse anchor: node waits 70ms in queue behind holder,
	// then executes in 5ms. Immediately afterwards a second group with interval=50ms
	// MUST reuse the freshly completed probe instead of re-enqueueing a duplicate.
	hold := make(chan struct{})
	holderDone := make(chan struct{})
	go func() {
		defer close(holderDone)
		s.Probe(context.Background(), "holder", "http://test", time.Minute, true, func(context.Context) (uint16, error) {
			<-hold
			return 10, nil
		})
	}()
	waitQueued(t, s, ProbeQueue{Running: 1})

	var sharedCalls atomic.Int32
	sharedDone := make(chan ProbeResult, 1)
	go func() {
		ctx := WithProbeOwner(context.Background(), "group-a")
		sharedDone <- s.Probe(ctx, "shared-node", "http://test", 50*time.Millisecond, false, func(context.Context) (uint16, error) {
			sharedCalls.Add(1)
			time.Sleep(5 * time.Millisecond)
			return 25, nil
		})
	}()
	waitQueued(t, s, ProbeQueue{Running: 1, Background: 1})
	time.Sleep(70 * time.Millisecond)
	close(hold)
	<-holderDone
	first := <-sharedDone
	if first.Err != nil || first.Reused || sharedCalls.Load() != 1 {
		t.Fatalf("unexpected first probe result: %+v calls=%d", first, sharedCalls.Load())
	}
	second := s.Probe(WithProbeOwner(context.Background(), "group-b"), "shared-node", "http://test", 50*time.Millisecond, false, func(context.Context) (uint16, error) {
		sharedCalls.Add(1)
		return 30, nil
	})
	if !second.Reused || sharedCalls.Load() != 1 {
		t.Fatalf("second group re-probed freshly completed node after queue wait: %+v calls=%d", second, sharedCalls.Load())
	}

	// 2. Active-group short-interval probes preempt idle bulk probes, with anti-starvation burst cap.
	s2 := NewHistoryStorage()
	defer s2.Close()
	hold2 := make(chan struct{})
	o := &probeOrder{}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s2.Probe(context.Background(), "h", "http://test", time.Minute, true, o.run("h", hold2))
	}()
	waitQueued(t, s2, ProbeQueue{Running: 1})

	// Enqueue 2 idle long-interval bulk nodes first, one by one for deterministic queue order.
	queued := 0
	for _, tag := range []string{"bulk-1", "bulk-2"} {
		tag := tag
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := WithProbeOwner(context.Background(), "all-auto")
			s2.Probe(ctx, tag, "http://test", 5*time.Minute, false, o.run(tag, nil))
		}()
		queued++
		waitQueued(t, s2, ProbeQueue{Running: 1, Background: queued})
	}

	// Enqueue 5 active-group short-interval nodes afterwards, one by one.
	for i := 1; i <= 5; i++ {
		tag := "active-" + string(rune('0'+i))
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := WithProbeActiveGroup(WithProbeOwner(context.Background(), "hk-lb"), true)
			s2.Probe(ctx, tag, "http://test", time.Minute, false, o.run(tag, nil))
		}()
		queued++
		waitQueued(t, s2, ProbeQueue{Running: 1, Background: queued})
	}
	close(hold2)
	wg.Wait()

	got := o.get()
	// After holder "h", first 4 active nodes run ahead of bulk-1, then burst cap lets bulk-1 run before active-5!
	if len(got) != 8 || got[1] != "active-1" || got[2] != "active-2" || got[3] != "active-3" || got[4] != "active-4" || got[5] != "bulk-1" || got[6] != "active-5" {
		t.Fatalf("unexpected background urgency/anti-starvation order: %v", got)
	}

	// 3. Dynamic freshWindow keeps base for small pools, expands for 426-node pools, and caps at 10m.
	if w := computeFreshWindow(60*time.Second, 20, 20, 4, 250*time.Millisecond, 5*time.Second, 0); w != 120*time.Second {
		t.Fatalf("small pool freshWindow = %v, want 120s", w)
	}
	if w := computeFreshWindow(60*time.Second, 426, 96, 4, 250*time.Millisecond, 5*time.Second, 0); w < 300*time.Second || w > 10*time.Minute {
		t.Fatalf("426-node freshWindow = %v, want between 300s and 10m", w)
	}
	if w := computeFreshWindow(60*time.Second, 2000, 96, 4, 250*time.Millisecond, 5*time.Second, 0); w != 10*time.Minute {
		t.Fatalf("huge pool freshWindow = %v, want 10m cap", w)
	}

	// 4. BackgroundProbeOrder demotes non-active IsDownloadFailed below cold untested, while keeping active failed first;
	// ReconcileBackgroundQueue promotes queued measured nodes ahead of queued download-failed nodes.
	s3 := NewHistoryStorage()
	defer s3.Close()
	now := time.Now()
	s3.Bandwidth().Replace(map[string]BandwidthSample{
		"bw-measured": {Mbps: 240, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	s3.Bandwidth().SetFailed(map[string]BandwidthSample{
		"bw-failed-idle":   {At: now.UnixMilli(), PeriodMs: 7200000},
		"bw-failed-active": {At: now.UnixMilli(), PeriodMs: 7200000},
	})
	s3.Bandwidth().Reserve("bw-failed-active", []string{"grp"})
	defer s3.Bandwidth().Release("bw-failed-active", []string{"grp"})
	s3.Probe(context.Background(), "bw-healthy", "http://ord.test", time.Hour, true, func(context.Context) (uint16, error) { return 30, nil })
	oActiveFail := s3.BackgroundProbeOrder("bw-failed-active", "http://ord.test", now)
	oMeas := s3.BackgroundProbeOrder("bw-measured", "http://ord.test", now)
	oHealthy := s3.BackgroundProbeOrder("bw-healthy", "http://ord.test", now)
	oCold := s3.BackgroundProbeOrder("bw-cold", "http://ord.test", now)
	oFailedIdle := s3.BackgroundProbeOrder("bw-failed-idle", "http://ord.test", now)
	if !(oActiveFail == 0 && oMeas == 1 && oHealthy == 2 && oCold == 3 && oFailedIdle == 4) {
		t.Fatalf("BackgroundProbeOrder mismatch: activeFail=%d meas=%d healthy=%d cold=%d failedIdle=%d",
			oActiveFail, oMeas, oHealthy, oCold, oFailedIdle)
	}

	// ReconcileBackgroundQueue: enqueue nice-failed first (before snapshot arrives), then hk-fast second.
	// Once bandwidth snapshot arrives and ReconcileBackgroundQueue runs, hk-fast runs ahead of nice-failed!
	s4 := NewHistoryStorage()
	defer s4.Close()
	hold4 := make(chan struct{})
	o4 := &probeOrder{}
	var wg4 sync.WaitGroup
	wg4.Add(1)
	go func() {
		defer wg4.Done()
		s4.Probe(context.Background(), "holder", "http://rec.test", time.Minute, true, o4.run("holder", hold4))
	}()
	waitQueued(t, s4, ProbeQueue{Running: 1})
	for idx, tag := range []string{"nice-failed", "hk-fast"} {
		tag := tag
		wg4.Add(1)
		go func() {
			defer wg4.Done()
			ctx := WithProbeOwner(context.Background(), "hk-lb")
			s4.Probe(ctx, tag, "http://rec.test", time.Minute, false, o4.run(tag, nil))
		}()
		waitQueued(t, s4, ProbeQueue{Running: 1, Background: idx + 1})
	}
	s4.Bandwidth().Replace(map[string]BandwidthSample{"hk-fast": {Mbps: 280, At: now.UnixMilli(), PeriodMs: 7200000}})
	s4.Bandwidth().SetFailed(map[string]BandwidthSample{"nice-failed": {At: now.UnixMilli(), PeriodMs: 7200000}})
	s4.ReconcileBackgroundQueue(time.Now())
	close(hold4)
	wg4.Wait()
	got4 := o4.get()
	if len(got4) != 3 || got4[1] != "hk-fast" || got4[2] != "nice-failed" {
		t.Fatalf("ReconcileBackgroundQueue failed to promote measured node ahead of failed node: %v", got4)
	}
}

func TestOpenBoxProbeEffectiveFreshWindowCacheAndInvalidation(t *testing.T) {
	withPacing(t, 4, 250*time.Millisecond)
	oldTTL := freshWindowCacheTTL
	freshWindowCacheTTL = time.Second
	t.Cleanup(func() { freshWindowCacheTTL = oldTTL })

	s := NewHistoryStorage()
	defer s.Close()

	// Seed 250 recent probe entries directly so EffectiveFreshWindow expands above 120s.
	now := time.Now()
	s.probeAccess.Lock()
	if s.probes == nil {
		s.probes = make(map[probeKey]*probeEntry, 250)
	}
	for i := 0; i < 250; i++ {
		done := make(chan struct{})
		close(done)
		s.probes[probeKey{tag: "n-" + time.Duration(i).String(), link: "http://test"}] = &probeEntry{
			done:   done,
			result: ProbeResult{Time: now, Delay: 30},
		}
	}
	s.probeAccess.Unlock()

	first := s.EffectiveFreshWindow(60*time.Second, 20)
	if first <= 120*time.Second {
		t.Fatalf("expected expanded freshWindow for 250 active probes, got %v", first)
	}

	// While cached (<1s TTL), EffectiveFreshWindow MUST NOT acquire probeAccess.Lock().
	// Hold probeAccess exclusively and verify concurrent cached calls return without deadlocking.
	s.probeAccess.Lock()
	done := make(chan time.Duration, 1)
	go func() {
		done <- s.EffectiveFreshWindow(60*time.Second, 20)
	}()
	select {
	case got := <-done:
		if got != first {
			s.probeAccess.Unlock()
			t.Fatalf("cached freshWindow mismatch: got %v want %v", got, first)
		}
	case <-time.After(200 * time.Millisecond):
		s.probeAccess.Unlock()
		t.Fatal("cached EffectiveFreshWindow blocked on probeAccess.Lock()")
	}
	s.probeAccess.Unlock()

	// Distinct custom lookback (>10m) caches independently without evicting the default slot.
	longWindow := s.EffectiveFreshWindow(time.Hour, 20)
	if longWindow != 2*time.Hour {
		t.Fatalf("long interval freshWindow = %v, want 2h", longWindow)
	}
	s.probeAccess.Lock()
	done2 := make(chan time.Duration, 1)
	go func() {
		done2 <- s.EffectiveFreshWindow(60*time.Second, 20)
	}()
	select {
	case got := <-done2:
		if got != first {
			s.probeAccess.Unlock()
			t.Fatalf("default cache slot evicted by custom lookback: got %v want %v", got, first)
		}
	case <-time.After(200 * time.Millisecond):
		s.probeAccess.Unlock()
		t.Fatal("default cache slot was evicted by long interval call")
	}
	s.probeAccess.Unlock()

	// Increasing pacer observed background wait invalidates the cache immediately.
	p := s.probePacer()
	p.access.Lock()
	p.bgWait.record(time.Now(), 8*time.Minute)
	p.access.Unlock()
	expanded := s.EffectiveFreshWindow(60*time.Second, 20)
	if expanded <= first {
		t.Fatalf("pacer wait increase did not invalidate freshWindow cache: before=%v after=%v", first, expanded)
	}

	// Short TTL expiry refreshes after probes are cleared.
	freshWindowCacheTTL = 15 * time.Millisecond
	s.probeAccess.Lock()
	s.probes = make(map[probeKey]*probeEntry)
	s.probeAccess.Unlock()
	p.access.Lock()
	p.bgWait = recentWaitTracker{}
	p.access.Unlock()
	time.Sleep(25 * time.Millisecond)
	if shrunk := s.EffectiveFreshWindow(60*time.Second, 20); shrunk != 120*time.Second {
		t.Fatalf("expired freshWindow cache did not recompute: got %v want 120s", shrunk)
	}
}
