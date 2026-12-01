// 「不进 FakeIP 的域名」(档案 dns.fakeIpFilter)的输入辅助。
// 条目原样写进 mihomo 的 rule 模式 fake-ip-filter,这里只做一次性的「旧写法 → rule 写法」输入辅助,
// 不是运行时转换;真正的校验以后端为准(保存时报第几行)。
//
// 为什么需要转换:OpenClash（以及 mihomo 默认的 blacklist 模式）用的是「域名列表」语法,
// mihomo 自己按 trie 解释 *、+. 、. 这些前缀;而 Open-Box 用 rule 模式（因为自动条目要同时
// 表达 fake-ip 和 real-ip 两种动作）,rule 模式只认 DOMAIN-* / GEOSITE / RULE-SET 这套写法。
// 两套语法不通用,所以粘贴过来的列表必须逐条翻成 rule 写法。
//
// 转换规则（与 mihomo 的 trie 语义对齐）:
//   DOMAIN-* / RULE-SET,x,动作   → 原样保留（含 fake-ip 动作的另列为「方向相反」）
//   x.com              → DOMAIN,x.com,real-ip                    精确
//   +.x.com            → DOMAIN-SUFFIX,x.com,real-ip             精确（+ 含自身与所有子域）
//   .x.com             → DOMAIN-WILDCARD,*.x.com,real-ip         精确（trie 把前导点当 +，不含自身）
//   *.x.com            → DOMAIN-WILDCARD,*.x.com,real-ip         范围略宽（glob 的 * 可跨点）
//   time.*.com 等      → DOMAIN-WILDCARD,原样,real-ip             范围略宽（同上）
//   geosite:x          → RULE-SET,geosite-x,real-ip              精确（用随包的 .srs 规则集）
//   rule-set:x         → RULE-SET,x,real-ip                      精确（需规则集已注册）
//   Mijia Cloud        → 丢弃                                     含空格且不是合法域名
//
// 注意第一行:已经是 rule 写法的行必须原样收下。曾经漏了这一条,用户粘贴
// 「DOMAIN-SUFFIX,ssyou.online,real-ip」时被当成「含逗号、不像域名」全判成需手动改写。
// 回归用例见 panel/scripts/fake-ip-filter-cases.mjs。

export const FAKE_IP_FILTER_MAX_LINES = 200

export interface BlacklistManualLine {
  line: number
  text: string
  // 为什么不能转换:引用外部集合 / 不是域名
  reason: 'invalid'
}

// 已经是 rule 写法的行(「类型,值,动作」三段)。
// 用户很可能粘的不是 blacklist,而是从别处抄来的 rule 行,或者把本工具上次的输出又粘回来。
// 这种行本身就是要的结果,应原样收下(action 保持用户写的 fake-ip / real-ip),
// 不能因为「含逗号、不像域名」就判成需手动改写。
export interface BlacklistRuleLine {
  line: number
  text: string
  rule: string
  // 已经是 fake-ip 动作:与「不进 FakeIP」相反,列出来让用户确认
  inverse: boolean
}

// 与后端 internal/fakeipfilter 认可的写法对齐:
//   DOMAIN / DOMAIN-SUFFIX / DOMAIN-KEYWORD / DOMAIN-REGEX / DOMAIN-WILDCARD / RULE-SET
// GEOSITE 不收(随包是 .srs,没有 geosite.dat)
const RULE_TYPES = [
  'DOMAIN',
  'DOMAIN-SUFFIX',
  'DOMAIN-KEYWORD',
  'DOMAIN-REGEX',
  'DOMAIN-WILDCARD',
  'RULE-SET',
]

export interface BlacklistWideLine {
  line: number
  text: string
  // 转换后的 rule 写法（DOMAIN-WILDCARD 的 * 会跨点）
  rule: string
}

export interface BlacklistConvertResult {
  // 已精确转换,可追加
  converted: string[]
  // 已经是 rule 写法,原样收下(其中 inverse 的另算)
  passthrough: string[]
  // rule 写法但动作是 fake-ip:与「不进 FakeIP」相反,单独列出
  inverse: BlacklistRuleLine[]
  // 转换了但范围比原来略宽（DOMAIN-WILDCARD 的 * 可跨点）:可一键接受
  wide: BlacklistWideLine[]
  // 无法转换,只能丢弃
  manual: BlacklistManualLine[]
}

const HOST_RE = /^[a-z0-9_]([a-z0-9_.-]*[a-z0-9_])?$/

// 去掉通配前缀后的主体是否像一个域名（允许中间有 * ?）
const isDomainLike = (body: string): boolean => {
  if (!body) return false
  if (/\s/.test(body)) return false
  // 至少得有一个非通配字符
  return /[a-z0-9_]/.test(body.replace(/[*?]/g, ''))
}

