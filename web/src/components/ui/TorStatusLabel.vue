<script setup lang="ts">
/**
 * Status label: 8px dot + plain status-colored text — the quiet table/tree
 * presentation (DESIGN.md v2 §2: solid pills are gone; the label always
 * rides along so color is never the only signal). For pane headers use
 * TorStatusChip (the subtle badge); for aggregates use TorCounterBar.
 *
 * add-design-system S1 (task 1.4): the label vocabulary is THE one
 * map in styles/statusPalette.ts (STATUS_LABEL — shared with
 * TorStatusChip so the two can never drift again).
 */
import { statusLabel } from '@/styles/statusPalette'

withDefaults(defineProps<{ status: string; label?: string }>(), { label: undefined })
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
    <span>{{ label ?? statusLabel(status) }}</span>
  </span>
</template>
