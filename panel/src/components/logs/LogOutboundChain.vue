<template>
  <!-- 出站链(对齐上游 ConnectionChain):最前面是命中的策略组,用「·」隔开,后面是一路经过的出站,
       出站之间用箭头;每个出站名后面带「延迟 | 评分」药丸。singleLine 时不换行(日志表格用) -->
  <div
    v-if="policy || ordered.length"
    class="flex max-w-full min-w-0 items-center gap-1 overflow-hidden"
    :class="singleLine ? 'w-max max-w-none! whitespace-nowrap' : 'flex-wrap'"
  >
    <template v-if="singleLine">
      <template v-if="policy">
        <ProxyName
          :name="policy"
          hide-bandwidth
          class="overflow-hidden"
        />
        <span
          v-if="ordered.length"
          class="text-base-content/60 shrink-0"
          aria-hidden="true"
        >
          ·
        </span>
      </template>
      <template
        v-for="(name, index) in ordered"
        :key="`${index}-${name}`"
      >
        <ArrowRightCircleIcon
          v-if="index > 0"
          class="size-4 shrink-0"
        />
        <ProxyName
          :name="name"
          show-latency
          class="overflow-hidden"
        />
      </template>
    </template>
    <template v-else>
      <div
        v-if="policy"
        class="flex max-w-full min-w-0 shrink-0 items-center gap-1"
      >
        <ProxyName
          :name="policy"
          hide-bandwidth
        />
        <span
          v-if="ordered.length"
          class="text-base-content/60 shrink-0"
          aria-hidden="true"
        >
          ·
        </span>
      </div>
      <div
        v-for="(name, index) in ordered"
        :key="`${index}-${name}`"
        class="flex max-w-full min-w-0 shrink-0 items-center gap-1"
      >
        <ArrowRightCircleIcon
          v-if="index > 0"
          class="size-4 shrink-0"
        />
        <ProxyName
          :name="name"
          show-latency
        />
      </div>
    </template>
  </div>
  <span v-else>—</span>
</template>

<script setup lang="ts">
import ProxyName from '@/components/proxies/ProxyName.vue'
import { PROXY_CHAIN_DIRECTION } from '@/constant'
import { proxyChainDirection } from '@/store/settings'
import { ArrowRightCircleIcon } from '@heroicons/vue/24/outline'
import { computed } from 'vue'

const props = defineProps<{ chains: string[]; policy?: string; singleLine?: boolean }>()

// 与上游一致:按「代理链方向」设置排序,默认(正向)是倒过来排
const ordered = computed(() =>
  proxyChainDirection.value === PROXY_CHAIN_DIRECTION.REVERSE
    ? props.chains
    : [...props.chains].reverse(),
)
</script>
