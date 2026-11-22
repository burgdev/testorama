/**
 * The back-navigation law of the report's test-detail selection
 * (owner report 2026-11-09, verbatim: "On a test detail the < back
 * button does not work" — recorded in add-defect-view-refactoring's
 * proposal; this spec pins the actual broken navigation, measured
 * against the parity oracle first).
 *
 * The oracle (vendored awesome dist, internal/reports/vendor/awesome):
 * opening a test result PUSHES a history entry (its result-open
 * navigation passes no `replace`; only in-detail tab switches use
 * `replace:!0`). Browser Back from an open test therefore deselects
 * and returns to the overview INSIDE the report.
 *
 * Testorama's #<resultId> selection wrote the hash with REPLACE-only,
 * hash-only locations — two broken affordances:
 *   1. Back from a test detail EXITS the report (no entry to return
 *      to) — the owner's "< back button does not work".
 *   2. vue-router re-derives the query from the given location alone:
 *      a `{hash}`-only location drops ?nav=0 / ?show=hidden — a bare
 *      embed spontaneously grows the app shell on select, a hidden-run
 *      deep link loses its maintainer flag mid-session.
 *
 *   back-push      tree/failure-group opens PUSH (Back → overview);
 *                  prev/next stepping REPLACES (arrows never spam)
 *   query-kept     every selection hash write carries route.query
 *   in-app back    `(< back)` still clears (regression guard)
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
// jsdom has no canvas — the overview pane's VChart stubs out (the
// overview mounts inside the report view whenever nothing is selected)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import("vue")
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref("tor-light") })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: "test-font" }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: "series" }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
// PRE-LOAD the lazy route targets the probes navigate through
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'
const RUNS_LIST = `/spaces/general/projects/${PROJECT}/testruns`
const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 2, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 4, flaky: 1, newFails: 1 },
  properties: { 'executor.name': 'demo', 'env.browser': 'chromium' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed', isLatest: true }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed', isLatest: true }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_flaky', status: 'passed', flaky: true }),
  mk({ id: 'rd', caseId: 'case-d', name: 'test_broken', status: 'broken', retryOf: 'rz' }),
]

const groupNode = (name: string, failed: number, passed: number): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('Failing suite', 1, 0), groupNode('Passing suite', 0, 2)],
    truncated: false, totalChildren: 2, results: 4,
  },
})
const treeChildren = (node: string): { data: TreeResult } => {
  const name = decodeURIComponent(node.replace(/^g:/, ''))
  const kids: TreeNode[] =
    name === 'Failing suite'
      ? [rows[0]!, rows[1]!].map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `${node}/${r.id}`, counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r }))
      : [rows[2]!, rows[3]!].map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `${node}/${r.id}`, counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r }))
  return { data: { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: name, children: kids, truncated: false, totalChildren: kids.length, results: kids.length } }
}

const detailDoc = {
  id: 'ra', name: 'test_login', fullName: 'test_demo#test_login',
  status: 'failed', start: 100, stop: 105, duration: 5, historyId: 'h1',
  labels: [], groupedLabels: {}, parameters: [], links: [],
}

/** same mock surface as testRunReport.spec.ts: run envelope, flat list,
 *  tree (+children), per-result document, search index — minimal here,
 *  the back law never reads the heavy endpoints */
function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) {
        for (const item of v) eff.searchParams.append(k, String(item))
      } else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      const row = rows.find((r) => r.id === rid)
      return { ...detailDoc, id: rid, name: row?.name ?? '' }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/testcases/') && u.includes('/results')) {
      return { data: [{ id: 'ra', status: 'failed', testrun: { id: TESTRUN } }], page: { total: 1 } }
    }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const rid = decodeURIComponent(flt.slice(4))
        return { data: rows.filter((r) => r.id === rid), page: { total: 1 } }
      }
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    return { data: {} }
  })
}

/** mount with a REAL prior page behind the report (the back probes
 *  need a second history entry to prove Back stays INSIDE the report) */
