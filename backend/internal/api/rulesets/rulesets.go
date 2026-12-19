// Package rulesets 实现 /api/openbox/rulesets/*。
//
// 已实现:preview、import(规则集链接指向的文本名单)、entries(按随包规则库里的分类名查,
// 由 internal/geodata 交给 sing-box 解码)、refresh(对一个链接立即重拉重编 .srs,
// 由 internal/singbox 的 Refresher 做;只改规则集文件,不重启、不部署)。
package rulesets

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/geodata"
	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/rulelist"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

const (
	defaultLimit = 50
	maxLimit     = 100
	// maxImport 是 import 一次返回的条目上限(整份导入进站点集,太大没意义)。
	maxImport = 50000
)

// GeoEntries 是随包规则库(测试里换成假的)。
type GeoEntries interface {
	Entries(ctx context.Context, tag string) (*geodata.Result, error)
}

// Refresher 对单个规则集链接立即重拉重编(测试里换成假的)。
type Refresher interface {
	Refresh(ctx context.Context, rawURL string) (*singbox.RefreshResult, error)
}

// maxRefreshBody 是 refresh 请求体上限(只有一个链接)。
const maxRefreshBody = 8 << 10

// Deps 是本分组的依赖。Geo 为空时 entries 返回 503;Refresh 为空时 refresh 返回 503。
type Deps struct {
	Lists   *rulelist.Service
	Geo     GeoEntries
	Refresh Refresher
}

type handlers struct {
	l *rulelist.Service
	g GeoEntries
	r Refresher
}

// Register 把本分组的接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{l: d.Lists, g: d.Geo, r: d.Refresh}
	mux.HandleFunc("/api/openbox/rulesets/preview", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.preview}))
	mux.HandleFunc("/api/openbox/rulesets/import", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.importAll}))
	mux.HandleFunc("/api/openbox/rulesets/raw", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.raw}))
	mux.HandleFunc("/api/openbox/rulesets/entries", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.entries}))
	mux.HandleFunc("/api/openbox/rulesets/refresh", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.refresh}))
	// 511/462：Geo 已随 Open-Box 统一更新，旧接口明确返回 410。
	const geoGone = "GeoSite / GeoIP 已随 Open-Box 统一更新，请使用 Open-Box 更新"
	gone := func(w http.ResponseWriter, r *http.Request) {
		httpx.Message(w, http.StatusGone, geoGone)
	}
	mux.HandleFunc("/api/openbox/rulesets/check", gone)
	mux.HandleFunc("/api/openbox/rulesets/refresh/status", gone)
}

const invalidRuleListURL = "规则集链接必须是 http 或 https 网址"

// validRuleListURL 对齐 462/511 的 /^https?:\/\/[^\s]+$/i 且长度 <= 2048。
func validRuleListURL(raw string) (string, bool) {
	u := strings.TrimSpace(raw)
	if u == "" || len(u) > 2048 || strings.ContainsAny(u, " \t\r\n") {
		return u, false
	}
	lower := strings.ToLower(u)
	var rest string
	switch {
	case strings.HasPrefix(lower, "http://"):
		rest = u[len("http://"):]
	case strings.HasPrefix(lower, "https://"):
		rest = u[len("https://"):]
	default:
		return u, false
	}
	if strings.TrimSpace(rest) == "" {
		return u, false
	}
	return u, true
}

func (h *handlers) load(w http.ResponseWriter, r *http.Request) (string, *rulelist.Result, bool) {
	u, ok := validRuleListURL(r.URL.Query().Get("url"))
	if !ok {
		httpx.Message(w, http.StatusBadRequest, invalidRuleListURL)
		return "", nil, false
	}
	res, err := h.l.Load(r.Context(), u)
	if errors.Is(err, rulelist.ErrEmpty) {
		// 511 对空名单/只有不识别行的名单返回 200 + 空集合，不报错。
		res, err = &rulelist.Result{Entries: []rulelist.Entry{}}, nil
	}
	if err != nil {
		writeLoadErr(w, err)
		return "", nil, false
	}
	return u, res, true
}

