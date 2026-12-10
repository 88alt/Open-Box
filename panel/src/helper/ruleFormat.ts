// 规则值的「格式化」:把一条 URL / 通配写法 / 带路径的域名,按规则类型削成该类型要的样子。
//
// 对齐上游 v0.1.511 的口径(RoutingPage 的「格式化」按钮,只对 domain / domainSuffix /
// domainKeyword 三种类型可用):
//   - 粘贴 https://www.example.co.uk/path → domain 得 www.example.co.uk,
//     domainSuffix 得 example.co.uk,domainKeyword 得 example;
//   - IP(含 IPv6)原样保留,不按域名削;
//   - 已经是一个干净的词(不含 . / ? # : @ 空白)只做小写化。
// 二级后缀表用来判断 co.uk / com.cn 这类「国别域 + 二级」,避免把 example.co.uk 削成 co.uk。

// 哪些类型可以格式化(上游 io 的定义,只有这三种)
export const canFormatRule = (type: string): boolean =>
  type === 'domain' || type === 'domainSuffix' || type === 'domainKeyword'

// 国别顶级域下的公共二级域:值是「可以当作后缀结尾的二级标签」。
const SECOND_LEVEL: Record<string, string[]> = {
  ae: ["ac","co","gov","mil","net","org","sch"],
  al: ["com","edu","gov","mil","net","org"],
  ar: ["com","edu","gob","gov","int","mil","net","org","tur"],
  au: ["asn","com","edu","gov","id","net","org","oz"],
  az: ["biz","com","edu","gov","info","int","mil","name","net","org","pp","pro"],
  ba: ["co","com","edu","gov","net","org"],
  bd: ["ac","com","edu","gov","mil","net","org"],
  bh: ["com","edu","gov","net","org"],
  bo: ["com","edu","gob","mil","net","org","tv"],
  br: ["app","art","blog","com","dev","edu","gov","ind","inf","mil","net","org","tv"],
  bw: ["ac","co","gov","org"],
  cn: ["ac","ah","bj","com","cq","edu","fj","gd","gov","gs","gx","gz","ha","hb","he","hi","hk","hl","hn","jl","js","jx","ln","mil","mo","net","nm","nx","org","qh","sc","sd","sh","sn","sx","tj","tw","xj","xz","yn","zj"],
  co: ["com","edu","gov","mil","net","nom","org"],
  cr: ["ac","co","ed","fi","go","or","sa"],
  cy: ["ac","biz","com","gov","ltd","name","net","org","press","pro","tm"],
  do: ["art","com","edu","gob","gov","mil","net","org","sld","web"],
  dz: ["art","asso","com","edu","gov","net","org","pol"],
  ec: ["com","edu","fin","gob","info","med","mil","net","org","pro"],
  ee: ["aip","com","edu","fie","kov","lib","med","org","pri","riik"],
  eg: ["com","edu","eun","gov","mil","net","org","sci"],
  es: ["com","edu","gob","nom","org"],
  fj: ["ac","biz","com","gov","info","mil","name","net","org","pro","school"],
  ge: ["com","edu","gov","mil","net","org","pvt"],
  gg: ["co","net","org"],
  gh: ["com","edu","gov","mil","org"],
  gi: ["com","edu","gov","ltd","mod","org"],
  gr: ["com","edu","gov","net","org"],
  gt: ["com","edu","gob","ind","mil","net","org"],
  hk: ["com","edu","gov","idv","net","org"],
  hn: ["com","edu","gob","mil","net","org"],
  hr: ["com","from","iz","name"],
  id: ["ac","biz","co","go","mil","my","net","or","ponpes","sch","web"],
  il: ["ac","co","gov","idf","k12","muni","net","org"],
  im: ["ac","co","net","org"],
  in: ["ac","co","edu","firm","gen","gov","ind","mil","net","nic","org","res"],
  je: ["co","net","org"],
  jm: ["com","edu","gov","mil","net","org"],
  jo: ["com","edu","gov","mil","name","net","org","sch"],
  jp: ["ac","ad","co","ed","go","gr","lg","ne","or"],
  ke: ["ac","co","go","info","me","mobi","ne","or","sc"],
  kh: ["com","edu","gov","mil","net","org","per"],
  kr: ["ac","co","es","go","hs","kg","mil","ms","ne","or","pe","re","sc"],
  kw: ["com","edu","emb","gov","ind","net","org"],
  kz: ["com","edu","gov","mil","net","org"],
  la: ["com","edu","gov","int","net","org"],
  lb: ["com","edu","gov","net","org"],
  lk: ["assn","com","edu","gov","grp","hotel","ltd","net","ngo","org","soc","web"],
  lv: ["asn","com","conf","edu","gov","id","mil","net","org"],
  ma: ["ac","co","gov","net","org","press"],
  mk: ["com","edu","gov","inf","name","net","org"],
  mm: ["com","edu","gov","net","org"],
  mn: ["edu","gov","org"],
  mo: ["com","edu","gov","net","org"],
  mt: ["com","edu","gov","net","org"],
  mx: ["com","edu","gob","net","org"],
  my: ["com","edu","gov","mil","name","net","org"],
  na: ["alt","co","com","edu","gov","net","org"],
  ng: ["com","edu","gov","i","name","net","org","sch"],
  ni: ["com","edu","gob","mil","net","nom","org"],
  np: ["com","edu","gov","mil","net","org"],
  nz: ["ac","co","geek","gen","govt","iwi","kiwi","maori","mil","net","org","school"],
  om: ["co","com","edu","gov","med","museum","net","org","pro"],
  org: ["eu"],
  pa: ["abo","ac","com","edu","gob","ing","med","net","nom","org","sld"],
  pe: ["com","edu","gob","mil","net","nom","org"],
  ph: ["com","edu","gov","mil","net","ngo","org"],
  pk: ["biz","com","edu","gob","gok","gop","gos","gov","net","org","web"],
  pl: ["biz","com","edu","gov","info","net","org","waw"],
  pr: ["ac","biz","com","edu","est","gov","info","isla","name","net","org","pro","prof"],
  pt: ["com","edu","gov","net","org"],
  py: ["com","coop","edu","gov","mil","net","org"],
  qa: ["com","edu","gov","mil","name","net","org","sch"],
  rs: ["ac","co","edu","gov","in","org"],
  ru: ["com","msk","net","org","pp","spb"],
  sa: ["com","edu","gov","med","net","org","pub","sch"],
  sg: ["com","edu","gov","net","org","per"],
  sv: ["com","edu","gob","org","red"],
  th: ["ac","co","go","in","mi","net","or"],
  tn: ["com","defense","edunet","ens","fin","gov","ind","info","intl","mincom","nat","net","org","rnrt","rns","rnu","tourism"],
  tr: ["av","bbs","bel","biz","com","dr","edu","gen","gov","info","k12","mil","name","net","org","pol","tel","tv","web"],
  tt: ["biz","co","com","edu","gov","info","name","net","org","pro"],
  tw: ["club","com","ebiz","edu","game","gov","idv","net","org"],
  tz: ["ac","co","go","hotel","info","me","mil","mobi","ne","or","sc","tv"],
  ua: ["com","edu","gov","in","kiev","kyiv","net","org"],
  ug: ["ac","co","com","go","ne","or","org","sc"],
  uk: ["ac","co","gov","ltd","me","mod","net","nhs","org","plc","police","sch"],
  uy: ["com","edu","gub","mil","net","org"],
  uz: ["co","com","net","org"],
  ve: ["co","com","edu","gob","info","net","org","web"],
  vn: ["ac","biz","com","edu","gov","health","info","int","name","net","org","pro"],
  za: ["ac","co","edu","gov","mil","net","nom","org","web"],
  zw: ["ac","co","gov","mil","org"],
}

