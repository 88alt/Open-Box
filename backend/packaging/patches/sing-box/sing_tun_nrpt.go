package tun

import (
	"encoding/json"
	"net/netip"
	"strings"
)

// PowerShell normalizes the effective Windows policy into these string arrays.
// Only explicit namespaces qualify; a catch-all must not disable strict DNS.
type openboxNRPTPolicy struct {
	Namespaces          []string `json:"namespaces"`
	Servers             []string `json:"servers"`
	DirectAccessServers []string `json:"directAccessServers"`
}

func openboxNRPTAddresses(data []byte) ([]netip.Addr, error) {
	var policies []openboxNRPTPolicy
	if err := json.Unmarshal(data, &policies); err != nil {
		return nil, err
	}
	seen := make(map[netip.Addr]bool)
	var result []netip.Addr
	for _, p := range policies {
		scoped := false
		for _, namespace := range p.Namespaces {
			n := strings.TrimSpace(namespace)
			if n != "" && n != "." && n != "*" {
				scoped = true
			}
		}
		if !scoped {
			continue
		}
		for _, text := range append(p.Servers, p.DirectAccessServers...) {
			address, err := netip.ParseAddr(strings.TrimSpace(text))
			if err != nil || address.IsUnspecified() || address.IsMulticast() {
				continue
			}
			address = address.Unmap()
			if address == netip.AddrFrom4([4]byte{255, 255, 255, 255}) || seen[address] {
				continue
			}
			seen[address] = true
			result = append(result, address)
		}
	}
	return result, nil
}
