<script setup lang="ts">
/**
 * The TorCounterBar section: the run totals row — the counts group
 * (TorStatusCounts) plus the wrapper's own vocabulary: the counts
 * sentence, the flaky chip outside the group, the live-patch flash.
 */
import { ref } from 'vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'

const COUNTS = { total: 4182, failed: 12, broken: 3, passed: 4100, skipped: 64, unknown: 3, flaky: 7 }
const ZERO = { total: 0, failed: 0, broken: 0, passed: 0, skipped: 0, unknown: 0, flaky: 0 }
const flash = ref(0)
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-counter-bar"
  >
    <h2>TorCounterBar</h2>
    <p class="sec-note">
      One line of status chips per run/group: worst-first, tabular figures, the flaky count as the amber annotation outside the group, Total leading in the neutral capsule.
    </p>

    <h3>The row (with flaky)</h3>
    <div class="pane">
      <TorCounterBar :counts="COUNTS" />
    </div>

    <h3>Flash on change only</h3>
    <div class="pane">
      <TorCounterBar
        :counts="COUNTS"
        :flash="flash"
      />
      <button
        class="tor-btn ghost small"
        type="button"
        @click="flash++"
      >
        Patch the counts (live)
      </button>
    </div>

    <h3>Zero — "0 results"</h3>
    <div class="pane">
      <TorCounterBar :counts="ZERO" />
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