async function mountReport(priorPage: string, path = REPORT) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(priorPage)
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** click the Failing suite's auto-expanded first leaf (test_login) */
async function clickFirstLeaf(w: Awaited<ReturnType<typeof mountReport>>['w']) {
  const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
  expect(leaf).toBeTruthy()
  await leaf!.trigger('click')
  await settle()
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('the back law of the #<resultId> selection (owner report: "< back does not work")', () => {
  it('opening a test PUSHES: browser Back from the detail returns to the report overview (awesome parity), never out of the report', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(false)
    // THE pin: Back lands on the SAME report, selection cleared —
    // with a replace-written hash there is no entry to return to and
    // Back exits to the runs list instead
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    // and Forward re-opens the detail (the hash watcher's deep-link law)
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    w.unmount()
  })

  it('every selection hash write KEEPS the URL query (?nav=0 bare embed, ?show=hidden maintainer deep link)', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}?nav=0&show=hidden`)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    // vue-router re-derives the query from the given location alone —
    // a `{hash}`-only location silently drops both flags
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    // the in-app (< back) keeps them too: dismissal is not a query reset
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })

  it('prev/next stepping REPLACES (arrows never pile history entries): Back after a walk lands on the overview', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w) // a real OPEN: its push is the walk's base entry
    expect(router.currentRoute.value.hash).toBe('#ra')
    await w.find('[data-testid="report-next"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rb')
    await w.find('[data-testid="report-next"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rc')
    // one entry per OPEN, none per STEP: Back returns to the unselected
    // report, not through every stepped selection
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    w.unmount()
  })

  it('the DEFECT-TEST drill-down opens as its own history entry (Back returns inside the report)', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/defects/') && u.includes('/occurrences'))
        return { data: [{ resultId: 'rd', caseId: 'case-d', testrunId: TESTRUN, status: 'broken', createdAt: 5 }] }
      if (u.includes('/defects') && u.includes('api'))
        return { data: [{ id: 'dfx1', projectId: 'demo', title: 'boom group', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 2 }], page: { total: 1 } }
      return inner(u, opts as never)
    })
    const { w, router } = await mountReport(RUNS_LIST)
    await new Promise((r) => setTimeout(r, 400)) // the debounced tab data
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await new Promise((r) => setTimeout(r, 60))
    // fix-report-tab-hash: the tab click PUSHED its own hash entry
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    // fix-defect-tab-ux: the feed's landing auto-picked dfx1 — its
    // tests list LEFT under the picker; the picker opens for a MANUAL
    // re-pick (the popup is where the rows live now)
    await w.find('[data-testid="run-defect-picker"]').trigger('click')
    await new Promise((r) => setTimeout(r, 30))
    await w.find('[data-testid="run-defect-row-dfx1"]').trigger('click')
    await new Promise((r) => setTimeout(r, 60))
    expect(w.find('[data-testid="run-defect-tests"]').exists()).toBe(true)
    await w.find('[data-testid="run-defect-test-rd"]').trigger('click')
    await settle()
    // the open COMPOSES: the rid and the tab both ride the hash (the
    // legacy #<rid> stays the canonical Tests-tab form)
    expect(router.currentRoute.value.hash).toBe('#rd&tab=defects')
    // Back returns INSIDE the report (to the defect's test list — the
    // tab hash is its entry), and Forward re-opens the detail — the
    // deep-link law
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(w.find('[data-testid="run-defect-tests"]').exists()).toBe(true)
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rd&tab=defects')
    w.unmount()
  })

  it('a TAB click pushes its own history entry (fix-report-tab-hash): Back walks the tab history inside the report', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    await w.find('[data-testid="pane-tab-meta"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta')
    // Back pops the Meta entry INSIDE the report — the prior tab
    // returns (the owner: "...I was in another tab, moved somewhere
    // else with a link and use the back button"), never out of it
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(w.find('[data-testid="pane-tab-defects"]').attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="run-defects-body"]').exists()).toBe(true)
    w.unmount()
  })

  it('REGRESSION GUARD: the in-app (< back) closes the selection to the overview — and NEVER disables (the honest back)', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    const back = w.find('[data-testid="report-back-btn"]')
    expect(back.attributes('disabled')).toBeUndefined()
    await back.trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    // THE OVERHAUL PIN (the owner: "The back button does not work in a
    // test run" — the entry posture URL has no hash): still enabled,
    // and the click goes DETERMINISTICALLY to the project's runs list
    expect(w.find('[data-testid="report-back-btn"]').attributes('disabled')).toBeUndefined()
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to test runs')
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.params.project).toBe(PROJECT)
    w.unmount()
  })

  it('the honest back keeps the maintainer flag (?show=hidden rides to the runs list)', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}?show=hidden`)
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })
})

