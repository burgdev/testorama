/**
 * The grouped axis AS DRAWN (improve-dashboards, the fix round's
 * re-check of the UI review's F4 and F5): the option builders' pins read
 * the option's shape, and twice that shape was green while the canvas
 * was wrong — the band rule's interval callback took ECharts' arguments
 * in the wrong order (no rule drew), and the band-wise neighbour labels
 * never reached the axis (the raw keys printed). These pins hand the
 * built option to ECharts itself (its SSR SVG renderer, this file's own
 * registration — never the app's: echartsCore keeps SVG out) and read
 * what it draws: a vertical rule in the band-rule color at each band
 * boundary, and the leaf labels' differing tails; and, since the master's
 * ruling on M1, the grouped counts bar's legend as one row above its plot;
 * and (fix-dashboards-band-row, ruling A1) the BAND ROW under the leaf
 * row: the band axis takes an offset equal to the leaf labels' drawn
 * extent, so the band words print one label margin below the leaves at
 * every rotation tier and nothing leaves the chart (P1, P2).
 */
import { describe, expect, it } from 'vitest'
import * as echarts from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { SVGRenderer } from 'echarts/renderers'
import { AXIS_LABEL_MARGIN, countsBarOption, groupedTrendOption, leafLabelExtent } from '@/lib/dashboardCharts'
import type { CountsBarData } from '@/api/types'

echarts.use([BarChart, GridComponent, LegendComponent, TooltipComponent, SVGRenderer])

const counts = (passed: number, failed: number) => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0, knownFails: 0, newFails: failed })

/** two bands of two leaves each: run refs with no space (the demo's shape) */
const REFS: CountsBarData = {
  source: 'runs',
  groupBy: 'PLATFORM,external_ref',
  buckets: [
    { key: 'darwin · huge-4000-20261203204444-r1', parts: ['darwin', 'huge-4000-20261203204444-r1'], testRuns: 3, counts: counts(2, 1) },
    { key: 'linux · huge-4000-20261203205034-r3', parts: ['linux', 'huge-4000-20261203205034-r3'], testRuns: 2, counts: counts(2, 0) },
    { key: 'darwin · huge-4000-20261203205440-r4', parts: ['darwin', 'huge-4000-20261203205440-r4'], testRuns: 1, counts: counts(1, 0) },
    { key: 'linux · huge-4000-20261203211046-r10', parts: ['linux', 'huge-4000-20261203211046-r10'], testRuns: 1, counts: counts(0, 1) },
  ],
}

const W = 800
const H = 300

function render(data: CountsBarData): string {
  const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: W, height: H })
  const opt = groupedTrendOption(data, { widthPx: W, heightPx: H }) as Record<string, unknown>
  chart.setOption({ ...opt, animation: false })
  const svg = chart.renderToSVGString()
  chart.dispose()
  return svg
}

/** the x of every vertical path stroked in `color` spanning most of the plot */
function verticalRules(svg: string, color: string): number[] {
  const xs: number[] = []
  const re = /<path d="M([\d.]+) ([\d.]+)L([\d.]+) ([\d.]+)"[^>]*stroke="([^"]+)"/g
  for (let m = re.exec(svg); m; m = re.exec(svg)) {
    const [x1, y1, x2, y2] = [m[1], m[2], m[3], m[4]].map(Number) as [number, number, number, number]
    if (m[5]!.toLowerCase() === color && Math.abs(x1 - x2) < 1 && Math.abs(y2 - y1) > H / 3) xs.push(x1)
  }
  return xs
}

const texts = (svg: string): string[] => [...svg.matchAll(/<text[^>]*>([^<]*)<\/text>/g)].map((m) => m[1]!)

/** the leaf axis (xAxis[0]) of a built grouped option */
function categoryAxisOf(opt: unknown): { axisLabel: { rotate?: number; width?: number } } {
  return (opt as { xAxis: [{ axisLabel: { rotate?: number; width?: number } }] }).xAxis[0]!
}

