/**
 * ds-milestones-list (add-ui-page-anatomy, task 2.A1b): the Milestones
 * page on the List anatomy, below 1024 (R-U6, D4, D5, D9). The seeded
 * demo project carries an open and a released milestone; the mobile
 * project carries none (the empty state's cell).
 *
 *   no sideways scroll   at 390 and 820 the body's container reports
 *                        scrollWidth equal to clientWidth; no edge fade,
 *                        no pinned column, no table
 *   two-line rows        each milestone is a two-line TorListRow: the
 *                        name leads line 1 (the chevron before it:
 *                        every name at one x), the verdict, the
 *                        lifecycle word and the row menu follow; the
 *                        counts read on line 2 with their nouns and the
 *                        "manual" origin chip (manual milestones)
 *   the header           the h1, the count line under it ("2
 *                        milestones"), the actions in the header's
 *                        toolbar with "Show archived" an aria-pressed
 *                        toggle and Re-derive a bare trigger, the tabs
 *                        under the header, the one-sentence description
 *                        whole at 820 (no "?" trigger: it fits 72ch)
 *   the re-derive panel  in the page flow under the tabs, never inside
 *                        the toolbar: the h1 keeps Test runs' y with the
 *                        panel open, at 1440 and at 390
 *   the dates            a four-digit year on the counts line's date
 *   the row menu         one open at a time, and still open 500ms after
 *                        a switch (the fading row's deferred close
 *                        never takes the new one down)
 *   the archived toggle  an archived milestone (created here, cleaned
 *                        up) stays out of the list until the toggle is
 *                        pressed; the pressed state rides aria-pressed
 *   the empty state      the mobile project shows one TorEmptyState ("No
 *                        milestones yet") under the count "0 milestones"
 *
 * The API writes are scoped to one milestone this journey creates and
 * deletes; the journeys that read the demo milestones never race it
 * (the archived row stays out of their default view).
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const VW = { phone: 390, tablet: 820 }

/** R-U6: the body's container holds its content, nothing crosses the
 *  viewport's right edge, and no fade or pin renders */
async function assertNoSidewaysScroll(page: Page, where: string) {
  const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(docSW, `${where}: documentElement.scrollWidth`).toBeLessThanOrEqual(page.viewportSize()!.width)
  const m = await page.evaluate(() => {
    const wrap = document.querySelector('[data-testid="milestones-table"]')
    return {
      sw: wrap?.scrollWidth ?? null,
      cw: wrap?.clientWidth ?? null,
      fade: !!document.querySelector('[data-fade], [data-scroll]'),
      pin: document.querySelectorAll('.pin, .pin-1, .pin-last').length,
      sticky: Array.from(document.querySelectorAll('*')).filter((el) => getComputedStyle(el).position === 'sticky').length,
    }
  })
  expect(m.sw, `${where}: the body's container scrollWidth`).toBe(m.cw)
  expect(m.fade, `${where}: no edge fade`).toBe(false)
  expect(m.pin, `${where}: no pinned column`).toBe(0)
  expect(m.sticky, `${where}: no sticky cell`).toBe(0)
}

