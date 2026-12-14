/**
 * Component tests for the defect pattern surface (openspec
 * add-defect-pattern-ui), on the live triage API shapes:
 * - the signature popover renders the stored signature lines + the
 *   generated regex pair (defect: from the payload; suggestion: the
 *   client-side GeneratePatterns port) + recent examples + precedence;
 * - the pattern editor round-trips PUT/DELETE /defects/{id}/pattern with
 *   the consequence stated in the inline confirm copy;
 * - the split preview lists the occurrences that would re-enter triage
 *   (documents fetched, draft evaluated against the halfway form);
 * - the queue's message-tier merge reuses POST /triage/queue/{id}/confirm;
 * - merge-two-defects composes the override API: target broadened first,
 *   then the source voided (no resurrection), optional retire.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import DefectsView from '@/views/DefectsView.vue'
import { ApiError } from '@/api/client'
import type { Defect, Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { toastsOf, waitForFact } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {
    readonly status: number
    readonly code: string
    constructor(status: number, code: string, message: string) {
      super(message)
      this.status = status
      this.code = code
    }
  },
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'p1' }, query: {} }),
  useRouter: () => ({ replace: vi.fn() }),
}))

const now = Date.now()

// the stored signature (normalized: lowercase, quotes stripped, tokens in)
const sigA = {
  status: 'failed',
  message: ['expected ok got card_declined'],
  trace: ['at shoptests.checkout (shop.spec.ts:<n>)'],
}
const genA = {
  message: '(?i)expected\\s+ok\\s+got\\s+card_declined',
  trace: '(?i)at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts:\\b\\d+(?:\\.\\d+)?\\b\\)',
}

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

let d1Overridden = false
/** the pattern-preview endpoint's answer (per-test mutable) */
let previewAnswer: {
  wouldDetach: { count: number; sampleRids: string[] }
  wouldAbsorb: { count: number; sampleRids: string[] }
  wouldAlsoMatch: { count: number; sampleRids: string[]; defects: number }
}

const openDefects: SignatureDefect[] = [
  defect('d1', 'login 500s', 'new', {
    matchSource: 'computed',
    signature: sigA,
    generatedPattern: genA,
    message: "expected 'OK' got 'CARD_DECLINED'",
  }),
  defect('d2', 'checkout conn refused', 'known', {
    matchSource: 'computed',
    signature: { status: 'failed', message: ['connection refused'], trace: ['at netdial (net.go:<n>)'] },
    generatedPattern: { message: '(?i)connection\\s+refused', trace: '(?i)at\\s+netdial' },
    message: 'dial tcp: connection refused',
  }),
  defect('d3', 'override defect', 'known', {
    matchSource: 'override',
    patternOverride: { message: '(?i)expected', trace: '', updatedBy: 'tester', updatedAt: now - 5_000 },
  }),
  // trace-only: the wildcard-message side must STAY a wildcard when merged
  defect('d4', 'trace-only netdial', 'new', {
    matchSource: 'computed',
    signature: { status: 'failed', message: [], trace: ['at netdial (net.go:<n>)'] },
    generatedPattern: { message: '', trace: '(?i)at\\s+netdial' },
  }),
  // message-only: merging it into d4 hits wildcards on opposite sides
  defect('d5', 'message-only flake', 'known', {
    matchSource: 'computed',
    signature: { status: 'failed', message: ['flaky retry'], trace: [] },
    generatedPattern: { message: '(?i)flaky\\s+retry', trace: '' },
  }),
]

const TRACE_A = "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)\n    at runTest (runner.js:100)"
const TRACE_B = "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at OtherTests.regression (other.spec.ts:9)"

// occurrence failure text per result (the per-result document payload)
const docs: Record<string, { message: string; trace: string }> = {
  r1: { message: "expected 'OK' got 'CARD_DECLINED'", trace: TRACE_A },
  r2: { message: "expected 'OK' got 'CARD_DECLINED'", trace: TRACE_B },
}

const suggestions: SignatureSuggestion[] = [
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
    sampleTrace: TRACE_B,
    confidence: 'medium',
    signature: sigA,
    occurrences: 2,
    firstSeenAt: now - 3600_000,
    lastSeenAt: now - 60_000,
  } as SignatureSuggestion,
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
]

function env<T>(data: T[], total: number) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

function detailBody(d: Defect) {
  return {
    data: {
      defect: d,
      links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
      occurrences: [
        { resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 },
        { resultId: 'r2', caseId: 'case-9', testrunId: 'run-2', status: 'failed', createdAt: now - 10_000 },
      ],
      resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
    },
  }
}

