import {
  deleteFixedProxyAPI,
  disconnectByIdAPI,
  fetchProxiesAPI,
  fetchProxyGroupLatencyAPI,
  fetchProxyLatencyAPI,
  fetchProxyProviderAPI,
  fetchProxyProviderLatencyAPI,
  isSingBox,
  selectProxyAPI,
} from '@/api'
import {
  failoverDisplayName,
  isFailoverGroup,
  isFailoverInternalTag,
  isManualFailoverLaneTag,
  recheckFailoverGroup,
} from '@/store/openboxFailover'
import { iconUrlFor } from '@/helper/iconUrl'
import { i18n } from '@/i18n'
import { summarizeLatencyReasons } from '@/helper/latencyReason'
import {
  loadOpenboxNodeGroups,
  loadOpenboxSiteSets,
  managedOutbounds,
  nodeProviders,
  nodeUpstreams,
  siteSetIcons,
  siteSetIconScales,
  siteSetNames,
} from '@/store/openboxSiteSets'
import {
  GLOBAL,
  IPV6_TEST_URL,
  NOT_CONNECTED,
  PROXY_TAB_TYPE,
  PROXY_TYPE,
  DIRECT_TEST_URL,
  TEST_URL,
} from '@/constant'
import { isProxyGroup } from '@/helper'
import { dismissNotification, showNotification } from '@/helper/notification'
import type { History, Proxy, ProxyProvider } from '@/types'
import { useStorage } from '@vueuse/core'
import { last } from 'lodash'
import pLimit from 'p-limit'
import { computed, ref } from 'vue'
import { activeConnections, closedConnections } from './connections'
import {
  automaticDisconnection,
  groupTestUrls,
  iconReflectList,
  independentLatencyTest,
  IPv6test,
  speedtestExpectedStatus,
  speedtestTimeout,
  speedtestUrl,
  directTestUrl,
} from './settings'
import { initSmartWeights } from './smart'
import { testStoredLatencyStream } from '@/api/openbox'
import {
  applyServerHistory,
  commitLatencySuccesses,
  insertLocalLatency,
  latencyHistory,
  latestSampleTimes,
  loadLatencyHistory,
  reportLatencyTimeouts,
  syncLatencyHistory,
} from '@/store/latencyHistory'

export const proxiesFilter = ref('')
export const proxiesTabShow = useStorage<PROXY_TAB_TYPE>(
  'cache/proxies-tab-show',
  PROXY_TAB_TYPE.POLICY,
)

export const proxyGroupList = ref<string[]>([])
export const proxyMap = ref<Record<string, Proxy>>({})
export const IPv6Map = useStorage<Record<string, boolean>>('config/ipv6-map', {})
export const hiddenGroupMap = useStorage<Record<string, boolean>>('config/hidden-group-map', {})
export const proxyProviederList = ref<ProxyProvider[]>([])

// 出站类型 → 档案里分组的 kind('direct' / 'block'),对齐上游按 kind 铺图标的口径。
// 内核给的类型是 'Direct' / 'Block' / 'Reject' / 'RejectDrop' 之类(大小写不一),
// 这里统一小写后归类;认不出来返回空串,不参与传播。
const outboundKindOf = (type: string | undefined): string => {
  const t = String(type || '').toLowerCase()
  if (t === 'direct') return 'direct'
  if (t === 'block' || t === 'reject' || t === 'rejectdrop' || t === 'reject-drop') return 'block'
  return ''
}

const AUTO_REFRESHABLE_PROXY_TYPES = new Set([PROXY_TYPE.Fallback, PROXY_TYPE.URLTest])
const MIN_AUTO_REFRESH_INTERVAL_MS = 30 * 1000
const MAX_AUTO_REFRESH_INTERVAL_MS = 24 * 60 * 60 * 1000
const AUTO_REFRESH_INTERVAL_JITTER_RATIO = 0.35

const getMedian = (values: number[]) => {
  const sorted = [...values].sort((prev, next) => prev - next)
  const middle = Math.floor(sorted.length / 2)

  if (sorted.length % 2 === 0) {
    return (sorted[middle - 1] + sorted[middle]) / 2
  }

  return sorted[middle]
}

const getHistoryIntervals = (history: History) => {
  const intervals: number[] = []

  for (let index = 1; index < history.length; index++) {
    const prevTime = Date.parse(history[index - 1].time)
    const currentTime = Date.parse(history[index].time)

    if (!Number.isFinite(prevTime) || !Number.isFinite(currentTime)) {
      continue
    }

    const interval = currentTime - prevTime

    if (interval < MIN_AUTO_REFRESH_INTERVAL_MS || interval > MAX_AUTO_REFRESH_INTERVAL_MS) {
      continue
    }

    intervals.push(interval)
  }

  return intervals.slice(-4)
}

const hasStableIntervals = (intervals: number[]) => {
  if (intervals.length < 2) {
    return false
  }

  const median = getMedian(intervals)

  return intervals.every((interval) => {
    return Math.abs(interval - median) <= median * AUTO_REFRESH_INTERVAL_JITTER_RATIO
  })
}

export const inferProxyAutoRefreshIntervalMs = (proxyName: string) => {
  const proxy = proxyMap.value[proxyName]

  if (!proxy?.history?.length) {
    return null
  }

  const intervals = getHistoryIntervals(proxy.history)

  if (!intervals.length) {
    return null
  }

  const medianInterval = getMedian(intervals)
  const proxyType = proxy.type.toLowerCase() as PROXY_TYPE

  if (AUTO_REFRESHABLE_PROXY_TYPES.has(proxyType)) {
    return medianInterval
  }

  if (hasStableIntervals(intervals)) {
    return medianInterval
  }

  return null
}

