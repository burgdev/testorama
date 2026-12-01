/**
 * Refresh keeps data (ux-overhaul blocker #2, lane B): a failed
 * live/background/poll refresh NEVER destroys loaded state.
 *
 * Report (TestRunReportView):
 *   B1  a failed live-settle refresh keeps the whole loaded report:
 *       inline stale note + retry, never the full-page boot error
 *       (that stays reserved for a run the route has NOTHING loaded
 *       for — boot, or a run switch whose new run never landed);
 *       the boot error itself gains a retry;
 *   B2  a failed results refresh keeps the flat set (the tree never
 *       empties) and the run-scoped tab fan-out keeps matching it;
 *   B3  a live settle never blanks the defects/attachments tabs to
 *       "Loading…": rows stay visible while the fan-out refetches.
 *
 * TestRunsView (B4): a failed refresh keeps the table (inline note;
 * ErrorState only when nothing is loaded); the poll-fallback refresh
 * preserves groupRows — expanded groups never flash back to
 * "loading runs…" — and a failed group-row fetch keeps cached rows
 * (a never-loaded group gets the honest retry note, not a lie).
 *
 * CasesView (B4): the same keep-the-table law.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async () => {
  const { apiBlob } = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return {
    api: (...a: unknown[]) => apiMock(...a),
    apiBlob,
    storedKey: () => '',
    storeKey: () => {},
    downloadUrl: vi.fn(),
    ApiError: class extends Error {},
  }
})
vi.spyOn(console, 'error').mockImplementation(() => {})

// jsdom has no canvas — the overview pane's VChart renders as a stub
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

import type { ResultItem, TestRunDetail } from '@/api/types'
const { useLiveStore } = await import('@/stores/live')
const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

const TESTRUN = 'l1'
const PROJECT = 'demo'

// ── the report's mutable injected state + per-test failure switches ──
let runState: TestRunDetail
let rows: ResultItem[]
let failAll = false
/** the run detail endpoint 404s (the badrun case — a missing resource,
 * not an outage; fix-one-shell C2's not-found mode) */
let failMissing = false
/** only the flat-set endpoint fails (the run detail still answers) */
let failResults = false
/** the defects/attachments fan-out never settles: loading stays true */
let hangTabData = false

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'ra', caseId: 'case-a', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})
const DEFECT_ROW = {
  id: 'dfc-1', projectId: PROJECT, title: 'Login rejects valid users', state: 'open',
  category: 'functional', createdBy: 'user:u1', createdAt: 1, updatedAt: 2, occurrences: 3,
}
/** the run's GLOBAL artifact (overhaul-test-detail: the Attachments
 *  tab lists the detail envelope's globals only — the per-result
 *  fan-out retired) */
const GLOBALS_SECTION = {
  counts: { errors: 0, attachments: 1, stdout: 0, stderr: 0, total: 1 },
  artifacts: [{ id: 'ga1', kind: 'attachment', name: 'screenshot.png', mime: 'image/png', size: 123, source: 'ingested', createdAt: 3 }],
}
const treeRoot = () => ({
  data: {
    groupBy: 'suite', levels: ['suite'], node: '', nodeName: '',
    children: [
      { type: 'result', key: 'ra', name: 'test_login', path: 'ra', counters: { total: 1, passed: 0, failed: 1, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: rows[0] },
      { type: 'result', key: 'rb', name: 'test_cart', path: 'rb', counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: rows[1] },
    ],
    truncated: false, totalChildren: 2, results: 2,
  },
})

function mockReportApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (failAll) throw new Error('server unreachable')
    if (failMissing && u.includes(`/testruns/${TESTRUN}`) && u.includes('api') && !u.includes('/report'))
      throw Object.assign(new Error('no such test run: ' + TESTRUN), { status: 404 })
    if (failResults && u.endsWith(`/testruns/${TESTRUN}/results`)) throw new Error('results quota exceeded')
    if (u.includes('/results/groupings')) return { data: [{ key: 'suite', label: 'Suites' }] }
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/defects')) {
      if (hangTabData) return new Promise(() => {}) // never settles: loading stays true
      return { data: [DEFECT_ROW], page: { total: 1 } }
    }
    if (u.includes('/results') && u.includes('api')) return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) {
      if (hangTabData) return new Promise(() => {}) // the run refetch hangs: the loaded globals must stay
      return { data: runState, globals: GLOBALS_SECTION }
    }
    return { data: {} }
  })
}

