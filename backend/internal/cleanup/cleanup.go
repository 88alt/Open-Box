// Package cleanup 实现 `openbox-backend cleanup`:卸载前把后端对系统做过的改动撤销掉。
//
// 为什么单独做一个子命令(M6 第五节):卸载脚本要先把「DNS 还指着内核」「虚拟终端还在」这类改动收干净,
// 再删二进制。如果脚本自己去拆,顺序和判断条件就和后端里的那份逻辑各写一遍,两边一定会漂;
// 让后端自己拆,脚本只看退出码。
//
// 顺序(与 internal/factoryreset 停内核那一步同源,不能颠倒):
//  1. 撤销 DNS 接管。内核已经停了也要撤——dnsmasq 还指着一个不存在的上游,整个局域网就没 DNS 了。
//  2. 停内核服务并确认真的停了(读一次状态,不信命令的退出码)。
//  3. 拆虚拟终端(网络命名空间 + veth + 状态文件),可重复执行。
//
// 前几步尽力而为:哪一步失败都记下来继续走,只有最后一步例外——拆虚拟终端无论前面成败都要执行。
// 留着 netns/veth 才是这条例外要消灭的东西,而它恰好排在最容易失败的 DNS 之后,不能让它被跳过。
// 错误全部做完再合并返回,调用方看非 0 与原因即可。
// 读不到服务管理器(开发机、没有 procd / systemd)时跳过 1~2 里的停服务部分,不算失败。
package cleanup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

const (
	// defaultStopWait 是等内核退出的总预算:与 openwrt/initd/openbox 的 OPENBOX_TERM_TIMEOUT
	// (15 秒,SIGTERM 后内核拆表/删路由的时间)+ 几秒余量对齐。
	defaultStopWait = 20 * time.Second
	// stopPollInterval 是轮询间隔。内核正常收尾只要几百毫秒,0.5 秒足够及时又不烧 CPU。
	stopPollInterval = 500 * time.Millisecond
	// teardownBudget 是拆虚拟终端的独立预算。几条 ip 命令正常不到一秒,留 15 秒兜住
	// 「命名空间里还有进程要杀」的情况。这笔预算不受调用方 ctx 取消影响,见 Run 第 4 步。
	teardownBudget = 15 * time.Second
	// 前几步各自的子超时。连同拆终端合计须小于卸载脚本的 timeout 90;
	// 没有 timeout 命令的系统上,这是唯一能保证走到拆终端那一步的东西。
	statusBudget = 5 * time.Second
	dnsBudget    = 30 * time.Second
	kernelBudget = 30 * time.Second
	// stepGrace 是子超时 / 取消之后留给该步自己返回错误的时间,过了就不再等。
	stepGrace = time.Second
)

// bounded 在 budget 内执行 fn;到期(或 ctx 取消)后最多再等 stepGrace 就放弃等待。
// 单靠 ctx 不够:外部命令的子进程握着输出管道时,被取消的命令仍可能不返回。
// 结果走通道返回,放弃之后 fn 不会再写调用方的变量。
func bounded[T any](ctx context.Context, budget time.Duration, fn func(context.Context) (T, error)) (T, error) {
	sctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	type out struct {
		v   T
		err error
	}
	ch := make(chan out, 1)
	go func() {
		v, err := fn(sctx)
		ch <- out{v, err}
	}()
	select {
	case o := <-ch:
		return o.v, o.err
	case <-sctx.Done():
	}
	select {
	case o := <-ch:
		return o.v, o.err
	case <-time.After(stepGrace):
		var zero T
		return zero, fmt.Errorf("这一步没有按时返回:%w", sctx.Err())
	}
}

// Controller 是读 / 停内核服务的最小接口(*system.Services 满足),测试里换假的。
type Controller interface {
	Status(ctx context.Context, name string) (system.ServiceInfo, error)
	Do(ctx context.Context, name, action string) (system.ActionResult, error)
}

// StatusInvalidator 让缓存的状态立刻失效。*system.Services 满足;测试里可以不实现。
//
// 为什么必须有:Services.Status 有 2 秒的短 TTL 缓存(系统命令太贵,面板多处同时问)。
// cleanup 自己调的是 Do(),它内部只清一次缓存;如果调用方(HK 里共用一个 *Services)在这之间
// 已经读过状态,紧接着那次核对就有可能读到停止前的旧值——查到「还在运行」而内核其实已经停了。
// 所以核对前强制再清一次。
type StatusInvalidator interface {
	InvalidateStatus(name string)
}

