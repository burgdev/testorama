/**
 * Background loading (add-report-ux-refinements item 3): the root cause
 * was the live store's 3s polling fallback + every reconnect firing
 * onResume → scheduleLiveRefresh → a FULL refetch → wholesale list
 * replacement → flicker — for FINISHED runs whose data never moves.
 *
 * This spec pins the fix end-to-end with FAKE TIMERS + injected
 * responses:
 *   3.1/3.4  a finished run's transport ticks (polling fallback,
 *            resume advisories) do a CHEAP summary-projection check
 *            first — the heavy results/tree refetch fires ONLY when
 *            the projection changed; the check itself runs at most
 *            every 45s (the 30–60s band) and immediately on
 *            visibilitychange.
 *   3.2      NO-FLICKER: an unchanged heavy refetch (a live run's
 *            settle) keeps state identities — the [run, results]
 *            watcher never re-fires its defects/attachments fan-out,
 *            and the visible row elements survive.
 *   3.3      LIVE runs are unchanged: SSE arrivals still refresh.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the report's tree and detail reads go through swrApi (lib/reportCache.ts:98),
// which builds its cache key with the client's own buildUrl: the mock keeps the
// real one
vi.mock('@/api/client', async () => ({
  buildUrl: (await vi.importActual<typeof import('@/api/client')>('@/api/client')).buildUrl,
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

// jsdom has no canvas — the overview pane's VChart renders as a stub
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

import type { ResultItem, TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)
const { useLiveStore } = await import('@/stores/live')

const TESTRUN = 'l1'
const PROJECT = 'demo'

const FINISHED_COUNTS = { passed: 2, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 4, flaky: 1, newFails: 1 }
/** mutable: the injected summary — flip it to simulate the run moving */
let runState: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { ...FINISHED_COUNTS },
  properties: { 'executor.name': 'demo', 'env.browser': 'chromium' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'ra', caseId: 'case-a', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_flaky', status: 'passed', flaky: true }),
  mk({ id: 'rd', caseId: 'case-d', name: 'test_broken', status: 'broken' }),
]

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

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/results/groupings')) return { data: [{ key: 'suite', label: 'Suites' }] }
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/results') && u.includes('api')) return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', type: 'verdict-trend', data: [] }] } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: runState }
    return { data: {} }
  })
}

/** call counters by surface: the light summary vs the heavy state */
function counts() {
  const list = apiMock.mock.calls.filter(([u]) => {
    const s = String(u)
    return s.includes(`/testruns/${TESTRUN}/results`) && s.includes('api') && !s.includes('/tree') && !s.includes('/attachments')
  }).length
  const tree = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
  const summary = apiMock.mock.calls.filter(([u]) => {
    const s = String(u)
    // /failure-groups (the §4 Failures tab) also matches the bare
    // testrun shape — exclude it like /attachments: it is tab data,
    // not the summary projection this counter measures (fix round:
    // the eager fetch broke after.summary 6 vs 5)
    return s.includes(`/testruns/${TESTRUN}`) && s.includes('api') && !s.includes('/results') && !s.includes('/report') && !s.includes('/failure-groups')
  }).length
  const defects = apiMock.mock.calls.filter(([u]) => String(u).includes('/defects')).length
  return { list, tree, summary, defects }
}

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
// Pre-import both the report view and its lazy RunOverviewView child at module
// load so cold transform cost never rides cell 1's timeout or races before = counts().
const TestRunReportView = (await import('@/views/TestRunReportView.vue')).default
await import('@/components/report/RunOverviewView.vue')

/** real wall-clock timer captured before vi.useFakeTimers() for yielding to any
 *  in-flight async component chunk load without advancing fake time past t = 0 */
const realSetTimeout = globalThis.setTimeout
/** original global fetch captured once at module load for L8 restore proof */
const ORIGINAL_FETCH = globalThis.fetch

/** AbortSignal-aware pending SSE stream stub: keeps useLiveStore().connect()
 *  quietly pending instead of dialing loopback and tripping _startPolling(). */
function pendingSseFetch(_input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  return new Promise<Response>((_resolve, reject) => {
    const abort = () => reject(Object.assign(new Error('Aborted'), { name: 'AbortError' }))
    if (init?.signal?.aborted) {
      abort()
      return
    }
    init?.signal?.addEventListener('abort', abort, { once: true })
  })
}

/** the wrapper mounted by mountReport — afterEach unmounts it even
 * when a test fails mid-body (the load-hardening cleanup below) */
let activeWrapper: Awaited<ReturnType<typeof mountReport>>['w'] | null = null

