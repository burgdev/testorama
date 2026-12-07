/**
 * ds-runs-floors (openspec unify-defects-runs-anatomy, zone R: P13's last
 * clause, design 6's R4): what only a real layout can say about the
 * reference's own header.
 *
 *  at 390 on a touch screen (hasTouch, a coarse pointer) the EFFECTIVE hit
 *  box of the live pill, the refresh and the Group by trigger is at least
 *  44px in both directions: an `elementFromPoint` probe walks out from the
 *  control's centre while the point still resolves to the control (its own
 *  box or its `.tor-hit` pseudo). The reference's header controls were 32px
 *  with no hit pseudo on a coarse pointer (the survey's R4: the live pill
 *  97x32, the refresh 32x32, the Group by trigger 123x32).
 *
 * Read-only on the shared seed.
 */
import { expect, type Browser, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const BASE = () => process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

async function phone(browser: Browser): Promise<Page> {
  const context = await browser.newContext({
    baseURL: BASE(),
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  return context.newPage()
}

/** the floors journey's own probe: from the centre, 1px each way while
 *  elementFromPoint stays inside the control */
async function hitBox(page: Page, sel: string): Promise<{ w: number; h: number; sel: string }> {
  return page.evaluate((s) => {
    const el = document.querySelector<HTMLElement>(s)
    if (!el) return { w: -1, h: -1, sel: s }
    el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    const r = el.getBoundingClientRect()
    const cx = Math.round(r.left + r.width / 2)
    const cy = Math.round(r.top + r.height / 2)
    const inside = (x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    const walk = (dx: number, dy: number) => {
      let n = 0
      while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    if (!inside(cx, cy)) return { w: 0, h: 0, sel: s }
    return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1, sel: s }
  }, sel)
}

test('P13 (zone R): at 390 on a touch screen the live pill, the refresh and the Group by trigger measure 44 by 44', async ({ browser }) => {
  const page = await phone(browser)
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await expect(page.getByTestId('manual-refresh')).toBeVisible()
  const boxes: { w: number; h: number; sel: string }[] = []
  for (const s of ['[data-testid="live-auto"]', '[data-testid="manual-refresh"]', '[data-testid="group-by-add"]']) {
    boxes.push(await hitBox(page, s))
  }
  const small = boxes.filter((b) => b.w < 44 || b.h < 44).map((b) => `${b.sel}: ${b.w}x${b.h}`)
  expect(small, 'header controls whose effective hit box is under 44 by 44').toEqual([])
  await page.context().close()
})
