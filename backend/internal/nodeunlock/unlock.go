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
//	403             → banned
//	其余 3xx / 4xx / 5xx → no
//
// 也就是说「全部剧集 / 仅自制剧」这一档区分不出来:nettflix 之外的站点一律答 yes,由面板显示成「可访问」;
// netflix 的 yes 面板会显示成「全部剧集」(与上游一致)。地区字段留空,面板不显示。
// 探的是各站首页:站点被 Cloudflare 拦下答 403 时会被判成 banned,这一档要靠真机节点校准。
package nodeunlock

import (
	"context"
	"errors"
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
type Item struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Region string `json:"region,omitempty"`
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

// provider 是一个要探的服务:顺序与前端的两张表一致(id、名字、首页地址)。
type provider struct {
	id  string
	url string
}

// streaming 与 ai 是两张表,前端按同样的顺序渲染(流媒体在前)。
var streamingProviders = []provider{
	{"tiktok", "https://www.tiktok.com/"},
	{"primevideo", "https://www.primevideo.com/"},
	{"disneyplus", "https://www.disneyplus.com/"},
	{"netflix", "https://www.netflix.com/"},
	{"max", "https://www.max.com/"},
	{"4gtv", "https://www.4gtv.tv/"},
}

var aiProviders = []provider{
	{"chatgpt", "https://chatgpt.com/"},
	{"claude", "https://claude.ai/"},
	{"gemini", "https://gemini.google.com/"},
	{"copilot", "https://copilot.microsoft.com/"},
	{"grok", "https://grok.com/"},
	{"dola", "https://www.dola.ai/"},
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

	urls := make([]string, 0, len(streamingProviders)+len(aiProviders))
	for _, p := range streamingProviders {
		urls = append(urls, p.url)
	}
	for _, p := range aiProviders {
		urls = append(urls, p.url)
	}
	runCtx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	got, err := s.Probes(runCtx, tag, urls)
	if err != nil {
		return nil, err
	}

	res := Result{OK: true, At: now.UnixMilli(), Source: Source}
	for i, p := range streamingProviders {
		res.Streaming = append(res.Streaming, itemOf(p, got, i))
	}
	for i, p := range aiProviders {
		res.AI = append(res.AI, itemOf(p, got, len(streamingProviders)+i))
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

// itemOf 取第 i 个探测结果;没给到(长度不够)按失败算。
func itemOf(p provider, got []probe.Result, i int) Item {
	if i >= len(got) {
		return Item{ID: p.id, Status: StatusFailed}
	}
	status, detail := classify(got[i])
	return Item{ID: p.id, Status: status, Detail: detail}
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
