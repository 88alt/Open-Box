package latency

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/controllerproxy"
	"github.com/timeflysoon/Open-Box/backend/internal/latencyhistory"
	"github.com/timeflysoon/Open-Box/backend/internal/probe"
)

// fakeDelayKernel 起一个假的 Clash API,按 status / body 回话,并记下最后一次请求的路径与参数。
func fakeDelayKernel(t *testing.T, status int, body string) (*handlers, *string, *string) {
	t.Helper()
	var path, query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, query = r.URL.EscapedPath(), r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	h := &handlers{Deps{Kernel: func() (controllerproxy.Target, error) {
		return controllerproxy.Target{Addr: strings.TrimPrefix(srv.URL, "http://"), Secret: "s3"}, nil
	}}}
	return h, &path, &query
}

func TestRunStoredUsesKernelFirst(t *testing.T) {
	h, path, query := fakeDelayKernel(t, http.StatusOK, `{"delay":123,"reused":false}`)
	jobs := []probe.Job{{Tag: "节点/一", URL: "http://www.gstatic.com/generate_204", Expected: "204"}}
	done := 0
	res, err := h.runStored(context.Background(), jobs, probe.Options{Timeout: 5 * time.Second}, func(int) { done++ })
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || !res[0].OK || res[0].Ms != 123 {
		t.Fatalf("结果不对: %+v", res)
	}
	if done != 1 {
		t.Fatalf("进度回调 %d 次,应为 1", done)
	}
	if want := "/proxies/%E8%8A%82%E7%82%B9%2F%E4%B8%80/delay"; *path != want {
		t.Fatalf("路径 = %q,应为 %q", *path, want)
	}
	// 与上游手动测速同一套参数:不强制、15 秒去重、interactive 档,可接受状态码原样带上。
	for _, kv := range []string{"interval=15000", "priority=interactive", "timeout=5000", "expected=204", "url=http%3A%2F%2Fwww.gstatic.com%2Fgenerate_204"} {
		if !strings.Contains(*query, kv) {
			t.Fatalf("参数缺 %s: %s", kv, *query)
		}
	}
	if strings.Contains(*query, "force=") {
		t.Fatalf("手动测速不该带 force(要走内核 15 秒复用): %s", *query)
	}
}

func TestRunStoredKernelTimeoutAndFailure(t *testing.T) {
	h, _, _ := fakeDelayKernel(t, http.StatusGatewayTimeout, `{"message":"Timeout"}`)
	res, err := h.runStored(context.Background(), []probe.Job{{Tag: "a", URL: "http://x/204"}}, probe.Options{Timeout: time.Second}, nil)
	if err != nil || len(res) != 1 || res[0].OK || res[0].Reason != "timeout" {
		t.Fatalf("504 应判超时且不回落: %+v %v", res, err)
	}

	h, _, _ = fakeDelayKernel(t, http.StatusServiceUnavailable, `{"message":"An error occurred in the delay test"}`)
	res, err = h.runStored(context.Background(), []probe.Job{{Tag: "a", URL: "http://x/204"}}, probe.Options{Timeout: time.Second}, nil)
	if err != nil || len(res) != 1 || res[0].OK || res[0].Reason != "error" || res[0].Error != "连接失败" {
		t.Fatalf("503 应判失败且不回落: %+v %v", res, err)
	}
}

func TestRunStoredKeepsReusedFlag(t *testing.T) {
	h, _, _ := fakeDelayKernel(t, http.StatusOK, `{"delay":88,"reused":true}`)
	res, err := h.runStored(context.Background(), []probe.Job{{Tag: "a", URL: "http://x/204"}}, probe.Options{Timeout: time.Second}, nil)
	if err != nil || len(res) != 1 || !res[0].Reused || res[0].Ms != 88 {
		t.Fatalf("应保留 reused 标记(手动测速仍要把这次结果记进历史): %+v %v", res, err)
	}
}

func TestRecordIncludesReusedAndMarksProbe(t *testing.T) {
	f := &fakeHist{hist: latencyhistory.History{}}
	h := &handlers{Deps{History: f}}
	jobs := []storedJob{{Tag: "a"}, {Tag: "b"}}
	res := []probe.Result{{OK: true, Ms: 10, Reused: true}, {OK: true, Ms: 20}}
	if h.record(context.Background(), jobs, res) == nil {
		t.Fatal("应返回历史")
	}
	if len(f.got) != 2 || f.got[0].Name != "a" || f.got[1].Name != "b" ||
		f.got[0].Sample.Src != "probe" || f.got[1].Sample.Src != "probe" {
		t.Fatalf("a、b 都应记为 probe(a 虽然 reused 但内核后台健康检查没记过): %+v", f.got)
	}
}

func TestNormalizeExpectedStatus(t *testing.T) {
	for in, want := range map[string]string{
		"":               "",
		"*":              "",
		" 204 ":          "204",
		"200-399/204":    "200-399/204",
		"200 - 399, 204": "200-399/204",
		"200-200":        "200",
		"200-299,,302":   "200-299/302",
	} {
		if got := normalizeExpectedStatus(in); got != want {
			t.Errorf("normalizeExpectedStatus(%q)=%q want %q", in, got, want)
		}
	}
}
