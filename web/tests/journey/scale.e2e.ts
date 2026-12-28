/**
 * THE SCALE PROBE (openspec add-web-scale, task 5): the 10k proof on
 * the demo-data oracle - the examples-huge project (10,000 cases, the
 * owner's own fixture shape: `go run ./examples/synthetic/gen
 * -results 10000`).
 *
 * WHERE IT RUNS (openspec add-test-strategy, design 7.5, RULINGS R6 and
 * R7; openspec improve-web-performance, ruling R13): by hand, through
 * `just scale`, never in the journey gate (the `journey` recipe filters
 * this file out). The recipe times the reference workload FIRST
 * (reference-cli.ts) and stops, failing nothing, on a box that reads
 * slower than the factor; it seeds the fixtures (seed-journey.sh --scale:
 * idempotent, gap-aware, before any timed test, so no test waits on a
 * compiler); then it runs this file alone. Every scroll below is a timed
 * cell (timedCell.ts): the reference before and after each visit, "not
 * measured" for a busy box, a red judged twice. `just scale quiet-box` is
 * the strict form a release owes: a cell not measured fails it too.
 *
 * What the owner asked (2026-11-22, verbatim): "Load on scroll. Show
 * actual numbers in the status, like on testrun. Is it not possible to
 * load it virtual, maybe even all?" — and the confirmation that the
 * fully-expanded hierarchy tree holds 10k, so the flat lists' 200-item
 * paging was conservatism.
 *
 * The gates this spec proves, on the flat lists (and the runs cards
 * grid — the opus fix round widened the fixture: a SECOND project
 * seeded with 2,000 small series runs, because the old runs leg rode
 * examples-huge's single run and could not fail):
 *   1. FETCH-ALL: the walk loads everything — every row reachable by
 *      scroll, the counts row sums to the match set (true server totals),
 *      and NO load-more button exists anywhere.
 *   2. THE WINDOW: the mounted DOM stays O(viewport) — [data-case-row]
 *      count ≪ 10,000 (the tree view's full-DOM stays allowed: the
 *      owner's confirmed envelope) — AND the window TRACKS the
 *      scrollbar: the rows under the viewport are the rows mounted
 *      (the ancestor-scroller offset bug parked the window past the
 *      screen while the checks stayed green).
 *   3. 60fps SCROLL AT 4x CPU THROTTLE: rAF-delta sampling during a
 *      scripted scroll through the whole list — the two-rung gate of
 *      the perf ruling (the Δ≤4ms real-work budget at 1x + the <50ms
 *      mean jank ceiling at 4x; see the proposal's RULINGS — the
 *      shared dev box's throttled floor IS the 16.7ms budget, so the
 *      strict per-frame gate at 4x is unmeasurable noise there). On a
 *      quiet box's time: the reference's ratio raises both limits.
 *
 * THE REPORT OF THE 10,000 RESULT RUN (openspec improve-web-performance,
 * P19's share of the windowed tree): an input answered within 200 ms on a
 * 4 times slower processor, and fewer than five frames dropped in two
 * seconds of scroll at 128 px a frame, of the tree and of the flat list.
 * The mounted rows are counted beside the clock: those fail on any box.
 *
 * THE LARGEST PAINT OF EVERY MEASURED VIEW (P19; ruling R11), on a first
 * visit with an empty cache: within 2.5 s on the desktop profile and on the
 * phone profile. A view that was over when this landed stands named with its
 * number and may not pass it by a tenth. A slow phone's numbers are printed
 * and gate nothing.
 */
