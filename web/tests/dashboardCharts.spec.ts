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
