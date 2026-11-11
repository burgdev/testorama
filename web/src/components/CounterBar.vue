<script setup lang="ts">
/**
 * Counter bar (DESIGN.md v2 §2): ONE 3px segmented bar on a
 * border-subtle track + inline `label·count` runs — the aggregate
 * presentation that replaced the row of loud pills. Status hues only;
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
  { key: 'passed', label: 'passed' },
  { key: 'failed', label: 'failed' },
  { key: 'broken', label: 'broken' },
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
          v-for="(r, i) in runs"
          :key="r.key"
          class="run"
        ><!-- M2 (fix-status-contrast): in COMPACT mode each count is
             prefixed with its status GLYPH — Allure's own TreeItemIcon,
             its disc quieted to a bare stroke in the status -text color
             (never hue-only; the TUI's check12 cross2 grammar, the
             web's icon vocabulary). aria-hidden: the container's
             role=img summary already names every count. --><span
          v-if="compact"
          class="cglyph"
          :class="r.key"
          aria-hidden="true"
        ><PreactIsland
            :comp="TreeItemIcon"
            :island-props="{ status: r.key }"
          /></span><span
            class="lbl"
            :class="r.key"
            :title="r.label"
          >{{ compact ? r.n : `${r.label} ${r.n}` }}</span><span
            v-if="i < runs.length - 1"
            class="sep"
          >·</span></span>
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
/* inline label·count runs: label in the status hue, count primary */
.nums {
  display: inline-flex;
  gap: 5px;
  align-items: baseline;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
  flex: none;
}
.run {
  display: inline-flex;
  gap: 4px;
  align-items: baseline;
}
.n {
  font-weight: 500;
  color: var(--color-text-primary);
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
.nums .sep {
  color: var(--color-text-muted);
}
.none {
  color: var(--color-text-muted);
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
/* COMPACT readout (ux-overhaul P2, runs-list density): bare status-
 * colored counts, labels ride the title tooltip — one quiet line, no
 * wrap, the row keeps its 32px density */
.nums.compact {
  gap: 4px;
}
.nums.compact .run .lbl {
  font-weight: 600;
}
/* the compact glyph prefix (M2): Allure's TreeItemIcon with its disc
 * quieted (transparent bg, status -text stroke) — a bare check/cross/
 * alert/arrow before the numeral, the row keeps its density */
.cglyph {
  --tree-item-icon-padding: 0;
  --tree-item-icon-bg: transparent;
  display: inline-flex;
  flex: none;
  align-self: center;
}
.cglyph.passed {
  --tree-item-icon-fg: var(--color-status-passed-text);
}
.cglyph.failed {
  --tree-item-icon-fg: var(--color-status-failed-text);
}
.cglyph.broken {
  --tree-item-icon-fg: var(--color-status-broken-text);
}
.cglyph.skipped {
  --tree-item-icon-fg: var(--color-status-skipped-text);
}
.cglyph.unknown {
  --tree-item-icon-fg: var(--color-status-unknown-text);
}
.cglyph :deep(svg) {
  width: 14px;
  height: 14px;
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
