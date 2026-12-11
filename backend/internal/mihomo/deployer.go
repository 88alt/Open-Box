package mihomo

// 部署 mihomo:生成 → 写 mihomo.yaml 与伴生文件 → `mihomo -t` 校验 → 原子替换 → 重启 → 健康检查 → 失败回滚。
//
// 与 sing-box 那条流程(internal/singbox.Deployer)是**并列**的,不是替换:两条流程各自的配置文件名、
// 控制接口地址与密钥都不同,由调用方按 <ConfigDir>/router-kernel 选一条走(见 internal/api/deploy 的
// KernelDeployer)。结构照 sing-box 那套来,理由一样:先校验再应用、替换前留一份旧配置、重启后确认
// 控制接口真的答话,否则换回旧的再重启,并如实告诉调用方「回滚了」还是「回滚也失败了」。

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/deploycancel"
	"github.com/timeflysoon/Open-Box/backend/internal/kernelwatch"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
	"github.com/timeflysoon/Open-Box/backend/internal/store"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// 阶段名与 sing-box 那条一致(前端 OpenboxDeployResult.stage 只有这几个值)。
const (
	MihomoStageRunning  = "running"
	MihomoStageConflict = "conflict"
	MihomoStageValidate = "validate"
	// MihomoStageCancelled 是「这次部署被停止取消了」(上游 deploy-runner 的 stage 'cancelled')。
	// 与 sing-box 那条同名同义:不是失败,系统状态由那个停止动作决定。
	MihomoStageCancelled = "cancelled"
	MihomoStageStart     = "start"
	MihomoStageVerify    = "verify"
	MihomoStageError     = "error"
)

// DeployResult 与 singbox.DeployResult 同形(前端只认这个形状)。
type DeployResult struct {
	OK         bool     `json:"ok"`
	Stage      string   `json:"stage"`
	Message    string   `json:"message"`
	BadTags    []string `json:"badTags"`
	RolledBack bool     `json:"rolledBack,omitempty"`
	Busy       bool     `json:"-"`
	// Watch 非 nil:部署已经成功,但内核可能过一会儿才崩(post-start 排在 DNS 解析之后,
	// 节点域名走超时时 nft 那步能拖到第 5 秒才 FATAL)。调用方负责在后台跑它,把结果写回部署状态。
	Watch func(ctx context.Context) *DeployResult `json:"-"`
}

// ServiceControl 是用到的服务管理(*system.Services 满足),与 sing-box 那条同一个接口形状。
type ServiceControl interface {
	Status(ctx context.Context, name string) (system.ServiceInfo, error)
	Do(ctx context.Context, name, action string) (system.ActionResult, error)
}

// Builder 装配一份 mihomo 配置(*kernelgen.Generator 的 MihomoBuild 经适配后满足)。
type Builder interface {
	BuildMihomo(ctx context.Context) (*BuildResult, error)
}

