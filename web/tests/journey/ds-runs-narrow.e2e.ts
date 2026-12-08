/**
 * ds-runs-narrow (add-ui-page-anatomy, task 2.A1: D4 / R-U6, the List
 * master below 1024): Test runs never scrolls a table sideways. At 390
 * and at 820 the body is the two-line TorListRow form: the table, its
 * scroll-fade scroller, its pinned identity column and its edge fade are
 * gone; the body's container reports scrollWidth equal to its
 * clientWidth; every row's second line fits its row (the chips, the
 * totals and the rate wrap, never widen the page); a row is TWO lines
 * (the ref on the first, the human title at the second's leading edge
 * with the chips, the totals and the rate at its trailing edge: the fix
 * round's P1-1), the measured pitch about 42, and grows a third only when
 * its chips outgrow the second line (the rate never leaves its bar);
 * THE TITLE KEEPS A MINIMUM (the second fix round's P1-1): at 390 every
 * row with a distinct title shows it at or above the minimum (eight of
 * the title's own size, read from the computed flex-basis), and a counts
 * group that cannot fit beside it moves WHOLE to its own right-aligned
 * line under the title (a third line is fine; a missing title is not);
 * every ref starts at one x (the status part's fixed size: P1-2); the
 * sort strip is ONE control at the control's height, sentence case, its
 * DIRECTION AN ARROW (the second fix round's P2: turned down for
 * descending, up for ascending, never a caret chevron), opening a menu
 * with the keys and the direction (P1-3); the count line waits for the
 * first load (P1-5); at the compact tier the one ⋮ carries the secondary
 * verbs and a menu verb still drives the URL; the grouped list's notes
 * start at the ref x under latest-per-group (the second fix round's P2).
 *
 * The glance's first question rides along: the h1 sits at the same y as
 * Projects' (the two Lists open with the same page-title rule and the
 * same page padding).
 *
 * The seeded demo project carries seven finished runs (failed and
 * passed, triage chips on four); no API writes except the URL's own
 * ?show=hidden toggle, which the step leaves as found.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'

/** the body's container: scrollWidth equal to clientWidth (R-U6) */
async function expectNoSidewaysScroll(page: Page, where: string) {
  const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
  const vw = page.viewportSize()!.width
  expect(docSW, `${where}: the document grows no horizontal scrollbar`).toBeLessThanOrEqual(vw)
  const body = page.locator('[data-testid="testrun-list"]')
  await expect(body, `${where}: the two-line list renders`).toBeVisible()
  const box = await body.evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth }))
  expect(box.sw, `${where}: the body's container scrollWidth equals its clientWidth`).toBe(box.cw)
  const wrap = await page.locator('[data-testid="testrun-table-wrap"]').evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth }))
  expect(wrap.sw, `${where}: the pane's wrap scrollWidth equals its clientWidth`).toBe(wrap.cw)
  // the retired posture: no table, no scroll-fade scroller, no pinned cell, no fade
  await expect(page.locator('.testruns table'), `${where}: no table below 1024`).toHaveCount(0)
  await expect(page.locator('.testruns [data-scroll]'), `${where}: no scroll-fade scroller`).toHaveCount(0)
  await expect(page.locator('.testruns .pin'), `${where}: no pinned identity column`).toHaveCount(0)
  await expect(page.locator('.testruns [data-fade]'), `${where}: no edge fade`).toHaveCount(0)
}

