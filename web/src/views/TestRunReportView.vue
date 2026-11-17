<script setup lang="ts">
/**
 * TestRunReportView (openspec add-report-redesign): THE report — the
 * two-panel Allure-grade surface a testrun opens directly.
 *
 * URL LAW (proposal, verbatim user requirements):
 *   /projects/{p}/testruns/{id}/report/            nothing selected
 *   /projects/{p}/testruns/{id}/report/#<hash>     that result selected
 * The hash is the view's own semantic, measured on the parity oracle
 * (the vendored awesome dist): opening a test PUSHES a history entry
 * (their result-open navigation passes no replace) and Back from a
 * detail deselects INSIDE the report; their in-detail tab switches
 * replace. We mirror exactly that: open = push, step = replace, and
 * every hash write carries route.query (vue-router re-derives the
 * query from the given location alone — a hash-only location would
 * drop ?nav=0/?show=hidden and the bare embed would grow the shell
 * mid-session). Back/forward/deep links ride the route.hash watcher.
 *
 * LAYOUT (proposal "Two-panel layout with left-only header"):
 *   LEFT  — the ONLY header (nav collapsed into it, Allure style: a
 *           back-to-overview outline button, theme toggle, 3-dot menu),
 *           then the run-summary TABS (report-v3 item 2: Summary /
 *           Meta / Defects / Attachments, icons + counts — the v2
 *           collapsibles became these; the RESULT section is GONE, the
 *           header carries verdict + lifecycle + finish), then a STICKY
 *           filter cluster (full-width search with tags IN the bar,
 *           quick filters Retry/Flaky/Transition, status counts,
 *           order-by), then the tree with its hierarchy dropdown.
 *   RIGHT — full-height details, prev/next + n/total top right; with
 *           NOTHING selected the pane is the OVERVIEW dashboard
 *           (report-ux-refinements item 2, Allure parity: the AWESOME
 *           report opens on its overview). No header spans both panels.
 *
 * report-v3 L3 laws landing here:
 *   item 7  LIVE ORDERING — the Sort-by key drives the TREE too (the
 *           sidebar re-sorts loaded levels in place), and SSE frames
 *           (batch.ingested / testrun.progress for THIS run) trigger a
 *           debounced true-up so the list re-orders as results stream
 *           in: no parent close/open, no manual refresh.
 *   item 8  FLAT VIEW — one row per CASE: the LAST attempt (start-time
 *           rule) with the full-ID subtitle + the retry icon/count
 *           badge (awesome's tree-leaf-retries anatomy); the retry
 *           quick filter reads the case level (cases WITH retries).
 *
 * report-v3 L4 laws landing here:
 *   item 6  NAV CONTEXT — the report's own breadcrumb (Projects ›
 *           project › RunSwitcher): quick switching between runs of
 *           the same ref (the history-adjacent navigation) with
 *           status + labels + a quick filter, keyboard-complete.
 *           The RunSwitcher is standalone (role/exclude props): the
 *           compare page's selectors ARE it (C4 consumes it).
 *
 * CHROME (add-report-refinements item 2): the app shell (sidenav +
 * topbar) is ON by default — ?nav=0 renders the report BARE (App.vue's
 * derived embed mode) and then the report owns its whole viewport, like
 * Awesome's own page. Shell-aware bits: with the shell present the
 * view's own theme toggle is SUPPRESSED (the topbar carries one — no
 * duplicate); bare (?nav=0) hides the Overview back button too.
 *
 * Reuse law (allure-parity): status icons/markers via TreeItemIcon +
 * SvgIcon/allureIcons islands; tree rows are TreeNodeRow; the detail is
 * ComposedResultDetail (one implementation, every mount). Ours beyond
 * parity: collapsible summary sections, hide-with-confirmation, the
 * transition quick filter, full-size dialog, external view.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NModal } from 'naive-ui'
import { api, storedKey } from '@/api/client'
import type {
  Defect,
  ListEnvelope,
  LiveEvent,
  ReportStatus,
  ResultItem,
  RunGlobalsSection,
  TestRunDetail,
  TestRunDetailEnvelope,
  TreeNode,
} from '@/api/types'
import { absTime, humanBytes, humanDuration, passRatePct, relTime } from '@/lib/format'
import { fromRsqlChains, isChip, quoteValue, toRsqlChains, unquoteValue } from '@/lib/rsql'
import TorFilter from '@/components/filter/TorFilter.vue'
import { awesomeStyleUrl } from '@/lib/reportStyles'
import { externalResultPath } from '@/lib/reportUrls'
import { safeHref } from '@/lib/safeUrl'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter, SvgIcon, allureIcons } from '@allurereport/web-components/core'
import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import MetadataSection from '@/components/report/MetadataSection.vue'
import ResultsTreeSidebar from '@/components/report/ResultsTreeSidebar.vue'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import RunGlobalsFold from '@/components/report/RunGlobalsFold.vue'
import RunSwitcher, { type SwitchRun } from '@/components/report/RunSwitcher.vue'
import SplitDivider from '@/components/report/SplitDivider.vue'
import TreeNodeRow from '@/components/report/TreeNodeRow.vue'
import StatusChip from '@/components/StatusChip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import MilestoneCombobox from '@/components/milestones/MilestoneCombobox.vue'
import DetailSheet from '@/components/DetailSheet.vue'
import ReportDetailBody from '@/components/report/ReportDetailBody.vue'
import ResourceState from '@/components/ResourceState.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import TorIcon from '@/components/TorIcon.vue'
import Breadcrumbs, { type CrumbSegment } from '@/components/nav/Breadcrumbs.vue'
import { projectLabel } from '@/lib/nav'
import { useSpaceNav } from '@/lib/spaceNav'
import { useProjectsStore } from '@/stores/projects'
import { useRunContextStore } from '@/stores/runContext'
import { useScrollFades } from '@/composables/useScrollFades'
import { useViewport } from '@/lib/viewport'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const toast = useToastStore()
const projectsStore = useProjectsStore()
const runContext = useRunContextStore()

const project = computed(() => (route.params.project as string) ?? '')
const testrunId = computed(() => (route.params.testrunId as string) ?? '')

// --- ITEM 6 (report-v3): the run context — the breadcrumb switcher ------------------------

/** ux-overhaul #7: the trail's project segment reads the project NAME
 *  (ONE implementation, lib/nav.ts projectLabel) — the id stays the
 *  pre-load fallback, never the resting label */
const projectName = computed(() => projectLabel(project.value, projectsStore.items))
const crumbSegments = computed<CrumbSegment[]>(() => [
  { label: 'Projects', to: { name: 'dashboard' }, icon: 'projects', title: 'All projects' },
  {
    label: projectName.value,
    to: { name: 'testruns', params: projectParams(project.value) },
    title: `Test runs of ${projectName.value}`,
    testid: 'report-crumb-project',
  },
])
/** hidden runs load only under the maintainer view (?show=hidden — the
 *  server role-gates it); the deep link from the runs table carries it. */
const showHidden = computed(() => (route.query.show as string) === 'hidden')
/** every run-scoped fetch on this view must carry the maintainer flag
 * when the route has it (?show=hidden): the server's visibility
 * boundary 404s hidden runs otherwise — only fetchRun forwarded it,
 * so opening a hidden run from the show-hidden list 404'd the tree,
 * the flat set, the report links and the search index (caught by the
 * journey suite's zero-failed-fetches guard). */
const showParams = computed(() => {
  const p: Record<string, string> = {}
  if (showHidden.value) p.show = 'hidden'
  return p
})

/** the app shell's presence (item 2): default ON; ?nav=0 renders bare
 *  (App.vue's derived embed mode). With the shell present the view's
 *  own ThemeToggle is suppressed (the topbar has one — never a
 *  duplicate); bare hides the Overview back button too. */
const shellPresent = computed(() => route.query.nav !== '0')

// --- boot: the run itself + its report status ---------------------------------

const run = ref<TestRunDetail | null>(null)
/** the run's globals section (add-run-artifacts): rides the SAME detail
 *  envelope under its own `globals` key, ABSENT for a run with no
 *  globals (the fold renders nothing; a clean run never sees a fold) */
const runGlobals = ref<RunGlobalsSection | null>(null)
const runLoading = ref(false)
/** BOOT failure: nothing is loaded for THIS run (route id ≠ any
 *  loaded run) → the shared resource state (fix-one-shell C2: a 404
 * renders "Test run not found" + the way back — retrying a missing
 * run is pointless; anything else keeps Retry). The error OBJECT is
 * captured so the state can derive its mode from the status. */
const runError = ref<unknown>(null)
/** REFRESH failure while a run for this route IS loaded (ux-overhaul
 *  blocker #2): the loaded report STAYS; this rides as the inline
 *  stale note above the data, never a tree-emptying error state. */
const runStale = ref('')
const report = ref<ReportStatus | null>(null)
let bseq = 0

async function fetchRun() {
  const mySeq = ++bseq
  runLoading.value = true
  runError.value = null
  runStale.value = ''
  try {
    const env = await api<TestRunDetailEnvelope>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}`,
      { params: showHidden.value ? { show: 'hidden' } : {} },
    )
    if (mySeq !== bseq) return
    // the shell's trail reads the SAME loaded detail (fix-one-shell
    // M4): the runContext store is id-keyed, so a stale detail never
    // renders under another run's URL
    runContext.setRun(env.data)
    // NO-FLICKER (3.2): a byte-identical run keeps the old identity —
    // no header re-render, no [run, results] watcher re-fan-out
    if (!sameRun(run.value, env.data)) run.value = env.data
    // the globals section follows the same law (identity-stable write:
    // an unchanged section never re-renders the fold)
    const nextGlobals = env.globals ?? null
    if (stableJson(runGlobals.value) !== stableJson(nextGlobals)) runGlobals.value = nextGlobals
  } catch (err) {
    if (mySeq !== bseq) return
    // blocker #2: a failed refresh keeps the loaded report (inline
    // stale note); the full-page error is reserved for a run this
    // route has NOTHING loaded for (boot, or a run switch whose new
    // run never landed — the old run must never show under the new id)
    if (run.value && run.value.id === testrunId.value) runStale.value = (err as Error).message
    else runError.value = err
  } finally {
    if (mySeq === bseq) runLoading.value = false
  }
  try {
    const env = await api<{ data: ReportStatus }>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/report`,
      { params: { ...showParams.value } },
    )
    if (mySeq !== bseq) return
    report.value = env.data
  } catch {
    /* status is chrome-only here (link-mode card below when mode=link) */
  }
}

const linkMode = computed(() => report.value?.mode === 'link')
const hasFailures = computed(() => {
  const c = run.value?.counters
  return !!c && (c.failed > 0 || c.broken > 0)
})

/** milestone assignment changed server-side (the combobox's write):
 *  the refetch carries the fresh assignment + its source back — a
 *  clear re-derives, so the server's answer is the truth to show */
function onMilestoneAssigned() {
  void fetchRun()
}

// --- the draggable split (add-report-refinements item 3; separator
//     unified add-report-ux-refinements item 1) -------------------------
// The shared SplitDivider carries the SEPARATOR (interaction + style,
// the --tor-split-* tokens); this view owns only the WIDTH MODEL: the
// left pane in px. Bounds (report-ux-refinements item 1.2, user-set):
// a LOWER min on BOTH panes (240 left / 280 detail) and a LEFT max of
// 560px (the 500–600 band); ←/→ move ±32px; the width persists
// per-user in localStorage. The default stays clamp(340px, 30% of the
// pane, 460px).
const SPLIT_MIN = 240
const SPLIT_STEP = 32
const SPLIT_MAX = 560
const SPLIT_KEY = 'tor.report.treeWidth'
const DETAIL_MIN = 280

const rpWidth = ref(window.innerWidth)
const splitMax = computed(() =>
  Math.max(SPLIT_MIN, Math.min(SPLIT_MAX, rpWidth.value - DETAIL_MIN)),
)
function clampSplit(w: number): number {
  return Math.round(Math.max(SPLIT_MIN, Math.min(splitMax.value, w)))
}
function splitDefault(): number {
  return Math.round(Math.min(460, Math.max(340, rpWidth.value * 0.3)))
}
function storedSplit(): number | null {
  try {
    const v = Number.parseFloat(localStorage.getItem(SPLIT_KEY) ?? '')
    return Number.isFinite(v) ? clampSplit(v) : null
  } catch {
    return null // storage unavailable (private mode) — the default stands
  }
}
const treeWidth = ref<number>(storedSplit() ?? splitDefault())
function persistSplit() {
  try {
    localStorage.setItem(SPLIT_KEY, String(treeWidth.value))
  } catch {
    /* no storage — the width still applies for this view */
}
}
function setTreeWidth(w: number, persist = true) {
  treeWidth.value = clampSplit(w)
  if (persist) persistSplit()
}

/** the grid: LEFT pane | the separator track | the detail (fills) —
 *  the ≤980px media query overrides the whole template (single column,
 *  divider hidden); the CSS var feeds only the two-column base rule. */
const rpColumns = computed(() => `${treeWidth.value}px var(--tor-split-track) minmax(0, 1fr)`)

const rpEl = ref<HTMLElement | null>(null)
/** SplitDivider events → this view's width model. A drag position is
 *  pane-relative (the rp element's left edge); persistence lands on
 *  RELEASE (dragend), never per move. */
function onSplitResize(clientX: number) {
  const left = rpEl.value?.getBoundingClientRect().left ?? 0
  setTreeWidth(clientX - left, false)
}
function onSplitKeyStep(delta: 1 | -1) {
  setTreeWidth(treeWidth.value + delta * SPLIT_STEP)
}
function onSplitBound(which: 'min' | 'max') {
  setTreeWidth(which === 'min' ? SPLIT_MIN : splitMax.value)
}
/** double-click resets to the default split (Allure's own gutter
 * reset) — and FORGETS the stored pick (fix round): persisting the
 * numeric default pinned one viewport's number forever; unwritten,
 * the default keeps following the pane */
function resetSplit() {
  treeWidth.value = splitDefault()
  try {
    localStorage.removeItem(SPLIT_KEY)
  } catch {
    /* no storage — the width still resets for this view */
  }
}
function onViewportResize() {
  // the window event is the first approximation (the no-op jsdom
  // polyfill never fires the observer); a real observer's pane-true
  // callback then refines it in the same frame, before paint
  rpWidth.value = window.innerWidth
  // re-clamp only (the stored pick survives for the big window again)
  if (treeWidth.value > splitMax.value) treeWidth.value = splitMax.value
}

// --- the flat results set (pager + search + summary derivations) ---------------

/** the browse set loads the run's attempts once (bounded); the pager's
 *  total is the server's honest page total, and deep runs beyond the cap
 *  surface an honest note. 500 covers real CI suites; 1000 = API max. */
const FLAT_PAGE = 500
const results = ref<ResultItem[]>([])
/** the testrun whose flat set `results` currently holds (the stale-set
 * guard for the run-scoped attachment prefetch — see fetchAttachments) */
const resultsRun = ref('')
const resultsTotal = ref(0)
const resultsLoading = ref(false)
/** a failed refresh KEEPS the loaded set (blocker #2): the flag rides
 *  the inline stale note; the flat list, the tab fan-out and the pager
 *  keep serving the last good rows */
const resultsStale = ref('')
let rseq = 0

/** NO-FLICKER LAW (report-ux-refinements item 3.2): unchanged data
 *  never rewrites reactive state — identity-stable writes mean no
 *  computed re-runs, no list rebuild, no watcher re-fire; scroll,
 *  selection and expanded state ride untouched elements. */
/** key-order-insensitive serialization (review fix): byte-level JSON
 *  drift — a proxy or reordered map re-serializing counters — must
 *  never read as a change; keys sort at every level */
function stableJson(v: unknown): string {
  if (v === null || typeof v !== 'object') return JSON.stringify(v)
  if (Array.isArray(v)) return '[' + v.map(stableJson).join(',') + ']'
  const rec = v as Record<string, unknown>
  return (
    '{' +
    Object.keys(rec)
      .sort()
      .map((k) => JSON.stringify(k) + ':' + stableJson(rec[k]))
      .join(',') +
    '}'
  )
}
function sameRun(a: TestRunDetail | null, b: TestRunDetail | null): boolean {
  return !!a && !!b && stableJson(a) === stableJson(b)
}
function sameResults(a: ResultItem[], b: ResultItem[]): boolean {
  if (a.length !== b.length) return false
  for (let i = 0; i < a.length; i++) {
    if (a[i] === b[i]) continue
    if (stableJson(a[i]) !== stableJson(b[i])) return false
  }
  return true
}

/** order-by (proposal: default = test run order). The tree is
 *  server-ordered; this drives the flat list + the prev/next pager.
 *  RUN ORDER = EXECUTION ORDER (ux-overhaul P1-9, the sort DATA BUG):
 *  `seq` is ingest order — the live watcher's upload batches land files
 *  out of execution order (demo run #20: test_cart_export_csv finished
 *  3rd, ingested 9th) — so the true source is `start` with `seq` as the
 *  tiebreak, exactly the vendored awesome report's orderedLatest
 *  (start asc, seq asc). The request sends BOTH keys. */
const ORDERS = [
  { value: 'start:asc', label: 'Run order' },
  { value: 'start:desc', label: 'Newest first' },
  { value: 'name:asc', label: 'Name A→Z' },
  { value: 'name:desc', label: 'Name Z→A' },
  { value: 'duration:desc', label: 'Slowest first' },
  { value: 'duration:asc', label: 'Fastest first' },
] as const
const orderKey = ref<string>('start:asc')
const orderLabel = computed(() => ORDERS.find((o) => o.value === orderKey.value)?.label ?? orderKey.value)

/** the wire params for the current order: run-order/newest-first chain
 *  the ingest-seq tiebreak after `start` (equal starts keep seq order —
 *  orderedLatest semantics, awesome parity) */
function orderParams(): (string | number)[] {
  return orderKey.value.startsWith('start:') ? [orderKey.value, 'seq:asc'] : [orderKey.value]
}

