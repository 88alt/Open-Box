package group

import (
	"context"
	"errors"
	"io"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/interrupt"
	"github.com/sagernet/sing-box/common/urltest"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

// One outer URLTest owns the whole request budget; nested groups cannot multiply it.
type dialFallbackKey struct{}
type dialBudgetKey struct{}
type dialBudget struct {
	access   sync.Mutex
	deadline time.Time
	attempts int
}

func (s *URLTest) DialFallbackContext(ctx context.Context) context.Context {
	if ctx.Value(dialBudgetKey{}) != nil {
		return ctx
	}
	deadline := time.Now().Add(dialFallbackTimeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	return context.WithValue(ctx, dialBudgetKey{}, &dialBudget{deadline: deadline})
}
func (b *dialBudget) take() bool {
	b.access.Lock()
	defer b.access.Unlock()
	if b.attempts >= 2 || !time.Now().Before(b.deadline) {
		return false
	}
	b.attempts++
	return true
}

var fallbackDialSlots = make(chan struct{}, 16)
var dialFallbackTimeout = 15 * time.Second

type frozenDialOutbound struct {
	adapter.Outbound
	groups []adapter.OutboundGroup
}
type frozenDialConn struct {
	net.Conn
	detach   []func()
	once     sync.Once
	closeErr error
}

func (c *frozenDialConn) Close() error {
	c.once.Do(func() {
		for _, remove := range c.detach {
			remove()
		}
		c.closeErr = c.Conn.Close()
	})
	return c.closeErr
}
func (c *frozenDialConn) Upstream() any           { return c.Conn }
func (c *frozenDialConn) ReaderReplaceable() bool { return true }
func (c *frozenDialConn) WriterReplaceable() bool { return true }
func (o *frozenDialOutbound) DialContext(ctx context.Context, n string, d M.Socksaddr) (net.Conn, error) {
	for _, group := range o.groups {
		if child, ok := group.(*URLTest); ok {
			child.group.Touch()
		}
	}
	conn, err := o.Outbound.DialContext(ctx, n, d)
	if err != nil {
		return conn, err
	}
	tracked := &frozenDialConn{Conn: conn}
	leafTag := ""
	if o.Outbound != nil {
		leafTag = o.Outbound.Tag()
	}
	for _, g := range o.groups {
		if leafTag != "" {
			if leafGroup, ok := g.(interface {
				AttachLeafConnection(io.Closer, string) func()
			}); ok {
				tracked.detach = append(tracked.detach, leafGroup.AttachLeafConnection(tracked, leafTag))
				continue
			}
		}
		tracked.detach = append(tracked.detach, g.AttachConnection(tracked))
	}
	return tracked, nil
}
func freezeDial(outbound adapter.Outbound) *frozenDialOutbound {
	f := &frozenDialOutbound{}
	seen := map[string]bool{}
	for {
		if outbound == nil || seen[outbound.Tag()] {
			return nil
		}
		seen[outbound.Tag()] = true
		g, ok := outbound.(adapter.OutboundGroup)
		if !ok {
			f.Outbound = outbound
			return f
		}
		f.groups = append(f.groups, g)
		outbound = g.Selected(N.NetworkTCP)
	}
}
func (s *URLTest) ConfirmFailure(leaf adapter.Outbound, network string) {
	s.group.confirmFailure(leaf, network)
}
func (s *URLTest) DialContextWithFallback(ctx context.Context, network string, d M.Socksaddr, leaf adapter.Outbound) (net.Conn, error) {
	return s.dialTCPWithFallback(ctx, network, d, leaf)
}
func (s *URLTest) dialChain(ctx context.Context, chosen *frozenDialOutbound) []adapter.Outbound {
	metadata := adapter.ContextFrom(ctx)
	if metadata == nil {
		return nil
	}
	for i, it := range metadata.OutboundChain {
		if it == s {
			chain := append([]adapter.Outbound(nil), metadata.OutboundChain[:i+1]...)
			for _, g := range chosen.groups {
				chain = append(chain, g)
			}
			return append(chain, chosen.Outbound)
		}
	}
	return nil
}

func (g *URLTestGroup) dialFreshWindow() time.Duration {
	return g.freshWindow()
}

func (g *URLTestGroup) dialBackup(primary adapter.Outbound) adapter.Outbound {
	return g.dialBackupSelecting(RealTag(primary, N.NetworkTCP))
}

func (g *URLTestGroup) dialBackupExcluding(excluded ...string) adapter.Outbound {
	return g.dialBackupSelecting(excluded...)
}

func (g *URLTestGroup) maxKnownTierForBackup(now time.Time, freshWindow time.Duration, excluded ...string) int {
	if g == nil || g.history == nil || !g.bandwidthEnabled || !urltest.DownloadWeightEnabled(g.nodeScoreWeights) {
		return -1
	}
	var excludedSet map[string]bool
	if len(excluded) > 0 {
		excludedSet = make(map[string]bool, len(excluded))
		for _, tag := range excluded {
			if tag != "" {
				excludedSet[tag] = true
			}
		}
	}
	bw := g.history.Bandwidth()
	probeLink := g.ProbeLink()
	maxTier := -1
	for _, candidate := range g.outbounds {
		tag := RealTag(candidate, N.NetworkTCP)
		if tag == "" || excludedSet[tag] {
			continue
		}
		leaf, ok := g.outbound.Outbound(tag)
		if !ok || leaf.Type() == C.TypeDirect || leaf.Type() == C.TypeBlock || !slices.Contains(leaf.Network(), N.NetworkTCP) {
			continue
		}
		h := g.history.LoadProbeHistory(tag, probeLink)
		if h == nil || h.Delay == 0 || now.Before(h.Time) || now.Sub(h.Time) > freshWindow {
			continue
		}
		if tier := bw.BandwidthTier(tag, now, g.nodeScoreWeights); tier > maxTier {
			maxTier = tier
		}
	}
	return maxTier
}

func (g *URLTestGroup) dialBackupSelecting(tried ...string) adapter.Outbound {
	type backupCandidate struct {
		outbound adapter.Outbound
		tag      string
		delay    uint16
	}
	now := time.Now()
	freshWindow := g.dialFreshWindow()
	eligible := make([]backupCandidate, 0, len(g.outbounds))
	var fullProbes map[string]urltest.ProbeQuality
	useColdBandwidth := g.bandwidthEnabled && g.history != nil && urltest.DownloadWeightEnabled(g.nodeScoreWeights)
	var unknownEligible []backupCandidate
	var unknownFullProbes map[string]urltest.ProbeQuality
	if g.bandwidthEnabled && g.history != nil {
		fullProbes = make(map[string]urltest.ProbeQuality, len(g.outbounds))
	}
	var triedSet map[string]bool
	if len(tried) > 0 {
		triedSet = make(map[string]bool, len(tried))
		for _, tag := range tried {
			if tag != "" {
				triedSet[tag] = true
			}
		}
	}
	probeLink := g.ProbeLink()
	for _, candidate := range g.outbounds {
		tag := RealTag(candidate, N.NetworkTCP)
		if tag == "" {
			continue
		}
		leaf, ok := g.outbound.Outbound(tag)
		if !ok {
			continue
		}
		if leaf.Type() == C.TypeDirect || leaf.Type() == C.TypeBlock {
			continue
		}
		supports := false
		for _, network := range leaf.Network() {
			if network == N.NetworkTCP {
				supports = true
				break
			}
		}
		if !supports {
			continue
		}
		h := g.history.LoadProbeHistory(tag, probeLink)
		if h == nil || h.Delay == 0 || now.Before(h.Time) || now.Sub(h.Time) > freshWindow {
			if useColdBandwidth && g.history.IsProbeUnknown(tag, probeLink, now, freshWindow) {
				if unknownFullProbes == nil {
					unknownFullProbes = make(map[string]urltest.ProbeQuality)
				}
				if _, seen := unknownFullProbes[tag]; !seen {
					unknownFullProbes[tag] = g.history.Bandwidth().MergeQuality(tag, g.link, g.expected.String(), urltest.ProbeQuality{}, now)
					if !triedSet[tag] {
						unknownEligible = append(unknownEligible, backupCandidate{outbound: candidate, tag: tag})
					}
				}
			}
			continue
		}
		if fullProbes != nil {
			if _, seen := fullProbes[tag]; !seen {
				probe := g.history.LoadProbeQuality(tag, probeLink, now)
				if probe.Delay == 0 {
					probe.Delay = float64(h.Delay)
				}
				probe = g.history.Bandwidth().MergeQuality(tag, g.link, g.expected.String(), probe, now)
				fullProbes[tag] = probe
			}
		}
		if triedSet[tag] {
			continue
		}
		eligible = append(eligible, backupCandidate{outbound: candidate, tag: tag, delay: h.Delay})
	}
	if len(eligible) == 0 {
		if useColdBandwidth && len(unknownEligible) > 0 {
			bw := g.history.Bandwidth()
			maxUnknownTier := -1
			for _, item := range unknownEligible {
				if tier := bw.BandwidthTier(item.tag, now, g.nodeScoreWeights); tier > maxUnknownTier {
					maxUnknownTier = tier
				}
			}
			coldProbes := make(map[string]urltest.ProbeQuality, len(unknownFullProbes))
			coldEligible := make([]backupCandidate, 0, len(unknownEligible))
			for tag, probe := range unknownFullProbes {
				if bw.BandwidthTier(tag, now, g.nodeScoreWeights) == maxUnknownTier {
					coldProbes[tag] = probe
				}
			}
			for _, item := range unknownEligible {
				if bw.BandwidthTier(item.tag, now, g.nodeScoreWeights) == maxUnknownTier {
					coldEligible = append(coldEligible, item)
				}
			}
			if len(coldEligible) > 0 {
				if scores, ok := bw.QualityScoresForUntried(coldProbes, triedSet, now, g.nodeScoreWeights); ok {
					var best adapter.Outbound
					bestScore := -1.0
					for _, item := range coldEligible {
						score, scored := scores[item.tag]
						if !scored {
							continue
						}
						if best == nil || score > bestScore {
							best = item.outbound
							bestScore = score
						}
					}
					if best != nil {
						return best
					}
				}
				return coldEligible[0].outbound
			}
		}
		return nil
	}
	if fullProbes != nil {
		if scores, ok := g.history.Bandwidth().QualityScoresForUntried(fullProbes, triedSet, now, g.nodeScoreWeights); ok {
			var best adapter.Outbound
			bestScore := -1.0
			var bestDelay uint16
			for _, item := range eligible {
				score, scored := scores[item.tag]
				if !scored {
					continue
				}
				if best == nil || score > bestScore || (score == bestScore && item.delay < bestDelay) {
					best = item.outbound
					bestScore = score
					bestDelay = item.delay
				}
			}
			if best != nil {
				return best
			}
		}
	}
	var best adapter.Outbound
	var delay uint16
	for _, item := range eligible {
		if best == nil || item.delay < delay {
			best = item.outbound
			delay = item.delay
		}
	}
	return best
}

type freshDialBackupCtx struct {
	now              time.Time
	freshWindow      time.Duration
	probeLink        string
	useColdBandwidth bool
	primaryTag       string
	maxKnownTierInit bool
	maxKnownTier     int
}

func (g *URLTestGroup) newFreshDialBackupCtx(now time.Time, freshWindow time.Duration, primaryTag string) *freshDialBackupCtx {
	return &freshDialBackupCtx{
		now:              now,
		freshWindow:      freshWindow,
		probeLink:        g.ProbeLink(),
		useColdBandwidth: g.bandwidthEnabled && g.history != nil && urltest.DownloadWeightEnabled(g.nodeScoreWeights),
		primaryTag:       primaryTag,
		maxKnownTier:     -1,
	}
}

func (g *URLTestGroup) freshDialBackupLeaf(leaf adapter.Outbound, checkCurrent bool, ctx *freshDialBackupCtx) (bool, uint16) {
	if leaf == nil || leaf.Tag() == ctx.primaryTag || leaf.Type() == C.TypeDirect || leaf.Type() == C.TypeBlock || !slices.Contains(leaf.Network(), N.NetworkTCP) {
		return false, 0
	}
	if checkCurrent {
		if current, ok := g.outbound.Outbound(leaf.Tag()); !ok || current != leaf {
			return false, 0
		}
	}
	if g.history == nil {
		return false, 0
	}
	h := g.history.LoadProbeHistory(leaf.Tag(), ctx.probeLink)
	if h != nil && h.Delay > 0 {
		age := ctx.now.Sub(h.Time)
		if age >= 0 && age <= ctx.freshWindow {
			return true, h.Delay
		}
	}
	if ctx.useColdBandwidth && g.history.IsProbeUnknown(leaf.Tag(), ctx.probeLink, ctx.now, ctx.freshWindow) {
		if !ctx.maxKnownTierInit {
			ctx.maxKnownTier = g.maxKnownTierForBackup(ctx.now, ctx.freshWindow, ctx.primaryTag)
			ctx.maxKnownTierInit = true
		}
		return ctx.maxKnownTier < 0, 0
	}
	return false, 0
}

// hasDialBackup checks in amortized O(1) whether at least one healthy (or
// cold-bandwidth unknown) TCP backup candidate exists, avoiding full-group
// quality scoring on every normal dial that succeeds on the primary.
func (g *URLTestGroup) hasDialBackup(primary *frozenDialOutbound, now time.Time, freshWindow time.Duration) bool {
	if g == nil || primary == nil || g.history == nil {
		return false
	}
	primaryTag := primary.Tag()
	probeLink := g.ProbeLink()
	useColdBandwidth := g.bandwidthEnabled && urltest.DownloadWeightEnabled(g.nodeScoreWeights)
	hasUnknown := false
	for _, candidate := range g.outbounds {
		tag := RealTag(candidate, N.NetworkTCP)
		if tag == "" || tag == primaryTag {
			continue
		}
		leaf, ok := g.outbound.Outbound(tag)
		if !ok || leaf.Type() == C.TypeDirect || leaf.Type() == C.TypeBlock || !slices.Contains(leaf.Network(), N.NetworkTCP) {
			continue
		}
		h := g.history.LoadProbeHistory(tag, probeLink)
		if h != nil && h.Delay > 0 && !now.Before(h.Time) && now.Sub(h.Time) <= freshWindow {
			return true
		}
		if useColdBandwidth && !hasUnknown && g.history.IsProbeUnknown(tag, probeLink, now, freshWindow) {
			hasUnknown = true
		}
	}
	return hasUnknown
}

func (g *URLTestGroup) freshDialBackup(candidate, primary *frozenDialOutbound) bool {
	if candidate == nil || primary == nil {
		return false
	}
	now := time.Now()
	ctx := g.newFreshDialBackupCtx(now, g.dialFreshWindow(), primary.Tag())
	ok, _ := g.freshDialBackupLeaf(candidate.Outbound, true, ctx)
	return ok
}

// A successful connection may lazily finish its protocol handshake on first
// write. Retire the dialing timer without cancelling the context it still owns.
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
	net.Conn
	cancel context.CancelFunc
}

func (c *dialAttemptConn) Upstream() any           { return c.Conn }
func (c *dialAttemptConn) ReaderReplaceable() bool { return true }
func (c *dialAttemptConn) WriterReplaceable() bool { return true }
func (c *dialAttemptConn) Close() error            { err := c.Conn.Close(); c.cancel(); return err }

func dialAttempt(parent context.Context, timeout time.Duration, outbound adapter.Outbound, network string, destination M.Socksaddr) (net.Conn, error) {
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
	conn, err := outbound.DialContext(ctx, network, destination)
	ctx.access.Lock()
	ctx.active = false
	expired := ctx.expired
	timer.Stop()
	ctx.access.Unlock()
	if err == nil && !expired && parent.Err() == nil {
		return &dialAttemptConn{Conn: conn, cancel: cancel}, nil
	}
	if conn != nil {
		conn.Close()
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

func (s *URLTest) dialTCPWithFallback(ctx context.Context, network string, destination M.Socksaddr, primary adapter.Outbound) (net.Conn, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	s.group.Touch()
	primaryFrozen := freezeDial(primary)
	if primaryFrozen == nil {
		return nil, errors.New("missing TCP leaf")
	}
	now := time.Now()
	freshWindow := s.group.dialFreshWindow()
	if s.bandwidthEnabled && s.group != nil && s.group.history != nil && urltest.DownloadWeightEnabled(s.nodeScoreWeights) &&
		s.group.history.IsProbeUnknown(primaryFrozen.Tag(), s.group.ProbeLink(), now, freshWindow) {
		s.group.triggerColdStartProbe(primaryFrozen.Outbound)
	}
	baseline := primaryFrozen
	var backup adapter.Outbound
	var backupFrozen *frozenDialOutbound
	hasBackup := s.group.hasDialBackup(primaryFrozen, now, freshWindow)
	updateChainBeforeDial := func(chosen *frozenDialOutbound) {
		if metadata := adapter.ContextFrom(ctx); metadata != nil {
			if chain := s.dialChain(ctx, chosen); len(chain) > 0 {
				metadata.OutboundChain = chain
				urltest.ResolveBandwidthContext(ctx)
			}
		}
	}
	connected := func(conn net.Conn, chosen *frozenDialOutbound) net.Conn {
		if chosen != baseline || log.IsProxyTransport(ctx) {
			if chain := s.dialChain(ctx, chosen); len(chain) > 0 {
				adapter.ContextFrom(ctx).OutboundChain = chain
				urltest.ResolveBandwidthContext(ctx)
			}
		}
		return s.group.attachLeafConn(chosen.Tag(), conn, interrupt.IsExternalConnectionFromContext(ctx))
	}
	ctx = s.DialFallbackContext(ctx)
	budget := ctx.Value(dialBudgetKey{}).(*dialBudget)
	deadline := budget.deadline
	nested := context.WithValue(ctx, dialFallbackKey{}, true)
	firstCtx := nested
	proxyPath := adapter.OpenBoxProxyPathFrom(ctx)
	var firstPath *adapter.OpenBoxProxyPath
	if proxyPath != nil {
		firstCtx, firstPath = adapter.ForkOpenBoxProxyPath(firstCtx)
	}
	if primaryFrozen != baseline {
		updateChainBeforeDial(primaryFrozen)
		firstCtx = adapter.WithLogOutboundChain(firstCtx, s.dialChain(ctx, primaryFrozen))
	}
	firstBudget := time.Until(deadline)
	if hasBackup {
		firstBudget /= 2
		capBudget := 4 * time.Second
		if s.group.history != nil && s.group.history.Confirming(primaryFrozen.Tag(), s.group.ProbeLink()) {
			capBudget = 2 * time.Second
		}
		if firstBudget > capBudget {
			firstBudget = capBudget
		}
	}
	if firstBudget <= 0 {
		return nil, context.DeadlineExceeded
	}
	if !budget.take() {
		return nil, errors.New("URLTest dial attempt budget exhausted")
	}
	conn, err := dialAttempt(firstCtx, firstBudget, primaryFrozen, network, destination)
	if err == nil {
		proxyPath.Record(firstPath.Hops())
		return connected(conn, primaryFrozen), nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	s.group.confirmFailure(primaryFrozen, network)
	remaining := time.Until(deadline)
	if !hasBackup || remaining <= 0 {
		return nil, err
	}
	backup = s.group.dialBackup(primaryFrozen)
	if backup == nil {
		return nil, err
	}
	if backupFrozen == nil {
		backupFrozen = freezeDial(backup)
	}
	if !s.group.freshDialBackup(backupFrozen, primaryFrozen) {
		return nil, err
	}
	select {
	case fallbackDialSlots <- struct{}{}:
		defer func() { <-fallbackDialSlots }()
	default:
		return nil, err
	}
	if !budget.take() {
		return nil, err
	}
	updateChainBeforeDial(backupFrozen)
	backupCtx := adapter.WithLogOutboundChain(nested, s.dialChain(ctx, backupFrozen))
	var backupPath *adapter.OpenBoxProxyPath
	if proxyPath != nil {
		backupCtx, backupPath = adapter.ForkOpenBoxProxyPath(backupCtx)
	}
	s.logger.DebugContext(backupCtx, "dial fallback: primary failed, trying ", backupFrozen.Tag())
	next, nextErr := dialAttempt(backupCtx, remaining, backupFrozen, network, destination)
	if nextErr == nil {
		s.logger.DebugContext(backupCtx, "dial fallback: backup connected")
		proxyPath.Record(backupPath.Hops())
		return connected(next, backupFrozen), nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	s.group.confirmFailure(backupFrozen, network)
	s.logger.DebugContext(ctx, "dial fallback: attempts exhausted")
	return nil, errors.Join(err, nextErr)
}
