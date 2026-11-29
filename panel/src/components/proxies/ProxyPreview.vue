<template>
  <div
    ref="previewRef"
    class="flex flex-wrap"
    :class="[showDots ? 'gap-1' : 'app-card-gap', !flushTop && 'pt-[var(--app-card-space)]']"
    :style="deferred ? { minHeight: `${reservedHeight}px` } : undefined"
  >
    <template v-if="showDots">
      <!-- 对齐上游:圆点是 button(可聚焦、带 aria-label),没有悬停放大;成员很多且还没滚到可见区时先不画,只占位 -->
      <button
        v-for="node in deferred ? [] : nodesLatency"
        :key="node.name"
        type="button"
        class="focus-visible:outline-primary flex h-4 w-4 items-center justify-center rounded-full focus-visible:outline-2 focus-visible:outline-offset-2"
        :class="[getBgColor(node.latency), selectable ? 'cursor-pointer' : 'cursor-default']"
        :aria-label="outboundDisplayName(node.name)"
        @mouseenter="(e) => selectable && makeTippy(e, node)"
        @click.stop="(e) => onDotClick(e, node)"
      >
        <span
          class="h-2 w-2 rounded-full bg-white"
          v-if="isCurrent(node.name)"
        ></span>
      </button>
    </template>
    <div
      v-else
      class="flex flex-1 items-center justify-center overflow-hidden rounded-2xl *:h-2"
    >
      <div
        :class="getBgColor(lowLatency - 1)"
        :style="{
          width: `${(goodsCounts * 100) / nodes.length}%`, // cant use tw class, otherwise dynamic classname won't be generated
        }"
      />
      <div
        :class="getBgColor(mediumLatency - 1)"
        :style="{
          width: `${(mediumCounts * 100) / nodes.length}%`,
        }"
      />
      <div
        :class="getBgColor(mediumLatency + 1)"
        :style="{
          width: `${(badCounts * 100) / nodes.length}%`,
        }"
      />
      <div
        :class="getBgColor(NOT_CONNECTED)"
        :style="{
          width: `${(notConnectedCounts * 100) / nodes.length}%`,
        }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { NOT_CONNECTED, PROXY_PREVIEW_TYPE } from '@/constant'
import { getColorForLatency } from '@/helper'
import { showNodeTip } from '@/helper/nodeTip'
import { useTooltip } from '@/helper/tooltip'
import { isWindowResizing } from '@/helper/windowResizeState'
import { getLatencyByName, isLoadBalanceNodeInUse, isManualSelectable, outboundDisplayName } from '@/store/proxies'
import { lowLatency, mediumLatency, proxyPreviewType } from '@/store/settings'
import { useElementSize, useElementVisibility } from '@vueuse/core'
import type { Props } from 'tippy.js'
import { computed, getCurrentInstance, nextTick, ref, watch } from 'vue'

const props = defineProps<{
  nodes: string[]
  now?: string
  groupName?: string
  forceDots?: boolean
  relaxedDotsSpacing?: boolean
  // 顶部不留卡片内边距(上游 flushTop),放在已经有自己间距的容器里时用
  flushTop?: boolean
}>()

const { showTip } = useTooltip()
// 自动择优 / 故障转移的圆点不可点(见 store/proxies.ts 的 isManualSelectable)
const selectable = computed(() => isManualSelectable(props.groupName))
// 负载均衡组按实际连接标出在用的成员(可能多个),其它组就是内核选中的那个
const isCurrent = (node: string) => isLoadBalanceNodeInUse(props.groupName, node) ?? props.now === node
const previewRef = ref<HTMLElement | null>(null)
const { width } = useElementSize(previewRef)
const stableWidth = ref(0)

const syncStableWidth = () => {
  if (width.value > 0) {
    stableWidth.value = width.value
  }
}

watch(
  width,
  () => {
    if (!isWindowResizing.value) {
      syncStableWidth()
    }
  },
  { immediate: true },
)

watch(isWindowResizing, (resizing) => {
  if (!resizing) {
    nextTick(() => {
      syncStableWidth()
    })
  }
})

