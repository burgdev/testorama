/**
 * Lists at 390 (fable Block 0 R5, §4 gates + D3): the list surfaces
 * keep their tables — they scroll inside [data-scroll] scrollers with
 * edge fades, pin the identity column, and collapse the toolbars'
 * secondary actions behind the ⋯ More at compact.
 *
 * RE-READ for the page anatomy (openspec add-ui-page-anatomy, lane A1,
 * task 2.A1): TEST RUNS, the List master, LEFT the scroll-fade family.
 * Below 1024 its table is two-line TorListRow rows (D4 / R-U6): no
 * table, no scroller, no pinned column, no fade, and the document gate
 * holds with nothing to contain. Milestones (lane A1b) and Storage
 * (lane F) keep the scroll-fade posture until their own lanes, which
 * re-read their blocks here in their commits (the straddler's one
 * owner at a time: A1's edit touches the Test runs block alone).
 *
 * This is the lane's Playwright leg of THE MOBILE LAW gates:
 *   §4.3  document.documentElement.scrollWidth <= 390 AND no element
 *         crossing the viewport's right edge except inside a
 *         [data-scroll] scroll-fade container (testruns measured 850
 *         before the lane — contain: paint closes the leak)
 *   §2.3  the fade actually renders on the edge that holds more (the
 *         B0-07 lesson: assert the computed mask, not just the state)
 *         and the pinned identity stays at the scroller's left edge
 *         while the row scrolls under it (§2.6)
 *   §2.4  the compact ⋯ toolbar: primary actions inline, secondary in
 *         the menu, a menu verb still drives the URL (?show=hidden)
 *
 * A dedicated touch context (the fixture's `clean` guard is bound to
 * the fixture page — the guard below mirrors helpers.ts, the nav.e2e
 * precedent). Milestones need data to scroll: the journey seed has
 * none, so the journey creates one via the API (the dashboards
 * journeys' create-and-clean pattern).
 *
 * Milestones is the exception since add-ui-page-anatomy task 2.A1b (R-U6):
 * on the List anatomy its body below 1024 is the two-line rows, no
 * scroller, no fade, no pinned column; its block asserts that form.
 */
import { test, expect } from './helpers'
import type { Page } from '@playwright/test'

const VW = 390

/** §4.3: the document never grows a horizontal scrollbar, and nothing
 *  escapes the viewport except inside a [data-scroll] scroller */
async function assertScrollGate(page: Page, where: string) {
  const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(docSW, `${where}: documentElement.scrollWidth <= ${VW}`).toBeLessThanOrEqual(VW)
  const escapers = await page.evaluate((vw) => {
    const out: string[] = []
    for (const el of document.querySelectorAll('*')) {
      const b = el.getBoundingClientRect()
      if (b.width > 0 && b.right > vw + 1 && !el.closest('[data-scroll]')) {
        out.push(`${el.tagName.toLowerCase()}.${String(el.className).split(' ')[0]}→${Math.round(b.right)}`)
        if (out.length >= 5) break
      }
    }
    return out
  }, VW)
  expect(escapers, `${where}: no element crosses the right edge outside [data-scroll]`).toEqual([])
}

/** the scroller fades the edge that holds more and pins the identity
 * column while the row scrolls away under it.
 *
 * THE AFFORDANCE LAW (B0R2-02 + the listsMobile §2.3 gate): the
 * tables paint the right-edge fade as an ::after OVERLAY on the wrap
 * keyed data-fade (the old mask revealed the same-colored pane
 * background and measured flat at scroll-0); where a surface still
 * uses the mask family, the gradient must point `to left` so the
 * RIGHT edge dissolves. Both assert the edge that HOLDS MORE. */
