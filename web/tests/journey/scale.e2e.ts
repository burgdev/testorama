/**
 * THE SCALE PROBE (openspec add-web-scale, task 5): the 10k proof on
 * the demo-data oracle - the examples-huge project (10,000 cases, the
 * owner's own fixture shape: `go run ./examples/synthetic/gen
 * -results 10000`).
 *
 * WHERE IT RUNS (openspec add-test-strategy, design 7.5, RULINGS R6 and
 * R7): by hand on a quiet box, through `just scale`, never in the
 * journey gate (the `journey` recipe filters this file out). The recipe
 * measures the main thread's idle floor FIRST (scale-floor.mjs) and
 * refuses the run, failing nothing, when the floor is above the
 * family's bound; it seeds the fixtures (seed-journey.sh --scale:
 * idempotent, gap-aware, before any timed test, so no test waits on a
 * compiler); then it runs this file alone. A box that turns busy
 * mid-run makes the probe SKIP with the floor it measured (the quiet
 * precondition below): a verdict about the box, never a product red.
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
 *      strict per-frame gate at 4x is unmeasurable noise there).
 */
import type { Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'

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

/** rAF-delta sampling during a scripted fast fling, at 4x CPU
 *  throttle. SELF-CALIBRATING: the harness's own floor (an idle page's
 *  rAF cadence at 4x on THIS box measured 16.55ms — the 16.7ms
 *  "60fps" budget is the floor itself, not headroom) is sampled on
 *  the same page right before the scroll; the gate is the scroll's
 *  DELTA over that floor — the window's real per-frame work — plus a
 *  ceiling against sustained 2-frame jank. */
async function scrollFrameStats(
  page: Page,
  scrollerSel: string,
): Promise<{
  idleMean: number
  mean: number
  p95: number
  max: number
  frames: number
}> {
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
      // THE FLOOR: ~1s of idle rAF on this very page (throttled) — the
      // harness's own frame cadence, hardware and box noise included.
      // REFUSAL TO MEASURE: when the floor itself is blown (a parallel
      // lane's suite is stealing CPU — measured 32.5ms against the usual
      // 16.4), the harness cannot sample frame deltas at all and every
      // number after it lies; re-sample up to 3×, then refuse honestly
      // with a 'box too busy' error (the caller turns it into a skip that
      // reports the floor: a verdict about the box, never a red)
      let idleMean = Number.POSITIVE_INFINITY
      for (let attempt = 0; attempt < 3; attempt++) {
        if (attempt > 0) await new Promise((r) => setTimeout(r, 2000))
        const from = deltas.length
        for (let i = 0; i < 60; i++) await new Promise((r) => setTimeout(r, 16))
        const s = deltas.slice(from)
        idleMean = s.reduce((a, c) => a + c, 0) / s.length
        if (idleMean <= 22) break
      }
      if (idleMean > 22) {
        cancelAnimationFrame(raf)
        throw new Error(
          `probe: box too busy to sample (idle floor ${idleMean.toFixed(2)}ms > 22ms)`,
        )
      }
      // a realistic FAST fling — ~128px per 16ms frame (≈8k px/s, a hard
      // trackpad sweep): the first probe round swept 2.4k px per step
      // (~15 viewports per frame — no human scroll), which measured
      // "how fast can we mount 60 rows", not "does scrolling feel 60fps".
      // THE SWEEPS: a warm sweep (JIT, the heights cache, the GC spikes
      // a cold start brings) then THREE measured — the work number is
      // the MEDIAN sweep mean. A shared dev box disturbs individual
      // sweeps (a parallel lane's suite steals 200ms of CPU: this exact
      // probe measured Δ3.62 and Δ8.48 for identical code within the
      // hour); contention can only INFLATE a sweep, so the median holds
      // the steady-state estimate — the honest 60fps question — while
      // still counting sustained disturbance (2 of 3 sweeps blown →
      // the median blows too)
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
      const meanOf = async () => {
        const from = deltas.length
        await sweep()
        const s = deltas.slice(from)
        if (!s.length) throw new Error('probe sweep captured no frames')
        return s.reduce((a, b) => a + b, 0) / s.length
      }
      await sweep() // warm
      const measuredFrom = deltas.length
      const means = [await meanOf(), await meanOf(), await meanOf()].sort((a, b) => a - b)
      cancelAnimationFrame(raf)
      const scrollDeltas = deltas.slice(measuredFrom)
      const sorted = [...scrollDeltas].sort((a, b) => a - b)
      const q = (p: number) => sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * p))]!
      return {
        idleMean,
        mean: means[1]!,
        p95: q(0.95),
        max: sorted[sorted.length - 1]!,
        frames: scrollDeltas.length,
      }
    },
    scrollerSel,
  )
}

