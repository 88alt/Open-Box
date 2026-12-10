<template>
  <!-- 延迟标签悬停浮层:「测速延时」页签是原来的时间线,「节点信息」页签查入口和出口。
       节点信息第一次点开才查(浮层里默认不发请求),之后来回切换不重查。 -->
  <div :class="['app-card-gap flex max-w-[calc(100vw-var(--app-card-space,12px)*4)] flex-col', widthClass]">
    <!-- 标题栏:当前页签的名字(nodeTip* 是标题,nodeTipTab* 才是页签上的字)+ 刷新(测速延时:重测延迟;
         带宽:重测带宽;评分:重拉评分;解锁:重测解锁;节点信息 / 风险评估:重查)+ 关闭 -->
    <div class="flex min-w-0 items-center justify-between gap-2">
      <div class="flex min-w-0 items-center gap-2">
        <span class="min-w-0 truncate text-sm font-semibold">{{ $t(currentTitle) }}</span>
        <button
          type="button"
          class="btn btn-ghost btn-circle btn-xs shrink-0"
          :disabled="refreshing"
          :aria-label="`${$t(currentTitle)} · ${$t('refresh')}`"
          :aria-busy="refreshing || undefined"
          @click.stop="refresh"
        >
          <span
            v-if="refreshing"
            class="loading loading-spinner loading-xs"
          ></span>
          <component
            :is="tab === 'latency' ? BoltIcon : tab === 'bandwidth' ? ChartBarIcon : ArrowPathIcon"
            v-else
            class="h-4 w-4"
          />
        </button>
      </div>
      <button
        type="button"
        class="btn btn-ghost btn-circle btn-xs"
        :aria-label="$t('close')"
        @click.stop="emit('close')"
      >
        <XMarkIcon class="h-4 w-4" />
      </button>
    </div>
    <!-- 点圆点弹出来时没有别的地方写着是哪个节点,标题下面多一行节点名(上游 showNodeName) -->
    <div
      v-if="showName"
      class="min-w-0 text-xs wrap-anywhere opacity-70"
    >
      {{ outboundDisplayName(name) }}
    </div>
    <!-- 上游 v0.1.494:浮层里多一行节点评分(分数 + 按阈值着色) -->
    <div
      v-if="scoreText"
      class="flex items-center gap-1 text-xs"
    >
      <span class="opacity-60">{{ $t('nodeScoreTipLabel') }}</span>
      <span :class="['font-semibold', scoreClass]">{{ scoreText }}</span>
    </div>
    <div class="h-64 w-full max-w-[calc(100vw-var(--app-card-space,12px)*4)] overflow-hidden">
      <div
        v-show="tab === 'latency'"
        class="flex h-full items-start justify-center"
      >
        <span
          v-if="!hasHistory"
          class="self-center opacity-60"
        >
          {{ $t('noData') }}
        </span>
        <div
          ref="historyHost"
          class="contents"
        ></div>
      </div>
      <!-- 带宽实测时间线:样式和延时时间线一致,新的在上,最多 10 条 -->
      <div
        v-if="measurement?.enabled"
        v-show="tab === 'bandwidth'"
        class="mx-auto grid h-full w-fit max-w-full grid-cols-[auto_1rem_auto] grid-rows-[repeat(10,minmax(0,1fr))] items-stretch gap-x-2 pt-3 pb-1"
      >
        <template
          v-for="(item, i) in rows"
          :key="item?.at ?? `empty-${i}`"
        >
          <div class="flex flex-col items-end justify-center">
            <span
              class="text-xs leading-tight tabular-nums"
              :class="!item && 'text-base-content/30'"
            >{{ item ? dayjs(item.at).format('YYYY-MM-DD HH:mm:ss') : '—' }}</span>
          </div>
          <div class="relative flex min-h-6 items-center justify-center">
            <span
              class="absolute bottom-0 left-1/2 w-px -translate-x-1/2"
              :style="{ background: 'color-mix(in srgb, currentColor 45%, transparent)', top: i === 0 ? '-0.3rem' : '0' }"
            ></span>
            <span
              v-if="i === 0"
              class="border-x-transparent absolute left-1/2 -translate-x-1/2 border-x-[4px] border-b-[7px]"
              style="top: -0.45rem; border-bottom-color: color-mix(in srgb, currentColor 55%, transparent)"
            ></span>
            <span
              class="relative z-10 h-2.5 w-2.5 rounded-full"
              style="background-color: var(--color-base-100)"
            >
              <span
                class="block h-full w-full rounded-full"
                :class="dotClass(item)"
              ></span>
            </span>
          </div>
          <span
            class="flex min-w-0 items-center gap-2 text-xs tabular-nums"
            :class="item ? (item.failed ? 'text-high-latency' : getColorForBandwidth(item.mbps)) : 'text-base-content/30'"
          >
            <span class="flex h-[6px] w-12 shrink-0 items-center">
              <span
                class="detection-bar h-full"
                :class="dotClass(item)"
                :style="{ width: `${item ? barPercent(item) : 100}%` }"
              ></span>
            </span>
            <span class="min-w-0 wrap-break-word">{{ item ? (item.failed ? $t('qualityState_down') : Math.round(item.mbps) + ' Mbps') : '— Mbps' }}</span>
          </span>
        </template>
      </div>
      <!-- 评分页签:分数 + 单位(上游 v0.1.511 的评分页签是 10 条历史,main 只有当前分,所以只显示当前分) -->
      <div
        v-show="tab === 'score'"
        class="flex h-full flex-col items-center justify-center gap-1"
      >
        <div class="flex items-baseline gap-1">
          <span :class="['text-3xl font-semibold tabular-nums', scoreText ? scoreClass : 'text-base-content/30']">
            {{ scoreText || '—' }}
          </span>
          <span class="text-base-content/60 text-xs">{{ $t('nodeTipScoreUnit') }}</span>
        </div>
        <p
          v-if="!scoreText"
          class="text-base-content/50 text-xs"
        >
          {{ $t('noData') }}
        </p>
      </div>
      <!-- 解锁页签:第一次点开才探(浮层里默认不发请求),之后来回切换不重探 -->
      <NodeUnlockPanel
        v-if="unlockOpened"
        v-show="tab === 'unlock'"
        ref="unlockPanel"
        class="h-full"
        :name="name"
      />
      <NodeInfoPanel
        v-if="infoOpened"
        v-show="tab === 'info' || tab === 'risk'"
        ref="infoPanel"
        class="h-full"
        :name="name"
        :udp="udp"
        :risk-only="tab === 'risk'"
      />
    </div>
    <div
      role="tablist"
      v-segmented
      class="node-tip-tabs tabs-box tabs tabs-xs flex-nowrap"
    >
      <a
        v-for="item in tabs"
        :key="item.key"
        role="tab"
        class="tab flex-1"
        :class="tab === item.key && 'tab-active'"
        @click="select(item.key)"
      >
        {{ $t(item.label) }}
      </a>
    </div>
  </div>
