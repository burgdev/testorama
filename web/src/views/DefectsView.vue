<script setup lang="ts">
/**
 * DefectsView — the SHELL (openspec add-defect-view-refactoring §2.3,
 * S1 + S2; R2/D1 for the anatomy; OWNER RULING 2 / U1-U3 for the
 * unification): the RUN-REPORT anatomy the owner ratified — a left list
 * pane that owns the page header with rows that scroll themselves, a
 * right pane that carries the prev/next pager and scrolls itself, and
 * the URL<->state sync (useDefectsRoute).
 *
 * U1 ONE REGISTRY: the Defects/Queue/Mutes lanes and the open/closed
 * pill are gone — the status chip row (run-view grammar) filters ONE
 * merged list (defects + suggestions + mutes), rows carry a status
 * glyph (icon+color+label) and a line-2 kind token. What crosses kinds:
 *
 *   - ONE deferred-action engine (T1: optimistic + 6 s hold + true
 *     Undo) provided to every child, so a second T1 action anywhere
 *     flushes the first; flush is wired to route leave and pagehide;
 *   - the §2.5 keyboard map (the detail-context keys live in
 *     DefectDetail; this shell owns registry j/k/Enter/x/X//, z, ?, Esc
 *     — the g-prefix lane keys retired with the lanes);
 *   - the bulk actions, kind-aware (defect transitions/category/
 *     merge-two/mute; queue confirm/dismiss) with the 10-row T1/T2
 *     threshold;
 *   - the batched timeline feed (S0 GET /defects/timeline) — ONE fetch
 *     feeding every defect row's sparkline AND the overview's plot.
 *
 * U2 → DETAIL V2: the right pane is the ONE DefectView for every row
 *   kind (defect | suggestion | mute — the subject union; the old
 *   QueueDetail/MuteDetail retired, their logic moved in), carrying
 *   its own right bar (pager · sep · Full size · Open standalone ·
 *   Close) at pane, full (?full=1, F2/Q1) and standalone (?nav=0&full=1)
 *   width. When nothing is selected, the OVERVIEW (the owner's ruling
 *   — not the full table; the full-width sortable table stays one
 *   toggle away, because the ruling replaced only the default).
 */
import { computed, nextTick, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, ApiError } from '@/api/client'
import type { Mute } from '@/api/types'
import { failText } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { useToastStore } from '@/stores/toast'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import DefectView from '@/components/defects/DefectView.vue'
import DefectsOverview from '@/components/defects/overview/DefectsOverview.vue'
import KeyboardHelp from '@/components/defects/KeyboardHelp.vue'
import {
  matchesChips,
  matchesQuick,
  matchesTitleChains,
  queueConfirmNeedsStrip,
  rowSearchText,
  rowSelectable,
  sortValueOf,
  buildUnifiedRows,
  suggestionTitle,
  titleOnlyChains,
  type RegistryChip,
  type UnifiedRow,
} from '@/components/defects/registryRows'
import {
  SPARK_RUNS,
  TIMELINE_IDS_CAP,
  type DefectTimelines,
} from '@/components/defects/overview/defectOverview'
import {
  effectivePattern,
  generatePatterns,
  mergePatterns,
  type DraftPatternState,
  type SignatureDefect,
  type SignaturePattern,
  type SignatureSuggestion,
} from '@/components/defects/signature'
import { useDefectsRoute } from '@/composables/useDefectsRoute'
import { useSplitWidth } from '@/composables/useSplitWidth'
import { useZen } from '@/composables/useZen'
import { useLiveList } from '@/composables/useLiveList'
import { useLiveStore } from '@/stores/live'
import { listCustomPatterns, listPluginRuleOptIns } from '@/components/defects/customPatterns'
import { withFlags, flagValue } from '@/lib/chromeFlags'
import { DEFERRED_ACTION_KEY, useDeferredAction } from '@/composables/useDeferredAction'
import { installDefectsKeys } from '@/components/defects/keymap'
import { useRegistryBulk } from '@/composables/useRegistryBulk'

/** module scope: the mount counter the no-remount proof reads
 *  (§7.6's real-surface proof, ds-defects-zen) — a remount would
 *  re-run onMounted and bump it; staying put keeps it */
let mountTotal = 0

const toast = useToastStore()
const router = useRouter()
const route = useRoute()
const zen = useZen()
const { projectParams } = useSpaceNav()

const {
  project,
  chips,
  filter,
  cat,
  match,
  sortKey,
  sortDir,
  s: selectedSuggestionId,
  m: selectedMuteId,
  defectId: selectedDefectId,
  selectionId,
  full,
  setFull,
  setChips,
  toggleChip,
  setFilter,
  setCat,
  setMatchOverride,
  toggleSort,
  groupBy,
  setGroupBy,
  openDefect,
  openSideRow,
  closeDetail,
} = useDefectsRoute()

// ONE T1 engine per view (§1.2): provided down; a second T1 anywhere
// flushes the first; route leave and pagehide flush it out.
const deferred = useDeferredAction()
deferred.install()
provide(DEFERRED_ACTION_KEY, deferred)

// --- the tier (Block 0 §2.1, R6; add-ui-page-anatomy R-U1): compact
//     AND narrow (everything below 1024) adopt the SHEET for the
//     registry's master-detail: the list is the page, a selection
//     pushes the detail as the full-screen DetailSheet (§2.4 defects
//     row: "the list is the page, /defects/:id is the sheet"). The
//     narrow tier's landed one-column STACK of the DETAIL is retired
//     (the Opus sweep's m10 scroll-into-view went with it: the sheet
//     brings itself into view; the list never scrolls); the stacked
//     OVERVIEW with nothing selected stays, as at compact. WIDE keeps
//     the split -------------------------------------------------------------
const { compact, narrow } = useViewport()
/** the tiers below wide: the sheet posture's */
const belowWide = computed(() => compact.value || narrow.value)

/** a first load has settled, answered or not: later loads are refreshes,
 *  which swap data in place (unmounting the panes would also kill toast
 *  actions that hand work back to mounted components, e.g. the split
 *  flow's Review jump) */
const loadedOnce = ref(false)
/** the project whose registry reads have answered ('' = none yet). Until
 *  they have for THIS project, no number, no chip count and no sentence
 *  stands (openspec fix-loading-states, R1): a project switch keeps the
 *  view, and the former project's rows are not this one's answer.
 *  `loadedOnce` is not it: a failed load settles that one too */
const answeredFor = ref('')
const answered = computed(() => answeredFor.value === project.value)
/** the load error, kept as THROWN (an ApiError carries its status): an
 *  outage never reads as an empty registry (ux-overhaul #6 — the four feeds
 *  used to .catch to empty envelopes, so a dead server showed "Nothing here
 *  yet"), and the error state's copy is derived BY FAILURE KIND (`errorCopy`,
 *  the landed table through `useErrorCopy` — fix-error-copy-by-kind-everywhere) */
const { failure: error, copy: errorCopy } = useErrorCopy('Defects unavailable')
/** the address names a suggestion or a mute, and the list that alone could
 *  name its row failed before it ever answered (openspec fix-loading-states,
 *  R1): nothing is said of the pick, and the list's error is the page's one */
const pickUnread = computed(
  () => !answered.value && !!error.value && !!(selectedSuggestionId.value || selectedMuteId.value),
)

/** the sheet posture: open exactly when the URL says a row is
 *  selected (the §2.3 URL law — the existing push/replace grammar in
 *  useDefectsRoute already carries it: opening PUSHES, hardware Back
 *  closes with zero new state). It yields to the list's error over a pick
 *  that list alone could name: the sheet would cover its Retry */
const compactSheet = computed(() => belowWide.value && !!selectionId.value && !pickUnread.value)
/** a FILTER-parse 400 (the server is the parser of record): shown
 *  INLINE in the filter bar (the TorFilter error line every filter
 *  surface carries), never as the whole-view TorErrorState — the triager
 *  sees the rejection next to the filter they typed and edits it */
const filterError = ref('')
const acting = ref('') // id of the in-flight action (disables its controls)

// --- the registry's anatomy (R2/D1): overview default, table behind a
//     toggle; a selection always forces the list|detail split ----------

/** 'list' | 'table' for the UNSELECTED registry; the default is the
 *  split with the OVERVIEW (owner ruling) — the full-width sortable
 *  table is the explicit alternative, never the landing */
const view = ref<'list' | 'table'>('list')

/** split = list|detail (any row kind is open) or list|overview (nothing
 *  is selected, table not toggled). The table view spans full width,
 *  but a selection from it drops back into the split with the list
 *  anatomy */
const splitLayout = computed(() => view.value === 'list' || !!selectionId.value)
/** DETAIL V2 F2: the in-place FULL width (?full=1 — the list hides, the
 *  shell stays, the view takes the whole content area; Q1). At COMPACT
 *  the sheet IS the full-screen detail (§2.4 reduces: the width toggle
 *  is a wide/narrow capability), so the full layout never engages there
 *  — the list stays the page */
/** the zen reader (S4, §7.4's table): `?zen=1` — and the legacy
 *  `?nav=0` on defect-detail folds in as the read-in-place alias
 *  (chromeOf owns the table; the old private nav reader is retired).
 *  THE STANDALONE DEFECT is zen + ?full=1: chrome-free through the
 *  shell's `.is-zen` — and the width comes from the WIDTH KEY alone
 *  (the S4 fix round's ruling, §7.6's "remembers state"): zen never
 *  carries width, so entering it keeps the split exactly as it was
 *  and opening a row in zen keeps the registry list on screen */
const standalone = computed(() => zen.active.value)
/** the legacy alias's width, read ONLY on defect-detail (the S4 fix
 *  round's ruling): a bare `?nav=0` — the bookmark spelling without
 *  `&full=1` — still opens the standalone detail at full width, but
 *  only on the route where the alias is legal; the registry never
 *  lets a query alias flatten the split (zen and the width key are
 *  separate facts) */
const legacyNavFull = computed(() => route.name === 'defect-detail' && route.query.nav === '0')
/** It yields to the list's error over a pick that list alone could name
 *  (pickUnread), as the sheet does. */
const fullLayout = computed(
  () => !!selectionId.value && (full.value || legacyNavFull.value) && !belowWide.value && !pickUnread.value,
)
/** the lane's anatomy: a selection forces the two-line rows (the table
 *  cannot live in a 240px pane), and the table is OFFERED from 1024 up
 *  only (openspec unify-defects-runs-anatomy, D19): below that the lane
 *  reads list whatever the view was (a table that sideways-scrolls, or
 *  one that becomes the list the pane already shows, is no alternative) */
