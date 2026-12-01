<template>
  <!-- 不进 FakeIP 的域名(mihomo fake-ip-filter,仅 Mihomo)。条目是 rule 模式写法,一行一条原样写进配置,存在档案 dns.fakeIpFilter。
       与「指定域名 DNS」是两件事:那张决定用哪个上游解析,这张决定发不发假 IP;与「域名过滤」也无关(那张是拦截)。 -->
  <div class="card bg-base-100 border-base-300/60 border">
    <div class="card-body gap-3 p-4 text-sm">
      <div class="flex flex-col gap-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-base font-semibold">{{ $t('dnsFakeIpFilterTitle') }}</h2>
          <span class="text-base-content/50 font-mono text-xs">fake-ip-filter</span>
          <input
            type="checkbox"
            class="toggle toggle-sm shrink-0"
            :aria-label="$t('dnsFakeIpFilterTitle')"
            :checked="enabled"
            :disabled="saving"
            @change="toggleMaster"
          >
          <span
            class="badge badge-sm"
            :class="badge.cls"
          >{{ $t(badge.key) }}</span>
        </div>
        <p class="text-base-content/60 text-xs leading-relaxed">{{ $t('dnsFakeIpFilterDescription') }}</p>

        <!-- Fake-IP-Filter-Mode:三种语义完全不同,见下面各选项的说明 -->
        <div class="flex flex-wrap items-center gap-2">
          <label
            class="text-base-content/70 text-xs"
            for="fake-ip-filter-mode"
          >{{ $t('dnsFakeIpFilterMode') }}</label>
          <select
            id="fake-ip-filter-mode"
            :value="mode"
            class="select select-sm w-auto min-w-32"
            :disabled="saving"
            @change="onModePick(($event.target as HTMLSelectElement).value)"
          >
            <option value="blacklist">{{ $t('dnsFakeIpFilterModeBlacklist') }}</option>
            <option value="whitelist">{{ $t('dnsFakeIpFilterModeWhitelist') }}</option>
            <option value="rule">{{ $t('dnsFakeIpFilterModeRule') }}</option>
          </select>
          <span class="text-base-content/50 text-xs">{{ $t(modeHintKey) }}</span>
        </div>
        <p class="text-base-content/60 text-xs leading-relaxed">
          {{ $t('dnsFakeIpFilterSummary', { count: effectiveCount, state: $t(working ? 'dnsFakeIpFilterStateActive' : 'dnsFakeIpFilterStateInactive'), mode: $t(modeLabelKey) }) }}
        </p>
      </div>

      <!-- 内核不是 Mihomo / FakeIP 没开时整块置灰,但仍可编辑,条目保留 -->
      <div
        class="flex flex-col gap-2"
        :class="!working && 'opacity-50'"
      >
        <p
          v-if="notMihomo"
          class="text-warning text-xs"
        >{{ $t('dnsFakeIpFilterNeedMihomo') }}</p>
        <p
          v-else-if="!fakeIpOn"
          class="text-warning text-xs"
        >{{ $t('dnsFakeIpFilterNeedFakeIp') }}</p>

        <div class="border-base-300/60 bg-base-200/40 flex h-48 overflow-hidden rounded-lg border">
          <div
            class="text-base-content/40 border-base-300/60 relative w-10 shrink-0 select-none overflow-hidden border-r"
            aria-hidden="true"
          >
            <pre
              class="absolute inset-x-0 top-0 px-2 py-2 text-right font-mono text-xs leading-5"
              :style="{ transform: `translateY(${-scrollTop}px)` }"
            >{{ lineNumbers }}</pre>
          </div>
          <textarea
            v-model="draft"
            class="min-w-0 flex-1 resize-none bg-transparent px-2 py-2 font-mono text-xs leading-5 whitespace-pre outline-none"
            wrap="off"
            spellcheck="false"
            autocomplete="off"
            :aria-label="$t('dnsFakeIpFilterTitle')"
            :placeholder="$t(placeholderKey)"
            @input="errors = []"
            @scroll="onScroll"
          />
        </div>

        <!-- 校验错误固定显示在文本框下面,精确到第几行,不用一闪而过的提示 -->
        <ul
          v-if="errors.length"
          class="text-error flex flex-col gap-0.5 text-xs"
          role="alert"
        >
          <li
            v-for="(line, i) in errors"
            :key="i"
            class="break-all"
          >{{ line }}</li>
        </ul>

        <p class="text-base-content/50 text-xs leading-relaxed">{{ $t(hintKey) }}</p>

        <div
          v-if="showSyntax"
          class="bg-base-200 flex flex-col gap-1 rounded-lg p-2 text-xs"
        >
          <pre class="font-mono leading-5">{{ syntaxExample }}</pre>
          <p class="text-base-content/60 leading-relaxed">{{ $t('dnsFakeIpFilterSyntaxNote') }}</p>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-1">
            <button
              type="button"
              class="btn btn-ghost btn-xs"
              :aria-expanded="showSyntax"
              @click="showSyntax = !showSyntax"
            >
              {{ $t('dnsFakeIpFilterSyntax') }}
            </button>
            <!-- 转换只对规则模式有效:集合模式的输入原样交给内核,没有可转的东西 -->
            <button
              v-if="mode === 'rule'"
              type="button"
              class="btn btn-ghost btn-xs"
              @click="showConvert = true"
            >
              {{ $t('dnsFakeIpFilterConvertButton') }}
            </button>
          </div>
          <div class="flex items-center gap-2">
            <span
              class="text-xs tabular-nums"
              :class="overLimit ? 'text-error' : 'text-base-content/50'"
            >{{ lineCount }} / {{ FAKE_IP_FILTER_MAX_LINES }}</span>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="saving || !dirty || overLimit"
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
      </div>
    </div>

    <DnsFakeIpFilterConvertDialog
      v-model="showConvert"
      @append="appendLines"
    />
  </div>
