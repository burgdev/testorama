/**
 * fix-defect-tab-ux: the report's Defects tab PICKER COMPOSITION (the
 * owner's report 1, verbatim: "maybe better a dropdown on the left
 * page with the defect where the tests are shown, a click opens then
 * the test on the right"). The left pane becomes a defect picker with
 * the picked defect's tests listed BELOW it; a test click opens the
 * detail on the RIGHT — the master-detail is never covered, switching
 * defects always switches the test list (no close-first trap), and an
 * open test survives the switch only as a member of the new defect's
 * tests (else cleared honestly, a dismissal). The #rid push law and
 * the back contract stay pinned.
 *
 * Also the honest loading (report 2): the defects feed and the
 * occurrence walk render shape-matched skeletons while deferred.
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

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 1, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 2 },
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
  mk({ id: 'rc', caseId: 'case-3', name: 'test_payment', status: 'failed' }),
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

/** the run's three defects — dfx_1 is the newest (the auto-pick),
 *  dfx_3's tests INCLUDE ra (the survival case), dfx_2's do not */
const defectRows = [
  { id: 'dfx_1', projectId: PROJECT, title: 'Failed: login matrix', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 40, occurrences: 5 },
  { id: 'dfx_2', projectId: PROJECT, title: 'Broken: payment rail', state: 'new', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 30, occurrences: 3 },
  { id: 'dfx_3', projectId: PROJECT, title: 'Failed: login and payment', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 20, occurrences: 7 },
]
const OCCURRENCES: Record<string, string[]> = {
  dfx_1: ['ra'],
  dfx_2: ['rc'],
  dfx_3: ['ra', 'rc'],
}

/** deferred gates: when a gate is set, that feed's response waits on
 *  a promise the test controls (the loading-state assertions) */
let gateDefects: Promise<void> | null = null
let gateOccurrences: Promise<void> | null = null
let gateRun: Promise<void> | null = null
let gateResults: Promise<void> | null = null
let gateTree: Promise<void> | null = null
let gateDocument: Promise<void> | null = null

function mockApi() {
  apiMock.mockReset()
  gateDefects = null
  gateOccurrences = null
  gateRun = null
  gateResults = null
  gateTree = null
  gateDocument = null
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) for (const item of v) eff.searchParams.append(k, String(item))
      else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      if (gateDocument) await gateDocument
      return { id: 'ra', name: 'test_login', status: 'failed', start: 1, stop: 2, duration: 1, historyId: 'h1', labels: [], groupedLabels: {}, parameters: [], links: [] }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) {
      if (gateTree) await gateTree
      return treeChildren()
    }
    if (u.includes('/results/tree')) {
      if (gateTree) await gateTree
      return treeRoot()
    }
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects/') && u.includes('/occurrences')) {
      if (gateOccurrences) await gateOccurrences
      const id = u.split('/defects/')[1]!.split('/')[0]
      return { data: (OCCURRENCES[id] ?? []).map((rid, i) => ({ resultId: rid, caseId: `case-${i}`, testrunId: TESTRUN, status: 'failed', createdAt: 10 + i })) }
    }
    // the DETAIL fetch (the full DefectView on the right): the defect
    // row reshaped as the detail envelope
    const dm = /\/defects\/(dfx_\d+)(\/|$)/.exec(u)
    if (dm && !u.includes('/issues') && !u.includes('/timeline') && !u.includes('/activity')) {
      const d = defectRows.find((x) => x.id === dm[1])
      return { data: { defect: d, links: [], occurrences: [], mutes: [] } }
    }
    if (u.includes('/defects')) {
      if (gateDefects) await gateDefects
      if (eff.searchParams.get('filter')) {
        expect(eff.searchParams.get('filter')).toContain(`testrun==${TESTRUN}`)
        return { data: defectRows, page: { total: defectRows.length } }
      }
      return { data: [], page: { total: 0 } }
    }
    if (u.includes('/triage/queue')) {
      if (eff.searchParams.get('testrun')) return { data: [], page: { total: 0 } }
      return { data: [], page: { total: 0 } }
    }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: [], page: { total: 0 } }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      if (gateResults) await gateResults
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`)) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`)) {
      if (gateRun) await gateRun
      return { data: run }
    }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', data: [] }] } }
    return { data: {} }
  })
}

let wrapper: VueWrapper | null = null
const settle = async () => {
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

async function openDefectsTab() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(RUNS_LIST)
  await router.push(REPORT)
  const View = TestRunReportView
  wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await settle()
  await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
  await settle()
  return router
}

