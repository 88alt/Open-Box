//go:build go1.25

package outboundgroup

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	N "github.com/metacubex/mihomo/common/net"
	"github.com/metacubex/mihomo/common/utils"
	OB "github.com/metacubex/mihomo/component/openbox"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
	"github.com/metacubex/sing/common/buf"
)

const (
	openBoxDialTimeout         = 15 * time.Second
	openBoxDialAttemptTimeout  = 5 * time.Second
	openBoxDialFailCooldown    = 10 * time.Second
	openBoxDialProbeMinSpacing = 5 * time.Second
	openBoxURLTestMaxAttempts  = 3
	openBoxBalanceParallel     = 4
	openBoxBalanceHedgeStagger = 200 * time.Millisecond
	openBoxColdAccelMaxNodes   = 12
	openBoxColdAccelWorkers    = 3
)

type BusinessPreferenceOptions struct {
	ReliabilityHalfLifeMinutes int `json:"reliability_half_life_minutes"`
	PerformanceTTLSeconds      int `json:"performance_ttl_seconds"`
}
type openBoxGroupOptions struct {
	Bandwidth      bool                       `json:"bandwidth"`
	Business       *BusinessPreferenceOptions `json:"business_preference"`
	Weights        *OB.NodeScoreWeights       `json:"node_score_weights"`
	ProbeTimeoutMs int                        `json:"probe_timeout_ms,omitempty"`
}
type openBoxURLTest = URLTest
type OpenBoxGroup struct {
	*openBoxURLTest
	mu            sync.Mutex
	options       openBoxGroupOptions
	balance       bool
	interval      time.Duration
	probeTimeout  time.Duration
	currentTCP    C.Proxy
	currentUDP    C.Proxy
	sinceTCP      time.Time
	sinceUDP      time.Time
	cursor        int
	business      *businessPreference
	dialFailedTCP map[string]time.Time
	dialFailedUDP map[string]time.Time
	dialProbeAt   map[string]time.Time
	stalls        map[string]int
	accelRunning  atomic.Bool
}

