<script setup lang="ts">
/**
 * DefectsView — the SHELL (openspec add-defect-view-refactoring §2.3,
 * S1 + S2; R2/D1 for the anatomy): the RUN-REPORT anatomy the owner
 * ratified — a left list pane that owns the page header (title, the
 * Defects · Queue · Mutes tabs) with rows that scroll themselves, a
 * right pane that carries the prev/next pager and scrolls itself, and
 * the URL<->state sync (useDefectsRoute). What crosses lanes:
 *
 *   - ONE deferred-action engine (T1: optimistic + 6 s hold + true
 *     Undo) provided to every child, so a second T1 action anywhere
 *     flushes the first; flush is wired to route leave and pagehide;
 *   - the §2.5 keyboard map (the detail-context keys live in
 *     DefectDetail; this shell owns registry, lanes, z, g, ?, Esc);
 *   - the bulk actions (registry transitions/category/merge-two/mute,
 *     queue confirm/dismiss) with the 10-row T1/T2 threshold;
 *   - the batched timeline feed (S0 GET /defects/timeline) — ONE fetch
 *     feeding every registry-row sparkline AND the overview's plot.
 *
 * The right pane carries D2's DefectDetail, which FILLS it
 * (height:100%/overflow:hidden, its header + tab bar fixed, the tab
 * body scrolling itself — not a sticky child of .def-scroll) and,
 * when nothing is selected, the OVERVIEW (the owner's ruling — not
 * the full table; the full-width sortable table stays one toggle
 * away, because the ruling replaced only the default).
 */
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope, Mute } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import TorIcon from '@/components/TorIcon.vue'
import SplitDivider from '@/components/report/SplitDivider.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import DefectDetail from '@/components/defects/DefectDetail.vue'
import DefectsOverview from '@/components/defects/overview/DefectsOverview.vue'
import QueueLane from '@/components/defects/QueueLane.vue'
import MutesLane from '@/components/defects/MutesLane.vue'
import KeyboardHelp from '@/components/defects/KeyboardHelp.vue'
import type { MuteCaseRow } from '@/components/defects/MuteDefectCases.vue'
import { runClientMerge } from '@/components/defects/workflow'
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
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import { DEFERRED_ACTION_KEY, useDeferredAction } from '@/composables/useDeferredAction'

const toast = useToastStore()
const router = useRouter()