export const getProxyAutoRefreshSchedule = (proxyName: string) => {
  const proxy = proxyMap.value[proxyName]
  const intervalMs = inferProxyAutoRefreshIntervalMs(proxyName)
  const latestHistory = last(proxy?.history)

  if (!intervalMs || !latestHistory) {
    return null
  }

  const latestTime = Date.parse(latestHistory.time)

  if (!Number.isFinite(latestTime)) {
    return null
  }

  return {
    intervalMs,
    dueAt: latestTime + intervalMs,
  }
}

const speedtestUrlWithDefault = computed(() => {
  return speedtestUrl.value || TEST_URL
})

export const getTestUrl = (groupName?: string) => {
  if (!groupName || !independentLatencyTest.value) {
    return speedtestUrlWithDefault.value
  }

  const groupTestUrl = groupTestUrls.value.find((item) => item.name === groupName)

  if (groupTestUrl) {
    return groupTestUrl.url
  }

  const proxyNode =
    proxyMap.value[groupName] || proxyProviederList.value.find((p) => p.name === groupName)

  return proxyNode?.testUrl || speedtestUrlWithDefault.value
}

// 对齐上游 v0.1.500:后端的延迟历史里有这个节点的记录时,以它最新的一笔为准(0 = 超时),
// 没有记录才看内核的 history。内核对「最近一次测速失败」和「刚重启」的节点都回空 history,
// 只看内核的话,节点过一段时间就整片变灰。节点组按当前选中的节点取。
// 例外:「独立延迟测试」(非 sing-box)按测速地址分开记,后端历史不分地址,只看内核。
export const getLatencyByName = (proxyName: string, groupName?: string) => {
  const perUrl = independentLatencyTest.value && !isSingBox.value
  const recorded = perUrl ? undefined : last(latencyHistory.value[getNowProxyNodeName(proxyName)])

  if (recorded) return recorded.delay

  return getLatencyFromHistory(getHistoryByName(proxyName, groupName))
}

export const getProxyProviderName = (proxyName: string) => {
  const proxyNode = proxyMap.value[proxyName]

  return (
    proxyNode?.['provider-name'] ||
    proxyProviederList.value.find((group) => group.proxies.some((node) => node.name === proxyName))
      ?.name ||
    ''
  )
}

export const getHistoryByName = (proxyName: string, groupName?: string) => {
  if (independentLatencyTest.value && !isSingBox.value) {
    const proxyNode = proxyMap.value[proxyName]
    const url = getTestUrl(groupName)

    if (!proxyNode) {
      return []
    }

    if (!proxyNode?.extra) {
      proxyNode.extra = {}
    }

    if (!proxyNode.extra?.[url]) {
      proxyNode.extra[url] = {
        history: [],
        alive: true,
      }
    }

    return proxyNode?.extra?.[url]?.history
  }

  const nowNode = proxyMap.value[getNowProxyNodeName(proxyName)]

  return nowNode?.history
}

export const getIPv6ByName = (proxyName: string) => {
  return IPv6Map.value[getNowProxyNodeName(proxyName)]
}

let fetchTime = 0

let openboxMetaPromise: Promise<unknown> | null = null
const ensureOpenboxMeta = () => {
  if (siteSetIcons.value.size && managedOutbounds.value.length) return Promise.resolve()
  if (!openboxMetaPromise) {
    openboxMetaPromise = Promise.allSettled([loadOpenboxSiteSets(), loadOpenboxNodeGroups()]).finally(() => {
      openboxMetaPromise = null
    })
  }
  return openboxMetaPromise
}

