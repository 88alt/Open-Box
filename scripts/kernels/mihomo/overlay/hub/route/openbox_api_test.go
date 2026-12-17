package route

import (
	"encoding/json"
	"net/netip"
	"testing"

	"github.com/metacubex/http"
	"github.com/metacubex/http/httptest"
)

func TestOpenBoxRecentRoutesEndpoint(t *testing.T) {
	handler := openboxRouter()
	req := httptest.NewRequest(http.MethodGet, "/recent-routes", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Routes []map[string]any `json:"routes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body.Routes == nil {
		t.Fatalf("expected non-nil routes slice")
	}
}

func TestOpenBoxProbeMetadataParsesLiteralIP(t *testing.T) {
	meta4, err := openboxProbeMetadata("1.1.1.1:443")
	if err != nil {
		t.Fatalf("ipv4 metadata error: %v", err)
	}
	if meta4.Host != "" || meta4.DstIP != netip.MustParseAddr("1.1.1.1") || meta4.DstPort != 443 {
		t.Fatalf("unexpected ipv4 metadata: %+v", meta4)
	}

	meta6, err := openboxProbeMetadata("[2606:4700::1]:8443")
	if err != nil {
		t.Fatalf("ipv6 metadata error: %v", err)
	}
	if meta6.Host != "" || meta6.DstIP != netip.MustParseAddr("2606:4700::1") || meta6.DstPort != 8443 {
		t.Fatalf("unexpected ipv6 metadata: %+v", meta6)
	}

	metaMapped, err := openboxProbeMetadata("[::ffff:8.8.8.8]:443")
	if err != nil {
		t.Fatalf("mapped ipv4 metadata error: %v", err)
	}
	if metaMapped.Host != "" || metaMapped.DstIP != netip.MustParseAddr("8.8.8.8") || metaMapped.DstPort != 443 {
		t.Fatalf("unexpected mapped ipv4 metadata: %+v", metaMapped)
	}

	metaDomain, err := openboxProbeMetadata("speed.cloudflare.com:443")
	if err != nil {
		t.Fatalf("domain metadata error: %v", err)
	}
	if metaDomain.Host != "speed.cloudflare.com" || metaDomain.DstIP.IsValid() || metaDomain.DstPort != 443 {
		t.Fatalf("unexpected domain metadata: %+v", metaDomain)
	}

	if _, err := openboxProbeMetadata("invalid-address"); err == nil {
		t.Fatal("expected error for address without port")
	}
}
