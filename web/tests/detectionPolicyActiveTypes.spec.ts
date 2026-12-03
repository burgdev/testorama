/**
 * DetectionPolicyActiveTypes (openspec add-policy-picker, task 10;
 * design.md §4.3 and §5): the Active types row's editor. Each state of
 * §5 renders its note; a disabled row cannot be ticked and emits
 * nothing; message and custom patterns never render; the plugin field
 * refuses a malformed and a duplicate id; the warning shows only while
 * assertion_strict is ticked.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { PolicyCandidate } from '@/api/types'
import { BUILTIN_WINDOWS } from '@/components/settings/detectionPolicy'

const { default: DetectionPolicyActiveTypes } = await import('@/components/settings/DetectionPolicyActiveTypes.vue')

const ID = 'det_01M6VZA2NM02VB4BP69JS7K3Y2' // DET-JS7K3Y2

const cand = (over: Partial<PolicyCandidate> = {}): PolicyCandidate => ({
  id: ID,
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
  ...over,
})

let w: VueWrapper | null = null
const WARNING = 'Line numbers and literal values split groups.'

async function mountTypes(props: Record<string, unknown> = {}): Promise<VueWrapper> {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/settings', name: 'settings', component: { template: '<div />' } }],
  })
  await router.push('/settings?section=detection-policy&scope=project&project=checkout')
  await router.isReady()
  w = mount(DetectionPolicyActiveTypes, {
    props: { modelValue: ['top', 'bottom'], candidates: [cand()], candidatesState: 'ready', runtime: true, limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 }, warning: WARNING, ...props },
    attachTo: document.body,
    global: { plugins: [router] },
  })
  await flushPromises()
  return w
}

const tick = (type: string): Element => {
  const el = document.body.querySelector(`[data-testid="detection-policy-tick-${type}"]`)
  if (!el) throw new Error(`no tick for ${type}`)
  return el
}
const text = (sel: string): string => document.body.querySelector(sel)?.textContent?.trim() ?? ''
const exists = (sel: string): boolean => document.body.querySelector(sel) !== null

/** set a checkbox through its change event the way a click does */
async function setTick(type: string, checked: boolean): Promise<void> {
  const el = tick(type) as HTMLInputElement
  el.checked = checked
  el.dispatchEvent(new Event('change'))
  await flushPromises()
}

beforeEach(() => {
  document.body.dataset.theme = 'light'
})
afterEach(() => {
  w?.unmount()
  w = null
  document.body.innerHTML = ''
})

describe('the rows', () => {
  it('the five windows in order, then the candidates; message and custom patterns never render', async () => {
    await mountTypes()
    const types = [...document.body.querySelectorAll('[data-testid^="detection-policy-type-"]')].map((n) => n.getAttribute('data-testid')!.replace('detection-policy-type-', ''))
    expect(types).toEqual([...BUILTIN_WINDOWS, 'js:p.checkout-shapes'])
    expect(exists('[data-testid="detection-policy-type-message"]')).toBe(false)
    expect(document.body.textContent).not.toContain('custom')
    // the words beside the names
    expect(text('[data-testid="detection-policy-type-top"]')).toContain('the failing line')
    // the NAME is the row's words; the description is secondary
    expect(text('[data-testid="detection-policy-type-js:p.checkout-shapes"] .dp-words')).toBe('Checkout shapes')
    expect(text('[data-testid="detection-policy-detail-js:p.checkout-shapes"]')).toBe('Keys checkout failures by their shape')
    // the js row carries the detector id through TorEntityId: DET- plus the last 7
    expect(text(`[data-testid="entity-id-detector-${ID}"]`)).toBe('DET-JS7K3Y2')
  })

  it('a tick re-emits the list in row order; unticking removes', async () => {
    await mountTypes()
    await setTick('js:p.checkout-shapes', true)
    expect(w!.emitted('update:modelValue')?.at(-1)).toEqual([['top', 'bottom', 'js:p.checkout-shapes']])
    // a controlled list: the parent feeds the emitted value back
    await w!.setProps({ modelValue: ['top', 'bottom', 'js:p.checkout-shapes'] })
    await setTick('top', false)
    expect(w!.emitted('update:modelValue')?.at(-1)).toEqual([['bottom', 'js:p.checkout-shapes']])
  })
})

