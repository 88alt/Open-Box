// Package sysres 实现 /api/openbox/system/resources 背后的采样:CPU(总 + 每核)、内存(总 / 可用 / 已用 / Open-Box 常驻)、
// 活跃终端数。响应形状取自前端 api/openbox.ts 的 SystemResources 和概览页「硬件负载」、侧边栏卡片的用法
// (阈值着色、每核展开、内存三段进度条、概览的「活跃终端」)。
//
// 口径对齐上游 v0.1.462 的 system/resources 采集器(上游 v0.1.509 的闭源 Go 版保留了同一套结构:后台 Start/Stop 循环、
// sampleOnce、refreshIdentities、readOpenboxMemoryFast 这几个符号在二进制里都在,见下):
//
//   - 后台每秒采一次(Start),快照缓存 10 秒(前端 2 秒轮询就落在这个缓存里)。这一点是数值口径的关键:
//     使用率是「相邻两次 /proc/stat 的差」,窗口就是采样周期。按请求现算时窗口等于轮询间隔(2 秒),
//     尖峰被摊平一倍;上游始终是 1 秒窗口,所以同为瞬时负载,上游的数字更尖。
//   - CPU 读 /proc/stat:使用率 = 1 − (idle + iowait + steal) / total。steal 不算「本机在用」,
//     上游的 CalcCPUUsage 就是这么扣的。只有一个核时不列每核。
//   - 内存读 /proc/meminfo:可用 = MemAvailable(老内核没有就用 MemFree + Buffers + Cached + SReclaimable − Shmem),
//     夹在 [0, 总量] 之间;已用 = 总 − 可用。
//   - Open-Box 常驻内存 = 后端自己 + 正在跑本配置的内核进程的 VmRSS 之和(读不到进程就不给这个字段)。
//     5 秒才重读一次(上游 memoryIntervalMs),中间的采样沿用上一次的值。
//   - 活跃终端:内核当前连接里出现的来源 IP,去掉本机地址、回环、未指定地址;邻居表里认得出的按 MAC 合并
//     IPv4 / IPv6,认不出的 IP 各算一个。邻居表 60 秒缓存一次(上游 identityIntervalMs),不必每个采样都去读 ARP。
package sysres

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"math"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// Core 是一个 CPU 核的负载。ID 形如 cpu0(前端转成大写显示)。
type Core struct {
	ID    string  `json:"id"`
	Usage float64 `json:"usage"`
}

// CPU 总负载和每核负载,单位 %,一位小数。
type CPU struct {
	Usage float64 `json:"usage"`
	Cores []Core  `json:"cores"`
}

// Memory 单位字节。Openbox 读不到时为 nil。
type Memory struct {
	Total     int64  `json:"total"`
	Available int64  `json:"available"`
	Used      int64  `json:"used"`
	Openbox   *int64 `json:"openbox,omitempty"`
}

// Snapshot 是某一刻的系统资源。At 是毫秒时间戳。
type Snapshot struct {
	At              int64   `json:"at"`
	CPU             CPU     `json:"cpu"`
	Memory          *Memory `json:"memory,omitempty"`
	ActiveTerminals *int    `json:"activeTerminals,omitempty"`
}

