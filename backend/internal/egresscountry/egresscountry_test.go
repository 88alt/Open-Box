package egresscountry

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/geodata"
	"github.com/timeflysoon/Open-Box/backend/internal/rulelist"
)

func TestParseIP(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"3322 只回地址", "39.190.55.110\n", "39.190.55.110"},
		{"oray 回一句", "Current IP Address: 39.190.55.110", "39.190.55.110"},
		{"带空白", "  8.8.8.8  \r\n", "8.8.8.8"},
	}
	for _, tc := range cases {
		got, err := ParseIP(tc.body)
		if err != nil || got != tc.want {
			t.Errorf("%s: 得到 (%q, %v),想要 %q", tc.name, got, err, tc.want)
		}
	}
}

func TestParseIPRejectsUnusable(t *testing.T) {
	cases := []struct{ name, body string }{
		{"空", ""},
		{"没有 IP", "no address here"},
		{"私网", "192.168.2.6"},
		{"回环", "127.0.0.1"},
		{"CGNAT", "100.64.1.1"},
		{"fake-ip 段", "198.18.0.1"},
		{"只有 IPv6", "2408:8207:2c40::1"},
	}
	for _, tc := range cases {
		if got, err := ParseIP(tc.body); err == nil {
			t.Errorf("%s: 应当失败,却得到 %q", tc.name, got)
		}
	}
}

// 两家一起问,先给出合法 IP 的为准;慢的那家不该拖住结果
func TestFetcherFirstWins(t *testing.T) {
	dir := t.TempDir()
	slow := "https://slow.example/checkip"
	fast := "https://fast.example/"
	cfg := ""
	f := &Fetcher{
		Dir:  dir,
		URLs: []string{slow, fast},
		DNS:  func() []string { return []string{"223.5.5.5"} },
		Run: func(ctx context.Context, cfgPath, url string) (string, error) {
			if url == slow {
				select {
				case <-time.After(2 * time.Second):
					return "9.9.9.9", nil
				case <-ctx.Done():
					return "", ctx.Err()
				}
			}
			raw, err := os.ReadFile(cfgPath)
			if err != nil {
				return "", err
			}
			cfg = string(raw)
			return "39.190.55.110", nil
		},
	}
	start := time.Now()
	ip, err := f.IP(context.Background())
	if err != nil {
		t.Fatalf("判出口 IP 失败: %v", err)
	}
	if ip != "39.190.55.110" {
		t.Fatalf("拿到 %q,想要 39.190.55.110", ip)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("等了 %v,应当拿到快的那家就返回", d)
	}

	// 临时配置:只有 direct 出站、一台直连 DNS、Linux 上打探测标记
	var got struct {
		DNS struct {
			Servers []struct {
				Type   string `json:"type"`
				Server string `json:"server"`
				Tag    string `json:"tag"`
			} `json:"servers"`
			Final string `json:"final"`
		} `json:"dns"`
		Outbounds []struct {
			Type string `json:"type"`
			Tag  string `json:"tag"`
		} `json:"outbounds"`
		Route map[string]any `json:"route"`
	}
	if err := json.Unmarshal([]byte(cfg), &got); err != nil {
		t.Fatalf("临时配置不是 JSON: %v (%s)", err, cfg)
	}
	if len(got.DNS.Servers) != 1 || got.DNS.Servers[0].Server != "223.5.5.5" || got.DNS.Servers[0].Type != "udp" {
		t.Fatalf("直连 DNS 不对: %+v", got.DNS.Servers)
	}
	if got.DNS.Final != "resolver" {
		t.Fatalf("dns.final = %q,想要 resolver", got.DNS.Final)
	}
	if len(got.Outbounds) != 1 || got.Outbounds[0].Type != "direct" || got.Outbounds[0].Tag != "direct" {
		t.Fatalf("出站应当只有 direct: %+v", got.Outbounds)
	}
	if hasSocketMark() {
		if mark, _ := got.Route["default_mark"].(float64); int(mark) != ProbeMark {
			t.Fatalf("route.default_mark = %v,想要 %d", got.Route["default_mark"], ProbeMark)
		}
	} else if _, has := got.Route["default_mark"]; has {
		t.Fatal("这个平台不该写 default_mark")
	}
	if got.Route["default_domain_resolver"] != "resolver" {
		t.Fatalf("route.default_domain_resolver = %v", got.Route["default_domain_resolver"])
	}
}

