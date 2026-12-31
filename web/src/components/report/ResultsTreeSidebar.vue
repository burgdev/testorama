<script setup lang="ts">
/**
 * ResultsTreeSidebar (milestone 2 → add-report-redesign): the report's
 * tree column, styled like web-awesome's sidebar — a proper group-by
 * DROPDOWN button (menu of groupers, exactly the control Awesome puts
 * above its tree) over the redesigned TreeNodeRow list. In the two-panel
 * report this sidebar rides under the sticky filter cluster; the
 * hierarchy dropdown IS the "hierarchy selection" (ours, not an Allure
 * concept) and reads the settings-derived tab list (add-grouping-settings:
 * the project's grouping_options, default Suites only).
 *
 * Driven by the LANDED server-side results-tree API (internal/query/
 * tree.go — one lazy level per ?node=, per-node counts + verdict mix;
 * grouping stays server-side, decision D7): suite / behaviors / package
 * / file (the API's fixed groupers) plus any label key
 * (label.env, label.severity…).
 *
 * add-report-redesign additions:
 *   filter            server-side RSQL over the results grammar (status/
 *                     retry/flaky quick filters compose here)
 *   flow              plain-block mode: no own height/scroll — the
 *                     report's left column is the scroll surface
 *   initialExpansion  'level-1' (every root open) | 'first-failure'
 *                     (level 1 open + auto-open down to the first
 *                     failed/broken leaf) — the proposal's expansion law
 *
 * report-v3 item 7 (LIVE ORDERING): the `order` prop carries the
 * report's active sort key; leaves re-sort LIVE when it changes — the
 * one-shot fetch-time sort (the v2 bug: a sort change needed a parent
 * close/open to show) is gone. Sorting stays client-side per level
 * (name/duration/start are all on the leaf data), groups keep their
 * server slots, and 'start:asc' keeps orderLeavesByStart verbatim
 * (byte-identical orderedLatest semantics — the demo #20 pin). The
 * exposed refresh() re-reads the tree (SSE true-up while a run streams
 * live) preserving open branches AND the selection highlight.
 *
 * fix-live-tree-merge: refresh is a MERGE, never a rebuild — fetched
 * levels merge into the loaded tree (treeMerge: existing nodes patch
 * IN PLACE behind stable row keys, new children append, removals
 * prune), and the open/collapsed set lives in the treeState STORE
 * scoped per run+grouper, so no fetch lifecycle can reset what the
 * user has open. Collapsed groups stay collapsed across upload waves;
 * counts tick in place; row components never remount.
 *
 * THE TREE IS ONE FLAT LIST OF ITS OPEN ROWS, WINDOWED (openspec
 * improve-web-performance, rulings R1 and R2): this component walks the
 * open levels once, yields rows with their depth, leaf number, position
 * and set size, and the house helper (lib/virtualList) picks which of
 * them are mounted; spacers stand for the rest. The row the roving tab
 * stop names and the row that holds the focus stay mounted, so the
 * keyboard walks the list, never the document. What is lost: the
 * browser's own find reaches the mounted rows only, as on the test cases
 * list (a ruled difference from the vendored report; the filter field
 * finds the others).
 *
 * Parity law (allure-parity SKILL): Awesome's tree builder SKIPS
 * absent/unknown parent levels — never a synthesized "Unknown" node.
 * Since add-grouping-settings the SERVER enforces the same law
 * (internal/query/tree.go skips empty levels per result, mirroring
 * upstream byLabels' `.filter((layer) => layer.length > 0)`); this
 * component no longer bridges anything — the wrapper collapse that
 * used to hide the single-unknown-root case is gone with it.
 *
 * The hierarchy TABS come from the tree API's settings-derived list
 * (GET /results/groupings — the project's grouping_options setting,
 * default Suites only; add-grouping-settings): no hard-coded tab array
 * lives here. The groupingOptions prop remains the parent-side seam
 * (a controlled list wins over the fetched one).
 *
 * Expansion is lazy (one level per request); levels cap at 200 children
 * (1000 max): truncated levels surface a "showing N of M" indicator
 * with load-more (TreeLevelCap — never silent truncation). Custom-label
 * typing debounces (~300ms). User-opened expansion SURVIVES filter
 * changes (the open paths' levels merge under the new filter) AND live
 * refresh waves (the treeState store owns the open set — see
 * fix-live-tree-merge above); the initial-expansion law applies on the
 * first load of a run/grouping only.
 */
import { computed, nextTick, onBeforeUnmount, reactive, ref, useSlots, watch, type ComponentPublicInstance, type Directive } from 'vue'
import { api } from '@/api/client'
import { swrApi } from '@/lib/reportCache'
import type { TreeLevelCap, TreeResult, TreeNode } from '@/api/types'
import { orderLeavesByStart } from '@/lib/treeOrder'
import { mergeLevel, treeRowKey } from '@/lib/treeMerge'
import { treeScopeKey, useTreeStateStore } from '@/stores/treeState'
import { usePrefsStore } from '@/stores/prefs'
import { useViewport } from '@/lib/viewport'
import { useVirtualList } from '@/lib/virtualList'
import { rowHeight, stepKey } from './treeRows'
import TreeNodeRow from './TreeNodeRow.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

/** THE LEVEL RAIL + SHOW-WHEN-READY (fix-report-defects-ux task 1, the
 *  owner's ask 1): the tree API NAMES its levels (TreeResult.levels:
 *  parentSuite, suite, subSuite…) — the rail beside the hierarchy
 *  dropdown renders one button per level plus the grouping's own ALL
 *  button. Clicking a level expands the whole tree TO it (lazily,
 *  parallel per depth, bounded) and collapses deeper groups; every
 *  contained (shallower-or-equal) level button marks active — the
 *  owner's exact scenario: click Suites (the grouping, expand-all) and
 *  Parent + Suite light up. The first load keeps the skeleton until
 *  the root AND the initial expansion finish — no progressive
 *  reflow — and the initial level-1 opens run in PARALLEL. */

const slots = useSlots()

const props = defineProps<{
  project: string
  testrunId: string
  /** the project-level default group_by (report settings API); the
   *  sidebar's initial grouping falls back to 'suite' when unset */
  defaultGroupBy?: string
  /** CONTROLLED grouping (critic P1-2): when the parent passes this, it
   *  is the single source of truth — the sidebar follows it, never
   *  re-derives from report settings. The sidebar's own dropdown still
   *  works: it emits update:group-by and the parent echoes it back. */
  groupBy?: string
  /** hide the dropdown + label-input chrome when the PARENT renders its
   *  own grouping tabs. Positive-hide: an ABSENT boolean prop casts to
   *  false in Vue, so a 'show' spelling would default to hidden. */
  hideGroupBy?: boolean
  /** the hierarchy dropdown's option list — the grouping_options SEAM
   *  (openspec add-report-redesign task 3.3): when a parent passes its
   *  own list it wins; otherwise the sidebar fetches the tree API's
   *  settings-derived groupings itself (add-grouping-settings). The
   *  optional icon rides CUSTOM hierarchies (report-v3). */
  groupingOptions?: { value: string; label: string; icon?: string }[]
  /** offer the FLAT entry (add-report-refinements item 9): the report's
   *  flat-list mode, pinned first and always visible — the host that
   *  renders a flat list on the same surface passes true. */
  offerFlat?: boolean
  /** server-side RSQL filter over the results grammar (status/retry/
   *  flaky from the report's quick filters) — refetches on change. */
  filter?: string
  /** maintainer view (?show=hidden on the report route): a hidden run's
   *  tree is behind the visibility boundary — the flag must ride every
   * level fetch or the tree 404s while the rest of the report loads
   * (caught by the journey suite's zero-failed-fetches guard). */
  showHidden?: boolean
  /** THE DEFECT MARKS (fix-report-defects-ux task 3): caseId → the
   *  defect state word — leaves whose case carries a mark render the
   *  registry's defect glyph beside the flaky marker (the owner:
   *  "quickly visible as icon in the test view (like flaky)"). */
  defectStates?: Map<string, string>
  /** plain-block mode: the sidebar renders in document flow (no own
   *  height, no inner scroll) — the report's left column scrolls. */
  flow?: boolean
  /** THE SELECTION SEAM (fix-a11y-floors-and-popovers, design 3, RPT-1):
   *  the VIEW's selected result id. Bound, the tree's selection follows
   *  it: an id naming a leaf in a LOADED level selects that row (through
   *  the one writer, without its emits — the view already holds the id);
   *  an empty string, an unresolved id or one no loaded leaf carries
   *  clears the tree's selection. '' = the view holds no selection;
   *  ABSENT (undefined) = unbound, the compare view's click-only
   *  selection. */
  selectedResultId?: string
  /* THE COMPACT HEAD FOLD (fix-mobile-report-regressions task 3 — E1's
   * ⋯-drill fold REVERTED per the owner: "The order and groupby menu
   * should move down next to the filter"): at the compact tier (≤640) the
   * grouping row — the group-by dropdown, the level rail, the head-tools
   * — leaves the tree's head, and the report host renders Group and Sort
   * as compact labeled dropdowns next to its filter, driving this
   * sidebar's exposed seam (groupingOptions / groupingLabel /
   * groupingActive / pickGroup — the sidebar stays the one owner of the
   * grouping state). PROP-GATED: only a host that renders those
   * dropdowns asks for the fold; embeds (compare) keep their head at
   * every tier. Above 640 nothing changes — the desktop toolbar is
   * untouched. */
  foldHeadCompact?: boolean
  /** initial-expansion law (add-report-redesign task 4.1):
   *  'level-1' = every root group opens; 'first-failure' = level 1
   *  open + auto-opens down to the first failed/broken result. */
  initialExpansion?: 'none' | 'level-1' | 'first-failure'
  /** ITEM 7 (report-v3): the active SORT KEY (the report's order-by,
   *  e.g. 'start:asc' | 'name:desc'). Loaded levels re-sort in place
   *  when it changes — no refetch, no parent close/open. */
  order?: string
}>()