const laneView = computed<'list' | 'table'>(() =>
  selectionId.value || belowWide.value ? 'list' : view.value,
)

// --- the unified registry's data (U1) ----------------------------------------------

/** Open fetches state=open; Closed fetches the server's closed set
 *  (state=closed — fixed|verified|invalid), each with its own page:
 *  badges read page.total (server truth), so >60-closed projects show
 *  the honest count over an honestly-paged table. Queue and mutes ride
 *  their own envelopes (the retired lanes' sources, unchanged). */
const openRows = ref<SignatureDefect[]>([])
const closedRows = ref<SignatureDefect[]>([])
let filterTimer: ReturnType<typeof setTimeout> | null = null

const selectedIds = ref<Set<string>>(new Set())

/** the queue's open fingerprint suggestions: the PatternEditor's absorb
 *  (broaden) preview feed AND the registry's queue rows */
const queue = ref<SignatureSuggestion[]>([])
const mutes = ref<Mute[]>([])

/** the badge numbers (U3: one source — the envelopes' page.total, the
 *  same refs the overview's stat strip reads) */
const openTotal = ref(0)
const closedTotal = ref(0)
const queueTotal = ref(0)
/** the dismissed feed (the Dismissed chip's rows; state=dismissed) */
const dismissedQueue = ref<SignatureSuggestion[]>([])
const dismissedTotal = ref(0)
const mutesTotal = ref(0)

/** the pre-merged pattern handed to the target's PatternEditor by a
 *  Broaden-pattern toast (§1.3 #2); consumed on open */
const patternPrefill = ref<SignaturePattern | null>(null)

/** U2: a row-level tiered verb arms the strip in the detail it opens */
const armStrip = ref<'confirm' | null>(null)

// --- the confirm-carried pattern (add-confirm-with-pattern) ---------
// The draft editor's live answer, owned HERE (not in DefectView) so
// every confirm path for the suggestion reads it: the row verb, the
// `c` key, the detail strip, the compact sheet. Id-scoped — a stale
// draft from another suggestion never rides.
const confirmDraft = ref<DraftPatternState | null>(null)

function onDraftChange(st: DraftPatternState) {
  confirmDraft.value = st
}

/** what a confirm for THIS suggestion would carry (null = no edit) */
function carriedPattern(s: SignatureSuggestion): SignaturePattern | null {
  const st = confirmDraft.value
  if (!st || st.suggestionId !== s.id || st.invalid || !st.pattern) return null
  return st.pattern
}

function clearDraftFor(s: SignatureSuggestion) {
  if (confirmDraft.value?.suggestionId === s.id) confirmDraft.value = null
}

// ── THE LIVE LIST (S4, §8.5): declared before the computed chain —
// the rows mask reads heldIds and computeds evaluate during setup
const liveList = useLiveList<UnifiedRow>({
  keyOf: (r) => r.id,
  // the default sort (updated desc) is newest-first; any other order
  // holds arrivals — they would land mid-list, far from the anchor
  newestFirst: () => sortKey.value === 'updated' && sortDir.value === 'desc',
})
const heldIds = computed(() => new Set(liveList.pending.value.map((r) => r.id)))

/** every loaded row, one array (the merged registry's universe) */
const allRows = computed(() =>
  buildUnifiedRows([...openRows.value, ...closedRows.value], [...queue.value, ...dismissedQueue.value], mutes.value),
)

/** the structured filter's pass (fix-defects-surfaces task 2;
 *  add-ui-page-anatomy task 2.B, the opus review of record, item 1):
 *  the filter speaks the DEFECT grammar: the server narrows the defect
 *  feeds (?filter= rides them). A suggestion or a mute is not a defect
 *  and cannot match the grammar, so under a filter holding a term on
 *  any field other than `title` those kinds leave the list. But the one
 *  bar's words ARE `title~=` terms (the rawGrammar maps each bare word
 *  to its own chip before the commit), and the owner asked for BOTH:
 *  "We need both, search and filter". So while EVERY term of the filter
 *  is a `title~=` term the client text pass stays over the suggestions
 *  and the mutes, each term's value its own word (rowSearchText: a
 *  suggestion by message, trace and case, a mute by case and reason).
 *  The pass reads the committed chips' fields, never the raw text. */
const filterRows = computed(() => {
  const titleChains = titleOnlyChains(filter.value)
  if (titleChains === null) return allRows.value.filter((r) => r.kind === 'defect')
  if (!titleChains.length) return allRows.value
  return allRows.value.filter(
    (r) => r.kind === 'defect' || matchesTitleChains(rowSearchText(r), titleChains),
  )
})

/** the quick-filtered pass (R6): Category ▾ and Override narrow the
 *  loaded rows exactly like the filter — the badges and the list must
 *  agree on what is shown */
const quickRows = computed(() => {
  const quick = { cat: cat.value, override: match.value === 'override' }
  if (!quick.cat && !quick.override) return filterRows.value
  return filterRows.value.filter((r) => matchesQuick(r, quick))
})

/** the merged list, chip-filtered, quick-filtered (R6: Category ▾ ·
 *  Override, both URL state) and sorted by the menu (U1: the three
 *  lanes' content in ONE list ordered by the sort menu) */
