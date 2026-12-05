package singbox

import (
	"context"
	"testing"
	"time"
)

const (
	oldFatal  = "Fri Dec  4 21:00:00 2026 daemon.err sing-box[100]: \x1b[31mFATAL\x1b[0m[0000] old failure"
	tunFatal  = "Fri Dec  4 21:35:08 2026 daemon.err sing-box[200]: \x1b[31mFATAL\x1b[0m[0003] start service: start inbound/tun[tun-in]: starting TUN interface: set routes: no route to host"
	redirFull = "Fri Dec  4 21:35:09 2026 daemon.err sing-box[201]: FATAL[0005] start service: start inbound/tun[tun-in]: auto-redirect: setup nftables: no buffer space available"
	redirEExi = "Fri Dec  4 21:35:10 2026 daemon.err sing-box[202]: FATAL[0005] start service: start inbound/tun[tun-in]: auto-redirect: setup nftables: file exists"
)

func TestLastFatalOnlyAfterMark(t *testing.T) {
	before := []string{oldFatal, "Fri Dec  4 21:30:00 2026 daemon.info sing-box[100]: started"}
	mark := markOf(before)
	// 重启之后:只认标记后面的
	after := append(append([]string{}, before...), tunFatal)
	got := lastFatal(after, mark, false)
	want := "FATAL[0003] start service: start inbound/tun[tun-in]: starting TUN interface: set routes: no route to host"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	// 新进程没留 FATAL 就死了:不能把标记之前老的那句当成这次的原因
	if got := lastFatal(before, mark, false); got != "" {
		t.Fatalf("old fatal must not be reused, got %q", got)
	}
}

func TestLastFatalMarkRotatedOut(t *testing.T) {
	// 缓冲转了一圈,标记那一行已经不在:退回按「没出现过的进程号」认
	mark := markOf([]string{oldFatal})
	lines := []string{"Fri Dec  4 21:31:00 2026 daemon.info sing-box[100]: still here", tunFatal}
	if got := lastFatal(lines, mark, false); got == "" {
		t.Fatalf("new pid fatal should be found")
	}
	// 只留老进程的行 → 空
	if got := lastFatal([]string{oldFatal}, mark, false); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestLastFatalNewPidsOnly(t *testing.T) {
	// 旧内核被停掉时晚到的 FATAL 记在标记后面,newPidsOnly 不算
	mark := markOf([]string{"Fri Dec  4 21:30:00 2026 daemon.info sing-box[100]: started"})
	lines := []string{"Fri Dec  4 21:30:00 2026 daemon.info sing-box[100]: started", oldFatal}
	if got := lastFatal(lines, mark, true); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := lastFatal(lines, mark, false); got == "" {
		t.Fatalf("without newPidsOnly the late fatal counts")
	}
}

func TestStartRetryDecisions(t *testing.T) {
	st := lastFatal([]string{tunFatal}, markOf(nil), false)
	r := startRetry{}
	if w, ok := r.next(st); !ok || w != startRetrySettle {
		t.Fatalf("tun start fatal should retry once, got %v %v", w, ok)
	}
	if _, ok := r.next(st); ok {
		t.Fatalf("tun start fatal retries only once")
	}

	// 没有 FATAL:不重试
	if _, ok := (&startRetry{autoRedirect: true}).next(""); ok {
		t.Fatalf("empty fatal must not retry")
	}

	// 临时性错误:按 2/5/10 秒最多三次,第四次不再试
	trans := lastFatal([]string{redirFull}, markOf(nil), false)
	rt := startRetry{autoRedirect: true}
	for i, want := range transientWaits {
		w, ok := rt.next(trans)
		if !ok || w != want {
			t.Fatalf("transient retry %d: got %v %v want %v", i, w, ok, want)
		}
	}
	if _, ok := rt.next(trans); ok {
		t.Fatalf("transient retries are capped at %d", len(transientWaits))
	}

	// auto_redirect 的非临时错误(EEXIST):只原样再起一次;没开 auto_redirect 不认
	ee := lastFatal([]string{redirEExi}, markOf(nil), false)
	re := startRetry{autoRedirect: true}
	if _, ok := re.next(ee); !ok {
		t.Fatalf("auto-redirect setup fatal should retry once")
	}
	if _, ok := re.next(ee); ok {
		t.Fatalf("and only once")
	}
	if _, ok := (&startRetry{}).next(ee); ok {
		t.Fatalf("without auto_redirect it is not this class")
	}
	// 别的 FATAL(比如配置读不到):直接失败,不重试
	if _, ok := (&startRetry{autoRedirect: true}).next("FATAL[0000] read config at x: no such file"); ok {
		t.Fatalf("unrelated fatal must not retry")
	}
	_ = time.Second
}

func TestAutoRedirectOf(t *testing.T) {
	on := map[string]any{"inbounds": []any{map[string]any{"type": "tun", "auto_redirect": true}}}
	off := map[string]any{"inbounds": []any{map[string]any{"type": "tun"}, map[string]any{"type": "mixed", "auto_redirect": true}}}
	if !autoRedirectOf(on) || autoRedirectOf(off) || autoRedirectOf(nil) {
		t.Fatalf("autoRedirectOf wrong")
	}
}

func TestDeployerKernelLogNil(t *testing.T) {
	d := &Deployer{}
	m := d.kernelLogMark(context.Background())
	if m.last != "" || len(m.pids) != 0 {
		t.Fatalf("nil KernelLog should give an empty mark")
	}
	if got := d.lastKernelFatal(context.Background(), m); got != "" {
		t.Fatalf("got %q", got)
	}
}
