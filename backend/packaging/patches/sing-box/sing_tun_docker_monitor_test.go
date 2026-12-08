//go:build linux

package tun

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/sagernet/nftables"
	"github.com/sagernet/nftables/expr"
	"github.com/sagernet/nftables/userdata"
	"golang.org/x/sys/unix"
)

func TestOpenBoxDockerMonitorOverflowKeepsRunning(t *testing.T) {
	events := make(chan *nftables.MonitorEvents, 2)
	events <- &nftables.MonitorEvents{GeneratedBy: &nftables.MonitorEvent{Error: os.NewSyscallError("recvmsg", unix.ENOBUFS)}}
	events <- &nftables.MonitorEvents{GeneratedBy: &nftables.MonitorEvent{Error: unix.EPERM}}
	close(events)
	r := &autoRedirect{}
	done := make(chan struct{})
	r.loopDockerFirewallMonitor(events, done)
	<-done
	if len(events) != 0 {
		t.Fatal("monitor stopped at a recoverable overflow instead of consuming the next event")
	}
}

func TestOpenBoxDockerMonitorReconcilesAfterLoss(t *testing.T) {
	if os.Getenv("OPENBOX_NFT_LIVE") != "1" {
		t.Skip("opt-in isolated Linux network namespace")
	}
	self, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		t.Fatal(err)
	}
	init, err := os.Readlink("/proc/1/ns/net")
	if err != nil || self == init {
		t.Fatal("refusing to modify the host firewall", self, init, err)
	}
	nft, err := nftables.New()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = nft.ListTableOfFamily("filter", nftables.TableFamilyIPv4); err == nil {
		t.Fatal("fixture namespace must not contain another application's filter table")
	}
	table := nft.AddTable(&nftables.Table{Family: nftables.TableFamilyIPv4, Name: "filter"})
	chain := nft.AddChain(&nftables.Chain{Table: table, Name: "DOCKER-USER"})
	nft.AddRule(&nftables.Rule{Table: table, Chain: chain, Exprs: []expr.Any{&expr.Counter{}, &expr.Verdict{Kind: expr.VerdictDrop}}, UserData: userdata.AppendString(nil, userdata.TypeComment, "user rule to preserve")})
	if err = nft.Flush(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { nft.DelTable(table); _ = nft.Flush() })
	r := &autoRedirect{tunOptions: &Options{Name: "ob42tun"}, tableName: "openbox_b42", enableIPv4: true}
	events := make(chan *nftables.MonitorEvents, 1)
	done := make(chan struct{})
	go r.loopDockerFirewallMonitor(events, done)
	t.Cleanup(func() {
		close(events)
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("monitor worker did not close")
		}
	})
	assertReconciled := func() []*nftables.Rule {
		t.Helper()
		for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
			rules, e := nft.GetRules(table, chain)
			if e != nil {
				t.Fatal(e)
			}
			owned, user := 0, 0
			for _, rule := range rules {
				if r.nftablesIsDockerCompatibilityRule(rule) {
					owned++
				} else if comment, _ := userdata.GetString(rule.UserData, userdata.TypeComment); comment == "user rule to preserve" {
					user++
				}
			}
			if owned == 2 && user == 1 && len(rules) == 3 {
				return rules
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("missed firewall events did not reconcile both owned rules while preserving the user rule")
		return nil
	}
	events <- &nftables.MonitorEvents{GeneratedBy: &nftables.MonitorEvent{Error: os.NewSyscallError("recvmsg", unix.ENOBUFS)}}
	rules := assertReconciled()
	for _, rule := range rules {
		if r.nftablesIsDockerCompatibilityRule(rule) {
			if err = nft.DelRule(rule); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err = nft.Flush(); err != nil && !errors.Is(err, unix.ENOENT) {
		t.Fatal(err)
	}
	events <- &nftables.MonitorEvents{Changes: []*nftables.MonitorEvent{{Data: chain}}}
	_ = assertReconciled()
	t.Log("loss reconciled owned Docker rules; subsequent events also reconciled; user rule preserved")
}
