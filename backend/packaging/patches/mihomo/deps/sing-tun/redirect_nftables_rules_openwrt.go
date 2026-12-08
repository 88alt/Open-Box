//go:build linux

package tun

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/metacubex/nftables"
	"github.com/metacubex/nftables/expr"
	"github.com/metacubex/nftables/userdata"
	E "github.com/metacubex/sing/common/exceptions"
)

// Persist the rules for the next firewall reload, but update only our own
// rules in the live table. fw4 reload can fail or run unrelated include scripts.
func (r *autoRedirect) configureOpenWRTFirewall4(_ *nftables.Conn, cleanup bool) error {
	if _, err := exec.LookPath("fw4"); err != nil {
		return nil
	}
	rulePath := "/etc/nftables.d/0-" + r.tableName + "-auto-redirect.nft"
	comment := "!" + r.tableName + ": Accept traffic from tun"
	if cleanup {
		if err := os.Remove(rulePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return E.Cause(err, "clean fw4 rules")
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(rulePath), 0o755); err != nil {
			return E.Cause(err, "prepare fw4 rules")
		}
		ruleBody := `iifname "` + r.tunOptions.Name + `" counter accept comment "` + comment + `"
	oifname "` + r.tunOptions.Name + `" counter accept comment "` + comment + `"
`
		rules := "chain input {\n\ttype filter hook input priority filter;\n\t" + ruleBody + "}\n" +
			"chain forward {\n\ttype filter hook forward priority filter;\n\t" + ruleBody + "}\n"
		if err := os.WriteFile(rulePath, []byte(rules), 0o644); err != nil {
			return E.Cause(err, "write fw4 rules")
		}
	}
	var err error
	for i := 0; i < 2; i++ {
		// A concurrent firewall reload can invalidate the listed rule handles.
		err = r.applyOpenWRTFirewall4Rules(comment, cleanup)
		if err == nil {
			return nil
		}
	}
	return E.Cause(err, "apply fw4 rules")
}

func (r *autoRedirect) applyOpenWRTFirewall4Rules(comment string, cleanup bool) error {
	nft, err := nftables.New()
	if err != nil {
		return err
	}
	defer nft.CloseLasting()
	tables, err := nft.ListTablesOfFamily(nftables.TableFamilyINet)
	if err != nil {
		return err
	}
	var table *nftables.Table
	for _, candidate := range tables {
		if candidate.Name == "fw4" {
			table = candidate
			break
		}
	}
	// The include is already present if fw4 is started later.
	if table == nil {
		return nil
	}
	chains, err := nft.ListChainsOfTableFamily(nftables.TableFamilyINet)
	if err != nil {
		return err
	}
	for _, chain := range chains {
		if chain.Table.Name != table.Name || (chain.Name != "input" && chain.Name != "forward") {
			continue
		}
		rules, err := nft.GetRules(table, chain)
		if err != nil {
			return err
		}
		for _, rule := range rules {
			if actual, ok := userdata.GetString(rule.UserData, userdata.TypeComment); ok && actual == comment {
				if err := nft.DelRule(rule); err != nil {
					return err
				}
			}
		}
		if cleanup {
			continue
		}
		name := make([]byte, 16)
		copy(name, r.tunOptions.Name)
		for _, key := range []expr.MetaKey{expr.MetaKeyOIFNAME, expr.MetaKeyIIFNAME} {
			nft.InsertRule(&nftables.Rule{
				Table: table, Chain: chain,
				UserData: userdata.AppendString(nil, userdata.TypeComment, comment),
				Exprs: []expr.Any{
					&expr.Meta{Key: key, Register: 1},
					&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: name},
					&expr.Counter{},
					&expr.Verdict{Kind: expr.VerdictAccept},
				},
			})
		}
	}
	return nft.Flush()
}
