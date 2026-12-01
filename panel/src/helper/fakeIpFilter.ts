// 「不进 FakeIP 的域名」(档案 dns.fakeIpFilter)的输入辅助。
// 条目原样写进 mihomo 的 rule 模式 fake-ip-filter,这里只做一次性的「旧写法 → rule 写法」输入辅助,
// 不是运行时转换;真正的校验以后端为准(保存时报第几行)。

export const FAKE_IP_FILTER_MAX_LINES = 200

export interface BlacklistManualLine {
  line: number
  text: string
  // 为什么不能自动转:通配语义不同 / 引用外部集合 / 不是域名
  reason: 'wildcardOne' | 'wildcardSub' | 'wildcardMid' | 'reference' | 'invalid'
}

export interface BlacklistConvertResult {
  // 已精确转换,可追加:+.x → DOMAIN-SUFFIX,x,real-ip;x → DOMAIN,x,real-ip
  converted: string[]
  // 需手动改写:*.x、.x、含其它通配、引用外部集合的行
  manual: BlacklistManualLine[]
}

const HOST_RE = /^[a-z0-9_]([a-z0-9_.-]*[a-z0-9_])?$/

// 旧的 blacklist / whitelist 写法逐行分类。
// 只转两种精确对应的写法(mihomo 文档:+.x 含 x 和所有子域 = DOMAIN-SUFFIX;x = DOMAIN);
// *.x(只含一级子域、不含 x)和 .x(所有子域、不含 x)没有精确对应的 rule 写法,自动转会悄悄改变含义,交给用户手改。
export const convertBlacklist = (text: string): BlacklistConvertResult => {
  const converted: string[] = []
  const seen = new Set<string>()
  const manual: BlacklistManualLine[] = []

  text.split(/\r?\n/).forEach((raw, index) => {
    const line = raw.trim()
    if (!line || line.startsWith('#')) return
    const lower = line.toLowerCase()
    const add = (rule: string) => {
      if (seen.has(rule)) return
      seen.add(rule)
      converted.push(rule)
    }

    if (/^(geosite|rule-set|geoip|ruleset):/i.test(line)) {
      manual.push({ line: index + 1, text: line, reason: 'reference' })
    } else if (lower.startsWith('+.')) {
      const host = lower.slice(2)
      if (HOST_RE.test(host)) add(`DOMAIN-SUFFIX,${host},real-ip`)
      else manual.push({ line: index + 1, text: line, reason: host.includes('*') ? 'wildcardMid' : 'invalid' })
    } else if (lower.startsWith('*.')) {
      manual.push({ line: index + 1, text: line, reason: lower.slice(2).includes('*') ? 'wildcardMid' : 'wildcardOne' })
    } else if (lower.startsWith('.')) {
      manual.push({ line: index + 1, text: line, reason: 'wildcardSub' })
    } else if (lower.includes('*') || lower.includes('?')) {
      manual.push({ line: index + 1, text: line, reason: 'wildcardMid' })
    } else if (HOST_RE.test(lower)) {
      add(`DOMAIN,${lower},real-ip`)
    } else {
      manual.push({ line: index + 1, text: line, reason: 'invalid' })
    }
  })

  return { converted, manual }
}

// 文本框内容 ↔ 档案里存的 entries(按行切开的字符串数组,注释和空行原样存)。
// 末尾的空行没有意义,存的时候去掉;中间的空行和注释保留,这样用户的排版不会被改。
export const linesToEntries = (text: string): string[] => {
  const lines = text.split(/\r?\n/).map((l) => l.replace(/\s+$/, ''))
  while (lines.length && lines[lines.length - 1] === '') lines.pop()
  return lines
}

// 真正会写进配置的条数:不含注释和空行
export const countEffectiveEntries = (entries: string[]): number =>
  entries.filter((l) => {
    const t = l.trim()
    return t !== '' && !t.startsWith('#')
  }).length

// 后端校验失败时的报错形如「dns.fakeIpFilter.entries 有错误:\n第 3 行:……」,
// 卡片里只显示「第 N 行」那几行;不是这个格式的报错原样返回。
export const extractLineErrors = (message: string): string[] => {
  const lines = message
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean)
  const detail = lines.filter((l) => !/^dns\.fakeIpFilter\.entries 有错误/.test(l))
  return detail.length ? detail : lines
}
