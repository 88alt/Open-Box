#!/usr/bin/env node
/**
 * 「不进 FakeIP 的域名」转换器的自检用例。
 *
 * 为什么要有它:这个转换器出过一次很难受的误判——用户粘贴的本来就是 rule 写法
 * (DOMAIN-SUFFIX,ssyou.online,real-ip),旧版只认 blacklist 语法,看到逗号就判成
 * 「不是合法的域名」,15 行全被列进「需手动改写」。这类误判不会报错、只会静默判错,
 * 所以用一组固定用例把它钉住。
 *
 * 用法:node panel/scripts/fake-ip-filter-cases.mjs
 * 退出码 0 = 全过;1 = 有用例失败。
 */
import { build } from 'esbuild'
import { createRequire } from 'module'
import { mkdtempSync, rmSync } from 'fs'
import { tmpdir } from 'os'
import { join } from 'path'

const dir = mkdtempSync(join(tmpdir(), 'fip-'))
const outfile = join(dir, 'f.cjs')

await build({
  entryPoints: ['src/helper/fakeIpFilter.ts'],
  bundle: true,
  format: 'cjs',
  outfile,
  platform: 'node',
  logLevel: 'silent',
})
const req = createRequire(import.meta.url)
const { convertBlacklist, dedupeLines, checkFakeIpFilterLines } = req(outfile)
rmSync(dir, { recursive: true, force: true })

let failed = 0
const check = (name, cond, extra = '') => {
  if (cond) {
    console.log(`  ok   ${name}`)
  } else {
    failed++
    console.log(`  FAIL ${name}${extra ? '  <<< ' + extra : ''}`)
  }
}
const one = (line) => convertBlacklist(line)

console.log('\n[1] 已经是 rule 写法的行必须原样收下（本次修复的核心）')
for (const line of [
  'DOMAIN-SUFFIX,ssyou.online,real-ip',
  'DOMAIN-SUFFIX,genspark.ai,real-ip',
  'DOMAIN,weather.com.cn,real-ip',
  'DOMAIN-KEYWORD,stun,real-ip',
  'DOMAIN-REGEX,^a{2,3}\\.example$,real-ip',
  'DOMAIN-WILDCARD,time.*.com,real-ip',
  'RULE-SET,geosite-cn,real-ip',
  'domain-suffix,lower.case,real-ip',
]) {
  const r = one(line)
  check(line, r.manual.length === 0 && r.converted.length === 1, JSON.stringify(r.manual))
}

console.log('\n[2] 截图里的 15 行整段粘贴，不应再出现「需手动改写」')
const screenshot = [
  'DOMAIN-SUFFIX,ssyou.online,real-ip',
  'DOMAIN-SUFFIX,genspark.ai,real-ip',
  'DOMAIN-SUFFIX,skywork.ai,real-ip',
  'DOMAIN-SUFFIX,workbuddy.ai,real-ip',
  'DOMAIN-SUFFIX,grokpedia.com,real-ip',
  'DOMAIN-SUFFIX,bulianglin.com,real-ip',
].join('\n')
{
  const r = convertBlacklist(screenshot)
  check('6 行全部收下', r.converted.length === 6, `converted=${r.converted.length}`)
  check('没有需手改', r.manual.length === 0, `manual=${r.manual.length}`)
  check('都算作原样收下', r.passthrough.length === 6, `passthrough=${r.passthrough.length}`)
}

console.log('\n[3] 反向动作不自动追加，单独列出')
{
  const r = one('DOMAIN,qq.com,fake-ip')
  check('不进 converted', r.converted.length === 0)
  check('进 inverse', r.inverse.length === 1 && r.inverse[0].inverse === true)
}

console.log('\n[4] blacklist 语法照旧转换')
check('+.x', one('+.lan').converted[0] === 'DOMAIN-SUFFIX,lan,real-ip')
check('纯域名', one('weather.com.cn').converted[0] === 'DOMAIN,weather.com.cn,real-ip')
check('geosite:', one('geosite:cn').converted[0] === 'RULE-SET,geosite-cn,real-ip')
check('rule-set:', one('rule-set:mylist').converted[0] === 'RULE-SET,mylist,real-ip')
check('.x 走通配', one('.example.com').converted[0] === 'DOMAIN-WILDCARD,*.example.com,real-ip')
check('time.*.com 走 wide', one('time.*.com').wide.length === 1)

console.log('\n[5] 真的不合法的行仍然要报出来（别把错误也放过去）')
for (const bad of ['Mijia Cloud', 'DOMAIN,', 'DOMAIN-SUFFIX,,real-ip', 'DOMAIN, x, maybe', 'GEOSITE,cn,real-ip']) {
  const r = one(bad)
  const rejected = r.manual.length === 1 && r.converted.length === 0 && r.inverse.length === 0
  check(`拒绝 ${JSON.stringify(bad)}`, rejected, JSON.stringify(r))
}