const rows = computed(() => {
  // A REFUSED FILTER HAS NO LIST (openspec simplify-defects-list, R4):
  // none, not hidden, so no key and no pager step reaches an old row
  if (filterError.value) return []
  const filtered = quickRows.value.filter((r) => matchesChips(r, chips.value))
  const dir = sortDir.value === 'asc' ? 1 : -1
  const sorted = [...filtered].sort((a, b) => {
    const va = sortValueOf(a, sortKey.value)
    const vb = sortValueOf(b, sortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
  // THE LIVE MASK (§8.5 row 2): rows held by the new-items pill stay
  // out of the rendered list until the user reveals them — a held row
  // never shifts anything under the user
  return heldIds.value.size ? sorted.filter((r) => !heldIds.value.has(r.id)) : sorted
})

// --- the chip counts (U3 + the owner round 2026-11-10, item 4): whole-set, always --------
//
// Every badge reads the envelopes' WHOLE-SET totals (fetched without
// the filter) — one source, honest past the fetch caps, and it never
// narrows: the counts do not change when another chip, the filter,
// Category or Override activates. A chip disables only at whole-set
// zero; a nonzero chip stays clickable under any filter (a
// composition that selects zero rows renders the list's honest empty
// state instead, e.g. Muted+Closed).

const chipCounts = computed<Record<RegistryChip, number>>(() => ({
  open: openTotal.value,
  closed: closedTotal.value,
  queue: queueTotal.value,
  dismissed: dismissedTotal.value,
  muted: mutesTotal.value,
}))

const totalCount = computed(
  () => openTotal.value + closedTotal.value + queueTotal.value + dismissedTotal.value + mutesTotal.value,
)

/** THE WALK (openspec unify-defects-runs-anatomy, D18): each source
 *  whose page.total exceeds the rows it fetched is walked on `offset`,
 *  one request per source in flight, under a token per load (a newer
 *  load drops the older walk's pages). The pages STAGE behind the
 *  count line ("loading N of M": N the rows fetched, M the sum of the
 *  five ROW feeds' totals) and the rows on screen do not move; at the
 *  settle the staged rows land in the list, which takes its sort once
 *  (the merge of five client-sorted sources makes a page-at-a-time
 *  landing a shuffle under the reader). The page size is this view's,
 *  inside the server's ceiling (pageOpts caps a page at 200). */
const WALK_PAGE = 200
const walking = ref(false)
const walkFetched = ref(0)
const walkTotal = ref(0)
/** a source's walk ended short (a failed page, a dead end): one note
 *  under the list names it, with Retry */
const walkFailed = ref(false)
const walk = computed(() => (walking.value ? { fetched: walkFetched.value, total: walkTotal.value } : null))
/** a token per load: a new load (a filter, a refresh, an unmount)
 *  drops the last */
let loadSeq = 0
/** the inputs the last load ran with: the same inputs make a REFRESH
 *  (the rendered rows hold until the walk settles and swap once, never
 *  clobbering a walked list back to its first pages), a change an INPUT
 *  CHANGE (the first pages paint at once) */
let lastInputs: string | null = null
/** a live true-up that arrived while a walk owned the list re-arms and
 *  lands right after the walk (the reference's law) */
let liveRearm = false
/** a load in flight, its first pages or its walk: the token is the
 *  load's own drop signal, so a live frame that fires meanwhile must
 *  take none (the code review's F1: a frame mid-walk bumped the token,
 *  the walk died before its landing and the count line read "loading"
 *  for good; the same frame over the FIRST pages' fetch killed the first
 *  load and left the skeleton up). The frame re-arms and lands after */
let loadInFlight = false
/** did a walk ever fetch past the first pages for the current inputs?
 *  Then a live true-up MERGES page one into the walked list instead of
 *  replacing the feeds (which would throw the walked tail away) */
let walkedHere = false
/** the rows staged behind the first pages while a walk runs: the open
 *  detail keeps its subject when the URL names a row past page one */
const staged = ref<Feeds | null>(null)

type Page<T> = { data: T[] | null; page?: { total?: number } }
interface Feeds {
  queue: SignatureSuggestion[]
  dismissedQueue: SignatureSuggestion[]
  openRows: SignatureDefect[]
  closedRows: SignatureDefect[]
  mutes: Mute[]
}
const feedsOf = (env: [Page<SignatureSuggestion>, Page<SignatureSuggestion>, Page<SignatureDefect>, Page<SignatureDefect>, Page<Mute>]): Feeds => ({
  queue: [...(env[0].data ?? [])],
  dismissedQueue: [...(env[1].data ?? [])],
  openRows: [...(env[2].data ?? [])],
  closedRows: [...(env[3].data ?? [])],
  mutes: [...(env[4].data ?? [])],
})
const rowsOfFeed = (f: Feeds) => [f.queue, f.dismissedQueue, f.openRows, f.closedRows, f.mutes] as const
const feedTotal = (env: { data: unknown[] | null; page?: { total?: number } }, rows: unknown[]): number =>
  Math.max(env.page?.total ?? rows.length, rows.length)
const idOf = (r: { id: string }) => r.id

/** the inputs a load reads (the project, the structured filter); chips,
 *  Category and Override are client passes and load nothing */
const inputsOf = () => `${project.value}\u0000${filter.value}`

/** were the rows on screen read under a term (openspec
 *  fix-reader-visible-defects, R7)? Set where rows are painted, so it
 *  outlives the term until a read without one has painted */
const paintedUnderTerm = ref(false)
/** the Overview is narrowed: the bar holds a term, or its rows were read
 *  under one. It then claims no more of them than that they match */
const narrowed = computed(() => !!filter.value.trim() || paintedUnderTerm.value)

/** one source's walk: from its first page, pull the rest on `offset`
 *  into the local array. A page that fails, an empty page or a page
 *  adding no new row ends the walk (it must never spin); the caller
 *  lands what was fetched and hears whether the walk ended short */
async function walkSource<T extends { id: string }>(
  path: string,
  params: Record<string, string | number | undefined>,
  local: T[],
  total: number,
  mySeq: number,
): Promise<{ failed: boolean }> {
  let failed = false
  try {
    while (local.length < total && mySeq === loadSeq) {
      const env = await api<Page<T>>(path, { params: { ...params, offset: local.length, limit: WALK_PAGE } })
      if (mySeq !== loadSeq) return { failed }
      const page = env.data ?? []
      const known = new Set(local.map(idOf))
      let added = 0
      for (const r of page) {
        if (!known.has(r.id)) {
          known.add(r.id)
          local.push(r)
          added++
        }
      }
      walkFetched.value += added
      if (!added) break // an empty page, a dead cursor, a repeating page
    }
  } catch {
    failed = true
  }
  return { failed }
}

/** the page-note truth (first N of total, per source) */
const pageTotals = computed(() => ({
  open: openTotal.value,
  closed: closedTotal.value,
  queue: queueTotal.value,
  dismissed: dismissedTotal.value,
  muted: mutesTotal.value,
  shownOpen: openRows.value.length,
  shownClosed: closedRows.value.length,
  shownQueue: queue.value.length,
  shownMuted: mutes.value.length,
}))

function onChipToggle(c: RegistryChip) {
  toggleChip(c)
}
function onChipClear() {
  setChips(new Set())
}

/** THE OVERVIEW'S COMPACT SHEET (openspec unify-defects-runs-anatomy,
 *  M8): below 1024 the Overview is a verb's sheet over the list, never a
 *  block stacked under it (the Workspace law: "the right pane is a sheet
 *  below 1024, never a stack"). A view-state layer: the URL is
 *  unchanged, hardware Back closes it through the layer stack */
const overviewOpen = ref(false)
watch(belowWide, (below) => {
  if (!below) overviewOpen.value = false
})

/** the pane head's Overview verb: below 1024 it opens the sheet; from
 *  1024 up it clears the selection and reads the list anatomy, so the
 *  right pane shows the Overview whatever the view was */
function onOverview() {
  if (belowWide.value) {
    overviewOpen.value = true
    return
  }
  view.value = 'list'
  if (selectionId.value) closeDetail()
}

/** the overview's stat strip (U3): a number opens the list it counts —
 *  the chip selects the rows, the table shows them full-width from 1024
 *  up (every number's click target stays literal); in the compact sheet
 *  it sets its chip and closes (the table is not offered below 1024) */
function onOverviewFilter(c: RegistryChip) {
  setChips(new Set([c]))
  view.value = belowWide.value ? 'list' : 'table'
  overviewOpen.value = false
}

/** a latest row in the compact Overview sheet opens that defect's own
 *  sheet: the Overview's sheet steps aside first (one layer at a time) */
function onOverviewOpenDefect(id: string) {
  overviewOpen.value = false
  openDefect(id)
}

function toggleRow(row: UnifiedRow, on: boolean) {
  const next = new Set(selectedIds.value)
  if (on) next.add(row.id)
  else next.delete(row.id)
  selectedIds.value = next
}

/** the shown rows a selection may hold (openspec
 *  simplify-defects-list, R3): select all, its checked state and the
 *  pruning read them, never the mutes or the dismissed suggestions */
const selectableRows = computed(() => rows.value.filter(rowSelectable))
const allShownSelected = computed(
  () => selectableRows.value.length > 0 && selectableRows.value.every((r) => selectedIds.value.has(r.id)),
)

/** a row the chips or the filter hide leaves the selection, and so does one no
 *  bulk verb takes any more (a suggestion somebody else dismissed): the
 *  bulk bar and every bulk call act on exactly the rows the triager can
 *  see and act on */
watch(rows, (shown) => {
  // while a walk stages its pages the first pages are not the settled
  // list: the selection is pruned at the landing (settle), never here
  if (!selectedIds.value.size || walking.value) return
  const visible = new Set(shown.filter(rowSelectable).map((r) => r.id))
  const kept = [...selectedIds.value].filter((id) => visible.has(id))
  if (kept.length !== selectedIds.value.size) selectedIds.value = new Set(kept)
})

function toggleAll(on: boolean) {
  selectedIds.value = on ? new Set(selectableRows.value.map((r) => r.id)) : new Set()
}

// --- the batched timeline feed (S0): defect rows' sparklines + the overview --

const timelines = ref<DefectTimelines>({})
/** the ids the read behind `timelines` asked for, set with its answer and
 *  never before it (openspec fix-false-claims-rest, R2): the defects the
 *  Overview's bars were read for, which its caption counts */
const timelineIds = ref<string[]>([])
let timelineSeq = 0

async function loadTimelines() {
  const ids = rows.value
    .filter((r) => r.kind === 'defect')
    .map((r) => r.id)
    .slice(0, TIMELINE_IDS_CAP)
  const seq = ++timelineSeq
  if (!ids.length) {
    timelines.value = {}
    timelineIds.value = []
    return
  }
  try {
    const res = await api<{ data: DefectTimelines }>(
      `/api/v1/projects/${project.value}/defects/timeline`,
      { params: { ids: ids.join(','), runs: String(SPARK_RUNS) } },
    )
    if (seq !== timelineSeq) return
    timelines.value = res.data ?? {}
    timelineIds.value = ids
  } catch {
    if (seq !== timelineSeq) return
    timelines.value = {} // sparklines degrade to none
    timelineIds.value = []
  }
}

/** the fed id set, canonically keyed (sorted): a re-sort reorders ids
 *  but rarely changes WHO is fed — the fetch memoizes by SET, so only
 *  a real membership change (chip switch, filter, a >cap reorder)
 *  refires the endpoint, never a bare re-sort. */
const timelineIdKey = computed(() =>
  [...rows.value.filter((r) => r.kind === 'defect').map((r) => r.id).slice(0, TIMELINE_IDS_CAP)].sort().join(','),
)
watch(timelineIdKey, () => void loadTimelines())

// --- Custom patterns' first read (openspec simplify-defects-list, R6) ----------------

/** the section asks when the lane mounts, and the lane mounts with the
 *  page's first frame (openspec fix-loading-states, R2): its first read
 *  starts during this setup, before that mount, or it would be asked
 *  twice. Taken once; a later mount reads afresh */
let patternsRead: {
  project: string
  list: ReturnType<typeof listCustomPatterns>
  optins: ReturnType<typeof listPluginRuleOptIns>
} | null = null
function readPatterns() {
  const p = project.value
  const list = listCustomPatterns(p)
  const optins = listPluginRuleOptIns(p)
  // the section reads the outcomes; a read it never takes fails quietly
  list.catch(() => {})
  optins.catch(() => {})
  patternsRead = { project: p, list, optins }
}
function takePatternsRead() {
  const read = patternsRead
  patternsRead = null
  return read
}
readPatterns()

// --- the fetch (the four sources, one load) -----------------------------------------

/** the selection-survival filters, ONCE, on the settled list at the
 *  landing (never on the first pages: a row past page one is still
 *  coming), and the live classify with them */
function settle(prevRows: UnifiedRow[] | null) {
  // selection survives reloads only for rows still loaded and selectable
  const shown = new Set(allRows.value.filter(rowSelectable).map((r) => r.id))
  selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
  if (
    selectedSuggestionId.value &&
    ![...queue.value, ...dismissedQueue.value].some((sg) => sg.id === selectedSuggestionId.value)
  )
    selectedSuggestionId.value = ''
  if (selectedMuteId.value && !mutes.value.some((mu) => mu.id === selectedMuteId.value))
    selectedMuteId.value = ''
  // DEFECT DEEP LINKS NEVER DIE ON PAGE CAPS (overhaul-test-detail,
  // the owner's report: "The defect links do not work"): the report's
  // Defects tab links to /defects/{id}, and this clear used to drop
  // any defect not among the feed's first 30 open / 60 closed rows —
  // on registries past those pages the link landed on the bare
  // registry with the URL still naming the defect (a URL/pane
  // mismatch, the exact trap the route watcher's own review fix
  // warns about). The URL is the truth: a defect id the route names
  // stays open (the detail fetches by id on its own); the registry's
  // own rows keep their live filtering untouched. The side channels
  // (?s=/?m=) keep their visibility clear — they are registry-local
  // selections, never deep-link subjects.
  if (selectedDefectId.value && route.name !== 'defect-detail' && !filterError.value) {
    const known = [...openRows.value, ...closedRows.value].some((d) => d.id === selectedDefectId.value)
    if (!known) selectedDefectId.value = ''
  }
  // THE LIVE CLASSIFY (§8.5 rows 1–2): only a refresh over an
  // already-rendered list classifies — the first load renders
  // everything (nothing is "new" to an empty list); useLiveList
  // decides where the user is: at top of a newest-first list with
  // the pointer clear, arrivals land (the row's flash); otherwise
  // the pill holds them (the mask keeps them out of `rows`)
  if (prevRows && prevRows.length) liveList.classify(rows.value, prevRows)
}

/** `load(true)` is the MANUAL REFRESH (Q2): the walk in its refresh
 *  posture, and the live classify at the landing (an arrival lands in
 *  place only at the top of the list with the pointer clear, otherwise
 *  it waits at TorNewItemsPill). The SSE true-up is `trueUp`, never this */
async function load(live = false) {
  const mySeq = ++loadSeq
  loadInFlight = true
  const inputs = inputsOf()
  // the project this load asks for: the one its answer answers for
  const askedProject = project.value
  // A REFRESH (over unchanged inputs: the manual verb, a mutation's
  // settle, Retry) holds the RENDERED rows until the walk settles and
  // swaps once; an INPUT CHANGE (the first load, the structured filter)
  // paints the first pages at once
  const isRefresh = loadedOnce.value && inputs === lastInputs
  // THE LIVE CLASSIFY SNAPSHOT (§8.5 + the S4 fix round): taken ONLY
  // for LIVE-source loads (the manual refresh — the SSE true-up merges
  // in liveLoad); a reload the USER caused (a filter, a scope switch, a
  // confirm's refetch) renders everything it matched — the
  // pill must never hold rows the user's own action produced
  const prevRows = live && loadedOnce.value ? rows.value.slice() : null
  error.value = null
  // THE REFUSAL STANDS UNTIL THE NEXT READ HAS ANSWERED (R4):
  // filterError is not cleared here
  walking.value = false
  walkFailed.value = false
  // the filter this load asks under, and the server's refusal of it
  const asked = filter.value
  let refusal: ApiError | null = null
  /** a filtered read: the filter's own 400 is its verdict, not the
   *  page's error, and the reads that carry no filter stand (R5) */
  const refusable = (read: Promise<Page<SignatureDefect>>) =>
    read.catch((err: unknown) => {
      if (!asked || !(err instanceof ApiError) || err.status !== 400) throw err
      refusal = err
      return { data: [], page: { limit: 0, offset: 0, total: 0 } } as Page<SignatureDefect>
    })
  try {
    // NO other swallow: any of the sources failing surfaces as the
    // load error (TorErrorState + Retry), never as an empty list. The
    // open/closed totals ride UNFILTERED count fetches (limit 1): the
    // chip badges are whole-set numbers that never narrow with the
    // filter (the owner round 2026-11-10, item 4) — the row feeds
    // carry it so the list narrows server-side.
    const first = await Promise.all([
      api<Page<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25 },
      }),
      // the sticky dismiss's way back (fix-suggestion-lifecycle S3):
      // the dismissed rows ride their own feed; the Dismissed chip
      // selects them, their quiet counters render on the row, the
      // reopen verb sits one click away in the detail
      api<Page<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25, state: 'dismissed' },
      }),
      refusable(api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 30, state: 'open', ...(filter.value ? { filter: filter.value } : {}) },
      })),
      refusable(api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 60, state: 'closed', ...(filter.value ? { filter: filter.value } : {}) },
      })),
      api<Page<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { limit: 10 },
      }),
      api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 1, state: 'open' },
      }),
      api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 1, state: 'closed' },
      }),
      api<Page<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 1, state: 'dismissed' },
      }),
    ])
    if (mySeq !== loadSeq) return
    // the read has answered: the refusal it brought, or none. A refused
    // load is an input change to the next one: nothing is held over it
    const refused = refusal as ApiError | null
    lastInputs = refused ? '' : inputs
    filterError.value = refused ? (refused.guidance ? `${refused.message} ${refused.guidance}` : refused.message) : ''
    if (refused) selectedIds.value = new Set()
    // Go marshals a nil slice as JSON null — a feed that comes back
    // `data: null` (the owner's other instance hit exactly this on the
    // defects page: "Cannot read properties of null (reading 'map')").
    // Every feed lands through the empty-array floor; the page renders
    // the honest empty state instead of crashing.
    const [q, dismissedQ, open, closed, m, openAll, closedAll, dismissedAll] = first
    const local = feedsOf([q, dismissedQ, open, closed, m])
    const totals = [feedTotal(q, local.queue), feedTotal(dismissedQ, local.dismissedQueue), feedTotal(open, local.openRows), feedTotal(closed, local.closedRows), feedTotal(m, local.mutes)]
    // the feed pairs, UN-swapped (fix-defects-surfaces-2, caught live by
    // the chips-law spec): the ROWS ride the filtered row feeds (the
    // list narrows server-side); the BADGES ride the UNFILTERED count
    // fetches (whole-set numbers that never move with the filter — the
    // owner round 2026-11-10 item 4). The landed swap was masked by
    // mocks that answer count fetches with the full set.
    queueTotal.value = q.page?.total ?? local.queue.length
    dismissedTotal.value = dismissedAll.page?.total ?? (dismissedAll.data ?? []).length
    mutesTotal.value = m.page?.total ?? local.mutes.length
    openTotal.value = openAll.page?.total ?? (openAll.data ?? []).length
    closedTotal.value = closedAll.page?.total ?? (closedAll.data ?? []).length
    walkFetched.value = rowsOfFeed(local).reduce((n, r) => n + r.length, 0)
    walkTotal.value = totals.reduce((a, b) => a + b, 0)
    staged.value = local
    // the placeholder gives way to the first pages: the walk runs behind a
    // rendered registry, never behind a loading state
    loadedOnce.value = true
    answeredFor.value = askedProject
    // Custom patterns' early read is for the lane this answer mounts: a lane
    // that does not mount now (full width) reads afresh when it does (R6)
    void nextTick(() => {
      patternsRead = null
    })
    // each paint hands the refs FRESH arrays: the staged pages are
    // pushed into the raw local arrays, which a ref's reactive proxy
    // would never see (and the same reference assigned twice never
    // triggers), so a copy per paint is what makes the landing render
    const paint = () => {
      queue.value = [...local.queue]
      dismissedQueue.value = [...local.dismissedQueue]
      openRows.value = [...local.openRows]
      closedRows.value = [...local.closedRows]
      mutes.value = [...local.mutes]
      paintedUnderTerm.value = !!asked.trim()
    }
    const needsWalk = walkFetched.value < walkTotal.value
    walkedHere = needsWalk
    // AN INPUT CHANGE (and the first load) paints the first pages at
    // once; A REFRESH (the manual verb, a mutation's settle, Retry over
    // unchanged inputs) holds the RENDERED rows until the walk settles
    if (!isRefresh || refused) paint()
    if (needsWalk) {
      walking.value = true
      const defectsParams = (state: string, limit: number) => ({
        limit,
        state,
        ...(filter.value ? { filter: filter.value } : {}),
      })
      const outcome = await Promise.all([
        walkSource(`/api/v1/projects/${project.value}/triage/queue`, { limit: 25 }, local.queue, totals[0]!, mySeq),
        walkSource(`/api/v1/projects/${project.value}/triage/queue`, { limit: 25, state: 'dismissed' }, local.dismissedQueue, totals[1]!, mySeq),
        walkSource(`/api/v1/projects/${project.value}/defects`, defectsParams('open', 30), local.openRows, totals[2]!, mySeq),
        walkSource(`/api/v1/projects/${project.value}/defects`, defectsParams('closed', 60), local.closedRows, totals[3]!, mySeq),
        walkSource(`/api/v1/projects/${project.value}/mutes`, { limit: 10 }, local.mutes, totals[4]!, mySeq),
      ])
      if (mySeq !== loadSeq) return
      // the walk ended short somewhere (a failed page, a dead end): land
      // what was fetched and say so under the list, with Retry
      walkFailed.value = outcome.some((o, i) => o.failed || rowsOfFeed(local)[i]!.length < totals[i]!)
    }
    if (mySeq !== loadSeq) return
    // THE LANDING: one swap; the list takes its sort once (the computed)
    paint()
    walking.value = false
    staged.value = null
    settle(prevRows)
  } catch (err) {
    if (mySeq !== loadSeq) return
    // the filter's own 400 never lands here (`refusable`): it is inline
    // in the bar and the view stays up. Everything else is the
    // page's one TorErrorState, where the rows would stand
    filterError.value = ''
    error.value = err
  } finally {
    if (mySeq === loadSeq) {
      loadInFlight = false
      loadedOnce.value = true
      // a live true-up that arrived while this walk owned the list
      // lands now (the reference's re-arm)
      if (liveRearm && !error.value) {
        liveRearm = false
        void trueUp()
      }
    }
  }
}

