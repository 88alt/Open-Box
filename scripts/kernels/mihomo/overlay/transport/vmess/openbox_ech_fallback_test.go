package vmess

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"math/big"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/component/ech"
	tlsC "github.com/metacubex/mihomo/component/tls"
	"github.com/metacubex/tls"
)

func openBoxTestServer(t *testing.T, serverName string, failNext *atomic.Bool) (string, *tls.Config) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: serverName},
		DNSNames:     []string{serverName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	srvCfg := &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: priv}},
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				if failNext != nil && failNext.Swap(false) {
					return
				}
				_ = c.SetDeadline(time.Now().Add(3 * time.Second))
				tlsConn := tls.Server(c, srvCfg.Clone())
				if err := tlsConn.HandshakeContext(context.Background()); err != nil {
					return
				}
				_ = c.SetDeadline(time.Time{})
				_, _ = io.Copy(io.Discard, tlsConn)
			}(conn)
		}
	}()
	return ln.Addr().String(), srvCfg
}

func openBoxTestWSServer(t *testing.T, serverName string) string {
	t.Helper()
	addr, srvCfg := openBoxTestServer(t, serverName, nil)
	_ = addr
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(3 * time.Second))
				tlsConn := tls.Server(c, srvCfg.Clone())
				if err := tlsConn.HandshakeContext(context.Background()); err != nil {
					return
				}
				buf := make([]byte, 512)
				n, err := tlsConn.Read(buf)
				if err != nil || n == 0 {
					return
				}
				if bytes.Contains(buf[:n], []byte("Upgrade: websocket")) {
					_, _ = tlsConn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"))
				}
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func openBoxDummyECHConfigList() []byte {
	publicName := []byte("public.example.com")
	var single bytes.Buffer
	single.Write([]byte{0xfe, 0x0d}) // ECH version
	// payload built explicitly to compute length
	var inner bytes.Buffer
	inner.WriteByte(1)                      // config_id
	inner.Write([]byte{0x00, 0x20})         // X25519 KEM
	inner.Write([]byte{0x00, 0x20})         // pk length = 32
	inner.Write(bytes.Repeat([]byte{0x42}, 32))
	inner.Write([]byte{0x00, 0x04, 0x00, 0x01, 0x00, 0x01}) // HKDF-SHA256 + AES-128-GCM
	inner.WriteByte(64)                                      // max_name_len
	inner.WriteByte(byte(len(publicName)))
	inner.Write(publicName)
	inner.Write([]byte{0x00, 0x00}) // extensions
	single.WriteByte(byte(inner.Len() >> 8))
	single.WriteByte(byte(inner.Len()))
	single.Write(inner.Bytes())

	var list bytes.Buffer
	list.WriteByte(byte(single.Len() >> 8))
	list.WriteByte(byte(single.Len()))
	list.Write(single.Bytes())
	return list.Bytes()
}

func TestOpenBoxMihomoECHDNSFailureZeroRedial(t *testing.T) {
	oldCooldown := ech.OpenBoxDNSFailCooldown
	ech.OpenBoxDNSFailCooldown = 5 * time.Second
	defer func() { ech.OpenBoxDNSFailCooldown = oldCooldown }()

	addr, _ := openBoxTestServer(t, "ech.example.test", nil)
	wsAddr := openBoxTestWSServer(t, "ech.example.test")

	var queries atomic.Int32
	echCfg := &ech.Config{
		GetEncryptedClientHelloConfigList: func(ctx context.Context, serverName string) ([]byte, error) {
			queries.Add(1)
			return nil, errors.New("dns blocked")
		},
	}

	for _, fp := range []string{"", "chrome"} {
		raw, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		conn, err := StreamTLSConn(context.Background(), raw, &TLSConfig{
			Host:              "ech.example.test",
			SkipCertVerify:    true,
			ClientFingerprint: fp,
			ECH:               echCfg,
		})
		if err != nil {
			_ = raw.Close()
			t.Fatalf("fp=%q StreamTLSConn expected zero-redial plain TLS fallback, got %v", fp, err)
		}
		_ = conn.Close()
	}

	rawWS, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wsConn, err := StreamWebsocketConn(context.Background(), rawWS, &WebsocketConfig{
		Host:             "ech.example.test",
		Port:             "443",
		Path:             "/ws",
		Headers:          http.Header{},
		TLS:              true,
		TLSConfig:        &tls.Config{ServerName: "ech.example.test", InsecureSkipVerify: true, NextProtos: []string{"http/1.1"}},
		ECHConfig:        echCfg,
		V2rayHttpUpgrade: true,
	})
	if err != nil {
		_ = rawWS.Close()
		t.Fatalf("StreamWebsocketConn expected zero-redial plain TLS fallback, got %v", err)
	}
	_ = wsConn.Close()

	if got := queries.Load(); got != 1 {
		t.Fatalf("expected 1 DNS query across cooldown window, got %d", got)
	}
}