</template>

<script setup lang="ts">
import NodeInfoPanel from '@/components/proxies/NodeInfoPanel.vue'
import NodeUnlockPanel from '@/components/proxies/NodeUnlockPanel.vue'
import { getBgColorForBandwidth, getColorForBandwidth } from '@/helper'
import { showNotification } from '@/helper/notification'
import { testNodeBandwidth, useBandwidth } from '@/store/bandwidth'
import { getTestUrl, outboundDisplayName, proxyLatencyTest } from '@/store/proxies'
import { fetchNodeQuality } from '@/api/openbox'
import type { OpenboxBandwidthSample } from '@/api/openbox'
import { getColorForNodeScore } from '@/helper'
import { ArrowPathIcon, BoltIcon, ChartBarIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import dayjs from 'dayjs'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  name: string
  udp?: boolean
  // 原来的时间线(LatencyTag 里用 DOM 拼好的),没有历史就是 null
  history?: HTMLElement | null
  groupName?: string
  // 重测延迟以后重新拼一份时间线
  makeHistory?: () => HTMLElement
  showName?: boolean
}>()
const emit = defineEmits<{ close: [] }>()
const { locale } = useI18n()

// 各页签等大:中文窄一点,英文标签长要宽一点
const widthClass = computed(() => (locale.value.startsWith('zh') ? 'w-76' : 'w-80'))
const { bandwidthMeasurements, bandwidthPendingNodes } = useBandwidth()
const measurement = computed(() => bandwidthMeasurements.value[props.name])

// 上游 v0.1.494:浮层里显示这个节点的评分(分数 + 按阈值着色)。
// 评分来自 /api/openbox/node-quality?node=<name>,第一次打开浮层才拉,失败就不显示那一行。
const nodeScore = ref<number | null>(null)
const scoreStale = ref(false)
const scoreText = computed(() => (nodeScore.value == null ? '' : String(Math.round(nodeScore.value))))
const scoreClass = computed(() => getColorForNodeScore(nodeScore.value, scoreStale.value))

