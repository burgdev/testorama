/**
 * THE DASHBOARD HOVER CELL (fix-a11y-leftovers, P7's visual leg; the
 * folded fix-horizontal-bars-tooltip, D-H): a pointer resting on a
 * HORIZONTAL bars row paints the tooltip over the canvas — the same
 * behaviour the vertical form has had all along (renderPlot builds ONE
 * tooltip line for every cartesian form; the landed M1 pin already
 * asserts the horizontal counts bar's tooltip).
 *
 * THE FALSE FINDING THIS CELL GUARDS AGAINST (design 1): the
 * fix-no-value-groups pre-review (O-N1) reported "the Horizontal bars
 * form shows no tooltip at all — every hover point of every row, both
 * themes, zero pixel diff", reproduced on the landed control and filed
 * as a follow-up change. THE MECHANISM IS THE PROBE'S, NOT THE
 * PRODUCT'S: the probes read the card's boundingBox() below a 900px
 * viewport and never scrolled it into view, so page.mouse.move landed
 * OUTSIDE the viewport, where document.elementFromPoint answers null —
 * no hover happened, so no tooltip showed: a tooltip that never shows
 * reads as a missing tooltip. With the card scrolled in, the hover
 * paints (the proposal's own probe screenshots carry it, both themes).
 * The product carries no gap and this change edits no product code:
 * the cell pins the behaviour where it lands so the finding cannot
 * come back.
 *
 * THE MEASURE: the canvas ImageData at rest against the hover by an
 * EXACT compare — any channel counts (the canvas is transparent at
 * rest, so the tooltip band and the axis pointer both count), at least
 * 1500 changed pixels with the `--color-bg-overlay` token's colour
 * among them (the echarts theme paints the richText tooltip's
 * background from that token; a TOLERANT diff would drop the very
 * pixels the colour condition names: the light overlay #fbfefe sits 5
 * to 6 a channel from the card's surface). The mouse is WALKED onto a
 * row (a sweep of a few heights finds it; a box read off-screen hands
 * the mouse to nothing), with a Node-side wait of at least half a
 * second after the last move, behind THREE GUARDS: the card scrolled
 * into the viewport, the canvas box whole inside it, and
 * `elementFromPoint` at the hover point resolving to the canvas.
 *
 * THE SCRATCH BOARD leaves nothing behind (C2's bc6bf6db: seven boards
 * a mutant run leaked into the shared journey DB): deleted BY NAME
 * first (a crashed predecessor's leak is cleaned before the create),
 * in the body's `finally`, and in an `afterEach` — a timed-out test
 * abandons its body, so the hook carries the cleanup alone. One board,
 * `counts-bar` over runs by verdict, the server template's own
 * `window: { limit: 20 }`, `display: { form: 'horizontal-bars' }`;
 * both themes through prepareView.
 */
import { expect, test } from '@playwright/test'
import { BASE, frozenNow, prepareView } from './helpers'

const BOARD_NAME = 'a11l-tooltip-hover-scratch'

interface BoardListEntry { id: string; name: string }

/** delete every board of our scratch NAME (by name, then by its id:
 *  the API deletes by id, the leak is known by name) */
async function deleteBoardByName(): Promise<void> {
  const list = (await fetch(`${BASE}/api/v1/projects/demo/dashboards`).then((r) => r.json())) as { data?: BoardListEntry[] }
  for (const b of list.data ?? []) {
    if (b.name === BOARD_NAME) {
      await fetch(`${BASE}/api/v1/projects/demo/dashboards/${b.id}`, { method: 'DELETE' })
    }
  }
}

/** the scratch board: one counts-bar, runs by verdict, the template's
 *  own limit-20 window, pinned to the horizontal-bars form */