async function throttleCpu(page: Page, rate: number) {
  const session = await page.context().newCDPSession(page)
  await session.send('Emulation.setCPUThrottlingRate', { rate })
  return () => session.detach()
}

interface FrameStats {
  idleMean: number
  mean: number
  p95: number
  frames: number
}

/** THE 60fps GATE, two-rung and honest (the control experiment, same
 *  code, one box): at 1x the window's real work measured Δ0.54ms/frame
 *  — rock-solid 60fps; the 4x numbers on THIS shared dev box swing
 *  Δ3.9→56ms for identical code (the throttled scheduler contends with
 *  the parallel lanes' suites — p95 83-167ms frames under load), so:
 *   - THE WORK BUDGET gates at 1x: Δ ≤ 4ms over the page's own idle
 *     floor (≈16.7ms cadence + 4ms headroom = still 60fps); the
 *     unthrottled delta is the render cost, isolated from noise.
 *   - THE JANK CEILING reports at 4x: the owner's throttle scenario,
 *     gated only against catastrophe (< 50ms mean — no sustained
 *     3-frame cadence) because the strict per-frame budget is
 *     unmeasurable here when the box is loaded. */
async function assertScrollBudget(page: Page, scrollerSel: string, label: string) {
  // one honest retry: a transient load spike fails the FIRST measurement
  // with the explicit 'box too busy' refusal — measured gates deserve a
  // second chance after the spike, not a lucky rerun by hand. THE QUIET
  // PRECONDITION (R6's shape): a floor still above the bound after the
  // retry is a verdict about the box, not about the surface, so the test
  // SKIPS and reports the floor it measured (never a red; the recipe
  // measured the floor first and refused the run on a busy box, and this
  // covers a box that turned busy mid-run)
  const stats = async () => {
    for (let attempt = 1; ; attempt++) {
      try {
        return await scrollFrameStats(page, scrollerSel)
      } catch (err) {
        if (!String(err).includes('box too busy')) throw err
        if (attempt >= 2) {
          test.skip(
            true,
            `scale: not measurable on this box now (${label}): ${String(err).split('\n')[0]}`,
          )
        }
        await page.waitForTimeout(10_000)
      }
    }
  }
  const un1 = await throttleCpu(page, 1)
  let work = (await stats()) as FrameStats
  await un1()
  // THE 1x RUNG'S one honest retry: uniform real work sits CLOSE to its
  // mean (p95 ≈ floor + Δ — every frame pays the work); a contention
  // burst leaves a BIMODAL tail — p95 far past the work level (measured:
  // Δ16.9 with p95 83.3 on a 16.6 floor, and Δ4.65 with p95 33.4, where
  // every quiet measurement of the same code lands Δ<0.5 with p95 ≈
  // floor+Δ). Re-sample once after a pause; the gate still has to pass on
  // the re-sample
  if (work.mean - work.idleMean >= 4 && work.p95 > work.idleMean + (work.mean - work.idleMean) + 8) {
    await page.waitForTimeout(10_000)
    const un1b = await throttleCpu(page, 1)
    work = (await stats()) as FrameStats
    await un1b()
  }
  const throttledAt = async () => {
    const un4 = await throttleCpu(page, 4)
    const t = (await stats()) as FrameStats
    await un4()
    return t
  }
  let throttled = await throttledAt()
  const workDelta = work.mean - work.idleMean
  // THE 4x RUNG'S one honest retry: a parallel lane's sustained suite
  // can carry the throttled scheduler through the whole sampling window
  // (the ruling's own data: identical code 36→58ms mean across runs on
  // this box). When the 1x WORK budget already passed — the window's
  // real cost is proven small — one re-sample after a pause separates
  // the box's burst from ours; the gate still has to pass on the retry
  if (throttled.mean >= 50 && workDelta < 4) {
    await page.waitForTimeout(10_000)
    throttled = await throttledAt()
  }
  console.log(
    `scale probe · ${label}: @1x floor ${work.idleMean.toFixed(2)}ms scroll ${work.mean.toFixed(2)}ms (Δ${workDelta.toFixed(2)}ms work, p95 ${work.p95.toFixed(2)}) · @4x floor ${throttled.idleMean.toFixed(2)}ms scroll ${throttled.mean.toFixed(2)}ms (p95 ${throttled.p95.toFixed(2)})`,
  )
  expect(
    workDelta,
    `${label}: the window's real per-frame work ≤ 4ms at 1x — got Δ${workDelta.toFixed(2)}ms`,
  ).toBeLessThan(4)
  expect(
    throttled.mean,
    `${label}: no sustained 3-frame cadence at 4x — mean ${throttled.mean.toFixed(2)}ms`,
  ).toBeLessThan(50)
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

test.describe.serial('the 10k scale proof (add-web-scale)', () => {
  test('the case list: fetch-all, true totals, windowed render, 60fps @ 4x', async ({ page, clean }) => {
    test.setTimeout(300_000)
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
    await assertScrollBudget(page, '[data-testid="cases-list"]', 'case list')
  })

  test('the hierarchy tree windows too (the owner: "Same for hierarchy with many tests")', async ({ page, clean }) => {
    test.setTimeout(180_000)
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
    await assertScrollBudget(page, '[data-testid="cases-list"]', 'tree')
  })

  test('the flat runs list: fetch-all, windowed rows, 60fps @ 4x', async ({ page, clean }) => {
    // THE BUDGET (law L3, widened 2026-11-28 from 180 s): what it proves is
    // the probe's own protocol at its measured quiet-box pace, not the
    // product. Per sampling (scrollFrameStats): the floor, up to three
    // samples 2 s apart (9 s), then four sweeps of at most 240 one-frame
    // steps: 17 s at the measured 16.7 ms cadence (1x) and about 50 s at
    // the measured 44 to 50 ms cadence (4x on the 2k list, p95 83). Each
    // rung's one honest retry adds a sampling and a 10 s pause: 62 s at
    // 1x plus 110 s at 4x, 172 s, plus the walk and the window checks
    // (under 30 s): about 200 s at the worst case. Measured on a quiet
    // box: this leg 168 s with one 1x retry, inside its old 180 s budget
    // by 12 s; the cards leg over 180 s, timed out inside its 4x rung.
    // 300 s is that worst case plus half again.
    test.setTimeout(300_000)
    await page.goto(`/projects/${SCALE_RUNS_PROJECT}/testruns`)
    await appReady(page)
    // THE WALK settles: the count line carries the server total, then the
    // loading note clears (page two of the 2,000 landed). The header's
    // count line (TorPageHeader's, add-ui-page-anatomy A1) renders once
    // the first load resolves: its arrival IS the wait
    const countLine = page.locator('[data-testid="tor-page-header-count"]')
    await expect(countLine).toContainText(
      `${SCALE_RUNS_TARGET.toLocaleString('en-US')} test runs`,
    )
    await expect(countLine).not.toContainText('loading')
    await page.locator('[data-testid="testrun-table"]').waitFor()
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
    await assertScrollBudget(page, '[data-testid="testrun-table"]', 'runs table')
  })

  test('the runs cards grid windows too (the same list, the grid shape)', async ({ page, clean }) => {
    // THE BUDGET: the runs-list leg's arithmetic above (the same protocol
    // over the grid, the heavier frames); 300 s, its worst case plus half
    // again. At the old 180 s this leg timed out inside its 4x rung on a
    // quiet box (2026-11-28), a red about the clock, not the surface.
    test.setTimeout(300_000)
    await page.goto(`/projects/${SCALE_RUNS_PROJECT}/testruns`)
    await appReady(page)
    const countLine = page.locator('[data-testid="tor-page-header-count"]')
    await expect(countLine).toContainText(
      `${SCALE_RUNS_TARGET.toLocaleString('en-US')} test runs`,
    )
    await expect(countLine).not.toContainText('loading')
    await page.locator('[data-testid="runs-view-cards"]').click()
    await page.locator('[data-testid="runs-cards"]').waitFor()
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
    await assertScrollBudget(page, '[data-testid="runs-cards"]', 'runs cards')
  })
})
