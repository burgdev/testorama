<script setup lang="ts">
/**
 * StatusDonut (fix-case-view-parity P0-2 → fix-report-overview §2c):
 * the summary ring every summary card wears. Since the overview
 * ruling this is an SVG + d3-shape port of ALLURE'S OWN d3pie math —
 * the oracle is the vendored Awesome report's bundle (Allure 3.16,
 * the build we serve) and @allurereport/web-commons 3.22.1
 * dist/charts/d3pie.js, which builds the ring with:
 *
 *   arc().innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(0.03)
 *   pie().value(d => d.count).padAngle(0.03).sortValues((a, b) => a - b)
 *   percentage = Math.floor(passed / total * 10000) / 100   // 3.16
 *
 * …in a 0 0 100 100 viewBox. The separation (padAngle 1.72°) and the
 * rounded ends (cornerRadius 2) are ALLURE'S OWN — the owner's "small
 * separation, radius" describes the oracle ring exactly (parity, not
 * a deviation). Slices sort SMALLEST FIRST from 12 o'clock clockwise
 * (the small failure slices sit together where the eye starts), and
 * among EQUAL counts in `statusesList` order (failed, broken, passed,
 * skipped, unknown: the oracle's raw order — @allurereport/core-api's
 * constants.js exports it, the vendored bundle carries it as `bA` and
 * its ring builds its data over `bA.filter(...)`; d3's sort is stable,
 * so the raw list IS the tie-break. fix-donut-tie-order: parity is the
 * default, AGENTS.md rule 6; donutParity.spec.ts P6 reads both lists).
 * The slices are drawn about (50, 50), the viewBox's centre (one inner group).
 *
 * Why not ECharts/import the package (ruling 2c): the package's index
 * re-exports the theme store whose module-load side effect writes
 * data-theme, and its SuccessRatePieChart center label cannot scale
 * or carry our caption — porting the 10 lines with a citation is the
 * parity-true path.
 *
 * Color: var(--color-status-<s>-chart-fill) — the oracle's theme
 * tokens (the designer's recommendation applied per the master's
 * call: Allure's tokens over the fixed pastel, which measured 1.28:1
 * on the light pane; one-token flip if the owner rules otherwise).
 * The bar charts keep CHART_STATUS_PALETTE (out of scope).
 *
 * Center: the pass share with the oracle's FLOOR rule
 * (formatPassShare): 100% only ever means every test passed.
 */
import { computed, onMounted, ref } from 'vue'
import { arc, pie } from 'd3-shape'
import { formatPassShare } from '@/lib/format'

const props = withDefaults(
  defineProps<{
    /** the status counts feeding the ring (passed leads the story) */
    passed: number
    failed: number
    broken: number
    skipped: number
    /** unknown rides only when the caller's census carries it */
    unknown?: number
    /** DEPRECATED (kept for API compat): the center figure is
     *  computed with the oracle's floor rule (formatPassShare) */
    pct?: number | null
    /** the center figure's caption ("passed" / "passing") — shown
     *  from 104px up (below that the ring is a mark, not a panel) */
    label: string
    /** the ring's accessible sentence (rendered as role=img's
     *  aria-label — aria-* prefixes can never be prop names, Vue
     *  keeps those as attributes) */
    summary: string
    /** the ring's outer size in px (the oracle's widget ring is 88;
     *  the summary cards pass 144) */
    size?: number
  }>(),
  { unknown: 0, pct: null, size: 88 },
)

/** ALLURE'S OWN RING GEOMETRY (the vendored d3pie.js, verbatim):
 * inner 40 / outer 50 (the band is 20% of the outer radius), rounded
 * ends, pad on BOTH the arc and the pie (the oracle sets both). The
 * conformance spec (donutParity.spec.ts) pins these four numbers
 * against the vendored bundle. */
const RING = { inner: 40, outer: 50, corner: 2, pad: 0.03 }

const ringArc = arc<{ startAngle: number; endAngle: number }>()
  .innerRadius(RING.inner)
  .outerRadius(RING.outer)
  .cornerRadius(RING.corner)
  .padAngle(RING.pad)

const ringPie = pie<{ status: string; count: number }>()
  .value((d) => d.count)
  .padAngle(RING.pad)
  .sortValues((a, b) => a - b) // smallest slice first, from 12 o'clock

type Slice = { key: string; path: string; fill: string }

const parts = computed(() => {
  // the RAW order is the oracle's `statusesList` (failed, broken, passed,
  // skipped, unknown): d3's sortValues is stable, so among equal counts
  // the slices keep this order from 12 o'clock (the head doc's tie law)
  const raw = [
    { status: 'failed', count: props.failed },
    { status: 'broken', count: props.broken },
    { status: 'passed', count: props.passed },
    { status: 'skipped', count: props.skipped },
    { status: 'unknown', count: props.unknown },
  ]
  // zero counts produce no slice (the ruling); unknown rides only
  // when the caller's census carries it
  return raw.filter((d) => d.count > 0)
})

