package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitdDNSStatePrepare(t *testing.T) {
	etc, data := t.TempDir(), t.TempDir()
	stops := 0
	s := &InitdDNSState{ConfigDir: etc, DataDir: data, StopKernel: func(context.Context) error { stops++; return nil }}
	for _, n := range []string{"dnsmasq-takeover.txt", "dnsmasq-forward.conf", "dnsmasq-backup.txt"} {
		if err := os.WriteFile(filepath.Join(data, n), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Prepare(context.Background(), "dnsmasq"); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"dnsmasq-takeover.txt", "dnsmasq-forward.conf"} {
		if _, err := os.Stat(filepath.Join(data, n)); !os.IsNotExist(err) {
			t.Errorf("官方面板遗留的 %s 应删掉", n)
		}
	}
	if _, err := os.Stat(filepath.Join(data, "dnsmasq-backup.txt")); err != nil || stops != 0 {
		t.Errorf("dnsmasq 模式不能动备份、不停内核: %v stops=%d", err, stops)
	}
	b, _ := os.ReadFile(filepath.Join(etc, "config.meta.json"))
	if !strings.Contains(string(b), `"dnsMode":"dnsmasq"`) {
		t.Errorf("config.meta.json = %s", b)
	}
	if err := s.Prepare(context.Background(), "hijack"); err != nil || stops != 1 {
		t.Errorf("离开 dnsmasq 模式且有备份时要停一次内核让脚本还原: %v stops=%d", err, stops)
	}
}