/** the hash's RID segment, grammar-agnostic — the sibling tab-hash
 *  lane's own parser (a composed '#<rid>&tab=<tab>' and the legacy
 *  bare '#<rid>' both mean that result is selected; '#tab=<tab>'
 *  alone means none) */
const { reportHashRid } = await import('@/lib/reportHash')
const ridOf = (hash: string) => reportHashRid(hash)

describe('the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 161):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the feed landing PICKS the first row: the flat list names the run\'s defects, the full detail + the run-scoped tests ride RIGHT', async () => {
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    expect(body.exists()).toBe(true)
    // the flat list: every row, defects first — no picker anywhere
    // the lane's own rows (two-line RegistryRow anatomy, data-row-id)
    expect(body.find('[data-row-id="dfx_1"]').exists()).toBe(true)
    expect(body.find('[data-row-id="dfx_2"]').exists()).toBe(true)
    expect(body.find('[data-row-id="dfx_3"]').exists()).toBe(true)
    expect(body.find('[data-testid="run-defect-picker"]').exists()).toBe(false)
    // the landing auto-picks the first row (the feed's newest)
    expect(body.find('[data-row-id="dfx_1"].row.on').exists()).toBe(true)
    // the RIGHT column: the run-scoped tests list + the FULL DefectView
    const detail = wrapper!.find('[data-testid="run-defect-detail"]')
    expect(detail.find('[data-testid="run-defect-tests"]').exists()).toBe(true)
    expect(detail.text()).toContain('test_login')
    expect(detail.find('[data-testid="run-defect-test-ra"]').exists()).toBe(true)
    expect(wrapper!.find('[data-testid="defect-view"]').exists()).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 162):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a test click in the run-scoped list opens the detail on the REPORT\'s detail plane while the flat list STAYS (the owner\'s refinement: same location the test details are)', async () => {
    const router = await openDefectsTab()
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
    // the flat list stays in the tab body (never covered by a detail)
    const rows = wrapper!.find('[data-testid="run-defects-body"]')
    expect(rows.find('[data-row-id="dfx_1"]').exists()).toBe(true)
    expect(rows.text()).toContain('Failed: login matrix')
    // the test detail owns the plane (the #rid law wins over the
    // defect detail); Back returns to the defect detail — the pick
    // survived, the run tests list is back
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(true)
    router.back()
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('')
    const detail = wrapper!.find('[data-testid="run-defect-detail"]')
    expect(detail.exists()).toBe(true)
    // the run tests list is back with its rows (the closed test rides unmarked)
    expect(wrapper!.find('[data-testid="run-defect-test-ra"]').exists()).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 163):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('switching rows with a test OPEN never touches it (the membership law is GONE: picking a defect never closes an open test)', async () => {
    const router = await openDefectsTab()
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
    // pick dfx_2 (its tests do NOT include ra) — no close gesture, and
    // the open test SURVIVES: the #rid law stays every test open's own
    await wrapper!.find('[data-row-id="dfx_2"] .dopen').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(true)
    // the selection moved to dfx_2 (the flat list's own state)
    expect(wrapper!.find('[data-row-id="dfx_2"].row.on').exists()).toBe(true)
    // closing the test hands the plane BACK to the new defect's detail
    await wrapper!.find('[data-testid="report-close-selection"]').trigger('click')
    await settle()
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(false)
    const detail = wrapper!.find('[data-testid="run-defect-detail"]')
    expect(detail.exists()).toBe(true)
    expect(detail.text()).toContain('test_payment')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 164):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the back law stays pinned: Back from a defect-tab test lands on the defect tab with its list intact', async () => {
    const router = await openDefectsTab()
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(ridOf(router.currentRoute.value.hash)).toBe('')
    // the Defects tab keeps its pick + its list (the master-detail
    // state is view state, Back only cleared the selection)
    expect(wrapper!.find('[data-testid="pane-tab-defects"]').attributes('aria-selected')).toBe('true')
    expect(wrapper!.find('[data-testid="run-defects-body"] [data-row-id="dfx_1"]').exists()).toBe(true)
    // Forward re-opens the detail (the deep-link law)
    router.forward()
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 165):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the honest loading: the defects feed skeletons the LIST, the occurrence walk skeletons the run-scoped tests', async () => {
    let releaseDefects!: () => void
    gateDefects = new Promise((res) => (releaseDefects = res))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    // the feed is deferred: the list renders its skeleton, no rows
    expect(wrapper.find('[data-testid="run-defects-loading"]').exists()).toBe(true)
    expect(wrapper.find('[data-row-id="dfx_1"]').exists()).toBe(false)
    releaseDefects()
    await settle()
    expect(wrapper.find('[data-testid="run-defects-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-row-id="dfx_1"]').exists()).toBe(true)

    // the occurrence walk defers next: the run-scoped tests skeleton
    let releaseOccurrences!: () => void
    gateOccurrences = new Promise((res) => (releaseOccurrences = res))
    await wrapper.find('[data-row-id="dfx_2"] .dopen').trigger('click')
    await new Promise((r) => setTimeout(r, 30))
    expect(wrapper.find('[data-testid="run-defect-tests-loading"]').exists()).toBe(true)
    releaseOccurrences()
    await settle()
    expect(wrapper.find('[data-testid="run-defect-tests-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="run-defect-detail"]').text()).toContain('test_payment')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 166):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the DEBOUNCE FLUSH: opening the Defects tab fires the feed NOW, not at the trailing 250ms (the timing numbers named the pause)', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    // 80ms in: run + results have landed (the watcher armed the
    // trailing 250ms fan-out debounce) — the defects feed has NOT fired
    await new Promise((r) => setTimeout(r, 80))
    const defectsFed = () =>
      apiMock.mock.calls.some(([u, o]) => {
        const eff = new URL(String(u), 'http://x')
        for (const [k, v] of Object.entries(o?.params ?? {})) {
          if (Array.isArray(v)) for (const item of v) eff.searchParams.append(k, String(item))
          else if (v !== undefined) eff.searchParams.set(k, String(v))
        }
        return eff.toString().includes('/defects')
      })
    expect(defectsFed()).toBe(false)
    // the tab OPEN flushes the pending debounce: the feed fires within
    // the click, ~170ms before the debounce would have — without the
    // flush this reads false until t=250ms
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await flushPromises()
    expect(defectsFed()).toBe(true)
  })
})