beforeEach(() => {
  d1Overridden = false
  previewAnswer = {
    wouldDetach: { count: 1, sampleRids: ['r2'] },
    wouldAbsorb: { count: 0, sampleRids: [] },
    wouldAlsoMatch: { count: 0, sampleRids: [], defects: 0 },
  }
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string>; body?: unknown }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(suggestions, 2))
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env([] as Defect[], 0))
      return Promise.resolve(env(openDefects, 3))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 0))
    if (path.endsWith('/pattern/preview') && method === 'POST') {
      return Promise.resolve({ data: { message: '', trace: '', ...previewAnswer } })
    }
    // the customs world (add-custom-patterns): the tier-0 authoring
    // surface the editor loads and saves through
    if (path.endsWith('/custom-patterns') && method === 'GET') {
      return Promise.resolve({
        data: d1Overridden
          ? [{
              id: 'pat_1', projectId: 'p1', messageRe: 'x', traceRe: 'y', targetDefectId: 'd1',
              targetTitle: 'login 500s', targetState: 'new', priority: 0, mode: 'replace',
              autoMerge: true, standalone: false, matchCount: 0, createdBy: 'tester',
              createdAt: now - 10_000, updatedAt: now - 10_000, active: true,
            }]
          : [],
      })
    }
    if (path.endsWith('/custom-patterns/preview') && method === 'POST') {
      // the breadth gate's answer (fix 7): narrow by default
      return Promise.resolve({
        data: {
          messageRe: '', traceRe: '', total: 40, matched: 2, unowned: 2, owned: 0,
          percent: 5, needsConfirm: false, sampleRids: [], historicalMatchCount: 0,
        },
      })
    }
    if (path.endsWith('/custom-patterns') && method === 'POST') {
      d1Overridden = true
      const body = (opts?.body ?? {}) as { messageRe?: string; traceRe?: string; priority?: number; mode?: string; autoMerge?: boolean }
      return Promise.resolve({
        data: {
          id: 'pat_1', projectId: 'p1', messageRe: body.messageRe ?? '', traceRe: body.traceRe ?? '',
          targetDefectId: 'd1', targetTitle: 'login 500s', targetState: 'new',
          priority: body.priority ?? 0, mode: body.mode ?? 'replace', autoMerge: body.autoMerge ?? true,
          standalone: false, matchCount: 0, createdBy: 'tester',
          createdAt: now, updatedAt: now, active: true,
        },
      })
    }
    if (/\/custom-patterns\/pat_1$/.test(path) && method === 'PATCH') {
      d1Overridden = true
      const body = (opts?.body ?? {}) as { messageRe?: string; traceRe?: string; priority?: number; mode?: string; autoMerge?: boolean }
      return Promise.resolve({
        data: {
          id: 'pat_1', projectId: 'p1', messageRe: body.messageRe ?? 'x', traceRe: body.traceRe ?? 'y',
          targetDefectId: 'd1', targetTitle: 'login 500s', targetState: 'new',
          priority: body.priority ?? 0, mode: body.mode ?? 'replace', autoMerge: body.autoMerge ?? true,
          standalone: false, matchCount: 0, createdBy: 'tester',
          createdAt: now - 10_000, updatedAt: now, active: true,
        },
      })
    }
    if (/\/custom-patterns\/pat_1$/.test(path) && method === 'DELETE') {
      d1Overridden = false
      return Promise.resolve(undefined)
    }
    if (path.endsWith('/pattern') && method === 'PUT') {
      if (path.includes('/defects/d1/')) d1Overridden = true
      return Promise.resolve({ data: { defect: openDefects[0], detached: 1, absorbed: 0, attached: 0 } })
    }
    // the ATOMIC merge (fix-defect-list-ux): d1→d2 broadens, d5→d4
    // cannot (opposite wildcards), both retire by default
    if (/\/defects\/d\d+\/merge$/.test(path) && method === 'POST') {
      const sourceId = path.split('/').slice(-2, -1)[0]
      const broadened = sourceId !== 'd5'
      return Promise.resolve({
        data: {
          defect: openDefects[0],
          source: openDefects.find((x) => x.id === sourceId),
          broadened,
          detached: 1,
          absorbed: broadened ? 1 : 0,
          reason: broadened ? '' : 'opposite-wildcards',
        },
      })
    }
    if (path.endsWith('/pattern') && method === 'DELETE') {
      d1Overridden = false
      return Promise.resolve({ data: openDefects[0] })
    }
    if (/\/custom-patterns\/pat_1\/backfill$/.test(path)) {
      return Promise.resolve({ data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } })
    }
    if (path.endsWith('/transition') && method === 'POST') return Promise.resolve({ data: openDefects[0] })
    if (path.includes('/triage/queue/') && path.endsWith('/confirm') && method === 'POST') {
      return Promise.resolve({ data: { suggestionId: 'sug-m', defectId: 'd1', attached: true, defect: openDefects[0] } })
    }
    if (path.includes('/testcases/') && path.endsWith('/results')) return Promise.resolve(env([], 0))
    if (/\/results\/[^/]+\/document$/.test(path)) {
      const rid = path.split('/').slice(-2, -1)[0]
      return Promise.resolve({ error: docs[rid] ?? { message: '', trace: '' } })
    }
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
      const id = path.split('/').pop()!
      const base = openDefects.find((x) => x.id === id)!
      if (id === 'd1' && d1Overridden) {
        return Promise.resolve(
          detailBody({
            ...base,
            matchSource: 'override',
            patternOverride: { message: 'x', trace: 'y', updatedBy: 'tester', updatedAt: now },
          } as Defect),
        )
      }
      return Promise.resolve(detailBody(base as Defect))
    }
    if (/\/testruns\/run-\d$/.test(path) && method === 'GET') {
      return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
    }
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(opts?.params ?? {})}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  // the pattern disclosure persists per session (Q4): never leak the
  // open state into the next test
  sessionStorage.clear()
})

