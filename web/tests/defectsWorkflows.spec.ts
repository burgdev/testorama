/**
 * Component tests for the S2 workflow layer (openspec
 * add-defect-view-refactoring §1/§2.5, slice S2):
 * - the T1 engine: optimistic apply + 6 s hold; Undo sends NOTHING (a
 *   true undo, never a reverse transition); the hold flushes exactly
 *   once; a second T1 flushes the first; route leave flushes;
 * - the StateStepper: only allowed transitions render (the machine's
 *   409 is impossible from the UI), the three bands, the regressed
 *   glyph on system reopens;
 * - every T2 strip's EXACT copy from design §1.3 (verify-skip #6,
 *   reopen #7, invalidate #8, confirm-as-new #1, merge #2, dismiss #3,
 *   mute #17, split #13);
 * - the §2.5 keyboard map (registry j/k/Enter/x/Shift+X//, lanes
 *   g d/g q/g m, z undo, ? cheat sheet, detail a/f/v/i/m/e/r, the S3
 *   occurrence-key hints; inert in inputs).
 */
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { nextTick } from 'vue'
import { NSelect } from 'naive-ui'
import DefectsView from '@/views/DefectsView.vue'
import { useToastStore, type Toast } from '@/stores/toast'
import type { CaseItem, Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { DEFECTS_KEY_ROWS } from '@/components/defects/keymap'
import { drainToasts, piniaOf, toastsOf, waitForFact } from './helpers/stableFact'
import { createTrackedMount } from './helpers/trackedMount'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()), // the real buildUrl rides the report cache
  api: (...a: unknown[]) => apiMock(...a),
}))

// the shared router stubs (mutable so tests can assert push/replace)
const routerPush = vi.fn()
const routerReplace = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { spaceId: 'general', project: 'p1' }, query: {} }),
  useRouter: () => ({ push: routerPush, replace: routerReplace }),
  // onBeforeRouteLeave deliberately ABSENT: the engine must skip the
  // guard gracefully under stubbed routers
}))

const now = Date.now()

function defect(id: string, title: string, state: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
    ...over,
  } as SignatureDefect
}

const openDefects: SignatureDefect[] = [
  defect('d1', 'login 500s', 'new'),
  defect('d2', 'checkout flake', 'known'),
  // known AGAIN after a system recurrence reopen: once fixed, never
  // human-pinned — the §1.3 #7 regressed glyph condition
  defect('d6', 'payment timeout', 'known', { fixedAt: now - 50_000 }),
]
const closedDefects = [
  defect('d3', 'old ssl issue', 'fixed'),
  defect('d4', 'null deref', 'verified'),
  defect('d5', 'timeout storm', 'invalid'),
]

const suggestions: SignatureSuggestion[] = [
  {
    id: 'sug-1',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'case-1',
    resultId: 'res-1',
    category: 'assert',
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: 'expected 200, got 500',
    occurrences: 3,
    firstSeenAt: now - 3600_000,
    lastSeenAt: now - 60_000,
  } as SignatureSuggestion,
  {
    id: 'sug-2',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'case-2',
    resultId: 'res-2',
    category: 'infra',
    state: 'open',
    sampleStatus: 'broken',
    sampleMessage: 'conn refused',
    occurrences: 1,
    firstSeenAt: now - 7200_000,
    lastSeenAt: now - 30_000,
  } as SignatureSuggestion,
  {
    id: 'sug-m',
    projectId: 'p1',
    kind: 'fingerprint',
    defectId: 'd1',
    caseId: 'case-9',
    resultId: 'r2',
    category: 'product',
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: "expected 'OK' got 'CARD_DECLINED'",
    sampleTrace: "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at OtherTests.regression (other.spec.ts:9)",
    confidence: 'medium',
    occurrences: 2,
    firstSeenAt: now - 3600_000,
    lastSeenAt: now - 60_000,
  } as SignatureSuggestion,
]

const links = [
  { caseId: 'case-1', fullName: 'Login flow', createdAt: now },
  { caseId: 'case-2', fullName: 'Payments flow', createdAt: now },
]

/** the defect-driven mutes: what a closing move lifts */
const detailMutes: Mute[] = [
  { id: 'mu1', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'Known defect: login 500s', createdBy: 'system', createdAt: now },
  { id: 'mu2', projectId: 'p1', caseId: 'case-2', caseName: 'Payments flow', reason: 'Known defect: login 500s', createdBy: 'system', createdAt: now },
]

const casesPage: CaseItem[] = [
  { id: 'case-9', stableKey: 'sk9', keyKind: 'sk', fullName: 'Checkout test', firstSeen: now - 999_999, runs: 4, flaky: false, muted: false },
  { id: 'case-7', stableKey: 'sk7', keyKind: 'sk', fullName: 'Search test', firstSeen: now - 999_999, runs: 2, flaky: false, muted: false },
] as CaseItem[]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

function detailBody(d: SignatureDefect, mutes: Mute[] = []) {
  return {
    data: {
      defect: d,
      links: links.map((l) => ({ ...l })),
      occurrences: [
        { resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 },
        { resultId: 'r2', caseId: 'case-2', testrunId: 'run-2', status: 'failed', createdAt: now - 10_000 },
      ],
      mutes,
      resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
    },
  }
}

let transitionCalls = 0
/** the failed-flush test flips this: the engine must roll back */
let failTransition = false

