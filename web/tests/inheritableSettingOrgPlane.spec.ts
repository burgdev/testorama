/**
 * InheritableSetting, the org plane (openspec add-policy-picker, task 9;
 * design.md D7): the plane vocabulary gains `'org'` and the Inherit
 * title's `via` clause enumerates the layers actually present instead of
 * the hardcoded "the space, then global, then". A sibling of
 * inheritableSetting.spec.ts on purpose: that spec stays byte-identical
 * to HEAD (every existing case unchanged), and these are the new cases.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

import InheritableSetting from '@/components/settings/InheritableSetting.vue'
import type { InheritLayer } from '@/components/settings/inheritable'

beforeEach(() => {
  setActivePinia(createPinia())
})
afterEach(() => {
  document.body.innerHTML = ''
})

const DEF = { key: 'demo_key', label: 'Demo setting' }

function mountRow(layers: InheritLayer[]) {
  return mount(InheritableSetting, {
    props: { def: DEF, scope: 'project', mode: 'inherit', layers },
    slots: { default: '<input class="ed">' },
    attachTo: document.body,
  })
}

describe('InheritableSetting — the org plane (add-policy-picker D7)', () => {
  it('a chain with an org layer names "the org", and the Inherit title enumerates the layers present', async () => {
    const w = mountRow([
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: false },
      { plane: 'org', set: true, value: ['plugin:x'] },
      { plane: 'space', set: false },
      { plane: 'project', set: false },
    ])
    // the preview names the plane that answers: the org
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('plugin:x')
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('from the org')
    // the title is data-driven: every plane above this scope, innermost first
    expect(w.find('[data-testid="inherit-mode-demo_key"]').attributes('title')).toBe(
      'Unset here: the space, then the org, then global, then the built-in default answers (plugin:x)',
    )
    // the chain list names the org layer too, the winner marked
    await w.find('[data-testid="inherit-chain-demo_key"]').trigger('click')
    const rows = w.findAll('[data-testid="inherit-chainlist-demo_key"] li')
    expect(rows.map((r) => r.text())).toEqual(['the built-in defaultsystem', 'globalnot set', 'the orgplugin:x', 'the spacenot set', 'this projectnot set'])
    expect(rows[2]!.classes()).toContain('wins')
  })

  it('the Inherit title without an org layer is unchanged: the trio the settings forms always sent', () => {
    const w = mountRow([
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: true, value: 'dark' },
      { plane: 'space', set: false },
      { plane: 'project', set: false },
    ])
    expect(w.find('[data-testid="inherit-mode-demo_key"]').attributes('title')).toBe(
      'Unset here: the space, then global, then the built-in default answers (dark)',
    )
    // a chain with no space layer names global alone (never a hardcoded space)
    const w2 = mountRow([
      { plane: 'default', set: true, value: 'system' },
      { plane: 'global', set: true, value: 'dark' },
      { plane: 'project', set: false },
    ])
    expect(w2.find('[data-testid="inherit-mode-demo_key"]').attributes('title')).toBe('Unset here: global, then the built-in default answers (dark)')
  })

  it('a plane whose value the resolver skipped keeps its row but never wins (add-policy-picker §10 item 7): the preview names the server\'s plane', async () => {
    // the org spells a matching type the role law skips; the server names the instance as the plane that answers
    const w = mountRow([
      { plane: 'default', set: true, value: '', display: 'the signature anchor setting' },
      { plane: 'global', set: true, value: 'top', display: 'top (the failing line)' },
      { plane: 'org', set: true, value: 'message', display: 'message (skipped)', skipped: true },
      { plane: 'project', set: false },
    ])
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toBe('top (the failing line)from globalall layers')
    // the Inherit title's answer is the server's plane too
    expect(w.find('[data-testid="inherit-mode-demo_key"]').attributes('title')).toBe('Unset here: the org, then global, then the built-in default answers (top (the failing line))')
    // the chain list keeps the org's contribution, the winner marked elsewhere
    await w.find('[data-testid="inherit-chain-demo_key"]').trigger('click')
    const rows = w.findAll('[data-testid="inherit-chainlist-demo_key"] li')
    expect(rows.map((r) => r.text())).toEqual(['the built-in defaultthe signature anchor setting', 'globaltop (the failing line)', 'the orgmessage (skipped)', 'this projectnot set'])
    expect(rows[1]!.classes()).toContain('wins')
    expect(rows[2]!.classes()).not.toContain('wins')
  })

  it('a skipped plane with the server\'s answer at the built-in default: the base wins; an unskipped chain is unchanged by the new flag', async () => {
    const w = mountRow([
      { plane: 'default', set: true, value: '', display: 'the signature anchor setting' },
      { plane: 'org', set: true, value: 'message', display: 'message (skipped)', skipped: true },
      { plane: 'project', set: false },
    ])
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toBe('the built-in defaultall layers')
    await w.find('[data-testid="inherit-chain-demo_key"]').trigger('click')
    const rows = w.findAll('[data-testid="inherit-chainlist-demo_key"] li')
    expect(rows.map((r) => r.classes().includes('wins'))).toEqual([true, false, false])
    expect(rows[1]!.text()).toBe('the orgmessage (skipped)')
    // a pinned mode skips the space plane AND the skipped plane
    const p = mount(InheritableSetting, {
      props: { def: DEF, scope: 'project', mode: 'pinned', pinnable: true, layers: [
        { plane: 'default', set: true, value: '', display: 'the signature anchor setting' },
        { plane: 'global', set: true, value: 'top', display: 'top (the failing line)' },
        { plane: 'space', set: true, value: 'bottom', display: 'bottom (the raise chain)' },
        { plane: 'project', set: false },
      ] },
      slots: { default: '<input class="ed">' },
      attachTo: document.body,
    })
    expect(p.find('[data-testid="inherit-eff-demo_key"]').text()).toBe('top (the failing line)from globalall layers')
  })

  it('Manual with nothing chosen previews the inherited answer and its plane, in plain words, never "from this project"', async () => {
    const layers: InheritLayer[] = [
      { plane: 'default', set: true, value: '', display: 'the signature anchor setting' },
      { plane: 'global', set: true, value: 'top', display: 'top (the failing line)' },
      { plane: 'project', set: true, value: '', inheritsWhenEmpty: true },
    ]
    const w = mount(InheritableSetting, { props: { def: DEF, scope: 'project', mode: 'manual', layers }, slots: { default: '<input>' }, attachTo: document.body })
    const eff = w.find('[data-testid="inherit-eff-demo_key"]')
    expect(eff.text()).toBe('top (the failing line)from globalall layers')
    expect(eff.find('.eff-val').classes()).not.toContain('tor-mono')
    // nothing inherited: the built-in default, said once
    const none = mount(InheritableSetting, { props: { def: DEF, scope: 'project', mode: 'manual', layers: [layers[0]!, layers[2]!] }, slots: { default: '<input>' }, attachTo: document.body })
    expect(none.find('[data-testid="inherit-eff-demo_key"]').text()).toBe('the built-in defaultall layers')
  })

  it('the space plane reads "from the space", beside "from the org"', () => {
    const w = mountRow([
      { plane: 'default', set: true, value: 'x' },
      { plane: 'space', set: true, value: 'y' },
      { plane: 'project', set: false },
    ])
    expect(w.find('[data-testid="inherit-eff-demo_key"]').text()).toContain('from the space')
  })
})
