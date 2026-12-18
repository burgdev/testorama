/**
 * The error copy by failure kind (openspec fix-alpha3-key-and-error-contract,
 * P10): the projects list's error state under a 500, in a real browser, on
 * BOTH routes that render it — the overview (`/projects`) and the space
 * landing (`/spaces/general`, the ungrouped projects' space, a space with
 * members) — at 390 and 1440, light and dark.
 *
 * THE WORLD: the one request both routes make for the list,
 * `/api/v1/projects`, is routed to a 500 carrying the three writers'
 * shared sentence with a FIXED id, so the read is exact. The state reads
 * "server error (500)", shows the id WHOLE between the title and the hint
 * (its `title` the same string), the hint says to quote it, and no API key
 * hint renders — the two views wore one literal hint whatever the failure
 * (the user's item 7).
 *
 * THE GUARD: the staged 500 is a failure by the guard's law (>= 400), so
 * each read retires the guard's list after it (the fetchGuard controls'
 * pattern): the battery's zero-failures law holds for the rest of the
 * page's life.
 *
 * THE EVIDENCE (A18): the eight screenshots (2 routes × 2 widths × 2
 * themes) are the UI review's after-pair for the two routes; the
 * before-pair is the same cells on a build of `main` (the lane's
 * manifest). Mutants (the change's M7 to M10): the hint restored on 5xx
 * reds every cell on the hint (the key hint; run in a real browser); the
 * kind test inverted reds every cell on the title (an inverted test maps
 * 500 to the client kind: the opaque sentence becomes the title, no id
 * line); the id re-cut, re-cased or dropped reds the id read.
 */
import type { Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'

const ID = '4895250ed57b'
const SENTENCE = `internal error; quote correlation id ${ID} when reporting this`
/** the projects list's error state (TorErrorState's alert) — the first on the page */
const ALERT = '[role="alert"]'

/** the list answers 500 with the shared sentence: exact, on the one request both routes make */
async function stageThe500(page: Page): Promise<void> {
  await page.route(
    (url) => url.pathname === '/api/v1/projects',
    (route) =>
      route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({ status: 500, error: 'internal', message: SENTENCE }),
      }),
  )
}

/** the whole copy, read by kind: the title, the id whole, the hint, no key hint, the verb */
async function readTheState(page: Page, where: string): Promise<void> {
  const alert = page.locator(ALERT).first()
  await expect(alert, `${where}: the error state`).toBeVisible()
  await expect(alert.locator('.state-title'), `${where}: the title`).toHaveText('Projects unavailable: server error (500)')
  const id = alert.locator('code.state-id')
  await expect(id, `${where}: the id line, whole as sent`).toHaveText(ID)
  await expect(id, `${where}: the full id in the title`).toHaveAttribute('title', ID)
  await expect(alert.locator('.state-ref'), `${where}: the label`).toContainText('Correlation id')
  await expect(alert.locator('.state-hint'), `${where}: the hint`).toHaveText('Quote the correlation id when reporting this.')
  await expect(alert, `${where}: no API key hint`).not.toContainText('API key')
  await expect(alert, `${where}: the opaque sentence is not echoed`).not.toContainText('internal error;')
  await expect(alert.getByRole('button', { name: 'Retry' }), `${where}: the retry verb`).toBeVisible()
}

const CELLS: { name: string; theme: 'light' | 'dark'; touch: boolean; w: number; h: number }[] = [
  { name: '1440 light', theme: 'light', touch: false, w: 1440, h: 900 },
  { name: '1440 dark', theme: 'dark', touch: false, w: 1440, h: 900 },
  { name: '390 touch light', theme: 'light', touch: true, w: 390, h: 844 },
  { name: '390 touch dark', theme: 'dark', touch: true, w: 390, h: 844 },
]

const ROUTES: { name: string; path: string }[] = [
  { name: 'projects', path: '/projects' },
  { name: 'space', path: '/spaces/general' },
]

for (const c of CELLS) {
  test.describe(c.name, () => {
    test.use({ viewport: { width: c.w, height: c.h }, hasTouch: c.touch, isMobile: c.touch, colorScheme: c.theme, reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), c.theme)
    })
    for (const r of ROUTES) {
      test(`the error copy by kind on ${r.path} (${c.name})`, async ({ page, fetchFailures }) => {
        await stageThe500(page)
        await page.goto(r.path)
        await appReady(page)
        await readTheState(page, r.path)
        await page.screenshot({ path: test.info().outputPath(`error-copy-${r.name}-${c.theme}-${c.w}.png`), fullPage: true })
        // this page's 500 was staged on purpose: the guard recorded it, and
        // only it; retire the list so the battery's zero-failures law holds
        // for the rest of the page's life (the fetchGuard controls' pattern)
        const staged = fetchFailures.filter((f) => f.includes('/api/v1/projects'))
        expect(staged.length, `${r.path}: the guard recorded the staged 500`).toBeGreaterThan(0)
        for (const entry of staged) expect(entry, `${r.path}: the record names the 500`).toMatch(/^500 GET .*\/api\/v1\/projects$/)
        expect(fetchFailures.filter((f) => !f.includes('/api/v1/projects')), `${r.path}: nothing else failed`).toEqual([])
        fetchFailures.length = 0
      })
    }
  })
}