beforeEach(() => {
  transitionCalls = 0
  failTransition = false
  vi.useRealTimers() // files sharing a worker may leave fake timers on
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET') {
      // fix-suggestion-lifecycle S3: the dismissed feed is its own ask
      if (state === 'dismissed') return Promise.resolve(env([] as SignatureSuggestion[], 0))
      return Promise.resolve(env(suggestions, 3))
    }
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(closedDefects.map((x) => ({ ...x })), 3))
      return Promise.resolve(env(openDefects.map((x) => ({ ...x })), 3))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 0))
    if (/\/defects\/d\d+\/timeline$/.test(path) && method === 'GET')
      // the hit/miss dots' feed (server order: newest first): a green
      // run, then two failing ones
      return Promise.resolve({
        data: [
          { testrunId: 'run-3', runTitle: 'nightly #3', branch: 'main', at: now - 10_000, occurrences: 0, evidence: true },
          { testrunId: 'run-2', runTitle: 'nightly #2', branch: 'main', at: now - 200_000, occurrences: 2, evidence: false },
          { testrunId: 'run-1', runTitle: 'nightly #1', branch: 'main', at: now - 300_000, occurrences: 1, evidence: false },
        ],
      })
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
      const id = path.split('/').pop()!
      const every = [...openDefects, ...closedDefects]
      const d = every.find((x) => x.id === id) ?? every[0]!
      return Promise.resolve(detailBody({ ...d }, id === 'd1' ? detailMutes.map((m) => ({ ...m })) : []))
    }
    if (path.endsWith('/transition') && method === 'POST') {
      transitionCalls++
      if (failTransition) return Promise.reject(new Error('server rejected the move'))
      return Promise.resolve({ data: defect('d1', 'login 500s', 'known') })
    }
    if (path.endsWith('/defects/bulk') && method === 'POST')
      return Promise.resolve({ data: { applied: 2, failed: 0 } })
    if (path.endsWith('/triage/queue/bulk') && method === 'POST')
      return Promise.resolve({ data: { confirmed: 2, dismissed: 0, failed: 0 } })
    if (/\/triage\/queue\/[^/]+\/(confirm|dismiss)$/.test(path) && method === 'POST') {
      const id = path.split('/').slice(-2, -1)[0]!
      if (id === 'sug-m')
        return Promise.resolve({ data: { suggestionId: id, defectId: 'd1', attached: true, defect: { ...openDefects[0]! } } })
      return Promise.resolve({
        data: { suggestionId: id, defectId: 'd9', attached: false, defect: defect('d9', 'expected 200, got 500', 'known') },
      })
    }
    if (/\/defects\/d\d+\/links$/.test(path) && method === 'POST')
      return Promise.resolve({ data: openDefects[0] })
    if (/\/defects\/d\d+\/links\//.test(path) && method === 'DELETE')
      return Promise.resolve(undefined)
    if (path.endsWith('/mutes') && method === 'POST') return Promise.resolve({ data: {} })
    if (/\/defects\/d\d+\/pattern\/preview$/.test(path) && method === 'POST')
      return Promise.resolve({
        data: {
          message: '',
          trace: '',
          wouldDetach: { count: 1, sampleRids: ['r2'] },
          wouldAbsorb: { count: 0, sampleRids: [] },
          wouldAlsoMatch: { count: 0, sampleRids: [], defects: 0 },
        },
      })
    // the customs world (add-custom-patterns): the tier-0 rows the
    // editor loads and saves through
    if (path.endsWith('/custom-patterns') && method === 'GET')
      return Promise.resolve({ data: [] })
    if (path.endsWith('/custom-patterns/preview') && method === 'POST')
      return Promise.resolve({
        data: {
          messageRe: '', traceRe: '', total: 40, matched: 2, unowned: 2, owned: 0,
          percent: 5, needsConfirm: false, sampleRids: [], historicalMatchCount: 0,
        },
      })
    if (path.endsWith('/custom-patterns') && method === 'POST')
      return Promise.resolve({
        data: {
          id: 'pat_1', projectId: 'p1', messageRe: '', traceRe: '', targetDefectId: 'd1',
          priority: 0, mode: 'replace', autoMerge: true, standalone: false, matchCount: 0,
          createdBy: 'tester', createdAt: now, updatedAt: now, active: true,
        },
      })
    if (/\/custom-patterns\/pat_\w+$/.test(path) && method === 'PATCH')
      return Promise.resolve({
        data: {
          id: 'pat_1', projectId: 'p1', messageRe: '', traceRe: '', targetDefectId: 'd1',
          priority: 0, mode: 'replace', autoMerge: true, standalone: false, matchCount: 0,
          createdBy: 'tester', createdAt: now, updatedAt: now, active: true,
        },
      })
    if (/\/custom-patterns\/pat_\w+$/.test(path) && method === 'DELETE')
      return Promise.resolve(undefined)
    if (/\/custom-patterns\/pat_\w+\/backfill$/.test(path))
      return Promise.resolve({ data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } })
    if (/\/defects\/d\d+\/pattern$/.test(path) && method === 'PUT')
      return Promise.resolve({ data: { detached: 1, absorbed: 0, attached: 0 } })
    if (path.endsWith('/testcases') && method === 'GET') return Promise.resolve(env(casesPage))
    if (path.includes('/testcases/') && path.endsWith('/results')) return Promise.resolve(env([]))
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({ error: { message: 'expected 200, got 500', trace: 'at app.ts:42' } })
    if (/\/testruns\/run-\d$/.test(path) && method === 'GET')
      return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(opts?.params ?? {})}`))
  })
})

const mountedPinias: Pinia[] = []

// Vitest runs afterEach hooks in LIFO (stack) order:
//   1. createTrackedMount unmounts any tracked wrapper not already unmounted
//      and asserts openLayers() is empty;
//   2. drainToasts cancels every pending toast auto-dismissal timeout for
//      every Pinia created in the cell (manually-unmounted and auto-unmounted
//      alike) while the cell's real or fake clock is still active;
//   3. body wipe, vi.useRealTimers(), and sessionStorage.clear() run last.
afterEach(() => {
  document.body.innerHTML = ''
  vi.useRealTimers()
  // the pattern disclosure persists per session (Q4): never leak the
  // open state into the next test
  sessionStorage.clear()
})

afterEach(() => {
  for (const p of mountedPinias.splice(0)) drainToasts(p)
})

const mount = createTrackedMount()

async function mountDefects() {
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' }, NSelect },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

async function key(k: string, target: EventTarget | null = window) {
  ;(target ?? window).dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true }))
  await nextTick()
  await nextTick()
}

/** wait out a TorDialog/TorPopover exit fade (the layer pops at its
 *  end — S4: the help sheet + composer are TorDialogs now) */
async function settle(ms = 170): Promise<void> {
  await new Promise((r) => setTimeout(r, ms))
}

/** the help sheet lives in its LAYER CONTAINER at body level (TorDialog
 *  teleports out of the wrapper tree) — find it on the document */
function helpEl(): HTMLElement | null {
  return document.querySelector<HTMLElement>('[data-testid="keyboard-help"]')
}

function toastWith(wrapper: VueWrapper, pred: (t: Toast) => boolean): Toast | undefined {
  return toastsOf(wrapper).find(pred)
}

async function openDetail(wrapper: Awaited<ReturnType<typeof mountDefects>>, id = 'd1') {
  await wrapper.find(`[data-defect="${id}"] .dopen`).trigger('click')
  await flushPromises()
}

describe('the T1 engine (deferred commit + true Undo)', () => {
  it('applies optimistically, holds the request, and Undo sends NOTHING', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    // Acknowledge (§1.3 #4, T1): optimistic + toast, nothing on the wire.
    // After the redesign (A4) the action row's primary button owns the
    // transition; the pill renders the plain word (V3 §3.2)
    await wrapper.find('[data-testid="action-known"]').trigger('click')
    await flushPromises()
    expect(transitionCalls).toBe(0)
    expect(wrapper.find('[data-testid="defect-view"] [data-testid="state-pill"]').attributes('data-state')).toBe('known')
    const t = toastWith(wrapper, (x) => x.text === '"login 500s" acknowledged.')
    expect(t).toBeTruthy()
    expect(t!.action?.label).toBe('Undo')
    // Undo: reverts local state, and after the whole hold window the
    // wire stayed silent (the apiMock answer is a hard failure)
    useToastStore(piniaOf(wrapper)).runAction(t!.id)
    await flushPromises()
    expect(wrapper.find('[data-testid="defect-view"] [data-testid="state-pill"]').attributes('data-state')).toBe('new')
    await vi.advanceTimersByTimeAsync(30_000)
    await flushPromises()
    expect(transitionCalls).toBe(0)
    expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/transition'))).toBe(false)
    wrapper.unmount()
  })

  it('flushes exactly once when the 6 s hold expires', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await wrapper.find('[data-testid="action-known"]').trigger('click')
    await vi.advanceTimersByTimeAsync(6100)
    await flushPromises()
    expect(transitionCalls).toBe(1)
    // a stale Undo toast click after the flush is a harmless no-op
    await vi.advanceTimersByTimeAsync(30_000)
    await flushPromises()
    expect(transitionCalls).toBe(1)
    wrapper.unmount()
  })

  it('a FAILED flush rolls the optimistic state back and toasts (fix 1)', async () => {
    vi.useFakeTimers()
    failTransition = true
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await wrapper.find('[data-testid="action-known"]').trigger('click')
    // optimistic: the pill reads Open before the wire answers
    expect(wrapper.find('[data-testid="defect-view"] [data-testid="state-pill"]').attributes('data-state')).toBe('known')
    await vi.advanceTimersByTimeAsync(6100)
    await flushPromises()
    // the server rejected it: the UI never shows the rejected state
    expect(transitionCalls).toBe(1)
    expect(wrapper.find('[data-testid="defect-view"] [data-testid="state-pill"]').attributes('data-state')).toBe('new')
    expect(
      toastWith(wrapper, (x) => x.kind === 'error' && x.text.includes('acknowledged failed')),
    ).toBeTruthy()
    wrapper.unmount()
  })

  it('unmount never drops a pending T1: back-to-back actions both send (fix 2)', async () => {
    vi.useFakeTimers()
    const fetchSpy = vi.spyOn(window, 'fetch')
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await key('a') // T1 1: acknowledge (new -> known, optimistic)
    await key('f') // T1 2: mark fixed — queues T1 1 on the send chain
    await flushPromises()
    // T1 1 already left through the chain (the api mock answers it)
    expect(transitionCalls).toBe(1)
    // unmount before T1 2's hold expires: it leaves as a CHAINED
    // keepalive send, never discarded
    wrapper.unmount()
    await flushPromises() // the chain's microtask runs the keepalive
    // S4: the live layer's SSE connection also rides window.fetch —
    // count the TRANSITION sends, not every fetch on the page
    const sends = fetchSpy.mock.calls.filter(([u]) => String(u).includes('/defects/d1/transition'))
    expect(sends).toHaveLength(1)
    const [, init] = sends[0]! as [string, RequestInit]
    expect(init.method).toBe('POST')
    expect(init.keepalive).toBe(true)
    // credentials: 'include' — the pagehide lifeboat must carry the
    // __Host-session cookie in the same-site split too (default
    // 'same-origin' mode drops it once apiBase() is cross-origin, and
    // the deferred commit is silently lost)
    expect(init.credentials).toBe('include')
    fetchSpy.mockRestore()
    await flushPromises()
    expect(transitionCalls).toBe(1) // T1 1 exactly once; T1 2 rode the keepalive
  })

  it('the unmount keepalive NEVER overtakes the in-flight chain send (final round)', async () => {
    vi.useFakeTimers()
    // the wire, in order: the ack's api hit must precede the keepalive
    const wire: string[] = []
    let releaseAck: (() => void) | null = null
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      const state = opts?.params?.state
      if (path.endsWith('/transition') && method === 'POST') {
        transitionCalls++
        wire.push('api:/defects/d1/transition')
        // HOLD the ack in flight: the keepalive must wait behind it
        return new Promise((res) => {
          releaseAck = () => res({ data: defect('d1', 'login 500s', 'known') })
        })
      }
    if (path.endsWith('/triage/queue') && method === 'GET') {
        // fix-suggestion-lifecycle S3: the dismissed feed is its own ask
        if (state === 'dismissed') return Promise.resolve(env([] as SignatureSuggestion[], 0))
        return Promise.resolve(env(suggestions, 3))
      }
      if (path.endsWith('/defects') && method === 'GET') {
        if (state === 'closed') return Promise.resolve(env(closedDefects.map((x) => ({ ...x })), 3))
        return Promise.resolve(env(openDefects.map((x) => ({ ...x })), 3))
      }
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 0))
      if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
        const id = path.split('/').pop()!
        const every = [...openDefects, ...closedDefects]
        const d = every.find((x) => x.id === id) ?? every[0]!
        return Promise.resolve(detailBody({ ...d }, []))
      }
      if (/\/testruns\/run-\d$/.test(path) && method === 'GET')
        return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const fetchSpy = vi
      .spyOn(window, 'fetch')
      .mockImplementation((input: RequestInfo | URL) => {
        // S4: the live layer's SSE connection also rides window.fetch —
        // the wire records the ACTION sends, never the event stream
        if (!String(input).includes('/api/v1/events')) wire.push(`fetch:${String(input)}`)
        return Promise.resolve(new Response(null, { status: 204 }))
      })
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await key('a') // ack: queued on the chain, HELD in flight
    await key('f') // mark fixed: pending; the ack is mid-send
    await flushPromises()
    expect(transitionCalls).toBe(1)
    wrapper.unmount() // the keepalive for mark fixed must QUEUE, not fire
    await flushPromises()
    expect(wire).toEqual(['api:/defects/d1/transition']) // ordering held
    // no ACTION fetch left the page (the live layer's event stream is
    // not an action send)
    expect(fetchSpy.mock.calls.filter(([u]) => !String(u).includes('/api/v1/events'))).toHaveLength(0)
    // release the ack: only now does the keepalive leave, behind it
    releaseAck!()
    await flushPromises()
    expect(wire).toEqual(['api:/defects/d1/transition', expect.stringContaining('fetch:')])
    const keepaliveUrl = wire[1]!
    expect(keepaliveUrl).toContain('/defects/d1/transition')
    fetchSpy.mockRestore()
  })

  it('a second T1 action flushes the first (the §1.2 law)', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await wrapper.find('[data-testid="action-known"]').trigger('click')
    await vi.advanceTimersByTimeAsync(2000) // inside the hold window
    // a link-case T1 starts: the transition must flush NOW (the cases
    // tab hosts the link UI after the redesign)
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    await wrapper.find('[data-testid="link-case-open"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="link-case-case-9"]').trigger('click')
    await flushPromises()
    expect(transitionCalls).toBe(1)
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/links') && (c[1] as { method?: string }).method === 'POST')).toBe(false)
    // …and the link itself still holds
    await vi.advanceTimersByTimeAsync(6100)
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/links') && (c[1] as { method?: string }).method === 'POST')).toBe(true)
    wrapper.unmount()
  })
})

describe('the V3 state presentation (§3): the pill, the next-step sentence, the path popover', () => {
  it('the pill carries the plain word per state; the wire words never render', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1') // new
    const bar = wrapper.find('[data-testid="defect-view"]')
    const pillOf = () => bar.find('[data-testid="state-pill"]')
    expect(pillOf().attributes('data-state')).toBe('new')
    expect(pillOf().text()).toBe('New')
    expect(bar.text()).not.toMatch(/\b(known|verified|invalid)\b/)
    await wrapper.find('[data-testid="status-closed"]').trigger('click')
    await flushPromises()
    for (const [id, word] of [
      ['d3', 'Fixed, verifying'],
      ['d4', 'Closed: fixed'],
      ['d5', 'Closed: not a defect'],
    ] as const) {
      await openDetail(wrapper, id)
      expect(pillOf().attributes('data-state')).toBe(id === 'd3' ? 'fixed' : id === 'd4' ? 'verified' : 'invalid')
      expect(pillOf().text()).toBe(word)
    }
    wrapper.unmount()
  })

  it('the next-step sentence: plain words, keyed off the policy and the timeline', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1') // new: found, untriaged
    let next = wrapper.find('[data-testid="defect-next-step"]')
    // the fixture is module-scoped (now - 100s): under a loaded suite
    // the minute rolls 1m -> 2m between fixture and assert, so the
    // SENTENCE contract pins the words and tolerates the rolled minute
    expect(next.text()).toMatch(/^Found \d+m ago\. Nobody has triaged it yet\.$/)
    await openDetail(wrapper, 'd2') // known
    next = wrapper.find('[data-testid="defect-next-step"]')
    expect(next.text()).toMatch(/^Open since \d+m ago\. Mark it fixed when a fix ships\.$/)
    // no regressed marker on a plain known defect
    expect(next.find('.regressed-mark').exists()).toBe(false)
    wrapper.unmount()
  })

  it('the regressed marker rides the sentence (system reopen: known, once fixed, never pinned)', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd6') // known + fixedAt, no verifyExempt
    const next = wrapper.find('[data-testid="defect-next-step"]')
    expect(next.find('.regressed-mark').exists()).toBe(true)
    expect(next.text()).toContain('Reopened by a new failure.')
    wrapper.unmount()
  })

  it('the info line: the pill first, the last-10 hit/miss dots, every number links its tab', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1')
    const info = wrapper.find('[data-testid="defect-view"] .dhead-info[data-testid="tor-meta"]')
    // the pill leads the line
    expect(info.find('[data-testid="state-pill"]').exists()).toBe(true)
    // the timeline feed renders as dots (oldest to newest), every dot
    // an anchor to its run report with an accessible name
    const dots = info.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    expect(dots.length).toBe(3)
    for (const d of dots) expect(d.attributes('aria-label')).toBeTruthy()
    // the hit/miss tones: two failed hits, then the green miss (the
    // newest is current)
    expect(dots[0]!.find('.info-history-dot').classes()).toContain('hist-status-failed')
    expect(dots[2]!.find('.info-history-dot').classes()).toContain('hist-status-passed')
    expect(dots[2]!.classes()).toContain('current')
    expect(dots[0]!.attributes('aria-label')).toContain('1 failure of this defect')
    expect(dots[2]!.attributes('aria-label')).toContain('no failure, a linked case passed')
    // the counts: occurrences link Test runs, cases link Test cases
    expect(info.find('[data-testid="facts-open-testruns"]').text()).toBe('4×')
    expect(info.find('[data-testid="facts-open-testcases"]').text()).toBe('2 test cases')
    wrapper.unmount()
  })

  it('the path popover: the 4-node track, You are here, a consequence per move, arrows + Enter', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd2') // known
    const view = wrapper.find('[data-testid="defect-view"]')
    // open the popover
    await view.find('[data-testid="change-state-menu"] summary').trigger('click')
    const pop = view.find('.state-pop')
    expect(pop.attributes('role')).toBe('menu')
    // the track: four sequential nodes + the exit branch below, never a
    // fifth step; the current node is marked and captioned
    const track = pop.find('[data-testid="lifecycle-track"]')
    expect(track.findAll('.ltrack-row .ltrack-node').map((n) => n.text())).toEqual([
      'New',
      'Open',
      'Fixed, verifying',
      'Closed: fixed',
    ])
    expect(track.find('[data-node="known"]').classes()).toContain('current')
    expect(track.find('[data-testid="lifecycle-you-are-here"]').text()).toContain('You are here: Open')
    expect(track.find('.ltrack-exit [data-node="invalid"]').exists()).toBe(true)
    // the destinations: role=menuitem, each with its consequence line
    const items = pop.findAll('[data-testid^="action-"]')
    expect(items.map((b) => b.attributes('role'))).toEqual(['menuitem', 'menuitem'])
    for (const b of items) {
      expect(b.attributes('aria-describedby')).toBeTruthy()
      expect(pop.find(`#${b.attributes('aria-describedby')}`).text().length).toBeGreaterThan(0)
    }
    // arrow keys rove the menuitems; Enter arms the focused one (jsdom
    // does not synthesize the button's native Enter activation, so the
    // roved item's click stands in for it)
    ;(items[1]!.element as HTMLButtonElement).focus()
    await pop.trigger('keydown', { key: 'ArrowUp' })
    expect(document.activeElement).toBe(items[0]!.element)
    await items[0]!.trigger('click')
    await flushPromises()
    // every popover destination is a T2 move (the primary verb owns
    // T1): the strip arms with its consequence, nothing sends yet
    expect(view.find('[data-testid="verify-skip-strip"]').exists()).toBe(true)
    expect(transitionCalls).toBe(0)
    wrapper.unmount()
  })

  it('the aria-live region announces a fired state change with the Undo window', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd2') // known -> fixed
    await wrapper.find('[data-testid="action-fixed"]').trigger('click')
    const live = wrapper.find('[data-testid="defect-live"]')
    expect(live.attributes('aria-live')).toBe('polite')
    expect(live.text()).toBe('Marked fixed. Closes after 3 green runs in a row. Undo available for 6 seconds.')
    wrapper.unmount()
  })

  it('the Overview rail carries the read-only Lifecycle track', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1')
    const rail = wrapper.find('[data-testid="defect-view"] .ov-lifecycle')
    expect(rail.exists()).toBe(true)
    // the section is a TorSection (D7, the fix round): ONE heading case,
    // the primitive's h3; the hand h2 is gone
    expect(rail.element.tagName).toBe('SECTION')
    expect(rail.classes()).toContain('tor-section')
    expect(rail.find('h3.tor-section-title').text()).toBe('Lifecycle')
    expect(rail.find('h2').exists()).toBe(false)
    expect(rail.attributes('aria-labelledby')).toBe(rail.find('h3').attributes('id'))
    expect(rail.find('[data-testid="lifecycle-track"]').exists()).toBe(true)
    // read-only: no control ever renders inside it
    expect(rail.findAll('button, a, [role="button"]').length).toBe(0)
    wrapper.unmount()
  })

  it('the action row keeps one primary per state (V3 §3.2 verbs)', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1') // new
    let bar = wrapper.find('[data-testid="defect-view"]')
    // the primary is the canonical forward move (Acknowledge from new)
    expect(bar.find('button[data-testid="action-known"]').text()).toContain('Acknowledge')
    // fixed is unreachable from new: absent everywhere, never greyed
    expect(bar.find('[data-testid="action-fixed"]').exists()).toBe(false)
    // the popover holds the remaining allowed moves
    expect(bar.find('[data-testid="change-state-menu"] [data-testid="action-verified"]').exists()).toBe(true)
    expect(bar.find('[data-testid="change-state-menu"] [data-testid="action-invalid"]').exists()).toBe(true)
    await openDetail(wrapper, 'd2') // known
    bar = wrapper.find('[data-testid="defect-view"]')
    expect(bar.find('button[data-testid="action-fixed"]').text()).toContain('Mark fixed')
    wrapper.unmount()
  })
})