async function assertScrollFade(page: Page, where: string, scrollerSel: string, pinSelector: string) {
  const scroller = page.locator(scrollerSel)
  await expect(scroller, `${where}: the table scroller renders`).toBeVisible()
  const state = await scroller.evaluate((el) => el.getAttribute('data-scroll'))
  expect(['start', 'middle'], `${where}: the table overflows (state=${state})`).toContain(state)
  // the fade RENDERS (B0-07 + B0R2-02): the overlay family paints the
  // pane color over the scrolled right edge; the mask family's
  // gradient points `to left` — either way the RIGHT edge dissolves
  const affordance = await scroller.evaluate((el) => {
    const host = el.closest('[data-fade]')
    if (host && host.getAttribute('data-fade') === 'right') {
      const after = getComputedStyle(host, '::after')
      return `overlay:${after.backgroundImage}:${after.content}`
    }
    return `mask:${getComputedStyle(el).maskImage || getComputedStyle(el).webkitMaskImage}`
  })
  expect(
    /overlay:.*to right/.test(affordance) || /mask:.*to left/.test(affordance),
    `${where}: the fade paints the edge that holds more (${affordance.slice(0, 60)})`,
  ).toBe(true)
  // §2.6: the identity column stays at the scroller's left edge
  await scroller.evaluate((el) => {
    el.scrollLeft = 220
  })
  await expect(page.locator(pinSelector).first()).toBeVisible()
  const pinned = await page.evaluate(
    ([sel, scSel]) => {
      const sc = document.querySelector(scSel!)
      const pin = document.querySelector(sel!)
      if (!sc || !pin) return null
      return { pinLeft: Math.round(pin.getBoundingClientRect().left), scLeft: Math.round(sc.getBoundingClientRect().left) }
    },
    [pinSelector, scrollerSel],
  )
  expect(pinned, `${where}: the pinned identity column exists`).not.toBeNull()
  expect(Math.abs(pinned!.pinLeft - pinned!.scLeft), `${where}: the identity column stays pinned at the scroller edge`).toBeLessThanOrEqual(2)
}

