<script setup lang="ts">
/**
 * TestRunGroupedList (overhaul-grouping task 2): the grouped view as a
 * REAL GRID — the 2nd image's defects answered one by one:
 *
 *  - THE GROUP SUMMARY LIVES ON THE ROW COLUMNS: one semantic <table>
 *    whose group-header row occupies the same columns as its run rows
 *    (the old flex header floated mid-left, aligned with nothing).
 *  - LABELED COLUMNS: the pane carries a header row (TestRun, Triage,
 *    Started, Duration, Run totals, Pass) — the numbers are named.
 *  - FIXED BADGE SLOTS: badges (stability tags, live, hidden) live in
 *    the Triage CELL — a table cell can never shift another column
 *    (the old inline chips re-flowed every number).
 *  - THE DEAD SPACE IS FILLED: the identity cell carries the ref, its
 *    human title, and the group value + run count + latest-run recency
 *    on group rows; nothing floats loose over empty canvas.
 *  - THE SUBTITLE COUNTS RUNS (the view owns that copy); THE SUMS
 *    RECONCILE: the group's counters are the server's SUMS and its
 *    rate is passed/total OF THOSE SUMS (groupRatePct — the wire's
 *    successRatio is a per-run average that can contradict its own
 *    counts, the measured 12-vs-120 and 92% defects).
 *
 * Latest-per-group (task 4): the group summary describes the SELECTED
 * run — the newest row's counters, rate and start — with the honest
 * "latest" scope label; the aggregate stays for the all-runs mode.
 */
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import type { TestRunGroup, TestRunItem } from '@/api/types'
import { EMPTY_VALUE, humanDuration, passRatePct, relTime } from '@/lib/format'

import { groupSummary } from '@/lib/groupDims'
import { stabilityTags, type DurationWindow, type StabilityTag } from '@/lib/runStability'
import { useSpaceNav } from '@/lib/spaceNav'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  groups: TestRunGroup[]
  /** the dimension key (single-key grouping only) */
  groupBy: string
  /** latest-per-group mode: every group keeps its newest row open */
  latest: boolean
  expanded: Set<string>
  /** the loaded rows cache, keyed by group value (the view owns fetching) */
  rows: Record<string, TestRunItem[]>
  loading: Record<string, boolean>
  failed: Set<string>
  /** the duration window for the slow tag (the view computes it over
   *  every finished run loaded in view) */
  medianWindow?: DurationWindow
  /** total groups server-side (the top-N footer's honesty) */
  total: number
}>()

const emit = defineEmits<{ toggle: [g: TestRunGroup]; retry: [g: TestRunGroup] }>()

const { projectParams } = useSpaceNav()

/** the group's header value for display (missing value reads as no value) */
function groupValue(g: TestRunGroup): string {
  return g.group[props.groupBy] ?? ''
}
function groupKey(g: TestRunGroup): string {
  return groupValue(g)
}

/** rows to render for one group: null = NOT LOADED (groups past the
 *  eager cap — no empty state, activation loads); latest mode keeps
 *  exactly the newest row until the group is expanded */
function visibleRows(g: TestRunGroup): TestRunItem[] | null {
  const key = groupKey(g)
  if (!(key in props.rows)) return null
  const rows = props.rows[key] ?? []
  if (props.latest && !props.expanded.has(key)) return rows.slice(0, 1)
  return rows
}

/** the summary model for one group header (the reconciling numbers) */
function summary(g: TestRunGroup) {
  return groupSummary(g, props.rows[groupKey(g)] ?? null, props.latest)
}

function rateOf(summary: { rate: number | null }): string {
  return summary.rate === null ? EMPTY_VALUE : `${summary.rate}%`
}

/** a run row's identity: ref as the title line, the human title as a
 *  secondary line only when it differs; the full pair rides the title.
 *  THE FALLBACK IS shortId (S5, §3.7.3): a raw 26-char ULID is never
 *  the resting label — the tooltip carries the FULL id (rule 9) */
