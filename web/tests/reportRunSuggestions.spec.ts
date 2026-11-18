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
  wrapper = mount((await import('@/views/TestRunReportView.vue')).default, {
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

describe("the run's Defects tab: the PENDING suggestions lane (fix-suggestions-surface)", () => {
  it('a failing run with ZERO confirmed defects lists its pending suggestions with per-run counts', async () => {
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    expect(body.exists()).toBe(true)
    // the owner's question answered IN the UI: failures pend as suggestions
    expect(body.text()).toContain('Pending suggestions from this run')
    expect(body.text()).toContain('Failed: login matrix')
    expect(body.text()).toContain('zeep Fault: timeout')
    // per-run counts: the tiered row shows 3 in this run beside its 5 total
    const tiered = body.find(`[data-testid="run-suggest-row-${SUGG_TIERED}"]`)
    expect(tiered.text()).toContain('3 in this run')
    expect(tiered.text()).toContain('5 total')
    // the run-scoped feed is the one the server answered (?testrun=)
    expect(queueCalls.length).toBeGreaterThanOrEqual(1)
  })

  it("each pending row links to the suggestion's own surface (the registry ?s= deep link)", async () => {
    await openDefectsTab()
    const open = wrapper!.find(`[data-testid="run-suggest-open-${SUGG_T0}"]`)
    expect(open.exists()).toBe(true)
    expect(open.attributes('href')).toContain(`/defects?`)
    expect(open.attributes('href')).toContain(`s=${SUGG_T0}`)
    expect(decodeURIComponent(open.attributes('href')!)).toContain('status=queue')
  })

  it('a T0 suggestion confirms in place; the lists update live (the defect lands as the picker pick)', async () => {
    await openDefectsTab()
    const confirm = wrapper!.find(`[data-testid="run-suggest-confirm-${SUGG_T0}"]`)
    expect(confirm.exists()).toBe(true)
    await confirm.trigger('click')
    await settle()
    // the POST fired exactly once
    const posts = apiMock.mock.calls.filter(([u, o]) => String(u).includes('/triage/queue/') && (o as { method?: string })?.method === 'POST')
    expect(posts.length).toBe(1)
    // LIVE UPDATE (fix-defect-tab-ux: the confirmed rows ride the
    // PICKER now): the refetched feed lands the fresh defect — the
    // auto-pick hands it the picker (newest updatedAt), its tests list
    // below; the popup carries the row for the manual path
    expect(wrapper!.find('[data-testid="run-defect-picker"]').text()).toContain('Failed: login matrix')
    await wrapper!.find('[data-testid="run-defect-picker"]').trigger('click')
    await settle()
    expect(wrapper!.find('[data-testid="run-defect-row-dfc_new"]').exists()).toBe(true)
    // and the pending row is gone (the feed refetched empty)
    expect(wrapper!.find(`[data-testid="run-suggest-row-${SUGG_T0}"]`).exists()).toBe(false)
  })

  it('a TIERED suggestion never confirms inline — the registry detail owns the strip', async () => {
    await openDefectsTab()
    expect(wrapper!.find(`[data-testid="run-suggest-confirm-${SUGG_TIERED}"]`).exists()).toBe(false)
    // the open-the-surface link is the tiered row's path (the strip lives there)
    const open = wrapper!.find(`[data-testid="run-suggest-open-${SUGG_TIERED}"]`)
    expect(open.exists()).toBe(true)
  })

  it('a run whose failures all triaged clean keeps the honest empty state', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      if (typeof url === 'string' && url.includes('/triage/queue') && (opts?.params as Record<string, string>)?.testrun === TESTRUN)
        return { data: [], page: { total: 0 } }
      return inner(url as never, opts as never)
    })
    await openDefectsTab()
    const body = wrapper!.find('[data-testid="run-defects-body"]')
    expect(body.text()).not.toContain('Pending suggestions from this run')
    expect(body.text()).toContain('No defects in this run')
  })
})
