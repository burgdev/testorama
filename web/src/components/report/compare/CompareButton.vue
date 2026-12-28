<script setup lang="ts">
/**
 * CompareButton (fix-compare-unified item 2, opus M6): the ONE per-row
 * compare affordance — a real router-link carrying the compare icon
 * (Lucide git-compare-arrows via TorIcon; allureIcons has no compare
 * concept), 24px hit target, rendered as the FIRST cell of a row so
 * every compare surface scans one vertical line (history attempts,
 * matrix parameter sets, defect occurrences).
 *
 * States (the M6 ladder): --color-text-muted at rest, text-secondary
 * on ROW hover (the parent supplies `.row:hover :deep(.cmp-btn)` or
 * its row equivalent), text-primary over --color-control-bg-hover on
 * button hover, the focus ring on focus.
 *
 * Variants (one component, the whole grammar — the 'vs' text is gone):
 *   link          `to` present — a router-link (middle-click = new
 *                 tab); label is the aria-label AND the tooltip
 *                 ('Compare with this result' / '…variant' / '…occurrence')
 *   base          `base` — the row IS the comparison base (the current
 *                 attempt, the baseline run): the muted anchor glyph,
 *                 never a link
 *   unavailable   `unavailable` — a pair cannot be built: the icon
 *                 stays muted with the honest reason as title/aria
 *   (none)        renders nothing — the PARENT reserves the 24px cell
 *                 when alignment needs it (RunsRow's always-on cell)
 */
import type { RouteLocationRaw } from 'vue-router'
import TorIcon from '@/components/ui/TorIcon.vue'

withDefaults(
  defineProps<{
    /** the compare route location (the link variant) */
    to?: RouteLocationRaw
    /** the accessible name + tooltip: 'Compare with this result/variant/occurrence' */
    label?: string
    /** the row is the comparison base — the anchor glyph, no link */
    base?: boolean
    /** comparison impossible: the honest reason rides title/aria-label */
    unavailable?: string
  }>(),
  { to: undefined, label: 'Compare', base: false, unavailable: '' },
)
</script>

<template>
  <router-link
    v-if="to"
    class="cmp-btn tor-ring-inset tor-hit-square"
    :to="to"
    :title="label"
    :aria-label="label"
  >
    <TorIcon
      name="compare"
      :size="14"
    />
  </router-link>
  <span
    v-else-if="base"
    class="cmp-btn cmp-base tor-ring-inset"
    title="Comparison base: the other rows compare against this one"
  >
    <!-- FIX-ROUND RULING (opus review P1-1, DESIGN §2e): the base mark
         is a PIN — the anchored reference row — never a circle: the
         circle family is the defect lifecycle's alone, and `dot` wore
         the defect-open SOURCE (glyphLaw 8 pins by source) -->
    <TorIcon
      name="pin"
      :size="12"
    />
  </span>
  <span
    v-else-if="unavailable"
    class="cmp-btn cmp-off tor-ring-inset"
    role="img"
    :title="unavailable"
    :aria-label="unavailable"
  >
    <TorIcon
      name="compare"
      :size="14"
    />
  </span>
</template>

<style scoped>
/* the fixed 24px cell: every row's compare column, one width */
.cmp-btn {
  flex: none;
  width: 24px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
}
a.cmp-btn {
  cursor: pointer;
  /* a router-link, not the UA's link dress (no underline, no tint) */
  text-decoration: none;
  -webkit-tap-highlight-color: transparent;
}
a.cmp-btn:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
/* the base anchor glyph: muted, inert — the row you are standing on */
.cmp-base {
  color: var(--color-text-muted);
}
/* comparison impossible: the glyph stays muted (never opacity — the
 * dead-vs law, fix-ui-polish item 7) and the reason rides the title */
.cmp-off {
  color: var(--color-text-muted);
}
</style>
