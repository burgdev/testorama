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
    if (u.includes('/defects')) {
      // fix-defects-surfaces task 3: the tab's ONE feed is the run's
      // defects — ?filter=testrun==<id>&state=all (the per-case fan-out
      // is retired). A foreign /defects call still answers honestly.
      if (eff.searchParams.get('filter')) {
        expect(eff.searchParams.get('filter')).toBe(`testrun==${TESTRUN}`)
        return { data: [defectRow], page: { total: 1 } }
      }
      return { data: [], page: { total: 0 } }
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

describe("the report's Defects pane tab (B1A-06: rows open the defect, the registry is the footer)", () => {
  it('a defect row links to the DEFECT DETAIL route carrying the defect id', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = (await import('@/views/TestRunReportView.vue')).default
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    const link = wrapper.find('.rp-defect-title')
    expect(link.exists()).toBe(true)
    expect(link.text()).toContain('Failed: login matrix')
    // the href carries the defect's own page, not the registry
    expect(link.attributes('href')).toContain(`/defects/${DEFECT_ID}`)
  })

  it('the footer link keeps the registry reachable, scoped to this run ("This run in Defects →")', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(REPORT)
    const View = (await import('@/views/TestRunReportView.vue')).default
    wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    const all = wrapper.find('.rp-defects-all')
    expect(all.exists()).toBe(true)
    expect(all.text()).toBe('This run in Defects →')
    // the registry route, carrying the prefilled run filter (vue-router
    // leaves = unencoded in query values — the semantic, not the
    // encoding, is the contract)
    expect(all.attributes('href')).not.toContain(DEFECT_ID)
    expect(all.attributes('href')).toContain(`/defects?filter=testrun==${TESTRUN}`)
  })
})