const emit = defineEmits<{
  select: [node: TreeNode | null]
  'group-by': [groupBy: string]
  'update:group-by': [groupBy: string]
  /** the enclosing GROUP of a clicked result leaf — the tree API gives
   *  leaves their parent's path verbatim (no derivable parent), so ONLY
   *  the sidebar (which expanded the level) knows the real context */
  'select-parent': [node: TreeNode]
}>()

/** the hierarchy tabs: the tree API's settings-derived list
 *  (add-grouping-settings) — the project's grouping_options setting in
 *  order, absent → Suites only, empty → the hide-all. The boot
 *  placeholder mirrors the server's default (the endpoint always
 *  answers); the fetch replaces it. The groupingOptions PROP
 *  (parent-driven) wins over the fetched list.
 *
 *  FLAT is pinned FIRST and always offered (add-report-refinements
 *  item 9: "Flat must be selectable … only Flat + Suites visible by
 *  default") — it is the report's flat list MODE, not a grouping tab,
 *  so it never comes from the setting and cannot be hidden. Gated by
 *  the offerFlat prop: the two-panel report offers it (its flat list
 *  renders under the dropdown); embeds like the compare view keep
 *  their grouped nav only. */
const FLAT_OPTION: { value: string; label: string; icon?: string } = { value: 'flat', label: 'Flat' }
const fetchedGroupings = ref<{ value: string; label: string; icon?: string }[]>([
  { value: 'suite', label: 'Suites' },
])

const options = computed(() =>
  props.offerFlat ? [FLAT_OPTION, ...(props.groupingOptions ?? fetchedGroupings.value)] : (props.groupingOptions ?? fetchedGroupings.value),
)

/** the first GROUPING (non-flat) — the fallback opening tab; flat is
 *  never the fallback (it is a mode the user opts into) */
const firstGrouping = () => options.value.find((g) => g.value !== 'flat')?.value ?? 'flat'

/** SESSION TAB PERSISTENCE (add-grouping-settings task 3.1): the user's
 *  last explicit grouping pick survives reloads for the session, per
 *  project — the setting owns WHICH tabs exist, the session owns WHICH
 *  of them is open. Session (explicit pick) beats the project default. */
const sessionKey = () => `tor.tree.groupBy:${props.project}`

function sessionGroupBy(): string | undefined {
  try {
    return sessionStorage.getItem(sessionKey()) ?? undefined
  } catch {
    return undefined // storage unavailable (private mode) — no persistence
  }
}

function rememberGroupBy(value: string) {
  try {
    sessionStorage.setItem(sessionKey(), value)
  } catch {
    /* no storage — the pick still applies for this view */
  }
}

/** a session pick was restored (it outranks the project default) */
let sessionApplied = false

/** controlled = the parent drives grouping (its tabs are the control) */
const controlled = computed(() => props.groupBy !== undefined)

const groupBy = ref<string>(
  (props.groupBy !== undefined
    ? validGroupBy(props.groupBy)
    : validGroupBy(props.defaultGroupBy)) || firstGrouping(),
)

/** validate a group_by value against the ACTIVE option set (the API
 *  constrains its fixed groupers; a wired grouping_options list is the
 *  vocabulary by contract) */
function validGroupBy(v: string | undefined): string {
  return options.value.some((g) => g.value === v) ? (v as string) : ''
}
const customLabel = ref('')
const menuOpen = ref(false)

/** the compact tier's truth for the head fold — the tier law's one
 *  source (viewport.ts), guarded so featureless environments (jsdom,
 *  exotic embedders) keep the wide posture */
const { compact: compactTier } = useViewport()
/** the head folds ONLY when the host asked (it renders Group/Sort next to
 *  its filter) AND the tier is compact */
const headFolded = computed(() => !!props.foldHeadCompact && compactTier.value)
const root = ref<TreeNode[]>([])
const childrenOf = reactive(new Map<string, TreeNode[]>())
/** child path → the group node whose level contains it (groups only —
 *  leaves live in leafParentOf, keyed by result id; see setLevel) */
const parentOf = reactive(new Map<string, TreeNode>())
/** leaf result id → the GROUP node whose level rendered the leaf (the
 *  only honest source of a leaf's immediate parent — leaf paths are
 *  shared with the parent group, fix-round item 4) */
const leafParentOf = reactive(new Map<string, TreeNode>())
/** cap state per expanded level path ('' = the root level): what the API
 *  returned vs what exists — truncated levels render the indicator. */
const capOf = reactive(new Map<string, TreeLevelCap>())
/** EXPANSION LIFTED (fix-live-tree-merge): the open/collapsed set lives
 *  in the treeState STORE, scoped `${project}/${testrun}/${group-by}` —
 *  a data refresh merges node data (treeMerge) and can no longer reset
 *  what the user has open; a run/grouper switch switches scope (a fresh
 *  tree), and switching BACK restores that scope's open state. Keyed by
 *  node path (the groups' stable expansion tokens — the same identity
 *  the row keys use); a node NOT in the set is collapsed, which is also
 *  the NEW-node default (children inherit their parent's collapsed
 *  state until opened). */
const treeState = useTreeStateStore()
const scopeKey = computed(() => treeScopeKey(props.project, props.testrunId, effectiveGroupBy.value))
const expanded = computed(() => treeState.setFor(scopeKey.value))
const selectedPath = ref('')
/** the selected RESULT's id (leaf-precise selection — leaves share the
 *  level's path, see TreeNodeRow's selectedResultId). The tree's own
 *  state: written by `applySelection` alone (a click through `select`,
 *  the view's id through `projectSelection`) */
const selResultId = ref<string | undefined>(undefined)
/** LEAF-ONLY SELECTION (ux-overhaul P1-5): the selected leaf's ANCESTOR
 *  group paths — those rows get the muted .has-selected treatment,
 *  never the selection band (a test click used to outline its parent
 *  too, audit S6/S11). */
const selectedAncestors = ref(new Set<string>())

// --- ROVING TABINDEX (ux-overhaul F4, audit #10): the tree owns ONE
//     tab stop. The key of the last-focused row wins (focus follows the
//     arrows and clicks through focusin); before any focus it sits on
//     the selected row, else the first root. Grouping changes and
//     collapses reset it (the tracked row may unmount). The ul carries
//     role=tree — treeitems finally have their required parent.
const activeTreeKey = ref('')

/** the row that holds the focus: mounted wherever the reader scrolls
 *  (a fold resets the tab stop above, never this) */
const focusedKey = ref('')

function onTreeFocusin(e: FocusEvent) {
  const row = (e.target as HTMLElement | null)?.closest?.('.trow') as HTMLElement | null
  if (!row?.dataset.treeKey) return
  activeTreeKey.value = row.dataset.treeKey
  focusedKey.value = row.dataset.treeKey
}

function onTreeFocusout(e: FocusEvent) {
  const to = e.relatedTarget as Node | null
  if (!to || !rowsEl.value?.contains(to)) focusedKey.value = ''
}

const selectedTreeKey = computed(() =>
  selResultId.value ? `r:${selResultId.value}` : selectedPath.value || '',
)

const rovingKey = computed(() => {
  if (activeTreeKey.value) return activeTreeKey.value
  if (selectedTreeKey.value) return selectedTreeKey.value
  const first = rootNodes.value[0]
  if (!first) return ''
  return first.type === 'result' && first.result ? `r:${first.result.id}` : first.path
})

const loading = ref(false)
const error = ref('')
/** the standing root's read (fix-reader-visible-defects R2): null until a
 *  root has answered, then whether that read carried a filter. The note of an
 *  empty tree speaks of the read that painted it, never of a filter just
 *  pressed or taken off whose read is still out */
const rootRead = ref<{ filtered: boolean } | null>(null)
let seq = 0

/** SHOW-WHEN-READY (task 1): false until the FIRST load (root + initial
 *  expansion) completes — the skeleton covers the progressive landings
 *  so the rows reveal in ONE paint ("it moves around when already
 *  shown" was the complaint). Never resets: filters and live waves
 *  merge into the on-screen rows (the no-flicker law). */
const treeReady = ref(false)

/** the tree's named levels (TreeResult.levels of the active grouping) */
const treeLevels = ref<string[]>([])

/** the rail's honest cap note (a bounded walk on a huge tree) */
const railNote = ref('')
const railBusy = ref(false)
const RAIL_FETCH_CAP = 40

/** children caps: 200 per level by default, 1000 server max (the API's
 *  MaxTreeChildren — load-more refetches the whole level at a higher
 *  limit; there is no offset paging on tree levels). */
const TREE_PAGE = 200
const TREE_MAX = 1000

/** the API grouper: a custom label key wins over the fixed grouper;
 *  'flat' is the mode, not a grouper (no tree fetch happens in flat
 *  mode — the host renders its flat list under the dropdown) */
const isFlatMode = computed(() => effectiveGroupBy.value === 'flat')
const effectiveGroupBy = computed(() => {
  const label = customLabel.value.trim()
  return label ? `label.${label}` : groupBy.value
})

const currentLabel = computed(() => {
  const label = customLabel.value.trim()
  if (label) return `label.${label}`
  return options.value.find((g) => g.value === groupBy.value)?.label ?? groupBy.value
})

