// Package openbox 是 Open-Box 打进内核的两处小功能(open-box-patch/README.md 的 tcp10):
//
//   - 直连应答放行:内核 DNS 直连侧(dns-direct)的应答,在回给客户端之前同步写进 Open-Box 的入口放行集合
//     (inet openbox 表的 direct_answered4 / 6)。以前是面板盯内核日志、事后再写,客户端拿到地址立刻去连,
//     第一条连接总抢在写入之前,被入口按 IP(geoip-cloudflare 之类的「进内核」名单)拉进内核——按域名访问的
//     连接也就被 IP 名单判了。现在写完才放应答出去。只写「本来会被入口送进内核」的地址:tun 的
//     route_address_set 里有、route_exclude_address_set 里没有的;别的地址入口本来就放行,不用打标记(打了
//     反而让双 WAN 的 mwan3 选不了线)。开关是一个文件(环境变量 OPENBOX_DIRECT_ANSWER_FLAG 指向它):面板在
//     入口白名单模式时建、别的模式删,内核每次写之前看一眼。
//   - 连接跟踪清理:内核启动(auto_redirect 装规则之前)删掉系统连接跟踪表里带 tun 标记的记录——上一个内核
//     送进 tun 的连接,重启后照旧按旧标记进 tun、不看新名单,UDP 保活流量永远不过期;Clash API 关一条连接时
//     删掉它那条记录,关全部连接时删掉所有带 tun 标记的记录,下一个包按此刻的入口规则重新判。
package openbox

import (
	"encoding/json"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go4.org/netipx"
)

const (
	// DirectAnswerFlagEnv 指向开关文件;没设这个环境变量时整个功能不启用,内核行为和上游一样
	DirectAnswerFlagEnv = "OPENBOX_DIRECT_ANSWER_FLAG"
	DirectAnswerTable   = "openbox"
	DirectAnswerSet4    = "direct_answered4"
	DirectAnswerSet6    = "direct_answered6"
	// 面板生成的直连侧解析器:dns-direct,配了备用上游时竞速用 dns-direct__alt1 ……
	DirectTransportTag = "dns-direct"
	// 集合元素的超时:按应答的 TTL,至少 15 分钟(短 TTL 也别频繁掉出集合),最多 24 小时——终端按 TTL 缓存解析结果
	// (Windows 默认最多缓存一天),元素要和缓存活得一样久,不然缓存还在、元素先到期,连接又被拉进内核(tcp11 之前
	// 上限是 2 小时,正式路由器上 a.nel.cloudflare.com 的 TTL 是 13 小时)。和面板 system/direct-answer-bypass.mjs 的
	// elementTimeoutSec 一致
	DirectAnswerMinTimeout = 15 * time.Minute
	DirectAnswerMaxTimeout = 24 * time.Hour
	// 存档:内核退出时把还没到期的元素写进开关文件同目录的这个文件,下次启动装好入口规则后按剩余时间写回去、读完就删
	// (入口规则每次起内核都重建,集合是空的;终端手里的缓存地址却还能用很久,不存档的话重启后这些连接全进内核)
	DirectAnswerStateName = "direct-answer.state"
	// sing-tun 的 auto_redirect 输入标记(送进 tun 的连接在连接跟踪上记这个值)
	DefaultTunInputMark uint32 = 0x2023
)

// IsDirectTransport:这台解析器是不是面板生成的直连侧解析器
func IsDirectTransport(tag string) bool {
	return tag == DirectTransportTag || strings.HasPrefix(tag, DirectTransportTag+"__")
}

// DirectAnswerTimeout:按应答的 TTL 算集合元素的超时
func DirectAnswerTimeout(ttl uint32) time.Duration {
	timeout := time.Duration(ttl) * time.Second
	if timeout < DirectAnswerMinTimeout {
		return DirectAnswerMinTimeout
	}
	if timeout > DirectAnswerMaxTimeout {
		return DirectAnswerMaxTimeout
	}
	return timeout
}

