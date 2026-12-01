<template>
  <!-- 一次性输入辅助:粘贴旧的 blacklist 写法,精确对应的转成 rule 写法追加到文本框,其余列出来让用户手改。不是运行时转换。 -->
  <DialogWrapper
    v-model="open"
    :title="$t('dnsFakeIpFilterConvertTitle')"
    box-class="w-full max-w-xl"
  >
    <div class="app-card-gap flex flex-col text-sm">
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
          :placeholder="'+.example.com\nwww.example.org'"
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
          v-else
          class="text-base-content/50 text-xs"
        >{{ $t('dnsFakeIpFilterConvertNone') }}</p>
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
import DialogWrapper from '@/components/common/DialogWrapper.vue'
import { convertBlacklist } from '@/helper/fakeIpFilter'
import { computed, ref, watch } from 'vue'

const open = defineModel<boolean>({ required: true })
const emit = defineEmits<{ append: [lines: string[]] }>()

const source = ref('')
const result = computed(() => convertBlacklist(source.value))
const hasInput = computed(() => source.value.trim() !== '')

// 每次打开都从空白开始,免得上次粘贴的内容还留着
watch(open, (isOpen) => {
  if (isOpen) source.value = ''
})

const append = () => {
  emit('append', [...result.value.converted, ...result.value.wide.map((w) => w.rule)])
  open.value = false
}
</script>
