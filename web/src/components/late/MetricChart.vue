<script setup lang="ts">
/**
 * MetricPlot's canvas: the part of the plot that needs the chart engine, so
 * it is loaded late (openspec improve-web-performance, R6).
 *
 * add-dashboard-refactoring §6.2/§6.5: the canvas re-pixels on a scheme
 * flip through the REGISTERED tor theme (`:theme` — vue-echarts re-inits
 * on a theme-name change, replacing the old renderKey remount) and the
 * hardcoded axis hexes are gone — the theme carries the token colors.
 * SERIES_EMPHASIS is injected runtime-side into every series (stored
 * options may override emphasis key-by-key; the blur floor survives).
 */
import { computed } from 'vue'
import { VChart, SERIES_EMPHASIS, chartAnim, useChartTheme } from '@/lib/echartsCore'

const props = defineProps<{
  /** fully composed + sanitized ECharts option */
  option: Record<string, unknown>
  /** loading veil over a mounted canvas (filter changes refetch) */
  loading?: boolean
}>()

const { chartTheme } = useChartTheme()

/** SERIES_EMPHASIS floor under every bar/line series (§6.5): ECharts'
 * default blur dims non-hovered series to ~0.1; 0.55 keeps them
 * readable. A stored option's own emphasis still wins (spread order).
 * chartAnim rides AFTER the stored option (S1b fix round, review
 * finding 4): stored prefs never opt out of the §6.4 motion law —
 * ECharts' default 1000ms and its animation under reduced motion are
 * both gone, at this mount and in metricCharts' composed options. */
const themed = computed(() => {
  const option = props.option as { series?: Record<string, unknown>[] }
  return {
    ...props.option,
    ...chartAnim(),
    series: (option.series ?? []).map((s) => ({ ...SERIES_EMPHASIS, ...s })),
  }
})
</script>

<template>
  <VChart
    :option="themed"
    :theme="chartTheme"
    :autoresize="true"
    :loading="!!loading"
    auto-update
  />
</template>
