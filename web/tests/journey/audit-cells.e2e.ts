/**
 * audit-cells (add-frontend-audit task 4 — the standing suite's
 * JOURNEY tier): the regression-matter matrix cells from the sweep,
 * pinned in a REAL browser at the widths where the class was found.
 *
 *   cell 1  THE SWITCHER WIDTH (fix-mobile-parity-2, the owner's
 *           report 1): the breadcrumb project switcher's menu opens
 *           at 390 CONTENT-SIZED on its 240px floor with 44px rows,
 *           never the trigger's width — measured, not asserted from
 *           source (the unit pin in dashboardCrumb.spec.ts carries
 *           the props/CSS side; THIS is the measured side the audit
 *           owns). The 90vw-ceiling key never renders (S-C1) — no
 *           upper-bound assertion lives here.
 *   cell 2  THE PILLS NEVER DROP (fix-mobile-parity-2, report 2): the
 *           compact rung is driven FOR REAL — a self-seeded fixture
 *           whose report REACHES rung 2 at 390 (ci-nightly's counters
 *           stay at rung 1; the icon-only class lives only at rung 2),
 *           every pill's RENDERED figure proven by a real box + no
 *           clip-path, cross-checked against the run's API counters
 *           so a stale-or-capped figure fails, not only a missing one.
 *   cell 3  THE DARK CONTRAST PAIR (fix-status-contrast's ink ruling,
 *           pinned at unit level in statusContrast.spec.ts): the
 *           capsule numeral's RESOLVED browser colors clear 4.5:1 on
 *           the fill in dark theme — the sweep's contrast cells
 *           regression-matter exactly this resolved-value drift.
 *
 * Modeled on listsMobile.e2e: a dedicated touch context with the
 * zero-failed-fetches guard mirrored inline (the `clean` fixture
 * binds to the fixture page — the nav.e2e precedent).
 */
import { test, expect } from './helpers'
import type { Browser, Page } from '@playwright/test'

const VW = 390
const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

