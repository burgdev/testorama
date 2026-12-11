/**
 * detectors-id-column (openspec fix-narrow-tier-overflow, items 5 and 6;
 * design 3 and design 5, P6.1): THE JS DETECTORS SECTION's CHIP IN ITS COLUMN.
 *
 * THE FINDING (design 0, item 6): the registry's id track is fixed
 * (`--det-id-col: 8rem`: 128 px) "so every name starts at the same edge
 * whatever a chip's own width" — true only for a constant-width chip. In the
 * proportional face (the interactive id's `font: inherit` reset, item 5) the
 * REAL rows read 121 and 120 px (the ids' glyphs differ: 7 and 8 px spare), a
 * scratch mount 125 (3 px). ABSORBED BY ITEM 5: with the grammar's face the
 * chip stands 107 px whatever the characters (21 px spare); the track's value
 * stays; its comment is re-taken.
 *
 * WHAT IS GATED (design 5, P6.1; 1440 with a mouse and 390 with touch, both
 * themes by the H1 recipe): a MOCKED listing of two project-tier detectors
 * (the registry lists nothing on an anonymous server: the create answers 403;
 * the listing is the page's own GET, answered here with two rows whose ids'
 * glyphs differ); each chip computes the `--tor-font-mono` family at 12 px,
 * line 12, and stands 107 wide; at 1440 its right edge lies at least 12 px
 * inside the id track's end (128 px) and the name starts at the track's end
 * plus the gap (140); at 390 the same face in the stacked row's free track.
 * Nothing is written: the cell mocks and writes nothing (design 6, hazard 9).
 *
 * THE MUTANTS: m5-a (`font: inherit` back: the row's face, 121 and 120);
 * m6-a (`--det-id-col` at 100px: the room).
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const PROJECT = 'demo'
const SETTINGS = `/settings?scope=project&project=${PROJECT}&section=detectors`
const LIST = `**/api/v1/projects/${PROJECT}/detectors`
/** two project-tier rows whose ids' glyphs differ in a proportional face (the spec lane's real rows' shape) */
const IDS = ['det_01M6VZA2NM02VB4BP69JS7K3Y2', 'det_01M6VZA2NM02VB4BP69PMB1VPF']

function detectorRow(id: string, name: string, slug: string) {
  return {
    id,
    displayId: `DET-${id.slice(-7).toUpperCase()}`,
    tier: 'project',
    ownerId: PROJECT,
    type: `js:p.${slug}`,
    slug,
    name,
    description: 'Keys failures by their first line',
    configSchema: '',
    activeGenerationId: 'dgn_a',
    draftGenerationId: 'dgn_d',
    activeCodeHash: '3f9a1c2b8d4e6f10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    engineVersion: 'goja-20261124180248',
    createdBy: 'user:ada',
    createdAt: 1_700_000_000_000,
    updatedAt: 1_700_000_060_000,
  }
}
const LISTING = {
  data: [detectorRow(IDS[0]!, 'Checkout failures by shape', 'checkout-shapes'), detectorRow(IDS[1]!, 'Flaky retry detector', 'flaky-retry')],
  capabilities: { org: false, space: false, project: true, runtime: true },
}

/** the page's readers: a font token's computed family and size, an element's computed face */
function FACE_TOOLS(): void {
  const probe = (css: string): { family: string; size: string } => {
    const p = document.createElement('span')
    p.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;${css}`
    document.body.appendChild(p)
    const cs = getComputedStyle(p)
    const read = { family: cs.fontFamily, size: cs.fontSize }
    p.remove()
    return read
  }
  ;(window as unknown as { __det: unknown }).__det = {
    tokenFont: (name: string): string => probe(`font-family:var(${name})`).family,
    tokenSize: (name: string): string => probe(`font-size:var(${name})`).size,
  }
}

