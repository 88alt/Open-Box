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
        <!-- 标签与下拉一行；模式说明**固定另起一行**。
             说明文字长短随模式变化，放在同一行会时而行内、时而折行，看起来在跳动。 -->
        <div class="flex flex-col gap-1">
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
          </div>
          <!-- 三种模式的说明叠在同一格里,只显示当前的:占的高度永远是三段里最高的那段,
               切模式时卡片不会上下伸缩(任何宽度下都成立,不靠写死行数)。 -->
          <div class="grid">
            <p
              v-for="m in MODES"
              :key="m"
              class="text-base-content/50 col-start-1 row-start-1 text-xs leading-relaxed"
              :class="m !== mode && 'invisible'"
              :aria-hidden="m !== mode"
            >{{ $t(`dnsFakeIpFilterModeHint_${m}`) }}</p>
          </div>
        </div>
        <!-- 全选 / 反选 / 清空选择:按「行」选(点行号也能单行切换),三种模式通用。
             按钮样式、间距与节点端口弹窗(BulkPick)一致:btn btn-ghost btn-xs + app-inline-gap。 -->
        <div class="app-inline-gap flex flex-wrap items-center gap-y-1">
          <button
            type="button"
            class="btn btn-ghost btn-xs"
            :disabled="!selectableLines.length"
            @click="selectAllLines"
          >
            {{ $t('groupSelectAll') }}
          </button>
          <button
            type="button"
            class="btn btn-ghost btn-xs"
            :disabled="!selectableLines.length"
            @click="invertLines"
          >
            {{ $t('groupInvert') }}
          </button>
          <button
            type="button"
            class="btn btn-ghost btn-xs"
            :disabled="!selectedLines.size"
            @click="clearLines"
          >
            {{ $t('groupSelectNone') }}
          </button>
          <p class="text-base-content/60 text-xs leading-relaxed">
            {{ $t('dnsFakeIpFilterSummary', { count: effectiveCount, state: $t(working ? 'dnsFakeIpFilterStateActive' : 'dnsFakeIpFilterStateInactive'), mode: $t(modeLabelKey) }) }}
          </p>
          <!-- 选中了行才出现:选中本身没有用处,要能一键删掉 -->
          <button
            v-if="selectedLines.size"
            type="button"
            class="btn btn-ghost btn-xs hover:text-error ml-auto"
            :disabled="saving"
            @click="deleteSelectedLines"
          >
            {{ $t('dnsFakeIpFilterDeleteSelected', { count: selectedLines.size }) }}
          </button>
        </div>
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
          >
            <!-- 行号也高亮:光标行号对不上文本,看不出来哪一行错。点行号切换该行的选中状态。 -->
            <div
              class="absolute inset-x-0 top-0 px-2 py-2 text-right font-mono text-xs leading-5"
              :style="{ transform: `translateY(${-scrollTop}px)` }"
            >
              <div
                v-for="n in lineCountTotal"
                :key="n"
                class="cursor-pointer"
                :class="[(badLineSet.has(n) || selectedLines.has(n)) && 'rounded-sm', wideSet.has(n) && 'text-info font-medium', selectedLines.has(n) && 'text-base-content']"
                :style="lineBgStyle(n)"
                @click="toggleLine(n)"
              >{{ n }}</div>
            </div>
          </div>
          <div class="relative h-full min-w-0 flex-1">
            <!-- 错误行高亮层:绝对定位、不接受鼠标,只画底色。
                 行高必须与 textarea 完全一致(text-xs + leading-5 = 20px),否则底色会错位。 -->
            <!-- 外层只负责裁剪(固定不动),内层随滚动平移。
                 不能把裁剪和平移放在同一个元素上:裁剪框会跟着上移,滚过第一屏后下面的行就整行没有底色。 -->
            <div
              v-if="badLines.length || selectedLines.size"
              class="pointer-events-none absolute inset-0 overflow-hidden"
              aria-hidden="true"
            >
              <div
                class="px-2 py-2 font-mono text-xs leading-5"
                :style="{ transform: `translateY(${-scrollTop}px)` }"
              >
                <div
                  v-for="n in lineCountTotal"
                  :key="n"
                  :style="lineBgStyle(n)"
                >&nbsp;</div>
              </div>
            </div>
            <textarea
              v-model="draft"
              class="relative h-full w-full min-w-0 resize-none bg-transparent px-2 py-2 font-mono text-xs leading-5 whitespace-pre outline-none"
              wrap="off"
              spellcheck="false"
              autocomplete="off"
              :aria-label="$t('dnsFakeIpFilterTitle')"
              :placeholder="$t(placeholderKey)"
              @input="errors = []"
              @scroll="onScroll"
            />
          </div>
        </div>

        <!-- 逐行实时校验:输入时就标出哪一行错、错在哪,不用点保存才报。
             后端返回的报错(errors)一并显示在后面。 -->
        <ul
          v-if="lineErrors.length || errors.length"
          class="text-error flex flex-col gap-0.5 text-xs"
          role="alert"
        >
          <li
            v-for="e in lineErrors"
            :key="`l-${e.line}`"
            class="break-all"
          >
            第 {{ e.line }} 行：{{ e.message }}
          </li>
          <li
            v-for="(line, i) in errors"
            :key="`s-${i}`"
            class="break-all"
          >{{ line }}</li>
        </ul>

        <div class="grid">
          <p
            v-for="m in MODES"
            :key="m"
            class="text-base-content/50 col-start-1 row-start-1 text-xs leading-relaxed"
            :class="m !== mode && 'invisible'"
            :aria-hidden="m !== mode"
          >{{ $t(m === 'rule' ? 'dnsFakeIpFilterHint' : `dnsFakeIpFilterHint_${m}`) }}</p>
        </div>
        <!-- 宽规则图例:只在规则模式且确实有这类行时可见。
             其余情况仍占着这一行(invisible),否则切模式、或输入时出现/消失这类行,卡片高度都会跳。 -->
        <p
          class="text-xs leading-relaxed"
          :class="wideSet.size ? 'text-info' : 'invisible'"
          :aria-hidden="!wideSet.size"
        >
          {{ $t('dnsFakeIpFilterWideLegend') }}
        </p>

        <div
          v-if="showSyntax"
          class="bg-base-200 flex flex-col gap-1 rounded-lg p-2 text-xs"
        >
          <pre class="font-mono leading-5">{{ syntaxExample }}</pre>
          <!-- 说明跟模式走:规则模式讲「类型,值,动作」,名单模式讲域名写法;叠放取最高,切模式不跳高度 -->
          <div class="grid">
            <p
              v-for="k in SYNTAX_NOTE_KEYS"
              :key="k"
              class="text-base-content/60 col-start-1 row-start-1 leading-relaxed"
              :class="k !== syntaxNoteKey && 'invisible'"
              :aria-hidden="k !== syntaxNoteKey"
            >{{ $t(k) }}</p>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-1">
            <button
              type="button"
              class="badge badge-sm cursor-pointer transition hover:brightness-95"
              :aria-expanded="showSyntax"
              @click="showSyntax = !showSyntax"
            >
              {{ $t('dnsFakeIpFilterSyntax') }}
            </button>
            <!-- 转换只对规则模式有效:集合模式的输入原样交给内核,没有可转的东西 -->
            <button
              v-if="mode === 'rule'"
              type="button"
              class="badge badge-sm cursor-pointer transition hover:brightness-95"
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
              :disabled="saving || !dirty || overLimit || hasLineErrors"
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
  checkFakeIpFilterLines,
  countEffectiveEntries,
  dedupeLines,
  extractLineErrors,
  linesToEntries,
  wideLineSet,
} from '@/helper/fakeIpFilter'
import { showNotification } from '@/helper/notification'
import { DARK_THEME, theme } from '@/store/settings'
import { computed, ref, watch } from 'vue'
import DnsFakeIpFilterConvertDialog from './DnsFakeIpFilterConvertDialog.vue'

