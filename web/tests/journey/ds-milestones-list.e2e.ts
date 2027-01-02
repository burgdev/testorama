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
 *                        lifecycle word (641 and up) and the row menu
 *                        follow; the counts read on line 2 with their
 *                        nouns and the "manual" origin chip (manual
 *                        milestones), at 640 and below after the word
 *                        (fix-filter-card-and-chrome-rest, C12 to C14
 *                        below)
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
 *
 * fix-narrow-tier-overflow (item 4, design 2 and design 5, P4.2) ADDS THE
 * 1024 CELL: (a) the wrap is the containing block of its rows' positioned
 * parts — on the tip the Actions head's screen-reader text (`span.tor-sr`,
 * absolutely positioned, its containing block the document's) rode the
 * overflowing table to its right edge and the document read 1080 in 1024 with
 * the demo's two names and 1228 with a 97-character name (the touch layout
 * viewport widened to it); now `documentElement.scrollWidth` equals
 * `innerWidth` at 1024 with a mouse and with touch, and the wrap alone
 * scrolls. (b) the tablet's floor: at 1024 touch the wide table's two
 * triggers (the expand verb and the row menu's) hit 44 by 44 — the house's
 * band and a 44 wide box — with the row's height a mouse's (53.9); at 1440
 * touch 44 by 44; at 1440 with a mouse 24 by 24; at 820 and 390 touch the
 * NARROW rows' two triggers hit 44 by 44 and paint 44 by 24
 * (fix-touch-floors lot 3: the title part lets its clip go). The journey's
 * world: one 97-character milestone, created here and deleted after. ON THE
 * TIP: the document 1080 and 1228; the verbs 24 by 24 at 1024 touch. THE
 * MUTANTS: m4-a the position dropped (1080 and 1228); m4-c the coarse block
 * dropped (24 by 24); m4-d the floor on a width line (1440 touch: 24 by
 * 24); m4-e the wide trigger's band dropped (44 by 24 at 1024 touch).
 *
 * refine-shell-and-tables lot 3 ADDS THE STATUS ROWS: every status in a row
 * of Milestones, its open census and Unassigned runs is the dot and the word,
 * with no fill, no border and nothing cut, at 1440, 820 and 390. The verdicts
 * and case statuses are staged on the wire (the demo world holds two verdicts
 * of six). The evidence pair's recipe is the file's last cell.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, appReady } from './helpers'
import type { Locator, Page } from '@playwright/test'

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
    // lifecycle word (on line 2 at a phone's width), the ⋮ (the names start at one x: the chevron is a
    // fixed 24px)
    const line1 = await sprint.locator(':scope > .tor-list-row-line').first().evaluate((el) =>
      Array.from(el.children).map((c) => c.className.split(' ').find((x) => /^tor-list-row-(title|status|meta|counts|actions)$/.test(x))))
    expect(line1, 'line 1: title, status, meta (641 and up), actions').toEqual(width === 390
      ? ['tor-list-row-title', 'tor-list-row-status', 'tor-list-row-actions']
      : ['tor-list-row-title', 'tor-list-row-status', 'tor-list-row-meta', 'tor-list-row-actions'])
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

// ── fix-narrow-tier-overflow, item 4: the 1024 cell (design 2, P4.2) ───────

/** the journey's long milestone: 97 characters (the spec lane's measure, design 0) */
const LONG_NAME = 'Release 2.0 the platform migration with the rebuilt ingestion pipeline and the new report anatomy'

/** the effective hit box of a control: from its centre, walk each way while elementFromPoint stays inside
 *  the control (a clipping ancestor or a later sibling painting over it shrinks the measure, as a finger
 *  would find it: the floors law; never a pseudo-element's computed height) */
