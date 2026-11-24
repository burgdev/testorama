<script lang="ts">
/** the geometry module is the strip's own law — re-exported so the
 *  component's importers (the overview, the tests) keep importing
 *  BarPoint from the .vue as before */
export { plotBars } from './defectBarsGeometry'
export type { BarPoint, PlotBar } from './defectBarsGeometry'
</script>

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
 * S-C7 (audit cluster 2): the interactive plot's svg carries
 * role=group (the bars stay named links under it); the sparkline
 * (interactive=false) keeps role=img — no focusable descendants.
 * Focus lives on the bars, never on the svg (the fix-candidates
 * rule: never both).
 *
 * THE VALUE-LABEL LAW (fix-mobile-defects-comments, the owner's
 * report: "the occurrences chart renders no axis/value labels" — a
 * touch finger has no hover, so the plot's numbers must be ON it):
 * the interactive plot renders in MEASURED pixel space (ResizeObserver
 * on the svg; jsdom/unmeasured falls back to the unit path below) and
 * a slot carries its value as a 12px label in a 14px band above the
 * bars when it FITS the label — the 24px floor AND the widest value's
 * digit width (plotBars' LABEL-SLOT LAW; the review's must-fix 3 — a
 * 4-digit count must not collide or clip at the svg edge). The
 * sparkline (registry rows) is decorative by design and stays
 * label-free.
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { plotBars } from './defectBarsGeometry'
import type { BarPoint } from './defectBarsGeometry'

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

// ── the measured pixel space (the interactive plot only) ──────────────

const svgEl = ref<SVGSVGElement | null>(null)
/** the svg's rendered width in px; 0 until measured (jsdom and the
 *  first pre-paint frame keep the unit path below) */
const measuredW = ref(0)
let barRo: ResizeObserver | undefined
watch(
  svgEl,
  (node) => {
    barRo?.disconnect()
    if (!node || typeof ResizeObserver === 'undefined') return
    const read = () => {
      measuredW.value = node.clientWidth || 0
    }
    barRo = new ResizeObserver(read)
    barRo.observe(node)
    read()
  },
  { immediate: true },
)
onBeforeUnmount(() => barRo?.disconnect())

/** the plot's px-space geometry once the svg is measured */
const plot = computed(() =>
  props.interactive && measuredW.value > 0
    ? plotBars(props.points, measuredW.value, props.height)
    : null,
)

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
  <!-- the MEASURED plot (interactive + rendered): pixel space, the
       value labels riding a 14px band above the bars when slots fit
       them — the geometry law lives in plotBars(). S-C7 (audit
       cluster 2): the INTERACTIVE plot is a GROUP, never role=img —
       presentational children would hide the focusable bar links
       from assistive tech while they still take Tab stops. The
       sparkline keeps role=img (no focusable children). -->
  <svg
    v-if="plot"
    ref="svgEl"
    class="bars"
    :viewBox="`0 0 ${measuredW} ${height}`"
    :style="{ width: widthStyle, height: `${height}px` }"
    preserveAspectRatio="none"
    role="group"
    :aria-label="aria"
    :data-testid="interactive ? 'defect-bars-plot' : 'defect-bars'"
  >
    <g
      v-for="(b, i) in plot.bars"
      :key="i"
    >
      <text
        v-if="plot.values && b.v > 0"
        class="bval tor-nums"
        :x="b.x + b.w / 2"
        :y="b.valueY"
        text-anchor="middle"
        data-testid="defect-bar-value"
      >{{ b.v }}</text>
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
  <!-- the unit path (sparklines + the unmeasured first frame) —
       byte-identical to the landed strip; S-C7: interactive ⇒ group,
       decorative sparkline ⇒ img -->
  <svg
    v-else
    ref="svgEl"
    class="bars"
    :viewBox="`0 0 ${width} ${height}`"
    :style="{ width: widthStyle, height: `${height}px` }"
    preserveAspectRatio="none"
    :role="interactive ? 'group' : 'img'"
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
  /* SVG shapes take no outline box; the focus ring is the STROKE below */
  outline: none;
}
rect.link:hover,
rect.link:focus-visible {
  fill: var(--color-status-failed-chart-fill);
}
rect.link:focus-visible {
  /* a visible focus ring on the data itself (never color alone) */
  stroke: var(--color-focus-ring);
  stroke-width: 1;
}
/* the value labels (the plot's honest numbers): the 12px floor, the
 * muted metadata ink — the bar keeps the failed hue, the number
 * never borrows it (status color only ever means status) */
.bval {
  fill: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  line-height: 1;
  user-select: none;
}
</style>