func NewOpenBoxGroup(option GroupCommonOption, tolerance uint16, interval time.Duration, raw any, fallback C.Proxy, providers []P.ProxyProvider) (ProxyGroup, error) {
	u, err := NewURLTest(option, URLTestOption{Tolerance: tolerance}, fallback, providers)
	if err != nil {
		return nil, err
	}
	g := &OpenBoxGroup{
		openBoxURLTest: u,
		balance:        option.Type == "load-balance",
		interval:       interval,
		probeTimeout:   time.Duration(option.TestTimeout) * time.Millisecond,
		dialFailedTCP:  map[string]time.Time{},
		dialFailedUDP:  map[string]time.Time{},
		dialProbeAt:    map[string]time.Time{},
		stalls:         map[string]int{},
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(body, &g.options); err != nil {
		return nil, err
	}
	if g.options.Weights != nil && !g.options.Weights.Valid() {
		return nil, errors.New("invalid Open-Box score weights")
	}
	if g.options.ProbeTimeoutMs >= 1000 && g.options.ProbeTimeoutMs <= 60000 {
		OB.SetDefaultProbeTimeout(time.Duration(g.options.ProbeTimeoutMs) * time.Millisecond)
	}
	if g.options.Business != nil {
		g.business = newBusinessPreference(g.options.Business, 0)
	}
	return g, nil
}
func (g *OpenBoxGroup) Type() C.AdapterType {
	if g.balance {
		return C.LoadBalance
	}
	return C.URLTest
}
func (g *OpenBoxGroup) freshWindow() time.Duration {
	return OB.EffectiveFreshWindow(g.interval, len(g.GetProxies(false)))
}
func probeResultHealthy(r OB.ProbeResult, now time.Time, window time.Duration) bool {
	if r.Time.IsZero() || r.Err != nil || r.Delay == 0 {
		return false
	}
	age := now.Sub(r.Time)
	return age >= 0 && age <= window
}

func (g *OpenBoxGroup) healthyWithWindow(p C.Proxy, now time.Time, window time.Duration) bool {
	return probeResultHealthy(OB.Result(OB.Condition(p.Name(), g.testUrl, g.expectedStatus)), now, window)
}
func (g *OpenBoxGroup) healthy(p C.Proxy, now time.Time) bool {
	return g.healthyWithWindow(p, now, g.freshWindow())
}

// InspectMemberUsage lets component/openbox distinguish active members from
// idle standbys so only actively used nodes trigger 10-second critical rechecks.
func (g *OpenBoxGroup) InspectMemberUsage(proxy C.Proxy, c OB.ProbeCondition) (member bool, inUse bool) {
	expected := OB.Condition("", "", g.expectedStatus).Expected
	if c.URL != g.testUrl || c.Expected != expected {
		return false, false
	}
	found := false
	for _, p := range g.GetProxies(false) {
		if p == proxy {
			found = true
			break
		}
	}
	if !found {
		return false, false
	}
	if g.balance {
		used := OB.Bandwidth.Active(proxy.Name(), g.Name()) > 0
		if !used && g.business != nil {
			used = g.business.hasActiveWinner(proxy, time.Now())
		}
		return true, used
	}
	g.mu.Lock()
	used := g.currentTCP == proxy || g.currentUDP == proxy
	g.mu.Unlock()
	if !used && g.business != nil {
		used = g.business.hasActiveWinner(proxy, time.Now())
	}
	return true, used
}

func (g *OpenBoxGroup) inDialCooldownLocked(name string, udp bool, now time.Time, mutate bool) bool {
	return g.inDialCooldownWithResultLocked(name, udp, now, mutate, OB.ProbeResult{}, false)
}

func (g *OpenBoxGroup) inDialCooldownWithResultLocked(name string, udp bool, now time.Time, mutate bool, r OB.ProbeResult, hasResult bool) bool {
	failedMap := g.dialFailedTCP
	if udp {
		failedMap = g.dialFailedUDP
	}
	failedAt := failedMap[name]
	if failedAt.IsZero() {
		return false
	}
	if !udp {
		if !hasResult {
			r = OB.Result(OB.Condition(name, g.testUrl, g.expectedStatus))
		}
		if !r.Time.IsZero() && r.Err == nil && r.Delay > 0 && r.Time.After(failedAt) {
			if mutate {
				delete(failedMap, name)
			}
			return false
		}
	}
	if now.Sub(failedAt) >= openBoxDialFailCooldown {
		if mutate {
			delete(failedMap, name)
		}
		return false
	}
	return true
}

func (g *OpenBoxGroup) recordDialFailure(p C.Proxy, udp bool) {
	if p == nil || p == g.EmptyFallback() {
		return
	}
	now := time.Now()
	shouldProbe := false
	g.mu.Lock()
	if udp {
		if g.dialFailedUDP == nil {
			g.dialFailedUDP = map[string]time.Time{}
		}
		g.dialFailedUDP[p.Name()] = now
	} else {
		if g.dialFailedTCP == nil {
			g.dialFailedTCP = map[string]time.Time{}
		}
		g.dialFailedTCP[p.Name()] = now
	}
	if g.dialProbeAt == nil {
		g.dialProbeAt = map[string]time.Time{}
	}
	if now.Sub(g.dialProbeAt[p.Name()]) >= openBoxDialProbeMinSpacing {
		g.dialProbeAt[p.Name()] = now
		shouldProbe = true
	}
	g.mu.Unlock()
	if shouldProbe {
		g.triggerCriticalProbe(p)
	}
}

func (g *OpenBoxGroup) triggerCriticalProbe(p C.Proxy) {
	g.triggerCriticalProbeWithForce(p, true)
}

func (g *OpenBoxGroup) triggerCriticalProbeWithForce(p C.Proxy, force bool) {
	if p == nil || p == g.EmptyFallback() || g.testUrl == "" {
		return
	}
	testURL, expected := g.testUrl, g.expectedStatus
	probeTimeout := g.probeTimeout
	interval := g.interval
	owner := g.Name()
	go func() {
		var ranges utils.IntRanges[uint16]
		if expected != "" {
			ranges, _ = utils.NewUnsignedRanges[uint16](expected)
		}
		if probeTimeout <= 0 {
			probeTimeout = OB.DefaultProbeTimeout()
		}
		probeCtx := OB.WithProbeOptions(context.Background(), OB.ProbeOptions{
			Force:    force,
			Interval: interval,
			Priority: "critical",
			Timeout:  probeTimeout,
			Owner:    owner,
		})
		if delay, err := p.URLTest(probeCtx, testURL, ranges); err == nil && delay > 0 && !force && !g.balance && g.options.Bandwidth {
			g.ReselectBandwidth()
		}
	}()
}

func (g *OpenBoxGroup) recordHedgeOutcome(winner string, stalled []C.Proxy) {
	var toProbe []C.Proxy
	now := time.Now()
	g.mu.Lock()
	if g.stalls == nil {
		g.stalls = map[string]int{}
	}
	if winner != "" {
		delete(g.stalls, winner)
	}
	for _, p := range stalled {
		if p == nil {
			continue
		}
		name := p.Name()
		g.stalls[name]++
		if g.stalls[name] >= 3 {
			g.stalls[name] = 0
			if g.dialProbeAt == nil {
				g.dialProbeAt = map[string]time.Time{}
			}
			if now.Sub(g.dialProbeAt[name]) >= openBoxDialProbeMinSpacing {
				g.dialProbeAt[name] = now
				toProbe = append(toProbe, p)
			}
		}
	}
	g.mu.Unlock()
	for _, p := range toProbe {
		g.triggerCriticalProbe(p)
	}
}

func (g *OpenBoxGroup) candidatesLocked(udp bool, tried map[string]bool, touch, mutate bool, now time.Time, window time.Duration, businessExcluded func(C.Proxy) bool) ([]C.Proxy, []C.Proxy, []C.Proxy, bool, C.Proxy, map[string]OB.ProbeResult) {
	proxies := g.GetProxies(touch)
	snapshots := OB.SnapshotCandidates(proxies, g.testUrl, g.expectedStatus)
	probeResults := make(map[string]OB.ProbeResult, len(proxies))
	knownFull, knownUntried := []C.Proxy{}, []C.Proxy{}
	unknownFull, unknownUntried := []C.Proxy{}, []C.Proxy{}
	cooledFull, cooledUntried := []C.Proxy{}, []C.Proxy{}
	emergencyFull, emergencyUntried := []C.Proxy{}, []C.Proxy{}
	for i, p := range proxies {
		if udp && !p.SupportUDP() {
			continue
		}
		name := p.Name()
		snap := snapshots[i]
		probeResults[name] = snap.Result
		isTried := tried[name]
		emergencyFull = append(emergencyFull, p)
		if !isTried {
			emergencyUntried = append(emergencyUntried, p)
		}
		if snap.ConfirmedFail {
			continue
		}
		if g.inDialCooldownWithResultLocked(name, udp, now, mutate, snap.Result, true) {
			cooledFull = append(cooledFull, p)
			if !isTried {
				cooledUntried = append(cooledUntried, p)
			}
			continue
		}
		r := snap.Result
		if probeResultHealthy(r, now, window) {
			knownFull = append(knownFull, p)
			if !isTried {
				knownUntried = append(knownUntried, p)
			}
		} else if r.Time.IsZero() || now.Sub(r.Time) > window {
			unknownFull = append(unknownFull, p)
			if !isTried {
				unknownUntried = append(unknownUntried, p)
			}
		}
	}
	var coldUpgrade C.Proxy
	if g.options.Bandwidth && OB.DownloadWeightEnabled(g.options.Weights) && len(unknownUntried) > 0 {
		maxKnownTier := -1
		for _, p := range knownUntried {
			if businessExcluded != nil && businessExcluded(p) {
				continue
			}
			if tier := OB.Bandwidth.BandwidthTier(p.Name(), now, g.options.Weights); tier > maxKnownTier {
				maxKnownTier = tier
			}
		}
		unknownFullTiers := make([]int, len(unknownFull))
		maxUnknownTier := -1
		for i, p := range unknownFull {
			if businessExcluded != nil && businessExcluded(p) {
				unknownFullTiers[i] = -1
				continue
			}
			tier := OB.Bandwidth.BandwidthTier(p.Name(), now, g.options.Weights)
			unknownFullTiers[i] = tier
			if !tried[p.Name()] && tier > maxUnknownTier {
				maxUnknownTier = tier
			}
		}
		if maxUnknownTier > maxKnownTier {
			coldFull := make([]C.Proxy, 0, len(unknownFull))
			coldUntried := make([]C.Proxy, 0, len(unknownUntried))
			for i, p := range unknownFull {
				if unknownFullTiers[i] == maxUnknownTier {
					coldFull = append(coldFull, p)
					if !tried[p.Name()] {
						coldUntried = append(coldUntried, p)
					}
				}
			}
			if len(coldUntried) > 0 {
				if len(knownUntried) == 0 {
					return coldFull, coldUntried, nil, true, nil, probeResults
				}
				// Never bypass confirmed healthy nodes with unprobed nodes; fast-track
				// a critical probe on the highest-scoring unprobed node instead.
				coldProbes := make(map[string]OB.ProbeQuality, len(coldUntried))
				expected := OB.Condition("", "", g.expectedStatus).Expected
				for _, p := range coldUntried {
					coldProbes[p.Name()] = OB.Bandwidth.MergeQuality(p.Name(), g.testUrl, expected, OB.ProbeQuality{}, now)
				}
				coldScores, _ := OB.Bandwidth.QualityScores(coldProbes, now, g.options.Weights)
				bestScore := -1.0
				for _, p := range coldUntried {
					sc := coldScores[p.Name()]
					if coldUpgrade == nil || sc > bestScore {
						coldUpgrade = p
						bestScore = sc
					}
				}
			}
		}
	}
	if len(knownUntried) > 0 {
		return knownFull, knownUntried, nil, false, coldUpgrade, probeResults
	}
	if len(unknownUntried) > 0 {
		return unknownFull, unknownUntried, nil, false, nil, probeResults
	}
	if len(cooledUntried) > 0 {
		return cooledFull, cooledUntried, nil, false, nil, probeResults
	}
	// Do not fall back to REJECT for a full health-check interval when a non-empty
	// group had a transient all-nodes outage. Retry real members and schedule a fast check.
	if len(emergencyUntried) > 0 {
		return emergencyFull, emergencyUntried, emergencyUntried, false, nil, probeResults
	}
	return nil, nil, nil, false, nil, probeResults
}

func (g *OpenBoxGroup) orderBusinessCandidatesLocked(ps []C.Proxy, now time.Time, window time.Duration) []C.Proxy {
	return g.orderBusinessCandidatesWithResultsLocked(ps, nil, now, window)
}

func (g *OpenBoxGroup) orderBusinessCandidatesWithResultsLocked(ps []C.Proxy, probeResults map[string]OB.ProbeResult, now time.Time, window time.Duration) []C.Proxy {
	ordered := append([]C.Proxy(nil), ps...)
	if len(ordered) < 2 {
		return ordered
	}
	delays := make(map[string]uint16, len(ordered))
	for _, p := range ordered {
		name := p.Name()
		var r OB.ProbeResult
		if probeResults != nil {
			var ok bool
			r, ok = probeResults[name]
			if !ok {
				r = OB.Result(OB.Condition(name, g.testUrl, g.expectedStatus))
			}
		} else {
			r = OB.Result(OB.Condition(name, g.testUrl, g.expectedStatus))
		}
		if probeResultHealthy(r, now, window) {
			delays[name] = r.Delay
		}
	}
	slices.SortStableFunc(ordered, func(a, b C.Proxy) int {
		da, db := delays[a.Name()], delays[b.Name()]
		if da == db {
			return 0
		}
		if da == 0 {
			return 1
		}
		if db == 0 {
			return -1
		}
		if da < db {
			return -1
		}
		return 1
	})
	return ordered
}

func (g *OpenBoxGroup) businessScoreContextLocked(ps []C.Proxy, probes map[string]OB.ProbeQuality, scores map[string]float64, now time.Time, window time.Duration) businessScoreContext {
	if !g.options.Bandwidth {
		return businessScoreContext{}
	}
	if probes == nil {
		probes = g.collectProbesLocked(ps, now, window)
	}
	if scores == nil && len(probes) > 0 {
		if measuredScores, ok := OB.Bandwidth.QualityScores(probes, now, g.options.Weights); ok {
			scores = measuredScores
		}
	}
	fallback := OB.Bandwidth.AllQualityScores(probes, now, g.options.Weights)
	var downloadFail map[string]bool
	for _, p := range ps {
		if OB.Bandwidth.IsDownloadFailed(p.Name(), now, g.options.Weights) {
			if downloadFail == nil {
				downloadFail = make(map[string]bool)
			}
			downloadFail[p.Name()] = true
		}
	}
	return businessScoreContext{scores: scores, fallback: fallback, downloadFail: downloadFail}
}

func (g *OpenBoxGroup) collectProbesLocked(ps []C.Proxy, now time.Time, window time.Duration) map[string]OB.ProbeQuality {
	if len(ps) == 0 {
		return map[string]OB.ProbeQuality{}
	}
	tags := make([]string, len(ps))
	for i, p := range ps {
		tags[i] = p.Name()
	}
	expected := OB.Condition("", "", g.expectedStatus).Expected
	probes := OB.SnapshotHealthyQualities(tags, g.testUrl, expected, now, window)
	for name, probe := range probes {
		probes[name] = OB.Bandwidth.MergeQuality(name, g.testUrl, expected, probe, now)
	}
	return probes
}

func (g *OpenBoxGroup) collectSelectionProbesLocked(ps []C.Proxy, now time.Time, window time.Duration, coldUnknown bool) map[string]OB.ProbeQuality {
	probes := g.collectProbesLocked(ps, now, window)
	if len(probes) == 0 && (coldUnknown || (g.options.Bandwidth && OB.DownloadWeightEnabled(g.options.Weights))) {
		expected := OB.Condition("", "", g.expectedStatus).Expected
		for _, p := range ps {
			name := p.Name()
			probes[name] = OB.Bandwidth.MergeQuality(name, g.testUrl, expected, OB.ProbeQuality{}, now)
		}
	}
	return probes
}

func (g *OpenBoxGroup) baselineLocked(fullPs, ps []C.Proxy, tried map[string]bool, udp bool, now time.Time, window time.Duration, applyHold, commitCurrent, coldUnknown bool, probeResults map[string]OB.ProbeResult) (C.Proxy, map[string]float64, map[string]OB.ProbeQuality) {
	current := g.currentTCP
	since := g.sinceTCP
	if udp {
		current = g.currentUDP
		since = g.sinceUDP
	}
	resultOf := func(p C.Proxy) OB.ProbeResult {
		if probeResults != nil {
			if r, ok := probeResults[p.Name()]; ok {
				return r
			}
		}
		return OB.Result(OB.Condition(p.Name(), g.testUrl, g.expectedStatus))
	}
	best := ps[0]
	bestRawDelay := resultOf(best).Delay
	for _, p := range ps[1:] {
		if d := resultOf(p).Delay; d > 0 && (bestRawDelay == 0 || d < bestRawDelay) {
			best = p
			bestRawDelay = d
		}
	}
	var fullProbes map[string]OB.ProbeQuality
	var scores map[string]float64
	var scored bool
	if g.options.Bandwidth {
		fullProbes = g.collectSelectionProbesLocked(fullPs, now, window, coldUnknown)
		scores, scored = OB.Bandwidth.QualityScoresForUntried(fullProbes, tried, now, g.options.Weights)
	}
	if scored {
		bestScore := -1.0
		bestDelay := math.Inf(1)
		for _, p := range ps {
			if score, ok := scores[p.Name()]; ok {
				delay := fullProbes[p.Name()].Delay
				if delay <= 0 {
					delay = float64(resultOf(p).Delay)
				}
				if delay <= 0 {
					delay = math.Inf(1)
				}
				if score > bestScore || (score == bestScore && delay < bestDelay) {
					bestScore = score
					bestDelay = delay
					best = p
				}
			}
		}
	}
	if applyHold {
		for _, p := range ps {
			if p == current && probeResultHealthy(resultOf(p), now, window) {
				if scored {
					bestScore := scores[best.Name()]
					minGain := 3.0
					if !since.IsZero() && now.Sub(since) < time.Minute {
						minGain = 15.0
					}
					if score, ok := scores[p.Name()]; ok && (score == bestScore || bestScore-score < minGain) {
						best = p
					}
				} else {
					a := resultOf(p).Delay
					b := resultOf(best).Delay
					if uint32(a) <= uint32(b)+uint32(g.tolerance) {
						best = p
					}
				}
			}
		}
		if commitCurrent && (best != current || (scored && since.IsZero())) {
			nextSince := time.Time{}
			if scored && probeResultHealthy(resultOf(best), now, window) {
				nextSince = now
			}
			if udp {
				g.currentUDP, g.sinceUDP = best, nextSince
			} else {
				g.currentTCP, g.sinceTCP = best, nextSince
			}
		}
	}
	return best, scores, fullProbes
}

func (g *OpenBoxGroup) pick(m *C.Metadata, tried map[string]bool, reserve bool) (C.Proxy, businessTarget, businessChoice, uint64) {
	chosen, _, key, choice, lease := g.pickInternal(m, tried, reserve, reserve, reserve)
	return chosen, key, choice, lease
}

func (g *OpenBoxGroup) pickWithOptions(m *C.Metadata, tried map[string]bool, reserve, touch bool) (C.Proxy, string, businessTarget, businessChoice, uint64) {
	return g.pickInternal(m, tried, reserve, touch, reserve)
}

func (g *OpenBoxGroup) pickInternal(m *C.Metadata, tried map[string]bool, reserve, touch, commit bool) (C.Proxy, string, businessTarget, businessChoice, uint64) {
	var emergencyToProbe C.Proxy
	var coldToProbe C.Proxy
	mutate := reserve || commit
	g.mu.Lock()
	udp := m != nil && m.NetWork == C.UDP
	key, observe := businessDestination(m)
	observe = observe && g.business != nil && !udp
	chooseBusiness := observe && reserve && len(tried) == 0
	hedgeBusiness := observe && reserve && g.balance && len(tried) > 0
	current := g.currentTCP
	if udp {
		current = g.currentUDP
	}
	now := time.Now()
	window := g.freshWindow()
	holdCurrent := !g.balance && current != nil && (!udp || current.SupportUDP()) && !tried[current.Name()] &&
		!g.inDialCooldownLocked(current.Name(), udp, now, mutate) &&
		OB.HoldCurrent(OB.Condition(current.Name(), g.testUrl, g.expectedStatus))
	if holdCurrent && !chooseBusiness {
		if !(reserve && observe && len(tried) > 0 && g.business.excluded(key, current, now)) {
			g.mu.Unlock()
			return current, current.Name(), key, businessOriginal, 0
		}
		holdCurrent = false
	}
	var businessExcluded func(C.Proxy) bool
	if reserve && observe && (g.balance || len(tried) > 0) {
		businessExcluded = func(p C.Proxy) bool {
			return g.business.excluded(key, p, now) && !(chooseBusiness && g.business.recoveryDue(key, p, now))
		}
	}
	fullPs, ps, emergency, coldUnknown, coldUpgrade, probeResults := g.candidatesLocked(udp, tried, touch, mutate, now, window, businessExcluded)
	if len(emergency) > 0 && reserve {
		if g.dialProbeAt == nil {
			g.dialProbeAt = map[string]time.Time{}
		}
		for _, candidate := range emergency {
			if now.Sub(g.dialProbeAt[candidate.Name()]) >= openBoxDialProbeMinSpacing {
				g.dialProbeAt[candidate.Name()] = now
				emergencyToProbe = candidate
				break
			}
		}
	}
	if holdCurrent {
		if !slices.Contains(ps, current) {
			ps = append([]C.Proxy{current}, ps...)
		}
		scoreCtx := g.businessScoreContextLocked(ps, nil, nil, now, window)
		chosen, choice, lease := g.business.chooseAttemptWithScores(key, current, g.orderBusinessCandidatesWithResultsLocked(ps, probeResults, now, window), scoreCtx, now)
		g.mu.Unlock()
		if emergencyToProbe != nil {
			g.triggerCriticalProbe(emergencyToProbe)
		}
		return chosen, current.Name(), key, choice, lease
	}
	if len(ps) == 0 {
		g.mu.Unlock()
		return g.EmptyFallback(), "", businessTarget{}, businessOriginal, 0
	}
	targetFiltered := false
	if reserve && observe && (g.balance || len(tried) > 0) {
		// A target failure is an eligibility decision, before the shared
		// occupancy tier (or URLTest fallback backup) is chosen. Keep
		// recoveryDue candidates eligible so bounded real-flow recovery can
		// rehabilitate previously failed targets.
		eligibleFull := make([]C.Proxy, 0, len(fullPs))
		eligibleUntried := make([]C.Proxy, 0, len(ps))
		for _, p := range fullPs {
			if !g.business.excluded(key, p, now) || (chooseBusiness && g.business.recoveryDue(key, p, now)) {
				eligibleFull = append(eligibleFull, p)
				if !tried[p.Name()] {
					eligibleUntried = append(eligibleUntried, p)
				}
			}
		}
		if len(eligibleUntried) > 0 {
			if len(eligibleFull) < len(fullPs) {
				targetFiltered = true
			}
			fullPs = eligibleFull
			ps = eligibleUntried
		}
	}
	var chosen C.Proxy
	var baselineName string
	choice := businessOriginal
	lease := uint64(0)
	if g.balance && reserve {
		offset := g.cursor % len(ps)
		if offset > 0 {
			rotated := make([]C.Proxy, len(ps))
			copy(rotated, ps[offset:])
			copy(rotated[len(ps)-offset:], ps[:offset])
			ps = rotated
		}
		g.cursor++
		tags := make([]string, len(ps))
		weights := make(map[string]float64, len(ps))
		freshDelays := make([]uint16, len(ps))
		minDelay := uint16(0)
		allFreshDelay := true
		for idx, p := range ps {
			name := p.Name()
			tags[idx] = name
			weights[name] = 1
			if r := probeResults[name]; probeResultHealthy(r, now, window) {
				freshDelays[idx] = r.Delay
				if minDelay == 0 || r.Delay < minDelay {
					minDelay = r.Delay
				}
			} else {
				allFreshDelay = false
			}
		}
		var fullProbes map[string]OB.ProbeQuality
		var balanceScores map[string]float64
		usedBandwidthWeights := false
		if g.options.Bandwidth {
			fullProbes = g.collectSelectionProbesLocked(fullPs, now, window, coldUnknown)
			if measuredScores, measuredWeights, ok := OB.Bandwidth.LoadBalanceWeightsForUntried(fullProbes, tried, now, g.options.Weights); ok && len(measuredWeights) > 0 {
				balanceScores = measuredScores
				weights = measuredWeights
				usedBandwidthWeights = true
			}
		}
		// Match sing-box non-bandwidth load balance: keep load first (weights < 2),
		// while giving a gentle preference to the low-latency window (20ms or 20%).
		if !usedBandwidthWeights && allFreshDelay && minDelay > 0 {
			cutoff := uint32(minDelay) + max(uint32(20), uint32(minDelay)/5)
			for idx, d := range freshDelays {
				if uint32(d) <= cutoff {
					weights[tags[idx]] = 1.2
				}
			}
		}
		var prefer func(int, []int) int
		if chooseBusiness || hedgeBusiness {
			var scoreCtx businessScoreContext
			origWeights := weights
			qualifiedBaseline := -1
			allQualifiedNeedEscape := false
			if usedBandwidthWeights {
				scoreCtx = g.businessScoreContextLocked(ps, fullProbes, balanceScores, now, window)
				allQualifiedNeedEscape = true
				for idx, p := range ps {
					if weights[tags[idx]] > 0 {
						if qualifiedBaseline < 0 || weights[tags[idx]] > weights[tags[qualifiedBaseline]] {
							qualifiedBaseline = idx
						}
						if !g.business.needsEscapeOrSeverelySlow(key, p, now) {
							allQualifiedNeedEscape = false
						}
					}
				}
				if allQualifiedNeedEscape {
					escapeWeights := make(map[string]float64, len(ps))
					for k, v := range weights {
						escapeWeights[k] = v
					}
					tiers := make([]int, len(ps))
					bestFallbackTier := -1
					for idx, p := range ps {
						if escapeWeights[tags[idx]] > 0 {
							tiers[idx] = -1
							continue
						}
						tier := OB.Bandwidth.BandwidthTier(tags[idx], now, g.options.Weights)
						tiers[idx] = tier
						if !g.business.needsEscapeOrSeverelySlow(key, p, now) && tier > bestFallbackTier {
							bestFallbackTier = tier
						}
					}
					for idx := range ps {
						if escapeWeights[tags[idx]] > 0 {
							continue
						}
						if bestFallbackTier >= 0 && tiers[idx] < bestFallbackTier {
							continue
						}
						escapeWeights[tags[idx]] = OB.LoadBalanceWeightForScore(scoreCtx.fallback[tags[idx]])
					}
					weights = escapeWeights
				}
			}
			prefer = func(index int, eligible []int) int {
				logicalIdx := index
				logicalBaseline := ps[index]
				if allQualifiedNeedEscape && qualifiedBaseline >= 0 && origWeights[tags[index]] <= 0 {
					logicalIdx = qualifiedBaseline
					logicalBaseline = ps[qualifiedBaseline]
				}
				baselineName = logicalBaseline.Name()
				if freshDelays[logicalIdx] == 0 {
					return index
				}
				candidates := make([]C.Proxy, 0, len(eligible))
				for _, i := range eligible {
					if freshDelays[i] > 0 {
						candidates = append(candidates, ps[i])
					}
				}
				orderedCandidates := g.orderBusinessCandidatesWithResultsLocked(candidates, probeResults, now, window)
				var winner C.Proxy
				winner, choice, lease = g.business.chooseAttemptForBalanceWithScores(key, logicalBaseline, orderedCandidates, scoreCtx, now, hedgeBusiness)
				for _, i := range eligible {
					if ps[i] == winner {
						return i
					}
				}
				if lease != 0 {
					g.business.finishAttempt(key, winner, lease)
					choice, lease = businessOriginal, 0
				}
				return index
			}
		}
		i := OB.Bandwidth.PickWithPreference(tags, weights, g.Name(), prefer)
		if i >= 0 {
			chosen = ps[i]
		} else {
			chosen = ps[0]
		}
		if baselineName == "" {
			baselineName = chosen.Name()
		}
	} else {
		applyHold := !g.balance && len(tried) == 0 && !targetFiltered
		commitCurrent := commit && applyHold
		baseline, baselineScores, baselineProbes := g.baselineLocked(fullPs, ps, tried, udp, now, window, applyHold, commitCurrent, coldUnknown, probeResults)
		baselineName = baseline.Name()
		chosen = baseline
		if chooseBusiness {
			scoreCtx := g.businessScoreContextLocked(ps, baselineProbes, baselineScores, now, window)
			chosen, choice, lease = g.business.chooseAttemptWithScores(key, baseline, g.orderBusinessCandidatesWithResultsLocked(ps, probeResults, now, window), scoreCtx, now)
		}
	}
	var coldCandidate C.Proxy
	if mutate {
		if coldUpgrade != nil && coldUpgrade != g.EmptyFallback() {
			coldCandidate = coldUpgrade
		} else if coldUnknown && reserve && chosen != nil && chosen != g.EmptyFallback() {
			coldCandidate = chosen
		}
	}
	if coldCandidate != nil {
		if g.dialProbeAt == nil {
			g.dialProbeAt = map[string]time.Time{}
		}
		if now.Sub(g.dialProbeAt[coldCandidate.Name()]) >= openBoxDialProbeMinSpacing {
			g.dialProbeAt[coldCandidate.Name()] = now
			coldToProbe = coldCandidate
		}
	}
	g.mu.Unlock()
	if emergencyToProbe != nil {
		g.triggerCriticalProbe(emergencyToProbe)
	}
	if coldToProbe != nil && coldToProbe != emergencyToProbe {
		g.triggerCriticalProbeWithForce(coldToProbe, false)
	}
	return chosen, baselineName, key, choice, lease
}

// Retire the dialing timer once DialContext returns so long-lived or lazily
// handshaking connections are never cancelled by the per-attempt dial budget.
type dialAttemptContext struct {
	context.Context
	access          sync.Mutex
	deadline        time.Time
	active, expired bool
}

func (c *dialAttemptContext) Deadline() (time.Time, bool) {
	c.access.Lock()
	active := c.active
	deadline := c.deadline
	c.access.Unlock()
	if active {
		return deadline, true
	}
	return c.Context.Deadline()
}

func (c *dialAttemptContext) Err() error {
	c.access.Lock()
	expired := c.expired
	c.access.Unlock()
	if expired {
		return context.DeadlineExceeded
	}
	return c.Context.Err()
}

type dialAttemptConn struct {
	C.Conn
	once   sync.Once
	cancel context.CancelFunc
}

func (c *dialAttemptConn) Upstream() any           { return c.Conn }
func (c *dialAttemptConn) ReaderReplaceable() bool { return true }
func (c *dialAttemptConn) WriterReplaceable() bool { return true }
func (c *dialAttemptConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.cancel)
	return err
}

