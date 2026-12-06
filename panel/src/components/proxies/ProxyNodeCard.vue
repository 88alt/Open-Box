<template>
  <div
    ref="cardRef"
    :class="
      twMerge(
        'proxy-node-card bg-base-200 border-(--app-card-border) flex flex-col items-start rounded-md border transition-[color,background-color,scale] duration-150 ease-out',
        isActive && 'proxy-node-card-active',
        selectable ? 'cursor-pointer active:scale-[0.98]' : 'cursor-default',
        hoverClass,
        isSmallCard ? 'gap-1 px-2.5 py-1.5' : 'app-card-inset gap-2',
        latencyTipAnimationClass,
      )
    "
    @contextmenu.stop.prevent="handlerLatencyTest"
    @click="onClick"
  >
    <div :class="['flex w-full min-w-0 gap-1 text-sm leading-5', truncateProxyName ? 'items-center' : 'items-start']">
      <span
        v-if="shownIcon"
        class="flex h-5 shrink-0 items-center"
      >
        <ProxyIcon
          :icon="shownIcon"
          :size="16"
          :margin="0"
          :scale="icon !== undefined ? iconScale : node?.iconScale"
          :fill="isActive ? 'fill-primary-content' : 'fill-base-content'"
        />
      </span>
      <span
        :class="['min-w-0 flex-1', truncateProxyName ? 'truncate' : 'wrap-anywhere', isActive ? 'text-primary-content' : 'text-base-content']"
        @mouseenter="truncateProxyName && checkTruncation($event)"
        >{{ displayName }}</span
      >
    </div>

    <div class="mt-auto flex h-4 w-full items-center justify-between">
      <span
        :class="`truncate text-xs tracking-tight ${isActive ? 'text-primary-content' : 'text-base-content/60'}`"
        @mouseenter="checkTruncation"
      >
        {{ typeDescription }}
      </span>
      <LatencyTag
        :class="[isSmallCard && 'h-4! min-w-8 rounded-md!', 'shrink-0', isActive && 'hover:bg-base-300']"
        :name="node?.name ?? name"
        :loading="isLatencyTesting"
        :group-name="groupName"
        :score="nodeScore(props.name)?.score ?? null"
        :score-stale="nodeScore(props.name)?.stale === true"
        @click.stop="handlerLatencyTest"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { isFailoverGroup } from '@/store/openboxFailover'
import { PROXY_CARD_SIZE, PROXY_SORT_TYPE, PROXY_TYPE } from '@/constant'
import { checkTruncation } from '@/helper/tooltip'
import { scrollIntoCenter } from '@/helper/utils'
import {
  getIPv6ByName,
  getTestUrl,
  isLoadBalanceNodeInUse,
  isManualSelectable,
  outboundDisplayName,
  proxyGroupLatencyTest,
  proxyLatencyTest,
  proxyMap,
} from '@/store/proxies'
import { IPv6test, proxyCardSize, proxySortType, theme, truncateProxyName } from '@/store/settings'
import { smartWeightsMap } from '@/store/smart'
import { twMerge } from 'tailwind-merge'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { nodeScore, useNodeScores } from '@/store/nodeScore'
import LatencyTag from './LatencyTag.vue'
import ProxyIcon from './ProxyIcon.vue'

const DARK_HOVER_THEMES = new Set([
  'dark',
  'dark-legacy',
  'synthwave',
  'halloween',
  'forest',
  'aqua',
  'black',
  'luxury',
  'dracula',
  'business',
  'night',
  'coffee',
  'dim',
  'sunset',
  'abyss',
  'silk',
])

// 节点标签上的「延迟 | 评分」:卡片在页面上期间订阅共享的评分轮询(对齐上游 v0.1.500,
// 上游是标签自己订阅,订阅管理页 / 代理页 / 任何放节点卡片的地方都有评分)
useNodeScores()

const { t } = useI18n()
const props = withDefaults(defineProps<{
  name: string
  active?: boolean
  groupName?: string
  // 挂载时把选中的卡片滚到容器中间:ProxyNodeList 的作用域插槽给出(大组虚拟渲染时为 false)。
  // 默认 true 是 main 现有的各个调用点一直这样滚的;上游默认 false、由列表统一传
  autoScroll?: boolean
  // 卡片标题用别的文字(故障转移的页签卡片:标题是页签名 / 角色,name 仍是它在内核里的出站)
  label?: string
  // 卡片图标用别的(URL;故障转移的页签卡片用页签图标,没挑就是父组的);给了空串 = 不显示图标
  icon?: string
  iconScale?: number
  // 显式允许点击(与上游同名 prop):故障转移的上栏页签卡片,groupName 是故障转移父组本身,按组类型判下来
  // 不可点,要由调用方打开。不传 = 沿用老规矩(看所在的组能不能手选),其余调用点行为不变
  clickable?: boolean
}>(), { autoScroll: true })
const emit = defineEmits<{ click: [event: MouseEvent] }>()

