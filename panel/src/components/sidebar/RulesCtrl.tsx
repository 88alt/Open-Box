import { activeSites, siteHost, siteLabel } from '@/composables/siteLatency'
import { useCtrlsBar } from '@/composables/useCtrlsBar'
import { iconUrlFor } from '@/helper/iconUrl'
import { useTooltip } from '@/helper/tooltip'
import { normalizeRuleTarget, rulesFilter } from '@/store/rules'
import { GlobeAltIcon, SparklesIcon } from '@heroicons/vue/24/outline'
import { defineComponent } from 'vue'
import { useI18n } from 'vue-i18n'
import TextInput from '../common/TextInput.vue'

// 顶栏右侧的四个快捷查询:点一下把站点域名填进搜索框,规则查询和真实路由测试就自动跑起来(和手输一样,
// 由 lookupTarget 驱动)。站点、图标、名称、域名都取自「前端面板 → 测试站点」(和概览的站点延迟同一份,
// 域名取该站点测试地址的 hostname);地址无效的那个按钮置灰,不凭空造域名。
export default defineComponent({
  name: 'RulesCtrl',
  setup() {
    const { t, locale } = useI18n()
    const { isLargeCtrlsBar } = useCtrlsBar()
    const { showTip } = useTooltip()

    return () => {
      const searchInput = (
        <>
          <TextInput
            class={isLargeCtrlsBar.value ? 'w-80' : 'min-w-0 flex-1'}
            v-model={rulesFilter.value}
            placeholder={t('ruleSearchPlaceholder')}
            clearable={true}
          />
          <button
            class="btn btn-circle btn-sm shrink-0"
            onClick={() => (rulesFilter.value = normalizeRuleTarget(rulesFilter.value))}
            onMouseenter={(e) => showTip(e, t('ruleFormatQuery'))}
          >
            <SparklesIcon class="h-4 w-4" />
          </button>
        </>
      )

      // 和搜索框同一行(手机上也是):搜索框 flex-1 让位,四个按钮不换行
      const quickSites = (
        <div class="ml-auto flex shrink-0 items-center gap-2">
          {activeSites.value.map((site) => {
            const host = siteHost(site.url)
            const label = siteLabel(site, locale.value)
            const icon = iconUrlFor(site.icon)
            return (
              <button
                key={site.id}
                type="button"
                class="btn btn-circle btn-sm"
                aria-label={label}
                disabled={!host}
                onClick={() => host && (rulesFilter.value = normalizeRuleTarget(host))}
                onMouseenter={(e) => showTip(e, host ? t('ruleQuickOpen', { site: label }) : t('testSiteUrlInvalid'))}
              >
                {icon ? (
                  <img
                    src={icon}
                    alt={label}
                    class="h-5 w-5"
                  />
                ) : (
                  <GlobeAltIcon class="h-4 w-4" />
                )}
              </button>
            )
          })}
        </div>
      )

      const content = (
        <div class="app-card-padding flex w-full min-w-0 items-center gap-2">
          {searchInput}
          {quickSites}
        </div>
      )

      return <div class="ctrls-bar">{content}</div>
    }
  },
})
