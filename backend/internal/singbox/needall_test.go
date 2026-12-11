package singbox

import (
	"strings"
	"testing"
)

func TestNeedAllSourceFor(t *testing.T) {
	w, err := needAllSourceFor(true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(w), "0.0.0.0/0") || !strings.Contains(string(w), "::/0") {
		t.Fatalf("whitelist 的 need-all 只该有 ::/0:%s", w)
	}
	b, err := needAllSourceFor(false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "0.0.0.0/0") || !strings.Contains(string(b), "::/0") {
		t.Fatalf("blacklist 的 need-all 该是 0/0 + ::/0:%s", b)
	}
}
