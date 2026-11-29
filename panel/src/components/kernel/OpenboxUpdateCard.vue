<template>
  <!-- embedded:嵌在顶部总卡片里时不带外框、标题和「当前版本」(版本号在标题行) -->
  <div :class="embedded ? undefined : 'card bg-base-100 border-base-300/60 border'">
    <div :class="embedded ? 'flex flex-col gap-3 text-sm' : 'card-body gap-3 p-4 text-sm'">
      <!-- 一行:[检查更新] 最新版本 vX [已是最新]。检查更新探到新版就弹确认框
           (带更新日志),点「确定更新」才真正升级;升级进行中按钮变成「查看进度」。 -->
      <div
        v-if="showStatusRow"
        class="flex flex-wrap items-center gap-2"
      >
        <button
          v-if="updateRunning"
          type="button"
          class="btn btn-sm"
          @click="updateDialogOpen = true"
        >
          <span class="loading loading-spinner loading-xs loading-inline" />
          {{ $t('obUpdateViewProgress') }}
        </button>
        <button
          v-else-if="!hideCheck"
          type="button"
          class="btn btn-sm"
          :disabled="checking"
          @click="check"
        >
          <span
            v-if="checking"
            class="loading loading-spinner loading-xs"
          />
          {{ $t('obUpdateCheck') }}
        </button>
        <template v-if="!embedded">
          <span class="text-base-content/70">{{ $t('obUpdateCurrent') }}:</span>
          <span class="font-mono">{{ updateInfo?.version || '—' }}</span>
        </template>
        <template v-if="latest">
          <span class="text-base-content/70">{{ $t('obUpdateLatest') }}:</span>
          <span class="font-mono">{{ latest.latest }}</span>
          <StatusBadge
            :on="!latest.hasUpdate"
            :on-text="$t('obUpdateUpToDate')"
            :off-text="$t('obUpdateAvailable')"
          />
        </template>
      </div>

      <OpenboxUpdateConfirmDialog
        v-model="confirmOpen"
        :current="latest?.current || updateInfo?.version || ''"
        :latest="latest?.latest || ''"
        :loading="notesLoading"
        :note="note"
        :url="notesUrl"
        :starting="updateStarting"
        @confirm="confirmUpdate"
      />

      <div
        v-if="!(embedded && hideCheck)"
        class="bg-base-content/10 h-px"
      />

      <!-- 自动更新计划:对齐上游 v0.1.500。「每 [N 天] 每天 [HH:00]」两个选择框常显,
           开关关闭时整组淡显并禁用;说明文字单独占一行,不再挤在开关后面。 -->
      <div class="flex flex-col gap-1.5">
        <div class="app-inline-gap flex flex-wrap items-center gap-y-2">
          <span class="font-medium">{{ $t('obUpdateAuto') }}</span>
          <input
            type="checkbox"
            class="toggle toggle-sm"
            :checked="plan.auto"
            @change="savePlan({ auto: ($event.target as HTMLInputElement).checked })"
          />
          <div
            class="app-inline-gap flex flex-wrap items-center gap-y-2"
            :class="!plan.auto && 'opacity-50'"
          >
            <span class="text-base-content/70">{{ $t('geoUpdateEvery') }}</span>
            <select
              class="select select-sm w-24"
              :value="plan.days"
              :disabled="!plan.auto"
              @change="savePlan({ days: Number(($event.target as HTMLSelectElement).value) })"
            >
              <option
                v-for="d in [1, 3, 7, 14, 30]"
                :key="d"
                :value="d"
              >{{ $t('geoUpdateDays', { days: d }) }}</option>
            </select>
            <span class="text-base-content/70">{{ $t('obUpdateAutoAt') }}</span>
            <select
              class="select select-sm w-24"
              :value="plan.hour"
              :disabled="!plan.auto"
              @change="savePlan({ hour: Number(($event.target as HTMLSelectElement).value) })"
            >
              <option
                v-for="h in 24"
                :key="h - 1"
                :value="h - 1"
              >{{ String(h - 1).padStart(2, '0') }}:00</option>
            </select>
          </div>
        </div>
        <p class="text-base-content/50 text-xs">{{ $t('obUpdateAutoHint') }}</p>
      </div>

    </div>
  </div>

</template>

