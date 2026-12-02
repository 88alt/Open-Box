import type { OpenboxKernelVersion } from '@/api/openbox'

// 概览顶栏右侧的内核文字:「sing-box 1.14.4-openbox-66」「mihomo 1.19.34-openbox-27」。
// 版本读不到只显示内核名;响应里没有内核名(老服务端)返回空串,由调用方回退。
export const kernelHeaderText = (info: OpenboxKernelVersion): string => {
  if (!info.kernel) return ''
  const raw = info.ok === false ? '' : (info.version || '').trim()
  let version = raw.replace(/^sing-box(?:\s+version)?[\s-]*/i, '')
  if (info.kernel === 'mihomo') {
    // `mihomo -v` 第一行形如「Mihomo Meta v1.19.34-openbox.27 linux amd64 …」
    const matched = raw.match(/^Mihomo(?: Meta)?\s+v?(\d\S*)/i)?.[1]
    version = matched ? matched.replace(/-openbox\.(\d+)(?=$|[+-])/i, '-openbox-$1') : raw
  }
  return version ? `${info.kernel} ${version}` : info.kernel
}
