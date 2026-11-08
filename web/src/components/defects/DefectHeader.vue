<script setup lang="ts">
/**
 * DefectHeader (openspec add-defect-view-refactoring §2.4, slice S2):
 * the title, the StateStepper, the facts line, and the action bar —
 * one filled primary next-state button (the canonical forward move),
 * the ghost Mute cases…, and the overflow (Merge…, Invalidate, Copy
 * link; Compare occurrences joins at S4, when its surface exists —
 * never a dead button).
 *
 * The Mark fixed button carries the §1.3 #5 pre-hint on hover/focus:
 * what lifting the mutes means plus the verification policy summary.
 */
import { computed, ref } from 'vue'
import { relTime } from '@/lib/format'
import type { SignatureDefect } from '@/components/defects/signature'
import StateStepper from '@/components/defects/StateStepper.vue'
import { isRegression, keyForIntent, primaryIntent, verbFor } from '@/components/defects/workflow'

const props = defineProps<{
  defect: SignatureDefect
  /** the defect-driven mutes that a closing move lifts (detail.mutes) */
  muteCount: number
  /** the verification policy summary for the fix pre-hint, or null */
  policySummary: string | null
}>()

const emit = defineEmits<{
  intent: [to: string]
  mute: []
  merge: []
  'copy-link': []
}>()

const primaryTo = computed(() => primaryIntent(props.defect.state))
const primaryVerb = computed(() =>
  props.defect.state ? verbFor(props.defect.state, primaryTo.value) : '',
)
const primaryKey = computed(() => keyForIntent(primaryTo.value, props.defect.state))
/** the pre-hint shows only for the move that lifts mutes (§1.3 #5) */
const showFixHint = computed(() => primaryTo.value === 'fixed')
const hintShown = ref(false)
const fixHint = computed(() => {
  const policy = props.policySummary ?? 'project policy'
  return `Mutes this defect drove are lifted. Verification: ${policy}.`
})
const regressed = computed(() =>
  isRegression(props.defect.state, props.defect.fixedAt, props.defect.verifyExempt),
)

/** the overflow disclosure: any pick inside closes it */
const moreEl = ref<HTMLDetailsElement | null>(null)
function onMorePick() {
  if (moreEl.value) moreEl.value.open = false
}

const facts = computed(() => {
  const d = props.defect
  const bits = [
    d.category,
    `${d.occurrences} occurrences`,
    `${d.caseCount ?? 0} cases`,
    `first seen ${relTime(d.createdAt)}`,
  ]
  if (d.lastOccurrenceAt) bits.push(`last seen ${relTime(d.lastOccurrenceAt)}`)
  return bits.join(' · ')
})
</script>

<template>
  <div class="detail-head">
    <div class="detail-head-main">
      <p class="dtitle-main">
        {{ defect.title }}
      </p>
      <StateStepper
        :state="defect.state"
        :regressed="regressed"
        @intent="(to) => emit('intent', to)"
      />
      <p class="dsub">
        {{ facts }}
      </p>
    </div>
    <div class="dactions">
      <span
        v-if="primaryTo"
        class="fixwrap"
      >
        <button
          class="btn primary"
          type="button"
          :data-testid="`action-${primaryTo}`"
          :aria-keyshortcuts="primaryKey || undefined"
          :aria-describedby="showFixHint ? 'fix-hint' : undefined"
          @click="emit('intent', primaryTo)"
          @mouseenter="hintShown = true"
          @mouseleave="hintShown = false"
          @focus="hintShown = true"
          @blur="hintShown = false"
        >
          {{ primaryVerb }}
        </button>
        <!-- the §1.3 #5 pre-hint, under the button on hover or focus -->
        <p
          v-if="showFixHint"
          v-show="hintShown"
          class="fix-hint"
          data-testid="fix-hint"
        >
          {{ fixHint }}
        </p>
      </span>
      <button
        class="btn ghost"
        type="button"
        data-testid="action-mute-cases"
        @click="emit('mute')"
      >
        Mute cases…
      </button>
      <details
        ref="moreEl"
        class="dmore"
      >
        <summary
          class="btn ghost more-btn"
          aria-label="More defect actions"
        >
          ⋯
        </summary>
        <div
          class="dmore-menu"
          @click="onMorePick"
        >
          <button
            class="btn ghost"
            type="button"
            aria-keyshortcuts="m"
            @click="emit('merge')"
          >
            Merge…
          </button>
          <button
            class="btn ghost"
            type="button"
            aria-keyshortcuts="i"
            data-testid="action-invalidate"
            @click="emit('intent', 'invalid')"
          >
            Invalidate
          </button>
          <button
            class="btn ghost"
            type="button"
            data-testid="action-copy-link"
            @click="emit('copy-link')"
          >
            Copy link
          </button>
        </div>
      </details>
    </div>
  </div>
</template>

<style scoped>
.detail-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  justify-content: space-between;
  flex-wrap: wrap;
}
.detail-head-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.dtitle-main {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.dsub {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.dactions {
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
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
/* the fix move's wrapper: the pre-hint sits under the button, revealed
 * on hover/focus (opacity only, never layout) */
.fixwrap {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  position: relative;
}
/* the overflow: a native disclosure, no modal */
.dmore {
  position: relative;
}
.more-btn {
  list-style: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  padding: 0;
}
.more-btn::-webkit-details-marker {
  display: none;
}
.dmore-menu {
  position: absolute;
  right: 0;
  top: calc(100% + 4px);
  z-index: 20;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 160px;
  padding: 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, var(--tor-radius-control));
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dmore-menu .btn {
  justify-content: flex-start;
  border: 0;
  width: 100%;
}
/* the fix pre-hint: quiet, adjacent, honest — absolutely positioned so
 * its reveal never shifts the header layout */
.fix-hint {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 15;
  margin: 0;
  padding: 4px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-sm);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 46ch;
  white-space: normal;
}
</style>
