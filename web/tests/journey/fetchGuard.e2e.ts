/**
 * The fetch guard's NEGATIVE CONTROL (fix-deps-npm-web-2026-12-16, the fix
 * round). The journey fixture exempts the live events stream's designed
 * client-close (`isDesignedAbort` in helpers.ts: a GET of the events URL
 * whose error text says ABORTED — what Playwright 1.66 / Chromium 160
 * reports for the store's own abort and for a document unload with the
 * stream open). That exemption is NARROW, and this cell pins it: a REAL
 * failure of the same stream must still red the guard.
 *
 * The cell stages the failure itself — no broken server: the events URL is
 * refused at the route level, so the request fails with
 * `net::ERR_CONNECTION_REFUSED`, a text the exemption does not match, and
 * the guard's live list must name it. A blanket exemption on the URL would
 * leave the list empty and red this cell. The designed close's side of the
 * contract is carried by every cell that leaves a streaming page by `goto`
 * (listsMobile, nav, the mobile defects cells) staying green under the
 * same harness.
 */
import { test, expect, appReady } from './helpers'

test('the fetch guard: a refused events stream reds by name (the exemption stays narrow)', async ({ page, fetchFailures }) => {
  await page.route('**/api/v1/events*', (route) => route.abort('connectionrefused'))
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  // the list's own anatomy by viewport (the table at desktop, the list below 1024)
  await page.waitForSelector('[data-testid="testrun-table"], [data-testid="testrun-list"]')
  // the live store retries with backoff; the first refusal lands at once
  await expect
    .poll(() => fetchFailures.filter((f) => f.includes('/api/v1/events?')).length, 'the refused events stream is recorded by the guard')
    .toBeGreaterThan(0)
  const refused = fetchFailures.filter((f) => f.includes('/api/v1/events?'))
  for (const entry of refused) expect(entry, 'a real failure carries its own text, never the designed-close exemption').toContain('net::ERR_CONNECTION_REFUSED')
  // this page's failure was staged on purpose: retire it, so the battery's
  // zero-failures law holds for the rest of the page's life
  fetchFailures.length = 0
  await page.close()
})
