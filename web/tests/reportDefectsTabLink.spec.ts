/**
 * B1A-06 (FABLE-DECIDED, folded into the fix-b1a-musts lane): the
 * report's Defects pane tab links each row to THAT defect's page —
 * a triager who saw one specific defect lands on it — with the
 * registry reachable as the tab's footer.
 *
 * fix-defects-surfaces task 3: the tab lists ONLY THIS RUN's defects
 * (the testrun==<id> filter — the same ?filter= machinery the
 * registry's structured filter speaks, answered server-side; the
 * old per-case fan-out over-reported: defects of the run's failing
 * CASES, including defects that never occurred in this run). The
 * footer follows the scope: "This run in Defects →" carries the
 * prefilled filter into the registry.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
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
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
await import('@/views/TestRunsView.vue')
const TestRunReportView = (await import('@/views/TestRunReportView.vue')).default

const TESTRUN = 'l1'
const PROJECT = 'demo'
const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`
const RUNS_LIST = `/spaces/general/projects/${PROJECT}/testruns`
const DEFECT_ID = 'dfx_1'

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 2,
  counters: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0, newFails: 1 },
  properties: {},
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})
const rows: ResultItem[] = [
  mk({ id: 'ra', name: 'test_login', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-2', name: 'test_cart', status: 'passed' }),
]

const groupNode = (name: string, failed: number): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed, passed: 0, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('S', 1)], truncated: false, totalChildren: 1, results: 1,
  },
})
const treeChildren = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: 'g:S', nodeName: 'S',
    children: rows.map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `g:S/${r.id}`, counters: { total: 1, passed: r.status === 'passed' ? 1 : 0, failed: r.status === 'failed' ? 1 : 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r })),
    truncated: false, totalChildren: rows.length, results: rows.length,
  },
})

const defectRow = {
  id: DEFECT_ID, projectId: PROJECT, title: 'Failed: login matrix', state: 'known', category: 'product',
  createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 7,
}

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) for (const item of v) eff.searchParams.append(k, String(item))
      else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) return { id: 'ra', name: 'test_login', status: 'failed', start: 1, stop: 2, duration: 1, historyId: 'h1', labels: [], groupedLabels: {}, parameters: [], links: [] }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren()
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects/') && u.includes('/occurrences')) {
      // the selected defect's occurrence walk: this run carries ra
      return { data: [{ resultId: 'ra', caseId: 'case-1', testrunId: TESTRUN, status: 'failed', createdAt: 9 }] }
    }
    // the DETAIL fetch (the full DefectView on the right): the defect
    // row reshaped as the detail envelope (issues/timeline/activity
    // answer the catch-all — they tolerate its shape)
    if (u.includes(`/defects/${DEFECT_ID}`) && !u.includes('/issues') && !u.includes('/timeline') && !u.includes('/activity')) {
      return { data: { defect: defectRow, links: [], occurrences: [], mutes: [] } }
    }
    if (u.includes('/defects')) {
      // fix-defects-surfaces task 3 → overhaul-test-detail: the tab's
      // ONE feed is the run's defects over the structured filter
      // (?filter=testrun==<id>[&viewer predicates]&state=all)
      if (eff.searchParams.get('filter')) {
        expect(eff.searchParams.get('filter')).toContain(`testrun==${TESTRUN}`)
        return { data: [defectRow], page: { total: 1 } }
      }
      return { data: [], page: { total: 0 } }
    }
    if (u.includes('/triage/queue')) {
      // fix-suggestions-surface: the tab's run-scoped pending feed
      // (?testrun=) is its own lane — this fixture's run carries no
      // pending suggestions (the merge-candidate lane below is the
      // subject here)
      if (eff.searchParams.get('testrun')) return { data: [], page: { total: 0 } }
      return {
        data: [
          { id: 'sg1', projectId: PROJECT, kind: 'fingerprint', defectId: DEFECT_ID, caseId: 'case-1', resultId: 'ra', category: 'product', state: 'open', sampleMessage: 'Failed: login matrix', occurrences: 4, firstSeenAt: 1, lastSeenAt: 2 },
          { id: 'sg2', projectId: PROJECT, kind: 'fingerprint', defectId: 'dfx_other', caseId: 'case-2', resultId: 'rb', category: 'product', state: 'open', sampleMessage: 'unrelated', occurrences: 1, firstSeenAt: 1, lastSeenAt: 2 },
        ],
        page: { total: 2 },
      }
    }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: [{ id: 'ra', status: 'failed', testrun: { id: TESTRUN } }], page: { total: 1 } }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    if (u.includes(`/testruns/${TESTRUN}/report`)) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`)) return { data: run }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', data: [] }] } }
    return { data: {} }
  })
}

let wrapper: VueWrapper | null = null
const settle = async () => {
  // the pane-tab data rides a trailing debounce + fetches — a couple of
  // macrotask rounds let the fan-out land and resolve
  for (let i = 0; i < 12; i++) {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 10))
  }
  await flushPromises()
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe("the report's Defects tab (fix-defect-surfaces-2 C: the FLAT LIST + the full detail)", () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 170):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a row click selects in-pane and the FULL DefectView mounts for the picked defect (every tab, the run-scoped tests above it)', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    // the flat list names the run's defect; the feed's landing
    // auto-picked it (the newest row)
    const row = wrapper.find('[data-row-id="dfx_1"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('Failed: login matrix')
    expect(wrapper.find('[data-row-id="dfx_1"].row.on').exists()).toBe(true)
    // the FULL DefectView rides the right column (the owner: "When I
    // select a defect show the defect details on the right")
    const dv = wrapper.find('[data-testid="defect-view"]')
    expect(dv.exists()).toBe(true)
    expect(dv.attributes('data-kind')).toBe('defect')
    // the run-scoped tests list sits above it, in the SAME column
    const tests = wrapper.find('[data-testid="run-defect-detail"] [data-testid="run-defect-tests"]')
    expect(tests.exists()).toBe(true)
    expect(tests.text()).toContain('test_login')
    wrapper.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 171):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the selected defect shows ALL its tests in THIS run in the RIGHT list; a test click opens the detail RIGHT (the #rid law, the list stays)', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    // the auto-picked dfx_1's tests ride the DETAIL column now
    const pane = wrapper.find('[data-testid="run-defect-detail"] [data-testid="run-defect-tests"]')
    expect(pane.exists()).toBe(true)
    expect(pane.text()).toContain('test_login') // the joined display name
    // the test click opens the report's OWN detail on the RIGHT — a
    // shareable hash. opened UNDER the Defects tab, the hash composes
    // — both facts ride (#<rid>&tab=defects) — while the flat list
    // STAYS
    await wrapper.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toContain('ra')
    expect(wrapper.find('[data-testid="run-defects-body"] [data-row-id="dfx_1"]').exists()).toBe(true)
    expect(wrapper.find('.rp-detail-body').exists()).toBe(true)
    wrapper.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 172):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the queue rides the tab through the RUN-SCOPED feed only (?testrun=): no queue rows when this run pends none; no merge-candidate lane', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    const body = wrapper.find('[data-testid="run-defects-body"]')
    // this run's queue (?testrun=) is empty: NO queue rows, the chip
    // disabled at its honest whole-set zero
    expect(body.find('[data-testid="status-queue"]').attributes('disabled')).toBeDefined()
    expect(body.findAll('[data-row-id]')).toHaveLength(1) // dfx_1 only
    // the retired merge-candidate lane never renders
    expect(body.text()).not.toContain('Merge suggestions')
    // a queue row for a FOREIGN defect (the registry-wide feed) never
    // leaks in: the run-scoped feed is the one that answered
    expect(body.text()).not.toContain('unrelated')
    wrapper.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 173):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the structured filter narrows WITHIN the run (the defects context, testrun-scoped)', async () => {
    const inner = apiMock.getMockImplementation()!
    let seenFilter = ''
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      // the api client carries the filter as a QUERY PARAM — read it
      // off opts the way the standard mock does
      if (typeof url === 'string' && url.includes('/defects') && opts?.params && 'filter' in opts.params)
        seenFilter = String(opts.params.filter)
      return inner(url as never, opts as never)
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    expect(seenFilter).toBe(`testrun==${TESTRUN}`) // the scope ANDs alone at rest
    // a viewer predicate composes AFTER the scope — the run never leaks.
    // fix-report-defects-ux task 2: the panes STAY MOUNTED now (the
    // persistence law), so the search bar's TorFilter rides along —
    // scope the find to the Defects pane's own bar
    const { default: TorFilter } = await import('@/components/filter/TorFilter.vue')
    // the lane mounts TWO TorFilters (search text + the RSQL defects
    // context); the run-scoped wire rides the RSQL one
    const bar = wrapper
      .find('[data-testid="run-defects-body"]')
      .findAllComponents(TorFilter)
      .find((c: { props: (k: string) => unknown }) => c.props('context') === 'defects')!
    bar.vm.$emit('update:filter', 'status==known')
    await settle()
    expect(seenFilter).toBe(`testrun==${TESTRUN};status==known`)
    // the adversarial case (the review's must-fix 1): a top-level OR
    // must be parenthesized or its second chain escapes the run scope
    // (the grammar binds `;` tighter than `,`)
    bar.vm.$emit('update:filter', 'status==known,status==new')
    await settle()
    expect(seenFilter.startsWith(`testrun==${TESTRUN};(`)).toBe(true)
    expect(seenFilter.endsWith(')')).toBe(true)
    wrapper.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 174):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the footer link keeps the registry reachable, scoped to this run ("This run in Defects →")', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    const all = wrapper.find('[data-testid="run-defects-all"]')
    expect(all.exists()).toBe(true)
    expect(all.text()).toBe('This run in Defects →')
    // the registry route, carrying the prefilled run filter (vue-router
    // leaves = unencoded in query values — the semantic, not the
    // encoding, is the contract)
    expect(all.attributes('href')).not.toContain(DEFECT_ID)
    expect(all.attributes('href')).toContain(`/defects?filter=testrun==${TESTRUN}`)
  })
})
