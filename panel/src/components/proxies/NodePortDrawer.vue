<template>
  <DialogWrapper
    v-model="open"
    :title="$t('nodePortTitle')"
    box-class="grid! w-full max-w-4xl grid-rows-[auto_minmax(0,max-content)_minmax(12rem,1fr)_auto] max-sm:grid-rows-[auto_minmax(0,max-content)_minmax(16rem,1fr)_auto]"
    content-class="contents"
  >
    <template #title-right>
      <span class="text-base-content/60 shrink-0 text-xs tabular-nums">
        {{ $t('nodePortEnabledCount', { count: enabledCount, max: MAX_ENTRIES }) }}
      </span>
    </template>

    <!-- 上半部分:节点端口的全局设置 -->
    <div
      v-if="draft"
      class="app-card-padding border-base-content/10 flex shrink-0 flex-col gap-3 border-b"
    >
      <!-- 总开关:开关紧跟文字,不要两头对齐拉开 -->
      <div class="flex items-center gap-2">
        <label class="flex cursor-pointer items-center gap-2">
          <span class="text-sm font-medium">{{ $t('nodePortEnable') }}</span>
          <input
            v-model="draft.enabled"
            type="checkbox"
            class="toggle toggle-sm"
          >
        </label>
      </div>

      <p
        v-if="!draft.enabled"
        class="text-base-content/60 text-xs"
      >
        {{ $t('nodePortDisabledHint') }}
      </p>

      <template v-if="draft.enabled">
        <p class="text-base-content/60 text-xs">
          {{ $t('nodePortVsShare') }}
        </p>

        <!-- 监听地址 / 类型 -->
        <div class="grid gap-3 sm:grid-cols-2">
          <label class="flex flex-col gap-1">
            <span class="text-xs">{{ $t('nodePortListen') }}</span>
            <select
              v-model="draft.listen"
              class="select select-sm w-full"
            >
              <option value="127.0.0.1">{{ $t('nodePortListenLocal') }}</option>
              <option value="0.0.0.0">{{ $t('nodePortListenAny') }}</option>
            </select>
          </label>

          <label class="flex flex-col gap-1">
            <span class="text-xs">{{ $t('nodePortType') }}</span>
            <select
              v-model="draft.type"
              class="select select-sm w-full"
              @change="onTypeChange"
            >
              <option value="mixed">mixed</option>
              <option value="http">http</option>
              <option value="socks">socks</option>
            </select>
          </label>
        </div>

        <!-- 起始端口 + 说明图标,右侧 UDP 开关:同一行,底对齐 -->
        <div class="flex items-end gap-3">
          <label class="flex flex-col gap-1">
            <span class="text-xs">{{ $t('nodePortStartPort') }}</span>
            <div class="flex items-center gap-1">
              <!-- 浏览器自带的上下调节按钮自己带一块不透明底色、高度还顶满整个输入框,
                   在半圆胶囊两端会露出方角,所以藏掉,换成胶囊里面垂直居中的两个小箭头 -->
              <div class="relative">
                <input
                  v-model.number="startPort"
                  type="number"
                  :min="START_PORT_MIN"
                  :max="START_PORT_MAX"
                  class="input input-sm w-28 pe-8 tabular-nums [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
                  :class="{ 'input-error': !startPortOk }"
                  @blur="applyStartPort"
                  @keydown.up.prevent="stepStartPort(1)"
                  @keydown.down.prevent="stepStartPort(-1)"
                >
                <div class="absolute end-3.5 top-1/2 flex -translate-y-1/2 flex-col">
                  <button
                    type="button"
                    tabindex="-1"
                    class="text-base-content/50 hover:text-base-content cursor-pointer leading-none disabled:cursor-default disabled:opacity-30"
                    :aria-label="$t('numberIncrease', { label: $t('nodePortStartPort') })"
                    :disabled="Number(startPort) >= START_PORT_MAX"
                    @click="stepStartPort(1)"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    tabindex="-1"
                    class="text-base-content/50 hover:text-base-content cursor-pointer leading-none disabled:cursor-default disabled:opacity-30"
                    :aria-label="$t('numberDecrease', { label: $t('nodePortStartPort') })"
                    :disabled="Number(startPort) <= START_PORT_MIN"
                    @click="stepStartPort(-1)"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
              <button
                v-tip="$t('nodePortStartPortTip', { from: START_PORT_MIN, to: START_PORT_MAX })"
                type="button"
                class="app-compact-action btn btn-ghost btn-circle btn-xs shrink-0"
                :aria-label="$t('nodePortStartPortTip', { from: START_PORT_MIN, to: START_PORT_MAX })"
              >
                <InformationCircleIcon class="h-4 w-4" />
              </button>
            </div>
          </label>

          <!-- http 代理只有 TCP,UDP 开关没有意义,隐藏 -->
          <label
            v-if="draft.type !== 'http'"
            class="mb-2 ml-auto flex cursor-pointer items-center gap-2">
            <span class="text-xs">{{ $t('nodePortUdp') }}</span>
            <input
              v-model="draft.udp"
              type="checkbox"
              class="toggle toggle-sm"
            >
          </label>
        </div>

        <!-- 监听非本机:警告 + 认证区 -->
        <template v-if="draft.listen === '0.0.0.0'">
          <div class="alert alert-warning py-2 text-xs">
            {{ $t('nodePortOpenWarning') }}
          </div>
          <div class="flex flex-col gap-2">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium">{{ $t('nodePortAuth') }}</span>
              <button
                type="button"
                class="btn btn-ghost btn-xs"
                @click="addUser"
              >
                <PlusIcon class="h-3.5 w-3.5" />
                {{ $t('nodePortAddUser') }}
              </button>
            </div>
            <p
              v-if="!draft.users.length"
              class="text-base-content/50 text-xs"
            >
              {{ $t('nodePortAuthRequired') }}
            </p>
            <div
              v-for="(u, i) in draft.users"
              :key="i"
              class="flex items-center gap-2"
            >
              <input
                v-model="u.username"
                class="input input-sm min-w-0 flex-1"
                :placeholder="$t('nodePortUsername')"
              >
              <input
                v-model="u.password"
                type="text"
                class="input input-sm min-w-0 flex-1"
                :placeholder="$t('nodePortPassword')"
              >
              <button
                type="button"
                class="btn btn-ghost btn-square btn-sm shrink-0 hover:text-error"
                :aria-label="$t('delete')"
                @click="draft.users.splice(i, 1)"
              >
                <TrashIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </template>
      </template>
    </div>

    <!-- 左右穿梭 -->
    <div
      v-if="draft && draft.enabled"
      class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_auto_minmax(0,1.2fr)] grid-rows-[minmax(0,1fr)] gap-3 px-3 py-3 max-md:grid-cols-1 max-md:grid-rows-[minmax(0,1fr)_auto_minmax(0,1fr)]"
    >
      <!-- 左:所有订阅节点 -->
      <div class="grid min-h-0 min-w-0 grid-rows-[minmax(0,max-content)_minmax(4rem,1fr)] overflow-hidden rounded-lg border border-base-content/10">
        <div class="border-base-content/10 flex min-h-0 flex-col gap-1 border-b px-2 py-1.5 [&>*]:shrink-0">
          <div class="flex items-center gap-2">
            <span class="text-xs font-medium whitespace-nowrap">
              {{ $t('nodePortAllNodes') }} ({{ availableNodes.length }})
            </span>
            <div class="relative min-w-0 flex-1">
              <input
                v-model="filter"
                type="text"
                class="input input-xs join-item w-full"
                :placeholder="$t('groupMemberFilter')"
              >
            </div>
          </div>
          <BulkPick
            :subscription="memberSub"
            :subscriptions="subscriptionNames"
            @select-all="tickAllAvailable"
            @invert="tickInvertAvailable"
            @clear="tickNoneAvailable"
            @update:subscription="onSubFilter"
          />
        </div>
        <div class="min-h-0 overflow-y-auto overscroll-contain">
          <p
            v-if="!filteredAvailable.length"
            class="text-base-content/50 p-3 text-center text-xs"
          >
            {{ $t('nodePortPickEmpty') }}
          </p>
          <label
            v-for="item in filteredAvailable"
            :key="item.name"
            class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-sm"
            :class="pickRowHoverClass"
          >
            <input
              v-model="checkedAvailable"
              type="checkbox"
              class="checkbox checkbox-xs shrink-0"
              :value="item.name"
            >
            <span
              class="min-w-0 flex-1 truncate"
              :class="rowTags.has(item.name) ? 'text-base-content/70' : ''"
            >{{ item.name }}</span>
            <span
              v-if="rowTags.has(item.name)"
              class="badge badge-success badge-outline badge-xs shrink-0"
            >{{ $t('nodePortJoined') }}</span>
            <span
              v-else-if="item.subscription"
              class="badge badge-ghost badge-xs shrink-0"
            >{{ item.subscription }}</span>
            <button
              type="button"
              class="btn btn-ghost btn-xs shrink-0 px-1"
              v-tip="rowTags.has(item.name) ? $t('groupMoveLeft') : $t('groupMoveRight')"
              @click.prevent="toggleOne(item.name)"
            >
              <ChevronLeftIcon
                v-if="rowTags.has(item.name)"
                class="text-base-content/30 h-4 w-4"
              />
              <ChevronRightIcon
                v-else
                class="text-base-content/30 h-4 w-4"
              />
            </button>
          </label>
        </div>
      </div>

      <!-- 中间搬运 -->
      <div class="flex flex-col items-center justify-center gap-2 max-md:flex-row">
        <button
          type="button"
          class="btn btn-sm btn-square"
          :disabled="!checkedAvailable.length"
          v-tip="$t('groupMoveRight')"
          @click="moveRight"
        >
          <ChevronRightIcon class="h-4 w-4 max-md:rotate-90" />
        </button>
        <button
          type="button"
          class="btn btn-sm btn-square"
          :disabled="!checkedRows.length"
          v-tip="$t('groupMoveLeft')"
          @click="moveLeft"
        >
          <ChevronLeftIcon class="h-4 w-4 max-md:-rotate-90" />
        </button>
      </div>

      <!-- 右:已转换的节点端口。只留「名称 · 类型 · 端口」三项,与参考一致 -->
      <div class="grid min-h-0 min-w-0 grid-rows-[minmax(0,max-content)_minmax(4rem,1fr)] overflow-hidden rounded-lg border border-base-content/10">
        <div class="border-base-content/10 flex min-h-0 flex-col gap-1 border-b px-2 py-1.5 [&>*]:shrink-0">
          <div class="flex items-center gap-2">
            <span class="text-xs font-medium whitespace-nowrap">
              {{ $t('nodePortSelected') }} ({{ rows.length }})
            </span>
            <div class="relative min-w-0 flex-1">
              <input
                v-model="selectedFilter"
                type="text"
                class="input input-xs join-item w-full"
                :placeholder="$t('groupMemberFilter')"
              >
            </div>
          </div>
          <BulkPick
            :subscription="selectedSub"
            :subscriptions="selectedSubNames"
            @select-all="tickAllRows"
            @invert="tickInvertRows"
            @clear="tickNoneRows"
            @update:subscription="(v: string[]) => (selectedSub = v)"
          />
        </div>
        <div class="min-h-0 overflow-y-auto overscroll-contain">
          <p
            v-if="!filteredRows.length"
            class="text-base-content/50 p-3 text-center text-xs"
          >
            {{ rows.length ? $t('groupNoSelected') : $t('nodePortEmpty') }}
          </p>
          <label
            v-for="row in filteredRows"
            :key="row.tag"
            class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-sm"
            :class="pickRowHoverClass"
          >
            <input
              v-model="row.checked"
              type="checkbox"
              class="checkbox checkbox-xs shrink-0"
            >
            <button
              type="button"
              class="btn btn-ghost btn-xs shrink-0 px-1"
              v-tip="$t('groupMoveLeft')"
              @click.prevent="removeRow(row.tag)"
            >
              <ChevronLeftIcon class="text-base-content/30 h-4 w-4" />
            </button>
            <span
              class="min-w-0 flex-1 truncate"
              :title="row.tag"
            >{{ row.tag }}</span>
            <span class="bg-base-content/10 shrink-0 rounded px-1 text-[11px]">
              {{ draft.type }}
            </span>
            <input
              v-model.number="row.port"
              type="number"
              min="1"
              max="65535"
              class="input input-xs w-20 shrink-0 text-right tabular-nums"
              :class="{ 'input-error': !isPortOk(row) }"
              @blur="normalizePort(row)"
            >
          </label>
        </div>
      </div>
    </div>

    <!-- 底栏 -->
    <div class="border-base-content/10 flex shrink-0 items-center gap-2 border-t px-3 py-2">
      <span
        v-if="errorText"
        class="text-error min-w-0 flex-1 truncate text-xs"
      >{{ errorText }}</span>
      <span
        v-else
        class="text-base-content/60 min-w-0 flex-1 text-xs tabular-nums"
      >{{ t('nodePortRowCount', { count: rows.length, max: MAX_ENTRIES }) }}</span>
      <button
        type="button"
        class="btn btn-sm shrink-0"
        :disabled="saving"
        @click="open = false"
      >
        {{ $t('cancel') }}
      </button>
      <button
        type="button"
        class="btn btn-primary btn-sm shrink-0"
        :disabled="saving || !dirty"
        @click="save"
      >
        <span
          v-if="saving"
          class="loading loading-spinner loading-xs"
        />
        {{ $t('subscriptionSave') }}
      </button>
    </div>
  </DialogWrapper>
