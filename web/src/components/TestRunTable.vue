<script setup lang="ts">
/**
 * TestRun table: semantic <table>, sortable headers, roving keyboard nav.
 * Rows are links to detail (click or Enter on the focused row);
 * grouped mode renders one aggregate row per group (group_by API).
 *
 * STABILITY TAGS (add-analytics-foundations §4): every row carries its
 * run's smart tags — new fails / flaky from the run counters, and the
 * duration-deviation chip against the median of the finished runs in
 * view. Glyph + label, never hue-only; the pure helpers live in the
 * plain <script> block below and are shared with TestRunsView's
 * grouped rows.
 */
import { computed, nextTick, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import type { TestRunGroup, TestRunItem } from '@/api/types'
import { humanDuration, passRatePct, relTime } from '@/lib/format'
import StatusLabel from './StatusLabel.vue'
import CounterBar from './CounterBar.vue'
import TorIcon from './TorIcon.vue'

const props = defineProps<{
  project: string
  items: TestRunItem[]
  groups?: TestRunGroup[] | null
  groupKeys?: string[]
  order: string
  total: number
  loadingMore: boolean
  /** LIVE-PATCH FLASH (ux-overhaul P2): the live store bumps a per-run
   *  sequence on every in-place progress patch — the counters cell keys
   *  on it and its flash animation replays (reduced-motion: none) */
  flashSeq?: Record<string, number>
}>()

const emit = defineEmits<{
  'update:order': [value: string]
  open: [id: string]
  'load-more': []
}>()

type SortKey = 'created' | 'start' | 'total' | 'verdict' | 'external_ref' | 'success_ratio'

const SORT_LABEL: Record<SortKey, string> = {
  created: 'Created',
  start: 'Started',
  total: 'Total',
  verdict: 'Verdict',
  external_ref: 'TestRun',
  success_ratio: 'Pass rate',
}

const currentSort = computed<{ key: string; dir: 'asc' | 'desc' } | null>(() => {
  const m = props.order.match(/^([a-z_]+):(asc|desc)$/)
  return m ? { key: m[1] as string, dir: m[2] as 'asc' | 'desc' } : null
})

function toggleSort(key: SortKey) {
  const cur = currentSort.value
  const next = cur?.key === key && cur.dir === 'desc' ? 'asc' : 'desc'
  emit('update:order', `${key}:${next}`)
}

function sortAria(key: SortKey): string {
  const cur = currentSort.value
  if (cur?.key !== key) return `${SORT_LABEL[key]}, activate to sort descending`
  return cur.dir === 'desc' ? `${SORT_LABEL[key]}, sorted descending` : `${SORT_LABEL[key]}, sorted ascending`
}

/** keyboard roving: ArrowUp/Down move focus between rows (DESIGN.md
 *  a11y: arrow-key tables), Enter/Space opens the testrun like a click */
function onRowKeydown(e: KeyboardEvent, id: string) {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    emit('open', id)
    return
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const next = focusedRow.value + (e.key === 'ArrowDown' ? 1 : -1)
    if (next >= 0 && next < props.items.length) {
      focusedRow.value = next
      void nextTick(() => rowEls.value[next]?.focus())
    }
  }
}

const focusedRow = ref(-1)
const rowEls = ref<HTMLTableRowElement[]>([])

function testrunRef(l: TestRunItem): string {
  return l.externalRef || l.title || l.id
}

/** identifier rendered ONCE: ref as the title line, with the human title
 *  as a secondary line only when it actually differs; tooltip carries the
 *  full pair so truncated cells stay complete (review P1: duplicated id). */
const hasDistinctTitle = (l: TestRunItem) =>
  !!(l.title && l.externalRef && l.title !== l.externalRef)

/** live lifecycle WITH an ended_at is normal (ended_at is the last
 *  result time, not "testrun over"); what IS inconsistent is a live testrun
 *  whose last activity is over an hour stale — the seeded 10316h bug.
 *  Surfaced as a quiet inline flag instead of trusting either half. */
