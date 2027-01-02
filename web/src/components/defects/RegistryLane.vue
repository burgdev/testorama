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
 *       (Category ▾ · Override · Group by · Sort), then the status chips
 *       (the ratified rp-statusrow grammar, kept in place — the Queue
 *       chip reads "Suggested" per X2). THE SORT TRIGGER (openspec
 *       unify-defects-runs-anatomy, D8) takes the Test runs list's
 *       grammar at every tier: one control at --tor-control-h with
 *       .tor-hit, "Sort: <key>", the direction an arrow glyph, a caret;
 *       its menu lists the keys and the direction pair.
 *   R7  Group by (openspec unify-defects-runs-anatomy, D9): ONE
 *       control in the filter bar's quick slot at every tier (the
 *       Workspace law), reading "Group by: None" (the advisor's Q3
 *       ruling: flat with the chips is the resting posture) · Status ·
 *       Category · Test case, opening a menu of the four keys. The
 *       state is the HOST's: the Defects page binds the URL's
 *       ?group_by= through the `groupBy` prop and the `set-group-by`
 *       emit; a host that passes none (the report's Defects tab) leaves
 *       it to the lane's own memory, which dies with the lane's mount.
 *       The rail inside the scroller and its session-storage key are
 *       retired. Under Status grouping the CHIPS DROP (one control per
 *       dimension) and the rows drop their state icon (the group
 *       header carries the state).
 *   R8  the List|Table toggle left the toolbar: "Show as table" lives
 *       in the pane's ⋯ menu (D5: "Defects menu", an icon per item),
 *       where the report keeps Full size and Open in Allure.
 *   Q2  a manual refresh beside the live dot in the pane head's actions
 *       (unify-defects-runs-anatomy): the Defects page passes its live
 *       state and renders it; the report's Defects tab passes no live
 *       dot and renders none. It runs the live classify path.
 *
 * The bulk bar adapts to the SELECTED rows' kinds (U1): defect rows
 * keep the §1.3 defect verbs, queue rows keep Confirm/Dismiss, and a
 * mixed selection offers both, one group per kind (openspec
 * simplify-defects-list, R2). The lane renders, arms and emits; the
 * shell owns data + actions.
 *
 * THE LIST IS ONE TAB STOP (openspec refine-shell-and-tables, UX34, R10
 * to R14; the walk is lib/listWalk), flat, grouped or as the table: the
 * stops are each group head's toggle and each row's open verb. Up and
 * down walk them, Home and End reach the ends, right and left open and
 * close a head's group. Where the host's `x` answers (`keysSelect`) no
 * checkbox is a stop.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import TorGroupLevels from '@/components/filter/TorGroupLevels.vue'
import { popoverKey } from '@/lib/popoverKey'
import { focusWalkKey, headArrow, useListWalk, walkMove, walkTarget } from '@/lib/listWalk'
import type { PickerGroup } from '@/lib/filterContexts'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import type { FailureCopy } from '@/lib/errorText'
import TorFilter from '@/components/filter/TorFilter.vue'
import Breadcrumbs from '@/components/nav/Breadcrumbs.vue'
import type { CrumbSegment } from '@/components/nav/breadcrumbs.types'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
import { useScrollFades } from '@/composables/useScrollFades'
import { useWheelSideways } from '@/composables/useWheelSideways'
import { useScrollFold } from '@/composables/useScrollFold'
import { useViewport } from '@/lib/viewport'
import { projectLabel } from '@/lib/nav'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import { useSpaceNav } from '@/lib/spaceNav'
import { useProjectsStore } from '@/stores/projects'
import { useFilterEditStore } from '@/stores/filterEdit'
import RegistryRow from '@/components/defects/RegistryRow.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import { pluralize } from '@/lib/plural'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import CustomPatternsSection from '@/components/defects/CustomPatternsSection.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
import type { MuteCaseRow } from '@/components/defects/muteDefectCases.types'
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
  CHIP_WORDS,
  GROUP_DIMS,
  REGISTRY_CHIPS,
  REGISTRY_MAX_LEVELS,
  defaultExpandedKeys,
  defectsSearchGrammar,
  describeChips,
  groupRegistryRows,
  groupRowsDeep,
  parseRegistryLevels,
  rowLane,
  rowSelectable,
  walkGroups,
  type RegistryChip,
  type RegistryGroup,
  type UnifiedRow,
} from '@/components/defects/registryRows'

const props = withDefaults(defineProps<{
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
  /** the filter's server-parse 400 (inline in the bar, '' = none).
   *  While it stands the lane shows NO LIST (openspec
   *  simplify-defects-list, R4) */
  filterError: string
  /** the reads have not answered yet (openspec fix-loading-states, R1 to
   *  R3): the head and the filter stand, no count and no chip states a
   *  number, and the placeholder stands where the rows go */
  pending?: boolean
  /** no number because the first load FAILED (nothing is being read) */
  unread?: boolean
  /** the failed load's copy: the error state stands where the rows would */
  loadError?: FailureCopy | null
  /** Custom patterns' first read, started by the host with its own (R6);
   *  a host that passes none has the section ask on its mount */
  takePatternsRead?: InstanceType<typeof CustomPatternsSection>['$props']['takeFirstRead']
  /** R6: the Category quick filter ('' = all) */
  cat: string
  /** R6: the Override quick filter (on = only override-matched rows) */
  override: boolean
  /** THE HOST'S EMPTY COPY (fix-web-followups, design 5): an optional
   *  (title, hint) pair for the UNFILTERED empty state alone. The report
   *  passes what is true of ITS test run; the Defects page passes nothing
   *  and keeps the registry's words. The filtered-miss branches are never
   *  the host's: a search that finds nothing reads "No matching rows"
   *  on every host. */
  emptyCopy?: { title: string; hint: string }
  sortKey: RegistrySortKey
  sortDir: 'asc' | 'desc'
  selectedIds: Set<string>
  /** the row whose detail pane is open (any kind) */
  selectedRowId: string
  /** the j/k cursor row id */
  cursorId: string
  /** THE HOST'S WORD THAT `x` SELECTS from the row (refine-shell-and-tables
   *  R13): the Defects page installs the registry keys and passes it, so
   *  its checkboxes leave the Tab order; a host that passes none (the
   *  report's Defects tab) keeps the current row's box a stop */
  keysSelect?: boolean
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
  /** THE LIVE LAYER (S4, §8.5): rows held by the new-items pill (the
   *  shell owns useLiveList; this lane renders the pill at the top
   *  of its scroller — 0 renders nothing) */
  pendingCount?: number
  /** the SSE connection state (the shell's store read; drives the
   *  one live dot in the pane head) */
  liveState?: string
  /** zen is active (the shell's useZen read; the head's Zen button
   *  reflects it) */
  zen?: boolean
  /** THE WALK (unify-defects-runs-anatomy, D18): the pages staging
   *  behind the count line ("loading N of M": N the rows fetched, M the
   *  sum of the five row feeds' totals); null = no walk runs */
  walk?: { fetched: number; total: number } | null
  /** the host WALKS its pages (the Defects page): the first-page note
   *  retires; a host that passes none (the report's Defects tab) keeps
   *  the note while it passes `pageTotals` */
  walked?: boolean
  /** a source's walk ended short (a failed page, a dead end): one note
   *  under the list names it, with Retry (D18) */
  walkFailed?: boolean
  /** THE OVERVIEW VERB (unify-defects-runs-anatomy, M8): the Defects
   *  page passes true and the pane head's nav leads with it (the
   *  Workspace's form, as the report's and Cases' do); the report's
   *  Defects tab mounts the lane without it */
  overviewVerb?: boolean
  /** SELECTION MODE (unify-defects-runs-anatomy, Q5): the host that
   *  offers it passes its flag (true while selecting); a host that
   *  passes none (the report's Defects tab) renders no Select verb */
  selecting?: boolean
  /** THE GROUPING IS THE HOST'S (unify-defects-runs-anatomy, D9): the
   *  Defects page passes the URL's `?group_by=` (the levels grammar since
   *  unify-defects-runs-look: up to three of status, category, case,
   *  comma-joined); a host that passes none (the report's Defects tab)
   *  leaves the state to the lane's own memory, which dies with the lane's
   *  mount. An unknown key drops, an empty value reads None (the route
   *  composable parses) */
  groupBy?: string
  /** the pane's own title (default true): a host whose tab IS the title
   *  (the report's Defects tab) passes false and the head renders no
   *  "Defects" heading, keeping the count line and the actions
   *  (unify-defects-runs-look, design 9) */
  titled?: boolean
}>(), {
  // a boolean prop an SFC leaves absent reads FALSE (Vue's casting); these
  // two read through absence: `selecting` undefined = the host offers no
  // Select mode (no verb, the select-all stays in the quick row), `titled`
  // default true
  selecting: undefined,
  titled: true,
  takePatternsRead: undefined,
  loadError: null,
})

const emit = defineEmits<{
  /** a chip toggled (the shell owns the set law) */
  chip: [c: RegistryChip]
  /** Total clicked: clear the set back to the empty selection */
  'chip-clear': []
  /** the structured filter changed (the shell writes ?filter=) */
  'update:filter': [v: string]
  /** D20: the empty state's "Clear the filters" clears the host's search word
   *  through here. The report's Defects tab alone binds it; the Defects page
   *  passes an empty word (an old link's ?q= is a term of its filter) */
  'update:search': [v: string]
  /** R6: the Category quick filter ('' clears) */
  'update:cat': [v: string]
  /** R6: the Override quick filter toggled */
  'toggle-override': []
  /** the visible `?` trigger: the shell owns the sheet's state */
  'toggle-help': []
  /** the new-items pill's Show: the shell drains useLiveList */
  'reveal-pending': []
  /** the head's Zen toggle: the shell owns useZen (§7.6) */
  'toggle-zen': []
  /** Q2: the manual refresh (the host runs its live classify path) */
  refresh: []
  /** M8: the Overview verb (wide: the selection clears and the Overview
   *  pane reads; below 1024: the Overview opens in a sheet) */
  overview: []
  /** Q5: the Select verb enters selection mode; Done leaves it (the
   *  selection kept) */
  select: []
  'select-done': []
  /** D18: the walk's Retry (the host loads again) */
  retry: []
  sort: [k: RegistrySortKey]
  /** the Group by pick, the levels grammar (the host owns the state: the
   *  Defects page writes `?group_by=`; the report's tab passes no groupBy
   *  and never hears this) */
  'set-group-by': [v: string]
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
  { label: 'Projects', to: { name: 'dashboard' }, icon: ENTITY_GLYPH.projects, title: 'All projects' },
  {
    label: projectName.value,
    to: { name: 'testruns', params: projectParams(props.project) },
    title: `Test runs of ${projectName.value}`,
  },
  { label: 'Defects' },
])

/** the count line through the pane header (add-ui-page-anatomy task
 *  2.B; design 5): the count is the whole registry ("4 defects", every row
 *  kind is a registry row). THE REFERENCE'S FACTS (unify-defects-runs-anatomy,
 *  D3; unify-defects-runs-look, design 3, H2): under grouping the scope
 *  ("in 2 groups", the level-1 groups RENDERED, as Test runs reads "in 4
 *  groups"); while the walk runs "loading N of M" (D18; `walk` is the
 *  host's, null when nothing walks). The lane breakdown LEAVES the line:
 *  the status chips two rows below are that breakdown, and in the 360px
 *  pane the old line wrapped onto a second line that led with a dot */
