/**
 * report-v3 L3 spec (openspec add-report-v3, items 2+7+8): the list view.
 *
 *   item 2  the run-summary TABS — icons + counts (the spec scenario:
 *           Defects (2) and Attachments (4) badges), Summary default
 *   item 7  LIVE ORDERING — a Sort-by change re-sorts the TREE's loaded
 *           levels in place (no parent close/open, the v2 bug), and SSE
 *           frames for THIS run (batch.ingested / testrun.progress)
 *           trigger the debounced true-up: the flat set refetches and
 *           the tree re-reads, selection + open branches preserved
 *   item 8  FLAT VIEW — one row per CASE: the LAST attempt (start-time
 *           rule) with the full-ID subtitle + the retry icon/count badge
 *           (awesome's tree-leaf-retries anatomy); the Retry quick
 *           filter reads the case level; the pager walks the collapsed
 *           rows in flat mode
 */
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { pastOwnTimer } from './helpers/stableFact'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  // reportCache (swrApi) imports buildUrl — without this export the
  // module mock throws at import time and every mount lands in the
  // "Test run did not load" error state (the same pre-existing debt
  // testRunReport.spec carried; restored by fix-ux-escalations)
  buildUrl: (p: string) => new URL(`http://test${p}`),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
// jsdom has no canvas — the composed overview pane's VChart stubs out
// (report-ux-refinements item 2: the overview now mounts inside the
// report view, so every report-mounting spec needs the stub)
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

import type { Defect, ResultItem, TestRunDetail, TreeNode } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')
const RegistryLane = (await import('@/components/defects/RegistryLane.vue')).default

const TESTRUN = 'l3'
const PROJECT = 'demo'
/** the report's live settle, the product's own constant (LIVE_SETTLE_MS,
 *  TestRunReportView.vue:2768): a fact behind it is passed on the fake
 *  clock by one tick (openspec fix-web-red-set, design 2), never slept for */
const LIVE_SETTLE_MS = 1200
/** the CLEAN run (item-5 edges): all passed, no failing cases — the
 *  0-defects/0-attachments tab state + the late-response target */