func dialAttempt(parent context.Context, timeout time.Duration, proxy C.Proxy, m *C.Metadata) (C.Conn, error) {
	base, cancel := context.WithCancel(parent)
	ctx := &dialAttemptContext{Context: base, deadline: time.Now().Add(timeout), active: true}
	timer := time.AfterFunc(timeout, func() {
		ctx.access.Lock()
		expire := ctx.active
		if expire {
			ctx.active = false
			ctx.expired = true
		}
		ctx.access.Unlock()
		if expire {
			cancel()
		}
	})
	conn, err := proxy.DialContext(ctx, m)
	ctx.access.Lock()
	ctx.active = false
	expired := ctx.expired
	timer.Stop()
	ctx.access.Unlock()
	if err == nil && !expired && parent.Err() == nil {
		return &dialAttemptConn{Conn: conn, cancel: cancel}, nil
	}
	if conn != nil {
		_ = conn.Close()
	}
	cancel()
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	if expired {
		return nil, context.DeadlineExceeded
	}
	return nil, err
}

type releaseConn struct {
	net.Conn
	once    sync.Once
	release func()
}

func (c *releaseConn) Close() error            { c.once.Do(c.release); return c.Conn.Close() }
func (c *releaseConn) Upstream() any           { return c.Conn }
func (c *releaseConn) ReaderReplaceable() bool { return true }
func (c *releaseConn) WriterReplaceable() bool { return true }

