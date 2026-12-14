/**
 * TorGroupLevels (improve-dashboards design 1; the design-system delta
 * "Grouping levels are one primitive") and its level grammar
 * (lib/groupDims): pins 7 and 15 of design 8 and the delta's scenarios —
 * adding a second level, a repeated dimension moving, the fourth level
 * not offered (the `+` is the gallery's door), the keyboard reorder,
 * clearing in one click, the chip's two sibling buttons, and the starred
 * quick chips from 1024 up; and (fix-dashboards-band-row, ruling A2) the
 * add picker's "No grouping" row clearing every level (P4) and its rows
 * reading the active grouping (P6).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { appendLevel, moveLevel, parseLevels, removeLevel, serializeLevels } from '@/lib/groupDims'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const TorGroupLevels = (await import('@/components/filter/TorGroupLevels.vue')).default
const q = <T extends HTMLElement>(sel: string): T => document.querySelector<T>(sel)!

type Match = { matches: boolean; media: string; onchange: null; addListener: () => void; removeListener: () => void; addEventListener: () => void; removeEventListener: () => void; dispatchEvent: () => boolean }
const viewport = (tier: 'wide' | 'narrow' | 'compact'): Match => ({
  matches:
    tier === 'compact' ? true : tier === 'narrow'
      ? /min-width:\s*641px/.test('') || false
      : false,
  media: '',
  onchange: null,
  addListener: () => {},
  removeListener: () => {},
  addEventListener: () => {},
  removeEventListener: () => {},
  dispatchEvent: () => false,
})

/** matchMedia stub for the three tiers (useViewport's two queries) */
function atTier(tier: 'wide' | 'narrow' | 'compact') {
  window.matchMedia = ((query: string): Match => ({
    ...viewport(tier),
    matches:
      tier === 'compact' ? /max-width:\s*640px/.test(query) : tier === 'narrow' ? /min-width:\s*641px/.test(query) : false,
    media: query,
  })) as unknown as typeof window.matchMedia
}

async function mountLevels(modelValue: string, props: Record<string, unknown> = {}) {
  const wrapper = mount(TorGroupLevels, {
    attachTo: document.body,
    props: { modelValue, project: 'demo', context: 'testruns', testid: 'gl', ...props },
  })
  await flushPromises()
  return wrapper
}

const emitted = (w: { emitted: (e: string) => unknown[][] | undefined }) => w.emitted('update:modelValue')?.at(-1)?.[0]
const chips = (w: { findAll: (s: string) => { text: () => string }[] }) => w.findAll('.tgl-pick').map((b) => b.text())

const preset = (id: string, name: string, position: number, groupBy: string) => ({
  id, projectId: 'demo', name, context: 'testruns', groupBy, scope: 'personal', favorite: true, position, createdAt: 1, updatedAt: 1,
})

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
  apiMock.mockReset()
  apiMock.mockImplementation(async () => ({ data: [] }))
  atTier('wide')
})
afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
  localStorage.clear()
})

describe('pin 7 — the level grammar (lib/groupDims)', () => {
  it('a,b,c round-trips; blanks and whitespace normalize away', () => {
    expect(serializeLevels(parseLevels('a,b,c'))).toBe('a,b,c')
    expect(parseLevels(' verdict , env.os ,')).toEqual(['verdict', 'env.os'])
    expect(parseLevels('')).toEqual([])
    expect(serializeLevels([])).toBe('')
  })

  it('a fourth level is refused; a repeated dimension MOVES', () => {
    expect(appendLevel(['verdict'], 'lifecycle')).toEqual(['verdict', 'lifecycle'])
    expect(appendLevel(['a', 'b', 'c'], 'd')).toEqual(['a', 'b', 'c']) // the server refuses a fourth key
    // a dimension appears once: picking one already in the list moves it
    // to the new position (the pointer's reorder)
    expect(appendLevel(['verdict', 'env.os'], 'verdict')).toEqual(['env.os', 'verdict'])
    expect(appendLevel(['verdict', 'env.os', 'lifecycle'], 'env.os')).toEqual(['verdict', 'lifecycle', 'env.os'])
  })

  it('moveLevel and removeLevel are the keyboard and the x', () => {
    expect(moveLevel(['verdict', 'env.os'], 1, 0)).toEqual(['env.os', 'verdict'])
    expect(moveLevel(['a', 'b', 'c'], 0, 2)).toEqual(['b', 'c', 'a'])
    expect(moveLevel(['a', 'b'], 1, 1)).toEqual(['a', 'b'])
    expect(moveLevel(['a', 'b'], 1, 2)).toEqual(['a', 'b'])
    expect(removeLevel(['a', 'b'], 0)).toEqual(['b'])
  })
})

