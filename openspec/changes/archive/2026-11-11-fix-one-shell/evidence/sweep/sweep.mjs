import { createRequire } from 'node:module'
import fs from 'node:fs'
const require = createRequire('/home/tobias/.paseo/worktrees/1wyrlnju/hapless-chipmunk/web/package.json')
const { chromium } = require('@playwright/test')
const B = 'http://127.0.0.1:8891'
// id DISCOVERY (the scratch DB reseeds with fresh ULIDs per journey-clean,
// so pinned ids rot): the first finished run with results, its first
// non-passed case, and a defect seeded for the sweep (POST is
// idempotent enough — a second run reuses the open one)
const j = (u) => fetch(B + u).then((r) => r.json())
const runs = (await j('/api/v1/projects/demo/testruns?limit=100')).data
const RUN = runs.find((r) => r.counters.total > 0 && r.lifecycle === 'finished').id
const results = (await j(`/api/v1/projects/demo/testruns/${RUN}/results?limit=20`)).data
const TC = results.find((r) => r.status !== 'passed').caseId
let DEF = (await j('/api/v1/projects/demo/defects?limit=1')).data[0]?.id
if (!DEF) {
  DEF = (await fetch(`${B}/api/v1/projects/demo/defects`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ title: 'RuntimeError: payment gateway timeout on retry', category: 'product', cases: [TC], note: 'seeded for the fix-one-shell sweep' }),
  }).then((r) => r.json())).data.id
}
console.log('sweep ids', { RUN, DEF, TC })
const routes = {
  landing: '/', projects: '/projects', dashboards: '/projects/demo/dashboards', dashManage: '/projects/demo/dashboards/manage',
  runs: '/projects/demo/testruns', run: `/projects/demo/testruns/${RUN}`, report: `/projects/demo/testruns/${RUN}/report`,
  compare: `/projects/demo/testruns/${RUN}/compare`, cases: '/projects/demo/testcases', case: `/projects/demo/testcases/${TC}`,
  defects: '/projects/demo/defects', defect: `/projects/demo/defects/${DEF}`, milestones: '/projects/demo/milestones',
  settings: '/settings', storage: '/storage', login: '/login', notfound: '/projects/demo/nope', badrun: '/projects/demo/testruns/run_bogus',
  emptyproj: '/projects/mobile/defects',
}
const only = process.argv[2] ? process.argv[2].split(',') : Object.keys(routes)
const auditFn = () => {
  const lum = (c) => { const m = c.match(/[\d.]+/g); if (!m) return null; const [r, g, b] = m.slice(0, 3).map(Number).map(v => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4 }); return { L: 0.2126 * r + 0.7152 * g + 0.0722 * b, a: m[3] === undefined ? 1 : +m[3] } }
  const bgOf = (e) => { while (e) { const c = getComputedStyle(e).backgroundColor; const l = lum(c); if (l && l.a > 0.9) return l.L; e = e.parentElement } return 1 }
  const r = { url: location.pathname, title: document.title }
  r.h = [...document.querySelectorAll('h1,h2,h3')].filter(h => h.offsetParent).map(h => h.tagName + ':' + h.textContent.trim().slice(0, 40)).slice(0, 12)
  r.h1count = [...document.querySelectorAll('h1')].filter(h => h.offsetParent).length
  r.landmarks = [...document.querySelectorAll('main,nav,header,aside,[role=main],[role=navigation],[role=banner]')].map(e => e.tagName.toLowerCase() + (e.getAttribute('aria-label') ? '[' + e.getAttribute('aria-label') + ']' : ''))
  r.skipLink = [...document.querySelectorAll('a[href^="#"]')].map(a => a.textContent.trim()).filter(t => /skip/i.test(t))
  const unl = [...document.querySelectorAll('button,a[href],[role=button],[role=tab],[role=link]')].filter(e => e.offsetParent && !(e.textContent.trim() || e.getAttribute('aria-label') || e.getAttribute('title') || e.getAttribute('aria-labelledby')))
  r.unlabeled = unl.length; r.unlabeledSample = unl.slice(0, 4).map(e => e.outerHTML.slice(0, 140))
  r.unlabeledInputs = [...document.querySelectorAll('input,select,textarea')].filter(e => e.offsetParent && e.type !== 'hidden' && !(e.labels && e.labels.length) && !e.getAttribute('aria-label') && !e.getAttribute('aria-labelledby') && !e.getAttribute('title')).map(e => e.outerHTML.slice(0, 120)).slice(0, 5)
  const small = {}; const lowc = []
  document.querySelectorAll('body *').forEach(e => {
    if (!e.offsetParent && getComputedStyle(e).position !== 'fixed') return
    const t = [...e.childNodes].filter(n => n.nodeType === 3).map(n => n.textContent.trim()).join('').trim(); if (!t) return
    const cs = getComputedStyle(e); if (cs.visibility === 'hidden' || +cs.opacity === 0) return
    const fs = parseFloat(cs.fontSize); if (fs < 12) { (small[fs] ||= []).push(t.slice(0, 22)) }
    const fg = lum(cs.color); if (!fg) return; const bL = bgOf(e); const fL = fg.L
    const cr = (Math.max(fL, bL) + 0.05) / (Math.min(fL, bL) + 0.05)
    const large = fs >= 24 || (fs >= 18.66 && +cs.fontWeight >= 700)
    if (cr < (large ? 3 : 4.5) && fg.a > 0.9 && !e.closest('[aria-hidden=true],[disabled],.n-button--disabled')) lowc.push(`${cr.toFixed(2)} ${fs}px "${t.slice(0, 30)}" ${cs.color}`)
  })
  r.small = Object.fromEntries(Object.entries(small).map(([k, v]) => [k + 'px', v.length + ': ' + [...new Set(v)].slice(0, 8).join(' | ')]))
  r.lowContrast = [...new Set(lowc)].slice(0, 12); r.lowContrastCount = lowc.length
  r.hscroll = document.documentElement.scrollWidth > innerWidth + 1
  r.wideEls = [...document.querySelectorAll('body *')].filter(e => { const b = e.getBoundingClientRect(); return b.right > innerWidth + 2 && b.width > 0 && getComputedStyle(e).position !== 'fixed' }).slice(0, 4).map(e => e.tagName + '.' + [...e.classList].slice(0, 2).join('.') + ' r=' + Math.round(e.getBoundingClientRect().right))
  r.smallTargets = [...document.querySelectorAll('button,a[href],[role=button],input,[role=tab]')].filter(e => { const b = e.getBoundingClientRect(); return e.offsetParent && b.width > 0 && (b.width < 24 || b.height < 24) }).length
  return r
}
const browser = await chromium.launch()
const out = {}
const variants = (process.env.V || 'light1440,dark1440,light375').split(',')
for (const v of variants) {
  const dark = v.startsWith('dark'); const w = +v.replace(/\D/g, '')
  const ctx = await browser.newContext({ viewport: { width: w, height: w < 500 ? 812 : 900 }, colorScheme: dark ? 'dark' : 'light', bypassCSP: true, deviceScaleFactor: 1 })
  const page = await ctx.newPage()
  const errs = []; page.on('pageerror', e => errs.push(e.message.slice(0, 150))); page.on('console', m => { if (m.type() === 'error') errs.push(m.text().slice(0, 150)) })
  for (const k of only) {
    errs.length = 0
    try { await page.goto(B + routes[k], { waitUntil: 'networkidle', timeout: 20000 }) } catch (e) { errs.push('goto ' + e.message.slice(0, 80)) }
    await page.waitForTimeout(800)
    await page.screenshot({ path: `openspec/changes/fix-one-shell/evidence/sweep/${k}-${v}.png` })
    const a = await page.evaluate(auditFn)
    a.errors = [...errs]
    if (v === 'light1440') {
      // keyboard walk: 12 tabs
      await page.mouse.click(1, 1).catch(() => {})
      await page.evaluate(() => document.activeElement && document.activeElement.blur())
      const tabs = []
      for (let i = 0; i < 14; i++) {
        await page.keyboard.press('Tab')
        tabs.push(await page.evaluate(() => { const e = document.activeElement; if (!e || e === document.body) return 'BODY'; const cs = getComputedStyle(e); const vis = (cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) > 0) || cs.boxShadow !== 'none'; return (vis ? '' : '!NOFOCUS ') + e.tagName.toLowerCase() + ':' + (e.getAttribute('aria-label') || e.textContent.trim()).slice(0, 24) }))
      }
      a.tabWalk = tabs
    }
    out[`${k}@${v}`] = a
  }
  await ctx.close()
}
await browser.close()
fs.writeFileSync('openspec/changes/fix-one-shell/evidence/sweep/out.json', JSON.stringify(out, null, 1))
console.log('done', Object.keys(out).length)
