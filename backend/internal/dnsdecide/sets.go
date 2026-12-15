package dnsdecide

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// setCacheTTL 是解码结果在进程内缓存的时长:对齐 462 ruleset-index.mjs 的 TTL_MS = 10 分钟,
// 过期就重新解一次(462 的 Map 不设条数上限,过期由 sweep 定时清)。var 是为了单测能调短。
var setCacheTTL = 10 * time.Minute

const (
	maxSetFile    = 64 << 20 // 规则集文件(.srs 或 .json)的大小上限
	maxSetJSON    = 128 << 20
	decodeTimeout = 60 * time.Second
	// defaultCacheBytes 是解码缓存的内存保险上限。实测 40 个规则集解出来的源码总量 3,270,945 字节
	// (约 3.12 MiB,最大一份 geosite-cn 2,605,266 字节),这里给 32 MiB 余量;超过时丢最久没用的。
	// 不是条数上限:缓存按「path+size+mtime」认,条数跟着配置里的规则集数走(通常 40 上下)。
	defaultCacheBytes = 32 << 20
)

// FileSets 按配置里 route.rule_set 登记的本地规则集(local,source / binary 两种格式)和内联规则集(inline)
// 回答 Sets。binary 格式靠 `sing-box rule-set decompile` 转成源码再读;remote 类型不联网取,按判断不了处理。
//
// 一个规则集只有在「所有规则都只含域名类条件」时才能完整判断;含有 IP、端口等条件的规则(例如 geoip-cn)
// 对一个只有域名的查询没法判断,没有别的规则命中时返回 ErrUnknownSet,不猜。
type FileSets struct {
	Defs    map[string]SetDef
	SingBox string // sing-box 可执行文件;空 = 从 PATH 找
	TmpDir  string

	// CacheBytes 是解码源码的内存保险上限(<=0 用 defaultCacheBytes)。测试里可以调小。
	CacheBytes int64
}

// 解码缓存是进程内共享的(对齐 462 ruleset-index.mjs 的模块级 Map):penetration、DNS 预测、AfterBuild 等
// 各自 new 的 FileSets 看同一份缓存,同一个 .srs 在 10 分钟 TTL 内只解一次。
var (
	setCacheMu    sync.Mutex
	setCacheItems []cacheItem // 最近用到的在末尾
	setCacheBytes int64       // 已缓存条目的解码源码总字节
	setSweepTimer *time.Timer // TTL 到点清过期条目的定时器(有缓存才挂)
	setSweepGen   uint64      // 定时器代次:resetSetCache 让已触发/排队中的旧回调失效
	setInflight   map[string]*inflightCall
)

// inflightCall 是同一份规则集文件正在解码时,其它查询等结果的把手(singleflight)。
type inflightCall struct {
	done chan struct{}
	m    *setMatcher
	err  error
}

// SetDef 是 route.rule_set 里的一项。
type SetDef struct {
	Type   string // local / inline / remote
	Format string // source / binary
	Path   string
	Rules  []any // inline 的规则
}

type cacheItem struct {
	path  string
	size  int64
	mod   int64
	at    time.Time
	bytes int64 // 解码出来的源码字节数(算内存上限)
	m     *setMatcher
	err   error // 解码 / 解析失败也缓存(462 ruleset-index.mjs:203 连 index===null 也记下)
}

// SetDefsFromConfig 取出 route.rule_set。
func SetDefsFromConfig(cfg map[string]any) map[string]SetDef {
	out := map[string]SetDef{}
	route, _ := cfg["route"].(map[string]any)
	list, _ := route["rule_set"].([]any)
	for _, e := range list {
		m, _ := e.(map[string]any)
		tag, _ := m["tag"].(string)
		if tag == "" {
			continue
		}
		d := SetDef{}
		d.Type, _ = m["type"].(string)
		d.Format, _ = m["format"].(string)
		d.Path, _ = m["path"].(string)
		d.Rules, _ = m["rules"].([]any)
		out[tag] = d
	}
	return out
}

