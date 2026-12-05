package mihomo

// 部署「确认在跑」之后的三件事(与 sing-box 那条同义,对齐上游 v0.1.462 system/deploy.mjs 第 8~9 步):
//   - 看两眼的间隔(verifySettle);
//   - auto_redirect 起不来时把降级后的配置写盘,按纯 tun 再起一次(applyRebuilt);
//   - 确认在跑之后继续在后台盯一阵(lateWatch),晚崩的照样降级或回滚。
//
// mihomo 的日志格式(sing-tun 的 `configure tun interface` / `auto redirect`)与 sing-box 不同,
// 所以三类 FATAL 各用一套正则;判断逻辑本身在 internal/kernelwatch 里共用。

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/deploycancel"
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

// verifySettle 是第二眼之前的等待(上游 VERIFY_SETTLE_MS = 3000)。
func (d *Deployer) verifySettle() time.Duration {
	if d.VerifySettle > 0 {
		return d.VerifySettle
	}
	return kernelwatch.VerifySettle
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

// applyRebuilt 把降级重生成的配置写盘(上游的 writeConfigAndMeta + writeEntry)。
// 不动 .prev:那份仍是这次部署之前的配置。
func (d *Deployer) applyRebuilt(ctx context.Context, res *BuildResult) error {
	if res == nil {
		return errors.New("降级后重新生成的配置是空的")
	}
	return WriteArtifacts(d.fs(), d.Paths, res, d.artifactMeta(ctx, res))
}

// errWatchStale 表示这次盯防已经过时,不该再动系统。
var errWatchStale = errors.New("这次部署已经被新的部署取代,后台盯防不再动作")

// inDeployLock 在部署锁里做一件会动系统的事,并在锁里再确认一次自己没过时。
//
// 后台盯防与部署/回滚共用同一把锁(上游 api/deploy-runner.mjs 是把晚崩盯防排在同一个部署任务里
// 串行跑的):盯防正在降级重启时用户再点部署,会拿到「已有一次部署正在进行」,而不是两边同时
// 重启内核;反过来,盯防等完一段发现又有新部署开始了(代次变了),就收手不碰系统。
func (d *Deployer) inDeployLock(gen int64, fn func() error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.gen.Load() != gen {
		return errWatchStale
	}
	return fn()
}

// lateWatch 构造「确认在跑之后继续盯」的那段(上游 deploy.mjs 的 lateCrashWatch)。
func (d *Deployer) lateWatch(mark kernelwatch.Mark, autoRedirect, fallbackTried bool) func(context.Context) *DeployResult {
	gen := d.gen.Load()
	return func(ctx context.Context) *DeployResult {
		w := &kernelwatch.Watcher{
			Comm:          mihomoComm(),
			AutoRedirect:  autoRedirect,
			FallbackTried: fallbackTried,
			Mark0:         mark,
			VerifySettle:  d.verifySettle(),
			Status: func(ctx context.Context) (bool, error) {
				st, err := d.Service.Status(ctx, d.ServiceName)
				if err != nil {
					return false, err
				}
				return st.Running, nil
			},
			Mark: func(ctx context.Context) kernelwatch.Mark { return d.logMark(ctx) },
			Fatal: func(ctx context.Context, m kernelwatch.Mark, newPidsOnly bool) string {
				return d.lastFatal(ctx, m, newPidsOnly)
			},
			Restart: func(ctx context.Context) error {
				return d.inDeployLock(gen, func() error {
					res, err := d.Service.Do(ctx, d.ServiceName, "restart")
					if err != nil {
						return err
					}
					if !res.OK {
						return errors.New(describeService(res, nil))
					}
					return nil
				})
			},
			Rollback: func(ctx context.Context) string {
				// 回滚(停内核 → 还原 DNS → 撤防火墙)也走同一把锁;过时了就不动系统,
				// 这时结论会被「最近一次部署状态」那边丢掉(它按代次判断,与这里同一件事)。
				out := "已恢复直连"
				_ = d.inDeployLock(gen, func() error {
					out = d.rollbackSummary(ctx)
					return nil
				})
				return out
			},
			Sleep: sleepCtx,
			// 新一代部署开始了,或者用户按了停止 / 回滚:都别再用这次部署的结论去动系统
			// (上游 deploy.mjs 的 `if (isStale() || isCancelled())`)。
			IsStale: func() bool { return d.gen.Load() != gen || deploycancel.Cancelled(ctx) },
		}
		if d.Rebuild != nil {
			w.Rebuild = func(ctx context.Context) error {
				return d.inDeployLock(gen, func() error {
					nb, err := d.Rebuild(ctx, map[string]any{"tun": map[string]any{"autoRedirect": false}})
					if err != nil {
						return err
					}
					return d.applyRebuilt(ctx, nb)
				})
			}
		}
		out := w.Run(ctx)
		if out == nil {
			return nil
		}
		return &DeployResult{OK: out.OK, Stage: out.Stage, Message: out.Message, BadTags: []string{}}
	}
}

// crashResult 是「内核起来又没了」的回滚(上游 crashMessage)。
func (d *Deployer) crashResult(ctx context.Context, stage, fatal string) DeployResult {
	return DeployResult{Stage: stage, BadTags: []string{}, RolledBack: true,
		Message: kernelwatch.CrashMessage(fatal, d.rollbackSummary(ctx))}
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
