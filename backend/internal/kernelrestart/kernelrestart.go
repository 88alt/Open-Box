// Package kernelrestart 记「面板最近一次重启内核」的时刻。
//
// 内核看门狗(internal/kernelwatchdog)要靠它决定要不要宽限:面板自己刚把内核重启过之后的一小段时间里,
// 内核「没在跑」多半只是还没起来,不该当成异常停机去拉起或熔断(上游 v0.1.511 实测就是这种口径:
// 部署/降级重启之后约 60 秒内看门狗不动作;看门狗自己拉起的不算,下一拍照常看)。
//
// 单独一个包:部署流程(singbox / mihomo)只需要往里记一笔,不必反过来依赖看门狗。
package kernelrestart

import (
	"sync/atomic"
	"time"
)

var last atomic.Int64 // UnixNano;0 = 从没记过

// Mark 记下「面板刚刚重启过内核」。
func Mark() { last.Store(time.Now().UnixNano()) }

// Last 返回最近一次记下的时刻;从没记过返回零值。
func Last() time.Time {
	v := last.Load()
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(0, v)
}