// Deployer 做一次完整的 mihomo 部署。零值字段用默认值:HealthTimeout 20 秒,StableFor 3 秒,Poll 500 毫秒。
type Deployer struct {
	Build Builder
	FS    FS
	Paths ArtifactPaths
	Meta  ArtifactMeta // Kernel 留空时补 "mihomo"
	// DNSMode 读档案此刻的 dns.mode;给了就按它决定 Meta.DNSMasq(每次部署都读,改了模式不用重启后端)。
	DNSMode func(ctx context.Context) string
	Mihomo  string // mihomo 可执行文件(-t 校验与健康检查都用它)
	Home    string // mihomo 的工作目录(-d)
	// Platform 用来判断 OpenWrt 的 dnsmasq 伴生文件要不要写。
	Platform string

	Service     ServiceControl
	ServiceName string

	// Rebuild 按改过的档案重新生成一份配置,profilePatch 是要盖上去的那几项
	// (现在只有一种:{"tun": {"autoRedirect": false}},auto_redirect 起不来时的降级)。
	// nil 表示不降级,直接回滚。
	Rebuild func(ctx context.Context, profilePatch map[string]any) (*BuildResult, error)
	// KernelLog 读内核的日志行(syslog 里带 `mihomo[pid]:` 的那些)。没配置就跳过 FATAL 判定,
	// 起不来时只能报「内核启动后未在运行」—— 用户看不到内核对什么不满。
	KernelLog func(ctx context.Context) []string
	// VerifySettle 是起完后「第二眼」的间隔,零值用上游的 3 秒(测试里调小)。
	VerifySettle time.Duration

	// Conflicts 与 sing-box 那条同义(上游 deploy.mjs 第 1 步,无条件检测)。
	Conflicts func(ctx context.Context) ([]string, error)
	// AfterWrite / Firewall / Precheck / Rollback 与 sing-box 那条同义,顺序也一样:
	// 落盘 → DNS 接管 → 防火墙 → 重启前预检 → 重启 → 健康检查(上游 system/deploy.mjs 第 4~8 步)。
	AfterWrite func(ctx context.Context) error
	Firewall   func(ctx context.Context, tunDevice string) error
	Precheck   func(ctx context.Context) error
	Rollback   func(ctx context.Context) (summary string, ok bool)
	// SaveSelections 非 nil:部署成功后存下这次装配出的选中项。
	SaveSelections func(map[string]any) error
	// Track 记录「这份配置是用哪些输入生成的」(与 sing-box 那条同义)。
	// 之前 mihomo 这条完全没有它,于是在 mihomo 内核下部署成功后 pendingRestart 永远清不掉
	// ——真机 2026-11-26:改 testUrl 后 pending:true,部署成功仍 pending:true(reasons:[nodes])。
	Track singbox.Tracker
	// SavePlan 非 nil:部署成功(内核健康)后调用,把这份配置对应的故障转移计划存下来
	// (与 sing-box 那条同义)。之前 mihomo 这条也漏了它,导致在 mihomo 下配了 failover 组、
	// 部署成功后 failover.json 仍是空的、failover/status 的 groups 也一直空
	// ——真机 2026-11-26 用带 lanes 的 failover 组复现。
	SavePlan func(failover any) error
	// RecordNodeDirect 把这次部署时解析出的「节点域名 → 直连 IP 段」写进 config.meta.json
	// (上游 system/deploy.mjs 里 mihomo 部署时写的那份)。nil = 不做记录(老调用方)。
	// 规则路由的内联要用它:config.json 里的 obnode-direct-ip 还是切内核之前的解析结果。
	RecordNodeDirect func(resolution any) error
	// RecordFirstLayer 在 DNS 接管之后(与上游写 config.meta.json 的时机一致)把这次部署的第一层判定
	// 写进 config.meta.json 的 firstLayer;nil = 不写(老调用方)。
	RecordFirstLayer func(firstLayer map[string]any) error

	HealthTimeout time.Duration
	StableFor     time.Duration
	Poll          time.Duration

	mu sync.Mutex
	// gen 是代次:每开始一次部署 +1。后台盯防据此判断「又有新的部署开始了,我这份已经过时」
	// (上游 deploy-runner 的 isStale),否则上一次的盯防会把新部署的结果覆盖掉。
	gen atomic.Int64
}

func (d *Deployer) fs() FS {
	if d.FS != nil {
		return d.FS
	}
	return OSFS{}
}

func (d *Deployer) healthTimeout() time.Duration {
	if d.HealthTimeout > 0 {
		return d.HealthTimeout
	}
	return 20 * time.Second
}

func (d *Deployer) stableFor() time.Duration {
	if d.StableFor > 0 {
		return d.StableFor
	}
	return 3 * time.Second
}

func (d *Deployer) poll() time.Duration {
	if d.Poll > 0 {
		return d.Poll
	}
	return 500 * time.Millisecond
}

func (d *Deployer) applyBudget() time.Duration {
	return 2*d.healthTimeout() + 3*time.Minute
}

func mihomoFail(stage, msg string, bad []string) DeployResult {
	if bad == nil {
		bad = []string{}
	}
	return DeployResult{Stage: stage, Message: msg, BadTags: bad}
}

// PrevPath 是上一份配置的备份(替换前写)。
func (d *Deployer) PrevPath() string { return d.Paths.Config + ".prev" }

