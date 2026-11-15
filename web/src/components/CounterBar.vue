<script setup lang="ts">
/**
 * Counter bar: ONE 3px segmented bar on a border-subtle track + the
 * count runs — every count a FILLED CAPSULE in its status color with
 * the white numeral (fix-status-styles, owner round 2026-11-11: the
 * awesome report's grammar, "use the pass color as bg"; the AA fill/
 * on-fill pair is bound in brand.css). Clusters read WORST FIRST
 * (failed, broken, passed, skipped, unknown — the package's own
 * TreeStatusBar order); total is never a pill. Status hues only;
 * tabular figures; zero counters render no segment and no run; the
 * screen-reader order equals the visual order.
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import type { Counts } from '@/api/types'

const props = withDefaults(
  defineProps<{ counts: Counts; numeric?: boolean; barWidth?: string; compact?: boolean; flash?: number }>(),
  { numeric: true, barWidth: '120px', compact: false, flash: 0 },
)

const SEGMENTS = [
  { key: 'failed', label: 'failed' },
  { key: 'broken', label: 'broken' },
  { key: 'passed', label: 'passed' },
  { key: 'skipped', label: 'skipped' },
  { key: 'unknown', label: 'unknown' },
] as const

const total = computed(() => Math.max(1, props.counts.total))
const parts = computed(() =>
  SEGMENTS.map((s) => ({ ...s, n: props.counts[s.key], pct: (props.counts[s.key] / total.value) * 100 })).filter(
    (p) => p.n > 0,
  ),
)
/** inline label·count runs: only non-zero statuses, in fixed order */
const runs = computed(() => parts.value.map((p) => ({ ...p })))
/** the screen-reader summary mirrors the visual order — the flaky count
 * (retries that disagreed) rides AFTER the status runs, never unlabeled */
const summary = computed(() =>
  SEGMENTS.map((s) => `${props.counts[s.key]} ${s.label}`).join(', ') +
  (props.counts.flaky ? `, ${props.counts.flaky} flaky` : '') +
  `, ${props.counts.total} total`,
)
</script>

<template>
  <div
    class="counters"
    role="img"
    :aria-label="`counters: ${summary}`"
  >
    <div
      class="bar"
      :style="{ width: barWidth }"
      aria-hidden="true"
    >
      <span
        v-for="p in parts"
        :key="p.key"
        class="seg"
        :class="p.key"
        :style="{ width: p.pct + '%' }"
      />
    </div>
    <span
      v-if="numeric"
      :key="props.flash"
      class="nums tor-nums"
      :class="{ compact, flash: props.flash > 0 }"
    >
      <template v-if="runs.length">
        <span
          v-for="r in runs"
          :key="r.key"
          class="run"
        ><!-- fix-status-styles: each count is a FILLED CAPSULE in the
             status color with the WHITE numeral (the awesome grammar,
             both themes; the label rides OUTSIDE the capsule — context,
             never hue-alone). COMPACT mode (runs-list density) drops
             the outside label and puts Allure's own TreeItemIcon INSIDE
             the capsule, its stroke on the on-fill white — shape beside
             the color where no label is visible. aria-hidden: the
             container's role=img summary already names every count. --><span
          v-if="!compact"
          class="lbl"
          :class="r.key"
        >{{ r.label }}</span><span
          class="pill"
          :class="r.key"
          :title="r.label"
        ><span
            v-if="compact"
            class="pglyph"
            aria-hidden="true"
          ><PreactIsland
            :comp="TreeItemIcon"
            :island-props="{ status: r.key }"
          /></span><span class="tor-nums">{{ r.n }}</span></span></span>
      </template>
      <span
        v-else
        class="none"
      >0 results</span>
      <span
        v-if="counts.flaky"
        class="flaky"
        title="flaky (retries disagreed)"
      ><span class="sr-only">flaky </span>{{ counts.flaky }}</span>
    </span>
  </div>
</template>

