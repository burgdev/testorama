/**
 * Journeys: navigation reachability (openspec add-test-strategy, layer 1).
 *
 * The regression that shipped: the Dashboards section existed but no
 * nav item reached it — every gate was green because every gate was
 * targeted. These journeys walk the sidenav as a user: every NAV_ITEM
 * lands on a live section, the project switcher rescopes, and the login
 * door renders — with zero failed fetches on every page.
 *
 * add-dashboard-refactoring (slices A+B): Projects is GONE from the
 * sidenav (navbar-only: breadcrumb root + switcher footer); Dashboards
 * leads; the dashboards section is the SHELL (tabs + nested routes —
 * /projects/demo/dashboards resolves the landing board, or the
 * template-picker empty state on a project without boards).
 */
import { test, expect, appReady, enterProject, collectFetchFailures } from './helpers'

test.beforeEach(async ({ page }) => {
  // THE WORLD (design 7.2): these journeys assume `demo`. On the global
  // overview the rail's section links open the FIRST known project
  // (`App.vue` settingsProject's items[0] fallback; the listing orders
  // ungrouped projects by id), so a fixture project that sorts before
  // `demo` (audit-cells' audit-pills, left behind in the suite) takes
  // every link (task 5.1's isolated run: nav alone green, nav after
  // audit-cells red on the audit-pills URL). The journeys enter demo by
  // URL first; from inside the project the rail opens the CURRENT one.
  await enterProject(page, 'demo')
  // the rail starts EXPANDED: `nav_collapsed` is a DEVICE pref
  // (`lib/prefs/registry.ts`; per-browser storage, never synced, and
  // the auth=none server keeps no prefs), so a fresh context always
  // starts expanded. The tests asserting expanded-rail chrome (the
  // inline info text, badge chips) state it as the fact it is.
  await expect(page.getByTestId('nav-collapse-toggle')).toHaveAttribute('aria-expanded', 'true')
})

test('landing: /projects renders the projects overview in CARDS by default; the toggle swaps to the list (item 1)', async ({ page, clean }) => {
  // this journey's world is the GLOBAL overview, not a project
  await page.goto('/projects')
  await appReady(page)
  // default view: the project cards (both seeded projects visible)
  const cards = page.getByTestId('projects-cards')
  await expect(cards.getByText('demo', { exact: true })).toBeVisible()
  await expect(cards.getByText('mobile', { exact: true })).toBeVisible()
  // the toggle swaps to the list table and the projects stay reachable
  await page.getByTestId('projects-view-list').click()
  const table = page.getByRole('table')
  await expect(table.getByText('demo', { exact: true })).toBeVisible()
  await expect(table.getByText('mobile', { exact: true })).toBeVisible()
  clean('projects landing')
})

test('nav: Dashboards leads the sidenav; Projects lives in the navbar only (slice A §1.1)', async ({ page, clean }) => {
  // this journey's world is the GLOBAL overview: the crumb root is its door
  await page.goto('/projects')
  await appReady(page)
  const items = page.locator('nav.sidenav a.nav-item')
  // Dashboards is FIRST (the user order: "drop Projects, open with dashboards")
  await expect(items.nth(0)).toContainText('Dashboards')
  // Projects has NO nav item: the breadcrumb root + the switcher footer
  // are the doors (journey-checked below)
  await expect(items.filter({ hasText: /^Projects$/ })).toHaveCount(0)
  await page.locator('nav.crumbs a.crumb.root', { hasText: 'Projects' }).click()
  await expect(page).toHaveURL(/\/projects$/)
  clean('nav breadcrumb root')
})

test('nav: the project switcher footer keeps All projects reachable', async ({ page, clean }) => {
  // this journey's world is the GLOBAL overview (the cards are the way
  // into a project)
  await page.goto('/projects')
  await appReady(page)
  // fix-one-shell M10: the switcher exists only IN PROJECT SCOPE — the
  // journey starts on the global projects overview, so walk into a
  // project first (the cards are the way in), then use the switcher's
  // footer action to come back. On the List anatomy (add-ui-page-anatomy
  // task 3.C) a card is a TorListRow whose ROW is the link (the stretched
  // anchor intercepts a click aimed at the name), so the way in is the
  // link, by its accessible name (the row's parts in visual order)
  // (the curve stays its own control above the row link: the click lands
  // on the name's corner of the card, where a reader aims for the project)
  await page.getByTestId('projects-cards').getByRole('link', { name: /^demo\b/ }).first().click({ position: { x: 24, y: 24 } })
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards/)
  await page.getByTestId('project-switcher').click()
  await page.getByTestId('switcher-all-projects').click()
  await expect(page).toHaveURL(/\/projects$/)
  clean('switcher All projects')
})