export const convertBlacklist = (text: string): BlacklistConvertResult => {
  const converted: string[] = []
  const passthrough: string[] = []
  const inverse: BlacklistRuleLine[] = []
  const wide: BlacklistWideLine[] = []
  const manual: BlacklistManualLine[] = []
  const seen = new Set<string>()

  const addConverted = (rule: string): boolean => {
    if (seen.has(rule)) return false
    seen.add(rule)
    converted.push(rule)
    return true
  }
  const addWide = (line: number, src: string, rule: string) => {
    if (seen.has(rule)) return
    seen.add(rule)
    wide.push({ line, text: src, rule })
  }

  // 已经是 rule 写法的行 → 原样收下
  //   三段式「类型,值,动作」,类型是后端认可的那几种,动作是 fake-ip / real-ip。
  //   必须在下面各项之前判断:否则「DOMAIN-SUFFIX,ssyou.online,real-ip」会走到最后
  //   的 HOST_RE,因为含逗号被判成「不是合法的域名」——那是最常见的一种误判。
  const asRule = (src: string): BlacklistRuleLine | null => {
    const parts = src.split(',')
    if (parts.length < 3) return null
    const typ = parts[0].trim().toUpperCase()
    const action = parts[parts.length - 1].trim().toLowerCase()
    // 值取中间整体:DOMAIN-REGEX 的值可以合法地含逗号
    const value = parts.slice(1, -1).join(',').trim()
    if (!RULE_TYPES.includes(typ) || !value) return null
    if (action !== 'real-ip' && action !== 'fake-ip') return null
    return { line: 0, text: src, rule: `${typ},${value},${action}`, inverse: action === 'fake-ip' }
  }

  text.split(/\r?\n/).forEach((raw, index) => {
    const line = raw.trim()
    if (!line || line.startsWith('#')) return
    const lineNo = index + 1
    const lower = line.toLowerCase()

    const already = asRule(line)
    if (already) {
      if (seen.has(already.rule)) return
      seen.add(already.rule)
      if (already.inverse) {
        inverse.push({ ...already, line: lineNo })
      } else {
        passthrough.push(already.rule)
        converted.push(already.rule)
      }
      return
    }

    // 集合引用:geosite:x → GEOSITE,x / rule-set:x → RULE-SET,x
    const ref = /^(geosite|rule-set|ruleset):(.+)$/i.exec(line)
    if (ref) {
      const kind = ref[1].toLowerCase()
      const tag = ref[2].trim()
      if (!tag) {
        manual.push({ line: lineNo, text: line, reason: 'invalid' })
        return
      }
      // geosite:x → RULE-SET,geosite-x
      //   不用 mihomo 的 GEOSITE 类型:它读的是内核自己的 geosite.dat,而 Open-Box 随包的是
      //   .srs 规则集(命名 geosite-<分类>),两套数据不通用;找不到 geosite.dat 内核会起不来。
      if (kind === 'geosite') addConverted(`RULE-SET,geosite-${tag},real-ip`)
      else addConverted(`RULE-SET,${tag},real-ip`)
      return
    }

    // +.x → DOMAIN-SUFFIX（精确）
    if (lower.startsWith('+.')) {
      const host = lower.slice(2)
      if (isDomainLike(host) && !/[*?]/.test(host)) {
        addConverted(`DOMAIN-SUFFIX,${host},real-ip`)
      } else if (isDomainLike(host)) {
        // +.stun.*.* 这种:含通配,只能走通配规则
        addWide(lineNo, line, `DOMAIN-WILDCARD,${host},real-ip`)
      } else {
        manual.push({ line: lineNo, text: line, reason: 'invalid' })
      }
      return
    }

    // .x → DOMAIN-WILDCARD,*.x（精确:trie 里前导点等于 +，不含自身）
    if (lower.startsWith('.')) {
      const host = lower.slice(1)
      if (isDomainLike(host) && !/[*?]/.test(host)) {
        addConverted(`DOMAIN-WILDCARD,*.${host},real-ip`)
      } else if (isDomainLike(host)) {
        addWide(lineNo, line, `DOMAIN-WILDCARD,*.${host},real-ip`)
      } else {
        manual.push({ line: lineNo, text: line, reason: 'invalid' })
      }
      return
    }

    // *.x / time.*.com / PDC._msDCS.*.* → DOMAIN-WILDCARD（* 会跨点，范围略宽）
    if (lower.includes('*') || lower.includes('?')) {
      if (isDomainLike(lower)) {
        addWide(lineNo, line, `DOMAIN-WILDCARD,${lower},real-ip`)
      } else {
        manual.push({ line: lineNo, text: line, reason: 'invalid' })
      }
      return
    }

    // 纯域名 → DOMAIN（精确）
    if (HOST_RE.test(lower)) {
      addConverted(`DOMAIN,${lower},real-ip`)
      return
    }

    manual.push({ line: lineNo, text: line, reason: 'invalid' })
  })

  return { converted, passthrough, inverse, wide, manual }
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
  const m = message.split(/\r?\n/).filter((l) => /第\s*\d+\s*行/.test(l))
  return m.length ? m : [message]
}

// 从规则集链接拉回的条目 → fake-ip-filter 的 rule 行。
//
// 后端 rulesets/import 已经把 .mrs / .list / yaml / 裸写法统一解析成 {type, value}
// (type 取值与 helper/ruleType.ts 一致:domain / domain_suffix / domain_keyword /
//  domain_regex / ip_cidr)。这里只做「换名字 + 补动作」:
//
//   domain         → DOMAIN,x,real-ip
//   domain_suffix  → DOMAIN-SUFFIX,x,real-ip
//   domain_keyword → DOMAIN-KEYWORD,x,real-ip
//   domain_regex   → DOMAIN-REGEX,x,real-ip
//   ip_cidr        → 丢弃(fake-ip-filter 只匹配域名,IP 类规则在这里没有意义)
//
// 去重与转换器同款:保留第一次出现。
export const convertRuleListEntries = (entries: { type: string; value: string }[]): string[] => {
  const out: string[] = []
  const seen = new Set<string>()
  const map: Record<string, string> = {
    domain: 'DOMAIN',
    domain_suffix: 'DOMAIN-SUFFIX',
    domain_keyword: 'DOMAIN-KEYWORD',
    domain_regex: 'DOMAIN-REGEX',
  }
  for (const e of entries) {
    const typ = map[String(e.type || '').toLowerCase()]
    const val = String(e.value || '').trim()
    // IP 类与认不出的类型直接跳过:fake-ip-filter 只按域名匹配
    if (!typ || !val) continue
    const rule = `${typ},${val},real-ip`
    if (seen.has(rule)) continue
    seen.add(rule)
    out.push(rule)
  }
  return out
}