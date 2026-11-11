<script setup lang="ts">
/**
 * Status label: 8px dot + plain status-colored text — the quiet table/tree
 * presentation (DESIGN.md v2 §2: solid pills are gone; the label always
 * rides along so color is never the only signal). For pane headers use
 * StatusChip (the subtle badge); for aggregates use CounterBar.
 */
withDefaults(defineProps<{ status: string; label?: string }>(), { label: undefined })
const LABEL: Record<string, string> = {
  failed: 'failed',
  broken: 'broken',
  passed: 'passed',
  skipped: 'skipped',
  unknown: 'unknown',
  unstable: 'unstable', // Testorama-derived verdict: fails exist AND every fail links to an open defect
  'no-results': 'no results', // Testorama-derived verdict (fix-honest-verdicts, audit C1): finished run, zero results — rendered NEUTRAL (base.css), never a status hue: an empty run is an observation, not a green read
}
</script>

<template>
  <span
    class="tor-status-label"
    :class="status"
    :data-status="status"
  >
    <span
      class="tor-status-dot"
      :class="status"
      aria-hidden="true"
    />
    <span>{{ label ?? LABEL[status] ?? status }}</span>
  </span>
</template>
