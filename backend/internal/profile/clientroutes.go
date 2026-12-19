package profile

import (
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

var (
	clientRouteIDRe     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
	clientRouteMACRe    = regexp.MustCompile(`^([0-9a-f]{2}:){5}[0-9a-f]{2}$`)
	clientRouteDigitsRe = regexp.MustCompile(`^\d+$`)
)

// checkClientRoutes 对应上游 validateClientRoutes（panel/server/api/profile.mjs）:
// 终端的来源 IP / 网段与 MAC 格式、id/名称/开关/匹配方式、bypass/admit 互斥及出站必填。
func checkClientRoutes(p map[string]any) error {
	raw, ok := p["clientRoutes"]
	if !ok {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		return fmt.Errorf("clientRoutes must be an array")
	}
	ids := map[string]bool{}
	for _, item := range list {
		r, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("clientRoutes entries must be objects")
		}
		id, _ := r["id"].(string)
		if !clientRouteIDRe.MatchString(id) {
			return fmt.Errorf("clientRoutes[].id must match /^[A-Za-z0-9_-]{1,40}$/")
		}
		if ids[id] {
			return fmt.Errorf("clientRoutes[].id duplicated: %s", id)
		}
		ids[id] = true
		if v, has := r["enabled"]; has {
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("clientRoutes[].enabled must be a boolean")
			}
		}
		name, isStr := r["name"].(string)
		if !isStr || strings.TrimSpace(name) == "" || len([]rune(name)) > 40 {
			return fmt.Errorf("clientRoutes[].name must be a non-empty string (<= 40 chars)")
		}
		if v, has := r["match"]; has {
			s, isStr := v.(string)
			if !isStr || (s != "ip" && s != "mac") {
				return fmt.Errorf("clientRoutes[].match must be ip or mac")
			}
		}
		sources, sourcesOK := r["sources"]
		if sourcesOK {
			list, ok := sources.([]any)
			if !ok {
				return fmt.Errorf("clientRoutes[].sources must be an array of strings")
			}
			for _, it := range list {
				if _, ok := it.(string); !ok {
					return fmt.Errorf("clientRoutes[].sources must be an array of strings")
				}
			}
		}
		macs, macsOK := r["macs"]
		if macsOK {
			list, ok := macs.([]any)
			if !ok {
				return fmt.Errorf("clientRoutes[].macs must be an array of strings")
			}
			for _, it := range list {
				if _, ok := it.(string); !ok {
					return fmt.Errorf("clientRoutes[].macs must be an array of strings")
				}
			}
		}
		bypass := false
		if v, has := r["bypass"]; has {
			b, ok := v.(bool)
			if !ok {
				return fmt.Errorf("clientRoutes[].bypass must be a boolean")
			}
			bypass = b
		}
		admit := false
		if v, has := r["admit"]; has {
			b, ok := v.(bool)
			if !ok {
				return fmt.Errorf("clientRoutes[].admit must be a boolean")
			}
			admit = b
		}
		if bypass && admit {
			return fmt.Errorf("clientRoutes[] cannot be both bypass and admit")
		}
		if list, _ := sources.([]any); list != nil {
			for _, it := range list {
				if !clientRouteValidIPOrCIDR(it.(string)) {
					return fmt.Errorf("clientRoutes[].sources contains an invalid IP/CIDR: %s", it)
				}
			}
		}
		if list, _ := macs.([]any); list != nil {
			for _, it := range list {
				if !clientRouteValidMAC(it.(string)) {
					return fmt.Errorf("clientRoutes[].macs contains an invalid MAC: %s", it)
				}
			}
		}
		match, _ := r["match"].(string)
		if match == "" {
			if bypass || admit {
				if l, ok := macs.([]any); ok && len(l) > 0 {
					match = "mac"
				}
			}
			if match == "" {
				match = "ip"
			}
		}
		if match == "mac" {
			if l, ok := macs.([]any); !ok || len(l) == 0 {
				return fmt.Errorf("clientRoutes[].macs must be a non-empty array when matching by MAC")
			}
		} else if l, ok := sources.([]any); !ok || len(l) == 0 {
			return fmt.Errorf("clientRoutes[].sources must be a non-empty array of strings")
		}
		if !bypass && !admit {
			o, isStr := r["outbound"].(string)
			if !isStr || strings.TrimSpace(o) == "" {
				return fmt.Errorf("clientRoutes[].outbound must be a non-empty string")
			}
		}
	}
	return nil
}

func clientRouteValidIPOrCIDR(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	parts := strings.Split(s, "/")
	if len(parts) > 2 {
		return false
	}
	addr, err := netip.ParseAddr(parts[0])
	if err != nil || addr.Zone() != "" {
		return false
	}
	if addr.Is4() {
		if len(parts) == 1 {
			return true
		}
		if !clientRouteDigitsRe.MatchString(parts[1]) {
			return false
		}
		n, err := strconv.Atoi(parts[1])
		return err == nil && n >= 0 && n <= 32
	}
	if addr.Is6() {
		if len(parts) == 1 {
			return true
		}
		if !clientRouteDigitsRe.MatchString(parts[1]) {
			return false
		}
		n, err := strconv.Atoi(parts[1])
		return err == nil && n >= 0 && n <= 128
	}
	return false
}

func clientRouteValidMAC(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "-", ":")
	return clientRouteMACRe.MatchString(s)
}