const total = computed(() => parts.value.reduce((s, d) => s + d.count, 0))

const slices = computed<Slice[]>(() =>
  ringPie(parts.value).map((d) => ({
    key: d.data.status,
    path: ringArc(d) ?? '',
    fill: `var(--color-status-${d.data.status}-chart-fill)`,
  })),
)

/** the center figure: the oracle's floor rule, no trailing zeros */
const share = computed(() =>
  formatPassShare({ passed: props.passed, total: total.value }),
)

/** the center type steps by size (ruling 2c): ≥144 the kpi scale,
 *  104-143 the lg, below the sm — the figure keeps its hierarchy at
 *  every step */
const centerClass = computed(() =>
  props.size >= 144 ? 'size-xl' : props.size >= 104 ? 'size-lg' : 'size-sm',
)
const showCaption = computed(() => props.size >= 104)

/** THE DRAW SWEEP (ruling 2c): the ring draws once on mount with a
 *  clockwise sweep — an SVG mask circle whose stroke-dashoffset runs
 *  out over 600ms (--tor-ease-out, the chart motion law's draw
 *  timing). The sweep reads the proportion in order (it draws the
 *  ring like a clock), so it earns its place; count changes re-path
 *  the slices WITHOUT animation; reduced-motion draws it complete. */
const mounted = ref(false)
onMounted(() => {
  mounted.value = true
})
/** the mask circle's reveal length: the full circumference at r=50 */
const SWEEP_LEN = 2 * Math.PI * RING.outer
</script>

<template>
  <div
    class="donut-wrap"
    :class="{ mounted }"
    :style="{ width: `${size}px`, height: `${size}px` }"
    role="img"
    :aria-label="summary"
  >
    <svg
      class="donut"
      viewBox="0 0 100 100"
      aria-hidden="true"
    ><!-- the reveal mask: a stroke-dashoffset circle at r=50 whose
         dash sweeps clockwise from 12 o'clock once on mount --><defs><mask
        id="tor-donut-reveal"
        maskUnits="userSpaceOnUse"
        x="0"
        y="0"
        width="100"
        height="100"
      ><circle
        class="sweep"
        cx="50"
        cy="50"
        r="50"
        fill="none"
        stroke="#fff"
        stroke-width="100"
        :stroke-dasharray="SWEEP_LEN"
        transform="rotate(-90 50 50)"
      /></mask></defs><!-- the EMPTY ring (total 0): one full neutral
           ring — no pad, no corners — and the EMPTY_VALUE center -->
      <circle
        v-if="!slices.length"
        class="empty-ring"
        cx="50"
        cy="50"
        r="45"
        fill="none"
        stroke="var(--color-control-bg)"
        stroke-width="10"
      />
      <g
        v-else
        mask="url(#tor-donut-reveal)"
      ><!-- THE SLICES' SEAT (fix-overview-donut-ring): d3's arc emits
           about the ORIGIN, so the paths sit in ONE inner group translated
           to the viewBox's centre, the oracle's own shape (its pie layer
           wraps the same `d` strings in translate(50, 50)). The translate
           goes on this inner group, NEVER on the masked group above: a
           userSpaceOnUse mask is read in the referencing element's user
           space, so a translate there would carry the mask along and
           reveal one quadrant only --><g transform="translate(50 50)"><path
        v-for="s in slices"
        :key="s.key"
        :d="s.path"
        :fill="s.fill"
      /></g></g></svg>
    <div class="donut-center">
      <span
        class="donut-pct tor-nums"
        :class="centerClass"
      >{{ share }}</span>
      <span
        v-if="showCaption"
        class="donut-label"
      >{{ label }}</span>
    </div>
  </div>
</template>

<style scoped>
.donut-wrap {
  position: relative;
  flex: none;
}
.donut {
  width: 100%;
  height: 100%;
  display: block;
}
/* THE SWEEP (§2c motion): the mask circle starts fully dashed out
 * (the ring invisible) and runs in over the draw window — only after
 * mount (the `mounted` class), so late hydration paints the full ring
 * rather than replaying. S6 (L10/L12): a TRANSITION over the draw
 * token, never a private keyframe — the token block re-steps it to 0ms
 * under reduced motion (the ring lands complete, instantly) */
.sweep {
  stroke-dashoffset: 0;
  transition: stroke-dashoffset var(--tor-motion-draw) var(--tor-ease-out);
}
.donut-wrap:not(.mounted) .sweep {
  stroke-dashoffset: v-bind('SWEEP_LEN');
}
.donut-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
  white-space: nowrap;
}
.donut-pct {
  font-weight: 600;
  color: var(--color-text-primary);
}
/* the type steps by size (ruling 2c) */
.donut-pct.size-xl {
  font-size: var(--tor-text-xl);
}
.donut-pct.size-lg {
  font-size: var(--tor-text-lg);
}
.donut-pct.size-sm {
  font-size: var(--tor-text-sm);
}
.donut-label {
  display: block;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
</style>
