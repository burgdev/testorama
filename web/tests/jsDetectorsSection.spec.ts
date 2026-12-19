/**
 * DetectorsSection (openspec add-js-detector-runtime, Zone F): the authoring
 * surface's list, with THE EDITOR HARNESS MOCK: the lazy DetectorEditor is
 * stubbed (CodeMirror never loads in this file; the real editor has its
 * own spec), so these tests pin the section's own laws:
 *
 *   - the row grammar: the DET- chip (TorEntityId, the last 7, the full id
 *     in the title) in a fixed-width column, the type name, the lifecycle,
 *     the active code hash FROM THE ROW (never a detail read per row); the
 *     tier label only when another tier has rows, in the text face
 *   - the capabilities gate: the New button and the forbidden empty state
 *   - the tier picker (a radiogroup; a filter over what exists)
 *   - the verbs: Edit / Preview / Activate reach the right dialog state
 *   - the two-step delete: the consequence inline, then the act; Keep
 *     returns focus to the row
 *   - THE OFF STATE (the UX review's fix round): the listing's
 *     `capabilities.runtime` shows the note FROM THE START and waits with
 *     the reason; Edit becomes VIEW (the same dialog, read-only); a
 *     write's 409 js_detectors_off is the fallback; a listing that says
 *     the switch is back on reopens the verbs
 *   - the design-law error state when the listing fails
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { ApiError } from '@/api/client'
import { QUOTE_ID_HINT, REACHABILITY_HINT } from '@/lib/errorText'
import type { Detector, DetectorGeneration } from '@/api/types'
import { drainToasts, toastsOf } from './helpers/stableFact'

const api = vi.hoisted(() => ({ list: vi.fn(), get: vi.fn(), remove: vi.fn(), off: vi.fn() }))
vi.mock('@/api/detectors', () => ({
  listDetectors: api.list,
  getDetector: api.get,
  deleteDetector: api.remove,
  isRuntimeOff: api.off,
  createDetector: vi.fn(),
  updateDetectorMeta: vi.fn(),
  saveDetectorDraft: vi.fn(),
  previewDetector: vi.fn(),
  activateDetector: vi.fn(),
}))

// THE EDITOR HARNESS MOCK: the async dialog, replaced by a marker that
// shows the mode the section asked for. The namespace says __esModule:
// a LAZY import's loader reads that flag to pick `default` out of it.
vi.mock('@/components/detectors/DetectorEditor.vue', async () => {
  const { defineComponent } = await import('vue')
  return {
    __esModule: true,
    default: defineComponent({
      name: 'DetectorEditor',
      props: { open: Boolean, row: { type: Object as () => Detector | null, default: null }, previewOnOpen: Boolean, readonly: Boolean },
      emits: ['update:open'],
      template:
        '<div v-if="open" class="editor-stub" data-testid="editor-stub" :data-mode="row ? \'edit\' : \'create\'" :data-preview="String(previewOnOpen)" :data-readonly="String(readonly)" :data-row="row?.id ?? \'\'">stub</div>',
    }),
  }
})

const { default: DetectorsSection } = await import('@/components/detectors/DetectorsSection.vue')

const ID = 'det_01M6VZA2NM02VB4BP69JS7K3Y2' // DET-JS7K3Y2
const ID2 = 'det_01M6VZA2NM02VB4BP69ORG4MEA' // DET-ORG4MEA

const gen = (over: Partial<DetectorGeneration>): DetectorGeneration => ({
  id: 'dgn_1',
  codeHash: '3f9a1c2b8d4e6f10',
  codeHashPrefix: '3f9a1c2',
  state: 'draft',
  createdBy: 'user:ada',
  createdAt: 1_700_000_000_000,
  codeBytes: 20,
  ...over,
})

const row = (over: Partial<Detector> = {}): Detector => ({
  id: ID,
  displayId: 'DET-JS7K3Y2',
  tier: 'project',
  ownerId: 'checkout',
  type: 'js:p.checkout-shapes',
  slug: 'checkout-shapes',
  name: 'Checkout failures by shape',
  description: 'Keys checkout failures by their first line',
  configSchema: '',
  activeGenerationId: 'dgn_a',
  draftGenerationId: 'dgn_d',
  activeCodeHash: '3f9a1c2b8d4e6f10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  engineVersion: 'goja-20261124180248',
  createdBy: 'user:ada',
  createdAt: 1_700_000_000_000,
  updatedAt: 1_700_000_060_000,
  ...over,
})

const ALL = { org: true, space: true, project: true }
const offErr = (): ApiError => new ApiError(409, 'js_detectors_off', 'the JS detector runtime is off', 'an operator flips triage.js_detectors')

let w: VueWrapper | null = null
let pinia: Pinia
const toasts = (wrapper: VueWrapper = w!): string[] => toastsOf(wrapper).map((t) => t.text)
const body = (sel: string): DOMWrapper<Element> => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return new DOMWrapper(el)
}

async function mountSection(): Promise<VueWrapper> {
  w = mount(DetectorsSection, { props: { project: 'checkout' }, attachTo: document.body, global: { plugins: [pinia] } })
  await flushPromises()
  return w
}

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  vi.clearAllMocks()
  api.off.mockImplementation((err: unknown) => !!err && (err as { code?: unknown }).code === 'js_detectors_off')
  api.get.mockResolvedValue({ ...row(), generations: [gen({ id: 'dgn_a', state: 'active', codeHashPrefix: '3f9a1c2' })] })
  document.body.dataset.theme = 'light'
})
afterEach(() => {
  w?.unmount()
  w = null
  drainToasts(pinia)
  document.body.innerHTML = ''
})

describe('the row grammar', () => {
  it('the DET- chip, the type name, the lifecycle and the active code hash FROM THE ROW (never a detail read per row)', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    await mountSection()
    const chip = w!.find(`[data-testid="entity-id-detector-${ID}"]`)
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('DET-JS7K3Y2')
    expect(chip.attributes('title')).toContain(ID)
    expect(chip.attributes('title')).toContain('click to copy')
    expect(chip.classes()).toContain('tor-eid-chip')
    expect(w!.text()).toContain('js:p.checkout-shapes')
    expect(w!.text()).toContain('Checkout failures by shape')
    expect(w!.find(`[data-testid="detectors-lifecycle-${ID}"]`).text()).toBe('Active, newer draft waiting')
    await flushPromises()
    // the wire's row carries the active version's identity: the listing
    // reads it where it stands (one batched read on the server)
    expect(w!.text()).toContain('Code 3f9a1c2')
    expect(api.get).not.toHaveBeenCalled()
    const facts = w!.find('.det-facts')
    expect(facts.attributes('title')).toBe(
      'Code hash 3f9a1c2b8d4e6f10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa, engine goja-20261124180248',
    )
  })

  it('a draft that was never activated says so', async () => {
    api.list.mockResolvedValue({ data: [row({ activeGenerationId: undefined, draftGenerationId: 'dgn_d', activeCodeHash: undefined, engineVersion: undefined })], capabilities: ALL })
    await mountSection()
    expect(w!.find(`[data-testid="detectors-lifecycle-${ID}"]`).text()).toBe('Draft, never activated')
    expect(w!.text()).not.toContain('Code ')
    expect(w!.find('.det-facts').attributes('title')).toBe('')
  })
})

describe('the capabilities gate', () => {
  it('no authorable tier: the honest empty state and no New button', async () => {
    api.list.mockResolvedValue({ data: [], capabilities: { org: false, space: false, project: false } })
    await mountSection()
    expect(w!.find('[data-testid="detectors-empty-forbidden"]').exists()).toBe(true)
    expect(w!.text()).toContain("You can't write detectors from this project")
    expect(w!.find('[data-testid="detectors-new"]').exists()).toBe(false)
  })

  it('authorable and empty: "No detectors yet", and New opens the editor in create mode', async () => {
    api.list.mockResolvedValue({ data: [], capabilities: { org: false, space: false, project: true } })
    await mountSection()
    expect(w!.find('[data-testid="detectors-empty"]').exists()).toBe(true)
    await w!.find('[data-testid="detectors-new"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const stub = document.body.querySelector('[data-testid="editor-stub"]')
    expect(stub?.getAttribute('data-mode')).toBe('create')
  })
})

describe('the tier picker', () => {
  it('appears when more than one tier has rows; a pick filters (a radiogroup over what exists); the tier is labelled in the text face', async () => {
    api.list.mockResolvedValue({ data: [row(), row({ id: ID2, tier: 'org', type: 'js:g.checkout-shapes', ownerId: 'org' })], capabilities: ALL })
    await mountSection()
    const picker = w!.find('[data-testid="detectors-tier-picker"]')
    expect(picker.attributes('role')).toBe('radiogroup')
    const all = picker.find('[data-testid="detectors-tier-all"]')
    expect(all.attributes('aria-checked')).toBe('true')
    expect(all.text()).toBe('All 2')
    // two tiers: each row says which one it is, as a word (not an id: no mono face)
    const labels = w!.findAll('.det-tier')
    expect(labels.map((l) => l.text())).toEqual(['Project', 'Org'])
    expect(labels[0]!.classes()).not.toContain('tor-mono')
    await picker.find('[data-testid="detectors-tier-org"]').trigger('click')
    expect(w!.findAll('[data-testid^="detectors-row-"]')).toHaveLength(1)
    expect(w!.find(`[data-testid="detectors-row-${ID2}"]`).exists()).toBe(true)
    expect(picker.find('[data-testid="detectors-tier-org"]').attributes('aria-checked')).toBe('true')
    expect(picker.find('[data-testid="detectors-tier-org"]').attributes('tabindex')).toBe('0')
  })

  it('one tier: no picker (nothing to pick) and no per-row label (nothing to tell apart)', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    await mountSection()
    expect(w!.find('[data-testid="detectors-tier-picker"]').exists()).toBe(false)
    expect(w!.findAll('.det-tier')).toHaveLength(0)
    expect(w!.find('[data-testid="detectors-section"]').classes()).toContain('det-one-tier')
    expect(w!.find(`[data-testid="detectors-row-${ID}"]`).text()).not.toContain('Project')
  })
})

describe('the verbs reach the right dialog state', () => {
  beforeEach(() => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
  })

  it('Edit opens the editor on the row; Preview opens it on the run', async () => {
    await mountSection()
    await w!.find(`[data-testid="detectors-edit-${ID}"]`).trigger('click')
    await flushPromises()
    await flushPromises()
    let stub = document.body.querySelector('[data-testid="editor-stub"]')
    expect(stub?.getAttribute('data-mode')).toBe('edit')
    expect(stub?.getAttribute('data-row')).toBe(ID)
    expect(stub?.getAttribute('data-preview')).toBe('false')
    expect(stub?.getAttribute('data-readonly')).toBe('false')
    await w!.findComponent({ name: 'DetectorEditor' }).vm.$emit('update:open', false)
    await flushPromises()
    await w!.find(`[data-testid="detectors-preview-${ID}"]`).trigger('click')
    await flushPromises()
    stub = document.body.querySelector('[data-testid="editor-stub"]')
    expect(stub?.getAttribute('data-preview')).toBe('true')
  })

  it('Preview and Activate appear only when a draft waits', async () => {
    api.list.mockResolvedValue({ data: [row({ draftGenerationId: undefined })], capabilities: ALL })
    await mountSection()
    expect(w!.find(`[data-testid="detectors-preview-${ID}"]`).exists()).toBe(false)
    expect(w!.find(`[data-testid="detectors-activate-${ID}"]`).exists()).toBe(false)
    expect(w!.find(`[data-testid="detectors-edit-${ID}"]`).exists()).toBe(true)
  })

  it('Activate opens the confirm dialog on the row (the consequence, in product words)', async () => {
    await mountSection()
    await w!.find(`[data-testid="detectors-activate-${ID}"]`).trigger('click')
    await flushPromises()
    const ask = body('[data-testid="detector-activate-ask"]')
    expect(ask.text()).toContain('Activate Checkout failures by shape (js:p.checkout-shapes)?')
    // item 7: the policy condition first, no promised effect
    expect(ask.text()).toContain('This version becomes the one every policy that lists js:p.checkout-shapes uses. It replaces the version that is active now.')
    expect(ask.text()).toContain('No policy lists it, no effect.')
    expect(ask.text()).not.toContain('From now on')
    expect(ask.text()).toContain('authorship is checked again')
  })
})

describe('the two-step delete (the inline consequence, then the act)', () => {
  beforeEach(() => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    api.remove.mockResolvedValue(undefined)
  })

  it('Delete shows the consequence; "Delete detector" deletes, toasts and reloads', async () => {
    await mountSection()
    expect(w!.find('[data-testid^="detectors-delete-confirm-"]').exists()).toBe(false)
    await w!.find(`[data-testid="detectors-delete-${ID}"]`).trigger('click')
    const strip = w!.find(`[data-testid="detectors-delete-confirm-${ID}"]`)
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Delete Checkout failures by shape? New failures stop matching it')
    expect(strip.text()).toContain('Results it grouped before keep their groups.')
    await strip.find(`[data-testid="detectors-delete-confirm-ok-${ID}"]`).trigger('click')
    await flushPromises()
    expect(api.remove).toHaveBeenCalledWith('checkout', ID)
    expect(api.list).toHaveBeenCalledTimes(2)
    expect(toasts().some((t) => t.startsWith('Detector deleted'))).toBe(true)
    expect(w!.find(`[data-testid="detectors-delete-confirm-${ID}"]`).exists()).toBe(false)
  })

  it('Keep closes the strip and returns focus to the row', async () => {
    await mountSection()
    await w!.find(`[data-testid="detectors-delete-${ID}"]`).trigger('click')
    await w!.find(`[data-testid="detectors-delete-confirm-${ID}"] [data-strip-cancel]`).trigger('click')
    await flushPromises()
    expect(api.remove).not.toHaveBeenCalled()
    expect(w!.find(`[data-testid="detectors-delete-confirm-${ID}"]`).exists()).toBe(false)
    expect(document.activeElement).toBe(w!.find(`[data-testid="detectors-delete-${ID}"]`).element)
  })

  it('a refused delete says what happened (never a silent close)', async () => {
    api.remove.mockRejectedValue(new ApiError(403, 'forbidden', 'you may not', 'ask the owner'))
    await mountSection()
    await w!.find(`[data-testid="detectors-delete-${ID}"]`).trigger('click')
    await w!.find(`[data-testid="detectors-delete-confirm-ok-${ID}"]`).trigger('click')
    await flushPromises()
    expect(toasts().some((t) => t === 'Detector not deleted: you may not ask the owner')).toBe(true)
  })
})

describe('THE OFF STATE (the kill switch)', () => {
  it('a write that answers 409 js_detectors_off flips the section to read-only with the reason', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    api.remove.mockRejectedValue(offErr())
    await mountSection()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(false)
    await w!.find(`[data-testid="detectors-delete-${ID}"]`).trigger('click')
    await w!.find(`[data-testid="detectors-delete-confirm-ok-${ID}"]`).trigger('click')
    await flushPromises()
    const note = w!.find('[data-testid="detectors-off"]')
    expect(note.exists()).toBe(true)
    expect(note.attributes('role')).toBe('status')
    expect(note.text()).toContain('JS detectors are off on this server. An operator turns them on with triage.js_detectors.')
    // the list stays readable; every WRITE verb waits with the reason
    expect(w!.find(`[data-testid="detectors-row-${ID}"]`).exists()).toBe(true)
    for (const t of ['preview', 'activate', 'delete']) {
      expect(w!.find(`[data-testid="detectors-${t}-${ID}"]`).attributes('disabled')).toBeDefined()
    }
    expect(w!.find('[data-testid="detectors-new"]').attributes('disabled')).toBeDefined()
    expect(w!.find('[data-testid="detectors-new"]').attributes('title')).toContain('JS detectors are off')
  })

  it('THE NOTE SHOWS FROM THE START when the listing says runtime:false (item 4); Edit is VIEW (item 5)', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: { ...ALL, runtime: false } })
    await mountSection()
    // no write was tried: the listing's own word is enough
    expect(api.remove).not.toHaveBeenCalled()
    const note = w!.find('[data-testid="detectors-off"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toBe('JS detectors are off on this server. An operator turns them on with triage.js_detectors. What is here stays readable.')
    for (const t of ['preview', 'activate', 'delete']) {
      expect(w!.find(`[data-testid="detectors-${t}-${ID}"]`).attributes('disabled')).toBeDefined()
    }
    expect(w!.find('[data-testid="detectors-new"]').attributes('disabled')).toBeDefined()
    // the code stays readable, as the note promises: the row's verb is View
    const view = w!.find(`[data-testid="detectors-edit-${ID}"]`)
    expect(view.attributes('disabled')).toBeUndefined()
    expect(view.text()).toBe('View')
    expect(view.attributes('data-mode')).toBe('view')
    expect(view.attributes('title')).toContain('nothing can be changed here')
    await view.trigger('click')
    await flushPromises()
    await flushPromises()
    const stub = document.body.querySelector('[data-testid="editor-stub"]')
    expect(stub?.getAttribute('data-mode')).toBe('edit')
    expect(stub?.getAttribute('data-readonly')).toBe('true')
  })

  it('a listing that says the switch is back on reopens the verbs', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: { ...ALL, runtime: false } })
    await mountSection()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(true)
    expect(w!.find(`[data-testid="detectors-edit-${ID}"]`).text()).toBe('View')
    api.list.mockResolvedValue({ data: [row()], capabilities: { ...ALL, runtime: true } })
    await w!.find('[data-testid="detectors-reload"]').trigger('click')
    await flushPromises()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(false)
    expect(w!.find(`[data-testid="detectors-edit-${ID}"]`).text()).toBe('Edit')
    expect(w!.find(`[data-testid="detectors-preview-${ID}"]`).attributes('disabled')).toBeUndefined()
  })

  it('a listing with no `runtime` at all leaves what a 409 established (an older server)', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    api.remove.mockRejectedValue(offErr())
    await mountSection()
    await w!.find(`[data-testid="detectors-delete-${ID}"]`).trigger('click')
    await w!.find(`[data-testid="detectors-delete-confirm-ok-${ID}"]`).trigger('click')
    await flushPromises()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(true)
    await w!.find('[data-testid="detectors-reload"]').trigger('click')
    await flushPromises()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(true)
  })

  it('a 409 that is not the switch (a taken slug) does not flip it', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    api.remove.mockRejectedValue(new ApiError(409, 'detector-taken', 'taken'))
    await mountSection()
    await w!.find(`[data-testid="detectors-delete-${ID}"]`).trigger('click')
    await w!.find(`[data-testid="detectors-delete-confirm-ok-${ID}"]`).trigger('click')
    await flushPromises()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(false)
  })

  it('the section closes its dialogs when a dialog reports the switch', async () => {
    api.list.mockResolvedValue({ data: [row()], capabilities: ALL })
    await mountSection()
    await w!.find(`[data-testid="detectors-edit-${ID}"]`).trigger('click')
    await flushPromises()
    await flushPromises()
    const editor = w!.findComponent({ name: 'DetectorEditor' })
    editor.vm.$emit('runtime-off')
    await flushPromises()
    expect(w!.find('[data-testid="detectors-off"]').exists()).toBe(true)
    expect(document.body.querySelector('[data-testid="editor-stub"]')).toBeNull()
  })
})

describe('the listing fails: the design-law error state', () => {
  it('what happened + what to do next, and a Retry — the copy BY FAILURE KIND (fix-error-copy-by-kind-everywhere, P2): a 403 keeps the landed law, the reachability hint over the server\'s own guidance, the scope\'s name in the title', async () => {
    api.list.mockRejectedValueOnce(new ApiError(403, 'forbidden', 'missing scope', 'ask an admin'))
    await mountSection()
    const err = w!.find('[data-testid="detectors-error"]')
    expect(err.exists()).toBe(true)
    expect(err.attributes('role')).toBe('alert')
    expect(err.find('.state-title').text()).toBe('Detectors unavailable: missing scope')
    expect(err.find('.state-hint').text()).toBe(REACHABILITY_HINT)
    expect(err.find('code.state-id').exists()).toBe(false)
    api.list.mockResolvedValue({ data: [], capabilities: ALL })
    await err.find('.retry').trigger('click')
    await flushPromises()
    expect(w!.find('[data-testid="detectors-error"]').exists()).toBe(false)
  })

  // the four kinds under the host's what (the thrown value kept, the copy derived
  // through `useErrorCopy`): M1 (the kind test inverted) and M2 (the hint restored
  // on 5xx) red the 500 cell; M3 (a host flattening its message) reds the id line
  const EC_ID = '4895250ed57b'
  const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
  const KINDS: [string, ApiError, { title: string; hint: string; id?: string }][] = [
    ['a 500 with the shared sentence', new ApiError(500, 'internal', EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
    ['a network failure', new ApiError(0, 'network', 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 401', new ApiError(401, 'unauthorized', 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
    ['a 404', new ApiError(404, 'not-found', 'no such project "checkout"', 'create it first'), { title: 'no such project "checkout"', hint: 'create it first' }],
  ]
  for (const [kind, thrown, want] of KINDS) {
    it(`the listing under ${kind} reads the table's copy under its what`, async () => {
      api.list.mockRejectedValueOnce(thrown)
      await mountSection()
      const err = w!.find('[data-testid="detectors-error"]')
      expect(err.exists()).toBe(true)
      expect(err.find('.state-title').text()).toBe(`Detectors unavailable: ${want.title}`)
      expect(err.find('.state-hint').text()).toBe(want.hint)
      const id = err.find('code.state-id')
      if (want.id) {
        expect(id.text()).toBe(want.id)
        expect(id.attributes('title')).toBe(want.id)
      } else {
        expect(id.exists()).toBe(false)
      }
      if (want.hint !== REACHABILITY_HINT) expect(err.text()).not.toContain('API key')
      expect(err.text()).not.toContain('internal error;')
      expect(err.find('button.retry').exists()).toBe(true)
    })
  }
})
