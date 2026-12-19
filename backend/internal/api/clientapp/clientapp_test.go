package clientapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/clientapp"
)

type fake struct {
	info clientapp.Info
	err  error
}

func (f fake) Info(context.Context) (clientapp.Info, error) { return f.info, f.err }

func call(t *testing.T, d Deps, method string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, d)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, "/api/openbox/client-app/info", strings.NewReader("")))
	return rec
}

func TestInfoOK(t *testing.T) {
	rec := call(t, Deps{Service: fake{info: clientapp.Info{
		RouterID: "0123456789abcdef0123456789abcdef", RouterName: "Open-Box", PanelPort: 3036,
		LanAddresses: []string{"192.168.5.1"}, LanSubnets: []string{"192.168.5.0/24"},
		ShareRegions: clientapp.DefaultShareRegions(), DefaultShareRegions: clientapp.DefaultShareRegions(),
	}}}, http.MethodGet)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "" {
		t.Errorf("Cache-Control = %q", cc)
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["routerId"] != "0123456789abcdef0123456789abcdef" || m["panelPort"] != float64(3036) {
		t.Errorf("%s", rec.Body)
	}
	if v, ok := m["egressCountry"]; !ok || v != nil {
		t.Errorf("egressCountry 应在且为 null: %s", rec.Body)
	}
}

func TestInfoErrors(t *testing.T) {
	if rec := call(t, Deps{Service: fake{err: errors.New("磁盘满了")}}, http.MethodGet); rec.Code != 500 || !strings.Contains(rec.Body.String(), "磁盘满了") {
		t.Errorf("服务出错: %d %s", rec.Code, rec.Body)
	}
	if rec := call(t, Deps{}, http.MethodGet); rec.Code != 503 {
		t.Errorf("没接服务: %d %s", rec.Code, rec.Body)
	}
	if rec := call(t, Deps{Service: fake{}}, http.MethodPost); rec.Code != 404 {
		t.Errorf("POST: %d", rec.Code)
	}
}

type fakeConfig struct {
	is      clientapp.Issue
	err     error
	enabled bool
	setArg  *bool
}

func (f *fakeConfig) ClientConfig(context.Context) (clientapp.Issue, error) { return f.is, f.err }
func (f *fakeConfig) Issued(context.Context) (clientapp.Issue, error)       { return f.is, f.err }
func (f *fakeConfig) SetClientConfigEnabled(_ context.Context, on bool) (bool, error) {
	f.setArg = &on
	return on, f.err
}
func (f *fakeConfig) RotateClientConfig(context.Context) (clientapp.Issue, error) {
	f.is.PairCode = "ROTATED2"
	return f.is, f.err
}

func callPath(t *testing.T, d Deps, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, d)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestClientConfigGetShape(t *testing.T) {
	f := &fakeConfig{is: clientapp.Issue{Enabled: true, PairCode: "ABCD2345", Nonce: "0123456789abcdef", LastSyncAt: 5,
		RouterID: "0123456789abcdef0123456789abcdef", RouterName: "Open-Box", LanAddresses: []string{"192.168.5.1"}, PanelPort: 3036}}
	rec := callPath(t, Deps{Config: f}, http.MethodGet, "/api/openbox/client-config", "")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("%d %v %s", rec.Code, rec.Header(), rec.Body)
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	// 前端 OpenboxClientConfigIssue 的八个字段一个不少
	for _, k := range []string{"enabled", "pairCode", "nonce", "lastSyncAt", "routerId", "routerName", "lanAddresses", "panelPort"} {
		if _, ok := m[k]; !ok {
			t.Errorf("缺字段 %s: %s", k, rec.Body)
		}
	}
	if m["pairCode"] != "ABCD2345" || m["lastSyncAt"] != float64(5) || m["enabled"] != true {
		t.Errorf("%s", rec.Body)
	}
}

func TestClientConfigEnabled(t *testing.T) {
	f := &fakeConfig{}
	rec := callPath(t, Deps{Config: f}, http.MethodPut, "/api/openbox/client-config/enabled", `{"enabled":true}`)
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"enabled":true}` || f.setArg == nil || !*f.setArg {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = callPath(t, Deps{Config: f}, http.MethodPut, "/api/openbox/client-config/enabled", `{"enabled":false}`)
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"enabled":false}` || *f.setArg {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	// 511:缺 enabled/null/坏 JSON/数组/超限 → 400 enabled must be a boolean,不调用服务
	for _, bad := range []string{``, `{}`, `{"enabled":null}`, `[]`, `{"enabled":true} x`, `not json`, `{"enabled":true,"pad":"` + strings.Repeat("x", 2000) + `"}`} {
		f2 := &fakeConfig{}
		rec = callPath(t, Deps{Config: f2}, http.MethodPut, "/api/openbox/client-config/enabled", bad)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "enabled must be a boolean") || f2.setArg != nil {
			t.Errorf("%q: %d %s called=%v", bad, rec.Code, rec.Body, f2.setArg != nil)
		}
	}
	// 511:键存在但不是布尔值(除 null)→ 按 false 保存并回 200
	for _, nonBool := range []string{`{"enabled":"true"}`, `{"enabled":1}`} {
		f2 := &fakeConfig{}
		rec = callPath(t, Deps{Config: f2}, http.MethodPut, "/api/openbox/client-config/enabled", nonBool)
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"enabled":false}` || f2.setArg == nil || *f2.setArg {
			t.Errorf("%q: %d %s called=%v", nonBool, rec.Code, rec.Body, f2.setArg != nil)
		}
	}
}

func TestClientConfigRotate(t *testing.T) {
	f := &fakeConfig{is: clientapp.Issue{PairCode: "ABCD2345", LanAddresses: []string{}}}
	rec := callPath(t, Deps{Config: f}, http.MethodPost, "/api/openbox/client-config/rotate", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ROTATED2") || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestClientConfigErrorsAndMethods(t *testing.T) {
	boom := &fakeConfig{err: errors.New("磁盘满了")}
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/openbox/client-config", ""},
		{http.MethodPut, "/api/openbox/client-config/enabled", `{"enabled":true}`},
		{http.MethodPost, "/api/openbox/client-config/rotate", ""},
	} {
		if rec := callPath(t, Deps{Config: boom}, c.method, c.path, c.body); rec.Code != 500 || !strings.Contains(rec.Body.String(), "磁盘满了") {
			t.Errorf("%s %s 服务出错: %d %s", c.method, c.path, rec.Code, rec.Body)
		}
		if rec := callPath(t, Deps{}, c.method, c.path, c.body); rec.Code != 503 {
			t.Errorf("%s %s 没接服务: %d", c.method, c.path, rec.Code)
		}
	}
	for _, c := range []struct{ method, path string }{
		{http.MethodPost, "/api/openbox/client-config"},
		{http.MethodGet, "/api/openbox/client-config/enabled"},
		{http.MethodPost, "/api/openbox/client-config/enabled"},
		{http.MethodGet, "/api/openbox/client-config/rotate"},
		{http.MethodPut, "/api/openbox/client-config/rotate"},
	} {
		if rec := callPath(t, Deps{Config: &fakeConfig{}}, c.method, c.path, ""); rec.Code != 404 {
			t.Errorf("%s %s: %d", c.method, c.path, rec.Code)
		}
	}
	// 出错响应里不能带配对码
	leak := &fakeConfig{is: clientapp.Issue{PairCode: "SECRET22"}, err: errors.New("失败")}
	if rec := callPath(t, Deps{Config: leak}, http.MethodGet, "/api/openbox/client-config", ""); strings.Contains(rec.Body.String(), "SECRET22") {
		t.Errorf("错误响应泄露了配对码: %s", rec.Body)
	}
}

type fakeEgress struct {
	e   clientapp.EgressCountry
	err error
}

func (f fakeEgress) DetectEgressCountry(context.Context) (clientapp.EgressCountry, error) {
	return f.e, f.err
}

func TestEgressCountryHandler(t *testing.T) {
	const path = "/api/openbox/client-app/egress-country"
	ok := fakeEgress{e: clientapp.EgressCountry{IP: "203.0.113.7", Country: "JP", At: 1700000000000}}
	rec := callPath(t, Deps{Egress: ok}, http.MethodPost, path, "")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	// 前端 OpenboxEgressCountry:ip / country / at(毫秒)
	if len(m) != 3 || m["ip"] != "203.0.113.7" || m["country"] != "JP" || m["at"] != float64(1700000000000) {
		t.Fatalf("%s", rec.Body)
	}
	for _, c := range []struct {
		err  error
		want int
	}{
		{clientapp.ErrNotRunning, 503},
		{clientapp.ErrUnavailable, 503},
		{&clientapp.DetectError{Msg: "判断地区失败:api.ip.sb: 超时"}, 502},
		{context.Canceled, 503},
		{errors.New("磁盘满了"), 500},
	} {
		rec := callPath(t, Deps{Egress: fakeEgress{err: c.err}}, http.MethodPost, path, "")
		if rec.Code != c.want || !strings.Contains(rec.Body.String(), "error") {
			t.Errorf("%v: %d %s(想要 %d)", c.err, rec.Code, rec.Body, c.want)
		}
	}
	// 被包了一层的错误也认得
	wrapped := fmt.Errorf("外层: %w", clientapp.ErrNotRunning)
	if rec := callPath(t, Deps{Egress: fakeEgress{err: wrapped}}, http.MethodPost, path, ""); rec.Code != 503 {
		t.Errorf("包一层: %d", rec.Code)
	}
	if rec := callPath(t, Deps{}, http.MethodPost, path, ""); rec.Code != 503 {
		t.Errorf("没接服务: %d", rec.Code)
	}
	for _, m := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		if rec := callPath(t, Deps{Egress: ok}, m, path, ""); rec.Code != 404 {
			t.Errorf("%s: %d", m, rec.Code)
		}
	}
}

type fakeFile struct {
	gotLan, gotPub string
	calls          int
	b              clientapp.Bundle
	err            error
}

func (f *fakeFile) ExportFile(_ context.Context, lan, pub string) (clientapp.Bundle, error) {
	f.calls++
	f.gotLan, f.gotPub = lan, pub
	return f.b, f.err
}

func TestClientConfigFile(t *testing.T) {
	f := &fakeFile{b: clientapp.Bundle{Format: clientapp.BundleFormat, Version: 1,
		Router: clientapp.BundleRouter{ID: "r", Name: "n"},
		KDF:    clientapp.KDFParams{Alg: clientapp.SealKDF, Iterations: 200000, Salt: "s"}, Data: "d"}}
	rec := callPath(t, Deps{File: f}, http.MethodPost, "/api/openbox/client-config/file", `{"lan":"192.168.5.1","publicBase":"https://h/"}`)
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("%d %v %s", rec.Code, rec.Header(), rec.Body)
	}
	if f.gotLan != "192.168.5.1" || f.gotPub != "https://h/" {
		t.Fatalf("参数没传到: %q %q", f.gotLan, f.gotPub)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	kdf, _ := got["kdf"].(map[string]any)
	if got["format"] != "open-box-client-sealed" || got["version"] != float64(1) || len(got) != 5 ||
		got["data"] != "d" || kdf["alg"] != "pbkdf2-sha256" || kdf["iterations"] != float64(200000) || kdf["salt"] != "s" {
		t.Fatalf("响应形状: %s", rec.Body)
	}
	// 两个参数都可以不传
	f.calls = 0
	if rec := callPath(t, Deps{File: f}, http.MethodPost, "/api/openbox/client-config/file", `{}`); rec.Code != 200 || f.gotLan != "" || f.gotPub != "" {
		t.Fatalf("空参数: %d %s", rec.Code, rec.Body)
	}
}

func TestClientConfigFileErrors(t *testing.T) {
	// 没接服务 503;GET 404
	if rec := callPath(t, Deps{}, http.MethodPost, "/api/openbox/client-config/file", `{}`); rec.Code != 503 {
		t.Errorf("没接服务: %d", rec.Code)
	}
	if rec := callPath(t, Deps{File: &fakeFile{}}, http.MethodGet, "/api/openbox/client-config/file", ""); rec.Code != 404 {
		t.Errorf("GET: %d", rec.Code)
	}
	// 511 实测:坏 JSON / 超长 body 不报错,按空参数继续调用服务
	f := &fakeFile{b: clientapp.Bundle{Format: clientapp.BundleFormat, Version: 1}}
	for _, body := range []string{`nope`, `{} {}`, `[]`} {
		f.calls, f.gotLan, f.gotPub = 0, "x", "x"
		rec := callPath(t, Deps{File: f}, http.MethodPost, "/api/openbox/client-config/file", body)
		if rec.Code != 200 || f.calls != 1 || f.gotLan != "" || f.gotPub != "" {
			t.Errorf("坏请求体 %.20q: %d calls=%d lan=%q pub=%q", body, rec.Code, f.calls, f.gotLan, f.gotPub)
		}
	}
	// 超长合法 JSON:511 原样收下 lan(不做校验/不截断)
	longLan := strings.Repeat("a", 9000)
	f.calls, f.gotLan, f.gotPub = 0, "", ""
	rec := callPath(t, Deps{File: f}, http.MethodPost, "/api/openbox/client-config/file", `{"lan":"`+longLan+`"}`)
	if rec.Code != 200 || f.calls != 1 || f.gotLan != longLan || f.gotPub != "" {
		t.Errorf("长 lan: %d calls=%d len=%d", rec.Code, f.calls, len(f.gotLan))
	}
	// 参数不合格 400,带中文原因;别的错误 500 且不回显内部细节以外的东西
	rec = callPath(t, Deps{File: &fakeFile{err: &clientapp.InputError{Msg: "lan 必须是 IP 地址或主机名"}}}, http.MethodPost, "/api/openbox/client-config/file", `{"lan":"a b"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "lan 必须是") {
		t.Errorf("InputError: %d %s", rec.Code, rec.Body)
	}
	rec = callPath(t, Deps{File: &fakeFile{err: errors.New("boom")}}, http.MethodPost, "/api/openbox/client-config/file", `{}`)
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "导出客户端配置失败") {
		t.Errorf("内部错误: %d %s", rec.Code, rec.Body)
	}
	// 启用的内容过滤规则超过同步上限:409,带中文原因(多大、上限多少、怎么办),不是 500;登录后的接口可以说清楚
	rec = callPath(t, Deps{File: &fakeFile{err: &clientapp.ContentFilterTooLargeError{Size: 5 << 20, Max: 4 << 20}}}, http.MethodPost, "/api/openbox/client-config/file", `{}`)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "5.0 MiB") || !strings.Contains(rec.Body.String(), "4.0 MiB") || !strings.Contains(rec.Body.String(), "停用或删除") {
		t.Errorf("内容过滤太大: %d %s", rec.Code, rec.Body)
	}
}

