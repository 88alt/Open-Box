package openbox

import (
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sagernet/netlink"
)

func TestOpenboxTerminalMACFallbacks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dhcp.leases")
	const content = "0 00:11:22:33:44:55 192.0.2.7 terminal *\n1 00:11:22:33:44:66 192.0.2.8 expired *\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	leases, _, _ := ReloadLeaseFiles([]string{path})
	leaseIP := netip.MustParseAddr("192.0.2.7")
	neighbors := map[netip.Addr]string{}
	for _, tc := range []struct {
		name string
		ip   netip.Addr
		want string
	}{
		{"lease", leaseIP, "00:11:22:33:44:55"},
		{"expired", netip.MustParseAddr("192.0.2.8"), ""},
		{"EUI-64", netip.MustParseAddr("fd00::211:22ff:fe33:4455"), "00:11:22:33:44:55"},
		{"privacy address", netip.MustParseAddr("fd00::2f03:ee3e:498d:67f0"), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := terminalMACFromSources(tc.ip, neighbors, leases); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	neighbors[leaseIP] = "ac:de:48:00:11:22"
	if got := terminalMACFromSources(leaseIP, neighbors, leases); got != neighbors[leaseIP] {
		t.Errorf("neighbor should take precedence over lease, got %q", got)
	}
	neighbors[leaseIP] = ""
	if got := terminalMACFromSources(leaseIP, neighbors, leases); got != "" {
		t.Errorf("conflicting neighbors should disable MAC matching, got %q", got)
	}
	invalid := netip.MustParseAddr("192.0.2.9")
	leases[invalid] = net.HardwareAddr{1, 0, 0, 0, 0, 0}
	if got := terminalMACFromSources(invalid, neighbors, leases); got != "" {
		t.Errorf("multicast address from lease must be ignored, got %q", got)
	}
}

func TestOpenboxTerminalMACLockFreeSnapshotAndLeaseMtimeCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dhcp.leases")
	const initialContent = "0 00:11:22:33:44:55 192.0.2.10 host-a *\n"
	if err := os.WriteFile(path, []byte(initialContent), 0o600); err != nil {
		t.Fatal(err)
	}

	// 1. leaseFileCache skips reparsing when (mtime, size) is unchanged and reloads on change.
	var cache leaseFileCache
	leases1, norm1, reloaded1 := cache.load([]string{path})
	if !reloaded1 || norm1[netip.MustParseAddr("192.0.2.10")] != "00:11:22:33:44:55" || len(leases1) != 1 {
		t.Fatalf("initial lease load unexpected: reloaded=%v norm=%v", reloaded1, norm1)
	}
	_, norm2, reloaded2 := cache.load([]string{path})
	if reloaded2 {
		t.Fatal("unchanged lease file was reparsed")
	}
	if norm2[netip.MustParseAddr("192.0.2.10")] != "00:11:22:33:44:55" {
		t.Fatalf("cached lease map mismatch: %v", norm2)
	}

	// ReloadLeaseFiles returns only ipToMAC (no wasted hostname maps) and isolates caller mutations.
	gotLeases, ipHost, macHost := ReloadLeaseFiles([]string{path})
	if ipHost != nil || macHost != nil {
		t.Fatalf("expected unused hostname maps to be nil, got %v %v", ipHost, macHost)
	}
	gotLeases[netip.MustParseAddr("192.0.2.99")] = net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	gotLeases2, _, _ := ReloadLeaseFiles([]string{path})
	if _, leaked := gotLeases2[netip.MustParseAddr("192.0.2.99")]; leaked {
		t.Fatal("caller mutation leaked into ReloadLeaseFiles cache")
	}

	// Mutating file size/mtime invalidates cache and loads new MAC.
	const updatedContent = "0 00:11:22:33:44:55 192.0.2.10 host-a *\n0 02:aa:bb:cc:dd:ee 192.0.2.11 host-b *\n"
	if err := os.WriteFile(path, []byte(updatedContent), 0o600); err != nil {
		t.Fatal(err)
	}
	_, norm3, reloaded3 := cache.load([]string{path})
	if !reloaded3 || norm3[netip.MustParseAddr("192.0.2.11")] != "02:aa:bb:cc:dd:ee" {
		t.Fatalf("updated lease file did not reload: reloaded=%v norm=%v", reloaded3, norm3)
	}

	// 2. TerminalMAC reads lock-free atomic snapshot and refreshes off the read path on expiry.
	origNeigh := terminalNeighList
	origFiles := terminalLeaseFiles
	origSnap := terminalSnapshot.Load()
	defer func() {
		deadline := time.Now().Add(2 * time.Second)
		for terminalRefresh.refreshing.Load() && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		terminalRefresh.mu.Lock()
		terminalNeighList = origNeigh
		terminalLeaseFiles = origFiles
		terminalSnapshot.Store(origSnap)
		terminalRefresh.leaseCache = leaseFileCache{}
		terminalRefresh.mu.Unlock()
	}()

	var neighCalls atomic.Int32
	terminalRefresh.mu.Lock()
	terminalLeaseFiles = []string{path}
	terminalRefresh.leaseCache = leaseFileCache{}
	terminalSnapshot.Store(nil)
	terminalNeighList = func(int, int) ([]netlink.Neigh, error) {
		n := neighCalls.Add(1)
		mac := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, byte(n)}
		return []netlink.Neigh{{IP: net.ParseIP("192.0.2.50"), HardwareAddr: mac, State: 0x02}}, nil
	}
	terminalRefresh.mu.Unlock()

	ip := netip.MustParseAddr("192.0.2.50")
	if got := TerminalMAC(ip); got != "02:00:00:00:00:01" {
		t.Fatalf("initial TerminalMAC = %q, want 02:00:00:00:00:01", got)
	}
	// Concurrent readers within TTL must hit atomic snapshot without extra netlink calls.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				if mac := TerminalMAC(ip); mac != "02:00:00:00:00:01" {
					t.Errorf("concurrent TerminalMAC = %q", mac)
				}
			}
		}()
	}
	wg.Wait()
	if calls := neighCalls.Load(); calls != 1 {
		t.Fatalf("expected 1 netlink call within 5s TTL, got %d", calls)
	}

	// Expire snapshot: concurrent call triggers background refresh and swaps to new MAC.
	expired := *terminalSnapshot.Load()
	expired.expires = time.Now().Add(-time.Second).UnixNano()
	terminalSnapshot.Store(&expired)
	_ = TerminalMAC(ip)
	deadline := time.Now().Add(2 * time.Second)
	for TerminalMAC(ip) != "02:00:00:00:00:02" && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if got := TerminalMAC(ip); got != "02:00:00:00:00:02" {
		t.Fatalf("background refresh did not swap snapshot, got %q", got)
	}
}
