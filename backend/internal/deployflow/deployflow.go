// Package deployflow 是 sing-box / mihomo 两条部署流程共用的「运行时顺序」。
//
// 目前只有一件事:失败回滚到直连。上游 v0.1.462 的语义是 —— 部署挂了就**回到直连**,不是
// 「换回旧配置再重启」(system/deploy.mjs 的 rollbackToDirect):停内核 → 还原 dnsmasq →
// 撤掉代理相关的防火墙规则。用户要的是能上网,而不是继续跑一份可能同样有问题的旧配置;
// 旧配置也留在 .prev 里,人想手动恢复随时可以。
//
// 每一步各自尽力(一步失败不拦着后面),但失败要如实汇总 —— 否则界面报「已恢复直连」,
// 实际 DNS / 防火墙还停在接管状态。
package deployflow

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// ServiceControl 是回滚用到的服务管理(*system.Services 满足)。
type ServiceControl interface {
	Do(ctx context.Context, name, action string) (system.ActionResult, error)
}

// RollbackToDirect 把机器恢复成直连状态。
type RollbackToDirect struct {
	Service     ServiceControl
	ServiceName string
	// Kind 是服务管理器。Debian / Ubuntu(上游的 systemd 平台)没有 dnsmasq 接管和 uci 防火墙,
	// 这两步没有东西可还原;硬跑的话 uci 不存在 → 回滚步骤失败,界面把一次干净的回滚报成
	// 「恢复直连未完成」(上游 rollbackToDirect 里同一个判断)。
	Kind system.InitKind
	// DNS 还原 dnsmasq(没接管过时什么都不做);nil = 不处理。
	DNS func(ctx context.Context) error
	// Firewall 撤掉代理相关规则(上游 removeProxyRules,保留面板 LAN 放行);nil = 不处理。
	Firewall func(ctx context.Context) error
}

// Failure 是一步失败的原因。
type Failure struct {
	Step    string
	Message string
}

// Result 是回滚的结果。
type Result struct {
	OK       bool
	Actions  []string
	Failures []Failure
}

// Run 依次停内核、还原 DNS、撤防火墙规则,每步互不阻断。
func (r *RollbackToDirect) Run(ctx context.Context) Result {
	var res Result
	step := func(name string, fn func() error) {
		if fn == nil {
			res.Actions = append(res.Actions, name)
			return
		}
		if err := fn(); err != nil {
			res.Failures = append(res.Failures, Failure{Step: name, Message: err.Error()})
			return
		}
		res.Actions = append(res.Actions, name)
	}
	step("stop-core", func() error {
		if r.Service == nil {
			return nil
		}
		ar, err := r.Service.Do(ctx, r.ServiceName, "stop")
		if err != nil {
			return err
		}
		if !ar.OK {
			// 上游只带 stderr / stdout / code,不加自己的话
			msg := strings.TrimSpace(ar.Stderr)
			if msg == "" {
				msg = fmt.Sprintf("code %d", ar.Code)
			}
			return errors.New(msg)
		}
		return nil
	})
	if r.Kind != system.InitSystemd {
		step("restore-dns", func() error {
			if r.DNS == nil {
				return nil
			}
			return r.DNS(ctx)
		})
		// 只撤代理相关规则,不删面板 LAN 放行——否则回滚会把用户返回恢复界面的路都堵死。
		step("remove-firewall", func() error {
			if r.Firewall == nil {
				return nil
			}
			return r.Firewall(ctx)
		})
	}
	res.OK = len(res.Failures) == 0
	return res
}

// RunSummary 跑一次回滚,直接给出「附在失败提示后面的一句话 + 是否每一步都成功」。
func (r *RollbackToDirect) RunSummary(ctx context.Context) (summary string, ok bool) {
	res := r.Run(ctx)
	return res.Summary(), res.OK
}

// Summary 是附在部署失败提示后面的那一句(上游 rollbackSummary):成功说「已恢复直连」,
// 失败把哪一步、为什么带出来,用户才知道路由器此刻是不是还卡在半接管状态。
func (r Result) Summary() string {
	if r.OK {
		return "已恢复直连"
	}
	parts := make([]string, 0, len(r.Failures))
	for _, f := range r.Failures {
		parts = append(parts, f.Step+": "+f.Message)
	}
	return "恢复直连未完成（" + strings.Join(parts, "; ") + "）"
}