describe('the grouped axis as ECharts draws it', () => {
  it('F4 — one rule in the band-rule color at the band boundary, between the bands (never mid-bar, never at the plot edges)', () => {
    const svg = render(REFS)
    const opt = groupedTrendOption(REFS) as unknown as { xAxis: [unknown, { splitLine: { lineStyle: { color: string } } }] }
    const color = opt.xAxis[1].splitLine.lineStyle.color.toLowerCase()
    const rules = verticalRules(svg, color)
    // four leaves, two bands: the one boundary sits after the second leaf
    expect(rules).toHaveLength(1)
    // two leaves on each side: the boundary is the plot's middle, half a
    // band from each neighbouring bar centre (a rule at a raw ordinal
    // landed mid-bar, a quarter of the plot further)
    expect(rules[0]!).toBeGreaterThan(W * 0.4)
    expect(rules[0]!).toBeLessThan(W * 0.6)
  })

  it('F5 — the leaves print their differing tails (one-token refs cut at the last separator), the bands their names', () => {
    const t = texts(render(REFS))
    expect(t).toEqual(expect.arrayContaining(['20261203204444-r1', '20261203205440-r4', '20261203205034-r3', '20261203211046-r10']))
    expect(t.some((x) => x.startsWith('huge-4000-'))).toBe(false)
    expect(t).toEqual(expect.arrayContaining(['darwin', 'linux']))
  })
})

describe('the grouped counts bar as ECharts draws it (M1)', () => {
  it('M1 — the legend is ONE row above the plot on the 6-row, 8-column tile, whatever the names’ length', () => {
    // the measured body of the half tile at 1440 (381 x 266): above the tile budget, so Auto
    // keeps the legend; the four leaf names run about 200 px each
    const W = 381
    const H = 266
    const opt = countsBarOption(REFS, { widthPx: W, heightPx: H }) as { series: { name: string }[] } & Record<string, unknown>
    const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: W, height: H })
    chart.setOption({ ...opt, animation: false })
    const names = new Set(opt.series.map((s) => s.name))
    const labels: { t: string; y: number; bottom: number }[] = []
    for (const e of chart.getZr().storage.getDisplayList()) {
      const t = e.style && (e.style as { text?: unknown }).text
      if (typeof t === 'string' && names.has(t)) {
        const b = e.getBoundingRect().clone()
        if (e.transform) b.applyTransform(e.transform)
        labels.push({ t, y: b.y, bottom: b.y + b.height })
      }
    }
    // getModel() is private in ECharts' TYPE declarations only (public at runtime); the
    // typed access keeps vue-tsc green on the spec
    const model = (chart as unknown as { getModel: () => { getComponent: (name: string) => unknown } }).getModel()
    const plotTop = (model.getComponent('grid') as { coordinateSystem: { getRect: () => { y: number } } }).coordinateSystem.getRect().y
    chart.dispose()
    // every leaf is a legend entry, each on the same row, the whole row above the plot
    expect(labels.map((l) => l.t).sort()).toEqual([...names].sort())
    expect(new Set(labels.map((l) => Math.round(l.y))).size).toBe(1)
    for (const l of labels) expect(l.bottom).toBeLessThanOrEqual(plotTop)
  })
})


// ── the band row under the leaf row (fix-dashboards-band-row, ruling A1) ──

/** the label margin ECharts prints below an axis line (axisLabel.margin's default) */
const MARGIN = 8
/** the leaf label's line height: the theme's axis label size */
const LINE = 12

/** `verdict › PLATFORM`: two bands (the verdicts) of three leaves (the platforms) */
const PLATFORM: CountsBarData = {
  source: 'runs',
  groupBy: 'verdict,PLATFORM',
  buckets: [
    { key: 'failed · darwin', parts: ['failed', 'darwin'], testRuns: 4, counts: counts(3, 1) },
    { key: 'failed · linux', parts: ['failed', 'linux'], testRuns: 4, counts: counts(3, 1) },
    { key: 'failed · windows', parts: ['failed', 'windows'], testRuns: 4, counts: counts(3, 1) },
    { key: 'passed · darwin', parts: ['passed', 'darwin'], testRuns: 2, counts: counts(2, 0) },
    { key: 'passed · linux', parts: ['passed', 'linux'], testRuns: 2, counts: counts(2, 0) },
    { key: 'passed · windows', parts: ['passed', 'windows'], testRuns: 2, counts: counts(2, 0) },
  ],
}

/** `PLATFORM › external_ref`: three bands of four run references, each long enough to
 *  fill the truncation width (the cap is the measure at the rotated tiers) */
const LONG_REFS = ['alpha-build-20261203204444-r1', 'bravo-build-20261203205034-r3', 'gamma-build-20261203205440-r4', 'delta-build-2026120311046-r10']
const PLATFORM_REFS: CountsBarData = {
  source: 'runs',
  groupBy: 'PLATFORM,external_ref',
  buckets: ['darwin', 'linux', 'windows'].flatMap((p) =>
    LONG_REFS.map((r) => ({ key: `${p} · ${r}`, parts: [p, r], testRuns: 3, counts: counts(2, 1) })),
  ),
}

