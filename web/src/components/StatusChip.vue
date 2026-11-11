<script setup lang="ts">
/**
 * Status/verdict chip: label always visible (color is never the only
 * signal — DESIGN.md a11y). Compact variant keeps the label; use StatusDot
 * for table density where the column header carries the meaning.
 */
withDefaults(defineProps<{ status: string; compact?: boolean }>(), { compact: false })
const LABEL: Record<string, string> = {
  failed: 'failed',
  broken: 'broken',
  passed: 'passed',
  skipped: 'skipped',
  unknown: 'unknown',
  'no-results': 'no results', // Testorama-derived verdict (fix-honest-verdicts, audit C1): neutral — never a status hue
}
</script>

<template>
  <span
    class="tor-status-chip"
    :class="status"
    :data-status="status"
  >
    <span
      class="tor-status-dot"
      :class="status"
      aria-hidden="true"
    />
    <span>{{ LABEL[status] ?? status }}</span>
  </span>
</template>
