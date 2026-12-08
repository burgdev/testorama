/**
 * ECharts registration (add-metric-history slice 2; EXTENDED by M5
 * dashboards) — the ONLY place the chart library is wired. echarts/core
 * + per-feature registration keeps the bundle to what the views render:
 *
 *   charts      LineChart (numbers + categorical steps), GaugeChart
 *               (scalar summaries), CustomChart (state timeline lanes),
 *               BarChart + PieChart (M5 dashboard widgets: stacked verdict
 *               trends, counts bars, verdict pies)
 *   features    UniversalTransition (improve-dashboards design 3: a
 *               chart form switch MORPHS between forms at the update
 *               duration — 24,700 raw / ~6.3 KB gzip, ruled in)
 *   components  Grid, Tooltip, Legend (grouped series), DataZoom (window
 *               scrubbing), Dataset (encode-bearing stored prefs)
 *   renderer    CanvasRenderer
 *
 * Views import VChart from HERE, never from 'vue-echarts' directly — a
 * second import path would silently bypass the registration.
 *
 * REGISTERED (below) is the FROZEN registration set, exported for the
 * pin test (tests/echartsCore.spec.ts, metric-s2 review F1): the render
 * hardening in metricCharts.ts must not rest on "only what we register
 * can render" — the set is asserted explicitly, and SVGRenderer must
 * never join it (it would re-open the HTML/foreignObject surface).
 */
import { use, registerTheme } from 'echarts/core'
import { BarChart, CustomChart, GaugeChart, LineChart, PieChart } from 'echarts/charts'
import {
  DataZoomComponent,
  DatasetComponent,
  GridComponent,
  LegendComponent,
  TooltipComponent,
} from 'echarts/components'
import { UniversalTransition } from 'echarts/features'
import { CanvasRenderer } from 'echarts/renderers'
import { watch, computed, type ComputedRef } from 'vue'
import { useTheme } from '@/composables/useTheme'
import { CATEGORICAL_PALETTE } from '@/styles/statusPalette'
import VChart from 'vue-echarts'

const REGISTRATION = [
  LineChart,
  GaugeChart,
  CustomChart,
  BarChart,
  PieChart,
  UniversalTransition,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  DatasetComponent,
  CanvasRenderer,
]

/** the exact feature set handed to use() — frozen so a stray mutation
 *  cannot silently desync it from what the views render with. */
export const REGISTERED: readonly unknown[] = Object.freeze([...REGISTRATION])

use(REGISTRATION)

/** the UI font rides this root textStyle; the three VChart mounts
 * (MetricPlot, WidgetRenderer, RunOverviewView) spread it so axis
 * labels, legends and tooltips match the page (ux-overhaul P2:
 * non-Plex ECharts). */
export const CHART_TEXT_STYLE = {
  fontFamily: "'IBM Plex Sans', 'Segoe UI', system-ui, sans-serif",
} as const

/** the mono voice for NUMBERS on charts (§5.1.3: axis labels at
 * --tor-text-min, mono for numbers — ids, durations and counts are
 * the instrument's voice, DESIGN.md); canvas cannot resolve CSS vars,
 * so the stack rides this literal next to CHART_TEXT_STYLE */
export const CHART_MONO_TEXT_STYLE = {
  fontFamily: "'JetBrains Mono', ui-monospace, monospace",
} as const

// ── THE MOTION CONSTANTS (§6.1, add-design-system S1b) ─────────────────

export interface ChartMotion {
  /** first draw: left to right over 600ms (0 under reduced motion) */
  readonly draw: number
  /** data updates morph over 200ms (0 under reduced motion) */
  readonly update: number
  /** echarts' own AnimationEasing vocabulary (quarticOut | linear);
   *  the union — not bare string — so option objects stay assignable
   *  to ECBasicOption (typed during the fix-case-view-parity gate
   *  round: the build broke on string) */
  readonly easing: 'quarticOut' | 'linear'
}

/** canvas cannot resolve CSS vars, so the §6.1 token table rides
 *  these literals — read through GETTERS so the reduced-motion probe
 *  is evaluated per option build (a user toggling the OS preference
 *  mid-session is picked up on the next data/theme render, not the
 *  next page load). `MOTION` matches the design table exactly:
 *  draw 600 / update 200 / quarticOut, all zeroed (linear) under
 *  prefers-reduced-motion (§6.4: no animation under reduced motion). */
function reducedMotion(): boolean {
  try {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches
  } catch {
    return false // no DOM (SSR-ish harness): the visual language applies
  }
}

