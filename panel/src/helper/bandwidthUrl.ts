import ipaddr from 'ipaddr.js'

const LOCAL_SUFFIX = /\.(?:localhost|local|lan|internal|home|localdomain|home\.arpa)$/
const TOP_LEVEL = /^(?:[a-z]{2,}|xn--[a-z0-9-]+)$/
const BLANK_OR_CONTROL = /[\s\u0000-\u001f\u007f]/

// 自定义测速地址:只收公开的 https 地址。规则与后端 bandwidth.validCustomURL 一致。
// 合法时返回去掉首尾空白的地址,否则返回 null。
export const publicHttpsUrl = (raw: string): string | null => {
  const text = raw.trim()
  if (!text || text.length > 2048 || BLANK_OR_CONTROL.test(text)) return null
  if (!/^https:\/\//i.test(text)) return null
  if (text.slice(8).split(/[/?#]/, 1)[0].includes('@')) return null
  let url: URL
  try {
    url = new URL(text)
  } catch {
    return null
  }
  if (url.port === '0') return null
  const host = url.hostname.toLowerCase().replace(/\.+$/, '').replace(/^\[|\]$/g, '')
  if (!host || host.includes('%')) return null
  if (ipaddr.IPv4.isValidFourPartDecimal(host) || ipaddr.IPv6.isValid(host)) {
    return ipaddr.process(host).range() === 'unicast' ? text : null
  }
  if (host === 'localhost' || LOCAL_SUFFIX.test(host) || !host.includes('.')) return null
  return TOP_LEVEL.test(host.split('.').pop() || '') ? text : null
}
