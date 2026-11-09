<script setup lang="ts">
/**
 * PatternTab (openspec add-defect-view-refactoring, redesign A3/A8):
 * the pattern surface inside the tab set. The editor itself is
 * UNCHANGED — the D3 lane owns the always-on editor, the in-house
 * highlighter and the server preview; this tab is its slot, carrying
 * the S2-era trio verbatim: the computed/override source chip, the
 * SignaturePopover, the PatternEditor (split preview inside) and
 * MergeDefects.
 *
 * The D4↔D3 seam (the split handoff's CONSUMER — the D4 review's
 * blocker): this tab takes the compare rail's pin the moment it
 * mounts (and on defect switch — the detail keeps its tab across
 * selection), shows the pinned occurrences as a strip above the
 * editor (short ids + remove), and feeds them to the editor so its
 * preview corpus leads with exactly what would detach. Take-once:
 * the mount that consumed the pin is the only one that shows it.
 */
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import { computed, ref, watch } from 'vue'
import type {
  SignatureDefect,
  SignaturePattern,
  SignatureSuggestion,
} from '@/components/defects/signature'
import type { DefectOccurrence } from '@/api/types'
import { takeSplitHandoff } from '@/components/defects/compare/splitHandoff'

const props = defineProps<{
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

// --- the split handoff (the seam's consume side) -------------------------------

/** the live pinned-for-split set: the compare rail's "Split selected
 *  off…" occurrences, taken ONCE on mount (and on defect switch — the
 *  detail keeps its tab across selection). Drives the strip above the
 *  editor AND the editor's corpus priority; every remove updates both. */
const splitPins = ref<DefectOccurrence[]>([])

/** the one-shot take: ours is returned and consumed, another defect's
 *  pin is dropped by the take itself (the stale-pin rule lives in
 *  splitHandoff — a pin whose addressee lost the route never lingers) */
watch(
  () => props.defect.id,
  (id) => {
    const h = takeSplitHandoff(id)
    splitPins.value = h ? [...h.occurrences] : []
  },
  { immediate: true },
)

function removeSplitPin(rid: string) {
  splitPins.value = splitPins.value.filter((o) => o.resultId !== rid)
}

const splitPhrase = computed(
  () => `${splitPins.value.length} occurrence${splitPins.value.length === 1 ? '' : 's'} pinned for split`,
)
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
      <!-- the compare rail's split handoff, taken on mount: the
           occurrences the triager wants SPLIT OFF, in sight until saved
           or removed — never a silent prefill -->
      <div
        v-if="splitPins.length"
        class="pat-split"
        data-testid="split-pin-strip"
      >
        <div class="pat-split-head">
          <span
            class="pat-split-n tor-nums"
            data-testid="split-pin-count"
          >{{ splitPhrase }}</span>
          <span class="pat-split-sub">from the compare view</span>
        </div>
        <ul class="pat-split-rows">
          <li
            v-for="o in splitPins"
            :key="o.resultId"
            :data-testid="`split-pin-rid-${o.resultId}`"
            :title="o.resultId"
          >
            <span class="pat-split-rid tor-mono">{{ o.resultId.slice(0, 8) }}</span>
            <button
              class="pat-split-x"
              type="button"
              :data-testid="`split-pin-remove-${o.resultId}`"
              :aria-label="`Remove ${o.resultId.slice(0, 8)} from the split set`"
              title="Remove from the split set"
              @click="removeSplitPin(o.resultId)"
            >
              ✕
            </button>
          </li>
        </ul>
        <p class="pat-split-hint">
          Narrow the pattern until these stop matching: they lead the
          preview below, and each goes back to the Queue on save.
        </p>
      </div>
      <PatternEditor
        :project="project"
        :defect="defect"
        :occurrences="occurrences"
        :open-suggestions="openSuggestions"
        :prefill="prefill"
        :split-occurrences="splitPins"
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
/* the pinned-for-split strip (the seam's consume side): accent-framed,
   mono short ids, one remove per row */
.pat-split {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.pat-split-head {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.pat-split-n {
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  font-weight: 600;
}
.pat-split-sub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.pat-split-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.pat-split-rows li {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 4px 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  font-size: var(--tor-text-2xs);
}
.pat-split-rid {
  color: var(--color-text-secondary);
  letter-spacing: 0.02em;
}
.pat-split-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.pat-split-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pat-split-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.pat-split-hint {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
</style>
