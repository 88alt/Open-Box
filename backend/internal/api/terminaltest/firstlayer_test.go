package terminaltest

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
)

// 期望值人工推算。配置用 JSON 文本写,和真实 config.json 同形。
func cfgOf(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// withSets 给配置补上规则集登记,openbox_filled 标记「这个集合确实装着网段」(mihomo 形状的登记;
// sing-box 形状是 path 指向真实 .srs,内容判断走文件大小)。不补登记时按「空占位」算,
// 因为 route_exclude_address_set 引用一个没登记的集合,那份配置本身跑不起来。
func withSets(t *testing.T, base string, tags ...string) map[string]any {
	t.Helper()
	cfg := cfgOf(t, base)
	if len(tags) == 0 {
		return cfg
	}
	list := make([]any, 0, len(tags))
	for _, tag := range tags {
		list = append(list, map[string]any{"tag": tag, mihomo.FilledSetKey: true})
	}
	route, _ := cfg["route"].(map[string]any)
	if route == nil {
		route = map[string]any{}
		cfg["route"] = route
	}
	route["rule_set"] = list
	return cfg
}

func TestNativeBypassFromConfig(t *testing.T) {

	wrap := func(exclude string) string {
		return `{"inbounds":[{"type":"tun","route_exclude_address_set":` + exclude + `}]}`
	}
	cases := []struct {
		name string
		base string
		sets []string // 规则集登记(有内容)
		on   bool
		want []string
	}{
		{"整份集合原样", wrap(`["geoip-cn","geoip-private"]`), []string{"geoip-cn", "geoip-private"}, true, []string{"geoip-cn", "geoip-private"}},
		{"热切换裁剪名还原成原名", wrap(`["obflip-byp-geoip-us"]`), []string{"geoip-us"}, true, []string{"geoip-us"}},
		{"热切换裁剪名连登记也带前缀", wrap(`["obflip-byp-geoip-us"]`), []string{"obflip-byp-geoip-us"}, true, []string{"geoip-us"}},
		{"两种混着、保序", wrap(`["geoip-cn","obflip-byp-geoip-us"]`), []string{"geoip-cn", "geoip-us"}, true, []string{"geoip-cn", "geoip-us"}},
		{"没有这个键", `{"inbounds":[{"type":"tun"}]}`, nil, false, []string{}},
		{"空名单", wrap(`[]`), nil, false, []string{}},
		{"没有 tun 入站", `{"inbounds":[{"type":"mixed","route_exclude_address_set":["geoip-cn"]}]}`, []string{"geoip-cn"}, false, []string{}},
		{"没有 inbounds", `{}`, nil, false, []string{}},
		{"非字符串与空串跳过", wrap(`["geoip-cn",5,null,"",{"a":1}]`), []string{"geoip-cn"}, true, []string{"geoip-cn"}},
		{"只有前缀不还原", wrap(`["obflip-byp-"]`), nil, false, []string{}},
		{"前缀不在开头不还原", wrap(`["x-obflip-byp-geoip-cn"]`), []string{"x-obflip-byp-geoip-cn"}, true, []string{"x-obflip-byp-geoip-cn"}},
		{"只看第一个 tun 入站", `{"inbounds":[{"type":"mixed"},{"type":"tun","route_exclude_address_set":["a"]},{"type":"tun","route_exclude_address_set":["b"]}]}`, []string{"a", "b"}, true, []string{"a"}},
		{"名单不是数组", `{"inbounds":[{"type":"tun","route_exclude_address_set":"geoip-cn"}]}`, []string{"geoip-cn"}, false, []string{}},
		{"登记了但还没填内容(空占位)", wrap(`["geoip-cn"]`), nil, false, []string{}},
	}

	for _, c := range cases {
		on, sets := NativeBypassFromConfig(withSets(t, c.base, c.sets...))
		if on != c.on || !reflect.DeepEqual(sets, c.want) {
			t.Errorf("%s: got (%v, %#v),要 (%v, %#v)", c.name, on, sets, c.on, c.want)
		}
	}
}

// sing-box 形状的登记用 path 指真实 .srs:空占位一百多字节,真实集合远大于 1 KiB。
func TestNativeBypassFromConfigByFileSize(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "placeholder.srs")
	big := filepath.Join(dir, "real.srs")
	if err := os.WriteFile(small, make([]byte, 128), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(big, make([]byte, 4096), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := cfgOf(t, `{"inbounds":[{"type":"tun","route_exclude_address_set":["geoip-cn","geoip-us","geoip-jp"]}],
		"route":{"rule_set":[{"tag":"geoip-cn","path":`+jsonQuote(t, big)+`},{"tag":"geoip-us","path":`+jsonQuote(t, small)+`}]}}`)
	on, sets := NativeBypassFromConfig(cfg)
	if !on || !reflect.DeepEqual(sets, []string{"geoip-cn"}) {
		t.Errorf("只该留下有内容的那个: (%v, %#v)", on, sets)
	}
	// 文件不存在按空占位算(部署时没下载下来),不能因此说「入口已放行」
	cfg = cfgOf(t, `{"inbounds":[{"type":"tun","route_exclude_address_set":["geoip-cn"]}],
		"route":{"rule_set":[{"tag":"geoip-cn","path":"/nonexistent/x.srs"}]}}`)
	if on, sets = NativeBypassFromConfig(cfg); on || len(sets) != 0 {
		t.Errorf("文件不存在应为空: (%v, %#v)", on, sets)
	}
}

func jsonQuote(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func fl(cfg string, cfgErr error, mode string, modeErr error, plan string) *FirstLayer {
	return NewFirstLayer(
		func() (map[string]any, error) {
			if cfgErr != nil {
				return nil, cfgErr
			}
			var m map[string]any
			_ = json.Unmarshal([]byte(cfg), &m)
			return m, nil
		},
		func(context.Context) (string, error) { return mode, modeErr },
		func(context.Context) (string, bool) { return plan, plan != "" },
	)(context.Background())
}

const tunCN = `{"inbounds":[{"type":"tun","route_exclude_address_set":["geoip-cn"]}],
	"route":{"rule_set":[{"tag":"geoip-cn","openbox_filled":true}]}}`

func TestNewFirstLayer(t *testing.T) {
	// dnsmasq 且接管生效:转发计划取接管状态里生效的那份
	got := fl(tunCN, nil, "dnsmasq", nil, "all")
	want := &FirstLayer{BypassEnabled: true, BypassSets: []string{"geoip-cn"}, DNSMode: "dnsmasq", DNSForward: "all",
		TunDevice: "tun0", InputMark: 0x2023}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("dnsmasq: %+v", got)
	}
	// 不是 dnsmasq:dnsmasq 不参与,none(即使计划给了东西也不看)
	for _, m := range []string{"hijack", "off", "whatever"} {
		got = fl(tunCN, nil, m, nil, "all")
		if got == nil || got.DNSForward != "none" || got.DNSMode != m {
			t.Errorf("%s: %+v", m, got)
		}
	}
	// dnsmasq 但接管没生效(拿不到计划):不知道,dnsForward 不带
	got = fl(tunCN, nil, "dnsmasq", nil, "")
	if got == nil || got.DNSForward != "" || !got.BypassEnabled {
		t.Errorf("接管没生效: %+v", got)
	}
	b, _ := json.Marshal(got)
	if string(b) != `{"bypassEnabled":true,"bypassSets":["geoip-cn"],"dnsMode":"dnsmasq"}` {
		t.Errorf("序列化: %s", b)
	}
	// 没开旁路:bypassSets 是 [] 不是 null
	got = fl(`{"inbounds":[{"type":"tun"}]}`, nil, "hijack", nil, "")
	b, _ = json.Marshal(got)
	if string(b) != `{"bypassEnabled":false,"bypassSets":[],"dnsMode":"hijack","dnsForward":"none"}` {
		t.Errorf("未开旁路序列化: %s", b)
	}
	// 读不到配置 / 档案模式:整个不带
	if got = fl("", errors.New("x"), "hijack", nil, ""); got != nil {
		t.Errorf("配置读不到应为 nil: %+v", got)
	}
	if got = fl(tunCN, nil, "", errors.New("x"), ""); got != nil {
		t.Errorf("模式读不到应为 nil: %+v", got)
	}
	if got = fl(tunCN, nil, "", nil, ""); got != nil {
		t.Errorf("模式为空应为 nil: %+v", got)
	}
}

// tunSettings 的三个值(上游 lan-probe.mjs tunSettings):设备名缺省 tun0,标记缺省 0x2023,
// 配置里写了就按配置。
func TestTunSettings(t *testing.T) {
	cases := []struct {
		name string
		cfg  string
		dev  string
		ar   bool
		mark uint32
	}{
		{"没有 tun 入站", `{}`, "tun0", false, 0x2023},
		{"只有 type", `{"inbounds":[{"type":"tun"}]}`, "tun0", false, 0x2023},
		{"配置全给", `{"inbounds":[{"type":"tun","interface_name":"utun9","auto_redirect":true,"auto_redirect_input_mark":9000}]}`, "utun9", true, 9000},
		{"标记为 0 按缺省", `{"inbounds":[{"type":"tun","auto_redirect_input_mark":0}]}`, "tun0", false, 0x2023},
		{"只看第一个 tun", `{"inbounds":[{"type":"mixed"},{"type":"tun","interface_name":"a"},{"type":"tun","interface_name":"b"}]}`, "a", false, 0x2023},
	}
	for _, c := range cases {
		dev, ar, mark := tunSettings(cfgOf(t, c.cfg))
		if dev != c.dev || ar != c.ar || mark != c.mark {
			t.Errorf("%s: got (%s,%v,%#x),要 (%s,%v,%#x)", c.name, dev, ar, mark, c.dev, c.ar, c.mark)
		}
	}
}

func TestRunFillsFirstLayer(t *testing.T) {
	d := capableDeps(newFakeTerm())
	d.FirstLayer = func(context.Context) *FirstLayer {
		return &FirstLayer{BypassEnabled: true, BypassSets: []string{"geoip-cn"}, DNSMode: "hijack", DNSForward: "none"}
	}
	got := decode(t, serve(t, d, "POST", "/api/openbox/terminal-test", `{"target":"example.com"}`))
	f, _ := got["firstLayer"].(map[string]any)
	if f["bypassEnabled"] != true || f["dnsMode"] != "hijack" || f["dnsForward"] != "none" || len(f) != 4 {
		t.Fatalf("firstLayer: %v", got["firstLayer"])
	}
	if s, _ := f["bypassSets"].([]any); len(s) != 1 || s[0] != "geoip-cn" {
		t.Errorf("bypassSets: %v", f["bypassSets"])
	}
	// 没接线 / 返回 nil:不带
	d.FirstLayer = func(context.Context) *FirstLayer { return nil }
	if _, has := decode(t, serve(t, d, "POST", "/api/openbox/terminal-test", `{"target":"example.com"}`))["firstLayer"]; has {
		t.Errorf("返回 nil 时不该带 firstLayer")
	}
	// 建终端失败时没有 source,firstLayer 也不带(和 dnsForward 等一样只在测试真的做了才出现)
	f2 := newFakeTerm()
	f2.ensureErr = errors.New("boom")
	d2 := capableDeps(f2)
	d2.FirstLayer = func(context.Context) *FirstLayer { return &FirstLayer{DNSMode: "hijack"} }
	if _, has := decode(t, serve(t, d2, "POST", "/api/openbox/terminal-test", `{"target":"example.com"}`))["firstLayer"]; has {
		t.Errorf("setupError 时不该带 firstLayer")
	}
}

// 读配置报错时,即使同时返回了半份配置也不能拿来用。
func TestNewFirstLayerConfigErrorIgnoresPartialConfig(t *testing.T) {
	got := NewFirstLayer(
		func() (map[string]any, error) {
			return cfgOf(t, tunCN), errors.New("读不全当前配置")
		},
		func(context.Context) (string, error) { return "hijack", nil }, nil,
	)(context.Background())
	if got != nil {
		t.Errorf("应为 nil: %+v", got)
	}
}
