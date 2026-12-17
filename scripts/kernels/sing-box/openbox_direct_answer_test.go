package openbox

import (
	"errors"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go4.org/netipx"
)

func openboxTestSet(t *testing.T, prefixes ...string) *netipx.IPSet {
	t.Helper()
	var builder netipx.IPSetBuilder
	for _, prefix := range prefixes {
		builder.AddPrefix(netip.MustParsePrefix(prefix))
	}
	set, err := builder.IPSet()
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func TestOpenBoxDirectAnswerHelpers(t *testing.T) {
	for _, tag := range []string{"dns-direct", "dns-direct__alt1"} {
		if !IsDirectTransport(tag) {
			t.Fatalf("%s should be a direct transport", tag)
		}
	}
	for _, tag := range []string{"dns-directx", "dns-policy-0", "dns-fakeip", "dns-rewrite", ""} {
		if IsDirectTransport(tag) {
			t.Fatalf("%s should not be a direct transport", tag)
		}
	}
	// 按 TTL,至少 15 分钟、最多一天(a.nel.cloudflare.com 的 TTL 是 13 小时,以前 2 小时封顶,缓存还在元素先到期)
	if DirectAnswerTimeout(60) != 15*time.Minute || DirectAnswerTimeout(3600) != time.Hour ||
		DirectAnswerTimeout(47685) != 47685*time.Second || DirectAnswerTimeout(999999) != 24*time.Hour {
		t.Fatal("timeout clamp")
	}
	for _, addr := range []string{"104.21.17.131", "2606:4700::6810:1183"} {
		if !IsBypassableAddress(netip.MustParseAddr(addr)) {
			t.Fatalf("%s should be bypassable", addr)
		}
	}
	for _, addr := range []string{"192.168.3.9", "10.65.6.174", "100.64.1.1", "198.19.0.5", "198.18.0.1", "127.0.0.1", "224.0.0.251", "0.1.2.3", "fe80::1", "fd00::1", "::1"} {
		if IsBypassableAddress(netip.MustParseAddr(addr)) {
			t.Fatalf("%s should not be bypassable", addr)
		}
	}
}

func TestOpenBoxRouteSetMembership(t *testing.T) {
	ClearRouteAddressSets()
	if WouldEnterKernel(netip.MustParseAddr("104.21.17.131")) {
		t.Fatal("nothing registered: nothing enters the kernel")
	}
	// 没设 route_address_set(tcp12)= 全部进内核,只有旁路名单里的放行;两个都空也照样全部进内核
	SetRouteAddressSets(nil, []*netipx.IPSet{openboxTestSet(t, "1.0.1.0/24")})
	for addr, want := range map[string]bool{"8.8.8.8": true, "1.0.1.9": false, "2606:4700::1": true} {
		if got := WouldEnterKernel(netip.MustParseAddr(addr)); got != want {
			t.Fatalf("blacklist %s: got %v want %v", addr, got, want)
		}
	}
	SetRouteAddressSets(nil, nil)
	if !WouldEnterKernel(netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("blacklist without bypass sets: everything enters the kernel")
	}
	// 白名单模式:进内核名单 = 走代理的 geoip(这里用 Cloudflare 段)+ 全部 v6;旁路名单里挖掉一段
	SetRouteAddressSets(
		[]*netipx.IPSet{openboxTestSet(t, "104.16.0.0/13"), openboxTestSet(t, "::/0")},
		[]*netipx.IPSet{openboxTestSet(t, "104.21.0.0/24")},
	)
	defer ClearRouteAddressSets()
	cases := map[string]bool{
		"104.21.17.131":        true,  // 在进内核名单里:要写进放行集合
		"104.21.0.9":           false, // 旁路名单里:入口本来就放行
		"8.8.8.8":              false, // 不在进内核名单里:入口本来就放行
		"2606:4700::1":         true,
		"::ffff:104.21.17.131": true,
	}
	for addr, want := range cases {
		if got := WouldEnterKernel(netip.MustParseAddr(addr)); got != want {
			t.Fatalf("%s: got %v want %v", addr, got, want)
		}
	}
	SetTunInputMark(0)
	if TunInputMark() != DefaultTunInputMark {
		t.Fatal("default tun mark")
	}
	SetTunInputMark(0x3000)
	if TunInputMark() != 0x3000 {
		t.Fatal("registered tun mark")
	}
	SetTunInputMark(0)
}

func TestOpenBoxDirectAnswerState(t *testing.T) {
	if DirectAnswerStatePath("/opt/open-box/data/flip/direct-answer.on") != "/opt/open-box/data/flip/direct-answer.state" {
		t.Fatal("state path")
	}
	now := time.Unix(1790000000, 0)
	added := map[netip.Addr]time.Time{
		netip.MustParseAddr("35.190.80.1"):    now.Add(13 * time.Hour),
		netip.MustParseAddr("104.21.17.131"):  now.Add(10 * time.Minute),
		netip.MustParseAddr("172.67.197.237"): now.Add(30 * time.Second), // 剩不到一分钟:不存
		netip.MustParseAddr("2606:4700::1"):   now.Add(time.Hour),
	}
	data, err := encodeDirectAnswerState("v1 hash-a 1", now, added)
	if err != nil {
		t.Fatal(err)
	}
	// 同一把钥匙、过了 5 分钟重启:剩下的按原到期时间恢复
	later := now.Add(5 * time.Minute)
	got := restorableEntries(data, "v1 hash-a 1", later)
	want := map[string]time.Time{
		"35.190.80.1":   now.Add(13 * time.Hour),
		"104.21.17.131": now.Add(10 * time.Minute),
		"2606:4700::1":  now.Add(time.Hour),
	}
	if len(got) != len(want) {
		t.Fatalf("restorable: %v", got)
	}
	for addr, expiry := range want {
		if !got[netip.MustParseAddr(addr)].Equal(expiry) {
			t.Fatalf("%s: got %v want %v", addr, got[netip.MustParseAddr(addr)], expiry)
		}
	}
	// 快到期的(剩不到一分钟)不恢复
	if _, ok := restorableEntries(data, "v1 hash-a 1", now.Add(9*time.Minute+30*time.Second))[netip.MustParseAddr("104.21.17.131")]; ok {
		t.Fatal("almost expired entry restored")
	}
	// 面板换过钥匙(分流设置改过 / 站点集从直连切到代理过):一个都不恢复
	if restorableEntries(data, "v1 hash-b 2", later) != nil {
		t.Fatal("key mismatch must not restore")
	}
	// 存档时间比现在还晚(刚开机、时钟还没对上):不恢复
	if restorableEntries(data, "v1 hash-a 1", now.Add(-time.Hour)) != nil {
		t.Fatal("clock behind the save time must not restore")
	}
	// 坏数据、私网地址、超过上限的
	if restorableEntries([]byte("not json"), "v1 hash-a 1", later) != nil {
		t.Fatal("bad state")
	}
	odd, _ := encodeDirectAnswerState("k", now, map[netip.Addr]time.Time{
		netip.MustParseAddr("192.168.3.9"): now.Add(time.Hour),
		netip.MustParseAddr("8.8.8.8"):     now.Add(48 * time.Hour),
	})
	restored := restorableEntries(odd, "k", now)
	if len(restored) != 1 || !restored[netip.MustParseAddr("8.8.8.8")].Equal(now.Add(24*time.Hour)) {
		t.Fatalf("private dropped and cap applied: %v", restored)
	}
}

func TestOpenBoxDirectAnswerPrune(t *testing.T) {
	now := time.Unix(1790000000, 0)
	keep := netip.MustParseAddr("104.16.1.1")
	gone := netip.MustParseAddr("142.250.1.1")
	expired := netip.MustParseAddr("104.16.2.2")
	added := map[netip.Addr]time.Time{
		keep:    now.Add(time.Hour),
		gone:    now.Add(20 * time.Hour),
		expired: now.Add(-time.Second),
	}
	// 站点集切回直连:gone 所在的 geoip 离开了进内核名单
	prune := directAnswersToPrune(added, now, func(addr netip.Addr) bool { return addr != gone })
	if len(prune) != 1 || prune[0] != gone {
		t.Fatalf("prune: %v", prune)
	}
	if _, ok := added[expired]; ok {
		t.Fatal("expired entry must be dropped from the record")
	}
	if _, ok := added[keep]; !ok {
		t.Fatal("entry that still enters the kernel must stay")
	}
	if _, ok := added[gone]; !ok {
		t.Fatal("the writer removes pruned entries from the record after deleting the set elements")
	}
	// 和真正的入口名单一起用
	SetRouteAddressSets([]*netipx.IPSet{openboxTestSet(t, "104.16.0.0/13")}, nil)
	defer ClearRouteAddressSets()
	prune = directAnswersToPrune(added, now, WouldEnterKernel)
	if len(prune) != 1 || prune[0] != gone {
		t.Fatalf("prune with route sets: %v", prune)
	}
}

func TestOpenBoxDirectAnswerCacheBackoffAndEpochValidation(t *testing.T) {
	SetRouteAddressSets([]*netipx.IPSet{openboxTestSet(t, "104.16.0.0/13")}, nil)
	defer ClearRouteAddressSets()

	addrA := netip.MustParseAddr("104.21.17.131")
	addrB := netip.MustParseAddr("104.21.17.132")
	core := newDirectAnswerCore("/tmp/openbox-test-direct-answer.on")

	var flagReads atomic.Int32
	var flagMu sync.Mutex
	flagData := []byte("key-v1")
	var flagErr error
	readFlag := func(string) ([]byte, error) {
		flagReads.Add(1)
		flagMu.Lock()
		defer flagMu.Unlock()
		if flagErr != nil {
			return nil, flagErr
		}
		return append([]byte(nil), flagData...), nil
	}

	var flushCalls atomic.Int32
	var flushErr error
	flush := func(items []directAnswerItem, _ time.Time) error {
		flushCalls.Add(1)
		return flushErr
	}

	t0 := time.Unix(1790000000, 0)
	epoch0 := core.epoch()

	// 1. Initial write reads flag once, deduplicates candidates, and flushes once.
	n, err := core.recordWith([]DirectAnswer{
		{Addr: addrA, TTL: 60},
		{Addr: addrA, TTL: 60},
	}, t0, epoch0, true, readFlag, flush)
	if err != nil || n != 1 || flagReads.Load() != 1 || flushCalls.Load() != 1 {
		t.Fatalf("initial write: n=%d err=%v reads=%d flushes=%d", n, err, flagReads.Load(), flushCalls.Load())
	}

	// 2. Within 1s TTL, already-added IP (> half TTL remaining) performs 0 flag reads and 0 flushes.
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, t0.Add(500*time.Millisecond), epoch0, true, readFlag, flush)
	if err != nil || n != 0 || flagReads.Load() != 1 || flushCalls.Load() != 1 {
		t.Fatalf("cached hit within TTL: n=%d err=%v reads=%d flushes=%d", n, err, flagReads.Load(), flushCalls.Load())
	}

	// 3. Within 1s TTL, a new IP still skips reading the flag file and only flushes the new IP.
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}, {Addr: addrB, TTL: 60}}, t0.Add(800*time.Millisecond), epoch0, true, readFlag, flush)
	if err != nil || n != 1 || flagReads.Load() != 1 || flushCalls.Load() != 2 {
		t.Fatalf("new IP within flag TTL: n=%d err=%v reads=%d flushes=%d", n, err, flagReads.Load(), flushCalls.Load())
	}

	// 4. After 1s TTL, flag is re-checked once; unchanged key + all IPs still fresh => 0 flush.
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, t0.Add(2*time.Second), epoch0, true, readFlag, flush)
	if err != nil || n != 0 || flagReads.Load() != 2 || flushCalls.Load() != 2 {
		t.Fatalf("post-TTL hit: n=%d err=%v reads=%d flushes=%d", n, err, flagReads.Load(), flushCalls.Load())
	}

	// 5. Half-TTL expiry triggers refresh flush for addrA.
	halfLater := t0.Add(DirectAnswerMinTimeout/2 + time.Second)
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, halfLater, epoch0, true, readFlag, flush)
	if err != nil || n != 1 || flushCalls.Load() != 3 {
		t.Fatalf("half-TTL refresh: n=%d err=%v flushes=%d", n, err, flushCalls.Load())
	}

	// 6. ResetDirectAnswers increments resetEpoch: a late answer carrying old epoch0
	// MUST be discarded without reading flag, flushing netlink, or mutating added.
	core.access.Lock()
	core.resetEpoch.Add(1)
	core.added = make(map[netip.Addr]time.Time)
	core.access.Unlock()
	readsBefore := flagReads.Load()
	flushesBefore := flushCalls.Load()
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, halfLater.Add(10*time.Second), epoch0, true, readFlag, flush)
	if err != nil || n != 0 || flagReads.Load() != readsBefore || flushCalls.Load() != flushesBefore {
		t.Fatalf("stale epoch answer was not discarded: n=%d err=%v reads=%d->%d flushes=%d->%d",
			n, err, readsBefore, flagReads.Load(), flushesBefore, flushCalls.Load())
	}
	if len(core.added) != 0 {
		t.Fatalf("stale epoch polluted cleared added map: %v", core.added)
	}

	// 7. NFT flush failure triggers 5s backoff: retries within 5s skip netlink,
	// and recovery after 5s (or on flag key rotation) clears backoff.
	epoch1 := core.epoch()
	nftErr := errors.New("nft table missing")
	flushErr = nftErr
	failAt := halfLater.Add(20 * time.Second)
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, failAt, epoch1, true, readFlag, flush)
	if !errors.Is(err, nftErr) || n != 0 || flushCalls.Load() != flushesBefore+1 {
		t.Fatalf("initial nft failure: n=%d err=%v flushes=%d", n, err, flushCalls.Load())
	}
	// 2s later: still in 5s backoff => 0 extra flush calls, returns cached error.
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, failAt.Add(2*time.Second), epoch1, true, readFlag, flush)
	if !errors.Is(err, nftErr) || n != 0 || flushCalls.Load() != flushesBefore+1 {
		t.Fatalf("backoff did not suppress netlink retry: n=%d err=%v flushes=%d", n, err, flushCalls.Load())
	}
	// After 5s backoff expires and nft recovers: flush succeeds and clears backoff.
	flushErr = nil
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, failAt.Add(directAnswerNFTBackoff), epoch1, true, readFlag, flush)
	if err != nil || n != 1 || flushCalls.Load() != flushesBefore+2 {
		t.Fatalf("post-backoff recovery failed: n=%d err=%v flushes=%d", n, err, flushCalls.Load())
	}

	// 8. Flag key rotation after TTL resets added and forces re-recording.
	flagMu.Lock()
	flagData = []byte("key-v2")
	flagMu.Unlock()
	rotAt := failAt.Add(directAnswerNFTBackoff + 2*time.Second)
	n, err = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, rotAt, epoch1, true, readFlag, flush)
	if err != nil || n != 1 || flushCalls.Load() != flushesBefore+3 {
		t.Fatalf("flag key rotation did not reset cache: n=%d err=%v flushes=%d", n, err, flushCalls.Load())
	}

	// 9. Missing flag file disables recording and clears state.
	flagMu.Lock()
	flagErr = os.ErrNotExist
	flagMu.Unlock()
	n, err = core.recordWith([]DirectAnswer{{Addr: addrB, TTL: 60}}, rotAt.Add(2*time.Second), epoch1, true, readFlag, flush)
	if err != nil || n != 0 || core.added != nil {
		t.Fatalf("missing flag did not disable writer: n=%d err=%v added=%v", n, err, core.added)
	}

	// 10. Concurrent recordWith + epoch bumps stay race-free.
	flagMu.Lock()
	flagErr = nil
	flagData = []byte("key-v3")
	flagMu.Unlock()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				ep := core.epoch()
				_, _ = core.recordWith([]DirectAnswer{{Addr: addrA, TTL: 60}}, rotAt.Add(4*time.Second), ep, true, readFlag, func([]directAnswerItem, time.Time) error { return nil })
			}
		}()
	}
	for i := 0; i < 10; i++ {
		core.access.Lock()
		core.resetEpoch.Add(1)
		core.added = make(map[netip.Addr]time.Time)
		core.access.Unlock()
	}
	wg.Wait()
}
