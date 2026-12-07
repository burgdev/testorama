/**
 * ds-cases-grouping (openspec unify-defects-runs-look, task 3.3 + the UI
 * pre-review's F1): Cases' one Group by control at the phone tier — the
 * compact form (the None chip kept, the add button's WORD dropped alone,
 * N10) so Cases reads the registry's own compact grammar at 390 and 360.
 * One family by the owner's "defect view and test run look similiar".
 */
import { expect } from '@playwright/test'
import { test, appReady } from './helpers'

const TIERS = [
  ['1440', { width: 1440, height: 900 }, false],
  ['390', { width: 390, height: 844 }, true],
  ['360', { width: 360, height: 800 }, true],
] as const

for (const [name, vp, touch] of TIERS) {
  test(`the cases grouping control at ${name}: the compact form drops the add word alone on a phone`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width: vp.width, height: vp.height },
      hasTouch: touch,
      isMobile: touch,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    await page.goto('/projects/demo/testcases')
    await appReady(page)
    const control = page.getByTestId('cases-grouping')
    await expect(control).toBeVisible()
    // the compact form's law (design 5, N10): the WORD's visibility is
    // the tier's, the ACCESSIBLE NAME keeps it either way
    const word = control.locator('.tgl-addword')
    const add = control.locator('[data-testid="cases-grouping-add"]')
    if (touch) {
      await expect(word, `${name}: the compact add button carries no visible word`).toHaveCount(0)
    } else {
      await expect(word, `${name}: the wide tier keeps the word`).toHaveCount(1)
    }
    const labelled = await add.getAttribute('aria-label')
    expect(labelled, 'the add button\'s accessible name kept').toContain('Add a grouping level')
    await context.close()
  })
}
