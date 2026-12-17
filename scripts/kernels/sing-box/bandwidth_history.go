package urltest

import (
	"maps"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sagernet/sing-box/option"
)

// Measurements are selection hints, never health results. State belongs to one
// kernel history, not a global registry shared by unrelated cores.
type BandwidthSample struct {
	Mbps       float64 `json:"mbps"`
	At         int64   `json:"at"`
	PeriodMs   int64   `json:"periodMs"`
	FailCount  int     `json:"failCount,omitempty"`
	FailWeight float64 `json:"failWeight,omitempty"`
}

func effectiveFailWeight(v BandwidthSample) float64 {
	if v.FailWeight > 0 && !math.IsNaN(v.FailWeight) && !math.IsInf(v.FailWeight, 0) {
		return v.FailWeight
	}
	if v.FailCount > 0 {
		return float64(v.FailCount)
	}
	return 0
}
type ProbeQualityBaseline struct {
	Delay        float64 `json:"delay,omitempty"`
	Jitter       float64 `json:"jitter,omitempty"`
	HasJitter    bool    `json:"hasJitter,omitempty"`
	Availability float64 `json:"availability,omitempty"`
	Checks       int     `json:"checks,omitempty"`
	Failures     int     `json:"failures,omitempty"`
	At           int64   `json:"at"`
}

type BandwidthState struct {
	enabled          atomic.Bool
	aliases          map[string]string
	access           sync.Mutex
	samples          map[string]BandwidthSample
	failed           map[string]BandwidthSample
	quality          map[string]ProbeQualityBaseline
	qualityCondition ProbeCondition
	active           map[string]int
	groups           map[string]map[string]int
	monitoring       map[string]ProbeCondition
}

func (s *BandwidthState) SetMonitoring(conditions []ProbeCondition) {
	s.access.Lock()
	defer s.access.Unlock()
	s.monitoring = make(map[string]ProbeCondition, len(conditions))
	for _, c := range conditions {
		s.monitoring[c.Tag] = c
	}
}
func (s *BandwidthState) Monitoring(tag string) (ProbeCondition, bool) {
	s.access.Lock()
	defer s.access.Unlock()
	c, ok := s.monitoring[tag]
	return c, ok
}

func (s *HistoryStorage) Bandwidth() *BandwidthState {
	s.bandwidthOnce.Do(func() { s.bandwidth = &BandwidthState{active: map[string]int{}, groups: map[string]map[string]int{}} })
	return s.bandwidth
}
func (s *BandwidthState) SetAliases(aliases map[string]string) bool {
	s.access.Lock()
	defer s.access.Unlock()
	for tag, id := range s.aliases {
		if _, ok := aliases[tag]; !ok && s.active[tag] > 0 {
			aliases[tag] = id
		}
	}
	changed := !maps.Equal(s.aliases, aliases)
	s.aliases = aliases
	return changed
}
func (s *BandwidthState) identityLocked(tag string) string {
	if id := s.aliases[tag]; id != "" {
		return id
	}
	return tag
}
func (s *BandwidthState) Replace(samples map[string]BandwidthSample) bool {
	s.access.Lock()
	defer s.access.Unlock()
	changed := !maps.Equal(s.samples, samples)
	s.samples = samples
	return changed
}
func (s *BandwidthState) SetFailed(failed map[string]BandwidthSample) bool {
	s.access.Lock()
	defer s.access.Unlock()
	changed := !maps.Equal(s.failed, failed)
	s.failed = failed
	return changed
}

func (s *BandwidthState) SetQuality(cond ProbeCondition, quality map[string]ProbeQualityBaseline) bool {
	if cond.Expected == "*" {
		cond.Expected = ""
	}
	s.access.Lock()
	defer s.access.Unlock()
	changed := s.qualityCondition != cond || !maps.Equal(s.quality, quality)
	s.qualityCondition = cond
	s.quality = quality
	return changed
}

const baselineQualityMaxAgeMs = 24 * 3600 * 1000

