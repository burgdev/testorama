/**
 * Parity screenshot pairs (openspec add-test-strategy, layer 5 — the
 * board-keeper chore, per the allure-parity skill: pairs are the
 * evidence, and they are automated).
 *
 * Captures OUR report and the vendored AWESOME report on the SAME run,
 * per canonical view, light + dark — into .parity/pairs/<stamp>/.
 * NOT a gate: the chore produces review evidence; a board-keeper (or
 * vision critic round) diffs the pairs after demo rebuilds
 * (`just parity-capture`).
 *
 * Usage (managed by the root justfile's parity-capture recipe — the
 * journey server must be up and seeded):
 *   TOR_JOURNEY_BASE=http://127.0.0.1:8891 node tests/journey/parity-capture.mjs [runRef]
 *
 * runRef defaults to ci-nightly#1 (the failure-rich seeded nightly —
 * trees, statuses and the error panel all have content).
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const runRef = process.argv[2] ?? 'ci-nightly#1'
const outRoot = join(process.cwd(), '..', '.parity', 'pairs')
const stamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19)
const outDir = join(outRoot, stamp)
mkdirSync(outDir, { recursive: true })

/** find the seeded run by external ref */
async function findRun(ref) {
  const res = await fetch(`${base}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
  const list = (await res.json()).data ?? []
  const run = list.find((r) => r.externalRef === ref)
  if (!run) throw new Error(`run ${ref} not found — seed first (just _journey-serve)`)
  return run.id
}

/** one capture: view name + URL + a settle step (theme is set via the
 *  localStorage key BOTH viewers read — "theme": our useTheme mirrors
 *  into it, awesome bootstraps from it) */
const VIEWS = [
  { name: 'tree', path: (id) => `/projects/demo/testruns/${id}/report/` },
  { name: 'tree-selected', path: (id) => `/projects/demo/testruns/${id}/report/`, select: true },
  { name: 'awesome', path: (id) => `/testruns/${id}/report/awesome/` },
  { name: 'awesome-selected', path: (id) => `/testruns/${id}/report/awesome/`, select: true },
]

const THEMES = ['light', 'dark']

const runId = await findRun(runRef)
console.log(`parity: run ${runRef} (${runId}) → ${outDir}`)

const browser = await chromium.launch()
try {
  for (const theme of THEMES) {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
    await ctx.addInitScript((t) => localStorage.setItem('theme', t), theme)
    const page = await ctx.newPage()
    for (const view of VIEWS) {
      const url = base + view.path(runId)
      await page.goto(url, { waitUntil: 'networkidle' })
      if (view.select) {
        // select the seeded failure (api/login) in whichever tree renders
        const leaf = page.locator('[data-testid="tree-node-api/login"]').first()
        try {
          await leaf.click({ timeout: 4000 })
        } catch {
          // awesome's own tree: rows are its components — click by text
          await page.getByText('api/login', { exact: true }).first().click({ timeout: 4000 }).catch(() => {})
        }
        await page.waitForTimeout(800)
      }
      await page.waitForTimeout(400) // settle animations
      const file = join(outDir, `${view.name}-${theme}.png`)
      await page.screenshot({ path: file, fullPage: false })
      console.log(`parity: ${file}`)
    }
    await ctx.close()
  }
} finally {
  await browser.close()
}
console.log(`parity: pairs captured — diff ours (tree-*) vs awesome (awesome-*) per theme`)
