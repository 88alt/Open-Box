// 延迟与评分的后台保活(对齐上游 v0.1.496)。
//
// 为什么需要:代理页 / 订阅卡片上的节点点阵颜色完全取决于内核返回的 `history`,
// 而 `history` 是内核在**被要求测速时**才追加的。没有保活的话,页面开着不动,
// 内核的 history 会一直是上一次测速的结果——但内核重启、配置重载、或只是时间久了,
// 这些历史就会被清掉,点阵整片变灰。
//
// 实测依据(2026-11-29,设备 192.168.2.5):
//   - 直接读 `/api/controller/proxies`:90 个节点里只有 2 个有 history,点阵 2/55 灰
//   - 手动调一次 `/api/controller/group/AI/delay` 之后,有 history 的节点 2 → 4
//   - 官方面板(dist 里的 `H = setInterval(..., ct)`,`ct = 30000`)按 **30 秒**跑一轮
//   - 两边前端的其它轮询(`system/resources` 22~23 次/45 秒、`service/status` 4 次)本来就是一致的,
//     所以差异不在「刷新周期」,而在「谁去主动测速把 history 续上」
//
// 与上游一致的三条:
//   1. 间隔 30 秒;
//   2. 只在代理页可见时跑(页面切走就停,避免后台空跑烧 CPU);
//   3. 只在**没有其它测速正在进行**时跑,不抢用户手动点「测速」的那一轮。

const KEEPALIVE_INTERVAL_MS = 30_000

export type KeepaliveController = {
  // 立刻跑一轮;返回 promise,便于测试里 await
  runOnce: () => Promise<void>
  // 开始 / 停止
  start: () => void
  stop: () => void
  // 是否正在跑
  isRunning: () => boolean
}

/**
 * 创建保活控制器。
 *
 * @param testVisibleGroups 对「当前可见的组」做一轮延迟测试(由调用方决定测哪些)
 * @param busy 返回 true 表示此刻已有测速在进行,这一轮跳过
 */
export const createLatencyKeepalive = (
  testVisibleGroups: () => Promise<unknown>,
  busy: () => boolean,
): KeepaliveController => {
  let timer: ReturnType<typeof setInterval> | null = null
  let inFlight = false

  const runOnce = async () => {
    // 临时调试:确认保活是否真的被调度
    console.warn('[keepalive] runOnce', { inFlight, busy: busy() })
    if (inFlight || busy()) return
    inFlight = true
    try {
      await testVisibleGroups()
    } catch {
      // 单轮失败不打断保活:下一轮会再试(内核短暂不可用是常态)
    } finally {
      inFlight = false
    }
  }

  const start = () => {
    if (timer) return
    timer = setInterval(() => void runOnce(), KEEPALIVE_INTERVAL_MS)
  }

  const stop = () => {
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  }

  return { runOnce, start, stop, isRunning: () => timer !== null }
}

export { KEEPALIVE_INTERVAL_MS }