describe('the states of §5', () => {
  it('S1: a nameable candidate with an active version is a plain tickable row', async () => {
    await mountTypes()
    const input = tick('js:p.checkout-shapes') as HTMLInputElement
    expect(input.disabled).toBe(false)
    expect(exists('[data-testid="detection-policy-draft-only-js:p.checkout-shapes"]')).toBe(false)
  })

  it('S2: a draft-only detector is tickable and says it keys nothing until a version is activated', async () => {
    await mountTypes({ candidates: [cand({ activeGenerationId: '', draftGenerationId: 'dgn_2' })] })
    expect((tick('js:p.checkout-shapes') as HTMLInputElement).disabled).toBe(false)
    expect(text('[data-testid="detection-policy-draft-only-js:p.checkout-shapes"]')).toBe('Not activated yet. Saved, but it keys nothing until a version is activated.')
  })

  it('S3: the kill switch off keeps every JS row tickable and carries one note', async () => {
    await mountTypes({ runtime: false })
    expect(text('[data-testid="detection-policy-runtime-off"]')).toBe(
      'JS detectors are off on this server (triage.js_detectors). Ticked JS detector types are saved, but they do not run until an operator turns them on.',
    )
    expect((tick('js:p.checkout-shapes') as HTMLInputElement).disabled).toBe(false)
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ runtime: true })
    expect(exists('[data-testid="detection-policy-runtime-off"]')).toBe(false)
  })

  it('F1: a stored entry no live detector answers is ticked, disabled, marked, with a Remove that alone drops it', async () => {
    await mountTypes({ modelValue: ['top', 'js:p.gone'] })
    const row = document.body.querySelector('[data-testid="detection-policy-type-js:p.gone"]')!
    expect(row.className).toContain('is-forbidden')
    const input = tick('js:p.gone') as HTMLInputElement
    expect(input.checked).toBe(true)
    expect(input.disabled).toBe(true)
    expect(text('[data-testid="detection-policy-type-js:p.gone"]')).toContain(
      'Stored on this project, but no live detector answers this name for this project any more. It may have been deleted, or the project moved to another space. Remove it to save the other changes.',
    )
    // the disabled checkbox emits nothing
    await setTick('js:p.gone', false)
    expect(w!.emitted('update:modelValue')).toBeUndefined()
    ;(document.body.querySelector('[data-testid="detection-policy-remove-js:p.gone"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(w!.emitted('update:modelValue')?.at(-1)).toEqual([['top']])
  })

  it('F2: a well-formed focus with no row is the honest note; a malformed one is not shown (the shell drops it)', async () => {
    await mountTypes({ focus: 'js:p.elsewhere' })
    expect(text('[data-testid="detection-policy-focus-miss"]')).toBe(
      'The link points at js:p.elsewhere. No detector with that type can be named on this project. It may have been deleted, or it belongs to another project or space.',
    )
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ focus: 'nonsense' })
    expect(exists('[data-testid="detection-policy-focus-miss"]')).toBe(false)
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ focus: 'top' })
    expect(exists('[data-testid="detection-policy-focus-miss"]')).toBe(false)
  })

  it('U: a stored JS entry while the candidates are pending or failed is never called deleted: checking, or could not be checked, with no Remove (design.md §10 item 2)', async () => {
    await mountTypes({ modelValue: ['top', 'js:p.gone'], candidates: [], candidatesState: 'loading' })
    let row = document.body.querySelector('[data-testid="detection-policy-type-js:p.gone"]')!
    expect(row.className).not.toContain('is-forbidden')
    expect(row.className).toContain('is-unresolved')
    // it sits with the JS detectors, never under "No longer nameable"
    expect(row.closest('.dp-group')!.className).toContain('dp-group-js')
    expect(exists('[data-testid="detection-policy-type-js:p.gone"]')).toBe(true)
    expect(document.body.querySelectorAll('[data-testid^="detection-policy-type-"]').length).toBe([...BUILTIN_WINDOWS, 'js:p.gone'].length)
    expect(row.textContent).toContain('Stored on this project. Checking whether a live detector still answers this name…')
    expect(row.textContent).not.toContain('deleted')
    expect((tick('js:p.gone') as HTMLInputElement).checked).toBe(true)
    expect((tick('js:p.gone') as HTMLInputElement).disabled).toBe(true)
    expect(exists('[data-testid="detection-policy-remove-js:p.gone"]')).toBe(false)
    // the disabled checkbox emits nothing
    await setTick('js:p.gone', false)
    expect(w!.emitted('update:modelValue')).toBeUndefined()
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ modelValue: ['top', 'js:p.gone'], candidates: [], candidatesState: 'error', candidatesError: 'Testorama is unreachable.' })
    row = document.body.querySelector('[data-testid="detection-policy-type-js:p.gone"]')!
    expect(row.className).toContain('is-unresolved')
    expect(row.className).not.toContain('is-forbidden')
    expect(row.textContent).toContain('Stored on this project, but it could not be checked: JS detectors and plugin types could not be loaded.')
    expect(row.textContent).not.toContain('deleted')
    expect(exists('[data-testid="detection-policy-remove-js:p.gone"]')).toBe(false)
    // the read's own error and Retry stay
    expect(text('[data-testid="detection-policy-candidates-error"]')).toBe('JS detectors and plugin types could not be loaded. The built-in windows still work. Testorama is unreachable.')
    // the list arrives: the same entry is the stored-but-forbidden row, with its Remove
    await w!.setProps({ candidatesState: 'ready' })
    await flushPromises()
    row = document.body.querySelector('[data-testid="detection-policy-type-js:p.gone"]')!
    expect(row.className).toContain('is-forbidden')
    expect(row.className).not.toContain('is-unresolved')
    expect(row.closest('.dp-group')!.className).toContain('dp-group-other')
    expect(exists('[data-testid="detection-policy-remove-js:p.gone"]')).toBe(true)
  })

  it('E1: no candidates at all: the empty note and the link to author one under Detectors, the same project', async () => {
    await mountTypes({ candidates: [] })
    expect(text('[data-testid="detection-policy-candidates-empty"]')).toBe('No JS detector can be named on this project yet. Author one under Detectors')
    const link = document.body.querySelector('[data-testid="detection-policy-author-link"]') as HTMLAnchorElement
    expect(link.getAttribute('href')).toContain('section=detectors')
    expect(link.getAttribute('href')).toContain('project=checkout')
  })

  it('E2: the candidates read failed: the error and Retry, never a blank list; the windows still tick', async () => {
    await mountTypes({ candidatesState: 'error', candidatesError: 'Testorama is unreachable.' })
    expect(text('[data-testid="detection-policy-candidates-error"]')).toBe('JS detectors and plugin types could not be loaded. The built-in windows still work. Testorama is unreachable.')
    expect(exists('[data-testid="detection-policy-type-top"]')).toBe(true)
    ;(document.body.querySelector('[data-testid="detection-policy-candidates-retry"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(w!.emitted('retry-candidates')).toHaveLength(1)
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ candidatesState: 'loading' })
    expect(text('[data-testid="detection-policy-candidates-loading"]')).toBe('Loading JS detectors…')
  })

  it('N1: a row the plane forbids is disabled with the read\'s reason and cannot be ticked', async () => {
    await mountTypes({ candidates: [cand({ nameable: false, reason: 'The org plane lists org detectors only.' })] })
    const input = tick('js:p.checkout-shapes') as HTMLInputElement
    expect(input.disabled).toBe(true)
    expect(text('[data-testid="detection-policy-reason-js:p.checkout-shapes"]')).toBe('The org plane lists org detectors only.')
    await setTick('js:p.checkout-shapes', true)
    expect(w!.emitted('update:modelValue')).toBeUndefined()
  })

  it('K1: the focused row takes focus and flashes once; reduced motion gets the same focus', async () => {
    await mountTypes({ focus: 'js:p.checkout-shapes' })
    const row = document.body.querySelector('[data-testid="detection-policy-type-js:p.checkout-shapes"]')!
    expect(row.className).toContain('is-flash')
    expect(document.activeElement).toBe(tick('js:p.checkout-shapes'))
    // a window row arrives at once, before any candidates answer
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ focus: 'case_top', candidatesState: 'loading' })
    expect(document.activeElement).toBe(tick('case_top'))
  })
})