describe('the level chips (the delta’s scenarios)', () => {
  it('ADDING A SECOND LEVEL: the chips read Verdict › Lifecycle, the control emits the URL grammar', async () => {
    const w = await mountLevels('verdict')
    expect(chips(w)).toEqual(['Verdict'])
    expect(w.find('[aria-hidden="true"].tgl-sep').exists()).toBe(false)
    // the + picker appends
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-add-field-lifecycle"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('verdict,lifecycle')
    // the host writes the URL; the chips follow
    await w.setProps({ modelValue: 'verdict,lifecycle' })
    expect(chips(w)).toEqual(['Verdict', 'Lifecycle'])
    const sep = w.find('.tgl-sep')
    expect(sep.attributes('aria-hidden')).toBe('true')
    expect(sep.text()).toBe('›')
    w.unmount()
  })

  it('A REPEATED DIMENSION MOVES: adding verdict while it is level 1 moves it to the end, once', async () => {
    const w = await mountLevels('verdict,env.os')
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-add-field-verdict"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('env.os,verdict')
    w.unmount()
  })

  it('a chip’s picker REPLACES its level (dimensions only: no gallery, no star) and removes it on "No grouping"', async () => {
    const w = await mountLevels('verdict,lifecycle')
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    expect(q('[data-testid="gl-0-popover"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="gl-0-gallery"]')).toBeNull()
    expect(document.querySelector('[data-testid="gl-0-star"]')).toBeNull()
    // a dimension already at another level leaves it there: swapping
    // level 1 to lifecycle leaves two levels, never a duplicate
    q('[data-testid="gl-0-field-lifecycle"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('lifecycle,verdict')
    // "No grouping" removes the level (the popover's 120ms exit fade
    // runs out first, so the panel is gone before the document resets; a
    // re-click during the fade would RETAKE it since fix-popover-engine-
    // retake (item 2), so the fade is waited out here, never raced)
    await new Promise((r) => setTimeout(r, 200))
    document.body.innerHTML = ''
    await w.setProps({ modelValue: 'verdict,lifecycle' })
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-0-field-"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('lifecycle')
    w.unmount()
  })

  it('THE FOURTH LEVEL IS NOT OFFERED: the + reads "Grouping gallery", opens the gallery and the star with no dimension row, and the star saves all three', async () => {
    apiMock.mockImplementation(async () => ({ data: [] }))
    const w = await mountLevels('verdict,lifecycle,external_ref')
    const add = w.find('[data-testid="gl-add"]')
    expect(add.attributes('aria-label')).toBe('Grouping gallery')
    expect(add.text()).toContain('Grouping gallery')
    await add.trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="gl-add-at-max"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="gl-add-field-verdict"]')).toBeNull()
    expect(document.querySelector('[data-testid="gl-add-search"]')).toBeNull()
    // the three-level list can be starred
    q('[data-testid="gl-add-star"]').click()
    await flushPromises()
    const name = q<HTMLInputElement>('[data-testid="gl-add-star-name"]')
    name.value = 'three levels'
    name.dispatchEvent(new Event('input'))
    await flushPromises()
    q('[data-testid="gl-add-star-save"]').click()
    await flushPromises()
    const save = apiMock.mock.calls.find((c) => String(c[0]).includes('/grouping-presets') && (c[1] as { method?: string })?.method === 'POST')
    expect((save![1] as { body: { groupBy: string } }).body.groupBy).toBe('verdict,lifecycle,external_ref')
    w.unmount()
  })

  it('THE LEVELS REORDER BY KEYBOARD: Alt+Left on the second chip moves it first; focus follows the moved chip', async () => {
    const w = await mountLevels('verdict,lifecycle')
    const second = w.find('[data-testid="gl-1"]')
    const secondEl = second.element as HTMLElement
    secondEl.focus()
    await second.trigger('keydown', { key: 'ArrowLeft', altKey: true })
    expect(emitted(w)).toBe('lifecycle,verdict')
    await w.setProps({ modelValue: 'lifecycle,verdict' })
    await flushPromises() // the focus hop lands one tick after the order
    // focus follows the MOVED level once the order lands (lifecycle is now level 1)
    expect((document.activeElement as HTMLElement).dataset.level).toBe('lifecycle')
    // Alt+Right moves it back; Alt+Left on the first chip changes nothing
    await w.find('[data-testid="gl-0"]').trigger('keydown', { key: 'ArrowRight', altKey: true })
    expect(emitted(w)).toBe('verdict,lifecycle')
    await w.setProps({ modelValue: 'verdict,lifecycle' })
    await w.find('[data-testid="gl-0"]').trigger('keydown', { key: 'ArrowLeft', altKey: true })
    expect(w.emitted('update:modelValue')?.slice(-1)[0]).toEqual(['verdict,lifecycle']) // the last emission is still the Alt+Right one: an edge move emits nothing
    w.unmount()
  })

  it('CLEARING IN ONE CLICK: the only level’s x empties the grammar; zero levels read "Group by: None" with no x (the anatomy’s copy law)', async () => {
    const w = await mountLevels('verdict')
    const x = w.find('[data-testid="gl-remove-0"]')
    expect(x.attributes('aria-label')).toBe('Remove level Verdict')
    await x.trigger('click')
    expect(emitted(w)).toBe('')
    await w.setProps({ modelValue: '' })
    // visible and accessible: the anatomy's copy law ("Group by: None")
    expect(w.text()).toContain('Group by:')
    expect(w.find('[data-testid="group-levels-none"]').text()).toBe('None')
    expect(w.text()).not.toContain('nothing')
    expect(w.find('[data-testid="gl"]').attributes('aria-label')).toBe('Group by: None')
    expect(w.find('[data-testid="gl-remove-0"]').exists()).toBe(false)
    // the compact tier drops the "None" chip; the name keeps the law
    await w.setProps({ compact: true })
    expect(w.find('[data-testid="group-levels-none"]').exists()).toBe(false)
    expect(w.find('[data-testid="gl"]').attributes('aria-label')).toBe('Group by: None')
    w.unmount()
  })

  it('THE ANATOMY’S COPY LAW (design-system "The UI copy of the anatomy"): the picker’s trigger reads "Group by: None", its accessible name too; set, it names the dimension', async () => {
    const { default: TorGroupByPicker } = await import('@/components/filter/TorGroupByPicker.vue')
    const picker = mount(TorGroupByPicker, { attachTo: document.body, props: { project: 'demo', context: 'testruns', modelValue: '', testid: 'gp' } })
    await flushPromises()
    const trigger = picker.find('[data-testid="gp"]')
    expect(trigger.text()).toBe('Group by:None')
    expect(trigger.attributes('aria-label')).toBe('Group by: None')
    await picker.setProps({ modelValue: 'verdict' })
    expect(trigger.attributes('aria-label')).toBe('Group by: Verdict')
    // the compact tier drops the filler; the name keeps the law
    await picker.setProps({ modelValue: '', compact: true })
    expect(trigger.text()).toBe('Group by:')
    expect(trigger.attributes('aria-label')).toBe('Group by: None')
    picker.unmount()
    // the level control: set, its name walks the levels
    const w = await mountLevels('verdict,external_ref')
    expect(w.find('[data-testid="gl"]').attributes('aria-label')).toBe('Group by: Verdict › Run ref')
    w.unmount()
  })

  it('a chip holds TWO SIBLING buttons, never a nested one; the + is always rendered; all three wear .tor-hit (opus’s G4, the 44px coarse floor)', async () => {
    const w = await mountLevels('verdict')
    const chip = w.find('[data-testid="gl-chip-0"]').element
    expect(chip.querySelectorAll(':scope > button')).toHaveLength(2)
    expect(chip.querySelector('button button')).toBeNull()
    expect(w.find('[data-testid="gl-add"]').exists()).toBe(true)
    expect(w.find('[data-testid="gl-0"]').classes()).toContain('tor-hit')
    expect(w.find('[data-testid="gl-remove-0"]').classes()).toContain('tor-hit')
    expect(w.find('[data-testid="gl-add"]').classes()).toContain('tor-hit')
    w.unmount()
  })
})

