/**
 * The report's Keep-forever control (openspec add-pin-to-cli-and-ui,
 * task 2.1): the 3-dot menu's retention pin — the item's two states
 * (the label carries the state, the Hide family's grammar), the pin
 * flow (one click: the POST with the reason naming the surface, the
 * toast naming the exemption, the refetch, the sub-row tag, the label
 * flip), the unpin flow (the confirmation dialog whose copy names the
 * deletion and the way back; Cancel leaves it pinned), the permission's two
 * states (the item for a writer profile, absent for a viewer — hidden,
 * never disabled; the tag is data and shows for both), and the live
 * event refresh (testrun.pinned/unpinned refresh the open view).
 *
 * Mutants this cell reds: M3 the label ignores the run's pinned; M4
 * the item renders ungated; M6 the unpin is one click with no dialog;
 * M8 the consumer ignores the events.
 *
 * The words (openspec simplify-ui-words, design 2.6) are pinned whole.
 * Its mutants: the dialog without the deletion, and the quota half
 * dropped from the tag's tooltip.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the report's detail/tree reads go through swrApi (lib/reportCache),
// whose cache key builds through the client's own buildUrl — the mock
// keeps the real one (the reportBackgroundLoading spec's precedent)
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
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { series: { itemStyle: { opacity: 0.55 } } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

import type { MeProfile, ResultItem, TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)
const { __resetReportCache } = await import('@/lib/reportCache')
const { useLiveStore } = await import('@/stores/live')
const { useAuthStore } = await import('@/stores/auth')

const TESTRUN = 'l1'
/** the tag's tooltip: the same sentence the runs list's chip carries */
const PIN_TITLE = 'Kept forever: cleanup skips this run. Its files still count toward the quota.'
const PROJECT = 'demo'

/** mutable: the server's own state — the pin POST flips it, the refetch
 *  re-reads it (the honest read-back road the flow must take) */
let runState: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite', pinned: false,
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 2, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 4, flaky: 1, newFails: 1 },
  properties: { 'executor.name': 'demo' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'ra', caseId: 'case-a', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})
const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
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

/** the pin/unpin POSTs the control made (url, body) — the flow's teeth */
const pinPosts: Array<{ url: string; body: Record<string, unknown> }> = []

