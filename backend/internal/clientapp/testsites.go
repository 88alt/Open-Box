package clientapp

import (
	"context"
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
)

// App 在「地区分流」页签里做延迟测试要用的两样东西(上游 v0.1.509 的 regions 载荷):
//   testSites     测速站点(默认就是面板设置 → 测试站点那四个)
//   testSettings  测速参数(地址 / 直连地址 / 三档阈值 / 超时)
//
// 上游 v0.1.462 的 client-app.mjs 里没有这两项,是 509 新增的;v0.1.509 实机
// GET /client/v1/{routerId}/regions 回的 testSettings 是
// {"directUrl":"http://connectivitycheck.platform.hicloud.com/generate_204","expected":"",
//  "lowLatency":500,"mediumLatency":1000,"timeoutMs":5000,"url":"http://www.gstatic.com/generate_204"}。
// 这四个站点的 iconSvg 也照上游原样带着(App 自己不带图标素材)。

// TestSite 是测速站点。id 固定(小写字母数字和横线),图标 / 名称 / 地址可以改。
type TestSite struct {
	ID      string `json:"id"`
	Icon    string `json:"icon"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	IconSVG string `json:"iconSvg,omitempty"`
}

// TestSettings 是测速参数,键名与顺序都对齐上游。
type TestSettings struct {
	DirectURL     string `json:"directUrl"`
	Expected      string `json:"expected"`
	LowLatency    int    `json:"lowLatency"`
	MediumLatency int    `json:"mediumLatency"`
	TimeoutMs     int    `json:"timeoutMs"`
	URL           string `json:"url"`
}

const (
	// 面板设置里的键(前端 localStorage 同步过来的那一套)
	keySpeedtestURL    = "config/speedtest-url"
	keyDirectTestURL   = "config/direct-test-url"
	keySpeedtestTime   = "config/speedtest-timeout"
	keyLowLatency      = "config/low-latency"
	keyMediumLatency   = "config/medium-latency"
	keyTestSites       = "config/test-sites"
	defaultSpeedtest   = "http://www.gstatic.com/generate_204"
	defaultDirectTest  = "http://connectivitycheck.platform.hicloud.com/generate_204"
	defaultTimeoutMs   = 5000
	defaultLowLatency  = 500
	defaultMediumLaten = 1000
)

//go:embed test_sites_default.json
var defaultTestSitesJSON []byte

var (
	defaultSitesOnce sync.Once
	defaultSites     []TestSite
)

func loadDefaultTestSites() []TestSite {
	defaultSitesOnce.Do(func() {
		if err := json.Unmarshal(defaultTestSitesJSON, &defaultSites); err != nil {
			defaultSites = nil
		}
	})
	out := make([]TestSite, len(defaultSites))
	copy(out, defaultSites)
	return out
}

// settingString 读一条面板设置。前端存的是原样字符串(个别版本会多包一层引号),两种都认。
func (s *Service) settingString(key string) (string, bool) {
	if s.Store == nil {
		return "", false
	}
	v, ok, err := s.Store.SettingRaw(key)
	if err != nil || !ok {
		return "", false
	}
	v = strings.TrimSpace(v)
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		var unquoted string
		if json.Unmarshal([]byte(v), &unquoted) == nil {
			v = unquoted
		}
	}
	return v, true
}

func (s *Service) settingInt(key string, def int) int {
	v, ok := s.settingString(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// TestSites 返回给 App 的测速站点:有 config/test-sites 就用它,否则用上游那四个默认。
// iconSvg 按图标代码从默认素材里补(自定义图标认不出来就不带,App 用 icon 代码回退)。
func (s *Service) TestSites(_ context.Context) []TestSite {
	byIcon := map[string]string{}
	for _, d := range loadDefaultTestSites() {
		if d.Icon != "" && d.IconSVG != "" {
			byIcon[d.Icon] = d.IconSVG
		}
	}
	if raw, ok := s.settingString(keyTestSites); ok && strings.HasPrefix(raw, "[") {
		var custom []TestSite
		if err := json.Unmarshal([]byte(raw), &custom); err == nil && len(custom) > 0 {
			out := make([]TestSite, 0, len(custom))
			for _, c := range custom {
				c.ID = strings.TrimSpace(c.ID)
				if c.ID == "" {
					continue
				}
				if c.IconSVG == "" {
					c.IconSVG = byIcon[c.Icon]
				}
				out = append(out, c)
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return loadDefaultTestSites()
}

// TestSettings 返回测速参数,取面板设置,缺项用上游默认。
func (s *Service) TestSettings(_ context.Context) TestSettings {
	out := TestSettings{
		DirectURL:     defaultDirectTest,
		LowLatency:    defaultLowLatency,
		MediumLatency: defaultMediumLaten,
		TimeoutMs:     defaultTimeoutMs,
		URL:           defaultSpeedtest,
	}
	if v, ok := s.settingString(keySpeedtestURL); ok && v != "" {
		out.URL = v
	}
	if v, ok := s.settingString(keyDirectTestURL); ok && v != "" {
		out.DirectURL = v
	}
	out.LowLatency = s.settingInt(keyLowLatency, defaultLowLatency)
	out.MediumLatency = s.settingInt(keyMediumLatency, defaultMediumLaten)
	out.TimeoutMs = s.settingInt(keySpeedtestTime, defaultTimeoutMs)
	return out
}