/** the rows: the two-line form, every part present, every row fitting its width */
async function expectTwoLineRows(page: Page, where: string) {
  const rows = page.locator('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]')
  const n = await rows.count()
  expect(n, `${where}: the seeded runs render as rows`).toBeGreaterThanOrEqual(5)
  const first = rows.first()
  await expect(first, `${where}: the two-line form`).toHaveClass(/is-two-line/)
  const line1 = first.locator('.tor-list-row-line').first()
  const line2 = first.locator('.tor-list-row-line').nth(1)
  await expect(line1.locator('.tor-list-row-status .tor-status-label:not(.rl-status-fit)'), `${where}: the verdict on line 1`).toBeVisible()
  await expect(line1.locator('.tor-list-row-id a.ref'), `${where}: the run's ref on line 1 (the identity)`).toBeVisible()
  await expect(line1.locator('.tor-list-row-title'), `${where}: the ref is not stacked over its title on line 1`).toHaveCount(0)
  await expect(line1.locator('.tor-list-row-meta'), `${where}: the started time on line 1`).toBeVisible()
  await expect(line2.locator('.tor-list-row-title'), `${where}: the human title's slot on line 2 (the name, at the leading edge)`).toHaveCount(1)
  await expect(line2.locator('.tor-list-row-counts .counters'), `${where}: the totals on line 2`).toBeVisible()
  // TWO LINES (P1-1): a row's height is two lines' (the measured pitch
  // 41.89 with the hairline), never the stacked three (about 58). A row
  // whose chips cannot fit beside the title's minimum (the second fix
  // round: a triage chip and a counter set at 390) grows a third line by
  // design, the WHOLE counts group on its own right-aligned line under
  // the title (a group wider than the row wraps inside that line: a
  // fourth), and the rate rides the bar's line (its pair), never alone
  const shapes = await rows.evaluateAll((els) =>
    els.map((el) => {
      const r = el.getBoundingClientRect()
      const bar = el.querySelector('.tor-list-row-counts .counters')!.getBoundingClientRect()
      const rate = el.querySelector('.rl-rate')!.getBoundingClientRect()
      const group = el.querySelector('.rl-counts')!.getBoundingClientRect()
      const title = el.querySelector('.tor-list-row-title')
      const counts = el.querySelector('.tor-list-row-counts')!.getBoundingClientRect()
      const tb = title?.getBoundingClientRect()
      return {
        ref: el.querySelector('.ref')?.textContent?.trim() ?? '',
        h: Math.round(r.height),
        group: Math.round(group.height),
        rateOff: Math.abs(bar.top - rate.top) > bar.height,
        titled: !!el.querySelector('.rl-title'),
        titleW: tb ? Math.round(tb.width * 10) / 10 : null,
        titleMin: title ? parseFloat(getComputedStyle(title).flexBasis) : null,
        countsBelow: tb ? counts.top >= tb.bottom - 1 : null,
        countsRight: Math.abs(counts.right - (r.right - parseFloat(getComputedStyle(el).paddingRight))) <= 1,
      }
    }),
  )
  const two = shapes.filter((x) => x.h < 48)
  const three = shapes.filter((x) => x.h >= 48)
  expect(two.length, `${where}: the two-line rows (${shapes.map((x) => x.h).join(', ')})`).toBeGreaterThan(0)
  for (const x of three) {
    expect(x.h, `${where}: a taller row is the counts group under the title (about 65; a group wider than the row about 85), nothing else`).toBeLessThan(100)
    expect(x.countsBelow, `${where}: ${x.ref}: a taller row is one whose counts group sits under the title`).toBe(true)
    expect(x.countsRight, `${where}: ${x.ref}: the group on its own line keeps the trailing edge`).toBe(true)
  }
  expect(shapes.filter((x) => x.rateOff).length, `${where}: the rate sits on its counter bar's line, never alone`).toBe(0)
  const heights = shapes.map((x) => x.h)
  expect(Math.min(...heights), `${where}: the two-line pitch is the measured one (about 42 with the hairline)`).toBeLessThan(44)
  // THE TITLE KEEPS A MINIMUM (the second fix round's P1-1): every row
  // with a distinct title shows it at or above the minimum (the part's
  // computed flex-basis, eight of the title's own size); a row without
  // one has no title part at all
  const titled = shapes.filter((x) => x.titled)
  expect(titled.length, `${where}: the seeded runs carry distinct titles`).toBeGreaterThan(3)
  for (const x of titled) {
    expect(x.titleMin, `${where}: ${x.ref}: the minimum is set`).toBeGreaterThanOrEqual(96)
    expect(x.titleW, `${where}: ${x.ref}: the title at or above its minimum (${x.titleMin})`).toBeGreaterThanOrEqual(x.titleMin! - 0.5)
  }
  expect(shapes.filter((x) => !x.titled && x.titleW !== null).length, `${where}: a run without a distinct title has no title part`).toBe(0)
  // ONE TITLE X (P1-2): the status part is a fixed size, so every ref
  // starts at the same x whatever its verdict word
  const xs = await rows.evaluateAll((els) => [...new Set(els.map((el) => Math.round(el.querySelector('.tor-list-row-id')!.getBoundingClientRect().left)))])
  expect(xs.length, `${where}: every ref starts at one x (${xs.join(', ')})`).toBe(1)
  // the text carries the run, its started time and its pass rate
  const text = await first.innerText()
  expect(text.trim().length, `${where}: the row reads its run`).toBeGreaterThan(0)
  expect(text, `${where}: the row names its started time`).toMatch(/just now|ago/)
  expect(text, `${where}: the row names its pass rate`).toMatch(/\d%|—/)
  // every row fits its own width (line 2 wraps; nothing widens the row)
  const overflow = await rows.evaluateAll((els) =>
    els.map((el, i) => ({ i, over: el.scrollWidth - el.clientWidth })).filter((x) => x.over > 1).map((x) => x.i),
  )
  expect(overflow, `${where}: no row overflows its width`).toEqual([])
}

