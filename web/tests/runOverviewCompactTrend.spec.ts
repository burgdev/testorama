/**
 * THE RUN-SUMMARY SHEET'S TREND HAS NO LEGEND AT THE COMPACT TIER
 * (fix-micro-2026-12-05; the report head's UI review of record, P2-2):
 * inside the sheet's ~300px body the five verdict words wrap and the
 * second row ("unknown") painted over the plot's top y-axis label at
 * 390.
 *
 * The law (the change's design 4): the view hands the builder its own
 * hide mode at the compact tier and nothing above it; the x axis and
 * the series are the builder's output unchanged at every tier (NOT the
 * compact chart law's label budget: that would cut the sheet's one full
 * run label down to two slot-width stubs); the chart is KEYED by the
 * tier, so a legend already drawn cannot outlive the option that
 * dropped it under ECharts' option merge.
 *
 * jsdom lays nothing out and has no matchMedia: the tiers are stubbed
 * the way compareCompact.spec.ts stubs them, with listeners the flip
 * test fires. The chart is a stub that counts its mounts; the option is
 * read back from the stub's props. The builder is the real one.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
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

const chart = vi.hoisted(() => ({ mounts: 0 }))

vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    emits: { click: null },
    setup(_, { emit }) {
      // each mount takes the next number: a re-mount is a new instance
      const mine = String(++chart.mounts)
      return () =>
        h('div', { class: 'chart-stub', 'data-testid': 'trend-chart', 'data-mount': mine, onClick: () => emit('click', { dataIndex: 0 }) })
    },
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme,
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 },
    MOTION: { draw: 600, update: 200, easing: 'quarticOut' },
    chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' } },
    chartVar: (_name: string, fallback: string) => fallback,
  }
})

vi.mock('@/lib/dashboardCharts', async () => {
  const actual = (await vi.importActual('@/lib/dashboardCharts')) as typeof import('@/lib/dashboardCharts')
  return { ...actual, verdictTrendOption: vi.fn(actual.verdictTrendOption) }
})

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { TestRunDetail, TrendPoint } from '@/api/types'
import { nextTick } from 'vue'
const apiMock = vi.mocked((await import('@/api/client')).api)
const { verdictTrendOption } = await import('@/lib/dashboardCharts')
const trendSpy = vi.mocked(verdictTrendOption)
const { VChart } = await import('@/lib/echartsCore')

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const RunOverviewView = (await import('@/components/report/RunOverviewView.vue')).default

const run: TestRunDetail = {
  id: 'run-9', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
  createdAt: 3, startedAt: 3, endedAt: 4, resultSeq: 0,
  counters: { passed: 6, failed: 2, broken: 1, skipped: 1, unknown: 1, total: 11, flaky: 0, newFails: 0, knownFails: 0 },
  properties: {},
}

/** ten runs of one day, titled: the axis labels are plain titles */
const points: TrendPoint[] = Array.from({ length: 10 }, (_, i) => ({
  testrunId: `run-${i}`,
  title: `Nightly regression #${i + 1}`,
  createdAt: i + 1,
  counts: { passed: 6, failed: 2, broken: 1, skipped: 1, unknown: i % 2, total: 11, flaky: 0 },
}))

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', type: 'verdict-trend', data: points }] } }
    if (u.includes('/testruns/run-9')) return { data: run }
    return { data: {} }
  })
}

type Tier = 'compact' | 'narrow' | 'wide'

/** the viewport as the tier law reads it (lib/viewport: the compact
 *  query, the narrow query); the listeners a flip fires ride along */
function stubViewport(tier: Tier) {
  let now = tier
  const listeners: { kind: 'compact' | 'narrow'; fn: (matches: boolean) => void }[] = []
  vi.stubGlobal(
    'matchMedia',
    vi.fn().mockImplementation((q: string) => {
      const kind = q.includes('max-width: 640px') ? 'compact' : 'narrow'
      return {
        get matches() {
          return now === kind
        },
        media: q,
        onchange: null,
        addListener: () => {},
        removeListener: () => {},
        addEventListener: (_: 'change', fn: (e: { matches: boolean }) => void) => listeners.push({ kind, fn: (m) => fn({ matches: m }) }),
        removeEventListener: () => {},
        dispatchEvent: () => false,
      }
    }),
  )
  return {
    flip(to: Tier) {
      now = to
      for (const l of [...listeners]) l.fn(l.kind === to)
    },
  }
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
  chart.mounts = 0
  trendSpy.mockClear()
})
afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

