package failover

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeClash 是一个最小的假内核控制接口:/proxies、/proxies/<名>/delay、/group/<组>/delay、PUT /proxies/<组>。
type fakeClash struct {
	mu      sync.Mutex
	now     map[string]string   // 组 → 当前选择
	all     map[string][]string // 组 → 成员
	dead    map[string]bool     // 节点 → 测速超时(504)
	missing map[string]bool     // 节点 → 404
	puts    [][2]string         // (组, 选择)
	delays  []string
	queries []string
	secret  string
}

func newFakeClash() *fakeClash {
	return &fakeClash{
		now:  map[string]string{"故障转移": "HK-01", "__fo:g1:l2": "JP-01"},
		all:  map[string][]string{"故障转移": {"HK-01", "__fo:g1:l2", "__fo:reject"}, "__fo:g1:l2": {"JP-01", "JP-02"}, "__fo:reject": {}},
		dead: map[string]bool{}, missing: map[string]bool{},
	}
}

func (f *fakeClash) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.secret != "" && r.Header.Get("Authorization") != "Bearer "+f.secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		path := r.URL.Path // 已解码:名字里的中文 / 冒号 / 斜杠转义都还原了
		switch {
		case r.Method == http.MethodGet && path == "/proxies":
			ps := map[string]any{"HK-01": map[string]any{"type": "Trojan"}, "JP-01": map[string]any{"type": "Trojan"}, "JP-02": map[string]any{"type": "Trojan"}, "__fo:reject": map[string]any{"type": "Block"}}
			for g, n := range f.now {
				ps[g] = map[string]any{"type": "Selector", "now": n, "all": f.all[g]}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"proxies": ps})
		case r.Method == http.MethodGet && strings.HasPrefix(path, "/proxies/") && strings.HasSuffix(path, "/delay"):
			name := strings.TrimSuffix(strings.TrimPrefix(path, "/proxies/"), "/delay")
			f.delays = append(f.delays, name)
			f.queries = append(f.queries, r.URL.RawQuery)
			switch {
			case f.missing[name]:
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"resource not found"}`))
			case f.dead[name]:
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = w.Write([]byte(`{"message":"Timeout"}`))
			default:
				_, _ = w.Write([]byte(`{"delay":88}`))
			}
		case r.Method == http.MethodGet && strings.HasPrefix(path, "/group/") && strings.HasSuffix(path, "/delay"):
			// 只按已有结果重选:挑第一个没被标死的成员
			group := strings.TrimSuffix(strings.TrimPrefix(path, "/group/"), "/delay")
			for _, m := range f.all[group] {
				if !f.dead[m] && !f.missing[m] {
					f.now[group] = m
					break
				}
			}
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodPut && strings.HasPrefix(path, "/proxies/"):
			group := strings.TrimPrefix(path, "/proxies/")
			b, _ := io.ReadAll(r.Body)
			var body struct{ Name string }
			_ = json.Unmarshal(b, &body)
			if _, ok := f.now[group]; !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			f.puts = append(f.puts, [2]string{group, body.Name})
			f.now[group] = body.Name
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

func (f *fakeClash) selected(g string) string { f.mu.Lock(); defer f.mu.Unlock(); return f.now[g] }

func clashConfig(t *testing.T, srv *httptest.Server, secret string) string {
	t.Helper()
	cfg := map[string]any{"experimental": map[string]any{"clash_api": map[string]any{
		"external_controller": strings.TrimPrefix(srv.URL, "http://"), "secret": secret,
	}}}
	b, _ := json.Marshal(cfg)
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestClashKernelActions(t *testing.T) {
	fc := newFakeClash()
	fc.secret = "s3"
	fc.dead["JP-02"], fc.missing["gone"] = true, true
	srv := httptest.NewServer(fc.handler())
	defer srv.Close()
	k := ClashKernel{ConfigFile: clashConfig(t, srv, "s3")}
	ctx := context.Background()

	sel, err := k.Selected(ctx)
	if err != nil || sel["故障转移"] != "HK-01" || sel["__fo:g1:l2"] != "JP-01" || sel["HK-01"] != "" {
		t.Fatalf("%v %v", sel, err)
	}
	ps, err := k.Proxies(ctx)
	if err != nil || len(ps["故障转移"].All) != 3 || ps["__fo:g1:l2"].Now != "JP-01" {
		t.Fatalf("%+v %v", ps, err)
	}
	r := k.Delay(ctx, "HK-01", DelayOptions{URL: "https://www.gstatic.com/generate_204", Timeout: 3 * time.Second})
	if r.OK == nil || !*r.OK || r.Delay == nil || *r.Delay != 88 {
		t.Fatalf("%+v", r)
	}
	// 504 / 404:内核明确回了非成功状态(504 = 这个节点失败,404 = 基础设施 / 名字问题)
	if r := k.Delay(ctx, "JP-02", DelayOptions{URL: "https://x/204", Timeout: time.Second}); r.OK == nil || *r.OK || *r.Kind != KindTimeout {
		t.Fatalf("%+v", r)
	}
	if r := k.Delay(ctx, "gone", DelayOptions{URL: "https://x/204", Timeout: time.Second}); r.OK != nil || r.Reason == nil || *r.Reason != "http-404" {
		t.Fatalf("%+v", r)
	}
	// 名字里的中文和冒号:经转义发出去、服务端还原后对得上
	if err := k.Select(ctx, "故障转移", "__fo:g1:l2"); err != nil {
		t.Fatal(err)
	}
	if fc.selected("故障转移") != "__fo:g1:l2" || len(fc.puts) != 1 {
		t.Fatalf("%v", fc.puts)
	}
	if err := k.Select(ctx, "不存在的组", "x"); err == nil {
		t.Fatalf("%v", err)
	}
	// 重选:组里第一个活的
	if !k.Reselect(ctx, "__fo:g1:l2", "https://x/204", time.Second, "") || fc.selected("__fo:g1:l2") != "JP-01" {
		t.Fatalf("%v", fc.now)
	}
	// secret 不对:读不到(管理器据此不测不切)
	bad := ClashKernel{ConfigFile: clashConfig(t, srv, "wrong")}
	if _, err := bad.Selected(ctx); err == nil {
		t.Fatal("secret 不对应当报错")
	}
	// 配置读不到 / 内核没起来
	if _, err := (ClashKernel{ConfigFile: filepath.Join(t.TempDir(), "nope.json")}).Selected(ctx); err == nil {
		t.Fatal("配置读不到应当报错")
	}
	srv.Close()
	if _, err := k.Selected(ctx); err == nil {
		t.Fatal("内核没在运行应当报错")
	}
}

// 真实适配器 + 真实管理器 + 假内核:主用节点测不通 → 10 秒后复查仍不通 → 切到备用。
func TestManagerOverClashKernelFailsOverAfterRecheck(t *testing.T) {
	fc := newFakeClash()
	srv := httptest.NewServer(fc.handler())
	defer srv.Close()
	c := &clock{t: time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)}
	m := NewManager(Options{Kernel: ClashKernel{ConfigFile: clashConfig(t, srv, "")}, Now: c.Now})

	var v any
	if err := json.Unmarshal([]byte(corePlan), &v); err != nil {
		t.Fatal(err)
	}
	plan, err := ParsePlan(v)
	if err != nil {
		t.Fatal(err)
	}
	m.SetPlan(plan)

	round := func(adv time.Duration) {
		t.Helper()
		m.Step(context.Background())
		m.Wait()
		c.Add(adv)
	}

	round(5 * time.Minute) // 第 1 轮:全都通,主用在用
	if got := fc.selected("故障转移"); got != "HK-01" {
		t.Fatalf("健康时不该动: %s", got)
	}
	fc.mu.Lock()
	fc.dead["HK-01"] = true
	fc.mu.Unlock()
	round(10 * time.Second) // 第 2 轮:主用不通 → 排 10 秒后复查,先不切
	if got := fc.selected("故障转移"); got != "HK-01" || len(fc.puts) != 0 {
		t.Fatalf("一次失败不该立刻切: %s %v", got, fc.puts)
	}
	snap := m.Snapshot()
	if !snap[0].RecheckPending || snap[0].Lanes["l1"].Health != "down" {
		t.Fatalf("%+v", snap[0])
	}
	round(5 * time.Minute) // 第 3 轮:复查仍不通,换页签
	if got := fc.selected("故障转移"); got != "__fo:g1:l2" || len(fc.puts) != 1 {
		t.Fatalf("复查仍不通后要切到备用: %s %v", got, fc.puts)
	}
	snap = m.Snapshot()
	if snap[0].LastSwitch == nil || snap[0].LastSwitch.To.Ref != "__fo:g1:l2" {
		t.Fatalf("%+v", snap[0])
	}
	if r := snap[0].Lanes["l1"].Nodes["HK-01"]; r.Kind == nil || *r.Kind != KindTimeout {
		t.Fatalf("真实内核回 504 要记成 timeout: %+v", r)
	}
	if got, limit := m.Probes(); got != 0 || limit != 4 {
		t.Fatalf("测完名额应已放回: %d/%d", got, limit)
	}
}

// 内核没在运行:管理器不测、不切,也不 panic;内核起来之后恢复。
func TestManagerOverClashKernelIdlesWhileKernelIsDown(t *testing.T) {
	fc := newFakeClash()
	srv := httptest.NewServer(fc.handler())
	cfg := clashConfig(t, srv, "")
	srv.Close() // 模拟内核没在运行
	c := &clock{t: time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)}
	m := NewManager(Options{Kernel: ClashKernel{ConfigFile: cfg}, Now: c.Now})
	m.SetPlan(planOf(t))
	m.Step(context.Background())
	m.Wait()
	if len(fc.delays) != 0 || len(fc.puts) != 0 {
		t.Fatalf("内核没在运行时不该测也不该切: %v %v", fc.delays, fc.puts)
	}
	snap := m.Snapshot()
	if snap[0].Status == "ok" || snap[0].Status == "backup" || snap[0].Status == "failing" {
		t.Fatalf("读不到内核不能说出一个确定的状态: %s", snap[0].Status)
	}
	if snap[0].Paused != "kernel" {
		t.Fatalf("内核不可达时应标 paused=kernel: %+v", snap[0])
	}
}
