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
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope, Mute } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import SplitDivider from '@/components/report/SplitDivider.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import DefectView from '@/components/defects/DefectView.vue'
import DefectsOverview from '@/components/defects/overview/DefectsOverview.vue'
import KeyboardHelp from '@/components/defects/KeyboardHelp.vue'
import type { MuteCaseRow } from '@/components/defects/MuteDefectCases.vue'
import {
  countForChip,
  matchesChips,
  queueConfirmNeedsStrip,
  rowSearchText,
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

const toast = useToastStore()
const router = useRouter()
const route = useRoute()

const {
  project,
  chips,
  q: search,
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

const loading = ref(true)
/** skeleton rows only on the FIRST load: action-triggered reloads swap
 *  data in place (unmounting the panes would also kill toast actions
 *  that hand work back to mounted components, e.g. the split flow's
 *  Review jump) */
const loadedOnce = ref(false)
const error = ref<Error | null>(null)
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
 *  embed rule) */
const standalone = computed(() => route.query.nav === '0')
const fullLayout = computed(() => !!selectionId.value && (full.value || standalone.value))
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

/** the merged list, chip-filtered and sorted by the menu (U1: the three
 *  lanes' content in ONE list ordered by the sort menu) */
const rows = computed(() => {
  const filtered = qRows.value.filter((r) => matchesChips(r, chips.value))
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...filtered].sort((a, b) => {
    const va = sortValueOf(a, sortKey.value)
    const vb = sortValueOf(b, sortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
})

// --- the chip counts (U3): per-chip, one source with the envelopes -----
//
// Single-chip sets (the un-searched base case) read the SERVER totals
// (honest past the fetch caps); composed sets (kind × state, or any
// search) count the loaded rows they would select — the badge and the
// list then agree on exactly what is shown. Total always sums the
// envelopes (or counts the loaded rows under a search).

const chipCounts = computed<Record<RegistryChip, number>>(() => {
  const base = !search.value
  return {
    open: base && !composed('open') ? openTotal.value : countForChip(qRows.value, chips.value, 'open'),
    closed: base && !composed('closed') ? closedTotal.value : countForChip(qRows.value, chips.value, 'closed'),
    queue: base && !composed('queue') ? queueTotal.value : countForChip(qRows.value, chips.value, 'queue'),
    muted: base && !composed('muted') ? mutesTotal.value : countForChip(qRows.value, chips.value, 'muted'),
  }
  /** would this chip compose with anything else? (a lone chip reads its
   *  envelope; anything composed counts the loaded rows) */
  function composed(chip: RegistryChip): boolean {
    return chips.value.size > (chips.value.has(chip) ? 1 : 0)
  }
})

const totalCount = computed(() =>
  search.value ? qRows.value.length : openTotal.value + closedTotal.value + queueTotal.value + mutesTotal.value,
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
  try {
    const [q, open, closed, m] = await Promise.all([
      api<ListEnvelope<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25 },
      }).catch((): ListEnvelope<SignatureSuggestion> => ({ data: [] })),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 30, state: 'open', ...(search.value ? { q: search.value } : {}) },
      }).catch((): ListEnvelope<SignatureDefect> => ({ data: [] })),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 60, state: 'closed', ...(search.value ? { q: search.value } : {}) },
      }).catch((): ListEnvelope<SignatureDefect> => ({ data: [] })),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { limit: 10 },
      }).catch((): ListEnvelope<Mute> => ({ data: [] })),
    ])
    queue.value = q.data
    queueTotal.value = q.page?.total ?? q.data.length
    openRows.value = open.data
    openTotal.value = open.page?.total ?? open.data.length
    closedRows.value = closed.data
    closedTotal.value = closed.page?.total ?? closed.data.length
    mutes.value = m.data
    mutesTotal.value = m.page?.total ?? m.data.length
    // selection survives reloads only for rows still loaded (any kind)
    const shown = new Set(allRows.value.map((r) => r.id))
    selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
    if (selectedSuggestionId.value && !queue.value.some((sg) => sg.id === selectedSuggestionId.value))
      selectedSuggestionId.value = ''
    if (selectedMuteId.value && !mutes.value.some((mu) => mu.id === selectedMuteId.value))
      selectedMuteId.value = ''
    if (selectedDefectId.value) {
      const known = [...openRows.value, ...closedRows.value].some((d) => d.id === selectedDefectId.value)
      if (!known) selectedDefectId.value = ''
    }
  } catch (err) {
    error.value = err as Error
  } finally {
    loadedOnce.value = true
    loading.value = false
  }
}

