#!/usr/bin/env node
/**
 * 全矩阵比对:一次启动浏览器,按 (语言 × 主题 × 宽度 × 页面) 逐组跑 compare.mjs 的同一套逻辑。
 *
 * 为什么单独写:compare.mjs 每次调用都要重新启动 Chromium、重新登录两侧,单组约 3 分钟。
 * 矩阵有 12 组以上,逐条调太慢。这里复用同一个浏览器实例,只在每个组合里新建 context。
 *
 * 用法(必须先起好 main dev 与上游基准,见 UI-ALIGN「比对方法」):
 *   node panel/docs/ui-align/matrix.mjs --pages "#/settings,#/proxies" --login 1111
 * 输出:每组一行结论(diff 数 / JS 错误数 / h2+h3 数),异常组标 ⚠。
 */
import { chromium } from 'playwright'

const CHROME =
  process.env.UI_ALIGN_CHROME ||
  'C:/Users/admin/.office-raccoon/agent/browsers/chromium-1226/chrome-win64/chrome.exe'

function arg(name, def = '') {
  const i = process.argv.indexOf('--' + name)
  return i > 0 && process.argv[i + 1] ? process.argv[i + 1] : def
}

const MAIN = arg('main', 'http://localhost:5180')
const BASE = arg('base', 'http://127.0.0.1:8802')
const LOGIN = arg('login', '1111')
const PAGES = arg('pages', '#/settings').split(',').map((s) => s.trim()).filter(Boolean)
const LANGS = arg('langs', 'zh,zh-tw,en').split(',')
const THEMES = arg('themes', 'light,dark').split(',')
const WIDTHS = arg('widths', '1440,420').split(',').map(Number)
// 可选:每个页面落地后再点的页签(按页面路由给),格式 "#/settings=后端设置"
const CLICKS = Object.fromEntries(
  arg('clicks', '#/settings=后端设置')
    .split(',')
    .map((s) => s.split('='))
    .filter((x) => x.length === 2),
)

const LANG_MAP = { zh: 'zh-CN', 'zh-tw': 'zh-TW', en: 'en-US' }

async function login(page, origin) {
  await page.goto(origin + '/#/login', { waitUntil: 'domcontentloaded' })
  const input = page.locator('input[type=password], input.input, .input input')
  try {
    await input.first().waitFor({ state: 'visible', timeout: 20000 })
  } catch {
    return
  }
  await input.first().fill(LOGIN)
  // 登录按钮的定位:先找真正提交表单的 submit;没有就按三语文案找。
  // **不能**退化成「点第一个 button」——繁体 / 英文下第一个 button 往往不是登录按钮,
  // 点完还停在登录页,后续所有比对都变成「抓登录页」(2026-11-29 踩到:zh-tw 组
  // submit 数为 0,h2+h3 恒为 0,误以为页面渲染坏了)。
  const submit = page.locator('button[type=submit], form button[type=submit]')
  let btn = (await submit.count()) ? submit.first() : null
  if (!btn) {
    const byText = page.locator(
      'button:has-text("登录"), button:has-text("登入"), button:has-text("Login"), button:has-text("Log in")',
    )
    if (await byText.count()) btn = byText.first()
  }
  if (!btn) throw new Error('找不到登录按钮(submit 与三语文案都没匹配到)')
  await btn.click()
  for (let i = 0; i < 20; i++) {
    await page.waitForTimeout(400)
    if (!/#\/login/.test(page.url())) break
  }
  // 还停在登录页 = 没登上,后续抓到的都是登录页,必须当场失败而不是产出「0 差异」
  if (/#\/login/.test(page.url())) {
    throw new Error('登录失败,仍停留在登录页')
  }
}

// 抓一份「可见文本集合 + 关键结构计数」用于粗比对(细比对仍以 compare.mjs 为准)
// 注意:不要用 h2/h3 数量判断「有没有渲染」——这个面板的卡片标题不是 h2/h3 标签,
// 设置页正常渲染时 h2+h3 也是 0(2026-11-29 踩到:h2h3 判据把正常页误判成「未渲染」,
// 反而把真正的差异掩盖了)。改用「规范化文本条数」。
const EXTRACT = () => {
  const norm = (s) =>
    (s || '')
      .replace(/\s+/g, ' ')
      .replace(/-?\d+(\.\d+)?\s*(%|ms|MB|GB|kB|B|Mbps|分钟|小时|秒)/g, '{NUM}')
      .replace(/\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2})?Z?\b/g, '{TS}')
      .replace(/\b\d+(\.\d+)?\b/g, '{N}')
      .trim()
  const texts = []
  document.querySelectorAll('body *').forEach((e) => {
    if (e.children.length) return
    const t = norm(e.textContent)
    if (t && t.length < 120) texts.push(t)
  })
  return {
    texts,
    heads: document.querySelectorAll('h2,h3').length,
    tabs: Array.from(document.querySelectorAll('[role=tab]')).map((e) => norm(e.innerText)),
    cards: document.querySelectorAll('.card').length,
  }
}

