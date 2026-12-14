<script setup lang="ts">
/**
 * The TorCopyButton section: the labeled control, the icon-only dense
 * form, and the width-stability law (both labels stacked in one grid
 * cell — click one and watch the row not move).
 */
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import { FIXTURE_IDS } from '../fixtures'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-copy-button"
  >
    <h2>TorCopyButton</h2>
    <p class="sec-note">
      The one clipboard UI: the icon crossfades to a check, the polite region says "Copied", and the label keeps its width (no
      layout jump). No toast for copy, ever.
    </p>

    <h3>Labeled</h3>
    <div class="row">
      <TorCopyButton :text="FIXTURE_IDS.run" />
      <TorCopyButton
        label="Copy id"
        :text="FIXTURE_IDS.defect"
      />
    </div>

    <h3>Icon-only (dense rows, card headers)</h3>
    <div class="row">
      <TorCopyButton
        icon-only
        label="Copy id"
        :text="FIXTURE_IDS.result"
      />
      <TorCopyButton
        icon-only
        label="Copy link"
        :text="FIXTURE_IDS.link"
      />
    </div>

    <h3>With a custom accessible name</h3>
    <div class="row">
      <TorCopyButton
        icon-only
        aria-label="Copy test run id"
        :text="FIXTURE_IDS.run"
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
.row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
</style>
