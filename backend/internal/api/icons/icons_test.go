package icons

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// stub 是一个按 URL 分派的假上游:icons8 搜索/PNG、iconify 搜索/SVG。
type stub struct {
	hits []string
}

func (s *stub) RoundTrip(r *http.Request) (*http.Response, error) {
	s.hits = append(s.hits, r.URL.String())
	resp := func(ctype string, body []byte) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": []string{ctype}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    r,
		}, nil
	}
	switch {
	case strings.Contains(r.URL.Host, "search.icons8.com"):
		return resp("application/json", []byte(`{"parameters":{"countAll":42},"icons":[
			{"id":"17904","name":"谷歌徽标","commonName":"google-logo","category":"标志","platform":"ios7","isColor":false},
			{"id":"mf4ZGGJQaEqm","name":"谷歌徽标","commonName":"google-logo--v2","category":"标志","platform":"ios7","isColor":false}]}`))
	case strings.Contains(r.URL.Host, "img.icons8.com"):
		return resp("image/png", []byte("\x89PNG-fake"))
	case strings.Contains(r.URL.Host, "api.iconify.design") && strings.Contains(r.URL.Path, "/search"):
		return resp("application/json", []byte(`{"icons":["mdi:google","coolicons:google"],"total":2,"collections":{"mdi":{"name":"Material Design Icons","category":"Material"}}}`))
	case strings.Contains(r.URL.Host, "api.iconify.design") && strings.Contains(r.URL.Path, "nope"):
		return &http.Response{StatusCode: 404, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("not found")), Request: r}, nil
	case strings.Contains(r.URL.Host, "api.iconify.design"):
		return resp("image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path fill="currentColor" d="M0 0h24v24H0z"/></svg>`))
	}
	return resp("application/json", []byte(`{}`))
}

func newTest(t *testing.T) (*http.ServeMux, *stub, *store.Store) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	s := &stub{}
	mux := http.NewServeMux()
	Register(mux, Deps{Store: st, Client: &http.Client{Transport: s}})
	return mux, s, st
}

func call(t *testing.T, mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("响应不是 JSON: %s", rec.Body.String())
	}
	return v
}

func TestIgoutuSearchMapsItems(t *testing.T) {
	mux, stub, _ := newTest(t)
	rec := call(t, mux, http.MethodGet, "/api/openbox/icons/igoutu/search?q=google&amount=5", "")
	if rec.Code != 200 {
		t.Fatalf("状态 %d: %s", rec.Code, rec.Body.String())
	}
	body := decode(t, rec)
	if body["query"] != "google" || body["total"].(float64) != 42 {
		t.Fatalf("query/total 不对: %v", body)
	}
	items := body["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items 数量 %d", len(items))
	}
	first := items[0].(map[string]any)
	want := map[string]any{
		"code":       "custom:igoutu-17904",
		"customId":   "igoutu-17904",
		"id":         "17904",
		"commonName": "google-logo",
		"previewUrl": "/api/openbox/icons/igoutu/preview/17904",
		"downloaded": false,
	}
	for k, v := range want {
		if first[k] != v {
			t.Fatalf("%s = %v, 期望 %v", k, first[k], v)
		}
	}
	// 大写 id 存本地时小写(与上游一致:custom:igoutu-mf4zggjqaeqm)
	if second := items[1].(map[string]any); second["code"] != "custom:igoutu-mf4zggjqaeqm" {
		t.Fatalf("大写 id 没有小写: %v", second["code"])
	}
	if !strings.Contains(stub.hits[0], "term=google") || !strings.Contains(stub.hits[0], "language=zh") || strings.Contains(stub.hits[0], "platform=ios7") {
		t.Fatalf("上游参数不对: %s", stub.hits[0])
	}
}

