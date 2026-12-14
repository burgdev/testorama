/**
 * The detector SURFACE renders untrusted text (openspec
 * add-js-detector-runtime, the spec's scenario "Code renders as text,
 * never as script" — the surface's half; the primitive's half is
 * torCodeEditor.spec.ts: the markup payload as text, no eval path in
 * TorCodeEditor). Pinned here:
 *
 *   - every file of web/src/components/detectors holds no evaluation
 *     path in its source: no eval, no Function constructor, no v-html, no
 *     innerHTML assignment — a string is never rendered as markup,
 *     whatever it is and wherever it came from
 *   - the strings the SERVER returns carry markup and handlers and render
 *     as TEXT — a sample group's key, the first error's sentence, a stored
 *     draft's code: no element is injected, nothing runs, the bytes show
 *     verbatim — and the save path posts them back byte-identical
 *
 * The editor harness is jsDetectorsEditor.spec.ts's: the real dialog
 * around the TorCodeEditor stub (the primitive has its own spec).
 */
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { Detector, DetectorGeneration } from '@/api/types'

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

vi.mock('@/components/ui/TorCodeEditor.vue', async () => {
  const { defineComponent } = await import('vue')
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
        expose({ focus: () => {}, focusPos: () => {} })
        return { props, emit }
      },
      template:
        '<textarea class="code-stub" data-testid="code-stub" :value="modelValue" :readonly="readonly" @input="$emit(\'update:modelValue\', $event.target.value)" />',
    }),
  }
})

const { default: DetectorEditor } = await import('@/components/detectors/DetectorEditor.vue')

const ID = 'det_01M6VZA2NM02VB4BP69JS7K3Y2'
/** the stored draft: a lawful detector with markup and a handler in its strings */
const PAYLOAD_CODE = `function key(result) {
  // <script>window.__pwned = 1</script>
  return 'k:' + JSON.parse(result).message + '<img src=x onerror="window.__pwned = 2">'
}
`
/** a sample key the server returns, carrying the same markup */
const PAYLOAD_KEY = `failed|<img src=x onerror="window.__pwned = 2"> waiting for <script>window.__pwned = 1</script>`
/** the engine's first-error sentence, carrying the markup */
const PAYLOAD_ERROR = `TypeError: '<script>window.__pwned = 1</script>' is not a function`

const gen = (over: Partial<DetectorGeneration>): DetectorGeneration => ({
  id: 'dgn_1',
  codeHash: 'a1b2c3d4e5f60718',
  codeHashPrefix: 'a1b2c3d4',
  state: 'draft',
  createdBy: 'user:ada',
  createdAt: 1_700_000_000_000,
  code: PAYLOAD_CODE,
  codeBytes: PAYLOAD_CODE.length,
  ...over,
})
const ACTIVE = gen({ id: 'dgn_0', state: 'active', codeHash: '3f9a1c2b8d4e6f10', codeHashPrefix: '3f9a1c2b', activatedAt: 1_700_000_100_000 })

const detail = (): Detector => ({
  id: ID,
  displayId: 'DET-JS7K3Y2',
  tier: 'project',
  ownerId: 'checkout',
  type: 'js:p.checkout-shapes',
  slug: 'checkout-shapes',
  name: 'Checkout shapes',
  description: '',
  configSchema: '',
  activeGenerationId: 'dgn_0',
  draftGenerationId: 'dgn_1',
  generations: [ACTIVE, gen({ id: 'dgn_1' })],
  createdBy: 'user:ada',
  createdAt: 1_700_000_000_000,
  updatedAt: 1_700_000_060_000,
})

const item = (n: number) => ({ resultId: `res_01M6VZA2NM02VB4BP69R2F1AA${n}`, testrunId: `run_01M6VZA2NM02VB4BP69RUN00${n}`, caseId: `case-${n}` })
const preview = (over: Record<string, unknown> = {}) => ({
  detectorId: ID,
  displayId: 'DET-JS7K3Y2',
  generationId: 'dgn_1',
  projectId: 'checkout',
  n: 200,
  window: 'last-200-failing',
  baseline: 'active',
  mergeCount: 12,
  splitCount: 3,
  samples: [{ key: PAYLOAD_KEY, count: 37, pass: 'ordered', items: [item(1)] }],
  mismatched: false,
  errorCount: 0,
  declinedCount: 0,
  ...over,
})