async function mountOverview(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(RunOverviewView, { props: { project: 'demo', testrunId: 'run-9', testrun: run, embedded: true }, global: { plugins: [router] } })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

type Option = { legend?: unknown; xAxis?: unknown; series?: unknown }
type Mounted = Awaited<ReturnType<typeof mountOverview>>['w']

/** the TREND chart (the one wearing the trend-chart class, the totals
 *  card's donut being the other): the option it was handed, and its
 *  mount number (a re-mount is a new number) */
function trendOf(w: Mounted): { option: Option; mount: string } {
  const c = w.findAllComponents(VChart).find((x) => x.classes().includes('trend-chart'))
  expect(c, 'the trend chart rendered (points served)').toBeTruthy()
  return { option: c!.props('option') as Option, mount: c!.attributes('data-mount') ?? '' }
}

describe("the run-summary sheet's trend carries no legend at the compact tier", () => {
  it('compact (390): the builder is handed its hide mode and the option carries no legend; the x axis and the series are the wide tier’s, unchanged', async () => {
    stubViewport('wide')
    const wideView = await mountOverview('/spaces/general/projects/demo/testruns/run-9/report')
    const wide = trendOf(wideView.w)
    const wideCalls = trendSpy.mock.calls.length
    wideView.w.unmount()
    document.body.innerHTML = ''

    stubViewport('compact')
    const { w } = await mountOverview('/spaces/general/projects/demo/testruns/run-9/report')
    const compact = trendOf(w)
    // the wide tier keeps the legend, as before this change, and passes no display mode
    expect(wide.option.legend).toMatchObject({ top: 0 })
    expect(trendSpy.mock.calls[wideCalls - 1]?.[1]?.display).toBeUndefined()
    // the compact tier: the hide mode reaches the builder, and no legend reaches the chart
    expect(trendSpy.mock.calls.at(-1)?.[1]?.display).toEqual({ legend: 'hide' })
    expect(compact.option.legend).toBeUndefined()
    // NOT the compact chart law: the labels and the series are what the wide tier renders
    expect(compact.option.xAxis).toEqual(wide.option.xAxis)
    expect(compact.option.series).toEqual(wide.option.series)
    expect(compact.option.xAxis).toMatchObject({ axisLabel: { interval: 'auto' } })
    w.unmount()
  })

  it('narrow (820, the sheet) and wide (1440, the pane): the legend renders as before', async () => {
    for (const tier of ['narrow', 'wide'] as const) {
      stubViewport(tier)
      const { w } = await mountOverview('/spaces/general/projects/demo/testruns/run-9/report')
      const { option } = trendOf(w)
      expect(trendSpy.mock.calls.at(-1)?.[1]?.display, tier).toBeUndefined()
      expect(option.legend, tier).toMatchObject({ top: 0 })
      w.unmount()
      document.body.innerHTML = ''
    }
  })

  it('a window narrowed across 640 with the sheet open: the chart RE-MOUNTS without its legend (a legend already drawn cannot outlive the option that dropped it)', async () => {
    const viewport = stubViewport('narrow')
    const { w } = await mountOverview('/spaces/general/projects/demo/testruns/run-9/report')
    const before = trendOf(w)
    expect(before.option.legend).toBeDefined()
    viewport.flip('compact')
    await nextTick()
    await flushPromises()
    const after = trendOf(w)
    expect(after.option.legend).toBeUndefined()
    expect(after.mount).not.toBe(before.mount)
    expect(Number(after.mount)).toBeGreaterThan(Number(before.mount))
    w.unmount()
  })
})
