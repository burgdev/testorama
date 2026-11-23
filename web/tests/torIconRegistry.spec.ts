/**
 * TorIcon registry spec (ux-overhaul lane E, audit major #9): the
 * icon law is "allureIcons first, Lucide fallback, one icon per
 * concept" (DESIGN.md iconography + allure-parity skill). The registry
 * reorientation re-pointed every concept that exists in the package's
 * ~85-icon set to allureIcons (rendered through THEIR SvgIcon via
 * PreactIsland — never hand-rolled approximations); Lucide stays only
 * where allureIcons genuinely has no glyph. This spec pins:
 *   1. every registry entry resolves (allure id string or component)
 *   2. every allure id is a REAL icon in the pinned package version
 *   3. the nine audited concepts (close/chevron/check/fullscreen/
 *      search/kebab/external/retry/download) resolve to exactly one
 *      icon each, from the allure set where it exists
 *   4. TorIcon renders an <svg> for both paths (allure + Lucide)
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { allureIcons } from '@allurereport/web-components/core'
import TorIcon from '@/components/ui/TorIcon.vue'

const SRC = join(import.meta.dirname, '..', 'src')

/** every .vue/.ts file under src/ (for the reference-resolution walk) */
function walkSrc(dir: string = SRC): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walkSrc(p))
    else if (name.endsWith('.vue') || name.endsWith('.ts')) out.push(p)
  }
  return out
}

// the registry's two halves are not exported; the component is the
// contract — but the SOURCE is the law, so the spec reads it to keep
// the split honest (a name moving sides without a comment update
// should fail here, not in a review)
const source = await import('node:fs').then((fs) =>
  fs.readFileSync('src/components/ui/TorIcon.vue', 'utf8'),
)

const ALLURE_BLOCK = source.slice(
  source.indexOf('const ALLURE'),
  source.indexOf('const LUCIDE'),
)
const LUCIDE_BLOCK = source.slice(
  source.indexOf('const LUCIDE'),
  source.indexOf('const REGISTRY'),
)

/** every registry entry line in the ALLURE block (quoted or bare keys) */
const allureEntries = [...ALLURE_BLOCK.matchAll(/(?:^|\s)'?([\w-]+)'?:\s*allureIcons\.(\w+)/gm)].map(
  (m) => [m[1], m[2]] as const,
)
/** every entry line in the LUCIDE block (quoted or bare keys) */
const lucideNames = [...LUCIDE_BLOCK.matchAll(/(?:^|\s)'?([\w-]+)'?:\s*[A-Z]\w*,?$/gm)].map((m) => m[1])

const packageIconIds = new Set(Object.values(allureIcons) as readonly string[])

/** the full registry: every concept TorIcon can render */
const registryNames = new Set([...allureEntries.map(([c]) => c), ...lucideNames])

