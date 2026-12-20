/**
 * MetricHistoryPanel + MetricSparkline component tests (add-metric-history
 * slice 2): the fetch/render contract (registry → series → chart prefs),
 * deep links round-tripping through the URL, and the sparkline's pure-SVG
 * honesty (no HTML sink for hostile metric names). MetricPlot (echarts
 * canvas) is stubbed — its option assembly is covered by metricCharts.spec.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import MetricHistoryPanel from '@/components/MetricHistoryPanel.vue'
import MetricSparkline from '@/components/MetricSparkline.vue'
import type { ChartView, RegistryItem, SeriesResult } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

// jsdom lacks matchMedia; MetricPlot → useTheme reads the color-scheme
// media query at MODULE scope (the component is stubbed, but the import
// chain still loads it — the mock must be hoisted above the imports).
vi.mock('@/composables/useTheme', () => ({
  reapplyTheme: vi.fn(),
  useTheme: () => ({
    mode: { value: 'system' as const },
    resolved: { value: 'light' as const },
    set: vi.fn(),
    toggle: vi.fn(),
  }),
}))

const registry: RegistryItem[] = [
  { name: 'boot_ms', type: 'number', units: ['ms'], quarantined: 0, unitConflict: false,
    cases: 1, points: 12, dense: false, scalar: true, earliestAt: 1, latestAt: 2 },
  { name: 'battery_v', type: 'number', units: ['v'], quarantined: 0, unitConflict: false,
    cases: 1, points: 48, dense: true, scalar: false, earliestAt: 1, latestAt: 2 },
]

function seriesResponse(name: string, groups: { group: string; points: unknown[] }[]): { data: SeriesResult } {
  return {
    data: {
      metric: { ...registry[0], name, points: groups.reduce((n, g) => n + g.points.length, 0) },
      series: groups.map((g) => ({ group: g.group, points: g.points as never })),
      runs: null,
      total: groups.reduce((n, g) => n + g.points.length, 0),
    },
  }
}

const chartView: { data: ChartView } = {
  data: {
    name: 'boot_ms',
    type: 'number',
    scalar: true,
    effective: {
      query: {},
      option: {
        tooltip: { trigger: 'axis' },
        xAxis: { type: 'time' },
        yAxis: { type: 'value', name: 'boot_ms' },
        series: [{ type: 'line', name: 'boot_ms', symbol: 'none' }],
      },
    },
    default: { query: {}, option: {} },
  },
}

function point(t: number, v: number, dims?: Record<string, string>) {
  return { capturedAt: t, value: v, unit: 'ms', caseId: 'case-1', testrunId: 'run-1',
    resultId: 'res-1', ...(dims ? { dims } : {}) }
}

function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'root', component: { template: '<div />' } }],
  })
}

async function mountPanel(query: Record<string, string> = {}, props: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = testRouter()
  const url = new URLSearchParams(query)
  await router.push(`/?${url.toString()}`)
  const wrapper = mount(MetricHistoryPanel, {
    props: { project: 'demo', ...props },
    global: {
      plugins: [pinia, router],
      stubs: { MetricPlot: { template: '<div class="plot-stub" />' } },
    },
  })
  await flushPromises()
  return { wrapper, router }
}

beforeEach(() => {
  apiMock.mockReset()
})
afterEach(() => {
  vi.restoreAllMocks()
})

describe('MetricHistoryPanel', () => {
  it('fetches registry + series + chart and renders the plot (default first metric)', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) {
        return seriesResponse('boot_ms', [{ group: '', points: [point(1, 1100), point(2, 1200)] }])
      }
      if (path.includes('/chart')) return chartView
      if (path.includes('/results')) return { data: [] }
      throw new Error('unexpected fetch ' + path)
    })
    const { wrapper } = await mountPanel()
    expect(apiMock).toHaveBeenCalledTimes(3) // registry, series, chart (no case → no history fetch)
    const seriesCall = apiMock.mock.calls.find((c) => String(c[0]).includes('/metrics/series'))!
    expect(String(seriesCall[0])).toContain('name=boot_ms')
    expect(String(seriesCall[0])).toContain('from=') // 30d default window
    expect(wrapper.find('[data-testid="metric-picker"]').exists()).toBe(true)
    expect(wrapper.find('.plot-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('boot_ms')
    expect(wrapper.text()).toContain('2 points')
  })

  it('case-scoped panel sends the case filter and renders the status strip', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) {
        return seriesResponse('boot_ms', [{ group: '', points: [point(1, 1100)] }])
      }
      if (path.includes('/chart')) return chartView
      if (path.includes('/results')) {
        return { data: [
          { id: 'a', caseId: 'case-1', stableKey: 's', status: 'passed', duration: 1, startMs: 1, stopMs: 2, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 10, testrun: { id: 'run-1', lifecycle: 'finished', createdAt: 10 } },
          { id: 'b', caseId: 'case-1', stableKey: 's', status: 'failed', duration: 1, startMs: 1, stopMs: 2, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 2, createdAt: 20, testrun: { id: 'run-2', lifecycle: 'finished', createdAt: 20 } },
        ] }
      }
      throw new Error('unexpected fetch ' + path)
    })
    const { wrapper } = await mountPanel({}, { caseId: 'case-1' })
    const seriesCall = apiMock.mock.calls.find((c) => String(c[0]).includes('/metrics/series'))!
    expect(String(seriesCall[0])).toContain('case=case-1')
    const strip = wrapper.find('[data-testid="metric-status-strip"]')
    expect(strip.exists()).toBe(true)
    expect(strip.findAll('.strip-dot').length).toBe(2)
  })

  it('deep links: name/from/dims/group_by from the URL drive the series query, foreign keys survive the writes', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) {
        return seriesResponse('battery_v', [{ group: 'lab', points: [point(1, 3.9, { device: 'SN-42' })] }])
      }
      if (path.includes('/chart')) return chartView
      throw new Error('unexpected fetch ' + path)
    })
    // metric-s2 F4: the case view mounts this panel under ?tab=metrics —
    // the panel's router.replace writes must carry foreign query keys
    // along (wiping `tab` would bounce the view back to Overview).
    const { router } = await mountPanel(
      { name: 'battery_v', from: '7d', group_by: 'label.env', tab: 'metrics', anchor: 'row-7' },
      { caseId: 'case-1' },
    )
    await flushPromises()
    const seriesCall = apiMock.mock.calls.find((c) => String(c[0]).includes('/metrics/series'))!
    const url = String(seriesCall[0])
    expect(url).toContain('name=battery_v')
    expect(url).toContain('group_by=label.env')
    expect(router.currentRoute.value.query).toEqual({
      name: 'battery_v',
      from: '7d',
      group_by: 'label.env',
      tab: 'metrics', // foreign key survives the panel's URL writes
      anchor: 'row-7', // so does any other non-metric key
    })
  })

  it('dims multi-select options come from the observed series points', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) {
        return seriesResponse('boot_ms', [
          { group: '', points: [point(1, 1, { device: 'A' }), point(2, 2, { device: 'B' })] },
        ])
      }
      if (path.includes('/chart')) return chartView
      throw new Error('unexpected fetch ' + path)
    })
    const { wrapper } = await mountPanel({}, { caseId: 'case-1' })
    const dimsSelect = wrapper
      .findAllComponents({ name: 'Select' })
      .find((c) => c.props('multiple') === true)
    expect(dimsSelect).toBeTruthy()
    const opts = (dimsSelect!.props('options') as { label: string }[]).map((o) => o.label)
    expect(opts.some((l) => l.startsWith('device=A'))).toBe(true)
    expect(opts.some((l) => l.startsWith('device=B'))).toBe(true)
  })

  it('empty registry renders the extraction hint, no plot', async () => {
    apiMock.mockResolvedValue({ data: [] })
    const { wrapper } = await mountPanel()
    expect(wrapper.find('[data-testid="metric-history-panel"]').text()).toContain('No metrics extracted')
    expect(wrapper.find('.plot-stub').exists()).toBe(false)
  })

  it('unsafe stored pref falls back to the default and surfaces a notice', async () => {
    const unsafeChart = JSON.parse(JSON.stringify(chartView)) as typeof chartView
    unsafeChart.data.effective.option = { series: [{ name: 'function evil()' }] }
    unsafeChart.data.default.option = chartView.data.effective.option
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) {
        return seriesResponse('boot_ms', [{ group: '', points: [point(1, 1100)] }])
      }
      if (path.includes('/chart')) return unsafeChart
      throw new Error('unexpected fetch ' + path)
    })
    const { wrapper } = await mountPanel({}, { caseId: 'case-1' })
    expect(wrapper.find('.pref-note').text()).toContain('default applied')
    expect(wrapper.find('.plot-stub').exists()).toBe(true) // default pref renders
  })
})

describe('MetricSparkline', () => {
  it('renders value + unit + polyline for a history', () => {
    const wrapper = mount(MetricSparkline, {
      props: {
        name: 'boot_ms',
        unit: 'ms',
        points: [
          { t: 1, v: 1000 },
          { t: 2, v: 1100 },
          { t: 3, v: 1234 },
        ],
        highlightAt: [3],
      },
    })
    expect(wrapper.find('polyline').attributes('points')).toBeTruthy()
    expect(wrapper.text()).toContain('1,234')
    expect(wrapper.text()).toContain('ms')
    expect(wrapper.findAll('circle').length).toBe(1) // this run's point
  })

  it('hostile metric name renders as text, never as markup', () => {
    const wrapper = mount(MetricSparkline, {
      props: { name: '<img src=x onerror=alert(1)>', points: [{ t: 1, v: 1 }, { t: 2, v: 2 }] },
    })
    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.find('.spark-name').text()).toContain('<img')
  })

  it('single point: honest first-point note instead of a fake trend', () => {
    const wrapper = mount(MetricSparkline, {
      props: { name: 'boot_ms', points: [{ t: 1, v: 1 }] },
    })
    expect(wrapper.find('polyline').exists()).toBe(false)
    expect(wrapper.text()).toContain('first point')
  })
})

describe('fix-codeql-spa-sweep M3 — MetricHistoryPanel deep-link sync omits prototype-chain keys', () => {
  it('syncing metric controls preserves legitimate foreign query keys and drops constructor/prototype', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) {
        return seriesResponse('boot_ms', [{ group: '', points: [point(1, 1000)] }])
      }
      if (path.includes('/chart')) return chartView
      throw new Error('unexpected fetch ' + path)
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = testRouter()
    await router.push('/?tab=metrics&constructor=x&prototype=y')
    const wrapper = mount(MetricHistoryPanel, {
      props: { project: 'demo', caseId: 'case-1' },
      global: {
        plugins: [pinia, router],
        stubs: { MetricPlot: { template: '<div class="plot-stub" />' } },
      },
    })
    await flushPromises()
    // registry auto-selects boot_ms, firing the deep-link sync watcher
    const q = router.currentRoute.value.query
    expect(q.tab).toBe('metrics')
    expect(q.name).toBe('boot_ms')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(router.currentRoute.value.fullPath).not.toContain('function+')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    wrapper.unmount()
  })
})

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2) ──
// The registry read's failure reads by KIND through the landed table under the
// host's what (the thrown value kept, the copy derived — `useErrorCopy`; the
// panel wore the server's message with no hint at all): a 500 with the shared
// sentence reads "Metrics unavailable: server error (500)", shows the id whole,
// the quote hint, never the API key hint; a network failure and a 401 keep the
// reachability hint; a 404 keeps the server's message and guidance. Mutants: M1
// (the kind test inverted) and M2 (the hint restored on 5xx) red the 500 leg;
// M3 (a host flattening its message) reds the id line.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
/** a thrown value the kind table reads: the status duck-typed on an Error */
const ecThrown = (status: number, message: string, guidance?: string) =>
  Object.assign(new Error(message), { status, code: 'x', ...(guidance ? { guidance } : {}) })

