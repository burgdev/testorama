<script setup lang="ts">
/**
 * TestRun table: semantic <table>, sortable headers, roving keyboard nav.
 * Rows are links to detail (click or Enter on the focused row);
 * grouped mode renders one aggregate row per group (group_by API).
 *
 * THE PAGE ANATOMY (add-ui-page-anatomy, lane A1; design 2): the rows
 * are `TorListRow as="tr"` (L30: the window rows and the multi-key
 * group rows, dense, the group as the row's title), the cells the
 * host's own through the primitive's default slot (the table's seven
 * columns exceed the six slot names). BELOW 1024 THE TIER SWITCH (the
 * List tables' only, D4 / R-U6): the table becomes a `<ul>` of two-line
 * `TorListRow` rows (runs/RunListRow.vue: the verdict, the run's ref and
 * the started time on the first line, the human title with the triage
 * chips, the totals and the rate on the second), with no sideways
 * scroll: the pinned identity column, the scroll-fade scroller and the
 * sticky-column composable are RETIRED (a phone never scrolls a table).
 * The sortable headers stay the table's; below 1024 ONE sort control
 * replaces them (the opus UI review's P1-3, the master's ruling): a
 * control at the control's height, sentence case ("Sort: Started ↓"),
 * opening a TorPopover menu with the sort keys (Created, the list's
 * default order, then the five column verbs) and the direction; the
 * direction is an ARROW on the closed control (the second fix round's
 * P2: "Sort: Started ↓", ascending ↑; the chevrons read as carets, the
 * Group by trigger's dropdown and the open menu's state).
 *
 * THE VIRTUAL WINDOW STAYS at every tier (add-web-scale): the flat
 * table mounts only the rows inside the pane's scroll viewport (+
 * overscan), spacer <tbody> rows standing in for the rest; below 1024
 * the SAME count drives a SECOND `useVirtualList` over the `<ul>` with
 * the two-line tier's estimate (the row's measured pitch), the tier's
 * body mounted alone (`v-if` on the tier) so the two measurement caches
 * never mix; `lib/virtualList.ts` is untouched. The walk's 10k rows
 * browse at O(viewport) DOM cost on every device.
 *
 * STABILITY TAGS (add-analytics-foundations §4): every row carries its
 * run's smart tags through runs/RunTriage.vue (new fails / flaky from
 * the run counters, the duration-deviation chip against the median of
 * the finished runs in view); the pure helpers live in @/lib/runStability
  * (re-exported below for compatibility only; no importer is left).
 */
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'

import type { TestRunGroup, TestRunItem } from '@/api/types'
import { EMPTY_VALUE, humanDuration, passRatePct, relTime } from '@/lib/format'

import { windowMedianMs } from '@/lib/runStability'
import { useVirtualList, isTailAppend } from '@/lib/virtualList'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import RunTriage from '@/components/runs/RunTriage.vue'
import RunListRow from '@/components/runs/RunListRow.vue'
import { shortId } from '@/lib/entityId'
import { pluralize } from '@/lib/plural'
import { statusLabel } from '@/styles/statusPalette'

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
/** the tier (L8): wide (1024 and up) renders the table; compact and
 *  narrow (below 1024) the two-line rows */
const { wide } = useViewport()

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
  external_ref: 'Test run',
  success_ratio: 'Pass rate',
}

/** THE SORT MENU (the narrow tier's one control, the opus UI review's
 *  P1-3): Created first, the list's default order (created:desc), then
 *  the five column keys in the table's order. The control must be able
 *  to NAME the default (the review's finding: the strip showed no
 *  current sort there) and the reader must be able to come back to it,
 *  which the table's columns never offered */
const SORT_MENU: readonly SortKey[] = ['created', 'verdict', 'external_ref', 'start', 'total', 'success_ratio']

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

function sortOf(key: SortKey): 'ascending' | 'descending' | undefined {
  const cur = currentSort.value
  if (cur?.key !== key) return undefined
  return cur.dir === 'desc' ? 'descending' : 'ascending'
}

