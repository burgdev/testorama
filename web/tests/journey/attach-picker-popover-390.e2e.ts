/**
 * THE ATTACH PICKER's PANEL AT 390 LIES INSIDE THE VIEWPORT (openspec
 * fix-phone-tier-report-and-picker-defects, item 2 / design 2; the ledger's
 * instance of audit-popover-hosts-shift: "at 390 the attach panel hangs 25 px
 * off the left edge"). A sibling of run-switcher-popover-390.e2e.ts (never
 * entityIdPrefixOnFill.e2e.ts, the contrast batch's).
 *
 * THE FINDING (measured on the tip, cont/item2-attach-picker-panel): the
 * report detail's Defects tab, both themes, at open and with a search
 * answered: 1440 [967, 1387]; 1024 [551, 971]; 820 [347, 767]; 640 [179,
 * 599]; 390 [-25, 349], 374 wide, 25 px past the left edge; the host's SECOND
 * mount (the case view's Test runs tab) at 390: [-9, 365]. RULED THE HOST's:
 * TorPopover's shiftIntoView defaults false, its doc says "Hosts pass the
 * prop, never reach for the card or the wrapper"; this host
 * (ResultDefectLinks.vue) passes `placement="bottom-end" :width="420"` and no
 * shift. THE FIX: `shift-into-view` on the host's TorPopover, both mounts by
 * the one edit (the panel rests at the 8px gutter).
 *
 * THE PIN (the battery's standing helpers): at 390 with touch, both themes,
 * BOTH mounts: the panel's box wholly inside the viewport at the gutter and
 * the page no wider, at open and with a search answered. ON THE TIP: RED
 * ([-25, 349] and [-9, 365]).
 *
 * THE DEEP LINK's WINDOW, HELD OPEN (fix-report-deeplink-selection-race, design
 * §4 P2 — this cell is that change's journey pin): MOUNT 1's steps are the
 * battery's own (the bare report loads, the shell shows, the fragment
 * navigation lands right after) with `holdReportChunk` between them, so the
 * flat URL's resolver answers the fragment navigation while its first
 * redirect is still pending — EVERY run, not by the box's lottery. On that
 * change's tip: RED on every run (the report never opened); on its cure the
 * cell's assertions are unchanged and green.
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady, assertPanelInsideGutter } from './helpers'

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })

const PROJECT = 'demo'
const ATTACH = '[data-testid="result-defect-links-attach"]'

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

/** the theme by the H1 recipe: the media emulated, the page navigated ONCE,
 *  the stored mode cleared before the app's scripts (fix round 1, the UI
 *  review's F3) */
async function setTheme(page: Page, theme: 'light' | 'dark', url: string): Promise<void> {
  await page.emulateMedia({ colorScheme: theme })
  await clearStoredTheme(page)
  await page.goto(url)
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
}

/** THE WINDOW, MADE DETERMINISTIC (fix-report-deeplink-selection-race, design
 *  §4 P2): the flat report URL's resolver (ProjectSpaceRedirect) redirects
 *  through a router.replace that awaits the report view's lazy chunk. Fired
 *  once per mount (that change's tip), a same-document fragment navigation
 *  landing while that chunk loads superseded it, and the page stayed on
 *  "Opening…" with the hash in the URL and nothing selected; the resolver
 *  answers that navigation too now. The hold keeps the report view's chunk
 *  requests pending from the page's first load: `reached` resolves once the
 *  resolver's redirect has ASKED for the chunk (its first replace is in
 *  flight), `release` lets the chunk land. Install before the bare report's
 *  goto; the fragment navigation goes between `reached` and `release`, so
 *  every run walks the race's own sequence. */
async function holdReportChunk(page: Page): Promise<{ reached: Promise<void>; release: () => Promise<void> }> {
  const CHUNK = /\/TestRunReportView-[^/]+\.(?:js|css)(?:\?.*)?$/
  let asked!: () => void
  const askedP = new Promise<void>((r) => { asked = r })
  let release!: () => void
  const held = new Promise<void>((r) => { release = r })
  await page.route(CHUNK, async (route) => {
    asked()
    await held
    await route.continue()
  })
  return {
    reached: Promise.race([
      askedP,
      new Promise<never>((_, reject) => setTimeout(() => reject(new Error('the resolver\'s redirect never asked for the report view\'s chunk: the window is not this cell\'s')), 15_000)),
    ]),
    release: async () => {
      release()
      await page.unrouteAll({ behavior: 'wait' })
    },
  }
}

async function nightlyRun(page: Page): Promise<{ id: string; failed: { id: string; caseId: string } }> {
  const runs = ((await (await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)).json()) as { data: { id: string; externalRef?: string }[] }).data
  const nightly = runs.find((r) => r.externalRef === 'ci-nightly#1')
  expect(nightly, 'the demo seed\'s ci-nightly#1').toBeTruthy()
  const results = ((await (await page.request.get(`/api/v1/projects/${PROJECT}/testruns/${nightly!.id}/results?limit=100`)).json()) as { data: { id: string; status: string; caseId?: string }[] }).data ?? []
  const failed = results.find((r) => r.status === 'failed' || r.status === 'errored') ?? results[0]
  expect(failed, 'the nightly\'s failed result').toBeTruthy()
  return { id: nightly!.id, failed: { id: failed!.id, caseId: failed!.caseId ?? '' } }
}

