/**
 * boardRefresh (add-dashboard-refactoring §5.1, slice D): the cadence
 * and the live trigger.
 *
 *   - ?refresh= parsing: seconds (min-30 floor), 'off'/'0', 'run'
 *     aliases, junk → the doc default rules
 *   - the timer: an interval mode bumps the generation every N seconds;
 *     off never ticks
 *   - the SSE trigger (the narrowed reading, fix-first 2):
 *     testrun.finished is the ONE frame both live modes trigger on; run
 *     mode additionally rides ONLY the transport's polling true-up
 *     ticks (a polling deployment delivers no frames at all); a started
 *     run never triggers a live-SSE board; OFF SUBSCRIBES TO NOTHING
 *     (the subscription gate includes the mode — no live connection is
 *     held open on an off board or embed)
 *   - the runtime path: a generation bump re-runs load() through the
 *     SAME seq-guarded pipeline — a trigger never fights the stale-drop
 *     (a superseded response is dropped, the newest wins)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h, nextTick, ref, type Ref } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h: hh, ref } = await import('vue')
  return {
    VChart: defineComponent({ setup: () => () => hh('div') }),
    REGISTERED: [],
    CHART_TEXT_STYLE: {},
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: {},
  }
})

const {
  MIN_REFRESH_SEC,
  effectiveRefreshMode,
  refreshModeFromQuery,
  refreshShortLabel,
  setBoardRefreshMode,
  triggerBoardRefresh,
  useBoardRefreshState,
  useBoardAutoRefresh,
} = await import('@/components/dashboards/boardRefresh')
const { useLiveStore } = await import('@/stores/live')
const DashboardRuntime = (await import('@/components/dashboards/DashboardRuntime.vue')).default
import type { DashboardDoc, Widget, WidgetDataResult } from '@/api/types'

const W: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
]
const DOC: DashboardDoc = { version: 2, name: 'Health', widgets: W }

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation(() => Promise.resolve({ data: { results: [] } }))
  setBoardRefreshMode({ kind: 'off' })
})
afterEach(() => {
  vi.useRealTimers()
  setBoardRefreshMode({ kind: 'off' })
  document.body.innerHTML = ''
})

describe('the ?refresh= grammar (§5.1)', () => {
  it('parses seconds (floored at 30), off, and the run aliases; junk is absent', () => {
    expect(refreshModeFromQuery(undefined)).toBeNull()
    expect(refreshModeFromQuery('')).toBeNull()
    expect(refreshModeFromQuery('garbage')).toBeNull()
    expect(refreshModeFromQuery('60')).toEqual({ kind: 'interval', sec: 60 })
    // the min-30 floor: a hostile ?refresh=1 must not hammer the endpoint
    expect(refreshModeFromQuery('1')).toEqual({ kind: 'interval', sec: MIN_REFRESH_SEC })
    expect(refreshModeFromQuery('10')).toEqual({ kind: 'interval', sec: 30 })
    expect(refreshModeFromQuery('off')).toEqual({ kind: 'off' })
    expect(refreshModeFromQuery('0')).toEqual({ kind: 'off' })
    expect(refreshModeFromQuery('run')).toEqual({ kind: 'run' })
    expect(refreshModeFromQuery('sse')).toEqual({ kind: 'run' })
    expect(refreshModeFromQuery('onrun')).toEqual({ kind: 'run' })
  })

  it('the effective mode: the URL token wins over the doc default; no token → the doc; neither → off', () => {
    expect(effectiveRefreshMode('30', 300)).toEqual({ kind: 'interval', sec: 30 })
    expect(effectiveRefreshMode(undefined, 300)).toEqual({ kind: 'interval', sec: 300 })
    expect(effectiveRefreshMode(undefined, undefined)).toEqual({ kind: 'off' })
    expect(effectiveRefreshMode('off', 300)).toEqual({ kind: 'off' })
    expect(effectiveRefreshMode(undefined, 10)).toEqual({ kind: 'interval', sec: 30 }) // doc floors too
  })

  it('the short labels (⟳ 30s / ⟳ 1m / ⟳ 5m / ⟳ Run / ⟳ Off)', () => {
    expect(refreshShortLabel({ kind: 'interval', sec: 30 })).toBe('30s')
    expect(refreshShortLabel({ kind: 'interval', sec: 60 })).toBe('1m')
    expect(refreshShortLabel({ kind: 'interval', sec: 300 })).toBe('5m')
    expect(refreshShortLabel({ kind: 'run' })).toBe('Run')
    expect(refreshShortLabel({ kind: 'off' })).toBe('Off')
  })
})

describe('the cadence timer', () => {
  it('an interval mode bumps the generation every N seconds; off never ticks', () => {
    vi.useFakeTimers()
    const { generation } = useBoardRefreshState()
    const before = generation.value
    setBoardRefreshMode({ kind: 'off' })
    vi.advanceTimersByTime(120_000)
    expect(generation.value).toBe(before) // off = manual only
    setBoardRefreshMode({ kind: 'interval', sec: 30 })
    vi.advanceTimersByTime(30_000)
    expect(generation.value).toBe(before + 1)
    vi.advanceTimersByTime(60_000)
    expect(generation.value).toBe(before + 3)
    // switching away clears the timer (no zombie ticks)
    setBoardRefreshMode({ kind: 'off' })
    vi.advanceTimersByTime(120_000)
    expect(generation.value).toBe(before + 3)
  })
})

describe('the SSE run-finish trigger (§5.1: data changes, not only timers)', () => {
  /** a host component running the composable (the board view's wiring);
   *  the mode is a REF so the subscription-gate tests can flip it live */
  function host(mode: Ref<{ kind: string; sec?: number }>, active: Ref<boolean> = ref(true)) {
    const norm = () => {
      const m = mode.value
      return m.kind === 'interval'
        ? { kind: 'interval' as const, sec: m.sec ?? 30 }
        : m.kind === 'run'
          ? { kind: 'run' as const }
          : { kind: 'off' as const }
    }
    return mount(
      defineComponent({
        setup() {
          useBoardAutoRefresh({ project: () => 'demo', mode: norm, active: () => active.value })
          return () => h('div')
        },
      }),
      { attachTo: document.body },
    )
  }

  it('a finished testrun triggers a refresh in INTERVAL mode (the design: not only on a timer)', async () => {
    const w = host(ref({ kind: 'interval', sec: 60 }))
    const live = useLiveStore()
    const { generation } = useBoardRefreshState()
    const before = generation.value
    live._apply({ event: 'testrun.finished', data: { project: 'demo', testrun: 'r1' } })
    expect(generation.value).toBe(before + 1)
    // a STARTED run never triggers a live-SSE board (the narrowed reading)
    live._apply({ event: 'testrun.started', data: { project: 'demo', testrun: 'r9' } })
    expect(generation.value).toBe(before + 1)
    // another project's run is not ours
    live._apply({ event: 'testrun.finished', data: { project: 'other', testrun: 'r2' } })
    expect(generation.value).toBe(before + 1)
    w.unmount()
  })

  it("RUN mode: the finished frame triggers; the polling true-up rides along; a started run does not", async () => {
    const w = host(ref({ kind: 'run' }))
    const live = useLiveStore()
    const { generation } = useBoardRefreshState()
    const before = generation.value
    // the precise frame (the onEvent path — the design's "on run finish")
    live._apply({ event: 'testrun.finished', data: { project: 'demo', testrun: 'r1' } })
    expect(generation.value).toBe(before + 1)
    // a started run must NOT trigger under live SSE
    live._apply({ event: 'testrun.started', data: { project: 'demo', testrun: 'r9' } })
    expect(generation.value).toBe(before + 1)
    // the POLLING fallback (no frames ever arrive there): the transport's
    // true-up tick is the only signal left — setPaused(false) fans onResume
    live.$patch({ conn: 'polling' })
    live.setPaused(false)
    expect(generation.value).toBe(before + 2)
    // and under LIVE SSE the connect/reconnect onResume stays silent
    live.$patch({ conn: 'live' })
    live.setPaused(false)
    expect(generation.value).toBe(before + 2)
    w.unmount()
  })

  it('OFF subscribes to NOTHING: no live connection, no refresh on a finished run (fix-first 2)', async () => {
    const live = useLiveStore()
    const spy = vi.spyOn(live, 'subscribe')
    const mode = ref<{ kind: string; sec?: number }>({ kind: 'off' })
    const w = host(mode)
    await nextTick()
    // the subscription gate includes the mode: Off holds NO connection
    expect(spy).not.toHaveBeenCalled()
    const { generation } = useBoardRefreshState()
    const before = generation.value
    live._apply({ event: 'testrun.finished', data: { project: 'demo', testrun: 'r1' } })
    expect(generation.value).toBe(before)
    // flipping live re-subscribes through the same watch
    mode.value = { kind: 'interval', sec: 60 }
    await nextTick()
    expect(spy).toHaveBeenCalledTimes(1)
    live._apply({ event: 'testrun.finished', data: { project: 'demo', testrun: 'r2' } })
    expect(generation.value).toBe(before + 1)
    spy.mockRestore()
    w.unmount()
  })

  it('inactive clears the cadence (edit mode never ticks)', () => {
    vi.useFakeTimers()
    const { generation } = useBoardRefreshState()
    const before = generation.value
    const w = host(ref({ kind: 'interval', sec: 30 }), ref(false))
    vi.advanceTimersByTime(90_000)
    expect(generation.value).toBe(before)
    w.unmount()
  })
})

