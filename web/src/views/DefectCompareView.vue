<script setup lang="ts">
/**
 * DefectCompareView (openspec add-defect-view-refactoring, redesign
 * B1–B3/D4): the defect compare FULL VIEW — the owner's sketch as the
 * grouped case×run rail.
 *
 *   header    back to the defect, its title + state, the BASE selector
 *             (oldest default | any loaded match — the endpoint stays
 *             authoritative: ?base= rides the URL, the RESOLVED base
 *             comes back in the envelope), and the shared B1 filter
 *             bar (filter field + toggle chips with whole-set counts)
 *   body      the resizable split — left the CaseRunGroups tree, right
 *             the selected run's PAIR DIFF vs the base (PairDiffPane
 *             reuse: base doc vs target doc, #rid the selection
 *             semantic, replace-written)
 *   bulk      the checkbox selection's bar: Compare selected · Split
 *             selected off… (the MATCH occurrences pinned via
 *             splitHandoff — the Pattern tab takes the pin on mount and
 *             its editor leads the preview with them) · Mute selected
 *             cases… · Link cases — the existing T1/T2 tiers
 *
 * URL law: /projects/:p/defects/:id/compare?base=<rid>#<rid>; base
 * changes PUSH (Back restores the old base, the run-compare
 * precedent), the target selection REPLACES (no history spam). Cursor
 * pages follow links.next, which PINS the base on page 2+ (the
 * compare law). Counts and the base are ALWAYS the envelope's, never
 * client-derived.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type {
  CaseRunGroup,
  CaseRunRow,
  CaseRunsEnvelope,
  DefectLink,
  DefectOccurrence,
  Mute,
  ResultDetail,
  ResultItem,
} from '@/api/types'
import { fetchResultDoc } from '@/components/report/resultDoc'
import { reapplyTheme } from '@/composables/useTheme'
import { useToastStore } from '@/stores/toast'
import { useDeferredAction } from '@/composables/useDeferredAction'
import { relTime } from '@/lib/format'
import { runNameTail, shortRunId } from '@/lib/runIdentity'
import SplitDivider from '@/components/report/SplitDivider.vue'
import PairDiffPane from '@/components/report/compare/PairDiffPane.vue'
import PairHeader from '@/components/report/compare/PairHeader.vue'
import type { ComparePairW } from '@/components/report/compare/comparePage'
import CompareFilterBar, { type FilterChip } from '@/components/defects/compare/CompareFilterBar.vue'
import TorIcon from '@/components/TorIcon.vue'
import CaseRunGroups from '@/components/defects/compare/CaseRunGroups.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
import { pinSplitOccurrences } from '@/components/defects/compare/splitHandoff'
import {
  caseRunChips,
  defaultFilterState,
  defectTransition,
  toggleChip,
  viewGroups as filterGroups,
  walkItems,
  type CaseRunFilterState,
} from '@/components/defects/compare/caseRunsView'

reapplyTheme()

const route = useRoute()
const router = useRouter()
const toast = useToastStore()
/** this view's own T1 engine (one per view — the law); a parent shell
 * never provides across the route boundary */
const deferred = useDeferredAction()
deferred.install()

const project = computed(() => String(route.params.project ?? ''))
const defectId = computed(() => String(route.params.defectId ?? ''))

function queryStr(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v)?.toString() ?? ''
}
/** ?base= — explicit base rid ('' = the endpoint's oldest default) */
const baseParam = computed(() => queryStr('base'))

// --- the defect header feed ---------------------------------------------------------

interface DetailBody {
  defect: { id: string; title: string; state: string }
  links: DefectLink[]
  occurrences: DefectOccurrence[]
  mutes: Mute[]
}

const detail = ref<DetailBody | null>(null)

// --- the case-runs walk -------------------------------------------------------------

const PAGE_LIMIT = 50
/** bound on automatic page walks (filter completeness + hash
 * resolution); beyond it the honest load-more row stays manual */
const MAX_AUTO_WALKS = 12

const loading = ref(false)
const loadError = ref('')
const groups = ref<CaseRunGroup[]>([])
const delta = ref<CaseRunsEnvelope['delta'] | null>(null)
const total = ref(0)
const resolvedBase = ref('')
const basePolicy = ref('')
const nextCursor = ref('')
const pinnedBase = ref('')
const loadingMore = ref(false)
const moreError = ref('')

let walkSeq = 0
let moreSeq = 0
let hashWalks = 0
let autoWalks = 0

