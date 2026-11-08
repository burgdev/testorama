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
import { useToastStore } from '@/stores/toast'
import type { Defect, Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))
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
    if (path.endsWith('/pattern') && method === 'PUT') {
      if (path.includes('/defects/d1/')) d1Overridden = true
      return Promise.resolve({ data: { defect: openDefects[0], detached: 1, absorbed: 0 } })
    }
    if (path.endsWith('/pattern') && method === 'DELETE') {
      d1Overridden = false
      return Promise.resolve({ data: openDefects[0] })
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
  it('defect variant: stored signature lines, payload regexes, recent examples', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="defect-pattern"] [data-testid="signature-popover-trigger"]').trigger('click')
    await flushPromises()
    const text = document.body.textContent ?? ''
    expect(text).toContain('expected ok got card_declined') // the normalized message line
    expect(text).toContain('at shoptests.checkout (shop.spec.ts:<n>)') // the trace frame
    expect(text).toContain('(?i)expected\\s+ok\\s+got\\s+card_declined') // generated message regex
    expect(text).toContain('status  failed') // the status line
    expect(text).toContain('Recent matching examples')
    expect(text).toContain('case case-1'.slice(0, 14)) // example row (case id prefix)
    wrapper.unmount()
  })

  it('suggestion variant: client-side generated regexes from the stored lines + the merge hint', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-testid="triage-tab-queue"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="triage-detail"] [data-testid="signature-popover-trigger"]').trigger('click')
    await flushPromises()
    const text = document.body.textContent ?? ''
    // the GeneratePatterns port: tokens expand, whitespace becomes \s+
    expect(text).toContain('(?i)expected\\s+ok\\s+got\\s+card_declined')
    expect(text).toContain('at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts')
    expect(text).toContain('never rewrites that defect')
    expect(text).toContain("expected 'OK' got 'CARD_DECLINED'") // the raw sample
    wrapper.unmount()
  })

  it('overridden defects carry the marker + the precedence explanation', async () => {
    const wrapper = await mountDefects()
    // registry row marker (match_source visibility; the two-line row
    // carries the A2 line-2 vocabulary: the bare word 'override')
    expect(wrapper.find('[data-defect="d3"] .ovr').text()).toBe('override')
    await wrapper.find('[data-defect="d3"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-source-chip"]').text()).toBe('override')
    await wrapper.find('[data-testid="defect-pattern"] [data-testid="signature-popover-trigger"]').trigger('click')
    await flushPromises()
    const text = document.body.textContent ?? ''
    expect(text).toContain('Pattern overrides match first, computed fingerprints after')
    expect(text).toContain('never re-attach (no resurrection)')
    wrapper.unmount()
  })
})

