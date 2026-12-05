package singbox

// 起内核之后的失败判定(对齐上游 v0.1.462 system/deploy.mjs 第 8~9 步):
//   - 重启前记一个日志标记,重启后只认「标记之后新进程」留下的 FATAL,把它原话带回界面;
//   - 有两类错误 `sing-box check` 查不出来、进程起来之后才报,原样再起一次通常就好:
//     起 tun 撞上没拆完的旧状态(上游 #386)、auto_redirect 提交 nft 时缓冲区满(上游 iStoreOS 2026-10-05);
//   - auto_redirect 在 nftables 那层根本起不来,就关掉它重新生成配置、按纯 tun 再起一次;
//   - 确认在跑之后再在后台盯一阵,晚发生的崩溃照样降级或回滚。
//
// 具体实现放在 internal/kernelwatch(sing-box 与 mihomo 两条流程共用),这里只留本包用到的封装。

import (
	"context"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/kernelwatch"
)

var (
	// auto_redirect 在 nftables 这一层起不来(EEXIST / ENOENT / 缺 nf_tables)。
	autoRedirectFatal = kernelwatch.AutoRedirectFatal
	// 起 tun 网卡、路由、策略路由那一步失败,多半是上一个内核还没拆完。
	tunStartFatal = kernelwatch.TunStartFatal
	// auto_redirect 那类里的临时性错误:nft 批量提交时接收缓冲区塞满,或一时分配不到内存。
	transientRedirectFatal = kernelwatch.TransientFatal
)

// 重试间隔:tun 撞旧状态等 2 秒再起;临时性错误按 2 / 5 / 10 秒最多三次(上游同值)。
var (
	startRetrySettle = kernelwatch.StartRetrySettle
	transientWaits   = kernelwatch.TransientWaits
)

// logMark 是重启之前记下的日志位置:最后一行,和已经出现过的进程号。
type logMark = kernelwatch.Mark

func pidOf(line string) string { return kernelwatch.PidOf(line) }

func markOf(lines []string) logMark { return kernelwatch.MarkOf(lines) }

// lastFatal 取标记之后最后一条 FATAL,去掉 syslog 前缀和终端色码,只留内核自己那句话。
// 标记那一行还在就只看它后面的;缓冲转了一圈找不到它,就只看没出现过的进程号。
func lastFatal(lines []string, mark logMark, newPidsOnly bool) string {
	return kernelwatch.LastFatal(lines, mark, newPidsOnly)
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
	inner        kernelwatch.Retry
}

// next 按这次的 FATAL 决定要不要再起一次、等多久。
func (r *startRetry) next(fatal string) (time.Duration, bool) {
	r.inner.AutoRedirect = r.autoRedirect
	return r.inner.Next(fatal)
}

// kernelLogMark 重启前记标记;没配置日志读取(KernelLog 为 nil)就是空标记,后面也读不出 FATAL。
func (d *Deployer) kernelLogMark(ctx context.Context) logMark {
	if d.KernelLog == nil {
		return markOf(nil)
	}
	return markOf(d.KernelLog(ctx))
}

// kernelFatalLines 读内核日志;没配置返回 nil。
func (d *Deployer) kernelLogLines(ctx context.Context) []string {
	if d.KernelLog == nil {
		return nil
	}
	return d.KernelLog(ctx)
}

// lastKernelFatal 重启之后取这次留下的 FATAL;没配置或读不到返回空串。
func (d *Deployer) lastKernelFatal(ctx context.Context, mark logMark) string {
	return lastFatal(d.kernelLogLines(ctx), mark, false)
}