function resetWalk() {
  groups.value = []
  delta.value = null
  total.value = 0
  resolvedBase.value = ''
  basePolicy.value = ''
  nextCursor.value = ''
  pinnedBase.value = ''
  loadingMore.value = false
  moreError.value = ''
  hashWalks = 0
  autoWalks = 0
}

async function fetchCaseRuns(cursor = ''): Promise<CaseRunsEnvelope> {
  const params: Record<string, string | number> = { limit: PAGE_LIMIT }
  const base = cursor && pinnedBase.value ? pinnedBase.value : baseParam.value
  if (base) params.base = base
  if (cursor) params.cursor = cursor
  return api<CaseRunsEnvelope>(
    `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(defectId.value)}/case-runs`,
    { params },
  )
}

function landPage(env: CaseRunsEnvelope, append: boolean) {
  groups.value = append ? groups.value.concat(env.data ?? []) : (env.data ?? [])
  delta.value = env.delta
  total.value = env.page?.total ?? groups.value.length
  resolvedBase.value = env.base?.rid ?? ''
  basePolicy.value = env.base?.resolved ?? ''
  const next = env.links?.next ?? ''
  if (next) {
    const u = new URL(next, window.location.origin)
    nextCursor.value = u.searchParams.get('cursor') ?? ''
    pinnedBase.value = u.searchParams.get('base') ?? ''
  } else {
    nextCursor.value = ''
    pinnedBase.value = ''
  }
}

