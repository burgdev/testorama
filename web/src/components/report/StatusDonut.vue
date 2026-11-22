<script setup lang="ts">
/**
 * StatusDonut (fix-case-view-parity, the opus UX review P0-2): the run
 * overview's summary donut — ECharts pie, radius 70/90%, the center
 * pass-share figure — pulled out of RunOverviewView into the ONE
 * shared component so every summary card wears the SAME ring (the
 * case overview feeds it the case counts). One palette law: the ring
 * reads the CHART-status hexes like every chart (CHART_STATUS_PALETTE
 * — the dark entries in BOTH schemes, the 2026-11-22 ruling), never a
 * hand-rolled conic or an inset box-shadow impostor (the review's
 * finding: the shadow ring painted the wrong arc).
 */
import { computed } from 'vue'
import { VChart, CHART_TEXT_STYLE, chartAnim, useChartTheme } from '@/lib/echartsCore'
import { CHART_STATUS_PALETTE } from '@/styles/statusPalette'

const props = withDefaults(
  defineProps<{
    /** the status counts feeding the ring (passed leads the story) */
    passed: number
    failed: number
    broken: number
    skipped: number
    /** unknown rides only when the caller's census carries it */
    unknown?: number
    /** the center figure (the pass share, 0..100); null → the em dash */
    pct?: number | null
    /** the center figure's caption ("passed" / "passing") */
    label: string
  /** the ring's accessible sentence (the counts narrative; rendered
   *  as role=img's aria-label — aria-* prefixes can never be prop
   *  names, Vue keeps those as attributes) */
  summary: string
  }>(),
  { unknown: 0, pct: null },
)

const { chartTheme } = useChartTheme()

const option = computed(() => {
  // THE CHART-STATUS RULING (2026-11-22): the ring reads the FIXED
  // chart-status palette — the DARK entries in BOTH schemes (the light
  // STATUS_PALETTE entries are AA text steps, not marks). passed is
  // GREEN, never the brand teal; broken stays the salmon override; and
  // every status hue is identical across themes.
  const colors = CHART_STATUS_PALETTE
  const data = [
    { value: props.passed, itemStyle: { color: colors.passed } },
    { value: props.failed, itemStyle: { color: colors.failed } },
    { value: props.broken, itemStyle: { color: colors.broken } },
    { value: props.skipped, itemStyle: { color: colors.skipped } },
    ...(props.unknown > 0
      ? [{ value: props.unknown, itemStyle: { color: colors.unknown } }]
      : []),
  ].filter((d) => d.value > 0)
  return {
    textStyle: { ...CHART_TEXT_STYLE },
    // the §6.1 motion block (S1b fix round, review finding 4): the
    // pie's default 1000ms expansion becomes the 600ms draw — and 0
    // under reduced motion (§6.4), like every chart in the app
    ...chartAnim(),
    series: [
      {
        type: 'pie' as const,
        radius: ['70%', '90%'],
        center: ['50%', '50%'],
        label: { show: false },
        silent: true,
        data,
      },
    ],
  }
})
</script>

<template>
  <div class="donut-wrap">
    <VChart
      :option="option"
      :theme="chartTheme"
      autoresize
      class="donut"
      role="img"
      :aria-label="props.summary"
    />
    <div class="donut-center">
      <span class="donut-pct tor-nums">{{ pct === null ? '—' : `${pct}%` }}</span>
      <span class="donut-label">{{ label }}</span>
    </div>
  </div>
</template>

<style scoped>
/* RunOverviewView's own donut anatomy, verbatim (180px ring, the
 * absolutely centered figure — pointer-events none so the chart
 * stays interactive where it wants to be) */
.donut-wrap {
  position: relative;
  width: 180px;
  height: 180px;
}
.donut {
  width: 100%;
  height: 100%;
}
.donut-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
}
.donut-pct {
  font-size: var(--tor-text-kpi);
  font-weight: 650;
  color: var(--color-text-primary);
}
.donut-label {
  display: block;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
</style>
