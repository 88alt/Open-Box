// Package nodeunlock 实现 POST /api/openbox/node-info/{tag}/unlock:经一个节点查 6 个流媒体 + 6 个 AI 服务
// 能不能用(对齐上游 v0.1.511 的面板:节点标签浮层的「解锁」页签)。
//
// 口径说明(重要):上游后端从 v0.1.463 起闭源,返回里的 source 写的是 MediaUnlockTest,
// 但那个同名开源项目没有 LICENSE 文件,不能 import 也不能拷判定代码。所以这里的判定是**自己写的、按 HTTP 状态猜**:
//
//	没拿到响应      → failed(超时记 detail=timeout)
//	2xx             → yes
//	429             → restricted(rate_limit)
//	451             → banned(vpn)
//	403 + Cloudflare 人机验证页 → restricted(站点答话了,只是要求浏览器验证,不是地区封禁)
//	403 其余        → banned
//	其余 3xx / 4xx / 5xx → no
//
// netflix 单独一档:首页 2xx 只说明站点能打开,再探两个固定标题页才分得出「全部剧集 / 仅自制剧」——
// 非原创标题(Breaking Bad)能打开 → yes + detail=full;只有原创标题(Stranger Things)能打开 → originals。
// 两个标题都打不开时保留首页结论(不把「能打开」降级成不可访问)。地区字段留空,面板不显示。
package nodeunlock

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/probe"
)

const (
	cacheTTL   = 30 * time.Minute
	minRefresh = 15 * time.Second
	cacheMax   = 256
	runTimeout = 55 * time.Second // 与面板的 55 秒一致
)

// Source 是返回里 source 字段的值(与上游字面量一致;不代表真的用了那个开源项目,见包注释)。
const Source = "MediaUnlockTest"

// 状态与 detail 的取值,与上游前端的映射逐字一致。
const (
	StatusYes        = "yes"
	StatusOriginals  = "originals"
	StatusRestricted = "restricted"
	StatusBanned     = "banned"
	StatusNo         = "no"
	StatusFailed     = "failed"

	DetailFull      = "full"
	DetailRateLimit = "rate_limit"
	DetailVPN       = "vpn"
	DetailTimeout   = "timeout"
)

// ErrNoOutbound:这个 tag 在当前配置里没有可探测的出站。
var ErrNoOutbound = errors.New("这个节点在当前配置里没有可用的出站(可能没启用,或是节点组)")

// Item 是一个服务的检测结果;前端按 id 对上自己的名字表。
// name / region 与上游 v0.1.511 的返回同形:name 是固定的英文品牌名(不进语言包),
// region 是服务自己报的地区(拿不到就空串)。main 的面板不读这两个字段,留着是为了形状一致。
type Item struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Region string `json:"region"`
}

// Result 对应前端 api/openbox.ts 的 OpenboxNodeUnlock。
type Result struct {
	OK        bool   `json:"ok"`
	At        int64  `json:"at"`
	Cached    bool   `json:"cached,omitempty"`
	Source    string `json:"source"`
	Streaming []Item `json:"streaming"`
	AI        []Item `json:"ai"`
}

// netflix 的两个固定标题页(2026-12-10 实测:不存在的 ID 返回 404,这两个都返回 200;
// 只放原创剧的区域,非原创那个会 404)。非原创 = Breaking Bad(授权剧),原创 = Stranger Things。
const (
	netflixNonOriginalURL = "https://www.netflix.com/title/70143836"
	netflixOriginalURL    = "https://www.netflix.com/title/80057281"
)

// provider 是一个要探的服务:顺序与前端的两张表一致(id、英文名、首页地址)。
// extra 是补充探测的地址,顺序即结果顺序(接在所有首页之后);目前只有 netflix 用。
type provider struct {
	id    string
	name  string
	url   string
	extra []string
}

