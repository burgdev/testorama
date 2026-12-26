/**
 * Journeys: the two-panel report (openspec add-test-strategy, layer 1).
 *
 * The wiring that once broke: selecting a testrun opened an
 * interstitial instead of THE report, and the grouping control did not
 * rebind the tree. These journeys pin the behavior: run-open lands
 * directly on the two-panel report, the overview is one click away,
 * the grouping tabs REBIND the tree (real label metadata — seeded by
 * web/tests/journey/seed-journey.sh — makes suite vs behaviors trees
 * genuinely differ), and the status tabs filter it.
 */
import { test, expect, appReady, expandGroup, selectResultByName } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await expect(page.locator('a.ref', { hasText: 'ci-nightly#1' })).toBeVisible()
})

test('run-open: selecting a run opens the two-panel report directly', async ({ page, clean }) => {
  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns\/[^/]+\/report/)
  // two panels: the tree sidebar AND the detail pane both live
  await expect(page.getByTestId('testrun-report')).toBeVisible()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  // the seeded failure is expanded (initial-expansion: first-failure)
  await expect(page.locator('[data-testid="tree-node-api/login"]')).toBeVisible()
  // the right pane renders run content (overview of the selected run)
  await expect(page.locator('.rp-right')).toBeVisible()
  clean('run-open two-panel report')
})

test('overview: the report opens ON the overview; the honest back walks one level down per click to the runs list (report-ux-refinements item 2)', async ({ page, clean }) => {
  // THE FACT THE LEVEL BENEATH A CLOSED SELECTION HANGS ON: the run's
  // defects feed. It rides the [run, results] watcher after the boot
  // (debounced, no tab visit needed), and its rows are the run's Defects
  // tab; the tab's own law picks its FIRST row by itself
  // (`TestRunReportView.vue`, `fetchDefects`: "an unpicked tab picks the
  // FIRST row so the composition opens alive"), which sets
  // `selectedDefectId` with no user action. The walk waits for the
  // feed's RESPONSE (never the clock) and reads the run's row count off
  // the wire, then follows the level the product derives from it.
  const feed = page.waitForResponse(
    (r) => r.url().includes('/defects?') && decodeURIComponent(r.url()).includes('filter=testrun=='),
  )
  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page.getByTestId('testrun-report')).toBeVisible()
  // no selection: the OVERVIEW dashboard is the report's default pane
  // (the run-detail route is retired — the overview lives here)
  await expect(page.getByTestId('report-overview-pane')).toBeVisible()
  await expect(page.getByTestId('show-report')).toHaveCount(0) // embedded: we ARE the report
  const defectRows = (((await (await feed).json()) as { page?: { total?: number } }).page?.total) ?? 0

  // THE HONEST BACK (`TestRunReportView.vue`: `onBackButton`, `backLabel`,
  // `backTitle`, and the template's own comment at the button): one level
  // down per click, NEVER disabled, and the bottom level is a
  // DETERMINISTIC destination, the project's runs list (never
  // router.back()). The line that stood here expected the button
  // DISABLED with nothing selected: the honest-back ruling retired that
  // (task 5.7).
  const back = page.getByTestId('report-back-btn')
  const title = async (): Promise<string> => (await back.getAttribute('title')) ?? ''
  await expect(back).toBeEnabled()

  // level: a test selection. `(< back)` closes it -> overview
  await selectResultByName(page, 'api/login')
  await expect(page.getByTestId('report-overview-pane')).toHaveCount(0)
  await expect(back, 'a test selection names the overview one level up').toHaveAttribute('title', 'Back to the run overview')
  await expect(back).toContainText('Overview')
  await back.click()
  await expect(page.getByTestId('report-overview-pane')).toBeVisible()
  await expect(page).not.toHaveURL(/#/)

  // ONE LEVEL DOWN, AND NO FURTHER: the test closed, and the level
  // beneath is the WORLD's to offer. With a defect occurrence in this
  // run (a journey before this one confirmed one of the seed's
  // suggestions: mobileDefectsComments does, ONCE) the tab's self-pick
  // is a level and the button reads "Back to the defects list"; on a
  // fresh seed the row list is empty and the bottom is right there,
  // "Back to test runs". The suite's old red read the first, task 5.1's
  // isolated run the second: the same law, two worlds. The walk follows
  // what the world offers and pins the LADDER: each click pops exactly
  // one tab-local pick and the report STAYS; a rewrite to "enabled"
  // alone would have stayed silent on the level.
  for (let pops = 0; pops < 3; pops++) {
    const at = await title()
    if (at === 'Back to test runs') break
    expect(at, 'a tab-local pick names its list one level up').toMatch(/^Back to the (defects|attachments) list$/)
    if (at === 'Back to the defects list') {
      expect(defectRows, 'a tab-local defect level implies a defect row in the run (the feed the walk waited for)').toBeGreaterThan(0)
    }
    await back.click()
    await expect(page.getByTestId('report-overview-pane'), 'one level down: the pick closed, the report stays').toBeVisible()
  }
  await expect(back, 'the bottom level names its destination').toHaveAttribute('title', 'Back to test runs')
  await expect(back).toContainText('Test runs')
  // nothing selected: back is honestly ENABLED, and names where it goes
  await expect(back).toBeEnabled()
  await expect(page).toHaveURL(/\/report/)

  // from a selection the back verb is the way to the overview (openspec
  // improve-run-view: no second verb beside it)
  await selectResultByName(page, 'api/login')
  await expect(page.getByTestId('report-overview-btn')).toHaveCount(0)
  await back.click()
  await expect(page.getByTestId('report-overview-pane')).toBeVisible()
  await expect(back).toHaveAttribute('title', 'Back to test runs')

  // THE BOTTOM CLICK: deterministic, the project's runs list
  await back.click()
  await expect(page).toHaveURL((u) => u.pathname.endsWith('/projects/demo/testruns'))
  await expect(page.locator('a.ref', { hasText: 'ci-nightly#1' })).toBeVisible()
  await expect(page.getByTestId('testrun-report')).toHaveCount(0)
  clean('report overview default + the honest back ladder')
})

