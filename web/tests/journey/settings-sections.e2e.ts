/**
 * Settings lists only what the scope can change (openspec
 * simplify-settings-sections, lot 1), against a real server.
 *
 * J1 (R1 to R4): each section at its scope, at 390 and 1440: its entry
 * current, its headings, no empty page, no sideways scroll. J2 (R7, N4):
 * the switch keeps the section, opens the scope's first where the section
 * is missing, Back returns, and the project survives both ways. J3 (R2): a
 * viewer and a maintainer see the same nine sections. N3 (A18, the screen
 * reached): an old `tab=admin` address settles on Spaces at the Space scope,
 * and on Global by its section without one; the Space cells shoot the arrival
 * for the pair.
 *
 * THE EVIDENCE PAIR is this file's: with SETTINGS_SHOTS set, every J1 cell
 * shoots before it asserts, in light and in dark, and writes the shot's
 * sha256 and axe's serious and critical violations under its side into one
 * manifest. The page a section comes from at the base is shot too (the
 * project's Links topic), and a space without projects (N8).
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { test, expect } from './helpers'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.SETTINGS_SHOTS ?? ''
const SIDE = process.env.SETTINGS_SIDE ?? 'after'
const COMMIT = process.env.SETTINGS_COMMIT ?? 'unnamed'
/** for a pair: one instant (ms) both sides read as "now" */
const CLOCK = Number(process.env.SETTINGS_CLOCK ?? 0)

type Scope = 'global' | 'project'

interface Cell {
  scope: Scope
  section: string
  label: string
  /** the headings of the page's parts, in order */
  headings: string[]
}

const PROJECT_CELLS: Cell[] = [
  { scope: 'project', section: 'general', label: 'General', headings: ['Repository', 'Export / import'] },
  { scope: 'project', section: 'reports', label: 'Reports', headings: ['Report defaults', 'Metrics extraction'] },
  { scope: 'project', section: 'filters', label: 'Filter groups', headings: ['Filter groups'] },
  { scope: 'project', section: 'labels', label: 'Labels and properties', headings: ['Case version label', 'Label kinds', 'Value types'] },
  { scope: 'project', section: 'defects', label: 'Defect verification', headings: ['Defect verification'] },
  { scope: 'project', section: 'detection-policy', label: 'Detection policy', headings: ['Detection policy'] },
  { scope: 'project', section: 'detectors', label: 'JS detectors', headings: ['JS detectors'] },
  { scope: 'project', section: 'requirements', label: 'Requirement sources', headings: ['Requirement sources'] },
  { scope: 'project', section: 'milestones', label: 'Milestone sources', headings: ['Milestone sources', 'Auto-create'] },
]

const GLOBAL_CELLS: Cell[] = [
  { scope: 'global', section: 'spaces', label: 'Spaces', headings: ['Spaces'] },
  { scope: 'global', section: 'virtual-projects', label: 'Virtual projects', headings: ['Virtual projects'] },
  { scope: 'global', section: 'labels', label: 'Labels and properties', headings: ['Case version label'] },
  { scope: 'global', section: 'defects', label: 'Defect verification', headings: ['Defect verification'] },
  { scope: 'global', section: 'requirements', label: 'Requirement sources', headings: ['Requirement sources'] },
  { scope: 'global', section: 'milestones', label: 'Milestone sources', headings: ['Milestone sources'] },
  { scope: 'global', section: 'links', label: 'Link types', headings: ['Link types'] },
  { scope: 'global', section: 'variables', label: 'Template variables', headings: ['Template variables'] },
  { scope: 'global', section: 'server', label: 'Server', headings: ['Runtime settings', 'Export / import', 'About'] },
]

const address = (scope: Scope, section: string, project = 'demo') =>
  scope === 'global' ? `/settings?scope=global&section=${section}` : `/settings?scope=project&project=${project}&section=${section}`

const nav = (page: Page) => page.getByRole('navigation', { name: 'Settings sections' })
const entries = (page: Page) => nav(page).getByRole('button')

/** every read of the page answered and drawn */
async function settled(page: Page): Promise<void> {
  await expect(nav(page)).toBeVisible()
  await page.waitForLoadState('networkidle')
  await expect(page.locator('.settings-body .skel')).toHaveCount(0)
  await expect(page.locator('.settings-body').getByText(/^Loading/)).toHaveCount(0)
}