</template>

<script setup lang="ts">
import type { OpenboxNodePortEntry, OpenboxNodePorts } from '@/api/openbox'
import { fetchNodeGroups, saveProfile } from '@/api/openbox'
import DialogWrapper from '@/components/common/DialogWrapper.vue'
import BulkPick from '@/components/subscription/BulkPick.vue'
import { showNotification } from '@/helper/notification'
import { DARK_THEME, theme } from '@/store/settings'
import { proxyMap } from '@/store/proxies'
import {
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpIcon,
  InformationCircleIcon,
  PlusIcon,
  TrashIcon,
} from '@heroicons/vue/24/outline'
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const open = defineModel<boolean>({ default: false })

const props = defineProps<{
  nodePorts?: OpenboxNodePorts
}>()

const emit = defineEmits<{ saved: [] }>()

const { t } = useI18n()

// 穿梭框每一行的 hover 底色对齐上游的 --app-interactive-hover(亮色 #f1ead6 / 暗色 #264b3d),
// 和 ProxyGroup.vue 一样用具体色值;改主题色时要一起改。
const pickRowHoverClass = computed(() =>
  theme.value === DARK_THEME ? 'hover:bg-[#264b3d]' : 'hover:bg-[#f1ead6]',
)

const MAX_ENTRIES = 500
const DEFAULT_PORT = 8001
// 起始端口的可选范围(与维护者给的参考工具一致:min=8001 max=8500)
const START_PORT_MIN = 8001
const START_PORT_MAX = 8500
const MAX_PORT = 65535

