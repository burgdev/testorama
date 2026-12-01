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
 *
 * THE PAGE ANATOMY (add-ui-page-anatomy, lane A1; design 2): the run
 * rows are `TorListRow as="tr"` (L30), the cells the host's own through
 * the primitive's default slot; the triage chips ride runs/RunTriage.vue
 * (the flat table's own family). EVERY CELL IS A TABLE CELL (the second
 * fix round's P1-A): two adjacent `td`s styled `display: flex` stop
 * being cells, and the browser's table fixup wraps them into ONE
 * anonymous cell (the triage chips stacked under the ref in the first
 * column, every value after one column left, the rows 68 against the
 * flat table's 45). The identity and triage cells keep `table-cell` and
 * lay their content out through an INNER wrapper; the identity cell
 * reads the flat table's refcell rhythm (4px vertical), so a run row is
 * the flat table's height. BELOW 1024 (D4, R-U6) the grid becomes
 * a `<ul>` of two-line rows: each group a two-line `TorListRow` (the
 * group as the title, its run count and scope as the meta, the toggle
 * leading the title), its runs the shared two-line RunListRow, the notes
 * plain list items AT THE REF'S X (the widest-verdict sizer under each
 * note, the same fixed size the rows' status part takes:
 * runs/widestVerdict.ts). Under latest-per-group the group header's
 * second line is the recency ALONE ("last run …"): the newest run's
 * counters and rate are the row beneath, never repeated above it (the
 * opus UI review's P2). The group's value reads as the palette's word
 * where the dimension is the verdict ("no results", never the raw key).
 * Never a sideways-scrolled table (a plain table, not
 * virtualized: no window to keep; bounded by top N). A run row OPENS ITS
 * REPORT like the flat list's (the opus UI review's P1-6: a click on the
 * row body, Enter or Space on the focused row): the grouped list emits
 * `open` and the view routes, as it does for the flat table.
 */
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import type { TestRunGroup, TestRunItem } from '@/api/types'
import { EMPTY_VALUE, humanDuration, passRatePct, relTime } from '@/lib/format'

import { groupSummary } from '@/lib/groupDims'
import type { DurationWindow } from '@/lib/runStability'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { statusLabel } from '@/styles/statusPalette'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import RunTriage from '@/components/runs/RunTriage.vue'
import RunListRow from '@/components/runs/RunListRow.vue'
import { shortId } from '@/lib/entityId'
import { pluralize } from '@/lib/plural'
import { WIDEST_VERDICT } from './widestVerdict'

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

const emit = defineEmits<{ toggle: [g: TestRunGroup]; retry: [g: TestRunGroup]; open: [id: string] }>()

const { projectParams } = useSpaceNav()
/** the tier (L8): wide (1024 and up) renders the grid; below it the
 *  two-line rows */
const { wide } = useViewport()

/** the narrow group header's recipe: the toggle and the group on the
 *  first line with its run count, the summary numbers on the second */
const GROUP_LINES = [['title', 'meta'], ['counts']] as const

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

/** the group's header value for display: the palette's word where the
 *  dimension is the verdict (the row beneath reads "no results", never
 *  the raw key), the value itself otherwise; a missing value reads as no
 *  value. The KEY (data-group, aria-controls, the test ids) stays raw */
function groupLabel(g: TestRunGroup): string {
  const v = groupValue(g)
  if (!v) return 'no value'
  return props.groupBy === 'verdict' ? statusLabel(v) : v
}

function runTo(l: TestRunItem) {
  return {
    name: 'testrun-report',
    params: { ...projectParams(props.project), testrunId: l.id },
    query: l.hidden ? { show: 'hidden' } : undefined,
  }
}

/** the group's run count through the one helper ("1 test run", "2 test
 *  runs"), the headers' count law */
function runCount(n: number): string {
  return pluralize(n, 'test run')
}

/** a run row opens like the flat list's: Enter or Space on the focused
 *  row (the flat table's own roving handler does the same); the click
 *  rides the row's own `open` */
function onRunKeydown(e: KeyboardEvent, l: TestRunItem) {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    emit('open', l.id)
  }
}