const {
  project,
  tab,
  tabFromUrl,
  life: lifecycle,
  q: search,
  sortKey,
  sortDir,
  s: selected,
  defectId: selectedDefectId,
  setTab,
  setLife,
  setQ,
  toggleSort,
  setS,
  openDefect,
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

// badge counts: list envelopes' page.total (the truth), never the capped
// fetched-page length — 'Queue 25 forever' was the fetch cap leaking in.
const queueTotal = ref(0)
const openTotal = ref(0)
const closedTotal = ref(0)
const mutesTotal = ref(0)

const tabs = computed(() => [
  { key: 'defects' as const, label: 'Defects', count: openTotal.value, testid: 'triage-tab-defects', keys: 'g d' },
  { key: 'queue' as const, label: 'Queue', count: queueTotal.value, testid: 'triage-tab-queue', keys: 'g q' },
  { key: 'mutes' as const, label: 'Mutes', count: mutesTotal.value, testid: 'triage-tab-mutes', keys: 'g m' },
])

// --- the registry's anatomy (R2/D1): overview default, table behind a
//     toggle; a selection always forces the list|detail split ----------

/** 'list' | 'table' for the UNSELECTED defects lane; the default is the
 *  split with the OVERVIEW (owner ruling) — the full-width sortable
 *  table is the explicit alternative, never the landing */
const view = ref<'list' | 'table'>('list')

/** split = list|detail (a defect is open) or list|overview (nothing is
 *  selected, table not toggled). The table view spans full width, but a
 *  selection from it drops back into the split with the list anatomy */
const splitLayout = computed(() =>
  tab.value === 'defects' && (!!selectedDefectId.value || view.value === 'list'),
)
/** the lane's anatomy: a selected defect forces the two-line rows (the
 *  table cannot live in a 240px pane) */
const laneView = computed<'list' | 'table'>(() =>
  selectedDefectId.value ? 'list' : view.value,
)

// --- defects registry (master) ----------------------------------------------------

/** Open shows the open set; Closed fetches the server's closed set
 *  (state=closed — fixed|verified|invalid) with its own page: the badge
 *  reads page.total (server truth), so >60-closed projects show the
 *  honest count over an honestly-paged table. */
const openRows = ref<SignatureDefect[]>([])
const closedRows = ref<SignatureDefect[]>([])
let searchTimer: ReturnType<typeof setTimeout> | null = null

const selectedIds = ref<Set<string>>(new Set())

/** the queue's open fingerprint suggestions: the PatternEditor's absorb
 *  (broaden) preview feed */
const queue = ref<SignatureSuggestion[]>([])
const mutes = ref<Mute[]>([])

/** the pre-merged pattern handed to the target's PatternEditor by a
 *  Broaden-pattern toast (§1.3 #2); consumed on open */
const patternPrefill = ref<SignaturePattern | null>(null)

const sortValue = (d: SignatureDefect, k: RegistrySortKey): string | number => {
  switch (k) {
    case 'title':
      return d.title.toLowerCase()
    case 'category':
      return d.category
    case 'occurrences':
      return d.occurrences
    case 'cases':
      return d.caseCount ?? 0
    case 'age':
      return d.createdAt
    case 'lastFound':
      return d.lastOccurrenceAt ?? d.updatedAt
    case 'updated':
      return d.updatedAt
  }
}

const rows = computed(() => {
  const base = lifecycle.value === 'open' ? openRows.value : closedRows.value
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...base].sort((a, b) => {
    const va = sortValue(a, sortKey.value)
    const vb = sortValue(b, sortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
})

function toggleRow(d: SignatureDefect, on: boolean) {
  const next = new Set(selectedIds.value)
  if (on) next.add(d.id)
  else next.delete(d.id)
  selectedIds.value = next
}

const allShownSelected = computed(
  () => rows.value.length > 0 && rows.value.every((d) => selectedIds.value.has(d.id)),
)

function toggleAll(on: boolean) {
  selectedIds.value = on ? new Set(rows.value.map((d) => d.id)) : new Set()
}

// --- the batched timeline feed (S0): rows' sparklines + the overview ------

const timelines = ref<DefectTimelines>({})
let timelineSeq = 0

async function loadTimelines() {
  const ids = rows.value.map((d) => d.id).slice(0, TIMELINE_IDS_CAP)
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
 *  a real membership change (lifecycle switch, search, a >cap
 *  reorder) refires the endpoint, never a bare re-sort. The overview's
 *  plot caption counts THIS set, never rows.length (60 closed rows
 *  would claim 60 while the feed carries 50). */
const timelineIdKey = computed(() =>
  [...rows.value.map((d) => d.id).slice(0, TIMELINE_IDS_CAP)].sort().join(','),
)
watch(timelineIdKey, () => void loadTimelines())

// --- the lanes' shared data --------------------------------------------------------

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
    // DEFAULT TO THE WORK (ux-overhaul P2): a bare landing with zero open
    // defects but a non-empty triage queue opens on Queue — the tab with
    // the decision waiting, never an empty registry plus a buried badge
    if (!tabFromUrl && tab.value === 'defects' && openTotal.value === 0 && queueTotal.value > 0) {
      setTab('queue')
    }
    if (selected.value && !queue.value.some((s) => s.id === selected.value)) {
      selected.value = queue.value[0]?.id ?? ''
    }
    // selection survives reloads only for rows still shown
    const shown = new Set([...openRows.value, ...closedRows.value].map((d) => d.id))
    selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
    if (selectedDefectId.value && !shown.has(selectedDefectId.value)) selectedDefectId.value = ''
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
watch(queue, (q) => {
  if (!q.some((s) => s.id === selected.value)) selected.value = q[0]?.id ?? ''
})

// --- the right pane's pager (A1): prev/next + n / total over the FILTERED
//     list, exactly like the report; ←/→ drive it from the pane, [ and ]
//     stay registered for S3's occurrences -------------------------------

const pagerIndex = computed(() => rows.value.findIndex((d) => d.id === selectedDefectId.value))
const pagerText = computed(() =>
  pagerIndex.value >= 0
    ? `${pagerIndex.value + 1} / ${rows.value.length}`
    : `${rows.value.length} defect${rows.value.length === 1 ? '' : 's'}`,
)

function goNeighbor(delta: 1 | -1) {
  if (!selectedDefectId.value) return
  const next = rows.value[pagerIndex.value + delta]
  if (next) openDefect(next.id)
}

/** ←/→ inside the right pane walk the filtered list; fields and tab
 *  strips own their arrows (the report's exact posture) */
function onRightKeydown(e: KeyboardEvent) {
  if (!selectedDefectId.value) return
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
  const targets = rows.value.filter((d) => selectedIds.value.has(d.id))
  if (!targets.length) return
  const ids = targets.map((d) => d.id)
  const n = ids.length
  const before = new Map(targets.map((d) => [d.id, d.state] as const))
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
          { label: 'Open the list', run: () => setTab('defects') },
        )
    } catch (err) {
      toast.error(`Bulk action failed: ${(err as Error).message}`)
    }
    void load()
  }
  if (immediate) {
    for (const d of targets) d.state = to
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
      for (const d of targets) d.state = to
      selectedIds.value = new Set()
    },
    revert: () => {
      for (const d of targets) d.state = before.get(d.id) ?? d.state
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

/** merge-two from the bulk bar: the same ordered client composition the
 *  detail's MergeDefects runs (S0's atomic endpoint replaces both) */
async function bulkMerge(source: SignatureDefect, target: SignatureDefect) {
  acting.value = 'bulk'
  try {
    const res = await runClientMerge(project.value, source, target, true)
    if (res.reason === 'opposite-wildcards') {
      toast.info(
        `Not merged into one pattern: "${target.title}" was NOT broadened (the shapes' wildcard sides cannot combine honestly). Its occurrences re-entered triage.`,
      )
    } else {
      toast.success(
        `Merged into "${target.title}": its occurrences re-matched. "${source.title}" no longer matches.`,
      )
    }
    selectedIds.value = new Set()
    void load()
  } catch (err) {
    const e = err as Error & { stage?: string }
    if (e.stage === 'void')
      toast.error(
        `"${target.title}" was broadened but "${source.title}" still matches. Retry merge or clear "${target.title}"'s override.`,
      )
    else toast.error(`Merge failed: ${e.message}`)
    void load()
  } finally {
    acting.value = ''
  }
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

// --- queue actions ----------------------------------------------------------------

async function confirmSuggestion(s: SignatureSuggestion) {
  acting.value = s.id
  const prev = queue.value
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
    } else if (merging && out.defectId) {
      // §1.3 #2 after: the Broaden pattern hand-off (pre-merged shape)
      const src = s.signature ? generatePatterns(s.signature) : null
      const tgt = out.defect ? effectivePattern(out.defect) : null
      const merged = src && tgt ? mergePatterns(tgt, src) : null
      toast.success(`Attached to "${title}". The fingerprint is untouched.`, {
        label: 'Broaden pattern',
        run: () => {
          if (merged) patternPrefill.value = merged
          openDefect(out.defectId!)
        },
      })
    } else if (creating) {
      // §1.3 #1 after: Defect "<title>" created. Open
      toast.success(`Defect "${title}" created.`, {
        label: 'Open',
        run: () => {
          if (out.defectId) openDefect(out.defectId)
        },
      })
    } else {
      toast.success(`Case linked to "${title}".`)
    }
    void load() // defects registry grew
  } catch (err) {
    queue.value = prev // rollback
    toast.error(`${merging ? 'Merge' : 'Confirm'} failed: ${(err as Error).message}`)
  } finally {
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

// --- mutes --------------------------------------------------------------------------

async function liftMute(m: Mute) {
  acting.value = m.id
  const prev = mutes.value
  mutes.value = prev.filter((x) => x.id !== m.id) // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/mutes/${m.id}`, { method: 'DELETE' })
    toast.success(`Mute lifted${m.caseName ? `: ${m.caseName}` : ''}`)
  } catch (err) {
    mutes.value = prev // rollback
    toast.error(`Unmute failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- the §2.5 keyboard map (view half) ----------------------------------------------
//
// The detail-context keys (a/f/v/i/m/e/r) live in DefectDetail, mounted
// only when a defect is open. This shell owns: the registry keys (j/k,
// Enter, x, Shift+X, /), the lane keys (g d/q/m), z (undo the pending
// T1), ? (the cheat sheet), Esc (close the detail), and the occurrence
// keys' S3 hint. Keys are inert while focus is in an input.

const helpOpen = ref(false)
const cursorId = ref('')
let gPending = false
let gTimer: ReturnType<typeof setTimeout> | null = null
const registryLane = ref<InstanceType<typeof RegistryLane> | null>(null)
/** the last row x selected (the Shift+X range anchor) */
let selectAnchor = ''

const cursorIndex = computed(() => {
  const i = rows.value.findIndex((d) => d.id === cursorId.value)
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
    const a = rows.value.findIndex((d) => d.id === selectAnchor)
    const b = cursorIndex.value
    const [lo, hi] = a < 0 ? [b, b] : a < b ? [a, b] : [b, a]
    const next = new Set(selectedIds.value)
    for (let i = lo; i <= hi; i++) next.add(rows.value[i]!.id)
    selectedIds.value = next
  } else {
    toggleRow(row, !selectedIds.value.has(row.id))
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
    if (selectedDefectId.value) {
      closeDetail()
      e.preventDefault()
    }
    return
  }
  // the g-prefix lane keys (g d / g q / g m)
  if (gPending) {
    gPending = false
    if (gTimer) clearTimeout(gTimer)
    if (k === 'd') setTab('defects')
    else if (k === 'q') setTab('queue')
    else if (k === 'm') setTab('mutes')
    e.preventDefault()
    return
  }
  if (k === 'g') {
    gPending = true
    if (gTimer) clearTimeout(gTimer)
    gTimer = setTimeout(() => (gPending = false), 900)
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
  if (tab.value === 'defects') {
    if (k === 'j') {
      moveCursor(1)
      e.preventDefault()
    } else if (k === 'k') {
      moveCursor(-1)
      e.preventDefault()
    } else if (k === 'Enter') {
      if (onInteractiveTarget(e.target)) return // the control's own activation wins
      const row = rows.value[cursorIndex.value]
      if (row) openDefect(row.id)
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
  if (gTimer) clearTimeout(gTimer)
  window.removeEventListener('resize', onBodyResize)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <!-- the RUN-REPORT ANATOMY (R2/D1): the left column owns the page
       header and never lets the page scroll — the lanes and the right
       pane each scroll themselves; the divider and the right pane span
       the full height -->
  <section
    ref="splitEl"
    class="defects"
    :class="{ 'is-split': splitLayout }"
    data-testid="defect-list"
  >
    <!-- the ONE page header (A1): title + the count-badged lane tabs -->
    <header class="def-head">
      <div class="def-titles">
        <h1 class="title">
          Defects
        </h1>
        <p class="subtitle">
          Confirm failure-signature suggestions, move defects through their states, lift mutes:
          every action states its consequence first.
        </p>
      </div>
      <div
        class="tabs"
        role="tablist"
        aria-label="Defects sections"
      >
        <button
          v-for="t in tabs"
          :key="t.key"
          class="tab"
          type="button"
          role="tab"
          :aria-selected="tab === t.key"
          :aria-keyshortcuts="t.keys"
          :data-testid="t.testid"
          @click="setTab(t.key)"
        >
          {{ t.label }}
          <span
            class="tab-count tor-nums"
            :class="{ zero: !t.count }"
          >{{ t.count }}</span>
        </button>
      </div>
    </header>

    <!-- the lane column: the one body area that owns its scroll -->
    <div class="def-body">
      <LoadingSkeleton v-if="loading" />
      <ErrorState
        v-else-if="error"
        :message="error.message"
        @retry="load"
      />
      <!-- DEFECTS: the registry (list rows beside the detail/overview,
           or the full-width table behind the toggle) -->
      <RegistryLane
        v-else-if="tab === 'defects'"
        ref="registryLane"
        class="def-lane"
        :project="project"
        :rows="rows"
        :lifecycle="lifecycle"
        :open-total="openTotal"
        :closed-total="closedTotal"
        :search="search"
        :sort-key="sortKey"
        :sort-dir="sortDir"
        :selected-ids="selectedIds"
        :selected-defect-id="selectedDefectId"
        :cursor-id="cursorId"
        :acting="acting"
        :all-shown-selected="allShownSelected"
        :bulk-mute-cases="bulkMuteCases"
        :bulk-mute-loading="bulkMuteLoading"
        :view="laneView"
        :timelines="timelines"
        @life="setLife"
        @update:search="setQ"
        @sort="toggleSort"
        @view="(v: 'list' | 'table') => (view = v)"
        @toggle-row="toggleRow"
        @toggle-all="toggleAll"
        @bulk-transition="bulkTransition"
        @bulk-transition-now="(to: string) => bulkTransition(to, true)"
        @bulk-category="bulkCategory"
        @bulk-merge="bulkMerge"
        @bulk-mute-open="openBulkMute"
        @bulk-mute-done="onBulkMuteDone"
        @clear="selectedIds = new Set()"
        @open="openDefect"
        @set-cursor="(id: string) => (cursorId = id)"
      />
      <!-- QUEUE + MUTES: their own lanes (§2.3 components), the same
           self-scrolling column -->
      <div
        v-else-if="tab === 'queue'"
        class="def-lane-fill"
      >
        <QueueLane
          :project="project"
          :queue="queue"
          :selected="selected"
          :acting="acting"
          @select="setS"
          @confirm="confirmSuggestion"
          @dismiss="dismissSuggestion"
          @open-defect="openDefect"
          @bulk="queueBulk"
        />
      </div>
      <div
        v-else
        class="def-lane-fill"
      >
        <MutesLane
          :mutes="mutes"
          :acting="acting"
          @lift="liftMute"
        />
      </div>
    </div>

    <SplitDivider
      v-if="splitLayout"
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

    <!-- ══ RIGHT: the detail chrome — pager top right, body scrolls ══
         (A1; D2's DefectDetail FILLS the pane — height:100%, its
         header + tab bar fixed and the tab body scrolling itself;
         .def-scroll is the scroll context for the OVERVIEW that
         shows when nothing is selected) -->
    <section
      v-if="splitLayout"
      class="def-right"
      aria-label="Defect details"
      data-testid="defect-right"
      @keydown="onRightKeydown"
    >
      <div class="def-rightbar">
        <span class="def-right-spacer" />
        <template v-if="selectedDefectId">
          <span
            class="pager-pos tor-nums"
            data-testid="defect-pager-pos"
          >{{ pagerText }}</span>
          <button
            type="button"
            class="def-iconbtn"
            :disabled="pagerIndex <= 0"
            title="Previous defect (←)"
            aria-label="Previous defect"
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
            class="def-iconbtn"
            :disabled="pagerIndex < 0 || pagerIndex >= rows.length - 1"
            title="Next defect (→)"
            aria-label="Next defect"
            data-testid="defect-next"
            @click="goNeighbor(1)"
          >
            <TorIcon
              name="chevron-down"
              :size="15"
            />
          </button>
          <span class="def-right-sep" />
          <button
            type="button"
            class="def-iconbtn"
            title="Close the detail (Esc)"
            aria-label="Close the detail"
            data-testid="defect-close"
            @click="closeDetail()"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </template>
      </div>
      <div
        class="def-scroll"
        data-testid="defect-detail-scroll"
      >
        <!-- the DETAIL (D2's surface; only with a selection) -->
        <DefectDetail
          v-if="selectedDefectId"
          :project="project"
          :defect-id="selectedDefectId"
          :rows="rows"
          :pattern-prefill="patternPrefill"
          :open-suggestions="queue"
          @changed="() => void load()"
          @prefill-consumed="patternPrefill = null"
          @review-queue="setTab('queue')"
        />
        <!-- NOTHING SELECTED → the OVERVIEW (the owner's ruling) -->
        <DefectsOverview
          v-else
          :rows="rows"
          :open-rows="openRows"
          :lifecycle="lifecycle"
          :open-total="openTotal"
          :closed-total="closedTotal"
          :queue-total="queueTotal"
          :mutes-total="mutesTotal"
          :timelines="timelines"
          @open="openDefect"
          @life="setLife"
          @tab="setTab"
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
/* tabs: count-badged, the head's second row */
.tabs {
  display: flex;
  gap: var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-space-3);
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tab:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.tab[aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  border-bottom-color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.tab-count {
  padding: 0 7px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tab-count.zero {
  background: var(--color-control-bg-hover);
  color: var(--color-text-muted);
}

/* the lane column: RegistryLane owns its card + inner scroll; the
 * queue/mutes lanes fill the same box and scroll the box */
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
.def-lane-fill {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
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
.def-rightbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  flex: none;
  min-height: 40px;
  padding: var(--tor-space-1) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.def-right-spacer {
  flex: 1;
}
.pager-pos {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  margin-right: var(--tor-space-1);
  white-space: nowrap;
}
.def-iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.def-iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.def-iconbtn:disabled {
  opacity: 0.4;
  cursor: default;
}
.def-right-sep {
  width: 1px;
  height: 16px;
  margin: 0 var(--tor-space-1);
  background: var(--color-border-default);
}
/* the overview's scroll context (the page never scrolls; D2's detail
 * fills the pane — height:100%, overflow:hidden, self-scrolling tab
 * body — so it never scrolls THIS box) */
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
  .def-split {
    display: none;
  }
  .def-right {
    margin-top: var(--tor-space-3);
    min-height: 320px;
  }
  .def-scroll {
    overflow-y: visible;
  }
}
</style>