// Service 采样。零值可用(读真实的 /proc,没有终端统计)。
type Service struct {
	// ProcDir 默认 /proc。
	ProcDir string
	// Now 默认 time.Now。
	Now func() time.Time
	// Sleep 第一次采样时的间隔,默认等 200ms(可被 ctx 取消);测试里换成空函数。
	Sleep func(ctx context.Context, d time.Duration)
	// Sources 返回内核当前连接的来源 IP;nil = 不统计活跃终端。
	Sources func(ctx context.Context) ([]string, error)
	// Neighbors 返回邻居表里 IP → MAC(小写);nil 或出错 = 都当作未知 MAC。
	Neighbors func(ctx context.Context) map[string]string
	// LocalAddrs 返回本机所有接口地址(要从终端里排除);nil = 不排除。
	LocalAddrs func() []netip.Addr
	// VirtualIfMACs 返回虚拟终端网卡的 MAC(小写),这些不是真终端。
	// 路由测试 / 终端测试会临时建一个命名空间接进 LAN,DHCP 会给它一个地址,
	// 内核连接表里也会看到它 —— 但它只是测试用的假设备,不该算进活跃终端。
	// nil = 不排除。
	VirtualIfMACs func() []string
	// KernelComm 内核进程的 comm,默认 sing-box;用来算 Open-Box 常驻内存。
	KernelComm string
	// Kernel 返回当前内核的 comm(sing-box / mihomo),每次采样都问一遍,内核切换后立刻跟上;
	// 非 nil 时优先于 KernelComm,返回空串退回 KernelComm / 默认。
	Kernel func() string
	// ConfigFile 返回正在跑的内核配置路径(按当前内核算:sing-box 是 config.json,mihomo 是 mihomo.yaml)。
	// 设了它才算「正在跑本配置的那个进程」:cmdline 里必须有这个路径,
	// 排除部署时顺手跑的 sing-box check / format 这类短命进程(它们也是同名进程,会把 Open-Box 常驻内存瞬间顶高)。
	ConfigFile func() string

	mu       sync.Mutex
	prev     cpuSample
	prevAt   time.Time
	hasPrev  bool
	cpu      CPU
	cached   Snapshot
	cachedAt time.Time
	hasCache bool
	// serveCache 只在 Start 之后为真:后台每秒采一次,请求直接拿缓存(和上游一样,快到期的旧值也能用)。
	// 没有 Start 时(测试、一次性采样)仍然按请求现算。
	serveCache bool
	// 活跃终端的邻居表缓存(上游 identityIntervalMs = 60s)
	ident    map[string]string
	identAt  time.Time
	hasIdent bool
	// Open-Box 常驻内存的缓存(上游 memoryIntervalMs = 5s);rssComm 记缓存是按哪个内核算的
	rss     int64
	rssOK   bool
	rssAt   time.Time
	hasRSS  bool
	rssComm string
}

const (
	firstGap = 200 * time.Millisecond
	minGap   = 500 * time.Millisecond
	// tickGap 是后台采样周期。上游 intervalMs = 1s,CPU 使用率的窗口就是它。
	tickGap = time.Second
	// cacheTTL 是快照最长复用时间(上游 snapshot 里 10 秒的判定)。
	cacheTTL = 10 * time.Second
	// rssGap 是 Open-Box 常驻内存的重读间隔(上游 memoryIntervalMs)。
	rssGap = 5 * time.Second
	// identityGap 是邻居表的缓存时长(上游 identityIntervalMs)。
	identityGap = 60 * time.Second
)

func (s *Service) procDir() string {
	if s.ProcDir != "" {
		return s.ProcDir
	}
	return "/proc"
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Start 起后台采样:先按 200ms 建一次基线,之后每秒采一次(tickGap),结果缓存给 Snapshot 用。
// 不调用它就是「按请求现算」的行为(测试和一次性采样用),口径不受影响。
func (s *Service) Start(ctx context.Context) {
	s.mu.Lock()
	if s.serveCache {
		s.mu.Unlock()
		return
	}
	s.serveCache = true
	s.mu.Unlock()
	go func() {
		_, _ = s.refresh(ctx)
		t := time.NewTicker(tickGap)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_, _ = s.refresh(ctx)
			}
		}
	}()
}

// Snapshot 采一次。读不到 /proc/stat(不是 Linux)返回 error;内存读不到、终端读不到只是少对应的字段。
// 起了后台采样(Start)时直接给最近一次的缓存(10 秒内),否则现算。
func (s *Service) Snapshot(ctx context.Context) (Snapshot, error) {
	s.mu.Lock()
	use, cached, at := s.serveCache && s.hasCache, s.cached, s.cachedAt
	s.mu.Unlock()
	if use && s.now().Sub(at) <= cacheTTL {
		return cached, nil
	}
	return s.refresh(ctx)
}

