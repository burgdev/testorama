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
 * the totals outgrow the second line, the chips staying beside the title
 * (simplify-phone-lists R4; the rate never leaves its bar);
 * THE TITLE KEEPS A MINIMUM (the second fix round's P1-1): at 390 every
 * row with a distinct title shows it at or above the minimum (eight of
 * the title's own size, read from the computed flex-basis), and totals
 * that cannot fit beside it move with their rate to their own
 * right-aligned line under the title (a third line is fine; a missing
 * title is not);
 * every ref starts at one x (the status part's fixed size: P1-2); the
 * sort strip is ONE control, leading the page's quick row
 * (simplify-phone-lists R2), at the control's height, sentence case, its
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
import { test, expect, appReady, isDesignedAbort } from './helpers'
import type { Browser, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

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
  // the one scroller of the page is the quick row (simplify-phone-lists R2)
  await expect(page.locator('.testruns [data-scroll]:not([data-testid="list-quick-row"])'), `${where}: no scroll-fade scroller`).toHaveCount(0)
  await expect(page.locator('.testruns .pin'), `${where}: no pinned identity column`).toHaveCount(0)
  await expect(page.locator('.testruns [data-fade]'), `${where}: no edge fade`).toHaveCount(0)
}

/** the rows: the two-line form, every part present, every row fitting its width */
async function expectTwoLineRows(page: Page, where: string) {
  const rows = page.locator('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]')
  // THE SETTLED FACT (fix-test-mechanics-batch item 3, the N2 flake): the
  // shape read below reads every row's counts parts non-null, and on a
  // freshly restarted server the first paint can race the counts' mount
  // (the seed's untitled live row — title === ref, no distinct title —
  // is also a LIVE row: its counters ride the SSE patch). The cell waits
  // for the rows' settled fact first: the row set stable across two
  // reads AND every row carrying its counts parts; the clock bounds the
  // fact only, never masking an unsettled read.
  await expect
    .poll(
      async () => {
        const n1 = await rows.count()
        const parts = await rows.evaluateAll((els) =>
          els.every(
            (el) =>
              !!el.querySelector('.tor-list-row-counts .counters') &&
              !!el.querySelector('.rl-rate') &&
              !!el.querySelector('.rl-counts') &&
              !!el.querySelector('.tor-list-row-counts'),
          ),
        )
        const n2 = await rows.count()
        return n1 === n2 && parts ? n1 : -1
      },
      { timeout: 8_000, message: `${where}: the rows settle (the set stable across two reads, every row's counts parts present)` },
    )
    .toBeGreaterThan(0)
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
  // whose totals cannot fit beside the title's minimum and the chips
  // grows a third line by design, the bar and its rate together on their
  // own right-aligned line under the title, the chips staying on the
  // title's line (simplify-phone-lists R4: the counts are no block), and
  // the rate rides the bar's line (its pair), never alone
  const shapes = await rows.evaluateAll((els) =>
    els.map((el) => {
      const r = el.getBoundingClientRect()
      // THE GUARD (item 3: never a crash): the counts parts are read
      // guarded — a row missing one reds BY NAME at the pin below,
      // never as a TypeError thrown inside the browser's evaluate
      const counters = el.querySelector('.tor-list-row-counts .counters')
      const rate = el.querySelector('.rl-rate')
      // the counts part and its group are no boxes (display: contents):
      // the pair is what wraps
      const pair = el.querySelector('.rl-pair')
      const title = el.querySelector('.tor-list-row-title')
      if (!counters || !rate || !pair) {
        return {
          ref: el.querySelector('.ref')?.textContent?.trim() ?? '',
          malformed: true,
          h: Math.round(r.height),
          rateOff: false,
          titled: false,
          titleW: null,
          titleMin: null,
          countsBelow: false,
          countsRight: false,
        }
      }
      const bar = counters.getBoundingClientRect()
      const rateRect = rate.getBoundingClientRect()
      const counts = pair.getBoundingClientRect()
      const tb = title?.getBoundingClientRect()
      return {
        ref: el.querySelector('.ref')?.textContent?.trim() ?? '',
        malformed: false,
        h: Math.round(r.height),
        rateOff: Math.abs(bar.top - rateRect.top) > bar.height,
        titled: !!el.querySelector('.rl-title'),
        titleW: tb ? Math.round(tb.width * 10) / 10 : null,
        titleMin: title ? parseFloat(getComputedStyle(title).flexBasis) : null,
        countsBelow: tb ? counts.top >= tb.bottom - 1 : null,
        countsRight: Math.abs(counts.right - (r.right - parseFloat(getComputedStyle(el).paddingRight))) <= 1,
      }
    }),
  )
  expect(
    shapes.filter((x) => x.malformed).map((x) => x.ref),
    `${where}: every row carries its counts parts (an unsettled row reds by name, never a crashed read)`,
  ).toEqual([])
  const two = shapes.filter((x) => x.h < 48)
  const three = shapes.filter((x) => x.h >= 48)
  expect(two.length, `${where}: the two-line rows (${shapes.map((x) => x.h).join(', ')})`).toBeGreaterThan(0)
  for (const x of three) {
    expect(x.h, `${where}: a taller row is the totals under the title (about 65), nothing else`).toBeLessThan(75)
    expect(x.countsBelow, `${where}: ${x.ref}: a taller row is one whose totals sit under the title`).toBe(true)
    expect(x.countsRight, `${where}: ${x.ref}: the totals on their own line keep the trailing edge`).toBe(true)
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
  const xs = await rows.evaluateAll((els) => [...new Set(els.map((el) => {
    // guarded like the counts parts above: a row missing its identity
    // part reads -1 and reds the one-x pin by name, never a crash
    const id = el.querySelector('.tor-list-row-id')
    return id ? Math.round(id.getBoundingClientRect().left) : -1
  }))])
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

/** Wait until a page fact satisfies `ready` and holds unchanged across two
 *  consecutive reads (fix-test-mechanics-batch-2 item 1; config 8 s bound). */
async function waitStableFact<T>(
  read: () => Promise<T>,
  ready: (v: T) => boolean,
  message: string,
): Promise<T> {
  let prevKey = ''
  let last!: T
  await expect
    .poll(
      async () => {
        const cur = await read()
        last = cur
        if (!ready(cur)) {
          prevKey = ''
          return false
        }
        const key = JSON.stringify(cur)
        const held = key === prevKey
        prevKey = key
        return held
      },
      { message, intervals: [25, 50, 100, 250] },
    )
    .toBe(true)
  return last
}

/** Wait until `targetSel` matches `:hover` (or not), no CSS transitions run
 *  in its subtree, and the computed colour/background of `targetSel` and every
 *  part selector holds unchanged across two consecutive reads (item 1b). */
async function waitHoverAtRest(
  page: Page,
  targetSel: string,
  partSels: string[],
  wantHover: boolean,
  message: string,
): Promise<void> {
  await waitStableFact(
    () =>
      page.evaluate(
        ({ targetSel, partSels }) => {
          const el = document.querySelector<HTMLElement>(targetSel)
          if (!el) return null
          const running = el.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length
          const styles = [targetSel, ...partSels].map((s) => {
            const n = document.querySelector<HTMLElement>(s)
            if (!n) return null
            const cs = getComputedStyle(n)
            return { color: cs.color, bg: cs.backgroundColor, opacity: cs.opacity }
          })
          return { hovered: el.matches(':hover'), running, styles }
        },
        { targetSel, partSels },
      ),
    (v) => v !== null && v.hovered === wantHover && v.running === 0 && v.styles.every((s) => s !== null),
    message,
  )
}

for (const width of [390, 820]) {
  test(`Test runs at ${width}: two-line rows at one title x, no sideways table, the one sort control, the count line through the header`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 })
    await page.goto(`/projects/${PROJECT}/testruns`)
    await appReady(page)
    await page.waitForSelector('[data-testid="testrun-list"]')
    await waitStableFact(
      () =>
        page.evaluate(() => {
          const rows = [...document.querySelectorAll<HTMLElement>('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]')]
          const count = document.querySelector('[data-testid="tor-page-header-count"]')?.textContent ?? ''
          return {
            rows: rows.length,
            count,
            ids: rows.every((r) => r.querySelector('.tor-list-row-id') !== null),
            firstText: rows[0]?.innerText ?? '',
          }
        }),
      (v) => v.rows > 0 && /\d+ test runs?/.test(v.count) && v.ids && /just now|ago/.test(v.firstText),
      `testruns@${width}: the live testrun rows and count settled at rest`,
    )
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
    // below 1024 this list's head is one row (simplify-phone-lists R1): the
    // actions share the title's line at the right, the count under both
    const geo = await header.evaluate((el) => {
      const title = el.querySelector('h1')!.getBoundingClientRect()
      const actions = el.querySelector('[role="toolbar"]')!.getBoundingClientRect()
      const count = el.querySelector('[data-testid="tor-page-header-count"]')!.getBoundingClientRect()
      return { titleTop: title.top, titleBottom: title.bottom, actionsTop: actions.top, actionsBottom: actions.bottom, countTop: count.top, actionsRight: actions.right, headerRight: el.getBoundingClientRect().right }
    })
    expect(geo.actionsTop < geo.titleBottom && geo.actionsBottom > geo.titleTop, `the actions share the title's line at ${width}`).toBe(true)
    expect(geo.countTop, `the count stands under both at ${width}`).toBeGreaterThanOrEqual(Math.max(geo.titleBottom, geo.actionsBottom) - 1)
    expect(Math.abs(geo.actionsRight - geo.headerRight), `the actions are right-aligned at ${width}`).toBeLessThanOrEqual(1)

    // ONE SORT CONTROL (P1-3): at the control's height, sentence case, the
    // current sort named (the default reads "Created"), no aria-sort on
    // a button (the attribute belongs to a column header); its menu is
    // the TorPopover engine's (teleported into the shell's layer
    // container), the keys as menuitemradio, then the direction pair
    const sort = page.getByTestId('testrun-sort-trigger')
    await expect(sort).toBeVisible()
    await expect(page.locator('[data-testid="list-quick-row"] > :first-child'), `testruns@${width}: Sort leads the quick row`).toHaveAttribute('data-testid', 'testrun-sort')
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
    await expect(menu.locator('[role="menuitemradio"]:not([data-testid^="sort-dir-"])'), `testruns@${width}: the keys, the default first, then the table's five`).toHaveText(['Created', 'Verdict', 'Test run', 'Started', 'Run totals', 'Pass rate'])
    await expect(menu.getByTestId('sort-created'), `testruns@${width}: the default is the checked key`).toHaveAttribute('aria-checked', 'true')
    await menu.getByTestId('sort-start').click()
    await expect(page).toHaveURL(/order=start%3Adesc|order=start:desc/)
    await expect(menu).toHaveCount(0)
    await expect(sort, `testruns@${width}: the control names the picked key`).toContainText('Sort: Started')
    // the direction pair: the current key the other way
    await sort.click()
    await expect(menu.getByTestId('sort-dir-desc')).toHaveAttribute('aria-checked', 'true')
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
  // Enter on the row's focused stop, its link, routes to the run's report
  await runRows.first().locator('a.ref').focus()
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

// ── fix-group-by-picker-a11y (design 1 to 4: P1, P2, P3) ───────────────────
// P1 (design 1): the note's ellipsis on the narrow row IS the designed yield
// (F7's D6), and its BOUNDARY is pinned: at 390 and 360 the clipped note stays
// inside the row (the row button's scroll box equals its client box, and the
// list's alike: nothing paints under the nav column) while the option's
// accessible name keeps the note's whole words; at 1440 the note reads whole.
// P2 (design 2): on a row's fill (hovered, the keyboard's active row, the
// picked row) the quiet text reads the SECONDARY tier (the muted-on-fill law,
// L21): in the dark theme the muted pair measured 3.68:1 on the active fill.
// The cells read each quiet text's computed colour against the row's token and
// axe's color-contrast over the panel, scoped, at EVERY impact level.
// P3 (design 3): the listbox's options ARE the row buttons: aria-allowed-role,
// nested-interactive and aria-required-children read zero over the panel (a
// bare `li` was a listitem in a listbox: the no-match note's, the moment a
// search matched nothing); the SEARCH's arrows reach a row and Enter on the
// search picks it (openspec fix-house-picker-models-2, item 1: the options are
// NO tab stops, the milestone picker's model carried; this cell used to Tab
// onto the row, the old law's own road, retired); under a coarse pointer the
// role's floor paints each option 44 tall (32 on a fine pointer) and every
// tap on a row lands on THAT row.

type CellTheme = 'light' | 'dark'
type AxeResult = Awaited<ReturnType<AxeBuilder['analyze']>>
type AxeViolation = AxeResult['violations'][number]

const PANEL = '.tor-pop'
const ADD_LIST = 'group-by-add-list'
const NONE_ROW = 'group-by-add-field-'
const NONE_NAME = 'No grouping One flat list, no groups'
/** the four rules the pins gate; any OTHER rule's finding over the panel is
 *  reported in the record, never swallowed */
const AXE_GATED = ['color-contrast', 'aria-allowed-role', 'nested-interactive', 'aria-required-children']
/** the filter picker's cells gate SIX rules (fix-filter-picker-empty-listbox P2): the four above beside
 *  `aria-valid-attr-value` and `list`; an INCOMPLETE node of the last three over its panel fails the cell
 *  (a childless listbox lands there; an `aria-hidden` note is the no-match cell's DOM read, axe asks a plain list nothing). The group-by picker's cells keep the four. */
const AXE_GATED_FILTER = [...AXE_GATED, 'aria-valid-attr-value', 'list']
const AXE_STRICT_INCOMPLETE = ['aria-required-children', 'aria-valid-attr-value', 'list']
const gatedFor = (panel: string): string[] => (panel === FPANEL ? AXE_GATED_FILTER : AXE_GATED)
const AXE_IMPACTS = ['minor', 'moderate', 'serious', 'critical']

/** a cell's own context: the theme through the app's own key (the Allure
 *  `theme` key in localStorage, useTheme.ts, which the app's mirror rewrites)
 *  with the emulated scheme agreeing, so `data-theme` is the cell's; the
 *  battery's zero-failed-fetches guard rides on the cell's own page */
async function pickerCell(browser: Browser, width: number, touch: boolean, theme: CellTheme) {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width, height: width >= 1000 ? 900 : 844 },
    hasTouch: touch,
    isMobile: touch,
    reducedMotion: 'reduce',
    colorScheme: theme,
  })
  await context.addInitScript((t) => {
    try {
      localStorage.setItem('theme', t)
    } catch {
      /* private mode: the emulated scheme stands */
    }
  }, theme)
  const page = await context.newPage()
  const failures: string[] = []
  page.on('response', (r) => {
    if (r.status() < 400) return
    // the helpers' own exemption: the login door's designed 503 on auth=none
    if (r.request().method() === 'GET' && /\/api\/v1\/auth\/sessions$/.test(r.url()) && r.status() === 503) return
    failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('requestfailed', (r) => {
    // a cancellation is not a failure (the helpers' own law, by failure kind)
    if (isDesignedAbort(r.failure()?.errorText ?? '')) return
    failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`)
  })
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  return { context, page, failures }
}

/** the Test runs add picker open at `path`: its card, the none row, the
 *  registry's group nav (the registries land after the first fetch) */
async function openAddPicker(page: Page, path: string) {
  await page.goto(path)
  await appReady(page)
  await page.getByTestId('group-by-add').click()
  await expect(page.locator(PANEL)).toBeVisible()
  await expect(page.getByTestId(NONE_ROW)).toBeVisible()
  await expect(page.getByTestId('group-by-add-nav-label')).toBeVisible()
  await waitStableFact(
    () =>
      page.evaluate((panelSel) => {
        const panel = document.querySelector<HTMLElement>(panelSel)
        if (!panel) return null
        const r = panel.getBoundingClientRect()
        return {
          running: panel.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length,
          options: panel.querySelectorAll('[role="option"]').length,
          navs: panel.querySelectorAll('.tgp-navrow').length,
          gallery: panel.querySelector('[data-testid="group-by-add-builtin-by-verdict"]') !== null,
          w: Math.round(r.width),
          h: Math.round(r.height),
        }
      }, PANEL),
    (v) => v !== null && v.running === 0 && v.options > 0 && v.navs > 0 && v.gallery && v.w > 0 && v.h > 0,
    'openAddPicker: the group-by picker rows and presets settled at rest',
  )
}

/** the panel's scan: axe over `.tor-pop`, NO impact filtered (the gate's
 *  serious-only habit would pass aria-allowed-role, a minor finding); the
 *  impacts the scan actually covered come back with it (axe blanks
 *  `impact` on passing and inapplicable results, so each rule that ran is
 *  read its own metadata). color-contrast's INCOMPLETE nodes: axe withholds
 *  its verdict there (a one-digit count is "too short to determine if it is
 *  actual text content"; an overlapped node's background "could not be
 *  determined") although it measured the pair, so a MEASURED ratio under the
 *  needed one reds the cell with the violations, and a node axe could not
 *  measure comes back `unverified` for the record (never swallowed) */
async function scanPanel(page: Page, theme: CellTheme, cell: string, panel: string = PANEL) {
  await expect(page.locator('html'), `${cell}: the theme before the scan`).toHaveAttribute('data-theme', theme)
  const results = await new AxeBuilder({ page }).include(panel).analyze()
  const line = (v: AxeViolation): string => `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`
  // every rule that ran lands in one of the four buckets
  const ran = new Set<string>()
  for (const bucket of [results.passes, results.violations, results.incomplete, results.inapplicable]) {
    for (const v of bucket) ran.add(v.id)
  }
  // every rule that ran lands in one of the four buckets; its impact is the
  // engine's own (the registry behind window.axe: axe.getRules() carries
  // none, and the results blank it on passing and inapplicable rules)
  const meta = await page.evaluate(
    () => ((window as unknown as { axe?: { _audit?: { rules: { id: string; impact?: string | null }[] } } }).axe?._audit?.rules ?? []).map((r) => ({ id: r.id, impact: r.impact ?? null })),
  )
  const impacts = new Set<string>()
  for (const m of meta) if (ran.has(m.id) && m.impact) impacts.add(m.impact)
  const rules = gatedFor(panel)
  const gated = results.violations.filter((v) => rules.includes(v.id)).map(line)
  const other = results.violations.filter((v) => !rules.includes(v.id)).map(line)
  const unverified: string[] = []
  let measuredOk = 0
  for (const v of results.incomplete.filter((x) => rules.includes(x.id))) {
    for (const n of v.nodes) {
      if (panel === FPANEL && AXE_STRICT_INCOMPLETE.includes(v.id)) {
        gated.push(`incomplete ${v.id} (axe could not decide: "${n.any?.[0]?.message ?? n.none?.[0]?.message ?? ''}") on ${n.target.join(' ')}`)
        continue
      }
      const d = n.any?.[0]?.data as { contrastRatio?: number | string; expectedContrastRatio?: number | string } | undefined
      const ratio = Number(d?.contrastRatio)
      // axe names the need with its unit ("4.5:1": color-contrast's own data)
      const need = Number(String(d?.expectedContrastRatio).replace(/:1$/, ''))
      if (Number.isFinite(ratio) && ratio > 0 && Number.isFinite(need)) {
        if (ratio < need) {
          gated.push(`measured ${ratio} under ${need} color-contrast (axe incomplete: "${n.any?.[0]?.message ?? ''}") on ${n.target.join(' ')}`)
        } else {
          measuredOk++
        }
      } else {
        unverified.push(`${v.id} on ${n.target.join(' ')}: ${n.any?.[0]?.message ?? ''}`)
      }
    }
  }
  console.log(`axe(scan) ${cell}: ${ran.size} rules ran, impacts ${[...impacts].join(',')} (toolOptions ${JSON.stringify(results.toolOptions)}); gated ${JSON.stringify(gated)}; other ${JSON.stringify(other)}; color-contrast incomplete nodes measured at or above their ratio ${measuredOk}`)
  for (const u of unverified) console.log(`axe(unverified) ${cell}: ${u}`)
  return { gated, other, unverified, impacts: [...impacts], ran: ran.size }
}

/** [P2] color-contrast and [P3] the three role rules: zero over the panel */
async function expectPanelClean(page: Page, theme: CellTheme, cell: string, panel: string = PANEL, logOnly: string[] = []) {
  const scan = await scanPanel(page, theme, cell, panel)
  // a finding named in `logOnly` is reported in the record, never gated (the cell says why)
  for (const l of scan.gated.filter((g) => logOnly.some((id) => g.includes(` ${id} `)))) console.log(`axe(logged, not gated) ${cell}: ${l}`)
  scan.gated = scan.gated.filter((g) => !logOnly.some((id) => g.includes(` ${id} `)))
  expect.soft(scan.impacts, `${cell}: the scan covers every impact level (no impact filtered)`).toEqual(expect.arrayContaining(AXE_IMPACTS))
  expect.soft(scan.gated, `${cell}: [P2] color-contrast and [P3] aria-allowed-role, nested-interactive, aria-required-children (the filter picker's: also aria-valid-attr-value, list) read zero over the panel`).toEqual([])
}

type ColourRead = { sel: string; token: string; bg?: string }

/** [P2] computed colours: each selector's `color` (its own background where
 *  `bg` names a token) against the tokens RESOLVED on that element (a probe
 *  span inside it, removed at once) */
async function expectReads(page: Page, reads: ColourRead[], what: string, panelSel: string = '.tor-pop') {
  const got = await page.evaluate(({ reads, panelSel }) => reads.map((r) => {
    const el = document.querySelector<HTMLElement>(r.sel)
    if (!el || !el.closest(panelSel)) return { found: false as const, sel: r.sel }
    const probe = document.createElement('span')
    probe.style.color = `var(${r.token})`
    if (r.bg) probe.style.backgroundColor = `var(${r.bg})`
    el.appendChild(probe)
    const ps = getComputedStyle(probe)
    const out = {
      found: true as const,
      sel: r.sel,
      color: getComputedStyle(el).color,
      token: ps.color,
      bg: r.bg ? getComputedStyle(el).backgroundColor : undefined,
      bgToken: r.bg ? ps.backgroundColor : undefined,
    }
    probe.remove()
    return out
  }), { reads, panelSel })
  got.forEach((g, i) => {
    const r = reads[i]!
    expect.soft(g.found, `${what}: ${r.sel} is in the panel`).toBe(true)
    if (!g.found) return
    console.log(`colour ${what}: ${r.sel} color ${g.color} (token ${g.token})${r.bg ? `; bg ${g.bg} (token ${g.bgToken})` : ''}`)
    expect.soft(g.color, `${what}: [P2] ${r.sel} reads ${r.token}`).toBe(g.token)
    if (r.bg) expect.soft(g.bg, `${what}: [P2] ${r.sel} fills ${r.bg}`).toBe(g.bgToken)
  })
}

const SECONDARY = '--color-text-secondary'
const testidSel = (testid: string, part = '') => `[data-testid="${testid}"]${part ? ` ${part}` : ''}`

/** [P2] at open: the none row is the keyboard's active row; its note reads
 *  secondary on the fill, its mark keeps muted (the 3:1 non-text law); the
 *  active nav row's count keeps its active text colour */
async function cellAtOpen(page: Page, theme: CellTheme, cell: string) {
  const cls = (await page.getByTestId(NONE_ROW).getAttribute('class')) ?? ''
  console.log(`cell ${cell}: the none row's classes "${cls}"`)
  await expectReads(page, [
    { sel: testidSel(NONE_ROW, '.tgp-type'), token: SECONDARY },
    { sel: testidSel(NONE_ROW, '.tgp-mark'), token: '--color-text-muted' },
    { sel: testidSel('group-by-add-nav-run', '.tgp-navcount'), token: '--color-nav-item-text-active' },
  ], `${cell}: at open (the none row ${/\bactive\b/.test(cls) ? 'active' : 'at rest'}${/\bpicked\b/.test(cls) ? ', picked' : ''})`)
  await expectPanelClean(page, theme, `${cell}: at open`)
}

/** [P2] the keyboard's cursor on a registry row (a scoped search lists the
 *  registry's fields alone): its dotted prefix, its draft tag and its kind
 *  read secondary on the active fill (its KEY inherits the row's own colour:
 *  the primary text, never the muted tier); [P3] a registry section's head
 *  in the list */
async function cellRegistryRow(page: Page, theme: CellTheme, search: string, rowTestid: string, parts: string[], cell: string) {
  await page.getByTestId('group-by-add-search').fill(search)
  const row = page.getByTestId(rowTestid)
  await expect(row, `${cell}: the search lists the row`).toBeVisible()
  if (!/\bactive\b/.test((await row.getAttribute('class')) ?? '')) await page.keyboard.press('ArrowDown')
  await expect(row, `${cell}: the keyboard's cursor is on the row`).toHaveClass(/\bactive\b/)
  expect.soft(await row.getAttribute('aria-selected'), `${cell}: [P3] the option's aria-selected sits on the row button`).toBe('true')
  const head = await page.locator('#tgp-list .tgp-sechead').allInnerTexts()
  console.log(`cell ${cell}: "${rowTestid}" reads "${(await row.innerText()).replace(/\s+/g, ' ')}"; the list's heads ${JSON.stringify(head)}`)
  await expectReads(
    page,
    [
      { sel: testidSel(rowTestid, '.tgp-key'), token: '--color-text-primary' },
      ...parts.map((p) => ({ sel: testidSel(rowTestid, `.${p}`), token: SECONDARY })),
    ],
    `${cell}: the registry row under the cursor`,
  )
  await expectPanelClean(page, theme, `${cell}: a registry row under the cursor, its head in the list`)
}

/** [P2] the pointer on a nav row: a count reads secondary; a row a search
 *  has dimmed reads its LABEL secondary too (the dim rule was declared after
 *  the hover at equal specificity: the label stayed muted on the fill) */
async function cellNavRow(page: Page, theme: CellTheme, navTestid: string, dimmed: boolean, cell: string) {
  const nav = page.getByTestId(navTestid)
  await expect(nav, `${cell}: the nav row is not the active one`).not.toHaveClass(/\bactive\b/)
  if (dimmed) await expect(nav, `${cell}: a search dimmed the nav row`).toHaveClass(/\bdim\b/)
  await nav.hover()
  await waitHoverAtRest(
    page,
    testidSel(navTestid),
    [testidSel(navTestid, '.tgp-navlabel'), testidSel(navTestid, '.tgp-navcount')],
    true,
    `${cell}: the nav row hover transition settled`,
  )
  expect.soft(await nav.evaluate((el) => el.matches(':hover')), `${cell}: the pointer is on the nav row`).toBe(true)
  await expectReads(page, [
    { sel: testidSel(navTestid, '.tgp-navlabel'), token: dimmed ? SECONDARY : '--color-text-primary' },
    { sel: testidSel(navTestid, '.tgp-navcount'), token: SECONDARY },
  ], `${cell}: the nav row under the pointer${dimmed ? ' (dimmed)' : ''}`)
  await expectPanelClean(page, theme, `${cell}: the nav row under the pointer${dimmed ? ' (dimmed)' : ''}`)
}

/** [P2] the pointer on a gallery row: its key and its template tag read
 *  secondary on the hover fill; a PICKED gallery row reads the field row's
 *  picked pair (the accent fill and the active text colour), never its name's
 *  colour on the hover fill */
async function cellGalleryRow(page: Page, theme: CellTheme, cell: string) {
  const row = page.getByTestId('group-by-add-builtin-by-verdict')
  await expect(row, `${cell}: the built-in "by verdict" row is in the gallery`).toBeVisible()
  const picked = /\bpicked\b/.test((await row.getAttribute('class')) ?? '')
  await row.hover()
  await waitHoverAtRest(
    page,
    testidSel('group-by-add-builtin-by-verdict'),
    [testidSel('group-by-add-builtin-by-verdict', '.tgp-gkey'), testidSel('group-by-add-builtin-by-verdict', '.tgp-gtag')],
    true,
    `${cell}: the gallery row hover transition settled`,
  )
  expect.soft(await row.evaluate((el) => el.matches(':hover')), `${cell}: the pointer is on the gallery row`).toBe(true)
  await expectReads(page, [
    { sel: testidSel('group-by-add-builtin-by-verdict'), token: picked ? '--color-nav-item-text-active' : '--color-text-primary', bg: picked ? '--color-accent-bg-subtle' : '--color-control-bg-hover' },
    { sel: testidSel('group-by-add-builtin-by-verdict', '.tgp-gkey'), token: SECONDARY },
    { sel: testidSel('group-by-add-builtin-by-verdict', '.tgp-gtag'), token: SECONDARY },
  ], `${cell}: the ${picked ? 'picked ' : ''}gallery row under the pointer`)
  await expectPanelClean(page, theme, `${cell}: the ${picked ? 'picked ' : ''}gallery row under the pointer`)
}

/** [P3] the listbox's shape, on a real layout: the `-field-` testids on
 *  BUTTON[role=option]s, each inside an li[role=presentation]; no list item
 *  with a role of its own */
async function expectOptionsAreRows(page: Page, cell: string) {
  const shape = await page.getByTestId(ADD_LIST).evaluate((list) => {
    const rows = [...list.querySelectorAll<HTMLElement>('[data-testid^="group-by-add-field-"]')]
    return {
      options: [...list.querySelectorAll('[role="option"]')].map((o) => `${o.tagName}:${(o as HTMLElement).dataset.testid ?? o.id}`),
      rows: rows.map((r) => `${r.tagName}:${r.getAttribute('role')}:${r.parentElement?.getAttribute('role') ?? ''}`),
      liRoles: [...list.querySelectorAll('li')].map((li) => li.getAttribute('role')),
      nested: list.querySelectorAll('[role="option"] button').length,
      labelled: [...list.querySelectorAll('li[aria-labelledby]')].length,
    }
  })
  console.log(`shape ${cell}: ${JSON.stringify(shape)}`)
  expect.soft(shape.rows.length, `${cell}: the option rows render`).toBeGreaterThan(0)
  for (const r of shape.rows) expect.soft(r, `${cell}: [P3] a -field- testid sits on a BUTTON[role=option] inside an li[role=presentation]`).toMatch(/^BUTTON:option:presentation$/)
  expect.soft(shape.options.length, `${cell}: [P3] one option per -field- testid`).toBe(shape.rows.length)
  for (const role of shape.liRoles) expect.soft(role, `${cell}: [P3] a list item takes no role of its own`).toBe('presentation')
  expect.soft(shape.nested, `${cell}: [P3] no option wraps a button`).toBe(0)
  expect.soft(shape.labelled, `${cell}: [P3] no list item names a group`).toBe(0)
}

/** the yield's boundary (design 1), on the none row's BUTTON and on the list */
async function pickerYieldMeasure(page: Page) {
  return page.getByTestId(NONE_ROW).evaluate((el) => {
    const button = (el.closest('button') ?? el) as HTMLElement
    const name = button.querySelector<HTMLElement>('.tgp-name')!
    const note = button.querySelector<HTMLElement>('.tgp-type')!
    const list = button.closest('ul')!
    return {
      nameText: name.textContent?.trim() ?? '',
      nameScroll: name.scrollWidth,
      nameClient: name.clientWidth,
      noteScroll: note.scrollWidth,
      noteClient: note.clientWidth,
      buttonScroll: button.scrollWidth,
      buttonClient: button.clientWidth,
      listScroll: list.scrollWidth,
      listClient: list.clientWidth,
    }
  })
}

/** Chromium's own accessible names for the listbox's options (the engine's
 *  tree, through CDP: the name is the row's content, space-joined) */
async function engineOptionNames(page: Page): Promise<string[]> {
  const cdp = await page.context().newCDPSession(page)
  try {
    const { nodes } = (await cdp.send('Accessibility.getFullAXTree')) as unknown as { nodes: { role?: { value: string }; name?: { value: string } }[] }
    return nodes.filter((n) => n.role?.value === 'option').map((n) => n.name?.value ?? '')
  } finally {
    await cdp.detach()
  }
}

for (const [width, touch] of [[390, true], [360, true], [1440, false]] as const) {
  const tier = `${width}${touch ? ' touch' : ''}`
  test(`P1 (fix-group-by-picker-a11y) at ${tier}: "No grouping" whole, its note yields inside the row (the row's and the list's scroll boxes equal their client boxes), the option's accessible name whole`, async ({ browser }) => {
    const { context, page, failures } = await pickerCell(browser, width, touch, 'light')
    await openAddPicker(page, `/projects/${PROJECT}/testruns`)
    const m = await pickerYieldMeasure(page)
    console.log(`P1 ${tier}: ${JSON.stringify(m)}`)
    // [fix-group-by-picker-body-inset P1] the body fills its card's padding
    // box: its width the card's less 2, one border's width inside each side
    // (the gaps equal), the list's BORDER box (never its client width: a
    // classic scrollbar would shave about 15 px off that at 1440) the body's
    // less 160, the note's room at least 88 at 390 and 58 at 360
    const g = await page.evaluate(() => {
      const box = (e: Element) => {
        const r = e.getBoundingClientRect()
        return { left: r.left, right: r.right, width: r.width }
      }
      const card = document.querySelector('.tor-pop')!
      const body = card.querySelector('.tgp-pop')!
      const list = card.querySelector('[data-testid="group-by-add-list"]')!
      return { card: box(card), body: box(body), list: box(list) }
    })
    console.log(`P1 ${tier}: the body ${JSON.stringify(g)}`)
    expect.soft(Math.abs(g.body.width - (g.card.width - 2)), `${tier}: [P1] the body is the card's padding box (card ${g.card.width}, body ${g.body.width})`).toBeLessThanOrEqual(0.5)
    expect.soft(g.body.left - g.card.left, `${tier}: [P1] the body's left gap is one border`).toBeCloseTo(1, 0)
    expect.soft(g.card.right - g.body.right, `${tier}: [P1] the body's right gap is one border, equal to the left`).toBeCloseTo(1, 0)
    expect.soft(Math.abs(g.list.width - (g.body.width - 160)), `${tier}: [P1] the list's border box is the body's less 160 (list ${g.list.width})`).toBeLessThanOrEqual(0.5)
    if (width === 390) expect.soft(m.noteClient, `${tier}: [P1] the note keeps at least 88`).toBeGreaterThanOrEqual(88)
    if (width === 360) expect.soft(m.noteClient, `${tier}: [P1] the note keeps at least 58`).toBeGreaterThanOrEqual(58)
    // the name is WHOLE, by the integers
    expect(m.nameText, `${tier}: the none row`).toBe('No grouping')
    expect(m.nameScroll <= m.nameClient, `${tier}: "No grouping" whole by the integers (scroll ${m.nameScroll}, client ${m.nameClient})`).toBe(true)
    // the clipped note stays INSIDE the row: the row button's scroll box
    // equals its client box, and the list's alike (nothing paints under the
    // nav column)
    expect(m.buttonScroll, `${tier}: the row button's scroll box equals its client box`).toBe(m.buttonClient)
    expect(m.listScroll, `${tier}: the list's scroll box equals its client box`).toBe(m.listClient)
    // the yield is the DESIGNED one at 390 and 360 (the note clipped) and
    // never the rule at 1440 (the note whole)
    if (width < 1000) {
      expect(m.noteScroll > m.noteClient, `${tier}: the note yields, clipped (scroll ${m.noteScroll}, client ${m.noteClient})`).toBe(true)
    } else {
      expect(m.noteScroll <= m.noteClient, `${tier}: the note reads whole (scroll ${m.noteScroll}, client ${m.noteClient})`).toBe(true)
    }
    // the clip is PAINT alone: the option's accessible name carries the
    // note's whole words, joined by a space (Playwright's role name and
    // Chromium's own tree alike, never a comma)
    const option = page.getByRole('option', { name: NONE_NAME, exact: true })
    await expect(option, `${tier}: an option named "${NONE_NAME}"`).toHaveCount(1)
    expect(await engineOptionNames(page), `${tier}: the engine's own names for the listbox's options`).toContain(NONE_NAME)
    // and the option IS the none row's button (design 3)
    expect.soft(await option.getAttribute('data-testid'), `${tier}: it is the none row`).toBe(NONE_ROW)
    expect(failures, `${tier}: zero failed fetches`).toEqual([])
    await context.close()
  })
}

for (const theme of ['dark', 'light'] as const) {
  test(`P2 + P3 (fix-group-by-picker-a11y), the ${theme} theme at 390 touch: every filled row's quiet text reads the secondary tier and the panel scans clean (color-contrast, aria-allowed-role, nested-interactive, aria-required-children)`, async ({ browser }) => {
    test.setTimeout(150_000)
    const { context, page, failures } = await pickerCell(browser, 390, true, theme)
    const RUNS = `/projects/${PROJECT}/testruns`
    const where = `${theme}@390`

    // A GROUPING SET: the none row is the keyboard's active row on the hover
    // fill (the dark theme's fail cell: the muted pair reads 3.68:1 there)
    await openAddPicker(page, `${RUNS}?group_by=verdict`)
    await expectOptionsAreRows(page, `${where}: at open`)
    await cellAtOpen(page, theme, `${where}: verdict set`)
    await cellRegistryRow(page, theme, 'env.', 'group-by-add-field-env', ['tgp-type'], `${where}: scoped "env."`)
    await cellRegistryRow(page, theme, 'build.', 'group-by-add-field-build.name', ['tgp-prefix', 'tgp-type'], `${where}: scoped "build."`)
    await cellRegistryRow(page, theme, 'label.platform', 'group-by-add-field-label.platform', ['tgp-prefix', 'tgp-tag', 'tgp-type'], `${where}: "label.platform"`)
    // the search above emptied Run, Build and Env: their nav rows are dimmed
    await cellNavRow(page, theme, 'group-by-add-nav-build', true, `${where}: "label.platform" still typed`)
    await page.getByTestId('group-by-add-search').fill('')
    await expect(page.getByTestId('group-by-add-builtin-by-verdict'), `${where}: the gallery is back`).toBeVisible()
    await cellNavRow(page, theme, 'group-by-add-nav-build', false, `${where}: the search cleared`)
    await cellGalleryRow(page, theme, `${where}: verdict set`)

    // THE GROUPING EMPTY: the none row is active and picked at open (the
    // picked fill; the guard beside the fail cell)
    await openAddPicker(page, RUNS)
    await cellAtOpen(page, theme, `${where}: grouping empty`)

    // [P3] a search that matches nothing: the note's list item (a bare `li`
    // was a listitem in a listbox: aria-required-children)
    await page.getByTestId('group-by-add-search').fill('zzzz-no-such-field')
    await expect(page.locator('#tgp-list .tgp-note'), `${where}: the no-match note`).toHaveText('No matching field.')
    await expect(page.getByRole('option'), `${where}: the note reads as no option (the none row alone)`).toHaveCount(1)
    expect.soft(await page.locator('#tgp-list .tgp-note').evaluate((n) => n.parentElement?.getAttribute('role')), `${where}: [P3] the note's list item is presentational`).toBe('presentation')
    await expectPanelClean(page, theme, `${where}: a search that matches nothing`)

    expect(failures, `${where}: zero failed fetches`).toEqual([])
    await context.close()
  })
}

test('P2 + P3 (fix-group-by-picker-a11y), the dark theme at 390 touch: a gallery row that is not picked, under the pointer', async ({ browser }) => {
  test.setTimeout(90_000)
  const { context, page, failures } = await pickerCell(browser, 390, true, 'dark')
  const where = 'dark@390: lifecycle set'
  // ANOTHER GROUPING: the built-in "by verdict" row is not the picked one
  await openAddPicker(page, `/projects/${PROJECT}/testruns?group_by=lifecycle`)
  await cellGalleryRow(page, 'dark', where)
  expect(failures, `${where}: zero failed fetches`).toEqual([])
  await context.close()
})

test('P3 (fix-group-by-picker-a11y) at 390 touch: the options paint 44 tall through the role\'s floor, every tap on a row lands on that row, the search\'s arrows reach a row and Enter on the search picks', async ({ browser }) => {
  test.setTimeout(150_000)
  const { context, page, failures } = await pickerCell(browser, 390, true, 'light')
  const RUNS = `/projects/${PROJECT}/testruns`
  const where = '390 touch'
  await openAddPicker(page, RUNS)

  // THE BOX: each option's painted box stands at least 44 tall (the role's
  // floor: min-height 44), its list item adds no blank, the rows do not
  // overlap, and the list's own box is the content's (no taller than its cap)
  const geo = await page.getByTestId(ADD_LIST).evaluate((list) => {
    const lr = list.getBoundingClientRect()
    return {
      listClientH: list.clientHeight,
      listScrollH: list.scrollHeight,
      clip: { top: Math.max(lr.top, 0), bottom: Math.min(lr.bottom, window.innerHeight), left: lr.left, right: lr.right },
      coarse: window.matchMedia('(pointer: coarse)').matches,
      rows: [...list.querySelectorAll<HTMLElement>('[data-testid^="group-by-add-field-"]')].map((r) => {
        const button = (r.closest('button') ?? r) as HTMLElement
        const b = button.getBoundingClientRect()
        return { testid: r.dataset.testid ?? '', role: button.getAttribute('role'), top: b.top, bottom: b.bottom, left: b.left, right: b.right, h: b.height, w: b.width, liH: button.parentElement!.getBoundingClientRect().height, minHeight: getComputedStyle(button).minHeight }
      }),
    }
  })
  console.log(`P3 ${where}: coarse ${geo.coarse}; the list's client height ${geo.listClientH}, scroll ${geo.listScrollH}; rows ${JSON.stringify(geo.rows.map((r) => [r.testid, r.h, r.minHeight]))}`)
  expect(geo.coarse, `${where}: the cell is a coarse pointer`).toBe(true)
  expect(geo.rows.length, `${where}: the option rows render`).toBeGreaterThan(1)
  for (const r of geo.rows) {
    expect.soft(r.h, `${where}: [P3] ${r.testid || 'the none row'} paints at least 44 tall`).toBeGreaterThanOrEqual(44)
    expect.soft(r.role, `${where}: [P3] ${r.testid || 'the none row'} carries the option role on its button`).toBe('option')
    expect.soft(r.minHeight, `${where}: the floor is the role's (min-height 44)`).toBe('44px')
    expect.soft(Math.abs(r.liH - r.h), `${where}: ${r.testid || 'the none row'}'s list item adds no blank under it (the list's height unchanged: the same pitch)`).toBeLessThanOrEqual(0.5)
  }
  const sorted = [...geo.rows].sort((a, b) => a.top - b.top)
  for (const [i, r] of sorted.slice(1).entries()) {
    expect.soft(r.top, `${where}: the rows' boxes do not overlap (${sorted[i]!.testid || 'none'} ends ${sorted[i]!.bottom}, ${r.testid || 'none'} starts ${r.top})`).toBeGreaterThanOrEqual(sorted[i]!.bottom - 0.5)
  }

  // THE HIT: a sweep over each visible row's painted box, out from its centre
  // to its edges, lands on THAT row at every point (elementFromPoint, never
  // a pseudo-element's computed height). The four corners of the bounding
  // box sit inside the control radius (6): a point 1px in from a rounded
  // corner is nobody's by design, so the corners are read past the radius
  // (8) and the edges 1px in
  const misses = await page.getByTestId(ADD_LIST).evaluate((list, geo) => {
    const misses: string[] = []
    const R = 8
    for (const r of geo.rows) {
      const button = ([...list.querySelectorAll<HTMLElement>('[data-testid^="group-by-add-field-"]')].find((e) => e.dataset.testid === r.testid)?.closest('button') ?? null) as HTMLElement | null
      if (!button) { misses.push(`${r.testid}: no button`); continue }
      if (r.top < geo.clip.top - 0.5 || r.bottom > geo.clip.bottom + 0.5) { misses.push(`${r.testid}: outside the list's visible box`); continue }
      const cx = (r.left + r.right) / 2
      const cy = (r.top + r.bottom) / 2
      const xs = [r.left + 1, r.left + R, (r.left + cx) / 2, cx, (r.right + cx) / 2, r.right - R, r.right - 1]
      const ys = [r.top + 1, r.top + R, (r.top + cy) / 2, cy, (r.bottom + cy) / 2, r.bottom - R, r.bottom - 1]
      const corner = (v: number, a: number, b: number) => Math.abs(v - a) < 0.01 || Math.abs(v - b) < 0.01
      for (const x of xs) for (const y of ys) {
        if (corner(x, r.left + 1, r.right - 1) && corner(y, r.top + 1, r.bottom - 1)) continue // the rounded corner
        const hit = document.elementFromPoint(x, y)
        if (hit !== button && !button.contains(hit)) misses.push(`${r.testid}: (${x.toFixed(1)}, ${y.toFixed(1)}) hits ${hit ? `${hit.tagName.toLowerCase()}.${String(hit.className).split(' ')[0]}` : 'nothing'}`)
      }
    }
    return misses
  }, geo)
  console.log(`P3 ${where}: the hit sweep over ${geo.rows.length} rows: ${misses.length} misses`)
  expect.soft(misses, `${where}: [P3] every point of a row's painted box is that row's own`).toEqual([])

  // A REAL TAP on a row's top edge and on its bottom edge (the role's box:
  // the floor's last pixel), and on the none row's bottom edge
  const rowBox = async () => (await page.locator('[data-testid="group-by-add-list"] [role="option"]').filter({ hasText: 'Lifecycle' }).boundingBox())!
  for (const edge of ['top', 'bottom'] as const) {
    await openAddPicker(page, RUNS)
    await page.getByTestId('group-by-add-search').fill('lifecycle')
    const b = await rowBox()
    console.log(`P3 ${where}: the Lifecycle option's box ${JSON.stringify(b)}; the tap on its ${edge} edge`)
    await page.touchscreen.tap(b.x + b.width / 2, edge === 'top' ? b.y + 1 : b.y + b.height - 1)
    const picked = await page.waitForURL(/group_by=lifecycle/, { timeout: 4_000 }).then(() => true, () => false)
    expect.soft(picked, `${where}: [P3] a tap on the row's ${edge} edge picks THAT row (the URL carries the level)`).toBe(true)
    if (picked) {
      await expect(page.getByTestId('group-by-0'), `${where}: the chip reads the picked level`).toContainText('Lifecycle')
      await expect(page.locator(PANEL), `${where}: the pick closed the picker`).toHaveCount(0)
    }
  }
  await openAddPicker(page, RUNS)
  const none = (await page.locator('[data-testid="group-by-add-list"] [role="option"]').first().boundingBox())!
  await page.touchscreen.tap(none.x + none.width / 2, none.y + none.height - 1)
  expect.soft(await page.locator(PANEL).waitFor({ state: 'detached', timeout: 4_000 }).then(() => true, () => false), `${where}: [P3] a tap on the none row's bottom edge lands on it (the picker closes; nothing changes at zero levels)`).toBe(true)
  expect.soft(new URL(page.url()).searchParams.has('group_by'), `${where}: [P3] the none row's tap changes nothing at zero levels`).toBe(false)

  // THE KEYBOARD: the search's arrows reach the row and Enter on the SEARCH
  // picks it. THE TAB ROAD IS RETIRED (openspec fix-house-picker-models-2,
  // item 1: the options are no tab stops, the milestone picker's model
  // carried): this cell used to Tab onto the row and press Enter on it, the
  // old law's own road ("a Tab stop (focusable)", the unit tier's old pin).
  // The search names its cursor: the row the arrows rest on reads
  // aria-selected and the search's aria-activedescendant names it
  await openAddPicker(page, RUNS)
  const search = page.getByTestId('group-by-add-search')
  await search.fill('lifecycle')
  const lifecycle = page.getByTestId('group-by-add-field-lifecycle')
  await expect(lifecycle, `${where}: the search lists the Lifecycle row`).toBeVisible()
  for (let i = 0; i < 4; i++) {
    if ((await lifecycle.getAttribute('aria-selected')) === 'true') break
    await page.keyboard.press('ArrowDown')
  }
  expect.soft(await lifecycle.getAttribute('aria-selected'), `${where}: [P3] the search's cursor rests on the option row (the arrows' road; the row's Tab stop retired by fix-house-picker-models-2)`).toBe('true')
  expect.soft(await search.getAttribute('aria-activedescendant'), `${where}: [P3] the search names that row`).toBe(await lifecycle.getAttribute('id'))
  expect.soft(await lifecycle.getAttribute('tabindex'), `${where}: [P3] the option is no tab stop`).toBe('-1')
  await page.keyboard.press('Enter')
  await expect(page, `${where}: [P3] Enter on the search picks the cursor's row`).toHaveURL(/group_by=lifecycle/)
  await expect(page.getByTestId('group-by-0')).toContainText('Lifecycle')

  expect(failures, `${where}: zero failed fetches`).toEqual([])
  await context.close()
})

test('P3 (fix-group-by-picker-a11y) at 1440: the options paint 32 tall on a fine pointer (the row height law), the panel scans clean', async ({ browser }) => {
  test.setTimeout(90_000)
  const { context, page, failures } = await pickerCell(browser, 1440, false, 'light')
  const where = '1440'
  await openAddPicker(page, `/projects/${PROJECT}/testruns?group_by=verdict`)
  await expectOptionsAreRows(page, where)
  const box = await page.locator('[data-testid="group-by-add-list"] [role="option"]').evaluateAll((els) => els.map((el) => ({ h: el.getBoundingClientRect().height, minHeight: getComputedStyle(el).minHeight })))
  console.log(`P3 ${where}: the option boxes ${JSON.stringify(box)}; coarse ${await page.evaluate(() => window.matchMedia('(pointer: coarse)').matches)}`)
  expect(box.length, `${where}: the option rows render`).toBeGreaterThan(1)
  for (const b of box) {
    expect(b.h, `${where}: [P3] an option paints 32 tall on a fine pointer`).toBe(32)
    expect(b.minHeight, `${where}: the coarse floor does not reach a fine pointer`).not.toBe('44px')
  }
  await expectPanelClean(page, 'light', `${where}: at open`)
  expect(failures, `${where}: zero failed fetches`).toEqual([])
  await context.close()
})

// [fix-group-by-picker-body-inset P2] the gallery's rows (.tgp-grow) and the nav's (.tgp-navrow) are
// buttons with no role: at a coarse pointer they take the box floor by the picker's OWN coarse rule
// (min-height 44, never .tor-hit: a later sibling's band eats a hit inset between stacked rows), 32
// on a fine pointer
for (const [width, touch] of [[390, true], [360, true], [1440, false]] as const) {
  const tier = `${width}${touch ? ' touch' : ''}`
  test(`P2 (fix-group-by-picker-body-inset) at ${tier}: the gallery's and the nav's rows paint ${touch ? 44 : 32} tall and every point of each is that row's own`, async ({ browser }) => {
    test.setTimeout(120_000)
    const { context, page, failures } = await pickerCell(browser, width, touch, 'light')
    const RUNS = `/projects/${PROJECT}/testruns`
    await openAddPicker(page, RUNS)
    const want = touch ? 44 : 32
    const geo = await page.evaluate(() => {
      return [...document.querySelectorAll<HTMLElement>('.tor-pop .tgp-grow, .tor-pop .tgp-navrow')].map((el, i) => {
        const b = el.getBoundingClientRect()
        const kind = el.classList.contains('tgp-grow') ? 'grow' : 'nav'
        el.dataset.p2 = String(i)
        return { i, kind, h: b.height, minHeight: getComputedStyle(el).minHeight, left: b.left, right: b.right, top: b.top, bottom: b.bottom }
      })
    })
    console.log(`P2 ${tier}: rows ${JSON.stringify(geo.map((r) => [r.kind, r.h, r.minHeight]))}`)
    expect(geo.filter((r) => r.kind === 'grow').length, `${tier}: a gallery row renders`).toBeGreaterThan(0)
    expect(geo.filter((r) => r.kind === 'nav').length, `${tier}: the nav rows render`).toBeGreaterThan(1)
    for (const r of geo) {
      expect.soft(r.h, `${tier}: [P2] a ${r.kind} row paints ${want} tall`).toBeGreaterThanOrEqual(want)
      if (touch) expect.soft(r.minHeight, `${tier}: [P2] a ${r.kind} row's own coarse floor`).toBe('44px')
      else expect.soft(r.h, `${tier}: [P2] a ${r.kind} row paints exactly 32 on a fine pointer`).toBe(32)
    }
    // the sweep: elementFromPoint over each row's painted box, the corners past the 6 px radius; the
    // points stay inside the viewport
    const misses = await page.evaluate((geo) => {
      const out: string[] = []
      const R = 8
      for (const r of geo) {
        const el = document.querySelector<HTMLElement>(`[data-p2="${r.i}"]`)!
        const cx = (r.left + r.right) / 2
        const cy = (r.top + r.bottom) / 2
        const xs = [r.left + 1, r.left + R, (r.left + cx) / 2, cx, (r.right + cx) / 2, r.right - R, r.right - 1].filter((x) => x >= 0 && x < window.innerWidth)
        const ys = [r.top + 1, r.top + R, (r.top + cy) / 2, cy, (r.bottom + cy) / 2, r.bottom - R, r.bottom - 1].filter((y) => y >= 0 && y < window.innerHeight)
        for (const x of xs) for (const y of ys) {
          const nearX = Math.abs(x - (r.left + 1)) < 0.01 || Math.abs(x - (r.right - 1)) < 0.01
          const nearY = Math.abs(y - (r.top + 1)) < 0.01 || Math.abs(y - (r.bottom - 1)) < 0.01
          if (nearX && nearY) continue
          const hit = document.elementFromPoint(x, y)
          if (hit !== el && !el.contains(hit)) out.push(`${r.kind}#${r.i} (${x.toFixed(1)}, ${y.toFixed(1)}) hits ${hit ? `${hit.tagName.toLowerCase()}.${String(hit.className).split(' ')[0]}` : 'nothing'}`)
        }
      }
      return out
    }, geo)
    console.log(`P2 ${tier}: the sweep over ${geo.length} rows: ${misses.length} misses`)
    expect.soft(misses, `${tier}: [P2] every point of a row's painted box is that row's own`).toEqual([])

    if (touch) {
      // a REAL tap 1 px inside a nav row's bottom edge selects THAT group (a row that is not the last)
      const navs = page.locator('.tor-pop .tgp-navrow')
      const target = navs.nth(1)
      const b = (await target.boundingBox())!
      await page.touchscreen.tap(b.x + b.width / 2, b.y + b.height - 1)
      await expect(target, `${tier}: [P2] a tap on a nav row's bottom edge selects that group`).toHaveClass(/\bactive\b/)
      // and 1 px inside a gallery row's bottom edge applies its grouping (URL carries it, the panel closes)
      const grow = page.locator('.tor-pop .tgp-grow').first()
      const g = (await grow.boundingBox())!
      await page.touchscreen.tap(g.x + g.width / 2, g.y + g.height - 1)
      await page.locator(PANEL).waitFor({ state: 'detached', timeout: 4_000 })
      expect.soft(new URL(page.url()).searchParams.has('group_by'), `${tier}: [P2] a tap on a gallery row's bottom edge applies its grouping`).toBe(true)
    }
    expect(failures, `${tier}: zero failed fetches`).toEqual([])
    await context.close()
  })
}

// ── [fix-group-by-picker-body-inset P4] the unified filter picker (TorFilterPicker) wears the grouping
// picker's laws: its quiet text reads the secondary tier on every fill, its options are the row buttons
// of ONE listbox, its options, nav rows and saved rows take the 44 floor at touch (32 on a fine pointer)
const FPANEL = '[data-testid="filter-popover"]'
const SAVED_NAME = 'journey-p4-saved'

/** a saved filter for the cell (the seed carries none): find or create through the filters API; its id
 *  comes back so the cell removes it */
async function ensureSavedFilter(page: Page): Promise<{ id: string; made: boolean }> {
  const list = await page.request.get(`/api/v1/projects/${PROJECT}/filters`)
  const have = ((await list.json()) as { data: { id: string; name: string }[] }).data.find((f) => f.name === SAVED_NAME)
  if (have) return { id: have.id, made: false }
  const res = await page.request.post(`/api/v1/projects/${PROJECT}/filters`, { data: { name: SAVED_NAME, filter: 'verdict==failed', favorite: false } })
  expect(res.ok(), 'the saved filter for the cell is created').toBe(true)
  return { id: ((await res.json()) as { data: { id: string } }).data.id, made: true }
}

async function openFilterPicker(page: Page, path = `/projects/${PROJECT}/testruns`, tab = '') {
  await page.goto(path)
  await appReady(page)
  if (tab) await page.getByRole('tab', { name: tab }).click()
  // the bar's first pointer-down only wakes it from rest (the + shifts under it): the + is clicked
  // until the picker is open, never twice once it is
  await expect(async () => {
    if ((await page.locator(FPANEL).count()) === 0) await page.getByTestId('filter-add').click()
    await expect(page.locator(FPANEL)).toBeVisible({ timeout: 1_000 })
  }).toPass({ timeout: 10_000 })
  await expect(page.getByTestId('filter-picker-search')).toBeVisible()
  await waitStableFact(
    () =>
      page.evaluate((panelSel) => {
        const panel = document.querySelector<HTMLElement>(panelSel)
        if (!panel) return null
        const r = panel.getBoundingClientRect()
        return {
          running: panel.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length,
          rows: panel.querySelectorAll('.tfp-navrow, [role="option"], [data-testid="filter-picker-saved"] .tfp-row').length,
          w: Math.round(r.width),
          h: Math.round(r.height),
        }
      }, FPANEL),
    (v) => v !== null && v.running === 0 && v.rows > 0 && v.w > 0 && v.h > 0,
    'openFilterPicker: the filter picker rows settled at rest',
  )
}

/** the rows' boxes under their floor: each at least `want` tall (44 at touch, 32 fine), and a real tap
 *  1 px inside a nav row's bottom edge selects that group */
async function fpFloors(page: Page, touch: boolean, cell: string) {
  const want = touch ? 44 : 32
  const rows = await page.evaluate(() => {
    const out: { kind: string; testid: string; h: number; minHeight: string; role: string | null }[] = []
    for (const el of document.querySelectorAll<HTMLElement>('[data-testid="filter-picker"] .tfp-navrow, [data-testid="filter-picker"] [role="option"], [data-testid="filter-picker-saved"] .tfp-row')) {
      out.push({ kind: el.classList.contains('tfp-navrow') ? 'nav' : el.getAttribute('role') === 'option' ? 'option' : 'saved', testid: el.dataset.testid ?? el.dataset.template ?? '', h: el.getBoundingClientRect().height, minHeight: getComputedStyle(el).minHeight, role: el.getAttribute('role') })
    }
    return out
  })
  console.log(`P4 ${cell}: floors ${JSON.stringify(rows.map((r) => [r.kind, r.h, r.minHeight]))}`)
  expect.soft(rows.length, `${cell}: rows render`).toBeGreaterThan(0)
  for (const r of rows) {
    if (touch) expect.soft(r.h, `${cell}: [P4] a ${r.kind} row (${r.testid}) paints at least 44 tall`).toBeGreaterThanOrEqual(44)
    else expect.soft(r.h, `${cell}: [P4] a ${r.kind} row (${r.testid}) paints 32 on a fine pointer`).toBe(32)
    if (touch && r.kind !== 'option') expect.soft(r.minHeight, `${cell}: [P4] a ${r.kind} row's own coarse floor`).toBe('44px')
    if (touch && r.kind === 'option') expect.soft(r.minHeight, `${cell}: [P4] an option's floor is the role's`).toBe('44px')
    if (r.kind === 'option') expect.soft(r.role, `${cell}: an option carries the role on its button`).toBe('option')
  }
  void want
}

async function fpNavTap(page: Page, cell: string) {
  const nav = page.getByTestId('filter-picker-nav-run')
  const b = (await nav.boundingBox())!
  await page.touchscreen.tap(b.x + b.width / 2, b.y + b.height - 1)
  await expect(nav, `${cell}: [P4] a tap 1 px inside a nav row's bottom edge selects its group`).toHaveClass(/\bactive\b/)
}

for (const [width, touch, theme] of [[390, true, 'dark'], [390, true, 'light'], [1440, false, 'light']] as const) {
  const tier = `${theme}@${width}${touch ? ' touch' : ''}`
  test(`P4 (fix-group-by-picker-body-inset), the filter picker ${tier}: its quiet text reads the secondary tier on every fill, the panel scans clean, the rows take their floor`, async ({ browser }) => {
    test.setTimeout(180_000)
    const { context, page, failures } = await pickerCell(browser, width, touch, theme)
    const saved = await ensureSavedFilter(page)
    try {
      await openFilterPicker(page)
      const FP = (testid: string, part = '') => testidSel(testid, part)
      // AT OPEN: the Saved pane (a saved filter exists)
      await expect(page.getByTestId('filter-picker-saved').locator('.tfp-row').first(), `${tier}: the Saved pane lists the saved filter`).toBeVisible()
      // THE SAVED PANE OWNS NO ROW OF THE WALK (fix-filter-picker-empty-listbox P1c)
      const savedDom = await page.evaluate(() => {
        const s = document.querySelector('[data-testid="filter-picker-search"]')!
        return {
          list: document.getElementById('tfp-list') !== null,
          expanded: s.getAttribute('aria-expanded'),
          controls: s.getAttribute('aria-controls'),
          navRefs: document.querySelectorAll('[data-testid="filter-picker"] .tfp-navrow[aria-controls]').length,
        }
      })
      expect.soft(savedDom.list, `${tier}: [P1c] the Saved pane has no #tfp-list`).toBe(false)
      expect.soft(savedDom.expanded, `${tier}: [P1c] the search reads collapsed`).toBe('false')
      expect.soft(savedDom.controls, `${tier}: [P1c] the search keeps its reference`).toBe('tfp-list')
      expect.soft(savedDom.navRefs, `${tier}: [P1c] no nav row's reference`).toBe(0)
      await expectPanelClean(page, theme, `${tier}: at open (the Saved pane)`, FPANEL)
      await fpFloors(page, touch, `${tier}: the Saved pane`)
      if (theme === 'dark' || !touch) {
        // THE SAVED ROW under the pointer: its filter text reads secondary
        const saved1 = page.getByTestId('filter-picker-saved').locator('.tfp-row').first()
        await saved1.hover()
        await waitHoverAtRest(
          page,
          '[data-testid="filter-picker-saved"] .tfp-row',
          ['[data-testid="filter-picker-saved"] .tfp-row .tfp-savedfilter', '[data-testid="filter-picker-saved"] .tfp-row .tfp-mark'],
          true,
          `${tier}: the saved row hover transition settled`,
        )
        expect.soft(await saved1.evaluate((el) => el.matches(':hover')), `${tier}: the pointer is on the saved row`).toBe(true)
        await expectReads(page, [
          { sel: '[data-testid="filter-picker-saved"] .tfp-row:hover .tfp-savedfilter', token: SECONDARY },
          { sel: '[data-testid="filter-picker-saved"] .tfp-row:hover .tfp-mark', token: '--color-text-muted' },
        ], `${tier}: the saved row under the pointer`, FPANEL)
        await expectPanelClean(page, theme, `${tier}: the saved row under the pointer`, FPANEL)
      }
      // THE FIELD LIST at rest (a nav click), the options and the nav rows
      await page.getByTestId('filter-picker-nav-status').click()
      await expect(page.locator('#tfp-list')).toBeVisible()
      await waitStableFact(
        () =>
          page.evaluate((panelSel) => {
            const panel = document.querySelector<HTMLElement>(panelSel)
            const list = document.getElementById('tfp-list')
            if (!panel || !list) return null
            const r = list.getBoundingClientRect()
            return {
              running: panel.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length,
              options: list.querySelectorAll('[role="option"]').length,
              w: Math.round(r.width),
              h: Math.round(r.height),
            }
          }, FPANEL),
        (v) => v !== null && v.running === 0 && v.options > 0 && v.w > 0 && v.h > 0,
        `${tier}: the field list rows settled after nav click`,
      )
      await fpFloors(page, touch, `${tier}: the field list`)
      await expectPanelClean(page, theme, `${tier}: at rest (the field list)`, FPANEL)
      // THE OVERRUN (O2): the card against its content, read at rest (the field list), recorded: the
      // deferred overrun at 390 (the spec: 26 px). Every point the cells touch stays inside the viewport
      const over = await page.evaluate(() => {
        const card = document.querySelector('[data-testid="filter-popover"]')!.getBoundingClientRect()
        const list = document.querySelector('#tfp-list')!.getBoundingClientRect()
        const rows = [...document.querySelectorAll('[data-testid="filter-picker"] [role="option"]')].map((e) => e.getBoundingClientRect().right)
        return { card: [card.left, card.right], listRight: list.right, rowsMaxRight: Math.max(...rows, 0), vw: window.innerWidth }
      })
      console.log(`P4 ${tier}: the overrun record ${JSON.stringify(over)}: the rows pass the card's right edge by ${(over.rowsMaxRight - over.card[1]).toFixed(1)} px, the viewport by ${(over.rowsMaxRight - over.vw).toFixed(1)} px`)
      if (touch) await fpNavTap(page, tier)

      if (theme === 'dark' || !touch) {
        // THE CURSOR ON A REGISTRY ROW: its prefix, draft tag and kind secondary; its key the row's colour
        await page.getByTestId('filter-picker-search').fill('build.name')
        const row = page.getByTestId('filter-picker-field-build.name')
        await expect(row, `${tier}: the search lists the registry row`).toBeVisible()
        if (!/\bactive\b/.test((await row.getAttribute('class')) ?? '')) await page.keyboard.press('ArrowDown')
        await expect(row, `${tier}: the cursor is on the row`).toHaveClass(/\bactive\b/)
        expect.soft(await row.getAttribute('aria-selected'), `${tier}: the option's aria-selected sits on the row button`).toBe('true')
        await expectReads(page, [
          { sel: FP('filter-picker-field-build.name', '.tfp-key'), token: '--color-text-primary' },
          { sel: FP('filter-picker-field-build.name', '.tfp-prefix'), token: SECONDARY },
          { sel: FP('filter-picker-field-build.name', '.tfp-type'), token: SECONDARY },
        ], `${tier}: the registry row under the cursor`, FPANEL)
        await expectPanelClean(page, theme, `${tier}: a registry row under the cursor`, FPANEL)

        // A SEARCH THAT DIMS nav rows, the pointer on a dimmed one: label and count secondary, the count's opacity 1
        const dimmed = page.locator('[data-testid="filter-picker"] .tfp-navrow.dim').first()
        await expect(dimmed, `${tier}: the search dimmed a nav row`).toBeVisible()
        const dimTestid = (await dimmed.getAttribute('data-testid'))!
        await dimmed.hover()
        await waitHoverAtRest(
          page,
          FP(dimTestid),
          [FP(dimTestid, '.tfp-navlabel'), FP(dimTestid, '.tfp-navcount')],
          true,
          `${tier}: the dimmed nav row hover transition settled`,
        )
        expect.soft(await dimmed.evaluate((el) => el.matches(':hover')), `${tier}: the pointer is on the dimmed nav row`).toBe(true)
        await expectReads(page, [
          { sel: FP(dimTestid, '.tfp-navlabel'), token: SECONDARY },
          { sel: FP(dimTestid, '.tfp-navcount'), token: SECONDARY },
        ], `${tier}: the dimmed nav row under the pointer`, FPANEL)
        expect.soft(await dimmed.locator('.tfp-navcount').evaluate((el) => getComputedStyle(el).opacity), `${tier}: [P4] the dimmed row's count is opaque (no opacity under 1: L22)`).toBe('1')
        await expectPanelClean(page, theme, `${tier}: the dimmed nav row under the pointer`, FPANEL)
        // the dimmed row AT REST (the pointer away): its count reads the muted tier whole
        await page.getByTestId('filter-picker-search').hover()
        await waitHoverAtRest(
          page,
          FP(dimTestid),
          [FP(dimTestid, '.tfp-navcount')],
          false,
          `${tier}: the dimmed nav row returned to rest after pointer left`,
        )
        await expectReads(page, [{ sel: FP(dimTestid, '.tfp-navcount'), token: '--color-text-muted' }], `${tier}: the dimmed nav row at rest`, FPANEL)
        expect.soft(await dimmed.locator('.tfp-navcount').evaluate((el) => getComputedStyle(el).opacity), `${tier}: [P4] the dimmed count at rest is opaque`).toBe('1')
        await expectPanelClean(page, theme, `${tier}: the dimmed nav rows at rest`, FPANEL)

        // A SEARCH THAT MATCHES NOTHING (fix-filter-picker-empty-listbox P1a/P2): a plain list, its note in a
        // bare item, the search collapsed, the keys acting on nothing, the note's look
        const search = page.getByTestId('filter-picker-search')
        await search.fill('zzzz-no-such-field')
        await expect(page.locator('#tfp-list .tfp-note'), `${tier}: the no-match note`).toHaveText('No matching field.')
        const dom = await page.evaluate(() => {
          const list = document.getElementById('tfp-list')!
          const s = document.querySelector('[data-testid="filter-picker-search"]')!
          return {
            listRole: list.getAttribute('role'),
            itemRole: list.querySelector('.tfp-note')!.closest('li')!.getAttribute('role'),
            hidden: list.querySelector('.tfp-note')!.closest('[aria-hidden]') !== null,
            options: document.querySelectorAll('[data-testid="filter-picker"] [role="option"], [data-testid="filter-picker"] [aria-selected], [data-testid="filter-picker"] [id^="tfp-row-"]').length,
            expanded: s.getAttribute('aria-expanded'),
            controls: s.getAttribute('aria-controls'),
            navRefs: document.querySelectorAll('[data-testid="filter-picker"] .tfp-navrow[aria-controls]').length,
          }
        })
        expect.soft(dom.listRole, `${tier}: [P1a] the empty list wears no role`).toBeNull()
        expect.soft(dom.itemRole, `${tier}: [P1a] the note's list item is bare`).toBeNull()
        expect.soft(dom.hidden, `${tier}: [P1a] the note is not aria-hidden (axe skips a hidden node: no incomplete to read)`).toBe(false)
        expect.soft(dom.options, `${tier}: [P1a] no option, aria-selected or row id`).toBe(0)
        expect.soft(dom.expanded, `${tier}: [P1a] the search reads collapsed`).toBe('false')
        expect.soft(dom.controls, `${tier}: [P1a] the search keeps its reference`).toBe('tfp-list')
        expect.soft(dom.navRefs, `${tier}: [P1a] no nav row's reference`).toBe(0)
        for (const key of ['Enter', 'ArrowDown', 'ArrowUp']) {
          await page.keyboard.press(key)
          await expect(search, `${tier}: [P1a] ${key}: the search stays mounted and focused`).toBeFocused()
          await expect(page.getByTestId('filter-value-commit'), `${tier}: [P1a] ${key}: no value step`).toHaveCount(0)
        }
        const look = await page.locator('#tfp-list .tfp-note').evaluate((n) => {
          const probe = document.createElement('span')
          probe.style.color = 'var(--color-text-muted)'
          n.appendChild(probe)
          const token = getComputedStyle(probe).color
          probe.remove()
          const cs = getComputedStyle(n)
          const li = n.closest('li') as HTMLElement
          return { color: cs.color, token, size: cs.fontSize, padL: cs.paddingLeft, padR: cs.paddingRight, oneLine: n.scrollHeight === n.clientHeight && n.scrollWidth === n.clientWidth && li.scrollWidth === li.clientWidth }
        })
        expect.soft(look.color, `${tier}: [P1a] the note reads the muted token`).toBe(look.token)
        expect.soft(look.size, `${tier}: [P1a] the note is 13 px`).toBe('13px')
        expect.soft([look.padL, look.padR], `${tier}: [P1a] the note's 8 px inset`).toEqual(['8px', '8px'])
        expect.soft(look.oneLine, `${tier}: [P1a] the note sits on one line (scroll box equals client box)`).toBe(true)
        await expectPanelClean(page, theme, `${tier}: a search that matches nothing`, FPANEL)
      }
      expect(failures, `${tier}: zero failed fetches`).toEqual([])
    } finally {
      if (saved.made) await page.request.delete(`/api/v1/projects/${PROJECT}/filters/${saved.id}`)
      await context.close()
    }
  })
}

// the draft tag lives on a LABEL row, and the Test runs filter has no Label group (the spec's cell named
// `label.platform` there: returned to the master): the run view's results filter (context run-results)
// lists the label registry, `platform` a draft kind in the seed. At 1440: the run view's `+` is not
// reachable at 390 (its search sits behind the page's own toggle there) and sits on the Tests tab; the
// fill read is the dark theme's, whatever the width
test('P4 (fix-group-by-picker-body-inset), the run view\'s filter picker dark@1440: a label row under the cursor reads its prefix, draft tag and kind secondary', async ({ browser }) => {
  test.setTimeout(120_000)
  const { context, page, failures } = await pickerCell(browser, 1440, false, 'dark')
  const where = 'dark@1440 (run-results)'
  const list = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)
  const runs = ((await list.json()) as { data: { id: string; name?: string; title?: string }[] }).data
  const run = runs.find((r) => /Nightly regression/.test(r.name ?? r.title ?? '')) ?? runs[1]
  expect(run, 'the seed carries a run with results').toBeTruthy()
  await openFilterPicker(page, `/projects/${PROJECT}/testruns/${run!.id}`, 'Tests')
  await page.getByTestId('filter-picker-search').fill('label.platform')
  const row = page.getByTestId('filter-picker-field-label.platform')
  await expect(row, `${where}: the search lists the label row`).toBeVisible()
  if (!/\bactive\b/.test((await row.getAttribute('class')) ?? '')) await page.keyboard.press('ArrowDown')
  await expect(row, `${where}: the cursor is on the row`).toHaveClass(/\bactive\b/)
  await expectReads(page, [
    { sel: testidSel('filter-picker-field-label.platform', '.tfp-key'), token: '--color-text-primary' },
    { sel: testidSel('filter-picker-field-label.platform', '.tfp-prefix'), token: SECONDARY },
    { sel: testidSel('filter-picker-field-label.platform', '.tfp-tag'), token: SECONDARY },
    { sel: testidSel('filter-picker-field-label.platform', '.tfp-type'), token: SECONDARY },
  ], `${where}: the label row under the cursor`, FPANEL)
  await expectPanelClean(page, 'dark', `${where}: a label row under the cursor`, FPANEL)
  expect(failures, `${where}: zero failed fetches`).toEqual([])
  await context.close()
})

// ── THE STUCK HOVER ON TOUCH (openspec fix-phone-tier-report-and-picker-
//    defects, item 6 / design 6; fix-touch-hover-stick) ──────────────────────
//
// THE FINDING (measured on the tip, cont/item6-touch-hover): at 390 and 820
// touch, both themes, a REAL tap on a group head's toggle painted the hover
// fill (`--color-control-bg-hover`) and it STUCK until a tap elsewhere — 23 of
// 24 fresh contexts (the one miss: the head's node is re-keyed after the
// expansion and the state dies with the old node: a miss is a re-run, never a
// loosened cell). At 1024 and 1440 with a mouse, hover paints the same fill
// and leaving clears it (the baseline). THE RULING: the head controls' two
// hover rules gain the `@media (hover: hover)` guard; the desktop's paint is
// unchanged. THE PINS: at 390 touch, both themes, a tap expands the group and
// the toggle's computed background reads transparent at rest; the 1440 mouse
// pair: hover paints the fill, leaving clears it.

/** the hover fill as the page computes it: a probe element wearing the token (never a literal colour) */
async function hoverFill(page: Page): Promise<string> {
  return page.evaluate(() => {
    const probe = document.createElement('div')
    probe.style.background = 'var(--color-control-bg-hover)'
    document.body.append(probe)
    const bg = getComputedStyle(probe).backgroundColor
    probe.remove()
    return bg
  })
}
const toggleBg = (page: Page) => page.evaluate(() => {
  const el = document.querySelector<HTMLElement>('.ghead-toggle')
  return el ? { bg: getComputedStyle(el).backgroundColor, expanded: el.getAttribute('aria-expanded'), hover: matchMedia('(hover: hover)').matches, coarse: matchMedia('(pointer: coarse)').matches } : null
})

for (const theme of ['light', 'dark'] as const) {
  test(`item 6, the stuck hover at 390 touch (${theme}): a real tap on a group head's toggle expands the group and the toggle's background reads transparent at rest`, async ({ browser }) => {
    // a TOUCH context WITHOUT mobile emulation and WITH motion on: the
    // condition the spec lane measured (23 of 24 fresh contexts stick). Under
    // Chromium's mobile emulation a tap paints no :hover at all, and under
    // reduced motion the expansion re-keys the head's node at once (measured
    // on the tip, A/B: 0 of 4 stick with motion reduced, 3 of 4 with it on):
    // either would let the tip pass
    const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: false, reducedMotion: 'no-preference', colorScheme: theme })
    await context.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode */ } }, theme)
    const page = await context.newPage()
    const failures: string[] = []
    page.on('response', (r) => { if (r.status() >= 400 && !/\/api\/v1\/auth\/sessions$/.test(r.url())) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`) })
    try {
      await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
      await appReady(page)
      await page.locator('.ghead-toggle').first().waitFor({ state: 'visible', timeout: 15000 })
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      await waitStableFact(
        () =>
          page.evaluate(() => {
            const list = document.querySelector<HTMLElement>('[data-testid="testrun-list"]')
            const el = document.querySelector<HTMLElement>('.ghead-toggle')
            if (!el) return null
            const running = (list ?? el).getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length
            return {
              count: document.querySelectorAll('.ghead-toggle').length,
              expanded: el.getAttribute('aria-expanded'),
              bg: getComputedStyle(el).backgroundColor,
              running,
            }
          }),
        (v) => v !== null && v.count > 0 && v.running === 0,
        `${theme} 390: group head toggles settled at rest before tap`,
      )
      const before = await toggleBg(page)
      const fill = await hoverFill(page)
      console.log(`${theme} 390: media (hover: hover)=${before!.hover} (pointer: coarse)=${before!.coarse}; the hover token computes ${fill}; BEFORE bg=${before!.bg} aria-expanded=${before!.expanded}`)
      expect(before!.hover, 'a touch context: no pointer hovers').toBe(false)
      expect(before!.bg).toBe('rgba(0, 0, 0, 0)')
      // THE REAL TAP on the toggle; the head's node may be re-keyed by the expansion: read the FIRST toggle again
      await page.locator('.ghead-toggle').first().tap()
      await waitStableFact(
        () =>
          page.evaluate(() => {
            const list = document.querySelector<HTMLElement>('[data-testid="testrun-list"]')
            const el = document.querySelector<HTMLElement>('.ghead-toggle')
            if (!el) return null
            const running = (list ?? el).getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length
            return {
              expanded: el.getAttribute('aria-expanded'),
              bg: getComputedStyle(el).backgroundColor,
              rows: document.querySelectorAll('[data-testid="testrun-list"] > li').length,
              running,
            }
          }),
        (v) => v !== null && v.expanded === 'true' && v.running === 0,
        `${theme} 390: tap expanded the group and its animations finished at rest`,
      )
      const after = await toggleBg(page)
      console.log(`${theme} 390: AFTER the tap bg=${after!.bg} aria-expanded=${after!.expanded}`)
      expect(after!.expanded, 'the tap expanded the group').toBe('true')
      expect(after!.bg, `${theme}: the toggle keeps its resting paint after the tap (the hover fill ${fill} does not stick)`).toBe('rgba(0, 0, 0, 0)')
      // and a tap elsewhere changes nothing: it was never stuck
      await page.locator('h1').first().tap()
      await waitStableFact(
        () =>
          page.evaluate(() => {
            const el = document.querySelector<HTMLElement>('.ghead-toggle')
            if (!el) return null
            const running = el.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length
            return { expanded: el.getAttribute('aria-expanded'), bg: getComputedStyle(el).backgroundColor, running }
          }),
        (v) => v !== null && v.running === 0,
        `${theme} 390: toggle at rest after tapping heading`,
      )
      expect((await toggleBg(page))!.bg).toBe('rgba(0, 0, 0, 0)')
      expect(failures, 'zero failed fetches').toEqual([])
    } finally {
      await context.close()
    }
  })

  test(`item 6, the hover pair at 1440 with a mouse (${theme}): hovering the toggle paints the fill, leaving clears it (the desktop unchanged)`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce', colorScheme: theme })
    await context.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode */ } }, theme)
    const page = await context.newPage()
    try {
      await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
      await appReady(page)
      await page.locator('.ghead-toggle').first().waitFor({ state: 'visible', timeout: 15000 })
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      await waitStableFact(
        () =>
          page.evaluate(() => {
            const list = document.querySelector<HTMLElement>('[data-testid="testrun-list"]')
            const el = document.querySelector<HTMLElement>('.ghead-toggle')
            if (!el) return null
            const r = el.getBoundingClientRect()
            const running = (list ?? el).getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length
            return {
              count: document.querySelectorAll('.ghead-toggle').length,
              bg: getComputedStyle(el).backgroundColor,
              x: Math.round(r.left),
              y: Math.round(r.top),
              w: Math.round(r.width),
              running,
            }
          }),
        (v) => v !== null && v.count > 0 && v.w > 0 && v.running === 0,
        `${theme} 1440: group head toggles settled at rest before hover`,
      )
      const fill = await hoverFill(page)
      const box = (await page.locator('.ghead-toggle').first().boundingBox())!
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
      await waitHoverAtRest(page, '.ghead-toggle', [], true, `${theme} 1440: hover transition settled on .ghead-toggle`)
      const hovered = await toggleBg(page)
      console.log(`${theme} 1440: hover (hover: hover)=${hovered!.hover}; HOVER bg=${hovered!.bg} (the token ${fill})`)
      expect(hovered!.hover).toBe(true)
      expect(hovered!.bg, `${theme}: hover paints the fill`).toBe(fill)
      await page.mouse.move(box.x + box.width / 2 + 500, box.y + box.height / 2 + 500)
      await waitHoverAtRest(page, '.ghead-toggle', [], false, `${theme} 1440: hover transition cleared after leaving .ghead-toggle`)
      expect((await toggleBg(page))!.bg, `${theme}: leaving clears it`).toBe('rgba(0, 0, 0, 0)')
    } finally {
      await context.close()
    }
  })
}