export const MOTION: ChartMotion = {
  get draw() {
    return reducedMotion() ? 0 : 600
  },
  get update() {
    return reducedMotion() ? 0 : 200
  },
  get easing() {
    return reducedMotion() ? 'linear' : 'quarticOut'
  },
}

/** the block `chartAnim()` returns: the MOTION table as an ECharts option
 *  spread (S1b), and under reduced motion alone the state animation
 *  (fix-chart-hover-after-form-switch design 4, guard 1). */
export interface ChartAnim {
  /** first draw: left to right over 600ms (0 under reduced motion) */
  readonly animationDuration: number
  /** data updates morph over 200ms (0 under reduced motion) */
  readonly animationDurationUpdate: number
  readonly animationEasing: ChartMotion['easing']
  readonly animationEasingUpdate: ChartMotion['easing']
  /** PRESENT UNDER REDUCED MOTION ALONE: the chart's STATE transitions —
   *  the emphasis a hover gives a mark, and its release — at duration 0.
   *  zrender applies a state as a TRANSITION at the engine's own
   *  `stateAnimation` (300ms by default), a key this block never named, so
   *  the hover states kept animating under reduced motion while the draw
   *  and the update were zeroed — the one motion the §6.4 law escaped.
   *  WHY IT IS A FIX AND NOT ONLY THE LAW: the transition rewrites the
   *  mark's fill in the engine's `rgba(...)` string form, and a morph at a
   *  zero update duration that starts from a fill unlike the datum's own
   *  `#hex` writes a fill the canvas cannot parse (`rgba(0,0,0,NaN)`),
   *  which it then paints in the colour before it (design 2). Instant, the
   *  emphasis is applied on a copy of the datum's style and the release
   *  restores it: the morph's string compare finds the two fills alike.
   *  Absent at the default motion — the engine's 300ms stays. */
  readonly stateAnimation?: { readonly duration: 0 }
}

/** the MOTION table as an ECharts option SPREAD — the one mapping
 * every chart mount and option builder shares (S1b fix round,
 * review finding 4: ANIM() lived only in dashboardCharts, so the
 * report donut/trend and the metric surfaces kept ECharts' default
 * 1000ms and animated under reduced motion, breaking §6.4). Spread
 * it at option level: `...chartAnim()`; evaluated per build, so the
 * reduced-motion getters apply at each render. Under reduced motion
 * the hover states are instant too (`ChartAnim.stateAnimation`). */
export function chartAnim(): ChartAnim {
  const block: ChartAnim = {
    animationDuration: MOTION.draw,
    animationDurationUpdate: MOTION.update,
    animationEasing: MOTION.easing,
    animationEasingUpdate: MOTION.easing,
  }
  // the same probe the getters read, once per build: under reduced
  // motion the state transitions join the draw and the update at zero
  return reducedMotion() ? { ...block, stateAnimation: { duration: 0 } } : block
}

/** THE CHART LANGUAGE (§5.1.3: thin, exact, quiet grid) — the numeric
 *  constants canvas needs because it cannot read tokens. Lines 1.5px;
 *  area fills 12% alpha; bars 2px top radius (per stack: the TOP
 *  segment only — see chartChrome.bar); the stack gap 1px. */
export const CHART_LANGUAGE = {
  lineWidth: 1.5,
  areaFillOpacity: 0.12,
  barTopRadius: 2,
  stackGapWidth: 1,
  /** the y-axis number-label size: --tor-text-min is 12px app-wide
   *  (parse with a fallback — chartVar returns the raw string) */
  axisNumberSize: 12,
} as const

// ── chart chrome: ECharts reads the theme (add-dashboard-refactoring §6.2) ────────────

/**
 * ECharts renders to canvas — CSS never reaches it, so chart text
 * falls back to the library default grays (#6E7079 axis labels,
 * #333 legends) which FAIL contrast on our dark surfaces (3.54:1 /
 * 1.38:1 measured). chartChrome resolves the page's own semantic vars
 * through getComputedStyle and feeds them to a REGISTERED THEME so
 * axis text, legends, tooltips and pointer bands follow the scheme.
 *
 * Resolution is live (not captured at build time): registerTorChartThemes()
 * re-reads on every scheme flip and re-registers both theme names, so a
 * runtime token change is picked up too.
 */
export type ChartScheme = 'light' | 'dark'

/** jsdom/no-DOM fallbacks: the two brand.css text steps (light scheme) —
 *  tests assert shapes, never rendered pixels. */