</template>

<script setup lang="ts">
import type { OpenboxProfile } from '@/api/openbox'
import { serviceStatus } from '@/composables/kernelService'
import {
  FAKE_IP_FILTER_MAX_LINES,
  countEffectiveEntries,
  extractLineErrors,
  linesToEntries,
} from '@/helper/fakeIpFilter'
import { showNotification } from '@/helper/notification'
import { computed, ref, watch } from 'vue'
import DnsFakeIpFilterConvertDialog from './DnsFakeIpFilterConvertDialog.vue'

const props = defineProps<{
  profile: OpenboxProfile
  patchProfile: (patch: Record<string, unknown>) => Promise<OpenboxProfile>
}>()

type Mode = 'blacklist' | 'whitelist' | 'rule'

const SYNTAX_EXAMPLE = [
  '# 注释 / comment',
  'DOMAIN,www.example.com,real-ip',
  'DOMAIN-SUFFIX,example.com,real-ip',
  'DOMAIN-KEYWORD,stun,real-ip',
  'DOMAIN-REGEX,^a{2,3}\\.example$,real-ip',
  'RULE-SET,my-list,real-ip',
].join('\n')

// 黑名单 / 白名单模式:一行一个域名写法,直接照抄 OpenClash 的名单,不用转换
const DOMAIN_LIST_EXAMPLE = [
  '# 一行一个,可直接粘 OpenClash 的 fake-ip-filter 名单',
  '+.lan',
  '+.local',
  'time.*.com',
  '*.xboxlive.com',
  'example.com',
].join('\n')

const saved = computed(() => props.profile.dns?.fakeIpFilter?.entries ?? [])
// 总开关:与指定域名 DNS 一致,档案里没有这个键算关闭
const enabled = computed(() => props.profile.dns?.fakeIpFilter?.enabled === true)
// 模式:老档案没有这个字段时按 rule(里面存的本来就是 rule 写法),新建档案由下面的 ref 给默认 blacklist
const savedMode = computed<Mode>(() => {
  const m = props.profile.dns?.fakeIpFilter?.mode
  return m === 'blacklist' || m === 'whitelist' ? m : 'rule'
})
const mode = ref<Mode>(savedMode.value)
// 下拉框切换会立即落盘,所以这里直接跟随档案即可
watch(savedMode, (m) => {
  mode.value = m
})
const syntaxExample = computed(() => (mode.value === 'rule' ? SYNTAX_EXAMPLE : DOMAIN_LIST_EXAMPLE))
const hintKey = computed(
  () => (mode.value === 'rule' ? 'dnsFakeIpFilterHint' : `dnsFakeIpFilterHint_${mode.value}`),
)
// 占位符要跟当前模式一致:黑名单/白名单是一行一个域名,规则模式才是三段式。
const placeholderKey = computed(
  () => (mode.value === 'rule' ? 'dnsFakeIpFilterPlaceholder' : 'dnsFakeIpFilterPlaceholderList'),
)
const modeLabelKey = computed(() => `dnsFakeIpFilterMode${{ blacklist: 'Blacklist', whitelist: 'Whitelist', rule: 'Rule' }[mode.value]}`)
const modeHintKey = computed(
  () => `dnsFakeIpFilterModeHint_${mode.value}`,
)
const fakeIpOn = computed(() => props.profile.dns?.fakeIpForProxy === true)
// 内核能力:只有 Mihomo 渲染这份条目;读不到服务状态时先不当成 sing-box,免得一进页面就闪一下灰
const notMihomo = computed(() => serviceStatus.value?.core?.kernel === 'sing-box')
// 真正会写进配置:开关开着、FakeIP 开着、内核是 Mihomo
const working = computed(() => enabled.value && fakeIpOn.value && !notMihomo.value)

const draft = ref('')
const errors = ref<string[]>([])
const saving = ref(false)
const showSyntax = ref(false)
const showConvert = ref(false)
const scrollTop = ref(0)

