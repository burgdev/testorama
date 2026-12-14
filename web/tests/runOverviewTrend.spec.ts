/**
 * The overview's trend bars are run links (overhaul-test-detail, the
 * owner verbatim: "In the test overview the trend bars should be
 * clickable as well (same as dashboard)").
 *
 * The dashboard's law (owner round 3, item 9 — dashboardCharts'
 * verdictTrendOption + WidgetRenderer): every x position is one run,
 * the click navigates to that run's report through the NAMED route
 * (never a raw URL), the session flags (?nav=0/?show=hidden — the
 * backContract query-keep law) ride along, and a visually-hidden
 * anchor strip carries the same links for keyboard/screen readers
 * (canvas charts are opaque to both).
 *
 * The triage chips (the retired Summary panel's flaky/untriaged/known
 * figures) ride the totals card — one counters story, one home.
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

vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    emits: { click: null },
    setup(_, { emit }) {
      return () =>
        h('div', { class: 'chart-stub', 'data-testid': 'trend-chart', onClick: () => emit('click', { dataIndex: 0 }) })
    },
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' } } }
})
vi.mock('@/lib/dashboardCharts', async () => {
  const actual = await vi.importActual('@/lib/dashboardCharts')
  return { ...actual, verdictTrendOption: () => ({ series: [] }) }
})

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { TestRunDetail, TrendPoint } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const RunOverviewView = (await import('@/components/report/RunOverviewView.vue')).default

const run: TestRunDetail = {
  id: 'run-1', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
  createdAt: 3, startedAt: 3, endedAt: 4, resultSeq: 0,
  counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 2, newFails: 1, knownFails: 1 },
  properties: {},
}

const points: TrendPoint[] = [
  { testrunId: 'run-0', title: 'Run zero', createdAt: 1, counts: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 } },
  { testrunId: 'run-1', title: 'Run one', createdAt: 3, counts: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0 } },
]

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', type: 'verdict-trend', data: points }] } }
    if (u.includes('/testruns/run-1')) return { data: run }
    return { data: {} }
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountOverview(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(RunOverviewView, { props: { project: 'demo', testrunId: 'run-1', embedded: true }, global: { plugins: [router] } })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

/** the echarts click as the REAL component delivers it: a component
 *  EMIT with the clicked point's dataIndex (vue-echarts never surfaces
 *  the canvas event as a DOM click on the host) */
async function clickBar(w: ReturnType<typeof mount> extends never ? never : Awaited<ReturnType<typeof mountOverview>>['w'], dataIndex = 0) {
  const { VChart } = await import('@/lib/echartsCore')
  // the totals card's DONUT renders first — the TREND chart is the one
  // wearing the trend-chart class
  const chart = w.findAllComponents(VChart).find((c) => c.classes().includes('trend-chart'))
  expect(chart).toBeTruthy() // the trend option rendered (points served)
  chart!.vm.$emit('click', { dataIndex })
}

describe("the overview's trend bars are run links (same as dashboard)", () => {
  it('a bar click navigates to that run’s report through the named route', async () => {
    const { w, router } = await mountOverview('/spaces/general/projects/demo/testruns/run-1/report')
    await clickBar(w) // the stub's emit carries dataIndex 0 → run-0
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.params.testrunId).toBe('run-0')
    w.unmount()
  })

  it('the click keeps the session flags (?nav=0 bare embed, ?show=hidden maintainer)', async () => {
    const { w, router } = await mountOverview('/spaces/general/projects/demo/testruns/run-1/report?nav=0&show=hidden')
    await clickBar(w)
    await flushPromises()
    expect(router.currentRoute.value.params.testrunId).toBe('run-0')
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })

  it('the a11y anchor strip carries the same run links (canvas is opaque to keyboard/AT)', async () => {
    const { w } = await mountOverview('/spaces/general/projects/demo/testruns/run-1/report')
    const links = w.findAll('[data-testid="trend-runlinks"] a')
    expect(links.length).toBe(2)
    for (const a of links) expect(a.attributes('href')).toContain('/report')
    // clipped until focus (the WidgetRenderer pattern): tabbable, never display-hidden
    expect(w.find('[data-testid="trend-runlinks"]').attributes('class')).toContain('trend-runlinks')
    w.unmount()
  })

  it('the triage chips ride the totals card (the retired Summary panel’s figures, one home)', async () => {
    const { w } = await mountOverview('/spaces/general/projects/demo/testruns/run-1/report')
    const chips = w.find('.ov-chips')
    expect(chips.exists()).toBe(true)
    expect(chips.text()).toContain('flaky')
    expect(chips.text()).toContain('untriaged')
    expect(chips.text()).toContain('known')
    w.unmount()
  })
})