describe('the code review’s round 1 (F10, F11, F16)', () => {
  it('F10 — the chip does not clip the shared .tor-hit floor: no overflow on the chip, the corners and the text clip on its buttons', () => {
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'filter', 'TorGroupLevels.vue'), 'utf8')
    // (a plain string, never a template literal: `\s` and `\{` lose their backslashes there)
    const rule = (sel: string): string => new RegExp('\\n' + sel.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\s*\\{([^}]*)\\}').exec(src)?.[1] ?? ''
    expect(rule('.tgl-chip')).not.toContain('overflow')
    // nor on the pick itself (it would clip its own ::before): the ellipsis
    // lives on the pick's label
    expect(rule('.tgl-pick')).not.toContain('overflow')
    expect(rule('.tgl-pick-text')).toContain('overflow: hidden')
    expect(rule('.tgl-pick')).toMatch(/border-radius:[^;]*0 0 /) // the left corners
    expect(rule('.tgl-x')).toMatch(/border-radius: 0 /) // the right corners
  })

  it('F11 — a repeated level in the URL renders ONE chip (its first occurrence)', async () => {
    expect(parseLevels('verdict,verdict,env.os,')).toEqual(['verdict', 'env.os'])
    const w = await mountLevels('verdict,verdict')
    expect(chips(w)).toEqual(['Verdict'])
    w.unmount()
  })

  it('F16 — a chip re-picking a used dimension MOVES it to the picked slot at three levels ([a, b, c], the third picks a → [b, c, a]); at two, the swap the pin always knew', async () => {
    const w = await mountLevels('verdict,lifecycle,external_ref')
    await w.find('[data-testid="gl-2"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-2-field-verdict"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('lifecycle,external_ref,verdict')
    await new Promise((r) => setTimeout(r, 200))
    document.body.innerHTML = ''
    await w.setProps({ modelValue: 'verdict,lifecycle,external_ref' })
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-0-field-external_ref"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('external_ref,verdict,lifecycle')
    w.unmount()
  })
})

