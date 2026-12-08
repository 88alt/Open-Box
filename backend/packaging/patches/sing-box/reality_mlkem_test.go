//go:build with_utls

package tls

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sagernet/sing-box/option"
	aTLS "github.com/sagernet/sing/common/tls"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"

	utls "github.com/metacubex/utls"
)

// Open-Box tcp18(reality-mlkem.patch,GitHub #427 #416):REALITY 客户端发出的 ClientHello 不再删掉 X25519MLKEM768,
// key share 的分组和同一指纹的 uTLS 原样一致;chrome 指纹必须带 X25519MLKEM768(Xray 26.9.8 起的服务端要求它)。
// 认证密钥取 Ecdhe / MlkemEcdhe 那半要真的服务端才验得到,见 README 里对 Xray 新老服务端的实测

const openBoxX25519MLKEM768 = 0x11ec

func openBoxKeyShareGroups(t *testing.T, hello []byte) []uint16 {
	t.Helper()
	// 握手头 4 字节 + 版本 2 + random 32
	p := 4 + 2 + 32
	skip := func(lenBytes int) {
		n := 0
		for i := 0; i < lenBytes; i++ {
			n = n<<8 | int(hello[p+i])
		}
		p += lenBytes + n
	}
	skip(1) // session id
	skip(2) // cipher suites
	skip(1) // compression methods
	end := p + 2 + int(binary.BigEndian.Uint16(hello[p:]))
	p += 2
	for p+4 <= end {
		extType := binary.BigEndian.Uint16(hello[p:])
		extLen := int(binary.BigEndian.Uint16(hello[p+2:]))
		data := hello[p+4 : p+4+extLen]
		p += 4 + extLen
		if extType != 0x0033 {
			continue
		}
		var groups []uint16
		for q := 2; q+4 <= len(data); {
			group := binary.BigEndian.Uint16(data[q:])
			q += 4 + int(binary.BigEndian.Uint16(data[q+2:]))
			if group&0x0f0f != 0x0a0a { // GREASE 每次随机,不比
				groups = append(groups, group)
			}
		}
		return groups
	}
	t.Fatal("no key_share extension")
	return nil
}

