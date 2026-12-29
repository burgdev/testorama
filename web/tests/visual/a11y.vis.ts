/**
 * THE a11y gate (add-design-system S2, task 2.14; §8.1): @axe-core/
 * playwright — the ONE web/package.json line this slice owns — runs
 * over every `/_styleguide` section in both themes PLUS the six key
 * pages. ZERO serious or critical violations is the gate (moderate/
 * minor findings are reported in the artifacts, not gated — the
 * `audit-web-a11y` change owns the full audit after the migrations).
 *
 * Runs in the visual tier (`just visual`): same seeded journey server,
 * same determinism prep — an axe scan of a half-loaded page is noise.
 *
 * THE REVIEW'S FOUR SITES (fix-a11y-floors-and-popovers, design 8 P15):
 * Milestones (light and dark), Settings › General in the project scope
 * and Settings › Server in the global one, the builder in edit mode (at the tiers where it
 * renders, its 390 signpost too) and the side nav on Defects at 1440
 * light — the cells the full UI review of 2026-12-07 measured its three
 * critical failures on (button-name on the Milestones row menu, label
 * on the import file input, aria-required-parent on the builder's
 * items) and the badge's contrast pair (color-contrast). Zero serious
 * or critical, `a11y-known.json` gains no entry. The side-nav cell's
 * rule filter (color-contrast only) retired in the fix round (R1): the
 * raw scan's one serious finding — the Defects item's
 * label-content-name-mismatch — is fixed in zone (App.vue's name), and
 * the cell now gates EVERY serious/critical rule on the rail.
 *
 * THE LANDMARKS CELL (fix-a11y-leftovers, P1): the defect detail at 1440
 * light carries two `nav`s — the shell's "Breadcrumb" and the header's
 * "Defect location"; their names are distinct and axe's `landmark-unique`
 * (moderate: the gate's scan reads serious and critical only) reports zero
 * over the whole page.
 */
