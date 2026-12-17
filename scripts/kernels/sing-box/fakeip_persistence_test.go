package cachefile

import (
	"context"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"github.com/sagernet/bbolt"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/dns/transport/fakeip"
	"github.com/sagernet/sing/common/logger"
	"github.com/sagernet/sing/service"
)

func openboxPersistenceCache(t *testing.T, path string) (*CacheFile, func()) {
	t.Helper()
	db, err := bbolt.Open(path, 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	db.MaxBatchDelay = time.Millisecond
	c := &CacheFile{DB: db, storeFakeIP: true}
	closed := false
	closeDB := func() {
		if closed {
			return
		}
		closed = true
		c.saveMetadataAccess.Lock()
		if c.saveMetadataTimer != nil {
			c.saveMetadataTimer.Stop()
		}
		c.saveMetadataAccess.Unlock()
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(closeDB)
	return c, closeDB
}

func openboxPersistenceStore(t *testing.T, c *CacheFile) *fakeip.Store {
	t.Helper()
	ctx := service.ContextWith[adapter.CacheFile](context.Background(), c)
	s := fakeip.NewStore(ctx, logger.NOP(), netip.MustParsePrefix("198.19.0.0/16"), netip.MustParsePrefix("fc00::/18"))
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOpenBoxFakeIPMetadataReadIsNotDestructive(t *testing.T) {
	c, _ := openboxPersistenceCache(t, filepath.Join(t.TempDir(), "cache.db"))
	want := adapter.FakeIPMetadata{Inet4Range: netip.MustParsePrefix("198.19.0.0/16"), Inet4Current: netip.MustParseAddr("198.19.0.12")}
	if err := c.FakeIPSaveMetadata(&want); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 3; n++ {
		got := c.FakeIPMetadata()
		if got == nil || *got != want {
			t.Fatalf("read %d discarded durable cursor: %#v", n, got)
		}
	}
}

func TestOpenBoxFakeIPAnsweredAllocationHasDurableCursor(t *testing.T) {
	c, _ := openboxPersistenceCache(t, filepath.Join(t.TempDir(), "cache.db"))
	s := openboxPersistenceStore(t, c)
	for _, v6 := range []bool{false, true, false, true} {
		domain := "a.test"
		if v6 {
			domain = "b.test"
		}
		address, err := s.Create(domain, v6)
		if err != nil {
			t.Fatal(err)
		}
		metadata := c.FakeIPMetadata()
		if metadata == nil {
			t.Fatal("answer became visible before a durable cursor existed")
		}
		cursor := metadata.Inet4Current
		if v6 {
			cursor = metadata.Inet6Current
		}
		if cursor != address {
			t.Fatalf("cursor %v is behind answered address %v", cursor, address)
		}
		if got, ok := c.FakeIPLoad(address); !ok || got != domain {
			t.Fatal("cursor committed without its address mapping")
		}
	}
}

func TestOpenBoxFakeIPCrashReopenKeepsMappingsAndDoesNotReuseCursor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.db")
	c, closeDB := openboxPersistenceCache(t, path)
	s := openboxPersistenceStore(t, c)
	first, err := s.Create("first.test", false)
	if err != nil {
		t.Fatal(err)
	}
	first6, err := s.Create("first.test", true)
	if err != nil {
		t.Fatal(err)
	}
	// Close only the DB, never Store.Close: model loss of the process after its
	// answers have reached clients. Repeated startup itself must not erase data.
	for n := 0; n < 3; n++ {
		closeDB()
		c, closeDB = openboxPersistenceCache(t, path)
		s = openboxPersistenceStore(t, c)
		for _, address := range []netip.Addr{first, first6} {
			if got, ok := s.Lookup(address); !ok || got != "first.test" {
				t.Fatalf("restart %d lost %v -> first.test", n, address)
			}
		}
	}
	next, err := s.Create("next.test", false)
	if err != nil || next == first {
		t.Fatalf("reused answered address: %v, %v", next, err)
	}
	next6, err := s.Create("next.test", true)
	if err != nil || next6 == first6 {
		t.Fatalf("reused answered IPv6: %v, %v", next6, err)
	}
	for address, domain := range map[netip.Addr]string{first: "first.test", first6: "first.test", next: "next.test", next6: "next.test"} {
		if got, ok := s.Lookup(address); !ok || got != domain {
			t.Fatalf("mapping changed: %v -> %s", address, got)
		}
	}
}

func TestOpenBoxFakeIPOneFamilyRangeChangeKeepsOtherMappings(t *testing.T) {
	for _, change := range []string{"disable-v6", "change-v6", "change-v4"} {
		t.Run(change, func(t *testing.T) {
			c, _ := openboxPersistenceCache(t, filepath.Join(t.TempDir(), "cache.db"))
			s := openboxPersistenceStore(t, c)
			first4, err := s.Create("first.test", false)
			if err != nil {
				t.Fatal(err)
			}
			first6, err := s.Create("first.test", true)
			if err != nil {
				t.Fatal(err)
			}
			range4, range6 := netip.MustParsePrefix("198.19.0.0/16"), netip.MustParsePrefix("fc00::/18")
			if change == "disable-v6" {
				range6 = netip.Prefix{}
			}
			if change == "change-v6" {
				range6 = netip.MustParsePrefix("fd00::/18")
			}
			if change == "change-v4" {
				range4 = netip.MustParsePrefix("198.18.0.0/16")
			}
			ctx := service.ContextWith[adapter.CacheFile](context.Background(), c)
			next := fakeip.NewStore(ctx, logger.NOP(), range4, range6)
			if err := next.Start(); err != nil {
				t.Fatal(err)
			}
			preserve, removed := first4, first6
			if change == "change-v4" {
				preserve, removed = first6, first4
			}
			if got, ok := next.Lookup(preserve); !ok || got != "first.test" {
				t.Fatal("unchanged family lost its mapping")
			}
			if _, ok := next.Lookup(removed); ok {
				t.Fatal("changed range retained an obsolete mapping")
			}
			address, err := next.Create("next.test", change == "change-v4")
			if err != nil || address == preserve {
				t.Fatalf("unchanged cursor was reused: %v, %v", address, err)
			}
		})
	}
}
