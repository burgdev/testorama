<script setup lang="ts">
/**
 * StateStepper (openspec add-defect-view-refactoring §1.1 + §2.3,
 * slice S2): the five lifecycle chips grouped into the three
 * plain-language bands (Open · Closed, watching · Closed). The current
 * chip is filled; ALLOWED next states render as buttons carrying the
 * verb; disallowed states are NOT RENDERED, so the state machine's 409
 * is impossible to trigger from the UI (the design forbids greying
 * them out: a grey control still invites a click).
 *
 * The regressed glyph (line-alerts-regressed's slot in our icon
 * registry) marks a known defect the SYSTEM reopened by recurrence:
 * known again, fixed once, and never human-reopen-pinned (a human
 * reopen pins verifyExempt; the system's does not).
 */
import { computed } from 'vue'
import {
  BANDS,
  keyForIntent,
  transitionAllowed,
  verbFor,
  type WireState,
} from '@/components/defects/workflow'

const props = defineProps<{
  state: string
  /** the §1.3 #7 regressed mark (system reopen by recurrence) */
  regressed?: boolean
}>()

const emit = defineEmits<{ intent: [to: string] }>()

/** every chip the row shows: the current state + its allowed targets,
 *  in stepper order; unreachable states are absent entirely */
const chips = computed(() => {
  const order: WireState[] = ['new', 'known', 'fixed', 'verified', 'invalid']
  return order.filter((s) => s === props.state || transitionAllowed(props.state, s))
})

const bandStates = (band: { states: readonly WireState[] }) =>
  band.states.filter((s) => chips.value.includes(s))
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
          <template
            v-for="s in bandStates(band)"
            :key="s"
          >
            <button
              v-if="s !== state"
              :key="`btn-${s}`"
              class="chip btn-chip"
              type="button"
              :data-testid="`stepper-${s}`"
              :data-state="s"
              :aria-keyshortcuts="keyForIntent(s, state) || undefined"
              :title="verbFor(state, s)"
              @click="emit('intent', s)"
            >
              {{ s }}
              <span class="chip-verb">{{ verbFor(state, s) }}</span>
            </button>
            <span
              v-else
              :key="`cur-${s}`"
              class="chip current"
              :data-testid="`stepper-${s}`"
              :data-state="s"
            >
              {{ s }}
              <span
                v-if="regressed"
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
          </template>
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
  border: 1px solid var(--color-border-default);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
/* the current state: filled (accent means "you are here", never status) */
.chip.current {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
/* allowed next states are buttons: quiet ghosts that invite the move */
.btn-chip {
  font: inherit;
  background: var(--color-control-bg);
  cursor: pointer;
}
.btn-chip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn-chip:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.chip-verb {
  color: var(--color-text-muted);
}
.btn-chip:hover .chip-verb {
  color: var(--color-text-secondary);
}
.regressed {
  display: inline-flex;
  align-items: center;
  color: var(--tor-diff-text);
}
</style>