func TestOpenBoxMihomoECHHandshakeFailureMarksBypassAndRetryable(t *testing.T) {
	addr, _ := openBoxTestServer(t, "ech.example.test", nil)
	echList := openBoxDummyECHConfigList()
	echCfg := &ech.Config{
		GetEncryptedClientHelloConfigList: func(ctx context.Context, serverName string) ([]byte, error) {
			return echList, nil
		},
	}

	for _, fp := range []string{"", "chrome"} {
		echCfg.MarkBypass(false)
		raw1, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		_, err = StreamTLSConn(context.Background(), raw1, &TLSConfig{
			Host:              "ech.example.test",
			SkipCertVerify:    true,
			ClientFingerprint: fp,
			ECH:               echCfg,
		})
		_ = raw1.Close()
		if err == nil {
			t.Fatalf("fp=%q expected initial ECH rejection against non-ECH server", fp)
		}
		if !echCfg.ShouldBypass() {
			t.Fatalf("fp=%q expected bypass flag after ECH handshake rejection", fp)
		}
		if !tlsC.ShouldRetryReality(err) || !ech.ShouldRetryECH(err) {
			t.Fatalf("fp=%q expected retryable ECH fallback error, got %T: %v", fp, err, err)
		}

		// Immediate retry succeeds cleanly over plain TLS without re-enabling ECH.
		raw2, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		conn2, err := StreamTLSConn(context.Background(), raw2, &TLSConfig{
			Host:              "ech.example.test",
			SkipCertVerify:    true,
			ClientFingerprint: fp,
			ECH:               echCfg,
		})
		if err != nil {
			_ = raw2.Close()
			t.Fatalf("fp=%q retry after bypass failed: %v", fp, err)
		}
		_ = conn2.Close()
	}
}

func TestOpenBoxMihomoECHBypassSelfHealing(t *testing.T) {
	var failNext atomic.Bool
	addr, _ := openBoxTestServer(t, "heal.example.test", &failNext)
	var queries atomic.Int32
	echCfg := &ech.Config{
		GetEncryptedClientHelloConfigList: func(ctx context.Context, serverName string) ([]byte, error) {
			queries.Add(1)
			return nil, errors.New("no ech")
		},
	}
	echCfg.MarkBypass(true)
	failNext.Store(true)

	raw1, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = StreamTLSConn(context.Background(), raw1, &TLSConfig{
		Host:           "heal.example.test",
		SkipCertVerify: true,
		ECH:            echCfg,
	})
	_ = raw1.Close()
	if err == nil {
		t.Fatal("expected bypassed plain TLS failure when connection dropped")
	}
	if echCfg.ShouldBypass() {
		t.Fatal("expected ShouldBypass() to reset after bypassed handshake failure")
	}
	if !tlsC.ShouldRetryReality(err) {
		t.Fatalf("expected self-heal error to trigger outbound retry, got %v", err)
	}

	raw2, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn2, err := StreamTLSConn(context.Background(), raw2, &TLSConfig{
		Host:           "heal.example.test",
		SkipCertVerify: true,
		ECH:            echCfg,
	})
	if err != nil {
		_ = raw2.Close()
		t.Fatalf("expected recovered connection after self-heal, got %v", err)
	}
	_ = conn2.Close()
	if got := queries.Load(); got != 1 {
		t.Fatalf("expected self-heal retry to invoke ECH DNS lookup once, got %d", got)
	}
}

func TestOpenBoxMihomoECHWebsocketSharedTLSConfigNotMutated(t *testing.T) {
	wsAddr := openBoxTestWSServer(t, "ech.example.test")
	echList := openBoxDummyECHConfigList()
	sharedTLS := &tls.Config{ServerName: "ech.example.test", InsecureSkipVerify: true, NextProtos: []string{"http/1.1"}}
	echCfg := &ech.Config{
		GetEncryptedClientHelloConfigList: func(ctx context.Context, serverName string) ([]byte, error) {
			return echList, nil
		},
	}

	raw1, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = StreamWebsocketConn(context.Background(), raw1, &WebsocketConfig{
		Host:             "ech.example.test",
		Port:             "443",
		Path:             "/ws",
		Headers:          http.Header{},
		TLS:              true,
		TLSConfig:        sharedTLS,
		ECHConfig:        echCfg,
		V2rayHttpUpgrade: true,
	})
	_ = raw1.Close()
	if err == nil {
		t.Fatal("expected first WS handshake with dummy ECH to fail against non-ECH server")
	}
	if len(sharedTLS.EncryptedClientHelloConfigList) != 0 {
		t.Fatal("expected shared WebsocketConfig.TLSConfig not to be mutated by ECH handler")
	}

	raw2, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn2, err := StreamWebsocketConn(context.Background(), raw2, &WebsocketConfig{
		Host:             "ech.example.test",
		Port:             "443",
		Path:             "/ws",
		Headers:          http.Header{},
		TLS:              true,
		TLSConfig:        sharedTLS,
		ECHConfig:        echCfg,
		V2rayHttpUpgrade: true,
	})
	if err != nil {
		_ = raw2.Close()
		t.Fatalf("expected second WS handshake after bypass to succeed, got %v", err)
	}
	_ = conn2.Close()
}

func TestOpenBoxMihomoECHConcurrentRace(t *testing.T) {
	addr, _ := openBoxTestServer(t, "race.example.test", nil)
	echCfg := &ech.Config{
		GetEncryptedClientHelloConfigList: func(ctx context.Context, serverName string) ([]byte, error) {
			return nil, errors.New("dns blocked")
		},
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw, err := net.DialTimeout("tcp", addr, 3*time.Second)
			if err != nil {
				t.Errorf("dial failed: %v", err)
				return
			}
			conn, err := StreamTLSConn(context.Background(), raw, &TLSConfig{
				Host:              "race.example.test",
				SkipCertVerify:    true,
				ClientFingerprint: "chrome",
				ECH:               echCfg,
			})
			if err != nil {
				_ = raw.Close()
				t.Errorf("StreamTLSConn failed: %v", err)
				return
			}
			_ = conn.Close()
		}()
	}
	wg.Wait()
}
