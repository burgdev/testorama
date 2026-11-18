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
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, SERIES_EMPHASIS: { emphasis: { focus: 'series' } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
await import('@/views/TestRunsView.vue')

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
  const View = (await import('@/views/TestRunReportView.vue')).default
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

describe('the Defects tab picker composition (fix-defect-tab-ux)', () => {
  it('the feed landing PICKS the first defect: the picker names it, its tests list LEFT, the overview rides right', async () => {
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    expect(body.exists()).toBe(true)
    // the picker names the auto-picked newest defect
    const picker = wrapper!.find('[data-testid="run-defect-picker"]')
    expect(picker.exists()).toBe(true)
    expect(picker.text()).toContain('Failed: login matrix')
    // the picked defect's tests live in the LEFT pane now, under the picker
    const list = body.find('[data-testid="run-defect-tests"]')
    expect(list.exists()).toBe(true)
    expect(list.text()).toContain('test_login')
    expect(body.find('[data-testid="run-defect-test-ra"]').exists()).toBe(true)
    // no test open: the right plane is the run overview (the Meta-tab
    // precedent), never a defect block
    expect(wrapper!.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
  })

  it('a test click opens the detail RIGHT while the list STAYS (never covered, the open row marked)', async () => {
    const router = await openDefectsTab()
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
    // the left list still lists the defect's tests
    const list = wrapper!.find('[data-testid="run-defects-body"] [data-testid="run-defect-tests"]')
    expect(list.exists()).toBe(true)
    expect(list.text()).toContain('test_login')
    // the open row carries its selected state
    expect(wrapper!.find('[data-testid="run-defect-test-ra"]').classes()).toContain('sel')
    // and the right plane shows the test's own detail
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(true)
  })

  it('switching defects with a test OPEN never needs a close first: the list swaps, a non-member test clears honestly', async () => {
    const router = await openDefectsTab()
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
    // pick dfx_2 through the picker (its tests do NOT include ra)
    await wrapper!.find('[data-testid="run-defect-picker"]').trigger('click')
    await settle()
    await wrapper!.find('[data-testid="run-defect-row-dfx_2"]').trigger('click')
    await settle()
    // the list switched to dfx_2's tests — no close gesture happened
    const list = wrapper!.find('[data-testid="run-defects-body"] [data-testid="run-defect-tests"]')
    expect(list.exists()).toBe(true)
    expect(list.text()).toContain('test_payment')
    expect(list.text()).not.toContain('test_login')
    // ra is not dfx_2's test: the selection cleared honestly (the
    // dismissal law — the hash's rid replaced away, no history entry)
    expect(ridOf(router.currentRoute.value.hash)).toBe('')
    expect(wrapper!.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
  })

  it('the MEMBERSHIP law: an open test SURVIVES the switch into a defect whose tests include it', async () => {
    const router = await openDefectsTab()
    await wrapper!.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    // dfx_3's tests include ra: the open test survives the switch
    await wrapper!.find('[data-testid="run-defect-picker"]').trigger('click')
    await settle()
    await wrapper!.find('[data-testid="run-defect-row-dfx_3"]').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(true)
    expect(wrapper!.find('[data-testid="run-defects-body"] [data-testid="run-defect-tests"]').text()).toContain('test_payment')
    // and the picker names the new defect
    expect(wrapper!.find('[data-testid="run-defect-picker"]').text()).toContain('Failed: login and payment')
  })

  it('a deep-linked test the auto-picked defect does NOT contain still survives (the background pick never closes a detail)', async () => {
    // the demo-proven trap (the sweep's report-retries capture): a
    // #<rid> deep link whose test is NOT the auto-picked first
    // defect's was cleared ~500ms after boot — the feed's landing
    // auto-pick enforced membership on a pick the viewer never made
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`${REPORT}#rc`)
    const View = (await import('@/views/TestRunReportView.vue')).default
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('rc')
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(true)
    // the tab data landed in the background (the auto-pick happened —
    // dfx_1, whose tests are ra only) and STILL the open rc stays
    await wrapper!.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('rc')
    expect(wrapper!.find('.rp-detail-body').exists()).toBe(true)
  })

  it('the back law stays pinned: Back from a defect-tab test lands on the defect tab with its list intact', async () => {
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
    expect(wrapper!.find('[data-testid="run-defects-body"] [data-testid="run-defect-tests"]').exists()).toBe(true)
    // Forward re-opens the detail (the deep-link law)
    router.forward()
    await settle()
    expect(ridOf(router.currentRoute.value.hash)).toBe('ra')
  })

  it('the honest loading: the defects feed and the occurrence walk render skeletons while deferred', async () => {
    let releaseDefects!: () => void
    gateDefects = new Promise((res) => (releaseDefects = res))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = (await import('@/views/TestRunReportView.vue')).default
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    // the feed is deferred: the picker area renders its skeleton, no rows
    expect(wrapper.find('[data-testid="run-defects-loading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="run-defect-picker"]').exists()).toBe(false)
    releaseDefects()
    await settle()
    expect(wrapper.find('[data-testid="run-defects-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="run-defect-picker"]').text()).toContain('Failed: login matrix')

    // the occurrence walk defers next: the test list area skeletons
    let releaseOccurrences!: () => void
    gateOccurrences = new Promise((res) => (releaseOccurrences = res))
    await wrapper.find('[data-testid="run-defect-picker"]').trigger('click')
    await settle()
    await wrapper.find('[data-testid="run-defect-row-dfx_2"]').trigger('click')
    await new Promise((r) => setTimeout(r, 30))
    expect(wrapper.find('[data-testid="run-defects-body"] [data-testid="run-defect-tests-loading"]').exists()).toBe(true)
    releaseOccurrences()
    await settle()
    expect(wrapper.find('[data-testid="run-defects-body"] [data-testid="run-defect-tests-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="run-defects-body"]').text()).toContain('test_payment')
  })

  it('the DEBOUNCE FLUSH: opening the Defects tab fires the feed NOW, not at the trailing 250ms (the timing numbers named the pause)', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = (await import('@/views/TestRunReportView.vue')).default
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
  it('the tests tree and the flat set skeleton their first load (never a text-only pause)', async () => {
    let releaseTree!: () => void
    let releaseResults!: () => void
    gateTree = new Promise((res) => (releaseTree = res))
    gateResults = new Promise((res) => (releaseResults = res))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = (await import('@/views/TestRunReportView.vue')).default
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

  it("the Meta and Attachments tabs skeleton the envelope's first load", async () => {
    let releaseRun!: () => void
    gateRun = new Promise((res) => (releaseRun = res))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = (await import('@/views/TestRunReportView.vue')).default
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

  it("the test detail's document fetch renders the detail's own shape (the owner's report 3)", async () => {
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