// ── THE NARROW TIER'S SORT CONTROL (the opus UI review's P1-3) ────────────
const sortOpen = ref(false)
/** the current key: the order's (an unknown key reads as the default) */
const sortKey = computed<SortKey>(() => {
  const k = currentSort.value?.key
  return k && k in SORT_LABEL ? (k as SortKey) : 'created'
})
const sortDir = computed<'asc' | 'desc'>(() => currentSort.value?.dir ?? 'desc')
/** the control's name (its aria-label and tooltip): the key, then the
 *  direction in words; the visible arrow (the registry's `back` glyph,
 *  turned: .sortctl-dir below) is the direction */
const sortName = computed(
  () => `Sort: ${SORT_LABEL[sortKey.value]}, ${sortDir.value === 'asc' ? 'ascending' : 'descending'}`,
)

/** a menu pick: a new key opens descending (the th's first click), the
 *  current key flips (its second); the menu is a means, not a place */
function pickSort(key: SortKey) {
  sortOpen.value = false
  const cur = currentSort.value
  const dir = cur?.key === key && cur.dir === 'desc' ? 'asc' : 'desc'
  emit('update:order', `${key}:${dir}`)
}

/** the direction pair: the current key, the chosen way */
function setSortDir(dir: 'asc' | 'desc') {
  sortOpen.value = false
  emit('update:order', `${sortKey.value}:${dir}`)
}

/** keyboard roving: ArrowUp/Down move focus between rows (DESIGN.md
 *  a11y: arrow-key tables), Enter/Space opens the testrun like a click.
 *  VIRTUAL WINDOW (add-web-scale): a step beyond the mounted window
 *  scrolls first (full-DOM focus just worked; the window must be told),
 *  the row focuses once it mounts. The roving reads the mounted tier's
 *  window: the table's at the wide tier, the list's below it. */
async function onRowKeydown(e: KeyboardEvent, id: string) {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    emit('open', id)
    return
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const win = wide.value ? vlist : nlist
    const next = focusedRow.value + (e.key === 'ArrowDown' ? 1 : -1)
    if (next >= 0 && next < props.items.length) {
      focusedRow.value = next
      if (!win.isVisible(next)) win.scrollToIndex(next)
      await nextTick()
      void nextTick(() => rowEls.value[next]?.focus())
    }
  }
}

const focusedRow = ref(-1)
/** the mounted rows by ABSOLUTE index (a <tr> at the wide tier, an <li>
 *  below it): the function refs on the windowed slices write them */
const rowEls = ref<HTMLElement[]>([])

/** the DOM node of a windowed row's function ref: a component instance
 *  (TorListRow, RunListRow) hands its root element, a native element
 *  itself */
function rowNode(el: unknown): HTMLElement | null {
  if (el == null) return null
  const node = (el as { $el?: unknown }).$el ?? el
  return node instanceof HTMLElement ? node : null
}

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

/** one group key's value as the row reads it: the palette's word for
 *  the verdict key ("no results", never the raw key: the opus UI
 *  review's P2, the grouped list's own rule), the value itself */
function keyValue(k: string, g: TestRunGroup): string {
  const v = g.group[k] ?? EMPTY_VALUE
  return k === 'verdict' ? statusLabel(v) : v
}
/** the multi-key group rows' identity: the group's key values in the
 *  header's order (the group is the row's title, D5) */
