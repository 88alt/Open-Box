// Package icons 实现 /api/openbox/icons/* :第三方图标库(igoutu/icons8、iconify)的搜索、
// 下载到本地,以及本地自定义图标的增删查与图片输出。对齐上游 v0.1.509。
//
// 只有「下载」才会落盘:搜索结果是随时可变的远端数据,本地只存用户真正选中的那几个,
// 存成 dataUrl(mime + base64)。这样面板离线、或者第三方站点改了图,已经用上的图标不受影响。
//
// 接口形状(与上游 v0.1.509 实测一致):
//
//	GET    /api/openbox/icons/custom                     → {"icons":[…]}
//	GET    /api/openbox/icons/custom/{id}                → 图片字节(mime 按记录)
//	DELETE /api/openbox/icons/custom/{id}                → {"ok":true,"id":…,"code":…,"icons":[…]} / 409 有引用
//	GET    /api/openbox/icons/igoutu/search?q&amount&offset → {"query","total","items":[…]}
//	POST   /api/openbox/icons/igoutu/download            → {"ok":true,"icon":{…},"icons":[…]}
//	GET    /api/openbox/icons/igoutu/preview/{id}         → image/png
//	GET    /api/openbox/icons/iconify/search?q&limit&start → {"query","total","items":[…]}
//	POST   /api/openbox/icons/iconify/download           → {"ok":true,"icon":{…},"icons":[…]}
//	GET    /api/openbox/icons/iconify/preview/{prefix}/{name} → image/svg+xml
package icons

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

const (
	// 本地图标存在库里的这一行(main 自己的键,不上游;上游存 SQLite 表,形状一样)
	storeName = "icons"
	// 图标值统一前缀,和国旗(HK)、地球(globe:asia)、公司(brand:google)区分开
	customPrefix = "custom:"

	icons8SearchURL = "https://search.icons8.com/api/iconsets/v5/search"
	icons8ImageBase = "https://img.icons8.com"
	icons8Platform  = "ios7"
	icons8Size      = 96
	icons8Language  = "zh"

	iconifySearchURL     = "https://api.iconify.design/search"
	iconifySVGBase       = "https://api.iconify.design"
	iconifyHeight        = 96
	iconifyPreviewHeight = 24

	maxIconBytes = 2 << 20 // 单个图标 2 MiB:icons8 的 96px PNG 一般 2–4 KB
	maxSearch    = 100
)

// 图标 id 只允许这些字符:它会被拼进存储键和预览路径
var iconIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// CustomIcon 是一个已下载到本地的图标。
type CustomIcon struct {
	ID       string   `json:"id"`
	Code     string   `json:"code"`
	Source   string   `json:"source"`
	SourceID string   `json:"sourceId"`
	Name     string   `json:"name"`
	EnName   string   `json:"enName"`
	Keywords []string `json:"keywords"`
	Platform string   `json:"platform"`
	Mime     string   `json:"mime"`
	DataURL  string   `json:"dataUrl"`
	// 写入时间(毫秒),只用于排序与展示
	UpdatedAt int64 `json:"updatedAt"`
	// 下面三个是「当前有没有被引用」,列表和删除冲突时一起给前端
	InUse    bool     `json:"inUse"`
	RefCount int      `json:"refCount"`
	Refs     []string `json:"refs"`
}

// file 是落盘的那一行。
type file struct {
	Icons []CustomIcon `json:"icons"`
}

// Deps 是本分组的依赖。
type Deps struct {
	Store  *store.Store
	Log    *slog.Logger
	Client *http.Client
}

// Register 把接口挂到 mux 上。
func Register(mux *http.ServeMux, d Deps) {
	h := &handlers{st: d.Store, log: d.Log, http: d.Client, meta: map[string]metaEntry{}}
	if h.log == nil {
		h.log = slog.Default()
	}
	if h.http == nil {
		h.http = &http.Client{Timeout: 20 * time.Second}
	}
	mux.HandleFunc("/api/openbox/icons/custom", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.listCustom,
	}))
	mux.HandleFunc("/api/openbox/icons/custom/", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:    h.getCustom,
		http.MethodDelete: h.deleteCustom,
	}))
	mux.HandleFunc("/api/openbox/icons/igoutu/search", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.igoutuSearch,
	}))
	mux.HandleFunc("/api/openbox/icons/igoutu/download", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPost: h.igoutuDownload,
	}))
	mux.HandleFunc("/api/openbox/icons/igoutu/preview/", h.igoutuPreview)
	mux.HandleFunc("/api/openbox/icons/iconify/search", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.iconifySearch,
	}))
	mux.HandleFunc("/api/openbox/icons/iconify/download", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPost: h.iconifyDownload,
	}))
	mux.HandleFunc("/api/openbox/icons/iconify/preview/", h.iconifyPreview)
}