describe('the re-check’s round 2 (N1, N4)', () => {
  /** a registry field for the FRESH pick at three levels: the three
   *  built-ins are all used there, so the fourth dimension comes from the
   *  property registry (a cache miss by its own project name) */
  const registry = () =>
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).endsWith('/property-keys')) {
        return { data: [{ key: 'os', type: 'text', status: 'confirmed', valuesSeen: 1, valuesMatching: 1, distinctValues: 2, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: 'test' }] }
      }
      return { data: [] }
    })

  // N1: the F16 rewrite made every FRESH pick an insert (one level became
  // two, two became three, and at three one pick rendered four chips over a
  // list the server refuses). A chip's pick REPLACES its slot, whatever the
  // count; the mutant (the else branch dropped: the insert) reds all three
  it('N1 — a chip’s pick of a dimension NOT yet in the list REPLACES its slot: one level stays one', async () => {
    const w = await mountLevels('verdict')
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-0-field-external_ref"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('external_ref')
    w.unmount()
  })

  it('N1 — two levels stay two: the slot is replaced, its neighbour untouched', async () => {
    const w = await mountLevels('verdict,lifecycle')
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-0-field-external_ref"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('external_ref,lifecycle')
    w.unmount()
  })

  it('N1 — three levels stay three: the fourth chip never renders and the add button stays the gallery’s door (a registry field is the fresh pick)', async () => {
    registry()
    const w = await mountLevels('verdict,lifecycle,external_ref', { project: 'demo-fresh' })
    await w.find('[data-testid="gl-1"]').trigger('click')
    await flushPromises()
    // the chip's picker lists every dimension (no exclusion): the registry's
    // Env group behind its nav row
    q<HTMLElement>('[data-testid="gl-1-nav-env"]').click()
    await flushPromises()
    q('[data-testid="gl-1-field-os"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('verdict,os,external_ref')
    // the host writes the URL; three chips follow, never four
    await w.setProps({ modelValue: 'verdict,os,external_ref' })
    expect(chips(w)).toEqual(['Verdict', 'os', 'Run ref'])
    expect(w.find('[data-testid="gl-add"]').attributes('aria-label')).toBe('Grouping gallery')
    w.unmount()
  })

  // N4: at 390 the `›` dangled at the end of the wrapped line ("PLATFORM × ›
  // env.os × ›" then "run ref ×"). A separator and its chip are ONE flex item
  // now, and a flex item never splits across the wrapped rows
  it('N4 — a separator and its chip are ONE flex item: a wrapped row never ends in a dangling ›', async () => {
    atTier('compact')
    const w = await mountLevels('verdict,lifecycle,external_ref', { compact: true })
    const seps = w.findAll('.tgl-sep')
    expect(seps.map((s) => s.text())).toEqual(['›', '›'])
    for (const sep of seps) {
      const level = sep.element.parentElement!
      expect(level.classList.contains('tgl-level')).toBe(true)
      // the wrapper holds exactly its separator and its chip, in that order
      expect([...level.children].map((c) => c.className)).toEqual(['tgl-sep', 'tgl-chip'])
      expect(level.querySelector('[data-level]')).toBeTruthy()
    }
    // the first level wears no separator; the row is three items plus the add button
    const items = w.findAll('.tgl-level')
    expect(items).toHaveLength(3)
    expect(items[0]!.find('.tgl-sep').exists()).toBe(false)
    // the wrapper is an unshrinking, UNCLIPPED flex item (the chip's .tor-hit
    // floor reaches past its box: no overflow here, the F10 law)
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'filter', 'TorGroupLevels.vue'), 'utf8')
    const rule = (sel: string): string => new RegExp('\\n' + sel.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\s*\\{([^}]*)\\}').exec(src)?.[1] ?? ''
    expect(rule('.tgl-level')).toMatch(/display:\s*inline-flex/)
    expect(rule('.tgl-level')).toMatch(/flex:\s*none/)
    expect(rule('.tgl-level')).not.toContain('overflow')
    w.unmount()
  })
})

describe('the UI review’s round 1 (F6): the chips stay readable at the compact tier', () => {
  it('compact: the add button drops its word (the accessible name keeps it); the chips never shrink; the row may wrap', async () => {
    atTier('compact')
    const w = await mountLevels('verdict,external_ref', { compact: true })
    const add = w.find('[data-testid="gl-add"]')
    expect(add.attributes('aria-label')).toBe('Add a grouping level')
    expect(add.find('.tgl-addword').exists()).toBe(false)
    expect(chips(w)).toEqual(['Verdict', 'Run ref'])
    w.unmount()
    // three levels: the door is the gallery's, its word dropped the same
    const three = await mountLevels('verdict,external_ref,build.name', { compact: true })
    expect(three.find('[data-testid="gl-add"]').attributes('aria-label')).toBe('Grouping gallery')
    expect(three.find('[data-testid="gl-add"] .tgl-addword').exists()).toBe(false)
    expect(chips(three)).toEqual(['Verdict', 'Run ref', 'build.name']) // no registries in this harness: the key reads raw
    three.unmount()
    const w2 = w
    // the builder's narrow settings column: three whole chips, the row wraps rather than crush
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'filter', 'TorGroupLevels.vue'), 'utf8')
    const rule = (sel: string): string => new RegExp('\\n' + sel.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\s*\\{([^}]*)\\}').exec(src)?.[1] ?? ''
    expect(rule('.tgl')).toContain('flex-wrap: wrap')
    expect(rule('.tgl-chip')).toMatch(/flex:\s*none/)
    void w2
    // wide: the word is back
    atTier('wide')
    const wide = await mountLevels('verdict', { compact: false })
    expect(wide.find('[data-testid="gl-add"] .tgl-addword').text()).toBe('Add a grouping level')
    wide.unmount()
  })
})

