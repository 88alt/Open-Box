package rule

import (
	"bytes"
	"context"
	"github.com/sagernet/sing-box/adapter"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sagernet/sing-box/common/srs"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/json"
)

// tcp20: low-memory builds (the iOS network extension) don't watch compiled .srs rule sets;
// source rule sets (hot-switch flags, node direct lists) are watched everywhere. The
// patch tests run this twice: with the router's tags and with with_low_memory added.
func TestOpenBoxRuleSetWatch(t *testing.T) {
	dir := t.TempDir()
	ruleSet := option.PlainRuleSet{Rules: []option.HeadlessRule{{
		Type:           C.RuleTypeDefault,
		DefaultOptions: option.DefaultHeadlessRule{Domain: []string{"example.com"}},
	}}}
	var compiled bytes.Buffer
	if err := srs.Write(&compiled, ruleSet, C.RuleSetVersion3); err != nil {
		t.Fatal(err)
	}
	binaryPath := filepath.Join(dir, "geosite-test.srs")
	if err := os.WriteFile(binaryPath, compiled.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	source, err := json.Marshal(option.PlainRuleSetCompat{Version: C.RuleSetVersion3, Options: ruleSet})
	if err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(dir, "obflip-test.json")
	if err := os.WriteFile(sourcePath, source, 0o644); err != nil {
		t.Fatal(err)
	}
	logger := log.NewNOPFactory().NewLogger("rule-set")
	load := func(tag string, path string, format string) *LocalRuleSet {
		set, err := NewLocalRuleSet(context.Background(), logger, tag, option.RuleSet{
			Type: C.RuleSetTypeLocal, Format: format, LocalOptions: option.LocalRuleSet{Path: path},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = set.Close() })
		return set
	}
	binary := load("geosite-test", binaryPath, C.RuleSetFormatBinary)
	if (binary.watcher == nil) != common.LowMemory {
		t.Fatalf("binary rule set watched=%v with LowMemory=%v", binary.watcher != nil, common.LowMemory)
	}
	if load("obflip-test", sourcePath, C.RuleSetFormatSource).watcher == nil {
		t.Fatal("source rule sets must stay watched")
	}
}

func TestOpenBoxRuleSetWatchSharedSources(t *testing.T) {
	if !common.LowMemory {
		t.Skip("iOS source watcher sharing")
	}
	dir := t.TempDir()
	ctx := WithSourceRuleSetWatcher(context.Background())
	logger := log.NewNOPFactory().NewLogger("source-watch")
	write := func(path, domain string) {
		t.Helper()
		data, err := json.Marshal(option.PlainRuleSetCompat{Version: C.RuleSetVersion3, Options: option.PlainRuleSet{Rules: []option.HeadlessRule{{Type: C.RuleTypeDefault, DefaultOptions: option.DefaultHeadlessRule{Domain: []string{domain}}}}}})
		if err != nil {
			t.Fatal(err)
		}
		// Exercise the app's atomic replacement, not just writes to one inode.
		if err = os.WriteFile(path+".tmp", data, 0600); err != nil {
			t.Fatal(err)
		}
		if err = os.Rename(path+".tmp", path); err != nil {
			t.Fatal(err)
		}
	}
	load := func(tag string) *LocalRuleSet {
		path := filepath.Join(dir, tag+".json")
		write(path, "old."+tag)
		s, err := NewLocalRuleSet(ctx, logger, tag, option.RuleSet{Type: C.RuleSetTypeLocal, Format: C.RuleSetFormatSource, LocalOptions: option.LocalRuleSet{Path: path}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		return s
	}
	a, b := load("flag-a"), load("node-direct")
	if a.watcher != nil || b.watcher != nil || a.sharedWatcher == nil || a.sharedWatcher != b.sharedWatcher {
		t.Fatal("source files did not share a watcher")
	}
	if err := a.StartContext(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := b.StartContext(ctx, nil); err != nil {
		t.Fatal(err)
	}
	await := func(set *LocalRuleSet, domain string) {
		t.Helper()
		end := time.Now().Add(2 * time.Second)
		for time.Now().Before(end) {
			if set.Match(&adapter.InboundContext{Domain: domain}) {
				return
			}
			time.Sleep(time.Millisecond * 10)
		}
		t.Fatal("atomic source update did not apply")
	}
	write(filepath.Join(dir, "flag-a.json"), "new.flag-a")
	await(a, "new.flag-a")
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "node-direct.json"), "new.node-direct")
	await(b, "new.node-direct")
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if len(a.sharedWatcher.sets) != 0 {
		t.Fatal("closed sets remained registered")
	}
}