// Match 实现 Sets,用 f.Defs 登记的规则集。
func (f *FileSets) Match(ctx context.Context, tag, domain string) (bool, error) {
	return f.match(ctx, f.Defs, tag, domain)
}

// Bind 返回一个用 defs 登记规则集的 Sets,和 f 共用解码缓存。每次预测都重读配置、规则集登记可能变,
// 但缓存按「文件路径 + 大小 + 修改时间」认,所以可以共用,也不用改 f.Defs(并发预测时不会互相踩)。
func (f *FileSets) Bind(defs map[string]SetDef) *Bound { return &Bound{f, defs} }

// Bound 是绑定了一份规则集登记的 FileSets:Match 按域名判断(实现 Sets),MatchIP 按目标 IP 判断。
type Bound struct {
	f    *FileSets
	defs map[string]SetDef
}

// Match 回答「这个规则集包含不包含这个域名」,见 FileSets。
func (b *Bound) Match(ctx context.Context, tag, domain string) (bool, error) {
	return b.f.match(ctx, b.defs, tag, domain)
}

// FlipFlagOn 回答热切换开关规则集(obflip-<id> / obflip-fallback)此刻是开还是关:开时文件里只有一条
// network [tcp, udp](flipFlagOnSource),关时只有一条永不命中的域名(flipFlagOffSource)。读不出来、配置里没有
// 这个集合、或者文件内容不是这两种形状,都回 ok=false(调用方按「不知道」处理,不猜)。
//
// 为什么要从文件判断而不是从档案判断:内核按文件走,翻面(api/deploy-runner.mjs 的 applyHotFlip 同位物)只改文件。
// 文件内容和内核此刻的实际行为是同一份事实。
func (b *Bound) FlipFlagOn(ctx context.Context, tag string) (on, ok bool) {
	def, has := b.defs[tag]
	if !has {
		return false, false
	}
	m, err := b.f.load(ctx, tag, def)
	if err != nil {
		return false, false
	}
	switch {
	case m.all:
		return true, true
	case m.off:
		return false, true
	}
	return false, false
}

// MatchIP 回答「这个规则集包含不包含这个 IP」。规则集里只含域名条件的规则对 IP(没有域名的连接)恒不命中;
// 只含 ip_cidr 的规则按网段判断;其余形状(logical、invert、域名和 IP 混在一条里、端口等)判断不了,
// 没有别的规则命中时返回 ErrUnknownSet,不猜。
func (b *Bound) MatchIP(ctx context.Context, tag string, ip netip.Addr) (bool, error) {
	def, ok := b.defs[tag]
	if !ok {
		return false, fmt.Errorf("%w: 配置里没有规则集 %s", ErrUnknownSet, tag)
	}
	m, err := b.f.load(ctx, tag, def)
	if err != nil {
		return false, err
	}
	if m.hasIP(ip) {
		return true, nil
	}
	if m.ipPartial {
		return false, fmt.Errorf("%w: %w: 规则集 %s 里有只看 IP 判断不了的规则", ErrUnknownSet, ErrSetPartial, tag)
	}
	return false, nil
}

func (f *FileSets) match(ctx context.Context, defs map[string]SetDef, tag, domain string) (bool, error) {
	def, ok := defs[tag]
	if !ok {
		return false, fmt.Errorf("%w: 配置里没有规则集 %s", ErrUnknownSet, tag)
	}
	m, err := f.load(ctx, tag, def)
	if err != nil {
		return false, err
	}
	if m.has(domain) {
		return true, nil
	}
	if m.partial {
		return false, fmt.Errorf("%w: %w: 规则集 %s 里有只看域名判断不了的规则", ErrUnknownSet, ErrSetPartial, tag)
	}
	return false, nil
}

