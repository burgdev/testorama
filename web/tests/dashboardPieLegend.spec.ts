/**
 * The pie's legend and tooltip (improve-dashboards; the fix round's re-check,
 * N2). The two-ring donut built for the code review's F6 carried a
 * fifteen-row legend (three bands and twelve leaves) that printed over the
 * rings of a half tile: both pie builders hand-built their legend outside
 * `legendBlock`, so neither the author's `display.legend` nor the tile
 * budget reached a pie. These pins read the built option (the block's
 * shape) and, for the one thing a shape cannot prove, what ECharts itself
 * draws (its SSR SVG renderer, this file's own registration — never the
 * app's: echartsCore keeps SVG out; dashboardGroupedAxisRender.spec.ts is
 * the precedent).
 */
import { describe, expect, it } from 'vitest'
import * as echarts from 'echarts/core'
import { PieChart } from 'echarts/charts'
import { LegendComponent, TooltipComponent } from 'echarts/components'
import { SVGRenderer } from 'echarts/renderers'
import { TILE_MAX_H, countsBarOption, groupedPieOption, verdictPieOption } from '@/lib/dashboardCharts'
import type { CountsBarData, LatestRun } from '@/api/types'

echarts.use([PieChart, LegendComponent, TooltipComponent, SVGRenderer])

const counts = (n: number) => ({ passed: n, failed: 0, broken: 0, skipped: 0, unknown: 0, total: n, flaky: 0 })
const BANDS = ['darwin', 'linux', 'windows']
const REFS = ['20261203204444-r1', '20261203205034-r3', '20261203205440-r4', '20261203211046-r10']
/** the demo's shape under `PLATFORM › run ref`: three bands, twelve leaves
 *  (the old legend's fifteen rows) */
const LEAVES: CountsBarData = {
  source: 'runs',
  groupBy: 'PLATFORM,external_ref',
  buckets: BANDS.flatMap((band, bi) =>
    REFS.map((ref, i) => ({ key: `${band} · huge-4000-${ref}`, parts: [band, `huge-4000-${ref}`], testRuns: 4 * bi + i + 1, counts: counts(4 * bi + i + 1) })),
  ),
}
const FLAT: CountsBarData = { ...LEAVES, groupBy: 'PLATFORM', buckets: BANDS.map((band, i) => ({ key: band, testRuns: i + 1 })) }
const RUN: LatestRun = { testrunId: 'run_01M8YRG0X4TY4E9GTN1077W9A8', title: 'Nightly #1', createdAt: 1, counts: { ...counts(6), failed: 2, total: 8 } } as LatestRun

type Legend = { type?: string; bottom?: number; data: { name: string }[] }
type Tooltip = { trigger: string; renderMode?: string; confine?: boolean; formatter?: (p: unknown) => string }
type Option = { legend?: Legend; tooltip?: Tooltip; series: { id: string; data: { name: string; value: number; band?: string; leaf?: string }[] }[] }
const of = (o: unknown) => o as Option

