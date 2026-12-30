<script lang="ts">
/**
 * RunsRow (openspec fix-defect-runs-parity, opus 4.3): ONE row of the
 * shared runs surface — the row grammar every subject kind renders
 * (a confirmed defect, a suggestion, a mute: the SAME component family).
 *
 * THE ROW (owner round 2026-11-10 items 2+3+5, restyled by the opus
 * polish pass + fix-ui-polish): the LAST attempt of one (case, run)
 * pair — attempts never render as peer rows (the retry law); the
 * count rides an icon+number affordance that opens the attempt list.
 * The primary label is the test's FULL NAME (the res_ id moved into
 * the expanded panel, fix-ui-polish item 2: noise at list level); the
 * status WORD is gone from the row (item 1: the icon is shape-coded,
 * the word rides its title/aria); under the By-test-name grouping the
 * case IS the group, so the row's label becomes its RUN identity and
 * the BRANCH chip leads the chips (item 4).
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
 *
 * IN A NARROW PANE (openspec fix-touch-floors-rest, R2, the container
 * `runs-pane` at 767px or less) the row takes lines: compare, caret and
 * status, then the name whole, and under it, inside the same link, the
 * message, "changed" and the match chip; the retry count over the
 * duration at the right; under By test name the branch and the
 * properties on a last line. UNDER A FINGER (R1, R3) the compare cell
 * and the caret stand 44 wide, the link and an attempt are 44px boxes,
 * and the retry count stands 13px under the row's top in a narrow pane,
 * so its band ends inside its own row.
 */
import type { RunsRowData, RunsRowDoc } from './runsRow.model'
import { hasRowDisclosure, isFailureRow } from './runsRow.model'

/** the row's types and its two predicates live in ./runsRow.model
 *  (fix-micro-2026-12-06 item 14: an SFC's named exports are invisible
 *  to the plain TypeScript server); re-exported here for compatibility */
export { isFailureRow, hasRowDisclosure } from './runsRow.model'
export type { RunsRowData, RunsRowDoc } from './runsRow.model'
</script>

<script setup lang="ts">
import { PreactIsland } from '@/lib/preactIsland'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { humanDuration, runNameTail} from '@/lib/format'
import { resultReportPath } from '@/lib/reportUrls'
import { useSpaceNav } from '@/lib/spaceNav'

import { shortId } from '@/lib/entityId'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import CompareButton from '@/components/report/compare/CompareButton.vue'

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
  /** the tree's roving tabindex (fix-ui-polish item 8): 0 on the
   *  surface's ONE focused stop, -1 on every other row */
  treeTabindex?: number
}>()

const emit = defineEmits<{ toggle: [] }>()

const { projectParams } = useSpaceNav()

/** the primary label: the case's full name first, the attempt's own
 *  full name as the honest fallback, the legacy case name last */
function primaryLabel(r: RunsRowData): string {
  return r.caseFullName || r.resultFullName || r.caseName || r.resultId
}

/** the auxiliary mono id: the ULID display law's RESULT form (RES- +
 * the last 7 body chars) through lib/entityId — the full id rides the
 * title (S4: the old front cut is retired) */