const scoreBusy = ref(false)
const loadScore = async () => {
  if (scoreBusy.value) return
  scoreBusy.value = true
  try {
    const res = await fetchNodeQuality({ node: props.name, allSubscriptions: true, details: 'nodes' })
    for (const sub of res.subscriptions) {
      const hit = sub.nodes?.find((n) => n.tag === props.name)
      if (hit) {
        nodeScore.value = hit.score
        scoreStale.value = hit.scoreStale === true
        return
      }
    }
  } catch {
    // 拿不到评分就不显示那一行,不打扰
  } finally {
    scoreBusy.value = false
  }
}
// 最近 10 条,新的在上;不足 10 条时空行占位放在上面(和延时时间线一致),让线对齐
const rows = computed<(OpenboxBandwidthSample | null)[]>(() => {
  const list = (measurement.value?.history || []).slice(-10).reverse()
  return [...Array(Math.max(0, 10 - list.length)).fill(null), ...list]
})
const maxMbps = computed(() => Math.max(1, ...rows.value.filter((r) => r && !r.failed && r.mbps > 0).map((r) => r!.mbps)))
// 失败的满格(红),其余按这批里最大的折算
const barPercent = (r: OpenboxBandwidthSample) => (r.failed ? 100 : Math.min(100, Math.max(0, (r.mbps / maxMbps.value) * 100)))
const dotClass = (r: OpenboxBandwidthSample | null) => (!r ? 'bg-base-content/10' : r.failed ? 'bg-high-latency' : getBgColorForBandwidth(r.mbps))
// 上游 v0.1.511 的顺序与写法:title 是标题栏上的字,label 是页签上的字(短)
const allTabs = [
  { key: 'latency', title: 'nodeTipLatency', label: 'nodeTipTabLatency' },
  { key: 'bandwidth', title: 'nodeTipBandwidth', label: 'nodeTipTabBandwidth' },
  { key: 'score', title: 'nodeTipScore', label: 'nodeTipTabScore' },
  { key: 'unlock', title: 'nodeTipUnlock', label: 'nodeTipTabUnlock' },
  { key: 'info', title: 'nodeInfo', label: 'nodeTipTabInfo' },
  { key: 'risk', title: 'nodeRiskAssessment', label: 'nodeTipTabRisk' },
] as const
const tabs = computed(() => allTabs.filter((t) => t.key !== 'bandwidth' || measurement.value?.enabled))
type TabKey = (typeof allTabs)[number]['key']
const tab = ref<TabKey>('latency')
const infoOpened = ref(false)
const unlockOpened = ref(false)
const historyHost = ref<HTMLElement>()
const infoPanel = ref<InstanceType<typeof NodeInfoPanel>>()
const unlockPanel = ref<InstanceType<typeof NodeUnlockPanel>>()
const hasHistory = ref(!!props.history)
const latencyBusy = ref(false)
const currentTitle = computed(() => allTabs.find((t) => t.key === tab.value)?.title ?? 'nodeTipLatency')
// 当前页签正在刷新就把按钮换成转圈
const refreshing = computed(() => {
  if (tab.value === 'latency') return latencyBusy.value
  if (tab.value === 'bandwidth') return !!(measurement.value?.pending || bandwidthPendingNodes.value[props.name])
  if (tab.value === 'score') return scoreBusy.value
  if (tab.value === 'unlock') return !!unlockPanel.value?.loading
  return !!infoPanel.value?.loading
})
const refresh = async () => {
  if (refreshing.value) return
  if (tab.value === 'bandwidth') return testNodeBandwidth(props.name)
  if (tab.value === 'score') return loadScore()
  if (tab.value === 'unlock') return unlockPanel.value?.refresh()
  if (tab.value === 'info' || tab.value === 'risk') return infoPanel.value?.refresh()
  latencyBusy.value = true
  try {
    await proxyLatencyTest(props.name, getTestUrl(props.groupName))
    if (props.makeHistory && historyHost.value) {
      historyHost.value.replaceChildren(props.makeHistory())
      hasHistory.value = true
    }
  } catch (err) {
    showNotification({
      content: 'testRequestFailedTip',
      params: { name: props.name, message: err instanceof Error ? err.message : String(err) },
      type: 'alert-error',
    })
  } finally {
    latencyBusy.value = false
  }
}

const select = (key: TabKey) => {
  tab.value = key
  if (key === 'info' || key === 'risk') infoOpened.value = true
  if (key === 'unlock') unlockOpened.value = true
}

onMounted(() => {
  void loadScore()
  if (props.history) historyHost.value?.append(props.history)
})
</script>
