/**
 * THE TAGS ROW's BASE RULE REACHES THE BUILT PAGE (openspec
 * fix-phone-tier-report-and-picker-defects, design 7 / task 7.4; the
 * design-system delta's scenario "The tags row's base rule reaches the built
 * page").
 *
 * THE FINDING (measured on the tip, phn-spec-logs/cont/item7-tags-row):
 * `ComposedResultDetail.vue` carried its base `.tags-below` rule after its
 * last style block's closing tag — dead since 9628e6c6 (2026-11-04). The
 * built CSS carried the phone tier's padding rule alone: the tags row computed
 * `display: block`, the gap `normal`, its chips EDGE TO EDGE (0px between
 * neighbours) at 1440 and 390 in both themes, against web-ui-reports'
 * standing "tag chips render with 8px gaps".
 *
 * THE PIN (the journey's alone: jsdom paints no media tier): on a
 * journey-owned run whose result carries four tags, at 1440 and 390 in both
 * themes, the row computes `display: flex`, `flex-wrap: wrap`, `gap: 8px`,
 * `min-height: 22px`, no side padding of its own, and neighbouring chips on
 * one line stand 8px apart. Since improve-test-view-results-first the row
 * stands on the Metadata tab, inside a section whose panel already insets it
 * (the link below names the tab).
 *
 * THE JOURNEY'S RUN IS ITS OWN (design 8, hazard 6: never a seeded run).
 * Through the public API: a testrun with one passing result carrying four
 * `tag` labels, finished, and hidden at the end. Both themes by the H1 recipe
 * (ds-defects-floors.e2e.ts). The fetch guard (`clean`) reads at each step.
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const PROJECT = 'demo'
const TAGS = ['smoke', 'mobile', 'checkout', 'regression']

interface OwnRun {
  id: string
  resultId: string
}

/** one testrun, one passing result with four tag labels (a result makes the
 *  synthesizer write the search index the page fetches: a resultless run
 *  404s it) */
async function createOwnRun(page: Page): Promise<OwnRun> {
  const nonce = Date.now().toString(36)
  const now = Date.now()
  const made = await page.request.post(`/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: `journey-tags-row#${nonce}`, title: 'Journey tags row' },
  })
  expect(made.ok(), 'the journey creates its own testrun').toBe(true)
  const id = ((await made.json()) as { id?: string }).id
  expect(id, 'the created testrun carries its id').toBeTruthy()
  const posted = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, {
    data: [
      {
        uuid: `journey-tags-row-${nonce}`, name: 'tags/row', fullName: 'com.journey.tags.TagsRowTest.row',
        status: 'passed', stage: 'finished', start: now, stop: now + 400,
        labels: [{ name: 'suite', value: 'Journey / Tags' }, ...TAGS.map((tag) => ({ name: 'tag', value: tag }))],
      },
    ],
  })
  expect(posted.ok(), 'the journey posts the tagged result').toBe(true)
  const finished = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), 'the journey finishes its run').toBe(true)
  // the result's id is the server's (res_…): read it back through the public API
  const results = ((await (await page.request.get(`/api/v1/projects/${PROJECT}/testruns/${id}/results?limit=10`)).json()) as { data?: { id: string }[] }).data ?? []
  expect(results.length, 'the run lists its result').toBe(1)
  return { id: id!, resultId: results[0]!.id }
}

/** leave no trace on the shared server: the run hidden — the call BOUNDED
 *  (5 s), so a cleanup outlives no test (fix round 1, the UI review's F3) */