// Deploy 做一次完整部署。
func (d *Deployer) Deploy(ctx context.Context) DeployResult {
	if !d.mu.TryLock() {
		r := mihomoFail(MihomoStageError, "已有一次部署正在进行,请稍后再试", nil)
		r.Busy = true
		return r
	}
	defer d.mu.Unlock()

	if d.Build == nil || d.Service == nil || d.Paths.Config == "" || d.ServiceName == "" {
		return mihomoFail(MihomoStageError, "部署没有配置完整(缺少配置生成、服务管理或路径)", nil)
	}
	// 这次部署的代次:后台盯防拿它判断自己是不是已经过时了。
	d.gen.Add(1)

	// 1. 冲突检测:别的代理工具在跑就不启动,一个文件都不写、内核不动(上游 deploy.mjs 第 1 步,
	// 无条件检测 —— 内核自己在跑时也一样:两边都要接管防火墙、DNS 和路由,同时跑只会互相踩)。
	if d.Conflicts != nil {
		if names, err := d.Conflicts(ctx); err == nil && len(names) > 0 {
			return mihomoFail(MihomoStageConflict, mihomoConflictMessage(names), nil)
		}
	}
	// 2. 先摸清现状
	before, err := d.Service.Status(ctx, d.ServiceName)
	if err != nil {
		return mihomoFail(MihomoStageError, "读不到内核服务的状态,为安全起见没有改动:"+err.Error(), nil)
	}
	prev, err := os.ReadFile(d.Paths.Config)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return mihomoFail(MihomoStageError, "读不到当前的配置文件,为安全起见没有改动:"+err.Error(), nil)
	}
	hadPrev := err == nil

	// 2. 取指纹 → 生成 → 先在临时路径落盘 → mihomo -t 校验。到这里都没碰正式配置。
	// 指纹必须在生成之前取:生成过程中会顺带刷新规则集等输入,事后再取就和这份配置对不上了。
	fp := d.snapshot(ctx)
	res, err := d.Build.BuildMihomo(ctx)
	if err != nil {
		return mihomoFail(MihomoStageValidate, "生成配置失败:"+err.Error(), nil)
	}
	text, err := MarshalYAML(res.Config)
	if err != nil {
		return mihomoFail(MihomoStageValidate, "序列化配置失败:"+err.Error(), nil)
	}
	tmp := d.Paths.Config + ".candidate"
	if err := d.fs().WriteFile(tmp, text, 0o600); err != nil {
		return mihomoFail(MihomoStageValidate, "写临时配置文件失败:"+err.Error(), nil)
	}
	defer os.Remove(tmp)
	if err := Check(ctx, d.Mihomo, tmp, d.Home, 0); err != nil {
		var ce *CheckError
		if !errors.As(err, &ce) {
			// 不是「配置不合法」:找不到 mihomo、超时、跑不起来。照实说,不归因。
			return mihomoFail(MihomoStageValidate, err.Error(), nil)
		}
		// 归因(与 sing-box 那条同两步,见 validate.go):先按完整配置定位内核报错说的是哪个节点 / 组;
		// 定位不到才把配置按节点逐个探测一遍,把坏节点名字塞进 badTags。
		raw := FirstLine(ce.Output)
		cfg, perr := ParseYAML(text)
		if perr != nil {
			return mihomoFail(MihomoStageValidate, ce.Error(), nil)
		}
		desc := DescribeConfigError(raw, cfg, res.Nodes, res.Subscriptions, nil)
		if !desc.Located {
			bad, _ := AttributeBadNodes(ctx, d.Mihomo, d.Home, filepath.Dir(d.Paths.Config), cfg)
			desc = DescribeConfigError(raw, cfg, res.Nodes, res.Subscriptions, bad)
		}
		return mihomoFail(MihomoStageValidate, "mihomo 校验未通过:"+desc.Message, desc.BadTags)
	}

	// 校验通过、还没动系统:排队或校验期间用户点了停止,就到这里为止(上游 deploy.mjs 第 3 步
	// 之后那个检查点)。一个文件都没写,内核也没动,所以不需要回滚。
	if deploycancel.Cancelled(ctx) {
		return mihomoFail(MihomoStageCancelled, "部署被「停止」取消,没有改动系统", nil)
	}

	// 3. 应用。从这里起不再理会请求取消
	actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), d.applyBudget())
	defer cancel()

	if hadPrev {
		if err := store.WriteFileAtomic(d.PrevPath(), prev, 0o600); err != nil {
			return mihomoFail(MihomoStageError, "备份旧配置失败,未应用:"+err.Error(), nil)
		}
	}
	meta := d.artifactMeta(actx, res)
	if err := WriteArtifacts(d.fs(), d.Paths, res, meta); err != nil {
		// 写失败时尽量把旧配置放回去(WriteArtifacts 是逐个文件写的,可能写了一半)
		if hadPrev {
			_ = store.WriteFileAtomic(d.Paths.Config, prev, 0o600)
		}
		return mihomoFail(MihomoStageError, "写入新配置失败,未应用:"+err.Error(), nil)
	}

	// 3b. DNS 接管(上游第 5 步:写盘之后、重启之前)。失败就回直连。
	if d.AfterWrite != nil {
		if err := d.AfterWrite(actx); err != nil {
			return d.toDirect(actx, MihomoStageError, "接管 DNS 失败:"+err.Error())
		}
	}
	// 3b-2. 第一层判定写进 config.meta.json(上游在 DNS 接管之后重写元数据,规则路由原样回传它)。
	if d.RecordFirstLayer != nil && res.FirstLayer != nil {
		if err := d.RecordFirstLayer(res.FirstLayer); err != nil {
			return d.toDirect(actx, MihomoStageError, "写入第一层判定失败:"+err.Error())
		}
	}
	// 3c. 防火墙(上游第 6 步)。
	if d.Firewall != nil {
		if err := d.Firewall(actx, tunDevice); err != nil {
			return d.toDirect(actx, MihomoStageError, "对齐防火墙规则失败:"+err.Error())
		}
	}
	// 3d. 重启前预检(上游第 7 步):二进制 / 配置在不在,再问 tun 设备。
	//
	// 预检之前先看「有没有被停止取消」:DNS / 防火墙已经按新配置改过了、内核还没起,这是半接管
	// 状态,被取消就得回滚到直连(上游 deploy.mjs 第 6 步之后那个检查点)。
	if deploycancel.Cancelled(actx) {
		return d.toDirect(actx, MihomoStageCancelled, "部署被「停止」取消")
	}
	if err := d.precheck(actx); err != nil {
		return d.toDirect(actx, MihomoStageStart, err.Error())
	}

	action := "start"
	if before.Running {
		action = "restart"
	}
	// 4. 重启内核并确认它真的在跑(上游 deploy.mjs 第 8~9 步):重启前记日志标记;起完看两眼
	// (立刻、3 秒后),而不是一眼 —— procd 会把崩掉的内核立刻拉起来形成死循环,只看第一眼正好撞上
	// 「刚起来还没死」的那一瞬;崩了读新进程的 FATAL,按它决定原样再起一次 / 降级纯 tun / 回滚。
	autoRedirect := autoRedirectOfMihomo(res.Config)
	fallbackTried := false
	warning := ""
	retry := mihomoRetry{autoRedirect: autoRedirect}
	var mark kernelwatch.Mark
	for {
		// 降级之后 auto_redirect 已经关了,重试策略要跟着回到「纯 tun」那一套等待(与 sing-box 同)。
		retry.autoRedirect = autoRedirect
		mark = d.logMark(actx)
		sres, serr := d.Service.Do(actx, d.ServiceName, action)
		if serr != nil || !sres.OK {
			return d.toDirect(actx, MihomoStageStart, "内核"+mihomoActionName(action)+"失败:"+describeService(sres, serr))
		}
		crashed := false
		for _, wait := range []time.Duration{0, d.verifySettle()} {
			if wait > 0 && !sleepCtx(actx, wait) {
				return d.crashResult(actx, MihomoStageVerify, "")
			}
			// 内核已经起了:被停止取消的话交给排在后面的那个停止动作去停,这里只要别报成功、
			// 别开自启、别回滚(上游 deploy.mjs 验证循环里的检查点)。
			if deploycancel.Cancelled(actx) {
				return mihomoFail(MihomoStageCancelled, "部署被「停止」取消,内核由随后的停止动作处理", nil)
			}
			// 读不到状态按没在跑处理(上游 serviceStatus 在命令失败时也返回 running:false)
			if st, serr := d.Service.Status(actx, d.ServiceName); serr != nil || !st.Running {
				crashed = true
				break
			}
		}
		var herr, cerr error
		if !crashed {
			// 进程在跑,再确认控制接口答话(比上游多这一道:内核活着但控制接口没起来时也能早点发现)
			var addr, secret string
			if addr, secret, cerr = ControllerFromFile(d.Paths.Config); cerr == nil {
				herr = d.waitHealthy(actx, addr, secret)
				crashed = herr != nil
			} else {
				crashed = true
			}
		}
		if !crashed {
			break
		}
		fatal := d.lastFatal(actx, mark, false)
		if wait, again := retry.next(fatal); again {
			if !sleepCtx(actx, wait) {
				return d.crashResult(actx, MihomoStageVerify, fatal)
			}
			action = "restart"
			continue
		}
		// auto_redirect 在 nftables 那层起不来:关掉它重新生成配置,按纯 tun 再起一次(只试一次)。
		// 只删字段不行 —— 排除表、DNS 改写、入口旁路都跟着变,所以整份重新生成。
		if autoRedirect && !fallbackTried && d.Rebuild != nil && mihomoAutoRedirectFatal.MatchString(fatal) {
			if nb, berr := d.Rebuild(actx, map[string]any{"tun": map[string]any{"autoRedirect": false}}); berr == nil {
				if aerr := d.applyRebuilt(actx, nb); aerr == nil {
					fallbackTried, autoRedirect, res = true, false, nb
					warning = kernelwatch.FallbackWarning(fatal)
					action = "restart"
					continue
				}
			}
		}
		if fatal != "" {
			return d.crashResult(actx, MihomoStageVerify, fatal)
		}
		if cerr != nil {
			return d.toDirect(actx, MihomoStageVerify, "内核已"+mihomoActionName(action)+",但读不到它的控制接口:"+cerr.Error())
		}
		if herr != nil {
			return d.toDirect(actx, MihomoStageVerify, "内核已"+mihomoActionName(action)+",但健康检查没通过:"+herr.Error())
		}
		// 进程没在跑、又没留下 FATAL(被杀 / OOM):上游那句「内核启动后未在运行」
		return d.crashResult(actx, MihomoStageVerify, "")
	}

	note := ""
	// 部署成功 = 这台机器确实要用这个内核,打开它的开机自启(与 sing-box 那条同)。
	// 失败不阻断部署:内核已经在跑,只是重启后不会自动回来,记进提示里。
	if _, eerr := d.Service.Do(actx, d.ServiceName, "enable"); eerr != nil {
		note = "已运行,但设置开机自启失败:" + eerr.Error()
	}
	if d.SaveSelections != nil {
		if err := d.SaveSelections(res.SelectionsAny()); err != nil {
			msg := "选中项没保存成功:" + err.Error()
			if note == "" {
				note = msg
			} else {
				note += ";" + msg
			}
		}
	}
	// 部署成功:记下这次的输入指纹,service/status 的 pendingRestart 据此清零。
	// 之前 mihomo 这条完全没有这一步,真机上「改配置 → 部署」之后 pendingRestart 一直是真。
	d.recordApplied(fp)
	// 存故障转移计划(与 sing-box 那条同义)。漏了它,mihomo 下配了 failover 组也不会有计划。
	if d.RecordNodeDirect != nil {
		if err := d.RecordNodeDirect(res.NodeDirectResolution); err != nil {
			m := "节点直连解析结果没写进部署元数据:" + err.Error()
			if note == "" {
				note = m
			} else {
				note += ";" + m
			}
		}
	}
	if d.SavePlan != nil {
		if err := d.SavePlan(res.Failover); err != nil {
			m := "故障转移计划没保存成功,故障转移状态可能不准:" + err.Error()
			if note == "" {
				note = m
			} else {
				note += ";" + m
			}
		}
	}
	// 确认在跑之后还要在后台盯一阵:晚崩的照样降级或回滚(上游 lateCrashWatch)。
	// 结果由调用方写回部署状态,这里只把「怎么盯」交出去。
	watch := d.lateWatch(mark, autoRedirect, fallbackTried)
	return DeployResult{OK: true, Stage: MihomoStageRunning, Watch: watch,
		Message: joinNote("已应用并正常运行", joinNote(warning, note)), BadTags: []string{}}
}