async function grab(browser, origin, route, lang, theme, width, click) {
  const ctx = await browser.newContext({
    viewport: { width, height: 900 },
    locale: LANG_MAP[lang] || 'zh-CN',
    // 禁用 service worker:上游 dist 带 PWA,sw 会把上一次的语言/主题缓存下来,
    // 连续跑多组时后一组会读到前一组的状态(2026-11-29 踩到:窄屏繁体组上游渲染成英文)。
    serviceWorkers: 'block',
  })
  const page = await ctx.newPage()
  const jsErrors = []
  page.on('pageerror', (e) => jsErrors.push(e.message.slice(0, 90)))
  await login(page, origin)
  await page.waitForLoadState('networkidle', { timeout: 12000 }).catch(() => {})
  await page.waitForTimeout(600)
  await page.evaluate(
    ({ lang, theme }) => {
      localStorage.setItem('config/language', lang)
      localStorage.setItem('config/theme-mode', theme)
    },
    { lang: LANG_MAP[lang] || lang, theme },
  )
  // 语言 / 主题写进 localStorage 后导航到目标路由。
  // 用 goto 而不是 reload:reload 会重走初始化、把 hash 打回默认页。
  await page.goto(origin + route, { waitUntil: 'domcontentloaded' })
  await page.waitForTimeout(2800)
  if (/#\/login/.test(page.url())) {
    throw new Error('会话失效,被重定向到登录页')
  }
  if (click) {
    const tabs = page.locator(`button:has-text("${click}"), a:has-text("${click}")`)
    const n = await tabs.count()
    for (let i = 0; i < n; i++) {
      if (await tabs.nth(i).isVisible().catch(() => false)) {
        await tabs.nth(i).click()
        break
      }
    }
    await page.waitForTimeout(2600)
  }
  const data = await page.evaluate(EXTRACT)
  const url = page.url()
  // 语言生效校验:读回 localStorage,并确认页面上真的出现了该语言的锚点词。
  // 不校这个的话,「上游是繁体、main 是英文」会被当成 63 条内容差异报出来,
  // 而那只是两边语言没设一致(2026-11-29 踩到)。
  const langState = await page.evaluate(() => ({
    stored: localStorage.getItem('config/language'),
    text: (document.body.innerText || '').slice(0, 20000),
  }))
  await ctx.close()
  return { ...data, url, jsErrors, langState }
}

