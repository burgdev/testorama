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
 * LOT 2, the strip (R9): J4 and J5, the first and the last section of each
 * scope at 390 and at 820: the entry whole and clear of the fade, the edge
 * that holds more faded and the other not, one line, the page not scrolled;
 * at the wide tier the column stands. J6, the same on Preferences, with the
 * account entries that come after the sign-in probe. J6 focus: the ring of
 * Preferences' first and last entry, focused by Tab, stands whole inside the
 * strip that clips it. The keyboard walk: every entry, Tab and Shift+Tab,
 * stands clear of the fade. And an entry in the middle of the strip, on
 * arrival and after a scope switch.
 *
 * THE EVIDENCE PAIR is this file's: with SETTINGS_SHOTS set, every J1 cell
 * shoots before it asserts, in light and in dark, and writes the shot's
 * sha256 and axe's serious and critical violations under its side into one
 * manifest. The page a section comes from at the base is shot too (the
 * project's Links topic), and a space without projects (N8). Lot 2's cells
 * shoot at 1440, 820 and 390, and the phone's four states a second time
 * under no motion preference (the reveal moves at once: one settled screen).
 *
 * THE VERSION LABEL'S LINE (openspec effective-version-label, lot 2): J1 as a
 * maintainer, "label:version from global" at 390 and 1440, the screen the
 * server's data moves (A18's cheap form). The journey server has no login (every
 * reader an instance admin), so the condition is staged on the wire: the
 * instance read answers the refusal a project role gets, the effective read the
 * field. The shot is taken before the assertion: the base reads "not visible to
 * this role" and leaves its picture too. The fetch guard stays whole at the
 * tip: where the project inherits, the form never asks the instance read, so the
 * staged refusal is never a failed fetch. The second theme is one shot a side.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page } from '@playwright/test'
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
  /** lot 2's strips: the open entry's text against its fill, and the entry
   *  the fade cuts (composited under the mask's alpha where it stands) */
  ratios?: Record<string, unknown>
}

/** the evidence shot and axe's reading of it: nothing unless the recipe
 *  asked for them. Answers what axe found */
async function evidence(page: Page, name: string, fullPage = true, ratios?: unknown): Promise<string[]> {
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
  if (ratios !== undefined) (side.ratios ??= {})[`${name}.png`] = ratios
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
  return found
}