watch(search, () => {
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
      toast.error(`Bulk action failed: ${(err as Error).message}`)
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
    toast.error(`Category change failed: ${(err as Error).message}`)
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
    toast.error(`${merging ? 'Merge' : 'Confirm'} failed: ${(err as Error).message}`)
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
    toast.error(`Dismiss failed: ${(err as Error).message}`)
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
    toast.error(`Demute failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- the §2.5 keyboard map (view half) ----------------------------------------------
//
// The detail-context keys (a/f/v/i/m/e/r/s) live in DefectView, mounted
// only when a subject is open. This shell owns: the registry keys (j/k,
// Enter, x, Shift+X, /), z (undo the pending T1), ? (the cheat sheet),
// Shift+F (full width), Esc (the LADDER: the view's open strip or
// popover first, then full width, then the detail). The g-prefix lane
// keys retired with the lanes (U1). Keys are inert while focus is in
// an input.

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
  // roving focus: the row's open button takes it, so Enter is native
  registryLane.value?.focusRow(i)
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

function inEditable(t: EventTarget | null): boolean {
  return (
    t instanceof HTMLElement &&
    (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
  )
}

/** Enter's grid meaning yields to the control the focus sits on: a
 *  focused button/link/tab/summary activates itself (the browser's
 *  native Enter), never the cursor row. Letter keys keep their grid
 *  meaning from buttons — j/k must keep moving after focusing a row. */
function onInteractiveTarget(t: EventTarget | null): boolean {
  return (
    t instanceof HTMLElement &&
    t.closest('button, a[href], [role="button"], [role="tab"], select, summary') !== null
  )
}

function onKeydown(e: KeyboardEvent) {
  if (inEditable(e.target)) return
  // browser/OS combos pass through untouched: Ctrl+F finds, Ctrl+Z is
  // the browser's undo, Ctrl+C/V copy/paste (Shift stays live — '?' and
  // Shift+X ride it)
  if (e.ctrlKey || e.metaKey || e.altKey) return
  const k = e.key
  if (k === '?') {
    helpOpen.value = !helpOpen.value
    e.preventDefault()
    return
  }
  if (k === 'Escape') {
    if (helpOpen.value) {
      helpOpen.value = false
      e.preventDefault()
      return
    }
    if (selectionId.value) {
      // the DETAIL V2 Esc ladder: an open strip or popover (the view's
      // own things) → full width → the detail
      if (detailRef.value?.escClose()) {
        e.preventDefault()
        return
      }
      if (full.value) {
        setFull(false)
        e.preventDefault()
        return
      }
      closeDetail()
      e.preventDefault()
    }
    return
  }
  // Shift+F toggles the in-place full width (DETAIL V2 F2)
  if (k === 'F') {
    if (selectionId.value) setFull(!full.value)
    e.preventDefault()
    return
  }
  if (k === 'z') {
    deferred.undo()
    e.preventDefault()
    return
  }
  // the occurrences keys ([ ] o c b): REGISTERED but inert until S3
  // mounts their surfaces — the feature-check law forbids placeholder
  // noise (no toast, no preventDefault, nothing)
  if (k === '[' || k === ']' || k === 'o' || k === 'c' || k === 'b') return
  if (k === 'j') {
    moveCursor(1)
    e.preventDefault()
  } else if (k === 'k') {
    moveCursor(-1)
    e.preventDefault()
  } else if (k === 'Enter') {
    if (onInteractiveTarget(e.target)) return // the control's own activation wins
    const row = rows.value[cursorIndex.value]
    if (row) onOpenRow(row)
    e.preventDefault()
  } else if (k === 'x') {
    toggleCursorSelect(false)
    e.preventDefault()
  } else if (k === 'X') {
    toggleCursorSelect(true)
    e.preventDefault()
  } else if (k === '/') {
    registryLane.value?.focusSearch()
    e.preventDefault()
  }
}

// --- the registry|detail resizable split (the split-separator law) -------------------
//
// The shared SplitDivider carries interaction + style (report-ux-
// refinements item 1); this shell keeps the RATIO model + persistence,
// the same width law as the report and compare splits: min 240px on
// the list, 280px on the detail, and a 560px cap on the list.

const DEFAULT_SPLIT = 0.55
const SPLIT_KEY = 'tor.defects-split'
const LIST_MIN_PX = 240
const LIST_MAX_PX = 560
const RIGHT_MIN_PX = 280
const splitEl = ref<HTMLElement | null>(null)
/** the split body's live width (aria + bounds honest on resize) */
const splitWidth = ref(0)

function loadSplit(): number {
  try {
    const v = Number(localStorage.getItem(SPLIT_KEY))
    return Number.isFinite(v) && v > 0.15 && v < 0.85 ? v : DEFAULT_SPLIT
  } catch {
    return DEFAULT_SPLIT
  }
}

const split = ref(loadSplit())

function splitBounds(): { min: number; max: number } {
  const w = Math.max(1, splitWidth.value || splitEl.value?.clientWidth || 1200)
  const min = Math.min(0.5, LIST_MIN_PX / w)
  const max = Math.max(min, Math.min(0.85, LIST_MAX_PX / w, 1 - RIGHT_MIN_PX / w))
  return { min, max }
}

function clampSplit(v: number): number {
  const { min, max } = splitBounds()
  return Math.max(min, Math.min(max, v))
}

function setSplit(v: number, persist = true) {
  split.value = clampSplit(v)
  if (persist) {
    try {
      localStorage.setItem(SPLIT_KEY, String(split.value))
    } catch {
      /* unreadable storage: the session split still works */
    }
  }
}

/** SplitDivider events → the ratio model. Drag positions persist on
 *  RELEASE (dragend), never per move — the report split's law. */
function onSplitResize(clientX: number) {
  if (!splitEl.value) return
  const r = splitEl.value.getBoundingClientRect()
  setSplit((clientX - r.left) / Math.max(1, r.width), false)
}
function onSplitKeyStep(delta: 1 | -1) {
  setSplit(split.value + delta * 0.02)
}
function onSplitBound(which: 'min' | 'max') {
  setSplit(which === 'min' ? splitBounds().min : splitBounds().max)
}
function onSplitDragEnd() {
  try {
    localStorage.setItem(SPLIT_KEY, String(split.value))
  } catch {
    /* no storage — the session split still works */
  }
}

const splitPct = computed(() => Math.round(split.value * 100))
const ariaSplitMin = computed(() => Math.round(splitBounds().min * 100))
const ariaSplitMax = computed(() => Math.round(splitBounds().max * 100))
/** the registry's grid track: a PERCENT of the body width so the divider
 *  sits exactly under the pointer (fr shares would redistribute) */
const registryCol = computed(() => `minmax(${LIST_MIN_PX}px, ${(split.value * 100).toFixed(2)}%)`)

function onBodyResize() {
  splitWidth.value = splitEl.value?.clientWidth ?? 0
  split.value = clampSplit(split.value)
}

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

onMounted(() => {
  void load()
  splitWidth.value = splitEl.value?.clientWidth ?? 0
  // a ratio saved at a different width obeys TODAY's bounds on load —
  // without this, 0.65 saved at 800px renders a ~1235px list pane at
  // 1900px until the first manual resize clamps it
  split.value = clampSplit(split.value)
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
  <!-- the RUN-REPORT ANATOMY (R2/D1): the left column owns the page
       header and never lets the page scroll — the registry and the
       right pane each scroll themselves; the divider and the right
       pane span the full height -->
  <section
    ref="splitEl"
    class="defects"
    :class="{ 'is-split': splitLayout, 'is-full': fullLayout }"
    data-testid="defect-list"
  >
    <!-- the ONE page header (A1): hidden at full width — the list pane
         (its owner) hides with it; the standalone width never had it -->
    <header
      v-if="!fullLayout"
      class="def-head"
    >
      <div class="def-titles">
        <h1 class="title">
          Defects
        </h1>
        <p class="subtitle">
          One registry: defects, triage suggestions and mutes, filtered by status.
          Confirm suggestions, move defects through their states, demute cases:
          every action states its consequence first.
        </p>
      </div>
    </header>

    <!-- the lane column: the one body area that owns its scroll -->
    <div
      v-if="!fullLayout"
      class="def-body"
    >
      <LoadingSkeleton v-if="loading" />
      <ErrorState
        v-else-if="error"
        :message="error.message"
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
        :timelines="timelines"
        @chip="onChipToggle"
        @chip-clear="onChipClear"
        @update:search="setQ"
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
        @open="onOpenRow"
        @primary="onPrimaryRow"
        @set-cursor="(id: string) => (cursorId = id)"
      />
    </div>

    <SplitDivider
      v-if="splitLayout && !fullLayout"
      class="def-split"
      label="Resize the defect registry"
      :min="ariaSplitMin"
      :max="ariaSplitMax"
      :now="splitPct"
      testid="defects-split"
      @resize="onSplitResize"
      @key="onSplitKeyStep"
      @bound="onSplitBound"
      @dragend="onSplitDragEnd"
      @reset="setSplit(DEFAULT_SPLIT)"
    />

    <!-- ══ RIGHT: the DETAIL V2 view — ONE component for every subject
         kind (defect | suggestion | mute), its own right bar (pager ·
         sep · Full size · Open standalone · Close), self-scrolling;
         the OVERVIEW shows when nothing is selected (the owner's
         ruling). At full width (?full=1, F2) this pane spans the whole
         content area — the list hides, the shell stays ══ -->
    <section
      v-if="splitLayout"
      class="def-right"
      :class="{ 'def-right-full': fullLayout }"
      aria-label="Defect details"
      data-testid="defect-right"
      @keydown="onRightKeydown"
    >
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
          @run="(id: string) => router.push({ name: 'testrun-report', params: { project: project, testrunId: id } })"
        />
      </div>
    </section>

    <KeyboardHelp
      :open="helpOpen"
      @close="helpOpen = false"
    />
  </section>
</template>

<style scoped>
/* the run-report anatomy: a two-column grid whose panes scroll
 * themselves (the page never scrolls); the right pane and the divider
 * span the full height, the header belongs to the LEFT column only */
.defects {
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  row-gap: var(--tor-space-3);
  height: 100%;
  min-height: 0;
  position: relative;
}
.defects.is-split {
  grid-template-columns: v-bind(registryCol) var(--tor-split-track) minmax(280px, 1fr);
}
/* DETAIL V2 F2: the in-place FULL width — the list pane (and its
 * header) hide, the view takes the whole content area; the app shell
 * stays (ruling Q1: never a modal). Grid column change is instant:
 * layout is never animated */
.defects.is-full {
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  row-gap: 0;
}
.defects.is-full .def-right {
  grid-column: 1;
  border: 0;
  border-radius: 0;
  box-shadow: none;
  background: none;
  overflow: visible;
}
.def-head {
  grid-column: 1;
  min-width: 0;
}
.def-titles {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-bottom: var(--tor-space-3);
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 70ch;
}

/* the lane column: RegistryLane owns its card + inner scroll */
.def-body {
  grid-column: 1;
  grid-row: 2;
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
  grid-row: 1 / -1;
}
.def-right {
  grid-column: 3;
  grid-row: 1 / -1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  box-shadow: var(--tor-shadow-sm);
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

/* narrow screens: the stacked fallback — one column, the browser is
 * the surface (the page may scroll), the divider has no pane pair */
@media (max-width: 1080px) {
  .defects {
    display: flex;
    flex-direction: column;
    height: auto;
  }
  .defects.is-full {
    /* full width keeps its own single-row posture even on narrow
     * viewports: the detail IS the page then */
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
</style>
