<script setup lang="ts">
/**
 * DefectBars (openspec add-defect-view-refactoring R2/D1, design §5.3):
 * the pure-SVG occurrence bar strip — 60×14 in the registry rows (the
 * "is it getting worse" scan), scaled up for the overview's aggregate
 * plot. No chart runtime (MetricSparkline's law: deterministic,
 * theme-aware via CSS vars, jsdom-testable); failed-chart hue carries
 * the occurrences (status color only ever means status), damped on dark
 * by --tor-seg-failed's own theme binding.
 *
 * Interactive bars (the overview's per-run links) are focusable SVG
 * links: role=link + tabindex + Enter — click a bar, open that run.
 */
import { computed } from 'vue'

export interface BarPoint {
  /** occurrence count; 0 renders no bar */
  v: number
  /** tooltip + aria text (run label) */
  label?: string
}

const props = withDefaults(
  defineProps<{
    points: BarPoint[]
    width?: number
    height?: number
    /** the strip's one-line description (role=img needs it) */
    aria: string
    /** focusable per-bar links (the overview's run links) */
    interactive?: boolean
    /** m1 (the Opus sweep): cap a rendered bar's width in px — the
     *  overview's aggregate plot stretched 2 bars into ~350px red
     *  slabs (a chroma wall); the cap keeps every bar a modest tick
     *  by capping the STRIP's rendered width at n × (cap + gap) */
    maxBarWidth?: number
  }>(),
  { width: 60, height: 14, interactive: false, maxBarWidth: 0 },
)

const emit = defineEmits<{ pick: [index: number] }>()

interface Bar extends BarPoint {
  x: number
  w: number
  h: number
  y: number
}

const bars = computed<Bar[]>(() => {
  const pts = props.points
  const n = pts.length
  if (!n) return []
  const gap = n > 30 ? 0.4 : n > 12 ? 0.8 : 1.2
  const slot = props.width / n
  const bw = Math.max(0.6, slot - gap)
  const max = Math.max(...pts.map((p) => p.v), 1)
  return pts.map((p, i) => {
    // a firing run always reads, however small against the max
    const h = p.v > 0 ? Math.max(1.2, (p.v / max) * props.height) : 0
    return { ...p, x: i * slot, w: bw, h, y: props.height - h }
  })
})

function onBar(e: KeyboardEvent, i: number) {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    emit('pick', i)
  }
}

/** the rendered width: fixed px in the sparkline anatomy; the plot
 *  stretches with its pane but never past the bar cap (m1) — a
 *  24px-capped bar keeps the plot readable at any pane width, and
 *  the +2 headroom per slot covers the gap */
const widthStyle = computed(() => {
  if (!props.interactive) return `${props.width}px`
  if (props.maxBarWidth > 0 && props.points.length)
    return `min(100%, ${props.points.length * (props.maxBarWidth + 2)}px)`
  return '100%'
})
</script>

<template>
  <svg
    class="bars"
    :viewBox="`0 0 ${width} ${height}`"
    :style="{ width: widthStyle, height: `${height}px` }"
    preserveAspectRatio="none"
    role="img"
    :aria-label="aria"
    :data-testid="interactive ? 'defect-bars-plot' : 'defect-bars'"
  >
    <g
      v-for="(b, i) in bars"
      :key="i"
    >
      <rect
        v-if="b.v > 0"
        :x="b.x"
        :y="b.y"
        :width="b.w"
        :height="b.h"
        :class="{ link: interactive }"
        :tabindex="interactive ? 0 : undefined"
        :role="interactive ? 'link' : undefined"
        :aria-label="b.label"
        data-testid="defect-bar"
        @click="interactive && emit('pick', i)"
        @keydown="interactive && onBar($event, i)"
      >
        <title>{{ b.label }}</title>
      </rect>
    </g>
  </svg>
</template>

<style scoped>
.bars {
  display: block;
  overflow: visible;
}
rect {
  fill: var(--tor-seg-failed);
}
rect.link {
  cursor: pointer;
  fill: var(--tor-seg-failed);
  transition: fill var(--tor-motion-fast) var(--tor-ease-out);
}
rect.link:hover,
rect.link:focus-visible {
  fill: var(--color-status-failed-chart-fill);
  outline: none;
}
rect.link:focus-visible {
  /* a visible focus ring on the data itself (never color alone) */
  stroke: var(--color-focus-ring);
  stroke-width: 1;
}
</style>
