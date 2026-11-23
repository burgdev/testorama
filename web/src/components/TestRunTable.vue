<script setup lang="ts">
/**
 * TestRun table: semantic <table>, sortable headers, roving keyboard nav.
 * Rows are links to detail (click or Enter on the focused row);
 * grouped mode renders one aggregate row per group (group_by API).
 *
 * STABILITY TAGS (add-analytics-foundations §4): every row carries its
 * run's smart tags — new fails / flaky from the run counters, and the
 * duration-deviation chip against the median of the finished runs in
 * view. Glyph + label, never hue-only; the pure helpers live in
 * @/lib/runStability (re-exported below for existing importers).
 */
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useSpaceNav } from '@/lib/spaceNav'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import type { TestRunGroup, TestRunItem } from '@/api/types'
import { EMPTY_VALUE, humanDuration, passRatePct, relTime } from '@/lib/format'

import { stabilityTags, windowMedianMs, type StabilityTag } from '@/lib/runStability'
import { useVirtualList, isTailAppend } from '@/lib/virtualList'
import { useScrollFades } from '@/composables/useScrollFades'
import { useStickyColumns } from '@/composables/useStickyColumns'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  items: TestRunItem[]
  groups?: TestRunGroup[] | null
  groupKeys?: string[]
  order: string
  total: number
  /** the append walk is still pulling pages (the honest in-table note) */
  walking?: boolean
  /** LIVE-PATCH FLASH (ux-overhaul P2): the live store bumps a per-run
   *  sequence on every in-place progress patch — the counters cell keys
   *  on it and its flash animation replays (reduced-motion: none) */
  flashSeq?: Record<string, number>
  /** THE NEW-ITEMS PILL (S5, §8.5 row 2): arrivals held by the view's
   *  useLiveList buffer — the pill rides the scroller's top and emits
   *  reveal; 0/undefined renders nothing */
  pendingCount?: number
}>()

const { projectParams } = useSpaceNav()

const emit = defineEmits<{
  'update:order': [value: string]
  open: [id: string]
  /** the pill's Show: the view merges the drained rows + scrolls */
  reveal: []
}>()

type SortKey = 'created' | 'start' | 'total' | 'verdict' | 'external_ref' | 'success_ratio'

const SORT_LABEL: Record<SortKey, string> = {
  created: 'Created',
  start: 'Started',
  total: 'Run totals',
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
 *  a11y: arrow-key tables), Enter/Space opens the testrun like a click.
 *  VIRTUAL WINDOW (add-web-scale): a step beyond the mounted window
 *  scrolls first (full-DOM focus just worked; the window must be told),
 *  the row focuses once it mounts. */
async function onRowKeydown(e: KeyboardEvent, id: string) {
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
      if (!vlist.isVisible(next)) vlist.scrollToIndex(next)
      await nextTick()
      void nextTick(() => rowEls.value[next]?.focus())
    }
  }
}

const focusedRow = ref(-1)
const rowEls = ref<HTMLTableRowElement[]>([])

/** identifier rendered ONCE: ref as the title line, with the human title
 *  as a secondary line only when it actually differs; tooltip carries the
 *  full pair so truncated cells stay complete (review P1: duplicated id).
 *  THE FALLBACK IS shortId (S5, §3.7.3 — name fallbacks become
 *  name || shortId): a raw 26-char ULID is never the resting label;
 *  the tooltip then carries the FULL id (rule 9: readers quote it). */
function testrunRef(l: TestRunItem): string {
  return l.externalRef || l.title || shortId('run', l.id)
}
const hasDistinctTitle = (l: TestRunItem) =>
  !!(l.title && l.externalRef && l.title !== l.externalRef)

/** the tooltip's identity: the REF (or human title), and under the
 *  shortId FALLBACK the FULL id — rule 9's “full id in the title” */
function testrunTitle(l: TestRunItem): string {
  return l.externalRef || l.title || l.id
}

/** live lifecycle WITH an ended_at is normal (ended_at is the last
 *  result time, not "testrun over"); what IS inconsistent is a live testrun
 *  whose last activity is over an hour stale — the seeded 10316h bug.
 *  Surfaced as a quiet inline flag instead of trusting either half.
 *  ADD-UPLOAD-LEASE: a warm lease is a POSITIVE in-flight signal — an
 *  uploading run is exactly what it looks like, never `ended?`. The
 *  flag stays reserved for genuinely inconsistent rows (live, no warm
 *  lease, stale ended_at). */
const LIVE_STALE_MS = 3_600_000

function lifecycleInconsistent(l: TestRunItem): boolean {
  return l.lifecycle === 'live' && !l.uploading && !!l.endedAt && Date.now() - l.endedAt > LIVE_STALE_MS
}