interface DrawnLabel {
  text: string
  x: number
  y: number
  right: number
  bottom: number
}
interface DrawnRows {
  H: number
  gridBottom: number
  /** the rotation the leaf axis RESOLVED (the tier the reading comes from) */
  leafRotate: number
  /** the band axis' offset as built */
  bandOffset: number
  bands: DrawnLabel[]
  leaves: DrawnLabel[]
  all: DrawnLabel[]
  /** the band row's top less the leaf row's bottom */
  gap: number
  overlaps: string[]
}

/** what ECharts DRAWS, read from the display list after the SVG render: every text
 *  rect at or below the grid's bottom edge (the x-axis rows; the y-axis numbers and
 *  the legend sit above it) as the AABB of its box under its transform — a rotated
 *  leaf's box turned 45 degrees or on end. The BAND words are the bold ones
 *  (fontWeight 600, the band axis' own style); the leaves the rest. */
function drawnRows(data: CountsBarData, W: number, H: number): DrawnRows {
  const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: W, height: H })
  const opt = groupedTrendOption(data, { widthPx: W, heightPx: H }) as unknown as {
    xAxis: [{ axisLabel: { rotate?: number } }, { offset?: number }]
  } & Record<string, unknown>
  chart.setOption({ ...opt, animation: false })
  chart.renderToSVGString()
  // getModel() is private in ECharts' TYPE declarations only (public at runtime)
  const model = (chart as unknown as { getModel: () => { getComponent: (name: string) => unknown } }).getModel()
  const rect = (model.getComponent('grid') as { coordinateSystem: { getRect: () => { y: number; height: number } } }).coordinateSystem.getRect()
  const gridBottom = rect.y + rect.height
  const all: DrawnLabel[] = []
  const bandWords: DrawnLabel[] = []
  for (const e of chart.getZr().storage.getDisplayList()) {
    const style = e.style as { text?: unknown; fontWeight?: unknown } | undefined
    if (!style || typeof style.text !== 'string' || !style.text) continue
    const b = e.getBoundingRect().clone()
    if (e.transform) b.applyTransform(e.transform)
    if (b.y < gridBottom - 1) continue
    const label = { text: style.text, x: b.x, y: b.y, right: b.x + b.width, bottom: b.y + b.height }
    all.push(label)
    if (Number(style.fontWeight) === 600) bandWords.push(label)
  }
  chart.dispose()
  const bands = bandWords
  const leaves = all.filter((l) => !bandWords.includes(l))
  const overlaps: string[] = []
  for (const a of bands)
    for (const l of leaves) {
      if (a.right <= l.x || l.right <= a.x || a.bottom <= l.y || l.bottom <= a.y) continue
      overlaps.push(`"${a.text}" [${a.x.toFixed(1)},${a.y.toFixed(1)}] over "${l.text}" [${l.x.toFixed(1)},${l.y.toFixed(1)}]`)
    }
  const leafBottom = Math.max(...leaves.map((l) => l.bottom))
  const bandTop = Math.min(...bands.map((l) => l.y))
  return {
    H,
    gridBottom,
    leafRotate: opt.xAxis[0].axisLabel.rotate ?? 0,
    bandOffset: opt.xAxis[1].offset ?? 0,
    bands,
    leaves,
    all,
    gap: +(bandTop - leafBottom).toFixed(1),
    overlaps,
  }
}

/** the clauses every tier shares: no band word over a leaf, every label inside the chart */
function expectClearRows(r: DrawnRows, what: string): void {
  expect(r.bands.length, `${what}: the band words draw`).toBeGreaterThan(0)
  expect(r.leaves.length, `${what}: the leaves draw`).toBeGreaterThan(0)
  // (1) no band word's rect intersects a leaf label's rect
  expect(r.overlaps, `${what}: band offset ${r.bandOffset}, grid bottom ${r.gridBottom}`).toEqual([])
  // (3) every label rect ends inside the chart's height
  for (const l of r.all) expect(l.bottom, `${what}: "${l.text}" ends inside the chart (band offset ${r.bandOffset})`).toBeLessThanOrEqual(r.H + 0.01)
}

