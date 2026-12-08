//go:build linux

package openbox

import (
	"net/netip"
	"os"
	"sync"
	"time"

	"github.com/sagernet/nftables"
)

type directAnswerWriter struct {
	access    sync.Mutex
	flagPath  string
	statePath string
	// 开关文件的内容:面板换钥匙(清空过集合)时这里对不上,写过的记录作废
	flagKey string
	conn    *nftables.Conn
	set4    *nftables.Set
	set6    *nftables.Set
	// 写过的地址 → 集合里那个元素的到期时间。同一地址在有效期还剩一半以上时不重写;剩得不多了就删了重加
	// (nft 对已存在的元素再加一次不会刷新超时)
	added map[netip.Addr]time.Time
}

func newDirectAnswerWriter(flagPath string) *directAnswerWriter {
	w := &directAnswerWriter{flagPath: flagPath}
	if flagPath != "" {
		w.statePath = DirectAnswerStatePath(flagPath)
	}
	return w
}

var directAnswers = newDirectAnswerWriter(os.Getenv(DirectAnswerFlagEnv))

// DirectAnswersEnabled:内核启动时带了开关文件的路径(Open-Box 的服务脚本会带)
func DirectAnswersEnabled() bool { return directAnswers.flagPath != "" }

// syncFlagLocked 读开关文件:不在 → 关着(记录作废);内容变了 → 面板换过钥匙(期间清空过集合),记录作废
func (w *directAnswerWriter) syncFlagLocked() bool {
	data, err := os.ReadFile(w.flagPath)
	if err != nil {
		w.added = nil
		w.flagKey = ""
		return false
	}
	key := string(data)
	if w.added == nil || key != w.flagKey {
		w.flagKey = key
		w.added = make(map[netip.Addr]time.Time)
	}
	return true
}

type directAnswerItem struct {
	addr    netip.Addr
	timeout time.Duration
}

// RecordDirectAnswers 把直连侧应答里、入口本来会送进内核的地址写进放行集合。同步执行,调用方拿到返回值之后
// 再把应答交给客户端。返回写进去的地址个数
func RecordDirectAnswers(answers []DirectAnswer) (int, error) {
	w := directAnswers
	if w.flagPath == "" || len(answers) == 0 {
		return 0, nil
	}
	// 先挑出入口会送进内核的地址:大多数应答一个都没有,不用去读开关文件
	candidates := make([]DirectAnswer, 0, len(answers))
	for _, answer := range answers {
		addr := answer.Addr.Unmap()
		if IsBypassableAddress(addr) && WouldEnterKernel(addr) {
			candidates = append(candidates, DirectAnswer{Addr: addr, TTL: answer.TTL})
		}
	}
	if len(candidates) == 0 {
		return 0, nil
	}
	w.access.Lock()
	defer w.access.Unlock()
	if !w.syncFlagLocked() {
		return 0, nil
	}
	now := time.Now()
	items := make([]directAnswerItem, 0, len(candidates))
	seen := make(map[netip.Addr]bool, len(candidates))
	for _, answer := range candidates {
		if seen[answer.Addr] {
			continue
		}
		seen[answer.Addr] = true
		timeout := DirectAnswerTimeout(answer.TTL)
		if expiry, loaded := w.added[answer.Addr]; loaded && expiry.Sub(now) > timeout/2 {
			continue
		}
		items = append(items, directAnswerItem{addr: answer.Addr, timeout: timeout})
	}
	return w.writeLocked(items, now)
}

// RestoreDirectAnswers 在内核装好入口规则之后调一次:把上一个内核留下的存档按剩余时间写回集合,读完就删。
// 钥匙对不上(分流设置改过 / 站点集从直连切到代理过)、此刻入口不会送进内核的地址都不恢复
func RestoreDirectAnswers() (int, error) {
	w := directAnswers
	if w.flagPath == "" {
		return 0, nil
	}
	w.access.Lock()
	defer w.access.Unlock()
	data, err := os.ReadFile(w.statePath)
	if err != nil {
		return 0, nil
	}
	_ = os.Remove(w.statePath)
	if !w.syncFlagLocked() {
		return 0, nil
	}
	now := time.Now()
	var items []directAnswerItem
	for addr, expiry := range restorableEntries(data, w.flagKey, now) {
		if WouldEnterKernel(addr) {
			items = append(items, directAnswerItem{addr: addr, timeout: expiry.Sub(now)})
		}
	}
	return w.writeLocked(items, now)
}

// SaveDirectAnswers 在内核退出时调:把还没到期的元素写进存档(开关关着就删掉存档)
func SaveDirectAnswers() error {
	w := directAnswers
	if w.flagPath == "" {
		return nil
	}
	w.access.Lock()
	defer w.access.Unlock()
	if !w.syncFlagLocked() || len(w.added) == 0 {
		_ = os.Remove(w.statePath)
		return nil
	}
	data, err := encodeDirectAnswerState(w.flagKey, time.Now(), w.added)
	if err != nil {
		return err
	}
	tmp := w.statePath + ".tmp"
	if err = os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, w.statePath)
}

