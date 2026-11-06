<script setup lang="ts">
/**
 * PairDiffPane (openspec add-report-v3, C4): the compare page's RIGHT
 * pane — ONE selected pair's content diff. The header carries the
 * two-status cell (StatusLabel pair: hue + word, never hue alone),
 * name + full-ID subtitle, the per-side durations with the delta, the
 * counterpart notes for one-sided pairs, and the prev/next pager that
 * STEPS THE CHANGE LIST (arrows walk the filtered rows, the same
 * grammar as the report's detail pager).
 *
 * The body is "CompareResultsView's body in the item-1 anatomy":
 * Properties / Steps / Error compose the shared CompareSection (C2's
 * restyle carries through — sideLabels Base/Current, the identical
 * state is the section's own collapsed one-line disclosure, and the
 * line EXPANDS to inspect both sides); Attachments compose C1's
 * AttachmentCompare over pairAttachments (the pairing law's own
 * primitive). Sections with nothing on either side render not at all
 * (non-empty-only).
 *
 * One-sided pairs (Added/Removed): the missing side arrives as an
 * EMPTY synthesized doc, so every section reads honestly one-sided
 * ("base only" / "current only" rows) instead of a broken compare.
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { StatusLabel, SvgIcon, allureIcons } from '@allurereport/web-components/core'
import CompareSection from '@/components/report/CompareSection.vue'
import type { ResultDetail, ResultItem } from '@/api/types'
import {
  TRANSITIONS,
  pairName,
  pairSubtitle,
  sectionsIdentical,
  signedDuration,
  type ComparePairW,
} from './comparePage'
import { pairAttachments, type AttachmentSide } from './attachmentPairing'
import AttachmentCompare from './AttachmentCompare.vue'

const props = defineProps<{
  pair: ComparePairW
  baseDoc: ResultDetail | null
  currentDoc: ResultDetail | null
  loading: boolean
  error: string
  names: Map<string, ResultItem>
  /** the two runs' ids: attachment byte URLs are per-side mounts */
  baseRunId: string
  currentRunId: string
  neighbors?: { prev?: ComparePairW; next?: ComparePairW; index: number; total: number }
}>()

const emit = defineEmits<{
  step: [dir: -1 | 1]
}>()

// --- header -----------------------------------------------------------------------

const title = computed(() => {
  const doc = props.currentDoc ?? props.baseDoc
  return doc?.name || doc?.fullName || pairName(props.pair, props.names)
})
const subtitle = computed(() => {
  const doc = props.currentDoc ?? props.baseDoc
  return doc?.fullName || pairSubtitle(props.pair, props.names)
})

function capStatus(s: string | undefined): string {
  if (!s) return ''
  return s.charAt(0).toUpperCase() + s.slice(1)
}

const durationDelta = computed(() =>
  props.pair.base && props.pair.current
    ? signedDuration(props.pair.current.duration - props.pair.base.duration)
    : '',
)

const counterpart = computed(() => {
  if (!props.pair.base) return { side: 'base', note: 'not in the base run' }
  if (!props.pair.current) return { side: 'current', note: 'not in the current run' }
  return null
})

// --- sections: presence + identical-collapse --------------------------------------

const SECTIONS = [
  { key: 'properties', title: 'Properties' },
  { key: 'steps', title: 'Steps' },
  { key: 'error', title: 'Error' },
  { key: 'attachments', title: 'Attachments' },
] as const

/** C1 pairing over the two docs' attachments — the SAME law the
 *  AttachmentCompare list renders (name#seq, blob-hash identity) */
const attachmentPairs = computed(() => {
  const b = props.baseDoc
  const c = props.currentDoc
  if (!b || !c) return []
  const sides = (doc: ResultDetail | null, testrunId: string, resultId: string): AttachmentSide[] =>
    (doc?.attachments ?? []).map((a) => ({ testrunId, resultId, link: a.link }))
  return pairAttachments(sides(b, props.baseRunId, props.pair.base?.rid ?? ''), sides(c, props.currentRunId, props.pair.current?.rid ?? ''))
})

const identical = computed(() => {
  const b = props.baseDoc
  const c = props.currentDoc
  if (!b || !c) return null
  const base = sectionsIdentical(b, c)
  return {
    ...base,
    attachments: attachmentPairs.value.length > 0 && attachmentPairs.value.every((p) => p.identical),
  }
})


/** attachments is C1's territory (AttachmentCompare over the pairing
 *  law) — the CompareSection loop skips it, this count feeds its own
 *  section header (the same "N changed" vocabulary) */
const attachmentsChanged = computed(
  () => attachmentPairs.value.filter((p) => p.onlyBase || p.onlyCurrent || p.contentChanged).length,
)
</script>