const CLEANUP_TIMEOUT = 5_000
async function cleanOwnRun(page: Page, runId: string): Promise<void> {
  await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${runId}/hide`, { data: { reason: 'journey tags row: hidden at the end' }, timeout: CLEANUP_TIMEOUT })
}

/** NOTHING STORED SHADOWS THE EMULATED MEDIA (fix round 1, the UI review's F3):
 *  the theme is the emulated `prefers-color-scheme` under the mode `system`;
 *  the stored mode is CLEARED before the app's own scripts run, on every
 *  document of the page (an init script: theme-independent, so stacking is
 *  order-free). Measured (the lane's fix1/theme-recipe-probe2.log): the
 *  earlier recipe's stored-mode write was never read — the pref store's
 *  legacy migration is one-time and had already run at the first boot — so
 *  its themes landed by the media alone; a stored mode written BEFORE the
 *  first boot is read, lands in the store and PINS that theme for the
 *  context's life (the second theme then reads the first); with nothing
 *  stored both themes land, in either order, from ONE navigation. */
const clearedTheme = new WeakSet<Page>()
async function clearStoredTheme(page: Page): Promise<void> {
  if (clearedTheme.has(page)) return
  await page.addInitScript(() => {
    localStorage.removeItem('testorama.theme')
    for (const key of Object.keys(localStorage)) {
      if (!key.startsWith('testorama.prefs.v1:')) continue
      try {
        const bucket = JSON.parse(localStorage.getItem(key) ?? 'null') as { values?: Record<string, unknown> } | null
        if (bucket && typeof bucket === 'object' && bucket.values && typeof bucket.values === 'object' && 'theme' in bucket.values) {
          delete bucket.values.theme
          localStorage.setItem(key, JSON.stringify(bucket))
        }
      } catch {
        /* not the store's shape: nothing to clear */
      }
    }
  })
  clearedTheme.add(page)
}

/** both themes by the H1 recipe: the media emulated, the page navigated
 *  ONCE, the stored mode cleared before the app's scripts (fix round 1, the
 *  UI review's F3: a second navigation ~30 ms after the first stranded the
 *  app's redirect at "Opening…"; a stored mode written before the first
 *  boot pins that theme) */
async function setTheme(page: Page, theme: 'light' | 'dark', url: string): Promise<void> {
  await page.emulateMedia({ colorScheme: theme })
  await clearStoredTheme(page)
  await page.goto(url)
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
}

const reportUrl = (id: string) => `/projects/${PROJECT}/testruns/${id}/report`

/** the tags row's computed facts and its chips' boxes */
const readRow = (page: Page) =>
  page.evaluate(() => {
    const row = document.querySelector<HTMLElement>('[data-testid="result-tags"]')
    if (!row) return null
    const cs = getComputedStyle(row)
    const chips = [...row.querySelectorAll('.tag-chip')].map((c) => {
      const b = c.getBoundingClientRect()
      return { x: b.x, right: b.right, y: Math.round(b.y), w: Math.round(b.width), h: Math.round(b.height) }
    })
    const gaps = chips.slice(1).map((c, i) => (chips[i]!.y === c.y ? Math.round((c.x - chips[i]!.right) * 10) / 10 : null))
    return { display: cs.display, flexWrap: cs.flexWrap, gap: cs.gap, padding: cs.padding, minHeight: cs.minHeight, chips: chips.length, gaps, inSheet: !!row.closest('[data-testid="detail-sheet"]'), inPane: !!row.closest('.rp-right') }
  })

/** the pins at one tier: the row's five computed values and the chips' 8px spacing */
async function expectTagsRow(page: Page, where: string, padding: string, host: 'inPane' | 'inSheet'): Promise<void> {
  const row = readRow(page)
  await expect.poll(async () => (await row)?.chips ?? 0, { message: `${where}: the four tag chips render` }).toBe(TAGS.length)
  const r = (await row)!
  expect(r[host], `${where}: the detail shows in its ${host === 'inPane' ? 'right pane' : 'sheet'}`).toBe(true)
  console.log(`${where}: display=${r.display} flex-wrap=${r.flexWrap} gap=${r.gap} padding=${r.padding} min-height=${r.minHeight}; chips ${r.chips}; between neighbours: ${r.gaps.join(', ')}`)
  expect(r.display, `${where}: the row is a flex row`).toBe('flex')
  expect(r.flexWrap, `${where}: it wraps`).toBe('wrap')
  expect(r.gap, `${where}: the owner's 8px pass`).toBe('8px')
  expect(r.padding, `${where}: no side padding of its own`).toBe(padding)
  expect(r.minHeight, `${where}: the row keeps its height with no chip`).toBe('22px')
  expect(r.chips, `${where}: four chips`).toBe(TAGS.length)
  // the four chips fit one line at both tiers: every neighbour stands exactly 8px off the last
  expect(r.gaps.length, `${where}: three neighbours`).toBe(3)
  for (const g of r.gaps) expect(g, `${where}: neighbouring chips stand 8px apart`).toBe(8)
}

test('the tags row at 1440 and 390, both themes: flex, wrap, an 8px gap, min-height 22px, no side padding of its own, neighbouring chips 8px apart', async ({ page, clean }) => {
  const own = await createOwnRun(page)
  let first: unknown
  try {
    const link = `${reportUrl(own.id)}?tab=metadata#${own.resultId}`
    for (const theme of ['light', 'dark'] as const) {
      // 1440: the right pane's detail
      await page.setViewportSize({ width: 1440, height: 900 })
      await setTheme(page, theme, reportUrl(own.id))
      await page.goto(link)
      await appReady(page)
      await expect(page.locator('[data-testid="result-tags"]')).toBeVisible()
      await expectTagsRow(page, `1440 ${theme}`, '0px', 'inPane')
      clean(`1440 ${theme}: the tags row in the pane`)
      // 390: the detail sheet's
      await page.setViewportSize({ width: 390, height: 844 })
      // the link loads COLD (a fragment-only goto is a same-document move the
      // app may miss while it boots: measured, one theme in two)
      await page.goto(link)
      await page.reload()
      await expect(page.locator('[data-testid="detail-sheet"]')).toBeVisible()
      await expectTagsRow(page, `390 ${theme}`, '0px', 'inSheet')
      clean(`390 ${theme}: the tags row in the sheet`)
    }
  } catch (e) {
    first = e
  }
  try {
    await cleanOwnRun(page, own.id)
  } catch (e) {
    if (first === undefined) first = e
    else console.log(`the cleanup failed after the test's own error (kept, not printed in its place): ${String(e).slice(0, 160)}`)
  }
  if (first !== undefined) throw first
})
