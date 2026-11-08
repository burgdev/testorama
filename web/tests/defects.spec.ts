/**
 * Component tests for DefectsView (openspec add-ui-nav, task 1.4):
 * - tab badges carry page.total (the honest registry size), not the
 *   capped fetched-page length;
 * - the Closed set fetches state=closed with its OWN page (server-side
 *   filter): the badge reads the server's closed total, so >60-closed
 *   projects stay honest (client-side all-minus-open broke past the cap);
 * - the detail pane renders provenance + a per-run health bar fed by the
 *   occurrences and the run's counters;
 * - bulk transitions ride POST /defects/bulk with the selected ids;
 * - dismiss stays optimistic with rollback (the ported TriageView tests).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import DefectsView from '@/views/DefectsView.vue'
import { useToastStore } from '@/stores/toast'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'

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
    if (path.endsWith('/triage/queue') && method === 'GET')
      return Promise.resolve(env(suggestions, 37))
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

afterEach(() => {
  document.body.innerHTML = ''
})

async function mountDefects() {
  const pinia = createPinia()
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
  await flushPromises()
  return wrapper
}

describe('DefectsView badges + registry', () => {
  it('tab badges show page.total; Closed badge is the server closed total (state=closed)', async () => {
    const wrapper = await mountDefects()
    expect(wrapper.find('[data-testid="triage-tab-defects"] .tab-count').text()).toBe('2')
    expect(wrapper.find('[data-testid="triage-tab-queue"] .tab-count').text()).toBe('37')
    expect(wrapper.find('[data-testid="triage-tab-mutes"] .tab-count').text()).toBe('11')
    // closed count on the segmented switch: the closed envelope's own
    // page.total — server truth, not all-minus-open arithmetic
    expect(wrapper.find('[data-testid="lifecycle-closed"] .seg-n').text()).toBe('3')
    wrapper.unmount()
  })

  it('>60 closed defects: badge shows the SERVER total past the fetch cap, table shows the capped page', async () => {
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
    expect(wrapper.find('[data-testid="lifecycle-closed"] .seg-n').text()).toBe('75')
    await wrapper.find('[data-testid="lifecycle-closed"]').trigger('click')
    await flushPromises()
    // the capped page's 60 rows render — badge (75) and list (60) agree
    // on what each is: total vs page
    expect(wrapper.findAll('li[data-defect]')).toHaveLength(60)
    wrapper.unmount()
  })

  it('Closed switch shows the closed set (fixed/verified/invalid)', async () => {
    const wrapper = await mountDefects()
    expect(wrapper.text()).toContain('login 500s')
    expect(wrapper.text()).not.toContain('old ssl issue')
    await wrapper.find('[data-testid="lifecycle-closed"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('old ssl issue')
    expect(wrapper.text()).not.toContain('login 500s')
    wrapper.unmount()
  })

  it('detail pane: tab set + provenance result links on the Overview (redesign A3/A6)', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    const detail = wrapper.find('[data-testid="defect-detail"]')
    // the tab bar: five tabs, Overview default-selected
    for (const t of ['overview', 'runs', 'cases', 'pattern', 'activity']) {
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
    // the affected cases live on the Cases tab now
    await detail.find('[data-testid="detail-tab-cases"]').trigger('click')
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
      const toast = useToastStore()
      expect(toast.toasts.some((t) => t.text === '2 defects marked fixed.')).toBe(true)
      await vi.advanceTimersByTimeAsync(6100)
      await flushPromises()
      const bulkCall = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/bulk'))
      expect(bulkCall).toBeTruthy()
      expect(bulkCall![1]).toMatchObject({ method: 'POST', body: { ids: ['d1', 'd2'], action: 'transition', to: 'fixed' } })
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('DefectsView queue rollback (ported from TriageView)', () => {
  it('failed dismiss rolls the suggestion back into the list and errors loudly', async () => {
    const wrapper = await mountDefects()
    await wrapper.find('[data-testid="triage-tab-queue"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2)

    // §1.3 #3: dismiss arms the T2 strip first (the copy states where the
    // failures stay)
    await wrapper.find('[data-testid="triage-dismiss"]').trigger('click')
    await flushPromises()
    const strip = wrapper.find('[data-testid="queue-dismiss-strip"]')
    expect(strip.text()).toContain('A later failure of the same shape opens a new suggestion.')
    await wrapper.find('[data-testid="queue-dismiss-strip-ok"]').trigger('click')
    await flushPromises()
    // optimistic removal is visible while the call is in flight…
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(1)

    // …the failed call rolls back: suggestion back, toast error queued
    rejectDismiss!(new Error('server exploded'))
    await flushPromises()
    expect(wrapper.findAll('[data-suggestion]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="triage-queue"]').text()).toContain('expected 200, got 500')
    const toasts = useToastStore().toasts
    expect(toasts.some((t) => t.kind === 'error' && t.text.includes('Dismiss failed'))).toBe(true)
    expect(wrapper.find('[data-testid="triage-tab-queue"] .tab-count').text()).toBe('37')
    wrapper.unmount()
  })
})