function runRef(l: TestRunItem): string {
  return l.externalRef || l.title || shortId('run', l.id)
}
function runTitle(l: TestRunItem): string {
  return l.externalRef || l.title || l.id
}
function hasDistinctTitle(l: TestRunItem): boolean {
  return !!(l.title && l.externalRef && l.title !== l.externalRef)
}

function duration(l: TestRunItem): string {
  if (!l.startedAt) return ''
  const end = l.uploading || !l.endedAt ? Date.now() : l.endedAt
  return humanDuration(end - l.startedAt)
}

const TAG_ICON: Record<StabilityTag['kind'], string> = {
  'new-fails': allureIcons.lineAlertsNew,
  flaky: allureIcons.lineIconBomb2,
  slow: allureIcons.lineTimeClockStopwatch,
}
function tagsOf(l: TestRunItem): StabilityTag[] {
  return stabilityTags(l, props.medianWindow)
}

function runTo(l: TestRunItem) {
  return {
    name: 'testrun-report',
    params: { ...projectParams(props.project), testrunId: l.id },
    query: l.hidden ? { show: 'hidden' } : undefined,
  }
}

const showTopNote = computed(() => props.groups.length < props.total)
</script>

<template>
  <div
    class="gtable"
    data-testid="grouped-runs"
  >
    <table class="gtable-inner">
      <colgroup>
        <col class="col-exp">
        <col class="col-id">
        <col class="col-triage">
        <col class="col-start">
        <col class="col-dur">
        <col class="col-totals">
        <col class="col-rate">
      </colgroup>
      <thead>
        <tr>
          <th scope="col">
            <span class="tor-sr">Expand the group</span>
          </th>
          <th scope="col">
            TestRun
          </th>
          <th scope="col">
            Triage
          </th>
          <th scope="col">
            Started
          </th>
          <th scope="col">
            Duration
          </th>
          <th scope="col">
            Run totals
          </th>
          <th
            scope="col"
            class="num"
          >
            Pass
          </th>
        </tr>
      </thead>
      <tbody
        v-for="g in groups"
        :key="groupKey(g) || '(no value)'"
        class="gsection"
        :data-group="groupKey(g)"
      >
        <!-- the group header: ON the row columns (the alignment fix) -->
        <tr class="ghead">
          <td class="gexp">
            <button
              class="ghead-toggle"
              type="button"
              :aria-expanded="expanded.has(groupKey(g))"
              :aria-controls="`grows-${groupKey(g)}`"
              :data-testid="`group-toggle-${groupKey(g)}`"
              @click="emit('toggle', g)"
            >
              <TorIcon
                :name="expanded.has(groupKey(g)) ? 'chevron-down' : 'chevron-right'"
                :size="13"
              />
              <span class="tor-sr">{{ expanded.has(groupKey(g)) ? 'Collapse' : 'Expand' }} {{ groupValue(g) || 'no value' }}</span>
            </button>
          </td>
          <td class="gid">
            <span class="gval tor-mono">{{ groupValue(g) || 'no value' }}</span>
            <span class="gcount tor-nums">{{ g.testruns }} test run{{ g.testruns === 1 ? '' : 's' }}</span>
            <span
              v-if="summary(g).scope === 'latest'"
              class="gscope"
            >latest</span>
          </td>
          <td class="gtriage">
            <span
              v-if="summary(g).scope === 'latest' && summary(g).lastStart"
              class="glast tor-nums"
            >last run {{ relTime(summary(g).lastStart!) }}</span>
          </td>
          <td class="muted tor-nums">
            {{ summary(g).scope === 'latest' && summary(g).lastStart ? relTime(summary(g).lastStart!) : EMPTY_VALUE }}
          </td>
          <td class="muted">
            {{ EMPTY_VALUE }}
          </td>
          <td class="gtotals">
            <TorCounterBar :counts="summary(g).counters" />
          </td>
          <td
            class="tor-nums num grate"
            data-testid="group-rate"
          >
            {{ rateOf(summary(g)) }}
          </td>
        </tr>
        <!-- the group's runs (open under latest mode or once expanded) -->
        <template v-if="latest || expanded.has(groupKey(g))">
          <tr
            v-if="loading[groupKey(g)] && visibleRows(g) === null"
            class="gnote-row"
          >
            <td colspan="7">
              <p class="gnote">
                loading runs…
              </p>
            </td>
          </tr>
          <!-- not loaded (groups past the eager cap): NOTHING — an empty
               state here would lie (the header count is the truth) -->
          <template v-else-if="visibleRows(g) !== null">
            <tr
              v-if="!visibleRows(g)!.length"
              class="gnote-row"
            >
              <td colspan="7">
                <p class="gnote">
                  no testruns match in this group
                </p>
              </td>
            </tr>
            <tr
              v-for="l in visibleRows(g)!"
              :key="l.id"
              class="grow"
              :data-testrun="l.id"
            >
              <td class="gexp" />
              <td class="idcell">
                <TorStatusLabel :status="l.verdict || 'unknown'" />
                <span class="idstack">
                  <RouterLink
                    class="tor-mono ref"
                    :to="runTo(l)"
                    :title="`${runTitle(l)}${hasDistinctTitle(l) ? `\n${l.title}` : ''}`"
                  >{{ runRef(l) }}</RouterLink>
                  <span
                    v-if="hasDistinctTitle(l)"
                    class="reftitle"
                    :title="l.title"
                  >{{ l.title }}</span>
                </span>
              </td>
              <!-- TRIAGE: the fixed badge slot — exceptions only
                   ('finished' is the resting state), the same family as
                   the flat table; the cell wraps, columns never shift -->
              <td class="triage">
                <span
                  v-if="l.lifecycle === 'live'"
                  class="lifecycle live"
                ><span
                  class="tor-live-dot"
                  aria-hidden="true"
                /> {{ l.uploading ? 'uploading' : 'live' }}</span>
                <span
                  v-if="l.hidden"
                  class="flag"
                  :title="`hidden by ${l.hiddenBy || 'unknown'}${l.hiddenReason ? `: ${l.hiddenReason}` : ''}`"
                >{{ l.purge ? 'deleted†' : 'hidden' }}</span>
                <span
                  v-else-if="l.finishReason && l.lifecycle !== 'live' && l.finishReason !== 'explicit'"
                  class="flag quiet"
                  :title="`finished by ${l.finishReason}`"
                >{{ l.finishReason }}</span>
                <span
                  v-for="t in tagsOf(l)"
                  :key="t.kind"
                  class="stag"
                  :class="t.kind"
                  :title="t.title"
                  :data-testid="`gstag-${t.kind}-${l.id}`"
                ><PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: TAG_ICON[t.kind], size: 'xs' }"
                /><span class="stag-label tor-nums">{{ t.label }}</span></span>
              </td>
              <td class="muted tor-nums">
                {{ l.startedAt ? relTime(l.startedAt) : relTime(l.createdAt) }}
              </td>
              <td class="muted tor-mono num">
                {{ duration(l) || EMPTY_VALUE }}
              </td>
              <td class="countercell">
                <TorCounterBar :counts="l.counters" />
              </td>
              <td
                class="tor-nums num"
                :class="{ ok: l.counters.total > 0 && !l.counters.failed && !l.counters.broken }"
              >
                {{ passRatePct(l.counters) === null ? EMPTY_VALUE : `${passRatePct(l.counters)}%` }}
              </td>
            </tr>
            <tr
              v-if="latest && !expanded.has(groupKey(g)) && g.testruns > 1"
              class="gnote-row"
            >
              <td colspan="7">
                <p class="gnote more">
                  <button
                    type="button"
                    class="tor-verb"
                    data-testid="group-show-all"
                    @click="emit('toggle', g)"
                  >
                    Show all {{ g.testruns }} in this group
                  </button>
                </p>
              </td>
            </tr>
          </template>
          <tr
            v-else-if="failed.has(groupKey(g))"
            class="gnote-row"
          >
            <td colspan="7">
              <p
                class="gnote"
                data-testid="group-load-failed"
              >
                could not load this group's runs
                <button
                  type="button"
                  class="tor-verb"
                  @click="emit('retry', g)"
                >
                  Retry
                </button>
              </p>
            </td>
          </tr>
        </template>
      </tbody>
    </table>
    <p
      v-if="showTopNote"
      class="gnote topnote"
    >
      Showing the top {{ groups.length }} of {{ total }} groups (raise the ?top= parameter for more).
    </p>
  </div>
