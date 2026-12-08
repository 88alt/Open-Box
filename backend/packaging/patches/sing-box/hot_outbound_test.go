package box_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sagernet/sing-box/include"
)

// Open-Box(tcp13):PUT /openbox/outbounds 在运行中替换 / 新增 / 删除出站。
//
// 起一个真内核:mixed 入站 → 兜底 selector「final」→ selector「sel」→ 节点 n1 / n2;链式节点「chain」是经 detour n1
// 连本地 HTTP CONNECT 代理的 http 出站。依次验证:
//   - 替换 n1 而不带手里拿着它的组 → 整个请求拒绝(409),什么都没动;
//   - 带上 sel、final 一起发 → 组按新 n1 重建,流量立刻走新定义;重建的 selector 从缓存文件恢复原来的选择;
//   - 只换 detour 的目标、不重发 chain → chain 拨号按名字取到新的那个(common/dialer/detour.go 的补丁);
//   - 删除:还有组拿着 / detour 指着的拒绝;组先换成不含它的再删,成功(上游替换组时不撤旧依赖,这一步会报
//     「is depended by sel」);
//   - 替换的节点延迟历史清掉;解析不了的请求 400、不动任何东西;WireGuard endpoint 能新增和删除。
func TestOpenBoxHotOutboundReplace(t *testing.T) {
	ctx := include.Context(context.Background())
	dir := t.TempDir()
	echoAddr := startEchoServer(t)
	proxyAddr, proxied := startConnectProxy(t)
	probeAddr := startNoContentServer(t)
	inPort, apiPort := freeTCPPort(t), freeTCPPort(t)
	api := fmt.Sprintf("http://127.0.0.1:%d", apiPort)
	startBox(t, ctx, fmt.Sprintf(`{
		"log": {"level": "warn"},
		"inbounds": [{"type": "mixed", "tag": "in", "listen": "127.0.0.1", "listen_port": %d}],
		"outbounds": [
			{"type": "block", "tag": "n1"},
			{"type": "direct", "tag": "n2"},
			{"type": "selector", "tag": "sel", "outbounds": ["n1", "n2"], "default": "n1"},
			{"type": "http", "tag": "chain", "server": "127.0.0.1", "server_port": %d, "detour": "n1"},
			{"type": "selector", "tag": "final", "outbounds": ["sel", "chain", "n2"], "default": "sel"}
		],
		"route": {"final": "final"},
		"experimental": {
			"clash_api": {"external_controller": "127.0.0.1:%d", "secret": "s"},
			"cache_file": {"enabled": true, "path": %q}
		}
	}`, inPort, portOf(t, proxyAddr), apiPort, filepath.Join(dir, "cache.db")))
	waitAPI(t, api)
	dial := func() error { return dialThroughMixed(inPort, echoAddr) }

	if err := dial(); err == nil {
		t.Fatal("n1 is a block outbound, dial should fail before any update")
	}
	sel := `{"type": "selector", "tag": "sel", "outbounds": ["n1", "n2"], "default": "n1"}`
	final := `{"type": "selector", "tag": "final", "outbounds": ["sel", "chain", "n2"], "default": "sel"}`
	direct := `{"type": "direct", "tag": "n1", "connect_timeout": "5s"}`
	block := `{"type": "block", "tag": "n1"}`

	// 组手里拿着 n1:只发 n1 要被拒,而且什么都没动
	status, body := putOutbounds(t, api, `{"outbounds": [`+direct+`]}`)
	if status != http.StatusConflict || !strings.Contains(body, "group[sel] holds n1") {
		t.Fatalf("replacing n1 alone: status %d body %s", status, body)
	}
	if err := dial(); err == nil {
		t.Fatal("a rejected update must not change anything")
	}

	// 带上 sel(拿着 n1)和 final(拿着 sel)
	status, body = putOutbounds(t, api, `{"outbounds": [`+direct+`,`+sel+`,`+final+`]}`)
	if status != http.StatusOK || !strings.Contains(body, `"replaced":["n1","sel","final"]`) {
		t.Fatalf("replacing n1 with its groups: status %d body %s", status, body)
	}
	if err := dial(); err != nil {
		t.Fatalf("groups should use the new n1 at once: %v", err)
	}

	// 选 chain(经 detour n1 = direct 连本地代理),延迟历史先测一笔
	selectProxy(t, api, "final", "chain")
	if err := dial(); err != nil || proxied.Load() != 1 {
		t.Fatalf("chain via direct n1: err %v, proxied %d", err, proxied.Load())
	}
	delay(t, api, "n1", probeAddr)
	if history(t, api, "n1") == 0 {
		t.Fatal("n1 should have a latency record before it is replaced")
	}

	// 只换 detour 的目标、不重发 chain:chain 按名字取到新的 n1(block),拨号失败
	status, body = putOutbounds(t, api, `{"outbounds": [`+block+`,`+sel+`,`+final+`]}`)
	if status != http.StatusOK {
		t.Fatalf("replacing n1 with block: status %d body %s", status, body)
	}
	if now := proxyNow(t, api, "final"); now != "chain" {
		t.Fatalf("rebuilt selector should restore its selection from the cache file, got %q", now)
	}
	if history(t, api, "n1") != 0 {
		t.Fatal("a replaced outbound must lose its latency history")
	}
	if err := dial(); err == nil {
		t.Fatal("chain must dial through the current n1 (block), not the replaced direct one")
	}
	status, body = putOutbounds(t, api, `{"outbounds": [`+direct+`,`+sel+`,`+final+`]}`)
	if status != http.StatusOK {
		t.Fatalf("replacing n1 back: status %d body %s", status, body)
	}
	if err := dial(); err != nil || proxied.Load() != 2 {
		t.Fatalf("chain via the new direct n1: err %v, proxied %d", err, proxied.Load())
	}

	// 删除:组还拿着 / detour 还指着的都拒绝
	if status, body = putOutbounds(t, api, `{"remove": ["n2"]}`); status != http.StatusConflict {
		t.Fatalf("removing n2 while groups hold it: status %d body %s", status, body)
	}
	selWithoutN2 := `{"type": "selector", "tag": "sel", "outbounds": ["n1"]}`
	finalWithoutN2 := `{"type": "selector", "tag": "final", "outbounds": ["sel", "chain"]}`
	if status, body = putOutbounds(t, api, `{"outbounds": [`+selWithoutN2+`], "remove": ["n2"]}`); status != http.StatusConflict {
		t.Fatalf("removing n2 while final still holds it: status %d body %s", status, body)
	}
	status, body = putOutbounds(t, api, `{"outbounds": [`+selWithoutN2+`,`+finalWithoutN2+`], "remove": ["n2"]}`)
	if status != http.StatusOK || !strings.Contains(body, `"removed":["n2"]`) {
		t.Fatalf("removing n2 after its groups dropped it: status %d body %s", status, body)
	}
	if proxyExists(t, api, "n2") {
		t.Fatal("n2 should be gone")
	}
	if status, body = putOutbounds(t, api, `{"outbounds": [`+finalWithoutN2+`], "remove": ["n1"]}`); status != http.StatusConflict {
		t.Fatalf("removing n1 while chain's detour points at it: status %d body %s", status, body)
	}
	if err := dial(); err != nil {
		t.Fatalf("rejected removals must leave the core working: %v", err)
	}

	// 新增一个节点并放进组
	n3 := `{"type": "direct", "tag": "n3"}`
	selWithN3 := `{"type": "selector", "tag": "sel", "outbounds": ["n1", "n3"]}`
	status, body = putOutbounds(t, api, `{"outbounds": [`+n3+`,`+selWithN3+`,`+finalWithoutN2+`]}`)
	if status != http.StatusOK || !strings.Contains(body, `"created":["n3"]`) {
		t.Fatalf("adding n3: status %d body %s", status, body)
	}

	// 解析不了的整个拒绝
	if status, body = putOutbounds(t, api, `{"outbounds": [{"type": "no-such-type", "tag": "x"}]}`); status != http.StatusBadRequest {
		t.Fatalf("unknown type: status %d body %s", status, body)
	}
	if proxyExists(t, api, "x") {
		t.Fatal("a rejected request must not create anything")
	}

	// 一边不停拨号、一边反复替换节点和组(-race 下跑):替换过程中连接可以失败,但不能出竞态、不能卡住,换完照常通
	selectProxy(t, api, "final", "sel")
	selectProxy(t, api, "sel", "n1")
	stop := make(chan struct{})
	dialed := make(chan int, 4)
	for i := 0; i < 4; i++ {
		go func() {
			count := 0
			for {
				select {
				case <-stop:
					dialed <- count
					return
				default:
				}
				if dial() == nil {
					count++
				}
			}
		}()
	}
	for i := 0; i < 30; i++ {
		n1 := fmt.Sprintf(`{"type": "direct", "tag": "n1", "connect_timeout": "%ds"}`, 5+i%3)
		if status, body = putOutbounds(t, api, `{"outbounds": [`+n1+`,`+selWithN3+`,`+finalWithoutN2+`]}`); status != http.StatusOK {
			t.Fatalf("replacement %d under load: status %d body %s", i, status, body)
		}
	}
	close(stop)
	total := 0
	for i := 0; i < 4; i++ {
		total += <-dialed
	}
	if total == 0 {
		t.Fatal("no dial succeeded while outbounds were being replaced")
	}
	if err := dial(); err != nil {
		t.Fatalf("dial after replacements under load: %v", err)
	}

	// WireGuard 是 endpoint:能新增、能删除
	wg := `{"type": "wireguard", "tag": "wg1", "address": ["10.9.0.2/32"], "private_key": "YNXtAzepDqRv9H52osJVDQnznT5AL11eVK3Esc8aTX4=",
		"peers": [{"address": "127.0.0.1", "port": 51820, "public_key": "Z1XXLsKYkYxuiYjJIkRvtIKFepCYHTgON+GwPq7SOV4=", "allowed_ips": ["0.0.0.0/0"]}]}`
	if status, body = putOutbounds(t, api, `{"endpoints": [`+wg+`]}`); status != http.StatusOK || !strings.Contains(body, `"created":["wg1"]`) {
		t.Fatalf("adding a wireguard endpoint: status %d body %s", status, body)
	}
	if status, body = putOutbounds(t, api, `{"outbounds": [{"type":"direct","tag":"wg1"}]}`); status != http.StatusConflict {
		t.Fatalf("endpoint shadowed by outbound: status %d body %s", status, body)
	}
	if status, body = putOutbounds(t, api, `{"remove": ["wg1"]}`); status != http.StatusOK || !strings.Contains(body, `"removed":["wg1"]`) {
		t.Fatalf("removing a wireguard endpoint: status %d body %s", status, body)
	}
}