test('the list surfaces at 390: scroll-fade tables, pinned identity, ⋯ toolbars, the document gate', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({
    baseURL,
    viewport: { width: VW, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  const failures: string[] = []
  const page = await context.newPage()
  page.on('response', (r) => {
    if (r.status() >= 400) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('requestfailed', (r) => failures.push(`NETWORK ${r.method()} ${r.url()}`))
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))

  // ── TEST RUNS (the 850px offender this lane closed; add-ui-page-
 //    anatomy A1: below 1024 the two-line rows, never a sideways table:
 //    no [data-scroll] scroller, no pinned identity, no fade; the
 //    document gate holds with nothing to contain) ─────────────────────
  await page.goto('/projects/demo/testruns')
  await page.waitForSelector('[data-testid="testrun-list"]')
  await page.waitForTimeout(600) // the live SSE settles
  await assertScrollGate(page, 'testruns')
  await expect(page.locator('.testruns table'), 'testruns: no table below 1024').toHaveCount(0)
  await expect(page.locator('.testruns [data-scroll]'), 'testruns: no scroll-fade scroller').toHaveCount(0)
  await expect(page.locator('.testruns .pin'), 'testruns: no pinned identity column').toHaveCount(0)
  await expect(page.locator('.testruns [data-fade]'), 'testruns: no edge fade').toHaveCount(0)
  await expect(page.locator('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]').first(), 'testruns: the two-line rows').toHaveClass(/is-two-line/)

  // the compact toolbar (§2.4 + §2.5): Auto + refresh inline, the
  // secondary actions behind the ⋯, a menu verb drives the URL
  await expect(page.getByTestId('live-auto')).toBeVisible()
  await expect(page.getByTestId('manual-refresh')).toBeVisible()
  await expect(page.getByTestId('show-hidden')).toHaveCount(0)
  const more = page.getByTestId('testruns-toolbar-more')
  await expect(more).toBeVisible()
  await more.click()
  const menu = page.locator('.pop.menu')
  await expect(menu).toBeVisible()
  await expect(menu.getByTestId('more-csv')).toBeVisible()
  await menu.getByTestId('more-show-hidden').click()
  await expect(page).toHaveURL(/show=hidden/)
  await expect(menu).toHaveCount(0)
  // the toggle's state rides back into the menu (the check glyph)
  await more.click()
  await expect(menu.getByTestId('more-show-hidden').locator('.mi-check')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('.pop.menu')).toHaveCount(0)
  // the URL toggle OFF again (leave the seed as found)
  await more.click()
  await menu.getByTestId('more-show-hidden').click()
  await expect(page).not.toHaveURL(/show=hidden/)

  // ── TEST CASES (the surface is a LIST now, not a table: rows stack
  // vertically in .lscroll — no horizontal scroller to fade, no
  // pinned identity; the §2.4 compact ⋯ toolbar carries the verbs) ──
  await page.goto('/projects/demo/testcases')
  await page.waitForSelector('[data-testid="cases-list"]')
  await assertScrollGate(page, 'cases')
  await expect(page.getByTestId('cases-toolbar-more')).toBeVisible()

  // ── MILESTONES (the seed has none: create one, verify, clean up) ───────
  // Milestones is on the List anatomy (add-ui-page-anatomy, task 2.A1b,
  // R-U6): below 1024 its body is the <ul> of two-line TorListRow rows,
  // never a scroller. The fade and the pinned identity column the runs
  // and storage tables keep above are RETIRED here (the ledger's finding
  // 4: this block asserted them until the fix round).
  const msName = `r5-scroll-${Date.now()}`
  const created = await page.request.post('/api/v1/projects/demo/milestones', {
    data: { name: msName, kind: 'milestone' },
  })
  expect(created.ok()).toBeTruthy()
  const msId = (await created.json()).data.id as string
  try {
    await page.goto('/projects/demo/milestones')
    await page.waitForSelector('[data-testid="milestones-table"]')
    await assertScrollGate(page, 'milestones')
    await expect(page.locator('[data-testid="milestones-table"] table')).toHaveCount(0)
    await expect(page.locator('[data-testid="milestones-table"] .tscroll[data-scroll]')).toHaveCount(0)
    await expect(page.locator('[data-fade]')).toHaveCount(0)
    await expect(page.locator('.pin, .pin-1, .pin-last')).toHaveCount(0)
    const msRows = page.locator('[data-testid="milestones-table"] ul > li.tor-list-row')
    await expect(msRows.first()).toBeVisible()
    await expect(msRows.first()).toHaveClass(/is-two-line/)
    await expect(msRows.first().locator(':scope > .tor-list-row-line')).toHaveCount(2)
    // the body's container holds its content (no sideways scroll)
    const wrap = await page.locator('[data-testid="milestones-table"]').evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth }))
    expect(wrap.sw, 'milestones: the body container does not scroll sideways').toBe(wrap.cw)
    // the row ⋮ menu ESCAPES the contained scroller: TorPopover
    // teleports its panel into its own layer container
    // (`components/ui/TorPopover.vue`), so the last row's menu renders
    // in full at the viewport. The row menu is `TorPopover kind="menu"
    // label="Milestone actions"` (`components/milestones/MilestonesTable.vue`):
    // its panel carries `role="menu"` and that label, the rows are
    // `role="menuitem"` buttons. The old `.pop.menu.teleported` selector
    // named the hand-rolled teleport TorPopover replaced (the class is
    // gone with it; `.pop.menu` is the content's own class today).
    await page.getByTestId(`milestone-menu-${msName}`).click()
    const rowMenu = page.getByRole('menu', { name: 'Milestone actions' })
    await expect(rowMenu).toBeVisible()
    await expect(rowMenu.getByRole('menuitem', { name: 'Rename…' })).toBeVisible()
    const box = await rowMenu.boundingBox()
    expect(box, 'the teleported menu has a real box').toBeTruthy()
    expect(box!.y + box!.height).toBeLessThanOrEqual(844)
    await page.keyboard.press('Escape')
    await expect(rowMenu).toBeHidden()
  } finally {
    const del = await page.request.delete(`/api/v1/projects/demo/milestones/${encodeURIComponent(msId)}`)
    // a 409 (runs assigned) would also be fine for cleanup purposes
    expect([200, 204, 409]).toContain(del.status())
  }

  // ── STORAGE (§2.4: "the tor-nums table scroll-fade with a sticky
  //    first column") ─────────────────────────────────────────────────────
  await page.goto('/storage')
  await page.waitForSelector('.table-pane table')
  await assertScrollGate(page, 'storage')
  await assertScrollFade(page, 'storage', '.table-pane .tscroll[data-scroll]', '.table-pane tbody th[scope="row"]')

  expect(failures, 'lists at 390: zero failed fetches').toEqual([])
  await context.close()
})
