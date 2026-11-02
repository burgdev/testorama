/**
 * ECharts registration (add-metric-history slice 2) — the ONLY place the
 * chart library is wired. echarts/core + per-feature registration keeps
 * the bundle to what the metrics views actually render:
 *
 *   charts      LineChart (numbers + categorical steps), GaugeChart
 *               (scalar summaries), CustomChart (state timeline lanes)
 *   components  Grid, Tooltip, Legend (grouped series), DataZoom (window
 *               scrubbing), Dataset (encode-bearing stored prefs)
 *   renderer    CanvasRenderer
 *
 * Views import VChart from HERE, never from 'vue-echarts' directly — a
 * second import path would silently bypass the registration.
 */
import { use } from 'echarts/core'
import { CustomChart, GaugeChart, LineChart } from 'echarts/charts'
import {
  DataZoomComponent,
  DatasetComponent,
  GridComponent,
  LegendComponent,
  TooltipComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import VChart from 'vue-echarts'

use([
  LineChart,
  GaugeChart,
  CustomChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  DatasetComponent,
  CanvasRenderer,
])

export { VChart }
