package sing_tun

import (
	"testing"

	LC "github.com/metacubex/mihomo/listener/config"
)

func TestSyncOpenBoxExcludeRuleRejectsUnreadyListener(t *testing.T) {
	var nilListener *Listener
	if nilListener.SyncOpenBoxExcludeRule(nil) {
		t.Fatalf("nil listener must reject sync update")
	}
	closed := &Listener{closed: true, options: LC.Tun{RouteExcludeAddressSet: []string{"ob-entry-direct"}}}
	if closed.SyncOpenBoxExcludeRule(nil) {
		t.Fatalf("closed listener must reject sync update")
	}
	noRedirect := &Listener{options: LC.Tun{RouteExcludeAddressSet: []string{"ob-entry-direct"}}}
	if noRedirect.SyncOpenBoxExcludeRule(nil) {
		t.Fatalf("listener without autoRedirect must reject sync update")
	}
}