async function mountDefects() {
  const pinia = createPinia()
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

describe('the signature popover (fingerprint explained in plain sight)', () => {
  /** V3 §4.4 (Q4): the pattern override is a DISCLOSURE, closed by
   * default — the generated regexes live inside it (the editor's
   * starting point), so defect-variant assertions open it first */
  async function openDisclosure(wrapper: Awaited<ReturnType<typeof mountDefects>>) {
    const toggle = wrapper.find('[data-testid="pattern-disclosure-toggle"]')
    if (toggle.attributes('aria-expanded') !== 'true') await toggle.trigger('click')
    await flushPromises()
  }

  it('defect variant: stored signature lines, payload regexes, recent examples', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    // v2 F4: the popover retired INTO the tab — its content renders in
    // place (the Matching key grid), never behind a trigger
    const text = wrapper.find('[data-testid="signature-tab"]').text()
    expect(text).toContain('expected ok got card_declined') // the normalized message line
    expect(text).toContain('at shoptests.checkout (shop.spec.ts:<n>)') // the trace frame
    expect(text).toContain('Status') // the status grid row (sentence case, R12)
    expect(wrapper.find('[data-testid="signature-window-tag-entry"]').text()).toContain('matching key')
    // the generated regexes sit inside the disclosure with Copy
    await openDisclosure(wrapper)
    const patText = wrapper.find('[data-testid="defect-pattern"]').text()
    expect(patText).toContain('(?i)expected\\s+ok\\s+got\\s+card_declined')
    expect(wrapper.find('[data-testid="signature-copy-message-re"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('suggestion variant: client-side generated regexes from the stored lines + the merge hint', async () => {
    const wrapper = await mountDefects()
    // U1: select the suggestion row in the merged registry — the
    // detail pane is its detail
    await wrapper.find('[data-suggestion="sug-m"] .dopen').trigger('click')
    await flushPromises()
    // v2: the suggestion opens the ONE view; its Signature tab carries
    // the same surface (no override section, the candidate in section E)
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    const text = wrapper.find('[data-testid="signature-tab"]').text()
    // the GeneratePatterns port: tokens expand, whitespace becomes \s+
    expect(text).toContain('(?i)expected\\s+ok\\s+got\\s+card_declined')
    expect(text).toContain('at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts')
    expect(wrapper.find('[data-testid="signature-root-candidate"]').exists()).toBe(true)
    expect(text).toContain("expected 'OK' got 'CARD_DECLINED'") // the raw sample (D)
    wrapper.unmount()
  })

  it('overridden defects carry the marker + the precedence explanation', async () => {
    const wrapper = await mountDefects()
    // registry row marker (match_source visibility; the two-line row
    // carries the A2 line-2 vocabulary: the bare word 'override')
    expect(wrapper.find('[data-defect="d3"] .ovr').text()).toBe('override')
    await wrapper.find('[data-defect="d3"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-source-chip"]').text()).toBe('human pattern')
    // v2 section A carries the precedence law as the matching-on sentence
    const text = wrapper.find('[data-testid="signature-matching"]').text()
    expect(text).toContain('Matches on a human pattern')
    expect(text).toContain('It matches before computed signatures; the signature it replaced stays free')
    wrapper.unmount()
  })
})

describe('the pattern editor (V3 §4.4: the closed-by-default disclosure opens on e, a broaden prefill or a split handoff; the editor itself unchanged, A8/A9: highlighter, helper, two preview layers, server-gated save)', () => {
  /** the live preview evaluates on the product's own 250ms debounce
   *  (PatternEditor DEBOUNCE_MS): the settled fact is waited for through
   *  the shared helper (fix-test-mechanics-batch item 4a — the fixed
   *  320 ms sleep masked it under the family slice's load; the clock
   *  bounds the fact, never masks an unsettled read) */

  async function openPatternTab(wrapper: Awaited<ReturnType<typeof mountDefects>>) {
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    // Q4: open the disclosure (idempotent — a prior test may have left
    // the session state open)
    const toggle = wrapper.find('[data-testid="pattern-disclosure-toggle"]')
    if (toggle.attributes('aria-expanded') !== 'true') await toggle.trigger('click')
    await flushPromises()
  }

  it('is ALWAYS ON: no Edit step, mono textareas prefilled from the generated pair', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // the fields are the editor (the quiet view + Edit button are gone)
    expect(wrapper.find('[data-testid="pattern-edit-open"]').exists()).toBe(false)
    const msg = wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement
    expect(msg.tagName).toBe('TEXTAREA')
    expect(msg.value).toBe(genA.message)
    expect((wrapper.find('[data-testid="pattern-trace-input"]').element as HTMLTextAreaElement).value).toBe(
      genA.trace,
    )
    // the A9 scope note is permanently in sight under the editor (the
    // customs world's no-backfill law; product words — round 3's P1-8
    // retired the "computed" vocabulary)
    expect(wrapper.find('[data-testid="pattern-scope-note"]').text()).toBe(
      'A custom pattern with this defect as its reference: it matches before generated signatures and applies to new failures, this defect\u2019s own occurrences and the open Queue suggestions it covers. Saving changes no past failure elsewhere; the optional backfill re-checks them. Occurrences the pattern narrows away still split off on save.',
    )
    // no row yet: no rule header, nothing named
    expect(wrapper.find('[data-testid="pattern-rule-name"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('THE PREFILL RACE (round 3 P0): a custom row prefills THE ROW\'s pair — the editor names the rule — and a priority-only save PATCHes the row\'s pair, never the generated one', async () => {
    // the row arrives AFTER the editor mounts (loadCustoms resolves
    // post-setup): pre-fix the drafts kept the GENERATED pair beside
    // the row's 2×2 and a priority-only save PUT the generated pair
    // onto the row, silently replacing its regex
    d1Overridden = true
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // the drafts mirror the ROW's pair ('x'/'y'), not the generated one
    expect((wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement).value).toBe('x')
    expect((wrapper.find('[data-testid="pattern-trace-input"]').element as HTMLTextAreaElement).value).toBe('y')
    // the editor NAMES the rule it edits
    const name = wrapper.find('[data-testid="pattern-rule-name"]')
    expect(name.exists()).toBe(true)
    expect(name.text()).toContain('pat_1')
    expect(name.attributes('title')).toBe('pat_1')
    // changing ONLY the priority arms Save (dirty reads against the
    // row — pre-fix this stayed against the generated pair)
    await wrapper.find('[data-testid="custom-rule-priority"]').setValue('5')
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    // the PATCH body carries the ROW's pair — never the generated one
    const patch = apiMock.mock.calls.find(
      (c) => /\/custom-patterns\/pat_1$/.test(String(c[0])) && (c[1] as { method?: string }).method === 'PATCH',
    )
    expect(patch).toBeTruthy()
    expect(patch![1]).toMatchObject({
      method: 'PATCH',
      body: { messageRe: 'x', traceRe: 'y', priority: 5, mode: 'replace', autoMerge: true },
    })
    wrapper.unmount()
  })

  it('browser preview: per-row match/no-match + the matched span on the first line', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    let rows: ReturnType<typeof wrapper.findAll> = []
    await waitForFact("the browser preview renders the current pattern's two rows", () => {
      rows = wrapper.findAll('[data-testid="browser-preview-rows"] .pat-row')
      expect(rows).toHaveLength(2)
    })
    // the CURRENT (generated) pattern claims both shapes: all rows match
    expect(rows[0].text()).toContain('case-1')
    expect(rows[0].find('.pat-mark').classes()).toContain('ok')

    // narrow the trace: only shape A stays claimed (r2 falls out live)
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+shoptests\\.checkout')
    await waitForFact('the preview re-queries the narrowed trace (r2 falls out live)', () => {
      rows = wrapper.findAll('[data-testid="browser-preview-rows"] .pat-row')
      const r2probe = rows.find((r) => r.attributes('data-testid') === 'browser-preview-row-r2')
      expect(r2probe?.find('.pat-mark').classes()).toContain('no')
    })
    const r1 = rows.find((r) => r.attributes('data-testid') === 'browser-preview-row-r1')!
    const r2 = rows.find((r) => r.attributes('data-testid') === 'browser-preview-row-r2')!
    expect(r1.find('.pat-mark').classes()).toContain('ok')
    // the matched span is highlighted on the row's first line: the
    // message side is set, so the MESSAGE match carries the span
    expect(r1.find('.pat-span').text()).toBe("expected 'OK' got 'CARD_DECLINED")
    expect(r2.find('.pat-mark').classes()).toContain('no')
    expect(wrapper.find('[data-testid="browser-preview"]').text()).toContain('Preview scope:')
    wrapper.unmount()
  })

  it('SAVE RUNS THE SERVER CHECK FIRST: strip copy from server counts, then the result strip', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // narrow the trace (server preview answer: 1 detach, also-match nudge)
    previewAnswer = {
      wouldDetach: { count: 1, sampleRids: ['r2'] },
      wouldAbsorb: { count: 0, sampleRids: [] },
      wouldAlsoMatch: { count: 3, sampleRids: ['rx1', 'rx2', 'rx3'], defects: 2 },
    }
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+shoptests\\.checkout')
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    await flushPromises()

    // the server check ran BEFORE any strip armed: exact counts, no
    // browser-cannot-evaluate caveats anywhere
    const previewCall = apiMock.mock.calls.find(
      (c) => String(c[0]).endsWith('/defects/d1/pattern/preview') && (c[1] as { method?: string }).method === 'POST',
    )
    expect(previewCall).toBeTruthy()
    expect(previewCall![1]).toMatchObject({
      method: 'POST',
      body: { message: genA.message, trace: '(?i)at\\s+shoptests\\.checkout' },
    })
    const strip = wrapper.find('[data-testid="pattern-save-confirm"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('Narrow the pattern of "login 500s".')
    expect(strip.text()).toContain('goes back to the Queue as new suggestions.')
    expect(strip.text()).toContain('would also match 3 failures of the last 20 runs owned by 2 other defects.')
    expect(strip.text()).toContain('Saving changes none of them; the optional backfill moves the ones this pattern claims')
    expect(strip.text()).toContain('the human pattern takes over')
    expect(strip.text()).not.toContain('browser cannot')
    expect(strip.find('[data-testid="pattern-save-confirm-ok"]').text()).toBe('Save and split')

    await wrapper.find('[data-testid="pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    // the save lands on the tier-0 authoring surface (the deprecated
    // per-defect PUT is retired from the UI): a create carries this
    // defect as the reference + the 2×2 + priority
    const post = apiMock.mock.calls.find(
      (c) => String(c[0]).endsWith('/custom-patterns') && (c[1] as { method?: string } | undefined)?.method === 'POST',
    )
    expect(post).toBeTruthy()
    expect(post![1]).toMatchObject({
      method: 'POST',
      body: { messageRe: genA.message, traceRe: '(?i)at\\s+shoptests\\.checkout', targetDefectId: 'd1' },
    })
    // the result strip shows in place (A9), not only a toast — with
    // the pre-save also-match count (those rows stay elsewhere)
    const saved = wrapper.find('[data-testid="pattern-saved-strip"]')
    expect(saved.text()).toContain(
      'Saved. 1 detached, 3 also-match elsewhere · Runs tab updated',
    )
    // the stable-fact wait (openspec fix-web-red-set, design 2): the toast
    // is read through the mount's own Pinia once the component published
    // it, never at an instant behind one flush
    await waitForFact('a success toast carrying "went to the Queue"', () => {
      expect(toastsOf(wrapper).filter((t) => t.kind === 'success').map((t) => t.text)).toEqual(
        expect.arrayContaining([expect.stringContaining('went to the Queue')]),
      )
    })

    // the reload shows the overridden defect: clear round-trips DELETE
    expect(wrapper.find('[data-testid="pattern-source-chip"]').text()).toBe('human pattern')
    await wrapper.find('[data-testid="pattern-clear"]').trigger('click')
    expect(wrapper.find('[data-testid="pattern-clear-confirm"]').text()).toContain(
      'Releases the 0 results this pattern routed; they return to normal matching.',
    )
    expect(wrapper.find('[data-testid="pattern-clear-confirm"]').find('[data-testid="pattern-clear-confirm-ok"]').text()).toBe('Clear pattern')
    await wrapper.find('[data-testid="pattern-clear-confirm-ok"]').trigger('click')
    await flushPromises()
    // the clear deletes the tier-0 row (the claim release)
    const del = apiMock.mock.calls.find(
      (c) => /\/custom-patterns\/pat_1$/.test(String(c[0])) && (c[1] as { method?: string }).method === 'DELETE',
    )
    expect(del).toBeTruthy()
    await waitForFact('a success toast carrying "the results it routed return to normal matching"', () => {
      expect(
        toastsOf(wrapper).some((t) => t.kind === 'success' && t.text.includes('the results it routed return to normal matching')),
      ).toBe(true)
    })
    wrapper.unmount()
  })

  it('the dedup 409 reads its own sentence, never the check-failure frame (U8)', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // a colliding active pair answers 409 on the save; the previews the
    // save runs first keep their honest (narrow) answers
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path.endsWith('/custom-patterns') && opts?.method === 'POST')
        return Promise.reject(
          new ApiError(409, 'conflict', 'an active custom pattern with this regex pair already exists (cpt_01TESTTESTTESTTESTOTH)'),
        )
      if (path.endsWith('/pattern/preview') && opts?.method === 'POST')
        return Promise.resolve({
          data: {
            wouldDetach: { count: 0, sampleRids: [] },
            wouldAbsorb: { count: 0, sampleRids: [] },
            wouldAlsoMatch: { count: 0, sampleRids: [], defects: 0 },
          },
        })
      if (path.endsWith('/custom-patterns/preview') && opts?.method === 'POST')
        return Promise.resolve({
          data: {
            messageRe: '', traceRe: '', total: 40, matched: 2, unowned: 2, owned: 0,
            percent: 5, needsConfirm: false, sampleRids: [], historicalMatchCount: 0,
          },
        })
      return Promise.resolve({ data: {} })
    })
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)dup')
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    const err = wrapper.find('[data-testid="pattern-server-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('An active pattern with this exact pair already exists')
    // the display id, never the raw ULID, never the old frame
    expect(err.text()).toContain('CPT-TESTOTH')
    expect(err.text()).toContain('Custom patterns section of Defects') // D24: one noun (openspec unify-defects-runs-anatomy)
    expect(err.text()).not.toContain('cpt_01TESTTESTTESTTESTOTH')
    expect(err.text()).not.toContain('Server check failed')
    wrapper.unmount()
  })

  it('the merge nudge on the server check opens the merge picker (Merge, never silent)', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    previewAnswer = {
      wouldDetach: { count: 0, sampleRids: [] },
      wouldAbsorb: { count: 2, sampleRids: ['r2', 'res-1'] },
      wouldAlsoMatch: { count: 3, sampleRids: ['rx1', 'rx2', 'rx3'], defects: 2 },
    }
    await wrapper.find('[data-testid="pattern-check-server"]').trigger('click')
    await flushPromises()
    const panel = wrapper.find('[data-testid="pattern-server-preview"]')
    expect(panel.exists()).toBe(true)
    expect(wrapper.find('[data-testid="pattern-server-detach"]').text()).toContain('0')
    expect(wrapper.find('[data-testid="pattern-server-absorb"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="pattern-server-absorb"]').text()).toContain('r2')
    expect(wrapper.find('[data-testid="pattern-server-also"]').text()).toContain('3')
    const nudge = wrapper.find('[data-testid="pattern-server-nudge"]')
    expect(nudge.text()).toContain('Would also match 3 failures owned by 2 other defects.')
    // the nudge opens the merge picker below, it never merges alone
    expect(wrapper.find('[data-testid="merge-defects"] [data-testid="merge-target"]').exists()).toBe(false)
    await wrapper.find('[data-testid="pattern-nudge-merge"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="merge-defects"] [data-testid="merge-target"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('the regex helper: chips insert, escape-selection quotes, generalize-selection replaces a number', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    await wrapper.find('[data-testid="pattern-helper-toggle"]').trigger('click')
    // chips need a focused field
    const msgTa = wrapper.find('[data-testid="pattern-msg-input"]')
    msgTa.trigger('focus')
    await flushPromises()
    const chip = wrapper
      .findAll('[data-testid^="pattern-chip-"]')
      .find((b) => b.attributes('data-testid') === 'pattern-chip-' + '\\d+')!
    expect(chip.exists()).toBe(true)
    await chip.trigger('click')
    expect((wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement).value).toBe(
      genA.message + '\\d+',
    )

    // a literal number, selected, generalizes to the generator's own class
    await wrapper.find('[data-testid="pattern-msg-input"]').setValue('(?i)expected 200 got fail')
    const ta = wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement
    ta.setSelectionRange(13, 16) // '200'
    ta.dispatchEvent(new Event('select'))
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-chip-generalize"]').text()).toContain('n')
    await wrapper.find('[data-testid="pattern-chip-generalize"]').trigger('click')
    expect((wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement).value).toBe(
      '(?i)expected \\b\\d+(?:\\.\\d+)?\\b got fail',
    )

    // escape-selection quotes the metacharacters of the selection
    await wrapper.find('[data-testid="pattern-msg-input"]').setValue('a.b*c')
    ta.setSelectionRange(1, 4) // '.b*'
    ta.dispatchEvent(new Event('select'))
    await flushPromises()
    await wrapper.find('[data-testid="pattern-chip-escape"]').trigger('click')
    expect((wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement).value).toBe(
      'a\\.b\\*c',
    )

    // mid-word selection: the \b that could never match is dropped
    // (generalizing '200' inside 'abc200def' WITH \b would yield a
    // pattern that never matches its own sample, with no warning)
    await wrapper.find('[data-testid="pattern-msg-input"]').setValue('abc200def')
    ta.setSelectionRange(3, 6) // '200'
    ta.dispatchEvent(new Event('select'))
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-chip-generalize"]').text()).toContain('n')
    await wrapper.find('[data-testid="pattern-chip-generalize"]').trigger('click')
    expect((wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLTextAreaElement).value).toBe(
      'abc\\d+(?:\\.\\d+)?def',
    )
    wrapper.unmount()
  })

  it('suppresses the live preview for browser-uncompilable drafts (RE2-valid, JS-invalid)', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // (?P<n>x) compiles in RE2, not in the browser: no row may show as
    // falling out; the preview steps aside with the honest note
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?P<n>shoptests)')
    // the settled fact (item 4a): the uncompilable draft's honest note
    // publishes on the product's debounce — waited for, never slept for
    await waitForFact('the preview steps aside for the browser-uncompilable draft', () => {
      const preview = wrapper.find('[data-testid="browser-preview"]')
      expect(preview.find('[data-testid="browser-preview-unavailable"]').exists()).toBe(true)
      expect(preview.find('[data-testid="browser-preview-rows"]').exists()).toBe(false)
    })
    const preview = wrapper.find('[data-testid="browser-preview"]')
    expect(preview.find('[data-testid="browser-preview-unavailable"]').exists()).toBe(true)
    expect(preview.find('[data-testid="browser-preview-rows"]').exists()).toBe(false)
    expect(preview.text()).toContain('browser cannot compile')
    // RE2 accepts the pattern: save stays available (the server validates)
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(false)
    wrapper.unmount()
  })

  it('flags RE2-unsupported constructs live (wavy underline + reason) and blocks save', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // lookahead: JS compiles it, RE2 hard-rejects it (probe-verified)
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('at (?=shoptests)')
    await flushPromises()
    const re2Line = wrapper.find('[data-testid="pattern-trace-re2"]')
    expect(re2Line.exists()).toBe(true)
    expect(re2Line.text()).toContain('lookarounds')
    expect(re2Line.text()).toContain('saving will')
    // the wavy underline sits on the offending construct in the overlay
    const wavy = wrapper.find('[data-testid="pattern-trace-input"]').element?.parentElement?.querySelector('.rx-rej')
    expect(wavy?.getAttribute('title')).toBe('RE2 does not support lookarounds')
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(true)
    // the server check refuses it too (nothing to check)
    expect((wrapper.find('[data-testid="pattern-check-server"]').element as HTMLButtonElement).disabled).toBe(true)

    // backreference: same live refusal
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(at)\\1')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-trace-re2"]').text()).toContain('backreferences')
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(true)

    // an unknown inline flag like (?U) is browser-invalid, not silently dropped
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?U)at+')
    await waitForFact('the (?U) draft shows the preview\'s unavailable note', () => {
      expect(wrapper.find('[data-testid="browser-preview-unavailable"]').exists()).toBe(true)
    })
    wrapper.unmount()
  })

  it('an edit while the confirm strip is armed DISARMS it (the copy never describes a different draft)', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+shoptests\\.checkout')
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    await flushPromises()
    // the server check armed the inline confirm for THIS draft
    expect(wrapper.find('[data-testid="pattern-save-confirm"]').exists()).toBe(true)

    // the edit lands after the arm: the strip disarms — its consequence
    // copy describes the checked draft, not this newer one
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+shoptests')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-save-confirm"]').exists()).toBe(false)
    // the plain Save button is back and live (a fresh click re-runs the gate)
    expect(wrapper.find('[data-testid="pattern-save"]').exists()).toBe(true)
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(false)
    // and no PUT ever fired for the unconfirmed second draft
    expect(
      apiMock.mock.calls.some(
        (c) => String(c[0]).endsWith('/defects/d1/pattern') && (c[1] as { method?: string }).method === 'PUT',
      ),
    ).toBe(false)
    wrapper.unmount()
  })

  it('a check racing an edit stamps the draft it REQUESTED; the strip never arms for a newer draft', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // hold the preview POST in flight while the human keeps typing
    let resolvePreview!: (v: unknown) => void
    const held = new Promise((r) => {
      resolvePreview = r
    })
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: { method?: string; body?: unknown }) => {
      if (path.endsWith('/pattern/preview')) return held
      return base(path, opts)
    })
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+other')
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    await flushPromises()
    // the edit lands while the check is in flight
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+third')
    resolvePreview({ data: { message: '', trace: '', ...previewAnswer } })
    await flushPromises()

    // the REQUEST carried the pre-edit draft (captured before the await)
    const previewCall = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/d1/pattern/preview'))
    expect(previewCall![1]).toMatchObject({ body: { trace: '(?i)at\\s+other' } })
    // the answer is stamped for that draft, so the newer draft never
    // arms the confirm strip on it…
    expect(wrapper.find('[data-testid="pattern-save-confirm"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pattern-save"]').exists()).toBe(true)
    // …and the server panel says the check is stale instead of showing it
    expect(wrapper.find('[data-testid="pattern-server-preview"]').exists()).toBe(false)
    expect(wrapper.find('.pat-server').text()).toContain('The draft changed since this check.')
    wrapper.unmount()
  })

  it('an escaped paren or a class member is legal RE2: no wavy underline, save stays open', async () => {
    const wrapper = await mountDefects()
    await openPatternTab(wrapper)
    // \(?=x = an optional LITERAL paren + '=' — not a lookahead
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('at \\(?=shop')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-trace-re2"]').exists()).toBe(false)
    expect(
      wrapper.find('[data-testid="pattern-trace-input"]').element?.parentElement?.querySelector('.rx-rej'),
    ).toBeNull()
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(false)
    expect((wrapper.find('[data-testid="pattern-check-server"]').element as HTMLButtonElement).disabled).toBe(false)

    // [(?=] = a three-character class, not a group
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('at [(?=]shop')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-trace-re2"]').exists()).toBe(false)
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(false)
    wrapper.unmount()
  })
})

