<script setup lang="ts">
/**
 * The TorStatusCounts section: the counts ROW on its own — the name
 * ladder (useNameFit) walks 0→1→2→3; slotted hosts keep their own
 * interactive children.
 */
import TorStatusCounts from '@/components/ui/TorStatusCounts.vue'

const COUNTS = { total: 4182, failed: 12, broken: 3, passed: 4100, skipped: 64, unknown: 3, flaky: 7 }
const FILTERS = { total: 4182, failed: 12, broken: 3, passed: 4100, skipped: 64, unknown: 0, flaky: 0 }
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-status-counts"
  >
    <h2>TorStatusCounts</h2>
    <p class="sec-note">
      The counts row without the wrapper's vocabulary: the chip variant (lists) and the stat variant (the overview's stats block), worst-first, Total leading, the name ladder fitting narrow panes.
    </p>

    <h3>variant="chip" (names hidden)</h3>
    <div class="pane">
      <TorStatusCounts
        :counts="COUNTS"
        variant="chip"
        name="hide"
      />
    </div>

    <h3>variant="stat" (names shown)</h3>
    <div class="pane">
      <TorStatusCounts
        :counts="COUNTS"
        variant="stat"
      />
    </div>

    <h3>Filter-row shape (zeros shown, scroll host)</h3>
    <div class="pane">
      <TorStatusCounts
        :counts="FILTERS"
        variant="chip"
        name="hide"
        zero="show"
        overflow="scroll"
      />
    </div>
  </section>
</template>
<style scoped>
.sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.sec h2 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
}
.sec h3 {
  margin: var(--tor-space-3) 0 0;
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-muted);
}
.sec-note {
  margin: 0;
  max-width: 75ch;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.pane {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
</style>
