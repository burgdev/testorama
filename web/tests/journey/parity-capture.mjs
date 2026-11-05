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
  // add-grouping-settings: the Behaviors view (ours) pins the
  // unknown-skip law on the missing-intermediate fixture (journey-charts
  // seeds a story-only result — no epic/feature, so NO unknown wrapper
  // may render; the scan below prints the check).
  { name: 'tree-behaviors', path: (id) => `/projects/demo/testruns/${id}/report/`, grouping: 'behaviors' },
  { name: 'awesome', path: (id) => `/testruns/${id}/report/awesome/` },
  { name: 'awesome-selected', path: (id) => `/testruns/${id}/report/awesome/`, select: true },
  // report-v3 detail anatomy (items 1+3): the SAME long-trace result on
  // both viewers — ours clips behind the "…" row with the meta sections
  // inline (Parameters/Labels/Links collapsibles + the error-block title
  // actions), awesome shows its own TrOverview/TrError treatment. Pairs
  // are the evidence (allure-parity skill law 3).
  {
    name: 'detail-v3',
    path: () => `/projects/demo/testruns/${v3RunId}/report/`,
    selectNode: 'v3/detail-anatomy',
    expandTrace: true,
  },
  {
    name: 'awesome-v3',
    path: () => `/testruns/${v3RunId}/report/awesome/`,
    selectNode: 'v3/detail-anatomy',
  },
]

const THEMES = ['light', 'dark']

/** viewports: the canonical 1440x900 set captures EVERY view; the wide
 *  pair set (add-report-refinements item 3+4: the split/fill evidence)
 *  recaptures ours + awesome at 1920 AND 2560 — the pane-fill law is
 *  verified on WIDE screens, both themes (allure-parity skill). */
const VIEWPORTS = [
  { width: 1440, height: 900, suffix: '' },
  { width: 1920, height: 1080, suffix: '-1920', only: ['tree', 'tree-selected', 'awesome', 'awesome-selected'] },
  { width: 2560, height: 1440, suffix: '-2560', only: ['tree', 'tree-selected', 'awesome', 'awesome-selected'] },
]

const runId = await findRun(runRef)
const v3RunId = await findRun('journey-v3#1').catch(() => runId) // v3 pair target (seed-journey.sh)
console.log(`parity: run ${runRef} (${runId}) → ${outDir}`)

const browser = await chromium.launch()
try {
  for (const theme of THEMES) {
    for (const vp of VIEWPORTS) {
      const ctx = await browser.newContext({ viewport: { width: vp.width, height: vp.height } })
      await ctx.addInitScript((t) => localStorage.setItem('theme', t), theme)
      const page = await ctx.newPage()
      for (const view of VIEWS) {
        if (vp.only && !vp.only.includes(view.name)) continue
        const url = base + view.path(runId)
        await page.goto(url, { waitUntil: 'networkidle' })
        if (view.grouping) {
          // OUR hierarchy dropdown: switch to the view's grouping (a tab the
          // project's grouping_options must offer — seed it beforehand)
          try {
            await page.locator('[data-testid="tree-group-by"]').first().click({ timeout: 4000 })
            await page.locator(`[data-testid="tree-group-${view.grouping}"]`).first().click({ timeout: 4000 })
            await page.waitForTimeout(800)
          } catch {
            console.log(`parity: grouping ${view.grouping} not offered — skipping the switch`)
          }
        }
        if (view.select || view.selectNode) {
          // select the seeded failure in whichever tree renders (the v3
          // views pin their own node)
          const nodeName = view.selectNode ?? 'api/login'
          const leaf = page.locator(`[data-testid="tree-node-${nodeName}"]`).first()
          try {
            await leaf.click({ timeout: 4000 })
          } catch {
            // awesome's own tree: rows are its components — click by text
            await page.getByText(nodeName, { exact: true }).first().click({ timeout: 4000 }).catch(() => {})
          }
          await page.waitForTimeout(800)
        }
        // report-v3 item 3: reveal the trace (the message is the toggle)
        // so the pair shows the clipped body + the "…" row, not the
        // collapsed title line
        if (view.expandTrace) {
          await page.getByTestId('err-message').click({ timeout: 4000 }).catch(() => {})
          await page.waitForTimeout(400)
        }
        await page.waitForTimeout(400) // settle animations
        const file = join(outDir, `${view.name}${vp.suffix}-${theme}.png`)
        await page.screenshot({ path: file, fullPage: false })
        console.log(`parity: ${file}`)
        // unknown-skip law (add-grouping-settings): no "unknown" text may
        // render in either viewer's tree — printed evidence per view (ours:
        // the tree column; awesome: its own page — the run under capture
        // carries no unknown-named categories, so a hit IS a tree wrapper)
        try {
          const scope = view.name.startsWith('awesome')
            ? page.locator('body')
            : page.locator('[data-testid="results-tree-sidebar"], [data-testid="report-browser"]').first()
          const treeText = await scope.innerText({ timeout: 2000 })
          const unknowns = /unknown/i.test(treeText ?? '')
          console.log(`parity: ${view.name}${vp.suffix}-${theme} unknown-scan: ${unknowns ? 'FOUND (violation!)' : 'clean'}`)
        } catch {
          console.log(`parity: ${view.name}${vp.suffix}-${theme} unknown-scan: n/a (no tree column)`)
        }
      }
      await ctx.close()
    }
  }
} finally {
  await browser.close()
}
console.log(`parity: pairs captured — diff ours (tree-*) vs awesome (awesome-*) per theme`)
