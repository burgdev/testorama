<script setup lang="ts">
/**
 * ConsequenceStrip (openspec add-defect-view-refactoring §1.2, slice
 * S1): the ONE shared T2 inline-confirm strip, extracted from
 * PatternEditor's existing confirm strips and adopted by MergeDefects —
 * the exact copy stays with the callers; this component carries the
 * frame and the interaction law:
 *
 *   - it sits in place under the control that opened it, never an
 *     overlay (no modal);
 *   - a --tor-diff-* amber body in a FULL 1px border frame (a data
 *     mark, never a side stripe);
 *   - a consequence list, one primary verb button, and Cancel;
 *   - focus moves to the verb button when it opens; Enter confirms
 *     (the focused button's native activation), Esc cancels;
 *   - it opens with a 200ms opacity + translateY(4px) transition;
 *     reduced motion opens it instantly.
 *
 * Callers pass the consequence as `copy` (a sentence) or as the
 * `consequence` slot (rich lists), optional extra controls in the
 * `fields` slot (inside the frame), and keep their own testids so the
 * specs keep passing unchanged.
 */
import { onMounted, ref } from 'vue'

const props = withDefaults(
  defineProps<{
    /** aria-label naming the confirmation (role=group) */
    label: string
    testid?: string
    /** the consequence sentence (single-string strips) */
    copy?: string
    /** the verb button's label, e.g. 'Save override' */
    verb: string
    verbTestid?: string
    cancelLabel?: string
    /** the filled teal treatment for the strip's primary verb */
    primary?: boolean
    /** 'attention' (default): the amber diff body — consequence
     *  before an act that moves or destroys something. 'plain': the
     *  neutral confirm body — a save nothing is at risk in (round 3:
     *  the amber tone only when something is at risk; every existing
     *  caller keeps the default). */
    tone?: 'attention' | 'plain'
    /** the action is in flight: both buttons disabled */
    busy?: boolean
    /** the verb cannot run yet (e.g. no target picked) */
    verbDisabled?: boolean
  }>(),
  { cancelLabel: 'Cancel', testid: undefined, copy: undefined, verbTestid: undefined, tone: 'attention' },
)

const emit = defineEmits<{ confirm: []; cancel: [] }>()

const verbBtn = ref<HTMLButtonElement | null>(null)
const rootEl = ref<HTMLElement | null>(null)

onMounted(() => {
  // the law: focus lands on the verb button when the strip opens; when
  // the verb is disabled (no target picked, nothing to save yet) focus
  // the strip container instead - focus() on a disabled button is a
  // no-op and the strip would open unreachable (review fix)
  if (props.verbDisabled) rootEl.value?.focus()
  else verbBtn.value?.focus()
})

function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  // the strip owns this Esc: without the stop, the event bubbles to
  // the window handlers (the shell would close the whole detail
  // under the strip it was cancelling)
  e.stopPropagation()
  emit('cancel')
}
</script>

<template>
  <div
    ref="rootEl"
    class="cstrip"
    :class="{ plain: tone === 'plain' }"
    role="group"
    :aria-label="label"
    :data-testid="testid"
    tabindex="-1"
    @keydown="onKeydown"
  >
    <slot name="consequence">
      <p
        class="cstrip-copy"
        role="alert"
      >
        {{ copy }}
      </p>
    </slot>
    <slot name="fields" />
    <div class="cstrip-actions">
      <button
        ref="verbBtn"
        class="btn"
        :class="{ primary: primary }"
        type="button"
        :data-testid="verbTestid"
        :disabled="busy || verbDisabled"
        @click="emit('confirm')"
      >
        {{ verb }}
      </button>
      <button
        class="btn ghost"
        type="button"
        data-strip-cancel
        :disabled="busy"
        @click="emit('cancel')"
      >
        {{ cancelLabel }}
      </button>
    </div>
  </div>
</template>

<style scoped>
/* the frame: the amber diff body in a FULL 1px border (never a side
 * stripe) — consequence stated before the irreversible act. THE GROUND IS
 * OPAQUE (openspec fix-settings-small-defects, R7): the amber's own ink at
 * 10% mixed into --color-bg-primary, in place of the translucent wash
 * (--tor-diff-bg-subtle): a wash let the surface under it through, and the
 * sentence read 4.38:1 on the page's ground in light. The amber stays the
 * sign and the ink; a host that writes its own sentence in the amber ink
 * (DismissSuggestionAsk, MuteDefectCases, DefectView, RegistryLane) heals
 * with the ground, unedited. A solid colour, never a gradient, so axe can
 * read it */
.cstrip {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: color-mix(in oklab, var(--tor-diff-text) 10%, var(--color-bg-primary));
  animation: tor-rise-in var(--tor-motion-base) var(--tor-ease-out);
}
@media (prefers-reduced-motion: reduce) {
  .cstrip {
    animation: none;
  }
}
/* the plain tone: the same frame grammar, neutral ink — a confirm
 * that states a consequence without risk never cries amber */
.cstrip.plain {
  border-color: var(--color-border-default);
  background: var(--color-bg-canvas);
}
.cstrip.plain .cstrip-copy {
  color: var(--color-text-secondary);
}
.cstrip-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.cstrip-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
/* THE FLOOR (the master's ruling of the fix round: the 44px touch floor is
 * a law for every registry control): on a coarse pointer the strip's
 * verbs are 44 high, their own box the target */
@media (pointer: coarse) {
  .btn {
    min-height: 44px;
  }
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.btn.ghost {
  background: none;
}
</style>