const props = defineProps<{
  profile: OpenboxProfile
  patchProfile: (patch: Record<string, unknown>) => Promise<OpenboxProfile>
}>()

type Mode = 'blacklist' | 'whitelist' | 'rule'
const MODES: Mode[] = ['blacklist', 'whitelist', 'rule']
const SYNTAX_NOTE_KEYS = ['dnsFakeIpFilterSyntaxNote', 'dnsFakeIpFilterSyntaxNoteList']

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

// 总开关:与指定域名 DNS 一致,档案里没有这个键算关闭
const enabled = computed(() => props.profile.dns?.fakeIpFilter?.enabled === true)
// 模式:老档案没有这个字段时按 rule(里面存的本来就是 rule 写法),新建档案由下面的 ref 给默认 blacklist
const savedMode = computed<Mode>(() => {
  const m = props.profile.dns?.fakeIpFilter?.mode
  return m === 'blacklist' || m === 'whitelist' ? m : 'rule'
})
// 三种模式各存各的名单(档案 dns.fakeIpFilter.entriesByMode)。
// 语法互不通用:集合模式是一行一个域名,规则模式是「类型,值,动作」,
// 共用一份会让切模式时整片报错(180 行域名丢进规则模式就是 180 条错误)。
type ModeMap = Record<Mode, string[]>
const byMode = computed<ModeMap>(() => {
  const f = props.profile.dns?.fakeIpFilter
  const src = (f?.entriesByMode ?? {}) as Partial<ModeMap>
  const legacy = f?.entries ?? []
  // 老档案只有一份 entries,它属于档案当时的 mode。
  // 注意用「非空才取」而不是 `??`:默认值给的是三格空数组 []，
  // `??` 只在 null/undefined 时回落，空数组会把老档案的内容整个挡掉。
  const pick = (m: Mode) => {
    const own = src[m]
    if (Array.isArray(own) && own.length > 0) return own
    if (savedMode.value === m && legacy.length > 0) return legacy
    return own ?? []
  }
  return {
    blacklist: pick('blacklist'),
    whitelist: pick('whitelist'),
    rule: pick('rule'),
  }
})
// 当前模式自己那份(已保存的)
const saved = computed(() => byMode.value[mode.value] ?? [])
const mode = ref<Mode>(savedMode.value)
// 下拉框切换会立即落盘,所以这里直接跟随档案即可
watch(savedMode, (m) => {
  mode.value = m
})
const syntaxExample = computed(() => (mode.value === 'rule' ? SYNTAX_EXAMPLE : DOMAIN_LIST_EXAMPLE))
// 语法速查里的说明:规则模式一份,黑/白名单共用一份
const syntaxNoteKey = computed(() => SYNTAX_NOTE_KEYS[mode.value === 'rule' ? 0 : 1])
// 占位符要跟当前模式一致:黑名单/白名单是一行一个域名,规则模式才是三段式。
const placeholderKey = computed(
  () => (mode.value === 'rule' ? 'dnsFakeIpFilterPlaceholder' : 'dnsFakeIpFilterPlaceholderList'),
)
const modeLabelKey = computed(() => `dnsFakeIpFilterMode${{ blacklist: 'Blacklist', whitelist: 'Whitelist', rule: 'Rule' }[mode.value]}`)
const fakeIpOn = computed(() => props.profile.dns?.fakeIpForProxy === true)
// 内核能力:只有 Mihomo 渲染这份条目;读不到服务状态时先不当成 sing-box,免得一进页面就闪一下灰
const notMihomo = computed(() => serviceStatus.value?.core?.kernel === 'sing-box')
// 真正会写进配置:开关开着、FakeIP 开着、内核是 Mihomo
const working = computed(() => enabled.value && fakeIpOn.value && !notMihomo.value)