/** the audit's touch context: 390, coarse pointer, the fetch guard attached */
async function auditContext(browser: Browser) {
  const context = await browser.newContext({
    baseURL,
    viewport: { width: VW, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  const page = await context.newPage()
  const failures: string[] = []
  page.on('response', (r) => {
    if (r.status() >= 400) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('requestfailed', (r) =>
    failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`),
  )
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  return { context, page, failures }
}

/** the seeded ci-nightly#1 run's id (the visual suite's own resolution) */
async function nightlyRunId(page: Page): Promise<string> {
  const res = await page.request.get('/api/v1/projects/demo/testruns?limit=100')
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  const run = body.data?.find((r) => r.externalRef === 'ci-nightly#1')
  expect(run, 'ci-nightly#1 seeded on the journey server').toBeTruthy()
  return run!.id
}

/** THE RUNG-2 FIXTURE (the opus fix round): ci-nightly#1's counters
 *  keep its report at rung 1 at 390 — the icon-only class this cell
 *  pins lives ONLY at rung 2, so the cell seeds its own surface once
 *  (idempotent by ref): a DEDICATED audit-pills project, never demo
 *  (a 19.8k-result run would move every other journey's seeded
 *  surface), one 19,839-result batch under the server's 20k batch
 *  cap (~25s the first seed, ~0.2s after). The counts ARE the
 *  owner's case shape: Σ ≥ 10k trips the ladder to rung 2 while
 *  failed sits under 10k — at rung 2 failed's alias IS its full
 *  figure ("9,876") while Σ's truncates ("19.8k"), exactly the pair
 *  the icon-only regression would eat. */
const PILLS_PROJECT = 'audit-pills'
const PILLS_REF = 'audit-pills-rung2#1'
const PILLS_COUNTS = [
  { status: 'failed', n: 9876 },
  { status: 'broken', n: 4321 },
  { status: 'passed', n: 5432 },
  { status: 'skipped', n: 210 },
] as const

async function pillsRunId(): Promise<string> {
  const list = (await (await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns?limit=10`)).json()) as {
    data?: { id: string; externalRef?: string }[]
  }
  const existing = list.data?.find((r) => r.externalRef === PILLS_REF)
  if (existing) return existing.id
  const created = await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ external_ref: PILLS_REF, title: 'Audit pills rung-2 fixture' }),
  })
  expect(created.ok, 'the fixture run creates').toBe(true)
  // the create answers the RAW testrun view (not an envelope) — the
  // demo seed's own `(data ?? body)` shape (web/scripts/demo-seed.sh)
  const createdBody = (await created.json()) as { id?: string; data?: { id: string } }
  const runId = createdBody.data?.id ?? createdBody.id ?? ''
  expect(runId, 'the create answers a run id').toBeTruthy()
  const results: unknown[] = []
  let seq = 0
  for (const { status, n } of PILLS_COUNTS) {
    for (let i = 0; i < n; i++) {
      seq += 1
      results.push({
        uuid: `audit-pills-${status}-${i}`,
        name: `audit pill ${status} #${String(seq).padStart(5, '0')}`,
        status,
        stage: 'finished',
        start: 1795470000000 + seq,
        stop: 1795470000000 + seq + 5,
      })
    }
  }
  const posted = await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}/results`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(results),
  })
  expect(posted.ok, `the fixture results post as ONE ${results.length}-result batch (under the 20k batch cap)`).toBe(true)
  // the ingest of a ~19.8k batch can outlive the POST response — poll
  // the run's OWN counters to the expected total BEFORE finishing (a
  // finish that races an in-flight batch cancels it: the run would
  // sit empty and the cell would fail on a fixture, not on the app)
  const expectedTotal = PILLS_COUNTS.reduce((acc, c) => acc + c.n, 0)
  for (let poll = 0; poll < 60; poll++) {
    const detail = (await (await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}`)).json()) as {
      data?: { counters?: { total?: number } }
    }
    if ((detail.data?.counters?.total ?? 0) >= expectedTotal) break
    if (poll === 59) throw new Error(`the fixture batch never landed (counters ${JSON.stringify(detail.data?.counters)})`)
    await new Promise((r) => setTimeout(r, 1000))
  }
  const fin = await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}/finish`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ finish_reason: 'explicit' }),
  })
  expect(fin.ok, 'the fixture run finishes').toBe(true)
  return runId
}

/** open the report and settle on the status row */
async function openReport(page: Page, runId: string, project = 'demo'): Promise<void> {
  await page.goto(`/projects/${project}/testruns/${runId}/report`)
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await page.waitForTimeout(400) // the tree's first expansion settles
}

/** the popover ENTRANCE is a scale transform (tor-scale-pop) and
 *  the follower only applies the width clamp after its first layout —
 *  a single boundingBox() samples mid-flight geometry (773px
 *  pre-clamp, ~0.97× during the pop). Wait for two identical reads. */
async function settledWidth(page: Page, locator: ReturnType<Page['locator']>): Promise<number> {
  let prev = -1
  for (let i = 0; i < 25; i++) {
    const b = await locator.boundingBox()
    const w = b ? Math.round(b.width * 10) / 10 : 0
    if (w > 0 && w === prev) return w
    prev = w
    await page.waitForTimeout(100)
  }
  throw new Error('the menu geometry never settled')
}

test("the switcher at 390: the menu is CONTENT-SIZED on its 240px floor with 44px rows, never the trigger's width", async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  await page.goto('/projects/demo/testruns')
  await page.waitForSelector('[data-testid="testrun-table"]')

  // THE LANDED, MEASURED INVARIANT (fix-mobile-parity-2 + the
  // master's spec ruling): the switcher's mobile menu is
  // CONTENT-SIZED between a 240px FLOOR and a 90vw CEILING — with
  // consistentMenuWidth=false the menu does NOT copy the collapsed
  // crumb trigger (~74px — the original "73px dropdown" bug); it
  // holds the floor and sizes to content.
  //
  // SCOPE NOTE (the audit's honesty rule — the suite pins only
  // LANDED fixes): the ceiling's menuProps WIDTH key
  // (min(90vw, max-content)) does not survive Naive's own style
  // binding — that key is GONE (fix-audit-cluster-1 landed S-C1's
  // fix shape: the class-route clamp). The ceiling now renders as
  // .tor-switcher-menu's max-width — 90vw, tightening to the
  // anchor-safe 300px at the ≤640 tier (vueuc's select follower
  // takes no horizontal shift) — and the long-named audit probe
  // project clamps instead of measuring 859px. The mobile-panel
  // "under 90vw is a regression" law applies to panels WITHOUT a
  // content-sized grammar (S-C4's 38vw/84vw panels) — the spec's
  // scenario names both grammars so they agree.
  const trigger = page.getByTestId('project-switcher')
  const triggerWidth = (await trigger.boundingBox())!.width
  await trigger.click()
  const menu = page.locator('.tor-switcher-menu')
  await expect(menu).toBeVisible()
  const floorWidth = await settledWidth(page, menu)
  expect(floorWidth, `the 240px floor holds (got ${floorWidth}px)`).toBeGreaterThanOrEqual(240)
  expect(floorWidth, `never the trigger's width — the original 73px bug (trigger ${triggerWidth}px, menu ${floorWidth}px)`).toBeGreaterThan(triggerWidth + 40)
  // THE CEILING (fix-audit-cluster-1, S-C1's fix shape): the
  // pathological long name clamps to the mobile cap — never past
  // the viewport, never the unclamped 859px
  expect(floorWidth, `the mobile cap holds (got ${floorWidth}px)`).toBeLessThanOrEqual(300.5)

  // the 44px rows: the option AND the All-projects action
  const rowBox = await menu.locator('.n-base-select-option').first().boundingBox()
  expect(rowBox!.height, `the option row is a >=44px touch target (got ${rowBox!.height}px)`).toBeGreaterThanOrEqual(43.5)
  const allBox = await menu.locator('.switcher-all').boundingBox()
  expect(allBox!.height, `the All-projects action is a >=44px touch target (got ${allBox!.height}px)`).toBeGreaterThanOrEqual(43.5)
  await page.keyboard.press('Escape')
  await expect(menu).toBeHidden()

  expect(failures, 'switcher cell: zero failed fetches').toEqual([])
  await context.close()
})