/** THE LIVE TRUE-UP (D18: `scheduleLiveLoad` and `onResume`, through
 *  `trueUp`): the first pages only, never a walk. Where nothing was walked the first pages ARE
 *  the list and the feeds are replaced as today; where a walk fetched
 *  past them the pages MERGE into the walked list through the classify,
 *  as the reference's mergeArrivals does: known ids settle to the fresh
 *  snapshot in the feed the page names, unseen ids are arrivals (they
 *  land at the top of a newest-first list with the pointer clear, or
 *  wait at the pill — the composable decides, and the held ones join
 *  the feeds masked), and a row the page no longer carries stays until
 *  the manual refresh (the full truth-sync). */
async function liveLoad(mySeq: number) {
  // a walk in flight owns the list: the merge re-arms and lands after it
  if (walking.value) {
    liveRearm = true
    return
  }
  const prevRows = rows.value.slice()
  // the filter these pages are asked under
  const asked = filter.value
  try {
    const pages = await Promise.all([
      api<Page<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, { params: { limit: 25 } }),
      api<Page<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, { params: { limit: 25, state: 'dismissed' } }),
      api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 30, state: 'open', ...(asked ? { filter: asked } : {}) },
      }),
      api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 60, state: 'closed', ...(asked ? { filter: asked } : {}) },
      }),
      api<Page<Mute>>(`/api/v1/projects/${project.value}/mutes`, { params: { limit: 10 } }),
      api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, { params: { limit: 1, state: 'open' } }),
      api<Page<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, { params: { limit: 1, state: 'closed' } }),
      api<Page<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, { params: { limit: 1, state: 'dismissed' } }),
    ])
    if (mySeq !== loadSeq) return
    const fresh = feedsOf([pages[0], pages[1], pages[2], pages[3], pages[4]])
    // the badges follow the count fetches (whole-set, as ever)
    dismissedTotal.value = pages[7].page?.total ?? (pages[7].data ?? []).length
    mutesTotal.value = pages[4].page?.total ?? fresh.mutes.length
    openTotal.value = pages[5].page?.total ?? (pages[5].data ?? []).length
    closedTotal.value = pages[6].page?.total ?? (pages[6].data ?? []).length
    queueTotal.value = pages[0].page?.total ?? fresh.queue.length
    if (!walkedHere) {
      // nothing was walked: the first pages are the list (as before)
      queue.value = fresh.queue
      dismissedQueue.value = fresh.dismissedQueue
      openRows.value = fresh.openRows
      closedRows.value = fresh.closedRows
      mutes.value = fresh.mutes
      paintedUnderTerm.value = !!asked.trim()
      settle(prevRows)
      return
    }
    // THE MERGE: one classify over the whole page against the whole
    // list (the land-or-hold verdict is the user's position's)
    const pageRows = buildUnifiedRows([...fresh.openRows, ...fresh.closedRows], [...fresh.queue, ...fresh.dismissedQueue], fresh.mutes)
    liveList.classify(pageRows, allRows.value)
    const freshIds = new Set(pageRows.map((r) => r.id))
    // every fresh row leaves its old place and returns in the feed the
    // page names it (a defect that closed moves feeds); the rest stays
    queue.value = [...queue.value.filter((x) => !freshIds.has(x.id)), ...fresh.queue]
    dismissedQueue.value = [...dismissedQueue.value.filter((x) => !freshIds.has(x.id)), ...fresh.dismissedQueue]
    openRows.value = [...openRows.value.filter((x) => !freshIds.has(x.id)), ...fresh.openRows]
    closedRows.value = [...closedRows.value.filter((x) => !freshIds.has(x.id)), ...fresh.closedRows]
    mutes.value = [...mutes.value.filter((x) => !freshIds.has(x.id)), ...fresh.mutes]
    // merged into the walked list: rows of a former term may stand, so
    // only a full load says they are gone
    if (asked.trim()) paintedUnderTerm.value = true
  } catch {
    /* the debounced next arrival (or the manual refresh) retries; the
       stale-note pattern is the full load's (error.value) */
  }
}