func TestFetcherAllFail(t *testing.T) {
	f := &Fetcher{
		Dir:  t.TempDir(),
		URLs: []string{"https://a.example/", "https://b.example/checkip"},
		Run: func(context.Context, string, string) (string, error) {
			return "", errors.New("连不上")
		},
	}
	_, err := f.IP(context.Background())
	if err == nil {
		t.Fatal("两家都失败时应当报错")
	}
	for _, want := range []string{"a.example", "b.example", "连不上"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("错误里缺少 %q: %v", want, err)
		}
	}
}

func TestFetcherRejectsNonPublicAnswer(t *testing.T) {
	f := &Fetcher{
		Dir:  t.TempDir(),
		URLs: []string{"https://a.example/"},
		Run: func(context.Context, string, string) (string, error) {
			// 前面还有一层转发时,回显会给私网地址
			return "192.168.1.1", nil
		},
	}
	if _, err := f.IP(context.Background()); err == nil {
		t.Fatal("回显私网地址时应当算失败")
	}
}

func TestFetcherConfigFallbackDNS(t *testing.T) {
	f := &Fetcher{Dir: t.TempDir()}
	raw, err := f.config()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), DefaultDNS) {
		t.Fatalf("没有 DNS 时应当用兜底 %s: %s", DefaultDNS, raw)
	}
}

// fakeEntries 是 Countries 用的假规则库。
type fakeEntries struct {
	mu    sync.Mutex
	order []string
	data  map[string][]rulelist.Entry
	fail  map[string]bool
}

func (f *fakeEntries) Entries(_ context.Context, tag string) (*geodata.Result, error) {
	f.mu.Lock()
	f.order = append(f.order, tag)
	f.mu.Unlock()
	if f.fail[tag] {
		return nil, errors.New("解不开")
	}
	entries, ok := f.data[tag]
	if !ok {
		return nil, geodata.ErrNotFound
	}
	return &geodata.Result{Entries: entries}, nil
}

