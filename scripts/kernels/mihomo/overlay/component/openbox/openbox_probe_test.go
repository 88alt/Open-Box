package openbox

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestProbeCacheKeepsConditionsAndCompletionTime(t *testing.T) {
	var calls atomic.Int32
	c := Condition(t.Name(), "http://example.test", "204")
	ctx := WithProbeOptions(context.Background(), ProbeOptions{Interval: time.Hour, Timeout: time.Second})
	run := func(context.Context) (uint16, error) { calls.Add(1); return 12, nil }
	if _, e := Probe(ctx, "node", c, run); e != nil {
		t.Fatal(e)
	}
	first := Result(c)
	Probe(ctx, "node", c, run)
	if calls.Load() != 1 || !Result(c).Time.Equal(first.Time) {
		t.Fatal("cache created a fresh observation")
	}
	other := Condition(c.Tag, c.URL, "200")
	Probe(ctx, "node", other, func(context.Context) (uint16, error) { calls.Add(1); return 0, errors.New("status") })
	if calls.Load() != 2 || Result(c).Err != nil || Result(other).Err == nil {
		t.Fatal("status conditions shared results")
	}
	Probe(ctx, "replacement", c, run)
	if calls.Load() != 3 {
		t.Fatal("replacement reused prior node health")
	}
}

func TestProbeQueueTimeoutStartsAfterAdmission(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() { ProbeSpacing = prevSpacing }()
	releases := []func(){}
	for i := 0; i < 3; i++ {
		r, e := acquire(context.Background(), 2)
		if e != nil {
			t.Fatal(e)
		}
		releases = append(releases, r)
	}
	released := false
	defer func() {
		if !released {
			for _, r := range releases {
				r()
			}
		}
	}()
	done := make(chan error, 1)
	c := Condition(t.Name(), "http://example.test", "")
	go func() {
		_, e := Probe(WithProbeOptions(context.Background(), ProbeOptions{Timeout: 30 * time.Millisecond}), "node", c, func(ctx context.Context) (uint16, error) {
			select {
			case <-time.After(10 * time.Millisecond):
				return 10, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		})
		done <- e
	}()
	time.Sleep(60 * time.Millisecond)
	for _, r := range releases {
		r()
	}
	released = true
	if err := <-done; err != nil {
		t.Fatalf("queue time consumed the node timeout: %v", err)
	}
}

func TestProbeCancelledQueueDoesNotPublishFailure(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() { ProbeSpacing = prevSpacing }()
	releases := []func(){}
	for i := 0; i < 3; i++ {
		r, _ := acquire(context.Background(), 2)
		releases = append(releases, r)
	}
	defer func() {
		for _, r := range releases {
			r()
		}
	}()
	c := Condition(t.Name(), "http://example.test", "")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := Probe(ctx, "node", c, func(context.Context) (uint16, error) { t.Error("cancelled task ran"); return 1, nil })
	if !errors.Is(err, context.DeadlineExceeded) || !Result(c).Time.IsZero() {
		t.Fatal("queue cancellation became node health")
	}
}

func TestProbeCriticalPromotesQueuedSharedFlight(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() { ProbeSpacing = prevSpacing }()
	releases := []func(){}
	for i := 0; i < 3; i++ {
		r, _ := acquire(context.Background(), 2)
		releases = append(releases, r)
	}
	defer func() {
		for _, r := range releases {
			r()
		}
	}()
	c := Condition(t.Name(), "http://example.test", "")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	calls := atomic.Int32{}
	run := func(context.Context) (uint16, error) { calls.Add(1); return 8, nil }
	done := make(chan error, 1)
	go func() { _, err := Probe(ctx, "node", c, run); done <- err }()
	for {
		state.Lock()
		e := state.entries[c]
		ready := e != nil && e.flight != nil
		state.Unlock()
		if ready {
			break
		}
		time.Sleep(time.Millisecond)
	}
	_, err := Probe(WithProbeOptions(ctx, ProbeOptions{Priority: "critical"}), "node", c, run)
	if err != nil {
		t.Fatal("critical did not take the reserved slot", err)
	}
	if err = <-done; err != nil || calls.Load() != 1 {
		t.Fatal("shared flight was not reused", err, calls.Load())
	}
}

func TestProbeSpacingThrottlesBurstStarts(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 30 * time.Millisecond
	admission.Lock()
	admission.next = time.Time{}
	admission.Unlock()
	defer func() {
		ProbeSpacing = prevSpacing
		admission.Lock()
		admission.next = time.Time{}
		admission.Unlock()
	}()

	starts := make(chan time.Time, 3)
	errs := make(chan error, 3)
	for i := 0; i < 3; i++ {
		c := Condition(t.Name()+string(rune('A'+i)), "http://example.test", "")
		go func(cond ProbeCondition) {
			_, err := Probe(WithProbeOptions(context.Background(), ProbeOptions{Timeout: time.Second}), cond.Tag, cond, func(context.Context) (uint16, error) {
				starts <- time.Now()
				return 5, nil
			})
			errs <- err
		}(c)
	}
	var minAt, maxAt time.Time
	for i := 0; i < 3; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		at := <-starts
		if minAt.IsZero() || at.Before(minAt) {
			minAt = at
		}
		if maxAt.IsZero() || at.After(maxAt) {
			maxAt = at
		}
	}
	span := maxAt.Sub(minAt)
	if span < 45*time.Millisecond {
		t.Fatalf("expected 3 burst starts to span at least ~60ms with 30ms spacing, got %v", span)
	}
}

