// 本地自定义图标(igoutu / iconify 下载下来的那些)的内存缓存。
//
// 图标值在档案里只存一个短码 `custom:<id>`;真正画出来要拿到 dataUrl,所以全应用共用这一份
// 缓存:选择器下载完调 upsert 推回去,国旗/品牌图标组件按短码查。读不到时退回后端图片地址
// (见 api/icons.ts 的 customIconURL),不至于整块空白。
import { computed, ref } from 'vue'
import {
  CUSTOM_PREFIX,
  type CustomIcon,
  customIconId,
  deleteCustomIcon,
  fetchCustomIcons,
  isCustomIcon,
} from '@/api/icons'

const icons = ref<CustomIcon[]>([])
const loaded = ref(false)
const loading = ref(false)
let pending: Promise<CustomIcon[]> | null = null

export const customIcons = computed(() => icons.value)
export const customIconsLoaded = computed(() => loaded.value)
export const customIconsLoading = computed(() => loading.value)

// 只读一次;并发调用共用同一个请求
export const loadCustomIcons = async (opts: { force?: boolean } = {}): Promise<CustomIcon[]> => {
  if (!opts.force && loaded.value) return icons.value
  if (!opts.force && pending) return pending
  loading.value = true
  pending = (async () => {
    try {
      const list = await fetchCustomIcons()
      icons.value = list
      loaded.value = true
      return list
    } catch {
      // 读失败不要紧(离线 / 后端未接入):保持空表,界面用兜底地址
      return icons.value
    } finally {
      loading.value = false
      pending = null
    }
  })()
  return pending
}

export const setCustomIcons = (list: CustomIcon[]) => {
  icons.value = list
  loaded.value = true
}

export const upsertCustomIcon = (icon: CustomIcon) => {
  const rest = icons.value.filter((i) => i.id !== icon.id)
  icons.value = [icon, ...rest]
  loaded.value = true
}

export const removeCustomIcon = (id: string) => {
  icons.value = icons.value.filter((i) => i.id !== id)
}

export const findCustomIcon = (value?: string): CustomIcon | undefined => {
  if (!isCustomIcon(value)) return undefined
  const id = customIconId(value)
  if (!id) return undefined
  return icons.value.find((i) => i.id === id)
}

export const customIconValue = (id: string): string => `${CUSTOM_PREFIX}${id}`

// 删除:成功后同步本地表(后端也会把删完的列表带回来)
export const removeCustomIconEverywhere = async (value: string) => {
  const result = await deleteCustomIcon(value)
  if (Array.isArray(result.icons)) setCustomIcons(result.icons)
  else removeCustomIcon(customIconId(value))
  return result
}
