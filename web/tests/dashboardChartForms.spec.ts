/**
 * The chart forms in the option builders (improve-dashboards design 3
 * and 4; the pins of design 8): every form of the table (pins 2, 3),
 * the nested axis under levels (the client half of pin 10), stable
 * series ids (pin 21), the neighbour label law (pin 17) and the KPI's
 * as-of line (pin 18). Pure builders — no chart runtime.
 *
 * IMPROVE-DASHBOARDS-2 (design 10's numbering): pin 15 (statusColor reads
 * the scheme), pin 16 (every status legend's swatch 12 by 12), pins 17
 * and 18 again (the neighbour law's ONE-OUTLIER GUARD and its limits),
 * pin 22's table half and pin 23 (the table's verdict cells and the
 * compact key's parent line), pin 24 (the KPI's as-of line, which
 * reverses the old pin 18).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import {
  LEGEND_MARK,
  LINE_SYMBOLS,
  TILE_MAX_H,
  neighbourLabels,
  kpiDisplay,
  groupedQualityOption,
  statusColor,
  runLabels,
  countsBarOption,
  groupedPieOption,
  groupedTrendOption,
  metricLineOption,
  qualityStackOption,
  verdictTrendOption,
  verdictPieOption,
  widgetTable,
} from '@/lib/dashboardCharts'
import { absTime, relTime } from '@/lib/format'
import { CHART_STATUS_PALETTE } from '@/styles/statusPalette'
import { shortId } from '@/lib/entityId'
import type { CountsBarData, QualityPoint, TrendPoint, Widget } from '@/api/types'
import { groupValueStatus } from '@/lib/groupDims'

// THE MOUNTED RENDERER (improve-stacked-bars-axis-mark pin 5's DOM half): the
// mocks the other mounted specs carry — the builder pins above stay pure
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
const WidgetRenderer = (await import('@/components/dashboards/WidgetRenderer.vue')).default

const counts = (passed: number, failed: number) => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0, knownFails: 0, newFails: failed })

const POINTS: TrendPoint[] = [
  { testrunId: 'run_01M8YRG0X4TY4E9GTN1077W9A8', title: 'Nightly #1', createdAt: new Date('2026-11-01T10:00:00Z').getTime(), counts: counts(5, 1) },
  { testrunId: 'run_01M8YRBDFBP1KS0EC7TR95JGDP', title: 'Nightly #2', createdAt: new Date('2026-11-02T10:00:00Z').getTime(), counts: counts(2, 4) },
  { testrunId: 'run_01M8YR6RS7ANNAEEA5074DJX13', title: 'Nightly #3', createdAt: new Date('2026-11-03T10:00:00Z').getTime(), counts: counts(0, 0) },
]

type Series = { id?: string; name?: string; type: string; stack?: string; step?: string; areaStyle?: unknown; symbol?: string; showSymbol?: boolean; universalTransition?: boolean; data: unknown[]; markLine?: { data: { xAxis?: number }[] } }
type Option = { series: Series[]; xAxis: unknown; yAxis: unknown; legend?: { data?: { icon?: string }[] }; animationDurationUpdate: number }
const of = (o: unknown) => o as Option
const val = (d: unknown): number => (typeof d === 'number' ? d : ((d as { value: number })?.value ?? 0))

describe('the default forms are the shapes every earlier call relied on', () => {
  it('a verdict trend stacks bars; a counts bar is one series', () => {
    const trend = of(verdictTrendOption(POINTS))
    expect(trend.series.map((s) => s.type)).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])
    expect(trend.series.every((s) => s.stack === 'verdicts')).toBe(true)
    expect(of(qualityStackOption(POINTS as unknown as QualityPoint[])).series.every((s) => s.stack === 'quality')).toBe(true)
    const data: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3 }] }
    expect(of(countsBarOption(data)).series).toHaveLength(1)
  })
})

describe('pin 2 — lines, area, steps, 100% stacked', () => {
  it('lines: line series with NO stack', () => {
    const lines = of(verdictTrendOption(POINTS, { form: 'lines' }))
    expect(lines.series.every((s) => s.type === 'line')).toBe(true)
    expect(lines.series.every((s) => s.stack === undefined)).toBe(true)
  })

  it('area: areaStyle on every series and ONE stack', () => {
    const area = of(verdictTrendOption(POINTS, { form: 'area' }))
    expect(area.series.every((s) => !!s.areaStyle)).toBe(true)
    expect(new Set(area.series.map((s) => s.stack)).size).toBe(1)
    expect(area.series[0]!.stack).toBeTruthy()
  })

  it('steps: step = end', () => {
    expect(of(verdictTrendOption(POINTS, { form: 'steps' })).series.every((s) => s.step === 'end')).toBe(true)
  })

  it('percent: every x position sums to 100 (within 0.01), whatever its total — and a zero row stays zero', () => {
    const percent = of(verdictTrendOption(POINTS, { form: 'percent' }))
    for (let x = 0; x < POINTS.length; x++) {
      const sum = percent.series.reduce((a, s) => a + val(s.data[x]), 0)
      if (x === 2) expect(sum).toBe(0) // a run with no results normalises to nothing
      else expect(Math.abs(sum - 100)).toBeLessThan(0.01)
    }
    // the axis speaks percent
    const y = percent.yAxis as { max?: number; axisLabel?: { formatter?: string } }
    expect(y.max).toBe(100)
    expect(y.axisLabel?.formatter).toBe('{value}%')
  })

  it('horizontal bars swap the axes', () => {
    const h = of(verdictTrendOption(POINTS, { form: 'horizontal-bars' }))
    expect((h.xAxis as { type: string }).type).toBe('value')
    expect((h.yAxis as { type: string; data: string[] }).type).toBe('category')
    expect((h.yAxis as { data: string[] }).data).toEqual(['Nightly #1', 'Nightly #2', 'Nightly #3'])
  })
})

describe('pin 3 — the line forms give each series a DISTINCT, always-shown symbol', () => {
  it('lines, steps and area wear triangle, diamond, circle, rect, pin — in series order', () => {
    for (const form of ['lines', 'steps', 'area'] as const) {
      const o = of(verdictTrendOption(POINTS, { form }))
      expect(o.series.map((s) => s.symbol)).toEqual([...LINE_SYMBOLS])
      expect(o.series.every((s) => s.showSymbol === true)).toBe(true)
      // the legend prints each series' own symbol
      expect(o.legend?.data?.map((d) => d.icon)).toEqual([...LINE_SYMBOLS])
    }
  })

  it('a metric family with more than five groups repeats the symbols in order', () => {
    const data = { series: Array.from({ length: 7 }, (_, i) => ({ group: `g${i}`, points: [{ capturedAt: 1, value: i }] })) }
    const o = of(metricLineOption(data))
    expect(o.series.map((s) => s.symbol)).toEqual(['triangle', 'diamond', 'circle', 'rect', 'pin', 'triangle', 'diamond'])
  })

  it('the metric line’s other forms', () => {
    const data = { series: [{ group: 'a', points: [{ capturedAt: 1, value: 2 }] }] }
    expect(of(metricLineOption(data, { form: 'steps' })).series[0]!.step).toBe('end')
    expect(of(metricLineOption(data, { form: 'bars' })).series[0]!.type).toBe('bar')
    expect(!!of(metricLineOption(data, { form: 'area' })).series[0]!.areaStyle).toBe(true)
    expect(of(metricLineOption(data)).series[0]!.type).toBe('line')
  })
})

describe('pin 21 — a switch keeps the series ids (the morph), with UniversalTransition on', () => {
  it('the same logical series wears the same id in every form', () => {
    const ids = (form: 'bars' | 'lines' | 'percent' | 'horizontal-bars' | 'steps' | 'area') => of(verdictTrendOption(POINTS, { form })).series.map((s) => s.id)
    expect(ids('bars')).toEqual(ids('lines'))
    expect(ids('bars')).toEqual(ids('percent'))
    expect(ids('bars')).toEqual(ids('horizontal-bars'))
    expect(ids('bars')).toEqual(ids('steps'))
    expect(ids('bars')).toEqual(ids('area'))
    expect(ids('bars')).toEqual(['s:failed', 's:broken', 's:passed', 's:skipped', 's:unknown'])
    for (const form of ['bars', 'lines', 'percent', 'horizontal-bars'] as const) {
      expect(of(verdictTrendOption(POINTS, { form })).series.every((s) => s.universalTransition === true)).toBe(true)
    }
  })

  it('a donut and the bars of one counts answer share the series id; the update duration is chartAnim’s', () => {
    const data: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3 }, { key: 'passed', testRuns: 5 }] }
    const pie = of(countsBarOption(data, { form: 'donut' })).series[0]!
    const bars = of(countsBarOption(data)).series[0]!
    expect(pie.type).toBe('pie')
    expect(pie.id).toBe(bars.id)
    expect(pie.universalTransition).toBe(true)
    expect(of(verdictTrendOption(POINTS)).animationDurationUpdate).toBe(200)
  })
})

const LEVELED: CountsBarData = {
  source: 'runs',
  groupBy: 'verdict,external_ref',
  // the server answers by size, so the bands interleave: failed(3) … passed(2) … failed(1) … passed(1)
  buckets: [
    { key: 'failed · huge-4000-01', parts: ['failed', 'huge-4000-01'], testRuns: 3, counts: counts(0, 3) },
    { key: 'passed · huge-4000-02', parts: ['passed', 'huge-4000-02'], testRuns: 2, counts: counts(2, 0) },
    { key: 'failed · huge-4000-03', parts: ['failed', 'huge-4000-03'], testRuns: 1, counts: counts(0, 1) },
    { key: 'passed · huge-4000-04', parts: ['passed', 'huge-4000-04'], testRuns: 1, counts: counts(1, 0) },
  ],
}

describe('the group axis under levels (design 1; the client half of pin 10)', () => {
  it('nests: the leaves regroup by level-1 band in level 1’s order, the band labels at their centre', () => {
    const o = of(groupedTrendOption(LEVELED))
    expect(Array.isArray(o.xAxis)).toBe(true)
    const [leaf, band] = o.xAxis as [{ data: string[] }, { axisLabel: { formatter: (v: unknown, i: number) => string; color: string; fontWeight: number } }]
    // failed's two leaves first (its largest leaf is the page's largest), then passed's two
    expect(leaf.data).toEqual(['huge-4000-01', 'huge-4000-03', 'huge-4000-02', 'huge-4000-04'])
    // a verdict band's word is MARKUP since improve-stacked-bars-axis-mark (the
    // house's dot before it): the pin reads the bare word, the mark's own pins
    // sit in dashboardCharts.spec.ts
    const bare = (s: string): string => s.replace(/\{[a-zA-Z0-9_]+\|[^}]*\}/g, '')
    const label = (i: number) => bare(band.axisLabel.formatter('x', i))
    expect([label(0), label(1), label(2), label(3)]).toEqual(['failed', '', 'passed', ''])
    expect(band.axisLabel.fontWeight).toBe(600)
    expect(String(band.axisLabel.color)).toBeTruthy()
    // the series follow the regrouped order
    expect(o.series[0]!.data.map(val)).toEqual([3, 1, 0, 0])
  })

  it('F4 — a 1px --color-border-subtle rule sits at every band boundary: the band axis’s own splitLine names the band starts (a markLine at a raw ordinal landed mid-bar — the UI review)', () => {
    const o = of(groupedTrendOption(LEVELED))
    type Band = { splitLine: { show: boolean; interval: (i: number, label?: unknown) => boolean; lineStyle: { width: number; color: string } } }
    const band = (o.xAxis as [unknown, Band])[1]
    expect(band.splitLine.show).toBe(true)
    // the one band start in LEVELED is the leaf index 2 ("passed" after "failed")
    expect([0, 1, 2, 3].map((i) => band.splitLine.interval(i, 'x'))).toEqual([false, false, true, false])
    expect(band.splitLine.lineStyle.width).toBe(1)
    expect(band.splitLine.lineStyle.color).toBeTruthy()
    // no series carries a markLine any more
    expect(o.series.every((s) => (s as { markLine?: unknown }).markLine === undefined)).toBe(true)
    // a flat answer draws no rules and keeps one category axis
    const flat = of(groupedTrendOption({ ...LEVELED, groupBy: 'verdict', buckets: LEVELED.buckets.map((b) => ({ key: b.parts![0]!, testRuns: b.testRuns, counts: b.counts })) }))
    expect(Array.isArray(flat.xAxis)).toBe(false)
  })

  it('a counts bar takes level 2 as SERIES (stacked, categorical hues) over level 1', () => {
    const o = of(countsBarOption(LEVELED))
    expect((o.xAxis as { data: string[] }).data).toEqual(['failed', 'passed'])
    // series order follows the band-regrouped answer: failed's leaves, then passed's
    expect(o.series.map((s) => s.name)).toEqual(['huge-4000-01', 'huge-4000-03', 'huge-4000-02', 'huge-4000-04'])
    expect(o.series.map((s) => s.stack)).toEqual(['counts', 'counts', 'counts', 'counts'])
    expect(new Set(o.series.map((s) => (s as { itemStyle?: { color: string } }).itemStyle?.color)).size).toBe(4)
    expect(o.series.map((s) => s.data.map(val))).toEqual([[3, 0], [1, 0], [0, 2], [0, 1]])
  })

  it('a verdict pie as horizontal bars: one bar per status in its own status hue', () => {
    const o = of(verdictPieOption({ testrunId: 'r', title: 'Latest', createdAt: 1, counts: counts(3, 1) }, { form: 'horizontal-bars', scheme: 'light' }))
    expect(o.series[0]!.type).toBe('bar')
    expect(o.series[0]!.data.map(val)).toEqual([1, 0, 3, 0, 0])
    const colors = o.series[0]!.data.map((d) => (d as { itemStyle: { color: string } }).itemStyle.color)
    expect(new Set(colors).size).toBe(5) // every status in its own hue, a zero bar included
    expect(colors[0]).toBe(CHART_STATUS_PALETTE.light.failed)
    expect(colors[2]).toBe(CHART_STATUS_PALETTE.light.passed)
    // the donut stays the default
    expect(of(verdictPieOption({ testrunId: 'r', title: 'Latest', createdAt: 1, counts: counts(3, 1) })).series[0]!.type).toBe('pie')
  })

  it('a grouped pie keeps one slice per bucket; its horizontal bars nest like a trend', () => {
    const pie = of(countsBarOption({ ...LEVELED, groupBy: 'verdict' }, { form: 'donut' }))
    expect(pie.series[0]!.type).toBe('pie')
    const h = of(groupedTrendOption(LEVELED, { form: 'horizontal-bars' }))
    expect((h.xAxis as { type: string }).type).toBe('value')
    // horizontal bars: the band axis is the second y axis, its splitLine the same rule
    const bandAxis = (h.yAxis as [unknown, { splitLine: { show: boolean; interval: (i: number, label?: unknown) => boolean } }])[1]
    expect(bandAxis.splitLine.show).toBe(true)
    expect([0, 1, 2, 3].map((i) => bandAxis.splitLine.interval(i, 'x'))).toEqual([false, false, true, false])
  })
})

describe('pin 15 — statusColor reads the scheme the chart renders in (design 4)', () => {
  it("statusColor('failed', 'light') is #b50f21 and ('failed', 'dark') is #ffaca5: one map for both themes is refused", () => {
    expect(statusColor('failed', 'light')).toBe('#b50f21')
    expect(statusColor('failed', 'dark')).toBe('#ffaca5')
    // the quiet statuses follow their scheme too (the dark map is re-stepped)
    expect(statusColor('broken', 'dark')).toBe('#ad5b55')
    expect(statusColor('passed', 'dark')).toBe('#31bd58')
    expect(statusColor('skipped', 'dark')).toBe('#677281')
    expect(statusColor('unknown', 'dark')).toBe('#b367d2')
    // unstable stays the chart amber in both
    expect(statusColor('unstable', 'light')).toBe('#f59e0b')
    expect(statusColor('unstable', 'dark')).toBe('#f59e0b')
    // an unknown key falls back, never throws
    expect(statusColor('nope', 'light')).toBe('#999')
  })

  it('every builder paints its context\u2019s scheme: the trend, the grouped trend, the pie, the quality stack and its grouped twin', () => {
    const run = { testrunId: 'r', title: 'Latest', createdAt: 1, counts: counts(3, 1) }
    const seriesColor = (o: unknown, name: string): string | undefined =>
      (of(o).series as unknown as { name: string; itemStyle?: { color?: string } }[]).find((x) => x.name === name)?.itemStyle?.color
    for (const [scheme, hex] of [['light', '#b50f21'], ['dark', '#ffaca5']] as const) {
      expect(seriesColor(verdictTrendOption(POINTS, { scheme }), 'failed'), `trend ${scheme}`).toBe(hex)
      expect(seriesColor(groupedTrendOption(LEVELED, { scheme }), 'failed'), `grouped trend ${scheme}`).toBe(hex)
      // the pie: one slice (or bar) per status, the first failed's (stack order)
      const slice = of(verdictPieOption(run, { scheme })).series[0]!.data[0] as { itemStyle: { color: string } }
      expect(slice.itemStyle.color, `pie ${scheme}`).toBe(hex)
      const bar = of(verdictPieOption(run, { scheme, form: 'horizontal-bars' })).series[0]!.data[0] as { itemStyle: { color: string } }
      expect(bar.itemStyle.color, `pie bars ${scheme}`).toBe(hex)
      // the quality stack: new fails wear failed's fill, known fails skipped's
      expect(seriesColor(qualityStackOption(POINTS as unknown as QualityPoint[], { scheme }), 'new fails'), `quality ${scheme}`).toBe(hex)
      expect(seriesColor(qualityStackOption(POINTS as unknown as QualityPoint[], { scheme }), 'known fails'), `quality known ${scheme}`).toBe(scheme === 'light' ? '#c3cbd4' : '#677281')
      expect(seriesColor(groupedQualityOption(LEVELED, { scheme }), 'new fails'), `grouped quality ${scheme}`).toBe(hex)
    }
  })
})

describe('pin 16 — every status legend\u2019s swatch is a 12px mark (R3.3)', () => {
  type Legend = { itemWidth?: number; itemHeight?: number; icon?: string; data?: { icon?: string }[] }
  const legend = (o: unknown): Legend | undefined => of(o).legend as Legend | undefined
  const tall = { heightPx: 400 } // above the tile budget: the natural legend renders
  const run = { testrunId: 'r', title: 'Latest', createdAt: 1, counts: counts(3, 1) }
  const marks: [string, unknown][] = [
    ['verdict trend, bars', verdictTrendOption(POINTS, tall)],
    ['verdict trend, lines', verdictTrendOption(POINTS, { ...tall, form: 'lines' })],
    ['verdict trend, area', verdictTrendOption(POINTS, { ...tall, form: 'area' })],
    ['verdict trend, steps', verdictTrendOption(POINTS, { ...tall, form: 'steps' })],
    ['verdict trend, 100%', verdictTrendOption(POINTS, { ...tall, form: 'percent' })],
    ['verdict trend, horizontal bars', verdictTrendOption(POINTS, { ...tall, form: 'horizontal-bars' })],
    ['quality stack', qualityStackOption(POINTS as unknown as QualityPoint[], tall)],
    ['grouped trend', groupedTrendOption(LEVELED, tall)],
    ['grouped quality stack', groupedQualityOption(LEVELED, tall)],
    ['verdict pie (the donut)', verdictPieOption(run, tall)],
    // a single-series plot has no natural legend: a forced show takes the block's own fallback
    ['verdict pie as horizontal bars, forced show', verdictPieOption(run, { ...tall, form: 'horizontal-bars', display: { legend: 'show' } })],
    ['grouped pie (two rings)', groupedPieOption(LEVELED, tall)],
    ['grouped pie as horizontal bars, forced show', groupedPieOption(LEVELED, { ...tall, form: 'horizontal-bars', display: { legend: 'show' } })],
    ['counts bar under levels', countsBarOption(LEVELED, tall)],
    ['counts bar as a donut', countsBarOption(LEVELED, { ...tall, form: 'donut' })],
    // a forced show under the tile budget takes the legend block's own fallback
    ['forced show under the tile budget', verdictTrendOption(POINTS, { display: { legend: 'show' } })],
    ['forced show on a pie under the tile budget', verdictPieOption(run, { display: { legend: 'show' } })],
  ]

  it('itemWidth and itemHeight both 12 on every status chart\u2019s legend — never an 8px dot', () => {
    expect(LEGEND_MARK).toBe(12)
    for (const [name, o] of marks) {
      const l = legend(o)
      expect(l, name).toBeTruthy()
      expect(l!.itemWidth, `${name}: itemWidth`).toBe(12)
      expect(l!.itemHeight, `${name}: itemHeight`).toBe(12)
    }
  })

  it('the line forms keep their symbols in the 12px box; the bar and pie forms a circle', () => {
    const lines = legend(verdictTrendOption(POINTS, { ...tall, form: 'lines' }))!
    expect(lines.itemWidth).toBe(12)
    expect(lines.data!.map((d) => d.icon)).toEqual([...LINE_SYMBOLS])
    expect(legend(verdictTrendOption(POINTS, tall))!.icon).toBe('circle')
    expect(legend(verdictPieOption(run, tall))!.icon).toBe('circle')
  })
})

describe('the legend (found by eyes on the evidence sheets)', () => {
  it('a single-series plot wears no natural legend (the counts bar as before this change); a forced show still wins', () => {
    const data: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3 }] }
    expect(of(countsBarOption(data)).legend).toBeUndefined()
    expect(of(countsBarOption(data, { heightPx: 400 })).legend).toBeUndefined()
    expect(of(countsBarOption(data, { display: { legend: 'show' } })).legend).toBeTruthy()
    // two series (a counts bar under two levels) keep theirs
    const two = of(countsBarOption({ ...data, groupBy: 'verdict,external_ref', buckets: [
      { key: 'failed · a', parts: ['failed', 'a'], testRuns: 3 }, { key: 'failed · b', parts: ['failed', 'b'], testRuns: 2 },
    ] }))
    expect(two.legend).toBeTruthy()
  })

  it('M1 — a counts bar under a grouping takes the pie’s bound: ONE scroll row through legendBlock, and a built, confined tooltip naming every segment’s series', () => {
    type Legend = { type?: string; top?: number }
    type Tooltip = { trigger: string; renderMode?: string; confine?: boolean; formatter?: (p: unknown) => string }
    type O = Option & { legend?: Legend; tooltip?: Tooltip }
    const cast = (o: unknown) => o as O
    for (const form of ['bars', 'horizontal-bars'] as const) {
      const o = cast(countsBarOption(LEVELED, { form, heightPx: 400 }))
      // the bound: one scroll row at the top (twelve leaves once wrapped into twelve rows over the bars)
      expect(o.legend?.type).toBe('scroll')
      expect(o.legend?.top).toBe(0)
      // still THE BLOCK's: hide drops it, Auto drops it under the tile budget, a forced show keeps it
      expect(cast(countsBarOption(LEVELED, { form, display: { legend: 'hide' } })).legend).toBeUndefined()
      expect(cast(countsBarOption(LEVELED, { form, heightPx: TILE_MAX_H - 1 })).legend).toBeUndefined()
      expect(cast(countsBarOption(LEVELED, { form, heightPx: TILE_MAX_H - 1, display: { legend: 'show' } })).legend?.type).toBe('scroll')
      // the tooltip: richText and confined; the category over its segments in stack order, each
      // with its colour marker and the house count; a series with no segment there is not listed
      const tt = cast(countsBarOption(LEVELED, { form })).tooltip!
      expect([tt.trigger, tt.renderMode, tt.confine]).toEqual(['axis', 'richText', true])
      const p = (seriesName: string, value: number, marker = '') => ({ seriesName, value, marker, axisValueLabel: 'failed' })
      expect(tt.formatter!([p('huge-4000-01', 3, '{m0|}'), p('huge-4000-02', 0), p('huge-4000-03', 1, '{m1|}'), p('huge-4000-04', 0)])).toBe('failed\n{m0|}huge-4000-01: 3 test runs\n{m1|}huge-4000-03: 1 test run')
      // ONE segment of many still names its series (the legend pages: the marker alone names nothing)
      expect(tt.formatter!([p('huge-4000-01', 3, '{m0|}'), p('huge-4000-02', 0)])).toBe('failed\n{m0|}huge-4000-01: 3 test runs')
    }
    // a single-series counts bar: no natural legend (as before), the count alone; results say results
    const flat: CountsBarData = { source: 'results', groupBy: 'verdict', buckets: [{ key: 'failed', results: 3 }] }
    expect(cast(countsBarOption(flat)).legend).toBeUndefined()
    expect(cast(countsBarOption(flat, { form: 'horizontal-bars' })).tooltip!.formatter!([{ seriesName: 'results', value: [3], marker: '{m0|}', axisValueLabel: 'failed' }])).toBe('failed\n{m0|}3 results')
    // the other families keep their own block: the status stacks page nothing
    expect(cast(verdictTrendOption(POINTS, { heightPx: 400 })).legend?.type).toBeUndefined()
    expect(cast(qualityStackOption(POINTS as unknown as QualityPoint[], { heightPx: 400 })).legend?.type).toBeUndefined()
  })
})

describe('the percent form speaks in shares (fix-a11y-leftovers P3)', () => {
  type PTooltip = { trigger?: string; formatter?: (p: unknown) => string; valueFormatter?: (v: unknown) => string }
  const tipOf = (o: unknown) => (o as { tooltip: PTooltip }).tooltip

  it('a leveled counts bar at 11 and 109 prints "9.2%" and "90.8%", never the quotient as a count', () => {
    const data: CountsBarData = {
      source: 'runs',
      groupBy: 'verdict,external_ref',
      buckets: [
        { key: 'failed · a', parts: ['failed', 'a'], testRuns: 11, counts: counts(0, 11) },
        { key: 'failed · b', parts: ['failed', 'b'], testRuns: 109, counts: counts(0, 109) },
      ],
    }
    const o = of(countsBarOption(data, { form: 'percent' }))
    // the shares ride the series data (renderPlot normalises per category)
    const shares = o.series.map((s) => val(s.data[0]))
    expect(shares[0]).toBeCloseTo(9.1666, 3)
    const tt = tipOf(o)
    const params = o.series.map((s, i) => ({ seriesName: s.name, value: shares[i], marker: `{m${i}|}`, axisValueLabel: 'failed' }))
    expect(tt.formatter!(params)).toBe('failed\n{m0|}a: 9.2%\n{m1|}b: 90.8%')
    // a single series: the share alone, the count never
    expect(tt.formatter!([{ seriesName: 'a', value: 50, marker: '{m0|}', axisValueLabel: 'failed' }])).toBe('failed\n{m0|}50%')
    // the stacked bars form keeps its count line
    const bars = tipOf(countsBarOption(data))
    expect(bars.formatter!([{ seriesName: 'a', value: 11, marker: '{m0|}', axisValueLabel: 'failed' }, { seriesName: 'b', value: 109, marker: '{m1|}', axisValueLabel: 'failed' }])).toBe('failed\n{m0|}a: 11 test runs\n{m1|}b: 109 test runs')
  })

  it('the verdict trend in percent form carries a valueFormatter ("16.7%", "50%"); the stacked bars carry none', () => {
    const pts: TrendPoint[] = [POINTS[0]!, { ...POINTS[1]!, counts: counts(3, 3) }]
    const tt = tipOf(verdictTrendOption(pts, { form: 'percent' }))
    expect(tt.trigger).toBe('axis')
    expect(tt.valueFormatter, 'the percent trend formats its values').toBeTypeOf('function')
    expect(tt.valueFormatter!((1 / 6) * 100)).toBe('16.7%')
    expect(tt.valueFormatter!(50)).toBe('50%')
    expect(tipOf(verdictTrendOption(pts)).valueFormatter, 'the stacked bars form prints counts').toBeUndefined()
  })
})

describe('the horizontal bars tooltip is the vertical bars\' (fix-a11y-leftovers P7: pinned, never fixed)', () => {
  type T = { trigger?: string; renderMode?: string; confine?: boolean; axisPointer?: unknown; formatter?: (p: unknown) => string }
  const tipOf = (o: unknown): T | undefined => (o as { tooltip?: T }).tooltip
  const FLAT: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3, counts: counts(0, 3) }, { key: 'passed', testRuns: 2, counts: counts(2, 0) }] }
  const pair = (name: string) => `${name}: horizontal-bars against bars`
  const builders: [string, (form: 'bars' | 'horizontal-bars') => unknown][] = [
    ['countsBarOption (flat)', (form) => countsBarOption(FLAT, { form })],
    ['countsBarOption (leveled)', (form) => countsBarOption(LEVELED, { form })],
    ['verdictTrendOption', (form) => verdictTrendOption(POINTS, { form })],
    ['qualityStackOption', (form) => qualityStackOption(POINTS as unknown as QualityPoint[], { form })],
    ['groupedTrendOption', (form) => groupedTrendOption(LEVELED, { form })],
    ['groupedQualityOption', (form) => groupedQualityOption(LEVELED, { form })],
  ]

  for (const [name, build] of builders) {
    it(`${name}: the tooltips agree field for field (trigger, renderMode, confine, axisPointer)`, () => {
      const h = tipOf(build('horizontal-bars'))
      const v = tipOf(build('bars'))
      expect(h, `${pair(name)}: the horizontal form carries a tooltip`).toBeDefined()
      expect(v, `${pair(name)}: the vertical form carries a tooltip`).toBeDefined()
      for (const field of ['trigger', 'renderMode', 'confine', 'axisPointer'] as const) {
        expect(h![field], `${pair(name)}: tooltip.${field}`).toEqual(v![field])
      }
    })
  }

  it('the counts bars\' formatters print the same string for one params list (a fresh closure per build: output, never identity)', () => {
    const params = [
      { seriesName: 'huge-4000-01', value: 3, marker: '{m0|}', axisValueLabel: 'failed' },
      { seriesName: 'huge-4000-02', value: 0, marker: '', axisValueLabel: 'failed' },
      { seriesName: 'huge-4000-03', value: 1, marker: '{m1|}', axisValueLabel: 'failed' },
    ]
    for (const data of [FLAT, LEVELED]) {
      const h = tipOf(countsBarOption(data, { form: 'horizontal-bars' }))
      const v = tipOf(countsBarOption(data, { form: 'bars' }))
      expect(h?.formatter, `${pair('countsBarOption')}: a built formatter`).toBeTypeOf('function')
      expect(h!.formatter!(params), `${pair('countsBarOption')}: the formatter's output`).toBe(v!.formatter!(params))
    }
  })

  it('the pies\' horizontal branches carry the trend\'s axis tooltip shape (axis-triggered, the shadow pointer)', () => {
    const trend = tipOf(verdictTrendOption(POINTS, { form: 'bars' }))!
    const pies: [string, unknown][] = [
      ['verdictPieOption', verdictPieOption({ testrunId: 'r', title: 'Latest', createdAt: 1, counts: counts(3, 1) }, { form: 'horizontal-bars' })],
      ['groupedPieOption', groupedPieOption(LEVELED, { form: 'horizontal-bars' })],
    ]
    for (const [name, o] of pies) {
      const t = tipOf(o)
      expect(t, `${pair(name)}: a tooltip`).toBeDefined()
      expect(t!.trigger, `${pair(name)}: trigger`).toBe(trend.trigger)
      expect(t!.axisPointer, `${pair(name)}: axisPointer`).toEqual(trend.axisPointer)
    }
  })
})

describe('the code review’s round 1 (F2, F5, F6, F13)', () => {
  it('F2 — a GROUPED verdict trend and quality stack have a Table: one row per bucket, one column per level, the reconciled counters (no blank widget)', () => {
    const t = widgetTable('verdict-trend', LEVELED)!
    expect(t).toBeTruthy()
    expect(t.columns.map((c) => c.label)).toEqual(['verdict', 'external_ref', 'failed', 'broken', 'passed', 'skipped', 'unknown', 'Test runs', 'Pass rate'])
    expect(t.rows).toHaveLength(4)
    expect(t.rows[0]!.cells).toEqual(['failed', 'huge-4000-01', '3', '0', '0', '0', '0', '3', '0.0%'])
    expect(t.columns.filter((c) => c.keep).map((c) => c.label)).toEqual(['verdict', 'Test runs', 'Pass rate'])
    const quality = widgetTable('quality-stack', { ...LEVELED, buckets: LEVELED.buckets.map((b) => ({ ...b, counts: { ...b.counts!, knownFails: 1, newFails: 2 } })) })!
    expect(quality.columns.map((c) => c.label)).toEqual(['verdict', 'external_ref', 'known fails', 'new fails', 'flaky', 'Test runs', 'New fail rate'])
    expect(quality.rows[0]!.cells.slice(2)).toEqual(['1', '2', '0', '3', '66.7%'])
  })

  it('F13 — the table’s level columns read the dimension labels handed in (the raw keys otherwise)', () => {
    expect(widgetTable('counts-bar', LEVELED, { levelLabels: ['Verdict', 'Run ref'] })!.columns.map((c) => c.label).slice(0, 2)).toEqual(['Verdict', 'Run ref'])
    expect(widgetTable('counts-bar', LEVELED)!.columns.map((c) => c.label).slice(0, 2)).toEqual(['verdict', 'external_ref'])
  })

  it('F13 — the metric table’s Captured column reads the house time; the metric legend wears symbol icons under the line forms alone', () => {
    const t = widgetTable('metric-line', { series: [{ group: 'a', points: [{ capturedAt: 1700000000000, value: 1 }] }] })!
    expect(t.rows[0]!.cells[0]).toBe(absTime(1700000000000))
    const two = { series: [{ group: 'a', points: [{ capturedAt: 1, value: 1 }] }, { group: 'b', points: [{ capturedAt: 1, value: 1 }] }] }
    expect(of(metricLineOption(two)).legend?.data?.map((d) => d.icon)).toEqual(['triangle', 'diamond'])
    expect(of(metricLineOption(two, { form: 'steps' })).legend?.data?.map((d) => d.icon)).toEqual(['triangle', 'diamond'])
    expect(of(metricLineOption(two, { form: 'bars' })).legend?.data?.every((d) => d.icon === undefined)).toBe(true)
  })

  it('N3 — at the compact tier the table’s key is the LAST level (the one that tells the rows apart), the whole path in its title; the wide tiers keep one column per level', () => {
    const compact = widgetTable('verdict-trend', LEVELED, { compact: true })!
    expect(compact.columns.map((c) => c.label)).toEqual(['external_ref', 'failed', 'broken', 'passed', 'skipped', 'unknown', 'Test runs', 'Pass rate'])
    // the three columns a phone keeps: the last level, the total, the rate
    expect(compact.columns.filter((c) => c.keep).map((c) => c.label)).toEqual(['external_ref', 'Test runs', 'Pass rate'])
    expect(compact.rows.map((r) => r.cells[0])).toEqual(['huge-4000-01', 'huge-4000-02', 'huge-4000-03', 'huge-4000-04'])
    expect(compact.rows[0]!.cellTitle).toBe('failed › huge-4000-01')
    // three levels: the third is the key, the path names all three
    const three: CountsBarData = { ...LEVELED, groupBy: 'verdict,external_ref,env.os', buckets: LEVELED.buckets.map((b) => ({ ...b, parts: [...b.parts!, 'linux'] })) }
    const t3 = widgetTable('counts-bar', three, { compact: true, levelLabels: ['Verdict', 'Run ref', 'OS'] })!
    expect(t3.columns.slice(0, 1)).toEqual([{ key: 'l2', label: 'OS', keep: true }])
    expect(t3.rows[0]!.cells[0]).toBe('linux')
    expect(t3.rows[0]!.cellTitle).toBe('failed › huge-4000-01 › linux')
    // the counts table and the quality stack follow
    expect(widgetTable('quality-stack', LEVELED, { compact: true })!.columns.filter((c) => c.keep).map((c) => c.label)).toEqual(['external_ref', 'Test runs', 'New fail rate'])
    expect(widgetTable('counts-bar', LEVELED, { compact: true })!.rows[1]!.cellTitle).toBe('passed › huge-4000-02')
    // the wide tiers: one column per level, level 1 the key, no path title
    const wide = widgetTable('verdict-trend', LEVELED)!
    expect(wide.columns.filter((c) => c.keep).map((c) => c.label)).toEqual(['verdict', 'Test runs', 'Pass rate'])
    expect(wide.rows[0]!.cells.slice(0, 2)).toEqual(['failed', 'huge-4000-01'])
    expect(wide.rows[0]!.cellTitle).toBeUndefined()
    expect('cellTitle' in wide.rows[0]!).toBe(false)
    // a flat answer is the same table at either tier
    const flat: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3 }] }
    expect(widgetTable('counts-bar', flat, { compact: true })).toEqual(widgetTable('counts-bar', flat))
  })

  it('N3 — below 640 the renderer lets the two value headers wrap (a WHOLE key beside its total and rate); the cells and the key’s header never wrap', () => {
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'dashboards', 'WidgetRenderer.vue'), 'utf8')
    // measured on the demo at 390 before this rule: with the last level as the key (27-char
    // refs, 232 px) the three columns ran 25 / 48 / 6 px past the 364 px tile and the rate's
    // header clipped; with it every table sits inside (the headers take a second line only
    // when one line cannot fit)
    // the sweep (fix-test-mechanics-batch item 1): the pin names the
    // rule and its media — a balanced-brace walk (the old window ran
    // from the comment's text to the first line-start brace, pinned
    // to the formatting, green through a reworded comment it could
    // not survive and red through a comment grown inside)
    const style = src.slice(src.indexOf('<style'), src.lastIndexOf('</style>')).replace(/\/\*[\s\S]*?\*\//g, '')
    const walk = (t: string, prelude: string): { selector: string; body: string }[] => {
      const out: { selector: string; body: string }[] = []
      let i = 0
      while (i < t.length) {
        const open = t.indexOf('{', i)
        if (open === -1) break
        const selector = t.slice(i, open).trim()
        let depth = 1
        let j = open + 1
        while (j < t.length && depth > 0) {
          if (t[j] === '{') depth++
          else if (t[j] === '}') depth--
          j++
        }
        const body = t.slice(open + 1, j - 1)
        if (selector.startsWith('@')) out.push(...walk(body, `${prelude}${selector} `))
        else out.push({ selector: `${prelude}${selector}`, body })
        i = j
      }
      return out
    }
    const rules = walk(style, '')
    expect(
      rules.filter((r) => r.selector === '@media (max-width: 640px) .wtable th:not(:first-child)'),
      'the wrap rule under the tier\'s media',
    ).toHaveLength(1)
    expect(rules.find((r) => r.selector === '@media (max-width: 640px) .wtable th:not(:first-child)')!.body).toContain('white-space: normal')
    expect(src).toMatch(/\.wtable th,\n\.wtable td \{[^}]*white-space: nowrap;/)
    // the whole path rides the key cell's title: the template binds the model's cellTitle to the first cell alone
    expect(src).toMatch(/:title="ci === 0 \? r\.cellTitle : undefined"/)
  })

  it('F6 — the grouped pie’s TWO RINGS: level 1 inside in its categorical hue, the leaves outside in shades of their band’s hue; a verdict level’s slices solid (fix round 5)', () => {
    type Slice = { name: string; value?: number; itemStyle: { color: string; opacity?: number } }
    type Ring = { id: string; data: Slice[]; radius: string[]; center: string[] }
    const rings = (o: Option): Ring[] => o.series as unknown as Ring[]
    const donut = of(countsBarOption(LEVELED, { form: 'donut' }))
    expect(donut.series).toHaveLength(2)
    const [outer, inner] = rings(donut)
    // the inner ring is level 1, in the server's order, each band summing its leaves
    expect(inner.data.map((d) => d.name)).toEqual(['failed', 'passed'])
    expect(inner.data.map((d) => d.value)).toEqual([4, 3])
    // the outer ring is the leaves, band-regrouped
    expect(outer.data.map((d) => d.name)).toEqual(['failed · huge-4000-01', 'failed · huge-4000-03', 'passed · huge-4000-02', 'passed · huge-4000-04'])
    // one center, a gap between the rings; the outer keeps the family's series id
    expect(parseFloat(outer.radius[0]!)).toBeGreaterThan(parseFloat(inner.radius[1]!))
    expect(outer.center).toEqual(inner.center)
    expect(inner.id).toBe(`${outer.id}:bands`)
    // the shades: a leaf wears its band's hue, the band's later leaves
    // lighter — the CATEGORICAL bands' own rule, read under a level 1 that
    // is not the verdict. (Fix round 5: this fixture's verdict-first
    // grouping paints each band a status entry, and a status entry is
    // SOLID — a shade of failed lands on broken, the palette's law L-A.)
    const categorical = of(
      countsBarOption(
        {
          ...LEVELED,
          groupBy: 'lifecycle,external_ref',
          buckets: LEVELED.buckets.map((b) => {
            const band = b.parts![0] === 'failed' ? 'finished' : 'live'
            return { ...b, parts: [band, b.parts![1]!], key: `${band} · ${b.parts![1]!}` }
          }),
        },
        { form: 'donut' },
      ),
    )
    const [categoricalOuter, categoricalInner] = rings(categorical)
    const hue = (s: Slice) => s.itemStyle.color
    expect(hue(categoricalOuter.data[0]!)).toBe(hue(categoricalInner.data[0]!))
    expect(hue(categoricalOuter.data[1]!)).toBe(hue(categoricalInner.data[0]!))
    expect(categoricalOuter.data[1]!.itemStyle.opacity!).toBeLessThan(categoricalOuter.data[0]!.itemStyle.opacity!)
    expect(hue(categoricalOuter.data[2]!)).toBe(hue(categoricalInner.data[1]!))
    expect(hue(categoricalInner.data[0]!)).not.toBe(hue(categoricalInner.data[1]!))
    // the verdict FIRST: each band a status entry, each leaf that entry, solid
    expect(hue(outer.data[0]!)).toBe(hue(inner.data[0]!))
    expect(hue(outer.data[2]!)).toBe(hue(inner.data[1]!))
    expect(outer.data.map((d) => d.itemStyle.opacity)).toEqual([1, 1, 1, 1])
    // the grouped verdict pie is the same two rings
    expect(of(groupedPieOption(LEVELED)).series).toHaveLength(2)
    // a flat answer stays one ring, one slice per bucket
    const flat = of(countsBarOption({ ...LEVELED, groupBy: 'verdict', buckets: LEVELED.buckets.map((b) => ({ key: b.parts![0]!, testRuns: b.testRuns })) }, { form: 'donut' }))
    expect(flat.series).toHaveLength(1)
  })

  it('F5 — a theme flip rebuilds the name+date labels (their colors are an input); a plain render is reused as is', () => {
    const multiDay = Array.from({ length: 3 }, (_, i) => ({ testrunId: `r${i}`, title: `Run ${i}`, createdAt: new Date(2026, 0, 1 + i).getTime(), counts: counts(1, 0) }))
    const first = runLabels(multiDay)
    expect(first.rich).toBeTruthy()
    expect(first.rich!.t.color).toBe('#46514f')
    expect(runLabels(multiDay)).toBe(first) // nothing changed: the identical render
    document.documentElement.style.setProperty('--color-text-secondary', '#1a2b3c')
    document.documentElement.style.setProperty('--color-text-muted', '#223344')
    try {
      const second = runLabels(multiDay)
      expect(second).not.toBe(first)
      expect(second.rich!.t.color).toBe('#1a2b3c')
      expect(second.rich!.d.color).toBe('#223344')
      expect(runLabels(multiDay)).toBe(second)
    } finally {
      document.documentElement.style.removeProperty('--color-text-secondary')
      document.documentElement.style.removeProperty('--color-text-muted')
    }
  })
})


describe('the table form', () => {
  it('a run trend prints the status words as headers, links each row, keeps key/total/rate', () => {
    const t = widgetTable('verdict-trend', POINTS)!
    expect(t.columns.map((c) => c.label)).toEqual(['Run', 'failed', 'broken', 'passed', 'skipped', 'unknown', 'Total', 'Pass rate'])
    expect(t.columns.filter((c) => c.keep).map((c) => c.label)).toEqual(['Run', 'Total', 'Pass rate'])
    expect(t.rows[0]!.cells).toEqual(['Nightly #1', '1', '0', '5', '0', '0', '6', '83.3%'])
    expect(t.rows[0]!.testrunId).toBe(POINTS[0]!.testrunId)
    expect(t.rows[0]!.cellTitle).toBe(POINTS[0]!.testrunId)
    // a title-less run reads its RUN- short id
    expect(widgetTable('verdict-trend', [{ ...POINTS[0]!, title: undefined }])!.rows[0]!.cells[0]).toBe(shortId('run', POINTS[0]!.testrunId))
  })

  it('the quality stack’s rate is the new-fail share of its total', () => {
    const t = widgetTable('quality-stack', [{ testrunId: 'r', title: 'R', createdAt: 1, knownFails: 2, newFails: 1, flaky: 1 }])!
    expect(t.columns.map((c) => c.label)).toEqual(['Run', 'known fails', 'new fails', 'flaky', 'Total', 'New fail rate'])
    expect(t.rows[0]!.cells).toEqual(['R', '2', '1', '1', '4', '25.0%'])
  })

  it('a leveled answer shows one column per level (the groupBy keys) and the share', () => {
    const t = widgetTable('counts-bar', LEVELED)!
    expect(t.columns.map((c) => c.label)).toEqual(['verdict', 'external_ref', 'failed', 'broken', 'passed', 'skipped', 'unknown', 'Test runs', 'Share'])
    expect(t.rows[0]!.cells).toEqual(['failed', 'huge-4000-01', '3', '0', '0', '0', '0', '3', '42.9%'])
  })

  it('a verdict pie is one row; a KPI has no table; a malformed answer has none', () => {
    const one = widgetTable('verdict-pie', { testrunId: 'r1', title: 'Latest', createdAt: 1, counts: counts(3, 1) })!
    expect(one.rows).toHaveLength(1)
    expect(one.rows[0]!.cells[0]).toBe('Latest')
    expect(widgetTable('kpi', {})).toBeNull()
    expect(widgetTable('verdict-trend', { nope: true })).toBeNull()
  })
})

describe('pin 22 (the table half) and pin 23 — the verdict cells and the compact key’s parent line (R6.4, R6.5)', () => {
  // platform › verdict: "failed" repeats under two platforms, "passed" appears once
  const REPEATING: CountsBarData = {
    source: 'runs',
    groupBy: 'platform,verdict',
    buckets: [
      { key: 'darwin · failed', parts: ['darwin', 'failed'], testRuns: 3, counts: counts(0, 3) },
      { key: 'darwin · passed', parts: ['darwin', 'passed'], testRuns: 5, counts: counts(5, 0) },
      { key: 'linux · failed', parts: ['linux', 'failed'], testRuns: 2, counts: counts(0, 2) },
    ],
  }

  it('pin 22 — a verdict level’s cells carry their palette word (through groupValueStatus); a lifecycle level’s carry none, and no verdict level means no statuses at all', () => {
    expect(groupValueStatus('verdict', 'failed')).toBe('failed')
    expect(groupValueStatus('lifecycle', 'live')).toBeNull()
    expect(groupValueStatus('env.os', 'linux')).toBeNull()
    // wide: one statuses entry per level cell, the word only where the level is a verdict
    expect(widgetTable('counts-bar', REPEATING)!.rows.map((r) => r.statuses)).toEqual([[null, 'failed'], [null, 'passed'], [null, 'failed']])
    expect(widgetTable('verdict-trend', REPEATING)!.rows.map((r) => r.statuses)).toEqual([[null, 'failed'], [null, 'passed'], [null, 'failed']])
    // the verdict at level 1 (LEVELED): wide reads it in column 1; the compact key is the LAST level, so it reads none
    expect(widgetTable('counts-bar', LEVELED)!.rows.map((r) => r.statuses)).toEqual([['failed', null], ['passed', null], ['failed', null], ['passed', null]])
    expect(widgetTable('counts-bar', LEVELED, { compact: true })!.rows.every((r) => r.statuses === undefined && !('statuses' in r))).toBe(true)
    // a flat verdict answer is a status cell at either tier
    const flat: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3 }] }
    expect(widgetTable('counts-bar', flat)!.rows[0]!.statuses).toEqual(['failed'])
    expect(widgetTable('counts-bar', flat, { compact: true })!.rows[0]!.statuses).toEqual(['failed'])
    // a lifecycle level is text: no statuses key on any row (a dot for lifecycle would lie)
    const lifecycle: CountsBarData = { ...LEVELED, groupBy: 'lifecycle,external_ref', buckets: LEVELED.buckets.map((b) => ({ ...b, parts: ['finished', b.parts![1]!], key: `finished · ${b.parts![1]!}` })) }
    expect(widgetTable('counts-bar', lifecycle)!.rows.every((r) => !('statuses' in r))).toBe(true)
    expect(widgetTable('counts-bar', lifecycle, { compact: true })!.rows.every((r) => !('statuses' in r))).toBe(true)
    // the cells themselves never change: the anatomy is the renderer's
    expect(widgetTable('counts-bar', REPEATING)!.rows[0]!.cells.slice(0, 2)).toEqual(['darwin', 'failed'])
  })

  it('pin 23 — the compact key: a last-level value on more than one row carries its parents; a unique one carries none; the title keeps the whole path', () => {
    const t = widgetTable('counts-bar', REPEATING, { compact: true })!
    expect(t.rows.map((r) => r.cells[0])).toEqual(['failed', 'passed', 'failed'])
    expect(t.rows[0]!.cellSub).toBe('darwin')
    expect(t.rows[2]!.cellSub).toBe('linux')
    expect(t.rows[1]).not.toHaveProperty('cellSub')
    expect(t.rows.map((r) => r.cellTitle)).toEqual(['darwin › failed', 'darwin › passed', 'linux › failed'])
    // three levels: the parents are every level above, joined " › "
    const three: CountsBarData = {
      source: 'runs',
      groupBy: 'platform,verdict,env.os',
      buckets: [
        { key: 'darwin · failed · linux', parts: ['darwin', 'failed', 'linux'], testRuns: 3 },
        { key: 'darwin · failed · macos', parts: ['darwin', 'failed', 'macos'], testRuns: 1 },
        { key: 'linux · passed · linux', parts: ['linux', 'passed', 'linux'], testRuns: 2 },
      ],
    }
    const t3 = widgetTable('counts-bar', three, { compact: true, levelLabels: ['Platform', 'Verdict', 'OS'] })!
    // "linux" closes two rows (darwin › failed, linux › passed): each names its own parents; "macos" is unique
    expect(t3.rows.map((r) => r.cellSub)).toEqual(['darwin › failed', undefined, 'linux › passed'])
    // the wide tiers carry no parent line: one column per level already names them
    expect(widgetTable('counts-bar', REPEATING)!.rows.every((r) => !('cellSub' in r))).toBe(true)
    expect(widgetTable('counts-bar', three)!.rows.every((r) => !('cellSub' in r))).toBe(true)
    // a flat answer: no levels above, no line
    const flat: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3 }, { key: 'failed', testRuns: 1 }] }
    expect(widgetTable('counts-bar', flat, { compact: true })!.rows.every((r) => !('cellSub' in r))).toBe(true)
  })

  it('pin 23b — the parent line prints a reserved parent level as "no value", never a bare key (F-SPOT-4)', () => {
    const reserved: CountsBarData = {
      source: 'runs',
      groupBy: 'platform,env.os,verdict',
      buckets: [
        { key: 'new · · b1', parts: ['new', '', 'b1'], testRuns: 2 },
        { key: 'old · x · b1', parts: ['old', 'x', 'b1'], testRuns: 1 },
      ],
    }
    const t = widgetTable('counts-bar', reserved, { compact: true })!
    expect(t.rows[0]!.cellSub).toBe('new › no value')
    expect(t.rows[1]!.cellSub).toBe('old › x')
    expect(t.rows[0]!.cellTitle).toBe('new › no value › b1')
  })
})

describe('pin 5 (improve-stacked-bars-axis-mark, design 10) — the compact key\u2019s second line is its own label: a verdict level\u2019s part wears the house\u2019s dot before its muted word, beside a muted key cell too; a reserved part among ITS levels mutes the line whole', () => {
  /** `verdict › build`: "b1" under three verdicts (no-results among them), the runs without a build under two */
  const VERDICT_BUILD: CountsBarData = {
    source: 'runs',
    groupBy: 'verdict,build',
    buckets: [
      { key: 'failed · b1', parts: ['failed', 'b1'], testRuns: 6, counts: counts(0, 6) },
      { key: 'passed · b1', parts: ['passed', 'b1'], testRuns: 4, counts: counts(4, 0) },
      { key: 'no-results · b1', parts: ['no-results', 'b1'], testRuns: 1 },
      { key: 'failed · ', parts: ['failed', ''], testRuns: 2, counts: counts(0, 2) },
      { key: 'passed · ', parts: ['passed', ''], testRuns: 1, counts: counts(1, 0) },
      { key: 'no-results · ', parts: ['no-results', ''], testRuns: 1 },
    ],
  }

  it('the model: each part with its own level\u2019s word — the verdict\u2019s palette word on its part, null on the build\u2019s; the joined string beside it; the title the whole path; the valueless builds\u2019 two rows keep their verdict\u2019s word beside a muted key', () => {
    const t = widgetTable('counts-bar', VERDICT_BUILD, { compact: true })!
    expect(t.rows.map((r) => r.cells[0])).toEqual(['b1', 'b1', 'b1', 'no value', 'no value', 'no value'])
    expect(t.rows.map((r) => r.cellSub)).toEqual(['failed', 'passed', 'no-results', 'failed', 'passed', 'no-results'])
    expect(t.rows.map((r) => r.cellSubParts)).toEqual([
      [{ label: 'failed', status: 'failed' }],
      [{ label: 'passed', status: 'passed' }],
      [{ label: 'no-results', status: 'no-results' }],
      [{ label: 'failed', status: 'failed' }],
      [{ label: 'passed', status: 'passed' }],
      [{ label: 'no-results', status: 'no-results' }],
    ])
    expect(t.rows.map((r) => r.cellTitle)).toEqual(['failed › b1', 'passed › b1', 'no-results › b1', 'failed › no value', 'passed › no value', 'no-results › no value'])
    // the key cells: the build's text; the valueless builds' muted (the standing td.novalue law), no status of their own
    expect(t.rows.map((r) => r.mutedCells)).toEqual([undefined, undefined, undefined, [0], [0], [0]])
    expect(t.rows.every((r) => !('statuses' in r))).toBe(true) // the build is no verdict level
    // three levels, platform › verdict › build: the word on the verdict's part alone, null on the platform's; a reserved part among the line's levels mutes the line whole
    const three: CountsBarData = {
      source: 'runs',
      groupBy: 'platform,verdict,build',
      buckets: [
        { key: 'darwin · failed · b1', parts: ['darwin', 'failed', 'b1'], testRuns: 3, counts: counts(0, 3) },
        { key: 'linux · passed · b1', parts: ['linux', 'passed', 'b1'], testRuns: 2, counts: counts(2, 0) },
        { key: 'darwin ·  · b1', parts: ['darwin', '', 'b1'], testRuns: 1 },
      ],
    }
    const t3 = widgetTable('counts-bar', three, { compact: true })!
    expect(t3.rows.map((r) => r.cellSub)).toEqual(['darwin › failed', 'linux › passed', 'darwin › no value'])
    expect(t3.rows[0]!.cellSubParts).toEqual([{ label: 'darwin', status: null }, { label: 'failed', status: 'failed' }])
    expect(t3.rows[1]!.cellSubParts).toEqual([{ label: 'linux', status: null }, { label: 'passed', status: 'passed' }])
    expect(t3.rows[2]).not.toHaveProperty('cellSubParts') // a reserved part among the line's own levels: no word anywhere
    // the parts answer groupValueStatus's word per level
    expect(t3.rows[0]!.cellSubParts![1]!.status).toBe(groupValueStatus('verdict', 'failed'))
    expect(t3.rows[0]!.cellSubParts![0]!.status).toBe(groupValueStatus('platform', 'darwin'))
    // THE LINE MUTES WHOLE BY ITS OWN LEVELS (design 4; the sonnet code review's F1, the test gap): the reserved
    // part at a NON-verdict level among the line's levels, beside a verdict part that alone would wear its word,
    // and a key that repeats — the line prints "no value › failed" and carries no parts at all
    const QUIET_LINE: CountsBarData = {
      source: 'runs',
      groupBy: 'build,verdict,platform',
      buckets: [
        { key: ' · failed · p1', parts: ['', 'failed', 'p1'], testRuns: 2, counts: counts(0, 2) },
        { key: 'b1 · passed · p1', parts: ['b1', 'passed', 'p1'], testRuns: 4, counts: counts(4, 0) },
      ],
    }
    const quiet = widgetTable('counts-bar', QUIET_LINE, { compact: true })!
    expect(quiet.rows.map((r) => r.cells[0])).toEqual(['p1', 'p1']) // the key repeats: both rows carry a line
    expect(quiet.rows[0]!.cellSub).toBe('no value › failed')
    expect(quiet.rows[0]).not.toHaveProperty('cellSubParts') // the reserved BUILD mutes the line: the verdict's word is not offered
    expect(quiet.rows[0]!.cellTitle).toBe('no value › failed › p1')
    expect(quiet.rows[0]!.mutedCells).toBeUndefined() // the key itself is valued: only the line mutes
    // the other row of the same key: its levels carry no reserved part, its verdict part keeps the word
    expect(quiet.rows[1]!.cellSub).toBe('b1 › passed')
    expect(quiet.rows[1]!.cellSubParts).toEqual([{ label: 'b1', status: null }, { label: 'passed', status: 'passed' }])
    // under build,verdict the key cell's own value is the verdict: the status anatomy stands (pin 22), the parent line names builds with no word
    const BUILD_VERDICT: CountsBarData = {
      source: 'runs',
      groupBy: 'build,verdict',
      buckets: [
        { key: 'b1 · failed', parts: ['b1', 'failed'], testRuns: 6, counts: counts(0, 6) },
        { key: 'b2 · failed', parts: ['b2', 'failed'], testRuns: 3, counts: counts(0, 3) },
        { key: 'b1 · passed', parts: ['b1', 'passed'], testRuns: 4, counts: counts(4, 0) },
      ],
    }
    const bv = widgetTable('counts-bar', BUILD_VERDICT, { compact: true })!
    expect(bv.rows.map((r) => r.cells[0])).toEqual(['failed', 'failed', 'passed'])
    expect(bv.rows.map((r) => r.statuses)).toEqual([['failed'], ['failed'], ['passed']])
    expect(bv.rows.map((r) => r.cellSub)).toEqual(['b1', 'b2', undefined]) // the key is the verdict: "failed" repeats and names its builds, "passed" is unique and carries no line
    expect(bv.rows.every((r) => !('cellSubParts' in r))).toBe(true)
    // the wide tiers carry no second line at all; the verdict column's cells wear the anatomy as before
    const wide = widgetTable('counts-bar', VERDICT_BUILD)!
    expect(wide.rows.every((r) => !('cellSub' in r) && !('cellSubParts' in r))).toBe(true)
    expect(wide.rows.map((r) => r.statuses)).toEqual([['failed', null], ['passed', null], ['no-results', null], ['failed', null], ['passed', null], ['no-results', null]])
  })

  describe('the mounted renderer', () => {
    const WIDGET = { id: 't5', type: 'counts-bar', title: 'Counts', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs' }, display: { form: 'table' } } as unknown as Widget
    let wrappers: VueWrapper[] = []
    const track = <T extends VueWrapper>(w: T): T => {
      wrappers.push(w)
      return w
    }
    const originalMatchMedia = window.matchMedia
    beforeEach(() => {
      document.body.innerHTML = ''
      // the compact tier (useViewport at setup): 640 and below match
      window.matchMedia = ((query: string) => ({
        matches: /max-width:\s*640px/.test(query),
        media: query,
        onchange: null,
        addListener: () => {},
        removeListener: () => {},
        addEventListener: () => {},
        removeEventListener: () => {},
        dispatchEvent: () => false,
      })) as unknown as typeof window.matchMedia
    })
    afterEach(() => {
      for (const w of wrappers.reverse()) w.unmount()
      wrappers = []
      window.matchMedia = originalMatchMedia
      document.body.innerHTML = ''
    })
    const mountTable = async (data: CountsBarData): Promise<VueWrapper> => {
      const w = track(mount(WidgetRenderer, { props: { widget: WIDGET, result: { ref: 't5', type: 'counts-bar', data } }, attachTo: document.body }))
      await flushPromises()
      return w
    }
    const keyCells = (w: VueWrapper) => w.findAll('[data-testid="widget-table-t5"] tbody tr td:first-child')

    it('the second line prints the house\u2019s dot (`.tor-status-dot` in the verdict\u2019s class, aria-hidden) before the verdict\u2019s muted word, the `›` join and the line\u2019s colour kept; the title the whole path; the valueless builds\u2019 rows keep their dot beside the muted key; no-results the class\u2019s ring', async () => {
      const w = await mountTable(VERDICT_BUILD)
      const cells = keyCells(w)
      expect(cells.map((c) => c.text())).toEqual(['b1failed', 'b1passed', 'b1no-results', 'no valuefailed', 'no valuepassed', 'no valueno-results'])
      expect(cells.map((c) => c.attributes('title'))).toEqual(['failed › b1', 'passed › b1', 'no-results › b1', 'failed › no value', 'passed › no value', 'no-results › no value'])
      // the muted key cells (the standing td.novalue), and only those
      expect(cells.map((c) => c.classes())).toEqual([['keep'], ['keep'], ['keep'], ['keep', 'novalue'], ['keep', 'novalue'], ['keep', 'novalue']])
      const lines = cells.map((c) => c.get('.wcell-sub'))
      expect(lines.map((l) => l.text())).toEqual(['failed', 'passed', 'no-results', 'failed', 'passed', 'no-results'])
      for (const [i, line] of lines.entries()) {
        const dot = line.get('.tor-status-dot')
        // the dot before the word, inside the line; in the verdict's class, aria-hidden; the word carries no status class (the line stays muted, never re-coloured)
        expect(dot.classes(), `row ${i}`).toEqual(['tor-status-dot', VERDICT_BUILD.buckets[i]!.parts![0]!])
        expect(dot.attributes('aria-hidden'), `row ${i}`).toBe('true')
        const part = line.get('.wcell-part')
        expect(part.element.firstChild, `row ${i}: the dot leads the part`).toBe(dot.element)
        expect(part.text()).toBe(VERDICT_BUILD.buckets[i]!.parts![0]!)
        expect(part.classes()).toEqual(['wcell-part'])
        expect(line.findAll('.tor-status-label').length, `row ${i}: no status label in the line`).toBe(0)
      }
      expect(lines[2]!.get('.tor-status-dot').classes()).toContain('no-results') // the class's hollow ring
      // the key cell's own value: plain text, no anatomy (the build is no verdict level)
      expect(w.findAll('[data-testid="widget-table-t5"] .tor-status-label').length).toBe(0)
      // three levels: the join " › " between the parts, the dot before the verdict's part alone, none before the platform's
      const three: CountsBarData = {
        source: 'runs',
        groupBy: 'platform,verdict,build',
        buckets: [
          { key: 'darwin · failed · b1', parts: ['darwin', 'failed', 'b1'], testRuns: 3, counts: counts(0, 3) },
          { key: 'linux · passed · b1', parts: ['linux', 'passed', 'b1'], testRuns: 2, counts: counts(2, 0) },
        ],
      }
      w.unmount()
      const w3 = await mountTable(three)
      const lines3 = keyCells(w3).map((c) => c.get('.wcell-sub'))
      expect(lines3.map((l) => l.text())).toEqual(['darwin › failed', 'linux › passed'])
      const parts = lines3.map((l) => l.findAll('.wcell-part'))
      expect(parts.map((ps) => ps.map((p) => p.text()))).toEqual([['darwin', 'failed'], ['linux', 'passed']])
      expect(parts.map((ps) => ps.map((p) => p.find('.tor-status-dot').exists()))).toEqual([[false, true], [false, true]])
      expect(lines3.map((l) => l.findAll('.tor-status-dot').map((d) => d.classes()))).toEqual([[['tor-status-dot', 'failed']], [['tor-status-dot', 'passed']]])
      // the line's colour: the muted token, as before (the renderer's own style sheet)
      const src = readFileSync(join(process.cwd(), 'src/components/dashboards/WidgetRenderer.vue'), 'utf8')
      expect(src).toMatch(/\n\.wcell-sub \{[^}]*display: block;[^}]*color: var\(--color-text-muted\);/)
      expect(src).toMatch(/\n\.wcell-part \{[^}]*display: inline-flex;[^}]*align-items: center;[^}]*gap: var\(--tor-space-1\);/)
    })

    it('under build,verdict the key cell\u2019s TorStatusLabel stands (pin 22) and the parent line names the builds with no dot; a reserved part among the line\u2019s levels prints no dot', async () => {
      const BUILD_VERDICT: CountsBarData = {
        source: 'runs',
        groupBy: 'build,verdict',
        buckets: [
          { key: 'b1 · failed', parts: ['b1', 'failed'], testRuns: 6, counts: counts(0, 6) },
          { key: 'b2 · failed', parts: ['b2', 'failed'], testRuns: 3, counts: counts(0, 3) },
          { key: 'b1 · passed', parts: ['b1', 'passed'], testRuns: 4, counts: counts(4, 0) },
        ],
      }
      const w = await mountTable(BUILD_VERDICT)
      const cells = keyCells(w)
      expect(cells.map((c) => c.get('.tor-status-label').classes())).toEqual([['tor-status-label', 'failed'], ['tor-status-label', 'failed'], ['tor-status-label', 'passed']])
      // the repeating key is the verdict "failed": its rows name their builds with no dot; "passed" is unique and carries no line
      expect(cells.map((c) => c.find('.wcell-sub').exists())).toEqual([true, true, false])
      expect(cells[0]!.get('.wcell-sub').text()).toBe('b1')
      expect(cells[1]!.get('.wcell-sub').text()).toBe('b2')
      expect(w.findAll('[data-testid="widget-table-t5"] .wcell-sub .tor-status-dot').length).toBe(0)
      w.unmount()
      const reserved: CountsBarData = {
        source: 'runs',
        groupBy: 'platform,verdict,build',
        buckets: [
          { key: 'darwin · failed · b1', parts: ['darwin', 'failed', 'b1'], testRuns: 3, counts: counts(0, 3) },
          { key: 'darwin ·  · b1', parts: ['darwin', '', 'b1'], testRuns: 1 },
        ],
      }
      const wr = await mountTable(reserved)
      const lines = keyCells(wr).map((c) => c.get('.wcell-sub'))
      expect(lines.map((l) => l.text())).toEqual(['darwin › failed', 'darwin › no value'])
      expect(lines.map((l) => l.findAll('.tor-status-dot').length)).toEqual([1, 0])
      w.unmount()
    })

    it('the line muted whole by a reserved part at a NON-verdict level beside a verdict part (the sonnet code review\u2019s F1): "no value › failed" prints with no dot, the same key\u2019s other row with its verdict\u2019s dot', async () => {
      const w = await mountTable({
        source: 'runs',
        groupBy: 'build,verdict,platform',
        buckets: [
          { key: ' · failed · p1', parts: ['', 'failed', 'p1'], testRuns: 2, counts: counts(0, 2) },
          { key: 'b1 · passed · p1', parts: ['b1', 'passed', 'p1'], testRuns: 4, counts: counts(4, 0) },
        ],
      })
      const cells = keyCells(w)
      expect(cells.map((c) => c.text())).toEqual(['p1no value › failed', 'p1b1 › passed'])
      expect(cells.map((c) => c.get('.wcell-sub').findAll('.tor-status-dot').length)).toEqual([0, 1])
      expect(cells[1]!.get('.wcell-sub .tor-status-dot').classes()).toEqual(['tor-status-dot', 'passed'])
      expect(cells.map((c) => c.classes())).toEqual([['keep'], ['keep']]) // the key is valued on both rows
    })
  })
})

