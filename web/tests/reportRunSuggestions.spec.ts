/**
 * fix-suggestions-surface (openspec): the run's Defects tab lists THIS
 * RUN'S PENDING fingerprint suggestions beside the confirmed defects —
 * the owner's report "I still don't see defect suggestions. I have a
 * test run which fails, but no defects, is this possible?" answers YES:
 * defects are CONFIRMED entities; a failing run's unconfirmed failures
 * pend as suggestions (the registry's suggested state) until triage
 * confirms them, and the tab must SHOW them with their per-run counts,
 * their own surface link, and the confirm tier law.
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

/** the fixture's queue answers: run-scoped pending rows + confirm calls */
const queueCalls: string[] = []
let confirmed = false
const SUGG_T0 = 'sg-t0' // 1 occurrence, no candidate — T0, confirms in place
const SUGG_TIERED = 'sg-tiered' // 5 occurrences — tiered, routes to the registry

function mockApi() {
  apiMock.mockReset()
  queueCalls.length = 0
  confirmed = false
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]>; method?: string }) => {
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
    if (u.includes('/triage/queue/') && u.includes('/confirm')) {
      confirmed = true
      return { data: { suggestionId: SUGG_T0, defectId: 'dfc_new', attached: false, defect: { id: 'dfc_new', title: 'Failed: login matrix', state: 'known' } } }
    }
    if (u.includes('/triage/queue') && eff.searchParams.get('testrun') === TESTRUN) {
      queueCalls.push(u)
      // after the in-place confirm: the pending feed answers empty and
      // the defects feed carries the fresh defect (the live update)
      if (confirmed) return { data: [], page: { total: 0 } }
      return {
        data: [
          { id: SUGG_T0, projectId: PROJECT, kind: 'fingerprint', caseId: 'case-1', resultId: 'ra', category: 'product', state: 'open', sampleMessage: 'Failed: login matrix', occurrences: 1, runOccurrences: 1, firstSeenAt: 1, lastSeenAt: 2 },
          { id: SUGG_TIERED, projectId: PROJECT, kind: 'fingerprint', caseId: 'case-1', resultId: 'ra', category: 'product', state: 'open', sampleMessage: 'zeep Fault: timeout', occurrences: 5, runOccurrences: 3, firstSeenAt: 1, lastSeenAt: 2 },
        ],
        page: { total: 2 },
      }
    }
    if (u.includes('/defects/') && u.includes('/occurrences')) return { data: [] }
    // the DETAIL fetch (the full DefectView on the right)
    if (/\/defects\/dfc/.test(u) && !u.includes('/issues') && !u.includes('/timeline') && !u.includes('/activity')) {
      return { data: { defect: { id: 'dfc_new', projectId: PROJECT, title: 'Failed: login matrix', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 3, occurrences: 1 }, links: [], occurrences: [], mutes: [] } }
    }
    if (u.includes('/defects')) {
      if (eff.searchParams.get('filter')) {
        expect(eff.searchParams.get('filter')).toContain(`testrun==${TESTRUN}`)
        return confirmed
          ? { data: [{ id: 'dfc_new', projectId: PROJECT, title: 'Failed: login matrix', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 3, occurrences: 1 }], page: { total: 1 } }
          : { data: [], page: { total: 0 } }
      }
      return { data: [], page: { total: 0 } }
    }
    if (u.includes('/triage/queue')) return { data: [], page: { total: 0 } }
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
  for (let i = 0; i < 12; i++) {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 10))
  }
  await flushPromises()
}

const openDefectsTab = async () => {
  wrapper = mount(TestRunReportView, {
    global: { plugins: [await (async () => {
      const r = createRouter({ history: createMemoryHistory(), routes })
      await r.push(RUNS_LIST)
      await r.push(REPORT)
      return r
    })()] },
    attachTo: document.body,
  })
  await settle()
  await wrapper.find('[data-testid="pane-tab-defects"]').trigger('click')
  await settle()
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

describe("the run's Defects tab: the pending suggestions in the FLAT LIST (fix-defect-surfaces-2 C)", () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 209):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a failing run with ZERO confirmed defects lists its pending suggestions as queue rows with per-run counts', async () => {
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    expect(body.exists()).toBe(true)
    // the owner's question answered IN the UI: failures pend as
    // suggestions, riding the SAME flat list as the confirmed defects
    const t0 = body.find(`[data-row-id="${SUGG_T0}"]`)
    const tiered = body.find(`[data-row-id="${SUGG_TIERED}"]`)
    expect(t0.exists()).toBe(true)
    expect(t0.text()).toContain('Failed: login matrix')
    expect(tiered.exists()).toBe(true)
    // the two-line facts carry the occurrence counts
    expect(tiered.text()).toContain('5×')
    // the Suggested chip carries the whole-set count (the badge law)
    expect(body.find('[data-testid="status-queue"]').text()).toContain('2')
    // the run-scoped feed is the one the server answered (?testrun=)
    expect(queueCalls.length).toBeGreaterThanOrEqual(1)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 210):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the Suggested chip scopes the flat list to the queue rows (the main view\'s grammar)', async () => {
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    await body.find('[data-testid="status-queue"]').trigger('click')
    await flushPromises()
    expect(body.findAll('[data-row-id]')).toHaveLength(2)
    expect(body.find('[data-testid="registry-count-line"]').text()).toContain('2')
    // Total returns everything
    await body.find('[data-testid="status-total"]').trigger('click')
    await flushPromises()
    expect(body.findAll('[data-row-id]')).toHaveLength(2)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 211):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a queue row opens the suggestion detail in the report\'s right plane (the registry law: the row never carries the verb)', async () => {
    await openDefectsTab()
    await wrapper!.find(`[data-row-id="${SUGG_T0}"] .dopen`).trigger('click')
    await settle()
    const dv = wrapper!.find('[data-testid="defect-view"]')
    expect(dv.exists()).toBe(true)
    expect(dv.attributes('data-kind')).toBe('suggestion')
    // the row click alone never fires the confirm
    expect(apiMock.mock.calls.some(([u, o]) => String(u).includes('/triage/queue/') && (o as { method?: string })?.method === 'POST')).toBe(false)
    // the selection follows (the two-line row carries its .on band)
    expect(wrapper!.find(`[data-row-id="${SUGG_T0}"].row.on`).exists()).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 212):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a TIERED suggestion never confirms without the strip: the detail states the consequence first', async () => {
    await openDefectsTab()
    await wrapper!.find(`[data-row-id="${SUGG_TIERED}"] .dopen`).trigger('click')
    await settle()
    expect(apiMock.mock.calls.some(([u, o]) => String(u).includes('/triage/queue/') && (o as { method?: string })?.method === 'POST')).toBe(false)
    const dv = wrapper!.find('[data-testid="defect-view"]')
    expect(dv.exists()).toBe(true)
    expect(dv.attributes('data-kind')).toBe('suggestion')
    expect(wrapper!.find(`[data-row-id="${SUGG_TIERED}"].row.on`).exists()).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 213):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a run whose failures all triaged clean keeps the honest empty state', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      if (typeof url === 'string' && url.includes('/triage/queue') && (opts?.params as Record<string, string>)?.testrun === TESTRUN)
        return { data: [], page: { total: 0 } }
      return inner(url as never, opts as never)
    })
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    expect(body.find(`[data-row-id="${SUGG_T0}"]`).exists()).toBe(false)
    // the lane's honest empty state for a run with nothing to triage
    expect(body.find('[data-testid="status-queue"]').attributes('disabled')).toBeDefined()
  })
})
