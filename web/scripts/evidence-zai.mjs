/**
 * The zai round's visual evidence builder (fix-report-overview gates):
 * loads the demo SPA (vite dev on :5173, proxies :8670) and captures
 * the gate frames into the change's evidence folder:
 *   - the overview (donut + stat row) at 1440, both themes
 *   - the report's filter cluster + hierarchy row (the order menu) at 1440
 *   - the status row at 390 and 320 (the name ladder)
 * Plus the RELOAD TIMING PROOF: the report view's second load must
 * land < 300ms (the SWR cache serves the frozen data instantly).
 */
import { chromium } from '@playwright/test'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.ZAI_BASE ?? 'http://127.0.0.1:5173'
const RUN = process.env.ZAI_RUN ?? 'run_01M8214YK81J2HNC4KRTRJBG94'
const OUT = join(import.meta.dirname, '..', 'openspec', 'changes', 'fix-report-overview', 'evidence', 'zai')
mkdirSync(OUT, { recursive: true })

const browser = await chromium.launch()

async function shot(name, width, height, theme, fn) {
  const ctx = await browser.newContext({ viewport: { width, height }, colorScheme: 'no-preference' })
  const page = await ctx.newPage()
  await page.addInitScript((t) => localStorage.setItem('theme', t), theme)
  await fn(page)
  await page.screenshot({ path: join(OUT, name), fullPage: false })
  await ctx.close()
  console.log('captured', name)
}

// the overview landing (desktop; the mobile tier routes to the report)
await shot(`overview-1440-${'light'}.png`, 1440, 900, 'light', async (p) => {
  await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}`, { waitUntil: 'domcontentloaded' })
  await p.waitForSelector('.ov-summary .tor-status-counts', { timeout: 15000 })
  await p.waitForTimeout(900) // the draw sweep + the ladder settle
})
await shot('overview-1440-dark.png', 1440, 900, 'dark', async (p) => {
  await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}`, { waitUntil: 'domcontentloaded' })
  await p.waitForSelector('.ov-summary .tor-status-counts', { timeout: 15000 })
  await p.waitForTimeout(900)
})

// the report: filter cluster + hierarchy row (the order menu), both themes
for (const theme of ['light', 'dark']) {
  await shot(`report-1440-${theme}.png`, 1440, 900, theme, async (p) => {
    await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
    await p.waitForSelector('.rp-statusrow', { timeout: 15000 })
    await p.waitForSelector('.tree-head-tools .rp-sortbtn', { timeout: 15000 })
    await p.waitForTimeout(900)
  })
}

// the ladder frames: 390 + 320 (the report owns mobile)
for (const w of [390, 320]) {
  await shot(`report-${w}-light.png`, w, 844, 'light', async (p) => {
    await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
    await p.waitForSelector('.rp-statusrow', { timeout: 15000 })
    await p.waitForTimeout(900)
    // the status row pinned to the top of the viewport for a clean frame
    await p.evaluate(() => document.querySelector('.rp-statusrow')?.scrollIntoView({ block: 'center' }))
  })
}

// ── THE RELOAD TIMING PROOF (the second load < 300ms) ──────────────
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await ctx.newPage()
await page.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.rp-statusrow', { timeout: 15000 })
await page.waitForTimeout(1200) // let the SWR cache fill + the bg revalidate settle
// a fresh page in the SAME context = the sessionStorage + HTTP caches
// survive — the reload scenario
const page2 = await ctx.newPage()
await page2.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
await page2.waitForSelector('.rp-statusrow', { timeout: 15000 })
// the RELOAD itself: navigation to status-row-painted, and the frozen
// data reads behind it (the HTTP cache answers from max-age, the SWR
// store from sessionStorage — no server round trip either way)
const tReload0 = Date.now()
await page2.reload({ waitUntil: 'domcontentloaded' })
await page2.waitForSelector('.rp-statusrow', { timeout: 15000 })
const reloadPaintMs = Date.now() - tReload0
const timings = await page2.evaluate(async (run) => {
  const t0 = performance.now()
  await fetch(`/api/v1/projects/demo/testruns/${run}`).then((r) => r.json())
  const tDetail = performance.now() - t0
  const t1 = performance.now()
  const results = await fetch(`/api/v1/projects/demo/testruns/${run}/results?limit=500`).then((r) => r.json())
  const tResults = performance.now() - t1
  return {
    reloadPaintMs: undefined,
    tDetailMs: Math.round(tDetail),
    tResultsMs: Math.round(tResults),
    resultsCount: results?.data?.length ?? -1,
    stored: Object.keys(sessionStorage).filter((k) => k.startsWith('tor.rc.')).length,
  }
}, RUN)
timings.reloadPaintMs = reloadPaintMs
writeFileSync(join(OUT, 'reload-timing.json'), JSON.stringify(timings, null, 2))
console.log('reload timing:', JSON.stringify(timings))
await ctx.close()

await browser.close()
console.log('done ->', OUT)
