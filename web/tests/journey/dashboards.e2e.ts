/**
 * Journeys: dashboards (openspec add-test-strategy, layer 1).
 *
 * The journey that shipped as a dead end: the dashboards list existed,
 * templates rendered, but create-from-template produced a board whose
 * KPIs read zero (wrong query wiring) — invisible to every unit test
 * because each layer was green alone. This journey walks it whole:
 * list → create-from-template → the board route → non-zero KPIs from
 * the SEEDED runs.
 *
 * Leaves no trace: the created personal board is deleted again at the
 * end (the confirm dialog is accepted), so the gate stays idempotent.
 */
import { test, expect, appReady } from './helpers'

test('dashboards: create-from-template → board renders non-zero KPIs', async ({ page, clean }) => {
  await page.goto('/projects/demo/dashboards')
  await appReady(page)
  await expect(page.getByRole('heading', { name: 'Dashboards', exact: true })).toBeVisible()

  // create from the KPI-carrying template (server template "last-test-runs")
  await page.getByTestId('template-last-test-runs').first().click()

  // lands directly on the created board
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards\/[^/]+$/)
  await expect(page.getByTestId('dashboard-grid')).toBeVisible()
  clean('dashboards create-from-template')

  // KPI widgets render with NON-ZERO values from the seeded runs —
  // "Results" (total results) is the honest one: every seeded run has results
  const resultsKpi = page
    .locator('[data-testid^="widget-"]', { hasText: 'Results' })
    .locator('.kpi-value')
  await expect(resultsKpi.first()).toBeVisible()
  const value = await resultsKpi.first().textContent()
  expect(value?.trim(), 'KPI value renders as a number').toMatch(/^\d+(\.\d+)?%?$/)
  const num = Number.parseFloat(value ?? '0')
  expect(num, 'the Results KPI is non-zero (seeded data flows through the widget query)').toBeGreaterThan(0)
  clean('dashboard KPIs non-zero')

  // leave no trace: delete EVERY personal copy of this template — failed
  // gate runs accumulate copies, and a single delete would leave strays
  await page.locator('nav.sidenav a.nav-item', { hasText: 'Dashboards' }).click()
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards$/)
  const mine = page.locator('section[aria-label="Personal dashboards"] li.row', { hasText: 'Last test runs' })
  for (let i = 0; i < 8 && (await mine.count()) > 0; i++) {
    const before = await mine.count()
    page.once('dialog', (d) => void d.accept())
    await mine.first().locator('button.iconbtn').click()
    // wait for the deletion to land (the row count drops), never a timer
    await expect(mine).toHaveCount(before - 1)
  }
  await expect(mine).toHaveCount(0)
  clean('dashboard cleanup')
})
