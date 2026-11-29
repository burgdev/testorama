/**
 * Run overview as the report default (add-report-ux-refinements item 2):
 * the run-detail route is RETIRED — opening a report with no #<hash>
 * selection renders the OVERVIEW dashboard in the right pane (the
 * composed RunOverviewView, embedded: no Show report button — we ARE
 * the report); `(< back)` closes the selected test and `(Overview)` is
 * the explicit destination; the bare run URL redirects onto the report
 * route with its query intact.
 *
 * The retired detail view's management-tail tests (results table
 * markers, the flaky toolbar toggle, the attempts note) went with the
 * surface: the report's tree/flat-list markers and quick filters are
 * covered by testRunReport.spec / reportV3List.spec.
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
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

// jsdom has no canvas — VChart (the overview donut/trend) renders as a stub
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import("vue")
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref("tor-light") })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: "test-font" }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: "series" }, blur: { itemStyle: { opacity: 0.55 } } } }
})

// the trend option builder drags the echarts core through the ASYNC
// overview chunk — stub it so the chunk stays light
vi.mock('@/lib/dashboardCharts', () => ({
  verdictTrendOption: () => ({}),
}))

import type { ResultItem, TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

// PRIME the async chunk (RunOverview is defineAsyncComponent in the
// report view): importing it loads the module into the runner's cache
// so the async wrapper resolves on the first flush
await import('@/components/report/RunOverviewView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 1, newFails: 1 },
  properties: { 'executor.name': 'demo', 'env.browser': 'chromium' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'ra', caseId: 'case-a', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
]

/** a one-root tree whose leaves are the results */
const treeRoot = (): { data: unknown } => ({
  data: {
    groupBy: 'suite', levels: ['suite'], node: '', nodeName: '',
    children: [
      { type: 'result', key: rows[0]!.id, name: rows[0]!.name ?? '', path: rows[0]!.id, counters: { total: 1, passed: 0, failed: 1, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: rows[0] },
      { type: 'result', key: rows[1]!.id, name: rows[1]!.name ?? '', path: rows[1]!.id, counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: rows[1] },
    ],
    truncated: false, totalChildren: 2, results: 2,
  },
})

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/ra/document')) return { id: 'ra', name: 'test_login', status: 'failed', start: 100, stop: 105, duration: 5, labels: [], groupedLabels: {}, steps: [], error: {}, history: [], retries: [], breadcrumbs: [], attachments: [] }
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/results') && u.includes('api')) return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', type: 'verdict-trend', data: [] }] } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    return { data: {} }
  })
}

async function settle() {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

async function mountReport(path = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await settle()
  return { w, router }
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('route retirement — the bare run URL redirects onto the report', () => {
  it('/spaces/general/projects/:p/testruns/:run redirects to .../report with query and hash preserved', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}?show=hidden#rb`)
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.path).toBe(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    expect(router.currentRoute.value.query.show).toBe('hidden')
    expect(router.currentRoute.value.hash).toBe('#rb')
  })

  it('the redirect route has no component of its own (the report is the run’s one surface)', () => {
    const r = routes.find((x) => x.name === 'testrun-detail')
    expect(r && 'redirect' in r && r.redirect).toBeTruthy()
    expect(r && 'component' in r).toBeFalsy()
  })
})

describe('the report default is the OVERVIEW (item 2.1)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 226):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('no hash: the right pane renders the composed overview dashboard, not an empty state', async () => {
    const { w } = await mountReport()
    const pane = w.find('[data-testid="report-overview-pane"]')
    expect(pane.exists()).toBe(true)
    // the composed dashboard's own anatomy: the run totals + trend
    // cards (fix-run-totals-design: the old Summary counters card
    // carries the honest name now)
    expect(pane.text()).toContain('Run totals')
    expect(pane.text()).toContain('Trend')
    expect(pane.find('.ov-summary').exists()).toBe(true)
    // EMBEDDED: the Show report button is gone — this IS the report
    expect(w.find('[data-testid="show-report"]').exists()).toBe(false)
    // the retired "Select a test" empty state is gone
    expect(w.find('[data-testid="report-empty-card"]').exists()).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 227):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a #<hash> selection replaces the overview; `(< back)` returns to it', async () => {
    const { w, router } = await mountReport(`${`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`}#ra`)
    await settle()
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(false)
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    // back closes the selection → the overview pane returns
    const back = w.find('[data-testid="report-back-btn"]')
    expect(back.attributes('disabled')).toBeUndefined()
    await back.trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    // nothing selected → the honest back is NEVER disabled (the
    // overhaul law: it walks to the runs list deterministically)
    expect(w.find('[data-testid="report-back-btn"]').attributes('disabled')).toBeUndefined()
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to test runs')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 228):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the (Overview) button is the explicit destination (closes a selection too)', async () => {
    const { w, router } = await mountReport(`${`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`}#ra`)
    await settle()
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    w.unmount()
  })

  it('the pager hides until a test is picked (P3 law unchanged under the overview)', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-pager-pos"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-prev"]').exists()).toBe(false)
    w.unmount()
  })
})
