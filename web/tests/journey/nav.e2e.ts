/**
 * Journeys: navigation reachability (openspec add-test-strategy,
 * layer 1).
 *
 * The regression that shipped: the Dashboards section existed but no
 * nav item reached it — every gate was green because every gate was
 * targeted. These journeys walk the sidenav as a user: every NAV_ITEM
 * lands on a live section, the project switcher rescopes, and the login
 * door renders — with zero failed fetches on every page.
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

test('nav: Projects leads the nav (formerly Dashboard), Dashboards is 2nd (item 1)', async ({ page, clean }) => {
  const items = page.locator('nav.sidenav a.nav-item')
  // the first two items are Projects then Dashboards (the user's order)
  await expect(items.nth(0)).toContainText('Projects')
  await expect(items.nth(1)).toContainText('Dashboards')
  await page.locator('nav.sidenav a.nav-item', { hasText: /^Projects$/ }).click()
  await expect(page).toHaveURL(/\/projects$/)
  clean('nav Projects')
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

test('nav: Dashboards is reachable (the section that once shipped unreachable)', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Dashboards' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards$/)
  await expect(page.getByRole('heading', { name: 'Dashboards', exact: true })).toBeVisible()
  // empty state or list — both are reachable; the templates are always offered
  await expect(
    page.getByRole('button', { name: /Last test runs|Trends|Quality/ }).first(),
  ).toBeVisible()
  clean('nav Dashboards')
})

test('nav: Settings renders with the build badge (layer 4)', async ({ page, clean }) => {
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Settings' }).click()
  await expect(page).toHaveURL(/\/settings$/)
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  // the UI build stamp in the About footer — stale-serving at a glance
  await expect(page.getByTestId('about-ui-build')).toBeVisible()
  // the sidenav footer badge renders on every page
  await expect(page.getByTestId('build-badge')).toContainText(/build /)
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
