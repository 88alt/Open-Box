package nodeunlock

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/probe"
)

func fakeProbes(results []probe.Result, calls *int) Probes {
	return func(_ context.Context, _ string, urls []string) ([]probe.Result, error) {
		if calls != nil {
			*calls++
		}
		if len(results) == 0 {
			// 按 urls 的个数造一份「全部超时」,便于验证 12 项都在
			out := make([]probe.Result, len(urls))
			for i := range out {
				out[i] = probe.Result{Reason: "timeout"}
			}
			return out, nil
		}
		return results, nil
	}
}

func full(statuses ...int) []probe.Result {
	out := make([]probe.Result, 0, len(statuses))
	for _, s := range statuses {
		out = append(out, probe.Result{OK: s >= 200 && s <= 299, Status: s})
	}
	return out
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name   string
		in     probe.Result
		status string
		detail string
	}{
		{"2xx 可用", probe.Result{Status: 200}, StatusYes, ""},
		{"3xx 当可访问", probe.Result{Status: 301}, StatusYes, ""},
		{"429 限流", probe.Result{Status: 429}, StatusRestricted, DetailRateLimit},
		{"451 地区封禁", probe.Result{Status: 451}, StatusBanned, DetailVPN},
		{"403 封禁", probe.Result{Status: 403}, StatusBanned, ""},
		{"403 + Cloudflare 人机验证页算受限", probe.Result{Status: 403, Body: "<html><title>Just a moment...</title>"}, StatusRestricted, ""},
		{"403 + cf 验证脚本算受限", probe.Result{Status: 403, Body: `window._cf_chl_opt={}`}, StatusRestricted, ""},
		{"444 不可用", probe.Result{Status: 404}, StatusNo, ""},
		{"5xx 失败", probe.Result{Status: 503}, StatusFailed, ""},
		{"超时", probe.Result{Reason: "timeout"}, StatusFailed, DetailTimeout},
		{"没响应", probe.Result{Reason: "refused"}, StatusFailed, ""},
	}
	for _, c := range cases {
		status, detail := classify(c.in)
		if status != c.status || detail != c.detail {
			t.Errorf("%s: got %q/%q, want %q/%q", c.name, status, detail, c.status, c.detail)
		}
	}
}

func TestQueryShapeAndOrder(t *testing.T) {
	// 12 个服务:先给 2xx 的 6 个流媒体,再给 403 的 6 个 AI
	statuses := []int{200, 200, 200, 200, 200, 200, 403, 403, 403, 403, 403, 403}
	svc := &Service{Probes: fakeProbes(full(statuses...), nil)}
	res, err := svc.Query(context.Background(), "n1", false)
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Source != Source || res.At == 0 {
		t.Fatalf("头不对:%+v", res)
	}
	if len(res.Streaming) != 6 || len(res.AI) != 6 {
		t.Fatalf("项数不对:%d / %d", len(res.Streaming), len(res.AI))
	}
	wantStreaming := []string{"tiktok", "primevideo", "disneyplus", "netflix", "max", "4gtv"}
	wantAI := []string{"chatgpt", "claude", "gemini", "copilot", "grok", "dola"}
	for i, it := range res.Streaming {
		if it.ID != wantStreaming[i] || it.Status != StatusYes {
			t.Errorf("流媒体 %d: %+v", i, it)
		}
	}
	for i, it := range res.AI {
		if it.ID != wantAI[i] || it.Status != StatusBanned {
			t.Errorf("AI %d: %+v", i, it)
		}
	}
	if res.AllFailed() {
		t.Error("有结论时不该算全部失败")
	}
}

func TestQueryCacheAndRefresh(t *testing.T) {
	now := time.Unix(1000, 0)
	calls := 0
	svc := &Service{Probes: fakeProbes(nil, &calls), Now: func() time.Time { return now }}

	first, err := svc.Query(context.Background(), "n1", false)
	if err != nil {
		t.Fatal(err)
	}
	if first.Cached || calls != 1 || !first.AllFailed() {
		t.Fatalf("第一次: cached=%v calls=%d allFailed=%v", first.Cached, calls, first.AllFailed())
	}

	// 缓存期内再问:不重新探
	second, err := svc.Query(context.Background(), "n1", false)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Cached || calls != 1 {
		t.Fatalf("缓存命中: cached=%v calls=%d", second.Cached, calls)
	}

	// 15 秒内的 refresh 仍按缓存答
	now = now.Add(5 * time.Second)
	third, _ := svc.Query(context.Background(), "n1", true)
	if !third.Cached || calls != 1 {
		t.Fatalf("15 秒内 refresh: cached=%v calls=%d", third.Cached, calls)
	}

	// 超过 15 秒再 refresh:重探
	now = now.Add(20 * time.Second)
	fourth, _ := svc.Query(context.Background(), "n1", true)
	if fourth.Cached || calls != 2 {
		t.Fatalf("超时后 refresh: cached=%v calls=%d", fourth.Cached, calls)
	}

	// 另一个节点各算各的
	if _, err := svc.Query(context.Background(), "n2", false); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("另一个节点应重新探:calls=%d", calls)
	}
}

