<script setup lang="ts">
/**
 * TestRunCompareView (openspec add-report-v3, C4): the compare PAGE —
 * /projects/:project/testruns/:testrunId/compare?base=&mode=#:caseId
 *
 * One page, the two-side composition over C3's pairing API:
 *
 *   head    TorPaneHeader level 1 (add-ui-page-anatomy task 4.D;
 *           design 2's two rows): the TOP row carries zen, both run
 *           selectors (the item-6 RunSwitcher: role=base with the C3
 *           hint, the default-resolved base wearing the compare-base
 *           mark; role=current), the swap button and the Diff | Side
 *           by side switch; the TITLE row holds the page's one h1,
 *           "Compare". Then THE filter row — the delta strip (S1:
 *           Changed = the four transitions' union, pressed by
 *           default; each class; All the reset — the old list tabs
 *           merged in here).
 *   body    ONE layout, both modes (add-compare-refinements S3): the
 *           resizable split — left the change list (the ONE list:
 *           tabs + the grouping law + two-status rows, mounted in
 *           BOTH modes), right the shared compact PairHeader over
 *           the mode's presentation: Diff (the default) is the
 *           selected pair's content diff (CompareSection bodies +
 *           C1's attachment compare, collapsed by default);
 *           ?mode=dual is the two DETAIL columns (the side-by-side
 *           presentation — no embedded lists, the page's list is
 *           the one list).
 *
 * URL law: ?base= explicit (absent = the default resolution, pinned
 * into links.next by C3); #caseId is the selection semantic
 * (replaceState, never history spam — the report view's law); the
 * cursor walk follows links.next so a run landing mid-walk cannot
 * drift the pairing.
 *
 * NAMES (the wire gap): C3's ComparePair carries caseId/stableKey but
 * no display name — the page joins names opportunistically from each
 * side's latest-attempts list (one fetch per run); rows past the list
 * page fall back to the stable key. The durable fix is the field on
 * the pairing wire (reported to the C3 owner).
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useZen } from '@/composables/useZen'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope, ResultDetail, ResultItem, TestRunDetail } from '@/api/types'
import { fetchResultDoc } from '@/components/report/resultDoc'
import { useSpaceNav } from '@/lib/spaceNav'

import RunSwitcher from '@/components/report/RunSwitcher.vue'
import type { BaseHint, SwitchRun } from '@/components/report/runSwitcher.types'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import ChangeList from '@/components/report/compare/ChangeList.vue'
import DualReport from '@/components/report/compare/DualReport.vue'
import PairDiffPane from '@/components/report/compare/PairDiffPane.vue'
import PairHeader from '@/components/report/compare/PairHeader.vue'
import CompareFilterBar from '@/components/defects/compare/CompareFilterBar.vue'
import type { FilterChip } from '@/components/defects/compare/compareFilterBar.types'
import {
  CHANGED_CLASSES,
  TRANSITIONS,
  TRANSITION_ORDER,
  buildNameIndex,
  filterClasses,
  filterCount,
  pairKey,
  pairName,
  pairSubtitle,
  type CompareEnvelope,
  type CompareFilter,
  type ComparePairW,
  type TransitionClass,
} from '@/components/report/compare/comparePage'
import { reapplyTheme } from '@/composables/useTheme'
import { useViewport } from '@/lib/viewport'
import TorResourceState from '@/components/ui/TorResourceState.vue'
import { useRunContextStore } from '@/stores/runContext'

reapplyTheme()

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const runContext = useRunContextStore()

// --- route state -------------------------------------------------------------------

const project = computed(() => String(route.params.project ?? ''))
const testrunId = computed(() => String(route.params.testrunId ?? ''))
function queryStr(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v)?.toString() ?? ''
}
const baseParam = computed(() => queryStr('base'))
const showHidden = computed(() => queryStr('show') === 'hidden')
/** ?mode=diff|dual: Diff (default) is the pair's content diff; dual
 * (S3) is the two detail columns. The mode rides the URL (shareable,
 * reload-stable); the hash selection is shared by both modes —
 * switching never loses the pair. */
const mode = computed(() => (queryStr('mode') === 'dual' ? 'dual' : 'diff'))

function setMode(m: 'diff' | 'dual') {
  if (mode.value === m) return
  const q = { ...route.query }
  if (m === 'dual') q.mode = 'dual'
  else delete q.mode
  void router.replace({ query: q, hash: route.hash })
}

// --- the pairing envelope ----------------------------------------------------------

const PAGE_LIMIT = 200
/** bound on automatic page walks (tab completion + hash resolution);
 * beyond it the honest load-more row keeps the walk manual */
const MAX_AUTO_WALKS = 12

const loading = ref(false)
/** C2 (fix-one-shell): the error OBJECT is captured (not just its
 * message) so the shared TorResourceState can derive its mode from the
 * status — a bogus run renders "Test run not found" + the way back,
 * never a bare one-line error; other failures keep Retry. */
const loadError = ref<unknown>(null)
const loadGuidance = ref('')
const rows = ref<ComparePairW[]>([])
const delta = ref<CompareEnvelope['delta'] | null>(null)
const total = ref(0)
const baseId = ref('')
const baseResolved = ref('')
const basePolicy = ref('')
/** the cursor walk's state is REACTIVE: hasMore/deepLinkPartial are
 * computeds over it — plain lets would cache their first value forever
 * (the load-more row never settled; the review round's rail caught it) */
const nextCursor = ref('')
const pinnedBase = ref('')
/** THREE ownership tokens (the review's fix 1): the initial page, the
 *  cursor walk, and the context loads run CONCURRENTLY after page 1
 *  (the tab walk and loadContext fire in one flush) — one shared seq
 *  made the loser silently drop (names/run details vanished) and a
 *  loadCompare over an in-flight loadMore left loadingMore stuck. */
