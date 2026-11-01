<script setup lang="ts">
/**
 * Counters: one stacked proportional bar + numeric readout. Status hues
 * only; tabular figures. Zero counters render no bar segment; the numeric
 * column is always present (screen reader order = visual order).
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
      class="nums tor-mono"
    >
      <span
        class="n passed"
        title="passed"
      >{{ counts.passed }}</span><span class="sep">/</span><span
        class="n failed"
        title="failed"
      >{{ counts.failed }}</span><span class="sep">/</span><span
        class="n broken"
        title="broken"
      >{{ counts.broken }}</span><span class="sep">/</span><span
        class="n skipped"
        title="skipped"
      >{{ counts.skipped }}</span><span
        v-if="counts.unknown"
        class="n unknown"
        title="unknown"
      >/{{ counts.unknown }}</span>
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
  /* narrow cards: the numeric readout wraps onto its own line instead of
   * squeezing the bar to nothing (review D4). */
  flex-wrap: wrap;
  row-gap: var(--tor-space-1);
}
.bar {
  height: 6px;
  border-radius: 3px;
  overflow: hidden;
  display: flex;
  background: var(--color-border-subtle);
  /* the bar yields first when space runs out (never pushes the card wide),
   * but keeps a visible track floor */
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
.nums {
  display: inline-flex;
  gap: 2px;
  align-items: baseline;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  white-space: nowrap;
  /* counters are numeric data: tabular figures everywhere (review D8) */
  font-variant-numeric: tabular-nums;
  flex: none;
}
.n {
  color: var(--color-text-primary);
}
.nums .sep {
  color: var(--color-text-muted);
}
.flaky {
  margin-left: 4px;
  color: var(--color-text-muted);
}
</style>
