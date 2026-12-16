/**
 * The fetch guard's NEGATIVE CONTROLS (fix-deps-npm-web-2026-12-16, the fix
 * rounds). The journey fixture exempts one failure KIND: `net::ERR_ABORTED`,
 * a client-side cancellation by Chromium's construction (`isDesignedAbort`
 * in helpers.ts — the law the old harness enforced by reporting no
 * navigation cancel at all). These cells pin that the guard still has
 * teeth: a REAL failure of two other kinds must red, by name.
 *
 * Each cell stages its failure itself — no broken server: Playwright's
 * route abort answers the request with the chosen error. A guard that
 * exempted by URL, or by a substring that caught these texts, would leave
 * its list empty and red the cell.
 */
import { test, expect, appReady } from './helpers'

/** the list's own anatomy by viewport (the table at desktop, the list below 1024) */
const LIST = '[data-testid="testrun-table"], [data-testid="testrun-list"]'

test('the fetch guard: a refused events stream reds by name (ERR_CONNECTION_REFUSED is no cancellation)', async ({ page, fetchFailures }) => {
  await page.route('**/api/v1/events*', (route) => route.abort('connectionrefused'))
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await page.waitForSelector(LIST)
  // the live store retries with backoff; the first refusal lands at once
  await expect
    .poll(() => fetchFailures.filter((f) => f.includes('/api/v1/events?')).length, 'the refused events stream is recorded by the guard')
    .toBeGreaterThan(0)
  const refused = fetchFailures.filter((f) => f.includes('/api/v1/events?'))
  for (const entry of refused) expect(entry, 'a real failure carries its own text, never the cancellation exemption').toContain('net::ERR_CONNECTION_REFUSED')
  // this page's failure was staged on purpose: retire it, so the battery's
  // zero-failures law holds for the rest of the page's life
  fetchFailures.length = 0
  await page.close()
})

test('the fetch guard: a failed API request reds by name (ERR_FAILED is no cancellation)', async ({ page, fetchFailures }) => {
  // the nav badges: a request the list page makes that the list does not wait on
  await page.route('**/api/v1/me/nav-badges*', (route) => route.abort('failed'))
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await page.waitForSelector(LIST)
  await expect
    .poll(() => fetchFailures.filter((f) => f.includes('/api/v1/me/nav-badges')).length, 'the failed API request is recorded by the guard')
    .toBeGreaterThan(0)
  const failed = fetchFailures.filter((f) => f.includes('/api/v1/me/nav-badges'))
  for (const entry of failed) expect(entry, 'a real failure carries its own text, never the cancellation exemption').toContain('net::ERR_FAILED')
  fetchFailures.length = 0
  await page.close()
})