export const fetchProxies = async () => {
  const nowTime = Date.now()

  fetchTime = nowTime

  // 站点集图标 / 节点管理图标 / 节点归属这几份 Open-Box 自己的数据要先到,下面注入图标
  // 才有东西可注入。代理页、订阅页会自己刷新它们;规则页、连接页这类只调 fetchProxies 的
  // 页面靠这里兜底加载一次,否则那些页面上的站点集/组就没有图标。
  await ensureOpenboxMeta()
  const [proxyRes, providerRes] = await Promise.all([fetchProxiesAPI(), fetchProxyProviderAPI()])
  const proxyData = proxyRes.data
  const providerData = providerRes.data

  if (fetchTime !== nowTime) {
    return
  }

  const sortIndex = proxyData.proxies[GLOBAL].all ?? []
  const allProviderProxies: Record<string, Proxy> = {}
  const providers = Object.values(providerData.providers).filter(
    (provider) => provider.name !== 'default' && provider.vehicleType !== 'Compatible',
  )

  for (const provider of providers) {
    for (const proxy of provider.proxies) {
      proxy['provider-name'] ||= provider.name
      allProviderProxies[proxy.name] = proxy
    }
  }

  proxyMap.value = Object.fromEntries(
    Object.entries({
      ...allProviderProxies,
      ...proxyData.proxies,
    }).map(([name, proxy]) => {
      return [
        name,
        {
          ...(allProviderProxies[name] ?? {}),
          ...proxy,
        },
      ]
    }),
  )
  // 延迟时间线由服务端攒(见 store/latencyHistory.ts),拉节点数据时顺带拉一份
  void loadLatencyHistory()
  // 故障转移的内部子组(__fo:…)是内核出站但不是用户组:不开卡片、不进组列表
  proxyGroupList.value = Object.values(proxyData.proxies)
    .filter((proxy) => proxy.all?.length && proxy.name !== GLOBAL && !isFailoverInternalTag(proxy.name))
    .sort((prev, next) => {
      const prevIndex = sortIndex.indexOf(prev.name)
      const nextIndex = sortIndex.indexOf(next.name)

      if (prevIndex === -1 && nextIndex === -1) {
        return 0
      }
      if (prevIndex === -1) {
        return 1
      }
      if (nextIndex === -1) {
        return -1
      }
      // 都在 sortIndex 中，按索引排序
      return prevIndex - nextIndex
    })
    .map((proxy) => proxy.name)

  proxyProviederList.value = providers

  const smartGroups: string[] = []

  Object.entries(proxyMap.value).forEach(([name, proxy]) => {
    const iconReflect = iconReflectList.value.find((icon) => icon.name === name)

    if (iconReflect) {
      proxyMap.value[name].icon = iconReflect.icon
    }
    if (IPv6test.value && getIPv6FromExtra(proxy)) {
      IPv6Map.value[name] = true
    }

    if (proxy.type.toLowerCase() === PROXY_TYPE.Smart) {
      smartGroups.push(name)
    }
  })

  // 「节点管理」里的条目(节点组 + 内置的直连/拒绝)带上自己的图标——用户在那边挑的
  // 那个。用户在面板设置里另配过图标(iconReflect)的优先,不覆盖。
  // 内核的 clash_api 未必把 direct/block 出站列出来;没列的话补一条,站点集/组的成员
  // 列表里它才显示得出来(否则只剩一个光秃秃的名字)。
  // 站点集在「分流与策略」里挑的图标:策略卡片标题左边那个大图标就是它
  // 站点集图标覆盖 zashboard 残留的 iconReflect 映射:「自定义图标」那套设置已从面板去掉,
  // 浏览器里留着的旧映射不该再把站点集自己挑的图标顶掉。解析不出来的码退回彩色地球。
  for (const [name, code] of siteSetIcons.value) {
    const entry = proxyMap.value[name]
    if (!entry) continue
    const url = iconUrlFor(code) || iconUrlFor('globe:earth-meridians')
    if (url) entry.icon = url
    entry.iconScale = siteSetIconScales.value.get(name) || 0
  }

  for (const item of managedOutbounds.value) {
    if (item.enabled === false) continue
    if (!proxyMap.value[item.name]) {
      if (!item.kind) continue
      proxyMap.value[item.name] = {
        name: item.name,
        type: item.kind === 'direct' ? 'Direct' : 'Block',
        udp: true,
        history: [],
      } as unknown as Proxy
    }
    // 带 kind 的内置分组(直连 / 拒绝):图标不只给它自己,还要给**所有同 kind 的出站**。
    // 内核的 clash_api 里拒绝出站可能叫 REJECT / REJECT-DROP 等多个名字,或者根本没列出来;
    // 档案里只有一个 kind=block 的「拒绝」组。上游就是按 kind 批量铺的(见其
    // `if (l.kind) for (...) sameKind.push(f)` 那段),main 之前只给了组自己,
    // 于是连接页 / 链路上那些出站的标签前面没有图标(2026-11-26 比对发现)。
    const sameKind: Proxy[] = [proxyMap.value[item.name]]
    if (item.kind) {
      for (const [otherName, other] of Object.entries(proxyMap.value)) {
        if (otherName === item.name) continue
        if (outboundKindOf(other.type) !== item.kind) continue
        sameKind.push(other)
      }
    }
    const iconURL = item.icon ? iconUrlFor(item.icon) : ''
    for (const target of sameKind) {
      if (iconURL) target.icon = iconURL
      target.iconScale = item.iconScale || 0
    }
    // 故障转移的内部子组(__fo:组id:页签id)带页签自己的图标,没挑就继承父组的:链路和穿透里显示的是页签
    if (item.type === 'failover') {
      for (const lane of item.lanes ?? []) {
        const head = `__fo:${item.id}:${lane.id}`
        const code = lane.icon || item.icon
        for (const key of Object.keys(proxyMap.value)) {
          if (key !== head && !(key.startsWith(head) && /^~+$/.test(key.slice(head.length)))) continue
          const url = code ? iconUrlFor(code) : ''
          if (url) proxyMap.value[key].icon = url
          proxyMap.value[key].iconScale = item.iconScale || 0
        }
      }
    }
  }

  // 节点标上来自哪条订阅:「节点根据提供商分组」按 provider-name 分段,内核不给,这里补
  for (const [tag, provider] of nodeProviders.value) {
    const entry = proxyMap.value[tag]
    if (entry && !entry['provider-name']) entry['provider-name'] = provider
  }

  if (smartGroups.length > 0) {
    initSmartWeights(smartGroups)
  }

  repairStaleUrlTestGroups()
}

// 自动择优组"当前选中的线路已经失效":内核在经这个组拨号失败时,只把该节点的延迟记录删掉,
// 并不重新择优(sing-box protocol/group/urltest.go 的 DialContext),要等这个组自己的定时
// 检查(按组设定的间隔)才切走;而组闲置久了连定时检查都会停。所以"选中的节点没有延迟记录"
// 就是这条线路已经不通、而且没人来修的信号。
export const isUrlTestGroupStale = (groupName: string) => {
  const group = proxyMap.value[groupName]

  if (!group || group.type?.toLowerCase() !== PROXY_TYPE.URLTest || !group.now) {
    return false
  }

  // 判的是内核现在的状态,不用服务端历史
  return getLatencyFromHistory(getHistoryByName(group.now)) === NOT_CONNECTED
}