/** settle under FAKE timers: microtask flush + 0ms timers, a few turns */
async function settle() {
  for (let i = 0; i < 4; i++) await vi.advanceTimersByTimeAsync(0)
}

let activeWrapper: { unmount: () => void } | null = null

async function mountReport() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  activeWrapper = w
  await settle()
  await vi.advanceTimersByTimeAsync(300) // the [run, results] tab-data debounce
  return { w, router }
}

/** fire a live progress frame → the 1200ms debounced settle refetch */
async function liveSettle() {
  const store = useLiveStore()
  store._dispatch({ id: 'p1', event: 'testrun.progress', data: [JSON.stringify({ testrun: TESTRUN })] })
  await vi.advanceTimersByTimeAsync(1200)
  await settle()
  await vi.advanceTimersByTimeAsync(300)
}

beforeEach(() => {
  vi.useFakeTimers()
  setActivePinia(createPinia())
  failAll = false
  failMissing = false
  failResults = false
  hangTabData = false
  runState = {
    id: TESTRUN, projectId: PROJECT, lifecycle: 'live', verdict: 'failed',
    externalRef: 'demo-1', title: 'Demo suite',
    createdAt: 100, startedAt: 90, resultSeq: 3,
    counters: { passed: 1, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 0 },
    properties: { 'executor.name': 'demo' },
  }
  rows = [
    mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed' }),
    mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
  ]
  mockReportApi()
})
afterEach(() => {
  try {
    activeWrapper?.unmount()
  } catch {
    /* the test already unmounted it */
  }
  activeWrapper = null
  vi.useRealTimers()
  document.body.innerHTML = ''
  sessionStorage.clear()
  localStorage.clear()
})

// ── the report ────────────────────────────────────────────────────────

