<script setup lang="ts">
/**
 * DefectStatusGlyph (add-design-system S3, task 3.4 — moved to
 * components/entity/: it knows defect STATES, the entity-card
 * domain): the ONE component that owns the defect state's
 * visible mark, in two grammars (fix-defect-icon-system §2a.1 — and
 * ONLY two; the third, the count badge, lives on the registry chips
 * and the nav badges). The old components/defects/DefectStatusGlyph.vue
 * is a one-line re-export SHIM of this file (the DetailSheet pattern):
 * no import outside S3's zone was rewritten in phase C — S4 and S6
 * rewire their own, and S7 deletes the shim.
 *
 *   variant="row"  (default) icon + tinted word at 12px — the registry
 *                  rows, the report tree leaves (icon-only), the result
 *                  defects tab, the signature tab and the Overview's
 *                  latest-defects list (never color alone)
 *   variant="pill" the detail header's state pill — pill radius, a
 *                  tinted -bg-subtle + -text pair, an 18px disc holding
 *                  the glyph at 11px, the word at 13px/600 (the tone
 *                  crossfades 200ms on a state change, instant under
 *                  reduced motion)
 *
 * THE CIRCLE GRAMMAR (DESIGN.md §2a): ring = phase (dashed candidate /
 * outline active / filled settled), inner mark = which state, tone =
 * the lane. The icon and tone per state come from lib/glyphs
 * DEFECT_STATE_GLYPH — one table for the whole app; the titles (the
 * hover words) stay local. Triangles are alarms (regressed) and
 * non-circles are modifiers (muted): never a state's glyph.
 *
 * One vocabulary: every word comes from workflow.ts stateLabel() (X1),
 * so the rows, the pill, the groups and the aria names can never drift.
 * The wire words (new/known/fixed/…) never render; the wire state rides
 * the data-glyph/data-state attributes only.
 *
 * Status hues stay Allure-true (DESIGN.md: statuses are the shared
 * language; brand teal never means a status). The Open lane is ONE
 * lane with one red: known reads the failed tone like the registry's
 * Open chip and the nav badge (§2a's table); salmon `broken` keeps its
 * single meaning, the Allure result status.
 */
import { computed } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import { defectGlyph } from '@/lib/glyphs'
import { stateLabel } from '@/components/defects/workflow'

const props = withDefaults(
  defineProps<{
    /** defect state (new|known|fixed|verified|invalid), row kind
     *  (queue|muted) or suggestion state (dismissed) */
    status: string
    /** 'row': icon + tinted word. 'pill': the tinted state pill */
    variant?: 'row' | 'pill'
    /** hide the visible word (rows whose context carries it); the
     *  accessible name and title keep the plain word either way */
    showLabel?: boolean
  }>(),
  { variant: 'row', showLabel: true },
)

/** the hover words (§2a.3: the master may reword; no em-dash, the
 *  copy law) — keyed alongside DEFECT_STATE_GLYPH's states */
const TITLES: Record<string, string> = {
  new: 'New: found, not yet triaged',
  known: 'Open: acknowledged, still failing',
  fixed: 'Fixed, verifying: closes after the verification policy is met',
  verified: 'Closed: fixed. A new failure reopens it',
  invalid: 'Closed: not a defect. It no longer matches failures',
  queue: 'Suggested: waiting for a triage decision',
  dismissed: 'Dismissed: not filed. The fingerprint stays quiet until it changes',
  muted: 'Muted: failures stay recorded but stop failing verdicts',
}

interface GlyphSpec {
  icon: string
  /** the CSS tone class (colors bound in the style block, per token) */
  tone: string
  title: string
}

const spec = computed<GlyphSpec | null>(() => {
  const g = defectGlyph(props.status)
  if (!g) return null
  return { icon: g.icon, tone: g.tone, title: TITLES[props.status] ?? stateLabel(props.status) }
})
const label = computed(() => stateLabel(props.status))
</script>

<template>
  <span
    v-if="spec && variant === 'pill'"
    class="statepill"
    :class="`tone-${spec.tone}`"
    :data-state="status"
    :title="spec.title"
    data-testid="state-pill"
  >
    <span
      class="pill-disc"
      aria-hidden="true"
    ><TorIcon
      :name="spec.icon"
      :size="11"
    /></span>
    <span
      v-if="showLabel"
      class="pill-word"
    >{{ label }}</span>
  </span>
  <span
    v-else-if="spec"
    class="glyph"
    :class="spec.tone"
    :data-glyph="status"
    :title="spec.title"
  >
    <TorIcon
      :name="spec.icon"
      :size="12"
    />
    <span
      v-if="showLabel"
      class="glabel"
    >{{ label }}</span>
    <span
      v-else
      class="vh"
    >{{ label }}</span>
  </span>
  <span
    v-else
    class="glyph"
    :data-glyph="status"
  ><span class="glabel">{{ label }}</span></span>