describe('the T2 strips (exact §1.3 copy, the V3 words)', () => {
  it('#6 close-as-fixed-now from new: skips verification, mutes lift, reopens on return', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1')
    await wrapper.find('[data-testid="action-verified"]').trigger('click')
    const strip = wrapper.find('[data-testid="verify-skip-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Close without a fix: verification is skipped, the defect closes now and its 2 mutes lift.')
    expect(strip.text()).toContain('If this failure returns, the defect reopens automatically.')
    expect(strip.find('[data-testid="verify-skip-confirm"]').text()).toBe('Close "login 500s" as fixed')
    // nothing sends before the confirm
    expect(transitionCalls).toBe(0)
    await wrapper.find('[data-testid="verify-skip-confirm"]').trigger('click')
    await flushPromises()
    expect(transitionCalls).toBe(1)
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/transition'))!
    expect(call[1]).toMatchObject({ method: 'POST', body: { to: 'verified' } })
    // the aria-live announcement carries the new words (T2: no undo note)
    expect(wrapper.find('[data-testid="defect-live"]').text()).toBe(
      'Closed as fixed now, skipping verification. Mutes lift.',
    )
    wrapper.unmount()
  })

  it('#7 reopen states the exemption pin', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-testid="status-closed"]').trigger('click')
    await flushPromises()
    await openDetail(wrapper, 'd3') // fixed
    await wrapper.find('[data-testid="action-known"]').trigger('click')
    const strip = wrapper.find('[data-testid="reopen-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain(
      'Reopen "old ssl issue". Automatic verification turns off for this defect until someone verifies or invalidates it.',
    )
    expect(strip.find('[data-testid="reopen-confirm"]').text()).toBe('Reopen')
    await wrapper.find('[data-testid="reopen-confirm"]').trigger('click')
    await flushPromises()
    expect(transitionCalls).toBe(1)
    wrapper.unmount()
  })

  it('#8 close as not a defect: occurrences stay, reopen restores it as new', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd2') // known, 0 mutes in its detail mock
    await wrapper.find('[data-testid="action-invalid"]').trigger('click')
    const strip = wrapper.find('[data-testid="invalidate-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain(
      'Close "checkout flake" as not a defect. It stops matching failures and its mutes lift.',
    )
    expect(strip.text()).toContain('Its 4 occurrences stay in history. Reopen restores it as new.')
    expect(strip.find('[data-testid="invalidate-confirm"]').text()).toBe('Close as not a defect')
    await wrapper.find('[data-testid="invalidate-confirm"]').trigger('click')
    await flushPromises()
    expect(transitionCalls).toBe(1)
    wrapper.unmount()
  })

  it('#1 confirm-as-new: T2 over one occurrence, T0 at one', async () => {
    const wrapper = await mountDefects()
    // U1: the queue rows live in the merged registry — selecting one
    // opens its detail (the primary verb is Confirm, U2)
    await wrapper.find('[data-suggestion="sug-1"] .dopen').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="defect-view"][data-kind="suggestion"]').exists()).toBe(true)
    // sug-1 has 3 occurrences: the strip carries the §1.3 #1 copy
    await wrapper.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    const strip = wrapper.find('[data-testid="queue-confirm-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Create defect "expected 200, got 500" from this failure shape.')
    expect(strip.text()).toContain('• 3 failures attach now.')
    expect(strip.text()).toContain('• Future failures with the same signature attach automatically and skip triage.')
    await wrapper.find('[data-testid="queue-confirm-strip-ok"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/triage/queue/sug-1/confirm'))).toBe(true)
    // Q9: the open view transforms in place — NO Open action rides the
    // toast, and the attached count is stated
    // the toast is a fact the component publishes after the POST resolved:
    // awaited (the stable-fact shape), never read at an instant (the
    // instant read flaked under load in this lane's continuation run)
    await waitForFact('the "created. 3 failures attached." toast in the store', () => {
      const t = toastWith(wrapper, (x) => x.text.startsWith('Defect "expected 200, got 500" created.'))
      expect(t?.text).toBe('Defect "expected 200, got 500" created. 3 failures attached.')
      expect(t?.action?.label).toBeUndefined()
    })
    // sug-2 has ONE occurrence: T0, immediate, no strip — since V3-A
    // the row button is gone and the `c` KEY fires it straight from
    // the cursor (focusing a row sets the cursor; c confirms)
    await wrapper.find('[data-suggestion="sug-2"] .dopen').trigger('focus')
    await key('c')
    await flushPromises()
    expect(wrapper.find('[data-testid="queue-confirm-strip"]').exists()).toBe(false)
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/triage/queue/sug-2/confirm'))).toBe(true)
    wrapper.unmount()
  })

  it('#2 merge: the old callout became the strip; the toast offers Broaden pattern', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-suggestion="sug-m"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    const strip = wrapper.find('[data-testid="queue-merge-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Attach this failure to "login 500s" and link case case-9.')
    expect(strip.text()).toContain(
      "• The defect's pattern does not change: the next failure of this shape arrives as a suggestion again.",
    )
    expect(strip.text()).toContain('• To make this permanent, broaden the pattern on the defect.')
    await wrapper.find('[data-testid="queue-merge-strip-ok"]').trigger('click')
    await flushPromises()
    // the stable-fact wait (openspec fix-web-red-set, design 2; this site
    // is the named sites' twin and flaked in lane H's whole-slice gate
    // twice under load, defectsWorkflows.spec.ts:769 before the edit):
    // the toast is read through the mount's own Pinia once the component
    // published it, never at an instant behind one flush
    const attachedToasts = () => toastsOf(wrapper).filter((x) => x.text.startsWith('Attached to "login 500s"'))
    await waitForFact('the toast Attached to "login 500s" carrying the Broaden pattern action', () => {
      expect(attachedToasts().map((x) => x.action?.label)).toEqual(['Broaden pattern'])
    })
    wrapper.unmount()
  })

  it('#3 dismiss: the ask (scope + resurface + note riding the POST)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-suggestion="sug-1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="triage-dismiss"]').trigger('click')
    await flushPromises()
    // fix-suggestion-lifecycle S3: the one-shot strip became the ASK
    // (the registry has no run context: the future answers only)
    const strip = wrapper.find('[data-testid="dismiss-ask-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.find('[data-testid="dismiss-ask-mode-run"]').exists()).toBe(false)
    expect(strip.text()).toContain('The 3 failures stay unassigned.')
    expect(strip.text()).toContain('never a new suggestion')
    expect(strip.text()).toContain('Dismissed filter in Defects')
    await wrapper.find('[data-testid="dismiss-ask-note"]').setValue('flaky infra blip')
    await wrapper.find('[data-testid="dismiss-ask-until-reopened"]').setValue('indefinite')
    await wrapper.find('[data-testid="dismiss-ask-confirm"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/triage/queue/sug-1/dismiss'))
    expect(call).toBeTruthy()
    expect(call![1]).toMatchObject({ method: 'POST', body: { note: 'flaky infra blip', mode: 'future' } })
    const p = piniaOf(wrapper)
    // onTestFinished runs strictly after afterEach: proves drainToasts
    // cleared both toasts (#3 dismiss pushes an 8 s Undo toast plus a
    // 3.5 s plain toast) and cancelled their dismissal timeouts
    onTestFinished(() => {
      expect(useToastStore(p).toasts).toHaveLength(0)
    })
    wrapper.unmount()
  })

  it('#17 mute cases: reason prefill, expiry sentences, checklist, Until-fixed hidden', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1')
    await wrapper.find('[data-testid="action-mute-cases"]').trigger('click')
    await flushPromises()
    const strip = wrapper.find('[data-testid="mute-cases-strip"]')
    expect(strip.exists()).toBe(true)
    expect((strip.find('[data-testid="mute-reason"]').element as HTMLInputElement).value).toBe(
      'Known defect: login 500s',
    )
    // Until fixed needs S0's POST /mutes defectId: hidden, never dead
    expect(strip.text()).not.toContain('Until fixed')
    expect(strip.text()).toContain('Mute 2 cases. Their failures stop failing test runs and verdicts.')
    expect(strip.text()).toMatch(/Mutes lift on [\d/.-]+\./)
    // unchecking one case updates the counts and the verb
    await wrapper.find('[data-testid="mute-case-list"] label').trigger('click')
    await flushPromises()
    expect(strip.text()).toContain('Mute 1 case. Their failures stop failing test runs and verdicts.')
    expect(strip.find('[data-testid="mute-cases-confirm"]').text()).toBe('Mute 1 case')
    await wrapper.find('[data-testid="mute-cases-confirm"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/mutes') && (c[1] as { method?: string }).method === 'POST')
    expect(call).toBeTruthy()
    expect(call![1]).toMatchObject({ method: 'POST', body: { caseIds: ['case-2'], reason: 'Known defect: login 500s' } })
    wrapper.unmount()
  })

  it('#13 split strip: the server-checked copy + the Review jump', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd1')
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    // V3 Q4: the editor sits behind the pattern disclosure — open it
    // (the `e` key's click twin)
    await wrapper.find('[data-testid="pattern-disclosure-toggle"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)expected')
    await flushPromises()
    // save arms the strip only AFTER the exact server check ran
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    await flushPromises()
    expect(
      apiMock.mock.calls.some(
        (c) => String(c[0]).endsWith('/defects/d1/pattern/preview') && (c[1] as { method?: string }).method === 'POST',
      ),
    ).toBe(true)
    const strip = wrapper.find('[data-testid="pattern-save-confirm"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Narrow the pattern of "login 500s".')
    expect(strip.find('[data-testid="pattern-save-confirm-ok"]').text()).toBe('Save and split')
    await wrapper.find('[data-testid="pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    // the stable-fact wait (openspec fix-web-red-set, design 2): the toast
    // is read through the mount's own Pinia once the component published
    // it, never at an instant behind one flush
    const queueToasts = () => toastsOf(wrapper).filter((x) => x.text.startsWith('1 occurrence went to the Queue.'))
    await waitForFact('the toast "1 occurrence went to the Queue." carrying the Review action', () => {
      expect(queueToasts().map((x) => x.action?.label)).toEqual(['Review'])
    })
    const t = queueToasts()[0]
    // Review selects the Queue chip (U1): the merged list shows the
    // detached rows' destination
    t!.action!.run()
    await nextTick()
    expect(wrapper.find('[data-testid="status-queue"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-suggestion]').length).toBeGreaterThan(0)
    wrapper.unmount()
  })
})

