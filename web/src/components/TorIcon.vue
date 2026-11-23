<script setup lang="ts">
// S7 partition shim: the component lives at ui/TorIcon.vue — the
// defects-zone files still import this path at HEAD (they carry the
// custom-patterns lane's WIP and land rewired; then this shim dies).
// The thin-wrapper form (the DefectStatusGlyph precedent): a REAL
// component with its own HMR id; props re-declared verbatim so the
// call sites keep their type checking; the rest falls through.
import TorIcon from '@/components/ui/TorIcon.vue'
const props = withDefaults(defineProps<{ name: string; size?: number }>(), { size: 16 })
</script>
<template><TorIcon :name="props.name" :size="props.size" /></template>