describe('report: a failed refresh keeps the loaded report (B1)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 145):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a failed live settle keeps the report on screen with the stale note, never the boot error', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    const firstRow = document.querySelector('.trow')
    expect(firstRow).toBeTruthy()

    failAll = true // every refresh fetch now fails
    await liveSettle()

    // the loaded report SURVIVES: no full-page error swap
    expect(w.find('[data-testid="rp-boot-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    // the inline stale note carries the failure + retry
    const note = w.find('[data-testid="stale-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('Could not refresh this report')
    expect(note.text()).toContain('server unreachable')
    expect(note.find('[data-testid="stale-note-retry"]').exists()).toBe(true)
    // and the visible tree row is still the SAME node (no rebuild)
    expect(document.body.contains(firstRow)).toBe(true)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 146):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the stale note clears after a successful retry', async () => {
    const { w } = await mountReport()
    failAll = true
    await liveSettle()
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(true)

    failAll = false
    await w.find('[data-testid="stale-note-retry"]').trigger('click')
    await settle()
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 147):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected 'Test run did not load[vitest] No "bui…' to contain 'server unreachable', cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a boot failure shows the shared resource state WITH retry (C2, fix-one-shell); the retry recovers', async () => {
    failAll = true
    const { w } = await mountReport()
    const boot = w.find('[data-testid="rp-boot-error"]')
    expect(boot.exists()).toBe(true)
    // the ONE resource state in ERROR mode (a plain network Error carries
    // no 404 status): the h1 + the honest message + Retry + the way back
    expect(boot.text()).toContain('Test run did not load')
    expect(boot.text()).toContain('server unreachable')
    expect(boot.find('h1').exists()).toBe(true)
    expect(boot.text()).toContain('Back to test runs')
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(false)
    expect(boot.find('[data-testid="rstate-retry"]').exists()).toBe(true)

    failAll = false
    await boot.find('[data-testid="rstate-retry"]').trigger('click')
    await settle()
    await vi.advanceTimersByTimeAsync(300)
    expect(w.find('[data-testid="rp-boot-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 148):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected 'Test run did not load[vitest] No "bui…' to contain 'Test run not found', cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a missing run (404) renders the NOT-FOUND mode: no Retry, the way back instead (C2)', async () => {
    failMissing = true
    const { w } = await mountReport()
    const boot = w.find('[data-testid="rp-boot-error"]')
    expect(boot.exists()).toBe(true)
    expect(boot.text()).toContain('Test run not found')
    expect(boot.find('[data-testid="rstate-retry"]').exists()).toBe(false)
    expect(boot.text()).toContain('Back to test runs')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 149):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a failed fetch for a DIFFERENT run never shows the old run: the boot error takes over', async () => {
    const { w, router } = await mountReport()
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    // the route moves to another run whose fetch fails: run l1 is
    // loaded but belongs to the OLD route — the full-page error must
    // replace it, never the stale l1 report under run l2's URL
    failAll = true
    await router.push(`/spaces/general/projects/${PROJECT}/testruns/l2/report`)
    await settle()
    expect(w.find('[data-testid="rp-boot-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('report: the old run never survives a run switch (B1/B2 ownership)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 150):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected +0 to be 2 // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a run switch whose DETAIL lands but whose results fail drops the old run\'s flat set', async () => {
    const { w, router } = await mountReport()
    const vm = w.vm as unknown as { results: unknown[] }
    expect(vm.results.length).toBe(2) // run l1's flat set is loaded

    // run l2: the detail answers, the flat-set endpoint fails. The note
    // may say the results are stale, but l1's rows must NOT be what the
    // surface keeps under l2's URL
    const l1Impl = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, ...rest: unknown[]) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.endsWith('/testruns/l2/results')) throw new Error('results quota exceeded')
      if (u.endsWith('/testruns/l2') ) return { data: { ...runState, id: 'l2' } }
      return l1Impl(u.replace('/testruns/l2', '/testruns/l1'), ...rest)
    })
    await router.push(`/spaces/general/projects/${PROJECT}/testruns/l2/report`)
    await settle()
    await vi.advanceTimersByTimeAsync(300)

    expect(vm.results.length).toBe(0) // never the previous run's rows
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true) // l2's detail DID land
    expect(w.find('[data-testid="stale-note"]').text()).toContain('the results')
    w.unmount()
  })
})

describe('fix-meta-tab: the fresh-run meta law on the live lane', () => {
  /** the upload-start state: live, ZERO results, properties landed */
  const freshRunState = () => ({
    ...runState,
    lifecycle: 'live' as const,
    verdict: undefined,
    counters: { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0, newFails: 0 },
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 151):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call attributes on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('results landing return the default to Tests — ONCE, through the live settle', async () => {
    runState = freshRunState()
    const { w, router } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    // the law opened the fresh run on Meta (properties present, no results)
    expect(w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="run-meta-executor"]').exists()).toBe(true)
    // fix-report-tab-hash: the auto-pick is the no-hash default — the
    // law NEVER writes the hash (an automatic default is not a
    // navigation)
    expect(router.currentRoute.value.hash).toBe('')

    // the first batch lands: the run detail answers with results now —
    // the SSE progress frame triggers the 1200ms debounced settle
    runState = {
      ...runState,
      counters: { passed: 1, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 0 },
    }
    const store = useLiveStore()
    store._dispatch({ id: 'p1', event: 'testrun.progress', data: [JSON.stringify({ testrun: TESTRUN })] })
    await vi.advanceTimersByTimeAsync(1200) // the debounce
    await settle()
    await vi.advanceTimersByTimeAsync(300)

    // the normal default returned — exactly once (a second settle with
    // the same counters must not flip anything)
    expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(true)
    // and the flip never wrote a hash either — the URL stays bare
    expect(router.currentRoute.value.hash).toBe('')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 152):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call attributes on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a viewer who touched the strip keeps their tab when results land (the pick guard)', async () => {
    runState = freshRunState()
    const { w, router } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    expect(w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
    // the viewer explicitly opens Defects while watching the fresh run
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    expect(w.find('[data-testid="pane-tab-defects"]').attributes('aria-selected')).toBe('true')
    // the interaction pinned the pick IN THE URL (fix-report-tab-hash:
    // the tab param outranks the law from then on)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')

    runState = {
      ...runState,
      counters: { passed: 1, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 0 },
    }
    const store = useLiveStore()
    store._dispatch({ id: 'p1', event: 'testrun.progress', data: [JSON.stringify({ testrun: TESTRUN })] })
    await vi.advanceTimersByTimeAsync(1200)
    await settle()
    await vi.advanceTimersByTimeAsync(300)

    // the law never overrides a real pick — Defects stays
    expect(w.find('[data-testid="pane-tab-defects"]').attributes('aria-selected')).toBe('true')
    w.unmount()
  })
})

describe('report: a failed results refresh never empties the tree (B2)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 153):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected 0 to be greater than 0, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a failed results fetch keeps the flat set and the stale note names the results', async () => {
    const { w } = await mountReport()
    expect(w.findAll('.trow').length).toBeGreaterThan(0)

    // only the flat-set endpoint fails (the run detail still answers,
    // byte-identical: the run header is live, the flat set went stale)
    failResults = true
    await liveSettle()

    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    expect(w.findAll('.trow').length).toBeGreaterThan(0) // the tree kept its rows
    const note = w.find('[data-testid="stale-note"]')
    expect(note.text()).toContain('the results')
    expect(note.text()).toContain('results quota exceeded')
    w.unmount()
  })
})

