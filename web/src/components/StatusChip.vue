<script setup lang="ts">
/**
 * Status/verdict chip — the BADGE presentation (fix-status-styles,
 * owner round 2026-11-11): an opaque capsule in the status fill with
 * the white label (the awesome report's grammar — "use the pass color
 * as bg"). The label always rides along, so color is never the only
 * signal; the fill/text pair is the AA-measured --color-status-*-bg +
 * --tor-status-on-fill binding (brand.css). no-results stays NEUTRAL
 * (an empty run is an observation, not a status). For the quiet
 * table/tree presentation use StatusLabel (dot + colored text); for
 * aggregates use CounterBar.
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
  >{{ LABEL[status] ?? status }}</span>
</template>
