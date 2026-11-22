<script setup lang="ts">
/**
 * RegistryLane (OWNER RULING 2 / U1; V3-A R1/R6/R7/R8): the ONE list
 * pane — the former Defects / Queue / Mutes lanes collapsed into a
 * single registry, now wearing the report's left-pane anatomy:
 *
 *   R1  the PANE OWNS THE HEADER (the canvas h1 + subtitle went away):
 *       the rp-head grammar — crumb row, the "Defects" title block
 *       (--tor-text-md 600, like .rp-title), ONE count line
 *       ("3 open · 1 closed · 4 suggested · 2 muted").
 *   R6  the report's FILTER ORDER: search, then the quick row
 *       (Category ▾ · Override · Sort by), then the status chips (the
 *       ratified rp-statusrow grammar, kept in place — the Queue chip
 *       reads "Suggested" per X2).
 *   R7  Group by at the head of the rows — BUTTONS while the lane
 *       has room (fix-defect-list-ux, the owner's ask 3; the report's
 *       tree-rail pattern, ResultsTreeSidebar), the ▾ dropdown only
 *       when it does not fit (a container-query flip at 336px):
 *       None (default, flat with the chips — the advisor's Q3
 *       ruling) · Status · Category · Test case.
 *       Under Status grouping the CHIPS DROP (one control per
 *       dimension) and the rows drop their state icon (the group
 *       header carries the state). Remembered per project in
 *       sessionStorage, the report's law.
 *   R8  the List|Table toggle left the toolbar: "Show as table" lives
 *       in the pane's ⋯ menu, where the report keeps Full size and
 *       Open in Allure.
 *
 * The bulk bar adapts to the SELECTED rows' kinds (U1): defect rows
 * keep the §1.3 defect verbs, queue rows keep Confirm/Dismiss, a mixed
 * selection honestly refuses. The lane renders, arms and emits; the
 * shell owns data + actions.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import Breadcrumbs, { type CrumbSegment } from '@/components/nav/Breadcrumbs.vue'
import { useScrollFades } from '@/composables/useScrollFades'
import { projectLabel } from '@/lib/nav'
import { useSpaceNav } from '@/lib/spaceNav'
import { useProjectsStore } from '@/stores/projects'
import { useFilterEditStore } from '@/stores/filterEdit'
import RegistryRow from '@/components/defects/RegistryRow.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import MuteDefectCases, { type MuteCaseRow } from '@/components/defects/MuteDefectCases.vue'
import {
  BULK_T2_THRESHOLD,
  DEFECT_CATEGORIES,
  bulkSideEffects,
  verbFor,
  type WireState,
} from '@/components/defects/workflow'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import type { DefectTimelines } from '@/components/defects/overview/defectOverview'
import {
  CHIP_LABELS,
  GROUP_BY_OPTIONS,
  REGISTRY_CHIPS,
  defaultExpandedKeys,
  describeChips,
  groupRegistryRows,
  rowSelectable,
  type RegistryChip,
  type RegistryGroupBy,
  type UnifiedRow,
} from '@/components/defects/registryRows'

const props = defineProps<{
  project: string
  rows: UnifiedRow[]
  /** the active chip set (empty = Total) */
  chips: ReadonlySet<RegistryChip>
  /** per-chip badge counts (U3: one source, fed by the shell) */
  chipCounts: Record<RegistryChip, number>
  /** the Total badge's number */
  totalCount: number
  /** the server's honest totals, for the page note */
  pageTotals: {
    open: number
    closed: number
    queue: number
    muted: number
    shownOpen: number
    shownClosed: number
    shownQueue: number
    shownMuted: number
  }
  search: string
  /** the structured filter (fix-defects-surfaces task 2): ?filter=,
   * the defects context — the shell owns the URL write */
  filter: string
  /** the filter's server-parse 400 (inline in the bar, '' = none) */
  filterError: string
  /** R6: the Category quick filter ('' = all) */
  cat: string
  /** R6: the Override quick filter (on = only override-matched rows) */
  override: boolean
  sortKey: RegistrySortKey
  sortDir: 'asc' | 'desc'
  selectedIds: Set<string>
  /** the row whose detail pane is open (any kind) */
  selectedRowId: string
  /** the j/k cursor row id */
  cursorId: string
  /** id of the in-flight action (disables its controls) */
  acting: string
  allShownSelected: boolean
  /** the union of linked cases for the bulk Mute… (null = closed) */
  bulkMuteCases: MuteCaseRow[] | null
  bulkMuteLoading: boolean
  /** 'list' = split pane rows; 'table' = the full-width table (A1) */
  view: 'list' | 'table'
  /** ONE SHELL (fix-one-shell M4): the pane crumbbar renders ONLY on
   *  the bare mount (?nav=0 — no app shell, no topbar trail); with the
   *  shell present the breadcrumb lives in the top bar */
  bare?: boolean
  /** the batched timeline feed (S0) — the rows' sparkline source */
  timelines: DefectTimelines
}>()

const emit = defineEmits<{
  /** a chip toggled (the shell owns the set law) */
  chip: [c: RegistryChip]
  /** Total clicked: clear the set back to the empty selection */
  'chip-clear': []
  'update:search': [v: string]
  /** the structured filter changed (the shell writes ?filter=) */
  'update:filter': [v: string]
  /** R6: the Category quick filter ('' clears) */
  'update:cat': [v: string]
  /** R6: the Override quick filter toggled */
  'toggle-override': []
  /** the visible `?` trigger: the shell owns the sheet's state */
  'toggle-help': []
  sort: [k: RegistrySortKey]
  'toggle-row': [row: UnifiedRow, on: boolean]
  'toggle-all': [on: boolean]
  /** sub-threshold bulk: rides the T1 engine (hold + Undo) */
  'bulk-transition': [to: string]
  /** threshold bulk: the T2 strip confirmed it — send NOW, no undo */
  'bulk-transition-now': [to: string]
  'bulk-category': [category: string]
  /** the registry MERGE verb (add-triage-fingerprint-scope): N selected
   *  defects, one survivor — the shell runs the ATOMIC merge endpoint
   *  per non-survivor (occurrences carried) */
  'bulk-merge': [survivorId: string, sourceIds: string[]]
  /** queue Merge: the medium-tier candidates merge (attach + case link)
   *  into their own candidate defects behind the T2 strip */
  'queue-merge': [ids: string[]]
  'bulk-mute-open': []
  'bulk-mute-done': []
  /** queue bulk (§1.3): T1 under the threshold, the strip at 10+ */
  'queue-bulk': [action: 'confirm' | 'dismiss', ids: string[], until?: number]
  clear: []
  open: [row: UnifiedRow]
  'set-cursor': [id: string]
  /** U2 (table anatomy): a row's primary verb fired */
  primary: [row: UnifiedRow]
  view: [v: 'list' | 'table']
}>()

// --- R1: the pane head — the report's rp-head grammar -----------------------

const projectsStore = useProjectsStore()
const { projectParams } = useSpaceNav()
const projectName = computed(() => projectLabel(props.project, projectsStore.items))
const crumbSegments = computed<CrumbSegment[]>(() => [
  { label: 'Projects', to: { name: 'dashboard' }, icon: 'projects', title: 'All projects' },
  {
    label: projectName.value,
    to: { name: 'testruns', params: projectParams(props.project) },
    title: `Test runs of ${projectName.value}`,
  },
  { label: 'Defects' },
])

/** the count line: one honest sentence over the chip counts (the
 *  non-zero segments in lifecycle order; zeros stay unsaid) */
const countLine = computed(() => {
  const parts: string[] = []
  if (props.chipCounts.open) parts.push(`${props.chipCounts.open} open`)
  if (props.chipCounts.closed) parts.push(`${props.chipCounts.closed} closed`)
  if (props.chipCounts.queue) parts.push(`${props.chipCounts.queue} suggested`)
  if (props.chipCounts.dismissed) parts.push(`${props.chipCounts.dismissed} dismissed`)
  if (props.chipCounts.muted) parts.push(`${props.chipCounts.muted} muted`)
  return parts.join(' · ') || 'no rows yet'
})

// --- R8: the ⋯ menu (the List|Table toggle's new home) -----------------------

const moreMenuOpen = ref(false)
const moreBtnEl = ref<HTMLButtonElement | null>(null)
const moreItemEls = useTemplateRef<HTMLButtonElement[]>('moreItemEls')

function toggleMoreMenu() {
  moreMenuOpen.value = !moreMenuOpen.value
  if (moreMenuOpen.value) void nextTick(() => (moreItemEls.value?.[0] ?? moreBtnEl.value)?.focus())
}

function onMorePick(v: 'list' | 'table') {
  moreMenuOpen.value = false
  emit('view', v)
  moreBtnEl.value?.focus()
}

// --- the shared popover-key law (arrows rove, Esc closes + returns focus) ----

function popoverKey(items: () => HTMLButtonElement[], close: () => void, restore: () => void) {
  return (e: KeyboardEvent) => {
    if (e.key === 'Escape') {
      close()
      restore()
      e.preventDefault()
      e.stopPropagation() // this Escape closes the menu, not the detail
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      const list = items()
      if (!list.length) return
      e.preventDefault()
      e.stopPropagation() // the pane's own arrows stay free
      const i = list.findIndex((b) => b === document.activeElement)
      const step = e.key === 'ArrowDown' ? 1 : -1
      list[i < 0 ? 0 : (i + step + list.length) % list.length]?.focus()
    }
  }
}

const onMoreKey = popoverKey(
  () => moreItemEls.value ?? [],
  () => (moreMenuOpen.value = false),
  () => moreBtnEl.value?.focus(),
)
function onMoreFocusOut(e: FocusEvent) {
  if (!moreMenuOpen.value) return
  const to = e.relatedTarget as HTMLElement | null
  if (!to || !to.closest?.('.rl-menuwrap')) moreMenuOpen.value = false
}

