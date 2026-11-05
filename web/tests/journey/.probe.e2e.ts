import { test } from './helpers'
test('probe echarts boxes', async ({ page }) => {
  await page.goto('/projects/demo/testruns')
  await page.locator('a.ref', { hasText: 'journey-charts#1' }).click()
  await page.waitForSelector('[data-testid="tree-node-Journey / Charts"]')
  const state = await page.locator('[data-testid="tree-node-Journey / Charts"]').first().getAttribute('aria-expanded')
  if (state !== 'true') await page.locator('[data-testid="tree-node-Journey / Charts"]').click()
  await page.waitForSelector('[data-testid="tree-node-Unknown story"]')
  const st2 = await page.locator('[data-testid="tree-node-Unknown story"]').first().getAttribute('aria-expanded')
  if (st2 !== 'true') await page.locator('[data-testid="tree-node-Unknown story"]').click()
  await page.locator('[data-testid="tree-node-charts/echarts-renders"]').click()
  await page.getByTestId('detail-tab-attachments').click()
  const chip = page.locator('[data-testid^="att-chip-"]').first()
  await chip.click()
  await page.waitForTimeout(1500)
  const boxes = await page.evaluate(() => {
    const pick = (sel: string) => {
      const el = document.querySelector(sel) as HTMLElement | null
      if (!el) return null
      const r = el.getBoundingClientRect()
      return { w: r.width, h: r.height, display: getComputedStyle(el).display, hidden: el.offsetParent === null }
    }
    return {
      preview: pick('[data-testid="att-preview-echarts"]'),
      frame: pick('.att-echarts-frame'),
      canvas: pick('[data-testid="att-preview-echarts"] canvas'),
    }
  })
  console.log('BOXES>>>', JSON.stringify(boxes, null, 1))
})
