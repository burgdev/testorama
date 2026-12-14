/**
 * Lane fix-run-totals-design — captures: the totals surfaces (ours) +
 * the awesome summary widget (the parity oracle). Evidence for the
 * design pass and the milestone report; not a test.
 *
 * Usage: node .lane-capture.mjs [stamp]
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_BASE ?? 'http://127.0.0.1:5174'
const stamp = process.argv[2] ?? 'after'
const outDir = join(process.cwd(), '..', '.parity', 'run-totals', stamp)
mkdirSync(outDir, { recursive: true })

// the failure-rich nightly run (same run everywhere — the pair law)
const list = await (await fetch(`${base}/api/v1/projects/demo/testruns?limit=100`)).json()
const run = list.data.find((r) => r.externalRef === 'ci-nightly#1') ?? list.data[0]
console.log('run:', run.externalRef, run.id, JSON.stringify(run.counters))

const browser = await chromium.launch()

async function shot(name, url, { theme, width = 1440, height = 1000, clip, before, waitSel } = {}) {
  const ctx = await browser.newContext({ viewport: { width, height }, deviceScaleFactor: 2 })
  const page = await ctx.newPage()
  // BOTH keys: the app reads testorama.theme, the embedded awesome
  // viewer reads the mirrored 'theme' (useTheme writes it at runtime)
  if (theme) {
    await page.addInitScript(
      (t) => {
        localStorage.setItem('theme', t)
        localStorage.setItem('testorama.theme', t)
      },
      theme,
    )
  }
  await page.goto(base + url, { waitUntil: waitSel ? 'domcontentloaded' : 'networkidle' })
  if (waitSel) {
    await page.waitForSelector(waitSel, { timeout: 30000 })
    await page.waitForTimeout(1200)
  } else {
    await page.waitForTimeout(600)
  }
  if (before) await before(page)
  await page.screenshot({ path: join(outDir, `${name}-${theme ?? 'x'}.png`), clip })
  await ctx.close()
  console.log('captured', name, theme)
}

const expandFirst = async (page) => {
  await page.locator('.ghead').first().click()
  await page.waitForTimeout(800)
}

// 1. OUR run overview (report overview pane — RunOverviewView embedded)
await shot('ours-overview', `/projects/demo/testruns/${run.id}/report/`, {
  theme: 'light',
  waitSel: '[data-testid="report-overview-pane"] .ov-summary',
})
await shot('ours-overview', `/projects/demo/testruns/${run.id}/report/`, {
  theme: 'dark',
  waitSel: '[data-testid="report-overview-pane"] .ov-summary',
})

// the report's Summary tab (the CounterBar is gone — counts render once)
await shot('report-summary', `/projects/demo/testruns/${run.id}/report/`, {
  theme: 'light',
  waitSel: '[data-testid="pane-panel-summary"]',
})
await shot('report-summary', `/projects/demo/testruns/${run.id}/report/`, {
  theme: 'dark',
  waitSel: '[data-testid="pane-panel-summary"]',
})

// 2. OUR testruns list (the Run totals column), grouped by verdict —
//    one group expanded (the collapsed/expanded states of the brief)
await shot('ours-runs-grouped', `/projects/demo/testruns?group_by=verdict`, {
  theme: 'light',
  before: expandFirst,
})
await shot('ours-runs-grouped', `/projects/demo/testruns?group_by=verdict`, {
  theme: 'dark',
  before: expandFirst,
})

// zoom: the first rows of the flat list (the counters cell)
await shot('ours-runs-flat-cells', `/projects/demo/testruns`, {
  theme: 'light',
  clip: { x: 700, y: 220, width: 740, height: 400 },
})
await shot('ours-runs-flat-cells', `/projects/demo/testruns`, {
  theme: 'dark',
  clip: { x: 700, y: 220, width: 740, height: 400 },
})

// the other hosts: space aggregate + the projects list (Results column)
await shot('space', `/spaces/testing`, { theme: 'light' })
await shot('space', `/spaces/testing`, { theme: 'dark' })
await shot('dashboard-list', `/projects`, { theme: 'light' })
await shot('dashboard-list', `/projects`, { theme: 'dark' })

// 3. AWESOME (the oracle) — same run, its summary widget / totals
await shot('awesome-overview', `/testruns/${run.id}/report/awesome/`, { theme: 'light' })
await shot('awesome-overview', `/testruns/${run.id}/report/awesome/`, { theme: 'dark' })

await browser.close()
console.log('done →', outDir)
