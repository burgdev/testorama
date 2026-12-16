/**
 * The fetch guard's CONTROLS (fix-deps-npm-web-2026-12-16, the fix rounds).
 * The journey fixture exempts one failure KIND: `net::ERR_ABORTED`, a
 * client-side cancellation by Chromium's construction (`isDesignedAbort`
 * in helpers.ts — the law the old harness enforced by reporting no
 * navigation cancel at all). The first two cells are the NEGATIVE controls:
 * the guard still has teeth — a REAL failure of two other kinds must red,
 * by name. The third is the POSITIVE control (fix-micro-2026-12-16, the
 * train confirmation's risk 3): the exemption itself is live — a staged
 * cancellation on an API URL is exempt, and exact.
 *
 * Each cell stages its failure itself — no broken server: Playwright's
 * route abort answers the request with the chosen error. A guard that
 * exempted by URL, or by a substring that caught these texts, would leave
 * its list empty and red the first two cells; one that exempted nothing,
 * or by a prefix, reds the third.
 */
import type { Page } from '@playwright/test'
import { test, expect, appReady, collectFetchFailures } from './helpers'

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

/** the shape of a failed request the collector reads (`method`, `url`, `failure()?.errorText`) */
type FailedRequest = { method: () => string; url: () => string; failure: () => { errorText: string } | null }

/** a page that never was: the collector's listeners, captured — so a failure can be
 *  reported under an error text no route can stage (`route.abort` answers with a
 *  fixed error code; Chromium owns the real text) */
function capturedPage(): { page: Page; reportFailed: (errorText: string) => void } {
  const listeners = new Map<string, (request: FailedRequest) => void>()
  const page = { on: (event: string, listener: (request: FailedRequest) => void) => void listeners.set(event, listener) } as unknown as Page
  return {
    page,
    reportFailed: (errorText) => listeners.get('requestfailed')?.({ method: () => 'GET', url: () => '/api/v1/me/nav-badges', failure: () => ({ errorText }) }),
  }
}

test('the fetch guard: a cancelled API request is not recorded, and only its exact text is exempt (ERR_ABORTED is the one exempt kind)', async ({ page, fetchFailures }) => {
  // the WITNESS: an empty list proves nothing on its own, so this listener proves the
  // staged request really failed and the harness really reported it
  const witness: string[] = []
  page.on('requestfailed', (r) => witness.push(`${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`))
  // the nav badges: a request the list page makes that the list does not wait on
  await page.route('**/api/v1/me/nav-badges*', (route) => route.abort('aborted'))
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await page.waitForSelector(LIST)
  const staged = () => witness.filter((w) => w.includes('/api/v1/me/nav-badges') && w.endsWith(' net::ERR_ABORTED'))
  await expect.poll(staged, 'the staged request failed and the harness reported it on requestfailed, as exactly net::ERR_ABORTED').not.toHaveLength(0)
  // THE POSITIVE LINE: the guard's live list does not name it
  expect(fetchFailures.filter((f) => f.includes('/api/v1/me/nav-badges')), 'a cancelled request is exempt by its kind: the guard records none of it').toEqual([])
  // THE NEGATIVE LINE: the exemption is exact, never a prefix — the same text with a
  // suffix (or behind one) is counted, read through the collector's own listener
  const { page: ghost, reportFailed } = capturedPage()
  const counted = collectFetchFailures(ghost)
  for (const text of ['net::ERR_ABORTED', 'net::ERR_ABORTED (by the harness)', 'prefix net::ERR_ABORTED']) reportFailed(text)
  expect(counted, 'the exemption matches the full text and nothing else').toEqual([
    'NETWORK GET /api/v1/me/nav-badges net::ERR_ABORTED (by the harness)',
    'NETWORK GET /api/v1/me/nav-badges prefix net::ERR_ABORTED',
  ])
  await page.close()
})
