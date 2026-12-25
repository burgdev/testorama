/**
 * InheritableSetting spec (add-settings-inheritance-ux W2/W3): the
 * reusable inheritance row — the explicit source selector (no
 * unlock-then-edit two-step), the effective preview naming the winning
 * layer (the wrong-fallback-tooltip fix: the chain is data), the
 * expandable full-chain list, scope-dependent option sets, and the
 * write gates (canEdit, pinnable).
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

import InheritableSetting from '@/components/settings/InheritableSetting.vue'
import type { InheritLayer, InheritMode } from '@/components/settings/inheritable'

beforeEach(() => {
  setActivePinia(createPinia())
})
afterEach(() => {
  document.body.innerHTML = ''
})

const DEF = { key: 'demo_key', label: 'Demo setting' }

function mountRow(opts: {
  scope?: 'project' | 'space' | 'global'
  mode?: InheritMode
  layers?: InheritLayer[]
  canEdit?: boolean
  pinnable?: boolean
  slot?: string
}) {
  const {
    scope = 'project', mode = 'inherit', layers = [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'project', set: false },
    ], canEdit, pinnable, slot = '<input class="ed">',
  } = opts
  return mount(InheritableSetting, {
    props: { def: DEF, scope, mode, layers, canEdit, pinnable },
    slots: { default: slot },
    attachTo: document.body,
  })
}

describe('InheritableSetting — the source selector', () => {
  it('names the setting; the stored key is the name\'s tooltip and no visible text (simplify-ui-words)', () => {
    const w = mountRow({})
    const name = w.find('.inh-name')
    expect(name.text()).toBe('Demo setting')
    expect(name.attributes('title')).toBe('demo_key')
    expect(w.text()).not.toContain('demo_key')
  })

  it('project scope without a space layer: two options, Inherit names the real target', async () => {
    const w = mountRow({ layers: [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'project', set: false },
    ] })
    // no space layer + no pinnable: Inherit + Manual only (never a dead pin)
    expect(w.find('[data-testid="pin-mode-demo_key"]').exists()).toBe(false)
    expect(w.find('[data-testid="inherit-mode-demo_key"]').text()).toBe('Inherit')
    expect(w.find('[data-testid="manual-mode-demo_key"]').text()).toBe('Manual')
  })

  it('a project in a space offers "Inherit from space"; a set global relabels the space-less case', async () => {
    const w = mountRow({ layers: [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: true, value: 'dark' },
      { plane: 'space', set: false },
      { plane: 'project', set: false },
    ] })
    expect(w.find('[data-testid="inherit-mode-demo_key"]').text()).toBe('Inherit from space')
    w.unmount()

    const w2 = mountRow({ layers: [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: true, value: 'dark' },
      { plane: 'project', set: false },
    ] })
    expect(w2.find('[data-testid="inherit-mode-demo_key"]').text()).toBe('Inherit from global')
  })

  it('pinnable adds the explicit "Inherit from global" third way (W3, after the /source API)', async () => {
    const layers: InheritLayer[] = [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: true, value: 'dark' },
      { plane: 'space', set: true, value: 'compact', name: 'Payments space' },
      { plane: 'project', set: false },
    ]
    const w = mountRow({ layers, pinnable: true })
    expect(w.find('[data-testid="pin-mode-demo_key"]').exists()).toBe(true)

    // the winner under each mode: inherit takes the space, pinned SKIPS
    // it (global answers), manual takes this project
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('compact')
    // pi-lens-ignore: typescript(2353)
    await w.setProps({ mode: 'pinned' })
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('dark')
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).not.toContain('compact')
  })

  it('space scope: Inherit from global / Manual; global scope: no selector at all', async () => {
    const w = mountRow({
      scope: 'space',
      layers: [
        { plane: 'default', set: true, value: 'system' },
        { plane: 'global', set: false },
        { plane: 'space', set: false },
      ],
    })
    expect(w.find('[data-testid="inherit-mode-demo_key"]').text()).toBe('Inherit from global')
    expect(w.find('[data-testid="manual-mode-demo_key"]').exists()).toBe(true)
    w.unmount()

    const w2 = mountRow({ scope: 'global', mode: 'manual' })
    expect(w2.find('.inh-selector').exists()).toBe(false)
    // the root plane renders the editor unconditionally
    expect(w2.find('.ed').exists()).toBe(true)
  })

  it('manual shows the editor IMMEDIATELY (no unlock step) and names this scope as the winner', async () => {
    const w = mountRow({
      mode: 'manual',
      layers: [
        { plane: 'default', set: true, value: 'system' },
        { plane: 'project', set: true, value: 'dark' },
      ],
    })
    expect(w.find('.ed').exists()).toBe(true)
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('dark')
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('this project')
    // inherit mode HIDES the editor (the inherited value is the truth)
    await w.setProps({ mode: 'inherit' })
    expect(w.find('.ed').exists()).toBe(false)
  })

  it('the chain list expands: every layer with its would-be value, the winner marked', async () => {
    const w = mountRow({
      layers: [
        { plane: 'default', set: true, value: 'system' },
        { plane: 'global', set: true, value: 'dark' },
        { plane: 'space', set: false },
        { plane: 'project', set: false },
      ],
    })
    expect(w.find('[data-testid="inherit-chainlist-demo_key"]').exists()).toBe(false)
    await w.find('[data-testid="inherit-chain-demo_key"]').trigger('click')
    // the chain reads in resolution order: built-in, then each override
    // layer stepping closer to this scope
    const rows = w.findAll('[data-testid="inherit-chainlist-demo_key"] li')
    expect(rows).toHaveLength(4)
    expect(rows[0].text()).toContain('the built-in default')
    expect(rows[0].text()).toContain('system')
    expect(rows[1].text()).toContain('global')
    expect(rows[1].text()).toContain('dark')
    expect(rows[2].text()).toContain('space')
    expect(rows[2].text()).toContain('not set')
    expect(rows[1].classes()).toContain('wins')
    expect(rows[2].classes()).not.toContain('wins')
  })

  it('array values join; the display override wins (tab labels, not tokens)', async () => {
    const w = mountRow({
      layers: [
        { plane: 'default', set: true, value: ['suites'], display: 'Suites' },
        { plane: 'project', set: false },
      ],
    })
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('Suites')
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('the built-in default')
  })

  it('picking a mode: inherit emits reset (drop the override), manual emits update:mode; canEdit gates both', async () => {
    const w = mountRow({})
    await w.find('[data-testid="manual-mode-demo_key"]').trigger('click')
    expect(w.emitted('update:mode')?.[0]).toEqual(['manual'])
    expect(w.emitted('reset')).toBeUndefined()

    await w.setProps({ mode: 'manual' })
    await w.find('[data-testid="inherit-mode-demo_key"]').trigger('click')
    expect(w.emitted('reset')).toHaveLength(1)
    expect(w.emitted('update:mode')).toHaveLength(1) // no duplicate mode emit

    const ro = mountRow({ canEdit: false, mode: 'inherit' })
    const btn = ro.find('[data-testid="manual-mode-demo_key"]')
    expect((btn.element as HTMLButtonElement).disabled).toBe(true)
    await btn.trigger('click')
    expect(ro.emitted('update:mode')).toBeUndefined()
  })

  it('RADIO KEYBOARD: arrows cycle with wrap, Home/End jump, selection follows focus', async () => {
    const w = mountRow({ pinnable: true, layers: [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: true, value: 'dark' },
      { plane: 'space', set: true, value: 'compact' },
      { plane: 'project', set: false },
    ] })
    // roving tabindex: the checked option is the tab stop
    expect(w.find('[data-testid="inherit-mode-demo_key"]').attributes('tabindex')).toBe('0')
    expect(w.find('[data-testid="manual-mode-demo_key"]').attributes('tabindex')).toBe('-1')

    // ArrowRight: inherit → pinned (three-way order), emits the mode
    await w.find('[data-testid="inherit-mode-demo_key"]').trigger('keydown', { key: 'ArrowRight' })
    expect(w.emitted('update:mode')?.at(-1)).toEqual(['pinned'])
    await w.setProps({ mode: 'pinned' })
    expect(w.find('[data-testid="pin-mode-demo_key"]').attributes('tabindex')).toBe('0')

    // End jumps to Manual; ArrowLeft steps manual → pinned (no reset)
    await w.find('[data-testid="pin-mode-demo_key"]').trigger('keydown', { key: 'End' })
    expect(w.emitted('update:mode')?.at(-1)).toEqual(['manual'])
    await w.setProps({ mode: 'manual' })
    await w.find('[data-testid="manual-mode-demo_key"]').trigger('keydown', { key: 'ArrowLeft' })
    expect(w.emitted('update:mode')?.at(-1)).toEqual(['pinned'])

    // Home from manual: the leftward jump to inherit emits reset
    await w.setProps({ mode: 'manual' })
    await w.find('[data-testid="manual-mode-demo_key"]').trigger('keydown', { key: 'Home' })
    expect(w.emitted('reset')).toHaveLength(1)

    // an unhandled key neither emits nor prevents
    const before = (w.emitted('update:mode') ?? []).length
    await w.find('[data-testid="inherit-mode-demo_key"]').trigger('keydown', { key: 'x' })
    expect((w.emitted('update:mode') ?? []).length).toBe(before)

    // two-way rows: the arrows cycle inherit ↔ manual only (wrap emits reset)
    const w2 = mountRow({ layers: [
      { plane: 'default', set: true, value: 'system' },
      { plane: 'project', set: false },
    ] })
    await w2.find('[data-testid="inherit-mode-demo_key"]').trigger('keydown', { key: 'ArrowRight' })
    expect(w2.emitted('update:mode')?.at(-1)).toEqual(['manual'])
    // pi-lens-ignore: typescript(2353)
    await w2.setProps({ mode: 'manual' })
    await w2.find('[data-testid="manual-mode-demo_key"]').trigger('keydown', { key: 'ArrowLeft' })
    expect(w2.emitted('reset')).toHaveLength(1)
    w2.unmount()
  })

  it('nothing set anywhere: the honest unset preview (not a guessed fallback)', async () => {
    const w = mountRow({
      layers: [
        { plane: 'default', set: false },
        { plane: 'project', set: false },
      ],
    })
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('not set')
  })
})
