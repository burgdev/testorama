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
import type { ListEnvelope, Mute } from '@/api/types'
import { errorText, failText } from '@/lib/errorText'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { useToastStore } from '@/stores/toast'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import SplitDivider from '@/components/report/SplitDivider.vue'
import DetailSheet from '@/components/DetailSheet.vue'
import TorIcon from '@/components/TorIcon.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import DefectView from '@/components/defects/DefectView.vue'
import DefectsOverview from '@/components/defects/overview/DefectsOverview.vue'
import KeyboardHelp from '@/components/defects/KeyboardHelp.vue'
import type { MuteCaseRow } from '@/components/defects/MuteDefectCases.vue'
import {
  matchesChips,
  matchesQuick,
  queueConfirmNeedsStrip,
  rowSearchText,
  rowTitle,
  sortValueOf,
  buildUnifiedRows,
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
  type SignatureDefect,
  type SignaturePattern,
  type SignatureSuggestion,
} from '@/components/defects/signature'
import { useDefectsRoute } from '@/composables/useDefectsRoute'
import { DEFERRED_ACTION_KEY, useDeferredAction } from '@/composables/useDeferredAction'
import { runDefectsKeymap } from '@/components/defects/keymap'

const toast = useToastStore()
const router = useRouter()
const route = useRoute()
const { projectParams } = useSpaceNav()

const {
  project,
  chips,
  q: search,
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
  setQ,
  setFilter,
  setCat,
  setMatchOverride,
  toggleSort,
  openDefect,
  openSideRow,
  closeDetail,
} = useDefectsRoute()

// ONE T1 engine per view (§1.2): provided down; a second T1 anywhere
// flushes the first; route leave and pagehide flush it out.
const deferred = useDeferredAction()
deferred.install()
provide(DEFERRED_ACTION_KEY, deferred)

// --- the tier (Block 0 §2.1, R6): compact adopts the SHEET for the
//     registry's master-detail — the list is the page, the selection
//     pushes the detail as the full-screen DetailSheet (§2.4 defects
//     row: "the list is the page, /defects/:id is the sheet — replaces
//     the stack at compact for consistency with the report"). The
//     NARROW tier keeps the landed stack; WIDE keeps the split -------
const { compact, narrow } = useViewport()

/** the sheet posture: open exactly when the URL says a row is
 *  selected (the §2.3 URL law — the existing push/replace grammar in
 *  useDefectsRoute already carries it: opening PUSHES, hardware Back
 *  closes with zero new state) */
const compactSheet = computed(() => compact.value && !!selectionId.value)

const loading = ref(true)
/** skeleton rows only on the FIRST load: action-triggered reloads swap
 *  data in place (unmounting the panes would also kill toast actions
 *  that hand work back to mounted components, e.g. the split flow's
 *  Review jump) */
const loadedOnce = ref(false)
/** the load error, message + guidance (errorText): an outage never
 *  reads as an empty registry (ux-overhaul #6 — the four feeds used
 *  to .catch to empty envelopes, so a dead server showed "Nothing
 *  here yet") */
const error = ref<ReturnType<typeof errorText> | null>(null)
/** a FILTER-parse 400 (the server is the parser of record): shown
 *  INLINE in the filter bar (the TorFilter error line every filter
 *  surface carries), never as the whole-view ErrorState — the triager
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
 *  shell stays, the view takes the whole content area; Q1) and the
 *  standalone width (?nav=0&full=1: bare, chrome-free via App.vue's
 *  embed rule). At COMPACT the sheet IS the full-screen detail (§2.4
 *  reduces: the width toggle is a wide/narrow capability), so the
 *  full layout never engages there — the list stays the page */
const standalone = computed(() => route.query.nav === '0')
const fullLayout = computed(
  () => !!selectionId.value && (full.value || standalone.value) && !compact.value,
)
/** the lane's anatomy: a selection forces the two-line rows (the table
 *  cannot live in a 240px pane) */
const laneView = computed<'list' | 'table'>(() =>
  selectionId.value ? 'list' : view.value,
)

// --- the unified registry's data (U1) ----------------------------------------------

/** Open fetches state=open; Closed fetches the server's closed set
 *  (state=closed — fixed|verified|invalid), each with its own page:
 *  badges read page.total (server truth), so >60-closed projects show
 *  the honest count over an honestly-paged table. Queue and mutes ride
 *  their own envelopes (the retired lanes' sources, unchanged). */
const openRows = ref<SignatureDefect[]>([])
const closedRows = ref<SignatureDefect[]>([])
let searchTimer: ReturnType<typeof setTimeout> | null = null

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
const mutesTotal = ref(0)

/** the pre-merged pattern handed to the target's PatternEditor by a
 *  Broaden-pattern toast (§1.3 #2); consumed on open */
const patternPrefill = ref<SignaturePattern | null>(null)

/** U2: a row-level tiered verb arms the strip in the detail it opens */
const armStrip = ref<'confirm' | null>(null)

/** every loaded row, one array (the merged registry's universe) */
const allRows = computed(() =>
  buildUnifiedRows([...openRows.value, ...closedRows.value], queue.value, mutes.value),
)