// DNSRevert 撤销 DNS 接管(*dnssync.Coordinator 满足)。
type DNSRevert interface {
	BeforeKernelStop(ctx context.Context) error
}

// Teardowner 拆虚拟终端(*system.VTermNet 满足)。可重复执行,没有遗留什么也不做。
type Teardowner interface {
	Teardown(ctx context.Context) error
}

// Result 是这次清理做了什么,给命令行输出用。
type Result struct {
	// DNSReverted:调过撤销 DNS 接管并且成功(没有接管过也算成功)。
	DNSReverted bool `json:"dnsReverted"`
	// KernelWasRunning:动手前内核在运行。
	KernelWasRunning bool `json:"kernelWasRunning"`
	// KernelStopped:结束时确认内核不在运行。管不了服务管理器时是 false。
	KernelStopped bool `json:"kernelStopped"`
	// TerminalRemoved:拆虚拟终端这一步跑过并且成功。
	TerminalRemoved bool `json:"terminalRemoved"`
	// Managed:读到了服务管理器(OpenWrt 的 init.d / systemd)。false 表示内核服务管不了,已跳过。
	Managed bool `json:"managed"`
}

// Service 执行一次卸载前清理。
type Service struct {
	Services    Controller // 为空 = 不管内核服务
	CoreService string     // 内核的服务名
	DNS         DNSRevert  // 为空 = 不管 DNS 接管
	VTerm       Teardowner // 为空 = 不管虚拟终端
	Log         *slog.Logger
	// StopTimeout 是停内核后等它真的退出的总时长。0 = 默认 20 秒;负数 = 不等待(只查一次)。
	StopTimeout time.Duration
}

func (s *Service) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

// Run 执行清理。错误已经带上是哪一步失败的,调用方直接打到 stderr 即可。
//
// 前几步失败不中断:卸载没有回滚可言,少做一步只是多留一点残留,做完了再一起报。
// 唯一不允许跳过的是第 4 步拆虚拟终端——它排在最容易失败的 DNS 之后,旧写法一旦 DNS
// 报错就把它跳过,正好留下这条例外要消灭的 netns/veth。
func (s *Service) Run(ctx context.Context) (Result, error) {
	var res Result
	var errs []error

	// 1. 先看一眼内核在不在跑:要在撤销 DNS 之前读,撤销本身可能让内核重载配置
	var (
		running bool
		managed bool
	)
	if s.Services != nil {
		info, err := bounded(ctx, statusBudget, func(c context.Context) (system.ServiceInfo, error) {
			return s.Services.Status(c, s.CoreService)
		})
		switch {
		case errors.Is(err, system.ErrNoInit):
			// 没有服务管理器:开发机 / 容器里跑,内核服务这一步管不了,不算失败
			s.log().Warn("没有服务管理器,跳过内核服务", "err", err)
		case err != nil:
			errs = append(errs, fmt.Errorf("读不到内核服务的状态:%w", err))
		default:
			managed, running = true, info.Running
		}
	}
	res.Managed = managed
	res.KernelWasRunning = running

	// 2. 撤销 DNS 接管。内核已经停了也要撤:接管留在 dnsmasq 里指着一个没在运行的内核,整个局域网就没有 DNS
	if s.DNS != nil {
		if _, err := bounded(ctx, dnsBudget, func(c context.Context) (struct{}, error) {
			return struct{}{}, s.DNS.BeforeKernelStop(c)
		}); err != nil {
			errs = append(errs, err)
		} else {
			res.DNSReverted = true
		}
	}

	// 3. 停内核并确认。前两步失败也照做:卸载本来就要停内核,这里不停只会靠脚本后面那次 stop 兜底。
	if managed {
		if _, err := bounded(ctx, kernelBudget, func(c context.Context) (struct{}, error) {
			return struct{}{}, s.stopKernel(c, running)
		}); err != nil {
			errs = append(errs, err)
		} else {
			res.KernelStopped = true
		}
	}

	// 4. 拆虚拟终端。必须执行,所以不用调用方的 ctx:卸载脚本是 timeout 90,面板那边是 procd 的
	// SIGTERM,两者都先取消 ctx 再杀进程;用 WithoutCancel + 独立预算,让这一步拿到自己的时间。
	// 放在最后仍然成立:拆之前内核已经停过,不会再有探测占着命名空间。
	if s.VTerm != nil {
		tctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), teardownBudget)
		err := s.VTerm.Teardown(tctx)
		cancel()
		if err != nil {
			errs = append(errs, fmt.Errorf("拆虚拟终端失败:%w", err))
		} else {
			res.TerminalRemoved = true
		}
	}

	if err := errors.Join(errs...); err != nil {
		s.log().Error("卸载前清理没有全部做成", "err", err)
		return res, err
	}
	s.log().Info("卸载前清理完成", "dns", res.DNSReverted, "kernelStopped", res.KernelStopped, "terminal", res.TerminalRemoved)
	return res, nil
}

