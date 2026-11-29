import { chromium } from 'playwright'
const CH='C:/Users/admin/.office-raccoon/agent/browsers/chromium-1226/chrome-win64/chrome.exe'
const TAB = process.argv[2] || '订阅管理'
const LANG_RAW = process.argv[3] || 'zh-CN'
const LANG = ({'zh':'zh-CN','zh-cn':'zh-CN','zh-tw':'zh-TW','zh-TW':'zh-TW','en':'en-US','en-us':'en-US','en-US':'en-US'})[LANG_RAW.toLowerCase()] || LANG_RAW
const THEME = process.argv[4] || 'light'
const W = Number(process.argv[5] || 1440)
const b = await chromium.launch({ executablePath: CH })
const norm = (s)=> (s||'').replace(/\s+/g,' ')
  .replace(/-?\d+(\.\d+)?\s*(%|ms|MB|GB|kB|B|Mbps|分钟|小时|秒)/g,'{NUM}')
  .replace(/\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2})?Z?\b/g,'{TS}')
  .replace(/\b\d+(\.\d+)?\b/g,'{N}').trim()
async function grab(origin){
  const ctx = await b.newContext({ viewport:{width:W,height:1000}, locale:LANG, serviceWorkers:'block' })
  const p = await ctx.newPage()
  const jsErr=[]; p.on('pageerror',e=>jsErr.push(e.message.slice(0,80)))
  await p.goto(origin+'/#/login',{waitUntil:'domcontentloaded'})
  const i=p.locator('input[type=password], input.input, .input input')
  await i.first().waitFor({state:'visible',timeout:20000}).catch(()=>{})
  await i.first().fill('1111')
  const sub=p.locator('button[type=submit], form button[type=submit]')
  let btn=null
  if(await sub.count()) btn=sub.first()
  else { const t=p.locator('button:has-text("登录"),button:has-text("登入"),button:has-text("Login")'); if(await t.count()) btn=t.first() }
  await btn.click(); await p.waitForTimeout(3000)
  // 语言/主题写两次:登录后 SPA 会从服务端 storage 读回一次并可能覆盖,
  // 先写一次、等它读完再写一次,并在导航后再确认(2026-11-29:只写一次时上游渲染成英文)
  await p.evaluate(({l,t})=>{ localStorage.setItem('config/language',l); localStorage.setItem('config/theme-mode',t) }, {l:LANG,t:THEME})
  await p.waitForTimeout(1500)
  await p.evaluate(({l,t})=>{ localStorage.setItem('config/language',l); localStorage.setItem('config/theme-mode',t) }, {l:LANG,t:THEME})
  await p.goto(origin+'/#/settings',{waitUntil:'domcontentloaded'})
  await p.waitForTimeout(1200)
  await p.evaluate(({l,t})=>{ localStorage.setItem('config/language',l); localStorage.setItem('config/theme-mode',t) }, {l:LANG,t:THEME})
  await p.reload({waitUntil:'domcontentloaded'})
  await p.waitForTimeout(4000)
  const tab=p.locator(`button:has-text("${TAB}")`)
  let clicked=false
  for(let k=0;k<await tab.count();k++){ if(await tab.nth(k).isVisible().catch(()=>false)){ await tab.nth(k).click(); clicked=true; break } }
  await p.waitForTimeout(4000)
  const arr = await p.evaluate((fn)=>{
    const nf = new Function('s','return ('+fn+')(s)')
    const out=[]
    document.querySelectorAll('body *').forEach(e=>{
      if(e.children.length) return
      const t=nf(e.textContent)
      if(t && t.length<120) out.push(t)
    })
    return out
  }, norm.toString())
  const url=p.url()
  await ctx.close()
  return { arr, clicked, url, jsErr:jsErr.length }
}
const up=await grab('http://localhost:8802'), mn=await grab('http://localhost:5180')
const cnt=(a)=>{const m=new Map(); a.forEach(x=>m.set(x,(m.get(x)||0)+1)); return m}
const cu=cnt(up.arr), cm=cnt(mn.arr)
const onlyU=[...cu].filter(([k,v])=>v>(cm.get(k)||0)).map(([k])=>k)
const onlyM=[...cm].filter(([k,v])=>v>(cu.get(k)||0)).map(([k])=>k)
console.log(`${TAB} | ${LANG} | ${THEME} | ${W}`)
console.log(`  点击:${up.clicked}/${mn.clicked} | 文本:${up.arr.length}/${mn.arr.length} | JS错误:${up.jsErr}/${mn.jsErr}`)
console.log(`  上游独有(${onlyU.length}):`, JSON.stringify(onlyU.slice(0,20)))
console.log(`  main独有(${onlyM.length}):`, JSON.stringify(onlyM.slice(0,20)))
await b.close()