func (s *BandwidthState) mergeQualityLocked(tag, probeURL, probeExpected string, local ProbeQuality, nowMs int64) ProbeQuality {
	if probeURL == "" {
		probeURL = "http://www.gstatic.com/generate_204"
	}
	if probeExpected == "*" {
		probeExpected = ""
	}
	if s.qualityCondition.URL != "" && (s.qualityCondition.URL != probeURL || s.qualityCondition.Expected != probeExpected) {
		local.BaselineApplied = true
		return local
	}
	b, ok := s.quality[tag]
	if !ok || b.At <= 0 {
		local.BaselineApplied = true
		return local
	}
	age := nowMs - b.At
	if age < -60_000 || age > baselineQualityMaxAgeMs {
		local.BaselineApplied = true
		return local
	}
	merged := local
	if b.Delay > 0 && !math.IsNaN(b.Delay) && !math.IsInf(b.Delay, 0) {
		merged.Delay = b.Delay
	}
	if b.HasJitter && !math.IsNaN(b.Jitter) && !math.IsInf(b.Jitter, 0) && b.Jitter >= 0 {
		merged.Jitter = b.Jitter
		merged.HasJitter = true
	}
	panelDegraded := b.Checks >= 3 && b.Failures >= 2 && !math.IsNaN(b.Availability) && !math.IsInf(b.Availability, 0) && b.Availability >= 0 && b.Availability < 85
	localDegraded := (local.HasAvailability || local.Availability > 0) && !math.IsNaN(local.Availability) && !math.IsInf(local.Availability, 0) && local.Availability < 85
	if panelDegraded && localDegraded {
		merged.Availability = min(b.Availability, local.Availability)
		merged.HasAvailability = true
	} else if panelDegraded {
		merged.Availability = b.Availability
		merged.HasAvailability = true
	} else if localDegraded {
		merged.Availability = local.Availability
		merged.HasAvailability = true
	} else {
		merged.Availability = 0
		merged.HasAvailability = false
	}
	merged.BaselineApplied = true
	return merged
}

func (s *BandwidthState) MergeQuality(tag, probeURL, probeExpected string, local ProbeQuality, now time.Time) ProbeQuality {
	if s == nil {
		local.BaselineApplied = true
		return local
	}
	nowMs := now.UnixMilli()
	s.access.Lock()
	defer s.access.Unlock()
	return s.mergeQualityLocked(tag, probeURL, probeExpected, local, nowMs)
}
func bandwidthMedian(v []float64) float64 {
	slices.Sort(v)
	n := len(v)
	if n == 0 {
		return 0
	}
	if n%2 == 0 {
		return (v[n/2-1] + v[n/2]) / 2
	}
	return v[n/2]
}

func resolveNodeScoreWeights(configured *option.NodeScoreWeights) option.NodeScoreWeights {
	weights := option.NodeScoreWeights{Latency: 40, Download: 30, Jitter: 30}
	if configured != nil && configured.Valid() {
		weights = *configured
	}
	return weights
}

func DownloadWeightEnabled(configured *option.NodeScoreWeights) bool {
	return resolveNodeScoreWeights(configured).Download > 0
}

type measuredBandwidth struct {
	mbps       float64
	failWeight float64
}

func (s *BandwidthState) freshBandwidthLocked(tag string, nowMs int64) (float64, float64, bool) {
	v := s.samples[tag]
	age := nowMs - v.At
	if v.Mbps > 0 && !math.IsNaN(v.Mbps) && !math.IsInf(v.Mbps, 0) && v.PeriodMs > 0 && age >= 0 && age/2 < v.PeriodMs {
		fw := effectiveFailWeight(v)
		if IsDownloadPenalizedToFailed(v.Mbps, fw) {
			return 0, 0, false
		}
		return v.Mbps, fw, true
	}
	return 0, 0, false
}

func (s *BandwidthState) freshDownloadFailedLocked(tag string, nowMs int64) bool {
	if v, ok := s.samples[tag]; ok && v.PeriodMs > 0 {
		if age := nowMs - v.At; age >= 0 && age/2 < v.PeriodMs && v.Mbps > 0 && !math.IsNaN(v.Mbps) && !math.IsInf(v.Mbps, 0) && IsDownloadPenalizedToFailed(v.Mbps, effectiveFailWeight(v)) {
			return true
		}
	}
	if f, ok := s.failed[tag]; ok && f.PeriodMs > 0 {
		if fAge := nowMs - f.At; fAge >= 0 && fAge/2 < f.PeriodMs {
			return true
		}
	}
	return false
}

