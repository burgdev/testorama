/**
 * fix-meta-tab parity + evidence captures: OUR report vs the AWESOME
 * oracle, into .parity/meta-tab/ (gitignored — review evidence only,
 * regenerable). Pairs this lane owes:
 *
 *  1. ours-empty      the fresh live run (properties landed, ZERO
 *                     results): the panel must open on META — the
 *                     owner's "when I start an upload" state.
 *  2. ours-meta       the Meta panel itself (the MetadataSection
 *                     anatomy) on a resultful run, light + dark.
 *  3. awesome-meta    the oracle's metadata surface (a result detail's
 *                     Labels section) on the SAME run, light + dark.
 *
 * Proxies: run against the vite dev server (TOR_OURS, which proxies
 * /api + /testruns to the Go server) or the built SPA on the server.
 *
 * Usage: TOR_OURS=http://127.0.0.1:5397 TOR_AWESOME=http://127.0.0.1:8670 \
 *   node tests/journey/meta-tab-capture.mjs <emptyRunId> <fullRunId>
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const ours = process.env.TOR_OURS ?? 'http://127.0.0.1:5397'
const awesomeBase = process.env.TOR_AWESOME ?? 'http://127.0.0.1:8670'
const emptyRun = process.argv[2]
const fullRun = process.argv[3]
if (!emptyRun || !fullRun) {
  console.error('usage: meta-tab-capture.mjs <emptyRunId> <fullRunId>')
  process.exit(1)
}
const outDir = join(process.cwd(), '..', '.parity', 'meta-tab')
mkdirSync(outDir, { recursive: true })

const browser = await chromium.launch()
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await ctx.newPage()
const failed = []
page.on('response', (r) => { if (r.status() >= 400) failed.push(`${r.status()} ${r.url()}`) })

async function shoot(name, url, settle) {
  failed.length = 0
  // domcontentloaded, not networkidle: the report holds a live SSE
  // stream open (never idle); the settle step owns the wait
  await page.goto(url, { waitUntil: 'domcontentloaded' })
  await page.waitForLoadState('networkidle').catch(() => {})
  if (settle) await settle()
  await page.screenshot({ path: join(outDir, `${name}.png`), fullPage: false })
  console.log(`shot ${name} (failed responses: ${failed.length})`)
  for (const f of failed.slice(0, 5)) console.log('   !', f)
}

async function setTheme(theme) {
  // OUR reader key is testorama.theme (useTheme); 'theme' is the key
  // the awesome viewer bootstraps from (we only mirror into it) — set
  // BOTH so each surface renders the requested scheme at boot
  await page.evaluate((t) => {
    try {
      localStorage.setItem('testorama.theme', t)
      localStorage.setItem('theme', t)
    } catch { /* ignore */ }
  }, theme)
}

// 1. the fresh live run: the meta-first law (ours only — the oracle
//    404s a resultless run; that fact is the lane's recorded evidence)
for (const theme of ['light', 'dark']) {
  await setTheme(theme)
  await shoot(`ours-empty-${theme}`, `${ours}/spaces/general/projects/demo/testruns/${emptyRun}/report`, async () => {
    await page.waitForTimeout(1500)
    // PROVE the law: the Meta tab must be the selected one
    const sel = await page.getAttribute('[data-testid="pane-tab-meta"]', 'aria-selected')
    if (sel !== 'true') throw new Error(`fresh-run law broken: pane-tab-meta aria-selected=${sel}`)
  })
}

// 2 + 3. the metadata panel pair: ours' Meta tab vs the oracle's Labels
//    section, SAME run, both themes
for (const theme of ['light', 'dark']) {
  await setTheme(theme)
  await shoot(`ours-meta-${theme}`, `${ours}/spaces/general/projects/demo/testruns/${fullRun}/report`, async () => {
    await page.click('[data-testid="pane-tab-meta"]')
    await page.waitForTimeout(600)
    // the sectioned anatomy (overhaul-test-detail): Executor first,
    // Environments under it
    const sec = await page.locator('[data-testid="run-meta-executor"]').count()
    if (!sec) throw new Error('run-meta-executor did not render')
  })
  await shoot(`awesome-meta-${theme}`, `${awesomeBase}/testruns/${fullRun}/report/awesome/`, async () => {
    // open the failing result (rich labels: epic/feature/story/severity)
    await page.locator('text=test_checkout_total_is_summed').first().click()
    await page.waitForTimeout(1500)
    const labels = await page.locator('text=Labels').first().isVisible().catch(() => false)
    if (!labels) throw new Error('oracle Labels section did not render')
  })
}

await browser.close()
console.log(`done → ${outDir}`)