// artifactMeta 是落盘用的 inputs 快照字段:内核名、生成时间、这条流程要知道的 dnsmasq 口径。
// 正常部署与 auto_redirect 降级后的重新落盘共用一份算法,免得两处各写一遍还对不上。
func (d *Deployer) artifactMeta(ctx context.Context, res *BuildResult) ArtifactMeta {
	meta := d.Meta
	if meta.Kernel == "" {
		meta.Kernel = "mihomo"
	}
	if meta.GeneratedAt.IsZero() {
		meta.GeneratedAt = time.Now()
	}
	if res != nil {
		meta.Failover = res.Failover
		meta.Monitoring = res.Monitoring
		meta.NodeDirectResolution = res.NodeDirectResolution
	}
	if d.DNSMode != nil {
		meta.DNSMasq = d.DNSMode(ctx) == "dnsmasq"
	}
	if meta.DNSMasq {
		meta.DNSMasq = d.Platform == "openwrt"
	}
	return meta
}

// waitHealthy 等到「服务在跑 + 控制接口答话 + 稳定一小会儿仍然如此」。
func (d *Deployer) waitHealthy(ctx context.Context, addr, secret string) error {
	probe := func() error {
		st, err := d.Service.Status(ctx, d.ServiceName)
		if err != nil {
			return fmt.Errorf("读不到服务状态:%w", err)
		}
		if !st.Running {
			return errors.New("内核没有在运行(可能启动后就退出了)")
		}
		return probeMihomoController(ctx, addr, secret)
	}
	deadline := time.Now().Add(d.healthTimeout())
	var last error
	for {
		if last = probe(); last == nil {
			break
		}
		if time.Now().After(deadline) {
			return last
		}
		if !sleepCtx(ctx, d.poll()) {
			return ctx.Err()
		}
	}
	if !sleepCtx(ctx, d.stableFor()) {
		return ctx.Err()
	}
	if err := probe(); err != nil {
		return fmt.Errorf("刚启动时正常,%s 后又出问题:%w", d.stableFor(), err)
	}
	return nil
}

