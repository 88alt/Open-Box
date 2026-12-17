package executor

import (
	"context"
	"fmt"
	"slices"

	"github.com/metacubex/mihomo/adapter/outboundgroup"
	"github.com/metacubex/mihomo/config"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/listener"
	"github.com/metacubex/mihomo/tunnel"
)

// ApplyOpenBoxPolicy changes a managed selector and its effective traffic/DNS
// rules while keeping the running proxy adapters, providers and listeners.
func ApplyOpenBoxPolicy(ctx context.Context, group, name string, payload []byte, changeEntry, changeTun bool) error {
	mux.Lock()
	defer mux.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if tunnel.Status() != tunnel.Running {
		return fmt.Errorf("managed tunnel is not running")
	}
	proxies := tunnel.Proxies()
	proxy, ok := proxies[group]
	if !ok {
		return fmt.Errorf("policy group not found")
	}
	selector, ok := proxy.Adapter().(*outboundgroup.Selector)
	if !ok {
		return fmt.Errorf("policy group is not a selector")
	}
	if !slices.ContainsFunc(selector.Proxies(), func(member C.Proxy) bool { return member.Name() == name }) {
		return fmt.Errorf("policy member not found")
	}
	providers := tunnel.RuleProviders()
	policy, err := config.ParseOpenBoxPolicy(payload, proxies, providers, changeEntry, changeTun)
	if err != nil {
		return err
	}
	inlineEntrySync := changeEntry && !changeTun
	if inlineEntrySync {
		if policy.Entry == nil {
			return fmt.Errorf("entry provider removal requires TUN update")
		}
		if !listener.CanSyncOpenBoxTunExcludeRule(policy.Entry.Name()) {
			return fmt.Errorf("managed TUN cannot update entry exclude rule in place")
		}
	}
	if policy.Entry != nil {
		if err := policy.Entry.Initial(); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	oldEntry := providers["ob-entry-direct"]
	if err := selector.Set(name); err != nil {
		return err
	}
	updateRules(policy.Rules, nil, policy.Providers)
	updateDNS(policy.DNS, policy.IPv6)
	if policy.Tun != nil {
		updateTun(policy.Tun)
	} else if inlineEntrySync {
		if !listener.SyncOpenBoxTunExcludeRule(policy.Entry) {
			return fmt.Errorf("managed TUN failed to sync entry exclude rule")
		}
	}
	if changeEntry && oldEntry != nil && oldEntry != policy.Entry {
		if closer, ok := oldEntry.(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}
	if !listener.GetTunConf().Enable || selector.Now() != name {
		return fmt.Errorf("managed TUN or policy is not ready")
	}
	return nil
}
