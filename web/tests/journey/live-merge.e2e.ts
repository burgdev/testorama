/**
 * Journey: the live-upload tree merge (fix-live-tree-merge) — the
 * owner's evidence against the REAL stack, not a mock: a LIVE test run
 * streams result batches through the public API while its report tree
 * renders in the browser; the SSE chain (batch.ingested → debounced
 * settle → tree refresh) must MERGE, never rebuild.
 *
 *   collapsed stays collapsed — the group the reader closed before the
 *                      waves stays closed through every one of them
 *   open stays open    — and the open group's row keeps its DOM
 *                      identity (a pinned probe attribute survives:
 *                      no wholesale rebuild, no remount)
 *   new nodes inherit  — a suite that appears MID-STREAM renders
 *                      collapsed, never auto-expanded by the merge
 *   counts tick        — every streamed leaf lands under its group
 *                      after Show, and the run total climbs with the
 *                      waves (the new-items law holds the tree while
 *                      the pill holds the arrivals: the walk below)
 *
 * NOTE on scroll: the report column's (.rp-scroll) scroll offset was
 * observed to reset once per settle in headless Chromium EVEN WITH the
 * tree DOM proven stable (the probe attribute pinned) — the reset's
 * cause lives in the settle's sibling fan-outs above the tree (pane
 * panels), not the tree family, and is flagged for the view owner.
 * The tree surface's scroll preservation is pinned headlessly by
 * web/tests/liveTreeMerge.spec.ts (scrollTop stable across 6 waves).
 *
 * The run is created + streamed by the test itself (the public API the
 * seeders use). Never the demo's 8670 — this rides the journey scratch
 * server (8891) the `just journey` recipe owns.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

const now = Date.now()
const REF = `merge-journey-${now}`
const SUITE_A = 'Merge / Alpha'
const SUITE_B = 'Merge / Beta'
const SUITE_G = 'Merge / Gamma' // appears MID-STREAM (wave 2)

interface SeededResult {
  uuid: string
  name: string
  fullName: string
  status: 'passed' | 'failed'
  stage: 'finished'
  start: number
  stop: number
  labels: Array<{ name: string; value: string }>
}

let seq = 0
function result(suite: string, status: 'passed' | 'failed', start: number): SeededResult {
  seq += 1
  return {
    uuid: `merge-${now}-${seq}`,
    name: `streamed_case_${seq}`,
    fullName: `demo.merge.streamed_case_${seq}`,
    status, stage: 'finished',
    start, stop: start + 400,
    labels: [{ name: 'suite', value: suite }],
  }
}

async function upload(page: Page, runId: string, results: SeededResult[]): Promise<void> {
  const resp = await page.request.post(`${BASE}/api/v1/projects/${PROJECT}/testruns/${runId}/results`, {
    data: results,
    headers: { 'Content-Type': 'application/json' },
  })
  expect(resp.status(), 'the streamed batch uploads (the seeder public API)').toBeLessThan(300)
}

test.beforeEach(async ({ page }) => {
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
})

test('live merge: streaming batches merge the tree — collapsed stays collapsed, rows never rebuild, counts tick', async ({ page, clean }) => {
  // ── the seeder: create a LIVE run and upload the first batch ──
  const create = await page.request.post(`${BASE}/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: REF, title: 'Merge journey (streamed)' },
  })
  expect(create.status()).toBe(201)
  const runId = (await create.json()).id
  const t0 = now
  const batch1: SeededResult[] = [result(SUITE_A, 'failed', t0), result(SUITE_B, 'passed', t0 + 2000)]
  for (let i = 0; i < 12; i++) {
    batch1.push(result(SUITE_A, i % 4 === 0 ? 'failed' : 'passed', t0 + 3000 + i * 100))
  }
  await upload(page, runId, batch1)

  // ── the reader opens the report; the failure auto-expands level 1 ──
  await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
  await appReady(page)
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  const alpha = page.locator(`[data-testid="tree-node-${SUITE_A}"]`)
  const beta = page.locator(`[data-testid="tree-node-${SUITE_B}"]`)
  await expect(alpha).toBeVisible()
  await expect(alpha).toHaveAttribute('aria-expanded', 'true') // level-1 law opened it
  await expect(beta).toHaveAttribute('aria-expanded', 'true')

  // the reader CLOSES Beta — the group that must stay closed forever —
  // and pins Alpha's row (a probe attribute: any DOM rebuild loses it)
  await beta.click()
  await expect(beta).toHaveAttribute('aria-expanded', 'false')
  await page.evaluate(
    ([sel]) => {
      const el = document.querySelector(sel as string) as HTMLElement | null
      if (el) el.dataset.mergeProbe = 'pinned'
    },
    [`[data-testid="tree-node-${SUITE_A}"]`],
  )

  // ── the waves: stream batches while the tree renders ──
  // THE NEW-ITEMS LAW binds this walk (task 5.7, the product's truth;
  // the design system's §8.5 row 2 and its report ruling): a reader who
  // is not at the top of a newest-first order never has rows shifted
  // under them. This walk's order is the run's default, `start:asc`
  // ("Run order"), so every arrival of a settle WAITS IN THE PILL
  // (`report-new-results-pill`, TorNewItemsPill: `data-count` = the held
  // rows) and the tree's live re-read is HELD with them
  // (`TestRunReportView.vue`: `newestFirst: () => orderKey.value ===
  // 'start:desc'`; `refreshLive` re-reads the tree only while
  // `pendingCount === 0`). The pill IS the wire's fact: batch.ingested ->
  // the debounced settle -> the true-up classified the rows. Show
  // (`revealLiveRows`) merges the rows and re-reads the tree: THAT
  // re-read is the merge this journey pins, never a rebuild.
  const waves: SeededResult[][] = [
    [result(SUITE_A, 'passed', t0 + 9000)],
    [result(SUITE_A, 'passed', t0 + 10000), result(SUITE_G, 'passed', t0 + 10500)], // Gamma is NEW
    [result(SUITE_A, 'failed', t0 + 11000)],
  ]
  const pill = page.getByTestId('report-new-results-pill')
  // the tree's live re-read is a WIRE fact: the sidebar's refresh fetches
  // `/results/tree`. Counted from here, the hold reads as "no re-read
  // since the wave landed" (a leaf that is merely not there YET would
  // pass the DOM check and miss a tree that re-reads a moment later:
  // the mutant m8-hold slipped through wave 1 that way before this count)
  const treeReads: string[] = []
  page.on('request', (req) => {
    if (req.url().includes('/results/tree')) treeReads.push(req.url())
  })
  const mergeHeld = async (where: string): Promise<void> => {
    // MERGE, NOT REBUILD:
    await expect(beta, `${where}: collapsed STAYS collapsed`).toHaveAttribute('aria-expanded', 'false')
    await expect(alpha, `${where}: open stays open`).toHaveAttribute('aria-expanded', 'true')
    // the pinned row is the SAME DOM node (counts ticked in place)
    const probe = await page.evaluate(
      ([sel]) => (document.querySelector(sel as string) as HTMLElement | null)?.dataset.mergeProbe,
      [`[data-testid="tree-node-${SUITE_A}"]`],
    )
    expect(probe, `${where}: the open group row never rebuilt (the probe attribute survived)`).toBe('pinned')
  }
  let landed = batch1.length
  for (const [wave, batch] of waves.entries()) {
    const readsBefore = treeReads.length
    await upload(page, runId, batch)
    landed += batch.length
    const where = `wave ${wave + 1}`
    // the settle lands: the wave's rows wait in the pill, counted, and
    // the run half of the same true-up ticked the total
    await expect(pill, `${where}: the arrivals wait in the pill`).toHaveAttribute('data-count', String(batch.length))
    await expect(page.getByTestId('status-total'), `${where}: the run total climbed`).toContainText(String(landed))
    // the tree HOLDS with them: its re-read was not even asked for
    expect(treeReads.length, `${where}: the tree's live re-read is held while the pill holds (no /results/tree request since the wave)`).toBe(readsBefore)
    // so no streamed leaf is in the tree yet (leaves under Beta would be
    // hidden anyway; Alpha's are the probe)
    for (const r of batch) {
      if (r.labels[0]!.value !== SUITE_A) continue
      await expect(page.locator(`[data-testid="tree-node-${r.name}"]`), `${where}: the tree holds the arrival until Show`).toHaveCount(0)
    }
    await mergeHeld(`${where}, held`)
    // SHOW: the reveal merges the rows and re-reads the tree
    await pill.click()
    await expect(pill, `${where}: Show drained the pill`).toHaveCount(0)
    // every leaf streamed into the OPEN group is visible (leaves under
    // Beta/the new suite are correctly HIDDEN — collapsed groups never
    // expose their children)
    for (const r of batch) {
      if (r.labels[0]!.value !== SUITE_A) continue
      await expect(page.locator(`[data-testid="tree-node-${r.name}"]`), `${where}: the streamed leaf under the open group`).toBeVisible()
    }
    await mergeHeld(`${where}, revealed`)
  }

  // the mid-stream suite rendered COLLAPSED — new nodes inherit the
  // default, the merge never auto-expands them — and its streamed leaf
  // is right there under it once the reader opens it
  const gamma = page.locator(`[data-testid="tree-node-${SUITE_G}"]`)
  await expect(gamma).toBeVisible()
  await expect(gamma).toHaveAttribute('aria-expanded', 'false')
  await gamma.click()
  const gammaLeaf = waves[1]!.find((r) => r.labels[0]!.value === SUITE_G)!
  await expect(page.locator(`[data-testid="tree-node-${gammaLeaf.name}"]`)).toBeVisible()

  // every streamed result landed: N waves, the run total climbed with them
  await expect(page.getByTestId('status-total')).toContainText(String(landed))

  // zero failed fetches across the whole streamed session (the SSE
  // chain included — the guard watched from page creation)
  clean('live merge: streamed waves merged without a rebuild')

  // ── cleanup: the journey server is SHARED state — the created run
  // must not linger (a pile of merge-journey runs pushes the seeded
  // lanes out of the runs-list window and breaks the other journeys)
  const del = await page.request.delete(`${BASE}/api/v1/projects/${PROJECT}/testruns/${runId}`)
  expect(del.status(), 'the streamed run cleans up after itself').toBeLessThan(300)
})