describe('link/unlink (§1.3 #11/#12, T1)', () => {
  it('link: the combobox searches, the toast carries Undo, the POST holds', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="link-case-open"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/testcases'))).toBe(true)
    // already-linked case-1/case-2 are excluded; the matches render
    await wrapper.find('[data-testid="link-case-case-9"]').trigger('click')
    await flushPromises()
    const t = toastWith(wrapper, (x) => x.text === 'Case Checkout test linked.')
    expect(t).toBeTruthy()
    expect(wrapper.find('[data-testid="link-case-box"]').exists()).toBe(false) // box closed
    // Undo: the link never leaves
    useToastStore(piniaOf(wrapper)).runAction(t!.id)
    await vi.advanceTimersByTimeAsync(30_000)
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => /\/defects\/d1\/links$/.test(String(c[0])))).toBe(false)
    wrapper.unmount()
  })

  it('unlink: the mute-lift copy, the DELETE holds, then flushes', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    await wrapper.find('[data-testid="unlink-case-1"]').trigger('click')
    await flushPromises()
    // the stable-fact wait (openspec fix-web-red-set, design 2): the toast
    // is read through the mount's own Pinia once the component published
    // it, never at an instant behind one flush
    await waitForFact('the toast "Case Login flow unlinked. Its defect mute lifts."', () => {
      expect(toastsOf(wrapper).map((x) => x.text)).toContain('Case Login flow unlinked. Its defect mute lifts.')
    })
    await vi.advanceTimersByTimeAsync(6100)
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => /\/defects\/d1\/links\/case-1$/.test(String(c[0])) && (c[1] as { method?: string }).method === 'DELETE',
    )
    expect(call).toBeTruthy()
    wrapper.unmount()
  })
})

