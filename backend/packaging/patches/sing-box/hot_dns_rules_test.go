package dns

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	mDNS "github.com/miekg/dns"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/service"
)

type openboxRuntimeTestRouter struct{ adapter.Router }

type openboxCountDNSClose struct {
	adapter.DNSRule
	closed atomic.Int32
}

func (r *openboxCountDNSClose) Close() error { r.closed.Add(1); return nil }

func openboxRuntimeTestDNS(t *testing.T, rule adapter.DNSRule) *Router {
	r := raceTestRouter(t, &fakeDNSTransport{tag: "final"})
	r.ctx = service.ContextWith[adapter.Router](r.ctx, &openboxRuntimeTestRouter{})
	r.rules = []adapter.DNSRule{rule}
	return r
}

func TestOpenBoxHotRuntimeDNSLifetime(t *testing.T) {
	old := new(openboxCountDNSClose)
	r := openboxRuntimeTestDNS(t, old)
	state, release, err := r.openboxAcquireRules()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		commit, discard, err := r.OpenboxPrepareRules([]option.DNSRule{})
		if err != nil {
			t.Fatal(err)
		}
		if err = commit(); err != nil {
			t.Fatal(err)
		}
		discard()
	}
	if old.closed.Load() != 0 || !state.retired {
		t.Fatal("in-flight DNS generation was destroyed")
	}
	release()
	release()
	if old.closed.Load() != 1 {
		t.Fatalf("retired generation close count: %d", old.closed.Load())
	}
	_ = r.openboxCloseRules()
	_ = r.openboxCloseRules()
	if _, _, err := r.openboxAcquireRules(); err == nil {
		t.Fatal("closed DNS router accepted another query")
	}
}

func TestOpenBoxHotRuntimeDNSConcurrentReaders(t *testing.T) {
	old := new(openboxCountDNSClose)
	r := openboxRuntimeTestDNS(t, old)
	var readers sync.WaitGroup
	for i := 0; i < 8; i++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for n := 0; n < 100; n++ {
				_, release, err := r.openboxAcquireRules()
				if err != nil {
					t.Error(err)
					return
				}
				release()
			}
		}()
	}
	for i := 0; i < 100; i++ {
		commit, discard, err := r.OpenboxPrepareRules([]option.DNSRule{})
		if err != nil {
			t.Fatal(err)
		}
		if err = commit(); err != nil {
			t.Fatal(err)
		}
		discard()
	}
	readers.Wait()
	_ = r.openboxCloseRules()
	if old.closed.Load() != 1 {
		t.Fatalf("original generation leaked or closed twice: %d", old.closed.Load())
	}
}

type openboxBlockedDNS struct {
	fakeDNSTransport
	started chan struct{}
	finish  chan struct{}
}

func (d *openboxBlockedDNS) Exchange(ctx context.Context, message *mDNS.Msg) (*mDNS.Msg, error) {
	close(d.started)
	select {
	case <-d.finish:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return d.fakeDNSTransport.Exchange(ctx, message)
}

func (d *openboxBlockedDNS) ExchangeAsync(ctx context.Context, message *mDNS.Msg, callback func(*mDNS.Msg, error)) {
	go func() { callback(d.Exchange(ctx, message)) }()
}

func TestOpenBoxHotRuntimeDNSAsyncCallback(t *testing.T) {
	old := new(openboxCountDNSClose)
	r := openboxRuntimeTestDNS(t, old)
	transport := &openboxBlockedDNS{fakeDNSTransport: fakeDNSTransport{tag: "final"}, started: make(chan struct{}), finish: make(chan struct{})}
	done := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	message := new(mDNS.Msg)
	message.SetQuestion("hot.example.", mDNS.TypeA)
	r.ExchangeAsync(ctx, message, adapter.DNSQueryOptions{Transport: transport}, func(_ *mDNS.Msg, err error) {
		if old.closed.Load() != 0 {
			t.Error("DNS generation was closed before its callback finished")
		}
		done <- err
	})
	select {
	case <-transport.started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	commit, discard, err := r.OpenboxPrepareRules([]option.DNSRule{})
	if err != nil {
		t.Fatal(err)
	}
	defer discard()
	if err := commit(); err != nil {
		t.Fatal(err)
	}
	if old.closed.Load() != 0 {
		t.Fatal("in-flight asynchronous DNS rules destroyed during reload")
	}
	close(transport.finish)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	for old.closed.Load() == 0 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	if old.closed.Load() != 1 {
		t.Fatal("asynchronous DNS generation was not released exactly once")
	}
	_ = r.openboxCloseRules()
}
