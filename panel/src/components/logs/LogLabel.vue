<template>
  <!-- 名字 + 名字旁边的操作(默认插槽:重命名 / 改分流)+ 名字下面的原始地址(对齐上游 AddressPair):
       有插槽时是两列网格,名字和操作在同一行、地址落在第二行第一列;没有插槽就是一个块 -->
  <span
    class="min-w-0"
    :class="
      $slots.default
        ? 'grid grid-cols-[minmax(0,max-content)_max-content] items-baseline gap-x-1'
        : 'block'
    "
  >
    <span
      class="block"
      :class="wrap ? 'wrap-anywhere whitespace-normal' : 'truncate'"
    >
      {{ label }}
    </span>
    <slot />
    <span
      v-if="address && address !== label"
      class="text-base-content/60 col-start-1 row-start-2 block text-[0.6875rem] sm:text-xs"
      :class="wrap ? 'wrap-anywhere whitespace-normal' : 'truncate'"
    >
      {{ address }}
    </span>
  </span>
</template>

<script setup lang="ts">
defineProps<{ label?: string; address?: string; wrap?: boolean }>()
</script>