const CLEAN_RUN = 'l4c'

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'live',
  // live run: the wire OMITS the verdict (nothing derived yet) — the
  // render fallback owns the 'unknown' word (fix-honest-verdicts:
  // run verdicts are never result statuses).
  externalRef: 'l3-1', title: 'L3 suite',
  createdAt: 100, startedAt: 90, endedAt: 0, resultSeq: 6,
  counters: { passed: 2, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 4, flaky: 0, newFails: 0 },
  properties: { 'env.browser': 'chromium' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

/**
 * ITEM 8 fixture — one retried case (3 attempts, start-scrambled so the
 * LAST attempt is unambiguous) + one plain case:
 *   case-x: rx1 (failed, start 100) → rx2 (failed, start 200) →
 *           rx3 (passed, start 300) = the LAST attempt
 *   case-y: ry1 (failed, start 400) — never retried
 */
const rows: ResultItem[] = [
  mk({ id: 'rx1', caseId: 'case-x', name: 'test_zebra', fullName: 'demo#test_zebra', status: 'failed', startMs: 100, seq: 1, isLatest: false, retryOf: '' }),
  mk({ id: 'rx2', caseId: 'case-x', name: 'test_zebra', fullName: 'demo#test_zebra', status: 'failed', startMs: 200, seq: 2, isLatest: false, retryOf: 'rx1' }),
  mk({ id: 'rx3', caseId: 'case-x', name: 'test_zebra', fullName: 'demo#test_zebra', status: 'passed', startMs: 300, seq: 3, isLatest: true, retryOf: 'rx2' }),
  mk({ id: 'ry1', caseId: 'case-y', name: 'test_alpha', fullName: 'demo#test_alpha', status: 'failed', startMs: 400, seq: 4, isLatest: true, retryOf: '' }),
]

const groupNode = (name: string, failed: number, passed: number): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const leafNode = (r: ResultItem, parent: string): TreeNode => ({
  type: 'result', key: r.id, name: r.name ?? '', path: `${parent}/${r.id}`,
  counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: false, result: r,
})
const defect = (id: string): Defect => ({
  id, title: `Defect ${id}`, state: 'known', occurrences: 3,
  createdAt: 1, updatedAt: 2,
} as unknown as Defect)

/** the tab-count scenario carrier: 2 defects, 4 GLOBAL artifacts (the
 *  overhaul law: the Attachments tab counts and lists the run's
 *  globals only — 2 attachments + 2 captures; the per-result fan-out
 *  is retired) */
const defectRows = [defect('d1'), defect('d2')]
const globalArtifact = (id: string, kind: 'attachment' | 'stdout' | 'stderr' | 'error', name: string, over: Record<string, unknown> = {}) =>
  ({ id, kind, name, mime: 'text/plain', size: 2048, source: 'ingested', createdAt: 3, ...over })
const runGlobals = {
  counts: { errors: 0, attachments: 2, stdout: 1, stderr: 1, total: 4 },
  artifacts: [
    globalArtifact('ga1', 'attachment', 'shot-1'),
    globalArtifact('ga2', 'attachment', 'shot-2'),
    globalArtifact('gc3', 'stdout', 'run-stdout', { body: 'running', mime: 'text/plain; charset=utf-8' }),
    globalArtifact('gc4', 'stderr', 'run-stderr', { body: '', mime: 'text/plain; charset=utf-8' }),
  ],
}

/** per-mount mock options (the item-5 edge tests): a defects DELAY
 *  holds the response so a run switch can race it; the clean run
 *  answers with its own fixtures */
let mockOpts: { defectsDelay?: number; defectsEmpty?: boolean; attemptsTotal?: number; testsTotal?: number } = {}

const cleanRun: TestRunDetail = {
  ...run, id: CLEAN_RUN, externalRef: 'l4c-1', title: 'Clean suite', verdict: 'passed', lifecycle: 'finished',
  counters: { passed: 2, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0, newFails: 0 },
  properties: {},
}
const cleanRows: ResultItem[] = [
  mk({ id: 'cp1', caseId: 'case-p', name: 'clean_pass_one', fullName: 'demo#clean_pass_one', status: 'passed', startMs: 100, seq: 1 }),
  mk({ id: 'cq1', caseId: 'case-q', name: 'clean_pass_two', fullName: 'demo#clean_pass_two', status: 'passed', startMs: 200, seq: 2 }),
]

const runDetail = (id: string): TestRunDetail => (id === CLEAN_RUN ? cleanRun : run)
const runRows = (id: string): ResultItem[] => (id === CLEAN_RUN ? cleanRows : rows)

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
    const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? TESTRUN
    if (u.includes('/hide') || u.includes('/unhide')) return { data: {} }
    if (u.includes('/props')) return { data: [] }
    if (u.includes('/document')) {
      const did = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      return { id: did, name: rows.find((r) => r.id === did)?.name ?? '', status: 'passed', labels: [], groupedLabels: {}, parameters: [], links: [] }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) {
      const node = eff.searchParams.get('node')!
      return {
        data: {
          groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: node,
          children: runRows(rid).map((r) => leafNode(r, node)),
          truncated: false, totalChildren: runRows(rid).length, results: runRows(rid).length,
        },
      }
    }
    if (u.includes('/results/tree')) {
      return {
        data: {
          groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
          children: [groupNode('Suite', rid === CLEAN_RUN ? 0 : 2, rid === CLEAN_RUN ? 2 : 2)],
          truncated: false, totalChildren: 1, results: runRows(rid).length,
        },
      }
    }
    if (u.includes('search-index.json')) return runRows(rid).map((r) => ({ id: r.id, name: r.name, fullName: r.fullName, labels: '' }))
    if (u.includes('/defects')) {
      if (mockOpts.defectsDelay) await new Promise((r) => setTimeout(r, mockOpts.defectsDelay))
      // defectsEmpty: a run WITH failures whose defects answer is empty
      // (fix-web-followups 5: none of its failures is linked to a defect)
      const none = rid === CLEAN_RUN || !!mockOpts.defectsEmpty
      return { data: none ? [] : defectRows, page: { total: none ? 0 : defectRows.length } }
    }
    if (u.includes('/testcases/') && u.includes('/results')) {
      return { data: [{ id: 'h1', status: 'passed', testrun: { id: rid } }], page: { total: 1 } }
    }
    if (u.includes('/results/groupings')) return { data: [{ key: 'suite', label: 'Suites' }] }
    if (u.includes('/report/settings')) return { data: {} }
    if (u.includes('/results') && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const fid = decodeURIComponent(flt.slice(4))
        return { data: runRows(rid).filter((r) => r.id === fid), page: { total: 1 } }
      }
      // ORDER-AWARE (the re-sort test): name orders alpha first
      const order = eff.searchParams.getAll('order').join(',')
      const out = order.includes('name:asc') ? [...runRows(rid)].sort((a, b) => (a.name ?? '').localeCompare(b.name ?? '')) : runRows(rid)
      return { data: [...out], page: { limit: 500, offset: 0, total: mockOpts.attemptsTotal ?? out.length } }
    }
    if (u.includes('/report') && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes('/testruns') && (u.includes('?') || u.endsWith('/testruns'))) return { data: [], page: { total: 0 } }
    if (u.includes('/testruns/') && u.includes('api'))
      return {
        data: mockOpts.testsTotal ? { ...runDetail(rid), counters: { ...runDetail(rid).counters, total: mockOpts.testsTotal } } : runDetail(rid),
        ...(rid === CLEAN_RUN ? {} : { globals: runGlobals }),
      }
    return { data: {} }
  })
}

