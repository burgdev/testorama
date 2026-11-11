<script setup lang="ts">
/**
 * RunsRow (openspec fix-defect-runs-parity, opus 4.3): ONE row of the
 * shared runs surface — the row grammar every subject kind renders
 * (a confirmed defect, a suggestion, a mute: the SAME component family).
 *
 * THE ROW (owner round 2026-11-10 items 2+3+5, restyled by the opus
 * polish pass): the LAST attempt of one (case, run) pair — attempts
 * never render as peer rows (the retry law); the count rides an
 * icon+number affordance that opens the attempt list. The primary
 * label is the test's FULL NAME (the res_ id rides auxiliary mono);
 * under the By-test-name grouping the case IS the group, so the row's
 * label becomes its RUN identity.
 *
 * THE FIXED RIGHT CLUSTER (opus 2.1): [match chip ~9ch][retry][duration
 * 7ch right][vs slot] — the name and the message share the flexible
 * middle, so every row scans one vertical line. The 26px chevron
 * gutter always renders (opus 2.2 — a spacer when the row has nothing
 * to disclose); the border sits on the row itself (opus 2.3).
 *
 * MATCH CHIPS (opus 2.4/2.5): Match / No match / Passed / Skipped —
 * tone PLUS shape, never color alone; the skipped variant carries the
 * status-skipped family and the minus glyph. A MUTE subject renders
 * the bell-off muted chip instead of the match chip on its failures
 * (the mute's grammar, kept through the shared core).
 */
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import type { RouteLocationRaw } from 'vue-router'
import { humanDuration } from '@/lib/format'
import { resultReportPath } from '@/lib/reportUrls'
import { runNameTail, shortRunId } from '@/lib/runIdentity'
import TorIcon from '@/components/TorIcon.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'

/** the wire row widened by the surface's derivations (see RunsSurface) */
export interface RunsRowData {
  resultId: string
  caseId: string
  caseName: string
  testrunId: string
  runTitle: string
  branch: string
  status: string
  durationMs: number
  messageFirstLine: string
  bodyDiffers: boolean
  createdAt: number
  matchState: 'matched' | 'ran' | 'passed' | 'skipped'
  caseFullName?: string
  resultFullName?: string
  retries: number
  attempts: {
    resultId: string
    status: string
    matched: boolean
    durationMs: number
    at: number
    attemptNo: number
  }[]
  /** the row's run's CHOSEN prop chips (the By-test-name grammar) */
  rowProps: [string, string][]
  /** the vs pairing (M8): the link target, or the honest degrade */
  vs: RouteLocationRaw | null
  vsReason: string
  vsBase: string
  showVs: boolean
}

/** one failure's text, once fetched (the surface owns the fetch) */
export interface RunsRowDoc {
  status: string
  message: string
  trace: string
}

const props = defineProps<{
  project: string
  row: RunsRowData
  /** the active grouping ('runs' | 'tests') decides the label grammar */
  groupBy: 'runs' | 'tests'
  /** the subject kind drives the chip family (mute renders muted) */
  subjectKind: 'defect' | 'suggestion' | 'mute'
  expanded: boolean
  doc: RunsRowDoc | 'loading' | undefined
  /** the just-attached occurrence's transient mark (defects only) */
  attached: boolean
}>()

const emit = defineEmits<{ toggle: [] }>()

/** the primary label: the case's full name first, the attempt's own
 *  full name as the honest fallback, the legacy case name last */
function primaryLabel(r: RunsRowData): string {
  return r.caseFullName || r.resultFullName || r.caseName || r.resultId
}

/** the auxiliary mono id (res_ + 7; the full id rides the title) */
function ridShort(rid: string): string {
  return rid.slice(0, 11)
}

function isFailureRow(r: RunsRowData): boolean {
  const s = r.status || 'failed'
  return s === 'failed' || s === 'broken' || s === 'unknown'
}

/** does the row have anything to disclose? (attempts beyond the first,
 *  or a failure body to render — a plain passed row has neither) */
function hasDisclosure(r: RunsRowData): boolean {
  return r.retries > 0 || isFailureRow(r)
}

function matchTitle(state: RunsRowData['matchState']): string {
  const noun =
    props.subjectKind === 'defect'
      ? 'this defect'
      : props.subjectKind === 'suggestion'
        ? "this suggestion's signature"
        : 'the mute'
  switch (state) {
    case 'matched':
      return props.subjectKind === 'mute'
        ? 'This failure is muted: recorded, but it does not fail the verdict'
        : `${noun[0]!.toUpperCase()}${noun.slice(1)} matched this failure`
    case 'ran':
      return `The case ran in this run, ${noun} did not match, and it did not pass`
    case 'skipped':
      return 'The case was skipped in this run'
    default:
      return 'The case passed in this run'
  }
}