import { test } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { writeFileSync, mkdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { BASE, ensureMobileBoard, frozenNow, prepareView } from './helpers'

/** THE §8.1 RATCHET: pre-existing serious/critical findings in phase-E
 *  zone files, seeded per scan with the OWNING zone named — the gate
 *  fails on NEW findings AND on stale entries (the owning lane deletes
 *  its entry when it fixes the finding; S2 never edits out of zone).
 *  `match` (the opus fix round): 'exact-target' requires the axe
 *  target string to EQUAL the selector — for entries whose selector
 *  would otherwise swallow every node of that shape (the compare
 *  shell's bare `input`: substring matching hides any input anywhere
 *  in the scan scope); the default stays substring matching. */
interface KnownA11y {
  id: string
  selector: string
  owner: string
  reason: string
  match?: 'exact-target'
}
const A11Y_KNOWN: Record<string, KnownA11y[]> = JSON.parse(
  readFileSync(join(import.meta.dirname, '..', 'designLaw', 'a11y-known.json'), 'utf8'),
) as Record<string, KnownA11y[]>
const firedKnown = new Set<string>()

const SECTIONS = ['TorCopyButton', 'TorEntityId', 'TorLoadMore', 'TorMetaLine', 'Motion', 'TorPopover'] as const

/** The scan scope (§8.1): the named surfaces — the styleguide
 *  sections and the key pages' content (`<main>`). The shared shell
 *  chrome (sidenav/topbar/bottombar) belongs to the nav/dashboards
 *  zones (S6b per zones.md): its findings are REPORTED to _work/a11y
 *  for the owning lane, never silently swallowed — but they cannot
 *  gate this slice (the fix would be an out-of-zone edit). Live
 *  finding reported to the master: the sidenav's Defects nav item
 *  carries aria-label="Defects, N suggestions" while its visible text
 *  is "Defects" — label-content-name-mismatch (WCAG 2.5.3). FIXED IN
 *  ZONE in the fix round (R1): App.vue's name carries the badge's shown
 *  forms and the row renders a space between label and chips; the
 *  side-nav cell below gates every serious/critical rule since. */
const SCAN_SCOPE = '#main'

/** the side-nav cell's scope (fix-a11y-floors-and-popovers): the
 *  rail ALONE — the badge chip sits on its rows, and `#main` would read
 *  the page behind it */
const NAV_SCOPE = '.sidenav'

/** THE NAV CELL'S RULES (fix round, R1): the cell gates EVERY
 *  serious/critical rule on the rail — the narrowing to color-contrast
 *  died with its excuse: the side nav's one raw-scan serious finding
 *  (the Defects item's `label-content-name-mismatch`, App.vue's
 *  navAriaLabel against the chip's visible counts, WCAG 2.5.3) is FIXED
 *  IN ZONE this round (the name carries the badge's shown forms; the
 *  row renders a plain space between label and chips), so the shell
 *  spec's letter holds unqualified: the cell reports zero serious or
 *  critical, and a name regression reds it. */

async function scan(page: Page, name: string, scope: string = SCAN_SCOPE, rules?: string[]): Promise<void> {
  const results = await new AxeBuilder({ page }).include(scope).analyze()
  const known = A11Y_KNOWN[name] ?? []
  const isKnown = (v: (typeof results.violations)[number], node: { target: unknown[] }): boolean => {
    for (const k of known) {
      const sel = k.selector
      const nodeMatches = node.target.some((t) =>
        k.match === 'exact-target'
          ? String(t) === sel
          : JSON.stringify(t).includes(sel) || String(t).includes(sel),
      )
      if (v.id === k.id && nodeMatches) {
        firedKnown.add(`${name}|${k.id}|${sel}`)
        return true
      }
    }
    return false
  }
  const serious = results.violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .filter((v) => !rules || rules.includes(v.id))
    .map((v) => ({
      id: v.id,
      impact: v.impact,
      help: v.help,
      nodes: v.nodes.filter((n) => !isKnown(v, n)),
    }))
    .filter((v) => v.nodes.length > 0)
  // a rule-filtered cell's other serious findings still reach the artifact
  const reportable = results.violations.some((v) => v.impact === 'serious' || v.impact === 'critical')
  if (serious.length > 0 || reportable || process.env.TOR_A11Y_REPORT) {
    try {
      mkdirSync(join(process.cwd(), '..', '_work', 'a11y'), { recursive: true })
      writeFileSync(
        join(process.cwd(), '..', '_work', 'a11y', `${name.replace(/[^a-z0-9-]+/gi, '_')}.json`),
        JSON.stringify({ violations: results.violations, passes: results.passes.length }, null, 2),
      )
    } catch {
      /* evidence-writing must never fail the gate */
    }
  }
  const summary = serious.map((v) => `${v.impact}: ${v.id} — ${v.nodes.length} node(s): ${v.help}`)
  test.expect(serious, `${name}: serious/critical axe violations (details in _work/a11y/)\n${summary.join('\n')}`).toHaveLength(0)
}

test.describe.serial('the a11y gate — zero serious/critical (§8.1)', () => {
  for (const theme of ['light', 'dark'] as const) {
    test(`/_styleguide every section (${theme})`, async ({ page }) => {
      for (const section of SECTIONS) {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        await page.goto(`${BASE}/_styleguide?s=${section}&sg-theme=${theme}`)
        await page.getByTestId('styleguide').waitFor({ state: 'visible', timeout: 15_000 })
        await page.evaluate(() => document.fonts.ready)
        await page.waitForTimeout(350)
        // every section opens its fixtures; the popover card demo is
        // scanned closed AND open (open surfaces carry the a11y weight)
        if (section === 'TorPopover') {
          await page.getByTestId('sg-section-tor-popover').getByRole('button', { name: 'Properties' }).click()
          await page.waitForTimeout(250)
        }
        await scan(page, `styleguide-${section}-${theme}`)
      }
    })
  }

  /** the six key pages (the §8.4 set), both themes */
  test('the six key pages (light)', async ({ page }) => {
    const now = await frozenNow()
    await prepareView(page, 'light', '/projects', 'project-card-ring', now)
    await scan(page, 'key-projects-light')
    await prepareView(page, 'light', '/projects/demo/testruns', 'runs-view-cards', now)
    await scan(page, 'key-runs-light')
  })

  test('the six key pages (dark)', async ({ page }) => {
    const now = await frozenNow()
    await prepareView(page, 'dark', '/projects/demo/defects', 'defect-list', now)
    await scan(page, 'key-defects-dark')
    await prepareView(page, 'dark', '/projects/demo/testcases', 'cases-list', now)
    await scan(page, 'key-cases-dark')
  })

  test('the report + a board (the ECharts surfaces)', async ({ page }) => {
    const now = await frozenNow()
    const res = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
    const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
    const run = body.data?.find((r) => r.externalRef === 'ci-nightly#1')
    test.expect(run, 'ci-nightly#1 seeded (the visual recipe seeds the journey server)').toBeTruthy()
    await prepareView(page, 'light', `/projects/demo/testruns/${run!.id}/report`, 'testrun-report', now)
    await scan(page, 'key-report-light')
    const board = await ensureMobileBoard()
    await prepareView(page, 'light', `/projects/mobile/dashboards/${board}`, 'board-filter-bar', now)
    await scan(page, 'key-board-light')
  })

  /** THE AUDIT CELLS (add-frontend-audit task 4 — the standing
   *  suite's axe tier): the sweep's WORST contrast cells get standing
   *  scans — the vendored viewer iframe's time label (report-compare),
   *  the matrix durations (.pvt-c-dur), the settings link-type badges
   *  (.badge). Their pre-existing findings ride the §8.1 known list
   *  (owner: the audit's fix-change pipeline, never this lane); the
   *  scans gate NEW serious findings on those surfaces.
   *  LIGHT-ONLY by the budget ruling (stated in the change's spec):
   *  the cells' findings were measured on the light theme; the dark
   *  pairs ride the key-pages scans + the unit contrast pins — one
   *  theme per audit cell keeps the visual tier's wall clock in
   *  budget. */
  test('the audit matrix cells (add-frontend-audit T4): the vendored viewer, the matrix durations, the settings badges', async ({ page }) => {
    const now = await frozenNow()
    const list = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
    const body = (await list.json()) as { data?: { id: string; externalRef?: string }[] }
    const run = body.data?.find((r) => r.externalRef === 'ci-nightly#1')
    test.expect(run, 'ci-nightly#1 seeded').toBeTruthy()
    // THE PARAMETERIZED RESULT, chosen DETERMINISTICALLY (the opus fix
    // round — never results?limit=1 blind): journey-v3#1's seeded
    // testcase `v3/detail-anatomy` is the ONLY parameterized result in
    // the journey seed (browser/viewport params) and its doc carries a
    // non-empty fullName — the wire the matrix rail needs (ci-nightly's
    // results have fullName "" and render an EMPTY rail: the cell
    // would scan nothing and its known entry would go stale)
    const v3 = body.data!.find((r) => r.externalRef === 'journey-v3#1')
    test.expect(v3, 'journey-v3#1 seeded (seed-journey.sh)').toBeTruthy()
    const resList = await fetch(`${BASE}/api/v1/projects/demo/testruns/${v3!.id}/results?limit=100&fields=parameters`)
    const resBody = (await resList.json()) as { data?: { id: string; name: string; parameters?: unknown[] }[] }
    const result = resBody.data?.find((r) => r.name === 'v3/detail-anatomy' && (r.parameters?.length ?? 0) > 0)
    test.expect(result, 'the seeded parameterized testcase (v3/detail-anatomy, by NAME — deterministic)').toBeTruthy()

    // the vendored Allure viewer iframe (the global compare route; the
    // iframe's own CSS-module classes are the finding's selectors)
    await prepareView(page, 'light', `/testruns/${run!.id}/report/compare-awesome-testorama`, 'report-compare-view', now)
    await scan(page, 'audit-report-compare-light')

    // the parameter-variant matrix: the duration cells — PRESENT
    // BEFORE scanning (the opus fix round): the cell must not depend
    // on the seed's state; a rail that rendered zero rows would make
    // the scan pass vacuously and the known entry go stale
    await prepareView(page, 'light', `/spaces/general/projects/demo/compare/matrix?run=${v3!.id}&result=${result!.id}`, 'param-variant-table', now)
    await test.expect(page.locator('.pvt-c-dur').first(), 'the matrix renders its duration cells (the cell scans a REAL table)').toBeVisible()
    await scan(page, 'audit-compare-matrix-light')

    // the settings link-types section: the count badges
    await prepareView(page, 'light', '/settings?scope=global&section=links', 'link-types-editor', now)
    await scan(page, 'audit-settings-links-light')
  })

  /** THE REVIEW'S FOUR SITES (fix-a11y-floors-and-popovers, P15): each
   *  cell PRESENTS its surface before scanning (a cell that scanned an
   *  empty or half-loaded page would pass vacuously and its fix would go
   *  unverified) — the row menus, the import card, the builder's items,
   *  the badge's two lane chips. */
  test('the review\'s four sites: Milestones, both themes (the row menu trigger named)', async ({ page }) => {
    const now = await frozenNow()
    for (const theme of ['light', 'dark'] as const) {
      await prepareView(page, theme, '/projects/demo/milestones', 'milestones-table', now)
      const menus = page.locator('[data-testid^="milestone-menu-"]')
      await test.expect(menus.first(), 'the Milestones rows carry their menus').toBeVisible()
      await test.expect(menus.first()).toHaveAttribute('aria-label', /^Actions for /)
      await scan(page, `a11y-milestones-${theme}`)
    }
  })

  test('the review\'s four sites: Settings › General at the project scope and Server at the global one, both themes (the import file input named)', async ({ page }) => {
    const now = await frozenNow()
    for (const theme of ['light', 'dark'] as const) {
      for (const [scope, section] of [['project', 'general'], ['global', 'server']] as const) {
        await prepareView(page, theme, `/settings?scope=${scope}&section=${section}`, 'settings-import', now)
        await test.expect(page.getByTestId('settings-import')).toBeVisible()
        await scan(page, `a11y-settings-${section}-${scope}-${theme}`)
      }
    }
  })

  test('the review\'s four sites: the builder in edit mode at 1440 and 820, both themes (the items named widget groups); its 390 signpost (the More sheet\'s Edit note)', async ({ page }) => {
    const now = await frozenNow()
    const board = await ensureMobileBoard()
    const base = `/spaces/general/projects/mobile/dashboards/${board}`
    for (const theme of ['light', 'dark'] as const) {
      // the grid renders at 1440 and 820
      for (const width of [1440, 820]) {
        await page.setViewportSize({ width, height: 900 })
        await prepareView(page, theme, `${base}/edit`, 'builder-grid', now)
        const items = page.locator('[data-testid^="grid-item-"][role="group"]')
        await test.expect(items.first(), 'the builder items are named widget groups').toBeVisible()
        await test.expect(items.first()).toHaveAttribute('aria-roledescription', 'widget')
        await scan(page, `a11y-builder-edit-${width}-${theme}`)
      }
      // at 390 the builder does not exist: an /edit URL lands on the view
      // and the More sheet's "Edit needs a wider screen" note is the
      // signpost — the sheet's own panel is the scope (a layer, not #main)
      await page.setViewportSize({ width: 390, height: 844 })
      await prepareView(page, theme, `${base}/edit`, 'board-filter-bar', now)
      await page.getByTestId('dashboard-more-trigger').click()
      await test.expect(page.getByTestId('dashboard-more-sheet')).toBeVisible()
      await test.expect(page.getByTestId('dashboard-more-sheet')).toContainText('Edit needs a wider screen')
      await scan(page, `a11y-builder-signpost-390-${theme}`, '[data-testid="dashboard-more-sheet"]')
      await page.keyboard.press('Escape')
      await page.waitForTimeout(250)
    }
    await page.setViewportSize({ width: 1440, height: 900 })
  })

  test('the review\'s four sites: the side nav on Defects at 1440 light (the badge\'s lane chips on the active band at 99+/99+ AND at an uncapped 3/12; every serious/critical rule; the labels never truncated)', async ({ page }) => {
    const now = await frozenNow()
    // THE SCENARIO'S WHEN, TWICE (fix round 2, R2-F1 + N1):
    //  — 99+/99+ (the badge evidence's own 150/1211 intercept): the
    //    widest badge the rail mounts, a name whose words DISAGREE with
    //    the shown forms, and — N1 — new_testruns forced to the cap so
    //    the "Test runs" leg of the truncation pin measures a REAL
    //    capped badge instead of the seed's narrow one.
    //  — an UNCAPPED two-lane pair (3/12): the digits GLUE in the DOM
    //    ("312") when the inter-number space is gone, and only the plus
    //    signs split the tokens at 99+/99+ — the mismatch must be gated
    //    where it actually survives (the raw demo's own 2/2 is this
    //    case). The route handler reads the mutable payload, one reload
    //    re-mounts the rail with the new counts.
    let forcedCounts: Record<string, number> = { open_defects: 150, suggested_defects: 1211, new_testruns: 150 }
    await page.route('**/api/v1/me/nav-badges*', async (r) => {
      const j = await (await r.fetch()).json()
      j.data = { ...j.data, ...forcedCounts }
      await r.fulfill({ json: j })
    })
    await prepareView(page, 'light', '/projects/demo/defects?sort=title:asc', 'defect-list', now)
    const nav = page.locator(NAV_SCOPE)
    await test.expect(nav).toBeVisible()
    await test.expect(nav.locator('.nav-item.active, .nav-item[aria-current="page"]').first(), 'the Defects row is the ACTIVE row (the band the chip sits on)').toBeVisible()
    // the intercept took (no vacuous cell): both lanes capped, and the
    // Test runs badge capped too (N1 — the leg is not vacuous)
    await test.expect(nav.locator('[data-testid="nav-badge-defect-open"]'), 'the open lane capped').toHaveText('99+')
    await test.expect(nav.locator('[data-testid="nav-badge-defect-suggested"]'), 'the suggested lane capped').toHaveText('99+')
    await test.expect(nav.locator('.nav-item').filter({ hasText: 'Test runs' }).locator('[data-testid="nav-badge-chip"]'), 'the Test runs badge capped (N1)').toHaveText('99+')
    // the chip's own opaque ground (R9): the computed background-color is
    // the canvas token's value, never transparent — the band cannot show through
    const ground = await nav.locator('[data-testid="nav-badge-chip"]').evaluateAll((chips) =>
      chips.map((c) => getComputedStyle(c).backgroundColor),
    )
    for (const g of ground) test.expect(g, 'a badge chip paints its own ground').not.toBe('rgba(0, 0, 0, 0)')
    // THE LABEL IS NEVER TRUNCATED FOR THE BADGE (the shell delta's
    // scenario; R2's pin, fix round): at 99+/99+ the seeded counts give
    // both lanes the cap, the widest chip the rail mounts — "Defects" and
    // "Test runs" must render WHOLE (scrollWidth never exceeds
    // clientWidth: no ellipsis). The two-chip revert (the wider cluster,
    // the review's mutant) squeezes the label to "De…" and reds this.
    for (const name of ['Defects', 'Test runs']) {
      const label = nav.locator('.nav-label').filter({ hasText: name })
      await test.expect(label, `${name} label renders (the expanded rail mounts it)`).toBeVisible()
      const m = await label.evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth }))
      test.expect(m.sw, `${name} label renders whole (scrollWidth ${m.sw} vs clientWidth ${m.cw})`).toBeLessThanOrEqual(m.cw)
    }
    // EVERY serious/critical rule gates the rail (fix round, R1): the
    // name's visible-text rule included — the old-name revert reds it.
    await scan(page, 'a11y-nav-defects-light', NAV_SCOPE)

    // THE UNCAPPED TWO-LANE PAIR (fix round 2, R2-F1): 3 and 12 — the
    // digits glue ("312") the moment the inter-number space is gone, at
    // ANY uncapped pair; only 99+/99+ splits its own tokens. Swap the
    // intercept and reload so the rail mounts with the raw pair.
    forcedCounts = { open_defects: 3, suggested_defects: 12, new_testruns: 3 }
    await page.reload()
    await page.locator('[data-testid="defect-list"]').first().waitFor({ state: 'visible', timeout: 45_000 })
    await page.waitForTimeout(1200)
    await test.expect(nav.locator('[data-testid="nav-badge-defect-open"]'), 'the open lane uncapped').toHaveText('3')
    await test.expect(nav.locator('[data-testid="nav-badge-defect-suggested"]'), 'the suggested lane uncapped').toHaveText('12')
    // the label measures still hold at the narrow badge (both legs again,
    // cheap), then the SAME gate over the uncapped pair
    for (const name of ['Defects', 'Test runs']) {
      const label = nav.locator('.nav-label').filter({ hasText: name })
      await test.expect(label, `${name} label renders (the expanded rail mounts it)`).toBeVisible()
      const m = await label.evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth }))
      test.expect(m.sw, `${name} label renders whole at the uncapped pair (scrollWidth ${m.sw} vs clientWidth ${m.cw})`).toBeLessThanOrEqual(m.cw)
    }
    await scan(page, 'a11y-nav-defects-uncapped-light', NAV_SCOPE)
  })

  test('the landmarks: the defect detail at 1440 light names its two navs apart (landmark-unique)', async ({ page }) => {
    const now = await frozenNow()
    const list = await fetch(`${BASE}/api/v1/projects/demo/defects?limit=1&state=open`)
    const body = (await list.json()) as { data?: { id: string }[] }
    const defect = body.data?.[0]
    test.expect(defect, 'an open defect is seeded').toBeTruthy()
    await page.setViewportSize({ width: 1440, height: 900 })
    await prepareView(page, 'light', `/projects/demo/defects/${defect!.id}`, 'defect-view', now)
    const shell = page.locator('nav.crumbs')
    const row = page.locator('nav.dhead-crumb')
    await test.expect(shell, 'the shell trail renders').toHaveCount(1)
    await test.expect(row, 'the defect header\'s crumb row renders').toHaveCount(1)
    const shellName = (await shell.getAttribute('aria-label')) ?? ''
    const rowName = (await row.getAttribute('aria-label')) ?? ''
    test.expect(shellName.length, 'the shell trail is named').toBeGreaterThan(0)
    test.expect(rowName.length, 'the crumb row is named').toBeGreaterThan(0)
    test.expect(rowName, 'the two navs carry distinct names').not.toBe(shellName)
    // the WHOLE page, the one rule (moderate: the gate's scan would not read it)
    const results = await new AxeBuilder({ page }).withRules(['landmark-unique']).analyze()
    const found = results.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html.slice(0, 80)).join(' | ')}`)
    test.expect(found, `landmark-unique over the detail route:\n${found.join('\n')}`).toHaveLength(0)
  })

  test('the known list only shrinks (every entry still fires)', () => {
    const stale: string[] = []
    for (const [scan, entries] of Object.entries(A11Y_KNOWN)) {
      if (scan.startsWith('_')) continue
      for (const k of entries) {
        if (!firedKnown.has(`${scan}|${k.id}|${k.selector}`)) stale.push(`${scan}: ${k.id} ${k.selector} (${k.owner}) — fixed or moved: DELETE the entry`)
      }
    }
    test.expect(stale, `stale a11y-known entries (the lists only shrink):\n${stale.join('\n')}`).toHaveLength(0)
  })

})