describe('the runtime path: a trigger never fights the sequence id', () => {
  // NOTE the order: the fake-timer test runs FIRST — a prior test that
  // resolves a hanging fetch inside fake-timer scope leaves scheduler
  // residue that double-fires the next tick flush (a vitest artifact,
  // not component behavior: one bump = one load, proven in isolation)
  it('fake-timer cadence end-to-end: an interval re-fetches the widget data', async () => {
    let calls = 0
    apiMock.mockImplementation(() => {
      calls++
      return Promise.resolve({ data: { results: [] } })
    })
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(calls).toBe(1)
    vi.useFakeTimers()
    setBoardRefreshMode({ kind: 'interval', sec: 30 })
    vi.advanceTimersByTime(31_000)
    await flushPromises()
    expect(calls).toBe(2)
    w.unmount()
  })

  it('a generation bump re-runs the batched load; a superseded response is dropped, the newest wins', async () => {
    let resolveFirst!: (v: { data: { results: WidgetDataResult[] } }) => void
    let calls = 0
    apiMock.mockImplementation(() => {
      calls++
      if (calls === 1) return new Promise((r) => { resolveFirst = r }) // hangs until let go
      return Promise.resolve({
        data: { results: [{ ref: 'w1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.5, unit: 'ratio', testrunId: 'l2', createdAt: 2 } }] },
      })
    })
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(calls).toBe(1)
    // the refresh trigger lands while the first request hangs
    triggerBoardRefresh()
    await flushPromises()
    expect(calls).toBe(2)
    // the STALE first response arrives late — dropped by the seq guard
    resolveFirst({ data: { results: [{ ref: 'w1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.99, unit: 'ratio', testrunId: 'l1', createdAt: 1 } }] } })
    await flushPromises()
    expect(w.find('[data-testid="widget-w1"]').text()).toContain('50.0%')
    expect(w.find('[data-testid="widget-w1"]').text()).not.toContain('99')
    w.unmount()
  })
})
