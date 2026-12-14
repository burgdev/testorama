/**
 * DetectorEditor, DetectorPreviewPanel and DetectorActivateDialog (openspec
 * add-js-detector-runtime, Zone F), with THE EDITOR HARNESS MOCK: the real
 * dialog around a stub of TorCodeEditor (a textarea that runs the host's
 * lint source and echoes the bytes; CodeMirror has its own spec).
 *
 *   - create: the tier picker (the NARROWEST authorable tier is the
 *     default; a locked tier says who writes it) and the slug law; the
 *     create payload
 *   - edit: the stored draft's bytes, the code history (EARLIER for every
 *     non-current version; View and Load into editor), the save law (a
 *     new draft only when the code changed, the meta patch), activation's
 *     gate
 *   - the loop: preview's clean answer, THE THREE ZERO CAUSES (compile /
 *     failed / declined: never green), THE 422 (the two keys side by
 *     side, the PRODUCT guidance only, Activate gated), THE 429 (the
 *     countdown, then the retry), any other refusal
 *   - THE GATE: a saved draft the lint calls bad holds Activate with its
 *     reason; nothing saved and nothing typed holds Save and Preview
 *   - the stale law; the trail refresh after an activation leaves no
 *     false state; the server's compile position as a lint mark
 *   - the off state's VIEW: the same dialog, read-only
 *   - the kill switch's 409: the section is told, the dialog closes
 *   - the two-step delete inside the dialog
 *   - the activate dialog: the ask (the policy condition first), the
 *     result from the structured count with the handoff into the policy
 *     editor (add-policy-picker §6), the re-check's 403
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { openLayers, popLayer } from '@/components/ui/layers'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { ApiError } from '@/api/client'
import type { Detector, DetectorGeneration, DetectorPreview } from '@/api/types'
import { drainToasts, toastsOf } from './helpers/stableFact'

const api = vi.hoisted(() => ({
  create: vi.fn(),
  get: vi.fn(),
  updateMeta: vi.fn(),
  remove: vi.fn(),
  draft: vi.fn(),
  preview: vi.fn(),
  activate: vi.fn(),
  off: vi.fn(),
  list: vi.fn(),
}))
vi.mock('@/api/detectors', () => ({
  createDetector: api.create,
  getDetector: api.get,
  updateDetectorMeta: api.updateMeta,
  deleteDetector: api.remove,
  saveDetectorDraft: api.draft,
  previewDetector: api.preview,
  activateDetector: api.activate,
  isRuntimeOff: api.off,
  listDetectors: api.list,
}))

/** the stub's focusPos calls (a document offset each): the compile jump
 *  and the lint list's rows land here */
const focusPos = vi.hoisted(() => ({ calls: [] as number[] }))

// THE EDITOR HARNESS MOCK: the primitive's contract (v-model bytes, the
// lint source's verdict handed back, read-only), without the engine
vi.mock('@/components/ui/TorCodeEditor.vue', async () => {
  const { defineComponent, watch } = await import('vue')
  return {
    __esModule: true,
    default: defineComponent({
      name: 'TorCodeEditor',
      inheritAttrs: false,
      props: {
        modelValue: { type: String, default: '' },
        lint: { type: Function as unknown as () => ((doc: string) => unknown[]) | null, default: null },
        readonly: { type: Boolean, default: false },
      },
      emits: ['update:modelValue', 'diagnostics'],
      setup(props, { emit, expose }) {
        watch(
          () => [props.modelValue, props.lint],
          () => {
            if (props.lint) emit('diagnostics', props.lint(props.modelValue) ?? [])
          },
          { immediate: true },
        )
        expose({ focus: () => {}, focusPos: (pos: number) => focusPos.calls.push(pos) })
        return
      },
      template:
        '<textarea class="code-stub" data-testid="code-stub" :value="modelValue" :readonly="readonly" @input="$emit(\'update:modelValue\', $event.target.value)" />',
    }),
  }
})

const { default: DetectorEditor } = await import('@/components/detectors/DetectorEditor.vue')
const { default: DetectorPreviewPanel } = await import('@/components/detectors/DetectorPreviewPanel.vue')
const { default: DetectorActivateDialog } = await import('@/components/detectors/DetectorActivateDialog.vue')
const { DETECTOR_CONTRACT, DETECTOR_KEYS_HINT, STARTER_CODE } = await import('@/components/detectors/detectorStarter')

const ID = 'det_01M6VZA2NM02VB4BP69JS7K3Y2'
const CODE = "function key(result) {\n  return 'k:' + JSON.parse(result).message\n}\n"
const CODE2 = "function key(result) {\n  return 'j:' + JSON.parse(result).message\n}\n"
/** a saved draft that does not compile (the review's worst state) */
const BROKEN = 'function key(result) {\n  return JSON.parse(result).status +\n}\n'
/** a draft that throws on every result. Line 3, column 17 is the read of
 *  `deeper`: where the engine's real error text points. */
const THROWS = 'function key(result) {\n  const r = JSON.parse(result);\n  const v = r.a.deeper.x;\n  return v;\n}\n'
/** the engine's REAL text for that failure, verbatim from the wire (the
 *  framing, the thrown value, goja's one short stack frame) */
const THROWS_ERROR = "detector script error (script_error): TypeError: Cannot read property 'deeper' of undefined at key (detector:3:17(11))"

const gen = (over: Partial<DetectorGeneration>): DetectorGeneration => ({
  id: 'dgn_1',
  codeHash: 'a1b2c3d4e5f60718',
  codeHashPrefix: 'a1b2c3d4',
  state: 'draft',
  createdBy: 'user:ada',
  createdAt: 1_700_000_000_000,
  code: CODE,
  codeBytes: CODE.length,
  ...over,
})
const ACTIVE = gen({ id: 'dgn_0', state: 'active', codeHash: '3f9a1c2b8d4e6f10', codeHashPrefix: '3f9a1c2', code: CODE2, activatedAt: 1_700_000_100_000 })
const DRAFT = gen({ id: 'dgn_1', state: 'draft' })

const detail = (over: Partial<Detector> = {}): Detector => ({
  id: ID,
  displayId: 'DET-JS7K3Y2',
  tier: 'project',
  ownerId: 'checkout',
  type: 'js:p.checkout-shapes',
  slug: 'checkout-shapes',
  name: 'Checkout shapes',
  description: 'first lines',
  configSchema: '',
  activeGenerationId: 'dgn_0',
  draftGenerationId: 'dgn_1',
  generations: [ACTIVE, DRAFT],
  createdBy: 'user:ada',
  createdAt: 1_700_000_000_000,
  updatedAt: 1_700_000_060_000,
  ...over,
})

const item = (n: number) => ({ resultId: `res_01M6VZA2NM02VB4BP69R2F1AA${n}`, testrunId: `run_01M6VZA2NM02VB4BP69RUN00${n}`, caseId: `case-${n}` })

