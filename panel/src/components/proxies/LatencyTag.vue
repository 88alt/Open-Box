<template>
  <div
    :role="bandwidthEnabled ? 'group' : undefined"
    :aria-label="bandwidthEnabled ? name : undefined"
    :class="
      twMerge(
        'latency-tag bg-base-100 flex h-5 w-10 cursor-pointer items-center justify-center rounded-xl text-xs select-none',
        color,
        (bandwidthEnabled || showScore) && 'w-auto shrink-0 whitespace-nowrap',
      )
    "
    :style="bandwidthEnabled || showScore ? { minWidth: 'max-content' } : undefined"
    @mouseenter="handlerHistoryTip"
  >
    <!-- 开了带宽段:延迟、竖线、带宽三块各自左右留 px-1.5,和上游 v0.1.389 的胶囊一致 -->
    <span :class="bandwidthEnabled || showScore ? 'flex h-full items-center justify-center px-1.5' : 'contents'">
      <span
        v-if="loading"
        class="loading loading-dots loading-xs text-base-content/80"
      ></span>
      <BoltIcon
        v-else-if="latency === NOT_CONNECTED || !latency"
        class="text-base-content size-3.5"
      />
      <!-- 延迟数值用 span(上游同款):div 在 DOM 比对里被算成容器差异,
           而且它只是个数字,用 div 会多出一层块级盒子 -->
      <span
        v-show="latency !== NOT_CONNECTED && !loading"
        ref="latencyRef"
      >
        {{ latency }}
      </span>
    </span>
    <!-- 上游 v0.1.494:延迟后面接一段节点评分(「延迟 | 评分」),分数按阈值着色。
         没有评分的场合(规则页 / 故障转移等)传空,这一段整段不出现。 -->
    <template v-if="showScore">
      <span
        class="text-base-content/40"
        aria-hidden="true"
      >|</span>
      <button
        type="button"
        class="flex h-full cursor-pointer items-center justify-center px-1.5 disabled:cursor-default"
        :class="scoreColor"
        :title="$t('nodeScoreTipLabel')"
        :disabled="scoreBusy"
        :aria-label="`${$t('nodeScoreRefresh')} · ${name}`"
        :aria-busy="scoreBusy || undefined"
        @click.stop="refreshScore"
      >
        <span
          v-if="scoreBusy"
          class="loading loading-dots loading-xs"
        ></span>
        <template v-else-if="hasScore">{{ scoreText }}</template>
        <ScoreRefreshIcon
          v-else
          class="text-base-content h-3 w-3"
        />
      </button>
    </template>
    <!-- 带宽段只在 bandwidthOnly(规则页 / 路由比对)里出现,节点卡片上不画:
         上游 v0.1.500 的节点卡片只有「延迟 | 评分」两段,订阅开了带宽检查也一样。
         分隔竖线只在「这段真有内容」时画(有实测值 / 测速中 / 失败原因):延迟后面接一段带宽实测(Mbps,点一下重测这个节点)。
         分隔竖线只在「这段真有内容」时画(有实测值 / 测速中 / 失败原因),
         否则一枚只有延迟的药丸会多出一条孤零零的 |,DOM 比对里对不上
         (真机实测:上游 162 枚药丸一条竖线都没有)。 -->
    <template v-if="bandwidthShown">
      <span
        class="text-base-content/40"
        aria-hidden="true"
      >|</span>
      <button
        type="button"
        class="flex h-full cursor-pointer items-center justify-center px-1.5 disabled:cursor-default"
        :class="getColorForBandwidth(bandwidthFailText ? undefined : bandwidth?.mbps) || 'text-base-content/60'"
        :title="bandwidthFailText ? bandwidth?.error : undefined"
        :disabled="bandwidthBusy"
        :aria-label="`${$t('nodeTipBandwidth')} · ${name}`"
        :aria-busy="bandwidthBusy || undefined"
        @click.stop="testNodeBandwidth(name ?? '')"
      >
        <span
          v-if="bandwidthBusy"
          class="loading loading-dots loading-xs"
        ></span>
        <ChartBarIcon
          v-else-if="bandwidthFailText || bandwidth?.mbps == null"
          class="text-base-content h-3 w-3"
        />
        <template v-else>{{ Math.round(bandwidth.mbps) }}</template>
      </button>
    </template>
  </div>
