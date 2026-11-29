<template>
  <!-- 故障转移组展开后最上面一条(对齐上游 v0.1.500):兜底拒绝时的提示和原因、检测进度。
       v0.1.499 起上游**移除了底部的失效节点提示行**,v0.1.500 的 FailoverStatusBar 只剩
       failoverChecking 一个进度分支——`probeOverloaded` 仍保留在语言包里但已无人引用(例外 A 模式),
       所以这里也不再渲染测速压力行内提示。 -->
  <div
    v-if="rejected || progress"
    class="mb-2 space-y-0.5 text-xs"
  >
    <template v-if="rejected">
      <p class="text-error">{{ $t('failoverRejectedHint') }}</p>
      <p
        v-if="reasons"
        class="text-error"
      >{{ $t('failoverFailReason', { reasons }) }}</p>
    </template>
    <p
      v-if="progress"
      class="text-base-content/60 tabular-nums"
    >{{ $t('failoverChecking', progress) }}</p>
  </div>
</template>

<script setup lang="ts">
import { failoverFailReasons, failoverGroupByTag, isFailoverRejected } from '@/store/openboxFailover'
import { computed } from 'vue'

const props = defineProps<{ groupName: string }>()

const group = computed(() => failoverGroupByTag.value.get(props.groupName) ?? null)
const rejected = computed(() => isFailoverRejected(props.groupName))
const reasons = computed(() => (rejected.value ? failoverFailReasons(props.groupName) : ''))
// 正在跑的这一轮测了几个;没有在跑(或还没数出总数)就不显示
const progress = computed(() => {
  const round = group.value?.round
  return round && round.total > 0 ? { done: round.done, total: round.total } : null
})
</script>