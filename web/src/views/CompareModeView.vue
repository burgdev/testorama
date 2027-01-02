<script setup lang="ts">
/**
 * CompareModeView (openspec fix-compare-unified, opus M1–M4+M8+S1–S5):
 * THE unified compare host — one shell, three modes:
 *
 *   /projects/:p/compare/history?run=&result=&base=#<target>
 *        the TEST'S OWN attempts (M2, the owner ruling — case-scoped,
 *        never the whole-run page; "Compare whole runs" links there)
 *   /projects/:p/compare/matrix?run=&result=&base=&group=#<target>
 *        the parameter TABLE (M3: varying columns, Shared caption,
 *        diff cells, group-by S2)
 *   /projects/:p/compare/defect?defect=&run=&result=&base=#<target>
 *        the defect's occurrences via CaseRunGroups (M4: message →
 *        trace → steps; Side by side through DualReport)
 *
 * The grammar (M1): Base is PINNED (?base= pushes — Back restores the
 * old base), Target is the rail selection (#rid replace-written).
 * Swap trades them everywhere. Mode switching (M8) KEEPS the anchor
 * result and picks a sensible default target; unavailable modes stay
 * visible, disabled, with their reason. Diff | Side by side rides
 * ?mode=dual (the C6 law). The legacy URLs redirect in (CompareEntry
 * for ?left/?right links; /defects/:id/compare for defect links).
 */
import { computed, ref, shallowReactive, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { api } from '@/api/client'
import type {
  CaseRunGroup,
  CaseRunRow,
  CaseRunsEnvelope,
  Defect,
  HistoryItem,
  ListEnvelope,
  ResultDetail,
  ResultItem,
} from '@/api/types'
import { fetchResultDoc } from '@/components/report/resultDoc'
import { reapplyTheme } from '@/composables/useTheme'
import { useToastStore } from '@/stores/toast'
import { useDeferredAction } from '@/composables/useDeferredAction'
import { absTime, humanDuration, relTime, runNameTail} from '@/lib/format'
import { reportRoutePath } from '@/lib/reportUrls'

import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import { matchesHistory } from '@/lib/historyFilter'
import { useSpaceNav } from '@/lib/spaceNav'
import { parseHistoryColumnKey, useHistoryPrefs } from '@/stores/historyPrefs'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { NSelect } from 'naive-ui'
import CompareFilterBar from '@/components/defects/compare/CompareFilterBar.vue'
import type { FilterChip } from '@/components/defects/compare/compareFilterBar.types'
import CaseRunGroups from '@/components/defects/compare/CaseRunGroups.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
import { pinSplitOccurrences } from '@/components/defects/compare/splitHandoff'
import {
  caseRunChips,
  defaultFilterState,
  toggleChip,
  viewGroups as filterGroups,
  walkItems,
  type CaseRunFilterState,
} from '@/components/defects/compare/caseRunsView'
import CompareShell from '@/components/report/compare/CompareShell.vue'
import BaseTrigger from '@/components/report/compare/BaseTrigger.vue'
import CompareButton from '@/components/report/compare/CompareButton.vue'
import FacetMenu from '@/components/report/compare/FacetMenu.vue'
import ModeSwitch from '@/components/report/compare/ModeSwitch.vue'
import ParamVariantTable from '@/components/report/compare/ParamVariantTable.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import { useZen } from '@/composables/useZen'
import PairDiffPane from '@/components/report/compare/PairDiffPane.vue'
import DualReport from '@/components/report/compare/DualReport.vue'
import PairHeader from '@/components/report/compare/PairHeader.vue'
import HistoryKeyPicker from '@/components/report/HistoryKeyPicker.vue'
import type { ComparePairW } from '@/components/report/compare/comparePage'
import {
  isModeKey,
  type CompareModeKey,
  type PairLineChip,
} from '@/components/report/compare/compareModes'
import {
  attemptDiffers,
  defaultHistoryTarget,
  emptyHistoryFilter,
  historyFacetSources,
  historyPairLine,
  historyRowPasses,
  type HistoryFilterState,
} from '@/components/report/compare/historyMode'
import {
  defaultMatrixTarget,
  emptyMatrixFilter,
  matrixColumns,
  matrixPairLine,
  matrixRowPasses,
  paramDeltaRows,
  type MatrixFilterState,
  type MatrixVariant,
} from '@/components/report/compare/matrixMode'
import { caseNameOf, defectPairLine, defectPairMeta } from '@/components/report/compare/defectMode'
import { shortId } from '@/lib/entityId'

reapplyTheme()

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const toast = useToastStore()
const deferred = useDeferredAction()
deferred.install()
const historyPrefs = useHistoryPrefs()

// --- route state --------------------------------------------------------------------

const project = computed(() => String(route.params.project ?? ''))
function q(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v)?.toString() ?? ''
}
const modeRaw = computed(() => String(route.params.mode ?? 'history'))
const mode = computed<CompareModeKey>(() => (isModeKey(modeRaw.value) ? modeRaw.value : 'history'))
const runParam = computed(() => q('run'))
const resultParam = computed(() => q('result'))
const caseParam = computed(() => q('case'))
const defectParam = computed(() => q('defect'))
const baseParam = computed(() => q('base'))
const groupParam = computed(() => q('group'))
/** ?mode=dual — the presentation toggle (C6's query-param law) */
const viewMode = computed(() => (q('mode') === 'dual' ? 'dual' : 'diff'))

function setViewMode(m: 'diff' | 'dual') {
  if (viewMode.value === m) return
  const query = { ...route.query }
  if (m === 'dual') query.mode = 'dual'
  else delete query.mode
  void router.replace({ query, hash: route.hash })
}

function hashRid(): string {
  const h = route.hash || ''
  return h.startsWith('#') ? decodeURIComponent(h.slice(1)).trim() : ''
}

// --- the anchor result ----------------------------------------------------------------

const anchorDoc = ref<ResultDetail | null>(null)
const anchorLoading = ref(false)
const anchorError = ref('')
let docSeq = 0

async function loadAnchor() {
  const my = ++docSeq
  anchorDoc.value = null
  anchorError.value = ''
  if (!runParam.value || !resultParam.value) return
  anchorLoading.value = true
  try {
    const doc = await fetchResultDoc(project.value, runParam.value, resultParam.value)
    if (my !== docSeq) return
    anchorDoc.value = doc
  } catch (err) {
    if (my !== docSeq) return
    anchorError.value = (err as Error).message
  } finally {
    if (my === docSeq) anchorLoading.value = false
  }
}

const caseId = computed(
  () => caseParam.value || anchorDoc.value?.testorama?.caseId || anchorDoc.value?.testCase?.id || '',
)

watch([project, runParam, resultParam], () => void loadAnchor(), { immediate: true })

// --- the mode availability probes (M8: counts + reasons) -------------------------------

/** the anchor's defects (GET /defects?result=) — the Defect segment's
 * availability, id and count */
const anchorDefects = ref<Defect[]>([])
const matrixProbeTotal = ref<number | undefined>(undefined)
/** the result the defects above answer for ('' = none was read), and whether
 *  its read failed: before the answer the segment says neither (R1) */
const defectsReadFor = ref('')
const defectsFailed = ref(false)
let probeSeq = 0

async function probeModes() {
  const my = ++probeSeq
  defectsFailed.value = false
  if (!resultParam.value) return
  const [defs, mtx] = await Promise.all([
    api<{ data: Defect[]; page?: { total: number } }>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/defects`,
      { params: { result: resultParam.value, limit: 5 } },
    ).catch(() => null),
    anchorDoc.value?.fullName
      ? api<ListEnvelope<ResultItem>>(
          `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(runParam.value)}/results`,
          { params: { filter: `full_name==${rsqlQuote(anchorDoc.value.fullName)}`, limit: 1 } },
        ).catch(() => null)
      : Promise.resolve(null),
  ])
  if (my !== probeSeq) return
  defectsReadFor.value = defs ? resultParam.value : ''
  defectsFailed.value = !defs
  anchorDefects.value = defs?.data ?? []
  if (mtx) matrixProbeTotal.value = mtx.page?.total ?? mtx.data?.length ?? 0
}

function rsqlQuote(v: string): string {
  return `'${v.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
}

watch([() => anchorDoc.value?.id, resultParam], () => void probeModes())

// --- HISTORY mode data (M2) ------------------------------------------------------------

const historyRows = ref<HistoryItem[]>([])
const historyLoadedFor = ref('')
const historyError = ref('')
let hseq = 0

/** the address names an attempt whose document has not answered yet */
const anchorPending = computed(
  () => !!runParam.value && !!resultParam.value && !anchorDoc.value && !anchorError.value,
)

async function loadHistory(force = false) {
  const key = `${project.value}:${caseId.value}`
  if (!caseId.value) return
  if (!force && historyLoadedFor.value === key) {
    hseq++ // these rows stand: an answer still out is another test's
    historyError.value = ''
    return
  }
  const my = ++hseq
  historyError.value = ''
  try {
    const env = await api<ListEnvelope<HistoryItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testcases/${encodeURIComponent(caseId.value)}/results`,
      { params: { limit: 100, order: 'created:desc' } },
    )
    if (my !== hseq) return
    historyRows.value = env.data ?? []
    historyLoadedFor.value = key
  } catch (err) {
    if (my !== hseq) return
    historyRows.value = []
    historyLoadedFor.value = ''
    historyError.value = (err as Error).message || 'the server did not answer'
  }
}

// nothing is said before it is read (openspec fix-loading-states, R1): the
// rail's rows and the chips' numbers are the read's, held until it answers
const historyRead = computed(
  () => !!caseId.value && historyLoadedFor.value === `${project.value}:${caseId.value}`,
)
/** read, or there is nothing to read: no case named and no attempt's
 *  document on its way or lost (a bare /compare address) */
const historyAnswered = computed(
  () => historyRead.value || (!caseId.value && !anchorPending.value && !anchorError.value),
)
const historyFailure = computed(() => {
  if (historyRead.value) return ''
  const why = historyError.value || (caseId.value ? '' : anchorError.value)
  return why ? `The attempts failed to load: ${why}` : ''
})
const historyWaiting = computed(
  () => !historyAnswered.value && !historyFailure.value && (!!caseId.value || anchorPending.value),
)

function retryHistory() {
  if (caseId.value) void loadHistory(true)
  else void loadAnchor()
}

// --- MATRIX mode data (M3) ---------------------------------------------------------------

const variants = ref<MatrixVariant[]>([])
const matrixLoadedFor = ref('')
const matrixError = ref('')
let xseq = 0

function variantOfItem(r: ResultItem, anchor: ResultDetail | null): MatrixVariant {
  // wire-first, doc-merge for the ANCHOR: the listing's parameters
  // field is the family's own truth (the column set stays coherent
  // when the doc carries a stale subset); the anchor's doc values win
  // conflicts, the wire keys fill the gaps
  const params: Record<string, string> = {}
  for (const p of r.parameters ?? []) params[p.name] = String(p.value ?? '')
  if (r.id === resultParam.value && anchor) {
    for (const p of anchor.parameters ?? []) params[p.name] = String(p.value ?? '')
  }
  return {
    rid: r.id,
    status: String(r.status),
    duration: r.duration,
    seq: r.seq,
    createdAt: r.createdAt,
    message: r.message,
    params,
    isCurrent: r.id === resultParam.value,
  }
}

const matrixKey = computed(
  () => `${project.value}:${runParam.value}:${resultParam.value}:${anchorDoc.value?.fullName}`,
)

async function loadMatrix() {
  const fullName = anchorDoc.value?.fullName
  const key = matrixKey.value
  if (!fullName) return
  if (matrixLoadedFor.value === key) {
    xseq++ // these variants stand: an answer still out is another test's
    matrixError.value = ''
    return
  }
  const my = ++xseq
  matrixError.value = ''
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(runParam.value)}/results`,
      { params: { limit: 100, order: 'created:desc', filter: `full_name==${rsqlQuote(fullName)}`, fields: 'parameters' } },
    )
    if (my !== xseq) return
    const rows = (env.data ?? []).filter((r) => !r.retryOf)
    // the anchor result rides its own doc's parameters (authoritative)
    variants.value = rows.map((r) => variantOfItem(r, anchorDoc.value))
    if (!variants.value.some((v) => v.rid === resultParam.value)) {
      variants.value.unshift(variantOfItem(
        {
          id: resultParam.value, caseId: caseId.value, stableKey: '', status: (anchorDoc.value?.status ?? 'unknown') as ResultItem['status'],
          name: anchorDoc.value?.name, fullName, duration: anchorDoc.value?.duration ?? 0, startMs: 0, stopMs: 0,
          retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 0, createdAt: 0,
        },
        anchorDoc.value,
      ))
    }
    matrixLoadedFor.value = key
    matrixProbeTotal.value = variants.value.length
  } catch (err) {
    if (my !== xseq) return
    variants.value = []
    matrixLoadedFor.value = ''
    matrixError.value = (err as Error).message || 'the server did not answer'
  }
}

