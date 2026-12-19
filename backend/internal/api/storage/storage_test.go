package storage

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

func newHandler(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	// 测试结束关掉共享连接:Windows 上不关会让 t.TempDir 清理撞上文件占用
	t.Cleanup(func() { _ = st.Close() })
	mux := http.NewServeMux()
	Register(mux, Deps{Store: st})
	return mux, st
}

func call(h http.Handler, method, path, body string) (int, map[string]any) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m
}

func TestSettingsRoundTrip(t *testing.T) {
	h, _ := newHandler(t)

	code, body := call(h, "GET", "/api/storage", "")
	if code != 200 {
		t.Fatal(code)
	}
	if e, ok := body["entries"].(map[string]any); !ok || len(e) != 0 {
		t.Fatalf("初始应返回空 entries 对象(前端按对象读取): %v", body)
	}

	put := `{"entries":{"config/language":"zh-CN","config/theme":"dark"}}`
	if code, body = call(h, "PUT", "/api/storage", put); code != 200 || body["count"] != float64(2) {
		t.Fatalf("%d %v", code, body)
	}
	_, body = call(h, "GET", "/api/storage", "")
	e := body["entries"].(map[string]any)
	if e["config/language"] != "zh-CN" || e["config/theme"] != "dark" || len(e) != 2 {
		t.Fatalf("读回不一致: %v", e)
	}

	// 整体替换:没出现的键被删除
	call(h, "PUT", "/api/storage", `{"entries":{"config/theme":"light"}}`)
	_, body = call(h, "GET", "/api/storage", "")
	if e = body["entries"].(map[string]any); len(e) != 1 || e["config/theme"] != "light" {
		t.Fatalf("PUT 应整体替换: %v", e)
	}

	// 清空
	call(h, "PUT", "/api/storage", `{"entries":{}}`)
	_, body = call(h, "GET", "/api/storage", "")
	if e = body["entries"].(map[string]any); len(e) != 0 {
		t.Fatalf("应已清空: %v", e)
	}
}

func TestSettingsDropsInvalidEntries(t *testing.T) {
	h, _ := newHandler(t)
	put := `{"entries":{
		"config/ok":"1",
		"other/key":"x",
		"config/access-password-authenticated":"true",
		"` + "config/" + strings.Repeat("k", 300) + `":"long"
	}}`
	if code, body := call(h, "PUT", "/api/storage", put); code != 200 || body["count"] != float64(1) {
		t.Fatalf("%d %v", code, body)
	}
	_, body := call(h, "GET", "/api/storage", "")
	if e := body["entries"].(map[string]any); len(e) != 1 || e["config/ok"] != "1" {
		t.Fatalf("只应保留合规条目: %v", e)
	}
	// 511: entries 缺失或值不是字符串 -> 400(不再静默丢弃)。
	for _, bad := range []string{`{}`, `{"entries":null}`, `{"entries":[]}`, `{"entries":{"config/number":5}}`} {
		if code, body := call(h, "PUT", "/api/storage", bad); code != 400 || body["message"] != "entries must be an object with string values" {
			t.Fatalf("坏 entries %s: %d %v", bad, code, body)
		}
	}
}

func TestSettingsPatch(t *testing.T) {
	h, _ := newHandler(t)
	call(h, "PUT", "/api/storage", `{"entries":{"config/a":"1","config/b":"2"}}`)
	code, body := call(h, "PATCH", "/api/storage", `{"entries":{"config/c":"3"},"removed":["config/a"]}`)
	if code != 200 || body["ok"] != true || body["updated"] != float64(1) || body["removed"] != float64(1) {
		t.Fatalf("PATCH: %d %v", code, body)
	}
	_, got := call(h, "GET", "/api/storage", "")
	e := got["entries"].(map[string]any)
	if len(e) != 2 || e["config/b"] != "2" || e["config/c"] != "3" {
		t.Fatalf("PATCH 后内容: %v", e)
	}
	if code, body := call(h, "PATCH", "/api/storage", `{}`); code != 200 || body["updated"] != float64(0) || body["removed"] != float64(0) {
		t.Fatalf("PATCH 空体: %d %v", code, body)
	}
	for _, bad := range []string{`{"entries":{"config/a":1}}`, `{"removed":"x"}`, `{"removed":[1]}`} {
		if code, body := call(h, "PATCH", "/api/storage", bad); code != 400 || body["message"] != "entries must be an object with string values and removed must be an array of keys" {
			t.Fatalf("坏 PATCH %s: %d %v", bad, code, body)
		}
	}
}