func (s *BandwidthState) IsDownloadFailed(tag string, now time.Time, configured *option.NodeScoreWeights) bool {
	if !DownloadWeightEnabled(configured) {
		return false
	}
	nowMs := now.UnixMilli()
	s.access.Lock()
	defer s.access.Unlock()
	if _, _, ok := s.freshBandwidthLocked(tag, nowMs); ok {
		return false
	}
	return s.freshDownloadFailedLocked(tag, nowMs)
}

// HasFreshSample reports whether tag currently has an unexpired valid download
// bandwidth measurement.
func (s *BandwidthState) HasFreshSample(tag string, now time.Time) bool {
	if s == nil {
		return false
	}
	nowMs := now.UnixMilli()
	s.access.Lock()
	_, _, ok := s.freshBandwidthLocked(tag, nowMs)
	s.access.Unlock()
	return ok
}

// DownloadScore returns the penalized 0..100 download dimension score for a
// fresh valid sample, or 0 if tag has no fresh valid sample.
func (s *BandwidthState) DownloadScore(tag string, now time.Time) float64 {
	if s == nil {
		return 0
	}
	nowMs := now.UnixMilli()
	s.access.Lock()
	mbps, failWeight, ok := s.freshBandwidthLocked(tag, nowMs)
	s.access.Unlock()
	if !ok {
		return 0
	}
	return downloadQualityScore(mbps, failWeight)
}

// HasActive reports whether tag currently has at least one active connection or
// pending dial across any group.
func (s *BandwidthState) HasActive(tag string) bool {
	if s == nil {
		return false
	}
	s.access.Lock()
	active := s.active[tag] > 0
	s.access.Unlock()
	return active
}

// BandwidthTier classifies a healthy candidate into the three-tier hierarchy:
//
//	2 = fresh valid bandwidth measurement (or download weight == 0)
//	1 = unmeasured (neither fresh sample nor fresh probe failure)
//	0 = fresh bandwidth probe failure
func (s *BandwidthState) BandwidthTier(tag string, now time.Time, configured *option.NodeScoreWeights) int {
	if !DownloadWeightEnabled(configured) {
		return 2
	}
	nowMs := now.UnixMilli()
	s.access.Lock()
	defer s.access.Unlock()
	if _, _, ok := s.freshBandwidthLocked(tag, nowMs); ok {
		return 2
	}
	if s.freshDownloadFailedLocked(tag, nowMs) {
		return 0
	}
	return 1
}

// AllQualityScores computes fixed-denominator quality scores for every healthy
// candidate in probes without tier filtering (using fresh bandwidth when
// available, conservative non-download estimate when unmeasured, or 0 when failed).
// Useful for escape/fallback ranking and gradients.
func (s *BandwidthState) AllQualityScores(probes map[string]ProbeQuality, now time.Time, configured *option.NodeScoreWeights) map[string]float64 {
	if len(probes) == 0 {
		return nil
	}
	weights := resolveNodeScoreWeights(configured)
	scores := make(map[string]float64, len(probes))
	nowMs := now.UnixMilli()
	resolvedProbes := make(map[string]ProbeQuality, len(probes))
	var measured map[string]measuredBandwidth
	var failedSet map[string]bool
	s.access.Lock()
	for tag, probe := range probes {
		if !probe.BaselineApplied && s.qualityCondition.URL == "" {
			probe = s.mergeQualityLocked(tag, "", "", probe, nowMs)
		}
		resolvedProbes[tag] = probe
		if weights.Download > 0 {
			if mbps, failWeight, ok := s.freshBandwidthLocked(tag, nowMs); ok {
				if measured == nil {
					measured = make(map[string]measuredBandwidth, len(probes))
				}
				measured[tag] = measuredBandwidth{mbps: mbps, failWeight: failWeight}
			} else if s.freshDownloadFailedLocked(tag, nowMs) {
				if failedSet == nil {
					failedSet = make(map[string]bool)
				}
				failedSet[tag] = true
			}
		}
	}
	s.access.Unlock()
	for tag, probe := range resolvedProbes {
		m := measured[tag]
		if score, ok := qualityScoreWithState(probe, m.mbps, m.failWeight, failedSet[tag], weights); ok {
			scores[tag] = score
		}
	}
	return scores
}