const preview = (over: Partial<DetectorPreview> = {}): DetectorPreview => ({
  detectorId: ID,
  displayId: 'DET-JS7K3Y2',
  generationId: 'dgn_1',
  projectId: 'checkout',
  n: 200,
  window: 'last-200-failing',
  baseline: 'active',
  mergeCount: 12,
  splitCount: 3,
  samples: [
    { key: 'failed|timeout after <dur> waiting for the cart', count: 37, pass: 'ordered', items: [item(1), item(2)] },
    { key: 'failed|expected <n> but got <n>', count: 4, pass: 'ordered', merge: true, items: [item(3)] },
    { key: 'failed|timeout after <dur> waiting for the cart', count: 37, pass: 'shuffled', items: [item(1)] },
  ],
  mismatched: false,
  errorCount: 0,
  declinedCount: 0,
  ...over,
})
const MISMATCH = { ...preview({ mismatched: true }), mismatch: { ...item(9), orderedKey: '0/8:first', shuffledKey: '3/8:first' } }

const CAPS = { org: false, space: true, project: true }
const offErr = (): ApiError => new ApiError(409, 'js_detectors_off', 'the JS detector runtime is off')

let w: VueWrapper | null = null
let pinia: Pinia
const toasts = (wrapper: VueWrapper = w!): string[] => toastsOf(wrapper).map((t) => t.text)
const body = (sel: string): DOMWrapper<Element> => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return new DOMWrapper(el)
}
const maybe = (sel: string): DOMWrapper<Element> | null => {
  const el = document.body.querySelector(sel)
  return el ? new DOMWrapper(el) : null
}
const stub = (): HTMLTextAreaElement => body('[data-testid="code-stub"]').element as HTMLTextAreaElement
/** a trigger on a teleported element, then the render AND the promises it
 *  started settle (TorDialog closes through a real 120ms timer; the
 *  stubbed API answers on a microtask: asserting right after the bare
 *  trigger raced both under load). Fake timers: the test advances them */
async function fire(sel: string, ev = 'click', init?: object): Promise<void> {
  await body(sel).trigger(ev, init)
  if (!vi.isFakeTimers()) await flushPromises()
}
/** a wait-for-state, never a fixed flush: a trigger starts promises (and TorDialog's real 120ms timer) that a single flush does not finish */
const settled = (fn: () => void | Promise<void>): Promise<void> => vi.waitFor(fn, { timeout: 5000, interval: 20 })
async function typeInto(sel: string, value: string): Promise<void> {
  await body(sel).setValue(value)
  await flushPromises()
}
/** the real dialog over a memory router (the sample chips are links) */
async function mountEditor(props: Record<string, unknown> = {}): Promise<VueWrapper> {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } }],
  })
  w = mount(DetectorEditor, { props: { open: true, project: 'checkout', row: null, capabilities: CAPS, ...props }, attachTo: document.body, global: { plugins: [router, pinia] } })
  await router.push('/spaces/general/projects/checkout/testruns/run_01M6VZA2NM02VB4BP69RUN001/report')
  await flushPromises()
  await flushPromises()
  // real readiness: the teleported dialog has rendered its editor (fake-timer tests advance their own clock)
  if (!vi.isFakeTimers()) await settled(() => { body('[data-testid="code-stub"]') })
  return w
}
const trailRows = (): Element[] => [...document.body.querySelectorAll('[data-testid="detector-editor-trail-row"]')]
const trailText = (i: number): string => trailRows()[i]?.textContent ?? ''

beforeEach(() => {
  // the layer stack is module state: a layer a failed earlier test left open must not leak into this one
  for (const l of [...openLayers()]) popLayer(l)
  pinia = createPinia()
  setActivePinia(pinia)
  vi.clearAllMocks()
  focusPos.calls.length = 0
  api.off.mockImplementation((err: unknown) => !!err && (err as { code?: unknown }).code === 'js_detectors_off')
  api.get.mockImplementation(async () => detail())
})
afterEach(() => {
  w?.unmount()
  w = null
  drainToasts(pinia)
  vi.useRealTimers()
  document.body.innerHTML = ''
})

describe('the create flow', () => {
  it('the tier picker offers the authorable tiers only, starts on the NARROWEST, says who writes a locked one; the slug follows the name', async () => {
    await mountEditor()
    expect(body('[data-testid="detector-editor-intro"]').text()).toContain('A detector is a small JavaScript function')
    const org = body('[data-testid="detector-editor-tier-org"]')
    expect(org.attributes('disabled')).toBeDefined()
    expect(org.attributes('title')).toContain('Only the org owner writes org detectors')
    // item 6: the narrowest tier the caller may author, never the widest
    expect(body('[data-testid="detector-editor-tier-project"]').attributes('aria-checked')).toBe('true')
    expect(body('[data-testid="detector-editor-tier-reach"]').text()).toBe('This project alone.')
    // the locked tier's reason is VISIBLE beside the picker, not a tooltip alone
    const locked = body('[data-testid="detector-editor-tier-locked-org"]')
    expect(locked.text()).toBe('Org: only the org owner writes org detectors.')
    expect(org.attributes('aria-describedby')).toBe(locked.attributes('id'))
    // the arrow keys step among the authorable tiers and skip the disabled one
    await fire('[data-testid="detector-editor-tier-project"]', 'keydown', { key: 'ArrowRight' })
    expect(body('[data-testid="detector-editor-tier-space"]').attributes('aria-checked')).toBe('true')
    expect(body('[data-testid="detector-editor-tier-reach"]').text()).toBe('Every project in the space this project belongs to.')

    expect(stub().value).toBe(STARTER_CODE)
    // the editor's keys ride the contract line while the code can be edited
    expect(body('[data-testid="detector-editor-contract"]').text()).toBe(`${DETECTOR_CONTRACT} ${DETECTOR_KEYS_HINT}`)
    await typeInto('[data-testid="detector-editor-name"]', 'Checkout failures by shape')
    expect(body('[data-testid="detector-editor-slug"]').element).toHaveProperty('value', 'checkout-failures-by-shape')
    expect(body('[data-testid="detector-editor-slug-help"]').text()).toBe('The type name is js:s.checkout-failures-by-shape. A policy refers to the detector by it.')
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeUndefined()
  })

  it('an unlawful slug blocks the save and says why; a typed slug stops following the name', async () => {
    await mountEditor()
    await typeInto('[data-testid="detector-editor-name"]', 'A name')
    await typeInto('[data-testid="detector-editor-slug"]', 'bad Slug')
    expect(body('[data-testid="detector-editor-slug-help"]').text()).toContain('Use lowercase letters, digits and hyphens only')
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeDefined()
    await typeInto('[data-testid="detector-editor-name"]', 'Another name')
    expect(body('[data-testid="detector-editor-slug"]').element).toHaveProperty('value', 'bad Slug')
  })

  it('Save creates the row and its first draft with the editor’s bytes, then becomes an edit', async () => {
    api.create.mockImplementation(async (_p: string, input: { slug: string }) => detail({ slug: input.slug, type: `js:p.${input.slug}`, draftGenerationId: 'dgn_9', activeGenerationId: undefined, generations: [] }))
    await mountEditor()
    await typeInto('[data-testid="detector-editor-slug"]', 'checkout-shapes')
    await typeInto('[data-testid="code-stub"]', CODE)
    await fire('[data-testid="detector-editor-save"]', 'click')
    // the narrowest authorable tier is the default pick (here: the project)
    await settled(() => {
      expect(api.create).toHaveBeenCalledWith('checkout', { tier: 'project', slug: 'checkout-shapes', name: 'checkout-shapes', description: '', configSchema: '', code: CODE })
      expect(w!.emitted('saved')?.at(-1)?.[0]).toMatchObject({ id: ID, draftGenerationId: 'dgn_9' })
      expect(toasts().some((t) => t.startsWith('Detector created as a draft'))).toBe(true)
    })
    // the create became an edit in place: the chip and the type name show
    expect(body(`[data-testid="entity-id-detector-${ID}"]`).text()).toBe('DET-JS7K3Y2')
    expect(document.body.textContent).toContain('js:p.checkout-shapes')
    expect(document.body.textContent).not.toContain('Where it applies')
  })

  it('a taken slug is said inline (what happened + what to do next)', async () => {
    api.create.mockRejectedValue(new ApiError(409, 'detector-taken', 'a detector with this slug already exists at that tier', 'pick another slug'))
    await mountEditor()
    await typeInto('[data-testid="detector-editor-slug"]', 'taken')
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => { body('[data-testid="detector-editor-error"]') })
    const err = body('[data-testid="detector-editor-error"]')
    expect(err.attributes('role')).toBe('alert')
    expect(err.text()).toContain('a detector with this slug already exists at that tier')
    expect(err.text()).toContain('Pick another slug.')
    expect(w!.emitted('update:open')?.at(-1)).not.toEqual([false])
  })

  it('THE KILL SWITCH: a 409 js_detectors_off tells the section, toasts, and closes', async () => {
    api.create.mockRejectedValue(offErr())
    await mountEditor()
    await typeInto('[data-testid="detector-editor-slug"]', 'shapes')
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => {
      expect(w!.emitted('runtime-off')).toHaveLength(1)
      expect(w!.emitted('update:open')?.at(-1)).toEqual([false])
      expect(toasts().some((t) => t.startsWith('Detector not created: JS detectors are off on this server'))).toBe(true)
    })
  })
})

