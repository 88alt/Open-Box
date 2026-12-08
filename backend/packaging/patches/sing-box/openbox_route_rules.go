package route

import (
	"sync/atomic"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	R "github.com/sagernet/sing-box/route/rule"
	E "github.com/sagernet/sing/common/exceptions"
)

// Callers which inspect rules must hold the snapshot until rendering is complete.
func (r *Router) OpenboxReadRules() ([]adapter.Rule, func()) {
	r.openboxRulesAccess.RLock()
	return r.rules, r.openboxRulesAccess.RUnlock
}

func (r *Router) openboxCloseRules() error {
	r.openboxRulesAccess.Lock()
	defer r.openboxRulesAccess.Unlock()
	r.openboxRulesClosed = true
	for _, rule := range r.rules {
		_ = rule.Close()
	}
	r.rules = nil
	return nil
}

// Resources which require network/device initialization are deliberately excluded.
// Only fully constructed rules are published; failure leaves the old rules intact.
func (r *Router) OpenboxPrepareRules(raw []option.Rule) (func(), func(), error) {
	if hasRule(raw, isProcessRule) && !r.needFindProcess {
		return nil, nil, E.New("new process matching requires core restart")
	}
	if hasRule(raw, isNeighborRule) && !r.needFindNeighbor {
		return nil, nil, E.New("new neighbor matching requires core restart")
	}
	next := make([]adapter.Rule, 0, len(raw))
	closeNext := func() {
		for _, rule := range next {
			_ = rule.Close()
		}
	}
	for i, options := range raw {
		if err := R.ValidateNoNestedRuleActions(options); err != nil {
			closeNext()
			return nil, nil, E.Cause(err, "route rule[", i, "]")
		}
		rule, err := R.NewRule(r.ctx, r.logger, options, false)
		if err != nil {
			closeNext()
			return nil, nil, E.Cause(err, "route rule[", i, "]")
		}
		next = append(next, rule)
		if err = rule.Start(); err != nil {
			closeNext()
			return nil, nil, E.Cause(err, "start route rule[", i, "]")
		}
	}
	var consumed atomic.Bool
	discard := func() {
		if consumed.CompareAndSwap(false, true) {
			closeNext()
		}
	}
	commit := func() {
		if !consumed.CompareAndSwap(false, true) {
			return
		}
		r.openboxRulesAccess.Lock()
		defer r.openboxRulesAccess.Unlock()
		if r.openboxRulesClosed {
			closeNext()
			return
		}
		old := r.rules
		r.rules = next
		// Readers finish matching before their rule-set references are released.
		for _, rule := range old {
			_ = rule.Close()
		}
	}
	return commit, discard, nil
}

func (r *Router) OpenboxValidateDNSRules(raw []option.DNSRule) error {
	if hasDNSRule(raw, isProcessDNSRule) && !r.needFindProcess {
		return E.New("new DNS process matching requires core restart")
	}
	if hasDNSRule(raw, isNeighborDNSRule) && !r.needFindNeighbor {
		return E.New("new DNS neighbor matching requires core restart")
	}
	return nil
}