async function loadWalk() {
  const my = ++walkSeq
  loading.value = true
  loadError.value = ''
  resetWalk()
  try {
    const [env, det] = await Promise.all([
      fetchCaseRuns(),
      api<{ data: DetailBody }>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(defectId.value)}`,
      ),
    ])
    if (my !== walkSeq) return
    landPage(env, false)
    detail.value = det.data
  } catch (err) {
    if (my !== walkSeq) return
    loadError.value = (err as Error).message || 'The comparison could not be loaded'
  } finally {
    if (my === walkSeq) loading.value = false
  }
}

const hasMore = computed(() => !!nextCursor.value)

async function loadMore() {
  if (!nextCursor.value || loadingMore.value) return
  const my = ++moreSeq
  loadingMore.value = true
  moreError.value = ''
  try {
    const env = await fetchCaseRuns(nextCursor.value)
    if (my !== moreSeq) return
    landPage(env, true)
  } catch (err) {
    if (my !== moreSeq) return
    moreError.value = (err as Error).message || 'The next page could not be loaded'
  } finally {
    if (my === moreSeq) loadingMore.value = false
  }
}

// --- the B1 filter (chips + text) ---------------------------------------------------

const filter = ref<CaseRunFilterState>(defaultFilterState())

function onChip(key: string) {
  filter.value = toggleChip(filter.value, key as never)
}

const chips = computed<FilterChip[]>(() =>
  caseRunChips(delta.value).map((c) => ({
    key: c.key,
    label: c.label,
    count: c.count,
    pressed:
      c.key === 'matches' ? filter.value.onlyMatches : filter.value.statuses.has(c.key),
    disabled: c.count === 0,
    tone: c.tone,
    testid: `crg-chip-${c.key}`,
  })),
)

const vgroups = computed(() => filterGroups(groups.value, filter.value))

/** every loaded row, flat (selection + docs lookups) */
const allRows = computed<CaseRunRow[]>(() => groups.value.flatMap((g) => g.runs))
const loadedMatches = computed(() => allRows.value.filter((r) => r.match))
const rowByRid = computed(() => {
  const m = new Map<string, CaseRunRow>()
  for (const r of allRows.value) m.set(r.rid, r)
  return m
})

/**
 * The bounded auto-walk (the run-compare law): the delta is the whole
 * set's truth, so an ACTIVE filter never sits half-loaded behind
 * unloaded pages. The AND of matches×status is not derivable from the
 * delta, so the walk target is the wider bound: all matches (when
 * Only matches is on) or all rows (a status chip is on). The text
 * filter never triggers a walk — a needle can hit any page, the
 * load-more row stays honest.
 */
const rowsTotal = computed(() => {
  const d = delta.value
  if (!d) return 0
  return d.failed + d.broken + d.passed + d.skipped + d.unknown
})

watch(
  [() => groups.value.length, () => loading.value, filter],
  () => {
    if (loading.value || !delta.value || !nextCursor.value || loadingMore.value) return
    if (autoWalks >= MAX_AUTO_WALKS) return
    const need = filter.value.onlyMatches
      ? loadedMatches.value.length < (delta.value?.matches ?? 0)
      : filter.value.statuses.size > 0
        ? allRows.value.length < rowsTotal.value
        : false
    if (need) {
      autoWalks++
      void loadMore()
    }
  },
)

// --- selection (the #rid law) -------------------------------------------------------

function hashRid(): string {
  const h = route.hash || ''
  return h.startsWith('#') ? decodeURIComponent(h.slice(1)).trim() : ''
}

const selectedRid = ref('')
const selectedMissing = ref('')

function select(row: CaseRunRow) {
  selectedMissing.value = ''
  selectedRid.value = row.rid
  void router.replace({ query: route.query, hash: `#${encodeURIComponent(row.rid)}` })
}

/** the visible comparable walk: filtered rows minus the base row (the
 * pair pager never steps onto a no-op compare) */
const walkRows = computed<CaseRunRow[]>(() => {
  const out: CaseRunRow[] = []
  for (const item of walkItems(vgroups.value)) {
    if (item.kind === 'row' && item.row && item.row.rid !== resolvedBase.value) out.push(item.row)
  }
  return out
})

const selectedRow = computed(() => rowByRid.value.get(selectedRid.value) ?? null)
const baseRow = computed(() => rowByRid.value.get(resolvedBase.value) ?? null)

const neighbors = computed(() => {
  const idx = walkRows.value.findIndex((r) => r.rid === selectedRid.value)
  if (idx < 0) return undefined
  return {
    prev: idx > 0 ? walkRows.value[idx - 1] : undefined,
    next: idx < walkRows.value.length - 1 ? walkRows.value[idx + 1] : undefined,
    index: idx + 1,
    total: walkRows.value.length,
  }
})

function step(dir: -1 | 1) {
  const n = neighbors.value
  if (!n) return
  const to = dir < 0 ? n.prev : n.next
  if (to) select(to)
}

/** resolve a #rid deep link: loaded rows first, then a bounded walk of
 * the remaining pages (its own budget — the filter walk never starves
 * it); a cap-hit stays honest: missing + hasMore = partial */
async function resolveRid(rid: string) {
  if (rowByRid.value.has(rid)) {
    selectedRid.value = rid
    selectedMissing.value = ''
    return
  }
  while (nextCursor.value && !rowByRid.value.has(rid) && hashWalks < MAX_AUTO_WALKS) {
    hashWalks++
    while (loadingMore.value) await new Promise((r) => setTimeout(r, 0))
    if (!nextCursor.value || rowByRid.value.has(rid)) break
    await loadMore()
  }
  if (rowByRid.value.has(rid)) {
    selectedRid.value = rid
    selectedMissing.value = ''
  } else {
    selectedRid.value = ''
    selectedMissing.value = rid
  }
}

watch(hashRid, (rid) => {
  if (!rid) {
    selectedRid.value = ''
    selectedMissing.value = ''
    return
  }
  if (rid === selectedRid.value) return
  void resolveRid(rid)
})

/** land on a real pair when the deep link resolves late */
watch([() => groups.value.length, resolvedBase], () => {
  const rid = hashRid()
  if (rid && !selectedRid.value && !selectedMissing.value) void resolveRid(rid)
})

// --- the base selector (B3: the endpoint stays authoritative) ------------------------

const baseMenuEl = ref<HTMLDetailsElement | null>(null)

function setBase(rid: string) {
  baseMenuEl.value?.removeAttribute('open')
  if (rid === resolvedBase.value) return
  const q = { ...route.query }
  if (rid) q.base = rid
  else delete q.base
  void router.push({ query: q, hash: '' })
}

/** the selector's entries: the loaded MATCH rows, newest first (the
 * only rows that can legally be a base), with the resolved base marked */
const baseEntries = computed(() => {
  const rows = [...loadedMatches.value].sort((a, b) => b.at - a.at)
  return rows.map((r) => {
    const g = groups.value.find((x) => x.runs.some((x2) => x2.rid === r.rid))
    return { row: r, caseName: g?.caseName ?? '' }
  })
})

function onDocClickClose(e: MouseEvent) {
  const el = baseMenuEl.value
  if (el?.open && !el.contains(e.target as Node)) el.removeAttribute('open')
}

// --- the pair docs (base vs selected) ------------------------------------------------

const baseDoc = ref<ResultDetail | null>(null)
const targetDoc = ref<ResultDetail | null>(null)
const docsLoading = ref(false)
const docsError = ref('')
const baseUnresolved = ref(false)
const docCache = new Map<string, ResultDetail>()
let docSeq = 0

/** the base's testrunId: the loaded rail first, then the detail's
 * embedded occurrences; the DEFAULT (oldest) base resolves exactly via
 * the occurrences feed's first asc row */
async function baseRunId(): Promise<string | null> {
  if (baseRow.value) return baseRow.value.testrunId
  const emb = detail.value?.occurrences.find((o) => o.resultId === resolvedBase.value)
  if (emb) return emb.testrunId
  if (basePolicy.value === 'oldest') {
    try {
      const env = await api<{ data: { resultId: string; testrunId: string }[] }>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(defectId.value)}/occurrences`,
        { params: { order: 'asc', limit: 1 } },
      )
      const first = env.data[0]
      if (first?.resultId === resolvedBase.value) return first.testrunId
    } catch {
      /* the honest note below covers it */
    }
  }
  return null
}

async function loadPairDocs(row: CaseRunRow | null) {
  if (!row || !resolvedBase.value) {
    baseDoc.value = null
    targetDoc.value = null
    docsError.value = ''
    return
  }
  const my = ++docSeq
  baseDoc.value = null
  targetDoc.value = null
  docsError.value = ''
  baseUnresolved.value = false
  docsLoading.value = true
  const runId = await baseRunId()
  if (my !== docSeq) return
  if (!runId) {
    docsLoading.value = false
    baseUnresolved.value = true
    return
  }
  const load = async (testrunId: string, rid: string): Promise<ResultDetail> => {
    const cached = docCache.get(`${testrunId}:${rid}`)
    if (cached) return cached
    const doc = await fetchResultDoc(project.value, testrunId, rid)
    docCache.set(`${testrunId}:${rid}`, doc)
    return doc
  }
  try {
    const [b, c] = await Promise.all([
      load(runId, resolvedBase.value),
      load(row.testrunId, row.rid),
    ])
    if (my !== docSeq) return
    baseDoc.value = b
    targetDoc.value = c
  } catch (err) {
    if (my !== docSeq) return
    docsError.value = (err as Error).message || 'A side could not be loaded'
  } finally {
    if (my === docSeq) docsLoading.value = false
  }
}

watch([selectedRow, resolvedBase], ([row]) => void loadPairDocs(row))

/** the PairHeader adapter: base vs selected as a ComparePairW (the
 * wire's body class decides still-failing vs content-changed; the docs
 * carry the durations once loaded) */
const namesMap = computed(() => {
  const m = new Map<string, ResultItem>()
  for (const g of groups.value) {
    m.set(g.caseId, {
      id: '',
      caseId: g.caseId,
      stableKey: '',
      status: 'unknown',
      name: g.caseName,
      fullName: g.caseName,
      duration: 0,
      startMs: 0,
      stopMs: 0,
      retryOf: '',
      isLatest: true,
      flaky: false,
      flakyHint: false,
      seq: 0,
      createdAt: 0,
    })
  }
  return m
})

/** one rail row as the pair pane's CURRENT side (durations arrive
 * with the docs; 0 hides the delta line — sameness is not a signal) */
function rowPair(row: CaseRunRow): ComparePairW {
  return {
    caseId: findCaseId(row.rid) ?? '',
    stableKey: '',
    base: {
      rid: resolvedBase.value,
      status: baseRow.value?.status ?? 'failed',
      duration: baseDoc.value?.duration ?? 0,
    },
    current: { rid: row.rid, status: row.status, duration: targetDoc.value?.duration ?? 0 },
    transition: defectTransition(baseRow.value?.status, row),
    changed: !!row.body && row.body !== 'same',
  }
}

const pair = computed<ComparePairW | null>(() => {
  const row = selectedRow.value
  if (!row || !resolvedBase.value) return null
  return rowPair(row)
})

function findCaseId(rid: string): string | undefined {
  for (const g of groups.value) if (g.runs.some((r) => r.rid === rid)) return g.caseId
  return undefined
}

const pairNeighbors = computed(() => {
  const n = neighbors.value
  if (!n) return undefined
  return {
    prev: n.prev ? rowPair(n.prev) : undefined,
    next: n.next ? rowPair(n.next) : undefined,
    index: n.index,
    total: n.total,
  }
})

// --- the bulk bar (B2: the existing tiers) -------------------------------------------

const selectedRids = ref<string[]>([])
const muteOpen = ref(false)

const selectedRowsAll = computed(() =>
  selectedRids.value.map((rid) => rowByRid.value.get(rid)).filter((r): r is CaseRunRow => !!r),
)
const selectedMatchRows = computed(() =>
  selectedRowsAll.value.filter((r) => r.match).sort((a, b) => a.at - b.at),
)
const selectedCases = computed(() => {
  const out: { caseId: string; fullName: string }[] = []
  const seen = new Set<string>()
  for (const r of selectedRowsAll.value) {
    const g = groups.value.find((x) => x.runs.some((x2) => x2.rid === r.rid))
    if (!g || seen.has(g.caseId)) continue
    seen.add(g.caseId)
    out.push({ caseId: g.caseId, fullName: g.caseName || g.caseId })
  }
  return out
})
const unlinkedCases = computed(() => {
  const linked = new Set((detail.value?.links ?? []).map((l) => l.caseId))
  return selectedCases.value.filter((c) => !linked.has(c.caseId))
})

/** Compare selected: the OLDEST selected match becomes the base, the
 * NEWEST other selected row the target (a pair pane compares exactly
 * two; the rule is stated in the button's title) */
function compareSelected() {
  const base = selectedMatchRows.value[0]
  if (!base) return
  const rest = selectedRowsAll.value.filter((r) => r.rid !== base.rid).sort((a, b) => b.at - a.at)
  const target = rest[0]
  if (!target) return
  const q = { ...route.query, base: base.rid }
  selectedRids.value = []
  void router.push({ query: q, hash: `#${encodeURIComponent(target.rid)}` })
}

/** Split selected off…: pin the MATCH occurrences (oldest first, as
 * full occurrence rows — the editor fetches their documents by
 * testrunId, and a pinned rid can sit outside the detail's recent-50
 * window) for the Pattern tab's editor, and follow them there */
function splitSelected() {
  const rows = selectedMatchRows.value
  if (!rows.length) return
  const occs = rows.map((r) => {
    const g = groups.value.find((x) => x.runs.some((x2) => x2.rid === r.rid))
    return {
      resultId: r.rid,
      testrunId: r.testrunId,
      caseId: g?.caseId ?? '',
      status: r.status,
      createdAt: r.at,
    }
  })
  pinSplitOccurrences(defectId.value, occs)
  toast.info(
    `${occs.length} occurrence${occs.length === 1 ? '' : 's'} pinned for the pattern editor: opening the Signature tab.`,
  )
  selectedRids.value = []
  void router.push({
    name: 'defect-detail',
    params: { project: project.value, defectId: defectId.value },
    query: { ...laneQuery(), tab: 'signature' },
  })
}

/** the shared defects-lane keys (q/life/sort…) — ?base is compare-only */
function laneQuery(): Record<string, string> {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && k !== 'base') q[k] = String(v)
  }
  return q
}

/** Link cases: T1, the same endpoint and copy law as the detail's link
 * action (the 6 s hold, a true Undo — re-linking is not one) */
function linkSelected() {
  const cases = unlinkedCases.value
  const d = detail.value
  if (!d || cases.length === 0) return
  const caseIds = cases.map((c) => c.caseId)
  deferred.defer({
    key: `link-${d.defect.id}-${caseIds.join(',').slice(0, 40)}-${Date.now()}`,
    request: {
      method: 'POST',
      path: `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(d.defect.id)}/links`,
      body: { caseIds },
    },
    apply: () => {},
    revert: () => {},
    toast: `${cases.length} case${cases.length === 1 ? '' : 's'} linked.`,
    onDone: () => {
      selectedRids.value = []
      void loadWalk()
    },
  })
}

function onMuteDone() {
  selectedRids.value = []
  void loadWalk()
}

// --- the split (bounds law: 240 min / 560 cap on the rail, 280 min right) ------------

const DEFAULT_SPLIT = 0.42
const SPLIT_KEY = 'tor.defect-compare-split'
const LIST_MIN_PX = 240
const LIST_MAX_PX = 560
const RIGHT_MIN_PX = 280
const bodyEl = ref<HTMLElement | null>(null)
const bodyWidth = ref(0)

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
  const w = Math.max(1, bodyWidth.value || bodyEl.value?.clientWidth || 1200)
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
  if (persist) persistSplit()
}

