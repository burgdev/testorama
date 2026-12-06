/**
 * The chart forms in the option builders (improve-dashboards design 3
 * and 4; the pins of design 8): every form of the table (pins 2, 3),
 * the nested axis under levels (the client half of pin 10), stable
 * series ids (pin 21), the neighbour label law (pin 17) and the KPI's
 * as-of line (pin 18). Pure builders — no chart runtime.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import {
  LINE_SYMBOLS,
  TILE_MAX_H,
  neighbourLabels,
  kpiDisplay,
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
import type { CountsBarData, QualityPoint, TrendPoint } from '@/api/types'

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
    const label = (i: number) => band.axisLabel.formatter('x', i)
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
    const o = of(verdictPieOption({ testrunId: 'r', title: 'Latest', createdAt: 1, counts: counts(3, 1) }, { form: 'horizontal-bars' }))
    expect(o.series[0]!.type).toBe('bar')
    expect(o.series[0]!.data.map(val)).toEqual([1, 0, 3, 0, 0])
    const colors = o.series[0]!.data.map((d) => (d as { itemStyle: { color: string } }).itemStyle.color)
    expect(new Set(colors).size).toBe(5) // every status in its own hue, a zero bar included
    expect(colors[0]).toBe(CHART_STATUS_PALETTE.failed)
    expect(colors[2]).toBe(CHART_STATUS_PALETTE.passed)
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
    const at = src.indexOf('below 640 the table keeps three columns')
    expect(at).toBeGreaterThan(0)
    const block = src.slice(at, src.indexOf('\n}\n', at))
    // measured on the demo at 390 before this rule: with the last level as the key (27-char
    // refs, 232 px) the three columns ran 25 / 48 / 6 px past the 364 px tile and the rate's
    // header clipped; with it every table sits inside (the headers take a second line only
    // when one line cannot fit)
    expect(block).toMatch(/\.wtable th:not\(:first-child\)\s*\{\s*white-space:\s*normal;/)
    expect(src).toMatch(/\.wtable th,\n\.wtable td \{[^}]*white-space: nowrap;/)
    // the whole path rides the key cell's title: the template binds the model's cellTitle to the first cell alone
    expect(src).toMatch(/:title="ci === 0 \? r\.cellTitle : undefined"/)
  })

  it('F6 — the grouped pie’s TWO RINGS: level 1 inside in its categorical hue, the leaves outside in shades of their band’s hue', () => {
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
    // the shades: a leaf wears its band's hue, the band's later leaves lighter
    const hue = (s: Slice) => s.itemStyle.color
    expect(hue(outer.data[0]!)).toBe(hue(inner.data[0]!))
    expect(hue(outer.data[1]!)).toBe(hue(inner.data[0]!))
    expect(outer.data[1]!.itemStyle.opacity!).toBeLessThan(outer.data[0]!.itemStyle.opacity!)
    expect(hue(outer.data[2]!)).toBe(hue(inner.data[1]!))
    expect(hue(inner.data[0]!)).not.toBe(hue(inner.data[1]!))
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
})

describe('pin 18 — the KPI’s as-of line is absTime(createdAt)', () => {
  it('the subline reads the house absolute time, the relative form rides the title — never a bare toLocaleString()', () => {
    const createdAt = new Date(2026, 11, 3, 21, 10, 53).getTime()
    const k = kpiDisplay({ kpi: 'pass_rate', value: 0.9231, unit: 'ratio', testrunId: 'r', createdAt })
    expect(k.sub).toBe(absTime(createdAt))
    expect(k.sub).not.toBe(new Date(createdAt).toLocaleString())
    expect(k.title).toBe(relTime(createdAt))
    expect(k.text).toBe('92.3%')
  })
})
