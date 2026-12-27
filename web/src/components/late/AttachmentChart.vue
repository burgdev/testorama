<script setup lang="ts">
/** an attachment's chart: the one part of the preview that needs the chart
 *  engine, so it is loaded late (openspec improve-web-performance, R6) */
import { VChart, useChartTheme } from '@/lib/echartsCore'

defineProps<{ option: Record<string, unknown> }>()

/** every VChart here reads the registered tor theme (§6.2): axis/legend
 *  text follows the scheme and re-pixels on flips */
const { chartTheme } = useChartTheme()
</script>

<template>
  <VChart
    :option="option"
    :theme="chartTheme"
    autoresize
  />
</template>
