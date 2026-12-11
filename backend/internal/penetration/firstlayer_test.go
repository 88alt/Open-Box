package penetration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// 响应里的 firstLayer 就是部署时写进 config.meta.json 的那一份,原样回传(上游 v0.1.511 的口径)。
func TestMetaFirstLayerPassthrough(t *testing.T) {
	dir := t.TempDir()
	fl := map[string]any{
		"dnsMode": "dnsmasq", "dnsForward": "domains", "dnsForwardDomains": 5683,
		"nativeBypass":  map[string]any{"enabled": true, "sets": []any{"geoip-cn"}, "reason": "x", "via": "nft"},
		"entryMode":     map[string]any{"mode": "blacklist", "needSets": []any{}, "needCidrs": 0, "directAnswer": false},
		"policyClasses": map[string]any{"国内": "direct", "国外": "proxy"},
		"rejectQuic":    true, "sourceScopedFallback": true,
	}
	meta, _ := json.Marshal(map[string]any{"dnsMode": "dnsmasq", "firstLayer": fl})
	if err := os.WriteFile(filepath.Join(dir, "config.meta.json"), meta, 0o600); err != nil {
		t.Fatal(err)
	}
	got := MetaFirstLayer(dir)(context.Background())
	// 按 JSON 比(数字解出来是 float64、数组是 []any,值一样就算原样)
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(fl)
	if !reflect.DeepEqual(got, fl) && string(gotJSON) != string(wantJSON) {
		t.Fatalf("该原样回传: %s", gotJSON)
	}
	// 老部署的元数据只有 DNS 转发那几个键:原样返回,不补、不报错
	old, _ := json.Marshal(map[string]any{"firstLayer": map[string]any{"dnsMode": "dnsmasq", "dnsForward": "all"}})
	if err := os.WriteFile(filepath.Join(dir, "config.meta.json"), old, 0o600); err != nil {
		t.Fatal(err)
	}
	if got = MetaFirstLayer(dir)(context.Background()); len(got) != 2 || got["dnsForward"] != "all" {
		t.Fatalf("缺键时原样返回: %#v", got)
	}
	// 没有部署记录 / 元数据读不懂 / 没有 firstLayer:不带这个字段
	for _, body := range []string{"", "{", `{"dnsMode":"dnsmasq"}`} {
		if err := os.WriteFile(filepath.Join(dir, "config.meta.json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got = MetaFirstLayer(dir)(context.Background()); got != nil {
			t.Fatalf("不该带 firstLayer: %#v", got)
		}
	}
	if got = MetaFirstLayer(filepath.Join(dir, "none"))(context.Background()); got != nil {
		t.Fatalf("没有元数据时不该带: %#v", got)
	}
}

// 集合文件还是空占位(或根本没落盘)时不能报「已生效」:老版本就是这么误报的,
// 面板显示旁路开着,直连目标其实照样进内核。
func TestNativeBypassNotEnabledOnPlaceholder(t *testing.T) {
	small := writeSetFile(t, 128)
	for _, tc := range []struct {
		name string
		cfg  map[string]any
	}{
		{"占位集合", map[string]any{
			"inbounds": []any{map[string]any{"type": "tun", "route_exclude_address_set": []any{"obflip-byp-geoip-cn"}}},
			"route":    map[string]any{"rule_set": []any{map[string]any{"tag": "obflip-byp-geoip-cn", "type": "local", "path": small}}},
		}},
		{"文件没落盘", map[string]any{
			"inbounds": []any{map[string]any{"type": "tun", "route_exclude_address_set": []any{"obflip-byp-geoip-cn"}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := nativeBypassOf(tc.cfg, map[string]any{"directBypass": true})
			if got.Enabled || len(got.Sets) != 0 {
				t.Fatalf("不该算生效: %+v", got)
			}
			if !strings.Contains(got.Reason, "空占位") {
				t.Errorf("原因要说清: %q", got.Reason)
			}
		})
	}
}

// writeSetFile 造一份指定大小的规则集文件,返回路径。
func writeSetFile(t *testing.T, size int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "set.srs")
	if err := os.WriteFile(p, make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestQueryCarriesFirstLayerAndPreMatch(t *testing.T) {
	s := svc(t, proxies, nil)
	fl := map[string]any{"dnsMode": "hijack", "fakeIp": true}
	s.FirstLayer = func(context.Context) map[string]any { return fl }
	s.PreMatch = PreMatchVerdict
	r, err := s.Query(context.Background(), "chat.openai.com")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.FirstLayer, fl) {
		t.Fatalf("firstLayer 没进结果: %+v", r)
	}
	// 这份配置里没有「首包预判放行」规则(不带出口的 bypass):入口那一步没有可预判的,
	// 响应不带 preMatch,由前端按 firstLayer 的入口模式说(上游同样如此)
	if r.PreMatch != nil {
		t.Fatalf("没有预判规则时不该带 preMatch: %+v", r.PreMatch)
	}
	b, _ := json.Marshal(r)
	if !strings.Contains(string(b), `"firstLayer"`) {
		t.Fatalf("JSON 没带字段: %s", b)
	}
}
