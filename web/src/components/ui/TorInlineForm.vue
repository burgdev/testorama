<script setup lang="ts">
/**
 * THE inline form (audit cluster 2, improvement I3 + S-C3 #11): the
 * ONE well-and-field grammar for every "add a rule" form — the
 * notification subscribe form, the milestone sources form, the
 * requirements sources forms carried verbatim-duplicated
 * `.form/.f/.in/em` blocks (the extraction threshold's third use was
 * the audit's finding).
 *
 * THE CONTRACT (the I3 ruling):
 * - the well is a CONTAINER, so it sits on the SURFACE RAMP
 *   (--color-bg-raised + the 1px dashed border), never a control
 *   fill — containers are not controls (DESIGN.md §Semantic vars);
 * - labels are secondary 500, hints secondary 400 — R0-a (muted is
 *   licensed only on the bare surfaces, L21) and R0-b (quieter text
 *   picks a lower token, never opacity, L22);
 * - every field uses ONE control grammar: raw inputs read
 *   `.tor-iff-in` (the control fill — the same `--color-control-bg`
 *   Naive's NSelect paints, coherent since I1's neutral rebind), so
 *   "the same kind of field" never shows two looks again.
 *
 * The fields are SLOT content (the consumer owns its v-models and
 * testids); the contract rides the `tor-iff-*` classes styled through
 * :deep() — slot content belongs to the consumer's scope.
 *
 * Emits `submit` on the form's own submit (Enter in a text field);
 * buttons stay the consumer's (their zone owns the primary grammar).
 */
defineProps<{
  /** the well's leading line (the "Add rule" context) — optional */
  title?: string
}>()

defineEmits<{ submit: [] }>()
</script>

<template>
  <form
    class="tor-iff"
    @submit.prevent="$emit('submit')"
  >
    <p
      v-if="title"
      class="tor-iff-title"
    >
      {{ title }}
    </p>
    <slot />
    <div
      v-if="$slots.actions"
      class="tor-iff-actions"
    >
      <slot name="actions" />
    </div>
  </form>
</template>

<style scoped>
.tor-iff {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  /* I3: the well is a container — the SURFACE ramp, never a fill */
  background: var(--color-bg-raised);
}
/* the fields (slot content — :deep crosses the consumer's scope) */
.tor-iff :deep(.tor-iff-field) {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
/* R0-a: a label on the raised well reads secondary 500 (muted is the
 * bare-surface tier, L21); R0-b: the hint is the token step down,
 * never opacity (L22) */
.tor-iff :deep(.tor-iff-field > span) {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  font-weight: 500;
}
.tor-iff :deep(.tor-iff-field > span em) {
  font-style: normal;
  font-weight: 400;
  color: var(--color-text-secondary);
}
/* ONE control grammar: the same control fill Naive's selects paint
 * (the border marks text entry; selects stay borderless — the fill is
 * what makes the family read as one) */
.tor-iff :deep(.tor-iff-in) {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.tor-iff-title {
  grid-column: 1 / -1;
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  color: var(--color-text-secondary);
}
.tor-iff-actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
}
</style>