async function hitBoxOf(locator: Locator): Promise<{ w: number; h: number; painted: [number, number] } | null> {
  return locator.evaluate((el) => {
    const r = el.getBoundingClientRect()
    const cx = Math.floor(r.left + r.width / 2)
    const cy = Math.floor(r.top + r.height / 2)
    const inside = (x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    if (!inside(cx, cy)) return null
    const walk = (dx: number, dy: number) => {
      let n = 0
      while (n < 200 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1, painted: [Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10] }
  })
}

/** the stored theme cleared before the app's scripts (the H1 recipe: the emulated media is the theme) */
const clearStoredTheme = async (page: Page): Promise<void> => {
  await page.addInitScript(() => {
    localStorage.removeItem('testorama.theme')
    for (const key of Object.keys(localStorage)) {
      if (!key.startsWith('testorama.prefs.v1:')) continue
      try {
        const bucket = JSON.parse(localStorage.getItem(key) ?? 'null') as { values?: Record<string, unknown> } | null
        if (bucket && typeof bucket === 'object' && bucket.values && typeof bucket.values === 'object' && 'theme' in bucket.values) {
          delete bucket.values.theme
          localStorage.setItem(key, JSON.stringify(bucket))
        }
      } catch {
        /* not the store's shape: nothing to clear */
      }
    }
  })
}

const LONG_TIERS = [
  { name: '1024 with a mouse', width: 1024, height: 768, touch: false },
  { name: '1024 with touch', width: 1024, height: 768, touch: true },
  { name: '1440 with touch', width: 1440, height: 900, touch: true },
  { name: '1440 with a mouse', width: 1440, height: 900, touch: false },
  { name: '820 with touch', width: 820, height: 1180, touch: true },
  { name: '390 with touch', width: 390, height: 844, touch: true },
] as const

for (const theme of ['light', 'dark'] as const) {
  test(`fix-narrow-tier-overflow P4.2 (${theme}): at 1024 the document stays innerWidth wide with a 97-character milestone and the wrap alone scrolls, mouse and touch; the wide table's two triggers hit 44 by 44 at 1024 and 1440 touch and 24 by 24 with a mouse; the narrow rows' two triggers hit 44 by 44 and paint 44 by 24 at 820 and 390 touch`, async ({ browser, request }) => {
    expect(LONG_NAME.length, 'the long milestone is 97 characters').toBe(97)
    const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
    // THE DEMO's TWO NAMES at 1024, before the world's row lands (the tip's first reading: 1080)
    {
      const context = await browser.newContext({ baseURL, viewport: { width: 1024, height: 768 }, reducedMotion: 'reduce', colorScheme: theme })
      const page = await context.newPage()
      await clearStoredTheme(page)
      await page.goto(`/projects/${PROJECT}/milestones`)
      await appReady(page)
      await page.waitForSelector('[data-testid="milestones-table"]')
      await page.waitForTimeout(300)
      console.log(`${theme} 1024 with a mouse, the demo's two names: documentElement.scrollWidth ${await page.evaluate(() => document.documentElement.scrollWidth)}, innerWidth ${await page.evaluate(() => window.innerWidth)}`)
      await context.close()
    }
    // the world: one 97-character milestone through the public API, removed after
    const created = await request.post(`${baseURL}/api/v1/projects/${PROJECT}/milestones`, { data: { name: LONG_NAME, kind: 'milestone' } })
    expect(created.ok(), `the long milestone is created through the public API (${created.status()}: ${(await created.text()).slice(0, 160)})`).toBe(true)
    const made = (await created.json()) as { data?: { id: string }; id?: string }
    const msId = made.data?.id ?? made.id ?? ''
    expect(msId, 'the long milestone is created').toBeTruthy()
    try {
      for (const tier of LONG_TIERS) {
        const where = `${theme} ${tier.name}`
        const context = await browser.newContext({ baseURL, viewport: { width: tier.width, height: tier.height }, hasTouch: tier.touch, isMobile: tier.touch, reducedMotion: 'reduce', colorScheme: theme })
        const page = await context.newPage()
        const failures: string[] = []
        page.on('response', (r) => { if (r.status() >= 400 && !(r.request().method() === 'GET' && /\/api\/v1\/auth\/sessions$/.test(r.url()) && r.status() === 503)) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`) })
        page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
        try {
          await clearStoredTheme(page)
          await page.goto(`/projects/${PROJECT}/milestones`)
          await appReady(page)
          await expect(page.locator('html'), `${where}: the theme`).toHaveAttribute('data-theme', theme)
          await page.waitForSelector('[data-testid="milestones-table"]')
          await expect(page.getByTestId(`milestone-row-${LONG_NAME}`), `${where}: the long milestone's row`).toBeVisible()
          await page.evaluate(() => document.fonts.ready)
          await page.waitForTimeout(300)
          expect(await page.evaluate((pointer) => matchMedia(`(pointer: ${pointer})`).matches, tier.touch ? 'coarse' : 'fine'), `${where}: the pointer is the media`).toBe(true)

          // (a) THE DOCUMENT stays the viewport's width; the wrap alone scrolls
          const doc = await page.evaluate(() => ({ scrollWidth: document.documentElement.scrollWidth, inner: window.innerWidth, body: document.body.scrollWidth }))
          const wrap = page.locator('[data-testid="milestones-table"]')
          const scroll = await wrap.evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth, position: getComputedStyle(el).position }))
          console.log(`${where}: documentElement.scrollWidth ${doc.scrollWidth}, innerWidth ${doc.inner}, body ${doc.body}; the wrap ${scroll.sw} in ${scroll.cw} (position ${scroll.position})`)
          // SOFT: every leg of every tier is read and logged before the cell fails (the oracle reads every number on the tip)
          expect.soft(doc.scrollWidth, `${where}: the document is not wider than the viewport (m4-a: 1080 with the demo's two names, 1228 with a 97-character name)`).toBe(doc.inner)
          if (tier.width === 1024) {
            // the tip's two readings, for the record of the fix: the Actions head's screen-reader text
            const sr = await page.evaluate(() => [...document.querySelectorAll('[data-testid="milestones-table"] th .tor-sr')].map((el) => Math.round(el.getBoundingClientRect().right)))
            console.log(`${where}: the Actions head's screen-reader texts' right edges ${JSON.stringify(sr)} (the wrap's right edge ${scroll.cw}): contained by the wrap`)
            expect.soft(scroll.sw, `${where}: the wide table overflows its guard (the designed scroll from 1024 to about 1136)`).toBeGreaterThan(scroll.cw)
            expect.soft(scroll.position, `${where}: the wrap is the containing block (position: relative)`).toBe('relative')
          }
          if (tier.width >= 1024) {
            // (b) THE WIDE TABLE's TWO TRIGGERS on the long row
            const row = page.getByTestId(`milestone-row-${LONG_NAME}`)
            const expand = row.getByTestId(`milestone-expand-${LONG_NAME}`)
            const menu = row.getByTestId(`milestone-menu-${LONG_NAME}`)
            expect(await expand.evaluate((el) => el.closest('table.tbl') !== null), `${where}: the wide tier is the table`).toBe(true)
            // the expand verb leads the table: read it at the wrap's left; then the Actions column: the wrap
            // scrolls it into view before the trigger's sweep (hazard 5)
            const rowH = (await row.boundingBox())!.height
            const e = await hitBoxOf(expand)
            await wrap.evaluate((el) => { el.scrollLeft = el.scrollWidth })
            await page.waitForTimeout(150)
            const m = await hitBoxOf(menu)
            console.log(`${where}: the row ${Math.round(rowH * 10) / 10} tall; the expand verb hits ${JSON.stringify(e)}; the menu's trigger hits ${JSON.stringify(m)}`)
            expect.soft(e, `${where}: the expand verb is on the page`).not.toBeNull()
            expect.soft(m, `${where}: the trigger is on the page once the wrap scrolls its column into view`).not.toBeNull()
            expect.soft(Math.round(rowH), `${where}: the row's height`).toBe(54)
            // the hit boxes are FLOORS read by the house's sweep (a 24 box straddling 25 pixel rows reads 25: the tip's own
            // reading at 1024 was 24 by 25 and 25 by 25 — nothing grew; a dropped floor reads under 44)
            if (tier.touch) {
              expect.soft(e!.w, `${where}: the expand verb hits 44 wide (m4-c: 24 by 24; m4-d: a width line)`).toBeGreaterThanOrEqual(44)
              expect.soft(e!.h, `${where}: the expand verb hits 44 tall (m4-c)`).toBeGreaterThanOrEqual(44)
              expect.soft(m!.w, `${where}: the menu's trigger hits 44 wide`).toBeGreaterThanOrEqual(44)
              expect.soft(m!.h, `${where}: the menu's trigger hits 44 tall (m4-e: 44 by 24 without the band)`).toBeGreaterThanOrEqual(44)
              // the box: 44 WIDE with its HEIGHT KEPT (the STYLEGUIDE's icon-only square trigger rule; the band carries the 44 height)
              expect.soft(e!.painted[0], `${where}: the expand verb's painted box is 44 wide under a coarse pointer`).toBeCloseTo(44, 0)
              expect.soft(e!.painted[1], `${where}: the expand verb's painted box keeps its 24 height under a coarse pointer`).toBeCloseTo(24, 0)
              expect.soft(m!.painted[0], `${where}: the menu trigger's painted box is 44 wide under a coarse pointer`).toBeCloseTo(44, 0)
              expect.soft(m!.painted[1], `${where}: the menu trigger's painted box keeps its 24 height under a coarse pointer`).toBeCloseTo(24, 0)
            } else {
              expect.soft(e!.w, `${where}: the expand verb hits 24 wide with a mouse`).toBeGreaterThanOrEqual(24)
              expect.soft(e!.h, `${where}: the expand verb hits 24 tall with a mouse`).toBeGreaterThanOrEqual(24)
              expect.soft(m!.w, `${where}: the menu's trigger hits 24 wide with a mouse`).toBeGreaterThanOrEqual(24)
              expect.soft(m!.h, `${where}: the menu's trigger hits 24 tall with a mouse`).toBeGreaterThanOrEqual(24)
              expect.soft(e!.painted[0], `${where}: the expand verb's painted box stays 24 wide with a mouse`).toBe(24)
              expect.soft(m!.painted[0], `${where}: the trigger's painted box stays 24 wide with a mouse`).toBe(24)
            }
          } else {
            // THE NARROW ROWS (820 and 390 touch; fix-touch-floors lot 3): the two triggers stand 44 wide with their 24
            // height kept, and the house's band carries the 44 (the title part lets its clip go). Both are scrolled clear
            // of the compact tier's fixed bottom bar first
            const row = page.getByTestId(`milestone-row-${LONG_NAME}`)
            const expand = row.getByTestId(`milestone-expand-${LONG_NAME}`)
            const menu = row.getByTestId(`milestone-menu-${LONG_NAME}`)
            expect(await expand.evaluate((el) => el.closest('table.tbl') === null), `${where}: the narrow tier is no table`).toBe(true)
            await row.evaluate((r) => r.scrollIntoView({ block: 'center' }))
            await page.waitForTimeout(150)
            const e = await hitBoxOf(expand)
            const m = await hitBoxOf(menu)
            const eBox = await expand.boundingBox()
            const mBox = await menu.boundingBox()
            const classes = { expand: (await expand.getAttribute('class')) ?? '', menu: (await menu.getAttribute('class')) ?? '' }
            console.log(`${where}: the narrow row's expand verb hits ${JSON.stringify(e && [e.w, e.h])} (painted ${JSON.stringify(e?.painted)}, class "${classes.expand}"); the menu trigger hits ${JSON.stringify(m && [m.w, m.h])} (painted ${JSON.stringify(m?.painted)}, class "${classes.menu}")`)
            expect.soft(eBox && mBox, `${where}: the two triggers are on the page`).toBeTruthy()
            for (const [name, box, hit, cls] of [['expand verb', eBox, e, classes.expand], ['menu trigger', mBox, m, classes.menu]] as const) {
              expect.soft(box?.width, `${where}: the narrow ${name}'s painted box is 44 wide`).toBeCloseTo(44, 0)
              expect.soft(box?.height, `${where}: the narrow ${name}'s painted box keeps its 24 height`).toBeCloseTo(24, 0)
              expect.soft(hit, `${where}: the narrow ${name} is on the page, hit from its centre`).not.toBeNull()
              expect.soft(hit?.w, `${where}: the narrow ${name} hits 44 wide`).toBeGreaterThanOrEqual(44)
              expect.soft(hit?.h, `${where}: the narrow ${name} hits 44 tall`).toBeGreaterThanOrEqual(44)
              expect.soft(cls, `${where}: the narrow ${name} wears the band`).toContain('tor-hit')
            }
          }
          expect(failures, `${where}: zero failed fetches`).toEqual([])
        } finally {
          await context.close()
        }
      }
    } finally {
      // the world goes: the milestone is removed through the public API
      const del = await request.delete(`${baseURL}/api/v1/projects/${PROJECT}/milestones/${encodeURIComponent(msId)}`)
      expect([200, 204, 409], 'the long milestone is removed through the public API').toContain(del.status())
    }
  })
}