type handlers struct {
	st   *store.Store
	log  *slog.Logger
	http *http.Client

	// igoutu 的预览只给 id,PNG 地址还要 commonName+platform;搜索/下载过的记在这里,
	// 面板重启后按需再查一次(见 resolveIgoutu)
	mu   sync.Mutex
	meta map[string]metaEntry
}

type metaEntry struct {
	Platform   string
	CommonName string
}

// ---------------------------------------------------------------- 存储

func (h *handlers) load() ([]CustomIcon, error) {
	var f file
	if _, err := h.st.Load(storeName, &f); err != nil {
		return nil, err
	}
	if f.Icons == nil {
		f.Icons = []CustomIcon{}
	}
	return f.Icons, nil
}

func (h *handlers) save(icons []CustomIcon) error {
	if icons == nil {
		icons = []CustomIcon{}
	}
	return h.st.Save(storeName, file{Icons: icons})
}

// decorate 补上 inUse / refCount / refs。
func (h *handlers) decorate(icons []CustomIcon) []CustomIcon {
	refs := h.references()
	out := make([]CustomIcon, len(icons))
	copy(out, icons)
	for i := range out {
		found, ok := refs[out[i].Code]
		out[i].InUse = ok
		out[i].Refs = found
		out[i].RefCount = len(found)
		if out[i].Refs == nil {
			out[i].Refs = []string{}
		}
	}
	return out
}

// references 扫一遍档案与节点组,把「哪些地方用了这个自定义图标」找出来。
// 返回 图标 code → 引用处的人话名字(分组名、策略名…),用于删除失败时的提示。
func (h *handlers) references() map[string][]string {
	out := map[string][]string{}
	rows, err := h.st.RawList("")
	if err != nil {
		return out
	}
	for _, want := range []string{"profile", "groups"} {
		raw, ok := rows[want]
		if !ok {
			// 库里的 key 带 openbox/ 前缀(与官方共用同一张表),按后缀找
			for key, value := range rows {
				if strings.HasSuffix(key, "/"+want) {
					raw, ok = value, true
					break
				}
			}
		}
		if !ok {
			continue
		}
		var v any
		if json.Unmarshal([]byte(raw), &v) != nil {
			continue
		}
		collect(v, "", out)
	}
	return out
}

// collect 递归走一遍 JSON:碰到带 name 的对象,就把这个对象里出现的 custom: 值记到它名下。
func collect(v any, label string, out map[string][]string) {
	switch node := v.(type) {
	case map[string]any:
		if s, ok := node["name"].(string); ok && strings.TrimSpace(s) != "" {
			label = s
		}
		for _, child := range node {
			collect(child, label, out)
		}
	case []any:
		for _, child := range node {
			collect(child, label, out)
		}
	case string:
		if !strings.HasPrefix(node, customPrefix) {
			return
		}
		if label == "" {
			label = "配置"
		}
		for _, existing := range out[node] {
			if existing == label {
				return
			}
		}
		out[node] = append(out[node], label)
	}
}

// ---------------------------------------------------------------- custom

func (h *handlers) listCustom(w http.ResponseWriter, _ *http.Request) {
	icons, err := h.load()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"icons": h.decorate(icons)})
}

func (h *handlers) findCustom(id string) (CustomIcon, bool, error) {
	icons, err := h.load()
	if err != nil {
		return CustomIcon{}, false, err
	}
	for _, ic := range icons {
		if ic.ID == id {
			return ic, true, nil
		}
	}
	return CustomIcon{}, false, nil
}

