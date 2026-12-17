package outbound

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/ca"
	C "github.com/metacubex/mihomo/constant"
	metahysteria "github.com/metacubex/sing-quic/hysteria2"
	"github.com/metacubex/sing/common/buf"
	"github.com/metacubex/sing/common/logger"
	M "github.com/metacubex/sing/common/metadata"
	N "github.com/metacubex/sing/common/network"
	"github.com/metacubex/tls"
)

type openBoxHysteriaEcho struct{}

func (openBoxHysteriaEcho) NewConnection(ctx context.Context, conn net.Conn, metadata M.Metadata) error {
	defer conn.Close()
	_, err := io.Copy(conn, conn)
	return err
}

func (openBoxHysteriaEcho) NewPacketConnection(ctx context.Context, conn N.PacketConn, metadata M.Metadata) error {
	defer conn.Close()
	for {
		packet := buf.NewPacket()
		destination, err := conn.ReadPacket(packet)
		if err != nil {
			packet.Release()
			return err
		}
		if err := conn.WritePacket(packet, destination); err != nil {
			return err
		}
	}
}

func TestOpenBoxHysteriaChromeTransportAndPins(t *testing.T) {
	const obfsPassword = "obfs-fixture"
	fixture := httptest.NewTLSServer(nil)
	cert := fixture.TLS.Certificates[0]
	fixture.Close()
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	service, err := metahysteria.NewService[int](metahysteria.ServiceOptions{
		Context: context.Background(), Logger: logger.NOP(), UDPTimeout: 5 * time.Second, UdpMTU: 1197,
		SalamanderPassword: obfsPassword,
		TLSConfig:          &tls.Config{NextProtos: []string{"h3"}, Certificates: []tls.Certificate{{Certificate: cert.Certificate, PrivateKey: cert.PrivateKey}}},
		Handler:            openBoxHysteriaEcho{},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	service.UpdateUsers([]int{1}, []string{"password"})
	if err := service.Start(udp); err != nil {
		t.Fatal(err)
	}

	for _, mode := range []bool{false, true} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			for _, good := range []bool{false, true} {
				t.Run(fmt.Sprint(good), func(t *testing.T) {
					pin := sha256.Sum256(cert.Certificate[0])
					if !good {
						pin[0] ^= 1
					}
					pins, err := ca.NewOpenBoxCertificatePins([][]byte{pin[:]}, nil)
					if err != nil {
						t.Fatal(err)
					}
					proxy, err := NewHysteria2(Hysteria2Option{
						BasicOption: BasicOption{CertificatePins: pins}, OpenBoxChromeParrot: mode,
						Server: "127.0.0.1", Port: udp.LocalAddr().(*net.UDPAddr).Port, Password: "password",
						Obfs: "salamander", ObfsPassword: obfsPassword,
					})
					if err != nil {
						t.Fatal(err)
					}
					defer proxy.Close()
					ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					defer cancel()
					meta := &C.Metadata{NetWork: C.TCP, Host: "fixture.test", DstPort: 443}
					stream, err := proxy.DialContext(ctx, meta)
					if !good {
						if err == nil {
							stream.Close()
							t.Fatal("mismatched pin was accepted")
						}
						return
					}
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()
					if err := stream.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
						t.Fatal(err)
					}
					if _, err := io.WriteString(stream, "ping"); err != nil {
						t.Fatal(err)
					}
					var response [4]byte
					if _, err = io.ReadFull(stream, response[:]); err != nil || string(response[:]) != "ping" {
						t.Fatalf("Hysteria2 stream = %q, err %v", response, err)
					}
					meta = &C.Metadata{NetWork: C.UDP, DstPort: 443}
					if err := meta.SetRemoteAddress("192.0.2.10:443"); err != nil {
						t.Fatal(err)
					}
					packet, err := proxy.ListenPacketContext(ctx, meta)
					if err != nil {
						t.Fatal(err)
					}
					defer packet.Close()
					if err := packet.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
						t.Fatal(err)
					}
					if _, err = packet.WriteTo([]byte("pong"), meta.UDPAddr()); err != nil {
						t.Fatal(err)
					}
					if n, _, err := packet.ReadFrom(response[:]); err != nil || n != 4 || string(response[:]) != "pong" {
						t.Fatalf("Hysteria2 packet = %q, err %v", response, err)
					}
				})
			}
		})
	}
	t.Run("Chrome hopping", func(t *testing.T) {
		// Hysteria2 validates the mandatory 5s lower bound while maintaining
		// independent lifetimes for callers and the underlying hopping socket.
		port := udp.LocalAddr().(*net.UDPAddr).Port
		pin := sha256.Sum256(cert.Certificate[0])
		pins, err := ca.NewOpenBoxCertificatePins([][]byte{pin[:]}, nil)
		if err != nil {
			t.Fatal(err)
		}
		proxy, err := NewHysteria2(Hysteria2Option{
			BasicOption: BasicOption{CertificatePins: pins}, OpenBoxChromeParrot: true,
			Server: "127.0.0.1", Port: port, Ports: strconv.Itoa(port), OpenBoxHopInterval: "5s", Password: "password",
			Obfs: "salamander", ObfsPassword: obfsPassword,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer proxy.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		stream, err := proxy.DialContext(ctx, &C.Metadata{NetWork: C.TCP, Host: "fixture.test", DstPort: 443})
		if err != nil {
			t.Fatal(err)
		}
		defer stream.Close()
		if err := stream.SetDeadline(time.Now().Add(9 * time.Second)); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			if _, err := io.WriteString(stream, "ping"); err != nil {
				t.Fatal(err)
			}
			var response [4]byte
			if _, err := io.ReadFull(stream, response[:]); err != nil || string(response[:]) != "ping" {
				t.Fatalf("Hysteria2 hopping stream %d = %q, err %v", i, response, err)
			}
			if i == 0 {
				time.Sleep(5500 * time.Millisecond)
			}
		}
	})
}
