package tun

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/miekg/dns"
	"github.com/sagernet/sing-tun/internal/winsys"
	"golang.org/x/sys/windows"
)

func nrptTestPowerShell(script string) (string, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false);$ProgressPreference='SilentlyContinue';$ErrorActionPreference='Stop';"+script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.WaitDelay = 500 * time.Millisecond
	data, err := cmd.CombinedOutput()
	if err != nil {
		return string(data), fmt.Errorf("%w: %s", err, data)
	}
	return strings.TrimSpace(string(data)), nil
}

// Real WFP + real sockets + Windows' system resolver. Filters target only the
// three loopback fixture DNS servers; existing routes, adapters, DNS settings,
// other NRPT entries and other applications' firewall sessions stay untouched.
func TestOpenBoxNRPTWindowsLive(t *testing.T) {
	if os.Getenv("OPENBOX_NRPT_LIVE") != "1" {
		t.Skip("opt-in elevated Windows WFP regression")
	}
	zone := fmt.Sprintf("ob-b08-%d.invalid", time.Now().UnixNano())
	if requested := os.Getenv("OPENBOX_NRPT_TEST_ZONE"); requested != "" {
		if !regexp.MustCompile(`^ob-b08-[a-z0-9-]+\.invalid$`).MatchString(requested) {
			t.Fatal("invalid fixture zone")
		}
		zone = requested
	}
	t.Log("fixture zone:", zone)
	servers := []string{"[::1]:53", "127.0.0.2:53", "127.0.0.3:53"}
	for _, address := range servers {
		handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
			m := new(dns.Msg)
			m.SetReply(r)
			for _, q := range r.Question {
				if !strings.HasSuffix(q.Name, "."+zone+".") {
					m.Rcode = dns.RcodeRefused
					continue
				}
				if q.Qtype == dns.TypeA {
					m.Answer = append(m.Answer, &dns.A{Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 0}, A: net.ParseIP("192.0.2.80")})
				}
				if q.Qtype == dns.TypeAAAA {
					m.Answer = append(m.Answer, &dns.AAAA{Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 0}, AAAA: net.ParseIP("fc03:1136:387e::80")})
				}
			}
			_ = w.WriteMsg(m)
		})
		udp, err := net.ListenPacket("udp", address)
		if err != nil {
			t.Fatal(err)
		}
		tcp, err := net.Listen("tcp", address)
		if err != nil {
			udp.Close()
			t.Fatal(err)
		}
		for _, server := range []*dns.Server{{PacketConn: udp, Handler: handler}, {Listener: tcp, Handler: handler}} {
			go server.ActivateAndServe()
			t.Cleanup(func() { server.Shutdown() })
		}
	}
	query := func(address, protocol, name string) error {
		m := new(dns.Msg)
		m.SetQuestion(name+"."+zone+".", dns.TypeAAAA)
		r, _, err := (&dns.Client{Net: protocol, Timeout: 700 * time.Millisecond}).Exchange(m, address)
		if err != nil {
			return err
		}
		if r.Rcode != dns.RcodeSuccess || len(r.Answer) != 1 || r.Answer[0].(*dns.AAAA).AAAA.String() != "fc03:1136:387e::80" {
			return fmt.Errorf("wrong DNS answer: %v", r)
		}
		return nil
	}
	for _, server := range servers {
		for _, protocol := range []string{"udp", "tcp"} {
			if err := query(server, protocol, "baseline"); err != nil {
				t.Fatal("baseline", server, protocol, err)
			}
		}
	}
	var engine uintptr
	if err := winsys.FwpmEngineOpen0(nil, winsys.RPC_C_AUTHN_DEFAULT, nil, &winsys.FWPM_SESSION0{Flags: winsys.FWPM_SESSION_FLAG_DYNAMIC}, unsafe.Pointer(&engine)); err != nil {
		t.Fatal(err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = winsys.FwpmEngineClose0(engine)
		}
	})
	subKey, err := windows.GenerateGUID()
	if err != nil {
		t.Fatal(err)
	}
	sub := winsys.FWPM_SUBLAYER0{SubLayerKey: subKey, Weight: math.MaxUint16, DisplayData: winsys.CreateDisplayData("OpenBox B08 test", "isolated DNS fixture")}
	if err = winsys.FwpmSubLayerAdd0(engine, &sub, 0); err != nil {
		t.Fatal(err)
	}
	// Match the product's port-53 denial, restricted to fixture addresses so
	// ordinary machine DNS and the SSH control connection are never blocked.
	for _, address := range []netip.Addr{netip.MustParseAddr("::1"), netip.MustParseAddr("127.0.0.2"), netip.MustParseAddr("127.0.0.3")} {
		c := make([]winsys.FWPM_FILTER_CONDITION0, 2)
		c[0].FieldKey = winsys.FWPM_CONDITION_IP_REMOTE_PORT
		c[0].MatchType = winsys.FWP_MATCH_EQUAL
		c[0].ConditionValue.Type = winsys.FWP_UINT16
		c[0].ConditionValue.Value = 53
		c[1].FieldKey = winsys.FWPM_CONDITION_IP_REMOTE_ADDRESS
		c[1].MatchType = winsys.FWP_MATCH_EQUAL
		layer := winsys.FWPM_LAYER_ALE_AUTH_CONNECT_V4
		v6 := winsys.FWP_BYTE_ARRAY16{}
		if address.Is4() {
			c[1].ConditionValue.Type = winsys.FWP_UINT32
			c[1].ConditionValue.Value = uintptr(0x7f000000 | uint32(address.As4()[3]))
		} else {
			layer = winsys.FWPM_LAYER_ALE_AUTH_CONNECT_V6
			v6.ByteArray16 = address.As16()
			c[1].ConditionValue.Type = winsys.FWP_BYTE_ARRAY16_TYPE
			c[1].ConditionValue.Value = uintptr(unsafe.Pointer(&v6))
		}
		f := winsys.FWPM_FILTER0{FilterCondition: &c[0], NumFilterConditions: 2, SubLayerKey: subKey, LayerKey: layer, DisplayData: winsys.CreateDisplayData("OpenBox B08 test", "block fixture DNS")}
		f.Action.Type = winsys.FWP_ACTION_BLOCK
		f.Weight.Type = winsys.FWP_UINT8
		f.Weight.Value = 10
		var id uint64
		if err = winsys.FwpmFilterAdd0(engine, &f, 0, &id); err != nil {
			t.Fatal(err)
		}
	}
	for _, server := range servers {
		for _, protocol := range []string{"udp", "tcp"} {
			if err := query(server, protocol, "blocked"); err == nil {
				t.Fatal("DNS denial was not reproduced", server, protocol)
			}
		}
	}
	var rules []string
	t.Cleanup(func() {
		for _, name := range rules {
			if _, e := nrptTestPowerShell("Remove-DnsClientNrptRule -Name '" + name + "' -Force"); e != nil {
				t.Error("remove fixture NRPT rule", e)
			}
		}
	})
	for _, entry := range []struct{ namespace, server string }{{".v6." + zone, "::1"}, {".v4." + zone, "127.0.0.2"}} {
		name, e := nrptTestPowerShell("Add-DnsClientNrptRule -Namespace '" + entry.namespace + "' -NameServers '" + entry.server + "' -Comment 'Open-Box isolated B08 test' -PassThru | Select-Object -ExpandProperty Name")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = windows.GUIDFromString(name); e != nil {
			t.Fatal("invalid generated NRPT rule identity", name, e)
		}
		rules = append(rules, name)
	}
	addresses, err := openboxNRPTResolvers()
	if err != nil {
		t.Fatal(err)
	}
	if len(addresses) != 2 {
		t.Fatal("unexpected effective fixture resolver count", addresses)
	}
	if err = openboxPermitNRPTDNS(engine, subKey, addresses); err != nil {
		t.Fatal(err)
	}
	for _, server := range servers[:2] {
		for _, protocol := range []string{"udp", "tcp"} {
			if err := query(server, protocol, "allowed"); err != nil {
				t.Fatal("NRPT DNS still blocked", server, protocol, err)
			}
		}
	}
	for _, protocol := range []string{"udp", "tcp"} {
		if err := query(servers[2], protocol, "unregistered"); err == nil {
			t.Fatal("unregistered DNS protection was disabled", protocol)
		}
	}
	for _, suffix := range []string{"v6.", "v4."} {
		answer, e := nrptTestPowerShell("[System.Net.Dns]::GetHostAddresses('host." + suffix + zone + "') | ForEach-Object { $_.IPAddressToString }")
		// GetAddrInfo may suppress AAAA when the machine has no configured
		// non-loopback IPv6 address. Do not change its adapters to test NRPT.
		if e != nil || !strings.Contains(answer, "192.0.2.80") {
			t.Fatal("Windows system resolver failed", answer, e)
		}
		answer, e = nrptTestPowerShell("Resolve-DnsName -Name 'aaaa." + suffix + zone + "' -Type AAAA -DnsOnly -NoHostsFile -ErrorAction Stop | Where-Object { $_.Type -eq 'AAAA' } | Select-Object -ExpandProperty IPAddress")
		if e != nil || !strings.Contains(answer, "fc03:1136:387e::80") {
			t.Fatal("Windows DNS API AAAA query failed", answer, e)
		}
	}
	// The existing disabled-IPv6 rule has weight 12. NRPT must not undo it.
	v6 := winsys.FWP_BYTE_ARRAY16{ByteArray16: netip.IPv6Loopback().As16()}
	c := winsys.FWPM_FILTER_CONDITION0{FieldKey: winsys.FWPM_CONDITION_IP_REMOTE_ADDRESS, MatchType: winsys.FWP_MATCH_EQUAL}
	c.ConditionValue.Type = winsys.FWP_BYTE_ARRAY16_TYPE
	c.ConditionValue.Value = uintptr(unsafe.Pointer(&v6))
	f := winsys.FWPM_FILTER0{FilterCondition: &c, NumFilterConditions: 1, SubLayerKey: subKey, LayerKey: winsys.FWPM_LAYER_ALE_AUTH_CONNECT_V6, DisplayData: winsys.CreateDisplayData("OpenBox B08 test", "disabled IPv6 fixture")}
	f.Action.Type = winsys.FWP_ACTION_BLOCK
	f.Weight.Type = winsys.FWP_UINT8
	f.Weight.Value = 12
	var id uint64
	if err = winsys.FwpmFilterAdd0(engine, &f, 0, &id); err != nil {
		t.Fatal(err)
	}
	for _, protocol := range []string{"udp", "tcp"} {
		if err = query(servers[0], protocol, "ipv6-disabled"); err == nil {
			t.Fatal("NRPT overrode disabled IPv6", protocol)
		}
		if err = query(servers[1], protocol, "ipv4-still-allowed"); err != nil {
			t.Fatal("disabled IPv6 affected IPv4 NRPT", protocol, err)
		}
	}
	if err = winsys.FwpmEngineClose0(engine); err != nil {
		t.Fatal(err)
	}
	closed = true
	for _, server := range servers {
		for _, protocol := range []string{"udp", "tcp"} {
			if err := query(server, protocol, "restored"); err != nil {
				t.Fatal("dynamic WFP session was not restored", server, protocol, err)
			}
		}
	}
	t.Log("real UDP/TCP IPv4+IPv6 DNS and system getaddrinfo passed; non-NRPT DNS and disabled IPv6 remained blocked; session close restored all fixture traffic")
}