func TestSettingsLimitsAndBadInput(t *testing.T) {
	h, _ := newHandler(t)
	if code, _ := call(h, "PUT", "/api/storage", `nope`); code != 400 {
		t.Fatalf("非 JSON 应 400: %d", code)
	}
	var sb strings.Builder
	sb.WriteString(`{"entries":{`)
	for i := 0; i <= maxEntries; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(`"config/k` + strings.Repeat("x", 1) + string(rune('a'+i%26)) + string(rune('a'+(i/26)%26)) + string(rune('a'+(i/676)%26)) + `":"v"`)
	}
	sb.WriteString(`}}`)
	if code, _ := call(h, "PUT", "/api/storage", sb.String()); code != 413 {
		t.Fatalf("条目过多应 413: %d", code)
	}
	huge := `{"entries":{"config/a":"` + strings.Repeat("x", maxSettingsBody) + `"}}`
	if code, _ := call(h, "PUT", "/api/storage", huge); code != 413 {
		t.Fatalf("请求体过大应 413: %d", code)
	}
	if code, _ := call(h, "POST", "/api/storage", `{}`); code != 404 {
		t.Fatalf("POST 应 404: %d", code)
	}
}

func TestBackgroundImage(t *testing.T) {
	h, _ := newHandler(t)

	if code, body := call(h, "GET", "/api/background-image", ""); code != 200 || body["image"] != "" {
		t.Fatalf("初始应返回空字符串: %d %v", code, body)
	}
	img := "data:image/png;base64,iVBORw0KGgo="
	if code, _ := call(h, "PUT", "/api/background-image", `{"image":"`+img+`"}`); code != 200 {
		t.Fatal(code)
	}
	if _, body := call(h, "GET", "/api/background-image", ""); body["image"] != img {
		t.Fatalf("读回不一致: %v", body)
	}
	if code, _ := call(h, "DELETE", "/api/background-image", ""); code != 200 {
		t.Fatal(code)
	}
	if _, body := call(h, "GET", "/api/background-image", ""); body["image"] != "" {
		t.Fatalf("删除后应为空: %v", body)
	}
	if code, _ := call(h, "DELETE", "/api/background-image", ""); code != 200 {
		t.Fatalf("重复删除不应报错: %d", code)
	}
}

func TestBackgroundImageValidation(t *testing.T) {
	h, _ := newHandler(t)
	// 511: 只要求 image 是字符串(任意字符串可保存),返回 ok+size。
	for _, body := range []string{`{"image":""}`, `{"image":"hello"}`, `{"image":"javascript:alert(1)"}`} {
		if code, got := call(h, "PUT", "/api/background-image", body); code != 200 || got["ok"] != true || got["size"] == nil {
			t.Errorf("%s: 应 200, 得到 %d %v", body, code, got)
		}
	}
	for name, body := range map[string]string{
		"缺字段":  `{}`,
		"null": `{"image":null}`,
		"数字":   `{"image":123}`,
	} {
		if code, got := call(h, "PUT", "/api/background-image", body); code != 400 || got["message"] != "image must be a string" {
			t.Errorf("%s: 应 400 image must be a string, 得到 %d %v", name, code, got)
		}
	}
	huge := `{"image":"` + strings.Repeat("A", maxImageBody) + `"}`
	if code, _ := call(h, "PUT", "/api/background-image", huge); code != 413 {
		t.Fatalf("过大应 413: %d", code)
	}
}