// 看到这种组就替它强制重测一次(/group/<name>/delay):内核测完会立刻重新择优,
// 用户不用自己去点闪电。超时是即时故障信号,所以第一次发现当前节点失效时马上补测；
// 如果整组仍不可用,同一个节点不再按页面刷新频率重试,而是遵守该组自己的检测间隔。
// 切到另一个节点后即使它也没有结果,视为新的失效事件,允许马上再测一次。
const staleRepairAt = new Map<string, { at: number; node: string }>()
const DEFAULT_URLTEST_INTERVAL = 5 * 60 * 1000

const groupIntervalMs = (groupName: string) => {
  const raw = managedOutbounds.value.find((group) => group.name === groupName)?.interval
  if (!raw) return DEFAULT_URLTEST_INTERVAL
  const match = /^(\d+)(s|m|h)$/.exec(raw.trim())
  if (!match) return DEFAULT_URLTEST_INTERVAL
  const value = Number(match[1])
  if (!Number.isFinite(value) || value <= 0) return DEFAULT_URLTEST_INTERVAL
  const unit = match[2]
  return value * (unit === 's' ? 1000 : unit === 'm' ? 60_000 : 3_600_000)
}

const repairStaleUrlTestGroups = () => {
  const now = Date.now()

  for (const groupName of proxyGroupList.value) {
    if (!isUrlTestGroupStale(groupName)) {
      // 新节点已经有结果,允许下一次真正失效时立即触发补测。
      staleRepairAt.delete(groupName)
      continue
    }
    const node = proxyMap.value[groupName]?.now || ''
    const previous = staleRepairAt.get(groupName)
    // 同一节点持续失败时按组的 interval 重试,避免页面每次刷新都重新发起整组测速。
    // 节点已切换时允许立即检测新节点,满足超时后快速换节点的行为。
    if (previous && previous.node === node && now - previous.at < groupIntervalMs(groupName)) {
      continue
    }
    staleRepairAt.set(groupName, { at: now, node })
    // sing-box 把超时节点的 history 删除,服务端看不到正文;先让服务端按内核启动时间
    // 判定这次是否真的是超时(重启造成的整批清空不会误记),再让内核重测并择优。后续
    // syncLatencyHistory + fetchProxies 会读到新节点的延迟,悬浮框顶部自然变成「新节点
    // + 新延迟」,紧接着旧节点「超时」。
    void syncLatencyHistory()
      .then(() => fetchProxyGroupLatencyAPI(
        groupName,
        getTestUrl(groupName),
        Math.max(5000, speedtestTimeout.value),
      ))
      .then(() => syncLatencyHistory())
      .then(() => fetchProxies())
      .catch(() => {})
  }
}

// 这个组的节点卡片 / 圆点能不能点了切换:只有 selector(而且不是故障转移组)由用户手动选;自动择优组由内核按
// 测速定、故障转移组(含它的内部页签子组)由面板按检测结果切,卡片和圆点不响应点击,也就没有「不能手动指定」的提示
export const isManualSelectable = (groupName?: string) => {
  if (!groupName) return false
  const g = proxyMap.value[groupName]
  if (!g || String(g.type || '').toLowerCase() !== 'selector') return false
  if (isFailoverInternalTag(groupName)) return isManualFailoverLaneTag(groupName)
  return !managedOutbounds.value.some((m) => m.name === groupName && m.type === 'failover')
}

export const handlerProxySelect = async (proxyGroupName: string, proxyName: string) => {
  const proxyGroup = proxyMap.value[proxyGroupName]

  if (proxyGroup.type.toLowerCase() === PROXY_TYPE.LoadBalance) return
  // 内核只允许对 selector 下发选择,对自动择优组会直接回 "Must be a Selector"。
  // 与其把那句英文连着 encode 过的请求路径弹给用户,不如在这里就说清楚:这个组的节点
  // 是按测速自己选的,想换就点它的闪电重测一次(见 ProxyNodeCard 的闪电)。
  if (proxyGroup.type.toLowerCase() === PROXY_TYPE.URLTest) {
    showNotification({
      content: 'urlTestManualSelectTip',
      // 故障转移的内部子组显示成页签名,不露 __fo: 技术 tag
      params: { name: failoverDisplayName(proxyGroupName) },
      type: 'alert-info',
    })
    return
  }
  // 故障转移组:底层虽然是 selector,但主备由面板服务端按检测结果切,手动点了下一轮也会被纠回去
  if (managedOutbounds.value.some((g) => g.name === proxyGroupName && g.type === 'failover')) {
    showNotification({
      content: 'failoverManualSelectTip',
      params: { name: proxyGroupName },
      type: 'alert-info',
    })
    return
  }
  if (proxyGroup.now === proxyName) {
    await fetchProxies()
    if (proxyGroup.now === proxyName) return
  }

  // 切换通常很快,超过 350ms 还没返回才弹「正在切换」,返回后立即关掉
  const switchingKey = `policy-switching:${proxyGroupName}`
  let switchingShown = false
  const switchingTimer = setTimeout(() => {
    switchingShown = true
    showNotification({
      content: 'policyOutboundSwitching',
      params: { group: proxyGroupName, outbound: proxyName },
      type: 'alert-info',
      key: switchingKey,
      timeout: 0,
    })
  }, 350)
  try {
    await selectProxyAPI(proxyGroupName, proxyName)
  } finally {
    clearTimeout(switchingTimer)
    if (switchingShown) dismissNotification(switchingKey)
  }
  proxyMap.value[proxyGroupName].now = proxyName

  if (automaticDisconnection.value) {
    activeConnections.value
      .filter((c) => c.chains.includes(proxyGroupName))
      .forEach((c) => disconnectByIdAPI(c.id))
  }
  fetchProxies()
}