// --- R6: the quick row — Category ▾ · Override · Sort ------------------------

const catMenuOpen = ref(false)
const catBtnEl = ref<HTMLButtonElement | null>(null)
const catItemEls = useTemplateRef<HTMLButtonElement[]>('catItemEls')

// THE CLIPPING FIX (fix-defects-surfaces task 4): the Category popup
// TELEPORTS TO BODY — fixed under its trigger, left-aligned so it
// opens over the pane's open side, clamped to the viewport. The old
// in-pane popup right-aligned under the button and extended LEFT past
// the pane's edge, where the lane's overflow clipped it against the
// rail. Body-level, it paints above BOTH — the MilestonesTable
// row-menu law: focus moves in on open (preventScroll), Escape
// returns it to the trigger, ANY scroll repositions (or closes when
// the anchor leaves the viewport), an outside pointerdown closes.
const catMenuStyle = ref<Record<string, string>>({})
const catMenuEl = useTemplateRef<HTMLElement>('catMenuEl')

function positionCatMenu() {
  const btn = catBtnEl.value
  if (!btn) return
  const r = btn.getBoundingClientRect()
  const width = catMenuEl.value?.offsetWidth || 170
  // left-aligned under the trigger; clamped so the menu never leaves
  // the viewport's right edge (the one honest bound a fixed popup has)
  const left = Math.min(Math.max(8, Math.round(r.left)), Math.max(8, window.innerWidth - width - 8))
  catMenuStyle.value = {
    top: `${Math.round(r.bottom) + 4}px`,
    left: `${left}px`,
  }
}

function toggleCatMenu() {
  if (catMenuOpen.value) {
    catMenuOpen.value = false
    return
  }
  catMenuOpen.value = true
  void nextTick(() => {
    positionCatMenu()
    // the popover law: opening a menu moves focus INTO it (the menu
    // lives at body level — far from the trigger in tab order). The
    // query goes through the DOCUMENT: the menu is a body citizen now
    // (its class is this surface's own), and a teleported node's
    // template ref is only a promise the stubbed test mounts break.
    // preventScroll: the browser's focus-scroll would trip the
    // scroll-tracker below and slam the menu shut the instant it opens
    document
      .querySelector<HTMLElement>('.rl-cat-fixed button.rl-pop-item:not(:disabled)')
      ?.focus({ preventScroll: true })
  })
}

/** ANY scroll (the lane's rows, the page, anything) repositions the
 *  menu under its trigger — or closes it when the anchor left the
 *  viewport (the sticky-popover law; a detached menu is a lie) */
function onCatScroll() {
  if (!catMenuOpen.value) return
  const btn = catBtnEl.value
  if (!btn) return
  const r = btn.getBoundingClientRect()
  if (r.bottom < 0 || r.top > window.innerHeight || r.right < 0 || r.left > window.innerWidth) {
    catMenuOpen.value = false
  } else {
    positionCatMenu()
  }
}

/** a pointerdown outside the trigger AND the teleported menu closes */
function onCatDocPointerdown(e: PointerEvent) {
  if (!catMenuOpen.value) return
  const t = e.target as Node
  if (catBtnEl.value?.contains(t) || catMenuEl.value?.contains(t)) return
  catMenuOpen.value = false
}

watch(catMenuOpen, (on) => {
  if (on) {
    window.addEventListener('scroll', onCatScroll, true)
    document.addEventListener('pointerdown', onCatDocPointerdown)
  } else {
    window.removeEventListener('scroll', onCatScroll, true)
    document.removeEventListener('pointerdown', onCatDocPointerdown)
  }
})
onBeforeUnmount(() => {
  window.removeEventListener('scroll', onCatScroll, true)
  document.removeEventListener('pointerdown', onCatDocPointerdown)
})

const onCatKey = popoverKey(
  () => catItemEls.value ?? [],
  () => (catMenuOpen.value = false),
  () => catBtnEl.value?.focus(),
)
function onCatFocusOut(e: FocusEvent) {
  if (!catMenuOpen.value) return
  const to = e.relatedTarget as HTMLElement | null
  // relatedTarget null = focus left the DOCUMENT (window blur) — the
  // menu waits (Esc/outside-pointerdown/scroll own the close); a real
  // in-page focus move always carries the target, and THAT is the
  // question: did focus stay on the trigger, the wrap or the menu body
  if (!to) return
  if (!(to.closest?.('.rl-catwrap') || catMenuEl.value?.contains(to))) catMenuOpen.value = false
}

/** the menu's categories: the known vocabulary plus whatever the
 *  loaded rows actually carry (never a category no row owns) */
const categories = computed(() => {
  const set = new Set<string>(DEFECT_CATEGORIES)
  for (const r of props.rows) {
    const c = r.defect?.category ?? r.suggestion?.category
    if (c) set.add(c)
  }
  return [...set].sort()
})

function pickCategory(c: string) {
  catMenuOpen.value = false
  emit('update:cat', c)
  catBtnEl.value?.focus()
}

const catLabel = computed(() => (props.cat ? props.cat.charAt(0).toUpperCase() + props.cat.slice(1) : 'Category'))

// --- the sort menu (A2, the report's link-style trigger) ---------------------

const SORT_LABELS: Record<RegistrySortKey, string> = {
  title: 'Title',
  category: 'Category',
  occurrences: 'Occurrences',
  cases: 'Cases',
  age: 'Age',
  lastFound: 'Last seen',
  updated: 'Updated',
}
/** the designed menu items (A2); Title/Category stay table-header-only
 *  but must still label the button honestly if set from the table */
const SORT_MENU: readonly RegistrySortKey[] = ['lastFound', 'occurrences', 'cases', 'age', 'updated']

const sortMenuOpen = ref(false)
const sortBtnEl = ref<HTMLButtonElement | null>(null)
/** the v-for menu item refs (the roving focus targets) */
const sortItemEls = useTemplateRef<HTMLButtonElement[]>('sortItemEls')

function onDocClick(e: MouseEvent) {
  const t = e.target as HTMLElement
  if (!t?.closest?.('.sortwrap')) sortMenuOpen.value = false
  if (!t?.closest?.('.rl-menuwrap')) moreMenuOpen.value = false
  // the Category menu is TELEPORTED (task 4): its body sits outside
  // .rl-catwrap — both must keep it open
  if (!t?.closest?.('.rl-catwrap') && !catMenuEl.value?.contains(t)) catMenuOpen.value = false
  if (!t?.closest?.('.rl-groupwrap')) groupMenuOpen.value = false
}

function focusSortBtn() {
  sortBtnEl.value?.focus()
}

const onSortKey = popoverKey(
  () => sortItemEls.value ?? [],
  () => (sortMenuOpen.value = false),
  focusSortBtn,
)

/** opening the menu moves focus in (the checked item when set) */
function toggleSortMenu() {
  sortMenuOpen.value = !sortMenuOpen.value
  if (sortMenuOpen.value)
    void nextTick(() => {
      const items = sortItemEls.value ?? []
      const checked = items.findIndex((b) => b?.getAttribute('aria-checked') === 'true')
      ;(items[checked >= 0 ? checked : 0] ?? sortBtnEl.value)?.focus()
    })
}

function onSortFocusOut(e: FocusEvent) {
  if (!sortMenuOpen.value) return
  const to = e.relatedTarget as HTMLElement | null
  if (!to || !to.closest?.('.sortwrap')) sortMenuOpen.value = false
}

onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))

// --- R7: Group by — the tree-menu-btn grammar at the head of the rows --------

const GROUP_SESSION_KEY = (p: string) => `tor.defects.groupBy:${p}`

function loadGroupBy(): RegistryGroupBy {
  try {
    const v = sessionStorage.getItem(GROUP_SESSION_KEY(props.project))
    return GROUP_BY_OPTIONS.some((o) => o.value === v) ? (v as RegistryGroupBy) : 'none'
  } catch {
    return 'none' // no storage: the session default (flat) stands
  }
}

/** default FLAT with the chips (the advisor's Q3 ruling: Status is
 *  opt-in, never the resting posture) */
const groupBy = ref<RegistryGroupBy>(loadGroupBy())
const groupMenuOpen = ref(false)
const groupBtnEl = ref<HTMLButtonElement | null>(null)
const groupItemEls = useTemplateRef<HTMLButtonElement[]>('groupItemEls')

const groupLabel = computed(
  () => GROUP_BY_OPTIONS.find((o) => o.value === groupBy.value)?.label ?? 'None',
)

const onGroupKey = popoverKey(
  () => groupItemEls.value ?? [],
  () => (groupMenuOpen.value = false),
  () => groupBtnEl.value?.focus(),
)
function onGroupFocusOut(e: FocusEvent) {
  if (!groupMenuOpen.value) return
  const to = e.relatedTarget as HTMLElement | null
  if (!to || !to.closest?.('.rl-groupwrap')) groupMenuOpen.value = false
}

function pickGroup(v: RegistryGroupBy) {
  groupMenuOpen.value = false
  groupBy.value = v
  try {
    sessionStorage.setItem(GROUP_SESSION_KEY(props.project), v)
  } catch {
    /* no storage: the choice still holds for this session */
  }
  groupBtnEl.value?.focus()
}

/** the rows, grouped client-side (no backend); root rows (rows with no
 *  group key on the wire) render AFTER the groups as flat leaves —
 *  never an "Unknown" group (the parity law) */
const grouped = computed(() => groupRegistryRows(props.rows, groupBy.value))