describe('the edit flow', () => {
  it('loads the saved draft into the editor and shows the chip, the type name and the code history', async () => {
    await mountEditor({ row: detail() })
    expect(stub().value).toBe(CODE)
    expect(body(`[data-testid="entity-id-detector-${ID}"]`).text()).toBe('DET-JS7K3Y2')
    expect(document.body.textContent).toContain('js:p.checkout-shapes')
    const trail = trailRows()
    expect(trail).toHaveLength(2)
    expect(trailText(0)).toContain('Draft')
    expect(trailText(0)).toContain('a1b2c3d')
    expect(trailText(1)).toContain('Active now')
    expect(trailText(1)).toContain('3f9a1c2')
    // clean with a draft waiting: nothing to save, activation is ready
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeDefined()
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeUndefined()
    expect(body('[data-testid="detector-editor-activate"]').attributes('title')).toContain('It has not been previewed yet')
  })

  it('the preview leads the side column; the code history is capped with a "show more"; every non-current version is EARLIER', async () => {
    const many = detail({
      generations: [
        ACTIVE,
        DRAFT,
        ...Array.from({ length: 5 }, (_, i) => gen({ id: `dgn_old${i}`, state: 'retired', codeHashPrefix: `4752d4${i}`, retiredAt: 1_700_000_050_000 })),
      ],
    })
    api.get.mockImplementation(async () => many)
    await mountEditor({ row: many })
    const headings = [...document.body.querySelectorAll('.det-side .det-sub')].map((h) => h.textContent?.trim())
    expect(headings).toEqual(['Preview', 'Code history'])
    expect(trailRows()).toHaveLength(4)
    // item 9: a draft superseded before it went live was never "retired"
    // (the trail is newest first: the third row is the third-newest)
    expect(trailText(2)).toContain('Earlier')
    expect(trailText(2)).toContain('4752d42')
    expect(trailText(2)).toContain('replaced')
    expect(document.body.textContent).not.toContain('Retired')
    // the fourth visible row carries the verbs; the fifth waits behind "show more"
    expect(body(`[data-testid="detector-editor-trail-load-dgn_old3"]`).exists()).toBe(true)
    expect(maybe('[data-testid="detector-editor-trail-load-dgn_old0"]')).toBeNull()
    // the waiting draft's own row has nothing to load: its bytes are the editor's
    expect(maybe('[data-testid="detector-editor-trail-load-dgn_1"]')).toBeNull()
    await fire('[data-testid="detector-editor-trail-more"]', 'click')
    expect(trailRows()).toHaveLength(7)
    expect(body(`[data-testid="detector-editor-trail-load-dgn_old0"]`).exists()).toBe(true)
    expect(document.body.querySelector('[data-testid="detector-editor-trail-more"]')).toBeNull()
  })

  it('an edit enables the save and holds activation until the draft is saved (the bytes go verbatim); the preview says it saves first', async () => {
    api.draft.mockResolvedValue(gen({ id: 'dgn_2', code: CODE2 }))
    await mountEditor({ row: detail() })
    expect(body('[data-testid="detector-editor-preview"]').text()).toBe('Preview')
    await typeInto('[data-testid="code-stub"]', CODE2)
    // the ruling: the save is not a surprise
    expect(body('[data-testid="detector-editor-preview"]').text()).toBe('Save and preview')
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeDefined()
    expect(body('[data-testid="detector-editor-activate"]').attributes('title')).toBe('Save the draft first.')
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => {
      expect(api.draft).toHaveBeenCalledWith('checkout', ID, CODE2)
      expect(api.updateMeta).not.toHaveBeenCalled()
      expect(w!.emitted('saved')?.at(-1)?.[0]).toMatchObject({ id: ID, draftGenerationId: 'dgn_2' })
      expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeUndefined()
      expect(body('[data-testid="detector-editor-preview"]').text()).toBe('Preview')
      expect(toasts().some((t) => t.startsWith('Draft saved'))).toBe(true)
    })
  })

  it('a changed name patches the meta beside the draft', async () => {
    api.draft.mockResolvedValue(gen({ id: 'dgn_2', code: CODE2 }))
    api.updateMeta.mockImplementation(async (_p: string, _id: string, patch: { name?: string }) => detail({ name: patch.name ?? 'Checkout shapes' }))
    await mountEditor({ row: detail() })
    await typeInto('[data-testid="detector-editor-name"]', 'Checkout shapes v2')
    await typeInto('[data-testid="code-stub"]', CODE2)
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => {
      expect(api.updateMeta).toHaveBeenCalledWith('checkout', ID, { name: 'Checkout shapes v2' })
      expect(api.draft).toHaveBeenCalledWith('checkout', ID, CODE2)
    })
  })

  it('a row with no draft and nothing typed has nothing to save, preview or activate (item 3: no false state); an edit makes the first new draft', async () => {
    api.get.mockImplementation(async () => detail({ draftGenerationId: undefined, generations: [ACTIVE] }))
    api.draft.mockResolvedValue(gen({ id: 'dgn_2', code: CODE }))
    await mountEditor({ row: detail({ draftGenerationId: undefined }) })
    expect(stub().value).toBe(CODE2)
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeDefined()
    const previewBtn = body('[data-testid="detector-editor-preview"]')
    expect(previewBtn.attributes('disabled')).toBeDefined()
    expect(previewBtn.attributes('title')).toBe('Nothing to preview: this code is the active version. Edit it to make a draft.')
    const activate = body('[data-testid="detector-editor-activate"]')
    expect(activate.attributes('disabled')).toBeDefined()
    expect(activate.attributes('title')).toBe('This code is the active version. Edit it and save a draft to activate a change.')
    await typeInto('[data-testid="code-stub"]', CODE)
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeUndefined()
    expect(body('[data-testid="detector-editor-preview"]').text()).toBe('Save and preview')
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => {
      expect(api.draft).toHaveBeenCalledWith('checkout', ID, CODE)
      expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeUndefined()
    })
  })

  it('a meta edit on a row with no draft patches the meta and mints no copy of the active version', async () => {
    api.get.mockImplementation(async () => detail({ draftGenerationId: undefined, generations: [ACTIVE] }))
    api.updateMeta.mockImplementation(async (_p: string, _id: string, patch: { name?: string }) => detail({ name: patch.name, draftGenerationId: undefined, generations: [ACTIVE] }))
    await mountEditor({ row: detail({ draftGenerationId: undefined }) })
    await typeInto('[data-testid="detector-editor-name"]', 'Renamed')
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => {
      expect(api.updateMeta).toHaveBeenCalledWith('checkout', ID, { name: 'Renamed' })
      expect(api.draft).not.toHaveBeenCalled()
    })
    // the code did not change: there is still nothing to activate
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeDefined()
  })

  it('the Activate verb hands the row to the section', async () => {
    await mountEditor({ row: detail() })
    await fire('[data-testid="detector-editor-activate"]', 'click')
    expect(w!.emitted('activate')?.at(-1)?.[0]).toMatchObject({ id: ID })
  })

  it('the two-step delete inside the dialog', async () => {
    api.remove.mockResolvedValue(undefined)
    await mountEditor({ row: detail() })
    await fire('[data-testid="detector-editor-delete"]', 'click')
    const strip = body('[data-testid="detector-editor-delete-confirm"]')
    expect(strip.text()).toContain('Delete Checkout shapes?')
    await strip.find('[data-testid="detector-editor-delete-confirm-ok"]').trigger('click')
    await flushPromises()
    expect(api.remove).toHaveBeenCalledWith('checkout', ID)
    expect(w!.emitted('deleted')?.at(-1)).toEqual([ID])
    expect(w!.emitted('update:open')?.at(-1)).toEqual([false])
  })
})

