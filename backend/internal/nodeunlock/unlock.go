// Package nodeunlock 实现 POST /api/openbox/node-info/{tag}/unlock:经一个节点查 6 个流媒体 + 6 个 AI 服务
// 能不能用(对齐上游 v0.1.511 的面板:节点标签浮层的「解锁」页签)。
//
// 探测表与判定口径都按 2026-12-10 真机对账的结果写(上游 v0.1.511 @192.168.2.5、main @192.168.2.6,
// 两台用同一个节点、出口 IP 相同):
//
//   - 上游探的不是各家首页,而是各家**能反映地区限制的端点**:Cloudflare 的 /cdn-cgi/trace、
//     copilot 的 /c/api/user、netflix 的三个固定标题页、disney 的 token、4gtv 的 Vod 接口。
//     只看首页状态码区分不出「全部剧集 / 仅自制剧」,也分不出同一线路下 tiktok 在 HK 判 no、在 TW 判 yes。
//   - region 来自服务自己报的地区:trace 的 loc=、copilot 的 regionCode、netflix 跳转里的 /tw-en/。
//     拿不到就留空(面板不显示)。
//   - 上游后端从 v0.1.463 起闭源,source 里写的 MediaUnlockTest 那个同名开源项目没有 LICENSE,
//     不能 import 也不能拷判定代码;这里的判定是照真机响应自己写的,不是那份代码。
//
// 判定(通用规则,个别站点特判见 judge):
//
//	没拿到响应(连接被 reset / 超时)  → failed(timeout 记 detail)
//	2xx                            → yes
//	301/302 到「同站带地区段」的路径    → yes(netflix 的 /tw-en/title/…)
//	301/302 到别的域名或验证页         → failed(gemini 的 google.com/sorry、max 的 hbomax.com)
//	401/403                        → banned(站点可达但按地区/VPN 拒了)
//	404/405/451                    → no
//	429                            → restricted(rate_limit)
//	5xx                            → failed
package nodeunlock