/** the row's disclosure/aria label (the run context under By test name,
 *  the case's full name under By test run) */
function rowLabel(r: RunsRowData): string {
  if (props.groupBy !== 'tests') return primaryLabel(r)
  return `${shortRunId(r.testrunId)} ${runNameTail(r.runTitle) ?? r.runTitle ?? ''}`.trim()
}
</script>

<template>
  <div
    class="r-rowwrap"
    :data-testid="`runs-row-${row.resultId}`"
  >
    <div class="r-row">
      <!-- opus 2.2: the 26px chevron gutter ALWAYS renders — a spacer
           when the row has nothing to disclose, so every row's cluster
           starts at the same x -->
      <button
        v-if="hasDisclosure(row)"
        class="r-expand"
        type="button"
        :aria-expanded="expanded"
        :aria-controls="`runs-row-doc-${row.resultId}`"
        :data-testid="`runs-expand-${row.resultId}`"
        :title="
          expanded
            ? `Hide ${rowLabel(row)}'s attempts and failure`
            : `Show ${rowLabel(row)}'s attempts and failure`
        "
        :aria-label="
          expanded
            ? `Hide the attempts and failure of ${rowLabel(row)}`
            : `Show the attempts and failure of ${rowLabel(row)}`
        "
        @click="emit('toggle')"
      >
        <span
          class="r-caret"
          :class="{ open: expanded }"
          aria-hidden="true"
        ><TorIcon
          name="chevron-down"
          :size="12"
        /></span>
      </button>
      <span
        v-else
        class="r-expand r-gutsp"
        aria-hidden="true"
      />
      <router-link
        class="r-main"
        :to="resultReportPath(project, row.testrunId, row.resultId)"
        :title="`open ${primaryLabel(row)} (${row.resultId}) in its run report`"
      >
        <PreactIsland
          class="r-status"
          :comp="TreeItemIcon"
          :island-props="{ status: row.status || 'unknown' }"
        />
        <!-- the context label: under By test run the test's FULL NAME
             (owner item 2, the res_ id rides auxiliary mono); under By
             test name the case IS the group — the row's label becomes
             its RUN identity (mono short id + tail). opus 2.5: names
             read text-primary; teal + underline only on hover -->
        <template v-if="groupBy === 'tests'">
          <span
            class="r-runctx tor-mono"
            :title="row.testrunId"
          >{{ shortRunId(row.testrunId) }}</span>
          <span
            class="r-case"
            :title="row.runTitle"
          >{{ runNameTail(row.runTitle) ?? row.runTitle }}</span>
        </template>
        <span
          v-else
          class="r-case"
        >{{ primaryLabel(row) }}</span>
        <span
          class="r-rid tor-mono"
          :title="row.resultId"
          :data-testid="`runs-rid-${row.resultId}`"
        >{{ ridShort(row.resultId) }}</span>
        <!-- owner round 3, item 8 under the tests grouping: the row's
             run's CHOSEN property chips (the history row grammar) -->
        <span
          v-for="[k, v] in groupBy === 'tests' ? row.rowProps : []"
          :key="`p-${k}`"
          class="r-prop"
          :title="`${k} = ${v}`"
        >{{ k }}={{ v }}</span>
        <span
          v-if="row.messageFirstLine"
          class="r-msg tor-mono"
          :title="row.messageFirstLine"
        >{{ row.messageFirstLine }}</span>
        <span
          v-if="row.bodyDiffers"
          class="r-changed"
          title="This failure's body differs from the subject's first occurrence"
        >changed</span>
        <span
          v-if="attached"
          class="r-changed"
          data-testid="runs-row-attached"
          title="Just attached by the confirm you ran"
        >attached</span>
        <!-- the fixed right cluster, part 1: the NON-interactive marks
             stay inside the anchor (the whole row navigates); the
             interactive tail (retry button, vs link) renders at row
             level as SIBLINGS — the M8 nesting law holds -->
        <span
          v-if="subjectKind === 'mute' && row.matchState === 'matched'"
          class="r-match muted"
          :data-testid="`runs-match-${row.resultId}`"
          title="This failure is muted: recorded, but it does not fail the verdict"
        ><TorIcon
          name="bell-off"
          :size="11"
        />muted</span>
        <span
          v-else
          class="r-match"
          :class="row.matchState"
          :data-testid="`runs-match-${row.resultId}`"
          :title="matchTitle(row.matchState)"
        ><TorIcon
          v-if="row.matchState !== 'ran'"
          :name="row.matchState === 'matched' ? 'dot' : row.matchState === 'skipped' ? 'minus' : 'check'"
          :size="11"
        />{{ row.matchState === 'matched' ? 'match' : row.matchState === 'ran' ? 'no match' : row.matchState === 'skipped' ? 'skipped' : 'passed' }}</span>
        <span
          v-if="row.matchState !== 'matched' && subjectKind !== 'mute'"
          class="r-status-word"
          :class="`r-${row.status}`"
        >{{ row.status }}</span>
      </router-link>
      <!-- opus 2.1, the cluster's interactive tail: SIBLINGS of the row
           anchor (never nested links), fixed order [retry][duration
           7ch][vs slot] so every row scans one vertical line -->
      <button
        v-if="row.retries > 0"
        class="r-retrycount"
        type="button"
        :aria-expanded="expanded"
        :aria-controls="`runs-row-doc-${row.resultId}`"
        :data-testid="`runs-retry-${row.resultId}`"
        :title="`${row.retries + 1} attempts in this run: ${row.retries} retried before the latest. Show every attempt.`"
        @click="emit('toggle')"
      >
        <TorIcon
          name="refresh"
          :size="11"
        />{{ row.retries }}
      </button>
      <span class="r-dur tor-nums">{{ humanDuration(row.durationMs) }}</span>
      <span class="r-vsslot">
        <router-link
          v-if="row.showVs && row.vs"
          class="r-vs"
          :to="row.vs"
          :title="`Compare this row with the same case in ${row.vsBase}`"
          :data-testid="`runs-vs-${row.resultId}`"
        >vs</router-link>
        <span
          v-else-if="row.showVs"
          class="r-vs dead"
          role="link"
          aria-disabled="true"
          :title="row.vsReason"
          :aria-label="`vs: ${row.vsReason}`"
          :data-testid="`runs-vs-dead-${row.resultId}`"
        >vs</span>
      </span>
    </div>
    <!-- the row's collapsible: the attempt list (when retried) + the
         failure through the report's ONE error renderer (V3 §2) -->
    <div
      v-if="expanded"
      :id="`runs-row-doc-${row.resultId}`"
      class="r-doc"
    >
      <ul
        v-if="row.retries > 0"
        class="r-attempts"
        :data-testid="`runs-attempts-${row.resultId}`"
        :aria-label="`Attempts of ${primaryLabel(row)} in this run`"
      >
        <li
          v-for="a in row.attempts"
          :key="a.resultId"
        >
          <router-link
            class="r-attempt"
            :to="resultReportPath(project, row.testrunId, a.resultId)"
            :title="`open attempt ${a.attemptNo} (${a.resultId}) in its run report`"
          >
            <PreactIsland
              class="r-status"
              :comp="TreeItemIcon"
              :island-props="{ status: a.status || 'unknown' }"
            />
            <span class="r-att-no tor-nums">attempt {{ a.attemptNo }}</span>
            <span
              v-if="a.resultId === row.resultId"
              class="r-att-latest"
            >latest</span>
            <span
              class="r-match sm"
              :class="a.matched ? 'matched' : 'ran'"
              :title="
                a.matched
                  ? 'This subject matched this attempt'
                  : 'This subject did not match this attempt'
              "
            >{{ a.matched ? 'match' : 'no match' }}</span>
            <span class="r-dur tor-nums">{{ humanDuration(a.durationMs) }}</span>
            <span
              class="r-rid tor-mono"
              :title="a.resultId"
            >{{ ridShort(a.resultId) }}</span>
          </router-link>
        </li>
      </ul>
      <p
        v-if="doc === 'loading'"
        class="r-note"
      >
        loading the failure text…
      </p>
      <ResultErrorBlock
        v-else-if="doc"
        :status="doc.status"
        :message="doc.message"
        :trace="doc.trace"
      />
      <p
        v-else-if="isFailureRow(row)"
        class="r-note"
      >
        No failure text retained for this row.
      </p>
    </div>
  </div>
