/**
 * ds-report-zen (add-design-system S6, task 6): the zone's no-remount
 * + flags journey on the surfaces this slice changed (DESIGN §7.6,
 * §9's S6 row):
 *
 *   report-root    the report's own `data-tor-mount` counter (the
 *                  pattern S-N planted, owned here now) never moves
 *                  across every zen toggle — the exit pill, `f`, Esc,
 *                  Back, a pushed ?zen=1 re-entry — and the session
 *                  flags SURVIVE the surface's own query writers (a
 *                  selection push, a tab replace).
 *   compare-root   the compare page carries the same counter + the
 *                  same toggles (the registry owns `f` there now: the
 *                  compare verbs registered with the shell in S6, the
 *                  interim gate closed).
 *   navcol         the compare family's `?nav=0` reads as the alias
 *                  of `?navcol=0` (§7.4's fourth-meaning ruling): the
 *                  alias hides the navigation column IN PLACE (never
 *                  rewritten), and the toggle writes the new spelling.
 */
import { test, expect, appReady } from './helpers'

type Page = import('@playwright/test').Page
type APIRequestContext = import('@playwright/test').APIRequestContext

const PROJECT = 'demo'

/** the seeded runs WITH results (the fix round's catch): the bare
 * listing order puts the latest-seeded journey runs first — the xss
 * pair sits at the top with counters.total 0 (no-results runs: their
 * report/tree surfaces legitimately 404), so a bare items[0] boots
 * the journeys on an empty run. Skip the empty ones — any two
 * result-bearing runs pair the compare page. */
async function runIds(request: APIRequestContext): Promise<{ a: string; b: string }> {
  const res = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=100`)
  expect(res.status()).toBe(200)
  const body = (await res.json()) as { data?: Array<{ id: string; counters?: { total?: number } }> }
  const withResults = (body.data ?? []).filter((r) => (r.counters?.total ?? 0) > 0)
  expect(withResults.length, 'the seed carries result-bearing runs').toBeGreaterThanOrEqual(2)
  return { a: withResults[0]!.id, b: withResults[1]!.id }
}

/** one full no-remount cycle over a surface root that carries the
 *  data-tor-mount counter: pill exit, f re-entry, Esc, Back, pushed
 *  ?zen=1 — the counter never moves (a remount would build a fresh
 *  node with a fresh number) */
async function zenCycle(page: Page, rootSel: string, clean: (where: string) => void) {
  const root = page.locator(rootSel)
  await expect(root).toBeVisible()
  const mount = await root.getAttribute('data-tor-mount')
  expect(mount, 'the surface root carries its mount counter').toBeTruthy()

  // f enters (the registry's global binding — live on the compare
  // routes since S6 registered the surface verbs)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  clean('zen enter via f')

  // the exit pill leaves
  await page.locator('.shell [data-testid="tor-zen-exit"]').click()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  clean('zen exit via the pill')

  // f + Esc
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  clean('zen exit via Esc')

  // f + Back (the URL flag pops)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  clean('zen exit via Back')

  // re-enter through a pushed ?zen=1 URL (the button writer)
  await page.locator('[data-testid="report-zen"], [data-testid="compare-zen"]').first().click()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // the counter NEVER moved — the surface never remounted
  await expect(root).toHaveAttribute('data-tor-mount', mount!)
}

test('the report root: zen never remounts, and the session flags survive the selection + tab writers', async ({ page, request, clean }) => {
  const ids = await runIds(request)
  await page.goto(`/projects/${PROJECT}/testruns/${ids.a}/report`)
  await appReady(page)

  await zenCycle(page, '[data-testid="testrun-report"]', clean)

  // FLAGS ACROSS THE SURFACE'S OWN WRITERS (§7.4's contract): enter
  // zen, then push a selection (#rid) and replace a tab — the zen=1
  // flag survives every step (the hash writers keep route.query)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  const leaf = page.locator('[data-testid^="tree-node-"]').first()
  if (await leaf.isVisible()) {
    await leaf.click()
    await expect(page).toHaveURL(/zen=1/)
    clean('selection push under zen')
  }
  const metaTab = page.getByTestId('pane-tab-meta')
  if (await metaTab.isVisible()) {
    await metaTab.click()
    await expect(page).toHaveURL(/zen=1/)
    clean('tab replace under zen')
  }
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
})

test('the compare root: zen never remounts (the registry owns f there now)', async ({ page, request, clean }) => {
  const ids = await runIds(request)
  await page.goto(`/projects/${PROJECT}/testruns/${ids.a}/compare`)
  await appReady(page)

  await zenCycle(page, '[data-testid="testrun-compare"]', clean)
})

test('the compare nav column: ?nav=0 reads as the ?navcol=0 alias, never rewritten; the toggle writes the new spelling', async ({ page, request, clean }) => {
  const ids = await runIds(request)
  // the parity harness route owns the visible nav column
  await page.goto(`/testruns/${ids.a}/report/compare-awesome-testorama?nav=0`)
  await expect(page.getByTestId('report-compare-view')).toBeVisible({ timeout: 15_000 })

  // the ALIAS hides the navigation column IN PLACE — the URL keeps
  // nav=0 (§7.4: aliases are read in place, never rewritten)
  await expect(page.getByTestId('compare-nav')).toBeHidden()
  await expect(page).toHaveURL(/nav=0/)

  // the toggle re-shows the column: the shown state is the flag's
  // ABSENCE (the S6 fix round's ruling — `navcol=1` would be an
  // unread third state), and the legacy `nav=0` alias drops in the
  // SAME patch (an alias landing kept its column hidden forever
  // before the fix — the toggle was broken both ways)
  await page.getByTestId('compare-nav-toggle').click()
  await expect(page.getByTestId('compare-nav')).toBeVisible()
  await expect(page).not.toHaveURL(/nav=/)
  await expect(page).not.toHaveURL(/navcol=/)
  clean('navcol toggle write (show)')

  // and the new spelling alone hides it (the canonical form)
  await page.getByTestId('compare-nav-toggle').click()
  await expect(page.getByTestId('compare-nav')).toBeHidden()
  await expect(page).toHaveURL(/navcol=0/)
  clean('navcol toggle write (hide)')
})

test('zen + selection deep link: ?zen=1#<rid> boots zen WITH the selection intact (the fix round\'s case — the seed\'s hash carry)', async ({ page, request, clean }) => {
  const ids = await runIds(request)
  // pick a real leaf from the tree first: the report's first result
  await page.goto(`/projects/${PROJECT}/testruns/${ids.a}/report`)
  await appReady(page)
  const leaf = page.locator('[data-testid^="tree-node-"].leaf').first()
  await leaf.click()
  await expect(page).toHaveURL(/#res_/)
  const deepUrl = new URL(page.url())
  deepUrl.searchParams.set('zen', '1')

  // boot DIRECTLY on the zen + selection deep link (a fresh first
  // entry): zen is active AND the #<rid> selection survived the
  // first-entry seed (useZen's seed carried the hash — the opus
  // review\'s item 3; before the fix the hash ended '' and the
  // report booted on the overview)
  await page.goto(deepUrl.toString())
  // no appReady here (§7.6: zen IS the chrome-free boot — the sidenav
  // appReady gates on never exists); the ready gate is the shell's
  // zen state itself, then the selection's detail body
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  await expect(page).toHaveURL(/#res_/)
  await expect(page.locator('.rp-detail-body')).toBeVisible()
  // and Back exits zen ONTO the selected report (the seed\'s base
  // entry), still inside the app
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/#res_/)
  clean('zen + selection deep link')
})