function ridShort(rid: string): string {
  return shortId('result', rid)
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

/** THE ROW'S RECIPE (openspec unify-defects-runs-anatomy, D25): the row
 *  is a TorListRow whose one line reads, in visual order: the compare
 *  verb LEADING the row (the actions slot: M6's first cell, before the
 *  status), the 26px disclosure gutter and the shape-coded status icon
 *  (the status slot), the result link with the name and the match badge
 *  beside it (the title slot), the run and branch facts (the meta slot,
 *  under By test name) and the retry toggle with the duration (the
 *  counts slot). The id slot stays EMPTY: the res_ id lives in the
 *  expanded panel, never at list level (fix-ui-polish item 2). The
 *  treeitem's marks ride the primitive's root through the attribute
 *  fallthrough */
const ROW_LINES: readonly (readonly TorListRowSlot[])[] = [['actions', 'status', 'title', 'meta', 'counts']]

/** the row's disclosure/aria label (the run context under By test name,
 *  the case's full name under By test run) */
function rowLabel(r: RunsRowData): string {
  if (props.groupBy !== 'tests') return primaryLabel(r)
  return `${shortId('run', r.testrunId)} ${runNameTail(r.runTitle) ?? r.runTitle ?? ''}`.trim()
}

/** the status WORD (fix-ui-polish item 1): the icon is shape-coded, so
 *  the visible word is gone from the row — it rides the icon's
 *  title/aria-label instead (status never color-alone: shape + word) */
function statusWord(r: RunsRowData): string {
  const s = r.status || 'unknown'
  return s[0]!.toUpperCase() + s.slice(1)
}
</script>

<template>
  <div
    class="r-rowwrap"
    :data-testid="`runs-row-${row.resultId}`"
  >
    <!-- fix-ui-polish item 8: the row strip is a TREEITEM of the
         surface's tree (role=tree on RunsSurface) — ONE roving tab
         stop per row; the strip's own controls (expand, the result
         link, retry, vs) ride tabindex=-1 and are driven by the
         tree's keys (Enter follows the result link); the expanded
         panel's content below keeps its natural tab stops (it is
         disclosure content, not tree structure) -->
    <!-- D25 (openspec unify-defects-runs-anatomy): the row strip IS a
         TorListRow (L30's letter; the hand div.r-row retired) whose root
         carries the treeitem's marks; its one line reads through the
         primitive's slots in ROW_LINES' order. The controls are SIBLINGS
         of the result link (the M8 nesting law: each slot is its own
         part) -->
    <TorListRow
      class="r-row tor-ring-inset"
      :lines="ROW_LINES"
      role="treeitem"
      :aria-expanded="hasRowDisclosure(row) ? expanded : undefined"
      :aria-level="2"
      :tabindex="treeTabindex ?? 0"
      :data-tree-key="row.resultId"
    >
      <!-- M6 (fix-compare-unified): the compare affordance is the FIRST
           cell — the ONE CompareButton (icon link, 24px) everywhere;
           the row IS the pair's right side but its own compare target
           is the same case in the next-older run. A row with no older
           run loaded anchors the timeline: the Base glyph. A pair that
           cannot be built keeps its reason on the muted glyph. The
           'vs' text is gone. The cell ALWAYS renders (fixed column,
           every row's cluster starts at the same x — the gutter law). -->
      <template #actions>
        <span class="r-cmpcell">
          <CompareButton
            v-if="row.vs"
            :to="row.vs"
            label="Compare with this occurrence"
            tabindex="-1"
            :data-testid="`runs-compare-${row.resultId}`"
          />
          <CompareButton
            v-else-if="row.baseline"
            base
            :data-testid="`runs-compare-base-${row.resultId}`"
          />
          <CompareButton
            v-else-if="row.showVs"
            :unavailable="row.vsReason"
            :data-testid="`runs-compare-dead-${row.resultId}`"
          />
        </span>
      </template>
      <template #status>
        <!-- opus 2.2: the 26px chevron gutter ALWAYS renders — a spacer
             when the row has nothing to disclose, so every row's cluster
             starts at the same x -->
        <button
          v-if="hasRowDisclosure(row)"
          class="r-expand tor-ring-inset tor-hit"
          type="button"
          tabindex="-1"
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
          class="r-expand r-gutsp tor-ring-inset"
          aria-hidden="true"
        />
        <!-- fix-ui-polish item 1: the status icon is SHAPE-coded; the
             word rides the wrapper's title/aria-label (status never
             color-alone), no visible word in the row -->
        <span
          class="r-status"
          role="img"
          :title="statusWord(row)"
          :aria-label="statusWord(row)"
        ><PreactIsland
          :comp="TreeItemIcon"
          :island-props="{ status: row.status || 'unknown' }"
        /></span>
      </template>
      <template #title>
        <router-link
          class="r-main tor-ring-inset"
          tabindex="-1"
          :to="resultReportPath(project, row.testrunId, row.resultId, projectParams(project).spaceId)"
          :title="`open ${primaryLabel(row)} (${row.resultId}) in its run report`"
        >
          <!-- the context label: under By test run the test's FULL NAME
               (owner item 2, the res_ id rides the expanded panel);
               under By test name the case IS the group — the row's label
               becomes its RUN identity (mono short id + tail). opus 2.5:
               names read text-primary; teal + underline only on hover -->
          <!-- the label is one box (no box at all in a wide pane), so a
               narrow one can give it the whole first line -->
          <span class="r-label">
            <template v-if="groupBy === 'tests'">
              <span
                class="r-runctx tor-mono"
                :title="row.testrunId"
              >{{ shortId('run', row.testrunId) }}</span>
              <span
                class="r-case"
                :title="row.runTitle"
              >{{ runNameTail(row.runTitle) ?? row.runTitle }}</span>
            </template>
            <span
              v-else
              class="r-case"
            >{{ primaryLabel(row) }}</span>
          </span>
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
          <!-- fix-ui-polish item 3: 'attached' is the confirm's own
               feedback — the ACCENT family, never the amber diff mark -->
          <span
            v-if="attached"
            class="r-attached"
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
            :size="12"
          />muted</span>
          <!-- FIX-ROUND RULING (opus review P1-1, DESIGN §2e): the match
               mark is a TARGET (the failure hit the signature); `dot` was
               the defect-open SOURCE leaking (glyphLaw 8 pins by source) -->
          <span
            v-else
            class="r-match"
            :class="row.matchState"
            :data-testid="`runs-match-${row.resultId}`"
            :title="matchTitle(row.matchState)"
          ><TorIcon
            v-if="row.matchState !== 'ran'"
            :name="row.matchState === 'matched' ? 'target' : row.matchState === 'skipped' ? 'minus-bare' : 'check'"
            :size="12"
          />{{ row.matchState === 'matched' ? 'match' : row.matchState === 'ran' ? 'no match' : row.matchState === 'skipped' ? 'skipped' : 'passed' }}</span>
        </router-link>
      </template>
      <!-- D25: the run and branch facts (under By test name: the BRANCH
           chip leads the run's CHOSEN property chips, owner round 3 item 8;
           under By test run the name alone is the title) -->
      <template
        v-if="groupBy === 'tests'"
        #meta
      >
        <span
          v-if="row.branch"
          class="r-branch"
          :title="`branch ${row.branch}`"
        >{{ row.branch }}</span>
        <span
          v-for="[k, v] in row.rowProps"
          :key="`p-${k}`"
          class="r-prop"
          :title="`${k} = ${v}`"
        >{{ k }}={{ v }}</span>
      </template>
      <template #counts>
        <!-- opus 2.1, the cluster's interactive tail: SIBLINGS of the row
             anchor (never nested links), fixed order [retry][duration
             7ch][vs slot] so every row scans one vertical line -->
        <button
          v-if="row.retries > 0"
          class="r-retrycount tor-hit"
          type="button"
          tabindex="-1"
          :aria-expanded="expanded"
          :aria-controls="`runs-row-doc-${row.resultId}`"
          :data-testid="`runs-retry-${row.resultId}`"
          :title="`${row.retries + 1} attempts in this run: ${row.retries} retried before the latest. Show every attempt.`"
          @click="emit('toggle')"
        >
          <TorIcon
            name="refresh"
            :size="12"
          />{{ row.retries }}
        </button>
        <span class="r-dur tor-nums">{{ humanDuration(row.durationMs) }}</span>
      </template>
    </TorListRow>
    <!-- the row's collapsible: the result id (fix-ui-polish item 2:
         the res_ id lives HERE, never at list level), the attempt list
         (when retried) + the failure through the report's ONE error
         renderer (V3 §2) -->
    <div
      v-if="expanded"
      :id="`runs-row-doc-${row.resultId}`"
      class="r-doc"
    >
      <p
        class="r-docid r-rid tor-mono"
        :data-testid="`runs-rid-${row.resultId}`"
        :title="row.resultId"
      >
        {{ row.resultId }}
      </p>
      <ul
        v-if="row.retries > 0"
        class="r-attempts"
        :data-testid="`runs-attempts-${row.resultId}`"
        :aria-label="`Attempts of ${primaryLabel(row)} in this run`"
      >
        <!-- D25: nor is a row's disclosure list exempt by the law's
             letter: each attempt is a TorListRow (as="li") inside the
             ul, its link the whole row (the test id stays on the list) -->
        <TorListRow
          v-for="a in row.attempts"
          :key="a.resultId"
          as="li"
          class="r-attrow"
          :lines="[['title']]"
        >
          <template #title>
            <router-link
              class="r-attempt tor-ring-inset"
              :to="resultReportPath(project, row.testrunId, a.resultId, projectParams(project).spaceId)"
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
          </template>
        </TorListRow>
      </ul>
      <p
        v-if="doc === 'loading'"
        class="r-note"
        aria-busy="true"
      >
        Loading the failure text…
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
/* opus 2.3: the border sits on the ROW itself, never its children. D25:
 * the row IS a TorListRow (the primitive owns the box: a flex column of
 * lines, its inset and its one-line height); the host paints its parts
 * only. The primitive's class rides the selectors that must outrank it */