async function fetchResults() {
  const mySeq = ++rseq
  resultsLoading.value = true
  resultsStale.value = ''
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results`,
      {
        params: {
          limit: FLAT_PAGE,
          order: orderParams(),
          ...showParams.value,
          // the search's WIRE half rides the flat fetch: message FTS
          // + the picker's wire predicates — the flat page caps at 500
          // rows while a real run carries 802+ — the client set alone
          // would silently miss matches beyond the load
          ...(resultsWire.value ? { filter: resultsWire.value } : {}),
        },
      },
    )
    if (mySeq !== rseq) return
    // NO-FLICKER (3.2): an unchanged set keeps the array identity —
    // the tree and the flat list never rebuild on a no-op true-up
    if (!sameResults(results.value, env.data)) results.value = env.data
    resultsTotal.value = env.page?.total ?? env.data.length
    // the flat set is now HONESTLY this run's — the run-scoped tab data
    // (defects/attachments) is the [run, results] watcher's job (review
    // round: this used to fire attachments here AND in the watcher —
    // double the per-result fetches per settle)
    resultsRun.value = testrunId.value
  } catch (err) {
    if (mySeq !== rseq) return
    // blocker #2: a failed refresh of a set THIS run owns NEVER empties
    // the tree. The loaded set (and its resultsRun ownership) stays;
    // only the inline stale note records the failure. resultsRun is
    // left untouched too: the defects/attachments tab data keeps
    // matching the rows on screen. A set the PREVIOUS run owns (a run
    // switch whose results never landed) is dropped instead: the old
    // run's rows must never sit under the new run's URL.
    if (resultsRun.value !== testrunId.value) {
      if (results.value.length) results.value = []
      resultsTotal.value = 0
      resultsRun.value = ''
    }
    resultsStale.value = (err as Error).message
  } finally {
    if (mySeq === rseq) resultsLoading.value = false
  }
}

/** blocker #2's inline note: ONE strip for a failed run and/or results
 *  refresh, riding above the loaded report (never replacing it). A
 *  failed run refresh says "this report" (the whole surface is stale);
 *  a results-only failure narrows to "the results". */
const staleNote = computed(() => {
  const r = runStale.value
  const x = resultsStale.value
  if (!r && !x) return null
  return {
    subject: r ? 'this report' : 'the results',
    reason: r && x ? `${r}; results: ${x}` : (r || x),
  }
})
function retryRefresh() {
  void fetchRun()
  void fetchResults()
}

// --- the search index (labels for tag tokens — the SAME data the
//     vendored viewer's own search consumes; one fetch under the
//     awesome data mount, joined by result id) -----------------------------------

interface IndexEntry {
  labels: string
  fullName: string
}
const searchIndex = ref(new Map<string, IndexEntry>())
let iseq = 0

async function fetchSearchIndex() {
  const mySeq = ++iseq
  try {
    const env = await api<Array<{ id: string; labels?: string; fullName?: string }>>(
      // the synthesizer's contract path (golden-fetch-paths.json): the
      // widget files serve UNPREFIXED under the style mount — the
      // data/-prefixed form is the vendored app's own fetch shape and 404s
      `/testruns/${encodeURIComponent(testrunId.value)}/report/awesome/widgets/default/search-index.json`,
      { params: { ...showParams.value } },
    )
    if (mySeq !== iseq) return
    const map = new Map<string, IndexEntry>()
    for (const row of Array.isArray(env) ? env : []) {
      map.set(row.id, { labels: row.labels ?? '', fullName: row.fullName ?? '' })
    }
    searchIndex.value = map
  } catch {
    searchIndex.value = new Map() // search still works over names (list wire)
  }
}

// --- selection: the #<result-hash> law -----------------------------------------

const selected = ref<ResultItem | null>(null)
const selectedExtra = ref<ResultItem | null>(null) // fetch-by-id beyond the list
const selectLoading = ref(false)
const selectMissing = ref(false)
let sseq = 0

/** the #<result-hash> IS the selection. Read it from the ROUTE object
 *  (review fix 1): router.push/replace({hash}) never fires the window
 *  hashchange event (pushState semantics), and a route.hash watcher sees
 *  every hash change — SPA pushes, back/forward, and typed URLs alike. */
function hashRid(): string {
  const h = route.hash
  return h.startsWith('#') ? decodeURIComponent(h.slice(1)).trim() : ''
}

/** resolve a #rid: local hit first (the loaded set), else the one-row
 *  fetch (id== filter), else the honest missing state. */
async function resolveRid(rid: string) {
  const local = results.value.find((r) => r.id === rid) ?? null
  if (local) {
    selected.value = local
    selectedExtra.value = null
    selectMissing.value = false
    return
  }
  if (selectedExtra.value?.id === rid) {
    selected.value = selectedExtra.value
    return
  }
  const mySeq = ++sseq
  selectLoading.value = true
  selectMissing.value = false
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results`,
      { params: { filter: `id==${rid}`, limit: 1, ...showParams.value } },
    )
    if (mySeq !== sseq) return
    selectedExtra.value = env.data[0] ?? null
    selected.value = env.data[0] ?? null
    selectMissing.value = env.data.length === 0
  } catch {
    if (mySeq !== sseq) return
    selectMissing.value = true
  } finally {
    if (mySeq === sseq) selectLoading.value = false
  }
}

function onHashChange() {
  const rid = hashRid()
  if (!rid) {
    // invalidate any in-flight resolve BEFORE clearing: a close during
    // the id== fetch (B1A-02) must not resurrect the selection — the
    // hash is the truth, and the hash is gone. The loading flag drops
    // HERE too: resolveRid's finally only resets it when mySeq === sseq,
    // so without this a cleared-hash close leaves selectLoading true
    // forever and the sheet can never dismiss (the review's stuck-sheet
    // trap)
    sseq++
    selected.value = null
    selectedExtra.value = null
    selectMissing.value = false
    selectLoading.value = false
    return
  }
  if (selected.value?.id === rid) return
  void resolveRid(rid)
}

/** OPEN vs STEP — the back law (owner report 2026-11-09: "On a test
 *  detail the < back button does not work"; oracle: the vendored
 *  awesome dist): opening a test (tree row, search hit, failure-group
 *  drill-down) PUSHES — browser Back from a detail deselects and
 *  returns to the overview inside the report, never out of it. Rapid
 *  stepping (prev/next + arrows) REPLACES the selection entry so a
 *  walk never piles history entries — Back after ten arrows lands on
 *  the overview, not on selection nine. Dismissal ((< back), Overview,
 *  the close X) replaces too: it is a dismissal, not a navigation.
 *  Both keep the QUERY: vue-router re-derives query from the given
 *  location alone ({hash} drops ?nav=0/?show=hidden — the bare embed
 *  would spontaneously grow the app shell on select; a hidden-run
 *  deep link would lose its maintainer flag mid-session). */
function writeSelectionHash(hash: string, mode: 'push' | 'replace') {
  const to = { hash, query: { ...route.query } }
  void (mode === 'push' ? router.push(to) : router.replace(to))
}

function selectResult(r: ResultItem, mode: 'push' | 'replace' = 'push') {
  selected.value = r
  selectedExtra.value = null
  selectMissing.value = false
  writeSelectionHash(`#${encodeURIComponent(r.id)}`, mode)
}

function clearSelection() {
  selected.value = null
  selectedExtra.value = null
  selectMissing.value = false
  selectLoading.value = false
  writeSelectionHash('', 'replace')
}

// the ROUTE's hash drives selection (review fix 1): same-run pushes
// (history dots, same-run history rows) change route.hash without any
// hashchange event — this watcher is the one source of truth. The
// selected.id guard stops the echo of our own router.replace.
watch(
  () => route.hash,
  () => onHashChange(),
)

// ── THE SHEET POSTURE (fable Block 0 R3, §2.3/§2.4 the report row) ──
// Below the wide tier the right pane leaves the grid (R1's tree-only
// stopgap stays as the pane posture) and the selection — the #res_
// hash, the URL law — pushes the DETAIL SHEET: hardware Back pops the
// pushed hash and the sheet closes with zero new state. The sheet is
// open exactly when a result is selected; the OVERVIEW sheet (the
// Overview button at the non-wide tiers, §2.4: "the Overview is
// reached by the Overview button and is the sheet too") is VIEW
// state like the shell's More sheet — never URL state, no history
// entry.
const { compact, wide } = useViewport()
const overviewSheet = ref(false)
const sheetOpen = computed(
  () => !wide.value && (!!selected.value || selectLoading.value || selectMissing.value || overviewSheet.value),
)

/** a selection arriving under an open overview sheet takes the sheet
 *  over (the hash is the truth; the overview flag folds away) */
watch(selected, (s) => {
  if (s) overviewSheet.value = false
})

const sheetTitle = computed(() =>
  selected.value || selectLoading.value || selectMissing.value
    ? (selected.value?.name || selected.value?.stableKey || 'Test details')
    : 'Overview',
)

/** every close path (the sheet's Back, Escape, the backdrop tap)
 *  routes here: a selection clears via the URL law, the overview
 *  sheet just folds its flag */
function onSheetClose() {
  // selectLoading closes like a resolved selection (the review fix):
  // a sheet that opened for an in-flight deep link must dismiss even
  // though nothing resolved yet
  if (selected.value || selectMissing.value || selectLoading.value) {
    clearSelection()
    return
  }
  overviewSheet.value = false
}

/** the Overview button: at wide it IS the dismissal (the pane shows
 *  the overview); below wide there is no pane — the button opens the
 *  overview sheet instead */
function onOverviewButton() {
  if (!wide.value) {
    overviewSheet.value = true
    return
  }
  clearSelection()
}

// --- filters ---------------------------------------------------------------------

/** MULTI-STATUS FILTER (add-report-refinements item 10): the status
 *  row is a SET — Failed AND Broken compose. The state is a Set (every
 *  write re-canonicalizes to STATUS_KEYS order); Total IS the empty
 *  set (the last untoggle falls back to it; clicking Total clears the
 *  others). The old single sliding thumb was honest for one selection
 *  and dishonest for many — each button now carries its own on-state. */
type StatusKey = 'failed' | 'broken' | 'passed' | 'skipped'
const STATUS_KEYS: readonly StatusKey[] = ['failed', 'broken', 'passed', 'skipped']
const statusSet = ref(new Set<string>())
const statusActive = computed(() => statusSet.value.size > 0)

function toggleStatus(key: '' | StatusKey) {
  if (key === '') {
    statusSet.value = new Set() // Total excludes any selection — it clears
    return
  }
  const next = new Set(statusSet.value)
  if (next.has(key)) next.delete(key) // the last untoggle lands back on Total
  else next.add(key)
  statusSet.value = new Set(STATUS_KEYS.filter((k) => next.has(k)))
}

/** the wire constraint: ONE status per result, so the members OR —
 *  in= — never the ';' AND join (two statuses ANDed match zero rows).
 *  A single member stays on the bare == form. */
const statusRsql = computed(() => {
  const keys = STATUS_KEYS.filter((k) => statusSet.value.has(k))
  if (!keys.length) return ''
  return keys.length === 1 ? `status==${keys[0]}` : `status=in=(${keys.join(',')})`
})
const retryOnly = ref(false)
const flakyOnly = ref(false)
type TransitionKind = '' | 'new' | 'fixed' | 'regressed' | 'malfunctioned'
const transition = ref<TransitionKind>('')
const transitionMenuOpen = ref(false)
const tagMenuOpen = ref(false)
/** the tags/messages menu toggle: opening also ensures the failure
 *  census is loaded (the message suggestion lane reads it; the fetch
 *  is the Failures tab's own lazy read — it no-ops without failures,
 *  honoring the zero-failed-fetches law on route-less servers). */
function toggleTagMenu() {
  tagMenuOpen.value = !tagMenuOpen.value
  if (tagMenuOpen.value && !failureGroups.value.length && !failuresLoading.value && !failuresNotMounted.value)
    void fetchFailureGroups()
}

const TRANSITIONS: { value: Exclude<TransitionKind, ''>; label: string; icon: string; hint: string }[] = [
  { value: 'new', label: 'New', icon: allureIcons.lineAlertsNew, hint: 'First appearance of this case' },
  { value: 'fixed', label: 'Fixed', icon: allureIcons.lineAlertsFixed, hint: 'Passes now, failed or broken before' },
  { value: 'regressed', label: 'Regressed', icon: allureIcons.lineAlertsRegressed, hint: 'Failed now, passed or broken before' },
  { value: 'malfunctioned', label: 'Malfunctioned', icon: allureIcons.lineAlertsMalfunctioned, hint: 'Broken now, passed or failed before' },
]

/** the picker's wire-filterable predicates (everything except the
 *  client-side name/label dimensions): status, retry, flaky,
 *  duration… — the results grammar the server accepts on the tree
 *  and results endpoints. Serialized with the model's structure kept
 *  (OR-chains and parenthesized raw groups ride verbatim). */
const wireExtras = computed(() => {
  const chains = fromRsqlChains(resultsFilter.value)
    .map((chain) => chain.filter((t) => !isChip(t) || (t.key !== 'name' && !t.key.startsWith('label.') && t.key !== 'message')))
    .filter((chain) => chain.length)
  return toRsqlChains(chains)
})

/** the server-side half of the search model (the message FTS
 *  predicates + the picker's wire predicates): rides BOTH the tree
 *  filter and the flat page fetch — the wire resolution is beyond any
 *  client page cap. Words/tags stay client derivations (flat mode
 *  replaces the tree for those). */
const resultsWire = computed(() => [messageRsql.value, wireExtras.value].filter(Boolean).join(';'))

/** the server-side tree filter (RSQL over the results grammar): status
 *  + retry + flaky are wire-filterable; the search's wire half rides
 *  it too (the FTS dimension — same grammar); search words/transition
 *  stay client derivations over the flat set (flat mode replaces the
 *  tree). */
const treeFilter = computed(() =>
  [
    statusRsql.value,
    retryOnly.value ? 'retry==true' : '',
    flakyOnly.value ? 'flaky==true' : '',
    resultsWire.value,
  ]
    .filter(Boolean)
    .join(';'),
)

// --- search: THE unified filter, context run-results (fix-filter-round-2
// task 7 — the recorded resume point). TorFilter owns the bar; the
// words/tags/messages grammar maps onto the RSQL model: free WORDS →
// name~=, `key:value` TAGS → label.<kind>==, `message:` TERMS →
// message~= (server-side full-text: the wire filter carries it
// because the flat page caps at 500 rows while a real run carries 802
// results — only the server sees the full set). name/label stay
// client derivations; every other predicate rides the wire. The
// tree-search parity surface (status counts, transitions, the tag
// menu) is untouched.

const resultsFilter = ref('')
const MESSAGE_TOKEN = 'message:'

/** the free-typed grammar hook (TorFilter's rawGrammar): maps the
 *  typed text onto RSQL predicates BEFORE the commit — the tokens
 *  land as real, individually removable chips. */
function searchGrammar(text: string): string {
  const out: string[] = []
  const messages: string[] = []
  // quoted message phrases first: message:"some phrase" spans whitespace
  let rest = text.replace(/message:"([^"]*)"/g, (_m, phrase: string) => {
    const t = phrase.trim()
    if (t) messages.push(t)
    return ' '
  })
  for (const raw of rest.split(/\s+/)) {
    const t = raw.trim()
    if (!t) continue
    if (t.toLowerCase().startsWith(MESSAGE_TOKEN)) {
      const term = t.slice(MESSAGE_TOKEN.length)
      if (term) messages.push(term)
    } else if (/^[A-Za-z][A-Za-z0-9_-]*:[^:\s]+$/.test(t)) {
      const i = t.indexOf(':')
      out.push(`label.${t.slice(0, i).toLowerCase()}==${quoteValue(t.slice(i + 1))}`)
    } else {
      out.push(`name~=${quoteValue(t)}`)
    }
  }
  for (const m of messages) out.push(`message~=${quoteValue(m)}`)
  return out.join(';')
}

/** the token buckets derived FROM the RSQL model — the same three
 *  dimensions the old text grammar parsed, now chip-backed */
const searchTokens = computed(() => {
  const words: string[] = []
  const tags: string[] = []
  const messages: string[] = []
  for (const chain of fromRsqlChains(resultsFilter.value)) {
    for (const t of chain) {
      if (!isChip(t)) continue
      // tokens keep their typed case: the WIRE predicate and the chips
      // ride the original (the server FTS is case-insensitive); the
      // CLIENT pass lowercases at comparison (matchesSearch)
      if (t.key === 'name' && t.value) words.push(unquoteValue(t.value))
      else if (t.key.startsWith('label.') && t.value) tags.push(`${t.key.slice('label.'.length)}:${unquoteValue(t.value)}`)
      else if (t.key === 'message' && t.value) messages.push(unquoteValue(t.value))
    }
  }
  return { words, tags, messages }
})
/** case-insensitive membership against the lowercased token set
 *  (typed `env:Staging` matches the menu's `staging`) */
function tagActive(v: string): boolean {
  const needle = v.toLowerCase()
  return searchTokens.value.tags.some((x) => x.toLowerCase() === needle)
}
function messageActive(v: string): boolean {
  const needle = v.toLowerCase()
  return searchTokens.value.messages.some((x) => x.toLowerCase() === needle)
}
const searchActive = computed(
  () => !!(searchTokens.value.words.length || searchTokens.value.tags.length || searchTokens.value.messages.length),
)

/** RSQL-quoting for the wire filter (the grammar's quoted-string
 *  escapes: backslash and the quote itself). */