for (const [tier, width] of Object.entries(VW)) {
  test(`the Milestones page at ${width} (${tier}): the List anatomy, two-line rows, no sideways scroll`, async ({ browser, clean }) => {
    const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
    const context = await browser.newContext({ baseURL, viewport: { width, height: width === 390 ? 844 : 1180 }, hasTouch: width === 390, isMobile: width === 390 })
    const page = await context.newPage()
    await page.goto(`/projects/${PROJECT}/milestones`)
    await appReady(page)
    await page.waitForSelector('[data-testid="milestones-table"]')
    await page.waitForTimeout(400)

    // the header: one h1, the count line under it, the actions in the
    // toolbar, "Show archived" an aria-pressed toggle, the tabs under
    const h1 = page.locator('[data-testid="milestones-view"] h1')
    await expect(h1).toHaveText('Milestones')
    const count = page.getByTestId('tor-page-header-count')
    await expect(count).toContainText('2 milestones')
    const hb = await h1.boundingBox()
    const cb = await count.boundingBox()
    expect(hb && cb && cb.y > hb.y + hb.height - 1, 'the count line sits under the title').toBe(true)
    const toggle = page.getByTestId('milestones-show-archived')
    await expect(toggle).toHaveAttribute('aria-pressed', 'false')
    await expect(page.locator('[role="toolbar"] [data-testid="milestones-show-archived"]')).toBeVisible()
    await expect(page.locator('[role="toolbar"] [data-testid="milestone-create-toggle"]')).toBeVisible()
    await expect(page.locator('[role="toolbar"] [data-testid="rederive-toggle"]')).toHaveAttribute('aria-expanded', 'false')
    const head = await page.locator('[data-testid="milestones-view"] > header.tor-page-header').boundingBox()
    const tabs = await page.getByRole('tablist').boundingBox()
    expect(head && tabs && tabs.y >= head.y + head.height - 1, 'the tabs sit under the header').toBe(true)
    // the description fits the primitive's 72ch WHOLE at 820 (the opus UI
    // review's P1-4: no "?" trigger; at 390 the clamp is the guard)
    if (width === 820) await expect(page.getByTestId('tor-page-header-desc-more')).toHaveCount(0)

    // the rows: two-line TorListRow, the name leading line 1, the
    // counts on line 2
    await assertNoSidewaysScroll(page, `${width}`)
    await expect(page.locator('[data-testid="milestones-table"] table')).toHaveCount(0)
    const rows = page.locator('[data-testid="milestones-table"] ul > li.tor-list-row')
    await expect(rows).toHaveCount(2)
    const sprint = page.locator('[data-testid="milestone-row-Sprint 43"]')
    await expect(sprint).toHaveClass(/is-two-line/)
    await expect(sprint).toHaveClass(/tor-list-row-sep/)
    // line 1 in visual order: the chevron and the name, the verdict, the
    // lifecycle word, the ⋮ (the names start at one x: the chevron is a
    // fixed 24px)
    const line1 = await sprint.locator(':scope > .tor-list-row-line').first().evaluate((el) =>
      Array.from(el.children).map((c) => c.className.split(' ').find((x) => /^tor-list-row-(title|status|meta|counts|actions)$/.test(x))))
    expect(line1, 'line 1: title, status, meta, actions').toEqual(['tor-list-row-title', 'tor-list-row-status', 'tor-list-row-meta', 'tor-list-row-actions'])
    const names = await rows.evaluateAll((els) =>
      els.map((r) => {
        const name = r.querySelector('.tor-list-row-title .name')
        return name ? Math.round(name.getBoundingClientRect().left) : null
      }))
    expect(names.every((n) => n !== null && n > 0), `every row names its title (${names.join(',')})`).toBe(true)
    expect(new Set(names).size, 'every name starts at one x').toBe(1)
    await expect(sprint.locator('.tor-list-row-status [data-testid="milestone-verdict-Sprint 43"]')).toContainText('passed')
    await expect(sprint.locator('.tor-list-row-title .name')).toHaveText('Sprint 43')
    await expect(sprint.locator('.tor-list-row-meta .statusword')).toHaveText('open')
    await expect(sprint.locator('.tor-list-row-actions [data-testid="milestone-menu-Sprint 43"]')).toBeVisible()
    const counts = sprint.locator('.tor-list-row-counts')
    await expect(counts).toContainText('1 run')
    await expect(counts).toContainText('0 open defects')
    // the manual origin chip rides line 2 (the seed's milestones are the
    // operator path: origin manual); the date carries a four-digit year
    await expect(counts.locator('.origin')).toHaveText('manual')
    if (width === 820) await expect(counts.locator('.datestamp')).toContainText(/\b20\d{2}\b/)
    const lines = await sprint.locator(':scope > .tor-list-row-line').count()
    expect(lines, 'the row has two lines').toBe(2)
    // every row stays inside the viewport's right edge (no clipped cell)
    for (const row of await rows.all()) {
      const b = await row.boundingBox()
      expect(b && b.x + b.width <= width + 1, 'the row ends inside the viewport').toBe(true)
    }

    // the row menu still opens from the two-line row (teleported, in
    // the viewport), one at a time and STILL open after the other row's
    // exit fade (the fading row's deferred close never takes it down),
    // and its verb arms the strip in place under the row
    await page.getByTestId('milestone-menu-Sprint 43').click()
    const menu = page.getByRole('menu', { name: 'Milestone actions' })
    await expect(menu).toBeVisible()
    await expect(menu.getByRole('menuitem', { name: 'Release…' })).toBeVisible()
    await page.getByTestId('milestone-menu-Release 1.3').click()
    await expect(page.getByTestId('milestone-menu-Sprint 43')).toHaveAttribute('aria-expanded', 'false')
    await expect(page.getByTestId('milestone-menu-Release 1.3')).toHaveAttribute('aria-expanded', 'true')
    await page.waitForTimeout(500)
    await expect(page.getByTestId('milestone-menu-Release 1.3')).toHaveAttribute('aria-expanded', 'true')
    await expect(page.locator('.tor-pop[role="menu"]:not(.tor-pop-closing)')).toHaveCount(1)
    await page.keyboard.press('Escape')
    await expect(page.getByTestId('milestone-menu-Release 1.3')).toHaveAttribute('aria-expanded', 'false')
    await expect(menu).toBeHidden()

    // the census expand opens in place, and still nothing scrolls sideways
    await page.getByTestId('milestone-expand-Sprint 43').click()
    await expect(page.getByTestId('milestone-census')).toBeVisible()
    await page.waitForTimeout(600)
    await assertNoSidewaysScroll(page, `${width}, the census open`)
    clean(`the Milestones page at ${width} on the List anatomy`)
    await context.close()
  })
}