describe('pin 15 — quick chips: at most three starred groupings from 1024 up, none below', () => {
  const presets = () =>
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/grouping-presets')) {
        return {
          data: [
            preset('g1', 'zeta', 0, 'verdict,env.os'),
            preset('g2', 'alpha', 0, 'lifecycle'),
            preset('g3', 'mid', 1, 'verdict'),
            preset('g4', 'late', 2, 'external_ref'),
            { ...preset('g5', 'template', 0, 'verdict'), favorite: false },
          ],
        }
      }
      return { data: [] }
    })

  it('wide: three by position then name, the active one pressed, one click applies the whole list', async () => {
    presets()
    const w = await mountLevels('lifecycle')
    const quick = w.findAll('.tgl-quick')
    expect(quick.map((b) => b.text())).toEqual(['alpha', 'zeta', 'mid']) // by position, then name
    expect(quick.map((b) => b.attributes('aria-pressed'))).toEqual(['true', 'false', 'false'])
    await quick[1]!.trigger('click') // zeta: a two-level star
    expect(emitted(w)).toBe('verdict,env.os')
    w.unmount()
  })

  it('below 1024 (the narrow tier): none — the gallery inside the picker carries them', async () => {
    presets()
    atTier('narrow')
    const w = await mountLevels('verdict')
    expect(w.findAll('.tgl-quick')).toHaveLength(0)
    w.unmount()
  })

  it('quickChips off: none (the builder’s settings row)', async () => {
    presets()
    const w = await mountLevels('verdict', { quickChips: false })
    expect(w.findAll('.tgl-quick')).toHaveLength(0)
    w.unmount()
  })
})


describe('the add picker’s "No grouping" row (fix-dashboards-band-row, ruling A2)', () => {
  const openAdd = async (w: Awaited<ReturnType<typeof mountLevels>>) => {
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    return q<HTMLElement>('[data-testid="gl-add-field-"]')
  }

  // P4: the row emitted nothing (onAdd answered 'dimension' and 'gallery'
  // alone); it writes the EMPTY grammar now, and the host's write law does
  // the rest (a board drops or empties the key — the board tier, P5)
  it('P4 — from two levels the row emits the EMPTY grammar (every level cleared); the control then reads "Group by: None"', async () => {
    const w = await mountLevels('verdict,PLATFORM')
    const row = await openAdd(w)
    expect(row.querySelector('.tgp-name')?.textContent?.trim()).toBe('No grouping')
    expect(row.querySelector('.tgp-type')?.textContent?.trim()).toBe('One flat list, no groups')
    row.click()
    await flushPromises()
    expect(emitted(w)).toBe('')
    expect(w.emitted('update:modelValue')).toHaveLength(1)
    // the host writes the URL; the control follows: the anatomy's copy law
    await w.setProps({ modelValue: '' })
    expect(chips(w)).toEqual([])
    expect(w.find('[data-testid="group-levels-none"]').text()).toBe('None')
    expect(w.find('[data-testid="gl"]').attributes('aria-label')).toBe('Group by: None')
    w.unmount()
  })

  it('P4 — from ONE level the same: the row clears it', async () => {
    const w = await mountLevels('verdict')
    const row = await openAdd(w)
    row.click()
    await flushPromises()
    expect(emitted(w)).toBe('')
    w.unmount()
  })

  // P6: the add host pins the picker's model-value to '' and passes the
  // list, so `picked: !modelValue` read PICKED at every level (the tip) and
  // a gallery row compared against '' and never read picked
  it('P6 — the none row is picked at ZERO levels and not at one or two; at three it is not offered (the existing law), so never picked', async () => {
    const zero = await mountLevels('')
    expect((await openAdd(zero)).classList.contains('picked')).toBe(true)
    zero.unmount()
    for (const levels of ['verdict', 'verdict,PLATFORM']) {
      document.body.innerHTML = ''
      const w = await mountLevels(levels)
      const row = await openAdd(w)
      expect(row.classList.contains('picked'), `at "${levels}"`).toBe(false)
      w.unmount()
    }
    document.body.innerHTML = ''
    const three = await mountLevels('verdict,lifecycle,external_ref')
    await three.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="gl-add-at-max"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="gl-add-field-"]')).toBeNull()
    three.unmount()
  })

  it('P6 — a gallery row (a favorite, a recent entry) whose grouping IS the level list reads picked; one that differs does not', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/grouping-presets')) {
        return { data: [preset('g1', 'the pair', 0, 'verdict,PLATFORM'), preset('g2', 'verdict alone', 1, 'verdict')] }
      }
      return { data: [] }
    })
    const w = await mountLevels('verdict,PLATFORM')
    const row = await openAdd(w)
    // the none row: not picked
    expect(row.classList.contains('picked')).toBe(false)
    // Favorites: the one whose grouping equals the level list is picked; the other is not
    expect(q('[data-testid="gl-add-preset-g1"]').classList.contains('picked')).toBe(true)
    expect(q('[data-testid="gl-add-preset-g2"]').classList.contains('picked')).toBe(false)
    // Recent: the active grouping became an entry as it activated; it reads picked
    const recent = document.querySelector<HTMLElement>('[data-testid="gl-add-recent-0"]')
    expect(recent?.getAttribute('title')).toBe('verdict,PLATFORM')
    expect(recent?.classList.contains('picked')).toBe(true)
    // the built-in "by verdict" differs: not picked
    expect(q('[data-testid="gl-add-builtin-by-verdict"]').classList.contains('picked')).toBe(false)
    w.unmount()
  })

  it('P6 — a recent entry that differs from the level list does not read picked (the comparison is the whole list)', async () => {
    // an earlier grouping sits in Recent; the active one is another
    const first = await mountLevels('lifecycle')
    first.unmount()
    document.body.innerHTML = ''
    const w = await mountLevels('verdict,PLATFORM')
    await openAdd(w)
    const rows = [...document.querySelectorAll<HTMLElement>('[data-testid^="gl-add-recent-"]')]
    expect(rows.map((r) => r.getAttribute('title'))).toEqual(['verdict,PLATFORM', 'lifecycle'])
    expect(rows.map((r) => r.classList.contains('picked'))).toEqual([true, false])
    w.unmount()
  })

  it('P6 — a chip’s picker (replace mode, no list) never marks its "No grouping" row: a chip always holds a level', async () => {
    const w = await mountLevels('lifecycle,verdict')
    await w.find('[data-testid="gl-1"]').trigger('click')
    await flushPromises()
    expect(q('[data-testid="gl-1-field-"]').classList.contains('picked')).toBe(false)
    // its dimension row for the chip's own level is the picked one
    expect(q('[data-testid="gl-1-field-verdict"]').classList.contains('picked')).toBe(true)
    // and the row still REMOVES that level (the chip picker's own law)
    q('[data-testid="gl-1-field-"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('lifecycle')
    w.unmount()
  })

  it('P6 — a host of one dimension (the single picker, no list) is unchanged: "No grouping" reads picked at none, its dimension at set', async () => {
    const { default: TorGroupByPicker } = await import('@/components/filter/TorGroupByPicker.vue')
    const picker = mount(TorGroupByPicker, { attachTo: document.body, props: { project: 'demo', context: 'testruns', modelValue: '', testid: 'gp' } })
    await flushPromises()
    await picker.find('[data-testid="gp"]').trigger('click')
    await flushPromises()
    expect(q('[data-testid="gp-field-"]').classList.contains('picked')).toBe(true)
    picker.unmount()
    document.body.innerHTML = ''
    const set = mount(TorGroupByPicker, { attachTo: document.body, props: { project: 'demo', context: 'testruns', modelValue: 'verdict', testid: 'gp' } })
    await flushPromises()
    await set.find('[data-testid="gp"]').trigger('click')
    await flushPromises()
    expect(q('[data-testid="gp-field-"]').classList.contains('picked')).toBe(false)
    expect(q('[data-testid="gp-field-verdict"]').classList.contains('picked')).toBe(true)
    set.unmount()
  })
})