// ── refine-shell-and-tables lot 3: a status in a row is the dot and the word ──

const STAGED_AT = Date.UTC(2026, 9, 1, 12)

const stagedMilestone = (n: number, name: string, verdict: string, status = 'open') => ({
  id: `mst_staged${n}`,
  projectId: PROJECT,
  name,
  kind: 'milestone',
  status,
  origin: 'manual',
  createdAt: STAGED_AT,
  updatedAt: STAGED_AT,
  ...(status === 'released' ? { releasedAt: STAGED_AT } : {}),
  runCount: verdict ? 2 : 0,
  aliasCount: 0,
  openDefects: verdict === 'failed' ? 3 : 0,
  verdict,
  verdictAt: status === 'released' ? STAGED_AT : 0,
  caseTotal: verdict ? 10 : 0,
  caseFailed: verdict === 'failed' ? 2 : 0,
  caseBroken: verdict === 'broken' ? 2 : 0,
  caseKnown: verdict === 'known' ? 2 : 0,
  caseUnknown: verdict === 'unknown' ? 2 : 0,
  casePassed: verdict === 'passed' ? 10 : verdict ? 8 : 0,
})

/** every verdict, and two of them frozen */
const STAGED_MILESTONES = [
  stagedMilestone(0, 'Census release', 'failed'),
  stagedMilestone(1, 'Broken release', 'broken'),
  stagedMilestone(2, 'Known release', 'known', 'released'),
  stagedMilestone(3, 'Unknown release', 'unknown'),
  stagedMilestone(4, 'Passed release', 'passed', 'released'),
  stagedMilestone(5, 'Empty release', ''),
]
const VERDICT_WORDS = ['new failed', 'broken', 'known fail', 'unknown / not run', 'passed', 'no case data']

