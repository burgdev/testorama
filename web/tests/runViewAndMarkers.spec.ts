/**
 * Run view default + list markers spec (lane ladder round):
 *   - ladder 1: the OVERVIEW is the default landing for a testrun; an
 *     explicit ?view= wins; an explicit switch (Show report / Overview)
 *     is remembered for the session (sessionStorage, never localStorage)
 *   - ladder 3: the flat results list carries Allure's exact ⟳ markers
 *     beside the status (retry / flaky), and the superseded attempt reads
 *     'superseded' (was 'latest: no')
 *   - P3-7: the flaky toolbar toggle filters server-side (flaky==true,
 *     RSQL-AND composed with the status filter)
 *   - P1-2: the grouping tabs and the tree sidebar are ONE state — the
 *     sidebar is controlled (group-by prop) and NEVER re-derives grouping
 *     from /report/settings while controlled
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

// jsdom has no canvas — VChart (the overview donut/trend) renders as a stub
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  return { VChart: VChartStub, REGISTERED: [] }
})

// the trend option builder drags the echarts core through the ASYNC
// overview chunk — first transform costs seconds in jsdom and swamps the
// view-mode assertions (the builder itself is covered by metric/dashboards
// specs); stub it here so the chunk stays light
vi.mock('@/lib/dashboardCharts', () => ({
  verdictTrendOption: () => ({}),
}))

import type { ResultItem, TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

// PRIME the async chunks (RunOverview + ResultsTree are
// defineAsyncComponent in the view): importing them here loads the
// modules into the runner's cache so the async wrappers resolve on the
// first flush instead of after a multi-second vite transform
await import('@/components/report/RunOverviewView.vue')
await import('@/components/report/ResultsTreeSidebar.vue')

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

const run: TestRunDetail = {
  id: 'l1', projectId: 'p1', lifecycle: 'finished', verdict: 'failed',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 1, newFails: 1 },
  properties: { 'executor.name': 'demo' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', name: 'test_login', status: 'failed', isLatest: true }),
  mk({ id: 'rb', name: 'test_flaky', status: 'passed', flaky: true, isLatest: true }),
  mk({ id: 'rc', name: 'test_retry', status: 'passed', retryOf: 'ra0', isLatest: false }),
]

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/testruns/l1/results/tree')) {
      return { data: { groupBy: eff.searchParams.get('group_by') ?? '', levels: [], node: '', children: [], truncated: false, totalChildren: 0, results: 0 } }
    }
    if (u.includes('/testruns/l1/results')) return { data: rows, page: { limit: 50, offset: 0, total: rows.length } }
    if (u.includes('/testruns/l1/report')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok', viewer: '/testruns/l1/report/' } }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', type: 'verdict-trend', data: [] }] } }
    if (u.includes('/testruns/l1')) return { data: run }
    return { data: {} }
  })
}

async function mountView(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const TestRunDetailView = (await import('@/views/TestRunDetailView.vue')).default
  const w = mount(TestRunDetailView, { global: { plugins: [router] } })
  await flushPromises()
  // the overview + tree are defineAsyncComponent chunks: one macrotask
  // lets the dynamic import settle before the assertions read the DOM
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('ladder 1 — the overview is the default run view', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockApi()
  })

  it('no query lands on the overview (Show report button present, no results table)', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1')
    expect(w.find('[data-testid="show-report"]').exists()).toBe(true)
    expect(w.find('[data-testid="results-table"]').exists()).toBe(false)
  })

  it('?view=report enters the browsing view (one click: Overview button present)', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1?view=report')
    expect(w.find('[data-testid="results-table"]').exists()).toBe(true)
    expect(w.find('[data-testid="view-overview-btn"]').exists()).toBe(true)
  })

  it('an explicit Show report is remembered for the session', async () => {
    const { w, router } = await mountView('/projects/demo/testruns/l1')
    await w.find('[data-testid="show-report"]').trigger('click')
    await flushPromises()
    expect(sessionStorage.getItem('tor-run-view')).toBe('report')
    expect(router.currentRoute.value.query.view).toBe('report')
    // a later visit WITHOUT a query lands on the report (session choice)
    const again = await mountView('/projects/demo/testruns/l1')
    expect(again.w.find('[data-testid="results-table"]').exists()).toBe(true)
  })

  it('the Overview button switches back and remembers overview', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1?view=report')
    await w.find('[data-testid="view-overview-btn"]').trigger('click')
    await flushPromises()
    expect(sessionStorage.getItem('tor-run-view')).toBe('overview')
    const again = await mountView('/projects/demo/testruns/l1')
    expect(again.w.find('[data-testid="show-report"]').exists()).toBe(true)
  })

  it('?view=overview beats a stale session choice of report', async () => {
    sessionStorage.setItem('tor-run-view', 'report')
    const { w } = await mountView('/projects/demo/testruns/l1?view=overview')
    expect(w.find('[data-testid="show-report"]').exists()).toBe(true)
  })
})

describe('ladder 3 — retry/flaky markers in the flat list', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockApi()
  })

  it('flaky and retry rows carry Allure’s ⟳ beside the status; superseded reads superseded', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1?view=report')
    expect(w.find('[data-testid="marker-flaky-rb"]').exists()).toBe(true)
    expect(w.find('[data-testid="marker-retry-rc"]').exists()).toBe(true)
    expect(w.find('[data-testid="marker-flaky-ra"]').exists()).toBe(false)
    // the old text badges are gone; the superseded attempt says so plainly
    expect(w.text()).not.toContain('latest: no')
    expect(w.text()).toContain('superseded')
  })

  it('the attempts-vs-tests reconciliation note renders when they differ', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1?view=report')
    const note = w.find('[data-testid="results-attempts"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('3 attempts across 2 tests')
  })
})

describe('P3-7 — the flaky toolbar toggle filters server-side', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockApi()
  })

  it('toggling flaky refetches with flaky==true (RSQL-AND with status)', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1?view=report')
    expect(w.find('[data-testid="flaky-toggle"]').exists()).toBe(true)
    await w.find('[data-testid="flaky-toggle"]').trigger('click')
    await flushPromises()
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testruns/l1/results') && !String(u).includes('/tree'))
    const last = calls.at(-1)!
    const params = (last[1] as { params?: Record<string, string | number | undefined> })?.params
    expect(params?.filter).toBe('flaky==true')
  })
})

describe('P1-2 — the grouping tabs and the tree sidebar are ONE state', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockApi()
  })

  it('clicking the Suites tab mounts the tree grouped by suite; the sidebar never consults /report/settings while controlled', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1?view=report')
    await w.find('[data-testid="grouping-suite"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const treeCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree'))
    expect(treeCalls.length).toBeGreaterThan(0)
    const params = (treeCalls.at(-1)![1] as { params?: Record<string, string | undefined> })?.params
    expect(params?.group_by).toBe('suite')
    // controlled mode: the async settings fetch that used to override the
    // tab mid-session NEVER fires in the detail view
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/report/settings'))).toBe(false)
  })
})