// 换行符常量:直接写 '\n' 在模板字符串里很容被误写成真实换行
const NL = String.fromCharCode(10)
// 三种模式各自一份草稿:切模式时看到的是那个模式自己的内容,互不干扰。
const drafts = ref<ModeMap>({ blacklist: '', whitelist: '', rule: '' })
const draft = computed({
  get: () => drafts.value[mode.value] ?? '',
  set: (v: string) => {
    drafts.value = { ...drafts.value, [mode.value]: v }
  },
})
const errors = ref<string[]>([])
const saving = ref(false)
const showSyntax = ref(false)
const showConvert = ref(false)
const scrollTop = ref(0)

const dirty = computed(() => linesToEntries(draft.value).join(NL) !== saved.value.join(NL))
// 每个模式第一次显示时用档案填一次;之后只有该模式没改动时才跟随档案,
// 避免覆盖用户正在写的内容。
// (旧写法用 `if (!dirty) 回填`,首次 draft 为空、saved 有数据时 dirty 已是 true,
//  于是永远不填——那就是「保存成功、刷新后却看不到内容」的原因。)
const hydrated = ref<Record<Mode, boolean>>({ blacklist: false, whitelist: false, rule: false })
watch(
  [saved, mode],
  ([entries, m]) => {
    if (!hydrated.value[m]) {
      drafts.value = { ...drafts.value, [m]: entries.join(NL) }
      hydrated.value = { ...hydrated.value, [m]: true }
      return
    }
    if (!dirty.value) drafts.value = { ...drafts.value, [m]: entries.join(NL) }
  },
  { immediate: true },
)

