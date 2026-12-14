<script setup lang="ts">
/**
 * MetricSparkline (add-metric-history slice 2): the inline metric card —
 * value + unit + a mini line (no axes) against the case's history. Pure
 * SVG, no chart runtime: deterministic, theme-aware via CSS vars and
 * jsdom-testable (echarts needs a real canvas; a sparkline does not).
 *
 * The highlighted dot marks THIS result's points (the pane's context);
 * hostile metric values never pass through HTML — text nodes only.
 */
import { computed } from 'vue'
import { EMPTY_VALUE } from '@/lib/format'

const props = defineProps<{
  name: string
  unit?: string
  /** history points (t, value) oldest → newest */
  points: { t: number; v: number }[]
  /** capturedAt timestamps belonging to the current result (highlight) */
  highlightAt?: number[]
}>()

const W = 160
const H = 36
const PAD = 3

const geom = computed(() => {
  const pts = props.points.filter((p) => Number.isFinite(p.v))
  if (pts.length < 2) return { polyline: '', dots: [] as { x: number; y: number; t: number }[], flat: pts }
  const ts = pts.map((p) => p.t)
  const vs = pts.map((p) => p.v)
  const tMin = Math.min(...ts)
  const tMax = Math.max(...ts)
  const vMin = Math.min(...vs)
  const vMax = Math.max(...vs)
  const sx = (t: number) =>
    PAD + ((t - tMin) / Math.max(tMax - tMin, 1)) * (W - PAD * 2)
  const sy = (v: number) =>
    H - PAD - ((v - vMin) / Math.max(vMax - vMin, 1e-9)) * (H - PAD * 2)
  const coords = pts.map((p) => ({ x: sx(p.t), y: sy(p.v), t: p.t }))
  return {
    polyline: coords.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' '),
    dots: coords,
    flat: pts,
  }
})

const last = computed(() => geom.value.flat.at(-1))
const first = computed(() => geom.value.flat[0])

/** trend arrow between first and last (value honesty at a glance) */
const trend = computed(() => {
  if (!last.value || !first.value) return ''
  const d = last.value.v - first.value.v
  if (Math.abs(d) < 1e-9) return ''
  return d > 0 ? '↑' : '↓'
})

const hl = computed(() => new Set(props.highlightAt ?? []))

function fmt(v: number): string {
  if (Math.abs(v) >= 1000) return v.toLocaleString()
  if (Math.abs(v) >= 10) return String(Math.round(v * 10) / 10)
  return String(Math.round(v * 1000) / 1000)
}
</script>

<template>
  <div
    class="spark"
    :data-testid="`metric-spark-${name}`"
    :title="`${name} over the case's retained history`"
  >
    <div class="spark-head">
      <span class="spark-name tor-mono">{{ name }}</span>
      <span class="spark-val tor-nums">
        {{ last ? fmt(last.v) : EMPTY_VALUE }}<span
          v-if="unit"
          class="spark-unit"
        >&nbsp;{{ unit }}</span><span
          v-if="trend"
          class="spark-trend"
        >{{ trend }}</span>
      </span>
    </div>
    <svg
      v-if="geom.polyline"
      class="spark-svg"
      :viewBox="`0 0 ${W} ${H}`"
      preserveAspectRatio="none"
      role="img"
      :aria-label="`${name} history sparkline`"
    >
      <polyline
        :points="geom.polyline"
        fill="none"
        stroke="var(--color-intent-primary-bg)"
        stroke-width="1.5"
        vector-effect="non-scaling-stroke"
      />
      <circle
        v-for="(d, i) in geom.dots.filter((c) => hl.has(c.t))"
        :key="i"
        :cx="d.x"
        :cy="d.y"
        r="2.5"
        fill="var(--color-intent-primary-bg)"
      />
    </svg>
    <p
      v-else
      class="spark-nopoints"
    >
      no history yet: this run is the first point
    </p>
  </div>
</template>

<style scoped>
.spark {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 190px;
  padding: 8px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.spark-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.spark-name {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.spark-val {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  white-space: nowrap;
}
.spark-unit {
  color: var(--color-text-muted);
  font-weight: 400;
  font-size: var(--tor-text-xs);
}
.spark-trend {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  margin-left: 2px;
}
.spark-svg {
  width: 100%;
  height: 36px;
  display: block;
}
.spark-nopoints {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
