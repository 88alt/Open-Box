<template>
  <!-- 故障转移组展开后最上面一条(对齐上游 v0.1.500):只剩检测进度。
       兜底拒绝的提示和原因不在这里了——上游挪进了标题上「已拒绝」标记的悬停提示(见 ProxyGroup.vue);
       v0.1.499 起上游也移除了底部的失效节点提示行,`probeOverloaded` 仍保留在语言包里但已无人引用(例外 A 模式)。 -->
  <div
    v-if="progress"
    class="mb-[var(--app-card-space)] text-xs"
  >
    <p class="text-base-content/60 tabular-nums">{{ $t('failoverChecking', progress) }}</p>
  </div>
</template>

<script setup lang="ts">
import { failoverGroupByTag } from '@/store/openboxFailover'
import { computed } from 'vue'

const props = defineProps<{ groupName: string }>()

const group = computed(() => failoverGroupByTag.value.get(props.groupName) ?? null)
// 正在跑的这一轮测了几个;没有在跑(或还没数出总数)就不显示
const progress = computed(() => {
  const round = group.value?.round
  return round && round.total > 0 ? { done: round.done, total: round.total } : null
})
</script>
