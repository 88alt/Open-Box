// Package policies 实现 /api/openbox/policies/entries(「域名穿透」:一个站点集命中哪些域名 / IP)。
package policies

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/timeflysoon/Open-Box/backend/internal/core"
	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/policyentries"
)

const (
	defaultLimit = 100
	maxLimit     = 100
)

// Deps 是本分组的依赖。
type Deps struct{ Entries *policyentries.Service }

type handlers struct{ e *policyentries.Service }

// Register 把本分组的接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{e: d.Entries}
	mux.HandleFunc("/api/openbox/policies/entries", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.entries}))
}

func offsetParam(r *http.Request, k string) int {
	n, err := strconv.Atoi(r.URL.Query().Get(k))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func limitParam(r *http.Request, k string, def, max int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(k))
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

func (h *handlers) entries(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	res, err := h.e.Query(r.Context(), policyentries.Query{
		Name:   qs.Get("name"),
		Tab:    qs.Get("tab"),
		Q:      qs.Get("q"),
		Sort:   qs.Get("sort"),
		Desc:   qs.Get("dir") == "desc",
		Offset: offsetParam(r, "offset"),
		Limit:  limitParam(r, "limit", defaultLimit, maxLimit),
	})
	if err != nil {
		var in *policyentries.InputError
		var nf *policyentries.NotFoundError
		var ce *core.CoreError
		switch {
		case errors.As(err, &in):
			httpx.Message(w, http.StatusBadRequest, in.Msg)
		case errors.As(err, &nf):
			httpx.Message(w, http.StatusNotFound, nf.Error())
		case errors.Is(err, policyentries.ErrCoreUnavailable):
			httpx.Message(w, http.StatusServiceUnavailable, err.Error())
		case errors.As(err, &ce):
			httpx.Message(w, http.StatusBadRequest, "站点集无法处理:"+ce.Message)
		case errors.Is(err, r.Context().Err()) && r.Context().Err() != nil:
			httpx.Message(w, http.StatusGatewayTimeout, "请求已取消或超时")
		default:
			httpx.Message(w, http.StatusInternalServerError, "读取站点集条目失败: "+err.Error())
		}
		return
	}
	// 511 顶层按字典序输出；counts / entries 行保持结构体字段序（all,domain,ip / type,family,content,source）。
	httpx.JSON(w, http.StatusOK, map[string]any{
		"name": res.Name, "fallback": res.Fallback, "counts": res.Counts,
		"total": res.Total, "matched": res.Matched, "offset": res.Offset, "limit": res.Limit,
		"hasMore": res.HasMore, "entries": res.Entries, "missing": res.Missing,
	})
}
