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
// the SSR harness of the axis-mark pins (improve-stacked-bars-axis-mark design
// 10): what ECharts ITSELF draws, through its SVG renderer — this file's own
// registration (echartsCore is mocked above; dashboardPieLegend.spec.ts and
// dashboardGroupedAxisRender.spec.ts are the precedent)
import * as echarts from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { SVGRenderer } from 'echarts/renderers'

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
  STATUS_MARK,
  STATUS_MARK_GAP,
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
const { TV_SCALE, scaleFontSizes } = await import('@/components/dashboards/tvScale')
import type { CountsBarData, TrendPoint, Widget, WidgetDataResult } from '@/api/types'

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

  it('a valued group whose value is literally "no value" stays unmuted, in engine order — the raw key decides, never the label', async () => {
    const { CATEGORICAL_PALETTE, CHART_STATUS_PALETTE } = await import('@/styles/statusPalette')
    const ramp = CATEGORICAL_PALETTE.light // the default scheme of a context without one
    const status = CHART_STATUS_PALETTE.light
    // R3's pin (its mutant: the label match back — red). The engine
    // orders the reserved band last; the genuine "no value" value keeps
    // its arrival position FIRST and renders unmuted. The flat path is
    // bucket-keyed: three categories, the clean triple. The stacked
    // path keys its columns, series and cells by the RAW values since
    // fix-counts-bar-raw-key (F-OP-5: its P1 to P4, the last block of
    // this file): a genuine "no value" and the reserved band are two
    // columns and two series there, each in its own mark and its own
    // count — the detection reads the raw value, never the label
    const flatOpt = countsBarOption({ source: 'testRuns', buckets: [{ key: 'no value', testRuns: 5 }, { key: 'linux', testRuns: 4 }, { key: '', testRuns: 6 }] } as never) as unknown as { xAxis: Axis; series: { data: { itemStyle?: { color?: string } }[] }[] }
    expect(flatOpt.xAxis.data, 'engine order kept, never forced last').toEqual(['no value', 'linux', 'no value'])
    expect(flatOpt.xAxis.axisLabel.color?.('no value', 0), 'the genuine value unmuted').not.toBe(MUTED)
    expect(flatOpt.xAxis.axisLabel.color?.('no value', 2), 'the reserved key muted').toBe(MUTED)
    expect(flatOpt.series[0]!.data[0]!.itemStyle?.color, 'the genuine mark keeps its colour').not.toBe(MUTED)
    expect(flatOpt.series[0]!.data[2]!.itemStyle?.color, 'the reserved mark mutes').toBe(MUTED)
    // the R3 site itself: the stacked branch — THREE columns for three
    // buckets (before fix-counts-bar-raw-key: two, the genuine "no value"
    // and the reserved band merged by their printed label, their counts
    // summed): the genuine first and unmuted, the reserved last and muted
    const stacked = [
      { key: 'no value · passed', parts: ['no value', 'passed'], testRuns: 2, counts: { passed: 2, total: 2 } },
      { key: 'linux · passed', parts: ['linux', 'passed'], testRuns: 4, counts: { passed: 4, total: 4 } },
      { key: ' · passed', parts: ['', 'passed'], testRuns: 3, counts: { passed: 3, total: 3 } },
    ]
    const opt = countsBarOption({ source: 'testRuns', groupBy: 'PLATFORM,verdict', buckets: stacked } as never) as unknown as { xAxis: Axis; series: { itemStyle?: { color?: string }; data: unknown[] }[] }
    expect(opt.xAxis.data, 'engine order kept, never forced last: three columns, the two "no value"s apart').toEqual(['no value', 'linux', 'no value'])
    expect(opt.xAxis.axisLabel.color?.('no value', 0), 'the genuine label unmuted').not.toBe(MUTED)
    expect(opt.xAxis.axisLabel.color?.('no value', 2), 'the reserved label muted').toBe(MUTED)
    const cell = (v: unknown): { itemStyle?: { color?: string } } => (typeof v === 'number' ? {} : (v as { itemStyle?: { color?: string } }))
    const val = (v: unknown): number => (typeof v === 'number' ? v : ((v as { value: number })?.value ?? 0))
    expect(cell(opt.series[0]!.data[0]).itemStyle?.color, 'the genuine mark keeps its colour (the cell carries none of its own: the series\' hue paints it)').toBeUndefined()
    expect(cell(opt.series[0]!.data[2]).itemStyle?.color, 'the reserved mark mutes').toBe(MUTED)
    // the series' fill lives at itemStyle.color (a built series carries no `color`: these two reads were vacuous before this rewrite)
    expect(opt.series[0]!.itemStyle?.color, 'the series keeps its scheme colour: passed\'s status entry under PLATFORM,verdict').toBe(status.passed)
    expect(opt.series[0]!.data.map(val), 'the cells apart: 2, 4 and 3, never one of 5 (the passed series alone: 2 + 3 genuine and reserved, the linux cell between)').toEqual([2, 4, 3])
    // the level-2 series: the literal "no value" leaf and the reserved
    // leaf are TWO series, keyed by their RAW one-part paths (before the
    // change: one merged series named "no value", in the hue the literal
    // leaf carries)
    const deep = [
      { key: 'linux · no value', parts: ['linux', 'no value'], testRuns: 2, counts: { passed: 2, total: 2 } },
      { key: 'linux · ', parts: ['linux', ''], testRuns: 3, counts: { passed: 3, total: 3 } },
    ]
    const two = countsBarOption({ source: 'testRuns', groupBy: 'PLATFORM,env.os', buckets: deep } as never) as unknown as { series: { name: string; itemStyle?: { color?: string }; data: unknown[] }[] }
    expect(two.series.map((s) => s.name), 'two series, keyed by the RAW one-part paths').toEqual(['no value', ''])
    expect(two.series[0]!.itemStyle?.color, 'the literal leaf keeps its hue (the ramp\'s first entry: env is no verdict level)').toBe(ramp[0])
    expect(two.series[1]!.itemStyle?.color, 'the reserved leaf mutes').toBe(MUTED)
    expect(two.series.map((s) => val(s.data[0])), 'the cells apart: 2 and 3, never one of 5').toEqual([2, 3])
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

/** a stacked counts plot's series name is its RAW key since fix-counts-bar-raw-key
 *  (the deeper levels' values joined by NUL; a one-part path is the part
 *  itself): the pins below read its PRINT — the legend's own (valueLabel per
 *  part, the house's ` · `) — so their tables keep naming a series as a reader
 *  meets it; the hue and the mute they pin are untouched by that change */
const seriesPrint = (name: string): string => name.split('\u0000').map((v) => (v === '' ? 'no value' : v)).join(' · ')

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
  /** each series' [name, colour] — a counts plot's series named by its print */
  const seriesHues = (opt: unknown): [string, unknown][] => (opt as Option).series.map((s) => [seriesPrint(s.name ?? ''), s.itemStyle?.color])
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
  /** each series' [name, colour] — a counts plot's series named by its print */
  const seriesHues = (opt: unknown): [string, unknown][] => (opt as Opt).series.map((s) => [seriesPrint(s.name ?? ''), s.itemStyle?.color ?? s.color])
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
          // a verdict band's word is MARKUP since improve-stacked-bars-axis-mark
          // (the house's dot before it; pinned in this change's own describe below): read the bare word
          const bare = (s: string): string => s.replace(/\{[a-zA-Z0-9_]+\|[^}]*\}/g, '')
          for (const [i, label, muted] of e.bands) {
            expect(bare(bandAxis?.axisLabel?.formatter?.('', i) ?? ''), `${groupBy} ${what}: the band word at ${i}`).toBe(label)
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

// ── improve-stacked-bars-axis-mark (design 10): a verdict level's label wears its status mark ──

echarts.use([BarChart, GridComponent, LegendComponent, TooltipComponent, SVGRenderer])

/** THE SSR HARNESS: the option as ECharts draws it — the SVG string and every
 *  display element with its style and its transformed rect */
interface Drawn {
  type: string
  fill: unknown
  stroke: unknown
  lineWidth: unknown
  text: string
  fontWeight: unknown
  x: number
  y: number
  w: number
  h: number
}
interface Drawn1 {
  svg: string
  drawn: Drawn[]
  /** the plot's bottom edge: the x-axis rows (the leaf words and the band
   *  words) draw at or below it; the y-axis numbers and the legend above */
  gridBottom: number
}
function draw(option: unknown, w = 300, h = 200): Drawn1 {
  const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: w, height: h })
  chart.setOption({ ...(option as Record<string, unknown>), animation: false })
  const svg = chart.renderToSVGString()
  // getModel() is private in ECharts' TYPE declarations only (public at runtime)
  const model = (chart as unknown as { getModel: () => { getComponent: (name: string) => unknown } }).getModel()
  const grid = model.getComponent('grid') as { coordinateSystem: { getRect: () => { y: number; height: number } } } | undefined
  const gridBottom = grid ? grid.coordinateSystem.getRect().y + grid.coordinateSystem.getRect().height : 0
  const drawn: Drawn[] = []
  for (const e of chart.getZr().storage.getDisplayList()) {
    const st = e.style as Record<string, unknown> | undefined
    if (!st) continue
    const b = e.getBoundingRect().clone()
    if (e.transform) b.applyTransform(e.transform)
    const shape = (e as unknown as { shape?: Record<string, unknown> }).shape
    drawn.push({ type: e.type, fill: st.fill ?? null, stroke: st.stroke ?? null, lineWidth: st.lineWidth ?? null, text: typeof st.text === 'string' ? st.text : '', fontWeight: st.fontWeight ?? null, x: b.x, y: b.y, w: b.width, h: b.height, ...(shape ? { shape } : {}) } as Drawn)
  }
  chart.dispose()
  return { svg, drawn, gridBottom }
}
/** the round 8 by 8 shapes the harness drew: a label's mark (the ring or the dot) */
const marks = (d: Drawn1): Drawn[] => d.drawn.filter((e) => e.type === 'rect' && e.w <= 9.6 && e.h <= 9.6 && e.w >= 7.9 && e.h >= 7.9)
/** the x-axis words the harness drew: the non-empty texts at or below the plot's bottom edge */
const words = (d: Drawn1): string[] => d.drawn.filter((e) => e.type === 'tspan' && e.text && e.y >= d.gridBottom - 1).map((e) => e.text)