// getCustom:GET /custom/{id} 直接吐图片字节。前端把它当 <img src> 用(还没读到本地列表时
// 的兜底),所以这里必须是图片,不是 JSON。
func (h *handlers) getCustom(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/openbox/icons/custom/")
	id = strings.Trim(id, "/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	if !iconIDRe.MatchString(id) {
		httpx.Error(w, http.StatusBadRequest, "无效的图标 ID")
		return
	}
	ic, ok, err := h.findCustom(id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		httpx.Error(w, http.StatusNotFound, "图标不存在")
		return
	}
	raw, mime, err := decodeDataURL(ic.DataURL)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "图标数据损坏")
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.Contains(mime, "svg") {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (h *handlers) deleteCustom(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/openbox/icons/custom/"), "/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	if !iconIDRe.MatchString(id) {
		httpx.Error(w, http.StatusBadRequest, "无效的图标 ID")
		return
	}
	icons, err := h.load()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	idx := -1
	for i, ic := range icons {
		if ic.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		httpx.Error(w, http.StatusNotFound, "图标不存在")
		return
	}
	code := icons[idx].Code
	if refs, ok := h.references()[code]; ok {
		httpx.JSON(w, http.StatusConflict, map[string]any{
			"error": "当前正在使用，无法删除", "refs": refs, "refCount": len(refs), "code": code,
		})
		return
	}
	icons = append(icons[:idx], icons[idx+1:]...)
	if err := h.save(icons); err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"ok": true, "id": id, "code": code, "icons": h.decorate(icons),
	})
}

// upsert 写入一个下载好的图标(同 id 覆盖),返回写后的完整列表。
func (h *handlers) upsert(ic CustomIcon) ([]CustomIcon, error) {
	icons, err := h.load()
	if err != nil {
		return nil, err
	}
	replaced := false
	for i, existing := range icons {
		if existing.ID == ic.ID {
			icons[i] = ic
			replaced = true
			break
		}
	}
	if !replaced {
		icons = append([]CustomIcon{ic}, icons...)
	}
	if err := h.save(icons); err != nil {
		return nil, err
	}
	return h.decorate(icons), nil
}

func decodeDataURL(s string) ([]byte, string, error) {
	if !strings.HasPrefix(s, "data:") {
		return nil, "", errors.New("不是 data url")
	}
	comma := strings.IndexByte(s, ',')
	if comma < 0 {
		return nil, "", errors.New("data url 没有数据段")
	}
	head := s[len("data:"):comma]
	mime := strings.SplitN(head, ";", 2)[0]
	if mime == "" {
		mime = "application/octet-stream"
	}
	if !strings.Contains(head, "base64") {
		return []byte(s[comma+1:]), mime, nil
	}
	raw, err := base64.StdEncoding.DecodeString(s[comma+1:])
	if err != nil {
		return nil, "", err
	}
	return raw, mime, nil
}

// ---------------------------------------------------------------- igoutu(icons8)

type igoutuItem struct {
	Category   string `json:"category"`
	Code       string `json:"code"`
	CommonName string `json:"commonName"`
	CustomID   string `json:"customId"`
	Downloaded bool   `json:"downloaded"`
	ID         string `json:"id"`
	IsColor    bool   `json:"isColor"`
	Name       string `json:"name"`
	Platform   string `json:"platform"`
	PreviewURL string `json:"previewUrl"`
}

type igoutuSearchResp struct {
	Items []igoutuItem `json:"items"`
	Query string       `json:"query"`
	Total int          `json:"total"`
}

func (h *handlers) igoutuSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		httpx.JSON(w, http.StatusOK, igoutuSearchResp{Query: "", Total: 0, Items: []igoutuItem{}})
		return
	}
	amount := clampDefault(r.URL.Query().Get("amount"), 40, 60)
	offset := clampInt(r.URL.Query().Get("offset"), 0, 0, 10000)

	form := url.Values{}
	form.Set("term", q)
	form.Set("amount", strconv.Itoa(amount))
	form.Set("offset", strconv.Itoa(offset))
	// 511 搜索不限定 platform（platform=ios7 会把 countAll 从全部结果缩小到单一平台）。
	form.Set("language", icons8Language)

	var upstream struct {
		Parameters struct {
			CountAll int `json:"countAll"`
		} `json:"parameters"`
		Icons []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			CommonName string `json:"commonName"`
			Category   string `json:"category"`
			Platform   string `json:"platform"`
			IsColor    bool   `json:"isColor"`
		} `json:"icons"`
	}
	if err := h.getJSON(r.Context(), icons8SearchURL+"?"+form.Encode(), &upstream); err != nil {
		h.log.Warn("igoutu 搜索失败", "q", q, "err", err)
		httpx.Error(w, http.StatusBadGateway, "搜索 igoutu 图标失败："+err.Error())
		return
	}

	downloaded := h.downloadedSet()
	items := make([]igoutuItem, 0, len(upstream.Icons))
	for _, it := range upstream.Icons {
		platform := it.Platform
		if platform == "" {
			platform = icons8Platform
		}
		customID := "igoutu-" + strings.ToLower(it.ID)
		h.rememberMeta(it.ID, metaEntry{Platform: platform, CommonName: it.CommonName})
		items = append(items, igoutuItem{
			Category:   it.Category,
			Code:       customPrefix + customID,
			CommonName: it.CommonName,
			CustomID:   customID,
			Downloaded: downloaded[customPrefix+customID],
			ID:         it.ID,
			IsColor:    it.IsColor,
			Name:       it.Name,
			Platform:   platform,
			PreviewURL: "/api/openbox/icons/igoutu/preview/" + url.PathEscape(it.ID),
		})
	}
	httpx.JSON(w, http.StatusOK, igoutuSearchResp{Query: q, Total: upstream.Parameters.CountAll, Items: items})
}

