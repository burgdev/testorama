/**
 * THE PERFORMANCE COUNTS (openspec improve-web-performance, tasks 1.1 and
 * 5.3; ruling R11: a count gates, a clock is asked on a quiet box). The
 * journey gate asserts what does not depend on the box: the bytes of
 * script a view asks for on a first visit, how many data requests precede
 * its first paint, how many rows the report's tree mounts and how many it
 * stands for. No cell here reads a clock. The times live in the scale
 * family (scale.e2e.ts), behind the reference (reference.ts).
 *
 * THE TREE'S CELLS (lot 1b) read the windowed tree on the same run: what it
 * mounts, what it stands for, and what a reader does to it. They count and
 * place, and read no clock. Two make a run of their own in the fixture's
 * project and remove it.
 *
 * THE FIXTURE is seed-journey.sh's `--rows` block, seeded by this file into
 * a project of its own (`perf-rows`, ruling R14): one run of 600 results in
 * three suites. Every project view is measured on it, so no other journey's
 * data moves a number.
 *
 * THE BUDGETS are the spec's table ("A measured view's first load has a
 * script budget"), each moved once by what its view grew between the
 * design's base and the base this gate landed on: the report 545 to 550
 * (the failed tests of the run view and the rebuilt attachments), Defects
 * 565 to 566. A budget is never raised to make a red cell pass.
 *
 * A NAMED NUMBER is a view that stood over its budget when the gate landed
 * (the late loading is not built yet): it may not grow past that number
 * plus 5 percent, and its line goes when it is cured.
 */
import { execFileSync } from 'node:child_process'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Browser, Page, Request } from '@playwright/test'
import { test, expect, collectFetchFailures } from './helpers'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const PROJECT = 'perf-rows'
const REF = 'perf-rows#1'
const HOME = `/spaces/general/projects/${PROJECT}`
const SIZE = { width: 1440, height: 900 }

/** a report row and the load-more row stand 36 px at this size (ruling R1) */
const ROW = 36
/** the rows the tree of the 600 result run holds: the root, the three
 *  suites and the first 200 of Suite 0 on arrival; every suite's rows (200
 *  of 220, 200 and 180) with every level open. One load-more row beside. */
const ARRIVAL_ROWS = 204
const OPEN_ROWS = 584
/** the windowed tree (rulings R1 to R3): what it mounts stays under this,
 *  whatever it stands for */
const MOUNTED = 100

/** what a named view may grow by: the headroom the spec gives a lowered budget */
const NAMED_HEADROOM = 1.05

/** the data requests the spec names before the first paint, once each: the
 *  identity and the projects list */
const NAMED_REQUESTS = ['/api/v1/me', '/api/v1/projects']

/** a number this small is no page load: the sizes were not read (a cached
 *  or opaque response), never a light view */
const FLOOR_KB = 100

interface World {
  run: string
  result: string
  caseId: string
}

interface View {
  name: string
  /** KB compressed (1,024 bytes), the spec's table */
  budget: number
  /** NAMED: over the budget when the gate landed, measured then */
  named?: number
  path: (w: World) => string
  /** the view's rows: what "shown" means for this view */
  ready: string
}

const VIEWS: View[] = [
  {
    name: 'Projects overview',
    budget: 345,
    path: () => '/projects',
    ready: `[data-testid="project-card-${PROJECT}"], [data-testid="project-row-${PROJECT}"]`,
  },
  { name: 'Storage', budget: 345, path: () => '/storage', ready: 'dd.tor-nums' },
  { name: 'Test runs', budget: 405, path: () => `${HOME}/testruns`, ready: '[data-testid="testrun-table"] tbody tr' },
  {
    name: 'Test case',
    budget: 390,
    named: 607,
    path: (w) => `${HOME}/testcases/${w.caseId}`,
    ready: '[data-testid="case-head"]',
  },
  { name: 'Settings', budget: 430, path: () => '/settings', ready: '[data-testid^="settings-nav-"]' },
  { name: 'Test cases', budget: 450, named: 670, path: () => `${HOME}/testcases`, ready: '[data-case-row]' },
  {
    name: 'Report with a test open',
    budget: 550,
    named: 1042,
    path: (w) => `${HOME}/testruns/${w.run}/report#${w.result}`,
    ready: '.rp-detail-body [data-testid]',
  },
  // the demo project's registry: it has defects, the fixture's project none
  {
    name: 'Defects',
    budget: 566,
    path: () => '/spaces/general/projects/demo/defects',
    ready: '[data-testid="registry-list"] [id^="reg-name-"]',
  },
]

