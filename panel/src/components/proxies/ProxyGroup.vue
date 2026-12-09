<template>
  <CollapseCard
    :name="proxyGroup.name"
    :content-scrollable="false"
    @contextmenu.prevent.stop="handlerLatencyTest"
  >
    <template v-slot:title>
      <div
        v-if="useLargeIcon"
        class="relative flex items-center gap-[var(--app-card-space)]"
      >
        <div
          v-if="proxyGroup.icon"
          class="flex shrink-0 items-center justify-center overflow-visible"
        >
          <ProxyIcon
            :icon="proxyGroup.icon"
            :size="titleIconSize"
            :scale="proxyGroup.iconScale"
            :margin="0"
          />
        </div>
        <div class="flex min-w-0 flex-1 flex-col gap-1">
          <div class="flex min-w-0 items-center gap-1">
            <div class="flex min-w-0 flex-1 items-center gap-1">
              <span class="shrink-0 text-base">
                {{ name }}
              </span>
              <button
                v-if="isSiteSet"
                type="button"
                :class="[
                  'btn btn-sm bg-base-200 border-base-200 text-base-content/80 hover:text-base-content h-6 min-h-6 shrink-0 cursor-pointer px-2 text-xs font-medium whitespace-nowrap shadow-none',
                  domainPenetrationHoverClass,
                ]"
                @click.stop="openPenetrationDialog(name)"
              >
                {{ $t('domainPenetration') }}
              </button>
              <span class="text-base-content/60 min-w-0 truncate text-xs">
                {{ typeText }}
              </span>
              <span
                v-if="isRejected"
                v-tip="rejectedTip"
                class="badge badge-sm badge-error badge-soft shrink-0"
              >{{ $t('failoverRejected') }}</span>
              <span
                v-tip="$t('groupNodeCountHint')"
                class="text-base-content/60 shrink-0 text-xs tabular-nums"
              >({{ nodeStats.valid }}/{{ nodeStats.total }})</span>
            </div>
            <button
              v-if="manageHiddenGroup"
              class="btn btn-circle btn-xs z-10"
              @click.stop="handlerGroupToggle"
            >
              <EyeIcon
                v-if="!hiddenGroup"
                class="h-3 w-3"
              />
              <EyeSlashIcon
                v-else
                class="h-3 w-3"
              />
            </button>
            <LatencyTag
              :class="twMerge('bg-base-200/50 hover:bg-base-200 z-10 ml-1')"
              :loading="isLatencyTesting"
              :name="proxyGroup.now"
              :group-name="proxyGroup.name"
              :timeline-name="proxyGroup.name"
              @click.stop="handlerLatencyTest"
            />
          </div>
          <div class="text-base-content/80 @container flex w-full items-center gap-2">
            <div class="min-w-0 flex-1 text-sm">
              <ProxyGroupNow
                :name="name"
              />
            </div>
            <!-- 自动择优组:检测间隔 / 容差,和左边当前选中的节点同一行、垂直居中;
                 这一行不到 22rem 宽(两列布局、窄屏)就不显示,节点名不让 -->
            <span
              v-if="testMeta"
              class="text-base-content/60 hidden shrink-0 text-xs whitespace-nowrap tabular-nums md:@min-[22rem]:inline"
            >{{ testMeta }}</span>
          </div>
        </div>
      </div>
      <div
        v-else
        class="relative flex items-center gap-2"
      >
        <div class="flex flex-1 items-center gap-1">
          <div class="flex shrink-0 items-center">
            <ProxyIcon
              v-if="proxyGroup.icon"
              :icon="proxyGroup.icon"
              :size="proxyGroupIconSize"
              :scale="proxyGroup.iconScale"
              :margin="proxyGroupIconMargin"
            />
            <span class="">
              {{ name }}
            </span>
          </div>
          <button
            v-if="isSiteSet"
            type="button"
            :class="[
              'btn btn-sm bg-base-200 border-base-200 text-base-content/80 hover:text-base-content h-6 min-h-6 shrink-0 cursor-pointer px-2 text-xs font-medium whitespace-nowrap shadow-none',
              domainPenetrationHoverClass,
            ]"
            @click.stop="openPenetrationDialog(name)"
          >
            {{ $t('domainPenetration') }}
          </button>
          <span class="text-base-content/60 text-xs">
            {{ typeText }}
          </span>
          <span
            v-tip="$t('groupNodeCountHint')"
            class="text-base-content/60 shrink-0 text-xs tabular-nums"
          >({{ nodeStats.valid }}/{{ nodeStats.total }})</span>
          <button
            v-if="manageHiddenGroup"
            class="btn btn-circle btn-xs z-10 ml-1"
            @click.stop="handlerGroupToggle"
          >
            <EyeIcon
              v-if="!hiddenGroup"
              class="h-3 w-3"
            />
            <EyeSlashIcon
              v-else
              class="h-3 w-3"
            />
          </button>
        </div>
        <LatencyTag
          :class="twMerge('bg-base-200/50 hover:bg-base-200 z-10')"
          :loading="isLatencyTesting"
          :name="proxyGroup.now"
          :group-name="proxyGroup.name"
          :timeline-name="proxyGroup.name"
          @click.stop="handlerLatencyTest"
        />
      </div>
      <div
        v-if="!useLargeIcon"
        class="text-base-content/80 @container mt-1.5 mb-1 flex items-center gap-2"
      >
        <div class="min-w-0 flex-1 text-sm">
          <ProxyGroupNow
            :name="name"
          />
        </div>
        <!-- 自动择优组:检测间隔 / 容差,和左边当前选中的节点同一行、垂直居中;
             这一行不到 22rem 宽(两列布局、窄屏)就不显示,节点名不让 -->
        <span
          v-if="testMeta"
          class="text-base-content/60 hidden shrink-0 text-xs whitespace-nowrap tabular-nums @min-[22rem]:inline"
        >{{ testMeta }}</span>
      </div>
    </template>
    <template v-slot:preview>
      <div
        v-if="isWindowResizing"
        class="bg-base-content/10 mt-2 h-4 rounded-full"
      />
      <!-- 折叠态永远是一排圆点,不按订阅分段:分段是展开后看节点卡片用的,圆点摊成几行反而占地方。
           故障转移组的圆点是各页签(单节点页签 = 节点,多节点页签 = 内部子组),不含兜底拒绝 -->
      <ProxyPreview
        v-else
        :nodes="renderProxies"
        :now="proxyGroup.now"
        :group-name="proxyGroup.name"
        :relaxed-dots-spacing="true"
        @nodeclick="handlerProxySelect(name, $event)"
      />
    </template>
    <template v-slot:content>
      <div class="flex flex-col gap-0">
        <!-- 故障转移组展开:和策略穿透里同一套上下两栏——上栏各主备页签一张卡(点哪张下栏看哪个),
             下栏当前选中页签的明细节点。主备由服务端按检测结果切,节点卡片点了不会改内核的选择 -->
        <template v-if="isFailover">
          <FailoverStatusBar :group-name="name" />
          <FailoverLaneCards
            :group-name="name"
            :selected-lane-id="selectedLaneId"
            @select="pickedLaneId = $event"
          />
          <div
            v-if="selectedLaneId"
            class="border-base-300/60 mt-[var(--app-card-space)] border-t pt-[var(--app-card-space)]"
          >
            <FailoverLaneDetail
              :group-name="name"
              :lane-id="selectedLaneId"
            />
          </div>
        </template>
        <Component
          v-else
          :is="groupProxiesByProvider ? ProxiesByProvider : ProxiesContent"
          :name="name"
          :now="proxyGroup.now"
          :render-proxies="renderProxies"
          :render-all="true"
        />
        <ProxyPenetrationSection :group-name="name" />
      </div>
    </template>
  </CollapseCard>
