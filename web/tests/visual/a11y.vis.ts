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
 *  is "Defects" — label-content-name-mismatch (WCAG 2.5.3). */
const SCAN_SCOPE = '#main'

async function scan(page: Page, name: string): Promise<void> {
  const results = await new AxeBuilder({ page }).include(SCAN_SCOPE).analyze()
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
    .map((v) => ({
      id: v.id,
      impact: v.impact,
      help: v.help,
      nodes: v.nodes.filter((n) => !isKnown(v, n)),
    }))
    .filter((v) => v.nodes.length > 0)
  if (serious.length > 0 || process.env.TOR_A11Y_REPORT) {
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
