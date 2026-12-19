package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "assets"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>INDEX</html>"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "assets", "app-abc123.js"), []byte("console.log(1)"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "favicon.svg"), []byte("<svg/>"), 0o644))
	return dir
}

func get(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestStaticServing(t *testing.T) {
	h := StaticHandler(writeSite(t))

	cases := []struct {
		name, method, target string
		status               int
		bodyHas, cache       string
	}{
		{"根路径", "GET", "/", 200, "INDEX", "no-cache"},
		// 显式 /index.html 301 到 /(509 实测 GET/PUT 都是 301,462 是 200/404,按口径对齐 509)
		{"index.html 重定向", "GET", "/index.html", 301, "", ""},
		{"带哈希资源长缓存", "GET", "/assets/app-abc123.js", 200, "console.log", "public, max-age=31536000, immutable"},
		{"根目录文件", "GET", "/favicon.svg", 200, "<svg/>", ""},
		{"前端路由回落", "GET", "/dashboard/nodes", 200, "INDEX", "no-cache"},
		// 上游 v0.1.509 实测:缺失的带扩展名资源也回 index.html(462 是 404,按口径对齐 509)
		{"缺失资源回落", "GET", "/assets/missing.js", 200, "INDEX", "no-cache"},
		{"缺失带扩展名回落", "GET", "/nope.png", 200, "INDEX", "no-cache"},
		{"目录回落 index", "GET", "/assets", 200, "INDEX", "no-cache"},
		{"路径穿越被规整", "GET", "/../../etc/passwd", 200, "INDEX", "no-cache"},
		{"HEAD", "HEAD", "/", 200, "", "no-cache"},
		// 非 GET 也是入口页(509 实测 POST / → 200 index.html)
		{"POST 回落", "POST", "/", 200, "INDEX", "no-cache"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := get(h, c.method, c.target)
			if rec.Code != c.status {
				t.Fatalf("状态 %d, 期望 %d (%s)", rec.Code, c.status, rec.Body)
			}
			if c.bodyHas != "" && !strings.Contains(rec.Body.String(), c.bodyHas) {
				t.Fatalf("内容 %q 不含 %q", rec.Body, c.bodyHas)
			}
			if c.cache != "" && rec.Header().Get("Cache-Control") != c.cache {
				t.Fatalf("Cache-Control = %q, 期望 %q", rec.Header().Get("Cache-Control"), c.cache)
			}
		})
	}
}

func TestStaticMissingIndex(t *testing.T) {
	h := StaticHandler(t.TempDir())
	rec := get(h, "GET", "/")
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "--web-dir") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestStaticMountedBesideAPI(t *testing.T) {
	s := New(Options{Logger: quietLogger()})
	s.Mux().Handle("/", StaticHandler(writeSite(t)))
	if rec := get(s.Handler(), "GET", "/some/route"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "INDEX") {
		t.Fatalf("%d", rec.Code)
	}
	// /api 下的未知路径必须仍是 404 纯文本,不能被回落成 index.html
	rec := get(s.Handler(), "GET", "/api/unknown")
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "404 page not found") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestStatic511PathAndHeaderRules(t *testing.T) {
	dir := writeSite(t)
	if err := os.WriteFile(filepath.Join(dir, "sw.js"), []byte("sw"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := StaticHandler(dir)
	// /API/... 不是 API 路由,也不回落 index → 404 纯文本
	if rec := get(h, "GET", "/API/health"); rec.Code != 404 || strings.TrimSpace(rec.Body.String()) != "404 page not found" {
		t.Fatalf("API 大小写变体应 404: %d %q", rec.Code, rec.Body)
	}
	// /index.html → 301 ./ 无正文
	rec := get(h, "GET", "/index.html")
	if rec.Code != 301 || rec.Header().Get("Location") != "./" || rec.Body.Len() != 0 || rec.Header().Get("Content-Type") != "" {
		t.Fatalf("index.html 重定向不符: %d %v %q", rec.Code, rec.Header(), rec.Body)
	}
	if rec := get(h, "GET", "/foo/index.html"); rec.Code != 301 || rec.Header().Get("Location") != "./" || rec.Body.Len() != 0 {
		t.Fatalf("目录下 index.html 重定向不符: %d %v", rec.Code, rec.Header())
	}
	// sw.js:application/javascript + no-store
	rec = get(h, "GET", "/sw.js")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/javascript") {
		t.Fatalf("sw.js 头不符: %d %v", rec.Code, rec.Header())
	}
}