describe('THE OFF STATE: Edit is View (item 5)', () => {
  it('the same dialog, read-only: the code and the meta fields, the code history; no Preview, Save, Activate or Delete', async () => {
    await mountEditor({ row: detail(), readonly: true })
    expect(body('[data-testid="detector-editor"]').text().startsWith('View Checkout shapes')).toBe(true)
    expect(stub().value).toBe(CODE)
    expect(stub().readOnly).toBe(true)
    expect(body('[data-testid="detector-editor-name"]').element).toHaveProperty('disabled', true)
    expect(document.body.textContent).toContain('The server calls key(result)')
    // the editor's keys are not shown where nothing can be edited (the
    // opus re-check's P2 d: the hint showed in this View)
    expect(body('[data-testid="detector-editor-contract"]').text()).toBe(DETECTOR_CONTRACT)
    expect(body('[data-testid="detector-editor-contract"]').text()).not.toContain('Ctrl+]')
    // the code history stays readable, with its verbs
    expect(trailRows()).toHaveLength(2)
    expect(body(`[data-testid="detector-editor-trail-view-dgn_0"]`).exists()).toBe(true)
    // nothing writable, nothing to run; and no editing verb anywhere (not
    // even a disabled one: a view has nothing to load into an editor)
    for (const t of ['detector-editor-preview', 'detector-editor-save', 'detector-editor-activate', 'detector-editor-delete', 'detector-editor-trail-load-dgn_0']) {
      expect(maybe(`[data-testid="${t}"]`)).toBeNull()
    }
    expect(maybe('[data-testid="detector-preview-panel"]')).toBeNull()
    await fire(`[data-testid="detector-editor-trail-view-dgn_0"]`, 'click')
    expect(stub().value).toBe(CODE2)
    expect(stub().readOnly).toBe(true)
  })
})

describe('the code history: View and Load into editor', () => {
  it('View shows a version read-only with the way back; Load copies its bytes into the editor; unsaved edits hold Load', async () => {
    await mountEditor({ row: detail() })
    await fire('[data-testid="detector-editor-trail-view-dgn_0"]', 'click')
    const strip = body('[data-testid="detector-editor-version-view"]')
    expect(strip.text()).toContain('Viewing the version that is active now (3f9a1c2), activated')
    expect(stub().value).toBe(CODE2)
    expect(stub().readOnly).toBe(true)
    // a read-only view has no keys to name (the opus re-check's P2 d)
    expect(body('[data-testid="detector-editor-contract"]').text()).toBe(DETECTOR_CONTRACT)
    // the editing verbs step aside while another version is shown
    expect(maybe('[data-testid="detector-editor-save"]')).toBeNull()
    expect(maybe('[data-testid="detector-preview-panel"]')).toBeNull()
    // Load: the buffer takes the bytes, the draft's editing returns
    const load = body('[data-testid="detector-editor-trail-load-dgn_0"]')
    expect(load.attributes('disabled')).toBeUndefined()
    await load.trigger('click')
    expect(maybe('[data-testid="detector-editor-version-view"]')).toBeNull()
    expect(stub().value).toBe(CODE2)
    expect(stub().readOnly).toBe(false)
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeUndefined()
    expect(body('[data-testid="detector-editor-activate"]').attributes('title')).toBe('Save the draft first.')
    // with unsaved edits, Load waits (they would be lost)
    await fire('[data-testid="detector-editor-trail-view-dgn_0"]', 'click')
    expect(body('[data-testid="detector-editor-trail-load-dgn_0"]').element).toHaveProperty('disabled', true)
    expect(body('[data-testid="detector-editor-trail-load-dgn_0"]').attributes('title')).toBe('You have unsaved edits. Save them first.')
    await fire('[data-testid="detector-editor-version-back"]', 'click')
    expect(maybe('[data-testid="detector-editor-version-view"]')).toBeNull()
    expect(stub().value).toBe(CODE2)
    // back in the draft, the keys are named again
    expect(body('[data-testid="detector-editor-contract"]').text()).toContain(DETECTOR_KEYS_HINT)
  })
})