/** the h1's y against Projects' (glance question 1) */
async function titleTop(page: Page, path: string): Promise<number> {
  await page.goto(path)
  await appReady(page)
  const h1 = page.locator('main h1').first()
  await expect(h1).toBeVisible()
  return (await h1.boundingBox())!.y
}

for (const width of [390, 820]) {
  test(`Test runs at ${width}: two-line rows at one title x, no sideways table, the one sort control, the count line through the header`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 })
    await page.goto(`/projects/${PROJECT}/testruns`)
    await appReady(page)
    await page.waitForSelector('[data-testid="testrun-list"]')
    await page.waitForTimeout(600) // the live SSE settles
    await expectNoSidewaysScroll(page, `testruns@${width}`)
    await expectTwoLineRows(page, `testruns@${width}`)

    // the List order: the header (TorPageHeader, its count line through
    // the count prop), then the filter bar (search, then the quick chips)
    const header = page.locator('.testruns > header.tor-page-header')
    await expect(header).toBeVisible()
    await expect(page.getByTestId('tor-page-header-count')).toContainText(/\d+ test runs?/)
    await expect(page.locator('.testruns > .tor-filter-bar .tor-filter-bar-search [data-testid="tor-filter"]')).toBeVisible()
    // the quick chips' HOME is the bar's quick slot (the List order:
    // search, then quick); the seeded project has no quick filters, so
    // the chips root is empty and the view collapses the empty quick
    // row (its interim rule, TestRunsView.vue): the root is attached,
    // never visible, and nothing of the chips sits in the header
    const quick = page.locator('.testruns > .tor-filter-bar .tor-filter-bar-quick [data-testid="tor-quick-chips"]')
    await expect(quick).toBeAttached()
    await expect(page.locator('header.tor-page-header [data-testid="tor-quick-chips"]')).toHaveCount(0)
    await expect(page.locator('.testruns > .tor-filter-bar [data-testid^="quick-chip-"]')).toHaveCount(0)
    // below 1024 the actions sit under the title, right-aligned (the
    // primitive's phone scenario): the toolbar's top is at or under the
    // title's bottom
    const geo = await header.evaluate((el) => {
      const title = el.querySelector('h1')!.getBoundingClientRect()
      const actions = el.querySelector('[role="toolbar"]')!.getBoundingClientRect()
      return { titleBottom: title.bottom, actionsTop: actions.top, actionsRight: actions.right, headerRight: el.getBoundingClientRect().right }
    })
    expect(geo.actionsTop, `the actions wrap under the title at ${width}`).toBeGreaterThanOrEqual(geo.titleBottom - 1)
    expect(Math.abs(geo.actionsRight - geo.headerRight), `the actions are right-aligned at ${width}`).toBeLessThanOrEqual(1)

    // ONE SORT CONTROL (P1-3): at the control's height, sentence case, the
    // current sort named (the default reads "Created"), no aria-sort on
    // a button (the attribute belongs to a column header); its menu is
    // the TorPopover engine's (teleported into the shell's layer
    // container), the keys as menuitemradio, then the direction pair
    const sort = page.getByTestId('testrun-sort-trigger')
    await expect(sort).toBeVisible()
    await expect(sort, `testruns@${width}: the control reads the current sort, sentence case`).toContainText('Sort: Created')
    await expect(sort).not.toHaveAttribute('aria-sort')
    const sortBox = (await sort.boundingBox())!
    expect(Math.round(sortBox.height), `testruns@${width}: the control sits at --tor-control-h`).toBe(32)
    // THE DIRECTION IS AN ARROW (the second fix round's P2): the glyph on
    // the closed control is turned a quarter (down: descending, the
    // registry's left arrow rotated -90), never the caret chevron the
    // Group by trigger wears for its dropdown
    const arrowTurn = () => page.evaluate(() => getComputedStyle(document.querySelector('.sortctl-dir svg')!).transform)
    const desc = await arrowTurn()
    expect(desc, `testruns@${width}: descending turns the arrow down`).toMatch(/^matrix\(0, -1, 1, 0, 0, 0\)$/)
    // the Group by trigger's carets beside it are unturned glyphs: the
    // two controls read as different things
    const carets = await page.evaluate(() => [...document.querySelectorAll('[data-testid="group-by"] svg')].map((s) => getComputedStyle(s).transform))
    expect(carets.length, `testruns@${width}: the Group by trigger wears its glyphs`).toBeGreaterThan(0)
    expect(carets.every((t) => t === 'none'), `testruns@${width}: no caret is turned`).toBe(true)
    const menu = page.getByTestId('testrun-sort-menu')
    await sort.click()
    await expect(menu).toBeVisible()
    await expect(menu.getByRole('menuitemradio'), `testruns@${width}: the keys, the default first, then the table's five`).toHaveText(['Created', 'Verdict', 'Test run', 'Started', 'Run totals', 'Pass rate'])
    await expect(menu.getByTestId('sort-created'), `testruns@${width}: the default is the checked key`).toHaveAttribute('aria-checked', 'true')
    await menu.getByTestId('sort-start').click()
    await expect(page).toHaveURL(/order=start%3Adesc|order=start:desc/)
    await expect(menu).toHaveCount(0)
    await expect(sort, `testruns@${width}: the control names the picked key`).toContainText('Sort: Started')
    // the direction pair: the current key the other way
    await sort.click()
    await expect(menu.getByTestId('sort-dir-desc')).toHaveAttribute('aria-pressed', 'true')
    await menu.getByTestId('sort-dir-asc').click()
    await expect(page).toHaveURL(/order=start%3Aasc|order=start:asc/)
    // ascending turns the arrow up (the quarter the other way)
    await expect(sort, `testruns@${width}: the control names the ascending order`).toContainText('Sort: Started')
    expect(await arrowTurn(), `testruns@${width}: ascending turns the arrow up`).toMatch(/^matrix\(0, 1, -1, 0, 0, 0\)$/)
    // the exit fade runs its course before the trigger is used again
    // (a click inside the 120ms exit cancels the close: the engine's
    // retake path, a finding for P in the fix report)
    await expect(menu).toHaveCount(0)
    // back to the default: the control names it, the URL carries no order
    await sort.click()
    await menu.getByTestId('sort-created').click()
    await expect(page).not.toHaveURL(/order=/)
    await expect(sort).toContainText('Sort: Created')

    // the glance's first question: the title at the same y as Projects'
    const mine = await titleTop(page, `/projects/${PROJECT}/testruns`)
    const projects = await titleTop(page, '/projects')
    expect(Math.abs(mine - projects), `the h1 at ${width}: Test runs ${mine} against Projects ${projects} (within 4px)`).toBeLessThanOrEqual(4)
  })
}

