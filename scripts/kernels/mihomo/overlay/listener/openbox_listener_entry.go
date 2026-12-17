package listener

import P "github.com/metacubex/mihomo/constant/provider"

// CanSyncOpenBoxTunExcludeRule reports whether the running TUN listener can
// synchronously update the named exclude rule provider without recreating TUN.
func CanSyncOpenBoxTunExcludeRule(name string) bool {
	tunMux.Lock()
	defer tunMux.Unlock()
	if tunLister == nil {
		return false
	}
	return tunLister.CanSyncOpenBoxExcludeRule(name)
}

// SyncOpenBoxTunExcludeRule synchronously applies an updated exclude rule
// provider to the running TUN listener without recreating the TUN interface.
func SyncOpenBoxTunExcludeRule(ruleProvider P.RuleProvider) bool {
	tunMux.Lock()
	defer tunMux.Unlock()
	if tunLister == nil {
		return false
	}
	return tunLister.SyncOpenBoxExcludeRule(ruleProvider)
}
