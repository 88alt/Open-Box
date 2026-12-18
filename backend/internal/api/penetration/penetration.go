// Package penetration 实现 POST /api/openbox/penetration。
// 请求 {"target": "域名或 IP"},响应形状取自前端 api/openbox.ts 的 OpenboxPenetrationResult,没有参照上游;
// 哪些字段还没做见 internal/penetration 的包注释。
package penetration

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/penetration"
)

// Service 是本分组要用的功能(*penetration.Service 满足)。
type Service interface {
	Query(ctx context.Context, target string) (*penetration.Result, error)
}

// Deps 是本分组的依赖。
type Deps struct{ Service Service }

const maxBody = 1 << 10

// Register 把接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{s: d.Service}
	mux.HandleFunc("/api/openbox/penetration", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.query}))
}

type handlers struct{ s Service }

// decodeBody 按 511 的口径解请求体:空体当空对象;坏 JSON 回 {"message":"<Go 解码错误>"}。
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	err := json.NewDecoder(r.Body).Decode(v)
	if err == nil || errors.Is(err, io.EOF) {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		httpx.Message(w, http.StatusRequestEntityTooLarge, "请求体过大")
		return false
	}
	httpx.Message(w, http.StatusBadRequest, err.Error())
	return false
}

func (h *handlers) query(w http.ResponseWriter, r *http.Request) {
	httpx.NoStore(w)
	var in struct {
		Target string `json:"target"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.s.Query(r.Context(), in.Target)
	if err != nil {
		var ie *penetration.InputError
		switch {
		case errors.As(err, &ie):
			httpx.Message(w, http.StatusBadRequest, ie.Msg)
		case r.Context().Err() != nil:
			httpx.Message(w, http.StatusServiceUnavailable, "查询已取消")
		default:
			httpx.Message(w, http.StatusInternalServerError, "分流推算失败: "+err.Error())
		}
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