// Use fresh measurements from the current path. When download bandwidth is
// weighted, enforce a strict three-tier priority:
//  1. Measured healthy nodes (fresh valid bandwidth sample) — unmeasured and
//     bandwidth-failed nodes are omitted from scores so they never hijack Now(),
//     enter the LoadBalance main pool, or pass businessPreference peerQuality.
//  2. Unmeasured healthy nodes (when no healthy measured node exists and some
//     candidates have fresh bandwidth probe failures) — scored with the fixed
//     total-weight denominator (0.85x measured non-download estimate for unmeasured
//     download) so they strictly outrank explicitly failed nodes (with
//     latency/neutral fallback for Download=100%).
//  3. Full-group unmeasured or full-group failed — keep scoring all healthy
//     nodes with the fixed total-weight denominator whenever non-download
//     dimensions or availability decay can differentiate them (unmeasured uses
//     conservative 0.85x estimate; failed download counts as 0); only return false
//     for pure Download=100% with no bandwidth samples and no availability decay.
func (s *BandwidthState) QualityScores(probes map[string]ProbeQuality, now time.Time, configured *option.NodeScoreWeights) (map[string]float64, bool) {
	if len(probes) == 0 {
		return nil, false
	}
	weights := resolveNodeScoreWeights(configured)
	scores := make(map[string]float64, len(probes))
	nowMs := now.UnixMilli()
	resolvedProbes := make(map[string]ProbeQuality, len(probes))
	var failedSet map[string]bool
	var measured map[string]measuredBandwidth
	s.access.Lock()
	for tag, probe := range probes {
		if !probe.BaselineApplied && s.qualityCondition.URL == "" {
			probe = s.mergeQualityLocked(tag, "", "", probe, nowMs)
		}
		resolvedProbes[tag] = probe
		if weights.Download > 0 {
			if mbps, failWeight, ok := s.freshBandwidthLocked(tag, nowMs); ok {
				if measured == nil {
					measured = make(map[string]measuredBandwidth, len(probes))
				}
				measured[tag] = measuredBandwidth{mbps: mbps, failWeight: failWeight}
				continue
			}
			if s.freshDownloadFailedLocked(tag, nowMs) {
				if failedSet == nil {
					failedSet = make(map[string]bool)
				}
				failedSet[tag] = true
			}
		}
	}
	s.access.Unlock()
	if weights.Download > 0 {
		if len(measured) > 0 {
			for tag, m := range measured {
				if score, ok := qualityScoreWithState(resolvedProbes[tag], m.mbps, m.failWeight, false, weights); ok {
					scores[tag] = score
				}
			}
			return scores, len(scores) > 0
		}
		unmeasuredCount := len(resolvedProbes) - len(failedSet)
		if unmeasuredCount > 0 && len(failedSet) > 0 {
			hasUnmeasuredSignal := false
			for tag, probe := range resolvedProbes {
				if failedSet[tag] {
					continue
				}
				if (weights.Latency > 0 && probe.Delay > 0 && !math.IsNaN(probe.Delay) && !math.IsInf(probe.Delay, 0)) ||
					(weights.Jitter > 0 && probe.HasJitter && !math.IsNaN(probe.Jitter) && !math.IsInf(probe.Jitter, 0)) {
					hasUnmeasuredSignal = true
					break
				}
			}
			if hasUnmeasuredSignal {
				for tag, probe := range resolvedProbes {
					if failedSet[tag] {
						continue
					}
					if score, ok := qualityScoreWithState(probe, 0, 0, false, weights); ok {
						scores[tag] = score
					}
				}
				return scores, len(scores) > 0
			}
			for tag, probe := range resolvedProbes {
				if failedSet[tag] {
					continue
				}
				if probe.Delay > 0 && !math.IsNaN(probe.Delay) && !math.IsInf(probe.Delay, 0) {
					if score, ok := qualityScore(probe, 0, option.NodeScoreWeights{Latency: 100}); ok {
						scores[tag] = score
						continue
					}
				}
				score := 50.0
				if (probe.HasAvailability || probe.Availability > 0) && probe.Availability < 85 {
					score = jsRound(score * probe.Availability / 85)
				}
				scores[tag] = score
			}
			return scores, len(scores) > 0
		}
	}
	hasMetricSignal := false
	hasDegraded := false
	for _, probe := range resolvedProbes {
		if (weights.Latency > 0 && probe.Delay > 0 && !math.IsNaN(probe.Delay) && !math.IsInf(probe.Delay, 0)) ||
			(weights.Jitter > 0 && probe.HasJitter && !math.IsNaN(probe.Jitter) && !math.IsInf(probe.Jitter, 0)) {
			hasMetricSignal = true
		}
		if (probe.HasAvailability || probe.Availability > 0) && probe.Availability < 85 {
			hasDegraded = true
		}
	}
	if !hasMetricSignal {
		if !hasDegraded {
			return nil, false
		}
		for tag, probe := range resolvedProbes {
			score := 50.0
			if (probe.HasAvailability || probe.Availability > 0) && probe.Availability < 85 {
				score = jsRound(score * probe.Availability / 85)
			}
			scores[tag] = score
		}
		return scores, len(scores) > 0
	}
	for tag, probe := range resolvedProbes {
		if score, ok := qualityScoreWithState(probe, 0, 0, failedSet[tag], weights); ok {
			scores[tag] = score
		}
	}
	return scores, len(scores) > 0
}

