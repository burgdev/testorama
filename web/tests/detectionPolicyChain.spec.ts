/**
 * DetectionPolicyChain (openspec add-policy-picker, task 11; design.md
 * §4.3, D3): the per-role vocabularies (the exact option sets), the
 * ordered Suggestions list (Move up / Move down reorder and are keyboard
 * reachable; each row shows its confidence), the row flips, and the
 * sentence that follows the DRAFT, not the stored layer.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { flushPromises, mount, type DOMWrapper } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { NSelect } from 'naive-ui'
import type { PolicyCandidate } from '@/api/types'
import type { InheritLayer } from '@/components/settings/inheritable'
import { BUILTIN_WINDOWS, FALLBACK_WINDOWS, type PolicyDraft, type PolicyView } from '@/components/settings/detectionPolicy'

const { default: DetectionPolicyChain } = await import('@/components/settings/DetectionPolicyChain.vue')

const CAND: PolicyCandidate[] = [
  {
    id: 'det_01M6VZA2NM02VB4BP69JS7K3Y2',
    displayId: 'DET-JS7K3Y2',
    type: 'js:p.checkout-shapes',
    slug: 'checkout-shapes',
    name: 'Checkout shapes',
    description: 'Keys checkout failures by their shape',
    tier: 'project',
    ownerId: 'checkout',
    activeGenerationId: 'dgn_1',
    draftGenerationId: '',
    nameable: true,
    reason: '',
  },
]
const VOCAB = [
  { name: 'top', role: 'primary', confidence: 'high', strictness: 'window' },
  { name: 'message', role: 'suggest', confidence: 'medium', strictness: 'message' },
]
const LAYERS: Record<'primary' | 'fallback' | 'suggest', InheritLayer[]> = {
  primary: [
    { plane: 'default', set: true, value: '', display: 'the built-in rule' },
    { plane: 'project', set: false },
  ],
  fallback: [
    { plane: 'default', set: true, value: '', display: 'the built-in rule' },
    { plane: 'project', set: false },
  ],
  suggest: [
    { plane: 'default', set: true, value: ['message'], display: 'message' },
    { plane: 'project', set: false },
  ],
}
const VIEW: PolicyView = { enabled: ['top', 'bottom'], primary: 'top', fallback: '', suggest: ['message'] }

let w: VueWrapper | null = null
const body = (sel: string): Element => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return el
}
const values = (sel: string): string[] => {
  const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === sel)
  if (!select) throw new Error(`no select ${sel}`)
  return (select.props('options') as { value: string }[]).map((o) => o.value)
}
const pick = async (sel: string, value: string): Promise<void> => {
  const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === sel)
  if (!select) throw new Error(`no select ${sel}`)
  select.vm.$emit('update:value', value)
  await flushPromises()
}
const click = async (sel: string): Promise<void> => {
  await w!.find(sel).trigger('click')
  await flushPromises()
}

async function mountChain(draft: Partial<PolicyDraft> = {}, extra: Record<string, unknown> = {}): Promise<VueWrapper> {
  w = mount(DetectionPolicyChain, {
    props: {
      draft: { enabled: undefined, primary: undefined, fallback: undefined, suggest: undefined, ...draft },
      layers: LAYERS,
      view: VIEW,
      candidates: CAND,
      pluginEntries: ['plugin:there'],
      vocabulary: VOCAB,
      jsFamilyConfidence: 'high',
      canEdit: true,
      notes: [],
      ...extra,
    },
    attachTo: document.body,
    // the real TransitionGroup renders the ordered list (test-utils stubs
    // transitions by default)
    global: { stubs: { transition: false, 'transition-group': false } },
  })
  await flushPromises()
  return w
}

afterEach(() => {
  w?.unmount()
  w = null
  document.body.innerHTML = ''
})

describe('the per-role vocabularies (D3)', () => {
  it('Matching type: auto first, the five windows, the candidates (ticked or not), the typed plugin entries; never message', async () => {
    await mountChain({ primary: 'top' })
    expect(values('detection-policy-primary')).toEqual(['auto', ...BUILTIN_WINDOWS, 'js:p.checkout-shapes', 'plugin:there'])
    expect(values('detection-policy-primary')).not.toContain('message')
  })

  it('Fallback: exactly the four built-in windows', async () => {
    await mountChain({ fallback: 'bottom' })
    expect(values('detection-policy-fallback')).toEqual([...FALLBACK_WINDOWS])
  })

  it('Suggestions: message and the typed plugin entries not yet listed; never a window, never a js type', async () => {
    await mountChain({ suggest: ['plugin:there'] })
    expect(values('detection-policy-suggest-add')).toEqual(['message'])
    await mountChain({ suggest: ['message', 'plugin:there'] })
    expect(values('detection-policy-suggest-add')).toEqual([])
    const add = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'detection-policy-suggest-add')!
    expect(add.props('disabled')).toBe(true)
  })

  it('the options carry product words', async () => {
    await mountChain({ primary: 'top' })
    const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'detection-policy-primary')!
    const labels = (select.props('options') as { label: string; value: string }[]).map((o) => o.label)
    expect(labels[0]).toBe('auto (the built-in rule over the stored types)')
    expect(labels[1]).toBe('top (the failing line)')
    expect(labels.at(-1)).toBe('plugin:there')
  })
})

describe('the rows', () => {
  it('a row flip to Manual emits manual; Inherit emits reset; the chain never writes by itself', async () => {
    await mountChain()
    await click('[data-testid="manual-mode-fingerprint_policy.primary"]')
    expect(w!.emitted('manual')?.at(-1)).toEqual(['primary'])
    await mountChain({ fallback: 'bottom' })
    await click('[data-testid="inherit-mode-fingerprint_policy.fallback"]')
    expect(w!.emitted('reset')?.at(-1)).toEqual(['fallback'])
  })

  it('picking a matching type or a fallback emits the value; the not-ticked async note renders', async () => {
    await mountChain({ primary: 'top' }, { notes: [{ kind: 'async-primary', entry: 'js:p.checkout-shapes', message: 'js:p.checkout-shapes is not active on this project. Nothing matches under it until it is ticked under Active types.' }] })
    expect(body('[data-testid="detection-policy-async-primary-note"]').textContent).toContain('js:p.checkout-shapes is not active on this project')
    await pick('detection-policy-primary', 'js:p.checkout-shapes')
    expect(w!.emitted('update')?.at(-1)).toEqual(['primary', 'js:p.checkout-shapes'])
    await mountChain({ fallback: '' })
    await pick('detection-policy-fallback', 'case_top')
    expect(w!.emitted('update')?.at(-1)).toEqual(['fallback', 'case_top'])
  })

  it('a stored JS matching type that is not a candidate keeps a named option (never a raw value); its words follow the candidates state (design.md §10 item 6)', async () => {
    const labelOf = (value: string): string | undefined => (w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'detection-policy-primary')!.props('options') as { label: string; value: string }[]).find((o) => o.value === value)?.label
    await mountChain({ primary: 'js:p.gone' })
    expect(labelOf('js:p.gone')).toBe('js:p.gone (no live detector answers this name)')
    // exactly once, after the candidates
    expect(values('detection-policy-primary').filter((v) => v === 'js:p.gone')).toHaveLength(1)
    expect(values('detection-policy-primary').slice(-3)).toEqual(['js:p.checkout-shapes', 'js:p.gone', 'plugin:there'])
    await mountChain({ primary: 'js:p.gone' }, { candidatesState: 'loading' })
    expect(labelOf('js:p.gone')).toBe('js:p.gone (checking…)')
    await mountChain({ primary: 'js:p.gone' }, { candidatesState: 'error' })
    expect(labelOf('js:p.gone')).toBe('js:p.gone (could not be checked)')
    // a candidate, a window, a plugin entry: never doubled
    await mountChain({ primary: 'js:p.checkout-shapes' })
    expect(values('detection-policy-primary').filter((v) => v === 'js:p.checkout-shapes')).toHaveLength(1)
  })
})

describe('the ordered Suggestions list', () => {
  it('each row shows its declared confidence', async () => {
    await mountChain({ suggest: ['message', 'plugin:there'] })
    expect(body('[data-testid="detection-policy-suggest-message"]').textContent).toContain('confidence: medium')
    expect(body('[data-testid="detection-policy-suggest-plugin:there"]').textContent).toContain('confidence: not declared')
  })

  it('Move up / Move down reorder and are keyboard reachable; the ends are disabled', async () => {
    await mountChain({ suggest: ['message', 'plugin:there'] })
    const up = body('[data-testid="detection-policy-suggest-up-plugin:there"]') as HTMLButtonElement
    expect(up.tagName).toBe('BUTTON')
    expect(up.type).toBe('button')
    expect(up.tabIndex).toBe(0)
    expect((body('[data-testid="detection-policy-suggest-up-message"]') as HTMLButtonElement).disabled).toBe(true)
    expect((body('[data-testid="detection-policy-suggest-down-plugin:there"]') as HTMLButtonElement).disabled).toBe(true)
    await click('[data-testid="detection-policy-suggest-up-plugin:there"]')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['plugin:there', 'message']])
    // a controlled list: the parent feeds the order back; the ends follow
    await w!.setProps({ draft: { ...(w!.props() as unknown as { draft: PolicyDraft }).draft, suggest: ['plugin:there', 'message'] } })
    await flushPromises()
    expect((body('[data-testid="detection-policy-suggest-up-plugin:there"]') as HTMLButtonElement).disabled).toBe(true)
    expect((body('[data-testid="detection-policy-suggest-down-message"]') as HTMLButtonElement).disabled).toBe(true)
    await click('[data-testid="detection-policy-suggest-down-plugin:there"]')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message', 'plugin:there']])
    await w!.setProps({ draft: { ...(w!.props() as unknown as { draft: PolicyDraft }).draft, suggest: ['message', 'plugin:there'] } })
    await flushPromises()
    await click('[data-testid="detection-policy-suggest-remove-plugin:there"]')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message']])
    // a disabled end never emits
    const before = (w!.emitted('update') ?? []).length
    await click('[data-testid="detection-policy-suggest-up-message"]')
    expect((w!.emitted('update') ?? []).length).toBe(before)
  })

  it('the list is a TransitionGroup move (the FLIP preset); an empty list says what it means', async () => {
    await mountChain({ suggest: ['message'] })
    expect(body('[data-testid="detection-policy-suggest-list"]').tagName).toBe('OL')
    await mountChain({ suggest: [] })
    expect(body('[data-testid="detection-policy-suggest-empty"]').textContent).toContain('Nothing on the list. No type proposes a merge when nothing attaches.')
    await pick('detection-policy-suggest-add', 'message')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message']])
  })

  it('Suggestions takes a typed plugin type directly (design.md §10 item 10): shape-checked, a duplicate refused, added at the end of the probe order', async () => {
    await mountChain({ suggest: ['message', 'plugin:there'] })
    const input = w!.find('[data-testid="detection-policy-suggest-plugin-id"]')
    const add = (): DOMWrapper<Element> => w!.find('[data-testid="detection-policy-suggest-plugin-add"]')
    const problem = (): string => {
      const el = document.body.querySelector('[data-testid="detection-policy-suggest-plugin-problem"]')
      return el?.textContent?.trim() ?? ''
    }
    expect(document.body.querySelector('[data-testid="detection-policy-suggest-plugin-form"]')).not.toBeNull()
    expect((add().element as HTMLButtonElement).disabled).toBe(true)
    await input.setValue('Bad Id')
    await flushPromises()
    expect(problem()).toBe('The id starts with a lowercase letter or a digit.')
    expect((add().element as HTMLButtonElement).disabled).toBe(true)
    await input.setValue('there')
    await flushPromises()
    expect(problem()).toBe('This plugin type is already on the list.')
    await input.setValue('my-plugin')
    await flushPromises()
    expect(problem()).toBe('')
    expect((add().element as HTMLButtonElement).disabled).toBe(false)
    await add().trigger('click')
    await flushPromises()
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message', 'plugin:there', 'plugin:my-plugin']])
    // a controlled list: the parent feeds it back; the field is empty again, the type is now on the list
    await w!.setProps({ draft: { ...(w!.props() as unknown as { draft: PolicyDraft }).draft, suggest: ['message', 'plugin:there', 'plugin:my-plugin'] } })
    await flushPromises()
    expect(body('[data-testid="detection-policy-suggest-plugin:my-plugin"]').textContent).toContain('confidence: not declared')
    expect((document.body.querySelector('[data-testid="detection-policy-suggest-plugin-id"]') as HTMLInputElement).value).toBe('')
    // a viewer: no form
    w!.unmount()
    document.body.innerHTML = ''
    await mountChain({ suggest: ['message'] }, { canEdit: false })
    expect(document.body.querySelector('[data-testid="detection-policy-suggest-plugin-form"]')).toBeNull()
  })
})

describe('the sentence', () => {
  it('follows the draft (the view), not the stored layer', async () => {
    await mountChain({ primary: 'top' })
    expect(body('[data-testid="detection-policy-sentence"]').textContent?.trim()).toBe('Failures match by the failing line (top). When nothing attaches, the message identity proposes a merge.')
    await w!.setProps({ view: { ...VIEW, primary: 'js:p.checkout-shapes', fallback: 'bottom', suggest: [] } })
    await flushPromises()
    expect(body('[data-testid="detection-policy-sentence"]').textContent?.trim()).toBe(
      'Failures try Checkout shapes (js:p.checkout-shapes) first. While it is unavailable, matching falls back to the raise chain (bottom). When nothing attaches, nothing proposes a merge.',
    )
    expect(body('[data-testid="detection-policy-sentence"]').getAttribute('aria-live')).toBe('polite')
  })
})

describe('a viewer', () => {
  it('the selectors are disabled, no move or remove buttons, nothing to add', async () => {
    await mountChain({ primary: 'top', suggest: ['message'] }, { canEdit: false })
    for (const sel of ['detection-policy-primary']) {
      const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === sel)!
      expect(select.props('disabled')).toBe(true)
    }
    expect(document.body.querySelector('[data-testid="detection-policy-suggest-up-message"]')).toBeNull()
    expect(document.body.querySelector('[data-testid="detection-policy-suggest-remove-message"]')).toBeNull()
    expect(w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'detection-policy-suggest-add')).toBeUndefined()
    expect((body('[data-testid="manual-mode-fingerprint_policy.primary"]') as HTMLButtonElement).disabled).toBe(true)
  })
})