// the structured filter reloads through a debounced lane, so a burst of
// commits asks once
watch(filter, () => {
  if (filterTimer) clearTimeout(filterTimer)
  filterTimer = setTimeout(() => void load(), 300)
})

// --- the row open + primary-verb law (U2) ------------------------------------------

/** open a row's detail: the channel follows the kind (defect push/
 *  replace law; queue/mute the same via openSideRow) */
function onOpenRow(row: UnifiedRow) {
  armStrip.value = null
  if (row.kind === 'defect') openDefect(row.id)
  else if (row.kind === 'queue') openSideRow('s', row.id)
  else openSideRow('m', row.id)
}

/** the row's primary verb: a T0 queue row (one occurrence, no merge)
 *  fires straight from the row; a tiered one opens its detail WITH the
 *  strip armed (the consequence is stated before the verb fires); a
 *  mute demutes immediately (optimistic, the old lane's law) */
function onPrimaryRow(row: UnifiedRow) {
  if (row.kind === 'mute' && row.mute) {
    void liftMute(row.mute)
    return
  }
  if (row.kind === 'queue' && row.suggestion) {
    if (!queueConfirmNeedsStrip(row.suggestion)) {
      void confirmSuggestion(row.suggestion)
      return
    }
    armStrip.value = 'confirm'
    openSideRow('s', row.id)
  }
}

// --- the right pane's pager (A1): prev/next + n / total over the FILTERED
//     list (the merged list — every kind), exactly like the report; ←/→
//     drive it from the pane, [ and ] stay registered for S3's
//     occurrences ------------------------------------------------------

const pagerIndex = computed(() => rows.value.findIndex((r) => r.id === selectionId.value))
/** THE PAGER'S TOTAL (openspec fix-false-facts R9): the rows the filter
 *  and the chips select. While the walk runs and nothing narrows the
 *  list in the browser that is the walk's own total, the count line's
 *  "of M". Where the number cannot be known yet (a chip or a quick filter
 *  over rows still loading; a filter's words, which the suggestion and
 *  mute feeds do not take; a walk that ended short) it is the number
 *  loaded and "+": at least that many */
const pagerTotal = computed(() => {
  if (walking.value) {
    const feedsNarrowed =
      chips.value.size > 0 || !!cat.value || match.value === 'override' || !!filter.value
    if (!feedsNarrowed) return { n: walkTotal.value, more: '' }
    return { n: rows.value.length, more: '+' }
  }
  return { n: rows.value.length, more: walkFailed.value ? '+' : '' }
})
const pagerText = computed(() => {
  // a number that was not read is no number (R5): never "0 defects", before
  // the list has answered either (openspec fix-loading-states, R1)
  if (filterError.value || !answered.value) return ''
  const { n, more } = pagerTotal.value
  const total = `${n.toLocaleString()}${more}`
  return pagerIndex.value >= 0
    ? `${(pagerIndex.value + 1).toLocaleString()} / ${total}`
    : `${total} defect${n === 1 && !more ? '' : 's'}`
})

function goNeighbor(delta: 1 | -1) {
  if (!selectionId.value) return
  const next = rows.value[pagerIndex.value + delta]
  if (next) onOpenRow(next)
}

/** ←/→ inside the right pane walk the filtered list; fields and tab
 *  strips own their arrows (the report's exact posture) */
function onRightKeydown(e: KeyboardEvent) {
  if (!selectionId.value) return
  const t = e.target as HTMLElement | null
  if (t?.closest('input, textarea, select, [contenteditable], [role="tab"], [role="tablist"]')) return
  if (e.key === 'ArrowLeft') {
    goNeighbor(-1)
    e.preventDefault()
  } else if (e.key === 'ArrowRight') {
    goNeighbor(1)
    e.preventDefault()
  }
}

// --- bulk (§1.3): the ONE engine, shared with every registry surface ----
// fix-defect-surfaces-2: the handlers moved VERBATIM into
// useRegistryBulk (the run report's Defects tab mounts the same
// component family and the same logic — one implementation, never a
// fork). This shell supplies its feeds, its selection and its refetch.
const {
  bulkTransition,
  bulkCategory,
  bulkMerge,
  queueMergeMany,
  queueBulk,
  openBulkMute,
  onBulkMuteDone,
  bulkMuteCases,
  bulkMuteLoading,
  selecting,
} = useRegistryBulk({
  project: () => project.value,
  rows: () => rows.value,
  selectedIds,
  acting,
  deferred,
  queue,
  queueTotal,
  refetch: () => void load(),
  openOpenList: () => setChips(new Set(['open'])),
})

// --- queue actions (Q9: the open view transforms in place) --------------------------

/** confirm: whatever the tier, the OPEN view transforms into the
 *  resulting defect in place (?s= REPLACED by /defects/:id, the header
 *  crossfades, the tab is kept, no Open toast — ruling Q9). The
 *  merge tier lands on Test runs with the new occurrence marked and
 *  the Broaden-pattern hand-off still one click away. */
async function confirmSuggestion(s: SignatureSuggestion) {
  // an edit that cannot ride never fires: the strip's verb disables,
  // the row paths land here and refuse with the reason in the open
  const st = confirmDraft.value
  if (st?.suggestionId === s.id && st.invalid) {
    toast.error(
      'The pattern edit cannot ride this confirm: both sides are empty or the server rejects the syntax. Fix it on the Signature tab.',
    )
    return
  }
  const carry = carriedPattern(s)
  acting.value = s.id
  const prev = queue.value
  confirming.value = s
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  const merging = s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
  const creating = s.kind === 'fingerprint' && !merging && !s.defectId
  try {
    const res = await api<{
      data: { suggestionId: string; defectId?: string; attached?: boolean; defect?: SignatureDefect }
    }>(`/api/v1/projects/${project.value}/triage/queue/${s.id}/confirm`, {
      method: 'POST',
      // the pattern rides ONLY the create (the server pins the same
      // law); the merge carries its note as before
      body: merging
        ? { note: 'merged from the triage queue: attach + case link' }
        : carry
          ? { pattern: { message: carry.message, trace: carry.trace } }
          : {},
    })
    const out = res.data
    const title = out.defect?.title ?? suggestionTitle(s).slice(0, 60)
    if (s.kind === 'verify') {
      toast.success('Defect verified: the human decision is recorded')
      if (out.defectId) openDefect(out.defectId) // the view transforms in place
    } else if (merging && out.defectId) {
      // §1.3 #2 after: land on the candidate's Test runs tab, the new
      // occurrence marked; Broaden pattern opens Signature with the
      // pre-merged shape (the prefill is set ON CLICK, never before)
      attachedResultId.value = s.resultId
      openDefect(out.defectId)
      void router.replace({ query: { ...route.query, tab: 'testruns' } })
      const src = s.signature ? generatePatterns(s.signature) : null
      const tgt = out.defect ? effectivePattern(out.defect) : null
      const merged = src && tgt ? mergePatterns(tgt, src) : null
      toast.success(`Attached to "${title}". The fingerprint is untouched.`, {
        label: 'Broaden pattern',
        run: () => {
          if (merged) patternPrefill.value = merged
          if (out.defectId) openDefect(out.defectId)
        },
      })
    } else if (creating) {
      // §1.3 #1 after, Q9: the view IS open — transform it, no Open toast
      openDefect(out.defectId!)
      toast.success(
        `Defect "${title}" created. ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attached.`,
      )
    } else {
      toast.success(`Case linked to "${title}".`)
      if (out.defectId) openDefect(out.defectId)
    }
    clearDraftFor(s) // resolved: the draft rode (or never existed)
    void load() // defects registry grew
  } catch (err) {
    queue.value = prev // rollback
    toast.error(failText(merging ? 'Merge failed' : 'Confirm failed', err))
  } finally {
    confirming.value = null
    acting.value = ''
  }
}

/** the dismiss ask completed inside the detail (fix-suggestion-lifecycle
 *  S3): the ask performed its own POST (mode/until/note); the registry
 *  refetches — the open queue loses the row, the Dismissed chip's
 *  count gains it. */
async function onSuggestionDismissed() {
  toast.info('Suggestion dismissed')
  await load()
}


// --- mutes (the retired lane's lift, promoted to the ruling's Demute) ---------------

async function liftMute(m: Mute) {
  acting.value = m.id
  const prev = mutes.value
  mutes.value = prev.filter((x) => x.id !== m.id) // optimistic
  mutesTotal.value = Math.max(0, mutesTotal.value - 1) // badge follows
  try {
    await api(`/api/v1/projects/${project.value}/mutes/${m.id}`, { method: 'DELETE' })
    toast.success(`Demuted${m.caseName ? `: ${m.caseName}` : ''}. Failures fail verdicts again.`)
  } catch (err) {
    mutes.value = prev // rollback
    mutesTotal.value += 1 // badge rollback
    toast.error(failText('Demute failed', err))
  } finally {
    acting.value = ''
  }
}

// --- the §2.5 keyboard map (ONE owner: keymap.ts) -------------------------------
//
// keymap.ts owns the declarative map AND the dispatcher (the sheet
// renders it, so the two can never drift); this shell installs the
// ONE window listener and wires it. The detail-context keys
// (a/f/v/i/m/e/r/s) are answered by the open DefectView THROUGH this
// handler (its detailKey), never by a listener of its own. The
// g-prefix lane keys retired with the lanes (U1). While any overlay
// is open (help sheet, strips, composer, menus, the load error) the
// map yields: only '?' and Esc stay live, and they close overlays.

const helpOpen = ref(false)
const cursorId = ref('')
const registryLane = ref<InstanceType<typeof RegistryLane> | null>(null)
/** the last row x selected (the Shift+X range anchor) */
let selectAnchor = ''

const cursorIndex = computed(() => {
  const i = rows.value.findIndex((r) => r.id === cursorId.value)
  return i < 0 ? 0 : i
})

function focusRow(i: number) {
  const row = rows.value[i]
  if (!row) return
  cursorId.value = row.id
  // roving focus: the row's open button takes it, so Enter is native;
  // grouping may have reordered the render, so the lane targets by id
  registryLane.value?.focusRow(row.id)
}