describe('merge affordances', () => {
  it('queue: the message-tier suggestion merges via the confirm endpoint (attach + link, no rewrite)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-suggestion="sug-m"] .dopen').trigger('click')
    await flushPromises()
    // sug-m (medium, linked to d1) is the selected row: Confirm is a Merge,
    // and §1.3 #2 makes the old callout the T2 strip
    expect(wrapper.find('[data-testid="triage-confirm"]').text()).toBe('Merge')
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
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/triage/queue/sug-m/confirm'))
    expect(call).toBeTruthy()
    expect(call![1]).toMatchObject({ method: 'POST' })
    await waitForFact('a success toast carrying \'Attached to "login 500s"\' with action "Broaden pattern"', () => {
      expect(
        toastsOf(wrapper).some(
          (t) => t.kind === 'success' && t.text.startsWith('Attached to "login 500s"') && t.action?.label === 'Broaden pattern',
        ),
      ).toBe(true)
    })
    wrapper.unmount()
  })

  it('the consequence strip focuses its CONTAINER when the verb is disabled (review fix: no target yet)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    // Q4: the merge picker lives inside the pattern disclosure
    await wrapper.find('[data-testid="pattern-disclosure-toggle"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="merge-open"]').trigger('click')
    await flushPromises()
    // the strip is open but NO target is picked: the verb is disabled,
    // so focus lands on the strip container (tabindex=-1) - not the
    // disabled button (focus() on disabled is a no-op) and not nowhere
    const strip = wrapper.find('[data-testid="merge-defects"] .cstrip')
    expect(strip.exists()).toBe(true)
    expect(document.activeElement).toBe(strip.element)
    wrapper.unmount()
  })

  it('merge-two-defects: ONE atomic call (fix-defect-list-ux); the composition retired', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-disclosure-toggle"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="merge-open"]').trigger('click')
    // pick d2 as the target through the merge section's select
    const mergeBox = wrapper.find('[data-testid="merge-defects"]')
    const sel = mergeBox.findComponent(NSelect)
    expect(sel.exists()).toBe(true)
    sel.vm.$emit('update:value', 'd2')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0)) // naive-ui settles on macrotasks
    expect(mergeBox.find('[data-testid="merge-confirm"]').text()).toContain('checkout conn refused')

    await mergeBox.find('[data-testid="merge-confirm"]').trigger('click')
    await flushPromises()

    const calls: [string, { method?: string; body?: unknown }][] = apiMock.mock.calls.map(
      (c) => [String(c[0]), (c[1] ?? {}) as { method?: string; body?: unknown }],
    )
    // the two-step client composition is RETIRED: no pattern PUT, no
    // separate transition — the server's one transaction owns the
    // order (broaden with absorb → void with the already-covered pin
    // → retire), so a detached occurrence the union covers can never
    // re-queue as a stray suggestion between two client saves
    expect(calls.some(([p, o]) => /\/defects\/d\d+\/pattern$/.test(p) && o.method === 'PUT')).toBe(false)
    expect(calls.some(([p, o]) => p.endsWith('/defects/d1/transition') && o.method === 'POST')).toBe(false)
    const merge = calls.find(([p, o]) => p.endsWith('/defects/d1/merge') && o.method === 'POST')
    expect(merge).toBeTruthy()
    expect(merge![1]).toMatchObject({
      method: 'POST',
      body: { into: 'd2', invalidate: true },
    })
    await waitForFact('a success toast carrying \'Merged into "checkout conn refused"\'', () => {
      expect(
        toastsOf(wrapper).some((t) => t.kind === 'success' && t.text.includes('Merged into "checkout conn refused"')),
      ).toBe(true)
    })
    wrapper.unmount()
  })

  it('wildcard sides stay wide: the merge is atomic, the pattern pair is the SERVER\'s to compute', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-disclosure-toggle"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="merge-open"]').trigger('click')
    const mergeBox = wrapper.find('[data-testid="merge-defects"]')
    mergeBox.findComponent(NSelect).vm.$emit('update:value', 'd4') // trace-only target
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0)) // naive-ui settles on macrotasks
    await mergeBox.find('[data-testid="merge-confirm"]').trigger('click')
    await flushPromises()

    // the client no longer carries the merged pattern: altSide (the
    // wildcard-union law, "a wildcard side stays wide") computes it
    // server-side inside the atomic transaction
    const calls: [string, { method?: string; body?: unknown }][] = apiMock.mock.calls.map(
      (c) => [String(c[0]), (c[1] ?? {}) as { method?: string; body?: unknown }],
    )
    expect(calls.some(([p, o]) => /\/defects\/d\d+\/pattern$/.test(p) && o.method === 'PUT')).toBe(false)
    const merge = calls.find(([p, o]) => p.endsWith('/defects/d1/merge') && o.method === 'POST')
    expect(merge).toBeTruthy()
    expect(merge![1]).toMatchObject({ method: 'POST', body: { into: 'd4' } })
    wrapper.unmount()
  })

  it('opposite wildcards cannot combine: NOT broadened, occurrences honestly re-queue as suggestions', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d5"] .dopen').trigger('click') // message-only source
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-signature"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-disclosure-toggle"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="merge-open"]').trigger('click')
    const mergeBox = wrapper.find('[data-testid="merge-defects"]')
    mergeBox.findComponent(NSelect).vm.$emit('update:value', 'd4') // trace-only target
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0)) // naive-ui settles on macrotasks
    await mergeBox.find('[data-testid="merge-confirm"]').trigger('click')
    await flushPromises()

    const calls: [string, { method?: string; body?: unknown }][] = apiMock.mock.calls.map(
      (c) => [String(c[0]), (c[1] ?? {}) as { method?: string; body?: unknown }],
    )
    // ONE atomic merge, no pattern PUT anywhere: the server refuses
    // the unrepresentable union (opposite wildcards), voids the source
    // and retires it — the detached occurrences re-queue as
    // suggestions for a human
    expect(calls.some(([p, o]) => /\/defects\/d\d+\/pattern$/.test(p) && o.method === 'PUT')).toBe(false)
    const merge = calls.find(([p, o]) => p.endsWith('/defects/d5/merge') && o.method === 'POST')
    expect(merge).toBeTruthy()
    expect(merge![1]).toMatchObject({ method: 'POST', body: { into: 'd4', invalidate: true } })
    // the honest null-path toast (the merge-stray lesson): NOT
    // broadened + WHERE the occurrences went — suggestions, named
    await waitForFact('an info toast carrying "NOT broadened" and "may open new suggestions"', () => {
      expect(
        toastsOf(wrapper).some(
          (t) =>
            t.kind === 'info' &&
            t.text.includes('NOT broadened') &&
            t.text.includes('may open new suggestions'),
        ),
      ).toBe(true)
    })
    wrapper.unmount()
  })
})
