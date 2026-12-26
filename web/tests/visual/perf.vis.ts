/**
 * THE 60fps perf probe (add-design-system S2, task 2.16; DESIGN §6.5):
 * the styleguide's motion patterns — the entity-card open (the reveal
 * tier), the FLIP sort (`tor-move`, transform only) and the row expand
 * (the height snaps, the content fades + rises) — under 4x CPU
 * throttle.
 *
 * THE MECHANISM (a platform ruling, recorded): this Chromium build
 * ships with the CDP tracing backend DISABLED (Tracing.end returns
 * nothing; Playwright's own tracing collects zero timeline events —
 * probed before landing), so per-phase trace attribution is not
 * available. The Long Animation Frame API (LoAF, Chrome 123+) IS: it
 * reports every animation frame over 50ms WALL with its
 * `styleAndLayoutDuration` — at 4x throttle, 50ms wall is 12.5ms of
 * budget-time, so LoAF's threshold catches every frame that could
 * breach the 16.7ms law (a >16.7 budget frame reads ≥66.8ms wall).
 *
 * A TIMED CELL (openspec improve-web-performance, rulings R12 and R13):
 * the reference before and after each visit (../journey/reference.ts),
 * "not measured" on a box slower than the factor (a skip; a failure in the
 * quiet-box run, `just scale quiet-box`), three visits and their median, a
 * red judged twice.
 *
 * THE GATE: inside each interaction window (perfWindows.ts; the frames
 * outside one are nobody's), fail on
 *  - a LoAF with `duration / 4 > 16.7` (a frame over budget), or
 *  - a LoAF with `styleAndLayoutDuration / 4 > 16.7` (the §6.5
 *    attribution clause: style/layout cost over budget);
 *  - a rAF inter-frame delta over 66.8ms wall (the same 16.7 budget ms,
 *    wall held against wall); plus self-checks that the samplers
 *  actually ran (never a vacuous pass).
 */
import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import { BASE } from './helpers'
import { settle, timedCell } from '../journey/timedCell'
import { metricOf, readWindows, type Frame, type Interaction, type Loaf } from './perfWindows'

// no trace here: a recorded trace would time every reference under the
// recording, and the record (../journey/reference-cli.ts) is taken without one
test.use({ trace: 'off' })

/** the frame budget (ms) — 60fps, in BUDGET time (wall / throttle) */
const BUDGET_MS = 16.7
const THROTTLE = 4
const INTERACTIONS = ['card-open', 'flip-sort', 'row-expand']

/** NAMED: over the budget when the requirement landed, with its measured
 *  number. It may not get worse by more than 10 percent; its line goes when
 *  it is cured (the card mounts whole in one frame: the second change). */
const NAMED: Record<string, number> = {
  [metricOf('card-open', 'frame')]: 21.9,
}

/** the in-page sampler: rAF frames + LoAF entries, installed once */
const SAMPLER = `(() => {
  if (window.__torPerfInstalled) return
  window.__torPerfInstalled = true
  window.__torFrames = []
  window.__torLoaf = []
  window.__torRafOn = true
  window.__torLast = null
  const po = new PerformanceObserver((list) => {
    for (const e of list.getEntries()) {
      window.__torLoaf.push({ start: e.startTime, dur: e.duration, sl: e.styleAndLayoutDuration ?? 0 })
    }
  })
  po.observe({ type: 'long-animation-frame', buffered: false })
  const tick = (t) => {
    if (window.__torLast != null) window.__torFrames.push({ start: window.__torLast, dur: t - window.__torLast })
    window.__torLast = t
    if (window.__torRafOn) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
})()`

/** the sampler's window globals (installed by SAMPLER above) */
declare global {
  interface Window {
    __torPerfInstalled?: boolean
    __torFrames?: Frame[]
    __torLoaf?: Loaf[]
    __torRafOn?: boolean
    __torLast?: number | null
  }
}

/** one interaction: from the tick of the frame before it to the end of its
 *  settle */
