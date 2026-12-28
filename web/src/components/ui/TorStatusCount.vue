<script setup lang="ts">
/**
 * TorStatusCount (fix-report-overview DESIGN §2a): ONE count — the
 * unified status badge the owner asked for ("one unified status
 * number bage component... both should show the icon, the name
 * should only show the icon if not enaugh space (or with prop
 * (show/auto/hide)"). Two anatomies, one component:
 *
 *   chip  `[Name] (icon count)` — the name as quiet text, then
 *         TorCounterBar's capsule VERBATIM (fix-run-totals-design): the
 *         filled status pill + the fixed 14px icon box with the bare
 *         TreeItemIcon stroke in currentColor + the count. With the
 *         name hidden this IS today's TorCounterBar pill, pixel for
 *         pixel. Total = the neutral capsule + the Σ glyph.
 *   stat  Allure's stats-row anatomy (the oracle's
 *         .styles_metadata family, DESIGN 1e) with our icons: name
 *         above (12px, text-secondary), then icon 16 + 6px gap +
 *         bold count (16px, 700, tabular). The icon IS the swatch
 *         (ruling 2b: variant B — the tree row's own TreeItemIcon
 *         disc carries hue AND shape, so the never-color-alone law
 *         holds with the name hidden).
 *
 * The name ladder (show/auto/hide) is OWNED BY THE GROUP
 * (TorStatusCounts): the group's data-rung attribute drives the
 * ladder CSS (the group's :deep rules) — names hide into the sr-only
 * recipe (never display:none, they stay SR-readable), and at the
 * compact rung the full figure goes sr-only while the truncated
 * 3-sig-fig alias shows (compactCount — truncate, never round; the
 * full number always stays in the title + sr text).
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import TorIcon from '@/components/ui/TorIcon.vue'
import { compactCount } from '@/lib/format'
import type { TorStatusKey } from '@/components/ui/torStatusCount.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./torStatusCount.types, where every language tool resolves it */
export type { TorStatusKey } from '@/components/ui/torStatusCount.types'

const props = withDefaults(
  defineProps<{
    status: TorStatusKey
    /** absent: not read (openspec fix-loading-states, R1 and R4). The
     *  pill keeps its hue and its icon, a short block stands where the
     *  number comes, and its name says so: "Failed, loading". The host
     *  disables the control around it */
    count?: number
    /** no number because the read FAILED: no block and no "loading" */
    unread?: boolean
    /** chip = the capsule row anatomy; stat = Allure's stats row */
    variant?: 'chip' | 'stat'
    /** the name ladder; inside a group the GROUP decides (the prop is
     *  read by TorStatusCounts, not by this component's CSS) */
    name?: 'show' | 'auto' | 'hide'
    /** THE SELECTION STATE (fix-mobile-report-regressions task 2 — the
     *  owner: "every chip one height, the selection state reads by
     *  fill/border, never by size"): a filter host passes true while
     *  this status is picked. The ring is PAINT (a box-shadow halo on the
     *  capsule), so the chip's box is identical in every state — the
     *  report's Σ chip used to grow ~1.8× when it was the picked one.
     *  Non-interactive displays never pass it (the ring means "picked"). */
    selected?: boolean
  }>(),
  { variant: 'chip', name: 'auto', selected: false, count: undefined, unread: false },
)

const LABELS: Record<TorStatusKey, string> = {
  total: 'Total',
  failed: 'Failed',
  broken: 'Broken',
  passed: 'Passed',
  skipped: 'Skipped',
  unknown: 'Unknown',
}

const label = computed(() => LABELS[props.status])
/** THE COMPACT ALIAS ALWAYS RENDERS (fix-mobile-parity-2, the owner's
 *  report 2: "No statis number … only the Σ pill keeps its number"):
 *  the rung-2 CSS hides .tsc-full, and the old render guard (only
 *  when the alias differs, i.e. ≥10k) left every smaller count
 *  ICON-ONLY — the count DROPPED. Now the alias rides every pill
 *  (compactCount of a <10k figure IS the full figure) and the CSS
 *  owns visibility: the component default hides it, the group's
 *  rung-2 rule shows it — a standalone chip outside a group never
 *  shows two figures. */