/** the search's client-side pass: defects already filter server-side
 *  (?q=); the queue/mutes endpoints take no q, so their loaded pages
 *  filter here — the search never hides a defect the server matched */
const qRows = computed(() => {
  if (!search.value) return allRows.value
  const needle = search.value.toLowerCase()
  return allRows.value.filter((r) => rowSearchText(r).toLowerCase().includes(needle))
})

/** the structured filter's pass (fix-defects-surfaces task 2): the
 *  filter speaks the DEFECT grammar — the server narrows the defect
 *  feeds (?filter= rides them). A suggestion or a mute is not a
 *  defect and cannot match the grammar, so under an active filter
 *  those kinds leave the list (the empty state names the filter; the
 *  badges keep their whole-set counts — the filter narrows rows, not
 *  the status truths). */
const filterRows = computed(() => {
  if (!filter.value) return qRows.value
  return qRows.value.filter((r) => r.kind === 'defect')
})

/** the quick-filtered pass (R6): Category ▾ and Override narrow the
 *  loaded rows exactly like the search — the badges and the list must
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
  const filtered = quickRows.value.filter((r) => matchesChips(r, chips.value))
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...filtered].sort((a, b) => {
    const va = sortValueOf(a, sortKey.value)
    const vb = sortValueOf(b, sortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
})

// --- the chip counts (U3 + the owner round 2026-11-10, item 4): whole-set, always --------
//
// Every badge reads the envelopes' WHOLE-SET totals (fetched without
// the search) — one source, honest past the fetch caps, and it never
// narrows: the counts do not change when another chip, the search,
// Category or Override activates. A chip disables only at whole-set
// zero; a nonzero chip stays clickable under any filter (a
// composition that selects zero rows renders the list's honest empty
// state instead, e.g. Muted+Closed).

const chipCounts = computed<Record<RegistryChip, number>>(() => ({
  open: openTotal.value,
  closed: closedTotal.value,
  queue: queueTotal.value,
  muted: mutesTotal.value,
}))

const totalCount = computed(
  () => openTotal.value + closedTotal.value + queueTotal.value + mutesTotal.value,
)

/** the page-note truth (first N of total, per source) */
const pageTotals = computed(() => ({
  open: openTotal.value,
  closed: closedTotal.value,
  queue: queueTotal.value,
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

/** the overview's stat strip (U3): a number opens the list it counts —
 *  the chip selects the rows, the table shows them full-width (every
 *  number's click target stays literal) */
function onOverviewFilter(c: RegistryChip) {
  setChips(new Set([c]))
  view.value = 'table'
}

function toggleRow(row: UnifiedRow, on: boolean) {
  const next = new Set(selectedIds.value)
  if (on) next.add(row.id)
  else next.delete(row.id)
  selectedIds.value = next
}

const allShownSelected = computed(
  () => rows.value.length > 0 && rows.value.every((r) => selectedIds.value.has(r.id)),
)

/** a row the chips/search hide leaves the selection: the bulk bar and
 *  every bulk call act on exactly the rows the triager can see */
watch(rows, (shown) => {
  if (!selectedIds.value.size) return
  const visible = new Set(shown.map((r) => r.id))
  const kept = [...selectedIds.value].filter((id) => visible.has(id))
  if (kept.length !== selectedIds.value.size) selectedIds.value = new Set(kept)
})

function toggleAll(on: boolean) {
  selectedIds.value = on ? new Set(rows.value.map((r) => r.id)) : new Set()
}

// --- the batched timeline feed (S0): defect rows' sparklines + the overview --

const timelines = ref<DefectTimelines>({})
let timelineSeq = 0

async function loadTimelines() {
  const ids = rows.value
    .filter((r) => r.kind === 'defect')
    .map((r) => r.id)
    .slice(0, TIMELINE_IDS_CAP)
  const seq = ++timelineSeq
  if (!ids.length) {
    timelines.value = {}
    return
  }
  try {
    const res = await api<{ data: DefectTimelines }>(
      `/api/v1/projects/${project.value}/defects/timeline`,
      { params: { ids: ids.join(','), runs: String(SPARK_RUNS) } },
    )
    if (seq === timelineSeq) timelines.value = res.data ?? {}
  } catch {
    if (seq === timelineSeq) timelines.value = {} // sparklines degrade to none
  }
}

/** the fed id set, canonically keyed (sorted): a re-sort reorders ids
 *  but rarely changes WHO is fed — the fetch memoizes by SET, so only
 *  a real membership change (chip switch, search, a >cap reorder)
 *  refires the endpoint, never a bare re-sort. The overview's plot
 *  caption counts THIS set, never rows.length. */
const timelineIdKey = computed(() =>
  [...rows.value.filter((r) => r.kind === 'defect').map((r) => r.id).slice(0, TIMELINE_IDS_CAP)].sort().join(','),
)
watch(timelineIdKey, () => void loadTimelines())

// --- the fetch (the four sources, one load) -----------------------------------------

async function load() {
  if (!loadedOnce.value) loading.value = true
  error.value = null
  filterError.value = ''
  try {
    // NO per-feed swallow: any of the sources failing surfaces as the
    // load error (ErrorState + Retry), never as an empty list. The
    // open/closed totals ride UNSEARCHED count fetches (limit 1, no
    // q): the chip badges are whole-set numbers that never narrow
    // with the search (the owner round 2026-11-10, item 4) — the row
    // feeds above still carry q so the list narrows server-side.
    const [q, open, closed, m, openAll, closedAll] = await Promise.all([
      api<ListEnvelope<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25 },
      }),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 30, state: 'open', ...(search.value ? { q: search.value } : {}), ...(filter.value ? { filter: filter.value } : {}) },
      }),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 60, state: 'closed', ...(search.value ? { q: search.value } : {}), ...(filter.value ? { filter: filter.value } : {}) },
      }),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { limit: 10 },
      }),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 1, state: 'open' },
      }),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 1, state: 'closed' },
      }),
    ])
    // Go marshals a nil slice as JSON null — a feed that comes back
    // `data: null` (the owner's other instance hit exactly this on the
    // defects page: "Cannot read properties of null (reading 'map')").
    // Every feed lands through the empty-array floor; the page renders
    // the honest empty state instead of crashing.
    queue.value = q.data ?? []
    queueTotal.value = q.page?.total ?? (q.data ?? []).length
    openRows.value = openAll.data ?? []
    closedRows.value = closedAll.data ?? []
    mutes.value = m.data ?? []
    mutesTotal.value = m.page?.total ?? (m.data ?? []).length
    openTotal.value = open.page?.total ?? (open.data ?? []).length
    closedTotal.value = closed.page?.total ?? (closed.data ?? []).length
    // selection survives reloads only for rows still loaded (any kind)
    const shown = new Set(allRows.value.map((r) => r.id))
    selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
    if (selectedSuggestionId.value && !queue.value.some((sg) => sg.id === selectedSuggestionId.value))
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
    if (selectedDefectId.value && route.name !== 'defect-detail') {
      const known = [...openRows.value, ...closedRows.value].some((d) => d.id === selectedDefectId.value)
      if (!known) selectedDefectId.value = ''
    }
  } catch (err) {
    // a 400 under an active filter is the FILTER's own verdict (bad
    // field, bad vocabulary): inline in the bar, the view stays up —
    // everything else stays the whole-view ErrorState law
    if (filter.value && err instanceof ApiError && err.status === 400) {
      filterError.value = err.guidance ? `${err.message} ${err.guidance}` : err.message
    } else {
      error.value = errorText(err)
    }
  } finally {
    loadedOnce.value = true
    loading.value = false
  }
}

watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => void load(), 300)
})

// the structured filter reloads through the same debounced lane as
// the search (a raw-RSQL edit commits per apply, but one debounce
// law governs both row-narrowing inputs)
watch(filter, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => void load(), 300)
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
const pagerText = computed(() =>
  pagerIndex.value >= 0
    ? `${pagerIndex.value + 1} / ${rows.value.length}`
    : `${rows.value.length} row${rows.value.length === 1 ? '' : 's'}`,
)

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

// --- bulk (§1.3): T1 via the engine under the threshold -----------------------------

const PAST_TENSE: Record<string, string> = {
  known: 'acknowledged',
  fixed: 'marked fixed',
  verified: 'verified',
  invalid: 'invalidated',
}

/** a bulk transition rides the T1 engine when below the threshold (the
 *  lane's strip already confirmed the T2 cases): optimistic state move,
 *  hold, Undo restores every row. The T2-confirmed path sends at once
 *  (a strip confirmation IS the commit: no undo after it). */
function bulkTransition(to: string, immediate = false) {
  const targets = rows.value.filter((r) => selectedIds.value.has(r.id) && r.kind === 'defect')
  if (!targets.length) return
  const ids = targets.map((r) => r.id)
  const n = ids.length
  const before = new Map(targets.map((r) => [r.id, r.defect!.state] as const))
  const selection = new Set(selectedIds.value)
  const run = async () => {
    try {
      const res = await api<{ data: { applied: number; failed: number } }>(
        `/api/v1/projects/${project.value}/defects/bulk`,
        { method: 'POST', body: { ids, action: 'transition', to } },
      )
      const { applied, failed } = res.data
      if (failed)
        toast.push(
          'error',
          `${applied} ${PAST_TENSE[to] ?? to}. ${failed} could not move: open the list`,
          { label: 'Open the list', run: () => setChips(new Set(['open'])) },
        )
    } catch (err) {
      toast.error(failText('Bulk action failed', err))
    }
    void load()
  }
  if (immediate) {
    for (const r of targets) r.defect!.state = to
    selectedIds.value = new Set()
    void run()
    return
  }
  deferred.defer({
    key: `bulk-${to}-${Date.now()}`,
    request: {
      method: 'POST',
      path: `/api/v1/projects/${project.value}/defects/bulk`,
      body: { ids, action: 'transition', to },
    },
    apply: () => {
      for (const r of targets) r.defect!.state = to
      selectedIds.value = new Set()
    },
    revert: () => {
      for (const r of targets) r.defect!.state = before.get(r.id) ?? r.defect!.state
      selectedIds.value = selection
    },
    toast: `${n} defect${n === 1 ? '' : 's'} ${PAST_TENSE[to] ?? to}.`,
    onDone: () => void load(),
  })
}

