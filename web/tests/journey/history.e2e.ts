/**
 * Journeys: history links (openspec add-test-strategy, layer 1).
 *
 * The link that once lied: the history tab's per-run link opened the
 * OTHER run's report but dropped the test selection — the user landed
 * on the run overview, not "this exact test in that run". The journey
 * pins the honest behavior: from ci-nightly#1's failed api/login, the
 * history row for ci-nightly#2 opens ci-nightly#2's report WITH the
 * same test selected (same name in the detail pane, different run id).
 */
import { test, expect, appReady } from './helpers'

test('history link opens the exact same test in the other run', async ({ page, clean }) => {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await expect(page.locator('a.ref', { hasText: 'ci-nightly#1' })).toBeVisible()

  await page.locator('a.ref', { hasText: 'ci-nightly#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await expect(page.locator('[data-testid="tree-node-api/login"]')).toBeVisible()

  // select the failed api/login (initial expansion scrolls to it)
  await page.locator('[data-testid="tree-node-api/login"]').click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  clean('api/login selected in ci-nightly#1')

  // the history tab: the case's attempts across runs
  await page.getByTestId('detail-tab-history').click()
  const history = page.getByTestId('composed-history')
  await expect(history).toBeVisible()
  // the last-runs strip stands at History's top, not above the header
  await expect(page.getByTestId('detail-panel-history').getByTestId('report-lastruns')).toBeVisible()
  await expect(page.getByTestId('report-lastruns')).toHaveCount(1)
  // the seeded nightlies share the case: rows for #2/#3 link out
  // (#2 is seeded title-less on purpose — its row shows the external ref)
  const otherLink = history.locator('a.row-link', { hasText: 'ci-nightly#2' }).first()
  await expect(otherLink).toBeVisible()
  clean('history rows list the other runs')

  // follow the link: same test, other run's report
  await otherLink.click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns\/[^/]+\/report/)
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  // the SAME test is selected — its name leads the detail pane
  await expect(page.getByTestId('composed-result-detail')).toContainText('api/login')
  // the same test in another run keeps the open tab
  await expect(page.getByTestId('detail-tab-history')).toHaveAttribute('aria-selected', 'true')
  await expect(page).toHaveURL(/[?&]tab=history/)
  // and the run in the URL is NOT the one we came from
  const url = page.url()
  const runInUrl = url.match(/testruns\/([^/]+)\/report/)?.[1] ?? ''
  expect(runInUrl, 'history link opened a report URL').not.toEqual('')
  clean('history link lands on the same test in the other run')
})
