<script lang="ts">
/**
 * The nested grouping's model — the level tree (buildGroupTree,
 * flattenTree), the label cut (wholeWordCut), GroupNode and the two
 * consts — lives in ./testRunGroupedList.model (fix-micro-2026-12-06
 * item 14: an SFC's named exports are invisible to the plain TypeScript
 * server: the `*.vue` shim declares the default alone). The view below
 * imports what it renders; the names are re-exported here for
 * compatibility only.
 */
import { EXPAND_PAGE, flattenTree, GROUP_KEY_SEP, wholeWordCut, type GroupNode } from './testRunGroupedList.model'

export { buildGroupTree, EXPAND_PAGE, flattenTree, GROUP_KEY_SEP, wholeWordCut } from './testRunGroupedList.model'
export type { GroupNode } from './testRunGroupedList.model'
</script>

<script setup lang="ts">
/**
 * TestRunGroupedList (overhaul-grouping task 2; NESTED LEVELS since
 * improve-dashboards design 1): the grouped view as a REAL GRID —
 *
 *  - THE GROUP SUMMARY LIVES ON THE ROW COLUMNS: one semantic <table>
 *    whose group-header rows occupy the same columns as its run rows.
 *  - ONE COLLAPSIBLE HEADER PER LEVEL: the tree (buildGroupTree) renders
 *    depth first, each deeper header indented one --tor-space-4 step;
 *    every header carries the reconciled counts and rate of the runs
 *    beneath it (a level-1 header: the WHOLE sums over its leaves; a
 *    leaf under latest-per-group: its newest row's, with the honest
 *    "latest" scope label). A level-1 header collapses its whole band.
 *  - LABELED COLUMNS: the pane carries a header row (Test run, Triage,
 *    Started, Duration, Run totals, Pass) — the numbers are named.
 *  - FIXED BADGE SLOTS: badges live in the Triage CELL — a table cell can
 *    never shift another column.
 *  - THE SUMS RECONCILE: the header's rate is passed/total OF THE SUMMED
 *    counters (groupRatePct), never the wire's per-run average.
 *  - THE EXPAND BOUND (design 2): an expanded leaf renders its first 10
 *    rows, then a TorLoadMore reading "Show n more" (n the group's run
 *    count minus the rows shown); a press reveals loaded rows first and
 *    walks on when they run out (the view owns the walk).
 *  - THE PREFETCH (design 2): a collapsed leaf's header starts its row
 *    fetch on pointer enter after a 120 ms dwell (a constant, the
 *    TorPopover hover-preview precedent; never read from a token) and at
 *    once on focus — the view keeps one prefetch in flight at a time and
 *    the answer in its group-row cache.
 *  - THE TOTALS ON ONE LINE (design 4, R4.4): a header's total pills
 *    never wrap from 1024 up — the RUN TOTALS column sizes to them; below
 *    1024 the two-line row carries them on their own line.
 *  - THE LABELS' WHOLE-WORD CUT: a header's label and a row's secondary
 *    title are cut after a whole word (wholeWordCut), the full text in
 *    the title attribute.
 *
 * THE PAGE ANATOMY (add-ui-page-anatomy, lane A1): the run rows are
 * `TorListRow as="tr"` (L30); every cell is a table cell (two adjacent
 * `td`s styled `display: flex` stop being cells — the flex layout lives
 * on an INNER wrapper). BELOW 1024 (D4, R-U6) the grid becomes a `<ul>`
 * of two-line rows, the deeper headers indented the same step. A run
 * row OPENS ITS REPORT like the flat list's: the grouped list emits
 * `open` and the view routes.
 *
 * THE LIST IS ONE TAB STOP (openspec refine-shell-and-tables, UX34; the
 * walk is lib/listWalk): the stops are each head's toggle, each shown run's
 * LINK and the one control of a group's foot ("Show n more", "Show all",
 * Retry), at both tiers. The arrows walk them, Home and End reach the ends;
 * on a head right opens and left closes. The stop is the one last focused,
 * else its group's head (the groups come back closed), else the first head.
 * A head's filter verb is a stop on the current head alone. A key press on
 * a foot's control hands the focus to the first run it brought; while the
 * read runs it waits on the head, and it never falls to the page: a control
 * that leaves on its press without a read takes the focus to the group's
 * head before the render drops it.
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'

import type { TestRunItem } from '@/api/types'
import { EMPTY_VALUE, humanDuration, passRatePct, relTime } from '@/lib/format'

import { groupRatePct, groupSummary, groupValueStatus } from '@/lib/groupDims'
import { groupLevelKind } from '@/lib/groupLevelKind'
import { focusWalkKey, headArrow, isOpenPress, orderedKeys, useListWalk, walkMove, walkTarget } from '@/lib/listWalk'
import type { DurationWindow } from '@/lib/runStability'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { statusLabel } from '@/styles/statusPalette'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorLoadMore from '@/components/ui/TorLoadMore.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import RunTriage from '@/components/runs/RunTriage.vue'
import RunListRow from '@/components/runs/RunListRow.vue'
import { shortId } from '@/lib/entityId'
import { pluralize } from '@/lib/plural'
import { WIDEST_VERDICT } from './widestVerdict'

const props = defineProps<{
  project: string
  /** the level tree (the view builds it from the server's leaf groups) */
  tree: GroupNode[]
  /** the level keys, level 1 first (which dimension each header names) */
  levels: string[]
  /** latest-per-group mode: every LEAF keeps its newest row open */
  latest: boolean
  /** the open headers' keys (a leaf's key: its rows render) */
  expanded: Set<string>
  /** the loaded rows cache, keyed by leaf (the view owns fetching) */
  rows: Record<string, TestRunItem[]>
  /** rows each expanded leaf shows (the expand bound; the view walks it) */
  shown: Record<string, number>
  loading: Record<string, boolean>
  failed: Set<string>
  /** leaves whose walk ended short of the header's count (no more rows) */
  exhausted?: Set<string>
  /** the duration window for the slow tag (the view computes it over
   *  every finished run loaded in view) */
  medianWindow?: DurationWindow
  /** total groups server-side (the top-N footer's honesty) */
  total: number
}>()