// 私网 / 回环 / 组播 / 运营商内网 / 基准测试段(FakeIP 在这里):不是「直连站的公网地址」,入口本来就不送进内核
var skipPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("255.255.255.255/32"),
}

// IsBypassableAddress:可以写进放行集合的地址
func IsBypassableAddress(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsUnspecified() || addr.IsLoopback() || addr.IsMulticast() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsPrivate() {
		return false
	}
	for _, prefix := range skipPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}

type routeSets struct {
	include []*netipx.IPSet
	exclude []*netipx.IPSet
}

var currentRouteSets atomic.Pointer[routeSets]

// SetRouteAddressSets 由 tun 入站在装好 / 更新 auto_redirect 的名单时登记。include 为空 = tun 没设 route_address_set,
// 全部地址都进内核;exclude 为空 = 没有旁路名单。tcp12 起两个都空也照样登记(以前当成「没有 auto_redirect」);
// tun 关了用 ClearRouteAddressSets
func SetRouteAddressSets(include []*netipx.IPSet, exclude []*netipx.IPSet) {
	currentRouteSets.Store(&routeSets{
		include: append([]*netipx.IPSet(nil), include...),
		exclude: append([]*netipx.IPSet(nil), exclude...),
	})
}

// ClearRouteAddressSets:tun 关了 / 没有 auto_redirect 了,之后谁也不算进内核
func ClearRouteAddressSets() { currentRouteSets.Store(nil) }

func containsAddr(sets []*netipx.IPSet, addr netip.Addr) bool {
	for _, set := range sets {
		if set != nil && set.Contains(addr) {
			return true
		}
	}
	return false
}

// WouldEnterKernel:入口此刻会不会把发往这个地址的连接送进内核。和 sing-tun 的 nft 规则同一个判法:
// 设了 route_address_set 时不在里面的直接放行,在 route_exclude_address_set 里的也放行。没设 route_address_set
// = 全部进内核,只看旁路名单(tcp11 把空的 include 当成「都不进」,tcp12 改成和 sing-tun 一致)。面板生成的配置
// 开 auto_redirect 时总带 route_address_set,黑名单入口里那份 obflip-need-all 是 0.0.0.0/0 + ::/0,碰不到这个差别;
// 这里是防别的配置写法。没登记过就当不会
func WouldEnterKernel(addr netip.Addr) bool {
	sets := currentRouteSets.Load()
	if sets == nil {
		return false
	}
	addr = addr.Unmap()
	if len(sets.include) > 0 && !containsAddr(sets.include, addr) {
		return false
	}
	return !containsAddr(sets.exclude, addr)
}

var tunInputMark atomic.Uint32

// SetTunInputMark 由 tun 入站登记它实际用的输入标记
func SetTunInputMark(mark uint32) { tunInputMark.Store(mark) }

// TunInputMark:送进 tun 的连接在连接跟踪上的标记
func TunInputMark() uint32 {
	if mark := tunInputMark.Load(); mark != 0 {
		return mark
	}
	return DefaultTunInputMark
}

// DirectAnswer:一条应答记录里的地址和它的 TTL
type DirectAnswer struct {
	Addr netip.Addr
	TTL  uint32
}

// DirectAnswerStatePath:存档文件的路径(和开关文件同目录)
func DirectAnswerStatePath(flagPath string) string {
	return filepath.Join(filepath.Dir(flagPath), DirectAnswerStateName)
}

type directAnswerState struct {
	// 写存档时开关文件的内容。面板在分流设置改过、站点集从直连切到代理 / 拒绝时会换一把钥匙(同时清空集合),
	// 钥匙对不上的存档不恢复
	Key     string              `json:"key"`
	SavedAt int64               `json:"savedAt"`
	Entries []directAnswerEntry `json:"entries"`
}

type directAnswerEntry struct {
	Addr    string `json:"addr"`
	Expires int64  `json:"expires"`
}

