/**
 * ds-defects-floors (openspec unify-defects-runs-anatomy, the mobile wave's
 * live pins): what only a real layout can say.
 *
 *  P5  at 390 no text run inside the registry's list renders under the
 *      12px content floor (the registry reads the app scale, Q1/M2).
 *  P6  at 390 on a touch screen (hasTouch, a coarse pointer) the
 *      EFFECTIVE hit box of every listed registry control is at least
 *      44px in both directions: an `elementFromPoint` probe walks out
 *      from the control's centre while the point still resolves to the
 *      control (its own box or its `.tor-hit` pseudo), so a neighbour's
 *      band, a clipping scroller or a later sibling painting over it all
 *      shrink the measure, as a finger would find them.
 *  P7  at 390 the chip strip's hit areas are not clipped (20px above and
 *      below the first and last visible chip's centre resolve to that
 *      chip), and the strip's `data-scroll` reads `start` while it
 *      overflows and `none` where every chip fits (1440's wide pane).
 *
 * THE FIX ROUND (the code review and the UI review of the same commit, and
 * the master's ruling that the 44px touch floor is a law for every registry
 * control):
 *
 *  P6+  the one menu trigger, the group rows' toggle (F3), and on the
 *      sheet the bar's back and pager, the header's primary verb and its
 *      menu trigger, the triage strip's verbs join P6's list.
 *  P0-1 in selection mode at 390 every row's checkbox sits on line 1,
 *      over the state icon, and never crosses the title: at zero, one and
 *      two selected (the overlay was centred on the whole row and landed
 *      on the title).
 *  P0-2 at 390, 360 and 820 the sheet's header more menu opens INSIDE the
 *      viewport (its list's left edge at or right of 0, its right edge
 *      inside), Change state expanded too (it hung 40px off the left edge).
 *
 * The seed ships suggestions only: the sheet's pins confirm ONE suggestion
 * through the API first (the created defect is legitimate seed state for
 * every later run, as mobileDefectsComments does). The selection mode is
 * left with Done.
 */