const LIVE_STALE_MS = 3_600_000

function lifecycleInconsistent(l: TestRunItem): boolean {
  return l.lifecycle === 'live' && !!l.endedAt && Date.now() - l.endedAt > LIVE_STALE_MS
}

function duration(l: TestRunItem): string {
  if (!l.startedAt) return ''
  const end = l.endedAt ?? Date.now()
  return humanDuration(end - l.startedAt)
}

/** THE pass rate (shared passRatePct, ux-overhaul P1-3/P2): passed/
 *  total — the (passed+skipped) variant lived on here after the report
 *  surfaces were fixed; one definition everywhere */
function passRate(c: TestRunItem['counters']): string {
  const r = passRatePct(c)
  return r === null ? '—' : `${r}%`
}

function flashOf(id: string): number {
  return props.flashSeq?.[id] ?? 0
}

// ── stability tags (§4): the window median drives the slow chip ─────────
const median = computed(() => windowMedianMs(props.items))

const TAG_ICON: Record<StabilityTag['kind'], string> = {
  'new-fails': allureIcons.lineAlertsNew,
  flaky: allureIcons.lineIconBomb2,
  slow: allureIcons.lineTimeClockStopwatch,
}

function tagsOf(l: TestRunItem): StabilityTag[] {
  return stabilityTags(l, median.value ?? undefined)
}

const showLoadMore = computed(() => (props.groups ? props.groups.length < props.total : props.items.length < props.total))
</script>