describe('the loop: preview', () => {
  beforeEach(() => {
    api.get.mockImplementation(async () => detail())
  })

  it('a clean answer: the figures, the verdict, the sample groups whose chips LINK to the result', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview() })
    await mountEditor({ row: detail(), previewOnOpen: false })
    expect(body('[data-testid="detector-preview-idle"]').text()).toContain('Preview tries the saved draft')
    await fire('[data-testid="detector-editor-preview"]', 'click')
    await settled(() => expect(api.preview).toHaveBeenCalledWith('checkout', ID))
    expect(api.draft).not.toHaveBeenCalled() // clean: nothing to save first
    const figs = document.body.querySelectorAll('[data-testid="detector-preview-figures"] .dpp-fig-num')
    expect([...figs].map((f) => f.textContent)).toEqual(['200', '12', '3'])
    expect(body('[data-testid="detector-preview-headline"]').text()).toBe('12 results now group with others they were apart from and 3 results that were together with others now stand apart.')
    const verdict = body('[data-testid="detector-preview-verdict"]')
    expect(verdict.attributes('role')).toBe('status')
    expect(verdict.text()).toContain('The shuffled run gave every result the same key')
    // item 8: one sentence each (the window line carries no number; no "nothing" note)
    const panel = body('[data-testid="detector-preview-panel"]').text()
    expect(panel).toContain('Every result is tried twice: in the order they failed, then shuffled.')
    expect(panel).not.toContain('No two results share a key. If the script errors')
    expect(maybe('[data-testid="detector-preview-outcome"]')).toBeNull()
    // the ORDERED pass is the reading copy; the chips are RES- links to the
    // result in its testrun's report (the wire's three ids)
    const groups = document.body.querySelectorAll('[data-testid="detector-preview-group"]')
    expect(groups).toHaveLength(2)
    expect(groups[0]?.textContent).toContain('failed|timeout after <dur> waiting for the cart')
    expect(groups[0]?.textContent).not.toContain('Grouped together') // unflagged: it grouped the same way before
    expect(groups[1]?.textContent).toContain('Grouped together')
    const chip = document.body.querySelector('[data-testid="detector-preview-group"] [data-testid^="entity-id-result-"]')
    expect(chip?.textContent).toBe('RES-R2F1AA1')
    expect(chip?.getAttribute('href')).toContain('/projects/checkout/testruns/run_01M6VZA2NM02VB4BP69RUN001/report#res_01M6VZA2NM02VB4BP69R2F1AA1')
    expect(chip?.getAttribute('target')).toBe('_blank')
    expect(document.body.querySelector('[data-testid="detector-preview-stale"]')).toBeNull()
  })

  it('"Show N more" reveals the rest of the groups', async () => {
    const samples = Array.from({ length: 8 }, (_, i) => ({ key: `k${i}`, count: 2, pass: 'ordered' as const, items: [] }))
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ samples }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(document.body.querySelectorAll('[data-testid="detector-preview-group"]')).toHaveLength(6)
    await fire('[data-testid="detector-preview-more-groups"]', 'click')
    expect(document.body.querySelectorAll('[data-testid="detector-preview-group"]')).toHaveLength(8)
  })

  it('THE 422: the result and its two keys, the PRODUCT guidance only, and Activate gated with its reason (item 2)', async () => {
    api.preview.mockResolvedValue({ kind: 'nondeterministic', preview: MISMATCH, message: 'raw server message', guidance: 'raw server guidance about batch order' })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const mm = body('[data-testid="detector-preview-mismatch"]')
    expect(mm.attributes('role')).toBe('alert')
    expect(mm.text()).toContain('This script reads something that changes with batch order.')
    const keys = mm.findAll('code.dpp-key')
    expect(keys[0]?.text()).toBe('0/8:first')
    expect(keys[1]?.text()).toBe('3/8:first')
    expect(mm.find('[data-testid^="entity-id-result-"]').text()).toBe('RES-R2F1AA9')
    expect(mm.text()).toContain('A detector sees one result at a time')
    expect(mm.text()).not.toContain('raw server')
    expect(document.body.querySelector('[data-testid="detector-preview-verdict"]')).toBeNull()
    // the mismatch holds Activate: the draft is known bad until it is fixed
    const activate = body('[data-testid="detector-editor-activate"]')
    expect(activate.attributes('disabled')).toBeDefined()
    expect(activate.attributes('title')).toBe('The shuffled run disagreed with the first run. Fix the script and preview again before activating.')
  })

  it('a 422 without the report still says what happened', async () => {
    api.preview.mockResolvedValue({ kind: 'nondeterministic', preview: null, message: '' })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(body('[data-testid="detector-preview-mismatch"]').text()).toContain('It cannot be activated until it is fixed.')
    expect(document.body.querySelector('[data-testid="detector-preview-figures"]')).toBeNull()
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeDefined()
  })

  it('THE 429: the Retry-After countdown, then the retry', async () => {
    vi.useFakeTimers()
    api.preview.mockResolvedValueOnce({ kind: 'rate-limited', retryAfter: 3 }).mockResolvedValueOnce({ kind: 'ok', preview: preview() })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const retry = body('[data-testid="detector-preview-retry"]')
    expect(retry.element).toHaveProperty('disabled', true)
    expect(retry.text()).toBe('Retry in 3s')
    expect(body('[data-testid="detector-preview-rate-limited"]').text()).toContain('Another preview for this organization is running')
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()
    expect(body('[data-testid="detector-preview-retry"]').element).toHaveProperty('disabled', false)
    expect(body('[data-testid="detector-preview-retry"]').text()).toBe('Retry now')
    await fire('[data-testid="detector-preview-retry"]', 'click')
    await vi.advanceTimersByTimeAsync(0)
    await flushPromises()
    expect(api.preview).toHaveBeenCalledTimes(2)
    expect(document.body.querySelector('[data-testid="detector-preview-verdict"]')).not.toBeNull()
  })

  it('preview saves first when there is something unsaved (the server previews a stored draft)', async () => {
    api.draft.mockResolvedValue(gen({ id: 'dgn_2', code: CODE2 }))
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ generationId: 'dgn_2' }) })
    await mountEditor({ row: detail() })
    await typeInto('[data-testid="code-stub"]', CODE2)
    await fire('[data-testid="detector-editor-preview"]', 'click')
    await settled(() => {
      expect(api.draft).toHaveBeenCalledWith('checkout', ID, CODE2)
      expect(api.preview).toHaveBeenCalledWith('checkout', ID)
      expect(body('[data-testid="detector-preview-verdict"]')).not.toBeNull()
    })
  })

  it('THE STALE LAW: an edit after a preview disarms it', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview() })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(document.body.querySelector('[data-testid="detector-preview-stale"]')).toBeNull()
    await typeInto('[data-testid="code-stub"]', CODE2)
    expect(body('[data-testid="detector-preview-stale"]').text()).toBe('The draft changed since this preview.')
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeDefined()
  })

  it('nothing ran: one sentence, no verdict, nothing promised', async () => {
    api.preview.mockResolvedValueOnce({ kind: 'ok', preview: preview({ n: 0, mergeCount: 0, splitCount: 0, samples: [] }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(body('[data-testid="detector-preview-headline"]').text()).toBe('No failed results in this project to try the script on.')
    expect(maybe('[data-testid="detector-preview-verdict"]')).toBeNull()
    expect(body('[data-testid="detector-preview-panel"]').text()).not.toContain('Tried on the')
  })
})

describe('THE THREE ZERO CAUSES (item 1: a preview where nothing got a key is never green)', () => {
  beforeEach(() => {
    api.get.mockImplementation(async () => detail())
  })

  it('COMPILE: the server refused the script; its words and position are a jump back into the editor; Activate is gated', async () => {
    api.get.mockImplementation(async () => detail({ generations: [ACTIVE, { ...DRAFT, code: BROKEN }] }))
    api.preview.mockResolvedValue({
      kind: 'ok',
      preview: preview({
        mergeCount: 0,
        splitCount: 0,
        samples: [],
        errorCount: 200,
        compileError: { message: 'unexpected token }', line: 3, column: 1 },
        firstError: 'detector does not compile: unexpected token } (line 3, column 1)',
      }),
    })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const verdict = body('[data-testid="detector-preview-verdict"]')
    expect(verdict.attributes('role')).toBe('alert')
    expect(verdict.text()).toContain('The script does not compile, so the server refused it and nothing ran.')
    expect(verdict.text()).toContain('unexpected token } (line 3, column 1)')
    expect(verdict.text()).not.toMatch(/can be activated|same key/)
    // nothing ran: no figures
    expect(maybe('[data-testid="detector-preview-figures"]')).toBeNull()
    // the server's mark is pinned onto the saved bytes, and the client's own
    // syntax mark on that line gives way (one mark per problem)
    const marks = [...document.body.querySelectorAll('[data-testid^="detector-editor-diagnostic-"]')].map((m) => m.textContent ?? '')
    expect(marks.some((t) => t.includes('unexpected token }') && t.includes('line 3'))).toBe(true)
    expect(marks.some((t) => t.includes('Syntax error'))).toBe(false)
    expect(body('[data-testid="detector-editor-problem-count"]').text()).toContain('1 problem')
    // the jump lands on the server's position
    await fire('[data-testid="detector-preview-compile-locate"]', 'click')
    expect(focusPos.calls.at(-1)).toBe(BROKEN.indexOf('}\n', 10))
    const activate = body('[data-testid="detector-editor-activate"]')
    expect(activate.attributes('disabled')).toBeDefined()
    expect(activate.attributes('title')).toContain('The script does not compile. Fix it and preview again.')
  })

  it('FAILED ON EVERY RESULT: the count and the engine\'s sentence; never green; Activate is gated', async () => {
    api.get.mockImplementation(async () => detail({ generations: [ACTIVE, { ...DRAFT, code: THROWS }] }))
    api.preview.mockResolvedValue({
      kind: 'ok',
      preview: preview({
        mergeCount: 0,
        splitCount: 0,
        samples: [],
        n: 8,
        errorCount: 8,
        firstError: THROWS_ERROR,
      }),
    })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const verdict = body('[data-testid="detector-preview-verdict"]')
    expect(verdict.attributes('role')).toBe('alert')
    expect(verdict.text()).toContain('The script failed on all 8 results, so nothing can be grouped yet.')
    // THE OPUS RE-CHECK\'S P2 c: the quote is the engine\'s SENTENCE, without
    // the engine\'s framing ("detector script error (script_error): ", which
    // the verdict above already says) and without goja\'s stack frame
    expect(body('[data-testid="detector-preview-first-error"]').text()).toBe("TypeError: Cannot read property 'deeper' of undefined")
    expect(verdict.text()).not.toContain('detector script error')
    expect(verdict.text()).not.toContain('(detector:')
    // ...and the throw site it named is the same jump back into the editor
    // the compile refusal has: the position is said once, in the button
    const jump = body('[data-testid="detector-preview-failed-locate"]')
    expect(jump.text()).toBe('Go to line 3, column 17')
    expect(focusPos.calls).toHaveLength(0)
    await jump.trigger('click')
    expect(focusPos.calls.at(-1)).toBe(THROWS.indexOf('deeper'))
    expect(verdict.classes()).not.toContain('good')
    expect(maybe('[data-testid="detector-preview-figures"]')).toBeNull()
    const activate = body('[data-testid="detector-editor-activate"]')
    expect(activate.attributes('disabled')).toBeDefined()
    expect(activate.attributes('title')).toBe('The script failed on every result in the preview. Fix it and preview again.')
  })

  it('a failure the engine did NOT locate (a contract broken outside the script\'s lines): the sentence alone, no jump', async () => {
    api.preview.mockResolvedValue({
      kind: 'ok',
      preview: preview({ mergeCount: 0, splitCount: 0, samples: [], n: 8, errorCount: 8, firstError: 'detector script error (no_key_function): the script defines no global function key(result)' }),
    })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(body('[data-testid="detector-preview-first-error"]').text()).toBe('the script defines no global function key(result)')
    expect(maybe('[data-testid="detector-preview-failed-locate"]')).toBeNull()
  })

  it('DECLINED EVERY RESULT: a neutral answer (never green, never an error); Activate stays open', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ mergeCount: 0, splitCount: 0, samples: [], n: 8, declinedCount: 8, baseline: 'none' }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const verdict = body('[data-testid="detector-preview-verdict"]')
    expect(verdict.attributes('role')).toBe('status')
    expect(verdict.text()).toBe('No result got a key. The script answered nothing for all 8 results, so there is nothing to compare.')
    expect(verdict.classes()).not.toContain('good')
    expect(verdict.classes()).not.toContain('bad')
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeUndefined()
  })

  it('SOME FAILED while others got a key: the keys compare, the verdict says the two runs agreed, the failures are said', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ mergeCount: 5, errorCount: 3, declinedCount: 2 }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const verdict = body('[data-testid="detector-preview-verdict"]')
    expect(verdict.classes()).toContain('good')
    expect(verdict.text()).toBe('The shuffled run agreed with the first run on every result, so the script can be activated.')
    expect(body('[data-testid="detector-preview-outcome"]').text()).toBe(
      'The script failed on 3 results and gave no key for 2 more. The built-in signature groups them instead.',
    )
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeUndefined()
  })

  it('SOME DECLINED while one got a key: SEVEN OF EIGHT (the opus re-check\'s P2 a): the verdict says the two runs agreed, never "every result the same key"', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ mergeCount: 0, splitCount: 0, samples: [], n: 8, errorCount: 0, declinedCount: 7, baseline: 'none' }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const verdict = body('[data-testid="detector-preview-verdict"]')
    expect(verdict.classes()).toContain('good')
    expect(verdict.text()).toBe('The shuffled run agreed with the first run on every result, so the script can be activated.')
    // the sentence beside it says the same thing: 7 got no key
    expect(body('[data-testid="detector-preview-outcome"]').text()).toBe('The script gave no key for 7 results. The built-in signature groups them instead.')
  })

  it('ONE result failed while the others got a key (the opus re-check\'s P2 b): "it", never "them"', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ mergeCount: 5, errorCount: 1, declinedCount: 0 }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(body('[data-testid="detector-preview-outcome"]').text()).toBe('The script failed on 1 result. The built-in signature groups it instead.')
    expect(body('[data-testid="detector-preview-verdict"]').text()).toBe('The shuffled run agreed with the first run on every result, so the script can be activated.')
  })

  it("THE WORST STATE, at the gate: a saved draft the lint calls bad holds Activate before any preview, and the panel says why", async () => {
    api.get.mockImplementation(async () => detail({ generations: [ACTIVE, { ...DRAFT, code: BROKEN }] }))
    await mountEditor({ row: detail() })
    // the lint's count beside the label
    expect(body('[data-testid="detector-editor-problem-count"]').text()).toContain('1 problem')
    // the panel's note on the saved draft (idle: no preview was asked)
    const note = body('[data-testid="detector-preview-problems"]')
    expect(note.find('.dpp-verdict-text').text()).toBe('The lint marks 1 problem in this script. The server refuses it until it is fixed.')
    const activate = body('[data-testid="detector-editor-activate"]')
    expect(activate.attributes('disabled')).toBeDefined()
    expect(activate.attributes('title')).toBe('The script has 1 problem the server would refuse. Fix it and save.')
    // the note's verb leads to the marks under the editor
    await fire('[data-testid="detector-preview-problems-locate"]', 'click')
    expect(document.activeElement).toBe(body('[data-testid="detector-editor-diagnostic-0"]').element)
    // even a server answer that keys nothing reads neutral, never green
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ mergeCount: 0, splitCount: 0, samples: [], n: 8, declinedCount: 8 }) })
    await fire('[data-testid="detector-editor-preview"]', 'click')
    await settled(() => {
      expect(body('[data-testid="detector-preview-verdict"]').classes()).not.toContain('good')
      expect(body('[data-testid="detector-preview-problems"]').exists()).toBe(true)
    })
  })

  it('the count beside the label counts every problem and a click leads to the list', async () => {
    await mountEditor()
    await typeInto('[data-testid="code-stub"]', 'function probe(r) { return Date.now() }\n')
    // the purity law AND the contract: two marks
    expect(document.body.querySelectorAll('[data-testid^="detector-editor-diagnostic-"]')).toHaveLength(2)
    expect(body('[data-testid="detector-editor-problem-count"]').text()).toContain('2 problems')
    await fire('[data-testid="detector-editor-problem-count"]', 'click')
    expect(document.activeElement).toBe(body('[data-testid="detector-editor-diagnostic-0"]').element)
  })
})