const matrixRead = computed(() => !!anchorDoc.value?.fullName && matrixLoadedFor.value === matrixKey.value)
/** read, or there is nothing to read (the history's own rule) */
const matrixAnswered = computed(
  () => matrixRead.value || (!anchorDoc.value?.fullName && !anchorPending.value && !anchorError.value),
)
const matrixFailure = computed(() => {
  if (matrixRead.value) return ''
  const why = matrixError.value || (anchorDoc.value ? '' : anchorError.value)
  return why ? `The variants failed to load: ${why}` : ''
})
const matrixWaiting = computed(
  () => !matrixAnswered.value && !matrixFailure.value && (!!anchorDoc.value || anchorPending.value),
)

function retryMatrix() {
  if (anchorDoc.value) void loadMatrix()
  else void loadAnchor()
}

// --- DEFECT mode data (M4) — the case-runs walk (the DefectCompareView law) --------------

interface DetailBody {
  defect: Defect
  links: { caseId: string }[]
  occurrences: { resultId: string; testrunId: string }[]
}

const defectDetail = ref<DetailBody | null>(null)
const groups = ref<CaseRunGroup[]>([])
const delta = ref<CaseRunsEnvelope['delta'] | null>(null)
const total = ref(0)
const resolvedBase = ref('')
const basePolicy = ref('')
/** the base as the walk's own answer names it, in a row's shape: it is an
 *  occurrence of the defect, so a match, and its body is the base's */
const namedBase = shallowRef<{ row: CaseRunRow; caseId: string; caseName: string } | null>(null)
const nextCursor = ref('')
const pinnedBase = ref('')
const walkLoading = ref(false)
const walkError = ref('')
const loadingMore = ref(false)
const moreError = ref('')
let walkSeq = 0
let moreSeq = 0
/** the walk that stands: its project, defect and pinned base */
let walkKey = ''
/** every row a walk of this view has read for ONE project and defect
 *  (fix-reader-visible-defects R6): a new walk starts at page 1, so a base
 *  picked from a later page is not on it. Shallow reactive: the base menu is
 *  computed from it */
const readRows = shallowReactive(new Map<string, { row: CaseRunRow; caseId: string; caseName: string }>())
/** whose rows those are */
let readFor = ''
/** the pages this walk asked by itself (the bounded auto-walk, below) */
let autoWalks = 0

function resetWalk() {
  moreSeq++ // a page still out is the former walk's
  groups.value = []
  delta.value = null
  total.value = 0
  resolvedBase.value = ''
  basePolicy.value = ''
  namedBase.value = null
  nextCursor.value = ''
  pinnedBase.value = ''
  loadingMore.value = false
  moreError.value = ''
  autoWalks = 0
}

async function fetchCaseRuns(cursor = ''): Promise<CaseRunsEnvelope> {
  const params: Record<string, string | number> = { limit: 50 }
  const base = cursor && pinnedBase.value ? pinnedBase.value : baseParam.value
  if (base) params.base = base
  if (cursor) params.cursor = cursor
  return api<CaseRunsEnvelope>(
    `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(defectParam.value)}/case-runs`,
    { params },
  )
}

