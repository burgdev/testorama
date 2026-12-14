<script setup lang="ts">
/**
 * The TorStatusLetter section: the compact tier's status glyph — the
 * letter IS the glyph and its hue names the status (never color
 * alone: the full word rides the aria).
 */
import TorStatusLetter from '@/components/ui/TorStatusLetter.vue'
import { FIXTURE_RUN_VERDICTS } from '../fixtures'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-status-letter"
  >
    <h2>TorStatusLetter</h2>
    <p class="sec-note">
      The compact (≤640) status mark: one letter, the status hue, the word in the aria-label — the mobile report's grammar.
    </p>

    <div class="pane">
      <div class="row">
        <TorStatusLetter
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
