<script setup lang="ts">
/**
 * DefectStatusGlyph (OWNER RULING 2 / U1 → V3 §3.2): the ONE component
 * that owns the state's visible mark, in two grammars:
 *
 *   variant="row"  (default) icon + tinted word — the registry row's
 *                  mark (icon + color + label, NEVER color alone; the
 *                  run view's TreeItemIcon grammar)
 *   variant="pill" the detail header's state pill — the report's
 *                  StatusLabel grammar: a filled label in the state's
 *                  tone with an icon disc and the word (§3.3's info
 *                  line leads with it; the tone crossfades 200ms on a
 *                  state change, instant under reduced motion)
 *
 * One vocabulary: every word comes from workflow.ts stateLabel() (X1),
 * so the rows, the pill, the groups and the aria names can never drift.
 * The wire words (new/known/fixed/…) never render; the wire state rides
 * the data-glyph/data-state attributes only.
 *
 * Status hues stay Allure-true (DESIGN.md: statuses are the shared
 * language; brand teal never means a status). fixed keeps the unstable
 * amber set (no filled -bg role exists for it, so the pill fills with
 * the tone's text token over a primary-surface word, the one derived
 * fill in the set).
 */
import { computed } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import { stateLabel } from '@/components/defects/workflow'

const props = withDefaults(
  defineProps<{
    /** defect state (new|known|fixed|verified|invalid) or row kind (queue|muted) */
    status: string
    /** 'row': icon + tinted word. 'pill': the filled state pill */
    variant?: 'row' | 'pill'
    /** hide the visible word (rows whose context carries it); the
     *  accessible name and title keep the plain word either way */
    showLabel?: boolean
  }>(),
  { variant: 'row', showLabel: true },
)

interface GlyphSpec {
  icon: string
  /** the CSS tone class (colors bound in the style block, per token) */
  tone: string
  title: string
}

const SPECS: Record<string, GlyphSpec> = {
  new: {
    icon: 'alert',
    tone: 'failed',
    title: 'New: found, not yet triaged',
  },
  known: {
    icon: 'dot',
    tone: 'broken',
    title: 'Open: acknowledged, still failing',
  },
  fixed: {
    icon: 'check',
    tone: 'unstable',
    title: 'Fixed, verifying: closes after the verification policy is met',
  },
  verified: {
    icon: 'shield',
    tone: 'passed',
    title: 'Closed: fixed. A new failure reopens it',
  },
  invalid: {
    icon: 'x',
    tone: 'skipped',
    title: 'Closed: not a defect. It no longer matches failures',
  },
  queue: {
    icon: 'clock',
    tone: 'unknown',
    title: 'Suggested: waiting for a triage decision',
  },
  muted: {
    icon: 'bell-off',
    tone: 'muted',
    title: 'Muted: failures stay recorded but stop failing verdicts',
  },
}

const spec = computed<GlyphSpec | null>(() => SPECS[props.status] ?? null)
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
      :size="11"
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
.glyph.broken {
  color: var(--color-status-broken-text);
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
/* fix-status-contrast M1: the five status tones read the TINTED pair
 * (-bg-subtle + -text) like every other status chip this lane touches
 * — the solid fills measured 4.49 (broken/Open), 3.74 (failed/New)
 * and 2.96 (unknown/Suggested) light, 2.58 dark; the pill ANATOMY
 * stays (the filled-disc + word grammar, owner ruling §3.2), only
 * the color pair moves. The tone crossfade (200ms) is unchanged. */
.statepill.tone-failed {
  --sp-bg: var(--color-status-failed-bg-subtle);
  --sp-fg: var(--color-status-failed-text);
  --sp-icon: var(--color-status-failed-text);
}
.statepill.tone-broken {
  --sp-bg: var(--color-status-broken-bg-subtle);
  --sp-fg: var(--color-status-broken-text);
  --sp-icon: var(--color-status-broken-text);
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
/* fixed/unstable carries no filled -bg role in the shared palette: the
 * pill fills with the tone's text token (amber) and sets the word on
 * the primary surface, lightness-correct in both themes */
.statepill.tone-unstable {
  --sp-bg: var(--tor-status-unstable-text, #b45309);
  --sp-fg: var(--color-bg-primary);
  --sp-icon: var(--tor-status-unstable-text, #b45309);
}
/* muted is a suppression, never a status hue: the neutral fill */
.statepill.tone-muted {
  --sp-bg: var(--color-text-secondary);
  --sp-fg: var(--color-bg-overlay);
  --sp-icon: var(--color-text-secondary);
}
@media (prefers-reduced-motion: reduce) {
  .statepill {
    transition: none;
  }
}
</style>
