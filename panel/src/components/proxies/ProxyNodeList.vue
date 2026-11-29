<template>
  <!-- 节点列表(对齐上游 v0.1.500 的 ProxyNodeList):成员数 >= 80 且名字截断(行高固定)时,
       按行虚拟渲染,只画可见行及上下 320px;焦点所在行及相邻行也保留,键盘 Tab 不会断。
       其余情况就是一张普通网格,每张卡片都画。 -->
  <div
    v-if="virtual"
    ref="gridRef"
    class="app-card-gap grid min-w-0"
  >
    <div
      v-for="(row, index) in rows"
      :key="index"
      :ref="(el) => setRowRef(index, el as HTMLElement | null)"
      :data-row-index="index"
      class="app-card-gap grid min-w-0 text-sm"
      :style="rowStyle"
      @focusin="focusedRow = index"
      @focusout="onFocusOut($event, index)"
    >
      <template v-if="visibleRows.has(index) || (focusedRow !== null && Math.abs(index - focusedRow) <= 1)">
        <template
          v-for="node in row"
          :key="node"
        >
          <slot
            :node="node"
            :auto-scroll="false"
          />
        </template>
      </template>
    </div>
  </div>
  <ProxyNodeGrid
    v-else
    :member-count="memberCount"
  >
    <template
      v-for="node in nodes"
      :key="node"
    >
      <slot
        :node="node"
        :auto-scroll="centerSelection"
      />
    </template>
  </ProxyNodeGrid>
</template>

<script setup lang="ts">
import { PROXY_CARD_SIZE, PROXY_VIRTUAL_MEMBER_COUNT } from '@/constant'
import { minProxyCardWidth, proxyCardSize, truncateProxyName } from '@/store/settings'
import { useResizeObserver } from '@vueuse/core'
import { computed, onBeforeUnmount, ref, shallowRef, watch, watchEffect } from 'vue'
import ProxyNodeGrid from './ProxyNodeGrid.vue'

const props = withDefaults(
  defineProps<{
    nodes: string[]
    memberCount: number
    // 组里当前选中的节点;centerSelection 时,首次渲染把它所在的行滚到滚动容器中间
    selected?: string
    centerSelection?: boolean
  }>(),
  { centerSelection: false },
)

defineSlots<{ default(props: { node: string; autoScroll: boolean }): unknown }>()

// 虚拟渲染要:成员够多 + 每张卡片等高(名字截断)+ 浏览器支持 IntersectionObserver / 1lh
const virtual = computed(
  () =>
    props.memberCount >= PROXY_VIRTUAL_MEMBER_COUNT &&
    truncateProxyName.value &&
    typeof IntersectionObserver !== 'undefined' &&
    CSS.supports('min-block-size', '1lh'),
)

const gridRef = ref<HTMLElement | null>(null)
const columns = ref(0)
const rows = computed(() => {
  const n = columns.value
  if (!n) return []
  return Array.from({ length: Math.ceil(props.nodes.length / n) }, (_, i) => props.nodes.slice(i * n, (i + 1) * n))
})
// 没画出来的行用最小高度占位,滚动条才不会跳:一行文字高 + 内边距 + 边框
const rowStyle = computed(() => ({
  gridTemplateColumns: `repeat(${columns.value}, minmax(0, 1fr))`,
  minBlockSize:
    proxyCardSize.value === PROXY_CARD_SIZE.SMALL
      ? 'calc(1lh + 8 * var(--spacing) + 2px)'
      : 'calc(1lh + 6 * var(--spacing) + 2 * var(--app-card-space, 12px) + 2px)',
}))

// 一行放几张:和 CSS auto-fill 的算法一样,(容器宽 + 列间距) / (最小卡宽 + 列间距)
const measure = () => {
  const el = gridRef.value
  if (!el) return
  const style = getComputedStyle(el)
  const width = parseFloat(style.width)
  if (!(width > 0)) return
  const gap = parseFloat(style.columnGap) || 0
  const min = Math.max(1, minProxyCardWidth.value)
  columns.value = Math.max(1, Math.floor((width + gap) / (min + gap)))
}
useResizeObserver(gridRef, measure)
watch(minProxyCardWidth, measure, { flush: 'post' })

const visibleRows = shallowRef(new Set<number>([0]))
const focusedRow = ref<number | null>(null)
const rowEls = new Map<number, HTMLElement>()
let observer: IntersectionObserver | undefined
let centered = false

const setRowRef = (index: number, el: HTMLElement | null) => {
  const prev = rowEls.get(index)
  if (el === prev) return
  if (prev) observer?.unobserve(prev)
  if (el) {
    rowEls.set(index, el)
    observer?.observe(el)
  } else {
    rowEls.delete(index)
  }
}
const onFocusOut = (event: FocusEvent, index: number) => {
  if (focusedRow.value !== index) return
  const next = event.relatedTarget
  if (next instanceof Node && rowEls.get(index)?.contains(next)) return
  focusedRow.value = null
}
const scrollParentOf = (el: HTMLElement): HTMLElement | null => {
  for (let p = el.parentElement; p; p = p.parentElement) {
    if (['auto', 'scroll'].includes(getComputedStyle(p).overflowY)) return p
  }
  return null
}

watch(
  gridRef,
  (el, _old, onCleanup) => {
    if (!el) return
    const root = scrollParentOf(el)
    visibleRows.value = new Set([0])
    focusedRow.value = null
    const io = new IntersectionObserver(
      (entries) => {
        const next = new Set(visibleRows.value)
        for (const entry of entries) {
          const index = Number((entry.target as HTMLElement).dataset.rowIndex)
          if (rowEls.get(index) !== entry.target) continue
          if (entry.isIntersecting) next.add(index)
          else next.delete(index)
        }
        visibleRows.value = next
      },
      { root, rootMargin: '320px 0px' },
    )
    observer = io
    for (const row of rowEls.values()) io.observe(row)
    measure()

    // 首次渲染把选中节点所在的行滚到容器中间(只做一次;卡片本身不在可视区的,不去抢滚动)
    let disposed = false
    const stop = watchEffect(() => {
      if (disposed || centered || !props.centerSelection || !root || !columns.value) return
      centered = true
      if (!props.selected) return
      const at = props.nodes.indexOf(props.selected)
      const row = at >= 0 ? rowEls.get(Math.floor(at / columns.value)) : undefined
      if (!row) return
      const rootRect = root.getBoundingClientRect()
      const hostRect = (el.closest('.collapse') ?? el).getBoundingClientRect()
      if (hostRect.top >= rootRect.bottom || hostRect.bottom <= rootRect.top) return
      const rowRect = row.getBoundingClientRect()
      if (rowRect.top >= rootRect.top && rowRect.bottom <= rootRect.bottom) return
      root.scrollBy({ top: (rowRect.top + rowRect.bottom - rootRect.top - rootRect.bottom) / 2 })
    })
    onCleanup(() => {
      disposed = true
      stop()
      io.disconnect()
      observer = undefined
    })
  },
  { flush: 'post' },
)

onBeforeUnmount(() => {
  rowEls.clear()
})
</script>
