<script setup lang="ts">
/**
 * The TorStatusChip section: the filled status capsule (word inside).
 */
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import { FIXTURE_RUN_VERDICTS } from '../fixtures'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-status-chip"
  >
    <h2>TorStatusChip</h2>
    <p class="sec-note">
      The filled capsule that names a status in a word: the form of a status in the head of a page, a pane or a card.
    </p>

    <div class="pane">
      <div class="row">
        <TorStatusChip
          v-for="s in FIXTURE_RUN_VERDICTS"
          :key="s"
          :status="s"
        />
      </div>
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