</template>

<style scoped>
/* the pane: the flat table's chrome (one table vocabulary) */
.gtable {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
  overflow: hidden;
}
.gtable-inner {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
/* the column lattice: shared by group headers AND run rows (the
 * alignment fix — table columns align by construction) */
.col-exp {
  width: 34px;
}
.col-start {
  width: 96px;
}
.col-dur {
  width: 72px;
}
.col-rate {
  width: 56px;
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
th.num {
  text-align: right;
}
td {
  padding: 6px 12px;
  height: var(--tor-row-height);
  border-bottom: 1px solid var(--color-border-subtle);
  white-space: nowrap;
  vertical-align: middle;
}
.num {
  text-align: right;
}
.muted {
  color: var(--color-text-muted);
  font-variant-numeric: tabular-nums;
}

/* ── the group header row: the summary ON the columns ── */
.ghead td {
  background: var(--color-bg-raised);
  padding-top: 7px;
  padding-bottom: 7px;
}
.gsection {
  /* the section's own boundary (rows keep the hairline rhythm) */
  border-top: 2px solid var(--color-border-subtle);
}
.gsection:first-of-type {
  border-top: 0;
}
.ghead-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.ghead-toggle:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.gid {
  min-width: 200px;
  max-width: 340px;
}
.gval {
  font-weight: 600;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
}
.gcount {
  margin-left: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the scope label: WHICH runs the summary describes (honesty for the
 * latest-per-group statistics) */
.gscope {
  margin-left: var(--tor-space-1);
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.gtriage .glast {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.gtotals :deep(.counterbar),
.gtotals .counters {
  max-width: 320px;
}
.grate {
  font-weight: 600;
  color: var(--color-text-primary);
}

/* ── the run rows ── */
.grow:hover {
  background: var(--color-row-bg-hover);
}
.grow .ref {
  color: var(--color-text-primary);
  text-decoration: none;
}
.grow .ref:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
.idcell {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 200px;
  max-width: 340px;
}
.idstack {
  display: flex;
  flex-direction: column;
  gap: 0;
  min-width: 0;
}
.idstack .ref {
  overflow: hidden;
  text-overflow: ellipsis;
}
.reftitle {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
}
.triage {
  min-width: 140px;
  max-width: 260px;
  white-space: normal;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.lifecycle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-text-secondary);
}
.lifecycle.live {
  color: var(--tor-live-pulse);
  font-weight: 500;
}
.flag {
  padding: 0 6px;
  border: 1px solid var(--color-status-failed-border);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-status-failed-text);
}
.flag.quiet {
  border-color: var(--color-border-default);
  color: var(--color-text-secondary);
}
/* stability tags: the flat table's chip family, inside the FIXED slot */
.stag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.stag :deep(svg) {
  display: inline-flex;
  flex: none;
}
.stag-label {
  line-height: 1;
}
.stag.flaky {
  border-color: var(--tor-status-unstable-border);
  background: var(--tor-status-unstable-bg-subtle);
  color: var(--tor-status-unstable-text);
}
.stag.new-fails {
  border-color: var(--color-status-failed-border);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
td.countercell :deep(.counters) {
  max-width: 260px;
}
td.num.ok {
  color: var(--color-status-passed-text);
}

/* the notes: full-width rows of the same table (never floating) */
.gnote-row td {
  padding: 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.gsection tr:last-child td {
  border-bottom: 0;
}
.gnote {
  margin: 0;
  padding: 6px 12px 6px 46px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.gnote.more {
  padding-bottom: 10px;
}
.topnote {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
}

/* ── narrow (Block 0 §2.4): the 2-line fold — identity + badges wrap,
 * the numeric columns keep their slots (the table itself scrolls in
 * the pane at the tiers below) ── */
@media (max-width: 1023px) {
  .gtable {
    overflow-x: auto;
  }
}
</style>