test('nav: Test runs lists the seeded runs', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Test runs' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns$/)
  // seeded demo data (web/scripts/demo-seed.sh): ci-nightly + live lanes
  await expect(page.locator('a.ref', { hasText: 'ci-nightly#1' })).toBeVisible()
  await expect(page.locator('a.ref', { hasText: 'live-run-44' })).toBeVisible()
  clean('nav Test runs')
})

test('nav: Test cases lists cases derived from the seeded runs', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Test cases' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/testcases$/)
  // the surface is the LIST now (fix-case-view: the table became the
  // stacked .lscroll rows — cases-list is its testid)
  await expect(page.getByTestId('cases-list')).toBeVisible()
  // a case every seeded nightly carries (web/scripts/demo-seed.sh:
  // api/login). The list is a VIRTUAL window over the health sort
  // (`views/CasesView.vue`: `windowedRows = healthSorted.slice(vStart,
  // vEnd)`), so a seeded case is not necessarily mounted on landing:
  // it is reached the way a user reaches it, through the list's own
  // filter grammar (`lib/filterContexts.ts`, the cases context; the case
  // name field is `name`, an exact match: `lib/caseFields.ts`), typed
  // into TorFilter and committed on Enter
  await page.getByTestId('filter-input').fill('name==api/login')
  await page.getByTestId('filter-input').press('Enter')
  await expect(page.getByTestId('cases-list').getByText('api/login', { exact: true })).toBeVisible()
  clean('nav Test cases')
})

test('nav: Defects renders the triage surface', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Defects' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/defects/)
  // .first(): the defects surface mounts BOTH the list and the triage
  // master-detail under the route crossfade (the same strict-mode guard
  // the dashboards journey below carries) — either one proves the render
  await expect(
    page.getByTestId('defect-list').or(page.getByTestId('triage-queue')).first(),
  ).toBeVisible()
  clean('nav Defects')
})

test('nav: Dashboards opens the shell (the section that once shipped unreachable)', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Dashboards' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards/)
  // slice B: the section is the SHELL — the tab strip is always mounted;
  // the URL resolves the landing board (a redirect leaves /dashboards/)
  await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
  // empty project or populated — all are reachable; the tabs, the
  // read-only default board (runs, no board: fix-false-facts R12) or the
  // picker prove the render. .or().first(): during the landing's
  // redirect both the leaving body and the arriving tab can be in the
  // DOM under the crossfade — strict mode would count 2 matches
  await expect(
    page
      .getByRole('tab')
      .or(page.getByTestId('dashboards-default'))
      .or(page.getByTestId('dashboard-template-picker').getByRole('button'))
      .first(),
  ).toBeVisible()
  clean('nav Dashboards')
})

test('nav: Settings renders with the build stamp (layer 4 + lane G3)', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Settings' }).click()
  // the Settings nav link is project-wired (blocker #1 + 878ca4a:
  // App.vue navTarget resolves /settings?project=<id> so the rail agrees
  // with the user menu) — accept the query, the surface is what matters
  await expect(page).toHaveURL(/\/settings(?:\?|$)/)
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  // the UI build stamp in About, Server's block at the global scope
  // (openspec simplify-settings-sections) — stale-serving at a glance
  await page.getByTestId('settings-scope-global').click()
  await page.getByTestId('settings-nav-server').click()
  await expect(page.getByTestId('about-ui-build')).toBeVisible()
  // lane G3 (the user ruling "when open show the info text, not the
  // button"): the rail's tail shows the stamp INLINE — mono, muted,
  // ellipsized — never a tooltip-button round trip
  const info = page.getByTestId('nav-info-text')
  await expect(info).toBeVisible()
  await expect(info).toContainText(/\b[0-9a-f]{7,}\b/)
  clean('nav Settings')
})