import type { Browser, Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { settle, timedCell, type CellReport } from './timedCell'
import { VIEWS, seedWorld, type World } from './perfViews'

// no trace here: a recorded trace would time every reference under the
// recording, and the record (reference-cli.ts) is taken without one
test.use({ trace: 'off' })

const SCALE_PROJECT = 'examples-huge'
const SCALE_TARGET = 10_000
/** THE RUNS FIXTURE (the opus fix round): a SECOND project seeded with
 *  many small series runs — the old runs leg rode examples-huge's single
 *  10k-result run, so the runs list held ONE row, the <150-mounted
 *  check could not fail and the frames measured an unwindowed-length
 *  list (exactly how the ancestor-scroller offset bug, the rebind gap
 *  and the cards drift got past a green gate). 2,000 runs is two walk
 *  pages and ~70k px of table — a list that MUST window. */
const SCALE_RUNS_PROJECT = 'examples-huge-runs'
const SCALE_RUNS_TARGET = 2000

/** the walk's end state, gated on the REAL signal: the container's
 *  data-loaded reaches the match set's total. The walk note alone
 *  cannot tell "every page landed" from "the walk died mid-flight"
 *  (a dropped page under load also clears the note — measured: a
 *  3,000-of-10,000 walk once passed the note-only wait). */
async function awaitWalkDone(page: Page) {
  await page
    .locator(`[data-testid="cases-list"][data-loaded="${SCALE_TARGET}"]`)
    .waitFor({ timeout: 240_000 })
  // the count line is the pane head's (TorPaneHeader's count, the
  // two-word copy law: add-ui-page-anatomy task 3.A2)
  await expect(page.locator('[data-testid="cases-head"] [data-testid="tor-pane-header-count"]')).toContainText(
    `${SCALE_TARGET.toLocaleString('en-US')} test cases`,
  )
}

/** rAF-delta sampling during a scripted fast fling. The idle frames of the
 *  same page, right before the scroll, are the ZERO of the scroll's delta:
 *  never a verdict about the box, which is the reference's (timedCell). The
 *  zero is their MEDIAN, taken after the page had two seconds to settle: a
 *  page still busy with its walk read 20 to 40 ms as a mean, and a zero that
 *  high would hide any scroll's work. */
async function scrollFrames(page: Page, scrollerSel: string): Promise<{ idle: number; mean: number; p95: number }> {
  return page.evaluate(
    async (sel: string) => {
      const el = document.querySelector(sel) as HTMLElement | null
      if (!el) throw new Error(`scroller ${sel} not found`)
      // the pane-scroll law: the runs table rides main#main — walk up
      const sp: HTMLElement =
        el.scrollHeight > el.clientHeight + 1
          ? el
          : (el.closest('main') as HTMLElement) ?? el
      const deltas: number[] = []
      let last = performance.now()
      const tick = (t: number) => {
        deltas.push(t - last)
        last = t
        raf = requestAnimationFrame(tick)
      }
      let raf = requestAnimationFrame(tick)
      const mean = (s: number[]) => s.reduce((a, c) => a + c, 0) / s.length
      // the walk's tail settles, then ~1s of idle frames on this very page
      await new Promise((r) => setTimeout(r, 2000))
      const settled = deltas.length
      for (let i = 0; i < 60; i++) await new Promise((r) => setTimeout(r, 16))
      const resting = deltas.slice(Math.max(1, settled)).sort((a, b) => a - b)
      const idle = resting[Math.floor(resting.length / 2)]!
      // a realistic FAST fling — ~128px per 16ms frame (≈8k px/s, a hard
      // trackpad sweep): the first probe round swept 2.4k px per step
      // (~15 viewports per frame — no human scroll), which measured
      // "how fast can we mount 60 rows", not "does scrolling feel 60fps".
      // A warm sweep (JIT, the heights cache, the GC spikes a cold start
      // brings) then ONE measured: the cell takes the median of three
      // visits, each a page of its own
      const sweep = async () => {
        const start = sp.scrollTop
        const end = Math.min(sp.scrollHeight - sp.clientHeight, start + 128 * 240)
        const dist = end - start
        const steps = Math.max(1, Math.round(dist / 128))
        for (let i = 1; i <= steps; i++) {
          sp.scrollTop = start + (dist * i) / steps
          await new Promise((r) => setTimeout(r, 16))
        }
        sp.scrollTop = 0
        await new Promise((r) => setTimeout(r, 200))
      }
      await sweep() // warm
      const from = deltas.length
      await sweep()
      cancelAnimationFrame(raf)
      const scrolled = deltas.slice(from)
      if (!scrolled.length) throw new Error('probe sweep captured no frames')
      const sorted = [...scrolled].sort((a, b) => a - b)
      return {
        idle,
        mean: mean(scrolled),
        p95: sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * 0.95))]!,
      }
    },
    scrollerSel,
  )
}

/** THE WALK settles: the count line carries the server total, then the
 *  loading note clears (page two of the 2,000 landed). The header's count
 *  line (TorPageHeader's, add-ui-page-anatomy A1) renders once the first
 *  load resolves: its arrival IS the wait */
async function openRuns(page: Page) {
  await page.goto(`/projects/${SCALE_RUNS_PROJECT}/testruns`)
  await appReady(page)
  const countLine = page.locator('[data-testid="tor-page-header-count"]')
  await expect(countLine).toContainText(`${SCALE_RUNS_TARGET.toLocaleString('en-US')} test runs`, { timeout: 120_000 })
  await expect(countLine).not.toContainText('loading', { timeout: 120_000 })
  await page.locator('[data-testid="testrun-table"]').waitFor()
}

