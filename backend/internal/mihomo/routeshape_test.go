package mihomo

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const mrsHeader = "\x28\xb5\x2f\xfd\x00"

func TestRouteShapeDecodesMRSProvider(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geosite-private.mrs")
	if err := os.WriteFile(path, []byte(mrsHeader), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"rules": []any{"RULE-SET,geosite-private,DIRECT"},
		"rule-providers": map[string]any{
			"geosite-private": map[string]any{"path": path, "behavior": "domain", "format": "mrs"},
		},
	}
	called := false
	shape, err := RouteShapeWithDecoder(context.Background(), cfg, dir, func(_ context.Context, format string, body []byte) ([]byte, error) {
		called = true
		if format != "mrs" || string(body) != mrsHeader {
			t.Fatalf("decoder got %q %q", format, body)
		}
		return []byte("+.private.test\n"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("mrs 规则集没有走解码器")
	}
	sets := shape["route"].(map[string]any)["rule_set"].([]any)
	if len(sets) != 1 {
		t.Fatalf("rule_set = %v", sets)
	}
	set := sets[0].(map[string]any)
	if set["tag"] != "geosite-private" || set["type"] != "inline" {
		t.Fatalf("set = %v", set)
	}
	if got := set["rules"].([]any); !reflect.DeepEqual(got, []any{map[string]any{"domain_suffix": []any{"private.test"}}}) {
		t.Fatalf("解码后的规则 = %v", got)
	}
	// 没接解码器时仍是「配置里没有规则集」,不能把二进制当文本读。
	shape, err = RouteShape(cfg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if sets := shape["route"].(map[string]any)["rule_set"].([]any); len(sets) != 0 {
		t.Fatalf("没有解码器时不该登记 mrs: %v", sets)
	}
}

func TestRouteShapeMapsGeoRulesToLibrary(t *testing.T) {
	cfg := map[string]any{
		"rules": []any{
			"GEOIP,CN,DIRECT",
			"GEOSITE,private,DIRECT",
			"GEOSITE,netflix,代理",
			"MATCH,代理",
		},
		"proxy-groups": []any{map[string]any{"name": "代理", "type": "selector"}},
	}
	var asked []string
	geo := func(_ context.Context, tag string) []any {
		asked = append(asked, tag)
		switch tag {
		case "geoip-cn":
			return []any{map[string]any{"ip_cidr": []any{"1.2.3.0/24"}}}
		case "geosite-private":
			return []any{map[string]any{"domain_suffix": []any{"lan"}}}
		}
		return nil // geosite-netflix:规则库里没有这个分类
	}
	shape, err := RouteShapeWithSets(context.Background(), cfg, "", nil, geo)
	if err != nil {
		t.Fatal(err)
	}
	route := shape["route"].(map[string]any)
	// 规则本身必须翻成真实规则集名,而不是「mihomo 规则类型 GEOIP 还不能推算」这种假集合。
	want := []any{
		map[string]any{"rule_set": []any{"geoip-cn"}, "outbound": "DIRECT"},
		map[string]any{"rule_set": []any{"geosite-private"}, "outbound": "DIRECT"},
		map[string]any{"rule_set": []any{"geosite-netflix"}, "outbound": "代理"},
	}
	if got := route["rules"].([]any); !reflect.DeepEqual(got, want) {
		t.Fatalf("rules = %v", got)
	}
	// 补登记:规则库有的才登记,没有的留给推算层报「配置里没有规则集 geosite-netflix」。
	sets := map[string]map[string]any{}
	for _, e := range route["rule_set"].([]any) {
		m := e.(map[string]any)
		sets[m["tag"].(string)] = m
	}
	if len(sets) != 2 || sets["geoip-cn"] == nil || sets["geosite-private"] == nil {
		t.Fatalf("rule_set = %v", route["rule_set"])
	}
	if _, ok := sets["geosite-netflix"]; ok {
		t.Fatalf("规则库没有的分类不该登记: %v", sets)
	}
	if !reflect.DeepEqual(sets["geoip-cn"]["rules"], []any{map[string]any{"ip_cidr": []any{"1.2.3.0/24"}}}) {
		t.Fatalf("geoip-cn 的规则 = %v", sets["geoip-cn"]["rules"])
	}
	if !reflect.DeepEqual(asked, []string{"geoip-cn", "geosite-private", "geosite-netflix"}) {
		t.Fatalf("问规则库的顺序 = %v", asked)
	}

	// 没接规则库时不补登记,规则仍然指向真实集合名(推算会明确说缺哪个)。
	plain, err := RouteShape(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	if sets := plain["route"].(map[string]any)["rule_set"].([]any); len(sets) != 0 {
		t.Fatalf("没接规则库不该补登记: %v", sets)
	}
}

func TestRouteShapeSkipsProviderBackedGeoSet(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geoip-cn.txt")
	if err := os.WriteFile(path, []byte("1.2.3.0/24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"rules": []any{"GEOIP,CN,DIRECT", "MATCH,DIRECT"},
		"rule-providers": map[string]any{
			"geoip-cn": map[string]any{"path": path, "behavior": "ipcidr", "format": "text"},
		},
	}
	asked := 0
	shape, err := RouteShapeWithSets(context.Background(), cfg, dir, nil, func(context.Context, string) []any {
		asked++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked != 0 {
		t.Fatalf("已在 provider 里的集合不该再问规则库,问了几次 %d", asked)
	}
	if sets := shape["route"].(map[string]any)["rule_set"].([]any); len(sets) != 1 {
		t.Fatalf("rule_set = %v", sets)
	}
}

// 规则库里没有 geoip-private / geosite-private 时,这两个内建分类也要能算:
// 真机第一版补丁就卡在「配置里没有规则集 geoip-private」,而它们本来不需要数据文件。
func TestRouteShapeFallsBackToNativePrivateSets(t *testing.T) {
	cfg := map[string]any{
		"rules": []any{
			"GEOIP,private,DIRECT",
			"GEOSITE,private,DIRECT",
			"GEOIP,cn,DIRECT",
			"MATCH,DIRECT",
		},
	}
	// 规则库一份都没有:全都返回 nil。
	shape, err := RouteShapeWithSets(context.Background(), cfg, "", nil, func(context.Context, string) []any { return nil })
	if err != nil {
		t.Fatal(err)
	}
	route := shape["route"].(map[string]any)
	sets := map[string]map[string]any{}
	for _, e := range route["rule_set"].([]any) {
		m := e.(map[string]any)
		sets[m["tag"].(string)] = m
	}
	if !reflect.DeepEqual(sets["geoip-private"]["rules"], []any{map[string]any{"ip_is_private": true}}) {
		t.Fatalf("geoip-private 的规则 = %v", sets["geoip-private"])
	}
	if _, ok := sets["geosite-private"]; !ok {
		t.Fatalf("geosite-private 应该按内建域名后缀登记: %v", sets)
	}
	// 真实分类去查了规则库、库里也没有:仍然不登记,让推算明确报缺哪个集合(不猜成没命中)。
	if _, ok := sets["geoip-cn"]; ok {
		t.Fatalf("规则库没有的 geoip-cn 不该凭空登记: %v", sets)
	}
}

func TestDNSShapeTranslatesMihomoPolicy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geosite-private.txt")
	if err := os.WriteFile(path, []byte("+.private.test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"dns": map[string]any{
			"enhanced-mode":       "fake-ip",
			"fake-ip-filter-mode": "rule",
			"fake-ip-filter":      []any{"RULE-SET,geosite-cn,real-ip", "MATCH,fake-ip"},
			"nameserver":          []any{"udp://223.5.5.5:53"},
			"nameserver-policy": map[string]any{
				"+.baidu.com":              "udp://223.5.5.5:53",
				"rule-set:geosite-private": "udp://1.1.1.1:53#RULES,disable-ipv6=true",
			},
		},
		"proxy-groups": []any{map[string]any{"name": "其他", "type": "selector"}},
		"rule-providers": map[string]any{
			"geosite-private": map[string]any{"path": path, "behavior": "domain", "format": "text"},
		},
	}
	shape, err := DNSShape(context.Background(), cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	dns := shape["dns"].(map[string]any)
	if dns["final"] != "dns-direct" {
		t.Fatalf("final = %v", dns["final"])
	}
	servers := map[string]map[string]any{}
	for _, e := range dns["servers"].([]any) {
		m := e.(map[string]any)
		servers[m["tag"].(string)] = m
	}
	if _, ok := servers["dns-direct"]; !ok {
		t.Fatalf("没有直连解析器: %v", servers)
	}
	// 上游 v0.1.511 在 mihomo 下不给 detour(`#RULES` 是「按分流规则走」),也不给 port
	if p, ok := servers["dns-proxy"]; !ok {
		t.Fatalf("没有代理解析器: %v", servers)
	} else if _, has := p["detour"]; has {
		t.Fatalf("代理解析器不该有 detour: %v", p)
	}
	if _, ok := servers["dns-fakeip"]; ok {
		t.Fatalf("fake-ip-filter 单独成表,不该再有 dns-fakeip 解析器: %v", servers)
	}
	var suffix, ruleSet, fake int
	for _, e := range dns["rules"].([]any) {
		m := e.(map[string]any)
		if v, ok := m["domain_suffix"].([]any); ok && len(v) == 1 && v[0] == "baidu.com" && m["server"] == "dns-direct" {
			suffix++
			if m["ruleKey"] != "+.baidu.com" {
				t.Fatalf("规则没带 ruleKey: %v", m)
			}
		}
		if v, ok := m["rule_set"].([]any); ok && len(v) == 1 && v[0] == "geosite-private" && m["server"] == "dns-proxy" {
			ruleSet++
		}
	}
	for _, e := range dns["fakeip_rules"].([]any) {
		if m, ok := e.(map[string]any); ok && m["action"] == "fake-ip" {
			fake++
		}
	}
	if suffix != 1 || ruleSet != 1 || fake == 0 {
		t.Fatalf("规则不对: suffix=%d ruleSet=%d fake=%d rules=%v fakeip=%v", suffix, ruleSet, fake, dns["rules"], dns["fakeip_rules"])
	}
	sets := shape["route"].(map[string]any)["rule_set"].([]any)
	if len(sets) != 1 {
		t.Fatalf("DNS 推算没有登记规则集: %v", sets)
	}
}

func TestDNSShapeRequiresDNS(t *testing.T) {
	if _, err := DNSShape(context.Background(), map[string]any{}, "", nil); err == nil {
		t.Fatal("没有 dns 段应报错")
	}
}