describe('N2 — a BOUNDED legend through legendBlock, on every pie', () => {
  it('the two-ring donut lists its BANDS alone (the categorical hues the inner ring wears), one scroll row; a flat pie its slices, a scroll row too', () => {
    const donut = of(countsBarOption(LEAVES, { form: 'donut', heightPx: TILE_MAX_H }))
    expect(donut.legend?.data.map((d) => d.name)).toEqual(BANDS)
    expect(donut.legend?.type).toBe('scroll')
    expect(donut.legend?.bottom).toBe(0)
    // the leaves ride the OUTER ring's data, each with its band and its own label
    const leaves = donut.series[0]!.data
    expect(leaves).toHaveLength(12)
    expect(leaves[0]).toMatchObject({ band: 'darwin', leaf: 'huge-4000-20261203204444-r1' })
    // the grouped verdict pie is the same block
    expect(of(groupedPieOption(LEAVES)).legend?.data.map((d) => d.name)).toEqual(BANDS)
    // a flat answer and the latest run's status mix: the slices, bounded the same way
    const flat = of(countsBarOption(FLAT, { form: 'donut', heightPx: TILE_MAX_H }))
    expect(flat.legend?.data.map((d) => d.name)).toEqual(BANDS)
    expect(flat.legend?.type).toBe('scroll')
    const run = of(verdictPieOption(RUN))
    expect(run.legend?.data.map((d) => d.name)).toEqual(['failed', 'passed'])
    expect(run.legend?.type).toBe('scroll')
  })

  it('display.legend reaches a pie: "hide" leaves no legend on any of the three pies; a forced "show" wins under the tile budget', () => {
    const hide = { form: 'donut' as const, heightPx: 400, display: { legend: 'hide' as const } }
    expect(of(countsBarOption(LEAVES, hide)).legend).toBeUndefined()
    expect(of(countsBarOption(FLAT, hide)).legend).toBeUndefined()
    expect(of(verdictPieOption(RUN, hide)).legend).toBeUndefined()
    // Auto keeps the natural block on a full-height surface
    expect(of(countsBarOption(LEAVES, { form: 'donut', heightPx: TILE_MAX_H })).legend).toBeTruthy()
    // under the tile budget Auto drops it (the line forms' law), a forced show keeps it
    const short = { form: 'donut' as const, heightPx: TILE_MAX_H - 1 }
    expect(of(countsBarOption(LEAVES, short)).legend).toBeUndefined()
    expect(of(countsBarOption(FLAT, short)).legend).toBeUndefined()
    expect(of(verdictPieOption(RUN, short)).legend).toBeUndefined()
    const forced = { ...short, display: { legend: 'show' as const } }
    expect(of(countsBarOption(LEAVES, forced)).legend?.type).toBe('scroll')
    expect(of(verdictPieOption(RUN, forced)).legend?.type).toBe('scroll')
  })
})

describe('N2 — as ECharts draws it: no legend row crosses the rings', () => {
  /** the measured bodies of a 6-row, 8-column tile on the demo board (the
   *  half tile N2 was seen on; the grid's 24 columns, GAP 12, ROW_H 40, the
   *  32 px header): 381 x 266 at 1440 (ABOVE the tile budget: Auto keeps the
   *  legend), and its 364 x 242 stack at 390 (the compact tier, below it) */
  const WIDE = { w: 381, h: 266 }
  const PHONE = { w: 364, h: 242 }

  function render(option: unknown, w: number, h: number): string {
    const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: w, height: h })
    chart.setOption({ ...(option as Record<string, unknown>), animation: false })
    const svg = chart.renderToSVGString()
    chart.dispose()
    return svg
  }

  /** the legend labels ECharts places (the scroll pager's "1/2" aside):
   *  the text, its translated y */
  const labels = (svg: string): { t: string; y: number }[] =>
    [...svg.matchAll(/<text[^>]*transform="translate\(([\d.]+) ([\d.]+)\)"[^>]*>([^<]*)<\/text>/g)]
      .map((m) => ({ t: m[3]!, y: Number(m[2]) }))
      .filter((r) => !/^\d+\/\d+$/.test(r.t))
  /** the rings' bottom edge: center ['50%', '44%'], the outer radius 74% of the short side */
  const pieBottom = (w: number, h: number): number => 0.44 * h + 0.74 * (Math.min(w, h) / 2)
  /** every legend label below the rings and inside the body */
  const below = (rows: { t: string; y: number }[], w: number, h: number) => {
    for (const r of rows) {
      expect(r.y).toBeGreaterThan(pieBottom(w, h))
      expect(r.y).toBeLessThan(h)
    }
  }

  it('the two-ring donut on the 6-row, 8-column tile at 1440, Auto and a forced show: the bands in ONE row, below the rings', () => {
    for (const display of [undefined, { legend: 'show' as const }]) {
      const opt = countsBarOption(LEAVES, { form: 'donut', widthPx: WIDE.w, heightPx: WIDE.h, display })
      const rows = labels(render(opt, WIDE.w, WIDE.h))
      // the body clears the tile budget (266 against 260): Auto keeps the block
      expect(rows.map((r) => r.t)).toEqual(BANDS)
      below(rows, WIDE.w, WIDE.h)
    }
    // the grouped verdict pie wears the same block
    const rows = labels(render(groupedPieOption(LEAVES, { widthPx: WIDE.w, heightPx: WIDE.h }), WIDE.w, WIDE.h))
    expect(rows.map((r) => r.t)).toEqual(BANDS)
    below(rows, WIDE.w, WIDE.h)
  })

  it('the same tile at 390 (the compact tier, under the budget): Auto draws no legend, a forced show one row below the rings, hide none', () => {
    const { w, h } = PHONE
    expect(labels(render(countsBarOption(LEAVES, { form: 'donut', widthPx: w, heightPx: h, compact: true }), w, h))).toHaveLength(0)
    const forced = labels(render(countsBarOption(LEAVES, { form: 'donut', widthPx: w, heightPx: h, compact: true, display: { legend: 'show' } }), w, h))
    expect(forced.map((r) => r.t)).toEqual(BANDS)
    below(forced, w, h)
    expect(labels(render(countsBarOption(LEAVES, { form: 'donut', widthPx: w, heightPx: h, compact: true, display: { legend: 'hide' } }), w, h))).toHaveLength(0)
    // many bands page in the one row instead of wrapping up across the rings
    const many: CountsBarData = { ...LEAVES, buckets: Array.from({ length: 12 }, (_, i) => ({ key: `band-${i}`, testRuns: i + 1 })) }
    const paged = labels(render(countsBarOption(many, { form: 'donut', widthPx: w, heightPx: h, display: { legend: 'show' } }), w, h))
    expect(paged.length).toBeGreaterThan(0)
    expect(new Set(paged.map((r) => r.y)).size).toBe(1) // ONE row, whatever the count
    below(paged, w, h)
  })
})