/** the server's {applied, failed} answer (§1.3 Bulk): counts only, so
 *  "open the list" opens the registry, honestly without a failed-ids
 *  filter the API cannot provide */
async function bulkCategory(category: string) {
  const ids = [...selectedIds.value]
  if (!ids.length) return
  acting.value = 'bulk'
  try {
    const res = await api<{ data: { applied: number; failed: number } }>(
      `/api/v1/projects/${project.value}/defects/bulk`,
      { method: 'POST', body: { ids, action: 'category', category } },
    )
    const { applied, failed } = res.data
    if (applied)
      toast.success(`${applied} defect${applied === 1 ? '' : 's'} moved to ${category}.`)
    if (failed) toast.error(`${failed} could not move.`)
    selectedIds.value = new Set()
    void load()
  } catch (err) {
    toast.error(failText('Category change failed', err))
  } finally {
    acting.value = ''
  }
}

/** the registry MERGE verb (ruling 3, add-triage-fingerprint-scope): N
 *  selected defects, one survivor. Each non-survivor merges through the
 *  ATOMIC endpoint (POST /defects/{id}/merge — occurrences carried, the
 *  broadened pattern keeps them attached going forward); a step that
 *  cannot broaden honestly states its reason and the occurrences
 *  re-enter triage. Consequence-first copy, no em-dash. */
async function bulkMerge(survivorId: string, sourceIds: string[]) {
  if (!sourceIds.length) return
  acting.value = 'bulk'
  const survivorTitle =
    rows.value.find((r) => r.id === survivorId)?.defect?.title ?? survivorId
  let merged = 0
  let notBroadened = 0
  let failed = 0
  for (const id of sourceIds) {
    try {
      const res = await api<{ data: { broadened?: boolean } }>(
        `/api/v1/projects/${project.value}/defects/${id}/merge`,
        {
          method: 'POST',
          body: { into: survivorId, note: `registry bulk merge into ${survivorId}` },
        },
      )
      merged++
      if (!res.data.broadened) notBroadened++
    } catch {
      failed++
    }
  }
  selectedIds.value = new Set()
  const tail = failed ? ` ${failed} could not merge: open the list.` : ''
  if (notBroadened) {
    toast.info(
      `Merged ${merged} defect${merged === 1 ? '' : 's'} into "${survivorTitle}": occurrences carried. ${notBroadened} re-entered triage (no single pattern covers both shapes honestly).${tail}`,
    )
  } else {
    toast.success(
      `Merged ${merged} defect${merged === 1 ? '' : 's'} into "${survivorTitle}": occurrences carried, the pattern keeps them attached.${tail}`,
    )
  }
  acting.value = ''
  void load()
}

/** queue Merge: every selected medium-tier suggestion confirms as the
 *  one-click merge (attach + case link into its own candidate; no
 *  fingerprint rewrite). The strip already confirmed it (merges are
 *  always T2). */
async function queueMergeMany(ids: string[]) {
  if (!ids.length) return
  acting.value = 'bulk'
  let merged = 0
  let failed = 0
  for (const id of ids) {
    try {
      await api(`/api/v1/projects/${project.value}/triage/queue/${id}/confirm`, {
        method: 'POST',
        body: { note: 'merged from the registry bulk merge: attach + case link' },
      })
      merged++
    } catch {
      failed++
    }
  }
  selectedIds.value = new Set()
  const tail = failed ? ` ${failed} could not merge: open the queue.` : ''
  toast.success(
    `Merged ${merged} suggestion${merged === 1 ? '' : 's'}: occurrences attached, cases linked. No fingerprint was rewritten.${tail}`,
  )
  acting.value = ''
  void load()
}

// the bulk Mute cases… strip: the union of the selected defects' linked cases
const bulkMuteCases = ref<MuteCaseRow[] | null>(null)
const bulkMuteLoading = ref(false)

async function openBulkMute() {
  const ids = [...selectedIds.value]
  if (!ids.length) return
  bulkMuteLoading.value = true
  const union = new Map<string, MuteCaseRow>()
  await Promise.allSettled(
    ids.map(async (id) => {
      try {
        const res = await api<{ data: { links: { caseId: string; fullName: string }[] } }>(
          `/api/v1/projects/${project.value}/defects/${id}`,
        )
        for (const l of res.data.links)
          union.set(l.caseId, { caseId: l.caseId, fullName: l.fullName || l.caseId.slice(0, 14) })
      } catch {
        /* a closed defect may have emptied; the rest still mute */
      }
    }),
  )
  bulkMuteLoading.value = false
  if (!union.size) {
    toast.info('The selected defects have no linked cases.')
    return
  }
  bulkMuteCases.value = [...union.values()]
}

function onBulkMuteDone() {
  bulkMuteCases.value = null
  void load()
}

// --- queue actions (Q9: the open view transforms in place) --------------------------

