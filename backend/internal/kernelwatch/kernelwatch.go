// Package kernelwatch 是「内核起来之后怎么算失败」的那套判定(对齐上游 v0.1.462 system/deploy.mjs
// 第 8~9 步)。sing-box 与 mihomo 两条部署流程共用,两边只是日志格式和 FATAL 原话不同。
//
//  1. 重启前在日志里记一个标记(logread 是整份环形缓冲,几小时前的 FATAL 也在里面);
//  2. 起完看两眼(立刻、3 秒后),而不是一眼 —— procd 会把崩掉的内核立刻拉起来形成死循环,
//     只看第一眼正好撞上「刚起来还没死」的那一瞬,面板就会报成功;
//  3. 崩了就读标记之后的 FATAL,按它决定:原样再起一次 / 关掉 auto_redirect 降级 / 回滚直连,
//     并且把内核原话带回界面 —— 「内核启动后未在运行」这句话本身什么都说明不了;
//  4. 确认在跑之后还要在后台盯一阵(post-start 排在 DNS 解析之后,节点域名走超时时 nft 那步
//     能拖到第 5 秒才 FATAL,#4):崩了照样降级或回滚,结果写回部署状态。
package kernelwatch

import (
	"context"
	"regexp"
	"strings"
	"time"
)

// 上游同名常量。
const (
	// VerifySettle 是「第二眼」的间隔。
	VerifySettle = 3000 * time.Millisecond
)

var (
	// StartRetrySettle 是「原样再起一次」之前的等待。做成变量是为了让单测能把它调小
	// (真机路径照旧是上游的 2 秒)。
	StartRetrySettle = 2000 * time.Millisecond
	// TransientWaits 是临时性错误原样重起的间隔(最多三次)。
	TransientWaits = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second}
	// LateWaits 是确认在跑之后后台再看几眼的间隔。
	LateWaits = []time.Duration{6 * time.Second, 6 * time.Second}
	// LateWaitsRedirect 是 auto_redirect 开着时的跟进间隔:那一步在 fw4 规则多的路由器上
	// 能拖一分多钟(#426),所以要看得更久。
	LateWaitsRedirect = []time.Duration{6 * time.Second, 6 * time.Second, 20 * time.Second, 30 * time.Second, 45 * time.Second}
)

// 三类 FATAL(上游 AUTO_REDIRECT_FATAL / TUN_START_FATAL / TRANSIENT_REDIRECT_FATAL)。
var (
	// AutoRedirectFatal:auto_redirect 在 nftables 那层起不来(EEXIST / 缺模块 / 老固件没有 nf_tables)。
	AutoRedirectFatal = regexp.MustCompile(`(?i)auto-redirect: (setup nftables|missing nftables support)`)
	// TunStartFatal:建 tun 网卡 / 路由那一步失败,多半是上一个内核还没拆完(#386)。
	TunStartFatal = regexp.MustCompile(`(?i)inbound/tun\[[^\]]*\]: (starting TUN interface|configure tun interface)`)
	// TransientFatal:nft 批量提交时接收缓冲区塞满,或一时分配不到内存。
	TransientFatal = regexp.MustCompile(`(?i)no buffer space available|cannot allocate memory`)
)

var (
	ansiColor = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	// syslog 前缀:`Fri Dec  4 21:35:08 2026 daemon.err sing-box[200]: `,只留内核自己那句话。
	syslogPrefix = regexp.MustCompile(`^.*?(?:sing-box|mihomo)\[\d+\]:\s*`)
	logPid       = regexp.MustCompile(`(?:sing-box|mihomo)\[(\d+)\]`)
)

// Comm 是内核在 syslog 里的进程名(sing-box / mihomo),日志里按它认进程号。
type Comm struct {
	Name string
	// AutoRedirectFatal / TunStartFatal / TransientFatal 为 nil 时用上面的默认值。
	AutoRedirectFatal *regexp.Regexp
	TunStartFatal     *regexp.Regexp
	TransientFatal    *regexp.Regexp
}

func (c Comm) autoRedirectFatal() *regexp.Regexp {
	if c.AutoRedirectFatal != nil {
		return c.AutoRedirectFatal
	}
	return AutoRedirectFatal
}

func (c Comm) tunStartFatal() *regexp.Regexp {
	if c.TunStartFatal != nil {
		return c.TunStartFatal
	}
	return TunStartFatal
}