const emit = defineEmits<{
  toggle: [node: GroupNode]
  retry: [node: GroupNode]
  more: [node: GroupNode]
  prefetch: [node: GroupNode]
  narrow: [node: GroupNode]
  open: [id: string]
}>()

const { projectParams } = useSpaceNav()
/** the tier (L8): wide (1024 and up) renders the grid; below it the
 *  two-line rows */
const { wide } = useViewport()

/** the narrow group header's recipe: the toggle and the group on the
 *  first line with its run count, the summary numbers on the second */
const GROUP_LINES = [['title', 'meta'], ['counts']] as const

/** the label budgets for the whole-word cut: a header's value, a row's
 *  secondary title (the full text rides the title attribute) */
const LABEL_MAX = 48
const TITLE_MAX = 72


/** the headers in reading order */
const flat = computed<GroupNode[]>(() => flattenTree(props.tree))

function isOpen(node: GroupNode): boolean {
  return props.expanded.has(node.key)
}

/** a header renders when every header ABOVE it is open (a level-1 header
 *  collapses its whole band) */
function ancestorsOpen(node: GroupNode): boolean {
  for (let i = 1; i < node.path.length; i++) {
    if (!props.expanded.has(node.path.slice(0, i).join(GROUP_KEY_SEP))) return false
  }
  return true
}
function visible(node: GroupNode): boolean {
  return ancestorsOpen(node)
}

/** a leaf's rows render under latest mode (its newest) or once expanded */
function leafOpen(node: GroupNode): boolean {
  return !!node.leaf && (props.latest || isOpen(node))
}

/** the DOM id of one rendered row: the reserved key (the empty one)
 *  verbatim, any other key percent-encoded AS A WHOLE so it stays ONE
 *  token (a raw key may carry a space or the level separator; a space
 *  splits an `aria-controls` list), then the run id */
function rowDomId(key: string, id: string): string {
  return `grows-${encodeURIComponent(key)}-${id}`
}

/** a toggle's `aria-controls`: the ids of the rows its open leaf renders,
 *  the registry's form (RegistryLane's tree names what it expands). Absent
 *  (undefined, never `""`) while closed, not yet answered, answered empty,
 *  and on a band head (no leaf: the registry names child groups, ours
 *  names rows alone, a recorded difference) */
function rowControls(node: GroupNode): string | undefined {
  if (!node.leaf || !isOpen(node)) return undefined
  const rows = visibleRows(node)
  if (!rows?.length) return undefined
  return rows.map((l) => rowDomId(node.key, l.id)).join(' ')
}

/** rows to render for one leaf: null = NOT LOADED (groups past the
 *  eager cap — no empty state, activation loads); the expand bound
 *  slices what is shown (design 2) */
function visibleRows(node: GroupNode): TestRunItem[] | null {
  const key = node.key
  if (!(key in props.rows)) return null
  const rows = props.rows[key] ?? []
  if (props.latest && !props.expanded.has(key)) return rows.slice(0, 1)
  return rows.slice(0, Math.max(props.shown[key] ?? EXPAND_PAGE, EXPAND_PAGE))
}

/** the counts a header describes: a leaf's own under latest mode with
 *  its newest row (the reconciling numbers), else the whole sums over
 *  the leaves beneath */