/** the panel at open and with a search answered: both inside the gutter, the page no wider */
async function expectPanelAtGutter(page: Page, label: string): Promise<void> {
  const read = () => page.evaluate(() => {
    const vis = (el: Element | null): el is HTMLElement => !!el && el.getClientRects().length > 0
    const cards = Array.from(document.querySelectorAll<HTMLElement>('.tor-pop')).filter(vis)
    const card = cards[cards.length - 1]
    if (!card) return null
    const r = card.getBoundingClientRect()
    return { x: r.left, right: r.right, vw: document.documentElement.clientWidth, docW: document.documentElement.scrollWidth }
  })
  const open = await read()
  console.log(`${label}: at open ${JSON.stringify(open)}`)
  expect(open, `${label}: the panel is open`).toBeTruthy()
  expect(open!.x, `${label}: the panel's left at the gutter`).toBeGreaterThanOrEqual(8 - 0.5)
  expect(open!.right, `${label}: the panel's right at the gutter`).toBeLessThanOrEqual(open!.vw - 8 + 0.5)
  expect(open!.docW, `${label}: the page no wider`).toBe(open!.vw)
  // a search answered (the list lands: the panel grows)
  const field = page.locator('.tor-pop input').first()
  if (await field.count()) {
    await field.fill('a')
    await page.waitForTimeout(900)
    const answered = await read()
    console.log(`${label}: answered ${JSON.stringify(answered)}`)
    expect(answered, `${label}: the panel stands after the search`).toBeTruthy()
    expect(answered!.x, `${label}: answered, the panel's left at the gutter`).toBeGreaterThanOrEqual(8 - 0.5)
    expect(answered!.right, `${label}: answered, the panel's right at the gutter`).toBeLessThanOrEqual(answered!.vw - 8 + 0.5)
    expect(answered!.docW, `${label}: answered, the page no wider`).toBe(answered!.vw)
  }
  await page.keyboard.press('Escape')
  await page.waitForTimeout(500)
  await expect(page.locator('.tor-pop')).toHaveCount(0)
}

for (const theme of ['light', 'dark'] as const) {
  test(`the attach picker's panel at 390 touch, ${theme}: both mounts inside at the gutter, the page no wider, at open and with a search answered`, async ({ page, clean }) => {
    const nightly = await nightlyRun(page)
    // ── MOUNT 1: the report detail's Defects tab (the theme is set from the
    // bare report: the detail link opens the test's sheet at load, and the nav
    // appReady reads is hidden under it). The report view's chunk is held so
    // the fragment navigation lands while the flat URL's redirect is pending
    const chunk = await holdReportChunk(page)
    await setTheme(page, theme, `/projects/${PROJECT}/testruns/${nightly.id}/report`)
    await chunk.reached
    await page.goto(`/projects/${PROJECT}/testruns/${nightly.id}/report#${nightly.failed.id}`)
    await chunk.release()
    const tab = page.locator('[data-testid="detail-tab-defects"]')
    await tab.first().waitFor({ state: 'visible', timeout: 15000 })
    await tab.first().click()
    const verb = page.locator(ATTACH)
    await verb.first().waitFor({ state: 'visible', timeout: 15000 })
    await verb.first().scrollIntoViewIfNeeded()
    await page.waitForTimeout(300)
    await assertPanelInsideGutter(page, verb.first(), `${theme}: the report detail's attach picker`)
    clean(`${theme}: the report detail's mount, at open`)
    await verb.first().click()
    await expect(page.locator('.tor-pop').first()).toBeVisible()
    await page.waitForTimeout(700)
    await expectPanelAtGutter(page, `${theme}: the report detail's attach picker`)
    clean(`${theme}: the report detail's mount, answered`)
    // ── MOUNT 2: the case view's Test runs tab
    if (nightly.failed.caseId) {
      await setTheme(page, theme, `/projects/${PROJECT}/testcases/${nightly.failed.caseId}`)
      const runsTab = page.locator('[role="tab"]').filter({ hasText: /^Test runs/ }).first()
      if (await runsTab.count()) {
        await runsTab.click()
        await page.waitForTimeout(900)
      }
      const cv = page.locator(ATTACH)
      await expect(cv.first(), `${theme}: the case view carries the attach verb`).toBeVisible()
      await cv.first().scrollIntoViewIfNeeded()
      await page.waitForTimeout(300)
      await assertPanelInsideGutter(page, cv.first(), `${theme}: the case view's attach picker`)
      clean(`${theme}: the case view's mount, at open`)
      await cv.first().click()
      await expect(page.locator('.tor-pop').first()).toBeVisible()
      await page.waitForTimeout(700)
      await expectPanelAtGutter(page, `${theme}: the case view's attach picker`)
      clean(`${theme}: the case view's mount, answered`)
    }
  })
}