type Row = OpenboxNodePortEntry & { missing?: boolean; checked?: boolean }
type NodeItem = { name: string; subscription: string }

const draft = ref<{
  enabled: boolean
  listen: string
  type: 'mixed' | 'socks' | 'http'
  udp: boolean
  users: { username: string; password: string }[]
} | null>(null)
const rows = ref<Row[]>([])
const allNodes = ref<NodeItem[]>([])
const filter = ref('')
// 右栏的名称过滤
const selectedFilter = ref('')
const memberSub = ref<string[]>([])
const checkedAvailable = ref<string[]>([])
// 右栏的订阅筛选(只列已选条目涉及的订阅)
const selectedSub = ref<string[]>([])
const saving = ref(false)
const dirty = ref(false)
const errorText = ref('')

// 节点清单用 groups 接口拿:它带订阅归属,是仓库里「获取全部节点」的唯一正确来源
// (代理页的 proxyMap 只有内核已加载的出站,订阅里没进内核的节点拿不到)。
const loadNodes = async () => {
  try {
    const data = await fetchNodeGroups()
    allNodes.value = (data.availableNodes || []).map((n) => ({
      name: n.name,
      subscription: n.subscription || '',
    }))
  } catch {
    allNodes.value = []
  }
}

watch([open, () => props.nodePorts], ([v]) => {
  if (!v) return
  const np = props.nodePorts
  draft.value = {
    enabled: np?.enabled ?? false,
    listen: np?.listen || '127.0.0.1',
    type: np?.type || 'mixed',
    udp: np?.udp !== false,
    users: (np?.users || []).map((u) => ({ ...u })),
  }
  rows.value = (np?.entries || []).map((e) => ({ ...e }))
  // 起点默认 8001;档案里已有条目时取最小值,让人看到的就是实际起点
  const ports = rows.value.map((r) => Number(r.port)).filter((n) => n > 0)
  startPort.value = ports.length ? Math.min(...ports) : DEFAULT_PORT
  markMissing()
  filter.value = ''
  selectedFilter.value = ''
  selectedSub.value = []
  memberSub.value = []
  checkedAvailable.value = []
  errorText.value = ''
  dirty.value = false
  void loadNodes()
})

