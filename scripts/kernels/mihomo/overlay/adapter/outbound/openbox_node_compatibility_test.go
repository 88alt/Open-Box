package outbound

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha256"
	stdtls "crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/ca"
	"github.com/metacubex/mihomo/component/ech"
	tlsC "github.com/metacubex/mihomo/component/tls"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/transport/anytls/padding"
	"github.com/metacubex/mihomo/transport/anytls/session"
	"github.com/metacubex/mihomo/transport/socks4"
	"github.com/metacubex/mihomo/transport/vless/encryption"
	"github.com/metacubex/mihomo/transport/vless/vision"
	"github.com/metacubex/mihomo/transport/vmess"

	"github.com/gofrs/uuid/v5"
	"github.com/metacubex/http"
	"github.com/metacubex/quic-go"
	M "github.com/metacubex/sing/common/metadata"
	"github.com/metacubex/tls"
	utls "github.com/metacubex/utls"
	"golang.org/x/crypto/hkdf"
	"golang.org/x/net/http2"
)

func TestOpenBoxSOCKS4Handshake(t *testing.T) {
	for _, tt := range []struct {
		version string
		host    string
		want    string
	}{
		{"4", "127.0.0.1", "127.0.0.1:443"},
		{"4a", "fixture.test", "fixture.test:443"},
	} {
		t.Run(tt.version, func(t *testing.T) {
			proxy, err := NewSocks5(Socks5Option{
				OpenBoxSocksVersion: tt.version, Server: "127.0.0.1",
				Port: 1234, UserName: "fixture", UDP: true,
			})
			if err != nil || proxy.SupportUDP() {
				t.Fatalf("expected a TCP-only SOCKS4 proxy, got %v", err)
			}
			server, client := net.Pipe()
			defer server.Close()
			defer client.Close()
			proxyConn := make(chan error, 1)
			go func() {
				addr, _, user, err := socks4.ServerHandshake(server, nil)
				if err == nil && (addr != tt.want || user != "fixture") {
					err = fmt.Errorf("SOCKS4 target %q, user %q", addr, user)
				}
				proxyConn <- err
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			metadata := &C.Metadata{Host: tt.host, DstPort: 443}
			if ip, err := netip.ParseAddr(tt.host); err == nil {
				metadata.Host, metadata.DstIP = "", ip
			}
			if _, err := proxy.StreamConnContext(ctx, client, metadata); err != nil {
				t.Fatal(err)
			}
			if err := <-proxyConn; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOpenBoxWireGuardLocalPrefixes(t *testing.T) {
	addresses := []string{"192.0.2.1/24", "192.0.2.2/32", "2001:db8::2/64"}
	got, err := (WireGuardOption{OpenBoxLocalAddresses: addresses}).Prefixes()
	want := []netip.Prefix{
		netip.MustParsePrefix(addresses[0]), netip.MustParsePrefix(addresses[1]), netip.MustParsePrefix(addresses[2]),
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("local prefixes %v, error %v", got, err)
	}
}

func TestOpenBoxHTTPTransport(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := client.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	serverResult := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(server)
		request, err := http.ReadRequest(reader)
		if err == nil && (request.Method != "POST" || request.RequestURI != "/stream?token=1" ||
			request.Host != "fixture.test" || request.Header.Get("X-Fixture") != "a, b") {
			err = fmt.Errorf("unexpected HTTP request: %v", request)
		}
		if err == nil {
			var payload [4]byte
			_, err = io.ReadFull(reader, payload[:])
			if err == nil && string(payload[:]) != "ping" {
				err = fmt.Errorf("unexpected HTTP body: %q", payload)
			}
		}
		if err == nil {
			_, err = io.WriteString(server, "HTTP/1.1 200 OK\r\n\r\npong")
		}
		serverResult <- err
	}()
	conn, err := vmess.StreamOpenBoxHTTP(ctx, client, "127.0.0.1:80", &vmess.OpenBoxHTTPOptions{
		Method: "POST", Path: "/stream?token=1", Hosts: []string{"fixture.test"},
		Headers: http.Header{"X-Fixture": {"a", "b"}},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, "ping"); err != nil {
		t.Fatal(err)
	}
	var response [4]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil || string(response[:]) != "pong" {
		t.Fatalf("HTTP response %q, error %v", response, err)
	}
	if err := <-serverResult; err != nil {
		t.Fatal(err)
	}
}

func TestOpenBoxHTTP2Transport(t *testing.T) {
	serverResult := make(chan error, 1)
	server := httptest.NewUnstartedServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, request *stdhttp.Request) {
		if request.ProtoMajor != 2 || request.Method != "POST" || request.URL.RequestURI() != "/stream?token=1" ||
			request.Host != "fixture.test" || !reflect.DeepEqual(request.Header.Values("X-Fixture"), []string{"a", "b"}) {
			serverResult <- fmt.Errorf("unexpected HTTP/2 request: %v", request)
			w.WriteHeader(stdhttp.StatusBadRequest)
			return
		}
		w.WriteHeader(stdhttp.StatusOK)
		w.(stdhttp.Flusher).Flush()
		var payload [4]byte
		if _, err := io.ReadFull(request.Body, payload[:]); err != nil {
			serverResult <- err
			return
		}
		_, err := w.Write(payload[:])
		serverResult <- err
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dialer := stdtls.Dialer{Config: &stdtls.Config{InsecureSkipVerify: true, NextProtos: []string{"h2"}}}
	address := server.Listener.Addr().String()
	client, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	conn, err := vmess.StreamOpenBoxHTTP(ctx, client, address, &vmess.OpenBoxHTTPOptions{
		Method: "POST", Path: "/stream?token=1", Hosts: []string{"fixture.test"},
		Headers: http.Header{"X-Fixture": {"a", "b"}},
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := io.WriteString(conn, "ping"); err != nil {
		t.Fatal(err)
	}
	var response [4]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil || string(response[:]) != "ping" {
		t.Fatalf("HTTP/2 response %q, error %v", response, err)
	}
	if err := <-serverResult; err != nil {
		t.Fatal(err)
	}
}

func TestOpenBoxQUICTransportReusesConnection(t *testing.T) {
	fixture := httptest.NewTLSServer(nil)
	certificate := fixture.TLS.Certificates[0]
	fixture.Close()
	listener, err := quic.ListenAddr("127.0.0.1:0", &tls.Config{
		NextProtos: []string{"h3"},
		Certificates: []tls.Certificate{{
			Certificate: certificate.Certificate,
			PrivateKey:  certificate.PrivateKey,
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	serverResult := make(chan error, 1)
	go func() {
		connection, err := listener.Accept(ctx)
		if err != nil {
			serverResult <- err
			return
		}
		for i := 0; i < 2; i++ {
			stream, err := connection.AcceptStream(ctx)
			if err != nil {
				serverResult <- err
				return
			}
			var request [4]byte
			if _, err := io.ReadFull(stream, request[:]); err != nil {
				serverResult <- err
				return
			}
			_, err = stream.Write(request[:])
			if err != nil {
				serverResult <- err
				return
			}
			_ = stream.Close()
		}
		serverResult <- nil
	}()

	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	httpProxy, err := NewHttp(HttpOption{Server: host, Port: portNumber, TLS: true})
	if err != nil {
		t.Fatal(err)
	}
	transport, err := newOpenBoxQUICTransport(httpProxy.Base, true, true, host, "", nil, ca.Option{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer transport.close()
	for i := 0; i < 2; i++ {
		stream, err := transport.dial(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := stream.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(stream, "ping"); err != nil {
			t.Fatal(err)
		}
		var response [4]byte
		if _, err := io.ReadFull(stream, response[:]); err != nil || string(response[:]) != "ping" {
			t.Fatalf("QUIC response %q, error %v", response, err)
		}
		_ = stream.Close()
	}
	if err := <-serverResult; err != nil {
		t.Fatal(err)
	}
}

func TestOpenBoxHTTPRealityProxy(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	backend := httptest.NewTLSServer(nil)
	defer backend.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		secured, err := utls.RealityServer(ctx, server, &utls.RealityConfig{
			Config:      utls.Config{NextProtos: []string{"http/1.1"}, SessionTicketsDisabled: true},
			Type:        "tcp",
			Dest:        backend.Listener.Addr().String(),
			ServerNames: map[string]bool{"example.com": true},
			PrivateKey:  key.Bytes(),
			ShortIds:    map[[8]byte]bool{{}: true},
			DialContext: (&net.Dialer{}).DialContext,
		})
		if err != nil {
			result <- err
			return
		}
		defer secured.Close()
		request, err := http.ReadRequest(bufio.NewReader(secured))
		if err == nil && (request.Method != "CONNECT" || request.Host != "fixture.test:80") {
			err = fmt.Errorf("unexpected HTTP proxy request: %v", request)
		}
		if err == nil {
			_, err = io.WriteString(secured, "HTTP/1.1 200 OK\r\n\r\nauthenticated")
		}
		result <- err
	}()
	proxy, err := NewHttp(HttpOption{
		Server: "127.0.0.1", Port: 443, TLS: true, SNI: "example.com",
		ALPN: []string{"http/1.1"}, ClientFingerprint: "chrome",
		RealityOpts: RealityOptions{PublicKey: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())},
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := proxy.StreamConnContext(ctx, client, &C.Metadata{Host: "fixture.test", DstPort: 80})
	if err != nil {
		t.Fatalf("REALITY proxy handshake: %v", err)
	}
	var response [13]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil || string(response[:]) != "authenticated" {
		t.Fatalf("REALITY proxy response %q, error %v", response, err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestOpenBoxAnyTLSRealityProxy(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	backend := httptest.NewTLSServer(nil)
	defer backend.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	address := listener.Addr().(*net.TCPAddr)
	const password = "fixture"
	result := make(chan error, 1)
	go func() {
		server, err := listener.Accept()
		if err != nil {
			result <- err
			return
		}
		defer server.Close()
		if err = server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			result <- err
			return
		}
		secured, err := utls.RealityServer(ctx, server, &utls.RealityConfig{
			Config:      utls.Config{NextProtos: []string{"http/1.1"}, SessionTicketsDisabled: true},
			Type:        "tcp",
			Dest:        backend.Listener.Addr().String(),
			ServerNames: map[string]bool{"example.com": true},
			PrivateKey:  key.Bytes(),
			ShortIds:    map[[8]byte]bool{{}: true},
			DialContext: (&net.Dialer{}).DialContext,
		})
		if err != nil {
			result <- err
			return
		}
		defer secured.Close()
		var intro [34]byte
		if _, err = io.ReadFull(secured, intro[:]); err != nil {
			result <- err
			return
		}
		if [32]byte(intro[:32]) != sha256.Sum256([]byte(password)) {
			result <- fmt.Errorf("incorrect AnyTLS password")
			return
		}
		if _, err = io.CopyN(io.Discard, secured, int64(binary.BigEndian.Uint16(intro[32:]))); err != nil {
			result <- err
			return
		}
		var pad atomic.Pointer[padding.PaddingFactory]
		padding.UpdatePaddingScheme(padding.DefaultPaddingScheme, &pad)
		serverSession := session.NewServerSession(secured, func(stream *session.Stream) {
			defer stream.Close()
			dest, err := M.SocksaddrSerializer.ReadAddrPort(stream)
			if err == nil && dest.String() != "fixture.test:80" {
				err = fmt.Errorf("unexpected AnyTLS destination: %v", dest)
			}
			if err == nil {
				err = stream.HandshakeSuccess()
			}
			if err == nil {
				var request [4]byte
				_, err = io.ReadFull(stream, request[:])
				if err == nil {
					_, err = stream.Write(request[:])
				}
			}
			result <- err
		}, &pad)
		serverSession.Run()
		_ = serverSession.Close()
	}()
	proxy, err := NewAnyTLS(AnyTLSOption{
		Server: address.IP.String(), Port: address.Port, SNI: "example.com", Password: password,
		ALPN: []string{"http/1.1"}, ClientFingerprint: "chrome",
		RealityOpts: RealityOptions{PublicKey: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	conn, err := proxy.DialContext(ctx, &C.Metadata{Host: "fixture.test", DstPort: 80})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := io.WriteString(conn, "ping"); err != nil {
		t.Fatal(err)
	}
	var response [4]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil || string(response[:]) != "ping" {
		t.Fatalf("AnyTLS REALITY response %q, error %v", response, err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestOpenBoxSSPluginCertificateRoots(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Fixture CA"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Minute),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
	if err != nil {
		t.Fatal(err)
	}
	cert := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	for _, config := range []OpenBoxPluginCA{
		{Path: cert},
		{PEMBody: base64.StdEncoding.EncodeToString(der), Path: "missing-file"},
	} {
		roots, err := config.read()
		if err != nil || roots == nil {
			t.Fatalf("expected a private trust pool, got %v", err)
		}
	}
	link := filepath.Join(t.TempDir(), "symlink.pem")
	if err := os.Symlink(cert, link); err != nil {
		t.Fatal(err)
	}
	if _, err := (OpenBoxPluginCA{Path: link}).read(); err == nil {
		t.Fatal("symlink should be rejected")
	}

	// Unpinned QUIC v2ray-plugin skips certificate verification against self-signed servers,
	// while explicit OpenBoxPluginCA continues to enforce verification against the custom root.
	fixture := httptest.NewTLSServer(nil)
	serverCert := fixture.TLS.Certificates[0]
	fixture.Close()
	listener, err := quic.ListenAddr("127.0.0.1:0", &tls.Config{
		NextProtos: []string{"h3"},
		Certificates: []tls.Certificate{{
			Certificate: serverCert.Certificate,
			PrivateKey:  serverCert.PrivateKey,
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() {
		for {
			qconn, err := listener.Accept(ctx)
			if err != nil {
				return
			}
			go func(c *quic.Conn) {
				stream, err := c.AcceptStream(ctx)
				if err != nil {
					return
				}
				_, _ = io.Copy(stream, stream)
				_ = stream.Close()
			}(qconn)
		}
	}()
	qHost, qPortStr, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	qPort, err := strconv.Atoi(qPortStr)
	if err != nil {
		t.Fatal(err)
	}

	unpinnedSS, err := NewShadowSocks(ShadowSocksOption{
		Name:                    "ss-quic-unpinned",
		Server:                  qHost,
		Port:                    qPort,
		Password:                "password",
		Cipher:                  "aes-128-gcm",
		OpenBoxPluginQUIC:       true,
		OpenBoxPluginServerName: "selfsigned.example.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer unpinnedSS.Close()
	qStream, err := unpinnedSS.openBoxQUIC.dial(ctx)
	if err != nil {
		t.Fatalf("expected unpinned SS QUIC plugin to skip cert verify, got %v", err)
	}
	_ = qStream.Close()

	pinnedWrongSS, err := NewShadowSocks(ShadowSocksOption{
		Name:                    "ss-quic-wrong-ca",
		Server:                  qHost,
		Port:                    qPort,
		Password:                "password",
		Cipher:                  "aes-128-gcm",
		OpenBoxPluginQUIC:       true,
		OpenBoxPluginServerName: "selfsigned.example.test",
		OpenBoxPluginCA:         OpenBoxPluginCA{Path: cert},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer pinnedWrongSS.Close()
	if badStream, err := pinnedWrongSS.openBoxQUIC.dial(ctx); err == nil {
		_ = badStream.Close()
		t.Fatal("expected SS QUIC plugin with mismatched custom CA to reject self-signed cert")
	}
}

type openBoxPrefixConn struct {
	net.Conn
	prefix []byte
}

func (c *openBoxPrefixConn) Read(p []byte) (int, error) {
	if len(c.prefix) > 0 {
		n := copy(p, c.prefix)
		c.prefix = c.prefix[n:]
		return n, nil
	}
	return c.Conn.Read(p)
}

func readTLSRecord(conn net.Conn) ([]byte, error) {
	var header [5]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return nil, err
	}
	length := int(binary.BigEndian.Uint16(header[3:5]))
	record := make([]byte, 5+length)
	copy(record[:5], header[:])
	if _, err := io.ReadFull(conn, record[5:]); err != nil {
		return nil, err
	}
	return record, nil
}

// TestOpenBoxRealityClientVerAndMLKEMFallback verifies:
// 1. REALITY reports ClientVer 26.9.30 so Xray 26.3.27..26.9.7 servers with MinClientVer=[26,3,27] accept it.
// 2. When support-x25519mlkem768 is omitted, both VLESS TCP and VLESS XHTTP start with X25519MLKEM768,
//    automatically retry once without it against legacy servers that reject MLKEM, and remember the result.
// 3. Explicit support-x25519mlkem768=false never sends MLKEM; explicit true does not silently downgrade.
func TestOpenBoxRealityClientVerAndMLKEMFallback(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubKey := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	mlkemTag := []byte{0x11, 0xec} // utls.X25519MLKEM768

	// 1. MinClientVer = [26, 3, 27] acceptance
	t.Run("MinClientVer26", func(t *testing.T) {
		backend := httptest.NewTLSServer(nil)
		defer backend.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server, client := net.Pipe()
		defer server.Close()
		defer client.Close()
		done := make(chan error, 1)
		go func() {
			secured, err := utls.RealityServer(ctx, server, &utls.RealityConfig{
				Config:       utls.Config{NextProtos: []string{"http/1.1"}, SessionTicketsDisabled: true},
				Type:         "tcp",
				Dest:         backend.Listener.Addr().String(),
				ServerNames:  map[string]bool{"example.com": true},
				PrivateKey:   key.Bytes(),
				MinClientVer: []byte{26, 3, 27},
				ShortIds:     map[[8]byte]bool{{}: true},
				DialContext:  (&net.Dialer{}).DialContext,
			})
			if err != nil {
				done <- err
				return
			}
			defer secured.Close()
			req, err := http.ReadRequest(bufio.NewReader(secured))
			if err == nil && req.Method != "CONNECT" {
				err = fmt.Errorf("unexpected method: %s", req.Method)
			}
			if err == nil {
				_, err = io.WriteString(secured, "HTTP/1.1 200 OK\r\n\r\nok")
			}
			done <- err
		}()
		proxy, err := NewHttp(HttpOption{
			Server: "127.0.0.1", Port: 443, TLS: true, SNI: "example.com",
			ALPN: []string{"http/1.1"}, ClientFingerprint: "chrome",
			RealityOpts: RealityOptions{PublicKey: pubKey},
		})
		if err != nil {
			t.Fatal(err)
		}
		conn, err := proxy.StreamConnContext(ctx, client, &C.Metadata{Host: "fixture.test", DstPort: 80})
		if err != nil {
			t.Fatalf("REALITY MinClientVer=[26,3,27] failed: %v", err)
		}
		var out [2]byte
		if _, err := io.ReadFull(conn, out[:]); err != nil || string(out[:]) != "ok" {
			t.Fatalf("response %q err %v", out, err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})

	startLegacyServer := func(t *testing.T, rejectMLKEM bool, handleSecured func(net.Conn)) (*net.TCPAddr, *atomic.Int32, *atomic.Int32, func()) {
		t.Helper()
		backend := httptest.NewTLSServer(nil)
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			backend.Close()
			t.Fatal(err)
		}
		var totalConns, mlkemConns atomic.Int32
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			for {
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				go func(c net.Conn) {
					defer c.Close()
					_ = c.SetDeadline(time.Now().Add(5 * time.Second))
					totalConns.Add(1)
					record, err := readTLSRecord(c)
					if err != nil {
						return
					}
					hasMLKEM := bytes.Contains(record, mlkemTag)
					if hasMLKEM {
						mlkemConns.Add(1)
					}
					replay := &openBoxPrefixConn{Conn: c, prefix: record}
					if rejectMLKEM && hasMLKEM {
						// Simulate legacy Xray (< 25.5.16) forwarding MLKEM ClientHello to the decoy TLS backend.
						decoy, err := (&net.Dialer{}).DialContext(ctx, "tcp", backend.Listener.Addr().String())
						if err != nil {
							return
						}
						defer decoy.Close()
						_ = c.SetDeadline(time.Now().Add(time.Second))
						_ = decoy.SetDeadline(time.Now().Add(time.Second))
						go func() {
							_, _ = io.Copy(decoy, replay)
							_ = decoy.Close()
						}()
						_, _ = io.Copy(c, decoy)
						return
					}
					secured, err := utls.RealityServer(ctx, replay, &utls.RealityConfig{
						Config:       utls.Config{NextProtos: []string{"h2", "http/1.1"}, SessionTicketsDisabled: true},
						Type:         "tcp",
						Dest:         backend.Listener.Addr().String(),
						ServerNames:  map[string]bool{"example.com": true},
						PrivateKey:   key.Bytes(),
						MinClientVer: []byte{26, 3, 27},
						ShortIds:     map[[8]byte]bool{{}: true},
						DialContext:  (&net.Dialer{}).DialContext,
					})
					if err != nil {
						return
					}
					defer secured.Close()
					handleSecured(secured)
				}(conn)
			}
		}()
		cleanup := func() {
			cancel()
			_ = listener.Close()
			backend.CloseClientConnections()
			backend.Close()
		}
		return listener.Addr().(*net.TCPAddr), &totalConns, &mlkemConns, cleanup
	}

	// 2. VLESS TCP auto MLKEM fallback and memory
	t.Run("VLESSAutoFallback", func(t *testing.T) {
		addr, totalConns, mlkemConns, cleanup := startLegacyServer(t, true, func(secured net.Conn) {
			buf := make([]byte, 64)
			if _, err := secured.Read(buf); err != nil {
				return
			}
			// VLESS response header (version=0, addons_len=0) + payload
			_, _ = secured.Write([]byte{0x00, 0x00, 'o', 'k'})
		})
		defer cleanup()

		proxy, err := NewVless(VlessOption{
			Server: addr.IP.String(), Port: addr.Port,
			UUID: "11111111-1111-1111-1111-111111111111", TLS: true,
			ServerName: "example.com", ClientFingerprint: "chrome",
			RealityOpts: RealityOptions{PublicKey: pubKey},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxy.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		for i := 0; i < 2; i++ {
			conn, err := proxy.DialContext(ctx, &C.Metadata{Host: "fixture.test", DstPort: 80})
			if err != nil {
				t.Fatalf("dial %d failed: %v", i, err)
			}
			if _, err := io.WriteString(conn, "hi"); err != nil {
				conn.Close()
				t.Fatalf("write %d failed: %v", i, err)
			}
			var resp [2]byte
			if _, err := io.ReadFull(conn, resp[:]); err != nil || string(resp[:]) != "ok" {
				conn.Close()
				t.Fatalf("read %d got %q err %v", i, resp, err)
			}
			_ = conn.Close()
		}
		if got := mlkemConns.Load(); got != 1 {
			t.Fatalf("expected 1 initial MLKEM attempt before remembering fallback, got %d", got)
		}
		if got := totalConns.Load(); got != 3 {
			t.Fatalf("expected 3 total server connections (1 failed MLKEM + 1 retry + 1 remembered), got %d", got)
		}
	})

	// 3. VLESS XHTTP auto MLKEM fallback
	t.Run("XHTTPAutoFallback", func(t *testing.T) {
		addr, totalConns, mlkemConns, cleanup := startLegacyServer(t, true, func(secured net.Conn) {
			req, err := http.ReadRequest(bufio.NewReader(secured))
			if err != nil {
				return
			}
			buf := make([]byte, 64)
			if _, err := req.Body.Read(buf); err != nil {
				return
			}
			_, _ = io.WriteString(secured, "HTTP/1.1 200 OK\r\nContent-Length: 4\r\n\r\n\x00\x00ok")
			_, _ = io.Copy(io.Discard, req.Body)
		})
		defer cleanup()

		proxy, err := NewVless(VlessOption{
			Server: addr.IP.String(), Port: addr.Port,
			UUID: "11111111-1111-1111-1111-111111111111", TLS: true,
			Network: "xhttp", ALPN: []string{"http/1.1"},
			ServerName: "example.com", ClientFingerprint: "chrome",
			XHTTPOpts:   XHTTPOptions{Path: "/xhttp", Mode: "stream-one"},
			RealityOpts: RealityOptions{PublicKey: pubKey},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxy.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn, err := proxy.DialContext(ctx, &C.Metadata{Host: "fixture.test", DstPort: 80})
		if err != nil {
			t.Fatalf("XHTTP dial failed: %v", err)
		}
		defer conn.Close()
		if _, err := io.WriteString(conn, "hi"); err != nil {
			t.Fatalf("XHTTP write failed: %v", err)
		}
		var resp [2]byte
		if _, err := io.ReadFull(conn, resp[:]); err != nil || string(resp[:]) != "ok" {
			t.Fatalf("XHTTP read got %q err %v", resp, err)
		}
		if got := mlkemConns.Load(); got != 1 {
			t.Fatalf("expected 1 MLKEM attempt before XHTTP fallback, got %d", got)
		}
		if got := totalConns.Load(); got != 2 {
			t.Fatalf("expected 2 total connections for XHTTP fallback, got %d", got)
		}
	})

	// 4. Explicit support-x25519mlkem768=false never sends MLKEM; explicit true does not silently downgrade.
	t.Run("ExplicitMLKEMOverride", func(t *testing.T) {
		addr, totalConns, mlkemConns, cleanup := startLegacyServer(t, true, func(secured net.Conn) {
			buf := make([]byte, 64)
			if _, err := secured.Read(buf); err != nil {
				return
			}
			_, _ = secured.Write([]byte{0x00, 0x00, 'o', 'k'})
		})
		defer cleanup()

		falseVal := false
		proxyFalse, err := NewVless(VlessOption{
			Server: addr.IP.String(), Port: addr.Port,
			UUID: "11111111-1111-1111-1111-111111111111", TLS: true,
			ServerName: "example.com", ClientFingerprint: "chrome",
			RealityOpts: RealityOptions{PublicKey: pubKey, SupportX25519MLKEM768: &falseVal},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxyFalse.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn, err := proxyFalse.DialContext(ctx, &C.Metadata{Host: "fixture.test", DstPort: 80})
		if err != nil {
			t.Fatalf("explicit false dial failed: %v", err)
		}
		_, _ = io.WriteString(conn, "hi")
		var resp [2]byte
		if _, err := io.ReadFull(conn, resp[:]); err != nil || string(resp[:]) != "ok" {
			t.Fatalf("explicit false read got %q err %v", resp, err)
		}
		_ = conn.Close()
		if mlkemConns.Load() != 0 || totalConns.Load() != 1 {
			t.Fatalf("explicit false sent mlkem=%d total=%d", mlkemConns.Load(), totalConns.Load())
		}

		trueVal := true
		proxyTrue, err := NewVless(VlessOption{
			Server: addr.IP.String(), Port: addr.Port,
			UUID: "11111111-1111-1111-1111-111111111111", TLS: true,
			ServerName: "example.com", ClientFingerprint: "chrome",
			RealityOpts: RealityOptions{PublicKey: pubKey, SupportX25519MLKEM768: &trueVal},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxyTrue.Close()
		if _, err := proxyTrue.DialContext(ctx, &C.Metadata{Host: "fixture.test", DstPort: 80}); err == nil {
			t.Fatal("explicit true should not silently downgrade against legacy server")
		}
		if mlkemConns.Load() != 1 || totalConns.Load() != 2 {
			t.Fatalf("explicit true expected 1 MLKEM attempt and no retry, got mlkem=%d total=%d", mlkemConns.Load(), totalConns.Load())
		}
	})
}

type openBoxH2StreamConn struct {
	r       io.ReadCloser
	w       io.Writer
	flusher stdhttp.Flusher
}

func (c *openBoxH2StreamConn) Read(p []byte) (int, error) { return c.r.Read(p) }
func (c *openBoxH2StreamConn) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.flusher.Flush()
	return n, err
}
func (c *openBoxH2StreamConn) Close() error                       { return c.r.Close() }
func (c *openBoxH2StreamConn) LocalAddr() net.Addr                { return &net.TCPAddr{} }
func (c *openBoxH2StreamConn) RemoteAddr() net.Addr               { return &net.TCPAddr{} }
func (c *openBoxH2StreamConn) SetDeadline(t time.Time) error      { return nil }
func (c *openBoxH2StreamConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *openBoxH2StreamConn) SetWriteDeadline(t time.Time) error { return nil }

func parseOpenBoxClientHelloRecord(record []byte) (alpnList []string, keyShareGroups []uint16, peerPub, peerPub2 []byte, extTypes []uint16, randomBytes, sid []byte, helloBody []byte, err error) {
	if len(record) < 45 || record[0] != 0x16 {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("unexpected TLS record header: len=%d type=%x", len(record), record[0])
	}
	hello := record[5:]
	if len(hello) < 42 || hello[0] != 0x01 {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("not a ClientHello message")
	}
	randomBytes = append([]byte(nil), hello[6:38]...)
	sidLen := int(hello[38])
	if sidLen != 32 || len(hello) < 39+sidLen+4 {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("unexpected session_id length: %d", sidLen)
	}
	sid = append([]byte(nil), hello[39:39+sidLen]...)
	pos := 39 + sidLen
	csLen := int(binary.BigEndian.Uint16(hello[pos : pos+2]))
	pos += 2 + csLen
	if pos >= len(hello) {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("truncated cipher suites")
	}
	compLen := int(hello[pos])
	pos += 1 + compLen
	if pos+2 > len(hello) {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("truncated extensions length")
	}
	extTotalLen := int(binary.BigEndian.Uint16(hello[pos : pos+2]))
	pos += 2
	if pos+extTotalLen > len(hello) {
		return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("truncated extensions")
	}
	extEnd := pos + extTotalLen
	for pos+4 <= extEnd {
		extType := binary.BigEndian.Uint16(hello[pos : pos+2])
		extLen := int(binary.BigEndian.Uint16(hello[pos+2 : pos+4]))
		if pos+4+extLen > extEnd {
			return nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("extension %d out of bounds", extType)
		}
		extData := hello[pos+4 : pos+4+extLen]
		pos += 4 + extLen
		extTypes = append(extTypes, extType)
		switch extType {
		case 16: // ALPN
			if len(extData) >= 2 {
				al := int(binary.BigEndian.Uint16(extData[0:2]))
				ap := 2
				for ap < 2+al && ap < len(extData) {
					pl := int(extData[ap])
					ap++
					if ap+pl > len(extData) {
						break
					}
					alpnList = append(alpnList, string(extData[ap:ap+pl]))
					ap += pl
				}
			}
		case 51: // key_share
			if len(extData) >= 2 {
				ksLen := int(binary.BigEndian.Uint16(extData[0:2]))
				kp := 2
				for kp+4 <= 2+ksLen && kp+4 <= len(extData) {
					g := binary.BigEndian.Uint16(extData[kp : kp+2])
					kl := int(binary.BigEndian.Uint16(extData[kp+2 : kp+4]))
					if kp+4+kl > len(extData) {
						break
					}
					kd := extData[kp+4 : kp+4+kl]
					kp += 4 + kl
					keyShareGroups = append(keyShareGroups, g)
					if g == uint16(utls.X25519MLKEM768) && kl == mlkem.EncapsulationKeySize768+32 {
						peerPub2 = append([]byte(nil), kd[mlkem.EncapsulationKeySize768:]...)
					}
					if g == uint16(utls.X25519) && kl == 32 && peerPub == nil {
						peerPub = append([]byte(nil), kd...)
					}
				}
			}
		}
	}
	return alpnList, keyShareGroups, peerPub, peerPub2, extTypes, randomBytes, sid, hello, nil
}

// TestOpenBoxRealityPreservesFingerprintALPN verifies that REALITY keeps the browser
// uTLS fingerprint's ALPN list (e.g. Chrome ["h2", "http/1.1"]) even for H2/XHTTP/gRPC
// transports, so http/1.1-only camouflage destinations (such as apple.com) do not reject
// the forwarded ClientHello with tls: no application protocol (#959).
func TestOpenBoxRealityPreservesFingerprintALPN(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubKeyB64 := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	shortIDHex := "93a1b224"
	var shortID [8]byte
	rawSID, _ := hex.DecodeString(shortIDHex)
	copy(shortID[:], rawSID)

	t.Run("ClientHelloPreservesChromeALPNAndMLKEM", func(t *testing.T) {
		fp, ok := tlsC.GetFingerprint("chrome")
		if !ok {
			t.Fatal("chrome fingerprint not found")
		}
		rcfg, err := (RealityOptions{PublicKey: pubKeyB64, ShortID: shortIDHex}).Parse()
		if err != nil {
			t.Fatal(err)
		}
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()

		recCh := make(chan []byte, 1)
		go func() {
			_ = c2.SetReadDeadline(time.Now().Add(2 * time.Second))
			rec, rerr := readTLSRecord(c2)
			if rerr == nil {
				recCh <- rec
			} else {
				recCh <- nil
			}
			_ = c2.Close()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = tlsC.GetRealityConn(ctx, c1, fp, "apple.com", rcfg)
		rec := <-recCh
		alpnList, groups, peerPub, peerPub2, _, randomBytes, sid, rawHello, perr := parseOpenBoxClientHelloRecord(rec)
		if perr != nil {
			t.Fatalf("parse ClientHello: %v", perr)
		}
		if !reflect.DeepEqual(alpnList, []string{"h2", "http/1.1"}) {
			t.Fatalf("expected Chrome ALPN [h2 http/1.1] preserved on REALITY, got %v", alpnList)
		}
		mlkemIdx, x25519Idx := -1, -1
		for idx, g := range groups {
			if g == uint16(utls.X25519MLKEM768) && mlkemIdx == -1 {
				mlkemIdx = idx
			}
			if g == uint16(utls.X25519) && x25519Idx == -1 {
				x25519Idx = idx
			}
		}
		if mlkemIdx < 0 || x25519Idx < 0 || mlkemIdx > x25519Idx {
			t.Fatalf("expected X25519MLKEM768 before X25519 in key shares, got %x", groups)
		}
		usedPub := peerPub
		if usedPub == nil {
			usedPub = peerPub2
		}
		pk, err := ecdh.X25519().NewPublicKey(usedPub)
		if err != nil {
			t.Fatal(err)
		}
		shared, err := key.ECDH(pk)
		if err != nil {
			t.Fatal(err)
		}
		authKey := make([]byte, 32)
		_, _ = hkdf.New(sha256.New, shared, randomBytes[:20], []byte("REALITY")).Read(authKey)
		blk, _ := aes.NewCipher(authKey)
		gcm, _ := cipher.NewGCM(blk)
		aad := append([]byte(nil), rawHello...)
		for i := 39; i < 71; i++ {
			aad[i] = 0
		}
		pt, err := gcm.Open(nil, randomBytes[20:], sid, aad)
		if err != nil || len(pt) != 16 {
			t.Fatalf("REALITY AEAD auth failed: err=%v len=%d", err, len(pt))
		}
		if pt[0] != 26 || pt[1] != 9 || pt[2] != 30 {
			t.Fatalf("unexpected REALITY client version: %v", pt[:3])
		}
	})

	// http/1.1-only TLS camouflage backend: mimics destinations (e.g. apple.com) that
	// fail with tls: no application protocol when a client advertises only ["h2"].
	backend := httptest.NewUnstartedServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusOK)
	}))
	backend.TLS = &stdtls.Config{NextProtos: []string{"http/1.1"}}
	backend.StartTLS()
	defer backend.Close()

	uidStr := "d1e00000-0000-4000-8000-000000000001"
	uid := uuid.Must(uuid.FromString(uidStr))

	t.Run("XHTTP_Encryption_Vision_Http11OnlyDest", func(t *testing.T) {
		encX25519, _ := ecdh.X25519().GenerateKey(rand.Reader)
		encMLKEM, _ := mlkem.GenerateKey768()
		clientEnc := fmt.Sprintf("mlkem768x25519plus.native.0rtt.%s.%s",
			base64.RawURLEncoding.EncodeToString(encMLKEM.EncapsulationKey().Bytes()),
			base64.RawURLEncoding.EncodeToString(encX25519.PublicKey().Bytes()),
		)
		serverDec := fmt.Sprintf("mlkem768x25519plus.native.600s.%s.%s",
			base64.RawURLEncoding.EncodeToString(encMLKEM.Bytes()),
			base64.RawURLEncoding.EncodeToString(encX25519.Bytes()),
		)
		srvEnc, err := encryption.NewServer(serverDec)
		if err != nil {
			t.Fatal(err)
		}

		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		addr := ln.Addr().(*net.TCPAddr)

		serverDone := make(chan error, 1)
		go func() {
			rawConn, err := ln.Accept()
			if err != nil {
				serverDone <- err
				return
			}
			defer rawConn.Close()
			_ = rawConn.SetDeadline(time.Now().Add(5 * time.Second))
			secured, err := utls.RealityServer(context.Background(), rawConn, &utls.RealityConfig{
				Config:       utls.Config{NextProtos: []string{"h2", "http/1.1"}, SessionTicketsDisabled: true},
				Type:         "tcp",
				Dest:         backend.Listener.Addr().String(),
				ServerNames:  map[string]bool{"example.com": true},
				PrivateKey:   key.Bytes(),
				MinClientVer: []byte{26, 3, 27},
				ShortIds:     map[[8]byte]bool{shortID: true},
				DialContext:  (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
			})
			if err != nil {
				serverDone <- fmt.Errorf("RealityServer: %w", err)
				return
			}
			defer secured.Close()

			h2s := &http2.Server{}
			h2s.ServeConn(secured, &http2.ServeConnOpts{
				Handler: stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
					if r.URL.Path != "/d1e00000h/" {
						serverDone <- fmt.Errorf("unexpected path: %q", r.URL.Path)
						w.WriteHeader(stdhttp.StatusNotFound)
						return
					}
					w.Header().Set("Content-Type", "application/grpc")
					w.WriteHeader(stdhttp.StatusOK)
					w.(stdhttp.Flusher).Flush()
					rc := &openBoxH2StreamConn{r: r.Body, w: w, flusher: w.(stdhttp.Flusher)}
					encConn, herr := srvEnc.Handshake(rc, nil)
					if herr != nil {
						serverDone <- fmt.Errorf("srvEnc.Handshake: %w", herr)
						return
					}
					var hdr [18]byte
					if _, err := io.ReadFull(encConn, hdr[:]); err != nil {
						serverDone <- err
						return
					}
					if addonsLen := int(hdr[17]); addonsLen > 0 {
						if _, err := io.CopyN(io.Discard, encConn, int64(addonsLen)); err != nil {
							serverDone <- err
							return
						}
					}
					var tail [4]byte
					if _, err := io.ReadFull(encConn, tail[:]); err != nil {
						serverDone <- err
						return
					}
					switch tail[3] {
					case 1:
						_, _ = io.CopyN(io.Discard, encConn, 4)
					case 2:
						var dlen [1]byte
						_, _ = io.ReadFull(encConn, dlen[:])
						_, _ = io.CopyN(io.Discard, encConn, int64(dlen[0]))
					case 3:
						_, _ = io.CopyN(io.Discard, encConn, 16)
					}
					vc, verr := vision.NewConn(encConn, encConn, uid)
					if verr != nil {
						serverDone <- verr
						return
					}
					req, rerr := stdhttp.ReadRequest(bufio.NewReader(vc))
					if rerr != nil {
						serverDone <- rerr
						return
					}
					if req.URL.Path != "/generate_204" {
						serverDone <- fmt.Errorf("unexpected proxied path: %q", req.URL.Path)
						return
					}
					_, _ = encConn.Write([]byte{0x00, 0x00})
					_, err = io.WriteString(vc, "HTTP/1.1 204 No Content\r\nContent-Length: 0\r\n\r\n")
					serverDone <- err
					time.Sleep(100 * time.Millisecond)
				}),
			})
		}()

		proxy, err := NewVless(VlessOption{
			Server:            addr.IP.String(),
			Port:              addr.Port,
			UUID:              uidStr,
			Flow:              "xtls-rprx-vision",
			Encryption:        clientEnc,
			TLS:               true,
			Network:           "xhttp",
			ServerName:        "example.com",
			ClientFingerprint: "chrome",
			XHTTPOpts:         XHTTPOptions{Path: "d1e00000h", Mode: "auto"},
			RealityOpts:       RealityOptions{PublicKey: pubKeyB64, ShortID: shortIDHex},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxy.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn, err := proxy.DialContext(ctx, &C.Metadata{Host: "www.gstatic.com", DstPort: 80})
		if err != nil {
			t.Fatalf("XHTTP REALITY dial failed: %v", err)
		}
		defer conn.Close()
		if _, err := io.WriteString(conn, "GET /generate_204 HTTP/1.1\r\nHost: www.gstatic.com\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		resp, err := stdhttp.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatalf("XHTTP ReadResponse failed: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != 204 {
			t.Fatalf("expected HTTP 204, got %d", resp.StatusCode)
		}
		if err := <-serverDone; err != nil {
			t.Fatalf("server error: %v", err)
		}
	})

	t.Run("gRPC_Http11OnlyDest", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		addr := ln.Addr().(*net.TCPAddr)

		serverDone := make(chan error, 1)
		go func() {
			rawConn, err := ln.Accept()
			if err != nil {
				serverDone <- err
				return
			}
			defer rawConn.Close()
			_ = rawConn.SetDeadline(time.Now().Add(5 * time.Second))
			secured, err := utls.RealityServer(context.Background(), rawConn, &utls.RealityConfig{
				Config:       utls.Config{NextProtos: []string{"h2", "http/1.1"}, SessionTicketsDisabled: true},
				Type:         "tcp",
				Dest:         backend.Listener.Addr().String(),
				ServerNames:  map[string]bool{"example.com": true},
				PrivateKey:   key.Bytes(),
				MinClientVer: []byte{26, 3, 27},
				ShortIds:     map[[8]byte]bool{shortID: true},
				DialContext:  (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
			})
			if err != nil {
				serverDone <- fmt.Errorf("RealityServer: %w", err)
				return
			}
			defer secured.Close()

			h2s := &http2.Server{}
			h2s.ServeConn(secured, &http2.ServeConnOpts{
				Handler: stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
					if !strings.HasSuffix(r.URL.Path, "/Tun") {
						serverDone <- fmt.Errorf("unexpected gRPC path: %q", r.URL.Path)
						w.WriteHeader(stdhttp.StatusNotFound)
						return
					}
					w.Header().Set("Content-Type", "application/grpc")
					w.WriteHeader(stdhttp.StatusOK)
					w.(stdhttp.Flusher).Flush()
					serverDone <- nil
					_, _ = io.Copy(io.Discard, r.Body)
				}),
			})
		}()

		proxy, err := NewVless(VlessOption{
			Server:            addr.IP.String(),
			Port:              addr.Port,
			UUID:              uidStr,
			TLS:               true,
			Network:           "grpc",
			ServerName:        "example.com",
			ClientFingerprint: "chrome",
			GrpcOpts:          GrpcOptions{GrpcServiceName: "GunService"},
			RealityOpts:       RealityOptions{PublicKey: pubKeyB64, ShortID: shortIDHex},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxy.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn, err := proxy.DialContext(ctx, &C.Metadata{Host: "www.gstatic.com", DstPort: 80})
		if err != nil {
			t.Fatalf("gRPC REALITY dial failed: %v", err)
		}
		defer conn.Close()
		if _, err := io.WriteString(conn, "ping"); err != nil {
			t.Fatalf("gRPC write failed: %v", err)
		}
		if err := <-serverDone; err != nil {
			t.Fatalf("gRPC server error: %v", err)
		}
	})
}

// TestOpenBoxECHNonECHFingerprintFallback ensures uTLS fingerprints that lack a
// GREASE ECH extension slot (safari/ios/edge/randomized) automatically fall back
// to an ECH-capable Chrome fingerprint when ECH is enabled, preventing
// "tls: malformed outer client hello" on both direct TLS and WebSocket handshakes (#966).
func TestOpenBoxECHNonECHFingerprintFallback(t *testing.T) {
	echB64, _, err := ech.GenECHConfig("cloudflare-ech.com")
	if err != nil {
		t.Fatal(err)
	}
	echBytes, err := base64.StdEncoding.DecodeString(echB64)
	if err != nil {
		t.Fatal(err)
	}
	newECHCfg := func() *ech.Config {
		return &ech.Config{
			GetEncryptedClientHelloConfigList: func(ctx context.Context, serverName string) ([]byte, error) {
				return echBytes, nil
			},
		}
	}

	assertClientHelloHasECH := func(t *testing.T, record []byte) {
		t.Helper()
		_, _, _, _, extTypes, _, _, _, perr := parseOpenBoxClientHelloRecord(record)
		if perr != nil {
			t.Fatalf("invalid ClientHello record: %v", perr)
		}
		for _, ext := range extTypes {
			if ext == 0xfe0d {
				return
			}
		}
		t.Fatalf("ClientHello missing ECH extension 0xfe0d, got extensions %v", extTypes)
	}

	for _, fp := range []string{"safari", "ios", "edge", "randomized", "chrome", "firefox"} {
		t.Run("StreamTLSConn/"+fp, func(t *testing.T) {
			c1, c2 := net.Pipe()
			defer c1.Close()
			defer c2.Close()

			recCh := make(chan []byte, 1)
			go func() {
				_ = c2.SetReadDeadline(time.Now().Add(2 * time.Second))
				rec, _ := readTLSRecord(c2)
				recCh <- rec
				_ = c2.Close()
			}()

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, dialErr := vmess.StreamTLSConn(ctx, c1, &vmess.TLSConfig{
				Host:              "cloudflare-ech.com",
				SkipCertVerify:    true,
				ClientFingerprint: fp,
				NextProtos:        []string{"h2"},
				ECH:               newECHCfg(),
			})
			if dialErr != nil && strings.Contains(dialErr.Error(), "malformed outer client hello") {
				t.Fatalf("fp=%s failed with malformed outer client hello: %v", fp, dialErr)
			}
			rec := <-recCh
			assertClientHelloHasECH(t, rec)
		})

		t.Run("WebSocket/"+fp, func(t *testing.T) {
			c1, c2 := net.Pipe()
			defer c1.Close()
			defer c2.Close()

			recCh := make(chan []byte, 1)
			go func() {
				_ = c2.SetReadDeadline(time.Now().Add(2 * time.Second))
				rec, _ := readTLSRecord(c2)
				recCh <- rec
				_ = c2.Close()
			}()

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, dialErr := vmess.StreamWebsocketConn(ctx, c1, &vmess.WebsocketConfig{
				Host:              "cloudflare-ech.com",
				Path:              "/ws",
				TLS:               true,
				TLSConfig:         &tls.Config{ServerName: "cloudflare-ech.com", InsecureSkipVerify: true, NextProtos: []string{"http/1.1"}},
				ECHConfig:         newECHCfg(),
				ClientFingerprint: fp,
			})
			if dialErr != nil && strings.Contains(dialErr.Error(), "malformed outer client hello") {
				t.Fatalf("ws fp=%s failed with malformed outer client hello: %v", fp, dialErr)
			}
			rec := <-recCh
			assertClientHelloHasECH(t, rec)
		})
	}
}