const getProviderNameByProxy = (proxyName: string) => {
  const hinted = proxyMap.value[proxyName]?.['provider-name']

  if (hinted) {
    return proxyProviederList.value.some((provider) => provider.name === hinted) ? hinted : ''
  }

  return (
    proxyProviederList.value.find((provider) =>
      provider.proxies.some((proxy) => proxy.name === proxyName),
    )?.name ?? ''
  )
}

const fetchNodeLatency = (proxyName: string, url: string, timeout: number) => {
  if (!isSingBox.value) {
    const providerName = getProviderNameByProxy(proxyName)

    if (providerName) {
      return fetchProxyProviderLatencyAPI(providerName, proxyName, url, timeout)
    }
  }

  // 内置的直连/拒绝不按普通节点测:
  //   拒绝 —— 永远连不上,测它只会得到一个"失败"的提示,没有信息量,直接给 0
  //   直连 —— 换用直连专用的测速地址(面板设置里可改)。默认地址是 Google 的域名,从国内
  //          直连去测量出来的是"直连到 Google 有多远",不是直连线路本身的快慢
  const managed = managedOutbounds.value.find((g) => g.name === proxyName && g.kind)
  const type = proxyMap.value[proxyName]?.type?.toLowerCase()
  if (managed?.kind === 'block' || type === 'block') {
    return Promise.resolve({ status: 200, data: { delay: 0 } } as Awaited<ReturnType<typeof fetchProxyLatencyAPI>>)
  }
  if (managed?.kind === 'direct' || type === 'direct') {
    return fetchProxyLatencyAPI(proxyName, directTestUrl.value || DIRECT_TEST_URL, timeout)
  }

  return fetchProxyLatencyAPI(proxyName, url, timeout)
}

const latencyTestForSingle = async (proxyName: string, url: string, timeout: number) => {
  const now = getNowProxyNodeName(proxyName)

  if (IPv6test.value) {
    try {
      const { data: ipv6LatencyResult } = await fetchNodeLatency(now, IPV6_TEST_URL, 2000)

      IPv6Map.value[now] = ipv6LatencyResult.delay > NOT_CONNECTED
    } catch {
      IPv6Map.value[now] = false
    }
  }

  return await fetchNodeLatency(independentLatencyTest.value ? proxyName : now, url, timeout)
}

// 提示里的组名:故障转移的内部页签子组显示成页签名,不露 __fo: 技术 tag
const getNameForNotification = (name: string, url: string) => {
  const shown = failoverDisplayName(name)
  if (independentLatencyTest.value) {
    return `${shown}\n@${url}`
  }

  return shown
}

export const proxyLatencyTest = async (
  proxyName: string,
  url = speedtestUrlWithDefault.value,
  timeout = speedtestTimeout.value,
) => {
  const target = getNowProxyNodeName(proxyName)
  const before = latestSampleTimes([target])
  const res = await latencyTestForSingle(proxyName, url, timeout)
  await fetchProxies()

  if (res.status !== 200) {
    // 超时也是一次结果:sing-box 超时会把这个节点的 history 直接删掉(不是记 0),服务端读内核
    // 什么都记不到——面板自己知道是超时,报上去(灰点、写「超时」)
    void reportLatencyTimeouts([target])
  } else {
    // 「拒绝」出站固定回 0,不算成功结果
    const successes = res.data.delay > NOT_CONNECTED ? [{ name: target, delay: res.data.delay }] : []
    void commitLatencySuccesses(successes, before)
  }

  // 返回原始结果:调用方(节点标签的「刷新评分」)要按 status / delay 判断这次延迟检测过没过
  return res
}

const setHistory = (proxyName: string, delay: number) => {
  const history = getHistoryByName(proxyName)
  const now = new Date()

  history.push({
    time: now.toISOString(),
    delay,
  })
  // 超时要自己报给服务端(内核那边不会有记录);成功的先本地记上,等这一批测完再提交
  const target = getNowProxyNodeName(proxyName)
  if (delay === NOT_CONNECTED) void reportLatencyTimeouts([target], now.toISOString())
  else insertLocalLatency(target, delay, now.toISOString())
}

const TIP_KEY = 'testLatencyOneByOneWithTip'
const limiter = pLimit(5)
const testLatencyOneByOneWithTip = async (
  proxyGroupName: string,
  nodes: string[],
  url = speedtestUrlWithDefault.value,
  displayName = proxyGroupName,
  keyName = proxyGroupName,
) => {
  const total = nodes.length
  let testDone = 0
  let testFailed = 0
  // 失败原因归类:内核 delay 接口超时回 504 / 「Timeout」,其余都算连接失败
  const results: { ok: boolean; reason?: string }[] = []
  const before = latestSampleTimes(nodes.map((name) => getNowProxyNodeName(name)))
  const successes: { name: string; delay: number }[] = []
  // 开始时前面已经有测速在跑(名额被占着):这一批要排队,进度提示换成「已排队」的说法
  const queued = limiter.activeCount + limiter.pendingCount > 0

  await Promise.allSettled(
    nodes.map((name) =>
      limiter(async () => {
        const res = await latencyTestForSingle(name, url, Math.min(1500, speedtestTimeout.value))

        if (res.status !== 200) {
          testFailed++
          const message = String((res.data as { message?: string } | undefined)?.message || '')
          results.push({ ok: false, reason: res.status === 504 || /time\s*out/i.test(message) ? 'timeout' : 'error' })
          setHistory(name, NOT_CONNECTED)
        } else {
          results.push({ ok: true })
          setHistory(name, res.data.delay)
          if (res.data.delay > NOT_CONNECTED) successes.push({ name: getNowProxyNodeName(name), delay: res.data.delay })
        }
        testDone++
        showNotification({
          content: queued ? 'latencyQueuedTip' : 'testFinishedTip',
          key: TIP_KEY + keyName,
          params: {
            name: getNameForNotification(displayName, url),
            total: total.toString(),
            number: testDone.toString(),
          },
          type: 'alert-info',
          timeout: 0,
        })
      }),
    ),
  )
  // 这一批测完提交成功的结果,让它们进时间线
  void commitLatencySuccesses(successes, before)
  const reasons = summarizeLatencyReasons(results)
  showNotification({
    content: testFailed ? 'testFinishedReasonsTip' : 'testFinishedResultTip',
    key: TIP_KEY + keyName,
    params: {
      name: getNameForNotification(displayName, url),
      total: total.toString(),
      success: `${total - testFailed}`,
      failed: `${testFailed}`,
      reasons,
    },
    // 与上游 v0.1.389 一致:完成提示一律用 info(蓝),有失败时多停一会儿(6 秒),全成功 3 秒
    type: 'alert-info',
    timeout: testFailed ? 6000 : 3000,
  })
  await fetchProxies()
}

