package clientapp

// 地区分流(档案 shareRegions)和路由器标识(档案 serverInfo)的保存校验。
// 校验规则与文案对齐上游 v0.1.462/511 的 validateShareRegions / validateServerInfo;
// shareRegions 只校验不规整(511 原样落库,读取时再换算)。serverInfo 返回去空白后的补丁字段。

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	MaxShareGroups   = 12
	MaxRulesPerGroup = 200

	maxGroupName = 30
	maxGroupDesc = 120
	maxRuleURL   = 2048

	MaxServerName   = 40
	MaxIconSVGBytes = 64 << 10
)

var (
	groupIDRe      = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
	regionRe       = regexp.MustCompile(`^[A-Z]{2}$`)
	regionEmptyRe  = regexp.MustCompile(`^([A-Z]{2})?$`)
	geoRe          = regexp.MustCompile(`^[a-z0-9!@._-]{1,80}$`)
	domainRe       = regexp.MustCompile(`^[A-Za-z0-9*_.-]{1,253}$`)
	ruleURLRe      = regexp.MustCompile(`(?i)^https?://\S+$`)
	iconCodeRe     = regexp.MustCompile(`^[A-Za-z0-9:._-]{0,80}$`)
	ruleTypes      = []string{"geosite", "geoip", "domain", "domainSuffix", "domainKeyword", "ipcidr", "ruleUrl"}
	actions        = []string{"direct", "proxy"}
	dnsProtos      = []string{"udp", "tcp", "tls"}
)

func oneOf(s string, list []string) bool {
	for _, x := range list {
		if s == x {
			return true
		}
	}
	return false
}

func hasControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// NormalizeShareRegions 校验 shareRegions;511 只校验、不规整,原样返回补丁内容。
func NormalizeShareRegions(v any) ([]any, error) {
	if err := validateShareRegions(v); err != nil {
		return nil, err
	}
	return v.([]any), nil
}