import { expect, type Browser, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const BASE = () => process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

async function phone(browser: Browser, width = 390): Promise<Page> {
  const context = await browser.newContext({
    baseURL: BASE(),
    viewport: { width, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce', // the sheet's slide is off: the probe reads a settled layout
  })
  return context.newPage()
}

async function openRegistry(page: Page) {
  await page.goto('/projects/demo/defects')
  await appReady(page)
  await expect(page.getByTestId('defect-list')).toBeVisible()
  await expect(page.locator('[data-testid="registry-list"] [role="treeitem"]').first()).toBeVisible()
}

/** the effective hit box of `sel`'s first match: from its centre, walk
 *  each way while elementFromPoint stays inside the control. A fractional
 *  edge (a 44px box at x225.5) costs no pixel: the walk runs from the floored
 *  AND the ceiled centre and keeps the wider reach */
async function hitBox(page: Page, sel: string, nth = 0): Promise<{ w: number; h: number; sel: string }> {
  return page.evaluate(
    ([s, i]) => {
      const el = document.querySelectorAll<HTMLElement>(s as string)[i as number]
      if (!el) return { w: -1, h: -1, sel: s as string }
      el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
      const r = el.getBoundingClientRect()
      const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
      const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
      const inside = (x: number, y: number) => {
        const hit = document.elementFromPoint(x, y)
        return !!hit && (hit === el || el.contains(hit))
      }
      const walk = (dx: number, dy: number, cx: number, cy: number) => {
        let n = 0
        while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      let w = 0
      let h = 0
      let centred = false
      for (const cx of cxs) {
        for (const cy of cys) {
          if (!inside(cx, cy)) continue
          centred = true
          w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
          h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
        }
      }
      if (!centred) return { w: 0, h: 0, sel: `${s as string}[${i as number}]` }
      return { w, h, sel: `${s as string}[${i as number}]` }
    },
    [sel, nth] as const,
  )
}

test('P5: at 390 no text run inside the registry list renders under 12px', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const under = await page.evaluate(() => {
    const list = document.querySelector('[data-testid="registry-list"]')!
    const out: string[] = []
    const tw = document.createTreeWalker(list, NodeFilter.SHOW_TEXT)
    for (let n = tw.nextNode(); n; n = tw.nextNode()) {
      const text = n.textContent!.trim()
      const host = n.parentElement
      if (!text || !host) continue
      const cs = getComputedStyle(host)
      if (cs.display === 'none' || cs.visibility === 'hidden' || host.closest('[aria-hidden="true"]')) continue
      if (parseFloat(cs.fontSize) < 12) out.push(`${cs.fontSize} "${text.slice(0, 30)}" .${host.className}`)
    }
    return out
  })
  expect(under, 'text runs under the 12px floor inside the registry list').toEqual([])
  await page.context().close()
})

/** the seed ships suggestions only: confirm the first one ONCE so a real
 *  defect's sheet exists (idempotent: a later run finds the open defect) */
async function ensureOpenDefect(page: Page): Promise<void> {
  const open = await (await page.request.get('/api/v1/projects/demo/defects?limit=1&state=open')).json()
  if ((open?.page?.total ?? 0) > 0) return
  const queue = await (await page.request.get('/api/v1/projects/demo/triage/queue?limit=1')).json()
  const sug = queue?.data?.[0]
  if (!sug) return
  const confirmed = await page.request.post(`/api/v1/projects/demo/triage/queue/${sug.id}/confirm`, { data: {} })
  expect(confirmed.ok(), 'the gate confirms one suggestion so a real defect exists').toBeTruthy()
}

test('P6: at 390 on a touch screen every registry control\'s effective hit box is 44 by 44', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const sels = [
    '[data-testid="registry-sort"]',
    '[data-testid="registry-group"]',
    '[data-testid="registry-category"]',
    '[data-testid="registry-override"]',
    '[data-testid="registry-refresh"]',
    '[data-testid="custom-patterns-toggle"]',
    // the select-all's label is the target (the 13px checkbox alone is
    // no target on a phone: the label stands 44 wide, M3)
    '.rl-quick label.rl-bulk',
    // the fix round (the master's ruling): the one menu trigger stands 44 square
    '[data-testid="registry-menu"]',
  ]
  const boxes = [] as { w: number; h: number; sel: string }[]
  for (const s of sels) boxes.push(await hitBox(page, s))
  const chips = await page.locator('[data-testid="registry-chips"] [data-testid^="status-"]').count()
  expect(chips, 'the chip strip renders its chips').toBeGreaterThan(1)
  for (let i = 0; i < chips; i++) boxes.push(await hitBox(page, '[data-testid="registry-chips"] [data-testid^="status-"]', i))
  // F3 (the code review): the group rows' toggle, under a grouping (the
  // group heads render only grouped)
  await page.getByTestId('registry-group').click()
  await page.locator('[data-testid="registry-group-status"]').click()
  await expect(page.locator('[data-testid^="registry-group-row-"]').first()).toBeVisible()
  await page.waitForTimeout(250) // the menu's exit fade
  const toggles = await page.locator('[data-testid^="registry-group-row-"]').count()
  expect(toggles, 'the grouping renders its group heads').toBeGreaterThan(0)
  for (let i = 0; i < toggles; i++) boxes.push(await hitBox(page, '[data-testid^="registry-group-row-"]', i))
  // the bulk bar: Select enters the selection mode (the bar renders from
  // zero selected); Done leaves it
  await page.getByTestId('registry-select').click()
  await expect(page.getByTestId('bulk-bar')).toBeVisible()
  const btns = await page.locator('.bulkbar .btn').count()
  expect(btns, 'the bulk bar renders its verbs').toBeGreaterThan(1)
  for (let i = 0; i < btns; i++) boxes.push(await hitBox(page, '.bulkbar .btn', i))
  // THE SHEET'S OWN CONTROLS (the master's ruling of the fix round): on a
  // real defect's sheet the bar's back and pager verbs, the header's primary
  // verb and its menu trigger; on a suggestion's the triage strip's verbs
  await page.getByTestId('bulk-done').click()
  await ensureOpenDefect(page)
  await openRegistry(page)
  await page.locator('[data-testid="registry-list"] [data-defect] .dopen').first().click()
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await page.waitForTimeout(400) // the sheet's enter motion
  for (const s of [
    '[data-testid="detail-sheet-back"]',
    '[data-testid="defect-prev"]',
    '[data-testid="defect-next"]',
    '[data-testid="defect-standalone"]',
    '.dactions .btn.primary',
    '[data-testid="defect-more-menu"] > summary',
  ]) {
    boxes.push(await hitBox(page, s))
  }
  await page.getByTestId('detail-sheet-back').click()
  await expect(page.getByTestId('detail-sheet')).toBeHidden()
  await page.locator('[data-testid="registry-list"] [data-suggestion] .dopen').first().click()
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await page.waitForTimeout(400) // the sheet's enter motion
  for (const s of ['[data-testid="triage-confirm"]', '[data-testid="triage-dismiss"]']) boxes.push(await hitBox(page, s))
  const small = boxes.filter((b) => b.w < 44 || b.h < 44).map((b) => `${b.sel}: ${b.w}x${b.h}`)
  expect(small, 'controls whose effective hit box is under 44 by 44').toEqual([])
  await page.context().close()
})

test('P0-1 (the UI review): in selection mode at 390 every row\'s checkbox sits on line 1, over the state icon, and never crosses the title: at zero, one and two selected', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  await page.getByTestId('registry-select').click()
  await expect(page.getByTestId('bulk-bar')).toBeVisible()
  const measure = () =>
    page.evaluate(() => {
      const out: string[] = []
      const list = document.querySelector('[data-testid="registry-list"]')!
      for (const li of [...list.querySelectorAll<HTMLElement>('li.reg-row.flat')]) {
        li.scrollIntoView({ block: 'center' })
        const input = li.querySelector<HTMLInputElement>('input[type="checkbox"]')
        const icon = li.querySelector<HTMLElement>('.sicon')
        const title = li.querySelector<HTMLElement>('.dname')
        if (!input || !icon || !title) {
          out.push(`${li.dataset.rowId}: no checkbox, icon or title`)
          continue
        }
        const box = input.getBoundingClientRect()
        const ic = icon.getBoundingClientRect()
        const ti = title.getBoundingClientRect()
        const crosses = box.bottom > ti.top + 0.5 && box.top < ti.bottom - 0.5 && box.right > ti.left + 0.5
        const onIcon =
          box.top >= ic.top - 3 && box.bottom <= ic.bottom + 3 && Math.abs((box.left + box.right) / 2 - (ic.left + ic.right) / 2) <= 3
        if (crosses || !onIcon) {
          out.push(
            `${li.dataset.rowId}: checkbox y${box.top.toFixed(1)}..${box.bottom.toFixed(1)} x${box.left.toFixed(1)}..${box.right.toFixed(1)}; ` +
              `icon y${ic.top.toFixed(1)}..${ic.bottom.toFixed(1)} x${ic.left.toFixed(1)}..${ic.right.toFixed(1)}; ` +
              `title y${ti.top.toFixed(1)}..${ti.bottom.toFixed(1)}; row ${li.getBoundingClientRect().height.toFixed(0)}px`,
          )
        }
      }
      return out
    })
  expect(await measure(), 'at zero selected').toEqual([])
  const boxes = page.locator('[data-testid="registry-list"] li.reg-row.flat input[type="checkbox"]')
  await boxes.nth(0).check({ force: true })
  await expect(page.getByTestId('bulk-bar')).toContainText('1 selected')
  expect(await measure(), 'at one selected').toEqual([])
  await boxes.nth(1).check({ force: true })
  await expect(page.getByTestId('bulk-bar')).toContainText('2 selected')
  expect(await measure(), 'at two selected').toEqual([])
  await page.getByTestId('bulk-done').click()
  await page.context().close()
})

