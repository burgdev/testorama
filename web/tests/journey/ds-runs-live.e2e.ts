/**
 * ds-runs-live (add-design-system S5, task 5): the zone's LIVE-LAYER
 * journey on the real stack (DESIGN §8.5, §9's S5 row — the S5 line):
 *
 *   runs-held      a new testrun arriving while the reader is scrolled
 *                  DOWN waits in the TorNewItemsPill — no row shifts
 *                  under them, the list's first row keeps its identity;
 *                  the pill's Show merges the arrival and scrolls to it
 *   runs-land      at the TOP of the newest-first list with the pointer
 *                  clear the arrival lands directly (no pill)
 *   cases-held     the cases list holds a first_seen arrival the same
 *                  way (the health sort is not newest-first: arrivals
 *                  NEVER land in it, the pill is the only path)
 *
 * The arrivals are REAL: runs are created and results uploaded through
 * the public API on the journey scratch server (the seeder's own
 * channel), so the SSE chain (testrun.started / testcase.first_seen →
 * the debounced page-one merge → useLiveList's where-is-the-user
 * verdict) runs exactly as it does for a user.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

const now = Date.now()

/** THE ROW-COUNT PRECONDITION of the scrolled-down walk (task 5.3; the
 *  numbers are task 5.1's measurements on the journey viewport, 1440x900,
 *  where the shell's `<main>` is 852px tall): the runs list renders
 *  about 44.45px a row over about 229px of chrome, so the fresh seed's
 *  16 runs let `<main>` scroll only 123px and the walk's `scrollTop > 300`
 *  was UNREACHABLE (the old journey read that clamp after a fixed
 *  sleep and blamed the clock). The walk wheels 600px and asserts 300:
 *  the walk's list holds SCROLL_ROWS fill runs (idempotent by ref),
 *  which leaves a scroll range of about 1155px (3.85x the 300 asserted,
 *  1.9x the wheel's own 600; a 44px row, the 44px law's floor, still
 *  leaves 1137px), and the RANGE is then asserted as the fact it is.
 *
 *  A DEDICATED project, never demo (the audit-cells principle): the
 *  newest-first list mounts only the viewport's rows, so two dozen newer
 *  rows in demo pushed the seeded runs (ci-nightly#1, the oldest) out
 *  of the mounted window and every later journey that opens demo's
 *  list looking for them went red (the first edited-suite run of task
 *  5.2, recorded). Here the fill, the anchor and the arrival all land
 *  in SCROLL_PROJECT; demo's seeded surface is untouched. */
const SCROLL_PROJECT = 's5-scroll'
const SCROLL_ROWS = 40
const RANGE_NEEDED = 600

/** fill the walk's project with `SCROLL_ROWS` runs through the public
 *  API (the seeder's own channel; the project is auto-created with the
 *  first testrun); every row unique and idempotent by ref */
async function topUpRuns(page: Page): Promise<void> {
  for (let i = 0; i < SCROLL_ROWS; i++) {
    const resp = await page.request.post(`${BASE}/api/v1/projects/${SCROLL_PROJECT}/testruns`, {
      data: { external_ref: `s5-fill-${i}`, title: `S5 scroll fill ${i}` },
    })
    expect([200, 201], `the fill run s5-fill-${i} creates or already exists`).toContain(resp.status())
  }
}

/** create one finished run with a single result (the public API the
 *  seeders ride); every field is unique per journey run */
async function createRun(page: Page, ref: string, project = PROJECT): Promise<string> {
  const create = await page.request.post(`${BASE}/api/v1/projects/${project}/testruns`, {
    data: { external_ref: ref, title: `S5 live journey ${ref}` },
  })
  expect(create.status(), 'the journey run creates (the seeder API)').toBe(201)
  const runId = ((await create.json()) as { id: string }).id
  const upload = await page.request.post(`${BASE}/api/v1/projects/${project}/testruns/${runId}/results`, {
    data: [
      {
        uuid: `${ref}-r1`,
        name: 's5_journey_case',
        fullName: `demo.s5.journey_${ref.replace(/[^a-z0-9]/gi, '_')}`,
        status: 'passed',
        stage: 'finished',
        start: now,
        stop: now + 100,
        labels: [{ name: 'suite', value: 'S5 live' }],
      },
    ],
    headers: { 'Content-Type': 'application/json' },
  })
  expect(upload.status(), 'the journey result uploads').toBeLessThan(300)
  return runId
}

test.beforeEach(async ({ page }) => {
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
})