function landWalk(env: CaseRunsEnvelope, append: boolean) {
  if (!append) {
    // the walk is back at page 1: a page asked before it would leave a hole
    moreSeq++
    loadingMore.value = false
    // the base is page 1's: a later page is asked with it pinned, so it
    // answers "explicit" for a default one
    const b = env.base
    resolvedBase.value = b?.rid ?? ''
    basePolicy.value = b?.resolved ?? ''
    namedBase.value = b?.testrunId
      ? { row: { rid: b.rid, testrunId: b.testrunId, runTitle: b.runTitle, at: b.at, status: b.status, match: true, body: 'same' }, caseId: b.caseId, caseName: b.caseName }
      : null
  }
  groups.value = append ? groups.value.concat(env.data ?? []) : (env.data ?? [])
  for (const g of env.data ?? []) for (const row of g.runs) readRows.set(row.rid, { row, caseId: g.caseId, caseName: g.caseName })
  delta.value = env.delta
  total.value = env.page?.total ?? groups.value.length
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
  if (!defectParam.value) return
  const my = ++walkSeq
  walkLoading.value = true
  walkError.value = ''
  const defectKey = `${project.value}:${defectParam.value}`
  if (defectKey !== readFor) readRows.clear()
  readFor = defectKey
  // a second read of the same walk keeps what stands (R1)
  const key = `${project.value}:${defectParam.value}:${baseParam.value}`
  if (key !== walkKey) resetWalk()
  walkKey = key
  try {
    const [env, det] = await Promise.all([
      fetchCaseRuns(),
      api<{ data: DetailBody & { occurrences: { resultId: string; testrunId: string }[]; defect: Defect; links: { caseId: string }[] } }>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(defectParam.value)}`,
      ),
    ])
    if (my !== walkSeq) return
    landWalk(env, false)
    defectDetail.value = det.data
  } catch (err) {
    if (my !== walkSeq) return
    walkError.value = (err as Error).message || 'The comparison could not be loaded'
  } finally {
    if (my === walkSeq) walkLoading.value = false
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
    landWalk(env, true)
  } catch (err) {
    if (my !== moreSeq) return
    moreError.value = (err as Error).message || 'the next page could not be loaded'
  } finally {
    if (my === moreSeq) loadingMore.value = false
  }
}

/** the defect mode's effective base: the ENVELOPE stays authoritative
 * (M4 keeps the endpoint's resolution); an explicit ?base= only ever
 * reaches the endpoint through the fetch params above */
const defectBaseRid = computed(() => resolvedBase.value)

const allRows = computed<CaseRunRow[]>(() => groups.value.flatMap((g) => g.runs))
const rowByRid = computed(() => {
  const m = new Map<string, CaseRunRow>()
  for (const r of allRows.value) m.set(r.rid, r)
  return m
})
/** what stands for a result on no loaded row: the walk's own naming of its
 *  base, newer than anything an earlier walk read, else that walk's row */
const unloaded = (rid: string) => (namedBase.value?.row.rid === rid ? namedBase.value : readRows.get(rid))
/** a side of the pair */
const rowOf = (rid: string) => rowByRid.value.get(rid) ?? unloaded(rid)?.row
const caseNameAt = (rid: string) => caseNameOf(groups.value, rid) || (unloaded(rid)?.caseName ?? '')
/** the base menu's entries (fix-reader-visible-defects R4, R5): every match
 *  read for the open defect, those of the loaded pages and those of its
 *  earlier walks, each once, newest first; nothing from memory while the walk
 *  is unread. A base on none of them is listed too, from the walk's answer,
 *  unless its run and test have an entry (another attempt) */
const baseOptions = computed(() => {
  const loaded = groups.value.flatMap((g) => g.runs.map((row) => ({ row, caseId: g.caseId, caseName: g.caseName })))
  const held = new Set(loaded.map((o) => o.row.rid))
  const earlier = delta.value ? [...readRows.values()].filter((o) => !held.has(o.row.rid)) : []
  const found = [...loaded, ...earlier].filter((o) => o.row.match)
  const named = namedBase.value
  if (named && !found.some((o) => sameRunAndTest(o, named))) found.push(named)
  return found.sort((a, b) => b.row.at - a.row.at)
})
type BaseOption = { row: CaseRunRow; caseId: string }
const sameRunAndTest = (a: BaseOption, b: BaseOption) => a.row.testrunId === b.row.testrunId && a.caseId === b.caseId
/** the entry that stands for the base: its own, else its run and test's */
const markedBase = computed(() => {
  const named = namedBase.value
  if (!named || baseOptions.value.some((o) => o.row.rid === baseRid.value)) return baseRid.value
  return baseOptions.value.find((o) => sameRunAndTest(o, named))?.row.rid ?? baseRid.value
})

// --- mode activation ---------------------------------------------------------------------

watch(
  [
    mode,
    caseId,
    () => anchorDoc.value?.id,
    defectParam,
    // the defect walk is keyed by its base: a new one asks a new walk (the
    // other modes pin their base over rows already read)
    () => (mode.value === 'defect' ? baseParam.value : ''),
  ],
  () => {
    // history rows load in EVERY mode (M8: the History segment's count
    // badge needs them wherever the user stands)
    if (caseId.value) void loadHistory()
    if (mode.value === 'matrix') void loadMatrix()
    if (mode.value === 'defect' && defectParam.value) void loadWalk()
    void historyPrefs.load()
  },
  { immediate: true },
)

/** an unknown :mode segment heals to history (replace — M8's routing
 * law keeps the URL honest) */
watch(modeRaw, (raw) => {
  if (!isModeKey(raw)) {
    void router.replace({ params: { ...route.params, mode: 'history' }, query: route.query, hash: route.hash })
  }
})

// --- base + target (the M1 grammar) ---------------------------------------------------------

/** the pinned base rid per mode (history/matrix: the anchor result by
 * default — the attempt the user came from; defect: the endpoint's
 * resolution) */
const baseRid = computed(() => {
  if (mode.value === 'defect') return defectBaseRid.value
  return baseParam.value || resultParam.value
})

/** the rail's comparable rows per mode (the walk order) */
const railRows = computed<{ rid: string; run: string }[]>(() => {
  if (mode.value === 'history') {
    return historyRows.value.map((h) => ({ rid: h.id, run: h.testrun?.id ?? runParam.value }))
  }
  if (mode.value === 'matrix') {
    return variants.value.map((v) => ({ rid: v.rid, run: runParam.value }))
  }
  return allRows.value.map((r) => ({ rid: r.rid, run: r.testrunId }))
})

/** the visible (filtered) rail, minus the base row — the pager's walk */
const visibleRids = computed<string[]>(() => {
  if (mode.value === 'history') {
    const base = historyRows.value.find((h) => h.id === baseRid.value)
    return historyRows.value
      .filter((h) => hFilterPasses(h))
      .map((h) => h.id)
      .filter((rid) => rid !== baseRid.value || !base)
  }
  if (mode.value === 'matrix') {
    return variants.value.filter((v) => mFilterPasses(v)).map((v) => v.rid)
  }
  return walkItems(dgroups.value)
    .filter((it) => it.kind === 'row' && it.row)
    .map((it) => (it as { row: CaseRunRow }).row.rid)
    .filter((rid) => rid !== baseRid.value)
})

const targetRid = computed(() => {
  const h = hashRid()
  if (h && railRows.value.some((r) => r.rid === h) && h !== baseRid.value) return h
  const def = defaultTarget()
  return def && def !== baseRid.value ? def : ''
})

/** M8's sensible default target per mode: the previous attempt
 * (history), the first variant that differs (matrix), the oldest
 * MATCH occurrence (defect — the defect's own signal, fallback the
 * oldest row) */
function defaultTarget(): string {
  if (mode.value === 'history') return defaultHistoryTarget(historyRows.value, baseRid.value)
  if (mode.value === 'matrix') return defaultMatrixTarget(variants.value, baseRid.value)
  const others = [...allRows.value].filter((r) => r.rid !== baseRid.value).sort((a, b) => a.at - b.at)
  return others.find((r) => r.match)?.rid ?? others[0]?.rid ?? ''
}

/** pin the default target's hash when a landing carries none (the
 * run-compare's autoSelectFirst law: never land on an empty pane) */
watch(
  [targetRid, () => railRows.value.length],
  () => {
    if (!targetRid.value || hashRid()) return
    if (mode.value === 'defect' && !resolvedBase.value) return
    void router.replace({ query: route.query, hash: `#${encodeURIComponent(targetRid.value)}` })
  },
)

function selectTarget(rid: string) {
  if (rid === hashRid()) return
  void router.replace({ query: route.query, hash: `#${encodeURIComponent(rid)}` })
}

/** set as base — PUSH (Back restores the old base, the defect
 * precedent, M1); the target hash clears so the default target law
 * re-picks against the new base. The defect mode's Oldest default
 * clears ?base= entirely (the endpoint's own resolution returns) */
function setBase(rid: string) {
  // an unread walk has no base to match: Oldest still clears a named one
  if (rid === baseRid.value && (rid || !baseParam.value)) return
  const query = { ...route.query }
  if (!rid || (rid === resultParam.value && mode.value !== 'defect')) delete query.base
  else query.base = rid
  void router.push({ query, hash: '' })
}

/** swap trades base and target everywhere (M1) */
function swap() {
  if (!canSwap.value) return
  const b = baseRid.value
  const t = targetRid.value
  void router.push({ query: { ...route.query, base: t }, hash: `#${encodeURIComponent(b)}` })
}

/** the rail has been read: before that there is nothing to pick a target
 *  from, and a failed read is the rail's to say (one failure, one message) */
const railAnswered = computed(() =>
  mode.value === 'history' ? historyAnswered.value
  : mode.value === 'matrix' ? matrixAnswered.value
  : !!delta.value || !defectParam.value,
)

/** defect mode: the server takes only an occurrence as a base, so a target
 *  that is none cannot swap into it */
const swapNoMatch = computed(
  () => mode.value === 'defect' && !!targetRid.value && !rowByRid.value.get(targetRid.value)?.match,
)
const canSwap = computed(
  () => !!baseRid.value && !!targetRid.value && baseRid.value !== targetRid.value && !swapNoMatch.value,
)

// --- S1 filters -----------------------------------------------------------------------------

// history
const hFilter = ref<HistoryFilterState>(emptyHistoryFilter())
const hText = ref('')

function hFilterPasses(h: HistoryItem): boolean {
  if (!historyRowPasses(hFilter.value, historyRows.value, baseRid.value, h)) return false
  if (hText.value.trim() && !matchesHistory(h, hText.value.trim())) return false
  return true
}

const hFacetSources = computed(() => historyFacetSources(historyRows.value))

/** the shared filter bar's chip handler per mode (statuses multi-select;
 * 'differs' is its own toggle) */
function onHistoryChip(k: string) {
  if (k === 'differs') {
    hFilter.value = { ...hFilter.value, differsOnly: !hFilter.value.differsOnly }
    return
  }
  const next = new Set(hFilter.value.statuses)
  if (next.has(k)) next.delete(k)
  else next.add(k)
  hFilter.value = { ...hFilter.value, statuses: next }
}

function onMatrixChip(k: string) {
  if (k === 'differs') {
    mFilter.value = { ...mFilter.value, differsOnly: !mFilter.value.differsOnly }
    return
  }
  const next = new Set(mFilter.value.statuses)
  if (next.has(k)) next.delete(k)
  else next.add(k)
  mFilter.value = { ...mFilter.value, statuses: next }
}

// matrix
const mFilter = ref<MatrixFilterState>(emptyMatrixFilter())
const mText = ref('')

function mFilterPasses(v: MatrixVariant): boolean {
  if (!matrixRowPasses(mFilter.value, variants.value, baseRid.value, v)) return false
  if (mText.value.trim()) {
    const needle = mText.value.trim().toLowerCase()
    const hit = Object.entries(v.params).some(([k, val]) => k.toLowerCase().includes(needle) || val.toLowerCase().includes(needle))
    if (!hit) return false
  }
  return true
}

const mCols = computed(() => matrixColumns(variants.value))

function mFacetSource(param: string): { value: string; count: number }[] {
  const counts = new Map<string, number>()
  for (const v of variants.value) {
    const val = v.params[param] ?? ''
    counts.set(val, (counts.get(val) ?? 0) + 1)
  }
  return [...counts.entries()].map(([value, count]) => ({ value, count })).sort((a, b) => b.count - a.count)
}

/** S2: group-by rides ?group= (replace) */
function setGroup(g: string) {
  const query = { ...route.query }
  if (g) query.group = g
  else delete query.group
  void router.replace({ query, hash: route.hash })
}

// defect (the caseRunsView law)
const dFilter = ref<CaseRunFilterState>(defaultFilterState())
const dgroups = computed(() => filterGroups(groups.value, dFilter.value))
const dchips = computed<FilterChip[]>(() =>
  caseRunChips(delta.value).map((c) => ({
    key: c.key,
    label: c.label,
    // no number before the walk answers, and none from a failed one (R1)
    count: delta.value || !defectParam.value ? c.count : undefined,
    unread: !!walkError.value,
    pressed: c.key === 'matches' ? dFilter.value.onlyMatches : dFilter.value.statuses.has(c.key),
    disabled: c.count === 0,
    tone: c.tone,
    testid: `crg-chip-${c.key}`,
  })),
)

function onDefectChip(key: string) {
  dFilter.value = toggleChip(dFilter.value, key as never)
}

/** the bounded auto-walk (the run-compare law, ported from the defect
 * view): the delta is the whole set's truth, so an ACTIVE filter never
 * sits half-loaded behind unloaded pages. The AND of matches×status
 * is not derivable from the delta, so the walk target is the wider
 * bound: all matches (when Only matches is on) or all rows (a status
 * chip is on). The text filter never triggers a walk. */
const MAX_AUTO_WALKS = 12
const rowsTotal = computed(() => {
  const d = delta.value
  if (!d) return 0
  return d.failed + d.broken + d.passed + d.skipped + d.unknown
})

watch(
  [() => groups.value.length, () => walkLoading.value, dFilter],
  () => {
    if (mode.value !== 'defect') return
    if (walkLoading.value || !delta.value || !nextCursor.value || loadingMore.value) return
    if (autoWalks >= MAX_AUTO_WALKS) return
    const loadedMatches = allRows.value.filter((r) => r.match).length
    const need = dFilter.value.onlyMatches
      ? loadedMatches < (delta.value?.matches ?? 0)
      : dFilter.value.statuses.size > 0
        ? allRows.value.length < rowsTotal.value
        : false
    if (need) {
      autoWalks++
      void loadMore()
    }
  },
  { immediate: true },
)

/** the status chips' label: Allure's word WITH its count, the tree status
 *  filter's grammar ("Failed 2 · Broken 1 · Passed 12 · Skipped 1" in the
 *  vendored report, `.parity/awesome-light.png`): L36's count-capsule arm
 *  ("Allure's word in the count capsules, the stat labels and the
 *  report's result-status line"), the arm the migrated Lists'
 *  `TorStatusCounts` read under. A filter over the tree is a count, not a
 *  result's chip: the lowercase palette word is the chip's (the pair
 *  header's, the direct view's: Allure's `StatusLabel`). "Differs from
 *  base" is a label, sentence case as any label reads */
const chipLabel = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

/** the filter chip rows for history/matrix (the shared CompareFilterBar) */
const hChips = computed<FilterChip[]>(() => {
  const counts = new Map<string, number>()
  for (const h of historyRows.value) counts.set(h.status, (counts.get(h.status) ?? 0) + 1)
  const differs = historyRows.value.filter((h) => attemptDiffers(historyRows.value.find((x) => x.id === baseRid.value), h)).length
  return [
    ...['failed', 'broken', 'passed', 'skipped'].map((s) => ({
      key: s,
      label: chipLabel(s),
      count: historyAnswered.value ? (counts.get(s) ?? 0) : undefined,
      unread: !historyAnswered.value && !historyWaiting.value,
      pressed: hFilter.value.statuses.has(s),
      disabled: (counts.get(s) ?? 0) === 0 && !hFilter.value.statuses.has(s),
      tone: s,
      testid: `cmp-hchip-${s}`,
    })),
    {
      key: 'differs',
      label: 'Differs from base',
      count: historyAnswered.value ? differs : undefined,
      unread: !historyAnswered.value && !historyWaiting.value,
      pressed: hFilter.value.differsOnly,
      disabled: differs === 0 && !hFilter.value.differsOnly,
      toneClass: 'diff' as const,
      testid: 'cmp-hchip-differs',
    },
  ]
})

const mChips = computed<FilterChip[]>(() => {
  const counts = new Map<string, number>()
  for (const v of variants.value) counts.set(v.status, (counts.get(v.status) ?? 0) + 1)
  const differs = variants.value.filter((v) => v.rid !== baseRid.value && v.status !== (variants.value.find((x) => x.rid === baseRid.value)?.status ?? '')).length
  return [
    ...['failed', 'broken', 'passed', 'skipped'].map((s) => ({
      key: s,
      label: chipLabel(s),
      count: matrixAnswered.value ? (counts.get(s) ?? 0) : undefined,
      unread: !matrixAnswered.value && !matrixWaiting.value,
      pressed: mFilter.value.statuses.has(s),
      disabled: (counts.get(s) ?? 0) === 0 && !mFilter.value.statuses.has(s),
      tone: s,
      testid: `cmp-mchip-${s}`,
    })),
    {
      key: 'differs',
      label: 'Differs from base',
      count: matrixAnswered.value ? differs : undefined,
      unread: !matrixAnswered.value && !matrixWaiting.value,
      pressed: mFilter.value.differsOnly,
      disabled: differs === 0 && !mFilter.value.differsOnly,
      toneClass: 'diff' as const,
      testid: 'cmp-mchip-differs',
    },
  ]
})

// --- the pair docs ------------------------------------------------------------------------------

const baseDoc = ref<ResultDetail | null>(null)
const targetDoc = ref<ResultDetail | null>(null)
const docsLoading = ref(false)
const docsError = ref('')
const docCache = new Map<string, ResultDetail>()
let pairSeq = 0

/** the run a result is under, as the rail, the walk's naming of its base or an
 *  earlier walk has it */
const readRun = (rid: string): string | undefined => railRows.value.find((r) => r.rid === rid)?.run ?? unloaded(rid)?.row.testrunId

/** '' for a defect's row that nothing has named: no run stands in for it but
 *  the address's own, for the address's own result */
function runOf(rid: string): string {
  const read = readRun(rid)
  if (read) return read
  return mode.value !== 'defect' || rid === resultParam.value ? runParam.value : ''
}

async function loadPairDocs() {
  const b = baseRid.value
  const t = targetRid.value
  if (!b || !t || b === t) {
    baseDoc.value = null
    targetDoc.value = null
    docsError.value = ''
    return
  }
  const my = ++pairSeq
  baseDoc.value = null
  targetDoc.value = null
  docsError.value = ''
  docsLoading.value = true
  const load = async (rid: string): Promise<ResultDetail> => {
    const run = runOf(rid)
    const key = `${run}:${rid}`
    const cached = docCache.get(key)
    if (cached) return cached
    const doc = await fetchResultDoc(project.value, run, rid)
    docCache.set(key, doc)
    return doc
  }
  try {
    const [bd, td] = await Promise.all([load(b), load(t)])
    if (my !== pairSeq) return
    baseDoc.value = bd
    targetDoc.value = td
  } catch (err) {
    if (my !== pairSeq) return
    docsError.value = (err as Error).message || 'a side could not be loaded'
  } finally {
    if (my === pairSeq) docsLoading.value = false
  }
}

watch([baseRid, targetRid], () => void loadPairDocs(), { immediate: true })

// --- the PairHeader adapter ------------------------------------------------------------------------

function statusOf(rid: string): string {
  if (mode.value === 'history') return historyRows.value.find((h) => h.id === rid)?.status ?? 'unknown'
  if (mode.value === 'matrix') return variants.value.find((v) => v.rid === rid)?.status ?? 'unknown'
  return rowOf(rid)?.status ?? 'unknown'
}

function durationOf(rid: string): number {
  if (mode.value === 'history') return historyRows.value.find((h) => h.id === rid)?.duration ?? 0
  if (mode.value === 'matrix') return variants.value.find((v) => v.rid === rid)?.duration ?? 0
  if (rid === baseRid.value) return baseDoc.value?.duration ?? 0
  return targetDoc.value?.duration ?? 0
}

const pair = computed<ComparePairW | null>(() => {
  const b = baseRid.value
  const t = targetRid.value
  if (!b || !t || b === t) return null
  if (mode.value === 'defect') {
    const meta = defectPairMeta(rowOf(b), rowByRid.value.get(t)!)
    return {
      caseId: caseId.value,
      stableKey: '',
      base: { rid: b, status: statusOf(b), duration: durationOf(b) },
      current: { rid: t, status: statusOf(t), duration: durationOf(t) },
      transition: meta.transition,
      changed: meta.changed,
    }
  }
  const bs = statusOf(b)
  const ts = statusOf(t)
  const bothFailing = (s: string) => s === 'failed' || s === 'broken'
  const transition: ComparePairW['transition'] =
    bs === ts ? (bothFailing(ts) ? 'still-failing' : 'unchanged') : bothFailing(ts) && !bothFailing(bs) ? 'newly-failing' : !bothFailing(ts) && bothFailing(bs) ? 'fixed' : 'content-changed'
  return {
    caseId: caseId.value,
    stableKey: '',
    base: { rid: b, status: bs, duration: durationOf(b) },
    current: { rid: t, status: ts, duration: durationOf(t) },
    transition,
    changed: transition === 'newly-failing' || transition === 'fixed' || transition === 'content-changed',
  }
})

const neighbors = computed(() => {
  const list = visibleRids.value
  const idx = list.indexOf(targetRid.value)
  if (idx < 0) return undefined
  return {
    prev: pairStub(idx > 0 ? list[idx - 1] : undefined),
    next: pairStub(idx < list.length - 1 ? list[idx + 1] : undefined),
    index: idx + 1,
    total: list.length,
  }
})

/** a neighbor row as the minimal ComparePairW PairHeader's pager law
 * needs (truthiness + the rid for tooltips) */
function pairStub(rid: string | undefined): ComparePairW | undefined {
  if (!rid) return undefined
  return {
    caseId: caseId.value,
    stableKey: '',
    base: { rid: baseRid.value, status: statusOf(baseRid.value), duration: durationOf(baseRid.value) },
    current: { rid, status: statusOf(rid), duration: durationOf(rid) },
    transition: 'unchanged',
    changed: false,
  }
}

function step(dir: -1 | 1) {
  const n = neighbors.value
  if (!n) return
  const to = dir < 0 ? n.prev : n.next
  if (to) selectTarget(to.current!.rid)
}

/** S4: the shell's rail-step — move the selection through the visible walk */
function railStep(dir: -1 | 1) {
  step(dir)
}

// --- M4: the per-mode pair line + diff body -----------------------------------------------------------

const pairLine = computed<PairLineChip[]>(() => {
  if (mode.value === 'history') {
    return historyPairLine(historyRows.value.find((h) => h.id === baseRid.value), historyRows.value.find((h) => h.id === targetRid.value))
  }
  if (mode.value === 'matrix') {
    return matrixPairLine(variants.value.find((v) => v.rid === baseRid.value), variants.value.find((v) => v.rid === targetRid.value))
  }
  return defectPairLine(
    defectDetail.value?.defect ?? null,
    caseNameAt(baseRid.value),
    caseNameAt(targetRid.value),
  )
})

/** the defect order (M4): message → trace → steps — Error first */
const DEFECT_SECTIONS = [
  { key: 'error', title: 'Error' },
  { key: 'steps', title: 'Steps' },
  { key: 'properties', title: 'Properties' },
] as const

/** matrix: Steps + Error only — Parameters lead above, run/env/timing
 * collapse into the Same run caption */
const MATRIX_SECTIONS = [
  { key: 'steps', title: 'Steps' },
  { key: 'error', title: 'Error' },
] as const

const matrixDeltaRows = computed(() => paramDeltaRows(variants.value.find((v) => v.rid === baseRid.value), variants.value.find((v) => v.rid === targetRid.value)))

// --- DualReport rows (the side-by-side columns) ----------------------------------------------------------

function dualRow(rid: string): ResultItem | null {
  if (mode.value === 'history') {
    const h = historyRows.value.find((x) => x.id === rid)
    if (!h) return null
    return { ...(h as unknown as ResultItem), id: rid, caseId: caseId.value }
  }
  if (mode.value === 'matrix') {
    const v = variants.value.find((x) => x.rid === rid)
    if (!v) return null
    return {
      id: rid, caseId: caseId.value, stableKey: '', status: v.status as ResultItem['status'],
      name: anchorDoc.value?.name, fullName: anchorDoc.value?.fullName, duration: v.duration,
      startMs: 0, stopMs: 0, retryOf: '', isLatest: true, flaky: false, flakyHint: false,
      seq: v.seq, createdAt: v.createdAt,
    }
  }
  const row = rowOf(rid)
  if (!row) return null
  return {
    id: rid, caseId: '', stableKey: '', status: row.status as ResultItem['status'],
    name: caseNameAt(rid), fullName: caseNameAt(rid), duration: durationOf(rid),
    startMs: row.at, stopMs: row.at, retryOf: '', isLatest: true, flaky: false, flakyHint: false,
    seq: 0, createdAt: row.at,
  }
}

const dualBase = computed(() => (pair.value ? dualRow(baseRid.value) : null))
const dualTarget = computed(() => (pair.value ? dualRow(targetRid.value) : null))

// --- the mode switch (M8) --------------------------------------------------------------------------------

const segments = computed(() => {
  const histCount = historyRows.value.length || undefined
  const histDisabled = !caseId.value || (historyRows.value.length > 0 && historyRows.value.length < 2 && historyLoadedFor.value !== '')
  const mtxCount = matrixProbeTotal.value
  const mtxDisabled = !runParam.value || !resultParam.value || (mtxCount !== undefined && mtxCount < 2)
  const defectsAnswered = !resultParam.value || defectsReadFor.value === resultParam.value
  const defDisabled = anchorDefects.value.length === 0 || defectsReadFor.value !== resultParam.value
  // the document failed: the probe is never asked
  const defectsLost = defectsFailed.value || !!anchorError.value
  return [
    {
      key: 'history' as const,
      label: 'History',
      count: histCount,
      disabled: !!histDisabled,
      reason: historyAnswered.value ? 'This test has no other attempt yet.' : historyFailure.value || 'History, loading',
    },
    {
      key: 'matrix' as const,
      label: 'Matrix',
      count: mtxCount,
      disabled: mtxDisabled,
      reason: 'No parameter variants.',
    },
    {
      key: 'defect' as const,
      label: 'Defect',
      disabled: defDisabled,
      reason: defectsAnswered ? 'Not linked to a defect.' : defectsLost ? 'The defects could not be read.' : 'Defect, loading',
    },
  ]
})

/** the defect menu (several defects → a small menu, M8) */
const defectMenuOpen = ref(false)

async function selectMode(m: CompareModeKey) {
  if (m === mode.value) return
  if (m === 'defect') {
    if (anchorDefects.value.length > 1) {
      defectMenuOpen.value = !defectMenuOpen.value
      return
    }
    const d = anchorDefects.value[0]
    if (!d) return
    void router.push({
      params: { ...route.params, mode: 'defect' },
      query: { ...route.query, defect: d.id },
      hash: '',
    })
    return
  }
  const query: Record<string, string> = { ...filteredQuery(['defect', 'group']) }
  void router.push({ params: { ...route.params, mode: m }, query, hash: '' })
}

function selectDefect(d: Defect) {
  defectMenuOpen.value = false
  void router.push({
    params: { ...route.params, mode: 'defect' },
    query: { ...filteredQuery(['group']), defect: d.id },
    hash: '',
  })
}

/** the compare's OWN params never ride along (the back-link law) */
function filteredQuery(drop: string[]): Record<string, string> {
  const out = new Map<string, string>()
  for (const [k, v] of Object.entries(route.query)) {
    if (drop.includes(k) || k === 'base' || !isSafeQueryKey(k)) continue
    const first = Array.isArray(v) ? v[0] : v
    if (first !== null && first !== undefined) out.set(k, String(first))
  }
  return Object.fromEntries(out)
}

// --- the back affordance (M2/M7/S3: deterministic, tab-carrying) -------------------------------------------

const backTarget = computed(() => {
  if (mode.value === 'defect' && defectParam.value) {
    return {
      name: 'defect-detail',
      params: { ...projectParams(project.value), defectId: defectParam.value },
      query: { tab: 'testcases' },
    }
  }
  const query = new Map<string, string>()
  for (const [k, v] of Object.entries(route.query)) {
    if (['base', 'group', 'defect', 'case', 'mode', 'result', 'run'].includes(k) || !isSafeQueryKey(k)) continue
    const first = Array.isArray(v) ? v[0] : v
    if (first !== null && first !== undefined) query.set(k, String(first))
  }
  const out = Object.fromEntries(query)
  return runParam.value
    ? {
        name: 'testrun-report',
        params: { ...projectParams(project.value), testrunId: runParam.value },
        query: out,
        hash: resultParam.value ? `#${encodeURIComponent(resultParam.value)}` : route.hash,
      }
    : { name: 'testruns', params: projectParams(project.value), query: out }
})

/** the back link's word: the PARENT PAGE'S name (add-ui-page-anatomy
 *  design 5: "‹ <Parent page name>", the plural for an entity list),
 *  never a sentence: the run report the compare came from, or the
 *  Defects registry the defect mode came from (the primitive renders "‹
 *  label" and names it "Back to label") */
const backLabel = computed(() => (mode.value === 'defect' ? 'Defects' : 'Run report'))
const back = computed(() => ({ label: backLabel.value, to: backTarget.value }))

/** ZEN (S6, §7.6): the compare surfaces are ZEN_ROUTES; the toggle
 *  rides the head's actions (the registry owns f/Esc). `zenOn` is a
 *  TOP-LEVEL ref binding — the template unwraps it (the run-compare
 *  page's vue-tsc catch) */
const zen = useZen()
const zenOn = zen.active

/** M2: the whole-run pairing link (history mode's toolbar extra) */
const wholeRunsTo = computed(() =>
  runParam.value
    ? { name: 'testrun-compare', params: { ...projectParams(project.value), testrunId: runParam.value }, query: filteredQuery([]) }
    : null,
)

// --- the history rail's label columns (the HistoryKeyPicker grammar) ---------------------------------------

function historyDims(h: HistoryItem): { lane: 'label' | 'prop'; key: string; value: string }[] {
  const out: { lane: 'label' | 'prop'; key: string; value: string }[] = []
  for (const token of historyPrefs.columnsFor(project.value)) {
    const p = parseHistoryColumnKey(token)
    if (!p) continue
    if (p.lane === 'label') {
      for (const l of h.labels ?? []) {
        if (l.name === p.key) out.push({ lane: 'label', key: p.key, value: l.value })
      }
    } else {
      const v = h.testrun?.properties?.[p.key]
      if (v !== undefined) out.push({ lane: 'prop', key: p.key, value: v })
    }
  }
  return out
}

// --- the defect bulk bar (the DefectCompareView tiers, ported) ----------------------------------------------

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
  const linked = new Set((defectDetail.value?.links ?? []).map((l) => l.caseId))
  return selectedCases.value.filter((c) => !linked.has(c.caseId))
})

