<script setup lang="ts">
/**
 * CollapsibleSection (openspec add-report-redesign, task 3.1 + 6.2): the
 * accordion primitive for the report's left-panel summary sections —
 * Testorama's beyond-Allure addition (the awesome report has no
 * collapsible run summary).
 *
 * Interaction correctness (task 6.1): the header is a real <button> with
 * aria-expanded + aria-controls, Enter/Space native, focus-visible ring;
 * the whole header row is the click target.
 *
 * Motion (task 6.2, impeccable): the body animates via
 * grid-template-rows 0fr→1fr + opacity — purposeful (the fold explains
 * containment), 200ms ease-out-quart, and collapses under
 * prefers-reduced-motion (no transition at all).
 *
 * Closed-fold a11y (add-collapse-ui-updates, C2 disclosure-grammar
 * parity): the closed body gets visibility:hidden + inert, so it
 * leaves the tab order AND the accessibility tree while keeping its
 * geometry (no display:none, the page does not jump on open).
 */
import { computed, ref, useId } from 'vue'
import TorIcon from '@/components/TorIcon.vue'

const props = withDefaults(
  defineProps<{
    /** the section label */
    title: string
    /** count badge beside the label (omitted when undefined) */
    count?: number
    /** default open state */
    open?: boolean
  }>(),
  { open: false, count: undefined },
)

const openState = ref(props.open)
// Vue 3.5's useId() returns a STRING (not a ref)
const bodyId = useId()
const buttonId = useId()
/** the fold is ALWAYS the aria-controls target (id + role + label never
 *  unbind): a dangling reference while closed is its own a11y defect.
 *  Closed folds also go INERT: 0fr + opacity alone leaves the body in
 *  the tab order and the a11y tree; inert removes it from both in real
 *  browsers, and the attribute is the jsdom-assertable contract (the
 *  visibility:hidden CSS below is the other half). Same grammar as
 *  CompareSection's own folds (C2). */
const panelProps = computed(() => ({
  id: bodyId,
  role: 'region',
  'aria-labelledby': buttonId,
  inert: !openState.value || undefined,
}))

function toggle() {
  openState.value = !openState.value
}
</script>

<template>
  <section
    class="csec"
    :class="{ open: openState }"
    :data-testid="`summary-section-${title.toLowerCase().replace(/\s+/g, '-')}`"
  >
    <button
      :id="buttonId"
      type="button"
      class="csec-head"
      :aria-expanded="openState"
      :aria-controls="bodyId"
      @click="toggle"
    >
      <span
        class="csec-chev"
        aria-hidden="true"
      ><TorIcon
        name="chevron-right"
        :size="12"
      /></span>
      <span class="csec-title">{{ title }}</span>
      <span
        v-if="count !== undefined"
        class="csec-count tor-nums"
      >{{ count }}</span>
      <span class="csec-spacer" />
      <slot name="head" />
    </button>
    <div
      class="csec-fold"
      :class="{ open: openState }"
      v-bind="panelProps"
    >
      <div class="csec-body">
        <slot />
      </div>
    </div>
  </section>
</template>

<style scoped>
.csec {
  border-bottom: 1px solid var(--color-border-subtle);
}
/* the header: one full-width click target, hover + focus-visible states */
.csec-head {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 34px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-1);
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}
.csec-head:hover {
  background: var(--color-row-bg-hover);
}
.csec-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.csec-chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.csec.open .csec-chev {
  transform: rotate(90deg);
}
.csec-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 18px;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  font-weight: 500;
}
.csec-spacer {
  flex: 1;
}

/* the fold: grid-rows animation (0fr→1fr). Reduced motion: instant.
 *
 * DESIGN EXCEPTION (ux-overhaul P2, the layout-animation ban): a fold
 * cannot be opacity/transform-only — containment IS the geometry, and
 * animating height/max-height reflows every frame the same way while
 * being strictly worse (both need layout; height also needs a measured
 * cap). The fr-interpolated grid track is the least-bad fold primitive
 * we have; the sections are small (left pane), so the per-frame cost is
 * bounded, and reduced-motion collapses it to instant.
 *
 * Closed folds also go visibility:hidden, with the flip DELAYED until
 * the fold finishes closing (visibility transitions discretely, so the
 * outgoing frames stay painted) and immediate on open. Together with
 * the inert binding this takes the closed body out of the tab order
 * AND the accessibility tree; either alone covers only one half. */
.csec-fold {
  visibility: hidden;
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s linear var(--tor-motion-base);
}
.csec-fold.open {
  visibility: visible;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s;
}
.csec-body {
  overflow: hidden;
  min-height: 0;
  padding: 0 var(--tor-space-2);
}
.csec-fold.open .csec-body {
  padding-bottom: var(--tor-space-2);
}
@media (prefers-reduced-motion: reduce) {
  .csec-fold,
  .csec-fold.open,
  .csec-chev {
    transition: none;
  }
}
</style>
