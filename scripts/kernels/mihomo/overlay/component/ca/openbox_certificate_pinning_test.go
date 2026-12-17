package ca_test

import (
	"bufio"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/component/ca"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/quic-go"
	"github.com/metacubex/tls"
	"github.com/stretchr/testify/require"
)

func newPinTestCertificate(t *testing.T) (tls.Certificate, []byte, []byte) {
	t.Helper()
	certPEM, keyPEM, _, err := ca.NewRandomTLSKeyPair(ca.KeyPairTypeP256)
	require.NoError(t, err)
	pair, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	require.NoError(t, err)
	publicKey, err := x509.MarshalPKIXPublicKey(cert.PublicKey)
	require.NoError(t, err)
	certHash := sha256.Sum256(cert.Raw)
	keyHash := sha256.Sum256(publicKey)
	return pair, certHash[:], keyHash[:]
}

func TestOpenBoxCertificatePinsHTTPS(t *testing.T) {
	cert, certHash, keyHash := newPinTestCertificate(t)
	other, otherCertHash, otherKeyHash := newPinTestCertificate(t)
	cert.Certificate = append(cert.Certificate, other.Certificate[0])
	for _, client := range []struct {
		name        string
		fingerprint string
	}{{name: "tls"}, {name: "utls", fingerprint: "chrome"}} {
		for _, test := range []struct {
			name  string
			cert  []byte
			key   []byte
			match bool
		}{
			{name: "leaf-certificate", cert: certHash, match: true},
			{name: "leaf-key", key: keyHash, match: true},
			{name: "either-pin", cert: otherCertHash, key: keyHash, match: true},
			{name: "non-leaf-certificate", cert: otherCertHash},
			{name: "non-leaf-key", key: otherKeyHash},
			{name: "certificate-is-not-key", key: certHash},
		} {
			t.Run(fmt.Sprintf("%s/%s", client.name, test.name), func(t *testing.T) {
				server, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
					Certificates: []tls.Certificate{cert},
					NextProtos:   []string{"http/1.1"},
				})
				require.NoError(t, err)
				t.Cleanup(func() { _ = server.Close() })

				go func() {
					conn, err := server.Accept()
					if err != nil {
						return
					}
					defer conn.Close()
					_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
					if req, err := http.ReadRequest(bufio.NewReader(conn)); err == nil && req.Method == http.MethodConnect {
						_, _ = conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
					}
				}()

				config := map[string]any{
					"name":               "pin-test",
					"type":               "http",
					"server":             "127.0.0.1",
					"port":               server.Addr().(*net.TCPAddr).Port,
					"tls":                true,
					"client-fingerprint": client.fingerprint,
				}
				if test.cert != nil {
					config["openbox-certificate-sha256"] = []any{base64.StdEncoding.EncodeToString(test.cert)}
				}
				if test.key != nil {
					config["openbox-certificate-public-key-sha256"] = []any{base64.StdEncoding.EncodeToString(test.key)}
				}
				proxy, err := adapter.ParseProxy(config)
				require.NoError(t, err)

				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				conn, err := proxy.DialContext(ctx, &C.Metadata{Host: "target.invalid", DstPort: 80})
				if test.match {
					require.NoError(t, err)
					_ = conn.Close()
				} else {
					require.ErrorContains(t, err, "pin did not match")
				}
			})
		}
	}
}

func TestOpenBoxCertificatePinsQUIC(t *testing.T) {
	cert, certHash, keyHash := newPinTestCertificate(t)
	_, otherCertHash, _ := newPinTestCertificate(t)
	server, err := quic.ListenAddr("127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"pin-test"},
	}, &quic.Config{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = server.Close() })

	for _, test := range []struct {
		name  string
		cert  []byte
		key   []byte
		match bool
	}{
		{name: "certificate", cert: certHash, match: true},
		{name: "public-key", key: keyHash, match: true},
		{name: "wrong-certificate", cert: otherCertHash},
	} {
		t.Run(test.name, func(t *testing.T) {
			var certificates, publicKeys [][]byte
			if test.cert != nil {
				certificates = [][]byte{test.cert}
			}
			if test.key != nil {
				publicKeys = [][]byte{test.key}
			}
			pins, err := ca.NewOpenBoxCertificatePins(certificates, publicKeys)
			require.NoError(t, err)
			config, err := ca.GetTLSConfig(ca.Option{
				TLSConfig:       &tls.Config{NextProtos: []string{"pin-test"}},
				CertificatePins: pins,
			})
			require.NoError(t, err)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			conn, err := quic.DialAddr(ctx, server.Addr().String(), config, &quic.Config{})
			if test.match {
				require.NoError(t, err)
				_ = conn.CloseWithError(0, "")
			} else {
				require.ErrorContains(t, err, "pin did not match")
			}
		})
	}
}

func TestOpenBoxCertificatePinsRejectUnsupportedConfigs(t *testing.T) {
	pin := base64.StdEncoding.EncodeToString(make([]byte, sha256.Size))
	for _, test := range []struct {
		name      string
		config    map[string]any
		errorText string
	}{
		{"invalid-pin", map[string]any{"type": "http", "openbox-certificate-sha256": []any{"AQ=="}}, "32-byte"},
		{"unsupported-node", map[string]any{"type": "ss"}, "unsupported for proxy type"},
		{"missing-tls", map[string]any{"type": "http"}, "require TLS"},
		{"socks4", map[string]any{"type": "socks5", "tls": true, "openbox-socks-version": "4"}, "require SOCKS5"},
		{"alternate-cert-verifier", map[string]any{"type": "http", "tls": true, "fingerprint": "other"}, "cannot be combined"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := map[string]any{
				"name":                       "test",
				"server":                     "127.0.0.1",
				"port":                       8080,
				"openbox-certificate-sha256": []any{pin},
			}
			for k, v := range test.config {
				cfg[k] = v
			}
			_, err := adapter.ParseProxy(cfg)
			require.ErrorContains(t, err, test.errorText)
		})
	}
}