/** confirm: whatever the tier, the OPEN view transforms into the
 *  resulting defect in place (?s= REPLACED by /defects/:id, the header
 *  crossfades, the tab is kept, no Open toast — ruling Q9). The
 *  merge tier lands on Test runs with the new occurrence marked and
 *  the Broaden-pattern hand-off still one click away. */
async function confirmSuggestion(s: SignatureSuggestion) {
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
      body: merging ? { note: 'merged from the triage queue: attach + case link' } : {},
    })
    const out = res.data
    const title = out.defect?.title ?? s.sampleMessage?.split('\n')[0]?.slice(0, 60) ?? s.id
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
    void load() // defects registry grew
  } catch (err) {
    queue.value = prev // rollback
    toast.error(failText(merging ? 'Merge failed' : 'Confirm failed', err))
  } finally {
    confirming.value = null
    acting.value = ''
  }
}

async function dismissSuggestion(s: SignatureSuggestion, note = '') {
  acting.value = s.id
  const prev = queue.value
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  queueTotal.value = Math.max(0, queueTotal.value - 1) // badge follows
  try {
    await api(`/api/v1/projects/${project.value}/triage/queue/${s.id}/dismiss`, {
      method: 'POST',
      body: note ? { note } : {},
    })
    toast.info('Suggestion dismissed')
  } catch (err) {
    queue.value = prev // rollback
    queueTotal.value += 1 // badge rollback
    toast.error(failText('Dismiss failed', err))
  } finally {
    acting.value = ''
  }
}

/** queue bulk (T1 under the threshold; the lane's strip confirmed T2):
 *  optimistic removal, hold, Undo restores rows and badge */
function queueBulk(action: 'confirm' | 'dismiss', ids: string[]) {
  const n = ids.length
  if (!n) return
  const prev = queue.value
  const prevTotal = queueTotal.value
  deferred.defer({
    key: `queue-bulk-${action}-${Date.now()}`,
    request: {
      method: 'POST',
      path: `/api/v1/projects/${project.value}/triage/queue/bulk`,
      body: { ids, action },
    },
    apply: () => {
      queue.value = prev.filter((x) => !ids.includes(x.id))
      queueTotal.value = Math.max(0, queueTotal.value - n)
    },
    revert: () => {
      queue.value = prev
      queueTotal.value = prevTotal
    },
    toast: `${n} suggestion${n === 1 ? '' : 's'} ${action === 'confirm' ? 'confirmed' : 'dismissed'}.`,
    onDone: () => void load(),
  })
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
      if (r.kind !== 'mute') next.add(r.id)
    }
    selectedIds.value = next
  } else {
    if (row.kind !== 'mute') toggleRow(row, !selectedIds.value.has(row.id))
    selectAnchor = row.id
  }
}

/** the overlay guard's shell half: the help sheet, the load error
 *  (the list the registry keys would act on is hidden behind it), the
 *  lane's strips and menus, and the open view's own overlays */
function overlayOpen(): boolean {
  if (helpOpen.value || error.value) return true
  if (registryLane.value?.overlayOpen()) return true
  return detailRef.value?.overlayOpen() ?? false
}

/** the DETAIL V2 Esc ladder (F2), one rung per press: the help sheet,
 *  then the lane's open things (its strips and menus), then the open
 *  view's own things (the escClose contract), then full width, then
 *  the detail */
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
  return false
}

/** the ONE window handler: every key routes through the dispatcher.
 *  While the COMPACT SHEET covers the registry, the list keys are
 *  inert (the list is hidden under the overlay — j/k would move a
 *  cursor nobody can see); the detail-context letters stay live (the
 *  sheet IS the detail) and Escape is answered by the drawer itself
 *  plus the ladder below */
function onKeydown(e: KeyboardEvent) {
  runDefectsKeymap(e, {
    moveCursor: (d) => {
      if (compactSheet.value) return
      moveCursor(d)
    },
    openCursorRow: () => {
      if (compactSheet.value) return
      const row = rows.value[cursorIndex.value]
      if (row) onOpenRow(row)
    },
    toggleCursorSelect: (range) => {
      if (compactSheet.value) return
      toggleCursorSelect(range)
    },
    focusSearch: () => {
      if (compactSheet.value) return
      registryLane.value?.focusSearch()
    },
    confirmCursorRow: () => {
      if (compactSheet.value) return
      confirmCursorRow()
    },
    undo: () => deferred.undo(),
    toggleHelp: () => (helpOpen.value = !helpOpen.value),
    toggleFull: () => {
      if (selectionId.value) setFull(!full.value)
    },
    escape: escLadder,
    detailKey: (ev) => detailRef.value?.detailKey(ev) ?? false,
    overlayOpen,
  })
}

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
// The shared SplitDivider carries interaction + style; this shell
// keeps the WIDTH MODEL exactly as the report owns it (V3-A R3): the
// LEFT PANE IN PIXELS — default clamp(340px, 30% of the pane, 460px),
// bounds 240/560 with a 280px detail floor, ←/→ step 32px, positions
// saved under the defects' own key tor.defects.listWidth. The old
// RATIO key (tor.defects-split) retires with this change.
//
// WHEN it persists (the review round's MUST 2 law): a DRAG writes
// only on RELEASE (dragend) — never per pointer move; DISCRETE
// keystrokes (←/→, Home/End) persist immediately, one keystroke is
// one committed intent.
//
// WHAT the default is worth (MUST 1): until the user picks a width
// (fresh visit, or after a reset forgets the pick) the default
// KEEPS FOLLOWING THE PANE — recomputed on mount and on every
// resize, up and down. A pick replaces that: it re-clamps into
// today's bounds and survives the big window again.

