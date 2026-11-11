/**
 * Journey: the live-upload tree merge (fix-live-tree-merge) — the
 * owner's evidence against the REAL stack, not a mock: a LIVE test run
 * streams result batches through the public API while its report tree
 * renders in the browser; the SSE chain (result.ingested → debounced
 * settle → tree refresh) must MERGE, never rebuild.
 *
 *   collapsed stays collapsed — the group the reader closed before the
 *                      waves stays closed through every one of them
 *   open stays open    — and the open group's row keeps its DOM
 *                      identity (a pinned probe attribute survives:
 *                      no wholesale rebuild, no remount)
 *   new nodes inherit  — a suite that appears MID-STREAM renders
 *                      collapsed, never auto-expanded by the merge
 *   counts tick        — every streamed leaf lands under its group,
 *                      and the run total climbs with the waves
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
  const waves: SeededResult[][] = [
    [result(SUITE_A, 'passed', t0 + 9000)],
    [result(SUITE_A, 'passed', t0 + 10000), result(SUITE_G, 'passed', t0 + 10500)], // Gamma is NEW
    [result(SUITE_A, 'failed', t0 + 11000)],
  ]
  let landed = batch1.length
  for (const batch of waves) {
    await upload(page, runId, batch)
    landed += batch.length
    // the settle lands: every leaf streamed into the OPEN group is
    // visible (leaves under Beta/the new suite are correctly HIDDEN —
    // collapsed groups never expose their children)
    for (const r of batch) {
      if (r.labels[0]!.value !== SUITE_A) continue
      await expect(page.locator(`[data-testid="tree-node-${r.name}"]`)).toBeVisible()
    }
    // MERGE, NOT REBUILD:
    await expect(beta).toHaveAttribute('aria-expanded', 'false') // collapsed STAYS collapsed
    await expect(alpha).toHaveAttribute('aria-expanded', 'true') // open stays open
    // the pinned row is the SAME DOM node (counts ticked in place)
    const probe = await page.evaluate(
      ([sel]) => (document.querySelector(sel as string) as HTMLElement | null)?.dataset.mergeProbe,
      [`[data-testid="tree-node-${SUITE_A}"]`],
    )
    expect(probe, 'the open group row never rebuilt (the probe attribute survived)').toBe('pinned')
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