// 左栏要跟着订阅走:抽屉开着期间定时重拉节点清单(订阅那边更新,这里实时同步)。
// 注意只刷新【左栏的候选】,绝不动 rows —— 右边是已保存的 listeners,保存后必须固定不变,
// 否则订阅一变下游端口对应的节点 IP 就跟着变,用户没法控制。
let syncTimer: ReturnType<typeof setInterval> | undefined
const stopSync = () => {
  if (syncTimer) {
    clearInterval(syncTimer)
    syncTimer = undefined
  }
}

watch(open, (v) => {
  stopSync()
  if (!v) return
  // 与订阅列表的长轮询错开,不抢同一个节奏
  syncTimer = setInterval(() => {
    if (typeof document !== 'undefined' && document.hidden) return
    void loadNodes()
  }, 10_000)
})

onUnmounted(stopSync)

// 节点名在当前内核里找不到 = 疑似改名或被删。保留条目和端口号,只做提示。
const markMissing = () => {
  const known = new Set(Object.keys(proxyMap.value))
  if (!known.size) return
  for (const r of rows.value) r.missing = !known.has(r.tag)
}

watch(rows, () => { dirty.value = true }, { deep: true })
watch(draft, () => { dirty.value = true }, { deep: true })

const enabledCount = computed(() => rows.value.filter((r) => r.enabled).length)

