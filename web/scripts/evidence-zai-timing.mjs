/**
 * The reload-timing proof against a server built from THIS tree
 * (ZAI_BASE e.g. http://127.0.0.1:5174 proxying my :8690 build):
 * first load fills the SWR store (the server stamps the finished-run
 * max-age), the second load in the same session must answer the data
 * reads < 300ms and the store must be non-empty.
 */
import { chromium } from '@playwright/test'
import { writeFileSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.ZAI_BASE ?? 'http://127.0.0.1:5174'
const RUN = process.env.ZAI_RUN ?? 'run_01M82B6YX52J28W79PPMHGTJ4S'
const OUT = join(import.meta.dirname, '..', 'openspec', 'changes', 'fix-report-overview', 'evidence', 'zai')

const browser = await chromium.launch()
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await ctx.newPage()
await page.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.rp-statusrow', { timeout: 20000 })
await page.waitForTimeout(1500) // the SWR store fills + the bg revalidate settles

// the reload: same session, sessionStorage + the HTTP cache survive
const t0 = Date.now()
await page.reload({ waitUntil: 'domcontentloaded' })
await page.waitForSelector('.rp-statusrow', { timeout: 20000 })
const paintMs = Date.now() - t0

const data = await page.evaluate(async (run) => {
  const t1 = performance.now()
  await fetch(`/api/v1/projects/demo/testruns/${run}`).then((r) => r.json())
  const tDetail = performance.now() - t1
  const t2 = performance.now()
  const results = await fetch(`/api/v1/projects/demo/testruns/${run}/results?limit=500`).then((r) => r.json())
  const tResults = performance.now() - t2
  return {
    tDetailMs: +tDetail.toFixed(1),
    tResultsMs: +tResults.toFixed(1),
    resultsCount: results?.data?.length ?? -1,
    swrEntries: Object.keys(sessionStorage).filter((k) => k.startsWith('tor.rc.')).length,
  }
}, RUN)

const timings = { reloadPaintMs: paintMs, secondLoadUnder300: data.tDetailMs + data.tResultsMs < 300, ...data }
writeFileSync(join(OUT, 'reload-timing.json'), JSON.stringify(timings, null, 2))
console.log(JSON.stringify(timings))
await browser.close()