test('Test runs at 390: the compact ⋯ carries the secondary verbs and a menu verb drives the URL', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
  await page.waitForSelector('[data-testid="testrun-list"]')
  // the live heartbeat inline (§2.5); the secondary verbs behind the ⋮ (§2.4)
  await expect(page.getByTestId('live-auto')).toBeVisible()
  await expect(page.getByTestId('manual-refresh')).toBeVisible()
  await expect(page.getByTestId('show-hidden')).toHaveCount(0)
  await expect(page.getByTestId('export-csv')).toHaveCount(0)
  const more = page.getByTestId('testruns-toolbar-more')
  await expect(more).toBeVisible()
  // the ONE TorToolbarMore of the header (L33)
  await expect(page.locator('.testruns [data-testid="testruns-toolbar-more"]')).toHaveCount(1)
  await more.click()
  const menu = page.locator('[data-testid="tmore-menu"]')
  await expect(menu).toBeVisible()
  await expect(menu.getByTestId('more-show-hidden')).toBeVisible()
  await expect(menu.getByTestId('more-csv')).toBeVisible()
  // the copy ruling: the verb reads "Show hidden" whatever its state
  await expect(menu.getByTestId('more-show-hidden')).toContainText('Show hidden')
  await menu.getByTestId('more-show-hidden').click()
  await expect(page).toHaveURL(/show=hidden/)
  await expect(menu).toHaveCount(0)
  // the toggle's state rides back into the menu (the check glyph), the label stays
  await more.click()
  await expect(menu.getByTestId('more-show-hidden').locator('.mi-check')).toBeVisible()
  await expect(menu.getByTestId('more-show-hidden')).toContainText('Show hidden')
  await page.keyboard.press('Escape')
  await expect(menu).toHaveCount(0)
  // the URL toggle OFF again (leave the seed as found)
  await more.click()
  await menu.getByTestId('more-show-hidden').click()
  await expect(page).not.toHaveURL(/show=hidden/)
})

