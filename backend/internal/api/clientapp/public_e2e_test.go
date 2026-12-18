package clientapp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	authapi "github.com/timeflysoon/Open-Box/backend/internal/api/auth"
	"github.com/timeflysoon/Open-Box/backend/internal/auth"
	"github.com/timeflysoon/Open-Box/backend/internal/clientapp"
	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// 端到端:真实的登录鉴权中间件 + 真实的 clientapp.Service。
// 公开取回接口不要登录就能到达(只受开关、sid/代数、限速约束),而 /api/ 下的同名管理接口要登录。
func TestPublicShareBypassesLoginButAPIDoesNot(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	// 测试结束关掉共享连接:Windows 上不关会让 t.TempDir 清理撞上文件占用
	t.Cleanup(func() { _ = st.Close() })
	m, err := auth.NewManager(st, auth.WithIterations(1000))
	if err != nil {
		t.Fatal(err)
	}
	svc := &clientapp.Service{
		Store: st,
		Profile: func(context.Context) (map[string]any, error) {
			return map[string]any{"servers": []any{map[string]any{"id": "srv1"}}}, nil
		},
		LAN:       func() ([]string, []string) { return []string{"192.168.5.1"}, []string{"192.168.5.0/24"} },
		PanelPort: 3036,
		KDFIter:   1000,
		// 这里只验路由与鉴权,配置怎么算由 internal/clientbuild 的测试管
		BuildClient: func(context.Context) (*clientapp.ClientBuilt, error) {
			return &clientapp.ClientBuilt{
				Config: map[string]any{"outbounds": []any{}}, RuleFiles: map[string]any{},
				Source: map[string]any{"engineVersion": 2}, View: map[string]any{},
				DirectTag: "direct",
			}, nil
		},
	}
	mux := http.NewServeMux()
	Register(mux, Deps{Service: svc, Config: svc, File: svc, Pair: svc, Share: svc})
	srv := httptest.NewServer(authapi.Require(m)(mux))
	defer srv.Close()

	get := func(path string) (int, string) {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var b strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			b.Write(buf[:n])
			if err != nil {
				break
			}
		}
		return resp.StatusCode, b.String()
	}

	// 没设访问密码、没登录:管理接口被挡(403 要先设置密码)
	if code, body := get("/api/openbox/client-config"); code != 403 || strings.Contains(body, "pairCode") {
		t.Fatalf("管理接口应被鉴权挡住且不泄露配对码: %d %s", code, body)
	}

	// 511: GET /client/v1/share 没有公开路由，走 fallback 纯文本 404
	if code, body := get("/client/v1/share?sid=srv1&g=1"); code != 404 || body != "404 page not found"+string(rune(10)) {
		t.Fatalf("share GET 应纯文本 404: %d %q", code, body)
	}
}