describe('the trail refresh after an activation (item 3: the baseline follows the trail)', () => {
  it('after the activation landed underneath, nothing false is left: no stale note, nothing to save, the preview laid down', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview() })
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(body('[data-testid="detector-preview-verdict"]').classes()).toContain('good')
    // the activation landed: the draft is the active version now, nothing waits
    const landed: Detector = detail({
      activeGenerationId: 'dgn_1',
      draftGenerationId: undefined,
      updatedAt: 1_700_000_200_000,
      generations: [
        { ...ACTIVE, state: 'retired', retiredAt: 1_700_000_200_000 },
        { ...DRAFT, state: 'active', activatedAt: 1_700_000_200_000 },
      ],
    })
    api.get.mockImplementation(async () => landed)
    await w!.setProps({ refreshKey: 1 })
    await flushPromises()
    await flushPromises()
    expect(maybe('[data-testid="detector-preview-stale"]')).toBeNull()
    expect(body('[data-testid="detector-preview-idle"]').text()).toBe(
      'This code is the active version, so there is nothing to preview. Edit it and save a draft to see how the change would group.',
    )
    expect(body('[data-testid="detector-editor-save"]').attributes('disabled')).toBeDefined()
    expect(body('[data-testid="detector-editor-preview"]').attributes('disabled')).toBeDefined()
    expect(body('[data-testid="detector-editor-activate"]').attributes('disabled')).toBeDefined()
    expect(body('[data-testid="detector-editor-activate"]').attributes('title')).toBe('This code is the active version. Edit it and save a draft to activate a change.')
    // the history reads the truth: the previewed version is active now, the one before it is EARLIER
    expect(trailText(0)).toContain('Active now')
    expect(trailText(0)).toContain('a1b2c3d')
    expect(trailText(1)).toContain('Earlier')
    expect(trailText(1)).toContain('3f9a1c2')
  })

  it('a preview answer that arrives after its draft stopped being the draft lands nothing', async () => {
    let release: (v: unknown) => void = () => {}
    api.preview.mockReturnValue(new Promise((r) => (release = r)))
    await mountEditor({ row: detail(), previewOnOpen: true })
    expect(body('[data-testid="detector-preview-running"]').exists()).toBe(true)
    // the trail moves on while the request is in flight
    const landed: Detector = detail({ activeGenerationId: 'dgn_1', draftGenerationId: undefined, generations: [{ ...ACTIVE, state: 'retired' }, { ...DRAFT, state: 'active' }] })
    api.get.mockImplementation(async () => landed)
    await w!.setProps({ refreshKey: 1 })
    await flushPromises()
    release({ kind: 'ok', preview: preview() })
    await flushPromises()
    expect(body('[data-testid="detector-preview-idle"]').exists()).toBe(true)
    expect(maybe('[data-testid="detector-preview-stale"]')).toBeNull()
  })
})

