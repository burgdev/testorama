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
  await expect(page.getByTestId('defect-list').or(page.getByTestId('triage-queue'))).toBeVisible()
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

test('nav: Settings renders with the build badge (layer 4)', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Settings' }).click()
  await expect(page).toHaveURL(/\/settings$/)
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  // the UI build stamp in the About footer — stale-serving at a glance
  await expect(page.getByTestId('about-ui-build')).toBeVisible()
  // the sidenav footer build badge renders on every page — the UX
  // batch 2 form: an info-icon button whose TOOLTIP carries the stamp
  // (hover/focus opens it; the full sha + build time ride the tip)
  await expect(page.getByTestId('build-badge')).toBeVisible()
  await page.getByTestId('build-badge').hover()
  await expect(page.getByTestId('build-tip')).toBeVisible()
  await expect(page.getByTestId('build-tip')).toContainText(/\b[0-9a-f]{7,}\b/)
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

test('login door renders with the login-unavailable notice (auth=none)', async ({ page, clean }) => {
  await page.goto('/login')
  await expect(page).toHaveURL(/\/login$/)
  await expect(page.locator('main')).toBeVisible()
  // the REASON the 503 allowlist entry exists: auth=none surfaces the
  // honest login-unavailable notice, not a silent blank door
  await expect(page.getByText(/login|unavailable|disabled/i).first()).toBeVisible()
  clean('login page')
})