describe('A verdict level\u2019s label wears its status mark (improve-stacked-bars-axis-mark, design 10)', () => {
  const MUTED = '#596463' // the muted neutral (the mock's chartVar answers the fallback)

  it('THE PROBE (task 1.0, design 2\u2019s THE RING ON CANVAS): the installed engine draws the hollow ring \u2014 a rich style with borderWidth 1.5, borderColor and NO backgroundColor is an 8 by 8 round rect with the muted stroke at 1.5 (never doubled to 3) and no fill; a bordered box WITH a fill doubles its stroke', () => {
    const ring = { width: 8, height: 8, borderRadius: 4, borderWidth: 1.5, borderColor: MUTED }
    expect('backgroundColor' in ring).toBe(false)
    const axis = (rich: Record<string, unknown>) => ({
      grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
      xAxis: { type: 'category', data: ['a', 'b'], axisLabel: { formatter: '{m|}{g|}word', rich: { m: rich, g: { width: 4 } } } },
      yAxis: { type: 'value' },
      series: [{ type: 'bar', data: [1, 2] }],
    })
    // (1) THE RING: the rect, its stroke 1.5, no fill
    const probe = draw(axis(ring))
    const ring1 = marks(probe)
    expect(ring1, 'one ring per label (two labels)').toHaveLength(2)
    for (const r of ring1) {
      expect(r.fill, 'the ring has NO fill').toBeNull()
      expect(r.stroke, 'the ring\u2019s stroke is the muted token').toBe(MUTED)
      expect(r.lineWidth, 'the stroke stays 1.5: no fill, so the engine does not double it').toBe(1.5)
      expect((r as unknown as { shape: { width: number; height: number; r: number } }).shape).toMatchObject({ width: 8, height: 8, r: 4 })
    }
    expect(probe.svg).toMatch(/<path d="M[^"]*" transform="[^"]*" fill="none" pointer-events="visible" stroke="#596463" stroke-width="1.5"/)
    // the word beside it, bare
    expect(words(probe)).toEqual(['word', 'word'])
    // (2) THE CONTROL the design names: the same box WITH a fill doubles its stroke (3)
    const doubled = draw(axis({ ...ring, backgroundColor: 'transparent' }))
    for (const r of marks(doubled)) expect(r.lineWidth, 'a bordered box with a fill doubles its stroke').toBe(3)
    // and the solid dot: a fill and no stroke
    const solid = draw(axis({ width: 8, height: 8, borderRadius: 4, backgroundColor: '#b50f21' }))
    for (const r of marks(solid)) {
      expect(r.fill).toBe('#b50f21')
      expect(r.stroke).toBeNull()
    }
  })

  // ── the fixtures and the readers of pins 1 to 4, 8 and 9 ──
  type Counts = NonNullable<CountsBarData['buckets'][number]['counts']>
  const counts = (passed: number, failed: number): Counts => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0 })
  /** the Quality template's "testRuns by verdict" answer: the four marks the house makes of the verdict vocabulary */
  const VERDICTS: CountsBarData = {
    source: 'runs',
    groupBy: 'verdict',
    buckets: [
      { key: 'failed', testRuns: 9, counts: counts(0, 9) },
      { key: 'passed', testRuns: 5, counts: counts(5, 0) },
      { key: 'unstable', testRuns: 2, counts: counts(2, 0) },
      { key: 'no-results', testRuns: 1 },
    ],
  }
  const VERDICT_WORDS = ['failed', 'passed', 'unstable', 'no-results']
  /** the mark's markup before a word */
  const MARK = (status: string): string => `{m_${status.replace(/-/g, '_')}|}{m_gap|}`
  const MARKED_WORDS = VERDICT_WORDS.map((w) => `${MARK(w)}${w}`)
  /** `verdict,lifecycle`: the verdict level FIRST — level 1 the axis, the lifecycle the pieces (the categorical ramp) */
  const VERDICT_FIRST: CountsBarData = {
    source: 'runs',
    groupBy: 'verdict,lifecycle',
    buckets: [
      { key: 'failed · new', parts: ['failed', 'new'], testRuns: 6, counts: counts(0, 6) },
      { key: 'failed · live', parts: ['failed', 'live'], testRuns: 3, counts: counts(0, 3) },
      { key: 'passed · new', parts: ['passed', 'new'], testRuns: 4, counts: counts(4, 0) },
      { key: 'passed · live', parts: ['passed', 'live'], testRuns: 7, counts: counts(7, 0) },
      { key: 'unstable · live', parts: ['unstable', 'live'], testRuns: 2, counts: counts(2, 0) },
      { key: 'no-results · new', parts: ['no-results', 'new'], testRuns: 1 },
    ],
  }
  /** one row of the table of runs under the four groupings of pin 2 */
  interface Run2 {
    l: string
    v: string
    b: string
    n: number
  }
  /** the table: the verdict first, second or third in the groupings below */
  const R2: Run2[] = [
    { l: 'new', v: 'failed', b: 'b1', n: 6 },
    { l: 'new', v: 'passed', b: 'b1', n: 4 },
    { l: 'live', v: 'failed', b: 'b2', n: 3 },
    { l: 'live', v: 'no-results', b: 'b2', n: 1 },
  ]
  const GROUPINGS: Record<string, (r: Run2) => string[]> = {
    'verdict,lifecycle': (r) => [r.v, r.l],
    'lifecycle,verdict': (r) => [r.l, r.v],
    'lifecycle,verdict,build': (r) => [r.l, r.v, r.b],
    'lifecycle,build,verdict': (r) => [r.l, r.b, r.v],
  }
  const dataOf = (groupBy: keyof typeof GROUPINGS, rows: readonly Run2[] = R2): CountsBarData => ({
    source: 'runs',
    groupBy,
    buckets: rows.map((r) => {
      const parts = GROUPINGS[groupBy]!(r)
      return { key: parts.join(' · '), parts, testRuns: r.n, counts: counts(r.v === 'passed' ? r.n : 0, r.v === 'failed' ? r.n : 0) }
    }),
  })
  type Axis = { data?: string[]; axisLabel?: { formatter?: (v: unknown, i: number) => string; rich?: Record<string, Record<string, unknown>>; width?: number } }
  type Opt = { xAxis?: Axis | [Axis, Axis]; yAxis?: Axis | [Axis, Axis]; series: { name?: string; itemStyle?: { color?: unknown }; color?: unknown; data?: unknown[] }[]; legend?: Record<string, unknown> }
  /** the [leaf axis, band axis] of a cartesian form, whichever side they sit on */
  const axesOf = (o: unknown, horizontal: boolean): [Axis, Axis?] => {
    const a = (o as Opt)[horizontal ? 'yAxis' : 'xAxis'] as Axis | [Axis, Axis]
    return Array.isArray(a) ? [a[0]!, a[1]] : [a as Axis, undefined]
  }
  /** the words an axis prints: its formatter's output per category (the bare data without a formatter) */
  const printed = (axis: Axis | undefined): string[] => (axis?.data ?? []).map((v, i) => axis?.axisLabel?.formatter?.(v, i) ?? v)
  /** a plotted item's own colour, else the series' */
  const fills = (o: unknown): unknown[] => {
    const s = (o as Opt).series[0]!
    return (s.data ?? []).map((d) => (typeof d === 'object' && d ? ((d as { itemStyle?: { color?: unknown } }).itemStyle?.color ?? undefined) : undefined) ?? s.itemStyle?.color ?? s.color)
  }
  /** an axis's mark style for a status word */
  const markStyleOf = (axis: Axis | undefined, status: string): Record<string, unknown> | undefined => axis?.axisLabel?.rich?.[`m_${status.replace(/-/g, '_')}`]
  const THREE = [
    ['the grouped trend', (d: CountsBarData, ctx: ChartCtx) => groupedTrendOption(d, ctx), false],
    ['the grouped quality stack', (d: CountsBarData, ctx: ChartCtx) => groupedQualityOption(d, ctx), false],
    ['the grouped pie\u2019s horizontal bars', (d: CountsBarData, ctx: ChartCtx) => groupedPieOption(d, { ...ctx, form: 'horizontal-bars' }), true],
  ] as const
  type ChartCtx = Parameters<typeof groupedTrendOption>[1]

  it('pin 1 \u2014 the counts bar under a verdict level 1 (scenario 1): bars, horizontal bars and percent print every verdict\u2019s level-1 word beside the house\u2019s mark in the status TEXT hue of the scheme, no-results the ring with no backgroundColor key; the model\u2019s words stay bare, the pieces keep the ramp, the legend is the same block', async () => {
    const { CATEGORICAL_PALETTE, CHART_STATUS_PALETTE, STATUS_PALETTE } = await import('@/styles/statusPalette')
    for (const scheme of ['light', 'dark'] as const) {
      const text = STATUS_PALETTE[scheme]
      const ramp = CATEGORICAL_PALETTE[scheme]
      for (const form of ['bars', 'horizontal-bars', 'percent'] as const) {
        const opt = countsBarOption(VERDICT_FIRST, { scheme, form, heightPx: 400 })
        const [leaf, band] = axesOf(opt, form === 'horizontal-bars')
        const what = `${scheme} ${form}`
        expect(printed(leaf), `${what}: the mark before each verdict's word`).toEqual(MARKED_WORDS)
        expect(leaf.data, `${what}: the model's strings stay the bare words`).toEqual(VERDICT_WORDS)
        expect(band, `${what}: the counts bar nests no band axis`).toBeUndefined()
        // the mark takes the TEXT map, never the chart fills (light passed: #006f2d against the fill #8ef2a0)
        expect(markStyleOf(leaf, 'failed')?.backgroundColor, `${what}: failed's dot`).toBe(text.failed)
        expect(markStyleOf(leaf, 'passed')?.backgroundColor, `${what}: passed's dot`).toBe(text.passed)
        expect(markStyleOf(leaf, 'unstable')?.backgroundColor, `${what}: unstable's dot`).toBe(text.unstable)
        expect(text.failed).toBe(CHART_STATUS_PALETTE[scheme].failed) // (the two maps agree on failed and unstable alone)
        expect(text.broken).not.toBe(CHART_STATUS_PALETTE[scheme].broken)
        expect(leaf.axisLabel?.rich?.m_gap, `${what}: the gap before the word`).toEqual({ width: 4 })
        // THE RING: the muted stroke, 1.5, an 8 by 8 round box, and NO backgroundColor key (the engine doubles a filled box's stroke)
        const ring = markStyleOf(leaf, 'no-results')
        expect(ring, `${what}: the ring`).toMatchObject({ width: 8, height: 8, borderRadius: 4, borderWidth: 1.5, borderColor: MUTED })
        expect(ring && 'backgroundColor' in ring, `${what}: the ring carries no backgroundColor key`).toBe(false)
        expect(Object.keys(leaf.axisLabel?.rich ?? {}), `${what}: one style per word and the gap's`).toEqual(['m_gap', 'm_failed', 'm_passed', 'm_unstable', 'm_no_results'])
        // THE PIECES KEEP THE RAMP: the lifecycle series in the categorical hues; the blocks' own colours are the chart's
        expect((opt as Opt).series.map((s) => s.itemStyle?.color), `${what}: the series keep the ramp`).toEqual([ramp[0], ramp[1]])
        expect((opt as Opt).series.map((s) => s.name)).toEqual(['new', 'live'])
        // the legend: the same block as before (one scroll row of 12px circles),
        // naming its data since fix-counts-bar-raw-key: the series' RAW names
        // (one-part keys here, the bare values — the block was rewritten by
        // that change: it asserted no data of its own when the names were the
        // printed labels), each printed by its formatter
        expect((opt as Opt).legend).toMatchObject({ type: 'scroll', icon: 'circle' })
        const legend = (opt as Opt).legend as { data?: ({ name: string } | string)[]; formatter?: (name: string) => string }
        expect(legend.data?.map((d) => (typeof d === 'string' ? d : d.name)), `${what}: the legend's data is the series' raw names`).toEqual(['new', 'live'])
        expect(legend.data?.map((d) => legend.formatter?.(typeof d === 'string' ? d : d.name)), `${what}: the formatter prints each name`).toEqual(['new', 'live'])
        // the word's own colour function is absent (no muted leaf on this axis)
        expect(leaf.axisLabel && 'color' in leaf.axisLabel).toBe(false)
      }
    }
    // the scheme is an input: the two schemes' dots differ (dark never reads light)
    const light = axesOf(countsBarOption(VERDICT_FIRST, { scheme: 'light', heightPx: 400 }), false)[0]
    const dark = axesOf(countsBarOption(VERDICT_FIRST, { scheme: 'dark', heightPx: 400 }), false)[0]
    expect(markStyleOf(dark, 'failed')?.backgroundColor).toBe('#ffaca5')
    expect(markStyleOf(dark, 'passed')?.backgroundColor).toBe('#8ef2a0')
    expect(markStyleOf(light, 'failed')?.backgroundColor).toBe('#b50f21')
    expect(markStyleOf(light, 'passed')?.backgroundColor).toBe('#006f2d')
    expect(markStyleOf(light, 'unstable')?.backgroundColor).toBe('#a04a06')
    expect(markStyleOf(dark, 'unstable')?.backgroundColor).toBe('#f59e0b')
  })

  it('pin 1 \u2014 the flat counts bar by verdict (scenario 2; the Quality template\u2019s tile): each label wears its mark beside its own bar, unstable the amber text hue, no-results the ring beside its bar in the unknown hue; no legend, the words bare', async () => {
    const { CHART_STATUS_PALETTE } = await import('@/styles/statusPalette')
    for (const scheme of ['light', 'dark'] as const) {
      const pal = CHART_STATUS_PALETTE[scheme]
      for (const form of ['bars', 'horizontal-bars'] as const) {
        const opt = countsBarOption(VERDICTS, { scheme, form, heightPx: 400 })
        const [leaf, band] = axesOf(opt, form === 'horizontal-bars')
        const what = `${scheme} ${form}`
        expect(printed(leaf), `${what}: the mark before each verdict's word`).toEqual(MARKED_WORDS)
        expect(leaf.data, `${what}: bare`).toEqual(VERDICT_WORDS)
        expect(band).toBeUndefined()
        expect(markStyleOf(leaf, 'failed')?.backgroundColor).toBe(scheme === 'light' ? '#b50f21' : '#ffaca5')
        expect(markStyleOf(leaf, 'unstable')?.backgroundColor).toBe(scheme === 'light' ? '#a04a06' : '#f59e0b')
        expect(markStyleOf(leaf, 'no-results') && 'backgroundColor' in markStyleOf(leaf, 'no-results')!).toBe(false)
        expect(markStyleOf(leaf, 'no-results')?.borderColor).toBe(MUTED)
        // the BARS keep the chart-status law: no-results' bar the unknown hue (the fill's law, the ring the label's)
        expect(fills(opt), `${what}: the bars in the chart-status entries`).toEqual([pal.failed, pal.passed, pal.unstable, pal.unknown])
        expect((opt as Opt).legend, `${what}: a single-series plot wears no natural legend`).toBeUndefined()
      }
    }
  })

  it('pin 1 \u2014 AS THE ENGINE DRAWS IT: the flat counts bar\u2019s four labels each carry one shape before the word \u2014 three solid dots in their text hue and the ring (no fill, the muted stroke at 1.5) \u2014 the words bare', async () => {
    const { STATUS_PALETTE } = await import('@/styles/statusPalette')
    const d = draw(countsBarOption(VERDICTS, { scheme: 'light', heightPx: 400, display: { legend: 'hide' } }), 480, 240)
    expect(words(d)).toEqual(VERDICT_WORDS)
    const ms = marks(d)
    expect(ms).toHaveLength(4)
    const ordered = [...ms].sort((a, b) => a.x - b.x)
    for (const [i, m] of ordered.entries()) {
      const status = VERDICT_WORDS[i]!
      const w = d.drawn.find((e) => e.type === 'tspan' && e.text === status)!
      // the mark sits before its word on the same line, centred on it
      expect(m.w, `${status}: the mark's box`).toBeGreaterThanOrEqual(STATUS_MARK - 0.01)
      expect(m.x, `${status}: the mark's left`).toBeLessThan(w.x)
      expect(w.x - (m.x + m.w), `${status}: one gap between the mark and the word`).toBeLessThan(STATUS_MARK_GAP + 1)
      expect(w.x - (m.x + m.w), `${status}: one gap between the mark and the word`).toBeGreaterThan(STATUS_MARK_GAP - 1)
      expect(Math.abs(m.y + m.h / 2 - (w.y + w.h / 2)), `${status}: centred on the word's line`).toBeLessThan(1)
      if (status === 'no-results') {
        expect(m.fill).toBeNull()
        expect(m.stroke).toBe(MUTED)
        expect(m.lineWidth).toBe(1.5)
      } else {
        expect(m.fill).toBe(STATUS_PALETTE.light[status as keyof typeof STATUS_PALETTE.light])
        expect(m.stroke).toBeNull()
        expect(m.lineWidth).toBe(1)
      }
    }
  })

  it('pin 2 \u2014 the nested axis (scenario 3): under verdict,lifecycle the BAND words wear the mark and no leaf does; under lifecycle,verdict the LEAVES do and no band does \u2014 on the grouped trend, the grouped quality stack and the grouped pie\u2019s horizontal bars', async () => {
    const { STATUS_PALETTE } = await import('@/styles/statusPalette')
    const FIRST = dataOf('verdict,lifecycle')
    const SECOND = dataOf('lifecycle,verdict')
    for (const [what, build, horizontal] of THREE) {
      for (const scheme of ['light', 'dark'] as const) {
        const ctx = { scheme, heightPx: 400 }
        // the verdict FIRST: the bands are the verdicts (failed: leaves new, live; passed: live, new — the engine's order by size)
        const first = build(FIRST, ctx)
        const [leafF, bandF] = axesOf(first, horizontal)
        expect(printed(leafF), `${what} ${scheme} verdict,lifecycle: the leaves carry no mark`).toEqual(leafF.data)
        expect(printed(bandF).filter((w) => w), `${what} ${scheme} verdict,lifecycle: the band words`).toEqual(['failed', 'passed', 'no-results'].map((w) => MARK(w) + w))
        expect(bandF?.data, `${what} ${scheme}: the band axis' data stays the leaf keys`).toEqual(leafF.data)
        expect(markStyleOf(bandF, 'failed')?.backgroundColor, `${what} ${scheme}: the band dot in the text hue`).toBe(STATUS_PALETTE[scheme].failed)
        expect(bandF?.axisLabel?.rich?.m_no_results && 'backgroundColor' in bandF.axisLabel.rich.m_no_results).toBe(false)
        expect(bandF?.axisLabel?.rich?.m_no_results?.borderColor).toBe(MUTED)
        expect(leafF.axisLabel?.rich, `${what} ${scheme}: no leaf mark, no rich on the leaf axis`).toBeUndefined()
        // the verdict SECOND: the leaves are the verdicts, the bands the lifecycles
        const second = build(SECOND, ctx)
        const [leafS, bandS] = axesOf(second, horizontal)
        expect(printed(leafS), `${what} ${scheme} lifecycle,verdict: every leaf wears its mark`).toEqual(['failed', 'passed', 'failed', 'no-results'].map((w) => MARK(w) + w))
        expect(leafS.data, `${what} ${scheme}: the leaf keys bare`).toEqual(['failed', 'passed', 'failed', 'no-results'])
        expect(printed(bandS).filter((w) => w), `${what} ${scheme} lifecycle,verdict: the band words carry no mark`).toEqual(['new', 'live'])
        expect(bandS?.axisLabel?.rich).toBeUndefined()
        expect(markStyleOf(leafS, 'passed')?.backgroundColor).toBe(STATUS_PALETTE[scheme].passed)
      }
    }
  })

  it('pin 2 \u2014 three levels (scenario 3): under lifecycle,verdict,build the mark sits before the verdict\u2019s own part, first in the label; under lifecycle,build,verdict before it at the SECOND part, never before the build; every leaf carries ONE', () => {
    const THIRD_FIRST = dataOf('lifecycle,verdict,build')
    const THIRD_LAST = dataOf('lifecycle,build,verdict')
    for (const [what, build, horizontal] of THREE) {
      const a = axesOf(build(THIRD_FIRST, { scheme: 'light', heightPx: 400 }), horizontal)[0]
      expect(printed(a), `${what} lifecycle,verdict,build`).toEqual([`${MARK('failed')}failed · b1`, `${MARK('passed')}passed · b1`, `${MARK('failed')}failed · b2`, `${MARK('no-results')}no-results · b2`])
      const b = axesOf(build(THIRD_LAST, { scheme: 'light', heightPx: 400 }), horizontal)[0]
      expect(printed(b), `${what} lifecycle,build,verdict`).toEqual([`b1 · ${MARK('failed')}failed`, `b1 · ${MARK('passed')}passed`, `b2 · ${MARK('failed')}failed`, `b2 · ${MARK('no-results')}no-results`])
      // ONE mark per label; the word beside it is the verdict's, bare
      for (const label of [...printed(a), ...printed(b)]) expect(label.match(/\{m_(?!gap)/g)?.length, label).toBe(1)
      // the bands (the lifecycles) never
      expect(printed(axesOf(build(THIRD_LAST, { scheme: 'light', heightPx: 400 }), horizontal)[1]).filter((w) => w)).toEqual(['new', 'live'])
    }
  })

  it('pin 2 \u2014 THE STRIPPED BAND (scenario 3): two passed leaves whose builds share a long prefix print "8-01" and "9-01" (the neighbour law drops the shared " · passed"); the mark LEADS each printed label, once \u2014 read from the leaf\u2019s own parts, never from the printed text', () => {
    const stripped: CountsBarData = {
      source: 'runs',
      groupBy: 'lifecycle,build,verdict',
      buckets: [
        { key: 'live · build-2026-12-08-01 · passed', parts: ['live', 'build-2026-12-08-01', 'passed'], testRuns: 4, counts: counts(4, 0) },
        { key: 'live · build-2026-12-09-01 · passed', parts: ['live', 'build-2026-12-09-01', 'passed'], testRuns: 2, counts: counts(2, 0) },
      ],
    }
    for (const [what, build, horizontal] of THREE) {
      const [leaf, band] = axesOf(build(stripped, { scheme: 'light', heightPx: 400 }), horizontal)
      expect(leaf.data, `${what}: the keys keep the whole path`).toEqual(['build-2026-12-08-01 · passed', 'build-2026-12-09-01 · passed'])
      expect(printed(band).filter((w) => w), `${what}: the lifecycle band carries no mark`).toEqual(['live'])
      // (the law cuts the shared prefix at its last "-": "build-2026-12-0" leaves "08-01" and "09-01")
      expect(printed(leaf), `${what}: the mark leads the stripped label, once`).toEqual([`${MARK('passed')}08-01`, `${MARK('passed')}09-01`])
      expect(leaf.axisLabel?.rich?.m_passed?.backgroundColor).toBe('#006f2d')
      expect(band?.data).toBe(leaf.data)
    }
    // the stripped verdict FIRST in the leaf (lifecycle,verdict,build: "passed · build-2026-12-08-01"): the law cuts the shared prefix at its last whole word, "passed · " with it, and the mark leads
    const firstStripped: CountsBarData = {
      source: 'runs',
      groupBy: 'lifecycle,verdict,build',
      buckets: [
        { key: 'live · passed · build-2026-12-08-01', parts: ['live', 'passed', 'build-2026-12-08-01'], testRuns: 4, counts: counts(4, 0) },
        { key: 'live · passed · build-2026-12-09-01', parts: ['live', 'passed', 'build-2026-12-09-01'], testRuns: 2, counts: counts(2, 0) },
      ],
    }
    expect(printed(axesOf(groupedTrendOption(firstStripped, { scheme: 'light', heightPx: 400 }), false)[0])).toEqual([`${MARK('passed')}build-2026-12-08-01`, `${MARK('passed')}build-2026-12-09-01`])
    // the prefix cut that leaves the verdict whole beside it (lifecycle,build,verdict, two verdicts so no suffix is shared): the mark sits before "failed" and "passed" after the cut
    const cutBefore: CountsBarData = {
      source: 'runs',
      groupBy: 'lifecycle,build,verdict',
      buckets: [
        { key: 'live · build-2026-12-08-01 · failed', parts: ['live', 'build-2026-12-08-01', 'failed'], testRuns: 4, counts: counts(0, 4) },
        { key: 'live · build-2026-12-09-01 · passed', parts: ['live', 'build-2026-12-09-01', 'passed'], testRuns: 2, counts: counts(2, 0) },
      ],
    }
    expect(printed(axesOf(groupedTrendOption(cutBefore, { scheme: 'light', heightPx: 400 }), false)[0])).toEqual([`08-01 · ${MARK('failed')}failed`, `09-01 · ${MARK('passed')}passed`])
    // a part BEFORE the verdict that reads like the verdict never takes the mark (a text search would land it on the build)
    const lookalike: CountsBarData = {
      source: 'runs',
      groupBy: 'lifecycle,build,verdict',
      buckets: [
        { key: 'live · failed-x · failed', parts: ['live', 'failed-x', 'failed'], testRuns: 4, counts: counts(0, 4) },
        { key: 'live · failed-y · passed', parts: ['live', 'failed-y', 'passed'], testRuns: 2, counts: counts(2, 0) },
      ],
    }
    expect(printed(axesOf(groupedTrendOption(lookalike, { scheme: 'light', heightPx: 400 }), false)[0])).toEqual([`failed-x · ${MARK('failed')}failed`, `failed-y · ${MARK('passed')}passed`])
  })

  it('pin 3 \u2014 the level key decides (scenario 4): a registry field answering "failed" and "passed" wears no mark in any builder; the same words under the verdict level do', () => {
    const registry: CountsBarData = { ...VERDICTS, groupBy: 'env.os' }
    // flat, every cartesian counts form
    for (const form of ['bars', 'horizontal-bars', 'percent'] as const) {
      const [leaf] = axesOf(countsBarOption(registry, { scheme: 'light', form, heightPx: 400 }), form === 'horizontal-bars')
      expect(printed(leaf), `${form}: no mark`).toEqual(VERDICT_WORDS)
      expect(leaf.axisLabel?.rich, `${form}: no rich`).toBeUndefined()
    }
    // under levels: the field first (the band words) and second (the leaves), on the three builders
    const fieldFirst: CountsBarData = { ...VERDICT_FIRST, groupBy: 'env.os,lifecycle', buckets: VERDICT_FIRST.buckets.map((b) => ({ ...b, parts: [b.parts![0]!, b.parts![1]!] })) }
    const fieldSecond: CountsBarData = { ...VERDICT_FIRST, groupBy: 'lifecycle,env.os' }
    for (const [what, build, horizontal] of THREE) {
      const [leafF, bandF] = axesOf(build(fieldFirst, { scheme: 'light', heightPx: 400 }), horizontal)
      expect(printed(leafF), `${what} env.os first: the leaves`).toEqual(leafF.data)
      expect(printed(bandF).filter((w) => w), `${what} env.os first: the band words read like statuses and carry no mark`).toEqual(['failed', 'passed', 'unstable', 'no-results'])
      expect(bandF?.axisLabel?.rich, `${what} env.os first: no rich on the band axis`).toBeUndefined()
      const [leafS, bandS] = axesOf(build(fieldSecond, { scheme: 'light', heightPx: 400 }), horizontal)
      expect(printed(leafS), `${what} env.os second: the leaves carry no mark`).toEqual(leafS.data)
      expect(leafS.axisLabel?.rich).toBeUndefined()
      expect(printed(bandS).filter((w) => w), `${what} env.os second: the band words (level 1, whatever their parts read) carry no mark`).toEqual(['failed', 'passed', 'unstable', 'no-results'])
    }
    // the counts bar under levels (level 1 a registry field whose values read like statuses)
    const [leafC, bandC] = axesOf(countsBarOption(fieldFirst, { scheme: 'light', heightPx: 400 }), false)
    expect(printed(leafC)).toEqual(['failed', 'passed', 'unstable', 'no-results'])
    expect(leafC.axisLabel?.rich).toBeUndefined()
    expect(bandC).toBeUndefined()
  })

  it('pin 4 \u2014 the mute wins (scenario 5): "no value · failed" and the verdictless leaf\u2019s "no value" print muted with no mark; the no value BAND\u2019s word under lifecycle,verdict muted with no mark while its leaf "failed" wears its dot; the counts bar\u2019s "failed" label keeps its dot beside its muted no value piece', () => {
    const SECONDARY = '#46514f'
    // the FIXTURE: three levels, lifecycle,build,verdict, a run without a build (its leaf "no value · failed") and one without a verdict ("b1 · no value")
    const MUTED_ROWS: Run2[] = [...R2, { l: 'new', v: 'failed', b: '', n: 2 }, { l: 'live', v: '', b: 'b1', n: 1 }]
    for (const [what, build, horizontal] of THREE) {
      const opt = build(dataOf('lifecycle,build,verdict', MUTED_ROWS), { scheme: 'light', heightPx: 400 })
      const [leaf, band] = axesOf(opt, horizontal)
      const labels = printed(leaf)
      const data = leaf.data!
      // the leaf that carries both ("no value · failed") mutes whole, no mark
      const both = data.indexOf('no value · failed')
      expect(both).toBeGreaterThanOrEqual(0)
      expect(labels[both], `${what}: "no value · failed" prints muted, no mark`).toBe('no value · failed')
      // the verdictless leaf ("b1 · no value")
      const none = data.indexOf('b1 · no value')
      expect(none).toBeGreaterThanOrEqual(0)
      expect(labels[none], `${what}: "b1 · no value" prints muted, no mark`).toBe('b1 · no value')
      // the valued leaves keep their dots
      for (const [i, label] of labels.entries()) {
        if (i === both || i === none) continue
        const parts = data[i]!.split(' · ')
        const head = parts.slice(0, -1).join(' · ')
        expect(label, `${what}: "${data[i]}" keeps its mark before its verdict's own part`).toBe(head ? `${head} · ${MARK(parts.at(-1)!)}${parts.at(-1)}` : `${MARK(parts.at(-1)!)}${parts.at(-1)}`)
      }
      // the label colours: the two muted leaves in the muted token, the others not
      const colors = data.map((v, i) => (leaf.axisLabel as unknown as { color: (v: unknown, i: number) => string }).color(v, i))
      expect(colors.map((c) => c === MUTED)).toEqual(data.map((_, i) => i === both || i === none))
      expect([...new Set(colors.filter((c) => c !== MUTED))]).toEqual([SECONDARY])
      // the bands (lifecycles) carry no mark
      expect(printed(band).filter((w) => w)).toEqual(['new', 'live'])
    }
    // under lifecycle,verdict: the run without a lifecycle is the BAND "no value" (muted, no mark); its leaf "failed" wears its dot; the verdictless leaf "no value" none
    const two: CountsBarData = {
      source: 'runs',
      groupBy: 'lifecycle,verdict',
      buckets: [
        { key: 'new · failed', parts: ['new', 'failed'], testRuns: 6, counts: counts(0, 6) },
        { key: 'new · passed', parts: ['new', 'passed'], testRuns: 4, counts: counts(4, 0) },
        { key: ' · failed', parts: ['', 'failed'], testRuns: 2, counts: counts(0, 2) },
        { key: 'live · ', parts: ['live', ''], testRuns: 1 },
      ],
    }
    for (const [what, build, horizontal] of THREE) {
      const [leaf, band] = axesOf(build(two, { scheme: 'light', heightPx: 400 }), horizontal)
      expect(leaf.data).toEqual(['failed', 'passed', 'failed', 'no value'])
      expect(printed(leaf), `${what}: the muted leaf prints bare, the others wear their dots`).toEqual([`${MARK('failed')}failed`, `${MARK('passed')}passed`, `${MARK('failed')}failed`, 'no value'])
      // the band words at their centre leaves: new (centre of 0..2), "no value" (the one leaf at 2), live (at 3)
      const wordsAt = printed(band)
      expect(wordsAt.filter((w) => w), `${what}: the band words, the no value band's bare`).toEqual(['new', 'no value', 'live'])
      expect(band?.axisLabel?.rich, `${what}: no band mark (the level is not the verdict)`).toBeUndefined()
      expect((band!.axisLabel as unknown as { color: (v: unknown, i: number) => string }).color('', 2)).toBe(MUTED)
      expect((leaf.axisLabel as unknown as { color: (v: unknown, i: number) => string }).color('', 3)).toBe(MUTED)
      // the marks as the no value law paints them: the pie's leaves in the muted neutral, the trend's and the quality stack's status stacks keeping their hues
      // the pie's leaves by their WHOLE path, the standing fill law: the failed leaf under the no value band mutes its bar while its label wears its dot
      if (what === 'the grouped pie\u2019s horizontal bars') expect(fills(build(two, { scheme: 'light', heightPx: 400 })).map((c) => c === MUTED), `${what}: the leaves in the muted neutral by their whole path`).toEqual([false, false, true, true])
      else {
        const stack = build(two, { scheme: 'light', heightPx: 400 }) as Opt
        expect(fills(stack), `${what}: the status stacks keep their hues under the muted label`).toEqual(leaf.data!.map(() => stack.series[0]!.itemStyle?.color))
        expect(stack.series[0]!.itemStyle?.color).not.toBe(MUTED)
      }
    }
    // the counts bar's "failed" label keeps its dot beside its muted no value piece
    const withNoLifecycle: CountsBarData = { ...VERDICT_FIRST, buckets: [...VERDICT_FIRST.buckets, { key: 'failed · ', parts: ['failed', ''], testRuns: 5 }] }
    const opt = countsBarOption(withNoLifecycle, { scheme: 'light', heightPx: 400 })
    const [leaf] = axesOf(opt, false)
    expect(leaf.data).toEqual(['failed', 'passed', 'unstable', 'no-results'])
    expect(printed(leaf)).toEqual(MARKED_WORDS)
    const series = (opt as Opt).series
    // the verdictless lifecycle is the reserved one-part key: the series' name is that raw key (fix-counts-bar-raw-key; before it, its print "no value")
    const noValue = series.findIndex((s) => s.name === '')
    expect(noValue, 'the no value series is there').toBeGreaterThanOrEqual(0)
    expect(series[noValue]!.itemStyle?.color, 'the no value series mutes in the muted neutral').toBe(MUTED)
    // the verdictless band ('' at level 1) is "no value": muted, no mark, last
    const verdictless: CountsBarData = { ...VERDICT_FIRST, buckets: [...VERDICT_FIRST.buckets, { key: ' · new', parts: ['', 'new'], testRuns: 5 }] }
    const [leafV] = axesOf(countsBarOption(verdictless, { scheme: 'light', heightPx: 400 }), false)
    expect(leafV.data).toEqual([...VERDICT_WORDS, 'no value'])
    expect(printed(leafV)).toEqual([...MARKED_WORDS, 'no value'])
    expect((leafV.axisLabel as unknown as { color: (v: unknown, i: number) => string }).color('', 4)).toBe(MUTED)
  })

  it('pin 8 \u2014 the forms that label no verdict level carry no mark in any builder (scenario 9): a run trend, a quality stack, a metric line, the single-run verdict pie\u2019s status axis, a board grouped by a non-verdict level', () => {
    const points: TrendPoint[] = [
      { testrunId: ULID(1), title: 'failed', createdAt: 1, counts: counts(8, 2) },
      { testrunId: ULID(2), title: 'passed', createdAt: 2, counts: counts(9, 1) },
    ]
    const noRich = (o: unknown, horizontal = false, what: string) => {
      const [leaf, band] = axesOf(o, horizontal)
      expect(leaf.axisLabel?.rich, `${what}: no rich on the leaf axis`).toBeUndefined()
      expect(band?.axisLabel?.rich, `${what}: no rich on the band axis`).toBeUndefined()
      for (const label of [...printed(leaf), ...printed(band)]) expect(label, `${what}: "${label}" carries no mark`).not.toMatch(/\{m_(?!gap)/)
    }
    noRich(verdictTrendOption(points, { heightPx: 400 }), false, 'the run trend (titles reading like statuses)')
    noRich(verdictTrendOption(points, { heightPx: 400, form: 'horizontal-bars' }), true, 'the run trend, horizontal bars')
    noRich(qualityStackOption(points.map((p) => ({ ...p, knownFails: 1, newFails: 2, flaky: 3 })), { heightPx: 400 }), false, 'the quality stack')
    noRich(metricLineOption({ series: [{ group: 'failed', points: [{ capturedAt: 1, value: 2 }] }, { group: 'passed', points: [{ capturedAt: 1, value: 1 }] }] }), false, 'the metric line (groups reading like statuses)')
    // the single-run verdict pie's STATUS axis: statuses, never a verdict level
    const pieBars = verdictPieOption({ testrunId: ULID(1), title: 'x', createdAt: 1, counts: { ...counts(5, 3), broken: 1, skipped: 0, unknown: 0 } } as never, { heightPx: 400, form: 'horizontal-bars' })
    noRich(pieBars, true, 'the single-run verdict pie\u2019s horizontal bars')
    expect(axesOf(pieBars, true)[0].data).toEqual(['failed', 'broken', 'passed', 'skipped', 'unknown'])
    // a board grouped by a non-verdict level
    const platform: CountsBarData = { source: 'runs', groupBy: 'PLATFORM,external_ref', buckets: [{ key: 'darwin · huge-4000-01', parts: ['darwin', 'huge-4000-01'], testRuns: 3, counts: counts(2, 1) }] }
    noRich(groupedTrendOption(platform, { heightPx: 400 }), false, 'the grouped trend by platform')
    noRich(countsBarOption(platform, { heightPx: 400 }), false, 'the counts bar by platform')
    noRich(groupedPieOption(platform, { heightPx: 400, form: 'horizontal-bars' }), true, 'the grouped pie\u2019s horizontal bars by platform')
    // the pies and the legend carry no label markup at all
    for (const o of [verdictPieOption({ testrunId: ULID(1), title: 'x', createdAt: 1, counts: counts(5, 3) } as never), countsBarOption(VERDICTS, { form: 'donut' })]) {
      const str = JSON.stringify(o, (_k, v) => (typeof v === 'function' ? '[fn]' : v))
      expect(str).not.toContain('{m_')
    }
  })

  it('pin 9 \u2014 the TV scale: the mark\u2019s box, radius and gap scale with their label\u2019s fontSize (8 \u2192 10, the radius 4 \u2192 5, the gap 4 \u2192 5: the dot stays a circle, the ring a ring), the ring\u2019s stroke is no box (it stays), and the truncation width stays \u2014 at the 120 cap and at a compact slot; a scale of 1 is a no-op', () => {
    const opt = countsBarOption(VERDICT_FIRST, { scheme: 'light', heightPx: 400 }) as Record<string, unknown>
    const before = JSON.stringify(opt, (_k, v) => (typeof v === 'function' ? '[fn]' : v))
    scaleFontSizes(opt, TV_SCALE)
    const leaf = (opt.xAxis as { axisLabel: { width: number; rich: Record<string, Record<string, unknown>> } }).axisLabel
    expect(leaf.rich.m_failed, 'the dot\u2019s box 8 \u2192 10, its radius 4 \u2192 5 (the opus UI review\u2019s F1: a 10 px box with the 8 px box\u2019s radius is a rounded square)').toMatchObject({ width: 10, height: 10, borderRadius: 5 })
    expect(leaf.rich.m_passed, 'every dot\u2019s box, its radius').toMatchObject({ width: 10, height: 10, borderRadius: 5 })
    expect(leaf.rich.m_no_results, 'the ring\u2019s box 8 \u2192 10, its radius').toMatchObject({ width: 10, height: 10, borderRadius: 5 })
    // the radius is the box's half on every mark: the circle (a fill ratio of 0.79) and the ring hold on the wall
    for (const [name, style] of Object.entries(leaf.rich)) {
      if (name === 'm_gap') continue
      expect(style.borderRadius, `${name}: the radius is half the box`).toBe((style.width as number) / 2)
      expect(style.width).toBe(style.height)
    }
    expect(leaf.rich.m_no_results?.borderWidth, 'the ring\u2019s stroke stays (no font beside it scales a stroke)').toBe(1.5)
    expect(leaf.rich.m_gap, 'the gap 4 \u2192 5').toEqual({ width: 5 })
    expect(leaf.width, 'the truncation width stays: the slot does not grow with the TV').toBe(120)
    // the compact tier's measured slot stays too
    const compact = countsBarOption(VERDICT_FIRST, { scheme: 'light', compact: true, widthPx: 320 }) as Record<string, unknown>
    const slot = (compact.xAxis as { axisLabel: { width: number } }).axisLabel.width
    expect(slot).toBeLessThan(120)
    scaleFontSizes(compact, TV_SCALE)
    expect((compact.xAxis as { axisLabel: { width: number; rich: Record<string, Record<string, unknown>> } }).axisLabel.width).toBe(slot)
    expect((compact.xAxis as { axisLabel: { rich: Record<string, Record<string, unknown>> } }).axisLabel.rich.m_failed, 'the compact build scales alike').toMatchObject({ width: 10, height: 10, borderRadius: 5 })
    // the band axis' mark scales alike (the grouped trend, the verdict first); its own width stays
    const grouped = groupedTrendOption(VERDICT_FIRST, { scheme: 'light', heightPx: 400 }) as Record<string, unknown>
    const bandBefore = ((grouped.xAxis as Record<string, unknown>[])[1]!.axisLabel as { width: number }).width
    scaleFontSizes(grouped, TV_SCALE)
    const band = (grouped.xAxis as Record<string, unknown>[])[1]!.axisLabel as { width: number; rich: Record<string, Record<string, unknown>> }
    expect(band.rich.m_failed, 'the band word\u2019s mark: the box and the radius').toMatchObject({ width: 10, height: 10, borderRadius: 5 })
    expect(band.width).toBe(bandBefore)
    // every fontSize the walk finds still scales (the run label's rich styles carry one)
    const trend = verdictTrendOption([
      { testrunId: ULID(1), title: 'Nightly #25', createdAt: 1, counts: counts(8, 2) },
      { testrunId: ULID(2), title: 'Nightly #26', createdAt: 86400001, counts: counts(9, 1) },
    ], { heightPx: 400 }) as Record<string, unknown>
    scaleFontSizes(trend, TV_SCALE)
    const runRich = (trend.xAxis as { axisLabel: { rich: Record<string, { fontSize?: number }> } }).axisLabel.rich
    expect(runRich.t?.fontSize).toBe(15) // 12 \u00d7 1.25
    expect(runRich.d?.fontSize).toBe(15)
    // a scale of 1 is a no-op (the default board)
    const same = countsBarOption(VERDICT_FIRST, { scheme: 'light', heightPx: 400 }) as Record<string, unknown>
    scaleFontSizes(same, 1)
    expect(JSON.stringify(same, (_k, v) => (typeof v === 'function' ? '[fn]' : v))).toBe(before)
  })
})

