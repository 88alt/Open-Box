package urltest

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

const (
	minFreshWindow        = 30 * time.Second
	maxDynamicFreshWindow = 10 * time.Minute
	bgRankActive          = 0
	bgRankStandard        = 1
	bgRankBulk            = 2
	bgUrgentBurstLimit    = 4
)

var freshWindowCacheTTL = time.Second

type freshWindowCache struct {
	cachedAt     time.Time
	lookback     time.Duration
	activeCount  int
	limit        int
	spacing      time.Duration
	observedWait time.Duration
}

type probeOwnerKey struct{}
type probeActiveGroupKey struct{}

// WithProbeOwner tags probes under ctx with the owning group name so the
// kernel-wide pacer round-robins fairly across groups even when every group
// shares the same test URL.
func WithProbeOwner(ctx context.Context, owner string) context.Context {
	if owner == "" {
		return ctx
	}
	return context.WithValue(ctx, probeOwnerKey{}, owner)
}

func probeOwnerOf(ctx context.Context, fallback string) string {
	if ctx != nil {
		if owner, ok := ctx.Value(probeOwnerKey{}).(string); ok && owner != "" {
			return owner
		}
	}
	return fallback
}

// WithProbeActiveGroup marks background probes initiated by a group that is
// currently carrying real traffic so its members stay prioritized ahead of
// large idle groups.
func WithProbeActiveGroup(ctx context.Context, active bool) context.Context {
	if !active {
		return ctx
	}
	return context.WithValue(ctx, probeActiveGroupKey{}, true)
}

func probeActiveGroupOf(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(probeActiveGroupKey{}).(bool)
	return v
}

type recentWaitTracker struct {
	bucketStart       time.Time
	curMax            time.Duration
	prevMax           time.Duration
	defaultFreshCache atomic.Pointer[freshWindowCache]
	customFreshCache  atomic.Pointer[freshWindowCache]
}

func (w *recentWaitTracker) invalidateFreshWindowCache() {
	w.defaultFreshCache.Store(nil)
	w.customFreshCache.Store(nil)
}

func (w *recentWaitTracker) freshCacheSlot(lookback time.Duration) *atomic.Pointer[freshWindowCache] {
	if lookback == maxDynamicFreshWindow {
		return &w.defaultFreshCache
	}
	return &w.customFreshCache
}

func (w *recentWaitTracker) record(now time.Time, wait time.Duration) {
	if wait <= 0 {
		return
	}
	prev := w.max(now)
	const window = 5 * time.Minute
	if w.bucketStart.IsZero() || now.Sub(w.bucketStart) >= 2*window {
		w.bucketStart = now
		w.prevMax = 0
		w.curMax = wait
	} else if now.Sub(w.bucketStart) >= window {
		w.bucketStart = now
		w.prevMax = w.curMax
		w.curMax = wait
	} else if wait > w.curMax {
		w.curMax = wait
	}
	if w.max(now) != prev {
		w.invalidateFreshWindowCache()
	}
}

func (w *recentWaitTracker) max(now time.Time) time.Duration {
	const window = 5 * time.Minute
	if w.bucketStart.IsZero() || now.Sub(w.bucketStart) >= 2*window {
		return 0
	}
	if now.Sub(w.bucketStart) >= window {
		return w.curMax
	}
	return max(w.curMax, w.prevMax)
}

func computeFreshWindow(interval time.Duration, activeCount, minMembers, limit int, spacing, probeTimeout, observedWait time.Duration) time.Duration {
	base := max(2*interval, minFreshWindow)
	count := max(activeCount, minMembers)
	if count <= 0 {
		return base
	}
	bgSlots := max(1, limit-1)
	if probeTimeout <= 0 {
		probeTimeout = BackgroundProbeTimeout
	}
	if spacing < 0 {
		spacing = 0
	}
	perNode := spacing + probeTimeout/time.Duration(4*bgSlots)
	estimatedCycle := time.Duration(count) * perNode
	if observedWait > estimatedCycle {
		estimatedCycle = observedWait
	}
	margin := interval
	if margin <= 0 {
		margin = minFreshWindow / 2
	}
	dynamic := estimatedCycle + margin
	if dynamic <= base {
		return base
	}
	capWindow := max(base, maxDynamicFreshWindow)
	return min(dynamic, capWindow)
}