describe('N2 — the tooltip names the band and the leaf (the legend under the tile budget)', () => {
  const text = (tooltip: Tooltip | undefined, p: unknown): string => tooltip!.formatter!(p)
  const params = (d: { name: string; value: number; band?: string; leaf?: string }, percent: number) => ({ name: d.name, value: d.value, percent, data: d, seriesName: 's:test runs', seriesId: 's:test runs' })

  it('a leaf reads "band › leaf", its value and its share; a band its name; never the series id', () => {
    const donut = of(countsBarOption(LEAVES, { form: 'donut' }))
    expect(donut.tooltip?.trigger).toBe('item')
    const leaf = donut.series[0]!.data[0]!
    expect(text(donut.tooltip, params(leaf, 1.2))).toBe('darwin › huge-4000-20261203204444-r1\n1 test run · 1.2%')
    const band = donut.series[1]!.data[0]!
    expect(text(donut.tooltip, params(band, 7.1))).toBe('darwin\n10 test runs · 7.1%') // its four leaves summed
    // the house grammar: the one count-line helper ("1 test run", "1,600 test runs"), the tables' one decimal
    expect(text(donut.tooltip, params({ ...leaf, value: 1600 }, 33.34))).toBe('darwin › huge-4000-20261203204444-r1\n1,600 test runs · 33.3%')
    expect(text(donut.tooltip, params(leaf, 1.2))).not.toContain('s:test runs')
    // the grouped verdict pie counts test runs alike; the results pie says results
    expect(text(of(groupedPieOption(LEAVES)).tooltip, params(band, 7.1))).toBe('darwin\n10 test runs · 7.1%')
    const results = of(countsBarOption({ ...LEAVES, source: 'results', buckets: LEAVES.buckets.map((b, i) => ({ ...b, results: 10 * (i + 1) })) }, { form: 'donut' }))
    expect(text(results.tooltip, params(results.series[0]!.data[0]!, 1.2))).toBe('darwin › huge-4000-20261203204444-r1\n10 results · 1.2%')
    // the latest run's status mix: a flat slice names itself, in results
    const run = of(verdictPieOption(RUN))
    expect(text(run.tooltip, params(run.series[0]!.data[0]!, 25))).toBe('failed\n2 results · 25%')
    // a flat counts pie: the slice's name
    const flat = of(countsBarOption(FLAT, { form: 'donut' }))
    expect(text(flat.tooltip, params(flat.series[0]!.data[2]!, 30))).toBe('windows\n3 test runs · 30%')
  })

  it('the tooltip is richText and confined (canvas text: no HTML sink for data names; the metricCharts hardening)', () => {
    for (const o of [countsBarOption(LEAVES, { form: 'donut' }), countsBarOption(FLAT, { form: 'donut' }), verdictPieOption(RUN)]) {
      expect(of(o).tooltip?.renderMode).toBe('richText')
      expect(of(o).tooltip?.confine).toBe(true)
    }
  })
})

