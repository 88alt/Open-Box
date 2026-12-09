package system

import (
	"os"
	"strings"
	"testing"
)

// shellFunc 从脚本里截出 shellFunc 的正文(到第一个独占一行的 } 为止)。
func shellFunc(t *testing.T, script, name string) string {
	t.Helper()
	start := strings.Index(script, "\n"+name+"() {\n")
	if start < 0 {
		t.Fatalf("init 脚本里找不到 %s()", name)
	}
	body := script[start+1:]
	if end := strings.Index(body, "\n}\n"); end >= 0 {
		body = body[:end]
	}
	return body
}

// 内核开机自接管(openbox_apply_takeover)改写 dnsmasq 的 uci 之前,必须先把用户此刻的 dnsmasq 设置
// 存进 dnsmasq-backup.txt —— 这份备份是 stop 清理与面板还原的**唯一**依据。
//
// 2026-12-09 .6 真机:接管之后 uci 里只剩 server=127.0.0.1#7853 + noresolv=1,而 data/ 下没有
// dnsmasq-backup.txt,于是内核一停 openbox_cleanup 什么也不做,整个局域网没有 DNS(就是「卸载完
// 路由器底层网络坏了」的那个现场)。根因是 f23fda96 把自研的 openbox_snapshot_dnsmasq 拿掉时,
// 连带删掉了上游这五行 —— 上游 462 / 509 的 init 脚本逐字相同,都有它。
//
// 这个测试钉两件事:备份块在(不能又被顺手删掉),且排在改写 uci 之前(顺序反了备份的是接管后的值)。
func TestInitdTakeoverSnapshotsBeforeRewritingUci(t *testing.T) {
	raw, err := os.ReadFile("../../../openwrt/initd/openbox")
	if err != nil {
		t.Fatalf("读 init 脚本失败:%v", err)
	}
	body := shellFunc(t, string(raw), "openbox_apply_takeover")

	guard := `if [ ! -f "$DNSMASQ_BACKUP" ]; then`
	snapshot := `uci -q show dhcp.@dnsmasq[0] > "$DNSMASQ_BACKUP"`
	rewrite := `uci -q delete dhcp.@dnsmasq[0].server`

	gi := strings.Index(body, guard)
	si := strings.Index(body, snapshot)
	ri := strings.Index(body, rewrite)
	if gi < 0 || si < 0 {
		t.Fatalf("openbox_apply_takeover 里没有「接管前先留底」的备份块(上游 462/509 都有,别删)")
	}
	if ri < 0 {
		t.Fatalf("openbox_apply_takeover 里找不到改写 dnsmasq 上游的那一步")
	}
	if !(gi < si && si < ri) {
		t.Errorf("备份必须排在改写 uci 之前(guard=%d snapshot=%d rewrite=%d)", gi, si, ri)
	}
}