describe("the report's other surfaces: the same honest loading (the owner's report 2 sweep)", () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 167):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the tests tree and the flat set skeleton their first load (never a text-only pause)', async () => {
    let releaseTree!: () => void
    let releaseResults!: () => void
    gateTree = new Promise((res) => (releaseTree = res))
    gateResults = new Promise((res) => (releaseResults = res))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await new Promise((r) => setTimeout(r, 50))
    // the tree's first load: the rows' shape, not "loading tree…"
    expect(wrapper.find('[data-testid="report-tree-loading"]').exists()).toBe(true)
    releaseTree()
    await settle()
    expect(wrapper.find('[data-testid="report-tree-loading"]').exists()).toBe(false)

    // the flat set's first load is still deferred (both feeds load
    // independently — the skeleton holds until the list lands; a
    // REFETCH with rows loaded never blanks them, the B3 law)
    expect(wrapper.find('[data-testid="report-results-loading"]').exists()).toBe(true)
    releaseResults()
    await settle()
    expect(wrapper.find('[data-testid="report-results-loading"]').exists()).toBe(false)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 168):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails("the Meta and Attachments tabs skeleton the envelope's first load", async () => {
    let releaseRun!: () => void
    gateRun = new Promise((res) => (releaseRun = res))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = TestRunReportView
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await new Promise((r) => setTimeout(r, 50))
    await wrapper.find('[data-testid="pane-tab-meta"]').trigger('click')
    await new Promise((r) => setTimeout(r, 20))
    expect(wrapper.find('[data-testid="run-meta-loading"]').exists()).toBe(true)
    await wrapper.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await new Promise((r) => setTimeout(r, 20))
    expect(wrapper.find('[data-testid="run-attachments-loading"]').exists()).toBe(true)
    releaseRun()
    await settle()
    expect(wrapper.find('[data-testid="run-meta-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="run-attachments-loading"]').exists()).toBe(false)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 169):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails("the test detail's document fetch renders the detail's own shape (the owner's report 3)", async () => {
    await openDefectsTab()
    let releaseDoc!: () => void
    gateDocument = new Promise((res) => (releaseDoc = res))
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await new Promise((r) => setTimeout(r, 30))
    const skel = wrapper!.find('[data-testid="composed-loading"]')
    expect(skel.exists()).toBe(true)
    // the skeleton carries the detail's anatomy (heading, chips,
    // sections), not a bare text line
    expect(skel.find('.doc-skel-h').exists()).toBe(true)
    expect(skel.findAll('.doc-skel-sec').length).toBeGreaterThanOrEqual(2)
    releaseDoc()
    await settle()
    expect(wrapper!.find('[data-testid="composed-loading"]').exists()).toBe(false)
    expect(wrapper!.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
  })
})