// 订阅下拉的选项。值带 sub: 前缀,避免有人把订阅命名成「全部」时和内置项撞车
// (与「添加分组」的 SubscriptionFilter 同一口径)。
const subscriptionOptions = computed(() => {
  const seen: string[] = []
  for (const n of allNodes.value) {
    if (n.subscription && !seen.includes(n.subscription)) seen.push(n.subscription)
  }
  return seen.map((name) => ({ value: `sub:${name}`, label: name }))
})

// 左边:所有订阅节点,【包含】已转换的那些(左右是一一对应的关系)。
// 已转换的显示为已加入状态,而不是从左边消失——否则看不出这个节点对应哪条 listener。
const availableNodes = computed(() => allNodes.value)

// 已转换的节点名。用于在左栏标出「已加入」并把搬运箭头换成移除。
const rowTags = computed(() => new Set(rows.value.map((r) => r.tag)))

const filteredAvailable = computed(() => {
  const q = filter.value.trim().toLowerCase()
  const subs = memberSub.value.map((v) => (v.startsWith('sub:') ? v.slice(4) : v))
  return availableNodes.value.filter((n) => {
    if (q && !n.name.toLowerCase().includes(q)) return false
    if (subs.length && !subs.includes(n.subscription)) return false
    return true
  })
})