async function mountReport(path = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

/** switch the flat list on via the hierarchy dropdown's Flat entry */
async function pickFlat(w: Awaited<ReturnType<typeof mountReport>>['w']) {
  await w.find('[data-testid="tree-group-by"]').trigger('click')
  await flushPromises()
  // the hierarchy menu rides TorPopover (ResultsTreeSidebar.vue): its items
  // TELEPORT to the layer root on <body>, outside the wrapper
  document.querySelector<HTMLElement>('[data-testid="tree-group-flat"]')!.click()
  await flushPromises()
}

/** pick a sort order: the Sort-by menu rides TorPopover (TestRunReportView.vue
 *  report-order), its items TELEPORT to the layer root on <body> */
async function pickOrder(w: Awaited<ReturnType<typeof mountReport>>['w'], key: string) {
  await w.find('[data-testid="report-order"]').trigger('click')
  await flushPromises()
  document.querySelector<HTMLElement>(`[data-testid="order-${key}"]`)!.click()
  await flushPromises()
}

const leafNames = (w: Awaited<ReturnType<typeof mountReport>>['w'], scope: string) =>
  w.findAll(`${scope} .trow`)
    .filter((r) => r.classes().includes('leaf'))
    .map((r) => r.text())

beforeEach(() => {
  setActivePinia(createPinia())
  mockOpts = {}
  mockApi()
  try {
    sessionStorage.clear()
  } catch {
    /* storage unavailable — defaults stand */
  }
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('item 2 — the run-summary tabs carry counts', () => {
  it('the spec scenario: Defects (2) badge, Attachments (4) badge over the GLOBALS, Tests default', { timeout: 15000 }, async () => {
    const { w } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    // the tab data rides the [run, results] watcher's 250ms trailing
    // debounce — let it land before reading badges (deterministic, not
    // timing luck)
    await new Promise((r) => setTimeout(r, 400))
    expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
    // the badges ride the tabs (Counter islands — plain text in jsdom)
    expect(w.find('[data-testid="pane-tab-defects"]').text()).toContain('2')
    expect(w.find('[data-testid="pane-tab-attachments"]').text()).toContain('4')
    // the panel content matches the badge: the Defects tab PICKS the
    // first defect (fix-defect-tab-ux: the feed's landing auto-picks
    // — the trigger names it, its tests list below; the second
    // defect rides the picker's popup, the badge carries the count)
    // (fix-report-tab-hash: the tab switch follows the pushed hash —
    // flush the router navigation before asserting the panel)
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 60))
    // the picker is retired: the Defects tab is the flat registry list with the
    // full detail beside it (fix-defect-surfaces-2 C; the rows are RegistryRow's
    // `data-row-id`), so both defects ride as rows (the landing's first-row
    // pick is pinned by reportDefectsPicker.spec.ts)
    expect(w.find('[data-row-id="d1"]').text()).toContain('Defect d1')
    expect(w.find('[data-row-id="d2"]').text()).toContain('Defect d2')
    // and Attachments lists the four GLOBAL artifacts (2 attachments +
    // 2 captures — the per-result rows are retired with the fan-out)
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await flushPromises()
    const att = w.find('[data-testid="pane-panel-attachments"]').text()
    for (const n of ['shot-1', 'shot-2', 'run-stdout', 'run-stderr']) expect(att).toContain(n)
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/results/') && String(u).includes('/attachments'))).toBe(false)
  })
})

describe('item 7 — live ordering', () => {
  it('a Sort-by change re-sorts the TREE in place (no parent close/open)', async () => {
    const { w } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    // first-failure initial expansion already opened the suite group —
    // the leaves are on screen WITHOUT any click (the v2 bug's premise:
    // changing the order must not need a parent close/open)
    const before = leafNames(w, '.tree')
    // the root group row is a branch; the leaves are the 4 attempts
    expect(before.length).toBe(4)
    // run order (start asc): rx1, rx2, rx3 (checkout) then ry1 (search)
    expect(before[0]).toContain('test_zebra')
    expect(before[3]).toContain('test_alpha')

    // pick Name A→Z: search < checkout — the leaves must RE-SORT LIVE
    await pickOrder(w, 'name:asc')
    const after = leafNames(w, '.tree')
    expect(after.length).toBe(4) // same rows, no refetch loss
    expect(after[0]).toContain('test_alpha')
    expect(after[3]).toContain('test_zebra')
  })

  it('SSE batch.ingested for THIS run triggers the debounced true-up (flat refetch + tree re-read)', { timeout: 15000 }, async () => {
    const { w } = await mountReport()
    const listCalls = () => apiMock.mock.calls.filter(([u]) => String(u).includes(`/testruns/${TESTRUN}/results`) && String(u).includes('api')).length
    const treeCalls = () => apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
    const before = { list: listCalls(), tree: treeCalls() }

    // a batch commits in THIS run (the coalesced wire: ONE summary frame
    // per committed batch — the store fans out by topic match)
    const { useLiveStore } = await import('@/stores/live')
    const live = useLiveStore()
    live._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: 'b1', files: 1, results: 1, counters: { total: 5, passed: 4, failed: 1, broken: 0, skipped: 0, unknown: 0, flaky: 0 } })],
    })
    // a foreign run's frame must NOT trigger anything (topic scoping)
    live._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: 'other-run', project: PROJECT, batch: 'b2', files: 1, results: 1, counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, flaky: 0 } })],
    })
    // the debounce coalesces: one settle, not one per frame
    await new Promise((r) => setTimeout(r, 1600))
    await flushPromises()
    expect(listCalls()).toBeGreaterThan(before.list) // the flat set re-fetched (in the ACTIVE order)
    expect(treeCalls()).toBeGreaterThan(before.tree) // the tree re-read its levels
    w.unmount()
  })
})