// QUARANTINE (openspec add-test-strategy, design 7.1 row 3; law L7; RULING R3):
// the form below RUNS the test and FAILS the run when it passes.
// Reason: the premise retired by the product's own improvement. The
//   audit-pills fixture (sum 19,839) was built so its status pills need
//   RUNG 2 at 390; since 8b5dd946 (2026-11-25) the selected sum chip no
//   longer grows and the 44px pointer blanket left base.css, so the five
//   pills (71/64/64/64/53 px) fill the 374px row to the pixel at RUNG 1
//   (overflow 0) and useNameFit.measure() never probes rung 2. The owner's
//   case shape improved; the fixture is 0px from the rung it expects.
//   NOT state: settled alone by task 5.7's isolated run on a freshly
//   seeded server (the probe: ~/.tmp-ci/ats-57-evidence/rung-probe.log).
// Owner: the frontend audit's follow-up (add-frontend-audit is archived;
//   the owner decides: re-tune the fixture so the premise holds with
//   margin, or retire this cell for the unit pin statusCountsRung.spec.ts).
//   Ledger: openspec/FOLLOWUPS.md, "The audit-pills fixture no longer
//   needs the second rung".
// Lift: delete this annotation the moment the test passes (the fixture
//   re-tuned, or the product regressing); until then the run reports it
//   as expected to fail, and an unexpected pass FAILS the run naming
//   this test (the self-expiry the ruling promises).
test.fail('the report status pills at 390: RUNG 2 — every pill keeps a real rendered figure, the figures match the API counters', async ({ browser }) => {
  test.setTimeout(180_000) // the one-time fixture seed measured ~30s (POST + counter settle); idempotent afterwards
  const { context, page, failures } = await auditContext(browser)
  const runId = await pillsRunId()
  await openReport(page, runId, PILLS_PROJECT)

  // THE RUNG FIRST (the opus fix round): the icon-only class lives at
  // rung 2 — a rung-1 surface (ci-nightly at 390) proves nothing
  // about the compact alias. This fixture's Σ 19,839 overflows
  // names-off at 390, so the ladder LANDS on 2; if that ever stops
  // holding, the cell fails HERE instead of passing vacuously.
  const row = page.locator('.rp-statusrow')
  await expect(row).toBeVisible()
  await expect(row, 'the surface reaches the compact rung (rung 2) at this width').toHaveAttribute('data-rung', '2')

  const pills = row.locator('.pill')
  await expect(pills.first()).toBeVisible()
  const count = await pills.count()
  expect(count, 'the status row renders its pills').toBeGreaterThanOrEqual(5)

  // every pill carries a RENDERED figure — proven as a REAL BOX, not
  // a visibility technicality: Playwright counts a 1px clipped box as
  // visible and toHaveText reads hidden text, so the DOM-level drop
  // (the icon-only regression) is caught by GEOMETRY — the rendered
  // figure at rung 2 is the compact alias (the full one is sr-only,
  // still attached and still read; the unit tier's cascade pin in
  // statusCountsRung.spec.ts owns that side)
  for (let i = 0; i < count; i++) {
    const fig = pills.nth(i).locator('.tsc-compact')
    await expect(fig, `pill ${i}: the compact alias rides the pill`).toBeAttached()
    await expect(fig, `pill ${i}: the figure is a number`).toHaveText(/\d/)
    const box = await fig.boundingBox()
    expect(box, `pill ${i}: the rendered figure has a real box`).toBeTruthy()
    expect(box!.width, `pill ${i}: the figure's box is >=4px wide (a 1px sr-only clip-box is NOT a rendered figure)`).toBeGreaterThanOrEqual(4)
    const geom = await fig.evaluate((el) => {
      const cs = getComputedStyle(el)
      return { display: cs.display, clipPath: cs.clipPath }
    })
    expect(geom.display, `pill ${i}: the figure is displayed`).not.toBe('none')
    expect(geom.clipPath, `pill ${i}: no clip-path on the RENDERED figure (the sr-only recipe must never reach it)`).toBe('none')
  }

  // the VALUES cross-check against the run's own counters (the
  // lane's can-fail proof: a stale or capped figure fails, not only a
  // missing one). failed sits UNDER 10k — its VISIBLE alias IS the
  // full figure (the owner's exact complaint); Σ is OVER 10k — its
  // sr-only full figure still carries the API total while the alias
  // truncates
  const detail = (await (await page.request.get(`/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}`)).json()).data as {
    counters: { failed: number; total: number }
  }
  const failed = row.locator('.pill.failed')
  await expect(failed, 'the failed pill renders').toHaveCount(1)
  // sub-10k: the VISIBLE alias IS the full (locale-formatted) figure —
  // the owner's exact complaint, asserted on the text the eye sees
  await expect(failed.locator('.tsc-compact')).toHaveText(detail.counters.failed.toLocaleString('en-US'))
  const total = row.locator('.pill.total')
  await expect(total, 'the Σ pill renders').toHaveCount(1)
  await expect(total.locator('.tsc-full')).toHaveText(detail.counters.total.toLocaleString('en-US'))
  await expect(total.locator('.tsc-compact'), 'the Σ alias truncates (it must differ from the full figure at this scale)').not.toHaveText(detail.counters.total.toLocaleString('en-US'))

  expect(failures, 'pills cell: zero failed fetches').toEqual([])
  await context.close()
})

