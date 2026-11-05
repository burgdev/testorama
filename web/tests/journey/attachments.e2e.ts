/**
 * Journeys: attachments (openspec add-test-strategy, layer 1).
 *
 * The ECharts attachment kind is deliberately OURS (beyond Allure
 * parity — see the allure-parity skill): an attachment classified as
 * echarts renders a live chart, not a download chip. The journey seeds
 * a real option JSON (seed-journey.sh → journey-charts#1) and asserts
 * the chart actually RENDERS (canvas, non-zero size) — the failure mode
 * this pins is the silent "attachment exists but nothing draws".
 */
import { test, expect, appReady, expandGroup } from './helpers'

test('echarts attachment: opens and renders a live chart', async ({ page, clean }) => {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await page.locator('a.ref', { hasText: 'journey-charts#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()

  // the grouping pick is remembered DURABLY (server-side pref, item 9):
  // this journey walks the SUITE tree — start from Suites explicitly
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()

  // expand the seeded suite group — the parity law skips Unknown wrapper
  // levels (add-grouping-settings: ALL of them — the leaf sits directly
  // under the labeled suite root, no "Unknown story" sublevel)
  await expandGroup(page, 'Journey / Charts')
  const leaf = page.locator('[data-testid="tree-node-charts/echarts-renders"]')
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  clean('echarts result selected')

  // the attachments tab lists the chart chip (kind = echarts)
  await page.getByTestId('detail-tab-attachments').click()
  const chip = page.locator('[data-testid^="att-chip-"]').first()
  await expect(chip).toContainText('chart.echarts.json')
  clean('attachments tab')

  // open the preview: the ECharts kind renders a canvas, not a download.
  // The INLINE chip preview can collapse in the pane's flex context —
  // the fullscreen modal is the canonical viewer surface (Awesome's
  // expandAttachment), so the journey asserts the LIVE chart there.
  await chip.click()
  await chip.hover()
  await page.locator('[title*="fullscreen"]').click()
  const modal = page.getByTestId('att-modal')
  await expect(modal).toBeVisible()
  const canvas = modal.locator('canvas').first()
  await expect(canvas).toBeVisible()
  const box = await canvas.boundingBox()
  expect(box?.width ?? 0, 'the chart canvas has non-zero width').toBeGreaterThan(0)
  expect(box?.height ?? 0, 'the chart canvas has non-zero height').toBeGreaterThan(0)
  clean('echarts preview renders')
})