describe("the server's compile position on a save", () => {
  it('a 400 that names a line pins a lint mark the author can jump to', async () => {
    api.create.mockRejectedValue(new ApiError(400, 'invalid-detector', 'jsdetector: code: detector does not compile: unexpected token (line 2, column 11)'))
    await mountEditor()
    await typeInto('[data-testid="detector-editor-slug"]', 'shapes')
    await typeInto('[data-testid="code-stub"]', 'function key(result) {\n  return 1 +\n}\n')
    await fire('[data-testid="detector-editor-save"]', 'click')
    await settled(() => expect(document.body.querySelectorAll('[data-testid^="detector-editor-diagnostic-"]').length).toBeGreaterThan(0))
    const marks = document.body.querySelectorAll('[data-testid^="detector-editor-diagnostic-"]')
    const texts = [...marks].map((m) => m.textContent ?? '')
    expect(texts.some((t) => t.includes('unexpected token') && t.includes('line 2'))).toBe(true)
  })

  it('another refusal (the breaker, the runtime) lands in the panel, in product words', async () => {
    api.preview.mockResolvedValue(Promise.reject(new ApiError(409, 'detector_breaker_open', 'the preview breaker is open', 'wait for the cooldown')))
    await mountEditor({ row: detail(), previewOnOpen: true })
    const failed = body('[data-testid="detector-preview-failed"]')
    expect(failed.attributes('role')).toBe('alert')
    expect(failed.text()).toContain('the preview breaker is open')
    expect(failed.text()).toContain('Wait for the cooldown.')
  })

  it('the kill switch on preview: told, closed', async () => {
    api.preview.mockResolvedValue(Promise.reject(offErr()))
    await mountEditor({ row: detail(), previewOnOpen: true })
    await flushPromises()
    expect(w!.emitted('runtime-off')).toHaveLength(1)
    expect(w!.emitted('update:open')?.at(-1)).toEqual([false])
  })
})