async function openRunCards(page: Page) {
  await openRuns(page)
  await page.locator('[data-testid="runs-view-cards"]').click()
  await page.locator('[data-testid="runs-cards"]').waitFor()
}

const RUNGS = [
  { rate: 1, metric: 'work per frame, ms over idle', limit: 4 },
  { rate: 4, metric: 'mean frame, ms', limit: 50 },
] as const

/** THE 60fps GATE, two-rung, as two timed cells (the control experiment,
 *  same code, one box: at 1x the window's real work measured Δ0.54ms/frame
 *  — rock-solid 60fps; the 4x numbers on a shared dev box swing Δ3.9→56ms
 *  for identical code), so:
 *   - THE WORK BUDGET at 1x: Δ under 4ms over the page's own idle frames
 *     (≈16.7ms cadence + 4ms headroom = still 60fps); the unthrottled
 *     delta is the render cost, isolated from noise.
 *   - THE JANK CEILING at 4x: the owner's throttle scenario, gated only
 *     against catastrophe (under 50ms mean — no sustained 3-frame
 *     cadence).
 *  `open` brings a page of its own to the walked list, unthrottled; the
 *  slow-down is set for the scroll, the thing measured. */
async function scrollBudget(
  browser: Browser,
  label: string,
  open: (page: Page) => Promise<void>,
  scrollerSel: string,
): Promise<CellReport[]> {
  const reports: CellReport[] = []
  for (const rung of RUNGS) {
    reports.push(
      await timedCell(browser, {
        name: `${label} scroll at ${rung.rate}x`,
        rate: rung.rate,
        limits: { [rung.metric]: rung.limit },
        visit: async (page, slow) => {
          await open(page)
          await slow()
          const frames = await scrollFrames(page, scrollerSel)
          console.log(
            `scale probe · ${label} at ${rung.rate}x: idle ${frames.idle.toFixed(2)}ms scroll ${frames.mean.toFixed(2)}ms p95 ${frames.p95.toFixed(2)}ms`,
          )
          return { [rung.metric]: rung.rate === 1 ? frames.mean - frames.idle : frames.mean }
        },
      }),
    )
  }
  return reports
}

/** THE WINDOW-TRACKS-SCROLL PROOF (the opus fix round): the mounted
 *  window must be the rows UNDER THE VIEWPORT — the ancestor-scroller
 *  offset bug doubled the container-local scrollTop and parked the
 *  window past the screen (start 10000 at scrollTop row 5000: an EMPTY
 *  window under a truthful scrollbar). Scrolls to the middle, then
 *  asserts the surface's exposed window [data-vstart, data-vend]
 *  brackets the row the scrollbar says sits at the viewport top — row
 *  pitch measured from the mounted rows themselves, tolerance for the
 *  overscan reach and measured-height fuzz. */
