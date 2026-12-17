package sing_tun

import (
	P "github.com/metacubex/mihomo/constant/provider"
	"golang.org/x/exp/slices"
)

// CanSyncOpenBoxExcludeRule reports whether an already-registered
// route-exclude-address-set provider can be updated in place without recreating TUN.
func (l *Listener) CanSyncOpenBoxExcludeRule(name string) bool {
	if l == nil || l.closed || l.autoRedirect == nil || name == "" {
		return false
	}
	return slices.Contains(l.options.RouteExcludeAddressSet, name)
}

// SyncOpenBoxExcludeRule synchronously updates an already-registered
// route-exclude-address-set provider in place without recreating TUN.
func (l *Listener) SyncOpenBoxExcludeRule(ruleProvider P.RuleProvider) bool {
	if ruleProvider == nil || !l.CanSyncOpenBoxExcludeRule(ruleProvider.Name()) {
		return false
	}
	l.updateRule(ruleProvider, true, true)
	return true
}