// 订阅卡片 / 节点列表的「测这一组节点」:走服务端的批量测速(对齐上游 v0.1.5xx 的 Be/Rx)。
// 与逐个 /proxies/{name}/delay 的区别:
//   - 一次请求最多 40 个任务,服务端自己起临时内核并发测,不用前端限流抢名额;
//   - 每个任务可以带自己的 url 和 expected(期望状态码),与内核 urltest 的口径一致;
//   - 结果按请求顺序回,服务端顺手记进延迟历史,返回值里带整份 history,页面立刻就能看到新点。
const BATCH_SIZE = 40

export const proxyNodesLatencyTest = async (
  scopeName: string,
  nodes: string[],
  options?: {
    displayName?: string
    keyName?: string
    url?: string
  },
) => {
  if (!nodes.length) return

  const {
    displayName = scopeName,
    keyName = scopeName,
    url = getTestUrl(scopeName),
  } = options ?? {}

  const expected = speedtestExpectedStatus.value.trim()
  const total = nodes.length
  const key = TIP_KEY + keyName
  const name = getNameForNotification(displayName, url)
  const notify = (content: string, params: Record<string, string>, timeout = 0) =>
    showNotification({ content, key, params, type: 'alert-info', timeout })

  let done = 0
  const all: { ok: boolean; reason?: string }[] = []
  notify('testFinishedTip', { name, total: String(total), number: '0' })
  try {
    for (let from = 0; from < nodes.length; from += BATCH_SIZE) {
      const batch = nodes.slice(from, from + BATCH_SIZE)
      const jobs = batch.map((tag) => ({ tag, url, ...(expected ? { expected } : {}) }))
      const res = await testStoredLatencyStream(
        jobs,
        (indices) => {
          done = Math.min(total, done + indices.length)
          notify('testFinishedTip', { name, total: String(total), number: String(done) })
        },
        Math.max(1000, speedtestTimeout.value),
      )
      if (res.history) applyServerHistory(res.history)
      all.push(...res.results.map((r) => ({ ok: r.ok, reason: r.reason })))
      done = Math.min(total, from + batch.length)
    }
  } catch (err) {
    notify('testRequestFailedTip', { message: err instanceof Error ? err.message : String(err) }, 6000)
    return
  }
  // 与上游一致:完成提示一律 info(蓝);有失败时多停一会儿,并把失败原因归类列出来
  const failed = all.filter((r) => !r.ok).length
  if (failed) {
    notify(
      'testFinishedReasonsTip',
      {
        name,
        total: String(total),
        success: String(total - failed),
        failed: String(failed),
        reasons: summarizeLatencyReasons(all),
      },
      6000,
    )
  } else {
    notify('testFinishedResultTip', { name, total: String(total), success: String(total), failed: '0' }, 3000)
  }
  await fetchProxies()
}

