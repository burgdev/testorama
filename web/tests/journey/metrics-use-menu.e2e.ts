/**
 * metrics-use-menu (openspec simplify-ui-words, design 2.4): the column's
 * Use options are sentences; the closed select and every row of its open
 * menu show them whole. A real browser owns this: a unit DOM measures no
 * widths. The form is only edited, never saved.
 *
 * Mutant: `consistent-menu-width` back on the select (the longer option
 * is cut off in the open menu).
 */
import { expect, test } from './helpers'

test('both uses of a column read whole in the select and its menu', async ({ page, clean }) => {
  await page.goto('/settings?scope=project&project=demo&section=general')
  await page.getByTestId('mx-add-dim').click()
  const select = page.locator('[data-testid^="metric-dim-class-"]').last()
  await select.click()
  const options = page.locator('.n-base-select-option__content')
  await expect(options).toHaveText(['Identity: a line per value', 'Breakdown: a note per point'])
  const cut = (els: Element[]) => els.filter((el) => el.scrollWidth > el.clientWidth).map((el) => el.textContent)
  await expect.poll(() => options.evaluateAll(cut)).toEqual([])
  await options.last().click()
  await expect(select).toContainText('Breakdown: a note per point')
  await expect
    .poll(() => select.locator('.n-base-selection-input__content').evaluateAll(cut))
    .toEqual([])
  clean('the metrics column select')
})
