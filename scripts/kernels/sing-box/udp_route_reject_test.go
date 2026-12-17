package box_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
)

// Open-Box: a UDP session that arrives on an inbound still using the legacy
// (non-Ex) packet handler (shadowsocks, socks, mixed, http) and is then refused
// by routing (reject rule, missing outbound, UDP unsupported) must not leave the
// handler goroutine parked in Router.RoutePacketConnection until the core exits.
// Upstream 1.14.1 waits for a close callback that the failed route never fires;
// a shared-network shadowsocks server with "block QUIC" on leaked one goroutine
// (plus its NAT session) for every rejected QUIC flow, about ten a minute.
func TestOpenBoxUDPRouteRejectNoLeak(t *testing.T) {
	const sessions = 40
	ctx := include.Context(context.Background())
	dir := t.TempDir()
	serverLog := filepath.Join(dir, "server.log")
	password := "b3Blbi1ib3gtdWRwLXJvdXRlLWxlYWstdGVzdC0hIQ=="
	// UDP only: the port is probed for UDP, and the same number can be taken on TCP by any local connection.
	serverPort := startBoxOnUDPPort(t, ctx, func(port int) string {
		return fmt.Sprintf(`{
			"log": {"level": "info", "output": %q},
			"inbounds": [{"type": "shadowsocks", "tag": "share", "listen": "127.0.0.1", "listen_port": %d, "network": "udp", "method": "aes-256-gcm", "password": %q}],
			"outbounds": [{"type": "direct", "tag": "direct"}],
			"route": {"rules": [{"network": "udp", "port": 443, "action": "reject"}], "final": "direct"}
		}`, serverLog, port, password)
	})
	clientPort := startBoxOnUDPPort(t, ctx, func(port int) string {
		return fmt.Sprintf(`{
			"log": {"level": "warn"},
			"inbounds": [{"type": "direct", "tag": "quic", "listen": "127.0.0.1", "listen_port": %d, "network": "udp", "override_address": "192.0.2.10", "override_port": 443}],
			"outbounds": [{"type": "shadowsocks", "tag": "ss", "server": "127.0.0.1", "server_port": %d, "method": "aes-256-gcm", "password": %q}],
			"route": {"final": "ss"}
		}`, port, serverPort, password)
	})

	target := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: clientPort}
	var conns []net.PacketConn
	for i := 0; i < sessions; i++ {
		conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		// Keep every socket open until the test ends. A closed one gives its port back, a later one can get the same
		// port, and the client keys NAT sessions by source address: two packets from one port are a single session,
		// and the server saw 39 of 40 (about one run in 40 on macOS, which hands out ephemeral ports at random).
		defer conn.Close()
		conns = append(conns, conn)
	}
	send := func() {
		for i, conn := range conns {
			if _, err := conn.WriteTo([]byte(fmt.Sprintf("quic-%d", i)), target); err != nil {
				t.Fatal(err)
			}
		}
	}
	send()

	// Every session has to reach the server's routing first, otherwise a zero below would prove nothing. The client
	// box can still lose a first packet: its first default interface check runs in the background, and if it ends
	// after the box has started it resets the network, which drops the direct inbound's UDP sessions (on a busy
	// machine that lands after the packets above). Send the round again every second until the server has them all.
	// A resend cannot hide the leak, it only adds sessions: a parked one keeps its NAT entry and takes the packet in.
	var received int
	deadline, resend := time.Now().Add(10*time.Second), time.Now().Add(time.Second)
	for {
		content, _ := os.ReadFile(serverLog)
		if received = strings.Count(string(content), "inbound packet connection from"); received >= sessions {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server saw %d of %d UDP sessions", received, sessions)
		}
		if time.Now().After(resend) {
			send()
			resend = time.Now().Add(time.Second)
		}
		time.Sleep(100 * time.Millisecond)
	}
	var parked int
	for deadline = time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if parked = parkedInLegacyRoute(); parked == 0 {
			return
		}
	}
	t.Fatalf("%d goroutines still parked in Router.RoutePacketConnection after %d rejected UDP sessions", parked, received)
}

func parkedInLegacyRoute() int {
	buf := make([]byte, 16<<20)
	stacks := string(buf[:runtime.Stack(buf, true)])
	return strings.Count(stacks, "sing-box/route.(*Router).RoutePacketConnection(")
}

// startBoxOnUDPPort starts a box on a free UDP port and returns the port. The probe socket has to be closed before
// the box can bind, and something else can take the port in between (the other test binary of `go test -p 2`, any
// local DNS lookup): pick another port when the bind fails.
func startBoxOnUDPPort(t *testing.T, ctx context.Context, config func(port int) string) int {
	t.Helper()
	for attempt := 1; ; attempt++ {
		port := freeUDPPort(t)
		err := tryStartBox(t, ctx, config(port))
		if err == nil {
			return port
		}
		if attempt == 5 || !errors.Is(err, syscall.EADDRINUSE) {
			t.Fatal(err)
		}
	}
}

func startBox(t *testing.T, ctx context.Context, config string) {
	t.Helper()
	if err := tryStartBox(t, ctx, config); err != nil {
		t.Fatal(err)
	}
}

// tryStartBox starts a box that closes when the test ends, or returns why it did not start.
func tryStartBox(t *testing.T, ctx context.Context, config string) error {
	options, err := json.UnmarshalExtendedContext[option.Options](ctx, []byte(config))
	if err != nil {
		return err
	}
	instanceCtx, cancel := context.WithCancel(ctx)
	instance, err := box.New(box.Options{Context: instanceCtx, Options: options})
	if err != nil {
		cancel()
		return err
	}
	if err = instance.Start(); err != nil {
		instance.Close()
		cancel()
		return err
	}
	t.Cleanup(func() {
		instance.Close()
		cancel()
	})
	return nil
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).Port
}