<style scoped>
.counters {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
  /* narrow cards: the readout wraps onto its own line instead of
   * squeezing the bar to nothing. */
  flex-wrap: wrap;
  row-gap: var(--tor-space-1);
}
/* 3px segmented bar on a quiet track (never a full-bleed slab) */
.bar {
  height: 3px;
  border-radius: var(--tor-radius-pill);
  overflow: hidden;
  display: flex;
  background: var(--color-border-subtle);
  flex: 0 1 120px;
  min-width: 24px;
}
.seg {
  height: 100%;
}
.seg.passed {
  background: var(--tor-seg-passed);
}
.seg.failed {
  background: var(--tor-seg-failed);
}
.seg.broken {
  background: var(--tor-seg-broken);
}
.seg.skipped {
  background: var(--color-status-skipped-chart-fill);
}
.seg.unknown {
  background: var(--color-status-unknown-chart-fill);
}
/* the count runs: label in the status hue (context), count as a
 * filled capsule with the white numeral (the awesome grammar —
 * fix-status-styles) */
.nums {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
  flex: none;
}
.run {
  display: inline-flex;
  gap: 5px;
  align-items: center;
}
.lbl {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.lbl.failed {
  color: var(--color-status-failed-text);
}
.lbl.broken {
  color: var(--color-status-broken-text);
}
.lbl.passed {
  color: var(--color-status-passed-text);
}
.lbl.skipped {
  color: var(--color-status-skipped-text);
}
.lbl.unknown {
  color: var(--color-status-unknown-text);
}
/* THE COUNT CAPSULE (fix-status-styles; the ink law fix-b2-tokens
 * B2-01): opaque status fill + the per-status ON-BG ink, pill radius
 * (the awesome count pill). Every status rule reads its OWN -bg/-on-bg
 * pair from brand.css (>= 4.5:1 measured, gated by
 * web/tests/statusContrast.spec.ts): the numeral takes whichever ink
 * (near-white or dark) clears 4.5 on that fill — passed's Allure-true
 * green carries the DARK ink, the AA-darkened fills the near-white
 * (the base .pill color is the fallback for a status not listed
 * here). The outside label (or the compact glyph + the container's
 * role=img summary) is the never-hue-alone redundancy. */
.pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 3px;
  min-height: 18px;
  padding: 0 7px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-min);
  font-weight: 600;
  color: var(--tor-status-on-fill);
}
.pill.failed {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.pill.broken {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-on-bg);
}
.pill.passed {
  background: var(--color-status-passed-bg);
  color: var(--color-status-passed-on-bg);
}
.pill.skipped {
  background: var(--color-status-skipped-bg);
  color: var(--color-status-skipped-on-bg);
}
.pill.unknown {
  background: var(--color-status-unknown-bg);
  color: var(--color-status-unknown-on-bg);
}
/* the compact capsule's status glyph: Allure's TreeItemIcon with its
 * disc quieted to a bare stroke inside the capsule — shape beside the
 * color where no label is visible (runs-list density). The stroke
 * reads currentColor so it follows the capsule's per-status ink
 * (dark on the passed green, near-white on the AA fills) */
.pglyph {
  --tree-item-icon-padding: 0;
  --tree-item-icon-bg: transparent;
  --tree-item-icon-fg: currentColor;
  display: inline-flex;
  flex: none;
  align-self: center;
}
.pglyph :deep(svg) {
  width: 12px;
  height: 12px;
}
.nums.compact {
  gap: 4px;
}
.nums.compact .run {
  gap: 0;
}
.flaky {
  margin-left: 4px;
  /* the amber unstable family (P1-4/P2) — an exact count, no tilde */
  color: var(--tor-status-unstable-text);
}
/* the lone amber number names itself for screen readers (after-walk N4);
 * sighted users get the same name from the title tooltip */
.flaky .sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  clip-path: inset(50%);
  white-space: nowrap;
  border: 0;
}
.none {
  color: var(--color-text-muted);
}
.nums.compact .flaky {
  margin-left: 2px;
}
/* LIVE-PATCH FLASH (ux-overhaul P2): the host keys this span on its
 * flash sequence — every live progress patch replays a soft accent
 * pulse on the counts (a keyed remount restarts the animation);
 * reduced-motion: none, per the motion law */
@keyframes tor-counter-flash {
  0% {
    background: var(--color-accent-bg-subtle);
  }
  100% {
    background: transparent;
  }
}
.nums.flash {
  animation: tor-counter-flash var(--tor-motion-slow) var(--tor-ease-out);
  border-radius: var(--tor-radius-control);
}
@media (prefers-reduced-motion: reduce) {
  .nums.flash {
    animation: none;
  }
}
</style>
