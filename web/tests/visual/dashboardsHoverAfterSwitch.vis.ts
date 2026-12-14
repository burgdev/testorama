/**
 * THE HOVER-AFTER-SWITCH CELL (fix-chart-hover-after-form-switch, design 6:
 * pin P3, the visual leg of hard rule 8): THE FINDING (opus, O1 of
 * `_work/briefs/ui-spotcheck-fix-a11y-leftovers-rebased-opus.md`) — hover a
 * status Bars widget on a dashboard, switch it to Horizontal bars, hover
 * again: the bars you are not pointing at turn slate grey in BOTH themes
 * while the tooltip marker keeps its colour; they recover only after a
 * reload.
 *
 * THE BINDING IS LOAD-BEARING (the next reader must know it): the defect
 * lives under REDUCED MOTION alone. A hover's state transition rewrites a
 * mark's fill in the engine's `rgba(...)` string form (a 300ms transition
 * the motion block never named); the form switch's universal transition
 * then string-compares that fill with the datum's `#hex`, finds them
 * unlike and, at the ZERO update duration reduced motion asks for, starts
 * a one-keyframe animator whose single frame writes `rgba(0,0,0,NaN)` —
 * a fill the canvas cannot parse, so the mark paints in whatever was
 * painted before it (`failed`'s fill at rest, the axis text's under a
 * hover; two marks hovered before the switch: both in the axis text's).
 * The suite's `prepareView` already emulates `reducedMotion: 'reduce'`
 * (its determinism contract), so the cell sits where the defect lives; at
 * the default motion the same switch is clean.
 *
 * THE SEQUENCE, per theme: the three guards (the card and its canvas
 * whole inside the viewport, `elementFromPoint` at each hover point the
 * canvas, the chart settled — two `getImageData` snapshots agreeing); THE
 * FIRST HOVER proven by the tooltip's overlay colour (the tooltip cell's
 * measure: a hover that never happened reads as a pass); THE SWITCH by
 * testid (`widget-form-w1`, its `horizontal-bars` item) with the trigger's
 * name read back and its focus returned; THE SECOND HOVER, proven the same
 * way; THE READS, three: at rest (the pointer parked away), under the
 * hover on the `failed` row, and away again. THE WALK onto each bar comes
 * from just ABOVE the canvas at the bar's own x (a walk from afar crosses
 * the rows before its target and hovers them too: on the defect two marks
 * then paint wrong instead of one).
 *
 * THE MEASURE: each of the first two rows' fills, counted by EXACT colour
 * over the canvas against the scheme's chart-status entries
 * (`CHART_STATUS_PALETTE`: light failed `#b50f21`, passed `#8ef2a0`; dark
 * failed `#ffaca5`, passed `#31bd58`), inside the colour's WIDE runs of
 * columns and rows alone: an axis label's status dot wears its row's
 * fill (failed's disc is `#b50f21` in light, the chart's own entry) and
 * is a 12px disc beside the plot, while the smallest seeded bar is ~100px.
 * At rest and away both counts clear their floors; under the hover
 * `passed`'s does. ON THE DEFECT `passed`'s count is ZERO at every read:
 * at rest and away the row wears `failed`'s fill, under the hover the axis
 * text's. THE FLOORS come from the clean run (the rows are tens of
 * thousands of pixels at the suite's scale factor) and never loosen to
 * pass (the coarse-floor cell's law).
 *
 * THE SCRATCH BOARD leaves nothing behind (the tooltip cell's law, C2's
 * bc6bf6db): deleted BY NAME before the create, in the body's `finally`
 * and in an `afterEach` — a timed-out test abandons its body, so the hook
 * carries the cleanup alone. One board, `counts-bar` over runs by verdict,
 * the template's own `window: { limit: 20 }`, `display: { form: 'bars' }`.
 * The form preference is a local pref on the journey server (auth=none):
 * the storage is cleared after each theme so the next one starts in Bars.
 */