const SECOND_LEVEL_SETS = new Map(Object.entries(SECOND_LEVEL).map(([k, v]) => [k, new Set(v)]))

const SIMPLE_TOKEN = /^[^./?#:@\s\\]+$/
const HAS_SCHEME = /^[a-z][a-z0-9+.-]*:\/\//i
const SCHEME_PREFIX = /^(https?|wss?|ftp):\/{0,2}(.+)$/i
const IPV4 = /^\d{1,3}(?:\.\d{1,3}){3}$/
const LEADING_DOTS = /^(?:[*+]?\.)+/

const stripQuotes = (value: string): string => {
  if (value.length < 2) return value
  const first = value[0]
  if ((first === '"' || first === "'" || first === '`') && first === value[value.length - 1]) {
    return value.slice(1, -1).trim()
  }
  return value
}

// 把任意写法变成小写主机名;认不出来就返回空串(调用方退回原值,不硬改用户输入)。
const toHost = (raw: string): string => {
  const trimmed = stripQuotes(raw.trim())
  if (!trimmed) return ''
  if (SIMPLE_TOKEN.test(trimmed)) return trimmed.toLowerCase()

  let candidate: string
  if (HAS_SCHEME.test(trimmed)) {
    candidate = trimmed
  } else if (trimmed.startsWith('//')) {
    candidate = `https:${trimmed}`
  } else {
    const schemeMatch = trimmed.match(SCHEME_PREFIX)
    if (schemeMatch) {
      const rest = schemeMatch[2].replace(/^\/+/, '')
      if (!rest) return ''
      candidate = `${schemeMatch[1]}://${rest}`
    } else {
      const stripped = trimmed.replace(LEADING_DOTS, '')
      if (!stripped) return ''
      if (SIMPLE_TOKEN.test(stripped)) return stripped.toLowerCase()
      candidate = `http://${stripped}`
    }
  }

  let host: string
  try {
    host = new URL(candidate).hostname.toLowerCase()
  } catch {
    return ''
  }
  if (host.startsWith('[') && host.endsWith(']')) return host.slice(1, -1)
  const cleaned = host.replace(LEADING_DOTS, '').replace(/\.+$/, '')
  if (!cleaned || cleaned.includes('..') || /\s/.test(cleaned)) return ''
  return cleaned
}

const isIpLike = (value: string): boolean => value.includes(':') || IPV4.test(value)

// 最后一级是国别域、且倒数第二级在它的公共二级域表里 → 后缀要吃两级(co.uk)
const suffixDepth = (labels: string[]): number => {
  if (labels.length < 2) return 1
  const tld = labels[labels.length - 1]
  const second = labels[labels.length - 2]
  return SECOND_LEVEL_SETS.get(tld)?.has(second) ? 2 : 1
}

export const formatRuleTag = (type: string, raw: string): string => {
  const trimmed = raw.trim()
  if (!trimmed) return ''
  const host = toHost(trimmed)
  if (!host) return trimmed
  if (type === 'domain' || isIpLike(host)) return host
  const labels = host.split('.')
  if (labels.length <= 1) return host
  const depth = suffixDepth(labels)
  if (labels.length <= depth) return host
  return type === 'domainSuffix' ? labels.slice(-(depth + 1)).join('.') : labels[labels.length - depth - 1]
}

// 格式化一组值并去重(保持原顺序)
export const formatRuleTags = (type: string, values: string[]): string[] => {
  const seen = new Set<string>()
  const out: string[] = []
  for (const value of values) {
    const next = formatRuleTag(type, value)
    if (!next || seen.has(next)) continue
    seen.add(next)
    out.push(next)
  }
  return out
}