const showTopNote = computed(() => props.groups.length < props.total)
</script>

<template>
  <div
    class="gtable"
    data-testid="grouped-runs"
  >
    <!-- ── THE WIDE TIER (1024 and up): the semantic grid ──────────── -->
    <table
      v-if="wide"
      class="gtable-inner"
    >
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
            Test run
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
                :size="12"
              />
              <span class="tor-sr">{{ expanded.has(groupKey(g)) ? 'Collapse' : 'Expand' }} {{ groupLabel(g) }}</span>
            </button>
          </td>
          <td class="gid">
            <span class="gval tor-mono">{{ groupLabel(g) }}</span>
            <span class="gcount tor-nums">{{ runCount(g.testruns) }}</span>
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
                  no test runs match in this group
                </p>
              </td>
            </tr>
            <TorListRow
              v-for="l in visibleRows(g)!"
              :key="l.id"
              as="tr"
              class="grow"
              :data-testrun="l.id"
            >
              <td class="gexp" />
              <!-- EVERY CELL IS A TABLE CELL (P1-A): the flex layout lives on
                   the INNER wrapper; a td styled display: flex is no cell,
                   and two adjacent ones are wrapped into one anonymous cell
                   (the browser's table fixup) -->
              <td class="idcell">
                <span class="idcell-in">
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
                </span>
              </td>
              <!-- TRIAGE: the fixed badge slot — exceptions only
                   ('finished' is the resting state), the flat table's
                   own family (runs/RunTriage.vue); the INNER wrapper
                   wraps, the cell never moves, columns never shift -->
              <td class="triage">
                <span class="triage-in">
                  <RunTriage
                    :run="l"
                    :window="medianWindow"
                  />
                </span>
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
            </TorListRow>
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

    <!-- ── BELOW 1024 (D4, R-U6): the two-line rows, group by group ────
         The <ul> is an inline-size container (a row's second line caps
         itself at the row's width, RunListRow); each group a two-line
         TorListRow whose title leads with the toggle, its runs the
         shared RunListRow, the notes plain list items. -->
    <ul
      v-else
      class="grows"
      data-testid="grouped-rows"
    >
      <template
        v-for="g in groups"
        :key="groupKey(g) || '(no value)'"
      >
        <TorListRow
          as="li"
          separated
          class="ghead-li"
          :class="{ open: latest || expanded.has(groupKey(g)) }"
          :lines="GROUP_LINES"
          :data-group="groupKey(g)"
          :data-testid="`group-${groupKey(g)}`"
        >
          <template #title>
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
                :size="12"
              />
              <span class="tor-sr">{{ expanded.has(groupKey(g)) ? 'Collapse' : 'Expand' }} {{ groupLabel(g) }}</span>
            </button>
            <span class="gval tor-mono">{{ groupLabel(g) }}</span>
            <span
              v-if="summary(g).scope === 'latest'"
              class="gscope"
            >latest</span>
          </template>
          <template #meta>
            {{ runCount(g.testruns) }}
          </template>
          <template #counts>
            <!-- under latest-per-group the second line is the recency
                 ALONE (the opus UI review's P2): the newest run's
                 counters and rate are the row beneath, never repeated
                 above it; the aggregate rides until the rows land -->
            <span
              v-if="summary(g).scope === 'latest'"
              class="glast tor-nums"
            >last run {{ summary(g).lastStart ? relTime(summary(g).lastStart) : EMPTY_VALUE }}</span>
            <template v-else>
              <TorCounterBar :counts="summary(g).counters" />
              <span
                class="tor-nums grate"
                data-testid="group-rate"
              >{{ rateOf(summary(g)) }}</span>
            </template>
          </template>
        </TorListRow>
        <template v-if="latest || expanded.has(groupKey(g))">
          <li
            v-if="loading[groupKey(g)] && visibleRows(g) === null"
            class="gnote-li"
          >
            <span
              class="gnote-fit"
              aria-hidden="true"
            ><TorStatusLabel :status="WIDEST_VERDICT" /></span>
            <p class="gnote">
              loading runs…
            </p>
          </li>
          <template v-else-if="visibleRows(g) !== null">
            <li
              v-if="!visibleRows(g)!.length"
              class="gnote-li"
            >
              <span
                class="gnote-fit"
                aria-hidden="true"
              ><TorStatusLabel :status="WIDEST_VERDICT" /></span>
              <p class="gnote">
                no test runs match in this group
              </p>
            </li>
            <RunListRow
              v-for="l in visibleRows(g)!"
              :key="l.id"
              :run="l"
              :project="project"
              :window="medianWindow"
              class="grow"
              @open="(id) => emit('open', id)"
              @keydown="onRunKeydown($event, l)"
            />
            <li
              v-if="latest && !expanded.has(groupKey(g)) && g.testruns > 1"
              class="gnote-li more"
            >
              <span
                class="gnote-fit"
                aria-hidden="true"
              ><TorStatusLabel :status="WIDEST_VERDICT" /></span>
              <p class="gnote">
                <button
                  type="button"
                  class="tor-verb"
                  data-testid="group-show-all"
                  @click="emit('toggle', g)"
                >
                  Show all {{ g.testruns }} in this group
                </button>
              </p>
            </li>
          </template>
          <li
            v-else-if="failed.has(groupKey(g))"
            class="gnote-li"
          >
            <span
              class="gnote-fit"
              aria-hidden="true"
            ><TorStatusLabel :status="WIDEST_VERDICT" /></span>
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
          </li>
        </template>
      </template>
    </ul>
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
/* EVERY CELL IS A TABLE CELL (the second fix round's P1-A): the td
 * carries the column's size and the flat table's refcell rhythm (4px
 * vertical: the two-line identity makes the row the flat table's 45);
 * the flex layout is the INNER wrapper's. A td styled display: flex is
 * no table cell: the browser's fixup wrapped it and its flex neighbour
 * into ONE anonymous cell */
.idcell {
  min-width: 200px;
  max-width: 340px;
  padding-top: 4px;
  padding-bottom: 4px;
}
.idcell-in {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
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
}
.triage-in {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  flex-wrap: wrap;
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

/* ── BELOW 1024 (D4, R-U6): the two-line rows ──────────────────────────
 * The pane keeps its border, radius and shadow; the <ul> is an
 * inline-size container (RunListRow's second line caps itself at the
 * row's width and wraps). The group header row reads as the table's:
 * the raised surface, the toggle leading the group's value, the scope
 * chip after it; an open group's header loses its bottom hairline to
 * its first run. The notes are plain list items at the table's rhythm. */
.grows {
  container-type: inline-size;
  list-style: none;
  margin: 0;
  padding: 0;
  background: var(--color-bg-primary);
}
.ghead-li {
  background: var(--color-bg-raised);
  border-top: 2px solid var(--color-border-subtle);
}
.ghead-li:first-child {
  border-top: 0;
}
.ghead-li .gval {
  font-weight: 600;
  color: var(--color-text-primary);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ghead-li .ghead-toggle {
  flex: none;
}
.ghead-li.open + .tor-list-row,
.ghead-li.open + .gnote-li {
  border-top: 0;
}
.ghead-li .glast {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the notes START AT THE REF'S X (the opus UI review's P2: "Show all N
 * in this group" matched neither the status x nor the ref x): the
 * widest-verdict label laid invisibly under the note is the SAME sizer
 * the rows' status part takes (runs/widestVerdict.ts), so the note's
 * text begins where every ref begins, by construction */
.gnote-li {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  padding: 6px var(--tor-space-3) 6px var(--tor-space-2);
}
.gnote-li .gnote-fit {
  flex: none;
  visibility: hidden;
}
.gnote-li .gnote {
  padding: 0;
}
.gnote-li.more {
  padding-bottom: 10px;
}
</style>