func encodeDirectAnswerState(key string, now time.Time, added map[netip.Addr]time.Time) ([]byte, error) {
	state := directAnswerState{Key: key, SavedAt: now.Unix()}
	for addr, expiry := range added {
		if expiry.Sub(now) >= time.Minute {
			state.Entries = append(state.Entries, directAnswerEntry{Addr: addr.String(), Expires: expiry.Unix()})
		}
	}
	return json.Marshal(state)
}

// restorableEntries:存档里此刻还能恢复的地址和到期时间。钥匙对不上、存档时间比现在还晚(刚开机、时钟还没对上)、
// 剩不到一分钟的都不要;剩余时间超过上限的按上限算
func restorableEntries(data []byte, key string, now time.Time) map[netip.Addr]time.Time {
	var state directAnswerState
	if json.Unmarshal(data, &state) != nil || state.Key != key || state.SavedAt > now.Unix()+60 {
		return nil
	}
	out := make(map[netip.Addr]time.Time, len(state.Entries))
	for _, entry := range state.Entries {
		addr, err := netip.ParseAddr(entry.Addr)
		if err != nil || !IsBypassableAddress(addr) {
			continue
		}
		expiry := time.Unix(entry.Expires, 0)
		remaining := expiry.Sub(now)
		if remaining < time.Minute {
			continue
		}
		if remaining > DirectAnswerMaxTimeout {
			expiry = now.Add(DirectAnswerMaxTimeout)
		}
		out[addr.Unmap()] = expiry
	}
	return out
}

// directAnswersToPrune:放行记录里此刻入口已经不会送进内核的地址(站点集从代理 / 拒绝切回直连,它的 geoip 离开了
// 进内核名单)。已经到期的顺手从记录里删掉、不算在内;要删的由调用方删完集合元素再从记录里删
func directAnswersToPrune(added map[netip.Addr]time.Time, now time.Time, entersKernel func(netip.Addr) bool) []netip.Addr {
	var prune []netip.Addr
	for addr, expiry := range added {
		if !expiry.After(now) {
			delete(added, addr)
			continue
		}
		if !entersKernel(addr) {
			prune = append(prune, addr)
		}
	}
	return prune
}

const (
	directAnswerFlagCacheTTL = time.Second
	directAnswerNFTBackoff   = 5 * time.Second
)

type directAnswerItem struct {
	addr    netip.Addr
	timeout time.Duration
}

// directAnswerCore holds platform-independent flag caching, deduplication,
// NFT failure backoff, and reset-epoch TOCTOU validation shared by the Linux
// nftables writer and cross-platform unit tests.
type directAnswerCore struct {
	access    sync.Mutex
	flagPath  string
	statePath string
	// 开关文件的内容:面板换钥匙(清空过集合)时这里对不上,写过的记录作废
	flagKey         string
	flagCheckedAt   time.Time
	flagEnabled     bool
	nftBackoffUntil time.Time
	lastNFTErr      error
	resetEpoch      atomic.Uint64
	// 写过的地址 → 集合里那个元素的到期时间。同一地址在有效期还剩一半以上时不重写;剩得不多了就删了重加
	// (nft 对已存在的元素再加一次不会刷新超时)
	added map[netip.Addr]time.Time
}

func newDirectAnswerCore(flagPath string) *directAnswerCore {
	c := &directAnswerCore{}
	c.init(flagPath)
	return c
}

func (c *directAnswerCore) init(flagPath string) {
	c.flagPath = flagPath
	if flagPath != "" {
		c.statePath = DirectAnswerStatePath(flagPath)
	}
}

func (c *directAnswerCore) epoch() uint64 {
	return c.resetEpoch.Load()
}