function persistSplit() {
  try {
    localStorage.setItem(SPLIT_KEY, String(split.value))
  } catch {
    /* unreadable storage: the session split still works */
  }
}

function onSplitResize(clientX: number) {
  if (!bodyEl.value) return
  const r = bodyEl.value.getBoundingClientRect()
  setSplit((clientX - r.left) / Math.max(1, r.width), false)
}

const splitPct = computed(() => Math.round(split.value * 100))
const ariaSplitMin = computed(() => Math.round(splitBounds().min * 100))
const ariaSplitMax = computed(() => Math.round(splitBounds().max * 100))
const listCol = computed(() => `minmax(${LIST_MIN_PX}px, ${(split.value * 100).toFixed(2)}%)`)

function onBodyResize() {
  bodyWidth.value = bodyEl.value?.clientWidth ?? 0
  split.value = clampSplit(split.value)
}

// --- keys + boot ---------------------------------------------------------------------

/** Esc returns to the defect detail (the §2.5 close law's compare
 * sibling: this view was PUSHED, Esc is Back) */
function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  const t = e.target
  if (t instanceof HTMLElement && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
  if (baseMenuEl.value?.open) return
  void router.push({
    name: 'defect-detail',
    params: { project: project.value, defectId: defectId.value },
    query: laneQuery(),
  })
}