const effectiveCount = computed(() => countEffectiveEntries(saved.value))
const lineCount = computed(() => linesToEntries(draft.value).length)
const overLimit = computed(() => lineCount.value > FAKE_IP_FILTER_MAX_LINES)

// 逐行校验:输入时就能看到哪一行有问题,不用点保存才报。
// 与后端 internal/fakeipfilter 同口径(见 helper 里 checkFakeIpFilterLines 的注释)。
const lineErrors = computed(() => checkFakeIpFilterLines(draft.value, mode.value))
const hasLineErrors = computed(() => lineErrors.value.length > 0)
// 错误行的底色:与上游 --app-interactive-hover 一致(亮框框那边也是这两个色值),改主题色时要一起改。
const errorLineBg = computed(() => (theme.value === DARK_THEME ? '#264b3d' : '#f1ead6'))
// 有问题的行号集合,给高亮层与行号柱用
const badLines = computed(() => lineErrors.value.map((e) => e.line))
const badLineSet = computed(() => new Set(badLines.value))
// 「范围略宽」的行(DOMAIN-WILDCARD 含 *):在行号上标成 info 色。
// 注意只标颜色、不动位置:rule 自上而下先命中先生效,顺序不能改。
// textarea 是纯文本,没法给单行文字上色,所以标在行号上。
const wideSet = computed(() => wideLineSet(draft.value, mode.value))
// 总行数(含最后一个空行),高亮层要按这个数量画行
const lineCountTotal = computed(() => Math.max(draft.value.split(String.fromCharCode(10)).length, 1))

