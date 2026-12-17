package local

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	mDNS "github.com/miekg/dns"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	M "github.com/sagernet/sing/common/metadata"
)

func openboxLocalDNSServer(t *testing.T, rcode int, silent bool) (M.Socksaddr, *atomic.Int32) {
	t.Helper()
	listener, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	count := new(atomic.Int32)
	server := &mDNS.Server{PacketConn: listener, Handler: mDNS.HandlerFunc(func(w mDNS.ResponseWriter, r *mDNS.Msg) {
		count.Add(1)
		if silent {
			return
		}
		response := new(mDNS.Msg)
		response.SetReply(r)
		response.Rcode = rcode
		if rcode == mDNS.RcodeSuccess {
			response.Answer = []mDNS.RR{&mDNS.A{Hdr: mDNS.RR_Header{Name: r.Question[0].Name, Rrtype: mDNS.TypeA, Class: mDNS.ClassINET}, A: net.IPv4(192, 0, 2, 85)}}
		}
		_ = w.WriteMsg(response)
	})}
	started := make(chan struct{})
	server.NotifyStartedFunc = func() { close(started) }
	go server.ActivateAndServe()
	<-started
	t.Cleanup(func() { _ = server.Shutdown() })
	return M.SocksaddrFromNet(listener.LocalAddr()), count
}

func openboxExplicitLocalTransport(t *testing.T, servers ...M.Socksaddr) *Transport {
	t.Helper()
	// Exercise option decoding and construction; only fixture ports differ
	// from the helper's real DNS port 53. No system resolver is read or changed.
	var options option.LocalDNSServerOptions
	if err := json.Unmarshal([]byte(`{"servers":["127.0.0.1","127.0.0.2"]}`), &options); err != nil {
		t.Fatal(err)
	}
	raw, err := NewTransport(context.Background(), log.NewNOPFactory().Logger(), "dns-direct", options)
	if err != nil {
		t.Fatal(err)
	}
	transport := raw.(*Transport)
	if transport.configSource != nil || transport.explicitConfig == nil {
		t.Fatal("explicit DNS must not read back the TUN's system DNS")
	}
	transport.explicitConfig.Servers = servers
	transport.explicitConfig.Timeout = 40 * time.Millisecond
	t.Cleanup(func() {
		if set := transport.serverSet.Load(); set != nil {
			_ = set.serverScope.Close()
		}
	})
	return transport
}

func TestOpenBoxExplicitLocalDNSFallback(t *testing.T) {
	first, firstCount := openboxLocalDNSServer(t, mDNS.RcodeSuccess, true)
	second, secondCount := openboxLocalDNSServer(t, mDNS.RcodeSuccess, false)
	transport := openboxExplicitLocalTransport(t, first, second)
	message := new(mDNS.Msg)
	message.SetQuestion("desktop-fallback.example.", mDNS.TypeA)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	response, err := transport.Exchange(ctx, message)
	if err != nil || response == nil || len(response.Answer) != 1 || response.Answer[0].(*mDNS.A).A.String() != "192.0.2.85" {
		t.Fatal("configured secondary DNS did not recover the query", response, err)
	}
	if firstCount.Load() != 1 || secondCount.Load() != 1 {
		t.Fatal("resolver ordering changed", firstCount.Load(), secondCount.Load())
	}
	if transport.localConfiguration() != transport.explicitConfig {
		t.Fatal("explicit resolver snapshot was not reused")
	}
}

func TestOpenBoxExplicitLocalDNSPreservesPrimaryAnswer(t *testing.T) {
	for _, rcode := range []int{mDNS.RcodeSuccess, mDNS.RcodeNameError} {
		t.Run(mDNS.RcodeToString[rcode], func(t *testing.T) {
			first, _ := openboxLocalDNSServer(t, rcode, false)
			second, secondCount := openboxLocalDNSServer(t, mDNS.RcodeSuccess, false)
			transport := openboxExplicitLocalTransport(t, first, second)
			message := new(mDNS.Msg)
			message.SetQuestion("primary-policy.example.", mDNS.TypeA)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			response, err := transport.Exchange(ctx, message)
			if err != nil || response.Rcode != rcode || secondCount.Load() != 0 {
				t.Fatal("primary DNS answer must not be bypassed", response, err, secondCount.Load())
			}
		})
	}
}

