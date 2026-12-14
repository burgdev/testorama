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

/** the band axis' own weight (fontWeight 600). A plain-text token carries it as
 *  the `fontWeight` key; a RICH-text token (a band word wearing its status dot
 *  since improve-stacked-bars-axis-mark) carries it in its `font` string alone —
 *  zrender copies the separate font props onto a token from the token's OWN
 *  style, and the word's token has none. */
function isBandWord(style: { fontWeight?: unknown; font?: unknown }): boolean {
  return Number(style.fontWeight) === 600 || /\s600\s/.test(String(style.font ?? ''))
}

/** what ECharts DRAWS, read from the display list after the SVG render: every text
 *  rect at or below the grid's bottom edge (the x-axis rows; the y-axis numbers and
 *  the legend sit above it) as the AABB of its box under its transform — a rotated
 *  leaf's box turned 45 degrees or on end. The BAND words are the bold ones
 *  (the band axis' own weight, isBandWord); the leaves the rest. */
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
    if (isBandWord(style)) bandWords.push(label)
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

// ── improve-stacked-bars-axis-mark (design 10, pin 7): the mark as the engine draws it ──

/** the verdict vocabulary with the house's four marks: a solid dot (failed, passed), the amber text hue (unstable), the ring (no-results) */
const VERDICT_BUCKETS: CountsBarData = {
  source: 'runs',
  groupBy: 'verdict',
  buckets: [
    { key: 'failed', testRuns: 9, counts: counts(0, 9) },
    { key: 'passed', testRuns: 5, counts: counts(5, 0) },
    { key: 'unstable', testRuns: 2, counts: counts(2, 0) },
    { key: 'no-results', testRuns: 1 },
  ],
}
/** `verdict,lifecycle`: the owner's shot — level 1 the verdict (the axis, marked), the lifecycle the pieces */
const VERDICT_LIFECYCLE: CountsBarData = {
  source: 'runs',
  groupBy: 'verdict,lifecycle',
  buckets: [
    { key: 'failed · new', parts: ['failed', 'new'], testRuns: 6, counts: counts(0, 6) },
    { key: 'failed · live', parts: ['failed', 'live'], testRuns: 3, counts: counts(0, 3) },
    { key: 'passed · new', parts: ['passed', 'new'], testRuns: 4, counts: counts(4, 0) },
    { key: 'passed · live', parts: ['passed', 'live'], testRuns: 7, counts: counts(7, 0) },
    { key: 'no-results · live', parts: ['no-results', 'live'], testRuns: 1 },
  ],
}
/** `lifecycle,build,verdict`: the verdict LAST — the LEAVES wear their mark before the verdict's own part; one build's value carries a brace (`ci{1}`) */
const BUILD_VERDICT_LEAF: CountsBarData = {
  source: 'runs',
  groupBy: 'lifecycle,build,verdict',
  buckets: [
    { key: 'darwin · ci{1} · failed', parts: ['darwin', 'ci{1}', 'failed'], testRuns: 4, counts: counts(0, 4) },
    { key: 'darwin · ci{1} · passed', parts: ['darwin', 'ci{1}', 'passed'], testRuns: 2, counts: counts(2, 0) },
    { key: 'linux · b2 · failed', parts: ['linux', 'b2', 'failed'], testRuns: 3, counts: counts(0, 3) },
    { key: 'linux · b2 · no-results', parts: ['linux', 'b2', 'no-results'], testRuns: 1 },
  ],
}
/** the mark's footprint before a word (the dot's box and the gap) */
const MARK_FOOTPRINT = 12

/** one drawn mark: a rich fragment's box (the untransformed 8 by 8 shape), its fill or stroke, its transformed rect */
interface DrawnMark {
  fill: unknown
  stroke: unknown
  lineWidth: unknown
  x: number
  y: number
  right: number
  bottom: number
  localX: number
}
/** one drawn x-axis label: its text (the tokens joined), its rect (the marks included), its text tokens' boxes in reading order, the marks it carries */
interface DrawnWord extends DrawnLabel {
  textX: number
  textRight: number
  bold: boolean
  marks: DrawnMark[]
  /** the text tokens in reading order (a joined leaf is two: the parts before the verdict's, the verdict's word) */
  tokens: { text: string; x: number; right: number; localX: number }[]
}
interface DrawnAxis {
  W: number
  H: number
  gridBottom: number
  /** the leaf words (the labels at or below the plot's bottom edge that are not band words) */
  leaves: DrawnWord[]
  /** the band words (the band axis' own weight) */
  bands: DrawnWord[]
  /** every mark, in the display order */
  marks: DrawnMark[]
  leafRotate: number
  leafInterval: unknown
  leafWidth: unknown
}