type groupConn struct {
	C.Conn
	stream N.ExtendedConn
}

// Explicitly select the observing stream over the embedded original stream.
// Unwrapping delegates to c.stream so N.UnwrapReader/N.UnwrapWriter stops at
// businessConn while first-byte observation is pending and otherwise unwraps
// through releaseConn/dialAttemptConn to the underlying syscall.Conn for
// zero-copy/splice. Close always runs on groupConn -> c.stream -> releaseConn,
// preserving occupancy release semantics.
func (c *groupConn) Read(b []byte) (int, error)      { return c.stream.Read(b) }
func (c *groupConn) Write(b []byte) (int, error)     { return c.stream.Write(b) }
func (c *groupConn) Close() error                    { return c.stream.Close() }
func (c *groupConn) ReadBuffer(b *buf.Buffer) error  { return c.stream.ReadBuffer(b) }
func (c *groupConn) WriteBuffer(b *buf.Buffer) error { return c.stream.WriteBuffer(b) }
func (c *groupConn) ReaderReplaceable() bool         { return c.stream != nil }
func (c *groupConn) WriterReplaceable() bool         { return c.stream != nil }
func (c *groupConn) Upstream() any                   { return c.stream }

type groupPacket struct {
	C.PacketConn
	once    sync.Once
	release func()
}