async function assertWindowTracksScroll(page: Page, listSel: string, rowSel: string) {
  const m = await page.evaluate(
    async (args: { listSel: string; rowSel: string }) => {
      const el = document.querySelector(args.listSel) as HTMLElement | null
      if (!el) throw new Error(`window surface ${args.listSel} not found`)
      // the pane-scroll law: the surface itself when it scrolls, else
      // main#main (the runs table and the cards ride the pane)
      const sp: HTMLElement =
        el.scrollHeight > el.clientHeight + 1
          ? el
          : ((el.closest('main') as HTMLElement | null) ?? el)
      sp.scrollTop = Math.floor((sp.scrollHeight - sp.clientHeight) / 2)
      await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
      const elRect = el.getBoundingClientRect()
      const spRect = sp.getBoundingClientRect()
      // container-local scrollTop: scroll-corrected content offset (the
      // same scroll-INVARIANT the composable's fix uses — rects alone
      // lie once the pane has scrolled)
      const local = el === sp ? sp.scrollTop : spRect.top - elRect.top + sp.clientTop
      // measure the window's COVERAGE: the mounted rows must reach across
      // the scroller's viewport box (the 2× offset bug parked the window
      // past the screen — first row far below the fold — and the rebind
      // gap left it parked at the top; both fail coverage)
      const rows = [...el.querySelectorAll(args.rowSel)] as HTMLElement[]
      const first = rows[0]?.getBoundingClientRect()
      const last = rows[rows.length - 1]?.getBoundingClientRect()
      const tops = [...new Set(rows.map((r) => Math.round(r.getBoundingClientRect().top)))].sort(
        (a, b) => a - b,
      )
      return {
        local,
        viewportTop: spRect.top,
        viewportBottom: spRect.bottom,
        firstTop: first?.top ?? null,
        lastBottom: last?.bottom ?? null,
        vstart: Number(el.getAttribute('data-vstart')),
        vend: Number(el.getAttribute('data-vend')),
        mounted: rows.length,
        // average row PITCH from the mounted rows' distinct tops (cards
        // wrap: distinct tops are grid rows) — null when no rows (the
        // empty-window failure mode; the assertions below catch it)
        pitch: tops.length >= 2 ? (tops[tops.length - 1]! - tops[0]!) / (tops.length - 1) : null,
      }
    },
    { listSel, rowSel },
  )
  expect(
    Number.isFinite(m.vstart) && Number.isFinite(m.vend),
    `${listSel}: the surface exposes its window (data-vstart/-vend)`,
  ).toBe(true)
  expect(m.vend - m.vstart, `${listSel}: the window holds a viewport of rows`).toBeGreaterThan(10)
  expect(m.vend - m.vstart, `${listSel}: the window stays O(viewport)`).toBeLessThan(60)
  expect(m.mounted, `${listSel}: rows are actually mounted inside the window`).toBeGreaterThan(0)
  const pitch = m.pitch ?? 35
  // THE COVERAGE LAW: the mounted rows span the scroller's viewport —
  // the first row reaches the top edge (within one row + overscan) and
  // the last reaches the bottom edge. Pitch-true (no index math, no
  // estimate assumptions): whatever the offsets believe, the rows
  // under the fold ARE mounted — the exact property the doubled offset
  // broke (the window mounted rows past the screen instead)
  expect(
    m.firstTop,
    `${listSel}: the first mounted row reaches the viewport top (got first row top ${Math.round((m.firstTop ?? 0) - m.viewportTop)}px vs the fold; vstart ${m.vstart}, pitch ${pitch.toFixed(1)})`,
  ).toBeLessThanOrEqual(m.viewportTop + pitch * 2)
  expect(
    m.lastBottom,
    `${listSel}: the last mounted row reaches the viewport bottom`,
  ).toBeGreaterThanOrEqual(m.viewportBottom - pitch * 2)
  // and the window the surface EXPOSES agrees with the scroll position
  // (loose band: estimate-based offsets drift against the true pitch
  // until rows measure — coverage above is the exact law)
  const atTop = Math.floor(m.local / pitch)
  expect(Math.abs(m.vstart - atTop), `${listSel}: vstart is in the scrollbar's neighborhood`).toBeLessThan(
    Math.max(60, atTop * 0.15),
  )
}

// Not serial: a red or an unmeasured leg never keeps the others from being
// measured and named. The budget of a leg: its visits each walk the list
// again, up to ten a rung when a red is judged twice.
const LEG_MS = 30 * 60_000

