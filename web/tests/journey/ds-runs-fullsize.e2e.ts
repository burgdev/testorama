/**
 * ds-runs-fullsize (add-design-system S5, task 5): the zone's §7.8
 * ladder journey — the cases split's FULL-SIZE rung on the real stack:
 *
 *   open     the ⤢ verb pushes `?fs=case:<id>` (a TorFullscreen
 *            artifact: its open state IS the query rung — a shared
 *            link reopens the case over the split)
 *   back     Back closes the fullscreen STAYING on the split (the
 *            selection survives — no remount, the selected row is
 *            still the selected row)
 *   esc      Esc (the layer stack's one owner) closes the same way
 *   deeplink a shared `?case=<id>&fs=case:<id>` URL opens the
 *            fullscreen over the selection on a cold load
 *
 * The seeded demo project carries the case; no API writes needed.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'

/** one seeded case's id (the first row of the cases list) */
async function firstCaseId(page: Page): Promise<string> {
  const row = page.locator('[data-case-row]').first()
  await expect(row).toBeVisible()
  return (await row.getAttribute('data-case-row'))!
}

test.beforeEach(async ({ page }) => {
  await page.goto(`/projects/${PROJECT}/testcases`)
  await appReady(page)
  await expect(page.getByTestId('cases-list')).toBeVisible()
})

test('the ⤢ verb pushes ?fs=case:<id>; Back closes staying on the split; the selection survives', async ({ page, clean }) => {
  const caseId = await firstCaseId(page)
  // select (wide: the split pane; the ⤢ enables)
  await page.locator(`[data-case-row="${caseId}"]`).click()
  await expect(page.getByTestId('cases-fullsize')).toBeEnabled()

  // OPEN: the rung is the QUERY (useOverlayRoute — push, not a flag)
  await page.getByTestId('cases-fullsize').click()
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()
  await expect(page).toHaveURL(new RegExp(`fs=case%3A${caseId}|fs=case:${caseId}`))
  clean('the fullscreen opened over the selected case')

  // BACK closes it — staying on the split, selection intact
  await page.goBack()
  await expect(page.getByTestId('tor-fullscreen')).toBeHidden()
  await expect(page).not.toHaveURL(/fs=/)
  await expect(page.getByTestId('cases-list')).toBeVisible()
  await expect(page.locator(`[data-case-row="${caseId}"]`)).toHaveClass(/tor-row-on/)
  clean('Back closed the fullscreen; the split + selection survived')
})

test('Esc closes the fullscreen (the layer stack owns it); the exit keeps the split', async ({ page, clean }) => {
  const caseId = await firstCaseId(page)
  await page.locator(`[data-case-row="${caseId}"]`).click()
  await page.getByTestId('cases-fullsize').click()
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(page.getByTestId('tor-fullscreen')).toBeHidden()
  await expect(page.getByTestId('cases-list')).toBeVisible()
  await expect(page.locator(`[data-case-row="${caseId}"]`)).toHaveClass(/tor-row-on/)
  clean('Esc closed the fullscreen')
})

test('a shared ?case=<id>&fs=case:<id> URL opens the fullscreen over the selection (cold load)', async ({ page, clean }) => {
  const caseId = await firstCaseId(page)
  await page.goto(`/projects/${PROJECT}/testcases?case=${caseId}&fs=case:${caseId}`)
  await appReady(page)
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()
  await expect(page.getByTestId('cases-list')).toBeVisible()
  clean('the deep link opened the fullscreen over the split')
})
