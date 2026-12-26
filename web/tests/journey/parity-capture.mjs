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
 * fix-parity-capture: every *-selected capture PROVES the selection
 * (the chosen node's detail surface rendered) before screenshotting,
 * and FAILS LOUDLY naming the view + node when it cannot — a silent
 * unselected pair is worse than a red chore.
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
  // report-v3 L3 (items 2+7+8): the LIST surfaces on the retry-chain
  // run — ours in FLAT mode (per-case rows: the last attempt + the
  // full-ID subtitle + the retry icon/count badge, item 8) against
  // awesome's own per-case tree (the retries-badge oracle), plus ours
  // with the new run-summary tabs (item 2 — ours beyond awesome, the
  // context shot pins the strip + the height-capped panel beside the
  // tree).
  {
    name: 'flat-v3',
    path: () => `/projects/demo/testruns/${v3l3RunId}/report/`,
    flat: true,
  },
  {
    name: 'awesome-v3l3',
    path: () => `/testruns/${v3l3RunId}/report/awesome/`,
    settle: 2500, // the viewer's boot paint on a freshly synthesized run
  },
  {
    name: 'pane-tabs-v3',
    path: () => `/projects/demo/testruns/${v3l3RunId}/report/`,
  },
  // report-v3 L2 (item 5): the HISTORY surfaces — ours with the history
  // tab open (absolute dates, the client-side filter input, the union
  // picker's platform column engaged so the quick chips render) against
  // awesome's own TrHistory (the anatomy oracle: status icon + absolute
  // date + duration per attempt, external link at the right).
  {
    name: 'history-v3',
    path: () => `/projects/demo/testruns/${v3hRunId}/report/`,
    selectNode: 'v3/history-mode',
    historyTab: true,
  },
  {
    name: 'awesome-v3h',
    path: () => `/testruns/${v3hRunId}/report/awesome/`,
    selectNode: 'v3/history-mode',
    historyTab: true,
    // the awesome tree boots collapsed at the SUITE level — the leaf is
    // only reachable after expanding its suite row (the row TOGGLES: the
    // chore clicks it only while the leaf is hidden and VERIFIES the
    // reveal — fix-parity-capture task 3)
    expandSuite: 'Journey / V3 history',
    settle: 2500, // the viewer's boot paint on a freshly synthesized run
  },
]

/** improve-test-view-results-first: the same failed test on arrival, ours
 *  (results first) beside awesome's Overview. The fixture is the opt-in
 *  one (`seed-journey.sh --testview`, the `testview` project); without it
 *  the pair is left out, and said so */
const testviewRunId = await fetch(`${base}/api/v1/projects/testview/testruns?limit=100`)
  .then((r) => (r.ok ? r.json() : { data: [] }))
  .then((list) => (list.data ?? []).find((r) => r.externalRef === 'journey-testview#2')?.id)
  .catch(() => undefined)