func (c Comm) transientFatal() *regexp.Regexp {
	if c.TransientFatal != nil {
		return c.TransientFatal
	}
	return TransientFatal
}

// Mark 是重启之前记下的日志位置:最后一行,和已经出现过的进程号。
type Mark struct {
	Last string
	Pids map[string]bool
}

// PidOf 从一行 syslog 里取进程号。
func PidOf(line string) string {
	if m := logPid.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	return ""
}

// MarkOf 记下当前的日志位置。
func MarkOf(lines []string) Mark {
	m := Mark{Pids: map[string]bool{}}
	if len(lines) > 0 {
		m.Last = lines[len(lines)-1]
	}
	for _, l := range lines {
		if p := PidOf(l); p != "" {
			m.Pids[p] = true
		}
	}
	return m
}

// LastFatal 取标记之后最后一条 FATAL,去掉 syslog 前缀和终端色码,只留内核自己那句话。
//
// 标记那一行还在就只看它后面的;缓冲转了一圈找不到它,就只看没出现过的进程号。newPidsOnly 再加一道:
// 只看重启前没出现过的进程号 —— 旧内核被停掉时晚到的 FATAL 也记在标记后面,不算这次的原因。
// 新进程没留 FATAL 就死了(被杀、OOM)时返回空串,不会把老的那句当成这次的原因。
func LastFatal(lines []string, mark Mark, newPidsOnly bool) string {
	at := -1
	if mark.Last != "" {
		for i := len(lines) - 1; i >= 0; i-- {
			if lines[i] == mark.Last {
				at = i
				break
			}
		}
	}
	var pick []string
	if at >= 0 {
		pick = lines[at+1:]
	} else {
		for _, l := range lines {
			if !mark.Pids[PidOf(l)] {
				pick = append(pick, l)
			}
		}
	}
	fatal := ""
	for _, l := range pick {
		if newPidsOnly && mark.Pids[PidOf(l)] {
			continue
		}
		if strings.Contains(l, "FATAL") || strings.Contains(strings.ToLower(l), "level=fatal") {
			fatal = l
		}
	}
	if fatal == "" {
		return ""
	}
	return strings.TrimSpace(syslogPrefix.ReplaceAllString(ansiColor.ReplaceAllString(fatal, ""), ""))
}

// CrashMessage 是「内核起来又没了」时给用户的话:读到 FATAL 就把它原话带上。
func CrashMessage(fatal, rollbackSummary string) string {
	if fatal != "" {
		return "内核启动后崩溃," + rollbackSummary + ":" + fatal
	}
	return "内核启动后未在运行," + rollbackSummary
}

// FallbackWarning 是降级成纯 tun 之后要告诉用户的话(上游 autoRedirectFallbackWarning 逐字)。
func FallbackWarning(fatal string) string {
	return "auto_redirect（nftables 转发）起不来,已改用纯 tun 模式启动（兼容模式）:分流规则不受影响,直连目标的入口旁路改由系统路由表实现,吞吐略低。" +
		"内核原话:" + fatal + "。" +
		"常见原因:固件缺 kmod-nft-nat 等 nftables 模块,或 PassWall / OpenClash 等插件的 nftables 规则冲突——处理好之后重启内核会自动恢复 auto_redirect。" +
		"旁路由请注意:纯 tun 模式不改写终端的 DNS,终端的 DNS 若不指向本机,请在 网络 → DHCP/DNS 里打开「DNS 重定向」（把终端的 DNS 请求引到本机 dnsmasq）,否则会解析不了域名。"
}

// Retry 记「崩了还能再起几次」(上游 deployConfig 的 startRetried / transientRetries)。
type Retry struct {
	Comm         Comm
	AutoRedirect bool

	started   bool
	transient int
}

// Next 按这次的 FATAL 决定要不要再起一次、等多久。顺序与上游一致:
// 先看临时性错误(可以多试几次),再看「原样再起一次就好」的两类。
func (r *Retry) Next(fatal string) (time.Duration, bool) {
	if fatal == "" {
		return 0, false
	}
	if r.AutoRedirect && r.Comm.autoRedirectFatal().MatchString(fatal) && r.Comm.transientFatal().MatchString(fatal) && r.transient < len(TransientWaits) {
		r.started = true
		w := TransientWaits[r.transient]
		r.transient++
		return w, true
	}
	if !r.started && (r.Comm.tunStartFatal().MatchString(fatal) || (r.AutoRedirect && r.Comm.autoRedirectFatal().MatchString(fatal))) {
		r.started = true
		return StartRetrySettle, true
	}
	return 0, false
}

