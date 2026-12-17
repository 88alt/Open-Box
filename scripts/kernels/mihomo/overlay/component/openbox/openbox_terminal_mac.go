package openbox

import (
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sagernet/netlink"
)

const terminalMACRefreshInterval = 5 * time.Second

type terminalMACSnapshot struct {
	expires   int64
	macs      map[netip.Addr]string
	leaseMACs map[netip.Addr]string
}

var (
	terminalSnapshot atomic.Pointer[terminalMACSnapshot]
	terminalRefresh  struct {
		mu         sync.Mutex
		refreshing atomic.Bool
		leaseCache leaseFileCache
	}
	terminalNeighList = netlink.NeighList
)

var terminalLeaseFiles = []string{
	"/tmp/dhcp.leases",
	"/var/lib/misc/dnsmasq.leases",
	"/var/lib/dhcp/dhcpd.leases",
	"/var/lib/dhcpd/dhcpd.leases",
	"/var/lib/kea/kea-leases4.csv",
	"/var/lib/kea/kea-leases6.csv",
}

func refreshTerminalMACSnapshot(force bool) *terminalMACSnapshot {
	terminalRefresh.mu.Lock()
	defer terminalRefresh.mu.Unlock()
	nowNs := time.Now().UnixNano()
	if !force {
		if cur := terminalSnapshot.Load(); cur != nil && nowNs < cur.expires {
			return cur
		}
	}
	neighbors, _ := terminalNeighList(0, 0)
	_, leaseMACs, _ := terminalRefresh.leaseCache.load(terminalLeaseFiles)
	next := &terminalMACSnapshot{
		expires:   time.Now().Add(terminalMACRefreshInterval).UnixNano(),
		macs:      terminalMACs(neighbors),
		leaseMACs: leaseMACs,
	}
	terminalSnapshot.Store(next)
	return next
}

// Consult the kernel neighbor table for both IPv4 and IPv6, including privacy
// addresses. Reads use an atomic lock-free snapshot while refreshes run
// serially off the read path and atomically swap the snapshot. Ambiguous
// addresses match no terminal.
func TerminalMAC(ip netip.Addr) string {
	if !ip.IsValid() || ip.IsLoopback() {
		return ""
	}
	nowNs := time.Now().UnixNano()
	snap := terminalSnapshot.Load()
	if snap == nil {
		snap = refreshTerminalMACSnapshot(false)
	} else if nowNs >= snap.expires && terminalRefresh.refreshing.CompareAndSwap(false, true) {
		go func() {
			defer terminalRefresh.refreshing.Store(false)
			refreshTerminalMACSnapshot(true)
		}()
	}
	return terminalMACFromSnapshot(ip.WithZone("").Unmap(), snap)
}

func terminalMACFromSnapshot(ip netip.Addr, snap *terminalMACSnapshot) string {
	if snap != nil {
		if mac, found := snap.macs[ip]; found {
			return mac
		}
		if mac, found := snap.leaseMACs[ip]; found {
			return mac
		}
	}
	if mac, found := extractMACFromEUI64(ip); found {
		return ParseTerminalMAC(mac.String())
	}
	return ""
}

func terminalMACFromSources(ip netip.Addr, neighbors map[netip.Addr]string, leases map[netip.Addr]net.HardwareAddr) string {
	if mac, found := neighbors[ip]; found {
		return mac
	}
	if mac, found := leases[ip]; found {
		return ParseTerminalMAC(mac.String())
	}
	if mac, found := extractMACFromEUI64(ip); found {
		return ParseTerminalMAC(mac.String())
	}
	return ""
}

func ParseTerminalMAC(raw string) string {
	mac, err := net.ParseMAC(raw)
	if err != nil || len(mac) != 6 || mac[0]&1 != 0 || mac.String() == "00:00:00:00:00:00" {
		return ""
	}
	return mac.String()
}

func terminalMACs(neighbors []netlink.Neigh) map[netip.Addr]string {
	const incompleteOrFailed = 0x01 | 0x20
	macs := make(map[netip.Addr]string)
	for _, neighbor := range neighbors {
		if neighbor.State&incompleteOrFailed != 0 {
			continue
		}
		ip, ok := netip.AddrFromSlice(neighbor.IP)
		mac := ParseTerminalMAC(neighbor.HardwareAddr.String())
		if !ok || mac == "" {
			continue
		}
		ip = ip.Unmap()
		if current, exists := macs[ip]; exists && current != mac {
			macs[ip] = ""
		} else {
			macs[ip] = mac
		}
	}
	return macs
}
