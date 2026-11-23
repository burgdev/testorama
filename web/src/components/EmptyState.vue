<script setup lang="ts">
// S7 partition shim (dies with the defects-zone rewires) — the
// DefectStatusGlyph thin-wrapper form; props/emits re-declared
// verbatim from ui/TorEmptyState.vue.
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
const props = defineProps<{ title: string; hint?: string }>()
defineEmits<{ retry: [] }>()
</script>
<template><TorEmptyState :title="props.title" :hint="props.hint" @retry="$emit('retry')" /></template>