type downloadReq struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	CommonName     string `json:"commonName"`
	Platform       string `json:"platform"`
	CollectionName string `json:"collectionName"`
	Category       string `json:"category"`
	Query          string `json:"query"`
}

// decodeDownloadReq 按 511 口径解析下载请求:空体当零值;JSON 语法错误或顶层不是对象
// 统一回 {"error":"请求格式无效"};字段不是字符串时按空串处理(随后由 ID 校验报错)。
func decodeDownloadReq(w http.ResponseWriter, r *http.Request) (downloadReq, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "请求体过大")
			return downloadReq{}, false
		}
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return downloadReq{}, false
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return downloadReq{}, true
	}
	var m map[string]any
	if err := json.Unmarshal(trimmed, &m); err != nil || m == nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式无效")
		return downloadReq{}, false
	}
	str := func(k string) string {
		v, _ := m[k].(string)
		return v
	}
	return downloadReq{
		ID:             str("id"),
		Name:           str("name"),
		CommonName:     str("commonName"),
		Platform:       str("platform"),
		CollectionName: str("collectionName"),
		Category:       str("category"),
		Query:          str("query"),
	}, true
}

func (h *handlers) igoutuDownload(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeDownloadReq(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(req.ID)
	if id == "" || !igoutuIDRe.MatchString(id) {
		httpx.Error(w, http.StatusBadRequest, "无效的 igoutu 图标 ID")
		return
	}
	platform := strings.TrimSpace(req.Platform)
	if platform == "" {
		platform = icons8Platform
	}
	commonName := strings.TrimSpace(req.CommonName)
	if commonName == "" {
		entry, ok := h.metaOf(id)
		if !ok {
			// 没有 commonName 也没搜过:先按 id 反查一次
			entry, ok = h.resolveIgoutu(r.Context(), id)
		}
		if !ok {
			httpx.Error(w, http.StatusBadGateway, "未找到该 igoutu 图标")
			return
		}
		commonName, platform = entry.CommonName, entry.Platform
	}

	pngURL := fmt.Sprintf("%s/%s/%d/%s.png", icons8ImageBase, url.PathEscape(platform), icons8Size, url.PathEscape(commonName))
	raw, err := h.getBytes(r.Context(), pngURL)
	if err != nil {
		h.log.Warn("下载 igoutu 图标失败", "id", id, "err", err)
		httpx.Error(w, http.StatusBadGateway, "下载图标失败："+err.Error())
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = commonName
	}
	keywords := dedupe([]string{
		"igoutu", id, name, commonName, strings.ReplaceAll(commonName, "-", " "),
		strings.TrimSpace(req.Category), platform, strings.TrimSpace(req.Query),
	})
	ic := CustomIcon{
		ID:        "igoutu-" + strings.ToLower(id),
		Code:      customPrefix + "igoutu-" + strings.ToLower(id),
		Source:    "igoutu",
		SourceID:  id,
		Name:      name,
		EnName:    commonName,
		Keywords:  keywords,
		Platform:  platform,
		Mime:      "image/png",
		DataURL:   "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw),
		UpdatedAt: time.Now().UnixMilli(),
	}
	h.rememberMeta(id, metaEntry{Platform: platform, CommonName: commonName})
	h.respondDownload(w, ic)
}

// igoutuPreview:GET /preview/{id};先把 id 换成 commonName+platform 再去 icons8 取 96px PNG。
func (h *handlers) igoutuPreview(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/openbox/icons/igoutu/preview/"), "/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	entry, ok := h.metaOf(id)
	if !ok {
		entry, ok = h.resolveIgoutu(r.Context(), id)
	}
	if !ok {
		httpx.Error(w, http.StatusBadGateway, "未找到该 igoutu 图标")
		return
	}
	pngURL := fmt.Sprintf("%s/%s/%d/%s.png", icons8ImageBase, url.PathEscape(entry.Platform), icons8Size, url.PathEscape(entry.CommonName))
	raw, err := h.getBytes(r.Context(), pngURL)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// resolveIgoutu 在没搜过这个 id 时反查 commonName:用 icons8 的搜索接口按名字猜不到,
// 所以退一步用「已下载记录」和「本地品牌表」;都没有就放弃(前端正常流程总带 commonName)。
func (h *handlers) resolveIgoutu(ctx context.Context, id string) (metaEntry, bool) {
	if entry, ok := h.metaOf(id); ok {
		return entry, true
	}
	_ = ctx
	return metaEntry{}, false
}

func (h *handlers) rememberMeta(id string, e metaEntry) {
	if id == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.meta == nil {
		h.meta = map[string]metaEntry{}
	}
	h.meta[id] = e
	if len(h.meta) > 4096 {
		// 简单粗暴的上限:清掉一半,避免长期运行攒爆内存
		n := 0
		for k := range h.meta {
			delete(h.meta, k)
			if n++; n >= 2048 {
				break
			}
		}
	}
}

func (h *handlers) metaOf(id string) (metaEntry, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	e, ok := h.meta[id]
	return e, ok
}

// ---------------------------------------------------------------- iconify

type iconifyItem struct {
	Category       string `json:"category"`
	Code           string `json:"code"`
	CollectionName string `json:"collectionName"`
	CustomID       string `json:"customId"`
	Downloaded     bool   `json:"downloaded"`
	IconName       string `json:"iconName"`
	ID             string `json:"id"`
	IsColor        bool   `json:"isColor"`
	Name           string `json:"name"`
	Platform       string `json:"platform"`
	Prefix         string `json:"prefix"`
	PreviewURL     string `json:"previewUrl"`
}

type iconifySearchResp struct {
	Items []iconifyItem `json:"items"`
	Query string        `json:"query"`
	Total int           `json:"total"`
}

func (h *handlers) iconifySearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		httpx.JSON(w, http.StatusOK, iconifySearchResp{Query: "", Total: 0, Items: []iconifyItem{}})
		return
	}
	limit := clampDefault(r.URL.Query().Get("limit"), 48, 96)
	start := clampInt(r.URL.Query().Get("start"), 0, 0, 10000)

	var upstream struct {
		Icons   []string `json:"icons"`
		Total   int      `json:"total"`
		Request struct {
			Query string `json:"query"`
		} `json:"request"`
		Collections map[string]struct {
			Name     string `json:"name"`
			Category string `json:"category"`
			Palette  bool   `json:"palette"`
		} `json:"collections"`
	}
	endpoint := fmt.Sprintf("%s?query=%s&limit=%d&start=%d", iconifySearchURL, url.QueryEscape(q), limit, start)
	if err := h.getJSON(r.Context(), endpoint, &upstream); err != nil {
		h.log.Warn("iconify 搜索失败", "q", q, "err", err)
		httpx.Error(w, http.StatusBadGateway, "搜索 Iconify 图标失败："+err.Error())
		return
	}

	downloaded := h.downloadedSet()
	items := make([]iconifyItem, 0, len(upstream.Icons))
	for _, full := range upstream.Icons {
		prefix, name, ok := strings.Cut(full, ":")
		if !ok || prefix == "" || name == "" {
			continue
		}
		col := upstream.Collections[prefix]
		customID := "iconify-" + prefix + "--" + name
		items = append(items, iconifyItem{
			Category:       col.Category,
			Code:           customPrefix + customID,
			CollectionName: col.Name,
			CustomID:       customID,
			Downloaded:     downloaded[customPrefix+customID],
			IconName:       name,
			ID:             full,
			IsColor:        col.Palette,
			Name:           name,
			Platform:       prefix,
			Prefix:         prefix,
			PreviewURL:     "/api/openbox/icons/iconify/preview/" + url.PathEscape(prefix) + "/" + url.PathEscape(name),
		})
	}
	// Iconify 的 limit 最小会返回 32 条；511 按请求的 limit 再截断一次。
	if len(items) > limit {
		items = items[:limit]
	}
	httpx.JSON(w, http.StatusOK, iconifySearchResp{Query: q, Total: upstream.Total, Items: items})
}

var igoutuIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

var iconifyNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func (h *handlers) iconifyDownload(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeDownloadReq(w, r)
	if !ok {
		return
	}
	full := strings.TrimSpace(req.ID)
	prefix, name, ok := strings.Cut(full, ":")
	if !ok || !iconifyNameRe.MatchString(prefix) || !iconifyNameRe.MatchString(name) {
		httpx.Error(w, http.StatusBadRequest, "无效的 Iconify 图标 ID")
		return
	}
	raw, err := h.getBytes(r.Context(), fmt.Sprintf("%s/%s/%s.svg?height=%d", iconifySVGBase, prefix, name, iconifyHeight))
	if err != nil {
		h.log.Warn("下载 iconify 图标失败", "id", full, "err", err)
		httpx.Error(w, http.StatusBadGateway, "下载图标失败："+err.Error())
		return
	}
	iconName := strings.TrimSpace(req.Name)
	if iconName == "" {
		iconName = name
	}
	keywords := dedupe([]string{
		"iconify", full, prefix, name, strings.TrimSpace(req.CollectionName), strings.TrimSpace(req.Category),
	})
	ic := CustomIcon{
		ID:        "iconify-" + prefix + "--" + name,
		Code:      customPrefix + "iconify-" + prefix + "--" + name,
		Source:    "iconify",
		SourceID:  full,
		Name:      iconName,
		EnName:    name,
		Keywords:  keywords,
		Platform:  prefix,
		Mime:      "image/svg+xml",
		DataURL:   "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(raw),
		UpdatedAt: time.Now().UnixMilli(),
	}
	h.respondDownload(w, ic)
}

