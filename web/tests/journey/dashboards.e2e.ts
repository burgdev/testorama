/**
 * Journeys: dashboards (openspec add-test-strategy, layer 1).
 *
 * The journey that shipped as a dead end: the dashboards list existed,
 * templates rendered, but create-from-template produced a board whose
 * KPIs read zero (wrong query wiring) — invisible to every unit test
 * because each layer was green alone. This journey walks it whole:
 * the shell's empty state → create-from-template → the board route →
 * non-zero KPIs from the SEEDED runs → the manage list cleanup.
 *
 * add-dashboard-refactoring slice B: /projects/demo/dashboards is the
 * SHELL now (the '' landing child resolves the default board; a
 * project without boards renders the template-picker empty state), and
 * delete is an INLINE confirm (never window.confirm).
 *
 * Leaves no trace: the created personal board is deleted again at the
 * end (the inline confirm), and the journey SELF-HEALS at the start —
 * a previously failed gate run accumulates copies, and the empty-state
 * landing assumes none.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

/** delete every leftover personal copy of the template board (the row
 *  menu's Delete opens the INLINE confirm — two clicks, no dialog) */
async function cleanupMine(page: Page) {
  await page.goto('/projects/demo/dashboards/manage')
  await appReady(page)
  const mine = page.locator('section[aria-label="Personal dashboards"] li.row', { hasText: 'Last test runs' })
  for (let i = 0; i < 8 && (await mine.count()) > 0; i++) {
    const before = await mine.count()
    const row = mine.first()
    await row.locator('button.iconbtn').click()
    await page.locator('.n-dropdown-option', { hasText: /^Delete$/ }).click()
    // the INLINE confirm's yes button carries its own testid (regex text
    // filters break on template whitespace; testids do not)
    await row.getByTestId(/^confirm-delete-yes-/).click()
    // wait for the deletion to land (the row count drops), never a timer
    await expect(mine).toHaveCount(before - 1)
  }
  await expect(mine).toHaveCount(0)
}

test('dashboards: create-from-template → board renders non-zero KPIs', async ({ page, clean }) => {
  // SELF-HEAL first: a failed prior run leaves copies behind, and the
  // empty-state landing (the '' child) assumes a board-less project
  await cleanupMine(page)
  clean('dashboards self-heal')

  await page.goto('/projects/demo/dashboards')
  await appReady(page)
  // empty project: the landing child stays on the template picker (the
  // empty state IS the landing — never a blank page). On the List anatomy
  // (openspec add-ui-page-anatomy task 3.C) the state is the one
  // TorEmptyState (its title is the primitive's paragraph, not a heading)
  // under the page header and its count
  await expect(page.getByTestId('dashboards-landing-header')).toBeVisible()
  await expect(page.getByTestId('dashboards-landing-empty')).toContainText('No dashboards yet')
  await expect(page.getByTestId('tor-page-header-count')).toHaveText('0 dashboards')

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

  // the tab strip carries the new board (auto-pinned by the create flow)
  await expect(page.getByTestId('dashboard-tabs').getByRole('tab', { name: /Last test runs/ })).toBeVisible()
  clean('dashboard tabs render')

  // leave no trace (same flow as the self-heal)
  await cleanupMine(page)
  clean('dashboard cleanup')
})
