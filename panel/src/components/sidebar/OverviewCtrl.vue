<template>
  <div class="ctrls-bar">
    <!-- 概览页顶栏:左边是面板版本号(加粗),右边是内核版本号(淡色、靠右)。
         两段文字都由后端给出(activation 接口的 defaults),不依赖是否「激活」。
         右边是当前选中内核的版本,内核切换后重新取。 -->
    <div class="app-card-padding flex min-h-[calc(var(--app-toolbar-control-height)+var(--app-card-space)*2)] flex-row items-center gap-2 overflow-hidden text-sm">
      <span class="truncate font-semibold">{{ left }}</span>
      <span class="text-base-content/70 ml-auto truncate">{{ right }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { fetchActivation } from '@/api/clientApp'
import { serviceStatus } from '@/composables/kernelService'
import { useCtrlsBar } from '@/composables/useCtrlsBar'
import { onMounted, ref, watch } from 'vue'

useCtrlsBar()

const left = ref('')
const right = ref('')

// 只采纳最后一次请求的结果,免得切换内核前发出的旧响应后到、把新版本盖回去
let loadSeq = 0
const load = async () => {
  const mine = ++loadSeq
  try {
    const { defaults } = await fetchActivation()
    if (mine !== loadSeq) return
    left.value = defaults.left
    right.value = defaults.right
  } catch {
    // 取不到(没连后端 / 未登录)就保持现状,不影响页面其余部分
  }
}

onMounted(load)

// 停在概览页时内核在别处被切换(另一个标签页 / 设备):服务状态轮询到内核名变了就重新取。
// 第一次拿到服务状态(之前还没有内核名)不算切换。
watch(
  () => serviceStatus.value?.core.kernel,
  (next, prev) => {
    if (prev && next && next !== prev) void load()
  },
)
</script>
