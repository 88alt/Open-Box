<template>
  <!-- 测试站点:概览「站点延迟」按这里的站点测速。图标 / 名称 / 地址都能改,右上角恢复默认的四个。 -->
  <div class="settings-section relative flex flex-col app-card-gap app-card-inset text-sm">
    <div class="settings-title">
      {{ $t('testSitesSettings') }}
      <HelpTrigger
        as="span"
        :label="$t('testSitesSettings')"
        v-tip="$t('testSitesTip')"
      />
      <button
        type="button"
        class="btn btn-ghost btn-circle btn-sm absolute top-[var(--app-card-space)] right-[var(--app-card-space)]"
        v-tip="$t('testSitesReset')"
        @click="resetOpen = true"
      >
        <ArrowUturnLeftIcon class="h-4 w-4" />
      </button>
    </div>
    <!-- 恢复默认会覆盖四个站点的图标、名称和网址,先确认一次 -->
    <DialogWrapper
      v-model="resetOpen"
      :title="$t('testSitesReset')"
    >
      <template #footer>
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="btn btn-sm"
            @click="resetOpen = false"
          >
            {{ $t('cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-sm btn-error"
            @click="confirmReset"
          >
            {{ $t('confirm') }}
          </button>
        </div>
      </template>
      <div class="flex flex-col gap-3">
        <p class="text-sm">{{ $t('testSitesResetConfirm') }}</p>
      </div>
    </DialogWrapper>
    <div class="settings-grid">
      <div
        v-for="site in testSites"
        :key="site.id"
        class="setting-item"
      >
        <div class="w-16 shrink-0">
          <CountrySelect
            v-model="site.icon"
            icon-only
            brands
          />
        </div>
        <input
          class="input input-sm w-28 shrink-0"
          v-model="site.name"
          :placeholder="$t('testSiteNamePlaceholder')"
        />
        <TextInput
          class="min-w-0 flex-1"
          v-model="site.url"
          :placeholder="$t('testSiteUrlPlaceholder')"
          :clearable="true"
        />
        <span
          v-if="site.url.trim() && !isValidSiteUrl(site.url)"
          class="text-error shrink-0 text-xs"
        >{{ $t('testSiteUrlInvalid') }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import CountrySelect from '@/components/common/CountrySelect.vue'
import DialogWrapper from '@/components/common/DialogWrapper.vue'
import HelpTrigger from '@/components/common/HelpTrigger.vue'
import TextInput from '@/components/common/TextInput.vue'
import { isValidSiteUrl, resetTestSites, testSites } from '@/composables/siteLatency'
import { ArrowUturnLeftIcon } from '@heroicons/vue/24/outline'
import { ref } from 'vue'

const resetOpen = ref(false)

const confirmReset = () => {
  resetTestSites()
  resetOpen.value = false
}
</script>
