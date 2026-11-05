/**
 * Run overview + list markers spec (add-report-redesign):
 *   - URL law: the run DETAIL page IS the overview (cards + results
 *     management table); the view-mode mechanics (?view=, session
 *     memory) are GONE — Show report navigates to the two-panel report
 *     route, and a results row opens THAT route with the #<hash>
 *     selection deep-link.
 *   - ladder 3: the flat results list carries Allure's exact ⟳ markers
 *     beside the status (retry / flaky), and the superseded attempt
 *     reads 'superseded'.
 *   - P3-7: the flaky toolbar toggle filters server-side (flaky==true,
 *     RSQL-AND composed with the status filter).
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
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' } }
})

// the trend option builder drags the echarts core through the ASYNC
// overview chunk — stub it so the chunk stays light (the builder itself
// is covered by metric/dashboards specs)
vi.mock('@/lib/dashboardCharts', () => ({
  verdictTrendOption: () => ({}),
}))

import type { ResultItem, TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

// PRIME the async chunk (RunOverview is defineAsyncComponent in the
// view): importing it loads the module into the runner's cache so the
// async wrapper resolves on the first flush
await import('@/components/report/RunOverviewView.vue')
// PRE-LOAD the report route's lazy component: clicking Show report (or a
// results row) navigates onto a lazy route, and vitest's module runner
// resolves the import chain over several event-loop turns — the module
// cache makes the navigation instant so settle() suffices.
await import('@/views/TestRunReportView.vue')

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
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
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
  // the overview is a defineAsyncComponent chunk: one macrotask lets the
  // dynamic import settle before the assertions read the DOM
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

/** a click that navigates onto a LAZY route needs the dynamic import to
 *  settle: one macrotask + flush after the action. */
async function settle() {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('URL law — the run detail page IS the overview', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockApi()
  })

  it('the overview cards + the results management table render together (no view-mode)', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1')
    expect(w.find('[data-testid="show-report"]').exists()).toBe(true)
    expect(w.find('[data-testid="results-table"]').exists()).toBe(true)
    // the view-mode query is DEAD: no Overview/report switch buttons
    expect(w.find('[data-testid="view-overview-btn"]').exists()).toBe(false)
    expect(w.text()).not.toContain('?view=')
  })

  it('Show report navigates to the two-panel report route', async () => {
    const { w, router } = await mountView('/projects/demo/testruns/l1')
    await w.find('[data-testid="show-report"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.path).toBe('/projects/demo/testruns/l1/report')
  })

  it('a results row opens the report route with the #<hash> selection', async () => {
    const { w, router } = await mountView('/projects/demo/testruns/l1')
    const row = w.find('tr[data-result="ra"]')
    expect(row.exists()).toBe(true)
    await row.trigger('click')
    await settle()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.hash).toBe('#ra')
  })
})

describe('ladder 3 — retry/flaky markers in the flat list', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockApi()
  })

  it('flaky and retry rows carry Allure’s ⟳ beside the status; superseded reads superseded', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1')
    expect(w.find('[data-testid="marker-flaky-rb"]').exists()).toBe(true)
    expect(w.find('[data-testid="marker-retry-rc"]').exists()).toBe(true)
    expect(w.find('[data-testid="marker-flaky-ra"]').exists()).toBe(false)
    // the old text badges are gone; the superseded attempt says so plainly
    expect(w.text()).not.toContain('latest: no')
    expect(w.text()).toContain('superseded')
  })

  it('the attempts-vs-tests reconciliation note renders when they differ', async () => {
    const { w } = await mountView('/projects/demo/testruns/l1')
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
    const { w } = await mountView('/projects/demo/testruns/l1')
    expect(w.find('[data-testid="flaky-toggle"]').exists()).toBe(true)
    await w.find('[data-testid="flaky-toggle"]').trigger('click')
    await flushPromises()
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testruns/l1/results') && !String(u).includes('/tree'))
    const last = calls.at(-1)!
    const params = (last[1] as { params?: Record<string, string | number | undefined | (string | number)[]> })?.params
    expect(params?.filter).toBe('flaky==true')
  })
})
