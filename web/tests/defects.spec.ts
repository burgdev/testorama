/**
 * Component tests for DefectsView (openspec add-ui-nav, task 1.4 +
 * OWNER RULING 2 / U1: the unified registry):
 * - the status chip badges carry page.total (the honest registry size),
 *   not the capped fetched-page length; Total sums the envelopes;
 * - the Closed chip reads the server's closed total (state=closed
 *   fetch with its OWN page), so >60-closed projects stay honest;
 * - the merged list renders defects AND suggestions under Total;
 * - the detail pane renders the tabbed defect detail (unchanged, U2);
 * - bulk transitions ride POST /defects/bulk with the selected ids;
 * - dismiss stays optimistic with rollback (the ported TriageView
 *   tests, now through the merged registry's queue detail).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import DefectsView from '@/views/DefectsView.vue'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'p1' }, query: {} }),
  useRouter: () => ({ replace: vi.fn() }),
}))

const now = Date.now()
const suggestions: TriageSuggestion[] = [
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
  },
  {
    id: 'sug-2',
    projectId: 'p1',
    kind: 'scope',
    caseId: 'case-2',
    resultId: 'res-2',
    category: 'infra',
    state: 'open',
    sampleStatus: 'broken',
    sampleMessage: 'conn refused',
    occurrences: 9,
    firstSeenAt: now - 7200_000,
    lastSeenAt: now - 30_000,
  },
]

function defect(id: string, title: string, state: string, over: Partial<Defect> = {}): Defect {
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
  }
}

const openDefects = [defect('d1', 'login 500s', 'new'), defect('d2', 'checkout flake', 'known')]
const closedDefects = [
  defect('d3', 'old ssl issue', 'fixed'),
  defect('d4', 'null deref', 'verified'),
  defect('d5', 'timeout storm', 'invalid'),
]

function env<T>(data: T[], total: number) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

let rejectDismiss: ((err: Error) => void) | null = null

beforeEach(() => {
  rejectDismiss = null
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET') {
      // fix-suggestion-lifecycle S3: the dismissed feed is its own ask
      if (state === 'dismissed') return Promise.resolve(env([] as typeof suggestions, 0))
      return Promise.resolve(env(suggestions, 37))
    }
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(closedDefects, 3))
      return Promise.resolve(env(openDefects, 2)) // state=open
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 11))
    if (path.includes('/triage/queue/') && path.endsWith('/dismiss') && method === 'POST') {
      // deferred: the optimistic removal must be observable BEFORE the
      // server answers
      return new Promise((_resolve, reject) => {
        rejectDismiss = reject
      })
    }
    if (path.endsWith('/defects/bulk') && method === 'POST')
      return Promise.resolve({ data: { applied: 2, failed: 0 } })
    if (path.includes('/testcases/') && path.endsWith('/results')) return Promise.resolve(env([], 0))
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
      const every = [...openDefects, ...closedDefects]
      const d = every.find((x) => x.id === path.split('/').pop())!
      return Promise.resolve({
        data: {
          defect: d,
          links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
          occurrences: [
            { resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 },
            { resultId: 'r2', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 40_000 },
            { resultId: 'r3', caseId: 'case-1', testrunId: 'run-2', status: 'failed', createdAt: now - 10_000 },
          ],
        },
      })
    }
    if (/\/testruns\/run-\d$/.test(path) && method === 'GET') {
      return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
    }
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(opts?.params ?? {})}`))
  })
})

const mountedWrappers: VueWrapper[] = []
const mountedPinias: Pinia[] = []

afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  for (const p of mountedPinias.splice(0).reverse()) drainToasts(p)
  vi.useRealTimers()
  document.body.innerHTML = ''
})

async function mountDefects() {
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      // a real anchor (the default RouterLink stub drops slot content —
      // provenance links must render their text)
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  mountedWrappers.push(wrapper)
  await flushPromises()
  return wrapper
}

describe('DefectsView badges + registry', () => {
  it('chip badges show page.total (one source each); Total sums the envelopes', async () => {
    const wrapper = await mountDefects()
    // U1: the status chips replaced the lane tabs — the same server
    // truth (page.total) the tab badges carried
    expect(wrapper.find('[data-testid="status-open"] .chipbadge').text()).toBe('2')
    expect(wrapper.find('[data-testid="status-closed"] .chipbadge').text()).toBe('3')
    expect(wrapper.find('[data-testid="status-queue"] .chipbadge').text()).toBe('37')
    expect(wrapper.find('[data-testid="status-muted"] .chipbadge').text()).toBe('11')
    // Total = the sum of the four envelopes (2 + 3 + 37 + 11)
    expect(wrapper.find('[data-testid="status-total"] .chipbadge').text()).toBe('53')
    // the merged list shows EVERY kind under Total: open AND closed
    // defects, plus the loaded suggestions
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(5)
    expect(wrapper.findAll('li[data-suggestion]')).toHaveLength(2)
    wrapper.unmount()
  })

  it('>60 closed defects: chip badge shows the SERVER total past the fetch cap, list shows the capped page', async () => {
    // 75 closed server-side, page capped at 60 — the old client-side
    // derivation (state=all minus open, both capped) could never see
    // past its own fetch
    const page = Array.from({ length: 60 }, (_, i) =>
      defect(`d1${String(i).padStart(2, '0')}`, `stale bug ${i}`, i % 3 === 0 ? 'fixed' : i % 3 === 1 ? 'verified' : 'invalid'),
    )
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      const state = opts?.params?.state
      if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env([], 0))
      if (path.endsWith('/defects') && method === 'GET') {
        if (state === 'closed') return Promise.resolve(env(page, 75))
        return Promise.resolve(env([], 0))
      }
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[], 0))
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const wrapper = await mountDefects()
    expect(wrapper.find('[data-testid="status-closed"] .chipbadge').text()).toBe('75')
    await wrapper.find('[data-testid="status-closed"]').trigger('click')
    await flushPromises()
    // the capped page's 60 rows render — badge (75) and list (60) agree
    // on what each is: total vs page
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(60)
    wrapper.unmount()
  })

  it('the Closed chip selects the closed set; Open replaces it with the open set (single-select, owner round 3)', async () => {
    const wrapper = await mountDefects()
    // the default is TOTAL: open and closed defects, suggestions, all
    expect(wrapper.text()).toContain('login 500s')
    expect(wrapper.text()).toContain('old ssl issue')
    await wrapper.find('[data-testid="status-closed"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(3)
    expect(wrapper.findAll('li[data-suggestion]')).toHaveLength(0)
    expect(wrapper.text()).toContain('old ssl issue')
    expect(wrapper.find('[data-testid="registry-list"]').text()).not.toContain('login 500s')
    // the chips are SINGLE-SELECT (owner round 3, item 6): Open
    // REPLACES Closed — one status at a time from the chip row (the
    // open ∪ closed union is the ?status=open,closed URL grammar)
    await wrapper.find('[data-testid="status-open"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(2)
    expect(wrapper.text()).toContain('login 500s')
    expect(wrapper.find('[data-testid="registry-list"]').text()).not.toContain('old ssl issue')
    // Total resets to the empty set (everything again)
    await wrapper.find('[data-testid="status-total"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(5)
    expect(wrapper.findAll('li[data-suggestion]')).toHaveLength(2)
    wrapper.unmount()
  })

  it('detail pane: tab set + provenance result links on the Overview (redesign A3/A6)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    const detail = wrapper.find('[data-testid="defect-view"]')
    // the tab bar (v2): six tabs, Overview default-selected
    for (const t of ['overview', 'testruns', 'testcases', 'links', 'signature', 'activity']) {
      expect(detail.find(`[data-testid="detail-tab-${t}"]`).exists()).toBe(true)
    }
    expect(detail.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    // the run-health bars and their N+1 fetches are gone (A3)
    expect(detail.find('.hbar').exists()).toBe(false)
    expect(apiMock.mock.calls.some((c) => /\/testruns\/run-\d+$/.test(String(c[0])))).toBe(false)
    // provenance: the Overview's result links (embedded fallback —
    // the enriched rows come from /occurrences, unmocked here, so the
    // embedded occurrence's run link renders)
    expect(detail.text()).toContain('Created from')
    expect(detail.text()).toContain('Last found')
    expect(detail.text()).toContain('run-1')
    // the affected cases live on the Test cases tab now
    await detail.find('[data-testid="detail-tab-testcases"]').trigger('click')
    expect(detail.text()).toContain('Login flow')
    wrapper.unmount()
  })

  it('bulk transition rides the T1 engine: optimistic hold, then one POST /defects/bulk', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = await mountDefects()
      const boxes = wrapper.findAll('li[data-defect] input[type="checkbox"]')
      await boxes[0].setValue(true)
      await boxes[1].setValue(true)
      expect(wrapper.find('[data-testid="bulk-bar"]').exists()).toBe(true)
      await wrapper.find('[data-testid="bulk-fixed"]').trigger('click')
      // T1: the request is HELD (6 s Undo window) — nothing sent yet
      expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/defects/bulk'))).toBe(false)
      expect(toastsOf(wrapper).some((t) => t.text === '2 defects marked fixed.')).toBe(true)
      await vi.advanceTimersByTimeAsync(6100)
      await flushPromises()
      const bulkCall = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/bulk'))
      expect(bulkCall).toBeTruthy()
      expect(bulkCall![1]).toMatchObject({ method: 'POST', body: { ids: ['d1', 'd2'], action: 'transition', to: 'fixed' } })
      wrapper.unmount()
      drainToasts(wrapper)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('DefectsView queue rollback (ported from TriageView)', () => {
  it('failed dismiss rolls the suggestion back into the list and errors loudly', async () => {
    const wrapper = await mountDefects()
    // U1: the suggestion row lives in the merged registry; selecting it
    // opens its detail (U2: primary verb Confirm)
    await wrapper.find('[data-suggestion="sug-1"] .dopen').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2)

    // fix-suggestion-lifecycle S3: dismiss opens the ASK in the detail
    // (the consequence states where the failures stay; no optimistic
    // removal - the row leaves only on the confirmed POST)
    await wrapper.find('[data-testid="triage-dismiss"]').trigger('click')
    await flushPromises()
    const strip = wrapper.find('[data-testid="dismiss-ask-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('The 3 failures stay unassigned')
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2) // nothing removed yet
    await wrapper.find('[data-testid="dismiss-ask-confirm"]').trigger('click')
    // the failed POST errors loudly; the row never left the list
    rejectDismiss!(new Error('server exploded'))
    await flushPromises()
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="defect-view"][data-kind="suggestion"]').text()).toContain('expected 200, got 500')
    const toasts = toastsOf(wrapper)
    expect(toasts.some((t) => t.kind === 'error' && t.text.includes('Dismiss failed'))).toBe(true)
    // the chip badge never moved (the envelope's 37)
    expect(wrapper.find('[data-testid="status-queue"] .chipbadge').text()).toBe('37')
    wrapper.unmount()
  })
})