test('the dark-theme status pair: the capsule numeral clears 4.5:1 on its fill (the resolved ink ruling)', async ({ browser }) => {
  const context = await browser.newContext({ baseURL, viewport: { width: 1440, height: 900 } })
  const page = await context.newPage()
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.addInitScript(() => {
    try {
      localStorage.setItem('testorama.theme', 'dark')
    } catch {
      /* private mode: falls back to the emulated scheme */
    }
  })
  const runId = await nightlyRunId(page)
  await openReport(page, runId)
  // the theme applied (the html carries the dark data attribute)
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')

  // measure the RESOLVED pair in the page: the figure's ink vs the
  // nearest non-transparent ancestor fill (the capsule), WCAG 2.x math
  const ratio = await page.evaluate((statusClass) => {
    const pill = document.querySelector(`.rp-statusrow .pill.${statusClass}`)
    if (!pill) throw new Error(`the ${statusClass} pill is missing`)
    const fig = pill.querySelector<HTMLElement>('.tsc-full, .tsc-compact')
    if (!fig) throw new Error('the figure is missing')
    const parse = (c: string): [number, number, number, number] | null => {
      const m = /rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)(?:[,\s/]+([\d.]+))?\)/.exec(c)
      return m ? [+m[1]!, +m[2]!, +m[3]!, m[4] === undefined ? 1 : +m[4]] : null
    }
    let node: HTMLElement | null = fig
    let bg: [number, number, number, number] | null = null
    while (node && node !== document.documentElement) {
      const c = getComputedStyle(node).backgroundColor
      const p = parse(c)
      if (p && p[3] > 0) {
        bg = p
        break
      }
      node = node.parentElement
    }
    const ink = parse(getComputedStyle(fig).color)
    if (!bg || !ink) throw new Error(`unresolvable pair: ink=${ink} bg=${bg}`)
    // composite any alpha over the canvas chain is approximated by the
    // walk above (the capsule law: an OPAQUE fill — alpha 1 expected)
    const lum = (r: number, g: number, b: number) => {
      const f = (v: number) => {
        const s = v / 255
        return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      }
      return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
    }
    const l1 = lum(ink[0], ink[1], ink[2])
    const l2 = lum(bg[0], bg[1], bg[2])
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)
  }, 'failed')

  expect(ratio, `the failed capsule's numeral clears 4.5:1 in dark (measured ${ratio.toFixed(2)}:1)`).toBeGreaterThanOrEqual(4.5)

  // the Σ pill's neutral pair too (the audit's dark pair is a PAIR of
  // pills: the status hue and the neutral total)
  const totalRatio = await page.evaluate(() => {
    const pill = document.querySelector('.rp-statusrow .pill.total')
    const fig = pill?.querySelector<HTMLElement>('.tsc-full, .tsc-compact')
    if (!pill || !fig) throw new Error('the total pill/figure is missing')
    const parse = (c: string): [number, number, number, number] | null => {
      const m = /rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)(?:[,\s/]+([\d.]+))?\)/.exec(c)
      return m ? [+m[1]!, +m[2]!, +m[3]!, m[4] === undefined ? 1 : +m[4]] : null
    }
    let node: HTMLElement | null = fig
    let bg: [number, number, number, number] | null = null
    while (node && node !== document.documentElement) {
      const p = parse(getComputedStyle(node).backgroundColor)
      if (p && p[3] > 0) {
        bg = p
        break
      }
      node = node.parentElement
    }
    const ink = parse(getComputedStyle(fig).color)
    if (!bg || !ink) throw new Error('unresolvable pair')
    const lum = (r: number, g: number, b: number) => {
      const f = (v: number) => {
        const s = v / 255
        return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      }
      return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
    }
    const l1 = lum(ink[0], ink[1], ink[2])
    const l2 = lum(bg[0], bg[1], bg[2])
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)
  })
  expect(totalRatio, `the Σ capsule's numeral clears 4.5:1 in dark (measured ${totalRatio.toFixed(2)}:1)`).toBeGreaterThanOrEqual(4.5)

  await context.close()
})

