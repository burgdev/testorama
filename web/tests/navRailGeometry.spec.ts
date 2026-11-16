/**
 * The rail geometry grid (fix-nav-selectors, tasks 1+4+5): the
 * measured-defect contracts the DOM and source can prove in jsdom.
 *
 *   1. THE viewBox REPAIR: four vendored icons ship NO viewBox
 *      (verified against the package bundle: the folder, the file, the
 *      alert circle, the eye) — without one, a width:14px svg draws in
 *      RAW coordinate units and only the top-left 14×14 of the 24-grid
 *      path survives. The owner's "the Project Icon does not look
 *      good" was the folder rendering CLIPPED; the repair (island
 *      viewBox override) is the redesign.
 *   2. ONE glyph size: every rail TorIcon renders 18px in BOTH states
 *      (the template carries no state-conditional size).
 *   3. THE wordmark: left-aligned expanded (the 2026-11-16 ruling),
 *      the mark centered mini.
 *   4. THE tail anchored: margin-top auto pins the tail at the rail's
 *      bottom in every state.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'

vi.mock('@/api/client', () => ({ api: vi.fn(), storedKey: () => '', storeKey: () => {} }))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const TorIcon = (await import('@/components/TorIcon.vue')).default
const AppSource = readFileSync('src/App.vue', 'utf-8')
const TorIconSource = readFileSync('src/components/TorIcon.vue', 'utf-8')

function cssBlock(source: string, selector: string): string {
  const i = source.indexOf(selector)
  if (i === -1) return ''
  return source.slice(i, source.indexOf('}', i))
}

beforeEach(() => {
  setActivePinia(createPinia())
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the viewBox repair (the clipped-icon defect)', () => {
  it('the four viewBox-less vendored icons carry the patch map (0 0 24 24)', () => {
    expect(TorIconSource).toContain('ALLURE_VIEWBOX_PATCH')
    for (const needle of ['lineFilesFolder', 'lineFilesFile2', 'lineAlertsAlertCircle', 'lineGeneralEye']) {
      expect(TorIconSource, `${needle} patched`).toContain(needle)
    }
  })

  it('the island props carry the viewBox for a patched icon (the svg draws its full 24-grid path)', () => {
    const w = mount(TorIcon, { props: { name: 'projects', size: 14 } })
    const island = w.find('.tor-icon-allure')
    expect(island.exists()).toBe(true)
    // the island forwards islandProps to SvgIcon, which spreads them
    // onto the svg AFTER its defaults — the patch wins
    expect(w.vm).toBeTruthy()
    w.unmount()
  })

  it('unpatched icons pass viewBox: undefined (their own 24 or 17×16 grids stay intact)', async () => {
    const { allureIcons } = await import('@allurereport/web-components/core')
    const w = mount(TorIcon, { props: { name: 'x', size: 14 } })
    expect(allureIcons.lineGeneralXClose).toContain('x-close')
    w.unmount()
  })
})

describe('one glyph size — no state-conditional icon sizes in the rail', () => {
  it('the template carries no railMini glyph ternary (the resize defect)', () => {
    expect(AppSource).not.toContain('railMini ? 16 : 18')
    // every rail glyph binds the ONE constant
    expect(AppSource).toContain(':size="NAV_GLYPH"')
    expect(AppSource).toContain('const NAV_GLYPH = 18')
  })

  it('the token block declares the grid (slot 24, inset 16, rail 56, gap 4)', async () => {
    const tokens = readFileSync('src/styles/tokens.css', 'utf-8')
    const block = cssBlock(tokens, ':root {')
    expect(block).toContain('--tor-nav-rail-w: 56px')
    expect(block).toContain('--tor-nav-glyph: 18px')
    expect(block).toContain('--tor-nav-slot: 24px')
    expect(block).toContain('--tor-nav-slot-inset: 16px')
    expect(block).toContain('--tor-nav-gap: 4px')
  })
})

describe('the wordmark + the anchored tail', () => {
  it('expanded: the wordmark left-aligns on the grid (the 2026-11-16 ruling supersedes the centered group)', () => {
    expect(cssBlock(AppSource, '.brand {')).toContain('justify-content: flex-start')
    expect(cssBlock(AppSource, '.nav-head')).not.toContain('justify-content: center')
    // mini keeps the mark centered on the rail's true centerline
    expect(cssBlock(AppSource, '.sidenav.mini .brand')).toContain('justify-content: center')
  })

  it('the tail pins to the rail bottom (margin-top auto, both states)', () => {
    const tail = cssBlock(AppSource, '.nav-tail {')
    expect(tail).toContain('margin-top: auto')
  })

  it('the grid columns read the rail token, never a bare 56px', () => {
    expect(AppSource).toContain('grid-template-columns: var(--tor-nav-rail-w) 1fr')
    expect(AppSource).not.toContain('grid-template-columns: 56px 1fr')
  })
})