func (f *FileSets) load(ctx context.Context, tag string, def SetDef) (*setMatcher, error) {
	switch def.Type {
	case "inline":
		return compile(def.Rules), nil
	case "local", "":
	default:
		return nil, fmt.Errorf("%w: 规则集 %s 是 %s 类型,不联网取", ErrUnknownSet, tag, def.Type)
	}
	if def.Path == "" {
		return nil, fmt.Errorf("%w: 规则集 %s 没有路径", ErrUnknownSet, tag)
	}
	fi, err := os.Stat(def.Path)
	if err != nil || !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: 规则集 %s 的文件读不到", ErrUnknownSet, tag)
	}
	if fi.Size() > maxSetFile {
		return nil, fmt.Errorf("%w: 规则集 %s 的文件太大", ErrUnknownSet, tag)
	}
	size, mod := fi.Size(), fi.ModTime().UnixNano()
	// 缓存按「路径 + 大小 + 修改时间」认,并受 10 分钟 TTL 约束(过期当没有);失败结果同样缓存。
	if m, cerr, ok := cacheGet(def.Path, size, mod); ok {
		return m, cerr
	}
	// 同一个文件被多个查询同时要:只解一次,其余等它的结果(singleflight)。462 是单线程隐式串行,Go 里要自己做。
	key := def.Path
	setCacheMu.Lock()
	if c := setInflight[key]; c != nil {
		setCacheMu.Unlock()
		<-c.done
		return c.m, c.err
	}
	if setInflight == nil {
		setInflight = map[string]*inflightCall{}
	}
	c := &inflightCall{done: make(chan struct{})}
	setInflight[key] = c
	setCacheMu.Unlock()

	m, cerr := f.decodeAndCompile(ctx, tag, def, size, mod)

	setCacheMu.Lock()
	delete(setInflight, key)
	setCacheMu.Unlock()
	c.m, c.err = m, cerr
	close(c.done)
	return m, cerr
}

// decodeAndCompile 读 / 解码规则集并编译成匹配器,结果(含失败)写进缓存。
func (f *FileSets) decodeAndCompile(ctx context.Context, tag string, def SetDef, size, mod int64) (*setMatcher, error) {
	var src []byte
	var err error
	if def.Format == "binary" || (def.Format == "" && strings.HasSuffix(def.Path, ".srs")) {
		src, err = f.decompile(ctx, tag, def.Path)
	} else {
		src, err = readLimited(def.Path, maxSetJSON)
	}
	var m *setMatcher
	if err == nil {
		var doc struct {
			Rules []any `json:"rules"`
		}
		if uerr := json.Unmarshal(src, &doc); uerr != nil {
			err = fmt.Errorf("%w: 规则集 %s 不是有效的规则集 JSON", ErrUnknownSet, tag)
		} else {
			m = compile(doc.Rules)
		}
	}
	cachePut(def.Path, size, mod, int64(len(src)), m, err, f.cacheLimit())
	return m, err
}

func (f *FileSets) decompile(ctx context.Context, tag, path string) ([]byte, error) {
	bin := f.SingBox
	if bin == "" {
		bin = "sing-box"
	}
	exe, err := exec.LookPath(bin)
	if err != nil {
		return nil, fmt.Errorf("%w: 没有 sing-box,解不开二进制规则集 %s", ErrUnknownSet, tag)
	}
	dir, err := os.MkdirTemp(f.TmpDir, "dnsdecide-*")
	if err != nil {
		return nil, fmt.Errorf("%w: 创建临时目录失败", ErrUnknownSet)
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "out.json")
	cctx, cancel := context.WithTimeout(ctx, decodeTimeout)
	defer cancel()
	var diag bytes.Buffer
	cmd := exec.CommandContext(cctx, exe, "rule-set", "decompile", "--output", out, path)
	cmd.Stdout, cmd.Stderr = &limited{b: &diag, max: 2048}, &limited{b: &diag, max: 2048}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: 解码规则集 %s 失败", ErrUnknownSet, tag)
	}
	return readLimited(out, maxSetJSON)
}

type limited struct {
	b   *bytes.Buffer
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	if room := l.max - l.b.Len(); room > 0 {
		if len(p) > room {
			l.b.Write(p[:room])
		} else {
			l.b.Write(p)
		}
	}
	return len(p), nil
}

func readLimited(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: 读不到 %s", ErrUnknownSet, filepath.Base(path))
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(b)) > max {
		return nil, fmt.Errorf("%w: %s 读不全或太大", ErrUnknownSet, filepath.Base(path))
	}
	return b, nil
}

