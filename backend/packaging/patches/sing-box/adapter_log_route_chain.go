package adapter

import (
	"context"

	"github.com/sagernet/sing-box/log"
)

func WithLogOutboundChain(ctx context.Context, chain []Outbound) context.Context {
	if len(chain) == 0 {
		return ctx
	}
	current := log.RouteChainFromContext(ctx)
	if len(current) == len(chain) {
		same := true
		for i, outbound := range chain {
			if current[len(chain)-1-i] != outbound.Tag() {
				same = false
				break
			}
		}
		if same {
			return ctx
		}
	}
	chains := make([]string, len(chain))
	for i, outbound := range chain {
		chains[len(chain)-1-i] = outbound.Tag()
	}
	return log.ContextWithRouteChain(ctx, chains)
}