let pairSeq = 0
let moreSeq = 0
let ctxSeq = 0
let autoWalks = 0
let hashWalks = 0

function resetPairing() {
  moreSeq++ // a page still out is the former pairing's
  rows.value = []
  delta.value = null
  total.value = 0
  baseId.value = ''
  baseResolved.value = ''
  basePolicy.value = ''
  nextCursor.value = ''
  pinnedBase.value = ''
  autoWalks = 0
  hashWalks = 0
  loadingMore.value = false
  moreError.value = ''
}

/** one compare page; links.next's cursor (and its PINNED base, when the
 *  first request used the default resolution) drive the walk */
async function fetchComparePage(cursor = ''): Promise<CompareEnvelope> {
  const params: Record<string, string | number> = { limit: PAGE_LIMIT }
  const base = cursor && pinnedBase.value ? pinnedBase.value : baseParam.value
  if (base) params.base = base
  if (cursor) params.cursor = cursor
  if (showHidden.value) params.show = 'hidden'
  return api<CompareEnvelope>(
    `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/compare`,
    { params },
  )
}

async function loadCompare() {
  const my = ++pairSeq
  loading.value = true
  loadError.value = null
  loadGuidance.value = ''
  resetPairing()
  clearSelection()
  try {
    const env = await fetchComparePage()
    if (my !== pairSeq) return
    landPage(env, false)
  } catch (err) {
    if (my !== pairSeq) return
    const e = err as { status?: number; code?: string; message?: string; guidance?: string }
    if (e.code === 'no-eligible-base') {
      // openspec improve-run-view: the run's menu leads here, so the
      // reader gets plain words, never the API's setting keys and query
      // parameters. The CODE decides the sentence, never its text
      loadGuidance.value = 'No earlier finished run on this branch to compare with. Pick a base run.'
    } else if (e.code === 'base-equals-current') {
      loadGuidance.value = e.guidance || e.message || 'Pick a base run explicitly.'
    } else {
      loadError.value = err
    }
  } finally {
    if (my === pairSeq) loading.value = false
  }
}