test('project switcher: demo → mobile rescopes the section list', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Test runs' }).click()
  await expect(page.locator('a.ref', { hasText: 'ci-nightly#1' })).toBeVisible()
  await page.getByTestId('project-switcher').click()
  await page.locator('.n-base-select-option', { hasText: /^mobile$/ }).click()
  await expect(page).toHaveURL(/\/projects\/mobile\/testruns$/)
  await expect(page.locator('a.ref', { hasText: 'mobile-e2e#7' })).toBeVisible()
  clean('project switch to mobile')
})

test('nav rail G1: the toggle straddles the divider; the mini rail centers its icons with no horizontal scrollbar', async ({ page, clean }) => {
  // the real-browser evidence for the user's sketch: a bordered circular
  // toggle ON the rail/content line, and a tight 56px mini rail with
  // CENTERED icons (jsdom cannot measure — only the journey can)
  const rail = page.locator('nav.sidenav')
  const toggle = page.getByTestId('nav-collapse-toggle')
  // the rail starts expanded (the beforeEach asserted the fact: the
  // collapsed pref is the device's own, so a fresh context is expanded)
  const railBox = await rail.boundingBox()
  const toggleBox = await toggle.boundingBox()
  expect(railBox).toBeTruthy()
  expect(toggleBox).toBeTruthy()
  // the toggle's CENTER sits ON the divider: the border-right occupies
  // the rail's last 1px, so the line's center is at width - 0.5 — the
  // toggle straddles it within 1px
  const rb = railBox as { x: number; width: number }
  const tb = toggleBox as { x: number; width: number }
  const dividerCenter = rb.x + rb.width - 0.5
  expect(Math.abs(tb.x + tb.width / 2 - dividerCenter)).toBeLessThanOrEqual(1)
  // G5's law (both states): the rail never becomes a horizontal scroll
  // container — overflow visible means no scrollbar can EVER appear (the
  // old in-rail tooltip pushed the rail's scroll box open — the scrollbar
  // the user saw); the MAIN list owns vertical scrolling instead
  const railScroll = () =>
    rail.evaluate((el) => {
      const s = getComputedStyle(el)
      const main = el.querySelector('.nav-main')
      return { x: s.overflowX, mainY: main ? getComputedStyle(main).overflowY : '' }
    })
  const expandedScroll = await railScroll()
  expect(expandedScroll.x).toBe('visible')
  expect(expandedScroll.mainY).toBe('auto')

  // circular, bordered (the "nice border around" affordance)
  // circular → SQUARE (owner round 2026-11-10: "Use a square with small
  // radius for the mini/normal toggle"), bordered (the "nice border
  // around" affordance)
  const toggleStyle = await toggle.evaluate((el) => {
    const s = getComputedStyle(el)
    return { radius: s.borderRadius, bw: s.borderTopWidth }
  })
  expect(toggleStyle.radius).toMatch(/^6px$/) // var(--tor-radius-control)
  expect(toggleStyle.bw).not.toBe('0px')

  // collapse: the mini rail is 56px, icons CENTER in it, no h-scrollbar
  await toggle.click()
  await expect(rail).toHaveClass(/mini/)
  // the rail resize is an animated grid column (200ms) — let it settle
  // before measuring geometry (a mid-transition bounding box reads the
  // tween, not the rail)
  await page.waitForTimeout(400)
  const mini = (await rail.boundingBox()) as { x: number; width: number }
  expect(mini.width).toBeLessThanOrEqual(60)
  const icon = rail.locator('.nav-item .nav-icon').first()
  const iconBox = (await icon.boundingBox()) as { x: number; width: number }
  // CENTERED within 1px (subpixel flex centering can land on .5 steps)
  expect(Math.abs(iconBox.x + iconBox.width / 2 - (mini.x + mini.width / 2))).toBeLessThanOrEqual(1)
  // G5's law holds in the MINI state too (the popover that floats right
  // of the info icon is hidden overflow by design — the rail itself
  // still cannot scroll)
  const miniScroll = await railScroll()
  expect(miniScroll.x).toBe('visible')
  // the MINI-view offset (owner round 2026-11-10: "In mini view you can
  // then use a small offset from the line, so it is not as close to the
  // logo"): the square steps off the divider's center and keeps a real
  // gap from the centered logo (the straddle kissed it at ~1.5px)
  const miniToggle = (await toggle.boundingBox()) as { x: number; width: number }
  const miniDivider = mini.x + mini.width - 0.5
  const toggleCenter = miniToggle.x + miniToggle.width / 2
  expect(toggleCenter).toBeGreaterThan(miniDivider) // OFF the line, rightward
  expect(toggleCenter - miniDivider).toBeLessThanOrEqual(8) // a SMALL offset
  const logo = (await rail.locator('.brand img').boundingBox()) as { x: number; width: number }
  expect(miniToggle.x - (logo.x + logo.width), 'clear of the logo, not kissing it').toBeGreaterThanOrEqual(6)
  // expanded back: the info text returns inline (G3)
  await toggle.click()
  await expect(page.getByTestId('nav-info-text')).toBeVisible()
  clean('nav rail mini geometry')
})