const CASE_STATUSES = ['failed', 'broken', 'passed', 'unknown', 'skipped']
const STAGED_CASES = CASE_STATUSES.map((status, i) => ({
  caseId: `case_staged${i}`,
  fullName: `shop.checkout.case_${status}`,
  status,
  known: status === 'failed',
  testrunId: 'run_01staged0000000000000000001',
  updatedAt: STAGED_AT,
}))

const RUN_VERDICTS = ['failed', 'broken', 'unstable', 'passed', 'no-results', '']
const STAGED_RUNS = RUN_VERDICTS.map((verdict, i) => ({
  id: `run_01staged000000000000000000${i + 1}`,
  projectId: PROJECT,
  title: `dev run ${verdict || 'still running'}`,
  lifecycle: verdict ? 'finished' : 'running',
  ...(verdict ? { verdict } : {}),
  createdAt: STAGED_AT - i * 60_000,
  counters: { passed: 4, failed: verdict === 'failed' ? 1 : 0, broken: 0, skipped: 0, unknown: 0, total: verdict === 'no-results' ? 0 : 5, flaky: 0 },
  resultSeq: 1,
}))

/** the three reads the two screens draw their statuses from, answered here */
async function stageStatuses(page: Page): Promise<void> {
  const api = `/api/v1/projects/${PROJECT}`
  await page.route((u) => u.pathname === `${api}/milestones`, (r) =>
    r.request().method() === 'GET' ? r.fulfill({ json: { data: STAGED_MILESTONES } }) : r.fallback())
  await page.route((u) => u.pathname.startsWith(`${api}/milestones/mst_staged`), (r) =>
    r.fulfill({ json: new URL(r.request().url()).pathname.endsWith('/cases') ? { data: STAGED_CASES } : { data: STAGED_MILESTONES[0], aliases: [] } }))
  await page.route((u) => u.pathname === `${api}/testruns` && u.searchParams.get('filter')?.startsWith('milestone=') === true, (r) =>
    r.fulfill({ json: { data: STAGED_RUNS, page: { limit: 50, total: STAGED_RUNS.length } } }))
}