// 右栏:按名称和订阅过滤后看到的那批(全选 / 反选 / 清空只作用于它)
const filteredRows = computed(() => {
  const q = selectedFilter.value.trim().toLowerCase()
  const subs = selectedSub.value.map((v) => (v.startsWith('sub:') ? v.slice(4) : v))
  const subOf = new Map(allNodes.value.map((n) => [n.name, n.subscription]))
  return rows.value.filter((r) => {
    if (q && !r.tag.toLowerCase().includes(q)) return false
    if (subs.length && !subs.includes(subOf.get(r.tag) ?? '')) return false
    return true
  })
})

const checkedRows = computed(() => rows.value.filter((r) => r.checked))

const onSubFilter = (v: string[]) => { memberSub.value = v }

const isPortOk = (r: Row) => {
  const p = Number(r.port)
  return Number.isInteger(p) && p >= 1 && p <= 65535
}

const normalizePort = (r: Row) => {
  if (!isPortOk(r)) {
    r.port = nextFreePort.value
    return
  }
  if (rows.value.some((o) => o !== r && o.port === r.port)) {
    r.port = nextFreePort.value
    errorText.value = t('nodePortPortTaken')
  }
}

const nextFreePort = computed(() => {
  const used = new Set(rows.value.map((r) => Number(r.port)))
  for (let p = startPort.value; p <= MAX_PORT; p++) if (!used.has(p)) return p
  return 0
})

// ---- 起始端口:可改,改了之后按新起点从 8001 起整段重排(与参考工具一致) ----
const startPort = ref(DEFAULT_PORT)

const startPortOk = computed(() => {
  const v = Number(startPort.value)
  if (!Number.isInteger(v) || v < START_PORT_MIN || v > START_PORT_MAX) return false
  // 起点 + 条目数不能越过 65535
  return v + Math.max(0, rows.value.length - 1) <= MAX_PORT
})

// 提示里要显示的结束端口:起点 + 条目数 - 1
const portRangeTo = computed(() => {
  const v = Number(startPort.value) || DEFAULT_PORT
  return Math.min(MAX_PORT, v + Math.max(0, rows.value.length - 1))
})

// 失焦时生效:按新起点重新分配所有条目的端口(顺序不变)
// 起始端口的上下箭头 / 键盘上下键:加减 1 之后走和失焦一样的夹取 + 整段重排
const stepStartPort = (delta: number) => {
  const cur = Number(startPort.value)
  startPort.value = (Number.isInteger(cur) ? cur : DEFAULT_PORT) + delta
  applyStartPort()
}

const applyStartPort = () => {
  let v = Number(startPort.value)
  if (!Number.isInteger(v)) v = DEFAULT_PORT
  // 夹到 8001~8500
  v = Math.min(START_PORT_MAX, Math.max(START_PORT_MIN, v))
  startPort.value = v
  if (rows.value.length && v + rows.value.length - 1 > MAX_PORT) {
    errorText.value = t('nodePortTooMany', { max: MAX_PORT - v + 1 })
    startPort.value = DEFAULT_PORT
    return
  }
  // 从起点开始按当前顺序重排;用户手动改过的端口在这里会被统一覆盖,
  // 因为「改起始端口」的语义就是整段重排。
  rows.value.forEach((r, i) => {
    r.port = v + i
  })
  errorText.value = ''
  dirty.value = true
}

// 切换类型:右上角每行的类型徽标跟着变,相当于整批改了 listener 类型
const onTypeChange = () => {
  errorText.value = ''
  dirty.value = true
}

const addUser = () => {
  if (!draft.value) return
  draft.value.users.push({ username: '', password: '' })
}

const moveRight = () => {
  let port = nextFreePort.value
  const taken = new Set(rows.value.map((r) => r.tag))
  for (const name of checkedAvailable.value) {
    if (rows.value.length >= MAX_ENTRIES) break
    if (taken.has(name)) continue
    rows.value.push({ tag: name, port, enabled: true })
    taken.add(name)
    port++
  }
  checkedAvailable.value = []
  dirty.value = true
}