func cacheGet(path string, size, mod int64) (*setMatcher, error, bool) {
	setCacheMu.Lock()
	defer setCacheMu.Unlock()
	for i, c := range setCacheItems {
		if c.path == path && c.size == size && c.mod == mod {
			if time.Since(c.at) >= setCacheTTL {
				dropCacheLocked(i)
				return nil, nil, false
			}
			// 挪到末尾(最久没用的在前,内存封顶时先丢它)
			copy(setCacheItems[i:], setCacheItems[i+1:])
			setCacheItems[len(setCacheItems)-1] = c
			return c.m, c.err, true
		}
	}
	return nil, nil, false
}

func dropCacheLocked(i int) {
	setCacheBytes -= setCacheItems[i].bytes
	setCacheItems = append(setCacheItems[:i], setCacheItems[i+1:]...)
}

func (f *FileSets) cacheLimit() int64 {
	if f.CacheBytes > 0 {
		return f.CacheBytes
	}
	return defaultCacheBytes
}

func cachePut(path string, size, mod, bytes int64, m *setMatcher, cerr error, limit int64) {
	setCacheMu.Lock()
	defer setCacheMu.Unlock()
	for i := range setCacheItems {
		if setCacheItems[i].path == path {
			dropCacheLocked(i)
			break
		}
	}
	setCacheItems = append(setCacheItems, cacheItem{path: path, size: size, mod: mod, at: time.Now(), bytes: bytes, m: m, err: cerr})
	setCacheBytes += bytes
	// 内存保险:超过封顶就丢最久没用到的(不是条数上限)
	for setCacheBytes > limit && len(setCacheItems) > 0 {
		dropCacheLocked(0)
	}
	scheduleSweepLocked()
}

// sweepExpired 清掉过期条目(462 的 sweepExpired):到点就放掉,只被查过一次的规则集不会一直占内存。
func (f *FileSets) sweepExpired() int {
	setCacheMu.Lock()
	defer setCacheMu.Unlock()
	sweepCacheLocked()
	return len(setCacheItems)
}

func sweepCacheLocked() {
	now := time.Now()
	out := setCacheItems[:0]
	for _, c := range setCacheItems {
		if now.Sub(c.at) < setCacheTTL {
			out = append(out, c)
		} else {
			setCacheBytes -= c.bytes
		}
	}
	setCacheItems = out
}

// scheduleSweepLocked 在有缓存且没挂定时器时挂一个 TTL+1s 的清理(462 的 scheduleSweep)。
func scheduleSweepLocked() {
	if setSweepTimer != nil || len(setCacheItems) == 0 {
		return
	}
	gen := setSweepGen
	setSweepTimer = time.AfterFunc(setCacheTTL+time.Second, func() {
		setCacheMu.Lock()
		defer setCacheMu.Unlock()
		if gen != setSweepGen {
			return
		}
		setSweepTimer = nil
		sweepCacheLocked()
		if len(setCacheItems) > 0 {
			scheduleSweepLocked()
		}
	})
}

// 下面是给单测看的只读视图(都加锁)。
func (f *FileSets) cacheLen() int {
	setCacheMu.Lock()
	defer setCacheMu.Unlock()
	return len(setCacheItems)
}

func (f *FileSets) cacheBytesUsed() int64 {
	setCacheMu.Lock()
	defer setCacheMu.Unlock()
	return setCacheBytes
}

func (f *FileSets) sweepTimerActive() bool {
	setCacheMu.Lock()
	defer setCacheMu.Unlock()
	return setSweepTimer != nil
}

