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
import { use } from 'echarts/core'
import { BarChart, CustomChart, GaugeChart, LineChart, PieChart } from 'echarts/charts'
import {
  DataZoomComponent,
  DatasetComponent,
  GridComponent,
  LegendComponent,
  TooltipComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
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

export { VChart }
