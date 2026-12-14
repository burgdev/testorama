/**
 * filter-card-clipped (fix-run-view-filter-card-clipped, design 5 pin 1): the filter card, open on the
 * run view's Tests tab, lies WHOLE inside the viewport and is not clipped by the tab pane (the pane's
 * `overflow-y: auto` clips both axes). THE CARD is the engine's panel (`.tor-pop`) holding
 * `filter-popover`; on the tip (the panels in-root) the content wrapper itself is the card.
 *
 * At 1440 the report's left column is 366 wide, so the card (480 plus its padding) overruns the pane by
 * 13 px left and 127 px right: before the routing the sweeps right of the pane's edge resolve to the page
 * behind and a tap at a row's right end lands there. At 820 the grid is one column and the pane spans the
 * viewport: those cells are the narrow tier's regression guard, green on the tip by geometry.
 *
 * Cells: 1440 by 900 fine and 820 by 1100 touch, both themes (the H1 recipe: the emulated scheme, the
 * app's own theme key, `data-theme` asserted before each read). No API writes.
 *
 * THE PAIRS (tasks 1.3 and 6.6, design 5 pin 7): each cell shoots the card with its field list open,
 * the review's own state, BEFORE the tap (`card-open-<theme>-<width>.png`: the cut card on the tip, the
 * whole one on the fix), and logs the card's offset from the root's box (the engine's placement, the gap).
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const FPANEL = '[data-testid="filter-popover"]'

async function runPath(page: Page): Promise<string> {
  const list = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)
  const runs = ((await list.json()) as { data: { id: string; name?: string; title?: string }[] }).data
  const run = runs.find((r) => /Nightly regression/.test(r.name ?? r.title ?? '')) ?? runs[1]
  expect(run, 'the seed carries a run with results').toBeTruthy()
  return `/projects/${PROJECT}/testruns/${run!.id}`
}

async function openCard(page: Page, path: string): Promise<void> {
  await page.goto(path)
  await appReady(page)
  await page.getByRole('tab', { name: 'Tests' }).click()
  // the bar's first pointer-down only wakes it from rest (the + shifts under it): clicked until open
  await expect(async () => {
    if ((await page.locator(FPANEL).count()) === 0) await page.getByTestId('filter-add').click()
    await expect(page.locator(FPANEL)).toBeVisible({ timeout: 1_000 })
  }).toPass({ timeout: 10_000 })
  // a stable fact: the field list holds at least one option before the measure
  await expect(page.locator('[data-testid="filter-picker"] [role="option"]').first()).toBeVisible()
  await page.waitForTimeout(500) // the enter motion settles
}

const SIZES = [
  { width: 1440, height: 900, touch: false },
  { width: 820, height: 1100, touch: true },
] as const

for (const theme of ['light', 'dark'] as const) {
  for (const size of SIZES) {
    test.describe(`${theme} at ${size.width}${size.touch ? ' touch' : ''}`, () => {
      test.use({
        viewport: { width: size.width, height: size.height },
        hasTouch: size.touch,
        isMobile: size.touch,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
      })

      test(`the filter card on the run view's Tests tab lies whole inside the viewport, outside the pane's clip, and a tap at a row's right end lands on that row`, async ({ page, clean }) => {
        test.setTimeout(90_000)
        const cell = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
        await openCard(page, await runPath(page))
        await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)

        const scrollBefore = await page.evaluate(() => document.querySelector('.rp-tabpane.rp-tests')?.scrollTop ?? -1)
        const m = await page.evaluate(() => {
          const content = document.querySelector<HTMLElement>('[data-testid="filter-popover"]')!
          const card = content.closest<HTMLElement>('.tor-pop') ?? content
          const pane = document.querySelector<HTMLElement>('.rp-tabpane.rp-tests')!
          const root = document.querySelector<HTMLElement>('[data-testid="tor-filter"]')!.getBoundingClientRect()
          const r = card.getBoundingClientRect()
          const p = pane.getBoundingClientRect()
          const vw = document.documentElement.clientWidth
          const vh = document.documentElement.clientHeight
          // the sweeps: the four corners and the four edge midpoints, 1 px inside the edges. A corner point
          // sits just inside the card's rounded corner (hit testing honours the radius: the arc's own
          // diagonal point, 0.3 of the radius in, is inside the painted shape)
          const rad = parseFloat(getComputedStyle(card).borderTopLeftRadius) || 0
          const c = Math.ceil(rad * 0.3) + 1
          const pts: [string, number, number][] = [
            ['tl', r.left + c, r.top + c], ['tr', r.right - c, r.top + c], ['bl', r.left + c, r.bottom - c], ['br', r.right - c, r.bottom - c],
            ['tm', (r.left + r.right) / 2, r.top + 1], ['bm', (r.left + r.right) / 2, r.bottom - 1],
            ['lm', r.left + 1, (r.top + r.bottom) / 2], ['rm', r.right - 1, (r.top + r.bottom) / 2],
          ]
          const sweeps = pts.map(([name, x, y]) => {
            const hit = document.elementFromPoint(x, y)
            return { name, x: Math.round(x), y: Math.round(y), inside: !!hit && card.contains(hit), hit: hit ? `${hit.tagName.toLowerCase()}.${String(hit.className).slice(0, 40)}` : null }
          })
          return {
            card: { left: r.left, right: r.right, top: r.top, bottom: r.bottom },
            root: { left: root.left, right: root.right, top: root.top, bottom: root.bottom },
            pane: { left: p.left, right: p.right },
            vw,
            vh,
            inPane: pane.contains(card),
            layered: !!card.closest('[data-tor-layer]'),
            sweeps,
          }
        })
        console.log(`${cell}: card ${Math.round(m.card.left)} to ${Math.round(m.card.right)} (top ${Math.round(m.card.top)} bottom ${Math.round(m.card.bottom)}) of viewport ${m.vw} by ${m.vh}; pane ${Math.round(m.pane.left)} to ${Math.round(m.pane.right)}; inPane ${m.inPane}; layered ${m.layered}; sweeps ${JSON.stringify(m.sweeps.map((s) => [s.name, s.inside]))}`)
        // the look's numbers (design 2: the engine's placement and its gap), logged for the pairs: where the card sits against the root's box
        console.log(`${cell}: root ${Math.round(m.root.left)} to ${Math.round(m.root.right)} (bottom ${Math.round(m.root.bottom)}); the card opens ${+(m.card.left - m.root.left).toFixed(1)} px from the root's left edge, ${+(m.card.top - m.root.bottom).toFixed(1)} px under its box`)
        expect.soft(m.card.left, `${cell}: the card's left edge inside the viewport`).toBeGreaterThanOrEqual(0)
        expect.soft(m.card.right, `${cell}: the card's right edge inside the viewport`).toBeLessThanOrEqual(m.vw)
        expect.soft(m.card.top, `${cell}: the card's top edge inside the viewport`).toBeGreaterThanOrEqual(0)
        expect.soft(m.card.bottom, `${cell}: the card's bottom edge inside the viewport`).toBeLessThanOrEqual(m.vh)
        expect.soft(m.inPane, `${cell}: the card is no descendant of the tab pane`).toBe(false)
        expect.soft(m.layered, `${cell}: the card sits inside a layer container`).toBe(true)
        for (const s of m.sweeps) expect.soft(s.inside, `${cell}: the point ${s.name} (${s.x}, ${s.y}) resolves inside the card (hit ${s.hit})`).toBe(true)

        // THE PAIR: the card with its field list open, before the tap (on the tip the cut card, on the fix the whole one)
        const pair = test.info().outputPath(`card-open-${theme}-${size.width}.png`)
        await page.screenshot({ path: pair })
        console.log(`${cell}: pair shot ${pair}`)

        // a real tap 1 px inside the first option row's right edge opens its value step
        const row = page.locator('[data-testid="filter-picker"] [role="option"]').first()
        const testid = await row.getAttribute('data-testid')
        const b = (await row.boundingBox())!
        const x = b.x + b.width - 1
        const y = b.y + b.height / 2
        const topHit = await page.evaluate(([px, py]) => {
          const el = document.elementFromPoint(px!, py!)
          return el?.closest('[role="option"]')?.getAttribute('data-testid') ?? null
        }, [x, y])
        console.log(`${cell}: the first option ${testid} at (${Math.round(x)}, ${Math.round(y)}) resolves to ${topHit}`)
        expect.soft(topHit, `${cell}: the point at the row's right end resolves to that row`).toBe(testid)
        if (size.touch) await page.touchscreen.tap(x, y)
        else await page.mouse.click(x, y)
        await expect(page.getByTestId('filter-value-step'), `${cell}: the tap at the row's right end opens its value step`).toBeVisible({ timeout: 3_000 })

        const scrollAfter = await page.evaluate(() => document.querySelector('.rp-tabpane.rp-tests')?.scrollTop ?? -1)
        expect(scrollAfter, `${cell}: the pane's scroll unmoved`).toBe(scrollBefore)
        const shot = test.info().outputPath(`tap-${theme}-${size.width}.png`)
        await page.screenshot({ path: shot })
        console.log(`${cell}: shot ${shot} (the value step the tap opened)`)
        clean(cell)
      })
    })
  }
}