</template>

<style scoped>
.glyph {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  font-size: var(--tor-text-min);
  line-height: 1;
  white-space: nowrap;
  color: var(--color-text-secondary);
}
.glabel {
  /* the word always rides beside the icon: never color alone */
  font-weight: 500;
}
.glyph.failed {
  color: var(--color-status-failed-text);
}
.glyph.unstable {
  color: var(--tor-status-unstable-text, #b45309);
}
.glyph.passed {
  color: var(--color-status-passed-text);
}
.glyph.skipped {
  color: var(--color-status-skipped-text);
}
.glyph.unknown {
  color: var(--color-status-unknown-text);
}
.glyph.muted {
  color: var(--color-text-muted);
}
/* the screen-reader twin of a hidden row word (X8: hover-only and
 * icon-only affordances stay in the accessibility tree) */
.vh {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}

/* ── the state pill: the report's StatusLabel grammar (§3.2) ──────────
 * a filled label in the state's tone: pill radius, an icon disc on the
 * primary surface, the word at 600. The tone crossfades 200ms on a
 * state change (T1 optimistic moves repaint it live), instant under
 * reduced motion.
 *
 * C2 (the sweep): the shared `.info-data > *` chrome rule (min-width:0,
 * padding:0) matches the pill at equal specificity and ships LATER in
 * the bundle, so the plain .statepill selector loses and the pill was
 * shaved to "Ope" — the span-qualified selector outranks it at every
 * cascade position, and the explicit flex-shrink/min-width guards hold
 * the pill at its content width (scrollWidth <= clientWidth, asserted
 * by defectsHeaderFx) */
span.statepill {
  --sp-bg: var(--color-status-unknown-bg);
  --sp-fg: var(--color-status-unknown-on-bg);
  --sp-icon: var(--color-status-unknown-text);
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: none;
  flex-shrink: 0;
  min-width: max-content;
  padding: 2px 10px 2px 3px;
  border-radius: var(--tor-radius-pill);
  background: var(--sp-bg);
  color: var(--sp-fg);
  white-space: nowrap;
  transition:
    background-color 200ms cubic-bezier(0.25, 1, 0.5, 1),
    color 200ms cubic-bezier(0.25, 1, 0.5, 1);
}
.pill-disc {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--color-bg-primary);
  color: var(--sp-icon);
}
.pill-word {
  font-size: var(--tor-text-xs);
  font-weight: 600;
  line-height: 1.2;
}
/* fix-status-contrast M1 + fix-defect-icon-system §2a.2: EVERY pill
 * is the TINTED pair (-bg-subtle + -text) like every other status
 * chip — the unstable pair exists (brand.css's own --tor-status-*
 * family; the old "no filled -bg role" comment was stale), muted is
 * the neutral control pair the registry's Muted chip badge wears. The
 * pill ANATOMY stays (the disc + word grammar, owner ruling §3.2),
 * only the color pairs moved; the tone crossfade (200ms) is
 * unchanged. */
.statepill.tone-failed {
  --sp-bg: var(--color-status-failed-bg-subtle);
  --sp-fg: var(--color-status-failed-text);
  --sp-icon: var(--color-status-failed-text);
}
.statepill.tone-passed {
  --sp-bg: var(--color-status-passed-bg-subtle);
  --sp-fg: var(--color-status-passed-text);
  --sp-icon: var(--color-status-passed-text);
}
.statepill.tone-skipped {
  --sp-bg: var(--color-status-skipped-bg-subtle);
  --sp-fg: var(--color-status-skipped-text);
  --sp-icon: var(--color-status-skipped-text);
}
.statepill.tone-unknown {
  --sp-bg: var(--color-status-unknown-bg-subtle);
  --sp-fg: var(--color-status-unknown-text);
  --sp-icon: var(--color-status-unknown-text);
}
/* fixed/unstable: the amber family's own tinted pair (the --tor-status
 * family, brand.css) — the solid inverted fill is gone (§2a.2) */
.statepill.tone-unstable {
  --sp-bg: var(--tor-status-unstable-bg-subtle);
  --sp-fg: var(--tor-status-unstable-text);
  --sp-icon: var(--tor-status-unstable-text);
}
/* muted is a suppression, never a status hue: the registry's Muted
 * chip badge's own neutral pair (control surface + secondary text) */
.statepill.tone-muted {
  --sp-bg: var(--color-control-bg);
  --sp-fg: var(--color-text-secondary);
  --sp-icon: var(--color-text-secondary);
}
@media (prefers-reduced-motion: reduce) {
  .statepill {
    transition: none;
  }
}
</style>
