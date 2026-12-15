package kernelhttp

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type countingListener struct {
	net.Listener
	accepted atomic.Int32
}

func (l *countingListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		l.accepted.Add(1)
	}
	return c, err
}

func newCountingServer(t *testing.T, h http.Handler) (*httptest.Server, *countingListener) {
	t.Helper()
	srv := httptest.NewUnstartedServer(h)
	cl := &countingListener{Listener: srv.Listener}
	srv.Listener = cl
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, cl
}

func doAndRead(t *testing.T, method, url string, body []byte, limit int64) (int, []byte, error) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, url, rd)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := Do(req)
	if err != nil {
		return 0, nil, err
	}
	b, rerr := ReadBody(resp, limit)
	return resp.StatusCode, b, rerr
}

func TestTransportSettings(t *testing.T) {
	tr, ok := Client().Transport.(*http.Transport)
	if !ok {
		t.Fatalf("Client().Transport 不是 *http.Transport: %T", Client().Transport)
	}
	if tr.MaxIdleConnsPerHost != 10 {
		t.Errorf("MaxIdleConnsPerHost=%d,期望 10(.5 概览页并发 8 条长连接 + 余量)", tr.MaxIdleConnsPerHost)
	}
	if tr.IdleConnTimeout != 90*time.Second {
		t.Errorf("IdleConnTimeout=%v,期望 90s", tr.IdleConnTimeout)
	}
}

// 顺序请求共用一个连接;响应体超过限长时也要把剩余部分读到 EOF,连接才能回池。
func TestSequentialReuseAndDrainOversize(t *testing.T) {
	payload := bytes.Repeat([]byte("x"), 100)
	srv, cl := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	for i := 0; i < 20; i++ {
		code, b, err := doAndRead(t, http.MethodGet, srv.URL, nil, 10)
		if err != nil || code != http.StatusOK || len(b) != 10 {
			t.Fatalf("第 %d 次请求: code=%d len=%d err=%v", i, code, len(b), err)
		}
	}
	if got := cl.accepted.Load(); got != 1 {
		t.Fatalf("20 次顺序请求应只建 1 条 TCP 连接,实际 %d", got)
	}
}

// 并发 8 请求(对应 .5 概览页并发 8 条长连接):首轮建起池内 8 条连接后,第二轮并发 8 请求
// 必须全部复用池内连接,不再新建 TCP。
func TestConcurrent8ReusePool(t *testing.T) {
	var mu sync.Mutex
	active, maxActive := 0, 0
	gate := make(chan struct{})
	var gateOnce sync.Once
	srv, cl := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		active++
		if active > maxActive {
			maxActive = active
		}
		if active == 8 {
			gateOnce.Do(func() { close(gate) })
		}
		mu.Unlock()
		<-gate
		_, _ = w.Write([]byte("ok"))
		mu.Lock()
		active--
		mu.Unlock()
	}))
	wave := func(n int) {
		var wg sync.WaitGroup
		errs := make(chan error, n)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				code, _, err := doAndRead(t, http.MethodGet, srv.URL, nil, 64)
				if err != nil {
					errs <- err
					return
				}
				if code != http.StatusOK {
					errs <- &codeError{code}
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatal(err)
		}
	}
	wave(8) // 首轮要 8 条并发连接,最多 8 条
	if got := cl.accepted.Load(); got < 8 || got > 10 {
		t.Fatalf("首轮 8 并发应建立不多于池上限的连接,实际 %d", got)
	}
	// 闸门已开,让第二轮并发请求正常通过;首轮已经释放,池里应有 8 条空闲连接。
	mu.Lock()
	maxBefore := maxActive
	mu.Unlock()
	_ = maxBefore
	firstWave := cl.accepted.Load()
	wave(8)
	if got := cl.accepted.Load(); got != firstWave {
		t.Fatalf("第二轮 8 并发应只复用池内连接: 首轮后 %d,第二轮后 %d", firstWave, got)
	}
}

type codeError struct{ code int }

func (e *codeError) Error() string { return "status " + http.StatusText(e.code) }

// 池内空闲连接被内核关掉(模拟内核重启 / 切换内核)后,写请求(PUT)必须安全重试一次并成功。
func TestRetryStaleIdleConnectionForWrite(t *testing.T) {
	var puts atomic.Int32
	var gets atomic.Int32
	srv, cl := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			gets.Add(1)
			_, _ = w.Write([]byte("ok"))
		case http.MethodPut:
			puts.Add(1)
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	}))
	if code, _, err := doAndRead(t, http.MethodGet, srv.URL, nil, 64); err != nil || code != http.StatusOK {
		t.Fatalf("预热 GET 失败: %d %v", code, err)
	}
	if got := cl.accepted.Load(); got != 1 {
		t.Fatalf("预热后应有 1 条连接: %d", got)
	}
	// 内核退出/重启时它这一侧的连接全断掉,但客户端连接池还不知道,下一次写请求可能先踩到这条死连接。
	srv.CloseClientConnections()
	code, body, err := doAndRead(t, http.MethodPut, srv.URL, []byte(`{"name":"choice"}`), 64)
	if err != nil || code != http.StatusOK || len(body) == 0 {
		t.Fatalf("旧连接失效后写请求应自动重试成功: code=%d body=%q err=%v", code, body, err)
	}
	if puts.Load() < 1 {
		t.Fatalf("服务端应收到 PUT,实际 %d", puts.Load())
	}
	if gets.Load() != 1 {
		t.Fatalf("预热 GET 应只发一次,实际 %d", gets.Load())
	}
	if cl.accepted.Load() < 2 {
		t.Fatalf("旧连接失效后应新建连接,实际 accept=%d", cl.accepted.Load())
	}
}
