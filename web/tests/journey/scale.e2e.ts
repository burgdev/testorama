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
 */
import type { Browser, Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { settle, timedCell, type CellReport } from './timedCell'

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