/** DURABLE REMEMBER-LAST (add-report-refinements item 9, fix-round
 *  item 3b): every explicit pick lands on the user-pref plane as ONE
 *  per-project MAP under `grouping_last` — a pick in project A never
 *  overwrites project B's memory — plus the instant session mirror.
 *  R1 fix round: the ONE prefs store owns the plane (the registry's
 *  `grouping_last`) — the old direct /me/prefs PUT silently stopped
 *  persisting under the anonymous write walls (403, caught quietly)
 *  and the GET answered [] for auth=none. Fire and forget still: a
 *  failed write never blocks the pick (the session mirror then
 *  outranks the stale durable on the next boot). */
const groupPrefMap = ref<Record<string, string>>({})

function rememberPickDurable(value: string) {
  const next = { ...groupPrefMap.value, [props.project]: value }
  groupPrefMap.value = next
  usePrefsStore().set('grouping_last', next)
}

function pickFixed(value: string) {
  customLabel.value = ''
  groupBy.value = value
  menuOpen.value = false
  rememberGroupBy(value)
  void rememberPickDurable(value)
  // controlled mode: the parent owns the state — announce, let it echo
  emit('update:group-by', value)
}

function pickCustom() {
  // ONE group-by control (ux-overhaul P1-9): the label editor opens
  // INLINE in the menu — no second full-width input row under it
  labelEditing.value = true
  void nextTick(() => labelInputEl.value?.focus())
}

function onCustomLabelEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  menuOpen.value = false
}

const labelEditing = ref(false)
const labelInputEl = ref<HTMLInputElement | null>( null)

// S7: the group-by menu rides TorPopover — outside-close, Esc and the
// focus return are the engine's (the layer stack); no document click
// listener and no key handler live here anymore
onBeforeUnmount(() => {
  clearTimeout(labelTimer)
})

async function fetchLevel(node: string, limit = TREE_PAGE): Promise<TreeResult> {
  // THE RESULT CACHE (fix-report-overview item 6): a frozen run's
  // tree levels serve stale-instant + revalidate behind the paint
  // (live runs always hit the network — SSE waves refetch levels)
  const env = await swrApi<{ data: TreeResult }>(
    `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/results/tree`,
    {
      params: {
        group_by: effectiveGroupBy.value,
        node: node || undefined,
        limit,
        filter: props.filter || undefined,
        show: props.showHidden ? 'hidden' : undefined,
      },
    },
  )
  // every answer names the grouping's levels (task 1's rail source)
  if (env.data?.levels?.length) treeLevels.value = env.data.levels
  return env.data
}

// ── THE LEVEL RAIL (task 1) ────────────────────────────────────────────

/** depth of a group path (roots are depth 1; paths join with '/') */
/** THE DERIVED OPEN DEPTH (fix-defect-surfaces-2, the owner's
 *  refinement 3e: "the toggle state must RE-DERIVE when the user
 *  manually expands/collapses nodes… manually closing everything
 *  should clear the marks"): the deepest expanded level, re-derived
 *  from the ACTUAL open set on every toggle — never the last rail
 *  click (a stale pick lied about a manually reshaped tree). */
const openDepth = computed(() => {
  let deepest = 0
  for (const path of expanded.value) {
    const d = depthOf(path)
    if (d > deepest) deepest = d
  }
  return deepest
})

function depthOf(path: string): number {
  return path ? path.split('/').length : 1
}

/** every loaded expandable group is open (the ALL button's state) */
const allOpen = computed(() => {
  let groups = 0
  let open = 0
  const collect = (nodes: TreeNode[]) => {
    for (const n of nodes) {
      if (n.type === 'group' && n.expandable) {
        groups++
        if (expanded.value.has(n.path)) open++
      }
    }
  }
  collect(root.value)
  for (const kids of childrenOf.values()) collect(kids)
  return groups > 0 && groups === open
})

/** the loaded expandable groups at a depth (only under OPEN ancestors) */
function collectGroupsAtDepth(depth: number): TreeNode[] {
  const out: TreeNode[] = []
  const visit = (nodes: TreeNode[], d: number) => {
    for (const n of nodes) {
      if (n.type !== 'group' || !n.expandable) continue
      if (d === depth) out.push(n)
      else if (d < depth) {
        const kids = childrenOf.get(n.path)
        if (kids && expanded.value.has(n.path)) visit(kids, d + 1)
      }
    }
  }
  visit(root.value, 1)
  return out
}

/** the rail's level labels: the tree API's own level names, humanized */
const LEVEL_LABELS: Record<string, string> = {
  parentSuite: 'Parent',
  suite: 'Suite',
  subSuite: 'Sub-suite',
  package: 'Package',
  clazz: 'Class',
  story: 'Story',
  feature: 'Feature',
}
function levelLabel(key: string, i: number): string {
  const bare = key.startsWith('label.') ? key.slice('label.'.length) : key
  return LEVEL_LABELS[bare] ?? `Level ${i + 1}`
}

/** the rail's last explicit pick (0 = none): clicking level k marks
 *  EVERY level up to and including k active — the owner's exact
 *  words: "When I click e.g. Suites it opens up to this level and
 *  marks Parent and Suite active" (the contained levels of the open
 *  state). Manual branch toggles leave the pick alone. */
const railPick = ref(0)

/** expand the whole tree TO a level (1-based): every group at depth <
 *  level opens (lazily fetched, parallel per depth), groups at depth
 *  >= level collapse. Bounded by RAIL_FETCH_CAP new fetches — a huge
 *  tree stays responsive and the cap says so honestly. */
async function expandToLevel(level: number) {
  // over no row there is nothing to open, and the collapse below would forget
  // the groups an empty answer keeps (fix-reader-visible-defects R3)
  if (isFlatMode.value || railBusy.value || !root.value.length) return
  railBusy.value = true
  railNote.value = ''
  railPick.value = level
  try {
    for (const p of [...expanded.value].sort((a, b) => depthOf(b) - depthOf(a))) {
      if (depthOf(p) >= level) treeState.collapse(scopeKey.value, p)
    }
    let fetches = 0
    for (let depth = 1; depth < level; depth++) {
      const targets = collectGroupsAtDepth(depth)
      if (!targets.length) break
      await Promise.all(
        targets.map(async (g) => {
          if (expanded.value.has(g.path)) return
          if (!childrenOf.has(g.path)) {
            if (fetches >= RAIL_FETCH_CAP) return
            fetches++
            try {
              const res = await fetchLevel(g.path, TREE_PAGE)
              setLevel(g.path, res, TREE_PAGE, g)
            } catch {
              /* a failed level keeps its cached rows */
            }
          }
          revealUnder(g.path)
          treeState.expand(scopeKey.value, g.path)
        }),
      )
      if (fetches >= RAIL_FETCH_CAP) {
        railNote.value = `opened ${RAIL_FETCH_CAP} levels; open the rest by hand`
        break
      }
    }
  } finally {
    railBusy.value = false
  }
}

/** the ALL button: through the grouping's whole dimension (one past
 *  the deepest named level — the walk runs out of groups on its own) */
function expandEverything() {
  void expandToLevel(treeLevels.value.length + 2)
}

/** ITEM 7 (report-v3): the leaf comparator for a non-default order
 *  key — null means "start:asc semantics" (orderLeavesByStart keeps
 *  that byte-identical to the synthesizer's orderedLatest; the tie
 *  mirrors it per key). Groups never move: only leaves re-slot. */
function leafComparator(order: string): ((a: TreeNode, b: TreeNode) => number) | null {
  switch (order) {
    case 'start:desc':
      return (a, b) =>
        (b.result?.startMs ?? 0) - (a.result?.startMs ?? 0) || (b.result?.stopMs ?? 0) - (a.result?.stopMs ?? 0)
    case 'name:asc':
      return (a, b) => a.name.localeCompare(b.name)
    case 'name:desc':
      return (a, b) => b.name.localeCompare(a.name)
    case 'duration:desc':
      return (a, b) =>
        (b.result?.duration ?? 0) - (a.result?.duration ?? 0) || (a.result?.startMs ?? 0) - (b.result?.startMs ?? 0)
    case 'duration:asc':
      return (a, b) =>
        (a.result?.duration ?? 0) - (b.result?.duration ?? 0) || (a.result?.startMs ?? 0) - (b.result?.startMs ?? 0)
    default:
      return null // 'start:asc' (and unknown keys): the lib's semantics
  }
}

/** order one level's children under the ACTIVE sort key: leaves sort,
 *  groups keep their server slots (splice-back, like orderLeavesByStart) */
function sortLevelChildren(children: TreeNode[]): TreeNode[] {
  const cmp = leafComparator(props.order ?? 'start:asc')
  if (!cmp) return orderLeavesByStart(children)
  const leaves = children.filter((c) => c.type === 'result')
  if (leaves.length < 2) return children
  const sorted = [...leaves].sort(cmp)
  const out = [...children]
  let i = 0
  for (let k = 0; k < out.length; k++) {
    if (out[k]!.type === 'result') out[k] = sorted[i++]!
  }
  return out
}