type ChipRead = {
  testid: string
  family: string
  size: string
  lineHeight: string
  mono: string
  min: string
  width: number
  height: number
  /** the id track's end, the row's content left and the chip's right edge, page coordinates */
  trackEnd: number
  rowX: number
  right: number
  nameX: number
  track: number
  tier: string | null
}

/** every row's chip: its face and box against the id track (the grid's own numbers, never a style's intent) */
const readChips = (page: Page): Promise<ChipRead[]> =>
  page.evaluate(() => {
    const t = (window as unknown as { __det: { tokenFont: (n: string) => string; tokenSize: (n: string) => string } }).__det
    const mono = t.tokenFont('--tor-font-mono')
    const min = t.tokenSize('--tor-text-min')
    return [...document.querySelectorAll<HTMLElement>('[data-testid="detectors-rows"] .det-row')].map((row) => {
      const chip = row.querySelector<HTMLElement>('.det-id')
      if (!chip) throw new Error('a row without its chip')
      const cs = getComputedStyle(chip)
      const cr = chip.getBoundingClientRect()
      const rr = row.getBoundingClientRect()
      const rs = getComputedStyle(row)
      const tracks = rs.gridTemplateColumns.split(' ').map((v) => parseFloat(v))
      const gap = parseFloat(rs.columnGap || rs.gap || '0') || 0
      // the id area: the first track at the wide tier; the first TWO stacked at the compact tier (the one-tier row's 'id id')
      const stacked = rs.gridTemplateAreas.includes('id id')
      const track = stacked && tracks.length > 1 ? tracks[0]! + gap + tracks[1]! : tracks[0]!
      const name = row.querySelector<HTMLElement>('.det-name')
      return {
        testid: chip.getAttribute('data-testid') ?? '',
        family: cs.fontFamily,
        size: cs.fontSize,
        lineHeight: cs.lineHeight,
        mono,
        min,
        width: Math.round(cr.width * 10) / 10,
        height: Math.round(cr.height * 10) / 10,
        trackEnd: Math.round((rr.x + track) * 10) / 10,
        rowX: Math.round(rr.x * 10) / 10,
        right: Math.round(cr.right * 10) / 10,
        nameX: name ? Math.round(name.getBoundingClientRect().x * 10) / 10 : -1,
        track,
        tier: row.getAttribute('data-tier'),
      }
    })
  })

const clearStoredTheme = async (page: Page): Promise<void> => {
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
}

const TIERS = [
  { name: '1440 with a mouse', viewport: { width: 1440, height: 900 }, touch: false },
  { name: '390 with touch', viewport: { width: 390, height: 844 }, touch: true },
] as const

