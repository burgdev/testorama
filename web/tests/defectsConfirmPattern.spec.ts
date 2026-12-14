/**
 * add-confirm-with-pattern — the lane's own battery: a suggestion's
 * signature edits AT CONFIRM (the owner's ask: "Why can I only edit
 * the signature for confirmed defects and not suggested?").
 *
 *  the draft editor  the existing PatternEditor runs in DRAFT mode on a
 *                    suggestion (no defect id): the generated pair
 *                    prefills, the browser preview evaluates against
 *                    the suggestion's own sample, the save verbs and
 *                    the defect-scoped server check stay away
 *  the confirm        the edited pair rides the confirm request; the
 *                    strip states what rides and refuses an edit that
 *                    cannot (both sides empty / RE2-rejected)
 *  the compact tab    the test view's own suggestion detail carries the
 *                    same draft editor and the same carried confirm
 *  the id chip        the registry row's short DFC id gains the full
 *                    ULID in its hover title (AGENTS.md rule 9)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import DefectsView from '@/views/DefectsView.vue'
import ResultDefectsTab from '@/components/report/ResultDefectsTab.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import type { Defect, Mute, ResultItem } from '@/api/types'
import type { DraftPatternState, SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { routes } from '@/router/routes'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
// shared router spies (the module mock hands every useRouter() caller
// the SAME fns, so a routing assertion can see them)
const routerPush = vi.fn()
const routerReplace = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))
vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ params: { project: 'p1' }, query: {} }),
    useRouter: () => ({ replace: routerReplace, push: routerPush }),
  }
})

const now = Date.now()

// the stored signature + its generated pair (the GeneratePatterns port)
const sigA = {
  status: 'failed',
  message: ['expected ok got card_declined'],
  trace: ['at shoptests.checkout (shop.spec.ts:<n>)'],
}
const genA = {
  message: '(?i)expected\\s+ok\\s+got\\s+card_declined',
  trace: '(?i)at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts:\\b\\d+(?:\\.\\d+)?\\b\\)',
}

function defect(id: string, title: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state: 'new',
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    ...over,
  } as SignatureDefect
}

const openDefects: SignatureDefect[] = [
  defect('dfc_01AAAAAAAAAAAAAAAAA1', 'login 500s', {
    matchSource: 'computed',
    signature: sigA,
    generatedPattern: genA,
    message: "expected 'OK' got 'CARD_DECLINED'",
  }),
]

/** the PLAIN-CREATE suggestion (no candidate, tiered by 3 occurrences
 *  so the confirm runs through the strip) */
const sugPlain: SignatureSuggestion = {
  id: 'sug-p',
  projectId: 'p1',
  kind: 'fingerprint',
  caseId: 'case-7',
  resultId: 'res-7',
  category: 'product',
  state: 'open',
  sampleStatus: 'failed',
  sampleMessage: "expected 'OK' got 'CARD_DECLINED'",
  sampleTrace: "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)",
  signature: sigA,
  occurrences: 3,
  firstSeenAt: now - 3600_000,
  lastSeenAt: now - 60_000,
} as SignatureSuggestion

/** the merge-tier suggestion (a candidate defect): the draft editor
 *  never mounts for it (the merge never rewrites matching) */
const sugMerge: SignatureSuggestion = {
  ...sugPlain,
  id: 'sug-m',
  defectId: 'dfc_01AAAAAAAAAAAAAAAAA1',
  confidence: 'medium',
  occurrences: 2,
} as SignatureSuggestion

function env<T>(data: T[], total: number) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

/** the confirm POST's captured body (undefined when it never fired) */
function confirmBody(id: string): { pattern?: { message: string; trace: string } } | undefined {
  const call = apiMock.mock.calls.find(
    ([u, o]) => String(u).endsWith(`/triage/queue/${id}/confirm`) && (o as { method?: string })?.method === 'POST',
  )
  return call ? ((call[1] as { body?: { pattern?: { message: string; trace: string } } }).body) : undefined
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET')
      return Promise.resolve(env([sugPlain, sugMerge], 2))
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env([] as Defect[], 0))
      return Promise.resolve(env(openDefects, 1))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 0))
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    if (/\/triage\/queue\/[\w-]+\/confirm$/.test(path) && method === 'POST')
      return Promise.resolve({
        data: {
          suggestionId: 'sug-p', defectId: 'dfc_01AAAAAAAAAAAAAAAAA1', attached: false,
          defect: { ...openDefects[0], matchSource: 'override', patternOverride: { message: genA.message, trace: '', updatedBy: 'tester', updatedAt: now } },
        },
      })
    if (/\/defects\/[^/]+\/(occurrences|issues|activity)/.test(path) && method === 'GET')
      return Promise.resolve({ data: [], page: { total: 0 } })
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