// EffectiveFreshWindow returns the maximum age of a passing, zero-failure probe
// before a healthy member is treated as stale. Normal-sized pools stay at
// max(2*interval, 30s); large multi-group configs expand safely (capped at 10m)
// to match global probe cycle time without ever sheltering real probe or dial
// failures.
func (s *HistoryStorage) EffectiveFreshWindow(interval time.Duration, minMembers int) time.Duration {
	base := max(2*interval, minFreshWindow)
	if s == nil {
		return computeFreshWindow(interval, 0, minMembers, ProbeConcurrency, ProbeSpacing, DefaultProbeTimeout(), 0)
	}
	now := time.Now()
	lookback := max(base, maxDynamicFreshWindow)
	p := s.probePacer()
	slot := p.bgWait.freshCacheSlot(lookback)
	if ttl := freshWindowCacheTTL; ttl > 0 {
		if cached := slot.Load(); cached != nil && cached.lookback == lookback && !now.Before(cached.cachedAt) && now.Sub(cached.cachedAt) < ttl {
			return computeFreshWindow(interval, cached.activeCount, minMembers, cached.limit, cached.spacing, DefaultProbeTimeout(), cached.observedWait)
		}
	}

	activeCount := 0
	s.probeAccess.Lock()
	for _, entry := range s.probes {
		inFlight := false
		select {
		case <-entry.done:
		default:
			inFlight = true
		}
		if inFlight {
			activeCount++
			continue
		}
		at := entry.result.Time
		if at.IsZero() {
			at = entry.previous.Time
		}
		if !at.IsZero() && now.Sub(at) <= lookback {
			activeCount++
		}
	}
	s.probeAccess.Unlock()

	p.access.Lock()
	limit, spacing, observedWait := p.limit, p.spacing, p.bgWait.max(now)
	p.access.Unlock()

	slot.Store(&freshWindowCache{
		cachedAt:     now,
		lookback:     lookback,
		activeCount:  activeCount,
		limit:        limit,
		spacing:      spacing,
		observedWait: observedWait,
	})
	return computeFreshWindow(interval, activeCount, minMembers, limit, spacing, DefaultProbeTimeout(), observedWait)
}

func (s *HistoryStorage) backgroundRank(ctx context.Context, tag, link string, interval time.Duration, hasPrevGood bool) int {
	if s.Bandwidth().HasActive(tag) || s.inUse(tag, link) {
		return bgRankActive
	}
	now := time.Now()
	if s.Bandwidth().IsDownloadFailed(tag, now, nil) {
		return bgRankBulk
	}
	hasBW := s.Bandwidth().HasFreshSample(tag, now)
	shortInterval := interval > 0 && interval <= 2*time.Minute
	if probeActiveGroupOf(ctx) && (shortInterval || hasBW || hasPrevGood) {
		return bgRankActive
	}
	if shortInterval || hasBW || hasPrevGood {
		return bgRankStandard
	}
	return bgRankBulk
}

// BackgroundProbeOrder classifies a member for background sweep ordering (0..4):
// active/in-use first, then bandwidth-measured (non-failed), previously healthy,
// untested cold-start, and finally bandwidth-failed or probe-failed nodes so
// slow/failed nodes never steal initial or refresh probe slots.
func (s *HistoryStorage) BackgroundProbeOrder(tag, link string, now time.Time) int {
	if s == nil || tag == "" {
		return 3
	}
	link = probeLinkDefault(link)
	if s.Bandwidth().HasActive(tag) || s.inUse(tag, link) {
		return 0
	}
	s.probeAccess.Lock()
	entry := s.probes[probeKey{tag, link}]
	var last ProbeResult
	var hasHistory bool
	if entry != nil {
		hasHistory = entry.history != nil && entry.history.Delay > 0
		select {
		case <-entry.done:
			last = entry.result
		default:
			last = entry.previous
		}
	}
	s.probeAccess.Unlock()

	failed := !last.Time.IsZero() && (last.Err != nil || last.Delay == 0) && !hasHistory
	if !failed && s.Bandwidth().HasFreshSample(tag, now) {
		return 1
	}
	if s.Bandwidth().IsDownloadFailed(tag, now, nil) {
		return 4
	}
	if hasHistory || (!last.Time.IsZero() && last.Err == nil && last.Delay > 0) {
		return 2
	}
	if last.Time.IsZero() {
		return 3
	}
	return 4
}

