// Package subpublic 实现公开的 GET /sub/<token>(订阅分享下发)。
package subpublic

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/sub"
	"github.com/timeflysoon/Open-Box/backend/internal/subshare"
)

// Deps.
type Deps struct {
	Public *subshare.Public
}

// Register 挂到 mux;路径在 /api/ 之外。
//
// 只认 GET(HEAD 由 ServeMux 按 GET 处理):上游 v0.1.509 实测 POST /sub/<token> 是 200 +
// 前端入口页(落到静态回落),而 /sub/(空 token)、/sub/a/b(多段)也是入口页。所以这里用
// "GET /sub/{token}" 而不是 "/sub/":其余形态自然落到前端的静态回落。
func Register(mux *http.ServeMux, d Deps) {
	mux.HandleFunc("GET /sub/{token}", d.serve)
}

func peerIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (d Deps) serve(w http.ResponseWriter, r *http.Request) {
	httpx.NoStore(w)
	if d.Public == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "not available")
		return
	}
	tok := r.PathValue("token")
	format, _ := subshare.DetectFormatEx(r.URL.Query().Get("format"), r.Header.Get("User-Agent"))
	res, err := d.Public.Serve(r.Context(), tok, format, peerIP(r))
	if err != nil {
		switch {
		case errors.Is(err, subshare.ErrPublicLocked):
			httpx.Error(w, http.StatusTooManyRequests, "locked")
		case errors.Is(err, subshare.ErrPublicDisabled):
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("subscription share disabled"))
		case errors.Is(err, subshare.ErrUpstream):
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(err.Error()))
		default:
			// 511 实测:纯文本 "subscription share not found"(404,28 字节,无换行)
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("subscription share not found"))
		}
		return
	}
	if r.Method == http.MethodHead {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", res.ContentType)
		if res.ETag != "" {
			w.Header().Set("ETag", res.ETag)
		}
		if res.Userinfo != "" {
			w.Header().Set("Subscription-Userinfo", res.Userinfo)
		}
		w.WriteHeader(http.StatusOK)
		return
	}
	subshare.WriteHTTP(w, r, res)
}

// NodesAdapter 方便把 NodesFor 接上。
func NodesAdapter(fn func(ctx context.Context, ids []string) ([]sub.Node, *sub.Usage, error)) subshare.NodesFor {
	return fn
}
