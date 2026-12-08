package clashapi

import (
	"encoding/json"
	"sync/atomic"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
)

func TestOpenBoxConnectionFakeIP(t *testing.T) {
	for _, tc := range []struct {
		name    string
		address string
		fake    bool
	}{
		{"fake IPv4", "198.19.5.30", true},
		{"fake IPv6", "fc00::30", true},
		{"ordinary original destination", "192.0.2.30", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			connection := connectionObject{
				Metadata: adapter.InboundContext{
					Destination:       M.Socksaddr{Fqdn: "example.test", Port: 443},
					OriginDestination: M.ParseSocksaddrHostPort(tc.address, 443),
					FakeIP:            tc.fake,
				},
				Upload:   new(atomic.Int64),
				Download: new(atomic.Int64),
			}
			data, err := connection.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			var decoded struct {
				Metadata map[string]any `json:"metadata"`
			}
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded.Metadata["host"] != "example.test" || decoded.Metadata["destinationPort"] != "443" {
				t.Fatalf("unexpected connection destination: %v", decoded.Metadata)
			}
			fakeIP, hasFakeIP := decoded.Metadata["fakeIP"]
			if hasFakeIP != tc.fake || (tc.fake && fakeIP != tc.address) {
				t.Fatalf("unexpected fakeIP: %v (present: %v)", fakeIP, hasFakeIP)
			}
		})
	}
}