const CHROME_FALLBACK = {
  textPrimary: '#15201f',
  textSecondary: '#46514f',
  textMuted: '#5f6b6a',
  borderSubtle: '#e3e8e8',
  borderDefault: '#cdd5d5',
  borderStrong: '#aab5b5',
  bgOverlay: '#ffffff',
  accentBgSubtle: 'rgba(4, 108, 115, 0.1)',
} as const

export interface ChartChrome {
  /** the categorical series palette (fix-b2-tokens B2-05): DESIGN.md's
   * declared ramp (spring, teal, amber, violet, rose, sky, slate, lime),
   * set as the registered theme's color array so every series WITHOUT
   * an explicit color takes it in declaration order — ECharts' own
   * default blue/green palette can never leak through again. */
  color: string[]
  textStyle: { fontFamily: string; fontSize: number; color: string }
  legend: { textStyle: { color: string }; inactiveColor: string }
  categoryAxis: Record<string, unknown>
  valueAxis: Record<string, unknown>
  timeAxis: Record<string, unknown>
  tooltip: Record<string, unknown>
  axisPointer: Record<string, unknown>
  /** THE CHART LANGUAGE (§5.1.3, S1b): theme-level series defaults —
   *  lines draw at 1.5px; bars carry the 1px stack gap (the border
   *  in the pane's own surface color). The 2px top radius is NOT a
   *  theme value (it belongs to the bar's top edge, not every
   *  segment — see chartChrome.bar) */
  line: Record<string, unknown>
  bar: Record<string, unknown>
}

/** resolve one CSS var from the documentElement — the seam canvas
 *  charts go through (var() never reaches canvas). Exported for
 *  dashboardCharts' rich-text label styles (§6.4). */
export function chartVar(name: string, fallback: string): string {
  try {
    const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
    // var() indirections the browser reports literally (e.g. private
    // mode) fall back — canvas needs a concrete color
    return v && !v.startsWith('var(') ? v : fallback
  } catch {
    return fallback
  }
}

/** the shared axis/tooltip/legend chrome built from the resolved vars */
export function chartChrome(_scheme: ChartScheme): ChartChrome {
  void _scheme // the vars already resolve per the ACTIVE data-theme; see header
  const v = {
    textPrimary: chartVar('--color-text-primary', CHROME_FALLBACK.textPrimary),
    textSecondary: chartVar('--color-text-secondary', CHROME_FALLBACK.textSecondary),
    textMuted: chartVar('--color-text-muted', CHROME_FALLBACK.textMuted),
    borderSubtle: chartVar('--color-border-subtle', CHROME_FALLBACK.borderSubtle),
    borderDefault: chartVar('--color-border-default', CHROME_FALLBACK.borderDefault),
    borderStrong: chartVar('--color-border-strong', CHROME_FALLBACK.borderStrong),
    bgOverlay: chartVar('--color-bg-overlay', CHROME_FALLBACK.bgOverlay),
    accentBgSubtle: chartVar('--color-accent-bg-subtle', CHROME_FALLBACK.accentBgSubtle),
    bgPrimary: chartVar('--color-bg-primary', '#f6f8f8'),
  }
  // THE CHART LANGUAGE (§5.1.3, S1b): thin, exact, quiet grid. Grid
  // lines are DASHED --color-border-subtle hairlines on the Y AXIS
  // ONLY; the value axis drops its own line (no chart borders — the
  // plot is not a box); number labels print in the mono voice at
  // --tor-text-min (12px) so counts/durations read as the
  // instrument's, while category labels stay Plex.
  const axes = {
    axisLabel: { color: v.textSecondary },
    axisLine: { lineStyle: { color: v.borderDefault } },
    axisTick: { lineStyle: { color: v.borderDefault } },
    splitLine: { lineStyle: { color: v.borderSubtle } },
    nameTextStyle: { color: v.textMuted },
  }
  const valueAxes = {
    ...axes,
    axisLabel: {
      ...axes.axisLabel,
      ...CHART_MONO_TEXT_STYLE,
      fontSize: CHART_LANGUAGE.axisNumberSize,
    },
    // the y baseline is a chart border — the quiet grid replaces it
    axisLine: { show: false },
    splitLine: {
      lineStyle: { color: v.borderSubtle, width: 1, type: 'dashed' },
    },
  }
  const categoryAxes = {
    ...axes,
    // grid hairlines live on the value axis only
    splitLine: { show: false },
  }
  return {
    color: CATEGORICAL_PALETTE[activeChartScheme()],
    textStyle: { ...CHART_TEXT_STYLE, fontSize: 13, color: v.textSecondary },
    legend: { textStyle: { color: v.textSecondary }, inactiveColor: v.borderStrong },
    categoryAxis: categoryAxes,
    valueAxis: valueAxes,
    // the time axis is an X axis in every current mount (metric-line):
    // the category treatment — baseline kept, no grid hairlines, Plex
    // labels (dates, not bare numbers)
    timeAxis: categoryAxes,
    tooltip: {
      backgroundColor: v.bgOverlay,
      borderColor: v.borderDefault,
      textStyle: { color: v.textPrimary },
      // no extraCssText: tooltips render richText (the metricCharts
      // hardening), which this theme must not override
      extraCssText: '',
    },
    axisPointer: { shadowStyle: { color: v.accentBgSubtle } },
    // theme-level series defaults (§5.1.3): every line 1.5px; every
    // bar carries the 1px stack gap in the pane surface color (a
    // chart on another surface overrides borderColor — rare, and 1px
    // off-surface is invisible). NO borderRadius here (S1b fix
    // round, review finding 5): a theme-level radius rounds EVERY
    // segment of a stacked bar — each stack member notched — while
    // §5.1.3 rounds the BAR (the whole column's top edge). The
    // radius is applied per stack by the builders that know their
    // order (stackTopData in dashboardCharts) and per single-series
    // bars (countsBarOption); stored/custom options render square
    // tops, which is the honest default for unknown stacking.
    line: { lineStyle: { width: CHART_LANGUAGE.lineWidth } },
    bar: {
      itemStyle: {
        borderWidth: CHART_LANGUAGE.stackGapWidth,
        borderColor: v.bgPrimary,
      },
    },
  }
}