const LIST_MIN_PX = 240
const LIST_MAX_PX = 560
const LIST_STEP_PX = 32
const RIGHT_MIN_PX = 280
const SPLIT_KEY = 'tor.defects.listWidth'
const splitEl = ref<HTMLElement | null>(null)
/** the split body's live width (bounds honest on resize) */
const splitWidth = ref(0)

const paneWidth = computed(() => Math.max(1, splitWidth.value || splitEl.value?.clientWidth || 1200))
const splitMax = computed(() =>
  Math.max(LIST_MIN_PX, Math.min(LIST_MAX_PX, paneWidth.value - RIGHT_MIN_PX)),
)
function clampWidth(w: number): number {
  return Math.round(Math.max(LIST_MIN_PX, Math.min(splitMax.value, w)))
}
/** the report's default: clamp(340px, 30%, 460px) of the split body */
function splitDefault(): number {
  return clampWidth(Math.min(460, Math.max(340, paneWidth.value * 0.3)))
}
function storedWidth(): number | null {
  try {
    const v = Number.parseFloat(localStorage.getItem(SPLIT_KEY) ?? '')
    return Number.isFinite(v) ? clampWidth(v) : null
  } catch {
    return null // storage unavailable: the default stands
  }
}
const storedOnLoad = storedWidth()
const listWidth = ref<number>(storedOnLoad ?? splitDefault())
/** whether a pick owns the width: a stored px, or any user gesture
 *  since. While false the default keeps following the pane (MUST 1) */
const userPickedWidth = ref(storedOnLoad !== null)
function persistWidth() {
  try {
    localStorage.setItem(SPLIT_KEY, String(listWidth.value))
  } catch {
    /* no storage — the width still applies for this view */
  }
}
function setListWidth(w: number, persist = true) {
  // every caller is a user gesture (a drag position, an arrow step, a
  // bound): from here on a PICK owns the width — the default stops
  // following the pane (a drag move marks it early; its release
  // persists)
  userPickedWidth.value = true
  listWidth.value = clampWidth(w)
  if (persist) persistWidth()
}

/** SplitDivider events → the px model. A drag position is
 *  pane-relative; persistence lands on RELEASE (dragend), never per
 *  move — the report split's law. The discrete keys (below) persist
 *  per press: each keystroke is one committed intent. */
function onSplitResize(clientX: number) {
  const left = splitEl.value?.getBoundingClientRect().left ?? 0
  setListWidth(clientX - left, false)
}
function onSplitKeyStep(delta: 1 | -1) {
  setListWidth(listWidth.value + delta * LIST_STEP_PX)
}
function onSplitBound(which: 'min' | 'max') {
  setListWidth(which === 'min' ? LIST_MIN_PX : splitMax.value)
}
/** double-click / Enter resets to the default split AND forgets the
 *  stored pick (the report's law): unwritten, the default keeps
 *  following the pane again (MUST 1 — it recomputes on every resize) */
function onSplitReset() {
  userPickedWidth.value = false
  listWidth.value = splitDefault()
  try {
    localStorage.removeItem(SPLIT_KEY)
  } catch {
    /* no storage — the width still resets for this view */
  }
}

/** the width against today's pane: a PICK only re-clamps (it survives
 *  the big window again); no pick means the DEFAULT follows the pane
 * (MUST 1: recompute, never a downward-only clamp) */
function syncWidthToPane() {
  if (userPickedWidth.value) {
    if (listWidth.value > splitMax.value) listWidth.value = splitMax.value
  } else {
    listWidth.value = splitDefault()
  }
}

function onBodyResize() {
  splitWidth.value = splitEl.value?.clientWidth ?? 0
  syncWidthToPane()
}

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
    (confirming.value?.id === selectedSuggestionId.value ? confirming.value : null),
)
const selectedMute = computed(() => mutes.value.find((mu) => mu.id === selectedMuteId.value) ?? null)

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

/** the overview's defect feed (U1): the merged list's defect rows —
 *  the chips filter it, so the pane follows the active filter */
const overviewDefectRows = computed(() => {
  // a KIND chip (Queue/Muted) scopes the list to suggestions/mutes, but
  // the overview's "latest defects" is defect truth: it follows the
  // STATE chips only (else Queue on says "No open defects" over a
  // non-empty Open total)
  const stateOnly = new Set<RegistryChip>(
    [...chips.value].filter((c) => c === 'open' || c === 'closed'),
  )
  return qRows.value
    .filter((r) => r.kind === 'defect' && matchesChips(r, stateOnly))
    .map((r) => r.defect!)
})

/** the sheet's title: the selected row's line-1 name (defect title /
 *  sample message / case name) — the loaded universe answers even
 *  when a filter hides the row from the rendered list */