const (
	loadBalanceScoreTierWindow = 25.0
	loadBalanceMaxExtraWeight  = 4.0
)

func LoadBalanceWeightForScore(score float64) float64 {
	norm := min(1.0, max(0.0, score/100.0))
	return 1.0 + loadBalanceMaxExtraWeight*norm*norm*norm
}

func LoadBalanceWeightsFromScores(scores map[string]float64) map[string]float64 {
	if len(scores) == 0 {
		return nil
	}
	best := -1.0
	for _, score := range scores {
		if score > best {
			best = score
		}
	}
	floor := max(0.0, best-loadBalanceScoreTierWindow)
	weights := make(map[string]float64, len(scores))
	for tag, score := range scores {
		if score+1e-9 < floor {
			continue
		}
		weights[tag] = LoadBalanceWeightForScore(score)
	}
	return weights
}

// Eliminate poor/slow candidates significantly below the group's best score
// (keeping them only as fallback when top-tier nodes are unavailable), and skew
// weights across the qualified subset so higher-scoring nodes carry more load.
func (s *BandwidthState) LoadBalanceWeights(probes map[string]ProbeQuality, now time.Time, configured *option.NodeScoreWeights) (map[string]float64, bool) {
	scores, ok := s.QualityScores(probes, now, configured)
	if !ok {
		return nil, false
	}
	weights := LoadBalanceWeightsFromScores(scores)
	return weights, len(weights) > 0
}

// LoadBalanceWeightsForUntried computes quality scores and the best-25 floor on
// the complete healthy candidate set (including already-tried in-flight nodes)
// before removing tried nodes from selection. While any qualified main-pool
// node remains untried, hedging/retries strictly stay inside the qualified pool
// instead of collapsing the floor and admitting low-scoring nodes. Only when
// every qualified main-pool node has been tried does it descend into remaining
// untried candidates by strict three-tier priority (measured lower-score >
// unmeasured > download-failed) and score-graded weights.
func (s *BandwidthState) LoadBalanceWeightsForUntried(fullProbes map[string]ProbeQuality, tried map[string]bool, now time.Time, configured *option.NodeScoreWeights) (map[string]float64, map[string]float64, bool) {
	if len(fullProbes) == 0 {
		return nil, nil, false
	}
	fullScores, ok := s.QualityScores(fullProbes, now, configured)
	if !ok {
		return nil, nil, false
	}
	fullWeights := LoadBalanceWeightsFromScores(fullScores)
	if len(tried) == 0 {
		return fullScores, fullWeights, len(fullWeights) > 0
	}
	untriedQualified := make(map[string]float64, len(fullWeights))
	for tag, w := range fullWeights {
		if w > 0 && !tried[tag] {
			untriedQualified[tag] = w
		}
	}
	if len(untriedQualified) > 0 {
		return fullScores, untriedQualified, true
	}
	remProbes := make(map[string]ProbeQuality, len(fullProbes))
	for tag, probe := range fullProbes {
		if !tried[tag] {
			remProbes[tag] = probe
		}
	}
	if len(remProbes) == 0 {
		return nil, nil, false
	}
	remScores, remOK := s.QualityScores(remProbes, now, configured)
	if !remOK {
		return nil, nil, false
	}
	remWeights := LoadBalanceWeightsFromScores(remScores)
	return remScores, remWeights, len(remWeights) > 0
}