test.describe('the 10k scale proof (add-web-scale)', () => {
  test('the case list: fetch-all, true totals, windowed render, 60fps @ 4x', async ({ page, browser, clean }) => {
    test.setTimeout(LEG_MS)
    await page.goto(`/projects/${SCALE_PROJECT}/testcases`)
    await appReady(page)
    await awaitWalkDone(page)
    await page.locator('[data-testid="cases-list"]').waitFor()
    clean('the 10k case list opened + walked')

    // TRUE TOTALS: the counts row sums to the whole match set
    const badge = async (tid: string) =>
      Number((await page.locator(`[data-testid="${tid}"]`).innerText()).replace(/[^\d]/g, ''))
    const failed = await badge('case-status-failed')
    const broken = await badge('case-status-broken')
    const passed = await badge('case-status-passed')
    const skipped = await badge('case-status-skipped')
    expect(failed + broken + passed + skipped, 'the status counts sum to the match set').toBe(
      SCALE_TARGET,
    )
    expect(await badge('case-status-total'), 'the Total badge is the server total').toBe(
      SCALE_TARGET,
    )

    // FETCH-ALL + NO BUTTON: the scrollbar reaches every row, no Load more
    await expect(page.locator('[data-testid="cases-load-more"]')).toHaveCount(0)
    const reach = await page.evaluate(() => {
      const el = document.querySelector('[data-testid="cases-list"]') as HTMLElement
      return el.scrollHeight - el.clientHeight
    })
    expect(reach, '10k rows make a real scrollbar (the full height is mounted)').toBeGreaterThan(
      SCALE_TARGET * 30,
    )

    // THE WINDOW: the mounted DOM is O(viewport), not O(data)
    const mounted = await page.locator('[data-case-row]').count()
    expect(mounted, 'the flat list mounts a window, not the world').toBeLessThan(150)

    // THE WINDOW TRACKS THE SCROLLBAR (self-scroller shape)
    await assertWindowTracksScroll(page, '[data-testid="cases-list"]', '[data-case-row]')

    // 60fps gate: the work budget at 1x + the jank ceiling at 4x
    settle(
      await scrollBudget(
        browser,
        'case list',
        async (visit) => {
          await visit.goto(`/projects/${SCALE_PROJECT}/testcases`)
          await appReady(visit)
          await awaitWalkDone(visit)
        },
        '[data-testid="cases-list"]',
      ),
    )
  })

  test('the hierarchy tree windows too (the owner: "Same for hierarchy with many tests")', async ({ page, browser, clean }) => {
    test.setTimeout(LEG_MS)
    await page.goto(`/projects/${SCALE_PROJECT}/testcases?view=tree`)
    await appReady(page)
    // the tree must EXIST before waiting for the walk note's detach —
    // on a fresh page the note doesn't exist yet and a detach wait
    // passes instantly (the same flaw the control probe exposed)
    await page.locator('[data-testid="cases-tree"]').waitFor({ timeout: 120_000 })
    await awaitWalkDone(page)
    clean('the 10k tree opened')

    // THE VIRTUALIZATION LAW (the owner's mid-flight ruling): a
    // fully-expanded 10k-row tree must not put 10k nodes in the DOM
    // (foldedGroups starts EMPTY = everything expanded)
    const treeStats = await page.evaluate(() => {
      const el = document.querySelector('[data-testid="cases-tree"]') as HTMLElement
      const scroll = el.closest('.lscroll') as HTMLElement
      return {
        mounted: el.querySelectorAll('li').length,
        scrollHeight: scroll.scrollHeight,
      }
    })
    expect(treeStats.mounted, 'the expanded tree mounts a window, not the world').toBeLessThan(150)
    expect(
      treeStats.scrollHeight,
      'the spacers keep the scrollbar honest over every flattened row',
    ).toBeGreaterThan(SCALE_TARGET * 30)

    // 60fps gate over the expanded tree (the scrollport is the pane's
    // .lscroll — the same container the flat leg uses)
    settle(
      await scrollBudget(
        browser,
        'tree',
        async (visit) => {
          await visit.goto(`/projects/${SCALE_PROJECT}/testcases?view=tree`)
          await appReady(visit)
          await visit.locator('[data-testid="cases-tree"]').waitFor({ timeout: 120_000 })
          await awaitWalkDone(visit)
        },
        '[data-testid="cases-list"]',
      ),
    )
  })

  test('the flat runs list: fetch-all, windowed rows, 60fps @ 4x', async ({ page, browser, clean }) => {
    test.setTimeout(LEG_MS)
    await openRuns(page)
    await expect(page.locator('.more-btn, [data-testid="cards-load-more"]')).toHaveCount(0)
    clean('the 2k-run list opened + walked')

    // THE WINDOW on the pane-scrolled table (THE shape the old leg never
    // exercised): mounted rows stay bounded — this check COULD NOT fail
    // against the single-run fixture, which is how the offset bug got
    // through (the opus fix round)
    const mounted = await page.locator('[data-testid="testrun-table"] tbody tr.row').count()
    expect(mounted, 'the flat table mounts a window, not the world').toBeLessThan(150)

    // THE WINDOW TRACKS THE SCROLLBAR through the ANCESTOR scroller —
    // the exact path the doubled offset broke (window past the screen)
    await assertWindowTracksScroll(
      page,
      '[data-testid="testrun-table"]',
      '[data-testid="testrun-table"] tbody tr.row',
    )

    // 60fps gate (the pane scroll rides main#main)
    settle(await scrollBudget(browser, 'runs table', openRuns, '[data-testid="testrun-table"]'))
  })

  test('the runs cards grid windows too (the same list, the grid shape)', async ({ page, browser, clean }) => {
    test.setTimeout(LEG_MS)
    await openRunCards(page)
    clean('the 2k-run cards view opened')

    // THE WINDOW: mounted cards stay bounded — the 12px-gap drift fix's
    // stage (a grid, row units, pitch = card height + gap)
    const mounted = await page.locator('[data-testid="runs-cards"] > li').count()
    expect(mounted, 'the card grid mounts a window of rows, not the world').toBeLessThan(150)

    // THE WINDOW TRACKS THE SCROLLBAR in grid rows (spacers must carry
    // the gap-inclusive pitch or the window desyncs from the scrollbar)
    await assertWindowTracksScroll(
      page,
      '[data-testid="runs-cards-window"]',
      '[data-testid="runs-cards"] > li',
    )

    // 60fps gate (the pane scroll rides main#main)
    settle(await scrollBudget(browser, 'runs cards', openRunCards, '[data-testid="runs-cards"]'))
  })
})