function rsqlQuote(term: string): string {
  return term.replace(/\\/g, '\\\\').replace(/'/g, "\\'")
}
/** the message tokens' server-side predicate: one `message~=` per
 *  token, ANDed — the tree filter and the flat fetch share it. */
const messageRsql = computed(() =>
  searchTokens.value.messages.map((m) => `message~='${rsqlQuote(m)}'`).join(';'),
)
/** message terms and chips quote-strip: a phrase carrying a double
 *  quote can never round-trip the token grammar, and FTS strips
 *  quotes from terms anyway. */
function chipPhrase(text: string): string {
  return text.replace(/"/g, '').trim()
}

/** the tag vocabulary (top label values from the search index — the
 *  Tags-in-the-bar affordance; typed tag: tokens work identically). */
const tagOptions = computed(() => {
  const counts = new Map<string, number>()
  for (const entry of searchIndex.value.values()) {
    for (const part of entry.labels.split(/\s+/)) {
      if (!part.includes(':')) continue
      counts.set(part, (counts.get(part) ?? 0) + 1)
    }
  }
  return [...counts.entries()]
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .slice(0, 14)
    .map(([value, n]) => ({ value, n }))
})

/** one predicate term lands in the model as a CHIP (individually
 *  removable, connector-aware); the bar re-renders from the RSQL */
function appendSearchTerm(pred: string) {
  const chains = fromRsqlChains(resultsFilter.value).map((c) => [...c])
  const term = fromRsqlChains(pred)[0]!
  if (chains.length) chains[chains.length - 1]!.push(...term)
  else chains.push([...term])
  resultsFilter.value = toRsqlChains(chains)
}

/** remove every chip matching a predicate filter (key + value) */
function removeSearchTerm(match: (key: string, value: string) => boolean) {
  const chains = fromRsqlChains(resultsFilter.value).map((c) => [...c])
  for (let ci = chains.length - 1; ci >= 0; ci--) {
    const chain = chains[ci]!
    for (let ti = chain.length - 1; ti >= 0; ti--) {
      const t = chain[ti]!
      if (isChip(t) && match(t.key, unquoteValue(t.value))) chain.splice(ti, 1)
    }
    if (!chain.length) chains.splice(ci, 1)
  }
  resultsFilter.value = toRsqlChains(chains)
}

/** a tag chip: `kind:value` → label.<kind>==<value>; an already-active
 *  tag toggles OFF (the menu's active state is the same read) */
function addTagChip(value: string) {
  tagMenuOpen.value = false
  const v = value.toLowerCase()
  if (tagActive(v)) {
    removeSearchTerm((key, val) => key.startsWith('label.') && `${key.slice('label.'.length)}:${val}` === v)
    return
  }
  const i = v.indexOf(':')
  appendSearchTerm(`label.${v.slice(0, i)}==${quoteValue(v.slice(i + 1))}`)
}
/** the suggestion menu's message lane: click-to-add a failure message
 *  as a chip (the failure census's first line — its terms match the
 *  full text server-side, word-prefix full-text). */
function addMessageChip(text: string) {
  tagMenuOpen.value = false
  const phrase = chipPhrase(text)
  if (!phrase) return
  if (!searchTokens.value.messages.includes(phrase)) appendSearchTerm(`message~=${quoteValue(phrase)}`)
}
/** ITEM 11: the detail's tag/label popup Filter lands here — the SAME
 *  chip path the tags-menu uses (the model's grammar is the single
 *  truth; the bar composes the chips). */

/** the message suggestion lane (add-message-search): the run's top
 *  failure messages from the failure census (already fetched for the
 *  Failures tab — no new endpoint), count-ordered, capped. */
const messageOptions = computed(() =>
  (Array.isArray(failureGroups.value) ? failureGroups.value : [])
    .filter((g) => g.message)
    .slice(0, 8)
    .map((g) => ({ value: chipPhrase(g.message), n: g.count })),
)

// --- per-case transitions (the Transition quick filter's derivation) --------------
// The wire has no per-result transition; the case history endpoint does
// (one bounded parallel fan-out over the CURRENT filtered set's distinct
// cases, capped; the cache rides the run, keyed by caseId).

const transitionMap = ref(new Map<string, 'new' | 'fixed' | 'regressed' | 'malfunctioned'>())
const transitionsLoading = ref(false)
const TRANSITION_CASE_CAP = 200
const HISTORY_FETCH = 4 // entries: this run's attempt(s) + the prior run's

async function ensureTransitions() {
  if (transition.value === '') return
  const cases = new Set(
    results.value.filter((r) => r.status === 'failed' || r.status === 'broken' || r.status === 'passed').map((r) => r.caseId),
  )
  const missing = [...cases].filter((c) => !transitionMap.value.has(c)).slice(0, TRANSITION_CASE_CAP)
  if (!missing.length) return
  transitionsLoading.value = true
  try {
    await Promise.all(
      missing.map(async (caseId) => {
        try {
          const env = await api<ListEnvelope<{ id: string; status: string; testrun?: { id: string } }>>(
            `/api/v1/projects/${encodeURIComponent(project.value)}/testcases/${encodeURIComponent(caseId)}/results`,
            { params: { limit: HISTORY_FETCH, order: 'created:desc' } },
          )
          // entries newest-first: this run's attempt(s), then the prior run
          const mine = env.data.filter((h) => h.testrun?.id === testrunId.value)
          const prior = env.data.find((h) => h.testrun?.id !== testrunId.value)
          let kind: 'new' | 'fixed' | 'regressed' | 'malfunctioned' | undefined
          if (!prior) kind = 'new'
          else {
            const cur = mine[0]?.status ?? ''
            const before = prior.status
            if (cur === 'passed' && (before === 'failed' || before === 'broken')) kind = 'fixed'
            else if (cur === 'failed' && (before === 'passed' || before === 'broken')) kind = 'regressed'
            else if (cur === 'broken' && (before === 'passed' || before === 'failed')) kind = 'malfunctioned'
          }
          if (kind) transitionMap.value.set(caseId, kind)
          else transitionMap.value.set(caseId, 'new') // no comparable prior state
        } catch {
          /* one case failing to answer never blocks the filter */
        }
      }),
    )
  } finally {
    transitionsLoading.value = false
  }
}

watch(transition, () => void ensureTransitions(), { immediate: false })

// --- the visible browse set + the pager -------------------------------------------

function matchesSearch(r: ResultItem): boolean {
  const { words, tags, messages } = searchTokens.value
  if (words.length) {
    const name = (r.name ?? '').toLowerCase()
    const full = (r.fullName ?? searchIndex.value.get(r.id)?.fullName ?? '').toLowerCase()
    for (const w of words) {
      const needle = w.toLowerCase()
      if (!name.includes(needle) && !full.includes(needle)) return false
    }
  }
  if (tags.length) {
    const labels = searchIndex.value.get(r.id)?.labels.toLowerCase() ?? ''
    for (const t of tags) {
      if (!labels.includes(t.toLowerCase())) return false
    }
  }
  // message tokens: the wire filter already resolved them server-side
  // (full-text over the whole run); this client pass is the idempotent
  // mirror over the loaded page — every phrase's terms appear in the
  // message text (case-insensitive), so a mid-refetch row set stays
  // honest and a wire-less fallback never over-shows.
  if (messages.length) {
    const msg = (r.message ?? '').toLowerCase()
    for (const m of messages) {
      const terms = m.toLowerCase().split(/\s+/).filter(Boolean)
      if (!terms.length || !terms.every((term) => msg.includes(term))) return false
    }
  }
  return true
}

const visibleList = computed(() => {
  let rows = results.value
  if (statusActive.value) rows = rows.filter((r) => statusSet.value.has(r.status))
  if (retryOnly.value) rows = rows.filter((r) => !!r.retryOf)
  if (flakyOnly.value) rows = rows.filter((r) => r.flaky)
  if (transition.value !== '') rows = rows.filter((r) => transitionMap.value.get(r.caseId) === transition.value)
  if (searchActive.value) rows = rows.filter(matchesSearch)
  return rows
})

/** ITEM 8 (report-v3): the flat list is PER-CASE — retries collapse to
 *  the LAST attempt (start-time rule, ties by ingest seq — the same
 *  truth the wire's is_latest maintains, re-derived client-side so a
 *  partially loaded page still orders honestly). One row per case:
 *  the latest attempt's status/duration/name, the retries COUNT from
 *  the loaded set (the number of attempts before it — the synthesizer's
 *  retriesCount semantics), and the FULL-ID subtitle. Filters read the
 *  ROW (the case's latest attempt): what you see is what filters — a
 *  status filter over cases never resurrects a superseded failure, and
 *  Retry means "cases with retries" (awesome's retryTests). */
interface FlatRow {
  result: ResultItem
  subtitle: string
  retries: number
}
const flatRows = computed<FlatRow[]>(() => {
  const byCase = new Map<string, ResultItem[]>()
  for (const r of results.value) {
    const list = byCase.get(r.caseId)
    if (list) list.push(r)
    else byCase.set(r.caseId, [r])
  }
  const rows: FlatRow[] = []
  for (const attempts of byCase.values()) {
    let last = attempts[0]!
    for (const r of attempts) {
      if (r.startMs > last.startMs || (r.startMs === last.startMs && r.seq > last.seq)) last = r
    }
    rows.push({ result: last, subtitle: last.fullName || last.stableKey, retries: attempts.length - 1 })
  }
  return rows
})

const visibleFlatRows = computed(() =>
  flatRows.value.filter(
    (row) =>
      (!statusActive.value || statusSet.value.has(row.result.status)) &&
      (!retryOnly.value || row.retries > 0) &&
      (!flakyOnly.value || row.result.flaky) &&
      (transition.value === '' || transitionMap.value.get(row.result.caseId) === transition.value) &&
      (!searchActive.value || matchesSearch(row.result)),
  ),
)

/** flat mode replaces the tree while a client-side filter is active
 *  (search / transition — the tree API cannot express them) or when the
 *  user PICKS Flat in the hierarchy dropdown (add-report-refinements
 *  item 9: "Flat must be selectable") — the dropdown itself stays
 *  mounted in flat-by-choice so switching back is one click. */
const flatChoice = ref('')

function onHierarchyChoice(v: string) {
  flatChoice.value = v === 'flat' ? 'flat' : ''
}

const flatMode = computed(() => searchActive.value || transition.value !== '' || flatChoice.value === 'flat')

const flatNodes = computed(() =>
  visibleFlatRows.value.map((row) => ({
    type: 'result' as const,
    key: row.result.id,
    name: row.result.name ?? row.result.fullName ?? row.result.stableKey,
    path: row.result.id,
    counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
    expandable: false,
    result: row.result,
    subtitle: row.subtitle,
    retries: row.retries,
  })),
)

const pagerContext = computed(() => {
  const sel = selected.value
  // guard: computeds can observe a mid-transition (non-array) moment —
  // the unhandled-rejection the full suite surfaced at teardown
  // ITEM 8: in flat mode the pager walks the COLLAPSED rows (the list
  // the reader sees — one per case); the tree surface keeps the attempt
  // set (its rows ARE attempts)
  const visibleFlat = Array.isArray(visibleFlatRows.value) ? visibleFlatRows.value.map((r) => r.result) : []
  const visible = Array.isArray(visibleList.value) ? visibleList.value : []
  const list = flatMode.value
    ? visibleFlat
    : visible.some((r) => r.id === sel?.id)
      ? visible
      : results.value
  const idx = sel ? list.findIndex((r) => r.id === sel.id) : -1
  return {
    list,
    index: idx,
    total: list.length,
    prev: idx > 0 ? list[idx - 1] : undefined,
    next: idx >= 0 && idx < list.length - 1 ? list[idx + 1] : undefined,
  }
})

function goNeighbor(dir: -1 | 1) {
  const { list, index } = pagerContext.value
  const target = list[index + dir]
  if (target) selectResult(target, 'replace') // stepping never piles entries
}

/** keyboard: ←/→ prev/next test (the report reader's hands stay home) */
function onPanelKeydown(e: KeyboardEvent) {
  if (!selected.value) return
  const t = e.target as HTMLElement | null
  // fields and the detail's TAB STRIP own their arrow keys (WAI-ARIA
  // tabs: ←/→ move between tabs) — the pager never fights them
  if (t?.closest('input, textarea, select, [contenteditable], [role="tab"], [role="tablist"]')) return
  if (e.key === 'ArrowLeft') goNeighbor(-1)
  else if (e.key === 'ArrowRight') goNeighbor(1)
}

// --- ITEM 2 (report-v3): the run-summary TABS — v2's collapsible
//     sections became a tab strip (Summary / Meta / Defects /
//     Attachments; the RESULT section is DROPPED: the header carries
//     verdict + lifecycle + finish reason, and its one unique payload —
//     the rendered run links — lives at the Summary tab's foot).
//     Anatomy = the L1 detail-tab vocabulary: allureIcons on every tab,
//     Counter islands (TrTabs parity). The choice is session-scoped per
//     project (the tree grouping's persistence law); Summary stays the
//     default for runs WITH results, and a resultless run opens on Meta
//     (the fresh-run law below — fix-meta-tab).
type PaneTab = 'summary' | 'meta' | 'failures' | 'defects' | 'attachments'
const PANE_TABS: { key: PaneTab; label: string; icon: string }[] = [
  { key: 'summary', label: 'Summary', icon: allureIcons.lineGeneralChecklist3 },
  // META (fix-meta-tab, the owner's word): the run's properties —
  // Allure's own name for the surface is "Metadata" (the awesome i18n
  // key ui.metadata); the tab reads Meta per the owner's ruling.
  { key: 'meta', label: 'Meta', icon: allureIcons.lineGeneralInfoCircle },
  // FAILURES-BY-REASON (add-analytics-foundations §4): the run's failed
  // results grouped by the message_key projection — representative
  // message, count, since, drill-down. Sits beside Defects: the same
  // triage story from the projection side (unconfirmed groups without
  // a defect yet). Degrades honestly when the read route is absent
  // (see fetchFailureGroups' contract note).
  { key: 'failures', label: 'Failures', icon: allureIcons.lineAlertsAlertCircle },
  { key: 'defects', label: 'Defects', icon: allureIcons.lineDevBug2 },
  { key: 'attachments', label: 'Attachments', icon: allureIcons.lineFilesFileAttachment2 },
]
const paneTabKey = () => `tor.report.paneTab:${project.value}`
function restorePaneTab(): PaneTab {
  try {
    const v = sessionStorage.getItem(paneTabKey())
    return PANE_TABS.some((t) => t.key === v) ? (v as PaneTab) : 'summary'
  } catch {
    return 'summary' // storage unavailable (private mode) — the default stands
  }
}
const paneTab = ref<PaneTab>(restorePaneTab())

/** THE FRESH-RUN META LAW (fix-meta-tab, the owner's report): a run
 *  with ZERO results opens its run-summary panel on Meta — the run
 *  already carries its executor/environment properties at upload
 *  start (the never-blank-mid-flight law), while Summary is a panel
 *  about results that do not exist yet ("No run totals yet." over an
 *  empty tree; the oracle has no answer either — awesome 404s a
 *  resultless run outright). The law OVERRIDES the session-persisted
 *  pick (a stale pick from an earlier run was exactly the owner's
 *  "I still dont see the info first"), but the auto-pick itself
 *  NEVER persists: an automatic default is not a preference, and a
 *  stored 'meta' would follow the viewer into the next run WITH
 *  results. Only a real interaction (click or arrow key) writes the
 *  session pick — `pickPaneTab` is the one writer. */
const paneTabUserPicked = ref(false)
/** the auto-pick is live: Meta was chosen by the law, the viewer has
 *  not touched the strip since, and the one-time return to Summary
 *  (the normal default) is still owed when results land */
const metaAutoPicked = ref(false)
watch(paneTab, (v) => {
  if (!paneTabUserPicked.value) return // the law's own moves never persist
  try {
    sessionStorage.setItem(paneTabKey(), v)
  } catch {
    /* no storage — the pick still applies for this view */
  }
})
/** the user's explicit choice (click or arrow key): sovereign from
 *  here on, and the one writer of the session pick */
function pickPaneTab(key: PaneTab) {
  paneTabUserPicked.value = true
  metaAutoPicked.value = false
  paneTab.value = key
}

/** the law's evaluation — on the run detail landing (boot, run
 *  switch, live refresh): zero results → Meta (once per run visit);
 *  results arriving on an auto-picked Meta → the one-time return to
 *  Summary, cancelled the moment the viewer interacts with the strip */
watch(
  () => [run.value?.id, run.value?.counters?.total ?? 0] as const,
  ([id, total]) => {
    if (!id) return
    if (total === 0 && !paneTabUserPicked.value && !metaAutoPicked.value) {
      metaAutoPicked.value = true
      paneTab.value = 'meta'
    } else if (total > 0 && metaAutoPicked.value && !paneTabUserPicked.value) {
      // the normal default returns — exactly once, never against a
      // viewer who has touched the strip since the auto-pick
      metaAutoPicked.value = false
      paneTab.value = 'summary'
    }
  },
)

/** THE SUMMARY FOLD (Block 0 R3, §2.4 the report row): at compact the
 *  run-summary panel folds under the tab strip — COLLAPSED BY DEFAULT
 *  so the tree (the report's core) takes the pane's height. Pure view
 *  state; the CSS owns the instant default (`.rp-pane-panel` hides at
 *  ≤640 unless `.fold-open`) so the first compact paint is already
 *  folded — no pre-mount flash of the wide posture. Picking a tab
 *  opens the fold (the strip stays the switcher); the strip's chevron
 *  is the honest disclosure (aria-expanded + aria-controls). */
const summaryFold = ref(false)
function onPaneTabClick(key: PaneTab) {
  pickPaneTab(key)
  if (compact.value) summaryFold.value = true
}

/** WAI-ARIA tabs, the full pattern (review round): ROVING tabindex
 *  (0 on the selected tab, -1 on the rest) + ←/→/Home/End — selection
 *  follows focus (automatic activation, the ARIA Authoring Practices
 *  guidance for short strips). The buttons keep native Enter/Space.
 *  Real ids + aria-labelledby link strip and panel. */
const paneTabsEl = ref<HTMLElement | null>(null)
/** M5 (fix-one-shell): the strip's overflow affordance — the C3
 *  edge-fade pattern (a passive scroll listener + ResizeObserver key
 *  `data-scroll`; the CSS masks fade the edge(s) that hold more tabs,
 *  so "A…" never clips with no sign more exists). Shared logic with
 *  the defect detail's tab strip: composables/useScrollFades. */
const paneTabsFade = useScrollFades(paneTabsEl)
function onPaneTabsKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  e.preventDefault()
  const idx = PANE_TABS.findIndex((t) => t.key === paneTab.value)
  const move = (n: number) => (n + PANE_TABS.length) % PANE_TABS.length
  const next =
    e.key === 'ArrowLeft'
      ? move(idx - 1)
      : e.key === 'ArrowRight'
        ? move(idx + 1)
        : e.key === 'Home'
          ? 0
          : PANE_TABS.length - 1
  if (next === idx) return
  pickPaneTab(PANE_TABS[next]!.key)
  void nextTick(() => paneTabsEl.value?.querySelector<HTMLButtonElement>(`#pane-tab-${paneTab.value}`)?.focus())
}

/** the tab badges (TrTabs parity — Counter islands; hidden when 0):
 *  Summary = the run's result total, Meta = properties, Failures =
 *  failure groups, Defects / Attachments = their row counts. */
function paneTabCount(key: PaneTab): number {
  switch (key) {
    case 'summary':
      return counters.value?.total ?? 0
    case 'meta':
      return propRows.value.env.length + propRows.value.rest.length
    case 'failures':
      return failureGroups.value.length
    case 'defects':
      return defectsRows.value.length
    case 'attachments':
      return attachmentsRows.value.length
  }
}

const counters = computed(() => run.value?.counters ?? null)
/** THE pass rate (shared passRatePct): passed/total — one definition,
 *  the dashboard column and this summary agree (81% vs 75% is gone) */
const passRate = computed(() => {
  const c = counters.value
  return c ? passRatePct(c) : null
})

const propRows = computed(() => {
  const props = run.value?.properties ?? {}
  const entries = Object.entries(props).sort(([a], [b]) => a.localeCompare(b))
  const env = entries.filter(([k]) => k.startsWith('env.') || k.startsWith('environment.'))
  const rest = entries.filter(([k]) => !k.startsWith('env.') && !k.startsWith('environment.'))
  return { env, rest }
})

/** the Meta tab's rows (fix-meta-tab): MetadataSection's `name →
 *  values` shape over the run's properties — env.* first with the
 *  prefix stripped (the v2 display rule), the rest raw-keyed */
const metaRows = computed(() => {
  const strip = (k: string) => k.replace(/^env\.|^environment\./, '')
  const row = (k: string) => ({ name: strip(k), values: [run.value?.properties?.[k] ?? ''] })
  return [...propRows.value.env, ...propRows.value.rest].map(([k]) => row(k))
})

// the executor's build identity (add-run-identity-labels): build.order
// is the CI run number testo watch captures (GITHUB_RUN_NUMBER,
// BUILD_NUMBER, CI_JOB_ID) — the run's sequence identity. Surfaced as a
// header chip (the Meta tab lists it as a property row either way).
const buildOrder = computed(() => {
  const v = run.value?.properties?.['build.order']
  return v && v.trim() !== '' ? v.trim() : null
})
// build.url is INGESTED executor data (whatever the CI published) —
// the chip's anchor binds it through safeHref; an unsafe scheme
// (javascript:, data:) never reaches an href and the chip falls back
// to the plain span (fix round; adversarial test in testRunReport.spec)
const buildUrl = computed(() => {
  const v = run.value?.properties?.['build.url']
  return v && v.trim() !== '' ? v.trim() : null
})

// THIS RUN's defects (fix-defects-surfaces task 3): ONE server-side
// fetch over the testrun==<id> filter — the same ?filter= machinery
// the registry's structured filter speaks. The retired per-case
// fan-out over-reported (defects of the run's failing CASES,
// including defects that never occurred in this run); the filter is
// the honest shape: defects with occurrences in THIS run, every
// state, newest first.
// OWNERSHIP + GUARDS (review round, kept from the fan-out): the
// [run, results] watcher below is the ONE caller — fetchResults/
// refreshLive never call it. The dseq guard makes a late stale
// response harmless, and the early-return paths CLEAR the rows: a
// live run losing its last failure must drop its stale defect rows
// and the tab's count badge with them.
const defectsRows = ref<Defect[]>([])
const defectsLoading = ref(false)
let dseq = 0
const DEFECT_FETCH_CAP = 60
const DEFECT_ROWS_SHOWN = 12
const ATTACHMENT_RESULT_CAP = 30

async function fetchDefects() {
  const mySeq = ++dseq
  // no failures to triage, or the flat set still belongs to the
  // PREVIOUS run (the same stale-set law as fetchAttachments — an
  // occurrence cannot exist in a run without a failure). The
  // early-return paths CLEAR rows + loading: they are the CURRENT
  // owner — a superseded in-flight call's finally is seq-guarded out
  // (a stuck "Loading defects…" was the review round's catch)
  if (!hasFailures.value || resultsRun.value !== testrunId.value) {
    defectsRows.value = []
    defectsLoading.value = false
    return
  }
  defectsLoading.value = true
  try {
    const res = await api<ListEnvelope<Defect>>(`/api/v1/projects/${encodeURIComponent(project.value)}/defects`, {
      params: { filter: `testrun==${testrunId.value}`, state: 'all', limit: DEFECT_FETCH_CAP },
    })
    if (mySeq !== dseq) return // a newer call owns the rows
    defectsRows.value = [...res.data].sort((a, b) => b.updatedAt - a.updatedAt)
  } catch {
    if (mySeq === dseq) defectsRows.value = [] // the tab degrades to the honest empty state
  } finally {
    if (mySeq === dseq) defectsLoading.value = false
  }
}

// ── failures-by-reason over the projection (§4: the Failures tab) ─────────
//
// CONTRACT NOTE (flagged for the D0/server lane): message_key IS
// stamped at ingest (internal/ingest/service.go → test_results.
// message_key, committed in §1) but NO read path exists yet — neither
// an RSQL field nor a grouping endpoint. This fetcher speaks the shape
// the read route will serve, mirroring the milestones wave-1 pattern
// (components/milestones/api.ts): 404 degrades to the honest
// not-mounted state and the tab lights up unchanged once the route
// lands. Expected route:
//
//   GET /api/v1/projects/{p}/testruns/{testRun}/failure-groups
//        ?limit=50            (bounded; ordered by count desc)
//   → {data: FailureReasonGroup[]}
//
//   FailureReasonGroup = {
//     messageKey: string      // the projection identity (status + first
//                             // normalized message line — sha256)
//     status: 'failed'|'broken'  // the identity carries the status
//     message: string         // representative first line (raw, this
//                             // run's newest occurrence)
//     count: number           // failing results in THIS run sharing the key
//     since: number           // epoch ms: first occurrence PROJECT-WIDE
//     sinceRun?: string       // the run id of that first occurrence
//     defectId?: string       // the match-time defect snapshot (known)
//     resultIds: string[]     // this run's results in the group (bounded
//   }                         // ≤20, count-desc; the drill-down set)
interface FailureReasonGroup {
  messageKey: string
  status: 'failed' | 'broken'
  message: string
  count: number
  since: number
  sinceRun?: string
  defectId?: string
  resultIds: string[]
}
const failureGroups = ref<FailureReasonGroup[]>([])
const failuresLoading = ref(false)
const failuresError = ref('')
/** 404 from the read route: the not-mounted honest state (never an
 *  error banner — the projection data exists, the HTTP surface does
 *  not, and that is a server-lane fact, not a runtime failure) */
const failuresNotMounted = ref(false)
let fgseq = 0
const FAILURE_GROUP_CAP = 20

async function fetchFailureGroups() {
  const mySeq = ++fgseq
  // same ownership law as fetchDefects: no failures or a flat set from
  // the PREVIOUS run clears rows + loading as the CURRENT owner
  if (!hasFailures.value || resultsRun.value !== testrunId.value) {
    failureGroups.value = []
    failuresLoading.value = false
    return
  }
  failuresLoading.value = true
  failuresNotMounted.value = false
  failuresError.value = ''
  try {
    const env = await api<{ data?: FailureReasonGroup[] }>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/failure-groups`,
      { params: { limit: 50 } },
    )
    if (mySeq !== fgseq) return // a newer call owns the rows
    failureGroups.value = env.data ?? []
  } catch (err) {
    if (mySeq !== fgseq) return
    const e = err as { status?: number; message?: string }
    if (e?.status === 404) {
      failuresNotMounted.value = true
      failureGroups.value = []
    } else {
      failuresError.value = e?.message ?? 'Failure groups did not load'
    }
  } finally {
    if (mySeq === fgseq) failuresLoading.value = false
  }
}

/** LAZY FETCH (fix round): the failure-groups read route does not
 *  exist on every server yet (the contract note above) — the eager
 *  fan-out meant one GUARANTEED 404 per run-with-failures view, even
 *  when the tab was never opened (tripping the journey suite's
 *  zero-failed-fetches law against route-less servers). The fetch now
 *  fires on FIRST tab activation — ComposedResultDetail's heavy-tab
 *  pattern — and the [run, results] watcher only follows once opened
 *  (a session-restored 'failures' tab counts as opened: immediate).
 *  The count badge honestly stays hidden until then: the group count
 *  is unknown until the endpoint answers. */
const failuresOpened = ref(false)
watch(
  paneTab,
  (t) => {
    if (t === 'failures' && !failuresOpened.value) {
      failuresOpened.value = true
      void fetchFailureGroups()
    }
  },
  { immediate: true },
)

/** the drill-down: open the group's representative result in the
 *  detail pane (resolveRid reaches beyond the loaded page through the
 *  id== fetch; the hash write makes it a shareable deep link and the
 *  route.hash watcher's echo guard stops the double resolve). An OPEN,
 *  so it pushes (back law: Back returns to the unselected report) and
 *  keeps the query like every selection write. */
function openFailureGroup(g: FailureReasonGroup) {
  const rid = g.resultIds[0]
  if (!rid) return
  void resolveRid(rid)
  writeSelectionHash(`#${encodeURIComponent(rid)}`, 'push')
}

// attachments across this run's failing results (the triage surfaces:
// the failure screenshot lives here)
interface RunAttachment {
  name: string
  mime: string
  size: number
  missed: boolean
  url: string
  resultId: string
  resultName: string
}
const attachmentsRows = ref<RunAttachment[]>([])
const attachmentsLoading = ref(false)
let aseq = 0

async function fetchAttachments() {
  const mySeq = ++aseq
  // no failing results, or the flat set still belongs to the PREVIOUS
  // run — both clear honestly (a live run losing its last failure must
  // not keep stale attachment rows), loading included (same ownership
  // law as fetchDefects)
  if (!hasFailures.value || resultsRun.value !== testrunId.value) {
    attachmentsRows.value = []
    attachmentsLoading.value = false
    return
  }
  const failing = results.value.filter((r) => r.status === 'failed' || r.status === 'broken').slice(0, ATTACHMENT_RESULT_CAP)
  if (!failing.length) {
    if (mySeq === aseq) {
      attachmentsRows.value = []
      attachmentsLoading.value = false
    }
    return
  }
  attachmentsLoading.value = true
  try {
    const lists = await Promise.all(
      failing.map((r) =>
        api<{ data: Array<{ name: string; mime: string; size: number; missed: boolean; url: string }> }>(
          `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/results/${encodeURIComponent(r.id)}/attachments`,
        ).catch(() => ({ data: [] })),
      ),
    )
    if (mySeq !== aseq) return // a newer call owns the rows
    const rows: RunAttachment[] = []
    failing.forEach((r, i) => {
      for (const a of lists[i]?.data ?? []) {
        rows.push({ ...a, resultId: r.id, resultName: r.name ?? r.stableKey })
      }
    })
    attachmentsRows.value = rows
  } finally {
    if (mySeq === aseq) attachmentsLoading.value = false
  }
}

/** links (Result section): the rendered report links (commit/ticket/log
 *  templates + the run's own declared links). */
const resultLinks = computed(() => (report.value?.links ?? []).slice(0, 8))

// --- hide / unhide (3-dot menu; ALWAYS a confirmation) ------------------------------

const hideConfirm = ref(false)
const hideBusy = ref(false)

async function confirmHide() {
  if (!run.value || hideBusy.value) return
  hideBusy.value = true
  try {
    if (run.value.hidden) {
      await api(`/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/unhide`, {
        method: 'POST',
        body: { reason: 'unhidden from the report' },
      })
      toast.success('Run unhidden')
      hideConfirm.value = false
      await fetchRun()
    } else {
      await api(`/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/hide`, {
        method: 'POST',
        body: { reason: 'hidden from the report' },
      })
      toast.success('Run hidden: counters re-derived everywhere')
      hideConfirm.value = false
      // ITEM 7: a hidden run has nothing live to watch — drop the SSE
      // consumer + any pending settle BEFORE navigating (a racing settle
      // would refetch the now-hidden run and 404; the journey's
      // zero-failed-fetches guard caught exactly this race)
      liveUnsub?.()
      liveUnsub = null
      if (liveTimer) {
        clearTimeout(liveTimer)
        liveTimer = null
      }
      liveSeq++
      // review fix 3: land on the TEST RUNS LIST, never the hidden run's
      // own detail (?show=hidden is maintainer-gated — a non-maintainer
      // would 404), and REPLACE so Back cannot return to a hidden report
      await router.replace({ name: 'testruns', params: projectParams(project.value) })
    }
  } catch (err) {
    toast.error((err as Error).message || 'the action failed')
  } finally {
    hideBusy.value = false
  }
}

// --- ITEM 6 (report-v3): the run context — the breadcrumb switcher ------------------------

/** switching runs is ONE route navigation (same route, new params): the
 * boot watcher re-boots everything and clears the selection — the old
 * #rid belongs to the old run. The query (show=hidden, nav=0) rides
 * along EXPLICITLY (vue-router does not inherit it — a bare mount
 * that lost nav=0 on a switch lost its only trail, fix-one-shell M4);
 * the new URL drops the old hash, which is exactly the reset we want. */
function switchRun(r: SwitchRun) {
  if (r.id === testrunId.value) return
  void router.push({
    name: 'testrun-report',
    params: { ...projectParams(project.value), testrunId: r.id },
    query: { ...route.query },
  })
}

// --- the 3-dot menu -------------------------------------------------------------------

/** MENU ITEMS (P1-6): real buttons in the rp-pop vocabulary (the same
 *  menu the tags/transition/sort controls use) — NDropdown's portal
 *  was keyboard-dead: no arrow traversal, no close-on-Escape, no
 *  focus return. The items are buttons, so Tab/Enter come free; the
 *  roving handler below adds the WAI-ARIA menu arrows. */
interface MenuItem {
  key: 'awesome' | 'reporturl' | 'fullsize' | 'external' | 'hide'
  label: string
  disabled?: boolean
  danger?: boolean
}
const menuItems = computed<MenuItem[]>(() => [
  { key: 'awesome', label: 'Open in Allure' },
  // B0-19 (R3): at compact the headrow's External report chip yields
  // its room (back · Overview · ⋮ is all 390 fits) — the chip's target
  // (the executor's own report) moves into the menu; the Full size
  // item reduces away (§2.4: the sheet is already full)
  ...(compact.value && report.value?.mode === 'embedded'
    ? [{ key: 'reporturl' as const, label: 'External report', disabled: !safeHref(report.value?.url) }]
    : []),
  ...(compact.value ? [] : [{ key: 'fullsize' as const, label: 'Full size', disabled: !selected.value }]),
  { key: 'external', label: 'Open external', disabled: !selected.value },
  { key: 'hide', label: run.value?.hidden ? 'Unhide run' : 'Hide run…', danger: !run.value?.hidden },
])
const menuOpen = ref(false)
const menuBtn = ref<HTMLButtonElement | null>(null)
const menuEl = ref<HTMLElement | null>(null)

/** WAI-ARIA: opening with ↓ lands on the first item, ↑ on the last */
function openMenu(from: 'first' | 'last') {
  menuOpen.value = true
  void nextTick(() => {
    const items = menuEl.value?.querySelectorAll<HTMLButtonElement>('.rp-menu-item:not([disabled])')
    if (!items?.length) return
    ;(from === 'first' ? items[0] : items[items.length - 1])!.focus()
  })
}

function onMenu(key: string | number) {
  menuOpen.value = false
  void nextTick(() => menuBtn.value?.focus())
  if (key === 'awesome') window.open(awesomeHref.value, '_blank', 'noopener')
  else if (key === 'reporturl') {
    // B0-19: the compact menu carries the chip's target (the
    // executor's own report) once the chip yields its room
    const href = safeHref(report.value?.url)
    if (href) window.open(href, '_blank', 'noopener')
  }
  else if (key === 'fullsize' && selected.value) fullSize.value = true
  else if (key === 'external' && selected.value) void router.push({ path: externalHref.value })
  else if (key === 'hide') hideConfirm.value = true
}

/** WAI-ARIA menu keys: ↑/↓ roam the items, Home/End jump, Escape closes
 *  and returns focus to the trigger; Enter/Space click natively. */
function onMenuKeydown(e: KeyboardEvent) {
  const menu = e.currentTarget as HTMLElement | null
  const items = menu ? Array.from(menu.querySelectorAll<HTMLButtonElement>('.rp-menu-item:not([disabled])')) : []
  const idx = items.indexOf(document.activeElement as HTMLButtonElement)
  const move = (to: number) => {
    e.preventDefault()
    items[Math.max(0, Math.min(items.length - 1, to))]?.focus()
  }
  if (e.key === 'ArrowDown') move(idx < 0 ? 0 : idx + 1)
  else if (e.key === 'ArrowUp') move(idx < 0 ? items.length - 1 : idx - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(items.length - 1)
  else if (e.key === 'Escape') {
    e.preventDefault()
    menuOpen.value = false
    menuBtn.value?.focus()
  }
}

// --- beyond-Allure views ----------------------------------------------------------------

const fullSize = ref(false)
const awesomeHref = computed(() => awesomeStyleUrl(testrunId.value))
const externalHref = computed(() =>
  selected.value ? externalResultPath(project.value, testrunId.value, selected.value.id, projectParams(project.value).spaceId) : '',
)

// --- ITEM 7 (report-v3): LIVE ORDERING — SSE true-up -----------------------------
// As results land in a live run (batch.ingested — the coalesced wire's
// one frame per committed batch) or its counters move
// (testrun.progress), the report true-scales up: run counters +
// verdict, the flat set (re-fetched IN THE ACTIVE ORDER), defects, and
// the tree (the sidebar's refresh re-reads every open level — the
// re-sort happens in the active order, so rows slide, never yank).
// Debounced (a burst of uploads is ONE true-up) and seq-guarded; the
// store's resume advisory (reconnect / polling fallback) rides the same
// path. One consumer on the shared connection (the store owns it).
// Declared BEFORE the boot watcher: that watcher is immediate — it
// subscribes during setup, so the state it touches must already exist.
const live = useLiveStore()
const treeRef = ref<{ refresh: () => Promise<void> } | null>(null)
let liveUnsub: (() => void) | null = null
let liveTimer: ReturnType<typeof setTimeout> | null = null
let liveSeq = 0
const LIVE_SETTLE_MS = 1200

function scheduleLiveRefresh() {
  if (liveTimer) return
  liveTimer = setTimeout(() => {
    liveTimer = null
    void refreshLive()
  }, LIVE_SETTLE_MS)
}

async function refreshLive() {
  const mySeq = ++liveSeq
  // defects/attachments ride the [run, results] watcher (their owner —
  // review round: calling fetchDefects here AND letting the watcher
  // re-fire on run/results writes doubled the fan-out per settle)
  await Promise.all([fetchRun(), fetchResults()])
  if (mySeq !== liveSeq) return // a newer settle owns the state
  await treeRef.value?.refresh()
}

function onLiveEvent(ev: LiveEvent) {
  if (ev.event === 'batch.ingested' || ev.event === 'testrun.progress') scheduleLiveRefresh()
}

// --- ITEM 3 (add-report-ux-refinements): BACKGROUND LOADING -------------
// Root cause (the user's flicker): the store's 3s polling fallback and
// every reconnect fired onResume → scheduleLiveRefresh → a FULL
// refetch → wholesale list replacement — even for FINISHED runs whose
// data never moves. Fix: finished runs never heavy-refetch on
// transport ticks; a CHEAP summary-projection compare (one light
// detail fetch: status/counters/resultSeq — the wire's updatedAt
// equivalents; the dedicated meta endpoint is the noted server-side
// follow-up) gates the heavy true-up, on a 30–60s cadence AND on tab
// re-focus. LIVE runs are unchanged: SSE arrivals still refresh.
const FINISHED_CHECK_MS = 45_000 // the 30–60s band
let lastFinishedCheckAt = 0
let cheapSeq = 0
let cheapInFlight = false
let finishedTimer: ReturnType<typeof setInterval> | null = null

function isFinishedRun(): boolean {
  return !!run.value && run.value.lifecycle !== 'live'
}

/** the summary projection: the fields whose movement means the heavy
 *  report state is stale (a dedicated meta endpoint is the follow-up;
 *  this rides the existing detail endpoint today). The globals section
 *  rides in (add-run-artifacts): a crash capture landing on a finished
 *  run must true-up the fold, so counts + row identities project too */
function globalsProjection(g: RunGlobalsSection | null | undefined): string {
  if (!g) return ''
  return stableJson([
    g.counts,
    (g.artifacts ?? []).map((a) => [a.id, a.kind, a.name, a.size, a.hash, a.pending, a.missed, a.truncated]),
  ])
}
function summaryProjection(r: TestRunDetail): string {
  return stableJson([
    r.lifecycle,
    r.verdict,
    r.finishReason,
    r.hidden ?? false,
    r.purge ?? false,
    r.resultSeq,
    r.startedAt,
    r.endedAt,
    r.finishedAt,
    r.counters,
  ])
}

/** cheap-check first: ONE light fetch + projection compare; only a
 *  real change escalates to the heavy refetch (which carries its own
 *  no-flicker guards). `force` bypasses the cadence (tab re-focus). */
async function cheapBackgroundCheck(force = false) {
  if (!isFinishedRun()) return
  // hidden tab: no background checks at all (review fix) — this gates
  // EVERY non-forced path (the cadence interval AND the live store's
  // resume advisories); the visible-again handler force-checks
  if (!force && document.visibilityState === 'hidden') return
  const now = Date.now()
  if (!force && now - lastFinishedCheckAt < FINISHED_CHECK_MS) return
  if (cheapInFlight) return
  cheapInFlight = true
  lastFinishedCheckAt = now
  const mySeq = ++cheapSeq
  try {
    const env = await api<TestRunDetailEnvelope>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}`,
      { params: showHidden.value ? { show: 'hidden' } : {} },
    )
    if (mySeq !== cheapSeq) return
    const runChanged = summaryProjection(env.data) !== summaryProjection(run.value!)
    const globalsChanged = globalsProjection(env.globals) !== globalsProjection(runGlobals.value)
    if (!runChanged && !globalsChanged) return // unchanged: nothing rebuilds
    // the identity law: the run row is rewritten only when IT changed
    // (a globals-only change rides refreshLive -> fetchRun's stable
    // write, never an unconditional replace here)
    if (runChanged) run.value = env.data
    void refreshLive()
  } catch {
    /* a failed check is noise — the next tick retries */
  } finally {
    cheapInFlight = false
  }
}

/** the finished-run cadence timer: ticks the cheap check every 45s
 *  while the loaded run is finished (healthy SSE fires no periodic
 *  advisories, so the view owns its cadence); live runs need none. */
function syncFinishedTimer() {
  const want = isFinishedRun()
  if (want && !finishedTimer) {
    finishedTimer = setInterval(() => void cheapBackgroundCheck(), FINISHED_CHECK_MS)
  } else if (!want && finishedTimer) {
    clearInterval(finishedTimer)
    finishedTimer = null
  }
}
watch(
  () => run.value?.lifecycle,
  () => syncFinishedTimer(),
)

/** tab re-focus checks immediately (the user's "on tab in view again")
 *  — one light fetch, bypassing the cadence */
function onVisibilityChange() {
  if (document.visibilityState === 'visible') void cheapBackgroundCheck(true)
}

/** the store's resume advisory, gated (item 3.4): the 3s polling
 *  fallback no longer drives FULL refetches for finished runs — the
 *  cheap check (throttled to the finished cadence) answers first.
 *  Boot is exempt: run not yet loaded means the boot fetches own it. */
function onLiveResume() {
  if (!run.value) return
  if (isFinishedRun()) {
    void cheapBackgroundCheck()
    return
  }
  scheduleLiveRefresh() // live runs: true-up as before
}

function subscribeLive() {
  liveUnsub?.()
  // a pending settle belongs to the PREVIOUS run's scope — drop it with
  // the old consumer (a run switch mid-debounce would refetch the stale
  // run; harmless with the seq guard, but the fetches are pure noise)
  if (liveTimer) {
    clearTimeout(liveTimer)
    liveTimer = null
  }
  liveUnsub = live.subscribe(
    {
      topics: [`testrun.${testrunId.value}`],
      onEvent: onLiveEvent,
      onResume: onLiveResume, // reconnect/polling-fallback/resume: gated (item 3)
    },
    { apiKey: () => storedKey() },
  )
}

// --- lifecycle: boot everything, reset on run change -------------------------------------

watch(
  () => [project.value, testrunId.value],
  (_nv, ov) => {
    if (ov) {
      selected.value = null
      selectedExtra.value = null
      selectMissing.value = false
      statusSet.value = new Set()
      retryOnly.value = false
      flakyOnly.value = false
      transition.value = ''
      resultsFilter.value = ''
      transitionMap.value = new Map()
      fullSize.value = false
      hideConfirm.value = false
      // the run-scoped tab data belongs to the OLD run — drop it now (a
      // stale Defects badge under the new run's header for the fetch
      // window is a lie, even a brief one)
      defectsRows.value = []
      attachmentsRows.value = []
      // the globals section is run-scoped the same way (a stale fold
      // under the new run's summary would lie harder than a badge)
      runGlobals.value = null
      // R3: the sheet posture's view state never leaks across runs —
      // the overview sheet folds, the compact summary fold re-collapses
      overviewSheet.value = false
      summaryFold.value = false
      // ITEM 2: the pane tab is session-scoped PER PROJECT — a run switch
      // inside the same project keeps it, a project switch restores that
      // project's own pick (the tree grouping's law). fix-meta-tab: the
      // fresh-run law re-arms on EVERY run switch (a new run's view
      // starts under the law — the owner's info-first demand is per run,
      // not per session), so the flags reset BEFORE the restore write
      // (the persistence watcher only records real picks)
      paneTabUserPicked.value = false
      metaAutoPicked.value = false
      paneTab.value = restorePaneTab()
    }
    void fetchRun()
    void fetchResults()
    void fetchSearchIndex()
    // defects/attachments ride the [run, results] watcher (their owner)
    // — the boot calls raced empty anyway (run+results not yet landed)
    // ITEM 7: the SSE consumer is scoped to THIS run — re-scope on every
    // run switch (the store's shared connection widens/narrows with it)
    subscribeLive()
    // a hash sitting in the URL selects once the list lands (deep link)
    if (hashRid()) void resolveRid(hashRid())
  },
  { immediate: true },
)

// results landing may resolve a pending deep-link hash (local hit path)
watch(results, () => {
  const rid = hashRid()
  if (rid && (!selected.value || selected.value.id !== rid)) void resolveRid(rid)
})

// the run-scoped TAB data (item 2) true-scales when the run AND the flat
// set land: fetchDefects/fetchAttachments read BOTH (hasFailures from the
// run, the failing cases from the flat set) — at boot they race empty
// and early-return, so the Defects/Attachments tabs would sit empty
// forever (the v2 sections' latent bug, surfaced by item 2's count
// badges). This watcher is their ONE owner (a settle's fetchRun+
// fetchResults writes re-fire it — defects/attachments follow every
// true-up exactly once, never once per caller). Short trailing debounce:
// the pair of writes inside one settle coalesces, and rapid order flips
// cost one fan-out, not one per flip. Seq guards make overlaps safe.
let tabDataTimer: ReturnType<typeof setTimeout> | null = null
watch([() => run.value, results], () => {
  if (tabDataTimer) clearTimeout(tabDataTimer)
  tabDataTimer = setTimeout(() => {
    tabDataTimer = null
    void fetchDefects()
    // failure groups are LAZY (see failuresOpened): they ride the
    // fan-out only once the tab has been opened — never at boot
    if (failuresOpened.value) void fetchFailureGroups()
    void fetchAttachments()
  }, 250)
})

// order changes refetch the flat set (the pager follows the new order)
watch(orderKey, () => void fetchResults())
// the wire half changes the fetch (add-message-search + the picker's
// predicates): the flat fetch refetches with the composed wire filter
// — the loaded set must reflect the server-side resolution (beyond any
// client page cap). Words/tags stay client-side (no refetch).
watch(resultsWire, (now, before) => {
  if (now !== before) void fetchResults()
})

// click-outside for the four inline popovers (tags + transition + sort + menu)
function onDocClick(e: MouseEvent) {
  const t = e.target as HTMLElement
  if (!t.closest('.rp-search')) tagMenuOpen.value = false
  if (!t.closest('.rp-trans')) transitionMenuOpen.value = false
  if (!t.closest('.rp-sortwrap')) sortMenuOpen.value = false
  if (!t.closest('.rp-menuwrap')) menuOpen.value = false
}
let rpObserver: ResizeObserver | undefined
onMounted(() => {
  document.addEventListener('click', onDocClick)
  // ITEM 3: tab re-focus re-checks a finished run immediately (the
  // user's "on tab in view again")
  document.addEventListener('visibilitychange', onVisibilityChange)
  // the split: keep the bounds honest when the pane resizes — the
  // ResizeObserver carries the pane-true width (fix round); the
  // window listener stays as the no-observer fallback (jsdom)
  const el = rpEl.value
  if (el && el.clientWidth > 0) rpWidth.value = el.clientWidth
  if (el && typeof ResizeObserver !== 'undefined') {
    rpObserver = new ResizeObserver((entries) => {
      const w = entries[entries.length - 1]?.contentRect.width ?? el.clientWidth
      if (w > 0) rpWidth.value = Math.round(w)
      if (treeWidth.value > splitMax.value) treeWidth.value = splitMax.value
    })
    rpObserver.observe(el)
  }
  window.addEventListener('resize', onViewportResize)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  window.removeEventListener('resize', onViewportResize)
  rpObserver?.disconnect()
  document.documentElement.classList.remove('tor-split-dragging')
  // ITEM 3: the finished-run cadence timer dies with the view
  if (finishedTimer) {
    clearInterval(finishedTimer)
    finishedTimer = null
  }
  // ITEM 7: the SSE consumer dies with the view; a pending settle never
  // fires (and the seq guard would drop it anyway)
  liveUnsub?.()
  liveUnsub = null
  if (liveTimer) clearTimeout(liveTimer)
  liveSeq++
  // the debounced tab-data fetch dies with the view too (a post-unmount
  // fan-out is pure noise on the next page's fetch budget)
  if (tabDataTimer) clearTimeout(tabDataTimer)
  dseq++
  aseq++
})

const sortMenuOpen = ref(false)

function onPopoverKey(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    tagMenuOpen.value = false
    transitionMenuOpen.value = false
    sortMenuOpen.value = false
  }
}

// --- tree keyboard (arrows walk rows, ± expand/collapse; the rows
//     themselves are tabindex=0 with Enter-select) --------------------------------------

function onBrowserKeydown(e: KeyboardEvent) {
  if (!['ArrowDown', 'ArrowUp', 'ArrowRight', 'ArrowLeft'].includes(e.key)) return
  // scoped to THIS browser element (review fix 10): the full-size dialog
  // renders a second report instance whose rows must not share the walk
  const scope = e.currentTarget as HTMLElement | null
  const rows = scope ? Array.from(scope.querySelectorAll<HTMLElement>('.trow')) : []
  if (!rows.length) return
  const active = document.activeElement as HTMLElement | null
  const idx = active ? rows.indexOf(active.closest('.trow') as HTMLElement) : -1
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const next = rows[idx + (e.key === 'ArrowDown' ? 1 : -1)] ?? rows[e.key === 'ArrowDown' ? 0 : rows.length - 1]
    next?.focus()
    return
  }
  if (!active || idx < 0) return
  const expanded = active.getAttribute('aria-expanded') === 'true'
  const branch = active.getAttribute('aria-expanded') !== null
  if (e.key === 'ArrowRight' && branch && !expanded) {
    e.preventDefault()
    active.click()
  } else if (e.key === 'ArrowLeft' && branch && expanded) {
    e.preventDefault()
    active.click()
  }
}

// --- clear-all filters --------------------------------------------------------------------

const anyFilter = computed(
  () => statusActive.value || retryOnly.value || flakyOnly.value || transition.value !== '' || searchActive.value,
)
function clearFilters() {
  statusSet.value = new Set()
  retryOnly.value = false
  flakyOnly.value = false
  transition.value = ''
  resultsFilter.value = ''
}

const durationText = computed(() => {
  const r = run.value
  if (!r?.startedAt) return ''
  return humanDuration((r.endedAt ?? Date.now()) - r.startedAt)
})

</script>

<template>
  <!-- C2 (fix-one-shell): the ONE resource state — a missing run
       renders the empty-state grammar with the page's h1 and the way
       back (never a bare one-line error); a 5xx/network failure keeps
       Retry beside the back link -->
  <ResourceState
    v-if="runError"
    class="rp-boot-error"
    data-testid="rp-boot-error"
    kind="Test run"
    :error="runError"
    back-label="Back to test runs"
    :back-to="{ name: 'testruns', params: { project } }"
    @retry="fetchRun"
  />

  <!-- link-mode testruns never embed anything (spec 06) -->
  <div
    v-else-if="linkMode"
    class="rp-linkcard"
  >
    <TorIcon
      name="external"
      :size="18"
    />
    <div class="rp-linkcard-body">
      <p class="rp-linkcard-title">
        This testrun uses an external report
      </p>
      <p class="rp-linkcard-note">
        Testorama does not proxy or embed third-party reports (link mode,
        spec 06): open the testrun's own report for steps and attachments.
      </p>
      <a
        v-if="safeHref(report?.url)"
        class="rp-linkcard-open"
        :href="safeHref(report?.url)"
        target="_blank"
        rel="noopener noreferrer"
      >Open external report</a>
      <span
        v-else-if="report?.url"
        class="rp-linkcard-open inert"
        title="non-http link not made clickable"
      >Open external report</span>
    </div>
  </div>

  <div
    v-else
    ref="rpEl"
    class="rp tor-type-v1"
    :class="{ 'rp-bare': !shellPresent }"
    data-testid="testrun-report"
  >
    <!-- ══ LEFT: the only header + summary + filters + tree ══ -->
    <aside class="rp-left">
      <header class="rp-head">
        <!-- ITEM 6 (report-v3) + ONE SHELL (fix-one-shell M4): with the
             app shell present the trail lives in the TOP BAR (Projects ›
             project › Test runs › the RunSwitcher tail — App.vue renders
             it), so this pane crumbbar renders ONLY on the bare mount
             (?nav=0: no shell, this trail is the report's only nav
             context). -->
        <div
          v-if="!shellPresent"
          class="rp-crumbbar"
        >
          <Breadcrumbs
            testid="report-breadcrumb"
            :segments="crumbSegments"
          >
            <template #tail>
              <RunSwitcher
                :project="project"
                :current="testrunId"
                :current-detail="run"
                role="current"
                :ref-scope="run?.externalRef || ''"
                :show-hidden="showHidden"
                @select="switchRun"
              />
            </template>
          </Breadcrumbs>
        </div>
        <div class="rp-headrow">
          <!-- ITEM 2 (report-ux-refinements): `(< back)` + `(Overview)`
               replace the old `(< Overview)` navigation — the run-detail
               ROUTE is retired; the overview LIVES in this report's
               right pane now. Both return to it: back closes the
               selected test, Overview is the explicit destination. -->
          <button
            type="button"
            class="rp-back"
            data-testid="report-back-btn"
            title="Back to the run overview"
            :disabled="!selected"
            @click="clearSelection()"
          >
            <TorIcon
              name="chevron-left"
              :size="14"
            />
            <span>back</span>
          </button>
          <button
            type="button"
            class="rp-back"
            data-testid="report-overview-btn"
            title="Show the run overview"
            @click="onOverviewButton()"
          >
            <span>Overview</span>
          </button>
          <span class="rp-head-spacer" />
          <!-- fix-link-mode-default: the executor's self-hosted report
               rides as a quiet chip in the action cluster — embedded
               mode wins when results exist; the url stays one click
               away (never a takeover; that is link mode's card) -->
          <a
            v-if="report?.mode === 'embedded' && safeHref(report?.url)"
            class="rp-extchip"
            data-testid="report-external-chip"
            :href="safeHref(report?.url)"
            target="_blank"
            rel="noopener noreferrer"
            title="Open the report the executor published (external)"
          >
            <TorIcon
              name="external"
              :size="12"
            />
            <span>External report</span>
          </a>
          <span
            v-else-if="report?.mode === 'embedded' && report?.url"
            class="rp-extchip inert"
            data-testid="report-external-chip"
            title="non-http link not made clickable"
          >
            <TorIcon
              name="external"
              :size="12"
            />
            <span>External report</span>
          </span>
          <!-- ITEM 2: the view's own toggle renders ONLY when the shell
               is absent (?nav=0) — with the shell on, the topbar's
               ThemeToggle is the one control, never a duplicate -->
          <ThemeToggle v-if="!shellPresent" />
          <span
            class="rp-menuwrap"
            @keydown="onPopoverKey"
          >
            <button
              ref="menuBtn"
              type="button"
              class="rp-iconbtn"
              data-testid="report-menu"
              aria-label="Report menu"
              title="More actions"
              :aria-haspopup="'menu'"
              :aria-expanded="menuOpen"
              @click="menuOpen = !menuOpen"
              @keydown.down.prevent="openMenu('first')"
              @keydown.up.prevent="openMenu('last')"
            >
              <TorIcon
                name="more"
                :size="16"
              />
            </button>
            <div
              v-if="menuOpen"
              ref="menuEl"
              class="rp-pop rp-pop-right rp-menu"
              role="menu"
              aria-label="Report actions"
              @keydown="onMenuKeydown"
            >
              <button
                v-for="item in menuItems"
                :key="item.key"
                type="button"
                class="rp-menu-item"
                :class="{ danger: item.danger }"
                role="menuitem"
                :disabled="item.disabled"
                :data-testid="`menu-${item.key}`"
                @click="onMenu(item.key)"
              >
                {{ item.label }}
              </button>
            </div>
          </span>
        </div>

        <div class="rp-titleblock">
          <h1
            class="rp-title"
            :title="run?.title || run?.externalRef || testrunId"
          >
            {{ run?.title || run?.externalRef || testrunId }}
          </h1>
          <div class="rp-sub">
            <StatusChip
              v-if="run"
              :status="run.verdict || 'unknown'"
              compact
            />
            <span
              v-if="run?.lifecycle === 'live'"
              class="rp-live"
            ><span
              class="tor-live-dot"
              aria-hidden="true"
            /> live now</span>
            <span
              v-else-if="run"
              class="rp-dim"
            >{{ run.lifecycle }}</span>
            <span
              v-if="run?.hidden"
              class="rp-hidden-tag"
              :title="`hidden by ${run.hiddenBy || 'unknown'}${run.hiddenReason ? `: ${run.hiddenReason}` : ''}`"
            >{{ run.purge ? 'deleted: purge pending' : 'hidden' }}</span>
            <span
              v-if="run?.finishReason && run.finishReason !== 'explicit'"
              class="rp-dim"
            >finished by {{ run.finishReason }}</span>
            <!-- MILESTONE COMBOBOX (add-analytics-foundations §4 item 3):
                 pick/create/clear + the source badge; manual always
                 wins. Reads the detail envelope's OPTIONAL milestone
                 block — ABSENT (undefined: this server's detail does not
                 carry the field yet) renders the NEUTRAL "Milestone"
                 placeholder, never "Unassigned" (the run may have a
                 milestone we cannot see); an explicit null is the only
                 thing that reads as Unassigned. No fetch on mount; the
                 run refetches after every server-side change (a clear
                 re-derives server-side; the refetch carries the truth) -->
            <MilestoneCombobox
              v-if="run"
              :project="project"
              :testrun-id="testrunId"
              :milestone="run.milestone"
              compact
              @assigned="onMilestoneAssigned"
            />
          </div>
          <p
            v-if="run"
            class="rp-meta tor-nums"
          >
            <span
              v-if="run.externalRef && run.title && run.externalRef !== run.title"
              class="tor-mono rp-ref"
            >{{ run.externalRef }} · </span><a
              v-if="buildOrder && safeHref(buildUrl)"
              class="tor-mono rp-ref rp-build"
              :href="safeHref(buildUrl)"
              target="_blank"
              rel="noopener noreferrer"
              :title="`build.order ${buildOrder} (build ${buildOrder} of this CI job); opens the CI build`"
            >build {{ buildOrder }} · </a><span
              v-else-if="buildOrder"
              class="tor-mono rp-ref"
              :title="`build.order ${buildOrder} (the CI run number, captured by testo watch)`"
            >build {{ buildOrder }} · </span>started {{ absTime(run.startedAt || run.createdAt) }} ({{ relTime(run.startedAt || run.createdAt) }})<template v-if="durationText">
              · ran {{ durationText }}
            </template>
          </p>
        </div>
      </header>

      <!-- blocker #2 (ux-overhaul): a failed live/background refresh
           KEEPS this whole report; the quiet stale strip above the data
           carries the failure + retry. Never a tree-emptying error. -->
      <RefreshStaleNote
        v-if="staleNote"
        class="rp-stale"
        :subject="staleNote.subject"
        :reason="staleNote.reason"
        @retry="retryRefresh"
      />

      <div class="rp-scroll">
        <!-- ITEM 2 (report-v3): the run-summary TABS — v2's collapsible
             sections became tabs (icons + counts; no RESULT tab: the
             header carries verdict + lifecycle + finish). The strip is
             the L1 detail-tab vocabulary; the panel is height-capped so
             the tree keeps its room (long lists scroll inside). -->
        <!-- the strip + its compact fold toggle share one row: the tabs
             stay the switcher at every tier, the chevron (compact only)
             is the honest disclosure for the panel below (R3 §2.4) -->
        <div class="rp-pane-head">
          <div
            ref="paneTabsEl"
            class="rp-pane-tabs"
            role="tablist"
            aria-label="Run summary sections"
            :data-scroll="paneTabsFade"
            @keydown="onPaneTabsKeydown"
          >
            <button
              v-for="t in PANE_TABS"
              :id="`pane-tab-${t.key}`"
              :key="t.key"
              type="button"
              class="rp-pane-tab"
              role="tab"
              :aria-selected="paneTab === t.key"
              :tabindex="paneTab === t.key ? 0 : -1"
              :data-testid="`pane-tab-${t.key}`"
              @click="onPaneTabClick(t.key)"
            >
              <PreactIsland
                class="rp-pane-tab-icon"
                :comp="SvgIcon"
                :island-props="{ id: t.icon, size: 'xs' }"
              />
              <span class="rp-pane-tab-label">{{ t.label }}</span>
              <PreactIsland
                v-if="paneTabCount(t.key) > 0"
                :comp="Counter"
                :island-props="{ count: paneTabCount(t.key), size: 's' }"
              />
            </button>
          </div>
          <button
            v-if="compact"
            type="button"
            class="rp-pane-fold"
            :aria-expanded="summaryFold"
            :aria-controls="`pane-panel-${paneTab}`"
            aria-label="Toggle the run summary section"
            data-testid="report-summary-fold"
            @click="summaryFold = !summaryFold"
          >
            <TorIcon
              name="chevron-down"
              :size="14"
            />
          </button>
        </div>
        <div
          :id="`pane-panel-${paneTab}`"
          class="rp-pane-panel"
          :class="{ 'fold-open': summaryFold }"
          role="tabpanel"
          :data-testid="`pane-panel-${paneTab}`"
          :aria-labelledby="`pane-tab-${paneTab}`"
        >
          <!-- SUMMARY: the globals folds (errors first, the C2 grammar;
               nothing when the run carries no globals), then the
               pass-rate story + flaky/new/known chips + the run's
               rendered links (the dropped Result tab's one unique
               payload — its verdict/finish lines live in the header) -->
          <div v-if="paneTab === 'summary'">
            <RunGlobalsFold
              :project="project"
              :testrun-id="testrunId"
              :globals="runGlobals"
            />
            <div
              v-if="counters"
              class="rp-summary"
            >
              <div class="rp-rate">
                <span class="rp-rate-n tor-nums">{{ passRate ?? '—' }}<small>%</small></span>
                <span class="rp-rate-l">passed</span>
              </div><!-- fix-run-totals-design: the counts render ONCE in
                   the report — the clickable status row below the tree
                   (the awesome-parity summary+filter) owns them; the
                   Summary tab keeps the % figure and the new/known
                   chips. The old bar-only CounterBar here was the
                   second line saying the same thing. -->
              <div class="rp-chips">
                <span
                  v-if="counters.flaky"
                  class="rp-chip flaky"
                  title="Cases whose retries disagreed within this testrun"
                ><PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
                /> flaky <b class="tor-nums">{{ counters.flaky }}</b></span>
                <span
                  v-if="counters.newFails"
                  class="rp-chip"
                  title="Failures with no open-defect link at finish"
                ><PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineAlertsNew, size: 'xs' }"
                /> untriaged <b class="tor-nums">{{ counters.newFails }}</b></span>
                <span
                  v-if="counters.knownFails"
                  class="rp-chip"
                  title="Failures linked to open defects at finish"
                ><PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineDevBug2, size: 'xs' }"
                /> known <b class="tor-nums">{{ counters.knownFails }}</b></span>
              </div>
              <ul
                v-if="resultLinks.length"
                class="rp-links"
              >
                <li
                  v-for="l in resultLinks"
                  :key="`${l.name}-${l.url}`"
                >
                  <a
                    v-if="safeHref(l.url)"
                    :href="safeHref(l.url)"
                    target="_blank"
                    rel="noopener noreferrer"
                  ><TorIcon
                    name="link"
                    :size="12"
                  /> {{ l.name }}</a>
                  <span
                    v-else
                    class="inert"
                    title="non-http link not made clickable"
                  ><TorIcon
                    name="link"
                    :size="12"
                  /> {{ l.name }}</span>
                </li>
              </ul>
            </div>
            <p
              v-else
              class="rp-none"
            >
              No run totals yet.
            </p>
          </div>

          <!-- META (fix-meta-tab): the run's properties in the Allure
               metadata anatomy — the SHARED MetadataSection (the
               per-result Labels/Parameters oracle anatomy: quiet header
               + Counter island, the two-column name → values grid,
               value chips with copy, show-more). env.* keys lead,
               prefix-stripped, then the rest alphabetically (the v2
               display rule kept); the collapsed limit is 6, not the
               wide-body 8: the pane panel is height-capped at 320px
               and 8 rows pushed the show-more toggle below the fold
               (the pair evidence's discoverability finding) -->
          <MetadataSection
            v-else-if="paneTab === 'meta' && metaRows.length"
            class="rp-meta"
            title="Meta"
            :rows="metaRows"
            :limit="6"
            data-testid="run-meta-section"
          />
          <p
            v-else-if="paneTab === 'meta'"
            class="rp-none"
          >
            No metadata recorded on this testrun.
            <span class="rp-dim">{{ run?.lifecycle === 'live' ? 'The upload’s executor context and environment properties land here.' : 'environment.properties and executor context from an upload appear here.' }}</span>
          </p>

          <!-- FAILURES-BY-REASON (§4): this run's failing results grouped
               by the message_key projection — representative message,
               count, since (project-wide first occurrence), drill-down
               into the representative result. Glyph+label statuses; the
               404 degrades honestly (the read route is the server
               lane's, the projection itself is committed at ingest). -->
          <template v-else-if="paneTab === 'failures'">
            <p
              v-if="failuresLoading && !failureGroups.length"
              class="rp-none"
              aria-busy="true"
            >
              Loading failure groups…
            </p>
            <p
              v-else-if="failuresNotMounted"
              class="rp-none"
              data-testid="failures-not-mounted"
            >
              The failures-by-reason API is not mounted on this server yet.
              <span class="rp-dim">Failure identities (message_key) are stamped at ingest; once the read route is mounted this tab lights up without changes.</span>
            </p>
            <p
              v-else-if="failuresError"
              class="rp-none bad"
              role="alert"
              data-testid="failures-error"
            >
              {{ failuresError }}
              <button
                type="button"
                class="rp-inline-retry"
                @click="fetchFailureGroups"
              >
                Retry
              </button>
            </p>
            <template v-else-if="failureGroups.length">
              <ul class="rp-failures">
                <li
                  v-for="g in failureGroups.slice(0, FAILURE_GROUP_CAP)"
                  :key="g.messageKey"
                >
                  <button
                    type="button"
                    class="rp-fail"
                    :data-testid="`failure-group-${g.messageKey.slice(0, 8)}`"
                    :title="`${g.message || '(no message)'}\nfirst seen ${absTime(g.since)}${g.sinceRun ? ` (run ${g.sinceRun})` : ''}${g.defectId ? `\nlinked defect ${g.defectId}` : ''}\nopens the group's representative result`"
                    @click="openFailureGroup(g)"
                  >
                    <StatusLabel :status="g.status" />
                    <span class="rp-fail-msg tor-mono">{{ g.message || '(no message)' }}</span>
                    <span class="rp-dim tor-nums">&nbsp;{{ g.count }}×</span>
                    <span class="rp-fail-since tor-nums">since {{ relTime(g.since) }}</span>
                  </button>
                </li>
              </ul>
              <p
                v-if="failureGroups.length > FAILURE_GROUP_CAP"
                class="rp-none"
              >
                + {{ failureGroups.length - FAILURE_GROUP_CAP }} more groups (raise the endpoint's limit).
              </p>
            </template>
            <p
              v-else
              class="rp-none"
            >
              {{ hasFailures ? 'No failure groups served for this run.' : 'No failures in this run: nothing to group.' }}
            </p>
          </template>

          <!-- DEFECTS: THIS RUN's defects (the testrun==<id> filter,
               server-side; the retired fan-out named failing cases) -->
          <template v-else-if="paneTab === 'defects'">
            <p
              v-if="defectsLoading && !defectsRows.length"
              class="rp-none"
              aria-busy="true"
            >
              Loading defects…
            </p>
            <template v-else-if="defectsRows.length">
              <ul class="rp-defects">
                <li
                  v-for="d in defectsRows.slice(0, DEFECT_ROWS_SHOWN)"
                  :key="d.id"
                >
                  <span
                    class="rp-defect-state"
                    :class="d.state"
                  >{{ d.state }}</span>
                  <router-link
                    class="rp-defect-title"
                    :to="{ name: 'defect-detail', params: { ...projectParams(project), defectId: d.id } }"
                    :title="d.title"
                  >{{ d.title }}</router-link>
                  <span class="rp-dim tor-nums">{{ d.occurrences }}×</span>
                </li>
              </ul>
              <p
                v-if="defectsRows.length > DEFECT_ROWS_SHOWN"
                class="rp-none"
              >
                + {{ defectsRows.length - DEFECT_ROWS_SHOWN }} more: open this run in Defects.
              </p>
              <!-- B1A-06 (FABLE-DECIDED): a triager who saw ONE defect lands
                   on it; the registry stays reachable as the footer — scoped
                   to this run (the prefilled testrun filter, the same
                   machinery the tab itself rides) -->
              <p class="rp-none">
                <router-link
                  class="rp-defects-all"
                  :to="{ name: 'defects', params: projectParams(project), query: { filter: `testrun==${testrunId}` } }"
                >This run in Defects →</router-link>
              </p>
            </template>
            <p
              v-else
              class="rp-none"
            >
              {{ hasFailures ? 'No defects in this run: its failures triaged clean or still unconfirmed.' : 'No failures in this run: nothing to triage.' }}
            </p>
          </template>

          <!-- ATTACHMENTS: across this run's failing results (the triage
               surfaces; everything else lives on each result) -->
          <template v-else>
            <p
              v-if="attachmentsLoading && !attachmentsRows.length"
              class="rp-none"
              aria-busy="true"
            >
              Loading attachments…
            </p>
            <ul
              v-else-if="attachmentsRows.length"
              class="rp-attachments"
            >
              <li
                v-for="a in attachmentsRows.slice(0, 12)"
                :key="`${a.resultId}-${a.name}-${a.url}`"
              >
                <a
                  v-if="safeHref(a.url)"
                  :href="safeHref(a.url)"
                  target="_blank"
                  rel="noopener noreferrer"
                  :title="`${a.name} (${a.mime}): from ${a.resultName}`"
                >{{ a.name }}</a>
                <span
                  v-else
                  class="rp-dim inert"
                  :title="`${a.name} (${a.mime}): from ${a.resultName} — link not made clickable`"
                >{{ a.name }}</span>
                <span class="rp-dim tor-nums">{{ humanBytes(a.size) }}</span>
                <span class="rp-att-from">{{ a.resultName }}</span>
              </li>
            </ul>
            <p
              v-else
              class="rp-none"
            >
              {{ hasFailures ? 'No attachments on this run’s failing results.' : 'No failing results: attachments live on each result.' }}
            </p>
          </template>
        </div>

        <!-- the STICKY filter cluster (awesome pins its search+filters
             above the tree; ours does exactly that) -->
        <div class="rp-controls">
          <div
            class="rp-search"
            @keydown="onPopoverKey"
          >
            <!-- THE unified filter (task 7): the search bar IS TorFilter,
                 context run-results — the typed words/tags/message:
                 grammar, the picker's Result/Label/Text groups, and
                 removable value chips, all in the one bar. The tags
                 MENU beside it is the kept parity surface. -->
            <TorFilter
              class="rp-torfilter"
              :filter="resultsFilter"
              context="run-results"
              :raw-grammar="searchGrammar"
              placeholder="Search tests: words, env:staging tags, message:timeout"
              label="Search tests (words match names; key:value tokens match tags; message: tokens search failure messages)"
              @update:filter="resultsFilter = $event"
            />
            <button
              type="button"
              class="rp-search-tags"
              :aria-expanded="tagMenuOpen"
              aria-haspopup="menu"
              title="Filter by tag"
              data-testid="report-tags-btn"
              @click="toggleTagMenu"
            >
              <TorIcon
                name="tag"
                :size="13"
              />
            </button>
            <div
              v-if="tagMenuOpen"
              class="rp-pop"
              role="menu"
              aria-label="Tags"
            >
              <p class="rp-pop-hint">
                click to add: or type <code>key:value</code> in the bar
              </p>
              <button
                v-for="t in tagOptions"
                :key="t.value"
                type="button"
                class="rp-pop-item"
                role="menuitem"
                :class="{ active: tagActive(t.value) }"
                @click="addTagChip(t.value)"
              >
                <span class="tor-mono rp-pop-tag">{{ t.value }}</span>
                <span class="rp-dim tor-nums">{{ t.n }}</span>
              </button>
              <p
                v-if="!tagOptions.length"
                class="rp-pop-hint"
              >
                no tags in this run
              </p>
              <!-- the message lane (add-message-search): the run's top
                   failure messages with counts (the failure census the
                   Failures tab already loads); click adds a quoted
                   message: chip. Full-text, word-prefix, server-side. -->
              <template v-if="messageOptions.length">
                <p class="rp-pop-hint rp-pop-sep">
                  failure messages (full-text): or type
                  <code>message:term</code> in the bar
                </p>
                <button
                  v-for="m in messageOptions"
                  :key="m.value"
                  type="button"
                  class="rp-pop-item"
                  role="menuitem"
                  :class="{ active: messageActive(m.value) }"
                  :title="`message contains: ${m.value}`"
                  @click="addMessageChip(m.value)"
                >
                  <span class="rp-pop-msg">{{ m.value }}</span>
                  <span class="rp-dim tor-nums">{{ m.n }}</span>
                </button>
              </template>
              <p
                v-else-if="!tagOptions.length && !messageOptions.length"
                class="rp-pop-hint"
              >
                no tags or failure messages in this run
              </p>
            </div>
          </div>

          <div class="rp-quick">
            <button
              type="button"
              class="rp-qbtn"
              :class="{ on: retryOnly }"
              :aria-pressed="retryOnly"
              title="Show results that were rerun"
              data-testid="quick-retry"
              @click="retryOnly = !retryOnly"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
              />
              Retry
            </button>
            <button
              type="button"
              class="rp-qbtn"
              :class="{ on: flakyOnly }"
              :aria-pressed="flakyOnly"
              title="Show unstable tests"
              data-testid="quick-flaky"
              @click="flakyOnly = !flakyOnly"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
              />
              Flaky
            </button>
            <div
              class="rp-trans"
              @keydown="onPopoverKey"
            >
              <button
                type="button"
                class="rp-qbtn"
                :class="{ on: transition !== '' }"
                :aria-expanded="transitionMenuOpen"
                aria-haspopup="menu"
                title="Filter by status transition (vs the previous run)"
                data-testid="quick-transition"
                @click="transitionMenuOpen = !transitionMenuOpen"
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: (TRANSITIONS.find((t) => t.value === transition)?.icon ?? allureIcons.lineChartsTimeline), size: 'xs' }"
                />
                {{ transition === '' ? 'Transition' : TRANSITIONS.find((t) => t.value === transition)?.label }}
                <span class="rp-caret">▾</span>
              </button>
              <div
                v-if="transitionMenuOpen"
                class="rp-pop rp-pop-right"
                role="menu"
                aria-label="Transition"
              >
                <button
                  v-for="t in TRANSITIONS"
                  :key="t.value"
                  type="button"
                  class="rp-pop-item"
                  role="menuitem"
                  :class="{ active: transition === t.value }"
                  :title="t.hint"
                  :data-testid="`transition-${t.value}`"
                  @click="transition = transition === t.value ? '' : t.value; transitionMenuOpen = false"
                >
                  <PreactIsland
                    :comp="SvgIcon"
                    :island-props="{ id: t.icon, size: 'xs' }"
                  />
                  <span class="rp-pop-label">{{ t.label }}</span>
                  <span
                    v-if="transition === t.value"
                    class="rp-pop-check"
                    aria-hidden="true"
                  >✓</span>
                </button>
              </div>
            </div>
            <button
              v-if="anyFilter"
              type="button"
              class="rp-qclear"
              data-testid="quick-clear"
              @click="clearFilters"
            >
              Clear
            </button>
            <!-- Sort by rides INLINE at the quick-row's right end
                 (ux-overhaul P1-9: the full-width Order select row is
                 gone; awesome's own trigger is a link-style dropdown) -->
            <span
              class="rp-sortwrap"
              @keydown="onPopoverKey"
            >
              <button
                type="button"
                class="rp-sortbtn"
                :aria-expanded="sortMenuOpen"
                aria-haspopup="menu"
                :aria-label="`Sort by: ${orderLabel}`"
                :title="`Sort by: ${orderLabel}`"
                data-testid="report-order"
                @click="sortMenuOpen = !sortMenuOpen"
              >
                <PreactIsland
                  class="rp-sort-ico"
                  :comp="SvgIcon"
                  :island-props="{ id: orderKey.endsWith(':desc') ? allureIcons.lineArrowsSortLineDesc : allureIcons.lineArrowsSortLineAsc, size: 'xs' }"
                />
                <span class="rp-sort-text"><span class="rp-dim">Sort by</span> {{ orderLabel }}</span>
                <span
                  class="rp-caret"
                  aria-hidden="true"
                >▾</span>
              </button>
              <div
                v-if="sortMenuOpen"
                class="rp-pop rp-pop-right rp-sort-pop"
                role="menu"
                aria-label="Sort results"
              >
                <button
                  v-for="o in ORDERS"
                  :key="o.value"
                  type="button"
                  class="rp-pop-item"
                  role="menuitem"
                  :class="{ active: orderKey === o.value }"
                  :data-testid="`order-${o.value}`"
                  @click="orderKey = o.value; sortMenuOpen = false"
                >
                  <span class="rp-pop-label">{{ o.label }}</span>
                  <span
                    v-if="orderKey === o.value"
                    class="rp-pop-check"
                    aria-hidden="true"
                  >✓</span>
                </button>
              </div>
            </span>
          </div>

          <!-- ONE status row (awesome parity): label + FILLED count badge
               per status — the badge carries the status color (no dot
               beside the label). MULTI-SELECT (item 10): a SET, not a
               slider — Total IS the empty set (on when nothing is
               picked; clicking it clears the others), every status
               button toggles independently with its OWN on-state (the
               single sliding thumb could not represent two picks and
               was replaced). Sort by rides INLINE at the right end. -->
          <div
            class="rp-statusrow"
            role="group"
            aria-label="Filter by status"
            @keydown="onPopoverKey"
          >
            <button
              type="button"
              class="rp-sbtn"
              :class="{ on: !statusActive }"
              :aria-pressed="!statusActive"
              :data-testid="'status-total'"
              @click="toggleStatus('')"
            >
              Total <b
                class="rp-badge tor-nums total"
              >{{ counters?.total ?? resultsTotal }}</b>
            </button>
            <button
              v-for="s in [
                { key: 'failed', label: 'Failed', n: counters?.failed ?? 0 },
                { key: 'broken', label: 'Broken', n: counters?.broken ?? 0 },
                { key: 'passed', label: 'Passed', n: counters?.passed ?? 0 },
                { key: 'skipped', label: 'Skipped', n: counters?.skipped ?? 0 },
              ]"
              :key="s.key"
              type="button"
              class="rp-sbtn"
              :class="[s.key, { on: statusSet.has(s.key) }]"
              :aria-pressed="statusSet.has(s.key)"
              :disabled="!s.n"
              :data-testid="`status-${s.key}`"
              @click="toggleStatus(s.key as StatusKey)"
            >
              {{ s.label }} <b
                class="rp-badge tor-nums"
                :class="s.key"
              >{{ s.n }}</b>
            </button>
          </div>
        </div>

        <!-- the browser: the grouped tree (hierarchy dropdown rides the
             sidebar's head, exactly awesome's control), or the flat
             filtered list while search/transition is active -->
        <div
          class="rp-browser"
          data-testid="report-browser"
          tabindex="-1"
          @keydown="onBrowserKeydown"
        >
          <p
            v-if="resultsLoading && !results.length"
            class="rp-none"
            aria-busy="true"
          >
            loading results…
          </p>
          <ResultsTreeSidebar
            v-show="!searchActive && transition === ''"
            ref="treeRef"
            :project="project"
            :testrun-id="testrunId"
            :filter="treeFilter"
            :show-hidden="showHidden"
            :initial-expansion="hasFailures ? 'first-failure' : 'level-1'"
            :offer-flat="true"
            :order="orderKey"
            flow
            @select="(node: TreeNode | null) => {
              if (node?.type === 'result' && node.result) selectResult(node.result)
            }"
            @group-by="onHierarchyChoice"
          />
          <div
            v-if="flatMode"
            class="rp-flatwrap"
          >
            <p
              v-if="transitionsLoading"
              class="rp-none"
              aria-busy="true"
            >
              deriving transitions…
            </p>
            <p
              v-else-if="!visibleFlatRows.length"
              class="rp-none"
              data-testid="flat-empty"
            >
              No results match: clear a filter or the search.
            </p>
            <ul
              v-else
              class="rp-flat"
            >
              <li
                v-for="(n, i) in flatNodes"
                :key="n.key"
              >
                <TreeNodeRow
                  :node="n"
                  :depth="0"
                  :order="i + 1"
                  :children-of="new Map()"
                  :cap-of="new Map()"
                  :expanded="new Set<string>()"
                  :selected-path="selected?.id === n.key ? n.path : ''"
                  :selected-result-id="selected?.id"
                  :subtitle="n.subtitle"
                  :retries="n.retries"
                  @select="n.result && selectResult(n.result)"
                />
              </li>
            </ul>
            <p
              v-if="resultsTotal > results.length"
              class="rp-none"
            >
              browsing the first {{ results.length }} of {{ resultsTotal }} results;
              refine the search to narrow within them.
            </p>
          </div>
        </div>
      </div>
    </aside>

    <!-- the DRAGGABLE SPLIT (item 1, unified): the SHARED SplitDivider
         — compare's obvious hover treatment, thinner line, centered
         grip handle on hover; ←/→ ±32px, Home/End the bounds, drag via
         pointer capture, double-click/Enter reset. The width model
         (pane px + persistence) stays local. -->
    <SplitDivider
      label="Resize the tree pane"
      :min="SPLIT_MIN"
      :max="splitMax"
      :now="treeWidth"
      testid="report-split"
      @resize="onSplitResize"
      @key="onSplitKeyStep"
      @bound="onSplitBound"
      @dragend="persistSplit"
      @reset="resetSplit"
    />

    <!-- ══ RIGHT: full-height details, pager top right ══ -->
    <!-- R3 (Block 0 §2.3/§2.4): the pane exists ONLY at wide. Below the
         wide tier the pane left the grid with R1's stopgap and the
         selection pushes the DETAIL SHEET instead — the same payload
         (ReportDetailBody), the same affordances (the rightbar's pager
         · prev/next · ↗ external as the sheet header's actions; the
         Back is the sheet's own), the full-size modal reduces away
         (§2.4: the sheet is already full) -->
    <section
      v-if="wide"
      class="rp-right"
      aria-label="Test details"
      @keydown="onPanelKeydown"
    >
      <div class="rp-rightbar">
        <span class="rp-right-spacer" />
        <!-- prev/next + position sit TOP-RIGHT (the proposal's exact
             wording); full-size/external follow after a soft separator.
             PAGER CONTEXT HIDES UNTIL A TEST IS SELECTED (ux-overhaul
             P3): with nothing picked, "N tests" beside dead arrows was
             noise — the empty state below already says it. -->
        <template v-if="selected">
          <span
            class="rp-pager-pos tor-nums"
            data-testid="report-pager-pos"
          >{{ pagerContext.index >= 0 ? `${pagerContext.index + 1} / ${pagerContext.total}` : `${pagerContext.total} tests` }}</span>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="!pagerContext.prev"
            title="Previous test (←)"
            aria-label="Previous test"
            data-testid="report-prev"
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
            :disabled="!pagerContext.next"
            title="Next test (→)"
            aria-label="Next test"
            data-testid="report-next"
            @click="goNeighbor(1)"
          >
            <TorIcon
              name="chevron-down"
              :size="15"
            />
          </button>
        </template>
        <span
          v-if="selected"
          class="rp-right-sep"
        />
        <button
          type="button"
          class="rp-iconbtn"
          :disabled="!selected"
          title="Full size: the details alone in a centered dialog"
          aria-label="Full size details"
          data-testid="report-fullsize"
          @click="fullSize = true"
        >
          <TorIcon
            name="fullscreen"
            :size="14"
          />
        </button>
        <button
          type="button"
          class="rp-iconbtn"
          :disabled="!selected"
          title="Open this test standalone (chrome-free, shareable)"
          aria-label="Open external"
          data-testid="report-external"
          @click="externalHref && router.push({ path: externalHref })"
        >
          <TorIcon
            name="external"
            :size="14"
          />
        </button>
        <button
          v-if="selected"
          type="button"
          class="rp-iconbtn"
          title="Close the selection"
          aria-label="Close selection"
          data-testid="report-close-selection"
          @click="clearSelection"
        >
          <TorIcon
            name="x"
            :size="14"
          />
        </button>
      </div>

      <ReportDetailBody
        :project="project"
        :testrun-id="testrunId"
        :selected="selected"
        :select-loading="selectLoading"
        :select-missing="selectMissing"
        @filter-tag="addTagChip"
      />
    </section>

    <!-- the compact/narrow detail SHEET: open = the URL's selection
         (hardware Back closes it) or the Overview button's view-state
         flag. The header is the rightbar's law: Back · title · the
         pager/prev/next/external cluster. -->
    <DetailSheet
      v-else
      :open="sheetOpen"
      :title="sheetTitle"
      :label="selected || selectLoading || selectMissing ? 'Test details' : 'Run overview'"
      @close="onSheetClose"
      @pane-keydown="onPanelKeydown"
    >
      <template #actions>
        <template v-if="selected">
          <span
            class="rp-pager-pos tor-nums"
            data-testid="report-pager-pos"
          >{{ pagerContext.index >= 0 ? `${pagerContext.index + 1} / ${pagerContext.total}` : `${pagerContext.total} tests` }}</span>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="!pagerContext.prev"
            title="Previous test (←)"
            aria-label="Previous test"
            data-testid="report-prev"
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
            :disabled="!pagerContext.next"
            title="Next test (→)"
            aria-label="Next test"
            data-testid="report-next"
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
            :disabled="!externalHref"
            title="Open this test standalone (chrome-free, shareable)"
            aria-label="Open external"
            data-testid="report-external"
            @click="externalHref && router.push({ path: externalHref })"
          >
            <TorIcon
              name="external"
              :size="14"
            />
          </button>
        </template>
      </template>
      <ReportDetailBody
        :project="project"
        :testrun-id="testrunId"
        :selected="selected"
        :select-loading="selectLoading"
        :select-missing="selectMissing"
        @filter-tag="addTagChip"
      />
    </DetailSheet>

    <!-- hide confirmation (ALWAYS before hiding; no delete lives here) -->
    <NModal
      :show="hideConfirm"
      @update:show="(v: boolean) => (hideConfirm = v)"
    >
      <div
        v-if="hideConfirm"
        class="rp-confirm"
        role="dialog"
        aria-modal="true"
        aria-labelledby="rp-hide-title"
      >
        <h2 id="rp-hide-title">
          {{ run?.hidden ? 'Unhide this test run?' : 'Hide this test run?' }}
        </h2>
        <p>
          {{
            run?.hidden
              ? 'The run returns to every list, statistic, dashboard and report.'
              : 'Hiding exits the run from every list, statistic, dashboard and report; maintainers can unhide it under ?show=hidden. This never deletes data.'
          }}
        </p>
        <div class="rp-confirm-actions">
          <button
            type="button"
            class="rp-btn"
            data-testid="hide-cancel"
            @click="hideConfirm = false"
          >
            Cancel
          </button>
          <button
            type="button"
            class="rp-btn danger"
            :disabled="hideBusy"
            data-testid="hide-confirm"
            @click="confirmHide"
          >
            {{ hideBusy ? 'Working…' : run?.hidden ? 'Unhide' : 'Hide run' }}
          </button>
        </div>
      </div>
    </NModal>

    <!-- full size: centered dialog, details only, sensible max-width -->
    <NModal
      :show="fullSize"
      class="rp-fullsize-modal"
      @update:show="(v: boolean) => (fullSize = v)"
    >
      <div
        v-if="fullSize"
        class="rp-fullsize"
        role="dialog"
        aria-modal="true"
        aria-label="Full-size test details"
      >
        <header class="rp-fullsize-bar">
          <span class="rp-fullsize-title">{{ selected?.name || selected?.stableKey || 'Test details' }}</span>
          <button
            type="button"
            class="rp-iconbtn"
            title="Close (Esc)"
            aria-label="Close full-size details"
            data-testid="fullsize-close"
            @click="fullSize = false"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </header>
        <div class="rp-fullsize-body">
          <ComposedResultDetail
            v-if="selected"
            :project="project"
            :testrun-id="testrunId"
            :result="selected"
            offer-filter-tags
            @filter-tag="addTagChip"
          />
        </div>
      </div>
    </NModal>
  </div>
</template>

<style scoped src="../styles/detail-chrome.css"></style>

<style scoped>
/* ── the two-panel grid: left owns the header; the right pane is
 * ── full-height details. The page NEVER scrolls (per-pane law).
 * ── The LEFT width is the draggable split's state (item 3): the CSS
 * ── var feeds only this base rule — the ≤980px media override below
 * ── replaces the whole template (single column, divider hidden). */
.rp {
  display: grid;
  grid-template-columns: v-bind(rpColumns);
  /* fix round (height overflow): under the app shell the report lives
   * in .content.uncapped (padding 0, no scroll of its own — App.vue)
   * and fills that box EXACTLY; 100dvh here overflowed by the topbar
   * and the whole report scrolled, breaking the per-pane law. Bare
   * (?nav=0, .rp-bare) owns the whole viewport — dvh is right there. */
  height: 100%;
  min-height: 0;
  background: var(--color-bg-primary);
}
.rp-bare {
  height: 100dvh;
}
/* THE NARROW TIER (≤1023 — Block 0 R1: was 980, moved onto the tier
 * line so the shell's mini rail and the report's posture change
 * together; owner decision D2). B0-01 STOPGAP: `.rp .rp-right` (two
 * classes) deliberately outranks the `.rp-right { display: flex }`
 * base rule further down — equal specificity plus later source order
 * was winning there, so BOTH panes stacked at 390 and the tree, the
 * report's core, starved. Narrow = tree-only TODAY; the real compact
 * pattern (tree + detail sheet) is R3. */
@media (max-width: 1023px) {
  .rp {
    grid-template-columns: minmax(0, 1fr);
  }
  .rp :deep(.tor-split) {
    display: none; /* narrow: the browser is the surface (the external
                      route serves chrome-free details) */
  }
  /* belt for the PRE-MOUNT frame: the pane renders only at wide now
   * (v-if), but useViewport settles its tiers in onMounted — this
   * rule keeps the one desktop-painted frame at ≤1023 pane-free, so
   * the compact paint never flashes the wide posture */
  .rp .rp-right {
    display: none;
  }
}

/* the SEPARATOR itself is the shared SplitDivider (item 1): all its
 * visuals live in --tor-split-* tokens + the component — nothing
 * hand-rolled here anymore */

/* [R3] the .rp-overview / .rp-detail / .rp-detail-body / .rp-lastruns /
 * .rp-detail-state / .rp-detail-card / .rp-card-title rules moved
 * VERBATIM into components/report/ReportDetailBody.vue — the payload
 * owns its states' styles now (the pane and the sheet render the same
 * body); the wide pane's pixels are unchanged */

/* boot error + link card */
/* C2 (fix-one-shell): the boot error is the shared ResourceState —
 * it carries its own grammar (centered watermark state with the h1,
 * the back link, Retry only when retryable); this only places it in
 * the report's uncapped, unpadded frame so it centers in the pane's
 * full height and scrolls on very short viewports */
.rp-boot-error {
  height: 100%;
  overflow-y: auto;
}
.rp-linkcard {
  display: flex;
  gap: var(--tor-space-3);
  margin: var(--tor-space-4);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
  height: fit-content;
}
.rp-linkcard-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.rp-linkcard-title {
  margin: 0;
  font-weight: 500;
  color: var(--color-text-primary);
}
.rp-linkcard-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  max-width: 44ch;
}
.rp-linkcard-open {
  margin-top: var(--tor-space-1);
  align-self: flex-start;
  color: var(--color-link-text);
}

/* ── LEFT ─────────────────────────────────────────────────────────── */
.rp-left {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  /* the split's ::before line IS the pane boundary now (a border here
   * would double the divider) */
  background: var(--color-bg-raised);
}

/* the LEFT-ONLY header (Allure nav style: 52px row of controls, then
 * the title block — never spanning the details pane) */
.rp-head {
  flex: none;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
/* ITEM 6 + ux-overhaul #7: the trail itself is the ONE crumb component
 * (components/nav/Breadcrumbs); this bar is the report's chrome — the
 * quiet strip over the headrow (context first, actions second). */
.rp-crumbbar {
  min-height: 28px;
  padding: 0 var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  overflow: hidden;
}
.rp-headrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2);
}
.rp-head-spacer {
  flex: 1;
}
.rp-back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 30px;
  padding: 2px 12px 2px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.rp-back:hover {
  background: var(--color-control-bg-hover);
}
/* fix-link-mode-default: the executor's self-hosted report chip —
   same control language as rp-back; a quiet secondary action */