describe('MetricHistoryPanel: the error copy by kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  const KINDS: [string, unknown, { title: string; hint: string; id?: string }][] = [
    ['a 500 with the shared sentence', ecThrown(500, EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
    ['a network failure', ecThrown(0, 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 401', ecThrown(401, 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
    ['a 404', ecThrown(404, 'no such project "demo"', 'create it first'), { title: 'no such project "demo"', hint: 'create it first' }],
  ]
  for (const [kind, err, want] of KINDS) {
    it(`the registry read under ${kind} reads the table's copy under its what`, async () => {
      apiMock.mockImplementation(() => Promise.reject(err))
      const { wrapper } = await mountPanel()
      const alert = wrapper.find('.state[role="alert"]')
      expect(alert.exists(), 'the error state renders').toBe(true)
      expect(alert.find('.state-title').text()).toBe(`Metrics unavailable: ${want.title}`)
      expect(alert.find('.state-hint').text()).toBe(want.hint)
      const id = alert.find('code.state-id')
      if (want.id) {
        expect(id.text()).toBe(want.id)
        expect(id.attributes('title')).toBe(want.id)
        expect(alert.find('.state-ref').text().replace(/\s+/g, ' ').trim()).toBe(`Correlation id ${want.id}`)
      } else {
        expect(id.exists()).toBe(false)
      }
      if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
      expect(alert.text()).not.toContain('internal error;')
      expect(alert.find('button.retry').exists()).toBe(true)
      wrapper.unmount()
    })
  }
})