async function createBoard(): Promise<string> {
  const doc = {
    version: 2,
    name: BOARD_NAME,
    widgets: [
      {
        id: 'w1',
        type: 'counts-bar',
        title: 'Runs by verdict',
        gridPos: { x: 0, y: 0, w: 24, h: 9 },
        query: { source: 'runs', groupBy: 'verdict', window: { limit: 20 } },
        display: { form: 'horizontal-bars' },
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

test.describe('the dashboard hover cell (fix-a11y-leftovers P7 visual: the horizontal bars tooltip paints)', () => {
  test.afterEach(async () => {
    // a timed-out test abandons its body: the hook carries the cleanup
    await deleteBoardByName()
  })

  test('a pointer resting on a horizontal bars row paints the tooltip over the canvas, both themes, behind the three guards', async ({ page }) => {
    test.setTimeout(120_000)
    await deleteBoardByName() // by name FIRST — a leaked predecessor is cleaned here
    const id = await createBoard()
    const now = await frozenNow()
    try {
      for (const theme of ['light', 'dark'] as const) {
        await prepareView(page, theme, `/spaces/general/projects/demo/dashboards/${id}`, 'board-surface', now)
        const card = page.locator('[data-testid="widget-w1"]')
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

        const canvas = card.locator('canvas').first()
        await expect(canvas, 'the chart canvas renders').toBeVisible()
        await page.waitForTimeout(1_500) // the chart's init + data + first paint settle

        // ── GUARD 2: the canvas box whole inside the viewport ───────────
        const box = await canvas.boundingBox()
        expect(box, 'the canvas has a box').not.toBeNull()
        expect(box!.x, 'the canvas whole inside (left)').toBeGreaterThanOrEqual(0)
        expect(box!.y, 'the canvas whole inside (top)').toBeGreaterThanOrEqual(0)
        expect(box!.x + box!.width, 'the canvas whole inside (right)').toBeLessThanOrEqual(vw)
        expect(box!.y + box!.height, 'the canvas whole inside (bottom)').toBeLessThanOrEqual(vh)
        expect(box!.width, 'the canvas paints at a real size').toBeGreaterThan(100)
        expect(box!.height, 'the canvas paints at a real size').toBeGreaterThan(100)

        // the chart is SETTLED at rest: two snapshots 500ms apart agree
        // (in-page compare: the buffers never cross the wire)
        await canvas.evaluate((el) => {
          const c = el as HTMLCanvasElement
          const ctx = c.getContext('2d')!
          ;(window as unknown as Record<string, unknown>).__a11lTooltipRest = Array.from(ctx.getImageData(0, 0, c.width, c.height).data)
        })
        await page.waitForTimeout(500)
        const settled = await canvas.evaluate((el) => {
          const c = el as HTMLCanvasElement
          const ctx = c.getContext('2d')!
          const rest = (window as unknown as Record<string, number[]>).__a11lTooltipRest
          const nowB = ctx.getImageData(0, 0, c.width, c.height).data
          let opaque = 0
          let changed = 0
          for (let i = 0; i < nowB.length; i += 4) {
            if (nowB[i + 3] !== 0) opaque++
            if (nowB[i] !== rest[i] || nowB[i + 1] !== rest[i + 1] || nowB[i + 2] !== rest[i + 2] || nowB[i + 3] !== rest[i + 3]) changed++
          }
          return { opaque, changed }
        })
        expect(settled.opaque, 'the bars are painted at rest (the chart rendered)').toBeGreaterThan(10_000)
        expect(settled.changed, 'the chart is settled at rest (two snapshots agree)').toBe(0)

        // the overlay token's colour, resolved OFF THE PAGE (canvas cannot
        // read CSS vars; the theme feeds the tooltip's background from it)
        const rgb = await page.evaluate(() => {
          const v = getComputedStyle(document.documentElement).getPropertyValue('--color-bg-overlay').trim()
          const hex = /^#([0-9a-f]{6})$/i.exec(v)
          const fn = /^rgb\((\d+)[,\s]+(\d+)[,\s]+(\d+)\)$/.exec(v)
          if (hex) return [parseInt(hex[1]!.slice(0, 2), 16), parseInt(hex[1]!.slice(2, 4), 16), parseInt(hex[1]!.slice(4, 6), 16)]
          if (fn) return [Number(fn[1]), Number(fn[2]), Number(fn[3])]
          return null
        })
        expect(rgb, `--color-bg-overlay resolves to a colour (${theme})`).not.toBeNull()

        // ── THE WALK: the mouse swept onto a row (a few heights find it) ──
        let best = { changed: 0, overlay: 0, y: -1 }
        for (const dy of [0.35, 0.5, 0.65, 0.8]) {
          const x = box!.x + box!.width * 0.62
          const y = box!.y + box!.height * dy

          // ── GUARD 3: elementFromPoint at the hover point IS the canvas ──
          const atPoint = await page.evaluate<boolean, [number, number]>(([px, py]) => {
            const hit = document.elementFromPoint(px, py)
            const c = document.querySelector('[data-testid="widget-w1"] canvas')
            return !!hit && !!c && hit === c
          }, [x, y])
          expect(atPoint, `elementFromPoint at (${Math.round(x)}, ${Math.round(y)}) resolves to the canvas (${theme})`).toBe(true)

          await page.mouse.move(x, y, { steps: 8 })
          // a Node-side wait of at least half a second after the last move
          await page.waitForTimeout(700)
          const counts = await canvas.evaluate((el, rgbs: number[]) => {
            const c = el as HTMLCanvasElement
            const ctx = c.getContext('2d')!
            const nowB = ctx.getImageData(0, 0, c.width, c.height).data
            const rest = (window as unknown as Record<string, number[]>).__a11lTooltipRest
            let changed = 0
            let overlay = 0
            // the EXACT compare: ANY channel differs → the pixel changed;
            // the overlay token's colour counted among the changed pixels
            for (let i = 0; i < nowB.length; i += 4) {
              if (nowB[i] !== rest[i] || nowB[i + 1] !== rest[i + 1] || nowB[i + 2] !== rest[i + 2] || nowB[i + 3] !== rest[i + 3]) {
                changed++
                if (nowB[i] === rgbs[0] && nowB[i + 1] === rgbs[1] && nowB[i + 2] === rgbs[2] && nowB[i + 3] === 255) overlay++
              }
            }
            return { changed, overlay }
          }, rgb!)
          if (counts.changed > best.changed) best = { ...counts, y: Math.round(y) }
          if (best.changed >= 1500 && best.overlay >= 1) break
        }

        expect(best.changed, `the hover repaints the canvas (${theme}): ${best.changed} changed pixels at y=${best.y}`).toBeGreaterThanOrEqual(1500)
        expect(best.overlay, `the overlay token's colour is among the changed pixels (${theme})`).toBeGreaterThanOrEqual(1)

        // the pointer OFF the canvas before the next theme's fresh load
        await page.mouse.move(5, 5)
        await page.waitForTimeout(700)
      }
    } finally {
      await deleteBoardByName()
    }
  })
})