// refresh 采一次并写进缓存。后台循环和「缓存过期后的请求」都走这里。
func (s *Service) refresh(ctx context.Context) (Snapshot, error) {
	cpu, err := s.sampleCPU(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	out := Snapshot{At: s.now().UnixMilli(), CPU: cpu}
	out.Memory = s.memory()
	if s.Sources != nil {
		if srcs, err := s.Sources(ctx); err == nil {
			n := s.countTerminals(ctx, srcs)
			out.ActiveTerminals = &n
		}
	}
	s.mu.Lock()
	s.cached, s.cachedAt, s.hasCache = out, s.now(), true
	s.mu.Unlock()
	return out, nil
}

// ---- CPU ----

type cpuTimes struct{ idle, total uint64 }

type cpuSample struct {
	all   cpuTimes
	cores []namedTimes
}

type namedTimes struct {
	id string
	t  cpuTimes
}

func (s *Service) readCPU() (cpuSample, error) {
	b, err := os.ReadFile(s.procDir() + "/stat")
	if err != nil {
		return cpuSample{}, err
	}
	return parseStat(b)
}

func parseStat(b []byte) (cpuSample, error) {
	var out cpuSample
	got := false
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 5 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		var vals []uint64
		for _, x := range f[1:] {
			v, err := strconv.ParseUint(x, 10, 64)
			if err != nil {
				break
			}
			vals = append(vals, v)
		}
		if len(vals) < 4 {
			continue
		}
		// user nice system idle iowait irq softirq steal(guest 已经算在 user 里,不重复加)
		var total uint64
		for i, v := range vals {
			if i >= 8 {
				break
			}
			total += v
		}
		// idle 这一项把 iowait 和 steal 一起算成「没在干活」:上游 CalcCPUUsage 的
		// (n − r[3] − r[4] − r[7]) / n 就是这个意思。steal 是虚拟化宿主借走的时间,不算本机负载。
		idle := vals[3]
		if len(vals) > 4 {
			idle += vals[4]
		}
		if len(vals) > 7 {
			idle += vals[7]
		}
		t := cpuTimes{idle: idle, total: total}
		if f[0] == "cpu" {
			out.all = t
			got = true
		} else {
			out.cores = append(out.cores, namedTimes{id: f[0], t: t})
		}
	}
	if !got {
		return cpuSample{}, errors.New("/proc/stat 里没有 cpu 行")
	}
	return out, nil
}

func usage(prev, cur cpuTimes) float64 {
	if cur.total <= prev.total {
		return 0
	}
	dt := float64(cur.total - prev.total)
	di := float64(0)
	if cur.idle > prev.idle {
		di = float64(cur.idle - prev.idle)
	}
	u := (1 - di/dt) * 100
	return math.Round(math.Min(100, math.Max(0, u))*10) / 10
}

func (s *Service) sampleCPU(ctx context.Context) (CPU, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.hasPrev && now.Sub(s.prevAt) < minGap {
		return s.cpu, nil
	}
	if !s.hasPrev {
		first, err := s.readCPU()
		if err != nil {
			return CPU{}, err
		}
		s.prev, s.prevAt, s.hasPrev = first, now, true
		if s.Sleep != nil {
			s.Sleep(ctx, firstGap)
		} else {
			select {
			case <-time.After(firstGap):
			case <-ctx.Done():
				return CPU{}, ctx.Err()
			}
		}
		now = s.now()
	}
	cur, err := s.readCPU()
	if err != nil {
		return CPU{}, err
	}
	res := CPU{Usage: usage(s.prev.all, cur.all), Cores: []Core{}}
	prevCores := make(map[string]cpuTimes, len(s.prev.cores))
	for _, c := range s.prev.cores {
		prevCores[c.id] = c.t
	}
	for _, c := range cur.cores {
		res.Cores = append(res.Cores, Core{ID: c.id, Usage: usage(prevCores[c.id], c.t)})
	}
	s.prev, s.prevAt, s.cpu = cur, now, res
	return res, nil
}

// ---- 内存 ----