.rp-extchip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 30px;
  padding: 2px 12px 2px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  text-decoration: none;
  white-space: nowrap;
}
.rp-extchip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-extchip:focus-visible {
  outline: 2px solid var(--color-border-focus, var(--color-border-strong));
  outline-offset: 1px;
}
.rp-back:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* [V3-0 follow-up] the .rp-iconbtn family (base + hover + disabled +
 * focus-visible, the latter split out of the combined rule above)
 * moved VERBATIM into ../styles/detail-chrome.css — the shared
 * list-pane chrome (same scoped-src pattern as the detail tabs). */

.rp-titleblock {
  padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2);
}
.rp-title {
  margin: 0 0 4px;
  font-size: var(--tor-text-md);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.rp-sub {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
  margin-bottom: 3px;
}
.rp-live {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--tor-live-pulse);
  font-weight: 500;
  font-size: var(--tor-text-xs);
}
.rp-dim {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rp-hidden-tag {
  color: var(--color-status-broken-text);
  font-size: var(--tor-text-xs);
  font-weight: 500;
}
.rp-meta {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.rp-ref {
  color: var(--color-text-secondary);
}
.rp-build {
  color: var(--color-link-text);
}
.rp-build:hover,
.rp-build:focus-visible {
  text-decoration: underline;
}

/* the scroll region: sections scroll away, the filter cluster sticks */
.rp-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
/* blocker #2's stale strip: sits between the header and the scroll
 * pane, full-width of the left pane, quiet (the component carries the
 * warning intent + retry; this only places it) */
.rp-stale {
  flex: none;
  margin: var(--tor-space-2) var(--tor-space-3) 0;
}
/* ── ITEM 2 (report-v3): the run-summary TAB strip — the L1 detail-tab
 * ── vocabulary (bottom-accent underline, quiet icons, Counter islands)
 * ── sized for the pane (the left column clamps at ~340px: tight gaps,
 * ── horizontal overflow never grows a scrollbar) */
.rp-pane-tabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-default);
  overflow-x: auto;
  scrollbar-width: none;
  flex: none;
  padding: 0 var(--tor-space-2);
  background: var(--color-bg-raised);
}
.rp-pane-tabs::-webkit-scrollbar {
  display: none;
}
/* M5 (fix-one-shell): the overflow affordance — the strip scrolls
 * with the bar hidden and the fade masks (keyed to data-scroll /
 * useScrollFades, the C3 pattern the defect detail ships) mark the
 * edge(s) that hold more tabs; smooth scroll is motion-safe only */
