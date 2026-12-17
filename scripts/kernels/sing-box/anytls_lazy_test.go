package anytls

import (
	"context"
	"os"
	"sync"
	"testing"

	client "github.com/anytls/sing-anytls"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing/common"
)

func TestOpenBoxAnyTLSLazyClient(t *testing.T) {
	h := &Outbound{ctx: context.Background(), clientOptions: client.ClientConfig{Password: "test"}}
	scope := adapter.NewScope(context.Background(), log.NewNOPFactory().NewLogger("test"))
	if err := h.Start(adapter.StartStateInitialize, scope); err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if common.LowMemory && h.client != nil {
		t.Fatal("unused node started a session pool")
	}
	if !common.LowMemory && h.client == nil {
		t.Fatal("normal build no longer starts its client")
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := h.initializeClient(); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if h.client == nil || h.sessionClient == nil {
		t.Fatal("first use did not initialize client")
	}
	first := h.client
	if err := h.initializeClient(); err != nil {
		t.Fatal(err)
	}
	if first != h.client {
		t.Fatal("client was initialized twice")
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if err := h.initializeClient(); err != os.ErrClosed {
		t.Fatalf("closed node restarted: %v", err)
	}
}

func TestOpenBoxAnyTLSCloseUnused(t *testing.T) {
	h := &Outbound{ctx: context.Background()}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if err := h.initializeClient(); err != os.ErrClosed {
		t.Fatalf("closed unused node initialized: %v", err)
	}
}