</template>

<script setup lang="ts">
import { NOT_CONNECTED } from '@/constant'
import { getColorForBandwidth, getColorForLatency, getColorForNodeScore } from '@/helper'
import { latencyReasonText } from '@/helper/latencyReason'
import { showNotification } from '@/helper/notification'
import { NON_NODE_TYPES, infoNodeOf, showNodeTip } from '@/helper/nodeTip'
import { getLatencyByName, getTestUrl, proxyLatencyTest, proxyMap } from '@/store/proxies'
import { loadNodeScores } from '@/store/nodeScore'
import { testNodeBandwidth, useBandwidth } from '@/store/bandwidth'
import { BoltIcon, ChartBarIcon } from '@heroicons/vue/24/outline'
import { CountUp } from 'countup.js'
import { twMerge } from 'tailwind-merge'
import { computed, getCurrentInstance, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import ScoreRefreshIcon from './ScoreRefreshIcon.vue'

// 悬停浮层看谁的时间线 / 要不要出节点信息页签,逻辑在 helper/nodeTip.ts(折叠圆点也用它)
const infoNode = () => infoNodeOf(props.name ?? '', props.timelineName)
// 浮层是手动挂到 tippy 里的 DOM,不在这个组件的渲染树下:把应用上下文带过去,里面的组件才拿得到 i18n
const appContext = getCurrentInstance()?.appContext ?? null
// 只判「这个名字是不是一个真节点」(不看 timelineName):给 bandwidthOnly 用。
// 注意 proxyMap 还没加载到该节点时返回 false —— 这种情况宁可先不画带宽段,
// 也不要给 REJECT/DIRECT 画(真机实测那是 main 多出 111 枚药丸的直接原因)。
const isRealNodeName = () => {
  const node = proxyMap.value[props.name ?? '']
  return !!node && !node.all?.length && !NON_NODE_TYPES.has(String(node.type || '').toLowerCase())
}
const handlerHistoryTip = (e: Event) => {
  showNodeTip(e, { name: props.name ?? '', groupName: props.groupName, timelineName: props.timelineName }, appContext)
}

const props = defineProps<{
  name?: string
  loading?: boolean
  groupName?: string
  // 悬停浮层看谁的时间线:组卡片标题的标签 name 是当前所选节点,时间线却要看组自己的
  timelineName?: string
  // bandwidthOnly 对齐上游 v0.1.491:为真时按「带宽模式」渲染这一段,
  // 不再要求该节点在 bandwidthMeasurements 里有条目。规则页 / 路由比对里
  // 节点名来自内核代理表(可能属于另一条订阅、那边没开带宽检查),
  // 只靠 measurements 判定会导致整段带宽不显示(真机实测:上游显示 81 枚、main 0 枚)。
  bandwidthOnly?: boolean
  // 上游 v0.1.494:节点标签显示「延迟 | 评分」。score 为空时不显示那一段
  // (规则页 / 故障转移页拿不到单节点评分,传空即可,行为与以前一样)
  score?: number | null
  scoreStale?: boolean
}>()
const latencyRef = ref()
const { bandwidthMeasurements, bandwidthPendingNodes } = useBandwidth()
// 带宽段只给真节点(不是组、不是内置出站)显示,且要所属订阅开了检查
const bandwidth = computed(() =>
  // bandwidthOnly 只是「不要求 measurements 里有条目」,不能把内置出站(REJECT/DIRECT)也算进来:
  // 真机实测 main 给 REJECT(83 枚)/DIRECT(28 枚)都画了药丸,而上油只给真节点画
  // (81 枚、aria-label 全是某个节点名)。所以仍要先过 infoNode() 那道「是不是真节点」的判断。
  infoNode() || (props.bandwidthOnly && isRealNodeName()) ? bandwidthMeasurements.value[props.name ?? ''] : undefined,
)
const bandwidthEnabled = computed(() => !!props.bandwidthOnly)
// 上游 v0.1.494:标签显示「延迟 | 评分」。没有评分(规则页 / 故障转移等传空)时整段不出现,
// 标签宽度也回到原来的 w-10,行为与以前一致
const hasScore = computed(() => props.score != null && Number.isFinite(props.score))
// 传了 score 这个属性(哪怕是 null = 还没测出分)就画评分段:没分数时显示占位图标,与上游一致;
// 不传(规则页 / 故障转移等)整段不出现
const showScore = computed(() => props.score !== undefined && !props.bandwidthOnly)
const scoreText = computed(() => (hasScore.value ? String(Math.round(props.score as number)) : ''))
const scoreColor = computed(() => (hasScore.value ? getColorForNodeScore(props.score, props.scoreStale === true) : 'text-base-content/60'))
// 带宽段「有没有内容可显示」:有实测值、正在测、或有失败原因。只有这时才画分隔竖线和这一段,
// 否则一枚只显示延迟的药丸会多出一条孤立的 `|`(与上游 162 枚全是纯延迟药丸对不上)。
const bandwidthShown = computed(
  () => bandwidthEnabled.value && (bandwidthBusy.value || !!bandwidthFailText.value || bandwidth.value?.mbps != null),
)
const bandwidthBusy = computed(() => !!bandwidth.value?.pending || !!bandwidthPendingNodes.value[props.name ?? ''])
// 上一次测失败了(没在测的时候)就在这一段显示归类后的原因,红字;悬停是原始报错
const bandwidthFailText = computed(() =>
  !bandwidthBusy.value && (bandwidth.value?.error || bandwidth.value?.failed) ? latencyReasonText(bandwidth.value?.reason || 'error') : '',
)
const latency = computed(() => getLatencyByName(props.name ?? '', props.groupName))

// 「刷新评分」(上游 v0.1.511):先重测这个节点的延迟(评分靠延迟样本算),所属订阅开了带宽检查时
// 再把带宽实测排进队列(带宽也是一项权重),最后让评分表强刷一次。
// 六条提示与上游一致:开始 / 延迟没通过 / 已排队带宽 / 完成 / 失败。
const scoreBusy = ref(false)
const refreshScore = async () => {
  const name = props.name ?? ''
  if (!name || scoreBusy.value || !infoNode()) return
  scoreBusy.value = true
  showNotification({ content: 'nodeScoreRefreshStarted', params: { name }, type: 'alert-info' })
  try {
    const res = await proxyLatencyTest(name, getTestUrl(props.groupName))
    // 「拒绝」出站固定回 0,和超时一样算没通过(这一次的结果照样进了评分)
    const passed = res?.status === 200 && res.data.delay > NOT_CONNECTED
    if (!passed) {
      showNotification({ content: 'nodeScoreRefreshUnavailable', params: { name }, type: 'alert-warning' })
    } else if (bandwidthMeasurements.value[name]?.enabled) {
      void testNodeBandwidth(name)
      showNotification({ content: 'nodeScoreRefreshQueued', params: { name }, type: 'alert-success' })
    } else {
      showNotification({ content: 'nodeScoreRefreshDone', params: { name }, type: 'alert-success' })
    }
    // 服务端要等延迟样本落库后重算,稍等一下再强刷评分表
    setTimeout(() => void loadNodeScores(true), 500)
  } catch (err) {
    showNotification({
      content: 'nodeScoreRefreshFailed',
      params: { message: err instanceof Error ? err.message : String(err) },
      type: 'alert-error',
    })
  } finally {
    scoreBusy.value = false
  }
}
let countUp: CountUp | null = null

onMounted(() => {
  watch(latency, (value, OldValue) => {
    if (!countUp) {
      nextTick(() => {
        countUp = new CountUp(latencyRef.value, latency.value, {
          duration: 1,
          separator: '',
          enableScrollSpy: false,
          startVal: OldValue,
        })
        countUp?.update(value)
      })
    } else {
      countUp?.update(value)
    }
  })
})

onUnmounted(() => {
  countUp = null
})

const color = computed(() => {
  return getColorForLatency(latency.value)
})
</script>
