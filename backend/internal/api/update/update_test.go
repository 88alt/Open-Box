package update

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/update"
)

func newMux(t *testing.T, gh http.Handler) *http.ServeMux {
	t.Helper()
	srv := httptest.NewServer(gh)
	t.Cleanup(srv.Close)
	mux := http.NewServeMux()
	Register(mux, Deps{Service: &update.Service{Checker: &update.Checker{APIBase: srv.URL, Arch: "amd64"}, Version: "v0.1.1"}})
	return mux
}

func do(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestEndpoints(t *testing.T) {
	gh := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			_, _ = w.Write([]byte(`[{"tag_name":"v0.1.5","assets":[{"name":"openbox-v0.1.5-linux-amd64.tar.gz","browser_download_url":"https://dl.example/a.tgz","size":1}]}]`))
		case strings.Contains(r.URL.Path, "/releases/tags/v0.1.5"):
			_, _ = w.Write([]byte(`{"tag_name":"v0.1.5","body":"说明"}`))
		default:
			w.WriteHeader(404)
		}
	})
	mux := newMux(t, gh)

	rec := do(mux, "GET", "/api/openbox/update/status", "")
	var st map[string]any
	json.Unmarshal(rec.Body.Bytes(), &st)
	prog := st["status"].(map[string]any)
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "" || st["version"] != "v0.1.1" || prog["running"] != false || st["logTail"] != "" ||
		prog["pid"] != "" || prog["attempts"] != "" || prog["item"] != "" || prog["source"] != "" || prog["sourceLabel"] != "" || prog["speedBps"] != nil {
		t.Errorf("status: %d %s", rec.Code, rec.Body)
		t.Errorf("status: %d %s", rec.Code, rec.Body)
	}
	rec = do(mux, "GET", "/api/openbox/update/check", "")
	var chk update.CheckResult
	json.Unmarshal(rec.Body.Bytes(), &chk)
	if rec.Code != 200 || chk.Latest != "v0.1.5" || !chk.HasUpdate || chk.Current != "v0.1.1" {
		t.Errorf("check: %d %s", rec.Code, rec.Body)
	}
	rec = do(mux, "GET", "/api/openbox/update/notes?latest=v0.1.5", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"body":"说明"`) {
		t.Errorf("notes: %d %s", rec.Code, rec.Body)
	}
	rec = do(mux, "GET", "/api/openbox/update/notes?latest=v9.9.9", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"note":null`) || !strings.Contains(rec.Body.String(), `"error"`) {
		t.Errorf("notes 取不到也回 200: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, "POST", "/api/openbox/update/cancel", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) || !strings.Contains(rec.Body.String(), `"output":"none"`) || !strings.Contains(rec.Body.String(), `"result":"none"`) {
		t.Errorf("cancel: %d %s", rec.Code, rec.Body)
	}
}

func TestCheckFailureIs503WithReason(t *testing.T) {
	mux := newMux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	rec := do(mux, "GET", "/api/openbox/update/check", "")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"message"`) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

func TestRun(t *testing.T) {
	mux := newMux(t, http.NotFoundHandler())
	// 没配镜像前缀时不能用镜像通道
	if rec := do(mux, "POST", "/api/openbox/update/run", `{"channel":"mirror"}`); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "镜像前缀") {
		t.Errorf("run mirror: %d %s", rec.Code, rec.Body)
	}
	// 直连:立即返回 200,进度靠轮询 status
	if rec := do(mux, "POST", "/api/openbox/update/run", `{"channel":"direct"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Errorf("run direct: %d %s", rec.Code, rec.Body)
	}
	// 511: 未知通道按 auto 处理(不是 400);已有任务在跑时可能是 409。
	if rec := do(mux, "POST", "/api/openbox/update/run", `{"channel":"x"}`); rec.Code != http.StatusOK && rec.Code != http.StatusConflict {
		t.Errorf("未知通道应按 auto 处理: %d %s", rec.Code, rec.Body)
	}
	// 511: 坏请求体也按 auto 处理(不返回 400)。
	if rec := do(mux, "POST", "/api/openbox/update/run", `{`); rec.Code != http.StatusOK && rec.Code != http.StatusConflict {
		t.Errorf("坏请求体应按 auto 处理: %d %s", rec.Code, rec.Body)
	}
	for _, c := range [][2]string{{"POST", "/api/openbox/update/status"}, {"GET", "/api/openbox/update/run"}, {"POST", "/api/openbox/update/check"}} {
		if rec := do(mux, c[0], c[1], ""); rec.Code != http.StatusNotFound {
			t.Errorf("%v: %d", c, rec.Code)
		}
	}
}