/** what ECharts DRAWS on the x axis of a built option: the labels (their tokens joined, their marks), after the SVG render. A label is one zrender text element whatever its tokens (a marked word is three or four), so the display list is grouped by each element's parent. */
function drawnAxis(build: () => unknown, W: number, H: number): DrawnAxis {
  const built = build() as unknown as { xAxis: Record<string, unknown> | [Record<string, unknown>, Record<string, unknown>] } & Record<string, unknown>
  const option = { ...built, xAxis: Array.isArray(built.xAxis) ? built.xAxis : [built.xAxis] } as { xAxis: [{ axisLabel: { rotate?: number; interval?: unknown; width?: unknown } }, Record<string, unknown>] } & Record<string, unknown>
  const chart = echarts.init(null, null, { renderer: 'svg', ssr: true, width: W, height: H })
  chart.setOption({ ...option, animation: false })
  chart.renderToSVGString()
  // getModel() is private in ECharts' TYPE declarations only (public at runtime)
  const model = (chart as unknown as { getModel: () => { getComponent: (name: string) => unknown } }).getModel()
  const rect = (model.getComponent('grid') as { coordinateSystem: { getRect: () => { y: number; height: number } } }).coordinateSystem.getRect()
  const gridBottom = rect.y + rect.height
  /** each label by its text element: its tokens' texts, its rect (the union), its own weight, its marks */
  type Token = { text: string; x: number; right: number; localX: number }
  interface Entry {
    box: Box
    textBox: Box
    bold: boolean
    marks: DrawnMark[]
    tokens: Token[]
  }
  const byParent = new Map<unknown, Entry>()
  const entry = (p: unknown): Entry => {
    let e = byParent.get(p)
    if (!e) byParent.set(p, (e = { box: newBox(), textBox: newBox(), bold: false, marks: [], tokens: [] }))
    return e
  }
  type Box = { x: number; y: number; right: number; bottom: number }
  const newBox = (): Box => ({ x: Infinity, y: Infinity, right: -Infinity, bottom: -Infinity })
  const union = (box: Box, b: { x: number; y: number; width: number; height: number }) => {
    box.x = Math.min(box.x, b.x)
    box.y = Math.min(box.y, b.y)
    box.right = Math.max(box.right, b.x + b.width)
    box.bottom = Math.max(box.bottom, b.y + b.height)
  }
  const marks: DrawnMark[] = []
  for (const e of chart.getZr().storage.getDisplayList()) {
    const style = e.style as { text?: unknown; fontWeight?: unknown; fill?: unknown; stroke?: unknown; lineWidth?: unknown; x?: unknown } | undefined
    const shape = (e as unknown as { shape?: { width?: unknown; height?: unknown; r?: unknown; x?: unknown } }).shape
    const parent = (e as unknown as { parent?: unknown }).parent
    if (!style || !parent) continue
    const b = e.getBoundingRect().clone()
    if (e.transform) b.applyTransform(e.transform)
    const box = { x: b.x, y: b.y, width: b.width, height: b.height }
    // the token's place along the label's own line (its local x), the reading order: the display list is in z order, not the tokens'
    const localX = typeof style.x === 'number' ? style.x : typeof shape?.x === 'number' ? shape.x : 0
    // the mark: a rich fragment's own box (8 by 8, round), whatever the label's rotation
    if (e.type === 'rect' && shape?.width === 8 && shape.height === 8 && shape.r === 4) {
      const mark: DrawnMark = { fill: style.fill ?? null, stroke: style.stroke ?? null, lineWidth: style.lineWidth ?? null, x: b.x, y: b.y, right: b.x + b.width, bottom: b.y + b.height, localX }
      marks.push(mark)
      entry(parent).marks.push(mark)
      union(entry(parent).box, box)
      continue
    }
    if (typeof style.text !== 'string' || !style.text) continue
    const p = entry(parent)
    if (isBandWord(style)) p.bold = true
    union(p.box, box)
    union(p.textBox, box)
    p.tokens.push({ text: style.text, x: box.x, right: box.x + box.width, localX })
  }
  chart.dispose()
  const toWord = ([, p]: [unknown, Entry]): DrawnWord | null => {
    // only the x-axis rows: a label at or below the plot's bottom edge, and one that prints a word
    if (!p.tokens.length || p.box.y < gridBottom - 1) return null
    p.tokens.sort((a, b) => a.localX - b.localX)
    p.marks.sort((a, b) => a.localX - b.localX)
    return { text: p.tokens.map((t) => t.text).join(''), x: p.box.x, y: p.box.y, right: p.box.right, bottom: p.box.bottom, textX: p.textBox.x, textRight: p.textBox.right, bold: p.bold, marks: p.marks, tokens: p.tokens }
  }
  // in category order: by the block's centre (a rotated label's AABB overlaps its neighbours' text boxes)
  const words = [...byParent.entries()].map(toWord).filter((w): w is DrawnWord => w !== null).sort((a, b) => a.x + a.right - (b.x + b.right))
  const leaf = option.xAxis[0]!.axisLabel
  return { W, H, gridBottom, leaves: words.filter((w) => !w.bold), bands: words.filter((w) => w.bold), marks, leafRotate: leaf.rotate ?? 0, leafInterval: leaf.interval, leafWidth: leaf.width }
}