// ── the report of the 10,000 result run (improve-web-performance, P19) ──

/** the rows a windowed list of the report may mount at this size */
const REPORT_ROWS = 100

async function hugeReport(): Promise<string> {
  const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const res = await fetch(`${base}/api/v1/projects/${SCALE_PROJECT}/testruns?limit=1`)
  const run = ((await res.json()) as { data: { id: string }[] }).data[0]!.id
  return `/spaces/general/projects/${SCALE_PROJECT}/testruns/${run}/report`
}

/** the page's own watch on its interactions */
interface Watched {
  answers: number[]
  take: (entries: PerformanceEntry[]) => void
  watcher: PerformanceObserver
}

/** the report, arrived and at rest, its interactions watched */
async function openReport(page: Page) {
  await page.addInitScript(() => {
    const w = window as unknown as Watched
    w.answers = []
    w.take = (entries) => {
      for (const e of entries as (PerformanceEventTiming & { interactionId: number })[]) {
        if (e.interactionId > 0) w.answers.push(e.duration)
      }
    }
    w.watcher = new PerformanceObserver((list) => w.take(list.getEntries()))
    w.watcher.observe({ type: 'event', durationThreshold: 16, buffered: true } as PerformanceObserverInit)
  })
  await page.goto(await hugeReport())
  await page.locator('[data-testid="results-tree"] .trow').first().waitFor({ timeout: 120_000 })
  await page.waitForTimeout(3000)
}

const mountedRows = (page: Page) => page.locator('[data-testid="results-tree"] .trow').count()

/** a click, by the mouse itself, on the first match inside the viewport
 *  that is the topmost thing where it is clicked */
async function press(page: Page, selector: string) {
  const at = await page.evaluate((selector) => {
    for (const el of document.querySelectorAll(selector)) {
      const r = el.getBoundingClientRect()
      const [x, y] = [r.x + Math.min(120, r.width / 2), r.y + Math.min(12, r.height / 2)]
      if (r.width && r.top > 0 && r.top + 14 < innerHeight && el.contains(document.elementFromPoint(x, y))) return [x, y]
    }
    return null
  }, selector)
  if (!at) throw new Error(`nothing to press: ${selector}`)
  await page.mouse.click(at[0]!, at[1]!)
}

/** the longest answer of one interaction, in ms: its events' own time to
 *  the next paint (0: every one under the observer's 16 ms floor) */
async function answer(page: Page, act: () => Promise<void>): Promise<number> {
  await page.evaluate(() => {
    const w = window as unknown as Watched
    w.watcher.takeRecords()
    w.answers.length = 0
  })
  await act()
  await page.waitForTimeout(1500)
  return page.evaluate(async () => {
    // an entry is queued at the paint that answers it: two more frames, and
    // the records not yet delivered are taken by hand
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(r, 100))))
    const w = window as unknown as Watched
    w.take(w.watcher.takeRecords())
    return Math.max(0, ...w.answers)
  })
}

const INPUTS: Record<string, (page: Page) => Promise<void>> = {
  'open a test, ms': (page) => press(page, '[data-testid="results-tree"] .trow.leaf'),
  'next test, ms': (page) => press(page, '[data-testid="report-next"]'),
  'fold a group, ms': (page) => press(page, '[data-testid="results-tree"] .trow.branch[aria-expanded="true"]'),
  'open a group, ms': (page) => press(page, '[data-testid="results-tree"] .trow.branch[aria-expanded="false"]'),
  'type in the filter, ms': (page) => page.keyboard.type('l'),
  'commit the filter, ms': (page) => page.keyboard.press('Enter'),
  'clear the filter, ms': (page) => press(page, '[data-testid="quick-clear"], [data-testid="tor-filter-clear"]'),
  'the Failed quick filter, ms': (page) => press(page, '[data-testid="status-failed"]'),
  'open the report menu, ms': (page) => press(page, '[data-testid="report-menu"]'),
}

/** frames dropped in two seconds of scrolling the pane under `selector`,
 *  128 px a frame */
async function droppedFrames(page: Page, selector: string): Promise<number> {
  return page.evaluate(async (selector) => {
    let el = document.querySelector<HTMLElement>(selector)
    while (el && !(el.scrollHeight > el.clientHeight + 4 && /auto|scroll/.test(getComputedStyle(el).overflowY))) el = el.parentElement
    if (!el) throw new Error(`nothing scrolls ${selector}`)
    const pane = el
    pane.scrollTop = 0
    await new Promise((r) => setTimeout(r, 500))
    const deltas: number[] = []
    let last = 0
    const from = performance.now()
    await new Promise<void>((done) => {
      const tick = (t: number) => {
        if (last) deltas.push(t - last)
        last = t
        pane.scrollTop += 128
        if (performance.now() - from < 2000) requestAnimationFrame(tick)
        else done()
      }
      requestAnimationFrame(tick)
    })
    return deltas.reduce((sum, d) => sum + Math.max(0, Math.round(d / 16.67) - 1), 0)
  }, selector)
}