interface SideRecord {
  commit: string
  shots: Record<string, string>
  axe: Record<string, string[]>
}

/** the evidence shot and axe's reading of it: nothing unless the recipe
 *  asked for them. Answers what axe found */
async function evidence(page: Page, name: string, fullPage = true): Promise<string[]> {
  if (!SHOTS) return []
  mkdirSync(join(SHOTS, SIDE), { recursive: true })
  // a beat for what still paints (a wrong screen stays wrong)
  await page.mouse.move(0, 0)
  await page.waitForTimeout(500)
  const png = await page.screenshot({ path: join(SHOTS, SIDE, `${name}.png`), fullPage, animations: 'disabled' })
  const sha256 = createHash('sha256').update(png).digest('hex')
  const res = await new AxeBuilder({ page }).analyze()
  const found = res.violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`))
  console.log(`shot ${SIDE}/${name}.png commit=${COMMIT} sha256=${sha256} axe=${found.length}`)
  const file = join(SHOTS, 'manifest.json')
  const manifest = (existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : {}) as Record<string, SideRecord>
  const side = (manifest[SIDE] ??= { commit: COMMIT, shots: {}, axe: {} })
  side.commit = COMMIT
  side.shots[`${name}.png`] = sha256
  side.axe[`${name}.png`] = found
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
  return found
}

const WIDTHS = [
  { width: 1440, device: { viewport: { width: 1440, height: 900 } } },
  { width: 390, device: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
] as const
/** dark is the pair's: the gate reads light */
const SCHEMES = SHOTS ? (['light', 'dark'] as const) : (['light'] as const)

/** Server at 390 scrolls sideways before and after this change: the table of
 *  Runtime settings (design.md, "Returned"). Its width today, 705 on the
 *  seeded journey world at the base and at the tip (the design read 698 on
 *  its own), with room for the words of the Updated column ("just now", "36
 *  minutes ago"), which move it a few pixels */
const SERVER_WIDTH_AT_390 = 720

/** axe's one finding that stands at the base and is not this change's: the
 *  Spaces page's project pickers carry no label while there is no space to
 *  pick (`SpacesSection.vue`, outside this change). Only that rule on only
 *  those disabled selects is let through; the manifest records them */
const SPACES_PICKER = /^label: div\[aria-labelledby="bucket-lbl-[^"]+"\] > \.n-base-selection\.n-base-selection--disabled /

/** old addresses and the section each settles on, all at Global (N3, R6):
 *  `tab=admin` names Global whatever `scope` says, and at the Space scope opens
 *  Spaces whatever its section says. A `shot` cell stages the Space scope */
const ARRIVALS = [
  { query: 'tab=admin&scope=space', section: 'spaces', shot: 'arrival-admin-space' },
  { query: 'tab=admin&scope=space&section=server', section: 'spaces', shot: 'arrival-admin-space-server' },
  { query: 'tab=admin', section: 'server', shot: '' },
  { query: 'tab=admin&section=labels', section: 'labels', shot: '' },
]

for (const scheme of SCHEMES) {
  for (const { width, device } of WIDTHS) {
    test.describe(`J1 @${width} ${scheme}: each section at its scope`, () => {
      test.use(device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      for (const cell of [...PROJECT_CELLS, ...GLOBAL_CELLS]) {
        test(`J1 ${cell.scope} ${cell.section}`, async ({ page, clean }) => {
          await page.goto(address(cell.scope, cell.section))
          await settled(page)
          const found = await evidence(page, `${cell.scope}-${cell.section}-${width}-${scheme}`)
          // the anchored allowance is BOUNDED and SHRINK-ONLY, the a11y gate's
          // own rule for its known list: on Spaces it lets the pickers'
          // findings and nothing else, and it still fires; on every other page
          // nothing matches it; once the finding is fixed the cell says to
          // delete it
          const letThrough = found.filter((f) => SPACES_PICKER.test(f))
          if (SHOTS && cell.section === 'spaces') {
            expect(letThrough.length, 'the Spaces finding still fires: delete SPACES_PICKER once it is fixed').toBeGreaterThan(0)
            expect(letThrough.length, 'nothing else is let through on Spaces').toBe(found.length)
          }
          if (SHOTS && cell.section !== 'spaces') expect(letThrough, "the allowance is the Spaces page's alone").toEqual([])
          expect.soft(found.filter((f) => !SPACES_PICKER.test(f)), 'axe').toEqual([])
          if (SHOTS && width === 390 && cell.section === 'server') {
            // the table's width zooms the phone out, and a full page shot
            // stops at the first screen: the page's end is shot on its own
            await page.getByTestId('about-ui-build').scrollIntoViewIfNeeded()
            await expect(page.getByTestId('about-ui-build'), 'the page ends at About').toBeInViewport()
            await evidence(page, `global-server-end-390-${scheme}`, false)
            await page.evaluate(() => document.querySelectorAll('*').forEach((e) => (e.scrollTop = 0)))
          }

          await expect(nav(page).locator('[aria-current="page"]'), 'its entry is current').toHaveText(cell.label)
          await expect(page.getByTestId(`settings-nav-${cell.section}`)).toHaveAttribute('aria-current', 'page')
          await expect(entries(page), 'the list of the scope').toHaveText(
            (cell.scope === 'global' ? GLOBAL_CELLS : PROJECT_CELLS).map((c) => c.label),
          )
          await expect(page.getByTestId('scope-empty'), 'no page that only says where to go').toHaveCount(0)
          const headings = (await page.locator('.settings-body h2, .settings-body h3').allInnerTexts()).map((t) => t.trim())
          expect(headings[0], 'the label is the heading').toBe(cell.headings[0])
          expect(headings.filter((h) => cell.headings.includes(h)), 'its parts, in order').toEqual(cell.headings)

          const scrolls = await page.evaluate(() => document.documentElement.scrollWidth)
          const limit = width === 390 && cell.section === 'server' ? SERVER_WIDTH_AT_390 : width + 1
          console.log(`J1 ${cell.scope} ${cell.section} @${width} ${scheme}: the document is ${scrolls} wide`)
          expect(scrolls, 'no sideways scroll').toBeLessThanOrEqual(limit)
          clean(`J1 ${cell.scope} ${cell.section}`)
        })
      }

      // the pair's extra pages: where the repository stands at the base, and
      // the space page that names where projects are assigned (N8)
      test('the pair: the pages the sections come from, a space without projects', async ({ page }) => {
        test.skip(!SHOTS, 'the evidence pair only')
        await page.goto(address('project', 'links'))
        await settled(page)
        await evidence(page, `from-project-links-${width}-${scheme}`)

        const created = await fetch(`${BASE}/api/v1/admin/spaces`, {
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ name: 'Empty space' }),
        })
        const list = (await (await fetch(`${BASE}/api/v1/admin/spaces`)).json()) as { data: Array<{ id: string; name: string }> }
        const space = list.data.find((s) => s.name === 'Empty space')
        expect(space, `the space without projects (create answered ${created.status})`).toBeTruthy()
        try {
          await page.goto(`/spaces/${space!.id}`)
          await expect(page.getByText(/no member projects/)).toBeVisible()
          await evidence(page, `space-empty-${width}-${scheme}`)
        } finally {
          await fetch(`${BASE}/api/v1/admin/spaces/${space!.id}`, { method: 'DELETE' })
        }
      })
    })

    test.describe(`N3 @${width} ${scheme}: the screen an old address reaches`, () => {
      test.use(device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      for (const arrival of ARRIVALS) {
        test(`N3 ?${arrival.query}`, async ({ page, clean }) => {
          await page.goto(`/settings?${arrival.query}`)
          await settled(page)
          // shot before asserting: a wrong screen leaves its picture
          if (arrival.shot) {
            const found = await evidence(page, `${arrival.shot}-${width}-${scheme}`)
            expect.soft(found.filter((f) => !SPACES_PICKER.test(f)), 'axe').toEqual([])
          }

          const reached = GLOBAL_CELLS.find((c) => c.section === arrival.section)!
          await expect(nav(page).locator('[aria-current="page"]'), 'its place in the list').toHaveText(reached.label)
          await expect(page.getByTestId('settings-scope-global')).toBeChecked()
          await expect(entries(page), 'the list of the scope').toHaveText(GLOBAL_CELLS.map((c) => c.label))
          await expect(page.locator('.settings-body h2').first(), 'its heading').toHaveText(reached.headings[0]!)
          const query = new URL(page.url()).searchParams
          expect(Object.fromEntries(query), 'the address is put right').toEqual({ scope: 'global', section: arrival.section })
          clean(`N3 ${arrival.query}`)
        })
      }
    })
  }
}

/** the project the switch must keep: not the first of the list */
const OTHER = 'mobile'

test.describe('J2: the switch', () => {
  test.beforeAll(async () => {
    const res = await fetch(`${BASE}/api/v1/projects`)
    const ids = ((await res.json()) as { data: Array<{ id: string }> }).data.map((p) => p.id)
    expect(ids, 'the seeded project the cells keep').toContain(OTHER)
    expect(ids[0], 'it is not the first of the list').not.toBe(OTHER)
  })

  const scope = (page: Page, s: Scope) => page.getByTestId(`settings-scope-${s}`)
  const current = (page: Page) => nav(page).locator('[aria-current="page"]')
  const project = (page: Page) => page.getByTestId('settings-project-select')
  const query = (page: Page) => new URL(page.url()).searchParams

  test('J2 the switch keeps the section', async ({ page, clean }) => {
    await page.goto(address('project', 'requirements'))
    await settled(page)
    await scope(page, 'global').click()
    await expect(scope(page, 'global')).toBeChecked()
    await expect(current(page)).toHaveText('Requirement sources')
    await expect(page.locator('.settings-body h2').first()).toHaveText('Requirement sources')
    expect(query(page).get('scope')).toBe('global')
    expect(query(page).get('section')).toBe('requirements')
    clean('J2 keeps')
  })

  test('J2 the switch opens the first section where the section is missing', async ({ page, clean }) => {
    await page.goto(address('project', 'reports'))
    await settled(page)
    await scope(page, 'global').click()
    await expect(current(page)).toHaveText('Spaces')
    expect(query(page).get('section')).toBe('spaces')
    await settled(page)
    await scope(page, 'project').click()
    await expect(current(page), 'Spaces is no project section').toHaveText('General')
    clean('J2 first')
  })

  test('J2 Back returns to the section left', async ({ page, clean }) => {
    await page.goto(address('project', 'reports', OTHER))
    await settled(page)
    await scope(page, 'global').click()
    await expect(current(page)).toHaveText('Spaces')
    await page.goBack()
    await expect(scope(page, 'project')).toBeChecked()
    await expect(current(page)).toHaveText('Reports')
    await expect(project(page)).toContainText(OTHER)
    clean('J2 back')
  })

  test('J2 the project survives both ways', async ({ page, clean }) => {
    await page.goto(address('project', 'defects', OTHER))
    await settled(page)
    await scope(page, 'global').click()
    await expect(scope(page, 'global')).toBeChecked()
    expect(query(page).get('project'), 'the address keeps the project').toBe(OTHER)
    await page.getByTestId('settings-nav-milestones').click()
    await expect(current(page)).toHaveText('Milestone sources')
    expect(query(page).get('project'), 'through a section pick').toBe(OTHER)
    await settled(page)
    await scope(page, 'project').click()
    await expect(project(page), 'the same project on the way back').toContainText(OTHER)
    expect(query(page).get('project')).toBe(OTHER)
    await expect(current(page)).toHaveText('Milestone sources')
    clean('J2 project')
  })
})

test.describe('J3: the list asks the scope, never the reader', () => {
  const READERS = [
    { who: 'viewer', role: 'viewer', scopes: ['project:read'], edits: false },
    { who: 'maintainer', role: 'maintainer', scopes: ['project:read', 'project-settings:write'], edits: true },
  ] as const

  for (const reader of READERS) {
    test(`J3 a ${reader.who} sees the nine sections of a project`, async ({ page, clean }) => {
      await page.route('**/api/v1/me', (route) =>
        route.fulfill({
          json: {
            data: {
              id: 'usr_reader',
              kind: 'user',
              name: 'reader',
              scopes: [],
              projects: [{ project: 'demo', role: reader.role, scopes: reader.scopes }],
            },
          },
        }),
      )
      await page.goto(address('project', 'general'))
      await settled(page)
      await expect(entries(page)).toHaveText(PROJECT_CELLS.map((c) => c.label))
      const url = page.locator('#repo-url')
      await expect(url).toBeVisible()
      if (reader.edits) {
        await expect(url).toBeEnabled()
        await expect(page.getByTestId('repo-readonly')).toHaveCount(0)
      } else {
        await expect(url).toBeDisabled()
        await expect(page.getByTestId('repo-readonly')).toHaveText('Maintainer role required')
      }
      clean(`J3 ${reader.who}`)
    })
  }
})
