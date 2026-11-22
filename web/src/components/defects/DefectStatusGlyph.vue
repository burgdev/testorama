<script setup lang="ts">
/**
 * SHIM (add-design-system S3, task 3.4): the component lives at
 * components/entity/DefectStatusGlyph.vue — this file stays so no
 * phase-C import is rewritten; S4/S6 rewire their own, S7 deletes it.
 *
 * THE FORM (the opus-review fix round, should-fix 6): the previous
 * one-line re-export (`import X; export default X`) broke dev HMR —
 * the SFC compiler wraps template-less default exports in
 * `_export_sfc(_sfc_main, [["__file", …]])`, and assigning the
 * IMPORTED component overwrote the real DefectStatusGlyph's
 * `__hmrId`/`__file`, so edits to entity/DefectStatusGlyph.vue never
 * hot-reloaded (devtools showed the shim's path; production was
 * unaffected). A thin wrapper is a REAL component with its OWN id —
 * the inner component keeps its own HMR record. The props are
 * re-declared and forwarded so call sites keep their type checking;
 * class/style and the rest fall through to the single root.
 * (`export { default } from` stays banned here: vue-tsc rejects it
 * inside an SFC — TS2528.)
 */
import EntityDefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'

const props = defineProps<{
  status: string
  variant?: 'row' | 'pill'
  showLabel?: boolean
}>()
</script>

<template>
  <EntityDefectStatusGlyph
    :status="props.status"
    :variant="props.variant"
    :show-label="props.showLabel"
  />
</template>