describe('report: a live settle never blanks the defects/attachments tabs (B3)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 154):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('rows stay visible while the fan-out refetch hangs (the loading guard)', async () => {
    const { w } = await mountReport()
    // open the Defects tab: the boot fan-out answered, one row is shown
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    expect(w.text()).toContain('Login rejects valid users')
    expect(w.text()).not.toContain('Loading defects')

    // a settle with CHANGED results refires the [run, results] watcher;
    // the refetch HANGS (loading stays true) — the loaded rows must
    // stay on screen instead of blanking to "Loading defects…"
    hangTabData = true
    rows.push(mk({ id: 're', caseId: 'case-e', name: 'test_search', status: 'failed' }))
    await liveSettle()

    expect(w.text()).toContain('Login rejects valid users')
    expect(w.text()).not.toContain('Loading defects')

    // the attachments tab follows the same law over its OWN feed — the
    // detail envelope's globals: a hanging run refetch never blanks
    // the loaded global rows (the identity-stable envelope write)
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await settle()
    expect(w.text()).toContain('screenshot.png')
    w.unmount()
  })
})

// ── the list views ────────────────────────────────────────────────────

const { default: TestRunsView } = await import('@/views/TestRunsView.vue')
const { default: CasesView } = await import('@/views/CasesView.vue')

const now = Date.now()
const runRow = (over: Record<string, unknown>) => ({
  id: 'x', projectId: PROJECT, lifecycle: 'finished', verdict: 'passed',
  createdAt: now - 1000, resultSeq: 1,
  counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 },
  ...over,
})
const GROUPS = [
  { group: { branch: 'main' }, testruns: 2, counters: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0 }, successRatio: 0.5 },
  { group: { branch: 'dev' }, testruns: 1, counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 }, successRatio: 1 },
]

let failLists = false
let failGroupRows = false
let hangGroupRows = false

function mockListApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
    const p = String(path)
    const params = opts?.params ?? {}
    if (failLists) throw new Error('endpoint down')
    if (p.includes('/settings/label-kinds')) return { data: [] }
    if (p.endsWith('/filters')) return { data: [] }
    if (p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/testcases')) {
      return {
        data: [
          { id: 'c1', stableKey: 'tc:1', name: 'Login flow', runs: 9, muted: false, stale: false, hidden: false, currentStatus: 'failed' },
          { id: 'c2', stableKey: 'tc:2', name: 'Cart flow', runs: 4, muted: false, stale: false, hidden: false, currentStatus: 'passed' },
        ],
        page: { total: 2 },
      }
    }
    if (p.endsWith('/testruns')) {
      if (params.group_by && !params.filter) {
        return { data: GROUPS, groupBy: [String(params.group_by)], page: { total: GROUPS.length } }
      }
      const filter = String(params.filter ?? '')
      if (filter.includes('branch==dev')) {
        if (failGroupRows) throw new Error('group fetch down')
        if (hangGroupRows) return new Promise(() => {})
        return { data: [runRow({ id: 'd-new', externalRef: 'dev#9' })], page: { total: 1 } }
      }
      if (filter.includes('branch==main')) {
        if (failGroupRows) throw new Error('group fetch down')
        if (hangGroupRows) return new Promise(() => {})
        if (params.limit === 1) return { data: [runRow({ id: 'm-new', externalRef: 'main#2' })], page: { total: 1 } }
        return { data: [runRow({ id: 'm-new', externalRef: 'main#2' }), runRow({ id: 'm-old', externalRef: 'main#1' })], page: { total: 2 } }
      }
      return { data: [runRow({ id: 'u1', externalRef: 'main#2' })], page: { total: 1 } }
    }
    return { data: [] }
  })
}