function headerCounters(node: GroupNode) {
  if (node.leaf) return groupSummary(node.leaf, props.rows[node.key] ?? null, props.latest).counters
  return node.counters
}
function headerRate(node: GroupNode): string {
  const pct = groupRatePct(headerCounters(node))
  return pct === null ? EMPTY_VALUE : `${pct}%`
}
/** the latest-mode recency of a leaf's newest row */
function lastStart(node: GroupNode): number | undefined {
  return node.leaf ? groupSummary(node.leaf, props.rows[node.key] ?? null, props.latest).lastStart : undefined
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

/** the header's label for display: the palette's word where the level's
 *  dimension is the verdict (the row beneath reads "no results", never
 *  the raw key), the value itself otherwise; a missing value reads as no
 *  value. The KEY (data-group, the test ids) stays raw; a row's DOM id (rowDomId)
 *  percent-encodes it */
function nodeLabel(node: GroupNode): string {
  if (!node.value) return 'no value'
  return props.levels[node.depth] === 'verdict' ? statusLabel(node.value) : node.value
}
/** the no value group (the reserved key, the empty string): its head reads
 *  muted, wherever the level is a column or a property or a label */
function isNoValue(node: GroupNode): boolean {
  return !node.value
}
/** the link beside the toggle: PROPERTY levels only (a label kind is
 *  filter-addressable on testruns too since fix-label-leaf-expansion, but
 *  its no value head carries no link: the deferred label no-value link) */
function canNarrow(node: GroupNode): boolean {
  return isNoValue(node) && groupLevelKind(props.levels[node.depth] ?? '') === 'property'
}
/** a verdict level's value prints through the status anatomy (the dot and
 *  the lowercase word: improve-dashboards-2 R6.4, L36) — null for every
 *  other level, which keeps its mono value */
function valueStatus(node: GroupNode): string | null {
  return groupValueStatus(props.levels[node.depth], node.value)
}
function nodeLabelCut(node: GroupNode): string {
  return wholeWordCut(nodeLabel(node), LABEL_MAX)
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

/** the "Show n more" law (design 2): n is the group's run count minus
 *  the rows shown; nothing once the walk ended short of the count */
function moreLeft(node: GroupNode): number {
  return Math.max(0, (node.leaf?.testruns ?? 0) - visibleCount(node))
}
function visibleCount(node: GroupNode): number {
  return visibleRows(node)?.length ?? 0
}
function moreVisible(node: GroupNode): boolean {
  return !!node.leaf && !props.latest && isOpen(node) && moreLeft(node) > 0 && !(props.exhausted ?? new Set()).has(node.key)
}

// ── THE WALK (refine-shell-and-tables R10 to R13) ────────────────────────
const headKey = (node: GroupNode) => `h:${node.key}`
/** a run can stand in two groups: the key names the group and the run */
const rowKey = (node: GroupNode, id: string) => `r:${node.key}\u001e${id}`
/** the one control of a group's foot */
const noteKey = (node: GroupNode) => `n:${node.key}`

/** the control a group's foot holds, as the template draws it: none while
 *  it has no note, or its note no control ("Loading runs…"), or the control
 *  is off while its read runs */
function footControl(node: GroupNode): 'all' | 'more' | 'retry' | null {
  if (!node.leaf || !leafOpen(node)) return null
  if (visibleRows(node) === null) return !props.loading[node.key] && props.failed.has(node.key) ? 'retry' : null
  if (props.latest && !isOpen(node) && node.leaf.testruns > 1) return 'all'
  return moreVisible(node) && !props.loading[node.key] ? 'more' : null
}

const keys = computed(() =>
  orderedKeys(
    flat.value.filter(visible).map((node) => ({
      head: headKey(node),
      rows: leafOpen(node) ? (visibleRows(node) ?? []).map((l) => rowKey(node, l.id)) : [],
      note: footControl(node) ? noteKey(node) : null,
    })),
  ),
)
const { stop: tabStop, remember } = useListWalk(() => `testruns-grouped:${props.project}`, () => keys.value)

/** a node's own head and those above it, nearest first */
function headsOf(node: GroupNode): string[] {
  return node.path.map((_, i) => `h:${node.path.slice(0, i + 1).join(GROUP_KEY_SEP)}`).reverse()
}

const root = ref<HTMLElement | null>(null)

/** the arrows, Home and End from the stop `key`; true when the press was
 *  the walk's */
function onWalkKeydown(e: KeyboardEvent, key: string): boolean {
  const move = walkMove(e)
  if (!move) return false
  e.preventDefault()
  const to = walkTarget(keys.value, key, move)
  if (to !== null) focusWalkKey(root.value, to)
  return true
}

function onHeadKeydown(e: KeyboardEvent, node: GroupNode) {
  const arrow = headArrow(e, isOpen(node))
  if (!arrow) {
    onWalkKeydown(e, headKey(node))
    return
  }
  e.preventDefault()
  if (arrow === 'toggle') emit('toggle', node)
}

/** a narrow run row opens like the flat list's: Enter or Space on its link;
 *  the click rides the row's own `open` */
function onRunKeydown(e: KeyboardEvent, node: GroupNode, l: TestRunItem) {
  if (onWalkKeydown(e, rowKey(node, l.id))) return
  if (isOpenPress(e)) {
    e.preventDefault()
    emit('open', l.id)
  }
}

/** a wide row's link answers Enter by itself. Space presses that link, so
 *  the run opens at the link's own address (a hidden run's `?show=hidden`
 *  included) and the pane does not scroll. The row's other controls keep
 *  their Space */
function onWideRunKeydown(e: KeyboardEvent, key: string) {
  if (onWalkKeydown(e, key)) return
  const link = e.target as HTMLElement
  if (e.key !== ' ' || e.altKey || !isOpenPress(e) || !link.matches('a[data-walk]')) return
  e.preventDefault()
  link.click()
}

// ── A GROUP'S FOOT (R12a): a key press on its control takes the control
// away or moves it down, so the focus follows the read: to the first run it
// brought; while it runs, to the group's head; a read that brought none, to
// the control that stands there then, else the group's last shown run ──
let waiting: { group: string; had: Set<string> } | null = null
let settleTimer: ReturnType<typeof setTimeout> | undefined

/** read after the view's own steps of this turn: it reveals the rows one
 *  microtask after the read's flag falls */
function settleSoon() {
  clearTimeout(settleTimer)
  settleTimer = setTimeout(settle)
}

function onFootPress(e: MouseEvent, node: GroupNode) {
  // a key's click has no click count; a pointer's press moves no focus
  if (e.detail !== 0) return
  waiting = { group: node.key, had: new Set(visibleRows(node)?.map((l) => l.id)) }
  settleSoon()
}

/** the key of the walk's control that holds the focus, none outside one */
function heldKey(): string | undefined {
  return (document.activeElement?.closest('[data-walk]') as HTMLElement | null)?.dataset.walk
}

function settle() {
  const node = flat.value.find((n) => n.key === waiting?.group)
  const held = heldKey()
  // the group closed, or the reader walked or tabbed elsewhere: leave them
  const free = !document.activeElement || document.activeElement === document.body
  if (!waiting || !node || !leafOpen(node) || !(free || held === headKey(node) || held === noteKey(node))) {
    waiting = null
    return
  }
  const rows = visibleRows(node) ?? []
  const brought = rows.find((l) => !waiting!.had.has(l.id))
  const reading = !brought && !!props.loading[node.key]
  const last = rows[rows.length - 1]
  if (!reading) waiting = null
  const to = brought
    ? rowKey(node, brought.id)
    : reading
      ? headKey(node)
      : footControl(node)
        ? noteKey(node)
        : last
          ? rowKey(node, last.id)
          : headKey(node)
  focusWalkKey(root.value, to)
}

watch(
  [() => props.rows, () => props.loading, () => props.failed, () => props.shown, () => props.expanded, () => props.exhausted],
  () => {
    if (!waiting) return
    const group = waiting.group
    const node = flat.value.find((n) => n.key === group)
    // the read's flag rose: this runs before the render that disables or
    // drops the control, so the focus leaves it for the head, never the page
    if (props.loading[group]) settle()
    // a control about to leave WITHOUT a read (the last "Show n more" of a
    // group whose rows are all loaded) would take the focus to the page with
    // it: to the group's head first (the control still mounted), then the
    // timer lands it on the first run the press revealed
    else if (node && heldKey() === noteKey(node) && footControl(node) === null) {
      focusWalkKey(root.value, headKey(node))
      settleSoon()
    } else settleSoon()
  },
)
onBeforeUnmount(() => clearTimeout(settleTimer))

/** the foot's control is a stop when it is the list's one: "Show n more"
 *  is TorLoadMore's own button, so its `tabindex` is set on the element */
function setFootStop(el: HTMLElement, binding: { value: boolean }) {
  el.querySelector('button')?.setAttribute('tabindex', binding.value ? '0' : '-1')
}
const vFootStop = { mounted: setFootStop, updated: setFootStop }

// ── THE PREFETCH (design 2): a collapsed leaf's header dwells 120 ms on
// pointer enter before its fetch starts, and fetches at once on focus ──
const DWELL_MS = 120
let dwellTimer: ReturnType<typeof setTimeout> | undefined
function prefetchable(node: GroupNode): boolean {
  return !!node.leaf && !props.latest && !isOpen(node) && !(node.key in props.rows)
}
function onPointerEnter(node: GroupNode) {
  clearTimeout(dwellTimer)
  if (!prefetchable(node)) return
  dwellTimer = setTimeout(() => {
    dwellTimer = undefined
    emit('prefetch', node)
  }, DWELL_MS)
}
function onPointerLeave() {
  clearTimeout(dwellTimer)
  dwellTimer = undefined
}
function onFocusIn(node: GroupNode) {
  clearTimeout(dwellTimer)
  dwellTimer = undefined
  if (prefetchable(node)) emit('prefetch', node)
}
onBeforeUnmount(() => clearTimeout(dwellTimer))

/** the top-N footer's honesty: the LEAF groups the tree holds against the
 *  page's group total (bands are not groups; whole groups fill it) */
const showTopNote = computed(() => flattenTree(props.tree).filter((n) => n.leaf).length < props.total)
/** the indentation of a header: one --tor-space-4 step per level below 1 */
function indent(node: GroupNode): Record<string, string> {
  return { paddingLeft: `calc(12px + ${node.depth} * var(--tor-space-4))` }
}
function indentNarrow(node: GroupNode): Record<string, string> {
  return { marginLeft: `${node.depth * 16}px` }
}
</script>

<template>
  <div
    ref="root"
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
          <!-- A NUMBER HEAD STANDS ON ITS CELLS' SIDE (openspec
               fix-tables-rest, R2): Duration takes the cells' class and the
               file's th.num rule; the group head's Duration cell below
               takes num with its run rows' -->
          <th
            scope="col"
            class="num"
          >
            Duration
          </th>
          <th
            scope="col"
            class="totals-head"
          >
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
        v-for="root in tree"
        :key="root.key"
        class="gsection"
        :data-group="root.key"
      >
        <!-- ONE COLLAPSIBLE HEADER PER LEVEL, depth first: a level-1
             header on the raised surface (its whole band beneath), a
             deeper header indented one space-4 step per level -->
        <template
          v-for="node in flattenTree([root])"
          :key="node.key"
        >
          <!-- R3 (unify-defects-runs-anatomy, P13): the group head is a
               TorListRow as="tr" (L30's letter), never a hand tr; the host's
               cells ride the default slot -->
          <TorListRow
            v-if="visible(node)"
            as="tr"
            class="ghead"
            :class="{ band: node.depth === 0, leaf: !!node.leaf }"
            :data-level="node.depth + 1"
            :data-group="node.key"
            @pointerenter="onPointerEnter(node)"
            @pointerleave="onPointerLeave()"
            @focusin="onFocusIn(node), remember(headKey(node), headsOf(node).slice(1))"
            @keydown="onHeadKeydown($event, node)"
          >
            <td class="gexp">
              <button
                class="ghead-toggle tor-hit"
                type="button"
                :aria-expanded="isOpen(node)"
                :aria-controls="rowControls(node)"
                :data-testid="`group-toggle-${node.key}`"
                :tabindex="tabStop === headKey(node) ? 0 : -1"
                :data-walk="headKey(node)"
                @click="emit('toggle', node)"
              >
                <TorIcon
                  :name="isOpen(node) ? 'chevron-down' : 'chevron-right'"
                  :size="12"
                />
                <span class="tor-sr">{{ isOpen(node) ? 'Collapse' : 'Expand' }} {{ nodeLabel(node) }}</span>
              </button>
            </td>
            <td
              class="gid"
              :style="indent(node)"
            >
              <TorStatusLabel
                v-if="valueStatus(node)"
                class="gval gval-status"
                :status="valueStatus(node)!"
                :title="nodeLabel(node)"
              />
              <span
                v-else
                class="gval tor-mono"
                :class="{ novalue: isNoValue(node) }"
                :title="nodeLabel(node)"
              >{{ nodeLabelCut(node) }}</span>
              <button
                v-if="canNarrow(node)"
                class="gnarrow tor-hit"
                type="button"
                :data-testid="`group-narrow-${node.key}`"
                :tabindex="tabStop === headKey(node) ? 0 : -1"
                :aria-label="`Filter the list to the runs with no ${props.levels[node.depth]}`"
                @click.stop="emit('narrow', node)"
              >
                filter
              </button>
              <span class="gcount tor-nums">{{ runCount(node.testruns) }}</span>
              <span
                v-if="node.leaf && latest"
                class="gscope"
              >latest</span>
            </td>
            <td class="gtriage">
              <span
                v-if="node.leaf && lastStart(node)"
                class="glast tor-nums"
              >last run {{ relTime(lastStart(node)!) }}</span>
            </td>
            <td class="muted tor-nums">
              {{ lastStart(node) ? relTime(lastStart(node)!) : EMPTY_VALUE }}
            </td>
            <!-- the Duration dash on the run rows' side (fix-tables-rest, R2) -->
            <td class="muted num">
              {{ EMPTY_VALUE }}
            </td>
            <td class="gtotals">
              <TorCounterBar :counts="headerCounters(node)" />
            </td>
            <td
              class="tor-nums num grate"
              data-testid="group-rate"
            >
              {{ headerRate(node) }}
            </td>
          </TorListRow>
          <!-- the LEAF's runs (open under latest mode or once expanded),
               the first EXPAND_PAGE rows, then "Show n more" -->
          <template v-if="node.leaf && leafOpen(node)">
            <tr
              v-if="loading[node.key] && visibleRows(node) === null"
              class="gnote-row"
            >
              <td colspan="7">
                <p
                  class="gnote"
                  aria-busy="true"
                >
                  Loading runs…
                </p>
              </td>
            </tr>
            <!-- not loaded (groups past the eager cap): NOTHING — an empty
                 state here would lie (the header count is the truth) -->
            <template v-else-if="visibleRows(node) !== null">
              <tr
                v-if="!visibleRows(node)!.length"
                class="gnote-row"
              >
                <td colspan="7">
                  <p class="gnote">
                    no test runs match in this group
                  </p>
                </td>
              </tr>
              <TorListRow
                v-for="l in visibleRows(node)!"
                :id="rowDomId(node.key, l.id)"
                :key="l.id"
                as="tr"
                class="grow"
                :data-testrun="l.id"
                :data-level="node.depth + 1"
                @focusin="remember(rowKey(node, l.id), headsOf(node))"
                @keydown="onWideRunKeydown($event, rowKey(node, l.id))"
              >
                <td class="gexp" />
                <!-- EVERY CELL IS A TABLE CELL (P1-A): the flex layout lives on
                     the INNER wrapper; a td styled display: flex is no cell,
                     and two adjacent ones are wrapped into one anonymous cell
                     (the browser's table fixup) -->
                <td
                  class="idcell"
                  :style="indent(node)"
                >
                  <span class="idcell-in">
                    <TorStatusLabel :status="l.verdict || 'unknown'" />
                    <span class="idstack">
                      <RouterLink
                        class="tor-mono ref"
                        :to="runTo(l)"
                        :tabindex="tabStop === rowKey(node, l.id) ? 0 : -1"
                        :data-walk="rowKey(node, l.id)"
                        :title="`${runTitle(l)}${hasDistinctTitle(l) ? `\n${l.title}` : ''}`"
                      >{{ runRef(l) }}</RouterLink>
                      <span
                        v-if="hasDistinctTitle(l)"
                        class="reftitle"
                        :title="l.title"
                      >{{ wholeWordCut(l.title!, TITLE_MAX) }}</span>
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
                v-if="latest && !isOpen(node) && node.leaf.testruns > 1"
                class="gnote-row"
                @focusin="remember(noteKey(node), headsOf(node))"
                @keydown="onWalkKeydown($event, noteKey(node))"
                @click.capture="onFootPress($event, node)"
              >
                <td colspan="7">
                  <p class="gnote more">
                    <button
                      type="button"
                      class="tor-verb"
                      data-testid="group-show-all"
                      :tabindex="tabStop === noteKey(node) ? 0 : -1"
                      :data-walk="noteKey(node)"
                      @click="emit('toggle', node)"
                    >
                      Show all {{ node.leaf.testruns }} in this group
                    </button>
                  </p>
                </td>
              </tr>
              <!-- THE EXPAND BOUND (design 2): "Show n more" reveals the
                   loaded rows first and walks on when they run out -->
              <tr
                v-else-if="moreVisible(node)"
                class="gnote-row"
                @focusin="remember(noteKey(node), headsOf(node))"
                @keydown="onWalkKeydown($event, noteKey(node))"
                @click.capture="onFootPress($event, node)"
              >
                <td
                  v-foot-stop="tabStop === noteKey(node)"
                  colspan="7"
                  :data-walk="noteKey(node)"
                >
                  <TorLoadMore
                    :shown="visibleCount(node)"
                    :total="node.leaf.testruns"
                    :loading="!!loading[node.key]"
                    :label="`Show ${moreLeft(node)} more`"
                    :data-testid="`group-more-${node.key}`"
                    @load-more="emit('more', node)"
                  />
                </td>
              </tr>
            </template>
            <tr
              v-else-if="failed.has(node.key)"
              class="gnote-row"
              @focusin="remember(noteKey(node), headsOf(node))"
              @keydown="onWalkKeydown($event, noteKey(node))"
              @click.capture="onFootPress($event, node)"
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
                    :tabindex="tabStop === noteKey(node) ? 0 : -1"
                    :data-walk="noteKey(node)"
                    @click="emit('retry', node)"
                  >
                    Retry
                  </button>
                </p>
              </td>
            </tr>
          </template>
        </template>
      </tbody>
    </table>

    <!-- ── BELOW 1024 (D4, R-U6): the two-line rows, group by group ────
         The <ul> is an inline-size container; each header a two-line
         TorListRow (the deeper headers indented the same step), its runs
         the shared RunListRow, the notes plain list items. -->
    <ul
      v-else
      class="grows"
      data-testid="grouped-rows"
    >
      <template
        v-for="node in flat"
        :key="node.key"
      >
        <template v-if="visible(node)">
          <TorListRow
            as="li"
            separated
            class="ghead-li"
            :class="{ open: leafOpen(node), band: node.depth === 0 }"
            :lines="GROUP_LINES"
            :style="indentNarrow(node)"
            :data-group="node.key"
            :data-level="node.depth + 1"
            :data-testid="`group-${node.key}`"
            @pointerenter="onPointerEnter(node)"
            @pointerleave="onPointerLeave()"
            @focusin="onFocusIn(node), remember(headKey(node), headsOf(node).slice(1))"
            @keydown="onHeadKeydown($event, node)"
          >
            <template #title>
              <!-- the ring draws inside: the title part's overflow would clip it -->
              <button
                class="ghead-toggle tor-hit tor-ring-inset"
                type="button"
                :aria-expanded="isOpen(node)"
                :aria-controls="rowControls(node)"
                :data-testid="`group-toggle-${node.key}`"
                :tabindex="tabStop === headKey(node) ? 0 : -1"
                :data-walk="headKey(node)"
                @click="emit('toggle', node)"
              >
                <TorIcon
                  :name="isOpen(node) ? 'chevron-down' : 'chevron-right'"
                  :size="12"
                />
                <span class="tor-sr">{{ isOpen(node) ? 'Collapse' : 'Expand' }} {{ nodeLabel(node) }}</span>
              </button>
              <TorStatusLabel
                v-if="valueStatus(node)"
                class="gval gval-status"
                :status="valueStatus(node)!"
                :title="nodeLabel(node)"
              />
              <span
                v-else
                class="gval tor-mono"
                :class="{ novalue: isNoValue(node) }"
                :title="nodeLabel(node)"
              >{{ nodeLabelCut(node) }}</span>
              <button
                v-if="canNarrow(node)"
                class="gnarrow tor-hit tor-ring-inset"
                type="button"
                :data-testid="`group-narrow-${node.key}`"
                :tabindex="tabStop === headKey(node) ? 0 : -1"
                :aria-label="`Filter the list to the runs with no ${props.levels[node.depth]}`"
                @click.stop="emit('narrow', node)"
              >
                filter
              </button>
              <span
                v-if="node.leaf && latest"
                class="gscope"
              >latest</span>
            </template>
            <template #meta>
              {{ runCount(node.testruns) }}
            </template>
            <template #counts>
              <!-- under latest-per-group a LEAF's second line is the
                   recency ALONE (the opus UI review's P2): the newest run's
                   counters and rate are the row beneath, never repeated
                   above it; a band's header carries its whole sums -->
              <span
                v-if="node.leaf && lastStart(node)"
                class="glast tor-nums"
              >last run {{ relTime(lastStart(node)!) }}</span>
              <template v-else>
                <TorCounterBar :counts="headerCounters(node)" />
                <span
                  class="tor-nums grate"
                  data-testid="group-rate"
                >{{ headerRate(node) }}</span>
              </template>
            </template>
          </TorListRow>
          <template v-if="node.leaf && leafOpen(node)">
            <li
              v-if="loading[node.key] && visibleRows(node) === null"
              class="gnote-li"
            >
              <span
                class="gnote-fit"
                aria-hidden="true"
              ><TorStatusLabel :status="WIDEST_VERDICT" /></span>
              <p
                class="gnote"
                aria-busy="true"
              >
                Loading runs…
              </p>
            </li>
            <template v-else-if="visibleRows(node) !== null">
              <li
                v-if="!visibleRows(node)!.length"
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
                v-for="l in visibleRows(node)!"
                :id="rowDomId(node.key, l.id)"
                :key="l.id"
                :run="l"
                :project="project"
                :window="medianWindow"
                class="grow"
                :style="indentNarrow(node)"
                :walk-key="rowKey(node, l.id)"
                :stop="tabStop === rowKey(node, l.id)"
                @focusin="remember(rowKey(node, l.id), headsOf(node))"
                @open="(id) => emit('open', id)"
                @keydown="onRunKeydown($event, node, l)"
              />
              <li
                v-if="latest && !isOpen(node) && node.leaf.testruns > 1"
                class="gnote-li more"
                @focusin="remember(noteKey(node), headsOf(node))"
                @keydown="onWalkKeydown($event, noteKey(node))"
                @click.capture="onFootPress($event, node)"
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
                    :tabindex="tabStop === noteKey(node) ? 0 : -1"
                    :data-walk="noteKey(node)"
                    @click="emit('toggle', node)"
                  >
                    Show all {{ node.leaf.testruns }} in this group
                  </button>
                </p>
              </li>
              <li
                v-else-if="moreVisible(node)"
                v-foot-stop="tabStop === noteKey(node)"
                class="gnote-li more"
                :data-walk="noteKey(node)"
                @focusin="remember(noteKey(node), headsOf(node))"
                @keydown="onWalkKeydown($event, noteKey(node))"
                @click.capture="onFootPress($event, node)"
              >
                <span
                  class="gnote-fit"
                  aria-hidden="true"
                ><TorStatusLabel :status="WIDEST_VERDICT" /></span>
                <TorLoadMore
                  :shown="visibleCount(node)"
                  :total="node.leaf.testruns"
                  :loading="!!loading[node.key]"
                  :label="`Show ${moreLeft(node)} more`"
                  :data-testid="`group-more-${node.key}`"
                  @load-more="emit('more', node)"
                />
              </li>
            </template>
            <li
              v-else-if="failed.has(node.key)"
              class="gnote-li"
              @focusin="remember(noteKey(node), headsOf(node))"
              @keydown="onWalkKeydown($event, noteKey(node))"
              @click.capture="onFootPress($event, node)"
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
                  :tabindex="tabStop === noteKey(node) ? 0 : -1"
                  :data-walk="noteKey(node)"
                  @click="emit('retry', node)"
                >
                  Retry
                </button>
              </p>
            </li>
          </template>
        </template>
      </template>
    </ul>
    <p
      v-if="showTopNote"
      class="gnote topnote"
    >
      Showing the top {{ tree.length }} of {{ total }} groups (raise the ?top= parameter for more).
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
   alignment fix — table columns align by construction) */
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

/* ── the group header rows: the summary ON the columns ──
   A level-1 header (a band) sits on the raised surface; a deeper header
   on the pane's own, indented one space-4 step per level (the label
   cell's padding carries the step) */
.ghead td {
  padding-top: 7px;
  padding-bottom: 7px;
}
.ghead.band td {
  background: var(--color-bg-raised);
}
.ghead:not(.band) td {
  background: var(--color-bg-primary);
  border-bottom-style: dashed;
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
/* THE HOVER GUARD (fix-phone-tier-report-and-picker-defects, item 6; the
   markdown editor's landed class, `@media (hover: hover)`): a touch device
   paints `:hover` on the last tap and keeps it until a tap elsewhere — a tap
   on a head's toggle left the hover fill stuck (23 of 24 fresh contexts at
   390 and 820 touch). The query matches wherever a pointer can hover, so the
   desktop's paint is unchanged; the two BASE rules stay outside the guard
   (the controls keep their resting shape on every device). The row's hover
   rules stay unguarded: a tapped row navigates. */
@media (hover: hover) {
  .ghead-toggle:hover {
    background: var(--color-control-bg-hover);
    color: var(--color-text-primary);
  }
}
.gid {
  min-width: 200px;
  max-width: 340px;
}
.gval {
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* a plain value reads primary ink; the status anatomy (a verdict level)
   keeps the label's own rule: the dot and the word wear the status hue.
   The no value group stays muted: novalue never reads primary ink */
.gval:not(.gval-status):not(.novalue) {
  color: var(--color-text-primary);
}
/* the no value group: muted text that names itself (status and
   membership are never colour alone) */
.gval.novalue,
.ghead-li .gval.novalue {
  color: var(--color-text-muted);
}
.gnarrow {
  margin-left: var(--tor-space-2);
  padding: 0 var(--tor-space-1);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  text-decoration: underline;
  cursor: pointer;
}
@media (hover: hover) {
  .gnarrow:hover {
    background: var(--color-control-bg-hover);
    color: var(--color-text-primary);
  }
}
/* THE COARSE FLOOR (base.css's law; the UI review's F2 and F5,
   add-no-value-groups and its fix-forward): the head's two tap targets
   keep their compact visuals and reach 44 by 44 under THIS surface's
   own coarse rule — width and height BOTH (the height is this
   min-height, because the compact head sits in TorListRow's title part
   whose overflow: hidden clips .tor-hit's 44px inset down to 26px: the
   inset cannot be trusted here). base.css's own sentence for this
   path: "A surface with roomy standalone buttons opts into min-height:
   44px under its OWN coarse rule" (the Defects registry's twin,
   RegistryLane's group row). */
@media (pointer: coarse) {
  .ghead-toggle,
  .gnarrow {
    min-width: 44px;
    min-height: 44px;
  }
}
.gcount {
  margin-left: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the scope label: WHICH runs the summary describes (honesty for the
   latest-per-group statistics) */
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
/* THE TOTALS ON ONE LINE (improve-dashboards R4.4): a header's pills
   never wrap from 1024 up, and the RUN TOTALS column sizes to them (no
   max-width cap on a header: the column is as wide as its widest pills) */
.gtotals {
  white-space: nowrap;
}
.gtotals :deep(.counters) {
  flex-wrap: nowrap;
  max-width: none;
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
   carries the column's size and the flat table's refcell rhythm (4px
   vertical: the two-line identity makes the row the flat table's 45);
   the flex layout is the INNER wrapper's. A td styled display: flex is
   no table cell: the browser's fixup wrapped it and its flex neighbour
   into ONE anonymous cell */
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
   The pane keeps its border, radius and shadow; the <ul> is an
   inline-size container (RunListRow sizes its totals by the list's
   width). The group header row reads as the table's:
   the raised surface (a band) or the pane's own (a deeper level), the
   toggle leading the group's value, the scope chip after it; an open
   group's header loses its bottom hairline to its first run. */
.grows {
  container-type: inline-size;
  list-style: none;
  margin: 0;
  padding: 0;
  background: var(--color-bg-primary);
}
.ghead-li.band {
  background: var(--color-bg-raised);
  border-top: 2px solid var(--color-border-subtle);
}
.ghead-li.band:first-child {
  border-top: 0;
}
.ghead-li:not(.band) {
  background: var(--color-bg-primary);
}
.ghead-li .gval {
  font-weight: 600;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ghead-li .gval:not(.gval-status):not(.novalue) {
  color: var(--color-text-primary);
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
/* the notes START AT THE REF'S X (the opus UI review's P2): the
   widest-verdict label laid invisibly under the note is the SAME sizer
   the rows' status part takes (runs/widestVerdict.ts) */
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
