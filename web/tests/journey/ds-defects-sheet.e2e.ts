/**
 * THE DEFECT DETAIL IS THE SHEET BELOW 1024 (openspec add-ui-page-anatomy,
 * R-U1; task 2.B's oracle, "the sheet journey at 390 and 820"): at the
 * compact (390) AND the narrow (820) tier a FRESH selection from the
 * registry opens the detail as the TorSheet OVER the list; the one-column
 * stack of the detail never renders (the overview pane stays the page
 * column's second block, with no detail inside); closing the sheet returns
 * to the list where it was; no scroll-into-view of a stacked pane fires.
 *
 * THE JOURNEY'S OWN DEFECT (the ds-nav-zen discipline: never mutate the
 * shared seed): the seeded journey server holds SUGGESTIONS only (the
 * detector plugin's candidates; "Open 0"), so the subject is created
 * through the public API in state new, which puts a real `li[data-defect]`
 * row at the head of the registry, and closed as invalid at the end (out
 * of the open lists: the shared server keeps no visible trace).
 * The URL law is the product's: opening PUSHES /defects/:id, the sheet's
 * Back pops it.
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

/** the journey's own defect, in state new; its wire id */
async function createDefect(page: Page, title: string): Promise<string> {
  const res = await page.request.post('/api/v1/projects/demo/defects', {
    data: { title, category: 'test', note: 'journey-created; closed as invalid at the end' },
  })
  expect(res.ok(), 'the journey creates its own defect').toBe(true)
  const id = ((await res.json()) as { data?: { id?: string } }).data?.id
  expect(id, 'the created defect carries its id').toBeTruthy()
  return id!
}

async function closeAsInvalid(page: Page, id: string): Promise<void> {
  const res = await page.request.post(`/api/v1/projects/demo/defects/${id}/transition`, { data: { to: 'invalid' } })
  expect(res.ok(), 'the journey closes its own defect as invalid').toBe(true)
}

/** the registry with the journey's defect as its open verb (the stretched
 *  button over the row) */
async function openRegistry(page: Page, defectId: string) {
  await page.goto('/projects/demo/defects')
  await appReady(page)
  await expect(page.getByTestId('defect-list')).toBeVisible()
  const row = page.locator(`[data-testid="registry-list"] li[data-defect="${defectId}"] .dopen`)
  await expect(row).toBeVisible()
  return row
}

for (const width of [390, 820]) {
  test(`the defect detail is the sheet at ${width}: a fresh selection opens it over the list, the detail never stacks, Back returns to the list`, async ({ browser }) => {
    const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
    const context = await browser.newContext({ baseURL, viewport: { width, height: 900 } })
    const page = await context.newPage()
    const failures: string[] = []
    page.on('pageerror', (e) => failures.push(String(e)))
    // the retired m10 verb: if the page calls scrollIntoView, the journey
    // hears of it (the counter is the product's own silence made readable)
    await page.addInitScript(() => {
      const w = window as unknown as { __siv: number }
      w.__siv = 0
      Element.prototype.scrollIntoView = function () {
        w.__siv++
      }
    })

    const defectId = await createDefect(page, `ds-defects-sheet sheet probe (${width})`)
    const row = await openRegistry(page, defectId)
    // the list's URL, to prove the return
    const listUrl = page.url()
    await row.click()
    // the sheet is the detail: a named dialog over the list
    const sheet = page.getByTestId('detail-sheet')
    await expect(sheet).toBeVisible()
    await expect(page).toHaveURL(new RegExp(`/defects/${defectId}`))
    // the stacked pane never carries the detail
    await expect(page.locator('[data-testid="defect-right"] [data-testid="defect-view"]')).toHaveCount(0)
    // no scroll-into-view of a stacked detail fired
    const siv = await page.evaluate(() => (window as unknown as { __siv?: number }).__siv ?? 0)
    expect(siv, 'no scroll-into-view of a stacked detail').toBe(0)
    // the registry list is still under the overlay (never unmounted)
    await expect(page.getByTestId('registry-list')).toHaveCount(1)

    // Back closes the sheet through the URL law and returns to the list
    await page.goBack()
    await expect(sheet).toBeHidden()
    expect(page.url(), 'Back lands on the registry').toBe(listUrl)
    await expect(page.locator(`[data-testid="registry-list"] li[data-defect="${defectId}"]`)).toBeVisible()

    // leave no trace on the shared server
    await closeAsInvalid(page, defectId)
    expect(failures, 'zero page errors').toEqual([])
    await context.close()
  })
}