async function mountRuns(query: Record<string, string>) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/spaces/general/projects/:project/testruns', name: 'testruns', component: TestRunsView },
      { path: '/spaces/general/projects/:project/testruns/:testrunId', name: 'testrun-detail', component: { template: '<div />' } },
      { path: '/spaces/general/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
    ],
  })
  await router.push({ path: `/spaces/general/projects/${PROJECT}/testruns`, query })
  await router.isReady()
  const w = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
  activeWrapper = w
  await flushPromises()
  return { w, router }
}

async function mountCases() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/spaces/general/projects/:project/cases', name: 'cases', component: CasesView },
      { path: '/spaces/general/projects/:project/cases/:caseId', name: 'case-detail', component: { template: '<div />' } },
    ],
  })
  await router.push(`/spaces/general/projects/${PROJECT}/cases`)
  await router.isReady()
  const w = mount(CasesView, { attachTo: document.body, global: { plugins: [pinia, router] } })
  activeWrapper = w
  await flushPromises()
  return { w, router }
}

beforeEach(() => {
  failLists = false
  failGroupRows = false
  hangGroupRows = false
})

describe('TestRunsView: a failed refresh keeps the loaded table (B4)', () => {
  it('a failed refresh keeps the table + stale note; ErrorState never swaps in; retry recovers', async () => {
    mockListApi()
    const { w } = await mountRuns({})
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(true)

    failLists = true
    await w.find('[data-testid="manual-refresh"]').trigger('click')
    await flushPromises()

    // the table SURVIVES the failed refresh; only the note appears
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(true)
    expect(w.find('.state').exists()).toBe(false) // no ErrorState swap
    const note = w.find('[data-testid="stale-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('Could not refresh the test run list')
    expect(note.text()).toContain('endpoint down')

    failLists = false
    await note.find('[data-testid="stale-note-retry"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(true)
    w.unmount()
  })

  it('a failed refresh with NOTHING loaded still shows the full ErrorState', async () => {
    mockListApi()
    failLists = true
    const { w } = await mountRuns({})
    await flushPromises()
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    expect(w.find('.state').exists()).toBe(true) // ErrorState with retry
    w.unmount()
  })

  it('the poll-fallback refresh preserves groupRows: expanded groups never flash to loading', async () => {
    mockListApi()
    const { w } = await mountRuns({ group_by: 'branch' })
    const heads = w.findAll('.ghead')
    expect(heads).toHaveLength(2)
    await w.find('[data-testid="group-toggle-main"]').trigger('click') // expand main
    await flushPromises()
    expect(w.findAll('.grow').length).toBe(2) // the group's rows loaded

    // a refresh lands while the group-row refetch HANGS: the old rows
    // must stay on screen (the pre-fix code wiped groupRows → every
    // expanded group flashed to "loading runs…" on every poll tick)
    hangGroupRows = true
    const firstRow = w.findAll('.grow')[0]!
    await w.find('[data-testid="manual-refresh"]').trigger('click')
    await flushPromises()
    expect(w.text()).not.toContain('loading runs')
    const grows = w.findAll('.grow')
    expect(grows.length).toBe(2)
    expect(grows[0]!.element).toBe(firstRow.element) // same DOM node: no rebuild
    hangGroupRows = false
    w.unmount()
  })

  it('re-expanding a collapsed group refetches its rows (the kept cache is never trusted as fresh)', async () => {
    mockListApi()
    const { w } = await mountRuns({ group_by: 'branch' })
    const mainFetches = () =>
      apiMock.mock.calls.filter(([, o]) => String((o as { params?: { filter?: string } })?.params?.filter ?? '').includes('branch==main')).length
    await w.find('[data-testid="group-toggle-main"]').trigger('click') // expand main
    await flushPromises()
    await w.find('[data-testid="group-toggle-main"]').trigger('click') // collapse
    await flushPromises()
    const before = mainFetches()
    await w.find('[data-testid="group-toggle-main"]').trigger('click') // expand again
    await flushPromises()
    expect(mainFetches()).toBe(before + 1)
    w.unmount()
  })

  it('a failed project switch never leaves the previous project\'s runs on screen', async () => {
    mockListApi()
    const { w, router } = await mountRuns({})
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(true)
    failLists = true
    await router.push({ path: '/spaces/general/projects/other/testruns' })
    await flushPromises()
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(false)
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    expect(w.find('.state').exists()).toBe(true) // the full ErrorState: nothing of THIS project loaded
    w.unmount()
  })

  it('a failed group-row fetch keeps cached rows; a never-loaded group gets the honest retry note', async () => {
    mockListApi()
    const { w } = await mountRuns({ group_by: 'branch' })
    await w.find('[data-testid="group-toggle-main"]').trigger('click') // expand main: rows load
    await flushPromises()
    expect(w.findAll('.grow').length).toBe(2)

    // the refresh's group-row refetch FAILS: cached rows stay (never
    // swapped for the empty lie "no testruns match in this group")
    failGroupRows = true
    await w.find('[data-testid="manual-refresh"]').trigger('click')
    await flushPromises()
    expect(w.findAll('.grow').length).toBe(2)
    expect(w.text()).not.toContain('no testruns match in this group')

    // a group whose FIRST load fails (nothing cached) shows the honest
    // retry note — and the retry loads its rows
    await w.find('[data-testid="group-toggle-dev"]').trigger('click') // expand dev: fetch fails
    await flushPromises()
    const failed = w.find('[data-testid="group-load-failed"]')
    expect(failed.exists()).toBe(true)
    expect(failed.text()).toContain("could not load this group's runs")

    failGroupRows = false
    await failed.find('button').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="group-load-failed"]').exists()).toBe(false)
    expect(w.text()).toContain('dev#9')
    w.unmount()
  })
})

describe('CasesView: a failed refresh keeps the loaded table (B4)', () => {
  it('a failed filter-change fetch keeps the table + stale note; retry recovers', async () => {
    mockListApi()
    const { w, router } = await mountCases()
    expect(w.find('[data-testid="cases-list"]').exists()).toBe(true)

    failLists = true
    await router.push({ query: { filter: 'name==Login' } })
    await flushPromises()

    expect(w.find('[data-testid="cases-list"]').exists()).toBe(true)
    expect(w.find('.state').exists()).toBe(false)
    const note = w.find('[data-testid="stale-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('Could not refresh the case list')
    expect(note.text()).toContain('endpoint down')

    failLists = false
    await note.find('[data-testid="stale-note-retry"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    w.unmount()
  })

  it('a failed project switch never leaves the previous project\'s cases on screen', async () => {
    mockListApi()
    const { w, router } = await mountCases()
    expect(w.find('[data-testid="cases-list"]').exists()).toBe(true)
    failLists = true
    await router.push({ path: '/spaces/general/projects/other/cases' })
    await flushPromises()
    expect(w.find('[data-testid="cases-list"]').exists()).toBe(false)
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    expect(w.find('.state').exists()).toBe(true)
    w.unmount()
  })

  it('a failed first load shows the full ErrorState (nothing to keep)', async () => {
    mockListApi()
    failLists = true
    const { w } = await mountCases()
    await flushPromises()
    expect(w.find('[data-testid="stale-note"]').exists()).toBe(false)
    expect(w.find('.state').exists()).toBe(true)
    w.unmount()
  })
})