function landPage(env: CompareEnvelope, append: boolean) {
  rows.value = append ? rows.value.concat(env.data ?? []) : (env.data ?? [])
  delta.value = env.delta
  total.value = env.page?.total ?? rows.value.length
  baseId.value = env.base?.id ?? ''
  if (!append) settleDefault(env)
  baseResolved.value = env.base?.resolved ?? ''
  basePolicy.value = env.base?.policy ?? ''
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

const loadingMore = ref(false)
/** a failed cursor walk surfaces INLINE (next to the load-more row) —
 *  it must never replace the loaded rows with a full-page Retry (the
 *  review's fix 7: a tampered cursor is a page-level nobody) */
const moreError = ref('')
const hasMore = computed(() => !!nextCursor.value)

async function loadMore() {
  if (!nextCursor.value || loadingMore.value) return
  const my = ++moreSeq
  loadingMore.value = true
  moreError.value = ''
  try {
    const env = await fetchComparePage(nextCursor.value)
    if (my !== moreSeq) return
    landPage(env, true)
  } catch (err) {
    if (my !== moreSeq) return
    moreError.value = (err as Error).message || 'the next page could not be loaded'
  } finally {
    if (my === moreSeq) loadingMore.value = false
  }
}

// --- the single filter row (S1: the strip absorbed the tabs; B1/D4:
//     the SHARED CompareFilterBar — the filter field + the chips) ------

/** the delta strip IS the filter: "Changed" (the four transitions'
 *  union), one class chip each, "All" the reset — one control over the
 *  change list, never two that have to be kept from fighting (the old
 *  strip + tab pair).
 *
 *  THE DEFAULT IS WHAT THERE IS (openspec fix-false-facts R6): "Changed"
 *  when it counts a pair, else "All"; set once per pairing, when its
 *  first answer lands, and never moved by a later read of the same
 *  pairing. A press (the reader's, or a #caseId landing) stands over it
 *  and survives a change of base. */
const settled = ref<{ pairing: string; filter: CompareFilter } | null>(null)
const chosen = ref<CompareFilter | ''>('')
const filter = computed<CompareFilter>(() => chosen.value || settled.value?.filter || 'changed')

function settleDefault(env: CompareEnvelope) {
  const pairing = `${testrunId.value}/${env.base?.id ?? ''}`
  if (settled.value?.pairing === pairing) return
  const changed = filterCount('changed', env.delta, total.value)
  settled.value = { pairing, filter: changed > 0 ? 'changed' : 'all' }
}

/** the header's text filter (B1): case name, full id or stable key —
 *  narrows the list before the strip classes apply; the two controls
 *  compose with AND, never fight */
const listFilter = ref('')

function pairTextHits(p: ComparePairW): boolean {
  const needle = listFilter.value.trim().toLowerCase()
  if (!needle) return true
  const name = pairName(p, names.value).toLowerCase()
  const sub = pairSubtitle(p, names.value).toLowerCase()
  return (
    name.includes(needle) ||
    sub.includes(needle) ||
    p.stableKey.toLowerCase().includes(needle) ||
    p.caseId.toLowerCase().includes(needle)
  )
}

const filteredRows = computed(() =>
  listFilter.value.trim() ? rows.value.filter(pairTextHits) : rows.value,
)

function setStripFilter(f: CompareFilter) {
  // a class chip pressed again returns to the pairing's default; the
  // Changed and All chips are direct selections
  chosen.value = filter.value === f && f !== 'changed' && f !== 'all' ? '' : f
}

/** rows the current filter shows (the ChangeList groups these; the
 *  pager walks them — one filtering truth for both) */
const viewPairs = computed(() => {
  const classes = filterClasses(filter.value)
  return filteredRows.value.filter((p) => classes.includes(p.transition))
})

/** walk pages until the ACTIVE FILTER's classes are complete (the
 *  delta is the whole pairing's truth) — the Changed view never sits
 *  half-loaded behind a wall of unchanged rows. Bounded; the manual
 * load-more row continues past the bound. */
watch(
  [() => rows.value.length, () => loading.value, filter],
  () => {
    if (loading.value || !delta.value || !nextCursor.value || loadingMore.value) return
    if (autoWalks >= MAX_AUTO_WALKS) return
    const classes = filterClasses(filter.value)
    const loadedByClass = new Map<TransitionClass, number>()
    for (const p of rows.value) loadedByClass.set(p.transition, (loadedByClass.get(p.transition) ?? 0) + 1)
    const incomplete = classes.some((c) => (loadedByClass.get(c) ?? 0) < (delta.value![TRANSITIONS[c].deltaKey] ?? 0))
    if (incomplete) {
      autoWalks++
      void loadMore()
    }
  },
)

// --- the name join + the run details -------------------------------------------------

const names = ref(new Map<string, ResultItem>())
/** the two sides' own indexes (the dual panes select their side's final
 * attempt; the merged `names` above keeps the list/diff surfaces' law:
 * the CURRENT side's row wins on a shared caseId) */
const baseNames = ref(new Map<string, ResultItem>())
const currentNames = ref(new Map<string, ResultItem>())
const currentDetail = ref<TestRunDetail | null>(null)
const baseDetail = ref<TestRunDetail | null>(null)

async function loadContext() {
  const my = ++ctxSeq
  currentDetail.value = null
  baseDetail.value = null
  names.value = new Map()
  baseNames.value = new Map()
  currentNames.value = new Map()
  const base = baseId.value
  try {
    const [cur, b, curRes, baseRes] = await Promise.all([
      api<{ data: TestRunDetail }>(`/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}`),
      base
        ? api<{ data: TestRunDetail }>(`/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(base)}`)
        : Promise.resolve(null),
      api<ListEnvelope<ResultItem>>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results`,
        { params: { filter: 'latest==true', limit: 500 } },
      ),
      base
        ? api<ListEnvelope<ResultItem>>(
            `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(base)}/results`,
            { params: { filter: 'latest==true', limit: 500 } },
          )
        : Promise.resolve(null),
    ])
    if (my !== ctxSeq) return
    currentDetail.value = cur?.data ?? null
    baseDetail.value = b?.data ?? null
    // the shell's compare trail names this run (fix-one-shell M4):
    // id-keyed runContext, the same seam the report writes to
    if (cur?.data) runContext.setRun(cur.data)
    baseNames.value = buildNameIndex(baseRes?.data ?? [])
    currentNames.value = buildNameIndex(curRes?.data ?? [])
    // base names first, the CURRENT side's win (the run being viewed)
    names.value = new Map([...baseNames.value, ...currentNames.value])
  } catch {
    // context is decoration: the page works without names/details
  }
}

// --- the two run selectors + swap ----------------------------------------------------

const baseHint = computed<BaseHint | null>(() =>
  baseId.value ? { id: baseId.value, resolved: baseResolved.value, policy: basePolicy.value } : null,
)

function selectBaseRun(r: SwitchRun) {
  void router.push({
    query: { ...route.query, base: r.id },
    hash: '',
  })
}

function selectCurrentRun(r: SwitchRun) {
  const q = { ...route.query }
  if (q.base === r.id) delete q.base // base==current refuses server-side
  void router.push({
    params: { ...route.params, testrunId: r.id },
    query: q,
    hash: '',
  })
}

function swapSides() {
  if (!baseId.value || baseId.value === testrunId.value) return
  void router.push({
    params: { ...route.params, testrunId: baseId.value },
    query: { ...route.query, base: testrunId.value },
    hash: '',
  })
}

// --- selection + the hash channel ----------------------------------------------------

const selectedKey = ref('')
const selectedPair = computed(() => rows.value.find((p) => pairKey(p) === selectedKey.value) ?? null)

const neighbors = computed(() => {
  const list = viewPairs.value
  const idx = list.findIndex((p) => pairKey(p) === selectedKey.value)
  if (idx < 0) return undefined
  return {
    prev: idx > 0 ? list[idx - 1] : undefined,
    next: idx < list.length - 1 ? list[idx + 1] : undefined,
    index: idx + 1,
    total: list.length,
  }
})

function step(dir: -1 | 1) {
  const n = neighbors.value
  if (!n) return
  const to = dir < 0 ? n.prev : n.next
  if (to) select(to)
}

function select(p: ComparePairW) {
  const key = pairKey(p)
  if (key === selectedKey.value) return
  selectedKey.value = key
  // the hash rides vue-router's own history entry (the report view's
  // precedent): a RAW history.replaceState would wipe the router's
  // state object and break back/forward. router.replace({hash}) keeps
  // path and writes the URL through the router's channel; the
  // route.hash watcher below is idempotent on our own writes.
  // QUERY IS EXPLICIT (the C2 lane's flag): passing hash alone drops
  // ?base/?mode/?show from the URL — the pinned base would silently
  // unpin on the first selection and the reload would lose it.
  void router.replace({ query: route.query, hash: `#${encodeURIComponent(key)}` })
}

/** friction 1 (the Opus review): never land on an empty pane — with
 *  no hash, the active view's first pair auto-selects (the whole
 *  pairing's first pair when the view is empty) and pins the hash
 *  through the same replace channel a click uses */
function autoSelectFirst() {
  if (selectedKey.value || hashKey()) return
  const first = viewPairs.value[0] ?? rows.value[0]
  if (first) select(first)
}

/** the stale-link miss's way back (Opus friction 5): switch the strip
 *  to All and land on the whole pairing's first pair — the miss keeps
 *  its message, the page never dead-ends */
function showAllPairs() {
  chosen.value = 'all'
  selectedKey.value = ''
  const first = rows.value[0]
  if (first) select(first)
  else void router.replace({ query: route.query, hash: '' })
}

function clearSelection() {
  selectedKey.value = ''
}

function hashKey(): string {
  const h = route.hash || ''
  return h.startsWith('#') ? decodeURIComponent(h.slice(1)).trim() : ''
}

/** the hash channel's ONE listener: the ROUTE's hash (never a raw
 * window hashchange — vue-router owns popstate and its history state;
 * memory-history tests ride the same path). Our own router.replace
 * writes arrive with selectedKey already set and no-op. */
watch(
  hashKey,
  (k) => {
    if (!k) {
      clearSelection()
      return
    }
    if (k === selectedKey.value) return
    void resolveKey(k)
  },
)

/** land a resolved #caseId (or its #stableKey alias) INTO the visible
 *  list: a deep link may sit outside the active filter (an unchanged
 *  pair under Changed) — rows outside the Changed union switch the
 *  strip to All (the S1 landing law), rows inside it fall back to
 *  Changed; the ChangeList's own selectedKey watch expands the pair's
 *  group. Without this the selection is invisible: no highlight, the
 *  pager undefined. */
function landDeepLink(k: string) {
  const p = findByKey(k)
  if (!p) return
  if (!filterClasses(filter.value).includes(p.transition)) {
    chosen.value = CHANGED_CLASSES.includes(p.transition) ? 'changed' : 'all'
  }
  selectedKey.value = pairKey(p)
  // an alias landing (#stableKey) heals the URL to the canonical key
  // through the router's own channel (the hash watcher no-ops on it —
  // selectedKey already holds the canonical key)
  if (k !== selectedKey.value) {
    void router.replace({ query: route.query, hash: `#${encodeURIComponent(selectedKey.value)}` })
  }
}

/** the #hash resolution law: the canonical pairKey (caseId, stableKey
 *  fallback) is what selection and the URL write — but a hand-written
 *  or copied link may carry the case's STABLE KEY instead (the demo's
 *  copyable ids are stable keys); the alias resolves, and landing
 *  NORMALIZES the hash to the canonical key so the URL heals itself. */
function findByKey(k: string): ComparePairW | undefined {
  const byKey = rows.value.find((x) => pairKey(x) === k)
  if (byKey) return byKey
  return rows.value.find((x) => x.stableKey !== '' && x.stableKey === k)
}

/** resolve a #caseId against the loaded rows (the stableKey alias
 * rides findByKey); a deep link past the loaded pages walks forward
 * under its OWN budget (the filter walk's counter never starves it —
 * the review's fix 5), awaiting any in-flight page load instead of
 * burning budget on early returns. At the cap the state stays honest:
 * hasMore means "not in the LOADED pages", never "absent". */
async function resolveKey(k: string) {
  const found = () => !!findByKey(k)
  if (found()) {
    landDeepLink(k)
    return
  }
  while (nextCursor.value && !found() && hashWalks < MAX_AUTO_WALKS) {
    hashWalks++
    // let an in-flight loadMore (the filter walk) finish first — loadMore
    // early-returns while busy; the budget must not pay for a no-op
    while (loadingMore.value) await new Promise((r) => setTimeout(r, 0))
    if (!nextCursor.value || found()) break
    await loadMore()
  }
  if (found()) landDeepLink(k)
  else selectedKey.value = `missing:${k}`
}

/** the missing-state split: a cap-hit with pages remaining is a
 * PARTIAL look ("load more" continues the hunt), not an absent case */
const deepLinkPartial = computed(() => selectedKey.value.startsWith('missing:') && hasMore.value)

// --- dual mode (S3): the two detail columns' inputs ---------------------------------

/** the pair's side as a selectable row: the side's own final attempt
 *  when its name-join row holds it, else a minimal row (the detail's
 *  document fetch carries the full truth; the row needs id + case) */
function dualSideResult(idx: Map<string, ResultItem>, pair: ComparePairW, side: 'base' | 'current'): ResultItem | null {
  const s = pair[side]
  if (!s) return null
  const hit = pair.caseId ? idx.get(pair.caseId) : undefined
  if (hit && hit.id === s.rid) return hit
  return {
    id: s.rid,
    caseId: pair.caseId,
    stableKey: pair.stableKey,
    status: s.status as ResultItem['status'],
    name: pairName(pair, names.value),
    fullName: pairSubtitle(pair, names.value),
    duration: s.duration,
    startMs: 0,
    stopMs: 0,
    retryOf: '',
    isLatest: true,
    flaky: false,
    flakyHint: false,
    seq: 0,
    createdAt: 0,
  }
}

const dualBaseResult = computed(() =>
  selectedPair.value ? dualSideResult(baseNames.value, selectedPair.value, 'base') : null,
)
const dualCurrentResult = computed(() =>
  selectedPair.value ? dualSideResult(currentNames.value, selectedPair.value, 'current') : null,
)

// --- the selected pair's two docs ----------------------------------------------------

const EMPTY_DOC: ResultDetail = {
  id: '',
  name: '',
  status: 'unknown',
  start: 0,
  stop: 0,
  duration: 0,
  labels: [],
  groupedLabels: {},
  steps: [],
  error: {},
  history: [],
  retries: [],
  breadcrumbs: [],
  attachments: [],
}

const baseDoc = ref<ResultDetail | null>(null)
const currentDoc = ref<ResultDetail | null>(null)
const docsLoading = ref(false)
const docsError = ref('')
const docCache = new Map<string, ResultDetail>()
let docSeq = 0

async function loadPairDocs(pair: ComparePairW | null, old?: ComparePairW | null) {
  if (!pair) {
    baseDoc.value = null
    currentDoc.value = null
    docsError.value = ''
    return
  }
  if (old && pairKey(old) === pairKey(pair)) return
  const my = ++docSeq
  // drop the PREVIOUS pair's docs BEFORE the first await: a doc that
  // survives the swap flashes the old sections/title (review fix 3)
  baseDoc.value = null
  currentDoc.value = null
  docsError.value = ''
  docsLoading.value = true
  const loads: Promise<void>[] = []
  const load = async (runId: string, rid: string, set: (d: ResultDetail) => void) => {
    const cached = docCache.get(`${runId}:${rid}`)
    if (cached) {
      set(cached)
      return
    }
    const doc = await fetchResultDoc(project.value, runId, rid)
    docCache.set(`${runId}:${rid}`, doc)
    set(doc)
  }
  try {
    if (pair.base) {
      loads.push(
        load(baseId.value, pair.base.rid, (d) => {
          if (my === docSeq) baseDoc.value = d
        }),
      )
    } else if (my === docSeq) {
      baseDoc.value = { ...EMPTY_DOC }
    }
    if (pair.current) {
      loads.push(
        load(testrunId.value, pair.current.rid, (d) => {
          if (my === docSeq) currentDoc.value = d
        }),
      )
    } else if (my === docSeq) {
      currentDoc.value = { ...EMPTY_DOC }
    }
    await Promise.all(loads)
  } catch (err) {
    if (my === docSeq) {
      docsError.value = (err as Error).message || 'a side could not be loaded'
      baseDoc.value = null
      currentDoc.value = null
    }
  } finally {
    if (my === docSeq) docsLoading.value = false
  }
}

// dual mode never mounts the diff pane: its detail columns fetch
// their own documents, so the pair-doc fetch is skipped there (and
// re-landed on the way back to Diff — those fetches do not fill this
// cache)
watch(selectedPair, (pair, old) => {
  if (mode.value === 'dual') return
  void loadPairDocs(pair, old)
})
watch(mode, (m) => {
  if (m === 'diff' && selectedPair.value) void loadPairDocs(selectedPair.value)
})

// --- the resizable split (separator unified, report-ux-refinements
//     item 1): the shared TorSplitDivider carries interaction + style; this
//     view keeps the RATIO model + persistence. Bounds follow the same
//     width law as the report's split (item 1.2): min 240px on the
//     list, 280px on the pair pane, and a 560px cap on the list (the
//     500–600 band) — pane-px floors expressed as ratios of the body.

const DEFAULT_SPLIT = 0.38
const SPLIT_KEY = 'tor.compare-split'
const LIST_MIN_PX = 240
const LIST_MAX_PX = 560
const RIGHT_MIN_PX = 280
const bodyEl = ref<HTMLElement | null>(null)
/** the body's live width (aria + bounds honest on resize) */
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
  if (persist) {
    try {
      localStorage.setItem(SPLIT_KEY, String(split.value))
    } catch {
      /* unreadable storage: the session split still works */
    }
  }
}

/** TorSplitDivider events → the ratio model. Drag positions persist on
 *  RELEASE (dragend), never per move — the report split's law. */
function onSplitResize(clientX: number) {
  if (!bodyEl.value) return
  const r = bodyEl.value.getBoundingClientRect()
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
/** the list's grid track: a PERCENT of the body width so the divider
 *  sits exactly under the pointer (fr shares would redistribute) */
const listCol = computed(() => `minmax(${LIST_MIN_PX}px, ${(split.value * 100).toFixed(2)}%)`)

function onBodyResize() {
  bodyWidth.value = bodyEl.value?.clientWidth ?? 0
  split.value = clampSplit(split.value)
}
/** ZEN (S6, §7.6): the compare page is a ZEN_ROUTES surface — the
 *  toolbar writer (f/Esc/the exit pill ride the shell + the registry);
 *  `zenOn` top-level so the template unwraps it (the vue-tsc catch) */
const zen = useZen()
const zenOn = zen.active
/** the no-remount probe counter (§7.6): ds-report-zen reads it across
 *  zen toggles — a remount would build a fresh node without it */
let mountTotal = 0
const mountN = ref<string | null>(null)

onMounted(() => {
  mountTotal += 1
  mountN.value = String(mountTotal)
  bodyWidth.value = bodyEl.value?.clientWidth ?? 0
  window.addEventListener('resize', onBodyResize)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', onBodyResize)
})

// --- boot -----------------------------------------------------------------------------

watch(
  [project, testrunId, baseParam, showHidden],
  () => {
    if (!project.value || !testrunId.value) return
    void loadCompare().then(() => {
      // the guidance state (no resolved base) still needs the CURRENT
      // run's detail for its switcher; the normal path rides the baseId
      // watcher below (one context load, never two)
      if (!baseId.value && loadGuidance.value) void loadContext()
      const k = hashKey()
      if (k) void resolveKey(k)
      else autoSelectFirst()
    })
  },
  { immediate: true },
)

/** after a page lands the context (details + names) follows the RESOLVED
 *  base; a mid-walk default resolution change re-reads it */
watch(baseId, () => void loadContext())

/** the strip's chips (B1/D4: the SHARED bar's shape — Counter counts,
 *  real statuses tint their numeral; "Content changed" keeps the
 *  golden-amber diff mark, a data mark never a status hue).
 *  B1B-06 (fix-b1b-musts): at COMPACT the zero-count class chips drop
 *  out (nine chips wrapped to three rows of noise before any content);
 *  Changed and All always stay, a class stays while it has pairs or
 *  holds the press — Changed's count is the union, so the strip stays
 *  honest. Wide renders every chip. */
const { compact } = useViewport()
const stripChips = computed<FilterChip[]>(() => {
  // nothing is pressed before the pairing's first answer (R6), and no
  // number is stated (openspec fix-loading-states, R1): a pairing that
  // failed, or that has no base, was not counted
  const answered = delta.value !== null
  const unread = !answered && (!!loadError.value || !!loadGuidance.value)
  const counted = (n: number) => (answered ? n : undefined)
  const on = (f: CompareFilter) => answered && filter.value === f
  const changed = filterCount('changed', delta.value ?? EMPTY_DELTA, total.value)
  const all: FilterChip[] = [
  { key: 'changed', label: 'Changed', count: counted(changed), unread, pressed: on('changed'), testid: 'cmp-delta-changed', title: `The four transition classes (${changed} of the whole pairing)` },
  ...TRANSITION_ORDER.map((c) => ({
    key: c as CompareFilter,
    label: TRANSITIONS[c].label,
    count: counted(delta.value?.[TRANSITIONS[c].deltaKey] ?? 0),
    unread,
    pressed: on(c as CompareFilter),
    disabled: (delta.value?.[TRANSITIONS[c].deltaKey] ?? 0) === 0 && filter.value !== c,
    tone: c === 'newly-failing' || c === 'still-failing' ? 'failed' : c === 'fixed' ? 'passed' : '',
    toneClass: c === 'content-changed' ? ('diff' as const) : ('' as const),
    testid: `cmp-delta-${c}`,
    title: `Show only ${TRANSITIONS[c].label.toLowerCase()} pairs (${delta.value?.[TRANSITIONS[c].deltaKey] ?? 0} of the whole pairing)`,
  })),
  { key: 'all', label: 'All', count: counted(total.value), unread, pressed: on('all'), testid: 'cmp-delta-all', title: `Show every pair (${total.value})` },
  ]
  if (!compact.value) return all
  return all.filter((ch) => ch.key === 'changed' || ch.key === 'all' || (ch.count ?? 0) > 0 || ch.pressed)
})

const EMPTY_DELTA: CompareEnvelope['delta'] = {
  newlyFailing: 0,
  fixed: 0,
  stillFailing: 0,
  contentChanged: 0,
  unchanged: 0,
  added: 0,
  removed: 0,
}

// --- ONE SHELL (fix-one-shell M4): the trail lives in the app shell's
//     top bar (Projects › project › Test runs › this run › Compare —
//     App.vue renders it from the runContext store this view feeds),
//     so the pane carries no second breadcrumb. The page's single h1
//     names the surface (TorPaneHeader's title row: "Compare"); the two
//     switches in the head's top row name the subjects.
</script>

<template>
  <div
    class="cv tor-type-v1"
    data-testid="testrun-compare"
    :data-mode="mode"
    :data-tor-mount="mountN"
  >
    <!-- THE PANE HEAD on TorPaneHeader level 1 (add-ui-page-anatomy
         task 4.D; design 2's two rows): the TOP row carries zen, the
         BASE and CURRENT run switches, Swap and the Diff | Side by side
         switch at the right (the page has no back link today: ONE
         SHELL, fix-one-shell M4, the trail lives in the shell's top
         bar); the TITLE row beneath holds the page's one h1,
         "Compare". The filter row under it is the shared
         CompareFilterBar (kept: design 9). The wrapper is the
         surface's chrome. -->
    <div class="cv-head">
      <TorPaneHeader
        class="cv-pane-head"
        :level="1"
        title="Compare"
      >
        <template #actions>
          <div class="cv-actions">
            <button
              v-if="zen.capable"
              type="button"
              class="cv-zen tor-hit"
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
            <span class="cv-side">
              <span class="cv-side-label">Base</span>
              <RunSwitcher
                :project="project"
                :current="baseId || baseParam"
                role="base"
                :exclude="testrunId"
                :ref-scope="baseDetail?.externalRef || ''"
                :show-hidden="showHidden"
                :hint="baseHint"
                :current-detail="baseDetail"
                @select="selectBaseRun"
              />
            </span>

            <button
              type="button"
              class="cv-swap tor-hit"
              title="Swap base and current"
              aria-label="Swap base and current run"
              :disabled="!baseId || baseId === testrunId"
              data-testid="compare-swap"
              @click="swapSides"
            >
              <TorIcon
                class="cv-swap-icon"
                name="sort"
                :size="16"
              />
            </button>

            <span class="cv-side">
              <span class="cv-side-label">Current</span>
              <RunSwitcher
                :project="project"
                :current="testrunId"
                role="current"
                :exclude="baseId"
                :ref-scope="currentDetail?.externalRef || ''"
                :show-hidden="showHidden"
                :current-detail="currentDetail"
                @select="selectCurrentRun"
              />
            </span>

            <!-- the mode control (C6/S3): Diff (the pair's content diff) or
                 Side by side (the two detail columns). The change list stays
                 mounted in BOTH modes — it is the ONE list. -->
            <div
              class="cv-mode"
              role="group"
              aria-label="Compare mode"
              data-testid="compare-mode"
            >
              <button
                type="button"
                class="cv-mode-btn tor-ring-inset tor-hit"
                :class="{ on: mode === 'diff' }"
                :aria-pressed="mode === 'diff'"
                title="The selected pair's content diff"
                data-testid="compare-mode-diff"
                @click="setMode('diff')"
              >
                Diff
              </button>
              <button
                type="button"
                class="cv-mode-btn tor-ring-inset tor-hit"
                :class="{ on: mode === 'dual' }"
                :aria-pressed="mode === 'dual'"
                title="Both runs' test details, side by side"
                data-testid="compare-mode-dual"
                @click="setMode('dual')"
              >
                Side by side
              </button>
            </div>
          </div>
        </template>
      </TorPaneHeader>

      <!-- the ONE filter row (S1 + B1/D4): the SHARED CompareFilterBar —
           the text filter (case name / full id / stable key, `/` to
           focus) + the delta chips (Changed = the four transitions'
           union, pressed by default; every class; All the reset). The
           list tabs it used to duplicate are gone. -->
      <CompareFilterBar
        v-model:filter="listFilter"
        :chips="stripChips"
        filter-placeholder="Filter pairs…"
        filter-label="Filter the change list"
        aria-label="Filter the change list"
        @chip="(k) => setStripFilter(k as CompareFilter)"
      />
    </div>

    <!-- the body; while the pairing is read, the pairs' rows stand where
         the change list will (openspec fix-loading-states, R3) -->
    <div
      v-if="loading"
      class="cv-body"
      data-testid="compare-loading"
    >
      <aside
        class="cv-list"
        aria-label="Change list"
      >
        <TorSkeleton shape="rows" />
      </aside>
      <section class="cv-right cv-right-held" />
    </div>
    <div
      v-else-if="loadError"
      class="cv-statewrap"
      data-testid="compare-error"
    >
      <TorResourceState
        kind="Test run"
        :error="loadError"
        back-label="Back to test runs"
        :back-to="{ name: 'testruns', params: projectParams(project) }"
        @retry="loadCompare"
      />
    </div>
    <div
      v-else-if="loadGuidance"
      class="cv-guidance"
      data-testid="compare-guidance"
    >
      <p class="cv-guidance-note">
        {{ loadGuidance }}
      </p>
      <p class="cv-guidance-row">
        <span class="cv-side-label">Base</span>
        <RunSwitcher
          :project="project"
          :current="baseParam"
          role="base"
          :exclude="testrunId"
          :show-hidden="showHidden"
          :current-detail="null"
          @select="selectBaseRun"
        />
      </p>
    </div>
    <div
      v-else-if="!rows.length"
      class="cv-state"
      data-testid="compare-empty"
    >
      No cases to pair: both runs carry no visible results.
    </div>

    <!-- the body: ONE layout for both modes (S3) — the change list
         (the ONE list) + the split + the right column: the shared
         PairHeader over the mode's presentation (Diff: the pair's
         content diff; Side by side: the two detail columns). -->
    <div
      v-else
      ref="bodyEl"
      class="cv-body"
      data-testid="compare-body"
    >
      <aside
        class="cv-list"
        aria-label="Change list"
      >
        <ChangeList
          :pairs="filteredRows"
          :names="names"
          :total="total"
          :filter="filter"
          :selected-key="selectedKey"
          :loading-more="loadingMore"
          :has-more="hasMore"
          :more-error="moreError"
          @select="select"
          @more="loadMore"
        />
      </aside>

      <TorSplitDivider
        label="Resize the change list"
        :min="ariaSplitMin"
        :max="ariaSplitMax"
        :now="splitPct"
        testid="compare-split"
        @resize="onSplitResize"
        @key="onSplitKeyStep"
        @bound="onSplitBound"
        @dragend="onSplitDragEnd"
        @reset="setSplit(DEFAULT_SPLIT)"
      />

      <section
        class="cv-right"
        :aria-label="mode === 'dual' ? 'Side by side test details' : 'Pair diff'"
      >
        <template v-if="selectedPair && !selectedKey.startsWith('missing:')">
          <PairHeader
            :key="`ph:${pairKey(selectedPair)}`"
            :pair="selectedPair"
            :names="names"
            :neighbors="neighbors"
            @step="step"
          />
          <PairDiffPane
            v-if="mode === 'diff'"
            :key="pairKey(selectedPair)"
            :pair="selectedPair"
            :base-doc="baseDoc"
            :current-doc="currentDoc"
            :loading="docsLoading"
            :error="docsError"
            :base-run-id="baseId"
            :current-run-id="testrunId"
          />
          <DualReport
            v-else
            :project="project"
            :base-run-id="baseId"
            :current-run-id="testrunId"
            :pair="selectedPair"
            :base-result="dualBaseResult"
            :current-result="dualCurrentResult"
          />
        </template>
        <div
          v-else-if="selectedKey.startsWith('missing:')"
          class="cv-hint"
          data-testid="cmp-selection-missing"
        >
          <template v-if="deepLinkPartial">
            <p>The linked case is not among the loaded pages of this pairing.</p>
            <button
              type="button"
              class="cv-mini"
              data-testid="cmp-selection-load-more"
              :disabled="loadingMore"
              :aria-busy="loadingMore || undefined"
              @click="loadMore(); resolveKey(selectedKey.slice('missing:'.length))"
            >
              {{ loadingMore ? 'Loading more pages…' : 'Load more pages' }}
            </button>
          </template>
          <p v-else>
            The linked case is not in this pairing (hidden, pruned, or a stale link).
          </p>
          <!-- the stale-link miss needs a way back in (Opus friction 5):
               the whole pairing is one click away, landing on its first
               pair — never a dead end -->
          <button
            v-if="!deepLinkPartial"
            type="button"
            class="cv-mini"
            data-testid="cmp-selection-show-all"
            @click="showAllPairs"
          >
            Show all pairs
          </button>
        </div>
        <p
          v-else
          class="cv-hint"
          data-testid="cmp-selection-empty"
        >
          Select a pair on the left: its two sides' content diff renders here.
        </p>
      </section>
    </div>
  </div>
</template>

<style scoped>
/* the page: the shell's .content.uncapped box, flush — per-pane scroll */
.cv {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  min-width: 0;
  background: var(--color-bg-canvas);
}

/* the head's wrapper: the surface's chrome (the raised background
   and the rule under the head) and the filter row's gutter; the two
   rows' geometry and the title rule are TorPaneHeader's (L27: no hand
   title here). The filter row sits under the title row's own 8px */
.cv-head {
  flex: none;
  display: flex;
  flex-direction: column;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.cv-head > :deep(.cfb) {
  padding: 0 var(--tor-space-4) var(--tor-space-2);
}
/* the controls' cluster: the primitive's actions slot holds ONE
   wrapping cluster (the primitive's 4px gap along the line, the
   ladder's 8px between two wrapped lines); the page has no back link,
   so the cluster takes the top row's whole width and wraps inside it
   at the narrow tiers, right-aligned as on the wide tier (every
   switcher reachable at 390) */
.cv-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: var(--tor-space-1) var(--tor-space-2);
  min-width: 0;
}
/* C2: the shared TorResourceState fills the pane below the header */
.cv-statewrap {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}
.cv-side {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.cv-side-label {
  flex: none;
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
/* the zen toggle: the ghost anatomy at the 26px icon box, the twin of
 * the mode pages' .cmv-zen (CompareModeView) beside this page's own
 * .cv-swap below; the pressed state (.on: zen on) and hover step to the
 * accent tint (the opus UI review of round 1, P1 item 1: the class had
 * NO rule on this page, so the control rendered as a browser-default
 * button in the rebuilt head) */
.cv-zen {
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
.cv-zen:hover,
.cv-zen.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.cv-swap {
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
.cv-swap:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cv-swap:disabled {
  opacity: 0.4;
  cursor: default;
}
/* the only icon Allure ships for swap is vertical: orient it, the
 * glyph is decorative (aria-hidden inside the island). The island is
 * display: contents (TorIcon), so the orientation applies to the glyph */
.cv-swap-icon :deep(svg) {
  transform: rotate(90deg);
  display: inline-flex;
}
/* the mode control: segmented, quiet — a view switcher, not a status */
.cv-mode {
  flex: none;
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-control-bg);
}
.cv-mode-btn {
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
.cv-mode-btn + .cv-mode-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.cv-mode-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cv-mode-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 500;
}

/* the delta strip's own rules retired with the markup (B1/D4: the
 * shared CompareFilterBar carries the presentation; tone-diff keeps
 * the Content-changed numeral on the golden-amber diff mark) */

/* states */
.cv-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.cv-state.bad {
  color: var(--color-intent-danger-text);
}
/* the held pairing's right pane: the third track, the divider's left out */
.cv-right-held {
  grid-column: 3;
}
.cv-mini {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 10px;
  cursor: pointer;
}
.cv-mini:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cv-guidance {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-6);
}
.cv-guidance-note {
  margin: 0;
  max-width: 60ch;
  text-align: center;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  line-height: 1.5;
}
.cv-guidance-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
}

/* the body: the resizable split */
.cv-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: v-bind(listCol) var(--tor-split-track) minmax(280px, 1fr);
  min-width: 0;
}
.cv-list {
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-raised);
  overflow: hidden;
}
/* the separator itself is the shared TorSplitDivider (item 1): the
 * --tor-split-* tokens + the component, nothing hand-rolled here */
/* the right column: the shared pair header over the mode's
 * presentation (the pair diff or the two detail columns) */
.cv-right {
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-primary);
  display: flex;
  flex-direction: column;
}
.cv-hint {
  margin: 0;
  padding: var(--tor-space-6) var(--tor-space-4);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* ── THE STACKED TIER (≤1023 — fable Block 0 R6, §2.4 compare row:
 *    narrow = stack): this page's rail|pair grid carries the same
 *    240/280 minimum tracks as CompareShell's and cannot fit the
 *    tier — the change list stacks above the pair area (the list
 *    keeps the upper share and scrolls itself), the resizable split
 *    drops, and DualReport owns the pair area's base-over-target
 *    stacking. The header's selectors already wrap; the Diff | Side
 *    by side toggle stays reachable in that row */
@media (max-width: 1023px) {
  .cv-head > :deep(.cfb) {
    padding: 0 var(--tor-space-3) var(--tor-space-2);
  }
  .cv-body {
    display: flex;
    flex-direction: column;
  }
  .cv-body :deep(.tor-split) {
    display: none; /* the stack has no pane pair to resize */
  }
  .cv-list {
    flex: 1 1 40%;
    min-height: 120px;
    border-bottom: 1px solid var(--color-border-subtle);
  }
  .cv-right {
    flex: 1 1 60%;
    min-height: 0;
  }
}
/* ── fix-touch-floors, lot 2: the head's room ──────────────────────
 * The controls wear `.tor-hit`. The head wraps into lines a few px
 * apart, so the lines part until no band takes a neighbour's tap (R3):
 * 16 to 20px between them. */
@media (pointer: coarse) {
  .cv-zen,
  .cv-swap {
    min-width: 44px;
  }
  .cv-pane-head.tor-pane-header :deep(.tor-pane-header-top) {
    row-gap: var(--tor-space-4);
  }
  .cv-actions {
    row-gap: var(--tor-space-5);
  }
  .cv-head > :deep(.cfb) {
    padding-top: var(--tor-space-2);
  }
  /* the segmented switch: its clip box cut the bands, so it lets them
   * through and the end segments carry the corners it rounded */
  .cv-mode {
    overflow: visible;
  }
  .cv-mode-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .cv-mode-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}
/* between the phone and the wide tier the head is one line under the top
 * bar, which covered the top of its bands */
@media (pointer: coarse) and (min-width: 641px) and (max-width: 1023px) {
  .cv-head > .cv-pane-head.tor-pane-header:not(.tor-pane-header-l2) {
    padding-top: var(--tor-space-3);
  }
}
</style>
