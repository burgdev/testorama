/**
 * The six key views (add-design-system §8.4, S1b's skeleton): both
 * themes, frozen clock, masked volatile regions, reduced-motion
 * emulation, 1440×900 Chromium/Linux — `just visual` runs this.
 *
 * The six cover the app's distinct surfaces: the projects overview
 * (card grid), the runs list (the dense data table + cards), the run
 * report (the Allure-parity split surface), the defects registry
 * (master-detail lanes), the cases tree, and a dashboard board (the
 * widget grid + ECharts canvases). S2 appends the /styleguide
 * sections (deterministic fixtures); phase-E lanes refresh only their
 * own views' baselines (`just visual update` + review).
 *
 * Baselines are committed under __screenshots__/ (owner call 11.9,
 * default answer). They never refresh automatically and never in CI.
 */
import { expect, test } from '@playwright/test'
import { BASE, SHARED_MASKS, ensureMobileBoard, frozenNow, prepareView } from './helpers'

/** resolve the seeded ci-nightly#1 run id (the failure-rich nightly —
 * trees, statuses and the error panel all have content) */
async function nightlyRunId(): Promise<string> {
  const res = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  const run = body.data?.find((r) => r.externalRef === 'ci-nightly#1')
  if (!run) throw new Error('ci-nightly#1 not found — the visual recipe seeds the journey server')
  return run.id
}

/** resolve the seeded live-run-44 run id (fix-live-label-contrast, P3):
 *  the demo seed's live lane, created seconds before the seed ends and
 *  never finished, so its report prints the sub row's "live now" word.
 *  A live lane only STAYS live while the seed is fresh (the server's
 *  heartbeat timeout is 15 minutes): a cell shot on a finished run
 *  would diff for a reason that is not a render change, so the lookup
 *  says so instead. */
async function liveRunId(): Promise<string> {
  const res = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
  const body = (await res.json()) as { data?: { id: string; externalRef?: string; lifecycle?: string }[] }
  const run = body.data?.find((r) => r.externalRef === 'live-run-44')
  if (!run) throw new Error('live-run-44 not found: the visual recipe seeds the journey server')
  if (run.lifecycle !== 'live') {
    throw new Error(`live-run-44 is ${run.lifecycle}, not live: the seed is stale (the live lanes time out 15 minutes after the seed); reseed (just journey-clean) before shooting report-live`)
  }
  return run.id
}

// NOT serial: one stale view must not skip the others, so a run names them all
test.describe('the nine key views', () => {
  /** one view × both themes: the shared prep, then the shot. The path
   *  resolves INSIDE each test (the seeded ids are fetched there).
   *  MASKS: `page.locator(s)` — NO .first() (S1b fix round, review
   *  finding 6): .first() masked only the first match of each
   *  selector, so a second live dot or KPI stamp rode unmasked into
   *  the baseline. Per-view masks carry the ABSOLUTE seed stamps
   *  (dates baked into the data — stable within one seed, different
   *  on every `just journey-clean`); relative stamps need no mask:
   *  the frozen clock anchors them to the same "2m ago" deltas on
   *  every seed. */
  function view(
    name: string,
    path: () => string | Promise<string>,
    contentTestid: string,
    masks: string[] = [],
  ) {
    for (const theme of ['light', 'dark'] as const) {
      test(`${name} (${theme})`, async ({ page }) => {
        const now = await frozenNow()
        await prepareView(page, theme, await path(), contentTestid, now)
        await expect(page).toHaveScreenshot(`${name}-${theme}.png`, {
          maxDiffPixelRatio: 0.001,
          animations: 'disabled',
          caret: 'hide',
          mask: [...SHARED_MASKS, ...masks].map((s) => page.locator(s)),
        })
      })
    }
  }

  view('projects-overview', () => '/projects', 'project-card-ring')
  view('runs', () => '/projects/demo/testruns', 'runs-view-cards')
  // report: the header's `started <absTime> (<relTime>)` strip is the
  // run's seeded createdAt — absolute, reseeded per journey
  view('report', async () => `/projects/demo/testruns/${await nightlyRunId()}/report`, 'testrun-report', [
    '.rp-meta',
  ])
  // report-live (fix-live-label-contrast, P3): the report of a LIVE
  // testrun, whose sub row prints "live now" beside its dot. The word is
  // the surface under test (the accent text pair); the dot rides the
  // shared masks (its presence follows SSE state, not the render). The
  // same absolute stamp as the report cell (the run's seeded createdAt)
  // is masked; the new-items pill needs no mask (a static seed arrives
  // nothing).
  view('report-live', async () => `/projects/demo/testruns/${await liveRunId()}/report`, 'testrun-report', [
    '.rp-meta',
  ])
  // defects: the registry's default sort is Updated, and the seed's ingest
  // timing moves two rows between two seeds (the same titles, another
  // order: unify-defects-runs-anatomy's fix round read 2366 pixels of
  // difference between two fresh seeds with no code change). The title
  // sort is a seed constant. Two stamps remain on every row and are
  // masked (fix-micro-2026-12-08, the a11y review's R2-F3): the id chip
  // (`.idc`: the ULID tail a seed mints; it differs on every reseed) and
  // the "seen …" fact (lastSeenAt is the server's clock at triage, so
  // the stamp's minute turns on the seed's own timing: "2m ago" on every
  // seed measured, by about half a second, and "1m ago" in that review)
  view('defects', () => '/projects/demo/defects?sort=title:asc', 'defect-list', [
    '.reg-row .idc',
    '.reg-row .fact:has-text("seen")',
  ])
  view('cases', () => '/projects/demo/testcases', 'cases-list')
  // board: every KPI tile's sub stamp is `new Date(createdAt)
  // .toLocaleString()` — absolute, reseeded per journey; the board
  // itself is ensureMobileBoard()'s template creation (idempotent)
  view('board', async () => `/projects/mobile/dashboards/${await ensureMobileBoard()}`, 'board-filter-bar', [
    '.kpi-sub',
  ])
  // zen (improve-dashboards-2 tasks 6.1): the board's zen surface — the
  // strip's tabs alone, the bare bar (its name yielded to the strip),
  // the pill's corner free. The content testid rides the strip (the
  // zen bar sits above it)
  view('board-zen', async () => `/projects/mobile/dashboards/${await ensureMobileBoard()}?zen=1`, 'dashboard-tabs')
  // TV: no strip at all (R1.2), the bar names the board; the frozen
  // clock keeps the 3s auto-hide from firing, the shot reads at 0s
  view('board-tv', async () => `/projects/mobile/dashboards/${await ensureMobileBoard()}?zen=1&tv=1`, 'board-bare-header')
})