describe('a host vocabulary (unify-defects-runs-look design 5, Q2; the primitive half of pin P7)', () => {
  const DEFECT_GROUPS = [
    {
      key: 'defect-status',
      label: 'Defect',
      fields: [
        { key: 'status', name: 'Status', kind: 'enum' },
        { key: 'category', name: 'Category', kind: 'enum' },
        { key: 'case', name: 'Test case', kind: 'enum' },
      ],
    },
  ]
  // a project no earlier test loaded (KEEP THIS FRESH: the code review's
  // F4) — the registry loader caches by project, so a shared or seeded
  // project would make the no-read pin vacuous and the mutant survive
  const props = { groups: DEFECT_GROUPS, maxLevels: 3, quickChips: false, testid: 'gl', project: 'host-vocab-fresh' }

  it('chips read the host labels; no run registry is read, no preset fetched, no recent entry written', async () => {
    const w = await mountLevels('status,case', props)
    expect(chips(w)).toEqual(['Status', 'Test case'])
    expect(apiMock, 'a host vocabulary reads no run registry and fetches no grouping preset').not.toHaveBeenCalled()
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-add-field-category"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('status,case,category')
    expect(localStorage.length, 'no grouping_recent entry rides a host vocabulary').toBe(0)
    w.unmount()
  })

  it('the picker lists the dimensions and "No grouping" alone: no gallery (Favorites, Recent, Templates)', async () => {
    const w = await mountLevels('', props)
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="gl-add-gallery"]')).toBeNull()
    expect(document.querySelector('[data-testid="gl-add-field-status"]')).not.toBeNull()
    expect(document.querySelector('[data-testid="gl-add-field-case"]')).not.toBeNull()
    w.unmount()
  })

  it('at the ceiling the add button does not render (no gallery to open)', async () => {
    const w = await mountLevels('status,category,case', props)
    expect(w.find('[data-testid="gl-add"]').exists()).toBe(false)
    expect(chips(w)).toEqual(['Status', 'Category', 'Test case'])
    w.unmount()
    // a ceiling of two: the third level is refused by the host's own number
    const two = await mountLevels('status,category', { ...props, maxLevels: 2 })
    expect(two.find('[data-testid="gl-add"]').exists()).toBe(false)
    two.unmount()
  })

  it('compact keeps the None chip (the value stays visible in a narrow pane) and drops the add word alone', async () => {
    atTier('compact')
    const w = await mountLevels('', { ...props, compact: true })
    expect(w.find('[data-testid="group-levels-none"]').exists()).toBe(true)
    expect(w.find('[data-testid="gl-add"]').exists()).toBe(true)
    expect(w.find('[data-testid="gl-add"] .tgl-addword').exists()).toBe(false)
    w.unmount()
  })

  it('with `groups` absent the control is what it was: the run registry loads and the gallery is the door', async () => {
    const w = await mountLevels('verdict', { quickChips: false })
    expect(apiMock).toHaveBeenCalled()
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="gl-add-field-lifecycle"]')).not.toBeNull()
    w.unmount()
  })
})

// ══ unify-defects-runs-look, the UI pre-review's F2: the replace commit's focus ══

