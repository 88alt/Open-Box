// Package profile 实现 /api/openbox/profile、/api/openbox/profile/defaults 和 /api/openbox/defaults/*。
package profile

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/dnsfilter"
	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/profile"
)

const maxPatchBody = 1 << 20 // 1 MiB

// Deps 是本分组的依赖。
type Deps struct{ Profile *profile.Service }

type handlers struct{ p *profile.Service }

// Register 把本分组的接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{p: d.Profile}
	mux.HandleFunc("/api/openbox/profile", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.get,
		http.MethodPut: h.put,
	}))
	mux.HandleFunc("/api/openbox/profile/defaults", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.regionDefaults,
	}))
	mux.HandleFunc("/api/openbox/defaults/routing", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.defaultRouting,
	}))
	mux.HandleFunc("/api/openbox/defaults/groups", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.defaultGroups,
	}))
}

// withLegacyTopLevel 把 routing 里的 5 个旧字段同时放到顶层(511 档案响应同时给顶层与 routing.* 两份,
// 老前端/备份工具读顶层)。只影响响应,不改存储内容。
func withLegacyTopLevel(p map[string]any) map[string]any {
	routing, _ := p["routing"].(map[string]any)
	if routing == nil {
		return p
	}
	for _, k := range []string{"custom", "fallbackDefault", "fallbackIcon", "fallbackName", "policies"} {
		if v, ok := routing[k]; ok {
			p[k] = v
		}
	}
	return p
}

func (h *handlers) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.p.Get(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"profile": withLegacyTopLevel(p)})
}

// put 把请求体当作补丁深度合并进档案(前端每次只发有改动的部分)。
func (h *handlers) put(w http.ResponseWriter, r *http.Request) {
	var patch map[string]any
	if !httpx.DecodeJSONObject(w, r, &patch, maxPatchBody, "patch must be an object") {
		return
	}
	// 511/462:先按补丁里的 dns.filter 原样校验(不先与旧档合并,缺 enabled 就报 enabled 文案)。
	if dns, ok := patch["dns"].(map[string]any); ok {
		if fv, has := dns["filter"]; has && fv != nil {
			b, _ := json.Marshal(fv)
			if _, err := dnsfilter.ParseSettings(b); err != nil {
				httpx.Error(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	}
	p, err := h.p.Patch(r.Context(), patch)
	if err != nil {
		var ve *profile.ValidationError
		if errors.As(err, &ve) {
			httpx.Error(w, http.StatusBadRequest, ve.Msg)
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "保存档案失败: "+err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"profile": withLegacyTopLevel(p)})
}

// regionDefaults 同时服务两个前端调用(fetchProfileDefaults 读 defaults,
// fetchDnsRewriteDefaults 读 dnsRewriteDefaults),所以两个字段都给。
func (h *handlers) regionDefaults(w http.ResponseWriter, r *http.Request) {
	// 511:other / hkmo(忽略大小写) -> direct;缺省/cn/intl/未知 -> proxy;不返回 400。
	region := strings.TrimSpace(r.URL.Query().Get("region"))
	httpx.JSON(w, http.StatusOK, map[string]any{
		"defaults":           profile.RegionDefaults(region),
		"dnsRewriteDefaults": profile.DefaultDNSRewrite(),
	})
}

func (h *handlers) defaultRouting(w http.ResponseWriter, _ *http.Request) {
	routing := profile.SeedRouting()
	if routing == nil {
		httpx.Message(w, http.StatusServiceUnavailable, "随包的默认档案不可用")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"routing": routing})
}

func (h *handlers) defaultGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.p.DefaultGroups(r.Context())
	if err != nil {
		if errors.Is(err, profile.ErrCoreUnavailable) {
			httpx.Error(w, http.StatusServiceUnavailable, "openbox-core 不可用,暂时无法生成默认节点组")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "生成默认节点组失败: "+err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"groups": groups})
}