describe('DetectorPreviewPanel on its own', () => {
  it('idle, running, failed, and a mismatch without a report', async () => {
    w = mount(DetectorPreviewPanel, { props: { state: { kind: 'running' } }, attachTo: document.body, global: { plugins: [pinia] } })
    expect(body('[data-testid="detector-preview-running"]').attributes('aria-busy')).toBe('true')
    await w.setProps({ state: { kind: 'failed', message: 'sandbox down', guidance: 'check the slots' } } as never)
    // the house join: the message, then the guidance as its own sentence
    expect(body('[data-testid="detector-preview-failed"]').text()).toBe('sandbox down. Check the slots.')
    await w.setProps({ state: { kind: 'nondeterministic', preview: null } } as never)
    expect(body('[data-testid="detector-preview-mismatch"]').text()).toContain('It cannot be activated until it is fixed.')
    await w.setProps({ state: { kind: 'idle' } } as never)
    expect(body('[data-testid="detector-preview-idle"]').exists()).toBe(true)
  })

  it('without a project a sample chip copies instead of linking (a result id alone is only citable)', async () => {
    w = mount(DetectorPreviewPanel, { props: { state: { kind: 'ok', preview: preview() } }, attachTo: document.body, global: { plugins: [pinia] } })
    const chip = document.body.querySelector('[data-testid="detector-preview-group"] [data-testid^="entity-id-result-"]')
    expect(chip?.tagName).toBe('BUTTON')
    expect(chip?.getAttribute('title')).toContain('click to copy')
    w.unmount()
    w = null
  })
})

describe('DetectorActivateDialog', () => {
  /** the real dialog over a memory router: the result's handoff link is
   *  resolved through the router (this project's Detection policy topic) */
  async function mountActivate(props: Record<string, unknown> = {}): Promise<VueWrapper> {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/settings', name: 'settings', component: { template: '<div />' } },
        { path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
      ],
    })
    await router.push('/settings?section=detectors&scope=project&project=checkout')
    await router.isReady()
    w = mount(DetectorActivateDialog, { props: { open: true, project: 'checkout', row: detail(), ...props }, attachTo: document.body, global: { plugins: [router, pinia] } })
    await flushPromises()
    return w
  }

  it('the ask states the policy condition first; the result reads the structured count and links the policy editor (item 7)', async () => {
    api.activate.mockResolvedValue({ data: detail({ activeGenerationId: 'dgn_1', draftGenerationId: undefined }), reseedProjects: 2, message: 'raw — jargon' })
    await mountActivate()
    const ask = body('[data-testid="detector-activate-ask"]')
    expect(ask.text()).toContain(
      'This version becomes the one every policy that lists js:p.checkout-shapes uses. It replaces the version that is active now. Projects whose policy lists it key their recent failures again in the background. No policy lists it, no effect.',
    )
    expect(ask.text()).not.toContain('From now on')
    expect(ask.text()).toContain('authorship is checked again')
    await fire('[data-testid="detector-activate-ok"]', 'click')
    await settled(() => expect(api.activate).toHaveBeenCalledWith('checkout', ID))
    const result = body('[data-testid="detector-activate-result"]')
    expect(result.attributes('role')).toBe('status')
    expect(result.text()).toContain('Checkout shapes is active. 2 projects under this organization key recent failures again in the background.')
    expect(result.text()).toContain('Projects whose policy lists it key recent failures again. For this project:')
    expect(result.text()).not.toContain('raw — jargon')
    const link = body('[data-testid="detector-activate-policy"]')
    expect(link.text()).toBe("Check this project's policy")
    expect(link.attributes('href')).toContain('focus=js:p.checkout-shapes')
    expect(link.attributes('target')).toBe('_blank')
    expect(w!.emitted('activated')?.at(-1)?.[1]).toBe(2)
  })

  it("a first activation with no project listing the detector says so, and leads into this project's policy editor", async () => {
    api.activate.mockResolvedValue({ data: detail(), reseedProjects: 0, message: '' })
    await mountActivate({ row: detail({ activeGenerationId: undefined, generations: [DRAFT] }) })
    expect(body('[data-testid="detector-activate-ask"]').text()).toContain('This is its first active version.')
    await fire('[data-testid="detector-activate-ok"]', 'click')
    await settled(() => { body('[data-testid="detector-activate-result"]') })
    const result = body('[data-testid="detector-activate-result"]')
    expect(result.text()).toContain('No project lists js:p.checkout-shapes in its policy yet')
    expect(result.text()).toContain("To make it key anything, add it to this project's policy:")
    const link = body('[data-testid="detector-activate-policy"]')
    expect(link.text()).toBe("Add it to this project's policy")
    // the docs-only stopgap is gone: the editor's own help carries the guide's section
    expect(document.body.querySelector('[data-testid="detector-activate-guide"]')).toBeNull()
  })

  it("THE HANDOFF (add-policy-picker §6): the result links to this project's Detection policy topic with the activated row's TYPE focused, in a new tab", async () => {
    api.activate.mockResolvedValue({ data: detail({ activeGenerationId: 'dgn_1', draftGenerationId: undefined }), reseedProjects: 2, message: '' })
    await mountActivate()
    await fire('[data-testid="detector-activate-ok"]', 'click')
    await settled(() => { body('[data-testid="detector-activate-policy"]') })
    const link = body('[data-testid="detector-activate-policy"]')
    expect(link.text()).toBe("Check this project's policy")
    const href = link.attributes('href') ?? ''
    const url = new URL(href, 'http://testorama.local')
    expect(url.pathname).toBe('/settings')
    // keyed on the TYPE the policy stores (js:p.<slug>), never the DET- id
    expect(url.searchParams.get('focus')).toBe('js:p.checkout-shapes')
    expect(url.searchParams.get('section')).toBe('detection-policy')
    expect(url.searchParams.get('scope')).toBe('project')
    expect(url.searchParams.get('project')).toBe('checkout')
    // a new tab, so the author's editor stays open
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toBe('noopener noreferrer')
  })

  it("THE RE-CHECK'S 403: the draft stays a draft", async () => {
    api.activate.mockRejectedValue(new ApiError(403, 'forbidden', 'user:bob may not author project-tier detectors', 'ask the org owner'))
    await mountActivate()
    await fire('[data-testid="detector-activate-ok"]', 'click')
    await settled(() => { body('[data-testid="detector-activate-error"]') })
    const err = body('[data-testid="detector-activate-error"]')
    expect(err.text()).toContain('Not activated: your access to this scope changed since the draft was saved. Checkout shapes stays a draft. user:bob may not author project-tier detectors.')
    expect(err.text()).toContain('Ask the org owner.')
    expect(document.body.querySelector('[data-testid="detector-activate-result"]')).toBeNull()
  })

  it('the kill switch: told, toasts, closes', async () => {
    api.activate.mockRejectedValue(offErr())
    await mountActivate()
    await fire('[data-testid="detector-activate-ok"]', 'click')
    await settled(() => {
      expect(w!.emitted('runtime-off')).toHaveLength(1)
      expect(w!.emitted('update:open')?.at(-1)).toEqual([false])
      expect(toasts().some((t) => t.startsWith('Not activated: JS detectors are off'))).toBe(true)
    })
  })
})