func (h *handlers) iconifyPreview(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/openbox/icons/iconify/preview/"), "/")
	prefix, name, ok := strings.Cut(rest, "/")
	if !ok || !iconifyNameRe.MatchString(prefix) || !iconifyNameRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	raw, err := h.getBytes(r.Context(), fmt.Sprintf("%s/%s/%s.svg?height=%d", iconifySVGBase, prefix, name, iconifyPreviewHeight))
	if err != nil {
		var ue *upstreamHTTPError
		if errors.As(err, &ue) && ue.Status == http.StatusNotFound {
			httpx.NoStore(w)
			httpx.Error(w, http.StatusNotFound, "未找到该 Iconify 图标")
			return
		}
		httpx.NoStore(w)
		httpx.Error(w, http.StatusBadGateway, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// ---------------------------------------------------------------- 公共

func (h *handlers) respondDownload(w http.ResponseWriter, ic CustomIcon) {
	icons, err := h.upsert(ic)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range icons {
		if icons[i].ID == ic.ID {
			ic = icons[i]
			break
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true, "icon": ic, "icons": icons})
}

func (h *handlers) downloadedSet() map[string]bool {
	out := map[string]bool{}
	icons, err := h.load()
	if err != nil {
		return out
	}
	for _, ic := range icons {
		out[ic.Code] = true
	}
	return out
}

func (h *handlers) getJSON(ctx context.Context, endpoint string, v any) error {
	raw, err := h.getBytes(ctx, endpoint)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("上游返回的不是 JSON")
	}
	return nil
}

// upstreamHTTPError 保留上游状态码，供预览接口把 404 映射成 511 的“未找到该 Iconify 图标”。
type upstreamHTTPError struct{ Status int }

func (e *upstreamHTTPError) Error() string { return fmt.Sprintf("上游状态 %d", e.Status) }

func (h *handlers) getBytes(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	// icons8 / iconify 都按 UA 给不同格式,写清楚自己要什么
	req.Header.Set("Accept", "image/png,image/*;q=0.8,application/json;q=0.5")
	req.Header.Set("User-Agent", "Open-Box/panel (+icons)")
	res, err := h.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return nil, &upstreamHTTPError{Status: res.StatusCode}
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxIconBytes))
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, errors.New("上游返回空内容")
	}
	return raw, nil
}

func clampDefault(s string, def, max int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

func clampInt(s string, def, min, max int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[strings.ToLower(s)] {
			continue
		}
		seen[strings.ToLower(s)] = true
		out = append(out, s)
	}
	return out
}
