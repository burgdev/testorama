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
import { test, expect, appReady } from './helpers'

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

test('overview: the Overview button leads to the run overview', async ({ page, clean }) => {
  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page.getByTestId('testrun-report')).toBeVisible()
  await page.getByTestId('report-overview-btn').click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns\/[^/]+$/)
  await expect(page.getByTestId('results-table')).toBeVisible()
  clean('report overview back-navigation')
})

test('grouping tabs: switching suite → behaviors rebinds the tree', async ({ page, clean }) => {
  // the journey-charts run carries suite AND story labels (seed-journey.sh)
  await page.locator('a.ref', { hasText: 'journey-charts#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()

  // default grouping (Suites): expand the root level — the seeded suite
  // label becomes the next level (the API wraps unlabeled parent levels
  // in "Unknown …" nodes — ledgered drift, the data sits beneath)
  await page.locator('[data-testid^="tree-node-Unknown"]').first().click()
  await expect(page.locator('[data-testid="tree-node-Journey / Charts"]')).toBeVisible()
  const suiteRoots = await page
    .locator('.tree [data-testid^="tree-node-"]')
    .allTextContents()

  // switch to Behaviors — the tree must REBIND (different levels: epic/
  // feature/story → a different root set, then the story label beneath)
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-behaviors').click()
  await expect(page.locator('[data-testid="tree-node-Unknown epic"]')).toBeVisible()
  const behaviorRoots = await page
    .locator('.tree [data-testid^="tree-node-"]')
    .allTextContents()

  // behavior-based assertion: the hierarchies differ (not pixel order)
  expect(suiteRoots.join('|'), 'suite tree differs from behaviors tree').not.toEqual(
    behaviorRoots.join('|'),
  )
  // and the known leaf is still reachable under the new grouping
  // (Unknown epic → Unknown feature → the story label → the leaf)
  await page.locator('[data-testid="tree-node-Unknown epic"]').click()
  await expect(page.locator('[data-testid="tree-node-Unknown feature"]')).toBeVisible()
  await page.locator('[data-testid="tree-node-Unknown feature"]').click()
  await expect(page.locator('[data-testid="tree-node-Rendering"]')).toBeVisible()
  await page.locator('[data-testid="tree-node-Rendering"]').click()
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
  await page.getByTestId('report-search').fill('api/login')
  // flat list mode replaces the tree: the match is present, non-matches
  // are not (scoped to the FLAT list — the hidden tree's text stays in
  // the DOM under v-show, so report-browser as a whole keeps it)
  const flat = page.locator('.rp-flat')
  await expect(flat).toBeVisible()
  await expect(flat).toContainText('api/login')
  await expect(flat).not.toContainText('perf/load')
  clean('report search')
})