describe("the replace commit returns the focus to the re-picked chip (the UI pre-review's F2)", () => {
  it('after a two-arrow re-pick the RE-RENDERED chip\'s pick button holds the focus; after "No grouping" at the ceiling the add button does', async () => {
    // THE HOST WRITES BACK (the real hosts do: the registry at once, Cases
    // by route): without the write-back the trigger never dies and the pin
    // reads a live node. Ceiling ONE, Cases' own: the add button is
    // unmounted at the level and mounts at None
    const w = await mountLevels('status', { groups: [
      { key: 'testruns', label: 'Test run', fields: [
        { key: 'status', name: 'Status', kind: 'enum' },
        { key: 'category', name: 'Category', kind: 'enum' },
      ] },
    ], quickChips: false, testid: 'gl', maxLevels: 1 })
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    const search = document.querySelector('[data-testid="gl-0-search"]') as HTMLElement
    expect(document.activeElement, 'the picker opens to its search').toBe(search)
    // jsdom has no scrollIntoView (the house stub, defectsCompactSheet)
    Element.prototype.scrollIntoView = vi.fn()
    search.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    ;(document.querySelector('[data-testid="gl-0-field-category"]') as HTMLElement).click()
    await flushPromises()
    const replaced = emitted(w)
    expect(replaced, 'the replace commit emits the new grammar').toBe('category')
    await w.setProps({ modelValue: String(replaced) })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    const pick = document.querySelector('[data-testid="gl-0"]') as HTMLElement
    expect(pick.dataset.level, 'the chip RE-RENDERED (the old trigger is a dead node)').toBe('category')
    expect(document.activeElement, 'the focus returns to the re-rendered chip\'s pick button').toBe(pick)
    expect(document.querySelector('[data-testid="gl-add"]'), 'at the ceiling the add button is unmounted').toBeNull()
    // "No grouping": the level goes; the add button mounts at None and takes the focus
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="gl-0-field-"]') as HTMLElement).click()
    await flushPromises()
    const cleared = emitted(w)
    expect(cleared, '"No grouping" emits the empty grammar').toBe('')
    await w.setProps({ modelValue: '' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    const add = document.querySelector('[data-testid="gl-add"]') as HTMLElement | null
    expect(add, 'the add button mounted at None').not.toBeNull()
    expect(document.activeElement, 'the focus falls to the add button at None').toBe(add)
    w.unmount()
  })
})

// ══ fix-grouping-control-and-defect-head, N1 and F3: the focus re-homed, each return armed only on a change ══
// (asserted by testid and data-level, never chip text: improve-dashboards-2 re-cases the labels)

/** another control on the page: it holds the focus while the control does nothing (the law: no chip takes it from there) */
function sentinel(): HTMLElement {
  const s = document.createElement('button')
  s.type = 'button'
  s.dataset.testid = 'sentinel'
  document.body.appendChild(s)
  return s
}
const active = () => document.activeElement as HTMLElement | null
const activeIs = (testid: string) => active()?.dataset.testid === testid
/** the watcher's landing: one tick after the levels change */
const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
}

