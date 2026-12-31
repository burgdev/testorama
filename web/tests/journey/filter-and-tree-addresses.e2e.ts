/**
 * filter-and-tree-addresses (openspec fix-filter-and-tree-addresses): the
 * address a reader asks for is the address that is asked.
 *
 * THE EVIDENCE PAIR (A18): the typed-filter cell shoots the list on arrival,
 * BEFORE it asserts (on the base it reds and still leaves its picture), when
 * the runner names a directory:
 *   ADDR_SHOTS=<dir> ADDR_SHOTS_SIDE=before|after ADDR_SHOTS_COMMIT=<sha>
 *
 * THE EMPTY ROOT (openspec fix-reader-visible-defects, C2 and C3): Flaky on a
 * clean run leaves the tree with no row, one note, no alert and no level
 * marked open; a level pressed there forgets nothing; Flaky off brings back
 * the group the reader opened and the marks; a run with no result says it has
 * none. Its screens land in the same directory, shot the same way, the build
 * stamp in the nav masked.
 *
 * WRITES: the tree cells seed their own runs and purge them again.
 */
import { createHash } from 'node:crypto'
import { appendFileSync, mkdirSync, readFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { POSES, pose } from './falseFactsWorld'

const PROJECT = 'demo'
const RUNS_API = `/api/v1/projects/${PROJECT}/testruns`

const SHOTS = process.env.ADDR_SHOTS ?? ''

test('a double-quoted filter typed into the field lists what it names', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testcases`)
  await appReady(page)
  const rows = page.locator('[data-testid="cases-list"] ul.rows .crow-open')
  await expect(rows.nth(1)).toBeVisible()

  const answered = page.waitForResponse((r) => {
    const u = new URL(r.url())
    return u.pathname.endsWith('/testcases') && (u.searchParams.get('filter') ?? '').includes('checkout')
  })
  await page.getByTestId('filter-input').fill('name=="checkout"')
  await page.getByTestId('filter-input').press('Enter')
  const listed = ((await (await answered).json()) as { data: unknown[] }).data.length
  await page.getByTestId('filter-input').blur()
  await expect(page.getByTestId('tor-filter-bar')).not.toHaveClass(/\bediting\b/)
  await expect(rows).toHaveCount(listed)

  if (SHOTS) {
    mkdirSync(SHOTS, { recursive: true })
    const file = `${SHOTS}/typed-double-quote.png`
    await page.screenshot({ path: file, animations: 'disabled', caret: 'hide' })
    const sha256 = createHash('sha256').update(readFileSync(file)).digest('hex')
    const line = { side: process.env.ADDR_SHOTS_SIDE ?? '', commit: process.env.ADDR_SHOTS_COMMIT ?? '', shot: 'typed-double-quote.png', sha256, listed }
    appendFileSync(`${SHOTS}/manifest.jsonl`, `${JSON.stringify(line)}\n`)
    console.log(`shot ${JSON.stringify(line)}`)
  }

  expect.soft(new URL(page.url()).searchParams.get('filter'), 'the address carries the value, not its quote marks').toBe('name==checkout')
  await expect(rows, 'the named test case is listed').toHaveCount(1)
  clean('a typed double-quoted filter')
})

test('Failures over an open tree asks for no suite it dropped', async ({ page, clean }) => {
  const now = Date.now()
  const FAILING = 'Addresses failing'
  const CLEAN = 'Addresses clean'
  const create = await page.request.post(RUNS_API, {
    data: { external_ref: `addresses-journey-${now}`, title: 'Addresses journey' },
  })
  expect(create.status()).toBe(201)
  const runId = ((await create.json()) as { id: string }).id
  const results = [[FAILING, 'failed'], [FAILING, 'passed'], [CLEAN, 'passed']].map(([suite, status], i) => ({
    uuid: `addresses-${now}-${i}`,
    name: `address_case_${i}`,
    fullName: `demo.addresses.address_case_${i}`,
    status,
    stage: 'finished',
    start: now + i * 1000,
    stop: now + i * 1000 + 400,
    labels: [{ name: 'suite', value: suite }],
  }))
  const upload = await page.request.post(`${RUNS_API}/${runId}/results`, { data: results })
  expect(upload.status()).toBeLessThan(300)

  try {
    await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
    await appReady(page)
    const failing = page.locator(`[data-testid="tree-node-${FAILING}"]`)
    const passing = page.locator(`[data-testid="tree-node-${CLEAN}"]`)
    await expect(failing).toHaveAttribute('aria-expanded', 'true')
    await expect(passing).toHaveAttribute('aria-expanded', 'true')

    // every level the filtered re-read asks for, and each one's answer
    const asked: string[] = []
    page.on('response', (r) => {
      const u = new URL(r.url())
      if (u.pathname.endsWith('/results/tree') && u.searchParams.has('filter')) {
        asked.push(`${r.status()} ${u.searchParams.get('node') ?? '(root)'}`)
      }
    })
    await page.getByTestId('quick-failures').click()
    await expect.poll(() => asked.some((a) => a.endsWith(FAILING))).toBe(true)
    // the dropped suite's row leaves the tree once the re-read lands
    await expect(passing).toHaveCount(0)
    await page.waitForTimeout(500) // a stray request has no other signal

    expect.soft(asked.filter((a) => a.includes(CLEAN)), 'the dropped suite is not asked for').toEqual([])
    // which nodes, not how often: a live wave on the fresh run re-reads whole
    expect([...new Set(asked)].sort(), 'the root and the kept suite, nothing else').toEqual([`200 (root)`, `200 ${FAILING}`])
    clean('Failures over an open tree')
  } finally {
    await page.request.delete(`${RUNS_API}/${runId}`)
  }
})

/** the evidence shot of the empty root's screens: nothing unless the recipe
 *  named a directory */
async function shootTree(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for the paint the assertion would wait for
  await page.waitForTimeout(700)
  const file = `${SHOTS}/${name}.png`
  await page.screenshot({ path: file, animations: 'disabled', caret: 'hide', mask: [page.getByTestId('nav-info-text')] })
  const sha256 = createHash('sha256').update(readFileSync(file)).digest('hex')
  const line = { side: process.env.ADDR_SHOTS_SIDE ?? '', commit: process.env.ADDR_SHOTS_COMMIT ?? '', shot: `${name}.png`, sha256 }
  appendFileSync(`${SHOTS}/manifest.jsonl`, `${JSON.stringify(line)}\n`)
  console.log(`shot ${JSON.stringify(line)}`)
}

/** the tree's ROOT read, under the flaky filter or without one */
const rootAnswer = (page: Page, filtered: boolean) =>
  page.waitForResponse((r) => {
    const u = new URL(r.url())
    return u.pathname.endsWith('/results/tree') && !u.searchParams.has('node')
      && (u.searchParams.get('filter') ?? '').includes('flaky') === filtered
  })

/** soft, so that a side of a pair takes every shot before it reds */
const soft = expect.configure({ soft: true, timeout: 4_000 })

for (const p of POSES) {
  test.describe(`the tree's empty root at ${p.tag}`, () => {
    test.use({ viewport: p.size })
    test.beforeEach(async ({ page }) => {
      await pose(page, p)
    })

    test('Flaky on a clean run leaves no row and says why; Flaky off brings the opened group back', async ({ page, clean }) => {
      const now = Date.now()
      const PARENT = 'Clean parent'
      const CHILD = 'Clean child'
      const create = await page.request.post(RUNS_API, {
        data: { external_ref: `empty-root-${p.tag}-${now}`, title: 'Empty root journey' },
      })
      expect(create.status()).toBe(201)
      const runId = ((await create.json()) as { id: string }).id
      const results = Array.from({ length: 8 }, (_, i) => ({
        uuid: `empty-root-${p.tag}-${now}-${i}`,
        name: `clean_case_${i}`,
        fullName: `demo.emptyroot.clean_case_${i}`,
        status: 'passed',
        stage: 'finished',
        start: now + i * 1000,
        stop: now + i * 1000 + 400,
        // the nested group is one the first load does not open by itself
        labels: i < 4
          ? [{ name: 'parentSuite', value: PARENT }, { name: 'suite', value: CHILD }]
          : [{ name: 'suite', value: 'Clean sibling' }],
      }))
      const upload = await page.request.post(`${RUNS_API}/${runId}/results`, { data: results })
      expect(upload.status()).toBeLessThan(300)

      try {
        await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
        await appReady(page)
        const child = page.locator(`[data-testid="tree-node-${CHILD}"]`)
        const rows = page.locator('.tree-rows .trow')
        const leaf = rows.filter({ hasText: 'clean_case_0' })
        await expect(child).toHaveAttribute('aria-expanded', 'false')
        await child.click()
        await expect(leaf).toBeVisible()
        const atRest = await rows.count()
        // every group stands open: Parent, Suite, Sub-suite and the grouping's
        // own button read so (the compact tier folds the rail away)
        const railed = p.size.width > 640
        const marks = page.locator('.tree-rail-btn.on')
        const marked = railed ? 4 : 0
        await expect(marks).toHaveCount(marked)

        const flaky = page.getByTestId('quick-flaky')
        const emptied = rootAnswer(page, true)
        await flaky.click()
        await emptied
        await shootTree(page, `flaky-clean-run-${p.tag}`)
        await soft(page.locator('.tree-error'), 'no alert').toHaveCount(0)
        await soft(rows, 'no row of the former answer').toHaveCount(0)
        await soft(page.locator('.tree-note'), "the flat list's own words").toHaveText('No results match: clear a filter or the search.')
        await soft(marks, 'no level reads as open over no row').toHaveCount(0)
        // a level pressed over no row closes no group the reader opened: the
        // way back below reads it
        if (railed) await page.getByTestId('tree-rail-1').click()

        const back = rootAnswer(page, false)
        await flaky.click()
        await back
        await soft(leaf, 'the opened group has its rows again').toBeVisible()
        await shootTree(page, `flaky-off-again-${p.tag}`)
        await soft(child, 'and stands open').toHaveAttribute('aria-expanded', 'true')
        await soft(rows, 'every row is back').toHaveCount(atRest)
        await soft(marks, 'the marks return').toHaveCount(marked)
        clean(`Flaky over a clean run ${p.tag}`)
      } finally {
        await page.request.delete(`${RUNS_API}/${runId}`)
      }
    })

    test('a run with no result says so, with no alert', async ({ page, fetchFailures }) => {
      const create = await page.request.post(RUNS_API, {
        data: { external_ref: `empty-run-${p.tag}-${Date.now()}`, title: 'Empty run journey' },
      })
      expect(create.status()).toBe(201)
      const runId = ((await create.json()) as { id: string }).id
      try {
        const answered = rootAnswer(page, false)
        await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
        await answered
        await appReady(page)
        await shootTree(page, `empty-run-${p.tag}`)
        // a run with no result arrives on its Meta tab: the note is read on Tests
        await page.getByRole('tab', { name: 'Tests' }).click()
        await shootTree(page, `empty-run-tests-${p.tag}`)
        await soft(page.locator('.tree-error'), 'no alert').toHaveCount(0)
        await soft(page.locator('.tree-note'), 'the note, on screen').toBeVisible()
        await soft(page.locator('.tree-note'), 'the note').toHaveText('No results in this test run.')
        // the report's one read of its mount (TestRunReportView, readMount)
        // answers 404 while a run has no result, and shows nothing: no read of
        // the tree's. Every other failed request reds
        const mountRead = new RegExp(`^404 GET \\S+/testruns/${runId}/report/awesome/widgets/statistic\\.json(\\?\\S*)?$`)
        expect(fetchFailures.filter((f) => !mountRead.test(f)), `a run with no result ${p.tag}: zero failed fetches`).toEqual([])
      } finally {
        await page.request.delete(`${RUNS_API}/${runId}`)
      }
    })
  })
}
