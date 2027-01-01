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
 * THE EARLY REQUEST'S CELLS (lot 3) read what the document asks for: the
 * view's files before the shell has run (its entry script is held), each
 * once, every one in the build with its static dependencies, and nothing at
 * an address the list does not know.
 *
 * THE VIEWS AND THE FIXTURE they are measured on are perfViews.ts's, which
 * the scale family times too.
 *
 * THE BUDGETS are the spec's table ("A measured view's first load has a
 * script budget"), each moved once by what its view grew between the
 * design's base and the base this gate landed on: the report 545 to 550
 * (the failed tests of the run view and the rebuilt attachments), Defects
 * 565 to 566. A budget is never raised to make a red cell pass.
 */
import AxeBuilder from '@axe-core/playwright'
import { execFileSync } from 'node:child_process'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Browser, Locator, Page, Request } from '@playwright/test'
import { test, expect, collectFetchFailures } from './helpers'
import { HOME, PROJECT, VIEWS, read, seedWorld, type View, type World } from './perfViews'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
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

/** the data requests the spec names before the first paint, once each: the
 *  identity and the projects list */
const NAMED_REQUESTS = ['/api/v1/me', '/api/v1/projects']

/** a number this small is no page load: the sizes were not read (a cached
 *  or opaque response), never a light view */
const FLOOR_KB = 100

let world: World

const api = <T>(path: string) => read<T>(BASE, path)

