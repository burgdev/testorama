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
import { test, expect, appReady } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/projects')
  await appReady(page)
  // normalize the rail to EXPANDED: nav_collapsed is a server-side pref
  // on the shared anonymous principal (auth=none journey server), so a
  // previous test or run may have left the rail mini — tests asserting
  // expanded-rail chrome (the inline info text, badge chips) start from
  // a known state
  const toggle = page.getByTestId('nav-collapse-toggle')
  if ((await toggle.getAttribute('aria-expanded')) === 'false') {
    await toggle.click()
    await expect(page.locator('.shell')).not.toHaveClass(/mini-nav/)
  }
})

test('landing: /projects renders the projects overview in CARDS by default; the toggle swaps to the list (item 1)', async ({ page, clean }) => {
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
  // fix-one-shell M10: the switcher exists only IN PROJECT SCOPE — the
  // journey starts on the global projects overview, so walk into a
  // project first (the cards are the way in), then use the switcher's
  // footer action to come back
  await page.getByTestId('projects-cards').getByText('demo', { exact: true }).click()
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
  await expect(page.getByTestId('cases-table')).toBeVisible()
  // a case every seeded nightly carries
  await expect(page.getByText('api/login', { exact: true })).toBeVisible()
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
  // empty project or populated — both are reachable; the tabs (or the
  // picker) prove the render. .or().first(): during the landing's
  // redirect both the leaving picker and the arriving tab can be in the
  // DOM under the crossfade — strict mode would count 2 matches
  await expect(
    page.getByRole('tab').or(page.getByTestId('dashboard-template-picker').getByRole('button')).first(),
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
  // the UI build stamp in the About footer — stale-serving at a glance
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
  // the beforeEach normalized the rail to expanded (the shared pref may
  // have been left collapsed by an earlier run)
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
  // stamps now, no badge can pre-exist
  await page.goto('/projects/mobile/dashboards')
  await appReady(page)
  // (the beforeEach normalized the rail to expanded — the chip only
  // renders on the expanded rail)
  // .first(): during the landing's redirect both the leaving picker and
  // the arriving tabs can be mounted under the crossfade (the existing
  // dashboards journey's strict-mode guard)
  await expect(
    page.getByTestId('dashboard-tabs').or(page.getByTestId('dashboard-template-picker')).first(),
  ).toBeVisible()
  const runs = page.locator('nav.sidenav a.nav-item', { hasText: 'Test runs' })
  await expect(runs).toHaveAttribute('aria-label', 'Test runs')

  // a fresh run lands in demo AFTER the baseline stamp
  const resp = await page.request.post('/api/v1/projects/demo/testruns', {
    data: { external_ref: `badge-journey-${Date.now()}`, title: 'badge journey run' },
  })
  expect(resp.ok()).toBeTruthy()

  // switch project (mobile → demo): the badge poll re-asks for demo and
  // the chip appears beside the Test runs label
  await page.getByTestId('project-switcher').click()
  await page.locator('.n-base-select-option', { hasText: /^demo$/ }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards/)
  await expect(runs).toHaveAttribute('aria-label', /Test runs \(\d+ new test runs?\)/)
  await expect(page.getByTestId('nav-badge-chip').first()).toBeVisible()

  // visiting the surface clears it immediately (visit-clears, G6)
  await runs.click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns$/)
  await expect(runs).toHaveAttribute('aria-label', 'Test runs')
  await expect(page.getByTestId('nav-badge-chip')).toHaveCount(0)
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

// The fix-round mobile journey (blocking #1 + #2): a dedicated TOUCH
// context — the default fixture context has no hasTouch, and tap()
// throws without it. The zero-failed-fetches law still holds: the
// guard below mirrors helpers.ts (the fixture's `clean` is bound to
// the fixture page, not this one).
test('nav rail fix round: at 390px the rail is mini with DOT badges, and a TAP pins the info popover', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 390, height: 844 },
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

  // baseline stamps on mobile's dashboards (NOT a visit surface)
  await page.goto('/projects/mobile/dashboards')
  await appReady(page)
  await expect(
    page.getByTestId('dashboard-tabs').or(page.getByTestId('dashboard-template-picker')).first(),
  ).toBeVisible()

  // The breakpoint owns the rail (one rail law, two triggers): the
  // collapse toggle governs only the PREF, so at this width it is
  // HIDDEN (Opus re-verify I1) — assert that instead of driving a
  // control whose click cannot change anything visible.
  const toggle = page.getByTestId('nav-collapse-toggle')
  await expect(toggle).toBeHidden()
  const rail = page.locator('nav.sidenav')
  await expect(rail).toHaveClass(/mini/) // forced by the breakpoint
  await page.waitForTimeout(400) // let the resize transition settle
  const railBox = (await rail.boundingBox()) as { x: number; width: number }
  expect(railBox.width).toBeLessThanOrEqual(60) // the 56px breakpoint rail

  // a fresh run lands in demo AFTER the baseline stamp, then the
  // switcher rescopes to demo — the badge must appear as the DOT form
  const resp = await page.request.post('/api/v1/projects/demo/testruns', {
    data: { external_ref: `badge-mobile-${Date.now()}`, title: 'mobile badge run' },
  })
  expect(resp.ok()).toBeTruthy()
  await page.getByTestId('project-switcher').click()
  await page.locator('.n-base-select-option', { hasText: /^demo$/ }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards/)
  const runs = page.locator('nav.sidenav a.nav-item', { hasText: 'Test runs' })
  await expect(runs).toHaveAttribute('aria-label', /Test runs \(\d+ new test runs?\)/)
  // DOT ONLY (the user ruling, honored at the breakpoint too): the dot
  // sits in the icon slot, NO count chip anywhere in the rail
  await expect(runs.locator('.nav-icon [data-testid="nav-badge-dot"]')).toBeVisible()
  await expect(page.locator('[data-testid="nav-badge-chip"]')).toHaveCount(0)

  // the info row is the BUTTON form (never the expanded inline text)
  const infoBtn = page.getByTestId('nav-info-btn')
  await expect(infoBtn).toBeVisible()
  await expect(page.getByTestId('nav-info-text')).toHaveCount(0)
  // THE TAP CONTRACT (fix round): one tap leaves the popover SHOWN —
  // the old hover+focus+click sequence opened and closed it in one
  // gesture; it must stay shown until tapped away
  await infoBtn.tap()
  const tip = page.getByTestId('nav-build-tip')
  await expect(tip).toHaveClass(/shown/) // the CLASS is the contract (I2)
  await expect(infoBtn).toHaveAttribute('aria-expanded', 'true')
  await page.waitForTimeout(500) // no hover-close path may fire post-tap
  await expect(tip).toHaveClass(/shown/) // still pinned (I2: toBeVisible proved nothing)
  await expect(infoBtn).toHaveAttribute('aria-expanded', 'true')
  // tap-away closes (the touch-first dismissal). The popover's hidden
  // state is the CLASS (opacity 0 — the span stays mounted so
  // aria-describedby always resolves; Playwright's visibility check
  // ignores opacity, so the contract here is the shown class)
  await page.locator('main').tap({ position: { x: 200, y: 300 } })
  await expect(tip).not.toHaveClass(/shown/)
  await expect(infoBtn).toHaveAttribute('aria-expanded', 'false')

  expect(failures, 'mobile journey: zero failed fetches').toEqual([])
  await context.close()
})