const sheetTitle = computed(() => {
  const row = allRows.value.find((r) => r.id === selectionId.value)
  return row ? rowTitle(row) : 'Defect details'
})

/** every sheet close path (Back · Escape · backdrop) routes through
 *  the URL law's close — behaves like hardware Back (§2.5 Esc) */
function onSheetClose() {
  closeDetail()
}

/** the sheet's standalone link (the rightbar's ↗ in the wide pane):
 *  the defect subject's chrome-free URL (?nav=0&full=1) — suggestions
 *  and mutes live on the registry route only, so theirs stays disabled
 *  exactly like the pane's button */
function openStandalone() {
  if (!selectedDefectId.value) return
  void router.push({
    name: 'defect-detail',
    params: { ...projectParams(project.value), defectId: selectedDefectId.value },
    query: { ...route.query, nav: '0', full: '1' },
  })
}

/** the right pane element: m10 (the Opus sweep) — in the NARROW stack
 *  (the tier the law keeps) the detail lays out BELOW the list, so a
 *  selection from the list must bring it into view or the tap reads
 *  as dead (the sweep's finding). At COMPACT the sheet owns the
 *  detail (the overlay brings itself into view; the list never
 *  scrolls), at WIDE the pane is beside the list. Motion-safe:
 *  instant under prefers-reduced-motion; row-to-row switches
 *  (prev/next, ←/→) do not re-scroll — the pane is already on screen */
const rightEl = ref<HTMLElement | null>(null)
watch(selectionId, (id, prev) => {
  if (!id || prev) return
  if (!narrow.value) return
  void nextTick(() => {
    const el = rightEl.value
    if (el && typeof el.scrollIntoView === 'function') {
      const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
      el.scrollIntoView({ block: 'start', behavior: reduce ? 'auto' : 'smooth' })
    }
  })
})