interface StatusRead {
  form: string
  text: string
  fill: string
  border: string
  dot: boolean
  /** the element's right edge past its cell's: what the cell cuts */
  cut: number
  width: number
  height: number
  contrast: number
  dotContrast: number | null
}

/** every status element of the two screens, whichever form it wears (the
 *  base's bordered and filled pills among them), with its ratios as painted */
const readStatuses = (page: Page): Promise<StatusRead[]> =>
  page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const ctx = canvas.getContext('2d', { willReadFrequently: true })!
    const paint = (layers: string[]) => {
      ctx.clearRect(0, 0, 1, 1)
      for (const c of layers) {
        ctx.fillStyle = c
        ctx.fillRect(0, 0, 1, 1)
      }
      return [...ctx.getImageData(0, 0, 1, 1).data].slice(0, 3)
    }
    const under = (el: Element) => {
      const out: string[] = []
      for (let e: Element | null = el; e; e = e.parentElement) out.unshift(getComputedStyle(e).backgroundColor)
      return ['#ffffff', ...out]
    }
    const lum = (rgb: number[]) => {
      const [r, g, b] = rgb.map((v) => (v / 255 <= 0.03928 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    const ratio = (a: number[], b: number[]) =>
      Math.round(((Math.max(lum(a), lum(b)) + 0.05) / (Math.min(lum(a), lum(b)) + 0.05)) * 100) / 100
    const hosts = '[data-testid="milestones-table"], [data-testid="unassigned-lane"]'
    return [...document.querySelectorAll<HTMLElement>(hosts)].flatMap((host) =>
      [...host.querySelectorAll<HTMLElement>('.mst-verdict, .tor-status-chip, .tor-status-label')].map((el) => {
        const style = getComputedStyle(el)
        const cell = el.closest<HTMLElement>('td, .tor-list-row-part')
        const box = el.getBoundingClientRect()
        const edge = cell ? cell.getBoundingClientRect().right - parseFloat(getComputedStyle(cell).paddingRight) : box.right
        const dot = el.querySelector<HTMLElement>('.tor-status-dot, .dot')
        const bg = paint(under(el))
        const dotStyle = dot ? getComputedStyle(dot) : null
        const dotInk = dotStyle
          ? dotStyle.backgroundColor === 'rgba(0, 0, 0, 0)' ? dotStyle.borderTopColor : dotStyle.backgroundColor
          : null
        return {
          form: el.className,
          text: el.textContent!.trim(),
          fill: style.backgroundColor,
          border: style.borderTopWidth,
          dot: !!dot,
          cut: Math.max(0, Math.round((box.right - edge) * 10) / 10),
          width: Math.round(box.width * 10) / 10,
          height: Math.round(box.height * 10) / 10,
          contrast: ratio(paint([...under(el), style.color]), bg),
          dotContrast: dotInk ? ratio(paint([...under(el), dotInk]), bg) : null,
        }
      }))
  })

const openCensusOf = async (page: Page, name: string): Promise<void> => {
  await page.goto(`/projects/${PROJECT}/milestones`)
  await appReady(page)
  await page.getByTestId(`milestone-expand-${name}`).click()
  await expect(page.locator('[data-testid="milestone-census"] .census-table tbody tr').first()).toBeVisible()
}

const openUnassigned = async (page: Page): Promise<void> => {
  await page.goto(`/projects/${PROJECT}/milestones?tab=unassigned`)
  await appReady(page)
  await expect(page.locator('[data-testid="unassigned-lane"] :is(tbody tr, li.tor-list-row)').first()).toBeVisible()
}

/** a row's status: the word after its dot, no fill, no border, nothing cut */
function assertRowForm(read: StatusRead[], where: string) {
  for (const s of read) {
    const at = `${where}: "${s.text}"`
    expect.soft(s.form, `${at}: the dot and the word`).toContain('tor-status-label')
    expect.soft(s.fill, `${at}: no fill`).toBe('rgba(0, 0, 0, 0)')
    expect.soft(s.border, `${at}: no border`).toBe('0px')
    expect.soft(s.dot, `${at}: the dot`).toBe(true)
    expect.soft(s.cut, `${at}: nothing cut`).toBe(0)
    expect.soft(s.contrast, `${at}: the word's contrast on the page`).toBeGreaterThanOrEqual(4.5)
    expect.soft(s.dotContrast, `${at}: the dot's contrast`).toBeGreaterThanOrEqual(3)
  }
}

for (const theme of ['light', 'dark'] as const) {
  test(`a status in a row is the dot and the word (${theme}): every milestone verdict, every census status, every unassigned run, at 1440, 820 and 390`, async ({ page, clean }) => {
    test.setTimeout(120_000)
    await clearStoredTheme(page)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await stageStatuses(page)
    for (const width of [1440, 820, 390]) {
      await page.setViewportSize({ width, height: width === 390 ? 844 : 900 })
      await openCensusOf(page, 'Census release')
      const milestones = await readStatuses(page)
      expect(milestones.map((s) => s.text).sort(), `${width}: six verdicts and five case statuses`).toEqual(
        [...VERDICT_WORDS, ...CASE_STATUSES].sort(),
      )
      assertRowForm(milestones, `${theme} ${width} milestones`)
      // the lock stands beside the frozen verdicts alone
      await expect(page.locator('[data-testid^="milestone-verdict-"]:has(svg)')).toHaveCount(2)
      // nothing measured wears the hollow mark
      await expect(page.locator('[data-testid="milestone-verdict-Empty release"] .tor-status-dot')).toHaveClass(/no-results/)

      await openUnassigned(page)
      const runs = await readStatuses(page)
      // from 1024 up a live run shows its lifecycle word, no status
      expect(runs.length, `${width}: the runs' statuses`).toBeGreaterThanOrEqual(5)
      assertRowForm(runs, `${theme} ${width} unassigned`)
    }
    clean(`the status rows (${theme})`)
  })
}

// ── fix-filter-card-and-chrome-rest, R11 to R13 (C12, C13, C14): a milestone's
// name on a phone. At 640 and below the lifecycle word, and while renaming the
// hint, stand on line 2 before the counts; line 2 wraps where it does not fit.

/** item 7's twelve rows: six verdicts, each released and open, every other
 *  verdict's pair "manual" */
const PHONE_ROWS = ['failed', 'broken', 'known', 'unknown', 'passed', ''].flatMap((verdict, i) =>
  (['released', 'open'] as const).map((status, j) => ({
    ...stagedMilestone(i * 2 + j, `Release ${j + 1}.${i}`, verdict, status),
    origin: i % 2 ? 'ingest' : 'manual',
    runCount: 2,
    openDefects: 3,
  })))

async function stagePhoneRows(page: Page): Promise<void> {
  await page.route((u) => u.pathname === `/api/v1/projects/${PROJECT}/milestones`, (r) =>
    r.request().method() === 'GET' ? r.fulfill({ json: { data: PHONE_ROWS } }) : r.fallback())
}

const openPhoneRows = async (page: Page): Promise<void> => {
  await page.goto(`/projects/${PROJECT}/milestones`)
  await appReady(page)
  // both tiers' rows: the evidence pair opens the wide table too
  await expect(page.locator('[data-testid="milestones-table"] [data-testid^="milestone-row-"]')).toHaveCount(PHONE_ROWS.length)
  await page.evaluate(() => document.fonts.ready)
}

/** every row as drawn: the name's visible px, the line the word stands on,
 *  the parts that overlap one another and the parts past the row's edge */
const readPhoneRows = (page: Page) =>
  page.evaluate(() =>
    [...document.querySelectorAll<HTMLElement>('[data-testid="milestones-table"] ul > li.tor-list-row')].map((li) => {
      const edge = li.getBoundingClientRect()
      const lines = [...li.querySelectorAll(':scope > .tor-list-row-line')]
      const lineOf = (el: Element | null) => (el ? lines.indexOf(el.closest('.tor-list-row-line')!) + 1 : 0)
      const name = li.querySelector<HTMLElement>('.name')
      const parts = (['.exp', '.name', '.name-input', '.verdict', '.statusword', '.rename-hint', '.tor-list-row-actions button', '.readiness', '.runlink', '.opendefects', '.origin'] as const)
        .flatMap((sel) => {
          const el = li.querySelector<HTMLElement>(sel)
          return el ? [{ sel, r: el.getBoundingClientRect() }] : []
        })
      const overlaps: string[] = []
      parts.forEach((a, i) => parts.slice(i + 1).forEach((b) => {
        const x = Math.min(a.r.right, b.r.right) - Math.max(a.r.left, b.r.left)
        const y = Math.min(a.r.bottom, b.r.bottom) - Math.max(a.r.top, b.r.top)
        if (x > 0.5 && y > 0.5) overlaps.push(`${a.sel} on ${b.sel}`)
      }))
      return {
        row: li.dataset.testid!.replace('milestone-row-', ''),
        verdict: li.querySelector('.verdict')!.textContent!.trim(),
        status: li.querySelector('.statusword')?.textContent!.trim() ?? '',
        name: name?.clientWidth ?? -1,
        whole: !!name && name.scrollWidth <= name.clientWidth,
        wordLine: lineOf(li.querySelector('.statusword')),
        hintLine: lineOf(li.querySelector('.rename-hint')),
        overlaps,
        past: parts.filter((p) => p.r.right > edge.right + 0.5 || p.r.left < edge.left - 0.5).map((p) => `${p.sel} to ${Math.round(p.r.right)} of ${Math.round(edge.right)}`),
        height: Math.round(edge.height),
      }
    }))

const PHONE_HEIGHTS: Record<number, number> = { 320: 568, 360: 740, 390: 844, 820: 1180, 1440: 900 }

for (const touch of [true, false]) {
  const pointer = touch ? 'touch' : 'mouse'
  for (const width of [320, 360, 390]) {
    test(`C12: a milestone's name at ${width} with ${pointer}: the word on line 2, the name readable, nothing over another or past the row`, async ({ browser, baseURL, clean }) => {
      const context = await browser.newContext({ baseURL, viewport: { width, height: PHONE_HEIGHTS[width]! }, hasTouch: touch, isMobile: touch, reducedMotion: 'reduce' })
      const page = await context.newPage()
      await stagePhoneRows(page)
      await openPhoneRows(page)
      const rows = await readPhoneRows(page)
      console.log(`C12 ${width} ${pointer}: ${rows.map((r) => `${r.verdict}/${r.status} name ${r.name} word on ${r.wordLine} tall ${r.height}`).join('; ')}`)
      for (const r of rows) {
        const at = `${width} ${pointer}, "${r.row}" (${r.verdict}, ${r.status})`
        const cut = width === 320 && touch && r.verdict === 'unknown / not run'
        if (width === 390) expect.soft(r.whole, `${at}: the name is whole (${r.name} px)`).toBe(true)
        else expect.soft(r.name, `${at}: the name's visible px`).toBeGreaterThanOrEqual(cut ? (r.status === 'released' ? 20 : 40) : 60)
        expect.soft(r.wordLine, `${at}: the word stands on line 2`).toBe(2)
        expect.soft(r.overlaps, `${at}: no part stands on another`).toEqual([])
        expect.soft(r.past, `${at}: no part past the row's edge`).toEqual([])
      }
      // the three-line row under a finger: "N runs" hangs its band upward from the row's last line, so the
      // three verbs of every "manual" row (PHONE_ROWS' even verdicts) are swept where a tap lands
      if (width === 320 && touch) {
        for (const name of PHONE_ROWS.filter((m) => m.origin === 'manual').map((m) => m.name)) {
          const row = page.getByTestId(`milestone-row-${name}`)
          await row.evaluate((r) => r.scrollIntoView({ block: 'center' }))
          const hits = []
          for (const verb of [row.getByTestId(`milestone-expand-${name}`), row.getByTestId(`milestone-menu-${name}`), row.locator('.runlink')]) {
            const h = await hitBoxOf(verb)
            hits.push(h ? [h.w, h.h] : null)
          }
          console.log(`C12 320 touch, "${name}" (manual): chevron, menu, "2 runs" hit ${JSON.stringify(hits)}`)
          const [chevron, menu, runs] = hits
          for (const h of [chevron, menu]) expect.soft(Math.min(...(h ?? [0, 0])), `"${name}": the chevron and the menu answer 44 (${JSON.stringify(hits)})`).toBeGreaterThanOrEqual(44)
          // the house band is as wide as its control, never sideways (base.css): the link answers 44 tall and its own width
          const painted = (await row.locator('.runlink').boundingBox())!.width
          expect.soft(runs?.[1] ?? 0, `"${name}": "2 runs" answers 44 tall`).toBeGreaterThanOrEqual(44)
          expect.soft(runs?.[0] ?? 0, `"${name}": nothing takes a part of "2 runs"'s width (${painted})`).toBeGreaterThanOrEqual(Math.floor(painted))
        }
      }
      clean(`the phone rows at ${width} with ${pointer}`)
      await context.close()
    })
  }

  for (const width of [320, 390]) {
    test(`C14: the rename field at ${width} with ${pointer} is usable, over neither the chevron nor the verdict; the hint stands on line 2`, async ({ browser, baseURL, clean }) => {
      const context = await browser.newContext({ baseURL, viewport: { width, height: PHONE_HEIGHTS[width]! }, hasTouch: touch, isMobile: touch, reducedMotion: 'reduce' })
      const page = await context.newPage()
      await stagePhoneRows(page)
      await openPhoneRows(page)
      // the open "new failed" row
      await page.getByTestId('milestone-menu-Release 2.0').click()
      await page.getByRole('menuitem', { name: 'Rename' }).click()
      const field = page.getByRole('textbox', { name: 'Milestone name' })
      await expect(field).toBeFocused()
      const row = (await readPhoneRows(page)).find((r) => r.hintLine > 0)!
      const w = await field.evaluate((el) => el.getBoundingClientRect().width)
      console.log(`C14 ${width} ${pointer}: the field ${w} wide, the hint on line ${row.hintLine}, the row ${row.height} tall`)
      expect.soft(w, `${width} ${pointer}: the field is at least 60 px wide`).toBeGreaterThanOrEqual(60)
      expect.soft(row.overlaps, `${width} ${pointer}: nothing stands on the field, the chevron or the verdict`).toEqual([])
      expect.soft(row.past, `${width} ${pointer}: no part past the row's edge`).toEqual([])
      expect.soft(row.hintLine, `${width} ${pointer}: the hint stands on line 2`).toBe(2)
      clean(`the rename field at ${width} with ${pointer}`)
      await context.close()
    })
  }

  test(`C13: at 820 with ${pointer} the verdict and the word share a line, 12 px apart`, async ({ browser, baseURL, clean }) => {
    const context = await browser.newContext({ baseURL, viewport: { width: 820, height: 1180 }, hasTouch: touch, reducedMotion: 'reduce' })
    const page = await context.newPage()
    await stagePhoneRows(page)
    await openPhoneRows(page)
    const gaps = await page.locator('[data-testid="milestones-table"] ul > li.tor-list-row').evaluateAll((els) =>
      els.map((li) => {
        const v = li.querySelector('.verdict')!.getBoundingClientRect()
        const s = li.querySelector('.statusword')!.getBoundingClientRect()
        return { gap: Math.round((s.left - v.right) * 10) / 10, level: Math.abs(v.top + v.height / 2 - (s.top + s.height / 2)) <= 2 }
      }))
    expect(gaps, `820 ${pointer}: one line, 12 px between`).toEqual(PHONE_ROWS.map(() => ({ gap: 12, level: true })))
    clean(`the verdict and the word at 820 with ${pointer}`)
    await context.close()
  })
}

// the pair of R11 to R13 (A18), both sides by this recipe, on request only:
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "phone rows pair"
// It asserts nothing: the base answers it too.
test('phone rows pair (evidence): the twelve rows and one row being renamed', async ({ browser, baseURL }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(600_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir!, side), { recursive: true })
  const shots: Array<Record<string, unknown>> = []
  const poses = [
    ...[320, 360, 390].flatMap((width) => [{ width, touch: true }, { width, touch: false }]),
    { width: 820, touch: true },
    { width: 1440, touch: false },
  ]
  for (const { width, touch } of poses) {
    for (const theme of ['light', 'dark'] as const) {
      // tall: the shell scrolls inside itself, so a phone's height would shoot four of the twelve rows
      const context = await browser.newContext({ baseURL, viewport: { width, height: 1400 }, hasTouch: touch, isMobile: touch && width < 820, colorScheme: theme, reducedMotion: 'reduce' })
      const page = await context.newPage()
      await clearStoredTheme(page)
      await page.clock.setFixedTime(Number(process.env.TOR_SHOTS_NOW ?? Date.now()))
      await stagePhoneRows(page)
      const take = async (screen: string) => {
        await page.mouse.move(0, 0)
        await page.waitForTimeout(1000)
        const file = `${screen}-${width}-${touch ? 'touch' : 'mouse'}-${theme}.png`
        const png = await page.screenshot({
          path: join(dir!, side, file),
          fullPage: true,
          animations: 'disabled',
          caret: 'hide',
          mask: ['[data-testid="nav-info-text"]', '[data-testid="about-ui-build"]', '.tor-live-dot'].map((s) => page.locator(s)),
        })
        const axe = await new AxeBuilder({ page }).analyze()
        const sha256 = createHash('sha256').update(png).digest('hex')
        console.log(`shot ${side}/${file} commit=${process.env.TOR_SHOTS_COMMIT ?? ''} sha256=${sha256}`)
        shots.push({ file: `${side}/${file}`, sha256, axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })) })
      }
      await openPhoneRows(page)
      await take('rows')
      if (width === 320 || width === 390) {
        await page.getByTestId('milestone-menu-Release 2.0').click()
        await page.getByRole('menuitem', { name: 'Rename' }).click()
        await expect(page.getByRole('textbox', { name: 'Milestone name' })).toBeFocused()
        await take('rename')
      }
      await context.close()
    }
  }
  writeFileSync(join(dir!, `manifest.rows.${side}.json`), `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now: process.env.TOR_SHOTS_NOW ?? '', shots }, null, 2)}\n`)
})