let world: World

async function api<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE}${path}`)
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return ((await res.json()) as { data: T }).data
}

test.beforeAll(async () => {
  execFileSync('bash', [resolve(ROOT, 'web/tests/journey/seed-journey.sh'), BASE, '--rows'], {
    cwd: ROOT,
    stdio: 'inherit',
  })
  const runs = await api<Array<{ id: string; externalRef?: string }>>(`/api/v1/projects/${PROJECT}/testruns?limit=10`)
  const run = runs.find((r) => r.externalRef === REF)?.id
  if (!run) throw new Error(`${REF} is not on the server after its seed`)
  const results = await api<Array<{ id: string; caseId: string; status: string }>>(
    `/api/v1/projects/${PROJECT}/testruns/${run}/results?limit=200`,
  )
  const failed = results.find((r) => r.status === 'failed')
  if (!failed) throw new Error(`${REF} has no failed result`)
  world = { run, result: failed.id, caseId: failed.caseId }
})

/** waits until no request is under way and none has started for a second.
 *  The live stream never ends, so it is not waited for. */
function quietNetwork(page: Page): () => Promise<void> {
  const pending = new Set<Request>()
  let last = Date.now()
  const lives = (r: Request) => r.resourceType() === 'eventsource' || new URL(r.url()).pathname.endsWith('/events')
  page.on('request', (r) => {
    if (lives(r)) return
    pending.add(r)
    last = Date.now()
  })
  const done = (r: Request) => {
    if (pending.delete(r)) last = Date.now()
  }
  page.on('requestfinished', done)
  page.on('requestfailed', done)
  return async () => {
    // the answer is the requests still under way, so a red names them
    await expect
      .poll(
        () =>
          pending.size === 0 && Date.now() - last >= 1000
            ? 'quiet'
            : `under way: ${[...pending].map((r) => new URL(r.url()).pathname).join(', ')}`,
        { message: 'the network is quiet', timeout: 30_000 },
      )
      .toBe('quiet')
  }
}

interface Script {
  path: string
  bytes: number
}

/** one first visit: an empty cache (a context of its own), until the
 *  view's rows are shown and the network is quiet */
async function firstVisit(browser: Browser, view: View): Promise<Script[]> {
  const context = await browser.newContext({ baseURL: BASE, viewport: SIZE })
  try {
    const page = await context.newPage()
    const failures = collectFetchFailures(page)
    const quiet = quietNetwork(page)
    await page.addInitScript(() => performance.setResourceTimingBufferSize(3000))
    await page.goto(view.path(world))
    await expect(page.locator(view.ready).first(), `${view.name}: its rows are shown`).toBeVisible()
    await quiet()
    const entries = await page.evaluate(() =>
      (performance.getEntriesByType('resource') as PerformanceResourceTiming[]).map((e) => ({
        path: new URL(e.name).pathname,
        bytes: e.encodedBodySize,
      })),
    )
    expect(failures, `${view.name}: zero failed fetches`).toEqual([])
    const scripts = new Map<string, number>()
    for (const e of entries) {
      if (e.path.endsWith('.js')) scripts.set(e.path, Math.max(e.bytes, scripts.get(e.path) ?? 0))
    }
    return [...scripts].map(([path, bytes]) => ({ path, bytes })).sort((a, b) => b.bytes - a.bytes)
  } finally {
    await context.close()
  }
}

/** THE DATA REQUESTS BEFORE THE FIRST PAINT, at a moment no clock decides:
 *  every data answer is held, and every script the document does not name
 *  itself, so the shell paints with nothing delivered. What is asked by then
 *  the page asks on its own. A request that waits for an answer (the nav
 *  badges wait for the identity) or for a view's file is not counted, however
 *  late the paint comes on this box. */
async function askedUnanswered(browser: Browser, view: View): Promise<string[]> {
  const context = await browser.newContext({ baseURL: BASE, viewport: SIZE })
  try {
    const page = await context.newPage()
    const html = await (await page.request.get('/', { headers: { Accept: 'text/html' } })).text()
    const shell = [...html.matchAll(/(?:src|href)="(\/[^"]+\.js)"/g)].map((m) => m[1])
    expect(shell.length, 'the document names the shell\'s scripts').toBeGreaterThan(1)
    const asked: string[] = []
    let last = Date.now()
    await page.route('**/*', async (route) => {
      const request = route.request()
      const path = new URL(request.url()).pathname
      if (request.resourceType() === 'fetch' || request.resourceType() === 'xhr') {
        asked.push(path)
        last = Date.now()
        return
      }
      if (request.resourceType() === 'script' && !shell.includes(path)) return
      await route.continue()
    })
    await page.goto(view.path(world), { waitUntil: 'commit' })
    await page.waitForFunction(() => performance.getEntriesByName('first-contentful-paint').length > 0, undefined, {
      timeout: 15_000,
    })
    const painted = Date.now()
    await expect
      .poll(() => Date.now() - Math.max(last, painted) >= 1000, { message: `${view.name}: no more is asked` })
      .toBe(true)
    return [...asked]
  } finally {
    await context.close()
  }
}

const kb = (bytes: number) => bytes / 1024

test.describe('the script a first visit asks for', () => {
  for (const view of VIEWS) {
    test(`${view.name}: within its budget, two data requests before the first paint`, async ({ browser }) => {
      test.setTimeout(90_000)
      const scripts = await firstVisit(browser, view)
      const asked = await askedUnanswered(browser, view)
      const unnamed = [...asked]
      for (const name of NAMED_REQUESTS) {
        const at = unnamed.indexOf(name)
        if (at >= 0) unnamed.splice(at, 1)
      }
      const measured = kb(scripts.reduce((sum, s) => sum + s.bytes, 0))
      const limit = view.named ? Math.ceil(view.named * NAMED_HEADROOM) : view.budget
      const named = view.named ? `, named at ${view.named} KB: its limit is ${limit}` : ''
      const line =
        `${view.name}: ${measured.toFixed(1)} KB of script in ${scripts.length} files, ` +
        `budget ${view.budget} KB${named}; ${asked.length} data requests before the first paint`
      console.log(`perf · ${line}`)
      const largest = scripts
        .slice(0, 5)
        .map((s) => `${kb(s.bytes).toFixed(1)} KB ${s.path}`)
        .join('\n  ')

      expect(measured, `${view.name}: the sizes were read`).toBeGreaterThan(FLOOR_KB)
      expect.soft(measured, `${line}\nthe five largest files:\n  ${largest}`).toBeLessThanOrEqual(limit)
      expect(asked, `${view.name}: the requests were seen`).toContain('/api/v1/me')
      expect
        .soft(unnamed, `${view.name}: data requests before the first paint beyond ${NAMED_REQUESTS.join(' and ')}`)
        .toEqual([])
    })
  }
})

/** what the report's tree mounts, and the height it stands */
async function tree(page: Page) {
  return page.getByTestId('results-tree').evaluate((el) => ({
    rows: el.querySelectorAll('.trow').length,
    more: el.querySelectorAll('.load-more-row').length,
    // the rows' own height, whatever stands for them: the list's padding off
    height: Math.round(
      el.getBoundingClientRect().height -
        parseFloat(getComputedStyle(el).paddingTop) -
        parseFloat(getComputedStyle(el).paddingBottom),
    ),
    rowHeights: [...new Set([...el.querySelectorAll('.trow')].map((r) => Math.round(r.getBoundingClientRect().height)))],
  }))
}

// ── THE WINDOWED TREE (rulings R1 to R3; pins P1 to P4, P6, P8, P9, P22) ──

const reportOf = (run: string) => `${HOME}/testruns/${run}/report`
const PHONE = { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true }
/** a row on a coarse pointer (ruling R1); the load-more row stays 36 */
const TOUCH_ROW = 44

const pane = (page: Page) => page.getByTestId('pane-panel-tests')
const treeRows = (page: Page) => page.locator('[data-testid="results-tree"] .trow')

/** the arrival, settled: the tree stands for its open rows */
async function arrive(page: Page, run: string, height: number) {
  await page.goto(reportOf(run))
  await expect.poll(async () => (await tree(page)).height, { message: 'the arrival' }).toBe(height)
}

/** scrolls the tests pane to a part of its way, and two frames on */
async function scrollPane(page: Page, to: number) {
  await pane(page).evaluate(async (el, to) => {
    el.scrollTop = Math.round((el.scrollHeight - el.clientHeight) * to)
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
  }, to)
}

/** THE COVERAGE: the part of the list's box that the pane shows is covered
 *  by mounted rows, without a gap. Answers the widest gap, in px */
async function gap(page: Page, list = 'results-tree') {
  return pane(page).evaluate((sp, list) => {
    const el = list === 'results-tree' ? sp.querySelector('[data-testid="results-tree"]')! : sp.querySelector('.rp-flat')!
    const style = getComputedStyle(el)
    const view = sp.getBoundingClientRect()
    const box = el.getBoundingClientRect()
    const from = Math.max(view.top, box.top + parseFloat(style.paddingTop))
    const to = Math.min(view.bottom, box.bottom - parseFloat(style.paddingBottom))
    let reached = from
    let widest = 0
    for (const row of el.querySelectorAll('.trow, .load-more-row')) {
      const r = row.getBoundingClientRect()
      if (r.bottom <= from || r.top >= to) continue
      widest = Math.max(widest, r.top - reached)
      reached = Math.max(reached, r.bottom)
    }
    return Math.round(Math.max(widest, to - reached))
  }, list)
}

/** the most rows the tree held at any moment from here on */
async function watchRows(page: Page): Promise<() => Promise<number>> {
  await page.evaluate(() => {
    const w = window as unknown as { rowPeak: number }
    w.rowPeak = 0
    const count = () => {
      w.rowPeak = Math.max(w.rowPeak, document.querySelectorAll('[data-testid="results-tree"] .trow').length)
    }
    count()
    new MutationObserver(count).observe(document.body, { childList: true, subtree: true })
  })
  return () => page.evaluate(() => (window as unknown as { rowPeak: number }).rowPeak)
}

/** the focused row, in words a failure can read */
const focused = (page: Page) =>
  page.evaluate(() => {
    const el = document.activeElement as HTMLElement | null
    const sp = document.querySelector('[data-testid="pane-panel-tests"]')!.getBoundingClientRect()
    const r = el?.getBoundingClientRect()
    return {
      key: el?.dataset.treeKey ?? '',
      level: el?.getAttribute('aria-level') ?? '',
      pos: Number(el?.getAttribute('aria-posinset') ?? 0),
      set: Number(el?.getAttribute('aria-setsize') ?? 0),
      inView: !!r && r.top >= sp.top - 1 && r.bottom <= sp.bottom + 1,
    }
  })

/** a run of this file's own in the fixture's project: `count` results in
 *  one suite, the first `failed` of them failed, leaves in start order.
 *  `wave` adds more that start before every one of them */
async function ownRun(count: number, failed: number) {
  const stamp = Date.now()
  const post = async (path: string, body: unknown) => {
    const res = await fetch(`${BASE}/api/v1/projects/${PROJECT}/testruns${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    if (!res.ok) throw new Error(`POST ${path}: ${res.status}`)
    return (await res.json()) as { data?: { id: string }; id?: string }
  }
  const made = await post('', { external_ref: `perf-rows#own-${stamp}`, title: 'Rows, its own', started_at: stamp })
  const id = (made.data ?? made).id!
  let serial = 0
  const results = (n: number, from: number, failing: number) =>
    Array.from({ length: n }, (_, i) => {
      const key = `perf-own-${stamp}-${serial++}`
      return {
        uuid: key,
        historyId: key,
        name: `own ${String(serial).padStart(4, '0')}`,
        fullName: `perf.own.case${serial}`,
        status: i < failing ? 'failed' : 'passed',
        stage: 'finished',
        start: from + i,
        stop: from + i + 5,
        labels: [
          { name: 'parentSuite', value: 'Rows' },
          { name: 'suite', value: 'Own' },
        ],
      }
    })
  await post(`/${id}/results`, results(count, stamp, failed))
  return {
    id,
    wave: (n: number) => post(`/${id}/results`, results(n, stamp - 100_000, 0)),
    /** finished and removed, whether the cell passed or not */
    async remove() {
      await post(`/${id}/finish`, { finish_reason: 'explicit' })
      const res = await fetch(`${BASE}/api/v1/projects/${PROJECT}/testruns/${id}`, { method: 'DELETE' })
      if (!res.ok) throw new Error(`DELETE ${id}: ${res.status}`)
    },
  }
}