test('Test runs grouped below 1024: the groups are two-line rows too, never a sideways table', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
  await appReady(page)
  await page.waitForSelector('[data-testid="grouped-rows"]')
  const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(docSW, 'grouped@390: the document grows no horizontal scrollbar').toBeLessThanOrEqual(390)
  await expect(page.locator('.testruns table'), 'grouped@390: no table below 1024').toHaveCount(0)
  const heads = page.locator('ul[data-testid="grouped-rows"] > li.ghead-li')
  expect(await heads.count(), 'grouped@390: the verdict groups render').toBeGreaterThanOrEqual(2)
  const first = heads.first()
  await expect(first.locator('.tor-list-row-line')).toHaveCount(2)
  await expect(first.locator('[data-testid="group-rate"]'), 'grouped@390: the group rate on line 2').toBeVisible()
  await expect(first.locator('.tor-list-row-meta'), 'grouped@390: the run count on line 1').toContainText('test run')
  // expand the first group: its runs mount as the shared two-line row
  await first.locator('[data-testid^="group-toggle-"]').click()
  const runRows = page.locator('ul[data-testid="grouped-rows"] > li.tor-list-row[data-testrun]')
  await expect(runRows.first()).toBeVisible()
  await expect(runRows.first()).toHaveClass(/is-two-line/)
  // the count line during the FIRST load: nothing until the list lands
  // (P1-5): a hard reload catches the skeleton's header, which carries
  // no count; the empty state alone reads "0 test runs"
  const overflow = await page.locator('ul[data-testid="grouped-rows"] > li').evaluateAll((els) =>
    els.map((el, i) => ({ i, over: el.scrollWidth - el.clientWidth })).filter((x) => x.over > 1).map((x) => x.i),
  )
  expect(overflow, 'grouped@390: no row overflows its width').toEqual([])
  const after = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(after, 'grouped@390: still no horizontal scrollbar after the expand').toBeLessThanOrEqual(390)
  // a grouped narrow row OPENS its report like the flat list's (P1-6):
  // Enter on the focused row routes to the run's report
  await runRows.first().focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/testruns\/[^/]+\/report/)
})

