import type { OpenboxKernelVersion } from '@/api/openbox'

// 内核版本的界面写法,设置·后端设置的内核卡片和概览顶栏共用。读不到返回空串,由调用方决定显示什么。
// sing-box:不管服务端读到的是「1.14.1-xxx」「sing-box version 1.14.1-xxx」还是「sing-box-1.14.1-xxx」,
// 统一写成「sing-box-1.14.1-xxx」(对齐上游 v0.1.396)。
// mihomo:「Mihomo Meta v1.19.0-openbox.2 …」写成「mihomo-1.19.0-openbox-2」(对齐上游 v0.1.477)。
// singboxFallback 是内核版本接口读不到时备用的 sing-box 版本串(来自更新状态)。
export const kernelVersionText = (
  info: OpenboxKernelVersion | null,
  singboxFallback = '',
): string => {
  const raw = ((info?.ok === false ? '' : info?.version) || '').trim()
  if (info?.kernel === 'mihomo') {
    const ver = raw.match(/^Mihomo(?: Meta)?\s+v?(\d\S*)/i)?.[1]
    if (ver) return `mihomo-${ver.replace(/-openbox\.(\d+)(?=$|[+-])/i, '-openbox-$1')}`
    return raw
  }
  const bare = (raw || singboxFallback.trim()).replace(/^sing-box(?:\s+version)?[\s-]*/i, '')
  return bare ? `sing-box-${bare}` : ''
}