test.describe('the report tree of 600 results', () => {
  test('it stands for 204 rows on arrival and 584 with every level open, and mounts no more', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    const height = (rows: number) => (rows + 1) * ROW
    await arrive(page, world.run, height(ARRIVAL_ROWS))
    const arrival = await tree(page)
    console.log(`perf · the tree on arrival: ${arrival.rows} rows mounted, ${arrival.height} px`)
    expect(arrival.rowHeights, 'a row stands 36 px').toEqual([ROW])
    expect(arrival.rows, `rows mounted on arrival: under ${MOUNTED}`).toBeLessThan(MOUNTED)
    expect(arrival.more, 'the capped suite\'s load-more stays a tab stop').toBe(1)
    await scrollPane(page, 1)
    await expect(page.locator('.load-more-row'), 'the capped suite says so').toHaveText('showing 200 of 220: load more')

    await page.getByTestId('tree-rail-all').click()
    await expect
      .poll(async () => (await tree(page)).height, { message: 'every level open', timeout: 30_000 })
      .toBe(height(OPEN_ROWS))
    const open = await tree(page)
    console.log(`perf · the tree with every level open: ${open.rows} rows mounted, ${open.height} px`)
    expect(open.rows, `rows mounted with every level open: under ${MOUNTED}`).toBeLessThan(MOUNTED)
    clean('the report tree of 600 results')
  })

  test('the window follows the scroll, and its rows read against the loaded level', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    await arrive(page, world.run, (ARRIVAL_ROWS + 1) * ROW)
    for (const to of [0.5, 1, 0]) {
      await scrollPane(page, to)
      expect(await gap(page), `the rows cover the scrollport at ${to} of the way`).toBeLessThanOrEqual(1)
      expect((await tree(page)).rows).toBeLessThan(MOUNTED)
    }
    await scrollPane(page, 0.5)
    const leaf = treeRows(page).locator('nth=20')
    await expect(leaf).toHaveAttribute('aria-level', '3')
    await expect(leaf).toHaveAttribute('aria-setsize', '200')
    const pos = Number(await leaf.getAttribute('aria-posinset'))
    await expect(leaf.locator('.ord'), 'a leaf\'s number is its place among the leaves').toHaveText(String(pos))
    clean('the window at 1440')
  })

  test('the rows the reader holds: thirty Downs, a focused row scrolled away', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    await arrive(page, world.run, (ARRIVAL_ROWS + 1) * ROW)
    const last = treeRows(page).last()
    await last.focus()
    const from = await focused(page)
    for (let i = 0; i < 30; i++) await page.keyboard.press('ArrowDown')
    await expect
      .poll(async () => {
        const at = await focused(page)
        return [at.pos, at.level, at.inView]
      }, { message: `thirty rows on from ${from.pos}, in view` })
      .toEqual([from.pos + 30, from.level, true])

    const held = await focused(page)
    await pane(page).hover()
    await page.mouse.wheel(0, 3000)
    await expect.poll(async () => (await focused(page)).inView, { message: 'scrolled away' }).toBe(false)
    expect((await focused(page)).key, 'the focus stays on its row').toBe(held.key)
    expect((await tree(page)).rows).toBeLessThan(MOUNTED)
    await page.keyboard.press('ArrowDown')
    await expect
      .poll(async () => {
        const at = await focused(page)
        return [at.pos, at.inView]
      })
      .toEqual([held.pos + 1, true])
    // Up on the first row wraps to the last, Down on the last to the first
    await scrollPane(page, 0)
    await treeRows(page).first().focus()
    const first = await focused(page)
    await page.keyboard.press('ArrowUp')
    await expect.poll(async () => (await focused(page)).key).not.toBe(first.key)
    expect((await focused(page)).level, 'the last open row is a suite').toBe('2')
    await page.keyboard.press('ArrowDown')
    await expect.poll(async () => (await focused(page)).key).toBe(first.key)
    clean('the keyboard over the window')
  })

  test('only the reader\'s own expand reveals rows: none that the scroll mounts', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    await arrive(page, world.run, (ARRIVAL_ROWS + 1) * ROW)
    const moving = () =>
      page.evaluate(
        () =>
          [...document.querySelectorAll('[data-testid="results-tree"] .trow')].filter((r) => r.getAnimations().length > 0)
            .length,
      )
    expect(await moving(), 'the arrival moves nothing').toBe(0)
    const suite = page.getByTestId('tree-node-Suite 0')
    await suite.click()
    await expect.poll(async () => (await tree(page)).height).toBe(4 * ROW)
    // every reveal the tree starts from here on, its load-more rows' too
    await page.evaluate(() => {
      const started: string[] = []
      ;(window as unknown as { started: string[] }).started = started
      document.addEventListener('animationstart', (e) => {
        const row = e.target as HTMLElement
        if (row.matches('[data-testid="results-tree"] :is(.trow, .load-more-row)')) started.push(row.className)
      })
    })
    const reveals = () => page.evaluate(() => (window as unknown as { started: string[] }).started.length)
    await suite.click()
    await expect.poll(reveals, { message: 'the reader\'s expand reveals' }).toBeGreaterThan(0)
    await expect.poll(moving, { message: 'the reveal played' }).toBe(0)
    const once = await reveals()
    // the tree hides behind a search's list and shows again
    const input = page.locator('.rp-torfilter [data-testid="filter-input"]')
    await input.fill('case 01')
    await input.press('Enter')
    await expect(page.getByTestId('results-tree')).toBeHidden()
    await page.locator('[data-testid="quick-clear"], [data-testid="tor-filter-clear"]').first().click()
    await expect(page.getByTestId('results-tree')).toBeVisible()
    await page.evaluate(async () => {
      for (let i = 0; i < 3; i++) await new Promise((r) => requestAnimationFrame(r))
    })
    expect(await reveals(), 'the tree shown again reveals nothing').toBe(once)
    await scrollPane(page, 0.5)
    expect(await moving(), 'rows the scroll mounts stand still').toBe(0)
    await scrollPane(page, 0)
    expect(await moving(), 'a revealed row mounted again stands still').toBe(0)
    expect(await reveals()).toBe(once)
    await expect(page.locator('[data-testid="results-tree"] .tor-tree-reveal')).toHaveCount(0)
    clean('the reveal')
  })

  test('a filter committed and cleared never mounts the tree behind it, and keeps the place', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    await arrive(page, world.run, (ARRIVAL_ROWS + 1) * ROW)
    await scrollPane(page, 0.6)
    const place = await pane(page).evaluate((el) => el.scrollTop)
    const peak = await watchRows(page)
    const input = page.locator('.rp-torfilter [data-testid="filter-input"]')
    await input.fill('case 01')
    await input.press('Enter')
    await expect(page.locator('.rp-flat .trow').first()).toBeVisible()
    await expect(page.getByTestId('results-tree')).toBeHidden()
    // the keyboard walks the list that owns the pane, not the hidden tree
    const number = () => page.evaluate(() => Number(document.activeElement?.querySelector('.ord')?.textContent))
    await page.locator('.rp-flat .trow').first().focus()
    const first = await number()
    await page.keyboard.press('ArrowDown')
    await expect.poll(number).toBe(first + 1)
    await page.locator('[data-testid="quick-clear"], [data-testid="tor-filter-clear"]').first().click()
    await expect(page.getByTestId('results-tree')).toBeVisible()
    await expect.poll(() => pane(page).evaluate((el) => el.scrollTop), { message: 'the place kept' }).toBe(place)
    expect(await gap(page)).toBeLessThanOrEqual(1)
    expect(await peak(), 'never the whole tree').toBeLessThan(MOUNTED)
    clean('a filter over the windowed tree')
  })

  // two widths under 1024, where the failed tests stand above the tree: the
  // phone, and a mid width whose head resizes no pane as it scrolls (on the
  // phone that resize reads the list's place again by itself)
  for (const tier of [
    { name: 'at 390 on a coarse pointer: 44 px rows', device: PHONE, row: TOUCH_ROW },
    { name: 'at 900 on a fine pointer: 36 px rows', device: { viewport: { width: 900, height: 800 } }, row: ROW },
  ]) {
    test(`${tier.name}, true spacers, the list above the tree grows`, async ({ browser }) => {
      test.setTimeout(120_000)
      const run = await ownRun(200, 60)
      const context = await browser.newContext({ baseURL: BASE, ...tier.device })
      try {
        const page = await context.newPage()
        const failures = collectFetchFailures(page)
        // the root, the suite and its 200 leaves
        await arrive(page, run.id, 202 * tier.row)
        expect((await tree(page)).rowHeights).toEqual([tier.row])
        for (const to of [0.5, 1, 0]) {
          await scrollPane(page, to)
          expect(await gap(page), `the rows cover the scrollport at ${to} of the way`).toBeLessThanOrEqual(1)
          expect((await tree(page)).rows).toBeLessThan(MOUNTED)
        }
        // every row measured: from here a measure corrects nothing
        for (let step = 0; step <= 20; step++) await scrollPane(page, step / 20)
        await scrollPane(page, 0)
        const top = () => page.getByTestId('results-tree').evaluate((el) => el.getBoundingClientRect().top)
        const before = await top()
        await page.getByTestId('run-attention-all').click()
        await expect.poll(async () => (await top()) - before, { message: 'the failed tests grow' }).toBeGreaterThan(1500)
        for (const to of [0.4, 0.6, 0.9]) {
          await scrollPane(page, to)
          expect(await gap(page), `after "Show all", at ${to} of the way`).toBeLessThanOrEqual(1)
        }
        // STAGED: a block grows above the tree while the reader is down in
        // it, and nothing changes size but what stands above. ("Show all"
        // alone cannot show a stale place: the head folds as the reader
        // scrolls back down, the pane resizes, and that reads it again)
        await scrollPane(page, 0.5)
        await page.getByTestId('results-tree-sidebar').evaluate((tree) => {
          const block = document.createElement('div')
          block.style.height = '1500px'
          tree.before(block)
        })
        for (const by of [1, 200, -400]) {
          await pane(page).evaluate(async (el, by) => {
            el.scrollTop += by
            await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
          }, by)
          expect(await gap(page), `under a grown block, ${by} px on`).toBeLessThanOrEqual(1)
        }
        expect(failures, 'zero failed fetches').toEqual([])
      } finally {
        await context.close()
        await run.remove()
      }
    })
  }

  test('rows a live wave adds above the window do not move the reader', async ({ page, clean }) => {
    test.setTimeout(120_000)
    // 100 and then 160 leaves: under the level's cap of 200
    const run = await ownRun(100, 1)
    try {
      await page.setViewportSize(SIZE)
      await arrive(page, run.id, 102 * ROW)
      await scrollPane(page, 0.5)
      // the row across the scrollport's top edge, and where it stands
      const atTop = () =>
        pane(page).evaluate((sp) => {
          const edge = sp.getBoundingClientRect().top
          const row = [...sp.querySelectorAll<HTMLElement>('[data-testid="results-tree"] .trow')].find(
            (r) => r.getBoundingClientRect().bottom > edge,
          )!
          return { key: row.dataset.treeKey!, y: Math.round(row.getBoundingClientRect().top - edge) }
        })
      const before = await atTop()
      await run.wave(60)
      // arrivals wait in the pill while the reader is down the list
      await page.getByTestId('report-new-results-pill').click()
      await expect.poll(async () => (await tree(page)).height, { message: 'the wave landed' }).toBe(162 * ROW)
      await expect.poll(atTop, { message: 'the same row at the same place' }).toEqual(before)
      expect((await tree(page)).rows).toBeLessThan(MOUNTED)
      clean('a live wave over the windowed tree')
    } finally {
      await run.remove()
    }
  })

  test('rows a live wave adds above the flat list\'s window do not move the reader', async ({ page, clean }) => {
    test.setTimeout(120_000)
    const run = await ownRun(100, 1)
    try {
      await page.setViewportSize(SIZE)
      await arrive(page, run.id, 102 * ROW)
      await page.getByTestId('tree-group-by').click()
      await page.getByTestId('tree-group-flat').click()
      const rows = page.locator('.rp-flat .trow')
      await expect(rows.first()).toBeVisible()
      const size = () => page.locator('.rp-flat li[aria-setsize]').first().getAttribute('aria-setsize')
      await expect.poll(size).toBe('100')
      // the menu hands focus back to its button as it closes, and that
      // brings the button into view: scrolling earlier would be undone
      await expect(page.getByTestId('tree-group-by')).toBeFocused()
      await scrollPane(page, 0.5)
      const atTop = () =>
        pane(page).evaluate((sp) => {
          const edge = sp.getBoundingClientRect().top
          const row = [...sp.querySelectorAll<HTMLElement>('.rp-flat .trow')].find(
            (r) => r.getBoundingClientRect().bottom > edge,
          )!
          return { key: row.dataset.treeKey!, y: Math.round(row.getBoundingClientRect().top - edge) }
        })
      const before = await atTop()
      await run.wave(60)
      await page.getByTestId('report-new-results-pill').click()
      await expect.poll(size, { message: 'the wave landed' }).toBe('160')
      await expect.poll(atTop, { message: 'the same row at the same place' }).toEqual(before)
      expect(await rows.count()).toBeLessThan(MOUNTED)
      clean('a live wave over the windowed flat list')
    } finally {
      await run.remove()
    }
  })

  test('the flat list windows the same way and walks its own rows', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    await arrive(page, world.run, (ARRIVAL_ROWS + 1) * ROW)
    await page.getByTestId('tree-group-by').click()
    await page.getByTestId('tree-group-flat').click()
    const rows = page.locator('.rp-flat .trow')
    await expect(rows.first()).toBeVisible()
    expect(await rows.count()).toBeLessThan(MOUNTED)
    await expect(page.locator('.rp-flat li[aria-setsize="500"]').first()).toBeAttached()
    for (const to of [0.5, 1, 0]) {
      await scrollPane(page, to)
      expect(await gap(page, 'flat'), `the rows cover the scrollport at ${to} of the way`).toBeLessThanOrEqual(1)
      expect(await rows.count()).toBeLessThan(MOUNTED)
    }
    await rows.last().focus()
    const number = () => page.evaluate(() => Number(document.activeElement?.querySelector('.ord')?.textContent))
    const from = await number()
    for (let i = 0; i < 30; i++) await page.keyboard.press('ArrowDown')
    await expect.poll(number).toBe(from + 30)
    expect((await focused(page)).inView).toBe(true)
    // the focused row scrolls away: the focus stays, Down takes its neighbour
    await pane(page).hover()
    await page.mouse.wheel(0, -6000)
    await expect.poll(async () => (await focused(page)).inView, { message: 'scrolled away' }).toBe(false)
    await page.keyboard.press('ArrowDown')
    await expect.poll(number).toBe(from + 31)
    // and Tab, scrolled away again, takes the next row of the list
    await pane(page).hover()
    await page.mouse.wheel(0, -6000)
    await expect.poll(async () => (await focused(page)).inView, { message: 'scrolled away again' }).toBe(false)
    await page.keyboard.press('Tab')
    await expect.poll(number).toBe(from + 32)
    // a window that loses the focus: the row keeps it and says focusout to
    // nobody (staged: a headless page never blurs), then a wheel passes over
    await page.evaluate(() => document.activeElement!.dispatchEvent(new FocusEvent('focusout', { bubbles: true })))
    await pane(page).hover()
    await page.mouse.wheel(0, -6000)
    await expect.poll(async () => (await focused(page)).inView, { message: 'scrolled away, blurred' }).toBe(false)
    expect(await number(), 'the blurred window keeps its row').toBe(from + 32)
    // a step that wraps lands on no neighbour: Up on the first row, scrolled
    // away, takes the last row of the list
    await scrollPane(page, 0)
    await rows.first().focus()
    await expect.poll(number).toBe(1)
    await pane(page).hover()
    await page.mouse.wheel(0, 6000)
    await expect.poll(async () => (await focused(page)).inView, { message: 'the first row scrolled away' }).toBe(false)
    await page.keyboard.press('ArrowUp')
    await expect.poll(number).toBe(500)
    clean('the flat list')
  })

  test('the compare view\'s tree, in its own scroller, windows too', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    // the harness route has no project in its path: the view reads it from the run
    await page.goto(`/testruns/${world.run}/report/compare-awesome-testorama`)
    const list = page.getByTestId('results-tree')
    await expect(list.locator('.trow').first()).toBeVisible()
    await page.getByTestId('tree-rail-all').click()
    await expect
      .poll(() => list.evaluate((el) => el.scrollHeight), { timeout: 30_000 })
      .toBeGreaterThan(OPEN_ROWS * ROW)
    expect(await list.locator('.trow').count()).toBeLessThan(MOUNTED)
    await list.evaluate(async (el) => {
      el.scrollTop = el.scrollHeight
      await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
    })
    await expect(list.locator('.trow').last()).toBeInViewport()
    expect(await list.locator('.trow').count()).toBeLessThan(MOUNTED)
    clean('the compare view\'s tree')
  })
})
