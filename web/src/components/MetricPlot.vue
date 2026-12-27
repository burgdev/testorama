<script setup lang="ts">
/**
 * The plot renderer (add-metric-history slice 2): the plot's box. All option
 * assembly and the render-sanitize pass live in lib/metricCharts (pure,
 * unit-tested); the canvas itself (components/late/MetricChart) needs the
 * chart engine and lands late into this box, whose height is held from the
 * first frame (openspec improve-web-performance, R6).
 */
import { LateMetricChart } from '@/components/late/parts'

defineProps<{
  /** fully composed + sanitized ECharts option */
  option: Record<string, unknown>
  height?: string
  /** loading veil over a mounted canvas (filter changes refetch) */
  loading?: boolean
}>()
</script>

<template>
  <div
    class="mplot"
    :style="{ height: height ?? '360px' }"
    data-testid="metric-plot"
  >
    <LateMetricChart
      :option="option"
      :loading="!!loading"
    />
  </div>
</template>

<style scoped>
.mplot {
  width: 100%;
  min-height: 120px;
  position: relative;
}
.mplot :deep(canvas) {
  outline: none;
}
</style>
