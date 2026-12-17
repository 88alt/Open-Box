package context

import (
	"context"
	"sync"

	"github.com/gofrs/uuid/v5"
	C "github.com/metacubex/mihomo/constant"
)

type openBoxConnectionOriginKey struct{}

// Keep the original endpoint and tracker ID separate from the proxy transport's addresses.
func WithOpenBoxConnectionOrigin(ctx context.Context, id uuid.UUID, metadata *C.Metadata) context.Context {
	if metadata.Type == C.INNER || !metadata.SourceValid() {
		return ctx
	}
	metadata.OpenBoxConnectionID = id
	return context.WithValue(ctx, openBoxConnectionOriginKey{}, &C.ConnectionOrigin{
		ConnectionID: id,
		SrcIP:        metadata.SrcIP.Unmap(),
		SrcPort:      metadata.SrcPort,
	})
}

func OpenBoxConnectionOrigin(ctx context.Context) *C.ConnectionOrigin {
	origin, _ := ctx.Value(openBoxConnectionOriginKey{}).(*C.ConnectionOrigin)
	return origin
}

type openBoxProxyPathKey struct{}
type openBoxProxyHopKey struct{}

type OpenBoxProxyPath struct {
	mu   sync.Mutex
	hops []C.Chain
}

type OpenBoxProxyHop struct {
	path  *OpenBoxProxyPath
	depth int
}

func NewOpenBoxProxyPath(ctx context.Context) (context.Context, *OpenBoxProxyPath) {
	if OpenBoxConnectionOrigin(ctx) == nil {
		return ctx, nil
	}
	path := new(OpenBoxProxyPath)
	return context.WithValue(ctx, openBoxProxyPathKey{}, path), path
}

func BeginOpenBoxProxyHop(ctx context.Context) (context.Context, OpenBoxProxyHop) {
	path, _ := ctx.Value(openBoxProxyPathKey{}).(*OpenBoxProxyPath)
	if path == nil {
		return ctx, OpenBoxProxyHop{}
	}
	depth, _ := ctx.Value(openBoxProxyHopKey{}).(int)
	path.mu.Lock()
	// A retry of this hop replaces the trace of the previous candidate.
	if depth < len(path.hops) {
		path.hops = path.hops[:depth]
	}
	path.mu.Unlock()
	return context.WithValue(ctx, openBoxProxyHopKey{}, depth+1), OpenBoxProxyHop{path, depth}
}

func (h OpenBoxProxyHop) Record(chain C.Chain) {
	if h.path == nil || len(chain) == 0 {
		return
	}
	h.path.mu.Lock()
	defer h.path.mu.Unlock()
	for len(h.path.hops) <= h.depth {
		h.path.hops = append(h.path.hops, nil)
	}
	h.path.hops[h.depth] = append(C.Chain(nil), chain...)
}

func (p *OpenBoxProxyPath) Chains() C.Chain {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var names C.Chain
	for _, hop := range p.hops {
		names = append(names, hop...)
	}
	return names
}
