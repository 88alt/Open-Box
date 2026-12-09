package clientapp

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

// 上游 v0.1.509 实机(192.168.2.5)GET /client/v1/{routerId}/regions 回的 testSettings 与
// testSites(原样抄下来,iconSvg 省略比较)。这两项是 509 新增的:462 的 client-app.mjs 没有。
const upstreamRegionsTestSettings = `{"directUrl":"http://connectivitycheck.platform.hicloud.com/generate_204","expected":"","lowLatency":500,"mediumLatency":1000,"timeoutMs":5000,"url":"http://www.gstatic.com/generate_204"}`

const upstreamRegionsTestSites = `[
 {"id":"baidu","icon":"brand:baidu","name":"百度","url":"https://www.baidu.com/favicon.ico"},
 {"id":"google","icon":"brand:google","name":"Google","url":"https://www.google.com/generate_204"},
 {"id":"openai","icon":"brand:openai-light","name":"OpenAI","url":"https://api.openai.com/v1/models"},
 {"id":"telegram","icon":"brand:telegram","name":"Telegram","url":"https://telegram.org/favicon.ico"}]`

func TestRegionsTestSettingsMatchUpstream(t *testing.T) {
	s := newSvc(t, map[string]any{})
	got, err := json.Marshal(s.TestSettings(context.Background()))
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	json.Unmarshal(got, &a)
	json.Unmarshal([]byte(upstreamRegionsTestSettings), &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("测速参数与上游 509 不一致:\n我们 %s\n上游 %s", got, upstreamRegionsTestSettings)
	}
}

// 面板设置里改过的值要盖掉默认(和上游一样从 config/* 读)。
func TestRegionsTestSettingsFromPanelSettings(t *testing.T) {
	s := newSvc(t, map[string]any{})
	for k, v := range map[string]string{
		"config/speedtest-url":     "https://example.com/generate_204",
		"config/direct-test-url":   "https://direct.example.com/generate_204",
		"config/speedtest-timeout": "8000",
		"config/low-latency":       "300",
		"config/medium-latency":    "900",
	} {
		if err := s.Store.PutSettingRaw(k, v); err != nil {
			t.Fatal(err)
		}
	}
	got := s.TestSettings(context.Background())
	want := TestSettings{
		URL: "https://example.com/generate_204", DirectURL: "https://direct.example.com/generate_204",
		TimeoutMs: 8000, LowLatency: 300, MediumLatency: 900,
	}
	if got != want {
		t.Fatalf("面板设置没生效: %+v", got)
	}
}

func TestRegionsTestSitesMatchUpstream(t *testing.T) {
	s := newSvc(t, map[string]any{})
	sites := s.TestSites(context.Background())
	if len(sites) != 4 {
		t.Fatalf("默认应有 4 个站点,得到 %d", len(sites))
	}
	for _, site := range sites {
		if site.IconSVG == "" || site.IconSVG[:4] != "<svg" {
			t.Errorf("%s 缺 iconSvg(App 自己不带图标素材)", site.ID)
		}
	}
	// 去掉 iconSvg 后应与上游那四个一字不差
	trimmed := make([]TestSite, 0, len(sites))
	for _, site := range sites {
		site.IconSVG = ""
		trimmed = append(trimmed, site)
	}
	got, _ := json.Marshal(trimmed)
	var a, b any
	json.Unmarshal(got, &a)
	json.Unmarshal([]byte(upstreamRegionsTestSites), &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("默认测速站点与上游不一致:\n我们 %s\n上游 %s", got, upstreamRegionsTestSites)
	}
}

// 面板里改过站点就用改过的,图标认不出来时不带 iconSvg(不报错)。
func TestRegionsTestSitesCustom(t *testing.T) {
	s := newSvc(t, map[string]any{})
	custom := `[{"id":"my-site","icon":"brand:unknown","name":"我的","url":"https://example.com/x"}]`
	if err := s.Store.PutSettingRaw("config/test-sites", custom); err != nil {
		t.Fatal(err)
	}
	sites := s.TestSites(context.Background())
	if len(sites) != 1 || sites[0].ID != "my-site" || sites[0].IconSVG != "" {
		t.Fatalf("%+v", sites)
	}
}
