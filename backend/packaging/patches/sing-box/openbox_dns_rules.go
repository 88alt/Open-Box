package dns

import (
	"sync"
	"sync/atomic"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/openbox"
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
)

// DNS operations may recurse or finish asynchronously. A refcount, rather than a
// read lock held over network I/O, keeps retired rules alive without deadlocks.
type openboxDNSRules struct {
	rules   []adapter.DNSRule
	legacy  bool
	users   int
	retired bool
}

func (r *Router) openboxAcquireRules() (*openboxDNSRules, func(), error) {
	r.rulesAccess.Lock()
	if r.closing {
		r.rulesAccess.Unlock()
		return nil, nil, E.New("dns router closed")
	}
	if r.openboxRules == nil {
		r.openboxRules = &openboxDNSRules{rules: r.rules, legacy: r.legacyDNSMode}
	}
	state := r.openboxRules
	state.users++
	r.rulesAccess.Unlock()
	var once sync.Once
	release := func() {
		once.Do(func() {
			r.rulesAccess.Lock()
			state.users--
			closeNow := state.retired && state.users == 0
			r.rulesAccess.Unlock()
			if closeNow {
				closeRules(state.rules)
			}
		})
	}
	return state, release, nil
}

func (r *Router) openboxCloseRules() error {
	r.rulesAccess.Lock()
	if r.closing {
		r.rulesAccess.Unlock()
		return nil
	}
	r.closing = true
	state := r.openboxRules
	if state == nil {
		state = &openboxDNSRules{rules: r.rules}
	}
	state.retired = true
	r.rules = nil
	closeNow := state.users == 0
	r.rulesAccess.Unlock()
	if closeNow {
		closeRules(state.rules)
	}
	return nil
}

func (r *Router) OpenboxPrepareRules(raw []option.DNSRule) (func() error, func(), error) {
	// buildRules validates evaluate/fake-IP modes and starts rule-set references.
	candidate := &Router{ctx: r.ctx, logger: r.logger, transport: r.transport, rawRules: raw}
	rules, legacy, _, err := candidate.buildRules(true)
	if err != nil {
		return nil, nil, err
	}
	next := &openboxDNSRules{rules: rules, legacy: legacy}
	var consumed atomic.Bool
	discard := func() {
		if consumed.CompareAndSwap(false, true) {
			closeRules(rules)
		}
	}
	commit := func() error {
		r.rulesAccess.Lock()
		if r.closing {
			r.rulesAccess.Unlock()
			return E.New("dns router closed")
		}
		// A late answer from the retired DNS generation must never re-add an
		// address which a new rule now sends through the proxy.
		if err := openbox.ResetDirectAnswers(); err != nil {
			r.rulesAccess.Unlock()
			return E.Cause(err, "clear old direct-answer bypass")
		}
		if !consumed.CompareAndSwap(false, true) {
			r.rulesAccess.Unlock()
			return E.New("DNS update already consumed")
		}
		old := r.openboxRules
		if old == nil {
			old = &openboxDNSRules{rules: r.rules, legacy: r.legacyDNSMode}
		}
		old.retired = true
		closeNow := old.users == 0
		r.rawRules = append([]option.DNSRule(nil), raw...)
		r.rules, r.legacyDNSMode, r.openboxRules = rules, legacy, next
		r.rulesAccess.Unlock()
		if closeNow {
			closeRules(old.rules)
		}
		// Keep FakeIP and IP-to-domain mappings used by existing clients. Only
		// cached DNS answers are invalidated; no network reset is performed.
		r.client.ClearCache()
		return nil
	}
	return commit, discard, nil
}