func openBoxRealityConfig(t *testing.T, fingerprint string) *RealityClientConfig {
	t.Helper()
	publicKey := make([]byte, 32)
	publicKey[0] = 9
	config, err := NewRealityClient(context.Background(), logger.NOP(), "www.apple.com:443", option.OutboundTLSOptions{
		Enabled:    true,
		ServerName: "www.apple.com",
		UTLS:       &option.OutboundUTLSOptions{Enabled: true, Fingerprint: fingerprint},
		Reality:    &option.OutboundRealityOptions{Enabled: true, PublicKey: base64.RawURLEncoding.EncodeToString(publicKey), ShortID: "0123abcd"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return config.(*RealityClientConfig)
}

// REALITY 客户端写到连接上的第一条 TLS 记录(ClientHello),读完就断开,握手自然失败
func openBoxRealityHello(t *testing.T, fingerprint string) []byte {
	t.Helper()
	return openBoxCaptureHello(t, openBoxRealityConfig(t, fingerprint))
}

func openBoxCaptureHello(t *testing.T, config *RealityClientConfig) []byte {
	t.Helper()
	client, server := net.Pipe()
	defer server.Close()
	go func() {
		_, _ = config.ClientHandshake(context.Background(), client)
		client.Close()
	}()
	_ = server.SetReadDeadline(time.Now().Add(5 * time.Second))
	header := make([]byte, 5)
	if _, err := io.ReadFull(server, header); err != nil {
		t.Fatal(err)
	}
	record := make([]byte, binary.BigEndian.Uint16(header[3:]))
	if _, err := io.ReadFull(server, record); err != nil {
		t.Fatal(err)
	}
	return record
}

func TestOpenBoxRealityKeepsMLKEM(t *testing.T) {
	for _, fingerprint := range []string{"chrome", "firefox", "edge", "safari", "ios"} {
		t.Run(fingerprint, func(t *testing.T) {
			id, err := uTLSClientHelloID(fingerprint)
			if err != nil {
				t.Fatal(err)
			}
			reference := utls.UClient(nil, &utls.Config{ServerName: "www.apple.com"}, id)
			if err := reference.BuildHandshakeState(); err != nil {
				t.Fatal(err)
			}
			want := openBoxKeyShareGroups(t, reference.HandshakeState.Hello.Raw)
			got := openBoxKeyShareGroups(t, openBoxRealityHello(t, fingerprint))
			if !slices.Equal(got, want) {
				t.Fatalf("key share groups %x, uTLS %s sends %x", got, fingerprint, want)
			}
			if fingerprint == "chrome" && !slices.Contains(got, openBoxX25519MLKEM768) {
				t.Fatalf("chrome key shares %x lack X25519MLKEM768", got)
			}
		})
	}
}

// Open-Box tcp23(GitHub #527 #555):老 REALITY 服务端(Xray 25.5.16 之前)碰上支持 X25519MLKEM768 的伪装站会校验失败。
// 按出站记住哪种能用:失败后换成不带 MLKEM 的 ClientHello(还留着 X25519),再失败换回去;指纹本来没有 MLKEM 的不换
func TestOpenBoxRealityMLKEMFallback(t *testing.T) {
	const x25519 = 0x001d
	config := openBoxRealityConfig(t, "chrome")
	if got := openBoxKeyShareGroups(t, openBoxCaptureHello(t, config)); !slices.Contains(got, openBoxX25519MLKEM768) {
		t.Fatalf("default chrome key shares %x lack X25519MLKEM768", got)
	}
	// 带着 MLKEM 校验失败:换成不带,值得马上再拨
	if !config.switchMLKEM(context.Background(), false, true) {
		t.Fatal("failure with MLKEM should ask for a retry without it")
	}
	// 同一种方式的另一条连接也失败了:不再来回换,但它也该按新的方式重试
	if !config.switchMLKEM(context.Background(), false, true) || !config.withoutMLKEM.Load() {
		t.Fatal("concurrent failure flipped the state back")
	}
	got := openBoxKeyShareGroups(t, openBoxCaptureHello(t, config))
	if slices.Contains(got, openBoxX25519MLKEM768) || !slices.Contains(got, x25519) {
		t.Fatalf("fallback key shares %x, want X25519 without X25519MLKEM768", got)
	}
	// 克隆出来的(同一台服务器)共用记住的方式
	if cloned := config.Clone().(*RealityClientConfig); !cloned.withoutMLKEM.Load() {
		t.Fatal("clone lost the remembered fallback")
	}
	// 不带也失败:换回带 MLKEM(新服务端只认带的)
	if !config.switchMLKEM(context.Background(), true, true) || config.withoutMLKEM.Load() {
		t.Fatal("failure without MLKEM should switch back")
	}
	if got := openBoxKeyShareGroups(t, openBoxCaptureHello(t, config)); !slices.Contains(got, openBoxX25519MLKEM768) {
		t.Fatalf("switched-back key shares %x lack X25519MLKEM768", got)
	}
	// 指纹没有 MLKEM:没得换,也不重试
	safari := openBoxRealityConfig(t, "safari")
	if safari.switchMLKEM(context.Background(), false, false) || safari.withoutMLKEM.Load() {
		t.Fatal("fingerprint without MLKEM must not switch")
	}
}

type openBoxCountingDialer struct{ dials atomic.Int32 }

func (d *openBoxCountingDialer) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	d.dials.Add(1)
	client, server := net.Pipe()
	go func() { _, _ = io.Copy(io.Discard, server) }()
	return client, nil
}

func (d *openBoxCountingDialer) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return nil, errors.New("unused")
}

type openBoxFailingReality struct {
	*RealityClientConfig
	retry bool
}

func (c *openBoxFailingReality) ClientHandshake(ctx context.Context, conn net.Conn) (aTLS.Conn, error) {
	return nil, &RealityVerificationError{Retry: c.retry}
}

// 校验失败带 Retry 时拨号器当场重新拨一次(只一次);不值得重试的不重拨。报错还是原来那句,面板按它认「TLS 握手失败」
func TestOpenBoxRealityDialerRetry(t *testing.T) {
	for _, retry := range []bool{true, false} {
		d := &openBoxCountingDialer{}
		_, err := NewDialer(d, &openBoxFailingReality{openBoxRealityConfig(t, "chrome"), retry}).DialTLSContext(context.Background(), M.ParseSocksaddr("192.0.2.1:443"))
		if err == nil || err.Error() != "reality verification failed" {
			t.Fatalf("retry=%v: err %v", retry, err)
		}
		want := int32(1)
		if retry {
			want = 2
		}
		if got := d.dials.Load(); got != want {
			t.Fatalf("retry=%v: dialed %d times, want %d", retry, got, want)
		}
	}
}