const compactFigure = computed(() => compactCount(props.count ?? 0))
const known = computed(() => props.count !== undefined)
const waiting = computed(() => !known.value && !props.unread)
/** the words of a pill without its number */
const said = computed(() => (waiting.value ? `${label.value}, loading` : label.value))
const title = computed(() =>
  props.count === undefined
    ? said.value
    : `${props.count.toLocaleString()} ${props.status === 'total' ? 'total' : label.value.toLowerCase()}`,
)
</script>

<template>
  <span
    v-if="variant === 'chip'"
    class="tsc tsc-chip"
    :title="title"
  ><!-- CHIP: quiet name + TorCounterBar's capsule, verbatim -->
    <span
      v-if="name !== 'hide'"
      class="tsc-name"
      :aria-hidden="known ? undefined : 'true'"
    >{{ label }}</span><span
      v-if="!known"
      class="tor-sr"
    >{{ said }}</span><span
      class="pill"
      :class="[status, { selected: props.selected }]"
    ><!-- the capsule (TorCounterBar's .pill law, verbatim): filled
         status fill + the per-status ON-BG ink (the ink law, gated by
         statusContrast.spec.ts); Total = the neutral capsule (total
         never takes a status fill) with the Σ glyph --><span
      v-if="status === 'total'"
      class="glyph total-glyph"
      aria-hidden="true"
    ><TorIcon
      name="total"
      :size="14"
    /></span><span
      v-else
      class="glyph"
      :class="status"
      aria-hidden="true"
    ><PreactIsland
      :comp="TreeItemIcon"
      :island-props="{ status }"
    /></span><span
      v-if="waiting"
      class="tsc-wait tor-shimmer"
      aria-hidden="true"
    /><span
      v-else-if="count !== undefined"
      class="tsc-count"
    >
      <span class="tsc-full">{{ count.toLocaleString() }}</span><span
        class="tsc-compact"
        aria-hidden="true"
      >{{ compactFigure }}</span>
    </span></span>
  </span>

  <!-- STAT: Allure's stats-row anatomy, the icon IS the swatch (2b B) -->
  <span
    v-else
    class="tsc tsc-stat"
    :title="title"
  ><!-- STAT: Allure's stats-row anatomy, the icon IS the swatch (2b B) -->
    <span
      v-if="name !== 'hide'"
      class="tsc-name"
      :aria-hidden="known ? undefined : 'true'"
    >{{ label }}</span><span
      v-if="!known"
      class="tor-sr"
    >{{ said }}</span><span class="tsc-line"><!-- the disc: the tree row's own status mark — the package's
         default TreeItemIcon (colored disc + on-bg mark), NOT the
         bare stroke; Σ for total in text-secondary --><span
      v-if="status === 'total'"
      class="disc total-disc"
      aria-hidden="true"
    ><TorIcon
      name="total"
      :size="16"
    /></span><span
      v-else
      class="disc"
      aria-hidden="true"
    ><PreactIsland
      :comp="TreeItemIcon"
      :island-props="{ status }"
    /></span><span
      v-if="waiting"
      class="tsc-wait tor-shimmer"
      aria-hidden="true"
    /><span
      v-else-if="count !== undefined"
      class="tsc-count tor-nums"
    >
      <span class="tsc-full">{{ count.toLocaleString() }}</span><span
        class="tsc-compact"
        aria-hidden="true"
      >{{ compactFigure }}</span>
    </span></span>
  </span>
</template>

<style scoped>
/* the compact alias is HIDDEN BY DEFAULT (fix-mobile-parity-2):
 * only the GROUP's rung-2 rule (TorStatusCounts' :deep, higher
 * specificity) shows it — outside a group (the styleguide, a slotted
 * host without a rung) the full figure stands alone, never doubled */
.tsc-compact {
  display: none;
}
/* the short block where a waiting pill's number comes */
.tsc-wait {
  display: inline-block;
  width: 2ch;
  height: 8px;
  border-radius: var(--tor-radius-control);
}
/* ══ THE CHIP VARIANT ══════════════════════════════════════════════
 * the name: quiet text before the capsule; the rung CSS (group-side,
 * :deep) hides it into sr-only when the ladder steps down */
.tsc-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: none;
}
.tsc-chip .tsc-name {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
/* TorCounterBar's .pill, VERBATIM (fix-run-totals-design + the ink law
 * fix-b2-tokens B2-01): pill radius, min-height 20, padding 0 7,
 * --tor-text-min 600, tabular figures, the per-status -bg/-on-bg pair
 * (the base color is the fallback for a status not listed here) */
.pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 20px;
  padding: 0 7px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-min);
  font-weight: 600;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: var(--tor-status-on-fill);
}
.pill.total {
  /* the neutral capsule (rp-badge.total's recipe): Total never takes a
   * status fill — text-primary 10% over the pane */
  background: color-mix(in oklab, var(--color-text-primary) 10%, var(--color-bg-primary));
  color: var(--color-text-primary);
}
.pill.failed {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.pill.broken {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-on-bg);
}
.pill.passed {
  background: var(--color-status-passed-bg);
  color: var(--color-status-passed-on-bg);
}
.pill.skipped {
  background: var(--color-status-skipped-bg);
  color: var(--color-status-skipped-on-bg);
}
.pill.unknown {
  background: var(--color-status-unknown-bg);
  color: var(--color-status-unknown-on-bg);
}
/* THE ICON BOX (TorCounterBar's .glyph law, verbatim): a FIXED SQUARE —
 * the same geometry for every glyph so the drawn shapes center
 * identically; the TreeItemIcon disc quieted to a bare stroke in
 * currentColor so the glyph follows the capsule's per-status ink */
