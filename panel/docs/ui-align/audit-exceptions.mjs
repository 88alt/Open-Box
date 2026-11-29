import { chromium } from 'playwright'
const CH='C:/Users/admin/.office-raccoon/agent/browsers/chromium-1226/chrome-win64/chrome.exe'
const b = await chromium.launch({ executablePath: CH })
// 例外 B/A 的禁用词(渲染层必须不出现)
const BANNED = ['安格超市','买一个','買一個','没有住宅 IP','沒有住宅 IP','No residential IP',
                'DownMan','DOWNMAN','极速下载用','極速下載用','Download faster with',
                '机场、VPS','原生住宅 IP','SUPERDOOR','OPENDOOR','AI 中转站','AI 中轉站',
                '使用教程','Tutorials','業務優選','业务优选']
const PAGES = [['#/overview','概览'],['#/proxies','代理'],['#/connections','连接']]
const TABS = [['订阅管理','sub'],['链式代理','chain'],['客户端','client'],['后端设置','backend'],['前端面板','frontend']]
async function open(origin, lang){
  const ctx = await b.newContext({ viewport:{width:1568,height:900}, locale: lang==='en-US'?'en-US':lang==='zh-TW'?'zh-TW':'zh-CN', serviceWorkers:'block' })
  const p = await ctx.newPage()
  await p.goto(origin+'/#/login',{waitUntil:'domcontentloaded'})
  const i=p.locator('input[type=password], input.input, .input input')
  await i.first().waitFor({state:'visible',timeout:20000}).catch(()=>{})
  await i.first().fill('1111')
  const sub=p.locator('button[type=submit], form button[type=submit]')
  let btn=null
  if(await sub.count()) btn=sub.first()
  else { const t=p.locator('button:has-text("登录"),button:has-text("登入"),button:has-text("Login")'); if(await t.count()) btn=t.first() }
  await btn.click(); await p.waitForTimeout(2800)
  await p.evaluate((l)=>{ localStorage.setItem('config/language',l); localStorage.setItem('config/theme-mode','light') }, lang)
  return { ctx, p }
}
const hits = []
for (const [lang,tag] of [['zh-CN','zh'],['zh-TW','zhtw'],['en-US','en']]) {
  // 独立页
  for (const [route,name] of PAGES) {
    const { ctx, p } = await open('http://localhost:5180', lang)
    await p.goto('http://localhost:5180'+route,{waitUntil:'domcontentloaded'})
    await p.waitForTimeout(4000)
    const t = await p.locator('body').innerText().catch(()=>'')
    for (const w of BANNED) if (t.includes(w)) hits.push(`${tag}/${name}: ${w}`)
    await ctx.close()
  }
  // 设置页各页签
  for (const [tab,name] of TABS) {
    const { ctx, p } = await open('http://localhost:5180', lang)
    await p.goto('http://localhost:5180/#/settings',{waitUntil:'domcontentloaded'})
    await p.waitForTimeout(3500)
    const tb = p.locator(`button:has-text("${tab}")`)
    for(let k=0;k<await tb.count();k++){ if(await tb.nth(k).isVisible().catch(()=>false)){ await tb.nth(k).click(); break } }
    await p.waitForTimeout(3800)
    const t = await p.locator('body').innerText().catch(()=>'')
    for (const w of BANNED) if (t.includes(w)) hits.push(`${tag}/${name}: ${w}`)
    await ctx.close()
  }
}
await b.close()
if (!hits.length) console.log('✓ 例外禁用词在 3 语 × 8 个页面上全部 0 命中')
else { console.log('⚠ 命中:'); hits.forEach(h=>console.log('  ', h)) }
