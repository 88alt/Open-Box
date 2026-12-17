//go:build with_utls

package tls

import (
	"context"
	"crypto/sha256"
	stdtls "crypto/tls"
	"net"
	"testing"
	"time"

	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/logger"
)

func TestOpenBoxCertificatePinHandshake(t *testing.T) {
	keyPEM, certPEM, err := GenerateCertificate(nil, nil, time.Now, "self-signed.example", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	cert, err := stdtls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	good := sha256.Sum256(cert.Certificate[0])
	bad := sha256.Sum256([]byte("different certificate"))
	for _, utls := range []bool{false, true} {
		for _, tc := range []struct {
			name                          string
			pins                          [][]byte
			insecure, disableSNI, success bool
		}{
			{"correct", [][]byte{good[:]}, false, false, true},
			{"wrong", [][]byte{bad[:]}, false, false, false},
			{"wrong-insecure", [][]byte{bad[:]}, true, false, false},
			{"no-pin", nil, false, false, false},
			{"rotation", [][]byte{bad[:], good[:]}, false, false, true},
			{"no-sni", [][]byte{good[:]}, false, true, true},
		} {
			if utls && tc.disableSNI {
				continue
			} // upstream uTLS does not support disable_sni.
			t.Run(tc.name+map[bool]string{false: "/go", true: "/utls"}[utls], func(t *testing.T) {
				listener, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer listener.Close()
				done := make(chan struct{})
				go func() {
					defer close(done)
					conn, err := listener.Accept()
					if err != nil {
						return
					}
					defer conn.Close()
					conn.SetDeadline(time.Now().Add(3 * time.Second))
					stdtls.Server(conn, &stdtls.Config{Certificates: []stdtls.Certificate{cert}}).Handshake()
				}()
				opts := option.OutboundTLSOptions{Enabled: true, ServerName: "wrong-name.example", Insecure: tc.insecure, DisableSNI: tc.disableSNI, CertificateSHA256: tc.pins}
				if utls {
					opts.UTLS = &option.OutboundUTLSOptions{Enabled: true, Fingerprint: "chrome"}
				}
				config, err := NewClientWithOptions(ClientOptions{Context: context.Background(), Logger: logger.NOP(), Options: opts})
				if err != nil {
					t.Fatal(err)
				}
				conn, err := net.DialTimeout("tcp", listener.Addr().String(), 3*time.Second)
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				tlsConn, err := ClientHandshake(ctx, conn, config)
				if tlsConn != nil {
					tlsConn.Close()
				}
				if (err == nil) != tc.success {
					t.Fatalf("success=%v, error=%v", tc.success, err)
				}
				<-done
			})
		}
	}
	if VerifyPinnedCertificate([][]byte{good[:]}, nil, nil) == nil {
		t.Fatal("empty certificate chain accepted")
	}
	if VerifyPinnedCertificate([][]byte{bad[:]}, nil, cert.Certificate) == nil {
		t.Fatal("wrong certificate accepted")
	}
}
