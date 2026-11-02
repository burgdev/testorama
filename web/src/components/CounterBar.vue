<script setup lang="ts">
/**
 * Counter bar (DESIGN.md v2 §2): ONE 3px segmented bar on a
 * border-subtle track + inline `label·count` runs — the aggregate
 * presentation that replaced the row of loud pills. Status hues only;
 * tabular figures; zero counters render no segment and no run; the
 * screen-reader order equals the visual order.
 */
import { computed } from 'vue'
import type { Counts } from '@/api/types'

const props = withDefaults(
  defineProps<{ counts: Counts; numeric?: boolean; barWidth?: string }>(),
  { numeric: true, barWidth: '120px' },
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
const summary = computed(() =>
  SEGMENTS.map((s) => `${props.counts[s.key]} ${s.label}`).join(', ') + `, ${props.counts.total} total`,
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
      class="nums tor-nums"
    >
      <template v-if="runs.length">
        <span
          v-for="(r, i) in runs"
          :key="r.key"
          class="run"
        ><span
           class="lbl"
           :class="r.key"
           :title="r.label"
         >{{ r.label }}</span>
          <span class="n">{{ r.n }}</span><span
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
      >~{{ counts.flaky }}</span>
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
  background: var(--color-status-passed-chart-fill);
}
.seg.failed {
  background: var(--color-status-failed-chart-fill);
}
.seg.broken {
  background: var(--color-status-broken-chart-fill);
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
  color: var(--color-text-muted);
}
</style>