function compareSelected() {
  const base = selectedMatchRows.value[0]
  if (!base) return
  const rest = selectedRowsAll.value.filter((r) => r.rid !== base.rid).sort((a, b) => b.at - a.at)
  const target = rest[0]
  if (!target) return
  selectedRids.value = []
  void router.push({ query: { ...route.query, base: base.rid }, hash: `#${encodeURIComponent(target.rid)}` })
}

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
  pinSplitOccurrences(defectParam.value, occs)
  toast.info(
    `${occs.length} occurrence${occs.length === 1 ? '' : 's'} pinned for the pattern editor: opening the Signature tab.`,
  )
  selectedRids.value = []
  void router.push({
    name: 'defect-detail',
    params: { ...projectParams(project.value), defectId: defectParam.value },
    query: { tab: 'signature' },
  })
}

function linkSelected() {
  const cases = unlinkedCases.value
  const d = defectDetail.value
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

// --- S4: b sets the base on the focused rail row -----------------------------------------------------------

function railSetBase() {
  const focused = document.activeElement?.closest<HTMLElement>('[data-testid^="pvt-row-"],[data-testid^="crv-hist-"]')
  const rid = focused?.dataset.rid ?? focused?.getAttribute('data-rid')
  if (rid && rid !== baseRid.value) setBase(rid)
}

// --- the base trigger's label (S3: one anatomy, the mode's value) ----------

const baseLabel = computed(() => {
  if (mode.value === 'history') {
    const h = historyRows.value.find((x) => x.id === baseRid.value)
    const tail = runNameTail(h?.testrun?.title)
    return `${shortId('run', h?.testrun?.id)}${tail ? ` ${tail}` : ''}`
  }
  if (mode.value === 'matrix') {
    const v = variants.value.find((x) => x.rid === baseRid.value)
    if (!v) return 'this variant'
    const vals = mCols.value.varying.map((p) => v.params[p] ?? '').filter(Boolean)
    return vals.length ? vals.join(' · ') : 'this variant'
  }
  // an unread walk names no base
  if (!delta.value) return ''
  const row = rowOf(baseRid.value)
  if (row) return shortId('run', row.testrunId)
  // a walk that names no base: a named one is not the oldest either
  return basePolicy.value === 'explicit' ? '' : 'oldest'
})

const baseMeta = computed(() => {
  if (mode.value === 'history') {
    const h = historyRows.value.find((x) => x.id === baseRid.value)
    return h ? absTime(h.createdAt) : ''
  }
  if (mode.value === 'matrix') {
    return baseRid.value === resultParam.value ? 'this attempt' : ''
  }
  return delta.value && basePolicy.value !== 'explicit' ? 'default' : ''
})
</script>

<template>
  <div class="cmv-page">
    <!-- THE PANE HEAD on TorPaneHeader level 1 (add-ui-page-anatomy
         task 4.D; design 2's TWO ROWS, the master's form): the TOP
         row leads with the back link ("‹ Run report", "‹ Defects": the
         parent page's name, design 5) and the mode's own verb (history's
         "Compare whole runs"), and carries the controls at the right:
         zen, the ModeSwitch (the mode as tabs), the pinned base, Swap,
         the presentation switch; the TITLE row beneath holds the h1
         "Compare" (the mode is a tab, never a noun after the title: design 5). The filter
         row sits under it, then the shell's split. The surface's chrome
         (the raised background, the rule under the head, the gutters)
         is the host's: the wrappers. The head lives HERE, not in
         CompareShell: L26 counts the level-1 headers over each view's
         reach, and this zone's three views share report/compare/**
         (CompareShell's own doc carries the finding). -->
    <div class="cmv-head">
      <TorPaneHeader
        class="cmv-pane-head"
        :level="1"
        title="Compare"
        :back="back"
      >
        <template #nav>
          <!-- history's run-scope tool: a VERB in the head's nav slot (the
           primitive's verb rule: secondary, sm/500, a 28px minimum) -->
          <router-link
            v-if="mode === 'history' && wholeRunsTo"
            class="cmv-wholetestruns tor-pane-header-verb tor-hit"
            :to="wholeRunsTo"
            title="The run-scope pairing: every case of the two runs"
            data-testid="cmp-wholetestruns"
          >Compare whole runs</router-link>
          <!-- several defects: the small menu (M8) -->
          <div
            v-if="defectMenuOpen"
            class="cmv-defmenu"
            data-testid="cmp-defect-menu"
          >
            <button
              v-for="d in anchorDefects"
              :key="d.id"
              type="button"
              class="cmv-defopt tor-ring-inset"
              :title="d.title"
              @click="selectDefect(d)"
            >
              <span class="cmv-defopt-title">{{ d.title }}</span>
              <span class="cmv-defopt-meta tor-nums">{{ d.occurrences }} occurrences</span>
            </button>
          </div>
        </template>
        <template #actions>
          <div class="cmv-actions">
            <button
              v-if="zen.capable"
              type="button"
              class="cmv-zen tor-hit"
              data-testid="compare-zen"
              :class="{ on: zenOn }"
              :title="zenOn ? 'Exit zen (F)' : 'Zen: hide app chrome (F)'"
              :aria-label="zenOn ? 'Exit zen' : 'Zen'"
              :aria-pressed="zenOn"
              @click="zen.toggle()"
            >
              <TorIcon
                name="fullscreen"
                :size="14"
              />
            </button>
            <!-- the mode as tabs (design 5): History · Matrix · Defect,
                 the unavailable modes visible and disabled with their
                 reason (M8) -->
            <ModeSwitch
              :segments="segments"
              :active="mode"
              @select="selectMode"
            />

            <!-- the pinned base trigger (S3): one anatomy, the mode's own menu -->
            <BaseTrigger
              :label="baseLabel"
              :meta="baseMeta"
              :title="`The pinned base: every target in the rail compares against it`"
            >
              <div class="cmv-basemenu">
                <template v-if="mode === 'history'">
                  <button
                    v-for="h in historyRows"
                    :key="h.id"
                    type="button"
                    class="cmv-baseopt tor-ring-inset"
                    :class="{ on: h.id === baseRid }"
                    :aria-current="h.id === baseRid ? 'true' : undefined"
                    :data-testid="`cmp-base-${h.id}`"
                    @click="setBase(h.id)"
                  >
                    <span class="cmv-baseopt-main">{{ shortId('run', h.testrun?.id) }} {{ runNameTail(h.testrun?.title) || '' }}</span>
                    <TorMetaLine
                      class="cmv-baseopt-meta"
                      :items="[h.status, absTime(h.createdAt)]"
                    />
                  </button>
                </template>
                <template v-else-if="mode === 'matrix'">
                  <div class="cmv-baseopt-table">
                    <ParamVariantTable
                      :variants="variants"
                      :base-rid="baseRid"
                      :target-rid="targetRid"
                      @select="setBase"
                    />
                  </div>
                </template>
                <template v-else>
                  <button
                    type="button"
                    class="cmv-baseopt tor-ring-inset"
                    :class="{ on: !!delta && basePolicy !== 'explicit' }"
                    data-testid="cmp-base-oldest"
                    @click="setBase('')"
                  >
                    <span class="cmv-baseopt-main">Oldest occurrence</span>
                    <span class="cmv-baseopt-meta">default</span>
                  </button>
                  <button
                    v-for="o in baseOptions"
                    :key="o.row.rid"
                    type="button"
                    class="cmv-baseopt tor-ring-inset"
                    :class="{ on: o.row.rid === markedBase }"
                    :aria-current="o.row.rid === markedBase ? 'true' : undefined"
                    :data-testid="`cmp-base-${o.row.rid}`"
                    @click="setBase(o.row.rid)"
                  >
                    <span class="cmv-baseopt-main">{{ o.caseName || o.row.rid }}</span>
                    <span class="cmv-baseopt-meta tor-nums">
                      <span class="tor-mono">{{ shortId('run', o.row.testrunId) }}</span>
                      {{ relTime(o.row.at) }}
                    </span>
                  </button>
                </template>
              </div>
            </BaseTrigger>
            <button
              type="button"
              class="cmv-swap tor-hit"
              :title="swapNoMatch ? 'Only an occurrence of the defect can be the base' : 'Swap base and target'"
              aria-label="Swap base and target"
              :disabled="!canSwap"
              data-testid="cmp-swap"
              @click="swap"
            >
              <TorIcon
                class="cmv-swap-icon"
                name="sort"
                :size="16"
              />
            </button>
            <!-- the presentation switch (the cv-mode anatomy): Diff | Side
                 by side; d/s write it (the shell's registry) -->
            <div
              class="cmv-viewmode"
              role="group"
              aria-label="Compare presentation"
              data-testid="cmp-viewmode"
            >
              <button
                type="button"
                class="cmv-viewmode-btn tor-ring-inset tor-hit"
                :class="{ on: viewMode === 'diff' }"
                :aria-pressed="viewMode === 'diff'"
                title="The pair's content diff (d)"
                data-testid="cmp-viewmode-diff"
                @click="setViewMode('diff')"
              >
                Diff
              </button>
              <button
                type="button"
                class="cmv-viewmode-btn tor-ring-inset tor-hit"
                :class="{ on: viewMode === 'dual' }"
                :aria-pressed="viewMode === 'dual'"
                title="Both sides' test details, side by side (s)"
                data-testid="cmp-viewmode-dual"
                @click="setViewMode('dual')"
              >
                Side by side
              </button>
            </div>
          </div>
        </template>
      </TorPaneHeader>

      <!-- the filter row (S1): the shared CompareFilterBar (kept: no
           TorFilter grammar, design 9) + the mode's facets + matrix's
           Group by, under the title row -->
      <div class="cmv-row2">
        <div class="cmv-filters">
          <CompareFilterBar
            v-if="mode === 'defect'"
            v-model:filter="dFilter.q"
            :chips="dchips"
            filter-placeholder="Filter cases and runs…"
            filter-label="Filter cases and runs"
            aria-label="Filter the case-run rail"
            @chip="onDefectChip"
          />
          <template v-else>
            <CompareFilterBar
              v-if="mode === 'history'"
              v-model:filter="hText"
              :chips="hChips"
              filter-placeholder="Filter attempts…"
              filter-label="Filter the attempts"
              aria-label="Filter the attempts rail"
              @chip="onHistoryChip"
            />
            <CompareFilterBar
              v-else
              v-model:filter="mText"
              :chips="mChips"
              filter-placeholder="Filter parameter values…"
              filter-label="Filter the variants"
              aria-label="Filter the variants rail"
              @chip="onMatrixChip"
            />
            <div class="cmv-facets">
              <template v-if="mode === 'history'">
                <FacetMenu
                  v-for="src in hFacetSources"
                  :key="src.key"
                  :label="src.key"
                  :values="src.values"
                  :chosen="hFilter.facets[src.key] ?? new Set()"
                  @toggle="(v) => { const s = new Set(hFilter.facets[src.key] ?? new Set()); s.has(v) ? s.delete(v) : s.add(v); hFilter.facets = { ...hFilter.facets, [src.key]: s } }"
                  @clear="() => { const next = { ...hFilter.facets }; delete next[src.key]; hFilter.facets = next }"
                />
                <HistoryKeyPicker
                  :rows="historyRows"
                  :project="project"
                />
              </template>
              <template v-else>
                <FacetMenu
                  v-for="param in mCols.varying"
                  :key="param"
                  :label="param"
                  :values="mFacetSource(param)"
                  :chosen="mFilter.facets[param] ?? new Set()"
                  @toggle="(v) => { const s = new Set(mFilter.facets[param] ?? new Set()); s.has(v) ? s.delete(v) : s.add(v); mFilter.facets = { ...mFilter.facets, [param]: s } }"
                  @clear="() => { const next = { ...mFilter.facets }; delete next[param]; mFilter.facets = next }"
                />
                <label
                  v-if="mCols.varying.length >= 2"
                  class="cmv-groupby"
                >
                  <span class="cmv-groupby-label">Group by</span>
                  <NSelect
                    :value="groupParam"
                    :options="[{ label: 'None', value: '' }, ...mCols.varying.map((p) => ({ label: p, value: p }))]"
                    size="small"
                    style="width: 140px"
                    data-testid="cmp-groupby"
                    @update:value="(v: string) => setGroup(v ?? '')"
                  />
                </label>
              </template>
            </div>
          </template>
        </div>
      </div>
    </div>

    <!-- the shell: the resizable split, the rail and the pair, the
         page's flex child under the head (its body fills the rest) -->
    <CompareShell
      :mode="mode"
      :view-mode="viewMode"
      :rail-label="mode === 'history' ? 'Test attempts' : mode === 'matrix' ? 'Parameter variants' : 'Defect occurrences'"
      :split-key="`tor.compare-mode-${mode}-split`"
      @update:view-mode="setViewMode"
      @rail-step="railStep"
      @rail-set-base="railSetBase"
    >
      <!-- the rail: the mode's list -->
      <template #rail>
        <!-- HISTORY: the test's own attempts (M2) -->
        <div
          v-if="mode === 'history'"
          class="cmv-hist"
          data-testid="cmp-rail-history"
        >
          <p
            v-if="historyWaiting"
            class="cmv-note"
            aria-busy="true"
          >
            Loading the test's attempts…
          </p>
          <TorErrorState
            v-else-if="historyFailure"
            :message="historyFailure"
            @retry="retryHistory"
          />
          <template v-else>
            <ul class="cmv-hist-list">
              <li
                v-for="h in historyRows.filter(hFilterPasses)"
                :key="h.id"
                class="cmv-hist-row tor-ring-inset"
                :class="{ base: h.id === baseRid, target: h.id === targetRid }"
                :data-testid="`crv-hist-${h.id}`"
                :data-rid="h.id"
                tabindex="0"
                @click="h.id !== baseRid && selectTarget(h.id)"
                @keydown.enter.prevent="h.id !== baseRid && selectTarget(h.id)"
              >
                <span class="cmv-hist-lead">
                  <span
                    v-if="h.id === baseRid"
                    class="cmv-basemark"
                    title="Comparison base: the attempt you came from"
                  ><span
                    class="cmv-basemark-dot"
                    aria-hidden="true"
                  />base</span>
                  <button
                    v-else
                    type="button"
                    class="cmv-setbase"
                    title="Set this attempt as the base"
                    :data-testid="`cmp-setbase-${h.id}`"
                    @click.stop="setBase(h.id)"
                  >Set as base</button>
                </span>
                <span
                  class="cmv-hist-status"
                  :title="h.status"
                >
                  <PreactIsland
                    :comp="TreeItemIcon"
                    :island-props="{ status: h.status }"
                  />
                </span>
                <span class="cmv-hist-main">
                  <router-link
                    class="cmv-hist-run tor-mono tor-hit"
                    :to="{ path: reportRoutePath(project, h.testrun?.id ?? runParam, projectParams(project).spaceId), hash: '#' + encodeURIComponent(h.id), query: {} }"
                    :title="`Open this exact test in ${h.testrun?.title || h.testrun?.id}`"
                    @click.stop
                  ><span class="cmv-hist-run-name">{{ h.testrun?.title || h.testrun?.externalRef || shortId('run', h.testrun?.id) }}</span></router-link>
                  <span
                    v-if="h.id === resultParam"
                    class="cmv-hist-current"
                    title="The attempt you came from"
                  >this attempt</span>
                </span>
                <span class="cmv-hist-meta tor-nums">
                  <span>{{ humanDuration(h.duration) }}</span>
                  <span
                    class="cmv-hist-date"
                    :title="relTime(h.createdAt)"
                  >{{ absTime(h.createdAt) }}</span>
                </span>
                <span
                  v-if="historyDims(h).length"
                  class="cmv-hist-dims"
                >
                  <span
                    v-for="d in historyDims(h)"
                    :key="`${d.lane}:${d.key}=${d.value}`"
                    class="cmv-dimchip"
                    :class="d.lane"
                    :title="d.lane === 'label' ? `label ${d.key}` : `run property ${d.key}`"
                  >{{ d.key }}={{ d.value }}</span>
                </span>
              </li>
            </ul>
            <p
              v-if="!historyRows.filter(hFilterPasses).length"
              class="cmv-note"
            >
              No attempts match the current filter.
            </p>
            <p
              v-if="!historyRows.length"
              class="cmv-note"
            >
              No other attempt for this test yet.
            </p>
          </template>
        </div>

        <!-- MATRIX: the parameter table (M3+S2) -->
        <div
          v-else-if="mode === 'matrix'"
          class="cmv-matrix"
          data-testid="cmp-rail-matrix"
        >
          <p
            v-if="matrixWaiting"
            class="cmv-note"
            aria-busy="true"
          >
            Loading parameter variants…
          </p>
          <TorErrorState
            v-else-if="matrixFailure"
            :message="matrixFailure"
            @retry="retryMatrix"
          />
          <ParamVariantTable
            v-else
            :variants="variants.filter(mFilterPasses)"
            :base-rid="baseRid"
            :target-rid="targetRid"
            :group-by="groupParam && mCols.varying.includes(groupParam) ? groupParam : ''"
            @select="selectTarget"
            @set-base="setBase"
          >
            <template #lead="{ variant, isBase }">
              <CompareButton
                v-if="!isBase"
                :to="{
                  name: 'compare-mode',
                  params: { ...projectParams(project), mode: 'matrix' },
                  query: { run: runParam, result: resultParam, base: variant.rid, ...(groupParam ? { group: groupParam } : {}), ...(route.query.tab ? { tab: String(route.query.tab) } : {}) },
                  hash: `#${encodeURIComponent(targetRid || variant.rid)}`,
                }"
                label="Compare with this variant"
                :data-testid="`cmp-varlink-${variant.rid}`"
              />
            </template>
          </ParamVariantTable>
        </div>

        <!-- DEFECT: the occurrences (M4, CaseRunGroups) -->
        <div
          v-else
          class="cmv-defect"
          data-testid="cmp-rail-defect"
        >
          <div
            v-if="selectedRids.length"
            class="cmv-bulk"
            data-testid="dcv-bulk-bar"
          >
            <span class="cmv-bulk-n tor-nums">{{ selectedRids.length }} selected</span>
            <button
              type="button"
              class="cmv-bulk-btn"
              :disabled="selectedMatchRows.length === 0 || selectedRowsAll.length < 2"
              title="The oldest selected match becomes the base; the newest other selected row, the target"
              data-testid="dcv-bulk-compare"
              @click="compareSelected"
            >
              Compare selected
            </button>
            <button
              type="button"
              class="cmv-bulk-btn"
              :disabled="selectedMatchRows.length === 0"
              title="Pin the selected occurrences for the pattern editor, then open the Signature tab"
              data-testid="dcv-bulk-split"
              @click="splitSelected"
            >
              Split selected off…
            </button>
            <button
              type="button"
              class="cmv-bulk-btn"
              :disabled="selectedCases.length === 0"
              data-testid="dcv-bulk-mute"
              @click="muteOpen = true"
            >
              Mute selected cases…
            </button>
            <button
              type="button"
              class="cmv-bulk-btn"
              :disabled="unlinkedCases.length === 0"
              data-testid="dcv-bulk-link"
              @click="linkSelected"
            >
              Link cases
            </button>
            <button
              type="button"
              class="cmv-bulk-clear"
              data-testid="dcv-bulk-clear"
              @click="selectedRids = []"
            >
              Clear
            </button>
          </div>
          <template v-if="walkLoading && !delta">
            <p
              class="cmv-note"
              aria-busy="true"
              data-testid="dcv-loading"
            >
              Gathering the case runs…
            </p>
            <TorSkeleton shape="rows" />
          </template>
          <TorErrorState
            v-else-if="walkError"
            :message="`The case runs failed to load: ${walkError}`"
            data-testid="dcv-error"
            @retry="loadWalk"
          />
          <CaseRunGroups
            v-else
            v-model:selected-rids="selectedRids"
            class="cmv-crg"
            :view-groups="dgroups"
            :selected-rid="targetRid"
            :base-rid="defectBaseRid"
            :reset-key="`${defectParam}:${defectBaseRid}`"
            :loading-more="loadingMore"
            :has-more="hasMore"
            :more-error="moreError"
            :total="total"
            @select="(row) => selectTarget(row.rid)"
            @more="loadMore"
          />
        </div>
      </template>

      <!-- the right pane: PairHeader + the presentation -->
      <template #pair>
        <template v-if="pair">
          <PairHeader
            :key="`ph:${pair.current?.rid}`"
            :pair="pair"
            :names="new Map()"
            :neighbors="neighbors"
            @step="step"
          >
            <template #pairline>
              <p class="cmv-pairline">
                <span
                  v-for="(c, i) in pairLine"
                  :key="i"
                  class="cmv-pairline-chip"
                  :class="c.kind"
                  :title="c.title"
                >{{ c.text }}</span>
              </p>
            </template>
          </PairHeader>
          <PairDiffPane
            v-if="viewMode === 'diff'"
            :key="pair.current?.rid"
            :pair="pair"
            :base-doc="baseDoc"
            :current-doc="targetDoc"
            :loading="docsLoading"
            :error="docsError"
            :base-run-id="runOf(baseRid)"
            :current-run-id="runOf(targetRid)"
            :sections="mode === 'defect' ? DEFECT_SECTIONS : mode === 'matrix' ? MATRIX_SECTIONS : undefined"
          >
            <template
              v-if="mode === 'matrix'"
              #lead
            >
              <p
                class="cmv-samerun"
                data-testid="cmp-same-run"
              >
                Same run · <span class="tor-mono">{{ shortId('run', runParam) }}</span>
              </p>
              <section
                class="cmv-pdelta"
                aria-label="Parameters"
                data-testid="cmp-param-delta"
              >
                <!-- the licensed eyebrow (add-ui-page-anatomy task 4.D,
                   design 3: L32's one muted-caps form, 12px/500): the
                   box is the card's, the type is the eyebrow's -->
                <h3 class="cmv-pdelta-title tor-eyebrow">
                  Parameters
                </h3>
                <table class="cmv-pdelta-table">
                  <thead>
                    <tr>
                      <th>parameter</th>
                      <th>base</th>
                      <th>target</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="row in matrixDeltaRows"
                      :key="row.name"
                      :class="{ changed: row.changed }"
                      :data-testid="`cmp-pdelta-${row.name}`"
                    >
                      <td class="cmv-pdelta-key tor-mono">
                        {{ row.name }}
                      </td>
                      <td class="tor-mono">
                        {{ row.base || '∅' }}
                      </td>
                      <td class="tor-mono">
                        <span
                          v-if="row.changed"
                          class="cmv-pdelta-mark"
                          aria-hidden="true"
                        >≠</span>{{ row.target || '∅' }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </section>
            </template>
          </PairDiffPane>
          <DualReport
            v-else
            :project="project"
            :base-run-id="runOf(baseRid)"
            :current-run-id="runOf(targetRid)"
            :pair="pair"
            :base-result="dualBase"
            :current-result="dualTarget"
          />
        </template>
        <p
          v-else-if="anchorError && railAnswered"
          class="cmv-note bad"
          role="alert"
        >
          {{ anchorError }}
        </p>
        <p
          v-else-if="railAnswered"
          class="cmv-note"
          data-testid="cmp-selection-empty"
        >
          Pick a target in the rail: its comparison against the base renders here.
        </p>
      </template>
    </CompareShell>

    <!-- the mute dialog (the same T2 the defect detail uses) -->
    <MuteDefectCases
      v-if="muteOpen && defectDetail"
      :project="project"
      :defect-title="defectDetail.defect.title"
      :cases="selectedCases"
      @done="onMuteDone"
      @close="muteOpen = false"
    />
  </div>
</template>

<style scoped>
/* THE PAGE: the uncapped content frame's flex column (the head over
   the shell's split); the canvas behind both */
.cmv-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  min-width: 0;
  background: var(--color-bg-canvas);
}
/* the head's wrapper: the surface's chrome (the raised background and
   the rule under the head) is the host's; the two rows' geometry and
   the title rule are TorPaneHeader's (L27: no hand title here) */
.cmv-head {
  flex: none;
  display: flex;
  flex-direction: column;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
/* INTERIM for the primitive's owner (zone P, ledgered in the lane's
   report): TorPaneHeader's top row and actions cluster do not wrap,
   and this head carries six controls beside the back link and the
   mode's verb. The top row wraps HERE so the cluster drops WHOLE to
   its own line when it does not fit beside the back link (the auto
   margin keeps that line right-aligned, as the cluster is on the wide
   tier); the cluster wraps inside (`.cmv-actions`). The primitive
   should own this: a top row whose actions cluster wraps under the
   back link when it cannot fit */
.cmv-pane-head :deep(.tor-pane-header-top) {
  flex-wrap: wrap;
}
.cmv-pane-head :deep(.tor-pane-header-actions) {
  margin-left: auto;
}
/* the controls' cluster: the primitive's 4px gap along the line, the
   ladder's 8px between two wrapped lines (every switcher reachable at
   390: the compact tier's law since fable Block 0 R6) */
.cmv-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: var(--tor-space-1) var(--tor-space-2);
  min-width: 0;
}
/* the filter row's own inset: the title row's 8px below it is the gap;
   the head's gutter is the wrapper's (16 / 12 / 8 by tier) */
.cmv-row2 {
  min-width: 0;
  padding: 0 var(--tor-space-4) var(--tor-space-2);
}
.cmv-zen {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.cmv-zen:hover,
.cmv-zen.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.cmv-swap {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.cmv-swap:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cmv-swap:disabled {
  opacity: 0.4;
  cursor: default;
}
/* the island is display: contents (TorIcon): the orientation applies
 * to the glyph itself */
.cmv-swap-icon :deep(svg) {
  transform: rotate(90deg);
  display: inline-flex;
}
/* the presentation switch: segmented, quiet (the cv-mode anatomy) */
.cmv-viewmode {
  flex: none;
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-control-bg);
}
.cmv-viewmode-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 10px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
  white-space: nowrap;
}
.cmv-viewmode-btn + .cmv-viewmode-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.cmv-viewmode-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cmv-viewmode-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
/* FROM 1024 UP the cluster is one line inside the pane (openspec
 * fix-touch-rest, R8): it may shrink, against the primitive's full width,
 * and the base trigger is the one part that does (its date, BaseTrigger) */
@media (min-width: 1024px) {
  .cmv-pane-head.tor-pane-header :deep(.tor-pane-header-actions) {
    flex: 0 1 auto;
  }
  .cmv-actions {
    flex-wrap: nowrap;
  }
  .cmv-actions > :not(.bt) {
    flex: none;
  }
}
@media (max-width: 1023px) {
  .cmv-row2 {
    padding: 0 var(--tor-space-3) var(--tor-space-2);
  }
}
@media (max-width: 640px) {
  .cmv-row2 {
    padding: 0 var(--tor-space-2) var(--tor-space-2);
  }
}
/* the whole-runs verb wears the primitive's verb rule (the nav slot:
   the host adds the class and nothing of its own) */
.cmv-defmenu {
  position: absolute;
  z-index: 50;
  top: calc(100% + 4px);
  left: 0;
  min-width: 300px;
  max-width: 420px;
  display: flex;
  flex-direction: column;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.cmv-defopt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding: 5px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.cmv-defopt:hover {
  background: var(--color-control-bg-hover);
}
.cmv-defopt-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cmv-defopt-meta {
  flex: none;
  color: var(--color-text-muted);
}
/* the base menu's entries */
.cmv-basemenu {
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.cmv-baseopt {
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
.cmv-baseopt:hover {
  background: var(--color-control-bg-hover);
}
.cmv-baseopt.on {
  background: var(--color-accent-bg-subtle);
}
.cmv-baseopt-main {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cmv-baseopt-meta {
  flex: none;
  display: inline-flex;
  gap: 6px;
  color: var(--color-text-muted);
}
/* fix-l21-muted-words-on-class-fills: the base menu's chosen row reads its
 * meta (the quiet words) in the SECONDARY text tier, at rest and on hover:
 * the muted-on-fill law (L21) applied at a site its landed scanner cannot see
 * (the row's fill arrives through a :class binding). The history rows' meta
 * is a TorMetaLine host: this selector reaches the host's root at a higher
 * specificity than the view's plain rule AND the primitive's own secondary
 * one. On the accent fill over the panel's overlay the muted tier reads
 * 5.07:1 in the dark theme and 5.22:1 in the light; the secondary tier reads
 * 6.29:1 dark and 7.02:1 light. On the hovered row's fill over the overlay
 * the muted tier reads 3.67:1 dark and 4.74:1 light, the secondary 4.56:1
 * dark and 6.37:1 light (the contrast gate's measures). The higher
 * specificity wins whatever the order */
.cmv-baseopt:hover .cmv-baseopt-meta,
.cmv-baseopt.on .cmv-baseopt-meta {
  color: var(--color-text-secondary);
}
.cmv-baseopt-table {
  max-height: 360px;
  overflow-y: auto;
}
/* the filter row */
.cmv-filters {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}
.cmv-facets {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.cmv-groupby {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.cmv-groupby-select {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 6px;
  cursor: pointer;
}
/* notes */
.cmv-note {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.cmv-note.bad {
  color: var(--color-intent-danger-text);
}
/* the history rail */
.cmv-hist {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}
.cmv-hist-list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.cmv-hist-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px var(--tor-space-3) 4px var(--tor-space-2);
  min-height: 34px;
  cursor: pointer;
  border-bottom: 1px solid var(--color-border-subtle);
}
/* fix-compare-shell-contrast (item 2): align the history row's hover wash
 * with the house row-hover token (ParamVariantTable's .pvt-row:hover in the
 * same CompareShell .csh-rail, ChangeList.vue, TorListRow.vue), declared
 * before .cmv-hist-row.target so hovered target rows keep the accent fill.
 * On --color-bg-raised, --color-row-bg-hover composites to #eef3f5 light /
 * #242f32 dark: plain .cmv-setbase keeps muted at 5.48 / 6.08 live (5.49 /
 * 6.07 gate), .cmv-hist-run moves to 5.53 / 6.47 (5.54 / 6.46 gate), and
 * .cmv-setbase:hover moves to 11.77 / 6.80 (11.79 / 6.79 gate). */
.cmv-hist-row:hover {
  background: var(--color-row-bg-hover);
}
.cmv-hist-row.base {
  cursor: default;
}
.cmv-hist-row.target {
  background: var(--color-accent-bg-subtle);
}
.cmv-hist-lead {
  flex: none;
  width: 78px;
  display: inline-flex;
  justify-content: flex-start;
}
.cmv-basemark {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.cmv-basemark-dot {
  width: 7px;
  height: 7px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-text-secondary);
}
.cmv-setbase {
  border: 0;
  padding: 1px 6px;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  cursor: pointer;
  visibility: hidden;
}
.cmv-hist-row:hover .cmv-setbase,
.cmv-hist-row:focus-within .cmv-setbase {
  visibility: visible;
}
.cmv-setbase:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* fix-compare-shell-contrast (item 1; L21): .cmv-setbase is a muted word
 * under the target row's at-rest accent fill over CompareShell's .csh-rail
 * (--color-bg-raised), hidden from the landed scanner only by its own
 * `background: none`. Two rules after .cmv-setbase:hover, matching sibling
 * ParamVariantTable.vue's .pvt-setbase: the target row steps to secondary
 * (6.98:1 light / 6.96:1 dark on #e3efef / #1c3830, up from 5.20 / 5.60
 * muted), then the hover twin keeps primary on the verb's own hover wash
 * (11.17:1 light / 6.36:1 dark on #cad6d6 / #425a53; alone, the first rule
 * outranks .cmv-setbase:hover and drops the box to 5.51 / 4.10 dark). */
.cmv-hist-row.target .cmv-setbase {
  color: var(--color-text-secondary);
}
.cmv-hist-row.target .cmv-setbase:hover {
  color: var(--color-text-primary);
}
.cmv-hist-status {
  flex: none;
  display: inline-flex;
}
.cmv-hist-main {
  min-width: 0;
  overflow: hidden;
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
  flex: 1;
}
/* the link does not clip: its hit band hangs out of it, and the name's
 * own box draws the ellipsis */
.cmv-hist-run {
  min-width: 0;
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-xs);
}
.cmv-hist-run-name {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cmv-hist-run:hover {
  text-decoration: underline;
}
.cmv-hist-current {
  flex: none;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  font-style: italic;
}
.cmv-hist-meta {
  flex: none;
  display: inline-flex;
  gap: 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.cmv-hist-date {
  color: var(--color-text-secondary);
}
.cmv-hist-dims {
  flex: none;
  display: inline-flex;
  gap: 4px;
}
.cmv-dimchip {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 5px;
  line-height: 16px;
  white-space: nowrap;
}
.cmv-dimchip.label {
  color: var(--color-text-secondary);
}
/* fix-l21-muted-words-on-class-fills: the history rail's target row reads
 * its four quiet words (the base mark, the "this attempt" mark, the meta
 * line's duration and the run-property chips) in the SECONDARY text tier, at
 * rest and on hover: the muted-on-fill law (L21) applied at a site its landed
 * scanner cannot see (the row's fill arrives through a :class binding). ONE
 * rule, each selector on its own line. The base mark never renders on a
 * target row (the target is never the base), so its at-rest part moves no
 * pixel: it is the scanner's shape; its hover part steps the base row's mark
 * where the pointer rests (the hover parts are ruled in with the at-rest
 * ones). On the accent fill over the rail's raised surface
 * the muted tier reads 5.60:1 in the dark theme and 5.20:1 in the light; the
 * secondary tier reads 6.96:1 dark and 6.98:1 light. On the hovered row's
 * fill (--color-row-bg-hover, fix-compare-shell-contrast) over the rail the
 * muted tier reads 6.08:1 dark and 5.48:1 light live (6.07 / 5.49 gate), the
 * secondary 7.55:1 dark and 7.37:1 light live (7.54 / 7.38 gate). The
 * higher specificity wins whatever the order */
.cmv-hist-row:hover .cmv-basemark,
.cmv-hist-row:hover .cmv-hist-current,
.cmv-hist-row:hover .cmv-hist-meta,
.cmv-hist-row:hover .cmv-dimchip,
.cmv-hist-row.target .cmv-basemark,
.cmv-hist-row.target .cmv-hist-current,
.cmv-hist-row.target .cmv-hist-meta,
.cmv-hist-row.target .cmv-dimchip {
  color: var(--color-text-secondary);
}
/* the defect rail */
.cmv-defect {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.cmv-crg {
  flex: 1;
  min-height: 0;
}
.cmv-bulk {
  flex: none;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.cmv-bulk-n {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  margin-right: 2px;
}
.cmv-bulk-btn {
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
.cmv-bulk-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cmv-bulk-btn:disabled {
  opacity: 0.45;
  cursor: default;
}
.cmv-bulk-clear {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 1px 4px;
}
.cmv-bulk-clear:hover {
  color: var(--color-text-primary);
}
/* the matrix rail */
.cmv-matrix {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}
/* M4: the pair line */
.cmv-pairline {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  min-width: 0;
}
.cmv-pairline-chip {
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  white-space: nowrap;
}
.cmv-pairline-chip.muted {
  color: var(--color-text-muted);
}
.cmv-pairline-chip.diff {
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 0 6px;
  line-height: 18px;
}
/* the matrix lead */
.cmv-samerun {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.cmv-pdelta {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
.cmv-pdelta-title {
  margin: 0;
  padding: 6px var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
.cmv-pdelta-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
.cmv-pdelta-table th {
  text-align: left;
  padding: 4px var(--tor-space-3);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  color: var(--color-text-muted);
  border-bottom: 1px solid var(--color-border-subtle);
}
.cmv-pdelta-table td {
  padding: 4px var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
.cmv-pdelta-table tr.changed td {
  color: var(--tor-diff-text);
}
.cmv-pdelta-table tr.changed td:nth-child(2),
.cmv-pdelta-table tr.changed td:nth-child(3) {
  background: var(--tor-diff-bg-subtle);
}
.cmv-pdelta-key {
  color: var(--color-text-secondary);
}
.cmv-pdelta-mark {
  margin-right: 5px;
}
@media (max-width: 640px) {
  .cmv-hist-row {
    flex-wrap: wrap;
    row-gap: 2px;
  }
  .cmv-hist-main {
    flex: 1 1 0;
    min-width: 0;
  }
  .cmv-hist-meta,
  .cmv-hist-dims {
    flex-basis: 100%;
    padding-left: calc(78px + 16px + 24px);
  }
  .cmv-hist-dims {
    flex-wrap: wrap;
  }
}
/* ── fix-touch-floors, lot 2: the head's and the rail's room ───────
 * The controls wear `.tor-hit`. The head's lines part until no band
 * takes a neighbour's tap (R3); the history rows and the base picker's
 * options are controls and stand 44 tall (R10, X). */
@media (pointer: coarse) {
  .cmv-zen,
  .cmv-swap {
    min-width: 44px;
  }
  .cmv-pane-head.tor-pane-header :deep(.tor-pane-header-top) {
    row-gap: var(--tor-space-4);
  }
  .cmv-actions {
    row-gap: var(--tor-space-5);
  }
  .cmv-row2 {
    padding-top: var(--tor-space-2);
  }
  .cmv-filters {
    gap: var(--tor-space-5);
  }
  .cmv-hist-row,
  .cmv-baseopt {
    min-height: 44px;
  }
  /* the run link's line: the cell clips it, so the clip box takes the
   * band in as padding and gives it back as margin */
  .cmv-hist-main {
    padding-block: var(--tor-space-3);
    margin-block: calc(-1 * var(--tor-space-3));
  }
  /* the segmented switch: its clip box cut the bands, so it lets them
   * through and the end segments carry the corners it rounded */
  .cmv-viewmode {
    overflow: visible;
  }
  .cmv-viewmode-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .cmv-viewmode-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}
/* the first row's band reaches above it, into the rail's clip */
@media (pointer: coarse) and (max-width: 640px) {
  .cmv-hist-row:first-child {
    padding-top: var(--tor-space-3);
  }
}
@media (pointer: coarse) and (min-width: 641px) and (max-width: 1023px) {
  .cmv-head > .cmv-pane-head.tor-pane-header:not(.tor-pane-header-l2) {
    padding-top: var(--tor-space-3);
  }
}
/* from 1024 up the first line is the back link's and the verb's, and the top
 * bar cuts their band by 4 px: 8 px above it (openspec fix-touch-rest, R13) */
@media (pointer: coarse) and (min-width: 1024px) {
  .cmv-pane-head.tor-pane-header :deep(.tor-pane-header-top) {
    padding-top: var(--tor-space-2);
  }
}
</style>