import { expect, test, type Locator, type Page } from '@playwright/test'
import { CHART_STATUS_PALETTE } from '../../src/styles/statusPalette'
import { BASE, frozenNow, prepareView, type Theme } from './helpers'

const BOARD_NAME = 'hfs-hover-after-switch-scratch'
const WIDGET = 'w1'
const CARD = `[data-testid="widget-${WIDGET}"]`
const TRIGGER = `[data-testid="widget-form-${WIDGET}"]`
const PICK = `[data-testid="widget-form-${WIDGET}-horizontal-bars"]`

/** the floors, from the CLEAN RUN after the two guards (edge-8c891a41, both
 *  themes alike): at rest and away failed counts 89,206 and passed 44,436
 *  (the passed row is half the failed row's length); the floor is the
 *  smaller, halved and rounded down. Under the hover the failed row's own
 *  count is not floored (the axis pointer's shadow band tints it). */
const FLOOR = 20_000

/** a run of columns or rows shorter than this is not a bar (a label's
 *  status dot is a 12px disc; the smallest seeded bar is ~100px) */
const WIDE = 24

/** a wait of at least half a second after the last mouse move or click
 *  (the tooltip's own 400ms; the chart's motion is zeroed here) */
const REST = 700

const hex = (h: string): number[] => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16))

interface BoardListEntry {
  id: string
  name: string
}

/** delete every board of our scratch NAME (by name, then by its id: the
 *  API deletes by id, the leak is known by name) */
async function deleteBoardByName(): Promise<void> {
  const list = (await fetch(`${BASE}/api/v1/projects/demo/dashboards`).then((r) => r.json())) as { data?: BoardListEntry[] }
  for (const b of list.data ?? []) {
    if (b.name === BOARD_NAME) {
      await fetch(`${BASE}/api/v1/projects/demo/dashboards/${b.id}`, { method: 'DELETE' })
    }
  }
}

/** the scratch board: one counts-bar, runs by verdict, the template's own
 *  limit-20 window, born in the Bars form (the finding's widget) */
async function createBoard(): Promise<string> {
  const doc = {
    version: 2,
    name: BOARD_NAME,
    widgets: [
      {
        id: WIDGET,
        type: 'counts-bar',
        title: 'Runs by verdict',
        gridPos: { x: 0, y: 0, w: 24, h: 9 },
        query: { source: 'runs', groupBy: 'verdict', window: { limit: 20 } },
        display: { form: 'bars' },
      },
    ],
  }
  const created = (await fetch(`${BASE}/api/v1/projects/demo/dashboards`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ name: BOARD_NAME, doc }),
  }).then((r) => r.json())) as { data?: { id?: string } }
  const id = created.data?.id
  expect(id, 'the scratch board is created').toBeTruthy()
  return id!
}

// ── THE CANVAS READS ─────────────────────────────────────────────────────

/** the canvas's pixels of ONE exact colour: `inBars` inside the colour's
 *  widest run of columns AND widest run of rows (the bar), `raw` over the
 *  whole canvas (a label's status dot beside the plot adds to it), and the
 *  bar's box in canvas pixels (null when no run is wide: the row is not
 *  painted in this colour) */
interface Scan {
  raw: number
  inBars: number
  bar: { x0: number; x1: number; y0: number; y1: number } | null
}