<script setup lang="ts">
import type { OpenboxProfile, OpenboxUpdateChannel, OpenboxUpdateNote } from '@/api/openbox'
import { checkUpdate, fetchUpdateNotes } from '@/api/openbox'
import StatusBadge from '@/components/common/StatusBadge.vue'
import OpenboxUpdateConfirmDialog from '@/components/kernel/OpenboxUpdateConfirmDialog.vue'
// 升级进度是全局的(面板和内核各重启一次,用户可能待在任何页面),状态和弹窗都在
// composables/openboxUpdate 这个单例里,弹窗由 App.vue 挂在根上;这张卡只管发起和显示版本。
import {
  refreshUpdateInfo,
  startUpdate,
  updateDialogOpen,
  updateInfo,
  updateRunning,
  updateStarting,
} from '@/composables/openboxUpdate'
import { showNotification } from '@/helper/notification'
import { computed, onMounted, ref, watch } from 'vue'

const props = defineProps<{
  profile: OpenboxProfile
  patchProfile: (patch: Record<string, unknown>) => Promise<OpenboxProfile>
  embedded?: boolean
  // 上游 v0.1.494:内核页把「检查更新」并到「重启」按钮后面(用分隔线隔开),
  // 这时卡片里不再重复渲染这个按钮,由 KernelServiceCard 自己放
  hideCheck?: boolean
}>()

const latest = ref<{ current: string; latest: string; hasUpdate: boolean } | null>(null)
const checking = ref(false)
// 内嵌且检查按钮已并到父组件的按钮行时,这一行只在有内容(升级进行中 / 已有检查结果)时才出现
const showStatusRow = computed(
  () => !(props.embedded && props.hideCheck) || updateRunning.value || latest.value !== null,
)
const plan = computed(() => ({
  auto: props.profile.updates?.openbox?.auto === true,
  hour: props.profile.updates?.openbox?.hour ?? 4,
  days: props.profile.updates?.openbox?.days ?? 1,
  channel: props.profile.updates?.openbox?.channel ?? 'auto',
}))
// 上游 v0.1.493 起不再让用户手选下载通道:一律 auto(先直连 GitHub,不通或过慢时自动轮询内置镜像)。
// 命令行覆盖参数 --direct / --mirror 仍在安装脚本里,那是安装期的事,与面板无关。
const UPDATE_CHANNEL: OpenboxUpdateChannel = 'auto'

// 确认弹窗:探到新版就打开,更新日志按版本只取一次(取失败下次再试)
const confirmOpen = ref(false)
const note = ref<OpenboxUpdateNote | null>(null)
const notesLoading = ref(false)
const notesUrl = ref('https://github.com/timeflysoon/Open-Box/releases')
let notesFor = ''

const openConfirm = async () => {
  const version = latest.value?.latest || ''
  if (!version) return
  confirmOpen.value = true
  if (notesFor === version) return
  notesFor = version
  notesLoading.value = true
  note.value = null
  try {
    const r = await fetchUpdateNotes(version)
    note.value = r.note
    if (r.url) notesUrl.value = r.url
  } catch {
    notesFor = ''
  } finally {
    notesLoading.value = false
  }
}

const confirmUpdate = async () => {
  if (await startUpdate(UPDATE_CHANNEL)) confirmOpen.value = false
}

const check = async () => {
  checking.value = true
  try {
    const r = await checkUpdate()
    latest.value = r
    if (r.hasUpdate) void openConfirm()
    else showNotification({ content: 'obUpdateUpToDateToast', params: { latest: r.latest }, type: 'alert-success' })
  } catch (err) {
    showNotification({
      content: 'obUpdateCheckFailed',
      params: { message: err instanceof Error ? err.message : String(err) },
      type: 'alert-error',
    })
  } finally {
    checking.value = false
  }
}

// hideCheck 时父组件要自己画按钮,所以把状态和方法暴露出去
// 注意:必须放在 check 定义之后——写在前面会命中 TDZ,抛出
// 「Cannot access 'check' before initialization」,整张卡(及后续卡片)都渲染不出来。
defineExpose({ check, checking, latest })

// channel 不再由面板改(固定 auto),所以这里只保存自动更新的开关 / 天间隔 / 小时
const savePlan = async (patch: Partial<{ auto: boolean; hour: number; days: number }>) => {
  try {
    await props.patchProfile({ updates: { openbox: { ...plan.value, ...patch } } })
    showNotification({ content: 'obUpdatePlanSaved', type: 'alert-success' })
  } catch (err) {
    showNotification({
      content: 'routingSaveFailed',
      params: { message: err instanceof Error ? err.message : String(err) },
      type: 'alert-error',
    })
  }
}

onMounted(() => {
  void refreshUpdateInfo()
})
</script>