func TestOpenBoxExplicitLocalDNSCancellation(t *testing.T) {
	first, _ := openboxLocalDNSServer(t, mDNS.RcodeSuccess, true)
	second, _ := openboxLocalDNSServer(t, mDNS.RcodeSuccess, true)
	transport := openboxExplicitLocalTransport(t, first, second)
	message := new(mDNS.Msg)
	message.SetQuestion("cancelled-fallback.example.", mDNS.TypeA)
	ctx, cancel := context.WithTimeout(context.Background(), 70*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := transport.Exchange(ctx, message)
	if err == nil || time.Since(start) > time.Second {
		t.Fatal("cancelled fallback query did not terminate", err, time.Since(start))
	}
}

func TestOpenBoxExplicitLocalDNSUsesSnapshotForPrivateName(t *testing.T) {
	server, count := openboxLocalDNSServer(t, mDNS.RcodeSuccess, false)
	transport := openboxExplicitLocalTransport(t, server)
	message := new(mDNS.Msg)
	message.SetQuestion("private-host.local.", mDNS.TypeA)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	response, err := transport.Exchange(ctx, message)
	if err != nil || response == nil || len(response.Answer) != 1 || count.Load() != 1 {
		t.Fatal("explicit DNS must keep the former UDP private-name semantics", response, err, count.Load())
	}
	transport.Reset()
	if transport.localConfiguration() != transport.explicitConfig {
		t.Fatal("reset lost the pre-tunnel DNS snapshot")
	}
}

func TestOpenBoxExplicitLocalDNSRejectsInvalidAddress(t *testing.T) {
	for _, address := range []netip.Addr{{}, netip.IPv4Unspecified(), netip.MustParseAddr("224.0.0.1")} {
		_, err := NewTransport(context.Background(), log.NewNOPFactory().Logger(), "dns-direct", option.LocalDNSServerOptions{Servers: []netip.Addr{address}})
		if err == nil {
			t.Fatal("invalid resolver was accepted", address)
		}
	}
}

// Opt-in real Windows kernel check, with no TUN or system settings changes.
func TestOpenBoxExplicitLocalDNSKernelLive(t *testing.T) {
	binary := os.Getenv("OPENBOX_DNS_TEST_KERNEL")
	if binary == "" || runtime.GOOS != "windows" {
		t.Skip("requires Windows and the separately built kernel")
	}
	var counts [2]atomic.Int32
	for i, addr := range []string{"127.0.0.3:53", "127.0.0.2:53"} {
		index := i
		listener, err := net.ListenPacket("udp", addr)
		if err != nil {
			t.Fatal(err)
		}
		server := &mDNS.Server{PacketConn: listener, Handler: mDNS.HandlerFunc(func(w mDNS.ResponseWriter, r *mDNS.Msg) {
			counts[index].Add(1)
			if index == 0 {
				return
			}
			response := new(mDNS.Msg)
			response.SetReply(r)
			response.Answer = []mDNS.RR{&mDNS.A{Hdr: mDNS.RR_Header{Name: r.Question[0].Name, Rrtype: mDNS.TypeA, Class: mDNS.ClassINET}, A: net.IPv4(192, 0, 2, 85)}}
			_ = w.WriteMsg(response)
		})}
		ready := make(chan struct{})
		server.NotifyStartedFunc = func() { close(ready) }
		go server.ActivateAndServe()
		<-ready
		t.Cleanup(func() { _ = server.Shutdown() })
	}
	freePort := func() int {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := listener.Addr().(*net.TCPAddr).Port
		_ = listener.Close()
		return port
	}
	dnsPort, apiPort := freePort(), freePort()
	configuration := fmt.Sprintf(`{"log":{"disabled":true},"dns":{"servers":[{"type":"local","tag":"dns-direct","servers":["127.0.0.3","127.0.0.2"]}],"final":"dns-direct"},"inbounds":[{"type":"direct","tag":"dns-in","listen":"127.0.0.1","listen_port":%d,"network":"udp"}],"outbounds":[{"type":"direct","tag":"direct"}],"route":{"rules":[{"inbound":["dns-in"],"action":"hijack-dns"}],"final":"direct"},"experimental":{"clash_api":{"external_controller":"127.0.0.1:%d"}}}`, dnsPort, apiPort)
	configPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(configPath, []byte(configuration), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "run", "-c", configPath)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	client := &http.Client{Timeout: 100 * time.Millisecond}
	defer client.CloseIdleConnections()
	ready := false
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		response, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/version", apiPort))
		if err == nil {
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !ready {
		t.Fatal("isolated kernel did not start")
	}
	message := new(mDNS.Msg)
	message.SetQuestion("b09-kernel-fallback.example.", mDNS.TypeA)
	// Windows nslookup retries after two seconds. Recover within one such
	// request, rather than delivering an answer after its transaction expired.
	response, _, err := (&mDNS.Client{Timeout: 2 * time.Second}).Exchange(message, fmt.Sprintf("127.0.0.1:%d", dnsPort))
	if err != nil || response == nil || len(response.Answer) != 1 || response.Answer[0].(*mDNS.A).A.String() != "192.0.2.85" {
		t.Fatal("real kernel did not recover from silent primary DNS", response, err)
	}
	if counts[0].Load() != 1 || counts[1].Load() != 1 {
		t.Fatal("real kernel did not preserve resolver order", counts[0].Load(), counts[1].Load())
	}
	t.Log("real kernel startup, DNS inbound, silent-primary fallback and response passed")
}
