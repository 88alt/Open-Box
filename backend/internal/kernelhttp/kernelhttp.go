// Package kernelhttp 是后端访问内核控制接口(Clash API,127.0.0.1:9095)的共享 HTTP 连接池。
//
// 为什么要有它:控制接口在本机回环上,后端轮询很频繁(sysres 每秒、traffic / nodequality 每 10 秒),
// 以前每次请求都 new 一个 Transport{DisableKeepAlives:true},请求完就关,空闲也会持续产生
// 每秒一条新 TCP + 大量 TIME_WAIT。上游 511 对 9095 保持长连接(概览页并发时稳定在 8 条左右),
// 这里按同样口径复用连接池:MaxIdleConnsPerHost=10、IdleConnTimeout=90s。
//
// 另外统一保证两件事:
//   - 响应体必须读到 EOF 再 Close(非 200 也一样),否则 net/http 不会把连接放回池里;
//   - 池里的空闲连接可能被内核退出 / 重启 / 切换内核关掉,请求第一次踩到这种失效连接时,
//     对可重放的请求(无 body 或 GetBody 可用)换一条新连接安全重试一次;切换节点、清 DNS 缓存、
//     延迟测试、hotapply 都是幂等的控制操作,重放一次没有副作用。连接不上(内核没在跑)不算失效连接,
//     不重试,保持原来的错误语义。
package kernelhttp

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// MaxIdleConnsPerHost 取 10:真机 .5(v0.1.511)打开概览页时对 9095 同时保持 8 条长连接,
	// 留 2 条余量给 sysres / traffic / nodequality 等后台轮询与按需控制请求。
	MaxIdleConnsPerHost = 10
	// IdleConnTimeout 取 90s:比 511 的长连接保持时间宽松,空闲轮询间隔(1~10 秒)内不会因超时重建;
	// 长时间无请求时自然回收,不在进程生命周期里一直占 fd。
	IdleConnTimeout = 90 * time.Second
)

// NewTransport 返回控制接口用的 Transport。Proxy 固定 nil:控制接口在本机,不走环境变量里的代理。
func NewTransport() *http.Transport {
	return &http.Transport{
		Proxy:               nil,
		MaxIdleConns:        MaxIdleConnsPerHost * 2,
		MaxIdleConnsPerHost: MaxIdleConnsPerHost,
		IdleConnTimeout:     IdleConnTimeout,
	}
}

var (
	sharedTransport = NewTransport()
	sharedClient    = &http.Client{Transport: sharedTransport}
)

// Client 返回包级共享的 http.Client(所有内核控制接口请求共用一份连接池)。
func Client() *http.Client { return sharedClient }

// Do 发一个控制接口请求;如果是池里的空闲连接失效(EOF / reset / 已被关闭),安全重试一次。
// 调用方仍按原方式处理返回的 *http.Response,并用 ReadBody 读取后关闭响应体。
func Do(req *http.Request) (*http.Response, error) {
	resp, err := sharedClient.Do(req)
	if err == nil || !isStaleConnError(err) {
		return resp, err
	}
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	// 无 body 的 GET/HEAD,或造请求时用了 bytes/strings.Reader(GetBody 可重放)的写请求才能重试。
	if req.Body != nil && req.Body != http.NoBody {
		if req.GetBody == nil {
			return nil, err
		}
	}
	req2 := req.Clone(req.Context())
	if req.GetBody != nil {
		body, berr := req.GetBody()
		if berr != nil {
			return nil, err
		}
		req2.Body = body
	}
	return sharedClient.Do(req2)
}

// isStaleConnError 只把「连接被对端关掉/失效」当可重试错误;context 超时、connection refused 等不重试。
func isStaleConnError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, s := range []string{
		"eof",
		"use of closed network connection",
		"server closed idle connection",
		"connection reset by peer",
		"connection was forcibly closed",
		"connection aborted",
		"broken pipe",
	} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// ReadBody 读取响应体(最多 max 字节,保持原有限长语义),并把剩余字节也读到 EOF 后再 Close,
// 保证连接可以放回 keep-alive 连接池。非 200 响应也要调用它,不要在状态码分支里提前 Close。
func ReadBody(resp *http.Response, max int64) ([]byte, error) {
	defer resp.Body.Close()
	if max <= 0 {
		max = 1
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max))
	if err != nil {
		return nil, err
	}
	// 超过限长的部分丢弃,但仍要读到 EOF,否则连接无法复用(限长响应很小,这里不会耗太多)。
	_, _ = io.Copy(io.Discard, resp.Body)
	return b, nil
}