describe('the pattern editor (round-trip + consequence copy + split preview)', () => {
  it('narrows the trace regex, previews the split, PUTs with the consequence stated, then DELETEs back', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-edit-open"]').trigger('click')
    await flushPromises()

    // prefill: the generated pair
    const msg = wrapper.find('[data-testid="pattern-msg-input"]').element as HTMLInputElement
    expect(msg.value).toBe(genA.message)

    // narrow the trace: only shape A stays claimed
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?i)at\\s+shoptests\\.checkout')
    await flushPromises()
    // the split preview lists the shape-B occurrence that would re-enter triage
    const rows = wrapper.findAll('[data-testid="split-preview-rows"] .pat-row')
    expect(rows).toHaveLength(1)
    expect(rows[0].text()).toContain('case-9') // the shape-B occurrence (r2), not r1
    expect(wrapper.find('[data-testid="split-preview"]').text()).toContain('re-enter the matching order')
    expect(wrapper.find('[data-testid="split-preview"]').text()).toContain('Preview scope:')

    // save arms an inline confirm (never a modal) with the §1.3 #13 copy
    await wrapper.find('[data-testid="pattern-save"]').trigger('click')
    const confirmText = wrapper.find('[data-testid="pattern-save-confirm"]').text()
    expect(confirmText).toContain('Narrow the pattern of "login 500s".')
    expect(confirmText).toContain(
      '• 1 of 2 previewed occurrences no longer match and go back to the Queue as new suggestions.',
    )
    expect(confirmText).toContain(
      '• Failures of the old shape will never re-attach here; they arrive as suggestions.',
    )
    expect(confirmText).toContain('no resurrection')
    expect(wrapper.find('[data-testid="pattern-save-confirm-ok"]').text()).toBe('Save and split')

    await wrapper.find('[data-testid="pattern-save-confirm-ok"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(
      (c) => String(c[0]).endsWith('/defects/d1/pattern') && (c[1] as { method?: string }).method === 'PUT',
    )
    expect(put).toBeTruthy()
    expect(put![1]).toMatchObject({
      method: 'PUT',
      body: { message: genA.message, trace: '(?i)at\\s+shoptests\\.checkout' },
    })
    const toasts = useToastStore().toasts
    expect(toasts.some((t) => t.kind === 'success' && t.text.includes('went to the Queue'))).toBe(true)

    // the reload shows the overridden defect: clear round-trips DELETE
    expect(wrapper.find('[data-testid="pattern-source-chip"]').text()).toBe('override')
    await wrapper.find('[data-testid="pattern-clear-open"]').trigger('click')
    expect(wrapper.find('[data-testid="pattern-clear-confirm"]').text()).toContain(
      'computed fingerprint matching',
    )
    await wrapper.find('[data-testid="pattern-clear-confirm-ok"]').trigger('click')
    await flushPromises()
    const del = apiMock.mock.calls.find(
      (c) => String(c[0]).endsWith('/defects/d1/pattern') && (c[1] as { method?: string }).method === 'DELETE',
    )
    expect(del).toBeTruthy()
    expect(toasts.some((t) => t.kind === 'success' && t.text.includes('computed fingerprint matching is restored'))).toBe(true)
    wrapper.unmount()
  })
  it('suppresses the preview for browser-uncompilable drafts (RE2-valid, JS-invalid)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-edit-open"]').trigger('click')
    await flushPromises()
    // (?P<n>x) compiles in RE2, not in the browser: every row must NOT show
    // as falling out; the preview steps aside with the honest note
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?P<n>shoptests)')
    await flushPromises()
    const preview = wrapper.find('[data-testid="split-preview"]')
    expect(preview.find('[data-testid="split-preview-unavailable"]').exists()).toBe(true)
    expect(preview.find('[data-testid="split-preview-rows"]').exists()).toBe(false)
    expect(preview.text()).toContain('browser regex limits')
    // RE2 accepts the pattern: save stays available (the server validates)
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(false)
    wrapper.unmount()
  })

  it('flags RE2-unsupported constructs live (lookarounds, backreferences) and blocks save', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pattern-edit-open"]').trigger('click')
    await flushPromises()

    // lookahead: JS compiles it, RE2 hard-rejects it (probe-verified)
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('at (?=shoptests)')
    await flushPromises()
    const re2Line = wrapper.find('[data-testid="pattern-trace-re2"]')
    expect(re2Line.exists()).toBe(true)
    expect(re2Line.text()).toContain('lookarounds')
    expect(re2Line.text()).toContain('saving will')
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(true)

    // backreference: same live refusal
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(at)\\1')
    await flushPromises()
    expect(wrapper.find('[data-testid="pattern-trace-re2"]').text()).toContain('backreferences')
    expect((wrapper.find('[data-testid="pattern-save"]').element as HTMLButtonElement).disabled).toBe(true)

    // an unknown inline flag like (?U) is browser-invalid, not silently dropped
    await wrapper.find('[data-testid="pattern-trace-input"]').setValue('(?U)at+')
    await flushPromises()
    expect(wrapper.find('[data-testid="split-preview-unavailable"]').exists()).toBe(true)
    wrapper.unmount()
  })
})

