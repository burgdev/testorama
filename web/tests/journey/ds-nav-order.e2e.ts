/**
 * ds-nav-order (add-design-system S-N, task N.8): THE ORDER — top
 * first, always. A popover inside a sheet inside zen takes three Esc
 * presses (popover, then sheet to the overview state, then zen), and
 * the same stack takes three Back presses in the same order (§7.3
 * "Order is always top first"). The card variant rides the zone
 * journeys once S3's card mode is in; the harness popover stands in
 * for it (DESIGN §7.6's round-3 note).
 */
import { test, expect } from './helpers'

const SHEET = '/_styleguide?s=TorSheet'

async function stackIt(page: import('@playwright/test').Page): Promise<void> {
  // zen first (the base rung — a flag on the same route)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  // then the sheet (URL-backed: ?sg-sheet= pushed)
  await page.getByTestId('sg-sheet-open').click()
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await expect(page).toHaveURL(/sg-sheet=/)
  // then the popover pinned inside the sheet
  await page.getByTestId('sg-sheet-popover-open').click()
  await expect(page.locator('[role="dialog"][aria-label="Sheet actions"]')).toBeVisible()
}

test('Esc closes top-first: popover, then the sheet to the overview, then zen', async ({ page, clean }) => {
  await page.goto(SHEET)
  await expect(page.getByTestId('sg-section-tor-sheet')).toBeVisible()
  await stackIt(page)

  // Esc 1: the popover (the top layer) — the sheet stays
  await page.keyboard.press('Escape')
  await expect(page.locator('[role="dialog"][aria-label="Sheet actions"]')).toHaveCount(0)
  await expect(page.getByTestId('detail-sheet')).toBeVisible()

  // Esc 2: the sheet — Back's URL twin (the param drops), zen stays
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('detail-sheet')).toHaveCount(0)
  await expect(page).not.toHaveURL(/sg-sheet=/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // Esc 3: zen (no layer above it — §7.6's exit rule)
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  clean('esc order through popover → sheet → zen')
})

test('Back closes the same stack in the same order, one rung per press', async ({ page, clean }) => {
  await page.goto(SHEET)
  await expect(page.getByTestId('sg-section-tor-sheet')).toBeVisible()
  await stackIt(page)
  const urlWithSheet = page.url()

  // Back 1: the popover (non-URL layer — the guard closes it and
  // cancels the traversal; the URL never moves)
  await page.goBack()
  await expect(page.locator('[role="dialog"][aria-label="Sheet actions"]')).toHaveCount(0)
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await expect(page).toHaveURL(/sg-sheet=/)

  // Back 2: the sheet closes THROUGH the navigation (URL-backed — the
  // param leaves the URL and the host closes the sheet)
  await page.goBack()
  await expect(page.getByTestId('detail-sheet')).toHaveCount(0)
  await expect(page).not.toHaveURL(/sg-sheet=/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // Back 3: zen exits (the URL flag leaves)
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  // the stack kept its history shape: one entry per rung, nothing extra
  await expect(page).toHaveURL(/_styleguide\?s=TorSheet/)
  expect(urlWithSheet).toContain('sg-sheet=')
  clean('back order through popover → sheet → zen')
})