function duration(l: TestRunItem): string {
  if (!l.startedAt) return ''
  // uploading runs keep ticking: results have landed (ended_at is the
  // last result so far) but the session is in flight — the duration
  // ages with the upload, exactly like a live run with no results yet
  const end = l.uploading || !l.endedAt ? Date.now() : l.endedAt
  return humanDuration(end - l.startedAt)
}

/** THE pass rate (shared passRatePct, ux-overhaul P1-3/P2): passed/
 *  total — the (passed+skipped) variant lived on here after the report
 *  surfaces were fixed; one definition everywhere */
function passRate(c: TestRunItem['counters']): string {
  const r = passRatePct(c)
  return r === null ? EMPTY_VALUE : `${r}%`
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

// ── THE VIRTUAL WINDOW (openspec add-web-scale): the flat table mounts
// only the rows inside the pane's scroll viewport (+ overscan) — spacer
// <tbody> rows stand in for everything above and below, so the fetch-all
// walk's 10k rows browse at O(viewport) DOM cost. The table rides the
// app shell's per-pane scroll law (main.content scrolls — the util
// resolves the scroller up the tree); the GROUPED table stays full-DOM
// (bounded by top N).
const tableEl = ref<HTMLElement | null>(null)
const vlist = useVirtualList({
  container: tableEl,
  count: computed(() => (props.groups ? 0 : props.items.length)),
  estimate: 35, // the 34px row-height token + hairline; measured rows replace it
})
// STALE-HEIGHT GUARD (opus minor): a non-tail change to the loaded rows
// (a live merge prepending arrivals, a filter's replacement) reindexes
// rows under the per-index height cache — reset it; the walk's tail
// appends keep indexes stable and keep the cache (a page landing used
// to leave shifted heights behind when anything reordered the list)
let prevItems: TestRunItem[] = []
watch(
  () => props.items,
  (rows) => {
    const tail = isTailAppend(prevItems, rows, (r) => r.id)
    prevItems = rows
    if (!tail) vlist.reset()
  },
)

/** the flat table's windowed slice — the rows that actually mount */
const windowedItems = computed(() =>
  props.groups ? [] : props.items.slice(vlist.start.value, vlist.end.value),
)

// ── the scroll-fade scroller (fable Block 0 R5, §2.3 + D3) ────────────────
// Narrow/compact keeps the TABLE (D3, the owner's leaning: scrolling
// with fades, cards only if the scroll proves awkward) — the tables
// scroll inside [data-scroll] with edge fades (useScrollFades: the
// masks appear ONLY while there is more content past an edge, never
// at rest) and pin the identity columns (§2.6: verdict + testrun at
// narrow — §2.4's law; the testrun alone at compact, D6's
// mobile-shows-less). useStickyColumns measures the verdict column
// so the ref cell's pin offset tracks its real width.
const scrollEl = ref<HTMLElement | null>(null)
const fade = useScrollFades(scrollEl)
useStickyColumns(scrollEl)

/** the vlist scroller, exposed for the host's live probes (§8.5: the
 *  at-top/hover verdict + the reveal scroll bind the REAL scroller) */
defineExpose({ scrollEl })
</script>

<template>
  <div
    class="tablewrap"
    :data-fade="fade === 'start' || fade === 'middle' ? 'right' : undefined"
  >
    <!-- B0R2-02: the RIGHT-EDGE FADE OVERLAY — the old mask keyed the
         right edge correctly but revealed the pane's OWN background
         under the rows (same color), so at scroll-0 the sampled pixels
         stayed flat to the border: no affordance ever rendered. The
         overlay (::after on the wrap) paints the pane color OVER the
         scrolled content, so the fade reads on plain rows and colored
         chips alike; it rides the WRAP (never scrolls with content)
         and stays out of pointer events. -->
    <!-- THE NEW-ITEMS PILL (S5, §8.5 row 2): sticky at the pane's top
         — arrivals from a live true-up wait here while the reader is
         anywhere but the top of a newest-first order. Hoisted OUT of
         .tscroll (a sibling inside the wrap): .tscroll's
         overflow-x:auto forces its computed overflow-y:auto, so a
         sticky inside anchors to a box that never scrolls vertically
         — the pill would ride away with the page exactly when the
         reader is scrolled down. The wrap has no overflow, so the
         sticky walks up to the shell <main> — the SAME host the
         verticalScrollHost probes resolve (the §8.5 ruling). -->
    <TorNewItemsPill
      :count="pendingCount ?? 0"
      noun="testruns"
      testid="runs-new-items"
      @reveal="emit('reveal')"
    />
    <div
      ref="scrollEl"
      class="tscroll"
      :data-scroll="fade"
    >
      <table
        ref="tableEl"
        class="ltable"
        :class="{ grouped: !!groups }"
        :data-vstart="vlist.start.value"
        :data-vend="vlist.end.value"
        data-testid="testrun-table"
      >
        <thead>
          <tr v-if="!groups">
            <th
              scope="col"
              class="sortable pin pin-1"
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
              class="sortable pin pin-2 pin-last"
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
            <!-- Triage (fix-honest-verdicts, audit M6): the column never
               showed lifecycle — 'finished' is the resting state and only
               the EXCEPTIONS render (live badge, hidden/finish flags,
               new-fails/flaky/slow stability tags). The honest name for
               that family is triage, not lifecycle. -->
            <th scope="col">
              Triage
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
                Run totals <TorIcon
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
              v-for="(k, ki) in groupKeys"
              :key="k"
              scope="col"
              :class="ki === 0 ? 'pin pin-1 pin-last' : undefined"
            >
              {{ k }}
            </th>
            <th scope="col">
              Test runs
            </th>
            <th scope="col">
              Run totals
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
              v-for="(k, ki) in groupKeys"
              :key="k"
              class="tor-mono groupkey"
              :class="ki === 0 ? 'pin pin-1 pin-last' : undefined"
            >
              {{ g.group[k] ?? EMPTY_VALUE }}
            </td>
            <td class="tor-nums">
              {{ g.testruns }}
            </td>
            <td><TorCounterBar :counts="g.counters" /></td>
            <td class="tor-nums num">
              {{ g.successRatio === null || g.successRatio === undefined ? EMPTY_VALUE : `${Math.round(g.successRatio * 100)}%` }}
            </td>
          </tr>
        </tbody>
        <!-- THE VIRTUAL WINDOW (add-web-scale): spacer tbody rows stand
             in for the loaded-but-unmounted rows (their td carries the
             pad height — one cell spans the full width); the flat rows
             iterate the windowed slice, and the roving keyboard's
             focusedRow keeps the ABSOLUTE index (the ord math uses
             vlist.start). -->
        <tbody
          v-if="!groups"
          aria-hidden="true"
        >
          <tr
            v-if="vlist.padTop.value > 0"
            :style="{ height: `${vlist.padTop.value}px` }"
          >
            <td :colspan="8" />
          </tr>
        </tbody>
        <tbody
          v-if="!groups"
          class="vwin"
        >
          <tr
            v-for="(l, i) in windowedItems"
            :key="l.id"
            :ref="(el) => { if (el) { rowEls[vlist.start.value + i] = el as HTMLTableRowElement; vlist.measure(vlist.start.value + i, el as HTMLElement | null) } }"
            class="row"
            :class="{ focused: focusedRow === vlist.start.value + i }"
            tabindex="0"
            :data-testrun="l.id"
            @click="emit('open', l.id)"
            @keydown="onRowKeydown($event, l.id)"
            @focus="focusedRow = vlist.start.value + i"
          >
            <td class="pin pin-1">
              <TorStatusLabel :status="l.verdict || 'unknown'" />
            </td>
            <td class="refcell pin pin-2 pin-last">
              <div class="refstack">
                <RouterLink
                  class="tor-mono ref"
                  :to="{ name: 'testrun-report', params: { ...projectParams(project), testrunId: l.id }, query: l.hidden ? { show: 'hidden' } : undefined }"
                  :title="`${testrunTitle(l)}${hasDistinctTitle(l) ? `\n${l.title}` : ''}`"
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
                 EXCEPTIONS render: the live/uploading badge, stale/hidden
                 flags, a non-explicit finish reason — and the row's STABILITY
                 TAGS (new fails / flaky / duration deviation), the same
                 exceptions-first family (glyph + label, never hue-only).
                 UPLOADING (add-upload-lease): the live grammar's word for a
                 warm-leased run — the pulsing dot + 'uploading', replacing
                 both the bare live guess and the ended? flag. -->
              <span
                v-if="l.lifecycle === 'live'"
                class="lifecycle live"
                :data-testid="l.uploading ? 'run-uploading' : 'run-live'"
              ><span
                class="tor-live-dot"
                aria-hidden="true"
              /> {{ l.uploading ? 'uploading' : 'live' }}</span>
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
              <TorCounterBar
                :counts="l.counters"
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
        <tbody
          v-if="!groups"
          aria-hidden="true"
        >
          <tr
            v-if="vlist.padBottom.value > 0"
            :style="{ height: `${vlist.padBottom.value}px` }"
          >
            <td :colspan="8" />
          </tr>
          <!-- the walk's in-table note: pages still landing (the
               subtitle carries the N-of-M; this is the local
               affordance now the button is gone) -->
          <tr v-if="walking && showLoadMore">
            <td
              :colspan="8"
              class="walk-note tor-nums"
            >
              loading {{ items.length.toLocaleString() }} of {{ total.toLocaleString() }} runs…
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script lang="ts">
/**
 * STABILITY TAG HELPERS (add-analytics-foundations §4) moved to
 * @/lib/runStability (fix-honest-verdicts: pure helpers in a real TS
 * module so every language tool resolves them — the SFC-only exports
 * were invisible to tsserver). The SFC re-exports the SAME names so
 * existing importers (TestRunsView's grouped rows) keep working; new
 * code imports the lib directly.
 */