for (const width of [390, 360, 820]) {
  test(`P0-2 (the UI review): at ${width} the sheet's header more menu opens INSIDE the viewport, Change state expanded too`, async ({ browser }) => {
    const page = await phone(browser, width)
    await ensureOpenDefect(page)
    await openRegistry(page)
    await page.locator('[data-testid="registry-list"] [data-defect] .dopen').first().click()
    await expect(page.getByTestId('detail-sheet')).toBeVisible()
    const menu = page.getByTestId('defect-more-menu')
    await menu.locator('summary').click()
    await expect(menu.locator('.dmenu-list')).toBeVisible()
    const edges = () =>
      page.evaluate(() => {
        const r = document.querySelector('[data-testid="defect-more-menu"] .dmenu-list')!.getBoundingClientRect()
        return { left: r.left, right: r.right, vw: innerWidth }
      })
    const list = await edges()
    expect(list.left, `the menu's left edge is at or right of 0 (got ${list.left.toFixed(1)})`).toBeGreaterThanOrEqual(0)
    expect(list.right, `the menu's right edge is inside the viewport (got ${list.right.toFixed(1)} of ${list.vw})`).toBeLessThanOrEqual(list.vw + 0.5)
    // Change state expanded: its moves ride the same list, inside the viewport
    await page.getByTestId('change-state-menu').click()
    await expect(page.locator('[data-testid^="action-"]').first()).toBeVisible()
    const sub = await edges()
    expect(sub.left, `with Change state open, the list's left edge is at or right of 0 (got ${sub.left.toFixed(1)})`).toBeGreaterThanOrEqual(0)
    expect(sub.right, 'with Change state open, the right edge is inside the viewport').toBeLessThanOrEqual(sub.vw + 0.5)
    await page.context().close()
  })
}