.glyph {
  --tree-item-icon-padding: 0;
  --tree-item-icon-bg: transparent;
  --tree-item-icon-fg: currentColor;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 14px;
  height: 14px;
}
.glyph :deep(.preact-island),
.glyph :deep(svg) {
  display: block;
  width: 14px;
  height: 14px;
}
/* the optical nudge, MEASURED (TorCounterBar's 4x zoom probe): the bang
 * glyphs' mass sits high; the marks ride DOWN a fraction onto the
 * digits' optical midline. The check, the cross and the dash measured
 * centered and stay put */
.glyph.broken :deep(svg) {
  transform: translateY(0.8px);
}
.glyph.unknown :deep(svg) {
  transform: translateY(0.5px);
}
/* THE SELECTION RING (fix-mobile-report-regressions task 2): the picked
 * status's capsule wears a 2px accent halo — the app's selected-chip
 * pair (accent-border over accent-bg-subtle, the .rp-qbtn.on tokens)
 * drawn as PAINT around the capsule. Deliberately NOT an outline: the
 * 1px-at-2px-offset outline is the ONE focus indicator (§5.1.7) — a
 * selected chip must never look focused. The box never changes: 20px
 * picked or not. */
.pill.selected {
  box-shadow:
    0 0 0 2px var(--color-accent-bg-subtle),
    0 0 0 3px var(--color-accent-border);
}
/* Σ in the capsule: same 14px box as the status glyphs (one optical
 * baseline), text-primary — the capsule's own ink */
.total-glyph {
  color: var(--color-text-primary);
}

/* ══ THE STAT VARIANT (Allure's stats-row anatomy, 1e) ═════════════
 * name above (12px, text-secondary, line-height 1.2, 6px below),
 * then icon 16 + 6px gap + count (16px, 700, tabular) */
.tsc-stat {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  flex: none;
}
.tsc-stat .tsc-name {
  font-size: var(--tor-text-min);
  line-height: 1.2;
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.tsc-line {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
/* the disc: the package's own TreeItemIcon in a fixed 16px box — the
 * colored disc with its on-bg mark (the tree row's mark), sized per
 * the ruling (the disc sits where Allure's 4×12 swatch sat) */
.disc {
  --tree-item-icon-padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 16px;
  height: 16px;
}
.disc :deep(.preact-island),
.disc :deep(svg) {
  display: block;
  width: 16px;
  height: 16px;
}
/* Σ in the stat row: text-secondary, never a fill (the ruling's ink
 * law for the total glyph) */
.total-disc {
  color: var(--color-text-secondary);
}
.tsc-stat .tsc-count {
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
</style>
