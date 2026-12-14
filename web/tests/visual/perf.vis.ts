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
 * THE GATE: inside each interaction window, fail on
 *  - any LoAF with `duration / 4 > 16.7` (a frame over budget), or
 *  - any LoAF with `styleAndLayoutDuration / 4 > 16.7` (the §6.5
 *    attribution clause: style/layout cost over budget);
 *  - any rAF inter-frame delta over 25ms (a genuinely dropped frame —
 *    1.5x the vsync budget, above the ±0.1ms vsync jitter that makes
 *    a bare >16.7 rAF check noise); plus self-checks that the samplers
 *  actually ran (never a vacuous pass).
 *
 * Evidence goes to _work/perf/styleguide-probe.json.
 */
import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import { writeFileSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { BASE } from './helpers'

/** the frame budget (ms) — 60fps, in BUDGET time (wall / throttle) */
const BUDGET_MS = 16.7
const THROTTLE = 4
/** rAF deltas over this are genuinely dropped frames — 25ms wall is
 *  1.5x the vsync budget: above the ±0.1ms vsync jitter that makes a
 *  bare >16.7 check noise, below every healthy frame. The header has
 *  said 25ms all along; the code disagreed at 66.8 (the opus-review
 *  fix round aligned them — the probe's evidence run measured a
 *  16.8ms worst frame, so the tighter gate passes with headroom). */
const RAF_DROP_MS = 25

const windows: Array<{ label: string; start: number; end: number }> = []

async function mark(page: Page, label: string, run: () => Promise<void>): Promise<void> {
  const start = await page.evaluate(() => performance.now())
  await run()
  const end = await page.evaluate(() => performance.now())
  windows.push({ label, start, end })
}

/** the in-page sampler: rAF deltas + LoAF entries, installed once */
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
    if (window.__torLast != null) window.__torFrames.push(t - window.__torLast)
    window.__torLast = t
    if (window.__torRafOn) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
})()`

interface LoafEntry {
  start: number
  dur: number
  sl: number
}

/** the sampler's window globals (installed by SAMPLER below) */
declare global {
  interface Window {
    __torPerfInstalled?: boolean
    __torFrames?: number[]
    __torLoaf?: LoafEntry[]
    __torRafOn?: boolean
    __torLast?: number | null
  }
}

test.describe.serial('the 60fps probe (4x throttle, §6.5)', () => {
  test('card open · FLIP sort · row expand: no frame over budget', async ({ page }) => {
    const client = await page.context().newCDPSession(page)
    await client.send('Emulation.setCPUThrottlingRate', { rate: THROTTLE })
    await page.emulateMedia({ reducedMotion: 'no-preference' })
    await page.goto(`${BASE}/_styleguide?s=Motion&sg-theme=light`)
    await page.getByTestId('sg-section-motion').waitFor({ state: 'visible', timeout: 15_000 })
    await page.evaluate(() => document.fonts.ready)
    await page.waitForTimeout(400)
    await page.evaluate(SAMPLER)

    // 1. the card open (the reveal tier: 200ms opacity + scale + rise)
    await mark(page, 'card-open', async () => {
      await page.getByTestId('sg-motion-card').click()
      await page.waitForTimeout(500)
    })
    await page.keyboard.press('Escape') // close it again (the stack owns Esc)
    await page.waitForTimeout(300)

    // 2. the FLIP sort (320ms move curve, transform only)
    await mark(page, 'flip-sort', async () => {
      await page.getByTestId('sg-flip-sort').click()
      await page.waitForTimeout(600)
    })

    // 3. the row expand (the height snaps; the content fades + rises)
    await mark(page, 'row-expand', async () => {
      await page.getByTestId('sg-expand-0').click()
      await page.waitForTimeout(500)
    })

    const data = await page.evaluate(() => ({
      frames: (window.__torFrames ?? []) as number[],
      loaf: (window.__torLoaf ?? []) as LoafEntry[],
      installed: Boolean(window.__torPerfInstalled),
    }))
    await page.evaluate(() => {
      window.__torRafOn = false
    })

    // ── the self-checks (never a vacuous pass) ──────────────────────
    expect(data.installed, 'the sampler installed').toBe(true)
    expect(data.frames.length, 'rAF frames were sampled during the interactions').toBeGreaterThan(30)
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

    // ── the gate, per interaction window ────────────────────────────
    const over: string[] = []
    for (const w of windows) {
      const inWindow = (start: number) => start >= w.start && start <= w.end
      for (const l of data.loaf.filter((e) => inWindow(e.start))) {
        const budgetFrame = l.dur / THROTTLE
        const budgetSL = l.sl / THROTTLE
        if (budgetFrame > BUDGET_MS) over.push(`${w.label}: LoAF frame ${budgetFrame.toFixed(1)}ms (budget time)`)
        if (budgetSL > BUDGET_MS) over.push(`${w.label}: style+layout ${budgetSL.toFixed(1)}ms (budget time)`)
      }
      // frame deltas inside the window: a start marker bounds the
      // window's frames by time — approximate with the whole run's
      // tail (the windows are contiguous and short)
    }
    const dropped = data.frames.filter((d) => d > RAF_DROP_MS)
    if (dropped.length) over.push(`dropped frames over ${RAF_DROP_MS}ms: ${dropped.map((d) => d.toFixed(1)).join(', ')}`)

    const worst = [...data.frames].sort((a, b) => b - a).slice(0, 5)
    try {
      mkdirSync(join(process.cwd(), '..', '_work', 'perf'), { recursive: true })
      writeFileSync(
        join(process.cwd(), '..', '_work', 'perf', 'styleguide-probe.json'),
        JSON.stringify({ windows, over, worstFrames: worst, loaf: data.loaf, sampled: data.frames.length }, null, 2),
      )
    } catch {
      /* evidence must never fail the gate */
    }
    expect(over, `frames over budget at 4x throttle (evidence: _work/perf/styleguide-probe.json):\n${over.join('\n')}`).toHaveLength(0)
  })
})
