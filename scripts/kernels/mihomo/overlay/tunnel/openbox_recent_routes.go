package tunnel

import (
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"
	C "github.com/metacubex/mihomo/constant"
)

const (
	openBoxRecentRoutesLimit = 256
	openBoxRecentRouteMaxAge = 2 * time.Minute
)

// OpenBoxRecentRouteMetadata mirrors statistic.TrackerInfo's metadata fields
// while preserving the original destination IP before FakeIP host mapping clears DstIP.
type OpenBoxRecentRouteMetadata struct {
	NetWork     string   `json:"network"`
	Type        string   `json:"type"`
	SrcIP       string   `json:"sourceIP"`
	DstIP       string   `json:"destinationIP"`
	OriginDstIP string   `json:"originDestinationIP,omitempty"`
	SrcPort     string   `json:"sourcePort"`
	DstPort     string   `json:"destinationPort"`
	InIP        string   `json:"inboundIP"`
	InPort      string   `json:"inboundPort"`
	InName      string   `json:"inboundName"`
	Host        string   `json:"host"`
	DNSMode     string   `json:"dnsMode"`
	RemoteDst   string   `json:"remoteDestination"`
	ProxyHops   []string `json:"proxyHops,omitempty"`
}

// OpenBoxRecentRoute records a routed connection decision immediately after
// resolveMetadata selects an outbound, without inserting transient/pending/failed
// entries into statistic.DefaultManager (/connections).
type OpenBoxRecentRoute struct {
	ID          string                     `json:"id"`
	Metadata    OpenBoxRecentRouteMetadata `json:"metadata"`
	Start       time.Time                  `json:"start"`
	Chains      []string                   `json:"chains"`
	Rule        string                     `json:"rule"`
	RulePayload string                     `json:"rulePayload"`
	DialState   string                     `json:"dialState"`
	DialMs      int64                      `json:"dialMs"`
	DialError   string                     `json:"dialError,omitempty"`
}

type openBoxRecentRouteSlot struct {
	entry    OpenBoxRecentRoute
	rejected bool
}

type openBoxRecentRouteRing struct {
	mu    sync.RWMutex
	slots [openBoxRecentRoutesLimit]*openBoxRecentRouteSlot
	next  int
	count int
}

var defaultOpenBoxRecentRoutes openBoxRecentRouteRing

type openBoxRecentRouteHandle struct {
	ring *openBoxRecentRouteRing
	slot *openBoxRecentRouteSlot
}

func openBoxAddrString(ip netip.Addr) string {
	if !ip.IsValid() {
		return ""
	}
	return ip.Unmap().String()
}

func unwrapOpenBoxChains(proxy C.Proxy, metadata *C.Metadata) ([]string, bool) {
	if proxy == nil {
		return nil, false
	}
	var forward []string
	rejected := false
	seen := make(map[string]struct{}, 8)
	cur := proxy
	for range 16 {
		if cur == nil {
			break
		}
		name := cur.Name()
		if name != "" {
			if _, dup := seen[name]; dup {
				break
			}
			seen[name] = struct{}{}
			forward = append(forward, name)
		}
		if tp := cur.Type(); tp == C.Reject || tp == C.RejectDrop {
			rejected = true
		}
		next := cur.Unwrap(metadata, false)
		if next == nil || next == cur {
			break
		}
		cur = next
	}
	chains := make([]string, len(forward))
	for i := range forward {
		chains[i] = forward[len(forward)-1-i]
	}
	return chains, rejected
}

func isOpenBoxRejectChain(chains []string) bool {
	if len(chains) == 0 {
		return false
	}
	configMux.RLock()
	active := proxies
	rejectAlias := builtinName("REJECT")
	rejectDropAlias := builtinName("REJECT-DROP")
	configMux.RUnlock()
	for _, name := range chains {
		if name == "REJECT" || name == "REJECT-DROP" || name == rejectAlias || name == rejectDropAlias {
			return true
		}
		if p := active[name]; p != nil {
			if tp := p.Type(); tp == C.Reject || tp == C.RejectDrop {
				return true
			}
		}
	}
	return false
}

func beginOpenBoxRecentRoute(id uuid.UUID, metadata *C.Metadata, originDstIP netip.Addr, proxy C.Proxy, rule C.Rule) openBoxRecentRouteHandle {
	return defaultOpenBoxRecentRoutes.begin(time.Now(), id, metadata, originDstIP, proxy, rule)
}