func (p *probePacer) setBgRank(ticket *pacerTicket, bgRank int) {
	if ticket == nil {
		return
	}
	p.access.Lock()
	defer p.access.Unlock()
	if !ticket.queued || ticket.priority != PriorityBackground {
		return
	}
	ticket.bgRank = bgRank
}

// UpgradeProbe raises the priority of an already in-flight probe ticket without
// blocking or acquiring nested locks.
func (s *HistoryStorage) UpgradeProbe(tag, link string, priority ProbePriority) bool {
	if s == nil || tag == "" {
		return false
	}
	link = probeLinkDefault(link)
	s.probeAccess.Lock()
	entry := s.probes[probeKey{tag, link}]
	var ticket *pacerTicket
	if entry != nil {
		select {
		case <-entry.done:
		default:
			ticket = entry.ticket
		}
	}
	s.probeAccess.Unlock()
	if ticket == nil {
		return false
	}
	s.probePacer().upgrade(ticket, priority)
	return true
}

// ReconcileBackgroundQueue updates queued background probe ranks after a
// bandwidth snapshot arrives so newly recognized measured nodes jump ahead of
// cold or download-failed nodes without holding probeAccess and pacer.access
// simultaneously.
func (s *HistoryStorage) ReconcileBackgroundQueue(now time.Time) {
	if s == nil {
		return
	}
	type queuedProbe struct {
		key    probeKey
		ticket *pacerTicket
	}
	s.probeAccess.Lock()
	var queued []queuedProbe
	for k, entry := range s.probes {
		if entry == nil || entry.ticket == nil {
			continue
		}
		select {
		case <-entry.done:
		default:
			queued = append(queued, queuedProbe{key: k, ticket: entry.ticket})
		}
	}
	s.probeAccess.Unlock()
	if len(queued) == 0 {
		return
	}
	bw := s.Bandwidth()
	pacer := s.probePacer()
	for _, item := range queued {
		if bw.HasActive(item.key.tag) || s.inUse(item.key.tag, item.key.link) || bw.HasFreshSample(item.key.tag, now) {
			pacer.setBgRank(item.ticket, bgRankActive)
		} else if bw.IsDownloadFailed(item.key.tag, now, nil) {
			pacer.setBgRank(item.ticket, bgRankBulk)
		}
	}
}

// IsProbeUnknown reports whether tag has no fresh passing probe and no
// confirmed/recent probe failure or active confirmation wait for link.
func (s *HistoryStorage) IsProbeUnknown(tag, link string, now time.Time, window time.Duration) bool {
	if s == nil || tag == "" {
		return false
	}
	link = probeLinkDefault(link)
	if s.Confirming(tag, link) {
		return false
	}
	s.probeAccess.Lock()
	entry := s.probes[probeKey{tag, link}]
	if entry == nil {
		s.probeAccess.Unlock()
		return true
	}
	if entry.history != nil && entry.history.Delay > 0 && !now.Before(entry.history.Time) && now.Sub(entry.history.Time) <= window {
		s.probeAccess.Unlock()
		return false
	}
	var last ProbeResult
	select {
	case <-entry.done:
		last = entry.result
	default:
		last = entry.previous
	}
	s.probeAccess.Unlock()
	if last.Time.IsZero() {
		return true
	}
	if (last.Err != nil && !errors.Is(last.Err, context.Canceled)) || last.Delay == 0 {
		return false
	}
	return now.Sub(last.Time) > window
}
