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
 * ruling on M1, the grouped counts bar's legend as one row above its plot.
 */
import { describe, expect, it } from 'vitest'
import * as echarts from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { SVGRenderer } from 'echarts/renderers'
import { countsBarOption, groupedTrendOption } from '@/lib/dashboardCharts'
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