test.describe('the report of the 10k run (improve-web-performance)', () => {
  test('an input is answered within 200 ms at 4x', async ({ browser }) => {
    test.setTimeout(LEG_MS)
    settle([
      await timedCell(browser, {
        name: '10k report input at 4x',
        rate: 4,
        limits: Object.fromEntries(Object.keys(INPUTS).map((metric) => [metric, 200])),
        visit: async (page, slow) => {
          await openReport(page)
          expect.soft(await mountedRows(page), 'the tree mounts a window on arrival').toBeLessThan(REPORT_ROWS)
          await slow()
          const values: Record<string, number> = {}
          for (const [metric, act] of Object.entries(INPUTS)) {
            if (metric === 'type in the filter, ms') await press(page, '.rp-torfilter [data-testid="filter-input"]')
            values[metric] = await answer(page, () => act(page))
          }
          expect.soft(await mountedRows(page), 'and after the folds and the filters').toBeLessThan(REPORT_ROWS)
          return values
        },
      }),
    ])
  })

  test('the tree and the flat list scroll with fewer than five frames dropped', async ({ browser }) => {
    test.setTimeout(LEG_MS)
    const reports: CellReport[] = []
    for (const list of [
      { name: 'tree', rows: '[data-testid="results-tree"] .trow' },
      { name: 'flat list', rows: '.rp-flat .trow' },
    ]) {
      reports.push(
        await timedCell(browser, {
          name: `10k report ${list.name} scroll`,
          rate: 1,
          limits: { 'frames dropped in 2 s': 4 },
          visit: async (page) => {
            await openReport(page)
            if (list.name === 'flat list') {
              await page.getByTestId('tree-group-by').click()
              await page.getByTestId('tree-group-flat').click()
              await page.locator(list.rows).first().waitFor()
              await page.waitForTimeout(1500)
            }
            const dropped = await droppedFrames(page, list.rows)
            console.log(`scale probe · 10k report ${list.name}: ${dropped} frames dropped in 2 s`)
            expect.soft(await page.locator(list.rows).count(), `the ${list.name} mounts a window`).toBeLessThan(REPORT_ROWS)
            return { 'frames dropped in 2 s': dropped }
          },
        }),
      )
    }
    settle(reports)
  })
})

// ── the largest paint by profile (improve-web-performance, P19) ─────

/** the budget, ms, from the navigation to the largest paint */
const PAINT_MS = 2500

interface Profile {
  name: string
  viewport: { width: number; height: number }
  touch?: boolean
  /** how much slower the processor runs */
  rate: 4 | 6
  /** the line, when the profile has one: latency in ms, bytes a second */
  line?: { latency: number; down: number; up: number }
}
const DESKTOP: Profile = { name: 'desktop', viewport: { width: 1440, height: 900 }, rate: 4 }
const PHONE: Profile = {
  name: 'phone',
  viewport: { width: 390, height: 844 },
  touch: true,
  rate: 4,
  line: { latency: 165, down: 1_012_500, up: 168_750 },
}
const SLOW_PHONE: Profile = { ...PHONE, name: 'slow phone', rate: 6, line: { latency: 562.5, down: 180_000, up: 84_375 } }

/** THE NAMED VIEWS (R11): over the budget when this landed, by profile and
 *  view, with the measured largest paint in ms (the median of three rounds).
 *  Each may not pass its number by more than a tenth, and leaves the list when
 *  it is cured. Measured on a shared box (load 5 to 13) with no reference
 *  record: a quiet box reads lower, and its first run re-takes them */
const NAMED_PAINT: Record<string, number> = {
  'phone · Test runs': 3592,
  'phone · Test case': 3344,
  'phone · Settings': 2740,
  'phone · Test cases': 4452,
  'phone · Report with a test open': 5048,
  'phone · Defects': 5352,
  'phone · Report of the largest run': 5300,
}

interface Painted {
  name: string
  path: () => Promise<string>
  ready: string
  /** what the visit counts on its way, record or not */
  counts?: (page: Page) => Promise<void>
}

/** THE LARGEST RUN'S PAINT CANNOT RED FOR THE UNWINDOWED TREE BY ITS TIME:
 *  an arrival opens one path, each level capped at 200 rows, so it stands for
 *  a few dozen (59 on this run) and mounting them all costs no budget. Its
 *  count does: the tree mounts its window, fewer rows than it stands for */
