<template>
  <div
    ref="rootRef"
    :class="`collapse ${isExpanded ? 'collapse-open' : 'collapse-close'}`"
  >
    <div
      class="app-card-inset collapse-title overflow-hidden"
      :class="[!disableCollapse && 'cursor-pointer']"
      @click="toggle"
    >
      <slot name="title" />
      <slot
        v-if="!isExpanded"
        name="preview"
      />
    </div>
    <div
      class="collapse-content !p-0"
      @transitionend="handlerTransitionEnd"
    >
      <div
        v-if="shouldRenderContent"
        class="app-collapse-inset transition-opacity duration-200"
        :class="[
          contentScrollable && 'max-h-108 overflow-y-auto',
          contentScrollable && SCROLLABLE_PARENT_CLASS,
          !isExpanded && 'opacity-0',
        ]"
      >
        <slot name="content" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { anchorScroll } from '@/helper/cardScrollAnchor'
import { SCROLLABLE_PARENT_CLASS } from '@/helper/utils'
import { isWindowResizing } from '@/helper/windowResizeState'
import { collapseGroupMap } from '@/store/settings'
import { computed, ref, watch } from 'vue'

const props = withDefaults(
  defineProps<{
    name: string
    contentScrollable?: boolean
    disableCollapse?: boolean
  }>(),
  {
    contentScrollable: true,
    disableCollapse: false,
  },
)

const showCollapse = computed({
  get() {
    return collapseGroupMap.value[props.name]
  },
  set(value) {
    collapseGroupMap.value[props.name] = value
  },
})

const isExpanded = computed(() => props.disableCollapse || showCollapse.value)
const showContent = ref(isExpanded.value)

watch(showCollapse, (value) => {
  if (value) {
    showContent.value = true
  }
})

watch(
  () => props.disableCollapse,
  (value) => {
    if (value) {
      showContent.value = true
    }
  },
  { immediate: true },
)

const shouldRenderContent = computed(() => (props.disableCollapse || showContent.value) && !isWindowResizing.value)

// 展开/收起时把这张卡锚在原来的位置(v0.1.495:全站卡片点开时滚动条会跳到底部)。
// 只在真正发生切换时锚定;disableCollapse 的卡片不给点,也不锚。
const rootRef = ref<HTMLElement | null>(null)
const toggle = () => {
  if (props.disableCollapse) return
  anchorScroll(rootRef.value, { durationMs: 260 })
  showCollapse.value = !showCollapse.value
}

const handlerTransitionEnd = () => {
  if (!isExpanded.value) {
    showContent.value = false
  }
}
</script>
