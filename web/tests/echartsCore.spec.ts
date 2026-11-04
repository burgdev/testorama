/**
 * ECharts registration pin (metric-s2 review F1): the render-hardening in
 * metricCharts.ts forces richText tooltips, and the trust chain for that
 * ends HERE — the exact feature set registered with echarts/core. The set
 * is asserted explicitly so the sanitize pass never rests on the
 * environment fact "only what we register can render": a stray addition
 * (or a re-vendor pulling in the full bundle) trips this test, and
 * SVGRenderer must never join (it re-opens the HTML/foreignObject sink
 * surface the hardening closes for canvas).
 */
import { describe, expect, it } from 'vitest'
import { REGISTERED } from '@/lib/echartsCore'
import { BarChart, CustomChart, GaugeChart, LineChart, PieChart } from 'echarts/charts'
import {
  DataZoomComponent,
  DatasetComponent,
  GridComponent,
  LegendComponent,
  TooltipComponent,
} from 'echarts/components'
import { CanvasRenderer, SVGRenderer } from 'echarts/renderers'

describe('echartsCore registration (frozen set)', () => {
  it('REGISTERED is frozen — the set cannot drift by mutation', () => {
    expect(Object.isFrozen(REGISTERED)).toBe(true)
  })

  it('REGISTERED is exactly charts + components + CanvasRenderer, in order', () => {
    expect([...REGISTERED]).toEqual([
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
    ])
  })

  it('contains no SVGRenderer (foreignObject/HTML sink stays closed)', () => {
    expect(REGISTERED).not.toContain(SVGRenderer)
  })
})
