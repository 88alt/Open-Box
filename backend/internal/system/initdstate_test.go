package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 只写 config.meta.json:三个接管状态文件归 DNSTakeover 管,这里不能删(删了开机就重放不出来)。
func TestInitdDNSStatePrepareKeepsTakeoverFiles(t *testing.T) {
	etc, data := t.TempDir(), t.TempDir()
	s := &InitdDNSState{ConfigDir: etc, DataDir: data}
	for _, n := range []string{"dnsmasq-takeover.txt", "dnsmasq-forward.conf", "dnsmasq-backup.txt"} {
		if err := os.WriteFile(filepath.Join(data, n), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, mode := range []string{"dnsmasq", "hijack"} {
		if err := s.Prepare(context.Background(), mode); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		b, _ := os.ReadFile(filepath.Join(etc, initdMetaFile))
		if !strings.Contains(string(b), `"dnsMode":"`+mode+`"`) {
			t.Errorf("config.meta.json = %s", b)
		}
		for _, n := range []string{"dnsmasq-takeover.txt", "dnsmasq-forward.conf", "dnsmasq-backup.txt"} {
			if _, err := os.Stat(filepath.Join(data, n)); err != nil {
				t.Errorf("%s 模式不该动 %s: %v", mode, n, err)
			}
		}
	}
}
