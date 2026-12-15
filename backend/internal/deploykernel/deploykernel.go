// Package deploykernel 按 <ConfigDir>/router-kernel 选一条部署流程:
// sing-box 走 singbox.Deployer(写 config.json),mihomo 走 mihomo.Deployer(写 mihomo.yaml)。
//
// 为什么需要这一层:两条流程的配置文件名、控制接口地址与密钥、健康检查方式都不同。早先只有 sing-box
// 一条,于是设备跑 mihomo 时点「部署」会写错文件、重启服务、再用 sing-box 的 secret 做健康检查(必然 401),
// 回滚还要再重启一次内核——真机上把正在用的连接打断过(2026-11-25)。现在按内核分派,并且两条流程
// 各自都做「校验 → 备份 → 原子替换 → 重启 → 健康检查 → 失败回滚」。
package deploykernel

import (
	"context"

	"github.com/timeflysoon/Open-Box/backend/internal/mihomo"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// KernelReader 读当前路由器内核(system.ReadRouterKernel 经闭包传入)。
type KernelReader func() (string, error)

// Runner 是一次部署。
type Runner func(ctx context.Context) singbox.DeployResult

// Deployer 按内核分派。
type Deployer struct {
	// Kernel 读当前内核;nil 时按 sing-box。
	Kernel KernelReader
	// SingBox / Mihomo 是两条流程;缺哪条就在命中它时如实报错,而不是悄悄退回另一条。
	SingBox Runner
	Mihomo  MihomoDeployer
	// Service / ServiceName 非空时,部署失败后关掉内核的开机自启(上游 api/deploy-runner.mjs:
	// 回滚过的阶段、或内核没在跑,就把自启关掉)。否则失败后重启设备,procd 会按磁盘上那份
	// 没验证过的配置把内核拉起来,等于开机指向一份坏的配置。
	Service     ServiceControl
	ServiceName string
}

// ServiceControl 是关自启要用到的服务管理(*system.Services 满足)。
type ServiceControl interface {
	Status(ctx context.Context, name string) (system.ServiceInfo, error)
	Do(ctx context.Context, name, action string) (system.ActionResult, error)
}

// rolledBackStages 是「已经回滚过」的阶段(上游 deploy-runner.mjs 的 ROLLED_BACK_STAGES)。
var rolledBackStages = map[string]bool{
	singbox.StageStart:  true,
	singbox.StageVerify: true,
	singbox.StageError:  true,
}

// MihomoDeployer 是 mihomo 那条流程的接口(mihomo.Deployer 满足)。
type MihomoDeployer interface {
	Deploy(ctx context.Context) mihomo.DeployResult
}

// Deploy 选一条流程跑。返回类型统一成 singbox.DeployResult(两者字段完全同形,前端只认这个形状)。
func (d *Deployer) Deploy(ctx context.Context) singbox.DeployResult {
	kernel := system.KernelSingBox
	if d.Kernel != nil {
		got, err := d.Kernel()
		if err != nil {
			return singbox.DeployResult{Stage: singbox.StageError, BadTags: []string{},
				Message: "读不到当前路由器内核,为安全起见没有改动:" + err.Error()}
		}
		if got != "" {
			kernel = got
		}
	}
	if kernel == system.KernelMihomo {
		if d.Mihomo == nil {
			return singbox.DeployResult{Stage: singbox.StageError, BadTags: []string{},
				Message: "当前路由器内核是 mihomo,但这条构建没有配置 mihomo 部署流程,没有改动"}
		}
		r := d.Mihomo.Deploy(ctx)
		return d.settle(singbox.DeployResult{OK: r.OK, Stage: r.Stage, Message: r.Message, Warning: r.Warning, BadTags: r.BadTags,
			Kernel: r.Kernel, RolledBack: r.RolledBack, Busy: r.Busy, Watch: watchOf(r.Watch)})
	}
	if d.SingBox == nil {
		return singbox.DeployResult{Stage: singbox.StageError, BadTags: []string{},
			Message: "当前路由器内核是 sing-box,但这条构建没有配置 sing-box 部署流程,没有改动"}
	}
	return d.settle(d.SingBox(ctx))
}

// watchOf 把 mihomo 那条的盯防结果翻成统一的形状。两条流程各返回自己包里的 DeployResult,
// 内容同形但类型不同,这里转一手(只在后台跑一次,开销可以忽略)。
func watchOf(w func(ctx context.Context) *mihomo.DeployResult) func(ctx context.Context) *singbox.DeployResult {
	if w == nil {
		return nil
	}
	return func(ctx context.Context) *singbox.DeployResult {
		r := w(ctx)
		if r == nil {
			return nil
		}
		return &singbox.DeployResult{OK: r.OK, Stage: r.Stage, Message: r.Message, BadTags: r.BadTags}
	}
}

// settle 是部署流水线的收尾(上游 api/deploy-runner.mjs):失败时按「回滚过的阶段、或内核
// 没在跑」关掉开机自启。成功时的 enable 在各条部署流程里自己做。
// 关自启失败不改写结果 —— 内核和配置那边已经定局,这只是个标志位。
func (d *Deployer) settle(r singbox.DeployResult) singbox.DeployResult {
	if r.OK || r.Busy || d.Service == nil || d.ServiceName == "" {
		return r
	}
	disable := rolledBackStages[r.Stage]
	if !disable {
		if info, err := d.Service.Status(context.Background(), d.ServiceName); err == nil && !info.Running {
			disable = true
		}
	}
	if disable {
		_, _ = d.Service.Do(context.Background(), d.ServiceName, "disable")
	}
	return r
}
