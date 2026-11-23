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

/** create one finished run with a single result (the public API the
 *  seeders ride); every field is unique per journey run */
async function createRun(page: Page, ref: string): Promise<string> {
  const create = await page.request.post(`${BASE}/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: ref, title: `S5 live journey ${ref}` },
  })
  expect(create.status(), 'the journey run creates (the seeder API)').toBe(201)
  const runId = ((await create.json()) as { id: string }).id
  const upload = await page.request.post(`${BASE}/api/v1/projects/${PROJECT}/testruns/${runId}/results`, {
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
  // seed the list with a distinguishable top row
  const anchorRef = `s5-hold-${now}`
  await createRun(page, anchorRef)
  await page.reload()
  await appReady(page)
  const table = page.locator('[data-testid="testrun-table"]')
  await expect(table).toBeVisible()
  // created:desc puts the anchor at the top (the mounted window's
  // first row IS the list's first row while the reader is at the top)
  await expect(page.locator('[data-testrun] .ref').first()).toContainText(anchorRef)

  // the reader scrolls DOWN into the walked list (away from the top).
  // The PER-PANE LAW scrolls the shell's <main> (the table's own
  // .tscroll is horizontal-only) — the wheel over the table scrolls
  // exactly what a user's would
  const tableBox = await page.locator('[data-testid="testrun-table"]').boundingBox()
  await page.mouse.move((tableBox?.x ?? 400) + 200, (tableBox?.y ?? 300) + 200)
  await page.mouse.wheel(0, 600)
  await page.waitForTimeout(400)
  const scrolledTo = await page.evaluate(() => document.querySelector('main')!.scrollTop)
  expect(scrolledTo).toBeGreaterThan(300)

  // the arrival: a real run create fires testrun.started → the
  // debounced page-one merge → useLiveList holds it (not at top)
  const heldRef = `s5-pill-${now}`
  await createRun(page, heldRef)

  // the pill announces the held arrival. The virtual window mounts
  // only the viewport's rows ([data-testrun] is NOT the list order),
  // so "nothing shifted" is the SCROLL: the reader stays where the
  // wheel left them (the browser's scroll anchoring absorbs the
  // pill's own height — the CONTENT offset never moves)
  const pill = page.getByTestId('runs-new-items')
  await expect(pill, 'the held arrival surfaces in the pill').toBeVisible({ timeout: 15_000 })
  await expect(pill).toContainText('1 new testrun')
  expect(await page.evaluate(() => document.querySelector('main')!.scrollTop)).toBeGreaterThan(300)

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
