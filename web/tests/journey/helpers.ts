/**
 * Journey helpers (openspec add-test-strategy, layer 1).
 *
 * THE assertion of the battery: zero failed fetches on every page. A
 * page can render from cache/optimistic state while its API calls die
 * (auth, 500s, wrong paths) — the user sees a lying page. Every journey
 * therefore walks with a fetch guard attached from page creation and
 * asserts `clean` at each step that matters.
 *
 * Failed = HTTP >= 400 on any fetch the page made (XHR/fetch/document),
 * EXCEPT the designed probes below. Redirects and long-lived SSE
 * streams are fine (200 + streaming).
 */
import { test as base, expect, type Page } from '@playwright/test'

export type FetchAssert = (where: string) => void

/**
 * Designed non-2xx answers — the product's own contract, not failures:
 * - GET /api/v1/auth/sessions → 503 login-unavailable: the login door
 *   probes whether login is active; on an auth=none server this IS the
 *   answer (openapi: "login is not active in auth mode none" with
 *   guidance). The LoginView renders its honest notice off it.
 */
const DESIGNED_PROBES: Array<{ method: string; url: RegExp; status: number }> = [
  { method: 'GET', url: /\/api\/v1\/auth\/sessions$/, status: 503 },
]

function isDesignedProbe(method: string, url: string, status: number): boolean {
  return DESIGNED_PROBES.some(
    (p) => p.method === method && p.url.test(url) && p.status === status,
  )
}

/** Designed ABORTS — likewise not failures (fix-attachment-back's gate
 *  round, found live): navigating away closes the page's live
 *  EventSource mid-handshake and Chromium reports that close as
 *  `net::ERR_ABORTED` on requestfailed. A client-closed event stream is
 *  the designed teardown (a FAILING events endpoint answers 5xx, which
 *  still counts) — under load the pending window widens and the guard
 *  tripped on perfectly healthy pages. */
function isDesignedAbort(method: string, url: string, errorText: string): boolean {
  return method === 'GET' && /\/api\/v1\/events/.test(url) && errorText.includes('ERR_ABORTED')
}

/** the journey test: a Playwright test with the fetch guard wired in */
export const test = base.extend<{ clean: FetchAssert }>({
  clean: [
    async ({ page }, use) => {
      const failures: string[] = []
      page.on('response', (r) => {
        if (r.status() >= 400 && !isDesignedProbe(r.request().method(), r.url(), r.status())) {
          failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
        }
      })
      // network-failed/aborted fetches and page errors count too — a
      // zero-failed-fetches guard that ignores them is half a guard
      // (the events stream's designed client-close is exempt: above)
      page.on('requestfailed', (r) => {
        if (isDesignedAbort(r.method(), r.url(), r.failure()?.errorText ?? '')) return
        failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`)
      })
      page.on('pageerror', (e) => {
        failures.push(`PAGEERROR ${String(e).slice(0, 200)}`)
      })
      await use((where) => {
        expect(failures, `${where}: zero failed fetches (no >=400, no network failures, no page errors)`).toEqual([])
      })
    },
    { auto: true },
  ],
})

export { expect }

/** wait for the SPA to be alive: the nav rendered (app boot done) —
 *  the sidenav at narrow/wide, the bottom tab bar at compact (Block 0
 *  R2, owner decision D1: at ≤640 the rail unmounts from view and the
 *  bar IS the primary nav; appReady must not assert the wide posture
 *  on a phone viewport) */
export async function appReady(page: Page): Promise<void> {
  await expect(page.locator('nav.sidenav:visible, [data-testid="bottom-bar"]:visible').first()).toBeVisible()
}

/**
 * Open a result in the report tree: expand until the leaf name is
 * clickable, then click it. Tree rows are [data-testid^="tree-node-"] —
 * the leaf testid is the node NAME, so behavior-based lookup by text is
 * the stable contract (names are seeded data; testid attribute values
 * change with grouping).
 */
export async function selectResultByName(page: Page, name: string): Promise<void> {
  const leaf = page.locator(`[data-testid="tree-node-${name}"]`).first()
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
}

/**
 * Expand a tree group WITHOUT collapsing it: the tree may already be
 * expanded (initial expansion opens the first failure / level 1), so a
 * blind click toggles it shut. Branch rows carry aria-expanded — trust
 * it, then click only when collapsed.
 */
export async function expandGroup(page: Page, name: string): Promise<void> {
  const row = page.locator(`[data-testid="tree-node-${name}"]`).first()
  await expect(row).toBeVisible()
  const state = await row.getAttribute('aria-expanded')
  if (state !== 'true') await row.click()
}
