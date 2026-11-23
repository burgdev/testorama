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
 *    compact control-radius counts; the two defect levels wear the
 *    COUNT-BADGE grammar (§2a.1): a stadium with the lane glyph at 12px
 *    + the count — the glyph keeps status from being color-only, so
 *    the two chips read apart without hue.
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
import TorIcon from '@/components/ui/TorIcon.vue'
import { DEFECT_STATE_GLYPH } from '@/lib/glyphs'
import type { NavBadge } from '@/stores/navBadges'

const props = defineProps<{
  badge: NavBadge
  /** the mini rail renders the dot form */
  mini?: boolean
}>()

/** the lane glyph per defect level (§2c): Open = the defect-open
 *  circle, Suggestions = the dashed suggestion ring — through the one
 *  glyph table, never a literal icon name here */
const LANE_GLYPH: Partial<Record<NavBadge['level'], string>> = {
  'defect-open': DEFECT_STATE_GLYPH.known.icon,
  'defect-suggested': DEFECT_STATE_GLYPH.queue.icon,
}

/** the chip caps at two glyphs (4 digits would crowd the row); the
 * storage percentages keep their % through the cap (Opus I3) */
const text = computed(() => {
  const pct = props.badge.level === 'warning' || props.badge.level === 'error'
  if (props.badge.count > 99) return pct ? '99%+' : '99+'
  return pct ? `${props.badge.count}%` : String(props.badge.count)
})

const glyph = computed(() => LANE_GLYPH[props.badge.level])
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
    v-else
    class="nav-badge-chip"
    :class="badge.level"
    :title="badge.aria"
    aria-hidden="true"
    data-testid="nav-badge-chip"
  >
    <TorIcon
      v-if="glyph"
      class="nav-badge-glyph"
      :name="glyph"
      :size="12"
    />{{ text }}
  </span>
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
/* the defect lanes: the COUNT-BADGE grammar (§2a.1/§2c) — a stadium
 * (the defect view's own badge shape; the shape keeps "new since your
 * visit" teal control-radius chips apart from "state of the world"
 * status-tone stadiums) holding the lane glyph at 12px + 2px gap + the
 * count. The tinted pairs measure 5.40/5.18 light, 8.45/10.47 dark
 * (probe), AA both themes. */
.nav-badge-chip.defect-open,
.nav-badge-chip.defect-suggested {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  padding: 0 6px;
  border-radius: var(--tor-radius-pill);
}
.nav-badge-chip.defect-open {
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.nav-badge-chip.defect-suggested {
  background: var(--color-status-unknown-bg-subtle);
  color: var(--color-status-unknown-text);
}
.nav-badge-glyph {
  flex: none;
}
</style>