async function mountsAWindow(page: Page) {
  const { mounted, stands } = await page.getByTestId('results-tree').evaluate((el) => {
    const style = getComputedStyle(el)
    const row = el.querySelector('.trow')!.getBoundingClientRect().height
    const height = el.getBoundingClientRect().height - parseFloat(style.paddingTop) - parseFloat(style.paddingBottom)
    return { mounted: el.querySelectorAll('.trow, .load-more-row').length, stands: Math.round(height / row) }
  })
  console.log(`scale probe · the largest run on arrival: ${mounted} rows mounted of ${stands}`)
  expect(stands, 'the arrival stands for more than a window').toBeGreaterThan(45)
  expect.soft(mounted, 'the tree mounts its window, not the rows it stands for').toBeLessThan(stands - 8)
}

let painted: World
const PAINTED: Painted[] = [
  ...VIEWS.map((v) => ({ name: v.name, path: async () => v.path(painted), ready: v.ready })),
  { name: 'Report of the largest run', path: hugeReport, ready: '[data-testid="results-tree"] .trow', counts: mountsAWindow },
]

/** the largest paint of one visit, ms: the last the page reported once its
 *  rows stood and it had been quiet for a second and a half */
async function largestPaint(page: Page, profile: Profile, view: Painted, slow: () => Promise<void>): Promise<number> {
  if (profile.line) {
    const session = await page.context().newCDPSession(page)
    await session.send('Network.enable')
    await session.send('Network.emulateNetworkConditions', {
      offline: false,
      latency: profile.line.latency,
      downloadThroughput: profile.line.down,
      uploadThroughput: profile.line.up,
    })
  }
  await slow()
  await page.addInitScript(() => {
    const w = window as unknown as { largest: number; largestAt: number }
    w.largest = 0
    w.largestAt = performance.now()
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) {
        w.largest = e.startTime
        w.largestAt = performance.now()
      }
    }).observe({ type: 'largest-contentful-paint', buffered: true })
  })
  await page.goto(await view.path(), { timeout: 120_000 })
  await page.locator(view.ready).first().waitFor({ timeout: 120_000 })
  // the quiet counts from the rows: an earlier paint already a second and a
  // half old would end the visit before the rows' own paint is reported
  await page.waitForTimeout(1500)
  await page.waitForFunction(
    () => {
      const w = window as unknown as { largest: number; largestAt: number }
      return w.largest > 0 && performance.now() - w.largestAt > 1500
    },
    undefined,
    { timeout: 120_000 },
  )
  const largest = await page.evaluate(() => (window as unknown as { largest: number }).largest)
  await view.counts?.(page)
  return largest
}

test.describe('the largest paint by profile (improve-web-performance)', () => {
  test.beforeAll(async () => {
    painted = await seedWorld(process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891')
  })

  for (const profile of [DESKTOP, PHONE]) {
    test(`on the ${profile.name} profile every view paints its largest within ${PAINT_MS / 1000} s`, async ({ browser }) => {
      test.setTimeout(LEG_MS)
      const reports: CellReport[] = []
      for (const view of PAINTED) {
        const named = NAMED_PAINT[`${profile.name} · ${view.name}`]
        const metric = named ? `largest paint, ms (named ${named})` : 'largest paint, ms'
        reports.push(
          await timedCell(browser, {
            name: `${profile.name} · ${view.name}`,
            rate: profile.rate,
            viewport: profile.viewport,
            touch: profile.touch,
            limits: { [metric]: named ? Math.round(named * 1.1) : PAINT_MS },
            visit: async (page, slow) => ({ [metric]: await largestPaint(page, profile, view, slow) }),
          }),
        )
      }
      settle(reports)
    })
  }

  test('on a slow phone the numbers are printed, and gate nothing', async ({ browser }) => {
    test.setTimeout(LEG_MS)
    for (const view of PAINTED) {
      const context = await browser.newContext({
        baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
        viewport: SLOW_PHONE.viewport,
        hasTouch: true,
        isMobile: true,
      })
      try {
        const page = await context.newPage()
        const slow = async () => {
          const session = await context.newCDPSession(page)
          await session.send('Emulation.setCPUThrottlingRate', { rate: SLOW_PHONE.rate })
        }
        const ms = await largestPaint(page, SLOW_PHONE, view, slow)
        console.log(`timed · slow phone · ${view.name}: largest paint ${Math.round(ms)} ms (a goal of ${PAINT_MS}, no gate)`)
      } finally {
        await context.close()
      }
    }
  })
})