const TESTVIEW_NODE = 'applies the discount'
if (testviewRunId) {
  VIEWS.push(
    {
      name: 'results-first',
      path: () => `/projects/testview/testruns/${testviewRunId}/report/`,
      selectNode: TESTVIEW_NODE,
    },
    {
      name: 'awesome-results-first',
      path: () => `/testruns/${testviewRunId}/report/awesome/`,
      selectNode: TESTVIEW_NODE,
      expandSuite: 'Checkout',
      settle: 2500,
    },
  )
  // improve-test-view-steps-attachments: one passed test with a step
  // opened and its image comparison shown, on both viewers
  const files = 'keeps the order history'
  const filesRid = await fetch(`${base}/api/v1/projects/testview/testruns/${testviewRunId}/results?limit=50`)
    .then((r) => r.json())
    .then((list) => (list.data ?? []).find((r) => r.name === files && r.isLatest)?.id)
  VIEWS.push(
    {
      name: 'step-attachment',
      path: () => `/projects/testview/testruns/${testviewRunId}/report/#${filesRid}`,
      openStep: 'compare the receipts',
      openAttachment: 'receipt.imagediff',
    },
    {
      name: 'awesome-step-attachment',
      path: () => `/testruns/${testviewRunId}/report/awesome/`,
      selectNode: files,
      expandSuite: 'Cart',
      openStep: 'compare the receipts',
      openAttachment: 'receipt.imagediff',
      settle: 2500,
    },
  )
  // fix-attachment-viewer-ux: the attachment's dialog, ours beside
  // Allure's, over one Markdown and one JSON file of one test
  const exportName = 'reads the export files'
  const exportStep = 'read the export files'
  const exportRid = await fetch(`${base}/api/v1/projects/testview/testruns/${testviewRunId}/results?limit=50`)
    .then((r) => r.json())
    .then((list) => (list.data ?? []).find((r) => r.name === exportName && r.isLatest)?.id)
  for (const [short, file] of [['md', 'notes.md'], ['json', 'payload.json']]) {
    VIEWS.push(
      {
        name: `attachment-dialog-${short}`,
        path: () => `/projects/testview/testruns/${testviewRunId}/report/#${exportRid}`,
        dialogStep: exportStep,
        dialogOf: file,
      },
      {
        name: `awesome-attachment-dialog-${short}`,
        path: () => `/testruns/${testviewRunId}/report/awesome/`,
        selectNode: exportName,
        expandSuite: 'Export',
        dialogStep: exportStep,
        dialogOf: file,
        settle: 2500,
      },
    )
  }
} else {
  console.log('parity: journey-testview#2 not seeded — the results-first pair is left out')
}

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

/**
 * PROVE-OR-FAIL selection helpers (openspec fix-parity-capture): a
 * *-selected pair is captured only after the chosen node's detail
 * surface is PROVEN to render; otherwise the chore throws naming the
 * view and the node — never a silent unselected pair.
 */

/** OUR viewer: the tree rows carry the tree-node-<name> testid, and
 *  the detail surface (composed-result-detail) renders the node's
 *  name heading (.info-name) — every step waited for, loudly. */
async function selectTestoramaNode(page, view, nodeName) {
  try {
    await page.locator(`[data-testid="tree-node-${nodeName}"]`).first().click({ timeout: 8000 })
    const surface = page.locator('[data-testid="composed-result-detail"]').first()
    await surface.waitFor({ state: 'visible', timeout: 8000 })
    const name = surface.locator('.info-name').first()
    await name.waitFor({ state: 'visible', timeout: 8000 })
    const rendered = (await name.innerText()).trim()
    if (rendered !== nodeName) throw new Error(`detail rendered "${rendered}" instead of "${nodeName}"`)
  } catch (err) {
    throw new Error(`parity: ${view.name}: selection of "${nodeName}" not proven — ${err.message}`, { cause: err })
  }
}

/** The vendored awesome report's OWN tree semantics (never a blind
 *  document-wide text match): rows carry data-tree-node-id (leaves
 *  testid tree-leaf, suites tree-section), the selected result is
 *  pinned as the URL hash (#<uid> — the SAME uid its row carries),
 *  and the detail surface renders the node name as its level-1
 *  heading. The suite row TOGGLES expansion (clicking an expanded
 *  suite collapses it): click only while the leaf is hidden, then
 *  VERIFY the reveal — the leaf row becoming visible. */
async function selectAwesomeNode(page, view, nodeName, suiteName) {
  try {
    const leafTitle = page.locator('[data-tree-node-id]').getByText(nodeName, { exact: true }).first()
    // the tree must paint first (freshly synthesized runs boot slowly)
    await page.locator('[data-tree-node-id]').first().waitFor({ state: 'visible', timeout: 10000 })
    if (!(await leafTitle.isVisible().catch(() => false))) {
      if (!suiteName) {
        await leafTitle.waitFor({ state: 'visible', timeout: 4000 })
      } else {
        const suite = page.locator('[data-testid="tree-section"]').filter({ hasText: suiteName }).first()
        await suite.click({ timeout: 8000 })
        try {
          await leafTitle.waitFor({ state: 'visible', timeout: 8000 })
        } catch (expandErr) {
          throw new Error(`suite row "${suiteName}" did not expand to reveal the leaf`, { cause: expandErr })
        }
      }
    }
    const uid = await leafTitle.evaluate((el) => el.closest('[data-tree-node-id]').getAttribute('data-tree-node-id'))
    await leafTitle.click()
    await page.waitForFunction((want) => location.hash === want, `#${uid}`, { timeout: 8000 })
    await page.getByRole('heading', { level: 1, name: nodeName, exact: true }).first().waitFor({ state: 'visible', timeout: 8000 })
  } catch (err) {
    throw new Error(`parity: ${view.name}: awesome selection of "${nodeName}" not proven — ${err.message}`, { cause: err })
  }
}