func putOutbounds(t *testing.T, api, body string) (int, string) {
	t.Helper()
	request, _ := http.NewRequest(http.MethodPut, api+"/openbox/outbounds", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer s")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(content)
}

func apiGet(t *testing.T, api, path string) (int, []byte) {
	t.Helper()
	request, _ := http.NewRequest(http.MethodGet, api+path, nil)
	request.Header.Set("Authorization", "Bearer s")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	return response.StatusCode, content
}

func waitAPI(t *testing.T, api string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		request, _ := http.NewRequest(http.MethodGet, api+"/version", nil)
		request.Header.Set("Authorization", "Bearer s")
		if response, err := http.DefaultClient.Do(request); err == nil {
			response.Body.Close()
			return
		}
	}
	t.Fatal("clash api did not come up")
}

func selectProxy(t *testing.T, api, group, name string) {
	t.Helper()
	request, _ := http.NewRequest(http.MethodPut, api+"/proxies/"+group, strings.NewReader(fmt.Sprintf(`{"name": %q}`, name)))
	request.Header.Set("Authorization", "Bearer s")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("select %s in %s: status %d", name, group, response.StatusCode)
	}
}

type proxyInfo struct {
	Now     string `json:"now"`
	History []struct {
		Delay int `json:"delay"`
	} `json:"history"`
}