func TestIgoutuDownloadStoresAndServes(t *testing.T) {
	mux, _, _ := newTest(t)
	body := `{"id":"17904","name":"谷歌徽标","commonName":"google-logo","platform":"ios7","category":"标志","query":"google"}`
	rec := call(t, mux, http.MethodPost, "/api/openbox/icons/igoutu/download", body)
	if rec.Code != 200 {
		t.Fatalf("下载状态 %d: %s", rec.Code, rec.Body.String())
	}
	out := decode(t, rec)
	icon := out["icon"].(map[string]any)
	for k, want := range map[string]any{
		"id": "igoutu-17904", "code": "custom:igoutu-17904", "source": "igoutu",
		"sourceId": "17904", "mime": "image/png", "inUse": false, "refCount": float64(0),
	} {
		if icon[k] != want {
			t.Fatalf("%s = %v, 期望 %v", k, icon[k], want)
		}
	}
	if !strings.HasPrefix(icon["dataUrl"].(string), "data:image/png;base64,") {
		t.Fatalf("dataUrl 不对: %v", icon["dataUrl"])
	}
	if kw := icon["keywords"].([]any); kw[0] != "igoutu" || kw[1] != "17904" || kw[2] != "谷歌徽标" {
		t.Fatalf("keywords 不对: %v", kw)
	}

	// 列表里能看到,而且标成已下载
	list := decode(t, call(t, mux, http.MethodGet, "/api/openbox/icons/custom", ""))
	if len(list["icons"].([]any)) != 1 {
		t.Fatalf("列表数量 %d", len(list["icons"].([]any)))
	}

	// 再搜一次:这一条应当带 downloaded=true
	search := decode(t, call(t, mux, http.MethodGet, "/api/openbox/icons/igoutu/search?q=google", ""))
	if !search["items"].([]any)[0].(map[string]any)["downloaded"].(bool) {
		t.Fatal("已下载的图标没有标 downloaded")
	}

	// GET /custom/{id} 直接吐图片
	img := call(t, mux, http.MethodGet, "/api/openbox/icons/custom/igoutu-17904", "")
	if img.Code != 200 || img.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("取图标状态 %d / %s", img.Code, img.Header().Get("Content-Type"))
	}

	// 删除后回到空列表
	del := call(t, mux, http.MethodDelete, "/api/openbox/icons/custom/igoutu-17904", "")
	if del.Code != 200 {
		t.Fatalf("删除状态 %d: %s", del.Code, del.Body.String())
	}
	if got := decode(t, del)["code"]; got != "custom:igoutu-17904" {
		t.Fatalf("删除返回 code = %v", got)
	}
	empty := decode(t, call(t, mux, http.MethodGet, "/api/openbox/icons/custom", ""))
	if len(empty["icons"].([]any)) != 0 {
		t.Fatal("删除后列表不为空")
	}
}

func TestDeleteBlockedWhenReferenced(t *testing.T) {
	mux, _, st := newTest(t)
	if err := st.Save("profile", map[string]any{
		"policies": []any{map[string]any{"name": "流媒体", "icon": "custom:igoutu-17904"}},
	}); err != nil {
		t.Fatal(err)
	}
	icon := CustomIcon{
		ID: "igoutu-17904", Code: "custom:igoutu-17904", Source: "igoutu", SourceID: "17904",
		Name: "谷歌徽标", Mime: "image/png",
		DataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("png")),
	}
	if _, err := (&handlers{st: st, meta: map[string]metaEntry{}}).upsert(icon); err != nil {
		t.Fatal(err)
	}
	rec := call(t, mux, http.MethodDelete, "/api/openbox/icons/custom/igoutu-17904", "")
	if rec.Code != 409 {
		t.Fatalf("状态 %d,期望 409: %s", rec.Code, rec.Body.String())
	}
	body := decode(t, rec)
	if refs := body["refs"].([]any); len(refs) != 1 || refs[0] != "流媒体" {
		t.Fatalf("refs = %v", body["refs"])
	}
}

