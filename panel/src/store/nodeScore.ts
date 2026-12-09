// 节点评分的共享缓存(上游 v0.1.494 代理页用):
// 代理页一屏可能有上百个节点卡,每张卡各自去拉 /api/openbox/node-quality 会把后端打爆,
// 所以这里整页拉一次(先取订阅列表,再按订阅 id 逐条展开节点),按节点名摊平成一张表给卡片查。
//
// 刷新时机:进入代理页时拉一次;后台节点质量是每 10 秒更新的,这里也按 30 秒过期,
// 过期后再进页面会重拉。拿不到就返回空表,卡片上不显示评分那一段(不影响其它功能)。
import { fetchNodeQuality } from '@/api/openbox'
import type { OpenboxQualityGrade, OpenboxQualitySubscription } from '@/api/openbox'
import { ref, watch } from 'vue'

type ScoreEntry = { score: number | null; stale: boolean }

// 订阅整体评分(node-quality 的 subscriptions[].score):订阅卡片上「58 分」那一段用它,
// 按订阅 id 存。字段与上游一样:覆盖率不足 80% 且不是沿用的旧分就不显示,所以 coverage 要带上。
type SubscriptionScoreEntry = {
  score: number | null
  stale: boolean
  scoreAt: number | string | null
  coverage: number
  grade: OpenboxQualityGrade
  provisional: boolean
}

const scores = ref<Record<string, ScoreEntry>>({})
const subscriptionScores = ref<Record<string, SubscriptionScoreEntry>>({})
const loadedAt = ref(0)
const loading = ref(false)

// 评分多久算过期(毫秒)
const TTL = 30_000

export const nodeScore = (name?: string | null): ScoreEntry | null => {
  if (!name) return null
  return scores.value[name] ?? null
}

export const subscriptionScore = (id?: string | null): SubscriptionScoreEntry | null => {
  if (!id) return null
  return subscriptionScores.value[id] ?? null
}

// 一份 subscriptions[] 摊进订阅评分表;后出现的覆盖前面的(与按订阅 id 查的口径一致)
const collectSubscriptionScores = (
  into: Record<string, SubscriptionScoreEntry>,
  subs: OpenboxQualitySubscription[] | undefined,
) => {
  for (const sub of subs ?? []) {
    if (!sub?.id) continue
    into[sub.id] = {
      score: typeof sub.score === 'number' ? sub.score : null,
      stale: sub.scoreStale === true,
      scoreAt: sub.scoreAt ?? null,
      coverage: typeof sub.coverage === 'number' && Number.isFinite(sub.coverage) ? sub.coverage : 0,
      grade: sub.grade,
      provisional: sub.provisional === true,
    }
  }
}

export const nodeScoresLoading = loading

// 拉一次全部节点的评分。force=true 时忽略 TTL(刷新评分按钮用)
export const loadNodeScores = async (force = false) => {
  if (loading.value) return
  const now = Date.now()
  if (!force && loadedAt.value && now - loadedAt.value < TTL) return
  loading.value = true
  try {
    // 后端的 details 要传「订阅 id」才会展开那条订阅的节点(传 'nodes' 这类别的值什么都展开不出来,
    // 评分表就永远是空的)。所以先拿订阅列表,再按订阅逐条展开,一条一页给全部节点。
    const list = await fetchNodeQuality({ allSubscriptions: true })
    const ids = (list.subscriptions ?? []).filter((sub) => sub.total > 0).map((sub) => sub.id)
    const expanded = await Promise.all(
      ids.map((id) => fetchNodeQuality({ allSubscriptions: true, details: id, allNodes: true }).catch(() => null)),
    )
    const next: Record<string, ScoreEntry> = {}
    // 订阅整体评分:列表里就有(订阅额度/评分不依赖节点展开),展开结果再覆盖一次
    const nextSubs: Record<string, SubscriptionScoreEntry> = {}
    collectSubscriptionScores(nextSubs, list.subscriptions)
    for (const res of expanded) {
      collectSubscriptionScores(nextSubs, res?.subscriptions)
      for (const sub of res?.subscriptions ?? []) {
        for (const n of sub.nodes ?? []) {
          // 同名节点在不同订阅里极少见;后出现的覆盖前面的,与按名字查的口径一致
          next[n.tag] = { score: n.score, stale: n.scoreStale === true }
        }
      }
    }
    scores.value = next
    subscriptionScores.value = nextSubs
    loadedAt.value = Date.now()
  } catch {
    // 拉不到就保持上一次的表(首次为空),不弹错、不打断代理页
  } finally {
    loading.value = false
  }
}