/** THE SWEEP'S OWN RESOLUTION (the failed result for the S-C2 cells):
 *  the newest finished run's first failed/broken result — exactly
 *  what the sweep materializes for the report-external cell (the
 *  overflow class was measured on THIS result's traceback). */
async function sweepFailedResult(page: Page): Promise<{ run: string; result: string }> {
  const runs = (await (await page.request.get('/api/v1/projects/demo/testruns?limit=100')).json()) as {
    data?: { id: string; counters?: { total?: number } }[]
  }
  const finished = runs.data?.find((r) => (r.counters?.total ?? 0) > 0)
  expect(finished, 'a finished demo run').toBeTruthy()
  const res = (await (await page.request.get(`/api/v1/projects/demo/testruns/${finished!.id}/results?limit=200`)).json()) as {
    data?: { id: string; status: string }[]
  }
  const failed = res.data?.find((r) => r.status === 'failed' || r.status === 'broken') ?? res.data?.[0]
  expect(failed, 'a failed result on the finished run').toBeTruthy()
  return { run: finished!.id, result: failed!.id }
}

test('the overflow-uniformity cells at 390: report-external and report-compare never scroll sideways (S-C2)', async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  const { run, result } = await sweepFailedResult(page)

  // BEFORE (smoke-9255f74c): report-external scrollWidth 669 > 390
  // (the traceback island held at the longest code line), report-
  // compare 396 (the head's nowrap texts could not shrink). AFTER:
  // documentElement.scrollWidth == the viewport — measured, the
  // sweep's own gate.
  await page.goto(`/projects/demo/testruns/${run}/report/external/${result}`)
  await page.waitForSelector('[data-testid="report-external"]')
  await page.waitForTimeout(800)
  let sw = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(sw, `report-external never scrolls sideways (scrollWidth ${sw} > 390)`).toBeLessThanOrEqual(390)

  await page.goto(`/testruns/${run}/report/compare-awesome-testorama`)
  await page.waitForTimeout(1500)
  sw = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(sw, `report-compare never scrolls sideways (scrollWidth ${sw} > 390)`).toBeLessThanOrEqual(390)

  expect(failures, 'overflow cells: zero failed fetches').toEqual([])
  await context.close()
})

