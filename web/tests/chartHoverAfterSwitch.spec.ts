/**
 * THE CHART'S FILLS AFTER A HOVER AND A FORM SWITCH (fix-chart-hover-after-form-switch,
 * design 5: pins P1, P2 and P4 — the defect has its pin).
 *
 * THE DEFECT (design 1 and 2), under reduced motion alone: a hover's state
 * transition rewrites a mark's fill in the engine's `rgba(...)` string
 * form (zrender applies a state as a TRANSITION at the engine's 300ms
 * `stateAnimation`, a key the motion block never named, so it ran under
 * reduced motion too); the form switch's universal transition then
 * string-compares that fill with the datum's `#hex`, finds them unlike and,
 * at the zero update duration, starts a one-keyframe animator whose single
 * frame writes `rgba(0,0,0,NaN)` — a fill the canvas cannot parse, so the
 * mark paints in whatever was painted before it. The second path needs no
 * hover: a datum whose fill CHANGES on an update (an index-keyed hue moving
 * in `countsModel`'s ramp) goes through the same zero-span colour track.
 *
 * P1 pins the first guard (Z1): `chartAnim()` carries `stateAnimation:
 * { duration: 0 }` under reduced motion alone — the hover states instant,
 * so no transitional style object forms and the morph's compare finds the
 * two fills alike.
 *
 * P2 pins the fix on the ENGINE ITSELF: the vendored ECharts in its
 * server-side mode (the SVG renderer, a null host, `ssr: true` —
 * LOAD-BEARING for the mount: a null host mounts with it alone, and in a
 * plain `node` window (zrender's `env.node`) it is also what keeps the
 * engine's `isAnimationEnabled` true — without it there the universal
 * transition never runs and the pin would pass on the unfixed tree; each
 * case asserts the engine animates before it runs), real timers for the
 * engine's frames and its 300ms state transitions, fed a verdict counts
 * bar's Bars and Horizontal bars options from `countsBarOption` itself (the
 * real builder, the real hues), under reduced motion. Three cases: (1) the
 * hover, then a switch (by a plain merge — the simplest of the four plans
 * that red; the pin leans on none of them); (2) the hover, then a data
 * update; (3) the hue shift with no hover. THE ASSERTION, every case: every
 * datum's element (`getData().getItemGraphicEl`) carries a fill that parses
 * and equals its own hue (in (3) its NEW hue).
 *
 * P4 pins the second guard (Z5): every series the four builders emit
 * (`renderPlot`, the two pie builders' sites, `metricLineOption`) carries
 * `universalTransition` false under reduced motion and true at the default
 * motion.
 *
 * THE MUTANTS (design 5, tasks 3.4), the reds each pin owes: both guards
 * dropped (the tree before the fix) — P1, P4 and every P2 case red, each
 * P2 case on `rgba(0,0,0,NaN)`; the entry dropped alone — P1 red, P2 green
 * (the flag holds the hover's path, and (3) was never the entry's); the
 * entry left outside the reduced-motion branch — P1 red at the default
 * motion; the flag dropped alone (the literal `true` back at the four
 * sites) — P4 red and P2's case (3) red, its cases (1) and (2) green (the
 * entry holds them). (1) and (2) prove the fix whole, never one guard: each
 * guard cures the hover's path by itself.
 *
 * This file's own registration (dashboardGroupedAxisRender.spec.ts's
 * precedent): echartsCore keeps SVG out of the app on purpose; the pin
 * mounts the engine itself. Nothing here is the app's mount.
 */
import { describe, expect, it } from 'vitest'
import * as echarts from 'echarts/core'
import type { EChartsType, SeriesModel } from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { UniversalTransition } from 'echarts/features'
import { SVGRenderer } from 'echarts/renderers'
import { countsBarOption, groupedPieOption, metricLineOption, verdictPieOption, type BuiltOption } from '@/lib/dashboardCharts'
import { chartAnim } from '@/lib/echartsCore'
import { CHART_STATUS_PALETTE } from '@/styles/statusPalette'
import type { CountsBarData, LatestRun } from '@/api/types'