<template>
  <div
    class="pdp"
    data-testid="pair-diff-pane"
  >
    <!-- the pair header: a left stack (statuses, name, subtitle,
         durations) + ONE right rail (transition chip over the pager) so
         the header's right edge is a single anchored column, not two
         ragged right-aligned rows (the C2 vision round) -->
    <header class="pdp-head">
      <div class="pdp-head-main">
        <div class="pdp-statuses">
          <span class="pdp-side">
            <span class="pdp-side-label">Base</span>
            <PreactIsland
              v-if="pair.base"
              class="pdp-status"
              :comp="StatusLabel"
              :island-props="{ status: pair.base.status, children: capStatus(pair.base.status) }"
            />
            <span
              v-else
              class="pdp-absent"
            >not in the base run</span>
          </span>
          <span
            class="pdp-arrow"
            aria-hidden="true"
          >→</span>
          <span class="pdp-side">
            <span class="pdp-side-label">Current</span>
            <PreactIsland
              v-if="pair.current"
              class="pdp-status"
              :comp="StatusLabel"
              :island-props="{ status: pair.current.status, children: capStatus(pair.current.status) }"
            />
            <span
              v-else
              class="pdp-absent"
            >not in the current run</span>
          </span>
        </div>

        <h2
          class="pdp-title"
          :title="title"
        >
          {{ title }}
        </h2>
        <p
          v-if="subtitle"
          class="pdp-sub tor-mono"
          :title="subtitle"
        >
          {{ subtitle }}
        </p>

        <p
          v-if="pair.base || pair.current"
          class="pdp-dur tor-nums"
        >
          <template v-if="pair.base">
            base {{ signedDuration(pair.base.duration).replace('+', '') }}
          </template>
          <template v-if="pair.base && pair.current">
            →
          </template>
          <template v-if="pair.current">
            current {{ signedDuration(pair.current.duration).replace('+', '') }}
          </template>
          <span
            v-if="durationDelta"
            class="pdp-dur-delta"
            :class="{ moved: durationDelta !== '0ms' }"
            :title="'duration moved between the runs'"
          >{{ durationDelta }}</span>
        </p>
      </div>

      <div class="pdp-head-side">
        <span
          class="pdp-class"
          :title="`transition: ${TRANSITIONS[pair.transition].label}`"
        >{{ TRANSITIONS[pair.transition].label }}</span>
        <span
          v-if="neighbors"
          class="pdp-pager tor-nums"
        >
          <button
            type="button"
            class="pdp-pager-btn"
            :disabled="!neighbors.prev"
            title="Previous pair"
            aria-label="Previous pair"
            data-testid="cmp-pair-prev"
            @click="emit('step', -1)"
          >‹</button>
          <span class="pdp-pager-pos">{{ neighbors.index }} / {{ neighbors.total }}</span>
          <button
            type="button"
            class="pdp-pager-btn"
            :disabled="!neighbors.next"
            title="Next pair"
            aria-label="Next pair"
            data-testid="cmp-pair-next"
            @click="emit('step', 1)"
          >›</button>
        </span>
      </div>
    </header>

    <!-- the body -->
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
        <!-- Properties / Steps / Error ride the C2 CompareSection: an
             identical section is the section's own COLLAPSED disclosure
             (check + "identical", expandable to both sides), a differing
             one opens with its changed-count chip — one grammar, driven
             by the section itself, not per-caller branches -->
        <CompareSection
          v-for="s in SECTIONS.filter((x) => x.key !== 'attachments')"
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
          aria-label="Attachments comparison"
        >
          <div class="pdp-attsec-head">
            <span class="pdp-attsec-title">Attachments</span>
            <span
              v-if="identical?.attachments"
              class="pdp-attsec-same"
            >
              <PreactIsland
                class="pdp-id-check"
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineGeneralCheck, size: 'xs' }"
              />identical</span>
            <span
              v-else
              class="pdp-attsec-changed tor-nums"
            >{{ attachmentsChanged }} changed</span>
          </div>
          <AttachmentCompare :pairs="attachmentPairs" />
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
  height: 100%;
}
.pdp-head {
  flex: none;
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-3) var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.pdp-head-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
/* the right rail: transition chip over the pager — ONE anchored
   column instead of two ragged right-aligned rows */
.pdp-head-side {
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: var(--tor-space-2);
  padding-top: 2px;
}
.pdp-statuses {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.pdp-side {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.pdp-side-label {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.pdp-status {
  font-size: var(--tor-text-xs);
}
.pdp-absent {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  font-style: italic;
}
.pdp-arrow {
  color: var(--color-text-muted);
}
.pdp-class {
  padding: 0 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  white-space: nowrap;
}
.pdp-title {
  margin: var(--tor-space-1) 0 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.pdp-sub {
  margin: 0;
  font-size: 11px;
  color: var(--color-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.pdp-dur {
  margin: 2px 0 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.pdp-dur-delta {
  margin-left: 6px;
  padding: 0 5px;
  border-radius: var(--tor-radius-control);
}
.pdp-dur-delta.moved {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-secondary);
}
.pdp-pager {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.pdp-pager-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
}
.pdp-pager-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pdp-pager-btn:disabled {
  opacity: 0.4;
  cursor: default;
}
.pdp-pager-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.pdp-pager-pos {
  min-width: 56px;
  text-align: center;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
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

/* the identical check (attachments head) */
.pdp-id-check {
  display: inline-flex;
  color: var(--color-status-passed-text);
}
.pdp-id-check :deep(.preact-island),
.pdp-id-check :deep(svg) {
  display: inline-flex;
}
.pdp-atts {
  min-width: 0;
}
.pdp-attsec {
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-3);
}
/* the attachments head mirrors the C2 CompareSection header grammar
   (title + count chip + identical check) minus the disclosure — the
   pairs themselves are the body */
.pdp-attsec-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 34px;
  padding: var(--tor-space-1) var(--tor-space-1) var(--tor-space-1) var(--tor-space-2);
  margin: calc(-1 * var(--tor-space-2)) calc(-1 * var(--tor-space-3)) var(--tor-space-2);
}
.pdp-attsec-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.pdp-attsec-same {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--tor-text-xs);
  color: var(--color-status-passed-text);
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
.pdp-attsec-same {
  font-size: 10px;
  color: var(--color-status-passed-text);
}
</style>
