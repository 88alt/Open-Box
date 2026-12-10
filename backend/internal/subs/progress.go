package subs

import (
	"context"
	"net/url"
)

// Progress 是一条导入进度,字段与上游 v0.1.511 的 ndjson 行一致:
// 上游把 `{"progress":{...}}` 逐行写回来,面板按 stage 决定文案、按 completed/total 算百分比。
// 这里只描述「已经做到哪一步」,不参与任何判断——回调为空时整条链路与以前一模一样。
type Progress struct {
	// Stage:login / bridge / fetching / parsing / vetting / saving / applying。
	Stage string `json:"stage"`
	// Host 是这一步打交道的站点(订阅主机或登录站点),面板拼在文案后面。
	Host string `json:"host,omitempty"`
	// Method 只在 fetching 有意义:上游用来区分走代理(proxy)还是走 curl。main 只有直连一条路,
	// 留空表示「普通抓取」。
	Method string `json:"method,omitempty"`
	// Total / Completed / Failed 只对多链接抓取有意义。
	Total     int `json:"total,omitempty"`
	Completed int `json:"completed,omitempty"`
	Failed    int `json:"failed,omitempty"`
	// Nodes 是 vetting 这一步已经筛出来的节点数。
	Nodes int `json:"nodes,omitempty"`
}

type progressKey struct{}

// WithProgress 把进度回调挂到 ctx 上。f 为 nil 时原样返回,调用方不用判空。
// 回调由业务 goroutine 同步调用,只允许写进当前请求的响应体,不要存起来跨请求用。
func WithProgress(ctx context.Context, f func(Progress)) context.Context {
	if f == nil {
		return ctx
	}
	return context.WithValue(ctx, progressKey{}, f)
}

// report 在没有进度回调时是空操作。
func report(ctx context.Context, p Progress) {
	if f, ok := ctx.Value(progressKey{}).(func(Progress)); ok && f != nil {
		f(p)
	}
}

// hostOf 取 URL 的主机名,给面板显示「正在从 example.com 抓取」。
// 解析不出来就返回空串,文案退回不带主机的那条。
func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}