const CAPS = { org: false, space: true, project: true }
let w: VueWrapper | null = null
const pwned = (): number | undefined => (window as unknown as { __pwned?: number }).__pwned
/** nothing from a payload reached the document as markup: no script, no image, no handler */
function expectNoInjectedMarkup(): void {
  expect(document.body.querySelector('script')).toBeNull()
  expect(document.body.querySelector('img[src="x"]')).toBeNull()
  expect(document.body.querySelector('[onerror]')).toBeNull()
  expect(pwned()).toBeUndefined()
}
const body = (sel: string): DOMWrapper<Element> => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return new DOMWrapper(el)
}
async function mountEditor(props: Record<string, unknown> = {}): Promise<VueWrapper> {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } }],
  })
  w = mount(DetectorEditor, { props: { open: true, project: 'checkout', row: null, capabilities: CAPS, ...props }, attachTo: document.body, global: { plugins: [router] } })
  await router.push('/spaces/general/projects/checkout/testruns/run_01M6VZA2NM02VB4BP69RUN001/report')
  await flushPromises()
  await flushPromises()
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  delete (window as unknown as { __pwned?: number }).__pwned
  document.body.innerHTML = ''
  api.off.mockImplementation((err: unknown) => !!err && (err as { code?: unknown }).code === 'js_detectors_off')
  api.get.mockImplementation(async () => detail())
})
afterEach(() => {
  w?.unmount()
  w = null
  document.body.innerHTML = ''
})

describe('the detector surface holds no evaluation path in its sources', () => {
  it('no eval, no Function constructor, no v-html, no innerHTML assignment in any detectors file', () => {
    const dir = join(import.meta.dirname, '..', 'src', 'components', 'detectors')
    const files = readdirSync(dir).filter((f) => /\.(vue|ts)$/.test(f))
    expect(files.length).toBeGreaterThanOrEqual(6)
    for (const f of files) {
      const src = readFileSync(join(dir, f), 'utf8')
      // strip comments: the docs may NAME the refused constructs
      const code = src.replace(/\/\*[\s\S]*?\*\//g, '').replace(/^\s*\/\/.*$/gm, '')
      expect(code, `${f}: eval(`).not.toMatch(/\beval\s*\(/)
      expect(code, `${f}: new Function`).not.toMatch(/new\s+Function\b/)
      expect(code, `${f}: Function(`).not.toMatch(/[^.\w]Function\s*\(/)
      expect(code, `${f}: v-html`).not.toMatch(/v-html/)
      expect(code, `${f}: innerHTML =`).not.toMatch(/innerHTML\s*=/)
      expect(code, `${f}: outerHTML =`).not.toMatch(/outerHTML\s*=/)
      expect(code, `${f}: document.write`).not.toMatch(/document\.write/)
    }
  })
})

describe('server strings that carry markup render as text', () => {
  it('a stored draft with markup in its strings loads verbatim into the editor and saves back byte-identical', async () => {
    await mountEditor({ row: detail(), previewOnOpen: false })
    const stub = body('[data-testid="code-stub"]').element as HTMLTextAreaElement
    expect(stub.value).toBe(PAYLOAD_CODE)
    expectNoInjectedMarkup()
    // an edit that adds more markup: the bytes go verbatim
    const edited = PAYLOAD_CODE.replace("'k:'", "'<b>k</b>:'")
    await body('[data-testid="code-stub"]').setValue(edited)
    await flushPromises()
    await body('[data-testid="detector-editor-save"]').trigger('click')
    await flushPromises()
    await flushPromises()
    expect(api.draft).toHaveBeenCalledWith('checkout', ID, edited)
    expectNoInjectedMarkup()
  })

  it("a sample group's key and the first error's sentence show their markup as text: nothing is injected, nothing runs", async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview({ mergeCount: 0, splitCount: 0, n: 8, errorCount: 8, firstError: PAYLOAD_ERROR }) })
    await mountEditor({ row: detail(), previewOnOpen: true })
    const firstError = body('[data-testid="detector-preview-first-error"]')
    expect(firstError.text()).toContain(PAYLOAD_ERROR)
    expect(firstError.element.querySelector('script')).toBeNull()
    expectNoInjectedMarkup()
  })

  it('a sample key carrying markup groups and shows as text (the chips still link)', async () => {
    api.preview.mockResolvedValue({ kind: 'ok', preview: preview() })
    await mountEditor({ row: detail(), previewOnOpen: false })
    await body('[data-testid="detector-editor-preview"]').trigger('click')
    await flushPromises()
    const group = body('[data-testid="detector-preview-group"]')
    expect(group.text()).toContain(PAYLOAD_KEY)
    expectNoInjectedMarkup()
    const chip = document.body.querySelector('[data-testid="detector-preview-group"] [data-testid^="entity-id-result-"]')
    expect(chip?.textContent).toBe('RES-R2F1AA1')
  })
})
