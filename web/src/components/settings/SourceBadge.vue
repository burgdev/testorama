<script setup lang="ts">
/**
 * SourceBadge: the settings-plane provenance chip (M1). The three-plane
 * model (user > project > global > built-in) states its source on every
 * effective key — this badge makes the plane VISIBLE inside editors.
 *
 * PLANES is a LIST, not a hardcoded trio (add-spaces design guard): the
 * resolution order global > [space — future] > project > user drives the
 * quiet→loud ramp, and a future 'space' plane slots in without redesign.
 *
 * Shape (critic round 2): a radius-6 CHIP, never the pill (999) — DESIGN
 * reserves the pill for status dots and toggles. One uniform rule: always
 * outline, never filled; the source codes by TEXT/BORDER color only.
 */
import { computed } from 'vue'

/** resolution order, outermost first — the badge ramp follows this */
const PLANES = ['global', 'space', 'project', 'user'] as const
type Plane = (typeof PLANES)[number]

const props = defineProps<{ source?: string }>()

const label = computed<Plane | 'default'>(() => {
  const s = props.source ?? ''
  return (PLANES as readonly string[]).includes(s) ? (s as Plane) : 'default'
})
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
/* one fill rule (none), color per plane — quiet→loud as precedence rises */
.src-global,
.src-space {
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
