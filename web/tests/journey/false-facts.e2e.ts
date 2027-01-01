/**
 * Journeys: every fact on the screen is true (openspec fix-false-facts).
 *
 * Each cell states its own world (a project of its own, made
 * through the public API and idempotent by external ref), stages its
 * condition, SHOOTS inside it and only then asserts, so the same file is
 * the change's evidence recipe on both sides (design, section 4): with
 * FALSE_FACTS_SHOTS set, every shot lands there and its sha256 is logged
 * beside FALSE_FACTS_COMMIT; unset, no file is written.
 */
import type { APIRequestContext, Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { DAY, WIDE, PHONE, POSES, pose, shot, mkRun, postResults, noSidewaysScroll, axeClean, DESCRIBED, describedProjects } from './falseFactsWorld'
import type { Pose, Result } from './falseFactsWorld'

const reportUrl = (project: string, id: string, hash = '') => `/projects/${project}/testruns/${id}/report${hash}`

/** the app's own absTime, asked of the browser (its locale, its zone) */
function absTimeIn(page: Page, ms: number): Promise<string> {
  return page.evaluate(
    (t) => new Date(t).toLocaleString(undefined, { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' }),
    ms,
  )
}

async function runTimes(request: APIRequestContext, project: string, id: string) {
  const res = await request.get(`/api/v1/projects/${project}/testruns/${id}`)
  const run = ((await res.json()) as { data: { createdAt: number; startedAt?: number } }).data
  return run
}

/** a route whose answers wait until release() */
async function hold(page: Page, url: RegExp): Promise<{ release: () => void; seen: () => number }> {
  let open!: () => void
  const gate = new Promise<void>((r) => (open = r))
  let seen = 0
  await page.route(url, async (route) => {
    seen++
    await gate
    await route.continue().catch(() => {})
  })
  return { release: open, seen: () => seen }
}

// ── 1. the dashboards landing ────────────────────────────────────────────

async function ensureBoard(request: APIRequestContext, project: string): Promise<void> {
  await mkRun(request, project, 'ff-board#1', {
    results: [{ name: 'one', status: 'passed', start: Date.now() - DAY }],
    finish: true,
  })
  const list = ((await (await request.get(`/api/v1/projects/${project}/dashboards`)).json()) as { data?: unknown[] }).data ?? []
  if (list.length) return
  const tpl = ((await (await request.get(`/api/v1/projects/${project}/dashboards/templates`)).json()) as {
    data: { key: string; doc: unknown }[]
  }).data.find((t) => t.key === 'last-test-runs')!
  const made = await request.post(`/api/v1/projects/${project}/dashboards`, {
    data: { name: 'Held board', scope: 'project', doc: tpl.doc },
  })
  expect(made.ok(), 'the board of the landing cells').toBe(true)
}

test('landing: a board whose page is slow is never called "No dashboards yet"', async ({ page, request }) => {
  await ensureBoard(request, 'zz-ff-board')
  await page.addInitScript(() => {
    const w = window as unknown as { saidNone: boolean }
    w.saidNone = false
    new MutationObserver(() => {
      if (document.body?.textContent?.includes('No dashboards yet')) w.saidNone = true
    }).observe(document, { subtree: true, childList: true, characterData: true })
  })
  const chunk = await hold(page, /\/assets\/DashboardBoardView-[^/]*\.js$/)
  await page.goto('/projects/zz-ff-board/dashboards')
  await appReady(page)
  await expect.poll(() => chunk.seen(), { message: 'the board page is on its way' }).toBeGreaterThan(0)
  await page.waitForTimeout(500)
  // the landing's placeholder stands until the board page takes over
  await expect(page.locator('.tor-skeleton[data-shape="board"] .skel-card')).toHaveCount(4)
  expect(await page.evaluate(() => (window as unknown as { saidNone: boolean }).saidNone)).toBe(false)
  chunk.release()
  await expect(page.getByTestId('dashboard-grid')).toBeVisible()
})

test('landing: Retry after a failed read opens the board it finds', async ({ page, request }) => {
  await ensureBoard(request, 'zz-ff-board')
  let fail = true
  await page.route(/\/api\/v1\/projects\/zz-ff-board\/dashboards$/, async (route) => {
    if (fail && route.request().method() === 'GET') {
      fail = false
      await route.fulfill({ status: 500, contentType: 'application/json', body: '{"message":"staged failure"}' })
      return
    }
    await route.continue()
  })
  await pose(page, POSES[0]!)
  await page.goto('/projects/zz-ff-board/dashboards')
  await appReady(page)
  await expect(page.getByText('Dashboards failed to load')).toBeVisible()
  const read = page.waitForResponse(/\/api\/v1\/projects\/zz-ff-board\/dashboards$/)
  await page.getByRole('button', { name: 'Retry' }).click()
  await read
  await page.waitForTimeout(600)
  await shot(page, 'landing-after-retry-1440-light')
  await expect(page).toHaveURL(/\/projects\/zz-ff-board\/dashboards\/[^/]+$/)
  await expect(page.getByTestId('dashboard-grid')).toBeVisible()
})

test('landing: a project without boards or test runs says so', async ({ page, request, clean }) => {
  // the guard cell: green on the base
  await request.post('/api/v1/projects', { data: { name: 'zz-ff-empty' } })
  await page.goto('/projects/zz-ff-empty/dashboards')
  await appReady(page)
  await expect(page.getByTestId('tor-page-header-count')).toHaveText('0 dashboards')
  await expect(page.getByTestId('dashboards-landing-empty')).toContainText('No dashboards yet')
  clean('the empty landing')
})

// ── 2. the report ────────────────────────────────────────────────────────

const paneOf = (page: Page, p: Pose) =>
  p.size.width < 1024
    ? page.getByRole('dialog').getByTestId('report-overview-pane')
    : page.getByTestId('report-overview-pane')

/** the report is up: on a phone `#summary` opens a sheet over the shell, so
 *  the shell's own nav is not the thing to wait for */
const reportReady = async (page: Page, p: Pose): Promise<void> => {
  if (p.size.width < 1024) await expect(paneOf(page, p)).toBeVisible()
  else await appReady(page)
}

for (const p of POSES) {
  test(`report: both panes state the run's start, never its upload (${p.tag})`, async ({ page, request }) => {
    const start = new Date(Date.now() - 43 * DAY).setHours(10, 0, 0, 0)
    const id = await mkRun(request, 'zz-ff-report', 'ff-differ#1', {
      title: 'Nightly, uploaded late',
      results: [
        { name: 'alpha', status: 'passed', start },
        { name: 'beta', status: 'failed', start: start + 1000 },
      ],
      finish: true,
    })
    await pose(page, p)
    await page.goto(reportUrl('zz-ff-report', id, p.size.width < 1024 ? '#summary' : ''))
    await reportReady(page, p)
    const meta = paneOf(page, p).locator('.ov-meta')
    await expect(meta).toBeVisible()
    await shot(page, `report-start-${p.tag}`)
    const run = await runTimes(request, 'zz-ff-report', id)
    const started = await absTimeIn(page, run.startedAt!)
    const uploadedDay = (await absTimeIn(page, run.createdAt)).split(',')[0]!
    await expect(meta).toContainText(`started ${started}`)
    await expect(meta).not.toContainText(uploadedDay)
    await expect(meta).toHaveAttribute('title', `created ${await absTimeIn(page, run.createdAt)}`)
    // the fact line reads the start relative, the absolute time in its title
    // (openspec improve-run-view)
    const fact = page.getByTestId('run-time-fact')
    await expect(fact).toContainText(/^started .* ago$/)
    await expect(fact).toHaveAttribute('title', started)
    await expect(page.locator('.rp-meta')).not.toContainText(uploadedDay)
  })

  test(`report: a run without a start reads "created" in both panes (${p.tag})`, async ({ page, request }) => {
    const id = await mkRun(request, 'zz-ff-report', 'ff-nostart#1', { title: 'Nothing received' })
    await pose(page, p)
    await page.goto(reportUrl('zz-ff-report', id, p.size.width < 1024 ? '#summary' : ''))
    await reportReady(page, p)
    const meta = paneOf(page, p).locator('.ov-meta')
    await expect(meta).toBeVisible()
    await shot(page, `report-nostart-${p.tag}`)
    const at = await absTimeIn(page, (await runTimes(request, 'zz-ff-report', id)).createdAt)
    await expect(meta).toContainText(`created ${at}`)
    const fact = page.getByTestId('run-time-fact')
    await expect(fact).toContainText(/^created /)
    await expect(fact).toHaveAttribute('title', at)
    await expect(page.locator('.rp-meta')).not.toContainText('started')
    await expect(meta).not.toContainText('started')
  })

  test(`report: a switch to another run takes the overview with it (${p.tag})`, async ({ page, request }) => {
    const failed = await mkRun(request, 'zz-ff-switch', 'ff-switch#1', {
      title: 'Nightly regression #1',
      results: [
        { name: 'alpha', status: 'failed', start: Date.now() - 2 * DAY },
        { name: 'beta', status: 'failed', start: Date.now() - 2 * DAY + 1000 },
      ],
      finish: true,
    })
    const passed = await mkRun(request, 'zz-ff-switch', 'ff-switch#2', {
      title: 'Nightly regression #2',
      results: [
        { name: 'alpha', status: 'passed', start: Date.now() - DAY },
        { name: 'beta', status: 'passed', start: Date.now() - DAY + 1000 },
        { name: 'gamma', status: 'passed', start: Date.now() - DAY + 2000 },
      ],
      finish: true,
    })
    await pose(page, p)
    const narrow = p.size.width < 1024
    await page.goto(reportUrl('zz-ff-switch', failed, narrow ? '#summary' : ''))
    await reportReady(page, p)
    const pane = paneOf(page, p)
    await expect(pane.locator('.ov-summary')).toContainText('Total2')
    // a bar of the trend (its link: the canvas is closed to a driver)
    await pane.getByTestId('trend-runlinks').locator(`a[title="${passed}"]`).evaluate((a: HTMLElement) => a.click())
    await expect(page).toHaveURL(new RegExp(passed))
    if (narrow) await page.getByTestId('report-overview-btn').click()
    await expect(page.locator('.rp-head')).toContainText('Nightly regression #2')
    await expect(pane.locator('.ov-meta')).toBeVisible()
    await shot(page, `report-switch-${p.tag}`)
    await expect(pane.locator('.ov-summary')).toContainText('Total3')
  })

  test(`report: a live run that starts to fail moves both panes (${p.tag})`, async ({ page, request }) => {
    const ref = `ff-moves-${p.tag}-${Date.now()}`
    const id = await mkRun(request, 'zz-ff-moves', ref, { title: 'Live run that moves' })
    await pose(page, p)
    const narrow = p.size.width < 1024
    const stream = page.waitForResponse(/\/api\/v1\/(events|stream|live)/).catch(() => null)
    await page.goto(reportUrl('zz-ff-moves', id, narrow ? '#summary' : ''))
    await reportReady(page, p)
    const pane = paneOf(page, p)
    await expect(pane.locator('.ov-meta')).toBeVisible()
    await Promise.race([stream, page.waitForTimeout(1500)])
    await postResults(request, 'zz-ff-moves', id, ref, [{ name: 'alpha', status: 'failed', start: Date.now() }])
    await expect(page.locator('.rp-head')).toContainText(/failed/i)
    await page.waitForTimeout(600)
    await shot(page, `report-live-${p.tag}`)
    await expect(pane.locator('.ov-summary')).toContainText('Total1')
  })
}

test('report: a run switch through the run switcher takes the overview with it', async ({ page, request }) => {
  const start = Date.now() - DAY
  const first = await mkRun(request, 'zz-ff-picker', 'ff-picker#1', {
    title: 'Picker run one',
    results: [{ name: 'alpha', status: 'failed', start }],
    finish: true,
  })
  const second = await mkRun(request, 'zz-ff-picker', 'ff-picker#2', {
    title: 'Picker run two',
    results: [{ name: 'alpha', status: 'passed', start: start + 1000 }],
    finish: true,
  })
  await page.goto(reportUrl('zz-ff-picker', first))
  await appReady(page)
  const pane = page.getByTestId('report-overview-pane')
  // the failed run's overview names its failed test; the passed run's none
  await expect(pane.getByTestId('run-attention-row')).toHaveCount(1)
  await page.getByTestId('run-switcher').first().click()
  await page.getByTestId('run-switcher-scope').click().catch(() => {})
  await page.getByTestId(`run-switcher-opt-${second}`).click()
  await expect(page.locator('.rp-head')).toContainText('Picker run two')
  await expect(pane.locator('.ov-meta')).toBeVisible()
  await expect(pane.getByTestId('run-attention')).toHaveCount(0)
})

// ── 3. the report's pager ────────────────────────────────────────────────

/** ten tests in one ungrouped list, the fourth retried: eleven attempts */
async function retryRun(request: APIRequestContext): Promise<string> {
  const t0 = Date.now() - DAY
  const results: Result[] = []
  for (let i = 1; i <= 10; i++) {
    const name = `case-${String(i).padStart(2, '0')}`
    if (i === 3) results.push({ name, status: 'failed', start: t0 + i * 1000 - 500 })
    results.push({ name, status: 'passed', start: t0 + i * 1000 })
  }
  return mkRun(request, 'zz-ff-pager', 'ff-pager#1', { title: 'Ten tests, one retried', results, finish: true })
}

const rows = (page: Page) => page.locator('[data-testid="testrun-report"] [role="treeitem"]')

test('report pager: the rows and the pager count the same tests', async ({ page, request }) => {
  const id = await retryRun(request)
  await pose(page, POSES[0]!)
  await page.goto(reportUrl('zz-ff-pager', id))
  await appReady(page)
  await expect(rows(page)).toHaveCount(10)
  const pager = page.getByTestId('report-pager-pos')
  await rows(page).nth(3).click()
  await expect(pager).toBeVisible()
  await shot(page, 'report-pager-row4-1440-light')
  for (let i = 0; i < 10; i++) {
    await rows(page).nth(i).click()
    await expect(pager).toHaveText(`${i + 1} / 10`)
  }
})

test('report pager: an earlier attempt reads its test\'s position', async ({ page, request }) => {
  const id = await retryRun(request)
  const res = await request.get(`/api/v1/projects/zz-ff-pager/testruns/${id}/results?limit=50&order=start:asc`)
  const all = ((await res.json()) as { data: { id: string; name: string; isLatest: boolean }[] }).data
  const earlier = all.find((r) => r.name === 'case-03' && !r.isLatest)!
  const next = all.find((r) => r.name === 'case-04' && r.isLatest)!
  await page.goto(reportUrl('zz-ff-pager', id, `#${earlier.id}`))
  await appReady(page)
  await expect(page.getByTestId('report-pager-pos')).toHaveText('3 / 10')
  await page.getByTestId('report-next').click()
  await expect(page).toHaveURL(new RegExp(next.id))
})

test('report pager: the sheet counts tests', async ({ page, request }) => {
  const id = await retryRun(request)
  await pose(page, POSES[2]!)
  await page.goto(reportUrl('zz-ff-pager', id))
  await appReady(page)
  await rows(page).nth(3).click()
  const pager = page.getByRole('dialog').getByTestId('report-pager-pos')
  await expect(pager).toBeVisible()
  await shot(page, 'report-pager-sheet-390-light')
  await expect(pager).toHaveText('4 / 10')
})

test('report pager: a partly loaded run states the run\'s count, and "+" under a filter', async ({ page, request }) => {
  test.setTimeout(90_000)
  const t0 = Date.now() - DAY
  const results: Result[] = Array.from({ length: 560 }, (_, i) => ({
    name: `bulk-${String(i).padStart(4, '0')}`,
    status: i % 100 === 99 ? 'failed' : 'passed',
    start: t0 + i * 10,
  }))
  const id = await mkRun(request, 'zz-ff-bulk', 'ff-bulk#1', { title: 'More than a page', results, finish: true })
  const res = await request.get(`/api/v1/projects/zz-ff-bulk/testruns/${id}/results?limit=1&order=start:asc`)
  const firstId = ((await res.json()) as { data: { id: string }[] }).data[0]!.id
  await page.goto(reportUrl('zz-ff-bulk', id, `#${firstId}`))
  await appReady(page)
  const pager = page.getByTestId('report-pager-pos')
  await expect(pager).toHaveText('1 / 560')
  // a filter whose results are not all loaded says at least that many
  await page.locator('[data-testid="testrun-report"] .rp-left').getByRole('button', { name: /^passed/i }).first().click()
  await expect(pager).toHaveText(/^1 \/ 500\+$/)
  // and one whose results are all loaded is exact
  await page.locator('[data-testid="testrun-report"] .rp-left').getByRole('button', { name: /^passed/i }).first().click()
  await page.locator('[data-testid="testrun-report"] .rp-left').getByRole('button', { name: /^failed/i }).first().click()
  // (the open test is not among the failed ones: the count stands alone)
  await expect(pager).toHaveText('5 tests')
})

// ── 4. the test run card ─────────────────────────────────────────────────

for (const p of POSES.slice(0, 2)) {
  test(`card: a failing live run states its verdict, as the table does (${p.tag})`, async ({ page, request }) => {
    const id = await mkRun(request, 'zz-ff-card', 'ff-card#1', {
      title: 'Live and failing',
      results: [{ name: 'alpha', status: 'failed', start: Date.now() - 60_000 }],
    })
    await pose(page, p)
    await page.goto('/projects/zz-ff-card/testruns')
    await appReady(page)
    await page.getByTestId('runs-view-cards').click()
    const card = page.locator(`[data-testrun="${id}"]`)
    await expect(card).toBeVisible()
    await shot(page, `card-live-failing-${p.tag}`)
    await expect(card.locator('.card-head')).toContainText('failed')
    await expect(card.locator('.livetag')).toBeVisible()
    await page.getByTestId('runs-view-table').click()
    await expect(page.getByTestId('testrun-table')).toContainText('failed')
  })
}

// ── 5. compare ───────────────────────────────────────────────────────────

/** nothing changed, one added, one removed */
async function comparePair(request: APIRequestContext) {
  const t0 = Date.now() - 2 * DAY
  const base = await mkRun(request, 'zz-ff-compare', 'ff-cmp2#base', {
    title: 'Compare base',
    results: ['alpha', 'beta', 'removed'].map((name, i) => ({ name, status: 'passed' as const, start: t0 + i * 1000, historyId: `ff-cmp-${name}`, fullName: `ff.cmp.${name}` })),
    finish: true,
  })
  const current = await mkRun(request, 'zz-ff-compare', 'ff-cmp2#current', {
    title: 'Compare current',
    results: ['alpha', 'beta', 'added'].map((name, i) => ({ name, status: 'passed' as const, start: t0 + DAY + i * 1000, historyId: `ff-cmp-${name}`, fullName: `ff.cmp.${name}` })),
    finish: true,
  })
  const url = `/projects/zz-ff-compare/testruns/${current}/compare?base=${base}`
  const res = await request.get(`/api/v1/projects/zz-ff-compare/testruns/${current}/compare?base=${base}`)
  const pairs = ((await res.json()) as { data: { caseId: string; transition: string }[] }).data
  return {
    url,
    added: pairs.find((p) => p.transition === 'added')!.caseId,
    removed: pairs.find((p) => p.transition === 'removed')!.caseId,
  }
}

for (const p of [POSES[0]!, POSES[2]!]) {
  test(`compare: with nothing changed the page opens on All (${p.tag})`, async ({ page, request }) => {
    const c = await comparePair(request)
    await pose(page, p)
    await page.goto(c.url)
    await appReady(page)
    await expect(page.getByTestId('cmp-delta-all')).toBeVisible()
    await expect(page.getByTestId('compare-change-list').or(page.getByTestId('pair-diff-pane')).first()).toBeVisible()
    await shot(page, `compare-default-${p.tag}`)
    await expect(page.getByTestId('cmp-delta-all')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.getByTestId('cmp-delta-changed')).toHaveAttribute('aria-pressed', 'false')
  })

  test(`compare: a one-sided pair names the run its values come from (${p.tag})`, async ({ page, request }) => {
    const c = await comparePair(request)
    await pose(page, p)
    const note = page.getByTestId('cmp-pair-counterpart')
    await page.goto(`${c.url}#${c.added}`)
    await appReady(page)
    await expect(note).toBeVisible()
    await shot(page, `compare-added-${p.tag}`)
    // read now, asserted after the second shot: both sides leave both pictures
    const added = (await note.innerText()).trim()
    await page.goto(`${c.url}#${c.removed}`)
    await page.reload()
    await appReady(page)
    await expect(note).toContainText('current run')
    await shot(page, `compare-removed-${p.tag}`)
    expect(added).toBe('Not in the base run. Everything below is from the current run.')
    await expect(note).toHaveText('Not in the current run. Everything below is from the base run.')
  })
}

// ── 6. the defect's Overview ─────────────────────────────────────────────

/** a defect with occurrences of its own project: one failure, confirmed */
async function retainedDefect(request: APIRequestContext): Promise<string> {
  const project = 'zz-ff-defect'
  await mkRun(request, project, 'ff-defect#1', {
    results: [{ name: 'broken-checkout', status: 'failed', start: Date.now() - DAY, message: 'TimeoutError: checkout did not settle' }],
    finish: true,
  })
  const open = (await (await request.get(`/api/v1/projects/${project}/defects?limit=1&state=open`)).json()) as { data?: { id: string }[] }
  if (open.data?.length) return open.data[0]!.id
  let sug: { id: string } | undefined
  await expect
    .poll(async () => {
      const q = (await (await request.get(`/api/v1/projects/${project}/triage/queue?limit=1`)).json()) as { data?: { id: string }[] }
      sug = q.data?.[0]
      return !!sug
    }, { message: 'the failure is suggested', timeout: 20_000 })
    .toBe(true)
  const made = await request.post(`/api/v1/projects/${project}/triage/queue/${sug!.id}/confirm`, { data: {} })
  expect(made.ok()).toBe(true)
  return ((await made.json()) as { data: { defectId: string } }).data.defectId
}

async function openDefectRow(page: Page, project: string, id: string): Promise<void> {
  await page.goto(`/projects/${project}/defects`)
  await appReady(page)
  await page.locator(`[data-testid="registry-list"] li[data-defect="${id}"] .dopen`).click()
}

test('defect Overview: held occurrences are loading, never "No retained"', async ({ page, request }) => {
  const id = await retainedDefect(request)
  const ends = await hold(page, /\/defects\/[^/]+\/occurrences\?.*limit=1\b/)
  await openDefectRow(page, 'zz-ff-defect', id)
  const latest = page.getByTestId('overview-latest-failure')
  const provenance = page.getByTestId('overview-provenance')
  await expect.poll(() => ends.seen()).toBeGreaterThan(0)
  await expect(page.getByTestId('overview-timeline')).not.toContainText('Loading the run timeline')
  await expect(latest).toContainText('Loading')
  await expect(provenance).toContainText('Loading')
  await expect(page.getByText('No retained')).toHaveCount(0)
  ends.release()
  await expect(provenance).toContainText('Created from')
  await expect(provenance).toContainText('Last found')
})

for (const p of [POSES[0]!, POSES[2]!]) {
  test(`defect Overview: a failed read with nothing to fall back on says so (${p.tag})`, async ({ page, request }) => {
    const id = await retainedDefect(request)
    await page.route(/\/defects\/[^/]+\/occurrences\?.*limit=1\b/, (route) =>
      route.fulfill({ status: 500, contentType: 'application/json', body: '{"message":"staged failure"}' }))
    // a defect whose detail embeds no occurrence: no fallback
    await page.route(new RegExp(`/api/v1/projects/zz-ff-defect/defects/${id}$`), async (route) => {
      const res = await route.fetch()
      const body = (await res.json()) as { data: { occurrences: unknown[] } }
      body.data.occurrences = []
      await route.fulfill({ response: res, json: body })
    })
    await pose(page, p)
    await openDefectRow(page, 'zz-ff-defect', id)
    const provenance = page.getByTestId('overview-provenance')
    await expect(provenance).toBeVisible()
    await page.waitForTimeout(500)
    await provenance.scrollIntoViewIfNeeded()
    await shot(page, `defect-failed-read-${p.tag}`)
    await expect(provenance).toContainText('could not be loaded')
    await expect(page.getByTestId('overview-latest-failure')).toContainText('could not be loaded')
    await expect(page.getByText('No retained')).toHaveCount(0)
  })
}

// ── 7. the Defects pager during the walk ─────────────────────────────────

test('defects pager: it counts the whole list while the registry walks', async ({ page, request }) => {
  const project = 'zz-ff-walk'
  await mkRun(request, project, 'ff-walk#1', { results: [{ name: 'one', status: 'passed', start: Date.now() - DAY }], finish: true })
  const have = (await (await request.get(`/api/v1/projects/${project}/defects?limit=1&state=open`)).json()) as { page?: { total: number } }
  for (let i = have.page?.total ?? 0; i < 70; i++) {
    const made = await request.post(`/api/v1/projects/${project}/defects`, {
      data: { title: `walked defect ${String(i).padStart(2, '0')}`, category: 'test', note: 'false-facts walk' },
    })
    expect(made.ok()).toBe(true)
  }
  const tail = await hold(page, new RegExp(`/api/v1/projects/${project}/defects\\?.*offset=`))
  await pose(page, POSES[0]!)
  await page.goto(`/projects/${project}/defects`)
  await appReady(page)
  await expect.poll(() => tail.seen(), { message: 'the walk is held' }).toBeGreaterThan(0)
  await page.locator('[data-testid="registry-list"] li[data-defect] .dopen').first().click()
  const pager = page.getByTestId('defect-pager-pos')
  await expect(pager).toBeVisible()
  await shot(page, 'defects-pager-walk-1440-light')
  await expect(pager).toHaveText('1 / 70')
  tail.release()
  await expect(pager).toHaveText('1 / 70')
})

// ── 8. the health wording ────────────────────────────────────────────────

/** the sentence the pages owe for a project's newest run */
async function latestSentence(request: APIRequestContext, project: string): Promise<string> {
  const res = await request.get(`/api/v1/projects/${project}/testruns?limit=1&order=created:desc`)
  const run = ((await res.json()) as { data: { counters: { passed: number; total: number } }[] }).data[0]!
  const { passed, total } = run.counters
  return `Latest run ${Math.floor((passed * 100) / total)}% (${total} test${total === 1 ? '' : 's'})`
}

/** sorts just past `demo`: inside the overview's 20 cards on a grown
 *  scratch, and never ahead of `demo` in the rail's first-project pick */
const HEALTH = 'ff-health'

/** a project of its own with many failed runs and a small passed one */
async function healthProject(request: APIRequestContext): Promise<string> {
  const t0 = Date.now() - 3 * DAY
  await mkRun(request, HEALTH, 'ff-health#1', {
    results: [{ name: 'alpha', status: 'failed', start: t0 }, { name: 'beta', status: 'failed', start: t0 + 1000 }],
    finish: true,
  })
  await mkRun(request, HEALTH, 'ff-health#2', {
    results: ['a', 'b', 'c', 'd'].map((name, i) => ({ name, status: 'passed' as const, start: t0 + DAY + i * 1000 })),
    finish: true,
  })
  return HEALTH
}

const HEALTH_POSES: (Pose & { view: 'cards' | 'list' })[] = [
  { tag: '1440-light', size: WIDE, scheme: 'light', view: 'cards' },
  { tag: '1440-dark', size: WIDE, scheme: 'dark', view: 'cards' },
  { tag: '1440-light', size: WIDE, scheme: 'light', view: 'list' },
  { tag: '1440-dark', size: WIDE, scheme: 'dark', view: 'list' },
  { tag: '390-light', size: PHONE, scheme: 'light', view: 'cards' },
  { tag: '390-dark', size: PHONE, scheme: 'dark', view: 'cards' },
]

for (const p of HEALTH_POSES) {
  test(`health: the projects page names the latest run (${p.view} ${p.tag})`, async ({ page, request }) => {
    const id = await healthProject(request)
    const sentence = await latestSentence(request, id)
    await pose(page, p)
    await page.goto('/projects')
    await appReady(page)
    const wide = p.size.width >= 1024
    if (wide) await page.getByTestId(`projects-view-${p.view}`).click()
    const item = page.getByTestId(wide && p.view === 'cards' ? `project-card-${id}` : `project-row-${id}`)
    await expect(item).toBeVisible()
    await page.waitForLoadState('networkidle')
    await item.scrollIntoViewIfNeeded()
    await shot(page, `health-projects-${wide ? p.view : 'rows'}-${p.tag}`)
    if (wide && p.view === 'list') {
      await expect(page.locator('table.ptable thead')).toContainText('Latest pass rate')
    } else {
      await expect(item).toContainText(sentence)
    }
    await noSidewaysScroll(page)
    await axeClean(page, `projects ${p.view} ${p.tag}`)
  })
}

for (const p of HEALTH_POSES.filter((x) => x.view === 'cards')) {
  test(`health: the space's page names the latest runs (${p.tag})`, async ({ page, request }) => {
    const id = await healthProject(request)
    const sentence = await latestSentence(request, id)
    await pose(page, p)
    await page.goto('/spaces/general')
    await appReady(page)
    const row = page.getByTestId('space-member').filter({ hasText: id })
    await expect(row).toBeVisible()
    await page.waitForLoadState('networkidle')
    await shot(page, `health-space-${p.tag}`)
    await expect(row).toContainText(sentence)
    await expect(page.getByTestId('space-landing')).toContainText(/Latest runs \d+% \([\d,]+ tests\)/)
    // the longer sentence never costs a member its name
    const cut = await page
      .getByTestId('space-member')
      .locator('.tor-list-row-title')
      .evaluateAll((els) => els.filter((e) => e.scrollWidth > e.clientWidth).map((e) => e.textContent?.trim()))
    expect(cut, 'no member name is cut').toEqual([])
    await noSidewaysScroll(page)
    await axeClean(page, `space ${p.tag}`)
  })
}

// a phone row with a description: the description gives way, never the
// sentence. Measured against the ROW's edge: the shell clips the overflow,
// so the document's scroll width cannot see it
for (const width of [390, 360]) {
  test(`health: a described project's phone row holds the whole sentence (${width}-light)`, async ({ page, request }) => {
    test.setTimeout(90_000)
    await describedProjects(request)
    await pose(page, { tag: `${width}-light`, size: { width, height: 844 }, scheme: 'light' })
    await page.goto('/projects')
    await appReady(page)
    const rows = DESCRIBED.map((d) => page.getByTestId(`project-row-${d.id}`))
    for (const row of rows) await expect(row).toBeVisible()
    await page.waitForLoadState('networkidle')
    await rows[0]!.scrollIntoViewIfNeeded()
    await shot(page, `health-projects-described-${width}-light`)
    for (const row of rows) await expect(row).toContainText('Latest run 100% (4 tests)')
    const measured = []
    for (const [i, row] of rows.entries()) {
      const m = await row.evaluate((el) => {
        const right = (q: string) => el.querySelector(q)!.getBoundingClientRect().right
        const facts = el.querySelector('.tor-list-row-meta > span:last-child')!
        return {
          // how far the figure ends past its row
          figurePast: Math.round(right('.tor-list-row-counts') - el.getBoundingClientRect().right),
          // how much of "12 runs, the activity" is cut off or under the figure
          factsCut: Math.round(
            Math.max(
              facts.scrollWidth - facts.clientWidth,
              facts.getBoundingClientRect().right - right('.tor-list-row-meta'),
              facts.getBoundingClientRect().right - el.querySelector('.tor-list-row-counts')!.getBoundingClientRect().left,
            ),
          ),
        }
      })
      measured.push({ project: DESCRIBED[i]!.id, figurePast: Math.max(0, m.figurePast), factsCut: Math.max(0, m.factsCut) })
    }
    expect(measured, `${width}: the figure ends inside its row, the runs and the activity stay whole`).toEqual(
      DESCRIBED.map((d) => ({ project: d.id, figurePast: 0, factsCut: 0 })),
    )
    await noSidewaysScroll(page)
    await axeClean(page, `described rows ${width}`)
  })
}

// ── 9. a rate is never rounded up (openspec fix-pass-rate-rounding) ──────

/** a project of its own whose one run passed 996 of its 1,000 tests; the id
 *  sorts past `demo`, inside the overview's 20 cards */
const NEARLY = 'ff-nearly'

async function nearlyProject(request: APIRequestContext): Promise<string> {
  const t0 = Date.now() - DAY
  await mkRun(request, NEARLY, 'ff-nearly#1', {
    results: Array.from({ length: 1000 }, (_, i) => ({
      name: `t${i}`,
      status: i < 4 ? ('failed' as const) : ('passed' as const),
      start: t0 + i,
    })),
    finish: true,
  })
  return NEARLY
}

const NEARLY_SENTENCE = 'Latest run 99% (1,000 tests)'

for (const p of POSES.filter((x) => x.scheme === 'light')) {
  test(`rate: 996 of 1,000 reads 99 on the projects page (${p.tag})`, async ({ page, request }) => {
    const id = await nearlyProject(request)
    await pose(page, p)
    await page.goto('/projects')
    await appReady(page)
    const wide = p.size.width >= 1024
    if (wide) await page.getByTestId('projects-view-cards').click()
    const item = page.getByTestId(wide ? `project-card-${id}` : `project-row-${id}`)
    await expect(item).toBeVisible()
    await page.waitForLoadState('networkidle')
    await item.scrollIntoViewIfNeeded()
    await shot(page, `rate-projects-${p.tag}`)
    await expect(item).toContainText(NEARLY_SENTENCE)
    await expect(item).not.toContainText('100%')
    if (wide) {
      const ring = item.getByTestId('project-card-ring')
      await expect(ring.locator('.ring-num')).toHaveText('99')
      await expect(ring).toHaveAttribute('aria-label', 'latest run failed: 99% pass')
      await expect(item.getByTestId('project-card-trend-link')).toHaveAttribute('aria-label', /, latest 99%,/)
      await page.getByTestId('projects-view-list').click()
      const row = page.getByTestId(`project-row-${id}`)
      await expect(row).toContainText('99%')
      await expect(row).not.toContainText('100%')
      // the choice persists per user: the next cell starts on the cards
      await page.getByTestId('projects-view-cards').click()
    }
    await noSidewaysScroll(page)
    await axeClean(page, `rate projects ${p.tag}`)
  })

  test(`rate: 996 of 1,000 reads 99 on the space's page (${p.tag})`, async ({ page, request }) => {
    const id = await nearlyProject(request)
    await pose(page, p)
    await page.goto('/spaces/general')
    await appReady(page)
    const row = page.getByTestId('space-member').filter({ hasText: id })
    await expect(row).toBeVisible()
    await page.waitForLoadState('networkidle')
    await row.scrollIntoViewIfNeeded()
    await shot(page, `rate-space-${p.tag}`)
    await expect(row).toContainText(NEARLY_SENTENCE)
    await expect(row).not.toContainText('100%')
    await noSidewaysScroll(page)
    await axeClean(page, `rate space ${p.tag}`)
  })
}

// ── 9. the Overview under a term, and the link's word (openspec
//       fix-reader-visible-defects, items 3 and 4) ─────────────────────────

const OVER = 'zz-ff-over'
/** four open defects; one title and the suggestion's message hold "card form" */
const OVER_TITLES = ['card form rejects a valid card', 'checkout never settles', 'export stalls at noon', 'login loops forever']
const OVER_POSES: Pose[] = [...POSES, { tag: '390-dark', size: PHONE, scheme: 'dark' }]

async function overWorld(request: APIRequestContext): Promise<void> {
  await mkRun(request, OVER, 'ff-over#1', {
    results: [{ name: 'card-form', status: 'failed', start: Date.now() - DAY, message: 'TimeoutError: card form did not settle' }],
    finish: true,
  })
  const have = (await (await request.get(`/api/v1/projects/${OVER}/defects?limit=50&state=open`)).json()) as { data?: { title: string }[] }
  for (const title of OVER_TITLES) {
    if (have.data?.some((d) => d.title === title)) continue
    const made = await request.post(`/api/v1/projects/${OVER}/defects`, { data: { title, category: 'test', note: 'false-facts overview' } })
    expect(made.ok(), title).toBe(true)
  }
  await expect
    .poll(async () => ((await (await request.get(`/api/v1/projects/${OVER}/triage/queue?limit=1`)).json()) as { page?: { total: number } }).page?.total, {
      message: 'the failure is suggested',
      timeout: 20_000,
    })
    .toBe(1)
}

/** the Overview where the width shows it: the pane, or the sheet its verb
 *  opens below 1024 */
async function overviewOf(page: Page, p: Pose) {
  if (p.size.width >= 1024) return page.getByTestId('defects-overview')
  await page.getByTestId('registry-overview-btn').click()
  return page.getByTestId('defects-overview-sheet').getByTestId('defects-overview')
}

const openDefects = async (page: Page, p: Pose, query: string) => {
  await pose(page, p)
  await page.goto(`/projects/${OVER}/defects${query}`)
  await appReady(page)
}

for (const p of OVER_POSES) {
  test(`defects Overview: a filter that matches nothing claims no empty project (${p.tag})`, async ({ page, request, clean }) => {
    await overWorld(request)
    await openDefects(page, p, '?filter=title~%3Dzzznomatch')
    await expect(page.getByTestId('status-total')).toBeEnabled()
    const ov = await overviewOf(page, p)
    await expect(ov.getByTestId('ov-open')).toHaveText('Open 4')
    await expect(ov.getByTestId('ov-latest-empty')).toBeVisible()
    await shot(page, `over-miss-${p.tag}`)
    await expect(ov.getByTestId('ov-latest-empty')).toHaveText('No open defect matches.')
    await expect(ov).not.toContainText('No open defects')
    await expect(ov.getByTestId('ov-page-note')).toHaveCount(0)
    await expect(ov.getByTestId('ov-oldest')).toHaveCount(0)
    await noSidewaysScroll(page)
    await axeClean(page, `overview miss ${p.tag}`)
    clean('overview miss')
  })

  test(`defects Overview: a filter that matches one claims no page of the whole (${p.tag})`, async ({ page, request, clean }) => {
    await overWorld(request)
    await openDefects(page, p, '?filter=title~%3Dcheckout')
    await expect(page.getByTestId('status-total')).toBeEnabled()
    const ov = await overviewOf(page, p)
    await expect(ov.getByTestId('ov-open')).toHaveText('Open 4')
    await expect(ov.locator('.ov-rows .dname')).toHaveText(['checkout never settles'])
    await shot(page, `over-hit-${p.tag}`)
    await expect(ov.getByTestId('ov-page-note')).toHaveCount(0)
    await expect(ov.getByTestId('ov-oldest')).toHaveCount(0)
    await axeClean(page, `overview hit ${p.tag}`)
    clean('overview hit')
  })

  test(`defects: a ?q= link stands in the bar as a term (${p.tag})`, async ({ page, request, clean }) => {
    await overWorld(request)
    const asked: URLSearchParams[] = []
    page.on('request', (r) => {
      const u = new URL(r.url())
      if (u.pathname === `/api/v1/projects/${OVER}/defects` && u.searchParams.get('limit') !== '1') asked.push(u.searchParams)
    })
    await openDefects(page, p, '?q=card%20form')
    const list = page.getByTestId('defect-list')
    await expect(list.locator('li[data-defect]')).toHaveCount(1)
    await expect(list.locator('li[data-suggestion]')).toHaveCount(1)
    await shot(page, `q-arrival-${p.tag}`)
    await expect(page.getByTestId('tor-filter-bar').getByRole('button', { name: 'Remove value card form from title' })).toHaveCount(1)
    await expect(list.locator('li[data-defect]')).toContainText('card form rejects a valid card')
    // past the reload's debounce: arriving writes nothing
    await page.waitForTimeout(600)
    expect([...new URL(page.url()).searchParams], 'the address as it was').toEqual([['q', 'card form']])
    expect(asked.length).toBeGreaterThan(0)
    for (const q of asked) expect([q.get('q'), q.get('filter')], 'the server is asked with the filter alone').toEqual([null, "title~='card form'"])
    await axeClean(page, `q arrival ${p.tag}`)
    clean('q arrival')
  })

  test(`defects: the link's term comes off and stays off (${p.tag})`, async ({ page, request, clean }) => {
    await overWorld(request)
    await openDefects(page, p, '?q=card%20form')
    const list = page.getByTestId('defect-list')
    const off = page.getByTestId('tor-filter-bar').getByRole('button', { name: 'Remove value card form from title' })
    await expect(off).toHaveCount(1)
    // by the keyboard: a first press on a resting bar's cross only opens
    // the bar, which moves the cross from under the pointer (TorFilter's,
    // on the base too)
    await off.focus()
    await off.press('Enter')
    const whole = async (where: string) => {
      await expect(list.locator('li[data-defect]'), where).toHaveCount(4)
      await expect(list.locator('li[data-suggestion]'), where).toHaveCount(1)
      await expect(off, where).toHaveCount(0)
      expect([...new URL(page.url()).searchParams], `${where}: a clean address`).toEqual([])
    }
    await whole('the term taken off')
    await page.reload()
    await appReady(page)
    await shot(page, `q-off-${p.tag}`)
    await whole('after a reload')
    await axeClean(page, `q off ${p.tag}`)
    clean('q off')
  })
}

// ── 10. the Overview holds the lifecycle it names (openspec
//        fix-false-claims-rest, items 1 and 2) ────────────────────────────

const LIFE = 'zz-ff-life'
/** two open defects and one fixed one, which was seen last */
const LIFE_OPEN = ['alpha basket keeps a removed item', 'bravo invoice prints no total']
const LIFE_FIXED = 'gamma voucher applies twice'

async function lifeWorld(request: APIRequestContext): Promise<void> {
  const base = `/api/v1/projects/${LIFE}`
  const t0 = Date.now() - DAY
  const fail = (name: string, message: string, start: number): Result => ({ name, status: 'failed', start, message })
  await mkRun(request, LIFE, 'ff-life#1', {
    results: [
      fail('basket', 'AssertionError: basket keeps the item', t0),
      fail('invoice', 'ValueError: invoice has no total', t0 + 1000),
      fail('voucher', 'RuntimeError: voucher applied twice', t0 + 2000),
    ],
    finish: true,
  })
  await mkRun(request, LIFE, 'ff-life#2', {
    results: [fail('voucher', 'RuntimeError: voucher applied twice', t0 + 60_000)],
    finish: true,
  })
  const have = (await (await request.get(`${base}/defects?limit=50&state=all`)).json()) as { data?: { title: string; state: string; id: string }[] }
  const made = new Map((have.data ?? []).map((d) => [d.title, d]))
  const titles = { basket: LIFE_OPEN[0]!, invoice: LIFE_OPEN[1]!, voucher: LIFE_FIXED }
  if (made.size < 3) {
    type Sug = { id: string; sampleMessage?: string }
    let queue: Sug[] = []
    await expect
      .poll(async () => {
        queue = ((await (await request.get(`${base}/triage/queue?limit=10`)).json()) as { data?: Sug[] }).data ?? []
        return queue.length + made.size
      }, { message: 'the failures are suggested', timeout: 30_000 })
      .toBe(3)
    for (const q of queue) {
      const word = (Object.keys(titles) as (keyof typeof titles)[]).find((k) => q.sampleMessage?.includes(k))!
      const ok = await request.post(`${base}/triage/queue/${q.id}/confirm`, { data: { title: titles[word] } })
      expect(ok.ok(), titles[word]).toBe(true)
    }
  }
  const all = (await (await request.get(`${base}/defects?limit=50&state=all`)).json()) as { data?: { title: string; state: string; id: string }[] }
  const gamma = all.data!.find((d) => d.title === LIFE_FIXED)!
  if (gamma.state !== 'fixed') {
    const moved = await request.post(`${base}/defects/${gamma.id}/transition`, { data: { to: 'fixed', note: 'false-facts lifecycle' } })
    expect(moved.ok(), 'one fixed').toBe(true)
  }
}

const openLife = async (page: Page, p: Pose, query: string) => {
  await pose(page, p)
  await page.goto(`/projects/${LIFE}/defects${query}`)
  await appReady(page)
  await expect(page.getByTestId('status-total')).toBeEnabled()
  const ov = await overviewOf(page, p)
  await expect(ov.getByTestId('ov-open')).toHaveText('Open 2')
  await expect(ov.getByTestId('ov-closed')).toHaveText('Closed 1')
  return ov
}

for (const p of OVER_POSES) {
  test(`defects Overview: no chip lists no fixed defect among the open ones (${p.tag})`, async ({ page, request, clean }) => {
    await lifeWorld(request)
    const ov = await openLife(page, p, '')
    await expect(ov.getByTestId('ov-plot-cap')).toBeVisible()
    await shot(page, `life-nochip-${p.tag}`)
    await axeClean(page, `overview lifecycle ${p.tag}`)
    await expect(ov.locator('.ov-rows .dname')).toHaveCount(2)
    for (const title of LIFE_OPEN) await expect(ov.locator('.ov-rows .dname', { hasText: title })).toHaveCount(1)
    await expect(ov.getByTestId('ov-plot-cap')).toContainText(', across 2 open defects.')
    await noSidewaysScroll(page)
    clean('overview lifecycle')
  })

  test(`defects Overview: a term matching the fixed defect alone matches no open one (${p.tag})`, async ({ page, request, clean }) => {
    await lifeWorld(request)
    const ov = await openLife(page, p, '?filter=title~%3Dgamma')
    await expect(page.getByTestId('defect-list').locator('li[data-defect]')).toContainText(LIFE_FIXED)
    await shot(page, `life-fixed-term-${p.tag}`)
    await axeClean(page, `overview fixed term ${p.tag}`)
    await expect(ov.getByTestId('ov-latest-empty')).toHaveText('No open defect matches.')
    await expect(ov.getByTestId('ov-plot-cap')).toHaveCount(0)
    await expect(ov.getByTestId('ov-page-note')).toHaveCount(0)
    clean('overview fixed term')
  })

  test(`defects Overview: under a term the plot counts matching defects (${p.tag})`, async ({ page, request, clean }) => {
    await lifeWorld(request)
    const ov = await openLife(page, p, '?filter=title~%3Dbravo')
    await expect(ov.locator('.ov-rows .dname')).toHaveText([LIFE_OPEN[1]!])
    await expect(ov.getByTestId('ov-plot-cap')).toBeVisible()
    await shot(page, `life-open-term-${p.tag}`)
    await axeClean(page, `overview open term ${p.tag}`)
    await expect(ov.getByTestId('ov-plot-cap')).toContainText(', across 1 matching open defect.')
    await expect(ov.getByTestId('defect-bars-plot')).toHaveAttribute('aria-label', /, across 1 matching open defect$/)
    clean('overview open term')
  })
}
