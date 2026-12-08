/**
 * The dashboard charts' RUN LINKS (add-defect-view-refactoring owner
 * round 3, item 9, verbatim: 'In the dashboard and everywhere else
 * where we have trends I want them linked to the actual test run ..').
 *
 * What this spec pins:
 *   1. widgetRunLinks — the pure chart-to-run map: per-run trend
 *      charts carry one link per point (x-axis order, title > short-id
 *      label), the verdict pie is one link for its one run, aggregates
 *      (counts-bar, metric-line, kpi) link nothing, malformed payloads
 *      degrade to no links
 *   2. the cursor law — linked series render pointer, aggregate series
 *      default (no false affordance on charts that navigate nowhere)
 *   3. WidgetRenderer — the mounted click path: echarts click with
 *      dataIndex pushes the testrun-report route for that run, the
 *      visually-hidden anchor list carries real safeHref hrefs (the
 *      keyboard/screen-reader path), and links stay off without a
 *      project (the builder preview), on aggregate charts, and when the
 *      parent disabled them (TV mode)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div that can EMIT
// echarts events (the click handler is the thing under test)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    chartVar: (_n: string, f: string) => f,
    // MOTION/chartAnim (add-design-system S1b): the §6.1 token-table
    // literals the builders spread — jsdom never renders pixels; the
    // visual suite pins them. chartAnim is the option-level mapping
    // (S1b fix round, review finding 4) every mount and builder shares.
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {} }),
  useRouter: () => ({ push: pushMock, replace: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const WidgetRenderer = (await import('@/components/dashboards/WidgetRenderer.vue')).default
const { VChart: VChartStub } = await import('@/lib/echartsCore')
const {
  countsBarOption,
  groupedPieOption,
  groupedQualityOption,
  groupedTrendOption,
  metricLineOption,
  qualityStackOption,
  verdictPieOption,
  verdictTrendOption,
  widgetRunLinks,
  widgetTable,
} = await import('@/lib/dashboardCharts')
import type { Widget, WidgetDataResult } from '@/api/types'

const ULID = (n: number) => `run_01M6VZA2NM02VB4BP69STV7QT${String(n).padStart(2, '0')}`

const trendPoints = [
  { testrunId: ULID(1), title: 'Nightly #25', createdAt: 1, counts: { passed: 8, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 10, flaky: 0 } },
  { testrunId: ULID(2), createdAt: 2, counts: { passed: 9, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 10, flaky: 0 } },
]

const qualityPoints = trendPoints.map((p) => ({ testrunId: p.testrunId, title: p.title, createdAt: p.createdAt, knownFails: 1, newFails: 2, flaky: 3 }))

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})
afterEach(() => {
  document.body.innerHTML = ''
})

// ── widgetRunLinks: the pure chart-to-run map ─────────────────────────────

describe('widgetRunLinks — which runs a chart plots, in x-axis order', () => {
  it('verdict-trend carries one link per point (dataIndex = run index)', () => {
    expect(widgetRunLinks('verdict-trend', trendPoints)).toEqual([
      { testrunId: ULID(1), label: 'Nightly #25' },
      { testrunId: ULID(2), label: 'RUN-TV7QT02' }, // no title → the short-id form
    ])
  })

  it('quality-stack carries one link per point too', () => {
    const links = widgetRunLinks('quality-stack', qualityPoints)
    expect(links.map((l) => l.testrunId)).toEqual([ULID(1), ULID(2)])
    expect(links[0].label).toBe('Nightly #25')
  })

  it('a point without a title falls back to the short-id form (title rides the anchor)', () => {
    expect(widgetRunLinks('verdict-trend', trendPoints)[1].label).toBe('RUN-TV7QT02')
  })

  it('verdict-pie is ONE run\'s mix — a single link for the whole chart', () => {
    const run = { testrunId: ULID(9), title: 'Latest nightly', createdAt: 3, counts: { passed: 1 } }
    expect(widgetRunLinks('verdict-pie', run)).toEqual([{ testrunId: ULID(9), label: 'Latest nightly' }])
  })

  it('aggregate and metric charts plot no run — no links, no pointer', () => {
    expect(widgetRunLinks('counts-bar', { buckets: [{ key: 'linux', testRuns: 5, results: 50 }] })).toEqual([])
    expect(widgetRunLinks('metric-line', { series: [{ group: 'duration', points: [{ capturedAt: 1, value: 2 }] }] })).toEqual([])
    expect(widgetRunLinks('kpi', { kpi: 'pass_rate', value: 0.9, unit: 'ratio', testrunId: ULID(1), createdAt: 1 })).toEqual([])
  })

  it('malformed payloads degrade to no links (an honest chart, never a dead click)', () => {
    expect(widgetRunLinks('verdict-trend', null)).toEqual([])
    expect(widgetRunLinks('verdict-trend', {})).toEqual([])
    expect(widgetRunLinks('verdict-trend', [{ counts: {} }, { testrunId: ULID(3), createdAt: 1 }])).toEqual([{ testrunId: ULID(3), label: 'RUN-TV7QT03' }])
    expect(widgetRunLinks('verdict-pie', { counts: {} })).toEqual([])
  })
})

// ── the cursor law: linked series pointer, aggregates default ─────────────

describe('the cursor affordance — pointer only where a click navigates', () => {
  it('verdict-trend series render the pointer cursor', () => {
    for (const s of verdictTrendOption(trendPoints as never).series as { cursor?: string }[])
      expect(s.cursor).toBe('pointer')
  })

  it('quality-stack series render the pointer cursor', () => {
    for (const s of qualityStackOption(qualityPoints as never).series as { cursor?: string }[])
      expect(s.cursor).toBe('pointer')
  })

  it('verdict-pie renders the pointer cursor (the whole chart opens its run)', () => {
    const opt = verdictPieOption({ testrunId: ULID(9), createdAt: 3, counts: { passed: 1, failed: 1 } } as never)
    expect((opt.series[0] as { cursor?: string }).cursor).toBe('pointer')
  })

  it('counts-bar buckets are aggregates — default cursor, never a false affordance', () => {
    const opt = countsBarOption({ source: 'testRuns', buckets: [{ key: 'linux', testRuns: 5 }] } as never)
    expect((opt.series[0] as { cursor?: string }).cursor).toBe('default')
  })

  it('metric-line points are captures, not runs — default cursor', () => {
    const opt = metricLineOption({ series: [{ group: 'duration', points: [{ capturedAt: 1, value: 2 }] }] })
    expect((opt.series[0] as { cursor?: string }).cursor).toBe('default')
  })
})

// ── WidgetRenderer: the mounted click + fallback-list path ────────────────

describe('WidgetRenderer — clicking a plotted point opens its run report', () => {
  const widget = (type: Widget['type']): Widget =>
    ({ id: 'w1', type, title: 'Trend', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs' } }) as Widget
  const result = (type: Widget['type'], data: unknown): WidgetDataResult => ({ ref: 'w1', type, data }) as WidgetDataResult

  function mountWidget(w: Widget, r: WidgetDataResult, opts: { project?: string; runLinks?: boolean } = {}) {
    return mount(WidgetRenderer, {
      props: { widget: w, result: r, project: opts.project, runLinks: opts.runLinks },
      global: { stubs: { teleport: true } },
    })
  }

  it('echarts click at dataIndex pushes the testrun-report route for THAT run', async () => {
    const w = mountWidget(widget('verdict-trend'), result('verdict-trend', trendPoints), { project: 'demo' })
    await w.findComponent(VChartStub).vm.$emit('click', { dataIndex: 1 })
    expect(pushMock).toHaveBeenCalledWith({
      name: 'testrun-report',
      params: { spaceId: 'general', project: 'demo', testrunId: ULID(2) },
    })
    w.unmount()
  })

  it('the pie (one run\'s mix) opens its run from ANY segment', async () => {
    const data = { testrunId: ULID(9), createdAt: 3, counts: { passed: 1, failed: 1 } }
    const w = mountWidget(widget('verdict-pie'), result('verdict-pie', data), { project: 'demo' })
    // dataIndex 2 = the third STATUS segment, not a run index
    await w.findComponent(VChartStub).vm.$emit('click', { dataIndex: 2 })
    expect(pushMock).toHaveBeenCalledWith({
      name: 'testrun-report',
      params: { spaceId: 'general', project: 'demo', testrunId: ULID(9) },
    })
    w.unmount()
  })

  it('an out-of-bounds or missing dataIndex never navigates', async () => {
    const w = mountWidget(widget('verdict-trend'), result('verdict-trend', trendPoints), { project: 'demo' })
    await w.findComponent(VChartStub).vm.$emit('click', { dataIndex: 99 })
    await w.findComponent(VChartStub).vm.$emit('click', {})
    expect(pushMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('the keyboard/screen-reader fallback list carries real anchors (safeHref paths, one per run)', () => {
    const w = mountWidget(widget('verdict-trend'), result('verdict-trend', trendPoints), { project: 'demo' })
    const list = w.find('[data-testid="widget-runlinks-w1"]')
    expect(list.exists()).toBe(true)
    const anchors = list.findAll('a')
    expect(anchors.map((a) => a.attributes('href'))).toEqual([
      `/spaces/general/projects/demo/testruns/${ULID(1)}/report`,
      `/spaces/general/projects/demo/testruns/${ULID(2)}/report`,
    ])
    // the full id rides the title (the run-identity law); the label is the readable form
    expect(anchors[0].attributes('title')).toBe(ULID(1))
    expect(anchors[0].text()).toBe('Nightly #25')
    w.unmount()
  })

  it('an anchor click navigates in-SPA (preventDefault + router push)', async () => {
    const w = mountWidget(widget('verdict-trend'), result('verdict-trend', trendPoints), { project: 'demo' })
    await w.find('[data-testid="widget-runlinks-w1"]').findAll('a')[1].trigger('click')
    expect(pushMock).toHaveBeenCalledWith({
      name: 'testrun-report',
      params: { spaceId: 'general', project: 'demo', testrunId: ULID(2) },
    })
    w.unmount()
  })

  it('links stay OFF without a project (the builder preview cells)', () => {
    const w = mountWidget(widget('verdict-trend'), result('verdict-trend', trendPoints))
    expect(w.find('[data-testid="widget-runlinks-w1"]').exists()).toBe(false)
    w.unmount()
  })

  it('links stay OFF when the parent disabled them (TV mode: no stray navigation)', async () => {
    const w = mountWidget(widget('verdict-trend'), result('verdict-trend', trendPoints), { project: 'demo', runLinks: false })
    expect(w.find('[data-testid="widget-runlinks-w1"]').exists()).toBe(false)
    await w.findComponent(VChartStub).vm.$emit('click', { dataIndex: 0 })
    expect(pushMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('aggregate charts render no fallback list and never navigate', async () => {
    const data = { source: 'testRuns', buckets: [{ key: 'linux', testRuns: 5 }, { key: 'mac', testRuns: 2 }] }
    const w = mountWidget(widget('counts-bar'), result('counts-bar', data), { project: 'demo' })
    expect(w.find('[data-testid="widget-runlinks-w1"]').exists()).toBe(false)
    await w.findComponent(VChartStub).vm.$emit('click', { dataIndex: 0 })
    expect(pushMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('a widget in error state renders no links', () => {
    const r = { ref: 'w1', type: 'verdict-trend', error: { code: 'x', message: 'bad query' } } as unknown as WidgetDataResult
    const w = mountWidget(widget('verdict-trend'), r, { project: 'demo' })
    expect(w.find('[data-testid="widget-runlinks-w1"]').exists()).toBe(false)
    w.unmount()
  })
})

// ── add-no-value-groups: the no value bucket prints "no value", muted ─────

describe('the no value bucket (the reserved key is the empty string)', () => {
  const MUTED = '#596463' // the muted neutral (the mock's chartVar answers the fallback)
  const SECONDARY = '#46514f'
  const flat = { source: 'testRuns', groupBy: 'PLATFORM', buckets: [{ key: 'linux', testRuns: 5 }, { key: '', testRuns: 3 }] } as never
  type Axis = { data: string[]; axisLabel: { color?: (v: unknown, i: number) => string; formatter?: (v: unknown, i: number) => string } }

  it('the axis names the bucket "no value" and the label is muted, the valued label is not', () => {
    const opt = countsBarOption(flat) as unknown as { xAxis: Axis }
    expect(opt.xAxis.data).toEqual(['linux', 'no value'])
    expect(opt.xAxis.axisLabel.color?.('no value', 1)).toBe(MUTED)
    expect(opt.xAxis.axisLabel.color?.('linux', 0)).toBe(SECONDARY)
  })

  it('the mark takes the muted neutral, the valued bar keeps the scheme colour', () => {
    const opt = countsBarOption(flat)
    const data = (opt.series[0] as { data: { itemStyle: { color?: string } }[] }).data
    expect(data[1]!.itemStyle.color).toBe(MUTED)
    expect(data[0]!.itemStyle.color).not.toBe(MUTED)
  })

  it('a window without a valueless run renders unchanged: no muted colour, no per-point colours', () => {
    const opt = countsBarOption({ source: 'testRuns', buckets: [{ key: 'linux', testRuns: 5 }] } as never) as unknown as { xAxis: Axis; series: { data: { itemStyle: { color?: string } }[] }[] }
    expect(opt.xAxis.axisLabel.color).toBeUndefined()
    expect(opt.series[0]!.data[0]!.itemStyle.color).toBeUndefined()
  })

  it('under levels the no value band is the last band, labelled and muted; a leaf reads "no value"', () => {
    const buckets = [
      { key: 'linux · x', parts: ['linux', 'x'], testRuns: 4, counts: { passed: 4, total: 4 } },
      { key: 'linux · ', parts: ['linux', ''], testRuns: 2, counts: { passed: 2, total: 2 } },
      { key: ' · ', parts: ['', ''], testRuns: 1, counts: { passed: 1, total: 1 } },
    ]
    const opt = groupedTrendOption({ source: 'testRuns', groupBy: 'PLATFORM,env.os', buckets } as never) as unknown as { xAxis: Axis[] }
    const [leaf, band] = opt.xAxis as [Axis, Axis]
    expect(leaf.data).toEqual(['x', 'no value', 'no value'])
    expect(leaf.axisLabel.color?.('', 1)).toBe(MUTED)
    expect(leaf.axisLabel.color?.('', 0)).toBe(SECONDARY)
    // band centres: linux spans [0,2) → centre 0; the no value band [2,3) → 2
    expect(band.axisLabel.formatter?.('', 0)).toBe('linux')
    expect(band.axisLabel.formatter?.('', 2)).toBe('no value')
    expect(band.axisLabel.color?.('', 2)).toBe(MUTED)
    expect(band.axisLabel.color?.('', 0)).not.toBe(MUTED)
  })

  it('the two-level counts bar\'s no value band column is the muted neutral, the valued band keeps the hues', () => {
    // the stacked form: level 1 the category, level 2 the series (the
    // board's cb2 shape); the mark law is unconditional (the delta's
    // SHALL) — the F1 fix round's pin, its mutant the status green back
    const buckets = [
      { key: 'linux · passed', parts: ['linux', 'passed'], testRuns: 4, counts: { passed: 4, total: 4 } },
      { key: 'linux · failed', parts: ['linux', 'failed'], testRuns: 1, counts: { failed: 1, total: 1 } },
      { key: ' · passed', parts: ['', 'passed'], testRuns: 3, counts: { passed: 3, total: 3 } },
      { key: ' · failed', parts: ['', 'failed'], testRuns: 1, counts: { failed: 1, total: 1 } },
    ]
    const opt = countsBarOption({ source: 'testRuns', groupBy: 'PLATFORM,verdict', buckets } as never) as unknown as { series: { name: string; data: unknown[] }[] }
    expect(opt.series.map((s) => s.name)).toEqual(['passed', 'failed'])
    const cell = (v: unknown): { itemStyle?: { color?: string } } => (typeof v === 'number' ? {} : (v as { itemStyle?: { color?: string } }))
    for (const s of opt.series) {
      expect(cell(s.data[1]).itemStyle?.color, `${s.name} over the no value band`).toBe(MUTED)
      expect(cell(s.data[0]).itemStyle?.color, `${s.name} over the valued band`).not.toBe(MUTED)
    }
  })

  it('a valued group whose value is literally "no value" stays unmuted, in engine order — the raw key decides, never the label', () => {
    // R3's pin (its mutant: the label match back — red). The engine
    // orders the reserved band last; the genuine "no value" value keeps
    // its arrival position FIRST and renders unmuted. The flat path is
    // bucket-keyed: three categories, the clean triple. The stacked
    // model keys its cells by the printed label, so a genuine "no
    // value" and the reserved band share one category there — its
    // detection still reads the raw first-appearance key
    const flatOpt = countsBarOption({ source: 'testRuns', buckets: [{ key: 'no value', testRuns: 5 }, { key: 'linux', testRuns: 4 }, { key: '', testRuns: 6 }] } as never) as unknown as { xAxis: Axis; series: { data: { itemStyle?: { color?: string } }[] }[] }
    expect(flatOpt.xAxis.data, 'engine order kept, never forced last').toEqual(['no value', 'linux', 'no value'])
    expect(flatOpt.xAxis.axisLabel.color?.('no value', 0), 'the genuine value unmuted').not.toBe(MUTED)
    expect(flatOpt.xAxis.axisLabel.color?.('no value', 2), 'the reserved key muted').toBe(MUTED)
    expect(flatOpt.series[0]!.data[0]!.itemStyle?.color, 'the genuine mark keeps its colour').not.toBe(MUTED)
    expect(flatOpt.series[0]!.data[2]!.itemStyle?.color, 'the reserved mark mutes').toBe(MUTED)
    // the R3 site itself: the stacked branch
    const stacked = [
      { key: 'no value · passed', parts: ['no value', 'passed'], testRuns: 2, counts: { passed: 2, total: 2 } },
      { key: 'linux · passed', parts: ['linux', 'passed'], testRuns: 4, counts: { passed: 4, total: 4 } },
      { key: ' · passed', parts: ['', 'passed'], testRuns: 3, counts: { passed: 3, total: 3 } },
    ]
    const opt = countsBarOption({ source: 'testRuns', groupBy: 'PLATFORM,verdict', buckets: stacked } as never) as unknown as { xAxis: Axis; series: { color: string; data: unknown[] }[] }
    expect(opt.xAxis.data, 'engine order kept, never forced last').toEqual(['no value', 'linux'])
    const cell = (v: unknown): { itemStyle?: { color?: string } } => (typeof v === 'number' ? {} : (v as { itemStyle?: { color?: string } }))
    expect(cell(opt.series[0]!.data[0]).itemStyle?.color, 'the genuine mark keeps its colour').not.toBe(MUTED)
    expect(opt.series[0]!.color, 'the series keeps its scheme colour').not.toBe(MUTED)
    // the level-2 series name: the literal "no value" leaf (first
    // arrival) keeps the hue the merged series carries
    const deep = [
      { key: 'linux · no value', parts: ['linux', 'no value'], testRuns: 2, counts: { passed: 2, total: 2 } },
      { key: 'linux · ', parts: ['linux', ''], testRuns: 3, counts: { passed: 3, total: 3 } },
    ]
    const two = countsBarOption({ source: 'testRuns', groupBy: 'PLATFORM,env.os', buckets: deep } as never) as unknown as { series: { name: string; color: string }[] }
    expect(two.series.map((s) => s.name)).toEqual(['no value'])
    expect(two.series[0]!.color, 'the literal leaf keeps its hue').not.toBe(MUTED)
  })

  it('the pie legend and slice read "no value" in the muted neutral', () => {
    const opt = groupedPieOption(flat) as unknown as { legend: { data: { name: string }[] }; series: { data: { name: string; itemStyle: { color: string } }[] }[] }
    expect(opt.legend.data.map((d) => d.name), 'the legend entries keyed by the RAW key').toEqual(['linux', ''])
    expect(opt.series[0]!.data.map((d) => d.name), 'the slices keyed by the RAW key').toEqual(['linux', ''])
    expect(opt.series[0]!.data[1]!.itemStyle.color).toBe(MUTED)
    expect(opt.series[0]!.data[0]!.itemStyle.color).not.toBe(MUTED)
  })

  it('the grouped pie\'s legend is a scroll legend keyed by the raw key, the reserved entry\'s text muted (P2)', () => {
    const opt = groupedPieOption(flat) as unknown as { legend: { type: string; formatter?: (n: string) => string; data: { name: string; textStyle?: { color: string } }[] } }
    expect(opt.legend.type, 'scroll: a plain legend reads the reserved \'\' entry as a line break').toBe('scroll')
    expect(opt.legend.data.map((d) => d.name)).toEqual(['linux', ''])
    expect(opt.legend.data[1]!.textStyle?.color, 'the reserved entry\'s text in the muted token').toBe(MUTED)
    expect(opt.legend.data[0]!.textStyle, 'the valued entry keeps the legend\'s own text colour').toBeUndefined()
    expect(opt.legend.formatter?.(''), 'the reserved entry prints "no value"').toBe('no value')
    expect(opt.legend.formatter?.('linux')).toBe('linux')
  })

  it('a slice whose path carries the reserved key reads its whole tooltip in the muted token (P3)', () => {
    const buckets = [
      { key: 'linux · x', parts: ['linux', 'x'], testRuns: 4 },
      { key: 'linux · ', parts: ['linux', ''], testRuns: 2 },
      { key: ' · ', parts: ['', ''], testRuns: 1 },
    ]
    type Item = { name: string; tooltip?: { textStyle: { color: string } } }
    const opt = groupedPieOption({ source: 'testRuns', groupBy: 'PLATFORM,env.os', buckets } as never) as unknown as { tooltip: { formatter: (p: { name?: string }) => string }; series: { data: Item[] }[] }
    const [outer, inner] = opt.series
    expect(opt.tooltip.formatter({ name: '' }).startsWith('no value'), 'the formatter\'s fallback heads "no value" for the name \'\'').toBe(true)
    const flatOpt = groupedPieOption(flat) as unknown as { series: { data: Item[] }[] }
    expect(flatOpt.series[0]!.data[1]!.tooltip?.textStyle.color, 'the flat reserved slice muted').toBe(MUTED)
    expect(flatOpt.series[0]!.data[0]!.tooltip, 'the valued slice keeps the chart tooltip').toBeUndefined()
    expect(inner!.data[1]!.tooltip?.textStyle.color, 'the reserved band\'s inner slice muted').toBe(MUTED)
    expect(inner!.data[0]!.tooltip, 'the valued band\'s inner slice not muted').toBeUndefined()
    expect(outer!.data[2]!.tooltip?.textStyle.color, 'a leaf OF the reserved band muted').toBe(MUTED)
    expect(outer!.data[1]!.tooltip?.textStyle.color, 'a leaf whose deeper level is reserved muted').toBe(MUTED)
    expect(outer!.data[0]!.tooltip, 'a valued leaf not muted').toBeUndefined()
  })

  it('the identity is the RAW key end to end: a literal "no value" beside the reserved group stays two slices (P4)', () => {
    const mixed = { source: 'testRuns', groupBy: 'PLATFORM', buckets: [{ key: 'alpha', testRuns: 3 }, { key: 'no value', testRuns: 2 }, { key: '', testRuns: 7 }] } as never
    const opt = groupedPieOption(mixed) as unknown as { legend: { data: { name: string; textStyle?: { color: string } }[]; formatter?: (n: string) => string }; series: { data: { name: string; value: number }[] }[] }
    expect(opt.series[0]!.data.map((d) => d.name), 'three distinct slice names, never merged by label').toEqual(['alpha', 'no value', ''])
    expect(opt.series[0]!.data.map((d) => d.value)).toEqual([3, 2, 7])
    expect(opt.legend.data.map((d) => d.name), 'three legend entries').toEqual(['alpha', 'no value', ''])
    expect(opt.legend.formatter?.('no value'), 'the literal prints as-is').toBe('no value')
    expect(opt.legend.formatter?.(''), 'the reserved prints "no value"').toBe('no value')
    expect(opt.legend.data[1]!.textStyle, 'only the reserved entry muted').toBeUndefined()
    expect(opt.legend.data[2]!.textStyle?.color).toBe(MUTED)
  })

  it('the ring sums each band over its own raw grouping: a literal band beside the reserved band, two inner slices (P4)', () => {
    const buckets = [
      { key: 'no value · x', parts: ['no value', 'x'], testRuns: 2 },
      { key: ' · y', parts: ['', 'y'], testRuns: 7 },
    ]
    const opt = groupedPieOption({ source: 'testRuns', groupBy: 'PLATFORM,env.os', buckets } as never) as unknown as { legend: { data: { name: string }[] }; series: { data: { name: string; value: number }[] }[] }
    const [outer, inner] = opt.series
    expect(inner!.data.map((d) => d.name), 'the inner slices keyed by the raw band key, never merged by label').toEqual(['no value', ''])
    expect(inner!.data.map((d) => d.value), 'each band sums its own buckets (2 and 7, not 9 and 9)').toEqual([2, 7])
    expect(outer!.data.map((d) => d.name), 'the leaves named by the raw path').toEqual(['no value · x', ' · y'])
    expect(opt.legend.data.map((d) => d.name)).toEqual(['no value', ''])
  })

  it('a bucket without parts sums into the band its key split gives, the reserved band\'s sum unchanged (P4)', () => {
    const buckets = [
      { key: 'linux · x', parts: ['linux', 'x'], testRuns: 4 },
      { key: '', parts: ['', ''], testRuns: 1 },
      { key: 'win · z', testRuns: 7 },
    ]
    const opt = groupedPieOption({ source: 'testRuns', groupBy: 'PLATFORM,env.os', buckets } as never) as unknown as { series: { data: { name: string; value: number }[] }[] }
    const inner = opt.series[1]!
    expect(inner.data.map((d) => d.name)).toEqual(['linux', '', 'win'])
    expect(inner.data.map((d) => d.value), 'the parts-less bucket lands in win (7), the reserved band\'s sum unchanged').toEqual([4, 1, 7])
  })

  it('the table form prints the key cell "no value" and flags it muted', () => {
    const table = widgetTable('counts-bar', flat)!
    expect(table.rows.map((r) => r.cells[0])).toEqual(['linux', 'no value'])
    expect(table.rows[0]!.mutedCells).toBeUndefined()
    expect(table.rows[1]!.mutedCells).toEqual([0])
  })

  it('the mounted table form flags the no value key cell muted (the class), the valued cell not', () => {
    const w = mount(WidgetRenderer, {
      props: {
        widget: { id: 'w1', type: 'counts-bar', title: 'By platform', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs' }, display: { form: 'table' } } as unknown as Widget,
        result: { ref: 'w1', type: 'counts-bar', data: flat } as unknown as WidgetDataResult,
      },
      global: { stubs: { teleport: true } },
    })
    const cells = w.findAll('.wtable tbody tr').map((r) => r.find('td'))
    expect(cells.map((c) => c.text())).toEqual(['linux', 'no value'])
    expect(cells[0]!.classes()).not.toContain('novalue')
    expect(cells[1]!.classes()).toContain('novalue')
    w.unmount()
  })
})

describe('O3: a pie grouped by VERDICT paints its slices through the scheme’s status law (the re-confirmation’s older bug: failed in the categorical green)', () => {
  const buckets = [
    { key: 'failed', testRuns: 9 },
    { key: 'passed', testRuns: 5 },
    { key: 'unstable', testRuns: 2 },
    { key: 'no-results', testRuns: 1 },
  ]
  const pieColors = (opt: unknown) =>
    (opt as { series: { data: { name: string; itemStyle: { color: string } }[] }[] }).series[0]!.data.map((d) => [d.name, d.itemStyle.color])
  for (const scheme of ['light', 'dark'] as const) {
    it(`${scheme}: the donut's slices read the ${scheme} chart-status entries, failed never the first categorical hue`, async () => {
      const { CHART_STATUS_PALETTE, CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      const expected = [['failed', pal.failed], ['passed', pal.passed], ['unstable', pal.unstable], ['no-results', pal.unknown]]
      for (const opt of [
        countsBarOption({ source: 'testRuns', groupBy: 'verdict', buckets } as never, { form: 'donut', scheme }),
        groupedPieOption({ source: 'testRuns', groupBy: 'verdict', buckets } as never, { form: 'donut', scheme }),
      ]) {
        expect(pieColors(opt)).toEqual(expected)
      }
      expect(pal.failed).not.toBe(CATEGORICAL_PALETTE[scheme][0])
      // a NON-verdict level keeps the categorical ramp (the mutant: the lookup dropped paints it here too)
      const plain = countsBarOption({ source: 'testRuns', groupBy: 'env.os', buckets } as never, { form: 'donut', scheme })
      expect(pieColors(plain)[0]![1]).toBe(CATEGORICAL_PALETTE[scheme][0])
    })
  }
})

describe('O3-B: the counts bar and the horizontal bars grouped by VERDICT paint each bar through the scheme\u2019s status law (the opus UI review: every verdict green, failed included, on the shipped Quality template)', () => {
  const buckets = [
    { key: 'failed', testRuns: 9 },
    { key: 'passed', testRuns: 5 },
    { key: 'unstable', testRuns: 2 },
    { key: 'no-results', testRuns: 1 },
  ]
  type BarSeries = { data: ({ value: number; itemStyle?: { color: string } } | number)[]; itemStyle?: { color: unknown } }
  const barFills = (opt: unknown): string[] => {
    const s = (opt as { series: BarSeries[] }).series[0]!
    return s.data.map((d) => (typeof d === 'object' && d.itemStyle?.color ? d.itemStyle.color : (s.itemStyle?.color as string)))
  }
  for (const scheme of ['light', 'dark'] as const) {
    it(`${scheme}: bars and horizontal bars fill each verdict from the ${scheme} chart-status entries, failed never the first categorical hue; a non-verdict level keeps the ramp`, async () => {
      const { CHART_STATUS_PALETTE, CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      const expected = [pal.failed, pal.passed, pal.unstable, pal.unknown]
      const data = { source: 'testRuns', groupBy: 'verdict', buckets } as never
      expect(barFills(countsBarOption(data, { scheme }))).toEqual(expected)
      expect(barFills(countsBarOption(data, { scheme, form: 'horizontal-bars' }))).toEqual(expected)
      expect(barFills(groupedPieOption(data, { scheme, form: 'horizontal-bars' }))).toEqual(expected)
      expect(pal.failed).not.toBe(CATEGORICAL_PALETTE[scheme][0])
      const plain = { source: 'testRuns', groupBy: 'env.os', buckets } as never
      for (const opt of [countsBarOption(plain, { scheme }), groupedPieOption(plain, { scheme, form: 'horizontal-bars' })]) {
        expect(new Set(barFills(opt))).toEqual(new Set([CATEGORICAL_PALETTE[scheme][0]]))
      }
    })
  }
  // the BANDED half (the review's fix text names both paths; the flat pin
  // above leaves it unpinned: the series' levelHue dropped stays green).
  // Level 1 a dimension, level 2 the verdict: the stacked counts bar's
  // SERIES are verdicts, the pie's horizontal bars' LEAVES are
  const parts = [
    { key: 'linux · failed', parts: ['linux', 'failed'], testRuns: 6 },
    { key: 'linux · passed', parts: ['linux', 'passed'], testRuns: 4 },
    { key: 'linux · no-results', parts: ['linux', 'no-results'], testRuns: 1 },
    { key: 'windows · failed', parts: ['windows', 'failed'], testRuns: 3 },
    { key: 'windows · passed', parts: ['windows', 'passed'], testRuns: 7 },
  ]
  type StackedSeries = { name: string; itemStyle?: { color?: unknown } }
  const seriesHues = (opt: unknown): [string, string][] => (opt as { series: StackedSeries[] }).series.map((s) => [s.name, s.itemStyle?.color as string])
  for (const scheme of ['light', 'dark'] as const) {
    it(`${scheme}: the BANDED counts bar (a dimension, then verdict) paints each level-2 series and each leaf of the pie's horizontal bars through the ${scheme} chart-status entries; a level 2 that is not the verdict level keeps the ramp, whatever its values read`, async () => {
      const { CHART_STATUS_PALETTE, CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      const byVerdict: [string, string][] = [['failed', pal.failed], ['passed', pal.passed], ['no-results', pal.unknown]]
      const banded = { source: 'testRuns', groupBy: 'env.os,verdict', buckets: parts } as never
      expect(seriesHues(countsBarOption(banded, { scheme }))).toEqual(byVerdict)
      expect(seriesHues(countsBarOption(banded, { scheme, form: 'horizontal-bars' }))).toEqual(byVerdict)
      expect(barFills(groupedPieOption(banded, { scheme, form: 'horizontal-bars' }))).toEqual([pal.failed, pal.passed, pal.unknown, pal.failed, pal.passed])
      // the level KEY decides, never the value: the same words under another level are categorical data
      const ramp = CATEGORICAL_PALETTE[scheme]
      const other = { source: 'testRuns', groupBy: 'env.os,platform', buckets: parts.map((b) => ({ ...b, parts: [b.parts[0]!, b.parts[1] === 'no-results' ? 'other' : b.parts[1]!] })) } as never
      expect(seriesHues(countsBarOption(other, { scheme }))).toEqual([['failed', ramp[0]], ['passed', ramp[1]], ['other', ramp[2]]])
      expect(new Set(barFills(groupedPieOption(other, { scheme, form: 'horizontal-bars' })))).toEqual(new Set([ramp[0]]))
    })
  }
})

describe('Fix round 5 (the spot check\u2019s F-SPOT-1 and F-SPOT-2): a mark routes through the status law by the value AT the verdict level, wherever that level sits among its own \u2014 never by the levels\u2019 joined label (three levels painted every series the fallback grey)', () => {
  // one table of test runs read under three groupings of three levels: the
  // verdict FIRST, in the MIDDLE and LAST
  const ROWS = [
    { v: 'failed', l: 'new', b: 'b1', n: 6 },
    { v: 'failed', l: 'new', b: 'b2', n: 2 },
    { v: 'passed', l: 'new', b: 'b1', n: 4 },
    { v: 'failed', l: 'live', b: 'b1', n: 3 },
    { v: 'passed', l: 'live', b: 'b2', n: 7 },
    { v: 'no-results', l: 'live', b: 'b1', n: 1 },
  ] as const
  type Row = (typeof ROWS)[number]
  const FIRST = 'verdict,lifecycle,build'
  const MIDDLE = 'lifecycle,verdict,build'
  const LAST = 'lifecycle,build,verdict'
  const pathOf: Record<string, (r: Row) => string[]> = {
    [FIRST]: (r) => [r.v, r.l, r.b],
    [MIDDLE]: (r) => [r.l, r.v, r.b],
    [LAST]: (r) => [r.l, r.b, r.v],
  }
  const bucketsOf = (groupBy: string) =>
    ROWS.map((r) => {
      const parts = pathOf[groupBy]!(r)
      return { key: parts.join(' · '), parts, testRuns: r.n, counts: { failed: r.v === 'failed' ? r.n : 0, passed: r.v === 'passed' ? r.n : 0, total: r.n } }
    })
  const dataOf = (groupBy: string): never => ({ source: 'testRuns', groupBy, buckets: bucketsOf(groupBy) }) as never
  type Marked = { name?: string; itemStyle?: { color?: unknown; opacity?: unknown } }
  type Option = { series: (Marked & { data?: unknown[] })[] }
  /** each series' [name, colour] */
  const seriesHues = (opt: unknown): [string, unknown][] => (opt as Option).series.map((s) => [s.name ?? '', s.itemStyle?.color])
  /** a plotted item that carries a style (a bare number is a point with none) */
  const markOf = (d: unknown): Marked | undefined => (typeof d === 'object' && d ? (d as Marked) : undefined)
  /** the rings: each slice's [name, colour, opacity] */
  const rings = (opt: unknown): [string, unknown, unknown][][] =>
    (opt as Option).series.map((ring) => (ring.data ?? []).map((d) => { const m = markOf(d); return m ? [m.name ?? '', m.itemStyle?.color, m.itemStyle?.opacity] : ['', undefined, undefined] }))
  /** a single-series plot's per-point fills (the point's own colour, else the series') */
  const leafFills = (opt: unknown): unknown[] => {
    const s = (opt as Option).series[0]!
    return (s.data ?? []).map((d) => { const m = markOf(d); return m ? (m.itemStyle?.color ?? s.itemStyle?.color) : s.itemStyle?.color })
  }
  const STATUS_LEAVES = (pal: { failed: string; passed: string; unknown: string }): [string, number][] => [
    [pal.failed, 1],
    [pal.failed, 1],
    [pal.passed, 1],
    [pal.failed, 1],
    [pal.passed, 1],
    [pal.unknown, 1],
  ]

  for (const scheme of ['light', 'dark'] as const) {
    it(`${scheme}: F-SPOT-1 \u2014 three levels, the verdict first, in the middle and last: every series and every leaf that carries the verdict paints failed the ${scheme} red and no-results the unknown hue, in bars, horizontal bars and the trend; the fallback grey appears nowhere`, async () => {
      const { CHART_STATUS_PALETTE, CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      const ramp = CATEGORICAL_PALETTE[scheme]
      // the counts bar's bars and horizontal bars share countsModel: the
      // series are the DEEPER levels. The verdict among them (the middle,
      // the last): each series by its own value AT that level (the tip's
      // joined-label lookup answered #999 for the middle, the ramp for the last)
      for (const form of ['bars', 'horizontal-bars'] as const) {
        expect(seriesHues(countsBarOption(dataOf(MIDDLE), { scheme, form })), `${MIDDLE} ${form}`).toEqual([
          ['failed · b1', pal.failed],
          ['failed · b2', pal.failed],
          ['passed · b1', pal.passed],
          ['passed · b2', pal.passed],
          ['no-results · b1', pal.unknown],
        ])
        expect(seriesHues(countsBarOption(dataOf(LAST), { scheme, form })), `${LAST} ${form}`).toEqual([
          ['b1 · failed', pal.failed],
          ['b2 · failed', pal.failed],
          ['b1 · passed', pal.passed],
          ['b2 · passed', pal.passed],
          ['b1 · no-results', pal.unknown],
        ])
        // the verdict FIRST: level 1 is the axis and the series are the other
        // levels' \u2014 the ramp (a level that is not the verdict keeps it)
        expect(seriesHues(countsBarOption(dataOf(FIRST), { scheme, form })), `${FIRST} ${form}`).toEqual([
          ['new · b1', ramp[0]],
          ['new · b2', ramp[1]],
          ['live · b1', ramp[2]],
          ['live · b2', ramp[3]],
        ])
      }
      // a reserved value at ANOTHER level is the no value group's at THAT
      // level (fix round 6, the previous lane's R-1): the series mutes in the
      // muted neutral — never statusColor's fallback grey (the tip: "failed · "
      // was no palette entry either); the fix round 6 block pins the law per form
      const reserved = { source: 'testRuns', groupBy: MIDDLE, buckets: [...bucketsOf(MIDDLE), { key: 'live · failed · ', parts: ['live', 'failed', ''], testRuns: 2 }] } as never
      const reservedHues = seriesHues(countsBarOption(reserved, { scheme }))
      expect(reservedHues.find(([name]) => name === 'failed · no value')![1], 'the no value group at the build level: the muted neutral, never #999').toBe('#596463')
      expect(reservedHues.filter(([name]) => name !== 'failed · no value').map(([, hue]) => hue), 'the valued series keep their status entries, no fallback grey').not.toContain('#999999')
      // the grouped pie's horizontal bars: each LEAF by the verdict's own
      // value at whatever depth (the bands regroup under the first case:
      // failed holds rows 0, 1 and 3; passed 2 and 4; no-results 5)
      const leaves = [pal.failed, pal.failed, pal.passed, pal.failed, pal.passed, pal.unknown]
      expect(leafFills(groupedPieOption(dataOf(MIDDLE), { scheme, form: 'horizontal-bars' })), MIDDLE).toEqual(leaves)
      expect(leafFills(groupedPieOption(dataOf(LAST), { scheme, form: 'horizontal-bars' })), LAST).toEqual(leaves)
      expect(leafFills(groupedPieOption(dataOf(FIRST), { scheme, form: 'horizontal-bars' })), FIRST).toEqual([pal.failed, pal.failed, pal.failed, pal.passed, pal.passed, pal.unknown])
      // the grouped trend: its series ARE the statuses, whatever the grouping
      for (const groupBy of [FIRST, MIDDLE, LAST]) {
        expect(Object.fromEntries(seriesHues(groupedTrendOption(dataOf(groupBy), { scheme }))), groupBy).toEqual({ failed: pal.failed, broken: pal.broken, passed: pal.passed, skipped: pal.skipped, unknown: pal.unknown })
      }
    })

    it(`${scheme}: F-SPOT-2 \u2014 the two-ring donut: a verdict level's slices paint its status hue in EVERY ring, solid; a level that is not the verdict keeps the ramp, its leaves in shades`, async () => {
      const { CHART_STATUS_PALETTE, CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      const ramp = CATEGORICAL_PALETTE[scheme]
      // the headline: lifecycle, then verdict \u2014 the outer ring's failed
      // leaves beside the same tile's red bars (the tip: the band's green)
      const two = {
        source: 'testRuns',
        groupBy: 'lifecycle,verdict',
        buckets: [
          { key: 'new · failed', parts: ['new', 'failed'], testRuns: 8 },
          { key: 'new · passed', parts: ['new', 'passed'], testRuns: 4 },
          { key: 'live · failed', parts: ['live', 'failed'], testRuns: 3 },
          { key: 'live · passed', parts: ['live', 'passed'], testRuns: 7 },
          { key: 'live · no-results', parts: ['live', 'no-results'], testRuns: 1 },
        ],
      } as never
      for (const [what, opt] of [
        ['countsBarOption', countsBarOption(two, { scheme, form: 'donut' })],
        ['groupedPieOption', groupedPieOption(two, { scheme })],
      ] as const) {
        const [outer, inner] = rings(opt)
        expect(inner!.map(([name, hue]) => [name, hue]), `${what}: the inner ring is the lifecycle level`).toEqual([
          ['new', ramp[0]],
          ['live', ramp[1]],
        ])
        expect(outer!.map(([, hue, opacity]) => [hue, opacity]), `${what}: the outer leaves by the verdict's own value`).toEqual([
          [pal.failed, 1],
          [pal.passed, 1],
          [pal.failed, 1],
          [pal.passed, 1],
          [pal.unknown, 1],
        ])
      }
      // three levels, the verdict in the middle and last: the outer leaves by
      // its own value; the lifecycle level (level 1) keeps the ramp
      for (const groupBy of [MIDDLE, LAST]) {
        const [outer, inner] = rings(countsBarOption(dataOf(groupBy), { scheme, form: 'donut' }))
        expect(inner!.map(([, hue]) => hue), `${groupBy}: the lifecycle level keeps the ramp`).toEqual([ramp[0], ramp[1]])
        expect(outer!.map(([, hue, opacity]) => [hue, opacity]), `${groupBy}: the outer leaves`).toEqual(STATUS_LEAVES(pal))
      }
      // the grouped pie's donut is the same builder
      expect(rings(groupedPieOption(dataOf(MIDDLE), { scheme }))).toEqual(rings(countsBarOption(dataOf(MIDDLE), { scheme, form: 'donut' })))
      // the verdict FIRST: the inner ring IS the verdict level (its status
      // hues); the outer leaves are its bands' children \u2014 the band's own
      // status hue, solid (a shade of failed reads near broken: L-A)
      const [outer, inner] = rings(countsBarOption(dataOf(FIRST), { scheme, form: 'donut' }))
      expect(inner!.map(([name, hue]) => [name, hue])).toEqual([
        ['failed', pal.failed],
        ['passed', pal.passed],
        ['no-results', pal.unknown],
      ])
      expect(outer!.map(([name, hue, opacity]) => [name, hue, opacity])).toEqual([
        ['failed · new · b1', pal.failed, 1],
        ['failed · new · b2', pal.failed, 1],
        ['failed · live · b1', pal.failed, 1],
        ['passed · new · b1', pal.passed, 1],
        ['passed · live · b2', pal.passed, 1],
        ['no-results · live · b1', pal.unknown, 1],
      ])
    })

    it(`${scheme}: the level KEY decides \u2014 the same words under levels that are not the verdict are categorical data, in a three-level grouping too: the ramp, and the donut's shades`, async () => {
      const { CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const ramp = CATEGORICAL_PALETTE[scheme]
      // lifecycle, build, owner: the third level READS like statuses
      const data = { source: 'testRuns', groupBy: 'lifecycle,build,owner', buckets: ROWS.map((r) => ({ key: `${r.l} · ${r.b} · ${r.v}`, parts: [r.l, r.b, r.v], testRuns: r.n })) } as never
      expect(seriesHues(countsBarOption(data, { scheme }))).toEqual([
        ['b1 · failed', ramp[0]],
        ['b2 · failed', ramp[1]],
        ['b1 · passed', ramp[2]],
        ['b2 · passed', ramp[3]],
        ['b1 · no-results', ramp[4]],
      ])
      expect(new Set(leafFills(groupedPieOption(data, { scheme, form: 'horizontal-bars' })))).toEqual(new Set([ramp[0]]))
      const [outer, inner] = rings(countsBarOption(data, { scheme, form: 'donut' }))
      expect(inner!.map(([, hue]) => hue)).toEqual([ramp[0], ramp[1]])
      expect(outer!.map(([, hue, opacity]) => [hue, opacity])).toEqual([
        [ramp[0], 1],
        [ramp[0], 0.66],
        [ramp[0], 0.44],
        [ramp[1], 1],
        [ramp[1], 0.66],
        [ramp[1], 0.44],
      ])
    })
  }
})

// ── fix round 6 (the previous lane's R-1): the no value group at any depth ──

describe('Fix round 6 (the previous lane\u2019s R-1): the no value group\u2019s mark and label are decided by the NO VALUE LEVEL\u2019S OWN PART among the path\u2019s, wherever it sits \u2014 never by the levels\u2019 joined label (under three levels a run with no verdict formed the series " \u00b7 b1", unmuted: the class of F-SPOT-1)', () => {
  const MUTED = '#596463' // the muted neutral (the mock's chartVar answers the fallback)
  const SECONDARY = '#46514f'
  const PRIMARY = '#15201f'
  // one table of test runs read under three groupings of three levels; the
  // VERDICT is the level some runs carry no value at (the dimension is
  // nullable): FIRST, MIDDLE and LAST say where that level sits
  const ROWS = [
    { v: 'failed', l: 'new', b: 'b1', n: 6 },
    { v: 'passed', l: 'new', b: 'b1', n: 4 },
    { v: '', l: 'new', b: 'b1', n: 2 },
    { v: 'failed', l: 'live', b: 'b1', n: 3 },
    { v: '', l: 'live', b: 'b1', n: 1 },
  ] as const
  type Row = (typeof ROWS)[number]
  const FIRST = 'verdict,lifecycle,build'
  const MIDDLE = 'lifecycle,verdict,build'
  const LAST = 'lifecycle,build,verdict'
  const pathOf: Record<string, (r: Row) => string[]> = {
    [FIRST]: (r) => [r.v, r.l, r.b],
    [MIDDLE]: (r) => [r.l, r.v, r.b],
    [LAST]: (r) => [r.l, r.b, r.v],
  }
  /** the engine's order (add-no-value-groups L4): the bands by their largest
   *  leaf, the no value band last; within a band the valued groups first and
   *  the no value group last, at every depth */
  const ORDER: Record<string, number[]> = { [FIRST]: [0, 3, 1, 2, 4], [MIDDLE]: [0, 1, 2, 3, 4], [LAST]: [0, 1, 2, 3, 4] }
  const bucketsOf = (groupBy: string, rows: readonly Row[] = ROWS, order?: number[]) =>
    (order ?? ORDER[groupBy] ?? rows.map((_, i) => i)).map((i) => {
      const r = rows[i]!
      const parts = pathOf[groupBy]!(r)
      return { key: parts.join(' · '), parts, testRuns: r.n, counts: { failed: r.v === 'failed' ? r.n : 0, passed: r.v === 'passed' ? r.n : 0, total: r.n } }
    })
  const dataOf = (groupBy: string): never => ({ source: 'testRuns', groupBy, buckets: bucketsOf(groupBy) }) as never
  type Marked = { name?: string; itemStyle?: { color?: unknown; opacity?: unknown }; tooltip?: { textStyle?: { color?: unknown } } }
  type Opt = { series: (Marked & { color?: unknown; data?: unknown[] })[]; xAxis?: unknown; yAxis?: unknown; legend?: { data?: { name?: string; textStyle?: { color?: unknown } }[] } }
  type Axis = { data?: string[]; axisLabel?: { color?: (v: unknown, i: number) => string; formatter?: (v: unknown, i: number) => string } }
  /** the [leaf axis, band axis] of a cartesian form, whichever side they sit on */
  const axesOf = (opt: unknown, horizontal: boolean): [Axis, Axis?] => {
    const a = (opt as Opt)[horizontal ? 'yAxis' : 'xAxis'] as Axis | [Axis, Axis]
    return Array.isArray(a) ? [a[0]!, a[1]] : [a as Axis, undefined]
  }
  /** each series' [name, colour] */
  const seriesHues = (opt: unknown): [string, unknown][] => (opt as Opt).series.map((s) => [s.name ?? '', s.itemStyle?.color ?? s.color])
  /** a plotted item's own colour (a bare number or an uncoloured item: undefined = the series') */
  const cellColor = (d: unknown): unknown => (typeof d === 'object' && d ? ((d as Marked).itemStyle?.color ?? undefined) : undefined)
  /** a single-series plot's per-point fills (the point's own colour, else the series') */
  const leafFills = (opt: unknown): unknown[] => {
    const s = (opt as Opt).series[0]!
    return (s.data ?? []).map((d) => cellColor(d) ?? s.itemStyle?.color)
  }
  /** the rings: each slice's [name, colour, opacity] */
  const rings = (opt: unknown): [string, unknown, unknown][][] =>
    (opt as Opt).series.map((ring) => (ring.data ?? []).map((d) => { const m = typeof d === 'object' && d ? (d as Marked) : undefined; return m ? [m.name ?? '', m.itemStyle?.color, m.itemStyle?.opacity] : ['', undefined, undefined] }))
  const ringTooltips = (opt: unknown): (unknown | undefined)[][] => (opt as Opt).series.map((ring) => (ring.data ?? []).map((d) => (typeof d === 'object' && d ? (d as Marked).tooltip?.textStyle?.color : undefined)))
  /** an axis label's colour at each index, read through the option's own function */
  const labelColors = (axis: Axis | undefined): (string | undefined)[] => (axis?.data ?? []).map((v, i) => axis?.axisLabel?.color?.(v, i))

  /** per order, under one scheme: the counts bar's bands and series, the leaves in bucketLeaves' order (label, fill, the labels printing "no value", the leaves of the no value group), the donut's inner ring, the band axis' centres [index, label, muted] */
  interface ExpectRow {
    cats: string[]
    /** the counts bar's band columns that mute (the no value band's whole column) */
    mutedBands: number[]
    series: [string, string][]
    leaves: string[]
    rawLeaves: string[]
    fills: string[]
    /** the leaf labels whose own text prints "no value" */
    mutedLeaves: number[]
    /** the leaves of the no value group (their mark and their tooltip mute) */
    noValueLeaves: number[]
    inner: [string, string][]
    bands: [number, string, boolean][]
  }
  const EXPECT = (pal: { failed: string; passed: string }, ramp: readonly string[]): Record<string, ExpectRow> => ({
    [FIRST]: {
      cats: ['failed', 'passed', 'no value'],
      mutedBands: [2],
      series: [
        ['new · b1', ramp[0]],
        ['live · b1', ramp[1]],
      ],
      leaves: ['new · b1', 'live · b1', 'new · b1', 'new · b1', 'live · b1'],
      rawLeaves: ['failed · new · b1', 'failed · live · b1', 'passed · new · b1', ' · new · b1', ' · live · b1'],
      fills: [pal.failed, pal.failed, pal.passed, MUTED, MUTED],
      mutedLeaves: [],
      noValueLeaves: [3, 4],
      inner: [['failed', pal.failed], ['passed', pal.passed], ['', MUTED]],
      bands: [[0, 'failed', false], [2, 'passed', false], [3, 'no value', true]],
    },
    [MIDDLE]: {
      cats: ['new', 'live'],
      mutedBands: [],
      series: [
        ['failed · b1', pal.failed],
        ['passed · b1', pal.passed],
        ['no value · b1', MUTED],
      ],
      leaves: ['failed · b1', 'passed · b1', 'no value · b1', 'failed · b1', 'no value · b1'],
      rawLeaves: ['new · failed · b1', 'new · passed · b1', 'new ·  · b1', 'live · failed · b1', 'live ·  · b1'],
      fills: [pal.failed, pal.passed, MUTED, pal.failed, MUTED],
      mutedLeaves: [2, 4],
      noValueLeaves: [2, 4],
      inner: [['new', ramp[0]], ['live', ramp[1]]],
      bands: [[1, 'new', false], [3, 'live', false]],
    },
    [LAST]: {
      cats: ['new', 'live'],
      mutedBands: [],
      series: [
        ['b1 · failed', pal.failed],
        ['b1 · passed', pal.passed],
        ['b1 · no value', MUTED],
      ],
      leaves: ['b1 · failed', 'b1 · passed', 'b1 · no value', 'b1 · failed', 'b1 · no value'],
      rawLeaves: ['new · b1 · failed', 'new · b1 · passed', 'new · b1 · ', 'live · b1 · failed', 'live · b1 · '],
      fills: [pal.failed, pal.passed, MUTED, pal.failed, MUTED],
      mutedLeaves: [2, 4],
      noValueLeaves: [2, 4],
      inner: [['new', ramp[0]], ['live', ramp[1]]],
      bands: [[1, 'new', false], [3, 'live', false]],
    },
  })

  for (const scheme of ['light', 'dark'] as const) {
    it(`${scheme}: R-1 \u2014 three levels, the no value level FIRST, in the MIDDLE and LAST: the no value band, series and leaf mute in the muted neutral, last in the engine's order, in the stacked bars, the counts bar's horizontal bars, the leaf path, the trend's labels, the two-ring donut's rings and leaves and the pie; the valued marks keep their hues`, async () => {
      const { CHART_STATUS_PALETTE, CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const x = EXPECT(CHART_STATUS_PALETTE[scheme], CATEGORICAL_PALETTE[scheme])
      for (const groupBy of [FIRST, MIDDLE, LAST]) {
        const e = x[groupBy]!
        // (a) the counts bar's stacked bars and horizontal bars (countsModel):
        // the deeper-level series by their own levels' parts; the no value
        // band's whole column when the level is first. The tip's joined test
        // (raw2 === '') left " \u00b7 b1" and "b1 \u00b7 " unmuted
        for (const form of ['bars', 'horizontal-bars'] as const) {
          const opt = countsBarOption(dataOf(groupBy), { scheme, form })
          const what = `${groupBy} ${form}`
          const [axis] = axesOf(opt, form === 'horizontal-bars')
          expect(axis.data, `${what}: the bands in the engine's order, the no value band last`).toEqual(e.cats)
          expect(seriesHues(opt), `${what}: the series by their own levels' values, the no value series muted and LAST`).toEqual(e.series)
          // LAST in the engine's order: the band when the level is first, the series when it is deeper
          if (e.mutedBands.length) expect(axis.data!.at(-1), `${what}: the no value band last`).toBe('no value')
          else expect(seriesHues(opt).at(-1)![1], `${what}: the last series is the muted one`).toBe(MUTED)
          ;(opt as Opt).series.forEach((s, si) => {
            const cells = (s.data ?? []).map(cellColor)
            cells.forEach((c, i) => expect(c, `${what}: series ${si} at band ${i}`).toBe(e.mutedBands.includes(i) ? MUTED : undefined))
          })
        }
        // (b) the grouped pie's horizontal bars (leafColors) and (c) the leaf
        // path (bucketLeaves): each leaf by its own whole path, its label
        // muted where the label's own text prints "no value"
        for (const [what, opt, horizontal] of [
          ['the grouped pie\u2019s horizontal bars', groupedPieOption(dataOf(groupBy), { scheme, form: 'horizontal-bars' }), true],
          ['the grouped trend', groupedTrendOption(dataOf(groupBy), { scheme }), false],
          ['the grouped quality stack', groupedQualityOption(dataOf(groupBy), { scheme }), false],
        ] as const) {
          const [leafAxis, bandAxis] = axesOf(opt, horizontal)
          expect(leafAxis.data, `${groupBy} ${what}: the leaves in the engine's order`).toEqual(e.leaves)
          if (what !== 'the grouped trend' && what !== 'the grouped quality stack') expect(leafFills(opt), `${groupBy} ${what}: each leaf by its own path, the no value leaves muted`).toEqual(e.fills)
          if (e.mutedLeaves.length) expect(labelColors(leafAxis), `${groupBy} ${what}: the labels printing "no value" muted, the others not`).toEqual(e.leaves.map((_, i) => (e.mutedLeaves.includes(i) ? MUTED : SECONDARY)))
          else expect(leafAxis.axisLabel?.color, `${groupBy} ${what}: no leaf label prints "no value", no colour function`).toBeUndefined()
          for (const [i, label, muted] of e.bands) {
            expect(bandAxis?.axisLabel?.formatter?.('', i), `${groupBy} ${what}: the band word at ${i}`).toBe(label)
            expect(bandAxis?.axisLabel?.color?.('', i), `${groupBy} ${what}: the band word's colour at ${i}`).toBe(muted ? MUTED : PRIMARY)
          }
        }
        // (d) the two-ring donut (leveledPieOption), both builders: the inner
        // ring is level 1's bands (the no value band muted when the level is
        // first); each outer leaf by its own whole path, a no value leaf muted
        // SOLID (the muted token is one colour, never a shade of a band's hue)
        const donuts = [
          ['countsBarOption', countsBarOption(dataOf(groupBy), { scheme, form: 'donut' })],
          ['groupedPieOption', groupedPieOption(dataOf(groupBy), { scheme })],
        ] as const
        for (const [what, opt] of donuts) {
          const [outer, inner] = rings(opt)
          expect(inner!.map(([n, hue]) => [n, hue]), `${groupBy} ${what}: the inner ring is level 1`).toEqual(e.inner)
          expect(outer!.map(([n]) => n), `${groupBy} ${what}: the leaves named by their RAW path`).toEqual(e.rawLeaves)
          expect(outer!.map(([, hue, opacity]) => [hue, opacity]), `${groupBy} ${what}: the outer leaves, the no value leaf muted solid`).toEqual(e.fills.map((h) => [h, 1]))
          const [outerTips] = ringTooltips(opt)
          expect(outerTips!.map((c, i) => (c ? i : -1)).filter((i) => i >= 0), `${groupBy} ${what}: exactly the no value leaves' tooltips muted, in the muted token`).toEqual(e.noValueLeaves)
          e.noValueLeaves.forEach((i) => expect(outerTips![i], `${groupBy} ${what}: the no value leaf ${i}'s whole tooltip muted`).toBe(MUTED))
          expect((opt as Opt).legend!.data!.map((d) => d.name), `${groupBy} ${what}: the legend lists the bands`).toEqual(e.inner.map(([n]) => n))
          expect((opt as Opt).legend!.data!.at(-1)!.textStyle?.color, `${groupBy} ${what}: the reserved band's legend text muted, and only when the level is first`).toBe(e.mutedBands.length ? MUTED : undefined)
        }
        expect(rings(donuts[0][1])).toEqual(rings(donuts[1][1]))
      }
      // (e) the flat pie (one level): the reserved slice muted and last, its
      // legend entry's text muted \u2014 the standing law, through the same test
      const flat = { source: 'testRuns', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 9 }, { key: 'passed', testRuns: 4 }, { key: '', testRuns: 3 }] } as never
      const pie = groupedPieOption(flat, { scheme })
      expect(rings(pie)[0]!.map(([n, hue]) => [n, hue])).toEqual([['failed', CHART_STATUS_PALETTE[scheme].failed], ['passed', CHART_STATUS_PALETTE[scheme].passed], ['', MUTED]])
      expect(ringTooltips(pie)[0]).toEqual([undefined, undefined, MUTED])
      expect((pie as Opt).legend!.data!.at(-1)!.textStyle?.color).toBe(MUTED)
      // the flat counts bar's reserved bucket: the mark and the label muted
      const bar = countsBarOption(flat)
      expect(leafFills(bar).at(-1)).toBe(MUTED)
      expect(labelColors(axesOf(bar, false)[0]).at(-1)).toBe(MUTED)
    })

    it(`${scheme}: the law is the LEVEL\u2019S OWN PART, raw \u2014 a level that is not the verdict mutes the same way at the middle of three; a genuine value literally reading "no value" at the middle of three stays unmuted (R3 at three levels)`, async () => {
      const { CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const ramp = CATEGORICAL_PALETTE[scheme]
      // lifecycle,env,build: the env level reserved for some runs (the middle)
      const build = (rows: { l: string; e: string; n: number }[]) => ({ source: 'testRuns', groupBy: 'lifecycle,env,build', buckets: rows.map((r) => ({ key: [r.l, r.e, 'b1'].join(' · '), parts: [r.l, r.e, 'b1'], testRuns: r.n })) }) as never
      const reserved = build([
        { l: 'new', e: 'linux', n: 5 },
        { l: 'new', e: '', n: 2 },
        { l: 'live', e: 'linux', n: 1 },
        { l: 'live', e: '', n: 1 },
      ])
      expect(seriesHues(countsBarOption(reserved, { scheme }))).toEqual([
        ['linux · b1', ramp[0]],
        ['no value · b1', MUTED],
      ])
      expect(seriesHues(countsBarOption(reserved, { scheme, form: 'horizontal-bars' })).at(-1)![1]).toBe(MUTED)
      const h = groupedPieOption(reserved, { scheme, form: 'horizontal-bars' })
      expect(leafFills(h)).toEqual([ramp[0], MUTED, ramp[0], MUTED])
      expect(labelColors(axesOf(h, true)[0])).toEqual([SECONDARY, MUTED, SECONDARY, MUTED])
      expect(labelColors(axesOf(groupedTrendOption(reserved, { scheme }), false)[0])).toEqual([SECONDARY, MUTED, SECONDARY, MUTED])
      const [outer, inner] = rings(countsBarOption(reserved, { scheme, form: 'donut' }))
      expect(inner!.map(([, hue]) => hue)).toEqual([ramp[0], ramp[1]])
      expect(outer!.map(([, hue, opacity]) => [hue, opacity]), 'the categorical leaves in their shades, the no value leaves muted solid').toEqual([
        [ramp[0], 1],
        [MUTED, 1],
        [ramp[1], 1],
        [MUTED, 1],
      ])
      // the genuine value: a user's "no value" is a value (R3) \u2014 unmuted,
      // in its hue, its label not muted, under three levels too
      const genuine = build([
        { l: 'new', e: 'no value', n: 5 },
        { l: 'live', e: 'linux', n: 1 },
      ])
      expect(seriesHues(countsBarOption(genuine, { scheme }))).toEqual([
        ['no value · b1', ramp[0]],
        ['linux · b1', ramp[1]],
      ])
      expect(leafFills(groupedPieOption(genuine, { scheme, form: 'horizontal-bars' })).every((c) => c !== MUTED), 'no leaf muted').toBe(true)
      expect(axesOf(groupedTrendOption(genuine, { scheme }), false)[0].axisLabel?.color, 'no label muted').toBeUndefined()
      expect(rings(countsBarOption(genuine, { scheme, form: 'donut' }))[0]!.map(([, hue]) => hue)).toEqual([ramp[0], ramp[1]])
    })
  }
})
