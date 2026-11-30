<script setup lang="ts">
/**
 * Status/verdict chip — the BADGE presentation (fix-status-styles,
 * owner round 2026-11-11): an opaque capsule in the status fill with
 * the white label (the awesome report's grammar — "use the pass color
 * as bg"). The label always rides along, so color is never the only
 * signal; the fill/text pair is the AA-measured --color-status-*-bg +
 * --tor-status-on-fill binding (brand.css). no-results stays NEUTRAL
 * (an empty run is an observation, not a status). For the quiet
 * table/tree presentation use TorStatusLabel (dot + colored text); for
 * aggregates use TorCounterBar.
 *
 * add-design-system S1 (task 1.4): the label vocabulary is THE one
 * map in styles/statusPalette.ts (STATUS_LABEL — shared with
 * TorStatusLabel so the two can never drift again); the chip gains the
 * `unstable` verdict it lacked (§1.4's drift). The unstable capsule
 * fill is a base.css token question (S1b's zone), not this file's.
 */
import { computed } from 'vue'
import { STATUS_LABEL, statusLabel } from '@/styles/statusPalette'

const props = withDefaults(defineProps<{ status: string; compact?: boolean }>(), { compact: false })

/** THE LOWERCASE WORD (add-ui-page-anatomy, L36): the palette's keys are
 *  lowercase, and a host may send Allure's capitalized word straight from
 *  a report field ("Failed"). The chip reads whatever it receives as the
 *  palette's key; an unknown status keeps its raw string (statusLabel's
 *  contract). The fill class follows the same key. */
const key = computed(() => props.status.toLowerCase())
const word = computed(() => (STATUS_LABEL[key.value] === undefined ? props.status : statusLabel(key.value)))
</script>

<template>
  <span
    class="tor-status-chip"
    :class="key"
    :data-status="key"
  >{{ word }}</span>
</template>