const dirty = computed(() => linesToEntries(draft.value).join('\n') !== saved.value.join('\n'))
// 没改动时跟着档案走(别处保存、重新加载);改到一半不覆盖用户正在写的内容
watch(
  saved,
  (entries) => {
    if (!dirty.value) draft.value = entries.join('\n')
  },
  { immediate: true },
)

const effectiveCount = computed(() => countEffectiveEntries(saved.value))
const lineCount = computed(() => linesToEntries(draft.value).length)
const overLimit = computed(() => lineCount.value > FAKE_IP_FILTER_MAX_LINES)
const lineNumbers = computed(() => {
  const n = Math.max(draft.value.split('\n').length, 1)
  return Array.from({ length: n }, (_, i) => i + 1).join('\n')
})
const onScroll = (event: Event) => {
  scrollTop.value = (event.target as HTMLTextAreaElement).scrollTop
}

// 生效状态徽标,优先级:仅 Mihomo > 开关关 > FakeIP 没开 > 待重启 > 未运行 > 无条目 > 已启用
const badge = computed<{ key: string; cls: string }>(() => {
  if (notMihomo.value) return { key: 'dnsFakeIpFilterBadgeMihomoOnly', cls: 'badge-warning' }
  if (!enabled.value) return { key: 'dfDisabled', cls: '' }
  if (!fakeIpOn.value) return { key: 'dnsFakeIpFilterBadgeNeedFakeIp', cls: '' }
  const st = serviceStatus.value
  const pending = st?.pendingRestart
  const pendingThis =
    !!pending?.pending &&
    (pending.details?.length ? pending.details.includes('dns_fakeip') : (pending.reasons ?? []).includes('dns'))
  if (st?.core?.running && pendingThis) return { key: 'dnsDomainUpstreamBadgePendingRestart', cls: 'badge-warning' }
  if (st && !st.core?.running) return { key: 'dnsDomainUpstreamBadgeStopped', cls: '' }
  if (!effectiveCount.value) return { key: 'dnsFakeIpFilterBadgeNoEntries', cls: '' }
  return { key: 'dnsFakeIpFilterBadgeEnabled', cls: 'badge-success' }
})

// quiet=true:不弹「已保存」提示。
// 只改模式、而名单没变的情况不该当成「内容已保存」来报，
// 更不该在一个字都没填的时候报。
const persist = async (
  nextEnabled: boolean,
  entries: string[],
  nextMode = mode.value,
  quiet = false,
) => {
  saving.value = true
  errors.value = []
  try {
    await props.patchProfile({ dns: { fakeIpFilter: { enabled: nextEnabled, mode: nextMode, entries } } })
    if (!quiet) {
      const st = serviceStatus.value
      const restartNeeded = !!st?.core?.running && badge.value.key === 'dnsDomainUpstreamBadgePendingRestart'
      showNotification({
        content: restartNeeded ? 'dnsFakeIpFilterSavedRestart' : 'dnsFakeIpFilterSaved',
        type: restartNeeded ? 'alert-warning' : 'alert-success',
      })
    }
    return true
  } catch (err) {
    errors.value = extractLineErrors(err instanceof Error ? err.message : String(err))
    return false
  } finally {
    saving.value = false
  }
}

// 开关只改开关,条目用已保存的那份,不把没保存的草稿一起提交
const toggleMaster = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const next = input.checked
  if (!(await persist(next, saved.value))) input.checked = !next
}

const save = async () => {
  if (saving.value || overLimit.value) return
  const entries = linesToEntries(draft.value)
  if (await persist(enabled.value, entries)) draft.value = entries.join('\n')
}

// 切换模式要立刻落盘:模式与条目语法强相关,只改下拉框不保存会留下
// 「选了黑名单、存的却是规则条目」的错配,下次渲染直接报错。
// 用事件里的值、不用 v-model:这样「本地先切 → 落盘 → 失败回滚」是一条清晰的路径。
const onModePick = async (raw: string) => {
  const next: Mode = raw === 'whitelist' || raw === 'rule' ? raw : 'blacklist'
  if (saving.value || next === savedMode.value) {
    mode.value = savedMode.value
    return
  }
  const prev = mode.value
  mode.value = next
  if (!(await persist(enabled.value, saved.value, next, true))) {
    // 落盘失败(最常见:换到规则模式但条目还是名单写法)→ 回滚下拉框,
    // 并把原因说清楚。否则用户会以为「切了但数据没变」,其实是没保存成功。
    mode.value = prev
    if (next === 'rule') {
      showNotification({ content: 'dnsFakeIpFilterModeNeedConvert', type: 'alert-warning' })
    } else if (prev === 'rule') {
      showNotification({ content: 'dnsFakeIpFilterModeNeedBack', type: 'alert-warning' })
    }
  }
}

// 转换弹窗追加的行:接在文本框末尾,另起一行
const appendLines = (lines: string[]) => {
  if (!lines.length) return
  const base = draft.value.replace(/\s+$/, '')
  draft.value = (base ? `${base}\n` : '') + lines.join('\n')
  errors.value = []
}
</script>