// setMatcher 是一个规则集里「只含域名类条件」的规则合在一起的匹配器;partial 为真表示还有判断不了的规则。
type setMatcher struct {
	// raw 是规则集源码里的规则原文(内联规则集就是配置里写的那几条),ListEntries 拿它列全部条目。
	raw     []any
	exact   map[string]struct{}
	suffix  []string
	keyword []string
	regex   []*regexp.Regexp
	partial bool
	// all 为真表示有一条规则对任何 TCP / UDP 连接都成立(只写了 network: [tcp, udp]):热切换开关「开」时落盘的内容就是这个,
	// 见 singbox 的 flipFlagOnSource。命中它的规则集对任何域名、任何 IP 都算包含。
	all bool
	// off 为真表示规则集只有「永不命中的那条占位域名」(热切换开关「关」时落盘的内容,见 singbox 的 flipFlagOffSource)。
	// 只有 FlipFlagOn 用它:开关文件的内容和常量对不上时不猜(ok=false)。
	off bool
	// private 为真表示包含全部私有 / 回环 / 链路本地 / 组播地址(ip_is_private: true 的规则)
	private bool
	// 按 IP 判断用:只含 ip_cidr 的规则合在一起;ipPartial 为真表示还有对 IP 判断不了的规则
	cidrs     []netip.Prefix
	ipPartial bool
}

// Entry 是规则集(或一条规则)里具体命中的一个条目。Type 取 domain / domain_suffix / domain_keyword / domain_regex / ip_cidr,
// Value 是条目原文(域名小写)。
type Entry struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Entries 返回规则集里命中这个目标的具体条目:域名非空时比域名条目,ip 有效时比 ip_cidr 条目,两个都给就都列
// (上游 v0.1.511 按「域名、解析出的地址」两个目标逐个列)。
// 读不出规则集返回 error;只返回确实命中的条目,判断不了的规则不影响这里(是否命中由 Match / MatchIP 说了算)。
func (b *Bound) Entries(ctx context.Context, tag, domain string, ip netip.Addr) ([]Entry, error) {
	def, ok := b.defs[tag]
	if !ok {
		return nil, fmt.Errorf("%w: 配置里没有规则集 %s", ErrUnknownSet, tag)
	}
	m, err := b.f.load(ctx, tag, def)
	if err != nil {
		return nil, err
	}
	return m.entries(domain, ip), nil
}

// ListEntries 列出规则集里的全部地址条目(按规则在文件里的顺序、规则内按 domain / domain_suffix /
// domain_keyword / domain_regex / ip_cidr 的顺序)。给 InlineNodeDirect 把节点直连规则集内联成规则条件用。
// 规则集读不出来、或里面有不是纯地址条件的规则(logical、取反、带端口等)时返回 error:调用方原样保留规则集引用,不猜。
func (b *Bound) ListEntries(ctx context.Context, tag string) ([]Entry, error) {
	def, ok := b.defs[tag]
	if !ok {
		return nil, fmt.Errorf("%w: 配置里没有规则集 %s", ErrUnknownSet, tag)
	}
	m, err := b.f.load(ctx, tag, def)
	if err != nil {
		return nil, err
	}
	return m.listEntries()
}

func (m *setMatcher) listEntries() ([]Entry, error) {
	var out []Entry
	for _, r := range m.raw {
		rule, _ := r.(map[string]any)
		if rule == nil {
			continue
		}
		if t, _ := rule["type"].(string); t == "logical" {
			return nil, fmt.Errorf("规则集里有 logical 规则")
		}
		if inv, _ := rule["invert"].(bool); inv {
			return nil, fmt.Errorf("规则集里有取反的规则")
		}
		for k, v := range rule {
			if k == "type" || empty(v) {
				continue
			}
			switch k {
			case "domain", "domain_suffix", "domain_keyword", "domain_regex", "ip_cidr":
			default:
				return nil, fmt.Errorf("规则集里有 %s 条件", k)
			}
		}
		for _, k := range []string{"domain", "domain_suffix", "domain_keyword", "domain_regex", "ip_cidr"} {
			for _, s := range strs(rule[k]) {
				out = append(out, Entry{Type: k, Value: s})
			}
		}
	}
	return out, nil
}

