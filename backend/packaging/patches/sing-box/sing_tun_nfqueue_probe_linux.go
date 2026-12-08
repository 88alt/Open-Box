//go:build linux

package tun

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/sagernet/nftables"
	"github.com/sagernet/nftables/expr"
)

// A working NFQUEUE listener does not imply that the kernel implements nft's
// queue expression (CONFIG_NFT_QUEUE). Check it separately before enabling the
// optional pre-match path, so the remaining auto_redirect rules can still run.
func (r *autoRedirect) checkNFTQueue() error {
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	return probeNFTQueue(&nftables.Conn{}, "openbox_queue_probe_"+hex.EncodeToString(suffix[:]), r.effectiveNFQueue())
}

func probeNFTQueue(nft *nftables.Conn, name string, queue uint16) error {
	// No hook or jump points at this chain, so it cannot capture traffic. Create,
	// validate and delete in one atomic batch: success and rollback leave no table.
	table := nft.CreateTable(&nftables.Table{Name: name, Family: nftables.TableFamilyINet})
	chain := nft.AddChain(&nftables.Chain{Name: "probe", Table: table})
	nft.AddRule(&nftables.Rule{Table: table, Chain: chain, Exprs: []expr.Any{
		&expr.Queue{Num: queue, Flag: expr.QueueFlagBypass},
	}})
	nft.DelTable(table)
	return nft.Flush()
}