// stopKernel 停内核并确认真的停了。running 是动手前的状态。
//
// 三个坑,都是实测踩出来的:
//
//  1. stop 的退出码不能当失败。/etc/init.d/<name> stop 在 USE_PROCD=1 下的实现是
//     procd_lock; stop_service; procd_kill,而 procd_kill 是 `ubus call service delete`。
//     只要内核没注册到 procd(从没 start 过、或服务刚被停过),这条 ubus 调用就返回
//     "Command failed: Not found",脚本以非 0 退出——但内核本来就没在跑,目的已经达到。
//     旧代码这里直接 return "停止内核失败" 并立刻中止,后面拆虚拟终端、卸载全都不做,
//     用户看到的就是「装了但停不下来」。(2026-12-03 真机:cleanup 报错,而 ps 里内核只有 20M。)
//
//  2. 停止后的核对必须清缓存。Status 有 2 秒 TTL,不清就可能在读到 stop 之前的旧值。
//
//  3. 停止之后要等它真的退出。procd 收到 delete 后发 SIGTERM 就返回,内核还在拆 nft 表、
//     删路由和 tun 网卡(openwrt/initd/openbox 里 OPENBOX_TERM_TIMEOUT=15 就是为这个)。
//     立刻查状态会看到 still running,但那不是"停不下来",只是"还没停完"。
//
// 所以:只在「stop 之后等了足够久、状态仍然是 running」时才认失败。
func (s *Service) stopKernel(ctx context.Context, running bool) error {
	if running {
		out, err := s.Services.Do(ctx, s.CoreService, "stop")
		if err != nil {
			return fmt.Errorf("停止内核失败:%w", err)
		}
		if !out.OK {
			// 这里不能直接判失败:见上面第 1 条。内核到底停没停,由下面的核对说了算。
			s.log().Warn("stop 退出码非 0,改为核对实际状态",
				"code", out.Code, "stderr", out.Stderr)
		}
	}

	after, err := s.waitKernelStopped(ctx)
	if err != nil {
		return err
	}
	if after.Running {
		return errors.New("已发出停止命令,内核仍在运行")
	}
	return nil
}

// waitKernelStopped 等内核退出,返回最后一次读到的状态。
//
// 总等待上限与内核自己收尾的预算对齐:OPENBOX_TERM_TIMEOUT(15 秒)+ 几秒余量。
// 只在 ctx 还有时间的时候等;ctx 先到期就把最后一次结果交回去,由调用方报错。
func (s *Service) waitKernelStopped(ctx context.Context) (system.ServiceInfo, error) {
	deadline := time.Now().Add(s.stopWait())

	var last system.ServiceInfo
	for {
		if inv, ok := s.Services.(StatusInvalidator); ok {
			inv.InvalidateStatus(s.CoreService)
		}
		info, err := s.Services.Status(ctx, s.CoreService)
		if err != nil {
			return info, fmt.Errorf("停止内核后读不到服务状态:%w", err)
		}
		last = info
		if !info.Running {
			return last, nil
		}
		if !time.Now().Before(deadline) {
			return last, nil
		}
		// ctx 已经被取消就不用再等了,免得白等到超时
		if err := ctx.Err(); err != nil {
			return last, nil
		}
		select {
		case <-ctx.Done():
			return last, nil
		case <-time.After(stopPollInterval):
		}
	}
}

// stopWait 是等内核退出的总预算。负数为 0(测试里用来不等待)。
func (s *Service) stopWait() time.Duration {
	if s.StopTimeout < 0 {
		return 0
	}
	if s.StopTimeout > 0 {
		return s.StopTimeout
	}
	return defaultStopWait
}