describe('fix-counts-bar-raw-key: the counts bar keys its columns, series and cells by the RAW values — a value literally reading "no value" and the reserved group are two columns and two series (F-OP-5\'s pin: P1 to P4)', () => {
  // THE DEFECT (improve-dashboards-2's opus UI review, F-OP-5): countsModel
  // keyed the stacked counts bar's level-1 columns, its deeper-level series
  // and its cells by the PRINTED label, and the reserved key (the empty
  // string) and a genuine user value literally reading "no value" print
  // alike: one column of 10 (1 + 9), one series of 5 (1 + 4), the reserved
  // runs unmuted in the genuine value's hue.
  // THE FIX (the change's design 3 and 4): the identity is RAW — a column its
  // raw level-1 value, a series its raw deeper path (the parts joined by NUL;
  // a one-part path keyed as the part itself), a cell the two — and every
  // print a reader meets is the printed label: the axis data, the legend's
  // formatter, the tooltip's lines. THE SERIES' ENGINE NAME IS THE RAW KEY:
  // the vendored legend drops a duplicate NAME and toggles by name, so two
  // series printing alike stay two entries only under two raw names (design
  // 4, fact one); the axis DATA stays printed — the tooltip's heading is the
  // scale's datum, and a raw empty datum would blank it (fact two).
  // THE MUTANTS (design 5, each red here and each restored by the lane): the
  // printed key back at the column key — P1 red, P4's heading green; at the
  // series key — P2 red; a raw axis data — P4's heading red and P1's columns
  // red (the printed labels would still read: the defect hiding from the
  // axis); a printed series name with a raw id (the record's half) — P4's
  // legend red (ONE entry), P2's ids green; the bare fallback back at the
  // forced legend — P4's forced legend red; the tree before the fix — P1, P2
  // and P4 red (P4's heading leg alone green: the heading never broke), P3
  // green.
  const MUTED = '#596463' // the muted neutral (the mock's chartVar answers the fallback)
  const SECONDARY = '#46514f'
  /** the raw key's separator: the deeper levels' values joined by it (`seriesKey` in the builder) */
  const NUL = '\u0000'
  type Counts = NonNullable<CountsBarData['buckets'][number]['counts']>
  const counts = (passed: number, failed: number): Counts => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0 })
  /** P1, first order — the finding's own numbers: the platform reading "no value" at level 1 (one failed run) beside the reserved group (nine), the verdict the series */
  const FIRST: CountsBarData = {
    source: 'runs',
    groupBy: 'PLATFORM,verdict',
    buckets: [
      { key: 'no value · failed', parts: ['no value', 'failed'], testRuns: 1, counts: counts(0, 1) },
      { key: 'linux · passed', parts: ['linux', 'passed'], testRuns: 4, counts: counts(4, 0) },
      { key: ' · failed', parts: ['', 'failed'], testRuns: 9, counts: counts(0, 9) },
    ],
  }
  /** P2, middle order — the finding's own numbers: the env reading "no value" at level 2 (one run) beside the reserved group (four), under the one lifecycle band */
  const MIDDLE: CountsBarData = {
    source: 'runs',
    groupBy: 'lifecycle,env',
    buckets: [
      { key: 'new · no value', parts: ['new', 'no value'], testRuns: 1, counts: counts(0, 1) },
      { key: 'new · ', parts: ['new', ''], testRuns: 4, counts: counts(0, 4) },
    ],
  }
  /** P3, the flat triple — R3's leg (the no value bucket block above), kept whole there, run under each theme here */
  const FLAT_TRIPLE: CountsBarData = { source: 'runs', groupBy: 'PLATFORM', buckets: [{ key: 'no value', testRuns: 5 }, { key: 'linux', testRuns: 4 }, { key: '', testRuns: 6 }] }
  /** P4's legend leg, the finding's own middle order at three levels: the suite reading "no value" at level 2 (one failed run) beside the reserved group (four), the verdict the series' last part (the series are the DEEPER path: two same-printing series need the reserved key below level 1) */
  const SUITE_MIDDLE: CountsBarData = {
    source: 'runs',
    groupBy: 'lifecycle,label.suite,verdict',
    buckets: [
      { key: 'new · no value · failed', parts: ['new', 'no value', 'failed'], testRuns: 1, counts: counts(0, 1) },
      { key: 'new ·  · failed', parts: ['new', '', 'failed'], testRuns: 4, counts: counts(0, 4) },
    ],
  }
  /** P4's heading leg, on the finding's own grouping (`label.suite` at level 1, the verdict the series): the reserved column beside a VALUED one — the print's leg alone (a genuine "no value" beside it is P1's own case: the printed key restored at the column key would merge the two and redden this leg for that reason, where design 5 keeps it green) */
  const HEADING: CountsBarData = {
    source: 'runs',
    groupBy: 'label.suite,verdict',
    buckets: [
      { key: 'linux · failed', parts: ['linux', 'failed'], testRuns: 4, counts: counts(0, 4) },
      { key: ' · failed', parts: ['', 'failed'], testRuns: 9, counts: counts(0, 9) },
    ],
  }
  /** P4's forced-legend leg: ONE deeper path under three levels (at one series renderPlot has no natural block) */
  const ONE_PATH: CountsBarData = { source: 'runs', groupBy: 'lifecycle,env,owner', buckets: [{ key: 'new · prod · alice', parts: ['new', 'prod', 'alice'], testRuns: 3 }] }

  // ── the readers: a cartesian counts option, as the pins read it ──
  type Cell = { value: number; itemStyle?: { color?: string } }
  type Series = { id?: string; name?: string; itemStyle?: { color?: unknown }; data?: unknown[] }
  type Legend = { type?: string; data?: ({ name: string } | string)[]; formatter?: (name: string) => string }
  type Axis = { data?: string[]; axisLabel?: { color?: (v: unknown, i: number) => string } }
  type Opt = { xAxis?: unknown; yAxis?: unknown; series: Series[]; legend?: Legend; tooltip?: { formatter?: (p: unknown) => string } }
  /** the builders answer the loose record: the pins' typed view */
  const of = (o: unknown) => o as Opt
  const FORMS = ['bars', 'horizontal-bars'] as const
  /** the category axis, whichever side it sits on (the counts bar nests no band axis: the plain leaf axis) */
  const axisOf = (o: Opt, form: (typeof FORMS)[number]): Axis => (o[form === 'horizontal-bars' ? 'yAxis' : 'xAxis']) as Axis
  const value = (d: unknown): number => (typeof d === 'number' ? d : ((d as Cell | undefined)?.value ?? 0))
  /** a cell's own colour, else its series' (what the bar paints) */
  const painted = (s: Series, x: number): unknown => (typeof s.data?.[x] === 'object' && s.data?.[x] ? (s.data[x] as Cell).itemStyle?.color : undefined) ?? s.itemStyle?.color
  const legendNames = (l: Legend | undefined): string[] => (l?.data ?? []).map((d) => (typeof d === 'string' ? d : d.name))
  const printed = (l: Legend | undefined): string[] => legendNames(l).map((n) => l?.formatter?.(n) ?? '')

  for (const scheme of ['light', 'dark'] as const) {
    const tall = { scheme, heightPx: 400 } // above the tile budget: the natural legend renders

    it(`P1, first order — three columns printing ['no value', 'linux', 'no value'] and the cells 1 and 9, never one column of 10 (${scheme}; bars and horizontal bars)`, () => {
      for (const form of FORMS) {
        const o = of(countsBarOption(FIRST, { ...tall, form }))
        const what = `${scheme} ${form}`
        expect(axisOf(o, form).data, `${what}: the columns print, duplicates kept, the genuine first and the reserved last`).toEqual(['no value', 'linux', 'no value'])
        const failed = o.series.find((s) => s.name === 'failed')
        const passed = o.series.find((s) => s.name === 'passed')
        expect(failed?.data?.map(value), `${what}: the failed series' cells, 1 and 9 apart`).toEqual([1, 0, 9])
        expect(passed?.data?.map(value), `${what}: the passed series' cells`).toEqual([0, 4, 0])
      }
    })

    it(`P1, first order — the genuine column's mark in the verdict's status hue and its label unmuted (${scheme}; bars and horizontal bars)`, async () => {
      const { CHART_STATUS_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      for (const form of FORMS) {
        const o = of(countsBarOption(FIRST, { ...tall, form }))
        const what = `${scheme} ${form}`
        expect(axisOf(o, form).axisLabel?.color?.('no value', 0), `${what}: the genuine column's label unmuted`).toBe(SECONDARY)
        expect(painted(o.series.find((s) => s.name === 'failed')!, 0), `${what}: the genuine failed mark in failed's hue`).toBe(pal.failed)
        expect(painted(o.series.find((s) => s.name === 'passed')!, 0), `${what}: the passed series over the genuine column in passed's hue`).toBe(pal.passed)
      }
      // the scheme is an input: the two schemes' hues differ (dark never reads light)
      expect(CHART_STATUS_PALETTE.light.failed).not.toBe(CHART_STATUS_PALETTE.dark.failed)
    })

    it(`P1, first order — the reserved column's mark the muted neutral and its label muted (${scheme}; bars and horizontal bars)`, () => {
      for (const form of FORMS) {
        const o = of(countsBarOption(FIRST, { ...tall, form }))
        const what = `${scheme} ${form}`
        expect(axisOf(o, form).axisLabel?.color?.('no value', 2), `${what}: the reserved column's label muted`).toBe(MUTED)
        for (const s of o.series) expect(painted(s, 2), `${what}: ${s.name} over the reserved column`).toBe(MUTED)
      }
    })

    it(`P2, middle order — two series printing the same label: the genuine in its ramp hue, the reserved the muted neutral; the values 1 and 4, never one series of 5 (${scheme}; bars and horizontal bars)`, async () => {
      const { CATEGORICAL_PALETTE } = await import('@/styles/statusPalette')
      const ramp = CATEGORICAL_PALETTE[scheme]
      for (const form of FORMS) {
        const o = of(countsBarOption(MIDDLE, { ...tall, form }))
        const what = `${scheme} ${form}`
        expect(o.series.map((s) => s.name), `${what}: two series, keyed by the RAW one-part paths`).toEqual(['no value', ''])
        expect(o.series.map((s) => o.legend?.formatter?.(s.name ?? '')), `${what}: both printing the same label`).toEqual(['no value', 'no value'])
        expect(o.series.map((s) => s.itemStyle?.color), `${what}: the genuine in the ramp's first hue, the reserved muted`).toEqual([ramp[0], MUTED])
        expect(o.series.map((s) => s.data?.map(value)), `${what}: the cells apart`).toEqual([[1], [4]])
      }
    })

    it(`P2, middle order — two distinct ids (${scheme}; bars and horizontal bars)`, () => {
      for (const form of FORMS) {
        const o = of(countsBarOption(MIDDLE, { ...tall, form }))
        expect(o.series.map((s) => s.id), `${scheme} ${form}: each series' id is its raw key's`).toEqual(['s:no value', 's:'])
      }
    })

    it(`P2, middle order — two legend entries, both printing "no value", the reserved entry's swatch the muted neutral (${scheme}; bars and horizontal bars)`, () => {
      for (const form of FORMS) {
        const o = of(countsBarOption(MIDDLE, { ...tall, form }))
        const what = `${scheme} ${form}`
        expect(legendNames(o.legend), `${what}: the data is the two raw keys`).toEqual(['no value', ''])
        expect(printed(o.legend), `${what}: both print "no value"`).toEqual(['no value', 'no value'])
        expect(o.series.find((s) => s.name === '')?.itemStyle?.color, `${what}: the reserved entry's series colour is its swatch`).toBe(MUTED)
        expect(o.legend?.type, `${what}: a scroll legend (a plain one reads the reserved '' as a line break)`).toBe('scroll')
      }
    })

    it(`P3, the flat triple — three categories, the genuine unmuted at its index, the reserved muted at its (${scheme}; R3's leg, kept whole)`, () => {
      const o = of(countsBarOption(FLAT_TRIPLE, { scheme }))
      const axis = axisOf(o, 'bars')
      expect(axis.data, 'engine order kept, never forced last').toEqual(['no value', 'linux', 'no value'])
      expect(axis.axisLabel?.color?.('no value', 0), 'the genuine value unmuted').not.toBe(MUTED)
      expect(axis.axisLabel?.color?.('no value', 2), 'the reserved key muted').toBe(MUTED)
      expect(painted(o.series[0]!, 0), 'the genuine mark keeps its colour').not.toBe(MUTED)
      expect(painted(o.series[0]!, 2), 'the reserved mark mutes').toBe(MUTED)
    })

    it(`P4, three levels — the legend: its data the two raw deeper paths, its formatter printing both "no value · failed", the reserved entry's series the muted neutral (${scheme}; bars and horizontal bars)`, async () => {
      const { CHART_STATUS_PALETTE } = await import('@/styles/statusPalette')
      const pal = CHART_STATUS_PALETTE[scheme]
      const genuine = ['no value', 'failed'].join(NUL)
      const reserved = ['', 'failed'].join(NUL)
      for (const form of FORMS) {
        const o = of(countsBarOption(SUITE_MIDDLE, { ...tall, form }))
        const what = `${scheme} ${form}`
        expect(legendNames(o.legend), `${what}: the data is the two raw deeper paths`).toEqual([genuine, reserved])
        expect(printed(o.legend), `${what}: both print the same label`).toEqual(['no value · failed', 'no value · failed'])
        expect(o.series.map((s) => s.itemStyle?.color), `${what}: the genuine series in the verdict's hue, the reserved muted`).toEqual([pal.failed, MUTED])
        expect(legendNames(o.legend), `${what}: each entry names its series (the engine binds an entry by name)`).toEqual(o.series.map((s) => s.name))
      }
    })

    it(`P4, three levels — AS THE ENGINE DRAWS IT: two legend texts, both "no value · failed" (${scheme})`, () => {
      // design 4, fact one: the vendored legend removes a duplicate NAME, so two
      // series printing one label are ONE entry whatever their ids — the pin
      // above reads the option; this reads the canvas through the SSR harness
      // (the axis-mark pins', defined above). Before the fix the two merged
      // into ONE series, and a single-series plot wears no legend: nothing drawn
      const d = draw(countsBarOption(SUITE_MIDDLE, tall), 480, 240)
      const texts = d.drawn.filter((e) => e.type === 'tspan' && e.text).map((e) => e.text)
      expect(texts.filter((t) => t === 'no value · failed'), `${scheme}: two entries, each printing the label`).toHaveLength(2)
    })

    it(`P4, three levels — the tooltip's lines print the raw names through the same print (${scheme}; bars and horizontal bars)`, () => {
      for (const form of FORMS) {
        const o = of(countsBarOption(SUITE_MIDDLE, { ...tall, form }))
        const what = `${scheme} ${form}`
        // the axis trigger's params as the engine builds them: the raw series names
        const params = o.series.map((s, i) => ({ seriesName: s.name, value: value(s.data?.[0]), marker: `{m${i}|}`, axisValueLabel: 'new' }))
        expect(o.tooltip?.formatter?.(params), `${what}: two lines, each naming its series in print`).toBe('new\n{m0|}no value · failed: 1 test run\n{m1|}no value · failed: 4 test runs')
      }
    })

    it(`P4, first order — the heading: the axis data reads "no value" at the reserved column, never the raw key, and the tooltip heads with that datum (${scheme}; bars and horizontal bars)`, () => {
      for (const form of FORMS) {
        const o = of(countsBarOption(HEADING, { ...tall, form }))
        const what = `${scheme} ${form}`
        const axis = axisOf(o, form)
        expect(axis.data, `${what}: the columns print, the reserved last`).toEqual(['linux', 'no value'])
        expect(axis.data?.[1], `${what}: the reserved column's datum prints`).toBe('no value')
        expect(axis.data, `${what}: no raw key on the axis (design 4, fact two: the tooltip's heading is the scale's own datum)`).not.toContain('')
        // the axis trigger as the engine builds it: the heading is the datum at the ordinal
        const datum = axis.data?.[1]
        const params = o.series.map((s, i) => ({ seriesName: s.name, value: value(s.data?.[1]), marker: `{m${i}|}`, axisValueLabel: datum }))
        expect(o.tooltip?.formatter?.(params), `${what}: the heading reads "no value"`).toMatch(/^no value\n/)
      }
    })

    it(`P4 — the forced legend at one series is the counts block renderPlot composes: its data the raw name, its formatter printing "prod · alice"; the flat counts bar's forced legend prints "test runs" (${scheme})`, () => {
      const o = of(countsBarOption(ONE_PATH, { scheme, display: { legend: 'show' } }))
      expect(legendNames(o.legend), `${scheme}: the data is the series' raw key`).toEqual([['prod', 'alice'].join(NUL)])
      expect(printed(o.legend), `${scheme}: printed, never the key`).toEqual(['prod · alice'])
      expect(o.legend?.type, `${scheme}: a scroll legend, the pie's shape (a plain one reads a raw '' as a line break)`).toBe('scroll')
      expect(legendNames(o.legend), `${scheme}: the entry names its series`).toEqual(o.series.map((s) => s.name))
      // the flat counts bar's forced legend, as today
      const flat = of(countsBarOption({ source: 'runs', groupBy: 'PLATFORM', buckets: [{ key: 'linux', testRuns: 5 }] }, { scheme, display: { legend: 'show' } }))
      expect(printed(flat.legend), `${scheme}: the flat counts bar's forced legend prints "test runs"`).toEqual(['test runs'])
    })
  }
})