func (s *Service) memory() *Memory {
	b, err := os.ReadFile(s.procDir() + "/meminfo")
	if err != nil {
		return nil
	}
	kv := map[string]int64{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		name, rest, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		f := strings.Fields(rest)
		if len(f) == 0 {
			continue
		}
		v, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil {
			continue
		}
		kv[name] = v * 1024 // meminfo 单位是 kB
	}
	total := kv["MemTotal"]
	if total <= 0 {
		return nil
	}
	avail, ok := kv["MemAvailable"]
	if !ok {
		// 老内核没有 MemAvailable:上游同一条退路,还要加上可回收的 SReclaimable、扣掉共享内存 Shmem
		avail = kv["MemFree"] + kv["Buffers"] + kv["Cached"] + kv["SReclaimable"] - kv["Shmem"]
	}
	avail = min(max(avail, 0), total)
	m := &Memory{Total: total, Available: avail, Used: total - avail}
	if rss, ok := s.openboxRSSCached(); ok {
		m.Openbox = &rss
	}
	return m
}

// kernelComm 是当前内核进程名(sing-box / mihomo)。每次采样都问一遍,内核切换后立刻跟上。
func (s *Service) kernelComm() string {
	comm := s.KernelComm
	if s.Kernel != nil {
		if c := s.Kernel(); c != "" {
			comm = c
		}
	}
	if comm == "" {
		comm = "sing-box"
	}
	return comm
}

// openboxRSSCached 是 openboxRSS 的 5 秒缓存(上游 memoryIntervalMs)。读不到时沿用上一次的结果,
// 免得每个采样都去扫一遍 /proc。换了内核(comm 变了)立刻重算,不等缓存过期。
func (s *Service) openboxRSSCached() (int64, bool) {
	now := s.now()
	comm := s.kernelComm()
	s.mu.Lock()
	if s.hasRSS && s.rssComm == comm && now.Sub(s.rssAt) < rssGap {
		rss, ok := s.rss, s.rssOK
		s.mu.Unlock()
		return rss, ok
	}
	s.mu.Unlock()
	rss, ok := s.openboxRSS()
	s.mu.Lock()
	s.rss, s.rssOK, s.rssAt, s.hasRSS, s.rssComm = rss, ok, now, true, comm
	s.mu.Unlock()
	return rss, ok
}

func (s *Service) rssOf(pid string) (int64, bool) {
	b, err := os.ReadFile(s.procDir() + "/" + pid + "/status")
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, "VmRSS:"); ok {
			f := strings.Fields(rest)
			if len(f) > 0 {
				if v, err := strconv.ParseInt(f[0], 10, 64); err == nil {
					return v * 1024, true
				}
			}
		}
	}
	return 0, false
}

// openboxRSS 后端自己 + 内核进程的常驻内存之和;一个都读不到返回 false。
func (s *Service) openboxRSS() (int64, bool) {
	var sum int64
	found := false
	if v, ok := s.rssOf("self"); ok {
		sum += v
		found = true
	}
	comm := s.kernelComm()
	for _, pid := range system.FindProcs(s.procDir(), comm) {
		if !s.runsOurConfig(pid) {
			continue
		}
		if v, ok := s.rssOf(strconv.Itoa(pid)); ok {
			sum += v
			found = true
		}
	}
	return sum, found
}

// runsOurConfig 判断这个同名进程是不是真的在跑我们的配置。上游用 pidof + cmdline 校验(参数里有 run 和 -c 配置路径),
// 目的是排除部署时顺手跑的那些短命子命令(sing-box check / format / geoip ...);它们也是同名进程,会把
// 「Open-Box 常驻内存」瞬间顶高几十 MB,正好落在一次采样里就是一个尖峰。
// 这里按内核中立的方式实现:cmdline 里必须有本次配置的路径,且不能是那些一次性子命令。
// ConfigFile 没设(测试、拿不到配置路径)时不校验,行为和以前一样。
func (s *Service) runsOurConfig(pid int) bool {
	if s.ConfigFile == nil {
		return true
	}
	file := s.ConfigFile()
	if file == "" {
		return true
	}
	b, err := os.ReadFile(s.procDir() + "/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil {
		return false
	}
	args := strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	hasConfig := false
	for _, a := range args {
		switch a {
		case "check", "format", "version", "generate", "merge", "convert", "geosite", "geoip", "rule-set", "rule_set":
			return false
		}
		if a == file {
			hasConfig = true
		}
	}
	return hasConfig
}

// ---- 活跃终端 ----