func proxyNow(t *testing.T, api, name string) string {
	t.Helper()
	_, content := apiGet(t, api, "/proxies/"+name)
	var info proxyInfo
	_ = json.Unmarshal(content, &info)
	return info.Now
}

func history(t *testing.T, api, name string) int {
	t.Helper()
	_, content := apiGet(t, api, "/proxies/"+name)
	var info proxyInfo
	_ = json.Unmarshal(content, &info)
	return len(info.History)
}

func proxyExists(t *testing.T, api, name string) bool {
	t.Helper()
	status, _ := apiGet(t, api, "/proxies/"+name)
	return status == http.StatusOK
}

func delay(t *testing.T, api, name, target string) {
	t.Helper()
	status, content := apiGet(t, api, fmt.Sprintf("/proxies/%s/delay?url=http://%s/&timeout=3000", name, target))
	if status != http.StatusOK {
		t.Fatalf("delay test of %s: status %d body %s", name, status, content)
	}
}

// 经 mixed 入站(HTTP 代理)连 target,读到对端的问候语才算通
func dialThroughMixed(port int, target string) error {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 3*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err = fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target); err != nil {
		return err
	}
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, &http.Request{Method: http.MethodConnect})
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("connect status %d", response.StatusCode)
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	if line != "hello\n" {
		return fmt.Errorf("unexpected greeting %q", line)
	}
	return nil
}

func startEchoServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			_, _ = conn.Write([]byte("hello\n"))
			conn.Close()
		}
	}()
	return listener.Addr().String()
}

// 最小的 HTTP CONNECT 代理:数经过它的连接(链式节点「chain」的上游)
func startConnectProxy(t *testing.T) (string, *atomic.Int32) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	var count atomic.Int32
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				reader := bufio.NewReader(conn)
				request, readErr := http.ReadRequest(reader)
				if readErr != nil || request.Method != http.MethodConnect {
					return
				}
				upstream, dialErr := net.DialTimeout("tcp", request.Host, 3*time.Second)
				if dialErr != nil {
					_, _ = conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
					return
				}
				defer upstream.Close()
				count.Add(1)
				_, _ = conn.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
				if buffered := reader.Buffered(); buffered > 0 {
					pending, _ := reader.Peek(buffered)
					_, _ = upstream.Write(bytes.Clone(pending))
				}
				go func() { _, _ = io.Copy(upstream, conn) }()
				_, _ = io.Copy(conn, upstream)
			}(conn)
		}
	}()
	return listener.Addr().String(), &count
}

func startNoContentServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { server.Close() })
	return listener.Addr().String()
}

func freeTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func portOf(t *testing.T, addr string) int {
	t.Helper()
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	var value int
	_, _ = fmt.Sscanf(port, "%d", &value)
	return value
}