describe('the same render for the same input (found by the run overview\'s own pin)', () => {
  it('two builds of one trend return the identical label render, closure included, and stay structurally equal', () => {
    const points: TrendPoint[] = Array.from({ length: 10 }, (_, i) => ({ testrunId: `r${i}`, title: `Synthetic scale fixture (4000 results), run ${i + 1}/10 (series daily)`, createdAt: i, counts: counts(1, 0) }))
    const a = runLabels(points)
    const b = runLabels(points)
    expect(a).toBe(b)
    expect(a.formatter).toBe(b.formatter)
    // the run overview builds its wide and compact tiers from one trend:
    // a fresh closure per build would differ by reference under toEqual
    const wide = verdictTrendOption(points, { widthPx: 900 })
    // (the run overview's compact tier applies the hide mode alone — NOT the compact chart law)
    const compact = verdictTrendOption(points, { widthPx: 900, display: { legend: 'hide' } })
    expect(compact.xAxis).toEqual(wide.xAxis)
    // a different input is its own render
    expect(runLabels(points.slice(0, 9))).not.toBe(a)
  })
})

describe('pin 17 — labels tell neighbours apart (R4.2)', () => {
  const synthetic = (n: number) => Array.from({ length: n }, (_, i) => `Synthetic scale fixture (4000 results), run ${i + 1}/${n} (series daily)`)

  it('a common prefix over 12 characters: the text after it, the noun kept, a common suffix dropped', () => {
    expect(neighbourLabels(synthetic(10))).toEqual(Array.from({ length: 10 }, (_, i) => `run ${i + 1}/10`))
  })

  it('both cuts at word boundaries: the prefix ends before its last whole word, the suffix begins at one', () => {
    // the raw common prefix is "Deploy 2026-11-0" — cut at the token start
    expect(neighbourLabels(['Deploy 2026-11-01 nightly', 'Deploy 2026-11-02 nightly', 'Deploy 2026-11-03 nightly'])).toEqual(['2026-11-01', '2026-11-02', '2026-11-03'])
    // the prefix ends before its last whole word ("step" is common, the
    // number varies) and the suffix begins at one (" finished ok")
    expect(neighbourLabels(['Build verification step 10 finished ok', 'Build verification step 11 finished ok'])).toEqual(['10', '11'])
  })

  it('a short prefix keeps the title; ONE-TOKEN labels cut at their last separator (the UI review’s F5: the demo’s hyphenated run refs)', () => {
    const refs = ['huge-4000-20261203204444-r1', 'huge-4000-20261203205034-r3', 'huge-4000-20261203205440-r4']
    expect(neighbourLabels(refs)).toEqual(['20261203204444-r1', '20261203205034-r3', '20261203205440-r4'])
    expect(neighbourLabels(['build_verification_2026_11_04', 'build_verification_2026_11_05'])).toEqual(['04', '05'])
    expect(neighbourLabels(['ci:job:verification:1', 'ci:job:verification:2'])).toEqual(['1', '2'])
    // a one-token label with NO separator of any kind keeps the titles
    const solid = ['SyntheticScaleFixtureRunOne', 'SyntheticScaleFixtureRunTwo']
    expect(neighbourLabels(solid)).toBe(solid)
  })

  it('a short prefix keeps the title; one token has no word boundary to cut at', () => {
    const titles = ['Nightly 1', 'Nightly 2', 'Nightly 3'] // "Nightly " is 8
    expect(neighbourLabels(titles)).toBe(titles)
    // (one-token labels DO cut at their separator — the test above; a
    // slash inside a kept SUFFIX is no boundary: "/10" stays)
    // (two titles share "run 1": the prefix reaches into the phrase, and the
    // tails still keep their "/10" — the suffix backs off to the space)
    const ratios = ['Nightly regression of the scale fixture, run 1/10 (series daily)', 'Nightly regression of the scale fixture, run 10/10 (series daily)']
    expect(neighbourLabels(ratios)).toEqual(['1/10', '10/10'])
  })

  it('the law needs every title: a title-less run, or one run, keeps the titles', () => {
    const t = ['', 'A very long shared prefix here run 7']
    expect(neighbourLabels(t)).toBe(t)
    expect(neighbourLabels(['Only one very long title'])).toEqual(['Only one very long title'])
    // a remainder the suffix would empty keeps the titles (the guard:
    // the suffix backs off until it begins at a word, and a label it
    // would empty is never produced)
    const kept = ['A very long shared prefix here  7', 'A very long shared prefix here x 7']
    const labels = neighbourLabels(kept)
    expect(labels.every(Boolean)).toBe(true)
  })

  it('Auto run labels show the stripped text while the axis data (and the tooltip) keep the full titles', () => {
    const points: TrendPoint[] = synthetic(10).map((title, i) => ({ testrunId: `r${i}`, title, createdAt: new Date(2026, 10, 1).getTime() + i, counts: counts(1, 0) }))
    const labels = runLabels(points)
    expect(labels.display[0]).toBe('run 1/10')
    expect(labels.data[0]).toBe(synthetic(10)[0])
    expect(labels.formatter?.(labels.data[9])).toBe('run 10/10')
    // the option’s axis carries the full titles as data and the formatter
    const o = of(verdictTrendOption(points))
    expect((o.xAxis as { data: string[] }).data[0]).toBe(synthetic(10)[0])
    expect(typeof (o.xAxis as { axisLabel: { formatter?: unknown } }).axisLabel.formatter).toBe('function')
  })

  it('distinct titles keep theirs; an explicit author mode still wins', () => {
    const points = POINTS.map((p, i) => ({ ...p, createdAt: new Date(2026, 10, 1 + i).getTime() }))
    expect(runLabels(points).display).toEqual(['Nightly #1', 'Nightly #2', 'Nightly #3'])
    expect(runLabels(points, 'date').display[0]).toBeTruthy()
    const stripped = runLabels(POINTS, 'short-id')
    expect(stripped.display[0]).toBe(shortId('run', POINTS[0]!.testrunId))
  })

  // ── THE OUTLIER GUARD (improve-dashboards-2 design 5, Q7): pins 17 and 18 ──
  it('pin 17 — ten alike and one unlike: the ten strip, the one keeps its whole title in the label list AND the tooltip data', () => {
    const ten = synthetic(10)
    const outlier = 'Nightly regression 30/30'
    const titles = [...ten.slice(0, 5), outlier, ...ten.slice(5)] // in the middle of the set
    expect(neighbourLabels(titles)).toEqual([...ten.slice(0, 5).map((_, i) => `run ${i + 1}/10`), outlier, ...ten.slice(5).map((_, i) => `run ${i + 6}/10`)])
    // through the label render: the axis shows the stripped ten and the whole outlier; the data (the tooltip) keeps every whole title
    const points = titles.map((title, i) => ({ testrunId: `r${i}`, title, createdAt: new Date(2026, 10, 1).getTime() + i, counts: counts(1, 0) }))
    const r = runLabels(points)
    expect(r.display[4]).toBe('run 5/10')
    expect(r.display[5]).toBe(outlier)
    expect(r.display[6]).toBe('run 6/10')
    expect(r.data).toEqual(titles)
    expect(r.formatter!(outlier)).toBe(outlier)
    expect(r.formatter!(titles[0])).toBe('run 1/10')
    // the outlier at either end strips the rest the same
    expect(neighbourLabels([outlier, ...ten])).toEqual([outlier, ...ten.map((_, i) => `run ${i + 1}/10`)])
    expect(neighbourLabels([...ten, outlier])).toEqual([...ten.map((_, i) => `run ${i + 1}/10`), outlier])
  })

  it('pin 18 — the guard’s limits: two unlike titles keep every title (the SAME array); a lone title keeps its own; a rest of one is no rest', () => {
    const ten = synthetic(10)
    const two = [...ten, 'Nightly regression 30/30', 'Hotfix smoke 12/12']
    expect(neighbourLabels(two)).toBe(two)
    // ... and two alike pairs with nothing in common stay whole too (no single rest to strip)
    const pairs = ['Alpha deploy 2026-12-01 nightly', 'Alpha deploy 2026-12-02 nightly', 'Beta hotfix run 2026-12-01', 'Beta hotfix run 2026-12-02']
    expect(neighbourLabels(pairs)).toBe(pairs)
    expect(neighbourLabels(['Only one very long title'])).toEqual(['Only one very long title'])
    const pair = [ten[0]!, 'Nightly regression 30/30']
    expect(neighbourLabels(pair)).toBe(pair)
    // a rest that cannot strip (one token, no boundary) keeps every title — the SAME array
    const kept = ['SyntheticScaleFixtureRunOne', 'SyntheticScaleFixtureRunTwo', 'Nightly regression 30/30']
    expect(neighbourLabels(kept)).toBe(kept)
    // ... while a rest that CAN strip does, at its word boundaries, beside the whole outlier
    const wordCut = ['A very long shared prefix here  7', 'A very long shared prefix here x 7', 'Nightly regression 30/30']
    expect(neighbourLabels(wordCut)).toEqual(['here', 'here x', 'Nightly regression 30/30'])
    // a title-less run keeps the titles (the law needs every title)
    const hole = [...ten, '']
    expect(neighbourLabels(hole)).toBe(hole)
  })

  it('pin 18 — per band, two bands strip apart (one global pass would strip neither)', () => {
    const leaf = (band: string, v: string): CountsBarData['buckets'][number] => ({ key: `${band} · ${v}`, parts: [band, v], testRuns: 1, counts: counts(1, 0) })
    const data: CountsBarData = {
      source: 'runs',
      groupBy: 'platform,external_ref',
      buckets: [leaf('linux', 'deploy-2026-12-01'), leaf('linux', 'deploy-2026-12-02'), leaf('linux', 'deploy-2026-12-03'), leaf('darwin', 'smoke-case-4'), leaf('darwin', 'smoke-case-5'), leaf('darwin', 'smoke-case-6')],
    }
    type LeafAxis = { data: string[]; axisLabel: { formatter: (v: string, i: number) => string } }
    const leaves = (d: CountsBarData) => of(groupedTrendOption(d)).xAxis as [LeafAxis]
    const [leafAxis] = leaves(data)
    const cats = leafAxis.data
    // the linux band shares "deploy-2026-12-0": its leaves cut at the last separator inside the prefix ("01"); the darwin band shares 11 characters: whole
    expect(cats.map((c, i) => leafAxis.axisLabel.formatter(c, i))).toEqual(['01', '02', '03', 'smoke-case-4', 'smoke-case-5', 'smoke-case-6'])
    // the axis DATA stays the whole leaf (the tooltip names it)
    expect(cats[0]).toBe('deploy-2026-12-01')
    // one band's unlike leaf is set aside by the guard, band by band
    const mixed: CountsBarData = { ...data, buckets: [...data.buckets.slice(0, 3), leaf('linux', 'hotfix-9'), ...data.buckets.slice(3)] }
    const [mleaf] = leaves(mixed)
    expect(mleaf.data.map((c, i) => mleaf.axisLabel.formatter(c, i))).toEqual(['01', '02', '03', 'hotfix-9', 'smoke-case-4', 'smoke-case-5', 'smoke-case-6'])
  })
})

