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
import { allureIcons } from '@allurereport/web-components/core'
import TorIcon from '@/components/TorIcon.vue'

// the registry's two halves are not exported; the component is the
// contract — but the SOURCE is the law, so the spec reads it to keep
// the split honest (a name moving sides without a comment update
// should fail here, not in a review)
const source = await import('node:fs').then((fs) =>
  fs.readFileSync('src/components/TorIcon.vue', 'utf8'),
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

describe('TorIcon registry — allureIcons first, Lucide fallback', () => {
  it('the registry has entries on both sides of the split', () => {
    expect(allureEntries.length).toBeGreaterThanOrEqual(35)
    expect(lucideNames.length).toBeGreaterThanOrEqual(25)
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