const mountedWrappers: VueWrapper[] = []
const mountedPinias: Pinia[] = []

afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  for (const p of mountedPinias.splice(0).reverse()) drainToasts(p)
  document.body.innerHTML = ''
  sessionStorage.clear() // the pattern disclosure's session state never leaks
})

async function mountRegistry() {
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  mountedWrappers.push(wrapper)
  await flushPromises()
  await flushPromises()
  return wrapper
}

/** open the suggestion's Signature tab and its DRAFT disclosure */
async function openDraftEditor(wrapper: Awaited<ReturnType<typeof mountRegistry>>, sugId = 'sug-p') {
  await wrapper.find(`[data-suggestion="${sugId}"] .dopen`).trigger('click')
  await flushPromises()
  await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
  await flushPromises()
  const toggle = wrapper.find('[data-testid="suggestion-pattern"] [data-testid="pattern-disclosure-toggle"]')
  if (toggle.exists() && toggle.attributes('aria-expanded') !== 'true') await toggle.trigger('click')
  await flushPromises()
  return toggle
}

describe('the draft editor (the suggestion confirm path: no defect id, preview against the sample, no save)', () => {
  it('mounts on the Signature tab: the generated pair prefills, the save verbs and the server check stay away', async () => {
    const wrapper = await mountRegistry()
    const toggle = await openDraftEditor(wrapper)
    expect(toggle.exists()).toBe(true)
    expect(toggle.text()).toContain('Pattern at confirm')
    // the editor: prefilled from the generated pair (the client port)
    const msg = wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement
    expect(msg.value).toBe(genA.message)
    expect((wrapper.find('[data-testid="pattern-trace-input"]').element as HTMLTextAreaElement).value).toBe(genA.trace)
    // DRAFT LAWS: no save verb, no defect-scoped server check, the
    // rides-confirm note in its place
    expect(wrapper.find('[data-testid="pattern-save"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pattern-check-server"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="draft-pattern-rides-confirm"]').exists()).toBe(true)
    // the scope note carries the draft's own law
    expect(wrapper.find('[data-testid="pattern-scope-note"]').text()).toContain('Draft for the confirm')
    wrapper.unmount()
  })

  it('the browser preview evaluates against the suggestion\'s own sample (one row, no document fetch)', async () => {
    const wrapper = await mountRegistry()
    await openDraftEditor(wrapper)
    // the generated pair matches its own sample: 1 previewed, 1 match
    const preview = wrapper.find('[data-testid="browser-preview"]')
    expect(preview.exists()).toBe(true)
    await new Promise((r) => setTimeout(r, 320)) // the live preview's debounce
    await flushPromises()
    expect(preview.text()).toContain('The suggestion’s sample matches the draft.')
    // no result documents were fetched (the sample IS the corpus)
    expect(apiMock.mock.calls.some(([u]) => /\/results\/[^/]+\/document$/.test(String(u)))).toBe(false)
    wrapper.unmount()
  })

  it('never mounts for the merge tier (the merge never rewrites matching)', async () => {
    const wrapper = await mountRegistry()
    await wrapper.find('[data-suggestion="sug-m"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="suggestion-pattern"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pattern-editor"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('the id chip carries the full id in its hover title (rule 9: the short form stays visible)', async () => {
    const wrapper = await mountRegistry()
    const chip = wrapper.find('[data-defect="dfc_01AAAAAAAAAAAAAAAAA1"] .idc')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('DFC-AAAAAA1') // the last-7 short form stays visible
    expect(chip.attributes('title')).toBe('dfc_01AAAAAAAAAAAAAAAAA1') // the FULL id rides the title
    wrapper.unmount()
  })
})

describe('the confirm carries the edited pattern (the registry strip)', () => {
  /** arm the strip from the detail's Confirm verb (3 occurrences = tiered) */
  async function armStrip(wrapper: Awaited<ReturnType<typeof mountRegistry>>) {
    await wrapper.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    await flushPromises()
    return wrapper.find('[data-testid="queue-confirm-strip"]')
  }

  it('an edited pair rides the confirm request; the strip states it first', async () => {
    const wrapper = await mountRegistry()
    await openDraftEditor(wrapper)
    // the edit: broaden the message side to any "expected ... got" shape
    const msg = wrapper.find('[data-testid="pattern-msg-input"]')
    ;(msg.element as HTMLTextAreaElement).value = '(?i)expected\\s+.*\\s+got'
    await msg.trigger('input')
    await flushPromises()
    const strip = await armStrip(wrapper)
    expect(strip.exists()).toBe(true)
    // the strip names what rides before the verb fires
    expect(wrapper.find('[data-testid="queue-confirm-strip-pattern"]').exists()).toBe(true)
    await wrapper.find('[data-testid="queue-confirm-strip-ok"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const body = confirmBody('sug-p')
    expect(body?.pattern).toEqual({ message: '(?i)expected\\s+.*\\s+got', trace: genA.trace })
    // the created-defect toast (the view transforms in place)
    expect(toastsOf(wrapper).some((t) => t.kind === 'success' && t.text.includes('created'))).toBe(true)
    wrapper.unmount()
  })

  it('an UNedited draft rides nothing: the plain confirm body stays empty (no pattern key)', async () => {
    const wrapper = await mountRegistry()
    await openDraftEditor(wrapper) // open + untouched
    const strip = await armStrip(wrapper)
    expect(strip.exists()).toBe(true)
    expect(wrapper.find('[data-testid="queue-confirm-strip-pattern"]').exists()).toBe(false)
    await wrapper.find('[data-testid="queue-confirm-strip-ok"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const body = confirmBody('sug-p')
    expect(body && 'pattern' in body).toBe(false)
    wrapper.unmount()
  })

  it('an edit that cannot ride refuses: the invalid line shows, the verb disables, nothing posts', async () => {
    const wrapper = await mountRegistry()
    await openDraftEditor(wrapper)
    // a lookahead compiles in JS but RE2 rejects it: the edit cannot ride
    const msg = wrapper.find('[data-testid="pattern-msg-input"]')
    ;(msg.element as HTMLTextAreaElement).value = '(?=expected)'
    await msg.trigger('input')
    await flushPromises()
    await armStrip(wrapper)
    expect(wrapper.find('[data-testid="queue-confirm-strip-pattern-invalid"]').exists()).toBe(true)
    const verb = wrapper.find('[data-testid="queue-confirm-strip-ok"]')
    expect((verb.element as HTMLButtonElement).disabled).toBe(true)
    await verb.trigger('click') // a disabled verb must not post
    await flushPromises()
    expect(confirmBody('sug-p')).toBeUndefined()
    wrapper.unmount()
  })
})

describe('the compact tab (the test view\'s own suggestion detail)', () => {
  const PROJECT = 'demo'
  const result: ResultItem = {
    id: 'ra', caseId: 'case-a', stableKey: 'sk', name: 'test_login', status: 'failed',
    duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
    flaky: false, flakyHint: false, seq: 1, createdAt: 100,
  }

  beforeEach(() => {
    apiMock.mockReset()
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      const method = opts?.method ?? 'GET'
      if (path.includes('/defects') && method === 'GET')
        return Promise.resolve({ data: [], page: { limit: 10, offset: 0, total: 0 } })
      if (path.endsWith('/triage/queue') && method === 'GET') {
        // the plain-create T0 row (one occurrence: the one-click path)
        return Promise.resolve({
          data: [{
            id: 'sug-t0', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-a', resultId: 'ra',
            category: 'product', state: 'open', sampleStatus: 'failed',
            sampleMessage: "expected 'OK' got 'CARD_DECLINED'",
            sampleTrace: "AssertionError: expected 'OK' got 'CARD_DECLINED'",
            signature: sigA, occurrences: 1, firstSeenAt: 1, lastSeenAt: 2,
          }],
        })
      }
      if (path.endsWith('/triage/queue/sug-t0/confirm') && method === 'POST')
        return Promise.resolve({ data: { suggestionId: 'sug-t0', defectId: 'dfc_new', attached: false, defect: defect('dfc_new', 'new defect') } })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
  })

  async function mountTab() {
    const pinia = createPinia()
    mountedPinias.push(pinia)
    setActivePinia(pinia)
    const router = createRouter({ history: createMemoryHistory(), routes })
    const w = mount(ResultDefectsTab, {
      props: { project: PROJECT, testrunId: 'l1', result },
      global: { plugins: [pinia, router] },
    })
    mountedWrappers.push(w)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    return w
  }

  it('the expanded detail mounts the draft editor; the one-click Confirm carries the edit', async () => {
    const w = await mountTab()
    await w.find('[data-testid="result-defects-row-sug-t0"]').trigger('click')
    await flushPromises()
    const editor = w.find('[data-testid="pattern-editor"]')
    expect(editor.exists()).toBe(true)
    expect(w.find('[data-testid="pattern-save"]').exists()).toBe(false)
    // the transient-emit guard: the mount-time emission (if any) is
    // the SETTLED clean state — never the pre-reset empty strings
    // marked invalid (the review fix)
    const editorComp = w.findComponent(PatternEditor)
    const mountEmits = (editorComp.emitted('draft-change') ?? []) as [DraftPatternState][]
    expect(mountEmits.length).toBeLessThanOrEqual(1)
    if (mountEmits.length) {
      expect(mountEmits[0]![0].invalid).toBe(false)
      expect(mountEmits[0]![0].pattern).toBeNull()
    }
    // the edit
    const msg = w.find('[data-testid="pattern-msg-input"]')
    ;(msg.element as HTMLTextAreaElement).value = '(?i)expected\\s+ok'
    await msg.trigger('input')
    await flushPromises()
    expect(editorComp.emitted('draft-change')).toBeTruthy()
    await w.find('[data-testid="result-defects-confirm"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const call = apiMock.mock.calls.find(
      ([u, o]) => String(u).endsWith('/triage/queue/sug-t0/confirm') && (o as { method?: string })?.method === 'POST',
    )
    expect(call).toBeTruthy()
    expect((call![1] as { body?: unknown }).body).toEqual({
      pattern: { message: '(?i)expected\\s+ok', trace: genA.trace },
    })
    w.unmount()
  })

  it('a MULTI-occurrence suggestion never offers the draft here: the editor stays away and Confirm routes to the registry (the review MUST: the edit can never be dropped silently)', async () => {
    // override the queue feed: the SAME plain-create shape, 3 occurrences
    const baseImpl = apiMock.getMockImplementation()
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/triage/queue') && (opts?.method ?? 'GET') === 'GET') {
        return Promise.resolve({
          data: [{
            id: 'sug-t3', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-a', resultId: 'ra',
            category: 'product', state: 'open', sampleStatus: 'failed',
            sampleMessage: "expected 'OK' got 'CARD_DECLINED'",
            sampleTrace: "AssertionError: expected 'OK' got 'CARD_DECLINED'",
            signature: sigA, occurrences: 3, firstSeenAt: 1, lastSeenAt: 2,
          }],
        })
      }
      return baseImpl!(path, opts)
    })
    const w = await mountTab()
    await w.find('[data-testid="result-defects-row-sug-t3"]').trigger('click')
    await flushPromises()
    // the editor is ABSENT: this row's Confirm routes to the registry,
    // so a local draft could only be lost (the strip path edits on the
    // registry's own Signature tab instead)
    expect(w.find('[data-testid="pattern-editor"]').exists()).toBe(false)
    expect(w.find('[data-testid="pattern-msg-input"]').exists()).toBe(false)
    // the hint carries the user to where the draft lives
    const confirm = w.find('[data-testid="result-defects-confirm"]')
    expect(confirm.attributes('title')).toContain('Open the registry')
    expect(confirm.attributes('title')).toContain('edits the pattern')
    await confirm.trigger('click')
    await flushPromises()
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'defects', query: expect.objectContaining({ s: 'sug-t3' }) }),
    )
    // and nothing confirmed from here
    expect(
      apiMock.mock.calls.some(([u, o]) => String(u).includes('/confirm') && (o as { method?: string })?.method === 'POST'),
    ).toBe(false)
    w.unmount()
  })

  it('an edit that cannot ride disables the Confirm verb (nothing posts)', async () => {
    const w = await mountTab()
    await w.find('[data-testid="result-defects-row-sug-t0"]').trigger('click')
    await flushPromises()
    const msg = w.find('[data-testid="pattern-msg-input"]')
    ;(msg.element as HTMLTextAreaElement).value = '(?=broken'
    await msg.trigger('input')
    await flushPromises()
    const confirm = w.find('[data-testid="result-defects-confirm"]')
    expect((confirm.element as HTMLButtonElement).disabled).toBe(true)
    expect(confirm.attributes('title')).toContain('cannot ride')
    await confirm.trigger('click')
    await flushPromises()
    expect(
      apiMock.mock.calls.some(([u, o]) => String(u).includes('/confirm') && (o as { method?: string })?.method === 'POST'),
    ).toBe(false)
    w.unmount()
  })
})