/** A REFUSED FILTER (openspec simplify-defects-list, R4): no row, no bulk
 *  bar and nothing else that reads the rows, wherever the lane mounts (the
 *  report's tab keeps its old rows in its feed: the lane does not show
 *  them) */
const refused = computed(() => !!props.filterError)
/** no list is on screen (a refused filter, or a failed load): nothing that
 *  reads the rows stands beside it */
const unlisted = computed(() => refused.value || !!props.loadError)
/** is there a row a selection may hold (R3)? "All shown" is disabled
 *  without one */
const anySelectable = computed(() => props.rows.some(rowSelectable))

const countMeta = computed<MetaLineItem[]>(() => [
  // `grouped` is declared below (the grouping model): the computed
  // reads it lazily, after the setup ran
  // the scope reads the rows: it leaves with them under a refusal
  !refused.value && grouped.value.groups.length ? `in ${pluralize(grouped.value.groups.length, 'group')}` : false,
  props.walk && props.walk.total > 0
    ? `loading ${props.walk.fetched.toLocaleString()} of ${props.walk.total.toLocaleString()}`
    : false,
])

// --- R8: the ⋯ menu (the List|Table toggle's home) on TorToolbarMore: the
// --- engine is TorPopover's (Esc, outside-close and the focus return ride
// --- the layer stack), so the lane's own Esc ladder no longer names it ---

/** D19 (openspec unify-defects-runs-anatomy): the table is offered from
 *  1024 up only (the menu item and the Overview's verb); below that the
 *  lane's body is the two-line list at every tier, whatever a host's
 *  `view` says. Q3's row: below 1024 zen and the keyboard help ride the
 *  one TorToolbarMore (the List's own compact rule), so the head holds
 *  the title and its verbs alone */
const { wide } = useViewport()
const laneBody = computed<'list' | 'table'>(() => (wide.value ? props.view : 'list'))

/** the pointer: Q5's Select verb renders at the compact tier and on
 *  COARSE pointers (a touch tablet at 1024 and up has no hover either) */
const coarse = ref(false)
let coarseMql: MediaQueryList | null = null
const onCoarse = (e: MediaQueryListEvent): void => {
  coarse.value = e.matches
}
onMounted(() => {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return
  coarseMql = window.matchMedia('(pointer: coarse)')
  coarse.value = coarseMql.matches
  coarseMql.addEventListener?.('change', onCoarse)
})
onBeforeUnmount(() => coarseMql?.removeEventListener?.('change', onCoarse))

const patternsSection = useTemplateRef<InstanceType<typeof CustomPatternsSection>>('patternsSection')
/** the opened, empty section closed and left: the menu's trigger takes
 *  the focus the toggle held */
async function focusMenu() {
  await nextTick()
  rootEl.value?.querySelector<HTMLElement>('[data-testid="registry-menu"]')?.focus()
}

const moreItems = computed<TorToolbarMoreItem[]>(() => [
  ...(wide.value
    ? []
    : [
        // Q3's row: below 1024 the two icon buttons fold into the menu
        {
          key: 'zen',
          label: props.zen ? 'Exit zen' : 'Zen mode',
          title: props.zen ? 'Exit zen (f)' : 'Zen: hide app chrome (f)',
          icon: 'fullscreen',
          on: !!props.zen,
          testid: 'registry-zen',
          action: () => emit('toggle-zen'),
        },
        {
          key: 'help',
          label: 'Keyboard shortcuts',
          title: 'Keyboard shortcuts (?)',
          icon: 'help',
          testid: 'registry-help',
          action: () => emit('toggle-help'),
        },
      ]),
  // Custom patterns leaves the list at zero; the menu opens it (R6)
  ...(patternsSection.value && !patternsSection.value.shown
    ? [
        {
          key: 'patterns',
          label: 'Custom patterns',
          title: 'Patterns written by hand',
          icon: 'plus',
          testid: 'registry-patterns',
          action: () => void patternsSection.value?.reveal(),
        },
      ]
    : []),
  ...(wide.value
    ? [
        props.view === 'list'
          ? {
              key: 'table',
              label: 'Show as table',
              title: 'The full-width sortable table',
              icon: 'rows',
              testid: 'view-table',
              action: () => emit('view', 'table'),
            }
          : {
              key: 'list',
              label: 'Show as list',
              title: 'Two lines beside the detail or overview',
              icon: 'list',
              testid: 'view-list',
              action: () => emit('view', 'list'),
            },
      ]
    : []),
])

// --- R6: the quick row — Category ▾ · Override · Sort ------------------------

const catMenuOpen = ref(false)
const catItemEls = useTemplateRef<HTMLButtonElement[]>('catItemEls')

// S4: the menu rides TorPopover (the ONE popover engine — §3.6): the
// clipping fix it used to hand-roll (body-level teleport, viewport
// clamping, outside-pointerdown, Esc + focus return) is the engine's
// own law now. Opening still moves focus onto the first item (the
// popover law; TorPopover focuses the panel, the roving takes over).
watch(catMenuOpen, (on) => {
  if (!on) return
  void nextTick(() => catItemEls.value?.[0]?.focus({ preventScroll: true }))
})

const onCatKey = popoverKey(() => catItemEls.value ?? [])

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
const sortItemEls = useTemplateRef<HTMLButtonElement[]>('sortItemEls')

/** the walk covers the keys and then the direction pair; the focus at
 *  opening is a key's alone (the watch below) */
const sortListEl = useTemplateRef<HTMLElement>('sortListEl')
const onSortKey = popoverKey(() => [...(sortListEl.value?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? [])])

/** the control's name (its aria-label and tooltip): the key, then the
 *  direction in words — the List's grammar (TestRunTable.vue); the
 *  visible arrow is the direction for the eye */
const sortName = computed(
  () => `Sort: ${SORT_LABELS[props.sortKey]}, ${props.sortDir === 'asc' ? 'ascending' : 'descending'}`,
)

/** a menu pick: the host's toggle (the same key flips the direction, a
 *  new one opens in its own natural order); the direction pair rides
 *  the same emit — the other way over the current key IS the flip, on
 *  every host (the report's tab binds `sort` alone) */
function pickSort(k: RegistrySortKey) {
  sortMenuOpen.value = false
  emit('sort', k)
}

function setSortDir(dir: 'asc' | 'desc') {
  sortMenuOpen.value = false
  if (dir !== props.sortDir) emit('sort', props.sortKey)
}

/** opening the menu moves focus in (the checked item when set) */
watch(sortMenuOpen, (on) => {
  if (!on) return
  void nextTick(() => {
    const items = sortItemEls.value ?? []
    const checked = items.findIndex((b) => b?.getAttribute('aria-checked') === 'true')
    items[checked >= 0 ? checked : 0]?.focus()
  })
})

// --- R7 / D9 / Q2: Group by — the ONE TorGroupLevels in the quick slot, the state the host's ---

/** the lane's OWN memory (a host that passes no `groupBy`: the report's
 *  Defects tab): default FLAT with the chips (the advisor's Q3 ruling:
 *  Status is opt-in, never the resting posture); it dies with the
 *  lane's mount. No session-storage key holds the grouping on any host
 *  (the lane used to keep `tor.defects.groupBy:<project>`; retired) */
const ownGroupBy = ref('')

/** the grouping in force: the host's when it passes one, else the
 *  lane's own */
const groupBy = computed<string>(() => props.groupBy ?? ownGroupBy.value)
/** the ordered levels (the grammar's known keys) */
const levels = computed(() => parseRegistryLevels(groupBy.value))
/** Status is a level: the group heads carry the state, so the rows drop
 *  their glyph and the chips row drops (the active-chip note stays) */
const statusLevel = computed(() => levels.value.includes('status'))

/** the registry's own dimension vocabulary, the control's `groups`: one
 *  group, Defect (the labels are registryRows' GROUP_DIMS) */
const DEFECT_GROUPS: PickerGroup[] = [
  {
    key: 'defect-status',
    label: 'Defect',
    fields: GROUP_DIMS.map((d) => ({ key: d.value, name: d.label, kind: 'enum' as const })),
  },
]

/** the control's write: the host's URL, or the lane's own memory */
function onGroupLevels(v: string) {
  const next = parseRegistryLevels(v).join(',')
  if (props.groupBy !== undefined) emit('set-group-by', next)
  else ownGroupBy.value = next
}

/** the compact control form (the None chip stays, the add word drops)
 *  while the lane's root is under 640px: the PANE's width, measured, as
 *  the 360px Workspace pane is narrower than the viewport */
const groupCompact = ref(false)
let groupRo: ResizeObserver | undefined
onMounted(() => {
  const node = rootEl.value
  if (!node) return
  groupCompact.value = node.clientWidth > 0 && node.clientWidth < 640
  if (typeof ResizeObserver === 'undefined') return
  groupRo = new ResizeObserver(() => {
    groupCompact.value = node.clientWidth > 0 && node.clientWidth < 640
  })
  groupRo.observe(node)
})
onBeforeUnmount(() => groupRo?.disconnect())

/** the rows, grouped client-side (no backend) into the levels' TREE; root
 *  rows (rows with no level-1 key on the wire) render AFTER the groups as
 *  flat leaves, and a row with no key at a deeper level sits directly
 *  under the nearest group that names it — never an "Unknown" group (the
 *  parity law) */
const grouped = computed(() => groupRegistryRows(props.rows, levels.value))

/** the expanded group keys: a Status group starts expanded for Suggested
 *  and Open alone, AT EVERY LEVEL (R7), every other group expanded;
 *  collapses are the user's own and survive data reloads */
const expanded = ref<Set<string>>(defaultExpandedKeys(levels.value, grouped.value.groups))
/** keys the user collapsed THEMSELVES: their collapse survives a
 *  data reload (a group emptying and returning), so a late-landing
 *  reload never re-opens what they closed */
const userCollapsed = new Set<string>()
watch(
  () => levels.value.join(','),
  () => {
    userCollapsed.clear()
    expanded.value = defaultExpandedKeys(levels.value, grouped.value.groups)
  },
)
// the review round's minor: the defaults must also apply to groups
// that FIRST APPEAR after mount (the async feed landing, a reload,
// a state materializing mid-session) — not only when the grouping
// menu is used. A NEW key follows the default law unless the user
// collapsed it themselves; an EXISTING key keeps its current state.
watch(grouped, (g, prev) => {
  const known = new Set(walkGroups(prev?.groups ?? []).map((x) => x.key))
  let changed = false
  const next = new Set(expanded.value)
  for (const key of defaultExpandedKeys(levels.value, g.groups)) {
    if (!known.has(key) && !userCollapsed.has(key) && !next.has(key)) {
      next.add(key)
      changed = true
    }
  }
  if (changed) expanded.value = next
})

/** the list as rendered (design 5, the tree): a FLAT run of items in
 *  visual order, each group followed by its subgroups and then its direct
 *  rows while it is expanded, the root rows last. A row's depth is its
 *  group's depth + 1 (0 for a root row): its aria-level is that + 1 */
type RenderItem = { kind: 'group'; g: RegistryGroup } | { kind: 'row'; row: UnifiedRow; depth: number }
const renderItems = computed<RenderItem[]>(() => {
  const out: RenderItem[] = []
  const visit = (g: RegistryGroup): void => {
    out.push({ kind: 'group', g })
    if (!expanded.value.has(g.key)) return
    g.groups.forEach(visit)
    for (const row of g.rows) out.push({ kind: 'row', row, depth: g.depth + 1 })
  }
  grouped.value.groups.forEach(visit)
  for (const row of grouped.value.rootRows) out.push({ kind: 'row', row, depth: 0 })
  return out
})

