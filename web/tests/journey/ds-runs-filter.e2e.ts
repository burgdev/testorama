/**
 * ds-runs-filter (add-ui-page-anatomy, task 1.3: D1): the Test runs
 * filter is the PAGE's own. The shell's top bar carries no filter; the
 * view mounts its one TorFilter inside a TorFilterBar as the first row
 * under the header, and the URL stays the single source of truth:
 *
 *   deeplink  a shared ?filter=<rsql> URL restores the chips in the
 *             page's bar on a cold load, and the list reads the filter
 *   edit      a chip edit writes ?filter= back through the page's bar
 *   key       `/` still focuses the filter (the shell finds it by its
 *             testid, wherever the page renders it)
 *
 * The seeded demo project carries failed and passed runs; no API
 * writes, so the journeys that mutate state never race this one.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const FAILED = encodeURIComponent('verdict==failed')

/** the page's own filter: under the view's header, never in the top bar */
async function pageFilter(page: Page) {
  await appReady(page)
  const bar = page.locator('.testruns [data-testid="tor-filter"]')
  await expect(bar).toBeVisible()
  // the shell's top bar carries no filter on this route
  await expect(page.locator('.topbar [data-testid="tor-filter"]')).toHaveCount(0)
  // the bar is the first row under the header, a named search landmark
  // the header is TorPageHeader since task 2.A1 (the List master)
  const first = await page.evaluate(() => {
    const head = document.querySelector('.testruns > header.tor-page-header')
    return head?.nextElementSibling?.classList.contains('tor-filter-bar') ?? false
  })
  expect(first, 'the TorFilterBar is the first row under the header').toBe(true)
  await expect(page.locator('.testruns [role="search"][aria-label="Test runs filters"]')).toBeVisible()
  return bar
}

test('a shared ?filter= deep link restores the chips in the page bar (the top bar carries none)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testruns?filter=${FAILED}`)
  const bar = await pageFilter(page)

  // the chips restored from the query: the field and its value
  await expect(bar.locator('.tok.field .fieldkey')).toHaveText(['verdict'])
  await expect(bar.locator('.tok.value .tok-text')).toHaveText(['failed'])
  await expect(page).toHaveURL(/filter=verdict(%3D%3D|==)failed/)

  // and the list read the same filter: the header's count line (its
  // count prop, task 2.A1) reads the matching runs
  await expect(page.getByTestId('tor-page-header-count')).toContainText('matching')
  clean('the deep link restored the chips in the page bar')
})

test('a chip edit in the page bar writes ?filter= back (the URL stays the source of truth)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testruns?filter=${FAILED}`)
  const bar = await pageFilter(page)
  await expect(bar.locator('.tok.field .fieldkey')).toHaveText(['verdict'])

  // a condition typed beside the restored one: Enter commits the token
  // (the nav.e2e.ts precedent on the cases bar)
  await bar.getByTestId('filter-input').fill('os==linux')
  await bar.getByTestId('filter-input').press('Enter')
  await expect(page).toHaveURL(/filter=.*os(%3D%3D|==)linux/)
  await expect(bar).toContainText('linux')
  clean('the typed condition reached ?filter= through the page bar')
})

test('`/` focuses the page filter (the shell finds it by its testid, outside the top bar)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testruns`)
  await pageFilter(page)
  await page.keyboard.press('/')
  await expect(page.locator('.testruns [data-testid="filter-input"]')).toBeFocused()
  clean('`/` focused the page filter')
})