import (
	"context"
	"errors"
	"regexp"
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
	// 取回的正文字节数:trace 约 300 字节、copilot 的 JSON 约 500 字节,4KB 足够。
	captureBytes = 4096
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

// 探测时用的浏览器 UA。primevideo / netflix 这类站点对非浏览器 UA 直接断连(实测 EOF)。
const browserUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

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

// netflix 的三个固定标题页(与上游 511 的探测表逐字一致):
// 81280792 / 70143836 是非原创(授权剧),80018499 是原创。三个都能打开 → 全部剧集;
// 只有原创能打开 → 仅自制剧。实测这三个 ID 在 TW 都返回 301 到 /tw-en/title/<id>。
const (
	netflixNonOriginalURL  = "https://www.netflix.com/title/81280792"
	netflixNonOriginalURL2 = "https://www.netflix.com/title/70143836"
	netflixOriginalURL     = "https://www.netflix.com/title/80018499"
)

// kind 决定怎么判一个服务的响应。
type kind string

const (
	kindStatus  kind = "status" // 只看状态码(通用规则)
	kindTrace   kind = "trace"  // Cloudflare /cdn-cgi/trace:读 loc= 当地区
	kindJSON    kind = "json"   // 读 JSON 里的 regionCode 当地区
	kindNetflix kind = "netflix"
	kindGemini  kind = "gemini"
	kindMax     kind = "max"
	kind4GTV    kind = "4gtv"
)

// provider 是一个要探的服务:顺序与前端的两张表一致。
type provider struct {
	id     string
	name   string
	kind   kind
	method string // 留空按 GET
	url    string
	body   string
	extra  []string // 补充探测(接在所有首页之后),目前只有 netflix 用
}

// streaming 与 ai 是两张表,前端按同样的顺序渲染(流媒体在前)。
var streamingProviders = []provider{
	{id: "tiktok", name: "TikTok", kind: kindStatus, url: "https://www.tiktok.com/explore"},
	{id: "primevideo", name: "Amazon Prime", kind: kindStatus, url: "https://www.primevideo.com"},
	{id: "disneyplus", name: "Disney+", kind: kindStatus, url: "https://www.disneyplus.com"},
	{
		id: "netflix", name: "Netflix", kind: kindNetflix, url: netflixNonOriginalURL,
		extra: []string{netflixNonOriginalURL2, netflixOriginalURL},
	},
	{id: "max", name: "HBO MAX", kind: kindMax, url: "https://www.max.com"},
	// 4gtv 的 Vod 接口只认 POST;GET 会 405。上游探的就是这个接口。
	{
		id: "4gtv", name: "4GTV", kind: kind4GTV, method: "POST",
		url:  "https://api2.4gtv.tv//Vod/GetVodUrl3",
		body: "assetId=1",
	},
}

var aiProviders = []provider{
	{id: "chatgpt", name: "ChatGPT", kind: kindTrace, url: "https://chatgpt.com/cdn-cgi/trace"},
	{id: "claude", name: "Claude", kind: kindTrace, url: "https://claude.ai/cdn-cgi/trace"},
	{id: "gemini", name: "Gemini", kind: kindGemini, url: "https://gemini.google.com/?hl=en"},
	{id: "copilot", name: "Copilot", kind: kindJSON, url: "https://copilot.microsoft.com/c/api/user?api-version=2"},
	{id: "grok", name: "Grok", kind: kindTrace, url: "https://grok.com/cdn-cgi/trace"},
	{id: "dola", name: "Dola", kind: kindStatus, url: "https://www.dola.com/chat/"},
}

// Probes 经 tag 这个出站依次探 urls(结果按传入顺序返回,没探到的项以零值占位)。
type Probes func(ctx context.Context, tag string, urls []string) ([]probe.Result, error)

// ProbesJobs 是带方法/UA 的版本;给不了就用 Probes(全部按 GET)。
type ProbesJobs func(ctx context.Context, tag string, jobs []probe.Job) ([]probe.Result, error)

// Service 查一个节点的解锁情况。零值不可用,至少要给 Probes 或 ProbesJobs。
type Service struct {
	Probes     Probes
	ProbesJobs ProbesJobs
	Now        func() time.Time // 只给测试替换

	mu    sync.Mutex
	cache map[string]entry
}

type entry struct {
	res Result
	at  time.Time
}

// traceLoc 从 /cdn-cgi/trace 的正文里取 loc=(两位国家码)。
var traceLoc = regexp.MustCompile(`(?m)^loc=([A-Za-z]{2})\s*$`)

// jsonRegion 取 JSON 里的 "regionCode":"XX"。
var jsonRegion = regexp.MustCompile(`"regionCode"\s*:\s*"([A-Za-z]{2})"`)

// netflixRegion 从跳转地址里取地区段:/tw-en/title/… 或 /tw/title/…
var netflixRegion = regexp.MustCompile(`netflix\.com/([a-z]{2})(?:-[a-z]{2})?/title/`)

// grok 在台湾/香港/大陆判 banned(实测 TW=banned,KR/JP=yes):它只在这些地区开放。
var grokBlocked = map[string]bool{"TW": true, "HK": true, "CN": true, "MO": true}

func locOf(body string) string {
	if m := traceLoc.FindStringSubmatch(body); len(m) == 2 {
		return strings.ToUpper(m[1])
	}
	return ""
}

// judge 把一次探测(首页 + 补充)折成一项。
func judge(p provider, home probe.Result, extra []probe.Result) Item {
	it := Item{ID: p.id, Name: p.name}
	switch p.kind {
	case kindTrace:
		if home.Status == 0 {
			it.Status, it.Detail = failedOf(home)
			return it
		}
		if home.Status < 200 || home.Status > 299 {
			it.Status, it.Detail = classifyStatus(home.Status)
			return it
		}
		loc := locOf(home.Body)
		it.Region = loc
		if loc == "" {
			// trace 读不到 loc:站点答话了但内容不对,按失败算(上游有 PROVIDER_RESPONSE_NOT_JSON 一类)
			it.Status = StatusFailed
			return it
		}
		if p.id == "grok" && grokBlocked[loc] {
			it.Status = StatusBanned
			return it
		}
		it.Status = StatusYes
		return it

	case kindJSON:
		if home.Status == 0 {
			it.Status, it.Detail = failedOf(home)
			return it
		}
		if home.Status < 200 || home.Status > 299 {
			it.Status, it.Detail = classifyStatus(home.Status)
			return it
		}
		if m := jsonRegion.FindStringSubmatch(home.Body); len(m) == 2 {
			it.Region = strings.ToUpper(m[1])
			it.Status = StatusYes
			return it
		}
		// 200 但没有 regionCode:不是预期的 JSON(可能是登录页/挑战页)
		it.Status = StatusFailed
		return it

	case kindNetflix:
		// 三个标题页:任一 301/302 到 /<地区>-xx/title/ 就说明这个标题在该地区可用。
		all := append([]probe.Result{home}, extra...)
		usable := 0
		for _, r := range all {
			if r.Status >= 300 && r.Status <= 399 {
				if m := netflixRegion.FindStringSubmatch(r.Location); len(m) == 2 {
					if it.Region == "" {
						it.Region = strings.ToUpper(m[1])
					}
					usable++
				}
			} else if r.Status >= 200 && r.Status <= 299 {
				usable++
			}
		}
		switch {
		case usable == 0:
			// 三个都不通:看首个响应是什么(403 → banned,连不上 → failed)
			it.Status, it.Detail = classifyStatus(home.Status)
			if home.Status == 0 {
				it.Status, it.Detail = failedOf(home)
			}
		case usable == len(all):
			it.Status, it.Detail = StatusYes, DetailFull
		default:
			// 只有原创能打开 → 仅自制剧;非原创能打开 → 全部剧集
			if isOpen(home) || (len(extra) > 0 && isOpen(extra[0])) {
				it.Status, it.Detail = StatusYes, DetailFull
			} else {
				it.Status = StatusOriginals
			}
		}
		return it

	case kindGemini:
		// 302 到 google.com/sorry 是 Google 的异常流量验证页(实测 TW/KR/JP 都这样),上游判 failed。
		if home.Status >= 300 && home.Status <= 399 {
			if strings.Contains(home.Location, "google.com/sorry") || strings.Contains(home.Location, "/sorry/") {
				it.Status = StatusFailed
				return it
			}
			it.Status = StatusYes
			return it
		}
		if home.Status == 0 {
			it.Status, it.Detail = failedOf(home)
			return it
		}
		if home.Status >= 200 && home.Status <= 299 {
			it.Status = StatusYes
			return it
		}
		it.Status, it.Detail = classifyStatus(home.Status)
		return it

	case kindMax:
		// max.com 现在 301 到 hbomax.com(品牌合并);上游对这种「跳到别的域名」判 failed。
		if home.Status >= 300 && home.Status <= 399 {
			if strings.Contains(home.Location, "hbomax.com") {
				it.Status = StatusFailed
				return it
			}
			it.Status = StatusYes
			return it
		}
		if home.Status == 0 {
			it.Status, it.Detail = failedOf(home)
			return it
		}
		if home.Status >= 200 && home.Status <= 299 {
			it.Status = StatusYes
			return it
		}
		it.Status, it.Detail = classifyStatus(home.Status)
		return it

	case kind4GTV:
		// 接口答 202 + {"Success":false} 在 TW 也是这个结果,单看它分不出地区。
		// 这里只判「接口可达」:2xx → yes,连不上 → failed,其余按状态码。
		if home.Status == 0 {
			it.Status, it.Detail = failedOf(home)
			return it
		}
		if home.Status >= 200 && home.Status <= 299 {
			it.Status = StatusYes
			return it
		}
		it.Status, it.Detail = classifyStatus(home.Status)
		return it
	}

	// 通用:只看状态码
	if home.Status == 0 {
		it.Status, it.Detail = failedOf(home)
		return it
	}
	it.Status, it.Detail = classifyStatus(home.Status)
	return it
}

// isOpen:这个标题页是不是「能打开」(2xx,或 3xx 且跳转里带地区段)。
func isOpen(r probe.Result) bool {
	if r.Status >= 200 && r.Status <= 299 {
		return true
	}
	return r.Status >= 300 && r.Status <= 399 && netflixRegion.MatchString(r.Location)
}

// failedOf:没拿到响应时的状态与 detail。
func failedOf(r probe.Result) (string, string) {
	if r.Reason == "timeout" {
		return StatusFailed, DetailTimeout
	}
	return StatusFailed, ""
}

// classifyStatus 把 HTTP 状态码折成 (status, detail)。
func classifyStatus(code int) (string, string) {
	switch {
	case code == 0:
		return StatusFailed, ""
	case code >= 200 && code <= 299:
		return StatusYes, ""
	case code == 429:
		return StatusRestricted, DetailRateLimit
	case code == 401 || code == 403:
		return StatusBanned, ""
	case code == 451:
		return StatusBanned, DetailVPN
	case code >= 300 && code <= 399:
		// 3xx 没被具体站点接住:站点答话了,算可访问
		return StatusYes, ""
	case code >= 500:
		return StatusFailed, ""
	default:
		return StatusNo, ""
	}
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
	if s.Probes == nil && s.ProbesJobs == nil {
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

	all := make([]provider, 0, len(streamingProviders)+len(aiProviders))
	all = append(all, streamingProviders...)
	all = append(all, aiProviders...)

	// 先排 12 个主地址,再把补充探测接在后面(netflix 的两个标题页),结果按这个顺序回来。
	urls := make([]string, 0, len(all)+4)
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

	var got []probe.Result
	var err error
	if s.ProbesJobs != nil {
		jobs := make([]probe.Job, 0, len(urls))
		for i, p := range all {
			jobs = append(jobs, probe.Job{Tag: tag, URL: p.url, Capture: captureBytes, UA: browserUA, Method: p.method, Body: p.body})
			_ = i
		}
		for _, p := range all {
			for _, u := range p.extra {
				jobs = append(jobs, probe.Job{Tag: tag, URL: u, Capture: captureBytes, UA: browserUA})
			}
		}
		got, err = s.ProbesJobs(runCtx, tag, jobs)
	} else {
		got, err = s.Probes(runCtx, tag, urls)
	}
	if err != nil {
		return nil, err
	}

	res := Result{OK: true, At: now.UnixMilli(), Source: Source}
	for i, p := range all {
		home := resultAt(got, i)
		var extra []probe.Result
		if at, ok := extraAt[p.id]; ok {
			extra = resultsBetween(got, at, len(p.extra))
		}
		it := judge(p, home, extra)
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

// resultAt 取第 i 个探测结果;没给到(长度不够)按「没响应」算。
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