// identities 取邻居表(IP → MAC),60 秒缓存一次。上游 refreshIdentities 就是这个周期:
// ARP 表变化很慢,每个采样去读一遍 /proc/net/arp、再跑一次 `ip -6 neigh` 没必要。
func (s *Service) identities(ctx context.Context) map[string]string {
	if s.Neighbors == nil {
		return nil
	}
	now := s.now()
	s.mu.Lock()
	if s.hasIdent && now.Sub(s.identAt) < identityGap {
		out := s.ident
		s.mu.Unlock()
		return out
	}
	s.mu.Unlock()
	ident := s.Neighbors(ctx)
	s.mu.Lock()
	s.ident, s.identAt, s.hasIdent = ident, now, true
	s.mu.Unlock()
	return ident
}

func (s *Service) countTerminals(ctx context.Context, sources []string) int {
	local := map[netip.Addr]bool{}
	if s.LocalAddrs != nil {
		for _, a := range s.LocalAddrs() {
			local[a.Unmap()] = true
		}
	}
	neigh := s.identities(ctx)
	virtual := map[string]bool{}
	if s.VirtualIfMACs != nil {
		for _, mac := range s.VirtualIfMACs() {
			if mac != "" {
				virtual[strings.ToLower(mac)] = true
			}
		}
	}
	seen := map[string]bool{}
	for _, raw := range sources {
		a, ok := parseAddr(raw)
		if !ok || a.IsLoopback() || a.IsUnspecified() || local[a] {
			continue
		}
		key := a.String()
		if mac := neigh[key]; mac != "" {
			// 邻居表认出来的 MAC 是虚拟终端的:这是测试建的假设备,不算活跃终端
			if virtual[strings.ToLower(mac)] {
				continue
			}
			key = "mac:" + mac
		}
		seen[key] = true
	}
	return len(seen)
}

func parseAddr(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '%'); i >= 0 { // IPv6 zone
		s = s[:i]
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, false
	}
	return a.Unmap(), true
}

// ParseARP 解析 /proc/net/arp:IP → MAC(小写),跳过没解析成功的(flags 0x0 或全 0 的 MAC)。
func ParseARP(b []byte) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Scan() // 表头
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 4 {
			continue
		}
		mac := strings.ToLower(f[3])
		if f[2] == "0x0" || mac == "00:00:00:00:00:00" {
			continue
		}
		if a, ok := parseAddr(f[0]); ok {
			out[a.String()] = mac
		}
	}
	return out
}

// ParseIPNeigh 解析 `ip -6 neigh show` 的输出:形如 `fe80::1 dev br-lan lladdr aa:bb:cc:dd:ee:ff REACHABLE`,
// 没有 lladdr 的(FAILED / INCOMPLETE)跳过。
func ParseIPNeigh(b []byte) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 1 {
			continue
		}
		mac := ""
		for i := 0; i+1 < len(f); i++ {
			if f[i] == "lladdr" {
				mac = strings.ToLower(f[i+1])
				break
			}
		}
		if mac == "" {
			continue
		}
		if a, ok := parseAddr(f[0]); ok {
			out[a.String()] = mac
		}
	}
	return out
}

// Neighbors 返回读真实邻居表的函数:IPv4 读 /proc/net/arp,IPv6 用 run 跑 `ip -6 neigh show`(run 为 nil 就只有 IPv4)。
func Neighbors(procDir string, run system.Runner) func(ctx context.Context) map[string]string {
	if procDir == "" {
		procDir = "/proc"
	}
	return func(ctx context.Context) map[string]string {
		out := map[string]string{}
		if b, err := os.ReadFile(procDir + "/net/arp"); err == nil {
			for k, v := range ParseARP(b) {
				out[k] = v
			}
		}
		if run != nil {
			cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			if res, err := run(cctx, "ip", "-6", "neigh", "show"); err == nil && res.Code == 0 {
				for k, v := range ParseIPNeigh([]byte(res.Stdout)) {
					out[k] = v
				}
			}
		}
		return out
	}
}

// LocalAddrs 返回本机所有接口上的 IP 地址(排除终端统计用)。读不到返回空。
func LocalAddrs() []netip.Addr {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []netip.Addr
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			out = append(out, p.Addr().Unmap())
		}
	}
	return out
}