/** settle under FAKE timers: microtask flush + 0ms timers, a few turns */
async function settle() {
  for (let i = 0; i < 4; i++) await vi.advanceTimersByTimeAsync(0)
}

/** settle until ReportDetailBody's async RunOverviewView child has fired and
 *  settled its one boot fetch (/dashboards/data: it takes the run from the
 *  host, openspec fix-false-facts R2) beside the host's run read, at fake
 *  t = 0. */
async function settleOverviewBoot() {
  for (let i = 0; i < 40; i++) {
    await settle()
    if (
      apiMock.mock.calls.some(([u]) => String(u).includes('/dashboards/data')) &&
      counts().summary >= 1
    ) {
      await settle()
      return
    }
    await new Promise<void>((r) => realSetTimeout(r, 5))
  }
  throw new Error('mountReport: RunOverviewView boot fetch (/dashboards/data) did not settle')
}

async function mountReport() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
  const w = mount(TestRunReportView, { global: { plugins: [router] }, attachTo: document.body })
  activeWrapper = w
  await settleOverviewBoot()
  return { w, router }
}

beforeEach(() => {
  vi.useFakeTimers()
  globalThis.fetch = vi.fn(pendingSseFetch) as typeof globalThis.fetch
  setActivePinia(createPinia())
  runState = { ...runState, lifecycle: 'finished', counters: { ...FINISHED_COUNTS } }
  mockApi()
})
afterEach(() => {
  // LOAD HARDENING (fix round): a failed or timed-out test skips its
  // own w.unmount() — the zombie view keeps its document listeners,
  // live consumer and cadence interval alive, and every LATER test in
  // this file inherits its api calls (the under-load flake cascade;
  // pinned by a three-cycle diagnostic: with clean unmounts every
  // cycle makes the exact same call set). Unmount what is still up.
  try {
    activeWrapper?.unmount()
  } catch {
    /* the test already unmounted it — nothing to do */
  }
  activeWrapper = null
  globalThis.fetch = ORIGINAL_FETCH
  expect(globalThis.fetch).toBe(ORIGINAL_FETCH)
  vi.useRealTimers()
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('finished runs: cheap-check first, cadence-gated (3.1, 3.4)', () => {
  it('a polling tick does the LIGHT check only — no heavy refetch while the summary is unchanged', async () => {
    const { w } = await mountReport()
    const store = useLiveStore()
    // let the boot's [run, results] watcher fan-out settle (defects etc.)
    await vi.advanceTimersByTimeAsync(300)
    const before = counts()

    // the root-cause path itself: the 3s polling fallback engages and
    // fires its onResume advisory — the view must answer with the
    // CHEAP check, not the heavy refetch
    store._startPolling()
    await vi.advanceTimersByTimeAsync(3000)
    const afterOne = counts()
    expect(afterOne.summary).toBe(before.summary + 1) // the light check ran
    expect(afterOne.list).toBe(before.list) // NO heavy list refetch
    expect(afterOne.tree).toBe(before.tree) // NO tree refetch

    // more ticks INSIDE the 45s cadence window: not even a light check
    await vi.advanceTimersByTimeAsync(3000)
    await vi.advanceTimersByTimeAsync(3000)
    const afterMore = counts()
    expect(afterMore.summary).toBe(before.summary + 1) // throttled: still one
    expect(afterMore.list).toBe(before.list)
    w.unmount()
  })

  it('the 45s cadence: past the window, the interval ticks the next check', async () => {
    const { w } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    const before = counts()
    // finishedTimer starts at fake t = 0 inside mountReport(); advancing
    // 44,699 ms after the 300 ms boot settle reaches t = 44,999 (1 ms before
    // the 45 s tick) — zero summary checks may fire before the tick.
    await vi.advanceTimersByTimeAsync(44_699)
    expect(counts().summary).toBe(before.summary)
    // +1 ms lands on t = 45,000: the view's OWN interval ticks once (healthy
    // SSE fires no periodic advisories — the view owns the finished-run cadence).
    await vi.advanceTimersByTimeAsync(1)
    const after = counts()
    expect(after.summary).toBe(before.summary + 1)
    expect(after.list).toBe(before.list)
    expect(after.tree).toBe(before.tree)
    w.unmount()
  })

  it('visibilitychange (tab re-focus) checks immediately, bypassing the cadence', async () => {
    const { w } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    const store = useLiveStore()
    store._startPolling()
    await vi.advanceTimersByTimeAsync(3000) // a tick: the check ran
    const before = counts()

    // 5s later (inside the 45s window) the tab comes back into view
    await vi.advanceTimersByTimeAsync(5000)
    const vis = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible' as DocumentVisibilityState)
    document.dispatchEvent(new Event('visibilitychange'))
    await settle()
    vis.mockRestore()
    const after = counts()
    expect(after.summary).toBe(before.summary + 1) // forced: refocus checks now
    expect(after.list).toBe(before.list) // still no heavy refetch (unchanged)
    w.unmount()
  })

  it('a CHANGED summary escalates: the heavy true-up runs and the header follows', async () => {
    const { w } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    const store = useLiveStore()
    // the run moved: one more failed test (the projection changes)
    runState = { ...runState, counters: { ...FINISHED_COUNTS, failed: 2, total: 5 } }
    const before = counts()
    // a lifecycle frame fires the resume advisory → cheap check → change
    store._dispatch({ id: 'f1', event: 'testrun.finished', data: [JSON.stringify({ testrun: TESTRUN })] })
    await settle()
    await vi.advanceTimersByTimeAsync(300)
    const after = counts()
    // the check + the true-up's own re-read (refreshLive's fetchRun
    // re-reads the detail it just compared — one extra LIGHT call on
    // the rare changed path; the unchanged path above stays at +1)
    expect(after.summary).toBe(before.summary + 2)
    expect(after.list).toBeGreaterThan(before.list) // the heavy refetch
    expect(after.tree).toBeGreaterThan(before.tree)
    // the header's honest counters followed the change
    expect(w.find('[data-testid="status-total"]').text()).toContain('5')
    expect(w.find('[data-testid="status-failed"]').text()).toContain('2')
    w.unmount()
  })

  it('key-order drift in the counters NEVER reads as a change (review fix: stableJson)', async () => {
    const { w } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    const store = useLiveStore()
    // same counters, keys inserted in a DIFFERENT order: byte-level
    // JSON differs, the content does not — a proxy re-serializing the
    // map must never trigger the flicker
    const c = FINISHED_COUNTS
    runState = { ...runState, counters: { skipped: c.skipped, failed: c.failed, total: c.total, passed: c.passed, unknown: c.unknown, broken: c.broken, newFails: c.newFails, flaky: c.flaky } }
    const before = counts()
    store._startPolling()
    await vi.advanceTimersByTimeAsync(3000)
    const after = counts()
    expect(after.summary).toBe(before.summary + 1) // the cheap check ran
    expect(after.list).toBe(before.list) // unchanged: no rebuild
    expect(after.tree).toBe(before.tree)
    w.unmount()
  })

  it('a hidden tab pauses the cadence: the interval tick does nothing (review fix)', async () => {
    const { w } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    const before = counts()
    const vis = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden' as DocumentVisibilityState)
    await vi.advanceTimersByTimeAsync(45_000) // the interval fires while hidden
    vis.mockRestore()
    const after = counts()
    expect(after.summary).toBe(before.summary) // no fetch at all
    expect(after.list).toBe(before.list)
    expect(after.tree).toBe(before.tree)
    w.unmount()
  })
})

describe('NO-FLICKER: unchanged data never rebuilds (3.2)', () => {
  it('a LIVE settle with identical data keeps identities: no watcher re-fan-out, rows survive', async () => {
    runState = { ...runState, lifecycle: 'live', endedAt: undefined }
    const { w } = await mountReport()
    await vi.advanceTimersByTimeAsync(300)
    const store = useLiveStore()
    const before = counts()
    const firstRow = document.querySelector('.trow')
    expect(firstRow).toBeTruthy()

    // SSE arrival (a progress frame for THIS run) → the 1200ms debounced
    // settle refetches — and the responses are byte-identical
    store._dispatch({ id: 'p1', event: 'testrun.progress', data: [JSON.stringify({ testrun: TESTRUN })] })
    await vi.advanceTimersByTimeAsync(1200) // the debounce
    await settle()
    await vi.advanceTimersByTimeAsync(300) // past the tab-data debounce

    const after = counts()
    // the settle DID run (live runs refresh on events — 3.3 unchanged)…
    expect(after.list).toBeGreaterThan(before.list)
    expect(after.tree).toBeGreaterThan(before.tree)
    // …but the unchanged payloads kept the old identities: the
    // [run, results] watcher never re-fired its defects fan-out
    expect(after.defects).toBe(before.defects)
    // and the visible row element is still the SAME node (no rebuild)
    expect(document.body.contains(firstRow)).toBe(true)
    w.unmount()
  })
})
