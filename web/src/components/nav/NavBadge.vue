<script setup lang="ts">
/**
 * NavBadge (openspec add-ux-overhaul, lane G6): one nav item's badge.
 *
 * Two renderings, one component (the rail state drives them — and so
 * does the PLACEMENT: App.vue mounts the dot form INSIDE .nav-icon and
 * the chip form AFTER .nav-label, so the row reads [icon] label [3]):
 *  — MINI: a DOT ONLY on the icon's corner (user ruling 2026-11-08:
 *    "in mini view add only a dot to the icon as info") — no count text
 *    at any level; the dot's intent color carries the level.
 *  — EXPANDED: the count beside the label (compact chip: "3", "87%").
 *
 * Color law (DESIGN.md): intent tokens carry UI meaning — NEVER status
 * hues. new → brand primary intent (the nudge to look), sticky → info,
 * warning/error → the matching intent sets. The dot/chip spans are
 * aria-hidden: the nav LINK's aria-label carries the full meaning (the
 * dot alone carries no magnitude), and the badge never enters the tab
 * order (no focus trap inside the link).
 */
import { computed } from 'vue'
import type { NavBadge } from '@/stores/navBadges'

const props = defineProps<{
  badge: NavBadge
  /** the mini rail renders the dot form */
  mini?: boolean
}>()

/** the chip caps at two glyphs (4 digits would crowd the row); the
 * storage percentages keep their % through the cap (Opus I3) */
const text = computed(() => {
  const pct = props.badge.level === 'warning' || props.badge.level === 'error'
  if (props.badge.count > 99) return pct ? '99%+' : '99+'
  return pct ? `${props.badge.count}%` : String(props.badge.count)
})
</script>

<template>
  <!-- aria-hidden: the meaning rides the link's aria-label -->
  <span
    v-if="mini"
    class="nav-badge-dot"
    :class="badge.level"
    aria-hidden="true"
    data-testid="nav-badge-dot"
  />
  <span
    v-else
    class="nav-badge-chip"
    :class="badge.level"
    aria-hidden="true"
    data-testid="nav-badge-chip"
  >{{ text }}</span>
</template>

<style scoped>
/* the mini dot: 8px (the space-2 step), the icon's top-right corner;
 * level = intent hue. The 2px ring lifts it off the icon; App.vue
 * re-rings it on ACTIVE rows so it never clashes with the active pill */
.nav-badge-dot {
  position: absolute;
  top: -3px;
  right: -5px;
  width: var(--tor-space-2);
  height: var(--tor-space-2);
  border-radius: var(--tor-radius-pill); /* dots are the pill's one job */
  box-shadow: 0 0 0 2px var(--color-bg-canvas);
}
.nav-badge-dot.new {
  background: var(--color-intent-primary-bg);
}
.nav-badge-dot.sticky {
  background: var(--color-intent-info-bg);
}
.nav-badge-dot.warning {
  background: var(--color-intent-warning-bg);
}
.nav-badge-dot.error {
  background: var(--color-intent-danger-bg);
}

/* the expanded chip: count BESIDE THE LABEL (G6 ruling; fix round
 * moved it out of .nav-icon). The chip carries NO auto margin — the
 * row itself is right-anchored (owner round 2026-11-09) so label,
 * chip and icon hug the right edge as one cluster; an auto margin
 * here would strand the label at the rail's far left on badged rows.
 * Control radius (a count chip, never a pill), subtle intent bg +
 * intent text */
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
.nav-badge-chip.sticky {
  background: var(--color-intent-info-bg-subtle);
  color: var(--color-intent-info-text);
}
.nav-badge-chip.warning {
  background: var(--color-intent-warning-bg-subtle);
  color: var(--color-intent-warning-text);
}
.nav-badge-chip.error {
  background: var(--color-intent-danger-bg-subtle);
  color: var(--color-intent-danger-text);
}
</style>
