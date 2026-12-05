<template>
  <!-- 设置 · 终端分流:按局域网来源 IP / 网段指定出口。列表 + 右上角「+」,样式对齐目标分流。 -->
  <div class="flex h-full min-h-0 flex-col overflow-hidden">
    <Teleport
      defer
      to="#settings-header-actions"
    >
      <button
        v-if="profile"
        type="button"
        class="btn btn-primary btn-sm btn-square"
        v-tip="$t('clientRouteAdd')"
        :aria-label="$t('clientRouteAdd')"
        @click="openCreate"
      >
        <PlusIcon class="h-4 w-4" />
      </button>
    </Teleport>

    <div
      class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto"
      :style="padding"
    >
      <div class="flex flex-col app-page-content app-card-gap">
        <div
          v-if="loading"
          class="flex justify-center py-14"
        >
          <span class="loading loading-spinner loading-md" />
        </div>

        <EmptyAction
          v-else-if="!rows.length"
          :icon="DevicePhoneMobileIcon"
          :action="$t('clientRouteAdd')"
          @action="openCreate"
        >
          {{ $t('clientRouteEmpty') }}
        </EmptyAction>

        <!-- 拖拽排序:规则按这个顺序写进内核,先命中的先生效 -->
        <Draggable
          v-model="rows"
          :animation="150"
          :force-fallback="true"
          :fallback-tolerance="5"
          :fallback-on-body="true"
          handle=".drag-handle"
          ghost-class="opacity-40"
          item-key="id"
          class="flex flex-col gap-2"
          @end="persist([...rows])"
        >
          <template #item="{ element: r }">
        <div
          class="card bg-base-100 border-base-content/10 flex flex-row items-center gap-2 border p-3"
          :class="r.enabled === false && 'card-inactive'"
        >
          <Bars3Icon class="drag-handle text-base-content/40 h-4 w-4 shrink-0 cursor-move" />
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
              <span class="item-title max-w-full truncate text-base font-medium">{{ r.name }}</span>
              <span class="badge badge-outline badge-sm shrink-0 whitespace-nowrap">{{ r.admit ? $t('clientRouteAdmitBadge') : r.bypass ? $t('clientRouteBypassBadge') : r.outbound }}</span>
              <StatusBadge
                v-if="r.enabled === false"
                :on="false"
                on-text=""
                :off-text="$t('groupDisabledBadge')"
              />
              <span
                v-if="!r.bypass && !r.admit && !outboundExists(r.outbound)"
                class="text-warning text-xs"
              >{{ $t('clientRouteOutboundMissing', { name: r.outbound }) }}</span>
            </div>
            <div class="text-base-content/60 mt-0.5 text-xs break-all">
              <template v-if="matchOf(r) === 'mac'">{{ (r.macs || []).map(labelOfMac).join(' · ') }}</template>
              <template v-else>{{ r.sources.map(labelOf).join(' · ') }}</template>
            </div>
          </div>
          <button
            type="button"
            class="btn btn-ghost btn-square btn-sm"
            :class="r.enabled !== false && 'text-success'"
            v-tip="$t(r.enabled === false ? 'groupEnable' : 'groupDisable')"
            @click="toggle(r)"
          >
            <PowerIcon class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="btn btn-ghost btn-square btn-sm"
            v-tip="$t('edit')"
            @click="openEdit(r)"
          >
            <PencilSquareIcon class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="btn btn-ghost btn-square btn-sm hover:text-error"
            v-tip="$t('delete')"
            @click="remove(r)"
          >
            <TrashIcon class="h-4 w-4" />
          </button>
        </div>
          </template>
        </Draggable>
      </div>
    </div>

    <ClientRouteEditDialog
      v-model="dialogOpen"
      :route="editing"
      :known-clients="knownClients"
      :options="outboundOptions"
      @saved="onSaved"
    />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import {
  fetchKnownClients,
  fetchNodeGroups,
  fetchProfile,
  saveProfile,
  type OpenboxClientRoute,
  type OpenboxProfile,
  type OpenboxUserGroup,
} from '@/api/openbox'
import ClientRouteEditDialog from '@/components/clients/ClientRouteEditDialog.vue'
import EmptyAction from '@/components/common/EmptyAction.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { confirm } from '@/composables/confirm'
import { usePaddingForViews } from '@/composables/paddingViews'
import { useSerialListSaver } from '@/composables/serialListSaver'
import { dismissNotification, showNotification } from '@/helper/notification'
import { getDeviceName, getDeviceNameByMac, refreshKnownClients } from '@/helper/sourceip'
import { Bars3Icon, DevicePhoneMobileIcon, PencilSquareIcon, PlusIcon, PowerIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import Draggable from 'vuedraggable'

const { t } = useI18n()
const { padding } = usePaddingForViews({ offsetTop: 0, offsetBottom: 0 })

const profile = ref<OpenboxProfile | null>(null)
const groups = ref<OpenboxUserGroup[]>([])
const availableNodes = ref<Array<{ name: string; subscription: string }>>([])
const knownClients = ref<Array<{ ip: string; name: string; mac?: string }>>([])
const loading = ref(true)
const dialogOpen = ref(false)
const editing = ref<OpenboxClientRoute | null>(null)

const routes = computed(() => profile.value?.clientRoutes || [])
// 拖拽要求 v-model 绑一个 ref(vuedraggable 会整个替换数组),所以列表在本地存一份,跟着档案走
const rows = ref<OpenboxClientRoute[]>([])
watch(routes, (v) => { rows.value = [...v] }, { immediate: true })

// 出口候选:内置直连 / 拒绝(用它们当前的名字)、启用的节点组、单个节点(带订阅名)
const outboundOptions = computed(() => {
  const builtin = groups.value.filter((g) => g.kind && g.enabled !== false).map((g) => g.name)
  const userGroups = groups.value.filter((g) => !g.kind && g.enabled !== false).map((g) => g.name)
  return { builtin, groups: userGroups, nodes: availableNodes.value }
})

// 按什么认终端:ip 或 mac(老档案没有 match 字段,「不进内核」「白名单」带 MAC 的算 mac)
const matchOf = (r: OpenboxClientRoute) =>
  r.match === 'ip' || r.match === 'mac' ? r.match : (r.bypass || r.admit) && r.macs?.length ? 'mac' : 'ip'
// 白名单生效时,局域网里进内核的终端 / 网段个数
const admitCount = computed(
  () =>
    new Set(
      rows.value
        .filter((r) => r.enabled !== false && r.admit)
        .flatMap((r) => (matchOf(r) === 'mac' ? (r.macs || []).map((m) => m.toLowerCase().replace(/-/g, ':')) : r.sources)),
    ).size,
)

// 白名单生效时提示一次「只有这几个终端进内核」。上游是右上角的 toast
// (ClientRoutingPage 里 content:"clientRouteAdmitActive"、type:"alert-info"),
// 不是页面里的内联条 —— 这里跟着改成 toast,免得同一句提示出现两种样式。
// key 固定,连续改规则不会刷出一堆重复的;timeout 6 秒与上游一致。
// 位置与上游一致:紧跟在 admitCount 之后。watch 的第一个参数会立即求值,放到 const 声明
// 之前就是暂时性死区,组件初始化直接抛 ReferenceError、整页空白(2026-12-04 的回归)。
// 加载中、或名单被删空时先把这条关掉(上游 watch([loading, admitCount]) 同一行为),
// 否则改完规则旧数字还挂在角上;离开页面也关掉。
watch([loading, admitCount], ([isLoading, n]) => {
  if (isLoading || n <= 0) {
    dismissNotification('client-route-admit')
    return
  }
  showNotification({
    content: 'clientRouteAdmitActive',
    params: { count: String(n) },
    key: 'client-route-admit',
    type: 'alert-info',
    timeout: 6000,
  })
})
onUnmounted(() => dismissNotification('client-route-admit'))

const labelOfMac = (mac: string) => {
  const name = getDeviceNameByMac(mac)
  return name ? `${mac} (${name})` : mac
}
const outboundExists = (name: string) => {
  const o = outboundOptions.value
  return o.builtin.includes(name) || o.groups.includes(name) || o.nodes.some((n) => n.name === name)
}
const labelOf = (src: string) => {
  const ip = src.replace(/\/(32|128)$/, '')
  if (ip.includes('/')) return src
  const name = getDeviceName(ip)
  return name ? `${ip} (${name})` : src
}

const load = async () => {
  loading.value = true
  try {
    const [p, g] = await Promise.all([fetchProfile(), fetchNodeGroups()])
    profile.value = p
    groups.value = g.groups || []
    availableNodes.value = g.availableNodes || []
  } catch (error) {
    showNotification({
      content: 'routingLoadFailed',
      params: { message: error instanceof Error ? error.message : String(error) },
      type: 'alert-error',
    })
  } finally {
    loading.value = false
  }
  try {
    knownClients.value = (await fetchKnownClients()).clients || []
  } catch {
    knownClients.value = []
  }
  // 名字按 MAC > IP 标签 > 主机名取,进页面先把邻居表刷新一次
  await refreshKnownClients(true)
}

// 保存:拖拽、连续开关会连着触发,交给串行保存(上游 serialListSaver 同一套)——
// 立刻更新本地列表让界面跟手,请求排队,只让最新那次落盘,失败再拉一份回来。
const { persist } = useSerialListSaver<OpenboxClientRoute, OpenboxProfile>({
  list: rows,
  save: (next) => saveProfile({ clientRoutes: next }),
  reload: () => fetchProfile(),
  apply: (p) => {
    profile.value = p
  },
  onSaved: () => showNotification({ content: 'clientRouteSaved', type: 'alert-success' }),
  onError: (error) =>
    showNotification({
      content: 'saveFailed',
      params: { message: error instanceof Error ? error.message : String(error) },
      type: 'alert-error',
    }),
})

const openCreate = () => {
  editing.value = null
  dialogOpen.value = true
}
const openEdit = (r: OpenboxClientRoute) => {
  editing.value = r
  dialogOpen.value = true
}
const onSaved = (r: OpenboxClientRoute) => {
  const i = rows.value.findIndex((x) => x.id === r.id)
  const next = rows.value.slice()
  if (i >= 0) next[i] = r
  else next.push(r)
  void persist(next)
}
const toggle = (r: OpenboxClientRoute) => {
  void persist(rows.value.map((x) => (x.id === r.id ? { ...x, enabled: x.enabled === false } : x)))
}
const remove = async (r: OpenboxClientRoute) => {
  if (!(await confirm({ message: t('clientRouteDeleteConfirm', { name: r.name }) }))) return
  void persist(rows.value.filter((x) => x.id !== r.id))
}

onMounted(load)
</script>