func legacyShareName(m map[string]any) string {
	for _, loc := range []string{"zh-CN", "zh-TW", "en"} {
		if x, ok := m[loc].(string); ok && strings.TrimSpace(x) != "" {
			return strings.TrimSpace(x)
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if x, ok := m[k].(string); ok && strings.TrimSpace(x) != "" {
			return strings.TrimSpace(x)
		}
	}
	return ""
}

func validateShareRegions(input any) error {
	arr, ok := input.([]any)
	if !ok {
		return errors.New("shareRegions must be an array")
	}
	if len(arr) > MaxShareGroups {
		return fmt.Errorf("shareRegions allows at most %d groups", MaxShareGroups)
	}
	if len(arr) == 0 {
		return nil
	}
	for _, e := range arr {
		if _, ok := e.(map[string]any); !ok {
			return errors.New("shareRegions entries must be objects")
		}
	}
	ids := map[string]bool{}
	claimed := map[string]string{}
	defaults := 0
	for _, e := range arr {
		g := e.(map[string]any)
		id, ok := g["id"].(string)
		if !ok || !groupIDRe.MatchString(id) {
			return errors.New("shareRegions[].id must match /^[a-z0-9_-]{1,32}$/")
		}
		if ids[id] {
			return fmt.Errorf("shareRegions[].id duplicated: %s", id)
		}
		ids[id] = true

		name := ""
		if s, ok := g["name"].(string); ok {
			name = strings.TrimSpace(s)
		} else if m, ok := g["name"].(map[string]any); ok {
			name = legacyShareName(m)
		}
		if name == "" {
			return fmt.Errorf("shareRegions[%s].name is required", id)
		}
		if utf8.RuneCountInString(name) > maxGroupName {
			return fmt.Errorf("shareRegions[%s].name must be <= %d chars", id, maxGroupName)
		}
		desc := ""
		if s, ok := g["description"].(string); ok {
			desc = strings.TrimSpace(s)
		}
		if utf8.RuneCountInString(desc) > maxGroupDesc {
			return fmt.Errorf("shareRegions[%s].description must be <= %d chars", id, maxGroupDesc)
		}

		regionsRaw, ok := g["regions"].([]any)
		if !ok {
			return fmt.Errorf("shareRegions[%s].regions must be ISO 3166-1 alpha-2 codes", id)
		}
		regions := make([]string, 0, len(regionsRaw))
		for _, it := range regionsRaw {
			s, ok := it.(string)
			if !ok || !regionRe.MatchString(s) {
				return fmt.Errorf("shareRegions[%s].regions must be ISO 3166-1 alpha-2 codes", id)
			}
			regions = append(regions, s)
		}

		outside := false
		if raw, has := g["regionMatch"]; has && raw != nil {
			if s, ok := raw.(string); !ok || (s != "inside" && s != "outside") {
				return errors.New("shareRegions[].regionMatch must be inside or outside")
			} else if s == "outside" {
				outside = true
			}
		}
		if outside && len(regions) == 0 {
			return fmt.Errorf("shareRegions[%s] is used outside its regions, so it needs at least one region", id)
		}
		if !outside {
			for _, r := range regions {
				if other, taken := claimed[r]; taken {
					return fmt.Errorf("region %s is in both %s and %s", r, other, id)
				}
				claimed[r] = id
			}
		}
		if raw, has := g["default"]; has && raw != nil {
			b, ok := raw.(bool)
			if !ok {
				return errors.New("shareRegions[].default must be a boolean")
			}
			if b {
				defaults++
			}
		}
		ca, ok := g["catchAll"].(string)
		if !ok || !oneOf(ca, actions) {
			return fmt.Errorf("shareRegions[%s].catchAll must be one of direct, proxy", id)
		}
		inCN := oneOfStr(regions, "CN")
		if outside {
			inCN = !inCN
		}
		if err := validateShareGroupDNS(id, g["dns"], inCN); err != nil {
			return err
		}
		rulesRaw, ok := g["rules"].([]any)
		if !ok || len(rulesRaw) > MaxRulesPerGroup {
			return fmt.Errorf("shareRegions[%s].rules must be an array (<= %d)", id, MaxRulesPerGroup)
		}
		for _, re := range rulesRaw {
			r, ok := re.(map[string]any)
			if !ok {
				return fmt.Errorf("shareRegions[%s].rules entries must be objects", id)
			}
			typ, _ := r["type"].(string)
			if !oneOf(typ, ruleTypes) {
				return fmt.Errorf("shareRegions[%s].rules[].type must be one of %s", id, strings.Join(ruleTypes, ", "))
			}
			action, _ := r["action"].(string)
			if !oneOf(action, actions) {
				return fmt.Errorf("shareRegions[%s].rules[].action must be one of %s", id, strings.Join(actions, ", "))
			}
			rawVal, hasVal := r["value"]
			val := ""
			if s, ok := rawVal.(string); ok {
				val = strings.TrimSpace(s)
			}
			if !validRuleValue(typ, val) {
				quoted := "undefined"
				if hasVal {
					if b, err := json.Marshal(rawVal); err == nil {
						quoted = string(b)
					}
				}
				return fmt.Errorf("shareRegions[%s] has an invalid %s rule: %s", id, typ, quoted)
			}
		}
	}
	if defaults != 1 {
		return errors.New("shareRegions needs exactly one default group (used when no region matches)")
	}
	return nil
}

func oneOfStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func validDnsUpstream(server string) bool {
	s := strings.TrimSpace(server)
	if s == "" {
		return false
	}
	a, err := netip.ParseAddr(s)
	if err != nil || a.Zone() != "" || a.IsUnspecified() {
		return false
	}
	return true
}

func validDnsPortVal(v any) bool {
	switch n := v.(type) {
	case int:
		return n >= 1 && n <= 65535
	case float64:
		return n == math.Trunc(n) && n >= 1 && n <= 65535
	case int64:
		return n >= 1 && n <= 65535
	}
	return false
}

type dnsHead struct {
	server any
	proto  any
	port   any
}

func shareDNSDefaults(inCN bool) (direct, proxy dnsHead) {
	direct = dnsHead{server: "wan", proto: "udp", port: 53}
	if inCN {
		proxy = dnsHead{server: "1.1.1.1", proto: "tcp", port: 53}
	} else {
		proxy = dnsHead{server: "wan", proto: "udp", port: 53}
	}
	return
}

func dnsFallbackProto(side string) string {
	if side == "proxy" {
		return "tcp"
	}
	return "udp"
}

func makeDNSHead(d map[string]any, side string, def dnsHead) dnsHead {
	if d == nil {
		return def
	}
	s, ok := d[side].(string)
	if !ok || strings.TrimSpace(s) == "" {
		return def
	}
	h := dnsHead{server: strings.TrimSpace(s), proto: dnsFallbackProto(side), port: 53}
	if raw, has := d[side+"Protocol"]; has && raw != nil {
		h.proto = raw
	}
	if raw, has := d[side+"Port"]; has && raw != nil {
		h.port = raw
	}
	if h.server == "wan" {
		h.proto, h.port = "udp", 53
	}
	return h
}

func makeDNSExtras(d map[string]any, side string) []dnsHead {
	out := []dnsHead{}
	if d == nil {
		return out
	}
	arr, ok := d[side+"Extras"].([]any)
	if !ok {
		return out
	}
	for _, it := range arr {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		s, ok := m["server"].(string)
		if !ok || strings.TrimSpace(s) == "" {
			continue
		}
		h := dnsHead{server: strings.TrimSpace(s), proto: dnsFallbackProto(side), port: 53}
		if raw, has := m["protocol"]; has && raw != nil {
			h.proto = raw
		}
		if raw, has := m["port"]; has && raw != nil {
			h.port = raw
		}
		if h.server == "wan" {
			h.proto, h.port = "udp", 53
		}
		out = append(out, h)
	}
	return out
}

func validateShareGroupDNS(id string, raw any, inCN bool) error {
	d, isObj := raw.(map[string]any)
	if !isObj || d == nil {
		return nil // 非对象按默认值处理(462 normalizeShareGroupDns)
	}
	defDirect, defProxy := shareDNSDefaults(inCN)
	if _, hasD := d["direct"]; !hasD {
		if _, hasP := d["proxy"]; !hasP {
			resolver := ""
			if s, ok := d["directResolver"].(string); ok {
				resolver = strings.TrimSpace(s)
			}
			if resolver == "" {
				return nil
			}
			d = map[string]any{"direct": resolver, "directProtocol": "udp", "directPort": 53}
		}
	}
	for _, side := range []string{"direct", "proxy"} {
		def := defDirect
		if side == "proxy" {
			def = defProxy
		}
		head := makeDNSHead(d, side, def)
		extras := makeDNSExtras(d, side)
		if len(extras) > 3 {
			return fmt.Errorf("shareRegions[%s].dns.%sExtras allows at most %d backups", id, side, 3)
		}
		entries := append([]dnsHead{head}, extras...)
		for _, e := range entries {
			srv, _ := e.server.(string)
			if srv == "wan" {
				continue
			}
			if !validDnsUpstream(srv) {
				q, _ := json.Marshal(e.server)
				return fmt.Errorf("shareRegions[%s].dns.%s must be an IP address or the system DNS: %s", id, side, string(q))
			}
			p, _ := e.proto.(string)
			if !oneOf(p, dnsProtos) {
				return fmt.Errorf("shareRegions[%s].dns.%s protocol must be udp, tcp or tls", id, side)
			}
			if !validDnsPortVal(e.port) {
				return fmt.Errorf("shareRegions[%s].dns.%s port must be 1-65535", id, side)
			}
		}
		seen := map[string]bool{}
		for _, e := range entries {
			key := fmt.Sprint(e.server)
			if seen[key] {
				return fmt.Errorf("shareRegions[%s].dns.%s lists the same upstream twice", id, side)
			}
			seen[key] = true
		}
		if side == "proxy" && inCN {
			for _, e := range entries {
				if e.server == "wan" {
					return fmt.Errorf("shareRegions[%s]: a group for Mainland China cannot use the system DNS on the proxy side (it is polluted for foreign domains)", id)
				}
			}
		}
	}
	return nil
}

// validRuleValue 与前端 ShareRegionEditDialog 的 ruleValueOk 同一套。
func validRuleValue(typ, v string) bool {
	switch typ {
	case "geosite", "geoip":
		return geoRe.MatchString(v)
	case "ipcidr":
		return isIPOrCIDR(v)
	case "ruleUrl":
		return len(v) <= maxRuleURL && ruleURLRe.MatchString(v) && !hasControl(v)
	}
	return domainRe.MatchString(v)
}

// isIPOrCIDR 接受单个 IP 或 IP/前缀长度;不收带区域的地址(fe80::1%eth0),前缀只收纯数字。
func isIPOrCIDR(raw string) bool {
	addr, prefix, hasPrefix := strings.Cut(raw, "/")
	ip, err := netip.ParseAddr(addr)
	if err != nil || ip.Zone() != "" {
		return false
	}
	if !hasPrefix {
		return true
	}
	if prefix == "" || len(prefix) > 3 {
		return false
	}
	n := 0
	for _, r := range prefix {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
	}
	return n <= ip.BitLen()
}

// NormalizeServerInfo 校验 serverInfo 并返回去首尾空白后的补丁字段(整份覆盖由调用方合并)。
func NormalizeServerInfo(v any) (map[string]any, error) {
	m, ok := v.(map[string]any)
	if !ok || m == nil {
		return nil, errors.New("serverInfo must be an object")
	}
	allowed := map[string]bool{"name": true, "icon": true, "iconSvg": true, "region": true}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !allowed[k] {
			return nil, fmt.Errorf("serverInfo.%s is not allowed", k)
		}
	}
	if x, has := m["name"]; has {
		s, ok := x.(string)
		if !ok || utf8.RuneCountInString(strings.TrimSpace(s)) > MaxServerName {
			return nil, fmt.Errorf("serverInfo.name must be a string (<= %d chars)", MaxServerName)
		}
	}
	if x, has := m["icon"]; has {
		s, ok := x.(string)
		if !ok || !iconCodeRe.MatchString(s) {
			return nil, errors.New("serverInfo.icon must be an icon code")
		}
	}
	if x, has := m["iconSvg"]; has {
		s, ok := x.(string)
		if !ok || len(s) > MaxIconSVGBytes || (s != "" && !strings.HasPrefix(strings.TrimLeft(s, " \t\r\n"), "<svg")) {
			return nil, fmt.Errorf("serverInfo.iconSvg must be SVG markup (<= %d chars)", MaxIconSVGBytes)
		}
	}
	if x, has := m["region"]; has {
		s, ok := x.(string)
		if !ok || !regionEmptyRe.MatchString(s) {
			return nil, errors.New("serverInfo.region must be a two-letter country code or empty")
		}
	}
	out := map[string]any{}
	for _, k := range []string{"name", "icon", "iconSvg", "region"} {
		if x, has := m[k]; has {
			s := x.(string)
			if k == "iconSvg" {
				out[k] = s
			} else {
				out[k] = strings.TrimSpace(s)
			}
		}
	}
	return out, nil
}