func TestQueryNoOutbound(t *testing.T) {
	svc := &Service{Probes: func(context.Context, string, []string) ([]probe.Result, error) {
		return nil, ErrNoOutbound
	}}
	if _, err := svc.Query(context.Background(), "n1", false); !errors.Is(err, ErrNoOutbound) {
		t.Fatalf("想要 ErrNoOutbound,got %v", err)
	}
	if _, err := svc.Query(context.Background(), "", false); !errors.Is(err, ErrNoOutbound) {
		t.Fatalf("空 tag 想要 ErrNoOutbound,got %v", err)
	}
}

func TestQueryShortResultsFillFailed(t *testing.T) {
	// 探测只给回前 3 项(比如一半任务没建起来),其余按失败算,项数仍是 12
	svc := &Service{Probes: fakeProbes(full(200, 200, 200), nil)}
	res, err := svc.Query(context.Background(), "n1", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Streaming) != 6 || len(res.AI) != 6 {
		t.Fatalf("项数不对:%d / %d", len(res.Streaming), len(res.AI))
	}
	if res.Streaming[3].Status != StatusFailed || res.AI[5].Status != StatusFailed {
		t.Fatalf("没给到的项应为 failed:%+v %+v", res.Streaming[3], res.AI[5])
	}
}

// netflixProbe 造一份「12 个首页 + 2 个 netflix 标题页」的探测结果:
// 其余服务一律 200,netflix 首页与两个标题页按参数给状态码。
func netflixProbe(home, nonOriginal, original int) []probe.Result {
	statuses := make([]int, 14)
	for i := range statuses {
		statuses[i] = 200
	}
	statuses[3] = home // 流媒体第 4 个是 netflix
	statuses[12] = nonOriginal
	statuses[13] = original
	return full(statuses...)
}

func netflixItemOf(t *testing.T, home, nonOriginal, original int) Item {
	t.Helper()
	svc := &Service{Probes: fakeProbes(netflixProbe(home, nonOriginal, original), nil)}
	res, err := svc.Query(context.Background(), "n1", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Streaming) != 6 || len(res.AI) != 6 {
		t.Fatalf("项数不对:%d / %d", len(res.Streaming), len(res.AI))
	}
	if res.Streaming[3].ID != "netflix" {
		t.Fatalf("第 4 个流媒体应是 netflix:%+v", res.Streaming[3])
	}
	return res.Streaming[3]
}

func TestNetflixFullAndOriginals(t *testing.T) {
	// 两个标题都能打开:全剧集(面板按 detail=full 显示「全部剧集」)
	if it := netflixItemOf(t, 200, 200, 200); it.Status != StatusYes || it.Detail != DetailFull {
		t.Fatalf("全剧集:%+v", it)
	}
	// 非原创 404、原创 200:仅自制剧
	if it := netflixItemOf(t, 200, 404, 200); it.Status != StatusOriginals {
		t.Fatalf("仅自制剧:%+v", it)
	}
	// 两个标题都不通:保留首页结论,不把「能打开」降级
	if it := netflixItemOf(t, 200, 404, 404); it.Status != StatusYes || it.Detail != "" {
		t.Fatalf("标题页都不通应保留首页结论:%+v", it)
	}
	// 首页本身就封了:标题页再好也不改判
	if it := netflixItemOf(t, 403, 200, 200); it.Status != StatusBanned {
		t.Fatalf("首页封禁不该被标题页改判:%+v", it)
	}
}

func TestNetflixExtraURLsAreProbed(t *testing.T) {
	var got []string
	svc := &Service{Probes: func(_ context.Context, _ string, urls []string) ([]probe.Result, error) {
		got = append([]string{}, urls...)
		return netflixProbe(200, 404, 200), nil
	}}
	if _, err := svc.Query(context.Background(), "n1", false); err != nil {
		t.Fatal(err)
	}
	if len(got) != 14 {
		t.Fatalf("应探 14 个地址(12 首页 + 2 标题页),实际 %d:%v", len(got), got)
	}
	if got[12] != netflixNonOriginalURL || got[13] != netflixOriginalURL {
		t.Fatalf("标题页顺序不对:%v", got[12:])
	}
}

// 返回形状对齐上游 v0.1.511:每条都带 id / name / status / detail / region,
// detail 与 region 即使是空串也要出现(上游是空串,不是省略)。
func TestItemJSONShape(t *testing.T) {
	svc := &Service{Probes: fakeProbes(netflixProbe(200, 200, 200), nil)}
	res, err := svc.Query(context.Background(), "n1", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(res.Streaming[3])
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"id", "name", "status", "detail", "region"} {
		if _, ok := m[k]; !ok {
			t.Errorf("缺字段 %q:%s", k, b)
		}
	}
	if m["name"] != "Netflix" {
		t.Errorf("name 应是固定的英文品牌名:%v", m["name"])
	}
}