onMounted(() => {
  bodyWidth.value = bodyEl.value?.clientWidth ?? 0
  window.addEventListener('resize', onBodyResize)
  window.addEventListener('keydown', onKeydown)
  document.addEventListener('click', onDocClickClose)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', onBodyResize)
  window.removeEventListener('keydown', onKeydown)
  document.removeEventListener('click', onDocClickClose)
})

watch(
  [project, defectId, baseParam],
  () => {
    if (!project.value || !defectId.value) return
    void loadWalk().then(() => {
      const rid = hashRid()
      if (rid) void resolveRid(rid)
    })
  },
  { immediate: true },
)

const stateChipClass = computed(() => `dcv-state-${detail.value?.defect.state ?? 'new'}`)
const backHref = computed(() => ({
  name: 'defect-detail',
  params: { project: project.value, defectId: defectId.value },
  // DETAIL V2 F6: the back link lands on Test cases — the axis the
  // compare view came from
  query: { ...laneQuery(), tab: 'testcases' },
}))
</script>

<template>
  <div
    class="dcv"
    data-testid="defect-compare"
  >
    <!-- the header: back + title + state + the base selector -->
    <header class="dcv-head">
      <div class="dcv-titleline">
        <router-link
          class="dcv-back"
          :to="backHref"
          data-testid="dcv-back"
          title="Back to the defect"
        >← Defect</router-link>
        <h1
          class="dcv-title"
          :title="detail?.defect.title || defectId"
        >
          {{ detail?.defect.title || defectId }}
        </h1>
        <span
          class="dcv-state"
          :class="stateChipClass"
          data-testid="dcv-state"
        >{{ detail?.defect.state ?? '' }}</span>
        <span class="dcv-head-spacer" />
        <!-- the base selector: the endpoint's resolution is the truth;
             ?base= pushes (Back restores the old base) -->
        <details
          ref="baseMenuEl"
          class="dcv-basemenu"
        >
          <summary
            class="dcv-basesum"
            title="The occurrence every match is compared against"
            data-testid="dcv-base-button"
          >
            <span class="dcv-baselabel">Base</span>
            <span class="dcv-basevalue tor-mono">{{ baseRow ? shortRunId(baseRow.testrunId) : 'oldest' }}</span>
            <span
              v-if="runNameTail(baseRow?.runTitle ?? '')"
              class="tor-nums"
            >{{ runNameTail(baseRow?.runTitle ?? '') }}</span>
            <span class="dcv-caret"><TorIcon
              name="chevron-down"
              :size="11"
            /></span>
          </summary>
          <div class="dcv-baselist">
            <button
              type="button"
              class="dcv-baseopt"
              :class="{ on: basePolicy !== 'explicit' }"
              data-testid="dcv-base-oldest"
              title="The defect's oldest occurrence (the default)"
              @click="setBase('')"
            >
              <span class="dcv-baseopt-name">Oldest occurrence</span>
              <span class="dcv-baseopt-meta">default</span>
            </button>
            <button
              v-for="e in baseEntries"
              :key="e.row.rid"
              type="button"
              class="dcv-baseopt"
              :class="{ on: e.row.rid === resolvedBase }"
              :data-testid="`dcv-base-${e.row.rid}`"
              :title="`${e.caseName} · ${e.row.testrunId}`"
              @click="setBase(e.row.rid)"
            >
              <span class="dcv-baseopt-name">{{ e.caseName || e.row.rid }}</span>
              <span class="dcv-baseopt-meta">
                <span class="tor-mono">{{ shortRunId(e.row.testrunId) }}</span>
                <span
                  v-if="runNameTail(e.row.runTitle)"
                  class="tor-nums"
                >{{ runNameTail(e.row.runTitle) }}</span>
                <span class="tor-nums">{{ relTime(e.row.at) }}</span>
              </span>
            </button>
          </div>
        </details>
      </div>

      <!-- the shared B1 filter bar: text filter + whole-set chips -->
      <CompareFilterBar
        v-model:filter="filter.q"
        :chips="chips"
        filter-placeholder="Filter cases and runs…"
        filter-label="Filter cases and runs"
        aria-label="Filter the case-run rail"
        @chip="onChip"
      />
    </header>

    <!-- the states -->
    <div
      v-if="loading"
      class="dcv-state-msg"
      aria-busy="true"
      data-testid="dcv-loading"
    >
      <span class="tor-live-dot" /> gathering the case runs…
    </div>
    <div
      v-else-if="loadError"
      class="dcv-state-msg bad"
      role="alert"
      data-testid="dcv-error"
    >
      {{ loadError }}
      <button
        type="button"
        class="dcv-mini"
        data-testid="dcv-retry"
        @click="loadWalk"
      >
        Retry
      </button>
    </div>
    <div
      v-else-if="!groups.length && !delta?.cases"
      class="dcv-state-msg"
      data-testid="dcv-empty"
    >
      No case runs to compare: this defect has no visible occurrences or linked cases.
    </div>

    <!-- the body: rail + split + the pair pane -->
    <div
      v-else
      ref="bodyEl"
      class="dcv-body"
      data-testid="dcv-body"
    >
      <aside
        class="dcv-rail"
        aria-label="Case runs"
      >
        <!-- the bulk bar (B2): the checkbox selection's actions -->
        <div
          v-if="selectedRids.length"
          class="dcv-bulk"
          data-testid="dcv-bulk-bar"
        >
          <span class="dcv-bulk-n tor-nums">{{ selectedRids.length }} selected</span>
          <button
            type="button"
            class="dcv-bulk-btn"
            :disabled="selectedMatchRows.length === 0 || selectedRowsAll.length < 2"
            title="The oldest selected match becomes the base; the newest other selected row, the target"
            data-testid="dcv-bulk-compare"
            @click="compareSelected"
          >
            Compare selected
          </button>
          <button
            type="button"
            class="dcv-bulk-btn"
            :disabled="selectedMatchRows.length === 0"
            title="Pin the selected occurrences for the pattern editor, then open the Pattern tab"
            data-testid="dcv-bulk-split"
            @click="splitSelected"
          >
            Split selected off…
          </button>
          <button
            type="button"
            class="dcv-bulk-btn"
            :disabled="selectedCases.length === 0"
            data-testid="dcv-bulk-mute"
            @click="muteOpen = true"
          >
            Mute selected cases…
          </button>
          <button
            type="button"
            class="dcv-bulk-btn"
            :disabled="unlinkedCases.length === 0"
            :title="unlinkedCases.length ? `Link ${unlinkedCases.length} case(s) to this defect` : 'Every selected case is already linked'"
            data-testid="dcv-bulk-link"
            @click="linkSelected"
          >
            Link cases
          </button>
          <button
            type="button"
            class="dcv-bulk-clear"
            data-testid="dcv-bulk-clear"
            @click="selectedRids = []"
          >
            Clear
          </button>
        </div>

        <CaseRunGroups
          v-model:selected-rids="selectedRids"
          class="dcv-tree"
          :view-groups="vgroups"
          :selected-rid="selectedRid"
          :base-rid="resolvedBase"
          :reset-key="`${defectId}:${resolvedBase}`"
          :loading-more="loadingMore"
          :has-more="hasMore"
          :more-error="moreError"
          :total="total"
          @select="select"
          @more="loadMore"
        />
      </aside>

      <SplitDivider
        label="Resize the case-run rail"
        :min="ariaSplitMin"
        :max="ariaSplitMax"
        :now="splitPct"
        testid="dcv-split"
        @resize="onSplitResize"
        @key="(d) => setSplit(split + d * 0.02)"
        @bound="(w) => setSplit(w === 'min' ? splitBounds().min : splitBounds().max)"
        @dragend="persistSplit"
        @reset="setSplit(DEFAULT_SPLIT)"
      />

      <section
        class="dcv-right"
        aria-label="Pair diff"
      >
        <template v-if="pair">
          <PairHeader
            :key="`ph:${pair.current?.rid}`"
            :pair="pair"
            :names="namesMap"
            :neighbors="pairNeighbors"
            @step="step"
          />
          <PairDiffPane
            :key="pair.current?.rid"
            :pair="pair"
            :base-doc="baseDoc"
            :current-doc="targetDoc"
            :loading="docsLoading"
            :error="docsError"
            :base-run-id="baseRow?.testrunId ?? ''"
            :current-run-id="selectedRow?.testrunId ?? ''"
          />
        </template>
        <div
          v-else-if="selectedMissing"
          class="dcv-hint"
          data-testid="dcv-selection-missing"
        >
          <p>The linked result is not among the loaded pages of this rail.</p>
          <button
            v-if="hasMore"
            type="button"
            class="dcv-mini"
            :disabled="loadingMore"
            data-testid="dcv-selection-load-more"
            @click="loadMore(); resolveRid(selectedMissing)"
          >
            {{ loadingMore ? 'loading…' : 'load more pages' }}
          </button>
        </div>
        <div
          v-else-if="baseUnresolved"
          class="dcv-hint"
          data-testid="dcv-base-unresolved"
        >
          <p>The base occurrence is not among the loaded rows. Load more, or pick a base from the selector above.</p>
          <button
            v-if="hasMore"
            type="button"
            class="dcv-mini"
            :disabled="loadingMore"
            @click="loadMore"
          >
            {{ loadingMore ? 'loading…' : 'load more pages' }}
          </button>
        </div>
        <p
          v-else
          class="dcv-hint"
          data-testid="dcv-selection-empty"
        >
          Select a run row on the left: its content diff against the base renders here. Non-matching rows compare too: that is what the case looked like when it passed.
        </p>
      </section>
    </div>

    <!-- the mute dialog: the same T2 component the detail uses -->
    <MuteDefectCases
      v-if="muteOpen && detail"
      :project="project"
      :defect-title="detail.defect.title"
      :cases="selectedCases"
      @done="onMuteDone"
      @close="muteOpen = false"
    />
  </div>