async function mark(page: Page, label: string, run: () => Promise<void>): Promise<Interaction> {
  const start = await page.evaluate(() => new Promise<number>((r) => requestAnimationFrame((t) => r(t))))
  await run()
  const end = await page.evaluate(() => performance.now())
  return { label, start, end }
}

/** one visit of the styleguide: its three motions, read inside their windows */
async function visitMotions(page: Page, slow: () => Promise<void>): Promise<Record<string, number>> {
  await slow()
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.goto(`${BASE}/_styleguide?s=Motion&sg-theme=light`)
  await page.getByTestId('sg-section-motion').waitFor({ state: 'visible', timeout: 15_000 })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(400)
  await page.evaluate(SAMPLER)
  await page.waitForTimeout(100)

  const interactions: Interaction[] = []
  // 1. the card open (the reveal tier: 200ms opacity + scale + rise)
  interactions.push(
    await mark(page, 'card-open', async () => {
      await page.getByTestId('sg-motion-card').click()
      await page.waitForTimeout(500)
    }),
  )
  await page.keyboard.press('Escape') // close it again (the stack owns Esc)
  await page.waitForTimeout(300)

  // 2. the FLIP sort (320ms move curve, transform only)
  interactions.push(
    await mark(page, 'flip-sort', async () => {
      await page.getByTestId('sg-flip-sort').click()
      await page.waitForTimeout(600)
    }),
  )

  // 3. the row expand (the height snaps; the content fades + rises)
  interactions.push(
    await mark(page, 'row-expand', async () => {
      await page.getByTestId('sg-expand-0').click()
      await page.waitForTimeout(500)
    }),
  )

  const data = await page.evaluate(() => ({
    frames: window.__torFrames ?? [],
    loaf: window.__torLoaf ?? [],
    installed: Boolean(window.__torPerfInstalled),
  }))
  await page.evaluate(() => {
    window.__torRafOn = false
  })

  // ── the self-checks (never a vacuous pass) ──────────────────────
  expect(data.installed, 'the sampler installed').toBe(true)
  for (const w of interactions) {
    const inside = data.frames.filter((f) => f.start >= w.start && f.start <= w.end)
    expect(inside.length, `${w.label}: rAF frames were sampled inside the window`).toBeGreaterThan(5)
  }
  // a LoAF observer that silently died would make the gate vacuous:
  // prove the API is live by forcing one long RENDERING frame (a busy
  // loop alone does not close an animation frame — the forced style
  // write + offsetHeight read + two rAFs do; probed before landing)
  const probeFired = await page.evaluate(async () => {
    const before = (window.__torLoaf ?? []).length
    const t0 = performance.now()
    while (performance.now() - t0 < 120) {
      /* busy — the long part of the frame by construction */
    }
    document.body.style.transform = 'translateX(1px)'
    void document.body.offsetHeight
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
    await new Promise((r) => setTimeout(r, 100))
    return (window.__torLoaf ?? []).length > before
  })
  expect(probeFired, 'the LoAF observer is live (a forced long rendering frame was reported)').toBe(true)

  return readWindows(interactions, data.frames, data.loaf, THROTTLE)
}

/** each reading's limit: the budget, or the named number plus 10 percent */
function limits(): Record<string, number> {
  const all: Record<string, number> = {}
  for (const label of INTERACTIONS) {
    all[metricOf(label, 'frame')] = BUDGET_MS
    all[metricOf(label, 'styleAndLayout')] = BUDGET_MS
    all[metricOf(label, 'dropped')] = BUDGET_MS * THROTTLE
  }
  for (const [metric, measured] of Object.entries(NAMED)) all[metric] = measured * 1.1
  return all
}

test.describe('the 60fps probe (4x throttle, §6.5)', () => {
  test('card open · FLIP sort · row expand: no frame over budget', async ({ browser }) => {
    test.setTimeout(10 * 60_000)
    settle([
      await timedCell(browser, {
        name: 'motion probe',
        rate: THROTTLE,
        limits: limits(),
        visit: visitMotions,
      }),
    ])
  })
})
