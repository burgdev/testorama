/**
 * THE PERFORMANCE COUNTS (openspec improve-web-performance, tasks 1.1 and
 * 5.3; ruling R11: a count gates, a clock is asked on a quiet box). The
 * journey gate asserts what does not depend on the box: the bytes of
 * script a view asks for on a first visit, how many data requests precede
 * its first paint, how many rows the report's tree mounts and how many it
 * stands for. No cell here reads a clock. The times live in the scale
 * family (scale.e2e.ts), behind the reference (reference.ts).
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
/** NAMED (lot 1a): the tree mounts every open row until it is windowed
 *  (rulings R1 to R3, lot 1b), when both bounds become 100. */
const MOUNTED = { arrival: ARRIVAL_ROWS, open: OPEN_ROWS }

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

test.describe('the report tree of 600 results', () => {
  test('it stands for 204 rows on arrival and 584 with every level open, and mounts no more', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    await page.goto(`${HOME}/testruns/${world.run}/report`)
    const height = (rows: number) => (rows + 1) * ROW
    await expect
      .poll(async () => (await tree(page)).height, { message: 'the arrival: the tree opened to the first failure' })
      .toBe(height(ARRIVAL_ROWS))
    const arrival = await tree(page)
    console.log(`perf · the tree on arrival: ${arrival.rows} rows mounted, ${arrival.height} px`)
    expect(arrival.rowHeights, 'a row stands 36 px').toEqual([ROW])
    expect(arrival.rows, `rows mounted on arrival, named at ${MOUNTED.arrival}`).toBeLessThanOrEqual(MOUNTED.arrival)
    expect(arrival.more, 'the capped suite says so').toBe(1)

    await page.getByTestId('tree-rail-all').click()
    await expect
      .poll(async () => (await tree(page)).height, { message: 'every level open', timeout: 30_000 })
      .toBe(height(OPEN_ROWS))
    const open = await tree(page)
    console.log(`perf · the tree with every level open: ${open.rows} rows mounted, ${open.height} px`)
    expect(open.rows, `rows mounted with every level open, named at ${MOUNTED.open}`).toBeLessThanOrEqual(MOUNTED.open)
    clean('the report tree of 600 results')
  })
})