func (c *groupPacket) Close() error { c.once.Do(c.release); return c.PacketConn.Close() }

func (g *OpenBoxGroup) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if g.balance {
		return g.dialBalance(ctx, m)
	}
	deadline := time.Now().Add(openBoxDialTimeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	proxies := g.GetProxies(false)
	maxAttempts := min(len(proxies), openBoxURLTestMaxAttempts)
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	tried := map[string]bool{}
	var last error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if last != nil {
				return nil, last
			}
			return nil, context.DeadlineExceeded
		}
		p, baselineName, key, choice, lease := g.pickWithOptions(m, tried, true, true)
		if p == g.EmptyFallback() {
			break
		}
		tried[p.Name()] = true
		budget := remaining
		if attempt < maxAttempts-1 && len(proxies) > len(tried) {
			budget = remaining / 2
			capBudget := 4 * time.Second
			if OB.HoldCurrent(OB.Condition(p.Name(), g.testUrl, g.expectedStatus)) {
				capBudget = 2 * time.Second
			}
			if budget > capBudget {
				budget = capBudget
			}
		}
		if budget <= 0 {
			budget = remaining
		}
		started := time.Now()
		conn, err := dialAttempt(ctx, budget, p, m)
		if err != nil {
			last = err
			if ctx.Err() != nil {
				if _, valid := businessDestination(m); g.business != nil && valid {
					g.business.finishAttempt(key, p, lease)
				}
				return nil, ctx.Err()
			}
			g.recordDialFailure(p, false)
			if _, valid := businessDestination(m); g.business != nil && valid {
				if budget >= time.Second && businessDialFailure(err) {
					g.business.record(key, p, time.Now(), 0)
				}
				g.business.finishAttempt(key, p, lease)
			}
			continue
		}
		var stream net.Conn = conn
		if g.business != nil {
			if _, ok := businessDestination(m); ok {
				chosenProxy := p
				stream = g.business.wrapConnWithFailure(ctx, stream, key, chosenProxy, choice, baselineName, started, lease, func() {
					g.recordDialFailure(chosenProxy, false)
				})
			}
		}
		conn.AppendToChains(g)
		return &groupConn{Conn: conn, stream: N.NewExtendedConn(stream)}, nil
	}
	if last != nil {
		return nil, last
	}
	return g.EmptyFallback().DialContext(ctx, m)
}

