<script setup lang="ts">
/**
 * The TorIcon section: the one glyph source — a few names at the
 * common sizes (the registry's full set rides the component's tests).
 */
import TorIcon from '@/components/ui/TorIcon.vue'

const NAMES = ['play', 'alert', 'trash', 'plus', 'x', 'chevron-down'] as const
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-icon"
  >
    <h2>TorIcon</h2>
    <p class="sec-note">
      The one glyph source (lucide + the Allure icons behind one name registry) — every icon in the app renders through it.
    </p>

    <h3>Names at 13 · 16 · 20</h3>
    <div class="pane">
      <div
        v-for="n in NAMES"
        :key="n"
        class="row"
      >
        <span class="tor-mono">{{ n }}</span>
        <TorIcon
          :name="n"
          :size="13"
        />
        <TorIcon
          :name="n"
          :size="16"
        />
        <TorIcon
          :name="n"
          :size="20"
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
