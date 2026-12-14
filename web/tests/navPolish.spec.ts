/**
 * The nav polish grid (fix-nav-polish): the contracts the live captures
 * proved, expressed where jsdom can prove them.
 *
 *   1. THE VIEWBOX REPAIR (the owner's "icons are cutoff"): the island
 *      props must OMIT the viewBox key for unpatched icons — an explicit
 *      undefined overwrote SvgIcon's own default through the props
 *      spread, preact dropped the attribute, and the icon drew clipped
 *      to raw coordinate units (settings, charts, theme icons, the
 *      filter and space chevrons). Verified at the VNODE level too:
 *      calling the vendored SvgIcon with and without our key.
 *   2. THE PATCH GRIDS: the four patched icons are the only vendored
 *      ones without a native viewBox, and each patch matches its icon's
 *      true path grid (alert-circle and eye are 16-grid — the 24 patch
 *      rendered them at 67% size).
 *   3. THE ONE-LINE LAW: no center-justify overrides in the mini rail —
 *      the slot column [16..40] is built by the same paddings in both
 *      states, so nothing moves when the class flips or the column
 *      animates (the measured defect: logo cx16, mark cx22.5, rows
 *      cx27.5 — three lines).
 *   4. THE MONOGRAM TILE: the letter renders as a designed mark (the
 *      identity grammar), never a bare character.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'

vi.mock('@/api/client', () => ({ api: vi.fn(), storedKey: () => '', storeKey: () => {} }))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const TorIcon = (await import('@/components/ui/TorIcon.vue')).default
const SpaceGlyph = (await import('@/components/nav/SpaceGlyph.vue')).default
const { PreactIsland } = await import('@/lib/preactIsland')
const { SvgIcon, allureIcons } = await import('@allurereport/web-components/core')

const AppSource = readFileSync('src/App.vue', 'utf-8')
const TorIconSource = readFileSync('src/components/ui/TorIcon.vue', 'utf-8')
const NavInfoSource = readFileSync('src/components/nav/NavInfoItem.vue', 'utf-8')

beforeEach(() => {
  setActivePinia(createPinia())
})

/** the island props TorIcon forwards to the vendored SvgIcon (the rail's
 *  rung: 20 — the icon ladder's `l`, fix-icon-consistency 2.6; `size` is
 *  typed to the ladder, so an 18 no longer compiles — the parameter
 *  spells the union here rather than importing it: a .ts file reads a
 *  .vue module through the generic *.vue shim) */
function islandPropsOf(name: string, size: 12 | 14 | 16 | 20 | 24 = 20): Record<string, unknown> {
  const w = mount(TorIcon, { props: { name, size } })
  const island = w.findComponent(PreactIsland)
  expect(island.exists()).toBe(true)
  const props = island.props('islandProps') as Record<string, unknown>
  w.unmount()
  return props
}

describe('the viewBox repair (the cut-off defect)', () => {
  it('an UNPATCHED icon omits the viewBox key entirely (undefined killed the vendored default)', () => {
    const props = islandPropsOf('settings')
    expect('viewBox' in props).toBe(false)
  })

  it('a PATCHED icon carries its patch (the key rides only when it exists)', () => {
    const props = islandPropsOf('projects')
    expect(props.viewBox).toBe('0 0 24 24')
  })

  it('the vendored SvgIcon keeps its own viewBox when we omit the key (the spread no longer overwrites it)', () => {
    // SvgIcon returns a LAZY vnode: its type is the icon component, which
    // spreads our props over the svg's own defaults — the merge point of
    // the bug. No viewBox from us → the vendored default survives.
    const lazy = SvgIcon({ id: allureIcons.lineGeneralSettings1, 'aria-hidden': 'true' }) as unknown as {
      type: (p: Record<string, unknown>) => { props: { viewBox?: string } }
    }
    const svg = lazy.type({})
    expect(svg.props.viewBox).toBe('0 0 24 24')
    // and the mechanism of the old defect, pinned so it cannot return:
    // an explicit undefined OVERWRITES the default (preact then drops it)
    const killed = lazy.type({ viewBox: undefined })
    expect(killed.props.viewBox).toBeUndefined()
  })

  it('our patch wins over the vendored default (SvgIcon spreads our props after its own)', () => {
    const lazy = SvgIcon({ id: allureIcons.lineFilesFolder, viewBox: '0 0 24 24' }) as unknown as {
      type: (p: Record<string, unknown>) => { props: { viewBox?: string } }
    }
    expect(lazy.type({ viewBox: '0 0 24 24' }).props.viewBox).toBe('0 0 24 24')
  })
})

