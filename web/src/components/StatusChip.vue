<script setup lang="ts">
// S7 partition shim (dies with the defects-zone rewires) — the
// DefectStatusGlyph thin-wrapper form; props re-declared verbatim.
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
const props = withDefaults(defineProps<{ status: string; compact?: boolean }>(), { compact: false })
</script>
<template><TorStatusChip :status="props.status" :compact="props.compact" /></template>