// writeLoadErr 把拉取 / 解析错误映射成 HTTP 状态(load 与 raw 共用)。
func writeLoadErr(w http.ResponseWriter, err error) {
	var in *rulelist.InputError
	var fe *rulelist.FetchError
	switch {
	case errors.As(err, &in):
		httpx.Message(w, http.StatusBadRequest, in.Msg)
	case errors.As(err, &fe):
		httpx.Message(w, http.StatusBadGateway, fe.Msg)
	case errors.Is(err, rulelist.ErrBinary), errors.Is(err, rulelist.ErrEmpty):
		httpx.Message(w, http.StatusBadRequest, err.Error())
	default:
		httpx.Message(w, http.StatusBadRequest, "规则集解析失败: "+err.Error())
	}
}

// raw:返回链接指向的名单原文(不解析)。转换弹窗把它原样放进输入框,
// 与用户手动粘贴走同一套转换。
func (h *handlers) raw(w http.ResponseWriter, r *http.Request) {
	u, valid := validRuleListURL(r.URL.Query().Get("url"))
	if !valid {
		httpx.Message(w, http.StatusBadRequest, invalidRuleListURL)
		return
	}
	text, err := h.l.LoadRaw(r.Context(), u)
	if err != nil {
		writeLoadErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"url": u, "text": text})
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

// preview:分页 + 关键词过滤。total 是名单总条数,matched 是命中关键词的条数。
func (h *handlers) preview(w http.ResponseWriter, r *http.Request) {
	u, res, ok := h.load(w, r)
	if !ok {
		return
	}
	hits := rulelist.Filter(res.Entries, r.URL.Query().Get("q"))
	offset := offsetParam(r, "offset")
	limit := limitParam(r, "limit", defaultLimit, maxLimit)
	start := offset
	if start > len(hits) {
		start = len(hits)
	}
	end := offset + limit
	if end > len(hits) {
		end = len(hits)
	}
	if end < start {
		end = start
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"url": u, "total": len(res.Entries), "matched": len(hits),
		"offset": offset, "limit": limit, "entries": hits[start:end],
	})
}

// importAll:一次返回全部条目(保存站点集后不再依赖原链接)。
func (h *handlers) importAll(w http.ResponseWriter, r *http.Request) {
	u, res, ok := h.load(w, r)
	if !ok {
		return
	}
	if len(res.Entries) > maxImport {
		httpx.Message(w, http.StatusBadRequest, "名单条目太多(超过 "+strconv.Itoa(maxImport)+" 条),不适合整份导入;请改用「规则集链接」引用")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"url": u, "total": len(res.Entries), "matched": len(res.Entries),
		"offset": 0, "limit": len(res.Entries), "entries": res.Entries,
	})
}