function moveCursor(delta: 1 | -1) {
  // THE WALK FOLLOWS THE EYE (openspec unify-defects-runs-look, design 5):
  // j/k step through the rows in the list's own order, from the focused
  // head or the cursor's row, and cross into a closed group, which the
  // focus then opens (refine-shell-and-tables R14); where the list does
  // not know the place the walk is the flat list's
  const to = registryLane.value?.stepRow?.(delta, cursorId.value) ?? null
  if (to !== null) {
    const i = rows.value.findIndex((r) => r.id === to)
    if (i >= 0) focusRow(i)
    return
  }
  const next = Math.min(rows.value.length - 1, Math.max(0, cursorIndex.value + delta))
  focusRow(next)
}

function toggleCursorSelect(range: boolean) {
  const row = rows.value[cursorIndex.value]
  if (!row) return
  if (range && selectAnchor) {
    const a = rows.value.findIndex((r) => r.id === selectAnchor)
    const b = cursorIndex.value
    const [lo, hi] = a < 0 ? [b, b] : a < b ? [a, b] : [b, a]
    const next = new Set(selectedIds.value)
    for (let i = lo; i <= hi; i++) {
      const r = rows.value[i]!
      if (rowSelectable(r)) next.add(r.id)
    }
    selectedIds.value = next
  } else {
    if (rowSelectable(row)) toggleRow(row, !selectedIds.value.has(row.id))
    selectAnchor = row.id
  }
}

/** the overlay guard's shell half: the help sheet, the load error
 *  (the list the registry keys would act on is hidden behind it), the
 *  lane's strips and menus, and the open view's own overlays */
function overlayOpen(): boolean {
  // NOTE (S4): the help sheet no longer rides this guard — it is a
  // MODAL layer now (TorDialog), and the registry itself yields every
  // surface binding under a modal (one owner for that law). Keeping
  // helpOpen here would also hide every gated row from the GENERATED
  // sheet (keyHelp() reads the same `when` gates).
  if (error.value) return true
  if (registryLane.value?.overlayOpen()) return true
  return detailRef.value?.overlayOpen() ?? false
}

/** the DETAIL V2 Esc ladder (F2), one rung per press: the help sheet,
 *  then the lane's open things (its strips and menus), then the open
 *  view's own things (the escClose contract), then full width, then
 *  the detail, and LAST the selection mode (openspec
 *  unify-defects-runs-anatomy, Q5: Esc leaves it after the page's other
 *  rungs, the selection kept) */
function escLadder(): boolean {
  if (helpOpen.value) {
    helpOpen.value = false
    return true
  }
  if (registryLane.value?.escClose()) return true
  if (selectionId.value) {
    if (detailRef.value?.escClose()) return true
    if (full.value) {
      setFull(false)
      return true
    }
    closeDetail()
    return true
  }
  if (selecting.value) {
    selecting.value = false
    return true
  }
  return false
}

/** does the Esc ladder have a rung? (the surface Esc binding's gate —
 *  with none, the press falls through to the registry's global zen
 *  exit, §7.6: Esc reaches zen only at the overview). THE GATE MIRRORS
 *  THE LADDER STEP FOR STEP (the S4 fix round): a gate that claims a
 *  press the ladder cannot answer SWALLOWS Esc — an error banner or
 *  the lane's filter EDITING (neither has a rung) must never block
 *  zen's exit */
function escAvailable(): boolean {
  if (helpOpen.value) return true
  if (registryLane.value?.escAvailable()) return true
  return !!selectionId.value || selecting.value
}

/** the registry keys guard against the COMPACT SHEET themselves: while
 *  the sheet covers the registry the list keys are inert (the list is
 *  hidden under the overlay — j/k would move a cursor nobody can see);
 *  the detail-context letters stay live (the sheet IS the detail) and
 *  Escape is answered by the drawer itself plus the ladder */
function listKeysLive(): boolean {
  return !compactSheet.value
}

// THE ONE KEYMAP, REGISTERED (S4: keymap.ts owns the declarative map;
// ui/keys.ts owns the dispatch — the surface bindings win over the
// global grammar here, yield under a modal layer, and suppress in text
// fields; the install is taken with the view on unmount)
const uninstallKeys = installDefectsKeys({
  moveCursor: (d) => {
    if (!listKeysLive()) return
    moveCursor(d)
  },
  openCursorRow: () => {
    if (!listKeysLive()) return
    const row = rows.value[cursorIndex.value]
    if (row) onOpenRow(row)
  },
  toggleCursorSelect: (range) => {
    if (!listKeysLive()) return
    toggleCursorSelect(range)
  },
  focusSearch: () => {
    if (!listKeysLive()) return
    registryLane.value?.focusSearch()
  },
  confirmCursorRow: () => {
    if (!listKeysLive()) return
    confirmCursorRow()
  },
  undo: () => deferred.undo(),
  toggleHelp: () => (helpOpen.value = !helpOpen.value),
  toggleFull: () => {
    if (selectionId.value) setFull(!full.value)
  },
  escape: escLadder,
  escAvailable,
  detailKey: (ev) => detailRef.value?.detailKey(ev) ?? false,
  detailAccepts: (key) => detailRef.value?.detailAccepts(key) ?? false,
  overlayOpen,
})

/** V3-A (DESIGN-DETAIL-V3 §1.3): `c` confirms the focused SUGGESTION —
 *  a T0 row fires straight from the key; a tiered row opens its
 *  detail with the strip armed (the consequence is always stated
 *  first). Anything else is inert. */
function confirmCursorRow() {
  const row = rows.value[cursorIndex.value]
  if (row?.kind !== 'queue' || !row.suggestion) return
  if (!queueConfirmNeedsStrip(row.suggestion)) {
    void confirmSuggestion(row.suggestion)
    return
  }
  armStrip.value = 'confirm'
  openSideRow('s', row.id)
}

// --- the registry|detail resizable split (R2/R3: the report's law) ------
//
// The shared TorSplitDivider carries interaction + style; the WIDTH
// MODEL is the shared useSplitWidth composable (fix-case-view-parity
// P0-3 — the same law as the report + the case view: px bounds
// 240/560 with a 280px detail floor, ←/→ step 32px, release-persist,
// keys persist per press) under the defects' own key
// tor.defects.listWidth. The old RATIO key (tor.defects-split)
// retired with the V3-A change.
//
// MUST 1 (the default keeps following the pane until a pick) and
// MUST 2 (drag writes only on release) live IN THE COMPOSABLE now.

const splitEl = ref<HTMLElement | null>(null)
const {
  width: listWidth,
  splitMax,
  min: LIST_MIN_PX,
  onResize: onSplitResize,
  onKeyStep: onSplitKeyStep,
  onBound: onSplitBound,
  persist: persistWidth,
  reset: onSplitReset,
} = useSplitWidth('tor.defects.listWidth', splitEl)
/** the registry's grid track (R2): the report grid — left pane in px,
 *  the shared separator track, the detail fills */
const defectsColumns = computed(
  () => `${listWidth.value}px var(--tor-split-track) minmax(0, 1fr)`,
)

// --- the right pane's three-way detail (U2) ------------------------------------------

/** the suggestion mid-confirm (Q9): the optimistic queue removal must
 *  not blank the open view while the round trip runs — the view stays
 *  the suggestion until openDefect() transforms it in place */
const confirming = ref<SignatureSuggestion | null>(null)
const selectedSuggestion = computed(
  () =>
    queue.value.find((sg) => sg.id === selectedSuggestionId.value) ??
    // a row past the first pages is still coming while a walk runs: the
    // staged pages keep the open detail in its subject (D18)
    staged.value?.queue.find((sg) => sg.id === selectedSuggestionId.value) ??
    staged.value?.dismissedQueue.find((sg) => sg.id === selectedSuggestionId.value) ??
    (confirming.value?.id === selectedSuggestionId.value ? confirming.value : null),
)
const selectedMute = computed(
  () => mutes.value.find((mu) => mu.id === selectedMuteId.value) ?? staged.value?.mutes.find((mu) => mu.id === selectedMuteId.value) ?? null,
)

/** a suggestion switch consumes the arm (the view watches the id) */
watch(selectedSuggestionId, () => {
  if (!selectedSuggestionId.value) armStrip.value = null
})

/** the DETAIL V2 ref: the Esc ladder's first rung asks the view to
 *  close its own open things (a strip, the composer, a menu) before
 *  the shell exits full width or closes the detail */
const detailRef = ref<InstanceType<typeof DefectView> | null>(null)

/** Q9's merge-tier landing: the just-attached occurrence the Test runs
 *  tab marks; gone on the next selection */
const attachedResultId = ref('')
watch(selectionId, () => {
  attachedResultId.value = ''
})

/** the lifecycle the Overview names: closed under the Closed chip without
 *  Open, open under every other set of chips, none included. One value
 *  decides its title and its rows (openspec fix-false-claims-rest, R1). A
 *  KIND chip (Queue/Muted) scopes the list beside it, never this: "latest
 *  defects" is defect truth */
const overviewLifecycle = computed<'open' | 'closed'>(() =>
  chips.value.has('closed') && !chips.value.has('open') ? 'closed' : 'open',
)
/** the overview's defect feed (U1): the merged list's defect rows of that
 *  lifecycle */
const overviewDefectRows = computed(() => {
  const named = new Set<RegistryChip>([overviewLifecycle.value])
  return allRows.value
    .filter((r) => r.kind === 'defect' && matchesChips(r, named))
    .map((r) => r.defect!)
})

/** every sheet close path (Back · Escape · backdrop) routes through
 *  the URL law's close — behaves like hardware Back (§2.5 Esc) */
function onSheetClose() {
  closeDetail()
}

/** the sheet's standalone link (the rightbar's ↗ in the wide pane):
 *  the defect subject's zen URL — `?zen=1&full=1` through withFlags
 *  (§7.4: the chrome-off spelling is zen; the old `?nav=0&full=1`
 *  links keep working as read-in-place aliases). Suggestions and mutes
 *  live on the registry route only, so theirs stays disabled exactly
 *  like the pane's button */
function openStandalone() {
  if (!selectedDefectId.value) return
  void router.push({
    name: 'defect-detail',
    params: { ...projectParams(project.value), defectId: selectedDefectId.value },
    query: withFlags(route, { zen: flagValue(true), full: flagValue(true) }),
  })
}

/** RETIRED (add-ui-page-anatomy R-U1): the Opus sweep's m10
 *  scroll-into-view of the stacked detail pane at the narrow tier. The
 *  detail is the sheet below 1024 (it brings itself into view; the
 *  list never scrolls), so no scroll of a stacked detail fires; the
 *  design's scenario "selecting a row below 1024" pins its absence. */

