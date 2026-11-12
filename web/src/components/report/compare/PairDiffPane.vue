<script setup lang="ts">
/**
 * PairDiffPane (openspec add-report-v3, C4; add-compare-refinements):
 * the compare page's selected-pair CONTENT stack — the pair-level
 * header lives in PairHeader (S2: one compact header shared by both
 * presentations); this pane is the body only.
 *
 * Properties / Steps / Error compose the shared CompareSection (C2's
 * grammar: identical sections collapse to their one-line disclosure,
 * differing ones open changed-first with the "N identical — show"
 * summary). Attachments is AttachmentsSection — the ONE attachments
 * disclosure both compare surfaces mount (add-compare-structure 7:
 * the direct-compare view's divergent static header retired with it).
 * Sections with nothing on either side render not at all (the
 * non-empty-only law).
 *
 * One-sided pairs (Added/Removed): the missing side arrives as an
 * EMPTY synthesized doc, so every section reads honestly one-sided
 * ("base only" / "current only" rows) instead of a broken compare.
 */
import { computed } from 'vue'
import CompareSection from '@/components/report/CompareSection.vue'
import type { ResultDetail } from '@/api/types'
import type { ComparePairW } from './comparePage'
import { pairAttachments, type AttachmentSide } from './attachmentPairing'
import AttachmentsSection from './AttachmentsSection.vue'

const props = withDefaults(
  defineProps<{
    pair: ComparePairW
    baseDoc: ResultDetail | null
    currentDoc: ResultDetail | null
    loading: boolean
    error: string
    /** the two runs' ids: attachment byte URLs are per-side mounts */
    baseRunId: string
    currentRunId: string
    /** M4 (fix-compare-unified): the section set + order — default
     *  Properties/Steps/Error; defect mode passes Error first (the
     *  message is the defect signal: message → trace → steps). */
    sections?: readonly { key: 'properties' | 'steps' | 'error'; title: string }[]
  }>(),
  {
    sections: () => [
      { key: 'properties', title: 'Properties' },
      { key: 'steps', title: 'Steps' },
      { key: 'error', title: 'Error' },
    ],
  },
)

// --- sections ----------------------------------------------------------------------

/** C1 pairing over the two docs' attachments — the SAME law the
 *  AttachmentCompare list renders (name#seq, blob-hash identity) */
const attachmentPairs = computed(() => {
  const b = props.baseDoc
  const c = props.currentDoc
  if (!b || !c) return []
  const sides = (doc: ResultDetail, testrunId: string, resultId: string): AttachmentSide[] =>
    (doc?.attachments ?? []).map((a) => ({ testrunId, resultId, link: a.link }))
  return pairAttachments(sides(b, props.baseRunId, props.pair.base?.rid ?? ''), sides(c, props.currentRunId, props.pair.current?.rid ?? ''))
})

const counterpart = computed(() => {
  if (!props.pair.base) return { side: 'base', note: 'not in the base run' }
  if (!props.pair.current) return { side: 'current', note: 'not in the current run' }
  return null
})
</script>

<template>
  <div
    class="pdp"
    data-testid="pair-diff-pane"
  >
    <div class="pdp-body">
      <p
        v-if="loading"
        class="pdp-note"
        aria-busy="true"
        data-testid="cmp-pair-loading"
      >
        <span class="tor-live-dot" /> loading both sides…
      </p>
      <p
        v-else-if="error"
        class="pdp-note bad"
        role="alert"
        data-testid="cmp-pair-error"
      >
        {{ error }}
      </p>
      <p
        v-else-if="counterpart && !loading"
        class="pdp-note"
        data-testid="cmp-pair-counterpart"
      >
        {{ counterpart.side === 'base' ? 'This case is not in the base run: every section below reads base-only.' : 'This case is not in the current run: every section below reads current-only.' }}
      </p>

      <!-- the body is gated on !loading TOO: a stale doc surviving the
           pair swap must never flash the previous pair's sections
           (the review's fix 3; the view also nulls both docs at swap) -->
      <template v-if="baseDoc && currentDoc && !loading && !error">
        <!-- M4: the mode's lead (matrix mode's Parameters delta rides
             here, ahead of every section) -->
        <slot name="lead" />
        <!-- Properties / Steps / Error ride the C2 CompareSection -->
        <CompareSection
          v-for="s in sections"
          :key="s.key"
          :title="s.title"
          :left="baseDoc"
          :right="currentDoc"
          :diff-type="s.key"
          :side-labels="['Base', 'Current']"
        />
        <!-- Attachments: the ONE shared disclosure (both compare
             surfaces mount the same grammar — never a fork) -->
        <AttachmentsSection
          v-if="attachmentPairs.length > 0"
          :pairs="attachmentPairs"
        />
      </template>
    </div>
  </div>
</template>

<style scoped>
.pdp {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  flex: 1;
}
.pdp-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-6);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
/* a column-flex SCROLL container must not shrink its children: a
 * flex item with overflow:hidden (every .sec card) gets automatic
 * minimum size 0, so one tall sibling (a full-width image compare)
 * squeezed every section card to its 2px borders — the sections
 * rendered in the DOM but were visually gone (found in the C2 vision
 * round; jsdom never lays out, so no test saw it) */
.pdp-body > * {
  flex-shrink: 0;
}
.pdp-note {
  margin: 0;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.pdp-note.bad {
  color: var(--color-intent-danger-text);
}
</style>
