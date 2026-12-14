<script setup lang="ts">
/**
 * The TorEmptyState section: the page-level empty (watermark + title
 * + optional hint); the rung BELOW it is `.tor-empty-note`.
 */
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-empty-state"
  >
    <h2>TorEmptyState</h2>
    <p class="sec-note">
      The page state ladder's EMPTY rung — a whole surface with nothing to show. A quiet fact inside a panel is `.tor-empty-note`, never this.
    </p>

    <div class="pane">
      <TorEmptyState
        title="No test runs yet"
        hint="Upload a results directory or POST to /api/v1/testruns to see the first run here."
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
