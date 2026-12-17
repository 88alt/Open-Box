package config

import "testing"

func TestOpenboxDomainUpstreamsAndPolicyKeysConfigParse(t *testing.T) {
	raw := []byte(`
dns:
  enable: true
  listen: 0.0.0.0:7853
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  default-nameserver:
    - udp://223.5.5.5:53
  direct-nameserver:
    - udp://223.5.5.5:53
  nameserver:
    - tcp://1.1.1.1:53#RULES
  nameserver-policy:
    "+.topip.sbs":
      - udp://223.5.5.5:53
    "rule-set:ob-local-dns": udp://127.0.0.1:53
  openbox-domain-upstreams:
    - DOMAIN-SUFFIX,topip.sbs
    - DOMAIN-SUFFIX,corp.internal
  openbox-dns-policy:
    local: false
    suppress-https: true
    local-domains:
      - DOMAIN-SUFFIX,corp.internal
rule-providers:
  ob-local-dns:
    type: inline
    behavior: domain
    payload:
      - "+.lan"
rules:
  - MATCH,DIRECT
`)
	rawCfg, err := UnmarshalRawConfig(raw)
	if err != nil {
		t.Fatalf("UnmarshalRawConfig: %v", err)
	}
	ruleProviders, err := parseRuleProviders(rawCfg)
	if err != nil {
		t.Fatalf("parseRuleProviders: %v", err)
	}
	dnsCfg, err := parseDNS(rawCfg, ruleProviders)
	if err != nil {
		t.Fatalf("parseDNS: %v", err)
	}
	if len(dnsCfg.OpenBoxDomainUpstreams) != 2 {
		t.Fatalf("expected 2 parsed OpenBoxDomainUpstreams rules, got %d", len(dnsCfg.OpenBoxDomainUpstreams))
	}
	if dnsCfg.OpenBoxDNSPolicy == nil {
		t.Fatal("expected non-nil OpenBoxDNSPolicy")
	}
	foundRuleSetKey := false
	for _, pol := range dnsCfg.NameServerPolicy {
		if pol.Domain == "rule-set:ob-local-dns" && pol.Matcher != nil {
			foundRuleSetKey = true
		}
	}
	if !foundRuleSetKey {
		t.Fatalf("expected rule-set:ob-local-dns policy to retain Domain key alongside Matcher, got %+v", dnsCfg.NameServerPolicy)
	}
}
