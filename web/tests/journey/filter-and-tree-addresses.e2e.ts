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
 * THE SMALL READ (openspec fix-false-claims-rest, R5, C5 and C6): the report
 * reads its mount's statistic.json once, and a run with no result has no such
 * file: not read until the run's first result lands, then once, and a switch
 * from an empty run to another makes the other's one read alone. No pixel of
 * the empty run's screens moves: a pair shoots ONE run on both sides,
 * ADDR_EMPTY_RUN=<its id> (kept, not purged) with ADDR_SHOTS_NOW=<ms>, and
 * the two sides' shots are then equal by their sums.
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

    test('a run with no result says so, with no alert', async ({ page, clean }) => {
      // a pair's one run, and its clock: the ages on the page stand still
      const kept = process.env.ADDR_EMPTY_RUN
      if (process.env.ADDR_SHOTS_NOW) await page.clock.setFixedTime(Number(process.env.ADDR_SHOTS_NOW))
      let runId = kept ?? ''
      if (!kept) {
        const create = await page.request.post(RUNS_API, {
          data: { external_ref: `empty-run-${p.tag}-${Date.now()}`, title: 'Empty run journey' },
        })
        expect(create.status()).toBe(201)
        runId = ((await create.json()) as { id: string }).id
      }
      const mount = mountReads(page)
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
        // the report's one small read of its mount goes behind the first paint,
        // and has no other signal when it is not made
        await page.waitForTimeout(700)
        expect.soft(mount.asked(runId), 'the mount of a run with no result is not read').toEqual([])
        clean(`a run with no result ${p.tag}`)
      } finally {
        if (!kept) await page.request.delete(`${RUNS_API}/${runId}`)
      }
    })
  })
}

/** the report's reads of its mounts' statistic.json (TestRunReportView,
 *  readMount): the runs asked for, and each answer's status by run */
function mountReads(page: Page) {
  const file = /\/testruns\/([^/]+)\/report\/awesome\/widgets\/statistic\.json/
  const asked: string[] = []
  const answers: Array<{ run: string; status: number }> = []
  page.on('request', (r) => {
    const run = file.exec(new URL(r.url()).pathname)?.[1]
    if (run) asked.push(run)
  })
  page.on('response', (r) => {
    const run = file.exec(new URL(r.url()).pathname)?.[1]
    if (run) answers.push({ run, status: r.status() })
  })
  return {
    asked: (run: string) => asked.filter((a) => a === run),
    answered: (run: string) => answers.filter((a) => a.run === run).map((a) => a.status),
  }
}

/** one passed result of the run, under a suite of its own */
async function postPassed(page: Page, runId: string, name: string): Promise<void> {
  const now = Date.now()
  const upload = await page.request.post(`${RUNS_API}/${runId}/results`, {
    data: [{
      uuid: `${runId}-${name}-${now}`,
      name,
      fullName: `demo.mountread.${name}`,
      status: 'passed',
      stage: 'finished',
      start: now,
      stop: now + 400,
      labels: [{ name: 'suite', value: 'Mount read suite' }],
    }],
  })
  expect(upload.status()).toBeLessThan(300)
}

/** a new run with no result, by its title */
async function emptyRun(page: Page, title: string): Promise<string> {
  const create = await page.request.post(RUNS_API, {
    data: { external_ref: `mount-read-${Date.now()}-${title.length}`, title },
  })
  expect(create.status()).toBe(201)
  return ((await create.json()) as { id: string }).id
}

/** the run's own detail, read by the page with `total` results counted */
const counted = (page: Page, runId: string, total: number) =>
  page.waitForResponse(async (r) => {
    if (!new URL(r.url()).pathname.endsWith(`/projects/${PROJECT}/testruns/${runId}`)) return false
    const body = (await r.json().catch(() => ({}))) as { data?: { counters?: { total?: number } } }
    return body.data?.counters?.total === total
  }, { timeout: 20_000 })

test('the first result of an open run with none brings the one read of its mount, answered', async ({ page, clean }) => {
  const runId = await emptyRun(page, 'Mount read filling')
  const mount = mountReads(page)
  try {
    await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
    await appReady(page)
    await expect(page.locator('.rp-panehead h1')).toHaveText('Mount read filling')
    await page.waitForTimeout(700) // a read not made has no other signal
    expect.soft(mount.asked(runId), 'no read while the run has no result').toEqual([])

    const first = counted(page, runId, 1)
    await postPassed(page, runId, 'first_case')
    await first
    await expect.poll(() => mount.answered(runId), { message: 'the read owed, answered', timeout: 10_000 }).toEqual([200])

    const second = counted(page, runId, 2)
    await postPassed(page, runId, 'second_case')
    await second
    await page.waitForTimeout(700) // a second read would have no other signal
    expect(mount.answered(runId), 'one read, however many results land').toEqual([200])
    expect(mount.asked(runId), 'and one request').toHaveLength(1)
    clean('a run filling while it is open')
  } finally {
    await page.request.delete(`${RUNS_API}/${runId}`)
  }
})

test('a switch from a run with no result to another reads the other run\'s mount once, the first\'s never', async ({ page, clean }) => {
  const full = await emptyRun(page, 'Mount read full')
  await postPassed(page, full, 'only_case')
  const empty = await emptyRun(page, 'Mount read empty')
  const mount = mountReads(page)
  try {
    await page.goto(`/projects/${PROJECT}/testruns/${empty}/report`)
    await appReady(page)
    await expect(page.locator('.rp-panehead h1')).toHaveText('Mount read empty')
    await page.waitForTimeout(700)

    await page.getByTestId('run-switcher').first().click()
    // the lineage is the default view (the open run's external ref): all runs
    await page.getByTestId('run-switcher-scope').click()
    await page.getByTestId(`run-switcher-opt-${full}`).click()
    await expect(page.locator('.rp-panehead h1')).toHaveText('Mount read full')
    await expect.poll(() => mount.answered(full).length, { message: 'the second run\'s read' }).toBeGreaterThan(0)
    await page.waitForTimeout(700)
    expect.soft(mount.answered(full), 'the second run: one read').toEqual([200])
    expect(mount.asked(empty), 'the run with no result: never read').toEqual([])
    clean('a switch from a run with no result')
  } finally {
    await page.request.delete(`${RUNS_API}/${empty}`)
    await page.request.delete(`${RUNS_API}/${full}`)
  }
})