const cardRef = ref()
// 负载均衡组里「在用」的成员可能不止一个,按实际连接判断;其它组仍按父组件传来的选中状态
const isActive = computed(() => isLoadBalanceNodeInUse(props.groupName, props.name) ?? props.active ?? false)
// 能不能点了切换:调用方显式给了 clickable 就听它的,否则按所在的组判(store/proxies.ts 的 isManualSelectable):
// 站点集 / 手动组的成员可点;自动择优 / 故障转移(含页签子组)的成员不可点——它们走哪个节点不由用户定。
// 故障转移的主备栏例外:那一栏的卡片只换下栏看哪个页签,不改内核的选择,由 FailoverLaneCards 传 clickable
const selectable = computed(() => Boolean(props.clickable) || isManualSelectable(props.groupName))
// 点击只在可选的组里往外发(父组件据此切换);不可选的把事件吞掉,不让它冒泡到外层的折叠开关
const onClick = (event: MouseEvent) => {
  event.stopPropagation()
  if (selectable.value) emit('click', event)
}
const node = computed(() => proxyMap.value[props.name])
// 故障转移的内部子组显示成页签名 / 角色,不露 __fo: 技术 tag
const displayName = computed(() => props.label ?? outboundDisplayName(node.value?.name ?? props.name))
const shownIcon = computed(() => (props.icon !== undefined ? props.icon : node.value?.icon))
const isLatencyTesting = ref(false)
const typeFormatter = (type: string) => {
  type = type.toLowerCase()
  type = type.replace('shadowsocks', 'ss')
  type = type.replace('hysteria', 'hy')
  type = type.replace('wireguard', 'wg')

  return type
}
const isSmallCard = computed(() => proxyCardSize.value === PROXY_CARD_SIZE.SMALL)
const hoverClass = computed(() => {
  if (isActive.value) {
    return 'bg-primary sm:hover:bg-primary/95'
  }

  return DARK_HOVER_THEMES.has(theme.value)
    ? 'sm:hover:!bg-[#264b3d]'
    : 'sm:hover:!bg-[#f1ead6]'
})
// 组类型(手动选择 / 自动优选 / 负载均衡 / 故障转移)走本地化短名,节点类型仍是缩写(同上游 v0.1.494)
const GROUP_TYPE_SHORT: Record<string, string> = {
  selector: 'groupType_selector_short',
  select: 'groupType_selector_short',
  urltest: 'groupType_urltest_short',
  loadbalance: 'groupType_loadbalance_short',
  fallback: 'groupType_failover_short',
  failover: 'groupType_failover_short',
}
const typeLabel = (type: string) => {
  const key = isFailoverGroup(props.name)
    ? 'groupType_failover_short'
    : GROUP_TYPE_SHORT[String(type || '').trim().toLowerCase().replace(/[\s_-]+/g, '')]
  return key ? t(key) : typeFormatter(type)
}
const typeDescription = computed(() => {
  if (!node.value) return ''
  const type = typeLabel(node.value.type ?? '')
  const smartUsage = smartWeightsMap.value[props.groupName ?? '']?.[props.name]
  const smartDesc = smartUsage ? t(smartUsage) : ''
  const isV6 = IPv6test.value && getIPv6ByName(node.value.name) ? 'IPv6' : ''
  const isUDP = node.value.udp ? (node.value.xudp ? 'xudp' : 'udp') : ''

  return [type, isUDP, smartDesc, isV6].filter(Boolean).join(isSmallCard.value ? '/' : ' / ')
})

const latencyTipAnimationClass = ref<string[]>([])
const handlerLatencyTest = async () => {
  if (isLatencyTesting.value) return

  isLatencyTesting.value = true
  try {
    // 这张卡片本身是个自动择优组(站点集 / 组的成员列表里会出现)时,测的应该是"这个组"
    // 而不是"经这个组出去有多快":后者只从组当前选中的那个节点上跑一次,既不重测其它成员,
    // 也不会重新择优——当前选中的节点已经不通时,点它必然超时,而且线路不会自己换。
    // 走 proxyGroupLatencyTest 就是内核的 /group/<name>/delay:强制重测全部成员并立即重新择优。
    // 故障转移组同理:测速 = 重新检测整个组(store/openboxFailover.ts 的 recheckFailoverGroup)
    if (node.value.type?.toLowerCase() === PROXY_TYPE.URLTest || isFailoverGroup(props.name)) {
      await proxyGroupLatencyTest(props.name)
    } else {
      await proxyLatencyTest(props.name, getTestUrl(props.groupName))
    }
    isLatencyTesting.value = false
  } catch {
    isLatencyTesting.value = false
  }

  if (
    [
      PROXY_SORT_TYPE.LATENCY_ASC,
      PROXY_SORT_TYPE.LATENCY_DESC,
      PROXY_SORT_TYPE.SCORE_ASC,
      PROXY_SORT_TYPE.SCORE_DESC,
    ].includes(proxySortType.value) &&
    cardRef.value
  ) {
    const classList = ['bg-info/20!', 'transition-colors', 'duration-1500']

    scrollIntoCenter(cardRef.value)
    latencyTipAnimationClass.value = classList
    setTimeout(() => {
      latencyTipAnimationClass.value = []
    }, 1500)
  }
}

onMounted(() => {
  if (props.autoScroll && isActive.value) {
    setTimeout(() => {
      scrollIntoCenter(cardRef.value)
    }, 300)
  }
})
</script>

<style scoped>
.tooltip:before {
  z-index: 20;
}
</style>