/** land one level's children + its cap state ('' = the root); every
 *  GROUP child records its parent in the ancestor chain, every LEAF
 *  records its immediate parent BY RESULT ID (fix-round item 4: a
 *  leaf's path is its parent GROUP's path — keying parentOf by that
 *  path overwrote the group's own ancestor entry and stopped the
 *  ancestor walk at the immediate parent; sibling leaves also shared
 *  :key=path). Leaves arrive in ingest-seq order — the active sort key
 *  (start by default: EXECUTION order, the sort-bug fix) re-slots them
 *  before they land.
 *
 *  MERGE, NOT REPLACE (fix-live-tree-merge): the fetched level merges
 *  into whatever is loaded — existing nodes update IN PLACE (stable
 *  object identity: the keyed row components patch, they never
 *  rebuild), new children append, removals prune on COMPLETE levels
 *  (a truncated fetch's absent tail is pagination, not removal). The
 *  first load of a level (nothing cached) degenerates to a plain set —
 *  same call site for boot, toggles, load-more, and refresh waves. */
function setLevel(node: string, res: TreeResult, limit: number, parentNode?: TreeNode) {
  const prev = node === '' ? root.value : childrenOf.get(node)
  const complete = res.children.length >= res.totalChildren
  const merged = mergeLevel(prev, res.children, complete)
  // the merged level re-sorts only when structure moved (appends/
  // prunes): an in-place counter tick keeps the array identity, so the
  // list never re-renders for the rows' own sake
  const children = merged.changed ? sortLevelChildren(merged.children) : merged.children
  if (node === '') root.value = children
  else childrenOf.set(node, children)
  if (parentNode) {
    for (const child of children) {
      if (child.type === 'result' && child.result) leafParentOf.set(child.result.id, parentNode)
      else if (child.type === 'group') parentOf.set(child.path, parentNode)
    }
  }
  capOf.set(node, { loaded: res.children.length, total: res.totalChildren, limit })
  // removals prune CLEANLY: a gone group's cached subtree, links, caps,
  // and open state go with it (the store entry drops — the row is gone)
  for (const g of merged.prunedGroups) {
    pruneSubtree(g)
    parentOf.delete(g)
  }
  for (const id of merged.prunedLeaves) leafParentOf.delete(id)
  // every level landing re-projects the view's selection (design 3): a
  // result whose level just loaded lights its row; one the pruned level
  // carried leaves the tree unselected
  projectSelection(props.selectedResultId, true)
}

/** drop a pruned group's cached subtree: its level, its descendants'
 *  levels, every parent link under it, and the open state the store
 *  holds for any of those paths (a hidden/purged group takes its
 *  subtree's expansion with it). */
function pruneSubtree(path: string) {
  const forget = !emptyUnderFilter()
  const stack = [path]
  while (stack.length) {
    const p = stack.pop()!
    const kids = childrenOf.get(p)
    if (kids) {
      for (const k of kids) {
        if (k.type === 'group') {
          stack.push(k.path)
          parentOf.delete(k.path)
        } else if (k.result) {
          leafParentOf.delete(k.result.id)
        }
      }
      childrenOf.delete(p)
    }
    capOf.delete(p)
    if (forget) treeState.collapse(scopeKey.value, p)
  }
}

/** an empty root under a filter (fix-reader-visible-defects R3): the filter
 *  matches nothing FOR NOW, so no group the reader opened is forgotten,
 *  whether the filter's change or a live wave brought the answer */
function emptyUnderFilter(): boolean {
  return !!rootRead.value?.filtered && !root.value.length
}

/** the initial-expansion law (task 4.1): level 1 always opens; with
 *  failures present, auto-open down to the first failed/broken leaf.
 *  The level-1 opens run IN PARALLEL (task 1: the sequential await
 *  was half the progressive-render drift). */
async function applyInitialExpansion(mode: 'none' | 'level-1' | 'first-failure') {
  if (mode === 'none') return
  // level 1: every root group opens (lazy levels, parallel — one round
  // trip for the whole depth)
  await Promise.all(root.value.filter((n) => n.expandable).map((n) => quietExpand(n)))
  if (mode !== 'first-failure') return
  // descend from the first root that contains failures, first-failing
  // child at every level, until the level's children are result leaves
  let node: TreeNode | undefined = root.value.find((n) => (n.counters.failed ?? 0) + (n.counters.broken ?? 0) > 0)
  let guard = 0
  while (node && node.expandable && guard++ < 12) {
    if (!expanded.value.has(node.path)) await quietExpand(node)
    const kids = childrenOf.get(node.path) ?? []
    const next =
      kids.find((k) => k.type === 'result' && (k.result?.status === 'failed' || k.result?.status === 'broken')) ??
      kids.find((k) => k.type === 'group' && (k.counters.failed ?? 0) + (k.counters.broken ?? 0) > 0)
    if (!next || next.type === 'result' || !next.expandable) return
    node = next
  }
}

/** expand without toggling state (initial expansion + preservation).
 *  FLAT guard: the grouping may restore to 'flat' WHILE an initial
 *  expansion is mid-flight (the durable remember-last landing after the
 *  boot fetch) — the in-flight level fetches would then go out with
 *  group_by=flat&node=… and 404 (there is no tree under flat mode);
 *  the journey zero-failed-fetch guard caught exactly this race. */
async function quietExpand(node: TreeNode) {
  if (expanded.value.has(node.path)) return
  if (isFlatMode.value) return // stale caller: flat mode has no levels
  if (!childrenOf.has(node.path)) {
    try {
      const res = await fetchLevel(node.path, TREE_PAGE)
      setLevel(node.path, res, TREE_PAGE, node)
    } catch (err) {
      error.value = (err as Error).message
      return
    }
  }
  treeState.expand(scopeKey.value, node.path)
}

/** top-down relink of the parent chains: every loaded level's children
 *  point at their parent node object (merge keeps identities stable, so
 *  this is cheap hygiene after a wave — a REMOUNT's refill has no
 *  toggle-context to thread parents through, and prunes delete links;
 *  this pass restores the ancestor chains selection walks). */
function relinkParents() {
  const visit = (nodes: TreeNode[], parent: TreeNode | undefined) => {
    for (const child of nodes) {
      if (child.type === 'result' && child.result) {
        if (parent) leafParentOf.set(child.result.id, parent)
      } else if (child.type === 'group') {
        if (parent) parentOf.set(child.path, parent)
        const kids = childrenOf.get(child.path)
        if (kids) visit(kids, child)
      }
    }
  }
  visit(root.value, undefined)
}

/** post-wave hygiene (fix-live-tree-merge): the open set keeps only
 *  groups still PRESENT in the loaded tree — a group the server pruned
 *  took its subtree with it (setLevel's pruneSubtree); a path whose
 *  fetch merely failed keeps its state on its cached rows until a
 *  later wave. Loaded caches PERSIST across waves — open or collapsed
 *  — because every loaded level rides every wave (see load): a
 *  collapsed group can never serve stale rows, and an open path under
 *  a collapsed ancestor keeps both its state and its fresh cache, so
 *  re-expanding the ancestor reveals it instantly, open, current. */
function retainLoadedState() {
  if (emptyUnderFilter()) return
  const present = new Set<string>()
  const add = (nodes: TreeNode[]) => {
    for (const n of nodes) if (n.type === 'group') present.add(n.path)
  }
  add(root.value)
  for (const kids of childrenOf.values()) add(kids)
  treeState.retain(scopeKey.value, present)
}

/** load the tree — MERGE, NOT REPLACE (fix-live-tree-merge). The old
 *  law (wipe childrenOf/parentOf/leafParentOf/capOf, reset the open
 *  set, re-expand path by path) rebuilt the DOM wholesale on every
 *  SSE wake: collapsed groups reopened mid-wave, every row component
 *  remounted, scroll jumped. Now the fetched root MERGES into the
 *  loaded one (existing rows patch in place), every OPEN level
 *  refetches and merges (top-down, one round trip per depth), and the
 *  open set survives structurally: it lives in the treeState store and
 *  a wave only prunes entries whose groups the server dropped.
 *
 *  `keepSelection` (the SSE refresh path) keeps the selection + roving
 *  tab stop — a stream refresh must never yank the row the reader is
 *  on; a plain load (boot, filter/grouper move) resets them as before.
 *  User-opened expansion SURVIVES filter changes (the open paths'
 *  levels merge under the new filter); the initial-expansion law still
 *  applies on the first load of a run/grouping only. */