/** the same option with its mark STRIPPED: the formatter prints the bare printed word (the neighbour law kept), no rich styles */
function markStripped(build: () => Record<string, unknown>): () => Record<string, unknown> {
  return () => {
    const option = build()
    const strip = (axis: Record<string, unknown> | undefined) => {
      const label = axis?.axisLabel as { formatter?: (v: unknown, i: number) => string; rich?: unknown } | undefined
      const original = label?.formatter
      if (!original) return
      label.formatter = (v: unknown, i: number) => original(v, i).replace(/\{[a-zA-Z0-9_]+\|[^}]*\}/g, '')
      delete label.rich
    }
    const x = option.xAxis
    if (Array.isArray(x)) x.forEach((axis) => strip(axis as Record<string, unknown>))
    else strip(x as Record<string, unknown>)
    return option
  }
}

/** the mark beside a word, on its line (flat): the word's own mark sitting between two of its tokens in reading order — before the first, or before the verdict's own part of a joined leaf — one gap wide */
function markBefore(word: DrawnWord, gap = MARK_FOOTPRINT): DrawnMark | undefined {
  const onLine = (m: DrawnMark) => m.y < word.bottom && word.y < m.bottom
  // (the ring's bounding rect carries its stroke: three quarters of a pixel past its box)
  const slack = 1
  if (word.tokens.length <= 1) return word.marks.find((m) => onLine(m) && m.right <= word.textX + slack && word.textX - m.right <= gap + slack)
  // a joined leaf: the mark before the LAST token (the verdict's own part), after the ones before it
  const last = word.tokens.at(-1)!
  return word.marks.find((m) => onLine(m) && word.tokens.slice(0, -1).every((t) => t.right <= m.x + slack) && m.right <= last.x + slack && last.x - m.right <= gap + slack)
}

const TEXT_HUES: Record<string, string> = { failed: '#b50f21', passed: '#006f2d', unstable: '#a04a06' }
/** the mark a word wears: its hue (the ring by its stroke) */
const hueOf = (m: DrawnMark | undefined): unknown => (m ? m.fill ?? m.stroke : undefined)

/** the clauses every marked row shares: the words bare (no glyph, no markup), one mark of its hue on each word, nothing else marked */
function expectMarkedWords(d: DrawnAxis, words: string[], what: string, rows: DrawnWord[] = d.leaves, flat = true, cut = false): void {
  if (cut) for (const [i, l] of rows.entries()) expect(words[i]!.startsWith(l.text.replace(/\.{3}|…$/, '')), `${what}: "${l.text}" is a head of "${words[i]}"`).toBe(true)
  else expect(rows.map((l) => l.text), `${what}: the bare words`).toEqual(words)
  expect(d.marks.length, `${what}: one mark per word, none beside another`).toBe(words.length)
  for (const [i, word] of rows.entries()) {
    expect(word.text, `${what}: "${word.text}" carries no glyph, no markup`).not.toMatch(/[●○•{}]/)
    const status = words[i]!
    expect(word.marks.length, `${what}: "${status}" carries exactly one mark`).toBe(1)
    const mark = word.marks[0]!
    if (flat) expect(markBefore(word), `${what}: "${status}" has its mark before it, on its line`).toBeDefined()
    if (status.includes('no-results')) {
      expect(mark.fill, `${what}: the ring has no fill`).toBeNull()
      expect(mark.stroke, `${what}: the ring's stroke is the muted token`).toBe('#596463')
      expect(mark.lineWidth, `${what}: the ring's stroke 1.5`).toBe(1.5)
    } else {
      expect(mark.fill, `${what}: "${status}"'s dot in its text hue`).toBe(TEXT_HUES[status.split(' · ').at(-1)!])
      expect(mark.stroke).toBeNull()
    }
  }
}