describe('the band row under the leaf row (fix-dashboards-band-row, ruling A1)', () => {
  it('the measure (leafLabelExtent): the leaf labels\u2019 extent below their axis line at the rotation the leaf axis resolves — 20 flat, 101 at 45, 128 at 90', () => {
    // read from the leaf block categoryAxisBlock builds — its rotate and width —
    // so the two axes can never disagree
    const flat = categoryAxisOf(groupedTrendOption(PLATFORM, { widthPx: 800 }))
    expect(flat.axisLabel.rotate).toBe(0)
    expect(leafLabelExtent(flat)).toBe(MARGIN + LINE)
    // the compact tier: a flat slot of any width still measures one line
    expect(leafLabelExtent({ axisLabel: { rotate: 0, width: 16 } })).toBe(MARGIN + LINE)
    const angled = categoryAxisOf(groupedTrendOption(PLATFORM_REFS, { widthPx: 1300 }))
    expect(angled.axisLabel.rotate).toBe(45)
    expect(angled.axisLabel.width).toBe(120)
    expect(leafLabelExtent(angled)).toBe(101) // 8 + (120 + 12) × sin 45°
    const vertical = categoryAxisOf(groupedTrendOption(PLATFORM_REFS, { widthPx: 800 }))
    expect(vertical.axisLabel.rotate).toBe(90)
    expect(leafLabelExtent(vertical)).toBe(128) // 8 + 120
    // the margin is the law's own constant (ECharts' axisLabel.margin default)
    expect(AXIS_LABEL_MARGIN).toBe(MARGIN)
  })

  it('P1 — flat (verdict › PLATFORM): the band words sit in their own row one label margin under the leaves, every label inside the chart', () => {
    const r = drawnRows(PLATFORM, 800, 300)
    expect(r.leafRotate).toBe(0)
    expect(r.bands.map((b) => b.text)).toEqual(['failed', 'passed'])
    expect(r.leaves.map((l) => l.text)).toEqual(['darwin', 'linux', 'windows', 'darwin', 'linux', 'windows'])
    expectClearRows(r, 'flat')
    // (2) the band row starts one label margin below the leaf row (within two pixels)
    expect(r.gap, `band offset ${r.bandOffset}`).toBeGreaterThanOrEqual(MARGIN - 2)
    expect(r.gap).toBeLessThanOrEqual(MARGIN + 2)
    // the band axis as built: the flat measure
    expect(r.bandOffset).toBe(MARGIN + LINE)
    // the band words are centred over their band: between the first and the last leaf of it
    for (const [i, b] of r.bands.entries()) {
      const own = r.leaves.slice(i * 3, i * 3 + 3)
      expect(b.x).toBeGreaterThan(own[0]!.x)
      expect(b.right).toBeLessThan(own[2]!.right)
    }
  })

  it('P2 — rotated 45 degrees (PLATFORM › external_ref; twelve long refs at 1300 force the angle): the band row clears the turned leaves by the 45-degree measure', () => {
    const r = drawnRows(PLATFORM_REFS, 1300, 318)
    expect(r.leafRotate).toBe(45)
    expect(r.bands.map((b) => b.text)).toEqual(['darwin', 'linux', 'windows'])
    expect(r.leaves).toHaveLength(12)
    // the labels fill the truncation width: a turned leaf's box is taller than one line
    expect(Math.max(...r.leaves.map((l) => l.bottom)) - r.gridBottom).toBeGreaterThan(80)
    expectClearRows(r, '45 degrees')
    // (2) the gap is the label margin within one line height (the measure follows the RESOLVED rotation)
    expect(r.gap, `band offset ${r.bandOffset}`).toBeGreaterThanOrEqual(MARGIN - LINE)
    expect(r.gap).toBeLessThanOrEqual(MARGIN + LINE)
    // the band axis as built: the 45-degree measure (8 + (120 + 12) × sin 45°)
    expect(r.bandOffset).toBe(101)
  })

  it('P2 — rotated 90 degrees (the same leaves at 800 force the vertical tier): the band row clears the on-end leaves by the 90-degree measure', () => {
    const r = drawnRows(PLATFORM_REFS, 800, 318)
    expect(r.leafRotate).toBe(90)
    expect(r.leaves).toHaveLength(12)
    // the labels fill the truncation width: an on-end leaf's box is taller than the cap's half
    expect(Math.max(...r.leaves.map((l) => l.bottom)) - r.gridBottom).toBeGreaterThan(60 + MARGIN)
    expectClearRows(r, '90 degrees')
    expect(r.gap, `band offset ${r.bandOffset}`).toBeGreaterThanOrEqual(MARGIN - LINE)
    expect(r.gap).toBeLessThanOrEqual(MARGIN + LINE)
    // the band axis as built: the 90-degree measure (8 + 120)
    expect(r.bandOffset).toBe(128)
  })
})