async function load(opts: { keepSelection?: boolean } = {}) {
  // boot pending (project unresolved): the tree URL is project-scoped —
  // skip; the watcher below re-fires when boot lands.
  if (!props.project) return
  // FLAT guard (quietExpand's race, from the other side): the filter
  // watcher and refresh() may call in while the grouping is 'flat' —
  // there is no tree to fetch there, and group_by=flat would 404
  if (isFlatMode.value) return
  const mySeq = ++seq
  const keepOpen = [...expanded.value]
  const firstLoad = keepOpen.length === 0 && root.value.length === 0
  loading.value = true
  error.value = ''
  const keepId = opts.keepSelection ? selResultId.value : undefined
  const filtered = !!props.filter
  try {
    const res = await fetchLevel('', TREE_PAGE)
    if (mySeq !== seq) return
    rootRead.value = { filtered }
    if (!opts.keepSelection) {
      // an explicit load (boot, FILTER/grouper move) is a new QUERY, not
      // a live wave: a truncated level's absent tail must not linger as
      // filtered-out rows, so the caches drop and refill (the open set
      // lives in the store and survives; only SSE waves merge)
      root.value = []
      childrenOf.clear()
      parentOf.clear()
      leafParentOf.clear()
      capOf.clear()
      // the reloaded rows carry fresh keys: a tracked key from the
      // previous tree state would strand the tab stop. The selection
      // clears through the seam (design 3) BEFORE the new rows land: every
      // landing re-projects the view's id, so a selected result the
      // reloaded levels hold lights its row again
      activeTreeKey.value = ''
      clearTreeSelection()
    }
    setLevel('', res, TREE_PAGE)
    // the run's result total (post-filter): TreeStatusBar's scale
    // denominator — every group's bar is proportional to THIS
    runTotal.value = res.results
    if (firstLoad) {
      const mode = props.initialExpansion ?? 'auto-single'
      if (mode === 'auto-single') {
        // legacy default (the compare harness + embeds): a one-suite run
        // should never cost a click
        if (root.value.length === 1 && root.value[0]?.expandable) await quietExpand(root.value[0])
      } else {
        await applyInitialExpansion(mode)
      }
      // SHOW-WHEN-READY (task 1): the skeleton covered every progressive
      // landing above — the completed tree reveals in THIS paint, one
      // layout, no mid-render shifting
      treeReady.value = true
    } else {
      // refill every LOADED level by MERGE (never wipe): the OPEN paths
      // (their rows are on screen) plus every loaded-COLLAPSED level
      // (its cache rides the wave too — a collapsed group can never
      // serve stale rows, and re-expanding it is instant). TOP-DOWN from
      // the fresh root (fix-filter-and-tree-addresses): a level is asked
      // for only when its parent's answer lists it, because the server
      // answers 404 tree-node-not-found for a node the filter left empty.
      // One depth at a time, its paths in parallel; one path's failure
      // disturbs nothing (its cached rows stay until a later wave; an
      // absent path prunes below)
      const wanted = new Set<string>([...expanded.value, ...childrenOf.keys()])
      let listed = root.value
      while (listed.length) {
        const asked = listed.filter((n) => n.type === 'group' && wanted.has(n.path))
        await Promise.all(
          asked.map(async ({ path }) => {
            try {
              const r = await fetchLevel(path, TREE_PAGE)
              if (mySeq !== seq) return
              setLevel(path, r, TREE_PAGE)
            } catch {
              /* a failed level keeps what it had */
            }
          }),
        )
        if (mySeq !== seq) return
        listed = asked.flatMap((n) => childrenOf.get(n.path) ?? [])
      }
      relinkParents()
      retainLoadedState()
      // a live wave must not yank the reader's row: the selection kept
      // its id — rebuild the ancestor chain against the merged links
      if (keepId && selResultId.value === keepId) {
        selectedAncestors.value = ancestorChainOf(keepId)
      }
    }
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
  } finally {
    if (mySeq === seq) {
      loading.value = false
      // a FAILED first load also ends the skeleton state (the error
      // alert + honest empty note own the pane; a skeleton that never
      // resolves would be the lie)
      treeReady.value = true
    }
  }
}

/** load-more: refetch the level at a higher limit (no offset paging —
 *  the server caps levels at 1000; at the cap the indicator stays honest
 *  and the affordance disappears). */
async function loadMore(node: string) {
  const cur = capOf.get(node)
  if (!cur || cur.limit >= TREE_MAX || cur.loaded >= cur.total) return
  const limit = Math.min(cur.limit + 800, TREE_MAX)
  error.value = ''
  try {
    const res = await fetchLevel(node, limit)
    setLevel(node, res, limit)
  } catch (err) {
    error.value = (err as Error).message
  }
}

function canLoadMore(cap: TreeLevelCap): boolean {
  return cap.loaded < cap.total && cap.limit < TREE_MAX
}

// the project's default group_by may arrive after mount (async fetch) —
// ignored in controlled mode: the parent's prop IS the default (P1-2)
watch(
  () => props.defaultGroupBy,
  (v) => {
    if (controlled.value) return
    const valid = validGroupBy(v)
    if (valid && valid !== groupBy.value) groupBy.value = valid
  },
)

// the CONTROLLED prop: parent tab switches land here (P1-2). A custom
// label never applies in controlled mode (the parent vocabulary is the
// fixed groupers), so switching always clears it.
watch(
  () => props.groupBy,
  (v) => {
    if (v === undefined) return
    const valid = validGroupBy(v)
    if (valid && valid !== groupBy.value) {
      customLabel.value = ''
      groupBy.value = valid
    }
  },
)

