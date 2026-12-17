package option

import (
	"math"

	"github.com/sagernet/sing/common/json/badoption"
)

type NodeScoreWeights struct {
	Latency  float64 `json:"latency"`
	Download float64 `json:"download"`
	Jitter   float64 `json:"jitter"`
}

func (w NodeScoreWeights) Valid() bool {
	return w.Latency >= 0 && w.Latency <= 100 && w.Download >= 0 && w.Download <= 100 &&
		w.Jitter >= 0 && w.Jitter <= 100 && math.Abs(w.Latency+w.Download+w.Jitter-100) < 1e-9
}

// Local, per-connection balancing. No remote aggregation endpoint is needed.
type LoadBalanceOutboundOptions struct {
	Bandwidth        bool               `json:"bandwidth,omitempty"`
	NodeScoreWeights *NodeScoreWeights  `json:"node_score_weights,omitempty"`
	Outbounds        []string           `json:"outbounds" reference:"outbound"`
	URL              string             `json:"url,omitempty"`
	Interval         badoption.Duration `json:"interval,omitempty"`
	Timeout          badoption.Duration `json:"timeout,omitempty"`
	ExpectedStatus   string             `json:"expected_status,omitempty"`
}