async function scan(canvas: Locator, rgb: number[]): Promise<Scan> {
  return canvas.evaluate((el, { c: [r, g, b], wide }) => {
    const cv = el as HTMLCanvasElement
    const { width, height } = cv
    const d = cv.getContext('2d')!.getImageData(0, 0, width, height).data
    const at = (x: number, y: number): boolean => {
      const i = (y * width + x) * 4
      return d[i] === r && d[i + 1] === g && d[i + 2] === b && d[i + 3] === 255
    }
    const cols = new Uint32Array(width)
    const rows = new Uint32Array(height)
    let raw = 0
    for (let y = 0; y < height; y++) {
      for (let x = 0; x < width; x++) {
        if (at(x, y)) {
          raw++
          cols[x]!++
          rows[y]!++
        }
      }
    }
    /** the WIDEST run at least `wide` long */
    const widest = (t: Uint32Array): [number, number] | null => {
      let best: [number, number] | null = null
      for (let i = 0; i < t.length; ) {
        if (t[i] === 0) {
          i++
          continue
        }
        let j = i
        while (j + 1 < t.length && t[j + 1]! > 0) j++
        if (j - i + 1 >= wide && (!best || j - i > best[1] - best[0])) best = [i, j]
        i = j + 1
      }
      return best
    }
    const col = widest(cols)
    const row = widest(rows)
    let inBars = 0
    if (col && row) {
      for (let y = row[0]; y <= row[1]; y++) for (let x = col[0]; x <= col[1]; x++) if (at(x, y)) inBars++
    }
    return { raw, inBars, bar: col && row ? { x0: col[0], x1: col[1], y0: row[0], y1: row[1] } : null }
  }, { c: rgb, wide: WIDE })
}

/** the row a label is centred on, from its status dot: the FIRST run of
 *  rows with the colour at all (the dot's band), wide or not — the fallback
 *  hover line on the defect, where the row itself paints another colour */
async function dotLine(canvas: Locator, rgb: number[]): Promise<number | null> {
  return canvas.evaluate((el, [r, g, b]) => {
    const cv = el as HTMLCanvasElement
    const { width, height } = cv
    const d = cv.getContext('2d')!.getImageData(0, 0, width, height).data
    let y0 = -1
    let y1 = -1
    for (let y = 0; y < height && y1 < 0; y++) {
      let has = false
      for (let x = 0; x < width && !has; x++) {
        const i = (y * width + x) * 4
        has = d[i] === r && d[i + 1] === g && d[i + 2] === b && d[i + 3] === 255
      }
      if (has && y0 < 0) y0 = y
      if (!has && y0 >= 0) y1 = y - 1
    }
    if (y0 < 0) return null
    return (y0 + (y1 < 0 ? height - 1 : y1)) / 2
  }, rgb)
}

/** a canvas-pixel point in page coordinates */
async function toPage(canvas: Locator, px: number, py: number): Promise<{ x: number; y: number }> {
  const box = await canvas.boundingBox()
  const size = await canvas.evaluate((el) => ({ w: (el as HTMLCanvasElement).width, h: (el as HTMLCanvasElement).height }))
  expect(box, 'the canvas has a box').not.toBeNull()
  return { x: box!.x + px * (box!.width / size.w), y: box!.y + py * (box!.height / size.h) }
}

/** the chart SETTLED at rest: two snapshots 500ms apart agree (the first
 *  stays on the window as the rest frame of `slot`) */
async function settledAtRest(page: Page, canvas: Locator, slot: string, theme: Theme, when: string): Promise<void> {
  await canvas.evaluate((el, key) => {
    const c = el as HTMLCanvasElement
    ;(window as unknown as Record<string, unknown>)[key] = Array.from(c.getContext('2d')!.getImageData(0, 0, c.width, c.height).data)
  }, slot)
  await page.waitForTimeout(500)
  const s = await canvas.evaluate((el, key) => {
    const c = el as HTMLCanvasElement
    const now = c.getContext('2d')!.getImageData(0, 0, c.width, c.height).data
    const rest = (window as unknown as Record<string, number[]>)[key]!
    let opaque = 0
    let changed = 0
    for (let i = 0; i < now.length; i += 4) {
      if (now[i + 3] !== 0) opaque++
      if (now[i] !== rest[i] || now[i + 1] !== rest[i + 1] || now[i + 2] !== rest[i + 2] || now[i + 3] !== rest[i + 3]) changed++
    }
    return { opaque, changed }
  }, slot)
  expect(s.opaque, `${theme} ${when}: the bars are painted at rest (the chart rendered)`).toBeGreaterThan(10_000)
  expect(s.changed, `${theme} ${when}: the chart is settled (two snapshots agree)`).toBe(0)
}