// syncFlagLocked 读开关文件:不在 → 关着(记录作废);内容变了 → 面板换过钥匙(期间清空过集合),记录作废。
// 热路径(force=false)带 1s TTL 缓存,避免每条 DNS 应答都同步读盘;控制面(force=true)强制读最新状态。
func (c *directAnswerCore) syncFlagLocked(now time.Time, force bool, readFile func(string) ([]byte, error)) bool {
	if !force && !c.flagCheckedAt.IsZero() && !now.Before(c.flagCheckedAt) && now.Sub(c.flagCheckedAt) < directAnswerFlagCacheTTL {
		return c.flagEnabled
	}
	data, err := readFile(c.flagPath)
	c.flagCheckedAt = now
	if err != nil {
		c.flagEnabled = false
		c.added = nil
		c.flagKey = ""
		c.nftBackoffUntil = time.Time{}
		c.lastNFTErr = nil
		return false
	}
	key := string(data)
	if c.added == nil || key != c.flagKey {
		c.flagKey = key
		c.added = make(map[netip.Addr]time.Time)
		c.nftBackoffUntil = time.Time{}
		c.lastNFTErr = nil
	}
	c.flagEnabled = true
	return true
}

func (c *directAnswerCore) pendingItemsLocked(items []directAnswerItem, candidates []DirectAnswer, now time.Time) []directAnswerItem {
	var seen map[netip.Addr]bool
	if len(candidates) > 8 {
		seen = make(map[netip.Addr]bool, len(candidates))
	}
	for _, answer := range candidates {
		if seen != nil {
			if seen[answer.Addr] {
				continue
			}
			seen[answer.Addr] = true
		} else {
			dup := false
			for _, prev := range items {
				if prev.addr == answer.Addr {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
		}
		timeout := DirectAnswerTimeout(answer.TTL)
		if expiry, loaded := c.added[answer.Addr]; loaded && expiry.Sub(now) > timeout/2 {
			continue
		}
		items = append(items, directAnswerItem{addr: answer.Addr, timeout: timeout})
	}
	return items
}

func (c *directAnswerCore) commitWriteLocked(items []directAnswerItem, now time.Time, err error) (int, error) {
	if err != nil {
		c.nftBackoffUntil = now.Add(directAnswerNFTBackoff)
		c.lastNFTErr = err
		return 0, err
	}
	c.nftBackoffUntil = time.Time{}
	c.lastNFTErr = nil
	for _, item := range items {
		c.added[item.addr] = now.Add(item.timeout)
	}
	if len(c.added) > 50000 {
		for addr, expiry := range c.added {
			if !expiry.After(now) {
				delete(c.added, addr)
			}
		}
	}
	return len(items), nil
}

func (c *directAnswerCore) recordWith(
	answers []DirectAnswer,
	now time.Time,
	epoch uint64,
	checkEpoch bool,
	readFile func(string) ([]byte, error),
	flush func(items []directAnswerItem, now time.Time) error,
) (int, error) {
	if c.flagPath == "" || len(answers) == 0 {
		return 0, nil
	}
	// 先挑出入口会送进内核的地址:大多数应答一个都没有,不用去抢锁或读开关文件
	var candBuf [8]DirectAnswer
	candidates := candBuf[:0]
	for _, answer := range answers {
		addr := answer.Addr.Unmap()
		if IsBypassableAddress(addr) && WouldEnterKernel(addr) {
			candidates = append(candidates, DirectAnswer{Addr: addr, TTL: answer.TTL})
		}
	}
	if len(candidates) == 0 {
		return 0, nil
	}
	c.access.Lock()
	defer c.access.Unlock()
	if checkEpoch && c.resetEpoch.Load() != epoch {
		return 0, nil
	}
	// 1s TTL 缓存保护下绝不每包读盘；超过 1s 最多重读一次以感知面板换钥匙/清空集合
	if !c.syncFlagLocked(now, false, readFile) {
		return 0, nil
	}
	// 优先过滤已在 added 中且剩余有效期超过一半的地址，全命中时直接返回不做 netlink
	var itemBuf [8]directAnswerItem
	items := c.pendingItemsLocked(itemBuf[:0], candidates, now)
	if len(items) == 0 {
		return 0, nil
	}
	if !c.nftBackoffUntil.IsZero() && now.Before(c.nftBackoffUntil) {
		return 0, c.lastNFTErr
	}
	return c.commitWriteLocked(items, now, flush(items, now))
}