/** the registered theme names, keyed on the composable's resolved scheme */
export function torChartThemeName(scheme: ChartScheme): string {
  return `tor-${scheme}`
}

/** the ACTIVE scheme for chart-side palette feeds (canvas cannot read
 *  CSS vars): the same data-theme attribute the computed styles resolve
 *  through — the authoritative answer for "which categorical ramp".
 *  Exported for metricCharts' lane colors (B2-05). */
export function activeChartScheme(): ChartScheme {
  try {
    return document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light'
  } catch {
    return 'light'
  }
}

/** (re-)register both tor themes with the CURRENTLY resolved vars. Both
 *  names carry the same values on purpose: a theme is only ever mounted
 *  while its scheme is active, and every flip re-registers before the
 *  charts re-init — see useChartTheme(). */
export function registerTorChartThemes(): void {
  const chrome = chartChrome('light')
  // the categorical ramp rides the ACTIVE scheme (canvas palette feed —
  // B2-05; re-registered on every flip like the chrome vars)
  registerTheme(torChartThemeName('light'), { ...chrome, color: CATEGORICAL_PALETTE[activeChartScheme()] })
  registerTheme(torChartThemeName('dark'), { ...chrome, color: CATEGORICAL_PALETTE[activeChartScheme()] })
}

try {
  registerTorChartThemes()
} catch {
  /* registerTheme before a DOM exists (SSR-ish harness): first mount re-runs */
}

/** every VChart mount reads its theme through this composable: it keeps
 *  the registered themes in sync with the scheme flip and returns the
 *  name to bind (`:theme="chartTheme"`). vue-echarts re-inits on a
 *  theme-name change, which is what repaints canvas pixels. */
export function useChartTheme(): { chartTheme: ComputedRef<string> } {
  const { resolved } = useTheme()
  // register at SETUP too (review fix): a chart mounting before CSS vars
  // apply (or an early reapplyTheme correcting data-theme after import)
  // would otherwise bind a stale scheme until the first flip
  try {
    registerTorChartThemes()
  } catch {
    /* no DOM yet: the watcher's flip re-registers */
  }
  watch(resolved, () => registerTorChartThemes())
  return { chartTheme: computed(() => torChartThemeName(resolved.value)) }
}

/**
 * SERIES_EMPHASIS (add-dashboard-refactoring §6.5): ECharts' default
 * blur on `focus: 'series'` dims the non-hovered series to ~0.1 — the
 * "barely visible columns" complaint. Blurring to 0.55 keeps them
 * readable while the focused series still stands out. Spread into
 * every bar/line series; the pie builder carries its own (scale pop).
 */
export const SERIES_EMPHASIS = {
  emphasis: { focus: 'series', blurScope: 'coordinateSystem' },
  blur: {
    itemStyle: { opacity: 0.55 },
    lineStyle: { opacity: 0.5 },
    areaStyle: { opacity: 0.3 },
    label: { opacity: 0.7 },
  },
} as const

export { VChart }