describe('the notes and the typed plugin entry', () => {
  it('nothing ticked means the default, never all', async () => {
    await mountTypes({ modelValue: [] })
    expect(text('[data-testid="detection-policy-nothing-ticked"]')).toBe('Nothing ticked. This means the default: top and bottom stay active, with no JS or plugin types.')
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ modelValue: ['top'] })
    expect(exists('[data-testid="detection-policy-nothing-ticked"]')).toBe(false)
  })

  it('the registry\'s warning shows verbatim, only while assertion_strict is ticked', async () => {
    await mountTypes({ modelValue: ['top', 'assertion_strict'] })
    expect(text('[data-testid="detection-policy-assertion-warning"]')).toBe(WARNING)
    await setTick('assertion_strict', false)
    w!.setProps({ modelValue: ['top'] })
    await flushPromises()
    expect(exists('[data-testid="detection-policy-assertion-warning"]')).toBe(false)
  })

  it('the plugin field refuses a malformed and a duplicate id; a lawful one joins the list', async () => {
    await mountTypes({ modelValue: ['top', 'plugin:there'] })
    const input = w!.find('[data-testid="detection-policy-plugin-id"]')
    const add = () => w!.find('[data-testid="detection-policy-plugin-add"]')
    expect(text('[data-testid="detection-policy-type-plugin:there"]')).toContain('No plugin registers this type on this server yet')
    expect((add().element as HTMLButtonElement).disabled).toBe(true)
    await input.setValue('Bad Id')
    await flushPromises()
    expect(text('[data-testid="detection-policy-plugin-problem"]')).toBe('The id starts with a lowercase letter or a digit.')
    expect((add().element as HTMLButtonElement).disabled).toBe(true)
    await input.setValue('there')
    await flushPromises()
    expect(text('[data-testid="detection-policy-plugin-problem"]')).toBe('This plugin type is already on the list.')
    await input.setValue('my-plugin')
    await flushPromises()
    expect(exists('[data-testid="detection-policy-plugin-problem"]')).toBe(false)
    expect((add().element as HTMLButtonElement).disabled).toBe(false)
    await add().trigger('click')
    await flushPromises()
    expect(w!.emitted('update:modelValue')?.at(-1)).toEqual([['top', 'plugin:there', 'plugin:my-plugin']])
  })

  it('a viewer: every checkbox disabled, no plugin form, Remove gone', async () => {
    await mountTypes({ canEdit: false, modelValue: ['top', 'js:p.gone'] })
    expect((tick('top') as HTMLInputElement).disabled).toBe(true)
    expect(exists('[data-testid="detection-policy-plugin-form"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-remove-js:p.gone"]')).toBe(false)
  })
})

describe('the coherence notes (design.md §4.4), beside the checklist, naming the row', () => {
  it('the fallback and the matching type keep an unticked window active: each row says so', async () => {
    await mountTypes({
      modelValue: ['top', 'case_bottom'],
      notes: [
        { kind: 'coherence-fallback', entry: 'case_top', message: 'case_top stays active because it is the fallback.' },
        { kind: 'coherence-primary', entry: 'bottom', message: 'bottom is the matching type. It stays active even though it is not ticked here.' },
      ],
    })
    expect(text('[data-testid="detection-policy-guard-case_top"]')).toBe('case_top stays active because it is the fallback.')
    expect(text('[data-testid="detection-policy-guard-bottom"]')).toContain('bottom is the matching type')
    expect(exists('[data-testid="detection-policy-guard-top"]')).toBe(false)
  })

  it('one failed read: the group\'s Retry hides when the form owns the issue\'s', async () => {
    await mountTypes({ candidatesState: 'error', candidatesError: 'x', retryShown: false })
    expect(exists('[data-testid="detection-policy-candidates-retry"]')).toBe(false)
  })
})