test('"Show archived" lets an archived milestone into the list: aria-pressed rides the state', async ({ page, clean }) => {
  const msName = `ds-archived-${Date.now()}`
  const created = await page.request.post(`/api/v1/projects/${PROJECT}/milestones`, { data: { name: msName, kind: 'milestone' } })
  expect(created.ok()).toBeTruthy()
  const msId = (await created.json()).data.id as string
  const archived = await page.request.patch(`/api/v1/projects/${PROJECT}/milestones/${encodeURIComponent(msId)}`, { data: { status: 'archived' } })
  expect(archived.ok()).toBeTruthy()
  try {
    await page.goto(`/projects/${PROJECT}/milestones`)
    await appReady(page)
    await page.waitForSelector('[data-testid="milestones-table"]')
    const toggle = page.getByTestId('milestones-show-archived')
    // out by default: the count says three, the list and the badge say two
    await expect(page.getByTestId('tor-page-header-count')).toContainText('3 milestones')
    await expect(page.locator(`[data-testid="milestone-row-${msName}"]`)).toHaveCount(0)
    await expect(page.getByTestId('milestones-tab-list')).toContainText('2')
    await toggle.click()
    await expect(toggle).toHaveAttribute('aria-pressed', 'true')
    await expect(page.locator(`[data-testid="milestone-row-${msName}"]`)).toBeVisible()
    await expect(page.getByTestId('milestones-tab-list')).toContainText('3')
    await toggle.click()
    await expect(toggle).toHaveAttribute('aria-pressed', 'false')
    await expect(page.locator(`[data-testid="milestone-row-${msName}"]`)).toHaveCount(0)
    clean('"Show archived" is an aria-pressed toggle over the list')
  } finally {
    const del = await page.request.delete(`/api/v1/projects/${PROJECT}/milestones/${encodeURIComponent(msId)}`)
    expect([200, 204, 409]).toContain(del.status())
  }
})

test('a project with no milestone shows the one TorEmptyState under the count "0 milestones"', async ({ page, clean }) => {
  await page.goto('/projects/mobile/milestones')
  await appReady(page)
  await expect(page.getByTestId('tor-page-header-count')).toContainText('0 milestones')
  await expect(page.locator('[data-testid="milestones-table"]')).toHaveCount(0)
  await expect(page.locator('.state-title')).toHaveCount(1)
  await expect(page.getByTestId('milestones-empty')).toContainText('No milestones yet')
  // the empty state's verb opens the create form (the state says what to do next)
  await page.getByTestId('milestones-empty-create').click()
  await expect(page.getByTestId('milestone-create-form')).toBeVisible()
  clean('the empty Milestones page is the state ladder\'s empty rung')
})