func sleepCtx(ctx context.Context, dur time.Duration) bool {
	t := time.NewTimer(dur)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// probeMihomoController 问 mihomo 的 /version(带 secret)。200 才算控制接口真的起来了。
func probeMihomoController(ctx context.Context, addr, secret string) error {
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	u := url.URL{Scheme: "http", Host: dialControllerAddr(addr), Path: "/version"}
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}}).Do(req)
	if err != nil {
		return errors.New("控制接口还连不上")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("控制接口返回 %d", resp.StatusCode)
	}
	return nil
}

// dialControllerAddr 把监听地址换成本机能连的:空主机 / 0.0.0.0 / :: 换成回环。
func dialControllerAddr(listen string) string {
	listen = strings.TrimSpace(listen)
	if listen == "" {
		return ""
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil || port == "" {
		return listen
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// toDirect 回滚到直连(上游 system/deploy.mjs 的 rollbackToDirect):停内核 → 还原 DNS →
// 撤掉代理侧防火墙规则。不换回旧配置 —— 旧配置留在 .prev 里供人工恢复。
func (d *Deployer) toDirect(ctx context.Context, stage, reason string) DeployResult {
	summary := "已恢复直连"
	if d.Rollback != nil {
		summary, _ = d.Rollback(ctx)
	} else if res, err := d.Service.Do(ctx, d.ServiceName, "stop"); err != nil || !res.OK {
		summary = "恢复直连未完成（stop-core: " + describeService(res, err) + "）"
	}
	return DeployResult{Stage: stage, BadTags: []string{}, RolledBack: true, Message: reason + "," + summary}
}

// precheck 是重启前的核对(上游 deploy.mjs 第 7 步):二进制、配置在不在,再问 tun 设备。
func (d *Deployer) precheck(ctx context.Context) error {
	if _, err := os.Stat(d.Mihomo); err != nil {
		return fmt.Errorf("mihomo 二进制或配置文件缺失")
	}
	if _, err := os.Stat(d.Paths.Config); err != nil {
		return fmt.Errorf("mihomo 二进制或配置文件缺失")
	}
	if d.Precheck != nil {
		return d.Precheck(ctx)
	}
	return nil
}

// mihomoConflictMessage 是检测到别的代理工具在跑时给用户看的话(与上游 system/conflicts.mjs 同一句)。
func mihomoConflictMessage(names []string) string {
	joined := strings.Join(names, "、")
	return "检测到 " + joined + " 正在运行。同一台路由器上不能同时运行两个代理工具,会互相冲突,Open-Box 不启动内核。请先停用 " + joined + "(关掉它的主开关或卸载)再启动。"
}

func describeService(res system.ActionResult, err error) string {
	switch {
	case err != nil:
		return err.Error()
	case res.Stderr != "":
		return res.Stderr
	}
	return fmt.Sprintf("退出码 %d", res.Code)
}

func mihomoActionName(a string) string {
	if a == "restart" {
		return "重启"
	}
	return "启动"
}

// snapshot 在生成配置之前取「这次部署用到的输入」的指纹;取不到只当作没有,部署照常进行
// (与 sing-box 那条同义:取不到就不判断 pendingRestart,而不是让部署失败)。
func (d *Deployer) snapshot(ctx context.Context) singbox.Fingerprint {
	if d.Track == nil {
		return nil
	}
	fp, err := d.Track.Snapshot(ctx)
	if err != nil {
		return nil
	}
	return fp
}

// recordApplied 在部署成功后存指纹。存失败不影响部署结果(系统已经变了,调用方必须拿到真实结果)。
func (d *Deployer) recordApplied(fp singbox.Fingerprint) {
	if d.Track == nil || fp == nil {
		return
	}
	_ = d.Track.Record(fp)
}
