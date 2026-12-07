<script lang="ts">
/** the chip's SHOWN text (fix round, R1): the cap the chip renders,
 *  shared with App.vue's navAriaLabel so the link's name carries exactly
 *  what the badge shows — one capping rule, two readers. (fix round, F2:
 *  the divider's law lives on the defect-badge rule below.) */
export function badgeText(b: { count: number; level: string }): string {
  const pct = b.level === 'warning' || b.level === 'error'
  if (b.count > 99) return pct ? '99%+' : '99+'
  return pct ? `${b.count}%` : String(b.count)
}
</script>

<script setup lang="ts">
/**
 * NavBadge (openspec add-ux-overhaul, lane G6 + fix-defect-icon-system
 * §2c): one nav item's badge (the shell may mount two — the Defects
 * rail carries its open and suggested lanes at once).
 *
 * Two renderings, one component (the rail state drives them — and so
 * does the PLACEMENT: App.vue mounts the dot form INSIDE .nav-icon and
 * the chip form AFTER .nav-label, so the row reads [icon] label [3]):
 *  — MINI: a DOT ONLY on the icon's corner (user ruling 2026-11-08:
 *    "in mini view add only a dot to the icon as info") — no count text
 *    at any level; the two defect lanes split corners (Open top-right,
 *    Suggestions bottom-right — position is the non-hue cue; the dots
 *    fill with the tone's -TEXT token, which measures >= 3:1 on the
 *    canvas in both themes where -bg measured 2.83:1 in dark).
 *  — EXPANDED: the count beside the label. The new-items chips stay
 *    compact control-radius counts; the defect lanes are ONE stadium
 *    badge (fix-a11y-floors-and-popovers, the owner's steer of
 *    2026-12-07: "the title Defects is cutoff when I have 99+ ... just
 *    two numbers with different colors"): the OPEN count first, a thin
 *    divider (a gap in the badge's own ground), the SUGGESTED count
 *    second, each in its lane's tinted pair, NO glyph. The order and the
 *    divider are the non-colour cue ("status never colour alone"): the
 *    first number is open, the second suggested; the link's accessible
 *    name and the badge's title say it in words. A lane alone is one
 *    number in the same stadium. The link's name also carries the badge's
 *    SHOWN forms right behind the label (fix round, R1: the row's visible
 *    text must be part of its accessible name, WCAG 2.5.3 — App.vue
 *    renders "Defects 99+ 99+: 150 open defects, 1211 suggestions").
 *
 * Color law (DESIGN.md): intent tokens carry UI meaning — NEVER status
 * hues, EXCEPT the two defect levels, which carry the defect view's
 * lane colors by the owner's 2026-11-22 ruling (fix-defect-icon-system
 * §2c; the exception is written into root DESIGN.md §Color semantics).
 * new → brand primary intent (the nudge to look), warning/error → the
 * matching intent sets. The dot/chip spans are aria-hidden: the nav
 * LINK's aria-label carries the full meaning (the dot alone carries no
 * magnitude), and the badge never enters the tab order (no focus trap
 * inside the link); the chips carry a title for mouse users.
 */
import { computed } from 'vue'
import type { NavBadge } from '@/stores/navBadges'

const props = defineProps<{
  badge: NavBadge
  /** the SECOND defect lane when both are live (the shell mounts the
   *  first lane's badge with its peer: one stadium, two numbers) */
  peer?: NavBadge
  /** the mini rail renders the dot form */
  mini?: boolean
}>()

/** the chip's shown text — badgeText above (one capping rule, the
 *  link's name reads the same forms) */
const textOf = badgeText

/** a defect lane renders as the ONE stadium: the badge, then its peer */
const isDefect = computed(() => props.badge.level === 'defect-open' || props.badge.level === 'defect-suggested')
const lanes = computed(() => (props.peer ? [props.badge, props.peer] : [props.badge]))
const title = computed(() => lanes.value.map((b) => b.aria).join(', '))
</script>

<template>
  <!-- aria-hidden: the meaning rides the link's aria-label; the title
       serves the mouse (a dot carries no hover text of its own) -->
  <span
    v-if="mini"
    class="nav-badge-dot"
    :class="[badge.level, { bottom: badge.level === 'defect-suggested' }]"
    aria-hidden="true"
    data-testid="nav-badge-dot"
  />
  <span
    v-else-if="isDefect"
    class="nav-badge-chip defect-badge"
    :title="title"
    aria-hidden="true"
    data-testid="nav-badge-chip"
  >
    <!-- THE INTER-NUMBER SPACE (fix round 2, R2-F1): one whitespace text
         node between the two numbers, or axe reads the row as "Defects
         312" at 3/12 (the digits glue: the v-for's spans are adjacent in
         the DOM) and the mismatch survives every UNCAPPED two-lane pair —
         only 99+/99+ splits its own tokens on the plus signs. A
         whitespace-only flex item does not render: no geometry moves
         (the review measured the chip at the same px before/after). -->
    <template
      v-for="(b, i) in lanes"
      :key="b.level"
    >{{ i > 0 ? ' ' : '' }}<span
      class="nav-badge-num"
      :class="b.level"
      :data-testid="`nav-badge-${b.level}`"
    >{{ textOf(b) }}</span></template>
  </span>
  <span
    v-else
    class="nav-badge-chip"
    :class="badge.level"
    :title="badge.aria"
    aria-hidden="true"
    data-testid="nav-badge-chip"
  >{{ textOf(badge) }}</span>