// ── THE LIVE LAYER (S4, DESIGN §8.5 — the registry adopts it) ────────
//
// The transport is the SSE store (one connection, project topics); the
// WHERE-IS-THE-USER decision is useLiveList's: rows arriving from a
// background refresh NEVER shift under the user — at the top of a
// newest-first list they land with the one-time flash, anywhere else
// they wait in the TorNewItemsPill (RegistryLane renders it at the top
// of the scroller) until the user asks. The registry's list is the
// COMPUTED rows — held ids are masked out of it, reveal() unmasks and
// scrolls to the arrival anchor.
const liveStore = useLiveStore()

// a filter/scope switch invalidates the held rows: the pill counts
// arrivals for the view the user is looking at
watch([chips, filter, cat, match, sortKey, sortDir], () => liveList.clear())

/** the lane's scroller, bound for the at-top/hover probes + the
 *  reveal scroll (RegistryLane exposes its scroll element) */
watch(
  () => registryLane.value?.scrollEl ?? null,
  (el) => {
    liveList.container.value = el ?? null
  },
)

/** the pill's click: merge the drained rows (they are already in the
 *  feeds; the mask is what hid them) and scroll to the anchor */
function onRevealPending() {
  liveList.reveal()
}

let liveUnsub: (() => void) | null = null
let liveLoadTimer: ReturnType<typeof setTimeout> | null = null

/** a defect.* frame (created/updated/state_changed) means the registry
 *  changed server-side: true-up through the ONE debounced lane. THE
 *  TRUE-UP NEVER WALKS (D18): the first pages only, merged against the
 *  walked list through the classify (liveLoad); the manual refresh is
 *  the full truth-sync */
function trueUp() {
  // a load in flight (its first pages, or its walk) owns the list and the
  // token: the merge re-arms and lands after it (the code review's F1)
  if (loadInFlight) {
    liveRearm = true
    return
  }
  return liveLoad(++loadSeq)
}

function scheduleLiveLoad() {
  if (liveLoadTimer) clearTimeout(liveLoadTimer)
  liveLoadTimer = setTimeout(() => void trueUp(), 400)
}

function liveConsumer(p: string) {
  return {
    topics: [`project.${p}`],
    onEvent: (ev: { event: string; data: Record<string, unknown> }) => {
      if (ev.event.startsWith('defect.')) scheduleLiveLoad()
    },
    onResume: scheduleLiveLoad,
  }
}

// ── the no-remount proof's mount counter (§7.6; ds-defects-zen reads
//     it — a remount re-runs onMounted and bumps the value)
const mountN = ref<string | null>(null)

onMounted(() => {
  mountTotal += 1
  mountN.value = String(mountTotal)
  void load()
  liveUnsub = liveStore.subscribe(liveConsumer(project.value))
})
onBeforeUnmount(() => {
  // the token: an unmount drops the last walk (its late pages land nowhere)
  loadSeq++
  if (filterTimer) clearTimeout(filterTimer)
  if (liveLoadTimer) clearTimeout(liveLoadTimer)
  liveUnsub?.()
  liveUnsub = null
  uninstallKeys()
})
// a project switch keeps this view: the former project's held arrivals go
// (the pill states no number of it), and the new one is read in full — only
// load() marks a project answered, the live true-up never does
watch(project, (p, old) => {
  if (!p || p === old) return
  liveList.clear()
  // the former project's refusal answers a filter the new address dropped
  filterError.value = ''
  void load()
  // the keys re-seeded from the new address (useDefectsRoute) wake the filter
  // watcher in this same flush; this load already asks under them, so its
  // debounced read would only ask the project a second time
  void nextTick(() => {
    if (filterTimer) clearTimeout(filterTimer)
  })
})
// project switches re-scope the SSE consumer (a different topic set)
watch(project, (p, old) => {
  if (p === old || !liveUnsub) return
  liveUnsub()
  liveUnsub = liveStore.subscribe(liveConsumer(p))
})
</script>

<template>
  <!-- the RUN-REPORT ANATOMY (R2/D1 + V3-A R2): FLUSH full-height
       panes on the report grid — the left pane owns the whole header
       (R1: the canvas h1 and subtitle are gone), never lets the page
       scroll (the registry and the right pane each scroll themselves);
       no border, no radius, no shadow on either pane. R4: the root
       carries NO parity scale (openspec unify-defects-runs-anatomy,
       Q1: .tor-type-v1 was a copy of the report's head, not one of
       DESIGN.md's four parity roots; the registry reads the app scale) -->
  <section
    ref="splitEl"
    class="defects"
    :class="{ 'is-split': splitLayout, 'is-full': fullLayout }"
    data-testid="defect-list"
    :data-tor-mount="mountN"
  >
    <!-- the lane column: the one body area that owns its scroll (the
         pane header, the filter cluster and the rows all live in it) -->
    <div
      v-if="!fullLayout"
      class="def-body"
    >
      <!-- the ONE registry (U1): every kind, chip-filtered, one sort. It
           mounts with the page (openspec fix-loading-states, R2): the head
           and the filter stand before the first read answers, and the
           placeholder or the error state stands where the rows go -->
      <RegistryLane
        ref="registryLane"
        class="def-lane"
        :pending="!answered && !errorCopy"
        :unread="!answered && !!errorCopy"
        :load-error="errorCopy"
        :project="project"
        :rows="rows"
        :chips="chips"
        :chip-counts="chipCounts"
        :total-count="totalCount"
        :page-totals="pageTotals"
        :walked="true"
        :walk="walk"
        :walk-failed="walkFailed"
        search=""
        :filter="filter"
        :filter-error="filterError"
        :take-patterns-read="takePatternsRead"
        :pending-count="liveList.pendingCount.value"
        :live-state="liveStore.conn"
        :zen="zen.active.value"
        :cat="cat"
        :override="match === 'override'"
        :sort-key="sortKey"
        :sort-dir="sortDir"
        :group-by="groupBy"
        :overview-verb="true"
        :selecting="selecting"
        :selected-ids="selectedIds"
        :selected-row-id="selectionId"
        :cursor-id="cursorId"
        keys-select
        :acting="acting"
        :all-shown-selected="allShownSelected"
        :bulk-mute-cases="bulkMuteCases"
        :bulk-mute-loading="bulkMuteLoading"
        :view="laneView"
        :bare="standalone"
        :timelines="timelines"
        @chip="onChipToggle"
        @chip-clear="onChipClear"
        @update:filter="setFilter"
        @update:cat="setCat"
        @toggle-override="setMatchOverride(match !== 'override')"
        @sort="toggleSort"
        @set-group-by="setGroupBy"
        @overview="onOverview"
        @select="selecting = true"
        @select-done="selecting = false"
        @view="(v: 'list' | 'table') => (view = v)"
        @toggle-row="toggleRow"
        @toggle-all="toggleAll"
        @bulk-transition="bulkTransition"
        @bulk-transition-now="(to: string) => bulkTransition(to, true)"
        @bulk-category="bulkCategory"
        @bulk-merge="bulkMerge"
        @queue-merge="queueMergeMany"
        @bulk-mute-open="openBulkMute"
        @bulk-mute-done="onBulkMuteDone"
        @queue-bulk="queueBulk"
        @clear="selectedIds = new Set()"
        @toggle-help="helpOpen = !helpOpen"
        @reveal-pending="onRevealPending"
        @refresh="load(true)"
        @retry="load()"
        @toggle-zen="zen.toggle()"
        @open="onOpenRow"
        @primary="onPrimaryRow"
        @set-cursor="(id: string) => (cursorId = id)"
      />
    </div>

    <TorSplitDivider
      v-if="splitLayout && !fullLayout"
      class="def-split"
      label="Resize the Defects pane"
      :min="LIST_MIN_PX"
      :max="splitMax"
      :now="listWidth"
      testid="defects-split"
      @resize="onSplitResize"
      @key="onSplitKeyStep"
      @bound="onSplitBound"
      @dragend="persistWidth"
      @reset="onSplitReset"
    />

    <!-- ══ RIGHT: the DETAIL V2 view — ONE component for every subject
         kind (defect | suggestion | mute), its own right bar (pager ·
         sep · Full size · Open standalone · Close), self-scrolling;
         the OVERVIEW shows when nothing is selected (the owner's
         ruling). At full width (?full=1, F2) this pane spans the whole
         content area — the list hides, the shell stays.
         Below 1024 (R6 at compact; add-ui-page-anatomy R-U1 at narrow)
         the pane NEVER renders (the detail is the sheet; the Overview
         is the pane head's verb and its own sheet: openspec
         unify-defects-runs-anatomy, M8 — the page column holds the
         list alone, open and closed, which is what keeps the list
         scroll alive: an overlay, not a swap) ══ -->
    <section
      v-if="splitLayout && !belowWide"
      class="def-right"
      :class="{ 'def-right-full': fullLayout }"
      aria-label="Defect details"
      data-testid="defect-right"
      @keydown="onRightKeydown"
    >
      <DefectView
        v-if="selectionId && !belowWide && !pickUnread"
        ref="detailRef"
        :project="project"
        :defect-id="selectedDefectId"
        :suggestion="selectedSuggestion"
        :mute="selectedMute"
        :rows="[...openRows, ...closedRows]"
        :pattern-prefill="patternPrefill"
        :open-suggestions="queue"
        :arm="armStrip"
        :confirm-draft="confirmDraft"
        :acting="acting"
        :attached-result-id="attachedResultId"
        :full="full"
        :standalone="standalone"
        :pager-text="pagerText"
        :pager-index="pagerIndex"
        :row-count="rows.length"
        :unread="!answered && !error"
        @changed="() => void load()"
        @prefill-consumed="patternPrefill = null"
        @draft-change="onDraftChange"
        @review-queue="setChips(new Set(['queue']))"
        @confirm="confirmSuggestion"
        @dismissed="onSuggestionDismissed"
        @demute="liftMute"
        @open-defect="openDefect"
        @prev="goNeighbor(-1)"
        @next="goNeighbor(1)"
        @close="closeDetail()"
        @toggle-full="setFull(!full)"
      />
      <!-- the OVERVIEW waits for a loaded registry: under a failed load
           it rendered all zeros and, before the fix round, "No defects
           yet", a claim the error state in the lane contradicts (the UI
           review's P1-4): the TorErrorState is the page's one message -->
      <div
        v-else-if="!error"
        class="def-scroll"
        data-testid="defect-detail-scroll"
      >
        <!-- the Overview's numbers are the reads' own: none before them -->
        <TorSkeleton
          v-if="!answered"
          class="def-overview-wait"
          shape="detail"
        />
        <DefectsOverview
          v-else
          :rows="overviewDefectRows"
          :open-rows="openRows"
          :lifecycle="overviewLifecycle"
          :open-total="openTotal"
          :closed-total="closedTotal"
          :queue-total="queueTotal"
          :mutes-total="mutesTotal"
          :timelines="timelines"
          :timeline-ids="timelineIds"
          :refused="!!filterError"
          :narrowed="narrowed"
          :matching="paintedUnderTerm"
          @open="openDefect"
          @filter="onOverviewFilter"
          @table="view = 'table'"
          @run="(id: string) => router.push({ name: 'testrun-report', params: { ...projectParams(project), testrunId: id } })"
        />
      </div>
    </section>

    <!-- ══ THE OVERVIEW'S SHEET below 1024 (openspec
         unify-defects-runs-anatomy, M8): the Overview is a verb, never a
         stack. A view-state TorSheet (the URL unchanged: hardware Back
         closes it through the layer stack), no title (the Overview's own
         level-2 header is the title: M11), "‹ Defects" the one back. A
         number sets its chip and closes the sheet; a latest row opens
         that defect's own sheet; "Show the table" never renders below
         1024 ══ -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --><!-- L19: route-bound rides the tag line; view-state: Back closes it through the layer stack, never the URL (the BottomBar's own menu sheet is the precedent) -->
    <TorSheet v-if="belowWide" route-bound view-state :open="overviewOpen" back-name="Defects" label="Defects overview" data-testid="defects-overview-sheet" @close="overviewOpen = false">
      <TorSkeleton
        v-if="!answered && !error"
        class="def-overview-wait"
        shape="detail"
      />
      <TorEmptyState
        v-else-if="!answered"
        title="No overview"
        hint="It returns when the defects can be read."
      />
      <DefectsOverview
        v-else
        :rows="overviewDefectRows"
        :open-rows="openRows"
        :lifecycle="overviewLifecycle"
        :open-total="openTotal"
        :closed-total="closedTotal"
        :queue-total="queueTotal"
        :mutes-total="mutesTotal"
        :timelines="timelines"
        :timeline-ids="timelineIds"
        :refused="!!filterError"
        :narrowed="narrowed"
        :matching="paintedUnderTerm"
        @open="onOverviewOpenDefect"
        @filter="onOverviewFilter"
        @run="(id: string) => router.push({ name: 'testrun-report', params: { ...projectParams(project), testrunId: id } })"
      />
    </TorSheet>

    <!-- ══ the detail SHEET below 1024 (R6 at compact, §2.3/§2.4;
         add-ui-page-anatomy R-U1 at narrow): the registry is the
         page; a selection pushes the detail as the full-screen drawer
         whose header is Back · title · the rightbar's pager cluster.
         Open = the URL (the composable's push/replace law); every
         close path routes to closeDetail() so hardware Back, the Back
         button and Escape all land in the same place; the list under
         the overlay never unmounts, so its scroll survives ══ -->
    <!-- the sheet's back reads "‹ Defects" (design 5's copy ruling: "‹ <Parent page name>", the report's sheet reads "‹ Tests": the UI review's P1-5). M11 (openspec unify-defects-runs-anatomy): NO title — the detail's own h2 is the one title, so the bar never says it twice; it carries the back and the pager cluster only -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --><!-- L19: route-bound rides the tag line (the sheet's open state rides the URL/navigation, never a URL key of its own) -->
    <TorSheet v-if="belowWide" route-bound back-name="Defects" :open="compactSheet" label="Defect details" @close="onSheetClose" @pane-keydown="onRightKeydown">
      <template #actions>
        <template v-if="selectionId">
          <span
            class="rp-pager-pos tor-nums"
            data-testid="defect-pager-pos"
          >{{ pagerText }}</span>
          <button
            type="button"
            class="rp-iconbtn sheet-verb tor-hit"
            :disabled="pagerIndex <= 0"
            title="Previous defect (←)"
            aria-label="Previous defect"
            data-testid="defect-prev"
            @click="goNeighbor(-1)"
          >
            <TorIcon
              name="chevron-up"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn sheet-verb tor-hit"
            :disabled="pagerIndex < 0 || pagerIndex >= rows.length - 1"
            title="Next defect (→)"
            aria-label="Next defect"
            data-testid="defect-next"
            @click="goNeighbor(1)"
          >
            <TorIcon
              name="chevron-down"
              :size="16"
            />
          </button>
          <span class="rp-right-sep" />
          <button
            type="button"
            class="rp-iconbtn sheet-verb tor-hit"
            :disabled="!selectedDefectId"
            title="Open standalone (chrome-free, shareable)"
            aria-label="Open standalone"
            data-testid="defect-standalone"
            @click="openStandalone"
          >
            <TorIcon
              name="external"
              :size="14"
            />
          </button>
        </template>
      </template>
      <DefectView
        v-if="selectionId"
        ref="detailRef"
        :project="project"
        :defect-id="selectedDefectId"
        :suggestion="selectedSuggestion"
        :mute="selectedMute"
        :rows="[...openRows, ...closedRows]"
        :pattern-prefill="patternPrefill"
        :open-suggestions="queue"
        :arm="armStrip"
        :confirm-draft="confirmDraft"
        :acting="acting"
        :attached-result-id="attachedResultId"
        :full="full"
        :standalone="standalone"
        :sheet="true"
        :pager-text="pagerText"
        :pager-index="pagerIndex"
        :row-count="rows.length"
        :unread="!answered && !error"
        @changed="() => void load()"
        @prefill-consumed="patternPrefill = null"
        @draft-change="onDraftChange"
        @review-queue="setChips(new Set(['queue']))"
        @confirm="confirmSuggestion"
        @dismissed="onSuggestionDismissed"
        @demute="liftMute"
        @open-defect="openDefect"
        @prev="goNeighbor(-1)"
        @next="goNeighbor(1)"
        @close="closeDetail()"
        @toggle-full="setFull(!full)"
      />
    </TorSheet>

    <KeyboardHelp
      :open="helpOpen"
      @close="helpOpen = false"
    />
  </section>
