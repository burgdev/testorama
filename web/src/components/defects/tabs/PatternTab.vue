<script setup lang="ts">
/**
 * PatternTab (openspec add-defect-view-refactoring, redesign A3/A8):
 * the pattern surface inside the tab set. The editor itself is
 * UNCHANGED — the D3 lane owns the always-on editor, the in-house
 * highlighter and the server preview; this tab is its slot, carrying
 * the S2-era trio verbatim: the computed/override source chip, the
 * SignaturePopover, the PatternEditor (split preview inside) and
 * MergeDefects.
 */
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import { ref } from 'vue'
import type {
  SignatureDefect,
  SignaturePattern,
  SignatureSuggestion,
} from '@/components/defects/signature'
import type { DefectOccurrence } from '@/api/types'

defineProps<{
  project: string
  defect: SignatureDefect
  occurrences: DefectOccurrence[]
  /** the merge target picker's feed (the registry rows) */
  mergeCandidates: SignatureDefect[]
  openSuggestions: SignatureSuggestion[]
  /** the pre-merged pattern a "Broaden pattern" toast handed over */
  prefill?: SignaturePattern | null
  /** the `e` key's counter: each bump opens the editor */
  openHint: number
  /** opens MergeDefects (the `m` key / the overflow's Merge…) */
  mergeHint: number
}>()

const emit = defineEmits<{
  changed: []
  'prefill-consumed': []
  'review-queue': []
}>()

/** the server-check merge nudge (A8 #4) opens the merge picker below:
 *  a local counter added to the shell's mergeHint (both are monotonic
 *  bump counters; the sum bumps when either does) */
const nudgeMerge = ref(0)
</script>

<template>
  <div
    class="pat"
    data-testid="pattern-tab"
  >
    <!-- the S2-era section wrapper id survives the tab move (D3's
         editor lane + the pattern specs scope on it) -->
    <div
      class="pat-inner"
      data-testid="defect-pattern"
    >
      <h3 class="pat-h">
        <span
          class="pat-chip"
          :class="{ ovr: defect.matchSource === 'override' }"
          data-testid="pattern-source-chip"
          :title="defect.matchSource === 'override'
            ? 'Human pattern override: overrides match first, computed fingerprints after; the abandoned fingerprint is unclaimed'
            : 'Computed fingerprint matching: message + trace normalized-identical'"
        >{{ defect.matchSource === 'override' ? 'override' : 'computed' }}</span>
        <SignaturePopover
          variant="defect"
          :signature="defect.signature"
          :generated="defect.generatedPattern ?? { message: '', trace: '' }"
          :match-source="defect.matchSource"
          :pattern-override="defect.patternOverride"
          :occurrences="occurrences"
          :sample-message="defect.message"
        />
      </h3>
      <PatternEditor
        :project="project"
        :defect="defect"
        :occurrences="occurrences"
        :open-suggestions="openSuggestions"
        :prefill="prefill"
        :open-hint="openHint"
        @changed="emit('changed')"
        @prefill-consumed="emit('prefill-consumed')"
        @review-queue="emit('review-queue')"
        @open-merge="nudgeMerge++"
      />
      <MergeDefects
        :project="project"
        :defect="defect"
        :candidates="mergeCandidates"
        :open-hint="mergeHint + nudgeMerge"
        @merged="emit('changed')"
      />
    </div>
  </div>
</template>

<style scoped>
.pat {
  padding-bottom: var(--tor-space-4);
  min-width: 0;
}
.pat-inner {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.pat-h {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.pat-chip {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  text-transform: none;
  letter-spacing: 0;
  white-space: nowrap;
}
.pat-chip.ovr {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
</style>