type openBoxBalanceResult struct {
	conn         C.Conn
	proxy        C.Proxy
	baselineName string
	key          businessTarget
	choice       businessChoice
	lease        uint64
	started      time.Time
	observe      bool
	release      func()
	err          error
}

type openBoxPendingAttempt struct {
	proxy   C.Proxy
	cancel  context.CancelFunc
	started time.Time
}

func (g *OpenBoxGroup) dialBalance(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	deadline := time.Now().Add(openBoxDialTimeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	results := make(chan openBoxBalanceResult, openBoxBalanceParallel)
	pending := make(map[string]openBoxPendingAttempt)
	tried := map[string]bool{}
	defer func() {
		for _, item := range pending {
			item.cancel()
		}
		if count := len(pending); count > 0 {
			go func() {
				for range count {
					r := <-results
					if r.err == nil {
						_ = r.conn.Close()
						r.release()
						if r.observe {
							g.business.finishAttempt(r.key, r.proxy, r.lease)
						}
					}
				}
			}()
		}
	}()

	start := func() bool {
		if ctx.Err() != nil || time.Until(deadline) <= 0 || len(pending) >= openBoxBalanceParallel {
			return false
		}
		p, baselineName, key, choice, lease := g.pickWithOptions(m, tried, true, true)
		if p == g.EmptyFallback() || tried[p.Name()] {
			return false
		}
		tried[p.Name()] = true
		_, validDst := businessDestination(m)
		observe := g.business != nil && validDst && (m == nil || m.NetWork != C.UDP)
		attemptCtx, cancel := context.WithCancel(ctx)
		var releaseOnce sync.Once
		release := func() {
			releaseOnce.Do(func() {
				OB.Bandwidth.Release(p.Name(), []string{g.Name()})
			})
		}
		started := time.Now()
		pending[p.Name()] = openBoxPendingAttempt{proxy: p, cancel: cancel, started: started}
		budget := min(openBoxDialAttemptTimeout, time.Until(deadline))
		go func() {
			conn, err := dialAttempt(attemptCtx, budget, p, m)
			if err != nil {
				callerTimeout := budget < openBoxDialAttemptTimeout && errors.Is(err, context.DeadlineExceeded)
				failed := attemptCtx.Err() == nil && ctx.Err() == nil && !callerTimeout && time.Now().Before(deadline)
				if failed {
					g.recordDialFailure(p, false)
					if observe && budget >= time.Second && businessDialFailure(err) {
						g.business.record(key, p, time.Now(), 0)
					}
				}
				if observe {
					g.business.finishAttempt(key, p, lease)
				}
				release()
				cancel()
			}
			results <- openBoxBalanceResult{
				conn:         conn,
				proxy:        p,
				baselineName: baselineName,
				key:          key,
				choice:       choice,
				lease:        lease,
				started:      started,
				observe:      observe,
				release:      func() { cancel(); release() },
				err:          err,
			}
		}()
		return true
	}

	stagger := time.NewTicker(openBoxBalanceHedgeStagger)
	defer stagger.Stop()
	timer := time.NewTimer(max(time.Until(deadline), 0))
	defer timer.Stop()
	var last error
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(pending) == 0 && !start() {
			if last != nil {
				return nil, last
			}
			return g.EmptyFallback().DialContext(ctx, m)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			if last != nil {
				return nil, last
			}
			return nil, context.DeadlineExceeded
		case <-stagger.C:
			if len(pending) < openBoxBalanceParallel {
				start()
			}
		case r := <-results:
			delete(pending, r.proxy.Name())
			if r.err == nil {
				var stalled []C.Proxy
				if ctx.Err() == nil && len(pending) > 0 {
					now := time.Now()
					for _, item := range pending {
						if now.Sub(item.started) >= openBoxBalanceHedgeStagger {
							stalled = append(stalled, item.proxy)
						}
					}
				}
				g.recordHedgeOutcome(r.proxy.Name(), stalled)
				var stream net.Conn = r.conn
				if r.observe {
					chosenProxy := r.proxy
					stream = g.business.wrapConnWithFailure(ctx, stream, r.key, chosenProxy, r.choice, r.baselineName, r.started, r.lease, func() {
						g.recordDialFailure(chosenProxy, false)
					})
				}
				stream = &releaseConn{Conn: stream, release: r.release}
				r.conn.AppendToChains(g)
				return &groupConn{Conn: r.conn, stream: N.NewExtendedConn(stream)}, nil
			}
			last = r.err
			start()
		}
	}
}

