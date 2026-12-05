package system

import "testing"

func TestOtherUpstreams(t *testing.T) {
	d := &DNSTakeover{}
	got := d.otherUpstreams("no-resolv\nserver=127.0.0.1#7853\nserver=192.168.2.1\nserver=/lan/192.168.2.1\n# server=1.1.1.1\n")
	if len(got) != 1 || got[0] != "192.168.2.1" {
		t.Fatalf("只有内核以外的全局上游算数: %v", got)
	}
}