function groupTitle(g: TestRunGroup): string {
  return (props.groupKeys ?? []).map((k) => keyValue(k, g)).join(' · ')
}
function groupRate(g: TestRunGroup): string {
  return g.successRatio === null || g.successRatio === undefined
    ? EMPTY_VALUE
    : `${Math.round(g.successRatio * 100)}%`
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
// THE NARROW TIER'S WINDOW (add-ui-page-anatomy, design 2): a SECOND
// call over the <ul>, the two-line row's estimate: the MEASURED pitch of
// RunListRow, 41.89px on the journey server at 390 and at 820 (the fix
// round's P1-1 record: line 1 is the ref at 14px on the table's leading,
// 18.89; line 2 the counter chip's 20px; the 2px line gap; the
// `separated` hairline's 1px). That is 3.89 over the Cases row's 38, the
// chip's line against a text line: the row's content is its height (the
// primitive's default variant, its 36px floor never reached, no host
// height, L30's CSS arm); the delta is the master's to record in the
// spec. The tier's body is mounted alone (v-if on the tier), so the two
// measurement caches never mix. The estimate is a plain number at call
// time, hence the second call.
const listEl = ref<HTMLElement | null>(null)
const nlist = useVirtualList({
  container: listEl,
  count: computed(() => (props.groups ? 0 : props.items.length)),
  estimate: 42,
})

// STALE-HEIGHT GUARD (opus minor): a non-tail change to the loaded rows
// (a live merge prepending arrivals, a filter's replacement) reindexes
// rows under the per-index height cache: reset both windows; the
// walk's tail appends keep indexes stable and keep the caches (a page
// landing used to leave shifted heights behind when anything reordered
// the list)
let prevItems: TestRunItem[] = []
watch(
  () => props.items,
  (rows) => {
    const tail = isTailAppend(prevItems, rows, (r) => r.id)
    prevItems = rows
    if (!tail) {
      vlist.reset()
      nlist.reset()
    }
  },
)

/** the windowed slices: the rows that actually mount, per tier */
const windowedItems = computed(() =>
  props.groups ? [] : props.items.slice(vlist.start.value, vlist.end.value),
)
const narrowItems = computed(() =>
  props.groups ? [] : props.items.slice(nlist.start.value, nlist.end.value),
)

/** the body the live probes resolve their scroll host from (§8.5: the
 *  at-top/hover verdict + the reveal scroll bind the REAL scroller): the
 *  mounted tier's root, whatever it is */
const bodyEl = computed<HTMLElement | null>(() => (wide.value ? (tableEl.value ? tableEl.value.parentElement : null) : listEl.value))
defineExpose({ scrollEl: bodyEl })
</script>

<template>
  <div
    class="tablewrap"
    data-testid="testrun-table-wrap"
  >
    <!-- THE NEW-ITEMS PILL (S5, §8.5 row 2): sticky at the pane's top
         — arrivals from a live true-up wait here while the reader is
         anywhere but the top of a newest-first order. A sibling of the
         table and of the list (never inside a scroller): the sticky
         walks up to the shell <main>, the host the verticalScrollHost
         probes resolve (the §8.5 ruling). -->
    <TorNewItemsPill
      :count="pendingCount ?? 0"
      noun="test runs"
      noun-singular="test run"
      testid="runs-new-items"
      @reveal="emit('reveal')"
    />

    <!-- ── THE WIDE TIER (1024 and up): the semantic table ──────────── -->
    <div
      v-if="wide"
      class="tscroll"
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
              class="sortable"
              :aria-sort="sortOf('verdict')"
            >
              <button
                type="button"
                :aria-label="sortAria('verdict')"
                @click="toggleSort('verdict')"
              >
                Verdict <TorIcon
                  name="chevron-down"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              class="sortable"
              :aria-sort="sortOf('external_ref')"
            >
              <button
                type="button"
                :aria-label="sortAria('external_ref')"
                @click="toggleSort('external_ref')"
              >
                Test run <TorIcon
                  name="chevron-down"
                  :size="12"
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
              :aria-sort="sortOf('start')"
            >
              <button
                type="button"
                :aria-label="sortAria('start')"
                @click="toggleSort('start')"
              >
                Started <TorIcon
                  name="chevron-down"
                  :size="12"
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
              :aria-sort="sortOf('total')"
            >
              <button
                type="button"
                :aria-label="sortAria('total')"
                @click="toggleSort('total')"
              >
                Run totals <TorIcon
                  name="chevron-down"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              class="sortable num"
              :aria-sort="sortOf('success_ratio')"
            >
              <button
                type="button"
                :aria-label="sortAria('success_ratio')"
                @click="toggleSort('success_ratio')"
              >
                Pass <TorIcon
                  name="chevron-down"
                  :size="12"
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
        <!-- the multi-key aggregate: one dense row per group, the group
             (its key values) as the row's title (D5) -->
        <tbody v-if="groups">
          <TorListRow
            v-for="(g, i) in groups"
            :key="i"
            as="tr"
            dense
            class="grow"
            :class="{ focused: focusedRow === i }"
            tabindex="0"
          >
            <td
              v-for="(k, ki) in groupKeys"
              :key="k"
              class="tor-mono groupkey"
              :class="{ 'group-title': ki === 0 }"
            >
              {{ keyValue(k, g) }}
            </td>
            <td class="tor-nums">
              {{ g.testruns }}
            </td>
            <td><TorCounterBar :counts="g.counters" /></td>
            <td class="tor-nums num">
              {{ groupRate(g) }}
            </td>
          </TorListRow>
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
          <TorListRow
            v-for="(l, i) in windowedItems"
            :key="l.id"
            :ref="(el) => { const n = rowNode(el); if (n) { rowEls[vlist.start.value + i] = n; vlist.measure(vlist.start.value + i, n) } }"
            as="tr"
            class="row"
            :class="{ focused: focusedRow === vlist.start.value + i }"
            tabindex="0"
            :data-testrun="l.id"
            @click="emit('open', l.id)"
            @keydown="onRowKeydown($event, l.id)"
            @focus="focusedRow = vlist.start.value + i"
          >
            <td>
              <TorStatusLabel :status="l.verdict || 'unknown'" />
            </td>
            <td class="refcell">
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
            <!-- TRIAGE: exceptions only (runs/RunTriage.vue) -->
            <td>
              <RunTriage
                :run="l"
                :window="median ?? undefined"
              />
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
          </TorListRow>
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
               count line carries the N-of-M; this is the local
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

    <!-- ── BELOW 1024 (D4, R-U6): two-line rows, never a sideways table.
         ONE sort control (the opus UI review's P1-3, the master's ruling)
         replaces the strip: at the control's height, sentence case
         ("Sort: Started ↓"), a TorPopover menu with the sort keys
         (menuitemradio: the five column verbs plus Created, the default)
         and the direction pair; the SAME window count drives the <ul>
         through the second useVirtualList, the tier's body mounted alone.
         The <ul> is an inline-size container so a row's second line caps
         itself at the row's own width (RunListRow) and wraps, never
         widens the page. -->
    <div
      v-else
      ref="listEl"
      class="rlist"
      data-testid="testrun-list"
      :data-vstart="nlist.start.value"
      :data-vend="nlist.end.value"
    >
      <div
        class="sortbar"
        data-testid="testrun-sort"
      >
        <TorPopover
          v-model:open="sortOpen"
          kind="menu"
          label="Sort the test runs"
          placement="bottom-start"
        >
          <template #trigger="{ props: sp }">
            <button
              v-bind="sp"
              type="button"
              class="sortctl tor-hit"
              :aria-label="sortName"
              :title="sortName"
              data-testid="testrun-sort-trigger"
            >
              <TorIcon
                name="sort"
                :size="14"
              />
              <span class="sortctl-text">Sort: <span class="sortctl-key">{{ SORT_LABEL[sortKey] }}</span></span>
              <!-- THE DIRECTION IS AN ARROW (the second fix round's P2): the
                   registry's `back` glyph turned by the direction (the
                   cv-swap-icon pattern); a plain down or up arrow is not
                   in the registry and TorIcon is frozen, named for S7 -->
              <TorIcon
                class="sortctl-dir"
                :class="{ asc: sortDir === 'asc' }"
                name="back"
                :size="12"
              />
            </button>
          </template>
          <div
            class="pop menu"
            data-testid="testrun-sort-menu"
          >
            <button
              v-for="key in SORT_MENU"
              :key="key"
              type="button"
              class="menu-item tor-ring-inset"
              role="menuitemradio"
              :aria-checked="sortKey === key"
              :data-testid="`sort-${key}`"
              @click="pickSort(key)"
            >
              <span class="mi-label">{{ SORT_LABEL[key] }}</span>
              <TorIcon
                v-if="sortKey === key"
                class="mi-check"
                name="check"
                :size="14"
              />
            </button>
            <!-- the direction pair: the current key, the chosen way (the
                 check glyph carries the state, never hue alone) -->
            <div
              class="sort-dir"
              role="group"
              aria-label="Direction"
            >
              <button
                type="button"
                class="menu-item dir-item tor-ring-inset"
                :aria-pressed="sortDir === 'desc'"
                data-testid="sort-dir-desc"
                @click="setSortDir('desc')"
              >
                <TorIcon
                  class="dir-ico"
                  name="back"
                  :size="12"
                />
                <span class="mi-label">Descending</span>
                <TorIcon
                  v-if="sortDir === 'desc'"
                  class="mi-check"
                  name="check"
                  :size="14"
                />
              </button>
              <button
                type="button"
                class="menu-item dir-item tor-ring-inset"
                :aria-pressed="sortDir === 'asc'"
                data-testid="sort-dir-asc"
                @click="setSortDir('asc')"
              >
                <TorIcon
                  class="dir-ico asc"
                  name="back"
                  :size="12"
                />
                <span class="mi-label">Ascending</span>
                <TorIcon
                  v-if="sortDir === 'asc'"
                  class="mi-check"
                  name="check"
                  :size="14"
                />
              </button>
            </div>
          </div>
        </TorPopover>
      </div>
      <div
        v-if="nlist.padTop.value > 0"
        :style="{ height: `${nlist.padTop.value}px` }"
        aria-hidden="true"
      />
      <ul
        class="rrows"
        data-testid="testrun-rows"
      >
        <template v-if="groups">
          <TorListRow
            v-for="(g, i) in groups"
            :key="i"
            as="li"
            dense
            separated
            class="grow"
            :lines="[['title', 'meta'], ['counts']]"
          >
            <template #title>
              <span class="tor-mono groupkey">{{ groupTitle(g) }}</span>
            </template>
            <template #meta>
              {{ pluralize(g.testruns, 'test run') }}
            </template>
            <template #counts>
              <TorCounterBar :counts="g.counters" />
              <span class="tor-nums num grow-rate">{{ groupRate(g) }}</span>
            </template>
          </TorListRow>
        </template>
        <RunListRow
          v-for="(l, i) in narrowItems"
          v-else
          :key="l.id"
          :ref="(el) => { const n = rowNode(el); if (n) { rowEls[nlist.start.value + i] = n; nlist.measure(nlist.start.value + i, n) } }"
          :run="l"
          :project="project"
          :window="median ?? undefined"
          :flash="flashOf(l.id)"
          @focus="focusedRow = nlist.start.value + i"
          @keydown="onRowKeydown($event, l.id)"
          @open="(id) => emit('open', id)"
        />
      </ul>
      <div
        v-if="nlist.padBottom.value > 0"
        :style="{ height: `${nlist.padBottom.value}px` }"
        aria-hidden="true"
      />
      <p
        v-if="!groups && walking && showLoadMore"
        class="walk-note tor-nums"
        aria-busy="true"
      >
        loading {{ items.length.toLocaleString() }} of {{ total.toLocaleString() }} runs…
      </p>
    </div>
  </div>
</template>

<script lang="ts">
/**
 * STABILITY TAG HELPERS (add-analytics-foundations §4) moved to
 * @/lib/runStability (fix-honest-verdicts: pure helpers in a real TS
 * module so every language tool resolves them — the SFC-only exports
  * were invisible to tsserver). The SFC re-exports the SAME names for
 * compatibility only (fix-micro-2026-12-06 item 14: every importer,
 * TestRunsView's grouped rows included, reads the lib directly).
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
/* the wide tier's scrollport: contain: paint is load-bearing (Block 0
 * R5, measured: Chromium lets a wide table's auto-layout box leak into
 * the document's scrollable overflow through the flex/grid chain even
 * under an overflow clip, docSW 850 at 390 with the wrap alone); a
 * 1024px pane can still be narrower than seven nowrap columns, and the
 * wrap scrolls them without the page ever growing a scrollbar */
.tscroll {
  contain: paint;
}
.tablewrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  /* QA5 at the wide tier: a table that still overflows its pane (1024
   * up, seven nowrap columns) scrolls inside its own wrap, never the
   * document; below 1024 the two-line rows need no scroll (R-U6) */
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
/* the cells: the row's height is the primitive's (--tor-row-height on
 * the TorListRow tr); a cell is a real table-cell, so the row still
 * grows to fit its tallest content (the two-line testrun cell) */
td {
  padding: 6px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  white-space: nowrap;
  vertical-align: middle;
}
tbody tr:last-child td {
  border-bottom: 0;
}
/* the window rows: the pointer over a link row, the roving focus tint
 * (the hover token; the ring is the global focus ring's) */
.row {
  cursor: pointer;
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
.num {
  text-align: right;
}
td.num.ok {
  color: var(--color-status-passed-text);
}
.groupkey {
  color: var(--color-text-primary);
}
/* the multi-key group rows: the group is the row's title (D5) */
.group-title {
  font-weight: 600;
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

/* ── BELOW 1024 (D4, R-U6): the two-line rows ──────────────────────────
 * The wrap keeps the pane's border, radius and shadow; inside, the one
 * sort control over the rows, then the <ul> (an inline-size container:
 * a row's second line caps itself at the row's width and wraps) with
 * the window's spacers above and below it (a <ul> takes only <li>). */
.rlist {
  container-type: inline-size;
  min-width: 0;
}
.sortbar {
  display: flex;
  align-items: center;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
}
/* the control: the toolbar cluster grammar (one height, radius and
 * padding with every control; TorGroupByPicker's trigger), sentence
 * case, the key in the primary word; the gap is the space token (the
 * opus UI review's P2: never a raw 7px) */
.sortctl {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
  cursor: pointer;
}
.sortctl:hover,
.sortctl:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.sortctl-key {
  color: var(--color-text-primary);
}
/* THE DIRECTION ARROW (the second fix round's P2): the registry's `back`
 * glyph is a plain arrow pointing left; turned a quarter it is the
 * direction: down for descending (the default), up for ascending. The
 * island is display: contents (TorIcon), so the turn applies to the
 * glyph (the cv-swap-icon pattern). INTERIM: a plain arrow of its own
 * (`arrow-down` / `arrow-up`, Lucide's ArrowDown / ArrowUp: Allure has
 * no such glyph) belongs in TorIcon's registry, which is frozen (S7's);
 * the two names replace `back` and the turns then */
.sortctl-dir,
.dir-ico {
  color: var(--color-text-muted);
  flex: none;
}
.sortctl-dir :deep(svg),
.dir-ico :deep(svg) {
  transform: rotate(-90deg);
}
.sortctl-dir.asc :deep(svg),
.dir-ico.asc :deep(svg) {
  transform: rotate(90deg);
}
/* the menu CONTENT (the house menu rows, TorToolbarMore's .pop.menu
 * grammar verbatim: TorPopover owns the surface and the engine; the
 * negative margin eats the panel's padding so the row inset reads as
 * the house grammar) */
.pop.menu {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 200px;
  margin: calc(var(--tor-space-3) * -1);
  padding: var(--tor-space-1);
}
.menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  color: var(--color-text-primary);
  background: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.menu-item:hover,
.menu-item:focus-visible {
  background: var(--color-control-bg-hover);
}
.mi-label {
  flex: 1;
}
.mi-check {
  color: var(--color-nav-item-text-active);
  flex: none;
}
/* the direction pair under the keys: separated by the hairline, the
 * same rows */
.sort-dir {
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin-top: var(--tor-space-1);
  padding-top: var(--tor-space-1);
  border-top: 1px solid var(--color-border-subtle);
}
.rrows {
  list-style: none;
  margin: 0;
  padding: 0;
}
.grow-rate {
  color: var(--color-text-primary);
  font-weight: 600;
}
p.walk-note {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  text-align: center;
}
</style>