test('grouping tabs: switching suite → behaviors rebinds the tree', async ({ page, clean }) => {
  // the journey-charts run carries suite AND story labels (seed-journey.sh)
  await page.locator('a.ref', { hasText: 'journey-charts#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()

  // the walk starts from Suites explicitly so the tree below is
  // deterministic: on this server the pick is a per-browser preference
  // (auth=none keeps no server prefs, task 5.1's evidence), so a fresh
  // context starts at the project's default and nothing is carried over
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()
  // THE FACT between a pick and the next open: the pick closed the menu
  // (its options leave the DOM when the popover's 120ms exit fade ends:
  // `components/ui/TorPopover.vue`, EXIT_MS). A trigger click landing
  // INSIDE that fade is swallowed in the controlled mode the sidebar
  // uses (measured by task 5.1: swallowed up to +100ms, reopened from
  // +135ms; `report-group-menu.window.log`), and a journey on a quiet box
  // lands there. The wait is on the close as a fact, never on the clock.
  await expect(page.getByTestId('tree-group-suite')).toHaveCount(0)

  // default grouping (Suites): the parity law skips "Unknown" wrapper
  // levels, so the seeded suite label IS the root (all results labeled)
  await expect(page.locator('[data-testid="tree-node-Journey / Charts"]')).toBeVisible()
  const suiteRoots = await page
    .locator('.tree [data-testid^="tree-node-"]')
    .allTextContents()

  // switch to Behaviors — the tree must REBIND to the story-derived
  // hierarchy (add-grouping-settings' unknown-level skip: no "Unknown
  // feature" wrapper — the labeled story level IS the root)
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-behaviors').click()
  await expect(page.locator('[data-testid="tree-node-Rendering"]')).toBeVisible()
  const behaviorRoots = await page
    .locator('.tree [data-testid^="tree-node-"]')
    .allTextContents()

  // behavior-based assertion: the hierarchies differ (not pixel order)
  expect(suiteRoots.join('|'), 'suite tree differs from behaviors tree').not.toEqual(
    behaviorRoots.join('|'),
  )
  // and the known leaf is still reachable under the new grouping
  await expandGroup(page, 'Rendering')
  await expect(page.locator('[data-testid="tree-node-charts/echarts-renders"]')).toBeVisible()
  clean('grouping tabs rebind the tree')
})

test('status tabs: the failed tab narrows the tree to failures', async ({ page, clean }) => {
  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page.locator('[data-testid="tree-node-api/login"]')).toBeVisible()
  // passed leaf present before filtering (checkout is a suite/group root
  // child — assert via the flat presence of a passed test name)
  await page.getByTestId('status-failed').click()
  // the failed tab filters: api/login (failed) stays, api/logout (passed) is gone
  await expect(page.locator('[data-testid="tree-node-api/login"]')).toBeVisible()
  await expect(page.locator('[data-testid="tree-node-api/logout"]')).toHaveCount(0)
  clean('status tab filters the tree')
})

test('search: the report search narrows to matching results', async ({ page, clean }) => {
  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  // fix-filter-round-2: the search bar is TorFilter (run-results) —
  // typed text commits on Enter (the words/tags/message: grammar)
  await page.getByTestId('filter-input').fill('api/login')
  await page.getByTestId('filter-input').press('Enter')
  // flat list mode replaces the tree: the match is present, non-matches
  // are not (scoped to the FLAT list — the hidden tree's text stays in
  // the DOM under v-show, so report-browser as a whole keeps it)
  const flat = page.locator('.rp-flat')
  await expect(flat).toBeVisible()
  await expect(flat).toContainText('api/login')
  await expect(flat).not.toContainText('perf/load')
  clean('report search')
})

/**
 * add-report-refinements lane B+E journeys: the draggable split + full
 * fill (item 3+4, wide-viewport assertions at 1920 AND 2560), the
 * multi-status SET filter (item 10 — the real server-side RSQL), and
 * the tag/label popup composing into the search bar (item 11).
 */
test('multi-status (item 10): Failed AND Broken compose one in= filter; the last untoggle falls back to Total; Total clears', async ({ page, clean }) => {
  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await expect(page.locator('[data-testid="tree-node-api/login"]')).toBeVisible()

  const treeUrls: string[] = []
  page.on('request', (req) => {
    if (req.url().includes('/results/tree')) treeUrls.push(decodeURIComponent(req.url()))
  })
  const lastUrl = () => treeUrls.at(-1) ?? ''

  await page.getByTestId('status-broken').click()
  await page.getByTestId('status-failed').click()
  // the wire carries the SET: one in= constraint ORing both members
  await expect
    .poll(() => lastUrl().includes('status=in=(failed,broken)'))
    .toBe(true)
  // per-button on-states: both pressed, Total is not (no slider thumb)
  await expect(page.getByTestId('status-failed')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByTestId('status-broken')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByTestId('status-total')).toHaveAttribute('aria-pressed', 'false')
  await expect(page.locator('.rp-seg-thumb')).toHaveCount(0)
  // the tree keeps the failed leaf, drops the passed sibling
  await expect(page.locator('[data-testid="tree-node-api/login"]')).toBeVisible()
  await expect(page.locator('[data-testid="tree-node-api/logout"]')).toHaveCount(0)

  // untoggling the LAST status falls back to Total (everything back)
  await page.getByTestId('status-broken').click()
  await page.getByTestId('status-failed').click()
  await expect(page.getByTestId('status-total')).toHaveAttribute('aria-pressed', 'true')
  await expect
    .poll(() => !lastUrl().includes('status='))
    .toBe(true)
  await expect(page.locator('[data-testid="tree-node-api/logout"]')).toBeVisible()

  // two picks again, then Total CLEARS both
  await page.getByTestId('status-failed').click()
  await page.getByTestId('status-broken').click()
  await page.getByTestId('status-total').click()
  await expect(page.getByTestId('status-failed')).toHaveAttribute('aria-pressed', 'false')
  await expect(page.getByTestId('status-broken')).toHaveAttribute('aria-pressed', 'false')
  await expect
    .poll(() => !lastUrl().includes('status='))
    .toBe(true)
  clean('multi-status filter set')
})

test('split + fill (items 3+4): the divider resizes the LEFT pane, width persists, and the detail fills it at 1920 AND 2560px', async ({ page, clean }) => {
  // two full viewport iterations (loads + reloads + drags) outrun the
  // default 30s — the hide journey's 90s precedent
  test.setTimeout(90_000)
  // The FILL law is pane-relative: the detail body spans its pane minus
  // the tree minus the 6px divider track — verified at BOTH widths. (The
  // ABSOLUTE no-cap check at 2560 — body > 1200px — is BLOCKED on lane
  // A+D's item-2: under nav=on the shell's .content column caps the
  // report at 1440px (1392 measured at 1920 AND 2560, centered), and
  // their ?nav=0 / ?embed=1 bare paths do not currently render the
  // report — mid-flight. Flagged in the lane report.)
  for (const vp of [
    { width: 1920, height: 1080 },
    { width: 2560, height: 1440 },
  ]) {
    await page.setViewportSize(vp)
    await page.goto('/projects/demo/testruns')
    // WHAT EACH ITERATION STARTS FROM (the product's truth; task 5.4's
    // fix round): the first iteration opens the report on the DEFAULT
    // split, the second on the previous iteration's pick, 240px (its
    // Home key). The pick lives in the prefs store's DEVICE bucket
    // under `split.report` (`composables/useSplitWidth.ts`: the
    // surface's storage key names that registry entry), and the store
    // reads a device pref ONLY from its in-memory snapshot: the boot
    // read at module import (`stores/prefs.ts`, prefBoot), taken again
    // on another tab's storage event, on the store's own write, or on
    // a reboot (`read()`, `resetLayout`). An edit of localStorage after
    // the page has loaded reaches no snapshot (measured on the isolated
    // copy: the key gone from storage, the report still at 240px), so
    // the block that stood here, deleting the entry after this goto,
    // cleared nothing. Nothing below needs the default: the fill law is
    // PANE-relative and holds from any pick, and the drag, the arrow
    // key and the Home key each set their own width. The two iterations
    // thus cover two picks, the default at 1920 and a stored one at
    // 2560, where the 240px tree gives the detail its widest pane. The
    // product's own path back to the default is Reset layout
    // (`resetLayout`, Preferences -> Connection & data). The old
    // `tor.report.treeWidth` key is a LEGACY key the store migrated
    // once (`stores/prefs.ts`, LEGACY_MAP): nothing reads it any more.
    await appReady(page)
    await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
    await expect(page.getByTestId('testrun-report')).toBeVisible()

    const split = page.getByTestId('report-split')
    await expect(split).toBeVisible()
    await expect(split).toHaveAttribute('role', 'separator')

    // ITEM 4 — the fill: no max-width cap. The body must span the whole
    // detail pane (pane − tree − the 6px divider track); the old 110ch
    // cap pinned it near ~900px regardless of pane size. The nav=on shell
    // owns its own chrome width (lane A+D, item 2), so the fill law is
    // PANE-relative — and at 2560 the pane clears any ~900px cap outright.
    await selectResultByName(page, 'api/login')
    const rp = await page.locator('.rp').boundingBox()
    const tree = await page.locator('.rp-left').boundingBox()
    const body = await page.locator('.rp-detail-body').boundingBox()
    expect(
      Math.abs(body!.width - (rp!.width - tree!.width - 6)),
      `detail fills the pane at ${vp.width}px (pane ${rp!.width}, tree ${tree!.width}, body ${body!.width})`,
    ).toBeLessThanOrEqual(4)

    // FIX ROUND (height overflow): the report fits the shell\u2019s content
    // box at BOTH widths — .rp height \u2264 .content clientHeight and the
    // content pane never grows its own scrollbar (the old 100dvh there
    // overflowed by the topbar and scrolled the whole report)
    const fit = await page.evaluate(() => {
      const content = document.querySelector('main.content') as HTMLElement | null
      const rpEl = document.querySelector('.rp') as HTMLElement | null
      if (!content || !rpEl) return null
      return {
        rp: rpEl.getBoundingClientRect().height,
        content: content.clientHeight,
        spill: content.scrollHeight - content.clientHeight,
      }
    })
    expect(fit, `report fits the content box at ${vp.width}px`).not.toBeNull()
    expect(fit!.rp, `rp \u2264 content clientHeight at ${vp.width}px (rp ${fit!.rp}, content ${fit!.content})`).toBeLessThanOrEqual(fit!.content + 0.5)
    expect(fit!.spill, `content pane does not scroll at ${vp.width}px`).toBeLessThanOrEqual(0)

    // ITEM 3 — the drag: pointer to the pane's midpoint width (the
    // width is PANE-relative: clientX minus the pane's left edge — the
    // nav=on shell owns 384px before it), clamped bounds hold
    const rpBox = await page.locator('.rp').boundingBox()
    const box = await split.boundingBox()
    // cd8dc42 replaced the viewport-relative max (viewportW*0.6) with the
    // hard SPLIT_MAX=560 — a 1920px drag to the old midpoint (960px) is
    // mathematically impossible now. Mirror the app constant here.
    const SPLIT_MAX = 560
    const target = Math.min(Math.round(vp.width / 2), SPLIT_MAX)
    await page.mouse.move(box!.x + box!.width / 2, box!.y + 200)
    await page.mouse.down()
    await page.mouse.move(rpBox!.x + target, box!.y + 200, { steps: 8 })
    await page.mouse.up()
    await expect(split).toHaveAttribute('aria-valuenow', String(target))

    // keyboard ±32 + the persistence law: the pick lands in the prefs
    // store's DEVICE bucket under `split.report` (the write is
    // synchronous: `stores/prefs.ts`, `set` -> `writeBucket`), and the
    // reloaded page answers with it
    await split.focus()
    await page.keyboard.press('ArrowRight')
    const stored = String(Math.min(target + 32, SPLIT_MAX))
    await expect(split).toHaveAttribute('aria-valuenow', stored)
    const storedPick = await page.evaluate(() => {
      const bucket = JSON.parse(localStorage.getItem('testorama.prefs.v1:device') ?? '{}') as { values?: Record<string, unknown> }
      return bucket.values?.['split.report']
    })
    expect(String(storedPick), 'the pick persists in the device bucket (split.report)').toBe(stored)
    await page.reload()
    await expect(page.getByTestId('report-split')).toHaveAttribute('aria-valuenow', stored)

    // the bounds: Home floors at the 240px minimum (item 1.2: lowered)
    await page.getByTestId('report-split').focus()
    await page.keyboard.press('Home')
    await expect(page.getByTestId('report-split')).toHaveAttribute('aria-valuenow', '240')
  }
  clean('split + fill wide viewports')
})

test('tag/label popup (item 11): Copy + Filter — Filter composes the token into the search bar', async ({ page, clean }) => {
  // journey-charts#1: the result carries suite/story/package labels
  await page.locator('a.ref', { hasText: 'journey-charts#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await selectResultByName(page, 'charts/echarts-renders')

  // a label value chip opens the tooltip-style action popup: the Labels
  // section stands on the Metadata tab, with what else describes the test
  await page.getByTestId('detail-tab-metadata').click()
  await page.getByTestId('label-value-story:Rendering').click()
  const pop = page.getByTestId('tag-label-popup')
  await expect(pop).toBeVisible()
  await expect(pop.getByTestId('tlp-copy')).toBeVisible()

  // Filter composes story:rendering into the search bar as a
  // label.story chip (fix-filter-round-2: the model is RSQL now) and
  // the flat list narrows to the story's result
  await pop.getByTestId('tlp-filter').click()
  // the Filter action closed the popup: a fact waited on before the
  // reopen below (a click inside the popover's exit fade is swallowed:
  // the grouping-tabs journey's comment names the measurement)
  await expect(pop).toHaveCount(0)
  // the narrow pane holds this one condition whole at rest: the syntax help
  // left the bar (openspec simplify-filter-field, R7), and no +N hides it
  await expect(page.locator('.rp-search .tok.value')).toContainText(/rendering/i)
  await expect(page.getByTestId('filter-overflow')).toHaveCount(0)
  await expect(page.locator('.rp-flat')).toBeVisible()
  await expect(page.locator('.rp-flat')).toContainText('charts/echarts-renders')

  // Esc closes: reopen, Escape, the popup is gone
  await page.getByTestId('label-value-story:Rendering').click()
  await expect(pop).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(pop).toHaveCount(0)

  // FIX ROUND (reopen flicker): clicking the SAME chip again CLOSES —
  // the anchor\u2019s pointerdown is not an outside-close (the capture
  // handler used to close on pointerdown, the click re-opened)
  await page.getByTestId('label-value-story:Rendering').click()
  await expect(pop).toBeVisible()
  await page.getByTestId('label-value-story:Rendering').click()
  await expect(pop).toHaveCount(0)
  clean('tag/label popup filter')
})