func writeGeo(t *testing.T, dir string, countries ...string) {
	t.Helper()
	for _, cc := range countries {
		if err := os.WriteFile(filepath.Join(dir, "geoip-"+cc+".srs"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCountriesOf(t *testing.T) {
	dir := t.TempDir()
	writeGeo(t, dir, "cn", "us", "jp")
	lib := &fakeEntries{data: map[string][]rulelist.Entry{
		"geoip-cn": {
			{Type: "domain", Value: "example.com"},
			{Type: "ip_cidr", Value: "39.128.0.0/10"},
		},
		"geoip-us": {{Type: "ip_cidr", Value: "209.141.32.0/19"}},
	}}
	c := &Countries{Dir: dir, Lib: lib}

	cc, err := c.Of(context.Background(), "39.190.55.110", nil)
	if err != nil || cc != "CN" {
		t.Fatalf("得到 (%q, %v),想要 CN", cc, err)
	}
	// 中国大陆的地址第一个就命中,不该再解别的国家
	if len(lib.order) != 1 || lib.order[0] != "geoip-cn" {
		t.Fatalf("查了 %v,应当只查 geoip-cn", lib.order)
	}

	lib.mu.Lock()
	lib.order = nil
	lib.mu.Unlock()
	cc, err = c.Of(context.Background(), "209.141.37.44", nil)
	if err != nil || cc != "US" {
		t.Fatalf("得到 (%q, %v),想要 US", cc, err)
	}
}

func TestCountriesOfUnknownAndMissingLibrary(t *testing.T) {
	dir := t.TempDir()
	writeGeo(t, dir, "cn")
	c := &Countries{Dir: dir, Lib: &fakeEntries{data: map[string][]rulelist.Entry{
		"geoip-cn": {{Type: "ip_cidr", Value: "1.0.0.0/8"}},
	}}}
	if cc, err := c.Of(context.Background(), "8.8.8.8", nil); err != nil || cc != "" {
		t.Fatalf("查不到时应当是空串,得到 (%q, %v)", cc, err)
	}

	empty := &Countries{Dir: filepath.Join(dir, "nope"), Lib: &fakeEntries{}}
	if _, err := empty.Of(context.Background(), "8.8.8.8", nil); !errors.Is(err, geodata.ErrNoLibrary) {
		t.Fatalf("目录不存在时应当报 ErrNoLibrary,得到 %v", err)
	}
}

// 先查地区分流里的国家,再按 Common 的顺序,最后才是目录里的其余国家
func TestCountriesOfOrder(t *testing.T) {
	dir := t.TempDir()
	writeGeo(t, dir, "cn", "jp", "us", "za")
	lib := &fakeEntries{data: map[string][]rulelist.Entry{
		"geoip-za": {{Type: "ip_cidr", Value: "41.0.0.0/8"}},
	}}
	c := &Countries{Dir: dir, Lib: lib}
	if cc, err := c.Of(context.Background(), "41.1.2.3", []string{"jp"}); err != nil || cc != "ZA" {
		t.Fatalf("得到 (%q, %v),想要 ZA", cc, err)
	}
	want := []string{"geoip-jp", "geoip-cn", "geoip-us", "geoip-za"}
	if strings.Join(lib.order, ",") != strings.Join(want, ",") {
		t.Fatalf("查的顺序是 %v,想要 %v", lib.order, want)
	}
}

// 解不开的那份跳过,不该让整次判定失败
func TestCountriesOfSkipsBroken(t *testing.T) {
	dir := t.TempDir()
	writeGeo(t, dir, "cn", "us")
	lib := &fakeEntries{
		fail: map[string]bool{"geoip-cn": true},
		data: map[string][]rulelist.Entry{"geoip-us": {{Type: "ip_cidr", Value: "8.8.8.0/24"}}},
	}
	c := &Countries{Dir: dir, Lib: lib}
	if cc, err := c.Of(context.Background(), "8.8.8.8", nil); err != nil || cc != "US" {
		t.Fatalf("得到 (%q, %v),想要 US", cc, err)
	}
}

func TestDetectorDetect(t *testing.T) {
	dir := t.TempDir()
	writeGeo(t, dir, "cn", "us")
	lib := &fakeEntries{data: map[string][]rulelist.Entry{
		"geoip-cn": {{Type: "ip_cidr", Value: "39.128.0.0/10"}},
		"geoip-us": {{Type: "ip_cidr", Value: "209.141.32.0/19"}},
	}}
	ip := "39.190.55.110"
	f := &Fetcher{Dir: dir, URLs: []string{"https://a.example/"}, Run: func(context.Context, string, string) (string, error) {
		return ip, nil
	}}
	d := &Detector{Fetcher: f, Countries: &Countries{Dir: dir, Lib: lib}}

	r := d.Detect(context.Background())
	if r.Region == nil || *r.Region != "cn" || r.IP != ip || r.Country != "CN" {
		t.Fatalf("得到 %+v,想要 cn / %s / CN", r, ip)
	}

	// 换个 IP:判成境外
	ip = "209.141.37.44"
	getIP, cc, err := d.Egress(context.Background())
	if err != nil || getIP != ip || cc != "US" {
		t.Fatalf("Egress 得到 (%q, %q, %v)", getIP, cc, err)
	}
}

func TestDetectorFailure(t *testing.T) {
	dir := t.TempDir()
	writeGeo(t, dir, "cn")
	f := &Fetcher{Dir: dir, URLs: []string{"https://a.example/"}, Run: func(context.Context, string, string) (string, error) {
		return "", errors.New("超时")
	}}
	d := &Detector{Fetcher: f, Countries: &Countries{Dir: dir, Lib: &fakeEntries{}}}
	r := d.Detect(context.Background())
	if r.Region != nil {
		t.Fatalf("判不出来时 Region 应当是 nil: %+v", r)
	}
	if !strings.Contains(r.Error, "超时") {
		t.Fatalf("错误里应当有原因: %q", r.Error)
	}
	if _, _, err := d.Egress(context.Background()); err == nil {
		t.Fatal("Egress 应当返回错误")
	}
}
