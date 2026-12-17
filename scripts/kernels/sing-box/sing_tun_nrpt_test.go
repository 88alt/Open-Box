package tun

import (
	"net/netip"
	"reflect"
	"testing"
)

func TestOpenBoxNRPTScopedResolvers(t *testing.T) {
	data := []byte(`[
 {"namespaces":[".corp.test"],"servers":["192.0.2.53","fc03:1136:3800::1","::ffff:192.0.2.53","fe80::1%7"],"directAccessServers":["2001:db8::53"]},
 {"namespaces":["."],"servers":["203.0.113.1"]},
 {"namespaces":[],"servers":["203.0.113.2"]},
 {"namespaces":["*"],"servers":["203.0.113.3"]},
 {"namespaces":["host.corp.test"],"servers":["bad.example","0.0.0.0","::","224.0.0.251","ff02::1","255.255.255.255","192.0.2.53"]}
 ]`)
	got, err := openboxNRPTAddresses(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []netip.Addr{netip.MustParseAddr("192.0.2.53"), netip.MustParseAddr("fc03:1136:3800::1"), netip.MustParseAddr("fe80::1%7"), netip.MustParseAddr("2001:db8::53")}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestOpenBoxNRPTInvalidOrEmptyPolicy(t *testing.T) {
	for _, input := range []string{"[]", "null"} {
		if got, err := openboxNRPTAddresses([]byte(input)); err != nil || len(got) != 0 {
			t.Fatal(input, got, err)
		}
	}
	for _, input := range []string{"", `{"servers":["192.0.2.1"]}`, `[{"servers":"192.0.2.1"}]`} {
		if _, err := openboxNRPTAddresses([]byte(input)); err == nil {
			t.Fatal("invalid policy accepted", input)
		}
	}
}
