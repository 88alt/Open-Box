<template>
  <DialogWrapper
    v-model="open"
    :title="$t('nodePortTitle')"
    modal-class="justify-end"
    box-class="h-full max-h-none w-full max-w-lg rounded-none rounded-l-box"
    content-class="flex min-h-0 flex-1 flex-col gap-0 p-0"
  >
    <template #title-right>
      <span class="text-base-content/60 shrink-0 text-xs tabular-nums">
        {{ $t('nodePortEnabledCount', { count: enabledCount, max: MAX_ENTRIES }) }}
      </span>
    </template>

    <div
      v-if="!draft"
      class="flex flex-1 items-center justify-center"
    >
      <span class="loading loading-spinner loading-sm" />
    </div>

    <div
      v-else
      class="flex min-h-0 flex-1 flex-col"
    >
      <div class="app-card-padding border-base-content/10 flex shrink-0 flex-col app-card-gap border-b">
        <!-- 总开关 -->
        <label class="flex cursor-pointer items-center justify-between gap-3">
          <span class="text-sm font-medium">{{ $t('nodePortEnable') }}</span>
          <input
            v-model="draft.enabled"
            type="checkbox"
            class="toggle toggle-sm"
          >
        </label>

        <p
          v-if="!draft.enabled"
          class="text-base-content/60 text-xs"
        >
          {{ $t('nodePortDisabledHint') }}
        </p>

        <template v-else>
          <!-- 与共享网络的区别,一句话说清 -->
          <p class="text-base-content/60 text-xs">
            {{ $t('nodePortVsShare') }}
          </p>

          <!-- 监听地址 / 类型 / UDP -->
          <div class="grid grid-cols-2 gap-2">
            <label class="flex flex-col gap-2">
              <span class="text-xs">{{ $t('nodePortListen') }}</span>
              <select
                v-model="draft.listen"
                class="select select-sm w-full"
              >
                <option value="127.0.0.1">{{ $t('nodePortListenLocal') }}</option>
                <option value="0.0.0.0">{{ $t('nodePortListenAny') }}</option>
              </select>
            </label>
            <label class="flex flex-col gap-2">
              <span class="text-xs">{{ $t('nodePortType') }}</span>
              <select
                v-model="draft.type"
                class="select select-sm w-full"
              >
                <option value="mixed">mixed</option>
                <option value="socks">socks5</option>
                <option value="http">http</option>
              </select>
            </label>
          </div>

          <label class="flex cursor-pointer items-center justify-between gap-3">
            <span class="text-xs">UDP</span>
            <input
              v-model="draft.udp"
              type="checkbox"
              class="toggle toggle-xs"
            >
          </label>

          <!-- 监听非本机:认证必填 -->
          <template v-if="draft.listen === '0.0.0.0'">
            <div class="alert alert-warning py-2 text-xs">
              {{ $t('nodePortOpenWarning') }}
            </div>
            <div class="flex flex-col gap-2">
              <span class="text-xs">{{ $t('nodePortAuth') }}</span>
              <div
                v-for="(u, i) in draft.users || []"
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
                  @click="draft.users?.splice(i, 1)"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </div>
              <button
                type="button"
                class="btn btn-ghost btn-sm self-start"
                @click="addUser"
              >
                <PlusIcon class="h-4 w-4" />
                {{ $t('nodePortAddUser') }}
              </button>
            </div>
          </template>
        </template>
      </div>

      <!-- 条目列表 -->
      <div
        v-if="draft.enabled"
        class="flex min-h-0 flex-1 flex-col"
      >
        <div class="border-base-content/10 flex shrink-0 items-center app-inline-gap border-b px-3 py-2">
          <TextInput
            v-model="filter"
            class="min-w-0 flex-1"
            :placeholder="`${$t('search')} · ${$t('nodePort')}`"
            clearable
          />
          <button
            type="button"
            class="btn btn-sm shrink-0"
            @click="pickerOpen = true"
          >
            <PlusIcon class="h-4 w-4" />
            {{ $t('nodePortAdd') }}
          </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto">
          <p
            v-if="!filteredRows.length"
            class="text-base-content/50 p-6 text-center text-sm"
          >
            {{ $t(rows.length ? 'nodePortNoMatch' : 'nodePortEmpty') }}
          </p>
          <div
            v-for="row in filteredRows"
            :key="row.tag"
            class="hover:bg-base-200/50 border-base-content/5 flex items-center app-inline-gap border-b px-3 py-2 last:border-b-0"
          >
            <input
              v-model="row.enabled"
              type="checkbox"
              class="toggle toggle-xs shrink-0"
            >
            <div class="flex min-w-0 flex-1 flex-col">
              <span
                class="truncate text-sm"
                :class="row.enabled ? '' : 'text-base-content/50'"
              >{{ row.tag }}</span>
              <span
                v-if="row.missing"
                class="text-warning text-xs"
              >{{ $t('nodePortTagMissing') }}</span>
            </div>
            <input
              v-model.number="row.port"
              type="number"
              min="1"
              max="65535"
              class="input input-sm w-20 shrink-0 text-right tabular-nums"
              :class="{ 'input-error': !isPortOk(row) }"
              @blur="normalizePort(row)"
            >
            <button
              type="button"
              class="btn btn-ghost btn-square btn-sm shrink-0"
              :title="$t('nodePortCopyAddr')"
              :aria-label="$t('nodePortCopyAddr')"
              @click="copyAddr(row)"
            >
              <ClipboardDocumentIcon class="h-4 w-4" />
            </button>
            <button
              type="button"
              class="btn btn-ghost btn-square btn-sm shrink-0 hover:text-error"
              :aria-label="$t('delete')"
              @click="removeRow(row.tag)"
            >
              <TrashIcon class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- 底栏 -->
      <div class="border-base-content/10 flex shrink-0 items-center app-inline-gap border-t px-3 py-2">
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
    </div>

    <!-- 选节点 -->
    <DialogWrapper
      v-model="pickerOpen"
      :title="$t('nodePortPickTitle')"
      box-class="w-full max-w-md"
    >
      <div class="flex max-h-[60vh] flex-col gap-2">
        <TextInput
          v-model="pickFilter"
          :placeholder="$t('search')"
          clearable
        />
        <div class="min-h-0 flex-1 overflow-y-auto">
          <label
            v-for="name in pickCandidates"
            :key="name"
            class="hover:bg-base-200/60 flex cursor-pointer items-center app-inline-gap rounded px-2 py-1.5 text-sm"
          >
            <input
              v-model="picked"
              type="checkbox"
              class="checkbox checkbox-xs shrink-0"
              :value="name"
            >
            <span class="truncate">{{ name }}</span>
          </label>
          <p
            v-if="!pickCandidates.length"
            class="text-base-content/50 p-4 text-center text-xs"
          >
            {{ $t('nodePortPickEmpty') }}
          </p>
        </div>
      </div>
      <template #footer>
        <span class="text-base-content/60 text-xs">
          {{ t('nodePortPickWillUse', { from: nextFreePort, to: nextFreePort + picked.length - 1 }) }}
        </span>
        <button
          type="button"
          class="btn btn-sm"
          @click="pickerOpen = false"
        >
          {{ $t('cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="!picked.length"
          @click="addPicked"
        >
          {{ $t('confirm') }}
        </button>
      </template>
    </DialogWrapper>
  </DialogWrapper>
</template>

<script setup lang="ts">
import type { OpenboxNodePortEntry, OpenboxNodePorts } from '@/api/openbox'
import { saveProfile } from '@/api/openbox'
import DialogWrapper from '@/components/common/DialogWrapper.vue'
import TextInput from '@/components/common/TextInput.vue'
import { showNotification } from '@/helper/notification'
import { proxyMap } from '@/store/proxies'
import { ClipboardDocumentIcon, PlusIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const open = defineModel<boolean>({ default: false })

const props = defineProps<{
  // 当前档案里的 nodePorts(由父组件传入,保存后父组件负责刷新)
  nodePorts?: OpenboxNodePorts
}>()

const emit = defineEmits<{ saved: [] }>()

const { t } = useI18n()

// 与后端 nodeport.MaxEntries 一致
const MAX_ENTRIES = 500
const DEFAULT_PORT = 8001

// 正在编辑的副本:保存前不动档案
type Row = OpenboxNodePortEntry & { missing?: boolean }
const draft = ref<{ enabled: boolean; listen: string; type: 'mixed' | 'socks' | 'http'; udp: boolean; users: { username: string; password: string }[] } | null>(null)
const rows = ref<Row[]>([])
const filter = ref('')
const saving = ref(false)
const dirty = ref(false)
const errorText = ref('')

const pickerOpen = ref(false)
const pickFilter = ref('')
const picked = ref<string[]>([])

// 每次打开都从档案重建副本
watch(open, (v) => {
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
  markMissing()
  filter.value = ''
  errorText.value = ''
  dirty.value = false
})

// 节点名在当前内核里找不到 = 疑似改名或被删。保留条目和端口号,只做提示。
const markMissing = () => {
  const known = new Set(Object.keys(proxyMap.value))
  if (!known.size) return // 内核数据还没拉到,不做判断
  for (const r of rows.value) r.missing = !known.has(r.tag)
}

watch(rows, () => { dirty.value = true }, { deep: true })
watch(draft, () => { dirty.value = true }, { deep: true })

const enabledCount = computed(() => rows.value.filter((r) => r.enabled).length)

const filteredRows = computed(() => {
  const q = filter.value.trim().toLowerCase()
  if (!q) return rows.value
  return rows.value.filter(
    (r) => r.tag.toLowerCase().includes(q) || String(r.port).includes(q),
  )
})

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

// 下一个空闲端口:从 8001 起找,跳过已占用的
const nextFreePort = computed(() => {
  const used = new Set(rows.value.map((r) => Number(r.port)))
  for (let p = DEFAULT_PORT; p <= 65535; p++) if (!used.has(p)) return p
  return 0
})

// 可添加的节点:当前内核里存在、且还没分配端口的
const pickCandidates = computed(() => {
  const taken = new Set(rows.value.map((r) => r.tag))
  const q = pickFilter.value.trim().toLowerCase()
  return Object.keys(proxyMap.value)
    .filter((n) => !taken.has(n))
    .filter((n) => !q || n.toLowerCase().includes(q))
    .sort()
})

const addUser = () => {
  if (!draft.value) return
  draft.value.users.push({ username: '', password: '' })
}

const addPicked = () => {
  let port = nextFreePort.value
  for (const name of picked.value) {
    if (rows.value.length >= MAX_ENTRIES) break
    rows.value.push({ tag: name, port, enabled: true })
    port += 1
  }
  picked.value = []
  pickFilter.value = ''
  pickerOpen.value = false
}

const removeRow = (tag: string) => {
  rows.value = rows.value.filter((r) => r.tag !== tag)
}

const copyAddr = async (row: Row) => {
  const scheme = draft.value?.type === 'http' ? 'http' : 'socks5'
  const host = draft.value?.listen === '0.0.0.0' ? '<本机局域网IP>' : '127.0.0.1'
  const text = `${scheme}://${host}:${row.port}`
  try {
    await navigator.clipboard.writeText(text)
    showNotification({ content: 'nodePortCopied', params: { addr: text }, type: 'alert-success' })
  } catch {
    showNotification({ content: 'nodePortCopyFailed', type: 'alert-error' })
  }
}

// 保存前的本地校验:与后端规则一致,先在这里挡一次,错误定位到具体行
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