echarts.use([BarChart, GridComponent, LegendComponent, TooltipComponent, UniversalTransition, SVGRenderer])

// ── THE MOTION PROBE (the dashboardChartForms.spec.ts / echartsCore.spec.ts stub) ──

/** `reduced` answers the reduced-motion query alone; the restore puts the
 *  suite's own stub back */
function stubReducedMotion(reduced: boolean): () => void {
  const prev = window.matchMedia
  window.matchMedia = ((query: string) => ({
    matches: reduced && /prefers-reduced-motion:\s*reduce/.test(query),
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
  return () => {
    window.matchMedia = prev
  }
}

// ── THE ENGINE HARNESS ───────────────────────────────────────────────────

const W = 600
const H = 400

/** REAL time, never faked: the engine's frames and its 300ms state
 *  transitions run on it */
const settle = (ms: number): Promise<void> => new Promise((resolve) => setTimeout(resolve, ms))
/** the engine's own frames after a setOption, and after the last state
 *  transition's frame: past the 300ms transition with room to spare */
const SETTLED = 600

/** the vendored engine in its server-side mode. `ssr: true` is
 *  LOAD-BEARING (the header): it is what lets a null host mount, and what
 *  keeps the engine animating in a plain `node` window. */
function mountEngine(): EChartsType {
  return echarts.init(null, null, { renderer: 'svg', ssr: true, width: W, height: H })
}

/** the engine's model: A PRIVATE DOOR (ECharts.getModel is private in the
 *  types) — the public API has no reader from a datum to its element, and
 *  the element's fill is the thing pinned */
interface EngineModel {
  eachSeries(cb: (series: SeriesModel, index: number) => void): void
  getSeriesByIndex(index: number): SeriesModel
}
const engineOf = (chart: EChartsType): EngineModel => (chart as unknown as { getModel(): EngineModel }).getModel()

/** the motion block as the spec types it (design 4): the four motion
 *  keys, and under reduced motion alone the state animation */
interface ChartAnimRead {
  animationDuration: number
  animationDurationUpdate: number
  stateAnimation?: { duration: number }
}
const block = (): ChartAnimRead => chartAnim() as ChartAnimRead

/** ECharts reads the option as its own loose shape (the BuiltSeries is the
 *  builders' typing, never the engine's) */
const plain = (opt: BuiltOption): Record<string, unknown> => opt as unknown as Record<string, unknown>

// ── THE READ: a datum's element and its fill ─────────────────────────────

type Rgba = [number, number, number, number]

/** a fill the canvas can parse, as [r, g, b, a]; null for one it cannot —
 *  the defect's `rgba(0,0,0,NaN)` */
function parseFill(fill: string): Rgba | null {
  const hex = /^#([0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$/i.exec(fill)
  if (hex) {
    const h = hex[1]!
    const full = h.length <= 4 ? [...h].map((c) => c + c).join('') : h
    const n = [0, 2, 4].map((i) => parseInt(full.slice(i, i + 2), 16))
    const a = full.length === 8 ? parseInt(full.slice(6, 8), 16) : 255
    return [n[0]!, n[1]!, n[2]!, a / 255]
  }
  const fn = /^rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\s*(?:,\s*([\d.]+)\s*)?\)$/.exec(fill)
  if (!fn) return null
  const rgba: Rgba = [Number(fn[1]), Number(fn[2]), Number(fn[3]), fn[4] === undefined ? 1 : Number(fn[4])]
  return rgba.every((v) => Number.isFinite(v)) ? rgba : null
}

/** two fills of one colour, in either string form (`#8ef2a0` and
 *  `rgba(142,242,160,1)` alike) */
function sameColour(a: string, b: string): boolean {
  const x = parseFill(a)
  const y = parseFill(b)
  return !!x && !!y && x.every((v, i) => Math.round(v * 255) === Math.round(y[i]! * 255))
}

interface MarkRead {
  /** the series' NAME (its stable id's other half): under a plain merge
   *  the engine keeps the existing series in place and appends a new one,
   *  so a model index is not the option's — the read pairs the two by id */
  series: string
  datum: number
  fill: string | null
  hue: string | null
}

/** every datum's element (`getData().getItemGraphicEl`) and its `style.fill`,
 *  beside the hue the option gives it (the datum's own, else its series').
 *  The chart's series are read against the option's BY ID. */
function readMarks(chart: EChartsType, opt: BuiltOption): MarkRead[] {
  const out: MarkRead[] = []
  engineOf(chart).eachSeries((sm) => {
    const id = String(sm.get('id'))
    const s = opt.series.find((x) => x.id === id)
    if (!s) throw new Error(`the chart carries a series "${id}" the option does not`)
    const data = sm.getData()
    for (let i = 0; i < data.count(); i++) {
      const el = data.getItemGraphicEl(i) as { style?: { fill?: unknown } } | undefined
      const item = s.data[i] as number | { itemStyle?: { color?: string } } | undefined
      const hue = (typeof item === 'object' && item?.itemStyle?.color) || s.itemStyle?.color || null
      out.push({ series: s.name, datum: i, fill: el?.style?.fill == null ? null : String(el.style.fill), hue })
    }
  })
  return out
}

/** THE ASSERTION (design 5): every mark wears its own hue as its fill — a
 *  fill that parses and equals it. The offenders are the message: on the
 *  defect they read `rgba(0,0,0,NaN)`. */
function expectEveryMarkItsHue(reads: MarkRead[], when: string): void {
  const offenders = reads.filter((r) => !r.fill || !r.hue || !sameColour(r.fill, r.hue))
  expect(
    offenders.map((r) => ({ series: r.series, datum: r.datum, fill: r.fill, hue: r.hue })),
    `${when}: every mark wears its own hue as its fill (the offenders)`,
  ).toEqual([])
}

// ── THE DATA ─────────────────────────────────────────────────────────────

const CTX = (form: 'bars' | 'horizontal-bars') => ({ scheme: 'light' as const, form, widthPx: W, heightPx: H })

/** a verdict counts bar, flat: one series, a per-datum status hue (the
 *  spec reviewer's reproduction, the real builder's input) */
const VERDICTS: CountsBarData = {
  source: 'runs',
  groupBy: 'verdict',
  buckets: [
    { key: 'failed', testRuns: 10 },
    { key: 'passed', testRuns: 5 },
    { key: 'no-results', testRuns: 1 },
    { key: 'no value', testRuns: 2 },
  ],
}

/** THE HOVERED DATUM: `passed`, whose fill the finding read wrong after
 *  the switch (it wore `failed`'s fill at rest and the axis text's under a
 *  hover) */
const HOVERED = { series: 0, datum: 1 }

/** the same answer after an interval refresh (`boardRefresh.ts` is that
 *  update): one count moved, the same element reused */
const REFRESHED: CountsBarData = {
  ...VERDICTS,
  buckets: VERDICTS.buckets.map((b) => (b.key === 'passed' ? { ...b, testRuns: 7 } : b)),
}

/** a two-level grouping whose deeper level the status law does not know, so
 *  the series wear the INDEX-KEYED fallback (`countsModel`'s
 *  `pal[i % pal.length]` over the names' first appearance) */
const TWO_LEVEL = 'os,owner'
const BY_OWNER = (rows: [string, number][]): CountsBarData => ({
  source: 'runs',
  groupBy: TWO_LEVEL,
  buckets: rows.map(([key, testRuns]) => ({ key, parts: key.split(' · '), testRuns })),
})
/** before: two owners, `alice` at index 0 */
const OWNERS_BEFORE = BY_OWNER([
  ['linux · alice', 3],
  ['linux · bob', 2],
  ['mac · alice', 4],
  ['mac · bob', 1],
])
/** after: a group APPEARS FIRST (`zoe`), so every existing series' index
 *  — and hue — moves (`alice` 0 → 1, `bob` 1 → 2) */
const OWNERS_AFTER = BY_OWNER([
  ['linux · zoe', 5],
  ['linux · alice', 3],
  ['linux · bob', 2],
  ['mac · zoe', 2],
  ['mac · alice', 4],
  ['mac · bob', 1],
])

// ── P2: the sequence on the engine itself ────────────────────────────────

/** the engine animates here — the control every case owes: without it the
 *  universal transition never runs and the pin would pass on the unfixed
 *  tree (ssr: true is load-bearing) */
function expectTheEngineAnimates(chart: EChartsType): void {
  const first = engineOf(chart).getSeriesByIndex(0)
  expect(
    first.isAnimationEnabled(),
    'the engine animates here (the control: an engine that does not animate never runs the universal transition, and this pin would pass on the unfixed tree)',
  ).toBe(true)
  expect(
    first.get('universalTransition'),
    'the series carries the universal transition flag (the engine’s own read of the option)',
  ).toBeTypeOf('boolean')
}

/** THE HOVER'S RELEASE, then an update of the same element: `highlight` on
 *  the datum, a wait past the state transition, `downplay`, the same wait,
 *  then the second option */
async function hoverThenUpdate(before: BuiltOption, after: BuiltOption, when: string): Promise<void> {
  const chart = mountEngine()
  try {
    chart.setOption(plain(before))
    await settle(SETTLED)
    expectTheEngineAnimates(chart)
    chart.dispatchAction({ type: 'highlight', seriesIndex: HOVERED.series, dataIndex: HOVERED.datum })
    await settle(SETTLED)
    chart.dispatchAction({ type: 'downplay', seriesIndex: HOVERED.series, dataIndex: HOVERED.datum })
    await settle(SETTLED)
    chart.setOption(plain(after))
    await settle(SETTLED)
    expectEveryMarkItsHue(readMarks(chart, after), when)
  } finally {
    chart.dispose()
  }
}

describe('P1 — the block (Z1): chartAnim() makes the chart’s hover states instant under reduced motion', () => {
  it('under prefers-reduced-motion: reduce the block carries stateAnimation with duration 0', () => {
    const restore = stubReducedMotion(true)
    try {
      expect(block().stateAnimation).toEqual({ duration: 0 })
      expect(block().animationDurationUpdate).toBe(0)
    } finally {
      restore()
    }
  })

  it('at the default motion the block carries no stateAnimation key (the engine’s 300ms stays)', () => {
    const restore = stubReducedMotion(false)
    try {
      const anim = block()
      expect('stateAnimation' in anim, 'no stateAnimation key at the default motion').toBe(false)
      expect(anim.animationDurationUpdate).toBe(200)
    } finally {
      restore()
    }
  })
})

describe('P2 — the sequence on the engine itself (the vendored ECharts, server-side mode, real timers, reduced motion)', () => {
  it('(1) the hover, then a switch: the downplayed datum keeps its own hue as its fill after the Horizontal bars option lands by a plain merge', async () => {
    const restore = stubReducedMotion(true)
    try {
      const bars = countsBarOption(VERDICTS, CTX('bars'))
      const horizontal = countsBarOption(VERDICTS, CTX('horizontal-bars'))
      // the input is the builder's own: one series, the same stable id in
      // both forms (the morph's partner), the status hue on every datum
      expect(bars.series).toHaveLength(1)
      expect(bars.series[0]!.id).toBe(horizontal.series[0]!.id)
      expect((bars.series[0]!.data[HOVERED.datum] as { itemStyle: { color: string } }).itemStyle.color).toBe(CHART_STATUS_PALETTE.light.passed)
      await hoverThenUpdate(bars, horizontal, 'after the switch')
    } finally {
      restore()
    }
  })

  it('(2) the hover, then a data update: the same datum keeps its own hue after the Bars option lands again with one count changed', async () => {
    const restore = stubReducedMotion(true)
    try {
      await hoverThenUpdate(countsBarOption(VERDICTS, CTX('bars')), countsBarOption(REFRESHED, CTX('bars')), 'after the data update')
    } finally {
      restore()
    }
  })

  it('(3) the hue shift, no hover: after a group appears first, every datum wears its NEW index-keyed hue as its fill', async () => {
    const restore = stubReducedMotion(true)
    try {
      const before = countsBarOption(OWNERS_BEFORE, CTX('bars'))
      const after = countsBarOption(OWNERS_AFTER, CTX('bars'))
      // the input is the builder's own: the same series ids in both, every
      // existing one in a MOVED hue (the index-keyed ramp over the names)
      const hueOf = (opt: BuiltOption, name: string): string | undefined => opt.series.find((s) => s.name === name)?.itemStyle?.color
      for (const name of ['alice', 'bob']) {
        expect(hueOf(before, name), `${name} has a hue before`).toBeTruthy()
        expect(hueOf(after, name), `${name}'s hue moves`).not.toBe(hueOf(before, name))
      }
      expect(after.series.map((s) => s.name)).toEqual(['zoe', 'alice', 'bob'])

      const chart = mountEngine()
      try {
        chart.setOption(plain(before))
        await settle(SETTLED)
        expectTheEngineAnimates(chart)
        // the pointer never on the chart: the update alone
        chart.setOption(plain(after))
        await settle(SETTLED)
        expectEveryMarkItsHue(readMarks(chart, after), 'after the hue shift')
      } finally {
        chart.dispose()
      }
    } finally {
      restore()
    }
  })
})

describe('P4 — the flag (Z5): the four sites write universalTransition from the same motion probe', () => {
  const RUN: LatestRun = {
    testrunId: 'run_01M8YRG0X4TY4E9GTN1077W9A8',
    title: 'Nightly',
    createdAt: 1,
    counts: { passed: 8, failed: 2, broken: 0, skipped: 1, unknown: 0, total: 11, flaky: 0, knownFails: 0, newFails: 2 },
  }
  const METRIC = {
    series: [
      { group: 'duration', points: [{ capturedAt: 1, value: 2 }, { capturedAt: 2, value: 3 }] },
      { group: 'size', points: [{ capturedAt: 1, value: 5 }, { capturedAt: 2, value: 1 }] },
    ],
  }

  /** one builder that reaches each site (design 5) */
  const sites = (): [string, BuiltOption][] => [
    ['renderPlot (countsBarOption)', countsBarOption(VERDICTS, CTX('bars'))],
    ['leveledPieOption’s ring (groupedPieOption, two levels)', groupedPieOption(OWNERS_AFTER, { scheme: 'light' })],
    ['pieOption (verdictPieOption)', verdictPieOption(RUN, { scheme: 'light' })],
    ['metricLineOption', metricLineOption(METRIC, { scheme: 'light' })],
  ]

  it('under reduced motion no series the four sites emit carries the universal transition', () => {
    const restore = stubReducedMotion(true)
    try {
      for (const [site, opt] of sites()) {
        expect(opt.series.length, `${site}: series to read`).toBeGreaterThan(0)
        expect(
          opt.series.map((s) => s.universalTransition),
          `${site}: universalTransition under reduced motion`,
        ).toEqual(opt.series.map(() => false))
      }
    } finally {
      restore()
    }
  })

  it('at the default motion every series the four sites emit carries it (the morph stays)', () => {
    const restore = stubReducedMotion(false)
    try {
      for (const [site, opt] of sites()) {
        expect(
          opt.series.map((s) => s.universalTransition),
          `${site}: universalTransition at the default motion`,
        ).toEqual(opt.series.map(() => true))
      }
    } finally {
      restore()
    }
  })
})