const runId = await findRun(runRef)
const v3RunId = await findRun('journey-v3#1').catch(() => runId) // v3 pair target (seed-journey.sh)
// report-v3 L3 (items 2+7+8) pair target: the retry-chain run
const v3l3RunId = await findRun('journey-v3l3#1').catch(() => runId)
// report-v3 L2 (item 5) pair target: the two-run history case (the
// newest run carries both attempts' history)
const v3hRunId = await findRun('journey-v3h#2').catch(() => runId)
console.log(`parity: run ${runRef} (${runId}) → ${outDir}`)

const browser = await chromium.launch()
try {
  for (const theme of THEMES) {
    for (const vp of VIEWPORTS) {
      const ctx = await browser.newContext({ viewport: { width: vp.width, height: vp.height } })
      // theme via the storage key EACH viewer reads: ours is
      // testorama.theme (useTheme's STORAGE; the plain "theme" key is only
      // the design-system MIRROR we write), awesome bootstraps from
      // "theme". Set BOTH — before this fix every "dark" capture of OUR
      // viewer rendered light (the key never matched).
      await ctx.addInitScript((t) => {
        localStorage.setItem('theme', t)
        localStorage.setItem('testorama.theme', t)
      }, theme)
      const page = await ctx.newPage()
      for (const view of VIEWS) {
        if (vp.only && !vp.only.includes(view.name)) continue
        const url = base + view.path(runId)
        // DOMCONTENTLOADED + a settle window, never networkidle: the
        // report holds an intentional long-lived SSE connection
        // (/api/v1/events — the live subscription), which keeps the
        // network forever "idle- ineligible" (overhaul-test-detail:
        // the fresh-server rebuild exposed the fragile wait)
        await page.goto(url, { waitUntil: 'domcontentloaded' })
        await page.waitForTimeout(2500)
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
        if (view.flat) {
          // OUR hierarchy dropdown: switch to the FLAT mode (item 8's
          // per-case list with the retry collapse)
          try {
            await page.locator('[data-testid="tree-group-by"]').first().click({ timeout: 4000 })
            await page.locator('[data-testid="tree-group-flat"]').first().click({ timeout: 4000 })
            await page.waitForTimeout(800)
          } catch {
            console.log('parity: flat entry not offered — skipping the switch')
          }
        }
        if (view.select || view.selectNode) {
          // select the seeded failure in whichever tree renders (the v3
          // views pin their own node) — PROVE-OR-FAIL per viewer: the
          // detail surface must render for the node before any
          // screenshot (fix-parity-capture)
          const nodeName = view.selectNode ?? 'api/login'
          if (view.name.startsWith('awesome')) {
            await selectAwesomeNode(page, view, nodeName, view.expandSuite)
          } else {
            await selectTestoramaNode(page, view, nodeName)
          }
        }
        if (view.openStep) {
          // prove-or-fail: each click waits for its own row
          await page.getByText(view.openStep, { exact: true }).first().click({ timeout: 8000 })
          const row = page.getByText(view.openAttachment, { exact: true }).first()
          await row.click({ timeout: 8000 })
          await page.getByText('Expected', { exact: true }).first().waitFor({ state: 'visible', timeout: 8000 })
          await row.evaluate((el) => el.scrollIntoView({ block: 'start' }))
        }
        if (view.dialogOf) {
          // prove-or-fail: the dialog is on screen before the shot
          await page.getByText(view.dialogStep, { exact: true }).first().click({ timeout: 8000 })
          if (view.name.startsWith('awesome')) {
            const row = page.locator('[data-testid="test-result-attachment-header"]').filter({ hasText: view.dialogOf }).first()
            await row.getByTestId('attachment-expand-button').click({ timeout: 8000 })
            await page.getByTestId('attachment-modal').waitFor({ state: 'visible', timeout: 8000 })
          } else {
            await page.getByRole('button', { name: `Open ${view.dialogOf} fullscreen` }).click({ timeout: 8000 })
            await page.getByTestId('att-modal').waitFor({ state: 'visible', timeout: 8000 })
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
        // report-v3 item 5: open the HISTORY tab on both viewers and, on
        // ours, engage the union picker's platform column so the quick
        // chips render in the pair (best effort — the picker is a
        // preference, not a precondition).
        // fix-parity-capture: prove-or-fail on BOTH viewers. The old
        // awesome click targeted [data-testid="test-result-tab-history"]
        // — an id that exists only as a keyboard-shortcut key inside the
        // bundle, never in the DOM — so the click silently never landed
        // and the pair showed the Overview tab. awesome's tab is its own
        // "History<n>" button (proof: its test-result-history-item
        // renders); ours is detail-tab-history (proof: the tab-gated
        // detail-panel-history renders).
        if (view.historyTab) {
          if (view.name.startsWith('awesome')) {
            await page.getByRole('button', { name: /^History/ }).first().click({ timeout: 8000 })
            await page.locator('[data-testid="test-result-history-item"]').first().waitFor({ state: 'visible', timeout: 8000 })
          } else {
            await page.locator('[data-testid="detail-tab-history"]').first().click({ timeout: 8000 })
            await page.locator('[data-testid="detail-panel-history"]').first().waitFor({ state: 'visible', timeout: 8000 })
          }
          await page.waitForTimeout(600)
          if (view.name === 'history-v3') {
            // pick the platform column so the quick chips render in the
            // pair — IDEMPOTENT (the choice is a DURABLE user pref: a
            // re-run must not toggle it off) and switched back after, so
            // the chore never leaves the shared demo user with a stale
            // column choice (the flat-mode switchback rule)
            await page.locator('[data-testid="history-key-picker-toggle"]').first().click({ timeout: 4000 }).catch(() => {})
            await page.waitForTimeout(300)
            const row = page.locator('[data-testid="history-key-platform"]').first()
            const wasChecked = await row.getAttribute('aria-checked').catch(() => null)
            if (wasChecked !== 'true') await row.click({ timeout: 4000 }).catch(() => {})
            await page.locator('[data-testid="history-key-picker-toggle"]').first().click({ timeout: 4000 }).catch(() => {})
            await page.waitForTimeout(400)
            view._cleanupColumns = wasChecked !== 'true' // switch back after the shot
          }
        }
        await page.waitForTimeout(view.settle ?? 400) // settle animations (or the view's own boot wait)
        const file = join(outDir, `${view.name}${vp.suffix}-${theme}.png`)
        await page.screenshot({ path: file, fullPage: false })
        console.log(`parity: ${file}`)
        if (view._cleanupColumns) {
          // chore hygiene: undo the platform column pick (the durable
          // pref belongs to the demo user, not the chore)
          await page.locator('[data-testid="history-key-picker-toggle"]').first().click({ timeout: 4000 }).catch(() => {})
          await page.locator('[data-testid="history-key-platform"]').first().click({ timeout: 4000 }).catch(() => {})
          await page.locator('[data-testid="history-key-picker-toggle"]').first().click({ timeout: 4000 }).catch(() => {})
          view._cleanupColumns = false
        }
        if (view.flat) {
          // chore hygiene: the Flat pick is DURABLY remembered (per-user
          // pref) — switch back to Suites so the chore never leaves the
          // shared demo user stranded in flat mode (the journeys boot
          // every report from that memory)
          await page.locator('[data-testid="tree-group-by"]').first().click({ timeout: 4000 }).catch(() => {})
          await page.locator('[data-testid="tree-group-suite"]').first().click({ timeout: 4000 }).catch(() => {})
        }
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
