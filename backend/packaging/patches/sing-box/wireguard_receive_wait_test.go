package conn

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/sagernet/sing/common/control"
	"golang.org/x/net/ipv6"
)

func TestOpenBoxWireGuardReceiveWaitPreservesDatagrams(t *testing.T) {
	runOpenBoxIPFamilies(t, testOpenBoxReceiveWaitPreservesDatagrams)
}

func testOpenBoxReceiveWaitPreservesDatagrams(t *testing.T, network, host string) {
	socket, err := openboxListenUDP(t, network, &net.UDPAddr{IP: net.ParseIP(host)})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	options := udpReceiveFuncOptions(socket, IdealBatchSize)
	if options.WaitForRead == nil {
		t.Skip("readiness gate is Linux/Android only")
	}
	sender, err := openboxDialUDP(t, network, socket.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	for _, size := range []int{0, 1, 1400, 65507} {
		payload := bytes.Repeat([]byte{0x6d}, size)
		ready := make(chan error, 1)
		idle := make(chan struct{}, 1)
		go func() {
			ready <- options.WaitForRead(func() {
				select {
				case idle <- struct{}{}:
				default:
				}
			})
		}()
		select {
		case <-idle:
		case <-time.After(2 * time.Second):
			t.Fatal("empty socket did not call onIdle before waiting")
		}
		select {
		case err := <-ready:
			t.Fatalf("empty socket became ready: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
		if _, err := sender.Write(payload); err != nil {
			t.Fatal(err)
		}
		awaitOpenBoxReady(t, ready)
		// A second peek must still see the same datagram, including length zero.
		if err := options.WaitForRead(func() { t.Error("readable socket called onIdle") }); err != nil {
			t.Fatal(err)
		}
		buffer := make([]byte, 65535)
		if err := socket.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatal(err)
		}
		n, _, err := socket.ReadFromUDP(buffer)
		if err != nil || !bytes.Equal(buffer[:n], payload) {
			t.Fatalf("peek consumed/truncated datagram size %d: read %d, %v", size, n, err)
		}
		if err := socket.SetReadDeadline(time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	closed := make(chan error, 1)
	go func() { closed <- options.WaitForRead(nil) }()
	socket.Close()
	select {
	case err := <-closed:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatalf("closed readiness wait returned %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not wake readiness waiter")
	}
}

type openboxEgress struct{}

func (openboxEgress) SetEgressPort(uint16) bool                { return true }
func (openboxEgress) LookupEgress(netip.AddrPort) *net.UDPConn { return nil }
func (openboxEgress) ReceiveEgress(buffer []byte) (int, netip.AddrPort, error) {
	buffer[0] = 0x51
	return 1, netip.MustParseAddrPort("127.0.0.1:12345"), nil
}

func TestOpenBoxWireGuardReceiveOptionsAndReopen(t *testing.T) {
	runOpenBoxIPFamilies(t, testOpenBoxReceiveOptionsAndReopen)
}

func testOpenBoxReceiveOptionsAndReopen(t *testing.T, network, host string) {
	bind := NewStdNetBind(openboxTestSocketControl(t)).(*StdNetBind)
	bind.SetEgressProvider(openboxEgress{})
	receivers, _, err := bind.Open(0)
	if err != nil {
		t.Fatal(err)
	}
	defer bind.Close()
	for i := 0; i < len(receivers)-1; i++ {
		if got := bind.ReceiveFuncOptions(i).BatchSize; got != bind.BatchSize() {
			t.Fatalf("network receiver %d reduced batch to %d", i, got)
		}
	}
	egress := bind.ReceiveFuncOptions(len(receivers) - 1)
	if egress.BatchSize != 1 || egress.WaitForRead != nil {
		t.Fatalf("unexpected egress options: %+v", egress)
	}
	buffer := make([]byte, 65535)
	sizes, endpoints := make([]int, 1), make([]Endpoint, 1)
	if n, err := receivers[len(receivers)-1]([][]byte{buffer}, sizes, endpoints); err != nil || n != 1 || sizes[0] != 1 || buffer[0] != 0x51 {
		t.Fatalf("single-buffer egress failed: n=%d sizes=%v err=%v", n, sizes, err)
	}
	selected := selectOpenBoxReceiver(t, bind, network)
	old := bind.ReceiveFuncOptions(selected.index)
	if old.WaitForRead == nil {
		return
	}
	blocked := make(chan error, 1)
	go func() { blocked <- old.WaitForRead(nil) }()
	if err := bind.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := bind.Open(0); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-blocked:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatalf("old wait returned %v after reopen", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("old readiness waiter followed the reopened socket")
	}
	if err := old.WaitForRead(nil); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("old wait no longer refers to closed socket: %v", err)
	}
	selected = selectOpenBoxReceiver(t, bind, network)
	current := bind.ReceiveFuncOptions(selected.index)
	ready := make(chan error, 1)
	go func() { ready <- current.WaitForRead(nil) }()
	sender, err := openboxDialUDP(t, network, &net.UDPAddr{IP: net.ParseIP(host), Port: selected.socket.LocalAddr().(*net.UDPAddr).Port})
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	if _, err := sender.Write([]byte("new socket")); err != nil {
		t.Fatal(err)
	}
	awaitOpenBoxReady(t, ready)
}

func TestOpenBoxWireGuardWaitThenUnchangedBatchReceive(t *testing.T) {
	runOpenBoxIPFamilies(t, testOpenBoxWaitThenUnchangedBatchReceive)
}

func testOpenBoxWaitThenUnchangedBatchReceive(t *testing.T, network, host string) {
	bind := NewStdNetBind(openboxTestSocketControl(t)).(*StdNetBind)
	receivers, port, err := bind.Open(0)
	if err != nil {
		t.Fatal(err)
	}
	defer bind.Close()
	selected := selectOpenBoxReceiver(t, bind, network)
	options := bind.ReceiveFuncOptions(selected.index)
	if options.WaitForRead == nil {
		t.Skip("readiness gate is Linux/Android only")
	}
	if options.BatchSize != IdealBatchSize || bind.BatchSize() != IdealBatchSize {
		t.Fatalf("network batch capacity changed: %d / %d", options.BatchSize, bind.BatchSize())
	}
	if err := selected.socket.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	sender, err := openboxDialUDP(t, network, &net.UDPAddr{IP: net.ParseIP(host), Port: int(port)})
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	// A full-size datagram proves the one-byte peek never shrinks the actual
	// reader's receive buffers. Multiple queued messages exercise the batch path.
	const packets = 12
	for i := 0; i < packets; i++ {
		length := 512
		if i == packets-1 {
			length = 65507
		}
		payload := bytes.Repeat([]byte{byte(i + 1)}, length)
		clear(payload[1:4]) // WireGuard's existing reserved-byte clearing.
		if _, err := sender.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	bufs := make([][]byte, IdealBatchSize)
	for i := range bufs {
		bufs[i] = make([]byte, 65535)
	}
	sizes, endpoints := make([]int, IdealBatchSize), make([]Endpoint, IdealBatchSize)
	for received := 0; received < packets; {
		if err := options.WaitForRead(nil); err != nil {
			t.Fatal(err)
		}
		n, err := receivers[selected.index](bufs, sizes, endpoints)
		if err != nil || n < 1 || n > IdealBatchSize {
			t.Fatalf("batch receive n=%d err=%v", n, err)
		}
		for i := 0; i < n; i++ {
			wantSize := 512
			if received == packets-1 {
				wantSize = 65507
			}
			want := bytes.Repeat([]byte{byte(received + 1)}, wantSize)
			clear(want[1:4])
			if sizes[i] != wantSize || !bytes.Equal(bufs[i][:sizes[i]], want) {
				t.Fatalf("packet %d corrupted or truncated: got %d bytes, want %d", received, sizes[i], wantSize)
			}
			received++
		}
	}
}

func awaitOpenBoxReady(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("datagram did not wake readiness waiter")
	}
}

// Observe the kernel's UDP_GRO control message before the existing receiveIP
// splitter handles it, so this test cannot silently pass with ordinary UDP.
type openboxGROReader struct {
	batchReader
	coalesced bool
}

func (r *openboxGROReader) ReadBatch(messages []ipv6.Message, flags int) (int, error) {
	n, err := r.batchReader.ReadBatch(messages, flags)
	for i := 0; i < n; i++ {
		segmentSize, controlErr := getGSOSize(messages[i].OOB[:messages[i].NN])
		if controlErr != nil {
			return n, controlErr
		}
		r.coalesced = r.coalesced || segmentSize > 0
	}
	return n, err
}

func TestOpenBoxWireGuardWaitPreservesGRO(t *testing.T) {
	runOpenBoxIPFamilies(t, testOpenBoxWaitPreservesGRO)
}

func testOpenBoxWaitPreservesGRO(t *testing.T, network, host string) {
	receiver := NewStdNetBind(openboxTestSocketControl(t)).(*StdNetBind)
	_, port, err := receiver.Open(0)
	if err != nil {
		t.Fatal(err)
	}
	defer receiver.Close()
	selected := selectOpenBoxReceiver(t, receiver, network)
	options := receiver.ReceiveFuncOptions(selected.index)
	if options.WaitForRead == nil || !selected.rxOffload {
		t.Skip("kernel UDP GRO and Linux/Android readiness gate required")
	}
	sender := NewStdNetBind(openboxTestSocketControl(t)).(*StdNetBind)
	if _, _, err := sender.Open(0); err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	if !selectOpenBoxReceiver(t, sender, network).txOffload {
		t.Skip("kernel UDP GSO required")
	}
	endpoint, err := sender.ParseEndpoint(net.JoinHostPort(host, fmt.Sprint(port)))
	if err != nil {
		t.Fatal(err)
	}
	if err := selected.socket.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	payloads, bufs := make([][]byte, IdealBatchSize), make([][]byte, IdealBatchSize)
	for i := range payloads {
		payloads[i] = bytes.Repeat([]byte{byte(i + 1)}, 900)
		clear(payloads[i][1:4])
		bufs[i] = make([]byte, 65535)
	}
	if err := sender.Send(payloads, endpoint, 0); err != nil {
		var disabled ErrUDPGSODisabled
		if errors.As(err, &disabled) && disabled.RetryErr == nil {
			t.Skip("kernel disabled UDP GSO on send")
		}
		t.Fatal(err)
	}
	reader := &openboxGROReader{batchReader: selected.packets}
	sizes, endpoints := make([]int, IdealBatchSize), make([]Endpoint, IdealBatchSize)
	for received := 0; received < IdealBatchSize; {
		if err := options.WaitForRead(nil); err != nil {
			t.Fatal(err)
		}
		n, err := receiver.receiveIP(reader, selected.socket, true, bufs, sizes, endpoints)
		if err != nil || n < 1 || received+n > IdealBatchSize {
			t.Fatalf("GRO receive n=%d received=%d err=%v", n, received, err)
		}
		for i := 0; i < n; i++ {
			if sizes[i] != len(payloads[received]) || !bytes.Equal(bufs[i][:sizes[i]], payloads[received]) {
				t.Fatalf("GRO packet %d corrupted or truncated: %d bytes", received, sizes[i])
			}
			received++
		}
	}
	if !reader.coalesced {
		t.Skip("kernel delivered packets without UDP_GRO control messages")
	}
	t.Logf("preserved %d packets with actual UDP_GRO control messages", IdealBatchSize)
}

func runOpenBoxIPFamilies(t *testing.T, test func(*testing.T, string, string)) {
	t.Helper()
	for _, family := range []struct{ network, host string }{
		{"udp4", "127.0.0.1"},
		{"udp6", "::1"},
	} {
		t.Run(family.network, func(t *testing.T) { test(t, family.network, family.host) })
	}
}

type openboxIPReceiver struct {
	index                int
	socket               *net.UDPConn
	packets              batchReader
	rxOffload, txOffload bool
}

func selectOpenBoxReceiver(t *testing.T, bind *StdNetBind, network string) openboxIPReceiver {
	t.Helper()
	selected := openboxIPReceiver{socket: bind.ipv4, packets: bind.ipv4PC, rxOffload: bind.ipv4RxOffload, txOffload: bind.ipv4TxOffload}
	if network == "udp6" {
		selected = openboxIPReceiver{socket: bind.ipv6, packets: bind.ipv6PC, rxOffload: bind.ipv6RxOffload, txOffload: bind.ipv6TxOffload}
		if bind.ipv4 != nil {
			selected.index = 1
		}
	}
	if selected.socket == nil {
		t.Skipf("%s is unavailable on this host", network)
	}
	return selected
}

// A router test host may intercept even loopback traffic. Opt in to its existing
// bypass mark on these test sockets only; ordinary CI leaves this unset and
// needs no extra privileges or routing changes.
func openboxTestSocketControl(t *testing.T) control.Func {
	t.Helper()
	value := os.Getenv("OPENBOX_WG_TEST_ROUTING_MARK")
	if value == "" {
		return nil
	}
	mark, err := strconv.ParseUint(value, 0, 32)
	if err != nil {
		t.Fatalf("invalid OPENBOX_WG_TEST_ROUTING_MARK: %v", err)
	}
	return control.RoutingMark(uint32(mark))
}

func openboxListenUDP(t *testing.T, network string, address *net.UDPAddr) (*net.UDPConn, error) {
	t.Helper()
	listener := net.ListenConfig{Control: openboxTestSocketControl(t)}
	socket, err := listener.ListenPacket(context.Background(), network, address.String())
	if err != nil {
		return nil, err
	}
	return socket.(*net.UDPConn), nil
}

func openboxDialUDP(t *testing.T, network string, address *net.UDPAddr) (*net.UDPConn, error) {
	t.Helper()
	dialer := net.Dialer{Control: openboxTestSocketControl(t)}
	socket, err := dialer.Dial(network, address.String())
	if err != nil {
		return nil, err
	}
	return socket.(*net.UDPConn), nil
}
