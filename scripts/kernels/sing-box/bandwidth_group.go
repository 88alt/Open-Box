package group

import (
	"context"
	"errors"
	"io"
	"math"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/interrupt"
	"github.com/sagernet/sing-box/common/urltest"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

const (
	coldStartProbeMinSpacing = 5 * time.Second
	coldStartAccelMaxNodes   = 12
	coldStartAccelWorkers    = 3
)

func collectBandwidthMembers(manager adapter.OutboundManager, tags []string, visited map[string]bool, out []string) []string {
	for _, tag := range tags {
		if tag == "" {
			continue
		}
		if !slices.Contains(out, tag) {
			out = append(out, tag)
		}
		if manager == nil || visited[tag] {
			continue
		}
		visited[tag] = true
		member, ok := manager.Outbound(tag)
		if !ok || member == nil {
			continue
		}
		if nested, ok := member.(interface{ All() []string }); ok {
			out = collectBandwidthMembers(manager, nested.All(), visited, out)
		}
	}
	return out
}

func (s *URLTest) BandwidthMembers() []string {
	if !s.bandwidthEnabled {
		return nil
	}
	return collectBandwidthMembers(s.outbound, s.All(), map[string]bool{s.Tag(): true}, nil)
}

func (g *URLTestGroup) freshWindow() time.Duration {
	if g == nil {
		return 30 * time.Second
	}
	if g.history != nil {
		return g.history.EffectiveFreshWindow(g.interval, len(g.outbounds))
	}
	return max(2*g.interval, 30*time.Second)
}

func (s *LoadBalance) freshWindow() time.Duration {
	if s == nil {
		return 30 * time.Second
	}
	if s.history != nil {
		return s.history.EffectiveFreshWindow(s.interval, len(s.members))
	}
	return max(2*s.interval, 30*time.Second)
}

func (s *URLTest) bandwidthHealthyVisited(tag string, visited map[string]bool) bool {
	if s.group == nil || s.group.history == nil {
		return false
	}
	h := s.group.history.LoadProbeHistory(tag, s.group.ProbeLink())
	if h != nil && h.Delay > 0 && !time.Now().Before(h.Time) && time.Since(h.Time) <= s.group.freshWindow() {
		return true
	}
	if s.outbound == nil {
		return false
	}
	var walk func(tags []string) bool
	walk = func(tags []string) bool {
		for _, memberTag := range tags {
			if memberTag == "" || visited[memberTag] {
				continue
			}
			visited[memberTag] = true
			member, ok := s.outbound.Outbound(memberTag)
			if !ok || member == nil {
				continue
			}
			if subURLTest, ok := member.(*URLTest); ok {
				if subURLTest.bandwidthHealthyVisited(tag, visited) {
					return true
				}
				continue
			}
			if subBW, ok := member.(interface{ BandwidthHealthy(string) bool }); ok {
				if subBW.BandwidthHealthy(tag) {
					return true
				}
				continue
			}
			if nested, ok := member.(interface{ All() []string }); ok {
				if walk(nested.All()) {
					return true
				}
			}
		}
		return false
	}
	return walk(s.All())
}

func (s *URLTest) BandwidthHealthy(tag string) bool {
	return s.bandwidthHealthyVisited(tag, map[string]bool{s.Tag(): true})
}
func (s *LoadBalance) BandwidthMembers() []string {
	if !s.bandwidthEnabled {
		return nil
	}
	return s.All()
}
func (s *LoadBalance) BandwidthHealthy(tag string) bool {
	s.access.Lock()
	defer s.access.Unlock()
	window := s.freshWindow()
	for _, m := range s.members {
		if m.outbound.Tag() == tag {
			return m.state == balanceHealthy && m.failed[0].IsZero() && time.Since(m.checked) <= window
		}
	}
	return false
}

func (g *URLTestGroup) collectHealthyProbesLocked(network string, now time.Time) (map[string]urltest.ProbeQuality, map[string]adapter.Outbound) {
	probes := map[string]urltest.ProbeQuality{}
	byTag := map[string]adapter.Outbound{}
	window := g.freshWindow()
	for _, o := range g.outbounds {
		if !slices.Contains(o.Network(), network) {
			continue
		}
		tag := RealTag(o, network)
		if tag == "" {
			continue
		}
		if _, seen := probes[tag]; seen {
			continue
		}
		h := g.history.LoadProbeHistory(tag, g.ProbeLink())
		if h == nil || h.Delay == 0 || now.Before(h.Time) || now.Sub(h.Time) > window {
			continue
		}
		probe := g.history.LoadProbeQuality(tag, g.ProbeLink(), now)
		if probe.Delay == 0 {
			probe.Delay = float64(h.Delay)
		}
		probe = g.history.Bandwidth().MergeQuality(tag, g.link, g.expected.String(), probe, now)
		probes[tag] = probe
		byTag[tag] = o
	}
	return probes, byTag
}

func (g *URLTestGroup) qualityScoreContext(network string, now time.Time) businessScoreContext {
	if g == nil || !g.bandwidthEnabled || g.history == nil {
		return businessScoreContext{}
	}
	g.bandwidthAccess.Lock()
	defer g.bandwidthAccess.Unlock()
	probes, _ := g.collectHealthyProbesLocked(network, now)
	if len(probes) == 0 {
		return businessScoreContext{}
	}
	bw := g.history.Bandwidth()
	scores, ok := bw.QualityScores(probes, now, g.nodeScoreWeights)
	if !ok {
		scores = nil
	}
	fallback := bw.AllQualityScores(probes, now, g.nodeScoreWeights)
	var downloadFail map[string]bool
	for tag := range probes {
		if bw.IsDownloadFailed(tag, now, g.nodeScoreWeights) {
			if downloadFail == nil {
				downloadFail = make(map[string]bool)
			}
			downloadFail[tag] = true
		}
	}
	return businessScoreContext{scores: scores, fallback: fallback, downloadFail: downloadFail}
}

func (g *URLTestGroup) leafInterruptGroup(leafTag string) *interrupt.Group {
	g.bandwidthAccess.Lock()
	defer g.bandwidthAccess.Unlock()
	if g.leafInterrupts == nil {
		g.leafInterrupts = map[string]*interrupt.Group{}
	}
	ig := g.leafInterrupts[leafTag]
	if ig == nil {
		ig = interrupt.NewGroup()
		g.leafInterrupts[leafTag] = ig
	}
	return ig
}

func (g *URLTestGroup) attachLeafConn(leafTag string, conn net.Conn, isExternal bool) net.Conn {
	if g == nil {
		return conn
	}
	if leafTag == "" {
		if g.interruptGroup != nil {
			return g.interruptGroup.NewConn(conn, isExternal)
		}
		return conn
	}
	return g.leafInterruptGroup(leafTag).NewConn(conn, isExternal)
}

func (g *URLTestGroup) attachLeafCloser(leafTag string, closer io.Closer, isExternal bool) func() {
	if g == nil || leafTag == "" {
		return func() {}
	}
	return g.leafInterruptGroup(leafTag).Add(closer, isExternal)
}

func (g *URLTestGroup) interruptStaleLeaves(keepTCP, keepUDP string) {
	if g == nil {
		return
	}
	var activeWinners []string
	if g.business != nil {
		activeWinners = g.business.activeWinnerTags(time.Now())
	}
	g.bandwidthAccess.Lock()
	var groups []*interrupt.Group
	for tag, ig := range g.leafInterrupts {
		if ig == nil || tag == keepTCP || tag == keepUDP {
			continue
		}
		unhealthy := g.history != nil
		if unhealthy {
			if h := g.history.LoadProbeHistory(tag, g.ProbeLink()); h != nil && h.Delay > 0 {
				unhealthy = false
			}
		}
		if unhealthy || !slices.Contains(activeWinners, tag) {
			groups = append(groups, ig)
		}
	}
	g.bandwidthAccess.Unlock()
	for _, ig := range groups {
		ig.Interrupt(g.interruptExternalConnections)
	}
}

func (g *URLTestGroup) triggerColdStartProbe(outbound adapter.Outbound) {
	if g == nil || g.history == nil || outbound == nil {
		return
	}
	tag := RealTag(outbound, N.NetworkTCP)
	if tag == "" {
		return
	}
	probeLink := g.ProbeLink()
	if g.history.UpgradeProbe(tag, probeLink, urltest.PriorityCritical) {
		return
	}
	g.access.Lock()
	started := g.started
	g.access.Unlock()
	if !started || g.ctx == nil || g.ctx.Err() != nil || g.outbound == nil {
		return
	}
	leaf, ok := g.outbound.Outbound(tag)
	if !ok || leaf == nil {
		return
	}
	now := time.Now()
	g.bandwidthAccess.Lock()
	if g.coldProbeAt == nil {
		g.coldProbeAt = map[string]time.Time{}
	}
	if now.Sub(g.coldProbeAt[tag]) < coldStartProbeMinSpacing {
		g.bandwidthAccess.Unlock()
		return
	}
	g.coldProbeAt[tag] = now
	g.bandwidthAccess.Unlock()

	link, expected, interval, groupTag := g.link, g.expected, g.interval, g.tag
	probeTimeout := urltest.DefaultProbeTimeout()
	go func() {
		probeCtx := urltest.WithPriority(urltest.WithProbeOwner(g.ctx, groupTag), urltest.PriorityCritical)
		res := g.history.Probe(probeCtx, tag, probeLink, interval, false, func(ctx context.Context) (uint16, error) {
			if g.ctx.Err() != nil {
				return 0, context.Canceled
			}
			if current, loaded := g.outbound.Outbound(tag); !loaded || current != leaf {
				return 0, context.Canceled
			}
			runCtx, cancel := context.WithTimeout(ctx, probeTimeout)
			defer cancel()
			return urltest.URLTestExpected(runCtx, link, expected, leaf)
		})
		if g.ctx.Err() == nil && !res.Reused && !errors.Is(res.Err, context.Canceled) {
			g.Reselect()
		}
	}()
}

// Stable single selection; own traffic must never cause self-induced switching.
func (g *URLTestGroup) selectBandwidth(network string, old adapter.Outbound) (adapter.Outbound, bool) {
	if !g.bandwidthEnabled || g.history == nil {
		return nil, false
	}
	g.bandwidthAccess.Lock()
	now := time.Now()
	window := g.freshWindow()
	probes, byTag := g.collectHealthyProbesLocked(network, now)
	bw := g.history.Bandwidth()
	index := 0
	if network == N.NetworkUDP {
		index = 1
	}
	var coldProbeTarget adapter.Outbound
	if urltest.DownloadWeightEnabled(g.nodeScoreWeights) {
		probeLink := g.ProbeLink()
		maxKnownTier := -1
		for tag := range probes {
			if tier := bw.BandwidthTier(tag, now, g.nodeScoreWeights); tier > maxKnownTier {
				maxKnownTier = tier
			}
		}
		unknownByTag := map[string]adapter.Outbound{}
		maxUnknownTier := -1
		for _, o := range g.outbounds {
			if !slices.Contains(o.Network(), network) {
				continue
			}
			tag := RealTag(o, network)
			if tag == "" {
				continue
			}
			if _, known := probes[tag]; known {
				continue
			}
			if _, seen := unknownByTag[tag]; seen {
				continue
			}
			if !g.history.IsProbeUnknown(tag, probeLink, now, window) {
				continue
			}
			unknownByTag[tag] = o
			if tier := bw.BandwidthTier(tag, now, g.nodeScoreWeights); tier > maxUnknownTier {
				maxUnknownTier = tier
			}
		}
		if len(unknownByTag) > 0 && maxUnknownTier > maxKnownTier {
			coldProbes := make(map[string]urltest.ProbeQuality, len(unknownByTag))
			for tag := range unknownByTag {
				if bw.BandwidthTier(tag, now, g.nodeScoreWeights) == maxUnknownTier {
					coldProbes[tag] = bw.MergeQuality(tag, g.link, g.expected.String(), urltest.ProbeQuality{}, now)
				}
			}
			var bestUnknown adapter.Outbound
			if scores, ok := bw.QualityScores(coldProbes, now, g.nodeScoreWeights); ok {
				bestScore := -1.0
				for _, o := range g.outbounds {
					if !slices.Contains(o.Network(), network) {
						continue
					}
					tag := RealTag(o, network)
					if tag == "" {
						continue
					}
					if score, eligible := scores[tag]; eligible && (bestUnknown == nil || score > bestScore) {
						bestScore = score
						bestUnknown = unknownByTag[tag]
					}
				}
			}
			if bestUnknown == nil {
				for _, o := range g.outbounds {
					if !slices.Contains(o.Network(), network) {
						continue
					}
					tag := RealTag(o, network)
					if tag == "" {
						continue
					}
					if _, ok := coldProbes[tag]; ok {
						bestUnknown = unknownByTag[tag]
						break
					}
				}
			}
			if bestUnknown != nil {
				// Never route real traffic to an unprobed node when confirmed
				// healthy nodes already exist; fast-track its probe instead and
				// let Reselect() promote it once health is verified.
				if len(probes) == 0 {
					g.bandwidthSince[index] = time.Time{}
					g.bandwidthAccess.Unlock()
					g.triggerColdStartProbe(bestUnknown)
					return bestUnknown, true
				}
				coldProbeTarget = bestUnknown
			}
		}
	}
	scores, ok := bw.QualityScores(probes, now, g.nodeScoreWeights)
	if !ok {
		g.bandwidthSince[index] = time.Time{}
		g.bandwidthAccess.Unlock()
		if coldProbeTarget != nil {
			g.triggerColdStartProbe(coldProbeTarget)
		}
		return nil, false
	}
	bestTag := ""
	best := -1.0
	bestDelay := math.Inf(1)
	for _, o := range g.outbounds {
		if !slices.Contains(o.Network(), network) {
			continue
		}
		tag := RealTag(o, network)
		if tag == "" {
			continue
		}
		if score, eligible := scores[tag]; eligible {
			delay := probes[tag].Delay
			if delay <= 0 {
				delay = math.Inf(1)
			}
			if score > best || (score == best && delay < bestDelay) {
				best = score
				bestTag = tag
				bestDelay = delay
			}
		}
	}
	if bestTag == "" {
		g.bandwidthSince[index] = time.Time{}
		g.bandwidthAccess.Unlock()
		if coldProbeTarget != nil {
			g.triggerColdStartProbe(coldProbeTarget)
		}
		return nil, false
	}
	current := ""
	if old != nil {
		current = RealTag(old, network)
	}
	if current != "" {
		if currentScore, eligible := scores[current]; eligible {
			minGain := 3.0
			if !g.bandwidthSince[index].IsZero() && now.Sub(g.bandwidthSince[index]) < time.Minute {
				minGain = 15.0
			}
			if currentScore == best || best-currentScore < minGain {
				bestTag = current
			}
		}
	}
	if current != bestTag || g.bandwidthSince[index].IsZero() {
		g.bandwidthSince[index] = now
	}
	if current != "" && current == bestTag && old != nil && slices.Contains(g.outbounds, old) {
		g.bandwidthAccess.Unlock()
		if coldProbeTarget != nil {
			g.triggerColdStartProbe(coldProbeTarget)
		}
		return old, true
	}
	selected := byTag[bestTag]
	g.bandwidthAccess.Unlock()
	if coldProbeTarget != nil {
		g.triggerColdStartProbe(coldProbeTarget)
	}
	return selected, true
}
func (s *LoadBalance) reserveBandwidthLocked(network string, tried map[int]bool, destination ...M.Socksaddr) (int, int, bool) {
	picked, candidates, ok, _ := s.reserveBandwidthBusinessLocked(network, tried, nil, destination...)
	return picked, candidates, ok
}

func (s *LoadBalance) reserveBandwidthBusinessLocked(network string, tried map[int]bool, business *balanceBusinessSelection, destination ...M.Socksaddr) (int, int, bool, string) {
	now := time.Now()
	window := s.freshWindow()
	ni := 0
	if N.NetworkName(network) == N.NetworkUDP {
		ni = 1
	}
	bw := s.history.Bandwidth()
	useDownloadTier := urltest.DownloadWeightEnabled(s.nodeScoreWeights)
	for failedPass := 0; failedPass < 2; failedPass++ {
		wantZeroFailed := failedPass == 0
		knownIndices := []int{}
		knownTags := []string{}
		knownProbes := map[string]urltest.ProbeQuality{}
		var knownTriedTags map[string]bool
		unknownIndices := []int{}
		unknownTags := []string{}
		unknownProbes := map[string]urltest.ProbeQuality{}
		var unknownTriedTags map[string]bool
		for step := 0; step < len(s.members); step++ {
			i := (s.cursor + step) % len(s.members)
			m := &s.members[i]
			if !slices.Contains(m.outbound.Network(), N.NetworkName(network)) || m.state == balanceDown || m.state == balanceRecovering {
				continue
			}
			if ni == 0 && len(destination) > 0 && s.targetExcludedBusinessLocked(i, destination[0], now, business) {
				continue
			}
			if business != nil && business.observe && s.business.excluded(business.target, m.outbound, now) &&
				!(business.choose && s.business.recoveryDue(business.target, m.outbound, now)) {
				continue
			}
			s.clearExpiredUDPFailureLocked(m, now)
			if wantZeroFailed != m.failed[ni].IsZero() {
				continue
			}
			tag := m.outbound.Tag()
			if m.state == balanceUnknown {
				unknownProbes[tag] = bw.MergeQuality(tag, s.link, s.expected.String(), urltest.ProbeQuality{}, now)
				if tried[i] {
					if unknownTriedTags == nil {
						unknownTriedTags = make(map[string]bool)
					}
					unknownTriedTags[tag] = true
					continue
				}
				unknownIndices = append(unknownIndices, i)
				unknownTags = append(unknownTags, tag)
				continue
			}
			probe := urltest.ProbeQuality{}
			if now.Sub(m.checked) <= window {
				probe = m.quality
				if probe.Delay == 0 {
					probe.Delay = float64(m.delay)
				}
			}
			probe = bw.MergeQuality(tag, s.link, s.expected.String(), probe, now)
			knownProbes[tag] = probe
			if tried[i] {
				if knownTriedTags == nil {
					knownTriedTags = make(map[string]bool)
				}
				knownTriedTags[tag] = true
				continue
			}
			knownIndices = append(knownIndices, i)
			knownTags = append(knownTags, tag)
		}
		if len(knownIndices) == 0 && len(unknownIndices) == 0 {
			continue
		}
		coldUpgradeTag := ""
		if useDownloadTier && len(unknownIndices) > 0 {
			maxKnownTier := -1
			for _, tag := range knownTags {
				if tier := bw.BandwidthTier(tag, now, s.nodeScoreWeights); tier > maxKnownTier {
					maxKnownTier = tier
				}
			}
			maxUnknownTier := -1
			for _, tag := range unknownTags {
				if tier := bw.BandwidthTier(tag, now, s.nodeScoreWeights); tier > maxUnknownTier {
					maxUnknownTier = tier
				}
			}
			if maxUnknownTier > maxKnownTier {
				coldIndices := make([]int, 0, len(unknownIndices))
				coldTags := make([]string, 0, len(unknownTags))
				coldProbes := make(map[string]urltest.ProbeQuality, len(unknownProbes))
				for tag, probe := range unknownProbes {
					if bw.BandwidthTier(tag, now, s.nodeScoreWeights) == maxUnknownTier {
						coldProbes[tag] = probe
					}
				}
				for idx, tag := range unknownTags {
					if bw.BandwidthTier(tag, now, s.nodeScoreWeights) == maxUnknownTier {
						coldIndices = append(coldIndices, unknownIndices[idx])
						coldTags = append(coldTags, tag)
					}
				}
				if len(coldIndices) > 0 {
					// Only route real traffic to unprobed nodes when no confirmed
					// healthy node is available. Otherwise keep traffic on healthy
					// nodes and fast-track probing the top high-bandwidth unknown node.
					if len(knownIndices) == 0 {
						_, weights, ok := bw.LoadBalanceWeightsForUntried(coldProbes, unknownTriedTags, now, s.nodeScoreWeights)
						if !ok || len(weights) == 0 {
							weights = make(map[string]float64, len(coldTags))
							for _, tag := range coldTags {
								weights[tag] = 1
							}
						}
						picked := bw.PickWithPreference(coldTags, weights, s.Tag(), nil)
						if picked >= 0 {
							memberIdx := coldIndices[picked]
							m := &s.members[memberIdx]
							if !m.checking && !m.forceCheck && (m.lastRecheck.IsZero() || now.Sub(m.lastRecheck) >= s.recoveryInterval()) {
								m.forceCheck = true
								if m.nextCheck.After(now) {
									m.nextCheck = now
								}
								select {
								case s.wake <- struct{}{}:
								default:
								}
							}
							return memberIdx, len(coldIndices), true, m.outbound.Tag()
						}
					} else {
						bestIdx := -1
						bestScore := -1.0
						coldScores, _ := bw.QualityScores(coldProbes, now, s.nodeScoreWeights)
						for idx, memberIdx := range coldIndices {
							m := &s.members[memberIdx]
							if m.checking || m.forceCheck || (!m.lastRecheck.IsZero() && now.Sub(m.lastRecheck) < s.recoveryInterval()) {
								continue
							}
							sc := coldScores[coldTags[idx]]
							if bestIdx < 0 || sc > bestScore {
								bestIdx = memberIdx
								bestScore = sc
							}
						}
						if bestIdx >= 0 {
							m := &s.members[bestIdx]
							m.forceCheck = true
							if m.nextCheck.After(now) {
								m.nextCheck = now
							}
							select {
							case s.wake <- struct{}{}:
							default:
							}
							coldUpgradeTag = m.outbound.Tag()
						}
					}
				}
			}
		}
		if len(knownIndices) == 0 {
			return -1, 0, false, ""
		}
		indices := knownIndices
		tags := knownTags
		fullProbes := knownProbes
		triedTags := knownTriedTags
		scores, weights, ok := bw.LoadBalanceWeightsForUntried(fullProbes, triedTags, now, s.nodeScoreWeights)
		if !ok || len(weights) == 0 {
			return -1, 0, false, ""
		}
		var prefer func(int, []int) int
		if business != nil && business.observe && (business.choose || business.hedge) {
			allScores := bw.AllQualityScores(fullProbes, now, s.nodeScoreWeights)
			var downloadFail map[string]bool
			for _, tag := range tags {
				if bw.IsDownloadFailed(tag, now, s.nodeScoreWeights) {
					if downloadFail == nil {
						downloadFail = make(map[string]bool)
					}
					downloadFail[tag] = true
				}
			}
			origWeights := weights
			qualifiedBaseline := -1
			allQualifiedNeedEscape := true
			for idx, tag := range tags {
				if weights[tag] > 0 {
					if qualifiedBaseline < 0 || weights[tag] > weights[tags[qualifiedBaseline]] {
						qualifiedBaseline = idx
					}
					if !s.business.needsEscapeOrSeverelySlow(business.target, s.members[indices[idx]].outbound, now) {
						allQualifiedNeedEscape = false
					}
				}
			}
			if allQualifiedNeedEscape {
				escapeWeights := make(map[string]float64, len(tags))
				for k, v := range weights {
					escapeWeights[k] = v
				}
				bestFallbackTier := -1
				for idx, tag := range tags {
					if escapeWeights[tag] > 0 || s.business.needsEscapeOrSeverelySlow(business.target, s.members[indices[idx]].outbound, now) {
						continue
					}
					if tier := bw.BandwidthTier(tag, now, s.nodeScoreWeights); tier > bestFallbackTier {
						bestFallbackTier = tier
					}
				}
				for _, tag := range tags {
					if escapeWeights[tag] > 0 {
						continue
					}
					if bestFallbackTier >= 0 && bw.BandwidthTier(tag, now, s.nodeScoreWeights) < bestFallbackTier {
						continue
					}
					escapeWeights[tag] = urltest.LoadBalanceWeightForScore(allScores[tag])
				}
				weights = escapeWeights
			}
			scoreCtx := businessScoreContext{scores: scores, fallback: allScores, downloadFail: downloadFail}
			prefer = func(baseline int, available []int) int {
				eligible := make([]int, 0, len(available))
				for _, index := range available {
					eligible = append(eligible, indices[index])
				}
				logicalBaseline := indices[baseline]
				if allQualifiedNeedEscape && qualifiedBaseline >= 0 && origWeights[tags[baseline]] <= 0 {
					logicalBaseline = indices[qualifiedBaseline]
				}
				chosen := s.preferBusinessWithScoresLocked(logicalBaseline, eligible, business, scoreCtx, now, window)
				for index, member := range indices {
					if member == chosen {
						if slices.Contains(available, index) {
							return index
						}
						break
					}
				}
				return baseline
			}
		}
		picked := bw.PickWithPreference(tags, weights, s.Tag(), prefer)
		if picked < 0 {
			return -1, 0, false, ""
		}
		return indices[picked], len(indices), true, coldUpgradeTag
	}
	return -1, 0, false, ""
}

func (s *URLTest) ReselectBandwidth() {
	if s.bandwidthEnabled && s.group != nil {
		s.group.Reselect()
	}
}

// AccelerateBandwidthProbes fast-tracks initial health probes for members that
// already hold a fresh valid bandwidth sample but have not completed their
// first probe yet, bounded to a small concurrent worker pool.
func (s *URLTest) AccelerateBandwidthProbes() {
	if !s.bandwidthEnabled || s.group == nil || s.group.history == nil || !urltest.DownloadWeightEnabled(s.nodeScoreWeights) {
		return
	}
	g := s.group
	g.access.Lock()
	started := g.started
	g.access.Unlock()
	if !started || g.ctx == nil || g.ctx.Err() != nil || g.outbound == nil {
		return
	}
	if !g.accelRunning.CompareAndSwap(false, true) {
		return
	}
	now := time.Now()
	window := g.freshWindow()
	probeLink := g.ProbeLink()
	bw := g.history.Bandwidth()
	type accelItem struct {
		tag   string
		leaf  adapter.Outbound
		score float64
	}
	seen := make(map[string]bool, len(g.outbounds))
	var targets []accelItem
	for _, o := range g.outbounds {
		tag := RealTag(o, N.NetworkTCP)
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		if !bw.HasFreshSample(tag, now) || !g.history.IsProbeUnknown(tag, probeLink, now, window) {
			continue
		}
		leaf, ok := g.outbound.Outbound(tag)
		if !ok || leaf == nil {
			continue
		}
		targets = append(targets, accelItem{tag: tag, leaf: leaf, score: bw.DownloadScore(tag, now)})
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
	if len(targets) > coldStartAccelMaxNodes {
		targets = targets[:coldStartAccelMaxNodes]
	}
	link, expected, interval, groupTag := g.link, g.expected, g.interval, g.tag
	probeTimeout := urltest.DefaultProbeTimeout()
	go func() {
		defer g.accelRunning.Store(false)
		work := make(chan accelItem, len(targets))
		for _, item := range targets {
			work <- item
		}
		close(work)
		workers := min(coldStartAccelWorkers, len(targets))
		var wg sync.WaitGroup
		var firstReselect sync.Once
		succeeded := false
		var mu sync.Mutex
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for item := range work {
					if g.ctx.Err() != nil {
						return
					}
					if !g.history.IsProbeUnknown(item.tag, probeLink, time.Now(), window) {
						continue
					}
					probeCtx := urltest.WithProbeActiveGroup(urltest.WithProbeOwner(g.ctx, groupTag), true)
					res := g.history.Probe(probeCtx, item.tag, probeLink, interval, false, func(ctx context.Context) (uint16, error) {
						if g.ctx.Err() != nil {
							return 0, context.Canceled
						}
						if current, loaded := g.outbound.Outbound(item.tag); !loaded || current != item.leaf {
							return 0, context.Canceled
						}
						runCtx, cancel := context.WithTimeout(ctx, probeTimeout)
						defer cancel()
						return urltest.URLTestExpected(runCtx, link, expected, item.leaf)
					})
					if res.Err == nil && res.Delay > 0 && !res.Reused {
						mu.Lock()
						succeeded = true
						mu.Unlock()
						firstReselect.Do(func() {
							if g.ctx.Err() == nil {
								g.Reselect()
							}
						})
					}
				}
			}()
		}
		wg.Wait()
		mu.Lock()
		ok := succeeded
		mu.Unlock()
		if ok && g.ctx.Err() == nil {
			g.Reselect()
		}
	}()
}

// AccelerateBandwidthProbes wakes the LoadBalance probe loop so unprobed
// members with fresh valid bandwidth samples are immediately scheduled ahead of
// cold or download-failed nodes.
func (s *LoadBalance) AccelerateBandwidthProbes() {
	if !s.bandwidthEnabled || s.history == nil || !urltest.DownloadWeightEnabled(s.nodeScoreWeights) {
		return
	}
	now := time.Now()
	bw := s.history.Bandwidth()
	s.access.Lock()
	if s.closed {
		s.access.Unlock()
		return
	}
	wake := false
	for i := range s.members {
		m := &s.members[i]
		if m.state == balanceUnknown && !m.checking && bw.HasFreshSample(m.outbound.Tag(), now) {
			if m.nextCheck.After(now) {
				m.nextCheck = now
			}
			wake = true
		}
	}
	s.access.Unlock()
	if wake {
		select {
		case s.wake <- struct{}{}:
		default:
		}
	}
}
