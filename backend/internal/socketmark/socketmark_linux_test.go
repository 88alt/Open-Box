//go:build linux

package socketmark

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirstNameserver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolv.conf")
	content := "# comment\nnameserver 127.0.0.1\nnameserver ::1\nsearch lan\nnameserver 223.5.5.5\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := firstNameserver(path); got != "223.5.5.5" {
		t.Fatalf("firstNameserver=%q, want 223.5.5.5", got)
	}
	if err := os.WriteFile(path, []byte("nameserver 127.0.0.1\nnameserver ::1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := firstNameserver(path); got != "" {
		t.Fatalf("loopback-only firstNameserver=%q, want empty", got)
	}
}

func TestNewDialerMarksSocket(t *testing.T) {
	if NewDialer().Control == nil {
		t.Fatal("Linux 上 NewDialer 应设置 SO_MARK")
	}
}