/** the expanded group keys: Suggested + Open by default under Status
 *  (R7), every group under the other groupings; collapses are the
 *  user's own and survive data reloads */
const expanded = ref<Set<string>>(defaultExpandedKeys(groupBy.value, grouped.value.groups))
/** keys the user collapsed THEMSELVES: their collapse survives a
 *  data reload (a group emptying and returning), so a late-landing
 *  reload never re-opens what they closed */
const userCollapsed = new Set<string>()
watch(groupBy, () => {
  userCollapsed.clear()
  expanded.value = defaultExpandedKeys(groupBy.value, grouped.value.groups)
})
// the review round's minor: the defaults must also apply to groups
// that FIRST APPEAR after mount (the async feed landing, a reload,
// a state materializing mid-session) — not only when the grouping
// menu is used. A NEW key follows the default law unless the user
// collapsed it themselves; an EXISTING key keeps its current state.
watch(grouped, (g, prev) => {
  const known = new Set((prev?.groups ?? []).map((x) => x.key))
  let changed = false
  const next = new Set(expanded.value)
  for (const key of defaultExpandedKeys(groupBy.value, g.groups)) {
    if (!known.has(key) && !userCollapsed.has(key) && !next.has(key)) {
      next.add(key)
      changed = true
    }
  }
  if (changed) expanded.value = next
})

function toggleGroup(key: string) {
  const next = new Set(expanded.value)
  if (next.has(key)) {
    next.delete(key)
    userCollapsed.add(key)
  } else {
    next.add(key)
    userCollapsed.delete(key)
  }
  expanded.value = next
}

/** grouping + collapsing reorder the RENDER; the j/k cursor and the
 *  pager walk the shell's flat list, so focus targets by id */
const rootEl = ref<HTMLElement | null>(null)

/** attribute-selector-safe id (CSS.escape is unavailable under jsdom;
 *  ids are server tokens — quoting the two selector-significant chars
 *  is sufficient and dependency-free) */