describe('N1 (fix-grouping-control-and-defect-head): a re-pick of the same level arms no focus return', () => {
  it('a re-pick of the chip\'s own level emits the grammar held and arms nothing: a sentinel keeps the focus across a levels change the control did not write (a Back navigation)', async () => {
    const w = await mountLevels('verdict,lifecycle')
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    // the chip's own level: a used dimension moved to its own slot
    q('[data-testid="gl-0-field-verdict"]').click()
    await flushPromises()
    expect(emitted(w), 'the grammar is emitted, held').toBe('verdict,lifecycle')
    await w.setProps({ modelValue: 'verdict,lifecycle' }) // the host writes the same back
    // the picker's own return lands first (the layer stack's 120ms exit,
    // then its opener clause): the sentinel takes the focus AFTER it
    await new Promise((r) => setTimeout(r, 200))
    const s = sentinel()
    s.focus()
    expect(active(), 'the sentinel holds the focus').toBe(s)
    // the host changes the grouping WITHOUT the control (a Back navigation):
    // the levels change, and no armed index is waiting to pull the focus
    await w.setProps({ modelValue: 'external_ref,lifecycle' })
    await settle()
    expect(active(), 'the focus stays on the other control: no chip and no add button took it').toBe(s)
    s.remove()
    w.unmount()
  })

  it('a re-pick that CHANGES the levels still returns the focus to the re-picked chip\'s pick button', async () => {
    const w = await mountLevels('verdict,lifecycle')
    await w.find('[data-testid="gl-0"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-0-field-external_ref"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('external_ref,lifecycle')
    await w.setProps({ modelValue: 'external_ref,lifecycle' })
    await settle()
    expect(activeIs('gl-0'), 'the re-picked chip\'s pick button takes the focus').toBe(true)
    expect(active()?.dataset.level).toBe('external_ref')
    w.unmount()
  })
})

describe('F3 (fix-grouping-control-and-defect-head): the remove button returns the focus (D3)', () => {
  it('the x on chip 0, at verdict › lifecycle: the focus lands on the chip now at level 1 (by data-level); at one level, on the add-level button; never on the body', async () => {
    const w = await mountLevels('verdict,lifecycle')
    const x = w.find('[data-testid="gl-remove-0"]')
    ;(x.element as HTMLElement).focus()
    await x.trigger('click')
    expect(emitted(w), 'the level leaves').toBe('lifecycle')
    await w.setProps({ modelValue: 'lifecycle' })
    await settle()
    const landed = active()
    expect(landed?.dataset.testid, 'the chip NOW AT the removed slot takes the focus').toBe('gl-0')
    expect(landed?.dataset.level, 'the chip that slid into the slot').toBe('lifecycle')
    expect(document.body, 'never the body').not.toBe(landed)
    w.unmount()
    document.body.innerHTML = ''
    // at ONE level the x leaves None: the add-level button is the home
    const one = await mountLevels('lifecycle')
    const x1 = one.find('[data-testid="gl-remove-0"]')
    ;(x1.element as HTMLElement).focus()
    await x1.trigger('click')
    expect(emitted(one)).toBe('')
    await one.setProps({ modelValue: '' })
    await settle()
    expect(activeIs('gl-add'), 'at None the add-level button takes the focus').toBe(true)
    expect(document.body, 'never the body at None').not.toBe(active())
    one.unmount()
  })
})

describe('F3 (fix-grouping-control-and-defect-head): an add at a host\'s ceiling returns the focus (D4)', () => {
  const groups = [
    { key: 'testruns', label: 'Test run', fields: [
      { key: 'status', name: 'Status', kind: 'enum' },
      { key: 'category', name: 'Category', kind: 'enum' },
    ] },
  ]

  it('a host vocabulary at its ceiling (groups, maxLevels 1): the add\'s pick lands the focus on the new chip\'s pick (gl-0), the add button being gone; never on the body', async () => {
    const w = await mountLevels('', { groups, quickChips: false, testid: 'gl', maxLevels: 1 })
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-add-field-category"]').click()
    await flushPromises()
    expect(emitted(w), 'the add emits the new grammar').toBe('category')
    await w.setProps({ modelValue: 'category' })
    await settle()
    expect(document.querySelector('[data-testid="gl-add"]'), 'at the ceiling the add button is unmounted').toBeNull()
    expect(activeIs('gl-0'), 'the NEW chip\'s pick button takes the focus').toBe(true)
    expect(active()?.dataset.level).toBe('category')
    expect(document.body, 'never the body').not.toBe(active())
    // the layer stack's own return (120ms exit, then its opener clause)
    // finds a dead node and never overrides the landing
    await new Promise((r) => setTimeout(r, 200))
    expect(activeIs('gl-0'), 'the landing holds past the picker\'s exit').toBe(true)
    w.unmount()
  })

  it('the registry\'s third level alike: under a three-level host vocabulary the add that reaches the ceiling lands the focus on the third chip', async () => {
    const three = [
      { key: 'defect-status', label: 'Defect', fields: [
        { key: 'status', name: 'Status', kind: 'enum' },
        { key: 'category', name: 'Category', kind: 'enum' },
        { key: 'case', name: 'Test case', kind: 'enum' },
      ] },
    ]
    const w = await mountLevels('status,category', { groups: three, quickChips: false, testid: 'gl', maxLevels: 3 })
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    q('[data-testid="gl-add-field-case"]').click()
    await flushPromises()
    expect(emitted(w)).toBe('status,category,case')
    await w.setProps({ modelValue: 'status,category,case' })
    await settle()
    expect(document.querySelector('[data-testid="gl-add"]'), 'at three the add button is unmounted').toBeNull()
    expect(activeIs('gl-2'), 'the third chip\'s pick button takes the focus').toBe(true)
    expect(active()?.dataset.level).toBe('case')
    w.unmount()
  })

  it('P21 (fix-product-follow-ups-batch-3, item 6): .tgl-{pick,x,add,quick}:hover sit inside @media (hover: hover) while base rules and :focus-visible sit outside', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'filter', 'TorGroupLevels.vue'), 'utf8')
    const css = [...raw.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
      .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
      .join('\n')
    const hoverBlocks: string[] = []
    let outside = ''
    let i = 0
    while (i < css.length) {
      const m = /@media\s*\(hover:\s*hover\)\s*\{/g
      m.lastIndex = i
      const hit = m.exec(css)
      if (!hit) {
        outside += css.slice(i)
        break
      }
      outside += css.slice(i, hit.index)
      let depth = 1
      let j = hit.index + hit[0].length
      while (j < css.length && depth > 0) {
        if (css[j] === '{') depth++
        else if (css[j] === '}') depth--
        j++
      }
      hoverBlocks.push(css.slice(hit.index + hit[0].length, j - 1))
      i = j
    }
    const inside = hoverBlocks.join('\n')
    for (const cls of ['.tgl-pick', '.tgl-x', '.tgl-add', '.tgl-quick'] as const) {
      const esc = cls.replace('.', '\\.')
      expect(inside, `${cls}:hover sits inside @media (hover: hover)`).toMatch(new RegExp(`${esc}:hover\\b`))
      expect(outside, `no bare ${cls}:hover outside @media (hover: hover)`).not.toMatch(new RegExp(`${esc}:hover\\b`))
      expect(outside, `${cls}:focus-visible stays outside @media (hover: hover)`).toMatch(new RegExp(`${esc}:focus-visible\\b`))
      expect(inside, `${cls}:focus-visible must not sit inside @media (hover: hover)`).not.toMatch(new RegExp(`${esc}:focus-visible\\b`))
      expect(outside, `base ${cls} rule stays outside @media (hover: hover)`).toMatch(new RegExp(`${esc}\\s*\\{`))
      expect(inside, `base ${cls} rule must not sit inside @media (hover: hover)`).not.toMatch(new RegExp(`${esc}\\s*\\{`))
    }
  })
})