test('runs list: an arrival while scrolled down waits in the pill; Show reveals it at the top', async ({ page, clean }) => {
  // THE PRECONDITION, stated and checked (SCROLL_ROWS above): fill the
  // walk's project FIRST, through the public API, so the anchor below
  // stays the newest row; then the walk enters that project by URL
  // (the beforeEach's demo page is this journey's starting point only)
  await topUpRuns(page)
  // seed the list with a distinguishable top row
  const anchorRef = `s5-hold-${now}`
  await createRun(page, anchorRef, SCROLL_PROJECT)
  await page.goto(`/projects/${SCROLL_PROJECT}/testruns`)
  await appReady(page)
  const table = page.locator('[data-testid="testrun-table"]')
  await expect(table).toBeVisible()
  // created:desc puts the anchor at the top (the mounted window's
  // first row IS the list's first row while the reader is at the top)
  await expect(page.locator('[data-testrun] .ref').first()).toContainText(anchorRef)
  // the list must be tall enough to scroll (a list shorter than the
  // viewport cannot be scrolled down, whatever the clock does)
  const scrollRange = () =>
    page.evaluate(() => {
      const main = document.querySelector('main') as HTMLElement
      return main.scrollHeight - main.clientHeight
    })
  await expect
    .poll(scrollRange, `the precondition: <main> scrolls at least ${RANGE_NEEDED}px with ${SCROLL_ROWS} runs`)
    .toBeGreaterThanOrEqual(RANGE_NEEDED)

  // the reader scrolls DOWN into the walked list (away from the top).
  // The PER-PANE LAW scrolls the shell's <main> (the table's own
  // .tscroll is horizontal-only) — the wheel over the table scrolls
  // exactly what a user's would. The POSITION is the fact waited on
  // (law L1: never a fixed sleep): poll it past the 300 the walk needs.
  const tableBox = await page.locator('[data-testid="testrun-table"]').boundingBox()
  await page.mouse.move((tableBox?.x ?? 400) + 200, (tableBox?.y ?? 300) + 200)
  await page.mouse.wheel(0, 600)
  const mainScrollTop = () => page.evaluate(() => document.querySelector('main')!.scrollTop)
  await expect.poll(mainScrollTop, 'the wheel took <main> down the list').toBeGreaterThan(300)

  // the arrival: a real run create fires testrun.started → the
  // debounced page-one merge → useLiveList holds it (not at top)
  const heldRef = `s5-pill-${now}`
  await createRun(page, heldRef, SCROLL_PROJECT)

  // the pill announces the held arrival. The virtual window mounts
  // only the viewport's rows ([data-testrun] is NOT the list order),
  // so "nothing shifted" is the SCROLL: the reader stays where the
  // wheel left them (the browser's scroll anchoring absorbs the
  // pill's own height — the CONTENT offset never moves)
  const pill = page.getByTestId('runs-new-items')
  await expect(pill, 'the held arrival surfaces in the pill').toBeVisible({ timeout: 15_000 })
  await expect(pill).toContainText('1 new test run')
  // an immediate read: the reader must STILL be where the wheel left
  // them (nothing shifted under them); polling here would wait for a
  // move that must never come
  expect(await mainScrollTop()).toBeGreaterThan(300)

  // Show: the row merges at the top and the scroll returns to it
  await pill.click()
  await expect(page.locator('[data-testrun] .ref').first()).toContainText(heldRef, { timeout: 10_000 })
  expect(await page.evaluate(() => document.querySelector('main')!.scrollTop)).toBeLessThan(120)
  await expect(pill).toBeHidden()
  clean('the runs pill held + revealed one real arrival')
})

test('runs list: at the top with the pointer clear, the arrival lands (no pill)', async ({ page, clean }) => {
  const landedRef = `s5-land-${now}`
  await createRun(page, landedRef)

  // at the top (a fresh landing), newest-first: the row lands directly
  await expect(page.locator('[data-testrun] .ref').first()).toContainText(landedRef, { timeout: 15_000 })
  await expect(page.getByTestId('runs-new-items')).toBeHidden()
  clean('a run arriving at the top of the runs list lands without the pill')
})

test('cases list: a first_seen arrival waits in the pill (the health sort never auto-lands)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testcases`)
  await appReady(page)
  await expect(page.getByTestId('cases-list')).toBeVisible()

  // the default view is the HEALTH sort (not time-ordered): arrivals
  // would land mid-list — useLiveList holds them, always
  const caseRef = `s5-case-${now}`
  await createRun(page, caseRef) // the new fullName fires testcase.first_seen

  const pill = page.getByTestId('cases-new-items')
  await expect(pill, 'the first_seen arrival surfaces in the cases pill').toBeVisible({ timeout: 20_000 })
  await expect(pill).toContainText('1 new case')

  // Show: the case enters the loaded set (the list re-derives its
  // health position from the merged rows)
  await pill.click()
  await expect(page.getByTestId('cases-list')).toContainText('s5_journey_case', { timeout: 10_000 })
  clean('the cases pill held + revealed one real first_seen arrival')
})
