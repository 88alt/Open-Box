package fakeip

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing/common/logger"
)

type openboxFailingFakeIPStorage struct{ *MemoryStorage }

func (*openboxFailingFakeIPStorage) FakeIPStoreWithMetadata(netip.Addr, string, *adapter.FakeIPMetadata) error {
	return errors.New("fixture: persistent storage unavailable")
}

func TestOpenBoxFakeIPFailedCommitDoesNotIssueUnmappedAddress(t *testing.T) {
	s := &Store{logger: logger.NOP(), storage: &openboxFailingFakeIPStorage{NewMemoryStorage()},
		inet4Range: netip.MustParsePrefix("198.19.0.0/16"), inet4Current: netip.MustParseAddr("198.19.0.1"), inet4Last: netip.MustParseAddr("198.19.255.255")}
	address, err := s.Create("failed.test", false)
	if err == nil || address.IsValid() {
		t.Fatalf("issued an uncommitted address: %v, %v", address, err)
	}
}