describe('item 8 — the flat view: per-case rows + the full-ID subtitle', () => {
  it('retries collapse to the LAST attempt with the retry icon+count badge and the full-ID subtitle', async () => {
    const { w } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    await pickFlat(w)
    const flat = w.findAll('.rp-flat .trow')
    // ONE row per case: case-x collapsed + case-y
    expect(flat.length).toBe(2)
    // case-x's row IS the last attempt (passed), with the subtitle + badge
    const x = flat[0]!
    expect(x.text()).toContain('test_zebra')
    expect(x.text()).toContain('demo#test_zebra') // the full-ID subtitle
    expect(x.find('[data-testid="tree-leaf-retries"]').exists()).toBe(true)
    expect(x.find('[data-testid="tree-leaf-retries"]').text()).toContain('2') // 2 attempts before
    // case-y: no badge (never retried)
    const y = flat[1]!
    expect(y.text()).toContain('test_alpha')
    expect(y.find('[data-testid="tree-leaf-retries"]').exists()).toBe(false)
  })

  it('the FLAKY case pins: earlier attempts failed, last passed — the collapsed row IS the last attempt (review item 5)', { timeout: 15000 }, async () => {
    const { w, router } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    await pickFlat(w)
    await w.findAll('.rp-flat .trow')[0]!.trigger('click') // the collapsed zebra row
    await flushPromises()
    // the selection resolves to the LAST attempt's id, and the detail
    // renders THAT attempt: status passed (the earlier failures live
    // only behind the retries badge — attempts−1 = 2)
    expect(router.currentRoute.value.hash).toBe('#rx3')
    const detail = w.findComponent({ name: 'ComposedResultDetail' })
    expect(detail.exists()).toBe(true)
    expect((detail.props('result') as ResultItem).id).toBe('rx3')
    expect((detail.props('result') as ResultItem).status).toBe('passed')
    expect(w.find('.rp-flat .trow [data-testid="tree-leaf-retries"]').text()).toContain('2')
  })

  it('the Retry quick filter reads the CASE level: only retried cases survive', async () => {
    const { w } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    await pickFlat(w)
    await w.find('[data-testid="quick-retry"]').trigger('click')
    await flushPromises()
    const flat = w.findAll('.rp-flat .trow')
    expect(flat.length).toBe(1)
    expect(flat[0]!.text()).toContain('test_zebra')
    expect(flat[0]!.find('[data-testid="tree-leaf-retries"]').text()).toContain('2')
  })

  it('the pager walks the COLLAPSED rows in flat mode (1/2, not 1/4)', async () => {
    const { w, router } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    await pickFlat(w)
    await w.findAll('.rp-flat .trow')[0]!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#rx3') // the row IS the last attempt
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('1 / 2')
    await w.find('[data-testid="report-next"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#ry1')
  })
})