console.log('\n[6] 去重：完全相同的行只留一次（不同类型不算重复）')
{
  const r = convertBlacklist(
    ['DOMAIN-SUFFIX,a.com,real-ip', 'DOMAIN-SUFFIX,a.com,real-ip', 'a.com', 'DOMAIN-SUFFIX,a.com,real-ip'].join('\n'),
  )
  // 前两条与第四条是同一条 rule，第三条是 DOMAIN,a.com，属于不同规则
  check('相同 rule 只留一次', r.converted.filter((x) => x === 'DOMAIN-SUFFIX,a.com,real-ip').length === 1, r.converted.join(' | '))
  check('不同类型各自保留', r.converted.length === 2, r.converted.join(' | '))
}

console.log('\n[7] 追加必须保持输入顺序（rule 模式先命中先生效，顺序不能变）')
{
  // 故意把「宽规则」夹在精确规则中间：旧实现会把所有 wide 挪到末尾
  const r = convertBlacklist(
    ['+.a.com', 'time.*.com', 'b.com', '*.c.com', 'DOMAIN,d.com,real-ip'].join('\n'),
  )
  const order = r.lines.map((l) => l.rule)
  const want = [
    'DOMAIN-SUFFIX,a.com,real-ip',
    'DOMAIN-WILDCARD,time.*.com,real-ip',
    'DOMAIN,b.com,real-ip',
    'DOMAIN-WILDCARD,*.c.com,real-ip',
    'DOMAIN,d.com,real-ip',
  ]
  check('顺序与输入一致', JSON.stringify(order) === JSON.stringify(want), order.join(' | '))
  check('宽规则被标为 kind=wide', r.lines.filter((l) => l.kind === 'wide').length === 2)
}

console.log('\n[8] 去重：所有重复行都删（不看语法，注释行也去重），保留首次出现')
{
  // 注释重复要去掉；大小写不同视为重复（内核本来忽略大小写）；空行不参与去重
  const text = ['*.lan', '# 注释', 'time.*.com', '*.lan  ', 'time.*.com', 'b.com', 'b.com', '', '# 注释', '', '*.LAN'].join('\n')
  const { lines: out, removed } = dedupeLines(text)
  const want = ['*.lan', '# 注释', 'time.*.com', 'b.com', '', '']
  check('注释重复也被删掉', out.filter((l) => l === '# 注释').length === 1, JSON.stringify(out))
  check('大小写不同也算重复（内核忽略大小写）', !out.includes('*.LAN'))
  check('空行不参与去重', out.filter((l) => l === '').length === 2)
  check('删掉后出现的重复行', JSON.stringify(out) === JSON.stringify(want), JSON.stringify(out))
  check('被删行数正确', removed === 5, String(removed))
  check('首次出现的位置未变', out[0] === '*.lan' && out[1] === '# 注释' && out[2] === 'time.*.com')
}

console.log('\n[7] 名单模式:域名里不能有空格(Mijia Cloud 要写成 Mijia.Cloud)')
for (const mode of ['blacklist', 'whitelist']) {
  const errs = checkFakeIpFilterLines(['Mijia Cloud', 'Mijia.Cloud', '+ .wrong', '*'].join('\n'), mode)
  check(`${mode}: Mijia Cloud 报错`, errs.some((e) => e.line === 1 && e.message.includes('空格')), JSON.stringify(errs))
  check(`${mode}: Mijia.Cloud 通过`, !errs.some((e) => e.line === 2))
  check(`${mode}: + .wrong 仍报错`, errs.some((e) => e.line === 3))
  // 裸 * 在集合模式放行(官方名单里有这一行,用途是让 nas/router 这类单标签主机名拿真实 IP);
  // 只含通配符的 *.* / +.* 仍然拒绝(见 [13])。
  check(`${mode}: 裸 * 放行`, !errs.some((e) => e.line === 4), JSON.stringify(errs.filter((e) => e.line === 4)))
}

console.log(String.fromCharCode(10) + '[13] 官方 OpenClash 名单整份可用(含裸 *),该拒的仍拒')
{
  const official = ['# LAN','*','+.lan','.local','*.local','time.*.com','Mijia.Cloud','+.qq.com','stun.*.*','PDC._msDCS.*.*']
  for (const mode of ['blacklist','whitelist']) {
    const errs = checkFakeIpFilterLines(official.join(String.fromCharCode(10)), mode)
    check(`${mode}: 官方名单 0 错误`, errs.length === 0, JSON.stringify(errs))
  }
  // 只含通配符(等于匹配所有域名)仍拒
  for (const line of ['+.*','*.*','+','*.'])
    check(`${line} 仍拒`, checkFakeIpFilterLines(line, 'blacklist').length === 1)
}

console.log(failed ? `\n${failed} 个用例失败` : '\n全部用例通过')
process.exit(failed ? 1 : 0)