test('Test runs grouped at 390 under latest-per-group: the notes start at the ref x (the second fix round\'s P2), the header\'s second line is the recency alone, the group value is the palette\'s word', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict&latest_per_group=1`)
  await appReady(page)
  await page.waitForSelector('[data-testid="grouped-rows"]')
  await page.waitForSelector('[data-testid="group-show-all"]')
  // the header's second line: the recency alone (no counter bar, no rate
  // repeated above the row beneath, which carries the newest run's own)
  const head = page.locator('li.ghead-li').first()
  await expect(head.locator('.tor-list-row-counts .counters'), 'grouped-latest@390: no counter bar on the header').toHaveCount(0)
  await expect(head.locator('[data-testid="group-rate"]'), 'grouped-latest@390: no rate on the header').toHaveCount(0)
  await expect(head.locator('.tor-list-row-counts'), 'grouped-latest@390: the second line is the recency').toContainText(/^last run /)
  // the group value: the palette's word, never the raw key
  await expect(page.locator('li.ghead-li .gval', { hasText: 'no results' }), 'grouped-latest@390: the verdict group reads the palette word').toHaveCount(1)
  await expect(page.locator('li.ghead-li .gval', { hasText: 'no-results' })).toHaveCount(0)
  // the notes start at the ref x: every Show-all verb at the refs' one x
  const x = await page.evaluate(() => {
    const refXs = [...new Set([...document.querySelectorAll('li.tor-list-row[data-testrun] .tor-list-row-id')].map((e) => Math.round(e.getBoundingClientRect().left)))]
    const noteXs = [...document.querySelectorAll('[data-testid="group-show-all"]')].map((b) => Math.round(b.getBoundingClientRect().left))
    const sizers = [...document.querySelectorAll('li.gnote-li .gnote-fit')].map((s) => ({ hidden: s.getAttribute('aria-hidden'), vis: getComputedStyle(s).visibility, w: Math.round(s.getBoundingClientRect().width) }))
    const statusW = [...new Set([...document.querySelectorAll('li.tor-list-row[data-testrun] .rl-status')].map((e) => Math.round(e.getBoundingClientRect().width)))]
    return { refXs, noteXs, sizers, statusW }
  })
  expect(x.refXs.length, 'grouped-latest@390: the refs sit at one x').toBe(1)
  expect(x.noteXs.length, 'grouped-latest@390: the multi-run groups offer Show all').toBeGreaterThan(0)
  for (const nx of x.noteXs) expect(Math.abs(nx - x.refXs[0]!), `grouped-latest@390: a note starts at the ref x (${nx} against ${x.refXs[0]})`).toBeLessThanOrEqual(1)
  for (const s of x.sizers) {
    expect(s.hidden, 'the sizer is hidden from assistive technology').toBe('true')
    expect(s.vis, 'the sizer is invisible, its width kept').toBe('hidden')
  }
  expect(x.statusW.length, 'grouped-latest@390: the rows\' status part is one fixed width').toBe(1)
  expect(Math.abs(x.sizers[0]!.w - x.statusW[0]!), 'the note\'s sizer is the rows\' status width').toBeLessThanOrEqual(1)
  // the palette's word on the wide-side count line too: 3 test runs under
  // latest (one per group)
  await expect(page.getByTestId('tor-page-header-count')).toContainText(/latest per group/)
})

test('Test runs: the count line waits for the first load (P1-5): the skeleton\'s header carries no count; the loaded list\'s does', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  // hold the runs envelope so the first load is in flight while the
  // header is read: the skeleton shows, the count line does not exist
  let release!: () => void
  const held = new Promise<void>((r) => { release = r })
  await page.route('**/api/v1/projects/demo/testruns?*', async (route) => {
    await held
    await route.continue()
  })
  await page.goto(`/projects/${PROJECT}/testruns`)
  await expect(page.locator('[data-testid="testrun-list"], [data-testid="testrun-table"]')).toHaveCount(0)
  await expect(page.locator('.skel .tor-shimmer').first(), 'the skeleton shows while the first load is held').toBeVisible()
  await expect(page.getByTestId('tor-page-header-count'), 'the first load in flight: no count line').toHaveCount(0)
  release()
  await page.waitForSelector('[data-testid="testrun-list"]')
  await expect(page.getByTestId('tor-page-header-count')).toContainText(/\d+ test runs?/)
})

// ── F7 (openspec fix-grouping-control-and-defect-head, design 5 / D6; design 8's P8): the picker's row keeps its name ──
// At 390 the Test runs add picker's row sits beside the picker's nav column (about 188px): the
// note "One flat list, no groups" (122) never shrank and the name was the row's shrinking item,
// so "No grouping" read "N…" (22 wide; 0 at 360). The decorations yield before the name now.

/** the row's measure: the name's text against its box, the note's room */
async function pickerRowMeasure(page: Page) {
  return page.getByTestId('group-by-add-field-').evaluate((el) => {
    const name = el.querySelector<HTMLElement>('.tgp-name')!
    const note = el.querySelector<HTMLElement>('.tgp-type')!
    const range = document.createRange()
    range.selectNodeContents(name)
    const rowStyle = getComputedStyle(el)
    return {
      nameText: name.textContent?.trim() ?? '',
      nameScroll: name.scrollWidth,
      nameClient: name.clientWidth,
      // THE EYE'S TRUTH: the name's box against its text's own width (a box
      // half a pixel short paints an ellipsis while the integers read equal)
      nameBox: name.getBoundingClientRect().width,
      nameTextWidth: range.getBoundingClientRect().width,
      noteScroll: note.scrollWidth,
      noteClient: note.clientWidth,
      rowWidth: el.getBoundingClientRect().width,
      rowPadding: parseFloat(rowStyle.paddingLeft) + parseFloat(rowStyle.paddingRight),
    }
  })
}

test('F7 (fix-grouping-control-and-defect-head): at 390 the add picker\'s "No grouping" row keeps its name whole and its note yields with an ellipsis, never "N…"', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
  await page.getByTestId('group-by-add').click()
  await expect(page.getByTestId('group-by-add-field-')).toBeVisible()
  const m = await pickerRowMeasure(page)
  expect(m.nameText, 'the none row').toBe('No grouping')
  // the name is WHOLE: by the integers and by its box against its text
  expect(m.nameScroll <= m.nameClient, `"No grouping" whole by the integers (scroll ${m.nameScroll}, client ${m.nameClient})`).toBe(true)
  expect(m.nameBox, `"No grouping" whole by its box (${m.nameBox} for ${m.nameTextWidth} of text)`).toBeGreaterThanOrEqual(m.nameTextWidth - 0.01)
  // the NOTE yields: where the row cannot hold name and note, the note is
  // the one clipped (an ellipsis), the name keeping its words
  const needs = 12 + 2 * 8 + m.nameTextWidth + m.noteScroll + m.rowPadding // the mark, the two gaps, the row's padding
  expect(m.rowWidth, 'the 390 row is narrower than the name beside its whole note (the nav column beside it)').toBeLessThan(needs)
  expect(m.noteScroll > m.noteClient, `the note yields, clipped with an ellipsis (scroll ${m.noteScroll}, client ${m.noteClient})`).toBe(true)
  await context.close()
})