// ── improve-stacked-bars-axis-mark (design 10, pin 6): the legend's swatch is the mark ──

describe('a verdict level\u2019s legend entry \u2014 the swatch is the mark, and there is no second one (improve-stacked-bars-axis-mark, design 6 and 10)', () => {
  /** the 6-row, 8-column tile at 1440 (above the tile budget: Auto keeps the legend) */
  const WIDE = { w: 381, h: 266 }
  /** the verdict vocabulary, the reserved group included */
  const BY_VERDICT: CountsBarData = { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 9 }, { key: 'passed', testRuns: 5 }, { key: 'no-results', testRuns: 1 }, { key: '', testRuns: 2 }] }
  const VERDICT_THEN_LIFECYCLE: CountsBarData = {
    source: 'runs',
    groupBy: 'verdict,lifecycle',
    buckets: [
      { key: 'failed · new', parts: ['failed', 'new'], testRuns: 6 },
      { key: 'passed · new', parts: ['passed', 'new'], testRuns: 4 },
      { key: 'no-results · live', parts: ['no-results', 'live'], testRuns: 1 },
      { key: ' · new', parts: ['', 'new'], testRuns: 2 },
    ],
  }
  /** a legend row as drawn: per entry, the word and the swatch beside it (a 12 by 12 symbol path), and every 8 by 8 round box (a label's mark) in the row */
  interface Entry {
    word: string
    swatch: { fill: unknown; w: number; h: number } | undefined
  }
  function legendRow(option: unknown, w: number, h: number): { entries: Entry[]; marks: number; svg: string } {
    const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: w, height: h })
    chart.setOption({ ...(option as Record<string, unknown>), animation: false })
    const svg = chart.renderToSVGString()
    type Boxed = { x: number; y: number; right: number; bottom: number }
    interface RectLike {
      x: number
      y: number
      width: number
      height: number
      clone(): RectLike
      applyTransform(m: unknown): void
    }
    const box = (e: { getBoundingRect: () => RectLike; transform?: unknown }): Boxed => {
      const b = e.getBoundingRect().clone()
      if (e.transform) b.applyTransform(e.transform)
      return { x: b.x, y: b.y, right: b.x + b.width, bottom: b.y + b.height }
    }
    const words: ({ text: string } & Boxed)[] = []
    const swatches: ({ fill: unknown; symbol: string } & Boxed)[] = []
    let marks = 0
    for (const e of chart.getZr().storage.getDisplayList()) {
      const style = e.style as { text?: unknown; fill?: unknown } | undefined
      const shape = (e as unknown as { shape?: { symbolType?: string; width?: unknown; height?: unknown; r?: unknown } }).shape
      if (!style) continue
      // a label's mark (an 8 by 8 round rich box) anywhere in the chart
      if (e.type === 'rect' && shape?.width === 8 && shape.height === 8 && shape.r === 4) marks++
      if (e.type === 'tspan' && typeof style.text === 'string' && style.text && !/^\d+\/\d+$/.test(style.text)) words.push({ text: style.text, ...box(e) })
      if (e.type === 'path' && shape?.symbolType === 'circle') swatches.push({ fill: style.fill ?? null, symbol: 'circle', ...box(e) })
    }
    chart.dispose()
    // the legend words: the texts below the rings (the M1 reading); each with the swatch to its left on its row
    const entries = words
      .map((word) => ({ word, swatch: swatches.find((s) => s.right <= word.x + 1 && word.x - s.right < 12 && s.y < word.bottom && word.y < s.bottom) }))
      .map(({ word, swatch }) => ({ word: word.text, swatch: swatch ? { fill: swatch.fill, w: swatch.right - swatch.x, h: swatch.bottom - swatch.y } : undefined }))
    return { entries, marks, svg }
  }

  for (const scheme of ['light', 'dark'] as const) {
    it(`${scheme}: the donut under verdict and under verdict,lifecycle \u2014 the legend names the raw keys, each entry\u2019s slice wears the chart-status entry, and as drawn the swatch beside the word is that entry\u2019s 12px mark and no other shape sits there; the reserved entry\u2019s swatch the muted neutral`, async () => {
      const { CHART_STATUS_PALETTE, STATUS_PALETTE } = await import('@/styles/statusPalette')
      const fill = CHART_STATUS_PALETTE[scheme]
      const text = STATUS_PALETTE[scheme]
      const MUTED = '#596463'
      for (const data of [BY_VERDICT, VERDICT_THEN_LIFECYCLE]) {
        const what = data.groupBy
        const opt = of(countsBarOption(data, { form: 'donut', scheme, widthPx: WIDE.w, heightPx: WIDE.h }))
        // the names are the raw keys (the reserved one included, printed "no value"); the entry names the band ring under levels
        expect(opt.legend!.data.map((d) => d.name), `${what}: the legend's names`).toEqual(['failed', 'passed', 'no-results', ''])
        const ring = (data === BY_VERDICT ? opt.series[0]! : opt.series[1]!) as { data: { name: string; itemStyle?: { color?: string } }[] }
        expect(ring.data.map((d) => d.itemStyle?.color), `${what}: the slices in the chart-status entries (no-results the unknown hue, the fill's law)`).toEqual([fill.failed, fill.passed, fill.unknown, MUTED])
        expect(ring.data.map((d) => d.name)).toEqual(['failed', 'passed', 'no-results', ''])
        // no entry carries markup or a formatter's glyph
        expect(JSON.stringify(opt.legend, (_k, v) => (typeof v === 'function' ? String(v) : v))).not.toContain('{m_')
        const row = legendRow(countsBarOption(data, { form: 'donut', scheme, widthPx: WIDE.w, heightPx: WIDE.h }), WIDE.w, WIDE.h)
        expect(row.entries.map((e) => e.word), `${what}: the legend's words as drawn`).toEqual(['failed', 'passed', 'no-results', 'no value'])
        expect(row.entries.map((e) => e.swatch?.fill), `${what}: each swatch its slice's fill`).toEqual([fill.failed, fill.passed, fill.unknown, MUTED])
        for (const e of row.entries) expect([e.swatch?.w, e.swatch?.h], `${what}: "${e.word}"'s swatch is the 12px mark (its 1px stroke aside)`).toEqual([14, 14])
        // THE SWATCH IS THE HUE ITS SLICE PAINTS, never the text hue (light passed: #8ef2a0, not #006f2d)
        expect(row.entries[1]!.swatch?.fill).not.toBe(text.passed)
        if (scheme === 'light') expect(row.entries[0]!.swatch?.fill).toBe(text.failed) // (the two maps agree on failed alone in light)
        // NO SECOND MARK: no label's mark anywhere in a pie (the ring is the axis and leaf labels' mark, never the legend's)
        expect(row.marks, `${what}: no 8 by 8 mark drawn in the chart`).toBe(0)
        expect(row.svg).not.toMatch(/stroke-width="1.5"/)
      }
    })
  }
})