// 上游 v0.1.462 没有 GET /client/v1/config?p=<nonce> 这个口,main 里的旧同步口已删除:
// 现在落到 /client/v1/ 的回落处理,回 404,而不是 503 或 200。
func TestOldSyncRouteRemoved(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, Deps{})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/client/v1/config?p=0123456789abcdef", nil))
	// 上游 v0.1.509 这里是纯文本 404(462 会回落到前端入口页,509 不会)
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "404 page not found") {
		t.Fatalf("旧同步口应已删除: %d %s", rec.Code, rec.Body)
	}
}

// fakePairPost 记下 pair 收到的 nonce / proof,按固定错误返回。
type fakePairPost struct {
	PairService
	gotNonce, gotProof string
	err                error
}

func (f *fakePairPost) PairPost(_ context.Context, _, nonce, proof string) (string, error) {
	f.gotNonce, f.gotProof = nonce, proof
	return "", f.err
}

// TestPairPostTolerantBody 覆盖「空请求体不是 400」:实测 v0.1.509 的
// POST /client/v1/{routerId}/pair 带空体回 404 {"error":"unpaired"}(先认路由器,再管请求体)。
func TestPairPostTolerantBody(t *testing.T) {
	for _, body := range []string{"", "notjson"} {
		f := &fakePairPost{err: clientapp.ErrPairUnpaired}
		rec := callPath(t, Deps{Pair: f}, http.MethodPost, "/client/v1/probe-rid/pair", body)
		if rec.Code != 404 || !strings.Contains(rec.Body.String(), `"error":"unpaired"`) {
			t.Fatalf("body=%q: %d %s", body, rec.Code, rec.Body)
		}
		if f.gotNonce != "" || f.gotProof != "" {
			t.Fatalf("body=%q 应交给服务层空 nonce/proof: %q %q", body, f.gotNonce, f.gotProof)
		}
	}
	// 正常请求体照样解出来
	f := &fakePairPost{}
	rec := callPath(t, Deps{Pair: f}, http.MethodPost, "/client/v1/probe-rid/pair", `{"nonce":"n1","proof":"p1"}`)
	if rec.Code != 200 || f.gotNonce != "n1" || f.gotProof != "p1" {
		t.Fatalf("正常请求体: %d %q %q", rec.Code, f.gotNonce, f.gotProof)
	}
}