export const proxyGroupLatencyTest = async (proxyGroupName: string) => {
  const proxyNode = proxyMap.value[proxyGroupName]
  const all = proxyNode.all ?? []
  const url = getTestUrl(proxyGroupName)

  // 故障转移组的测速 = 重新检测:服务端按页签把节点全部重测一遍,做完后再拉一次代理列表
  if (isFailoverGroup(proxyGroupName)) {
    await recheckFailoverGroup(proxyGroupName)
    fetchProxies().catch(() => {})
    return
  }

  if (
    [PROXY_TYPE.Selector, PROXY_TYPE.LoadBalance, PROXY_TYPE.Smart].includes(
      proxyNode.type.toLowerCase() as PROXY_TYPE,
    )
  ) {
    if (proxyNode.fixed) {
      deleteFixedProxyAPI(proxyGroupName)
    }
    return testLatencyOneByOneWithTip(proxyGroupName, all, url)
  }

  const timeout = Math.max(5000, speedtestTimeout.value)

  if (IPv6test.value) {
    try {
      const { data: ipv6LatencyResult } = await fetchProxyGroupLatencyAPI(
        proxyGroupName,
        IPV6_TEST_URL,
        timeout,
      )

      all?.forEach((name) => {
        IPv6Map.value[getNowProxyNodeName(name)] = ipv6LatencyResult[name] > NOT_CONNECTED
      })
    } catch {
      all?.forEach((name) => {
        IPv6Map.value[getNowProxyNodeName(name)] = false
      })
    }
  }
  const before = latestSampleTimes(all.map((name) => getNowProxyNodeName(name)))
  await fetchProxyGroupLatencyAPI(proxyGroupName, url, timeout)
  await fetchProxies()

  const total = all.length
  // 这次整组测速的结果只能看内核:服务端历史里这时还是测速前的旧值
  const kernelResults = all.map((name) => ({
    name: getNowProxyNodeName(name),
    delay: getLatencyFromHistory(getHistoryByName(name, proxyGroupName)),
  }))
  const failedNames = kernelResults.filter((r) => r.delay === NOT_CONNECTED).map((r) => r.name)
  // 整组测完内核里没有结果的就是这次超时的成员(内核超时会清掉它的 history),报给服务端;成功的另行提交
  void reportLatencyTimeouts(failedNames).then(() =>
    commitLatencySuccesses(kernelResults.filter((r) => r.delay > NOT_CONNECTED), before),
  )
  const testFailed = failedNames.length

  showNotification({
    content: 'testFinishedResultTip',
    key: TIP_KEY + proxyGroupName,
    params: {
      name: getNameForNotification(proxyGroupName, url),
      total: total.toString(),
      success: `${total - testFailed}`,
      failed: `${testFailed}`,
    },
    // 与上游 v0.1.389 一致:完成提示一律用 info(蓝),有失败时多停一会儿(6 秒),全成功 3 秒
    type: 'alert-info',
    timeout: testFailed ? 6000 : 3000,
  })
}

export const allProxiesLatencyTest = async () => {
  if (independentLatencyTest.value) {
    const limit = pLimit(3)

    return await Promise.all(
      proxyGroupList.value.map((proxyGroupName) =>
        limit(async () => {
          await proxyGroupLatencyTest(proxyGroupName)
        }),
      ),
    )
  }

  const proxyNode = Object.keys(proxyMap.value).filter((proxy) => !isProxyGroup(proxy))

  return testLatencyOneByOneWithTip('all', proxyNode)
}

const getLatencyFromHistory = (history: Proxy['history']) => {
  return last(history)?.delay ?? NOT_CONNECTED
}

const getIPv6FromExtra = (proxy: Proxy) => {
  const ipv6History = proxy.extra?.[IPV6_TEST_URL]?.history

  return (last(ipv6History)?.delay ?? NOT_CONNECTED) > NOT_CONNECTED
}

// ===== 负载均衡组「当前使用节点」(对齐上游 v0.1.388)=====
// 负载均衡组没有固定的 now:哪个成员在跑要看实际连接。先看活跃连接(chains 里同时出现该组和它的成员),
// 同一组可能同时用着好几个成员;没有活跃连接再退回最近关闭的连接(recent);都没有就用内核给的
// loadBalance[].active 计数。
export type LoadBalanceUsage = {
  node: string
  nodes: string[]
  activeNodes: number
  recent: boolean
}

export const buildLoadBalanceUsage = (
  proxies: Record<string, Proxy>,
  active: { chains: string[]; start: string }[],
  closed: { chains: string[]; start: string }[] = [],
) => {
  const members = new Map<string, Set<string>>()
  Object.entries(proxies).forEach(([name, proxy]) => {
    if (proxy?.type?.toLowerCase() === 'loadbalance') members.set(name, new Set(proxy.all ?? []))
  })
  const result = new Map<string, LoadBalanceUsage>()
  const startedAt = new Map<string, number>()
  const used = new Map<string, Set<string>>()

  const scan = (list: { chains: string[]; start: string }[], recent: boolean) => {
    for (const conn of list) {
      const start = Date.parse(conn.start) || 0
      for (const group of conn.chains) {
        const set = members.get(group)
        if (!set || (recent && used.has(group))) continue
        const node = conn.chains.find((c) => set.has(c) && proxies[c])
        if (!node) continue
        if (!recent) {
          const nodes = used.get(group) ?? new Set<string>()
          nodes.add(node)
          used.set(group, nodes)
        }
        if (!result.has(group) || start >= (startedAt.get(group) ?? 0)) {
          result.set(group, { node, nodes: [node], activeNodes: 0, recent })
          startedAt.set(group, start)
        }
      }
    }
  }
  scan(active, false)
  scan(closed, true)

  for (const [group, nodes] of used) {
    const entry = result.get(group)!
    entry.nodes = [...nodes]
    entry.activeNodes = nodes.size
  }
  for (const [group, set] of members) {
    if (result.get(group)?.recent === false) continue
    const live = (proxies[group]?.loadBalance ?? [])
      .filter((m) => m.active > 0 && set.has(m.name) && proxies[m.name])
      .sort((a, b) => b.active - a.active)
    if (live.length) {
      result.set(group, {
        node: live[0].name,
        nodes: live.map((m) => m.name),
        activeNodes: live.length,
        recent: false,
      })
    }
  }
  return result
}

export const loadBalanceUsage = computed(() =>
  buildLoadBalanceUsage(proxyMap.value, activeConnections.value, closedConnections.value),
)

// 组当前走的下一跳:负载均衡组取正在用的成员,其余组就是内核的 now
export const getProxyCurrentNode = (name: string) => {
  const proxy = proxyMap.value[name]
  const lb =
    proxy?.type?.toLowerCase() === PROXY_TYPE.LoadBalance
      ? loadBalanceUsage.value.get(name)?.node
      : undefined
  return lb || proxy?.now || ''
}

export const getLoadBalanceUsage = (name: string) =>
  proxyMap.value[name]?.type?.toLowerCase() === PROXY_TYPE.LoadBalance
    ? loadBalanceUsage.value.get(name)
    : undefined