/** the canvas against the rest frame of `slot`: the pixels that changed,
 *  and those among them in the overlay token's colour (the tooltip's
 *  background — proof the hover painted a tooltip) */
async function againstRest(canvas: Locator, slot: string, overlay: number[]): Promise<{ changed: number; overlay: number }> {
  return canvas.evaluate((el, [key, [r, g, b]]) => {
    const c = el as HTMLCanvasElement
    const now = c.getContext('2d')!.getImageData(0, 0, c.width, c.height).data
    const rest = (window as unknown as Record<string, number[]>)[key]!
    let changed = 0
    let overlay = 0
    for (let i = 0; i < now.length; i += 4) {
      if (now[i] !== rest[i] || now[i + 1] !== rest[i + 1] || now[i + 2] !== rest[i + 2] || now[i + 3] !== rest[i + 3]) {
        changed++
        if (now[i] === r && now[i + 1] === g && now[i + 2] === b && now[i + 3] === 255) overlay++
      }
    }
    return { changed, overlay }
  }, [slot, overlay] as [string, number[]])
}

/** GUARD 3: `elementFromPoint` at the hover point IS the canvas */
async function thePointIsTheCanvas(page: Page, x: number, y: number, theme: Theme, what: string): Promise<void> {
  const atPoint = await page.evaluate<boolean, [string, number, number]>(([card, px, py]) => {
    const hit = document.elementFromPoint(px, py)
    const c = document.querySelector(`${card} canvas`)
    return !!hit && !!c && hit === c
  }, [CARD, x, y])
  expect(atPoint, `${theme} ${what}: elementFromPoint at (${Math.round(x)}, ${Math.round(y)}) resolves to the canvas`).toBe(true)
}

/** THE WALK onto a bar: the pointer parked just ABOVE the canvas at the
 *  bar's own x, then walked down into it (one band entered, never the rows
 *  before the target) */
async function walkOnto(page: Page, canvas: Locator, x: number, y: number): Promise<void> {
  const box = await canvas.boundingBox()
  await page.mouse.move(x, box!.y - 12)
  await page.waitForTimeout(REST)
  await page.mouse.move(x, y, { steps: 8 })
  await page.waitForTimeout(REST)
}