const browser = await chromium.launch({ executablePath: CHROME })
const rows = []
for (const route of PAGES) {
  const click = CLICKS[route] || ''
  for (const lang of LANGS) {
    for (const theme of THEMES) {
      for (const width of WIDTHS) {
        let b = null
        let m = null
        try {
          b = await grab(browser, BASE, route, lang, theme, width, click)
          m = await grab(browser, MAIN, route, lang, theme, width, click)
        } catch (e) {
          rows.push({ route, lang, theme, width, err: String(e).slice(0, 80) })
          continue
        }
        // 路由必须一致,否则作废
        const hb = b.url.slice(b.url.indexOf('#'))
        const hm = m.url.slice(m.url.indexOf('#'))
        if (hb !== hm) {
          rows.push({ route, lang, theme, width, err: `路由不一致 base=${hb} main=${hm}` })
          continue
        }
        // 有效性别:两边都得真渲染出内容。否则「0 差异」是假象。
        // 判据用文本条数,不用 h2/h3 数量(这个面板的卡片标题不是 h2/h3,正常渲染时也是 0)。
        if (b.texts.length < 30 || m.texts.length < 30) {
          rows.push({
            route,
            lang,
            theme,
            width,
            err: `文本过少(上${b.texts.length}/main${m.texts.length}),疑似未渲染`,
          })
          continue
        }
        // 两侧文本量差太多,说明有一边渲染不完整(不是内容差异,而是渲染失败)
        const ratio = Math.min(b.texts.length, m.texts.length) / Math.max(b.texts.length, m.texts.length)
        if (ratio < 0.5) {
          rows.push({
            route,
            lang,
            theme,
            width,
            err: `两侧文本量相差过大(上${b.texts.length}/main${m.texts.length}),疑似一边未渲染完`,
          })
          continue
        }
        // 两侧语言必须一致,否则内容差异全是「翻译不同」而不是界面差异。
        // 锚点要选「只在该页面出现、且三语各不相同」的词:
        //   设置页用「面板语言」这一项的标签;其它页面用导航项。
        // (之前用 'Settings'/'Subscriptions' 太宽松,上游渲染成繁体也能通过校验。)
        // 用概览区的「CPU 总负载」这类三语差异明显的词做锚点,比导航项更严格:
        // 导航项在页面里会出现两份(桌面 + 移动抽屉),其中一份可能残留上一组的语言,
        // 于是「上游渲染成简体」也能通过校验(2026-11-29 代理页 zh-tw 组踩到)。
        const NAV = {
          zh: ['CPU 总负载', '进站速率'],
          'zh-tw': ['CPU 總負載', '進站速率'],
          en: ['Total CPU usage', 'Inbound speed'],
        }
        const NAV_NARROW = {
          zh: ['概览', '设置'],
          'zh-tw': ['概覽', '設定'],
          en: ['Overview', 'Settings'],
        }
        const SETTINGS_ONLY = {
          zh: ['面板语言'],
          'zh-tw': ['面板語言'],
          en: ['Language'],
        }
        // 窄屏(420)下概览区可能不在视口内、锚点命中不到,这时退回用导航项。
        const langMark =
          (route.includes('/settings') ? SETTINGS_ONLY : width <= 480 ? NAV_NARROW : NAV)[lang]
        const looksRight = (x) => langMark.some((m) => x.langState.text.includes(m))
        if (!looksRight(b) || !looksRight(m)) {
          rows.push({
            route,
            lang,
            theme,
            width,
            err: `语言没设一致(上游 stored=${b.langState.stored} / main stored=${m.langState.stored}),比对作废`,
          })
          continue
        }
        const sb = new Set(b.texts)
        const sm = new Set(m.texts)
        const onlyBase = [...sb].filter((x) => !sm.has(x))
        const onlyMain = [...sm].filter((x) => !sb.has(x))
        rows.push({
          route,
          lang,
          theme,
          width,
          onlyBase: onlyBase.length,
          onlyMain: onlyMain.length,
          textsBase: b.texts.length,
          textsMain: m.texts.length,
          jsErrBase: b.jsErrors.length,
          jsErrMainText: m.jsErrors.slice(0, 2),
          jsErrMain: m.jsErrors.length,
          sampleBase: onlyBase.slice(0, 3),
          sampleMain: onlyMain.slice(0, 3),
        })
      }
    }
  }
}
await browser.close()

console.log('route | lang | theme | width | 上游独有 | main独有 | 文本条数(上/main) | JS错误(上/main)')
for (const r of rows) {
  if (r.err) {
    console.log(`⚠ ${r.route} | ${r.lang} | ${r.theme} | ${r.width} | ${r.err}`)
    continue
  }
  const flag = r.onlyMain > 0 || r.jsErrMain > 0 || false ? ' ⚠' : ''
  console.log(
    `${r.route} | ${r.lang} | ${r.theme} | ${r.width} | ${r.onlyBase} | ${r.onlyMain} | ${r.textsBase}/${r.textsMain} | ${r.jsErrBase}/${r.jsErrMain}${flag}`,
  )
  if (r.onlyMain) console.log('    main 独有示例:', JSON.stringify(r.sampleMain))
  if (r.jsErrMainText && r.jsErrMainText.length) console.log('    main JS 错误:', JSON.stringify(r.jsErrMainText))
  if (r.onlyBase) console.log('    上游独有示例:', JSON.stringify(r.sampleBase))
}