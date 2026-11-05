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

  // expand the seeded suite group (the parity law skips Unknown wrapper
  // levels — the labeled suite is the tree root; its story sublevel sits
  // between the suite and the leaf under suite grouping), then the leaf
  await expandGroup(page, 'Journey / Charts')
  await expandGroup(page, 'Unknown story')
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
