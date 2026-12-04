<template>
  <div :class="embedded ? 'bg-transparent' : 'card bg-base-100 border-base-300/60 border'">
    <div class="card-body gap-3 p-4">
      <div class="app-card-gap flex flex-col items-start">
        <div class="flex flex-col gap-1">
          <h2 class="text-base font-semibold">{{ $t('bypassPortsTitle') }}</h2>
          <p class="text-base-content/60 text-xs">{{ $t('bypassPortsDescription') }}</p>
        </div>
        <div
          v-segmented
          role="tablist"
          class="tabs-box tabs tabs-xs shrink-0"
        >
          <a
            v-for="m in MODES"
            :key="m.value"
            role="tab"
            class="tab"
            :class="mode === m.value && 'tab-active'"
            :aria-disabled="saving || undefined"
            @click="switchMode(m.value)"
          >
            {{ $t(m.label) }}
          </a>
        </div>
      </div>
      <div class="flex min-w-0 flex-col gap-1">
        <TagInput
          :key="mode"
          ref="portsInput"
          v-model="current"
          :label="$t('bypassPortsTitle')"
          :placeholder="$t('bypassPortsPlaceholder')"
          :separator="ADDRESS_SEPARATOR"
          :disabled="saving"
          @commit="savePorts"
        />
        <p class="text-base-content/50 text-xs">
          {{ mode === 'whitelist' ? $t('bypassPortsWhitelistHint') : $t('bypassPortsHint') }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// 进内核前放行的端口(对齐上游 v0.1.500):黑名单 / 白名单各存一份,只有 bypassPortsMode 选中的那份生效。
// 端口用标签输入,提交时整份写进档案;切换模式前先把还没提交的输入收进去,连续的保存排队按顺序写。
import type { OpenboxProfile } from '@/api/openbox'
import TagInput from '@/components/common/TagInput.vue'
import { showNotification } from '@/helper/notification'
import { ADDRESS_SEPARATOR, splitTags } from '@/helper/tagInput'
import { computed, ref, watch } from 'vue'

type Mode = 'blacklist' | 'whitelist'

const props = defineProps<{
  profile: OpenboxProfile
  patchProfile: (patch: Record<string, unknown>) => Promise<OpenboxProfile>
  embedded?: boolean
}>()

const MODES: { value: Mode; label: string }[] = [
  { value: 'blacklist', label: 'bypassPortsModeBlacklist' },
  { value: 'whitelist', label: 'bypassPortsModeWhitelist' },
]
const FIELD: Record<Mode, 'bypassPorts' | 'bypassPortsWhitelist'> = {
  blacklist: 'bypassPorts',
  whitelist: 'bypassPortsWhitelist',
}
// 「21114-21119, 2233」:单个端口或范围,逗号隔开(服务端是最终裁判)
const PORT_SPEC = /^\d{1,5}(-\d{1,5})?(\s*,\s*\d{1,5}(-\d{1,5})?)*$/

const modeOf = (p: OpenboxProfile): Mode => (p.bypassPortsMode === 'whitelist' ? 'whitelist' : 'blacklist')
const valuesOf = (p: OpenboxProfile): Record<Mode, string> => ({
  blacklist: p.bypassPorts || '',
  whitelist: p.bypassPortsWhitelist || '',
})

const mode = ref<Mode>(modeOf(props.profile))
const values = ref(valuesOf(props.profile))
const saving = ref(false)
const portsInput = ref<InstanceType<typeof TagInput> | null>(null)

const split = (text: string) => splitTags(text, ADDRESS_SEPARATOR)

watch(
  () => props.profile,
  (next, prev) => {
    // 本地改动还没落盘时不被旧档案覆盖:只有和上一份服务端值一致时才跟着变
    const before = valuesOf(prev)
    const after = valuesOf(next)
    for (const { value } of MODES) {
      if (split(values.value[value]).join(',') === split(before[value]).join(',')) values.value[value] = after[value]
    }
    mode.value = modeOf(next)
  },
)

// 标签数组 ⇄ 逗号分隔的字符串,输入框显示选中的那份
const current = computed<string[]>({
  get: () => split(values.value[mode.value]),
  set: (tags) => {
    values.value = { ...values.value, [mode.value]: tags.join(',') }
  },
})

const errorMessage = (err: unknown) => (err instanceof Error ? err.message : String(err))

// 连续提交排队,保证按顺序写
let queue: Promise<void> = Promise.resolve()

const switchMode = async (next: Mode) => {
  if (mode.value === next || saving.value) return
  ;(portsInput.value as { commit?: () => void } | null)?.commit?.()
  saving.value = true
  try {
    await queue
    await props.patchProfile({ bypassPortsMode: next })
    showNotification({ content: 'routingPolicySaved', type: 'alert-success' })
  } catch (err) {
    showNotification({ content: 'routingSaveFailed', params: { message: errorMessage(err) }, type: 'alert-error' })
  } finally {
    saving.value = false
  }
}

const savePorts = (tags: string[]) => {
  const text = tags.join(',')
  if (text && !PORT_SPEC.test(text)) {
    showNotification({ content: 'bypassPortsInvalid', type: 'alert-error' })
    return
  }
  const field = FIELD[mode.value]
  queue = queue.then(async () => {
    if (text === split(props.profile[field] || '').join(',')) return
    try {
      await props.patchProfile({ [field]: text })
      showNotification({ content: 'routingPolicySaved', type: 'alert-success' })
    } catch (err) {
      showNotification({ content: 'routingSaveFailed', params: { message: errorMessage(err) }, type: 'alert-error' })
    }
  })
}
</script>