describe('the patch map carries the true grids', () => {
  it('the four patched icons are the only vendored viewBox-less entries we consume', () => {
    for (const key of ['lineFilesFolder', 'lineFilesFile2', 'lineAlertsAlertCircle', 'lineGeneralEye']) {
      expect(TorIconSource, `${key} patched`).toContain(`allureIcons.${key}]:`)
    }
    // the vendored truth: SvgIcon WITHOUT our patch renders them with no viewBox
    for (const key of ['lineFilesFolder', 'lineFilesFile2', 'lineAlertsAlertCircle', 'lineGeneralEye']) {
      const lazy = SvgIcon({ id: allureIcons[key as keyof typeof allureIcons] }) as unknown as {
        type: (p: Record<string, unknown>) => { props: { viewBox?: string } }
      }
      expect(lazy.type({}).props.viewBox, `${key} needs the patch`).toBeUndefined()
    }
  })

  it('alert-circle and eye read the 16 grid (the 24 patch rendered them at 67% size)', () => {
    expect(TorIconSource).toContain(`[allureIcons.lineAlertsAlertCircle]: '0 0 16 16'`)
    expect(TorIconSource).toContain(`[allureIcons.lineGeneralEye]: '0 0 16 16'`)
    expect(TorIconSource).toContain(`[allureIcons.lineFilesFolder]: '0 0 24 24'`)
    expect(TorIconSource).toContain(`[allureIcons.lineFilesFile2]: '0 0 24 24'`)
  })
})

describe('the one-line law (the jumping, not-centered mini rail)', () => {
  it('no mini or narrow rule center-justifies a row, the brand, the selector or the info item', () => {
    // the center overrides this lane removed (the button's own inner
    // centering stays — it centers the mark inside the 32px target)
    for (const gone of [
      '.sidenav.mini .nav-item {',
      '.sidenav.mini .brand {',
      '.sidenav.mini .space-select {',
      '.sidenav.mini .nav-info {',
    ]) {
      expect(AppSource, `${gone} removed`).not.toContain(gone)
    }
    const narrowStart = AppSource.indexOf('@media (max-width: 1023px)')
    const narrow = AppSource.slice(narrowStart, AppSource.indexOf('@media (max-width: 640px)'))
    for (const gone of ['.nav-item {', '.brand {', '.space-select {', '.nav-info {']) {
      const block = narrow.slice(narrow.indexOf(gone))
      expect(block.slice(0, block.indexOf('}') + 1), `narrow ${gone} stays anchored`).not.toContain('justify-content: center')
    }
  })

  it('the sidenav padding never narrows for mini (the anchor paddings are state-constant)', () => {
    expect(AppSource).not.toContain('padding: var(--tor-space-3) var(--tor-space-1)')
  })

  it('the 32px targets anchor on the centerline (space button +2 inside the selector, info button +4)', () => {
    const btn = AppSource.slice(AppSource.indexOf('.space-mini-btn {'), AppSource.indexOf('}', AppSource.indexOf('.space-mini-btn {')))
    expect(btn).toContain('margin-inline-start: 2px')
    const info = NavInfoSource.slice(NavInfoSource.indexOf('.nav-info-btn {'))
    expect(info).toContain('margin-inline-start: 4px')
  })

  it('the mini chevron is GONE (owner round 3 superseded the wrapper fix)', () => {
    // fix-nav-polish moved the chevron to a positioned wrapper (a flow
    // child had dragged the mark off the centerline); fix-nav-round3
    // (owner: "Space dropdown arrow in mini view has a black border and
    // is barely visible. Not sure if arrow is needed") removes it
    // entirely — the tile IS the switcher's affordance, and the 2px
    // canvas lift-off ring read as a black border on the dark rail.
    // The wrapper (and the flow-child defect it fixed) went with it.
    expect(AppSource).not.toContain('<span class="space-mini-chev">')
    expect(AppSource).not.toContain('.space-mini-chev {')
    expect(AppSource).not.toContain('<TorIcon\n                class="space-mini-chev"')
  })
})

describe('the monogram tile (the letter\'s own style)', () => {
  it('renders the letter mark (the tile, its text, its fallback chain)', () => {
    const w = mount(SpaceGlyph, { props: { label: 'Testing' } })
    const letter = w.find('.space-letter')
    expect(letter.exists()).toBe(true)
    expect(letter.text()).toBe('T')
    w.unmount()
    const empty = mount(SpaceGlyph, { props: { label: '' } })
    expect(empty.find('.space-letter').text()).toBe('?')
    empty.unmount()
  })

  it('the tile reads the identity grammar (source contracts — jsdom does not load SFC styles)', () => {
    const src = readFileSync('src/components/nav/SpaceGlyph.vue', 'utf-8')
    const letter = src.slice(src.indexOf('.space-letter {'))
    expect(letter).toContain('background: var(--color-intent-primary-bg)')
    expect(letter).toContain('color: var(--color-intent-primary-on-bg)')
    expect(letter).toContain('border-radius: var(--tor-radius-control)')
    expect(letter).toContain('font-weight: 600')
    // fix-nav-round3 (owner: "Larger letter"): text-sm fills the 24px
    // tile — the 13px cap read pin-head size at the mini scale
    expect(letter).toContain('font-size: var(--tor-text-sm)')
    expect(letter).toContain('transform: translateY(0.5px)')
    expect(letter).not.toContain('color: inherit')
  })

  it('the uploaded icon keeps its neutral floor (the operator mark is not brand-stamped)', () => {
    const w = mount(SpaceGlyph, { props: { label: 'T', iconUrl: '/api/v1/spaces/x/icon' } })
    expect(w.find('img').exists()).toBe(true)
    expect(w.find('.space-letter').exists()).toBe(false)
    w.unmount()
  })
})