describe('bulk (§1.3): the T1/T2 threshold', () => {
  it('registry bulk under 10: T1 optimistic hold + Undo restores rows', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    const boxes = wrapper.findAll('li[data-defect] input[type="checkbox"]')
    await boxes[0].setValue(true)
    await boxes[1].setValue(true)
    await wrapper.find('[data-testid="bulk-known"]').trigger('click')
    const t = toastWith(wrapper, (x) => x.text === '2 defects acknowledged.')
    expect(t).toBeTruthy()
    expect(
      apiMock.mock.calls.some((c) => String(c[0]).endsWith('/defects/bulk')),
    ).toBe(false)
    useToastStore(piniaOf(wrapper)).runAction(t!.id)
    await vi.advanceTimersByTimeAsync(30_000)
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/defects/bulk'))).toBe(false)
    wrapper.unmount()
  })

  it('registry bulk at 10 or more: the T2 strip with the aggregate copy', async () => {
    // 11 open defects: select-all crosses the threshold
    const many = Array.from({ length: 11 }, (_, i) => defect(`dx${i}`, `bulk bug ${i}`, 'new'))
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      const state = opts?.params?.state
      if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env([], 0))
      if (path.endsWith('/defects') && method === 'GET') {
        if (state === 'closed') return Promise.resolve(env([], 0))
        return Promise.resolve(env(many, 11))
      }
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 0))
      if (path.endsWith('/defects/bulk') && method === 'POST')
        return Promise.resolve({ data: { applied: 11, failed: 0 } })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const wrapper = await mountDefects()
    await wrapper.find('[data-testid="bulk-all"]').setValue(true)
    await flushPromises()
    await wrapper.find('[data-testid="bulk-invalid"]').trigger('click')
    const strip = wrapper.find('[data-testid="bulk-t2-strip"]')
    expect(strip.exists()).toBe(true)
    // the bulk strip rides RegistryLane's verbFor-derived copy (V3-A's
    // zone): the new words read through verbFor('new', 'invalid')
    expect(strip.text()).toContain('Mutes lift and their occurrences stay in history.')
    // nothing sends before the confirm
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/defects/bulk'))).toBe(false)
    await wrapper.find('[data-testid="bulk-t2-confirm"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/bulk'))
    expect(call![1]).toMatchObject({ method: 'POST', body: { action: 'transition', to: 'invalid' } })
    wrapper.unmount()
  })

  it('queue bulk: optimistic T1 removal, then one POST /triage/queue/bulk', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    const boxes = wrapper.findAll('li[data-suggestion] input[type="checkbox"]')
    await boxes[0].setValue(true)
    await boxes[1].setValue(true)
    await wrapper.find('[data-testid="queue-bulk-confirm"]').trigger('click')
    expect(wrapper.findAll('li[data-suggestion]')).toHaveLength(1) // optimistic
    const t = toastWith(wrapper, (x) => x.text === '2 suggestions confirmed.')
    expect(t).toBeTruthy()
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/triage/queue/bulk'))).toBe(false)
    await vi.advanceTimersByTimeAsync(6100)
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/triage/queue/bulk'))
    expect(call).toBeTruthy()
    expect(call![1]).toMatchObject({ method: 'POST', body: { ids: ['sug-2', 'sug-1'], action: 'confirm' } })
    wrapper.unmount()
  })
})

