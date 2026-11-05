/**
 * Journeys: hiding a run (openspec add-test-strategy, layer 1).
 *
 * The law: hide is DESTRUCTIVE-ADJACENT, so it ALWAYS carries a
 * confirmation — never a single mis-click into a hidden run. The
 * journey pins the whole flow on a DEDICATED seeded target
 * (journey-hide#1 — hiding a demo-seed run would change what every
 * other journey sees): 3-dot menu → confirmation modal → hidden state
 * visible in the list → unhide restores it.
 */
import { test, expect, appReady } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await expect(page.locator('a.ref', { hasText: 'journey-hide#1' })).toBeVisible()
})

test('hide via 3-dot: confirmation, hidden from the list, unhide restores', async ({ page, clean }) => {
  // open the dedicated target's report
  await page.locator('a.ref', { hasText: 'journey-hide#1' }).click()
  await expect(page.getByTestId('testrun-report')).toBeVisible()

  // the 3-dot menu offers Hide run… — and hiding ALWAYS confirms first
  await page.getByTestId('report-menu').click()
  await page.locator('.n-dropdown-option', { hasText: /Hide run/ }).click()
  const dialog = page.locator('.rp-confirm, [aria-labelledby="rp-hide-title"]').first()
  await expect(dialog).toBeVisible()
  clean('hide confirmation modal opens')

  // cancel first: the run must still be there
  await page.getByTestId('hide-cancel').click()
  await expect(dialog).toHaveCount(0)

  // now confirm the hide
  await page.getByTestId('report-menu').click()
  await page.locator('.n-dropdown-option', { hasText: /Hide run/ }).click()
  await expect(dialog).toBeVisible()
  await page.getByTestId('hide-confirm').click()
  // the report header reflects the hidden state
  await expect(page.locator('.rp-hidden-tag')).toBeVisible()
  clean('run hidden with confirmation')

  // the default runs list no longer shows it
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Test runs' }).click()
  await expect(page.locator('a.ref', { hasText: 'journey-hide#1' })).toHaveCount(0)

  // the show-hidden toggle brings it back
  await page.getByTestId('show-hidden').click()
  await expect(page.locator('a.ref', { hasText: 'journey-hide#1' })).toBeVisible()
  clean('hidden run behind the toggle')

  // unhide from the report menu restores the default view
  await page.locator('a.ref', { hasText: 'journey-hide#1' }).click()
  await expect(page.getByTestId('testrun-report')).toBeVisible()
  await page.getByTestId('report-menu').click()
  await page.locator('.n-dropdown-option', { hasText: /Unhide run/ }).click()
  await expect(page.getByTestId('hide-confirm')).toBeVisible()
  await page.getByTestId('hide-confirm').click()
  await expect(page.locator('.rp-hidden-tag')).toHaveCount(0)
  clean('unhide restores the run')
})