<template>
  <div class="tablewrap">
    <table
      class="ltable"
      data-testid="testrun-table"
    >
      <thead>
        <tr v-if="!groups">
          <th
            scope="col"
            class="sortable"
            :aria-sort="currentSort?.key === 'verdict' ? (currentSort.dir === 'desc' ? 'descending' : 'ascending') : undefined"
          >
            <button
              type="button"
              :aria-label="sortAria('verdict')"
              @click="toggleSort('verdict')"
            >
              Verdict <TorIcon
                name="chevron-down"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            class="sortable"
            :aria-sort="currentSort?.key === 'external_ref' ? (currentSort.dir === 'desc' ? 'descending' : 'ascending') : undefined"
          >
            <button
              type="button"
              :aria-label="sortAria('external_ref')"
              @click="toggleSort('external_ref')"
            >
              TestRun <TorIcon
                name="chevron-down"
                :size="11"
              />
            </button>
          </th>
          <th scope="col">
            Lifecycle
          </th>
          <th
            scope="col"
            class="sortable"
            :aria-sort="currentSort?.key === 'start' ? (currentSort.dir === 'desc' ? 'descending' : 'ascending') : undefined"
          >
            <button
              type="button"
              :aria-label="sortAria('start')"
              @click="toggleSort('start')"
            >
              Started <TorIcon
                name="chevron-down"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            class="num"
          >
            Duration
          </th>
          <th
            scope="col"
            class="sortable"
            :aria-sort="currentSort?.key === 'total' ? (currentSort.dir === 'desc' ? 'descending' : 'ascending') : undefined"
          >
            <button
              type="button"
              :aria-label="sortAria('total')"
              @click="toggleSort('total')"
            >
              Counters <TorIcon
                name="chevron-down"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            class="sortable num"
            :aria-sort="currentSort?.key === 'success_ratio' ? (currentSort.dir === 'desc' ? 'descending' : 'ascending') : undefined"
          >
            <button
              type="button"
              :aria-label="sortAria('success_ratio')"
              @click="toggleSort('success_ratio')"
            >
              Pass <TorIcon
                name="chevron-down"
                :size="11"
              />
            </button>
          </th>
        </tr>
        <tr v-else>
          <th
            v-for="k in groupKeys"
            :key="k"
            scope="col"
          >
            {{ k }}
          </th>
          <th scope="col">
            Test runs
          </th>
          <th scope="col">
            Counters
          </th>
          <th
            scope="col"
            class="num"
          >
            Pass rate
          </th>
        </tr>
      </thead>
      <tbody v-if="groups">
        <tr
          v-for="(g, i) in groups"
          :key="i"
          class="grow"
          :class="{ focused: focusedRow === i }"
          tabindex="0"
        >
          <td
            v-for="k in groupKeys"
            :key="k"
            class="tor-mono groupkey"
          >
            {{ g.group[k] ?? '—' }}
          </td>
          <td class="tor-nums">
            {{ g.testruns }}
          </td>
          <td><CounterBar :counts="g.counters" /></td>
          <td class="tor-nums num">
            {{ g.successRatio === null || g.successRatio === undefined ? '—' : `${Math.round(g.successRatio * 100)}%` }}
          </td>
        </tr>
      </tbody>
      <tbody v-else>
        <tr
          v-for="(l, i) in items"
          :key="l.id"
          :ref="(el) => { if (el) rowEls[i] = el as HTMLTableRowElement }"
          class="row"
          :class="{ focused: focusedRow === i }"
          tabindex="0"
          :data-testrun="l.id"
          @click="emit('open', l.id)"
          @keydown="onRowKeydown($event, l.id)"
          @focus="focusedRow = i"
        >
          <td>
            <StatusLabel :status="l.verdict || 'unknown'" />
          </td>
          <td class="refcell">
            <div class="refstack">
              <RouterLink
                class="tor-mono ref"
                :to="{ name: 'testrun-report', params: { project: project, testrunId: l.id }, query: l.hidden ? { show: 'hidden' } : undefined }"
                :title="`${testrunRef(l)}${hasDistinctTitle(l) ? `\n${l.title}` : ''}`"
                @click.stop
              >{{ testrunRef(l) }}</RouterLink>
              <span
                v-if="hasDistinctTitle(l)"
                class="reftitle"
                :title="l.title"
              >{{ l.title }}</span>
            </div>
          </td>
          <td>
            <!-- LIFECYCLE NOISE (ux-overhaul P2): 'finished' is the resting
                 state: spelling it on every row was noise. Only the
                 EXCEPTIONS render: the live badge, stale/hidden flags, a
                 non-explicit finish reason — and the row's STABILITY TAGS
                 (new fails / flaky / duration deviation), the same
                 exceptions-first family (glyph + label, never hue-only). -->
            <span
              v-if="l.lifecycle === 'live'"
              class="lifecycle live"
            ><span
              class="tor-live-dot"
              aria-hidden="true"
            /> live</span>
            <span
              v-if="lifecycleInconsistent(l)"
              class="lifecycle-flag"
              title="lifecycle says live but an end time is recorded: data inconsistency"
            >ended?</span>
            <span
              v-if="l.hidden"
              class="lifecycle-flag hidden-flag"
              :title="`hidden by ${l.hiddenBy || 'unknown'}${l.hiddenReason ? `: ${l.hiddenReason}` : ''}${l.purge ? ': purge pending (GC after the grace window)' : ''}`"
            >{{ l.purge ? 'deleted†' : 'hidden' }}</span>
            <span
              v-else-if="l.finishReason && l.lifecycle !== 'live' && l.finishReason !== 'explicit'"
              class="lifecycle-flag"
              :title="`finished by ${l.finishReason}`"
            >{{ l.finishReason }}</span>
            <span
              v-for="t in tagsOf(l)"
              :key="t.kind"
              class="stag"
              :class="t.kind"
              :title="t.title"
              :data-testid="`stag-${t.kind}-${l.id}`"
            ><PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: TAG_ICON[t.kind], size: 'xs' }"
            /><span class="stag-label tor-nums">{{ t.label }}</span></span>
          </td>
          <td class="muted tor-nums">
            {{ l.startedAt ? relTime(l.startedAt) : relTime(l.createdAt) }}
          </td>
          <td class="muted tor-mono num">
            {{ duration(l) }}
          </td>
          <td class="countercell">
            <CounterBar
              :counts="l.counters"
              compact
              bar-width="90px"
              :flash="flashOf(l.id)"
            />
          </td>
          <td
            class="tor-nums num"
            :class="{ ok: l.counters.total > 0 && !l.counters.failed && !l.counters.broken }"
          >
            {{ passRate(l.counters) }}
          </td>
        </tr>
      </tbody>
    </table>
    <div
      v-if="!groups && showLoadMore"
      class="more"
    >
      <button
        class="more-btn"
        type="button"
        :disabled="loadingMore"
        @click="emit('load-more')"
      >
        {{ loadingMore ? 'Loading…' : `Load more (${items.length} of ${total})` }}
      </button>
    </div>
  </div>