describe('the keyboard map (§2.5)', () => {
  it('j/k move the cursor, Enter opens, x selects, Shift+X range-selects', async () => {
    const wrapper = await mountDefects()
    await key('j')
    expect(wrapper.find('li[data-defect="d2"]').classes()).toContain('cursor')
    await key('k')
    expect(wrapper.find('li[data-defect="d1"]').classes()).toContain('cursor')
    await key('Enter')
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'defect-detail', params: { spaceId: 'general', project: 'p1', defectId: 'd1' } }),
    )
    await key('x') // select d1 (the cursor row)
    expect(wrapper.find('[data-testid="bulk-bar"]').exists()).toBe(true)
    await key('j')
    await key('X') // range: d1..d2
    expect(wrapper.find('[data-testid="bulk-bar"]').text()).toContain('2 selected')
    wrapper.unmount()
  })

  it('/ focuses the search box; keys stay inert inside inputs', async () => {
    const wrapper = await mountDefects()
    await key('/')
    // the ONE bar's input is the search box (the text-mode shell is retired)
    const search = wrapper.find('[data-testid="filter-input"]').element as HTMLInputElement
    expect(document.activeElement).toBe(search)
    // a keydown born inside the input never reaches the map
    await key('j', search)
    expect(wrapper.find('li[data-defect="d1"]').classes()).not.toContain('cursor')
    wrapper.unmount()
  })

  it('U1: the status chips filter the ONE registry (the lanes retired)', async () => {
    const wrapper = await mountDefects()
    // Total: everything in one list — both defect pages AND suggestions
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(6)
    expect(wrapper.findAll('li[data-suggestion]')).toHaveLength(3)
    // Queue chip: only the suggestion rows
    await wrapper.find('[data-testid="status-queue"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(0)
    expect(wrapper.findAll('li[data-suggestion]')).toHaveLength(3)
    expect(wrapper.find('[data-testid="status-queue"]').attributes('aria-pressed')).toBe('true')
    // Total resets to the empty set
    await wrapper.find('[data-testid="status-total"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(6)
    wrapper.unmount()
  })

  it('z undoes the pending T1 (nothing ever sends)', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await key('a') // acknowledge under the cursor-open detail
    expect(toastWith(wrapper, (x) => x.text === '"login 500s" acknowledged.')).toBeTruthy()
    await key('z')
    await vi.advanceTimersByTimeAsync(30_000)
    await flushPromises()
    expect(transitionCalls).toBe(0)
    wrapper.unmount()
  })

  it('? toggles the cheat sheet; Esc closes it, then the detail', async () => {
    const wrapper = await mountDefects()
    await key('?')
    expect(helpEl()).not.toBeNull()
    // the lane keys retired with the lanes (U1): the sheet never lists
    // a key that does nothing — S4: the rows are GENERATED from the
    // registry (keyHelp()), so the labels are the bindings' own
    expect(helpEl()!.textContent).not.toContain('g q')
    expect(helpEl()!.textContent).toContain('move to the next row')
    // Esc closes through the stack; the panel rides its 120ms exit fade
    await key('Escape')
    await settle()
    expect(helpEl()).toBeNull()
    // Esc with the detail open closes it (Back semantics)
    await openDetail(wrapper)
    await key('Escape')
    expect(routerPush).toHaveBeenCalledWith(expect.objectContaining({ name: 'defects' }))
    wrapper.unmount()
  })

  it('the overlay guard: while the help sheet is open the map yields; ? and Esc stay live (ux-overhaul #10)', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await key('?')
    expect(helpEl()).not.toBeNull()
    // j must NOT move the cursor while the sheet is up
    await key('j')
    expect(wrapper.find('li[data-defect="d2"]').classes()).not.toContain('cursor')
    // a must NOT fire the acknowledge either
    await key('a')
    expect(toastWith(wrapper, (x) => x.text === '"login 500s" acknowledged.')).toBeFalsy()
    expect(transitionCalls).toBe(0)
    // ? still answers (the dialog's own LAYER binding): it CLOSES the sheet
    await key('?')
    await settle()
    expect(helpEl()).toBeNull()
    // the sheet closed, the map is live again: j moves the cursor
    await key('j')
    expect(wrapper.find('li[data-defect="d2"]').classes()).toContain('cursor')
    wrapper.unmount()
  })

  it('ONE truth: the sheet renders the registered bindings verbatim (the sheet can never drift from the registry)', async () => {
    const wrapper = await mountDefects()
    // a subject open: every letter binding is live (the sheet never
    // lists an inert key — keyHelp folds the `when` gates in)
    await openDetail(wrapper)
    await key('?')
    const sheet = helpEl()!.textContent ?? ''
    for (const { key: k, label } of DEFECTS_KEY_ROWS) {
      expect(sheet).toContain(k)
      expect(sheet).toContain(label)
    }
    wrapper.unmount()
  })

  it('an outage never reads as an empty registry: the four feeds failing surfaces the load error, not the empty state (ux-overhaul #6)', async () => {
    // no per-feed swallow: ONE dead feed fails the load honestly
    apiMock.mockImplementation((path: string) =>
      path.endsWith('/mutes')
        ? Promise.reject(Object.assign(new Error('server unreachable'), { guidance: 'Check the server is running and reload.' }))
        : Promise.resolve({ data: [], page: { limit: 0, offset: 0, total: 0 } }),
    )
    const wrapper = await mountDefects()
    await flushPromises()
    const alert = wrapper.find('[role="alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('server unreachable')
    expect(alert.text()).toContain('Check the server is running and reload.')
    expect(wrapper.find('.retry').exists()).toBe(true)
    // and the keys are inert behind it (the error surface is an overlay)
    await key('j')
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(0)
    wrapper.unmount()
  })

  it('detail keys: i arms the invalidate strip; Esc on the strip cancels ONLY the strip (fix 5)', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await key('i')
    expect(wrapper.find('[data-testid="invalidate-strip"]').exists()).toBe(true)
    // the strip owns Esc while it is open (focus moved to its verb) —
    // the stopPropagation keeps the shell from closing the detail too
    await wrapper.find('[data-testid="invalidate-strip"]').trigger('keydown', { key: 'Escape' })
    expect(wrapper.find('[data-testid="invalidate-strip"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="defect-view"]').text()).toContain('login 500s')
    expect(routerPush).not.toHaveBeenCalledWith(expect.objectContaining({ name: 'defects' }))
    wrapper.unmount()
  })

  it('detail keys: a acknowledges (T1), e opens the pattern editor, m opens merge, r renames', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    await key('e')
    // `e` lands on the Pattern tab now (the editor lives there, A3)
    expect(wrapper.find('[data-testid="detail-tab-signature"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="pattern-msg-input"]').exists()).toBe(true)
    await key('m')
    expect(wrapper.find('[data-testid="merge-defects"]').find('[data-testid="merge-target"]').exists()).toBe(true)
    // the overlay guard (ux-overhaul #10, the keymap half): while the
    // merge strip is open the ONE map yields — r does nothing
    await key('r')
    expect(wrapper.find('[data-testid="defect-title-input"]').exists()).toBe(false)
    // Esc walks the ladder's view rung: the strip cancels, NEVER the
    // detail under it
    await key('Escape')
    expect(wrapper.find('[data-testid="merge-defects"]').find('[data-testid="merge-target"]').exists()).toBe(false)
    expect(routerPush).not.toHaveBeenCalledWith(expect.objectContaining({ name: 'defects' }))
    // `r` opens the inline rename (S0's PATCH landed; A3)
    await key('r')
    expect(wrapper.find('[data-testid="defect-title-input"]').exists()).toBe(true)
    await key('a')
    expect(toastWith(wrapper, (x) => x.text === '"login 500s" acknowledged.')).toBeTruthy()
    expect(transitionCalls).toBe(0)
    wrapper.unmount()
  })

  it('browser/OS modifier combos pass through untouched (fix 3)', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDefects()
    await openDetail(wrapper, 'd2') // known: 'f' would Mark fixed
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'f', ctrlKey: true }))
    await flushPromises()
    expect(toastWith(wrapper, (x) => x.text.includes('marked fixed'))).toBeFalsy()
    expect(transitionCalls).toBe(0)
    // the shell's keys bail too: Ctrl+J never moves the cursor
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'j', ctrlKey: true }))
    await nextTick()
    expect(wrapper.find('li[data-defect="d2"]').classes()).not.toContain('cursor')
    wrapper.unmount()
  })

  it('Enter on a focused control activates the control, never the cursor row (fix 4)', async () => {
    const wrapper = await mountDefects()
    await openDetail(wrapper)
    routerPush.mockClear() // the open click already pushed
    // focus the action bar's primary: Enter must mean the button, not
    // the grid row (the stepper is read-only now, A4)
    const btn = wrapper.find('[data-testid="defect-view"] [data-testid="action-known"]').element as HTMLButtonElement
    btn.focus()
    btn.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await nextTick()
    // the global handler stayed out: no cursor-row open happened
    expect(routerPush).not.toHaveBeenCalled()
    expect(toastsOf(wrapper)).toHaveLength(0)
    // the button itself is the Enter path (the browser's native
    // activation, simulated here by its click)
    await wrapper.find('[data-testid="defect-view"] [data-testid="action-known"]').trigger('click')
    // the toast is a fact the component publishes after the PUT resolved:
    // awaited (the stable-fact shape, helpers/stableFact.ts), never read
    // at an instant (the instant read flaked under load in this lane's run)
    await waitForFact('the acknowledged toast in the store', () => {
      expect(toastWith(wrapper, (x) => x.text === '"login 500s" acknowledged.')).toBeTruthy()
    })
    wrapper.unmount()
  })

  it('occurrence keys [ ] o b are registered but inert: no toast, nothing (fix 6; c went live with V3-A)', async () => {
    const wrapper = await mountDefects()
    const baselineCalls = apiMock.mock.calls.length
    routerPush.mockClear()
    for (const k of ['[', ']', 'o', 'b']) await key(k)
    expect(toastsOf(wrapper)).toHaveLength(0)
    expect(routerPush).not.toHaveBeenCalled()
    const afterCalls = apiMock.mock.calls.slice(baselineCalls)
    expect(
      afterCalls.some((c) => {
        const method = ((c[1] as { method?: string } | undefined)?.method ?? 'GET').toUpperCase()
        return method !== 'GET'
      }),
    ).toBe(false)
    wrapper.unmount()
  })
})
