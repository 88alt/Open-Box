package config

import (
	"fmt"
	"maps"

	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
)

const openBoxEntryProvider = "ob-entry-direct"

type OpenBoxPolicy struct {
	DNS       *DNS
	Rules     []C.Rule
	IPv6      bool
	Providers map[string]P.RuleProvider
	Entry     P.RuleProvider
	Tun       *General
}

// ParseOpenBoxPolicy reuses the running core's proxies and loaded providers.
// The panel supplies the DNS and routing sections of its generated config.
func ParseOpenBoxPolicy(payload []byte, proxies map[string]C.Proxy, providers map[string]P.RuleProvider, changeEntry, changeTun bool) (*OpenBoxPolicy, error) {
	raw, err := UnmarshalRawConfig(payload)
	if err != nil {
		return nil, err
	}
	if !raw.DNS.Enable || len(raw.Rule) == 0 {
		return nil, fmt.Errorf("missing managed DNS or routing rules")
	}
	parseIPV6(raw)
	result := &OpenBoxPolicy{IPv6: raw.IPv6, Providers: providers}
	if changeEntry {
		for name, mapping := range raw.RuleProvider {
			if name != openBoxEntryProvider || mapping["type"] != "file" || mapping["behavior"] != "ipcidr" {
				return nil, fmt.Errorf("invalid managed entry provider")
			}
		}
		parsed, err := parseRuleProviders(raw)
		if err != nil {
			return nil, err
		}
		result.Providers = maps.Clone(providers)
		result.Entry = parsed[openBoxEntryProvider]
		if result.Entry != nil {
			result.Providers[openBoxEntryProvider] = result.Entry
		} else {
			delete(result.Providers, openBoxEntryProvider)
		}
	}
	result.DNS, err = parseDNS(raw, result.Providers)
	if err != nil {
		return nil, err
	}
	result.Rules, err = parseRules(raw.Rule, proxies, result.Providers, nil, "rules")
	if err != nil {
		return nil, err
	}
	if changeTun {
		result.Tun = &General{}
		if err := parseTun(raw.Tun, result.DNS, result.Tun); err != nil {
			return nil, err
		}
	}
	return result, nil
}