</template>

<style scoped>
.dcv {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  min-width: 0;
  background: var(--color-bg-canvas);
}

/* the header */
.dcv-head {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-4) var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.dcv-titleline {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
}
.dcv-back {
  flex: none;
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
}
.dcv-back:hover {
  text-decoration: underline;
}
.dcv-back:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dcv-title {
  margin: 0;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.dcv-state {
  flex: none;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 18px;
}
.dcv-head-spacer {
  flex: 1;
}

/* the base selector */
.dcv-basemenu {
  position: relative;
  flex: none;
}
.dcv-basesum {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
  list-style: none;
  white-space: nowrap;
}
.dcv-basesum::-webkit-details-marker {
  display: none;
}
.dcv-basesum:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.dcv-basesum:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dcv-baselabel {
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  font-size: var(--tor-text-2xs);
}
.dcv-basevalue {
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
.dcv-caret {
  color: var(--color-text-muted);
}
.dcv-baselist {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  z-index: 30;
  min-width: 320px;
  max-width: 420px;
  max-height: 320px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, 8px);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.dcv-baseopt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding: 4px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.dcv-baseopt:hover {
  background: var(--color-control-bg-hover);
}
.dcv-baseopt:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.dcv-baseopt.on {
  background: var(--color-accent-bg-subtle);
}
.dcv-baseopt-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dcv-baseopt-meta {
  flex: none;
  display: inline-flex;
  gap: 6px;
  color: var(--color-text-muted);
}

/* the states */
.dcv-state-msg {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.dcv-state-msg.bad {
  color: var(--color-status-failed-text);
}
.dcv-mini {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 10px;
  cursor: pointer;
}
.dcv-mini:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}

/* the body */
.dcv-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: v-bind(listCol) var(--tor-split-track) minmax(280px, 1fr);
  min-width: 0;
}
.dcv-rail {
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-raised);
  display: flex;
  flex-direction: column;
}
/* the bulk bar: pinned at the rail's top edge, above the tree */
.dcv-bulk {
  flex: none;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.dcv-bulk-n {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  margin-right: 2px;
}
.dcv-bulk-btn {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 10px;
  cursor: pointer;
  white-space: nowrap;
}
.dcv-bulk-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.dcv-bulk-btn:disabled {
  opacity: 0.45;
  cursor: default;
}
.dcv-bulk-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dcv-bulk-clear {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 1px 4px;
}
.dcv-bulk-clear:hover {
  color: var(--color-text-primary);
}
.dcv-tree {
  flex: 1;
  min-height: 0;
}

/* the right column */
.dcv-right {
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-primary);
  display: flex;
  flex-direction: column;
}
.dcv-hint {
  margin: 0;
  padding: var(--tor-space-6) var(--tor-space-4);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.dcv-hint p {
  margin: 0 0 var(--tor-space-2);
}
</style>
