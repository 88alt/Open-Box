package dnsfilter

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseSettingsNormalizes(t *testing.T) {
	raw := `{"enabled":true,
	 "lists":[{"id":"list-a1","name":"  广告名单 ","url":" https://example.com/a.txt ","enabled":true},
	          {"id":"list-b2","name":"B","url":"http://example.org/b","enabled":false}],
	 "allowDomains":["Example.COM","*.Foo.bar","a_b.c-d.net","1.2.3.4"],
	 "autoUpdate":{"enabled":true,"days":7,"hour":3}}`
	s, err := ParseSettings([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Enabled || len(s.Lists) != 2 {
		t.Fatalf("%+v", s)
	}
	if s.Lists[0].Name != "广告名单" || s.Lists[0].URL != "https://example.com/a.txt" {
		t.Fatalf("没去空白:%+v", s.Lists[0])
	}
	want := []string{"Example.COM", "*.Foo.bar", "a_b.c-d.net", "1.2.3.4"}
	if !reflect.DeepEqual(s.AllowDomains, want) {
		t.Fatalf("白名单 %v,想要 %v", s.AllowDomains, want)
	}
	if s.AutoUpdate != (AutoUpdate{Enabled: true, Days: 7, Hour: 3}) {
		t.Fatalf("%+v", s.AutoUpdate)
	}
}

func TestDefaultHasAntiAD(t *testing.T) {
	d := Default()
	if len(d.Lists) != 1 || d.Lists[0].ID != "anti-ad" || d.Lists[0].Name != "anti-AD" ||
		d.Lists[0].URL != "https://anti-ad.net/easylist.txt" || !d.Lists[0].Enabled {
		t.Fatalf("默认名单不对: %+v", d.Lists)
	}
}

func TestParseSettingsDefaults(t *testing.T) {
	// 511:enabled/lists/allowDomains 都必须显式提供;autoUpdate 缺省走默认值。
	if _, err := ParseSettings([]byte(`{}`)); err == nil || err.Error() != "dns.filter.enabled must be a boolean" {
		t.Fatalf("{} 应报 enabled 必须布尔: %v", err)
	}
	s, err := ParseSettings([]byte(`{"enabled":false,"lists":[],"allowDomains":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Enabled || s.Lists == nil || s.AllowDomains == nil || len(s.Lists) != 0 {
		t.Fatalf("%+v", s)
	}
	if s.AutoUpdate != (AutoUpdate{Enabled: false, Days: 1, Hour: 4}) {
		t.Fatalf("autoUpdate 默认值不对:%+v", s.AutoUpdate)
	}
}

func TestParseSettingsRejects(t *testing.T) {
	base := `"allowDomains":[]`
	list := func(id, name, url string) string {
		return `{"enabled":true,"lists":[{"id":"` + id + `","name":"` + name + `","url":"` + url + `","enabled":true}],` + base + `}`
	}
	cases := map[string]string{
		"不是 JSON":          `[`,
		"非对象数组":            `[]`,
		"非对象 null":         `null`,
		"缺 enabled":        `{"lists":[],"allowDomains":[]}`,
		"enabled 类型":       `{"enabled":"yes","lists":[],"allowDomains":[]}`,
		"缺 lists":          `{"enabled":true,"allowDomains":[]}`,
		"lists 非数组":        `{"enabled":true,"lists":"x","allowDomains":[]}`,
		"缺 allowDomains":   `{"enabled":true,"lists":[]}`,
		"allowDomains 非数组": `{"enabled":true,"lists":[],"allowDomains":"x"}`,
		"id 空":             list("", "n", "https://a.com/x"),
		"id 有空格":           list("a b", "n", "https://a.com/x"),
		"名称空":              list("a", "  ", "https://a.com/x"),
		"链接空":              list("a", "n", ""),
		"链接 ftp":           list("a", "n", "ftp://a.com/x"),
		"链接带账号":            list("a", "n", "https://u:p@a.com/x"),
		"链接无主机":            list("a", "n", "https:///x"),
		"id 重复":            `{"enabled":true,"lists":[{"id":"a","name":"n","url":"https://a.com/1","enabled":true},{"id":"a","name":"m","url":"https://a.com/2","enabled":true}],"allowDomains":[]}`,
		"白名单带路径":           `{"enabled":true,"lists":[],"allowDomains":["a.com/x"]}`,
		"白名单带端口":           `{"enabled":true,"lists":[],"allowDomains":["a.com:80"]}`,
		"白名单空串":            `{"enabled":true,"lists":[],"allowDomains":["  "]}`,
		"白名单连字符开头":         `{"enabled":true,"lists":[],"allowDomains":["-a.com"]}`,
		"白名单空标签":           `{"enabled":true,"lists":[],"allowDomains":["a..com"]}`,
		"白名单只有通配符":         `{"enabled":true,"lists":[],"allowDomains":["*."]}`,
		"白名单裸词":            `{"enabled":true,"lists":[],"allowDomains":["example"]}`,
		"白名单非字符串":          `{"enabled":true,"lists":[],"allowDomains":[123]}`,
		"间隔 0":             `{"enabled":true,"lists":[],"allowDomains":[],"autoUpdate":{"days":0,"hour":4}}`,
		"间隔 31":            `{"enabled":true,"lists":[],"allowDomains":[],"autoUpdate":{"days":31,"hour":4}}`,
		"间隔小数":             `{"enabled":true,"lists":[],"allowDomains":[],"autoUpdate":{"days":1.5,"hour":4}}`,
		"小时 24":            `{"enabled":true,"lists":[],"allowDomains":[],"autoUpdate":{"days":1,"hour":24}}`,
		"小时负数":             `{"enabled":true,"lists":[],"allowDomains":[],"autoUpdate":{"days":1,"hour":-1}}`,
		"autoUpdate null":  `{"enabled":true,"lists":[],"allowDomains":[],"autoUpdate":null}`,
	}
	for name, raw := range cases {
		if _, err := ParseSettings([]byte(raw)); err == nil {
			t.Errorf("%s:应该被拒绝", name)
		}
	}
}

func TestParseSettings511Allows(t *testing.T) {
	// 511:不限制名单条数(实测 9 条可存),白名单允许 IP/Unicode/大小写/通配符并原样保留。
	lists := make([]string, 9)
	for i := range lists {
		lists[i] = `{"id":"l` + string(rune('0'+i)) + `","name":"n","url":"https://a.com/` + string(rune('0'+i)) + `","enabled":true}`
	}
	raw := `{"enabled":true,"lists":[` + strings.Join(lists, ",") + `],"allowDomains":["1.2.3.4","例子.com","*.Example.COM"]}`
	s, err := ParseSettings([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Lists) != 9 {
		t.Fatalf("9 条名单应接受: %+v", s.Lists)
	}
	if !reflect.DeepEqual(s.AllowDomains, []string{"1.2.3.4", "例子.com", "*.Example.COM"}) {
		t.Fatalf("白名单应原样保留: %v", s.AllowDomains)
	}
}

func TestSettingsRoundTripThroughProfile(t *testing.T) {
	in, err := ParseSettings([]byte(`{"enabled":true,"lists":[{"id":"a","name":"n","url":"https://a.com/x","enabled":true}],
		"allowDomains":["x.com"],"autoUpdate":{"enabled":true,"days":3,"hour":5}}`))
	if err != nil {
		t.Fatal(err)
	}
	got := FromProfile(map[string]any{"dns": map[string]any{"filter": in.ToMap()}})
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("往返不一致:\n%+v\n%+v", got, in)
	}
}

func TestFromProfileTolerant(t *testing.T) {
	for _, p := range []map[string]any{nil, {}, {"dns": "x"}, {"dns": map[string]any{"filter": 3.0}}, {"dns": map[string]any{"filter": map[string]any{"lists": "bad"}}}} {
		got := FromProfile(p)
		if got.Enabled || got.Lists == nil || got.AllowDomains == nil || got.AutoUpdate.Days != 1 {
			t.Fatalf("%v → %+v", p, got)
		}
	}
	// 档案里只有 enabled 时,列表和白名单补成空数组(前端直接对它们取 length / map)
	got := FromProfile(map[string]any{"dns": map[string]any{"filter": map[string]any{"enabled": true}}})
	if !got.Enabled || got.Lists == nil || got.AllowDomains == nil {
		t.Fatalf("%+v", got)
	}
}

func TestBuildStatus(t *testing.T) {
	on := BuildStatus(Settings{Enabled: true, Lists: []List{}, AllowDomains: []string{}})
	if !on.Pending || on.Applied != nil || on.Connected || on.Busy || on.Lists == nil {
		t.Fatalf("%+v", on)
	}
	if BuildStatus(Default()).Pending {
		t.Fatal("关着、从没应用过,不该是待应用")
	}
}
