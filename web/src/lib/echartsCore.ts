/**
 * ECharts registration (add-metric-history slice 2; EXTENDED by M5
 * dashboards) — the ONLY place the chart library is wired. echarts/core
 * + per-feature registration keeps the bundle to what the views render:
 *
 *   charts      LineChart (numbers + categorical steps), GaugeChart
 *               (scalar summaries), CustomChart (state timeline lanes),
 *               BarChart + PieChart (M5 dashboard widgets: stacked verdict
 *               trends, counts bars, verdict pies)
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

/** ECharts renders to canvas — CSS never reaches it, so chart text
 * falls back to the canvas default font unless every option says
 * otherwise. THE UI FONT (DESIGN.md: IBM Plex Sans everywhere) rides
 * this root textStyle; the three VChart mounts (MetricPlot,
 * WidgetRenderer, RunOverviewView) spread it so axis labels, legends
 * and tooltips match the page (ux-overhaul P2: non-Plex ECharts). */
export const CHART_TEXT_STYLE = {
  fontFamily: "'IBM Plex Sans', 'Segoe UI', system-ui, sans-serif",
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
  }
  const axes = {
    axisLabel: { color: v.textSecondary },
    axisLine: { lineStyle: { color: v.borderDefault } },
    axisTick: { lineStyle: { color: v.borderDefault } },
    splitLine: { lineStyle: { color: v.borderSubtle } },
    nameTextStyle: { color: v.textMuted },
  }
  return {
    color: CATEGORICAL_PALETTE[activeChartScheme()],
    textStyle: { ...CHART_TEXT_STYLE, fontSize: 13, color: v.textSecondary },
    legend: { textStyle: { color: v.textSecondary }, inactiveColor: v.borderStrong },
    categoryAxis: axes,
    valueAxis: axes,
    timeAxis: axes,
    tooltip: {
      backgroundColor: v.bgOverlay,
      borderColor: v.borderDefault,
      textStyle: { color: v.textPrimary },
      // no extraCssText: tooltips render richText (the metricCharts
      // hardening), which this theme must not override
      extraCssText: '',
    },
    axisPointer: { shadowStyle: { color: v.accentBgSubtle } },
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
