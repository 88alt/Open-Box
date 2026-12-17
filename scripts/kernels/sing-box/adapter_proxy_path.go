package adapter

import (
	"context"
	"sync"

	"github.com/sagernet/sing-box/log"
)

type openBoxProxyPathKey struct{}

type OpenBoxProxyPath struct {
	access sync.Mutex
	hops   []Outbound
}

func OpenBoxProxyPathFrom(ctx context.Context) *OpenBoxProxyPath {
	path, _ := ctx.Value(openBoxProxyPathKey{}).(*OpenBoxProxyPath)
	return path
}

func ForkOpenBoxProxyPath(ctx context.Context) (context.Context, *OpenBoxProxyPath) {
	path := new(OpenBoxProxyPath)
	return context.WithValue(ctx, openBoxProxyPathKey{}, path), path
}

func (p *OpenBoxProxyPath) Record(hops []Outbound) {
	if p == nil {
		return
	}
	p.access.Lock()
	defer p.access.Unlock()
	p.hops = append([]Outbound(nil), hops...)
}

func (p *OpenBoxProxyPath) Hops() []Outbound {
	if p == nil {
		return nil
	}
	p.access.Lock()
	defer p.access.Unlock()
	return append([]Outbound(nil), p.hops...)
}

func (p *OpenBoxProxyPath) WithOutboundChain(chain []Outbound) []Outbound {
	hops := p.Hops()
	if len(chain) == 0 || len(hops) == 0 {
		return chain
	}
	result := make([]Outbound, 0, len(chain)+len(hops))
	result = append(result, chain[:len(chain)-1]...)
	result = append(result, hops...)
	return append(result, chain[len(chain)-1])
}

func RecordOpenBoxProxySelection(ctx context.Context, group, selected Outbound) {
	if !log.IsProxyTransport(ctx) {
		return
	}
	if metadata := ContextFrom(ctx); metadata != nil && len(metadata.OutboundChain) != 0 &&
		metadata.OutboundChain[len(metadata.OutboundChain)-1] == group {
		metadata.OutboundChain = append(append([]Outbound(nil), metadata.OutboundChain...), selected)
	}
}