func TestProbeDoesNotBumpRevisionOnNormalProbes(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() { ProbeSpacing = prevSpacing }()
	c := Condition(t.Name(), "http://example.test", "")
	before := Snapshot([]ProbeCondition{c})["revision"].(uint64)
	if _, err := Probe(context.Background(), "node", c, func(context.Context) (uint16, error) { return 25, nil }); err != nil {
		t.Fatal(err)
	}
	after := Snapshot([]ProbeCondition{c})["revision"].(uint64)
	if after != before {
		t.Fatalf("normal probe bumped snapshot revision: %d -> %d", before, after)
	}
}

func TestProbeSharedFlightSurvivesStartedCallerCancel(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() { ProbeSpacing = prevSpacing }()
	c := Condition(t.Name(), "http://example.test", "")
	started := make(chan struct{})
	release := make(chan struct{})
	run := func(ctx context.Context) (uint16, error) {
		close(started)
		select {
		case <-release:
			return 18, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	firstCtx, firstCancel := context.WithCancel(context.Background())
	firstDone := make(chan error, 1)
	go func() {
		_, err := Probe(WithProbeOptions(firstCtx, ProbeOptions{Timeout: time.Second}), "node", c, run)
		firstDone <- err
	}()
	<-started
	secondDone := make(chan uint16, 1)
	secondErr := make(chan error, 1)
	go func() {
		d, err := Probe(WithProbeOptions(context.Background(), ProbeOptions{Timeout: time.Second}), "node", c, run)
		secondDone <- d
		secondErr <- err
	}()
	time.Sleep(15 * time.Millisecond)
	firstCancel()
	if err := <-firstDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled caller error, got %v", err)
	}
	close(release)
	if err := <-secondErr; err != nil {
		t.Fatalf("shared flight was aborted by first caller cancel: %v", err)
	}
	if d := <-secondDone; d != 18 {
		t.Fatalf("unexpected shared flight delay: %d", d)
	}
}

func TestProbeIdleMemberFailsImmediatelyAndUnexpectedStatusConfirms(t *testing.T) {
	prevSpacing := ProbeSpacing
	prevDelay := ConfirmDelay
	ProbeSpacing = 0
	ConfirmDelay = 25 * time.Millisecond
	SetGroupInspector(func(identity any, c ProbeCondition) (bool, bool) {
		return true, identity == "active-node"
	})
	defer func() {
		ProbeSpacing = prevSpacing
		ConfirmDelay = prevDelay
		SetGroupInspector(nil)
	}()

	idleCond := Condition(t.Name()+"-idle", "http://example.test", "204")
	_, _ = Probe(context.Background(), "idle-node", idleCond, func(context.Context) (uint16, error) {
		return 0, errors.New("unexpected status 403")
	})
	if HoldCurrent(idleCond) {
		t.Fatal("idle group member entered HoldCurrent confirmation wait")
	}
	state.Lock()
	idleConfirmed := state.entries[idleCond].confirmed
	state.Unlock()
	if !idleConfirmed {
		t.Fatal("idle group member was not immediately marked confirmed failed")
	}

	activeCond := Condition(t.Name()+"-active", "http://example.test", "204")
	_, _ = Probe(context.Background(), "active-node", activeCond, func(context.Context) (uint16, error) {
		return 0, errors.New("unexpected status 403")
	})
	if !HoldCurrent(activeCond) {
		t.Fatal("active member did not enter HoldCurrent grace window")
	}
	deadline := time.Now().Add(2 * time.Second)
	for HoldCurrent(activeCond) && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if HoldCurrent(activeCond) {
		t.Fatal("active member stayed stuck in HoldCurrent")
	}
	state.Lock()
	activeConfirmed := state.entries[activeCond].confirmed
	state.Unlock()
	if !activeConfirmed {
		t.Fatal("active member did not confirm after recheck")
	}
}

func TestProbeQualityPenalizesRepeatedPacketLoss(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() { ProbeSpacing = prevSpacing }()
	flakyCond := Condition(t.Name()+"-flaky", "http://loss.test", "")
	steadyCond := Condition(t.Name()+"-steady", "http://loss.test", "")
	for _, delay := range []uint16{50, 0, 260, 0, 60, 0, 280} {
		if delay == 0 {
			_, _ = Probe(context.Background(), "flaky", flakyCond, func(context.Context) (uint16, error) { return 0, errors.New("timeout") })
		} else {
			_, _ = Probe(context.Background(), "flaky", flakyCond, func(context.Context) (uint16, error) { return delay, nil })
		}
	}
	for _, delay := range []uint16{90, 92, 91, 93} {
		_, _ = Probe(context.Background(), "steady", steadyCond, func(context.Context) (uint16, error) { return delay, nil })
	}
	now := time.Now()
	flaky := Quality(flakyCond, now)
	steady := Quality(steadyCond, now)
	if flaky.Availability <= 0 || flaky.Availability >= 85 || !flaky.HasJitter || flaky.Jitter < 100 {
		t.Fatalf("expected packet-loss availability and cross-failure jitter, got %+v", flaky)
	}
	bw := NewBandwidthState()
	bw.Replace(map[string]BandwidthSample{
		"flaky":  {Mbps: 200, At: now.UnixMilli(), PeriodMs: 7200000},
		"steady": {Mbps: 200, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	scores, ok := bw.QualityScores(map[string]ProbeQuality{"flaky": flaky, "steady": steady}, now, nil)
	if !ok || scores["flaky"] >= scores["steady"]-25 {
		t.Fatalf("expected flaky node to score far below steady node: %+v", scores)
	}
}

func TestProbeFixedCadenceDoesNotSkipAlternateIntervalsAndHonorsDefaultTimeout(t *testing.T) {
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	prevTimeout := DefaultProbeTimeout()
	defer func() {
		ProbeSpacing = prevSpacing
		SetDefaultProbeTimeout(prevTimeout)
	}()

	SetDefaultProbeTimeout(12 * time.Second)
	if got := DefaultProbeTimeout(); got != 12*time.Second {
		t.Fatalf("DefaultProbeTimeout = %v, want 12s", got)
	}
	var observedDeadline time.Duration
	cTimeout := Condition(t.Name()+"-timeout", "http://example.test", "")
	_, err := Probe(context.Background(), "node-t", cTimeout, func(ctx context.Context) (uint16, error) {
		if dl, ok := ctx.Deadline(); ok {
			observedDeadline = time.Until(dl)
		}
		return 15, nil
	})
	if err != nil || observedDeadline < 10*time.Second || observedDeadline > 13*time.Second {
		t.Fatalf("probe did not inherit DefaultProbeTimeout: err=%v remaining=%v", err, observedDeadline)
	}

	// Simulate fixed-cadence ticker firing at T0 and T0 + interval where probe takes 30ms.
	interval := 80 * time.Millisecond
	cCadence := Condition(t.Name()+"-cadence", "http://example.test", "")
	var runs atomic.Int32
	probeOnce := func() bool {
		reused := false
		ctx := WithProbeOptions(context.Background(), ProbeOptions{Interval: interval, Reused: &reused})
		_, _ = Probe(ctx, "node-c", cCadence, func(context.Context) (uint16, error) {
			runs.Add(1)
			time.Sleep(30 * time.Millisecond)
			return 30, nil
		})
		return reused
	}
	t0 := time.Now()
	if probeOnce() {
		t.Fatal("initial probe unexpectedly reused cache")
	}
	// Immediate read within the same interval reuses cache.
	if !probeOnce() {
		t.Fatal("same-round read did not reuse fresh probe")
	}
	// Wait until T0 + interval (note: completion was at T0 + 30ms, so time.Since(result.Time) is only ~50ms < 80ms!).
	if wait := time.Until(t0.Add(interval + 2*time.Millisecond)); wait > 0 {
		time.Sleep(wait)
	}
	if probeOnce() || runs.Load() != 2 {
		t.Fatalf("fixed-cadence second tick was skipped due to completion timestamp drift: runs=%d", runs.Load())
	}
}

func TestProbeAntiStarvationMultiGroupReuseAndBackgroundPriority(t *testing.T) {
	Reset(nil)
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	defer func() {
		ProbeSpacing = prevSpacing
		Reset(nil)
		Bandwidth.Replace(nil)
		SetGroupInspector(nil)
	}()

	// 1. Execution-start reuse anchor: probe waits 70ms behind 3 occupied background slots,
	// then executes in 5ms. Second group calling Probe(interval=50ms) immediately after
	// MUST reuse the freshly completed probe instead of re-enqueueing a duplicate.
	releases := make([]func(), 0, 3)
	for range 3 {
		r, err := acquire(context.Background(), 2)
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, r)
	}
	c := Condition(t.Name()+"-shared", "http://shared.invalid", "")
	var calls atomic.Int32
	done := make(chan bool, 1)
	go func() {
		reused := false
		ctx := WithProbeOptions(context.Background(), ProbeOptions{Interval: 50 * time.Millisecond, Owner: "group-a", Reused: &reused})
		_, _ = Probe(ctx, "shared-id", c, func(context.Context) (uint16, error) {
			calls.Add(1)
			time.Sleep(5 * time.Millisecond)
			return 20, nil
		})
		done <- reused
	}()
	for {
		state.Lock()
		e := state.entries[c]
		ready := e != nil && e.flight != nil
		state.Unlock()
		if ready {
			break
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(70 * time.Millisecond)
	for _, r := range releases {
		r()
	}
	if <-done || calls.Load() != 1 {
		t.Fatalf("unexpected first probe execution: calls=%d", calls.Load())
	}
	reused2 := false
	ctx2 := WithProbeOptions(context.Background(), ProbeOptions{Interval: 50 * time.Millisecond, Owner: "group-b", Reused: &reused2})
	_, err := Probe(ctx2, "shared-id", c, func(context.Context) (uint16, error) {
		calls.Add(1)
		return 25, nil
	})
	if err != nil || !reused2 || calls.Load() != 1 {
		t.Fatalf("second group re-probed freshly completed node after queue wait: err=%v reused=%v calls=%d", err, reused2, calls.Load())
	}

	// 2. Background urgency + anti-starvation burst cap + BackgroundProbeOrder.
	releases2 := make([]func(), 0, 3)
	for range 3 {
		r, err := acquire(context.Background(), 2)
		if err != nil {
			t.Fatal(err)
		}
		releases2 = append(releases2, r)
	}
	orderCh := make(chan string, 8)
	queued := 0
	enqueueBg := func(name, owner string, iv time.Duration, active bool) {
		cond := Condition(t.Name()+"-"+name, "http://prio.invalid", "")
		queued++
		want := queued
		go func() {
			ctx := WithProbeOptions(context.Background(), ProbeOptions{Interval: iv, Owner: owner, ActiveGroup: active})
			_, _ = Probe(ctx, name, cond, func(context.Context) (uint16, error) {
				orderCh <- name
				return 10, nil
			})
		}()
		deadline := time.Now().Add(2 * time.Second)
		for {
			admission.Lock()
			n := len(admission.queues[2])
			admission.Unlock()
			if n >= want {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %d background probes queued (got %d)", want, n)
			}
			time.Sleep(time.Millisecond)
		}
	}
	enqueueBg("bulk-1", "all-auto", 5*time.Minute, false)
	enqueueBg("bulk-2", "all-auto", 5*time.Minute, false)
	for i := 1; i <= 5; i++ {
		enqueueBg("active-"+string(rune('0'+i)), "hk-lb", time.Minute, true)
	}
	// Release 1 slot at a time so pop order is deterministic under concurrency.
	got := make([]string, 0, 7)
	releases2[0]()
	for range 7 {
		got = append(got, <-orderCh)
	}
	releases2[1]()
	releases2[2]()
	// Verify all 4 initial urgent probes run before bulk-1, then burst cap serves bulk-1 before active-5.
	if got[0] != "active-1" || got[1] != "active-2" || got[2] != "active-3" || got[3] != "active-4" || got[4] != "bulk-1" || got[5] != "active-5" {
		t.Fatalf("unexpected mihomo background priority/anti-starvation order: %v", got)
	}

	// 3. BackgroundProbeOrder ranks active < measured < healthy < untested < download-failed / probe-failed.
	now := time.Now()
	Bandwidth.Replace(map[string]BandwidthSample{
		t.Name() + "-measured": {Mbps: 200, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	Bandwidth.SetFailed(map[string]BandwidthSample{
		t.Name() + "-bw-failed":        {At: now.UnixMilli(), PeriodMs: 7200000},
		t.Name() + "-bw-failed-active": {At: now.UnixMilli(), PeriodMs: 7200000},
	})
	Bandwidth.Reserve(t.Name()+"-bw-failed-active", []string{"grp"})
	defer Bandwidth.Release(t.Name()+"-bw-failed-active", []string{"grp"})
	defer Bandwidth.SetFailed(nil)
	SetGroupInspector(func(identity any, c ProbeCondition) (bool, bool) {
		return true, identity == "in-use-id"
	})
	cHealthy := Condition(t.Name()+"-healthy", "http://ord.invalid", "")
	_, _ = Probe(context.Background(), "healthy-id", cHealthy, func(context.Context) (uint16, error) { return 20, nil })
	cFailed := Condition(t.Name()+"-failed", "http://ord.invalid", "")
	_, _ = Probe(context.Background(), "failed-id", cFailed, func(context.Context) (uint16, error) { return 0, errors.New("down") })

	oActive := BackgroundProbeOrder("in-use-id", Condition(t.Name()+"-active", "http://ord.invalid", ""), now)
	oActiveBWFail := BackgroundProbeOrder("act-bwf-id", Condition(t.Name()+"-bw-failed-active", "http://ord.invalid", ""), now)
	oMeasured := BackgroundProbeOrder("meas-id", Condition(t.Name()+"-measured", "http://ord.invalid", ""), now)
	oHealthy := BackgroundProbeOrder("healthy-id", cHealthy, now)
	oUntested := BackgroundProbeOrder("untested-id", Condition(t.Name()+"-untested", "http://ord.invalid", ""), now)
	oBWFailed := BackgroundProbeOrder("bw-failed-id", Condition(t.Name()+"-bw-failed", "http://ord.invalid", ""), now)
	oFailed := BackgroundProbeOrder("failed-id", cFailed, now)
	if !(oActive == 0 && oActiveBWFail == 0 && oMeasured == 1 && oHealthy == 2 && oUntested == 3 && oBWFailed == 4 && oFailed == 4) {
		t.Fatalf("BackgroundProbeOrder mismatch: active=%d activeBWF=%d measured=%d healthy=%d untested=%d bwFailed=%d failed=%d",
			oActive, oActiveBWFail, oMeasured, oHealthy, oUntested, oBWFailed, oFailed)
	}

	// 3b. ReconcileBackgroundQueue promotes queued measured node ahead of queued download-failed node.
	releases3 := make([]func(), 0, 3)
	for range 3 {
		r, err := acquire(context.Background(), 2)
		if err != nil {
			t.Fatal(err)
		}
		releases3 = append(releases3, r)
	}
	recCh := make(chan string, 2)
	recQueued := 0
	var recWG sync.WaitGroup
	enqueueRec := func(name string) {
		cond := Condition(t.Name()+"-rec-"+name, "http://rec.invalid", "")
		recQueued++
		want := recQueued
		recWG.Add(1)
		go func() {
			defer recWG.Done()
			ctx := WithProbeOptions(context.Background(), ProbeOptions{Interval: time.Minute, Owner: "hk-lb"})
			_, _ = Probe(ctx, name, cond, func(context.Context) (uint16, error) {
				recCh <- name
				return 10, nil
			})
		}()
		deadline := time.Now().Add(2 * time.Second)
		for {
			admission.Lock()
			n := len(admission.queues[2])
			admission.Unlock()
			if n >= want {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %d queued reconcile probes (got %d)", want, n)
			}
			time.Sleep(time.Millisecond)
		}
	}
	enqueueRec("nice-failed")
	enqueueRec("hk-fast")
	Bandwidth.Replace(map[string]BandwidthSample{
		t.Name() + "-rec-hk-fast": {Mbps: 300, At: now.UnixMilli(), PeriodMs: 7200000},
	})
	Bandwidth.SetFailed(map[string]BandwidthSample{
		t.Name() + "-rec-nice-failed": {At: now.UnixMilli(), PeriodMs: 7200000},
	})
	ReconcileBackgroundQueue(time.Now())
	releases3[0]()
	firstRec := <-recCh
	secondRec := <-recCh
	releases3[1]()
	releases3[2]()
	recWG.Wait()
	if firstRec != "hk-fast" || secondRec != "nice-failed" {
		t.Fatalf("ReconcileBackgroundQueue failed to promote measured node ahead of failed node: got [%s, %s]", firstRec, secondRec)
	}

	// 4. Dynamic freshWindow math matches sing-box identically.
	if w := computeFreshWindow(60*time.Second, 20, 20, 4, 250*time.Millisecond, 5*time.Second, 0); w != 120*time.Second {
		t.Fatalf("small pool freshWindow = %v, want 120s", w)
	}
	if w := computeFreshWindow(60*time.Second, 426, 96, 4, 250*time.Millisecond, 5*time.Second, 0); w < 300*time.Second || w > 10*time.Minute {
		t.Fatalf("426-node freshWindow = %v, want between 300s and 10m", w)
	}
	if w := computeFreshWindow(60*time.Second, 2000, 96, 4, 250*time.Millisecond, 5*time.Second, 0); w != 10*time.Minute {
		t.Fatalf("huge pool freshWindow = %v, want 10m cap", w)
	}
}

func TestEffectiveFreshWindowCacheAndConfirmedFailureVersion(t *testing.T) {
	Reset(nil)
	prevSpacing := ProbeSpacing
	ProbeSpacing = 0
	SetGroupInspector(func(any, ProbeCondition) (bool, bool) { return true, false })
	defer func() {
		SetGroupInspector(nil)
		ProbeSpacing = prevSpacing
		Reset(nil)
	}()

	// 1. EffectiveFreshWindow populates atomic cache and reuses it within TTL.
	w1 := EffectiveFreshWindow(60*time.Second, 10)
	c1 := freshWindowCache.Load()
	if c1 == nil || w1 != 120*time.Second {
		t.Fatalf("unexpected initial freshWindow=%v cache=%v", w1, c1)
	}
	w2 := EffectiveFreshWindow(60*time.Second, 10)
	c2 := freshWindowCache.Load()
	if c2 != c1 || w2 != w1 {
		t.Fatalf("expected atomic cache hit with identical entry pointer: w1=%v w2=%v", w1, w2)
	}
	// Changing ProbeSpacing takes effect immediately even on cached activeCount.
	ProbeSpacing = 250 * time.Millisecond
	if wLarge := EffectiveFreshWindow(60*time.Second, 400); wLarge <= 120*time.Second {
		t.Fatalf("expected dynamic freshWindow for 400 minMembers, got %v", wLarge)
	}
	ProbeSpacing = 0

	// New probe invalidates cache epoch so activeCount updates immediately.
	epochBefore := freshWindowEpoch.Load()
	cFail := Condition(t.Name()+"-fail", "http://ver.invalid", "")
	v0 := ConfirmedFailureVersion()
	if HasConfirmedFailures() {
		t.Fatal("expected no confirmed failures after Reset")
	}
	_, _ = Probe(context.Background(), "node-fail", cFail, func(context.Context) (uint16, error) {
		return 0, errors.New("down")
	})
	if freshWindowEpoch.Load() == epochBefore {
		t.Fatal("new probe entry did not invalidate freshWindowCache epoch")
	}
	v1 := ConfirmedFailureVersion()
	if !HasConfirmedFailures() || v1 <= v0 {
		t.Fatalf("expected confirmed failure version bump: has=%v v0=%d v1=%d", HasConfirmedFailures(), v0, v1)
	}

	// Steady-state repeated failure on already confirmed-failed node must NOT bump version.
	_, _ = Probe(WithProbeOptions(context.Background(), ProbeOptions{Force: true}), "node-fail", cFail, func(context.Context) (uint16, error) {
		return 0, errors.New("still down")
	})
	if v2 := ConfirmedFailureVersion(); v2 != v1 {
		t.Fatalf("steady-state repeated confirmed failure bumped version: %d -> %d", v1, v2)
	}

	// Newly healthy replacement node while confirmed failure exists bumps version once,
	// and subsequent steady-state healthy probes do NOT bump version.
	cGood := Condition(t.Name()+"-good", "http://ver.invalid", "")
	_, err := Probe(context.Background(), "node-good", cGood, func(context.Context) (uint16, error) { return 20, nil })
	if err != nil {
		t.Fatal(err)
	}
	v3 := ConfirmedFailureVersion()
	if v3 <= v1 {
		t.Fatalf("expected newly healthy replacement to bump version while failure exists: v1=%d v3=%d", v1, v3)
	}
	_, err = Probe(WithProbeOptions(context.Background(), ProbeOptions{Force: true}), "node-good", cGood, func(context.Context) (uint16, error) { return 22, nil })
	if err != nil {
		t.Fatal(err)
	}
	if v4 := ConfirmedFailureVersion(); v4 != v3 {
		t.Fatalf("steady-state healthy probe bumped version: %d -> %d", v3, v4)
	}

	// Recovering the failed node clears HasConfirmedFailures().
	_, err = Probe(WithProbeOptions(context.Background(), ProbeOptions{Force: true}), "node-fail", cFail, func(context.Context) (uint16, error) { return 25, nil })
	if err != nil {
		t.Fatal(err)
	}
	if HasConfirmedFailures() {
		t.Fatal("expected HasConfirmedFailures=false after failed node recovered")
	}
}