// Outcome 是后台盯防的结论;OK 且没有 Warning 时其实不该写回部署状态。
type Outcome struct {
	OK      bool
	Stage   string
	Message string
}

// Watcher 是「确认在跑之后继续盯」的那段(上游 lateCrashWatch)。
type Watcher struct {
	Comm Comm
	// Status 读内核此刻在不在跑。
	Status func(ctx context.Context) (bool, error)
	// Mark 记日志位置(降级重启之前用)。
	Mark func(ctx context.Context) Mark
	// Fatal 读这次留下的 FATAL;newPidsOnly 为真时只看新进程的。
	Fatal func(ctx context.Context, m Mark, newPidsOnly bool) string
	// Rebuild 关掉 auto_redirect 重新生成并落盘;nil = 不降级。
	Rebuild func(ctx context.Context) error
	// Restart 重启内核;nil = 用调用方给的那一个。
	Restart func(ctx context.Context) error
	// Rollback 回滚到直连,返回提示尾巴。
	Rollback func(ctx context.Context) string
	// Sleep 可注入(测试用真定时器,后台不拖住进程退出)。
	Sleep func(ctx context.Context, d time.Duration) bool
	// IsStale:又有新的部署开始了,就什么都不做。
	IsStale func() bool
	// AutoRedirect 这份配置是不是开着 auto_redirect(决定看多久、怎么认 FATAL)。
	AutoRedirect bool
	// FallbackTried 部署过程中已经降级过一次了,后台不再降级。
	FallbackTried bool
	// Mark0 是部署重启前记的标记。
	Mark0 Mark
	// VerifySettle 是降级重启后确认用的间隔。
	VerifySettle time.Duration
}

// Run 盯完所有时间点。返回 nil 表示一直在跑、什么都不用做。
func (w *Watcher) Run(ctx context.Context) *Outcome {
	sleep := w.Sleep
	if sleep == nil {
		sleep = sleepCtx
	}
	settle := w.VerifySettle
	if settle <= 0 {
		settle = VerifySettle
	}
	waits := LateWaits
	if w.AutoRedirect {
		waits = LateWaitsRedirect
	}
	autoRedirect := w.AutoRedirect
	fallbackTried := w.FallbackTried
	var mark = w.Mark0

	for _, wait := range waits {
		if !sleep(ctx, wait) {
			return nil
		}
		if w.IsStale != nil && w.IsStale() {
			return nil
		}
		// 读不到状态按「没在跑」处理(上游 serviceStatus 在命令失败时也返回 running:false)
		running := false
		if w.Status != nil {
			if ok, err := w.Status(ctx); err == nil {
				running = ok
			}
		}
		fatal := ""
		if running {
			// 在跑也要看:auto_redirect 那类崩了会被 procd 立刻拉起来,状态照样是「在跑」(#426)
			if autoRedirect {
				fatal = w.Fatal(ctx, mark, true)
			}
		} else {
			fatal = w.Fatal(ctx, mark, false)
		}
		if running && !(autoRedirect && w.Comm.autoRedirectFatal().MatchString(fatal)) {
			continue
		}
		if autoRedirect && !fallbackTried && w.Rebuild != nil && w.Comm.autoRedirectFatal().MatchString(fatal) {
			fallbackTried = true
			autoRedirect = false
			if err := w.Rebuild(ctx); err != nil {
				return &Outcome{OK: false, Stage: "verify", Message: CrashMessage(fatal, w.Rollback(ctx))}
			}
			mark = w.Mark(ctx)
			restarted := w.Restart == nil
			if !restarted {
				restarted = w.Restart(ctx) == nil
			}
			if restarted && sleep(ctx, settle) {
				if ok, err := w.Status(ctx); err == nil && ok {
					return &Outcome{OK: true, Stage: "running", Message: FallbackWarning(fatal)}
				}
			}
			return &Outcome{OK: false, Stage: "verify", Message: CrashMessage(w.Fatal(ctx, mark, false), w.Rollback(ctx))}
		}
		return &Outcome{OK: false, Stage: "verify", Message: CrashMessage(fatal, w.Rollback(ctx))}
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}
