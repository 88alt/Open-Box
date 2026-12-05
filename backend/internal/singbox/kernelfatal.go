package singbox

// 起内核之后的失败判定(对齐上游 v0.1.462 system/deploy.mjs):
//   - 重启前记一个日志标记,重启后只认「标记之后新进程」留下的 FATAL,把它原话带回界面;
//   - 有两类错误 `sing-box check` 查不出来、进程起来之后才报,原样再起一次通常就好:
//     起 tun 撞上没拆完的旧状态(上游 #386)、auto_redirect 提交 nft 时缓冲区满(上游 iStoreOS 2026-10-05)。
//
// 没做的(上游有、这里没有):auto_redirect 起不来时降级成纯 tun 重新生成配置;起来之后过一会儿才崩的
// 后台盯防。这两项要配置生成器配合,见 STATUS.md 的记录。

import (
	"context"
	"regexp"
	"strings"
	"time"
)

var (
	// auto_redirect 在 nftables 这一层起不来(EEXIST / ENOENT / 缺 nf_tables)。
	autoRedirectFatal = regexp.MustCompile(`(?i)auto-redirect: (setup nftables|missing nftables support)`)
	// 起 tun 网卡、路由、策略路由那一步失败,多半是上一个内核还没拆完。
	tunStartFatal = regexp.MustCompile(`(?i)inbound/tun\[[^\]]*\]: (starting TUN interface|configure tun interface)`)
	// auto_redirect 那类里的临时性错误:nft 批量提交时接收缓冲区塞满,或一时分配不到内存。
	transientRedirectFatal = regexp.MustCompile(`(?i)no buffer space available|cannot allocate memory`)

	ansiColor    = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	logLinePid   = regexp.MustCompile(`sing-box\[(\d+)\]`)
	syslogPrefix = regexp.MustCompile(`^.*?sing-box\[\d+\]:\s*`)
)

// 重试间隔:tun 撞旧状态等 2 秒再起;临时性错误按 2 / 5 / 10 秒最多三次(上游同值)。
// 包级变量只为测试能缩短。
var (
	startRetrySettle = 2 * time.Second
	transientWaits   = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second}
)

// logMark 是重启之前记下的日志位置:最后一行,和已经出现过的进程号。
type logMark struct {
	last string
	pids map[string]bool
}

func pidOf(line string) string {
	if m := logLinePid.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	return ""
}

func markOf(lines []string) logMark {
	m := logMark{pids: map[string]bool{}}
	if len(lines) > 0 {
		m.last = lines[len(lines)-1]
	}
	for _, l := range lines {
		if p := pidOf(l); p != "" {
			m.pids[p] = true
		}
	}
	return m
}

// lastFatal 取标记之后最后一条 FATAL,去掉 syslog 前缀和终端色码,只留内核自己那句话。
// logread 是整份环形缓冲,几小时前、上一次降级时的 FATAL 都还在:标记那一行还在就只看它后面的,
// 缓冲转了一圈找不到它就只看没出现过的进程号。newPidsOnly 再加一道:只看重启前没出现过的进程号。
// 新进程没留 FATAL 就死了(被杀、OOM)时返回空串,不会把老的那句当成这次的原因。
func lastFatal(lines []string, mark logMark, newPidsOnly bool) string {
	at := -1
	if mark.last != "" {
		for i := len(lines) - 1; i >= 0; i-- {
			if lines[i] == mark.last {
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
			if !mark.pids[pidOf(l)] {
				pick = append(pick, l)
			}
		}
	}
	fatal := ""
	for _, l := range pick {
		if newPidsOnly && mark.pids[pidOf(l)] {
			continue
		}
		if strings.Contains(l, "FATAL") {
			fatal = l
		}
	}
	if fatal == "" {
		return ""
	}
	fatal = ansiColor.ReplaceAllString(fatal, "")
	return strings.TrimSpace(syslogPrefix.ReplaceAllString(fatal, ""))
}

// autoRedirectOf 这份配置的 tun 入站是否开了 auto_redirect。
func autoRedirectOf(cfg map[string]any) bool {
	list, _ := cfg["inbounds"].([]any)
	for _, e := range list {
		m, ok := e.(map[string]any)
		if !ok || m["type"] != "tun" {
			continue
		}
		if v, _ := m["auto_redirect"].(bool); v {
			return true
		}
	}
	return false
}

// startRetry 记「起内核失败后还能再起几次」(上游 deployConfig 的 startRetried / transientRetries)。
type startRetry struct {
	autoRedirect bool
	started      bool
	transient    int
}

// next 按这次的 FATAL 决定要不要再起一次、等多久。
func (r *startRetry) next(fatal string) (time.Duration, bool) {
	if fatal == "" {
		return 0, false
	}
	if r.autoRedirect && autoRedirectFatal.MatchString(fatal) && transientRedirectFatal.MatchString(fatal) && r.transient < len(transientWaits) {
		r.started = true
		w := transientWaits[r.transient]
		r.transient++
		return w, true
	}
	if !r.started && (tunStartFatal.MatchString(fatal) || (r.autoRedirect && autoRedirectFatal.MatchString(fatal))) {
		r.started = true
		return startRetrySettle, true
	}
	return 0, false
}

// kernelLogMark 重启前记标记;没配置日志读取(KernelLog 为 nil)就是空标记,后面也读不出 FATAL。
func (d *Deployer) kernelLogMark(ctx context.Context) logMark {
	if d.KernelLog == nil {
		return markOf(nil)
	}
	return markOf(d.KernelLog(ctx))
}

// lastKernelFatal 重启之后取这次留下的 FATAL;没配置或读不到返回空串。
func (d *Deployer) lastKernelFatal(ctx context.Context, mark logMark) string {
	if d.KernelLog == nil {
		return ""
	}
	return lastFatal(d.KernelLog(ctx), mark, false)
}