func (r *openBoxRecentRouteRing) begin(now time.Time, id uuid.UUID, metadata *C.Metadata, originDstIP netip.Addr, proxy C.Proxy, rule C.Rule) openBoxRecentRouteHandle {
	if r == nil || metadata == nil || metadata.Type == C.INNER {
		return openBoxRecentRouteHandle{}
	}
	chains, rejected := unwrapOpenBoxChains(proxy, metadata)
	if chains == nil {
		chains = []string{}
	}
	ruleType := ""
	rulePayload := ""
	if rule != nil {
		ruleType = rule.RuleType().String()
		rulePayload = rule.Payload()
	}
	idStr := ""
	if id != uuid.Nil {
		idStr = id.String()
	}
	slot := &openBoxRecentRouteSlot{
		rejected: rejected,
		entry: OpenBoxRecentRoute{
			ID: idStr,
			Metadata: OpenBoxRecentRouteMetadata{
				NetWork:     metadata.NetWork.String(),
				Type:        metadata.Type.String(),
				SrcIP:       openBoxAddrString(metadata.SrcIP),
				DstIP:       openBoxAddrString(metadata.DstIP),
				OriginDstIP: openBoxAddrString(originDstIP),
				SrcPort:     strconv.FormatUint(uint64(metadata.SrcPort), 10),
				DstPort:     strconv.FormatUint(uint64(metadata.DstPort), 10),
				InIP:        openBoxAddrString(metadata.InIP),
				InPort:      strconv.FormatUint(uint64(metadata.InPort), 10),
				InName:      metadata.InName,
				Host:        metadata.Host,
				DNSMode:     metadata.DNSMode.String(),
				RemoteDst:   metadata.RemoteDst,
			},
			Start:       now,
			Chains:      chains,
			Rule:        ruleType,
			RulePayload: rulePayload,
			DialState:   "dialing",
		},
	}
	r.mu.Lock()
	r.slots[r.next] = slot
	r.next = (r.next + 1) % openBoxRecentRoutesLimit
	if r.count < openBoxRecentRoutesLimit {
		r.count++
	}
	r.mu.Unlock()
	return openBoxRecentRouteHandle{ring: r, slot: slot}
}

func (h openBoxRecentRouteHandle) finish(elapsed time.Duration, conn C.Connection, metadata, dialMetadata *C.Metadata, err error) {
	if h.ring == nil || h.slot == nil {
		return
	}
	ms := elapsed.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	var connChains []string
	var remoteDst string
	if conn != nil {
		connChains = append([]string(nil), conn.Chains()...)
		remoteDst = conn.RemoteDestination()
	}
	var proxyHops []string
	if metadata != nil && len(metadata.ProxyHops) > 0 {
		proxyHops = append([]string(nil), metadata.ProxyHops...)
	}
	rejected := err == nil && (h.slot.rejected || isOpenBoxRejectChain(connChains))

	h.ring.mu.Lock()
	defer h.ring.mu.Unlock()
	h.slot.entry.DialMs = ms
	if dialMetadata != nil && h.slot.entry.Metadata.DstIP == "" && dialMetadata.DstIP.IsValid() {
		h.slot.entry.Metadata.DstIP = openBoxAddrString(dialMetadata.DstIP)
	}
	if remoteDst != "" {
		h.slot.entry.Metadata.RemoteDst = remoteDst
	}
	if len(proxyHops) > 0 {
		h.slot.entry.Metadata.ProxyHops = proxyHops
	}
	if len(connChains) > 0 {
		h.slot.entry.Chains = connChains
	}
	switch {
	case err != nil:
		h.slot.entry.DialState = "failed"
		h.slot.entry.DialError = err.Error()
	case rejected:
		h.slot.entry.DialState = "rejected"
	default:
		h.slot.entry.DialState = "established"
	}
}

func (r *openBoxRecentRouteRing) snapshot(now time.Time) []OpenBoxRecentRoute {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]OpenBoxRecentRoute, 0, r.count)
	for i := range r.count {
		idx := (r.next - 1 - i + openBoxRecentRoutesLimit) % openBoxRecentRoutesLimit
		slot := r.slots[idx]
		if slot == nil {
			continue
		}
		if now.Sub(slot.entry.Start) > openBoxRecentRouteMaxAge {
			continue
		}
		cp := slot.entry
		cp.Chains = append([]string(nil), slot.entry.Chains...)
		if len(slot.entry.Metadata.ProxyHops) > 0 {
			cp.Metadata.ProxyHops = append([]string(nil), slot.entry.Metadata.ProxyHops...)
		}
		out = append(out, cp)
	}
	return out
}

// OpenBoxRecentRoutes returns recent route-matched connections newest-first.
func OpenBoxRecentRoutes() []OpenBoxRecentRoute {
	return defaultOpenBoxRecentRoutes.snapshot(time.Now())
}
