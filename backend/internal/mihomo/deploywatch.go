package mihomo

// mihomo 部署流程里跟内核日志打交道的几件事。
//
// 上游 v0.1.511 的 mihomo 路径**没有**「确认在跑之后继续盯」的后台盯防,也没有 auto_redirect 降级
// (实测:0 秒崩约 20 秒后判失败并恢复原内核设置;1/2/8/20/50 秒崩都是 running,不回收、不降级),
// 所以这里只剩三样:三类 FATAL 的正则、按原话决定要不要原样再起一次、以及回滚到直连的那句提示。
//
// mihomo 的日志格式(sing-tun 的 `configure tun interface` / `auto redirect`)与 sing-box 不同,
// 所以三类 FATAL 各用一套正则;判断逻辑本身在 internal/kernelwatch 里共用。

import (
	"context"
	"regexp"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/kernelwatch"
)

// mihomo / sing-tun 的原话。sing-tun 把错误包成 `configure tun interface: ...`、
// `auto redirect: ...`(listener/sing_tun/server.go),和 sing-box 的措辞不一样,所以换一套正则;
// 临时性错误(nft 缓冲区满 / 一时分配不到内存)两边用的是同一批系统错误串,沿用默认值。
var (
	mihomoAutoRedirectFatal = regexp.MustCompile(`(?i)auto.?redirect`)
	mihomoTunStartFatal     = regexp.MustCompile(`(?i)configure tun interface`)
)

func mihomoComm() kernelwatch.Comm {
	return kernelwatch.Comm{
		Name:              "mihomo",
		AutoRedirectFatal: mihomoAutoRedirectFatal,
		TunStartFatal:     mihomoTunStartFatal,
	}
}

// mihomoRetry 记「起内核失败后还能再起几次」(上游 deployConfig 的 startRetried / transientRetries)。
type mihomoRetry struct {
	autoRedirect bool
	inner        kernelwatch.Retry
}

// next 按这次的 FATAL 决定要不要再起一次、等多久。
func (r *mihomoRetry) next(fatal string) (time.Duration, bool) {
	r.inner.Comm = mihomoComm()
	r.inner.AutoRedirect = r.autoRedirect
	return r.inner.Next(fatal)
}

// logMark 重启前记下日志位置;没配日志读取就是空标记。
func (d *Deployer) logMark(ctx context.Context) kernelwatch.Mark {
	if d.KernelLog == nil {
		return kernelwatch.MarkOf(nil)
	}
	return kernelwatch.MarkOf(d.KernelLog(ctx))
}

// lastFatal 取标记之后这次留下的 FATAL。
func (d *Deployer) lastFatal(ctx context.Context, mark kernelwatch.Mark, newPidsOnly bool) string {
	if d.KernelLog == nil {
		return ""
	}
	return kernelwatch.LastFatal(d.KernelLog(ctx), mark, newPidsOnly)
}

// autoRedirectOf 这份 mihomo 配置的 tun 是不是开着 auto-redirect。
// 档案里叫 tun.autoRedirect,写出来的 yaml 里叫 tun.auto-redirect(上游同一处)。
// 只用来决定「起不来时要不要原样再起一次」;511 的 mihomo 不做降级。
func autoRedirectOfMihomo(cfg *OrderedMap) bool {
	if cfg == nil {
		return false
	}
	v, ok := cfg.Get("tun")
	if !ok {
		return false
	}
	tun, ok := v.(*OrderedMap)
	if !ok {
		return false
	}
	on, _ := tun.Get("auto-redirect")
	b, _ := on.(bool)
	return b
}

// rollbackSummary 回滚到直连并返回附在提示后面的一句话(上游 rollbackSummary):
// 成功说「已恢复直连」,失败把哪一步、为什么带出来。
func (d *Deployer) rollbackSummary(ctx context.Context) string {
	if d.Rollback != nil {
		summary, _ := d.Rollback(ctx)
		return summary
	}
	if res, err := d.Service.Do(ctx, d.ServiceName, "stop"); err != nil || !res.OK {
		// 步骤名与 deployflow.RollbackToDirect(上游 rollbackToDirect 的 stop-core)一致
		return "恢复直连未完成（stop-core: " + describeService(res, err) + "）"
	}
	return "已恢复直连"
}

// joinNote 把两句话接起来(空的那句不算)。提示里用「;」分隔,与 sing-box 那条同形。
func joinNote(msg, note string) string {
	if note == "" {
		return msg
	}
	return msg + ";" + note
}
