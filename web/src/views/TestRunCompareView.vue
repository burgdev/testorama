<script setup lang="ts">
/**
 * TestRunCompareView (openspec add-report-v3, C4): the compare PAGE —
 * /projects/:project/testruns/:testrunId/compare?base=&mode=#:caseId
 *
 * One page, the two-side composition over C3's pairing API:
 *
 *   header  both run selectors ARE the item-6 RunSwitcher (role=base
 *           with the C3 hint: the default-resolved base carries the
 *           compare-base mark; role=current), the swap button, and
 *           the delta strip (each class count a filter button).
 *   body    DIFF mode (the default; ?mode=dual is C6's): the
 *           resizable split — left the change list (tabs + the
 *           grouping law + two-status rows), right the selected
 *           pair's content diff (CompareSection bodies + C1's
 *           attachment compare, identical sections collapsed).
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
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { ListEnvelope, ResultDetail, ResultItem, TestRunDetail } from '@/api/types'
import { fetchResultDoc } from '@/components/report/resultDoc'
import { PreactIsland } from '@/lib/preactIsland'
import { allureIcons, SvgIcon } from '@allurereport/web-components/core'
import RunSwitcher, { type BaseHint, type SwitchRun } from '@/components/report/RunSwitcher.vue'
import TorIcon from '@/components/TorIcon.vue'
import ChangeList from '@/components/report/compare/ChangeList.vue'
import DualReport from '@/components/report/compare/DualReport.vue'
import PairDiffPane from '@/components/report/compare/PairDiffPane.vue'
import {
  TRANSITIONS,
  TRANSITION_ORDER,
  buildNameIndex,
  pairKey,
  pairName,
  pairSubtitle,
  tabClasses,
  type CompareEnvelope,
  type ComparePairW,
  type CompareTab,
  type TransitionClass,
} from '@/components/report/compare/comparePage'
import { reapplyTheme } from '@/composables/useTheme'

reapplyTheme()

const route = useRoute()
const router = useRouter()

// --- route state -------------------------------------------------------------------

const project = computed(() => String(route.params.project ?? ''))
const testrunId = computed(() => String(route.params.testrunId ?? ''))
function queryStr(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v)?.toString() ?? ''
}
const baseParam = computed(() => queryStr('base'))
const showHidden = computed(() => queryStr('show') === 'hidden')
/** ?mode=diff|dual: Diff (default) is the change list + the pair diff;
 * dual (C6) is the side-by-side pair of report panes. The mode rides
 * the URL (shareable, reload-stable); the hash selection is shared by
 * both modes — switching never loses the pair. */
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
const loadError = ref('')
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
  loadError.value = ''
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
    if (e.code === 'no-eligible-base' || e.code === 'base-equals-current') {
      loadGuidance.value = e.guidance || e.message || 'Pick a base run explicitly.'
    } else {
      loadError.value = e.message || 'the comparison could not be loaded'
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

// --- the tab / class filter / auto-walk --------------------------------------------

const tab = ref<CompareTab>('changed')
const classFilter = ref<TransitionClass | ''>('')

function setClassFilter(c: TransitionClass) {
  if (classFilter.value === c) {
    classFilter.value = ''
    return
  }
  classFilter.value = c
  // the strip points INTO the list: land on the tab that owns the class
  tab.value = TRANSITIONS[c].tab
}

/** the strip's click law is mode-aware: in dual mode there is no change
 * list to filter — the count still points at the pairs it names, so the
 * click lands in DIFF mode with the class applied (every count stays a
 * working filter button, the header's law) */
function onStripClass(c: TransitionClass) {
  if (mode.value === 'dual') {
    setMode('diff')
    classFilter.value = c
    tab.value = TRANSITIONS[c].tab
    return
  }
  setClassFilter(c)
}

/** rows the current view shows (the ChangeList groups these; the pager
 *  walks them — one filtering truth for both) */
const viewPairs = computed(() => {
  const classes = classFilter.value ? [classFilter.value] : tabClasses(tab.value)
  return rows.value.filter((p) => classes.includes(p.transition))
})

/** walk pages until the ACTIVE TAB's classes are complete (the delta is
 *  the whole pairing's truth) — the Changed tab never sits half-loaded
 *  behind a wall of unchanged rows. Bounded; the manual load-more row
 *  continues past the bound. */
watch(
  [() => rows.value.length, () => loading.value, tab, classFilter],
  () => {
    if (loading.value || !delta.value || !nextCursor.value || loadingMore.value) return
    if (autoWalks >= MAX_AUTO_WALKS) return
    const classes = classFilter.value ? [classFilter.value] : tabClasses(tab.value)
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

/** a dual pane picked a case: the pane's key IS the pair key (caseId,
 *  stableKey fallback). The hash carries it (the same deep-link channel
 *  Diff mode writes), and resolveKey lands it against the loaded pages
 *  (walking forward when the case sits past them). */
function selectCaseKey(k: string) {
  void router.replace({ query: route.query, hash: `#${encodeURIComponent(k)}` })
  void resolveKey(k)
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

/** land a resolved #caseId INTO the visible list: a deep link may sit
 *  outside the active tab (an unchanged pair under Changed) — clear
 *  the class filter, switch to the owning tab; the ChangeList's own
 *  selectedKey watch expands the pair's group. Without this the
 *  selection is invisible: no highlight, the pager undefined. */
function landDeepLink(k: string) {
  const p = rows.value.find((x) => pairKey(x) === k)
  if (!p) return
  if (classFilter.value) classFilter.value = ''
  const t = TRANSITIONS[p.transition].tab
  if (tab.value !== t) tab.value = t
  selectedKey.value = k
}

/** resolve a #caseId against the loaded rows; a deep link past the
 * loaded pages walks forward under its OWN budget (the tab walk's
 * counter never starves it — the review's fix 5), awaiting any
 * in-flight page load instead of burning budget on early returns. At
 * the cap the state stays honest: hasMore means "not in the LOADED
 * pages", never "absent". */
async function resolveKey(k: string) {
  const found = () => rows.value.some((p) => pairKey(p) === k)
  if (found()) {
    landDeepLink(k)
    return
  }
  while (nextCursor.value && !found() && hashWalks < MAX_AUTO_WALKS) {
    hashWalks++
    // let an in-flight loadMore (the tab walk) finish first — loadMore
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

// --- dual mode (C6): the two report panes' inputs --------------------------------------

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

const dualSelectionNote = computed(() => {
  if (!selectedKey.value.startsWith('missing:')) return ''
  return deepLinkPartial.value
    ? 'The linked case is not among the loaded pages of this pairing.'
    : 'The linked case is not in this pairing (hidden, pruned, or a stale link).'
})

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

// dual mode never mounts the diff pane: its panes fetch their own
// documents, so the pair-doc fetch is skipped there (and re-landed on
// the way back to Diff — the pane fetches do not fill this cache)
watch(selectedPair, (pair, old) => {
  if (mode.value === 'dual') return
  void loadPairDocs(pair, old)
})
watch(mode, (m) => {
  if (m === 'diff' && selectedPair.value) void loadPairDocs(selectedPair.value)
})

// --- the resizable split -------------------------------------------------------------

const DEFAULT_SPLIT = 0.38
const SPLIT_KEY = 'tor.compare-split'
const bodyEl = ref<HTMLElement | null>(null)

function loadSplit(): number {
  try {
    const v = Number(localStorage.getItem(SPLIT_KEY))
    return Number.isFinite(v) && v > 0.15 && v < 0.85 ? v : DEFAULT_SPLIT
  } catch {
    return DEFAULT_SPLIT
  }
}

const split = ref(loadSplit())
let splitDragging = false

function clampSplit(v: number): number {
  const w = bodyEl.value?.clientWidth ?? 1200
  const min = Math.min(0.5, 320 / Math.max(1, w))
  const max = Math.max(0.5, 1 - 420 / Math.max(1, w))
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

function onSplitPointerDown(e: PointerEvent) {
  splitDragging = true
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
}

function onSplitPointerMove(e: PointerEvent) {
  if (!splitDragging || !bodyEl.value) return
  const r = bodyEl.value.getBoundingClientRect()
  setSplit((e.clientX - r.left) / Math.max(1, r.width))
}

function onSplitPointerUp() {
  splitDragging = false
}

function onSplitKeydown(e: KeyboardEvent) {
  const step = e.key === 'ArrowLeft' ? -0.02 : e.key === 'ArrowRight' ? 0.02 : 0
  if (step) {
    e.preventDefault()
    setSplit(split.value + step)
  } else if (e.key === 'Home') {
    e.preventDefault()
    setSplit(0.2)
  } else if (e.key === 'End') {
    e.preventDefault()
    setSplit(0.8)
  } else if (e.key === 'Enter') {
    e.preventDefault()
    setSplit(DEFAULT_SPLIT)
  }
}

const splitPct = computed(() => Math.round(split.value * 100))
/** the list's grid track: a PERCENT of the body width so the divider
 *  sits exactly under the pointer (fr shares would redistribute) */
const listCol = computed(() => `minmax(280px, ${(split.value * 100).toFixed(2)}%)`)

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
    })
  },
  { immediate: true },
)

/** after a page lands the context (details + names) follows the RESOLVED
 *  base; a mid-walk default resolution change re-reads it */
watch(baseId, () => void loadContext())

const deltaStrip = computed(() =>
  TRANSITION_ORDER.map((c) => ({ class: c, ...TRANSITIONS[c], count: delta.value?.[TRANSITIONS[c].deltaKey] ?? 0 })),
)

const stripHint = computed(() => {
  if (!delta.value) return ''
  const changed =
    delta.value.newlyFailing + delta.value.fixed + delta.value.stillFailing + delta.value.contentChanged
  return `${changed} changed of ${total.value} pairs`
})

const reportHref = computed(() => ({
  name: 'testrun-report',
  params: { project: project.value, testrunId: testrunId.value },
}))
</script>

<template>
  <div
    class="cv"
    data-testid="testrun-compare"
    :data-mode="mode"
  >
    <!-- the header: breadcrumb + the two selectors + swap + delta strip -->
    <header class="cv-head">
      <nav
        class="cv-crumbs"
        aria-label="Breadcrumb"
        data-testid="compare-breadcrumb"
      >
        <router-link
          class="cv-crumb"
          :to="{ name: 'dashboard' }"
          title="All projects"
        >
          <TorIcon
            name="projects"
            :size="12"
          />
          <span>Projects</span>
        </router-link>
        <span
          class="cv-crumb-sep"
          aria-hidden="true"
        >/</span>
        <router-link
          class="cv-crumb tor-mono"
          :to="{ name: 'testruns', params: { project } }"
          :title="`Test runs of ${project}`"
        >{{ project }}</router-link>
        <span
          class="cv-crumb-sep"
          aria-hidden="true"
        >/</span>
        <router-link
          class="cv-crumb"
          :to="reportHref"
          :title="`Open the report of ${currentDetail?.title || testrunId}`"
          data-testid="compare-crumb-run"
        >{{ currentDetail?.title || currentDetail?.externalRef || testrunId }}</router-link>
        <span
          class="cv-crumb-sep"
          aria-hidden="true"
        >/</span>
        <span class="cv-crumb cv-crumb-here">Compare</span>
      </nav>

      <div class="cv-selectors">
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
          <span
            v-if="baseResolved === 'default'"
            class="cv-resolved"
            :title="basePolicy ? `the default compare base (history policy: ${basePolicy})` : 'the default compare base under the history policy'"
            data-testid="compare-base-resolved"
          >default base{{ basePolicy ? ` · ${basePolicy}` : '' }}</span>
        </span>

        <button
          type="button"
          class="cv-swap"
          title="Swap base and current"
          aria-label="Swap base and current run"
          :disabled="!baseId || baseId === testrunId"
          data-testid="compare-swap"
          @click="swapSides"
        >
          <PreactIsland
            class="cv-swap-icon"
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineArrowsSwitchVertical1, size: 's' }"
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

        <span class="cv-head-spacer" />
        <!-- the mode control (C6): Diff (the change list + the pair
             diff) or Side by side (the two report panes). Segmented —
             one aria-pressed ON state, keyboard-native buttons. -->
        <div
          class="cv-mode"
          role="group"
          aria-label="Compare mode"
          data-testid="compare-mode"
        >
          <button
            type="button"
            class="cv-mode-btn"
            :class="{ on: mode === 'diff' }"
            :aria-pressed="mode === 'diff'"
            title="The change list and the selected pair's content diff"
            data-testid="compare-mode-diff"
            @click="setMode('diff')"
          >
            Diff
          </button>
          <button
            type="button"
            class="cv-mode-btn"
            :class="{ on: mode === 'dual' }"
            :aria-pressed="mode === 'dual'"
            title="Both runs as report panes, side by side"
            data-testid="compare-mode-dual"
            @click="setMode('dual')"
          >
            Side by side
          </button>
        </div>
        <router-link
          class="cv-report-link"
          :to="reportHref"
          data-testid="compare-open-report"
        >
          <TorIcon
            name="external"
            :size="12"
          />
          <span>Open report</span>
        </router-link>
      </div>

      <!-- the delta strip: every class count a filter button -->
      <div
        v-if="delta"
        class="cv-strip"
        role="group"
        aria-label="Filter by transition class"
        data-testid="compare-delta-strip"
      >
        <button
          v-for="d in deltaStrip"
          :key="d.class"
          type="button"
          class="cv-strip-btn"
          :class="[`cv-strip-${d.class}`]"
          :aria-pressed="classFilter === d.class"
          :disabled="d.count === 0 && classFilter !== d.class"
          :data-testid="`cmp-delta-${d.class}`"
          :title="`Show only ${d.label.toLowerCase()} pairs (${d.count} of the whole pairing)`"
          @click="onStripClass(d.class)"
        >
          <span class="cv-strip-label">{{ d.label }}</span>
          <span class="cv-strip-n tor-nums">{{ d.count }}</span>
        </button>
        <span
          class="cv-strip-hint tor-nums"
          data-testid="compare-strip-hint"
        >{{ stripHint }}</span>
      </div>
    </header>

    <!-- the body -->
    <div
      v-if="loading"
      class="cv-state"
      aria-busy="true"
      data-testid="compare-loading"
    >
      <span class="tor-live-dot" /> pairing the two runs…
    </div>
    <div
      v-else-if="loadError"
      class="cv-state bad"
      role="alert"
      data-testid="compare-error"
    >
      {{ loadError }}
      <button
        type="button"
        class="cv-mini"
        data-testid="compare-retry"
        @click="loadCompare"
      >
        Retry
      </button>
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

    <!-- DUAL mode (C6): the two report panes (base left, current
         right), caseId-linked by default — one selection truth (the
         #caseId channel), two presentations. The panes' inputs derive
         here; the chain/filter sharing lives in DualReport. -->
    <DualReport
      v-else-if="mode === 'dual'"
      class="cv-dual"
      :project="project"
      :base-run-id="baseId"
      :current-run-id="testrunId"
      :base-run="baseDetail"
      :current-run="currentDetail"
      :show-hidden="showHidden"
      :pair="selectedPair && !selectedKey.startsWith('missing:') ? selectedPair : null"
      :base-result="dualBaseResult"
      :current-result="dualCurrentResult"
      :neighbors="neighbors ? { index: neighbors.index, total: neighbors.total } : undefined"
      :selection-note="dualSelectionNote"
      @select-case="selectCaseKey"
      @step="step"
    />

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
          v-model:tab="tab"
          v-model:class-filter="classFilter"
          :pairs="rows"
          :names="names"
          :delta="delta!"
          :total="total"
          :selected-key="selectedKey"
          :loading-more="loadingMore"
          :has-more="hasMore"
          :more-error="moreError"
          @select="select"
          @more="loadMore"
        />
      </aside>

      <div
        data-split-handle
        class="cv-split"
        role="separator"
        aria-orientation="vertical"
        aria-label="Resize the change list"
        aria-valuemin="10"
        aria-valuemax="90"
        :aria-valuenow="splitPct"
        data-testid="compare-split"
        tabindex="0"
        @pointerdown="onSplitPointerDown"
        @pointermove="onSplitPointerMove"
        @pointerup="onSplitPointerUp"
        @pointercancel="onSplitPointerUp"
        @dblclick="setSplit(DEFAULT_SPLIT)"
        @keydown="onSplitKeydown"
      />

      <section
        class="cv-diff"
        aria-label="Pair diff"
      >
        <PairDiffPane
          v-if="selectedPair && !selectedKey.startsWith('missing:')"
          :key="pairKey(selectedPair)"
          :pair="selectedPair"
          :base-doc="baseDoc"
          :current-doc="currentDoc"
          :loading="docsLoading"
          :error="docsError"
          :names="names"
          :base-run-id="baseId"
          :current-run-id="testrunId"
          :neighbors="neighbors"
          @step="step"
        />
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
              @click="loadMore(); resolveKey(selectedKey.slice('missing:'.length))"
            >
              {{ loadingMore ? 'loading…' : 'load more pages' }}
            </button>
          </template>
          <p v-else>
            The linked case is not in this pairing (hidden, pruned, or a stale link).
          </p>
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

/* the header */
.cv-head {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-4) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.cv-crumbs {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: var(--tor-text-xs);
}
.cv-crumb {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-text-secondary);
  text-decoration: none;
  white-space: nowrap;
}
.cv-crumb:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
.cv-crumb:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.cv-crumb-here {
  color: var(--color-text-muted);
  cursor: default;
}
.cv-crumb-here:hover {
  color: var(--color-text-muted);
  text-decoration: none;
}
.cv-crumb-sep {
  color: var(--color-text-muted);
}

.cv-selectors {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
  flex-wrap: wrap;
}
.cv-side {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.cv-side-label {
  flex: none;
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.cv-resolved {
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  white-space: nowrap;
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
.cv-swap:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* the only icon Allure ships for swap is vertical: orient it, the
 * glyph is decorative (aria-hidden inside the island) */
.cv-swap-icon {
  transform: rotate(90deg);
  display: inline-flex;
}
.cv-head-spacer {
  flex: 1;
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
.cv-mode-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.cv-mode-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
/* the dual body fills the page below the header (its own rail + panes) */
.cv-dual {
  flex: 1;
  min-height: 0;
  min-width: 0;
}
.cv-report-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-link-text);
  font-size: var(--tor-text-xs);
  text-decoration: none;
  white-space: nowrap;
}
.cv-report-link:hover {
  color: var(--color-link-text-hover);
  text-decoration: underline;
}
.cv-report-link:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

/* the delta strip */
.cv-strip {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.cv-strip-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
}
.cv-strip-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cv-strip-btn:disabled {
  opacity: 0.45;
  cursor: default;
}
.cv-strip-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.cv-strip-btn[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-primary);
  font-weight: 600;
}
.cv-strip-label {
  white-space: nowrap;
}
.cv-strip-n {
  font-weight: 600;
}
/* status hues are DATA semantics (the design system's reserved use) */
.cv-strip-newly-failing .cv-strip-n,
.cv-strip-still-failing .cv-strip-n {
  color: var(--color-status-failed-text);
}
.cv-strip-fixed .cv-strip-n {
  color: var(--color-status-passed-text);
}
.cv-strip-content-changed .cv-strip-n {
  color: var(--tor-status-unstable-text);
}
.cv-strip-hint {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}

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
  color: var(--color-status-failed-text);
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
  grid-template-columns: v-bind(listCol) 6px minmax(360px, 1fr);
  min-width: 0;
}
.cv-list {
  min-width: 0;
  min-height: 0;
  border-right: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  overflow: hidden;
}
.cv-split {
  cursor: col-resize;
  background: var(--color-border-subtle);
  border: 0;
  padding: 0;
  margin-left: -1px;
  z-index: 2;
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.cv-split:hover,
.cv-split:focus-visible,
.cv-split:active {
  background: var(--color-focus-ring);
  outline: none;
}
.cv-diff {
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
@media (prefers-reduced-motion: reduce) {
  .cv-split {
    transition: none;
  }
}
</style>