// streaming 与 ai 是两张表,前端按同样的顺序渲染(流媒体在前)。
var streamingProviders = []provider{
	{"tiktok", "TikTok", "https://www.tiktok.com/", nil},
	{"primevideo", "Amazon Prime", "https://www.primevideo.com/", nil},
	{"disneyplus", "Disney+", "https://www.disneyplus.com/", nil},
	{"netflix", "Netflix", "https://www.netflix.com/", []string{netflixNonOriginalURL, netflixOriginalURL}},
	{"max", "HBO MAX", "https://www.max.com/", nil},
	{"4gtv", "4GTV", "https://www.4gtv.tv/", nil},
}

var aiProviders = []provider{
	{"chatgpt", "ChatGPT", "https://chatgpt.com/", nil},
	{"claude", "Claude", "https://claude.ai/", nil},
	{"gemini", "Gemini", "https://gemini.google.com/", nil},
	{"copilot", "Copilot", "https://copilot.microsoft.com/", nil},
	{"grok", "Grok", "https://grok.com/", nil},
	{"dola", "Dola", "https://www.dola.ai/", nil},
}

// Probes 经 tag 这个出站依次探 urls(结果按传入顺序返回,没探到的项以零值占位)。
type Probes func(ctx context.Context, tag string, urls []string) ([]probe.Result, error)

// Service 查一个节点的解锁情况。零值不可用,至少要给 Probes。
type Service struct {
	Probes Probes
	Now    func() time.Time // 只给测试替换

	mu    sync.Mutex
	cache map[string]entry
}

type entry struct {
	res Result
	at  time.Time
}

// classify 把一次探测结果折成 (status, detail)。
func classify(r probe.Result) (string, string) {
	if r.Status == 0 {
		if r.Reason == "timeout" {
			return StatusFailed, DetailTimeout
		}
		return StatusFailed, ""
	}
	switch {
	case r.Status >= 200 && r.Status <= 299:
		return StatusYes, ""
	case r.Status == 429:
		return StatusRestricted, DetailRateLimit
	case r.Status == 451:
		return StatusBanned, DetailVPN
	case r.Status == 403:
		// 403 有两种:真的按地区封了,和 Cloudflare 的人机验证页。后者站点是通的,
		// 只是要求浏览器验证,判成「受限」比「封禁」准(面板文案也随之不同)。
		if cloudflareChallenge(r.Body) {
			return StatusRestricted, ""
		}
		return StatusBanned, ""
	// 3xx:探测不跟随跳转(首页多半会 301 到别的路径或 http),只当「站点答话了」,算可访问
	case r.Status >= 300 && r.Status <= 399:
		return StatusYes, ""
	case r.Status >= 500:
		return StatusFailed, ""
	default:
		return StatusNo, ""
	}
}

// cloudflareChallenge:403 的正文是 Cloudflare 的人机验证 / 拦截页。
// 只认几个各家都用的标记,宁可漏判(仍按封禁)也不要把真封禁洗成受限。
func cloudflareChallenge(body string) bool {
	if body == "" {
		return false
	}
	b := strings.ToLower(body)
	for _, m := range []string{"just a moment", "cf-chl", "_cf_chl_opt", "cf-browser-verification", "attention required"} {
		if strings.Contains(b, m) {
			return true
		}
	}
	return false
}

// is2xx:这个探测结果是不是「页面正常打开了」(取正文的任务里,非 2xx 一律 OK=false 但带状态码)。
func is2xx(r probe.Result) bool { return r.Status >= 200 && r.Status <= 299 }

// refineNetflix:首页能打开只说明站点通,分不出「全部剧集 / 仅自制剧」。
// 非原创标题能打开 → 全部剧集;只有原创标题能打开 → 仅自制剧;两个都不通 → 保留首页结论。
func refineNetflix(home Item, extra []probe.Result) Item {
	if home.Status != StatusYes {
		return home
	}
	if len(extra) > 0 && is2xx(extra[0]) {
		return Item{ID: home.ID, Name: home.Name, Status: StatusYes, Detail: DetailFull}
	}
	if len(extra) > 1 && is2xx(extra[1]) {
		return Item{ID: home.ID, Name: home.Name, Status: StatusOriginals}
	}
	return home
}

