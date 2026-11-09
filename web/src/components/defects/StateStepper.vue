<script setup lang="ts">
/**
 * StateStepper (openspec add-defect-view-refactoring §1.1 + §2.3,
 * slice S2 → redesign A4): the five lifecycle chips grouped into the
 * three plain-language bands (Open · Closed, watching · Closed), as a
 * READ-ONLY progress indicator. The redesign moved every transition
 * into the action bar (DefectHeader: one primary verb plus the
 * "Change state" menu) — the stepper shows where the defect IS, never
 * an affordance, so it renders no buttons and every chip is always
 * present (a progress strip with holes would read as missing data,
 * not as an unreachable state; the 409 law now lives in the action
 * bar, which renders only transitionAllowed moves).
 *
 * The regressed glyph (line-alerts-regressed's slot in our icon
 * registry) marks a known defect the SYSTEM reopened by recurrence:
 * known again, fixed once, and never human-reopen-pinned (a human
 * reopen pins verifyExempt; the system's does not).
 */
import { computed } from 'vue'
import { BANDS, type WireState } from '@/components/defects/workflow'

defineProps<{
  state: string
  /** the §1.3 #7 regressed mark (system reopen by recurrence) */
  regressed?: boolean
  /** the suggestion variant (detail v2 §4): a leading Queue step lit,
   *  the five defect states dimmed — confirming creates the defect as
   *  Known. An empty state string renders no current defect chip. */
  queue?: boolean
}>()

/** every chip in stepper order — all five, always: this is a gauge */
const chips = computed<readonly WireState[]>(() => [
  'new',
  'known',
  'fixed',
  'verified',
  'invalid',
])

const bandStates = (band: { states: readonly WireState[] }) =>
  band.states.filter((s) => chips.value.includes(s))

/** where the defect has been: states before the current one read as
 *  passed, later ones as pending — the fill is the cursor, the tint
 *  is travel history (purely visual, never status hue) */
const STATE_ORDER: readonly WireState[] = ['new', 'known', 'fixed', 'verified', 'invalid']
</script>

<template>
  <div
    class="stepper"
    role="group"
    aria-label="Defect state"
    data-testid="state-stepper"
  >
    <div
      v-for="band in BANDS"
      :key="band.label"
      class="band"
    >
      <template v-if="bandStates(band).length">
        <span class="band-label">{{ band.label }}</span>
        <div class="band-chips">
          <span
            v-if="queue && band.label === 'Open'"
            class="chip queue-lead"
            data-testid="stepper-queue"
          >queue</span>
          <span
            v-for="s in bandStates(band)"
            :key="s"
            class="chip"
            :class="{
              current: s === state,
              passed: STATE_ORDER.indexOf(s as WireState) < STATE_ORDER.indexOf(state as WireState),
            }"
            :data-testid="`stepper-${s}`"
            :data-state="s"
          >{{ s }}
            <span
              v-if="s === state && regressed"
              class="regressed"
              title="Reopened by a new failure"
              role="img"
              aria-label="Reopened by a new failure"
            >
              <svg
                :width="11"
                :height="11"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.75"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path d="M9 14 4 9l5-5" />
                <path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11" />
              </svg>
            </span>
          </span>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.stepper {
  display: flex;
  align-items: flex-end;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.band {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.band-label {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  white-space: nowrap;
}
.band-chips {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  border: 1px solid var(--color-border-subtle);
  color: var(--color-text-muted);
  white-space: nowrap;
}
/* states before the current one: quiet "been through" tint */
.chip.passed {
  border-color: var(--color-border-default);
  color: var(--color-text-secondary);
}
/* the current state: filled (accent means "you are here", never status).
 * The fill crossfades 200ms — the kind-change moment (a suggestion
 * confirmed into a defect) reads as the Known chip filling in */
.chip.current {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
  transition:
    background-color 200ms cubic-bezier(0.25, 1, 0.5, 1),
    color 200ms cubic-bezier(0.25, 1, 0.5, 1),
    border-color 200ms cubic-bezier(0.25, 1, 0.5, 1);
}
/* the suggestion lead step: violet (the Queue status hue), icon-less —
 * the word IS the label, never color alone */
.chip.queue-lead {
  background: var(--color-status-unknown-bg, var(--tor-chip-bg));
  border-color: transparent;
  color: var(--color-status-unknown-text, var(--color-text-secondary));
  font-weight: 600;
}
@media (prefers-reduced-motion: reduce) {
  .chip.current {
    transition: none;
  }
}
.regressed {
  display: inline-flex;
  align-items: center;
  color: var(--tor-diff-text);
}
.chip.current .regressed {
  color: var(--color-intent-primary-on-bg);
}
</style>
