package routetest

import (
	"context"
	"sync"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// connWatch 在探测进行期间反复读内核连接表,留下「本地端口是这次探测」的那一条。
//
// 以前只在探测结束、判定成功之后读一次。失败的探测(RST、超时、SOCKS 报错)根本不读,
// 而这类连接在内核连接表里往往几秒就消失 —— 用户看到「无法判定」再去查,已经什么都没有。
// 现在从隧道建立的那一刻开始采样:失败也能说清「命中了哪条规则、准备走哪条线」。
//
// 判定条件与 fillRoute 一致:来源是本机回环、源端口等于这次探测连面板入站用的本地端口、
// 并且连接已经选了出口(len(Chains)>0)。采到就停,不再空转。
type connWatch struct {
	snapshot func(context.Context) (singbox.KernelSnapshot, error)
	port     func() string
	stop     chan struct{}
	done     chan struct{}

	mu     sync.Mutex
	conn   *singbox.KernelConn
	direct []string
}

// fastSampleFor / fastSampleEvery / slowSampleEvery:开头 2 秒是失败最常见的时间窗,采密一点;
// 之后(超时路径)放慢,免得一次探测打几十次控制接口。
const (
	fastSampleFor   = 2 * time.Second
	fastSampleEvery = 40 * time.Millisecond
	slowSampleEvery = 200 * time.Millisecond
	sampleTimeout   = 1200 * time.Millisecond
	closeWait       = 1500 * time.Millisecond
)

// startConnWatch 开始采样。snapshot 为空(没接控制接口)时返回 nil,调用方按「没有证据」处理。
func startConnWatch(ctx context.Context, snapshot func(context.Context) (singbox.KernelSnapshot, error), port func() string) *connWatch {
	if snapshot == nil || port == nil {
		return nil
	}
	w := &connWatch{snapshot: snapshot, port: port, stop: make(chan struct{}), done: make(chan struct{})}
	go w.run(ctx)
	return w
}

func (w *connWatch) run(ctx context.Context) {
	defer close(w.done)
	fastUntil := time.Now().Add(fastSampleFor)
	for {
		w.sampleOnce(ctx)
		w.mu.Lock()
		got := w.conn != nil
		w.mu.Unlock()
		if got {
			return
		}
		wait := slowSampleEvery
		if time.Now().Before(fastUntil) {
			wait = fastSampleEvery
		}
		select {
		case <-w.stop:
			return
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// sampleOnce 读一次表,把这条探测的连接记下来(已经记过就什么都不做)。
func (w *connWatch) sampleOnce(ctx context.Context) {
	p := w.port()
	if p == "" {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, sampleTimeout)
	defer cancel()
	snap, err := w.snapshot(cctx)
	if err != nil {
		return
	}
	for i := range snap.Conns {
		c := snap.Conns[i]
		if c.SourcePort == p && isLoopback(c.Source) && len(c.Chains) > 0 {
			w.mu.Lock()
			if w.conn == nil {
				w.conn, w.direct = &c, snap.DirectTags
			}
			w.mu.Unlock()
			return
		}
	}
}

// Close 停掉采样并返回采到的证据(可能全是空)。最多等一次读表的时间,不让调用方卡在后台协程上。
// 还没采到时会自己再读最后一次:探测刚失败的那一刻,记录往往还在表里,晚一步就没了。
func (w *connWatch) Close() (*singbox.KernelConn, []string) {
	if w == nil {
		return nil, nil
	}
	close(w.stop)
	select {
	case <-w.done:
	case <-time.After(closeWait):
	}
	w.mu.Lock()
	got := w.conn != nil
	w.mu.Unlock()
	if !got {
		w.sampleOnce(context.Background())
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.conn, w.direct
}