// 圆点成员超过 64 个时,没滚到(上下各 200px 内)可见区之前不画,只按排布算出占位高度,
// 滚到之后一次性画出并保持(对齐上游,几百个节点的订阅折叠态不会一次挂上几百个按钮)。
const DEFERRED_DOT_THRESHOLD = 64
const visible = useElementVisibility(previewRef, { rootMargin: '200px 0px' })
const everVisible = ref(typeof IntersectionObserver === 'undefined')
watch(
  visible,
  (v) => {
    if (v) everVisible.value = true
  },
  { immediate: true },
)
const deferred = computed(
  () => showDots.value && props.nodes.length > DEFERRED_DOT_THRESHOLD && !everVisible.value,
)
// 圆点 1rem、间距 0.25rem(h-4 / gap-1),按当前内容宽度算每行放几个,得到总高度再加上顶部内边距
const reservedHeight = computed(() => {
  const rem = Number.parseFloat(getComputedStyle(document.documentElement).fontSize) || 16
  const gap = rem / 4
  const perRow = Math.max(1, Math.floor((Math.max(0, stableWidth.value) + gap) / (rem + gap)))
  const rows = Math.ceil(props.nodes.length / perRow)
  const top = previewRef.value ? Number.parseFloat(getComputedStyle(previewRef.value).paddingTop) || 0 : 0
  return rows * rem + Math.max(0, rows - 1) * gap + top
})

const emit = defineEmits<{ nodeclick: [name: string] }>()
const appContext = getCurrentInstance()?.appContext ?? null

// 对齐上游:能手动选的组(selector),点圆点是选这个节点,悬停才看简单提示;
// 其它组(自动择优 / 故障转移 / 负载均衡 / 提供者)点圆点弹节点浮层(测速延时、带宽、节点信息页签,带节点名),
// 没有历史也没有节点信息可看的(组、内置出站)退回「名字 + 延迟」的简单提示,同样是点击触发
const onDotClick = (e: Event, node: { name: string; latency: number }) => {
  if (selectable.value) {
    emit('nodeclick', node.name)
    return
  }
  const config = { trigger: 'click', touch: true } as const
  const shown = showNodeTip(e, { name: node.name, groupName: props.groupName }, appContext, { ...config, showName: true })
  if (!shown) makeTippy(e, node, config)
}

const makeTippy = (e: Event, node: { name: string; latency: number }, config: Partial<Props> = {}) => {
  const tag = document.createElement('div')
  const name = document.createElement('div')

  name.textContent = outboundDisplayName(node.name)
  tag.append(name)

  if (node.latency !== NOT_CONNECTED) {
    const latency = document.createElement('div')

    latency.textContent = `${node.latency}ms`
    latency.classList.add(getColorForLatency(node.latency))
    tag.append(latency)
  }

  tag.classList.add('flex', 'items-center', 'gap-2')
  showTip(e, tag, config)
}

// 对齐上游:`forceDots || 预览类型 !== bar` —— 也就是**除了显式选「长条」以外一律画圆点**。
// main 早先写的是 `dots || (auto && 宽度够)`,AUTO 下宽度不够就退成长条,于是窄一点的卡片
// (代理页折叠态)上圆点会突然变成长条,与上游不一致(2026-11-26 维护者指出,截图确认)。
const showDots = computed(() => {
  if (props.forceDots) {
    return true
  }
  return proxyPreviewType.value !== PROXY_PREVIEW_TYPE.BAR
})
const nodesLatency = computed(() =>
  props.nodes.map((name) => {
    return {
      latency: getLatencyByName(name, props.groupName),
      name: name,
    }
  }),
)
const getBgColor = (latency: number) => {
  if (latency === NOT_CONNECTED) {
    return 'bg-base-content/60'
  } else if (latency < lowLatency.value) {
    return 'bg-low-latency'
  } else if (latency <= mediumLatency.value) {
    return 'bg-medium-latency'
  } else {
    return 'bg-high-latency'
  }
}

const goodsCounts = computed(() => {
  return nodesLatency.value.filter(
    (node) => node.latency < lowLatency.value && node.latency > NOT_CONNECTED,
  ).length
})
const mediumCounts = computed(() => {
  return nodesLatency.value.filter(
    (node) => node.latency >= lowLatency.value && node.latency <= mediumLatency.value,
  ).length
})
const badCounts = computed(() => {
  return nodesLatency.value.filter((node) => node.latency > mediumLatency.value).length
})
const notConnectedCounts = computed(() => {
  return nodesLatency.value.filter((node) => node.latency === NOT_CONNECTED).length
})
</script>

<style scoped>
.tooltip:before {
  left: 0;
  transform: translateX(-10px);
}
</style>
