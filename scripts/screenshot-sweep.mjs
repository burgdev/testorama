/**
 * The fable deep-review evidence sweep (openspec
 * add-fable-deep-review, opus-refined plan): every route ×
 * light/dark × 1440x900/390x844 → .review/screens/ + manifest.json.
 *
 * One capture serves all review blocks; re-runs overwrite the same
 * names so re-shows are comparable.
 *
 * B1A-05 (fix-b1a-musts): the STATES round — the empty/error/not-found
 * captures fable's verdict gated HAPPY on (probe 1), eight states ×
 * both themes × both viewports, fresh page per state.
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
const SPACE_ID = 'spc_01M75QMADNA1YBSNF79JGBZN7A' // the testing space (the space-id capture's id)
// B1A-05: a REAL zero-result finished run (created once via the public
// API: POST testruns + finish, no results) — the empty-report state
// rides a real run so every feed answers its true shape (the tree root
// 404s tree-node-not-found, the flat set is empty, counters are zero)
const EMPTY_RUN = 'run_01M7F9QNX4EMRR6WQ2NA94E90P' // "Empty showcase run"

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
  // fix-defect-tab-ux: the Defects tab's PICKER composition — the
  // auto-picked defect (the feed's landing picks it), its tests
  // listed LEFT under the picker, the overview riding right; then a
  // test OPEN from the list (the detail right, the list never covered)
  { name: 'report-defects', path: `${DEMO}/testruns/${RUN}/report`, clicks: ['pane-tab-defects'] },
  {
    name: 'report-defects-open', path: `${DEMO}/testruns/${RUN}/report`,
    clicks: ['pane-tab-defects', `run-defect-test-${RES_FXBOB}`],
  },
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
  // ── Block 1b (the secondary surfaces): the R7-analog gap list ──
  // the space landing by its CANONICAL id form — the slug form
  // (/spaces/testing) is already the `space` capture; B0-18 asks
  // whether the two forms render the same members (they must: the
  // server heals every project URL to the slug form on reload, so the
  // slug IS the post-reload canonical the SPA must resolve)
  { name: 'space-id', path: '/spaces/spc_01M75QMADNA1YBSNF79JGBZN7A' },
  // the settings sections the digest grades: the admin plane's space
  // management (the destructive-action surface) + the personal token
  // surface (the API auth plane)
  { name: 'settings-spaces', path: '/settings?scope=global&section=spaces' },
  { name: 'settings-tokens', path: '/settings?section=tokens' },
  // the dashboards manage list (the shell's manage child)
  { name: 'dashboards-manage', path: `${DEMO}/dashboards/manage` },
  // case metrics: the shareable deep link (?embed stays off — the
  // full-chrome page is what a reviewer lands on)
  { name: 'case-metrics', path: `${DEMO}/testcases/${CASE_FXBOB}/metrics` },
  // the unified compare modes (fix-compare-unified M2–M4): history
  // (the test's own attempts — RES_FXBOB has the 12-run chain),
  // matrix (the parameter table of the same test), defect (the
  // firefox×bob defect's occurrences)
  { name: 'compare-history', path: `${DEMO}/compare/history?run=${RUN}&result=${RES_FXBOB}` },
  { name: 'compare-matrix', path: `${DEMO}/compare/matrix?run=${RUN}&result=${RES_FXBOB}` },
  { name: 'compare-defect', path: `${DEMO}/compare/defect?defect=${DEFECT}` },
  // the single-widget embed surface (add-dashboard-refactoring §5.2:
  // the same-origin iframe target, meta.bare — own viewport)
  { name: 'board-widget', path: `${DEMO}/dashboards/${BOARD}/widgets/w1` },
  // the open overlay: the filter picker (TorFilter's two-pane picker,
  // B0-13's surface). Two CLICKS, in the real user's order: into the
  // bar's input first (the editing state), then the `+` — a cold
  // trusted click straight on the `+` mounts the picker for a frame
  // and drops it (focus dance; verified by probe), while input-then-+
  // keeps it open with the full field/saved list rendered
  { name: 'filter-overlay', path: `${DEMO}/testruns`, clicks: ['filter-input', 'filter-add'] },
  // ── fix-b1b-musts B1B-07: the settings space-scope empty states (the
  //    reworded bodies + the new switch actions to the global plane) ──
  { name: 'settings-space-general', path: `/settings?scope=space&space=${SPACE_ID}&section=general` },
  { name: 'settings-space-requirements', path: `/settings?scope=space&space=${SPACE_ID}&section=requirements` },
]

const THEMES = ['light', 'dark']
const VPS = [
  { w: 1440, h: 900, tag: 'desktop' },
  { w: 390, h: 844, tag: 'mobile' },
]

// ── B1A-05: the empty/error/not-found STATE captures (fable probe 1:
// "'never reads as empty' is exactly the kind of claim that needs a
// picture"). Six ordered by the review (testruns empty, filtered-empty,
// report 404, dead #res_ selection, defects outage, registry empty) +
// the two the lane brief names separately (the empty report, the empty
// dashboard). Fable's round-1 list is the oracle; the copy stands as
// written (FABLE-DECIDED) — captures only, no copy changes.
//
// FIXTURE HONESTY: the states that the seeded demo cannot reach
// without polluting shared evidence carry `fixture: 'route-intercept'`
// — the sweep intercepts the named wire feeds and serves the documented
// envelope shape (empty list, zero counters, HTTP 500); the captured
// surface is the app's TRUE rendering for that wire shape. The
// manifest records the method so a reviewer knows what is real and
// what is a served shape. The 404 / dead-selection / filtered-empty
// states ride REAL URLs against the live server (no interception).
const emptyEnvelope = { data: [], page: { limit: 50, offset: 0, total: 0 } }
const json = (status, body) => ({ status, contentType: 'application/json', body: JSON.stringify(body) })

const STATES = [
  // 1. fresh-project testruns empty: the list feed serves nothing
  {
    name: 'testruns-empty', state: 'empty', path: `${DEMO}/testruns`, fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/projects\/demo\/testruns\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
    },
  },
  // 2. filtered-empty testruns: a REAL filter that matches nothing
  {
    name: 'testruns-filter-empty', state: 'empty',
    path: `${DEMO}/testruns?filter=${encodeURIComponent("build_name=='zzznothing'")}`,
  },
  // 3. report ResourceState 404: a REAL unknown testrun id
  { name: 'report-notfound', state: 'notfound', path: `${DEMO}/testruns/run_01M70YN7Z9NOTFND99REPORT/report` },
  // 4. report-select-missing: a REAL dead #res_ deep link (B1A-02's
  //    honest missing state — at 390 it rides the detail sheet)
  {
    name: 'report-select-missing', state: 'notfound',
    path: `${DEMO}/testruns/${RUN}/report/#res_01M70YN98ACSCXP2QNXD3YY7KS0`,
  },
  // 5. the empty report: a REAL zero-result run (EMPTY_RUN above —
  //    every feed answers its true shape, no interception)
  { name: 'report-empty', state: 'empty', path: `${DEMO}/testruns/${EMPTY_RUN}/report` },
  // 6. defects outage: one feed (the triage queue) answers 500 — the
  //    load error must surface, never an empty registry
  {
    name: 'defects-outage', state: 'error', path: `${DEMO}/defects`, fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/projects\/demo\/triage\/queue/, (r) =>
        r.fulfill(json(500, { status: 500, error: 'internal', message: 'simulated outage (sweep fixture)' })))
    },
  },
  // 7. registry empty: every registry feed serves nothing
  {
    name: 'registry-empty', state: 'empty', path: `${DEMO}/defects`, fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/projects\/demo\/triage\/queue/, (r) => r.fulfill(json(200, emptyEnvelope)))
      await page.route(/\/api\/v1\/projects\/demo\/defects\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
      await page.route(/\/api\/v1\/projects\/demo\/mutes\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
    },
  },
  // 8. the empty dashboard: no boards — the template-picker empty state
  //    (fix-b1b-musts: the list GET carries no query string — the old
  //    dashboards\? regex never matched, so the capture showed the
  //    POPULATED manage list while the manifest claimed a fixture)
  {
    name: 'dashboard-empty', state: 'empty', path: `${DEMO}/dashboards`, fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/projects\/demo\/dashboards(\?|$)/, (r) => r.fulfill(json(200, { data: [] })))
    },
  },
  // 9. B1b: case detail 404 — a REAL unknown case id (ResourceState
  //    kind="Test case" + the Back link, fix-one-shell C2)
  { name: 'case-notfound', state: 'notfound', path: `${DEMO}/testcases/c10499baeed3df944335aae6XX` },
  // 10. B1b: board 404 — a REAL unknown dashboard id (the board view's
  //     honest not-found state, DashboardBoardView's HOT BUG GUARD)
  { name: 'board-notfound', state: 'notfound', path: `${DEMO}/dashboards/dsh_01M70YN7Z9NOTFND99BOARD` },
  // ── Q6's five-state round (fix-b1b-musts, the judgment's empty/error
  //    matrix): exactly the five states a REAL user lands on first,
  //    judged capture-worthy; the noise states stay code-judged ──
  // 11. cases fresh-empty: what a first-run team sees on a top-level tab
  //     (the cases feed serves nothing)
  {
    name: 'cases-empty', state: 'empty', path: `${DEMO}/testcases`, fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/projects\/demo\/testcases\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
    },
  },
  // 12. cases filter-empty: a REAL filter that matches nothing (the
  //     honest filtered state, not a fixture)
  {
    name: 'cases-filter-empty', state: 'empty',
    path: `${DEMO}/testcases?filter=${encodeURIComponent("name=='zzz-no-such-case'")}`,
  },
  // 13. storage 403: under real auth every non-admin tapping Storage in
  //     the sidebar lands here (the admin-plane guidance state)
  {
    name: 'storage-forbidden', state: 'error', path: '/storage', fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/admin\/usage/, (r) =>
        r.fulfill(json(403, { status: 403, error: 'forbidden', message: 'admin plane only (sweep fixture)' })))
    },
  },
  // 14. compare cmp-selection-empty: the first thing a cold compare deep
  //     link can show — a pairing with no pairs yet (the pane's teaching
  //     hint, never a dead end)
  {
    name: 'compare-selection-empty', state: 'empty',
    path: `${DEMO}/testruns/${RUN}/compare?base=${RUN_PREV}`, fixture: 'route-intercept',
    async setup(page) {
      await page.route(/\/api\/v1\/projects\/demo\/testruns\/[^/]+\/compare/, (r) =>
        r.fulfill(json(200, {
          data: [],
          page: { limit: 200, total: 0 },
          links: { next: '' },
          delta: { newlyFailing: 0, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 0, added: 0, removed: 0 },
          base: { id: RUN_PREV, resolved: 'explicit' },
          current: { id: RUN },
        })))
    },
  },
  // 15. the empty board teaching state: what a user sees after their
  //     first "New dashboard" (one board, no widgets yet)
  {
    name: 'board-teaching-empty', state: 'empty', path: `${DEMO}/dashboards/dsh_01M70YN7Z9EMPTY99BOARDXX`,
    fixture: 'route-intercept',
    async setup(page) {
      // the list GET carries no query string: match the bare path too
      await page.route(/\/api\/v1\/projects\/demo\/dashboards(\?|$)/, (r) =>
        r.fulfill(json(200, {
          data: [{
            id: 'dsh_01M70YN7Z9EMPTY99BOARDXX', projectId: 'demo', name: 'First board',
            scope: 'project', position: 0, createdAt: 1, updatedAt: 1,
            doc: { version: 2, name: 'First board', widgets: [] },
          }],
        })))
    },
  },
  // 16. milestones with data rides the SEED (B1B-04: one open + one
  //     released milestone, assigned from the existing runs) — the
  //     populated `milestones` ROUTES capture above IS the evidence;
  //     this entry just names the state in the manifest for the matrix
  {
    name: 'milestones-populated-state', state: 'populated', path: `${DEMO}/milestones`,
    note: 'the seeded open+released pair (demo-seed.sh) — captured by the ROUTES pass; no fixture',
    fixture: 'seed',
  },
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
    // ── B1A-05: the empty/error/not-found states (STATES above). A
    // FRESH PAGE per state (the intercepts are per-page — a state's
    // fixture must never bleed into the next route's feeds). ──
    for (const s of STATES) {
      const file = `${s.name}-${s.state}-${theme}-${vp.tag}.png`
      const entry = { route: s.name, path: s.path, state: s.state, theme, viewport: vp.tag, file }
      if (s.fixture) entry.fixture = s.fixture
      const spage = await ctx.newPage()
      try {
        if (s.setup) await s.setup(spage)
        await spage.goto(base + s.path, { waitUntil: 'load', timeout: 30000 })
        await spage.waitForTimeout(1800)
        const sw = await spage.evaluate(() => document.documentElement.scrollWidth)
        entry.scrollWidth = sw
        entry.scrollGate = sw <= vp.w ? 'pass' : 'fail'
        await spage.screenshot({ path: join(outDir, file), fullPage: false })
        manifest.push(entry)
        console.log(`sweep: ${file} (scrollWidth ${sw} ${entry.scrollGate})`)
      } catch (err) {
        entry.error = String(err).slice(0, 160)
        manifest.push(entry)
        console.log(`sweep: ${file} FAILED: ${entry.error}`)
      } finally {
        await spage.close()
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