/** the fix round (the opus UI review's P1-1 and P1-4): the Re-derive
 *  panel is in the page flow under the tabs, so the h1 keeps its y with
 *  the panel open, at the desktop and at the phone; the one-sentence
 *  description fits whole at 1440; the dry run runs from the page flow */
for (const width of [1440, 390]) {
  test(`the h1 keeps its y with the Re-derive panel open at ${width} (the panel is in the page flow, never in the toolbar); the description fits whole`, async ({ browser, clean }) => {
    const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
    const context = await browser.newContext({ baseURL, viewport: { width, height: width === 390 ? 844 : 900 }, hasTouch: width === 390, isMobile: width === 390 })
    const page = await context.newPage()
    const failures: string[] = []
    page.on('response', (r) => { if (r.status() >= 400) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`) })
    page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
    const h1y = async () => Math.round((await page.locator('[data-testid="milestones-view"] h1').boundingBox())!.y)
    await page.goto(`/projects/${PROJECT}/milestones`)
    await appReady(page)
    await page.waitForSelector('[data-testid="milestones-table"]')
    await page.waitForTimeout(400)
    const closedY = await h1y()
    // the description: one sentence, whole (no "?" trigger at the wide
    // tier; at 390 the clamp is the guard doing its job)
    await expect(page.locator('.tor-page-header-desc')).toHaveText('Group test runs into releases and iterations; verdicts freeze at release.')
    if (width === 1440) await expect(page.getByTestId('tor-page-header-desc-more')).toHaveCount(0)
    // open the panel: the trigger says so, the body is under the tabs and
    // NOT inside the toolbar
    const trigger = page.getByTestId('rederive-toggle')
    await expect(page.locator('[role="toolbar"] [data-testid="rederive-toggle"]')).toBeVisible()
    await trigger.click()
    await expect(trigger).toHaveAttribute('aria-expanded', 'true')
    const panel = page.getByTestId('rederive-body')
    await expect(panel).toBeVisible()
    expect(await panel.evaluate((el) => !!el.closest('[role="toolbar"]')), 'the panel is not inside the toolbar').toBe(false)
    expect(await panel.evaluate((el) => el.previousElementSibling?.getAttribute('role')), 'the panel follows the tablist').toBe('tablist')
    const tabs = await page.getByRole('tablist').boundingBox()
    const pb = await panel.boundingBox()
    expect(tabs && pb && pb.y >= tabs.y, 'the panel sits under the tabs').toBe(true)
    // the h1 did not move
    await page.waitForTimeout(200)
    const openY = await h1y()
    expect(openY, `the h1's y with the panel open (${openY}) is its y closed (${closedY})`).toBe(closedY)
    // the actions stay one cluster: three triggers, and at the desktop
    // one row
    await expect(page.locator('[role="toolbar"] > *')).toHaveCount(3)
    if (width === 1440) {
      const tops = await page.locator('[role="toolbar"] button').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().top)))
      expect(new Set(tops).size, `the three actions share one row (${tops.join(',')})`).toBe(1)
    }
    // nothing crosses the viewport's right edge with the panel open
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width)
    // the dry run runs from the page flow
    await page.getByTestId('rederive-preview').click()
    await expect(page.getByTestId('rederive-preview-result')).toBeVisible()
    await page.waitForTimeout(200)
    expect(await h1y(), 'the h1 keeps its y with the dry run shown').toBe(closedY)
    // close: the body leaves, the trigger says so, the h1 never moved
    await trigger.click()
    await expect(panel).toHaveCount(0)
    await expect(trigger).toHaveAttribute('aria-expanded', 'false')
    expect(await h1y()).toBe(closedY)
    expect(failures, `${width}: zero failed fetches`).toEqual([])
    clean(`the Re-derive panel at ${width}`)
    await context.close()
  })
}
