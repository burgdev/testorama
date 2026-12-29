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
 * "Loading runs…" — and a failed group-row fetch keeps cached rows
 * (a never-loaded group gets the honest retry note, not a lie).
 *
 * CasesView (B4): the same keep-the-table law.
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async () => {
  // swrApi (lib/reportCache.ts:98) builds its cache key with the client's own
  // buildUrl, which the report's tree and detail reads go through
  const { apiBlob, buildUrl } = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return {
    buildUrl,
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
const { LateDefectView, LateRegistryLane } = await import('@/components/late/parts')
// the Defects tab's views are late parts: their first import is real I/O that
// the fake clock cannot advance, so a cell would read the held frame or the
// rows by the host's speed. The cells read them as a second visit does.
beforeAll(async () => {
  await LateDefectView.preload()
  await LateRegistryLane.preload()
}, 60_000)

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
      // one defect's own read never settles either: the list envelope below is
      // no answer to it, and no test here reads a defect's detail
      if (/\/defects\/[^/?]+/.test(u)) return new Promise(() => {})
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
  it('a failed live settle keeps the report on screen with the stale note, never the boot error', async () => {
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

  it('the stale note clears after a successful retry', async () => {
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

  it('a boot failure shows the shared resource state WITH retry (C2, fix-one-shell); the retry recovers', async () => {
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

  it('a missing run (404) renders the NOT-FOUND mode: no Retry, the way back instead (C2)', async () => {
    failMissing = true
    const { w } = await mountReport()
    const boot = w.find('[data-testid="rp-boot-error"]')
    expect(boot.exists()).toBe(true)
    expect(boot.text()).toContain('Test run not found')
    expect(boot.find('[data-testid="rstate-retry"]').exists()).toBe(false)
    expect(boot.text()).toContain('Back to test runs')
    w.unmount()
  })

  it('a failed fetch for a DIFFERENT run never shows the old run: the boot error takes over', async () => {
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
  it('a run switch whose DETAIL lands but whose results fail drops the old run\'s flat set', async () => {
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

  it('results landing return the default to Tests — ONCE, through the live settle', async () => {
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

  it('a viewer who touched the strip keeps their tab when results land (the pick guard)', async () => {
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
  it('a failed results fetch keeps the flat set and the stale note names the results', async () => {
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
  it('rows stay visible while the fan-out refetch hangs (the loading guard)', async () => {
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
    // a loaded row changes, as a NEW object in a NEW array: the live merge
    // settles it in place. A row pushed into the answered array moves nothing,
    // and an arrival is held behind the pill: neither asks the fan-out again
    rows = rows.map((r) => (r.id === 'rb' ? { ...r, status: 'broken' } : r))
    const asked = () => apiMock.mock.calls.filter(([u]) => String(u).endsWith(`/projects/${PROJECT}/defects`)).length
    const before = asked()
    await liveSettle()

    expect(asked()).toBeGreaterThan(before) // the hanging read is out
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
/** the thrown value of a failed list read (P2: a status the kind table reads; the
 *  mocked ApiError class carries none, so the value is duck-typed) */
let listFailure: unknown = null

function mockListApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
    const p = String(path)
    const params = opts?.params ?? {}
    if (failLists) throw listFailure ?? new Error('endpoint down')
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
  listFailure = null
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
    // expanded group flashed to "Loading runs…" on every poll tick)
    hangGroupRows = true
    const firstRow = w.findAll('.grow')[0]!
    await w.find('[data-testid="manual-refresh"]').trigger('click')
    await flushPromises()
    expect(w.text()).not.toContain('Loading runs')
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

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2 + P3) ──
// The two list states read their failure by KIND through the landed table: a 500
// with the shared sentence reads "server error (500)" under the host's `what`,
// shows the id whole and never the opaque sentence nor the API key hint; a
// network failure and a 401 keep the reachability hint; a 404 keeps the
// server's own message and guidance. The stale note over kept rows keeps the
// server's message alone (R5). Mutants: M1 (the kind test inverted) and M2
// (the hint restored on 5xx) red every 500 leg; M3 (a host flattening its
// message) reds the id line; M5 (the note fed the copy's title) reds P3.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
/** a thrown value the kind table reads: the status duck-typed on an Error */
const thrown = (status: number, message: string, guidance?: string) =>
  Object.assign(new Error(message), { status, code: 'x', ...(guidance ? { guidance } : {}) })
const KINDS: [string, unknown, { title: string; hint: string; id?: string }][] = [
  ['a 500 with the shared sentence', thrown(500, EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
  ['a network failure', thrown(0, 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
  ['a 401', thrown(401, 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
  ['a 404', thrown(404, 'no such project "x"', 'create it first'), { title: 'no such project "x"', hint: 'create it first' }],
]
/** the alert's copy under the host's `what`: the title, the id line whole, the hint, no API key, no opaque sentence */
function expectByKind(w: VueWrapper, what: string, want: { title: string; hint: string; id?: string }) {
  const alert = w.find('.state[role="alert"]')
  expect(alert.exists(), 'the error state renders').toBe(true)
  expect(alert.find('.state-title').text()).toBe(`${what}: ${want.title}`)
  expect(alert.find('.state-hint').text()).toBe(want.hint)
  const id = alert.find('code.state-id')
  if (want.id) {
    expect(id.exists(), 'the id line').toBe(true)
    expect(id.text()).toBe(want.id)
    expect(id.attributes('title')).toBe(want.id)
    expect(alert.find('.state-ref').text().replace(/\s+/g, ' ').trim()).toBe(`Correlation id ${want.id}`)
  } else {
    expect(id.exists(), 'no id line under this kind').toBe(false)
  }
  // the API key hint belongs to the network and auth kinds alone: under every other kind the alert never names it
  if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
  expect(alert.text()).not.toContain('internal error;')
  expect(alert.find('button.retry').exists()).toBe(true)
}

describe('TestRunsView / CasesView: the error copy by kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  for (const [kind, err, want] of KINDS) {
    it(`TestRunsView under ${kind} reads the table's copy under its what`, async () => {
      mockListApi()
      failLists = true
      listFailure = err
      const { w } = await mountRuns({})
      await flushPromises()
      expectByKind(w, 'Test runs unavailable', want)
      w.unmount()
    })
    it(`CasesView under ${kind} reads the table's copy under its what`, async () => {
      mockListApi()
      failLists = true
      listFailure = err
      const { w } = await mountCases()
      await flushPromises()
      expectByKind(w, 'Test cases unavailable', want)
      w.unmount()
    })
  }

  it('P3: the stale note over kept rows keeps the server\'s message alone under a 500 (never the copy\'s title)', async () => {
    mockListApi()
    const { w } = await mountRuns({})
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(true)
    failLists = true
    listFailure = thrown(500, EC_SENTENCE)
    await w.find('[data-testid="manual-refresh"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="testrun-table"]').exists()).toBe(true)
    expect(w.find('.state[role="alert"]').exists()).toBe(false)
    const note = w.find('[data-testid="stale-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain(`Could not refresh the test run list: ${EC_SENTENCE}.`)
    expect(note.text()).not.toContain('Test runs unavailable')
    w.unmount()
  })

  it('P3: the case list\'s stale note keeps the server\'s message alone under a 500', async () => {
    mockListApi()
    const { w, router } = await mountCases()
    expect(w.find('[data-testid="cases-list"]').exists()).toBe(true)
    failLists = true
    listFailure = thrown(500, EC_SENTENCE)
    await router.push({ query: { filter: 'name==Login' } })
    await flushPromises()
    expect(w.find('[data-testid="cases-list"]').exists()).toBe(true)
    expect(w.find('.state[role="alert"]').exists()).toBe(false)
    const note = w.find('[data-testid="stale-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain(`Could not refresh the case list: ${EC_SENTENCE}.`)
    expect(note.text()).not.toContain('Test cases unavailable')
    w.unmount()
  })
})

describe('simplify-filter-field: a refused filter on the two lists', () => {
  const RUNS_PATH = `/spaces/general/projects/${PROJECT}/testruns`
  const BAD_RUNS = 'malformed filter: invalid value "broken" for field "verdict" (want one of passed|failed|unstable|no-results) near "broken" at position 1'
  const refusal = () => Object.assign(new Error(BAD_RUNS), { status: 400, code: 'bad-filter' })
  const unknownField = () => Object.assign(new Error('unknown filter field "nofield"'), { status: 400, code: 'unknown-field' })
  const listCalls = (suffix: string) => apiMock.mock.calls.filter(([p]) => String(p).endsWith(suffix)).length
  const dispatch = async (event: string) => {
    useLiveStore()._dispatch({ id: 'e1', event, data: [JSON.stringify({ project: PROJECT, testrun: 'n1', case: 'n1' })] })
    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()
  }
  const button = (w: VueWrapper, name: string) => w.findAll('.state button').find((b) => b.text() === name)
  const click = async (el: Element, detail: number) => {
    el.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, detail }))
    await flushPromises()
    await vi.advanceTimersByTimeAsync(10)
    await flushPromises()
  }

  async function refusedRuns(query: Record<string, string> = {}) {
    mockListApi()
    const mounted = await mountRuns(query)
    expect(mounted.w.find('[data-testid="testrun-table"]').exists(), 'the list loaded first').toBe(true)
    failLists = true
    listFailure = refusal()
    await mounted.router.push({ query: { ...query, filter: 'verdict==broken' } })
    await flushPromises()
    return mounted
  }
  async function refusedCases(query: Record<string, string> = {}) {
    mockListApi()
    const mounted = await mountCases()
    expect(mounted.w.find('[data-testid="cases-list"]').exists(), 'the list loaded first').toBe(true)
    failLists = true
    listFailure = unknownField()
    await mounted.router.push({ query: { ...query, filter: 'nofield==1' } })
    await flushPromises()
    return mounted
  }

  it('P7 runs, typed over a loaded list: the state and both verbs; no Retry, row, count, note or export', async () => {
    const { w } = await refusedRuns()
    expect(w.find('.state-title').text()).toBe('This filter cannot be read')
    expect(w.find('.state-hint').text()).toBe('Invalid value "broken" for field "verdict" (want one of passed|failed|unstable|no-results) near "broken"')
    expect(w.findAll('.state button').map((b) => b.text())).toEqual(['Edit filter', 'Clear filter'])
    expect(w.find('[data-testid="testrun-table"]').exists(), 'no rows of the filter before').toBe(false)
    expect(w.find('[data-testid="stale-note"]').exists(), 'no could-not-refresh note').toBe(false)
    expect(w.find('[data-testid="tor-page-header-count"]').exists(), 'no count').toBe(false)
    expect(w.text(), 'no interrupted-walk detail').not.toContain('load interrupted')
    expect((w.find('[data-testid="export-csv"]').element as HTMLButtonElement).disabled, 'Export is disabled').toBe(true)
    w.unmount()
  })

  it('P7 runs, grouped: the groups leave too', async () => {
    mockListApi()
    const { w, router } = await mountRuns({ group_by: 'branch' })
    expect(w.findAll('.ghead')).toHaveLength(2)
    failLists = true
    listFailure = refusal()
    await router.push({ query: { group_by: 'branch', filter: 'verdict==broken' } })
    await flushPromises()
    expect(w.findAll('.ghead'), 'no group of the filter before').toHaveLength(0)
    expect(w.find('[data-testid="tor-page-header-count"]').exists(), 'no count').toBe(false)
    expect(w.find('.state-title').text()).toBe('This filter cannot be read')
    expect((w.find('[data-testid="export-csv"]').element as HTMLButtonElement).disabled, 'Export is disabled under a grouping').toBe(true)
    w.unmount()
  })

  it('P7 runs, compact and grouped: the menu CSV is disabled too', async () => {
    vi.stubGlobal('matchMedia', vi.fn((q: string) => ({ matches: q === '(max-width: 640px)', addEventListener: vi.fn(), removeEventListener: vi.fn() })))
    try {
      mockListApi()
      const { w, router } = await mountRuns({ group_by: 'branch' })
      failLists = true
      listFailure = refusal()
      await router.push({ query: { group_by: 'branch', filter: 'verdict==broken' } })
      await flushPromises()
      await w.find('[data-testid="testruns-toolbar-more"]').trigger('click')
      await flushPromises()
      const csv = document.querySelector<HTMLButtonElement>('[data-testid="more-csv"]')
      expect(csv, 'the menu carries the verb').not.toBeNull()
      expect(csv!.disabled, 'the menu CSV is disabled under a grouping').toBe(true)
      w.unmount()
    } finally {
      vi.unstubAllGlobals()
    }
  })

  it('P7 cases, typed over a loaded list: no row, count, status count or note; the overview states no result', async () => {
    const { w } = await refusedCases()
    expect(w.find('.state-title').text()).toBe('This filter cannot be read')
    expect(w.find('.state-hint').text()).toBe('Unknown filter field "nofield"')
    expect(w.findAll('.state button').map((b) => b.text())).toEqual(['Edit filter', 'Clear filter'])
    expect(w.find('[data-testid="cases-list"]').exists(), 'no rows').toBe(false)
    expect(w.find('[data-testid="stale-note"]').exists(), 'no note').toBe(false)
    expect(w.find('[data-testid="tor-pane-header-count"]').exists(), 'no count').toBe(false)
    expect(w.findAll('[data-testid^="case-status-"]'), 'no status count').toHaveLength(0)
    const overview = w.find('[data-testid="cases-overview-btn"]')
    await overview.trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('No overview for this filter')
    expect(document.body.textContent).toContain('It returns when the filter can be read.')
    expect(document.querySelector('[data-testid="case-overview-pane"]'), 'no overview of a result').toBeNull()
    w.unmount()
  })

  it('P7 cases, a case opened beside: it stays, and no count of the refused filter stands beside it', async () => {
    const { w } = await refusedCases({ case: 'c1' })
    expect(w.find('[data-testid="cases-fullsize"]').exists(), 'the detail pane is up').toBe(true)
    expect(w.find('[data-testid="cases-close-selection"]').exists(), 'the case stays open').toBe(true)
    expect(w.find('[data-testid="cases-pager-pos"]').exists(), 'no "0 cases" beside it').toBe(false)
    w.unmount()
  })

  it('P8 runs: Edit focuses the field; Clear drops filter and saved, keeps the grouping, and lands by keyboard only', async () => {
    // a LIVE annotation (its text covers the filter): a dead one is dropped by
    // the bar's own watch before Clear is pressed, and would prove nothing
    mockListApi()
    const list = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) =>
      String(path).endsWith('/filters')
        ? { data: [{ id: 'sf-live', name: 'Broken runs', filter: 'verdict==broken', scope: 'personal' }] }
        : list(path, opts),
    )
    const { w, router } = await mountRuns({ group_by: 'branch' })
    failLists = true
    listFailure = refusal()
    const staged = { group_by: 'branch', saved: 'sf-live', filter: 'verdict==broken' }
    await router.push({ query: staged })
    await flushPromises()
    const input = () => w.find('[data-testid="filter-input"]').element
    await click(button(w, 'Edit filter')!.element, 1)
    expect(document.activeElement, 'Edit lands on the input').toBe(input())
    expect(router.currentRoute.value.query).toEqual(staged)
    ;(document.activeElement as HTMLElement).blur()

    await click(button(w, 'Clear filter')!.element, 1)
    expect(router.currentRoute.value.query).toEqual({ group_by: 'branch' })
    expect(document.activeElement, 'a pointer Clear focuses nothing').not.toBe(input())

    await router.push({ query: staged })
    await flushPromises()
    await click(button(w, 'Clear filter')!.element, 0)
    expect(router.currentRoute.value.query).toEqual({ group_by: 'branch' })
    expect(document.activeElement, 'a keyboard Clear lands on the input').toBe(input())
    w.unmount()
  })

  it('P8 cases: Clear drops filter and saved and keeps the Flaky quick filter', async () => {
    const { w, router } = await refusedCases({ flaky: '1', saved: 'sf-gone' })
    await click(button(w, 'Clear filter')!.element, 0)
    expect(router.currentRoute.value.query).toEqual({ flaky: '1' })
    expect(document.activeElement).toBe(w.find('[data-testid="filter-input"]').element)
    w.unmount()
  })

  it('P9: a live event under a refused filter sends no list request (and does under a readable one)', async () => {
    mockListApi()
    const healthy = await mountRuns({ filter: 'verdict==failed' })
    let before = listCalls('/testruns')
    await dispatch('testrun.started')
    expect(listCalls('/testruns'), 'the control: a readable filter is asked again').toBeGreaterThan(before)
    healthy.w.unmount()

    const { w } = await refusedRuns()
    before = listCalls('/testruns')
    await dispatch('testrun.started')
    expect(listCalls('/testruns'), 'a refused filter is not asked again').toBe(before)
    expect(w.find('.state-title').exists(), 'the state stands, no skeleton').toBe(true)
    w.unmount()
  })

  it('P9: a live merge during the refused request does not drop the refusal', async () => {
    mockListApi()
    const list = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      if (opts?.params?.filter !== 'verdict==broken') return list(path, opts)
      await new Promise((r) => setTimeout(r, 300)) // the refused answer is still out when the merge fires
      throw refusal()
    })
    const { w, router } = await mountRuns({})
    useLiveStore()._dispatch({ id: 'e1', event: 'testrun.started', data: [JSON.stringify({ project: PROJECT, testrun: 'n1' })] })
    await vi.advanceTimersByTimeAsync(1400) // the merge's 1.5s debounce is armed
    await router.push({ query: { filter: 'verdict==broken' } })
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()
    expect(w.find('[data-testid="testrun-table"]').exists(), 'no rows of the filter before').toBe(false)
    expect(w.find('.state-title').text()).toBe('This filter cannot be read')
    w.unmount()
  })

  it('P9: a live event during a full load is asked for once the load lands', async () => {
    mockListApi()
    const list = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      if (opts?.params?.filter === 'verdict==failed') await new Promise((r) => setTimeout(r, 2000))
      return list(path, opts)
    })
    const { w, router } = await mountRuns({})
    await router.push({ query: { filter: 'verdict==failed' } })
    await flushPromises()
    const out = listCalls('/testruns') // the full load is out
    useLiveStore()._dispatch({ id: 'e1', event: 'testrun.started', data: [JSON.stringify({ project: PROJECT, testrun: 'n1' })] })
    await vi.advanceTimersByTimeAsync(1800) // the merge's debounce ends inside the load
    expect(listCalls('/testruns'), 'nothing is asked over a load in flight').toBe(out)
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()
    expect(listCalls('/testruns'), 'asked once after the load lands').toBe(out + 1)
    w.unmount()
  })

  it('P9 cases: the same for a testcase event', async () => {
    mockListApi()
    const healthy = await mountCases()
    let before = listCalls('/testcases')
    await dispatch('testcase.first_seen')
    expect(listCalls('/testcases'), 'the control: a readable list is asked again').toBeGreaterThan(before)
    healthy.w.unmount()

    const { w } = await refusedCases()
    before = listCalls('/testcases')
    await dispatch('testcase.first_seen')
    expect(listCalls('/testcases')).toBe(before)
    w.unmount()
  })

  it('P10: a 500 and a 400 of another code keep the rows, the note and no verbs', async () => {
    for (const failure of [
      Object.assign(new Error('internal error'), { status: 500, code: 'internal' }),
      Object.assign(new Error('bad page size'), { status: 400, code: 'invalid-request' }),
    ]) {
      mockListApi()
      failLists = false
      const { w, router } = await mountRuns({})
      failLists = true
      listFailure = failure
      await router.push({ path: RUNS_PATH, query: { filter: 'verdict==failed' } })
      await flushPromises()
      expect(w.find('[data-testid="testrun-table"]').exists(), `${failure.message}: the rows stay`).toBe(true)
      expect(w.find('[data-testid="stale-note"]').exists(), `${failure.message}: the note`).toBe(true)
      expect(w.find('[data-testid="stale-note-retry"]').exists(), `${failure.message}: Retry`).toBe(true)
      expect(w.text()).not.toContain('Edit filter')
      w.unmount()
    }
  })

  it('P10 cases: the same two failures keep the rows, the note and the count', async () => {
    for (const failure of [
      Object.assign(new Error('internal error'), { status: 500, code: 'internal' }),
      Object.assign(new Error('bad page size'), { status: 400, code: 'invalid-request' }),
    ]) {
      mockListApi()
      failLists = false
      const { w, router } = await mountCases()
      failLists = true
      listFailure = failure
      await router.push({ query: { filter: 'verdict==failed' } })
      await flushPromises()
      expect(w.find('[data-testid="cases-list"]').exists(), `${failure.message}: the rows stay`).toBe(true)
      expect(w.find('[data-testid="stale-note"]').exists(), `${failure.message}: the note`).toBe(true)
      expect(w.find('[data-testid="stale-note-retry"]').exists(), `${failure.message}: Retry`).toBe(true)
      expect(w.find('[data-testid="tor-pane-header-count"]').exists(), `${failure.message}: the count stays`).toBe(true)
      expect(w.text()).not.toContain('Edit filter')
      w.unmount()
    }
  })
})