// ResetDirectAnswers is called with the DNS rule publisher locked. Late answers
// from an older generation are discarded, so they cannot refill the cleared set.
func ResetDirectAnswers() error {
	w := directAnswers
	if w.flagPath == "" {
		return nil
	}
	w.access.Lock()
	defer w.access.Unlock()
	if !w.syncFlagLocked() {
		return nil
	}
	if err := w.flushLocked(nil, nil, nil, nil); err != nil {
		return err
	}
	w.conn.FlushSet(w.set4)
	w.conn.FlushSet(w.set6)
	if err := w.conn.Flush(); err != nil {
		w.conn, w.set4, w.set6 = nil, nil, nil
		return err
	}
	w.added = make(map[netip.Addr]time.Time)
	_ = os.Remove(w.statePath)
	return nil
}

// PruneDirectAnswers 在入口名单(tun 的 route_address_set / route_exclude_address_set)变过之后调:站点集从代理 /
// 拒绝切回直连时,它的 geoip 离开了进内核名单,这些地址入口本来就放行,留在放行集合里只会多打 0x2024——多 WAN 的
// mwan3 就选不了线,而元素最长要活一天。删掉此刻不会进内核的,返回删了几个。
// 面板翻面时先写要进内核的、最后才把离开的那几份换成占位(panel/server/system/flip-files.mjs 的 applyFlipDiff),
// 中途不会把还该放行的删掉;从直连切到代理 / 拒绝的方向由面板换钥匙、整个清空
func PruneDirectAnswers() (int, error) {
	w := directAnswers
	if w.flagPath == "" {
		return 0, nil
	}
	w.access.Lock()
	defer w.access.Unlock()
	if len(w.added) == 0 || !w.syncFlagLocked() {
		return 0, nil
	}
	prune := directAnswersToPrune(w.added, time.Now(), WouldEnterKernel)
	if len(prune) == 0 {
		return 0, nil
	}
	var del4, del6 []nftables.SetElement
	for _, addr := range prune {
		element := nftables.SetElement{Key: addrKey(addr)}
		if addr.Is4() {
			del4 = append(del4, element)
		} else {
			del6 = append(del6, element)
		}
	}
	if err := w.flushLocked(del4, nil, del6, nil); err != nil {
		// 一批里有已经不在的(刚好到期)整批会被拒:逐个删,不在的跳过
		w.conn, w.set4, w.set6 = nil, nil, nil
		for _, addr := range prune {
			element := []nftables.SetElement{{Key: addrKey(addr)}}
			var one error
			if addr.Is4() {
				one = w.flushLocked(element, nil, nil, nil)
			} else {
				one = w.flushLocked(nil, nil, element, nil)
			}
			if one != nil {
				w.conn, w.set4, w.set6 = nil, nil, nil
			}
		}
	}
	for _, addr := range prune {
		delete(w.added, addr)
	}
	return len(prune), nil
}

// writeLocked 把一批地址写进集合:我们记着还在的先删再加(刷新超时),其余直接加。返回写进去的个数
func (w *directAnswerWriter) writeLocked(items []directAnswerItem, now time.Time) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}
	var add4, add6, del4, del6 []nftables.SetElement
	for _, item := range items {
		key := addrKey(item.addr)
		element := nftables.SetElement{Key: key, Timeout: item.timeout}
		refresh := false
		if expiry, loaded := w.added[item.addr]; loaded && expiry.After(now) {
			refresh = true
		}
		if item.addr.Is4() {
			if refresh {
				del4 = append(del4, nftables.SetElement{Key: key})
			}
			add4 = append(add4, element)
		} else {
			if refresh {
				del6 = append(del6, nftables.SetElement{Key: key})
			}
			add6 = append(add6, element)
		}
	}
	err := w.flushLocked(del4, add4, del6, add6)
	if err != nil && len(del4)+len(del6) > 0 {
		// 要刷新的元素已经不在(面板清过集合、或者刚好到期):只加
		err = w.flushLocked(nil, add4, nil, add6)
	}
	if err != nil {
		w.conn, w.set4, w.set6 = nil, nil, nil
		return 0, err
	}
	for _, item := range items {
		w.added[item.addr] = now.Add(item.timeout)
	}
	if len(w.added) > 50000 {
		for addr, expiry := range w.added {
			if !expiry.After(now) {
				delete(w.added, addr)
			}
		}
	}
	return len(items), nil
}

func addrKey(addr netip.Addr) []byte {
	if addr.Is4() {
		key := addr.As4()
		return key[:]
	}
	key := addr.As16()
	return key[:]
}

func (w *directAnswerWriter) flushLocked(del4, add4, del6, add6 []nftables.SetElement) error {
	if w.conn == nil {
		conn, err := nftables.New()
		if err != nil {
			return err
		}
		table := &nftables.Table{Name: DirectAnswerTable, Family: nftables.TableFamilyINet}
		set4, err := conn.GetSetByName(table, DirectAnswerSet4)
		if err != nil {
			return err
		}
		set6, err := conn.GetSetByName(table, DirectAnswerSet6)
		if err != nil {
			return err
		}
		w.conn, w.set4, w.set6 = conn, set4, set6
	}
	if len(del4) > 0 {
		if err := w.conn.SetDeleteElements(w.set4, del4); err != nil {
			return err
		}
	}
	if len(add4) > 0 {
		if err := w.conn.SetAddElements(w.set4, add4); err != nil {
			return err
		}
	}
	if len(del6) > 0 {
		if err := w.conn.SetDeleteElements(w.set6, del6); err != nil {
			return err
		}
	}
	if len(add6) > 0 {
		if err := w.conn.SetAddElements(w.set6, add6); err != nil {
			return err
		}
	}
	return w.conn.Flush()
}
