/**
 * The fable deep-review evidence sweep (openspec
 * add-fable-deep-review, opus-refined plan): every route ×
 * light/dark × 1440x900/390x844 → .review/screens/ + manifest.json.
 *
 * One capture serves all review blocks; re-runs overwrite the same
 * names so re-shows are comparable.
 *
 * Block 0 round 2 (B0-09 / R7, the evidence-pack fixes):
 *   - settings/storage use the REAL routes (`/settings?project=` and
 *     `/storage` — routes.ts; the space-scoped guesses 404'd)
 *   - the report tab surfaces are captured by CLICKING the tab
 *     buttons after load (`?tab=` was never a report parameter — the
 *     tabs are view state; detail tabs live on the selected result,
 *     pane tabs on the left pane)
 *   - the missing surfaces: compare (entry + run pairing), case
 *     detail, defect detail, the dashboard board EDIT route
 *   - the open states: the filter picker overlay (filter-add on a
 *     filterable route) and the report's selection-open detail (the
 *     pre-R3 sheet analog). No nav drawer exists yet (R2 pending) —
 *     recorded as an explicit skipped entry in the manifest.
 *   - the scroll gate (B0 §2.6/§4): at 390 every swept route gets
 *     document.documentElement.scrollWidth measured and the
 *     pass/fail recorded in the manifest — DATA for the findings,
 *     never a sweep failure.
 *
 * The seeded demo entities are pinned by id so re-runs capture the
 * SAME surfaces (comparability across review rounds). The flaky run
 * exists because the demo's seeded strike hit (DEMO_SEED=10: fail →
 * rerun pass → a true retry chain; the justfile's "+flaky=1 when the
 * seeded strike hits").
 *
 * Usage: node scripts/screenshot-sweep.mjs [base]
 *   base defaults to http://127.0.0.1:8670 (the demo).
 *   Run from web/ (the playwright import and the ../.review path).
 */
import { chromium } from '../web/node_modules/@playwright/test/index.mjs'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const base = process.argv[2] ?? 'http://127.0.0.1:8670'
const outDir = join(process.cwd(), "..", ".review", "screens")
mkdirSync(outDir, { recursive: true })

// ── the pinned demo entities (stable across re-seeds of the tour) ──
const DEMO = '/spaces/testing/projects/demo'
const RUN = 'run_01M70YN72Q0T1RJ3DYVJ37NDA4' // the round-1 report run (comparable)
const RUN_PREV = 'run_01M70YKRSF5FE619TN28E4XK87' // its predecessor — the compare base
const RUN_FLAKY = 'run_01M7BC5EA5186YE4G85EGZR07G' // the seeded-strike run (retry chain)
const RES_FXBOB = 'res_01M70YN98ACSCXP2QNXD3YY7KS' // failed matrix result (12-run history)
const RES_FLAKY = 'res_01M7BC5JQWQZMHX9ZTXPWJGNAE' // the flaky pass (1 in-doc retry)
const CASE_FXBOB = 'c10499baeed3df944335aae6e' // test_login_matrix[firefox-bob]
const DEFECT = 'd7b63e79350b0bad3c920822d97fdda4' // the firefox x bob product defect
const BOARD = 'dsh_24f2ce119207c5e2e619910e783f1681' // the "Trends" board

/** route → view; `clicks` are data-testids clicked (in order) after
 *  load — the tab/overlay surfaces are VIEW STATE, not URL params. */
