<script setup lang="ts">
/**
 * CustomRuleControls (openspec add-custom-patterns, the UI tasks): the
 * shared 2×2 block — mode (replace|supplement), the auto-merge toggle,
 * priority — plus the live routing sentence (ruleSentence, the owner's
 * ask in words) and the match observability line (matchCount /
 * lastMatchedAt, fix 11). One component, two homes: the Signature
 * tab's pattern editor (the ref locked to the defect) and the registry
 * section's editor (a standalone create or a ref'd edit).
 *
 * THE UI-SIDE 2×2 PREVENTION (the dispatch): auto_merge=on requires
 * the ref — a standalone pattern cannot send it (the server 400s), and
 * mode replace|supplement only applies WITH a ref. A standalone always
 * routes its matches to the defect the pattern creates; the sentence
 * states it. THE UNSET LAW (the UX review's U3): the inapplicable
 * controls render UNSET and say "not applicable" — never
 * checked-but-disabled (a checked disabled box reads as a hidden
 * setting, not an empty one).
 */
import { computed } from 'vue'
import { relTime } from '@/lib/format'
import { ruleSentence, type CustomPatternMode } from '@/components/defects/customPatterns'

const props = withDefaults(
  defineProps<{
    mode: CustomPatternMode
    autoMerge: boolean
    priority: number
    /** no signature ref: mode and auto merge do not apply */
    standalone?: boolean
    /** the routing target's reader-facing name ("DFC-2S4RW67",
     *  "this defect") — the sentence's subject */
    target?: string
    /** the row's match observability (null = nothing to show yet) */
    matchCount?: number | null
    lastMatchedAt?: number | null
    disabled?: boolean
  }>(),
  { standalone: false, target: 'this defect', matchCount: null, lastMatchedAt: null, disabled: false },
)

const emit = defineEmits<{
  'update:mode': [m: CustomPatternMode]
  'update:autoMerge': [v: boolean]
  'update:priority': [n: number]
}>()

const sentence = computed(() => ruleSentence(props.standalone, props.mode, props.autoMerge, props.target))

const modes: { key: CustomPatternMode; label: string; title: string }[] = [
  {
    // round 3's P1-8: product words — never "computed fingerprint",
    // never "no resurrection" (engine vocabulary)
    key: 'replace',
    label: 'Replace',
    title: 'Replace: matches route to this pattern\u2019s target; the generated signature it replaces stays unclaimed, so failures of that shape open fresh suggestions.',
  },
  {
    key: 'supplement',
    label: 'Supplement',
    title: 'Supplement: the automatic match stays on the defect it matched AND this pattern routes its matches to the target as evidence.',
  },
]
</script>

<template>
  <div
    class="crc"
    data-testid="custom-rule-controls"
  >
    <div class="crc-row">
      <span class="crc-label">Mode<template v-if="standalone">&nbsp;<span class="crc-na">(not applicable)</span></template></span>
      <span
        class="crc-seg"
        role="group"
        :aria-label="standalone ? 'Pattern mode (not applicable without a signature reference)' : 'Pattern mode'"
        :aria-disabled="standalone || disabled"
      >
        <button
          v-for="m in modes"
          :key="m.key"
          type="button"
          class="crc-segbtn tor-ring-inset tor-hit"
          :class="{ on: !standalone && mode === m.key, na: standalone }"
          :aria-pressed="!standalone && mode === m.key"
          :disabled="standalone || disabled"
          :title="standalone ? 'Mode needs a signature reference: a standalone pattern is the signature itself.' : m.title"
          :data-testid="`custom-rule-mode-${m.key}`"
          @click="emit('update:mode', m.key)"
        >{{ m.label }}</button>
      </span>
      <label
        class="crc-am tor-nums tor-hit"
        :class="{ off: standalone }"
        :title="standalone
          ? 'Auto merge needs a signature reference: a standalone pattern routes its matches straight to the defect it creates.'
          : 'On: new failures that match go straight to the target. Off: they open a suggestion on the target for you to confirm.'"
      >
        <!-- the wrapping label's own text names the box (round 3's
             P1-9: no aria-label riding beside it — the name never
             doubles) -->
        <input
          type="checkbox"
          :checked="!standalone && autoMerge"
          :disabled="standalone || disabled"
          data-testid="custom-rule-automerge"
          @change="emit('update:autoMerge', ($event.target as HTMLInputElement).checked)"
        >
        Auto merge<template v-if="standalone">&nbsp;<span class="crc-na">(not applicable)</span></template>
      </label>
      <label
        class="crc-pri tor-nums"
        title="Among patterns that match one failure, the higher priority wins (ties break on age: older first)."
      >
        <!-- round 3's P1-9: the label is VISIBLE — a bare number beside
             the auto-merge box read as its threshold; "Priority" names
             the field for sighted readers too (the label element stays
             the one accessible name) -->
        <span class="crc-pri-label">Priority</span>
        <input
          type="number"
          step="1"
          :value="priority"
          :disabled="disabled"
          data-testid="custom-rule-priority"
          @change="emit('update:priority', Number(($event.target as HTMLInputElement).value) || 0)"
        >
      </label>
    </div>
    <p
      class="crc-sentence"
      data-testid="custom-rule-sentence"
    >
      {{ sentence }}
    </p>
    <p
      v-if="matchCount !== null"
      class="crc-obs tor-nums"
      data-testid="custom-rule-observability"
      :title="lastMatchedAt ? undefined : 'No failure has routed through this pattern yet.'"
    >
      Matched {{ matchCount }} time{{ matchCount === 1 ? '' : 's' }}<template v-if="lastMatchedAt">
        · last {{ relTime(lastMatchedAt) }}
      </template>
    </p>
  </div>
</template>

<style scoped>
.crc {
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.crc-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.crc-label {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.crc-seg {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.crc-segbtn {
  display: inline-flex;
  align-items: center;
  height: 26px;
  padding: 0 12px;
  border: 0;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  white-space: nowrap;
}
.crc-segbtn + .crc-segbtn {
  border-left: 1px solid var(--color-border-default);
}
.crc-segbtn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* the standalone's UNSET state: neither option pressed, both quiet */
.crc-segbtn.na:disabled {
  color: var(--color-text-muted);
  font-style: italic;
}
.crc-na {
  color: var(--color-text-muted);
  font-style: italic;
}
.crc-segbtn:disabled {
  opacity: 0.5;
  cursor: default;
}
.crc-am {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.crc-am.off {
  opacity: 0.6;
  cursor: default;
}
.crc-am input {
  accent-color: var(--color-intent-primary-bg);
}
.crc-pri {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.crc-pri-label {
  white-space: nowrap;
}
.crc-pri input {
  width: 64px;
  height: 26px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.crc-sentence {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.crc-obs {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  .crc-seg {
    overflow: visible;
  }
  .crc-segbtn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .crc-segbtn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}
</style>