// 左栏单条的加入 / 移除(已转换的显示为移除)
const toggleOne = (name: string) => {
  if (rowTags.value.has(name)) {
    removeRow(name)
    return
  }
  addOne(name)
}

const addOne = (name: string) => {
  if (rows.value.length >= MAX_ENTRIES) return
  if (rows.value.some((r) => r.tag === name)) return
  rows.value.push({ tag: name, port: nextFreePort.value, enabled: true })
  checkedAvailable.value = checkedAvailable.value.filter((n) => n !== name)
  dirty.value = true
}

const moveLeft = () => {
  const drop = new Set(checkedRows.value.map((r) => r.tag))
  rows.value = rows.value.filter((r) => !drop.has(r.tag))
  dirty.value = true
}

const removeRow = (tag: string) => {
  rows.value = rows.value.filter((r) => r.tag !== tag)
}

// 左栏:全选 / 反选 / 清空(作用于当前筛选出来的那批)
const tickAllAvailable = () => {
  checkedAvailable.value = filteredAvailable.value.map((n) => n.name)
}
const tickInvertAvailable = () => {
  const cur = new Set(checkedAvailable.value)
  checkedAvailable.value = filteredAvailable.value.map((n) => n.name).filter((n) => !cur.has(n))
}
const tickNoneAvailable = () => { checkedAvailable.value = [] }

// 右栏:全选 / 反选 / 清空
const tickAllRows = () => { filteredRows.value.forEach((r) => { r.checked = true }) }
const tickInvertRows = () => { filteredRows.value.forEach((r) => { r.checked = !r.checked }) }
const tickNoneRows = () => { rows.value.forEach((r) => { r.checked = false }) }

// BulkPick 要的是订阅名数组(不带 sub: 前缀)
const subscriptionNames = computed(() =>
  subscriptionOptions.value.map((o: { value: string; label: string }) => o.label),
)
// 右栏:已选条目涉及的订阅(去重)
const selectedSubNames = computed(() => {
  const used = new Set(rows.value.map((r) => r.tag))
  const seen: string[] = []
  for (const n of allNodes.value) {
    if (used.has(n.name) && n.subscription && !seen.includes(n.subscription)) seen.push(n.subscription)
  }
  return seen
})

const validate = (): string => {
  const d = draft.value
  if (!d) return ''
  if (d.listen !== '127.0.0.1') {
    const ok = d.users.length > 0 && d.users.every((u) => u.username.trim() && u.password)
    if (!ok) return t('nodePortAuthRequired')
  }
  if (rows.value.length > MAX_ENTRIES) return t('nodePortTooMany', { max: MAX_ENTRIES })
  const seenTag = new Set<string>()
  const seenPort = new Set<number>()
  for (const r of rows.value) {
    if (!r.tag) return t('nodePortTagEmpty')
    if (seenTag.has(r.tag)) return t('nodePortTagDup', { tag: r.tag })
    seenTag.add(r.tag)
    if (!isPortOk(r)) return t('nodePortPortInvalid', { tag: r.tag })
    if (r.enabled) {
      if (seenPort.has(Number(r.port))) return t('nodePortPortDup', { port: r.port })
      seenPort.add(Number(r.port))
    }
  }
  return ''
}

const save = async () => {
  const d = draft.value
  if (!d || saving.value) return
  errorText.value = ''
  const err = validate()
  if (err) {
    errorText.value = err
    return
  }
  saving.value = true
  try {
    await saveProfile({
      nodePorts: {
        enabled: d.enabled,
        listen: d.listen,
        type: d.type,
        udp: d.udp,
        users: d.users,
        entries: rows.value.map((r) => ({ tag: r.tag, port: Number(r.port), enabled: r.enabled })),
      },
    })
    dirty.value = false
    showNotification({ content: 'nodePortSaved', type: 'alert-success' })
    emit('saved')
    open.value = false
  } catch (e) {
    errorText.value = e instanceof Error ? e.message : String(e)
  } finally {
    saving.value = false
  }
}
</script>
