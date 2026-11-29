<template>
  <!-- 选中的节点卡片有滑动高亮(v-segmented):成员数 >= 80 时关掉,几百张卡片的位置测量太贵(同上游) -->
  <div
    v-segmented="{ active: '.proxy-node-card-active', variant: 'card', content: false, disabled: memberCount >= PROXY_VIRTUAL_MEMBER_COUNT }"
    class="app-card-gap grid min-w-0"
    :style="`grid-template-columns: repeat(auto-fill, minmax(min(${minProxyCardWidth}px, 100%), 1fr));`"
  >
    <slot />
  </div>
</template>

<script lang="ts" setup>
import { PROXY_VIRTUAL_MEMBER_COUNT } from '@/constant'
import { minProxyCardWidth } from '@/store/settings'

withDefaults(defineProps<{ memberCount?: number }>(), { memberCount: 0 })
</script>
