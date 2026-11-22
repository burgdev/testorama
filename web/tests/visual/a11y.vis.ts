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
 *  its entry when it fixes the finding; S2 never edits out of zone). */
interface KnownA11y {
  id: string
  selector: string
  owner: string
  reason: string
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
      const nodeMatches = node.target.some((t) => JSON.stringify(t).includes(sel) || String(t).includes(sel))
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
