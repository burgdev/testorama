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
 * summary). Attachments is its OWN disclosure here — collapsible and
 * COLLAPSED per default (the owner's ask): the header row carries the
 * "N changed" chip or the muted "= identical" mark, and the fold opens
 * onto C1's AttachmentCompare (rows differences-first, identical rows
 * grouped, collapsed). Sections with nothing on either side render
 * not at all (the non-empty-only law).
 *
 * One-sided pairs (Added/Removed): the missing side arrives as an
 * EMPTY synthesized doc, so every section reads honestly one-sided
 * ("base only" / "current only" rows) instead of a broken compare.
 */
import { computed, ref, useId } from 'vue'
import CompareSection from '@/components/report/CompareSection.vue'
import type { ResultDetail } from '@/api/types'
import type { ComparePairW } from './comparePage'
import { pairAttachments, type AttachmentSide } from './attachmentPairing'
import AttachmentCompare from './AttachmentCompare.vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'

const props = defineProps<{
  pair: ComparePairW
  baseDoc: ResultDetail | null
  currentDoc: ResultDetail | null
  loading: boolean
  error: string
  /** the two runs' ids: attachment byte URLs are per-side mounts */
  baseRunId: string
  currentRunId: string
}>()

// --- sections ----------------------------------------------------------------------

const SECTIONS = [
  { key: 'properties', title: 'Properties' },
  { key: 'steps', title: 'Steps' },
  { key: 'error', title: 'Error' },
] as const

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

/** identical attachments: every pair identical (the C1 pairing law) */
const attachmentsIdentical = computed(
  () => attachmentPairs.value.length > 0 && attachmentPairs.value.every((p) => p.identical),
)
/** the changed count in the section header's vocabulary: content
 *  differs + one-sided rows are the differences */
const attachmentsChanged = computed(
  () => attachmentPairs.value.filter((p) => p.onlyBase || p.onlyCurrent || p.contentChanged).length,
)

// --- the attachments disclosure: collapsed per default ------------------------------

const attOpen = ref(false)
const attBodyId = useId()
/** the C2 fold law: the fold is ALWAYS the aria-controls target; a
 *  closed fold is inert + visibility:hidden (out of the tab order and
 *  the a11y tree while the geometry animates) */
const attFoldProps = computed(() => ({
  id: attBodyId,
  role: 'region',
  'aria-label': 'Attachments comparison body',
  inert: !attOpen.value || undefined,
}))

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
        <!-- Properties / Steps / Error ride the C2 CompareSection -->
        <CompareSection
          v-for="s in SECTIONS"
          :key="s.key"
          :title="s.title"
          :left="baseDoc"
          :right="currentDoc"
          :diff-type="s.key"
          :side-labels="['Base', 'Current']"
        />
        <section
          v-if="attachmentPairs.length > 0"
          class="pdp-attsec"
          :class="{ open: attOpen }"
          aria-label="Attachments comparison"
        >
          <div class="pdp-attsec-head">
            <button
              type="button"
              class="pdp-attsec-toggle"
              :aria-expanded="attOpen"
              :aria-controls="attBodyId"
              data-testid="cmp-att-toggle"
              @click="attOpen = !attOpen"
            >
              <span
                class="pdp-attsec-chev"
                aria-hidden="true"
              ><PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 'xs' }"
              /></span>
              <span class="pdp-attsec-title">Attachments</span>
              <span
                v-if="attachmentsIdentical"
                class="pdp-attsec-same"
              >= identical</span>
              <span
                v-else
                class="pdp-attsec-changed tor-nums"
              >{{ attachmentsChanged }} changed</span>
            </button>
          </div>
          <div
            class="pdp-attsec-fold"
            :class="{ open: attOpen }"
            v-bind="attFoldProps"
          >
            <div class="pdp-attsec-body">
              <AttachmentCompare :pairs="attachmentPairs" />
            </div>
          </div>
        </section>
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
  color: var(--color-status-failed-text);
}

/* the attachments section: the C2 CompareSection grammar (toggle +
 * fold), collapsed per default — attachments are the heaviest bodies */
.pdp-attsec {
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
.pdp-attsec-head {
  display: flex;
  align-items: center;
  min-height: 34px;
  padding-right: var(--tor-space-2);
}
.pdp-attsec-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
  min-height: 34px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-1);
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.pdp-attsec-toggle:hover {
  background: var(--color-row-bg-hover);
}
.pdp-attsec-toggle:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.pdp-attsec-chev {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  color: var(--color-text-muted);
}
.pdp-attsec-chev :deep(.preact-island),
.pdp-attsec-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.pdp-attsec:not(.open) .pdp-attsec-chev :deep(svg) {
  transform: rotate(-90deg);
}
.pdp-attsec-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
/* sameness is a muted text mark (never green — that reads "passed") */
.pdp-attsec-same {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.pdp-attsec-changed {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-radius: 8px;
  padding: 1px 8px;
}
/* the fold: the house C2 disclosure law */
.pdp-attsec-fold {
  visibility: hidden;
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s linear var(--tor-motion-base);
}
.pdp-attsec-fold.open {
  visibility: visible;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s;
}
.pdp-attsec-body {
  overflow: hidden;
  min-height: 0;
  min-width: 0;
  padding: 0 var(--tor-space-3) var(--tor-space-3);
}
@media (prefers-reduced-motion: reduce) {
  .pdp-attsec-fold,
  .pdp-attsec-fold.open,
  .pdp-attsec-chev :deep(svg) {
    transition: none;
  }
}
</style>
