/**
 * Lane fix-run-totals-design — the overview-surface scrollWidth sweep,
 * BOTH themes (the dispatch gate): the totals chip row must never grow
 * a document scrollbar or escape the viewport. Production build (the
 * demo binary), wide + the strict 390 mobile tier.
 *
 * Usage: node .lane-sweep.mjs
 */
import { chromium } from '@playwright/test'

const base = process.env.TOR_BASE ?? 'http://127.0.0.1:8670'

const list = await (await fetch(`${base}/api/v1/projects/demo/testruns?limit=100`)).json()
const run = list.data.find((r) => r.externalRef === 'ci-nightly#1')

const SURFACES = [
  { name: 'runs-flat', path: `/projects/demo/testruns` },
  { name: 'runs-grouped', path: `/projects/demo/testruns?group_by=verdict` },
  { name: 'report-overview', path: `/projects/demo/testruns/${run.id}/report/`, waitSel: '[data-testid="report-overview-pane"] .ov-summary' },
  { name: 'projects-list', path: `/projects`, storage: { 'tor-projects-view': 'list' } },
]

const browser = await chromium.launch()
let failed = 0

for (const theme of ['light', 'dark']) {
  for (const width of [1440, 1023, 390]) {
    for (const s of SURFACES) {
      const ctx = await browser.newContext({ viewport: { width, height: 900 } })
      const page = await ctx.newPage()
      await page.addInitScript(
        (t, extra) => {
          localStorage.setItem('theme', t)
          localStorage.setItem('testorama.theme', t)
          for (const [k, v] of Object.entries(extra ?? {})) localStorage.setItem(k, v)
        },
        theme,
        s.storage ?? {},
      )
      await page.goto(base + s.path, { waitUntil: 'domcontentloaded' })
      if (s.waitSel) {
        try {
          await page.waitForSelector(s.waitSel, { timeout: 8000 })
        } catch {
          // at the compact tiers the overview pane is behind the
          // Overview button — the shell itself is the sweep surface
          await page.waitForSelector('[data-testid="pane-tab-summary"], .rp-browser', { timeout: 8000 }).catch(() => {})
        }
        await page.waitForTimeout(800)
      } else {
        await page.waitForTimeout(1500)
      }
      const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
      const ok = docSW <= width
      if (!ok) failed++
      console.log(`${ok ? 'PASS' : 'FAIL'}  ${theme.padEnd(5)} ${String(width).padStart(4)}  ${s.name}: documentElement.scrollWidth=${docSW} <= ${width}`)
      await ctx.close()
    }
  }
}

await browser.close()
console.log(failed === 0 ? 'SWEEP PASS (both themes, all tiers)' : `SWEEP FAIL (${failed})`)
process.exit(failed === 0 ? 0 : 1)
