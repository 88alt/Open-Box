<template>
  <!-- 容器(Docker 旁路由)里不显示 IPv6 开关 -->
  <div
    v-if="serviceStatus?.platform !== 'container'"
    :class="embedded ? 'bg-transparent' : 'card bg-base-100 border-base-300/60 border'"
  >
    <div class="card-body gap-3 p-4">
      <div class="flex flex-col gap-1">
        <div class="flex items-center gap-2">
          <h2 class="text-base font-semibold">{{ $t('ipv6Title') }}</h2>
          <input
            type="checkbox"
            class="toggle toggle-sm shrink-0"
            :aria-label="$t('ipv6Title')"
            :checked="profile.ipv6"
            @change="onToggle"
          />
        </div>
        <p class="text-base-content/60 text-xs">{{ $t('ipv6Description') }}</p>
      </div>
      <!-- IPv6 分层:开着时,走代理的目标交给节点还是降为 IPv4(直连的 v6 两种都照常) -->
      <div
        v-if="profile.ipv6"
        class="border-base-300/60 flex items-center justify-between gap-2 border-t pt-[var(--app-card-space)]"
      >
        <div>
          <p class="text-sm">{{ $t('ipv6ProxyTitle') }}</p>
          <p class="text-base-content/50 text-xs">{{ $t(proxyMode === 'ipv4' ? 'ipv6ProxyIpv4Note' : proxyMode === 'bypass' ? 'ipv6ProxyBypassNote' : 'ipv6ProxyNodeNote') }}</p>
        </div>
        <select
          class="select select-sm w-44 shrink-0"
          :value="proxyMode"
          @change="onProxyMode"
        >
          <option value="node">{{ $t('ipv6ProxyNode') }}</option>
          <option value="ipv4">{{ $t('ipv6ProxyIpv4') }}</option>
          <option value="bypass">{{ $t('ipv6ProxyBypass') }}</option>
        </select>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { serviceStatus } from '@/composables/kernelService'
import { showNotification } from '@/helper/notification'
import type { OpenboxProfile } from '@/api/openbox'
import { computed } from 'vue'

const props = defineProps<{
  profile: OpenboxProfile
  patchProfile: (patch: Record<string, unknown>) => Promise<OpenboxProfile>
  embedded?: boolean
}>()

const proxyMode = computed(() => (props.profile.ipv6Proxy === 'ipv4' ? 'ipv4' : props.profile.ipv6Proxy === 'bypass' ? 'bypass' : 'node'))

const onProxyMode = async (event: Event) => {
  try {
    await props.patchProfile({ ipv6Proxy: (event.target as HTMLSelectElement).value })
  } catch (err) {
    showNotification({ content: 'routingSaveFailed', params: { message: err instanceof Error ? err.message : String(err) }, type: 'alert-error' })
  }
}

const onToggle = async (event: Event) => {
  try {
    await props.patchProfile({ ipv6: (event.target as HTMLInputElement).checked })
  } catch (err) {
    showNotification({ content: 'routingSaveFailed', params: { message: err instanceof Error ? err.message : String(err) }, type: 'alert-error' })
  }
}
</script>