// QualityScoresForUntried evaluates the three-tier hierarchy on the complete
// healthy candidate set first and removes tried candidates afterwards. Only
// when every candidate in the highest available tier has been tried does it
// descend to the next tier among remaining untried healthy candidates.
func (s *BandwidthState) QualityScoresForUntried(fullProbes map[string]ProbeQuality, tried map[string]bool, now time.Time, configured *option.NodeScoreWeights) (map[string]float64, bool) {
	if len(fullProbes) == 0 {
		return nil, false
	}
	fullScores, ok := s.QualityScores(fullProbes, now, configured)
	if !ok {
		return nil, false
	}
	if len(tried) == 0 {
		return fullScores, true
	}
	untried := make(map[string]float64, len(fullScores))
	for tag, score := range fullScores {
		if !tried[tag] {
			untried[tag] = score
		}
	}
	if len(untried) > 0 {
		return untried, true
	}
	remProbes := make(map[string]ProbeQuality, len(fullProbes))
	for tag, probe := range fullProbes {
		if !tried[tag] {
			remProbes[tag] = probe
		}
	}
	if len(remProbes) == 0 {
		return nil, false
	}
	return s.QualityScores(remProbes, now, configured)
}

func (s *BandwidthState) reserveLocked(tag string, groups []string) {
	s.active[tag]++
	for _, g := range groups {
		if s.groups[g] == nil {
			s.groups[g] = map[string]int{}
		}
		s.groups[g][tag]++
	}
}
func (s *BandwidthState) Reserve(tag string, groups []string) {
	s.access.Lock()
	defer s.access.Unlock()
	s.reserveLocked(tag, groups)
}
func (s *BandwidthState) Release(tag string, groups []string) {
	s.access.Lock()
	defer s.access.Unlock()
	if s.active[tag] <= 1 {
		delete(s.active, tag)
	} else {
		s.active[tag]--
	}
	for _, g := range groups {
		if s.groups[g][tag] <= 1 {
			delete(s.groups[g], tag)
		} else {
			s.groups[g][tag]--
		}
		if len(s.groups[g]) == 0 {
			delete(s.groups, g)
		}
	}
}
func (s *BandwidthState) External(tag, group string) int {
	s.access.Lock()
	defer s.access.Unlock()
	total := 0
	id := s.identityLocked(tag)
	for t, n := range s.active {
		if s.identityLocked(t) == id {
			total += n - s.groups[group][t]
		}
	}
	return max(0, total)
}

// Pick and pre-reserve atomically across all groups. Pending dials and active
// connections/sessions occupy one slot each, never two.
func (s *BandwidthState) Pick(tags []string, weights map[string]float64, group string) int {
	return s.PickWithPreference(tags, weights, group, nil)
}

// A target preference may change the winner only within the baseline's shared
// occupancy tier. Selection and reservation remain atomic across aliases and
// groups. The callback must not reenter BandwidthState or perform network I/O.
func (s *BandwidthState) PickWithPreference(tags []string, weights map[string]float64, group string, prefer func(int, []int) int) int {
	s.access.Lock()
	defer s.access.Unlock()
	totals := map[string]int{}
	for tag, n := range s.active {
		totals[s.identityLocked(tag)] += n
	}
	best := -1
	cost := math.Inf(1)
	for i, tag := range tags {
		w := weights[tag]
		if w <= 0 {
			continue
		}
		c := float64(totals[s.identityLocked(tag)]+1) / w
		if c < cost-1e-12 {
			cost = c
			best = i
		}
	}
	if best >= 0 {
		if prefer != nil {
			eligible := make([]int, 0, len(tags))
			for i, tag := range tags {
				w := weights[tag]
				if w > 0 && float64(totals[s.identityLocked(tag)])/w < cost-1e-12 {
					eligible = append(eligible, i)
				}
			}
			if !slices.Contains(eligible, best) {
				eligible = append([]int{best}, eligible...)
			}
			if chosen := prefer(best, eligible); slices.Contains(eligible, chosen) {
				best = chosen
			}
		}
		s.reserveLocked(tags[best], []string{group})
	}
	return best
}

func (s *BandwidthState) Forget(tag string) {
	s.access.Lock()
	defer s.access.Unlock()
	delete(s.samples, tag)
	delete(s.failed, tag)
	delete(s.quality, tag)
}

func (s *BandwidthState) Enable()       { s.enabled.Store(true) }
func (s *BandwidthState) Enabled() bool { return s.enabled.Load() }