describe('item 7 — settle safety (review round)', () => {
  it('a hide DURING a pending settle drops the timer: no refetch against the hidden run', { timeout: 15000 }, async () => {
    // the fake clock goes before the mount (openspec fix-web-red-set,
    // design 2: a fact behind the component's own timer is passed on the
    // fake clock; mountReport's own macrotask yield is answered by the
    // auto-tick) and dies with the test
    vi.useFakeTimers({ shouldAdvanceTime: true })
    onTestFinished(() => {
      vi.useRealTimers()
    })
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    const { useLiveStore } = await import('@/stores/live')
    const live = useLiveStore()
    // schedule a settle…
    live._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: 'b1', files: 1, results: 1, counters: { total: 5, passed: 4, failed: 1, broken: 0, skipped: 0, unknown: 0, flaky: 0 } })],
    })
    // …then hide BEFORE it fires (menu → confirm; the dialog teleports
    // to document.body — naive-ui NModal — so the triggers live there)
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
    // the ⋮ menu rides TorPopover: its items teleport to the layer root too
    document.querySelector<HTMLElement>('[data-testid="menu-hide"]')!.click()
    await flushPromises()
    ;(document.body.querySelector('[data-testid="hide-confirm"]') as HTMLElement).click()
    await flushPromises()
    const runScoped = () =>
      apiMock.mock.calls.filter(([u]) => String(u).includes(`/testruns/${TESTRUN}`)).length
    const frozen = runScoped()
    // past the debounce window (LIVE_SETTLE_MS, the product's constant):
    // the timer died with the hide, so the hidden run is never asked
    // for anything again
    await pastOwnTimer(LIVE_SETTLE_MS)
    expect(runScoped()).toBe(frozen)
  })

  it('an SSE BURST coalesces into ONE settle: one list refetch, one tree re-read', { timeout: 15000 }, async () => {
    // the fake clock goes before the mount (openspec fix-web-red-set,
    // design 2: a fact behind the component's own timer is passed on the
    // fake clock; mountReport's own macrotask yield is answered by the
    // auto-tick) and dies with the test
    vi.useFakeTimers({ shouldAdvanceTime: true })
    onTestFinished(() => {
      vi.useRealTimers()
    })
    const { w } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    const { useLiveStore } = await import('@/stores/live')
    const live = useLiveStore()
    // the mock's raw url carries no query (params ride opts) — match the
    // list endpoint EXACTLY (the tree ends in /results/tree, attachments
    // in /results/<id>/attachments)
    const listCalls = () => apiMock.mock.calls.filter(([u]) => String(u).endsWith(`/testruns/${TESTRUN}/results`)).length
    const treeCalls = () => apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
    const before = { list: listCalls(), tree: treeCalls() }
    for (let i = 0; i < 3; i++) {
      live._dispatch({
        event: 'batch.ingested',
        data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: `b${i}`, files: 1, results: 1, counters: { total: 5 + i, passed: 4 + i, failed: 1, broken: 0, skipped: 0, unknown: 0, flaky: 0 } })],
      })
    }
    // the burst's ONE settle fires with the product's own debounce
    // (LIVE_SETTLE_MS); one read follows the pass
    await pastOwnTimer(LIVE_SETTLE_MS)
    expect(listCalls()).toBe(before.list + 1) // ONE settle — not one per frame
    // the tree re-read = root + every OPEN level (here: one open group),
    // so one settle costs exactly two tree fetches
    expect(treeCalls()).toBe(before.tree + 2)
  })

  it('selection survives a re-sort that MOVES the selected row (flat)', { timeout: 15000 }, async () => {
    const { w } = await mountReport()
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    await pickFlat(w)
    await w.findAll('.rp-flat .trow')[0]!.trigger('click') // zebra (start order: first)
    await flushPromises()
    expect(w.findAll('.rp-flat .trow')[0]!.attributes('aria-selected')).toBe('true')
    // Name A→Z: the server re-orders (alpha first) — the zebra row
    // MOVES to the end; the selection band must follow the ROW
    await pickOrder(w, 'name:asc')
    const rows = w.findAll('.rp-flat .trow')
    expect(rows.length).toBe(2)
    expect(rows[0]!.text()).toContain('test_alpha')
    const moved = rows[1]!
    expect(moved.text()).toContain('test_zebra')
    expect(moved.attributes('aria-selected')).toBe('true')
    expect(rows[0]!.attributes('aria-selected')).not.toBe('true')
  })

  it('open branches AND the selection survive an SSE tree refresh', { timeout: 15000 }, async () => {
    // the fake clock goes before the mount (openspec fix-web-red-set,
    // design 2: a fact behind the component's own timer is passed on the
    // fake clock; mountReport's own macrotask yield is answered by the
    // auto-tick) and dies with the test
    vi.useFakeTimers({ shouldAdvanceTime: true })
    onTestFinished(() => {
      vi.useRealTimers()
    })
    const { w } = await mountReport()
    // the suite group is open (first-failure expansion); pick a leaf
    const leaf = w.findAll('.tree .trow').find((r) => r.text().includes('test_zebra'))!
    await leaf.trigger('click')
    await flushPromises()
    const group = w.findAll('.tree .trow').find((r) => r.text().includes('Suite'))!
    expect(group.attributes('aria-expanded')).toBe('true')
    const { useLiveStore } = await import('@/stores/live')
    useLiveStore()._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: 'b1', files: 1, results: 1, counters: { total: 5, passed: 4, failed: 1, broken: 0, skipped: 0, unknown: 0, flaky: 0 } })],
    })
    // the settle fires with the product's own debounce (LIVE_SETTLE_MS);
    // one read follows the pass
    await pastOwnTimer(LIVE_SETTLE_MS)
    // the branch is still open and the leaf still selected — a stream
    // refresh must never yank the row the reader is on
    const groupAfter = w.findAll('.tree .trow').find((r) => r.text().includes('Suite'))!
    expect(groupAfter.attributes('aria-expanded')).toBe('true')
    const sel = w.findAll('.tree .trow').filter((r) => r.attributes('aria-selected') === 'true')
    expect(sel.length).toBe(1)
    expect(sel[0]!.text()).toContain('test_zebra')
    w.unmount()
  })
})