// ---- 按行选择(全选 / 反选 / 清空选择)----
// 选中的是行号集合。只有非空行可选(空行没有内容,选了也没意义)。
// 文本一变行号就会错位,所以草稿或模式变化时清空选择。
const selectedLines = ref<Set<number>>(new Set())
const selectableLines = computed(() => {
  const out: number[] = []
  draft.value.split(/\r?\n/).forEach((raw, i) => {
    if (raw.trim() !== '') out.push(i + 1)
  })
  return out
})
const selectAllLines = () => {
  selectedLines.value = new Set(selectableLines.value)
}
const invertLines = () => {
  selectedLines.value = new Set(selectableLines.value.filter((n) => !selectedLines.value.has(n)))
}
const clearLines = () => {
  selectedLines.value = new Set()
}
const toggleLine = (n: number) => {
  if (!selectableLines.value.includes(n)) return
  const next = new Set(selectedLines.value)
  if (next.has(n)) next.delete(n)
  else next.add(n)
  selectedLines.value = next
}
const deleteSelectedLines = () => {
  if (!selectedLines.value.size) return
  const kept = draft.value.split(/\r?\n/).filter((_, i) => !selectedLines.value.has(i + 1))
  draft.value = kept.join(NL)
}
watch([draft, mode], clearLines)
// 选中行的底色取主题主色的淡色,跟随深浅主题;错误行底色优先(错误比选中更需要被看到)
const SELECTED_LINE_BG = 'color-mix(in oklab, var(--color-primary) 18%, transparent)'
const lineBgStyle = (n: number) => {
  if (badLineSet.value.has(n)) return { background: errorLineBg.value }
  if (selectedLines.value.has(n)) return { background: SELECTED_LINE_BG }
  return undefined
}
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
  removed = 0,
) => {
  saving.value = true
  errors.value = []
  try {
    // 只写当前模式那一格,另两格原样带上(后端是深合并,但数组是整体替换,
    // 少带一格就会把那格清空)。
    await props.patchProfile({
      dns: {
        fakeIpFilter: {
          enabled: nextEnabled,
          mode: nextMode,
          entriesByMode: { ...byMode.value, [nextMode]: entries },
          // 旧字段必须显式清空:后端是深合并,不清就一直留着老名单,
          // 而校验优先看 entriesByMode、渲染也可能读到旧值,两边打架。
          entries: [],
        },
      },
    })
    if (!quiet) {
      const st = serviceStatus.value
      const restartNeeded = !!st?.core?.running && badge.value.key === 'dnsDomainUpstreamBadgePendingRestart'
      // 保存时去掉了重复行:并进同一条提示里说,不再另弹一条(一次保存两条通知很吵)。
      // 键名写成完整字符串、不拼接,全文搜索才找得到
      const content =
        removed > 0
          ? restartNeeded ? 'dnsFakeIpFilterSavedDedupedRestart' : 'dnsFakeIpFilterSavedDeduped'
          : restartNeeded ? 'dnsFakeIpFilterSavedRestart' : 'dnsFakeIpFilterSaved'
      showNotification({
        content,
        params: { count: String(removed) },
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
  // 保存前也去重:用户手动粘贴时同样会带进重复行(三个模式都一样)。
  // 保留第一次出现的位置,删掉后面的重复行,顺序不变。
  const { lines: deduped, removed } = dedupeLines(draft.value)
  const entries = linesToEntries(deduped.join(NL))
  if (await persist(enabled.value, entries, mode.value, false, removed)) {
    draft.value = entries.join(NL)
  }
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
  // 切模式只改 mode,不动任何名单:各模式的名单各自独立存在档案里。
  // 这里显式传 byMode(档案值),不能用 saved(它跟随 mode,切换后指向新模式)。
  mode.value = next
  if (!(await persist(enabled.value, byMode.value[next], next, true))) {
    // 落盘失败→回滚下拉框,并把原因说清楚。
    mode.value = prev
    if (next === 'rule') {
      showNotification({ content: 'dnsFakeIpFilterModeNeedConvert', type: 'alert-warning' })
    } else if (prev === 'rule') {
      showNotification({ content: 'dnsFakeIpFilterModeNeedBack', type: 'alert-warning' })
    }
  }
}

// 转换弹窗追加的行:接在文本框末尾,然后整体去重。
// 必须去重:重复点「从 blacklist 写法转换」会把同一份名单再追加一遍
// (140 → 280),而这些重复行永远匹配不到,只是把行数撑大一倍。
const appendLines = (incoming: string[]) => {
  if (!incoming.length) return
  const base = draft.value.replace(/\s+$/, '')
  const merged = (base ? `${base}${NL}` : '') + incoming.join(NL)
  const { lines: deduped, removed } = dedupeLines(merged)
  draft.value = deduped.join(NL)
  errors.value = []
  if (removed > 0) {
    showNotification({ content: 'dnsFakeIpFilterAppendDeduped', params: { count: String(removed) }, type: 'alert-info' })
  }
}
</script>