function mockApi() {
  apiMock.mockReset()
  pinPosts.length = 0
  apiMock.mockImplementation(async (url: string | URL, opts?: { method?: string; body?: unknown }) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (opts?.method === 'POST' && /\/testruns\/[^/]+\/(un)?pin$/.test(u)) {
      const unpin = u.endsWith('/unpin')
      pinPosts.push({ url: u, body: { ...((opts.body as Record<string, unknown>) ?? {}) } })
      runState = { ...runState, pinned: !unpin }
      return { data: { id: TESTRUN, projectId: PROJECT, pinned: !unpin } }
    }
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

/** THE PERMISSION'S TWO STATES: a key principal carrying
 *  testruns:write on the project (the editor lane's bundle) vs a
 *  read-only viewer. */
const writerProfile: MeProfile = {
  kind: 'key', id: 'k1', name: 'ci-lane', scopes: ['testruns:write'],
  projects: [{ project: PROJECT, roles: ['editor'], scopes: ['testruns:write'], bypasses_standing_filters: false }],
}
const viewerProfile: MeProfile = {
  kind: 'key', id: 'k2', name: 'viewer', scopes: ['read:*'],
  projects: [{ project: PROJECT, roles: ['viewer'], scopes: ['read:*'], bypasses_standing_filters: false }],
}

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const TestRunReportView = (await import('@/views/TestRunReportView.vue')).default
await import('@/components/report/RunOverviewView.vue')

/** AbortSignal-aware pending SSE stream stub: keeps useLiveStore().connect()
 *  quietly pending instead of dialing loopback (reportBackgroundLoading's
 *  precedent). */
const ORIGINAL_FETCH = globalThis.fetch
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

const { waitForFact, toastsOf, drainToasts, piniaOf } = await import('./helpers/stableFact')

/** the run's detail-envelope refetch count — the refetch proof */
function detailFetches(): number {
  return apiMock.mock.calls.filter(([u]) => {
    const s = String(u)
    return s.includes(`/testruns/${TESTRUN}`) && s.includes('api') && !s.includes('/results') && !s.includes('/report') && !s.includes('/failure-groups') && !s.includes('/pin')
  }).length
}

let activeWrapper: VueWrapper | null = null

async function mountReport(profile: MeProfile | null) {
  __resetReportCache()
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
  const w = mount(TestRunReportView, { global: { plugins: [router, createPinia()] }, attachTo: document.body })
  activeWrapper = w
  await flushPromises()
  await flushPromises()
  useAuthStore(piniaOf(w)).profile = profile
  await flushPromises()
  return { w, router }
}

/** open the ⋮ menu (the panel teleports to <body>) */
async function openMenu(w: VueWrapper) {
  await w.find('[data-testid="report-menu"]').trigger('click')
  await flushPromises()
  await flushPromises()
}

/** the sub row's pinned tag, as the document carries it */
const pinTag = () => document.querySelector('[data-testid="rp-pinned-tag"]')
const menuItem = (key: string) => document.querySelector(`[data-testid="menu-${key}"]`)

beforeEach(() => {
  globalThis.fetch = vi.fn(pendingSseFetch) as typeof globalThis.fetch
  setActivePinia(createPinia())
  runState = { ...runState, pinned: false }
  mockApi()
})
afterEach(() => {
  try {
    if (activeWrapper) drainToasts(activeWrapper)
    activeWrapper?.unmount()
  } catch {
    /* the test already unmounted it */
  }
  activeWrapper = null
  globalThis.fetch = ORIGINAL_FETCH
  document.body.innerHTML = ''
  __resetReportCache()
  sessionStorage.clear()
})

describe('the report\'s Keep-forever control', () => {
  it('the label carries the state: Keep forever on an unpinned run, Stop keeping forever… on a pinned one; the tag follows the run', async () => {
    const { w } = await mountReport(writerProfile)
    await openMenu(w)
    // M3's teeth: the label reads the run's pinned state, not a hard-coded word
    expect(menuItem('pin')!.textContent).toContain('Keep forever')
    expect(pinTag()).toBeNull() // unpinned: no tag
    w.unmount()

    runState = { ...runState, pinned: true }
    const { w: wp } = await mountReport(writerProfile)
    await openMenu(wp)
    expect(menuItem('pin')!.textContent).toContain('Stop keeping forever')
    expect(pinTag()).not.toBeNull() // M5's report-side: the sub-row tag
    expect(pinTag()!.textContent).toContain('pinned')
    expect(pinTag()!.getAttribute('title')).toBe(PIN_TITLE)
    wp.unmount()
  })

  it('pin is ONE click: the POST with the reason naming the surface, the toast naming the exemption, the refetch, the tag and the label flip', async () => {
    const { w } = await mountReport(writerProfile)
    await openMenu(w)
    ;(menuItem('pin') as HTMLElement).click()
    await waitForFact('the pin POST fired with the reason naming the surface', () => {
      expect(pinPosts, `posts: ${JSON.stringify(pinPosts)}`).toHaveLength(1)
      expect(pinPosts[0]!.url).toContain(`/testruns/${TESTRUN}/pin`)
      expect(pinPosts[0]!.body.reason).toBe('pinned from the report')
    })
    await waitForFact('the toast names the exemption', () => {
      expect(toastsOf(w).map((t) => t.text)).toContain('Kept forever: cleanup will skip this run')
    })
    expect(toastsOf(w).map((t) => t.text)).not.toContain('Run pinned: exempt from the retention sweep')
    // the refetch re-read the run: the tag shows, the label flipped
    await waitForFact('the refetch landed the tag on the sub row', () => {
      expect(pinTag()).not.toBeNull()
    })
    expect(detailFetches()).toBeGreaterThanOrEqual(2) // boot + the refetch
    await openMenu(w)
    expect(menuItem('pin')!.textContent).toContain('Stop keeping forever')
    // NO dialog rode the pin (one click — ruling 3.3)
    expect(document.querySelector('[data-testid="pin-confirm-dialog"]')).toBeNull()
    w.unmount()
  })

  it('unpin confirms: the dialog names the deletion and the way back, Cancel leaves it pinned, the confirm posts and clears the tag', async () => {
    runState = { ...runState, pinned: true }
    const { w } = await mountReport(writerProfile)
    await openMenu(w)
    ;(menuItem('pin') as HTMLElement).click()
    await flushPromises()
    await flushPromises()
    // M6's teeth: the unpin opens the confirmation dialog, never a direct POST
    const dialog = document.querySelector('[data-testid="pin-confirm-dialog"]')
    expect(dialog).not.toBeNull()
    expect(pinPosts).toHaveLength(0) // nothing posted while the dialog is up
    expect(dialog!.textContent).toContain('Stop keeping this test run?')
    const copy = dialog!.querySelector('.rp-confirm-copy')!.textContent!.replace(/\s+/g, ' ').trim()
    expect(copy).toBe("Cleanup can delete this run's data once it is past its keep time, or sooner if storage is over quota. Choose Keep forever again to protect it.")
    expect(dialog!.textContent).not.toMatch(/ladder|sweep|TTL/)

    // Cancel: the dialog closes, the run stays pinned, nothing posted
    ;(document.querySelector('[data-testid="pin-cancel"]') as HTMLElement).click()
    await flushPromises()
    await flushPromises()
    await waitForFact('the dialog left after Cancel (past its exit fade)', () => {
      expect(document.querySelector('[data-testid="pin-confirm-dialog"]')).toBeNull()
    })
    expect(pinPosts).toHaveLength(0)
    expect(pinTag()).not.toBeNull()

    // Confirm: the unpin POST with its reason, the toast, the tag cleared
    await openMenu(w)
    ;(menuItem('pin') as HTMLElement).click()
    await flushPromises()
    await flushPromises()
    await waitForFact('the dialog reopened for the confirm', () => {
      expect(document.querySelector('[data-testid="pin-confirm"]')).not.toBeNull()
    })
    ;(document.querySelector('[data-testid="pin-confirm"]') as HTMLElement).click()
    await waitForFact('the unpin POST fired with the reason', () => {
      expect(pinPosts).toHaveLength(1)
      expect(pinPosts[0]!.url).toContain(`/testruns/${TESTRUN}/unpin`)
      expect(pinPosts[0]!.body.reason).toBe('unpinned from the report')
    })
    await waitForFact('the toast names the next cleanup', () => {
      expect(toastsOf(w).map((t) => t.text)).toContain('No longer kept forever: the next cleanup includes this run')
    })
    expect(toastsOf(w).map((t) => t.text)).not.toContain('Run unpinned: the retention ladder resumes at the next sweep')
    await waitForFact('the tag left the sub row', () => {
      expect(pinTag()).toBeNull()
    })
    w.unmount()
  })

  it('the permission\'s two states: the item for a writer, ABSENT for a viewer (hidden, never disabled); the tag is data and shows for both', async () => {
    runState = { ...runState, pinned: true }
    const { w } = await mountReport(writerProfile)
    await openMenu(w)
    expect(menuItem('pin')).not.toBeNull()
    expect(pinTag()).not.toBeNull()
    w.unmount()

    const { w: wv } = await mountReport(viewerProfile)
    await openMenu(wv)
    // M4's teeth: a viewer without testruns:write never gets the offer
    expect(menuItem('pin')).toBeNull()
    // the tag is data, gated by nothing
    expect(pinTag()).not.toBeNull()
    wv.unmount()
  })

  it('an open view follows the pin events: testrun.pinned through the live store refreshes the run', async () => {
    const { w } = await mountReport(viewerProfile)
    const before = detailFetches()
    expect(pinTag()).toBeNull()
    // another principal pins the run: the server flips, the event rides
    runState = { ...runState, pinned: true }
    const live = useLiveStore(piniaOf(w))
    // the fake clock goes in BEFORE the action that arms the debounce
    vi.useFakeTimers()
    try {
      live._apply({ event: 'testrun.pinned', data: { project: PROJECT, testrun: TESTRUN, pinned: true } })
      // the settle is debounced (LIVE_SETTLE_MS = 1200, TestRunReportView.vue's
      // own constant): pastOwnTimer advances the component's own timer once
      const { pastOwnTimer } = await import('./helpers/stableFact')
      await pastOwnTimer(1200)
      await waitForFact('the refresh re-read the pinned run', () => {
        expect(pinTag()).not.toBeNull()
      })
      expect(detailFetches()).toBeGreaterThan(before)
    } finally {
      vi.useRealTimers()
    }
    w.unmount()
  })
})
