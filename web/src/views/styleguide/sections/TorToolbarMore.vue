<script setup lang="ts">
/**
 * The TorToolbarMore section: the compact toolbar's secondary actions
 * behind the ⋯ trigger (TorPopover engine — outside-close, Esc and
 * the focus return ride the layer stack).
 */
import { ref } from 'vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'

const zen = ref(false)
const items: TorToolbarMoreItem[] = [
  { key: 'zen', label: 'Zen mode', on: false, action: () => { zen.value = !zen.value; items[0]!.on = zen.value } },
  { key: 'export', label: 'Export…', action: () => {} },
  { key: 'disabled', label: 'Unavailable', disabled: true, action: () => {} },
]
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-toolbar-more"
  >
    <h2>TorToolbarMore</h2>
    <p class="sec-note">
      At the compact tier a list toolbar's secondary actions collapse behind ⋯; toggle items carry their state as the check glyph (never color alone).
    </p>

    <div class="pane">
      <div class="row">
        <TorToolbarMore
          label="Fixture toolbar, more actions"
          testid="sg-tmore-trigger"
          :items="items"
        />
        <span class="sec-note">zen: {{ zen }}</span>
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