/** every drawn thing inside the chart */
function expectInside(d: DrawnAxis, what: string): void {
  for (const l of [...d.leaves, ...d.bands, ...d.marks]) {
    expect(l.x, `${what}: inside the chart (left)`).toBeGreaterThanOrEqual(-0.01)
    expect(l.right, `${what}: inside the chart (right)`).toBeLessThanOrEqual(d.W + 0.01)
    expect(l.bottom, `${what}: inside the chart (bottom)`).toBeLessThanOrEqual(d.H + 0.01)
  }
}

describe('the mark as the engine draws it (improve-stacked-bars-axis-mark, pin 7)', () => {
  it('the flat counts bar by verdict at 480: four bare words, each with one shape of its text hue before it (no-results the ring), every label inside the chart; nothing cut at this width against the same option stripped', () => {
    const d = drawnAxis(() => countsBarOption(VERDICT_BUCKETS, { heightPx: 400 }), 480, 240)
    expectMarkedWords(d, ['failed', 'passed', 'unstable', 'no-results'], 'the flat counts bar')
    expect(d.leafInterval, 'a marked axis takes every label as a candidate (the auto estimator reads the markup as plain text)').toBe(0)
    expect(d.bands).toEqual([])
    expectInside(d, 'the flat counts bar')
    const bare = drawnAxis(markStripped(() => countsBarOption(VERDICT_BUCKETS, { heightPx: 400 }) as Record<string, unknown>), 480, 240)
    expect(bare.marks).toEqual([])
    expect(bare.leaves.map((l) => l.text)).toEqual(['failed', 'passed', 'unstable', 'no-results'])
    // nothing is cut at this width: the words draw whole either way
    for (const [i, word] of d.leaves.entries()) expect(word.textRight - word.textX, `${word.text}: the word as wide as stripped`).toBeCloseTo(bare.leaves[i]!.right - bare.leaves[i]!.x, 1)
  })

  it('the owner\u2019s shot (verdict,lifecycle, the stacked counts bar): the verdict words marked on the axis, no band axis \u2014 flat at 800, angled 45 and vertical 90 (the display mode forcing the tier), every word drawing and inside the chart', () => {
    for (const [what, display, degrees] of [['flat', undefined, 0], ['45 degrees', { xLabels: 'angled' as const }, 45], ['90 degrees', { xLabels: 'vertical' as const }, 90]] as const) {
      const d = drawnAxis(() => countsBarOption(VERDICT_LIFECYCLE, { heightPx: 300, widthPx: 800, display }), 800, 300)
      expect(d.leafRotate, what).toBe(degrees)
      expectMarkedWords(d, ['failed', 'passed', 'no-results'], `the stacked counts bar, ${what}`, d.leaves, degrees === 0)
      expect(d.bands, `${what}: the counts bar nests no band axis`).toEqual([])
      expectInside(d, what)
      if (degrees !== 0) {
        // a rotated label turns as one block, the mark at its reading start: the lower end of a
        // vertical label (reading upward), the lower-left end of an angled one
        for (const word of d.leaves) {
          const mark = word.marks[0]!
          if (degrees === 90) {
            expect(mark.bottom, `${what}: the mark at the bottom of the block`).toBeGreaterThanOrEqual(word.bottom - 0.5)
            expect(Math.abs((mark.x + mark.right) / 2 - (word.x + word.right) / 2), `${what}: the mark on the block's axis`).toBeLessThan(1)
          } else {
            expect(mark.x, `${what}: the mark at the block's left end`).toBeLessThanOrEqual(word.x + 0.5)
            expect(mark.bottom, `${what}: the mark at the block's lower end`).toBeGreaterThanOrEqual(word.bottom - 0.5)
          }
        }
      }
    }
  })

  it('the nested axis, the verdict FIRST (verdict › PLATFORM, the standing fixture): the BAND words carry the marks, the leaves none; the band words clear the leaves at the flat, 45 and 90 tiers (the band row\u2019s law reads the leaf block as built)', () => {
    for (const [what, display, degrees] of [['flat', undefined, 0], ['45 degrees', { xLabels: 'angled' as const }, 45], ['90 degrees', { xLabels: 'vertical' as const }, 90]] as const) {
      const ctx = { heightPx: 318, widthPx: 800, display }
      const d = drawnAxis(() => groupedTrendOption(PLATFORM, ctx), 800, 318)
      expect(d.leafRotate, what).toBe(degrees)
      expectMarkedWords(d, ['failed', 'passed'], `${what}: the band words`, d.bands)
      expect(d.leaves.map((l) => l.text), `${what}: the leaves bare, unmarked`).toEqual(['darwin', 'linux', 'windows', 'darwin', 'linux', 'windows'])
      for (const l of d.leaves) expect(l.marks.length, `${what}: no mark on the leaf "${l.text}"`).toBe(0)
      // (the band row's law) no band word's rect intersects a leaf label's
      const overlaps: string[] = []
      for (const a of d.bands) for (const l of d.leaves) {
        if (a.right <= l.x || l.right <= a.x || a.bottom <= l.y || l.bottom <= a.y) continue
        overlaps.push(`"${a.text}" over "${l.text}"`)
      }
      expect(overlaps, `${what}: the band words clear the leaves`).toEqual([])
      expectInside(d, what)
      // the band axis' own cap and the leaf block's width are as before the mark
      const opt = groupedTrendOption(PLATFORM, ctx) as unknown as { xAxis: [{ axisLabel: { width: number; interval: unknown } }, { axisLabel: { width: number; interval: unknown } }] }
      expect(opt.xAxis[0]!.axisLabel.width, `${what}: the leaf block keeps its width`).toBe(120)
      expect(opt.xAxis[0]!.axisLabel.interval, `${what}: an unmarked leaf axis samples as before`).toBe('auto')
      expect(opt.xAxis[1]!.axisLabel.width, `${what}: the band axis keeps its cap`).toBe(200) // min(200, floor(800 / 6) × 3)
      expect(opt.xAxis[1]!.axisLabel.interval).toBe(0)
    }
  })

  it('the nested axis, the verdict LAST in a joined leaf (lifecycle › build › verdict) with a brace in a build\u2019s value (`ci{1}`): the leaves wear their mark before the verdict\u2019s own part at the flat, 45 and 90 tiers, the brace prints stripped (a brace never opens a style), every word drawing at each tier', () => {
    for (const [what, display, degrees] of [['flat', undefined, 0], ['45 degrees', { xLabels: 'angled' as const }, 45], ['90 degrees', { xLabels: 'vertical' as const }, 90]] as const) {
      const ctx = { heightPx: 318, widthPx: 800, display }
      const d = drawnAxis(() => groupedTrendOption(BUILD_VERDICT_LEAF, ctx), 800, 318)
      expect(d.leafRotate, what).toBe(degrees)
      expectMarkedWords(d, ['ci1 · failed', 'ci1 · passed', 'b2 · failed', 'b2 · no-results'], `${what}: the leaves`, d.leaves, degrees === 0)
      expect(d.leaves.map((l) => hueOf(l.marks[0])), `${what}: each mark in its verdict's hue`).toEqual(['#b50f21', '#006f2d', '#b50f21', '#596463'])
      expect(d.bands.map((b) => b.text), `${what}: the band words (the lifecycles) bare and unmarked`).toEqual(['darwin', 'linux'])
      for (const b of d.bands) expect(b.marks.length, `${what}: no mark on the band "${b.text}"`).toBe(0)
      // the brace: the model's string keeps it, the printed word drops it; the rich styles are the mark's and the gap's alone
      const opt = groupedTrendOption(BUILD_VERDICT_LEAF, ctx) as unknown as { xAxis: [{ data: string[]; axisLabel: { rich: Record<string, unknown>; formatter: (v: unknown, i: number) => string; interval: unknown } }] }
      expect(opt.xAxis[0]!.data).toEqual(['ci{1} · failed', 'ci{1} · passed', 'b2 · failed', 'b2 · no-results'])
      expect(Object.keys(opt.xAxis[0]!.axisLabel.rich).every((k) => /^m_/.test(k)), `${what}: no style a value could open`).toBe(true)
      expect(opt.xAxis[0]!.axisLabel.interval, `${what}: the marked axis takes every label`).toBe(0)
      expect(d.leaves, `${what}: every category's word draws`).toHaveLength(4)
      expectInside(d, what)
    }
    // the band axis under a marked leaf axis stays as it was: interval 0, no rich
    const bands = (groupedTrendOption(BUILD_VERDICT_LEAF, { heightPx: 300 }) as unknown as { xAxis: [unknown, { axisLabel: { interval: unknown; rich?: unknown } }] }).xAxis[1]!.axisLabel
    expect(bands.interval).toBe(0)
    expect(bands.rich).toBeUndefined()
  })

  it('the COMPACT width (the measured slot): at 320 the four marked words draw, none cut further than the mark\u2019s footprint against the stripped option; at 200 the plot\u2019s slots are narrower than the body\u2019s and the overlap law keeps what fits, as the stride would; the first-and-last tier stands', () => {
    // 4 verdicts on a 320 px body: 80 px slots by the compact law's model, every word drawing whole
    const W = 320
    const marked = drawnAxis(() => countsBarOption(VERDICT_BUCKETS, { compact: true, widthPx: W, heightPx: 200 }), W, 200)
    expect(marked.leafRotate).toBe(0)
    expect(marked.leafWidth, 'the slot is the measured one, not widened by the mark').toBe(Math.floor(W / 4))
    expect(marked.leafInterval).toBe(0)
    expectMarkedWords(marked, ['failed', 'passed', 'unstable', 'no-results'], 'the compact counts bar at 320')
    const bare = drawnAxis(markStripped(() => countsBarOption(VERDICT_BUCKETS, { compact: true, widthPx: W, heightPx: 200 }) as Record<string, unknown>), W, 200)
    expect(bare.leaves.map((l) => l.text)).toEqual(['failed', 'passed', 'unstable', 'no-results'])
    for (const [i, word] of marked.leaves.entries()) {
      const b = bare.leaves[i]!
      expect(b.text.replace(/\.{3}|…$/, '').startsWith(word.text.replace(/\.{3}|…$/, '')), `"${word.text}" is a head of the bare "${b.text}"`).toBe(true)
      expect(b.right - b.x - (word.right - word.x), `"${word.text}" loses at most the mark's footprint`).toBeLessThanOrEqual(MARK_FOOTPRINT + 1)
    }
    // 200: the body's 50 px slot over-estimates the plot's (the y axis' numbers take their room), so the four marked
    // words cannot all draw; the overlap law keeps the first of each overlapping pair — here the same two the stride
    // would keep (NAMED, the design's margin: the unmarked axis keeps the same two by its estimate)
    const tight = drawnAxis(() => countsBarOption(VERDICT_BUCKETS, { compact: true, widthPx: 200, heightPx: 200 }), 200, 200)
    expectMarkedWords(tight, ['failed', 'unstable'], 'the compact counts bar at 200', tight.leaves, true, true)
    expect(tight.leaves[1]!.text).toMatch(/^unst/)
    const bareTight = drawnAxis(markStripped(() => countsBarOption(VERDICT_BUCKETS, { compact: true, widthPx: 200, heightPx: 200 }) as Record<string, unknown>), 200, 200)
    expect(bareTight.leaves.map((l) => l.text), 'the unmarked axis keeps the same two').toEqual(['failed', 'unstable'])
    // the first-and-last tier stands (the interval the compact law gives): the labels that draws carry their marks, as
    // many as the stripped option draws (at this extreme width the engine's own fixMinMaxLabelShow hides the last, marked or not)
    const first = drawnAxis(() => countsBarOption(VERDICT_BUCKETS, { compact: true, widthPx: 120, heightPx: 200 }), 120, 200)
    expect(first.leafInterval).toBe(3)
    const firstBare = drawnAxis(markStripped(() => countsBarOption(VERDICT_BUCKETS, { compact: true, widthPx: 120, heightPx: 200 }) as Record<string, unknown>), 120, 200)
    expect(first.leaves.length).toBe(firstBare.leaves.length)
    expect(first.leaves.length).toBeGreaterThanOrEqual(1)
    for (const l of first.leaves) {
      expect(l.marks.length, `"${l.text}" keeps its mark at the slot's floor`).toBe(1)
      expect(l.text).toMatch(/^(f|no)/)
    }
    expect(hueOf(first.leaves[0]!.marks[0])).toBe('#b50f21')
  })
})