describe('merge affordances', () => {
  it('queue: the message-tier suggestion merges via the confirm endpoint (attach + link, no rewrite)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-testid="triage-tab-queue"]').trigger('click')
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
    const toasts = useToastStore().toasts
    expect(
      toasts.some(
        (t) => t.kind === 'success' && t.text.startsWith('Attached to "login 500s"') && t.action?.label === 'Broaden pattern',
      ),
    ).toBe(true)
    wrapper.unmount()
  })

  it('the consequence strip focuses its CONTAINER when the verb is disabled (review fix: no target yet)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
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

  it('merge-two-defects: target broadened first, then the source voided, optional retire', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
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
    const broaden = calls.findIndex(
      ([p, o]) => p.endsWith('/defects/d2/pattern') && o.method === 'PUT',
    )
    const voidPut = calls.findIndex(
      ([p, o]) => p.endsWith('/defects/d1/pattern') && o.method === 'PUT',
    )
    const retire = calls.findIndex(
      ([p, o]) => p.endsWith('/defects/d1/transition') && o.method === 'POST',
    )
    expect(broaden).toBeGreaterThanOrEqual(0)
    expect(voidPut).toBeGreaterThan(broaden) // target first: occurrences attach, never bounce
    expect(retire).toBeGreaterThan(voidPut) // retire last (default on)
    // the broadened pattern claims both shapes (shared (?i) lifted)
    expect(calls[broaden][1]!.body).toMatchObject({
      message: '(?i)(?:connection\\s+refused|expected\\s+ok\\s+got\\s+card_declined)',
      trace: '(?i)(?:at\\s+netdial|at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts:\\b\\d+(?:\\.\\d+)?\\b\\))',
    })
    // the void: an unmatchable message regex, trace wildcard
    expect(calls[voidPut][1]!.body).toMatchObject({ message: '[^\\s\\S]', trace: '' })
    const toasts = useToastStore().toasts
    expect(toasts.some((t) => t.kind === 'success' && t.text.includes('Merged into "checkout conn refused"'))).toBe(true)
    wrapper.unmount()
  })

  it('wildcard sides stay wide: a trace-only target merged with a message-bearing source keeps message empty', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="merge-open"]').trigger('click')
    const mergeBox = wrapper.find('[data-testid="merge-defects"]')
    mergeBox.findComponent(NSelect).vm.$emit('update:value', 'd4') // trace-only target
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0)) // naive-ui settles on macrotasks
    await mergeBox.find('[data-testid="merge-confirm"]').trigger('click')
    await flushPromises()

    const broaden = apiMock.mock.calls.find(
      (c) => String(c[0]).endsWith('/defects/d4/pattern') && (c[1] as { method?: string }).method === 'PUT',
    )
    expect(broaden).toBeTruthy()
    expect(broaden![1]).toMatchObject({
      method: 'PUT',
      // THE regression: the message side must STAY a wildcard (empty),
      // never narrow to the source's message pattern
      body: {
        message: '',
        trace: '(?i)(?:at\\s+netdial|at\\s+shoptests\\.checkout\\s+\\(shop\\.spec\\.ts:\\b\\d+(?:\\.\\d+)?\\b\\))',
      },
    })
    wrapper.unmount()
  })

  it('opposite wildcards cannot combine: no target PUT at all, the source is only voided', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d5"] .dopen').trigger('click') // message-only source
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-pattern"]').trigger('click')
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
    // no sound pair exists: the target is NOT broadened (a both-wildcard
    // override would claim every failure in the project)
    expect(calls.some(([p, o]) => p.endsWith('/defects/d4/pattern') && o.method === 'PUT')).toBe(false)
    // the source is still voided + retired (occurrences re-enter triage)
    const voidPut = calls.findIndex(
      ([p, o]) => p.endsWith('/defects/d5/pattern') && o.method === 'PUT',
    )
    expect(voidPut).toBeGreaterThanOrEqual(0)
    expect(calls[voidPut][1]!.body).toMatchObject({ message: '[^\\s\\S]', trace: '' })
    expect(calls.some(([p, o]) => p.endsWith('/defects/d5/transition') && o.method === 'POST')).toBe(true)
    const toasts = useToastStore().toasts
    // the honest null-path toast (review re-ver): opposite wildcards say
    // NOT broadened + the occurrences re-entered the matching order
    expect(
      toasts.some(
        (t) =>
          t.kind === 'info' &&
          t.text.includes('NOT broadened') &&
          t.text.includes('re-entered the matching order'),
      ),
    ).toBe(true)
    wrapper.unmount()
  })
})