</template>

<style scoped src="../styles/detail-chrome.css"></style>
<style scoped>
/* the run-report anatomy (R2): FLUSH full-height panes on the report
 * grid — left pane px + the separator track + the detail; the page
 * never scrolls (the panes each scroll themselves); the LEFT pane is
 * bg-raised (the lane carries it), the right is flat on the root's
 * bg-primary — no radius, no shadow, no border on either */
.defects {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  height: 100%;
  min-height: 0;
  position: relative;
  background: var(--color-bg-primary);
}
.defects.is-split {
  grid-template-columns: v-bind(defectsColumns);
}
/* DETAIL V2 F2: the in-place FULL width — the list pane hides, the
 * view takes the whole content area; the app shell stays (ruling Q1:
 * never a modal). Grid column change is instant: layout is never
 * animated */
.defects.is-full {
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
}
.defects.is-full .def-right {
  grid-column: 1;
}

/* the lane column: the FLUSH pane — RegistryLane owns its head,
 * filter cluster and inner scroll (R1/R2) */
.def-body {
  grid-column: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.def-lane {
  flex: 1;
  min-height: 0;
}

/* the divider and the right pane span the full height */
.def-split {
  grid-column: 2;
  grid-row: 1;
}
.def-right {
  grid-column: 3;
  grid-row: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
  overflow: hidden;
}
/* the overview's scroll context (the page never scrolls; the DETAIL
 * VIEW fills the pane — height:100%, overflow:hidden, self-scrolling
 * tab body — so it never scrolls THIS box) */
.def-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
}
/* the Overview's placeholder wears the pane's gutter */
.def-overview-wait {
  padding: var(--tor-space-3) var(--tor-space-5);
}

/* narrow screens (the report's 980px rule): one column, the browser
 * is the surface, the divider has no pane pair. FX-3 (M1): the route
 * is UNCAPPED like the report's, so .content no longer scrolls
 * (overflow: hidden, padding 0), and at the NARROW tier (<=1023) the
 * VIEW owns the scroll: the page column holds the LIST alone (openspec
 * unify-defects-runs-anatomy, M8: the detail is the sheet over the
 * list and the Overview is the pane head's verb and its own sheet;
 * nothing stacks under the list any more; at wide widths nothing
 * changes: the panes still scroll themselves, the page never scrolls).
 *
 * THE STACK LAW (fix-mobile-defects-comments, the owner's report: the
 * open-defect row clipped mid-height by a hard seam): flex children
 * SHRINK by default, so the column never actually overflowed — .def-body
 * squeezed until its inner pane clipped a row in half. flex:none gives
 * the lane its natural height and the page column above owns the ONE
 * scroll — the lane's internal pane scroll releases with it (the
 * lane's own styles stay byte-identical: the report's Defects tab
 * still scrolls itself). */
/* the tier line (Block 0 R1, lib/viewport.ts) — was 980px */
@media (max-width: 1023px) {
  .defects {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    overflow-y: auto;
  }
  /* the stack law: natural heights, never shrink (see the block
   * comment) — the page column scrolls as one */
  .defects > .def-body {
    flex: none;
  }
  /* the lane's flush-pane law releases for the stacked column: rows
   * render in the page flow (deep() — the release belongs to THIS
   * shell's posture, never to RegistryLane itself: the report's
   * Defects tab keeps its internal pane scroll at every width) */
  .defects .def-body :deep(.lane) {
    overflow: visible;
  }
  .defects .def-body :deep(.lane-scroll) {
    /* BOTH axes: overflow-x stays hidden in the base rule, and a
     * hidden x-axis forces a visible y back to auto (the spec's
     * clamping rule — the same trap the report's rp-quick comment
     * records); the release must be whole */
    overflow: visible;
    flex: none;
  }
  .defects.is-full {
    /* full width keeps its own single-row posture even on narrow
       viewports: the detail IS the page then */
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
    height: 100%;
  }
  .def-split {
    display: none;
  }
}

/* ── the compact sheet's action cluster (R6): detail-chrome.css (the
 *    scoped import above) carries .rp-iconbtn; these two ride with
 *    the pane's own bar grammar (DefectView keeps its copies for the
 *    wide pane) ── */
/* THE FLOOR (the master's ruling of the fix round: the 44px touch floor is
 * a law for every registry control): the sheet bar's pager verbs are 44
 * squares on a coarse pointer, their own box the target */
@media (pointer: coarse) {
  .sheet-verb {
    width: 44px;
    height: 44px;
  }
}
.rp-pager-pos {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  margin-right: 4px;
  white-space: nowrap;
}
.rp-right-sep {
  flex: none;
  width: 1px;
  height: 18px;
  margin: 0 6px;
  background: var(--color-border-subtle);
}
</style>