</template>

<script setup lang="ts">
import { useBounceOnVisible } from '@/composables/bouncein'
import { useGroupNodeStats } from '@/composables/groupNodeStats'
import { useRenderProxies } from '@/composables/renderProxies'
import { isHiddenGroup } from '@/helper'
import { isWindowResizing } from '@/helper/windowResizeState'
import {
  handlerProxySelect,
  hiddenGroupMap,
  proxyGroupLatencyTest,
  proxyMap,
} from '@/store/proxies'
import {
  groupProxiesByProvider,
  manageHiddenGroup,
  proxyGroupIconMargin,
  proxyGroupIconSize,
  useLargeProxyGroupIcon,
} from '@/store/settings'
import { EyeIcon, EyeSlashIcon } from '@heroicons/vue/24/outline'
import { managedOutbounds, siteSetNames } from '@/store/openboxSiteSets'
import { failoverCurrentLaneId, failoverFailReasons, failoverLanesOf, failoverMembersOf, isFailoverGroup, isFailoverRejected, watchFailoverStatus } from '@/store/openboxFailover'
import { openPenetrationDialog } from '@/store/proxyGroupRulePenetration'
import { DARK_THEME, theme } from '@/store/settings'
import { twMerge } from 'tailwind-merge'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CollapseCard from '../common/CollapseCard.vue'
import LatencyTag from './LatencyTag.vue'
import ProxiesByProvider from './ProxiesByProvider.vue'
import ProxiesContent from './ProxiesContent.vue'
import FailoverLaneCards from './FailoverLaneCards.vue'
import FailoverLaneDetail from './FailoverLaneDetail.vue'
import FailoverStatusBar from './FailoverStatusBar.vue'
import ProxyGroupNow from './ProxyGroupNow.vue'
import ProxyIcon from './ProxyIcon.vue'
import ProxyPenetrationSection from './ProxyPenetrationSection.vue'
import ProxyPreview from './ProxyPreview.vue'