describe('TorIcon registry — allureIcons first, Lucide fallback', () => {
  it('the registry keeps its audited baseline: >= 36 allure + >= 33 Lucide (counts corrected by the E-review fix round)', () => {
    // floors, not exact pins: TorIcon.vue is a SHARED landed surface —
    // another lane added the `regressed` concept mid-round (the E2
    // zone-conflict item) and exact counts would break their in-flight
    // tree. Deletions below the audited baseline still fail here, and
    // a concept disappearing entirely is caught by the reference-
    // resolution tests below. (The tasks.md ledger text was the count
    // bug the review filed — 39/27 claimed, 36/33 real — fixed there.)
    expect(allureEntries.length).toBeGreaterThanOrEqual(36)
    expect(lucideNames.length).toBeGreaterThanOrEqual(33)
    // no concept lives on both sides (one icon per concept)
    const dupes = lucideNames.filter((n) => allureEntries.some(([k]) => k === n))
    expect(dupes, `concepts on both sides: ${dupes.join(', ')}`).toEqual([])
  })

  it('every allure entry references a real icon in the pinned package', () => {
    for (const [concept, key] of allureEntries) {
      const id = (allureIcons as Record<string, string>)[key]
      expect(id, `allureIcons.${key} (concept ${concept}) does not exist`).toBeDefined()
      expect(
        packageIconIds.has(id),
        `allureIcons.${key} resolved to ${id}, not in the package set`,
      ).toBe(true)
    }
  })

  it('the nine audited concepts resolve to one allure icon each (download excepted)', () => {
    // audit major #9: close/chevron/check/fullscreen/search had 2-3
    // icons across the app; kebab/external/retry/download too. Allure
    // has no plain download glyph (only download-CLOUD) — download
    // stays Lucide by documented fallback, everything else is allure.
    const expectAllure = (concept: string, key: string) => {
      const pair = allureEntries.find(([k]) => k === concept)
      expect(pair, `concept ${concept} missing from the allure side`).toBeDefined()
      expect(pair![1]).toBe(key)
      expect(lucideNames, `concept ${concept} must not also be Lucide`).not.toContain(concept)
    }
    expectAllure('x', 'lineGeneralXClose')
    expectAllure('chevron-down', 'lineArrowsChevronDown')
    expectAllure('chevron-up', 'lineArrowsChevronUp')
    expectAllure('chevron-right', 'lineArrowsChevronRight')
    expectAllure('check', 'lineGeneralCheck')
    expectAllure('fullscreen', 'lineLayoutsMaximize2')
    expectAllure('exit-fullscreen', 'lineLayoutsMinimize2')
    expectAllure('search', 'lineGeneralSearchMd')
    expectAllure('external', 'lineGeneralLinkExternal')
    expectAllure('refresh', 'lineArrowsRefreshCcw1')
    // the documented Lucide fallbacks (verified absent from 3.22.1)
    for (const fallback of ['download', 'more', 'chevron-left']) {
      expect(lucideNames, `concept ${fallback} should be a Lucide fallback`).toContain(fallback)
      expect(
        allureEntries.find(([k]) => k === fallback),
        `concept ${fallback} exists in allureIcons now? move it and update this spec`,
      ).toBeUndefined()
    }
  })

  it('the defect lifecycle + entity ruling resolves to the stated sides (fix-defect-icon-system §2a/§2b)', () => {
    // the circle grammar's backbone is Allure's OWN triage set (the
    // root DESIGN.md's 1:1 promise); the candidate rings are Lucide
    // (no dashed/broken circle in the 3.22.1 set — verified)
    const expectAllure2 = (concept: string, key: string) => {
      const pair = allureEntries.find(([k]) => k === concept)
      expect(pair, `concept ${concept} missing from the allure side`).toBeDefined()
      expect(pair![1]).toBe(key)
    }
    expectAllure2('defect-new', 'lineAlertsNew')
    expectAllure2('defect-open', 'lineShapesDotCircle')
    expectAllure2('defect-fixed', 'lineAlertsFixed')
    expectAllure2('defect-closed', 'solidCheckCircle')
    expectAllure2('defect-invalid', 'solidMinusCircle')
    // THE OWNER'S RULING (2026-11-22): the Defects ENTITY glyph is
    // Allure's bug — the concept moved from the Lucide fallback to the
    // allure side (allureIcons first; lineDevBug2 IS the bug noun)
    expectAllure2('bug', 'lineDevBug2')
    expect(lucideNames, 'bug must not also be Lucide').not.toContain('bug')
    for (const fallback of ['suggestion', 'suggestion-dismissed'])
      expect(lucideNames, `concept ${fallback} should be a Lucide fallback`).toContain(fallback)
  })

  it('renders an svg through the package components (allure path)', async () => {
    const wrapper = mount(TorIcon, { props: { name: 'x', size: 14 } })
    await new Promise((r) => setTimeout(r, 0))
    const svg = wrapper.element.querySelector('svg')
    expect(svg).toBeTruthy()
    // SvgIcon's components default width/height to 1em and expect CSS
    // (their size-* classes) to size them; TorIcon pins the pixel size
    // via inline style, which beats any class in every real browser
    expect(svg!.style.width).toBe('14px')
    expect(svg!.style.height).toBe('14px')
    // stroke color follows the surrounding text, like the Lucide path
    expect(svg!.innerHTML).toContain('currentColor')
  })

  it('keeps the allure svg inline (SvgIcon sets display:block, which breaks text-flow parents)', () => {
    expect(source).toMatch(/\.tor-icon-allure :deep\(svg\)\s*\{\s*display:\s*inline;/)
  })

  it('Lucide renders at the 1.5 stroke (the primary set wins — no weight mixing within a surface)', () => {
    // fix-b2-tokens B2-12: allureIcons render at 1.5; Lucide was pinned
    // to 1.75, mixing weights inside surfaces that use both
    const src = readFileSync(
      join(import.meta.dirname, '..', 'src', 'components', 'ui', 'TorIcon.vue'),
      'utf8',
    )
    expect(src).toContain(':stroke-width="1.5"')
    expect(src).not.toContain(':stroke-width="1.75"')
  })

  it('renders an svg for a documented Lucide fallback', () => {
    const wrapper = mount(TorIcon, { props: { name: 'download', size: 16 } })
    expect(wrapper.element.tagName).toBe('svg')
    expect(wrapper.element.querySelector('svg') ?? wrapper.element).toBeTruthy()
  })

  it('unknown names still render the missing-glyph sentinel', () => {
    const wrapper = mount(TorIcon, { props: { name: 'no-such-concept' } })
    expect(wrapper.find('.tor-icon-missing').exists()).toBe(true)
  })
})

/** every icon referenced from src/ must resolve in the registry — a
 * typo ships the silent missing-glyph sentinel otherwise (E review
 * minor: the ≥ thresholds could not see unaudited references; the
 * review verified every reference resolves today — this pins it).
 *
 * Covered statically:
 *   1. <TorIcon name="…"> literal attributes
 *   2. string literals in RESULT position of <TorIcon :name="…">
 *      expressions (ternary branches); comparison operands
 *      (=== 'error') are stripped first — they compare, not render
 *   3. icon: '…' object literals (nav items, crumb configs, status
 *      glyph maps) — EXCEPT lib/dashboardCharts.ts, whose icon:
 *      'circle' is an ECharts legend marker shape, not a TorIcon name
 * NOT covered (indirect, unresolved statically): :name="{item|g|s|spec}.icon",
 * trackerIcon(…), TYPE_ICON[t.type], t.torIcon — their sources are
 * config literals of shape (3) wherever they exist today. */
describe('every icon reference in src/ resolves in the registry', () => {
  const staticNames: { where: string; name: string }[] = []
  const expressionNames: { where: string; name: string }[] = []
  const iconLiterals: { where: string; name: string }[] = []
  let torIconTags = 0

  for (const file of walkSrc()) {
    if (file.endsWith('components/ui/TorIcon.vue')) continue // it IS the registry
    const rel = 'src/' + file.slice(SRC.length + 1)
    const text = readFileSync(file, 'utf8')
    for (const tag of text.matchAll(/<TorIcon\b[^>]*>/gs)) {
      torIconTags++
      for (const m of tag[0].matchAll(/(?<![:\w])name=["']([a-z0-9-]+)["']/g))
        staticNames.push({ where: rel, name: m[1] })
      const expr = tag[0].match(/:name="([^"]+)"/)
      if (expr) {
        const results = expr[1].replace(/[=!]==\s*'[^']*'/g, '')
        for (const m of results.matchAll(/'([a-z0-9-]+)'/g))
          expressionNames.push({ where: rel, name: m[1] })
      }
    }
    if (!rel.endsWith('lib/dashboardCharts.ts'))
      for (const m of text.matchAll(/\bicon:\s*["']([a-z0-9-]+)["']/g))
        iconLiterals.push({ where: rel, name: m[1] })
  }

  const bad = (refs: { where: string; name: string }[]) =>
    refs.filter((r) => !registryNames.has(r.name)).map((r) => `${r.where}: ${r.name}`)

  it('the scan itself is healthy (pinned sample sizes — regex rot fails here, not silently)', () => {
    expect(torIconTags).toBeGreaterThanOrEqual(200)
    expect(new Set(staticNames.map((s) => s.name)).size).toBeGreaterThanOrEqual(40)
    expect(new Set(expressionNames.map((s) => s.name)).size).toBeGreaterThanOrEqual(20)
    expect(new Set(iconLiterals.map((s) => s.name)).size).toBeGreaterThanOrEqual(10)
  })

  it('every static <TorIcon name="…"> resolves', () => {
    expect(bad(staticNames), bad(staticNames).join('\n')).toEqual([])
  })

  it('every ternary-result literal in <TorIcon :name="…"> resolves', () => {
    expect(bad(expressionNames), bad(expressionNames).join('\n')).toEqual([])
  })

  it("every icon: '…' literal resolves (ECharts legend shapes exempt)", () => {
    expect(bad(iconLiterals), bad(iconLiterals).join('\n')).toEqual([])
  })
})