// 节点是不是负载均衡组正在用的成员;不是负载均衡组返回 undefined,调用方退回自己的选中判断
export const isLoadBalanceNodeInUse = (groupName: string | undefined, node: string) => {
  if (!groupName || proxyMap.value[groupName]?.type?.toLowerCase() !== PROXY_TYPE.LoadBalance) {
    return undefined
  }
  return loadBalanceUsage.value.get(groupName)?.nodes.includes(node) ?? false
}

// 内置的直连 / 拒绝出站:内核里叫 DIRECT / REJECT(或 __openbox_builtin_ 前缀的名字)。
// 与上游一致:名字和类型对得上才认;同名的节点组 / 订阅节点 / 策略不算
const builtinOutboundKind = (name: string): 'direct' | 'block' | undefined => {
  if (/^(?:DIRECT|__openbox_builtin_DIRECT_*)$/.test(name)) return 'direct'
  if (/^(?:REJECT|__openbox_builtin_REJECT_*)$/.test(name)) return 'block'
  return undefined
}

// 出站名在界面里怎么显示:内置直连 / 拒绝换成当前语言的「直连」「拒绝」(用户在节点管理里改过名就用改后的),
// 故障转移页签的内部 tag 走 failoverDisplayName,其余原样返回
export const outboundDisplayName = (name: string): string => {
  const entry = proxyMap.value[name]
  let kind = builtinOutboundKind(name)
  if (entry && kind && entry.type?.toLowerCase() !== (kind === 'direct' ? 'direct' : 'reject')) kind = undefined
  if (
    !entry &&
    kind &&
    (managedOutbounds.value.some((g) => g.name === name) ||
      nodeProviders.value.has(name) ||
      nodeUpstreams.value.has(name) ||
      siteSetNames.value.has(name))
  ) {
    kind = undefined
  }
  if (!kind) return failoverDisplayName(name)
  return (
    managedOutbounds.value.find((g) => g.kind === kind)?.name ??
    i18n.global.t(kind === 'direct' ? 'direct' : 'failoverReject')
  )
}

export const getNowProxyNodeName = (name: string) => {
  let node = proxyMap.value[name]

  if (!name || !node) {
    return name
  }

  const seen = new Set<string>([name])

  for (;;) {
    const nextName = getProxyCurrentNode(node.name)

    if (!nextName || nextName === node.name || seen.has(nextName)) break

    const nextNode = proxyMap.value[nextName]

    if (!nextNode) {
      return node.name
    }

    seen.add(nextName)
    node = nextNode
  }

  return node.name
}

export const getProxyRouteChain = (name: string) => {
  const routeChain: string[] = []
  let node = proxyMap.value[name]

  if (!name || !node) {
    return routeChain
  }

  const visited = new Set<string>([name])

  for (;;) {
    const nextName = getProxyCurrentNode(node.name)

    if (!nextName || nextName === node.name || visited.has(nextName)) {
      break
    }

    routeChain.push(nextName)
    visited.add(nextName)

    const nextNode = proxyMap.value[nextName]

    if (!nextNode) {
      break
    }

    node = nextNode
  }

  return routeChain
}

// 把一条路由链拆成「链上的跳 / 前置上游 / 目标」:最后一个节点如果挂了前置上游,
// 链就是 hops → [前置] 上游 → 目标;没挂前置就原样返回,target 为空
export const splitChainHops = (chain: string[]) => {
  const target = chain[chain.length - 1]
  const upstream = target ? nodeUpstreams.value.get(target) : undefined
  if (!upstream) return { hops: chain, upstream: [] as string[], target: '' }
  const seen = new Set(chain)
  const layers = [upstream, ...getProxyRouteChain(upstream)].filter((n) => !seen.has(n))
  return { hops: chain.slice(0, -1), upstream: layers, target }
}

export const getProxyGroupChains = (name: string) => {
  return [
    name,
    ...getProxyRouteChain(name).filter((routeName) => proxyGroupList.value.includes(routeName)),
  ]
}

export const getProxyFullChains = (name: string) => {
  if (!name) {
    return []
  }

  return [name, ...getProxyRouteChain(name)]
}

export const getDirectChildProxyGroups = (groupName: string) => {
  return (proxyMap.value[groupName]?.all ?? []).filter((name) => {
    return Boolean(proxyMap.value[name]?.all?.length)
  })
}

export const getDescendantProxyGroups = (groupName: string) => {
  const descendants: string[] = []
  const visited = new Set<string>([groupName])

  const walk = (name: string) => {
    getDirectChildProxyGroups(name).forEach((childGroupName) => {
      if (visited.has(childGroupName)) {
        return
      }

      visited.add(childGroupName)
      descendants.push(childGroupName)
      walk(childGroupName)
    })
  }

  walk(groupName)

  return descendants
}

export const getDescendantProxyNames = (groupName: string) => {
  const descendants: string[] = []
  const visited = new Set<string>([groupName])

  const walk = (name: string) => {
    ;(proxyMap.value[name]?.all ?? []).forEach((memberName) => {
      if (visited.has(memberName)) {
        return
      }

      visited.add(memberName)
      descendants.push(memberName)

      if (proxyMap.value[memberName]?.all?.length) {
        walk(memberName)
      }
    })
  }

  walk(groupName)

  return descendants
}

export const hasSmartGroup = computed(() => {
  return Object.values(proxyMap.value).some(
    (proxy) => proxy.type.toLowerCase() === PROXY_TYPE.Smart,
  )
})
