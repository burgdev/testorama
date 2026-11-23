<script setup lang="ts">
/**
 * TorStatusLetter (fix-mobile-report, the owner's ask 5): the compact
 * tier's status glyph — ONE letter (T total / P passed / B broken /
 * F failed / S skipped / U unknown) in the status's own text color.
 *
 * THE LAW (the owner's list "T, P, B, F, S" mapped to Total, Passed,
 * Broken, Failed, Skipped): on the narrow screen the icon glyphs give
 * way to letters, and status NEVER rides color alone — the letter IS
 * the glyph, the hue is the reinforcement (AGENTS.md status law;
 * DESIGN.md's never-color-alone). The full word rides the accessible
 * name (role="img" + aria-label) and the surrounding title/tooltip.
 *
 * Rendering: ALWAYS in the DOM beside the TreeItemIcon island it
 * replaces; CSS swaps them at the tier line ((max-width: 640px) — the
 * repo's one compact literal) so deep recursion (the tree) never
 * needs viewport plumbing. 12px semibold: the type floor applies to
 * glyphs that carry meaning (reportTypeFloor ledger).
 */
import { computed } from 'vue'

const LETTERS: Record<string, string> = {
  total: 'T',
  passed: 'P',
  broken: 'B',
  failed: 'F',
  skipped: 'S',
  unknown: 'U',
}

const props = defineProps<{ status: string }>()

const letter = computed(() => LETTERS[props.status] ?? 'U')
</script>

<template>
  <span
    class="tor-status-letter"
    :class="`s-${status}`"
    role="img"
    :aria-label="status"
    :data-testid="`status-letter-${status}`"
  >{{ letter }}</span>
</template>

<style scoped>
.tor-status-letter {
  display: none; /* wide: the icon glyph is the parity anatomy */
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: var(--tor-text-2xs); /* 12px — the floor holds for glyphs */
  line-height: 1;
  font-family: var(--tor-font-ui);
  user-select: none;
}
/* the status families' OWN text tokens (never a hue-only mark) */
.s-total { color: var(--color-text-secondary); }
.s-passed { color: var(--color-status-passed-text); }
.s-broken { color: var(--color-status-broken-text); }
.s-failed { color: var(--color-status-failed-text); }
.s-skipped { color: var(--color-status-skipped-text); }
.s-unknown { color: var(--color-text-muted); }

/* THE TIER SWAP (lib/viewport's compact literal): below 640 the
 * letters are the glyph. The host surface hides its icon island at
 * the same line — one law, two rules, no JS. */
@media (max-width: 640px) {
  .tor-status-letter {
    display: inline-flex;
  }
}
</style>