.tor-list-row.r-row {
  min-width: 0;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.tor-list-row.r-row:hover {
  background: var(--color-control-bg-hover);
}
/* the title takes the rest of the line; the facts may shrink (they
 * ellipsize whole chips, never pushing the cluster off the row) */
.r-row :deep(.tor-list-row-title) {
  display: flex;
  align-items: center;
  min-width: 0;
}
.r-row :deep(.tor-list-row-meta) {
  flex: 0 1 auto;
  min-width: 0;
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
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
  
  
  border-radius: var(--tor-radius-control);
}
.r-caret {
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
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
  flex: 1 1 auto;
  width: 100%;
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
.r-label {
  display: contents;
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
/* the auxiliary res_ id (FX-4's 2xs id license) — list level dropped
 * it (fix-ui-polish item 2); the expanded panel's id line reuses the
 * same license with block spacing */
.r-rid {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.r-docid {
  margin: 0 0 var(--tor-space-2);
  overflow-wrap: anywhere;
}
/* the BRANCH chip under By test name (fix-ui-polish item 4): the
 * header's branch-chip grammar, the first chip after the run
 * identity (an auxiliary ref chip, the .r-branch classification) */
.r-branch {
  flex: none;
  display: inline-flex;
  align-items: center;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 8px;
  height: 18px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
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
/* fix-ui-polish item 3: the transient 'attached' mark is the
 * confirm's own feedback — the ACCENT family (teal), never the amber
 * diff mark (the two say different things); the DashboardView
 * accent-chip pair (accent-bg-subtle + nav-item-text-active) keeps
 * the word AA on both themes */
.r-attached {
  flex: none;
  padding: 0 7px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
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
/* M6: the compare cell — the row's FIRST column, fixed 24px so every
 * cluster starts at the same x whether the row carries a link, the
 * base glyph, the honest degrade, or nothing (passed/skipped rows) */
.r-cmpcell {
  flex: none;
  width: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
/* the M6 state ladder's row-hover leg: text-secondary while the row
 * hovers (the button's own hover/focus states live in CompareButton
 * and outrank this by specificity) */
.r-row:hover :deep(.cmp-btn) {
  color: var(--color-text-secondary);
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
/* the retry + duration read as one tail (the primitive's counts part) */
.r-row :deep(.tor-list-row-counts) {
  gap: var(--tor-space-2);
}
.r-match.sm {
  width: auto;
  height: 16px;
  padding: 0 6px;
  gap: 3px;
}
/* the row's collapsible: the attempt list + the failure block */
.r-doc {
  /* the 26px gutter + the row's 8px inset: the panel starts under the cluster */
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-2) 34px;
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
.r-attrow {
  padding-left: 0;
  padding-right: 0;
}
.r-attrow :deep(.tor-list-row-title) {
  display: flex;
}
.r-attempt {
  flex: 1 1 auto;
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
/* ══ a narrow pane: the row in lines (openspec fix-touch-floors-rest) */
@container runs-pane (max-width: 767px) {
  /* one grid: the lead cells, the label, the counts, and the facts under
   * the label */
  .r-row :deep(.tor-list-row-line) {
    display: grid;
    grid-template-columns: auto auto minmax(0, 1fr) auto;
  }
  .r-row :deep(.tor-list-row-actions) {
    grid-area: 1 / 1;
    margin: 0;
  }
  .r-row :deep(.tor-list-row-status) {
    grid-area: 1 / 2;
  }
  .r-row :deep(.tor-list-row-title) {
    grid-area: 1 / 3;
    white-space: normal;
  }
  .r-row :deep(.tor-list-row-counts) {
    grid-area: 1 / 4;
    flex-direction: column;
    align-items: flex-end;
    justify-content: center;
    gap: 2px;
    margin: 0;
  }
  .r-row :deep(.tor-list-row-meta) {
    grid-area: 2 / 3 / 3 / -1;
    flex-wrap: wrap;
    padding: 0 0 6px 2px;
    white-space: normal;
  }
  /* a row with no branch and no property has no last line */
  .r-row :deep(.tor-list-row-meta:empty) {
    display: none;
  }
  .r-main {
    flex-wrap: wrap;
    align-content: center;
    row-gap: 2px;
    height: auto;
    min-height: 36px;
    padding-block: 4px;
  }
  .r-label {
    display: flex;
    flex: 1 0 100%;
    flex-wrap: wrap;
    align-items: baseline;
    column-gap: var(--tor-space-2);
    min-width: 0;
  }
  /* under By test name a title with no room beside the run's id takes
   * the line under it */
  .r-case {
    flex: 1 1 8em;
    overflow-wrap: anywhere;
    white-space: normal;
  }
  .r-msg {
    flex: 1 1 60px;
  }
  .r-main .r-match {
    margin-left: 0;
  }
  /* the row's own tail: an attempt's duration keeps its line */
  .r-retrycount,
  .r-row .r-dur {
    align-self: flex-end;
  }
  .r-attempt {
    flex-wrap: wrap;
    row-gap: 2px;
    height: auto;
    min-height: 28px;
  }
}
/* two edges where the column holds them: every match chip ends at one x,
 * with a message before it or without one */
@container runs-pane (min-width: 480px) and (max-width: 767px) {
  .r-main .r-match {
    margin-left: auto;
  }
}
/* ══ the floor: the pointer's, at any width. After the narrow pane's
 * rules, so the 44px boxes win over their heights */
@media (pointer: coarse) {
  .r-cmpcell,
  .r-expand {
    width: 44px;
  }
  .r-main,
  .r-attempt {
    min-height: 44px;
  }
}
@container runs-pane (max-width: 767px) {
  @media (pointer: coarse) {
    .r-row :deep(.tor-list-row-counts:has(.r-retrycount)) {
      align-self: start;
      justify-content: flex-start;
    }
    .r-retrycount {
      margin-top: 13px;
    }
  }
}
/* a pane of a 320 px phone: the counts take their own line under the
 * label, so the name, its chips and the run's id have the room */
@container runs-pane (max-width: 300px) {
  .r-row :deep(.tor-list-row-title) {
    grid-area: 1 / 3 / 2 / -1;
  }
  .r-row :deep(.tor-list-row-counts) {
    grid-area: 2 / 3 / 3 / -1;
    flex-direction: row;
    align-items: center;
    justify-content: flex-start;
    gap: var(--tor-space-2);
  }
  /* from the caret's column: the label's alone is narrower than a chip */
  .r-row :deep(.tor-list-row-meta) {
    grid-area: 3 / 2 / 4 / -1;
  }
  .r-row .r-retrycount,
  .r-row .r-dur {
    align-self: center;
    width: auto;
  }
}
/* on its own line the count's band needs its 13px under it too */
@container runs-pane (max-width: 300px) {
  @media (pointer: coarse) {
    .r-retrycount {
      margin-block: 13px;
    }
  }
}
</style>