// ── THE EVIDENCE PAIR (A18): Milestones with an open census and Unassigned
// runs, shot on the base's build and on the tip's over one world, on the demo's
// own rows and on the staged ones. Run on request only:
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "status pair"
// It asserts nothing: the base answers it too.

test('status pair (evidence): Milestones with its census and Unassigned runs, at three widths in two themes', async ({ browser, baseURL }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(600_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir!, side), { recursive: true })
  const shots: Array<Record<string, unknown>> = []
  for (const width of [1440, 820, 390]) {
    for (const theme of ['light', 'dark'] as const) {
      for (const world of ['demo', 'staged'] as const) {
        const context = await browser.newContext({
          baseURL,
          viewport: { width, height: width === 390 ? 844 : 900 },
          hasTouch: width === 390,
          isMobile: width === 390,
          colorScheme: theme,
          reducedMotion: 'reduce',
        })
        const page = await context.newPage()
        await clearStoredTheme(page)
        await page.clock.setFixedTime(Number(process.env.TOR_SHOTS_NOW ?? Date.now()))
        if (world === 'staged') await stageStatuses(page)
        const screens = [
          ['milestones', () => openCensusOf(page, world === 'demo' ? 'Sprint 43' : 'Census release')],
          ['unassigned', () => openUnassigned(page)],
        ] as const
        for (const [screen, open] of screens) {
          await open()
          await page.evaluate(() => document.fonts.ready)
          await page.mouse.move(0, 0)
          await page.waitForTimeout(1500)
          const file = `${screen}-${world}-${width}-${theme}.png`
          const png = await page.screenshot({
            path: join(dir!, side, file),
            fullPage: true,
            animations: 'disabled',
            caret: 'hide',
            // the build stamps differ between any two builds
            mask: ['[data-testid="nav-info-text"]', '[data-testid="about-ui-build"]', '.tor-live-dot'].map((s) => page.locator(s)),
          })
          const axe = await new AxeBuilder({ page }).analyze()
          shots.push({
            file: `${side}/${file}`,
            sha256: createHash('sha256').update(png).digest('hex'),
            axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })),
            statuses: await readStatuses(page),
          })
        }
        await context.close()
      }
    }
  }
  writeFileSync(
    join(dir!, `manifest.${side}.json`),
    `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now: process.env.TOR_SHOTS_NOW ?? '', shots }, null, 2)}\n`,
  )
})