export {
  currentDurationMs,
  finishedDurationMs,
  MEDIAN_MIN_SAMPLES,
  SLOW_FACTOR,
  SLOW_MIN_GAP_MS,
  stabilityTags,
  windowMedianMs,
} from '@/lib/runStability'
export type { DurationWindow, StabilityKind, StabilityTag } from '@/lib/runStability'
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
  letter-spacing: var(--tor-tracking-caps);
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
  letter-spacing: var(--tor-tracking-caps);
  cursor: pointer;
  padding: 0;
  border-radius: var(--tor-radius-control);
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
  border-color: var(--color-border-default);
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
/* ── THE VIRTUAL WINDOW's chrome (add-web-scale): the spacer rows are
 * inert height carriers (borderless — the hairline rhythm belongs to
 * the data rows); the walk note rides the table's last row while
 * pages land — the scrollbar is the interface, the Load-more button
 * is dead */
tbody[aria-hidden='true'] td {
  padding: 0;
  border: 0;
}
td.walk-note {
  padding: var(--tor-space-2) 12px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  text-align: center;
}

/* ── narrow + compact: the scroll-fade table (Block 0 R5, D3) ────────────
 * The pane keeps its border/radius/shadow; the INNER .tscroll is the
 * scrollport: bar hidden, the useScrollFades masks key on data-scroll
 * and mark the edge that holds more (only while it does — 'none' at
 * rest renders no mask). contain: paint is load-bearing: Chromium
 * lets a wide table's auto-layout box leak into the document's
 * scrollable overflow through the flex/grid chain even under an
 * overflow clip (measured: docSW 850 at 390 with the QA5 wrap alone)
 * — containment closes the leak; the document gate passes at 390.
 *
 * Pinned identity (§2.6): verdict + ref at narrow (§2.4's first-two
 * law; --pin-1 from useStickyColumns tracks the verdict column's real
 * width); at compact the verdict chip unpins and the TESTRUN — the
 * identity column — pins to the edge alone (D6: mobile shows less).
 * Wide (≥1024) never enters this block: the 1440 posture is
 * byte-identical. */