describe('pin 24 — the KPI states its moment in the house grammar (R7.1, which reverses improve-dashboards’ pin 18)', () => {
  afterEach(() => vi.useRealTimers())

  it('the as-of line reads "Latest run · <relTime>", never the absolute; the house absolute time rides the title', () => {
    // a run created at 21:10:53 on 3 December 2026, ten hours before now
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 11, 4, 7, 10, 53).getTime())
    const createdAt = new Date(2026, 11, 3, 21, 10, 53).getTime()
    const k = kpiDisplay({ kpi: 'pass_rate', value: 0.9231, unit: 'ratio', testrunId: 'r', createdAt })
    expect(k.sub).toBe(`Latest run · ${relTime(createdAt)}`)
    expect(k.sub).toBe('Latest run · 10h ago')
    expect(k.sub).not.toContain('2026')
    expect(k.sub).not.toBe(absTime(createdAt))
    expect(k.title).toBe(absTime(createdAt))
    // the scenario's literal, in the locale it was written for
    if (Intl.DateTimeFormat().resolvedOptions().locale === 'en-US') expect(k.title).toBe('Dec 03, 2026, 09:10 PM')
    expect(k.text).toBe('92.3%')
  })

  it('4000 prints "4,000" through toLocaleString(); a ratio keeps one decimal and its percent sign', () => {
    const n = { kpi: 'total', value: 4000, unit: 'count' as const, testrunId: 'r', createdAt: 1 }
    expect(kpiDisplay(n).text).toBe((4000).toLocaleString())
    expect(kpiDisplay(n).text).not.toBe('4000')
    expect(kpiDisplay(n).text).toMatch(/^4\D000$/) // a grouping separator, whatever the locale
    if (Intl.NumberFormat().resolvedOptions().locale === 'en-US') expect(kpiDisplay(n).text).toBe('4,000')
    expect(kpiDisplay({ ...n, value: 4.4 }).text).toBe('4')
    expect(kpiDisplay({ ...n, unit: 'ratio', value: 0.9231 }).text).toBe('92.3%')
    expect(kpiDisplay({ ...n, value: 1234567 }).text).toBe((1234567).toLocaleString())
  })

  it('with no run behind the value (createdAt 0) the line is empty and carries no title', () => {
    const k = kpiDisplay({ kpi: 'total', value: 7, unit: 'count', testrunId: '', createdAt: 0 })
    expect(k.text).toBe('7')
    expect(k.sub).toBe('')
    expect(k.title).toBe('')
  })
})