</template>

<script lang="ts">
/**
 * STABILITY TAG HELPERS (add-analytics-foundations §4, task: stability
 * badges + smart tags in the run grid) — pure functions exported for
 * BOTH run-grid surfaces: this table's rows and TestRunsView's grouped
 * rows. The plain script block shares this module's scope with the
 * setup block above (one SFC module), so setup references the helpers
 * directly and other components import the named exports.
 *
 * Data honesty: new-fails and flaky come from the run's OWN counters
 * (snapshot columns, server-owned); the duration-deviation chip is a
 * WINDOW DERIVATION — the median is computed from the finished runs
 * currently in view (this page/group cache), never a server claim, and
 * the chip's title says so. Thresholds: ≥2× the median AND ≥1 minute
 * over it (a 4s-vs-2s jitter is noise, not a signal); no median below
 * 5 finished samples (too little history to judge).
 */
export type StabilityKind = 'new-fails' | 'flaky' | 'slow'

export interface StabilityTag {
  kind: StabilityKind
  /** the chip's visible text (the glyph is the concept; the label carries it) */
  label: string
  /** the full story for the tooltip / title attribute */
  title: string
}

/** a finished run's duration, or null (live runs / missing timestamps
 *  never enter the median) */
export function finishedDurationMs(l: {
  lifecycle?: string
  startedAt?: number
  endedAt?: number
}): number | null {
  if (!l.startedAt || !l.endedAt) return null
  const d = l.endedAt - l.startedAt
  return d > 0 ? d : null
}

/** the run's duration AS IT STANDS (a live run's elapsed so far counts —
 *  a run already past the deviation threshold is signal while running) */
export function currentDurationMs(
  l: { startedAt?: number; endedAt?: number },
  now = Date.now(),
): number | null {
  if (!l.startedAt) return null
  const end = l.endedAt ?? now
  const d = end - l.startedAt
  return d > 0 ? d : null
}

export interface DurationWindow {
  median: number
  samples: number
}

export const MEDIAN_MIN_SAMPLES = 5
export const SLOW_FACTOR = 2
export const SLOW_MIN_GAP_MS = 60_000

/** the median finished duration of the loaded window; null below the
 *  sample floor (the slow chip honestly does not render) */
export function windowMedianMs(items: Array<{ lifecycle?: string; startedAt?: number; endedAt?: number }>): DurationWindow | null {
  const durs = items
    .map(finishedDurationMs)
    .filter((d): d is number => d != null)
    .sort((a, b) => a - b)
  if (durs.length < MEDIAN_MIN_SAMPLES) return null
  const mid = Math.floor(durs.length / 2)
  const median = durs.length % 2 ? durs[mid]! : Math.round((durs[mid - 1]! + durs[mid]!) / 2)
  return { median, samples: durs.length }
}

/** one run's smart tags: new fails (action signal) → flaky (instability)
 *  → slow (duration deviation), ordered by what asks for a look first. */