func TestIconifySearchAndDownload(t *testing.T) {
	mux, _, _ := newTest(t)
	rec := call(t, mux, http.MethodGet, "/api/openbox/icons/iconify/search?q=google&limit=5", "")
	if rec.Code != 200 {
		t.Fatalf("状态 %d: %s", rec.Code, rec.Body.String())
	}
	items := decode(t, rec)["items"].([]any)
	first := items[0].(map[string]any)
	for k, want := range map[string]any{
		"code":           "custom:iconify-mdi--google",
		"customId":       "iconify-mdi--google",
		"id":             "mdi:google",
		"collectionName": "Material Design Icons",
		"category":       "Material",
		"platform":       "mdi",
		"iconName":       "google",
		"previewUrl":     "/api/openbox/icons/iconify/preview/mdi/google",
	} {
		if first[k] != want {
			t.Fatalf("%s = %v, 期望 %v", k, first[k], want)
		}
	}

	dl := call(t, mux, http.MethodPost, "/api/openbox/icons/iconify/download",
		`{"id":"mdi:google","name":"google","collectionName":"Material Design Icons","category":"Material","query":"google"}`)
	if dl.Code != 200 {
		t.Fatalf("下载状态 %d: %s", dl.Code, dl.Body.String())
	}
	icon := decode(t, dl)["icon"].(map[string]any)
	if icon["mime"] != "image/svg+xml" || icon["id"] != "iconify-mdi--google" {
		t.Fatalf("icon = %v", icon)
	}
	kw := icon["keywords"].([]any)
	if kw[0] != "iconify" || kw[1] != "mdi:google" || kw[2] != "mdi" || kw[3] != "google" {
		t.Fatalf("keywords = %v", kw)
	}

	svg := call(t, mux, http.MethodGet, "/api/openbox/icons/iconify/preview/mdi/google", "")
	if svg.Code != 200 || !strings.Contains(svg.Header().Get("Content-Type"), "svg") {
		t.Fatalf("预览 %d / %s", svg.Code, svg.Header().Get("Content-Type"))
	}
}

func TestEmptyQueryIsEmptyResult(t *testing.T) {
	mux, stub, _ := newTest(t)
	for _, ep := range []string{"/api/openbox/icons/igoutu/search?q=", "/api/openbox/icons/iconify/search?q=%20"} {
		rec := call(t, mux, http.MethodGet, ep, "")
		if rec.Code != 200 {
			t.Fatalf("%s 状态 %d", ep, rec.Code)
		}
		if got := decode(t, rec)["total"].(float64); got != 0 {
			t.Fatalf("%s total = %v", ep, got)
		}
	}
	if len(stub.hits) != 0 {
		t.Fatalf("空关键词不该打上游: %v", stub.hits)
	}
}

func TestPreviewNotFoundMatches511(t *testing.T) {
	mux, _, _ := newTest(t)
	rec := call(t, mux, http.MethodGet, "/api/openbox/icons/iconify/preview/nope", "")
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "404 page not found") {
		t.Fatalf("iconify 缺段应 plain 404: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, mux, http.MethodGet, "/api/openbox/icons/iconify/preview/nope/nope", "")
	if rec.Code != 404 || decode(t, rec)["error"] != "未找到该 Iconify 图标" {
		t.Fatalf("iconify 上游 404: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, mux, http.MethodGet, "/api/openbox/icons/igoutu/preview/nope", "")
	if rec.Code != 502 || decode(t, rec)["error"] != "未找到该 igoutu 图标" {
		t.Fatalf("igoutu 未知 id: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, mux, http.MethodGet, "/api/openbox/icons/igoutu/preview/a/b", "")
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "404 page not found") {
		t.Fatalf("igoutu 多余段应 plain 404: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDownloadBadJSONAndNonStringIDMatch511(t *testing.T) {
	mux, stub, _ := newTest(t)
	cases := []struct {
		ep, body, want string
	}{
		{"/api/openbox/icons/igoutu/download", "{", "请求格式无效"},
		{"/api/openbox/icons/igoutu/download", "[]", "请求格式无效"},
		{"/api/openbox/icons/igoutu/download", "null", "请求格式无效"},
		{"/api/openbox/icons/igoutu/download", `{"id":1}`, "无效的 igoutu 图标 ID"},
		{"/api/openbox/icons/iconify/download", "{", "请求格式无效"},
		{"/api/openbox/icons/iconify/download", "[]", "请求格式无效"},
		{"/api/openbox/icons/iconify/download", "null", "请求格式无效"},
		{"/api/openbox/icons/iconify/download", `{"id":1}`, "无效的 Iconify 图标 ID"},
		{"/api/openbox/icons/iconify/download", `{"id":null}`, "无效的 Iconify 图标 ID"},
	}
	for _, c := range cases {
		rec := call(t, mux, http.MethodPost, c.ep, c.body)
		if rec.Code != 400 || decode(t, rec)["error"] != c.want {
			t.Fatalf("%s %s: %d %s", c.ep, c.body, rec.Code, rec.Body.String())
		}
	}
	if len(stub.hits) != 0 {
		t.Fatalf("无效请求不该打上游: %v", stub.hits)
	}
}