// entries 列出命中的条目:域名非空时比域名条目,ip 有效时比网段条目,两个都给就都列
// (上游 v0.1.511 的 entries 按「域名、解析出的地址」两个目标逐个列)。
// 顺序:精确、后缀、关键词、正则,最后网段。
func (m *setMatcher) entries(d string, ip netip.Addr) []Entry {
	var out []Entry
	if d != "" {
		if _, ok := m.exact[d]; ok {
			out = append(out, Entry{"domain", d})
		}
		for _, s := range m.suffix {
			if SuffixMatch(s, d) {
				out = append(out, Entry{"domain_suffix", s})
			}
		}
		for _, k := range m.keyword {
			if strings.Contains(d, k) {
				out = append(out, Entry{"domain_keyword", k})
			}
		}
		for _, re := range m.regex {
			if re.MatchString(d) {
				out = append(out, Entry{"domain_regex", re.String()})
			}
		}
	}
	if ip.IsValid() {
		for _, p := range m.cidrs {
			if p.Contains(ip.Unmap()) {
				out = append(out, Entry{"ip_cidr", p.String()})
			}
		}
	}
	return out
}

// RuleEntries 返回一条规则自己写的条件里命中这个目标的条目(只看 domain / domain_suffix / domain_keyword / domain_regex / ip_cidr,
// 不展开规则集)。
//
// 域名条件按域名比、ip_cidr 按目的地址比,两边都列(上游 v0.1.511 的 entries 就是把「域名」和「解析出的地址」
// 两个目标各自对上的条件都列出来):真机上查节点域名,内联的节点直连规则同时列出 domain 和 ip_cidr 两条。
// 顺序与上游一致:domain / domain_suffix / domain_keyword / domain_regex 在前,ip_cidr 在后。
func RuleEntries(rule map[string]any, domain string, ip netip.Addr) []Entry {
	byDomain := compile([]any{
		map[string]any{"domain": rule["domain"], "domain_suffix": rule["domain_suffix"], "domain_keyword": rule["domain_keyword"], "domain_regex": rule["domain_regex"]},
	})
	out := byDomain.entries(domain, netip.Addr{})
	if ip.IsValid() {
		byIP := compile([]any{map[string]any{"ip_cidr": rule["ip_cidr"]}})
		out = append(out, byIP.entries("", ip)...)
	}
	return out
}

// 规则集规则里属于「域名这一组」的键;其余键(ip_cidr、port、process_name 等)出现就判断不了。
var addrKeys = map[string]bool{"domain": true, "domain_suffix": true, "domain_keyword": true, "domain_regex": true}

// isMatchAll:规则只有 network 一个条件、且同时列了 tcp 和 udp(顺序、大小写不论)。连接要么是 TCP 要么是 UDP,所以恒成立;
// 只列一个(例如只有 udp)取决于连接本身的协议,这里不知道,不算。
func isMatchAll(rule map[string]any) bool {
	n := 0
	for k, v := range rule {
		if k == "type" || empty(v) {
			continue
		}
		if k != "network" {
			return false
		}
		n++
	}
	if n != 1 {
		return false
	}
	tcp, udp := false, false
	for _, x := range strs(rule["network"]) {
		switch strings.ToLower(x) {
		case "tcp":
			tcp = true
		case "udp":
			udp = true
		}
	}
	return tcp && udp
}

// flipOffDomain 是热切换开关「关」时落盘的那条域名(永不命中,见 singbox 的 flipFlagOffSource)。
const flipOffDomain = "obflip-off.invalid"

// isMatchOff:规则只有 domain: ["obflip-off.invalid"] 一个条件——热切换开关「关」时那份开关文件的内容。
// 和 isMatchAll 对称:只有 FlipFlagOn(判断开关此刻开还是关)用它,不参与「规则集包含不包含这个域名」的判断
// (那条域名仍然按普通精确条目记,虽然不会有谁去查它)。
func isMatchOff(rule map[string]any) bool {
	n := 0
	for k, v := range rule {
		if k == "type" || empty(v) {
			continue
		}
		if k != "domain" {
			return false
		}
		n++
	}
	if n != 1 {
		return false
	}
	list := strs(rule["domain"])
	return len(list) == 1 && strings.EqualFold(list[0], flipOffDomain)
}

// isPrivateOnly:规则只有 ip_is_private: true 一个条件。
func isPrivateOnly(rule map[string]any) bool {
	n := 0
	for k, v := range rule {
		if k == "type" || empty(v) {
			continue
		}
		if k != "ip_is_private" || v != true {
			return false
		}
		n++
	}
	return n == 1
}

