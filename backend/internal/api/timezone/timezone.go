// Package timezone 实现 GET / PUT /api/openbox/system/timezone。
package timezone

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	tz "github.com/timeflysoon/Open-Box/backend/internal/timezone"
)

// Service 是本分组要用的功能(*timezone.Service 满足)。
type Service interface {
	Get(ctx context.Context) (tz.State, error)
	Set(ctx context.Context, zone string) (tz.State, error)
}

// Deps 是本分组的依赖。
type Deps struct{ Service Service }

// Register 把接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{s: d.Service}
	mux.HandleFunc("/api/openbox/system/timezone", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.get, http.MethodPut: h.put,
	}))
}

type handlers struct{ s Service }

func stateMap(st tz.State) map[string]any {
	// 511 顶层按字典序输出；countries 保持 map 字典序、zones 保持数组顺序。
	return map[string]any{
		"zone": st.Zone, "offset": st.Offset, "local": st.Local,
		"platform": st.Platform, "zones": st.Zones, "countries": st.Countries,
	}
}

func (h *handlers) get(w http.ResponseWriter, r *http.Request) {
	st, err := h.s.Get(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, stateMap(st))
}

// put:请求体 {zone};别名先换成名单里的名字,不认识 400;这台机器不支持改 501;其它失败 500(消息里写着有没有恢复)。
func (h *handlers) put(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
	if err != nil {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "请求体太大或读取失败")
		return
	}
	// 511/462:请求体解不出对象/zone 不是字符串时按空字符串处理,统一回
	// 400 {"message":"不认识的时区:<zone>"};不认识的时区不写系统。
	var env map[string]any
	_ = json.Unmarshal(raw, &env)
	zone := ""
	if env != nil {
		zone, _ = env["zone"].(string)
	}
	if zone == "" {
		httpx.Message(w, http.StatusBadRequest, "不认识的时区:")
		return
	}
	st, err := h.s.Set(r.Context(), zone)
	switch {
	case err == nil:
		httpx.JSON(w, http.StatusOK, stateMap(st))
	case errors.Is(err, tz.ErrUnknownZone):
		httpx.Message(w, http.StatusBadRequest, "不认识的时区:"+zone)
	case errors.Is(err, tz.ErrUnsupported):
		httpx.Error(w, http.StatusNotImplemented, err.Error())
	default:
		httpx.Error(w, http.StatusInternalServerError, err.Error())
	}
}
