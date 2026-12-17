package sip003

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	M "github.com/sagernet/sing/common/metadata"
)

type openBoxSIP003Dialer struct {
	addr string
}

func (d *openBoxSIP003Dialer) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp", d.addr)
}

func (d *openBoxSIP003Dialer) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return nil, errors.New("unsupported")
}

func openBoxGenerateSelfSignedCert(t *testing.T, cn string) (tls.Certificate, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: cn},
		DNSNames:              []string{cn},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}, base64.StdEncoding.EncodeToString(der)
}

func TestOpenBoxSIP003V2RayPluginUnpinnedTLSDefaultInsecure(t *testing.T) {
	serverCert, _ := openBoxGenerateSelfSignedCert(t, "selfsigned.example.test")
	_, wrongCABase64 := openBoxGenerateSelfSignedCert(t, "other-ca.example.test")

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Sec-WebSocket-Key")
		if key == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		conn, rw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(sum[:])
		_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
		_ = rw.Flush()
		_, _ = io.Copy(conn, rw)
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{serverCert}}
	srv.StartTLS()
	defer srv.Close()

	host, portStr, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatal(err)
	}
	dest := M.ParseSocksaddrHostPort(host, uint16(port))
	dialer := &openBoxSIP003Dialer{addr: srv.Listener.Addr().String()}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	unpinned, err := CreatePlugin(ctx, "v2ray-plugin", "tls;host=selfsigned.example.test;mux=0", nil, dialer, dest)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := unpinned.DialContext(ctx)
	if err != nil {
		t.Fatalf("expected unpinned v2ray-plugin TLS to skip cert verification, got %v", err)
	}
	_ = conn.Close()

	pinnedWrong, err := CreatePlugin(ctx, "v2ray-plugin", "tls;host=selfsigned.example.test;mux=0;certRaw="+wrongCABase64, nil, dialer, dest)
	if err != nil {
		t.Fatal(err)
	}
	if badConn, err := pinnedWrong.DialContext(ctx); err == nil {
		_ = badConn.Close()
		t.Fatal("expected v2ray-plugin with mismatched certRaw to reject self-signed server certificate")
	}
}