for (const theme of ['light', 'dark'] as const) {
  for (const tier of TIERS) {
    test.describe(`the JS detectors section's chip in its id track, ${theme} at ${tier.name}`, () => {
      test.use({ viewport: tier.viewport, hasTouch: tier.touch, isMobile: tier.touch, colorScheme: theme, reducedMotion: 'reduce' })

      test('P6.1: over a mocked listing of two project-tier detectors each chip computes the grammar\'s face (mono 12, line 12) and stands 107 wide, its right edge at least 12 px inside the track\'s end, the name at the track\'s end plus the gap (the stacked row\'s free track at 390)', async ({ page, clean }) => {
        // THE MOCKED LISTING: the page's own GET answered with two rows; nothing is written
        const answered: string[] = []
        await page.route(LIST, async (route) => {
          answered.push(route.request().method())
          if (route.request().method() !== 'GET') {
            await route.abort()
            return
          }
          await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(LISTING) })
        })
        await clearStoredTheme(page)
        await page.addInitScript(FACE_TOOLS)
        await page.goto(SETTINGS)
        await appReady(page)
        await expect(page.locator('html'), `${theme} ${tier.name}: the theme`).toHaveAttribute('data-theme', theme)
        await page.locator('[data-testid="detectors-rows"] .det-row').first().waitFor({ state: 'visible', timeout: 15000 })
        await page.evaluate(() => document.fonts.ready)
        await page.waitForTimeout(200)
        expect(await page.locator('[data-testid="detectors-rows"] .det-row').count(), 'the two mocked rows render').toBe(2)
        expect(await page.locator('.det').evaluate((el) => el.classList.contains('det-one-tier')), 'one tier listed: the per-row label is off').toBe(true)

        const chips = await readChips(page)
        // every row's line is logged BEFORE the first assertion (the oracle reads both rows on the tip)
        for (const c of chips) {
          console.log(`detectors-id-column ${theme} ${tier.name}: ${c.testid} ${c.family.split(',')[0]} ${c.size} / line ${c.lineHeight}, ${c.width} by ${c.height}; track ${c.track}, track end ${c.trackEnd}, chip right ${c.right}; name x ${c.nameX} (row x ${c.rowX})`)
        }
        for (const c of chips) {
          expect(c.tier, `${c.testid}: a project-tier row`).toBe('project')
          expect(c.family, `${c.testid}: computes the --tor-font-mono family (m5-a: the row's face)`).toBe(c.mono)
          expect(c.family.replace(/^["']/, '').startsWith('JetBrains Mono'), `${c.testid}: the family's first face is JetBrains Mono`).toBe(true)
          expect(c.size, `${c.testid}: 12 px`).toBe('12px')
          expect(c.min, 'the size token reads 12px on this page').toBe('12px')
          expect(c.lineHeight, `${c.testid}: line 12`).toBe('12px')
          expect(c.width, `${c.testid}: the chip stands 107 wide whatever its characters (the tip read 121 and 120)`).toBeCloseTo(107, 0)
          expect(c.height, `${c.testid}: the chip's 18px badge`).toBe(18)
        }
        // THE ROOM: each chip's right edge at least 12 px inside the track's end; the name at the track's end plus the gap
        const spares = await page.evaluate(() =>
          [...document.querySelectorAll<HTMLElement>('[data-testid="detectors-rows"] .det-row')].map((row) => {
            const chip = row.querySelector<HTMLElement>('.det-id')!
            const rr = row.getBoundingClientRect()
            const rs = getComputedStyle(row)
            const tracks = rs.gridTemplateColumns.split(' ').map((v) => parseFloat(v))
            const gap = parseFloat(rs.columnGap || rs.gap || '0') || 0
            const stacked = rs.gridTemplateAreas.includes('id id')
            const track = stacked && tracks.length > 1 ? tracks[0]! + gap + tracks[1]! : tracks[0]!
            const name = row.querySelector<HTMLElement>('.det-name')!
            return { spare: Math.round((rr.x + track - chip.getBoundingClientRect().right) * 10) / 10, nameAt: Math.round((name.getBoundingClientRect().x - rr.x - track - gap) * 10) / 10, track, gap }
          }),
        )
        for (const [i, s] of spares.entries()) {
          console.log(`detectors-id-column ${theme} ${tier.name}: row ${i + 1} spare ${s.spare} px in a ${s.track} px track (gap ${s.gap}); the name at the track's end plus the gap: ${s.nameAt}`)
          expect(s.spare, `${theme} ${tier.name}, row ${i + 1}: the chip's right edge lies at least 12 px inside the track's end (m6-a: the room)`).toBeGreaterThanOrEqual(12)
          if (!tier.touch) {
            expect(s.track, `${theme}: the id track is --det-id-col, 8rem = 128 px`).toBe(128)
            expect(s.spare, `${theme}, row ${i + 1}: 21 px spare`).toBeCloseTo(21, 0)
            expect(s.nameAt, `${theme}, row ${i + 1}: the name starts at the track's end plus the gap`).toBeCloseTo(0, 0)
          }
        }
        expect(answered, 'the listing was read, never written').toEqual(['GET'])
        await clean(`${theme} ${tier.name}: zero failed fetches (the listing mocked)`)
      })
    })
  }
}