// entries:按随包规则库里的分类名(geosite-cn、geoip-cn 等)查条目,形状与 preview 一致,
// 多一个 tag。分页 + 关键词过滤:total 是分类总条数,matched 是命中关键词的条数。
func (h *handlers) entries(w http.ResponseWriter, r *http.Request) {
	if h.g == nil {
		httpx.Message(w, http.StatusServiceUnavailable, "规则库未启用")
		return
	}
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	if tag == "" {
		httpx.Message(w, http.StatusBadRequest, "不合法的规则集名:"+tag)
		return
	}
	res, err := h.g.Entries(r.Context(), tag)
	if err != nil {
		var de *geodata.DecodeError
		switch {
		case errors.Is(err, geodata.ErrInvalidTag):
			httpx.Message(w, http.StatusBadRequest, "不合法的规则集名:"+tag)
		case errors.Is(err, geodata.ErrNotFound):
			httpx.Message(w, http.StatusNotFound, "规则库里没有分类 "+tag)
		case errors.Is(err, geodata.ErrNoLibrary):
			httpx.Message(w, http.StatusServiceUnavailable, "随包规则库目录不存在(安装不完整,或 -geo-dir 路径不对)")
		case errors.Is(err, geodata.ErrNoSingBox):
			httpx.Message(w, http.StatusServiceUnavailable, err.Error())
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			httpx.Message(w, http.StatusServiceUnavailable, "请求已取消或超时")
		case errors.As(err, &de):
			httpx.Message(w, http.StatusInternalServerError, de.Msg)
		default:
			httpx.Message(w, http.StatusInternalServerError, "读取规则库失败: "+err.Error())
		}
		return
	}
	hits := rulelist.Filter(res.Entries, r.URL.Query().Get("q"))
	offset := offsetParam(r, "offset")
	limit := limitParam(r, "limit", defaultLimit, maxLimit)
	start := offset
	if start > len(hits) {
		start = len(hits)
	}
	end := offset + limit
	if end > len(hits) {
		end = len(hits)
	}
	if end < start {
		end = start
	}
	body := map[string]any{
		"tag": tag, "total": len(res.Entries), "matched": len(hits),
		"offset": offset, "limit": limit, "entries": hits[start:end],
	}
	if res.Truncated {
		body["truncated"] = true // 分类条目超过上限,只列了前面的
	}
	httpx.JSON(w, http.StatusOK, body)
}

// refresh:对一个规则集链接立即重拉重编。只改规则集文件;needsRestart 为真时由前端提示用户重启(重新部署)。
func (h *handlers) refresh(w http.ResponseWriter, r *http.Request) {
	if h.r == nil {
		httpx.Message(w, http.StatusServiceUnavailable, "规则集立即更新未启用")
		return
	}
	rawBody, rerr := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRefreshBody))
	if rerr != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(rerr, &tooLarge) {
			httpx.Message(w, http.StatusRequestEntityTooLarge, "请求体过大")
			return
		}
		httpx.Message(w, http.StatusBadRequest, "Invalid rule")
		return
	}
	// 511:先解成 map[string]any,顶层数组/标量的类型错误文案为 map[string]interface {};
	// url 不是字符串按空处理(随后回规则集链接非法)。
	bodyURL := ""
	if strings.TrimSpace(string(rawBody)) != "" {
		var m map[string]any
		if err := json.Unmarshal(rawBody, &m); err != nil {
			httpx.Message(w, http.StatusBadRequest, err.Error())
			return
		}
		bodyURL, _ = m["url"].(string)
	}
	u, valid := validRuleListURL(bodyURL)
	if !valid {
		httpx.Message(w, http.StatusBadRequest, invalidRuleListURL)
		return
	}
	res, err := h.r.Refresh(r.Context(), u)
	if err != nil {
		var ri *singbox.RefreshInputError
		var rb *singbox.RefreshBuildError
		var in *rulelist.InputError
		var fe *rulelist.FetchError
		switch {
		case errors.As(err, &ri):
			httpx.Message(w, http.StatusBadRequest, ri.Msg)
		case errors.As(err, &in):
			httpx.Message(w, http.StatusBadRequest, in.Msg)
		case errors.As(err, &fe):
			httpx.Message(w, http.StatusBadGateway, fe.Msg)
		case errors.Is(err, rulelist.ErrBinary), errors.Is(err, rulelist.ErrEmpty):
			httpx.Message(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, singbox.ErrNoSingBox):
			httpx.Message(w, http.StatusServiceUnavailable, err.Error())
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			httpx.Message(w, http.StatusServiceUnavailable, "请求已取消或超时")
		case errors.As(err, &rb):
			httpx.Message(w, http.StatusInternalServerError, rb.Msg)
		default:
			httpx.Message(w, http.StatusInternalServerError, "规则集更新失败: "+err.Error())
		}
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