func (g *OpenBoxGroup) ListenPacketContext(ctx context.Context, m *C.Metadata) (C.PacketConn, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	proxies := g.GetProxies(false)
	maxAttempts := min(len(proxies), openBoxURLTestMaxAttempts)
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	tried := map[string]bool{}
	var last error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		p, _, _, _, _ := g.pickWithOptions(m, tried, true, true)
		if p == g.EmptyFallback() {
			break
		}
		tried[p.Name()] = true
		pc, err := p.ListenPacketContext(ctx, m)
		if err != nil {
			last = err
			if g.balance {
				OB.Bandwidth.Release(p.Name(), []string{g.Name()})
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			g.recordDialFailure(p, true)
			continue
		}
		pc.AppendToChains(g)
		if g.balance {
			return &groupPacket{PacketConn: pc, release: func() { OB.Bandwidth.Release(p.Name(), []string{g.Name()}) }}, nil
		}
		return pc, nil
	}
	if last != nil {
		return nil, last
	}
	return g.EmptyFallback().ListenPacketContext(ctx, m)
}

func (g *OpenBoxGroup) Unwrap(m *C.Metadata, touch bool) C.Proxy {
	p, _, _, _, _ := g.pickInternal(m, nil, false, touch, false)
	return p
}
func (g *OpenBoxGroup) Now() string { return g.Unwrap(nil, false).Name() }

// Reselect commits the current best selection for URLTest groups while
// preserving the 60-second anti-oscillation hold and tolerance.
func (g *OpenBoxGroup) Reselect() {
	if g.balance {
		return
	}
	_, _, _, _, _ = g.pickInternal(nil, nil, false, false, true)
}

// ReselectBandwidth re-evaluates selection while preserving the 60-second
// anti-oscillation hold (matching sing-box URLTestGroup.selectBandwidth).
func (g *OpenBoxGroup) ReselectBandwidth() {
	if !g.options.Bandwidth || g.balance {
		return
	}
	g.Reselect()
}

// AccelerateBandwidthProbes fast-tracks initial health probes for members that
// hold a fresh valid bandwidth sample but have not completed their first probe
// yet, using a small bounded worker pool and active-group priority.
func (g *OpenBoxGroup) AccelerateBandwidthProbes() {
	if !g.options.Bandwidth || g.testUrl == "" || !OB.DownloadWeightEnabled(g.options.Weights) {
		return
	}
	if !g.accelRunning.CompareAndSwap(false, true) {
		return
	}
	now := time.Now()
	type accelItem struct {
		proxy C.Proxy
		score float64
	}
	var targets []accelItem
	for _, p := range g.GetProxies(false) {
		if p == nil {
			continue
		}
		cond := OB.Condition(p.Name(), g.testUrl, g.expectedStatus)
		if !OB.Bandwidth.HasFreshSample(p.Name(), now) || !OB.ConfirmedFailure(p, cond).IsZero() {
			continue
		}
		if r := OB.Result(cond); !r.Time.IsZero() {
			continue
		}
		targets = append(targets, accelItem{proxy: p, score: OB.Bandwidth.DownloadScore(p.Name(), now)})
	}
	if len(targets) == 0 {
		g.accelRunning.Store(false)
		return
	}
	slices.SortStableFunc(targets, func(a, b accelItem) int {
		if a.score > b.score {
			return -1
		}
		if a.score < b.score {
			return 1
		}
		return 0
	})
	if len(targets) > openBoxColdAccelMaxNodes {
		targets = targets[:openBoxColdAccelMaxNodes]
	}
	testURL, expected, interval, owner := g.testUrl, g.expectedStatus, g.interval, g.Name()
	probeTimeout := g.probeTimeout
	if probeTimeout <= 0 {
		probeTimeout = OB.DefaultProbeTimeout()
	}
	go func() {
		defer g.accelRunning.Store(false)
		var ranges utils.IntRanges[uint16]
		if expected != "" {
			ranges, _ = utils.NewUnsignedRanges[uint16](expected)
		}
		work := make(chan C.Proxy, len(targets))
		for _, item := range targets {
			work <- item.proxy
		}
		close(work)
		workers := min(openBoxColdAccelWorkers, len(targets))
		var wg sync.WaitGroup
		var firstReselect sync.Once
		var mu sync.Mutex
		succeeded := false
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for p := range work {
					cond := OB.Condition(p.Name(), testURL, expected)
					if !OB.Result(cond).Time.IsZero() {
						continue
					}
					probeCtx := OB.WithProbeOptions(context.Background(), OB.ProbeOptions{
						Interval:    interval,
						Timeout:     probeTimeout,
						Force:       false,
						Priority:    "background",
						Owner:       owner,
						ActiveGroup: true,
					})
					if delay, err := p.URLTest(probeCtx, testURL, ranges); err == nil && delay > 0 {
						mu.Lock()
						succeeded = true
						mu.Unlock()
						firstReselect.Do(g.ReselectBandwidth)
					}
				}
			}()
		}
		wg.Wait()
		mu.Lock()
		ok := succeeded
		mu.Unlock()
		if ok {
			g.ReselectBandwidth()
		}
	}()
}

