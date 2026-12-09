// Package sitelatency 实现 /api/openbox/site-latency(POST 测一轮)和 /site-latency/history(GET 历史)。
// 响应形状取自前端 api/openbox.ts 的 OpenboxSiteLatencyRun / OpenboxSiteLatencyHistory,没有参照上游。
package sitelatency

import (
	"context"
	"errors"
	"net/http"

	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/sitelatency"
)

// Service 是本分组要用的功能(*sitelatency.Service 满足)。
type Service interface {
	History(ctx context.Context) (*sitelatency.History, error)
	Run(ctx context.Context, sites []sitelatency.Site) (*sitelatency.Run, error)
}

// Deps 是本分组的依赖。Sites 返回面板设置里的测速站点(GET 不带参数时测的那一组),
// 为空时用 sitelatency.DefaultSites()(上游的四个默认站点)。
type Deps struct {
	Service Service
	Sites   func(ctx context.Context) []sitelatency.Site
}

const maxBody = 32 << 10

// Register 把接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{s: d.Service, sites: d.Sites}
	// GET 与上游一致:不带参数就按默认站点(或面板设置里的站点)真测一轮,返回
	// {sites, testedAt, history, timeoutMs};POST 用请求体里的站点表测。
	mux.HandleFunc("/api/openbox/site-latency", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  h.runDefault,
		http.MethodPost: h.run,
	}))
	mux.HandleFunc("/api/openbox/site-latency/history", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.history}))
}

type handlers struct {
	s     Service
	sites func(ctx context.Context) []sitelatency.Site
}

// runDefault 是 GET /api/openbox/site-latency:站点取面板设置(或上游那四个默认站点)。
func (h *handlers) runDefault(w http.ResponseWriter, r *http.Request) {
	httpx.NoStore(w)
	list := sitelatency.DefaultSites()
	if h.sites != nil {
		if custom := h.sites(r.Context()); len(custom) > 0 {
			list = custom
		}
	}
	h.replyRun(w, r, list)
}

func (h *handlers) history(w http.ResponseWriter, r *http.Request) {
	httpx.NoStore(w)
	res, err := h.s.History(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *handlers) run(w http.ResponseWriter, r *http.Request) {
	httpx.NoStore(w)
	var in struct {
		Sites []sitelatency.Site `json:"sites"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	h.replyRun(w, r, in.Sites)
}

func (h *handlers) replyRun(w http.ResponseWriter, r *http.Request, list []sitelatency.Site) {
	res, err := h.s.Run(r.Context(), list)
	if err != nil {
		var ie *sitelatency.InputError
		switch {
		case errors.As(err, &ie):
			httpx.Error(w, http.StatusBadRequest, ie.Msg)
		case r.Context().Err() != nil:
			httpx.Error(w, http.StatusServiceUnavailable, "测速已取消")
		default:
			httpx.Error(w, http.StatusInternalServerError, "站点延迟测试失败: "+err.Error())
		}
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
