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
const { absTime } = await import('@/lib/format')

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

async function mountOverview(path: string, host: TestRunDetail | null = run) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(RunOverviewView, { props: { project: 'demo', testrunId: 'run-1', testrun: host, embedded: true }, global: { plugins: [router] } })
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

// ── openspec fix-false-facts R2 and R3: the host's read, one time ──────────

const REPORT = '/spaces/general/projects/demo/testruns/run-1/report'
/** the run started long before it was uploaded */
const STARTED = Date.UTC(2026, 9, 21, 12, 0)
const UPLOADED = Date.UTC(2026, 11, 3, 12, 0)
const late: TestRunDetail = { ...run, title: 'Uploaded late', startedAt: STARTED, createdAt: UPLOADED, endedAt: STARTED + 1000 }
const reads = () => apiMock.mock.calls.map(([u]) => String(u))
const flush = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

describe('the overview states the host’s run (fix-false-facts)', () => {
  it('takes the run from its host: its own reads are the trend and the card’s failed tests', async () => {
    const { w } = await mountOverview(REPORT, late)
    expect(w.find('.ov-head h2').text()).toBe('Overview')
    expect(w.find('.ov-meta').text()).toContain(absTime(STARTED))
    // never the run again; the card's list is named and read once
    expect(reads().filter((u) => u.includes('/testruns/run-1'))).toEqual(['/api/v1/projects/demo/testruns/run-1/results'])
    expect(reads().filter((u) => u.includes('/dashboards/data'))).toHaveLength(1)
    w.unmount()
  })

  it('"started" and the run’s start; the upload time only in the title', async () => {
    const { w } = await mountOverview(REPORT, late)
    const meta = w.find('.ov-meta')
    expect(meta.text()).toBe(`started ${absTime(STARTED)} · 1.0s`)
    expect(meta.attributes('title')).toBe(`created ${absTime(UPLOADED)}`)
    w.unmount()
  })

  it('a run without a start reads "created", with no dangling separator', async () => {
    const { w } = await mountOverview(REPORT, { ...run, startedAt: 0, endedAt: 0, createdAt: UPLOADED })
    const meta = w.find('.ov-meta')
    expect(meta.text()).toBe(`created ${absTime(UPLOADED)}`)
    expect(meta.attributes('title')).toBeUndefined()
    w.unmount()
  })

  it('a switch: the placeholder until the host’s run carries the new id, then its facts; the trend read again', async () => {
    const { w } = await mountOverview(REPORT)
    expect(w.find('.ov-meta').exists()).toBe(true)
    // the address moves first; the host still holds the old run
    await w.setProps({ testrunId: 'run-2' })
    await flush()
    expect(w.find('.tor-skeleton').attributes('data-shape')).toBe('detail')
    expect(w.find('.ov-meta').exists()).toBe(false)
    await w.setProps({ testrun: { ...run, id: 'run-2', startedAt: STARTED, createdAt: UPLOADED, endedAt: STARTED + 2000 } })
    await flush()
    expect(w.find('.ov-meta').text()).toBe(`started ${absTime(STARTED)} · 2.0s`)
    expect(reads().filter((u) => u.includes('/dashboards/data'))).toHaveLength(2)
    w.unmount()
  })

  it('the trend held: the overview stands and its card alone waits (openspec fix-loading-states, R6)', async () => {
    const answer = apiMock.getMockImplementation()!
    let release!: () => void
    const gate = new Promise<void>((r) => (release = r))
    apiMock.mockImplementation(async (url, opts) => {
      if (String(url).includes('/dashboards/data')) await gate
      return answer(url, opts)
    })
    const { w } = await mountOverview(REPORT)
    expect(w.find('.ov-meta').exists(), 'the times').toBe(true)
    expect(w.find('.ov-summary').exists(), 'the totals').toBe(true)
    const card = w.find('.ov-trend')
    expect(card.find('h3').text()).toBe('Trend')
    expect(card.find('.trend-wait').attributes('aria-busy')).toBe('true')
    expect(card.find('.trend-wait-block').classes()).toContain('tor-shimmer')
    expect(card.find('.trend-wait-block').attributes('aria-hidden')).toBe('true')
    expect(card.text()).toContain('Loading…')
    expect(card.text()).not.toContain('No trend data')
    release()
    await flush()
    expect(w.find('.ov-trend .trend-wait').exists()).toBe(false)
    expect(w.find('[data-testid="trend-runlinks"]').exists()).toBe(true)
    w.unmount()
  })

  it('a switch with the trend held: no trend of the former run stands', async () => {
    const { w } = await mountOverview(REPORT)
    expect(w.find('[data-testid="trend-runlinks"]').exists()).toBe(true)
    apiMock.mockImplementation(() => new Promise(() => {}))
    await w.setProps({ testrunId: 'run-2', testrun: { ...run, id: 'run-2' } })
    await flush()
    expect(w.find('[data-testid="trend-runlinks"]').exists()).toBe(false)
    expect(w.find('.ov-trend .chart-stub').exists()).toBe(false)
    expect(w.find('.ov-trend .trend-wait').exists()).toBe(true)
    w.unmount()
  })

  it('a live run moves: the host’s new read is what stands', async () => {
    const { w } = await mountOverview(REPORT, late)
    expect(w.find('.ov-summary').text()).not.toContain('41')
    await w.setProps({ testrun: { ...late, endedAt: STARTED + 3000, counters: { ...late.counters, passed: 41, total: 41 } } })
    expect(w.find('.ov-summary').text()).toContain('41')
    expect(w.find('.ov-meta').text()).toContain('3.0s')
    w.unmount()
  })

  it('a failed read of the failed tests stays in its card: totals and trend stand (openspec improve-run-view)', async () => {
    const answer = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) => {
      if (String(url).endsWith('/results')) throw Object.assign(new Error('the store is busy'), { status: 503 })
      return answer(url, opts)
    })
    const { w } = await mountOverview(REPORT)
    expect(w.find('[data-testid="run-attention-retry"]').exists()).toBe(true)
    expect(w.find('.ov-summary').exists()).toBe(true)
    expect(w.find('[data-testid="trend-runlinks"]').exists()).toBe(true)
    w.unmount()
  })

  it('a failed trend read leaves the run’s facts and says so in the trend card', async () => {
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('trend down'), { guidance: 'reload the page' })
    })
    const { w } = await mountOverview(REPORT)
    expect(w.find('.ov-meta').exists()).toBe(true)
    // what failed, then the server's words and what to do next
    expect(w.find('.ov-trend [role="alert"]').text()).toBe('The trend could not be loaded: trend down. Reload the page.')
    expect(w.find('.ov-trend').text()).not.toContain('No trend data')
    w.unmount()
  })
})