// nonPublic 与 routedecide 对 ip_is_private 的判法一致:私有、回环、链路本地、组播、未指定地址都算。
func nonPublic(ip netip.Addr) bool {
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}

func compile(rules []any) *setMatcher {
	m := &setMatcher{raw: rules, exact: map[string]struct{}{}}
	for _, r := range rules {
		rule, _ := r.(map[string]any)
		if rule == nil {
			continue
		}
		if t, _ := rule["type"].(string); t == "logical" {
			m.partial, m.ipPartial = true, true
			continue
		}
		if inv, _ := rule["invert"].(bool); inv {
			m.partial, m.ipPartial = true, true
			continue
		}
		if isMatchAll(rule) {
			m.all = true
			continue
		}
		if isMatchOff(rule) {
			m.off = true
			continue
		}
		pure, hasAddr, ipOnly, hasKey := true, false, true, false
		for k, v := range rule {
			if k == "type" || empty(v) {
				continue
			}
			hasKey = true
			if k != "ip_cidr" {
				ipOnly = false
			}
			if addrKeys[k] {
				hasAddr = true
			} else {
				pure = false
			}
		}
		// 对 IP(没有域名的连接)判断:只含 ip_cidr 的按网段;只含域名条件的恒不命中;其余形状判断不了
		// 只写了 ip_is_private: true(mihomo 内建的 GEOIP,private / GEOIP,LAN,见 mihomo.nativeSet):按私有地址判,不需要名单
		if isPrivateOnly(rule) {
			m.private = true
			m.partial = true // 对只有域名的查询判断不了(缺目的地址)
			continue
		}
		switch {
		case hasKey && ipOnly:
			for _, c := range strs(rule["ip_cidr"]) {
				if pf, err := parseCIDROrAddr(c); err == nil {
					m.cidrs = append(m.cidrs, pf)
				} else {
					m.ipPartial = true // 写不对的网段:不知道它会不会命中
				}
			}
		case hasKey && !(pure && hasAddr):
			m.ipPartial = true
		}
		if !pure {
			m.partial = true // 同时带 IP 等条件(或只有 IP 条件):对只有域名的查询判断不了
			continue
		}
		if !hasAddr {
			continue
		}
		for _, s := range strs(rule["domain"]) {
			m.exact[strings.ToLower(strings.TrimSuffix(s, "."))] = struct{}{}
		}
		for _, s := range strs(rule["domain_suffix"]) {
			if s = strings.ToLower(s); s != "" {
				m.suffix = append(m.suffix, s)
			}
		}
		for _, s := range strs(rule["domain_keyword"]) {
			if s = strings.ToLower(s); s != "" {
				m.keyword = append(m.keyword, s)
			}
		}
		for _, s := range strs(rule["domain_regex"]) {
			if re, err := regexp.Compile(s); err == nil {
				m.regex = append(m.regex, re)
			} else {
				m.partial = true // 编不过的正则:不知道它会不会命中
			}
		}
	}
	return m
}

// parseCIDROrAddr 接受 192.0.2.0/24 和单个地址(规则集源码里 ip_cidr 允许写单个 IP)。
func parseCIDROrAddr(s string) (netip.Prefix, error) {
	if pf, err := netip.ParsePrefix(s); err == nil {
		return pf.Masked(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	return netip.PrefixFrom(a, a.BitLen()), nil
}

func (m *setMatcher) hasIP(ip netip.Addr) bool {
	if m.all {
		return true
	}
	ip = ip.Unmap()
	if m.private && nonPublic(ip) {
		return true
	}
	for _, p := range m.cidrs {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func (m *setMatcher) has(d string) bool {
	if m.all {
		return true
	}
	if _, ok := m.exact[d]; ok {
		return true
	}
	for _, s := range m.suffix {
		if SuffixMatch(s, d) {
			return true
		}
	}
	for _, k := range m.keyword {
		if strings.Contains(d, k) {
			return true
		}
	}
	for _, re := range m.regex {
		if re.MatchString(d) {
			return true
		}
	}
	return false
}
