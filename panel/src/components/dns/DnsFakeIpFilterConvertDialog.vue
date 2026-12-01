<template>
  <!-- 一次性输入辅助:粘贴旧的 blacklist 写法,精确对应的转成 rule 写法追加到文本框,其余列出来让用户手改。不是运行时转换。 -->
  <DialogWrapper
    v-model="open"
    :title="$t('dnsFakeIpFilterConvertTitle')"
    box-class="w-full max-w-xl"
  >
    <div class="app-card-gap flex flex-col text-sm">
      <!-- 从链接直接拉:与「目标分流 · 添加站点集」的规则集链接同一个输入框与解析,
           .mrs / .list / gh-proxy 中转链接都能读(后端 rulesets/preview 负责解码)。 -->
      <div class="flex flex-col gap-1">
        <label
          class="text-xs font-medium"
          for="fake-ip-filter-convert-url"
        >{{ $t('dnsFakeIpFilterConvertFromUrl') }}</label>
        <div class="flex items-center gap-1.5">
          <input
            id="fake-ip-filter-convert-url"
            v-model="url"
            type="url"
            class="input input-sm min-w-0 flex-1 font-mono text-xs"
            :placeholder="$t('dnsFakeIpFilterConvertUrlPlaceholder')"
            spellcheck="false"
            autocomplete="off"
          >
          <span
            v-if="urlState === 'loading'"
            class="loading loading-spinner loading-xs shrink-0"
          />
          <span
            v-else-if="urlState === 'failed'"
            class="text-error shrink-0 text-xs"
            v-tip="$t('ruleUrlFetchFailed')"
          >{{ $t('ruleUrlFetchFailedShort') }}</span>
          <button
            v-else-if="urlCount !== null"
            type="button"
            class="btn btn-ghost btn-xs shrink-0"
            @click="showEntries = true"
          >
            {{ $t('geoEntriesLink') }}({{ urlCount.toLocaleString() }})
          </button>
          <button
            type="button"
            class="btn btn-sm shrink-0"
            :disabled="!isUrl(url) || urlState === 'loading' || fetching"
            @click="fetchAndConvert"
          >
            <span
              v-if="fetching"
              class="loading loading-spinner loading-xs"
            />
            {{ $t('dnsFakeIpFilterConvertFetch') }}
          </button>
        </div>
        <p class="text-base-content/50 text-xs">{{ $t('dnsFakeIpFilterConvertUrlHint') }}</p>
      </div>

      <div class="flex flex-col gap-1">
        <label
          class="text-xs font-medium"
          for="fake-ip-filter-convert-input"
        >{{ $t('dnsFakeIpFilterConvertInput') }}</label>
        <textarea
          id="fake-ip-filter-convert-input"
          v-model="source"
          class="textarea textarea-sm h-32 w-full font-mono text-xs leading-5"
          wrap="off"
          spellcheck="false"
          autocomplete="off"
          :placeholder="'+.example.com\nwww.example.org\nDOMAIN-SUFFIX,example.net,real-ip'"
        />
        <p class="text-base-content/50 text-xs">{{ $t('dnsFakeIpFilterConvertHint') }}</p>
      </div>

      <div
        v-if="hasInput"
        class="flex flex-col gap-1"
      >
        <div class="text-xs font-medium">
          {{ $t('dnsFakeIpFilterConvertDone', { count: result.converted.length }) }}
        </div>
        <pre
          v-if="result.converted.length"
          class="bg-base-200 max-h-32 overflow-auto rounded-lg p-2 font-mono text-xs leading-5"
        >{{ result.converted.join('\n') }}</pre>
        <p
          v-if="result.passthrough.length"
          class="text-base-content/50 text-xs"
        >
          {{ $t('dnsFakeIpFilterConvertFromRule', { count: result.passthrough.length }) }}
        </p>
        <p
          v-else-if="!result.converted.length"
          class="text-base-content/50 text-xs"
        >{{ $t('dnsFakeIpFilterConvertNone') }}</p>
      </div>

      <div
        v-if="result.inverse.length"
        class="flex flex-col gap-1"
      >
        <div class="text-warning text-xs font-medium">
          {{ $t('dnsFakeIpFilterConvertInverse', { count: result.inverse.length }) }}
        </div>
        <p class="text-base-content/50 text-xs">
          {{ $t('dnsFakeIpFilterConvertInverseHint') }}
        </p>
        <ul class="bg-base-200 max-h-32 divide-base-content/10 divide-y overflow-auto rounded-lg text-xs">
          <li
            v-for="item in result.inverse"
            :key="`inv-${item.line}-${item.text}`"
            class="px-2 py-1.5 font-mono break-all"
          >
            {{ item.rule }}
          </li>
        </ul>
      </div>

      <div
        v-if="result.wide.length"
        class="flex flex-col gap-1"
      >
        <div class="text-info text-xs font-medium">
          {{ $t('dnsFakeIpFilterConvertWide', { count: result.wide.length }) }}
        </div>
        <p class="text-base-content/50 text-xs">
          {{ $t('dnsFakeIpFilterConvertWideHint') }}
        </p>
        <pre
          class="bg-base-200 max-h-40 overflow-auto rounded-lg p-2 font-mono text-xs leading-5"
        >{{ result.wide.map((w) => `${w.text}  →  ${w.rule}`).join('\n') }}</pre>
      </div>

      <div
        v-if="result.manual.length"
        class="flex flex-col gap-1"
      >
        <div class="text-warning text-xs font-medium">
          {{ $t('dnsFakeIpFilterConvertManual', { count: result.manual.length }) }}
        </div>
        <ul class="bg-base-200 max-h-40 divide-base-content/10 divide-y overflow-auto rounded-lg text-xs">
          <li
            v-for="item in result.manual"
            :key="`${item.line}-${item.text}`"
            class="flex flex-col gap-0.5 px-2 py-1.5"
          >
            <span class="font-mono break-all">{{ item.text }}</span>
            <span class="text-base-content/60">{{ $t(`dnsFakeIpFilterConvertReason_${item.reason}`) }}</span>
          </li>
        </ul>
      </div>
    </div>
    <template #footer>
      <div class="flex gap-2">
        <button
          type="button"
          class="btn btn-sm"
          @click="open = false"
        >
          {{ $t('cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="!result.converted.length && !result.wide.length"
          @click="append"
        >
          {{ $t('dnsFakeIpFilterConvertAppend') }}
        </button>
      </div>
    </template>
  </DialogWrapper>
</template>

<script setup lang="ts">
import { importRuleList } from '@/api/openbox'
import DialogWrapper from '@/components/common/DialogWrapper.vue'
import GeoEntriesDialog from '@/components/routing/GeoEntriesDialog.vue'
import { convertBlacklist, convertRuleListEntries } from '@/helper/fakeIpFilter'
import { showNotification } from '@/helper/notification'
import { computed, ref, watch } from 'vue'

const open = defineModel<boolean>({ required: true })
const emit = defineEmits<{ append: [lines: string[]] }>()

const source = ref('')
const result = computed(() => convertBlacklist(source.value))
const hasInput = computed(() => source.value.trim() !== '')

// ---- 从链接拉取并转换 ----
// 与「目标分流 · 添加站点集」的规则集链接同一个后端接口(rulesets/preview / import),
// 由它负责解码——.mrs / .list / gh-proxy 中转链接都能读。
const url = ref('')
const urlCount = ref<number | null>(null)
const urlState = ref<'idle' | 'loading' | 'failed'>('idle')
const showEntries = ref(false)
const fetching = ref(false)

const isUrl = (v: string) => /^https?:\/\/[^\s]+$/i.test(v.trim())

// 边打边查条数(等停手 600ms),与 RuleUrlValue 同款
let urlTimer: ReturnType<typeof setTimeout> | undefined
watch(url, (v) => {
  clearTimeout(urlTimer)
  const u = v.trim()
  if (!isUrl(u)) {
    urlCount.value = null
    urlState.value = 'idle'
    return
  }
  urlState.value = 'loading'
  urlCount.value = null
  urlTimer = setTimeout(async () => {
    try {
      const res = await importRuleList(u)
      if (url.value.trim() !== u) return
      urlCount.value = res.total
      urlState.value = 'idle'
    } catch {
      if (url.value.trim() !== u) return
      urlCount.value = null
      urlState.value = 'failed'
    }
  }, 600)
})

// 拉整份名单并逐条转成 rule 写法,结果写进上面的文本框,后面走同一套转换流程
const fetchAndConvert = async () => {
  const u = url.value.trim()
  if (!isUrl(u) || fetching.value) return
  fetching.value = true
  try {
    const res = await importRuleList(u)
    const lines = convertRuleListEntries(res.entries || [])
    if (!lines.length) {
      showNotification({ content: 'dnsFakeIpFilterConvertUrlEmpty', type: 'alert-warning' })
      return
    }
    // 已有内容就接在后面,不覆盖用户手写的东西
    source.value = source.value.trim() ? source.value.replace(/\s+$/, '') + '\n' + lines.join('\n') : lines.join('\n')
    showNotification({ content: 'dnsFakeIpFilterConvertUrlDone', params: { count: String(lines.length) }, type: 'alert-success' })
  } catch (e) {
    showNotification({
      content: 'dnsFakeIpFilterConvertUrlFailed',
      params: { message: e instanceof Error ? e.message : String(e) },
      type: 'alert-error',
    })
  } finally {
    fetching.value = false
  }
}

// 每次打开都从空白开始,免得上次粘贴的内容还留着
watch(open, (isOpen) => {
  if (isOpen) {
    source.value = ''
    url.value = ''
    urlCount.value = null
    urlState.value = 'idle'
  }
})

const append = () => {
  emit('append', [...result.value.converted, ...result.value.wide.map((w) => w.rule)])
  open.value = false
}
</script>