// ===== 共享轮询(对齐上游 v0.1.500)=====
// 上游的评分不靠页面手动去拉:只要有节点标签挂在页面上,就自动订阅这一份共享轮询——
// 第一个订阅者进来时立即拉一次(距上次不足 2 秒就等到整 30 秒再拉),之后每 30 秒刷新;
// 标签页不可见时停,重新可见时按距上次的间隔补拉;最后一个订阅者走了就整个停掉。
// main 之前只有代理页 onMounted 拉一次,订阅管理页的节点卡片就永远没有评分那一段。
const POLL_MS = 30_000
const MIN_GAP_MS = 2_000
let subscribers = 0
let pollTimer: ReturnType<typeof setInterval> | undefined
let kickTimer: ReturnType<typeof setTimeout> | undefined
let visibilityBound = false

const isHidden = () => typeof document !== 'undefined' && document.hidden

const stopTimers = () => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = undefined
  }
  if (kickTimer) {
    clearTimeout(kickTimer)
    kickTimer = undefined
  }
}

const startPolling = () => {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (subscribers <= 0 || isHidden()) {
      stopTimers()
      return
    }
    void loadNodeScores(true)
  }, POLL_MS)
}

// 距上次拉取不够久:先等到整 30 秒再拉,拉的时候顺带把定时器接上
const scheduleNext = (delay: number) => {
  if (kickTimer) clearTimeout(kickTimer)
  if (subscribers <= 0 || isHidden()) return
  kickTimer = setTimeout(
    () => {
      kickTimer = undefined
      if (subscribers <= 0 || isHidden()) return
      startPolling()
      void loadNodeScores(true)
    },
    Math.max(0, Math.min(delay, POLL_MS)),
  )
}

const onVisibilityChange = () => {
  if (subscribers <= 0) return
  if (isHidden()) {
    stopTimers()
    return
  }
  const elapsed = Date.now() - loadedAt.value
  if (!loadedAt.value || elapsed < 0 || elapsed >= POLL_MS) {
    startPolling()
    void loadNodeScores(true)
  } else {
    scheduleNext(POLL_MS - elapsed)
  }
}

// 在组件 setup 里调:组件在页面上期间订阅评分轮询,卸载自动退订。
// enabled 给 false 时不订阅(用来给「不显示评分」的场合留口子,默认一直订阅)。
export const useNodeScores = (enabled: () => boolean = () => true) => {
  watch(
    enabled,
    (on, _prev, onCleanup) => {
      if (!on) return
      subscribers += 1
      if (subscribers === 1) {
        if (!visibilityBound && typeof document !== 'undefined') {
          document.addEventListener('visibilitychange', onVisibilityChange)
          visibilityBound = true
        }
        if (!isHidden()) {
          const elapsed = Date.now() - loadedAt.value
          if (!loadedAt.value || elapsed < 0 || elapsed >= MIN_GAP_MS) {
            startPolling()
            void loadNodeScores(true)
          } else {
            scheduleNext(POLL_MS - elapsed)
          }
        }
      }
      onCleanup(() => {
        subscribers = Math.max(0, subscribers - 1)
        if (subscribers === 0) {
          stopTimers()
          if (visibilityBound && typeof document !== 'undefined') {
            document.removeEventListener('visibilitychange', onVisibilityChange)
            visibilityBound = false
          }
        }
      })
    },
    { immediate: true },
  )
}
