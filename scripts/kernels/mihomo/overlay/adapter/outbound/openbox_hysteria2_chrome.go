package outbound

import (
	"context"
	stdtls "crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"strconv"
	"time"

	C "github.com/metacubex/mihomo/constant"
	metahysteria "github.com/metacubex/sing-quic/hysteria2"
	mtls "github.com/metacubex/tls"
	hysteria "github.com/sagernet/sing-quic/hysteria2"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	STLS "github.com/sagernet/sing/common/tls"
)

type openBoxChromeHysteriaClient struct {
	*hysteria.Client
}

func (c *openBoxChromeHysteriaClient) DialConn(ctx context.Context, host string, port uint16) (net.Conn, error) {
	return c.Client.DialConn(ctx, M.ParseSocksaddrHostPort(host, port))
}

type openBoxHysteriaClient interface {
	DialConn(context.Context, string, uint16) (net.Conn, error)
	ListenPacket(context.Context) (net.PacketConn, error)
	CloseWithError(error) error
}

type openBoxNativeHysteriaClient struct {
	*metahysteria.Client
}

type openBoxHysteriaDialer struct{ C.Dialer }

func (d openBoxHysteriaDialer) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	return d.Dialer.DialContext(ctx, network, destination.String())
}

func (d openBoxHysteriaDialer) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return d.Dialer.ListenPacket(ctx, "udp", "", destination.AddrPort())
}

type openBoxHysteriaTLS struct {
	config  *stdtls.Config
	timeout time.Duration
}

func (c *openBoxHysteriaTLS) ServerName() string                  { return c.config.ServerName }
func (c *openBoxHysteriaTLS) SetServerName(s string)              { c.config.ServerName = s }
func (c *openBoxHysteriaTLS) NextProtos() []string                { return c.config.NextProtos }
func (c *openBoxHysteriaTLS) SetNextProtos(p []string)            { c.config.NextProtos = p }
func (c *openBoxHysteriaTLS) HandshakeTimeout() time.Duration     { return c.timeout }
func (c *openBoxHysteriaTLS) SetHandshakeTimeout(d time.Duration) { c.timeout = d }
func (c *openBoxHysteriaTLS) STDConfig() (*stdtls.Config, error)  { return c.config, nil }
func (c *openBoxHysteriaTLS) Client(conn net.Conn) (STLS.Conn, error) {
	return stdtls.Client(conn, c.config), nil
}
func (c *openBoxHysteriaTLS) Clone() STLS.Config {
	return &openBoxHysteriaTLS{config: c.config.Clone(), timeout: c.timeout}
}

func newOpenBoxChromeHysteriaClient(option Hysteria2Option, client metahysteria.ClientOptions, dialer C.Dialer) (*openBoxChromeHysteriaClient, error) {
	if option.RealmOpts.Enable || option.ECHOpts.Enable || option.Certificate != "" || option.PrivateKey != "" {
		return nil, errors.New("Open-Box Hysteria2 Chrome handshake does not support Realm, ECH or client key pairs")
	}
	base := client.TLSConfig
	tlsConfig := &stdtls.Config{
		ServerName:         base.ServerName,
		RootCAs:            base.RootCAs,
		InsecureSkipVerify: base.InsecureSkipVerify,
		Time:               base.Time,
		MinVersion:         stdtls.VersionTLS13,
		NextProtos:         base.NextProtos,
	}
	if base.VerifyConnection != nil {
		// Chrome's uTLS path consumes VerifyPeerCertificate. Reconstruct only
		// the state our CA and pin verifiers use; resumption is disabled there.
		tlsConfig.VerifyPeerCertificate = func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
			peer := make([]*x509.Certificate, 0, len(rawCerts))
			for _, der := range rawCerts {
				cert, err := x509.ParseCertificate(der)
				if err != nil {
					return err
				}
				peer = append(peer, cert)
			}
			return base.VerifyConnection(mtls.ConnectionState{PeerCertificates: peer, VerifiedChains: verifiedChains, ServerName: base.ServerName})
		}
	}
	ports := make([]string, 0, len(client.ServerPorts))
	for _, port := range client.ServerPorts {
		value := strconv.FormatUint(uint64(port), 10)
		ports = append(ports, value+":"+value)
	}
	if len(ports) > 0 && client.HopInterval < 5*time.Second {
		return nil, errors.New("Hysteria2 Chrome handshakes require a hop interval of at least 5 seconds")
	}
	hysteriaClient, err := hysteria.NewClient(hysteria.ClientOptions{
		Context:            client.Context,
		Logger:             logger.NOP(),
		ServerAddress:      M.ParseSocksaddr(client.ServerAddress.String()),
		Dialer:             openBoxHysteriaDialer{Dialer: dialer},
		ServerPorts:        ports,
		HopInterval:        client.HopInterval,
		HopIntervalMax:     client.HopIntervalMax,
		SendBPS:            client.SendBPS,
		ReceiveBPS:         client.ReceiveBPS,
		SalamanderPassword: client.SalamanderPassword,
		GeckoPassword:      client.GeckoPassword,
		GeckoMinPacketSize: client.GeckoMinPacketSize,
		GeckoMaxPacketSize: client.GeckoMaxPacketSize,
		Password:           client.Password,
		TLSConfig:          &openBoxHysteriaTLS{config: tlsConfig, timeout: client.HandshakeTimeout},
		UDPDisabled:        client.UDPDisabled,
		BBRProfile:         option.BBRProfile,
		ChromeParrot:       true,
	})
	if err != nil {
		return nil, err
	}
	return &openBoxChromeHysteriaClient{Client: hysteriaClient}, nil
}