test.beforeAll(async () => {
  world = await seedWorld(BASE)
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
      const line =
        `${view.name}: ${measured.toFixed(1)} KB of script in ${scripts.length} files, ` +
        `budget ${view.budget} KB; ${asked.length} data requests before the first paint`
      console.log(`perf · ${line}`)
      const largest = scripts
        .slice(0, 5)
        .map((s) => `${kb(s.bytes).toFixed(1)} KB ${s.path}`)
        .join('\n  ')

      expect(measured, `${view.name}: the sizes were read`).toBeGreaterThan(FLOOR_KB)
      expect.soft(measured, `${line}\nthe five largest files:\n  ${largest}`).toBeLessThanOrEqual(view.budget)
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
async function ownRun(count: number, failed: number, title = 'Rows, its own', about = '') {
  const stamp = Date.now()
  const post = async (path: string, body: unknown) => {
    const res = await fetch(`${BASE}/api/v1/projects/${PROJECT}/testruns${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    if (!res.ok) throw new Error(`POST ${path}: ${res.status}`)
    return (res.status === 204 ? {} : await res.json()) as { data?: { id: string }; id?: string }
  }
  const made = await post('', { external_ref: `perf-rows#own-${stamp}${about}`, title, started_at: stamp })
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
  let finished = false
  let milestoneId = ''
  const finish = async (reason: 'explicit' | 'timeout') => {
    await post(`/${id}/finish`, { finish_reason: reason })
    finished = true
  }
  const milestones = async (method: string, path: string, body?: unknown) => {
    const res = await fetch(`${BASE}/api/v1/projects/${PROJECT}/milestones${path}`, {
      method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    if (!res.ok) throw new Error(`${method} milestones${path}: ${res.status}`)
    return res.status === 204 ? undefined : ((await res.json()) as { data?: { id: string }; id?: string })
  }
  return {
    id,
    finish,
    /** assigned to a milestone of its own, which `remove` takes away */
    async milestone(name: string) {
      const made = (await milestones('POST', '', { name }))!
      milestoneId = (made.data ?? made).id!
      await post(`/${id}/milestone`, { milestoneId })
    },
    wave: (n: number) => post(`/${id}/results`, results(n, stamp - 100_000, 0)),
    /** finished and removed, whether the cell passed or not */
    async remove() {
      if (!finished) await finish('explicit')
      // a milestone is deleted only once no run is assigned to it
      if (milestoneId) {
        await post(`/${id}/milestone`, { milestoneId: '' })
        await milestones('DELETE', `/${milestoneId}`)
      }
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
    // the menu hands focus back to its button as it closes, and that
    // brings the button into view: scrolling earlier would be undone
    await expect(page.getByTestId('tree-group-by')).toBeFocused()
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

// ── THE EARLY REQUEST (ruling R9; pins P16, P17 and P24) ──

/** the served document: its entry script, and the files it names, the early
 *  request's script aside */
async function servedShell(page: Page) {
  const html = await (await page.request.get('/', { headers: { Accept: 'text/html' } })).text()
  const all = [...html.matchAll(/(?:src|href)="(\/assets\/[^"]+\.(?:js|css))"/g)].map((m) => m[1]!)
  const early = all.find((f) => /\/assets\/early-[\w-]+\.js$/.test(f))
  const entry = /<script type="module"[^>]* src="([^"]+)"/.exec(html)![1]!
  return { named: all.filter((f) => f !== early), entry, early }
}

/** the early request's script, as served */
async function servedScript(page: Page) {
  const { early } = await servedShell(page)
  expect(early, 'the document names the early request\'s script').toBeTruthy()
  return (await page.request.get(early!)).text()
}

/** what the served script asks for at an address, run as the document runs it */
function earlyLinks(script: string, pathname: string): string[] {
  const links: string[] = []
  const document = {
    createElement: () => ({ setAttribute: () => {} }),
    head: { appendChild: (link: { href: string }) => links.push(link.href) },
  }
  new Function('location', 'document', script)({ pathname }, document)
  return links
}

/** every script and stylesheet the page asks for, by path, as often as asked */
function assetsAsked(page: Page): string[] {
  const asked: string[] = []
  page.on('request', (r) => {
    const path = new URL(r.url()).pathname
    if (/^\/assets\/.+\.(js|css)$/.test(path)) asked.push(path)
  })
  return asked
}

test.describe('a view\'s own files are asked for with the document', () => {
  test('the report\'s script and styles are asked for before the shell\'s script has run', async ({ browser }) => {
    test.setTimeout(90_000)
    const context = await browser.newContext({ baseURL: BASE, viewport: SIZE })
    try {
      const page = await context.newPage()
      const failures = collectFetchFailures(page)
      const { entry } = await servedShell(page)
      const asked = assetsAsked(page)
      // the shell cannot run while its entry script is held: what is asked
      // by then the document asked for itself. No clock decides it
      let run = () => {}
      const held = new Promise<void>((r) => (run = r))
      await page.route(`**${entry}`, async (route) => {
        await held
        await route.continue()
      })
      // the server's own form: with no spaces it sends a spaced address here
      await page.goto(`/projects/${PROJECT}/testruns/${world.run}/report#${world.result}`, { waitUntil: 'commit' })
      for (const file of [/\/assets\/TestRunReportView-[\w-]+\.js$/, /\/assets\/TestRunReportView-[\w-]+\.css$/]) {
        await expect.poll(() => asked.some((p) => file.test(p)), { message: `${file} before the shell has run` }).toBe(true)
      }
      await expect(page.locator('#app *'), 'the shell has not run').toHaveCount(0)
      run()
      await expect(page.locator('.rp-detail-body [data-testid]').first()).toBeVisible()
      expect(failures, 'zero failed fetches').toEqual([])
    } finally {
      await context.close()
    }
  })

  test('each view\'s files are asked for once, and the view works', async ({ browser }) => {
    test.setTimeout(180_000)
    for (const view of VIEWS) {
      const context = await browser.newContext({ baseURL: BASE, viewport: SIZE })
      try {
        const page = await context.newPage()
        const failures = collectFetchFailures(page)
        const quiet = quietNetwork(page)
        const script = await servedScript(page)
        const asked = assetsAsked(page)
        // the address the document was served at, not the one the router
        // replaced it with
        const served = await page.goto(view.path(world))
        await expect(page.locator(view.ready).first(), `${view.name}: its rows are shown`).toBeVisible()
        await quiet()
        const early = earlyLinks(script, new URL(served!.url()).pathname)
        expect(early.length, `${view.name}: its address is known`).toBeGreaterThan(0)
        expect(early.filter((f) => !asked.includes(f)), `${view.name}: named early and asked for`).toEqual([])
        expect(asked.filter((f, i) => asked.indexOf(f) !== i), `${view.name}: asked twice`).toEqual([])
        expect(failures, `${view.name}: zero failed fetches`).toEqual([])
      } finally {
        await context.close()
      }
    }
  })

  test('every file the build names exists, and every static dependency of a view is named', async ({ page }) => {
    const { named } = await servedShell(page)
    const script = await servedScript(page)
    const text = new Map<string, string>()
    const read = async (file: string) => {
      if (!text.has(file)) {
        const res = await page.request.get(file)
        expect(res.status(), `${file} is in the build`).toBe(200)
        expect(res.headers()['content-type'], `${file} is in the build`).toMatch(file.endsWith('.css') ? /^text\/css/ : /^text\/javascript/)
        text.set(file, await res.text())
      }
      return text.get(file)!
    }
    /** the files a script imports statically, by the built code itself */
    const imports = async (file: string) =>
      [...(await read(file)).matchAll(/(?:\bfrom|\bimport)\s*"\.\/([^"]+\.js)"/g)].map((m) => `/assets/${m[1]}`)
    const shell = new Set<string>()
    const stack = [...named]
    while (stack.length > 0) {
      const file = stack.pop()!
      if (shell.has(file)) continue
      shell.add(file)
      if (file.endsWith('.js')) stack.push(...(await imports(file)))
    }
    const spaced = [...VIEWS.map((v) => v.path(world)), `${HOME}/dashboards/manage`, `${HOME}/testruns/${world.run}/compare`]
    const addresses = [...new Set([...spaced, ...spaced.map((a) => a.replace('/spaces/general', ''))])]
    for (const address of addresses) {
      const pathname = address.split('#')[0]!
      const files = earlyLinks(script, pathname)
      expect(files.length, `${pathname} is known`).toBeGreaterThan(0)
      const missing: string[] = []
      for (const file of files) {
        await read(file)
        if (!file.endsWith('.js')) continue
        for (const dependency of await imports(file)) {
          if (!files.includes(dependency) && !shell.has(dependency)) missing.push(`${file} needs ${dependency}`)
        }
      }
      expect(missing, `${pathname}: needed and not named`).toEqual([])
      // a late part is never named early (ruling R6; lot 2's P12 holds the
      // report and the test case to it once the page asks, the budget cell
      // every view by its bytes: this holds the list itself)
      if (/\/testruns\/[^/]+\/report$/.test(pathname) || /\/testcases\/[^/]+$/.test(pathname)) {
        const late = (await Promise.all(files.filter((f) => f.endsWith('.js')).map(read))).filter(
          (code) => code.includes(CHART_ENGINE) || code.includes(MARKDOWN_RENDERER),
        )
        expect(late, `${pathname}: a late part is named early`).toEqual([])
      }
    }
  })

  test('an address the list does not know asks for nothing early, and the page works', async ({ page, clean }) => {
    const early = page.locator('link[data-early]')
    // the same page does ask at an address it knows
    await page.goto(`${HOME}/testruns`)
    await expect(page.locator('[data-testid="testrun-table"] tbody tr').first()).toBeVisible()
    expect(await early.count()).toBeGreaterThan(0)
    const asked = assetsAsked(page)
    await page.goto('/spaces/general/nowhere')
    await expect(page.getByTestId('not-found')).toBeVisible()
    await expect(early).toHaveCount(0)
    expect(asked.filter((f) => /\/assets\/TestRunReportView-/.test(f)), 'no view\'s files').toEqual([])
    clean('an unknown address')
  })
})

// ── THE ARRIVAL (rulings R6 to R8 and R10; pins P12 to P14, P18, P23) ──

/** a string only the chart engine's file holds */
const CHART_ENGINE = '_echarts_instance_'
/** a string only the markdown renderer's file holds (a rule name of its parser) */
const MARKDOWN_RENDERER = 'balance_pairs'
/** a line only the filter syntax help's file carries */
const FILTER_HELP = 'Built-in fields:'

/** every script the page is answered with, by its path, with its text */
function scriptsOf(page: Page) {
  const seen = new Map<string, Promise<string>>()
  page.on('response', (r) => {
    const path = new URL(r.url()).pathname
    if (path.endsWith('.js')) seen.set(path, r.text().catch(() => ''))
  })
  /** the files that hold `marker` */
  return async (marker: string) => {
    const found: string[] = []
    for (const [path, text] of seen) if ((await text).includes(marker)) found.push(path)
    return found
  }
}

const rootStatistic = /\/report\/awesome\/widgets\/statistic\.json/
const searchIndexFile = /\/report\/awesome\/widgets\/default\/search-index\.json/

/** the report mount's two reads, as the page asks for them; `early` holds
 *  what was asked before the first paint */
function mountReads(page: Page) {
  const asked = { index: [] as string[], statistic: [] as string[] }
  page.on('request', (r) => {
    if (searchIndexFile.test(r.url())) asked.index.push(r.url())
    if (rootStatistic.test(r.url())) asked.statistic.push(r.url())
  })
  return asked
}

/** a run of the demo project, by its ref, and one of its results */
async function demoResult(ref: string, name?: string) {
  const runs = await api<Array<{ id: string; externalRef?: string }>>('/api/v1/projects/demo/testruns?limit=200')
  const run = runs.find((r) => r.externalRef === ref)?.id
  if (!run) throw new Error(`${ref} is not seeded`)
  const results = await api<Array<{ id: string; name: string }>>(`/api/v1/projects/demo/testruns/${run}/results?limit=200`)
  const result = name ? results.find((r) => r.name === name) : results[0]
  if (!result) throw new Error(`${ref} has no result ${name}`)
  return { run, result: result.id }
}
const DEMO = '/spaces/general/projects/demo'

/** the test view fixture's viewed run (seeded here: its own project) */
async function testview() {
  execFileSync('bash', [resolve(ROOT, 'web/tests/journey/seed-journey.sh'), BASE, '--testview'], { cwd: ROOT, stdio: 'inherit' })
  const runs = await api<Array<{ id: string; externalRef?: string }>>('/api/v1/projects/testview/testruns?limit=20')
  const run = runs.find((r) => r.externalRef === 'journey-testview#2')!.id
  const results = await api<Array<{ id: string; name: string }>>(`/api/v1/projects/testview/testruns/${run}/results?limit=200`)
  const of = (name: string) => results.find((r) => r.name === name)!.id
  const report = (name?: string) => `/spaces/general/projects/testview/testruns/${run}/report${name ? `#${of(name)}` : ''}`
  return { run, results, of, report }
}

test.describe('the late parts', () => {
  test('a test without a chart or markdown, and its case page: neither engine among the files', async ({ page, clean }) => {
    await page.setViewportSize(SIZE)
    const holding = scriptsOf(page)
    const quiet = quietNetwork(page)
    await page.goto(`${reportOf(world.run)}#${world.result}`)
    await expect(page.locator('.rp-detail-body [data-testid]').first()).toBeVisible()
    await quiet()
    expect(await holding(CHART_ENGINE), 'the report: no chart engine').toEqual([])
    expect(await holding(MARKDOWN_RENDERER), 'the report: no markdown renderer').toEqual([])
    await page.goto(`${HOME}/testcases/${world.caseId}`)
    await expect(page.getByTestId('case-head')).toBeVisible()
    await quiet()
    expect(await holding(CHART_ENGINE), 'the test case: no chart engine').toEqual([])
    expect(await holding(MARKDOWN_RENDERER), 'the test case: no markdown renderer').toEqual([])
    clean('a test without a chart')
  })

  test('a description and a Markdown file ask the renderer once; a failed fetch offers Retry', async ({ page }) => {
    test.setTimeout(120_000)
    const { report } = await testview()
    await page.setViewportSize(SIZE)
    let refuse = true
    const renderer: string[] = []
    await page.route('**/*.js', async (route) => {
      const response = await route.fetch()
      const body = await response.text()
      if (!body.includes(MARKDOWN_RENDERER)) return route.fulfill({ response, body })
      renderer.push(new URL(route.request().url()).pathname)
      if (refuse) return route.abort()
      await route.fulfill({ response, body })
    })

    await page.goto(report('applies the discount'))
    await page.getByTestId('detail-tab-metadata').click()
    const description = page.getByTestId('result-description')
    await expect(description.getByRole('alert')).toContainText('did not load')
    refuse = false
    await description.getByRole('button', { name: 'Retry' }).click()
    // the package draws the document in a frame
    await expect(description.frameLocator('iframe').locator('body')).toContainText('Last line of the description.')
    // and the held shape leaves once the frame has sized itself: the document is SEEN
    await expect(description.locator('.md-text')).not.toHaveClass(/sizing/)
    await expect(description.locator('.md-text-doc')).toBeVisible()

    renderer.length = 0
    await page.goto(report('reads the export files'))
    await page.getByTestId('detail-tab-attachments').click()
    const chip = page.getByTestId('composed-attachments').locator('[data-testid^="att-chip-"]', { hasText: 'notes.md' }).first()
    await chip.click()
    await expect(page.getByTestId('att-preview-md').frameLocator('iframe').locator('body')).toContainText('Export notes')
    await expect(page.getByTestId('att-preview-md').locator('.md-text')).not.toHaveClass(/sizing/)
    expect(renderer.length, 'the renderer is asked once').toBe(1)
  })

  // openspec fix-ci-journey-shards-and-cases-budget: the help's text is no part
  // of a first visit (the Test cases view's budget has no room for it); the
  // dialog is, so a fetch that fails says so inside it, from either opener
  async function refusedHelp(page: Page, path: string, ready: string, lateStyle = false) {
    const help = { refuse: false, asked: 0 }
    await page.setViewportSize(SIZE)
    let refused = () => {}
    if (lateStyle) {
      // openspec fix-ci-red-shards-2: the text's stylesheet lands after its
      // script was refused, and the import asks for the script again
      const scriptRefused = new Promise<void>((r) => (refused = r))
      await page.route(/\/assets\/FilterHelpBody-[^/]+\.css$/, async (route) => {
        await scriptRefused
        // the refusal reaches the page first
        await new Promise((r) => setTimeout(r, 250))
        await route.continue()
      })
    }
    await page.route('**/*.js', async (route) => {
      const response = await route.fetch()
      const body = await response.text()
      if (!body.includes(FILTER_HELP)) return route.fulfill({ response, body })
      help.asked++
      if (help.refuse) {
        await route.abort()
        return refused()
      }
      await route.fulfill({ response, body })
    })
    const quiet = quietNetwork(page)
    await page.goto(path)
    await expect(page.locator(ready).first()).toBeVisible()
    await quiet()
    expect(help.asked, 'a first visit does not ask for the help').toBe(0)
    // from here the help's script is refused: never before, or a first visit
    // that does ask would fail to load instead of failing the line above
    help.refuse = true
    return help
  }

  /** the refused help is open: Retry is in reach and inside the dialog, draws
   *  the table, and Escape hands focus back to the opener */
  async function retryAndClose(page: Page, help: { refuse: boolean; asked: number }, opener: Locator) {
    const retry = page.locator('.late-failed button')
    await expect(retry).toBeVisible()
    // polled: the picker the help was chosen from is still leaving
    await expect
      .poll(
        () =>
          retry.evaluate((el) => {
            const r = el.getBoundingClientRect()
            return el.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2))
          }),
        { message: 'nothing stands over Retry' },
      )
      .toBe(true)
    const dialog = page.getByTestId('filter-help-dialog')
    await expect(dialog.getByRole('alert')).toHaveText('The filter syntax help did not load')
    // one load at the open: the build's preload of the script, and the
    // import's own request where that preload had failed before the
    // stylesheet landed. The alert stands once the import has answered
    const atOpen = help.asked
    expect(atOpen, 'asked by the open').toBeGreaterThanOrEqual(1)
    expect(atOpen, 'one load at the open').toBeLessThanOrEqual(2)
    help.refuse = false
    await dialog.getByRole('button', { name: 'Retry' }).click()
    await expect(dialog.locator('table.ops')).toBeVisible()
    await expect(page.locator('.late-failed')).toHaveCount(0)
    expect(help.asked - atOpen, 'asked once by Retry').toBe(1)
    expect(await dialog.evaluate((el) => el.contains(document.activeElement)), 'focus stays in the dialog').toBe(true)
    await page.keyboard.press('Escape')
    await expect(dialog).toHaveCount(0)
    await expect(opener).toBeFocused()
  }

  test('the filter syntax help is asked for when first opened from the picker; refused, the dialog offers Retry', async ({ page }) => {
    const help = await refusedHelp(page, `${HOME}/testcases`, '[data-case-row]', true)
    await page.getByTestId('filter-add').click()
    await page.getByTestId('filter-picker-help').click()
    await retryAndClose(page, help, page.getByTestId('filter-input'))
  })

  test('the filter syntax help refused over the expanded dialog: Retry is in reach, focus returns to Help', async ({ page }) => {
    const help = await refusedHelp(page, `${HOME}/testcases?filter=${encodeURIComponent('name==*case*')}`, '[data-testid="filter-expand"]')
    await page.getByTestId('filter-expand').click()
    const opener = page.getByTestId('filter-dialog').getByRole('button', { name: 'Help' })
    await opener.click()
    await retryAndClose(page, help, opener)
  })

  test('a chart attachment: the engine is asked once, the rows under it stand, a failed fetch offers Retry', async ({ page }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    const chart = await demoResult('journey-charts#1')
    // the engine's file is held, then refused once
    let release: (how: 'continue' | 'abort') => void = () => {}
    let held = new Promise<'continue' | 'abort'>((r) => (release = r))
    const engine: string[] = []
    await page.route('**/*.js', async (route) => {
      const response = await route.fetch()
      const body = await response.text()
      if (!body.includes(CHART_ENGINE)) return route.fulfill({ response, body })
      engine.push(new URL(route.request().url()).pathname)
      if ((await held) === 'abort') return route.abort()
      await route.fulfill({ response, body })
    })
    await page.goto(`${DEMO}/testruns/${chart.run}/report#${chart.result}`)
    await page.getByTestId('detail-tab-attachments').click()
    const panel = page.getByTestId('composed-attachments')
    await panel.locator('[data-testid^="att-chip-"]').first().click()
    const strip = panel.getByTestId('att-preview-echarts')
    await expect.poll(() => engine.length, { message: 'the engine is asked for' }).toBe(1)
    /** where the strip ends: everything under it stands from here */
    const end = async () => Math.round((await strip.boundingBox())!.height)
    await expect(strip).toBeVisible()
    await expect(strip.locator('.att-echarts-frame')).toBeVisible()
    const before = await end()

    // refused: the section's own error, with Retry, and the report stays
    release('abort')
    await expect(strip.getByRole('alert')).toContainText('did not load')
    expect(await end(), 'the error stands in the held place').toBe(before)
    const [worn, danger] = await strip.locator('.late-failed-text').evaluate((el) => {
      const probe = el.appendChild(document.createElement('i'))
      probe.style.color = 'var(--color-intent-danger-text)'
      const colours = [getComputedStyle(el).color, getComputedStyle(probe).color]
      probe.remove()
      return colours
    })
    expect(worn, 'a failure wears the danger text, never a hint').toBe(danger)
    await expect(page.getByTestId('detail-tab-attachments')).toBeVisible()

    held = new Promise((r) => (release = r))
    release('continue')
    await strip.getByRole('button', { name: 'Retry' }).click()
    await expect(strip.locator('canvas').first()).toBeVisible()
    expect(await end(), 'the rows under the chart do not move when it lands').toBe(before)
  })

  test('the Defects tab while its code is on the way: the pane\'s rows stand, never the table skeleton', async ({ page, clean }) => {
    await page.setViewportSize(SIZE)
    let release = () => {}
    const held = new Promise<void>((r) => (release = r))
    await page.route(/\/assets\/RegistryLane-[^/]+\.js$/, async (route) => {
      await held
      await route.continue()
    })
    await page.goto(reportOf(world.run))
    await expect(treeRows(page).first()).toBeVisible()
    await page.getByTestId('pane-tab-defects').click()
    const body = page.getByTestId('run-defects-body')
    await expect(body.locator('.held-rows .held-row')).toHaveCount(6)
    await expect(body.locator('.skel'), 'no table where a list lands').toHaveCount(0)
    release()
    await expect(body.locator('.held-rows')).toHaveCount(0)
    await expect(body.locator('li').first()).toBeVisible()
    clean('the Defects tab held')
  })

  test('the search index: none on arrival, one small read after the paint; one on the tag menu; a run switch', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    const asked = mountReads(page)
    const quiet = quietNetwork(page)
    await page.goto(reportOf(world.run))
    await expect(treeRows(page).first()).toBeVisible()
    await quiet()
    expect(asked.index, 'no search index on arrival').toEqual([])
    expect(asked.statistic.length, 'one small read of the mount').toBe(1)
    // the page's own clock orders the read: a probe from here would race it
    const order = await page.evaluate(() => {
      const res = performance.getEntriesByType('resource') as PerformanceResourceTiming[]
      const own = res.filter((e) => /\/api\/v1\/projects\/[^/]+\/testruns\/[^/?]+(\/results)?(\?|$)/.test(e.name))
      return {
        paint: performance.getEntriesByName('first-contentful-paint')[0]?.startTime ?? Infinity,
        read: res.find((e) => /\/report\/awesome\/widgets\/statistic\.json/.test(e.name))?.startTime ?? -1,
        own: own.map((e) => e.responseEnd),
      }
    })
    expect(order.read, 'the read comes after the first paint').toBeGreaterThan(order.paint)
    expect(order.own.length, 'the run and its results').toBeGreaterThanOrEqual(2)
    expect(order.read, 'and behind the report\'s own reads').toBeGreaterThanOrEqual(Math.max(...order.own))

    await page.getByTestId('report-tags-btn').click()
    await expect(page.locator('.rp-pop-tag').first()).toBeVisible()
    await page.keyboard.press('Escape')
    await page.getByTestId('report-tags-btn').click()
    await expect(page.locator('.rp-pop-tag').first()).toBeVisible()
    await quiet()
    expect(asked.index.length, 'one index request for two openings').toBe(1)
    await page.keyboard.press('Escape')

    // a switch to another run is an arrival
    const chart = await demoResult('journey-charts#1')
    await page.evaluate((to) => {
      const router = (document.querySelector('#app') as unknown as { __vue_app__: { config: { globalProperties: { $router: { push(p: string): void } } } } }).__vue_app__.config.globalProperties.$router
      router.push(to)
    }, `${DEMO}/testruns/${chart.run}/report`)
    await expect.poll(() => asked.statistic.filter((u) => u.includes(chart.run)).length, { message: 'the switch reads the new mount once' }).toBe(1)
    await quiet()
    expect(asked.statistic.length).toBe(2)
    expect(asked.index.length, 'the switch asks no index').toBe(1)
    clean('the search index on demand')
  })

  test('a label filter before the menu was opened: one index request, the server\'s rows while it is held, the filter\'s after it', async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize(SIZE)
    const view = await testview()
    const asked = mountReads(page)
    let release = () => {}
    const held = new Promise<void>((r) => (release = r))
    await page.route(searchIndexFile, async (route) => {
      await held
      await route.continue()
    })
    await page.goto(view.report())
    await expect(treeRows(page).first()).toBeVisible()
    const input = page.locator('.rp-torfilter [data-testid="filter-input"]')
    await input.fill('suite:Cart')
    await input.press('Enter')
    await expect.poll(() => asked.index.length, { message: 'the filter asks the index' }).toBe(1)
    const inCart = ['shows the cart', 'keeps the order history'].map(view.of)
    /** the mounted flat rows that are no Cart result, and how many are mounted */
    const rows = () =>
      page.locator('.rp-flat .trow').evaluateAll((els, ids) => {
        const keys = els.map((el) => (el as HTMLElement).dataset.treeKey!.replace(/^r:/, ''))
        return { mounted: keys.length, others: keys.filter((k) => !ids.includes(k)).length }
      }, inCart)
    await expect.poll(async () => (await rows()).mounted, { message: 'the server\'s rows, never an empty list' }).toBeGreaterThan(inCart.length)
    expect((await rows()).others, 'the server\'s rows are not narrowed yet').toBeGreaterThan(0)
    release()
    await expect.poll(async () => (await rows()).others, { message: 'the filter\'s rows after the index' }).toBe(0)
    expect((await rows()).mounted).toBe(inCart.length)
    expect(asked.index.length, 'one index request').toBe(1)
    clean('a label filter')
  })

  test('the tag menu says it is loading, then that it could not load, with Retry', async ({ page }) => {
    await page.setViewportSize(SIZE)
    let release: (how: 'continue' | 'abort') => void = () => {}
    let held = new Promise<'continue' | 'abort'>((r) => (release = r))
    await page.route(searchIndexFile, async (route) => {
      if ((await held) === 'abort') return route.abort()
      await route.continue()
    })
    await page.goto(reportOf(world.run))
    await expect(treeRows(page).first()).toBeVisible()
    await page.getByTestId('report-tags-btn').click()
    const menu = page.locator('.rp-pop-tags')
    await expect(menu).toContainText('Loading tags')
    await expect(menu).not.toContainText('no tags')
    // a menu holds menu items: its loading and failed lines too
    const menuFaults = async () => {
      let faults: string[] = []
      // a popover still being placed is hidden, and axe reads nothing of it
      const readMenus = async () => {
        const read = await new AxeBuilder({ page }).include('[role="menu"][aria-label="Tags"]').withRules(['aria-required-children']).analyze()
        faults = read.violations.map((v) => v.id)
        return read.passes.length + read.violations.length
      }
      await expect.poll(readMenus, { message: 'axe reads the open menu' }).toBeGreaterThan(0)
      return faults
    }
    expect(await menuFaults(), 'while the tags load').toEqual([])
    release('abort')
    await expect(menu).toContainText('The tags did not load')
    await expect(menu).not.toContainText('no tags')
    expect(await menuFaults(), 'when they did not').toEqual([])
    held = new Promise((r) => (release = r))
    release('continue')
    await menu.getByRole('menuitem', { name: 'Retry' }).click()
    await expect(page.locator('.rp-pop-tag').first()).toBeVisible()
  })
})

test.describe('a phone head holds its height', () => {
  /** every place the tabs take, frame by frame, and the layout shift */
  async function watchHead(page: Page, strip: string, under = '') {
    await page.addInitScript(([strip, under]) => {
      const w = window as unknown as { tabTops: number[]; underTops: number[]; cls: number }
      w.tabTops = []
      w.underTops = []
      w.cls = 0
      new PerformanceObserver((l) => {
        for (const e of l.getEntries() as unknown as Array<{ value: number; hadRecentInput: boolean }>) if (!e.hadRecentInput) w.cls += e.value
      }).observe({ type: 'layout-shift', buffered: true })
      const tick = () => {
        const el = document.querySelector(strip)
        if (el && el.getClientRects().length) {
          const top = Math.round(el.getBoundingClientRect().top)
          if (w.tabTops.at(-1) !== top) w.tabTops.push(top)
        }
        // every place it is SEEN at, on the page's own frames
        const below = under ? document.querySelector(under) : null
        if (below && below.getClientRects().length && getComputedStyle(below).visibility === 'visible') {
          const top = Math.round(below.getBoundingClientRect().top)
          if (w.underTops.at(-1) !== top) w.underTops.push(top)
        }
        requestAnimationFrame(tick)
      }
      requestAnimationFrame(tick)
    }, [strip, under] as const)
    return () => page.evaluate(() => window as unknown as { tabTops: number[]; cls: number }).then(() =>
      page.evaluate(() => {
        const w = window as unknown as { tabTops: number[]; underTops: number[]; cls: number }
        return { tops: w.tabTops, under: w.underTops, cls: w.cls }
      }),
    )
  }

  /** the run's facts arrive after the tabs: its read is held until they stand */
  for (const [what, ref] of [
    ['a short title', 'perf-rows#1'],
    ['a title that takes its own line', 'journey-v3#1'],
  ] as const) {
    test(`the report at 390, ${what}: the tabs do not move`, async ({ browser }) => {
      const context = await browser.newContext({ baseURL: BASE, ...PHONE })
      try {
        const page = await context.newPage()
        const failures = collectFetchFailures(page)
        const quiet = quietNetwork(page)
        const run = ref === 'perf-rows#1' ? world.run : (await demoResult(ref)).run
        const project = ref === 'perf-rows#1' ? HOME : DEMO
        const read = await watchHead(page, '.rp-pane-head')
        let release = () => {}
        const held = new Promise<void>((r) => (release = r))
        await page.route(`**/api/v1/projects/*/testruns/${run}`, async (route) => {
          await held
          await route.continue()
        })
        await page.goto(`${project}/testruns/${run}/report`)
        await expect(page.locator('.rp-pane-head')).toBeVisible()
        await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))))
        release()
        await expect(page.getByTestId('run-time-fact')).toBeVisible()
        await quiet()
        const seen = await read()
        console.log(`perf · ${ref} report head at 390: the tabs stood at ${seen.tops.join(', ')}; layout shift ${seen.cls.toFixed(3)}`)
        expect(seen.tops, 'the tabs do not move').toHaveLength(1)
        expect(seen.cls, 'layout shift').toBeLessThan(0.1)
        expect(failures).toEqual([])
      } finally {
        await context.close()
      }
    })
  }

  /** below the wide tier, under a long title, ref and milestone name. A
   *  failing run's list is held until the run has answered and the pane is
   *  seen, so its landing is a moment of its own. The timed-out run wears the
   *  widest facts a phone meets: an old start, a long duration, a build and a
   *  commit */
  for (const [what, width, count, failed, timedOut] of [
    ['a passing run', 820, 3, 0, false],
    ['a failing run', 820, 8, 5, false],
    ['a failing run', 641, 8, 5, false],
    ['a failing run', 390, 8, 5, false],
    ['a timed-out run', 390, 8, 5, true],
  ] as const) {
    test(`the report at ${width}, ${what} under a long title, ref and milestone: nothing moves`, async ({ browser }) => {
      const title = 'Nightly regression suite on the payments service with the new settlement adapter and the retry semantics change'
      const about = '-nightly/payments-service/settlement-adapter/retry-semantics/linux-amd64/postgres-16/shard-07-of-12/attempt-3'
      const milestone = `Payments settlement adapter hardening and retry semantics release train ${Date.now()}`
      const own = await ownRun(count, failed, title, about)
      const context = await browser.newContext({ baseURL: BASE, ...(width === 390 ? PHONE : { viewport: { width, height: 900 } }) })
      try {
        await own.milestone(milestone)
        if (timedOut) await own.finish('timeout')
        const page = await context.newPage()
        const failures = collectFetchFailures(page)
        const quiet = quietNetwork(page)
        const read = await watchHead(page, '.rp-pane-head', '.rp-controls')
        let release = () => {}
        const held = new Promise<void>((r) => (release = r))
        await page.route(`**/api/v1/projects/*/testruns/${own.id}`, async (route) => {
          await held
          if (!timedOut) return route.continue()
          const response = await route.fetch()
          const body = await response.json()
          const startedAt = Date.now() - 340 * 86_400_000
          Object.assign(body.data, {
            startedAt,
            endedAt: startedAt + 45_296_000,
            properties: { ...body.data.properties, 'build.order': '4815162' },
            links: [{ name: 'commit', value: '0123456789abcdef', url: 'https://git.example.org/c/0123456' }],
          })
          await route.fulfill({ response, json: body })
        })
        let land = () => {}
        const listed = new Promise<void>((r) => (land = r))
        await page.route(
          (url) => url.pathname.endsWith(`/testruns/${own.id}/results`) && (url.searchParams.get('filter') ?? '').includes('status=in='),
          async (route) => {
            await listed
            await route.continue()
          },
        )
        const frames = () => page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))))
        await page.goto(reportOf(own.id))
        await expect(page.locator('.rp-pane-head')).toBeVisible()
        await frames()
        const head = async () => Math.round((await page.locator('.rp-head').boundingBox())!.height)
        const before = await head()
        release()
        await expect(page.locator('.rp-panehead .tor-pane-header-title')).toHaveText(title)
        await expect(page.getByTestId('run-time-fact')).toBeAttached()
        await expect(page.locator('.rp-controls')).toBeVisible()
        const card = page.getByTestId('run-attention')
        const height = async () => (failed ? Math.round((await card.boundingBox())!.height) : 0)
        if (failed) {
          await expect(card).toBeVisible()
          await expect(card.getByTestId('run-attention-row'), 'the list is not in yet').toHaveCount(0)
        } else await expect(card, 'no failure, no card and no hole').toHaveCount(0)
        await frames()
        const room = await height()
        land()
        if (failed) await expect(card.getByTestId('run-attention-row')).toHaveCount(3)
        await quiet()
        expect(await height(), 'the card arrived in its own room').toBe(room)
        const seen = await read()
        const after = await head()
        // the fixed facts stand whole; the long ones are cut, each with its
        // full text in its own title
        const rows = await page.evaluate(() => {
          const line = document.querySelector('p.rp-meta')!.getBoundingClientRect()
          const status = document.querySelector<HTMLElement>('.rp-sub')!
          const cut = (e: Element) => e.scrollWidth > e.clientWidth
          const fixed = [...document.querySelectorAll('p.rp-meta .tor-meta-item')].filter((e) => /^(started|finished|ran) /.test(e.textContent!.trim()))
          return {
            status: Math.round(status.getBoundingClientRect().height),
            past: status.scrollWidth - status.clientWidth,
            fixed: fixed.length,
            fixedCut: fixed.filter((e) => cut(e) || e.getBoundingClientRect().right > line.right + 0.5).map((e) => e.textContent!.trim()),
            refCut: cut(document.querySelector('p.rp-meta .rp-xref')!),
            nameCut: cut(status.querySelector('.mst-name')!),
          }
        })
        expect(rows, 'time and duration whole, the ref and the milestone cut').toEqual({ status: 22, past: 0, fixed: 2, fixedCut: [], refCut: true, nameCut: true })
        await expect(page.locator('.rp-xref')).toHaveAttribute('title', new RegExp(`${about}$`))
        await expect(page.locator('.rp-sub .mst-trigger')).toHaveAttribute('title', new RegExp(milestone))
        if (timedOut) await expect(page.locator('.rp-finished')).toHaveAttribute('title', 'finished by timeout')
        console.log(`perf · report head at ${width}, ${what}: ${before} to ${after} px; the tabs stood at ${seen.tops.join(', ')}; the filter at ${seen.under.join(', ')}; card ${room} px; layout shift ${seen.cls.toFixed(3)}`)
        expect(after, 'the head does not grow').toBe(before)
        expect(seen.tops, 'the tabs do not move').toHaveLength(1)
        expect(seen.under, 'from its first seen frame the content under the card stands').toHaveLength(1)
        expect(seen.cls, 'layout shift').toBeLessThan(0.1)
        expect(failures).toEqual([])
      } finally {
        await context.close()
        await own.remove()
      }
    })
  }

  test('the test case at 390: the tabs do not move', async ({ browser }) => {
    const context = await browser.newContext({ baseURL: BASE, ...PHONE })
    try {
      const page = await context.newPage()
      const failures = collectFetchFailures(page)
      const quiet = quietNetwork(page)
      const read = await watchHead(page, '.tor-detail-header-tabs')
      await page.goto(`${HOME}/testcases/${world.caseId}`)
      await expect(page.getByTestId('case-head')).toBeVisible()
      await quiet()
      const seen = await read()
      console.log(`perf · test case head at 390: the tabs stood at ${seen.tops.join(', ')}; layout shift ${seen.cls.toFixed(3)}`)
      expect(seen.tops, 'the tabs do not move').toHaveLength(1)
      expect(seen.cls, 'layout shift').toBeLessThan(0.1)
      expect(failures).toEqual([])
    } finally {
      await context.close()
    }
  })
})