/** fix-web-followups 5: the Defects tab's empty copy is the RUN's — the
 *  registry takes the host's pair for its UNFILTERED empty state alone;
 *  the registry's project-wide 'No defects yet' never reaches a tab */
function expectDefectsEmptyCopy(w: Awaited<ReturnType<typeof mountReport>>['w'], title: string, hint: string) {
  const panel = w.find('[data-testid="pane-panel-defects"]')
  const state = panel.find('[data-testid="defect-lane-empty"]')
  expect(state.exists()).toBe(true)
  expect(state.find('.state-title').text()).toBe(title)
  expect(state.find('.state-hint').text()).toBe(hint)
  expect(panel.text()).not.toContain('No defects yet')
}

describe('item 2 — tab-data edges (review round)', () => {
  it('a clean run (no failures) settles the tabs: NO defects/attachments fetch, honest notes, no badges', { timeout: 15000 }, async () => {
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${CLEAN_RUN}/report`)
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    await new Promise((r) => setTimeout(r, 500)) // past the tab-data debounce
    expect(apiMock.mock.calls.filter(([u]) => String(u).includes('/defects')).length).toBe(0)
    expect(apiMock.mock.calls.filter(([u]) => String(u).includes('/attachments')).length).toBe(0)
    // no badges on the empty tabs (Counter hidden when 0)
    expect(w.find('[data-testid="pane-tab-defects"]').text()).not.toContain('2')
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await flushPromises()
    // fix-web-followups 5: the pane's empty copy is the RUN's (the report
    // passes it from hasFailures); the registry's project-wide 'No defects
    // yet' never reaches a test run's tab
    expectDefectsEmptyCopy(w, 'No defects in this test run', 'No failures in this test run.')
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pane-panel-attachments"]').text()).toContain('No global attachments on this run.')
  })

  it('a LATE defects response never clobbers the next run’s tabs (seq guard)', { timeout: 15000 }, async () => {
    mockOpts = { defectsDelay: 700 }
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3): it runs when an assertion throws, so the wrapper never outlives the test
    // wait for the l3 defects fan-out to START (debounce 250ms) with its
    // response held back
    await new Promise((r) => setTimeout(r, 400))
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/defects'))).toBe(true)
    // switch to the clean run while the response is in flight
    await router.push(`/spaces/general/projects/${PROJECT}/testruns/${CLEAN_RUN}/report`)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 1100)) // the late response lands + the clean run settles
    await flushPromises()
    // the clean run owns the tabs: NO stale '2' badge from run l3
    expect(w.find('[data-testid="pane-tab-defects"]').text()).not.toContain('2')
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await flushPromises()
    // fix-web-followups 5: the clean run owns the copy too (the late response
    // never lands its rows): the RUN's pair, never the registry's 'yet'
    expectDefectsEmptyCopy(w, 'No defects in this test run', 'No failures in this test run.')
  })
})

describe('fix-web-followups 5 — the Defects tab says what is true of THIS test run', () => {
  it('a run WITH failures whose defects answer is empty reads the failures pair: none of its failures is linked to a defect', { timeout: 15000 }, async () => {
    mockOpts = { defectsEmpty: true }
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3)
    await new Promise((r) => setTimeout(r, 500)) // past the tab-data debounce
    // the run failed: the fetch IS made (only the clean run's is skipped)
    expect(apiMock.mock.calls.filter(([u]) => String(u).includes('/defects')).length).toBeGreaterThan(0)
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await flushPromises()
    expectDefectsEmptyCopy(w, 'No defects in this test run', 'None of its failures is linked to a defect.')
  })

  it('a search with no hit reads the lane\'s "No defects match this filter" (openspec unify-defects-runs-anatomy, D20): the host copy never reaches the filtered branches', { timeout: 15000 }, async () => {
    mockOpts = { defectsEmpty: true }
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    onTestFinished(() => w.unmount()) // the test's own teardown (quarantine-web-red-set task 3)
    await new Promise((r) => setTimeout(r, 500)) // past the tab-data debounce
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await flushPromises()
    // the lane's own search event, as its box raises it (the report binds
    // @update:search): a miss under a search is the registry's words
    w.findComponent(RegistryLane).vm.$emit('update:search', 'zzz-no-such-row')
    await flushPromises()
    const state = w.find('[data-testid="pane-panel-defects"] [data-testid="defect-lane-empty"]')
    expect(state.exists()).toBe(true)
    expect(state.find('.state-title').text()).toBe('No defects match this filter')
    expect(state.find('.state-hint').exists()).toBe(false)
    expect(state.find('[data-testid="registry-clear-filters"]').text()).toBe('Clear the filters')
    expect(w.find('[data-testid="pane-panel-defects"]').text()).not.toContain('No defects in this test run')
  })
})

describe('the pager counts tests, never attempts (openspec fix-false-facts R8, R9)', () => {
  const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`
  const at = (w: Awaited<ReturnType<typeof mountReport>>['w']) => w.find('[data-testid="report-pager-pos"]').text()

  it('in the tree a retried test has one place: its last attempt’s', { timeout: 15000 }, async () => {
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    expect(at(w)).toBe('2 / 2')
  })

  it('an open earlier attempt reads its test’s position and steps from there', { timeout: 15000 }, async () => {
    const { w, router } = await mountReport(`${REPORT}#rx1`)
    onTestFinished(() => w.unmount())
    expect(at(w)).toBe('1 / 2')
    await w.find('[data-testid="report-next"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#ry1')
  })

  it('a partly loaded run states the run’s own count of tests', { timeout: 15000 }, async () => {
    mockOpts = { attemptsTotal: 4100, testsTotal: 4000 }
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    expect(at(w)).toBe(`2 / ${(4000).toLocaleString()}`)
  })

  it('a partly loaded run under a filter says at least: "+"', { timeout: 15000 }, async () => {
    mockOpts = { attemptsTotal: 4100, testsTotal: 4000 }
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    await w.find('.rp-left').findAll('button').find((b) => /^failed/i.test(b.attributes('aria-label') ?? b.text()))!.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(at(w)).toBe('1 / 1+')
  })

  it.each(['duration=gt=0', 'full_name~=a', 'start=gt=0'])('a partly loaded run under %s says at least: "+"', { timeout: 15000 }, async (filter) => {
    mockOpts = { attemptsTotal: 4100, testsTotal: 4000 }
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    w.findComponent({ name: 'TorFilter' }).vm.$emit('update:filter', filter)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(at(w)).toBe('2 / 2+')
  })

  it('a live retry held in the pill: the open test keeps its place', { timeout: 15000 }, async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    onTestFinished(() => {
      vi.useRealTimers()
    })
    const kept = [...rows]
    onTestFinished(() => {
      rows.splice(0, rows.length, ...kept)
    })
    mockOpts = { testsTotal: 2 }
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    expect(at(w)).toBe('2 / 2')
    rows.splice(3, 1, { ...rows[3]!, isLatest: false }, mk({ id: 'ry2', caseId: 'case-y', name: 'test_alpha', fullName: 'demo#test_alpha', status: 'passed', startMs: 500, seq: 5, retryOf: 'ry1' }))
    const { useLiveStore } = await import('@/stores/live')
    useLiveStore()._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: 'b1', files: 1, results: 1, counters: { total: 2, passed: 2, failed: 0, broken: 0, skipped: 0, unknown: 0, flaky: 1 } })],
    })
    await pastOwnTimer(LIVE_SETTLE_MS)
    await flushPromises()
    expect(w.find('.rp-live-pill').exists()).toBe(true)
    expect(at(w)).toBe('2 / 2')
    expect(w.find('[data-testid="report-prev"]').attributes('disabled')).toBeUndefined()
  })

  it('a held retry the reader then loads (a new order): one place per test', { timeout: 15000 }, async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    onTestFinished(() => {
      vi.useRealTimers()
    })
    const kept = [...rows]
    onTestFinished(() => {
      rows.splice(0, rows.length, ...kept)
    })
    mockOpts = { testsTotal: 2 }
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    rows.splice(3, 1, { ...rows[3]!, isLatest: false }, mk({ id: 'ry2', caseId: 'case-y', name: 'test_alpha', fullName: 'demo#test_alpha', status: 'passed', startMs: 500, seq: 5, retryOf: 'ry1' }))
    const { useLiveStore } = await import('@/stores/live')
    useLiveStore()._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: 'b1', files: 1, results: 1, counters: { total: 2, passed: 2, failed: 0, broken: 0, skipped: 0, unknown: 0, flaky: 1 } })],
    })
    await pastOwnTimer(LIVE_SETTLE_MS)
    await flushPromises()
    expect(w.find('.rp-live-pill').exists()).toBe(true)
    await pickOrder(w, 'name:asc')
    await flushPromises()
    await pastOwnTimer(400)
    await flushPromises()
    expect(at(w).split('/')[1]!.trim()).toBe('2')
  })

  it.each([
    ['status==failed', 'failed', '1 / 1+'],
    ['status==passed', 'passed', '2 / 2+'],
  ] as const)('a held retry under %s: the open test keeps its place', { timeout: 15000 }, async (filter, status, pos) => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    onTestFinished(() => {
      vi.useRealTimers()
    })
    const kept = [...rows]
    onTestFinished(() => {
      rows.splice(0, rows.length, ...kept)
    })
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    w.findComponent({ name: 'TorFilter' }).vm.$emit('update:filter', filter)
    await flushPromises()
    await pastOwnTimer(400)
    await flushPromises()
    rows.splice(3, 1, { ...rows[3]!, isLatest: false }, mk({ id: 'ry2', caseId: 'case-y', name: 'test_alpha', fullName: 'demo#test_alpha', status, startMs: 500, seq: 5, retryOf: 'ry1' }))
    const { useLiveStore } = await import('@/stores/live')
    useLiveStore()._dispatch({
      event: 'batch.ingested',
      data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: 'b1', files: 1, results: 1, counters: { total: 2, passed: 2, failed: 0, broken: 0, skipped: 0, unknown: 0, flaky: 1 } })],
    })
    await pastOwnTimer(LIVE_SETTLE_MS)
    await flushPromises()
    expect(w.find('.rp-live-pill').exists()).toBe(true)
    expect(at(w)).toBe(pos)
  })

  it('a fully loaded run under a filter states the exact number', { timeout: 15000 }, async () => {
    const { w } = await mountReport(`${REPORT}#ry1`)
    onTestFinished(() => w.unmount())
    await w.find('.rp-left').findAll('button').find((b) => /^failed/i.test(b.attributes('aria-label') ?? b.text()))!.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(at(w)).toBe('1 / 1')
  })
})