export function stabilityTags(
  l: {
    lifecycle?: string
    startedAt?: number
    endedAt?: number
    counters?: { newFails?: number; flaky?: number }
  },
  win?: DurationWindow,
): StabilityTag[] {
  const tags: StabilityTag[] = []
  const c = l.counters
  const nf = c?.newFails ?? 0
  if (nf > 0) {
    tags.push({
      kind: 'new-fails',
      label: `new ${nf}`,
      title: `${nf} failure${nf === 1 ? '' : 's'} with no open-defect link at finish (the triage signal)`,
    })
  }
  const fl = c?.flaky ?? 0
  if (fl > 0) {
    tags.push({
      kind: 'flaky',
      label: `flaky ${fl}`,
      title: `${fl} case${fl === 1 ? '' : 's'} whose retries disagreed within this run`,
    })
  }
  if (win && win.median > 0) {
    const d = currentDurationMs(l)
    if (d != null && d >= win.median * SLOW_FACTOR && d - win.median >= SLOW_MIN_GAP_MS) {
      const x = (d / win.median).toFixed(1)
      const live = l.lifecycle === 'live'
      tags.push({
        kind: 'slow',
        label: `×${x}`,
        title: `${live ? 'still running at' : 'ran'} ${x}× the median duration of the ${win.samples} finished runs in view (median ${Math.round(win.median / 1000)}s)`,
      })
    }
  }
  return tags
}
</script>

<style scoped>
.tablewrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  /* QA5: narrow viewports scroll the table horizontally instead of
   * clipping columns (white-space: nowrap cells need the room). */
  overflow-x: auto;
  background: var(--color-bg-primary);
  /* the list pane lifts off the canvas gutter (DESIGN.md v2 elevation) */
  box-shadow: var(--tor-shadow-sm);
}
.ltable {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  /* recessed strip inside the pane (the canvas step of the ramp) */
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
th button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  font: inherit;
  color: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
  padding: 0;
  border-radius: 3px;
}
th button:hover {
  color: var(--color-text-primary);
}
td {
  padding: 6px 12px;
  /* min-height hint, NOT a cap: as a real table-cell the row still grows
   * to fit its tallest content (review P1 — a flex td lost that and
   * clipped the two-line testrun cell; the flex lives on .refstack now). */
  height: var(--tor-row-height);
  border-bottom: 1px solid var(--color-border-subtle);
  white-space: nowrap;
  vertical-align: middle;
}
tbody tr:last-child td {
  border-bottom: 0;
}
.row {
  cursor: pointer;
}
.row:hover,
.grow:hover {
  background: var(--color-row-bg-hover);
}
.row.focused:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
  background: var(--color-row-bg-hover);
}
.refcell {
  max-width: 320px;
  padding-top: 4px;
  padding-bottom: 4px;
}
.refstack {
  display: flex;
  flex-direction: column;
  gap: 0;
  min-width: 0;
}
.ref {
  color: var(--color-text-primary);
  text-decoration: none;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ref:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
.reftitle {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
}
.muted {
  color: var(--color-text-muted);
  font-variant-numeric: tabular-nums;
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
.lifecycle-flag {
  margin-left: 6px;
  padding: 0 6px;
  border: 1px solid var(--color-status-failed-border);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-status-failed-text);
}
.hidden-flag {
  border-color: var(--color-border, currentColor);
  color: var(--color-text-secondary);
  cursor: help;
}
/* STABILITY TAGS (§4): glyph + label chips in the lifecycle cell —
 * new fails read the failed family (they ARE failures needing triage),
 * flaky the amber unstable family, slow stays NEUTRAL (a duration
 * observation is data, not a verdict — never a status hue). */
.stag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-left: 6px;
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
.num {
  text-align: right;
}
td.num.ok {
  color: var(--color-status-passed-text);
}
.groupkey {
  color: var(--color-text-primary);
}
.more {
  display: flex;
  justify-content: center;
  padding: var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
}
.more-btn {
  padding: 5px 16px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.more-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.more-btn:disabled {
  opacity: 0.6;
  cursor: default;
}
</style>