test('nav badges G6: a new run badges Test runs, visiting clears it', async ({ page, clean }) => {
  // start on mobile's dashboards (NOT a visit surface): the baseline
  // stamps now, no badge can pre-exist. This journey states its own
  // world (mobile first, then demo): the beforeEach's demo entry is
  // left by the goto below
  await page.goto('/projects/mobile/dashboards')
  await appReady(page)
  // the rail is expanded (a fresh context's device pref is the default:
  // the beforeEach asserted it); the chip only renders on the expanded rail
  // .first(): during the landing's redirect both the leaving picker and
  // the arriving tabs can be mounted under the crossfade (the existing
  // dashboards journey's strict-mode guard)
  await expect(
    page
      .getByTestId('dashboard-tabs')
      .or(page.getByTestId('dashboards-default'))
      .or(page.getByTestId('dashboard-template-picker'))
      .first(),
  ).toBeVisible()
  const runs = page.locator('nav.sidenav a.nav-item', { hasText: 'Test runs' })
  await expect(runs).toHaveAttribute('aria-label', 'Test runs')

  // a fresh run lands in demo AFTER the baseline stamp
  const resp = await page.request.post('/api/v1/projects/demo/testruns', {
    data: { external_ref: `badge-journey-${Date.now()}`, title: 'badge journey run' },
  })
  expect(resp.ok()).toBeTruthy()

  // switch project (mobile → demo): arm the exact-pathname dashboards GET
  // before clicking demo so we cannot capture /dashboards/templates, then
  // await the landing's settled state (redirected board on a grown seed,
  // the read-only default board on a clean seed: demo has test runs)
  // before clicking Test runs.
  const demoDashboards = page.waitForResponse(
    (r) =>
      r.request().method() === 'GET' &&
      new URL(r.url()).pathname === '/api/v1/projects/demo/dashboards',
  )
  await page.getByTestId('project-switcher').click()
  await page.locator('.n-base-select-option', { hasText: /^demo$/ }).click()
  const dashResp = await demoDashboards
  expect(dashResp.ok(), 'demo dashboards list answered').toBe(true)
  const dashBody = (await dashResp.json()) as { data?: unknown[] }
  if ((dashBody.data?.length ?? 0) > 0) {
    await expect(page).toHaveURL(/\/projects\/demo\/dashboards\/[^/]+$/)
    await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
  } else {
    await expect(page).toHaveURL(/\/projects\/demo\/dashboards$/)
    await expect(page.getByTestId('dashboards-default')).toBeVisible()
  }
  // THE LANDED GRAMMAR (fix-a11y-leftovers D-J; `App.vue`): the link's NAME
  // is `<item> <shown>: <words>` (`navAriaLabel`: the badge's shown form
  // behind the label, so the visible text sits inside the name, WCAG 2.5.3,
  // then the badge's plural words from `stores/navBadges.ts`): "Test runs 1:
  // 1 new test run"; the TITLE is the words alone (`navTitle`: "Test runs,
  // 1 new test run", the old name's form: a mouse user already sees the
  // numbers). The backreference ties the shown count to the words' under
  // the cap (a "99+" would not match, as it should not on one fresh run).
  await expect(runs).toHaveAttribute('aria-label', /^Test runs (\d+): \1 new test runs?$/)
  await expect(runs).toHaveAttribute('title', /^Test runs, \d+ new test runs?$/)
  const shown = /^Test runs (\d+):/.exec((await runs.getAttribute('aria-label')) ?? '')![1]!
  // the chip beside the label, scoped to THIS item, shows the count
  await expect(runs.getByTestId('nav-badge-chip')).toHaveText(shown)

  // visiting the surface clears it immediately (visit-clears, G6).
  // SCOPED to the Test runs item: other surfaces may legitimately
  // carry badges on the shared journey state (a lane's created
  // defect badges Defects) — this journey owns only ITS surface's
  // badge
  await runs.click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns$/)
  await expect(runs).toHaveAttribute('aria-label', 'Test runs')
  await expect(runs).toHaveAttribute('title', 'Test runs')
  await expect(runs.getByTestId('nav-badge-chip')).toHaveCount(0)
  clean('nav badge visit-clears')
})