onMounted(() => {
  void load()
  splitWidth.value = splitEl.value?.clientWidth ?? 0
  // the pane is REAL now: recompute against today's bounds — a stored
  // pick re-clamps (the px model also clamps at read, storedWidth);
  // with no pick the default is re-derived from the pane (MUST 1: the
  // setup-time fallback no longer sticks)
  syncWidthToPane()
  window.addEventListener('resize', onBodyResize)
  window.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
  window.removeEventListener('resize', onBodyResize)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <!-- the RUN-REPORT ANATOMY (R2/D1 + V3-A R2): FLUSH full-height
       panes on the report grid — the left pane owns the whole header
       (R1: the canvas h1 and subtitle are gone), never lets the page
       scroll (the registry and the right pane each scroll themselves);
       no border, no radius, no shadow on either pane. R4: the root
       carries .tor-type-v1, the report's type scale -->
  <section
    ref="splitEl"
    class="defects tor-type-v1"
    :class="{ 'is-split': splitLayout, 'is-full': fullLayout }"
    data-testid="defect-list"
  >
    <!-- the lane column: the one body area that owns its scroll (the
         pane header, the filter cluster and the rows all live in it) -->
    <div
      v-if="!fullLayout"
      class="def-body"
    >
      <LoadingSkeleton v-if="loading" />
      <ErrorState
        v-else-if="error"
        :message="error.message"
        :guidance="error.guidance"
        @retry="load"
      />
      <!-- the ONE registry (U1): every kind, chip-filtered, one sort -->
      <RegistryLane
        v-else
        ref="registryLane"
        class="def-lane"
        :project="project"
        :rows="rows"
        :chips="chips"
        :chip-counts="chipCounts"
        :total-count="totalCount"
        :page-totals="pageTotals"
        :search="search"
        :filter="filter"
        :filter-error="filterError"
        :cat="cat"
        :override="match === 'override'"
        :sort-key="sortKey"
        :sort-dir="sortDir"
        :selected-ids="selectedIds"
        :selected-row-id="selectionId"
        :cursor-id="cursorId"
        :acting="acting"
        :all-shown-selected="allShownSelected"
        :bulk-mute-cases="bulkMuteCases"
        :bulk-mute-loading="bulkMuteLoading"
        :view="laneView"
        :bare="standalone"
        :timelines="timelines"
        @chip="onChipToggle"
        @chip-clear="onChipClear"
        @update:search="setQ"
        @update:filter="setFilter"
        @update:cat="setCat"
        @toggle-override="setMatchOverride(match !== 'override')"
        @sort="toggleSort"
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
        @open="onOpenRow"
        @primary="onPrimaryRow"
        @set-cursor="(id: string) => (cursorId = id)"
      />
    </div>

    <SplitDivider
      v-if="splitLayout && !fullLayout"
      class="def-split"
      label="Resize the defect registry"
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
         At COMPACT (R6) the pane NEVER carries the detail — the sheet
         owns it — so the pane stays the stacked OVERVIEW under the
         overlay: the page column's layout is IDENTICAL open and
         closed, which is what keeps the list scroll alive (an
         overlay, not a swap — §2.3) ══ -->
    <section
      v-if="splitLayout"
      ref="rightEl"
      class="def-right"
      :class="{ 'def-right-full': fullLayout }"
      aria-label="Defect details"
      data-testid="defect-right"
      @keydown="onRightKeydown"
    >
      <DefectView
        v-if="selectionId && !compact"
        ref="detailRef"
        :project="project"
        :defect-id="selectedDefectId"
        :suggestion="selectedSuggestion"
        :mute="selectedMute"
        :rows="[...openRows, ...closedRows]"
        :pattern-prefill="patternPrefill"
        :open-suggestions="queue"
        :arm="armStrip"
        :acting="acting"
        :attached-result-id="attachedResultId"
        :full="full || standalone"
        :standalone="standalone"
        :pager-text="pagerText"
        :pager-index="pagerIndex"
        :row-count="rows.length"
        @changed="() => void load()"
        @prefill-consumed="patternPrefill = null"
        @review-queue="setChips(new Set(['queue']))"
        @confirm="confirmSuggestion"
        @dismiss="dismissSuggestion"
        @demute="liftMute"
        @open-defect="openDefect"
        @prev="goNeighbor(-1)"
        @next="goNeighbor(1)"
        @close="closeDetail()"
        @toggle-full="setFull(!full)"
      />
      <div
        v-else
        class="def-scroll"
        data-testid="defect-detail-scroll"
      >
        <DefectsOverview
          :rows="overviewDefectRows"
          :open-rows="openRows"
          :lifecycle="chips.has('closed') && !chips.has('open') ? 'closed' : 'open'"
          :open-total="openTotal"
          :closed-total="closedTotal"
          :queue-total="queueTotal"
          :mutes-total="mutesTotal"
          :timelines="timelines"
          @open="openDefect"
          @filter="onOverviewFilter"
          @table="view = 'table'"
          @run="(id: string) => router.push({ name: 'testrun-report', params: { ...projectParams(project), testrunId: id } })"
        />
      </div>
    </section>

    <!-- ══ the COMPACT detail SHEET (R6, §2.3/§2.4): the registry is the
         page; a selection pushes the detail as the full-screen drawer
         whose header is Back · title · the rightbar's pager cluster.
         Open = the URL (the composable's push/replace law); every
         close path routes to closeDetail() so hardware Back, the Back
         button and Escape all land in the same place; the list under
         the overlay never unmounts, so its scroll survives ══ -->
    <DetailSheet
      v-if="compact"
      :open="compactSheet"
      :title="sheetTitle"
      label="Defect details"
      @close="onSheetClose"
      @pane-keydown="onRightKeydown"
    >
      <template #actions>
        <template v-if="selectionId">
          <span
            class="rp-pager-pos tor-nums"
            data-testid="defect-pager-pos"
          >{{ pagerText }}</span>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="pagerIndex <= 0"
            title="Previous row (←)"
            aria-label="Previous row"
            data-testid="defect-prev"
            @click="goNeighbor(-1)"
          >
            <TorIcon
              name="chevron-up"
              :size="15"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="pagerIndex < 0 || pagerIndex >= rows.length - 1"
            title="Next row (→)"
            aria-label="Next row"
            data-testid="defect-next"
            @click="goNeighbor(1)"
          >
            <TorIcon
              name="chevron-down"
              :size="15"
            />
          </button>
          <span class="rp-right-sep" />
          <button
            type="button"
            class="rp-iconbtn"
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
        :acting="acting"
        :attached-result-id="attachedResultId"
        :full="full || standalone"
        :standalone="standalone"
        :sheet="true"
        :pager-text="pagerText"
        :pager-index="pagerIndex"
        :row-count="rows.length"
        @changed="() => void load()"
        @prefill-consumed="patternPrefill = null"
        @review-queue="setChips(new Set(['queue']))"
        @confirm="confirmSuggestion"
        @dismiss="dismissSuggestion"
        @demute="liftMute"
        @open-defect="openDefect"
        @prev="goNeighbor(-1)"
        @next="goNeighbor(1)"
        @close="closeDetail()"
        @toggle-full="setFull(!full)"
      />
    </DetailSheet>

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

/* narrow screens (the report's 980px rule): one column, the browser
 * is the surface, the divider has no pane pair. FX-3 (M1): the route
 * is UNCAPPED like the report's, so .content no longer scrolls
 * (overflow: hidden, padding 0), and at the NARROW tier (<=1023) the
 * VIEW owns the
 * scroll: the stacked list-above-detail posture stays reachable
 * (at wide widths nothing changes: the panes still scroll
 * themselves, the page never scrolls) */
/* the tier line (Block 0 R1, lib/viewport.ts) — was 980px */
@media (max-width: 1023px) {
  .defects {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    overflow-y: auto;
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
  .def-right {
    margin-top: var(--tor-space-3);
    min-height: 320px;
  }
  .defects.is-full .def-right {
    margin-top: 0;
    min-height: 0;
  }
  .def-scroll {
    overflow-y: visible;
  }
}

/* ── the compact sheet's action cluster (R6): detail-chrome.css (the
 *    scoped import above) carries .rp-iconbtn; these two ride with
 *    the pane's own bar grammar (DefectView keeps its copies for the
 *    wide pane) ── */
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