const ROUTES = [
  { name: 'landing', path: '/' },
  { name: 'space', path: '/spaces/testing' },
  { name: 'dashboards', path: `${DEMO}/dashboards` },
  { name: 'testruns', path: `${DEMO}/testruns` },
  { name: 'testcases', path: `${DEMO}/testcases` },
  { name: 'defects', path: `${DEMO}/defects` },
  { name: 'milestones', path: `${DEMO}/milestones` },
  // R7 fix: the REAL routes (routes.ts:364,367) — the space-scoped
  // paths 404'd in round 1 (B0-09)
  { name: 'storage', path: '/storage' },
  { name: 'settings', path: '/settings?project=demo' },
  { name: 'login', path: '/login' },
  // the core journey: the demo report, its tabs
  { name: 'report-summary', path: `${DEMO}/testruns/${RUN}/report` },
  // R7 fix: tabs are CLICKED, not ?tab= (B0-09: round 1's ?tab=
  // captures were pixel-identical to summary). The detail tabs mount
  // on a selected result — the #<result-id> hash IS the selection
  // (the report's URL law), the tab is then clicked for the capture.
  { name: 'report-history', path: `${DEMO}/testruns/${RUN}/report/#${RES_FXBOB}`, clicks: ['detail-tab-history'] },
  { name: 'report-retries', path: `${DEMO}/testruns/${RUN_FLAKY}/report/#${RES_FLAKY}`, clicks: ['detail-tab-retries'] },
  // the selection-open report (the pre-R3 sheet analog: the detail
  // pane filled, default summary tab)
  { name: 'report-detail', path: `${DEMO}/testruns/${RUN}/report/#${RES_FXBOB}` },
  // the big real-world report (the owner's avantgarde data)
  { name: 'ag-report', path: `/spaces/testing/projects/avantgarde-system-integration-test/testruns/run_01M7ABZAFQTFV7WFJDEA044NFR/report` },
  { name: 'ag-testruns', path: '/spaces/testing/projects/avantgarde-system-integration-test/testruns' },
  // ── R7: the missing surfaces (B0-09: not captured in round 1) ──
  // compare: the entry (the pick-a-pair front door) + the run-pairing
  // board (base pinned so the diff is deterministic)
  { name: 'compare-entry', path: `${DEMO}/compare` },
  { name: 'compare', path: `${DEMO}/testruns/${RUN}/compare?base=${RUN_PREV}` },
  // case detail: the firefox-bob case (12 runs, failures, a defect)
  { name: 'case-detail', path: `${DEMO}/testcases/${CASE_FXBOB}` },
  // defect detail: the same shell with the detail pane filled
  { name: 'defect-detail', path: `${DEMO}/defects/${DEFECT}` },
  // the dashboard builder (edit mode IS a route)
  { name: 'board-edit', path: `${DEMO}/dashboards/${BOARD}/edit` },
  // the open overlay: the filter picker (TorFilter's two-pane picker,
  // B0-13's surface). Two CLICKS, in the real user's order: into the
  // bar's input first (the editing state), then the `+` — a cold
  // trusted click straight on the `+` mounts the picker for a frame
  // and drops it (focus dance; verified by probe), while input-then-+
  // keeps it open with the full field/saved list rendered
  { name: 'filter-overlay', path: `${DEMO}/testruns`, clicks: ['filter-input', 'filter-add'] },
]

const THEMES = ['light', 'dark']
const VPS = [
  { w: 1440, h: 900, tag: 'desktop' },
  { w: 390, h: 844, tag: 'mobile' },
]

const manifest = []
const browser = await chromium.launch()
for (const vp of VPS) {
  for (const theme of THEMES) {
    // one context PER THEME (the init script is per-context; closing
    // inside the loop then re-using it was the crash)
    const ctx = await browser.newContext({ viewport: { width: vp.w, height: vp.h } })
    // BOTH theme keys (the B1A-01 fix): the awesome viewer reads
    // 'theme' (the parity-capture contract) but OUR SPA reads
    // 'testorama.theme' (useTheme STORAGE) — setting only 'theme'
    // meant every "dark" capture was actually light (the Block-1a
    // verdict's first must)
    await ctx.addInitScript(
      (t) => {
        localStorage.setItem('theme', t)
        localStorage.setItem('testorama.theme', t)
      },
      theme,
    )
    const page = await ctx.newPage()
    for (const r of ROUTES) {
      const file = `${r.name}-populated-${theme}-${vp.tag}.png`
      const entry = { route: r.name, path: r.path, state: 'populated', theme, viewport: vp.tag, file }
      if (r.clicks) entry.clicks = r.clicks.slice()
      try {
        await page.goto(base + r.path, { waitUntil: 'load', timeout: 30000 })
        await page.waitForTimeout(1800) // charts + SSE settle (load event; networkidle never fires with SSE)
        for (const tid of r.clicks ?? []) {
          const sel = `[data-testid="${tid}"]`
          // wait for the control to be VISIBLE and enabled (a tab
          // whose content is still fetching renders native-disabled)
          await page.waitForSelector(`${sel}:not([disabled])`, { state: 'visible', timeout: 10000 })
          await page.click(sel, { timeout: 5000 })
          await page.waitForTimeout(700) // the tab panel / popover mounts
        }
        // the scroll gate (B0 §2.6: "Nothing requires pinch zoom") —
        // measured at the captured state; recorded, never fatal
        const sw = await page.evaluate(() => document.documentElement.scrollWidth)
        entry.scrollWidth = sw
        entry.scrollGate = sw <= vp.w ? 'pass' : 'fail'
        await page.screenshot({ path: join(outDir, file), fullPage: false })
        manifest.push(entry)
        console.log(`sweep: ${file} (scrollWidth ${sw} ${entry.scrollGate})`)
      } catch (err) {
        entry.error = String(err).slice(0, 160)
        manifest.push(entry)
        console.log(`sweep: ${file} FAILED: ${entry.error}`)
      }
    }
    await ctx.close()
  }
}
await browser.close()
// the open states that do NOT exist yet — recorded so the evidence
// gap stays explicit instead of silently absent (B0-09/R7 wording:
// "the drawer open (if a drawer exists today)")
manifest.push({
  surface: 'nav-drawer',
  status: 'skipped',
  reason: 'no drawer exists today — the compact drawer nav is Block 0 R2 (B0-02); re-add the capture when R2 lands',
})
writeFileSync(join(outDir, 'manifest.json'), JSON.stringify(manifest, null, 2))
console.log(`sweep: ${manifest.filter((m) => m.file).length} captures → ${outDir}/manifest.json`)
