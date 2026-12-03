<script setup lang="ts">
/**
 * Shared empty state (DESIGN.md v2 §2): centered muted copy over the mono
 * logo mark at ~8% opacity — illustration-free, branded. The default slot
 * carries the teal verb link ("what to do next").
 *
 * `block` (add-ui-page-anatomy, lane C's fix round; the master's ruling on
 * the opus UI review's item 4, additive and off by default): the zero-row
 * List whose empty state IS the create flow (the dashboards landing and
 * its manage twin, design 9) passes it, and the body and the slot take the
 * state's whole content width, so a picker in the slot lays its cards out
 * over the frame (three across at 1440, inside the inset at 390) instead
 * of shrinking to its own content. The title and the hint stay centered
 * copy; nothing else moves.
 */
defineProps<{ title: string; hint?: string; block?: boolean }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div class="state">
    <img
      class="watermark"
      src="/logo_mono.svg"
      alt=""
      aria-hidden="true"
    >
    <div
      class="state-body"
      :class="{ block }"
    >
      <p class="state-title">
        {{ title }}
      </p>
      <p
        v-if="hint"
        class="state-hint"
      >
        {{ hint }}
      </p>
      <div
        class="state-action"
        :class="{ block }"
      >
        <slot />
      </div>
    </div>
  </div>
</template>

<style scoped>
.state {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-8) var(--tor-space-6);
  text-align: center;
  color: var(--color-text-secondary);
  overflow: hidden;
}
/* mono logo mark, quiet: the brand watermark of empty surfaces */
.watermark {
  width: 88px;
  height: 88px;
  opacity: 0.08;
  flex: none;
  user-select: none;
}
/* W5-2/W7-2 (fix-mobile-report-regressions): the mono mark is a BLACK svg
 * at 8% — on the dark surface that is black on near-black, the glyph
 * vanished. Dark inverts it to the light ink (same 8% quiet). */
:root[data-theme='dark'] .watermark {
  filter: invert(1);
}
.state-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
}
.state-title {
  margin: 0;
  font-size: var(--tor-text-base);
  color: var(--color-text-primary);
}
.state-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 46ch;
}
.state-action {
  display: flex;
  justify-content: center;
  margin-top: var(--tor-space-1);
}
/* `block`: the body and the slot span the state's content width (the
   centered items become stretched ones; the text keeps its centering) */
.state-body.block,
.state-action.block {
  align-self: stretch;
  width: 100%;
}
.state-action :deep(a) {
  color: var(--color-link-text);
  font-size: var(--tor-text-sm);
}
</style>