test('P7: the chip strip never clips its chips\' hit areas, and it fades only while it overflows', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const strip = page.getByTestId('registry-chips')
  await expect(strip).toHaveAttribute('data-scroll', 'start')
  const probe = await page.evaluate(() => {
    const row = document.querySelector<HTMLElement>('[data-testid="registry-chips"]')!
    const rr = row.getBoundingClientRect()
    const chips = [...row.querySelectorAll<HTMLElement>('[data-testid^="status-"]')].filter((c) => {
      const r = c.getBoundingClientRect()
      return r.right <= rr.right + 0.5 && r.left >= rr.left - 0.5
    })
    const out: string[] = []
    for (const c of [chips[0]!, chips[chips.length - 1]!]) {
      const r = c.getBoundingClientRect()
      const cx = r.left + r.width / 2
      const cy = r.top + r.height / 2
      for (const dy of [-20, 20]) {
        const hit = document.elementFromPoint(cx, cy + dy)
        if (!(hit === c || (hit && c.contains(hit)))) out.push(`${c.dataset.testid} at dy ${dy} resolved to ${hit?.tagName}.${hit?.className}`)
      }
    }
    return { visible: chips.length, misses: out }
  })
  expect(probe.visible, 'visible chips in the strip').toBeGreaterThan(0)
  expect(probe.misses, 'the strip clips no chip\'s hit band').toEqual([])
  await page.context().close()

  // 1440: the wide pane fits every chip, no fade
  const context = await browser.newContext({ baseURL: BASE(), viewport: { width: 1440, height: 900 } })
  const wide = await context.newPage()
  await openRegistry(wide)
  await expect(wide.getByTestId('registry-chips')).toHaveAttribute('data-scroll', 'none')
  await context.close()
})
