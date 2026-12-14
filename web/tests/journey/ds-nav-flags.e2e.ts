/**
 * ds-nav-flags (add-design-system S-N, task N.8): the query-preservation
 * contract on the harness (§7.4) — zen survives the fixture fullscreen
 * and every query writer the harness owns (the section, theme, scale
 * and frame replaces of §4.1, plus the sheet writer), because every
 * writer starts from `withFlags`/`{ ...route.query }` and never builds
 * a bare query object.
 */
import { test, expect } from './helpers'

test('zen survives the fixture fullscreen open/close and every harness writer', async ({ page, clean }) => {
  await page.goto('/_styleguide?s=TorFullscreen')
  await expect(page.getByTestId('sg-section-tor-fullscreen')).toBeVisible()

  // enter zen (the f key — the §8.3 grammar)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)

  // the fixture fullscreen OPENS (a push): fs joins, zen survives
  await page.getByTestId('sg-fs-open').click()
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()
  await expect(page).toHaveURL(/zen=1/)
  await expect(page).toHaveURL(/fs=fixture:demo/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/) // still chrome-off

  // and CLOSES (the × → the composable's close): zen survives
  await page.getByTestId('tor-fullscreen-close').click()
  await expect(page.getByTestId('tor-fullscreen')).toHaveCount(0)
  await expect(page).not.toHaveURL(/fs=/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  clean('zen survives the fixture fullscreen')

  // the harness's own ?s= writer (a section replace)
  await page.getByTestId('sg-nav-TorSheet').click()
  await expect(page.getByTestId('sg-section-tor-sheet')).toBeVisible()
  await expect(page).toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  clean('zen survives the section writer')

  // the sheet writer: open (push) + step (replace) + close — zen rides
  await page.getByTestId('sg-sheet-open').click()
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await expect(page).toHaveURL(/zen=1/)
  await page.getByTestId('sg-sheet-step').click()
  await expect(page.getByTestId('sg-sheet-selected')).toHaveText('live-run-44')
  await expect(page).toHaveURL(/zen=1/)
  await page.getByTestId('detail-sheet-back').click()
  await expect(page.getByTestId('detail-sheet')).toHaveCount(0)
  await expect(page).toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  clean('zen survives the sheet writer')

  // the theme, scale and frame replaces (§4.1's toggles)
  await page.getByTestId('sg-theme-toggle').click()
  await expect(page).toHaveURL(/zen=1/)
  await page.getByTestId('sg-scale-toggle').click()
  await expect(page).toHaveURL(/zen=1/)
  await page.getByTestId('sg-frame-toggle').click()
  await expect(page).toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  clean('zen survives every harness toggle')
})
