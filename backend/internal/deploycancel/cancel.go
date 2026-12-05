// Package deploycancel 传递「这次部署已经被停止取消了」这件事(上游 api/deploy-runner.mjs 的 isCancelled)。
//
// 上游每次部署排队时记下 stopGeneration,「停止内核」「手动回滚」把它加一,部署在几个步骤边界上比对
// 代次,一变就退出、不再往下动系统(不留半接管状态、不把用户刚停掉的内核又拉起来)。
//
// 我们的部署是同步调用、没有 job 句柄,所以把这层判定挂在 context 上:deploystate 放进去,
// 部署流程在检查点上读。这样 singbox / mihomo 不必认识 deploystate,依赖方向不变。
package deploycancel

import "context"

type ctxKey struct{}

// With 把取消判定挂到 ctx 上。nil = 不挂(永远不取消,给测试和 CLI 直接调用的路径用)。
func With(ctx context.Context, cancelled func() bool) context.Context {
	if cancelled == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, cancelled)
}

// Cancelled 问这次部署有没有被停止取消。没有挂判定就是 false。
//
// 注意 context.WithoutCancel 保留 value,所以部署里那些「不受请求取消影响」的子 context
// (apply 阶段)照样读得到这个判定 —— 停止是用户的新动作,不是请求断开。
func Cancelled(ctx context.Context) bool {
	f, ok := ctx.Value(ctxKey{}).(func() bool)
	return ok && f != nil && f()
}