.rp-pane-tabs[data-scroll='start'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 24px);
}
.rp-pane-tabs[data-scroll='end'] {
  mask-image: linear-gradient(to left, transparent 0, #fff 24px);
}
.rp-pane-tabs[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 24px),
    linear-gradient(to left, transparent 0, #fff 24px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
@media (prefers-reduced-motion: no-preference) {
  .rp-pane-tabs {
    scroll-behavior: smooth;
  }
}
.rp-pane-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 7px 8px;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  white-space: nowrap;
  margin-bottom: -1px;
}
.rp-pane-tab:hover {
  color: var(--color-text-primary);
}
.rp-pane-tab[aria-selected='true'] {
  color: var(--color-intent-primary-text);
  border-bottom-color: var(--color-intent-primary-bg);
}
.rp-pane-tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the tab icon: quiet, never the selected accent (the label carries
 * state — the detail-strip law) */
.rp-pane-tab-icon :deep(.preact-island),
.rp-pane-tab-icon :deep(svg),
.rp-pane-tab-icon {
  display: inline-flex;
  color: var(--color-text-secondary);
}
.rp-pane-tab[aria-selected='true'] .rp-pane-tab-icon {
  color: var(--color-text-secondary); /* the icon stays quiet when selected */
}
.rp-pane-tab-label {
  min-width: 0;
}
/* the panel: height-capped so the tree keeps its room — long lists
 * (many properties, many attachments) scroll INSIDE, never push */
.rp-pane-panel {
  max-height: min(40vh, 320px);
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  scrollbar-width: thin;
}

/* the strip + the compact fold toggle: one row. At wide/narrow the
 * wrapper is a transparent block (the strip unchanged, pixel-stable);
 * at compact it flexes so the disclosure chevron stays pinned right
 * while the tabs scroll-fade under it */
.rp-pane-head {
  flex: none;
}
.rp-pane-fold {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  min-height: 36px;
  margin: 2px var(--tor-space-1) 2px 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.rp-pane-fold:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-pane-fold:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rp-pane-fold :deep(svg) {
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.rp-pane-fold[aria-expanded='true'] :deep(svg) {
  transform: rotate(180deg);
}
@media (max-width: 640px) {
  .rp-pane-head {
    display: flex;
    align-items: flex-start;
  }
  .rp-pane-head .rp-pane-tabs {
    flex: 1 1 auto;
    min-width: 0;
  }
  /* THE SUMMARY FOLD (R3 §2.4): the run-summary panel is COLLAPSED BY
   * DEFAULT at compact so the tree takes the pane's height. The CSS
   * owns the default (not a v-show) so the first compact paint is
   * already folded — the pre-mount frame never flashes the panel */
  .rp-pane-panel:not(.fold-open) {
    display: none;
  }
  /* B0-19: at compact the headrow keeps back · Overview · ⋮ — the
   * external chip yields its room (the ⋮ menu carries the link) */
  .rp-headrow .rp-extchip {
    display: none;
  }
}

/* summary section internals */
.rp-summary {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.rp-rate {
  display: flex;
  align-items: baseline;
  gap: 6px;
}
.rp-rate-n {
  font-size: var(--tor-text-xl);
  font-weight: 650;
  color: var(--color-text-primary);
  line-height: 1;
}
.rp-rate-n small {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.rp-rate-l {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.rp-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.rp-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.rp-chip b {
  color: var(--color-text-primary);
}
/* flaky chip: the amber unstable family (DESIGN.md law — never a status
 * hue, never neutral gray) — same tokens as the flakiness badge in Cases */
.rp-chip.flaky {
  color: var(--tor-status-unstable-text);
  background: var(--tor-status-unstable-bg-subtle);
  border-color: var(--tor-status-unstable-border);
}
.rp-chip.flaky b {
  color: var(--tor-status-unstable-text);
}
/* the Meta panel rides MetadataSection's own anatomy; two contextual
 * adaptations for this NARROW mount (the component's home is the wide
 * detail body; the pane panel is half the viewport at most):
 * — the kv grid pins to ONE column: the oracle's own ≤640px anatomy,
 *   which the pane's width would hit anyway — two columns here wrap
 *   every run-property key mid-word (keys like ci.duration_ms have no
 *   break points), the vision critic's pair finding
 * — the section's bottom hairline drops (the panel's own border-bottom
 *   already closes the block — no double rule) */
.rp-meta :deep(.meta-grid) {
  grid-template-columns: minmax(0, 1fr);
}
.rp-meta :deep(.meta-sec) {
  padding-bottom: 0;
  border-bottom: 0;
}
.rp-none {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rp-links {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rp-links a {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
  text-decoration: none;
}
.rp-links a:hover {
  text-decoration: underline;
}
.rp-defects {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
/* failures-by-reason rows (§4): the same list family as defects — one
 * row per reason, the representative message the identity, count and
 * first-seen as the meta, the whole row a button (drill-down) */
.rp-failures {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rp-fail {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 4px 6px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.rp-fail:hover,
.rp-fail:focus-visible {
  background: var(--color-control-bg-hover);
}
.rp-fail:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rp-fail-msg {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rp-fail-since {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.rp-inline-retry {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  padding: 1px 8px;
  cursor: pointer;
}
.rp-inline-retry:hover,
.rp-inline-retry:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-inline-retry:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rp-none.bad {
  color: var(--color-status-failed-text);
}
.rp-defects li {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--tor-text-xs);
  min-width: 0;
}
.rp-defect-state {
  flex: none;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-min);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  background: var(--color-control-bg);
  color: var(--color-text-muted);
}
.rp-defect-state.new,
.rp-defect-state.known {
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.rp-defect-state.fixed,
.rp-defect-state.verified {
  background: var(--color-status-passed-bg-subtle);
  color: var(--color-status-passed-text);
}
.rp-defect-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-link-text);
  text-decoration: none;
}
.rp-defect-title:hover {
  text-decoration: underline;
}
.rp-defects-all {
  color: var(--color-link-text);
  text-decoration: none;
  font-weight: 500;
}
.rp-defects-all:hover {
  text-decoration: underline;
}
.rp-attachments {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.rp-attachments li {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: var(--tor-text-xs);
  min-width: 0;
}
.rp-attachments a {
  color: var(--color-link-text);
  text-decoration: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
.rp-attachments a:hover {
  text-decoration: underline;
}
.rp-att-from {
  flex: none;
  margin-left: auto;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}

/* ── the STICKY filter cluster ────────────────────────────────────── */
.rp-controls {
  position: sticky;
  top: 0;
  z-index: 10;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  /* the filter cluster is a container so the quick row can collapse the
   * Sort-by trigger by PANE width (after-walk N2), not viewport — the
   * pane clamps at 340px while the page stays two-column to 980px */
  container-type: inline-size;
}

/* search bar: chips IN the bar (never loose chips outside it) */
/* the search row: THE unified filter (TorFilter brings its own 32px
 * shell + chips) + the tags menu button — the parity surface */
.rp-search {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
}
.rp-torfilter {
  flex: 1;
  min-width: 0;
  max-width: none;
}
/* the suggestion menu's message lane: one-line entries, ellipsized
 * (failure first lines run long), count right-aligned like the tags */
.rp-pop-sep {
  margin-top: 6px;
  padding-top: 6px;
  border-top: 1px solid var(--color-border-subtle);
}
.rp-pop-msg {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rp-search-tags {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.rp-search-tags:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-search-tags {
  color: var(--color-intent-primary-text);
}

/* the inline popover (tags menu, transition menu) */
.rp-pop {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 30;
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
  max-height: 46vh;
  overflow-y: auto;
}
.rp-pop-right {
  left: auto;
  width: max-content;
  min-width: 180px;
}
.rp-pop-hint {
  margin: 2px 4px 4px;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
.rp-pop-hint code {
  font-size: var(--tor-text-min);
}
.rp-pop-item {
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
.rp-pop-item:hover {
  background: var(--color-control-bg-hover);
}
.rp-pop-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rp-pop-item.active {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.rp-pop-tag {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: var(--tor-text-xs);
}
.rp-pop-label {
  flex: 1;
}
.rp-pop-check {
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
}

/* quick filters — NEVER wraps (after-walk N2): labels keep one line and
 * the Sort-by trigger collapses to icon+caret (see the container query
 * below) instead of stacking words into a 4-line row */
.rp-quick {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.rp-qbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 26px;
  padding: 1px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  white-space: nowrap;
  flex: none;
  cursor: pointer;
}
.rp-qbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-qbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rp-qbtn.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rp-qbtn:disabled {
  opacity: 0.45;
  cursor: default;
}
.rp-caret {
  /* 11px AUXILIARY (RECORDED USER RULING 2, reportTypeFloor ledger:
   * glyphs/carets) */
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.rp-qclear {
  margin-left: auto;
  border: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  flex: none;
  cursor: pointer;
}
.rp-qclear:hover {
  text-decoration: underline;
}
/* the 3-dot menu (P1-6): rp-pop vocabulary + the danger variant —
 * real buttons, WAI-ARIA menu keys handled in onMenuKeydown */
.rp-menuwrap {
  position: relative;
  display: inline-flex;
}
.rp-menu {
  min-width: 180px;
}
.rp-menu-item {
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
  padding: 6px 10px;
  cursor: pointer;
}
.rp-menu-item:hover:not(:disabled),
.rp-menu-item:focus-visible:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.rp-menu-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rp-menu-item:disabled {
  opacity: 0.45;
  cursor: default;
}
/* the destructive entry reads danger-red (P1-6) */
.rp-menu-item.danger {
  color: var(--color-status-failed-text);
}
.rp-menu-item.danger:hover:not(:disabled),
.rp-menu-item.danger:focus-visible:not(:disabled) {
  background: var(--color-status-failed-bg-subtle);
}

.rp-trans {
  position: relative;
  flex: none;
}

/* status counts row (awesome parity): label + FILLED count badge per
 * status — borderless chips; MULTI-SELECT (item 10): each picked
 * status carries its OWN on-state (accent band) — the single sliding
 * thumb is gone (it cannot represent a set) */
.rp-statusrow {
  position: relative;
  display: flex;
  align-items: center;
  gap: 2px;
  flex-wrap: wrap;
}
/* [V3-0 follow-up] the .rp-sbtn/.rp-badge family (the status filter
 * chips + their filled count badges, every variant) moved VERBATIM
 * into ../styles/detail-chrome.css (the shared list-pane chrome). */

/* inline Sort-by trigger (awesome's “Sort by: Order ⌄” link at the row's
 * right end) + its menu (the rp-pop vocabulary) */
.rp-sortwrap {
  position: relative;
  margin-left: auto;
  flex: none;
}
.rp-sortbtn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 24px;
  padding: 0 6px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  cursor: pointer;
}
/* the collapsed-trigger icon: hidden at full width, shown only inside
 * the squeezed container query below (N2) */
.rp-sortbtn .rp-sort-ico {
  display: none;
}
/* SQUEEZED PANES (after-walk N2): once the filter cluster's content
 * box drops below ~430px the full "Sort by Run order \u25be" trigger
 * no longer fits beside Retry/Flaky/Transition/Clear — collapse it to
 * icon + caret (the label rides title/aria-label, the menu still lists
 * every order) and tighten the row's rhythm so one line always holds */
@container (width < 430px) {
  .rp-quick {
    gap: 4px;
  }
  .rp-qbtn {
    padding-inline: 8px;
  }
  .rp-sortbtn .rp-sort-text {
    display: none;
  }
  .rp-sortbtn .rp-sort-ico {
    display: inline-flex;
  }
}
.rp-sortbtn:hover {
  text-decoration: underline;
}
.rp-sortbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rp-sort-pop {
  top: calc(100% + 4px);
}

/* the browser (tree / flat list) */
.rp-browser {
  min-height: 120px;
}
.rp-flatwrap {
  display: flex;
  flex-direction: column;
}
.rp-flat {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1);
  /* 120ms (ux-overhaul P2: the flat list swaps fast, it is a filter view) */
  animation: rp-fade-in var(--tor-motion-fast) var(--tor-ease-out);
}
@keyframes rp-fade-in {
  from {
    opacity: 0;
    transform: translateY(2px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

/* ── RIGHT: full-height details ───────────────────────────────────── */
.rp-right {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-primary);
}
/* [V3-0 follow-up] the .rp-rightbar rule moved VERBATIM into
 * ../styles/detail-chrome.css (the shared list-pane chrome). */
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
.rp-right-spacer {
  flex: 1;
}

/* confirm dialog */
.rp-confirm {
  width: min(440px, 92vw);
  padding: var(--tor-space-5);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-overlay);
}
.rp-confirm h2 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-md);
  font-weight: 600;
}
.rp-confirm p {
  margin: 0 0 var(--tor-space-4);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.rp-confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
}
.rp-btn {
  min-height: 30px;
  padding: 2px 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.rp-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.rp-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rp-btn.danger {
  background: var(--color-status-failed-bg);
  border-color: var(--color-status-failed-border);
  color: var(--color-status-failed-on-bg);
}
.rp-btn.danger:hover:not(:disabled) {
  background: var(--color-status-failed-bg-hover, var(--color-status-failed-bg));
}

/* full-size dialog: centered, details only, sensible max-width */
.rp-fullsize {
  display: flex;
  flex-direction: column;
  width: min(1100px, 94vw);
  max-height: 92dvh;
  border-radius: var(--tor-radius-pane);
  border: 1px solid var(--color-border-default);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
  overflow: hidden;
}
.rp-fullsize-bar {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.rp-fullsize-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rp-fullsize-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-6);
}

@media (prefers-reduced-motion: reduce) {
  .rp-flat,
  .rp-detail-body {
    animation: none;
  }
}
</style>

<style>
/* reduced motion, UNSCOPED (review fix 10): the two report dialogs
 * teleport to body — their naive-ui fade/mask transitions collapse to
 * instant state changes under prefers-reduced-motion. */
@media (prefers-reduced-motion: reduce) {
  .n-modal-container,
  .n-modal-mask,
  .n-modal-body-wrapper {
    transition: none !important;
    animation: none !important;
  }
}
</style>