function attrSel(v: string): string {
  return v.replace(/\\/g, '\\\\').replace(/"/g, '\\"')
}

function focusRow(id: string) {
  const q = `[data-row-id="${attrSel(id)}"]`
  const el = rootEl.value?.querySelector(`${q} .dopen`)
  if (el) {
    ;(el as HTMLElement).focus()
    return
  }
  // the row may sit inside a collapsed group: expand its group (never
  // toggle — an expanded group must never collapse under j/k), focus
  const holder = grouped.value.groups.find((g) => g.rows.some((r) => r.id === id))
  if (holder && !expanded.value.has(holder.key)) {
    const next = new Set(expanded.value)
    next.add(holder.key)
    expanded.value = next
    void nextTick(() =>
      (rootEl.value?.querySelector(`${q} .dopen`) as HTMLElement | null)?.focus(),
    )
  }
}

// --- the ONE keymap's lane hooks (keymap.ts) ----------------------------------

const searchModel = computed({
  get: () => props.search,
  set: (v: string) => emit('update:search', v),
})

/** THE unified filter shell (fix-filter-round-2, task 6a): the
 *  defects search is TorFilter mode="text" — the same 32px shell as
 *  every filterable surface (search glyph, input, clear), the ?q=
 *  behavior unchanged. RSQL mode arrives when the server exposes
 *  defect fields (the recorded follow-up). */
const searchFilter = ref<InstanceType<typeof TorFilter> | null>(null)

/* ── fix-mobile-report (the owner's ask 9: "similar issues for defect
 * view"): the compact filter band — the quick row and the status
 * chip row become touch-scroll strips with the same edge-fade
 * affordance the report's rows wear, and the head's count line
 * folds away once the rows scroll (the report's rp-scrolled law;
 * rows win the viewport). */
const rlQuickEl = ref<HTMLElement | null>(null)
const rlQuickFade = useScrollFades(rlQuickEl)
const chipRowEl = ref<HTMLElement | null>(null)
const chipRowFade = useScrollFades(chipRowEl)
const laneScrollEl = ref<HTMLElement | null>(null)
const laneScrolled = ref(false)
function onLaneScroll() {
  const past = (laneScrollEl.value?.scrollTop ?? 0) > 24
  if (past !== laneScrolled.value) laneScrolled.value = past
}

/** THE structured filter beside the search (fix-defects-surfaces
 *  task 2): the server now exposes the defect fields — the same
 *  TorFilter in RSQL mode, context=defects (status, category, test
 *  case, test run). Its own 32px bar, one row under the search (the
 *  pane's width law: two half-width bars cannot carry filter chips;
 *  the cluster keeps the report's vertical order — search, filter,
 *  quick row, chips). While its popovers/editing overlay are open the
 *  shared filterEdit store carries the signal (overlayOpen below). */
const filterEdit = useFilterEditStore()

/** the overlay guard's lane half: the menus, an armed T2 strip, the
 *  category row or the bulk mute surface — while one is open the
 *  shell's keymap yields (only '?' and Esc stay live) */
function overlayOpen(): boolean {
  return (
    filterEdit.editing ||
    sortMenuOpen.value ||
    moreMenuOpen.value ||
    catMenuOpen.value ||
    groupMenuOpen.value ||
    !!stripTo.value ||
    !!queueBulkStrip.value ||
    !!queueMergeStrip.value ||
    mergeOpen.value ||
    catOpen.value ||
    !!props.bulkMuteCases
  )
}

defineExpose({
  focusSearch: () => searchFilter.value?.focus(),
  focusRow,
  overlayOpen,
  escClose,
})

/** the Esc ladder's lane rung: close this pane's own open things
 *  (every strip and menu at once), never the detail under them */
function escClose(): boolean {
  let closed = false
  for (const close of [
    () => (sortMenuOpen.value ? ((sortMenuOpen.value = false), true) : false),
    () => (moreMenuOpen.value ? ((moreMenuOpen.value = false), true) : false),
    () => (catMenuOpen.value ? ((catMenuOpen.value = false), true) : false),
    () => (groupMenuOpen.value ? ((groupMenuOpen.value = false), true) : false),
    () => (stripTo.value ? ((stripTo.value = ''), true) : false),
    () => (queueBulkStrip.value ? ((queueBulkStrip.value = ''), true) : false),
    () => (queueMergeStrip.value ? ((queueMergeStrip.value = ''), true) : false),
    () => (mergeOpen.value ? ((mergeOpen.value = false), true) : false),
    () => (catOpen.value ? ((catOpen.value = false), true) : false),
    () => (props.bulkMuteCases ? (emit('bulk-mute-done'), true) : false),
  ]) {
    if (close()) closed = true
  }
  return closed
}

// --- the bulk bar (§1.3): kind-aware since U1 ----------------------------

const selectedRows = computed(() => props.rows.filter((r) => props.selectedIds.has(r.id)))
const selectedDefects = computed(() =>
  selectedRows.value.filter((r) => r.kind === 'defect' && r.defect),
)
const selectedSuggestions = computed(() =>
  selectedRows.value.filter((r) => r.kind === 'queue' && r.suggestion),
)
/** a mixed selection has no honest bulk verb — refuse, never guess */
const mixedSelection = computed(
  () => selectedDefects.value.length > 0 && selectedSuggestions.value.length > 0,
)
const isT2 = computed(() => selectedRows.value.length >= BULK_T2_THRESHOLD)
/** the armed T2 strip's verb target ('' = none) */
const stripTo = ref<'' | WireState>('')
const catOpen = ref(false)
const mergeOpen = ref(false)
const mergeSurvivor = ref<string | null>(null)

const busy = computed(() => props.acting === 'bulk')

// --- queue bulk (the retired QueueLane's bar, same tiers) ----------------

const queueSelectedCount = computed(() => selectedSuggestions.value.length)
const queueBulkStrip = ref<'' | 'confirm' | 'dismiss'>('')
const queueIsT2 = computed(() => queueSelectedCount.value >= BULK_T2_THRESHOLD)
// the bulk dismiss's resurface choice (fix-suggestion-lifecycle S3 +
// the code review's P1-3: the until-date rides EVERY dismiss surface)
type BulkExpiry = 'never' | '7d' | '30d' | 'custom'
const queueBulkExpiry = ref<BulkExpiry>('never')
const queueBulkDate = ref('')

function queueBulkUntilMs(): number | undefined {
  const DAY = 86_400_000
  if (queueBulkStrip.value !== 'dismiss') return undefined
  if (queueBulkExpiry.value === '7d') return Date.now() + 7 * DAY
  if (queueBulkExpiry.value === '30d') return Date.now() + 30 * DAY
  if (queueBulkExpiry.value === 'custom' && queueBulkDate.value) {
    const t = new Date(`${queueBulkDate.value}T23:59:59`).getTime()
    return Number.isFinite(t) ? t : 0
  }
  return undefined
}

function onQueueBulk(action: 'confirm' | 'dismiss') {
  if (!queueSelectedCount.value) return
  queueBulkExpiry.value = 'never'
  queueBulkDate.value = ''
  if (queueIsT2.value) {
    queueBulkStrip.value = action
    return
  }
  emit('queue-bulk', action, selectedSuggestions.value.map((r) => r.id))
}

function confirmQueueBulkStrip() {
  const action = queueBulkStrip.value
  const until = queueBulkUntilMs()
  queueBulkStrip.value = ''
  if (!action || !queueSelectedCount.value) return
  emit('queue-bulk', action, selectedSuggestions.value.map((r) => r.id), until || undefined)
}

const queueBulkCopy = computed(() => {
  const n = queueSelectedCount.value
  const verb = queueBulkStrip.value === 'confirm' ? 'Confirm' : 'Dismiss'
  const tail =
    queueBulkStrip.value === 'confirm'
      ? 'Each creates or attaches a defect and mutes its case.'
      : `The failures stay unassigned. New failures of these shapes stay quiet and open no new suggestions${
          queueBulkExpiry.value === 'never' || (queueBulkExpiry.value === 'custom' && !queueBulkDate.value)
            ? '; each row reopens from the registry\'s Dismissed filter.'
            : '; each row resurfaces on its own after the chosen date.'
        }`
  return `${verb} ${n} suggestion${n === 1 ? '' : 's'}. ${tail}`
})

// --- the defect bulk verbs (unchanged §1.3) -------------------------------

const mergePair = computed(() =>
  selectedDefects.value.filter((d) => ['new', 'known', 'fixed'].includes(d.defect!.state)),
)
const mergeSource = computed(() => mergePair.value.find((d) => d.id !== mergeSurvivor.value) ?? null)
const mergeTarget = computed(() => mergePair.value.find((d) => d.id === mergeSurvivor.value) ?? null)

/** the §1.3 bulk verb: the §1.1 verb vocabulary applied to N rows */
function bulkVerb(to: string): string {
  return verbFor('new', to)
}

function onBulk(to: string) {
  if (isT2.value) {
    stripTo.value = to as WireState
    return
  }
  emit('bulk-transition', to)
}

/** the N-way merge confirm: every selected defect EXCEPT the picked
 *  survivor merges into it (the shell loops the atomic endpoint). */
function confirmBulkMerge() {
  const tgt = mergeTarget.value
  if (!tgt || mergePair.value.length < 2) return
  mergeOpen.value = false
  const sources = mergePair.value.filter((d) => d.id !== tgt.id).map((d) => d.id)
  emit('bulk-merge', tgt.id, sources)
}

// --- queue Merge (add-triage-fingerprint-scope) ---------------------------

const queueMergeable = computed(() =>
  selectedSuggestions.value.filter(
    (r) => r.suggestion!.kind === 'fingerprint' && r.suggestion!.confidence === 'medium' && !!r.suggestion!.defectId,
  ),
)
/** a queue selection can Merge ONLY when every selected row is a
 *  medium-tier candidate (a mixed tier selection refuses honestly:
 *  Confirm covers the rest) */
const queueMergeOnly = computed(
  () => selectedSuggestions.value.length > 1 && queueMergeable.value.length === selectedSuggestions.value.length,
)
const queueMergeStrip = ref('')

function onQueueMerge() {
  if (!queueMergeOnly.value || !queueMergeable.value.length) return
  queueMergeStrip.value = 'merge'
}

function confirmQueueMergeStrip() {
  if (queueMergeStrip.value !== 'merge' || !queueMergeable.value.length) {
    queueMergeStrip.value = ''
    return
  }
  queueMergeStrip.value = ''
  emit('queue-merge', queueMergeable.value.map((r) => r.id))
}

const queueMergeCopy = computed(() => {
  const n = queueMergeable.value.length
  return `Merge ${n} suggestion${n === 1 ? '' : 's'}. Each attaches its occurrence and links its case to its own candidate defect. No fingerprint is rewritten.`
})

/** the §1.3 bulk T2 copy: "<Verb> <n> defects. <aggregate side effects>." */
const stripCopy = computed(() => {
  const n = selectedDefects.value.length
  const to = stripTo.value
  if (!to) return ''
  const verb = bulkVerb(to)
  return `${verb} ${n} defect${n === 1 ? '' : 's'}. ${bulkSideEffects(to)}`
})

function confirmBulkStrip() {
  const to = stripTo.value
  stripTo.value = ''
  emit('bulk-transition-now', to)
}

function sortAria(k: RegistrySortKey): 'ascending' | 'descending' | undefined {
  return props.sortKey === k ? (props.sortDir === 'desc' ? 'descending' : 'ascending') : undefined
}

// --- honesty: what the loaded page is, per source --------------------------

/** every chip but Total caps its source page (queue 25, mutes 10,
 *  defects 30/60): the note names the first page of the set the chips
 *  select, never "all" */
const pageNote = computed(() => {
  const t = props.pageTotals
  const parts: string[] = []
  const chipOn = (c: RegistryChip) => props.chips.has(c)
  const statesOnly = !chipOn('queue') && !chipOn('muted')
  if (statesOnly || chipOn('open')) {
    if (t.open > t.shownOpen) parts.push(`open: first ${t.shownOpen} of ${t.open}`)
  }
  if (statesOnly || chipOn('closed')) {
    if (t.closed > t.shownClosed) parts.push(`closed: first ${t.shownClosed} of ${t.closed}`)
  }
  if (chipOn('queue') && t.queue > t.shownQueue) parts.push(`queue: first ${t.shownQueue} of ${t.queue}`)
  if (chipOn('muted') && t.muted > t.shownMuted) parts.push(`mutes: first ${t.shownMuted} of ${t.muted}`)
  return parts.join(' · ')
})

/** the empty state names the composition honestly (U1) */
const emptyText = computed(() => {
  const set = describeChips(props.chips)
  if (!props.chips.size)
    return 'Nothing here yet: defects appear when a suggestion is confirmed, mutes when cases are muted.'
  if (props.chips.has('muted') && props.chips.has('closed') && !props.chips.has('queue') && !props.chips.has('open'))
    return 'No rows: a defect-driven mute lifts the moment its defect closes, so a mute can never be closed.'
  const via = `${props.search ? ' the search' : ''}${props.filter ? ' the filter' : ''}` || ' the filters'
  return `No ${set} rows match${via}.`
})

/** R1: with no filters active, the empty state also carries the
 *  explainer the canvas subtitle used to hold */
const showExplainer = computed(
  () => !props.rows.length && !props.chips.size && !props.search && !props.cat && !props.override,
)
</script>

<template>
  <div
    ref="rootEl"
    class="lane"
  >
    <!-- R1: the PANE HEAD, the report's rp-head grammar — the canvas h1
         and its 3-line subtitle are gone (the left pane owns the
         header; the explainer moved to the empty state and the ?
         sheet). ONE SHELL (fix-one-shell M4): the crumbbar renders
         only on the bare mount — with the app shell the top bar
         carries Projects › project › Defects and the pane starts
         below it. -->
    <header class="rl-head">
      <div
        v-if="bare"
        class="rl-crumbbar"
      >
        <Breadcrumbs
          testid="defects-breadcrumb"
          :segments="crumbSegments"
        />
      </div>
      <div class="rl-headrow">
        <h1
          class="rl-title"
          title="Defects"
        >
          Defects
        </h1>
        <span class="rl-head-spacer" />
        <!-- the cheat sheet's visible trigger (X11: the sheet is the
             explainer's other home); `?` stays the keyboard path -->
        <button
          class="rl-iconbtn"
          type="button"
          title="Keyboard shortcuts (?)"
          aria-label="Keyboard shortcuts"
          aria-keyshortcuts="?"
          data-testid="registry-help"
          @click="emit('toggle-help')"
        >
          <TorIcon
            name="help"
            :size="14"
          />
        </button>
        <!-- R8: the ⋯ menu — the List|Table toggle's new home -->
        <span
          class="rl-menuwrap"
          @keydown="onMoreKey"
          @focusout="onMoreFocusOut"
        >
          <button
            ref="moreBtnEl"
            type="button"
            class="rl-iconbtn"
            data-testid="registry-menu"
            aria-label="Registry menu"
            title="More actions"
            aria-haspopup="menu"
            :aria-expanded="moreMenuOpen"
            @click="toggleMoreMenu()"
          >
            <TorIcon
              name="more"
              :size="16"
            />
          </button>
          <div
            v-if="moreMenuOpen"
            class="rl-pop rl-pop-right rl-menu"
            role="menu"
            aria-label="Registry actions"
          >
            <button
              v-if="view === 'list'"
              ref="moreItemEls"
              type="button"
              class="rl-menu-item"
              role="menuitem"
              data-testid="view-table"
              title="The full-width sortable table"
              @click="onMorePick('table')"
            >
              Show as table
            </button>
            <button
              v-else
              ref="moreItemEls"
              type="button"
              class="rl-menu-item"
              role="menuitem"
              data-testid="view-list"
              title="Two-line rows beside the detail or overview"
              @click="onMorePick('list')"
            >
              Show as list
            </button>
          </div>
        </span>
      </div>
      <p
        class="rl-count tor-nums"
        data-testid="registry-count-line"
      >
        {{ countLine }}
      </p>
    </header>

    <!-- R6: the FILTER CLUSTER in the report's order — search, quick
         row, then the status chips (all fixed; the rows scroll) -->
    <div class="rl-controls">
      <!-- 1. the search: THE one filter shell, text mode (the report's
           rp-search grammar — 32px, glyph + input + clear) -->
      <TorFilter
        ref="searchFilter"
        class="rl-search"
        :filter="searchModel"
        mode="text"
        placeholder="Search defects, messages, test cases…"
        label="Find by title, message or case"
        testid="defect-search"
        aria-keyshortcuts="/"
        @update:filter="searchModel = $event"
      />

      <!-- 1b. THE STRUCTURED FILTER BESIDE THE SEARCH
           (fix-defects-surfaces task 2): the same TorFilter in RSQL
           mode, context=defects — status, category, test case and the
           TESTRUN dimension (only defects from one test run), the
           picker + named tokens + expert lane every filter surface
           shares. The status pills below stay the status quick shape
           (the design decision); this bar carries the full grammar.
           One row under the search: the pane's width law (240-560px)
           leaves no room for two half-width bars to carry chips. -->
      <TorFilter
        class="rl-filter"
        :filter="filter"
        :error="filterError"
        context="defects"
        :project="project"
        placeholder="Filter defects: status, category, test case, test run"
        label="Filter defects by status, category, test case or test run"
        testid="defect-filter"
        @update:filter="emit('update:filter', $event)"
      />

      <!-- 2. the quick row: select-all · Category ▾ · Override · Sort -->
      <div
        ref="rlQuickEl"
        class="rl-quick"
        :data-scroll="rlQuickFade"
      >
        <input
          v-if="view === 'list' && rows.length"
          type="checkbox"
          class="checkbox"
          :checked="allShownSelected"
          aria-label="Select all shown rows"
          data-testid="bulk-all"
          @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
        >
        <span
          class="rl-catwrap"
          @keydown="onCatKey"
          @focusout="onCatFocusOut"
        >
          <button
            ref="catBtnEl"
            type="button"
            class="rl-qbtn"
            :class="{ on: !!cat }"
            :aria-expanded="catMenuOpen"
            aria-haspopup="menu"
            :title="cat ? `Category: ${cat}` : 'Filter by category'"
            data-testid="registry-category"
            @click="toggleCatMenu()"
          >
            {{ catLabel }}
            <span class="rl-caret">▾</span>
          </button>
          <!-- THE CLIPPING FIX (task 4): the menu TELEPORTS TO BODY —
               fixed under the trigger (left-aligned, viewport-clamped),
               above the lane's overflow and the navigation rail. The
               wrap keeps only the trigger; the menu's key/focus laws
               ride the teleported root. -->
          <Teleport to="body">
            <div
              v-if="catMenuOpen"
              ref="catMenuEl"
              class="rl-pop rl-cat-fixed"
              :style="catMenuStyle"
              role="menu"
              aria-label="Filter by category"
              @keydown="onCatKey"
              @focusout="onCatFocusOut"
            >
              <button
                v-for="c in [''].concat(categories)"
                :key="c || 'all'"
                ref="catItemEls"
                type="button"
                class="rl-pop-item"
                role="menuitemradio"
                :aria-checked="cat === c"
                :data-testid="c ? `registry-cat-${c}` : 'registry-cat-all'"
                @click="pickCategory(c)"
              >
                <span class="rl-pop-label">{{ c ? c.charAt(0).toUpperCase() + c.slice(1) : 'All categories' }}</span>
                <span
                  v-if="cat === c"
                  class="rl-pop-check"
                  aria-hidden="true"
                >✓</span>
              </button>
            </div>
          </Teleport>
        </span>
        <button
          type="button"
          class="rl-qbtn"
          :class="{ on: override }"
          :aria-pressed="override"
          title="Only defects matching through a human pattern override"
          data-testid="registry-override"
          @click="emit('toggle-override')"
        >
          Override
        </button>
        <span class="rl-quick-spacer" />
        <!-- the split-mode sort menu (A2): the report's link-style
             trigger; same key re-clicked flips the direction -->
        <span
          class="sortwrap"
          @keydown="onSortKey"
          @focusout="onSortFocusOut"
        >
          <button
            ref="sortBtnEl"
            type="button"
            class="sortbtn"
            :aria-expanded="sortMenuOpen"
            aria-haspopup="menu"
            :aria-label="`Sort: ${SORT_LABELS[sortKey]}`"
            :title="`Sort: ${SORT_LABELS[sortKey]}`"
            data-testid="registry-sort"
            @click="toggleSortMenu()"
          >
            <TorIcon
              class="sort-ico"
              :name="sortDir === 'asc' ? 'sort-up' : 'sort-down'"
              :size="11"
            />
            <span class="sort-text"><span class="sort-dim">Sort:</span> {{ SORT_LABELS[sortKey] }}</span>
            <span class="rl-caret">▾</span>
          </button>
          <div
            v-if="sortMenuOpen"
            class="rl-pop rl-pop-right rl-sort-pop"
            role="menu"
            aria-label="Sort the registry"
          >
            <button
              v-for="k in SORT_MENU"
              :key="k"
              ref="sortItemEls"
              type="button"
              class="rl-pop-item"
              role="menuitemradio"
              :aria-checked="sortKey === k"
              :data-testid="`registry-sort-${k}`"
              @click="emit('sort', k); sortMenuOpen = false; focusSortBtn()"
            >
              <span class="rl-pop-label">{{ SORT_LABELS[k] }}</span>
              <span
                v-if="sortKey === k"
                class="rl-pop-check"
                aria-hidden="true"
              >✓</span>
            </button>
          </div>
        </span>
      </div>

      <!-- 3. the STATUS CHIP row (U1): the ratified rp-statusrow
           grammar — label + filled count badge, the accent band ON,
           Total IS the empty set. The badges are WHOLE-SET numbers
           (owner round 2026-11-10, item 4): they never narrow with
           another chip, the search, Category or Override, and a chip
           disables only at whole-set zero — an honest empty, never a
           filter artifact. DROPS under Group by Status (R7 +
           advisor Q3: one control per dimension) -->
      <div
        v-if="groupBy !== 'status'"
        ref="chipRowEl"
        class="chiprow"
        role="group"
        aria-label="Filter by status"
        data-testid="registry-chips"
        :data-scroll="chipRowFade"
      >
        <button
          type="button"
          class="chipbtn"
          :class="{ on: !chips.size }"
          :aria-pressed="!chips.size"
          aria-label="Total (every row)"
          data-testid="status-total"
          title="Every row: defects, suggestions and mutes in one list"
          @click="emit('chip-clear')"
        >
          <!-- m5 (the sweep): under a narrow filter cluster the word
               drops (badge only, the report's own N2 collapse law for
               triggers that stop fitting) so "Muted 0" never wraps
               alone onto a second line; aria-label keeps the name -->
          <span class="chip-word">Total</span> <b class="chipbadge tor-nums total">{{ totalCount }}</b>
        </button>
        <button
          v-for="c in REGISTRY_CHIPS"
          :key="c"
          type="button"
          class="chipbtn"
          :class="[c, { on: chips.has(c) }]"
          :aria-pressed="chips.has(c)"
          :disabled="!chipCounts[c] && !chips.has(c)"
          :data-testid="`status-${c}`"
          @click="emit('chip', c)"
        >
          {{ CHIP_LABELS[c] }} <b class="chipbadge tor-nums">{{ chipCounts[c] }}</b>
        </button>
      </div>
      <!-- the review round's MUST 3: under Status grouping the chips
           drop, but an active chip set (picked before grouping, or a
           ?status= deep link) still filters the rows. The filter never
           goes invisible: one quiet line names it, Clear is the way
           out (the shell owns the chip set) -->
      <div
        v-if="groupBy === 'status' && chips.size"
        class="rl-fnote"
        data-testid="registry-filter-note"
      >
        <span class="rl-fnote-text">Filtered: {{ describeChips(chips) }}.</span>
        <button
          type="button"
          class="rl-fnote-x"
          data-testid="registry-filter-clear"
          @click="emit('chip-clear')"
        >
          Clear
        </button>
      </div>
    </div>

    <!-- the bulk bar (§1.3), kind-aware: defect verbs / queue verbs /
         a mixed selection refuses honestly -->
    <div
      v-if="selectedIds.size"
      class="bulkbar"
      data-testid="bulk-bar"
    >
      <span class="tor-nums">{{ selectedIds.size }} selected</span>
      <template v-if="mixedSelection">
        <span class="mixnote">defects and suggestions mix: bulk verbs need one kind</span>
      </template>
      <template v-else-if="selectedDefects.length">
        <button
          class="btn"
          type="button"
          aria-keyshortcuts="a"
          :disabled="acting === 'bulk'"
          data-testid="bulk-known"
          @click="onBulk('known')"
        >
          Acknowledge
        </button>
        <button
          class="btn"
          type="button"
          aria-keyshortcuts="f"
          :disabled="acting === 'bulk'"
          data-testid="bulk-fixed"
          @click="onBulk('fixed')"
        >
          Mark fixed
        </button>
        <button
          class="btn"
          type="button"
          aria-keyshortcuts="v"
          :disabled="acting === 'bulk'"
          data-testid="bulk-verified"
          @click="onBulk('verified')"
        >
          Verify
        </button>
        <button
          class="btn"
          type="button"
          aria-keyshortcuts="i"
          :disabled="acting === 'bulk'"
          data-testid="bulk-invalid"
          @click="onBulk('invalid')"
        >
          Invalidate
        </button>
        <button
          class="btn"
          type="button"
          data-testid="bulk-category"
          :disabled="acting === 'bulk'"
          @click="catOpen = !catOpen"
        >
          Category…
        </button>
        <button
          v-if="mergePair.length >= 2"
          class="btn"
          type="button"
          aria-keyshortcuts="m"
          :disabled="acting === 'bulk' || mergePair.length < 2"
          :title="mergePair.length >= 2 ? `Merge the ${mergePair.length} selected defects` : 'The selected defects must be in an open or fixed state'"
          data-testid="bulk-merge"
          @click="mergeOpen = true"
        >
          Merge…
        </button>
        <button
          class="btn"
          type="button"
          :disabled="acting === 'bulk' || bulkMuteLoading"
          data-testid="bulk-mute"
          @click="emit('bulk-mute-open')"
        >
          Mute cases…
        </button>
      </template>
      <template v-else-if="selectedSuggestions.length">
        <button
          v-if="queueMergeOnly"
          class="btn"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-merge"
          title="Every selected suggestion is a merge candidate: attach + case link into its candidate defect"
          @click="onQueueMerge"
        >
          Merge
        </button>
        <button
          class="btn"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-confirm"
          @click="onQueueBulk('confirm')"
        >
          Confirm
        </button>
        <button
          class="btn"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-dismiss"
          @click="onQueueBulk('dismiss')"
        >
          Dismiss
        </button>
      </template>
      <button
        class="btn ghost"
        type="button"
        @click="emit('clear')"
      >
        Clear
      </button>
    </div>

    <!-- Category… (T0): immediate bulk reassignment, a row of four -->
    <div
      v-if="catOpen && selectedIds.size && !mixedSelection && selectedDefects.length"
      class="catrow"
      data-testid="bulk-category-row"
    >
      <span>Set category</span>
      <button
        v-for="c in DEFECT_CATEGORIES"
        :key="c"
        class="btn ghost"
        type="button"
        :data-testid="`bulk-cat-${c}`"
        @click="catOpen = false; emit('bulk-category', c)"
      >
        {{ c }}
      </button>
      <button
        class="btn ghost"
        type="button"
        @click="catOpen = false"
      >
        Cancel
      </button>
    </div>

    <!-- the ≥10 T2 strip: aggregate consequences stated before the verb -->
    <ConsequenceStrip
      v-if="stripTo"
      :label="`Confirm the bulk ${bulkVerb(stripTo).toLowerCase()}`"
      testid="bulk-t2-strip"
      :copy="stripCopy"
      :verb="`${bulkVerb(stripTo)} ${selectedDefects.length} defects`"
      verb-testid="bulk-t2-confirm"
      primary
      :busy="busy"
      @confirm="confirmBulkStrip"
      @cancel="stripTo = ''"
    />

    <!-- the queue bulk T2 strip (the retired lane's, verbatim) -->
    <ConsequenceStrip
      v-if="queueBulkStrip"
      :label="`Confirm the bulk ${queueBulkStrip}`"
      testid="queue-bulk-strip"
      :copy="queueBulkCopy"
      :verb="`${queueBulkStrip === 'confirm' ? 'Confirm' : 'Dismiss'} ${queueSelectedCount} suggestions`"
      verb-testid="queue-bulk-confirm-verb"
      primary
      :verb-disabled="queueBulkStrip === 'dismiss' && queueBulkExpiry === 'custom' && !queueBulkDate"
      @confirm="confirmQueueBulkStrip"
      @cancel="queueBulkStrip = ''"
    >
      <template
        v-if="queueBulkStrip === 'dismiss'"
        #fields
      >
        <div
          class="qb-field"
          role="radiogroup"
          aria-label="Resurface"
        >
          <span>Resurface</span>
          <label><input
            v-model="queueBulkExpiry"
            type="radio"
            value="never"
            name="queue-bulk-expiry"
            data-testid="queue-bulk-until-never"
          > Never (until reopened)</label>
          <label><input
            v-model="queueBulkExpiry"
            type="radio"
            value="7d"
            name="queue-bulk-expiry"
          > After 7 days</label>
          <label><input
            v-model="queueBulkExpiry"
            type="radio"
            value="30d"
            name="queue-bulk-expiry"
          > After 30 days</label>
          <label><input
            v-model="queueBulkExpiry"
            type="radio"
            value="custom"
            name="queue-bulk-expiry"
            data-testid="queue-bulk-until-custom"
          > On <input
            v-model="queueBulkDate"
            type="date"
            :min="new Date(Date.now() + 86_400_000).toISOString().slice(0, 10)"
            aria-label="Resurface date"
            data-testid="queue-bulk-until-date"
            @focus="queueBulkExpiry = 'custom'"
            @change="queueBulkExpiry = 'custom'"
          ></label>
        </div>
      </template>
    </ConsequenceStrip>

    <!-- Merge… (two or more): which one survives, then the shell runs
         the atomic merge endpoint per non-survivor -->
    <ConsequenceStrip
      v-if="mergeOpen && mergePair.length >= 2"
      label="Confirm the merge"
      testid="bulk-merge-strip"
      :verb="`Merge ${mergePair.length - 1} into the survivor`"
      verb-testid="bulk-merge-confirm"
      primary
      :busy="busy"
      :verb-disabled="!mergeTarget || !mergeSource"
      @confirm="confirmBulkMerge"
      @cancel="mergeOpen = false"
    >
      <template #consequence>
        <p class="mstrip-copy">
          Pick the survivor. The other {{ mergePair.length - 1 }} defect{{ mergePair.length - 1 === 1 ? '' : 's' }}
          {{ mergePair.length - 1 === 1 ? 'stops' : 'stop' }} matching and its occurrences
          re-attach to the survivor (or re-enter triage when no single
          pattern covers both shapes honestly).
        </p>
        <div class="mstrip-pick">
          <label
            v-for="d in mergePair"
            :key="d.id"
          >
            <input
              v-model="mergeSurvivor"
              type="radio"
              name="bulk-merge-survivor"
              :value="d.id"
              :data-testid="`bulk-survivor-${d.id}`"
            >
            {{ d.defect!.title }} survives
          </label>
        </div>
      </template>
    </ConsequenceStrip>

    <!-- the queue Merge T2 strip (merges are always T2): each row merges
         into its own candidate defect -->
    <ConsequenceStrip
      v-if="queueMergeStrip"
      label="Confirm the bulk merge"
      testid="queue-merge-strip"
      :copy="queueMergeCopy"
      :verb="`Merge ${queueMergeable.length} suggestions`"
      verb-testid="queue-merge-confirm-verb"
      primary
      @confirm="confirmQueueMergeStrip"
      @cancel="queueMergeStrip = ''"
    />

    <!-- the bulk Mute cases… strip: the union of linked cases -->
    <p
      v-if="bulkMuteLoading"
      class="lane-empty"
    >
      loading linked cases…
    </p>
    <MuteDefectCases
      v-if="bulkMuteCases"
      :project="project"
      defect-title="the selected defects"
      :cases="bulkMuteCases"
      @done="emit('bulk-mute-done')"
      @close="emit('bulk-mute-done')"
    />

    <!-- the self-scrolling rows area: the head, the filter cluster and
         the strips stay put, the rows scroll under them (the report's
         per-pane law) -->
    <div
      ref="laneScrollEl"
      class="lane-scroll"
      :class="{ 'lane-scrolled': laneScrolled }"
      @scroll.passive="onLaneScroll"
    >
      <!-- R7 + fix-defect-list-ux (the owner's ask 3: "The group by
           should be buttons if enough space"): the BUTTON RAIL is the
           control when the lane has room (the report's tree-rail
           pattern, ResultsTreeSidebar); the dropdown stays the
           fallback for narrow lanes (a container query flips the
           two — jsdom and no-CSS readers see both, one visible). The
           control stays in flat mode too — it IS the mode selector -->
      <div
        v-if="view === 'list' && rows.length"
        class="rl-groupwrap"
        @keydown="onGroupKey"
        @focusout="onGroupFocusOut"
      >
        <!-- the RAIL: one button per grouping, aria-pressed marks the
             active one (the tree rail's own grammar) -->
        <div
          class="rl-group-rail"
          role="group"
          aria-label="Group the registry by"
          data-testid="registry-group-rail"
        >
          <span
            class="rl-rail-label"
            aria-hidden="true"
          >Group by</span>
          <button
            v-for="o in GROUP_BY_OPTIONS"
            :key="o.value"
            type="button"
            class="rl-rail-btn"
            :class="{ on: groupBy === o.value }"
            :aria-pressed="groupBy === o.value"
            :title="`Group the registry by ${o.label.toLowerCase()}`"
            :data-testid="`registry-group-${o.value}`"
            @click="pickGroup(o.value)"
          >
            {{ o.label }}
          </button>
        </div>
        <!-- the DROPDOWN fallback: the same picker as a menu, shown only
             when the rail cannot fit -->
        <div class="rl-group-menu">
          <button
            ref="groupBtnEl"
            type="button"
            class="rl-group-btn"
            aria-haspopup="menu"
            :aria-expanded="groupMenuOpen"
            data-testid="registry-group-by"
            @click="groupMenuOpen = !groupMenuOpen"
          >
            <span class="rl-group-label">Group by: {{ groupLabel }}</span>
            <span
              class="rl-group-caret"
              :class="{ open: groupMenuOpen }"
              aria-hidden="true"
            >▾</span>
          </button>
          <div
            v-if="groupMenuOpen"
            class="rl-pop rl-group-pop"
            role="menu"
            aria-label="Group the registry by"
          >
            <button
              v-for="o in GROUP_BY_OPTIONS"
              :key="o.value"
              ref="groupItemEls"
              type="button"
              class="rl-pop-item"
              role="menuitemradio"
              :aria-checked="groupBy === o.value"
              :data-testid="`registry-group-${o.value}`"
              @click="pickGroup(o.value)"
            >
              <span class="rl-pop-label">{{ o.label }}</span>
              <span
                v-if="groupBy === o.value"
                class="rl-pop-check"
                aria-hidden="true"
              >✓</span>
            </button>
          </div>
        </div>
      </div>
      <!-- quiet lane empty (ux-overhaul P2): NO second watermark —
           the right pane's overview/empty state is the one illustration;
           R1: the explainer lives here now (with no filters active) -->
      <p
        v-if="!rows.length"
        class="lane-empty"
        data-testid="defect-lane-empty"
      >
        {{ emptyText }}
      </p>
      <p
        v-if="showExplainer"
        class="lane-explainer"
        data-testid="defect-lane-explainer"
      >
        One registry: defects, triage suggestions and mutes, filtered by status.
        Confirm suggestions, move defects through their states, demute cases:
        every action states its consequence first.
      </p>
      <ul
        v-else-if="view === 'list'"
        class="reg-list"
        role="tree"
        aria-label="The defect registry"
        data-testid="registry-list"
      >
        <template v-if="grouped.groups.length">
          <template
            v-for="g in grouped.groups"
            :key="g.key"
          >
            <li
              class="group"
              role="treeitem"
              :aria-level="1"
              :aria-expanded="expanded.has(g.key)"
              :data-group="g.key"
            >
              <!-- the review round's MUST 4: the TREEITEM (the li)
                   carries aria-level + aria-expanded — the inner button
                   is only its activation target, so the tree structure
                   reads flat-with-levels: group at 1, its rows at 2,
                   root rows at 1 (the row renders depth + 1) -->
              <button
                type="button"
                class="group-btn"
                :data-testid="`registry-group-row-${g.key}`"
                @click="toggleGroup(g.key)"
              >
                <span class="chev"><TorIcon
                  name="chevron-right"
                  :size="14"
                /></span>
                <span class="group-label">{{ g.label }}</span>
                <span class="group-pill tor-nums">({{ g.rows.length }})</span>
              </button>
            </li>
            <RegistryRow
              v-for="r in expanded.has(g.key) ? g.rows : []"
              :key="r.id"
              mode="list"
              :row="r"
              :depth="1"
              :selected="selectedIds.has(r.id) && rowSelectable(r)"
              :current="r.id === selectedRowId"
              :cursor="r.id === cursorId"
              :acting="acting"
              :timelines="timelines"
              :any-selected="selectedIds.size > 0"
              :show-state-icon="groupBy !== 'status'"
              @toggle="(row, on) => emit('toggle-row', row, on)"
              @open="(row) => emit('open', row)"
              @set-cursor="(id) => emit('set-cursor', id)"
              @primary="(row) => emit('primary', row)"
            />
          </template>
        </template>
        <RegistryRow
          v-for="r in grouped.rootRows"
          :key="r.id"
          mode="list"
          :row="r"
          :depth="0"
          :selected="selectedIds.has(r.id) && rowSelectable(r)"
          :current="r.id === selectedRowId"
          :cursor="r.id === cursorId"
          :acting="acting"
          :timelines="timelines"
          :any-selected="selectedIds.size > 0"
          :show-state-icon="groupBy !== 'status'"
          @toggle="(row, on) => emit('toggle-row', row, on)"
          @open="(row) => emit('open', row)"
          @set-cursor="(id) => emit('set-cursor', id)"
          @primary="(row) => emit('primary', row)"
        />
      </ul>
      <table
        v-else
        class="reg"
        data-testid="registry-table"
      >
        <thead>
          <tr>
            <th scope="col">
              <input
                type="checkbox"
                class="checkbox"
                :checked="allShownSelected"
                aria-label="Select all shown rows"
                data-testid="bulk-all"
                @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
              >
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('title')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'title')"
              >
                Title <TorIcon
                  :name="sortKey === 'title' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('category')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'category')"
              >
                Category <TorIcon
                  :name="sortKey === 'category' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('age')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'age')"
              >
                Age <TorIcon
                  :name="sortKey === 'age' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('occurrences')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'occurrences')"
              >
                Count <TorIcon
                  :name="sortKey === 'occurrences' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('cases')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'cases')"
              >
                Cases <TorIcon
                  :name="sortKey === 'cases' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('lastFound')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'lastFound')"
              >
                Last found <TorIcon
                  :name="sortKey === 'lastFound' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('updated')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'updated')"
              >
                Updated <TorIcon
                  :name="sortKey === 'updated' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th scope="col">
              Status
            </th>
            <th scope="col">
              <span class="visually-hidden">Row action</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <RegistryRow
            v-for="r in rows"
            :key="r.id"
            mode="table"
            :row="r"
            :selected="selectedIds.has(r.id) && rowSelectable(r)"
            :current="r.id === selectedRowId"
            :cursor="r.id === cursorId"
            :acting="acting"
            :timelines="timelines"
            @toggle="(row, on) => emit('toggle-row', row, on)"
            @open="(row) => emit('open', row)"
            @set-cursor="(id) => emit('set-cursor', id)"
            @primary="(row) => emit('primary', row)"
          />
        </tbody>
      </table>
      <p
        v-if="rows.length && pageNote"
        class="lane-note tor-nums"
        data-testid="registry-page-note"
      >
        showing the first page ({{ pageNote }}); refine the search to narrow within them
      </p>
    </div>
  </div>
</template>

<style scoped>
/* the LIST PANE (R2): a FLUSH full-height surface, the report's
 * rp-left anatomy — no border, no radius, no shadow, bg-raised; the
 * head, the filter cluster and the strips stay put, the rows scroll
 * under them. container-type lets the rows hide their sparklines
 * below a 420px pane (the advisor's ruling). No horizontal scroll
 * exists: nothing may exceed the pane. */
.lane {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-raised);
  container-type: inline-size;
  overflow: hidden;
}

/* ── R1: the pane head (the report's rp-head grammar) ───────────── */
.rl-head {
  flex: none;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.rl-crumbbar {
  min-height: 28px;
  padding: 0 var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  overflow: hidden;
}
.rl-headrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-3);
}
.rl-head-spacer,
.rl-quick-spacer {
  flex: 1;
}
.rl-title {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rl-count {
  margin: 0;
  padding: 0 var(--tor-space-3) var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  /* fix-mobile-report (the report's rp-scrolled law, the owner's ask
   * 9): the count line folds away once the rows scroll — rows win the
   * viewport; back at the top it returns. Motion-safe only. */
  overflow: hidden;
  max-height: 40px;
  transition: max-height var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    padding var(--tor-motion-base) var(--tor-ease-out);
}
.lane-scrolled .rl-count {
  max-height: 0;
  padding-bottom: 0;
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .rl-count {
    transition: none;
  }
}
/* the head's icon buttons (the rp-iconbtn grammar: 30×30, quiet) */
.rl-iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.rl-iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rl-iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

/* ── R6: the filter cluster (the rp-controls grammar) ───────────── */
.rl-controls {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  container-type: inline-size;
}
/* the unified filter shell (fix 6a): TorFilter text mode brings its
 * own 32px shell — the column cluster only neutralizes the bar-row
 * flex law and takes the full cluster width */
.rl-search,
.rl-filter {
  flex: none;
  width: 100%;
  max-width: none;
}

/* the quick row: NEVER wraps (the report's rp-quick law) — labels
 * keep one line and the Sort trigger collapses to icon + caret under
 * a 430px filter cluster. fix-mobile-report (the owner's ask 9,
 * "similar issues for defect view"): the row TOUCH-SCROLLS with the
 * pane tabs' own edge-fade affordance (data-scroll /
 * useScrollFades) — nothing clips mid-word on a phone. */
.rl-quick {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  scroll-snap-type: x proximity;
  -webkit-overflow-scrolling: touch;
  overscroll-behavior-x: contain;
  scroll-padding-right: 24px;
}
.rl-quick::-webkit-scrollbar {
  display: none;
}
.rl-quick > * {
  scroll-snap-align: start;
}
.rl-quick[data-scroll='start'] {
  /* the EDGE LAW (fix-mobile-defects-comments, the listsMobile §2.3
   * gate: "the mask fades the edge with more — the gradient points
   * `to left` so the RIGHT edge dissolves"). 'start' = scrolled to
   * the start, so MORE sits to the RIGHT: fade the right edge. (The
   * landed pair pointed the wrong way — the fade painted the edge
   * that held nothing, so the owner saw Dismissed cut mid-word with
   * no affordance at all.) */
  mask-image: linear-gradient(to left, transparent 0, #fff 24px);
}
.rl-quick[data-scroll='end'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 24px);
}
.rl-quick[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 24px),
    linear-gradient(to left, transparent 0, #fff 24px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
.rl-quick .checkbox {
  flex: none;
  accent-color: var(--color-intent-primary-bg);
}
.rl-qbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 26px;
  padding: 1px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  white-space: nowrap;
  flex: none;
  cursor: pointer;
}
.rl-qbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rl-qbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rl-qbtn.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rl-caret {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.rl-catwrap {
  position: relative;
  flex: none;
  display: inline-flex;
}

/* the inline popover (the rp-pop grammar: the report's own values) */
.rl-pop {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 30;
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
  max-height: 46vh;
  overflow-y: auto;
}
.rl-pop-right {
  left: auto;
  right: 0;
  width: max-content;
  min-width: 170px;
}
/* THE CLIPPING FIX (task 4): the teleported Category menu — fixed at
 * the viewport, body-level (the MilestonesTable row-menu law), above
 * every contained scroller and the navigation rail (z-index 2 in the
 * shell's grid); left-aligned under its trigger, viewport-clamped by
 * the script. Declared AFTER .rl-pop so the fixed/z law wins the
 * cascade; the pop skin (border, radius, overlay bg, shadow) rides
 * .rl-pop as ever. */
.rl-cat-fixed {
  position: fixed;
  top: auto;
  left: auto;
  right: auto;
  margin: 0;
  z-index: 1000;
  min-width: 170px;
  width: max-content;
}
.rl-pop-item {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  padding: 5px 8px;
  cursor: pointer;
}
.rl-pop-item:hover {
  background: var(--color-control-bg-hover);
}
.rl-pop-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rl-pop-item[aria-checked='true'] {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.rl-pop-label {
  flex: 1;
  min-width: 0;
}
.rl-pop-check {
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
}
.rl-menu {
  min-width: 180px;
}
.rl-menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  padding: 6px 10px;
  cursor: pointer;
}
.rl-menu-item:hover,
.rl-menu-item:focus-visible {
  background: var(--color-control-bg-hover);
}
.rl-menu-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rl-menuwrap {
  position: relative;
  display: inline-flex;
}

/* the sort trigger: the report's link-style rp-sortbtn. m6 (the
 * sweep): the label NEVER collapses away — the trigger read icon-only
 * at common split widths (the pane is narrow exactly when the
 * viewport is wide), while the report shows its text. The shorter
 * "Sort:" prefix + the direction icon both stay visible at every
 * width; only the squeeze law for the QUICK ROW's paddings remains */
.sortwrap {
  position: relative;
  flex: none;
  display: inline-flex;
}
.sortbtn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 24px;
  padding: 0 6px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  cursor: pointer;
}
.sortbtn:hover {
  text-decoration: underline;
}
.sortbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.sort-dim {
  color: var(--color-text-muted);
}
.sort-ico {
  display: inline-flex;
  color: var(--color-text-muted);
}
.rl-sort-pop {
  top: calc(100% + 4px);
}
/* SQUEEZED PANES (the report's N2 law): under a 430px filter cluster
 * the quick row tightens its paddings so Category/Override/Sort keep
 * fitting; the Sort label itself stays (m6) */
@container (width < 430px) {
  .rl-quick {
    gap: 4px;
  }
  .rl-qbtn {
    padding-inline: 8px;
  }
  /* m5: the Total chip's word drops under the same squeeze (badge +
   * aria-label carry it) so the chip row never orphans "Muted 0" on
   * a second line */
  .chipbtn.total .chip-word {
    display: none;
  }
}

/* the STATUS CHIP row (U1): the report's rp-statusrow grammar — label +
 * FILLED count badge, the badge carries the status tone (no dot beside
 * the label), multi-select with the accent band ON per chip.
 * fix-mobile-report: nowrap + touch-scroll + the same fades (the
 * wrapped orphan line died with it) */
.chiprow {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-wrap: nowrap;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  scroll-snap-type: x proximity;
  -webkit-overflow-scrolling: touch;
  overscroll-behavior-x: contain;
  scroll-padding-right: 20px;
}
.chiprow::-webkit-scrollbar {
  display: none;
}
.chiprow > * {
  scroll-snap-align: start;
}
.chiprow[data-scroll='start'] {
  /* the EDGE LAW (see .rl-quick above): 'start' fades the RIGHT edge
   * — the edge that holds the off-screen chips */
  mask-image: linear-gradient(to left, transparent 0, #fff 20px);
}
.chiprow[data-scroll='end'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 20px);
}
.chiprow[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 20px),
    linear-gradient(to left, transparent 0, #fff 20px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
.chipbtn {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 24px;
  padding: 0 6px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.chipbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.chipbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.chipbtn:disabled {
  opacity: 0.4;
  cursor: default;
}
/* the ON state: the accent band lives ON the chip (the quick-filter
 * vocabulary — "this filter is active") */
.chipbtn.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
/* the filled count badge: the tree-row pill vocabulary (stadium, bold
 * numeral — the badge IS the color). fix-status-contrast M1: the solid
 * -bg/-on-bg pairs measured 3.74 (open, white on failed fill) and 2.96
 * (queue, white on the violet unknown fill) light — the TINTED grammar
 * (-bg-subtle + -text, the run header's verdict pill precedent) reads
 * AA in both themes; the stadium + bold numeral stay */
.chipbadge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 17px;
  padding: 0 5px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-min);
  font-weight: 600;
  line-height: 1;
}
.chipbadge.total {
  background: var(--color-control-bg);
  color: var(--color-text-primary);
}
.chipbadge.open,
.chipbtn.open .chipbadge {
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.chipbadge.closed,
.chipbtn.closed .chipbadge {
  background: var(--color-status-skipped-bg-subtle);
  color: var(--color-status-skipped-text);
}
.chipbadge.queue,
.chipbtn.queue .chipbadge {
  background: var(--color-status-unknown-bg-subtle);
  color: var(--color-status-unknown-text);
}
.chipbadge.muted,
.chipbtn.muted .chipbadge {
  /* m4 (the Opus sweep): muted is a suppression, never a status hue
   * (DefectStatusGlyph's own law) — the badge reads the NEUTRAL pair
   * the Total badge wears; a whole-set 0 dims with its chip (the
   * disabled opacity), never a salmon alarm */
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}

/* MUST 3: the hidden-filter note — the quiet line that names a chip
 * filter still active under Status grouping (where the chips drop).
 * Same visual weight as the page note: xs, muted, one Clear link */
.rl-fnote {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 24px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.rl-fnote-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rl-fnote-x {
  flex: none;
  border: 0;
  background: none;
  padding: 0 2px;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.rl-fnote-x:hover {
  text-decoration: underline;
}
.rl-fnote-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

/* ── R7: the group-by control (the report's tree-menu-btn grammar) ─ */
.rl-groupwrap {
  display: flex;
  padding: var(--tor-space-2) var(--tor-space-2) 0;
}
/* ── the RAIL (fix-defect-list-ux, the owner's ask 3): the tree-rail
 *    button pattern (ResultsTreeSidebar's .tree-rail-btn) — quiet
 *    hairline buttons, the active one in the accent tint with
 *    aria-pressed. Visible while the lane has room; under 336px the
 *    dropdown takes over (the flip below) ── */
.rl-group-rail {
  display: flex;
  align-items: center;
  gap: 2px;
  flex: 1;
  min-width: 0;
  justify-content: flex-end;
}
.rl-rail-label {
  flex: none;
  margin-right: 4px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
/* review fix round 2: the INACTIVE buttons carry NO border — four
 * outlined pills competed with the status tab strip beside them; the
 * active one alone wears the chip (border + accent tint), the rest
 * read as quiet text controls until hovered */
.rl-rail-btn {
  height: var(--tor-filter-token-h);
  box-sizing: border-box;
  padding: 0 7px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  /* controls are content: the 12px floor holds (2xs dips to 11 only
   * for auxiliary metadata) */
  font-size: var(--tor-text-min);
  line-height: 1;
  cursor: pointer;
  white-space: nowrap;
}
.rl-rail-btn:hover:not(:disabled),
.rl-rail-btn:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.rl-rail-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rl-rail-btn.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
/* the dropdown is the FALLBACK: hidden while the rail fits (base
 * display:none BEFORE the container flip below so the cascade lands
 * it; the inverse flip keeps exactly one control visible) */
.rl-group-menu {
  position: relative;
  flex: 1;
  min-width: 0;
  display: none;
}
/* the space flip (the lane is the container, .lane's inline-size):
 * the RAIL shows with its label whenever it fits (the default
 * desktop lane is 340px, where a bare button row read as four
 * unlabeled pills — review fix round 2); under 336px the rail cedes
 * to the dropdown whole (label included, it fits in the menu's own
 * "Group by:" text) */
@container (width < 336px) {
  .rl-group-rail {
    display: none;
  }
  .rl-group-menu {
    display: flex;
  }
}
.rl-group-btn {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  min-height: 30px;
  padding: 2px 8px 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.rl-group-btn:hover {
  background: var(--color-control-bg-hover);
}
.rl-group-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rl-group-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rl-group-caret {
  flex: none;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.rl-group-caret.open {
  transform: rotate(180deg);
}
.rl-group-pop {
  top: calc(100% + 4px);
  left: 0;
  right: 0;
}

/* the group header row (the TreeNodeRow branch anatomy: chevron,
 * label, count pill — 36px, no dividers) */
.group {
  min-height: 36px;
}
.group-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  min-height: 36px;
  padding: 0 12px 0 8px;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  text-align: left;
  cursor: pointer;
}
.group-btn:hover {
  background: var(--color-row-bg-hover);
}
.group-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  color: var(--color-text-muted);
  font-weight: 600;
  font-size: var(--tor-text-base);
}
li.group[aria-expanded='true'] .chev {
  transform: rotate(90deg);
}
.group-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.group-pill {
  flex: none;
  margin-left: auto;
  min-width: 20px;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  font-weight: 600;
  line-height: 17px;
  text-align: center;
}

/* the rows area: the pane's own scroll (the page never scrolls) */
.lane-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-3);
}
/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the right pane */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* R1: the explainer's empty-state home (once the registry fills it
 * lives in the ? sheet alone) */
.lane-explainer {
  margin: 0;
  padding: 0 var(--tor-space-3) var(--tor-space-4);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 60ch;
}
.lane-note {
  margin: var(--tor-space-2) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.reg-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.reg {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.qb-field {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.qb-field > span {
  min-width: 64px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.qb-field label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
}
.qb-field input[type='date'] {
  height: 26px;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.reg th {
  text-align: left;
  font-weight: 600;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
.th-sort {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
  padding: 0;
}
.th-sort:hover {
  color: var(--color-text-primary);
}
.reg tbody tr:last-child td {
  border-bottom: 0;
}
.visually-hidden {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn.ghost {
  background: none;
}

.bulkbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin: var(--tor-space-2) var(--tor-space-2) 0;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-intent-primary-text);
  flex-wrap: wrap;
}
.bulkbar .btn {
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
}
.mixnote {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.catrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin: var(--tor-space-2) var(--tor-space-2) 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  flex-wrap: wrap;
}
.catrow > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* the bulk merge strip's extras */
.mstrip-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.mstrip-pick {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.mstrip-pick label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}

@media (prefers-reduced-motion: reduce) {
  .rl-group-caret {
    transition: none;
  }
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal):
 * the defects lane's own diet — tighter head rows, taller touch
 * targets on the strips, the filter cluster's padding halves ══ */
@media (max-width: 640px) {
  .rl-headrow {
    min-height: 40px;
    padding: 2px var(--tor-space-1) 2px var(--tor-space-2);
  }
  .rl-qbtn {
    min-height: 36px;
  }
  .rl-controls {
    padding: var(--tor-space-1) var(--tor-space-2);
    gap: var(--tor-space-1);
  }
  .chipbtn {
    min-height: 36px;
  }
  .lane-scroll {
    padding: var(--tor-space-1) 2px var(--tor-space-3);
  }
}
</style>
