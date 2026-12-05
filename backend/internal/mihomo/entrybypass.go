package mihomo

import (
	"context"

	"github.com/timeflysoon/Open-Box/backend/internal/entrybypass"
)

// 入口旁路的实现搬到了 internal/entrybypass(两个内核共用一份,与上游 system/native-bypass.mjs 的位置一致)。
// 这里保留原来的类型名与函数名,mihomo 的调用点(entrydirect / routeshape / entrynft)不用改。

// EarlierRule 是 bypassPlan 里「排在前面的规则」。
type EarlierRule = entrybypass.EarlierRule

// PendingItem 是 bypassPlan 里一个「要放行、但前面有规则会抢地址」的站点集。
type PendingItem = entrybypass.PendingItem

// BypassPlan 是 core bypassPlan 的结果(上游的 gn)。
type BypassPlan = entrybypass.BypassPlan

// UserList 是一份用户规则集链接的信息。
type UserList = entrybypass.UserList

// CheckedSet 是一个站点集的检查结果。
type CheckedSet = entrybypass.CheckedSet

// TrimmedSet 是被扣过地址的规则集。
type TrimmedSet = entrybypass.TrimmedSet

// EntryBypass 是入口旁路的结论。
type EntryBypass = entrybypass.EntryBypass

// EntryBypassDeps 是 BuildEntryBypass 要的外部东西。
type EntryBypassDeps = entrybypass.Deps

// BuildEntryBypass 对应上游 ii。plan 为 nil、或没有要放行的站点集时,返回空结果(只带 plan 的 fakeIp 与 reason)。
//
// mihomo 的假 IP 池是它自己的两段(fakeIPPools:198.19.0.0/16、2001:2::/49),由这里补进依赖,
// 调用方(entrydirect)不用关心。
func BuildEntryBypass(ctx context.Context, plan *BypassPlan, d EntryBypassDeps) EntryBypass {
	if len(d.FakeIPPools) == 0 {
		d.FakeIPPools = fakeIPPools
	}
	return entrybypass.Build(ctx, plan, d)
}

// containsString 报告 list 里有没有 s。
func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