// Prove that this group's new connections can avoid the failed leaf.
func (g *OpenBoxGroup) FailedConnection(leaf string, udp bool, now time.Time) (C.Proxy, C.Proxy, OB.ProbeCondition, time.Duration) {
	var failed, replacement C.Proxy
	maxAge := g.freshWindow()
	for _, member := range g.GetProxies(false) {
		if _, nested := member.Adapter().(ProxyGroup); nested {
			// Skip nested groups as replacement proof, but do not abort closing
			// confirmed-failed direct leaf connections in the same group.
			continue
		}
		if member.Name() == leaf {
			condition := OB.Condition(leaf, g.testUrl, g.expectedStatus)
			if !OB.ConfirmedFailure(member, condition).IsZero() {
				failed = member
			}
		} else if (!udp || member.SupportUDP()) &&
			OB.ProbeHealthy(member, OB.Condition(member.Name(), g.testUrl, g.expectedStatus), now, maxAge) {
			replacement = member
		}
	}
	return failed, replacement, OB.Condition(leaf, g.testUrl, g.expectedStatus), maxAge
}
func (g *OpenBoxGroup) Set(string) error {
	return errors.New("automatic Open-Box group cannot be pinned")
}
func (g *OpenBoxGroup) ForceSet(string) {}
func (g *OpenBoxGroup) SupportUDP() bool {
	if g.disableUDP {
		return false
	}
	for _, p := range g.GetProxies(false) {
		if p.SupportUDP() {
			return true
		}
	}
	return false
}
func (g *OpenBoxGroup) IsL3Protocol(m *C.Metadata) bool { return g.Unwrap(m, false).IsL3Protocol(m) }
func collectMihomoBandwidthMembers(proxies []C.Proxy, visited map[string]bool, out []string) []string {
	for _, p := range proxies {
		if p == nil {
			continue
		}
		name := p.Name()
		if name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
		if name == "" || visited[name] {
			continue
		}
		visited[name] = true
		if pg, ok := p.Adapter().(interface{ GetProxies(bool) []C.Proxy }); ok {
			out = collectMihomoBandwidthMembers(pg.GetProxies(false), visited, out)
		}
	}
	return out
}

func (g *OpenBoxGroup) BandwidthMembers() []string {
	if !g.options.Bandwidth {
		return nil
	}
	return collectMihomoBandwidthMembers(g.GetProxies(false), map[string]bool{g.Name(): true}, nil)
}

func (g *OpenBoxGroup) bandwidthHealthyVisited(tag string, visited map[string]bool) bool {
	now := time.Now()
	window := g.freshWindow()
	var walk func(proxies []C.Proxy) bool
	walk = func(proxies []C.Proxy) bool {
		for _, p := range proxies {
			if p == nil {
				continue
			}
			if p.Name() == tag && g.healthyWithWindow(p, now, window) {
				return true
			}
			name := p.Name()
			if name == "" || visited[name] {
				continue
			}
			visited[name] = true
			if subOB, ok := p.Adapter().(*OpenBoxGroup); ok {
				if subOB.bandwidthHealthyVisited(tag, visited) {
					return true
				}
				continue
			}
			if subBW, ok := p.Adapter().(interface{ BandwidthHealthy(string) bool }); ok {
				if subBW.BandwidthHealthy(tag) {
					return true
				}
				continue
			}
			if pg, ok := p.Adapter().(interface{ GetProxies(bool) []C.Proxy }); ok {
				if walk(pg.GetProxies(false)) {
					return true
				}
			}
		}
		return false
	}
	return walk(g.GetProxies(false))
}

func (g *OpenBoxGroup) BandwidthHealthy(tag string) bool {
	return g.bandwidthHealthyVisited(tag, map[string]bool{g.Name(): true})
}
func (g *OpenBoxGroup) MarshalJSON() ([]byte, error) {
	now := time.Now()
	proxies := g.GetProxies(false)
	window := g.freshWindow()
	all := make([]string, 0, len(proxies))
	healthyProxies := make([]C.Proxy, 0, len(proxies))
	g.mu.Lock()
	for _, p := range proxies {
		all = append(all, p.Name())
		if isBusinessProxy(p) && g.healthyWithWindow(p, now, window) && !g.inDialCooldownLocked(p.Name(), false, now, false) {
			healthyProxies = append(healthyProxies, p)
		}
	}
	g.mu.Unlock()
	body := map[string]any{"type": g.Type().String(), "now": g.Now(), "all": all, "testUrl": g.testUrl, "expectedStatus": g.expectedStatus}
	if g.balance {
		members := make([]map[string]any, 0, len(proxies))
		for _, p := range proxies {
			r := OB.Result(OB.Condition(p.Name(), g.testUrl, g.expectedStatus))
			members = append(members, map[string]any{"name": p.Name(), "tag": p.Name(), "healthy": g.healthyWithWindow(p, now, window), "active": OB.Bandwidth.Active(p.Name(), g.Name()), "delay": r.Delay})
		}
		body["loadBalance"] = members
	}
	if g.business != nil {
		status := g.business.snapshot(now)
		hasBackup := len(healthyProxies) >= 2
		if hasBackup && g.balance && g.options.Bandwidth {
			probes := g.collectProbesLocked(healthyProxies, now, window)
			scores, weights, ok := OB.Bandwidth.LoadBalanceWeightsForUntried(probes, nil, now, g.options.Weights)
			if ok && len(weights) > 0 {
				topScore := -1.0
				for tag, w := range weights {
					if w > 0 {
						if sc, has := scores[tag]; has && sc > topScore {
							topScore = sc
						}
					}
				}
				eligible := 0
				for tag, w := range weights {
					if w > 0 {
						if sc, has := scores[tag]; has && topScore-sc <= businessPeerScoreMargin {
							eligible++
						}
					}
				}
				hasBackup = eligible >= 2
			}
		}
		status.HasBackup = hasBackup
		body["businessPreference"] = status
	}
	return json.Marshal(body)
}
func (g *OpenBoxGroup) URLTest(ctx context.Context, url string, expected utils.IntRanges[uint16]) (map[string]uint16, error) {
	if expected == nil && g.expectedStatus != "" {
		if parsed, err := utils.NewUnsignedRanges[uint16](g.expectedStatus); err == nil {
			expected = parsed
		}
	}
	res, err := g.GroupBase.URLTest(ctx, g.testUrl, expected)
	if err == nil && !g.balance {
		g.Reselect()
	}
	return res, err
}
