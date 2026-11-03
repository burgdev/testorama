<script setup lang="ts">
/**
 * SourceBadge: the settings-plane provenance chip (M1). The three-plane
 * model (user > project > global > default) states its source on every
 * effective key — this badge makes the plane VISIBLE inside editors.
 *
 * Shape (critic round 2): a radius-6 CHIP, never the pill (999) — DESIGN
 * reserves the pill for status dots and toggles. One uniform rule: always
 * outline, never filled; the source codes by TEXT/BORDER color only,
 * quiet→loud as precedence rises (default → global → project → user).
 */
import { computed } from 'vue'

const props = defineProps<{ source?: string }>()

const KNOWN = new Set(['user', 'project', 'global', 'default'])

const label = computed(() => (props.source && KNOWN.has(props.source) ? props.source : 'default'))
</script>

<template>
  <span
    class="src-badge"
    :class="`src-${label}`"
    :title="`Value comes from the ${label} plane`"
    data-testid="source-badge"
  >{{ label }}</span>
</template>

<style scoped>
.src-badge {
  display: inline-block;
  padding: 1px 8px;
  /* the chip scale — 999 is reserved for status dots and toggles */
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: transparent;
  color: var(--color-text-muted);
  font-size: 11px;
  line-height: 16px;
  text-transform: capitalize;
  white-space: nowrap;
}
/* one fill rule (none), color per source — reads as a legend, not noise */
.src-global {
  color: var(--color-text-secondary);
}
.src-project {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong, var(--color-border-default));
}
.src-user {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
}
/* nothing set anywhere: dashed = the built-in answers */
.src-default {
  border-style: dashed;
}
</style>