</template>

<style scoped>
.r-rowwrap {
  min-width: 0;
}
/* opus 2.3: the border sits on the ROW itself, never its children */
.r-row {
  display: flex;
  align-items: stretch;
  min-width: 0;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.r-row:hover {
  background: var(--color-control-bg-hover);
}
.r-expand {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.r-gutsp {
  cursor: default;
}
.r-expand:hover:not(.r-gutsp) {
  color: var(--color-text-primary);
}
.r-expand:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
  border-radius: var(--tor-radius-control);
}
.r-caret {
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) cubic-bezier(0.25, 1, 0.5, 1);
}
.r-caret:not(.open) {
  transform: rotate(-90deg);
}
/* reduced motion: the chevron rotation is instant, never animated */
@media (prefers-reduced-motion: reduce) {
  .r-caret {
    transition: none;
  }
}
.r-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 36px;
  padding: 0 var(--tor-space-1) 0 2px;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  text-decoration: none;
  line-height: var(--tor-lh-table);
}
.r-main:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-status {
  flex: none;
  display: inline-flex;
}
/* opus 2.5: names read text-primary; teal + underline only on hover */
.r-case {
  min-width: 0;
  flex: 0 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.r-row:hover .r-case {
  color: var(--color-link-text);
  text-decoration: underline;
}
/* the auxiliary res_ id (FX-4's 2xs id license) */
.r-rid {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
/* the quiet prop chip: the history view's key=value grammar, mono,
 * never below the 12px content floor */
.r-prop {
  flex: none;
  display: inline-flex;
  align-items: center;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 6px;
  height: 18px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-msg {
  flex: 1;
  min-width: 40px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
/* the "changed" DATA MARK (--tor-diff-*): amber, never a status hue */
.r-changed {
  flex: none;
  padding: 0 7px;
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
  color: var(--tor-diff-text);
  font-size: var(--tor-text-min);
}
.r-dur {
  flex: none;
  align-self: center;
  width: 7ch;
  text-align: right;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* the retry affordance: icon + count, the honest "retries happened"
 * signal; opens the attempt list */
.r-retrycount {
  flex: none;
  align-self: center;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 0 7px;
  height: 18px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.r-retrycount:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-retrycount:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* the vs slot: fixed width so the cluster never shifts between rows */
.r-vsslot {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  align-self: stretch;
}
.r-vs {
  display: inline-flex;
  align-items: center;
  color: var(--color-link-text);
  font-size: var(--tor-text-2xs);
  text-decoration: none;
}
.r-vs:hover {
  text-decoration: underline;
}
.r-vs:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: var(--tor-radius-control);
}
.r-vs.dead {
  color: var(--color-text-muted);
  opacity: 0.6;
  cursor: default;
}
/* the match badge: SHAPE plus tone, never color alone — matched fills
 * in the failure family with a dot glyph, a no-match is a HOLLOW
 * neutral chip with no glyph, passed fills in the passed family with a
 * check, skipped fills in the skipped family with a minus (opus 2.4) */
.r-match {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  width: 9ch;
  padding: 0 4px;
  height: 18px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
.r-match.matched {
  border: 1px solid var(--color-status-failed-border);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.r-match.ran {
  border: 1px dashed var(--color-border-default);
  background: transparent;
  color: var(--color-text-secondary);
}
.r-match.passed {
  border: 1px solid var(--color-status-passed-border);
  background: var(--color-status-passed-bg-subtle);
  color: var(--color-status-passed-text);
}
.r-match.skipped {
  border: 1px solid var(--color-status-skipped-border);
  background: var(--color-status-skipped-bg-subtle);
  color: var(--color-status-skipped-text);
}
/* the mute's chip: the neutral chip grammar + the bell-off glyph */
.r-match.muted {
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
}

/* the row's cluster tail: the retry button + duration + vs slot sit
 * at ROW level (SIBLINGS of the anchor — the M8 nesting law); the
 * match chip inside the anchor pushes itself right */
.r-main .r-match {
  margin-left: auto;
}
.r-match.sm {
  width: auto;
  height: 16px;
  padding: 0 6px;
  gap: 3px;
}
.r-status-word {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* the row's collapsible: the attempt list + the failure block */
.r-doc {
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-2) 26px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
/* the attempt list (the retry law's collapsible): one row per
 * attempt, ingest order, the latest marked — never peer rows */
.r-attempts {
  margin: 0 0 var(--tor-space-2);
  padding: 0;
  list-style: none;
}
.r-attempt {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 28px;
  padding: 0 var(--tor-space-1);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  text-decoration: none;
}
.r-attempt:hover {
  background: var(--color-control-bg-hover);
}
.r-attempt:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-att-no {
  flex: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
.r-att-latest {
  flex: none;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
.r-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* the run-context id under the By-test-name grouping */
.r-runctx {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
</style>