test('login door renders with the login-unavailable notice (auth=none)', async ({ page, clean }) => {
  await page.goto('/login')
  await expect(page).toHaveURL(/\/login$/)
  await expect(page.locator('main')).toBeVisible()
  // the REASON the 503 allowlist entry exists: auth=none surfaces the
  // honest login-unavailable notice, not a silent blank door
  await expect(page.getByText(/login|unavailable|disabled/i).first()).toBeVisible()
  clean('login page')
})

// The mobile nav journey (fix round → R2/D1: the owner CONFIRMED the
// bottom tab bar — "R2 (shell) now builds the BOTTOM BAR, not the
// drawer"; R3 keeps the law honest here): a dedicated TOUCH context —
// the default fixture context has no hasTouch, and tap() throws
// without it. The zero-failed-fetches law still holds: the guard below
// mirrors helpers.ts (the fixture's `clean` is bound to the fixture
// page, not this one).
test('nav at 390px: the bottom bar is the primary nav (D1), the mini DOT badge on its tab under the landed name and title, and a TAP pins the info popover in the More sheet', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  const page = await context.newPage()
  // the battery's own guard (helpers.ts): the designed probes and every
  // cancellation (`isDesignedAbort`, by failure kind) exempt, the rest counted
  const failures = collectFetchFailures(page)

  // baseline stamps on mobile's dashboards (NOT a visit surface)
  await page.goto('/projects/mobile/dashboards')
  await appReady(page)
  await expect(
    page
      .getByTestId('dashboard-tabs')
      .or(page.getByTestId('dashboards-default'))
      .or(page.getByTestId('dashboard-template-picker'))
      .first(),
  ).toBeVisible()

  // ONE PRIMARY NAV PER TIER (§2.2, D1): at compact the rail unmounts
  // from view (the bottom bar carries its items, badges, tail, space
  // selector and build stamp — the More sheet). The collapse toggle
  // hides with the rail (it governs only the PREF, Opus I1).
  const toggle = page.getByTestId('nav-collapse-toggle')
  await expect(toggle).toBeHidden()
  const rail = page.locator('nav.sidenav')
  await expect(rail).toBeHidden() // D1: the bar is the nav at 390
  const bar = page.locator('[data-testid="bottom-bar"]')
  await expect(bar).toBeVisible()
  const barHeight = (await bar.boundingBox()) as { height: number }
  expect(barHeight.height).toBeGreaterThanOrEqual(52) // thumb targets

  // a fresh run lands in demo AFTER the baseline stamp, then the
  // switcher rescopes to demo — the badge must appear as the DOT form
  const resp = await page.request.post('/api/v1/projects/demo/testruns', {
    data: { external_ref: `badge-mobile-${Date.now()}`, title: 'mobile badge run' },
  })
  expect(resp.ok()).toBeTruthy()
  await page.getByTestId('project-switcher').click()
  await page.locator('.n-base-select-option', { hasText: /^demo$/ }).click()
  await page.waitForTimeout(600) // the nav-badges store refreshes on scope change
  // ONE NAV LAW (the rail's own grammar on the bar's tab): the link's
  // name carries the full meaning, the icon carries the DOT. The landed
  // grammar (D-J; `App.vue` navAriaLabel and navTitle, `toBottomTab` hands
  // the same strings to the bar): the name `Test runs <n>: <n> new test
  // run(s)`, the title the words alone.
  const runs = bar.locator('a.bar-tab', { hasText: 'Test runs' })
  await expect(runs).toHaveAttribute('aria-label', /^Test runs (\d+): \1 new test runs?$/)
  await expect(runs).toHaveAttribute('title', /^Test runs, \d+ new test runs?$/)
  // DOT ONLY (the user ruling, honored at the tier too): the dot sits
  // in the icon slot, NO count chip anywhere in the bar
  await expect(runs.locator('.bar-icon [data-testid="nav-badge-dot"]')).toBeVisible()
  await expect(page.locator('[data-testid="nav-badge-chip"]')).toHaveCount(0)

  // the rail's TAIL (Storage + Settings, the build stamp) rides the
  // More sheet; the build stamp is the sheet's inline TEXT row (the
  // button+popover form belongs to the mini rail — the narrow tier's
  // leg below pins that contract)
  await page.getByTestId('bottombar-more').tap()
  const sheet = page.locator('[data-testid="bottombar-more-sheet"]')
  await expect(sheet).toBeVisible()
  await expect(sheet.getByTestId('nav-info-text')).toBeVisible()
  await expect(sheet.getByTestId('nav-info-btn')).toHaveCount(0)
  await page.keyboard.press('Escape') // the drawer law: Esc closes
  await expect(sheet).toBeHidden()

  expect(failures, 'mobile journey: zero failed fetches').toEqual([])
  await context.close()

  // ── the TAP-PIN contract lives on the MINI RAIL now (the narrow
  // tier, 641–1023: the rail is the nav there, its info row the button
  // + popover form — at compact the bar's More sheet carries the
  // stamp as plain text, so the fix-round touch law lands here) ──
  const narrowCtx = await browser.newContext({
    baseURL,
    viewport: { width: 800, height: 844 },
    hasTouch: true,
  })
  const npage = await narrowCtx.newPage()
  npage.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  await npage.goto('/projects/mobile/dashboards')
  await appReady(npage)
  const nrail = npage.locator('nav.sidenav')
  await expect(nrail).toHaveClass(/mini/) // forced by the tier line (1023)
  await expect(npage.locator('[data-testid="bottom-bar"]')).toHaveCount(0) // the bar is compact-only
  const ninfoBtn = npage.getByTestId('nav-info-btn')
  await expect(ninfoBtn).toBeVisible()
  // THE TAP CONTRACT (fix round): one tap leaves the popover SHOWN —
  // the old hover+focus+click sequence opened and closed it in one
  // gesture; it must stay shown until tapped away.
  // THE CONTRACT'S HOME (design system S6b, 635e4877): the engine is
  // TorPopover `hover-click` (`components/nav/NavInfoItem.vue`: kind
  // "dialog", label "Build info"). The tip span carries NO `shown` class
  // any more (the hand-rolled opacity tip is gone); the popover's own
  // PANEL is the surface (`.tor-pop`, `role="dialog"`, named by its
  // label: `components/ui/TorPopover.vue`), mounted while open or in its
  // 120ms exit fade. So the contract reads: the panel is visible and the
  // button expanded after the tap, gone and collapsed after the tap-away.
  await ninfoBtn.tap()
  const ntip = npage.getByRole('dialog', { name: 'Build info' })
  await expect(ntip).toBeVisible()
  await expect(ntip, 'the popover carries the full build stamp').toContainText(/\b[0-9a-f]{7,}\b/)
  await expect(ninfoBtn).toHaveAttribute('aria-expanded', 'true')
  // the negative window: no hover-close path may fire after the gesture.
  // A bounded ABSENCE check has no fact to poll: 500ms is 3.3x the
  // engine's hover-out delay (HOVER_OUT_MS = 150) and 4x its exit fade
  // (EXIT_MS = 120). Unchanged here (ledgered with the other fixed
  // sleeps), never widened.
  await npage.waitForTimeout(500)
  await expect(ntip).toBeVisible() // still pinned
  await expect(ninfoBtn).toHaveAttribute('aria-expanded', 'true')
  // tap-away closes (the touch-first dismissal): the panel leaves the DOM
  // once the exit fade ends
  await npage.locator('main').tap({ position: { x: 300, y: 300 } })
  await expect(ntip).toHaveCount(0)
  await expect(ninfoBtn).toHaveAttribute('aria-expanded', 'false')

  expect(failures, 'nav journeys: zero failed fetches').toEqual([])
  await narrowCtx.close()
})