const WIDTHS = [
  { width: 1440, device: { viewport: { width: 1440, height: 900 } } },
  { width: 390, device: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
] as const
/** dark is the pair's: the gate reads light */
const SCHEMES = SHOTS ? (['light', 'dark'] as const) : (['light'] as const)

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
          // every picker is named (openspec fix-touch-floors-settings, R6 and
          // K8): the Spaces page's allowance went with its cause
          expect.soft(found, 'axe').toEqual([])
          if (SHOTS && width === 390 && cell.section === 'server') {
            // both sides of the pair by one recipe: at the base of
            // fix-touch-floors-settings the table's width zooms the phone out
            // and a full page shot stops at the first screen, so the page's
            // end is shot on its own (at the tip the table is rows and the
            // full page shot is whole: the two read the same end)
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
          console.log(`J1 ${cell.scope} ${cell.section} @${width} ${scheme}: the document is ${scrolls} wide`)
          // Server is held to the width of every other section (openspec
          // fix-touch-floors-settings, K8): its allowance went with its cause
          expect(scrolls, 'no sideways scroll').toBeLessThanOrEqual(width + 1)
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
            expect.soft(found, 'axe').toEqual([])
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

/** J1 (openspec effective-version-label, lot 2): the version label's line as a
 *  maintainer reads it at the project scope. Staged on the wire, in the server's
 *  own shapes: the instance plane's refusal (the scope a project role lacks) and
 *  the effective read's field. The dark theme is the pair's second shot at 390
 *  alone: one text moves, and the gate reads light */
const INSTANCE_READ = /\/api\/v1\/settings(\?|$)/
const EFFECTIVE_READ = /\/api\/v1\/projects\/demo\/settings\/effective(\?|$)/

/** the preview line's computed ratios (A18), read into the manifest with each
 *  shot: the value's and the "from" word's text colour against the nearest
 *  painted background. The data chooses no colour on this line (the tokens are
 *  the row's); the pair reads that nothing moved */
function lineRatios(page: Page): Promise<Record<string, unknown>> {
  return page.evaluate(() => {
    const lum = (c: string) => {
      const [r, g, b] = (c.match(/[\d.]+/g) ?? []).slice(0, 3).map(Number).map((v) => {
        const s = v / 255
        return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * (r ?? 0) + 0.7152 * (g ?? 0) + 0.0722 * (b ?? 0)
    }
    const ratio = (a: string, b: string) => {
      const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p)
      return +((x + 0.05) / (y + 0.05)).toFixed(2)
    }
    const bgOf = (el: Element): string => {
      for (let a: Element | null = el; a; a = a.parentElement) {
        const bg = getComputedStyle(a).backgroundColor
        if (bg && !/rgba\([^)]*, 0\)$/.test(bg)) return bg
      }
      return 'rgb(255, 255, 255)'
    }
    const line = document.querySelector('[data-testid="inherit-eff-cases.version_label"]')
    const value = line?.querySelector('.eff-val')
    const from = line?.querySelector('.eff-from')
    if (!line || !value) return { error: 'no preview line' }
    const bg = bgOf(line)
    const out: Record<string, unknown> = {
      text: (line.textContent ?? '').trim(),
      background: bg,
      value: { color: getComputedStyle(value).color, ratio: ratio(getComputedStyle(value).color, bg) },
    }
    if (from) out.from = { color: getComputedStyle(from).color, ratio: ratio(getComputedStyle(from).color, bg) }
    return out
  })
}

for (const scheme of SCHEMES) {
  for (const { width, device } of WIDTHS) {
    if (scheme === 'dark' && width !== 390) continue
    test.describe(`J1 the version label @${width} ${scheme}: a maintainer's project`, () => {
      test.use(device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      test('J1 maintainer project labels: the label in force, from global', async ({ page, clean }) => {
        await page.route(INSTANCE_READ, (route) =>
          route.fulfill({
            status: 403,
            json: { status: 403, error: 'forbidden', message: 'missing scope: settings:read', guidance: 'this principal does not carry settings:read' },
          }),
        )
        await page.route(EFFECTIVE_READ, (route) =>
          route.fulfill({ json: { data: [], caseVersionLabel: { value: 'label:version', source: 'global' } } }),
        )
        const asked: string[] = []
        page.on('request', (r) => {
          if (INSTANCE_READ.test(r.url())) asked.push(r.url())
        })
        await page.goto(address('project', 'labels'))
        await settled(page)
        // shot before asserting: a wrong screen leaves its picture
        const ratios = await lineRatios(page)
        console.log(`J1 maintainer project labels @${width} ${scheme}: ${JSON.stringify(ratios)}`)
        const found = await evidence(page, `maintainer-project-labels-${width}-${scheme}`, true, ratios)
        expect.soft(found, 'axe').toEqual([])
        const line = page.getByTestId('inherit-eff-cases.version_label')
        await expect(line, 'the label in force').toContainText('label:version')
        await expect(line, 'and where it comes from').toContainText('from global')
        await expect(line).not.toContainText('not visible to this role')
        const inherit = page.getByTestId('inherit-mode-cases.version_label')
        await expect(inherit, 'the selector reads Inherit from global').toHaveText(/Inherit from global/)
        await expect(inherit).toHaveAttribute('aria-checked', 'true')
        expect(asked, 'where the project inherits, the instance read is never asked').toEqual([])
        clean('J1 maintainer project labels')
      })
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

// ── lot 2: the strip (design.md R9; the delta "The section strips of
//    Settings and Preferences follow the open section") ───────────────────

/** lot 2's widths: the phone (the strip scrolls and fades), the tablet (one
 *  line replaces the wrapped lines; the coarse pointer's 44 px stays whole
 *  inside the strip), and the wide tier (the column, unmoved; the pair
 *  shoots it) */
const STRIP_WIDTHS = [
  { width: 1440, device: { viewport: { width: 1440, height: 900 } } },
  { width: 820, device: { viewport: { width: 820, height: 1180 }, hasTouch: true, isMobile: true } },
  { width: 390, device: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
] as const

/** the fade's width: the mask's own (the composables' FADE_PX) */
const FADE_PX = 24

interface StripReading {
  /** the strip's data-scroll: which edge fades */
  state: string | null
  /** the open entry inside the strip's box */
  whole: boolean
  /** clear of each edge that fades (an edge that fades not asks nothing) */
  clearLeft: boolean
  clearRight: boolean
  /** every entry on one line */
  oneLine: boolean
  /** the entries stacked, top to bottom (the column) */
  column: boolean
  /** the page's scroll: the shell's content pane is the scroller (the
   *  per-pane scroll law, base.css), the document never moves */
  scrollY: number
  scrollX: number
  /** the open entry's left and right, from the strip's content box */
  left: number
  right: number
}

/** the strip read in the page: its open entry against its box, its line,
 *  and the page's scroll */
async function readStrip(page: Page, navSelector: string, entrySelector: string, allSelector: string): Promise<StripReading> {
  return page.evaluate(
    ({ navSelector, entrySelector, allSelector, FADE_PX }) => {
      const strip = document.querySelector<HTMLElement>(navSelector)!
      const entry = strip.querySelector<HTMLElement>(entrySelector)!
      const s = strip.getBoundingClientRect()
      const e = entry.getBoundingClientRect()
      const state = strip.getAttribute('data-scroll')
      const cs = getComputedStyle(strip)
      const pane = document.querySelector<HTMLElement>('#main')
      // the content box: where the entries start and end
      const start = s.left + parseFloat(cs.paddingLeft)
      const end = s.right - parseFloat(cs.paddingRight)
      const tops = [...strip.querySelectorAll(allSelector)].map((el) => Math.round(el.getBoundingClientRect().top))
      return {
        state,
        whole: e.left >= s.left - 0.5 && e.right <= s.right + 0.5 && e.top >= s.top - 0.5 && e.bottom <= s.bottom + 0.5,
        clearLeft: state === 'end' || state === 'middle' ? e.left >= s.left + FADE_PX - 0.5 : true,
        clearRight: state === 'start' || state === 'middle' ? e.right <= s.right - FADE_PX + 0.5 : true,
        oneLine: new Set(tops).size === 1,
        column: tops.every((t, i) => i === 0 || t > tops[i - 1]!),
        scrollY: Math.round(pane?.scrollTop ?? window.scrollY),
        scrollX: Math.round(pane?.scrollLeft ?? window.scrollX),
        left: Math.round(e.left - start),
        right: Math.round(end - e.right),
      }
    },
    { navSelector, entrySelector, allSelector, FADE_PX },
  )
}

/** the computed ratios (A18: where the screen chooses a colour): the open
 *  entry's text against its fill, and the entry the fade cuts (the one that
 *  stands partly inside the strip at a fading edge), its text composited
 *  under the mask's alpha where its label stands (a linear fade of FADE_PX
 *  at the edge that fades), against the strip's backdrop. A CSS colour is
 *  whatever the tokens say (oklab included), so each is resolved to sRGB
 *  through a canvas before it is composited */
async function readRatios(page: Page, navSelector: string, entrySelector: string, allSelector: string): Promise<unknown> {
  return page.evaluate(
    ({ navSelector, entrySelector, allSelector, FADE_PX }) => {
      const strip = document.querySelector<HTMLElement>(navSelector)!
      const s = strip.getBoundingClientRect()
      const state = strip.getAttribute('data-scroll')
      const ctx = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!
      const rgba = (css: string): number[] => {
        ctx.clearRect(0, 0, 1, 1)
        ctx.fillStyle = css
        ctx.fillRect(0, 0, 1, 1)
        const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data
        return [r!, g!, b!, a! / 255]
      }
      const lum = (c: number[]): number => {
        const f = (v: number): number => {
          v /= 255
          return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
        }
        return 0.2126 * f(c[0]!) + 0.7152 * f(c[1]!) + 0.0722 * f(c[2]!)
      }
      const ratio = (a: number[], b: number[]): number => {
        const [hi, lo] = [lum(a), lum(b)].sort((x, y) => y - x)
        return Math.round(((hi + 0.05) / (lo + 0.05)) * 100) / 100
      }
      const backdrop = (el: Element | null): number[] => {
        for (let e = el; e; e = e.parentElement) {
          const c = rgba(getComputedStyle(e).backgroundColor)
          if (c[3]! > 0) return c
        }
        return [255, 255, 255, 1]
      }
      const over = (fg: number[], bg: number[]): number[] => [0, 1, 2].map((i) => fg[3]! * fg[i]! + (1 - fg[3]!) * bg[i]!)
      const round = (n: number): number => Math.round(n * 100) / 100
      const read = (el: HTMLElement): Record<string, unknown> => {
        const cs = getComputedStyle(el)
        const base = backdrop(el.parentElement)
        const fill = over(rgba(cs.backgroundColor), base)
        const text = over(rgba(cs.color), fill)
        const r = el.getBoundingClientRect()
        const cx = (r.left + r.right) / 2
        let alpha = 1
        if (state === 'start' || state === 'middle') alpha = Math.min(alpha, Math.max(0, (s.right - cx) / FADE_PX))
        if (state === 'end' || state === 'middle') alpha = Math.min(alpha, Math.max(0, (cx - s.left) / FADE_PX))
        const under = (c: number[]): number[] => [0, 1, 2].map((i) => alpha * c[i]! + (1 - alpha) * base[i]!)
        return {
          label: el.textContent?.trim(),
          text: cs.color,
          fill: cs.backgroundColor,
          alpha: round(alpha),
          ratio: round(ratio(under(text), under(fill))),
        }
      }
      const all = [...strip.querySelectorAll<HTMLElement>(allSelector)]
      // the entry the fade cuts: partly inside the strip, partly behind a fading edge
      const cut = all.find((el) => {
        const r = el.getBoundingClientRect()
        return (r.right > s.left && r.right <= s.right + 0.5 && r.left < s.left - 0.5) || (r.left < s.right && r.left >= s.left - 0.5 && r.right > s.right + 0.5)
      })
      return { state, open: read(strip.querySelector<HTMLElement>(entrySelector)!), cut: cut ? read(cut) : null }
    },
    { navSelector, entrySelector, allSelector, FADE_PX },
  )
}

/** J4 and J5: the first and the last section of each scope. The first
 *  entry stands at the strip's start and leaves the RIGHT edge fading (more
 *  stands behind it); the last stands at its end and the LEFT edge fades */
const STRIP_CELLS = [
  { scope: 'project', section: 'general', edge: 'start' },
  { scope: 'project', section: 'milestones', edge: 'end' },
  { scope: 'global', section: 'spaces', edge: 'start' },
  { scope: 'global', section: 'server', edge: 'end' },
] as const
const labelOf = (section: string): string => [...PROJECT_CELLS, ...GLOBAL_CELLS].find((c) => c.section === section)!.label

/** J6: the first and the last section of Preferences, as J4 */
const PREFS_CELLS = [
  { section: 'appearance', label: 'Appearance', edge: 'start' },
  { section: 'connection', label: 'Connection & data', edge: 'end' },
] as const
const prefsNav = (page: Page) => page.getByRole('navigation', { name: 'Preferences sections' })

/** Preferences settled: its rail drawn and every read answered (the auth
 *  probe too, unless a cell holds it) */
async function settledPrefs(page: Page): Promise<void> {
  await expect(prefsNav(page)).toBeVisible()
  await page.waitForLoadState('networkidle')
}

/** the strip's assertions below 1024 (Settings) or 640 (Preferences): one
 *  line, the open entry whole and clear of the fade, the edge that holds
 *  more fading, the page not scrolled */
function expectStrip(strip: StripReading, edge: 'start' | 'end', where: string): void {
  expect(strip.oneLine, `${where}: one line, never wrapped`).toBe(true)
  expect(strip.whole, `${where}: the entry stands whole in the strip`).toBe(true)
  expect({ left: strip.clearLeft, right: strip.clearRight }, `${where}: clear of the fade`).toEqual({ left: true, right: true })
  expect(strip.state, `${where}: the edge that holds more fades, the other does not`).toBe(edge)
  expect({ y: strip.scrollY, x: strip.scrollX }, `${where}: the page has not scrolled`).toEqual({ y: 0, x: 0 })
  if (edge === 'start') expect(strip.left, `${where}: the first entry stands at the strip's start`).toBeLessThanOrEqual(1)
  else expect(Math.abs(strip.right), `${where}: the last entry stands at the strip's end`).toBeLessThanOrEqual(1)
}

for (const scheme of SCHEMES) {
  for (const { width, device } of STRIP_WIDTHS) {
    test.describe(`J4 J5 @${width} ${scheme}: the strip follows the open section`, () => {
      test.use(device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      for (const cell of STRIP_CELLS) {
        test(`J4 J5 ${cell.scope} ${cell.section}`, async ({ page, clean }) => {
          await page.goto(address(cell.scope, cell.section))
          await settled(page)
          const found = await evidence(page, `strip-${cell.scope}-${cell.section}-${width}-${scheme}`, true, await readRatios(page, '.settings-nav', '[aria-current="page"]', '.nav-item'))
          expect.soft(found, 'axe').toEqual([])
          await expect(nav(page).locator('[aria-current="page"]'), 'its entry is current').toHaveText(labelOf(cell.section))
          const strip = await readStrip(page, '.settings-nav', '[aria-current="page"]', '.nav-item')
          console.log(`J4 J5 ${cell.scope} ${cell.section} @${width} ${scheme}: ${JSON.stringify(strip)}`)
          if (width >= 1024) {
            expect(strip.state, 'the column does not fade').toBe('none')
            expect(strip.column, 'the column stands').toBe(true)
          } else {
            expectStrip(strip, cell.edge, `J4 J5 ${cell.scope} ${cell.section} @${width}`)
          }
          clean(`J4 J5 ${cell.scope} ${cell.section}`)
        })
      }

      // MOTION: the reveal moves the strip at once, with no animation, so
      // the settled screen is one under either motion preference. The pair
      // shoots the phone's four states under no-preference beside the
      // reduced-motion shots every cell takes
      for (const cell of STRIP_CELLS) {
        test(`J4 motion: ${cell.scope} ${cell.section} under no-preference`, async ({ page, clean }) => {
          test.skip(!SHOTS || width !== 390, 'the evidence pair only, at the phone')
          await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'no-preference' })
          await page.goto(address(cell.scope, cell.section))
          await settled(page)
          const found = await evidence(page, `strip-${cell.scope}-${cell.section}-${width}-${scheme}-motion`, true, await readRatios(page, '.settings-nav', '[aria-current="page"]', '.nav-item'))
          expect.soft(found, 'axe').toEqual([])
          const strip = await readStrip(page, '.settings-nav', '[aria-current="page"]', '.nav-item')
          expectStrip(strip, cell.edge, `J4 motion ${cell.scope} ${cell.section}`)
          clean(`J4 motion ${cell.scope} ${cell.section}`)
        })
      }
    })

    test.describe(`J6 @${width} ${scheme}: Preferences' strip follows the open section`, () => {
      test.use(device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      for (const cell of PREFS_CELLS) {
        test(`J6 ${cell.section}`, async ({ page, clean }) => {
          await page.goto(`/preferences/${cell.section}`)
          await settledPrefs(page)
          const found = await evidence(page, `strip-prefs-${cell.section}-${width}-${scheme}`, true, await readRatios(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item'))
          expect.soft(found, 'axe').toEqual([])
          await expect(prefsNav(page).locator('[aria-current="page"]'), 'its entry is current').toHaveText(cell.label)
          const strip = await readStrip(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item')
          console.log(`J6 ${cell.section} @${width} ${scheme}: ${JSON.stringify(strip)}`)
          if (width > 640) {
            expect(strip.state, 'the column does not fade').toBe('none')
            expect(strip.column, 'the column stands above 640').toBe(true)
            await expect(page.locator('.prefs-rail .tor-eyebrow').first(), 'its group labels stand').toBeVisible()
          } else {
            expectStrip(strip, cell.edge, `J6 ${cell.section} @${width}`)
          }
          clean(`J6 ${cell.section}`)
        })
      }

      for (const cell of PREFS_CELLS) {
        test(`J6 motion: ${cell.section} under no-preference`, async ({ page, clean }) => {
          test.skip(!SHOTS || width !== 390, 'the evidence pair only, at the phone')
          await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'no-preference' })
          await page.goto(`/preferences/${cell.section}`)
          await settledPrefs(page)
          const found = await evidence(page, `strip-prefs-${cell.section}-${width}-${scheme}-motion`, true, await readRatios(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item'))
          expect.soft(found, 'axe').toEqual([])
          const strip = await readStrip(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item')
          expectStrip(strip, cell.edge, `J6 motion ${cell.section}`)
          clean(`J6 motion ${cell.section}`)
        })
      }
    })
  }
}

/** the signed-in probe, answered on the wire (the scratch server has no
 *  login door): the Account group joins the rail when it lands */
const SIGNED_IN = {
  data: {
    kind: 'user',
    user: { id: 'usr_late', login: 'late', display_name: 'Late Sign-in', email: 'late@example.test', is_admin: false, created_at: 1 },
    global_admin: false,
    groups: [],
    projects: [],
  },
}

/** the four entries before the probe answers, and the seven after it */
const BEFORE = ['Appearance', 'Defaults', 'Notifications', 'Connection & data']
const AFTER = ['Appearance', 'Defaults', 'Notifications', 'Profile & password', 'Access tokens', 'Sessions', 'Connection & data']

test.describe('J6 @640: the account entries come late', () => {
  test.use({ viewport: { width: 640, height: 900 }, hasTouch: true, isMobile: true })
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
    if (CLOCK) await page.clock.setFixedTime(CLOCK)
  })

  // The strip is drawn while the sign-in probe is held; the probe answers
  // a user after it, and the account entries join between Notifications and
  // Connection & data. The fade and the open entry follow (R9, lot 2;
  // useScrollFades watches the entries that come and go)
  for (const cell of PREFS_CELLS) {
    test(`J6 late: ${cell.section} open when the sign-in answers`, async ({ page, clean }) => {
      let release!: () => void
      const held = new Promise<void>((resolve) => {
        release = resolve
      })
      await page.route('**/api/v1/me', async (route) => {
        await held
        await route.fulfill({ json: SIGNED_IN })
      })
      await page.goto(`/preferences/${cell.section}`)
      await expect(prefsNav(page).locator('.rail-item')).toHaveText(BEFORE)
      await expect(prefsNav(page).locator('[aria-current="page"]'), 'its entry is current').toHaveText(cell.label)
      // the probe is held on purpose, so the network never idles here: a beat
      // for the rest of the page's reads and what still paints
      await page.waitForTimeout(800)
      let strip = await readStrip(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item')
      console.log(`J6 late ${cell.section} @640 before the answer: ${JSON.stringify(strip)}`)
      // soft: the cell goes on to the answer and shoots what stands after it
      expect.soft(strip.state, 'before the answer the four entries fit: no edge fades').toBe('none')

      release()
      await expect(prefsNav(page).locator('.rail-item')).toHaveText(AFTER)
      const found = await evidence(page, `strip-prefs-late-${cell.section}-640-light`, true, await readRatios(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item'))
      expect.soft(found, 'axe').toEqual([])
      strip = await readStrip(page, '.prefs-rail', '.rail-item[aria-current="page"]', '.rail-item')
      console.log(`J6 late ${cell.section} @640 after the answer: ${JSON.stringify(strip)}`)
      expectStrip(strip, cell.edge, `J6 late ${cell.section} @640`)
      clean(`J6 late ${cell.section}`)
    })
  }
})

/** the scroll event of a focus scroll has been answered and the fade drawn */
const painted = (page: Page) => page.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))))

/** Tab from where the page's focus stands until it reaches the target */
async function tabTo(page: Page, target: Locator): Promise<void> {
  for (let i = 0; i < 80; i++) {
    await page.keyboard.press('Tab')
    if (await target.evaluate((el) => el === document.activeElement)) return
  }
  throw new Error('Tab never reached the entry')
}

interface RingReading {
  focusVisible: boolean
  /** the global ring's outline: off on an entry that draws its ring inside */
  outline: string
  /** a box-shadow layer: inset, --tor-focus-width wide, in a colour */
  inset: boolean
  /** what each side of the ring, as it paints, keeps inside the strip's clip
   *  (the scroller's padding box): below zero is cut */
  left: number
  right: number
  top: number
  bottom: number
}

/** the focused entry's ring against the strip that clips it */
async function readRing(page: Page, navSelector: string): Promise<RingReading> {
  return page.evaluate((navSelector) => {
    const strip = document.querySelector<HTMLElement>(navSelector)!
    const entry = document.activeElement as HTMLElement
    const cs = getComputedStyle(entry)
    const own = getComputedStyle(strip)
    const s = strip.getBoundingClientRect()
    const e = entry.getBoundingClientRect()
    // an outline stands outside the box by its offset and width; an inset
    // shadow reaches nowhere outside it
    const reach = cs.outlineStyle === 'none' ? 0 : parseFloat(cs.outlineOffset) + parseFloat(cs.outlineWidth)
    const width = getComputedStyle(document.documentElement).getPropertyValue('--tor-focus-width').trim()
    const inset = cs.boxShadow
      .split(/,(?![^(]*\))/)
      .some((layer) => layer.includes(`0px 0px 0px ${width} inset`) && !/rgba\([^)]*, 0\)/.test(layer))
    const inside = (n: number): number => Math.round(n * 10) / 10
    return {
      focusVisible: entry.matches(':focus-visible'),
      outline: cs.outlineStyle,
      inset,
      left: inside(e.left - reach - (s.left + parseFloat(own.borderLeftWidth))),
      right: inside(s.right - parseFloat(own.borderRightWidth) - (e.right + reach)),
      top: inside(e.top - reach - (s.top + parseFloat(own.borderTopWidth))),
      bottom: inside(s.bottom - parseFloat(own.borderBottomWidth) - (e.bottom + reach)),
    }
  }, navSelector)
}

/** the ring is the house's inset one and nothing of it is cut */
function expectRingWhole(ring: RingReading, where: string): void {
  expect.soft(ring.focusVisible, `${where}: focused by the keyboard`).toBe(true)
  expect.soft(ring.outline, `${where}: no outer outline for the strip to cut`).toBe('none')
  expect.soft(ring.inset, `${where}: the inset ring is drawn`).toBe(true)
  const cut = (['left', 'right', 'top', 'bottom'] as const).filter((side) => ring[side] < -0.5)
  expect.soft(cut, `${where}: the ring stands whole inside the strip`).toEqual([])
}

/** J6 focus: the strip's two widths. At 640 the four entries fit, so the
 *  account entries are signed in there: the last one stands at the strip's
 *  end, as at 390 */
const FOCUS_WIDTHS = [
  { width: 390, account: false, device: STRIP_WIDTHS[2].device },
  { width: 640, account: true, device: { viewport: { width: 640, height: 900 }, hasTouch: true, isMobile: true } },
] as const

for (const scheme of SCHEMES) {
  for (const { width, account, device } of FOCUS_WIDTHS) {
    test.describe(`J6 focus @${width} ${scheme}: the ring of a focused entry`, () => {
      test.use(device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      test('J6 focus: the first and the last entry, by Tab', async ({ page, clean }) => {
        if (account) await page.route('**/api/v1/me', (route) => route.fulfill({ json: SIGNED_IN }))
        await page.goto('/preferences/appearance')
        await settledPrefs(page)
        const items = prefsNav(page).locator('.rail-item')
        await expect(items).toHaveText(account ? AFTER : BEFORE)
        for (const which of ['first', 'last'] as const) {
          await tabTo(page, which === 'first' ? items.first() : items.last())
          await painted(page)
          // shot before asserting: a cut ring leaves its picture
          const found = await evidence(page, `focus-prefs-${which}-${width}-${scheme}`)
          expect.soft(found, 'axe').toEqual([])
          const ring = await readRing(page, '.prefs-rail')
          console.log(`J6 focus ${which} @${width} ${scheme}: ${JSON.stringify(ring)}`)
          expectRingWhole(ring, `J6 focus ${which} @${width}`)
        }
        clean('J6 focus')
      })
    })
  }
}

/** the walk: each strip with its first section open */
const WALKS = [
  { name: 'settings project', width: 390, path: address('project', 'general'), strip: '.settings-nav', items: '.nav-item' },
  { name: 'settings global', width: 390, path: address('global', 'spaces'), strip: '.settings-nav', items: '.nav-item' },
  { name: 'settings project', width: 820, path: address('project', 'general'), strip: '.settings-nav', items: '.nav-item' },
  { name: 'settings global', width: 820, path: address('global', 'spaces'), strip: '.settings-nav', items: '.nav-item' },
  { name: 'preferences', width: 390, path: '/preferences/appearance', strip: '.prefs-rail', items: '.rail-item' },
] as const

for (const scheme of SCHEMES) {
  for (const walk of WALKS) {
    test.describe(`keyboard @${walk.width} ${scheme}: ${walk.name}`, () => {
      test.use(STRIP_WIDTHS.find((w) => w.width === walk.width)!.device)
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        if (CLOCK) await page.clock.setFixedTime(CLOCK)
      })

      test(`keyboard ${walk.name}: every focused entry clear of the fade`, async ({ page, clean }) => {
        await page.goto(walk.path)
        await (walk.strip === '.prefs-rail' ? settledPrefs(page) : settled(page))
        const items = page.locator(`${walk.strip} ${walk.items}`)
        const last = (await items.count()) - 1
        expect(last, 'the strip has entries to walk').toBeGreaterThan(0)
        await tabTo(page, items.first())
        const stops = [
          ...Array.from({ length: last + 1 }, (_, i) => ({ i, key: i === 0 ? '' : 'Tab' })),
          ...Array.from({ length: last }, (_, n) => ({ i: last - 1 - n, key: 'Shift+Tab' })),
        ]
        for (const { i, key } of stops) {
          if (key) await page.keyboard.press(key)
          await expect(items.nth(i)).toBeFocused()
          await painted(page)
          const label = (await items.nth(i).innerText()).trim()
          const where = `keyboard ${walk.name} @${walk.width} ${key || 'Tab'} to ${label}`
          // the UI review's case: an entry cut at the right edge, focused
          if (key === 'Tab' && walk.width === 390 && walk.name === 'settings project' && label === 'Labels and properties') {
            await evidence(page, `focus-cut-project-labels-390-${scheme}`)
          }
          const at = await readStrip(page, walk.strip, ':focus', walk.items)
          console.log(`${where} ${scheme}: ${JSON.stringify(at)}`)
          expect
            .soft({ whole: at.whole, left: at.clearLeft, right: at.clearRight, y: at.scrollY, x: at.scrollX }, `${where}: whole, clear of the fade, the page not scrolled`)
            .toEqual({ whole: true, left: true, right: true, y: 0, x: 0 })
        }
        clean(`keyboard ${walk.name}`)
      })
    })
  }
}

/** an entry in the MIDDLE of the strip: Milestone sources at Global, the sixth
 *  of nine. Both edges fade and the entry is clear of both: a strip clamped at
 *  an end proves neither */
test.describe('J4 @390: an entry in the middle of the strip', () => {
  test.use(STRIP_WIDTHS[2].device)
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
    if (CLOCK) await page.clock.setFixedTime(CLOCK)
  })

  async function expectMiddle(page: Page, where: string): Promise<void> {
    await expect(entries(page), 'the list of the scope').toHaveText(GLOBAL_CELLS.map((c) => c.label))
    await expect(nav(page).locator('[aria-current="page"]'), 'its entry is current').toHaveText('Milestone sources')
    await painted(page)
    const strip = await readStrip(page, '.settings-nav', '[aria-current="page"]', '.nav-item')
    console.log(`${where}: ${JSON.stringify(strip)}`)
    expect(
      { state: strip.state, whole: strip.whole, left: strip.clearLeft, right: strip.clearRight, y: strip.scrollY, x: strip.scrollX },
      `${where}: both edges fade, the entry whole and clear of both, the page not scrolled`,
    ).toEqual({ state: 'middle', whole: true, left: true, right: true, y: 0, x: 0 })
  }

  test('J4 middle: on arrival', async ({ page, clean }) => {
    await page.goto(address('global', 'milestones'))
    await settled(page)
    await expectMiddle(page, 'J4 middle on arrival')
    clean('J4 middle arrival')
  })

  test('J4 middle: after a scope switch', async ({ page, clean }) => {
    await page.goto(address('project', 'milestones'))
    await settled(page)
    await page.getByTestId('settings-scope-global').click()
    await expect(page.getByTestId('settings-scope-global')).toBeChecked()
    await settled(page)
    await expectMiddle(page, 'J4 middle after the switch')
    clean('J4 middle switch')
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