test('the new-dashboard popover at 390 spans >=90vw (S-C4, the >=90vw law for panels WITHOUT a content-sized grammar)', async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  await page.goto('/spaces/general/projects/demo/dashboards/manage')
  await page.waitForSelector('[data-testid="new-dashboard"]')

  // BEFORE: 0.841 (84vw — a 300px form in a 390 viewport). AFTER: the
  // ≤640 tier spans 92vw. Measured against the POPOVER box (the
  // follower content), the sweep's own panel-of-record.
  await page.getByTestId('new-dashboard').click()
  const panel = page.locator('.new-dash-pop')
  await expect(panel).toBeVisible()
  await page.waitForTimeout(400)
  const box = await panel.boundingBox()
  expect(box, 'the popover measures').toBeTruthy()
  const ratio = box!.width / VW
  expect(ratio, `the form popover spans >=90vw at 390 (got ${(ratio * 100).toFixed(1)}vw)`).toBeGreaterThanOrEqual(0.9)
  await page.keyboard.press('Escape')

  expect(failures, 'popover cell: zero failed fetches').toEqual([])
  await context.close()
})

// QUARANTINE (openspec add-test-strategy, design 7.1 row 4; law L7; RULING R3):
// the form below RUNS the test and FAILS the run when it passes.
// Reason: 39 interactive boxes on the defects surface measure under 44px at
//   390 with a coarse pointer (the sweep's own INT selector, measured
//   below): the registry toolbar (registry-zen/help/menu 30x30), the filter
//   cluster (24x24), the status segment, the overview chips (ov-* 20px),
//   the group buttons, the root breadcrumb link "a 135x39" and
//   "button[registry-help] 30x30" (the two the ledger had not named).
//   A TRUE RED: the ledger's smaller controls (openspec/FOLLOWUPS.md,
//   "Smaller controls at 390, outside the icon change"). Settled red
//   alone by task 5.1's isolated run on a freshly seeded server.
// Owner: the 44px change (the touch-target law for the smaller controls).
// Lift: delete this annotation the moment the test passes; until then the
//   run reports it as expected to fail, and an unexpected pass FAILS the
//   run naming this test (the self-expiry the ruling promises).
test.fail('the coarse-pointer floor at 390: zero interactive boxes under 44px on the defects surface (S-C5)', async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  await page.goto('/projects/demo/defects')
  await page.waitForSelector('[data-testid="defect-search-input"]')
  await page.waitForTimeout(600)

  // The sweep's own measurement, verbatim: the INT selector's visible
  // boxes at 390 (coarse pointer) — every one >=44x44 on its OWN box
  // (the ::before hit-box technique never reads clean here). BEFORE:
  // 36+ boxes under 44 on this surface; AFTER: zero.
  const small = await page.evaluate(() => {
    const INT = 'button, a[href], input, select, textarea, summary, [role="combobox"], [role="button"], [role="tab"], [role="switch"], [role="checkbox"], [role="menuitem"], [role="option"]'
    const out: string[] = []
    for (const el of document.querySelectorAll(INT)) {
      const cs = getComputedStyle(el)
      if (cs.display === 'none' || cs.visibility === 'hidden' || Number(cs.opacity) === 0) continue
      const r = el.getBoundingClientRect()
      if (r.width < 1 || r.height < 1) continue
      if (r.width < 44 || r.height < 44) {
        const tid = (el as HTMLElement).dataset?.testid
        out.push(`${el.tagName.toLowerCase()}${tid ? `[${tid}]` : ''} ${Math.round(r.width)}x${Math.round(r.height)}`)
      }
    }
    return out
  })
  expect(small, `every interactive box is >=44px at coarse pointer (under-44: ${JSON.stringify(small.slice(0, 6))})`).toEqual([])

  expect(failures, 'coarse-floor cell: zero failed fetches').toEqual([])
  await context.close()
})