@media (max-width: 1023px) {
  .tablewrap {
    overflow: hidden;
    /* B0R2-02: the wrap anchors the right-edge fade overlay (::after);
     * relative keeps the overlay pinned to the pane, never the
     * scrolled content */
    position: relative;
  }
  /* the RIGHT edge fade (B0R2-02): painted OVER the scrolled content,
   * fading it into the pane's own color — visible on plain rows (the
   * old mask's same-color trap measured flat pixels at scroll-0),
   * keyed to data-fade on the wrap. The left affordance stays the
   * pinned column's own border (§2.6; a left mask would fade the
   * pinned identity itself). */
  .tablewrap[data-fade='right']::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    right: 0;
    z-index: 3;
    width: 24px;
    pointer-events: none;
    background: linear-gradient(to right, transparent, var(--color-bg-canvas));
  }
  .tscroll {
    overflow-x: auto;
    scrollbar-width: none;
    contain: paint;
  }
  .tscroll::-webkit-scrollbar {
    display: none;
  }
  .tscroll .pin {
    position: sticky;
    z-index: 2;
    background: var(--color-bg-primary);
  }
  .tscroll th.pin {
    background: var(--color-bg-canvas);
  }
  .tscroll .pin-1 {
    left: 0;
  }
  .tscroll .pin-2 {
    left: var(--pin-1, 0px);
  }
  .tscroll .pin-last {
    border-right: 1px solid var(--color-border-subtle);
  }
  tbody tr:hover .pin,
  .row.focused:focus-visible .pin {
    background: var(--color-row-bg-hover);
  }
}
@media (max-width: 640px) {
  /* compact: the verdict chip rides with the scroll (D6); the ref is
   * the identity that stays, capped so the scroll window keeps room */
  .ltable:not(.grouped) .pin-1 {
    position: static;
  }
  .ltable:not(.grouped) .pin-2 {
    left: 0;
  }
  .refcell {
    max-width: 46vw;
  }
}
</style>
