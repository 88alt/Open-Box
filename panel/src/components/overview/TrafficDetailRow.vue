<template>
  <!-- 每日流量明细的一行:点击展开,下面接一行放这条记录的构成(TrafficDrillPanel) -->
  <tr
    class="hover cursor-pointer"
    @click="$emit('toggle')"
  >
    <td class="max-w-[28rem]">
      <span class="flex items-center gap-1">
        <ChevronDownIcon
          class="text-base-content/50 h-3.5 w-3.5 shrink-0 transition-transform"
          :class="expanded && 'rotate-180'"
        />
        <span
          class="min-w-0 truncate"
          :title="trafficKeyTitle(row.key, kind)"
        >{{ trafficKeyLabel(row.key, kind) || '—' }}</span>
        <span
          v-if="note"
          class="text-base-content/60 shrink-0"
        >{{ note }}</span>
        <ConnectionDeviceRenameButton
          v-if="renamable"
          class="ml-1"
          @rename="$emit('rename', row)"
        />
      </span>
    </td>
    <td class="text-right tabular-nums">{{ fmt(row.down) }}</td>
    <td class="text-right tabular-nums">{{ fmt(row.up) }}</td>
    <td class="text-right tabular-nums">{{ fmt(row.up + row.down) }}</td>
    <td>
      <div class="flex items-center gap-2">
        <progress
          class="progress progress-primary w-24"
          :value="share"
          max="100"
        />
        <span class="w-10 text-xs tabular-nums">{{ share }}%</span>
      </div>
    </td>
  </tr>
  <tr v-if="expanded">
    <td
      colspan="5"
      class="bg-base-200/40 p-2 pl-6"
    >
      <TrafficDrillPanel
        :day="day"
        :hour="hour"
        :kind="kind"
        :item-key="row.key"
        :dims="dims"
        :total="row"
        @rename-device="(key, name) => emit('rename-device', key, name)"
      />
    </td>
  </tr>
</template>

<script setup lang="ts">
import type { OpenboxTrafficDim, OpenboxTrafficRow } from '@/api/openbox'
import { prettyBytesHelper } from '@/helper/utils'
import { ChevronDownIcon } from '@heroicons/vue/24/outline'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { trafficKeyLabel, trafficKeyTitle, trafficRowNote } from '@/helper/trafficName'
import ConnectionDeviceRenameButton from '@/components/connections/ConnectionDeviceRenameButton.vue'
import { getDeviceName } from '@/helper/sourceip'
import TrafficDrillPanel from './TrafficDrillPanel.vue'

const props = defineProps<{
  row: OpenboxTrafficRow
  share: number
  expanded: boolean
  day: string
  // 只看某个小时时是那个小时,整天是 null
  hour?: number | null
  kind: OpenboxTrafficDim
  dims: OpenboxTrafficDim[]
  // 终端设备页签:行尾出现「重命名」,名字按 MAC > IP 标签 > 主机名显示
  renamable?: boolean
}>()
defineEmits<{ toggle: []; rename: [row: OpenboxTrafficRow]; 'rename-device': [key: string, name: string] }>()

const { t } = useI18n()
// 名称后的灰字:路由器自身地址用「本机 · LAN br-lan」这种写法(trafficRowNote 处理),
// 终端设备行改用设备名。放开 renamable 不等于不再显示 self 标注,两者不能互相替代。
const note = computed(() =>
  props.renamable && !props.row.self
    ? getDeviceName(props.row.key, props.row.name || '')
    : trafficRowNote(props.row, t),
)
const fmt = (n?: number) => prettyBytesHelper(Math.max(0, Math.round(n || 0)), { maximumFractionDigits: 1 })
</script>