</template>

<style scoped>
/* the mini dot: 8px (the space-2 step), the icon's corner; the defect
 * lanes take their own corners (Open top-right = today's position,
 * Suggestions bottom-right) so the two never stack into one blob and
 * the order is learnable (urgent on top); a suggestions-only project
 * keeps the bottom-right seat. Level = intent hue for the UI levels,
 * the tone's -text token for the defect lanes (the exact color the
 * defect view prints the lane's glyph and word in). The 2px ring lifts
 * it off the icon; App.vue re-rings it on ACTIVE rows so it never
 * clashes with the active pill */
.nav-badge-dot {
  position: absolute;
  top: -3px;
  right: -5px;
  width: var(--tor-space-2);
  height: var(--tor-space-2);
  border-radius: var(--tor-radius-pill); /* dots are the pill's one job */
  box-shadow: 0 0 0 2px var(--color-bg-canvas);
}
.nav-badge-dot.bottom {
  top: auto;
  bottom: -3px;
}
.nav-badge-dot.new {
  background: var(--color-intent-primary-bg);
}
.nav-badge-dot.warning {
  background: var(--color-intent-warning-bg);
}
.nav-badge-dot.error {
  background: var(--color-intent-danger-bg);
}
.nav-badge-dot.defect-open {
  background: var(--color-status-failed-text);
}
.nav-badge-dot.defect-suggested {
  background: var(--color-status-unknown-text);
}

/* the expanded chip: count BESIDE THE LABEL (G6 ruling; fix round
 * moved it out of .nav-icon). The chip carries NO auto margin — the
 * row itself is right-anchored (owner round 2026-11-09) so label,
 * chip and icon hug the right edge as one cluster; an auto margin
 * here would strand the label at the rail's far left on badged rows.
 * Control radius (a count chip, never a pill), subtle intent bg +
 * intent text for the new-items grammar. */
.nav-badge-chip {
  flex: none;
  min-width: 20px;
  padding: 0 5px; /* no token: the chip's own 5px inset — the space scale is 4/8 steps */
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  line-height: 16px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}
.nav-badge-chip.new {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.nav-badge-chip.warning {
  background: var(--color-intent-warning-bg-subtle);
  color: var(--color-intent-warning-text);
}
.nav-badge-chip.error {
  background: var(--color-intent-danger-bg-subtle);
  color: var(--color-intent-danger-text);
}
/* THE DEFECT BADGE (fix-a11y-floors-and-popovers; the owner's steer of
 * 2026-12-07): ONE stadium holding two numbers, open then suggested, in
 * the defect view's own lane colours (the owner's 2026-11-22 ruling), no
 * glyph. Each number sits on its lane's tint; the divider is the 1px gap
 * between them, the badge's own opaque ground showing through. Order and
 * divider are the non-colour cue; the link's name and the title carry the
 * words. The row never truncates its label for the badge (the badge is
 * about 56px at 99+ and 99+, where the two glyph chips took about 88).
 *
 * THE DIVIDER (F2 fix round): the two numbers part by 2px of the badge's
 * own ground — max(1px, calc(var(--tor-space-1) / 2)) — because ONE css
 * pixel straddles two device pixels whenever the row's fractional text
 * widths land the gap off-grid: at deviceScaleFactor 1 the seam read as
 * two pills abutting (the UI review's F2 pixel scan found no pure ground
 * pixel). Any 2px run contains a whole device pixel, so the ground always
 * renders at least one full device pixel at 1x (a clean 4-device-px line
 * at 2x); still the thin divider the ruling names — max() keeps the 1px
 * floor should the space scale ever shrink.
 *
 * THE BADGE PAINTS ITS OWN GROUND (R9 / SHELL-2): each lane's fill is an
 * 8%-16% TINT (the status -bg-subtle token, alpha), so the rail row under
 * it used to show through; on the ACTIVE band (a 16% teal mix) the light
 * pair read 4.45 (open) and 4.32 (suggested), under the 4.5 floor. The
 * stadium lays the canvas token (opaque) under the tints (background-
 * image layers over the ground's background-color), so the fill is the
 * tint-over-canvas pair on EVERY surface: the rail's rest, hover and
 * active row, the bottom bar's More sheet. Measured pairs (the contrast
 * gate's own math, statusContrast.spec.ts): light 5.40 (open) / 5.18
 * (suggested), dark 8.45 / 10.47, AA in both themes. The status TEXT
 * tokens are Allure's dialect and stay unstepped. */
.nav-badge-chip.defect-badge {
  display: inline-flex;
  align-items: stretch;
  gap: max(1px, calc(var(--tor-space-1) / 2));
  min-width: 0;
  padding: 0;
  overflow: hidden;
  border-radius: var(--tor-radius-pill);
  background-color: var(--color-bg-canvas);
}
.nav-badge-num {
  padding: 0 6px;
}
.nav-badge-num.defect-open {
  background-image: linear-gradient(var(--color-status-failed-bg-subtle), var(--color-status-failed-bg-subtle));
  color: var(--color-status-failed-text);
}
.nav-badge-num.defect-suggested {
  background-image: linear-gradient(var(--color-status-unknown-bg-subtle), var(--color-status-unknown-bg-subtle));
  color: var(--color-status-unknown-text);
}
</style>