// fetch the settings-derived grouping tabs (the one source —
// add-grouping-settings) plus the project's default group_by (report
// settings — the tab a report OPENS with) and the user's REMEMBERED
// choice (the durable user-pref plane — add-report-refinements item 9:
// "REMEMBER the user's last choice", across sessions and devices) on
// mount and on project change. Restore precedence (fix-round item 3):
// the SESSION pick (newest by construction — it is written on every
// pick; a failed preference write must not strand a stale durable
// choice) > the durable per-project entry > the project default. A
// remembered choice that is no longer OFFERED (hidden tab) falls back
// to the FIRST VISIBLE grouping — never the project default. A
// remembered custom label (label.<key>) restores as the custom-label
// entry.
async function fetchGroupings() {
  if (!props.project) return
  const [env, rep, prefsMap] = await Promise.all([
    api<{ data?: { key: string; label: string; icon?: string }[] }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/results/groupings`,
    ).catch(() => null),
    props.groupBy !== undefined
      ? Promise.resolve(null)
      : api<{ data?: { defaultGroupBy?: string } }>(
          `/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`,
        ).catch(() => null),
    // the remembered choice rides the ONE prefs store now (R1 fix
    // round): it settles the plane (server for login sessions, the
    // local bucket otherwise) — no direct /me/prefs read that the
    // anonymous walls answer [] for
    props.groupBy !== undefined
      ? Promise.resolve(null)
      : usePrefsStore()
          .whenSettled()
          .then(() => {
            const v = usePrefsStore().get('grouping_last')
            return v && typeof v === 'object' ? (v as Record<string, string>) : null
          })
          .catch(() => null),
  ])
  if (env && Array.isArray(env.data)) {
    // an EMPTY list is the stored hide-all — take it verbatim (only the
    // pinned Flat entry remains); the placeholder stays only on failure
    fetchedGroupings.value = env.data.map((g) => ({ value: g.key, label: g.label, icon: g.icon }))
  }
  // the durable pref is a per-project MAP under one key (a pick in
  // project A must not overwrite project B's memory)
  groupPrefMap.value = prefsMap ?? {}
  const durable = groupPrefMap.value[props.project]
  const applyChoice = (choice: string) => {
    if (choice.startsWith('label.')) {
      customLabel.value = choice.slice('label.'.length)
      return true
    }
    const valid = validGroupBy(choice)
    if (valid) {
      if (valid !== groupBy.value) groupBy.value = valid
      return true
    }
    return false
  }
  if (!controlled.value) {
    // session first (newest — beats a stale durable), durable fills
    // cross-device/fresh-browser; a HIDDEN choice → first visible
    const choice = sessionGroupBy() ?? durable
    if (choice) {
      if (applyChoice(choice)) {
        sessionApplied = true
        return
      }
      // hidden-remembered: the FIRST VISIBLE grouping, never the default
      sessionApplied = true
      groupBy.value = firstGrouping()
      customLabel.value = ''
      return
    }
  }
  if (!sessionApplied && !controlled.value) {
    const d = validGroupBy(rep?.data?.defaultGroupBy) || validGroupBy(props.defaultGroupBy)
    if (d && d !== groupBy.value && groupBy.value !== 'flat') groupBy.value = d
  }
  // a current pick the settings no longer offer snaps to the first
  // visible grouping (the safety net for placeholder-era picks)
  if (!options.value.some((g) => g.value === groupBy.value) && !customLabel.value) {
    groupBy.value = firstGrouping()
  }
}

watch(() => props.project, () => void fetchGroupings(), { immediate: true })

// a parent-driven groupingOptions list that changes vocabulary snaps an
// invalid current pick onto the first offered grouping (never Flat —
// the mode is opted into, not fallen back onto)
watch(
  () => props.groupingOptions,
  (list) => {
    if (!list) return
    if (!list.some((g) => g.value === groupBy.value)) groupBy.value = list[0]?.value ?? 'suite'
  },
)

watch(
  () => [groupBy.value, props.project, props.testrunId] as const,
  () => {
    emit('group-by', effectiveGroupBy.value)
    // the loaded list belongs to the OLD grouper — the parent drops it
    // (review F6: switching group_by used to leave the stale list up).
    emit('select', null)
    root.value = [] // a grouper switch is a fresh tree: first-load law
    rootRead.value = null // …and nothing has answered for it
    // …and the loaded LEVELS belong to the old grouper too — they drop
    // with the root (the open set is STORE-SCOPED per run+grouper and
    // switches universe on its own; restoring a remembered scope later
    // refills its open paths fresh — the same remember-last mercy the
    // grouping pick itself gets, session-scoped)
    childrenOf.clear()
    parentOf.clear()
    leafParentOf.clear()
    capOf.clear()
    // SHOW-WHEN-READY ON EVERY FRESH TREE (fix round 4): the skeleton
    // must cover the new tree's progressive landings too — the owner's
    // original "moves around when already shown" complaint on its most
    // common gesture (a grouper or run switch). The rail resets with
    // the tree: a stale lit level or cap note lies about a fresh tree.
    if (effectiveGroupBy.value === 'flat') {
      // flat has no tree to gate — but the rail state still resets
      railPick.value = 0
      railNote.value = ''
      treeReady.value = true
      return
    }
    treeReady.value = false
    railPick.value = 0
    railNote.value = ''
    treeLevels.value = []
    void load()
  },
  { immediate: true },
)

// the quick-filter composition (status/retry/flaky) refetches the tree;
// user-opened branches survive (see load's keepOpen)
watch(
  () => props.filter,
  () => void track(load()),
)

/** ITEM 7 (report-v3): a sort-key change re-sorts EVERY loaded level in
 *  place — the v2 behavior needed a parent close/open (the level's
 *  children were cached in fetch-time order); now the visible tree
 *  re-orders live, open branches and selection untouched. */
watch(
  () => props.order,
  () => {
    root.value = sortLevelChildren(root.value)
    for (const [path, kids] of [...childrenOf]) {
      childrenOf.set(path, sortLevelChildren(kids))
    }
  },
)

/** the ancestor chain of a result leaf (shared by select() and the
 *  post-refresh selection restore) — best effort: walks leafParentOf
 * (by result id) then parentOf (by group path), the honest sources. */
function ancestorChainOf(resultId: string): Set<string> {
  const chain = new Set<string>()
  let cur: TreeNode | undefined = leafParentOf.get(resultId)
  let guard = 0
  while (cur && cur.path && guard++ < 24) {
    chain.add(cur.path)
    cur = parentOf.get(cur.path)
  }
  return chain
}

/** SSE true-up (report-v3 item 7, MERGE since fix-live-tree-merge):
 *  re-read the tree (new results + new counters) while KEEPING the
 *  user's open branches (they merge in place — rows patch, never
 *  rebuild; the open set lives in the store and a wave cannot reset
 *  it) and the selection highlight — a stream refresh must never yank
 *  the row the reader is on. No select emit: the host's selection (the
 *  route hash) is unchanged. */
async function refresh() {
  if (effectiveGroupBy.value === 'flat') return // no tree to refresh
  waving++
  try {
    await track(load({ keepSelection: true }))
    // the last level's rows are in before the place is let go
    await nextTick()
  } finally {
    // counted, not a flag: a second wave's read may still be under way
    waving--
  }
}

/** the tree's read under way: a host that hid the tree waits for it
 *  before it puts the reader back */
let reading: Promise<void> = Promise.resolve()

function track(read: Promise<void>): Promise<void> {
  reading = read
  return read
}

defineExpose({
  refresh,
  /** E1 (fix-ux-escalations): the compact ⋯ menu needs the grouping
   *  state THIS sidebar owns (the option list, the current label, the
   *  pick path with its session + durable memory) — the head's own
   *  dropdown stays the wide-tier control, the menu is its compact
   *  twin over the same seam. No state is lifted; the exposed refs
   *  unwrap on the instance. */
  groupingOptions: options,
  groupingLabel: currentLabel,
  groupingActive: effectiveGroupBy,
  pickGroup: pickFixed,
  step,
  settled: () => reading,
})

/** custom-label TYPING: ~300ms trailing debounce — one fetch per pause,
 *  not per keystroke (review F7). A committed custom label is the last
 *  choice too (remembered as label.<key>). */
let labelTimer: ReturnType<typeof setTimeout> | undefined
watch(customLabel, () => {
  emit('group-by', effectiveGroupBy.value)
  emit('select', null)
  clearTimeout(labelTimer)
  labelTimer = setTimeout(() => {
    const label = customLabel.value.trim()
    if (label) {
      rememberGroupBy(`label.${label}`)
      void rememberPickDurable(`label.${label}`)
    }
    void load()
  }, 300)
})

async function toggle(node: TreeNode) {
  if (!node.expandable) return
  if (expanded.value.has(node.path)) {
    treeState.collapse(scopeKey.value, node.path)
    // the collapsed subtree unmounts: a tracked row inside it would
    // strand the tab stop (roving falls back to selection/first root)
    activeTreeKey.value = ''
    return
  }
  if (!childrenOf.has(node.path)) {
    try {
      const res = await fetchLevel(node.path, TREE_PAGE)
      setLevel(node.path, res, TREE_PAGE, node)
    } catch (err) {
      error.value = (err as Error).message
      return
    }
  }
  revealUnder(node.path)
  treeState.expand(scopeKey.value, node.path)
}

/** the run's result total (post-filter) — the status-bar scale */
const runTotal = ref(0)
const rootCap = computed(() => capOf.get(''))

/** the root rows — the server skips unknown levels itself
 *  (add-grouping-settings parity law), so the root renders verbatim. */
const rootNodes = computed<TreeNode[]>(() => root.value)

// ── THE OPEN ROWS, FLAT AND WINDOWED (ruling R1) ───────────────────────

/** one line of the tree: a row, or a capped level's load-more row, which
 *  follows the level's own rows */
type TreeLine =
  | {
      kind: 'row'
      key: string
      node: TreeNode
      depth: number
      order?: number
      posinset: number
      setsize: number
      reveal: boolean
    }
  | { kind: 'more'; key: string; parent: string; depth: number; cap: TreeLevelCap; reveal: boolean }

/** the groups the reader has just opened: the rows under them reveal on
 *  the mount that follows, and on no later one */
const opening = ref(new Set<string>())

function revealUnder(path: string) {
  opening.value = new Set([...opening.value, path])
  // after the render that mounts the rows the act brought
  void nextTick(() => {
    opening.value = new Set()
  })
}

/** the open levels walked once: a leaf's number is its count among the
 *  level's RESULT children (awesome's groupOrder; groups never number),
 *  position and set size are read over the loaded level */
const lines = computed<TreeLine[]>(() => {
  const out: TreeLine[] = []
  const walk = (level: TreeNode[], depth: number, reveal: boolean) => {
    let order = 0
    for (let i = 0; i < level.length; i++) {
      const node = level[i]!
      out.push({
        kind: 'row',
        key: treeRowKey(node),
        node,
        depth,
        order: node.type === 'result' && node.result ? ++order : undefined,
        posinset: i + 1,
        setsize: level.length,
        reveal,
      })
      if (!node.expandable || !expanded.value.has(node.path)) continue
      const children = childrenOf.get(node.path)
      if (!children?.length) continue
      const under = reveal || opening.value.has(node.path)
      walk(children, depth + 1, under)
      const cap = capOf.get(node.path)
      if (cap && cap.loaded < cap.total) {
        out.push({ kind: 'more', key: `more:${node.path}`, parent: node.path, depth: depth + 1, cap, reveal: under })
      }
    }
  }
  walk(rootNodes.value, 0, false)
  return out
})

/** the load-more row's reveal, put on once as it mounts and taken off once
 *  it has played, as a row's is (TreeNodeRow) */
const vReveal: Directive<HTMLElement, boolean> = {
  mounted(el, { value }) {
    if (!value) return
    el.classList.add('tor-tree-reveal')
    const played = (e: Event) => {
      if (e.target === el) el.classList.remove('tor-tree-reveal')
    }
    el.addEventListener('animationend', played)
    el.addEventListener('animationcancel', played)
  },
}

const rowsEl = ref<HTMLElement | null>(null)

/** a live wave is merging: the rows it adds above the window must not
 *  move the reader (ruling R2) */
let waving = 0

const vlist = useVirtualList({
  container: rowsEl,
  count: computed(() => lines.value.length),
  estimate: (i) => rowHeight(lines.value[i]?.kind === 'more', compactTier.value),
  keyAt: (i) => lines.value[i]!.key,
  keepPlace: () => waving > 0,
  followsPlace: true,
})
// a re-sort or a merge moves rows without moving their number
watch(lines, () => vlist.refresh())

/** where the tab stop's row and the focused row stand: both stay mounted
 *  outside the window */
const pinned = computed(() => {
  const held = new Set([rovingKey.value, focusedKey.value].filter(Boolean))
  // a load-more row is a tab stop of its own: mounted as in the whole tree
  return lines.value.flatMap((l, i) => (l.kind === 'more' || held.has(l.key) ? [i] : []))
})

/** what the list renders, top to bottom */
const items = computed(() =>
  vlist.slots(pinned.value).map((slot) =>
    slot.pad !== undefined
      ? { key: slot.pad, height: slot.height, line: undefined, index: -1 }
      : { key: lines.value[slot.index]!.key, height: 0, line: lines.value[slot.index]!, index: slot.index },
  ),
)

function measureRow(index: number, el: Element | ComponentPublicInstance | null) {
  if (!el) return
  const node = el instanceof Element ? el : (el.$el as Element)
  vlist.measure(index, node as HTMLElement)
}

/** ↑ and ↓ walk the tree's rows, never the mounted ones (ruling R2):
 *  the neighbour is mounted as the tab stop before it takes the focus,
 *  and the focus brings it into view */
async function step(from: string, dir: 1 | -1): Promise<void> {
  const to = stepKey(lines.value.filter((l) => l.kind === 'row').map((l) => l.key), from, dir)
  if (to === undefined) return
  const find = () =>
    [...(rowsEl.value?.querySelectorAll<HTMLElement>('.trow') ?? [])].find((r) => r.dataset.treeKey === to)
  if (!find()) {
    activeTreeKey.value = to
    await nextTick()
  }
  find()?.focus()
}

/** THE ONE WRITER of the tree's selection (design 3: the selected
 *  result id, the selected path and the ancestor set change together).
 *  LEAF-ONLY SELECTION (P1-5): a leaf pick marks ONLY the leaf — its
 *  level path (shared with the parent group) is deliberately NOT
 *  written to selectedPath, or the group row would select too. The
 *  ancestors carry a muted .has-selected treatment instead. */
function applySelection(node: TreeNode) {
  selResultId.value = node.type === 'result' ? node.result?.id : undefined
  selectedPath.value = node.type === 'group' ? node.path : ''
  if (node.type === 'result') {
    // the FULL ancestor chain (fix-round item 4): start at the leaf's
    // immediate parent (by result id), then walk parentOf by group path
    // — the old path-keyed entry stopped the walk at the first parent
    const chain = new Set<string>()
    let cur: TreeNode | undefined = node.result ? leafParentOf.get(node.result.id) : undefined
    let guard = 0
    while (cur && cur.path && guard++ < 24) {
      chain.add(cur.path)
      cur = parentOf.get(cur.path)
    }
    selectedAncestors.value = chain
  } else {
    selectedAncestors.value = new Set()
  }
}

/** the tree's selection state, cleared together (the plain load's reset
 *  and the view's empty id both land here: one seam) */
function clearTreeSelection(): void {
  selectedPath.value = ''
  selResultId.value = undefined
  selectedAncestors.value = new Set()
}

/** the leaf a result id names in a LOADED level (the root and every
 *  cached child level); undefined when no loaded leaf carries it */
function findLoadedResult(id: string): TreeNode | undefined {
  const levels: TreeNode[][] = [root.value, ...childrenOf.values()]
  for (const level of levels) {
    for (const n of level) if (n.type === 'result' && n.result?.id === id) return n
  }
  return undefined
}

/** THE PROJECTION (fix-a11y-floors-and-popovers, design 3, RPT-1): the
 *  tree's selection follows the VIEW's selected result id through the
 *  one prop. An id naming a loaded leaf is selected through the one
 *  writer WITHOUT `select`'s emits (the view already holds it: a second
 *  write would push a duplicate history entry); an empty, unresolved or
 *  unloaded id clears the three — so every close path that leaves the
 *  report with no selected result (Close selection, the Overview verb,
 *  the sheet's Back, Escape or backdrop, the honest Back, a hash with
 *  no result id, a run change) clears the row with its detail, and a
 *  selection arrived at from outside the tree (Forward, prev/next, a
 *  search hit, a defect's test row) lights its row when the loaded
 *  levels hold it. Unbound (the compare view), the tree keeps its
 *  click-only selection. `landing` (a level just landed): an id no
 *  loaded leaf carries drops a RESULT selection only — a group row the
 *  reader click-selected under a view that holds no result keeps its
 *  own highlight, as before the seam */
function projectSelection(id: string | undefined, landing = false): void {
  if (id === undefined) return // unbound: click-only
  if (selResultId.value === id) return // already the tree's (or both empty)
  const node = id ? findLoadedResult(id) : undefined
  if (node) {
    applySelection(node)
    return
  }
  if (landing && !selResultId.value) return
  clearTreeSelection()
}

watch(() => props.selectedResultId, (id) => projectSelection(id))

function select(node: TreeNode) {
  applySelection(node)
  // a result leaf also announces its enclosing group (select-parent):
  // only leafParentOf knows the true context (leaf paths are shared
  // with the parent group); root-level leaves fall back to the
  // synthetic root
  if (node.type === 'result') {
    const parent =
      (node.result ? leafParentOf.get(node.result.id) : undefined) ??
      ({
        type: 'group',
        key: '',
        name: 'Results',
        path: '',
        counters: { total: 0, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
        expandable: true,
      } satisfies TreeNode)
    emit('select-parent', parent)
  }
  emit('select', node)
}
</script>

<template>
  <nav
    class="tree"
    :class="{ flow: props.flow }"
    aria-label="Results tree"
    data-testid="results-tree-sidebar"
  >
    <!-- the group-by dropdown (Awesome's sidebar control): button +
         menu of groupers + the custom-label entry. HIDDEN when the
         parent renders its own grouping tabs (hideGroupBy: the detail
         view's tab bar is the control, the tree just follows) -->
    <div
      v-if="!hideGroupBy && !headFolded"
      class="tree-head"
    >
      <div class="tree-menu">
        <TorPopover
          :open="menuOpen"
          kind="menu"
          label="Group results by"
          placement="bottom-start"
          @update:open="(v: boolean) => (menuOpen = v)"
        >
          <template #trigger="{ props: tp }">
            <button
              type="button"
              class="tree-menu-btn tor-hit"
              data-testid="tree-group-by"
              v-bind="tp"
            >
              <span class="tree-menu-label">{{ currentLabel }}</span>
              <span class="tree-menu-caret" :class="{ open: menuOpen }" aria-hidden="true">
                <TorIcon name="chevron-down" :size="12" />
              </span>
            </button>
          </template>
          <div class="tree-menu-list">
            <button
              v-for="g in options"
              :key="g.value"
              type="button"
              class="tree-menu-item tor-ring-inset"
              role="menuitem"
              :class="{ active: !customLabel.trim() && groupBy === g.value }"
              :data-testid="`tree-group-${g.value}`"
              @click="pickFixed(g.value)"
            >
              <!-- report-v3 custom hierarchies carry their optional icon —
                   the same TorIcon name the settings editor picked -->
              <TorIcon
                v-if="g.icon"
                :name="g.icon"
                :size="14"
                class="tree-menu-item-icon"
              />
              <span class="tree-menu-item-label">{{ g.label }}</span>
              <span
                v-if="!customLabel.trim() && groupBy === g.value"
                class="tree-menu-check"
                aria-hidden="true"
              >✓</span>
            </button>
            <button
              type="button"
              class="tree-menu-item tor-ring-inset"
              role="menuitem"
              :class="{ active: !!customLabel.trim() }"
              data-testid="tree-group-custom"
              @click="pickCustom"
            >
              <span class="tree-menu-item-label">Custom label…</span>
              <span
                v-if="customLabel.trim()"
                class="tree-menu-check"
                aria-hidden="true"
              >✓</span>
            </button>
            <!-- ONE group-by control (ux-overhaul P1-9): the label editor
                 opens INLINE in the menu: the old always-visible input
                 row cost the left pane a full-width row before any test.
                 Escape belongs to TorPopover's capture-phase layer stack
                 (popover keyboard contract), never a local input handler. -->
            <div
              v-if="labelEditing"
              class="tree-menu-label-editor"
              @keydown.stop
            >
              <input
                ref="labelInputEl"
                v-model="customLabel"
                class="tree-label-input"
                type="text"
                placeholder="label key… e.g. severity"
                title="Group by any label key (e.g. env, severity, owner)"
                data-testid="tree-custom-label"
                @keydown.enter="onCustomLabelEnter"
              >
            </div>
          </div>
        </TorPopover>
      </div>
      <!-- THE LEVEL RAIL (task 1, the owner's ask 1: "next to the
           Hierarchy selector buttons to Open the different levels"): one
           button per named level of the active grouping plus the
           grouping's own ALL button. Clicking a level opens the whole
           tree TO it; the contained (shallower-or-equal) levels mark
           active — click All and every level button lights up. -->
      <!-- THE RAIL (fix-defect-surfaces-2, the owner's refinement 3e:
           "Suites is the LOWEST level (the deepest expansion) and must
           be LAST; the order goes coarse-to-fine ending with the
           all-open Suites position") — the named levels coarse-to-fine,
           the ALL button (the grouping's own name) LAST. The marks
           RE-DERIVE from the actual open set: manually closing
           everything clears them. -->
      <div
        v-if="treeLevels.length && !isFlatMode"
        class="tree-rail"
        role="group"
        aria-label="Open the tree to a level"
        data-testid="tree-rail"
      >
        <button
          v-for="(lv, i) in treeLevels"
          :key="lv"
          type="button"
          class="tree-rail-btn tor-hit"
          :class="{ on: root.length > 0 && openDepth >= Math.max(1, i) }"
          :aria-disabled="railBusy"
          :title="`Expand the tree to the ${levelLabel(lv, i)} level`"
          :data-testid="`tree-rail-${i + 1}`"
          @click="expandToLevel(i + 1)"
        >
          {{ levelLabel(lv, i) }}
        </button>
        <button
          type="button"
          class="tree-rail-btn tor-hit"
          :class="{ on: allOpen }"
          :aria-disabled="railBusy"
          :title="`Expand every level of ${currentLabel}`"
          data-testid="tree-rail-all"
          @click="expandEverything"
        >
          {{ currentLabel }}
        </button>
      </div>
      <p
        v-if="railNote"
        class="tree-rail-note"
      >
        {{ railNote }}
      </p>
      <!-- HEAD TOOLS (fix-report-overview item 4, the owner: "move the
           order menu down to the hierarchy selection, and just with a
           order icon"): the host's row-level controls ride the
           hierarchy row's right end — icon-only, the full words stay
           in the trigger's title + aria-label -->
      <div
        v-if="!!slots['head-tools']"
        class="tree-head-tools"
      >
        <slot name="head-tools" />
      </div>
    </div>
    <p
      v-if="error"
      class="tree-error"
      role="alert"
    >
      {{ error }}
    </p>
    <!-- FLAT MODE (add-report-refinements item 9): the dropdown stays
         (the mode selector), the tree rows go — the host renders its
         flat result list on this surface below the sidebar. -->
    <template v-if="!isFlatMode">
      <!-- THE HONEST LOADING, SHOW-WHEN-READY (task 1: "I would prefer
           to show it when fully loaded" — the skeleton covers the root
           fetch AND the initial expansion; the completed tree reveals
           in one paint, no mid-render shifting. Later loads (filters,
           live waves) never re-skeleton: the merge law keeps the rows
           on screen). -->
      <ul
        v-if="!treeReady"
        class="tree-skel"
        data-testid="report-tree-loading"
        aria-busy="true"
        aria-label="Loading the results tree"
      >
        <li
          v-for="i in 9"
          :key="i"
          class="tree-skel-row"
          :style="{ paddingLeft: `${(i % 3 === 0 ? 1 : 0) * 20}px` }"
        >
          <span class="tree-skel-block sq tor-shimmer" />
          <span
            class="tree-skel-block tor-shimmer"
            :style="{ width: `${45 + ((i * 17) % 35)}%` }"
          />
          <span class="tree-skel-block pill tor-shimmer" />
        </li>
      </ul>
      <ul
        v-else-if="rootNodes.length"
        ref="rowsEl"
        class="tree-rows"
        role="tree"
        :aria-label="`Results grouped by ${currentLabel}`"
        data-testid="results-tree"
        @focusin="onTreeFocusin"
        @focusout="onTreeFocusout"
      >
        <template
          v-for="item in items"
          :key="item.key"
        >
          <div
            v-if="!item.line"
            class="tree-pad"
            aria-hidden="true"
            :style="{ height: `${item.height}px` }"
          />
          <!-- the load-more row for capped levels -->
          <div
            v-else-if="item.line.kind === 'more'"
            :ref="(el) => measureRow(item.index, el as Element | null)"
            v-reveal="item.line.reveal"
            class="load-more-row"
            :style="{ paddingLeft: `calc(${item.line.depth} * var(--tor-tree-indent, 24px) + 8px)` }"
            :data-testid="`tree-node-cap-${item.line.depth - 1}`"
          >
            <button
              class="load-more-btn"
              type="button"
              @click="loadMore(item.line.parent)"
            >
              showing {{ item.line.cap.loaded }} of {{ item.line.cap.total }}: load more
            </button>
          </div>
          <TreeNodeRow
            v-else
            :ref="(el) => measureRow(item.index, el as ComponentPublicInstance | null)"
            :node="item.line.node"
            :depth="item.line.depth"
            :expanded="expanded"
            :selected-path="selectedPath"
            :selected-result-id="selResultId"
            :has-selected-paths="selectedAncestors"
            :order="item.line.order"
            :posinset="item.line.posinset"
            :setsize="item.line.setsize"
            :reveal="item.line.reveal"
            :run-total="runTotal"
            :roving-key="rovingKey"
            :defect-states="props.defectStates"
            @toggle="toggle"
            @select="select"
          />
        </template>
      </ul>
      <!-- an empty root says so (fix-reader-visible-defects R2), under a
           filter in the flat list's own words; a FAILED read keeps its
           alert alone and claims no empty run -->
      <p
        v-else-if="rootRead && !error"
        class="tree-note"
      >
        {{ rootRead.filtered ? 'No results match: clear a filter or the search.' : 'No results in this test run.' }}
      </p>
    </template>
    <!-- the root level's cap state (truncated levels never truncate
         silently: the indicator + load-more ride every surface). -->
    <div
      v-if="rootNodes.length && rootCap && rootCap.loaded < rootCap.total"
      class="tree-cap"
      data-testid="tree-cap"
    >
      <span class="tor-nums">showing {{ rootCap.loaded }} of {{ rootCap.total }}</span>
      <button
        v-if="canLoadMore(rootCap)"
        class="tree-cap-btn"
        type="button"
        data-testid="tree-cap-more"
        @click="loadMore('')"
      >
        load more
      </button>
      <span
        v-else
        class="tree-cap-max"
      >server cap ({{ TREE_MAX }})</span>
    </div>
  </nav>
</template>

<style scoped>
.tree {
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  background: var(--color-bg-raised);
}
/* flow mode (the report's left column): plain block in document flow —
 * the rows render unclipped and the COLUMN is the scroll surface */
.tree.flow {
  height: auto;
  min-height: 0;
}
.tree.flow .tree-rows {
  overflow-y: visible;
  flex: none;
}
/* the group-by dropdown (Awesome's control above its tree) */
.tree-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  /* ONE ROW (openspec improve-run-view R10): selector, levels and the
   * order menu; tight between the three parts, the row gap kept for the
   * names too long for it */
  column-gap: var(--tor-space-1);
  row-gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  flex: none;
  position: relative;
}
/* the host's row-level controls (the order menu) ride the hierarchy
 * row's right end — margin-left:auto pushes them past the rail */
.tree-head-tools {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  flex: none;
  position: relative;
}
/* the selector starts at its name's width and takes the spare room: the
 * levels wrap before the name is cut; only a name wider than the whole
 * row ellipsizes */
.tree-menu {
  position: relative;
  flex: 1 1 auto;
  min-width: 0;
}
/* THE LEVEL RAIL (fix-report-defects-ux task 1): quiet depth chips
 * beside the hierarchy dropdown. The on-state is the accent tint +
 * weight (never color alone); the whole rail yields below ~360px so
 * the dropdown keeps its label room. */
.tree-rail {
  display: flex;
  align-items: center;
  gap: 2px;
  flex: none;
  flex-wrap: wrap;
  justify-content: flex-end;
}
.tree-rail-btn {
  height: var(--tor-filter-token-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-1);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  /* controls are content: the 12px floor holds inside the report's
   * parity scale (2xs dips to 11 for auxiliary metadata there) */
  font-size: var(--tor-text-min);
  line-height: 1;
  cursor: pointer;
  white-space: nowrap;
}
.tree-rail-btn:hover:not(:disabled),
.tree-rail-btn:focus-visible {
  border-color: var(--color-border-strong);
  color: var(--color-text-primary);
}
.tree-rail-btn.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.tree-rail-btn[aria-disabled='true'] {
  opacity: 0.6;
  cursor: default;
}
.tree-rail-note {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
.tree-menu-btn {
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
.tree-menu-btn:hover {
  background: var(--color-control-bg-hover);
}
.tree-menu-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tree-menu-caret {
  /* a real box (the Allure icon root is display:contents — a rotation on it is dead) */
  display: inline-flex;
  flex: none;
  /* the registry's chevron-down at the 12 rung (not a typed glyph) */
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.tree-menu-caret.open {
  transform: rotate(180deg);
}
.tree-menu-list {
  display: flex;
  flex-direction: column;
  max-height: 50vh;
  overflow-y: auto;
}
.tree-menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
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
.tree-menu-item:hover {
  background: var(--color-control-bg-hover);
}
.tree-menu-item.active {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.tree-menu-item-icon {
  flex: none;
  color: var(--color-text-muted);
}
.tree-menu-item.active .tree-menu-item-icon {
  color: var(--color-intent-primary-text);
}
.tree-menu-item-label {
  min-width: 0;
  flex: 1;
  text-align: left;
}
.tree-menu-check {
  flex: none;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
}
/* the custom-label editor: INLINE in the group-by menu (one control,
 * never a second full-width row) */
.tree-menu-label-editor {
  padding: 4px 6px 6px;
  border-top: 1px solid var(--color-border-subtle);
  margin-top: 2px;
}
.tree-label-input {
  width: 100%;
  min-width: 0;
  height: 28px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 0 8px;
}
.tree-error {
  margin: 0;
  padding: var(--tor-space-2);
  font-size: var(--tor-text-xs);
  color: var(--color-intent-danger-text);
}
.tree-note {
  margin: 0;
  padding: var(--tor-space-3) var(--tor-space-2);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* the tree's first-load skeleton: the row anatomy itself (status
 * icon, name line, count pill) — never a text-only pause. The fill and the
 * motion are base.css's `.tor-shimmer` */
.tree-skel {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-3);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.tree-skel-row {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 26px;
  padding: 0 7px;
}
.tree-skel-block {
  height: 10px;
  border-radius: var(--tor-radius-control);
}
.tree-skel-block.sq {
  flex: none;
  width: 14px;
  height: 14px;
  border-radius: 50%;
}
.tree-skel-block.pill {
  flex: none;
  width: 34px;
  height: 14px;
  border-radius: var(--tor-radius-pill);
  margin-left: auto;
}
.tree-rows {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) var(--tor-space-1);
  overflow-y: auto;
  overscroll-behavior: contain;
  flex: 1;
  min-height: 0;
}
/* the spacers stand for the rows the window leaves out; the browser's
 * scroll anchoring holds on to a row, never to one of them */
.tree-pad {
  overflow-anchor: none;
}
/* a capped level's load-more row, after the level's own rows */
.load-more-row {
  min-height: 36px;
  display: flex;
  align-items: center;
}
.load-more-btn {
  border: none;
  background: none;
  padding: 4px 8px;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.load-more-btn:hover {
  text-decoration: underline;
}
/* it reveals with the rows of the reader's own expand (TreeNodeRow) */
.load-more-row.tor-tree-reveal {
  animation: tor-rise-in var(--tor-motion-fast) var(--tor-ease-out);
}
@media (prefers-reduced-motion: reduce) {
  .load-more-row.tor-tree-reveal {
    animation: none;
  }
}
/* truncated-level indicator (TreeLevelCap): honest counts + the
 * load-more affordance; at the server cap the indicator stays, the
 * button goes. */
.tree-cap {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.tree-cap-btn {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 8px;
  cursor: pointer;
}
.tree-cap-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tree-cap-max {
  font-size: var(--tor-text-min);
}
/* reduced motion: the dropdown caret is instant, never animated */
@media (prefers-reduced-motion: reduce) {
  .tree-menu-caret {
    transition: none;
  }
}
/* fix-touch-floors, lot 2 (G): the rail wraps under the head, so its
 * lines part by what two bands need. The tree's rows are not touched */
@media (pointer: coarse) {
  .tree-rail {
    row-gap: var(--tor-space-5);
  }
}
/* fix-touch-floors-rest, lot 5: from 1024 up the head's row-level tools
 * (the order menu) wrap under the rail at 1024, and the last level's band
 * met theirs; the rail's line stands 48, so a 24 px verb's band (44) ends
 * inside it. The head grows by the same under a finger */
@media (pointer: coarse) and (min-width: 1024px) {
  .tree-rail {
    min-height: 48px;
  }
}
</style>
