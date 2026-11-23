<script setup lang="ts">
// S7 partition shim (dies with the defects-zone rewires) — the
// DefectStatusGlyph thin-wrapper form; props re-declared verbatim.
import TorResourceState from '@/components/ui/TorResourceState.vue'
const props = withDefaults(
  defineProps<{
    kind?: string
    error?: unknown
    title?: string
    hint?: string
    loading?: boolean
  }>(),
  { kind: undefined, error: undefined, title: undefined, hint: undefined, loading: false },
)
</script>
<template>
  <TorResourceState
    :kind="props.kind"
    :error="props.error"
    :title="props.title"
    :hint="props.hint"
    :loading="props.loading"
  />
</template>