const props = defineProps<{
  name: string
  // 连接详情、规则卡片里那几个小卡片:仍按设置开关决定标题用大图标还是小图标。
  // 策略 / 节点两个页签不传(上游 v0.1.462 / v0.1.509 的组卡片只有大图标一套标题布局)。
  compactIcon?: boolean
}>()
// 组卡片标题是否用大图标:上游这两版里 ProxyGroup 压根没有小图标分支,
// 只有嵌套组(ProxyEmbeddedGroup)、故障转移页签标题才按 `!isMobile || 开关` 选。
const useLargeIcon = computed(() => (props.compactIcon ? useLargeProxyGroupIcon.value : true))
const proxyGroup = computed(() => proxyMap.value[props.name])
// 故障转移组:成员是各页签的引用加末尾的兜底拒绝,拒绝不是候选,圆点 / 计数里不算它
const isFailover = computed(() => isFailoverGroup(props.name))
// 所有页签都没通过测速、流量被拒绝:标题旁给个「已拒绝」标记
const isRejected = computed(() => isFailover.value && isFailoverRejected(props.name))
// 「已拒绝」标记的悬停提示:原来是展开后顶上的两行红字,上游 v0.1.500 挪进了标记的提示里
const rejectedTip = computed(() => {
  if (!isRejected.value) return ''
  const reasons = failoverFailReasons(props.name)
  return reasons
    ? `${t('failoverRejectedHint')}\n${t('failoverFailReason', { reasons })}`
    : t('failoverRejectedHint')
})
const allProxies = computed(() => (isFailover.value ? failoverMembersOf(props.name, proxyGroup.value.all ?? []) : proxyGroup.value.all ?? []))
const { renderProxies } = useRenderProxies(allProxies, props.name)
// 标题后的「有效 / 总数」
const nodeStats = useGroupNodeStats(allProxies, props.name)
const isLatencyTesting = ref(false)
const handlerLatencyTest = async () => {
  if (isLatencyTesting.value) return

  isLatencyTesting.value = true
  try {
    await proxyGroupLatencyTest(props.name)
    isLatencyTesting.value = false
  } catch {
    isLatencyTesting.value = false
  }
}
const { t } = useI18n()
// 节点管理里的这个组(有就是 Open-Box 自己生成的组,没有就是内核配置里别的出站)
const managedGroup = computed(() => managedOutbounds.value.find((g) => g.name === props.name))
// 故障转移组:底层是 selector + 内部 urltest 子组,但对用户它是「故障转移」,不显示成手动组
// 上游 v0.1.494:组类型统一走本地化(手动选择 / 自动优选 / 负载均衡 / 故障转移),
// 以前只有 failover 翻译、其余直接显示后端的英文 type。
// 映射表照上游:selector/select 同一档、fallback/failover 同一档,且**统一用 _short 那套短名**。
const GROUP_TYPE_SHORT: Record<string, string> = {
  selector: 'groupType_selector_short',
  select: 'groupType_selector_short',
  urltest: 'groupType_urltest_short',
  loadbalance: 'groupType_loadbalance_short',
  fallback: 'groupType_failover_short',
  failover: 'groupType_failover_short',
}
const typeText = computed(() => {
  // 上游 de(type, { failover }):故障转移组底层 type 是 selector,failover 标记优先
  if (isFailover.value) return t('groupType_failover_short')
  const key = GROUP_TYPE_SHORT[String(proxyGroup.value.type ?? '').trim().toLowerCase().replace(/[\s_-]+/g, '')]
  return key ? t(key) : proxyGroup.value.type
})
// 故障转移组展开后上栏选的页签:没点过就是内核此刻在的那个
const pickedLaneId = ref<string | null>(null)
const failoverLanes = computed(() => (isFailover.value ? failoverLanesOf(props.name, proxyMap.value) ?? [] : []))
const selectedLaneId = computed(() => {
  const lanes = failoverLanes.value
  if (pickedLaneId.value && lanes.some((l) => l.id === pickedLaneId.value)) return pickedLaneId.value
  return failoverCurrentLaneId(props.name, lanes, proxyGroup.value.now) ?? lanes[0]?.id ?? null
})
// 故障转移组自己拉运行状态(当前页签 / 最近切换按服务端记录来)
let releaseStatus: (() => void) | null = null
onMounted(() => {
  if (isFailover.value) releaseStatus = watchFailoverStatus()
})
onBeforeUnmount(() => {
  releaseStatus?.()
})
// 自动择优组和故障转移组都显示实际检测间隔和容差;手动组没有这两项
const intervalText = (interval: string) => {
  const m = /^(\d+)(m|s)$/.exec(interval)
  if (!m) return interval
  return `${m[1]} ${t(m[2] === 'm' ? 'groupUnitMinute' : 'groupUnitSecond')}`
}
const testMeta = computed(() => {
  const g = managedGroup.value
  if (!g || (g.type !== 'urltest' && g.type !== 'failover')) return ''
  const interval = g.interval || '300s'
  return `${t('groupInterval')} ${intervalText(interval)} · ${t('groupTolerance')} ${g.tolerance ?? 100} ${t('groupUnitMs')}`
})

const hiddenGroup = computed({
  get: () => isHiddenGroup(props.name),
  set: (value: boolean) => {
    hiddenGroupMap.value[props.name] = value
  },
})

const handlerGroupToggle = () => {
  hiddenGroup.value = !hiddenGroup.value
}

const titleIconSize = computed(() => Math.max(proxyGroupIconSize.value, 46))

// 「域名穿透」只给站点集(它们才有自己的匹配规则);节点组的成员是节点,没有域名可穿
const isSiteSet = computed(() => siteSetNames.value.has(props.name))
// hover 底色对齐上游的 --app-interactive-hover(亮色 #f1ead6 / 暗色 #264b3d)。
// 这里用具体色值而不是 CSS 变量,与 main 现有写法一致;改主题色时这两处要一起改。
const domainPenetrationHoverClass = computed(() =>
  theme.value === DARK_THEME
    ? 'hover:!bg-[#264b3d] hover:!border-base-content/[0.16]'
    : 'hover:!bg-[#f1ead6] hover:!border-base-content/[0.16]',
)

useBounceOnVisible()
</script>