// decisive:至少有一个服务给出了结论(不是 failed)。全部 failed 时面板保留上一次结果。
func decisive(items []Item) bool {
	for _, it := range items {
		if it.Status != StatusFailed {
			return true
		}
	}
	return false
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Query 查一个节点。refresh 为真时跳过缓存(15 秒内刚查过的仍按缓存答,与出口查询同一口径)。
func (s *Service) Query(ctx context.Context, tag string, refresh bool) (*Result, error) {
	if tag == "" {
		return nil, ErrNoOutbound
	}
	if s.Probes == nil {
		return nil, errors.New("解锁检测没有配置探测来源")
	}
	now := s.now()

	s.mu.Lock()
	if s.cache == nil {
		s.cache = map[string]entry{}
	}
	if e, ok := s.cache[tag]; ok && !e.res.Empty() {
		if !refresh || now.Sub(e.at) < minRefresh {
			out := e.res
			out.Cached = true
			s.mu.Unlock()
			return &out, nil
		}
	}
	s.mu.Unlock()

	// 先排 12 个首页,再把补充探测接在后面(netflix 的两个标题页),结果按这个顺序回来。
	all := make([]provider, 0, len(streamingProviders)+len(aiProviders))
	all = append(all, streamingProviders...)
	all = append(all, aiProviders...)
	urls := make([]string, 0, len(all)+2)
	for _, p := range all {
		urls = append(urls, p.url)
	}
	extraAt := make(map[string]int, 1)
	for _, p := range all {
		if len(p.extra) > 0 {
			extraAt[p.id] = len(urls)
			urls = append(urls, p.extra...)
		}
	}
	runCtx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	got, err := s.Probes(runCtx, tag, urls)
	if err != nil {
		return nil, err
	}

	res := Result{OK: true, At: now.UnixMilli(), Source: Source}
	for i, p := range all {
		it := itemOf(p, resultAt(got, i))
		if at, ok := extraAt[p.id]; ok {
			it = refineNetflix(it, resultsBetween(got, at, len(p.extra)))
		}
		if i < len(streamingProviders) {
			res.Streaming = append(res.Streaming, it)
		} else {
			res.AI = append(res.AI, it)
		}
	}

	s.mu.Lock()
	if len(s.cache) >= cacheMax {
		s.cache = map[string]entry{}
	}
	s.cache[tag] = entry{res: res, at: now}
	s.mu.Unlock()

	out := res
	return &out, nil
}

// resultAt 取第 i 个探测结果;没给到(长度不够)按「没响应」算,由 classify 折成 failed。
func resultAt(got []probe.Result, i int) probe.Result {
	if i >= len(got) {
		return probe.Result{}
	}
	return got[i]
}

// resultsBetween 取从 at 开始的 n 个结果;缺的按「没响应」补齐,长度总是 n。
func resultsBetween(got []probe.Result, at, n int) []probe.Result {
	out := make([]probe.Result, n)
	for i := 0; i < n; i++ {
		out[i] = resultAt(got, at+i)
	}
	return out
}

// itemOf 把一个首页的探测结果折成一项。
func itemOf(p provider, home probe.Result) Item {
	status, detail := classify(home)
	return Item{ID: p.id, Name: p.name, Status: status, Detail: detail}
}

// AllFailed:一份结果的 12 项全是 failed(面板据此提示「全部失败或超时」)。
func (r *Result) AllFailed() bool {
	if r == nil {
		return true
	}
	return !decisive(append(append([]Item{}, r.Streaming...), r.AI...))
}

// Empty:还没有任何结果(零值)。
func (r *Result) Empty() bool {
	return r == nil || (!r.OK && len(r.Streaming) == 0 && len(r.AI) == 0)
}
