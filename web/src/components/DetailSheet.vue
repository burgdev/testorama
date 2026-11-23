<script setup lang="ts">
/**
 * DetailSheet — THE SHIM (add-design-system S-N, task N.2): the
 * component generalized into `ui/TorSheet.vue`; this file stays so no
 * phase-C import is rewritten (the report, defects and cases hosts
 * keep this path and their contract: the `detail-sheet` /
 * `detail-sheet-back` testids, the `close` + `pane-keydown` emits, the
 * `actions` slot, the `tor-detail-open` compact-chrome class). S6/S4
 * adopt the primitive directly; S7 (task 7.2) deletes this shim.
 *
 * THE FORM (the S3 opus-review fix round's should-fix 6, applied here
 * after the steer): the one-line re-export broke dev HMR — the SFC
 * compiler wraps template-less default exports in `_export_sfc(…)`,
 * and assigning the imported component overwrote TorSheet's
 * `__hmrId`/`__file`, so edits to ui/TorSheet.vue never hot-reloaded.
 * A thin wrapper is a REAL component with its OWN id — the inner
 * component keeps its own HMR record. The props are re-declared and
 * forwarded so call sites keep their type checking. (`export {
 * default } from` stays banned: vue-tsc rejects it inside an SFC —
 * TS2528.)
 *
 * The generalization adds what DetailSheet hard-coded: the right
 * placement is now one of two (bottom = the compact menu sheet), the
 * sheet registers in the LAYER STACK (§7.3 — one owner for Esc, Back,
 * focus and the inert set; NDrawer's own trap/Esc are off), and the
 * URL law is documented on the primitive (`url-key`).
 */
import TorSheet from '@/components/ui/TorSheet.vue'

const props = withDefaults(
  defineProps<{
    /** the URL-derived open state (controlled: the host owns it) */
    open: boolean
    /** the header's title (the selected thing's name) */
    title: string
    /** the dialog's accessible name */
    label?: string
    /** the Back affordance's accessible label */
    backLabel?: string
  }>(),
  { label: 'Details', backLabel: 'Back' },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'pane-keydown', ev: KeyboardEvent): void
}>()
</script>

<template>
  <!-- eslint-disable-next-line vue/max-attributes-per-line -->
  <TorSheet route-bound :open="props.open" :title="props.title" :label="props.label" :back-label="props.backLabel" @close="emit('close')" @pane-keydown="emit('pane-keydown', $event)">
    <template #actions>
      <slot name="actions" />
    </template>
    <slot />
  </TorSheet>
</template>