test.describe('the hover-after-switch cell (fix-chart-hover-after-form-switch P3: after a hover and a switch to Horizontal bars, every row wears its own fill)', () => {
  test.afterEach(async () => {
    // a timed-out test abandons its body: the hook carries the cleanup
    await deleteBoardByName()
  })

  test('a hover on the passed bar, the switch to Horizontal bars, a hover on the failed row: both rows keep their own fills at rest, under the hover and away, both themes, under the suite’s reduced motion', async ({ page }, testInfo) => {
    test.setTimeout(180_000)
    await deleteBoardByName() // by name FIRST — a leaked predecessor is cleaned here
    const id = await createBoard()
    const now = await frozenNow()
    const evidence: string[] = [`[hfs-cell] board ${id}`]
    try {
      for (const theme of ['light', 'dark'] as const) {
        await prepareView(page, theme, `/spaces/general/projects/demo/dashboards/${id}`, 'board-surface', now)
        const hues = CHART_STATUS_PALETTE[theme]
        const FAILED = hex(hues.failed)
        const PASSED = hex(hues.passed)
        const card = page.locator(CARD)
        await expect(card, 'the counts-bar card renders').toBeVisible()

        // ── GUARD 1: the card scrolled into the viewport ────────────────
        await card.scrollIntoViewIfNeeded()
        const vw = page.viewportSize()!.width
        const vh = page.viewportSize()!.height
        const cardBox = await card.boundingBox()
        expect(cardBox, 'the card has a box').not.toBeNull()
        expect(cardBox!.x, 'the card scrolled in (left edge)').toBeGreaterThanOrEqual(0)
        expect(cardBox!.y, 'the card scrolled in (top edge)').toBeGreaterThanOrEqual(0)
        expect(cardBox!.x + cardBox!.width, 'the card scrolled in (right edge)').toBeLessThanOrEqual(vw)
        expect(cardBox!.y + cardBox!.height, 'the card scrolled in (bottom edge)').toBeLessThanOrEqual(vh)

        let canvas = card.locator('canvas').first()
        await expect(canvas, 'the chart canvas renders').toBeVisible()
        await page.waitForTimeout(1_500) // the chart's init + data + first paint settle

        // ── GUARD 2: the canvas box whole inside the viewport ───────────
        const canvasInside = async (when: string): Promise<void> => {
          const box = await canvas.boundingBox()
          expect(box, `${theme} ${when}: the canvas has a box`).not.toBeNull()
          expect(box!.y, `${theme} ${when}: the canvas whole inside (top)`).toBeGreaterThanOrEqual(12)
          expect(box!.x, `${theme} ${when}: the canvas whole inside (left)`).toBeGreaterThanOrEqual(0)
          expect(box!.x + box!.width, `${theme} ${when}: the canvas whole inside (right)`).toBeLessThanOrEqual(vw)
          expect(box!.y + box!.height, `${theme} ${when}: the canvas whole inside (bottom)`).toBeLessThanOrEqual(vh)
          expect(box!.width, `${theme} ${when}: the canvas paints at a real size`).toBeGreaterThan(100)
          expect(box!.height, `${theme} ${when}: the canvas paints at a real size`).toBeGreaterThan(100)
        }
        await canvasInside('before the switch')
        await settledAtRest(page, canvas, '__hfsBars', theme, 'before the switch')

        // the overlay token's colour, resolved OFF THE PAGE (canvas cannot
        // read CSS vars; the theme feeds the tooltip's background from it)
        const overlay = await page.evaluate(() => {
          const v = getComputedStyle(document.documentElement).getPropertyValue('--color-bg-overlay').trim()
          const hexRe = /^#([0-9a-f]{6})$/i.exec(v)
          const fn = /^rgb\((\d+)[,\s]+(\d+)[,\s]+(\d+)\)$/.exec(v)
          if (hexRe) return [parseInt(hexRe[1]!.slice(0, 2), 16), parseInt(hexRe[1]!.slice(2, 4), 16), parseInt(hexRe[1]!.slice(4, 6), 16)]
          if (fn) return [Number(fn[1]), Number(fn[2]), Number(fn[3])]
          return null
        })
        expect(overlay, `--color-bg-overlay resolves to a colour (${theme})`).not.toBeNull()

        /** a hover proven by its tooltip: the walk onto the point, then the
         *  canvas against the rest frame — at least 1500 changed pixels with
         *  the overlay token's colour among them (the tooltip cell's measure) */
        const hoverProven = async (slot: string, x: number, y: number, what: string): Promise<void> => {
          await thePointIsTheCanvas(page, x, y, theme, what)
          await walkOnto(page, canvas, x, y)
          const counts = await againstRest(canvas, slot, overlay!)
          expect(counts.changed, `${theme} ${what} repaints the canvas: ${counts.changed} changed pixels at (${Math.round(x)}, ${Math.round(y)})`).toBeGreaterThanOrEqual(1500)
          expect(counts.overlay, `${theme} ${what} paints the tooltip (the overlay token's colour is among the changed pixels)`).toBeGreaterThanOrEqual(1)
          evidence.push(`[hfs-cell] ${theme} ${what} at (${Math.round(x)}, ${Math.round(y)}): changed=${counts.changed} overlay=${counts.overlay}`)
        }

        // ── THE FIRST HOVER, on the `passed` bar (found by its own fill) ──
        const before = await scan(canvas, PASSED)
        expect(before.bar, `${theme} before the switch: the passed bar is painted in its own fill`).not.toBeNull()
        const first = await toPage(canvas, (before.bar!.x0 + before.bar!.x1) / 2, (before.bar!.y0 + before.bar!.y1) / 2)
        await hoverProven('__hfsBars', first.x, first.y, 'the first hover, on the passed bar')

        // the pointer off the canvas before the pick (the menu opens from
        // the header; the item is clicked away from the canvas)
        await page.mouse.move(5, 5)
        await page.waitForTimeout(REST)

        // ── THE SWITCH, by testid; the trigger's name read back, its focus
        //    returned ────────────────────────────────────────────────────
        const trigger = page.locator(TRIGGER)
        await expect(trigger, `${theme} the form trigger renders`).toBeVisible()
        await trigger.click()
        await page.locator(PICK).click()
        await expect(trigger, `${theme} the pick returns focus to the trigger`).toBeFocused()
        await expect(trigger, `${theme} the trigger names the picked form`).toHaveAttribute('title', 'Chart form: Horizontal bars')
        // the pointer away from where the menu item sat (it may have hung
        // over the canvas), then the switched chart settles
        await page.mouse.move(5, 5)
        await page.waitForTimeout(1_500)
        canvas = card.locator('canvas').first()
        await expect(canvas, `${theme} the switched chart's canvas renders`).toBeVisible()
        await canvasInside('after the switch')
        await settledAtRest(page, canvas, '__hfsHorizontal', theme, 'after the switch')

        // ── THE READS ────────────────────────────────────────────────────
        const counts: Record<string, { failed: number; passed: number }> = {}
        const read = async (when: string): Promise<{ failed: Scan; passed: Scan }> => {
          const failed = await scan(canvas, FAILED)
          const passed = await scan(canvas, PASSED)
          counts[when] = { failed: failed.inBars, passed: passed.inBars }
          await card.screenshot({ path: testInfo.outputPath(`${theme}-${when}.png`) })
          return { failed, passed }
        }
        const floor = (n: number, what: string) => expect.soft(n, `${theme} ${what}: the count clears the floor (${FLOOR})`).toBeGreaterThanOrEqual(FLOOR)

        // (1) at rest, the pointer parked away
        const rest = await read('rest')

        // (2) under a hover on the `failed` row (found by its own fill; on
        //     the defect the row paints another colour and the hover line
        //     is the one its label's dot is centred on)
        const box = await canvas.boundingBox()
        const line = rest.failed.bar ? (rest.failed.bar.y0 + rest.failed.bar.y1) / 2 : await dotLine(canvas, FAILED)
        expect.soft(rest.failed.bar, `${theme} after the switch: the failed row is painted in its own fill`).not.toBeNull()
        expect(line, `${theme} after the switch: the failed row has a line to hover`).not.toBeNull()
        const second = await toPage(canvas, (rest.failed.bar?.x0 ?? 0) + ((rest.failed.bar?.x1 ?? box!.width) - (rest.failed.bar?.x0 ?? 0)) / 2, line!)
        await hoverProven('__hfsHorizontal', second.x, second.y, 'the second hover, on the failed row')
        await read('hover')

        // (3) away again
        await page.mouse.move(5, 5)
        await page.waitForTimeout(REST)
        await read('away')

        evidence.push(
          `[hfs-cell] ${theme} rest: failed=${counts.rest!.failed} passed=${counts.rest!.passed} | hover on failed (at ${Math.round(second.x)}, ${Math.round(second.y)}): failed=${counts.hover!.failed} passed=${counts.hover!.passed} | away: failed=${counts.away!.failed} passed=${counts.away!.passed}`,
        )

        // THE MEASURE (design 6): both rows at rest and away, the row away
        // from the pointer under the hover
        floor(counts.rest!.failed, 'at rest: failed')
        floor(counts.rest!.passed, 'at rest: passed')
        floor(counts.hover!.passed, 'under the hover on failed: passed')
        floor(counts.away!.failed, 'away: failed')
        floor(counts.away!.passed, 'away: passed')

        // the form preference is a local pref: cleared so the next theme
        // starts in Bars (the theme itself is re-set by prepareView)
        await page.evaluate(() => localStorage.clear())
      }
    } finally {
      for (const line of evidence) console.log(line)
      console.log(`[hfs-cell] shots: ${testInfo.outputDir}`)
      await deleteBoardByName()
    }
  })
})