/** D15 (openspec unify-defects-runs-anatomy): the group rows are
 *  TorListRows whose root is the TREEITEM (role, level, aria-expanded
 *  and aria-controls naming the child groups and rows it shows); the
 *  toggle in the title slot is the activation target with no expanded
 *  state of its own. The meta slot reads the pluralized count ("2
 *  defects", every row under the group) and then the lane breakdown when
 *  the group MIXES lanes ("2 open · 1 suggested", the head's own grammar).
 *  No sums are invented for a counts slot (D14): the registry's rows carry
 *  text facts, and a lane has no single state glyph (the Open lane holds
 *  New and Open alike) */
const domIdOf = (id: string): string => `reg-${id.replace(/[^\w-]/g, '')}`
const groupDomId = (key: string): string => `reg-g-${key.replace(/[^\w-]/g, '_')}`

function groupControls(g: RegistryGroup): string | undefined {
  if (!expanded.value.has(g.key)) return undefined
  const ids = [...g.groups.map((c) => groupDomId(c.key)), ...g.rows.map((r) => domIdOf(r.id))]
  return ids.length ? ids.join(' ') : undefined
}

function groupCount(g: RegistryGroup): string {
  const all = groupRowsDeep(g)
  const lanes = REGISTRY_CHIPS.map((c) => [c, all.filter((r) => rowLane(r) === c).length] as const).filter(
    ([, n]) => n > 0,
  )
  const head = pluralize(all.length, 'defect')
  // one lane: the count alone says it (the group's own label names the lane)
  if (lanes.length < 2) return head
  return `${head} · ${lanes.map(([c, n]) => `${n} ${CHIP_WORDS[c]}`).join(' · ')}`
}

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
  // the row may sit inside a collapsed group (at any depth): expand its
  // whole ancestry (never toggle — an expanded group must never collapse
  // under j/k), focus
  const path = ancestryOf(id)
  if (path.length && path.some((g) => !expanded.value.has(g.key))) {
    const next = new Set(expanded.value)
    for (const g of path) next.add(g.key)
    expanded.value = next
    void nextTick(() =>
      (rootEl.value?.querySelector(`${q} .dopen`) as HTMLElement | null)?.focus(),
    )
  }
}

// ── THE WALK (refine-shell-and-tables R10 to R14) ───────────────────────

const rowWalkKey = (r: UnifiedRow) => `r:${r.id}`
const headWalkKey = (g: RegistryGroup) => `g:${g.key}`

/** the list's stops in the order it shows them: the tree's heads and rows,
 *  or the table's rows */
const walkKeys = computed(() =>
  laneBody.value === 'list'
    ? renderItems.value.map((it) => (it.kind === 'group' ? headWalkKey(it.g) : rowWalkKey(it.row)))
    : props.rows.map(rowWalkKey),
)
/** the row last focused is kept per list: the Defects page's by project,
 *  a test run report's tab by its test run */
const route = useRoute() as ReturnType<typeof useRoute> | undefined
const { stop: tabStop, remember } = useListWalk(
  () =>
    props.keysSelect
      ? `defects:${props.project}`
      : `report-defects:${props.project}:${String(route?.params?.testrunId ?? '')}`,
  () => walkKeys.value,
)

/** the heads over a key, nearest first ([] at the root) */
function headsOf(key: string): string[] {
  const find = (groups: readonly RegistryGroup[], above: string[]): string[] | null => {
    for (const g of groups) {
      if (headWalkKey(g) === key) return above
      const here = [headWalkKey(g), ...above]
      if (g.rows.some((r) => rowWalkKey(r) === key)) return here
      const inner = find(g.groups, here)
      if (inner) return inner
    }
    return null
  }
  return find(grouped.value.groups, []) ?? []
}

/** the key of the row or group head an element stands in */
function walkKeyAt(target: EventTarget | null): string | null {
  const el = (target as Element | null)?.closest<HTMLElement>('[data-row-id], [data-group]')
  if (!el) return null
  return el.dataset.group === undefined ? `r:${el.dataset.rowId}` : `g:${el.dataset.group}`
}

function onListFocusIn(e: FocusEvent) {
  const key = walkKeyAt(e.target)
  if (key) remember(key, headsOf(key))
}

/** a press on any control of a row or head: right and left open and close a
 *  head's group (a row does nothing with them), the arrows, Home and End
 *  walk */
function onListKeydown(e: KeyboardEvent) {
  const key = walkKeyAt(e.target)
  if (!key) return
  if (key.startsWith('g:')) {
    const group = key.slice(2)
    const arrow = headArrow(e, expanded.value.has(group))
    if (arrow) {
      e.preventDefault()
      if (arrow === 'toggle') toggleGroup(group)
      return
    }
  }
  const move = walkMove(e)
  if (!move) return
  e.preventDefault()
  const to = walkTarget(walkKeys.value, key, move)
  if (to !== null) focusWalkKey(rootEl.value, to)
}

/** every key of the list, closed groups' contents included */
function everyKey(): readonly string[] {
  if (laneBody.value !== 'list') return walkKeys.value
  const under = (g: RegistryGroup): string[] => [headWalkKey(g), ...g.groups.flatMap(under), ...g.rows.map(rowWalkKey)]
  return [...grouped.value.groups.flatMap(under), ...grouped.value.rootRows.map(rowWalkKey)]
}

/** j and k (R14) walk ROWS from where the walk stands: the head that holds
 *  the focus, else the cursor's row. A closed group's rows are walked too
 *  (focusRow opens it). '' = stay on a head with no row that way; null =
 *  the list does not know the place */
function stepRow(delta: 1 | -1, cursor: string): string | null {
  const keys = everyKey()
  const held = rootEl.value?.contains(document.activeElement) ? walkKeyAt(document.activeElement) : null
  const head = held?.startsWith('g:') ? held : null
  const from = keys.indexOf(head ?? `r:${cursor}`)
  if (from < 0) return null
  for (let i = from + delta; i >= 0 && i < keys.length; i += delta) {
    if (keys[i]!.startsWith('r:')) return keys[i]!.slice(2)
  }
  return head ? '' : cursor
}

/** the groups holding a row, outermost first ([] when it is a root row) */
function ancestryOf(id: string): RegistryGroup[] {
  const find = (groups: readonly RegistryGroup[]): RegistryGroup[] | null => {
    for (const g of groups) {
      if (g.rows.some((r) => r.id === id)) return [g]
      const inner = find(g.groups)
      if (inner) return [g, ...inner]
    }
    return null
  }
  return find(grouped.value.groups) ?? []
}

// --- the ONE keymap's lane hooks (keymap.ts) ----------------------------------

/** THE ONE BAR (add-ui-page-anatomy task 2.B, R-U3): the registry's
 *  search IS the structured filter, one TorFilter in RSQL mode,
 *  context=defects, inside the TorFilterBar's search slot (L28, L29).
 *  The words are the search: the rawGrammar hook maps each bare word to
 *  its own `title~=` chip before the commit (defectsSearchGrammar), the
 *  server narrows the defect feeds by the same predicate ?q= applies,
 *  and the shell's client pass keeps the suggestions and mutes the
 *  words match. The tokens are the filter: status, category, test case
 *  and test run, as before. The text-mode bar is gone. An old `?q=` link
 *  stands in this bar as one `title~=` term (useDefectsRoute folds it in). */
const theFilter = ref<InstanceType<typeof TorFilter> | null>(null)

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
/* THE WHEEL (openspec unify-defects-runs-look, design 4): on a fine pointer
 * an overflowing strip takes a vertical wheel as its sideways scroll until
 * its end, then the wheel's delta FORWARDS to the lane's scroller (wired
 * below, once `laneScrollEl` exists; the fix round's F-R1, the master's
 * ruling: the strip sits outside `.lane-scroll`, so the released wheel
 * would otherwise move nothing at the wide tiers; while the scroller
 * cannot take it — the compact tier, its content fitting — the pointer's
 * container acts as today). ONE composable serves both strips (its
 * guardrails are its header's). The wiring sits below, once
 * `laneScrollEl` exists */
/** THE SELECT-ALL'S HOME (Q8, F1): below 1024 and on a coarse pointer the
 *  box leaves the quick row for the Select mode's bar ("All shown"); the
 *  condition is the Select verb's own, so a host that offers no Select
 *  mode (it passes no `selecting`) keeps the box in the quick row */
const selectAllInBar = computed(() => props.selecting !== undefined && (!wide.value || coarse.value))
/* THE HEAD FOLD (fix-mobile-parity-2, the owner's report 4: "Defect
 * scroll down needs to hide header on mobile as well, same as
 * tests"): ONE composable (useScrollFold — the tests list's own
 * guarded position fold: fold past 32px, unfold under 8px, the
 * range guard against the short-list flip-flop, snap-not-animate).
 * The old local copy (24px, no hysteresis, no range guard) folded
 * only the count line — through a selector that never matched (the
 * count lives OUTSIDE the scroller); the WHOLE head block folds
 * now, rows win the viewport. */
const laneScrollEl = ref<HTMLElement | null>(null)
const { folded: laneScrolled, onScroll: onLaneScroll } = useScrollFold(laneScrollEl)
useWheelSideways(rlQuickEl, laneScrollEl)
useWheelSideways(chipRowEl, laneScrollEl)

/** THE structured filter beside the search (fix-defects-surfaces
 *  task 2): the server now exposes the defect fields — the same
 *  TorFilter in RSQL mode, context=defects (status, category, test
 *  case, test run). Its own 32px bar, one row under the search (the
 *  pane's width law: two half-width bars cannot carry filter chips;
 *  the cluster keeps the report's vertical order — search, filter,
 *  quick row, chips). While the bar HAS THE KEYS (the focus in it, a
 *  panel or its dialog open) the shared filterEdit store carries the
 *  signal (overlayOpen below); its `editing` LINGERS 160 ms after a blur
 *  and is no overlay here (fix-registry-key-race: a reader's quick j/k/x
 *  after leaving the bar must not be dropped). */
const filterEdit = useFilterEditStore()

/** the overlay guard's lane half: the menus, an armed T2 strip, the
 *  category row or the bulk mute surface — while one is open the
 *  shell's keymap yields (only '?' and Esc stay live) */
function overlayOpen(): boolean {
  return (
    filterEdit.hasKeys ||
    sortMenuOpen.value ||
    catMenuOpen.value ||
    !!stripTo.value ||
    !!queueBulkStrip.value ||
    !!queueMergeStrip.value ||
    mergeOpen.value ||
    catOpen.value ||
    !!props.bulkMuteCases
  )
}

defineExpose({
  focusSearch: () => theFilter.value?.focus(),
  focusRow,
  /** the next row for the shell's j/k walk */
  stepRow,
  overlayOpen,
  escClose,
  escAvailable,
  /** the rows scroller — the shell binds useLiveList's container to
   *  it (the at-top/hover probes + the reveal scroll) */
  scrollEl: laneScrollEl,
})

/** the Esc ladder's lane rung: close this pane's own open things
 *  (every strip and menu at once), never the detail under them */
