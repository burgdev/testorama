<script setup lang="ts">
/**
 * The plot renderer (add-metric-history slice 2): a thin VChart wrapper.
 * All option assembly and the render-sanitize pass live in
 * lib/metricCharts (pure, unit-tested); this component only mounts the
 * canvas, resizes with its container and reacts to theme changes (the
 * canvas keeps its pixels — a redraw on data-theme flips text colors).
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { VChart, CHART_TEXT_STYLE } from '@/lib/echartsCore'
import { useTheme } from '@/composables/useTheme'

const props = defineProps<{
  /** fully composed + sanitized ECharts option */
  option: Record<string, unknown>
  height?: string
  /** loading veil over a mounted canvas (filter changes refetch) */
  loading?: boolean
}>()

const { resolved } = useTheme()

const TEXT = {
  light: '#3b424b',
  dark: '#c6cdd5',
} as const
const GRID = {
  light: 'rgba(59,66,75,0.14)',
  dark: 'rgba(198,205,213,0.16)',
} as const

/** theme-aware text color injection: axis labels stay legible after a
 *  scheme flip without a second chart instance. */
const themed = computed(() => {
  const axisCommon = {
    axisLine: { lineStyle: { color: GRID[resolved.value] } },
    axisLabel: { color: TEXT[resolved.value] },
    splitLine: { lineStyle: { color: GRID[resolved.value] } },
  }
  return {
    ...props.option,
    textStyle: { color: TEXT[resolved.value], ...CHART_TEXT_STYLE, ...(props.option.textStyle as object | undefined) },
    xAxis: { ...(props.option.xAxis as object | undefined), ...axisCommon },
    yAxis: { ...(props.option.yAxis as object | undefined), ...axisCommon },
  }
})

// theme flip → force a full re-render (themed is a new object each time,
// but setOption merges — the axisLabel color change needs the redraw)
const renderKey = ref(0)
watch(resolved, () => {
  renderKey.value++
})
onBeforeUnmount(() => {
  renderKey.value++
})
</script>

<template>
  <div
    class="mplot"
    :style="{ height: height ?? '360px' }"
    data-testid="metric-plot"
  >
    <VChart
      :key="renderKey"
      :option="themed"
      :autoresize="true"
      :loading="!!loading"
      auto-update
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