function escClose(): boolean {
  let closed = false
  for (const close of [
    () => (sortMenuOpen.value ? ((sortMenuOpen.value = false), true) : false),
    () => (catMenuOpen.value ? ((catMenuOpen.value = false), true) : false),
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

/** does the lane rung have anything to close? MIRRORS escClose's
 *  closable list exactly (the S4 fix round): `filterEdit.hasKeys` is
 *  an overlayOpen() state with NO lane rung — the filter editor
 *  owns its own Esc — so it must not claim the press here either;
 *  a claimed-but-unanswered Esc is swallowed and blocks zen's exit */
function escAvailable(): boolean {
  return !!(
    sortMenuOpen.value ||
    catMenuOpen.value ||
    stripTo.value ||
    queueBulkStrip.value ||
    queueMergeStrip.value ||
    mergeOpen.value ||
    catOpen.value ||
    props.bulkMuteCases
  )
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

// --- the mixed selection (openspec simplify-defects-list, R2) -------------

const suggestionCount = computed(() => pluralize(selectedSuggestions.value.length, 'suggestion'))
const defectCount = computed(() => pluralize(selectedDefects.value.length, 'defect'))

/** once a verb took the suggestions out of the selection the bar shows
 *  the defects' verbs: the focus lands on the first of them (the pressed
 *  button and its group are gone) */
async function landOnDefects() {
  await nextTick()
  if (mixedSelection.value || !selectedDefects.value.length) return
  rootEl.value?.querySelector<HTMLElement>('[data-testid="bulk-known"]')?.focus()
}

/** drop the suggestions from the selection; nothing is sent */
function keepDefects() {
  queueBulkStrip.value = ''
  for (const r of selectedSuggestions.value) emit('toggle-row', r, false)
  void landOnDefects()
}

/** the suggestions' verb goes out; from a mixed selection the focus then
 *  lands on the defects that stay */
function sendQueueBulk(action: 'confirm' | 'dismiss', until?: number) {
  const mixed = mixedSelection.value
  const ids = selectedSuggestions.value.map((r) => r.id)
  if (until === undefined) emit('queue-bulk', action, ids)
  else emit('queue-bulk', action, ids, until)
  if (mixed) void landOnDefects()
}

/** NO DEFECT VERB WHILE THE SELECTION IS MIXED: what a defect verb had
 *  open closes, as does every strip when a refusal takes the rows */
function closeDefectVerbs() {
  stripTo.value = ''
  mergeOpen.value = false
  catOpen.value = false
  queueMergeStrip.value = ''
  if (props.bulkMuteCases) emit('bulk-mute-done')
}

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
  sendQueueBulk(action)
}

function confirmQueueBulkStrip() {
  const action = queueBulkStrip.value
  const until = queueBulkUntilMs()
  queueBulkStrip.value = ''
  if (!action || !queueSelectedCount.value) return
  sendQueueBulk(action, until || undefined)
}

const queueBulkCopy = computed(() => {
  const n = queueSelectedCount.value
  const verb = queueBulkStrip.value === 'confirm' ? 'Confirm' : 'Dismiss'
  const tail =
    queueBulkStrip.value === 'confirm'
      ? 'Each creates or attaches a defect and mutes its case.'
      : `The failures stay unassigned. New failures of these shapes stay quiet and open no new suggestions${
          queueBulkExpiry.value === 'never' || (queueBulkExpiry.value === 'custom' && !queueBulkDate.value)
            ? '; each suggestion reopens from the Dismissed filter in Defects.'
            : '; each suggestion resurfaces on its own after the chosen date.'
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

watch(mixedSelection, (mixed) => {
  if (mixed) closeDefectVerbs()
})
watch(refused, (now) => {
  if (!now) return
  closeDefectVerbs()
  queueBulkStrip.value = ''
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

/** the empty state (D12: one TorEmptyState, no prose empty paragraph;
 *  add-ui-page-anatomy task 2.B): the title names the composition
 *  honestly (U1), the hint is ONE guidance sentence (the TorEmptyState
 *  chapter's law: what to DO next, once; the R1 explainer's three
 *  sentences live in the ? sheet, never here). With no filter, search,
 *  category or override active the registry is empty ("No defects yet",
 *  design 5's copy); with any of them active the state is a filtered
 *  MISS, and its title says so ("No matching rows"): an empty page under
 *  a search never claims the registry holds nothing (the UI review's
 *  P1-3, the old showExplainer's four checks restored) */
/** is anything filtering? (the empty state's two branches) */
const filtered = computed(
  () => props.chips.size > 0 || !!props.search || !!props.filter || !!props.cat || props.override,
)

/** D20: the ONE verb of every filtered miss clears everything that
 *  filters: the chips, the search, the structured filter, Category and
 *  Override (each through its own emit: the host owns every key) */
function clearFilters() {
  emit('chip-clear')
  if (props.search) emit('update:search', '')
  if (props.filter) emit('update:filter', '')
  if (props.cat) emit('update:cat', '')
  if (props.override) emit('toggle-override')
}

const emptyState = computed<{ title: string; hint: string }>(() => {
  // a refused filter has no list: the line above says what happened and
  // carries the verbs, so this state has none (R4)
  if (refused.value)
    return { title: 'No list for this filter', hint: 'It returns when the filter can be read.' }
  if (!filtered.value)
    // the host's pair, when it gave one (the report: what is true of its
    // run); else the registry's own, project-wide words (the Defects page)
    return props.emptyCopy ?? {
      title: 'No defects yet',
      hint: 'Defects appear when a suggestion is confirmed, mutes when cases are muted.',
    }
  // D20 (openspec unify-defects-runs-anatomy): the reference's noun and
  // verb: one title for every filtered miss, whatever filtered ("No
  // defects match this filter" + "Clear the filters"); the old
  // per-composition titles ("No matching rows", "No rows", "No <set>
  // rows match <via>.") retire. ONE hint survives under the generic
  // title: the chips Muted and Closed alone
  if (
    props.chips.has('muted') &&
    props.chips.has('closed') &&
    !props.chips.has('queue') &&
    !props.chips.has('open') &&
    !props.search &&
    !props.filter &&
    !props.cat &&
    !props.override
  )
    return {
      title: 'No defects match this filter',
      hint: 'A defect-driven mute lifts the moment its defect closes, so a mute can never be closed.',
    }
  return { title: 'No defects match this filter', hint: '' }
})
</script>

<template>
  <div
    ref="rootEl"
    class="lane"
    :class="{ 'lane-scrolled': laneScrolled }"
  >
    <!-- R1: the PANE HEAD, the report's rp-head grammar — the canvas h1
         and its 3-line subtitle are gone (the left pane owns the
         header; the explainer moved to the empty state and the ?
         sheet). ONE SHELL (fix-one-shell M4): the crumbbar renders
         only on the bare mount — with the app shell the top bar
         carries Projects › project › Defects and the pane starts
         below it. -->
    <div class="rl-head">
      <div
        v-if="bare"
        class="rl-crumbbar"
      >
        <Breadcrumbs
          testid="defects-breadcrumb"
          :segments="crumbSegments"
        />
      </div>
      <!-- THE PANE HEAD on TorPaneHeader level 1 (add-ui-page-anatomy
           task 2.B; design 2's two rows): the TOP row leads with
           nothing (Defects has no back link and no Overview verb) and
           carries the live dot, zen, the help trigger and the one
           TorToolbarMore; the TITLE row beneath holds the h1 with its
           count ("4 defects") and the breakdown ("2 open · 2
           suggested"), so the h1 sits at the report's y (glance
           question 1). The count line reads through the header's
           count and meta (L34). THE HEAD FOLD (useScrollFold) stays
           this wrapper's: the whole head block snaps away once the
           rows scroll past 32px and unfolds under 8px (§6.2's
           collapse law: the height SNAPS, only the content fades). -->
      <TorPaneHeader
        class="rl-pane-head"
        :title="titled ? 'Defects' : ''"
        :level="1"
        size="xl"
        :count="pending || unread ? undefined : { n: totalCount, noun: 'defect' }"
        :counting="pending"
        :unread="unread"
        :meta="countMeta"
      >
        <!-- M8 (unify-defects-runs-anatomy): THE OVERVIEW IS A VERB, never
             a stack: the pane head's nav leads with it (the Workspace's
             form: the report's and Cases' onOverviewButton); below 1024
             it opens the Overview in a sheet over the list, the URL
             unchanged; from 1024 up it clears the selection and reads
             the list anatomy. The host that passes no overviewVerb (the
             report's Defects tab) gets no nav at all -->
        <template
          v-if="overviewVerb || selecting !== undefined"
          #nav
        >
          <button
            v-if="overviewVerb"
            type="button"
            class="tor-pane-header-verb tor-hit"
            data-testid="registry-overview-btn"
            @click="emit('overview')"
          >
            Overview
          </button>
          <!-- Q5 (unify-defects-runs-anatomy): THE SELECT VERB, a visible
               way into the per-row checkboxes on a phone (no hover), never
               a long press: at the compact tier and on coarse pointers.
               It enters selection mode: every checkbox revealed, a tap
               toggles and never opens, the bulk bar from zero selected
               with Done, Esc as the ladder's last rung -->
          <button
            v-if="selecting !== undefined && (!wide || coarse)"
            type="button"
            class="tor-pane-header-verb tor-hit"
            :class="{ on: selecting }"
            :aria-pressed="selecting === true"
            :disabled="refused"
            data-testid="registry-select"
            @click="selecting ? emit('select-done') : emit('select')"
          >
            Select
          </button>
        </template>
        <template #actions>
          <!-- THE ONE LIVE DOT (S4, §8.5): the SSE connection's state
               on the pane head: spring pulse = live, muted = retrying;
               no second dot anywhere on the surface. The primitive's
               `live` prop is a boolean; the registry's connection is
               the store's five states, so the dot rides the actions
               slot with its own state (ledgered for the primitive's
               owner) -->
          <TorLiveDot
            v-if="liveState"
            :state="liveState as never"
          />
          <!-- Q2 (unify-defects-runs-anatomy): THE MANUAL REFRESH beside the
               live dot, at every tier (the Defects page: the report's
               Defects tab passes no live state and renders none). The
               control height + .tor-hit; the host's live classify path
               decides where an arrival lands -->
          <button
            v-if="liveState"
            type="button"
            class="rl-refresh tor-hit"
            title="Refresh defects"
            aria-label="Refresh defects"
            data-testid="registry-refresh"
            @click="emit('refresh')"
          >
            <TorIcon
              name="refresh"
              :size="14"
            />
          </button>
          <!-- the zen toggle (§7.6's enter rule: a toolbar button beside
               the help trigger; the shell owns useZen) -->
          <button
            v-if="wide"
            class="rl-iconbtn tor-hit"
            type="button"
            :class="{ on: zen }"
            :title="zen ? 'Exit zen (f)' : 'Zen: hide app chrome (f)'"
            :aria-label="zen ? 'Exit zen' : 'Zen'"
            :aria-pressed="zen"
            data-testid="registry-zen"
            @click="emit('toggle-zen')"
          >
            <TorIcon
              name="fullscreen"
              :size="14"
            />
          </button>
          <!-- the cheat sheet's visible trigger (X11: the sheet is the
               explainer's other home); `?` stays the keyboard path. NOT UNDER
               A FINGER from 1024 up (openspec fix-touch-floors-rest, R10):
               the head's verbs already touch the live dot in a 340px lane,
               two icons 44 wide do not stand beside them, and the help lists
               keys; `?` still opens it for a reader with a keyboard, and
               below 1024 it rides the one menu, as today -->
          <button
            v-if="wide && !coarse"
            class="rl-iconbtn tor-hit"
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
          <!-- R8: the ⋯ menu, the List|Table toggle's home (the one
               TorToolbarMore of this header, L33) -->
          <TorToolbarMore
            label="Defects menu"
            :items="moreItems"
            testid="registry-menu"
          />
        </template>
      </TorPaneHeader>
    </div>

    <!-- R6 + D3 (add-ui-page-anatomy task 2.B): THE FILTER BAR on
         TorFilterBar, the report's order: SEARCH (the ONE TorFilter:
         words and tokens in the same bar, the text-mode bar retired,
         L28/L29), then the QUICK row, then the STATUS chips (the
         registry's own chip grammar: Total, Open, Closed, Suggested,
         Dismissed and Muted are not palette statuses, so they ride the
         status slot as the surface's own capsules). All fixed; the
         rows scroll under them. -->
    <div class="rl-controls">
      <TorFilterBar
        class="rl-filterbar"
        label="Filter defects"
      >
        <template #search>
          <!-- THE ONE BAR: TorFilter in RSQL mode, context=defects
               (status, category, test case, test run and the title
               field). The rawGrammar hook maps each bare word to its own
               title~= chip before the commit (defectsSearchGrammar), so
               `card form` narrows to the titles holding both words in
               any position, and the client pass keeps the suggestions
               and mutes the words match. THE PLACEHOLDER (unify-defects-
               runs-anatomy, D7) takes the Cases form: one short line
               that keeps the promise ("Search: words, status==open": 183px in
               the app font, whole at 360, at 390 and in the 1440 split,
               where the longer line was cut: the UI review's P1); the
               accessible label keeps the WHOLE
               promise (titles, messages, test cases). While its
               popovers/editing overlay are open the shared filterEdit
               store carries the signal (overlayOpen below). -->
          <TorFilter
            ref="theFilter"
            class="rl-filter"
            :filter="filter"
            :error="filterError"
            context="defects"
            :project="project"
            :raw-grammar="defectsSearchGrammar"
            placeholder="Search: words, status==open"
            label="Search defects (words match titles, messages and test cases; tokens match the defect fields)"
            testid="defect-search"
            aria-keyshortcuts="/"
            @update:filter="emit('update:filter', $event)"
          />
        </template>
        <template #quick>
          <!-- THE QUICK ROW (openspec unify-defects-runs-look, design 4, Q8):
               ONE LINE at every tier and pointer, the touch strip
               everywhere (nowrap, the hidden scrollbar, the edge fades
               only while it can scroll, the wheel sideways on a fine
               pointer). THE ORDER, at every tier: Sort, Group by,
               Category, Override (the spacer retired). The select-all
               stands first from 1024 on a fine pointer; below 1024 and on
               a coarse pointer it moves to the Select mode's bar (the
               Select verb's own condition) -->
          <div
            ref="rlQuickEl"
            class="rl-quick"
            :data-scroll="rlQuickFade"
          >
            <label
              v-if="laneBody === 'list' && rows.length && !selectAllInBar && !unlisted"
              class="rl-bulk tor-hit tor-hit-box"
            >
              <input
                type="checkbox"
                class="checkbox"
                :checked="allShownSelected"
                :disabled="!anySelectable"
                aria-label="Select all shown defects"
                data-testid="bulk-all"
                @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
              >
            </label>
            <!-- D8 (unify-defects-runs-anatomy): THE SORT TRIGGER in the
                 Test runs list's grammar at every tier (its .sortctl):
                 one control at --tor-control-h with .tor-hit, "Sort:
                 <key>", the direction an ARROW glyph, a caret. The menu
                 lists SORT_MENU and the direction pair ("Ascending",
                 "Descending"); a re-click on the same key still flips
                 the direction; the text never collapses to an icon (m6).
                 The link-style .sortbtn retires -->
            <TorPopover
              v-model:open="sortMenuOpen"
              kind="menu"
              label="Sort defects"
              placement="bottom-start"
            >
              <template #trigger="{ props: tp }">
                <button
                  v-bind="tp"
                  type="button"
                  class="sortctl tor-hit"
                  :aria-label="sortName"
                  :title="sortName"
                  data-testid="registry-sort"
                >
                  <TorIcon
                    class="sortctl-dir"
                    :name="sortDir === 'asc' ? 'sort-up' : 'sort-down'"
                    :size="12"
                  />
                  <span class="sortctl-text">Sort: <span class="sortctl-key">{{ SORT_LABELS[sortKey] }}</span></span>
                  <TorIcon
                    class="rl-caret"
                    name="chevron-down"
                    :size="12"
                  />
                </button>
              </template>
              <div
                ref="sortListEl"
                class="rl-pop-items"
                @keydown="onSortKey"
              >
                <button
                  v-for="k in SORT_MENU"
                  :key="k"
                  ref="sortItemEls"
                  type="button"
                  class="rl-pop-item tor-ring-inset"
                  role="menuitemradio"
                  :aria-checked="sortKey === k"
                  :data-testid="`registry-sort-${k}`"
                  @click="pickSort(k)"
                >
                  <span class="rl-pop-label">{{ SORT_LABELS[k] }}</span>
                  <span
                    v-if="sortKey === k"
                    class="rl-pop-check"
                    aria-hidden="true"
                  >✓</span>
                </button>
                <!-- the direction pair: the current key, the chosen way
                     (the check glyph carries the state, never hue alone) -->
                <div
                  class="sort-dir"
                  role="group"
                  aria-label="Direction"
                >
                  <button
                    type="button"
                    class="rl-pop-item dir-item tor-ring-inset"
                    role="menuitemradio"
                    :aria-checked="sortDir === 'desc'"
                    data-testid="registry-sort-dir-desc"
                    @click="setSortDir('desc')"
                  >
                    <TorIcon
                      class="dir-ico"
                      name="sort-down"
                      :size="12"
                    />
                    <span class="rl-pop-label">Descending</span>
                    <span
                      v-if="sortDir === 'desc'"
                      class="rl-pop-check"
                      aria-hidden="true"
                    >✓</span>
                  </button>
                  <button
                    type="button"
                    class="rl-pop-item dir-item tor-ring-inset"
                    role="menuitemradio"
                    :aria-checked="sortDir === 'asc'"
                    data-testid="registry-sort-dir-asc"
                    @click="setSortDir('asc')"
                  >
                    <TorIcon
                      class="dir-ico"
                      name="sort-up"
                      :size="12"
                    />
                    <span class="rl-pop-label">Ascending</span>
                    <span
                      v-if="sortDir === 'asc'"
                      class="rl-pop-check"
                      aria-hidden="true"
                    >✓</span>
                  </button>
                </div>
              </div>
            </TorPopover>
            <!-- Q2 (openspec unify-defects-runs-look): THE ONE GROUP BY
                 CONTROL, TorGroupLevels (the Test runs list's and the
                 dashboards'), on the registry's own dimensions: Status,
                 Category and Test case as up to three nested levels
                 (the URL's levels grammar), no run dimension, no
                 Favorites, Recent or Templates, no quick chips; compact
                 while the pane is under 640px. The state is the HOST's
                 (groupBy / set-group-by) or the lane's own memory -->
            <TorGroupLevels
              :model-value="levels.join(',')"
              :groups="DEFECT_GROUPS"
              :max-levels="REGISTRY_MAX_LEVELS"
              :compact="groupCompact"
              :quick-chips="false"
              band
              testid="registry-group"
              @update:model-value="onGroupLevels"
            />
            <!-- S4: the menus ride TorPopover (the ONE popover engine):
             the trigger slot carries the aria pair, the panel is the
             engine's own (teleported, viewport-clamped, outside-close,
             Esc + focus return through the layer stack) -->
            <TorPopover
              v-model:open="catMenuOpen"
              kind="menu"
              label="Filter by category"
            >
              <template #trigger="{ props: tp }">
                <button
                  v-bind="tp"
                  type="button"
                  class="rl-qbtn tor-hit"
                  :class="{ on: !!cat }"
                  :title="cat ? `Category: ${cat}` : 'Filter by category'"
                  data-testid="registry-category"
                >
                  {{ catLabel }}
                  <TorIcon
                    class="rl-caret"
                    name="chevron-down"
                    :size="12"
                  />
                </button>
              </template>
              <div
                class="rl-pop-items"
                @keydown="onCatKey"
              >
                <button
                  v-for="c in [''].concat(categories)"
                  :key="c || 'all'"
                  ref="catItemEls"
                  type="button"
                  class="rl-pop-item tor-ring-inset"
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
            </TorPopover>
            <button
              type="button"
              class="rl-qbtn tor-hit"
              :class="{ on: override }"
              :aria-pressed="override"
              title="Only defects matching through a human pattern override"
              data-testid="registry-override"
              @click="emit('toggle-override')"
            >
              Override
            </button>
          </div>
        </template>
        <template #status>
          <!-- 3. the STATUS CHIP row (U1): the ratified rp-statusrow
           grammar — label + filled count badge, the accent band ON,
           Total IS the empty set. The badges are WHOLE-SET numbers
           (owner round 2026-11-10, item 4): they never narrow with
           another chip, the search, Category or Override, and a chip
           disables only at whole-set zero — an honest empty, never a
           filter artifact. DROPS under Group by Status (R7 +
           advisor Q3: one control per dimension) -->
          <div
            v-if="!statusLevel"
            ref="chipRowEl"
            class="chiprow tor-ring-inset"
            role="group"
            aria-label="Filter by status"
            data-testid="registry-chips"
            :data-scroll="chipRowFade"
            :tabindex="pending ? 0 : undefined"
          >
            <button
              type="button"
              class="chipbtn tor-hit"
              :class="{ on: !chips.size }"
              :aria-pressed="!chips.size"
              :aria-label="pending ? 'Total, loading' : unread ? 'Total' : `Total ${totalCount}`"
              :disabled="pending"
              data-testid="status-total"
              title="Every defect, suggestion and mute in one list"
              @click="emit('chip-clear')"
            >
              <!-- m5 (the sweep): under a narrow filter cluster the word
                   drops (badge only, the report's own N2 collapse law for
                   triggers that stop fitting) so "Muted 0" never wraps
                   alone onto a second line; aria-label keeps the name.
                   The name CARRIES THE VISIBLE TEXT ("Total 10": the word
                   and the badge, as the sibling chips read "Open 2") so it
                   holds with the word dropped and passes the label-in-name
                   law (axe label-content-name-mismatch: the finding left
                   the a11y known list, unify-defects-runs-anatomy); the
                   sentence stays in the tooltip -->
              <span class="chip-word">Total</span> <span
                v-if="pending"
                class="chip-wait tor-shimmer"
                aria-hidden="true"
              /><b
                v-else-if="!unread"
                class="chipbadge tor-nums total"
              >{{ totalCount }}</b>
            </button>
            <button
              v-for="c in REGISTRY_CHIPS"
              :key="c"
              type="button"
              class="chipbtn tor-hit"
              :class="[c, { on: chips.has(c) }]"
              :aria-pressed="chips.has(c)"
              :aria-label="pending ? `${CHIP_LABELS[c]}, loading` : undefined"
              :disabled="pending || (!chipCounts[c] && !chips.has(c))"
              :data-testid="`status-${c}`"
              @click="emit('chip', c)"
            >
              {{ CHIP_LABELS[c] }} <span
                v-if="pending"
                class="chip-wait tor-shimmer"
                aria-hidden="true"
              /><b
                v-else-if="!unread"
                class="chipbadge tor-nums"
              >{{ chipCounts[c] }}</b>
            </button>
          </div>
          <!-- the review round's MUST 3: under Status grouping the chips
           drop, but an active chip set (picked before grouping, or a
           ?status= deep link) still filters the rows. The filter never
           goes invisible: one quiet line names it, Clear is the way
           out (the shell owns the chip set) -->
          <div
            v-if="statusLevel && chips.size"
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
        </template>
      </TorFilterBar>
    </div>

    <!-- the bulk bar (§1.3), kind-aware: defect verbs / queue verbs / a
         mixed selection by kind (openspec simplify-defects-list, R2) -->
    <div
      v-if="(selectedIds.size || selecting) && !unlisted"
      class="bulkbar"
      data-testid="bulk-bar"
    >
      <!-- Q8 (openspec unify-defects-runs-look, F1): THE SELECT-ALL, in the
           bar below 1024 and on a coarse pointer (the quick row's box left
           for here), at its start, from zero selected: "All shown",
           checked when every shown row is selected, firing toggle-all as
           the quick row's box does -->
      <label
        v-if="selectAllInBar && laneBody === 'list' && rows.length"
        class="rl-bulk bulk-all-label tor-hit tor-hit-box"
      >
        <input
          type="checkbox"
          class="checkbox"
          :checked="allShownSelected"
          :disabled="!anySelectable"
          aria-label="Select all shown defects"
          data-testid="bulk-all"
          @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
        >
        <span>All shown</span>
      </label>
      <span
        class="tor-nums"
        data-testid="bulk-count"
      >{{ selectedIds.size }} selected</span>
      <!-- Q5: in selection mode the bar renders its verbs from ZERO
           selected too (disabled until a row is picked): the defect
           family stands in until the selection names its kind -->
      <template v-if="!mixedSelection && (selectedDefects.length || (selecting && !selectedRows.length))">
        <button
          class="btn tor-hit"
          type="button"
          aria-keyshortcuts="a"
          :disabled="acting === 'bulk' || !selectedDefects.length"
          data-testid="bulk-known"
          @click="onBulk('known')"
        >
          Acknowledge
        </button>
        <button
          class="btn tor-hit"
          type="button"
          aria-keyshortcuts="f"
          :disabled="acting === 'bulk' || !selectedDefects.length"
          data-testid="bulk-fixed"
          @click="onBulk('fixed')"
        >
          Mark fixed
        </button>
        <button
          class="btn tor-hit"
          type="button"
          aria-keyshortcuts="v"
          :disabled="acting === 'bulk' || !selectedDefects.length"
          data-testid="bulk-verified"
          @click="onBulk('verified')"
        >
          Verify
        </button>
        <button
          class="btn tor-hit"
          type="button"
          aria-keyshortcuts="i"
          :disabled="acting === 'bulk' || !selectedDefects.length"
          data-testid="bulk-invalid"
          @click="onBulk('invalid')"
        >
          Invalidate
        </button>
        <button
          class="btn tor-hit"
          type="button"
          data-testid="bulk-category"
          :disabled="acting === 'bulk' || !selectedDefects.length"
          @click="catOpen = !catOpen"
        >
          Category…
        </button>
        <button
          v-if="mergePair.length >= 2"
          class="btn tor-hit"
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
          class="btn tor-hit"
          type="button"
          :disabled="acting === 'bulk' || bulkMuteLoading || !selectedDefects.length"
          data-testid="bulk-mute"
          @click="emit('bulk-mute-open')"
        >
          Mute cases…
        </button>
      </template>
      <template v-else-if="!mixedSelection && selectedSuggestions.length">
        <button
          v-if="queueMergeOnly"
          class="btn tor-hit"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-merge"
          title="Every selected suggestion is a merge candidate: attach + case link into its candidate defect"
          @click="onQueueMerge"
        >
          Merge
        </button>
        <button
          class="btn tor-hit"
          type="button"
          :disabled="acting === 'bulk' || !selectedSuggestions.length"
          data-testid="queue-bulk-confirm"
          @click="onQueueBulk('confirm')"
        >
          Confirm
        </button>
        <button
          class="btn tor-hit"
          type="button"
          :disabled="acting === 'bulk' || !selectedSuggestions.length"
          data-testid="queue-bulk-dismiss"
          @click="onQueueBulk('dismiss')"
        >
          Dismiss
        </button>
      </template>
      <button
        v-if="selecting"
        class="btn ghost tor-hit"
        type="button"
        data-testid="bulk-done"
        @click="emit('select-done')"
      >
        Done
      </button>
      <button
        class="btn ghost tor-hit"
        type="button"
        data-testid="bulk-clear"
        @click="emit('clear')"
      >
        Clear
      </button>
      <!-- THE MIXED SELECTION (R2): after the total, Done and Clear (the
           first line, in DOM order too), one group per kind, each its own
           line. The suggestions' two verbs act on the suggestions alone,
           by the same tiers, strips and Undo, and their names carry the
           number; the defects have seven verbs, so theirs take one step:
           "Keep only defects", which sends nothing -->
      <template v-if="mixedSelection">
        <div
          class="bulk-group"
          role="group"
          :aria-label="suggestionCount"
          data-testid="bulk-group-suggestions"
        >
          <span class="tor-nums">{{ suggestionCount }}</span>
          <button
            class="btn tor-hit"
            type="button"
            :disabled="acting === 'bulk'"
            :aria-label="`Confirm ${suggestionCount}`"
            data-testid="queue-bulk-confirm"
            @click="onQueueBulk('confirm')"
          >
            Confirm
          </button>
          <button
            class="btn tor-hit"
            type="button"
            :disabled="acting === 'bulk'"
            :aria-label="`Dismiss ${suggestionCount}`"
            data-testid="queue-bulk-dismiss"
            @click="onQueueBulk('dismiss')"
          >
            Dismiss
          </button>
        </div>
        <div
          class="bulk-group"
          role="group"
          :aria-label="defectCount"
          data-testid="bulk-group-defects"
        >
          <span class="tor-nums">{{ defectCount }}</span>
          <button
            class="btn tor-hit"
            type="button"
            data-testid="bulk-keep-defects"
            @click="keepDefects"
          >
            Keep only defects
          </button>
        </div>
      </template>
    </div>

    <!-- Category… (T0): immediate bulk reassignment, a row of four -->
    <div
      v-if="catOpen && selectedIds.size && !mixedSelection && selectedDefects.length && !unlisted"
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
          <label class="tor-hit"><input
            v-model="queueBulkExpiry"
            type="radio"
            value="never"
            name="queue-bulk-expiry"
            data-testid="queue-bulk-until-never"
          > Never (until reopened)</label>
          <label class="tor-hit"><input
            v-model="queueBulkExpiry"
            type="radio"
            value="7d"
            name="queue-bulk-expiry"
          > After 7 days</label>
          <label class="tor-hit"><input
            v-model="queueBulkExpiry"
            type="radio"
            value="30d"
            name="queue-bulk-expiry"
          > After 30 days</label>
          <label class="tor-hit"><input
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
            class="tor-hit"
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

    <!-- the bulk Mute cases… strip: the union of linked cases. The
         loading line wears the loading grammar (aria-busy): L35's
         prose arm never reads a paragraph that carries it -->
    <p
      v-if="bulkMuteLoading"
      class="lane-empty"
      aria-busy="true"
    >
      Loading linked cases…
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
      @scroll.passive="onLaneScroll"
    >
      <!-- the project-level customs list (openspec add-custom-patterns
           §8: "the project-level list joins the defects registry lane"):
           the patterns' own disclosure, INSIDE the scroller as the first
           block of content (THE P0 PLACEMENT RULING, recorded in
           CustomPatternsSection's header: a fixed strip beside the
           toolbar clips taller bodies under the pane's overflow:hidden —
           the editor's confirm strips were unreachable; here the whole
           section scrolls with the rows) -->
      <!-- not under a failed load: the page's one error state says it, and
           the section reads afresh when the load is retried -->
      <CustomPatternsSection
        v-if="!loadError"
        ref="patternsSection"
        :project="project"
        :take-first-read="takePatternsRead"
        @dismissed="focusMenu"
      />

      <!-- THE NEW-ITEMS PILL (§8.5 row 2): sticky at the scroller's top —
           arrivals from a background refresh wait here until the user
           asks; never a row shifted under anyone -->
      <TorNewItemsPill
        :count="unlisted ? 0 : (pendingCount ?? 0)"
        noun="defects"
        testid="registry-new-items"
        @reveal="emit('reveal-pending')"
      />
      <!-- R7's rail inside the scroller RETIRED (unify-defects-runs-anatomy,
           D9): the Group by control rides the filter bar's quick slot
           above, at every tier, and never scrolls away with the rows -->
      <!-- THE LANE'S EMPTY STATE (D12: one TorEmptyState per pane, the
           prose paragraph retired, L35): the title names the
           composition, the hint is the one guidance sentence (the R1
           explainer lives in the ? sheet). The right pane's overview
           carries NO state of its own: this is the one empty state of
           the page (the UI review's P1-3) -->
      <!-- the rows' place (openspec fix-loading-states, R2 and R3): the
           rows' shape until the first answer, the error state of a failed
           load -->
      <TorSkeleton
        v-if="pending"
        class="lane-wait"
        shape="rows"
      />
      <TorErrorState
        v-else-if="loadError"
        :message="loadError.message"
        :guidance="loadError.guidance"
        :correlation-id="loadError.correlationId"
        @retry="emit('retry')"
      />
      <TorEmptyState
        v-else-if="refused || !rows.length"
        data-testid="defect-lane-empty"
        :title="emptyState.title"
        :hint="emptyState.hint"
      >
        <template
          v-if="filtered && !refused"
          #default
        >
          <button
            type="button"
            class="tor-verb"
            data-testid="registry-clear-filters"
            @click="clearFilters"
          >
            Clear the filters
          </button>
        </template>
      </TorEmptyState>
      <ul
        v-else-if="laneBody === 'list'"
        class="reg-list"
        role="tree"
        aria-label="Defects"
        data-testid="registry-list"
        @keydown="onListKeydown"
        @focusin="onListFocusIn"
      >
        <!-- THE TREE, flat in visual order (renderItems): a group row, its
             subgroups and its direct rows while it is open, the root
             rows last. D15: the group row IS a TorListRow (L30; the hand
             li.group and its "(n)" pill retire). The review round's MUST 4
             stands: the TREEITEM, the primitive's root, carries
             aria-level (its depth + 1) + aria-expanded (+ aria-controls
             naming the child groups and rows it shows); the toggle in the
             title slot is only its activation target, so the tree reads
             flat-with-levels: a row's level is its group's + 1, root
             rows at 1. Every group and row wears the boundary (design 2) -->
        <template
          v-for="it in renderItems"
          :key="it.kind === 'group' ? `g:${it.g.key}` : `r:${it.row.id}`"
        >
          <TorListRow
            v-if="it.kind === 'group'"
            :id="groupDomId(it.g.key)"
            class="group-row"
            separated
            role="treeitem"
            :aria-level="it.g.depth + 1"
            :aria-expanded="expanded.has(it.g.key)"
            :aria-controls="groupControls(it.g)"
            :style="{ '--tor-reg-depth': it.g.depth }"
            :data-group="it.g.key"
            :data-testid="`registry-group-head-${it.g.key}`"
          >
            <template #title>
              <button
                type="button"
                class="ghead-toggle tor-ring-inset tor-hit"
                :tabindex="tabStop === headWalkKey(it.g) ? 0 : -1"
                :data-walk="headWalkKey(it.g)"
                :data-testid="`registry-group-row-${it.g.key}`"
                :title="expanded.has(it.g.key) ? 'Collapse this group' : 'Expand this group'"
                @click="toggleGroup(it.g.key)"
              >
                <TorIcon
                  class="ghead-chev"
                  :name="expanded.has(it.g.key) ? 'chevron-down' : 'chevron-right'"
                  :size="12"
                />
                <span class="ghead-label">{{ it.g.label }}</span>
              </button>{{ ' ' }}
            </template>
            <template #meta>
              <span
                class="ghead-count tor-nums"
                data-testid="registry-group-count"
              >{{ groupCount(it.g) }}</span>
            </template>
          </TorListRow>
          <RegistryRow
            v-else
            :id="it.depth > 0 ? domIdOf(it.row.id) : undefined"
            mode="list"
            :row="it.row"
            :depth="it.depth"
            :selected="selectedIds.has(it.row.id) && rowSelectable(it.row)"
            :current="it.row.id === selectedRowId"
            :cursor="it.row.id === cursorId"
            :off-stop="tabStop !== rowWalkKey(it.row)"
            :keys-select="keysSelect"
            :acting="acting"
            :timelines="timelines"
            :any-selected="selectedIds.size > 0 || selecting === true"
            :selecting="selecting === true"
            :show-state-icon="!statusLevel"
            @toggle="(row, on) => emit('toggle-row', row, on)"
            @open="(row) => emit('open', row)"
            @set-cursor="(id) => emit('set-cursor', id)"
            @primary="(row) => emit('primary', row)"
          />
        </template>
      </ul>
      <table
        v-else
        class="reg"
        data-testid="registry-table"
      >
        <thead>
          <tr>
            <th scope="col">
              <label class="tor-hit tor-hit-box">
                <input
                  type="checkbox"
                  class="checkbox"
                  :checked="allShownSelected"
                  :disabled="!anySelectable"
                  aria-label="Select all shown defects"
                  data-testid="bulk-all"
                  @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
                >
              </label>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('title')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'title')"
              >
                Title <TorIcon
                  :name="sortKey === 'title' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('category')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'category')"
              >
                Category <TorIcon
                  :name="sortKey === 'category' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('age')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'age')"
              >
                Age <TorIcon
                  :name="sortKey === 'age' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              class="num"
              :aria-sort="sortAria('occurrences')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'occurrences')"
              >
                Count <TorIcon
                  :name="sortKey === 'occurrences' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              class="num"
              :aria-sort="sortAria('cases')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'cases')"
              >
                Cases <TorIcon
                  :name="sortKey === 'cases' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('lastFound')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'lastFound')"
              >
                Last found <TorIcon
                  :name="sortKey === 'lastFound' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('updated')"
            >
              <button
                class="th-sort tor-hit"
                type="button"
                @click="emit('sort', 'updated')"
              >
                Updated <TorIcon
                  :name="sortKey === 'updated' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="12"
                />
              </button>
            </th>
            <th scope="col">
              Status
            </th>
            <th scope="col">
              <span class="visually-hidden">Action</span>
            </th>
          </tr>
        </thead>
        <tbody
          @keydown="onListKeydown"
          @focusin="onListFocusIn"
        >
          <RegistryRow
            v-for="r in rows"
            :key="r.id"
            mode="table"
            :row="r"
            :selected="selectedIds.has(r.id) && rowSelectable(r)"
            :current="r.id === selectedRowId"
            :cursor="r.id === cursorId"
            :off-stop="tabStop !== rowWalkKey(r)"
            :keys-select="keysSelect"
            :acting="acting"
            :timelines="timelines"
            @toggle="(row, on) => emit('toggle-row', row, on)"
            @open="(row) => emit('open', row)"
            @set-cursor="(id) => emit('set-cursor', id)"
            @primary="(row) => emit('primary', row)"
          />
        </tbody>
      </table>
      <!-- D18 (unify-defects-runs-anatomy): on the Defects page the walk
           replaces the first-page note ("showing the first page…"): one
           note under the list names a walk that ended short, with Retry
           (the reference's gnote grammar). A host that does not walk
           (the report's Defects tab: `pageTotals`, no `walked`) keeps
           the first-page note -->
      <p
        v-if="rows.length && pageNote && !walked && !unlisted"
        class="lane-note tor-nums"
        data-testid="registry-page-note"
      >
        showing the first page ({{ pageNote }}); refine the search to narrow within them
      </p>
      <p
        v-if="walkFailed && !unlisted"
        class="lane-note"
        data-testid="registry-walk-note"
      >
        Could not load every defect.
        <button
          type="button"
          class="tor-verb"
          data-testid="registry-walk-retry"
          @click="emit('retry')"
        >
          Retry
        </button>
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

/* ── R1: the pane head's wrapper (the head itself is TorPaneHeader's;
   the bare mount's crumbbar rides above it) ───────────────────── */
.rl-head {
  flex: none;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  /* THE HEAD FOLD (fix-mobile-parity-2, the owner's report 4): the
   * WHOLE head block (title row + count line; the bare mount's
   * crumbbar with it) folds away once the rows scroll past 32px —
   * rows win the viewport — and unfolds back under 8px, through
   * useScrollFold's guarded position law (the tests list's own; the
   * old 24px copy's selector never matched — see the composable's
   * adoption note). §6.2's collapse law (L11): the height SNAPS,
   * only the content fades — never an animated max-height */
  overflow: hidden;
  max-height: 240px;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.lane-scrolled .rl-head {
  max-height: 0;
  opacity: 0;
  border-bottom-color: transparent;
}
.rl-crumbbar {
  min-height: 28px;
  padding: 0 var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  overflow: hidden;
}
/* the pane head is TorPaneHeader's (the two rows, the md/600 title
 * rule, the count line): the host paints no title of its own (L27) */
/* THE CONTROL GRAMMAR (unify-defects-runs-anatomy, D8: the List's
 * .sortctl): one height (--tor-control-h), the control radius and
 * padding, sentence case, the key in the primary word, the gap a
 * space token; .tor-hit (the host's class) lifts the coarse-pointer hit
 * to 44px. Worn by the sort trigger (the Group by control is the shared
 * TorGroupLevels since unify-defects-runs-look) */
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
  flex: none;
  cursor: pointer;
}
.sortctl:hover,
.sortctl:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.sortctl-dir,
.dir-ico {
  flex: none;
  color: var(--color-text-muted);
}
@media (prefers-reduced-motion: reduce) {
  .rl-head {
    transition: none;
  }
}
/* the head's icon buttons (the rp-iconbtn grammar: 30×30, quiet) */
.rl-iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: var(--tor-control-h);
  height: var(--tor-control-h);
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
/* openspec fix-touch-floors-rest, lot 6: under a finger the head's icon
 * stands 44 WIDE by its box, its 32px height kept (the shared band is as
 * wide as its control; the refresh beside it took the square in lot 3) */
@media (pointer: coarse) {
  .rl-iconbtn {
    min-width: 44px;
  }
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
/* THE ONE BAR: the TorFilterBar's search row is the 32px control
 * height; the cluster only neutralizes the bar-row flex law and takes
 * the full cluster width (the bar sits in the search slot, L28) */
.rl-filterbar {
  width: 100%;
  min-width: 0;
}
.rl-filter {
  flex: 1 1 auto;
  width: 100%;
  max-width: none;
  min-width: 0;
}

/* THE QUICK ROW (openspec unify-defects-runs-look, design 4, Q8): ONE
 * LINE at every tier, pointer and pane width: the touch strip everywhere
 * (nowrap, the hidden scrollbar, the overflow scrolling sideways: by a
 * finger, or on a fine pointer by the wheel, useWheelSideways). THE FADE
 * LAW (fix-report-overview, the owner: "Transition is only needed when I
 * can scroll it (only on mobile or with touch)", RULED again 2026-12-07
 * for the fine-pointer tiers): the edge fade (data-scroll / useScrollFades,
 * the EDGE LAW: 'start' fades the edge that holds more) paints only while
 * the strip CAN scroll, at every tier ('none' paints none). The snap is a
 * touch-tier property (a snap container rounds a wheel's pixel steps). */
.rl-quick {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  overscroll-behavior-x: contain;
  scroll-padding-right: 24px;
  /* the 44px hit pseudo of a .tor-hit child reaches past its control
   * ((44 - --tor-control-h) / 2: 6px over the 32px controls of M3), and
   * the focus ring past it too; an overflow scroller clips both, so the
   * strip owns that reach as padding (cancelled by the negative margin:
   * no layout). EXACTLY the reach, never more: a strip wearing its fade
   * mask is a stacking context, and a box padded past the reach paints
   * over the next row's band */
  padding-block: calc((44px - var(--tor-control-h)) / 2);
  margin-block: calc((var(--tor-control-h) - 44px) / 2);
}
/* the snap is the TOUCH TIER's alone (openspec
 * fix-grouping-control-and-defect-head, F2 / D2): the rule used to read
 * `(pointer: coarse), (max-width: 640px)`, so at 640px or less on a FINE
 * pointer the snap container rounded useWheelSideways' own writes back
 * (100px notches stalled at 115 of 129, 4px trackpad steps never moved) and
 * every wheel was swallowed. At a fine pointer the strip scrolls FREE at
 * every width: a wheel step moves it by its own pixels */
@media (pointer: coarse) {
  .rl-quick {
    scroll-snap-type: x proximity;
    -webkit-overflow-scrolling: touch;
  }
  .rl-quick > * {
    scroll-snap-align: start;
  }
}
.rl-quick::-webkit-scrollbar {
  display: none;
}
/* the Group by control is one strip item, never wrapped inside */
.rl-quick > .tgl {
  flex: none;
  flex-wrap: nowrap;
}
/* the control's tokens read the bar's ONE control height here (M3):
 * Sort, Category and Override stand --tor-control-h, so the Group by
 * control stands with them at a fine pointer; at a coarse one the chip
 * takes the floor and fills the row and the add keeps the line, its
 * .tor-hit band reaching the 44px floor through the row the chip fills
 * (at the primitive's 24px token height the band would clip at 36).
 * The runs' and dashboards' defaults are untouched: this is the
 * lane's own rule (unify-defects-runs-look, the fix round's floors
 * finding) */
.rl-quick :deep(.tgl-chip),
.rl-quick :deep(.tgl-add) {
  height: var(--tor-control-h);
}
/* and the chip carries the coarse 44 band itself (the lane's own
 * .tor-hit grammar — the band rides the strip's own padding): the chip
 * is the finger's target, the inner pick's own band would stop at the
 * chip's box */
@media (pointer: coarse) {
  /* the Group by chip takes the floor too (fix-grouping-control-and-defect-head
   * D1, the owner's look-similar): it stands 44 and fills the row, so the
   * 44px reach the 6px padding gave the 32px controls is the chip's own
   * box: the row's padding and its cancelling margin go (the row measures
   * 44 before and after, never 56) */
  .rl-quick {
    padding-block: 0;
    margin-block: 0;
  }
  .rl-quick :deep(.tgl-chip) {
    position: relative;
  }
  .rl-quick :deep(.tgl-chip)::before {
    content: '';
    position: absolute;
    /* 48px, two past the 44 floor each way: the neighbouring strips'
     * bands claim the shared seam pixel, and the floor is "at least 44" */
    inset: calc(50% - 24px) 0;
  }
  /* the chip's remove button (the x): an ICON-ONLY SQUARE trigger whose
   * own .tor-hit band is as wide as its ~22px box (the UI pre-review's
   * F-P3) — the lane gives it the 44px square, the registry refresh's
   * own rule */
  .rl-quick :deep(.tgl-x) {
    position: relative;
  }
  .rl-quick :deep(.tgl-x)::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px);
  }
  /* the chip's pick and remove stand as 44px boxes at coarse BY THE
   * PRIMITIVE'S OWN RULE now (openspec fix-grouping-control-and-defect-head,
   * F1: the fix round's R2 lived here as `.rl-quick :deep(...)` and only
   * the registry got it; the rule moved verbatim into TorGroupLevels'
   * coarse block). The lane passes `band`: its strip's padding owns the
   * 44px reach round the 32px control-height line, so the add alone
   * keeps the lane's height; the chip takes the floor and fills the band,
   * and the quick row measures 44 as before */
}
.rl-quick[data-scroll='start'] {
  /* the EDGE LAW (listsMobile §2.3): 'start' = more sits RIGHT */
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
.rl-bulk {
  flex: none;
  display: inline-flex;
  align-items: center;
}
/* "All shown": the select-all in the Select mode's bar, its word beside
 * the box (the bar's own text size and colour) */
.bulk-all-label {
  gap: var(--tor-space-1-5);
  cursor: pointer;
}
@media (pointer: coarse), (max-width: 640px) {
  /* the select-all's LABEL is the target: .tor-hit-box extends the 44px
   * band over the height only ("as wide as the control"), and a 13px
   * checkbox is no target on a phone; the label stands 44 wide with the
   * box centred in it (openspec unify-defects-runs-anatomy, M3: the
   * width the named remedy left out; the floors journey probes it) */
  .rl-bulk {
    min-width: 44px;
    justify-content: center;
  }
}
.rl-quick .checkbox {
  flex: none;
  margin: 0;
  accent-color: var(--color-intent-primary-bg);
}
.rl-qbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  /* M3: the control height (.tor-hit lifts the coarse-pointer hit) */
  min-height: var(--tor-control-h);
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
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
.rl-qbtn.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rl-caret {
  flex: none;
  color: var(--color-text-muted);
}
/* S4: the menus ride TorPopover (its own panel chrome — overlay bg,
 * border, radius, the FLOATING shadow, the scroll cap); this is only
 * the ITEM LIST anatomy inside the engine's panel */
.rl-pop-items {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 170px;
  max-height: 46vh;
  overflow-y: auto;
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
/* the chosen KEY is painted; the direction pair says its state by the
 * check glyph */
.rl-pop-item:not(.dir-item)[aria-checked='true'] {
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
.rl-menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 180px;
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

/* the sort trigger is .sortctl above (D8); m6 (the sweep) stands: the
 * label NEVER collapses away — the trigger read icon-only at common
 * split widths (the pane is narrow exactly when the viewport is wide);
 * the "Sort:" prefix + the direction arrow stay visible at every width */
.sortctl-key {
  color: var(--color-text-primary);
}
/* the direction pair under the keys: separated by the hairline, the
 * same rows (the List's .sort-dir) */
.sort-dir {
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin-top: var(--tor-space-1);
  padding-top: var(--tor-space-1);
  border-top: 1px solid var(--color-border-subtle);
}
/* Q2: the manual refresh — an icon button at the control height
 * (the reference's `refresh` verb is 32px), .tor-hit lifts the
 * coarse-pointer reach */
.rl-refresh {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: var(--tor-control-h);
  height: var(--tor-control-h);
  padding: 0;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
}
/* P6: an icon button is 32 across; on a coarse pointer its band is a
 * 44px square (the shared pseudo is as wide as its control) */
@media (pointer: coarse) {
  .rl-refresh.tor-hit::before {
    inset: calc(50% - 22px);
  }
  /* the band reaches 6px past each side; the actions sit 4px apart, so
   * the refresh keeps 2px more before the one menu (the later sibling
   * wins an overlap) */
  .rl-refresh {
    margin-inline-end: 2px;
  }
}
.rl-refresh:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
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
 * ONE LINE at every tier (openspec unify-defects-runs-look, design 4):
 * the touch strip everywhere, its fades only while it can scroll (the
 * owner's fade law, as the quick row's), the wheel sideways on a fine
 * pointer; the snap stays a touch-tier property */
/* while its chips wait they are all disabled, so the row itself takes the
 * focus: a keyboard still reaches the chips off screen (tabindex) */
.chiprow {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-wrap: nowrap;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  overscroll-behavior-x: contain;
  scroll-padding-right: 20px;
  /* M3/M4 (unify-defects-runs-anatomy): the quick row's hit padding —
   * the 44px pseudo of a .tor-hit chip reaches past the chip, and an
   * overflow scroller clips it, so the strip owns that reach as
   * padding (cancelled by the negative margin: no layout). Exactly the
   * reach of a 32px control (the quick row's rule, above) */
  padding-block: calc((44px - var(--tor-control-h)) / 2);
  margin-block: calc((var(--tor-control-h) - 44px) / 2);
}
/* the snap is the touch tier's alone (F2: the quick row's note above) */
@media (pointer: coarse) {
  .chiprow {
    scroll-snap-type: x proximity;
    -webkit-overflow-scrolling: touch;
  }
  .chiprow > * {
    scroll-snap-align: start;
  }
}
.chiprow::-webkit-scrollbar {
  display: none;
}
.chiprow[data-scroll='start'] {
  /* the EDGE LAW (see .rl-quick above): 'start' fades the RIGHT
   * edge — the edge that holds the off-screen chips */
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
  justify-content: center;
  gap: 6px;
  /* M3: the control height (.tor-hit lifts the coarse-pointer hit) */
  min-height: var(--tor-control-h);
  padding: 0 6px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
/* M3: on a coarse pointer a chip is 44 across too (the Total chip's
 * badge-only squeeze form would read narrower); the strip scrolls, so
 * the floor never squeezes a neighbour */
@media (pointer: coarse) {
  .chipbtn {
    min-width: 44px;
  }
}
/* a chip never shrinks below its words: the strip scrolls instead */
.chipbtn {
  flex: none;
}
.chipbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.chipbtn:disabled {
  opacity: 0.4;
  cursor: default;
}
/* the Select verb under a refused filter: dimmed, and no hover fill (a
 * tap leaves :hover on a disabled button too) */
.tor-pane-header-verb.tor-hit:disabled,
.tor-pane-header-verb.tor-hit:disabled:hover {
  background: transparent;
  color: var(--color-text-secondary);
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
/* a chip's number that is being read: a short block in its place */
.chip-wait {
  display: inline-block;
  width: 20px;
  height: 8px;
  border-radius: var(--tor-radius-control);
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

/* ── R7's rail and its buttons RETIRED (unify-defects-runs-anatomy, D9):
 *    the Group by control is TorGroupLevels in the quick slot (above) ── */
/* ── D15: the GROUP ROW on TorListRow (one line at every tier; the
 *    primitive owns the box, the hover and the height). The toggle is
 *    the treeitem's activation target: the chevron and the label, the
 *    row's weight; the count is the primitive's meta (the floor,
 *    secondary) ── */
.group-row {
  font-weight: 500;
}
/* THE ROW'S BOUNDARY (openspec unify-defects-runs-look, design 2): the
 * group row wears `separated` and the SAME block inset the defect rows
 * read (one mechanism on both rows, else a group row meets its first
 * child at about 6px). The reference's rule: an OPEN group's first row
 * wears no top hairline (`.ghead-li.open + .tor-list-row`), the header
 * above it is its boundary; a collapsed header keeps its hairline to
 * the next group */
.tor-list-row.group-row {
  padding-block: var(--tor-space-1);
}
.reg-list .group-row[aria-expanded='true'] + .tor-list-row.tor-list-row-sep {
  border-top: 0;
}
/* THE SUBGROUP'S INDENT (N12): one step per depth below 1, as the
 * reference's `indentNarrow` steps every depth (16px a depth), read through
 * the registry's --tor-reg-depth (a level-1 group sits at the inset); the
 * compact tier's zero indent (D17) holds at every depth */
.tor-list-row.group-row {
  padding-left: calc(var(--tor-space-2) + var(--tor-reg-depth, 0) * 16px);
}
@media (max-width: 640px) {
  .tor-list-row.group-row {
    padding-left: var(--tor-space-2);
  }
}
.ghead-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  /* M3 (the code review's F3): the control height plus the hit pseudo; on
   * a coarse pointer the toggle's own box is the 44px row rhythm (a full-width
   * disclosure row is a ROW target: no pseudo reaches into the neighbour) */
  min-height: var(--tor-control-h);
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  text-align: left;
  cursor: pointer;
}
@media (pointer: coarse) {
  .ghead-toggle {
    min-height: 44px;
  }
}
.ghead-chev {
  flex: none;
  color: var(--color-text-muted);
}
.ghead-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ghead-count {
  white-space: nowrap;
}

/* the rows area: the pane's own scroll (the page never scrolls) */
.lane-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-3);
}
/* the placeholder's first row stands where the first defect will: the
   scroller's inset is the rows' own (fix-loading-states R2) */
.lane-wait :deep(.skel-rows) {
  padding-top: 0;
}
/* the loading line (the bulk Mute… strip's "Loading linked cases"):
 * a muted inline note wearing aria-busy; the pane's EMPTY state is
 * TorEmptyState's (D12, L35) */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* R1: the explainer's empty-state home (once the registry fills it
 * lives in the ? sheet alone) */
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
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
  /* the head keeps its 35px (openspec refine-shell-and-tables, R6): the
     checkbox cell's line, set by its baseline-aligned label, loses half a
     pixel with the smaller type */
  height: 35px;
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
  cursor: pointer;
  padding: 0;
}
.th-sort:hover {
  color: var(--color-text-primary);
}
/* THE TABLE UNDER A FINGER (openspec fix-touch-floors-rest, lot 6): the
 * heads that sort wear the band and the head's ROW stands 46 (35), its cells
 * plain cells with no block padding and their line centred, so a 19.5px
 * control's 44px band ends inside it; the select-all's label stands 44 wide with the 13px box centred
 * in it, in a cell without padding, and the head's 46 holds its band. The
 * row's own cells are RegistryRow's */
@media (pointer: coarse) {
  /* the room is the ROW's: a cell's own height stands its line at the top */
  .reg thead tr {
    height: 46px;
  }
  .reg th {
    padding-block: 0;
    vertical-align: middle;
  }
  .reg th:has(> label.tor-hit-box) {
    padding: 0;
  }
  .reg th > label.tor-hit-box {
    justify-content: center;
    min-width: 44px;
  }
}
/* A NUMBER HEAD STANDS ON ITS CELLS' SIDE (openspec fix-tables-rest, R2):
   Count and Cases take the cells' class, and the head's control (one
   inline box) goes whole, its word and mark ending at the values' edge. The
   row's `.reg .num` is the Row's scoped rule and cannot reach the Lane's th */
.reg th.num {
  text-align: right;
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
  /* M3: the control height (32; .tor-hit lifts the coarse-pointer hit) */
  height: var(--tor-control-h);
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
/* M3: a wrapped bar's rows sit far enough apart that two 44px bands
 * over 32px buttons (6px each way) never overlap */
@media (pointer: coarse) {
  .bulkbar {
    row-gap: var(--tor-space-3);
  }
}
/* THE MIXED SELECTION's groups (openspec simplify-defects-list, R2): one
 * kind a line, never wrapping inside it: the count, then its verbs */
.bulk-group {
  display: flex;
  flex-basis: 100%;
  align-items: center;
  gap: var(--tor-space-2);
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

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal):
 * the defects lane's own diet — tighter head rows, taller touch
 * targets on the strips, the filter cluster's padding halves ══ */
@media (max-width: 640px) {
  .rl-controls {
    padding: var(--tor-space-1) var(--tor-space-2);
    gap: var(--tor-space-1);
  }
  .lane-scroll {
    padding: var(--tor-space-1) 2px var(--tor-space-3);
  }
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the crumb row gives the crumbs' bands their room; more under them,
   * where the zen pill's band reaches into the head */
  .rl-crumbbar {
    padding-block: var(--tor-space-3) var(--tor-space-4);
  }
}
</style>
