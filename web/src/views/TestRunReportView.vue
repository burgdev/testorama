<script setup lang="ts">
/**
 * TestRunReportView (openspec add-report-redesign): THE report — the
 * two-panel Allure-grade surface a testrun opens directly.
 *
 * URL LAW (proposal, verbatim user requirements):
 *   /projects/{p}/testruns/{id}/report/            nothing selected
 *   /projects/{p}/testruns/{id}/report/#<hash>     that result selected
 *   fix-report-tab-hash: the hash carries BOTH left-plane facts —
 *   #<rid> selects (the legacy form), #tab=<key> picks the run-summary
 *   tab, #<rid>&tab=<key> both; the grammar lives in lib/reportHash,
 *   one implementation shared with the legacy redirect.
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
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, storedKey } from '@/api/client'
import { swrApi } from '@/lib/reportCache'
import type {
  Counts,
  Defect,
  ListEnvelope,
  LiveEvent,
  ReportStatus,
  ResultItem,
  RunArtifactView,
  RunGlobalsSection,
  TestRunDetail,
  TestRunDetailEnvelope,
  TreeNode,
  TriageSuggestion,
  ViewerAttachmentLink,
} from '@/api/types'
import { absTime, humanBytes, humanDuration, relTime, runTimeFact } from '@/lib/format'
import { shortId } from '@/lib/entityId'
import { failText } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { canPinRun } from '@/lib/collab'
import { cloneChains, fromRsqlChains, isChip, isGroup, isListTerm, quoteValue, splitTopLevel, toRsqlChains, tokenToRsql, unquoteValue, walkTerms, type FilterToken } from '@/lib/rsql'
import TorFilter from '@/components/filter/TorFilter.vue'
import { awesomeStyleUrl } from '@/lib/reportStyles'
import { externalResultPath } from '@/lib/reportUrls'
import { dropPickHash, parseReportHash, pickKind, pickReportHash, selectionReportHash, summaryReportHash, tabReportHash } from '@/lib/reportHash'
import { flagValue, withFlags } from '@/lib/chromeFlags'
import { safeHref } from '@/lib/safeUrl'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'

import ComposedResultDetail from '@/components/report/ComposedResultDetail.vue'
import AttachmentChip from '@/components/report/AttachmentChip.vue'
import MetadataSection from '@/components/report/MetadataSection.vue'
import ResultsTreeSidebar from '@/components/report/ResultsTreeSidebar.vue'
import RunAttention from '@/components/report/RunAttention.vue'
import { LateDefectView, LateRegistryLane } from '@/components/late/parts'
import {
  buildUnifiedRows,
  defectBucket,
  matchesChips,
  matchesQuick,
  queueConfirmNeedsStrip,
  rowSearchText,
  sortValueOf,
  type RegistryChip,
  type UnifiedRow,
} from '@/components/defects/registryRows'
import {
  SPARK_RUNS,
  TIMELINE_IDS_CAP,
  type DefectTimelines,
} from '@/components/defects/overview/defectOverview'
import { useRegistryBulk } from '@/composables/useRegistryBulk'
import { useDeferredAction } from '@/composables/useDeferredAction'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import { useSplitWidth } from '@/composables/useSplitWidth'
import { provideShownAtt, useOverlayRoute } from '@/composables/useOverlayRoute'
import { useZen } from '@/composables/useZen'
import { useLiveList } from '@/composables/useLiveList'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import type { SignatureSuggestion } from '@/components/defects/signature'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import RunGlobalsFold from '@/components/report/RunGlobalsFold.vue'
import RunSwitcher from '@/components/report/RunSwitcher.vue'
import type { SwitchRun } from '@/components/report/runSwitcher.types'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import PaneTabStrip from '@/components/report/PaneTabStrip.vue'
import TreeNodeRow from '@/components/report/TreeNodeRow.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorStatusCount from '@/components/ui/TorStatusCount.vue'
import TorStatusCounts from '@/components/ui/TorStatusCounts.vue'
import MilestoneCombobox from '@/components/milestones/MilestoneCombobox.vue'
import ReportDetailBody from '@/components/report/ReportDetailBody.vue'
import TorResourceState from '@/components/ui/TorResourceState.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import Breadcrumbs from '@/components/nav/Breadcrumbs.vue'
import type { CrumbSegment } from '@/components/nav/breadcrumbs.types'
import { projectLabel } from '@/lib/nav'
import { useSpaceNav } from '@/lib/spaceNav'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import { useProjectsStore } from '@/stores/projects'
import { useRunContextStore } from '@/stores/runContext'
import { usePageNamesStore } from '@/stores/pageNames'
import { useAuthStore } from '@/stores/auth'
import { refusedSession, retryRefusedSession } from '@/lib/refusedSession'
import { useScrollFades } from '@/composables/useScrollFades'
import { useScrollFold } from '@/composables/useScrollFold'
import { useViewport } from '@/lib/viewport'
import { useVirtualList } from '@/lib/virtualList'
import { rowHeight, stepKey } from '@/components/report/treeRows'

const route = useRoute()
const router = useRouter()

/** the no-remount probe counter (§7.6): ds-report-zen reads it across
 *  zen toggles — a remount would build a fresh node without it */
let mountTotal = 0
const mountN = ref<string | null>(null)
/** zen (S6, §7.6): a ZEN_ROUTES surface — the toolbar writer + `f`/Esc/
 *  the exit pill through the shell; a no-op in bare (?nav=0 is embed).
 *  `zenOn` top-level so the template unwraps it (the vue-tsc catch) */
const zen = useZen()
const zenOn = zen.active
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
/** THE RUN OF THE ADDRESS (openspec fix-late-answers-and-order, item 3): the
 *  loaded detail only while it is the address's own. Whatever names the run,
 *  its state or its verbs reads this one; `run` keeps the former detail
 *  through a switch for the no-flicker law and the watchers */
const currentRun = computed(() => (run.value?.id === testrunId.value ? run.value : null))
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

/** THE REFUSED-SESSION STATE (openspec fix-report-viewer-session-cookie,
 *  design §4): the shell's loop guard latched it — this page arrived
 *  through the SSO return, a report fetch answered 401 (the api client
 *  dispatches tor:unauthorized before any caller catches — a swallowed
 *  fetch still bounces the shell), and the /api/v1/me probe says the
 *  session is LIVE. The exact copy (never the API-key hint — the
 *  session is valid), the 401's own correlation id (no id, no line),
 *  and exactly two actions: Retry (re-checks the session once, then
 *  re-runs the page's failed loads) and Sign out. Rendered INSTEAD of
 *  any redirect — and in place of the page's content (the state IS the
 *  page the reader is told about); a further 401 with a live session
 *  re-latches the guard and re-shows this state, never a redirect.
 */
const auth = useAuthStore()
const refusedCopy = {
  title: 'Signed in, but this page refused your session',
  guidance:
    'This looks like a server fault. Retry re-checks your session once; sign out and back in if it persists. Quote the correlation id when reporting this.',
}
const refusedState = computed(() => refusedSession.value)

/** Retry: clear the latch, probe the session ONCE, then re-run the
 *  page's failed loads (the boot fetch; a further 401 with a live
 *  session re-shows the state through the guard, never a redirect). A
 *  dead probe hands the reader to the honest door. */
async function retryRefused() {
  refusedSession.value = null
  const verdict = await retryRefusedSession()
  if (verdict === 'dead') {
    router.push({ name: 'login' })
    return
  }
  // the page's failed loads re-run: the boot fetch AND the report
  // mount's data path (the small read, whose 401 latched the state; the
  // search index only if a reader had asked for it)
  await fetchRun()
  void readMount()
  if (indexState.value !== 'idle') void fetchSearchIndex()
}

/** Sign out: the logout route, then the login door explicitly (the
 *  reader's own act, never an automatic pass). */
async function signOutFromRefused() {
  await auth.logout()
  router.push({ name: 'login' })
}

async function fetchRun(fresh = false) {
  const mySeq = ++bseq
  runLoading.value = true
  runError.value = null
  runStale.value = ''
  try {
    // THE RESULT CACHE (fix-report-overview item 6): the frozen detail
    // answers from the SWR cache instantly on reload (the server's
    // finished-run Cache-Control marks it); live runs always hit the
    // network (SSE true-ups). `fresh` (add-pin-to-cli-and-ui) is the
    // read-after-write road: a row a pin/unpin just changed cannot
    // serve its pre-write answer — neither this SWR tier nor the
    // browser's HTTP cache (the server's max-age stamp) may answer it.
    const env = await swrApi<TestRunDetailEnvelope>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}`,
      { params: showHidden.value ? { show: 'hidden' } : {}, cache: fresh ? 'no-store' : undefined },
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
    // THE ATTACHMENTS PICK is judged from now on (design 1): this run's
    // detail envelope landed, the globals with it — a waiting pick is
    // applied, a re-land that dropped its row clears it by a replace
    runLanded = true
    settleAttachmentPick()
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
  const c = currentRun.value?.counters
  return !!c && (c.failed > 0 || c.broken > 0)
})

/** THE DEFECTS TAB'S EMPTY COPY (fix-web-followups, design 5): the tab
 *  says what is true of THIS test run, never the registry's project-wide
 *  "No defects yet" (the "yet" promises defects to a finished clean run).
 *  Decided by the run's own counters: the clean run's fetch is skipped, so
 *  no request is made for it. The registry takes the pair for its
 *  UNFILTERED empty state alone (a search or a filter that finds nothing
 *  still reads "No matching rows"). The empty tab is reached only when
 *  BOTH feeds are empty (the run's defect rows AND its open suggestions),
 *  so nothing waits in the queue for these failures: the hint states the
 *  fact the empty tab proves. */
const defectsEmptyCopy = computed(() =>
  hasFailures.value
    ? { title: 'No defects in this test run', hint: 'None of its failures is linked to a defect.' }
    : { title: 'No defects in this test run', hint: 'No failures in this test run.' },
)

/** milestone assignment changed server-side (the combobox's write):
 *  the refetch carries the fresh assignment + its source back — a
 *  clear re-derives, so the server's answer is the truth to show */
function onMilestoneAssigned() {
  void fetchRun()
}

// --- the draggable split (add-report-refinements item 3; separator
//     unified add-report-ux-refinements item 1) -------------------------
// The shared TorSplitDivider carries the SEPARATOR (interaction + style,
// the --tor-split-* tokens); the WIDTH MODEL is the shared
// useSplitWidth composable (fix-case-view-parity P0-3: the same law
// as the case view + the defects registry — bounds, ±32px keys,
// per-user persistence, release-persist, reset-forgets, pane-true
// ResizeObserver) keyed under this surface's own localStorage id.
const rpEl = ref<HTMLElement | null>(null)
const {
  width: treeWidth,
  splitMax,
  min: SPLIT_MIN,
  onResize: onSplitResize,
  onKeyStep: onSplitKeyStep,
  onBound: onSplitBound,
  persist: persistSplit,
  reset: resetSplit,
} = useSplitWidth('tor.report.treeWidth', rpEl)

/** the grid: LEFT pane | the separator track | the detail (fills) —
 *  the ≤980px media query overrides the whole template (single column,
 *  divider hidden); the CSS var feeds only the two-column base rule. */
/** fix-defect-surfaces-2 (the owner's refinement): while the run's
 *  DEFECT detail owns the right plane at FULL width, the tree column
 *  collapses (the registry's full law — the list hides, the shell
 *  stays); maintained by the defect composition's watcher below */
const treeCollapsed = ref(false)
const rpColumns = computed(() =>
  treeCollapsed.value
    ? 'minmax(0, 1fr)'
    : `${treeWidth.value}px var(--tor-split-track) minmax(0, 1fr)`)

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
/** the same failure as thrown, for the Defects tab: its feeds are never
 *  asked over results that were not read (openspec fix-loading-states, R1) */
const { failure: resultsFailure, copy: resultsFailureCopy } = useErrorCopy('Defects unavailable')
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

/** a live wave is landing in the flat list: the rows it adds above the
 *  window must not move the reader (openspec improve-web-performance,
 *  ruling R2) */
let flatWaving = false
function waveIn(rows: ResultItem[]) {
  flatWaving = true
  results.value = rows
  // after the render the rows land in
  void nextTick(() => {
    flatWaving = false
  })
}

/** §8.5's client sort for a reveal merge: the pill's held rows join
 *  the rendered set IN THE ACTIVE ORDER (the server's own keys, the
 *  seq tiebreak included — orderParams' grammar, client-side) */
function sortLiveRows(rows: ResultItem[]): ResultItem[] {
  const dir = orderKey.value.endsWith(':desc') ? -1 : 1
  if (orderKey.value.startsWith('start:')) {
    return [...rows].sort((a, b) => (a.startMs - b.startMs || a.seq - b.seq) * dir)
  }
  if (orderKey.value.startsWith('name:')) {
    return [...rows].sort((a, b) => (a.name || a.stableKey).localeCompare(b.name || b.stableKey) * dir)
  }
  return [...rows].sort((a, b) => (a.duration - b.duration) * dir)
}

async function fetchResults(mode: 'boot' | 'live' = 'boot') {
  const mySeq = ++rseq
  // a LIVE true-up never swaps the list wholesale: updates settle in
  // place, arrivals land only at top-of-newest-first with the pointer
  // clear (§8.5 rows 1–2) — everything else waits in the pill
  const settleLive = (page: ResultItem[]) => {
    const verdict = liveList.classify(page, results.value)
    const merged = [
      ...results.value.map((r) => verdict.updates.find((u) => u.id === r.id) ?? r),
      ...verdict.land,
    ]
    return sameResults(results.value, merged) ? results.value : sortLiveRows(merged)
  }
  resultsLoading.value = true
  resultsStale.value = ''
  resultsFailure.value = null
  try {
    // THE RESULT CACHE (item 6): the frozen projection serves stale
    // instantly + revalidates behind the paint
    const env = await swrApi<ListEnvelope<ResultItem>>(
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
    const next = mode === 'live' ? settleLive(env.data) : env.data
    if (!sameResults(results.value, next)) {
      if (mode === 'live') {
        waveIn(next)
        invalidateSearchIndex()
      } else results.value = next
    }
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
    resultsFailure.value = err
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
//     vendored viewer's own search consumes; joined by result id). Asked
//     for by its readers alone (openspec improve-web-performance, R7): the
//     tag menu when it opens, a filter on a label when one is active ---------

interface IndexEntry {
  labels: string
  fullName: string
}
const searchIndex = ref(new Map<string, IndexEntry>())
const indexState = ref<'idle' | 'loading' | 'ready' | 'failed'>('idle')
/** true while the held (or coming) index answers for the run's results:
 *  one fetch for a run until its results change */
let indexFresh = false
let iseq = 0

async function fetchSearchIndex() {
  const mySeq = ++iseq
  indexFresh = true
  indexState.value = 'loading' // a map already held keeps answering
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
    indexState.value = 'ready'
  } catch {
    if (mySeq !== iseq) return
    indexFresh = false // the next ask asks again, and so does Retry
    indexState.value = 'failed'
  }
}

// --- the one small read of the report mount (R8) --------------------------------
//     the index was the only thing an arrival asked of the mount, so a mount
//     that refuses a live session would go unseen without this
let mseq = 0
/** a road asked for the read while the run had no result */
let mountOwed = false

async function readMount() {
  // a run with no result has nothing to serve there (a 404): the read waits
  // for the first one (openspec fix-false-claims-rest, R5). Here, the one
  // place the arrival, the switch and Retry all pass
  if (freshRunMeta.value) {
    mountOwed = true
    return
  }
  try {
    await api(`/testruns/${encodeURIComponent(testrunId.value)}/report/awesome/widgets/statistic.json`, {
      params: { ...showParams.value },
    })
  } catch {
    // a refusal has latched the standing state inside api(); any other
    // failure of this read shows nothing
  }
}

/** once per arrival, behind the report's own reads and after their paint */
function readMountBehind(reads: Promise<unknown>[]) {
  const mySeq = ++mseq
  void Promise.allSettled(reads).then(() => {
    requestAnimationFrame(() =>
      setTimeout(() => {
        if (mySeq === mseq) void readMount()
      }),
    )
  })
}
onBeforeUnmount(() => {
  mseq++ // the reader left: no read for a report nobody is on
})

// --- the run-summary TAB vocabulary (the hash grammar's keys) ------------------
// ITEM 2 (report-v3): v2's collapsible sections became a tab strip.
// OVERHAUL-TEST-DETAIL (the owner's layout law, the oracle's own
// section anatomy): the strip reads Tests / Meta / Defects /
// Attachments and the ACTIVE tab owns the FULL HEIGHT below the strip
// — the filter cluster and the tree render ONLY under Tests (the
// awesome report's own sidebar: Results · Global Attachments · Global
// Errors · Metadata each own the pane; our capped 320px panel above an
// always-on tree was the divergence). The RESULT section stays DROPPED
// (the header carries verdict + lifecycle + finish reason; its run
// links live on the Meta tab now). Anatomy = the L1 detail-tab
// vocabulary: a TorIcon registry name on every tab (Allure's glyphs —
// TrTabs parity), Counter islands.
type PaneTab = 'tests' | 'meta' | 'defects' | 'attachments'
const PANE_TABS: { key: PaneTab; label: string; icon: string }[] = [
  { key: 'tests', label: 'Tests', icon: 'list' },
  // META (fix-meta-tab, the owner's word): the run's properties —
  // Allure's own name for the surface is "Metadata" (the awesome i18n
  // key ui.metadata); the tab reads Meta per the owner's ruling.
  { key: 'meta', label: 'Meta', icon: 'info' },
  // DEFECTS: the run-scoped triage master-detail (this change) — the
  // run's defects + the merge-candidate suggestions, the tests of the
  // selected defect in the right plane
  { key: 'defects', label: 'Defects', icon: ENTITY_GLYPH.defects },
  // ATTACHMENTS: ONLY the run's globals (the owner: "Attachments
  // should only show Global Attachments") — attachments + captures
  // left, the clicked one previewing right; global errors fold below
  { key: 'attachments', label: 'Attachments', icon: 'attachment' },
]
const PANE_TAB_KEYS: readonly string[] = PANE_TABS.map((t) => t.key)

// --- selection: the #<result-hash> law -----------------------------------------

const selected = ref<ResultItem | null>(null)
// the tab's title names the selected test (openspec add-page-titles R4)
const pageNames = usePageNamesStore()
watchEffect(() => {
  const r = selected.value
  if (r) pageNames.set(r.id, r.name || r.fullName)
})
const selectedExtra = ref<ResultItem | null>(null) // fetch-by-id beyond the list
const selectLoading = ref(false)
const selectMissing = ref(false)
let sseq = 0

/** THE HASH GRAMMAR (fix-report-tab-hash): the hash carries BOTH
 *  facts of the report's left plane — the selected result (the
 *  #<rid> law) and the active run-summary tab — as &-joined segments
 *  (ONE implementation, lib/reportHash; ids are
 *  encodeURIComponent-escaped, so & and = never collide). Read it
 *  from the ROUTE object (review fix 1): router.push/replace({hash})
 *  never fires the window hashchange event (pushState semantics),
 *  and a route.hash watcher sees every hash change — SPA pushes,
 *  back/forward, and typed URLs alike. */
const parsedHash = computed(() => parseReportHash(route.hash, PANE_TAB_KEYS))

/** THE KIND RULE (fix-phone-tier-report-and-picker-defects, design 1): the
 *  URL carries ONE pick of EITHER kind and THE KIND IS THE ID's OWN GRAMMAR
 *  (lib/reportHash pickKind: a dfc_/sug_ id is the Defects tab's, a run
 *  artifact's bare id the Attachments tab's). EVERY reader judges the kind
 *  and a tab reads its own kind's pick alone: the two computeds below are
 *  what a reader of that kind sees in the URL — undefined when the URL
 *  carries no pick of it (none at all, or the other kind's) */
const defectPick = computed(() => {
  const pick = parsedHash.value.pick
  return pick && pickKind(pick) === 'defects' ? pick : undefined
})
const attachmentPick = computed(() => {
  const pick = parsedHash.value.pick
  return pick && pickKind(pick) === 'attachments' ? pick : undefined
})
/** THE STEP's PENDING PICK (design 4B: a step never closes the sheet): the
 *  writers apply the image at once (the payload never blinks between a
 *  step's write and its route), and the sheet's gate wants the image and
 *  the URL to AGREE — between the two the URL still carries the OLD pick,
 *  the gate opened false for a render, and the sheet's layer popped and
 *  re-pushed at every step below wide (two roots, the motion re-run, focus
 *  fallen to the new root: the arrow after a step was dead; the tip). The
 *  pending pick holds the gate from the write until the route lands (the
 *  hash watcher clears it; a navigation that settles without moving the
 *  route clears it too) */
const pendingPickId = ref('')
/** the pick the sheet's gate agrees with: the one a writer is still writing
 *  (it is about to be the URL's; the URL's own still reads the OLD pick until
 *  the route lands), else the URL's Defects-kind pick */
const gatedDefectPick = computed(() => {
  const pending = pendingPickId.value
  return (pending && pickKind(pending) === 'defects' ? pending : undefined) ?? defectPick.value
})
/** a pick's write under its gate: the image is applied before the call, the
 *  gate holds until the route lands (the two writers that hold it:
 *  onPickDefectRow, the row's pick and its step, and onDefectOpenDefect,
 *  the picked row's own change) */
function writePickHash(hash: string, mode: 'push' | 'replace') {
  void Promise.resolve(writeReportHash(hash, mode)).then(() => {
    pendingPickId.value = ''
  })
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
    // THE RESULT CACHE (item 6): the per-result lookup rides the same
    // finished-run SWR store (keyed by the exact filter URL)
    const env = await swrApi<ListEnvelope<ResultItem>>(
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
  // THE PICK's READERS ride every hash change (design 3; the second kind,
  // design 1): the URL's Defects-kind pick into the two refs with the
  // hand-off judged once the rows land; its Attachments-kind pick into the
  // attachment image once the run's detail envelope has landed
  onPickHashChange()
  onAttachmentPickHashChange()
  const rid = parsedHash.value.rid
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
 *  deep link would lose its maintainer flag mid-session). The same
 *  writer carries the TAB segment (fix-report-tab-hash): selection
 *  writes keep the hash's own tab beside the rid (canonical), tab
 *  interactions push the explicit segment. */
function writeReportHash(hash: string, mode: 'push' | 'replace') {
  // the `?fs=` rung DROPS on every hash write (the rung law carried
  // over from fix-attachment-back): selection/tab/summary interactions
  // happen with the fullscreens closed — a stale artifact flag never
  // rides a fresh selection entry. The open TAB belongs to its test
  // too (`?tab=`, improve-test-view-results-first), and so does the
  // step link (`?step=`): a write that selects another test, or
  // dismisses the one shown, drops both; the session flags and a write
  // about the same test keep them
  const otherTest = parseReportHash(hash, PANE_TAB_KEYS).rid !== parsedHash.value.rid
  const to = { hash, query: { ...route.query, fs: undefined, ...(otherTest ? { tab: undefined, step: undefined } : {}) } }
  return mode === 'push' ? router.push(to) : router.replace(to)
}

/** ── THE FULLSCREEN RUNGS (add-design-system S6, DESIGN §7.4/§7.8):
 *  ── the fullscreen family's open state IS the `?fs=` QUERY rung
 *  through composables/useOverlayRoute (the global CHROME_FLAGS
 *  grammar — the fix-attachment-back hash segments it replaces):
 *  `?fs=result:<rid>` is the full-size details dialog THIS view owns;
 *  `?fs=att:<id>` (AttachmentChip's preview), `?fs=trace:<rid>` and
 *  `?fs=desc:<rid>` (the detail's error/description artifacts) and
 *  `?fs=globals:<runId>` (RunGlobalsFold's full body) are the deep
 *  surfaces' own rungs on the same composable — every host can carry
 *  them, so the provide/inject contract is retired. Opening PUSHES
 *  (hardware Back pops the rung while the report stays), dismissing
 *  (X, Esc) drops the flag; the shared URL reopens the rung. The
 *  deep-link base entry (§7.3's first-entry rule) is the
 *  composable's own seed — the view-level replace+push dance it
 *  replaces lived here through fix-attachment-back. */
const overlay = useOverlayRoute()
provideShownAtt(overlay.overlay)

function selectResult(r: ResultItem, mode: 'push' | 'replace' = 'push') {
  selected.value = r
  selectedExtra.value = null
  selectMissing.value = false
  writeReportHash(selectionReportHash(r.id, parsedHash.value.tab, parsedHash.value.pick), mode)
}

function clearSelection() {
  selected.value = null
  selectedExtra.value = null
  selectMissing.value = false
  selectLoading.value = false
  writeReportHash(selectionReportHash('', parsedHash.value.tab, parsedHash.value.pick), 'replace')
}

// the ROUTE's hash drives selection (review fix 1): same-run pushes
// (history dots, same-run history rows) change route.hash without any
// hashchange event — this watcher is the one source of truth. The
// selected.id guard stops the echo of our own router.replace.
//
// THE FOLD (fix-web-followups, design 1): a route carrying BOTH a rid
// and the summary segment — a hand-made `#<rid>&summary` link; no
// write of the report produces it — settles on the selection's
// canonical hash by ONE replace. The fold reads the ROUTE here, after
// its navigation settled, and never the `selected` ref: the old
// `watch(selected)` fold ran between a selection's synchronous ref
// write and its pending push, read the PREVIOUS hash (`#summary`, no
// rid) and its replace superseded the push — the selection was lost
// and the history kept two identical bare-report entries (a dead
// Back). The watcher fires on CHANGE, so onMounted runs the fold once
// for a link that is the route at setup.
watch(
  () => route.hash,
  () => {
    // the route landed: a pending pick's gate is the URL's own now
    pendingPickId.value = ''
    // the pick's fold runs first: a summary segment beside a pick settles
    // in ONE replace (the pick's write drops it)
    if (!foldPickSegment() && !foldSummarySegment()) onHashChange()
  },
)

// ── THE SHEET POSTURE (fable Block 0 R3, §2.3/§2.4 the report row) ──
// Below the wide tier the right pane leaves the grid (R1's tree-only
// stopgap stays as the pane posture) and the selection — the #res_
// hash, the URL law — pushes the DETAIL SHEET: hardware Back pops the
// pushed hash and the sheet closes with zero new state. The sheet is
// open exactly when a result is selected. THE RUN-SUMMARY SHEET (the
// Overview button below the wide tier; S6 §7.8, the audit's "wrong
// history" row) is `#summary` — the SAME URL law: hardware Back
// closes it, the overview URL is shareable, and a selection takes the
// sheet over (the selection's canonical hash write drops the segment).
const { compact, wide } = useViewport()
const summarySheet = computed(() => parsedHash.value.summary)
/** THE PICK'S SHEET (fix-defects-tab-390-no-detail, design 2/4): below wide
 *  the URL's pick alone (the auto-pick is the wide pane's own), named by
 *  the tab's rows, on its own tab, with no test open — the report's ONE
 *  detail location in its sheet posture; the precedence is the wide
 *  plane's: an open test, then the pick, then the summary */
const pickSheetOpen = computed(
  () =>
    !wide.value &&
    paneTab.value === 'defects' &&
    !!gatedDefectPick.value &&
    defectSelectionId.value === gatedDefectPick.value &&
    !selected.value &&
    !selectLoading.value &&
    !selectMissing.value,
)
/** THE ATTACHMENTS PICK's SHEET (fix-phone-tier-report-and-picker-defects,
 *  design 1: the Defects tab's landed shape on the sibling tab): below wide
 *  the URL's Attachments-kind pick alone, named by the landed globals, on
 *  its own tab, with no test open — the same one detail location, carrying
 *  the wide plane's preview whole */
const attachmentSheetOpen = computed(
  () =>
    !wide.value &&
    paneTab.value === 'attachments' &&
    !!attachmentPick.value &&
    selectedAttachmentId.value === attachmentPick.value &&
    !selected.value &&
    !selectLoading.value &&
    !selectMissing.value,
)
/** the sheet waits for the full-size view to close: set by the window that
 *  turned below wide under it (the watcher sits beside `fullSize`) */
const sheetHeld = ref(false)
const sheetOpen = computed(
  () => !wide.value && !sheetHeld.value && (!!selected.value || selectLoading.value || selectMissing.value || pickSheetOpen.value || attachmentSheetOpen.value || summarySheet.value),
)

/** the summary segment folds away when the ROUTE carries a rid AND the
 *  flag (a hand-made link): one replace to the same hash without the
 *  segment. A selection under the sheet never needs it — its own
 *  canonical push (`selectionReportHash`) drops the segment — and the
 *  selection PUSHES over the sheet (the back law: Back from the detail
 *  reopens the run-summary sheet, a second Back lands on the bare
 *  report). Returns true when it replaced: the replace re-fires the
 *  hash watcher, which resolves the rid. */
function foldSummarySegment(): boolean {
  const { rid, tab, summary } = parsedHash.value
  if (!rid || !summary) return false
  writeReportHash(selectionReportHash(rid, tab, parsedHash.value.pick), 'replace')
  return true
}

const sheetTitle = computed(() =>
  pickSheetOpen.value || attachmentSheetOpen.value
    ? undefined // M11: a pick's sheet withholds the title — the payload's own heading is the one title (the chip's summary row)
    : selected.value || selectLoading.value || selectMissing.value
      ? (selected.value?.name || selected.value?.stableKey || 'Test details')
      : 'Overview',
)
const sheetLabel = computed(() =>
  attachmentSheetOpen.value
    ? 'Attachment preview'
    : pickSheetOpen.value
      ? 'Defect details'
      : selected.value || selectLoading.value || selectMissing.value
        ? 'Test details'
        : 'Run overview',
)
/** BACK NAMES ITS DESTINATION: a pick's sheet reads "‹ Defects" / "‹
 *  Attachments" (its own tab; the registry's own sheet); a test's sheet
 *  under a shown pick lands on that pick's sheet, so it reads the pick's
 *  tab too, else "Tests" (the owner: "Name where back goes") */
const sheetBackName = computed(() => (attachmentShown.value ? 'Attachments' : pickShown.value ? 'Defects' : 'Tests'))

/** every close path (the sheet's Back, Escape, the backdrop tap)
 *  routes here: a selection clears via the URL law, the summary sheet
 *  REPLACES its segment away (a dismissal, not a navigation — no
 *  history litter) */
function onSheetClose() {
  // selectLoading closes like a resolved selection (the review fix):
  // a sheet that opened for an in-flight deep link must dismiss even
  // though nothing resolved yet
  if (selected.value || selectMissing.value || selectLoading.value) {
    clearSelection()
    return
  }
  // the pick's sheet closes the same way, of either kind: its segment
  // REPLACED away (the sheet's Back, Escape and the backdrop all route here)
  if (pickSheetOpen.value || attachmentSheetOpen.value) {
    dismissPick()
    return
  }
  if (summarySheet.value) writeReportHash(summaryReportHash(false, parsedHash.value), 'replace')
}

/** the Overview button: at wide it IS the dismissal (the pane shows
 *  the overview); below wide there is no pane — the button PUSHES the
 *  run-summary sheet rung (`#summary`: Back closes it, the URL shares
 *  it). The dismissal also folds the tab-local master-detail
 * selections (a defect's test list / an attachment preview) — the
 * overview is the whole right plane. */
function onOverviewButton() {
  if (!wide.value) {
    if (!summarySheet.value) writeReportHash(summaryReportHash(true, parsedHash.value), 'push')
    return
  }
  // from 1024 this press removes the verb (overviewVerb): focus goes to
  // the back verb, which stays, never to the body
  backBtnEl.value?.focus()
  clearSelection()
  // the URL's pick of EITHER kind is replaced away (one segment) and the
  // wide auto-pick's image clears with it; the attachments image follows
  // its URL pick (the reader), cleared here the same way
  dismissPick()
  clearDefectSelection()
  selectedAttachmentId.value = ''
}

/** THE HONEST BACK (the owner's report 2026-11-17, the demo-proven
 *  break: "The back button does not work in a test run" — the entry
 *  posture URL has no hash and the button sat disabled). One level
 *  down per click, never disabled, and the bottom level is a
 *  DETERMINISTIC destination (the ui-shell back law — never
 *  router.back(), which is history roulette on a shared/pasted
 *  link): the project's runs list, the session flags riding along
 *  like every deterministic back in the family. */
function onBackButton() {
  if (selected.value || selectLoading.value || selectMissing.value) {
    clearSelection()
    return
  }
  if (defectDetailOwnsPlane.value) {
    // the Defects tab's own rung: a URL pick of ITS kind is replaced away;
    // the wide auto-pick (view state) clears its image alone, and an
    // attachments pick standing unshown under the tab stays (design 1)
    dismissDefectPick()
    return
  }
  if (attachmentShown.value) {
    // the Attachments tab's rung: the URL's pick is replaced away (a
    // dismissal is not a navigation), the image follows the reader
    dismissPick()
    return
  }
  void router.push({
    name: 'testruns',
    params: projectParams(project.value),
    query: showHidden.value ? { show: 'hidden' } : {},
  })
}

/* BACK NAMES ITS DESTINATION (fix-mobile-report-regressions task 6, the
 * owner: "Name where back goes"): the button reads like every mobile
 * shell's back affordance — the chevron plus the PLACE one level up, per
 * the honest-back ladder above (a test selection, a tab-local selection,
 * the runs list). The title says the sentence ("Back to test runs"); the
 * accessible name is backName below. */
const backLabel = computed(() => {
  if (selected.value || selectLoading.value || selectMissing.value) return attachmentShown.value ? 'Attachments' : pickShown.value ? 'Defects' : wide.value ? 'Overview' : 'Tests'
  if (defectDetailOwnsPlane.value) return 'Defects'
  if (attachmentShown.value) return 'Attachments'
  return 'Test runs'
})
/** THE WAY TO THE OVERVIEW STANDS ONCE (openspec improve-run-view R4).
 *  From 1024 up the verb renders only while the right pane shows something
 *  else and the back verb does not already lead there: a picked defect or
 *  attachment, or a test opened over one ("Test runs" reads over the
 *  overview itself). Below 1024 it is the one way to the sheet */
const overviewVerb = computed(
  () => !wide.value || (backLabel.value !== 'Overview' && backLabel.value !== 'Test runs'),
)
const backBtnEl = ref<HTMLButtonElement | null>(null)
const backTitle = computed(() => {
  switch (backLabel.value) {
    case 'Overview': return 'Back to the run overview'
    case 'Tests': return 'Back to the test list'
    // a test over a shown pick lands on the pick's detail; the pick's own
    // rung (of either kind: the wide auto-pick, the URL pick) on the list
    case 'Defects': return selected.value || selectLoading.value || selectMissing.value ? 'Back to the defect details' : 'Back to the defects list'
    case 'Attachments': return selected.value || selectLoading.value || selectMissing.value ? 'Back to the attachment preview' : 'Back to the attachments list'
    default: return 'Back to test runs'
  }
})
/** LABEL IN NAME (fix-result-a11y, WCAG 2.5.3): the name holds the word the
 *  verb shows. "Back to the defect details" does not hold "Defects" (nor the
 *  test list "Tests", nor the preview "Attachments"): there the word leads */
const backName = computed(() =>
  backTitle.value.toLowerCase().includes(backLabel.value.toLowerCase())
    ? backTitle.value
    : `${backLabel.value}: ${backTitle.value}`,
)

// --- filters ---------------------------------------------------------------------

/** MULTI-STATUS FILTER (add-report-refinements item 10): the status
 *  row is a SET. THE TOKEN LAW (fix-report-defects-ux task 5, the
 *  owner's ask 6: "add them as proper filter into the filter input"):
 *  the quick filters are REAL TOKENS in the search model — the
 *  status row, Failures, Retry and Flaky write chips into
 *  resultsFilter (the TorFilter bar re-renders from the same RSQL),
 *  and every derived read (the button on-states, the wire filter)
 *  parses the model back. One source of truth: what the bar shows is
 *  what filters. Transition stays a menu (the wire grammar has no
 *  transition field; the case-history derivation is client-only).
 *  Multiple statuses write ONE in= chip (`status=in=(failed,broken)`)
 *  so the set never ANDs into an empty match; the writers keep the
 *  chip in the LAST chain (AND), composing with a typed search. */
type StatusKey = 'failed' | 'broken' | 'passed' | 'skipped'
const STATUS_KEYS: readonly StatusKey[] = ['failed', 'broken', 'passed', 'skipped']

/** the model's filter chains, parsed once per read */
const filterChains = computed(() => fromRsqlChains(resultsFilter.value))

/** a chip's values (the == single value, or the in=/out= list) */
function chipValues(t: { op: string; value: string }): string[] {
  if (t.op === '=in=' || t.op === '=out=') return t.value.split(',').map((v) => v.trim()).filter(Boolean)
  return t.value === '' ? [] : [t.value]
}

/** THE ONE-FILTER-EDIT TRANSACTION (task 5): every quick-filter write
 *  lands as ONE resultsFilter assignment — a remove-then-append pair
 *  would double-fire the resultsWire watcher (two fetches where the
 *  first is seq-dropped: safe, but pure noise on the wire).
 *  Groups clone deep (fix-filter-blocks): edits inside brackets never
 *  touch the shared parse. */
function editFilter(mutate: (chains: FilterToken[][]) => void) {
  const list = cloneChains(filterChains.value)
  mutate(list)
  resultsFilter.value = toRsqlChains(list)
}

/** splice every chip matching a predicate, descending into group
 *  bodies (the quick-filter agreement law survives brackets); empty
 *  chains and emptied groups drop out at serialize time */
function dropChipsDeep(chains: FilterToken[][], match: (key: string) => boolean) {
  const sweep = (container: FilterToken[][]) => {
    for (let ci = container.length - 1; ci >= 0; ci--) {
      const chain = container[ci]!
      for (let ti = chain.length - 1; ti >= 0; ti--) {
        const t = chain[ti]!
        if (isChip(t) && match(t.key)) chain.splice(ti, 1)
        else if (isGroup(t)) sweep(t.group)
      }
      if (!chain.length) container.splice(ci, 1)
    }
  }
  sweep(chains)
}

/** drop every chip matching a predicate, then optionally append a
 *  predicate to the LAST chain (AND — a typed search composes) */
function replaceChips(match: (key: string) => boolean, append = '') {
  editFilter((list) => {
    dropChipsDeep(list, match)
    if (append) {
      const term = fromRsqlChains(append)[0]
      if (term) {
        if (list.length) list[list.length - 1]!.push(...term)
        else list.push([...term])
      }
    }
  })
}

const statusSet = computed(() => {
  const out = new Set<string>()
  walkTerms(filterChains.value, (t) => {
    if (isChip(t) && t.key === 'status')
      for (const v of chipValues(t)) out.add(unquoteValue(v))
  })
  return new Set(STATUS_KEYS.filter((k) => out.has(k)))
})
const statusActive = computed(() => statusSet.value.size > 0)

function writeStatusSet(next: Set<string>) {
  const keys = STATUS_KEYS.filter((k) => next.has(k))
  const append = keys.length === 1 ? `status==${keys[0]}` : keys.length > 1 ? `status=in=(${keys.join(',')})` : ''
  replaceChips((key) => key === 'status', append)
}

function toggleStatus(key: '' | StatusKey) {
  if (key === '') {
    writeStatusSet(new Set()) // Total excludes any selection — it clears
    return
  }
  const next = new Set(statusSet.value)
  if (next.has(key)) next.delete(key) // the last untoggle lands back on Total
  else next.add(key)
  writeStatusSet(next)
}

const retryOnly = computed(() => {
  let on = false
  walkTerms(filterChains.value, (t) => {
    if (isChip(t) && t.key === 'retry' && unquoteValue(t.value) === 'true') on = true
  })
  return on
})
const flakyOnly = computed(() => {
  let on = false
  walkTerms(filterChains.value, (t) => {
    if (isChip(t) && t.key === 'flaky' && unquoteValue(t.value) === 'true') on = true
  })
  return on
})
function toggleRetry() {
  replaceChips((key) => key === 'retry', retryOnly.value ? '' : 'retry==true')
}
function toggleFlaky() {
  replaceChips((key) => key === 'flaky', flakyOnly.value ? '' : 'flaky==true')
}
type TransitionKind = '' | 'new' | 'fixed' | 'regressed' | 'malfunctioned'
const transition = ref<TransitionKind>('')
/** THE DEFECT QUICK FILTER (task 3: "Should be a quick filter access"):
 *  cases with a defect mark in this run (confirmed defect or pending
 *  suggestion — the case-defect map). Client-derived like the
 *  transition filter (no wire field), so it rides the flat view. */
const defectOnly = ref(false)
function toggleDefectOnly() {
  defectOnly.value = !defectOnly.value
  // the filter reads the case marks: load them on first engagement
  // (the marks ride the defect surface's own budget, never the
  // settle fan-out) — the sequenced helper lands the feeds first
  // (fix round 2)
  if (defectOnly.value && !caseMarksLoaded) {
    caseMarksLoaded = true
    void onTestDefectsChanged()
  }
}
const transitionMenuOpen = ref(false)
const tagMenuOpen = ref(false)
/** the tags/messages menu's LAZY census feed: opening also ensures the
 *  failure census is loaded (the message suggestion lane reads it — the
 *  retired Failures tab's own lazy read, kept for the lane; it
 *  no-ops without failures, honoring the zero-failed-fetches law on
 *  route-less servers). The open state is TorPopover's own (the
 *  trigger's `tp.onClick` toggles it through v-model:open, and
 *  outside-close and Esc ride the same model), so the feed WATCHES the
 *  state: the button carries NO click handler of its own — a second
 *  `@click` beside `v-bind="tp"` merged into a listener ARRAY that
 *  naive-ui's Popover appendEvents calls as a function, and the click
 *  threw before either handler ran (design 3 of fix-web-red-set, errors
 *  1 to 3). */
watch(tagMenuOpen, (open) => {
  if (open && !failureGroups.value.length && !failuresLoading.value) void fetchFailureGroups()
})

/** THE FAILURES QUICK FILTER (the Failures tab's one-gesture
 *  equivalent — the owner: "failures we can just filter (and use flat
 *  view) which gives the same result"): one toggle sets the exact
 *  {failed, broken} status set (the in= token) AND switches the flat
 *  per-case view on; untoggling returns to Total (the empty set). On
 *  exactly when the set is exactly failed+broken — the Failed/Broken
 *  status buttons keep their own independent on-states beside it. */
const failuresQuick = computed(
  () => statusSet.value.has('failed') && statusSet.value.has('broken') && statusSet.value.size === 2,
)
function toggleFailuresQuick() {
  if (failuresQuick.value) {
    writeStatusSet(new Set())
    return
  }
  writeStatusSet(new Set(STATUS_KEYS.filter((k) => k === 'failed' || k === 'broken')))
  flatChoice.value = 'flat' // the per-case view: the census grouped by case
}

/** the status-TRANSITION quick filter's glyphs: Allure's own status-change
 *  marks under their REPORT-EXCEPTION names (the registry's `status-*`
 *  aliases — fix-icon-consistency F3; `regressed` is the DEFECT
 *  header's own regression marker, a different surface) */
const TRANSITIONS: { value: Exclude<TransitionKind, ''>; label: string; icon: string; hint: string }[] = [
  { value: 'new', label: 'New', icon: 'status-new', hint: 'First appearance of this case' },
  { value: 'fixed', label: 'Fixed', icon: 'status-fixed', hint: 'Passes now, failed or broken before' },
  { value: 'regressed', label: 'Regressed', icon: 'status-regressed', hint: 'Failed now, passed or broken before' },
  { value: 'malfunctioned', label: 'Malfunctioned', icon: 'status-malfunctioned', hint: 'Broken now, passed or failed before' },
]

/** THE WIRE HALF, CHAIN-AWARE (task 6, the OR bug): each OR-chain
 *  contributes its own ANDed wire part — the chain's message FTS
 *  predicates + its wire-filterable chips (status, retry, flaky,
 *  duration… the results grammar the server accepts on the tree and
 *  results endpoints); the chain parts join with ',' (the server
 *  grammar: AND binds tighter, chains are the top-level OR).
 *  THE MIXED-CHAIN LAW (fix round 1): a chain whose wire part is
 *  EMPTY (pure client dims — name/label words) makes the whole wire
 *  UNEXPRESSIBLE: joining only the other chains' parts would AND the
 *  client-only chain away (`name~login,status==failed` sent only
 *  status==failed and the fetch narrowed BELOW the union the client
 *  needs). Dropping to '' keeps the fetch unbounded and the
 *  chain-aware client matcher owns the narrowing — a superset, never
 *  a subset. Raw tokens ride verbatim (the server is the parser of
 *  record).
 *  BRACKETS (fix-filter-blocks): a group's wire part is the OR-join
 *  of its inner chains' wire parts, wrapped in parens — and the
 *  mixed-chain law applies RECURSIVELY: any unexpressible INNER chain
 *  empties the whole group part, and an empty group part empties the
 *  whole wire (the superset law holds at every depth). */
function chainWirePart(chain: FilterToken[]): string {
  const parts: string[] = []
  for (const t of chain) {
    if (isGroup(t)) {
      const innerParts = t.group.map(chainWirePart)
      if (innerParts.some((p) => !p)) return '' // the recursive law
      parts.push(`(${innerParts.join(',')})`)
      continue
    }
    if (!isChip(t)) {
      parts.push(t.raw) // typed RSQL rides verbatim
      continue
    }
    if (t.key === 'message' && t.value) {
      parts.push(`message~='${rsqlQuote(unquoteValue(t.value))}'`)
      continue
    }
    if (t.key === 'name' || t.key.startsWith('label.')) continue // client dims
    parts.push(tokenToRsql(t))
  }
  return parts.filter(Boolean).join(';')
}

/** the server-side half of the search model: rides BOTH the tree
 *  filter and the flat page fetch — the wire resolution is beyond any
 *  client page cap. Words/tags stay client derivations (flat mode
 *  replaces the tree for those). ANY unexpressible chain (an empty
 *  wire part) sends NO wire at all: the fetch must stay a superset of
 *  the union, never a narrowing of it. */
const resultsWire = computed(() => {
  const parts = filterChains.value.map(chainWirePart)
  return parts.some((p) => !p) ? '' : parts.join(',')
})

/** the wire half GROUPED for the tree filter: a top-level ',' under a
 *  ';' join would bind the quick-filter predicates into the FIRST
 *  chain only (AND binds tighter) — the parens keep the OR intact.
 *  Over-wrapping a comma inside an in= list is harmless (a one-term
 *  group is the same expression). */
const resultsWireGroup = computed(() => {
  const wire = resultsWire.value
  // wrap ONLY on a TOP-LEVEL comma (a comma inside an in=() list is
  // not an OR — the old includes(',') wrapped every in-list and the
  // canonical single-chain wire gained pointless parens)
  if (wire && splitTopLevel(wire, ',').length > 1) return `(${wire})`
  return wire
})

/** the server-side tree filter (RSQL over the results grammar): the
 *  model's whole wire half rides it — the status/retry/flaky quick
 *  tokens and the search's FTS dimensions are chips in the same RSQL
 *  now (task 5), composed per chain; the parens group keeps the OR
 *  chains intact under the join. Search words/transition stay client
 *  derivations over the flat set (flat mode replaces the tree). */
const treeFilter = computed(() => resultsWireGroup.value)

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
 *  land as real, individually removable chips. EXPLICIT RSQL rides
 *  through verbatim ONLY when it parses structurally (fix-filter-blocks
 *  review: typed brackets compose when every term is a chip or a
 *  group; an operator or paren inside an ordinary name — 'foo(bar)',
 *  'testFoo()' — no longer hijacks the text onto the wire, where the
 *  server would reject it; bare words and tags still map). A list the
 *  chip cannot hold (fix-filter-and-tree-addresses, R3) is a raw term
 *  that is explicit RSQL: it rides verbatim, never as words. */
function parsesAsRsql(text: string): boolean {
  let raw = false
  walkTerms(fromRsqlChains(text), (t) => {
    if (!raw && !isChip(t) && !isGroup(t) && !isListTerm(t.raw)) raw = true
  })
  return !raw
}

function searchGrammar(text: string): string {
  const trimmed = text.trim()
  if (/(==|!=|=gt=|=ge=|=lt=|=le=|=in=|=out=|~=|[()])/.test(trimmed) && parsesAsRsql(trimmed)) return trimmed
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
 *  dimensions the old text grammar parsed, now chip-backed and
 *  recursive into group bodies (an OR'd name inside a bracket still
 *  feeds the menu's active states) */
const searchTokens = computed(() => {
  const words: string[] = []
  const tags: string[] = []
  const messages: string[] = []
  walkTerms(filterChains.value, (t) => {
    if (!isChip(t)) return
    // tokens keep their typed case: the WIRE predicate and the chips
    // ride the original (the server FTS is case-insensitive); the
    // CLIENT pass lowercases at comparison (matchesSearch)
    if (t.key === 'name' && t.value) words.push(unquoteValue(t.value))
    else if (t.key.startsWith('label.') && t.value) tags.push(`${t.key.slice('label.'.length)}:${unquoteValue(t.value)}`)
    else if (t.key === 'message' && t.value) messages.push(unquoteValue(t.value))
  })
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

/** THE INDEX'S TWO READERS (R7): the tag menu while it is open, and a
 *  filter on a label. Each asks as it starts reading */
const labelFiltered = computed(() => searchTokens.value.tags.length > 0)
function askSearchIndex() {
  if (!indexFresh) void fetchSearchIndex()
}
watch([tagMenuOpen, labelFiltered], ([open, filtered], [wasOpen, wasFiltered]) => {
  if ((open && !wasOpen) || (filtered && !wasFiltered)) askSearchIndex()
})
/** the run's results changed: the held index no longer covers them. A
 *  reader at it now gets the new one; else the next ask fetches it */
function invalidateSearchIndex() {
  if (!indexFresh) return
  indexFresh = false
  if (tagMenuOpen.value || labelFiltered.value) void fetchSearchIndex()
}
watch(
  () => [run.value?.id, run.value?.counters?.total] as const,
  ([id, total], [wasId, wasTotal]) => {
    if (id === wasId && total !== wasTotal) invalidateSearchIndex()
  },
)

/** RSQL-quoting for the wire filter (the grammar's quoted-string
 *  escapes: backslash and the quote itself). */
function rsqlQuote(term: string): string {
  return term.replace(/\\/g, '\\\\').replace(/'/g, "\\'")
}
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

/** remove every chip matching a predicate filter (key + value), at
 *  every nesting depth */
function removeSearchTerm(match: (key: string, value: string) => boolean) {
  editFilter((list) => {
    const sweep = (container: FilterToken[][]) => {
      for (let ci = container.length - 1; ci >= 0; ci--) {
        const chain = container[ci]!
        for (let ti = chain.length - 1; ti >= 0; ti--) {
          const t = chain[ti]!
          if (isChip(t) && match(t.key, unquoteValue(t.value))) chain.splice(ti, 1)
          else if (isGroup(t)) sweep(t.group)
        }
        if (!chain.length) container.splice(ci, 1)
      }
    }
    sweep(list)
  })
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

/** THE CHAIN-AWARE CLIENT MATCHER (task 6, the OR bug): the wire
 *  grammar's exact semantics client-side — every chip in a chain must
 *  match (AND), any chain may match (OR). The old derivation
 *  flattened every OR-chain into one ANDed word set, so `name ~ a or
 *  name ~ b` matched NOTHING (the intersection of both words). The
 *  client dims (name/label/message) evaluate here; the quick-filter
 *  chips (status/retry/flaky) evaluate with their operator semantics;
 *  NUMERIC (duration/seq), BOOLEAN (latest/flaky_hint) and TEXT
 *  (id/stable_key/case_id/full_name/filename) chips evaluate exactly
 *  too — the MIXED-CHAIN LAW (fix round 1) drops the wire entirely
 *  when any chain is client-only, so these wire dims must hold on
 *  their own here or an unfiltered fetch would over-show. Date fields
 *  (start/stop/created) and testrun.* cross-refs stay wire-resolved
 *  (matched): their day-granular literals have no exact client parse,
 *  and they can only appear in an all-expressible filter (the fetch
 *  already narrowed under the same grammar). */
function chipMatches(r: ResultItem, t: FilterToken): boolean {
  if (isGroup(t)) return t.group.some((chain) => chain.every((x) => chipMatches(r, x))) // the recursive OR
  if (!isChip(t)) return true // raw RSQL: the server resolved it
  const v = unquoteValue(t.value)
  const opMatch = (actual: string): boolean => {
    const vals = chipValues(t).map(unquoteValue)
    switch (t.op) {
      case '!=': return actual !== v
      case '=out=': return !vals.includes(actual)
      case '=in=': return vals.includes(actual)
      default: return actual === v
    }
  }
  /** numeric comparison for the ms/seq fields: exact (strict decimals
   *  only — the grammar's number law) */
  const numMatch = (actual: number): boolean => {
    const n = Number.parseFloat(v)
    if (!Number.isFinite(n)) return true // a non-numeric literal: the server is the judge
    const vals = chipValues(t).map((x) => Number.parseFloat(unquoteValue(x)))
    switch (t.op) {
      case '=gt=': return actual > n
      case '=ge=': return actual >= n
      case '=lt=': return actual < n
      case '=le=': return actual <= n
      case '!=': return actual !== n
      case '=out=': return !vals.includes(actual)
      case '=in=': return vals.includes(actual)
      default: return actual === n
    }
  }
  switch (t.key) {
    case 'name': {
      if (!v) return true
      const name = (r.name ?? '').toLowerCase()
      const full = (r.fullName ?? searchIndex.value.get(r.id)?.fullName ?? '').toLowerCase()
      return name.includes(v.toLowerCase()) || full.includes(v.toLowerCase())
    }
    case 'message': {
      // the idempotent mirror of the wire's FTS: every phrase's terms
      // appear in the message text (case-insensitive), so a
      // mid-refetch row set stays honest and a wire-less fallback
      // never over-shows
      if (!v) return true
      const msg = (r.message ?? '').toLowerCase()
      const terms = v.toLowerCase().split(/\s+/).filter(Boolean)
      return !terms.length || terms.every((term) => msg.includes(term))
    }
    case 'status':
      return opMatch(r.status ?? 'unknown')
    case 'retry':
      return (v === 'true') === !!r.retryOf
    case 'flaky':
      return (v === 'true') === !!r.flaky
    case 'latest':
      return (v === 'true') === !!r.isLatest
    case 'flaky_hint':
      return (v === 'true') === !!r.flakyHint
    case 'duration':
      return numMatch(r.duration ?? 0)
    case 'seq':
      return numMatch(r.seq ?? 0)
    case 'id':
    case 'case_id':
    case 'stable_key':
    case 'full_name':
    case 'filename':
      return opMatch(String((r as unknown as Record<string, unknown>)[t.key] ?? ''))
    default: {
      if (t.key.startsWith('label.')) {
        if (!v) return true
        const entry = searchIndex.value.get(r.id)
        // until the index has this row's labels, the server's row stands
        // (R7: never an empty list while it loads or cannot be fetched)
        if (!entry && indexState.value !== 'ready') return true
        const labels = entry?.labels.toLowerCase() ?? ''
        return labels.includes(`${t.key.slice('label.'.length)}:${v}`.toLowerCase())
      }
      return true // wire-resolved (start/stop/created, testrun.*)
    }
  }
}

function matchesSearch(r: ResultItem): boolean {
  const chains = filterChains.value
  if (!chains.length) return true
  return chains.some((chain) => chain.every((t) => chipMatches(r, t)))
}

/** true when ANY client-side dim is active (the quick-filter chips are
 *  wire-expressible; the tree stays available under them) */
const modelFiltersActive = computed(
  () => searchActive.value || statusActive.value || retryOnly.value || flakyOnly.value,
)

const visibleList = computed(() => {
  let rows = results.value
  if (modelFiltersActive.value) rows = rows.filter(matchesSearch)
  if (transition.value !== '') rows = rows.filter((r) => transitionMap.value.get(r.caseId) === transition.value)
  if (defectOnly.value) rows = rows.filter((r) => caseDefectMap.value.has(r.caseId))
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
      (!modelFiltersActive.value || matchesSearch(row.result)) &&
      (transition.value === '' || transitionMap.value.get(row.result.caseId) === transition.value) &&
      (!defectOnly.value || caseDefectMap.value.has(row.result.caseId)),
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

const flatMode = computed(
  () => searchActive.value || transition.value !== '' || defectOnly.value || flatChoice.value === 'flat',
)
/** any filter, search or quick filter narrows the tests (the flat VIEW
 *  alone narrows nothing) */
const filtering = computed(
  () => searchActive.value || filterChains.value.length > 0 || transition.value !== '' || defectOnly.value,
)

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
  // the reader sees — one per case). THE PAGER COUNTS TESTS, never
  // attempts (openspec fix-false-facts R8): the tree's rows are each
  // test's last attempt, in the active order, and so is the pager's walk
  const visibleFlat = Array.isArray(visibleFlatRows.value) ? visibleFlatRows.value.map((r) => r.result) : []
  // a live retry waits in the pill while the pane still lists the attempt
  // before it: that row stays its test's place until the reader takes it
  // (a new order re-reads the set and the pill keeps its rows: a retry
  // already loaded no longer keeps the attempt before it)
  const loaded = new Set(results.value.map((r) => r.id))
  const heldPrior = new Set(liveList.pending.value.filter((r) => !loaded.has(r.id)).map((r) => r.retryOf))
  const isRow = (r: ResultItem) => r.isLatest || heldPrior.has(r.id)
  const visible = Array.isArray(visibleList.value) ? visibleList.value.filter(isRow) : []
  const list = flatMode.value
    ? visibleFlat
    : visible.some((r) => r.caseId === sel?.caseId)
      ? visible
      : results.value.filter(isRow)
  // an earlier attempt has no place of its own: it reads its test's
  let idx = sel ? list.findIndex((r) => r.id === sel.id) : -1
  if (sel && idx < 0) idx = list.findIndex((r) => r.caseId === sel.caseId)
  // R9: a page holding only a part of the run states the run's own count
  // of tests; under a filter it cannot know the number, so "+" (at least)
  const partly = resultsTotal.value > results.value.length
  const narrowed = filterChains.value.length > 0 || transition.value !== '' || defectOnly.value
  const total = partly && !narrowed ? (currentRun.value?.counters?.total ?? list.length) : list.length
  return {
    list,
    index: idx,
    total,
    totalText: `${total.toLocaleString()}${partly && narrowed ? '+' : ''}`,
    prev: idx > 0 ? list[idx - 1] : undefined,
    next: idx >= 0 && idx < list.length - 1 ? list[idx + 1] : undefined,
  }
})

function goNeighbor(dir: -1 | 1) {
  const { list, index } = pagerContext.value
  const target = list[index + dir]
  if (target) selectResult(target, 'replace') // stepping never piles entries
}

/** THE PICK'S SHEET keyboard (fix-defects-tab-390-no-detail, task 3.3):
 *  ← and → step the pick among the tab's listed rows, REPLACING, with the
 *  registry's guard (`DefectsView.vue` `onRightKeydown`: never in a field
 *  or a tab strip — those own their arrows). The wide pane's own arrows
 *  are its own contract, returned to the master, not absorbed here. */
function onPickSheetKeydown(e: KeyboardEvent) {
  const t = e.target as HTMLElement | null
  if (t?.closest('input, textarea, select, [contenteditable], [role="tab"], [role="tablist"]')) return
  if (e.key === 'ArrowLeft') goDefectNeighbor(-1)
  else if (e.key === 'ArrowRight') goDefectNeighbor(1)
}
/** the one sheet host's keyboard: the pick's sheet takes its own arrows,
 *  the test's sheet the panel's law below (unedited) */
function onSheetKeydown(e: KeyboardEvent) {
  if (pickSheetOpen.value) onPickSheetKeydown(e)
  else onPanelKeydown(e)
}

/** the pick's standalone link in the sheet (the registry's own ↗, its
 *  `openStandalone`): the defect subject's zen URL; a suggestion stays
 *  disabled exactly like the pane's button */
function openDefectStandalone() {
  if (!selectedDefect.value) return
  void router.push({
    name: 'defect-detail',
    params: { ...projectParams(project.value), defectId: selectedDefect.value.id },
    query: withFlags(route, { zen: flagValue(true), full: flagValue(true) }),
  })
}

/** the wide detail pane (its keydown host): the step's focus restore reads it */
const paneEl = ref<HTMLElement | null>(null)

/** THE FOCUS SURVIVES THE STEP (the sheet tier's law, the pane's too): the
 *  detail's bar is RE-CREATED when a step crosses kinds (a suggestion's view
 *  and a defect's are DefectView's two branches), and the focused verb's
 *  unmount drops the focus to the body — the key after such a step was dead
 *  (measured: → from a defect keeps the bar, ← back to the defect loses it).
 *  Once the step's render lands the pane puts the focus back on its close
 *  verb — only while the focus lies fallen on the body (a reader who moved
 *  it elsewhere is never pulled back), and only for a bounded wait: the new
 *  bar mounts behind its detail's fetch. */
function restorePaneFocus(): void {
  let tries = 0
  const attempt = (): void => {
    const pane = paneEl.value
    if (!pane || document.activeElement !== document.body) return
    const close = pane.querySelector<HTMLElement>('[data-testid="defect-close"]')
    if (close) {
      close.focus()
      return
    }
    tries += 1
    if (tries < 120) setTimeout(attempt, 25)
  }
  void nextTick(attempt)
}

/** keyboard: ←/→ prev/next test (the report reader's hands stay home) —
 *  and, while the Defects tab's detail owns the wide plane, THE TITLED KEYS
 *  ACT FROM THE PANE (fix-phone-tier-report-and-picker-defects, design 4:
 *  the registry's own posture, DefectsView.vue's onRightKeydown). The bar's
 *  titles promise "Previous row (←)", "Next row (→)", "Close the detail
 *  (Esc)" and "Full size: the whole content area (Shift+F)"; on the tip 80
 *  presses did nothing (the one keydown guarded on the selected test
 *  alone). ← and → step the pick, REPLACING (the back law); Escape runs the
 *  close ladder the close verb runs (the full-width state first, then the
 *  pick's dismissal); Shift+F toggles the detail's full width. The registry's
 *  guard keeps its shape — a field or a tab strip owns its arrows, and a
 *  field keeps its Escape — and an Escape a layer above consumed
 *  (defaultPrevented) never reaches the ladder. From the picked ROW the
 *  list keeps its keys: the handler is the pane's alone. With a test
 *  selected the pane keeps the test pager's law, unedited. */
function onPanelKeydown(e: KeyboardEvent) {
  const t = e.target as HTMLElement | null
  const inField = !!t?.closest('input, textarea, select, [contenteditable]')
  const inStrip = !!t?.closest('[role="tab"], [role="tablist"]')
  if (defectDetailOwnsPlane.value) {
    if (e.defaultPrevented) return
    if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
      if (inField || inStrip) return
      // the focus survives the step (restorePaneFocus above) when the step found it inside the pane
      const focusInPane = !!paneEl.value && paneEl.value.contains(document.activeElement)
      goDefectNeighbor(e.key === 'ArrowLeft' ? -1 : 1)
      if (focusInPane) restorePaneFocus()
    } else if (e.key === 'Escape') {
      if (!inField) onDefectDetailClose()
    } else if (e.shiftKey && (e.key === 'F' || e.key === 'f')) {
      if (!inField) defectDetailFull.value = !defectDetailFull.value
    }
    return
  }
  if (!selected.value) return
  // fields and the detail's TAB STRIP own their arrow keys (WAI-ARIA
  // tabs: ←/→ move between tabs) — the pager never fights them
  if (inField || inStrip) return
  if (e.key === 'ArrowLeft') goNeighbor(-1)
  else if (e.key === 'ArrowRight') goNeighbor(1)
}

// --- ITEM 2 (report-v3) → fix-report-tab-hash: the tab IS the hash -------------
// (the strip's anatomy + the PANE_TABS vocabulary live with the hash
// grammar in the selection section above — one grammar, one place.)
// The choice moved OUT of the session INTO the URL hash (the owner's
// report, verbatim: "Usually I want to start in Tests, except I was
// in another tab, moved somewhere else with a link and use the back
// button (or browser back) .. Maybe use #hash for tabs? (so I can
// send it also to someone)") — the per-project session pick is
// RETIRED (the key is never read again), and the hash is the single
// truth: a tab click PUSHES an entry (Back pops to the prior tab),
// a shared #tab=<key> opens that tab, and a run opened with no tab
// hash lands on Tests — ALWAYS, never a restored stale pick.

/** THE FRESH-RUN META LAW (fix-meta-tab, kept under the hash law): a
 *  run with ZERO results opens its run-summary panel on Meta — the
 *  run already carries its executor/environment properties at upload
 *  start (the never-blank-mid-flight law), while Tests is a panel
 *  about results that do not exist yet (the oracle has no answer
 *  either — awesome 404s a resultless run outright). Under the hash
 *  law the auto-pick is the NO-tab-segment DEFAULT: it never writes
 *  the hash (an automatic default is not a navigation), results
 *  landing flip the default back to Tests exactly once (re-derived
 *  with the counters — automatic), and the moment the URL carries a
 *  tab segment the pick outranks the law (an explicit Tests on a
 *  fresh run stays Tests). */
const freshRunMeta = computed(
  () => run.value?.id === testrunId.value && (run.value.counters?.total ?? 0) === 0,
)

/** the mount's read owed, made once when the first result lands (R5). A
 *  switch fells freshRunMeta too, and is no first result: the other run's
 *  arrival makes its own one read */
watch([freshRunMeta, testrunId], ([empty, id], [, former]) => {
  if (id !== former) mountOwed = false
  else if (!empty && mountOwed) {
    mountOwed = false
    void readMount()
  }
})

/** THE TAB HASH LAW: the active tab IS the hash's `tab` segment
 *  (lib/reportHash); no segment → the default — Tests, ALWAYS,
 *  except the fresh-run law's Meta default above. parseReportHash
 *  validates the segment against PANE_TAB_KEYS (unknown values read
 *  as no param) — the cast only re-narrows what the parser already
 *  guaranteed. */
const paneTab = computed<PaneTab>(() =>
  (parsedHash.value.tab ?? (parsedHash.value.pick ? pickKind(parsedHash.value.pick) : freshRunMeta.value ? 'meta' : 'tests')) as PaneTab)

/** the viewer's explicit choice (click or arrow key): the interaction
 *  PUSHES the explicit tab segment (the back law — Back pops to the
 *  prior tab; even Tests rides explicit, or the zero-results default
 *  would read it back as Meta), and an open selection keeps its rid
 *  beside the segment (a tab switch is not a dismissal) */
function pickPaneTab(key: PaneTab) {
  writeReportHash(tabReportHash(key, parsedHash.value.rid, parsedHash.value.pick), 'push')
}

/** the strip's TAB DEFS for the shared PaneTabStrip (counts ride the
 *  badges — hidden when 0, the report's own law). THE DEFECTS TAB
 *  carries the TWO-NUMBER badge (fix-mobile-parity-2, the owner's
 *  report 3): defects · suggestions from BOTH feeds' page.total —
 *  never the capped row lengths (DEFECT_FETCH_CAP/
 *  RUN_SUGGESTION_CAP undercounted a busy run to "2"). */
const paneTabDefs = computed(() =>
  PANE_TABS.map((t) => ({
    ...t,
    count: paneTabCount(t.key),
    lanes:
      t.key === 'defects'
        ? { defects: defectsTotal.value, suggestions: runSuggestionsTotal.value }
        : undefined,
  })),
)

/* ── fix-mobile-report: the compact filter band's touch-scroll rows ──
 * The owner's ask 3: "The quick filters are cut off, make them
 * scrollable with touch." The quick row and the status row become
 * horizontal scroll strips (overflow-x auto + snap, the CSS below)
 * and wear the SAME edge-fade affordance as the pane tabs — the
 * cuts at 390px ("Transition…" clipped mid-word) become swipes. */
const quickRowEl = ref<HTMLElement | null>(null)
const quickFade = useScrollFades(quickRowEl)
/* THE STATUS ROW IS THE GROUP (fix-report-overview §5.3): the row is
 * a TorStatusCounts with overflow=scroll — the scroller IS the group
 * element, so the fade composable reads the group's exposed el */
const statusGroup = ref<InstanceType<typeof TorStatusCounts> | null>(null)
const statusFade = useScrollFades(computed(() => statusGroup.value?.rowEl ?? null))
/** the status row's counts, the group's width ladder: the counters of the
 *  run this address names, zeros until it has answered */
const statusCounts = computed<Counts>(() => {
  const c = readCounters.value
  return {
    failed: c?.failed ?? 0,
    broken: c?.broken ?? 0,
    passed: c?.passed ?? 0,
    skipped: c?.skipped ?? 0,
    unknown: c?.unknown ?? 0,
    total: c?.total ?? 0,
    flaky: c?.flaky ?? 0,
  }
})

/* ── fix-mobile-report ask 1: HEADER INFO COLLAPSES ON SCROLL ──
 * "Not many tests visible, when scrolling down remove header info
 * (2nd image)." The tests pane is the report's scroll surface; once
 * the reader scrolls it past 32px the run's title/status/meta block
 * folds away (max-height + opacity, never display — the sticky
 * cluster below keeps its geometry) and the tree wins the viewport.
 * Scrolling back to the top (under 8px) restores it. The OTHER panes
 * (Meta / Defects / Attachments) never fold: they scroll their own
 * bodies under the same header and their content is the info itself.
 * fix-mobile-parity-2: the fold now lives in ONE composable
 * (useScrollFold — the guarded position fold: 32/8 hysteresis + the
 * range guard against the short-list flip-flop, snap-not-animate);
 * the defects lane (RegistryLane) wears the same law.
 * fix-mobile-report-regressions task 8 (the owner: "Animate the header
 * 'collapse/hide' on scroll" + "it jumps between this two states"):
 * the guard reads the MEASURED head height (the 96px guess was 7px
 * short at 390 — the band between them flipped on every scroll event),
 * and the height's snap is dressed as motion below (foldSlide). */
const testsPaneEl = ref<HTMLElement | null>(null)
const titleBlockEl = ref<HTMLElement | null>(null)
const { folded: rpScrolled, onScroll: onTestsPaneScroll } = useScrollFold(testsPaneEl, {
  // what the fold returns to the pane is the WHOLE title row: the
  // primitive's (the h1's box) and this block's tail (the sub row and the
  // fact line), both folding together (it is showing whenever this is
  // read — the composable measures pre-fold)
  frees: () =>
    (rpEl.value?.querySelector<HTMLElement>('.tor-pane-header-titlerow')?.getBoundingClientRect().height ?? 0) +
    (titleBlockEl.value?.getBoundingClientRect().height ?? 0),
})

/* THE FOLD'S SLIDE (task 8): layout never animates (L11) — the head's
 * height snaps, and the tab strip + the panes below it (everything the
 * snap moved) START where they were and transform to where they now
 * lay out: the FLIP law, transform only, the fast tier's duration off
 * the motion tokens. Measured in the watcher's pre-flush (the DOM still
 * shows the previous state, transform included — a fold reversed
 * mid-slide starts from where the reader last saw it). Reduced motion
 * gets the bare snap: the tokens re-step the fade, the slide is skipped
 * (§6.3). */
const prefersReducedMotion = () =>
  typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches
let foldSlideTimer: ReturnType<typeof setTimeout> | undefined
function foldSlideDone() {
  clearTimeout(foldSlideTimer)
  foldSlideTimer = undefined
  const root = rpEl.value
  if (!root) return
  root.classList.remove('rp-fold-from', 'rp-fold-to')
  root.style.removeProperty('--rp-fold-dy')
}
watch(rpScrolled, async () => {
  const root = rpEl.value
  const paneHead = root?.querySelector<HTMLElement>('.rp-pane-head')
  const panes = root?.querySelector<HTMLElement>('.rp-tabpanes')
  if (!root || !paneHead || !panes || prefersReducedMotion()) return
  // FIRST: the panes' on-screen top before the class lands (a fold
  // reversed mid-slide therefore starts from where the reader last saw
  // the panes — the transform is part of the rect)
  const first = panes.getBoundingClientRect().top
  await nextTick()
  // a newer slide may own the classes by now: resetting here is what
  // keeps ONE slide alive (the runs resume in trigger order)
  foldSlideDone()
  // LAST: after the snap, transform cleared — this is pure layout
  const last = panes.getBoundingClientRect().top
  const dy = first - last
  if (Math.abs(dy) < 1) return
  root.style.setProperty('--rp-fold-dy', `${dy}px`)
  root.classList.add('rp-fold-from')
  void paneHead.offsetWidth // commit the start position before it moves
  root.classList.remove('rp-fold-from')
  root.classList.add('rp-fold-to')
  // the fast tier is 120ms; the margin covers a throttled frame
  foldSlideTimer = setTimeout(foldSlideDone, 220)
})

function onPaneTabClick(key: PaneTab) {
  pickPaneTab(key)
  // a tab SWITCH folds the LEFT tab's own master-detail selection (its
  // panes belong to it); ENTERING a tab keeps whatever its feed picked
  // (re-clicking the active tab is no switch at all). THE DEFECTS PICK IS
  // URL STATE (fix-defects-tab-390-no-detail, design 3): leaving the tab
  // KEEPS it standing unshown — no sheet below 1024, the plane back to its
  // own payload at wide — and its detail returns with the tab. THE
  // ATTACHMENTS PICK IS URL STATE TOO (fix-phone-tier-report-and-picker-
  // defects, design 1): leaving its tab keeps it the same way (unshown: no
  // sheet below 1024, the plane the other tab's; its preview returns)
  // THE DEFECTS FLUSH (fix-defect-tab-ux, the owner's report 2: "It
  // always takes some time until I see the defects"): the tab data
  // rides a trailing debounce behind run+results — when the viewer
  // OPENS the Defects tab with the fan-out still pending, it fires
  // NOW (the numbers named this pause: the endpoints answer in
  // single-digit ms; the 250ms wait was the whole of it)
  if (key === 'defects') flushTabData()
}

/** the tab badges (TrTabs parity — Counter islands; hidden when 0):
 *  Tests = the run's result total, Meta = properties, Defects /
 *  Attachments = their row counts (defects + suggestions, the globals
 *  attachments + captures). */
function paneTabCount(key: PaneTab): number {
  switch (key) {
    case 'tests':
      return readCounters.value?.total ?? 0
    case 'meta':
      return propRows.value.env.length + propRows.value.executor.length + propRows.value.rest.length
    case 'defects':
      // superseded by the two-number lanes badge (paneTabDefs above);
      // the switch stays total for the strip's shared type
      return 0
    case 'attachments':
      return globalAttachmentRows.value.length + globalCaptureRows.value.length + globalErrorRows.value.length
  }
}

/** what the status pills and the Tests badge may state (openspec
 *  fix-loading-states, R1): the counters of the run this address names, once
 *  it has answered; before that a pill holds no number and takes no click.
 *  The total is the run's alone: the results' answer counts attempts */
const readCounters = computed(() => (run.value?.id === testrunId.value ? run.value.counters : null))
// the pass-rate figure lives on the OVERVIEW (the right plane) since
// the tab layout law retired the Summary panel — RunOverviewView
// computes it through the same shared passRatePct

const propRows = computed(() => {
  const props = currentRun.value?.properties ?? {}
  const entries = Object.entries(props).sort(([a], [b]) => a.localeCompare(b))
  const env = entries.filter(([k]) => k.startsWith('env.') || k.startsWith('environment.'))
  const executor = entries.filter(([k]) => k.startsWith('executor.') || k.startsWith('build.'))
  const rest = entries.filter(
    ([k]) =>
      !k.startsWith('env.') &&
      !k.startsWith('environment.') &&
      !k.startsWith('executor.') &&
      !k.startsWith('build.'),
  )
  return { env, executor, rest }
})

/** the Meta tab's SECTIONS (the owner: "Meta shows Envs and Executor,
 *  full height"): MetadataSection's `name → values` shape, grouped —
 *  Environments (env.* prefix-stripped), Executor (executor. and
 *  build. keys — the oracle lists executor first), Other (the rest,
 *  raw-keyed). */
const metaStrip = (k: string) => k.replace(/^env\.|^environment\./, '')
const metaRow = (k: string) => ({ name: metaStrip(k), values: [currentRun.value?.properties?.[k] ?? ''] })
const metaEnvRows = computed(() => propRows.value.env.map(([k]) => metaRow(k)))
const metaExecutorRows = computed(() => propRows.value.executor.map(([k]) => metaRow(k)))
const metaOtherRows = computed(() => propRows.value.rest.map(([k]) => metaRow(k)))

// the executor's build identity (add-run-identity-labels): build.order
// is the CI run number testo watch captures (GITHUB_RUN_NUMBER,
// BUILD_NUMBER, CI_JOB_ID) — the run's sequence identity. Surfaced as a
// header chip (the Meta tab lists it as a property row either way).
const buildOrder = computed(() => {
  const v = currentRun.value?.properties?.['build.order']
  return v && v.trim() !== '' ? v.trim() : null
})
// build.url is INGESTED executor data (whatever the CI published) —
// the chip's anchor binds it through safeHref; an unsafe scheme
// (javascript:, data:) never reaches an href and the chip falls back
// to the plain span (fix round; adversarial test in testRunReport.spec)
const buildUrl = computed(() => {
  const v = currentRun.value?.properties?.['build.url']
  return v && v.trim() !== '' ? v.trim() : null
})

// THE COMMIT CHIP (add-project-git-link, design §6.2): the detail's
// `commit` link THE PROJECT'S REPOSITORY BUILT, with the builder's
// `value` — a deployment template of that name wins the link and
// carries none, so then NO chip (its link stays in the Links section);
// a sha without a destination is a property row on the Meta tab, never
// a head fact. The chip is the value's first seven characters bound
// through safeHref; a refused URL renders no chip either.
const commitLink = computed(() => {
  const links = currentRun.value?.links ?? []
  return links.find((l) => l.name === 'commit' && !!l.value && !!l.url) ?? null
})
const commitHost = computed(() => {
  if (!commitLink.value) return ''
  try {
    return new URL(commitLink.value.url).host
  } catch {
    return ''
  }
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
/** THE DEFECTS FEED'S WHOLE-SET TOTAL (fix-mobile-parity-2, the
 *  owner's report 3: "show both numbers .. (similiar to
 *  navigation)"): the tab's defect number reads page.total — the
 *  honest whole-set figure — never the loaded row length (the feed
 *  caps at DEFECT_FETCH_CAP; a 2-vs-140 undercount was the report). */
const defectsTotal = ref(0)
const defectsLoading = ref(false)
/** a filter-parse 400 (the server is the parser of record): shown
 *  INLINE in the tab's filter bar (the TorFilter error line, the
 *  registry's own law), never as a failed tab */
const defectsFilterError = ref('')
let dseq = 0
const DEFECT_FETCH_CAP = 60
/** THE LANDED FLAGS (fix-defects-tab-390-no-detail, design 5 hazard 6):
 *  the two feeds land apart (`fireTabData` fires both, independently), so
 *  a deep-linked pick's departure is judged only once BOTH have landed
 *  for this run — until the pick's OWN feed has landed its row is not
 *  "left". Reset on a run switch; a failed fetch is no landing. */
let defectsLanded = false
let queueLanded = false

/** THE RUN EACH FEED WAS READ FOR (openspec fix-loading-states, R1): the
 *  id taken when the read was asked, set when the feed answers or fails, or
 *  when the run's own counters say no failure. Until the run and both feeds
 *  are this address's, the tab's placeholder stands: no "none", no chip */
const defectsReadFor = ref('')
const queueReadFor = ref('')
const defectsUnread = computed(
  () =>
    run.value?.id !== testrunId.value ||
    defectsReadFor.value !== testrunId.value ||
    queueReadFor.value !== testrunId.value,
)
/** THE FEEDS' FAILURES (openspec fix-late-answers-and-order, item 5): each
 *  kept as thrown until its feed answers, so a failed feed never reads as an
 *  empty one */
const { failure: defectsFailure, copy: defectsFailureCopy } = useErrorCopy('Defects unavailable')
const { failure: queueFailure, copy: queueFailureCopy } = useErrorCopy('Suggestions unavailable')
/** the filter and search the defect rows were read under (the queue's read
 *  has neither): a failed read under another drops them */
let defectsRowsKey = ''
/** a failed feed that holds no row states no number either */
const defectsCountsUnread = computed(
  () =>
    (defectsFailure.value !== null && !defectsRows.value.length) ||
    (queueFailure.value !== null && !runSuggestions.value.length),
)

/** THE RUN-SCOPED STRUCTURED FILTER (the owner: "similar filter than
 *  on the defect page"): the SAME defects context TorFilter the
 *  registry mounts (status / category / testcase / testrun), scoped
/* The run scope, non-removable: the viewer's filter ANDs INSIDE the
 * scope, never beside it. The grammar binds `;` tighter than `,`, so a
 * top-level OR in the viewer's filter must be parenthesized or its
 * second chain would escape the scope (the review's adversarial case:
 * `testrun==X;a==1,b==2` parses as `(testrun==X AND a==1) OR b==2`). */
const defectFilter = ref('')
const defectsWire = computed(() => {
  const scope = `testrun==${testrunId.value}`
  const f = defectFilter.value.trim()
  if (!f) return scope
  // Parenthesize only when a top-level OR could escape; a plain AND
  // chain composes without parens (the existing spec pins that wire).
  return f.includes(',') ? `${scope};(${f})` : `${scope};${f}`
})

async function fetchDefects() {
  const mySeq = ++dseq
  const asked = testrunId.value
  defectsFilterError.value = ''
  // no failures to triage, or the flat set still belongs to the
  // PREVIOUS run (an occurrence cannot exist in a run without a
  // failure). The early-return paths CLEAR rows + loading: they are
  // the CURRENT owner — a superseded in-flight call's finally is
  // seq-guarded out (a stuck "Loading defects…" was the review round's
  // catch)
  if (!hasFailures.value || resultsRun.value !== testrunId.value) {
    defectsRows.value = []
    defectsTotal.value = 0
    defectsLoading.value = false
    defectsFailure.value = null
    // this run's own counters say no failure: the feed LANDED empty (the
    // pick's hand-off reads it); the previous run's flat set is no landing
    if (run.value?.id === testrunId.value && !hasFailures.value) {
      defectsLanded = true
      defectsReadFor.value = asked
      settlePick()
    }
    return
  }
  defectsLoading.value = true
  const readUnder = `${defectsWire.value}\n${defectSearch.value}`
  try {
    const res = await api<ListEnvelope<Defect>>(`/api/v1/projects/${encodeURIComponent(project.value)}/defects`, {
      params: {
        filter: defectsWire.value,
        state: 'all',
        limit: DEFECT_FETCH_CAP,
        ...(defectSearch.value ? { q: defectSearch.value } : {}),
      },
    })
    if (mySeq !== dseq) return // a newer call owns the rows
    defectsRows.value = [...res.data].sort((a, b) => b.updatedAt - a.updatedAt)
    defectsTotal.value = res.page?.total ?? res.data.length
    defectsRowsKey = readUnder
    defectsFailure.value = null
    // THE SETTLE (fix-defects-tab-390-no-detail, design 4): the URL's
    // pick into the refs, the hand-off over BOTH feeds, the wide pane's
    // own auto-pick — one function, read after either feed lands
    defectsLanded = true
    defectsReadFor.value = asked
    settlePick()
  } catch (err) {
    if (mySeq !== dseq) return
    defectsReadFor.value = asked
    const e = err as { status?: number; message?: string }
    if (e?.status === 400) {
      // the filter's own verdict: inline in the bar, the tab stays up
      defectsFilterError.value = e?.message ?? 'invalid filter'
      defectsFailure.value = null
    } else {
      // the rows read under this very filter and search stand (a true-up);
      // rows read under another go
      if (defectsRowsKey !== readUnder) {
        defectsRows.value = []
        defectsTotal.value = 0
      }
      defectsFailure.value = err
    }
  } finally {
    if (mySeq === dseq) defectsLoading.value = false
  }
}

// the filter's own refetch lane (the registry's debounce law)
watch(defectsWire, () => void fetchDefects())

// ── THE CASE-DEFECT MAP (task 3: "If it is muted, confirmed or
//    suggestion should be quickly visible as icon in the test view
//    (like flaky). Should be a quick filter access") — caseId → the
//    defect vocabulary's own state word, the marks the tree rows and
//    the flat list carry beside the flaky marker, and the Defect quick
//    filter reads. Sources: the run's pending suggestions (queue) and
//    a BOUNDED occurrence walk over the run's defects (the newest
//    page per defect, capped — a huge registry degrades to the run's
//    own queue marks, never to silence). Mutes are a separate surface
//    (the registry's mute lane): the gap is noted in the lane report. ──
const caseDefectMap = ref(new Map<string, string>())
const CASE_WALK_DEFECTS = 12
/** the walk's sequence guard: a stale walk (a confirm raced a run
 *  switch) never writes its marks */
let marksSeq = 0

async function loadCaseDefects() {
  const mySeq = ++marksSeq
  const map = new Map<string, string>()
  // confirmed defects first (the stronger fact — a case linked to a
  // defect carries the defect's state even when a suggestion pends)
  await Promise.all(
    defectsRows.value.slice(0, CASE_WALK_DEFECTS).map(async (d) => {
      try {
        const env = await api<{
          data: { resultId: string; caseId: string; testrunId: string }[]
        }>(`/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(d.id)}/occurrences`, {
          params: { limit: 200 },
        })
        for (const o of env.data ?? []) {
          if (o.testrunId === testrunId.value) map.set(o.caseId, d.state)
        }
      } catch {
        /* one defect failing to answer never blocks the marks */
      }
    }),
  )
  // the run's pending suggestions fill the unmarked cases (queue)
  for (const s of runSuggestions.value) {
    if (s.caseId && !map.has(s.caseId)) map.set(s.caseId, 'queue')
  }
  if (mySeq !== marksSeq) return // a newer walk owns the marks
  caseDefectMap.value = map
}

/** the test-view defect surface changed (a confirm/dismiss in the
 *  detail's Defects tab): the run-scoped feeds refetch FIRST, then
 *  the marks walk reads the FRESH rows (fix round 2: the walk used
 *  to race the refetches and paint the pre-confirm marks forever).
 * The seq guard makes a rapid confirm/dismiss pair keep the last
 *  walk's truth only. */
async function onTestDefectsChanged() {
  await Promise.all([fetchDefects(), fetchRunSuggestions()])
  await loadCaseDefects()
}
// ── THE RUN'S PENDING SUGGESTIONS (fix-suggestions-surface, the
//    owner's report: "I still don't see defect suggestions. I have a
//    test run which fails, but no defects, is this possible?") — YES:
//    defects are CONFIRMED entities; a failing run's unconfirmed
//    failures pend as fingerprint suggestions (the registry's
//    suggested state) until a human confirms them. The queue's
//    ?testrun= dimension (server-side, the matcher's own tier-2 law)
//    answers THIS run's pending rows with their per-run counts — the
//    unified list renders them beside the confirmed defects, never an
//    empty tab over pending triage. The wire rows ride UNNARROWED
//    (fix-defect-surfaces-2 C): buildUnifiedRows consumes them
//    directly and DefectView's suggestion detail needs the whole
//    row. Same ownership law as the defects feed: the [run, results]
//    watcher is the one caller; the seq guard and the early-return
//    clear keep a live run's lane honest. ──────────
const runSuggestions = ref<SignatureSuggestion[]>([])
/** the queue feed's whole-set total (the Suggested chip's badge law:
//  whole-set numbers, never filter-of-the-loaded-page) */
const runSuggestionsTotal = ref(0)
let rsgseq = 0
const RUN_SUGGESTION_CAP = 60

async function fetchRunSuggestions() {
  const mySeq = ++rsgseq
  const asked = testrunId.value
  // same honest early-outs as the defects feed: no failures, or a
  // flat set still belonging to the previous run — nothing can pend
  if (!hasFailures.value || resultsRun.value !== testrunId.value) {
    runSuggestions.value = []
    runSuggestionsTotal.value = 0
    queueFailure.value = null
    if (run.value?.id === testrunId.value && !hasFailures.value) {
      queueLanded = true
      queueReadFor.value = asked
      settlePick()
    }
    return
  }
  try {
    const env = await api<ListEnvelope<TriageSuggestion>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/triage/queue`,
      { params: { testrun: testrunId.value, state: 'open', kind: 'fingerprint', limit: RUN_SUGGESTION_CAP } },
    )
    if (mySeq !== rsgseq) return
    // the envelope's honest floor: a degraded feed ({} body, null data)
    // lands as an EMPTY list — never an object the unified rows' .map
    // would explode on at render time
    runSuggestions.value = Array.isArray(env.data) ? env.data : []
    runSuggestionsTotal.value = env.page?.total ?? runSuggestions.value.length
    queueFailure.value = null
    queueLanded = true
    queueReadFor.value = asked
    settlePick()
  } catch (err) {
    if (mySeq === rsgseq) {
      queueReadFor.value = asked
      // the rows of an earlier answer for this run stand
      queueFailure.value = err
    }
  }
}

/** THE CONFIRM TIER LAW, the registry's own (one implementation,
 *  never two — registryRows.queueConfirmNeedsStrip): a T0 row
 *  (single occurrence, no merge candidate) confirms straight from
 *  the row — one click creates the defect, attaches the failures and
 *  BOTH feeds refetch live (the fresh defect lands among the
 *  confirmed rows, the pending row is gone; the pick moves to the
 *  fresh defect); a tiered row opens the detail WITH the strip armed
 *  (the consequence is stated before the verb fires). */
async function confirmRunSuggestion(s: SignatureSuggestion) {
  if (defectActing.value) return
  defectActing.value = s.id
  try {
    const res = await api<{
      data: { suggestionId: string; defectId?: string; attached?: boolean; defect?: { title?: string } }
    }>(`/api/v1/projects/${encodeURIComponent(project.value)}/triage/queue/${encodeURIComponent(s.id)}/confirm`, {
      method: 'POST',
      body: {},
    })
    const title = res.data.defect?.title ?? s.sampleMessage?.split('\n')[0]?.slice(0, 60) ?? s.id
    toast.success(`Defect "${title}" created. ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attached.`)
    // LIVE UPDATE: both feeds refetch — the fresh defect renders among
    // the confirmed rows, the pending row is gone; land on it
    await Promise.all([fetchDefects(), fetchRunSuggestions()])
    if (res.data.defectId) onDefectOpenDefect(res.data.defectId)
  } catch (err) {
    toast.error(failText('Confirm failed', err))
  } finally {
    defectActing.value = ''
  }
}

/** Dismiss (the DefectView verb, fix-suggestion-lifecycle S3): the
 *  detail's own ask carries the run context (the this-run answer) and
 *  POSTs itself; both feeds refetch so the row leaves the list live. */
async function onSuggestionDismissed() {
  defectActing.value = ''
  await Promise.all([fetchDefects(), fetchRunSuggestions()])
}

// ── THE RUN'S DEFECTS TAB AS THE MAIN VIEW (fix-defect-surfaces-2
//    C, the owner 2026-11-19 verbatim: "On the other hand I want a
//    list of tests with the defect in the main defect tab for a test
//    run. No drop down menu, just a list with all defects (confirmed
//    and suggestion) with same or similar filters as in the main
//    defect view. When I select a defect show the defect details on
//    the right, including a list with all tests in this test run") —
//    the picker composition is GONE (DefectPicker deleted, the
//    occurrence cache and the #rid membership law with it): a FLAT
//    unified list (buildUnifiedRows over this run's defects + its
//    pending suggestions, no mutes) with the main view's chips
//    (Open/Closed/Suggested; no Muted) and the SAME defects-context
//    TorFilter the registry mounts, scoped testrun==<this run> — the
//    hidden, non-removable scope. Selecting a row shows the FULL
//    DefectView on the right with the run-scoped tests list above
//    it. THE PICK IS URL STATE at every tier since
//    fix-defects-tab-390-no-detail (the hash's `pick=<id>` segment; these
//    two refs are its image, plus the wide pane's own auto-pick: view
//    state, nothing written) — the URL's selection law stays the tests'.
//    ──────────────
const selectedDefectId = ref('')
const selectedSuggestionId = ref('')
const selectedDefect = computed(() => defectsRows.value.find((d) => d.id === selectedDefectId.value) ?? null)
const selectedSuggestion = computed(() => runSuggestions.value.find((s) => s.id === selectedSuggestionId.value) ?? null)
/** U2: a row-level tiered verb arms the confirm strip in the detail it opens */
const defectArmStrip = ref<'confirm' | null>(null)
/** id of the in-flight row action (disables its controls in the detail) */
const defectActing = ref('')

// ── the chips: the main view's grammar — SINGLE-SELECT, whole-set
//    badges (the registry's own law: a badge never answers "what
//    would this chip add to the active filter") ──────────────────
const defectChips = ref(new Set<RegistryChip>())
function toggleDefectChip(c: RegistryChip) {
  const next = new Set(defectChips.value)
  if (next.has(c)) next.delete(c)
  else {
    next.clear()
    next.add(c)
  }
  defectChips.value = next
}
const defectChipCounts = computed<Record<RegistryChip, number>>(() => ({
  open: defectsRows.value.filter((d) => defectBucket(d.state) === 'open').length,
  closed: defectsRows.value.filter((d) => defectBucket(d.state) === 'closed').length,
  queue: runSuggestionsTotal.value,
  dismissed: 0,
  muted: 0,
}))

// ── the unified list: this run's defects + its pending suggestions ──
const runDefectRows = computed<UnifiedRow[]>(() =>
  buildUnifiedRows(defectsRows.value, runSuggestions.value, []),
)

// ── the lane's own narrowing inputs (the main view's grammar; the
//    run tab keeps them VIEW state — the URL's law stays the tests') ──
/** the search (defects narrow server-side via ?q=; the queue feed has
 *  no q — its loaded rows filter client-side, the main view's law) */
const defectSearch = ref('')
/** the Category quick filter ('' = all) */
const defectCat = ref('')
/** the Override quick filter ('' off, 'override' on) */
const defectMatch = ref('')
/** the sort menu (the registry's own keys) */
const defectSortKey = ref<RegistrySortKey>('updated')
const defectSortDir = ref<'asc' | 'desc'>('desc')
function toggleDefectSort(k: RegistrySortKey) {
  if (defectSortKey.value === k) {
    defectSortDir.value = defectSortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    defectSortKey.value = k
    defectSortDir.value = k === 'title' || k === 'age' ? 'asc' : 'desc'
  }
}

/** the search's client-side pass: defects already narrow server-side
 *  (?q= rides the feed); the queue feed has no q, so its rows filter
 *  here — the search never hides a defect the server matched */
const defectQRows = computed(() => {
  if (!defectSearch.value) return runDefectRows.value
  const needle = defectSearch.value.toLowerCase()
  return runDefectRows.value.filter((r) => rowSearchText(r).toLowerCase().includes(needle))
})
/** the structured filter's pass: the server narrows the defect feed
 *  (?filter= rides it WITH the hidden testrun== scope); a suggestion
 *  is not a defect and cannot match the grammar, so under an active
 *  filter those kinds leave the list (the main view's law) */
const defectFilterRows = computed(() => {
  if (!defectFilter.value.trim()) return defectQRows.value
  return defectQRows.value.filter((r) => r.kind === 'defect')
})
/** the tab's error state with Retry: the failed results read that leaves the
 *  feeds unasked, never a placeholder that has no end; or a failed feed with
 *  no row for this search and filter to show. A refused filter is no failed
 *  feed: its words stay in the bar */
const defectsLoadError = computed(() => {
  if (!currentRun.value) return null
  if (hasFailures.value && resultsRun.value !== testrunId.value) return resultsFailureCopy.value
  if (defectsUnread.value || defectsFilterError.value || defectFilterRows.value.length) return null
  return defectsFailureCopy.value ?? queueFailureCopy.value
})
/** rows stand over a failed feed: one note under the list names it */
const defectsFeedNote = computed(() => {
  if (defectsUnread.value || defectsLoadError.value || defectsFilterError.value) return ''
  return [defectsFailureCopy.value?.message, queueFailureCopy.value?.message]
    .filter((m): m is string => !!m)
    .map((m) => (/[.!?]$/.test(m) ? m : `${m}.`))
    .join(' ')
})
/** Retry asks what failed again: the results the feeds wait for, else the
 *  feeds. Over the error state the tab waits as at a first read; rows that
 *  stand keep standing, their note with them, until the answer */
function retryDefects() {
  if (hasFailures.value && resultsRun.value !== testrunId.value) {
    void fetchResults()
    return
  }
  if (defectsLoadError.value) {
    if (defectsFailure.value !== null) defectsReadFor.value = ''
    if (queueFailure.value !== null) queueReadFor.value = ''
    defectsFailure.value = null
    queueFailure.value = null
  }
  void fetchDefects()
  void fetchRunSuggestions()
}
/** the quick-filtered pass (Category / Override) */
const defectQuickRows = computed(() => {
  const quick = { cat: defectCat.value, override: defectMatch.value === 'override' }
  if (!quick.cat && !quick.override) return defectFilterRows.value
  return defectFilterRows.value.filter((r) => matchesQuick(r, quick))
})
/** the merged list: chip-filtered and sorted by the menu (the main
 *  view's exact pipeline, one truth with the registry) */
const defectListRows = computed(() => {
  const filtered = defectQuickRows.value.filter((r) => matchesChips(r, defectChips.value))
  const dir = defectSortDir.value === 'asc' ? 1 : -1
  return [...filtered].sort((a, b) => {
    const va = sortValueOf(a, defectSortKey.value)
    const vb = sortValueOf(b, defectSortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
})

// ── the bulk selection (the owner's refinement 2: checkboxes + merge/
//    delete/mute, SAME as the main defect view): the ONE engine
//    (useRegistryBulk) mounted with this surface's feeds ──────────
const defectSelectedIds = ref(new Set<string>())
const defectCursorId = ref('')
// RPT-4 (unify-defects-runs-look, design 9, F1): the tab carries the
// Select mode — the lane's own flag and events, as the page's does
const defectSelecting = ref(false)
function toggleDefectRowSel(row: UnifiedRow, on: boolean) {
  const next = new Set(defectSelectedIds.value)
  if (on) next.add(row.id)
  else next.delete(row.id)
  defectSelectedIds.value = next
}
const defectAllSelected = computed(
  () => defectListRows.value.length > 0 && defectListRows.value.every((r) => defectSelectedIds.value.has(r.id)),
)
function toggleDefectAll(on: boolean) {
  defectSelectedIds.value = on ? new Set(defectListRows.value.map((r) => r.id)) : new Set()
}
/** rows the chips/search hide leave the selection (the bulk bar acts
 *  on exactly the rows the reader can see) */
watch(defectListRows, (shown) => {
  if (!defectSelectedIds.value.size) return
  const visible = new Set(shown.map((r) => r.id))
  const kept = [...defectSelectedIds.value].filter((id) => visible.has(id))
  if (kept.length !== defectSelectedIds.value.size) defectSelectedIds.value = new Set(kept)
})

/** the T1 engine for the bulk actions (a second T1 anywhere flushes
 *  the first; the report pane's own lifetime installs/uninstalls it) */
const defectDeferred = useDeferredAction()
defectDeferred.install()

const defectBulk = useRegistryBulk({
  project: () => project.value,
  rows: () => defectListRows.value,
  selectedIds: defectSelectedIds,
  acting: defectActing,
  deferred: defectDeferred,
  queue: runSuggestions,
  queueTotal: runSuggestionsTotal,
  refetch: () => void onTestDefectsChanged(),
  openOpenList: () => {
    defectChips.value = new Set(['open'])
  },
})

/** the batched timeline feed (S0): the run's defect rows' sparklines */
const defectTimelines = ref<DefectTimelines>({})
let defectTimelineSeq = 0
async function loadDefectTimelines() {
  const ids = defectListRows.value
    .filter((r) => r.kind === 'defect')
    .map((r) => r.id)
    .slice(0, TIMELINE_IDS_CAP)
  const seq = ++defectTimelineSeq
  if (!ids.length) {
    defectTimelines.value = {}
    return
  }
  try {
    const res = await api<{ data: DefectTimelines }>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/defects/timeline`,
      { params: { ids: ids.join(','), runs: String(SPARK_RUNS) } },
    )
    if (seq === defectTimelineSeq) defectTimelines.value = res.data ?? {}
  } catch {
    if (seq === defectTimelineSeq) defectTimelines.value = {}
  }
}
const defectTimelineKey = computed(() =>
  [...defectListRows.value.filter((r) => r.kind === 'defect').map((r) => r.id).slice(0, TIMELINE_IDS_CAP)].sort().join(','),
)
watch(defectTimelineKey, () => void loadDefectTimelines())

/** the page-note truth + the total (the lane's count line) */
const defectPageTotals = computed(() => ({
  open: defectChipCounts.value.open,
  closed: defectChipCounts.value.closed,
  queue: defectChipCounts.value.queue,
  muted: 0,
  shownOpen: defectsRows.value.filter((d) => defectBucket(d.state) === 'open').length,
  shownClosed: defectsRows.value.filter((d) => defectBucket(d.state) === 'closed').length,
  shownQueue: runSuggestions.value.length,
  shownMuted: 0,
}))
const defectTotalCount = computed(
  () => defectChipCounts.value.open + defectChipCounts.value.closed + defectChipCounts.value.queue,
)

// the search refetches through the same debounced lane (the registry's law)
let defectSearchTimer: ReturnType<typeof setTimeout> | null = null
watch(defectSearch, () => {
  if (defectSearchTimer) clearTimeout(defectSearchTimer)
  defectSearchTimer = setTimeout(() => void fetchDefects(), 300)
})

const defectSelectionId = computed(() => selectedDefectId.value || selectedSuggestionId.value)
/** THE PAGER SUMS TWO FEEDS (openspec fix-late-answers-and-order, item 4):
 *  until both have landed or failed for this run it states no number and has
 *  no step to take (-1 holds both verbs off) */
const defectPagerIndex = computed(() =>
  defectsUnread.value ? -1 : defectListRows.value.findIndex((r) => r.id === defectSelectionId.value),
)
const defectPagerText = computed(() => {
  if (defectsUnread.value) return ''
  return defectPagerIndex.value >= 0
    ? `${defectPagerIndex.value + 1} / ${defectListRows.value.length}`
    : `${defectListRows.value.length} row${defectListRows.value.length === 1 ? '' : 's'}`
})

/** the two refs are the URL pick's IMAGE (by the row's kind) */
function applyPickRow(row: UnifiedRow) {
  if (row.kind === 'defect') {
    selectedSuggestionId.value = ''
    selectedDefectId.value = row.id
  } else {
    selectedDefectId.value = ''
    selectedSuggestionId.value = row.id
  }
}

/** pick a row (the channel follows the kind); the strip disarms — a
 *  plain open never arms the consequence strip. THE PICK IS URL STATE AT
 *  EVERY TIER (fix-defects-tab-390-no-detail, design 3, the writers'
 *  table): a fresh pick PUSHES its hash; the step and the hand-off pass
 *  'replace'; under an open test the pick REPLACES (the open test keeps
 *  the detail location until it closes — a push there would leave Back
 *  popping to an identical view). The refs take the image at once: the
 *  sheet's payload never blinks between a step's write and its route */
function onPickDefectRow(row: UnifiedRow, mode?: 'push' | 'replace') {
  defectArmStrip.value = null
  selectedAttachmentId.value = ''
  // the gate's pending pick first (design 4B): the image applies at once below
  pendingPickId.value = row.id
  applyPickRow(row)
  const underTest = !!selected.value || selectLoading.value || selectMissing.value
  writePickHash(pickReportHash(row.id, parsedHash.value), mode ?? (underTest ? 'replace' : 'push'))
}

/** THE ROW'S PRIMARY VERB (the registry's own law): a T0 queue row
 *  confirms straight from the row — one click; a tiered one opens
 *  its detail WITH the strip armed (the consequence is stated before
 *  the verb fires); a defect row just opens */
function onDefectRowPrimary(row: UnifiedRow) {
  if (row.kind === 'queue' && row.suggestion) {
    if (!queueConfirmNeedsStrip(row.suggestion)) {
      void confirmRunSuggestion(row.suggestion)
      return
    }
    defectArmStrip.value = 'confirm'
    onPickDefectRow(row)
  }
}

function goDefectNeighbor(delta: 1 | -1) {
  const at = defectPagerIndex.value
  if (at < 0) return
  const next = defectListRows.value[at + delta]
  // a step REPLACES the pick's entry: a walk of rows leaves Back on the list
  if (next) onPickDefectRow(next, 'replace')
}

/** DefectView's open-defect (a merge's survivor, the issue strip's
 *  target): stay in the run lens, select that defect */
function onDefectOpenDefect(id: string) {
  defectArmStrip.value = null
  selectedSuggestionId.value = ''
  selectedDefectId.value = id
  // the picked row ITSELF changed (a confirm's fresh defect, a merge's
  // survivor): the pick's own write, a replace (design 3's table); the
  // wide pane's auto-pick stays view state — nothing is written for it.
  // THE KIND RULE (design 1): only the URL's DEFECTS-kind pick is
  // rewritten; under an attachments pick (unshown here) the hand-off stays
  // view state and that pick keeps its segment
  if (defectPick.value) {
    pendingPickId.value = id // the gate's pending pick (design 4B): a write follows
    writePickHash(pickReportHash(id, parsedHash.value), 'replace')
  }
}

function clearDefectSelection() {
  selectedDefectId.value = ''
  selectedSuggestionId.value = ''
  defectTests.value = []
  defectTestsLoading.value = false
}

/** THE PICK'S DISMISSAL (design 3's table): the URL pick — of EITHER
 *  kind, whatever segment the URL carries (fix-phone-tier-report-and-
 *  picker-defects, design 1) — is REPLACED away (never a push: a dismissal
 *  is not a navigation; browser Back never re-opens it); the wide pane's
 *  own auto-pick is view state and simply clears, no write */
function dismissPick() {
  if (parsedHash.value.pick) writeReportHash(dropPickHash(parsedHash.value), 'replace')
  else clearDefectSelection()
}

/** THE DEFECTS TAB's OWN DISMISSAL (the kind rule): the close ladder and
 *  the header back act on the Defects tab's pick alone — a URL pick of that
 *  kind is replaced away; the wide auto-pick (view state) clears its image
 *  alone, and an Attachments-kind pick standing unshown under the tab stays
 *  in the URL (closing that auto-pick leaves the hash untouched) */
function dismissDefectPick() {
  if (defectPick.value) dismissPick()
  else clearDefectSelection()
}

/** true while the URL carried a pick at its last read: when the URL then
 *  DROPS it (a dismissal, a hand-off to none, the Overview push) the refs
 *  follow; the wide auto-pick is no URL pick and stays */
let urlPickHeld = false

/** THE READER (design 3): on every hash change the URL's pick — applied
 *  to the two refs once the tab's rows name it (a deep link opens when
 *  the rows land, after the hand-off check); a dropped pick clears the
 *  image */
function onPickHashChange() {
  // the Defects kind alone: an attachments pick in the URL is no pick of
  // this tab's (its rows never name it; nothing here acts on it)
  const id = defectPick.value
  if (!id) {
    if (urlPickHeld) {
      urlPickHeld = false
      clearDefectSelection()
    }
    return
  }
  urlPickHeld = true
  settlePick()
}

/** THE SETTLE, after a feed lands and on every hash change: the URL's
 *  pick into the refs when its row is listed; THE HAND-OFF over BOTH
 *  feeds — a pick whose row left them hands itself, by a replace, to the
 *  first row of the unified list, or clears honestly (the hash's other
 *  segments kept, under any tab), judged only once both feeds have
 *  landed; with no pick in the URL, THE AUTO-PICK IS THE WIDE PANE'S OWN
 *  (design 4): the rows landed at the wide tier, so the first row of the
 *  unified list is the pane's content — view state, nothing written, and
 *  never below wide (a phone opens on an unbanded list) */
function settlePick() {
  const id = defectPick.value
  if (!id) {
    // the URL carries no pick of THIS kind (none, or the Attachments
    // tab's): the auto-pick fires as on a bare URL
    if (wide.value && !defectSelectionId.value && defectsLanded && (defectsRows.value.length > 0 || queueLanded)) {
      const first = runDefectRows.value[0]
      if (first) applyPickRow(first)
    }
    return
  }
  const row = runDefectRows.value.find((r) => r.id === id)
  if (row) {
    if (defectSelectionId.value !== id) applyPickRow(row)
    // the image the reader applied is the URL's: a deep link at mount never
    // passed through onPickHashChange's held flag, and its dismissal left
    // the image standing (measured on the tip: the hash dropped, the
    // detail stayed) — the URL pick is held from the moment it is applied
    urlPickHeld = true
    return
  }
  if (!defectsLanded || !queueLanded) return // hazard 6: not "left" until the feeds that may list it have landed
  // the hash's OTHER segments kept — the tab too: under another tab the
  // pick stays unshown on the row it hands on to
  const next = runDefectRows.value[0]
  const { rid, tab } = parsedHash.value
  writeReportHash(next ? selectionReportHash(rid, tab ?? pickKind(next.id), next.id) : dropPickHash(parsedHash.value), 'replace')
}

/** the pick the Defects tab SHOWS: its own tab active with a pick — the
 *  URL's or the wide pane's own auto-pick (under another tab a URL pick
 *  stands unshown, at both tiers; below wide only the URL's exists) */
const pickShown = computed(() => paneTab.value === 'defects' && (!!defectPick.value || !!defectSelectionId.value))

/** THE PICK'S FOLD (the selection's fold's mirror): a hand-made pick
 *  without its tab segment reads on the Defects tab, and a pick beside
 *  the summary segment — no write of the report produces either. The
 *  route settles, by ONE replace, on the same facts in the canonical
 *  order: `tab=defects&pick=<id>` with no tab given, the summary segment
 *  dropped; a pick KEPT under another tab is lawful (it stands unshown)
 *  and folds only its summary segment away, the tab kept. Returns true
 *  when it replaced: the replace re-fires the hash watcher. */
function foldPickSegment(): boolean {
  const { pick, summary, tab } = parsedHash.value
  if (!pick || (tab !== null && !summary)) return false
  // the pick's own tab is the ID's KIND's (design 1): a bare artifact id
  // folds onto the Attachments tab, a dfc_/sug_ id onto the Defects tab
  writeReportHash(selectionReportHash(parsedHash.value.rid, tab ?? pickKind(pick), pick), 'replace')
  return true
}

// ── the list|detail split (fix-defect-surfaces-2, the owner's
//    refinement: "Defect details needs to be at the same location the
//    test details are"): the DETAIL rides the report's own right
//    plane (where a test's detail renders), NOT a side-by-side inside
//    the tab — the list keeps the tab body. The DefectView's in-place
//    FULL width collapses the report's tree column (the registry's
//    exact full law: the list hides, the shell stays); Esc exits full
//    first, then closes the selection.
const defectDetailFull = ref(false)
/** the defect detail OWNS the report's right plane: the Defects tab
 *  is active, a row is selected, and no test is open — the report's
 *  test bar hands the plane to DefectView's own bar (the same
 *  location, the same style) */
const defectDetailOwnsPlane = computed(
  () =>
    paneTab.value === 'defects' &&
    !!defectSelectionId.value &&
    !selected.value &&
    !selectLoading.value &&
    !selectMissing.value,
)
/** the tree column collapses exactly while the defect detail owns
 *  the plane at full width */
const defectTreeHidden = computed(() => defectDetailOwnsPlane.value && defectDetailFull.value)
/** the detail's close ladder (DefectView's Esc/button): full first,
 *  then the selection — the registry's own order */
function onDefectDetailClose() {
  if (defectDetailFull.value) {
    defectDetailFull.value = false
    return
  }
  dismissDefectPick()
}
watch(
  defectDetailOwnsPlane,
  (owns) => {
    // leaving the plane's defect state always restores the tree (a
    // stale full-width collapse must never outlive its selection)
    if (!owns) defectDetailFull.value = false
  },
)
// THE AUTO-PICK IS THE WIDE PANE'S OWN (design 4): a flip away from the
// wide tier drops it (no band, no sheet below wide); a URL pick stays
watch(wide, (w) => {
  if (!w && !defectPick.value) clearDefectSelection()
})
watch(
  defectTreeHidden,
  (h) => {
    treeCollapsed.value = h
  },
  { immediate: true },
)

// ── the run-scoped tests list (the owner's "list with all tests in
//    this test run"): the selected defect's occurrences, walked
//    newest-first and filtered to THIS run — a bounded walk (the
//    occurrences endpoint has no testrun dimension), the honest cap
//    note when the walk stops early. NO cache, NO membership law:
//    picking a defect never touches the open test (the #rid law
//    stays every test open's own). ──────────────────────────
interface DefectTestRow {
  resultId: string
  caseId: string
  status: string
  name: string
  createdAt: number
}
const defectTests = ref<DefectTestRow[]>([])
const defectTestsLoading = ref(false)
const defectTestsCapped = ref(false)
let dtseq = 0
const DEFECT_OCCURRENCE_PAGE = 200
const DEFECT_OCCURRENCE_PAGES = 3 // 600 newest occurrences walked, then honest cap

async function loadDefectTests(defectId: string) {
  const mySeq = ++dtseq
  defectTestsLoading.value = true
  defectTestsCapped.value = false
  const rows: DefectTestRow[] = []
  let capped = false
  try {
    let cursor = ''
    for (let page = 0; page < DEFECT_OCCURRENCE_PAGES; page++) {
      const env = await api<{
        data: { resultId: string; caseId: string; testrunId: string; status: string; createdAt: number }[]
        links?: { next?: string }
      }>(
        `/api/v1/projects/${encodeURIComponent(project.value)}/defects/${encodeURIComponent(defectId)}/occurrences`,
        { params: { limit: DEFECT_OCCURRENCE_PAGE, ...(cursor ? { cursor } : {}) } },
      )
      for (const o of env.data ?? []) {
        if (o.testrunId !== testrunId.value) continue
        const known = results.value.find((r) => r.id === o.resultId)
        rows.push({
          resultId: o.resultId,
          caseId: o.caseId,
          status: o.status || known?.status || 'unknown',
          name: known?.name || known?.stableKey || o.caseId,
          createdAt: o.createdAt,
        })
      }
      const next = env.links?.next ?? ''
      if (!next) break // the defect's whole occurrence walk is done
      const m = /[?&]cursor=([^&]+)/.exec(next)
      cursor = m ? decodeURIComponent(m[1]!) : ''
      if (!cursor) break
      if (page === DEFECT_OCCURRENCE_PAGES - 1) capped = true
    }
    if (mySeq !== dtseq) return
    // newest first (the endpoint's order kept), deduped by result
    const seen = new Set<string>()
    defectTests.value = rows.filter((r) => (seen.has(r.resultId) ? false : seen.add(r.resultId)))
    defectTestsCapped.value = capped
  } catch {
    if (mySeq !== dtseq) return
    defectTests.value = [] // the pane degrades to the honest empty state
  } finally {
    if (mySeq === dtseq) defectTestsLoading.value = false
  }
}

watch(selectedDefectId, (id) => {
  defectTests.value = []
  defectTestsLoading.value = false
  if (id) void loadDefectTests(id)
})

/** open one of the selected defect's tests: the SAME law every test
 *  open follows — an OPEN, so it pushes (browser Back returns to the
 *  defect's test list inside the report) and keeps the query; the
 *  resolve reaches beyond the loaded page through the id== fetch. */
function openDefectTest(resultId: string) {
  void resolveRid(resultId)
  writeReportHash(selectionReportHash(resultId, parsedHash.value.tab, parsedHash.value.pick), 'push')
}

// ── failures-by-reason over the projection (§4: the Failures tab) ─────────
//
// CONTRACT NOTE (flagged for the D0/server lane): message_key IS
// ── the failure census (the tags menu's message-suggestion lane) ───
//
// THE FAILURES TAB IS RETIRED (the owner's ruling, this change: "we
// probably dont need failures, more interesting are defects, and
// failures we can just filter (and use flat view) which gives the
// same result") — the one-gesture equivalent is the Failures quick
// filter on the Tests tab (failed+broken as one toggle, flat view
// on). The FABLE-style rationale for the owner: the endpoint serves
// real groups, but the tab duplicated the defect registry's triage
// story with a weaker drill-down (one representative result); the
// filter + flat per-case view IS the same census, grouped by case,
// without a second triage surface to maintain. THE FEED STAYS: the
// tags menu's message lane (message: chips) reads this census, lazily
// fetched on menu open (the zero-failed-fetches law against
// route-less servers).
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
let fgseq = 0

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
  try {
    // THE RESULT CACHE (item 6): the frozen census rides the SWR store
    const env = await swrApi<{ data?: FailureReasonGroup[] }>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/failure-groups`,
      { params: { limit: 50 } },
    )
    if (mySeq !== fgseq) return // a newer call owns the rows
    failureGroups.value = env.data ?? []
  } catch {
    if (mySeq === fgseq) failureGroups.value = [] // not-mounted or failed: no message lane, honestly empty
  } finally {
    if (mySeq === fgseq) failuresLoading.value = false
  }
}

// attachments: ONLY the run's globals (the owner: "Attachments
// should only show Global Attachments") — the detail envelope's
// globals section (attachments + stdout/stderr captures; errors keep
// their fold below). The retired per-result fan-out over failing
// results is gone. Clicking a row previews it in the right plane
// (the shared AttachmentChip in its expanded posture — one preview
// implementation, the pane just gives it room).
const globalAttachmentRows = computed(() =>
  (runGlobals.value?.artifacts ?? []).filter((a) => a.kind === 'attachment' && !a.pending),
)
const globalCaptureRows = computed(() =>
  (runGlobals.value?.artifacts ?? []).filter((a) => a.kind === 'stdout' || a.kind === 'stderr'),
)
const globalErrorRows = computed(() => (runGlobals.value?.artifacts ?? []).filter((a) => a.kind === 'error'))
/** the run-scoped byte/body endpoint globals serve from (the same
 *  URL RunGlobalsFold's chips ride) */
function globalBodyUrl(id: string): string {
  return `/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/artifacts/${encodeURIComponent(id)}`
}
/** the chip's link shape for one global artifact (classification
 *  reads mime + name; size drives the inline cap) */
function globalChipLink(a: RunArtifactView): ViewerAttachmentLink {
  return {
    id: a.id,
    name: a.name,
    contentType: a.mime || '',
    contentLength: a.size,
    missed: a.missed,
  }
}
const selectedAttachmentId = ref('')
const selectedAttachment = computed(
  () =>
    [...globalAttachmentRows.value, ...globalCaptureRows.value].find((a) => a.id === selectedAttachmentId.value) ?? null,
)
/** the Attachments tab SHOWS its pick: its own tab active with the image
 *  (the wide plane's preview, the sheet below wide); under another tab the
 *  pick stands unshown (the header back and the sheet's Back name it only
 *  while it shows) */
const attachmentShown = computed(() => paneTab.value === 'attachments' && !!selectedAttachmentId.value)
/** THE ATTACHMENTS PICK IS URL STATE AT EVERY TIER (fix-phone-tier-report-
 *  and-picker-defects, design 1; the Defects tab's landed shape on the
 *  sibling): the hash's `pick` segment carries the artifact's bare id (its
 *  kind is the id's own grammar). THE WRITERS' TABLE: a row picked with no
 *  test open PUSHES; a row picked while a test is open REPLACES (the open
 *  test keeps the detail location until it closes); the picked row clicked
 *  again is the toggle, a dismissal — the segment REPLACED away, never a
 *  push. The image is never written here: the write leads and the reader
 *  applies it when the route lands (no step exists on this tab) */
function selectAttachment(id: string) {
  if (attachmentPick.value === id) {
    dismissPick()
    return
  }
  const underTest = !!selected.value || selectLoading.value || selectMissing.value
  writeReportHash(pickReportHash(id, parsedHash.value), underTest ? 'replace' : 'push')
}
/** THE ATTACHMENTS PICK's READER (design 1): on every hash change the URL's
 *  Attachments-kind pick is applied to the image once the run's detail
 *  envelope (which carries the globals) has landed for THIS run and its
 *  rows name it; before that landing the pick waits; a pick the landed
 *  rows do not name (a re-land with the section absent, a retention
 *  tombstone) clears by a replace, the hash's other segments kept; a
 *  dropped pick clears the image */
let runLanded = false
function onAttachmentPickHashChange() {
  const id = attachmentPick.value
  if (!id) {
    selectedAttachmentId.value = ''
    return
  }
  settleAttachmentPick()
}
function settleAttachmentPick() {
  const id = attachmentPick.value
  if (!id || !runLanded) return
  if ([...globalAttachmentRows.value, ...globalCaptureRows.value].some((a) => a.id === id)) {
    if (selectedAttachmentId.value !== id) selectedAttachmentId.value = id
    return
  }
  writeReportHash(dropPickHash(parsedHash.value), 'replace')
}

// (the old hash-`att=` pane-adopt watcher died with the rung move —
// DESIGN §8.6/§8.7: the artifact rungs are `?fs=` QUERY state now and
// the CHIP owns its rung on every host (the preview opens itself
// wherever it mounts); the Attachments tab's pane pick stays the
// reader's own. The dead watcher read `parsedHash.value.att`, a field
// the S6 grammar no longer carries — removed by the fix round's
// vue-tsc gate)

/** links (Result section): the rendered report links (commit/ticket/log
 *  templates + the run's own declared links). */
const resultLinks = computed(() => (report.value?.links ?? []).slice(0, 8))

// --- keep forever (the retention pin; 3-dot menu) ----------------------------

// add-pin-to-cli-and-ui, rulings 3.3/3.5: the pin flow is the hide
// flow's own sequence (post → toast → refetch); the reason names the
// surface; an error renders through the house error path. The unpin
// alone carries a confirmation (the dialog's copy names what cleanup
// can delete and the way back).
const pinConfirm = ref(false)
const pinBusy = ref(false)

/** pin: one click — the sweep's protection, no dialog (reversible) */
async function doPin() {
  if (!currentRun.value || pinBusy.value) return
  pinBusy.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/pin`, {
      method: 'POST',
      body: { reason: 'pinned from the report' },
    })
    toast.success('Kept forever: cleanup will skip this run')
    await fetchRun(true)
  } catch (err) {
    toast.error((err as Error).message || 'the action failed')
  } finally {
    pinBusy.value = false
  }
}

/** unpin: the dialog's confirm — the next cleanup includes the run */
async function confirmUnpin() {
  if (!currentRun.value || pinBusy.value) return
  pinBusy.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/testruns/${encodeURIComponent(testrunId.value)}/unpin`, {
      method: 'POST',
      body: { reason: 'unpinned from the report' },
    })
    pinConfirm.value = false
    toast.success('No longer kept forever: the next cleanup includes this run')
    await fetchRun(true)
  } catch (err) {
    toast.error((err as Error).message || 'the action failed')
  } finally {
    pinBusy.value = false
  }
}

// --- hide / unhide (3-dot menu; ALWAYS a confirmation) ------------------------------

const hideConfirm = ref(false)
const hideBusy = ref(false)

async function confirmHide() {
  if (!currentRun.value || hideBusy.value) return
  hideBusy.value = true
  try {
    if (currentRun.value.hidden) {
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
    // another run without a test: what belonged to the test stays behind
    query: { ...route.query, tab: undefined, step: undefined, fs: undefined },
  })
}

// --- the 3-dot menu -------------------------------------------------------------------

/** MENU ITEMS (P1-6): real buttons in the rp-pop vocabulary (the same
 *  menu the tags/transition/sort controls use) — NDropdown's portal
 *  was keyboard-dead: no arrow traversal, no close-on-Escape, no
 *  focus return. The items are buttons, so Tab/Enter come free; the
 *  roving handler below adds the WAI-ARIA menu arrows. */
interface MenuItem {
  key: 'compare' | 'awesome' | 'reporturl' | 'fullsize' | 'external' | 'pin' | 'hide'
  label: string
  disabled?: boolean
  danger?: boolean
}
const menuItems = computed<MenuItem[]>(() => [
  // THE COMPARE DOOR (openspec improve-run-view R8): first, on every run;
  // the one entry about reading results
  { key: 'compare', label: 'Compare with previous run' },
  { key: 'awesome', label: 'Open in Allure' },
  // THE EXECUTOR'S OWN REPORT (improve-run-view R1): a menu entry at
  // every width, never a head link (the head has room for the way back,
  // zen and this menu, and the menu must never be the part that is lost).
  // An address the safe-href helper refuses stays visible and disabled
  ...(report.value?.mode === 'embedded' && report.value.url
    ? [{ key: 'reporturl' as const, label: 'External report', disabled: !safeHref(report.value.url) }]
    : []),
  ...(compact.value ? [] : [{ key: 'fullsize' as const, label: 'Full size', disabled: !selected.value }]),
  { key: 'external', label: 'Open external', disabled: !selected.value },
  // THE RETENTION PIN (add-pin-to-cli-and-ui, rulings 3.1–3.3): beside
  // the Hide item — both retention-family, both run-scoped, and the
  // run's page is where its lifecycle actions live. The label carries
  // the state (the Hide family's grammar — no checkbox, no pressed
  // state; the ellipsis marks the dialog only the unpin opens).
  // Gated by the principal mirror: hidden, never disabled — a reader
  // without testruns:write never gets the offer (the server's 403 is
  // the final word on every click).
  // the run's own verbs wait for its read: the label and the deed are the
  // run's state (openspec fix-late-answers-and-order, item 3)
  ...(currentRun.value && canPinRun(auth.profile, project.value)
    ? [{ key: 'pin' as const, label: currentRun.value.pinned ? 'Stop keeping forever…' : 'Keep forever' }]
    : []),
  ...(currentRun.value
    ? [{ key: 'hide' as const, label: currentRun.value.hidden ? 'Unhide run' : 'Hide run…', danger: !currentRun.value.hidden }]
    : []),
])
const menuOpen = ref(false)
const menuEl = ref<HTMLElement | null>(null)

// ── GROUP + SORT NEXT TO THE FILTER (fix-mobile-report-regressions task
// 3 — E1's ⋯-drill fold REVERTED per the owner: "The order and groupby
// menu should move down next to the filter") ─────────────────────────
// At compact the tree's head (the group-by dropdown, the level rail, the
// sort trigger) leaves the sidebar on its own tier law, and the filter
// cluster carries Group and Sort as two compact labeled dropdowns. The
// sidebar stays the one owner of the grouping state: the triggers read
// its exposed seam (mounted even while v-show-hidden in flat mode) and
// drive pickGroup — the same path the wide tier's dropdown takes, with
// its session + durable memory. No menu pages, no lifted copy.
const compactGroupOpen = ref(false)
const compactSortOpen = ref(false)
const compactGroupOptions = computed(() => treeRef.value?.groupingOptions ?? [])
const compactGroupLabel = computed(() => treeRef.value?.groupingLabel ?? '')
function pickCompactGroup(v: string) {
  treeRef.value?.pickGroup(v)
  compactGroupOpen.value = false
}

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
  // focus return is the layer stack's (the trigger was the opener)
  if (key === 'compare') openCompare()
  else if (key === 'awesome') window.open(awesomeHref.value, '_blank', 'noopener')
  else if (key === 'reporturl') {
    const href = safeHref(report.value?.url)
    if (href) window.open(href, '_blank', 'noopener,noreferrer')
  }
  else if (key === 'fullsize' && selected.value) openFullSize()
  else if (key === 'external' && selected.value) void router.push({ path: externalHref.value })
  // pin is ONE click (granting the sweep's protection is safe and
  // reversible); the unpin opens its confirmation — a cleanup's
  // deletion is an off-screen, terminal-once-run consequence
  else if (key === 'pin') {
    if (currentRun.value?.pinned) pinConfirm.value = true
    else void doPin()
  }
  else if (key === 'hide') hideConfirm.value = true
}

/** the run compare page of this run, WITHOUT a base: the server's default
 *  base applies (a base chosen here would be a second truth). One history
 *  entry; the session flags ride, the open test's tab stays behind */
function openCompare() {
  void router.push({
    name: 'testrun-compare',
    params: { ...projectParams(project.value), testrunId: testrunId.value },
    query: withFlags(route, { base: undefined, tab: undefined }, { name: 'testrun-compare' }),
  })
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
  // Esc is the layer stack's (§7.3's one owner) — never handled here
}

// --- beyond-Allure views ----------------------------------------------------------------

/** THE FULL-SIZE DETAILS RUNG (S6, §7.4/§7.8): the full-size dialog
 *  is a TorFullscreen artifact — its open state IS the `?fs=result:
 *  <rid>` query rung (useOverlayRoute): open PUSHES (Back closes it,
 *  staying on the report), the dismissal paths drop the flag, a
 *  shared URL reopens it over the selected result, and the panel
 *  GROWS from the opener's rect (§7.5's spatial motion). Gated on a
 *  selection like its button always was: the fullscreen is the
 *  SELECTED test's full size; an empty frame for a rung that names
 *  nothing is a lie.
 *
 *  `fs` HOLDS ONE ARTIFACT (openspec fix-attachment-viewer-ux, R1): an
 *  attachment, a traceback or a description opened inside the view takes the
 *  key, and the view STAYS beneath it, at its place, for the close to return
 *  to. A cold link or a reload opened no view, so none is put beneath. */
const artifactOverFullSize = ref(false)
watch(
  () => overlay.overlay.value,
  (now, before) => {
    const fromView = before?.kind === 'result' && before.key === selected.value?.id
    artifactOverFullSize.value = !!now && now.kind !== 'result' && (fromView || artifactOverFullSize.value)
  },
  { flush: 'sync' },
)
const fullSize = computed(
  () => !!selected.value && (artifactOverFullSize.value
    || (overlay.overlay.value?.kind === 'result' && overlay.overlay.value.key === selected.value.id)),
)
/** A SHEET OPENED NOW WOULD LIE OVER THE FULL-SIZE VIEW, and over a file or a
 *  traceback opened in it (openspec fix-attachment-viewer-ux, R2): the layers
 *  stack in the order they open. So the window that turns below wide under the
 *  view opens none until the view closes. A link that arrives below wide opens
 *  its sheet first and the view above it, and that order needs no hold */
watch([wide, fullSize], ([isWide, full], [wasWide]) => {
  if (!full) sheetHeld.value = false
  else if (wasWide && !isWide) sheetHeld.value = true
})
function openFullSize(anchor?: Element | null) {
  if (selected.value) overlay.openOverlay('result', selected.value.id, anchor)
}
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
/** the sidebar's exposed seam: refresh + E1's grouping surface (the
 *  compact ⋯ menu drives the same state the head's dropdown owns) */
interface TreeSidebarSeam {
  refresh: () => Promise<void>
  groupingOptions: { value: string; label: string; icon?: string }[]
  groupingLabel: string
  groupingActive: string
  pickGroup: (v: string) => void
  step: (from: string, dir: 1 | -1) => Promise<void>
  settled: () => Promise<void>
}
const treeRef = ref<TreeSidebarSeam | null>(null)
/** NO DOT ON A RUN THAT IS OVER (openspec improve-run-view R5): the
 *  pulsing dot with "live" is how the lists mark a run in progress. A lost
 *  connection shows on every run (a pin or a hide by another principal
 *  would not arrive); the stream itself is followed as before */
const showLiveDot = computed(
  () => currentRun.value?.lifecycle === 'live' || live.conn === 'reconnecting' || live.conn === 'polling',
)
/** THE NEW-ITEMS LAW (§8.5 row 2) on the report's own list surface:
 *  arrivals from a background true-up land only at the top of a
 *  newest-first order with the pointer clear — anything else waits in
 *  the pill (TorNewItemsPill rides the sticky filter cluster), never
 *  shifting rows under the reader. The pane IS the scroller. */
const liveList = useLiveList<ResultItem>({
  keyOf: (r) => r.id,
  newestFirst: () => orderKey.value === 'start:desc',
})
const livePending = computed(() => liveList.pendingCount.value)
/** the pill's Show: merge the held rows in the active order and
 *  re-read the tree (its held refresh lands with them — the tree's
 *  live re-sort resumes only now) */
function revealLiveRows() {
  const rows = liveList.reveal()
  if (!rows.length) return
  waveIn(sortLiveRows([...results.value, ...rows]))
  void treeRef.value?.refresh()
}
let liveUnsub: (() => void) | null = null
let liveTimer: ReturnType<typeof setTimeout> | null = null
let liveSeq = 0
/** the pending settle's freshness (add-pin-to-cli-and-ui): a settle the
 *  pin events requested reads the run FRESH — the row a pin/unpin
 *  changed cannot serve from either cache tier */
let liveFresh = false
const LIVE_SETTLE_MS = 1200

function scheduleLiveRefresh(fresh = false) {
  if (fresh) liveFresh = true
  if (liveTimer) return
  liveTimer = setTimeout(() => {
    liveTimer = null
    void refreshLive()
  }, LIVE_SETTLE_MS)
}

async function refreshLive() {
  const mySeq = ++liveSeq
  const fresh = liveFresh
  liveFresh = false
  // defects/attachments ride the [run, results] watcher (their owner —
  // review round: calling fetchDefects here AND letting the watcher
  // re-fire on run/results writes doubled the fan-out per settle)
  await Promise.all([fetchRun(fresh), fetchResults('live')])
  if (mySeq !== liveSeq) return // a newer settle owns the state
  // §8.5: while the pill HOLDS arrivals the tree holds too — its live
  // re-sort would slide new rows under the reader exactly like the
  // list's would; the reveal re-reads it with the merged rows
  if (liveList.pendingCount.value === 0) await treeRef.value?.refresh()
}

function onLiveEvent(ev: LiveEvent) {
  if (ev.event === 'batch.ingested' || ev.event === 'testrun.progress') scheduleLiveRefresh()
  // the retention pin's events (add-pin-to-cli-and-ui, ruling 3.5): the
  // run's row changed — the same refresh treatment batch.ingested gets,
  // but the FRESH read (a finished run's detail is max-age cached at
  // both tiers; the pin write broke the frozen-row assumption they
  // rest on), so the tag and the item's label follow on every open view
  else if (ev.event === 'testrun.pinned' || ev.event === 'testrun.unpinned') scheduleLiveRefresh(true)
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
  return !!currentRun.value && currentRun.value.lifecycle !== 'live'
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
  () => currentRun.value?.lifecycle,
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
  if (!currentRun.value) return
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
      transition.value = ''
      defectOnly.value = false
      resultsFilter.value = ''
      // the index is the old run's: dropped, asked again by the next reader
      iseq++
      indexFresh = false
      indexState.value = 'idle'
      searchIndex.value = new Map()
      transitionMap.value = new Map()
      hideConfirm.value = false
      pinConfirm.value = false
      // the report status carries no run id: the former run's card, menu
      // entry and links go with the switch, whether the new run's status
      // read is held or fails
      report.value = null
      // the former run's reads still out die here: its feeds (the tab's
      // own fan-out asks anew after its debounce) and its background check,
      // which writes `run`
      dseq++
      rsgseq++
      cheapSeq++
      defectsFailure.value = null
      queueFailure.value = null
      // §8.5: the pill's held rows belong to the OLD run's stream —
      // a scope switch invalidates them
      liveList.clear()
      // the run-scoped tab data belongs to the OLD run — drop it now (a
      // stale Defects badge under the new run's header for the fetch
      // window is a lie, even a brief one)
      defectsRows.value = []
      defectsTotal.value = 0
      runSuggestions.value = []
      runSuggestionsTotal.value = 0
      defectsLanded = false
      queueLanded = false
      defectsReadFor.value = ''
      queueReadFor.value = ''
      selectedDefectId.value = ''
      selectedSuggestionId.value = ''
      defectFilter.value = ''
      selectedAttachmentId.value = ''
      runLanded = false // the next run's envelope is the one to judge its pick
      // the globals section is run-scoped the same way (a stale fold
      // under the new run's tabs would lie harder than a badge)
      runGlobals.value = null
      // THE CASE-DEFECT MARKS + THE PANE-VISIT SET (fix round 3): the
      // marks are caseId-keyed — run A's marks painted run B's rows
      // and quick filter until the next walk, and the walk never
      // re-fired (caseMarksLoaded stayed true). Reset both: the new
      // run re-engages its defect surface on its own first visit.
      caseDefectMap.value = new Map()
      caseMarksLoaded = false
      // the ACTIVE pane re-registers: paneTab did not change, so the
      // watcher will not re-fire — without this the pane's v-if
      // blanks until the next tab switch
      paneVisited.clear()
      paneVisited.add(paneTab.value)
      // R3: the sheet posture never leaks across runs — the run
      // switch's own push drops the old hash (#summary rides in it)
      // fix-report-tab-hash: nothing to reset — the tab is DERIVED from
      // the URL (switchRun's push drops the old hash; the new run's own
      // counters answer the fresh-run law)
    }
    readMountBehind([fetchRun(), fetchResults()])
    // defects/attachments ride the [run, results] watcher (their owner)
    // — the boot calls raced empty anyway (run+results not yet landed)
    // ITEM 7: the SSE consumer is scoped to THIS run — re-scope on every
    // run switch (the store's shared connection widens/narrows with it)
    subscribeLive()
    // a hash sitting in the URL selects once the list lands (deep link)
    if (parsedHash.value.rid) void resolveRid(parsedHash.value.rid)
  },
  { immediate: true },
)

// results landing may resolve a pending deep-link hash (local hit path)
watch(results, () => {
  const rid = parsedHash.value.rid
  if (rid && (!selected.value || selected.value.id !== rid)) void resolveRid(rid)
})

// the run-scoped TAB data (item 2) true-scales when the run AND the flat
// set land: fetchDefects reads BOTH (hasFailures from the run, the
// ownership from the flat set) — at boot they race empty and
// early-return, so the Defects tab would sit empty forever (the v2
// sections' latent bug, surfaced by item 2's count badges). The
// ownership and the address are watched too (openspec fix-loading-states):
// a flat set that answers empty changes no array, and a switch back to the
// run still loaded changes neither: the feeds would never be asked. This
// watcher is their ONE owner (a settle's fetchRun+ fetchResults
// writes re-fire it — defects follow every true-up exactly once,
// never once per caller). The attachments feed rides the run detail
// envelope itself (no fan-out); the failure census stays LAZY (the
// tags menu's message lane owns its fetch). Short trailing debounce:
// the pair of writes inside one settle coalesces, and rapid order
// flips cost one fan-out, not one per flip. Seq guards make overlaps
// safe.
let tabDataTimer: ReturnType<typeof setTimeout> | null = null
/** the debounced fan-out's body (shared by the watcher and the
 * Defects-tab-open flush below) */
function fireTabData() {
  void fetchDefects()
  void fetchRunSuggestions()
}
/** the owner's report 2: opening the Defects tab while the trailing
 *  debounce still holds the fan-out fires it immediately — the feed
 *  answers in single-digit ms, the wait was the pause, not the fetch.
 *  The CLICK path calls this directly; the watcher below covers the
 *  tab's every OTHER arrival (a #tab=defects deep link, a Back return
 *  onto the tab-hash entry) — idempotent, a fired timer is gone */
function flushTabData() {
  if (!tabDataTimer) return
  clearTimeout(tabDataTimer)
  tabDataTimer = null
  fireTabData()
}
/** PANE PERSISTENCE (task 2, the owner's ask 2: "when I switch tabs
 *  (e.g. go to Meta and back) it rerenders the tree, it should stay
 *  as it is… there is something in vue for this"): every pane mounts
 *  on FIRST visit and stays mounted (v-show) while the report is
 *  open — the KeepAlive-equivalent inside one SFC. The tree never
 *  refetches on a tab return (its component never unmounts), Meta's
 *  collapsed sections keep their state, and each pane keeps its own
 *  scroll (every pane is its own scroll container now). A run switch
 *  resets the visited set (the boot watcher clears state). */
/** the case-defect marks loaded once per run (reset on run switch);
 * declared BEFORE the immediate paneVisited watcher below (the
 * immediate run would hit the temporal dead zone) */
let caseMarksLoaded = false
const paneVisited = reactive(new Set<string>())
watch(
  paneTab,
  (t) => {
    paneVisited.add(t)
    if (t === 'defects') {
      // the tab's two views load with it (improve-web-performance, R6): the
      // list mounts now, the detail's code is asked for before a row is picked
      void LateDefectView.preload()
      flushTabData()
      // the case-defect marks ride the defect surface's engagement
      // (task 3): the walk reads the FRESH defects feed (the feeds
      // land first, then the walk — fix round 2), fires on the tab's
      // FIRST open, never on every settle (the fetch-budget contracts
      // pin the settle counts)
      if (!caseMarksLoaded) {
        caseMarksLoaded = true
        void onTestDefectsChanged()
      }
    }
  },
  { immediate: true },
)
watch([() => run.value, results, resultsRun, testrunId], () => {
  if (tabDataTimer) clearTimeout(tabDataTimer)
  tabDataTimer = setTimeout(() => {
    tabDataTimer = null
    fireTabData()
  }, 250)
})

// order changes refetch the flat set (the pager follows the new order)
watch(orderKey, () => void fetchResults())
// the wire half changes the fetch (add-message-search + the picker's
// predicates): the flat fetch refetches with the composed wire filter
// — the loaded set must reflect the server-side resolution (beyond any
// client page cap). Words/tags stay client-side (no refetch).
watch(resultsWire, (now, before) => {
  if (now !== before) {
    liveList.clear()
    void fetchResults()
  }
})

// (S6) the four inline popovers ride TorPopover now — outside-close,
// Esc and route-close are the layer stack's (L4/L15's one engine)
onMounted(() => {
  mountTotal += 1
  mountN.value = String(mountTotal)
  // the fold's mount run (fix-web-followups, design 1): the hash
  // watcher fires on change, and a hand-made `#<rid>&summary` link is
  // the route at setup
  if (!foldPickSegment()) foldSummarySegment()
  // ITEM 3: tab re-focus re-checks a finished run immediately (the
  // user's "on tab in view again")
  document.addEventListener('visibilitychange', onVisibilityChange)
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  document.documentElement.classList.remove('tor-split-dragging')
  // the fold's slide dies with the view (its classes live on .rp, its
  // timer would otherwise fire into a detached root)
  clearTimeout(foldSlideTimer)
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
  rsgseq++
  dtseq++
  fgseq++
})

const sortMenuOpen = ref(false)

// --- the windowed flat list (openspec improve-web-performance, rulings R1
//     and R2): the rows near the screen, spacers for the rest, the focused
//     row mounted wherever the reader scrolls ----------------------------------

const flatListEl = ref<HTMLElement | null>(null)
const flatWin = useVirtualList({
  container: flatListEl,
  count: computed(() => flatNodes.value.length),
  estimate: () => rowHeight(false, compact.value),
  keyAt: (i) => flatNodes.value[i]!.key,
  keepPlace: () => flatWaving,
  followsPlace: true,
})
// a new order or a merge moves rows without moving their number
watch(flatNodes, () => flatWin.refresh())

/** the flat row that holds the focus, by its row key */
const flatFocus = ref('')
/** the row a keyboard step is about to focus: mounted beside the focused one */
const flatTarget = ref('')
function onFlatFocusin(e: FocusEvent) {
  const row = (e.target as HTMLElement | null)?.closest?.('.trow') as HTMLElement | null
  if (row?.dataset.treeKey) flatFocus.value = row.dataset.treeKey
}
function onFlatFocusout(e: FocusEvent) {
  // a window that loses the focus says focusout too, to nobody, while its
  // row stays the focused one: a wheel over that window must not unmount it
  if (document.activeElement === e.target) return
  const to = e.relatedTarget as Node | null
  if (!to || !flatListEl.value?.contains(to)) flatFocus.value = ''
}

const flatKey = (n: { key: string }) => `r:${n.key}`
/** what the flat list renders, top to bottom */
const flatItems = computed(() => {
  const nodes = flatNodes.value
  // the focused row's neighbours too: every flat row is a tab stop, and Tab
  // and Shift+Tab take the next row of the list, not of the window
  const at = flatFocus.value ? nodes.findIndex((n) => flatKey(n) === flatFocus.value) : -1
  const target = flatTarget.value ? nodes.findIndex((n) => flatKey(n) === flatTarget.value) : -1
  const held = [...(at < 0 ? [] : [at - 1, at, at + 1]), target]
  return flatWin.slots(held).map((slot) =>
    slot.pad !== undefined
      ? { key: slot.pad, height: slot.height, node: undefined, index: -1 }
      : { key: nodes[slot.index]!.key, height: 0, node: nodes[slot.index]!, index: slot.index },
  )
})
const noneExpanded = new Set<string>()

async function stepFlat(from: string, dir: 1 | -1) {
  const to = stepKey(flatNodes.value.map(flatKey), from, dir)
  if (to === undefined) return
  const find = () =>
    [...(flatListEl.value?.querySelectorAll<HTMLElement>('.trow') ?? [])].find((r) => r.dataset.treeKey === to)
  if (!find()) {
    // beside the focused row, never instead of it: unmounting that row
    // fires its focusout, which would let go of the target too
    flatTarget.value = to
    await nextTick()
  }
  find()?.focus()
  flatTarget.value = ''
}

// --- the tree's place across a search: the tree hides behind the flat list
//     while a search, a transition or the defect filter owns the pane, and
//     comes back where the reader left it --------------------------------------

const treeHidden = computed(() => searchActive.value || transition.value !== '' || defectOnly.value)
let treePlace: number | null = null
watch(testrunId, () => {
  treePlace = null
})
watch(treeHidden, async (hidden) => {
  const pane = testsPaneEl.value
  if (!pane) return
  if (hidden) {
    // before the render: the pane still shows the tree
    treePlace = pane.scrollTop
    return
  }
  const place = treePlace
  treePlace = null
  if (place === null) return
  await nextTick()
  // a filter the server ran reads the tree again
  await treeRef.value?.settled()
  await nextTick()
  if (!treeHidden.value) pane.scrollTop = place
})

// --- tree keyboard (arrows walk rows, ± expand/collapse; the rows
//     themselves are tabindex=0 with Enter-select) --------------------------------------

function onBrowserKeydown(e: KeyboardEvent) {
  if (!['ArrowDown', 'ArrowUp', 'ArrowRight', 'ArrowLeft'].includes(e.key)) return
  // scoped to THIS browser element (review fix 10): the full-size dialog
  // renders a second report instance whose rows must not share the walk
  const scope = e.currentTarget as HTMLElement | null
  if (!scope) return
  const active = document.activeElement as HTMLElement | null
  const row = active && scope.contains(active) ? (active.closest('.trow') as HTMLElement | null) : null
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    // the walk is over the LIST's rows, mounted or not: the flat list's
    // while it owns the pane, else the tree's
    const flat = flatMode.value
    const some = flat ? flatNodes.value.length > 0 : !!scope.querySelector('.trow')
    if (!some) return
    e.preventDefault()
    const from = row && flat === !!flatListEl.value?.contains(row) ? (row.dataset.treeKey ?? '') : ''
    const dir = e.key === 'ArrowDown' ? 1 : -1
    if (flat) void stepFlat(from, dir)
    else void treeRef.value?.step(from, dir)
    return
  }
  if (!active || !row) return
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
  () =>
    statusActive.value || retryOnly.value || flakyOnly.value || transition.value !== '' || defectOnly.value || searchActive.value,
)
function clearFilters() {
  // the quick filters are tokens now (task 5): one model reset clears
  // status/retry/flaky AND the typed search together
  transition.value = ''
  defectOnly.value = false
  resultsFilter.value = ''
}

const durationText = computed(() => {
  const r = currentRun.value
  if (!r?.startedAt) return ''
  return humanDuration((r.endedAt ?? Date.now()) - r.startedAt)
})

</script>

<template>
  <!-- C2 (fix-one-shell): the ONE resource state — a missing run
       renders the empty-state grammar with the page's h1 and the way
       back (never a bare one-line error); a 5xx/network failure keeps
       Retry beside the back link -->
  <!-- THE REFUSED-SESSION STATE (the loop guard's latch): the ui/
       primitive carries the copy, the id line and the Retry; Sign out
       rides beside it as the state's second action (design §4) -->
  <div
    v-if="refusedState"
    class="rp-refused"
    data-testid="rp-refused-session"
  >
    <TorErrorState
      :message="refusedCopy.title"
      :guidance="refusedCopy.guidance"
      :correlation-id="refusedState.correlationId"
      @retry="retryRefused"
    />
    <button
      class="rp-refused-signout"
      type="button"
      data-testid="rp-refused-signout"
      @click="signOutFromRefused"
    >
      Sign out
    </button>
  </div>

  <TorResourceState
    v-else-if="runError"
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
      :size="20"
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
    :data-tor-mount="mountN"
    :class="{ 'rp-bare': !shellPresent, 'rp-scrolled': rpScrolled }"
    data-testid="testrun-report"
  >
    <!-- ══ LEFT: the only header + summary + filters + tree ══ -->
    <aside
      v-show="!treeCollapsed"
      class="rp-left"
    >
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
                :current-detail="currentRun"
                role="current"
                :ref-scope="currentRun?.externalRef || ''"
                :show-hidden="showHidden"
                @select="switchRun"
              />
            </template>
          </Breadcrumbs>
        </div>
        <TorPaneHeader
          :level="1"
          class="rp-panehead"
          :title="currentRun?.title || currentRun?.externalRef || shortId('run', testrunId)"
        >
          <!-- THE PANE HEAD on TorPaneHeader level 1 (add-ui-page-anatomy
               task 4.E; design 2's TWO ROWS, the master's form: this head is
               where the primitive was cut from). The TOP row: the back verb
               and the Overview verb in `nav` (buttons, not routes: the honest
               back is a push), the live dot and the controls in `actions`; the
               TITLE row: the primitive's h1 (the run's name). The primitive's
               `live` prop is a boolean; the connection is the store's states, so
               the dot rides the actions slot with its own state (the registry's
               precedent, CasesView). The surface's chrome (the raised
               background, the rule under the head the report paints because its
               list scrolls under it, the scroll fold) is the host's. -->
          <template #nav>
            <div class="rp-head-nav">
              <!-- THE HONEST BACK (this change): one level down per click,
                   never disabled — a test selection closes, a tab-local
                   selection (a defect's test list, an attachment preview)
                   closes, and the bottom level goes DETERMINISTICALLY to
                   the project's runs list (the ui-shell back law). -->
              <button
                ref="backBtnEl"
                type="button"
                class="tor-pane-header-verb tor-hit"
                data-testid="report-back-btn"
                :title="backTitle"
                :aria-label="backName"
                @click="onBackButton()"
              >
                <TorIcon
                  name="chevron-left"
                  :size="14"
                />
                <span>{{ backLabel }}</span>
              </button>
              <button
                v-if="overviewVerb"
                type="button"
                class="tor-pane-header-verb tor-hit"
                data-testid="report-overview-btn"
                title="Show the run overview"
                @click="onOverviewButton()"
              >
                <span>Overview</span>
              </button>
            </div>
          </template>
          <template #actions>
            <div class="rp-head-actions">
              <!-- ITEM 2: the view's own toggle renders ONLY when the shell
                   is absent (?nav=0) — with the shell on, the topbar's
                   ThemeToggle is the one control, never a duplicate -->
              <ThemeToggle v-if="!shellPresent" />
              <!-- THE ONE LIVE DOT (S6, §8.5): the connection state of the
                   report's own SSE consumer — the run's lifecycle badge
                   beside it says WHAT is live; this says whether updates
                   flow (idle renders nothing). On a run that is over it
                   shows only when the connection is lost (showLiveDot) -->
              <TorLiveDot
                v-if="showLiveDot"
                :state="live.conn"
                testid="report-live-dot"
              />
              <!-- ZEN (S6, §7.6): the report is a zen surface — reading
                   without app chrome; a no-op in bare (embed has none) -->
              <button
                v-if="shellPresent && zen.capable"
                type="button"
                class="rp-iconbtn tor-hit"
                data-testid="report-zen"
                :class="{ on: zenOn }"
                :title="zenOn ? 'Exit zen (F)' : 'Zen: hide app chrome (F)'"
                :aria-label="zenOn ? 'Exit zen' : 'Zen'"
                :aria-pressed="zenOn"
                @click="zen.toggle()"
              >
                <!-- the registry's concept for the glyph is `fullscreen`
                     (Allure's lineLayoutsMaximize2): `maximize` was never a
                     registry name and rendered the missing-glyph sentinel —
                     the "button two left of the 3 dots menu" (task 9) -->
                <TorIcon
                  name="fullscreen"
                  :size="14"
                />
              </button>
              <!-- THE 3-DOT MENU (S6): TorPopover's menu engine — the stack
                   owns Esc/outside/route-close and focus return; the WAI-ARIA
                   roving stays here (§3.6: pickers keep their own roving) -->
              <TorPopover
                v-model:open="menuOpen"
                kind="menu"
                label="Report actions"
                placement="bottom-end"
              >
                <template #trigger="{ props: tp }">
                  <button
                    v-bind="tp"
                    type="button"
                    class="rp-iconbtn tor-hit"
                    data-testid="report-menu"
                    aria-label="Report menu"
                    title="More actions"
                    @keydown.down.prevent="openMenu('first')"
                    @keydown.up.prevent="openMenu('last')"
                  >
                    <TorIcon
                      name="more"
                      :size="16"
                    />
                  </button>
                </template>
                <div
                  ref="menuEl"
                  class="rp-pop-in rp-menu"
                  @keydown="onMenuKeydown"
                >
                  <!-- E1's compact Group/Sort drills are RETIRED
                       (fix-mobile-report-regressions task 3, the owner's
                       override): the two controls ride the filter cluster as
                       compact labeled dropdowns at compact -->
                  <button
                    v-for="item in menuItems"
                    :key="item.key"
                    type="button"
                    class="rp-menu-item tor-ring-inset"
                    :class="{ danger: item.danger }"
                    role="menuitem"
                    :disabled="item.disabled"
                    :data-testid="`menu-${item.key}`"
                    @click="onMenu(item.key)"
                  >
                    {{ item.label }}
                  </button>
                </div>
              </TorPopover>
            </div>
          </template>
        </TorPaneHeader>

        <div
          ref="titleBlockEl"
          class="rp-titleblock"
        >
          <!-- the h1 is the primitive's (TorPaneHeader title; the id
               fallback is shortId, S6 §3.7.3: name fallbacks become name ||
               shortId — a raw 26-char ULID is never the resting label). This
               block is the title row's TAIL: the sub row and the fact line,
               the one unit the scroll fold returns to the pane -->
          <div class="rp-sub">
            <TorStatusChip
              v-if="currentRun"
              :status="currentRun.verdict || 'unknown'"
              compact
            />
            <span
              v-if="currentRun?.lifecycle === 'live'"
              class="rp-live"
            ><span
              class="tor-live-dot"
              aria-hidden="true"
            /> live now</span>
            <!-- fix-report-anatomy (design 3, C1; the owner: "58px", then
                 "Then use 88"): the RESTING lifecycle is said by absence — a
                 finished run prints no "finished" word (its 52 px are the
                 run id's room on this row); "closed" and, below, "finished
                 by <reason>" keep their words, "live now" its dot -->
            <span
              v-else-if="currentRun && currentRun.lifecycle !== 'finished'"
              class="rp-dim"
            >{{ currentRun.lifecycle }}</span>
            <span
              v-if="currentRun?.hidden"
              class="rp-hidden-tag"
              :title="`hidden by ${currentRun.hiddenBy || 'unknown'}${currentRun.hiddenReason ? `: ${currentRun.hiddenReason}` : ''}`"
            >{{ currentRun.purge ? 'deleted: purge pending' : 'hidden' }}</span>
            <!-- THE PINNED TAG (add-pin-to-cli-and-ui, ruling 3.4): the
                 hidden tag's own form and place — data, gated by nothing;
                 the whole sentence (the exemption and the quota law) in
                 the title, the pin glyph at the xs rung beside the word -->
            <span
              v-if="currentRun?.pinned"
              class="rp-pinned-tag"
              data-testid="rp-pinned-tag"
              title="Kept forever: cleanup skips this run. Its files still count toward the quota."
            ><TorIcon
               name="pin"
               :size="12"
             /> pinned</span>
            <span
              v-if="currentRun?.finishReason && currentRun.finishReason !== 'explicit'"
              class="rp-dim rp-finished"
              :title="`finished by ${currentRun.finishReason}`"
            >finished by {{ currentRun.finishReason }}</span>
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
              v-if="currentRun"
              :project="project"
              :testrun-id="testrunId"
              :milestone="currentRun.milestone"
              compact
              @assigned="onMilestoneAssigned"
            />
            <!-- THE RUN'S ID (add-ui-page-anatomy task 4.E, rule 7): through
                 TorEntityId — RUN- plus the last 7 characters, the full id in
                 title; the run's name stays the title above. A rich item, its
                 own element beside the line (never a fake string fact) -->
            <TorEntityId
              :id="testrunId"
              kind="run"
            />
          </div>
          <!-- THE FACT LINE (S6): the ONE TorMetaLine carries every
               fact, rich and string alike (S6's separator law): the
               build and commit chips are rich items (`{ key }` through
               the `item` slot) ahead of the string facts, in the order
               build, commit — the primitive's separator stands between
               them and the facts (add-project-git-link §6.2, closing
               the build chip's butt-joint). The external ref stays the
               string facts' FIRST ITEM (fix-audit-cluster-2's
               separator grammar keeps its place). -->
          <p
            v-if="currentRun"
            class="rp-meta"
          >
            <TorMetaLine
              class="tor-nums"
              :items="[
                buildOrder ? { key: 'build' } : '',
                commitLink && safeHref(commitLink.url) ? { key: 'commit' } : '',
                currentRun.externalRef && currentRun.title && currentRun.externalRef !== currentRun.title ? { key: 'ref' } : '',
                { key: 'time' },
                durationText ? `ran ${durationText}` : '',
              ]"
            >
            <template #item="{ item }">
              <template v-if="item.key === 'build'">
                <a
                  v-if="safeHref(buildUrl)"
                  class="tor-mono rp-ref rp-build rp-build-fact"
                  :href="safeHref(buildUrl)"
                  target="_blank"
                  rel="noopener noreferrer"
                  :title="`build.order ${buildOrder} (build ${buildOrder} of this CI job); opens the CI build`"
                >build {{ buildOrder }}</a><span
                  v-else
                  class="tor-mono rp-ref rp-build-fact"
                  :title="`build.order ${buildOrder} (the CI run number, captured by testo watch)`"
                >build {{ buildOrder }}</span>
              </template>
                <span
                  v-else-if="item.key === 'ref'"
                  class="rp-xref"
                  :title="String(currentRun.externalRef)"
                >{{ currentRun.externalRef }}</span>
                <span
                  v-else-if="item.key === 'time'"
                  data-testid="run-time-fact"
                  :title="absTime(runTimeFact(currentRun).at)"
                >{{ runTimeFact(currentRun).word }} {{ relTime(runTimeFact(currentRun).at) }}</span>
              <a
                v-else-if="item.key === 'commit'"
                class="tor-mono rp-ref rp-commit"
                data-testid="run-commit-chip"
                :href="safeHref(commitLink?.url)"
                target="_blank"
                rel="noopener noreferrer"
                :aria-label="`Commit ${commitLink?.value}`"
                :title="`Commit ${commitLink?.value} on ${commitHost}; opens the commit`"
              >{{ commitLink?.value?.slice(0, 7) }}</a>
            </template>
            </TorMetaLine>
          </p>
          <!-- the fact line's room before the facts arrive (R10: below the
               wide tier the head holds its height, so the tabs never move) -->
          <p
            v-else
            class="rp-meta rp-meta-held"
            aria-hidden="true"
          >
            <span>&nbsp;</span>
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

      <!-- ITEM 2 (report-v3) → OVERHAUL-TEST-DETAIL: the strip reads
             Tests / Meta / Defects / Attachments and the ACTIVE tab
             owns the FULL HEIGHT below it (the oracle's own section
             anatomy) — the filter cluster and the tree render only
             under Tests; the height-capped panel and its compact fold
             are retired. -->
      <div class="rp-pane-head">
        <!-- the SHARED strip (fix-case-view-parity P1-6): PaneTabStrip
             carries the anatomy + WAI-ARIA pattern once for every
             surface — ids keep the pinned pane-tab-* names -->
        <PaneTabStrip
          :tabs="paneTabDefs"
          :model-value="paneTab"
          label="Run summary sections"
          id-prefix="pane-tab"
          @update:model-value="onPaneTabClick($event as PaneTab)"
        />
      </div>
      <!-- THE TAB PANES (task 2 persistence): each pane is its own
             scroll container, mounts on first visit, and STAYS MOUNTED
             (v-show) while the report is open — the tree never
             refetches on a tab return, Meta keeps its collapsed
             sections, every pane keeps its scroll -->
      <div class="rp-tabpanes">
        <!-- TESTS: the sticky filter cluster + the tree, ONLY under
               this tab (the owner's layout law) -->
        <div
          v-if="paneVisited.has('tests')"
          v-show="paneTab === 'tests'"
          id="pane-panel-tests"
          ref="testsPaneEl"
          class="rp-tabpane rp-tests"
          :class="{ 'rp-tests-held': !currentRun }"
          role="tabpanel"
          data-testid="pane-panel-tests"
          aria-labelledby="pane-tab-tests"
          @scroll.passive="onTestsPaneScroll"
        >
          <!-- WHAT FAILED, ABOVE THE TESTS (openspec improve-run-view R7):
               below 1024 the overview is a sheet, so the failed tests stand
               first here, inside the tab's own scroll; any filter, search
               or quick filter takes the room back. From 1024 up the pane's
               overview holds the card -->
          <RunAttention
            v-if="!wide && hasFailures"
            v-show="!filtering"
            class="rp-attention"
            :project="project"
            :testrun-id="testrunId"
            :testrun="currentRun"
            :rows="3"
            :heading-level="2"
            hold
          />
          <!-- the STICKY filter cluster (awesome pins its search+filters
             above the tree; ours does exactly that) -->
          <div class="rp-controls">
            <!-- §8.5 row 2: the new-items pill — arrivals from a live
                 true-up wait here while the reader is anywhere but the
                 top of a newest-first list; Show merges + re-reads the
                 tree -->
            <TorNewItemsPill
              v-if="livePending > 0"
              class="rp-live-pill"
              :count="livePending"
              noun="results"
              noun-singular="result"
              testid="report-new-results-pill"
              @reveal="revealLiveRows"
            />
            <!-- THE FILTER BAR on TorFilterBar (add-ui-page-anatomy task
                 4.E; design 2): the report's own order — SEARCH, then
                 QUICK, then STATUS — in the three slots; the sticky
                 posture, the raised surface and the rule are this
                 wrapper's (the chrome is the host's). The one TorFilter
                 (with the tags menu beside it, the kept parity surface)
                 rides `search`; the quick row and the Σ counts in theirs -->
            <TorFilterBar label="Filter tests">
              <template #search>
                <div class="rp-search">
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
                  <TorPopover
                    v-model:open="tagMenuOpen"
                    kind="menu"
                    label="Tags"
                    placement="bottom-start"
                  >
                    <template #trigger="{ props: tp }">
                      <button
                        v-bind="tp"
                        type="button"
                        class="rp-search-tags tor-hit"
                        title="Filter by tag"
                        data-testid="report-tags-btn"
                      >
                        <TorIcon
                          name="tag"
                          :size="12"
                        />
                      </button>
                    </template>
                    <div class="rp-pop-in rp-pop-tags">
                      <p class="rp-pop-hint">
                        click to add: or type <code>key:value</code> in the bar
                      </p>
                      <button
                        v-for="t in tagOptions"
                        :key="t.value"
                        type="button"
                        class="rp-pop-item tor-ring-inset"
                        role="menuitem"
                        :class="{ active: tagActive(t.value) }"
                        @click="addTagChip(t.value)"
                      >
                        <span class="tor-mono rp-pop-tag">{{ t.value }}</span>
                        <span class="rp-dim tor-nums">{{ t.n }}</span>
                      </button>
                      <!-- the index on its way or lost (R7): never "no tags"
                   before it has answered. A menu holds menu items, so the
                   loading line is a disabled one and the failure's words
                   describe its Retry -->
                      <button
                        v-if="indexState === 'loading' && !tagOptions.length"
                        type="button"
                        class="rp-pop-item rp-pop-wait tor-ring-inset"
                        role="menuitem"
                        aria-disabled="true"
                        aria-busy="true"
                      >
                        Loading tags…
                      </button>
                      <div
                        v-else-if="indexState === 'failed'"
                        class="rp-pop-tags-failed"
                      >
                        <p
                          id="rp-tags-failed"
                          class="rp-pop-hint"
                        >
                          The tags did not load
                        </p>
                        <button
                          type="button"
                          class="rp-pop-item tor-ring-inset"
                          role="menuitem"
                          aria-describedby="rp-tags-failed"
                          @click="fetchSearchIndex()"
                        >
                          <TorIcon
                            name="refresh"
                            :size="12"
                          />
                          Retry
                        </button>
                      </div>
                      <p
                        v-else-if="indexState === 'ready' && !tagOptions.length"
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
                          class="rp-pop-item tor-ring-inset"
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
                        v-else-if="indexState === 'ready' && !tagOptions.length && !messageOptions.length"
                        class="rp-pop-hint"
                      >
                        no tags or failure messages in this run
                      </p>
                    </div>
                  </TorPopover>
                </div>
              </template>
              <template #quick>
                <!-- fix round (the sonnet review): the row SPLITS — the
                 chips scroll in an INNER wrapper; the Transition/Sort
                 MENUS stay outside it as .rp-quick's direct children.
                 A position:absolute popover must never live inside a
                 scroll container: overflow-x:auto forces overflow-y
                 auto (CSS spec) and clips the menu at EVERY width —
                 at 1280 the Sort menu (191px) sat clipped inside the
                 26px row and never showed -->
                <div class="rp-quick">
                  <div
                    ref="quickRowEl"
                    class="rp-quick-scroll"
                    :data-scroll="quickFade"
                  >
                    <!-- THE FAILURES QUICK FILTER — the retired Failures tab's
                   one-gesture equivalent (the owner: "failures we can
                   just filter (and use flat view) which gives the same
                   result"): failed+broken in one toggle, flat view on -->
                    <button
                      v-if="hasFailures"
                      type="button"
                      class="rp-qbtn rp-qbtn-low tor-hit"
                      :class="{ on: failuresQuick }"
                      :aria-pressed="failuresQuick"
                      title="Show this run’s failures: failed + broken, flat per-case view"
                      data-testid="quick-failures"
                      @click="toggleFailuresQuick"
                    >
                      <TorIcon
                        name="alert"
                        :size="12"
                      />
                      <span class="rp-qbtn-text">Failures</span>
                    </button>
                    <button
                      type="button"
                      class="rp-qbtn rp-qbtn-low tor-hit"
                      :class="{ on: retryOnly }"
                      :aria-pressed="retryOnly"
                      title="Show results that were rerun"
                      data-testid="quick-retry"
                      @click="toggleRetry"
                    >
                      <TorIcon
                        name="refresh"
                        :size="12"
                      />
                      <span class="rp-qbtn-text">Retry</span>
                    </button>
                    <button
                      type="button"
                      class="rp-qbtn tor-hit"
                      :class="{ on: flakyOnly }"
                      :aria-pressed="flakyOnly"
                      title="Show unstable tests"
                      data-testid="quick-flaky"
                      @click="toggleFlaky"
                    >
                      <TorIcon
                        name="flaky"
                        :size="12"
                      />
                      <span class="rp-qbtn-text">Flaky</span>
                    </button>
                    <!-- THE DEFECT QUICK FILTER (task 3: "muted, confirmed or
                     suggestion … Should be a quick filter access"): cases
                     carrying a defect mark in this run — confirmed defect
                     or pending suggestion — in the flat per-case view -->
                    <button
                      type="button"
                      class="rp-qbtn tor-hit"
                      :class="{ on: defectOnly }"
                      :aria-pressed="defectOnly"
                      title="Show tests with a defect mark in this run (confirmed defect or pending suggestion)"
                      data-testid="quick-defect"
                      @click="toggleDefectOnly"
                    >
                      <TorIcon
                        :name="ENTITY_GLYPH.defects"
                        :size="12"
                      />
                      <span class="rp-qbtn-text">Defect</span>
                    </button>
                    <div class="rp-trans">
                      <TorPopover
                        v-model:open="transitionMenuOpen"
                        kind="menu"
                        label="Transition"
                        placement="bottom-end"
                      >
                        <template #trigger="{ props: tp }">
                          <button
                            v-bind="tp"
                            type="button"
                            class="rp-qbtn tor-hit"
                            :class="{ on: transition !== '' }"
                            title="Filter by status transition (vs the previous run)"
                            data-testid="quick-transition"
                          >
                            <TorIcon
                              :name="(TRANSITIONS.find((t) => t.value === transition)?.icon ?? 'timeline')"
                              :size="12"
                            />
                            <span class="rp-qbtn-text">{{ transition === '' ? 'Transition' : TRANSITIONS.find((t) => t.value === transition)?.label }}</span>
                            <TorIcon
                              class="rp-caret"
                              name="chevron-down"
                              :size="12"
                            />
                          </button>
                        </template>
                        <div class="rp-pop-in">
                          <button
                            v-for="t in TRANSITIONS"
                            :key="t.value"
                            type="button"
                            class="rp-pop-item tor-ring-inset"
                            role="menuitem"
                            :class="{ active: transition === t.value }"
                            :title="t.hint"
                            :data-testid="`transition-${t.value}`"
                            @click="transition = transition === t.value ? '' : t.value; transitionMenuOpen = false"
                          >
                            <TorIcon
                              :name="t.icon"
                              :size="12"
                            />
                            <span class="rp-pop-label">{{ t.label }}</span>
                            <span
                              v-if="transition === t.value"
                              class="rp-pop-check"
                              aria-hidden="true"
                            >✓</span>
                          </button>
                        </div>
                      </TorPopover>
                    </div>
                  </div>
                  <button
                    v-if="anyFilter"
                    type="button"
                    class="rp-qclear tor-hit"
                    data-testid="quick-clear"
                    @click="clearFilters"
                  >
                    Clear
                  </button>
                  <!-- THE ORDER MENU MOVED (fix-report-overview item 4, the
                   owner: "move the order menu down to the hierarchy
                   selection, and just with a order icon") — the sort
                   trigger rides the hierarchy row now (the sidebar's
                   head-tools slot), icon-only; this row keeps its
                   slack for the filter chips (the Failures cut-off) -->
                </div>
              </template>
              <template #status>
                <!-- ONE status row (awesome parity → fix-report-overview
               §5.3): the row is a TorStatusCounts GROUP (overflow=scroll,
               zero=show, the measured name ladder) — each .rp-sbtn
               hosts a TorStatusCount chip: quiet name + the capsule
               with icon + count; Total gains its Σ. MULTI-SELECT
               (item 10): a SET — Total IS the empty set (on when
               nothing is picked; clicking it clears the others),
               every status button toggles independently; the .on /
               disabled states stay on the BUTTON, never the count -->
                <TorStatusCounts
                  ref="statusGroup"
                  class="rp-statusrow"
                  role="group"
                  aria-label="Filter by status"
                  :data-scroll="statusFade"
                  :counts="statusCounts"
                  :statuses="['failed', 'broken', 'passed', 'skipped']"
                  variant="chip"
                  name="auto"
                  zero="show"
                  overflow="scroll"
                >
                  <button
                    type="button"
                    class="rp-sbtn rp-sbtn-total tor-hit"
                    :class="{ on: !statusActive }"
                    :aria-pressed="!statusActive"
                    :disabled="readCounters?.total === undefined"
                    :data-testid="'status-total'"
                    @click="toggleStatus('')"
                  >
                    <TorStatusCount
                      status="total"
                      :count="readCounters?.total"
                      :selected="!statusActive"
                    />
                  </button>
                  <button
                    v-for="s in [
                      { key: 'failed', n: readCounters?.failed },
                      { key: 'broken', n: readCounters?.broken },
                      { key: 'passed', n: readCounters?.passed },
                      { key: 'skipped', n: readCounters?.skipped },
                    ]"
                    :key="s.key"
                    type="button"
                    class="rp-sbtn tor-hit"
                    :class="[s.key, { on: statusSet.has(s.key) }]"
                    :aria-pressed="statusSet.has(s.key)"
                    :disabled="!s.n"
                    :data-testid="`status-${s.key}`"
                    @click="toggleStatus(s.key as StatusKey)"
                  >
                    <TorStatusCount
                      :status="s.key"
                      :count="s.n"
                      :selected="statusSet.has(s.key)"
                    />
                  </button>
                </TorStatusCounts>
              </template>
            </TorFilterBar>

            <!-- GROUP + SORT NEXT TO THE FILTER (fix-mobile-report-regressions
                 task 3 — the owner's override of E1: "The order and groupby
                 menu should move down next to the filter"). Compact only:
                 two compact labeled dropdowns (the control's name, its
                 CURRENT value, a caret) over the sidebar's exposed seam —
                 the sidebar stays the one owner of the grouping state -->
            <div
              v-if="compact"
              class="rp-arrange"
              role="group"
              aria-label="Arrange the results"
              data-testid="report-arrange"
            >
              <TorPopover
                v-model:open="compactGroupOpen"
                kind="menu"
                label="Group results by"
                placement="bottom-start"
              >
                <template #trigger="{ props: tp }">
                  <button
                    v-bind="tp"
                    type="button"
                    class="rp-qbtn rp-arrange-btn tor-hit"
                    :title="`Group by: ${compactGroupLabel || 'loading…'}`"
                    data-testid="report-group"
                  >
                    <TorIcon
                      name="sitemap"
                      :size="14"
                    />
                    <span class="rp-arrange-name">Group</span>
                    <span class="rp-arrange-val">{{ compactGroupLabel || '…' }}</span>
                    <TorIcon
                      class="rp-caret"
                      name="chevron-down"
                      :size="12"
                    />
                  </button>
                </template>
                <div class="rp-pop-in rp-sort-pop">
                  <button
                    v-for="g in compactGroupOptions"
                    :key="g.value"
                    type="button"
                    class="rp-pop-item tor-ring-inset"
                    role="menuitemradio"
                    :class="{ active: treeRef?.groupingActive === g.value }"
                    :aria-checked="treeRef?.groupingActive === g.value"
                    :data-testid="`group-${g.value}`"
                    @click="pickCompactGroup(g.value)"
                  >
                    <TorIcon
                      v-if="g.icon"
                      :name="g.icon"
                      :size="14"
                    />
                    <span class="rp-pop-label">{{ g.label }}</span>
                    <span
                      v-if="treeRef?.groupingActive === g.value"
                      class="rp-pop-check"
                      aria-hidden="true"
                    >✓</span>
                  </button>
                </div>
              </TorPopover>
              <TorPopover
                v-model:open="compactSortOpen"
                kind="menu"
                label="Sort results"
                placement="bottom-start"
              >
                <template #trigger="{ props: tp }">
                  <button
                    v-bind="tp"
                    type="button"
                    class="rp-qbtn rp-arrange-btn tor-hit"
                    :title="`Sort by: ${orderLabel}`"
                    data-testid="report-order-compact"
                  >
                    <TorIcon
                      name="sort"
                      :size="14"
                    />
                    <span class="rp-arrange-name">Sort</span>
                    <span class="rp-arrange-val">{{ orderLabel }}</span>
                    <TorIcon
                      class="rp-caret"
                      name="chevron-down"
                      :size="12"
                    />
                  </button>
                </template>
                <div class="rp-pop-in rp-sort-pop">
                  <button
                    v-for="o in ORDERS"
                    :key="o.value"
                    type="button"
                    class="rp-pop-item tor-ring-inset"
                    role="menuitemradio"
                    :class="{ active: orderKey === o.value }"
                    :aria-checked="orderKey === o.value"
                    :data-testid="`order-compact-${o.value}`"
                    @click="orderKey = o.value; compactSortOpen = false"
                  >
                    <span class="rp-pop-label">{{ o.label }}</span>
                    <span
                      v-if="orderKey === o.value"
                      class="rp-pop-check"
                      aria-hidden="true"
                    >✓</span>
                  </button>
                </div>
              </TorPopover>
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
            <ResultsTreeSidebar
              v-show="!treeHidden"
              ref="treeRef"
              :project="project"
              :testrun-id="testrunId"
              :filter="treeFilter"
              :show-hidden="showHidden"
              :defect-states="caseDefectMap"
              initial-expansion="first-failure"
              :offer-flat="true"
              :fold-head-compact="true"
              :order="orderKey"
              :selected-result-id="selected?.id ?? ''"
              flow
              @select="(node: TreeNode | null) => {
                if (node?.type === 'result' && node.result) selectResult(node.result)
              }"
              @group-by="onHierarchyChoice"
            >
              <!-- THE ORDER MENU ON THE HIERARCHY ROW (fix-report-overview
                   item 4, the owner: "move the order menu down to the
                   hierarchy selection, and just with a order icon"):
                   icon-only trigger — the full words ride the title +
                   aria-label; the menu is the same rp-pop vocabulary -->
              <template #head-tools>
                <TorPopover
                  v-model:open="sortMenuOpen"
                  kind="menu"
                  label="Sort results"
                  placement="bottom-end"
                >
                  <template #trigger="{ props: tp }">
                    <button
                      v-bind="tp"
                      type="button"
                      class="rp-sortbtn rp-sortbtn-ico tor-hit"
                      :aria-label="`Sort by: ${orderLabel}`"
                      :title="`Sort by: ${orderLabel}`"
                      data-testid="report-order"
                    >
                      <TorIcon
                        class="rp-sort-ico"
                        :name="orderKey.endsWith(':desc') ? 'sort-down' : 'sort-up'"
                        :size="12"
                      />
                      <TorIcon
                        class="rp-caret"
                        name="chevron-down"
                        :size="12"
                      />
                    </button>
                  </template>
                  <div class="rp-pop-in rp-sort-pop">
                    <button
                      v-for="o in ORDERS"
                      :key="o.value"
                      type="button"
                      class="rp-pop-item tor-ring-inset"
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
                </TorPopover>
              </template>
            </ResultsTreeSidebar>
            <div
              v-if="flatMode"
              class="rp-flatwrap"
            >
              <!-- the order trigger's FLAT-MODE HOME: the sidebar (and
                   its hierarchy row) hides while search / transition /
                   defect filters own the pane — the same icon-only
                   trigger rides the flat list's head so sorting never
                   loses its handle -->
              <div
                v-if="searchActive || transition !== '' || defectOnly"
                class="rp-flat-head"
              >
                <TorPopover
                  v-model:open="sortMenuOpen"
                  kind="menu"
                  label="Sort results"
                  placement="bottom-end"
                >
                  <template #trigger="{ props: tp }">
                    <button
                      v-bind="tp"
                      type="button"
                      class="rp-sortbtn rp-sortbtn-ico tor-hit"
                      :aria-label="`Sort by: ${orderLabel}`"
                      :title="`Sort by: ${orderLabel}`"
                      data-testid="report-order"
                    >
                      <TorIcon
                        class="rp-sort-ico"
                        :name="orderKey.endsWith(':desc') ? 'sort-down' : 'sort-up'"
                        :size="12"
                      />
                      <TorIcon
                        class="rp-caret"
                        name="chevron-down"
                        :size="12"
                      />
                    </button>
                  </template>
                  <div class="rp-pop-in rp-sort-pop">
                    <button
                      v-for="o in ORDERS"
                      :key="o.value"
                      type="button"
                      class="rp-pop-item tor-ring-inset"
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
                </TorPopover>
              </div>
              <!-- THE HONEST LOADING, IN THE LIST BODY
                   (fix-report-overview item 5, the owner: "When I open
                   a test run I see a list loading placeholder above
                   The hiearchy seelctor, thies does not make sense"):
                   the tree's first load is covered by the sidebar's OWN
                   skeleton (below the hierarchy dropdown,
                   show-when-ready); this LIST-shaped placeholder
                   (status dot + name line + count — the owner's
                   report 2) renders only inside the flat list's body,
                   never floating above the hierarchy selector or the
                   quick-filter row -->
              <ul
                v-if="resultsLoading && !results.length"
                class="rp-skelrows"
                data-testid="report-results-loading"
                aria-busy="true"
              >
                <li
                  v-for="i in 9"
                  :key="i"
                  class="rp-skelrow"
                >
                  <span class="rp-skblock sq tor-shimmer" />
                  <span class="rp-skblock w60 tor-shimmer" />
                  <span class="rp-skblock w15 tor-shimmer" />
                </li>
              </ul>
              <p
                v-else-if="transitionsLoading"
                class="rp-none"
                aria-busy="true"
              >
                Deriving transitions…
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
                ref="flatListEl"
                class="rp-flat"
                @focusin="onFlatFocusin"
                @focusout="onFlatFocusout"
              >
                <template
                  v-for="item in flatItems"
                  :key="item.key"
                >
                  <li
                    v-if="!item.node"
                    class="rp-flat-pad"
                    role="presentation"
                    aria-hidden="true"
                    :style="{ height: `${item.height}px` }"
                  />
                  <li
                    v-else
                    :ref="(el) => flatWin.measure(item.index, el as HTMLElement | null)"
                    :aria-posinset="item.index + 1"
                    :aria-setsize="flatNodes.length"
                  >
                    <TreeNodeRow
                      :node="item.node"
                      :depth="0"
                      :order="item.index + 1"
                      :expanded="noneExpanded"
                      :selected-path="selected?.id === item.node.key ? item.node.path : ''"
                      :selected-result-id="selected?.id"
                      :subtitle="item.node.subtitle"
                      :retries="item.node.retries"
                      :defect-states="caseDefectMap"
                      @select="item.node.result && selectResult(item.node.result)"
                    />
                  </li>
                </template>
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

        <!-- ══ META (the owner: "Meta shows Envs and Executor, full
               height. On the right show the overview"): the properties
               in the MetadataSection anatomy, sectioned — the oracle
               lists executor first — plus the run's rendered links -->
        <div
          v-if="paneVisited.has('meta')"
          v-show="paneTab === 'meta'"
          id="pane-panel-meta"
          class="rp-tabpane rp-tabbody"
          role="tabpanel"
          data-testid="pane-panel-meta"
          aria-labelledby="pane-tab-meta"
        >
          <!-- the pinned body testid rides an inner wrapper (display:
               contents — zero layout impact): one element, one testid,
               both consumers (the pane linkage tests + the body tests) */ -->
          <div
            class="rp-tabbody-inner"
            data-testid="run-meta-body"
          >
            <!-- the envelope's first load: the properties' shape (a key
               line + a value line per row), never a blank pane -->
            <ul
              v-if="!currentRun"
              class="rp-skelrows rp-meta-skel"
              data-testid="run-meta-loading"
              aria-busy="true"
            >
              <li
                v-for="i in 5"
                :key="i"
                class="rp-skelrow"
              >
                <span class="rp-skblock w25k tor-shimmer" />
                <span class="rp-skblock w60 tor-shimmer" />
              </li>
            </ul>
            <MetadataSection
              v-else-if="metaExecutorRows.length"
              class="rp-meta"
              title="Executor"
              :rows="metaExecutorRows"
              :limit="8"
              data-testid="run-meta-executor"
            />
            <MetadataSection
              v-if="metaEnvRows.length"
              class="rp-meta"
              title="Environments"
              :rows="metaEnvRows"
              :limit="8"
              data-testid="run-meta-env"
            />
            <MetadataSection
              v-if="metaOtherRows.length"
              class="rp-meta"
              title="Other"
              :rows="metaOtherRows"
              :limit="8"
              data-testid="run-meta-other"
            />
            <MetadataSection
              v-if="resultLinks.length"
              class="rp-meta"
              title="Links"
              :count="resultLinks.length"
              data-testid="run-meta-links"
            >
              <template #body>
                <ul class="rp-links">
                  <li
                    v-for="l in resultLinks"
                    :key="`${l.label}-${l.url}`"
                  >
                    <a
                      v-if="safeHref(l.url)"
                      :href="safeHref(l.url)"
                      target="_blank"
                      rel="noopener noreferrer"
                    ><TorIcon
                      name="link"
                      :size="12"
                    /> {{ l.label }}</a>
                    <span
                      v-else
                      class="inert"
                      title="non-http link not made clickable"
                    ><TorIcon
                      name="link"
                      :size="12"
                    /> {{ l.label }}</span>
                  </li>
                </ul>
              </template>
            </MetadataSection>
            <p
              v-if="currentRun && !metaExecutorRows.length && !metaEnvRows.length && !metaOtherRows.length"
              class="rp-none"
            >
              No metadata recorded on this testrun.
              <span class="rp-dim">{{ currentRun.lifecycle === 'live' ? 'The upload’s executor context and environment properties land here.' : 'environment.properties and executor context from an upload appear here.' }}</span>
            </p>
          </div>
        </div>

        <!-- ══ DEFECTS (fix-defect-surfaces-2 C, the owner's correction
               2026-11-19: "I want a list of tests with the defect in
               the main defect tab for a test run. No drop down menu,
               just a list with all defects (confirmed and suggestion)
               with same or similar filters as in the main defect view.
               When I select a defect show the defect details on the
               right, including a list with all tests in this test
               run"): the MAIN VIEW's shape, run-scoped — a flat
               unified list (this run's defects + its pending
               suggestions, the blue clock state) behind the main
               view's chips (Open/Closed/Suggested; no Muted) and the
               SAME defects-context TorFilter the registry mounts, the
               hidden non-removable testrun== scope ANDing with
               whatever the viewer adds; the FULL DefectView on the
               right with the run-scoped tests list above it. The
               picker composition is gone (DefectPicker deleted). -->
        <div
          v-if="paneVisited.has('defects')"
          v-show="paneTab === 'defects'"
          id="pane-panel-defects"
          class="rp-tabpane rp-tabbody"
          role="tabpanel"
          data-testid="pane-panel-defects"
          aria-labelledby="pane-tab-defects"
        >
          <div
            class="rp-tabbody-inner"
            data-testid="run-defects-body"
          >
            <!-- THE FLAT LIST (fix-defect-surfaces-2 C + the owner's
                 refinement 2: "No drop down menu, just a list with all
                 defects (confirmed and suggestion) with same or similar
                 filters as in the main defect view. In a testrun I
                 should also be able to merge, delete and mute defects
                 (with checkboxes, same as with the main defect view)"):
                 the MAIN VIEW'S OWN LANE mounted on this run's scoped
                 feeds — the chips, the search, the structured filter
                 (the hidden non-removable testrun== scope ANDs on the
                 wire), the TWO-LINE rows and the checkbox bulk bar are
                 the registry's own components, never a fork. The DETAIL
                 rides the report's right plane (refinement 1). -->
            <div
              v-if="!defectsLoadError && (defectsUnread || (defectsLoading && !runDefectRows.length))"
              class="rp-defrows-loading"
              data-testid="run-defects-loading"
              aria-busy="true"
            >
              <ul class="rp-skelrows">
                <li
                  v-for="i in 6"
                  :key="i"
                  class="rp-skelrow"
                >
                  <span class="rp-skblock sq tor-shimmer" />
                  <span class="rp-skblock w60 tor-shimmer" />
                  <span class="rp-skblock w15 tor-shimmer" />
                </li>
              </ul>
            </div>
            <template v-else>
              <LateRegistryLane
                :project="project"
                :rows="defectListRows"
                :titled="false"
                :selecting="defectSelecting"
                :chips="defectChips"
                :chip-counts="defectChipCounts"
                :total-count="defectTotalCount"
                :page-totals="defectPageTotals"
                :search="defectSearch"
                :filter="defectFilter"
                :filter-error="defectsFilterError"
                :unread="!!defectsLoadError || defectsCountsUnread"
                :load-error="defectsLoadError"
                :cat="defectCat"
                :override="defectMatch === 'override'"
                :empty-copy="defectsEmptyCopy"
                :sort-key="defectSortKey"
                :sort-dir="defectSortDir"
                :selected-ids="defectSelectedIds"
                :selected-row-id="defectSelectionId"
                :cursor-id="defectCursorId"
                :acting="defectActing"
                :all-shown-selected="defectAllSelected"
                :bulk-mute-cases="defectBulk.bulkMuteCases.value"
                :bulk-mute-loading="defectBulk.bulkMuteLoading.value"
                view="list"
                :timelines="defectTimelines"
                @chip="toggleDefectChip"
                @chip-clear="defectChips = new Set()"
                @update:search="defectSearch = $event"
                @update:filter="defectFilter = $event"
                @update:cat="defectCat = $event"
                @toggle-override="defectMatch = defectMatch === 'override' ? '' : 'override'"
                @sort="toggleDefectSort"
                @view="() => {}"
                @select="defectSelecting = true"
                @select-done="defectSelecting = false"
                @toggle-row="toggleDefectRowSel"
                @toggle-all="toggleDefectAll"
                @bulk-transition="defectBulk.bulkTransition"
                @bulk-transition-now="(to: string) => defectBulk.bulkTransition(to, true)"
                @bulk-category="defectBulk.bulkCategory"
                @bulk-merge="defectBulk.bulkMerge"
                @queue-merge="defectBulk.queueMergeMany"
                @bulk-mute-open="defectBulk.openBulkMute"
                @bulk-mute-done="defectBulk.onBulkMuteDone"
                @queue-bulk="defectBulk.queueBulk"
                @clear="defectSelectedIds = new Set()"
                @open="onPickDefectRow"
                @primary="onDefectRowPrimary"
                @set-cursor="(id: string) => (defectCursorId = id)"
                @toggle-help="() => {}"
                @retry="retryDefects"
              />
              <p
                v-if="defectsFeedNote"
                class="rp-none rp-deflist-note"
                data-testid="run-defects-note"
              >
                {{ defectsFeedNote }}
                <button
                  type="button"
                  class="tor-verb"
                  data-testid="run-defects-retry"
                  @click="retryDefects"
                >
                  Retry
                </button>
              </p>
              <p
                v-if="defectsRows.length > DEFECT_FETCH_CAP"
                class="rp-none rp-deflist-cap"
              >
                + defects beyond the first {{ DEFECT_FETCH_CAP }}: open this run in Defects.
              </p>
              <!-- the footer (the cross-surface escape hatch) -->
              <div
                class="rp-defects-footer"
                data-testid="run-defects-footer"
              >
                <router-link
                  class="rp-defects-all tor-hit"
                  data-testid="run-defects-all"
                  :to="{ name: 'defects', params: projectParams(project), query: { filter: `testrun==${testrunId}` } }"
                >This run in Defects →</router-link>
              </div>
            </template>
          </div>
        </div>

        <!-- ══ ATTACHMENTS (the owner: "Attachments should only show
               Global Attachments, Full height on the left, if clicked
               show the attachment on the right plane"): the run's
               globals only — attachments + captures, errors in their
               fold below -->
        <div
          v-if="paneVisited.has('attachments')"
          v-show="paneTab === 'attachments'"
          id="pane-panel-attachments"
          class="rp-tabpane rp-tabbody"
          role="tabpanel"
          data-testid="pane-panel-attachments"
          aria-labelledby="pane-tab-attachments"
        >
          <div
            class="rp-tabbody-inner"
            data-testid="run-attachments-body"
          >
            <!-- the envelope's first load: the globals list's shape (file
               icon + name + size), never a blank pane -->
            <ul
              v-if="runLoading && !run"
              class="rp-skelrows"
              data-testid="run-attachments-loading"
              aria-busy="true"
            >
              <li
                v-for="i in 4"
                :key="i"
                class="rp-skelrow"
              >
                <span class="rp-skblock sq tor-shimmer" />
                <span class="rp-skblock w60 tor-shimmer" />
                <span class="rp-skblock w15 tor-shimmer" />
              </li>
            </ul>
            <template v-else-if="globalAttachmentRows.length || globalCaptureRows.length">
              <p
                v-if="globalAttachmentRows.length"
                class="rp-scope-hint"
              >
                Global attachments
              </p>
              <ul class="rp-globals">
                <li
                  v-for="a in globalAttachmentRows"
                  :key="a.id"
                >
                  <button
                    type="button"
                    class="rp-global-row tor-ring-inset"
                    :class="{ sel: selectedAttachmentId === a.id }"
                    :aria-pressed="selectedAttachmentId === a.id"
                    :data-testid="`run-global-row-${a.id}`"
                    :title="`${a.name} (${a.mime || 'unknown type'}, ${humanBytes(a.size)}); click to preview`"
                    @click="selectAttachment(a.id)"
                  >
                    <TorIcon
                      class="rp-global-ico"
                      name="attachment"
                      :size="16"
                    />
                    <span class="rp-global-name">{{ a.name }}</span>
                    <span class="rp-dim tor-nums">{{ humanBytes(a.size) }}</span>
                  </button>
                </li>
              </ul>
              <p
                v-if="globalCaptureRows.length"
                class="rp-scope-hint"
              >
                Captures
              </p>
              <ul class="rp-globals">
                <li
                  v-for="a in globalCaptureRows"
                  :key="a.id"
                >
                  <button
                    type="button"
                    class="rp-global-row tor-ring-inset"
                    :class="{ sel: selectedAttachmentId === a.id }"
                    :aria-pressed="selectedAttachmentId === a.id"
                    :data-testid="`run-global-row-${a.id}`"
                    :title="`${a.name} (${a.mime || 'text'}); click to preview`"
                    @click="selectAttachment(a.id)"
                  >
                    <TorIcon
                      class="rp-global-ico"
                      name="file"
                      :size="16"
                    />
                    <span class="rp-global-name">{{ a.name }}</span>
                    <span class="rp-dim tor-nums">{{ humanBytes(a.size) }}</span>
                  </button>
                </li>
              </ul>
            </template>
            <p
              v-else
              class="rp-none"
            >
              No global attachments on this run.
              <span class="rp-dim">Per-test attachments live on each test’s detail.</span>
            </p>
            <!-- GLOBAL ERRORS keep their fold (the C2 grammar; nothing
                 when the run carries none) -->
            <RunGlobalsFold
              :project="project"
              :testrun-id="testrunId"
              :globals="runGlobals"
              only-errors
            />
          </div>
        </div>
      </div>
    </aside>

    <!-- the DRAGGABLE SPLIT (item 1, unified): the SHARED TorSplitDivider
         — compare's obvious hover treatment, thinner line, centered
         grip handle on hover; ←/→ ±32px, Home/End the bounds, drag via
         pointer capture, double-click/Enter reset. The width model
         (pane px + persistence) stays local. -->
    <TorSplitDivider
      v-show="!treeCollapsed"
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
      ref="paneEl"
      class="rp-right"
      aria-label="Test details"
      @keydown="onPanelKeydown"
    >
      <!-- the plane's own bar HIDES while the defect detail owns the
           plane: DefectView carries its own (the pager · Full size ·
           standalone · Close family, the screenshot's reference) at the
           same geometry — never two stacked bars -->
      <div
        v-if="!defectDetailOwnsPlane"
        class="rp-rightbar"
      >
        <span class="rp-right-spacer" />
        <!-- prev/next + position sit TOP-RIGHT (the proposal's exact
             wording); full-size/external follow after a soft separator.
             PAGER CONTEXT HIDES UNTIL A TEST IS SELECTED (ux-overhaul
             P3): with nothing picked, "N tests" beside dead arrows was
             noise — the empty state below already says it. -->
        <template v-if="selected">
          <span
            class="rp-pager-pos tor-nums"
            :style="{ minWidth: `${pagerContext.totalText.length * 2 + 3}ch` }"
            data-testid="report-pager-pos"
          >{{ pagerContext.index >= 0 ? `${(pagerContext.index + 1).toLocaleString()} / ${pagerContext.totalText}` : `${pagerContext.totalText} tests` }}</span>
          <button
            type="button"
            class="rp-iconbtn tor-hit"
            :disabled="!pagerContext.prev"
            title="Previous test (←)"
            aria-label="Previous test"
            data-testid="report-prev"
            @click="goNeighbor(-1)"
          >
            <TorIcon
              name="chevron-up"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn tor-hit"
            :disabled="!pagerContext.next"
            title="Next test (→)"
            aria-label="Next test"
            data-testid="report-next"
            @click="goNeighbor(1)"
          >
            <TorIcon
              name="chevron-down"
              :size="16"
            />
          </button>
        </template>
        <span
          v-if="selected"
          class="rp-right-sep"
        />
        <button
          type="button"
          class="rp-iconbtn tor-hit"
          :disabled="!selected"
          title="Full size: the details alone in a centered dialog"
          aria-label="Full size details"
          data-testid="report-fullsize"
          @click="openFullSize($event.currentTarget as Element)"
        >
          <TorIcon
            name="fullscreen"
            :size="14"
          />
        </button>
        <button
          type="button"
          class="rp-iconbtn tor-hit"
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
          class="rp-iconbtn tor-hit"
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

      <!-- ══ THE RIGHT PLANE: the report's ONE detail location. An
           open TEST always owns it (the #rid law); the Attachments
           tab's preview and the run's Defects tab's DETAIL (the
           owner's refinement 2026-11-19: "Defect details needs to be
           at the same location the test details are") take the same
           plane while their tab is active and no test is open — the
           reader stays in the familiar geometry, the buttons and
           tabs are the defect view's OWN components (the screenshot
           reference), never a local re-style -->

      <!-- ══ THE ATTACHMENT PREVIEW STATE (the Attachments tab's
           master-detail right plane): the shared AttachmentChip in its
           expanded posture — the SAME preview implementation the
           detail's chips use, the pane just gives it room (no inline
           max-height cap, fullscreen still one click away). -->
      <div
        v-if="!selected && !selectLoading && !selectMissing && selectedAttachment && paneTab === 'attachments'"
        class="rp-detail rp-att-pane"
        data-testid="run-attachment-preview"
      >
        <AttachmentChip
          :key="selectedAttachment.id"
          class="rp-att-chip"
          :testrun-id="testrunId"
          :link="globalChipLink(selectedAttachment)"
          :href-override="globalBodyUrl(selectedAttachment.id)"
          expanded
        />
      </div>

      <!-- ══ THE DEFECT DETAIL STATE (fix-defect-surfaces-2 C, the
           owner's refinement: "Use same style for the buttons as in
           the defect view. You probably can use the same
           component(s)"): a selected row in the run's Defects tab
           takes the report's detail plane — the run-scoped tests list
           above the FULL DefectView (its own buttons, strips, tabs,
           lifecycle). An open TEST still wins the plane; Back/Close
           returns here; leaving the tab keeps the pick but returns
           the plane to the test/overview payload -->
      <div
        v-else-if="defectDetailOwnsPlane"
        class="rp-detail rp-defdetail"
        data-testid="run-defect-detail"
      >
        <!-- THE RUN-SCOPED TESTS LIST (the owner: "including a list
             with all tests in this test run"): the selected defect's
             occurrences in THIS run, one row per result; a click opens
             the test detail (the #rid push law — the test then owns
             this plane) -->
        <section
          v-if="selectedDefect"
          class="rp-rtests"
          aria-label="Tests with this defect in this test run"
        >
          <p class="rp-rtests-h">
            Tests in this test run
            <span class="rp-dim tor-nums">{{ defectTests.length }} test{{ defectTests.length === 1 ? '' : 's' }}</span>
          </p>
          <ul
            v-if="defectTestsLoading && !defectTests.length"
            class="rp-skelrows rp-rtests-list"
            data-testid="run-defect-tests-loading"
            aria-busy="true"
          >
            <li
              v-for="i in 3"
              :key="i"
              class="rp-skelrow"
            >
              <span class="rp-skblock sq tor-shimmer" />
              <span class="rp-skblock w60 tor-shimmer" />
              <span class="rp-skblock w15 tor-shimmer" />
            </li>
          </ul>
          <ul
            v-else-if="defectTests.length"
            class="rp-rtests-list"
            data-testid="run-defect-tests"
          >
            <li
              v-for="t in defectTests"
              :key="t.resultId"
            >
              <button
                type="button"
                class="rp-dt-row tor-ring-inset"
                :class="{ sel: selected?.id === t.resultId }"
                :aria-current="selected?.id === t.resultId ? 'true' : undefined"
                :data-testid="`run-defect-test-${t.resultId}`"
                :title="`${t.name} · ${t.status}; click to open the test detail`"
                @click="openDefectTest(t.resultId)"
              >
                <TorStatusLabel :status="t.status" />
                <span class="rp-dt-name">{{ t.name }}</span>
                <span class="rp-dim tor-nums">{{ relTime(t.createdAt) }}</span>
              </button>
            </li>
          </ul>
          <p
            v-else
            class="rp-none"
          >
            No tests with this defect in this run (its occurrences here were pruned or hidden).
          </p>
          <p
            v-if="defectTestsCapped"
            class="rp-none"
          >
            occurrence walk capped: open the defect in Defects for the full history.
          </p>
        </section>

        <LateDefectView
          :project="project"
          :run-id="testrunId"
          :defect-id="selectedDefectId"
          :suggestion="selectedSuggestion"
          :rows="defectsRows"
          :open-suggestions="runSuggestions"
          :arm="defectArmStrip"
          :acting="defectActing"
          :full="defectDetailFull"
          :pager-text="defectPagerText"
          :pager-held="defectsUnread"
          :pager-index="defectPagerIndex"
          :row-count="defectListRows.length"
          @changed="() => void onTestDefectsChanged()"
          @review-queue="defectChips = new Set(['queue'])"
          @confirm="(s: SignatureSuggestion) => void confirmRunSuggestion(s)"
          @dismissed="onSuggestionDismissed"
          @demute="() => void onTestDefectsChanged()"
          @open-defect="onDefectOpenDefect"
          @prev="goDefectNeighbor(-1)"
          @next="goDefectNeighbor(1)"
          @close="onDefectDetailClose()"
          @toggle-full="defectDetailFull = !defectDetailFull"
        />
      </div>

      <ReportDetailBody
        v-else
        :project="project"
        :testrun-id="testrunId"
        :testrun="currentRun"
        :selected="selected"
        :select-loading="selectLoading"
        :select-missing="selectMissing"
        :beneath="fullSize"
        @filter-tag="addTagChip"
        @defects-changed="onTestDefectsChanged"
      />
    </section>

    <!-- the compact/narrow detail SHEET: open = the URL's selection
         (hardware Back closes it) or the Overview button's view-state
         flag. The header is the rightbar's law: Back · title · the
         pager/prev/next/external cluster. -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: route-bound rides the tag line (the sheet's open state rides the URL/navigation, never a URL key of its own) -->
    <TorSheet v-else route-bound :open="sheetOpen" :title="sheetTitle" :back-name="sheetBackName" :label="sheetLabel" @close="onSheetClose" @pane-keydown="onSheetKeydown">
      <template #actions>
        <!-- THE PICK'S PAGER CLUSTER (fix-defects-tab-390-no-detail, design
             2): the registry's own sheet actions with its testids — the
             position, previous, next (← →), the open-standalone verb; each
             a 44px square on a coarse pointer (the registry's .sheet-verb
             law, mirrored below) -->
        <template v-if="pickSheetOpen">
          <span
            class="rp-pager-pos tor-nums"
            :class="{ 'is-held': !defectPagerText }"
            data-testid="defect-pager-pos"
          >{{ defectPagerText }}</span>
          <button
            type="button"
            class="rp-iconbtn sheet-verb tor-hit"
            :disabled="defectPagerIndex <= 0"
            title="Previous row (←)"
            aria-label="Previous row"
            data-testid="defect-prev"
            @click="goDefectNeighbor(-1)"
          >
            <TorIcon
              name="chevron-up"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn sheet-verb tor-hit"
            :disabled="defectPagerIndex < 0 || defectPagerIndex >= defectListRows.length - 1"
            title="Next row (→)"
            aria-label="Next row"
            data-testid="defect-next"
            @click="goDefectNeighbor(1)"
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
            :disabled="!selectedDefect"
            title="Open standalone (chrome-free, shareable)"
            aria-label="Open standalone"
            data-testid="defect-standalone"
            @click="openDefectStandalone"
          >
            <TorIcon
              name="external"
              :size="14"
            />
          </button>
        </template>
        <template v-else-if="selected">
          <span
            class="rp-pager-pos tor-nums"
            :style="{ minWidth: `${pagerContext.totalText.length * 2 + 3}ch` }"
            data-testid="report-pager-pos"
          >{{ pagerContext.index >= 0 ? `${(pagerContext.index + 1).toLocaleString()} / ${pagerContext.totalText}` : `${pagerContext.totalText} tests` }}</span>
          <button
            type="button"
            class="rp-iconbtn tor-hit"
            :disabled="!pagerContext.prev"
            title="Previous test (←)"
            aria-label="Previous test"
            data-testid="report-prev"
            @click="goNeighbor(-1)"
          >
            <TorIcon
              name="chevron-up"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn tor-hit"
            :disabled="!pagerContext.next"
            title="Next test (→)"
            aria-label="Next test"
            data-testid="report-next"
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
            class="rp-iconbtn tor-hit"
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
      <!-- THE PICK's PAYLOAD below wide (design 2): the wide plane's own
           block — this run's tests above the row's DefectView — in its
           sheet posture (`sheet` set: its bar drops, full size reduces
           away; the sheet's header carries the cluster). The same testids
           as the pane's: one detail location, two hosts. The list stays
           mounted under the overlay. -->
      <!-- THE ATTACHMENTS PICK's PAYLOAD below wide (fix-phone-tier-report-
           and-picker-defects, design 1): the wide plane's own block — the
           shared AttachmentChip expanded — in its sheet posture, with no
           pager cluster (the tab has no step). The same testid as the
           plane's: one detail location, two hosts -->
      <div
        v-if="attachmentSheetOpen && selectedAttachment"
        class="rp-detail rp-att-pane"
        data-testid="run-attachment-preview"
      >
        <AttachmentChip
          :key="selectedAttachment.id"
          class="rp-att-chip"
          :testrun-id="testrunId"
          :link="globalChipLink(selectedAttachment)"
          :href-override="globalBodyUrl(selectedAttachment.id)"
          expanded
        />
      </div>
      <div
        v-else-if="pickSheetOpen"
        class="rp-defdetail"
        data-testid="run-defect-detail"
      >
        <section
          v-if="selectedDefect"
          class="rp-rtests"
          aria-label="Tests with this defect in this test run"
        >
          <p class="rp-rtests-h">
            Tests in this test run
            <span class="rp-dim tor-nums">{{ defectTests.length }} test{{ defectTests.length === 1 ? '' : 's' }}</span>
          </p>
          <ul
            v-if="defectTestsLoading && !defectTests.length"
            class="rp-skelrows rp-rtests-list"
            data-testid="run-defect-tests-loading"
            aria-busy="true"
          >
            <li
              v-for="i in 3"
              :key="i"
              class="rp-skelrow"
            >
              <span class="rp-skblock sq tor-shimmer" />
              <span class="rp-skblock w60 tor-shimmer" />
              <span class="rp-skblock w15 tor-shimmer" />
            </li>
          </ul>
          <ul
            v-else-if="defectTests.length"
            class="rp-rtests-list"
            data-testid="run-defect-tests"
          >
            <li
              v-for="t in defectTests"
              :key="t.resultId"
            >
              <button
                type="button"
                class="rp-dt-row tor-ring-inset"
                :class="{ sel: selected?.id === t.resultId }"
                :aria-current="selected?.id === t.resultId ? 'true' : undefined"
                :data-testid="`run-defect-test-${t.resultId}`"
                :title="`${t.name} · ${t.status}; click to open the test detail`"
                @click="openDefectTest(t.resultId)"
              >
                <TorStatusLabel :status="t.status" />
                <span class="rp-dt-name">{{ t.name }}</span>
                <span class="rp-dim tor-nums">{{ relTime(t.createdAt) }}</span>
              </button>
            </li>
          </ul>
          <p
            v-else
            class="rp-none"
          >
            No tests with this defect in this run (its occurrences here were pruned or hidden).
          </p>
          <p
            v-if="defectTestsCapped"
            class="rp-none"
          >
            occurrence walk capped: open the defect in Defects for the full history.
          </p>
        </section>

        <LateDefectView
          :project="project"
          :run-id="testrunId"
          :defect-id="selectedDefectId"
          :suggestion="selectedSuggestion"
          :rows="defectsRows"
          :open-suggestions="runSuggestions"
          :arm="defectArmStrip"
          :acting="defectActing"
          :full="defectDetailFull"
          sheet
          :pager-text="defectPagerText"
          :pager-held="defectsUnread"
          :pager-index="defectPagerIndex"
          :row-count="defectListRows.length"
          @changed="() => void onTestDefectsChanged()"
          @review-queue="defectChips = new Set(['queue'])"
          @confirm="(s: SignatureSuggestion) => void confirmRunSuggestion(s)"
          @dismissed="onSuggestionDismissed"
          @demute="() => void onTestDefectsChanged()"
          @open-defect="onDefectOpenDefect"
          @prev="goDefectNeighbor(-1)"
          @next="goDefectNeighbor(1)"
          @close="onDefectDetailClose()"
          @toggle-full="defectDetailFull = !defectDetailFull"
        />
      </div>
      <ReportDetailBody
        v-else
        :project="project"
        :testrun-id="testrunId"
        :testrun="currentRun"
        :selected="selected"
        :select-loading="selectLoading"
        :select-missing="selectMissing"
        :beneath="fullSize"
        @filter-tag="addTagChip"
        @defects-changed="onTestDefectsChanged"
      />
    </TorSheet>

    <!-- hide confirmation (ALWAYS before hiding; no delete lives here)
         — TorDialog (S6 §7.8: the consequence is global, the dialog
         rung is right; the engine is the primitive's) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
    <TorDialog v-model:open="hideConfirm" transient :title="currentRun?.hidden ? 'Unhide this test run?' : 'Hide this test run?'"
               data-testid="hide-confirm-dialog"
    >
      <p class="rp-confirm-copy">
        {{
          currentRun?.hidden
            ? 'The run returns to every list, statistic, dashboard and report.'
            : 'Hiding exits the run from every list, statistic, dashboard and report; maintainers can unhide it under ?show=hidden. This never deletes data.'
        }}
      </p>
      <template #footer>
        <button
          type="button"
          class="rp-btn tor-hit"
          data-testid="hide-cancel"
          @click="hideConfirm = false"
        >
          Cancel
        </button>
        <button
          type="button"
          class="rp-btn danger tor-hit"
          :disabled="hideBusy"
          data-testid="hide-confirm"
          @click="confirmHide"
        >
          {{ hideBusy ? 'Working…' : currentRun?.hidden ? 'Unhide' : 'Hide run' }}
        </button>
      </template>
    </TorDialog>

    <!-- the unpin confirmation (add-pin-to-cli-and-ui, ruling 3.3): the
         cleanup's deletion is an off-screen consequence (a
         server-side job) and terminal once run — the hide family's
         always-confirm grammar; the pin direction opens NO dialog -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
    <TorDialog v-model:open="pinConfirm" transient title="Stop keeping this test run?"
               data-testid="pin-confirm-dialog"
    >
      <p class="rp-confirm-copy">
        Cleanup can delete this run's data once it is past its keep time, or sooner
        if storage is over quota. Choose Keep forever again to protect it.
      </p>
      <template #footer>
        <button
          type="button"
          class="rp-btn tor-hit"
          data-testid="pin-cancel"
          @click="pinConfirm = false"
        >
          Cancel
        </button>
        <button
          type="button"
          class="rp-btn danger tor-hit"
          :disabled="pinBusy"
          data-testid="pin-confirm"
          @click="confirmUnpin"
        >
          {{ pinBusy ? 'Working…' : 'Stop keeping' }}
        </button>
      </template>
    </TorDialog>

    <!-- full size (S6, §7.8 rung 5): a TorFullscreen ARTIFACT —
         `?fs=result:<rid>` (useOverlayRoute): Back closes it staying
         on the report, X/Esc drop the flag, the shared URL reopens it,
         and the panel grows from the opener's rect -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
    <TorFullscreen url-key="fs" :open="fullSize"
                   :title="selected?.name || selected?.stableKey || 'Test details'"
                   subtitle="Full-size test details"
                   @close="overlay.closeOverlay()"
    >
      <div class="rp-fullsize-body">
        <ComposedResultDetail
          v-if="selected"
          :key="selected.id"
          :project="project"
          :testrun-id="testrunId"
          :result="selected"
          offer-filter-tags
          @filter-tag="addTagChip"
          @defects-changed="onTestDefectsChanged"
        />
      </div>
    </TorFullscreen>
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
  /* the tree's indent ladder (fix-mobile-report ask 8) lives in the
   * TOKEN REGISTRY now (tokens.css's --tor-tree-indent ladder,
   * hoisted by fix-case-view-parity per the lint law: only
   * tokens/brand define --tor-*); every TreeNodeRow (inline calc)
   * and the load-more row read the registry's var */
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

/* the SEPARATOR itself is the shared TorSplitDivider (item 1): all its
 * visuals live in --tor-split-* tokens + the component — nothing
 * hand-rolled here anymore */

/* [R3] the .rp-overview / .rp-detail / .rp-detail-body /
 * .rp-detail-state / .rp-detail-card / .rp-card-title rules moved
 * VERBATIM into components/report/ReportDetailBody.vue — the payload
 * owns its states' styles now (the pane and the sheet render the same
 * body); the wide pane's pixels are unchanged */

/* boot error + link card */
/* C2 (fix-one-shell): the boot error is the shared TorResourceState —
 * it carries its own grammar (centered watermark state with the h1,
 * the back link, Retry only when retryable); this only places it in
 * the report's uncapped, unpadded frame so it centers in the pane's
 * full height and scrolls on very short viewports */
.rp-boot-error {
  height: 100%;
  overflow-y: auto;
}
/* THE REFUSED-SESSION STATE (fix-report-viewer-session-cookie design
 * §4): the same placement as the boot error (centered in the pane's
 * full height, scrollable on short viewports); the column mirrors
 * TorErrorState's own gap so the Sign out action sits in the state's
 * rhythm. The sign-out button reuses the primitive's own control
 * grammar (the control radius, the default border, the control
 * background and its hover) — the quiet secondary beside the Retry,
 * sentence case; the focus ring rides the global :focus-visible law,
 * never a per-component ring. */
.rp-refused {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
  height: 100%;
  overflow-y: auto;
}
.rp-refused-signout {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  cursor: pointer;
}
.rp-refused-signout:hover {
  background: var(--color-control-bg-hover);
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
/* THE TWO SLOT WRAPPERS: the master's headrow gap (8px) between the
   verbs, and between the controls — the primitive's own nav/actions
   clusters gap at 4px, so each slot carries ONE wrapper laid out at the
   master's pitch. THE GHOST LANGUAGE (fix-mobile-report-regressions tasks
   5 + 6, the owner: "Why do many buttons have a bg" / "back and overview
   should be redesigned, smaller"): the head's chrome buttons paint NOTHING
   at rest and speak only in their states; the verbs wear the primitive's
   rule (.tor-pane-header-verb: the report's .rp-back, verbatim), the
   transparent 1px border keeping the box identical when a state paints. */
.rp-head-nav,
.rp-head-actions {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
@media (max-width: 640px) {
  .rp-head-nav,
  .rp-head-actions {
    gap: var(--tor-space-1);
  }
}
/** THE COARSE FLOOR (fix-a11y-floors-and-popovers, design 5): the
 *  shared `.tor-hit` inset (base.css) gives a compact control a 44px
 *  tall hit area on a coarse pointer without a pixel of visual height.
 *  The view's icon-only verbs (the head's, the pane's pager, full size,
 *  external and close) stand 44 WIDE as well (R8: the hit pseudo is as
 *  wide as the control, and a 30px icon button is 30 wide on a phone,
 *  TorToolbarMore's rule; fix-touch-floors R5: another control stands
 *  beside each); their visual box keeps its height. */
@media (pointer: coarse) {
  .rp-iconbtn {
    min-width: 44px;
  }
}
/* the zen toggle's on state (the compact-bar toggle family) */
.rp-iconbtn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* the new-items pill's seat in the sticky cluster: centered, one row */
.rp-live-pill {
  align-self: center;
  margin-bottom: var(--tor-space-2);
}/* [V3-0 follow-up] the .rp-iconbtn family (base + hover + disabled +
 * focus-visible, the latter split out of the combined rule above)
 * moved VERBATIM into ../styles/detail-chrome.css — the shared
 * list-pane chrome (same scoped-src pattern as the detail tabs). */

.rp-titleblock {
  /* the tail of the primitive's title row: no top padding of its own */
  padding: 0 var(--tor-space-3) var(--tor-space-2);
  /* fix-mobile-report ask 1 (the scrolled fold): the block folds to
   * zero when the reader scrolls the tests list (tests win the
   * viewport); the transition rides max-height + opacity — never
   * display — so the sticky cluster's geometry never jumps and the
   * reveal is instant under reduced motion (below) */
  max-height: 120px;
  overflow: hidden;
  /* S6 (§6.2): the fold's height SNAPS — layout never animates (L11);
   * only the content fades (the reveal's rise rides the shared
   * tor-rise preset on the block's children, tokens re-step it) */
  transition: opacity var(--tor-motion-base) var(--tor-ease-out);
}
/* THE HEAD'S ROOM, 2 of 2 (fix-a11y-leftovers D-R): the milestone control
 * (the 28px control in the title row) lives under the title block's
 * clip, which cut its upper tap band (the sweep read 34 tall): on a coarse
 * pointer the block's top padding hosts the band (12px) and its max-height
 * grows by the same 12 (border-box: the content keeps its room). The
 * single class's weight, so `.rp-scrolled .rp-titleblock`'s padding-top
 * and max-height 0 still fold it to nothing */
@media (pointer: coarse) {
  .rp-titleblock {
    padding-top: 12px;
    max-height: 132px;
  }
}
/* THE PRIMITIVE'S GAPS, INTERIM for zone P (ui/TorPaneHeader): the
   primitive was cut from this head, and four of the report's hand rules
   did not make the cut. Until the primitive carries them, the host
   reaches into its rows through :deep — each rule below is the report's
   own hand rule, verbatim, named for the primitive's owner (the same
   interim the other Workspace members carry; a removal owner is on the
   closeout list). (a) the h1's 4px under it: the report's .rp-title had
   `margin: 0 0 4px` unconditionally (the sub row follows at once); the
   primitive gives the 4px only with a count line, and none here. (b) the
   title block is ONE fold unit — the h1, the sub row and the fact line
   return to the pane together (fix-mobile-report ask 1); the primitive's
   title row is the h1's box alone and has no slot for the rest and no
   folded state, so the fold's three rules (base, folded, paintable while
   the slide runs) are written on it too, beside this block's own. */
.rp-panehead :deep(.tor-pane-header-titlerow) {
  padding-bottom: 0;
  max-height: 120px;
  overflow: hidden;
  transition: opacity var(--tor-motion-base) var(--tor-ease-out);
}
.rp-panehead :deep(.tor-pane-header-title) {
  margin-bottom: 4px;
}
/* THE ANIMATED FOLD (fix-mobile-report-regressions tasks 6 + 8, the
 * owner: "Animate the header 'collapse/hide' on scroll"). The height
 * still snaps (L11) — what the reader SEES moves: the content below
 * the head slides up over the freed room through a transform (the FLIP
 * law: measure before, snap, start from the old position, transform to
 * zero — the motion system's spatial-continuity row, transform only).
 * The script (foldSlide) sets --rp-fold-dy on .rp and toggles the two
 * classes for the fast tier's duration; reduced motion skips the slide
 * (the tokens already collapse the fade). While the slide runs the
 * title block stays PAINTABLE (overflow visible, fading out under the
 * rising sheet) instead of vanishing in one frame — the sheet is a
 * stacking context under its transform, so it covers the title text as
 * it rises; it carries the pane surface so nothing shows through. */
.rp-fold-from .rp-pane-head,
.rp-fold-from .rp-tabpanes {
  transition: none;
  transform: translateY(var(--rp-fold-dy, 0px));
}
.rp-fold-to .rp-pane-head,
.rp-fold-to .rp-tabpanes {
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.rp-fold-from .rp-pane-head,
.rp-fold-from .rp-tabpanes,
.rp-fold-to .rp-pane-head,
.rp-fold-to .rp-tabpanes {
  background: var(--color-bg-raised);
}
.rp-fold-from .rp-titleblock,
.rp-fold-to .rp-titleblock,
.rp-fold-from .rp-panehead :deep(.tor-pane-header-titlerow),
.rp-fold-to .rp-panehead :deep(.tor-pane-header-titlerow) {
  overflow: visible;
}
@media (prefers-reduced-motion: reduce) {
  .rp-fold-from .rp-pane-head,
  .rp-fold-from .rp-tabpanes,
  .rp-fold-to .rp-pane-head,
  .rp-fold-to .rp-tabpanes {
    transition: none;
    transform: none;
  }
}
.rp-scrolled .rp-titleblock {
  max-height: 0;
  padding-top: 0;
  padding-bottom: 0;
  opacity: 0;
  /* the exit: the next-faster tier, ease-in (§6.2); visibility flips
   * at the END of the fade (step-end) so the block leaves the tab order
   * and the hit test only once it is gone — and returns AT ONCE on the
   * unfold (the base rule above carries no visibility transition) */
  transition: opacity var(--tor-motion-fast) var(--tor-ease-in),
    visibility var(--tor-motion-fast) step-end;
  visibility: hidden;
}
.rp-scrolled .rp-panehead :deep(.tor-pane-header-titlerow) {
  max-height: 0;
  padding-top: 0;
  padding-bottom: 0;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-in),
    visibility var(--tor-motion-fast) step-end;
  visibility: hidden;
}
/* .rp-title is RETIRED (add-ui-page-anatomy task 4.E, L27): the h1 is the
   primitive's (.tor-pane-header-title: the report's md/600/1.3 with the
   two-line clamp; its 4px under and its compact diet are the two
   INTERIM rules above and below, the gaps the primitive did not carry) */
.rp-sub {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
  margin-bottom: 3px;
}
/* fix-live-label-contrast (the master's ruling of 2026-12-08): the live
 * WORD reads the accent text pair (--color-intent-primary-text), the
 * runs table's .lifecycle.live precedent; the pulse colour
 * (--tor-live-pulse) never paints the word. Measured on the head's
 * raised surface: 8.28:1 light, 7.45:1 dark (the contrast gate's math,
 * statusContrast.spec.ts); the dot beside the word keeps the pulse */
.rp-live {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-intent-primary-text);
  font-weight: 500;
  font-size: var(--tor-text-xs);
}
.rp-dim {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* fix-l21-muted-words-on-class-fills: the report's quiet .rp-dim words read
 * the SECONDARY text tier on their filled rows, at rest and on hover: the
 * muted-on-fill law (L21) applied at sites its landed scanner cannot see (the
 * fills arrive through :class bindings). FIVE placements under THREE fills,
 * one rule: a tag's or a failure message's count on the active item of the
 * Tags and messages menus (the item paints the accent text; the count
 * steps), a global attachment's or capture's size on the Attachments tab's
 * selected row, and a test's time in the Defects tab's tests list on the open
 * test's row. On the accent fill the muted tier reads 5.07:1 dark and 5.22:1
 * light over the menus' overlay, 5.60:1 dark and 5.20:1 light over the
 * attachments pane's raised surface, 6.24:1 dark and 4.98:1 light over the
 * detail pane's primary surface; the secondary tier reads 6.29:1 / 7.02:1,
 * 6.96:1 / 6.98:1 and 7.75:1 / 6.69:1. On the hovered rows (the control
 * family) the muted tier reads 3.67:1 dark over the overlay, 4.05:1 dark over
 * the raised surface and 4.52:1 dark over the primary one (4.74:1, 4.72:1
 * and 4.52:1 light), the secondary 4.56:1, 5.03:1 and 5.62:1 dark (6.37:1,
 * 6.34:1 and 6.07:1 light) (the contrast gate's measures). The attachment
 * rows and the tests-list rows paint the same hover fill on keyboard focus
 * (their :focus-visible twins). The higher specificity wins whatever the
 * order */
.rp-pop-item:hover .rp-dim,
.rp-global-row:hover .rp-dim,
.rp-dt-row:hover .rp-dim,
.rp-global-row:focus-visible .rp-dim,
.rp-dt-row:focus-visible .rp-dim,
.rp-pop-item.active .rp-dim,
.rp-global-row.sel .rp-dim,
.rp-dt-row.sel .rp-dim {
  color: var(--color-text-secondary);
}
.rp-pop-item.rp-pop-wait,
.rp-pop-item.rp-pop-wait:hover {
  background: none;
  color: var(--color-text-muted);
  cursor: default;
}
.rp-hidden-tag {
  color: var(--color-status-broken-text);
  font-size: var(--tor-text-xs);
  font-weight: 500;
}
/* the pinned tag (add-pin-to-cli-and-ui, ruling 3.4): the hidden tag's
 * own form — a state word on the sub row at weight 500; the pin glyph
 * rides beside the word at the xs rung. The hue is the secondary text
 * tier (a deliberate keeper state, never the broken family the hidden
 * tag reads); the whole sentence rides the title attribute */
.rp-pinned-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  font-weight: 500;
}
.rp-pinned-tag :deep(svg) {
  display: inline-flex;
  flex: none;
}
.rp-meta {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* THE HEAD'S HEIGHT BEFORE THE FACTS (improve-web-performance, R10), below
 * the wide tier: the status row keeps the room of its chip and milestone
 * control, and the empty fact line stands at the text's own line height */
.rp-meta-held span {
  font-size: var(--tor-text-sm);
}
@media (min-width: 1024px) {
  .rp-meta-held {
    display: none;
  }
}
@media (max-width: 1023px) {
  /* THE TITLE TAKES ITS OWN LINE, AND ONE LINE, below the wide tier
   * (improve-web-performance, R10): beside the verbs it wrapped them, and
   * on two lines it grew the head, only once a long title had arrived, and
   * the tabs jumped. The h1's own `title` keeps the whole name. One class
   * heavier than the primitive's wrapping-row and two-line rules */
  .rp-panehead.tor-pane-header:not(.tor-pane-header-l2) :deep(.tor-pane-header-title) {
    flex-basis: 100%;
    -webkit-line-clamp: 1;
  }
  /* and both rows under it are one line: a second one grew the head only
   * once the facts had arrived. Every item of the status row asks for its
   * least width, so the row wraps only when the least widths do not fit (a
   * pinned or hidden run on a phone): nothing is ever pushed off it. The
   * milestone's name yields first, down to 3ch; "finished by" only after it */
  .rp-sub {
    min-height: 22px;
  }
  .rp-sub > * {
    flex: none;
  }
  .rp-sub :deep(.mst-combo.compact) {
    flex: 1 1 calc(var(--tor-milestone-compact-frame) + 3ch);
  }
  .rp-sub > .rp-finished {
    flex: 1000 1 0;
    min-width: 6ch;
    max-width: max-content;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  /* in the fact line the time and the duration never shrink: the external
   * ref yields first, the build's number only after it (`p`: the Meta tab's
   * sections wear the class too) */
  p.rp-meta {
    white-space: nowrap;
  }
  /* the line's own break points break a `nowrap` line too */
  p.rp-meta :deep(wbr) {
    display: none;
  }
  p.rp-meta :deep(.tor-meta) {
    display: flex;
    align-items: baseline;
    min-width: 0;
  }
  p.rp-meta :deep(.tor-meta-fact) {
    flex: none;
  }
  p.rp-meta :deep(.tor-meta-fact:has(.rp-xref)),
  p.rp-meta :deep(.tor-meta-fact:has(.rp-build-fact)) {
    display: flex;
    align-items: baseline;
    flex: 0 1 auto;
    min-width: 0;
  }
  p.rp-meta :deep(.tor-meta-fact:has(.rp-xref)) {
    flex-shrink: 1000;
  }
  p.rp-meta :deep(.tor-meta-fact:has(.rp-xref) .tor-meta-item),
  p.rp-meta :deep(.tor-meta-fact:has(.rp-build-fact) .tor-meta-item) {
    display: flex;
    min-width: 3ch;
  }
  p.rp-meta :deep(.rp-xref),
  p.rp-meta :deep(.rp-build-fact) {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* and the pane under the tabs shows once the run is here: its attention
   * card (which only a failed run has) would else push the filter and the
   * tree down after they stood */
  .rp-tests-held > * {
    visibility: hidden;
  }
  /* nothing to scroll to in a pane that shows nothing: a scroll region no
   * key can reach fails the accessibility check (openspec
   * fix-loading-states, the evidence's axe) */
  .rp-tabpane.rp-tests-held {
    overflow: hidden;
  }
}
.rp-ref {
  color: var(--color-text-secondary);
}
.rp-build,
.rp-commit {
  color: var(--color-link-text);
  /* inline-block (audit S-C5, fix-audit-cluster-1): the floor sizes
   * block boxes — a bare inline link in the meta line stays 17px; the
   * nowrap mono chip makes the flow identical at fine pointers */
  display: inline-block;
}
.rp-build:hover,
.rp-build:focus-visible,
.rp-commit:hover,
.rp-commit:focus-visible {
  text-decoration: underline;
}

/* THE TAB PANE (the tab layout law): the active tab's body owns the
 * FULL HEIGHT below the strip, scrolling its own scroll — the tree +
 * the sticky filter cluster live here only under Tests; Meta/Defects/
 * Attachments render their own planes (the oracle's section anatomy) */
/* the tabpanes WRAPPER (task 2): a plain flex column — each PANE is
 * its own scroll container below, so every pane keeps its own scroll
 * across switches (one shared scroller would clamp a short pane's
 * scrollTop onto a tall pane's return) */
.rp-tabpanes {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
/* the body-testid wrapper (display: contents: an element for the
 * testid without touching the layout) */
.rp-tabbody-inner {
  display: contents;
}
.rp-tabpane {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  display: flex;
  flex-direction: column;
}
/* Tests: the browser grows to fill whatever height the sticky cluster
 * leaves — never a squeezed sliver beside a huge panel */
.rp-tests {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.rp-tests .rp-browser {
  flex: 1;
  min-height: 120px;
}
/* "Needs attention" above the filter cluster (below 1024): inside the
   tab's scroll, so it scrolls away and the cluster then sticks */
.rp-attention {
  flex: none;
  margin: var(--tor-space-2) var(--tor-space-2) 0;
}
/* the other tabs' bodies: padded sections, their own height rhythm */
.rp-tabbody {
  padding: var(--tor-space-3) var(--tor-space-3) var(--tor-space-5);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
/* blocker #2's stale strip: sits between the header and the scroll
 * pane, full-width of the left pane, quiet (the component carries the
 * warning intent + retry; this only places it) */
.rp-stale {
  flex: none;
  margin: var(--tor-space-2) var(--tor-space-3) 0;
}
/* ── ITEM 2 (report-v3): the run-summary TAB strip's CSS lives in the
 * ── SHARED PaneTabStrip component now (fix-case-view-parity P1-6);
 * ── the pane-head keeps only its own box */
/* the Meta tab's sections ride MetadataSection's own anatomy; the
 * one-column kv grid adaptation for the narrow pane mount stays */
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
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  background: var(--color-control-bg);
  /* audit cluster 2 (R0-a): the state chip paints the control fill —
   * secondary is the fill tier (L21) */
  color: var(--color-text-secondary);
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
/* the two-links footer (task 4, ask 5): pinned at the pane's bottom
 * (the pane is a flex column — margin-top auto rides it), one hairline
 * above the links, both links side by side */
.rp-defects-footer {
  margin-top: auto;
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-3);
  padding-top: var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
}
/* the Defects tab's master-detail rows: the row selects in-pane; the
 * ↗ beside it opens the defect's own page (the B1A-06 triager law) */
.rp-defects {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rp-defects li {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.rp-defect-row {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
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
.rp-defect-row:hover,
.rp-defect-row:focus-visible {
  background: var(--color-control-bg-hover);
}
.rp-defect-row.sel {
  background: var(--color-accent-bg-subtle);
  box-shadow: inset 3px 0 0 var(--color-intent-primary-bg);
}
.rp-defect-row.sel .rp-dim {
  color: var(--color-text-secondary);
}
.rp-defect-row .rp-defect-title {
  color: var(--color-text-primary);
}
.rp-defect-open {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
}
.rp-defect-open:hover,
.rp-defect-open:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-defect-state.sugg {
  background: var(--tor-chip-bg);
  color: var(--tor-status-unstable-text);
}
/* the T0 confirm verb on a pending-suggestion row (the registry's own
 * tier law: single occurrence, no merge candidate — fires in place) */
.rp-suggest-confirm {
  flex: none;
  height: 22px;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-control-bg-hover);
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  line-height: 1;
  cursor: pointer;
}
.rp-suggest-confirm:hover:not(:disabled),
.rp-suggest-confirm:focus-visible {
  border-color: var(--color-accent);
  color: var(--color-text-primary);
}
.rp-suggest-confirm:disabled {
  opacity: 0.6;
  cursor: default;
}
/* the one-line law under the pending-suggestions header (the
 * confirmed-vs-pending vocabulary, the owner's question answered) */
.rp-law {
  margin: 2px 0 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
/* the scope hints between the tab's groups */
.rp-scope-hint {
  margin: var(--tor-space-2) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.rp-defect-filter {
  margin: 0 calc(-1 * var(--tor-space-1)) 0;
}
/* the Attachments tab's global rows */
.rp-globals {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rp-globals li {
  min-width: 0;
}
.rp-global-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 5px 8px;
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
.rp-global-row:hover,
.rp-global-row:focus-visible {
  background: var(--color-control-bg-hover);
}
.rp-global-row.sel {
  background: var(--color-accent-bg-subtle);
}
/* the 18px icon slot: the class rides TorIcon's island (display:
 * contents — no box of its own), so the slot's geometry lives on the
 * glyph — 16px + 1px of air each side; the tone is inherited */
.rp-global-ico {
  color: var(--color-text-muted);
}
.rp-global-ico :deep(svg) {
  display: inline-flex;
  padding: 1px;
  box-sizing: content-box;
}
.rp-global-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* ── THE DEFECTS TAB AS THE MAIN VIEW (fix-defect-surfaces-2 C): a
 * flat unified list owning the tab body (chips + the structured
 * filter + rows, the pane's own scroll); the DETAIL rides the
 * report's right plane (the owner's refinement — the same location
 * the test details are) */
.rp-deflist {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
  min-height: 0;
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-3);
  overflow-y: auto;
  scrollbar-width: thin;
}
/* the chips: the main view's status grammar, single-select, whole-set
 * badges (filled count pills — the status capsule grammar) */
.rp-defchips {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.rp-dchip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 24px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.rp-dchip b {
  font-weight: 500;
  /* audit cluster 2 (R0-a): the count reads on the chip's control
   * fill — secondary is the fill tier (L21) */
  color: var(--color-text-secondary);
}
.rp-dchip:hover:not(:disabled),
.rp-dchip:focus-visible {
  border-color: var(--color-border-strong);
  background: var(--color-control-bg-hover);
}
.rp-dchip.active {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}
.rp-dchip.active b {
  color: var(--color-text-secondary);
}
.rp-dchip:disabled {
  opacity: 0.55;
  cursor: default;
}
.rp-defcount {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* the unified rows: glyph + title + counts (+ the queue row's one-click
 * Confirm); the selected row carries the family's selected family */
.rp-defrows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rp-defrows-loading {
  padding-top: var(--tor-space-1);
}
.rp-defrow {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  border-radius: var(--tor-radius-control);
}
.rp-defrow-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 8px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.rp-defrow-main:hover,
.rp-defrow-main:focus-visible {
  border-color: var(--color-border-subtle);
  background: var(--color-control-bg-hover);
}
.rp-defrow.sel .rp-defrow-main {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rp-defrow-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rp-defrow-confirm {
  flex: none;
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 0 9px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  /* the button law (B2-02): a primary fill pairs with its OWN on-bg ink */
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.rp-defrow-confirm:hover:not(:disabled),
.rp-defrow-confirm:focus-visible {
  filter: brightness(1.05);
}
.rp-defrow-confirm:disabled {
  opacity: 0.6;
  cursor: default;
}
/* the DETAIL PLANE BLOCK (the owner's refinement: the defect detail
 * rides the report's detail plane geometry): the run-scoped tests
 * list above the full DefectView, each scrolls itself */
.rp-defdetail {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  padding-top: var(--tor-space-2);
}
.rp-defdetail > [data-testid='defect-view'] {
  flex: 1;
  min-height: 0;
}
.rp-rtests {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  max-height: 34%;
  overflow-y: auto;
  scrollbar-width: thin;
  padding: var(--tor-space-2) var(--tor-space-3) 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.rp-rtests-h {
  margin: 0;
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-min);
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.rp-rtests-h .rp-dim {
  font-size: var(--tor-text-min);
  letter-spacing: 0;
  text-transform: none;
  font-weight: 400;
}
/* THE FLOOR (fix-defects-tab-390-no-detail, task 8.1; the registry's own
   law: the 44px touch floor holds for every control): the run-scoped
   tests list's rows are roomy standalone rows, so the box itself grows
   under the coarse rule (never a clipped inset: the list is a scroller);
   the sheet bar's pager verbs are 44 squares, their own box the target
   (DefectsView.vue's .sheet-verb, the oracle) */
@media (pointer: coarse) {
  .rp-dt-row {
    min-height: 44px;
  }
  .sheet-verb {
    width: 44px;
    height: 44px;
  }
}
.rp-rtests-list {
  list-style: none;
  margin: 0;
  padding: 0 0 var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
/* the quiet inline link-button (the empty state's Show all) */
.rp-linklike {
  border: 0;
  background: none;
  padding: 0;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.rp-linklike:hover,
.rp-linklike:focus-visible {
  text-decoration: underline;
}
.rp-dt-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 5px 8px;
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
.rp-dt-row:hover,
.rp-dt-row:focus-visible {
  background: var(--color-control-bg-hover);
}/* the OPEN test's row: the same selected family as the tree's rows */
.rp-dt-row.sel {
  background: var(--color-accent-bg-subtle);
  box-shadow: inset 3px 0 0 var(--color-intent-primary-bg);
}
.rp-dt-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* ── THE HONEST LOADING (the owner's report 2): shape-matched
 * skeletons — quiet rows on the pane surface, never a spinner-only
 * pause. Shared by every tab body's first load (defects, tests, meta,
 * attachments); the fill and the motion are base.css's `.tor-shimmer` */
.rp-tabbody-loading {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding-top: var(--tor-space-1);
}
.rp-skelrows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.rp-skelrow {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 28px;
  padding: 0 6px;
}
.rp-skblock {
  height: 10px;
  border-radius: var(--tor-radius-control);
}
.rp-skblock.sq {
  flex: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
}
.rp-skblock.w60 {
  width: 60%;
}
.rp-skblock.w15 {
  flex: none;
  width: 15%;
  margin-left: auto;
}
.rp-skblock.w25k {
  flex: none;
  width: 25%;
}
/* the attachment preview pane: the chip's preview grows (the inline
 * cap is a detail-column constraint, not a pane law) */
.rp-att-pane {
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-5);
}
.rp-att-pane .att-preview :deep(pre) {
  max-height: none;
}
.rp-att-pane .att-preview-html .att-html-frame {
  min-height: 60vh;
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

/* THE THREE SLOT ROWS fill their slot wrapper the way they filled the
   column as block children (TorFilterBar's rows are flex rows with one
   slotted child each) */
.rp-search,
.rp-quick,
.rp-statusrow {
  flex: 1 1 auto;
  min-width: 0;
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

/* the inline popover (tags menu, transition menu) */
/* the menu CONTENT (S6): TorPopover owns the panel surface, the
 * reveal motion, positioning and outside/Esc — this is the item list
 * inside it (the tags menu's wide lane + the scroll cap stay) */
.rp-pop-in {
  display: flex;
  flex-direction: column;
  gap: 1px;
  max-height: 46vh;
  overflow-y: auto;
  margin: calc(var(--tor-space-2) * -1); /* eat the panel's padding:
   * menu items bleed to the panel edge like the old 4px gutter */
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

/* quick filters (fix-report-overview, THE FADE LAW — the owner:
 * "Failures is cut of. Defects has a transistion to transparent.
 * Transisiton is only needed when I can scroll it (only on mobile or
 * with touch)"): on a FINE-POINTER desktop the chips row WRAPS —
 * every chip reachable, no hidden-scrollbar trap, no decorative
 * transparency; the touch-scroll strip + the edge fades exist only
 * under (pointer: coarse) or the ≤640 compact tier, where a finger
 * can actually swipe. The fades fade the edge that HOLDS MORE (the
 * edge law, RegistryLane's corrected pair): 'start' fades the RIGHT
 * edge — the old pair pointed the wrong way and dissolved the FIRST
 * chip ("Failures…" mid-word) at scroll-0.
 * The MENUS (Transition/Sort) stay outside the scroller as .rp-quick's
 * direct children either way: a position:absolute popover must never
 * live inside a scroll container. */
.rp-quick {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.rp-quick-scroll {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  /* the scroller eats the row's slack; the pinned dropdown controls
   * (Transition / Clear) keep their width at the right end and never
   * scroll away — their menus are the wrapper's children */
  flex: 1 1 auto;
  min-width: 0;
}
@media (pointer: coarse), (max-width: 640px) {
  .rp-quick-scroll {
    flex-wrap: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
    /* NO SNAP (fix-mobile-report-regressions task 1): a snap container
     * that flips from fitting to overflowing during load (the chip
     * icons mount ~300ms in and the strip starts to scroll) gets
     * Chromium's INITIAL snap — measured live, it lands on the END of
     * the strip: the first chip loaded cut off ("ailures"). With snap
     * off the strip rests at 0 and the edge fades below carry the
     * "more this way" cue; the scroll-padding stays for focus scrolls */
    -webkit-overflow-scrolling: touch;
    overscroll-behavior-x: contain;
    scroll-padding-left: 4px;
    scroll-padding-right: 24px;
  }
  .rp-quick-scroll::-webkit-scrollbar {
    display: none;
  }
  .rp-quick-scroll[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 24px);
  }
  .rp-quick-scroll[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 24px);
  }
  .rp-quick-scroll[data-scroll='middle'] {
    mask-image:
      linear-gradient(to right, transparent 0, #fff 24px),
      linear-gradient(to left, transparent 0, #fff 24px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
  }
}
/* THE QUICK CHIPS (Failures / Retry / Flaky / Defect / Transition) speak
 * the head's ghost language (fix-mobile-report-regressions task 5, the
 * owner: "Why do many buttons have a bg"): nothing painted at rest, the
 * control-hover tint on hover, and the SELECTED pair (accent tint +
 * accent border + the primary ink — the app's one "this filter is on"
 * grammar, .rp-iconbtn.on's) when the toggle is pressed. The 1px
 * transparent border keeps the box identical in every state, and
 * .tor-hit gives the finger the 44px coarse-pointer floor without a
 * pixel of visual height (base.css). */
.rp-qbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 26px;
  padding: 1px 10px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  white-space: nowrap;
  flex: none;
  cursor: pointer;
}
.rp-qbtn:hover:not(:disabled),
.rp-qbtn:active:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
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
  /* the registry's chevron-down at the 12 rung (not a typed glyph) */
  flex: none;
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
.rp-menu {
  min-width: 180px;
}
/* (E1's compact Group/Sort drill styles are retired with the drills —
 * fix-mobile-report-regressions task 3: the two controls ride the filter
 * cluster as .rp-arrange dropdowns at compact) */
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
 * thumb is gone (it cannot represent a set).
 * fix-mobile-report: at the COMPACT TIER ONLY (≤640 below) the row
 * touch-scrolls like the quick row (the owner's "same for other
 * views"; at 390 the wrapped "Skipped 8" orphan line died) and the
 * chips go letter-grade via detail-chrome.css's compact block.
 * FIX ROUND (the sonnet review): WRAP is restored at every width
 * above 640 — the nowrap-at-all-widths cut "Skipped" to "Skipp" on
 * ~440px narrow-desktop panes; desktop wraps, the phone scrolls */
.rp-statusrow {
  position: relative;
  display: flex;
  align-items: center;
  gap: 2px;
  /* the row IS the scroll-host group now: nowrap + the scroller come
   * from the component's own .tor-status-counts.ov-scroll rules (the
   * ladder maxes at the compact rung — scroll hosts never wrap); the
   * old wrap-above-640 law died with the group) */
}
/* THE STATUS ROW'S FADE LAW (fix-report-overview): the row is the
 * TorStatusCounts scroll host — the fades mark the edge with more
 * ONLY where a finger can actually swipe ((pointer: coarse) or the
 * ≤640 compact tier); a fine-pointer desktop gets no decorative
 * transparency (the owner's "Defects has a transistion to
 * transparent"). The pair fades the edge that HOLDS MORE: 'start'
 * fades the RIGHT edge — the old pair pointed the wrong way and
 * dissolved the row's first chip at scroll-0 (the "Failures is cut
 * of" report). */
@media (pointer: coarse), (max-width: 640px) {
  .rp-statusrow {
    /* no snap — the same initial-snap-at-the-end quirk as the quick
     * strip above would push the Σ chip off-screen the moment the row
     * overflows (a wider name rung, a longer count) */
    scroll-padding-right: 24px;
  }
  .rp-statusrow[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 20px);
  }
  .rp-statusrow[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 20px);
  }
  .rp-statusrow[data-scroll='middle'] {
    mask-image:
      linear-gradient(to right, transparent 0, #fff 20px),
      linear-gradient(to left, transparent 0, #fff 20px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
  }
}

/** THE COARSE FLOOR (fix-a11y-floors-and-popovers, design 5): the
 *  shared `.tor-hit` inset (base.css) gives a compact control a 44px
 *  tall hit area on a coarse pointer without a pixel of visual height.
 *  The
 *  status chips (.rp-sbtn, 26px) wear .tor-hit, but the row is a
 *  sideways SCROLLER (TorStatusCounts' overflow-x), and a scroller clips
 *  its children's inset at its padding box: the row owns the 9px reach
 *  as padding under the coarse rule, cancelled by a negative margin (the
 *  quick strip's own technique — no layout change; Cases' row carries
 *  the same rule). The scroller keeps its mask fades; the chips keep
 *  their box. */
@media (pointer: coarse) {
  .rp-statusrow {
    padding-block: 9px;
    margin-block: -9px;
  }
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
 * the squeezed container query below (N2) — EXCEPT the icon-only
 * variant (fix-report-overview item 4): the hierarchy-row trigger is
 * icon + caret at every width (the words ride title/aria-label) */
.rp-sortbtn .rp-sort-ico {
  display: none;
}
.rp-sortbtn-ico .rp-sort-ico {
  display: inline-flex;
}
/* the flat list's head: the order trigger's flat-mode home (the
 * sidebar hides while search/transition/defect filters own the pane) */
.rp-flat-head {
  display: flex;
  justify-content: flex-end;
  padding: 2px 6px;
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
  .rp-quick-scroll {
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
  /* THE LABELS STAY (fix-mobile-report-regressions task 1 — the owner's
   * "What are this button..."; it supersedes the 2026-11-20 licence to
   * "remove text when too small"): the icon-only collapse turned
   * Failures and Retry into two unlabeled squares. A squeezed row
   * SCROLLS (the compact strip, below) or WRAPS (fine pointers) — it
   * never trades a chip's name for room. A tooltip is no name on a
   * touch screen. */
}
@container (width < 340px) {
  .rp-quick {
    gap: 3px;
  }
  .rp-quick-scroll {
    gap: 3px;
  }
  .rp-qbtn {
    padding-inline: 6px;
  }
}
.rp-sortbtn:hover {
  text-decoration: underline;
}
.rp-sort-pop {
  min-width: 180px;
}

/* the browser (tree / flat list) */
.rp-browser {
  min-height: 120px;
}
.rp-flatwrap {
  display: flex;
  flex-direction: column;
}
/* the flat list's spacers stand for the rows its window leaves out; the
 * browser's scroll anchoring holds on to a row, never to one of them */
.rp-flat-pad {
  overflow-anchor: none;
}
.rp-flat {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1);
  /* the fast swap (ux-overhaul P2) rides the SHARED rise keyframe
   * (L12): tokens re-step it under reduced motion */
  animation: tor-rise-in var(--tor-motion-fast) var(--tor-ease-out);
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
  /* hover-law: the inline min-width reserves "NN / NN" for the total's
   * digit count (tabular nums), right-aligned against the arrows — a
   * selection click (12/16 → 2/16) never resizes the slot or slides it */
  text-align: right;
}
/* THE HELD PLACE (openspec fix-late-answers-and-order, item 4): the sheet's
 * defect pager sums two feeds; while one is still out it states no number
 * and keeps the room of the position it will show, by the position's own
 * glyphs ("0 / 0": a digit a side, tabular) hidden — DefectView.vue's own
 * rule for the bar's pager */
.rp-pager-pos.is-held::before {
  content: '0 / 0';
  visibility: hidden;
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

/* the hide-confirm's copy (the panel, the heading, the footer and
 * the Esc/backdrop behavior are TorDialog's) */
.rp-confirm-copy {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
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
.rp-btn.danger {
  background: var(--color-status-failed-bg);
  border-color: var(--color-status-failed-border);
  color: var(--color-status-failed-on-bg);
}
.rp-btn.danger:hover:not(:disabled) {
  background: var(--color-status-failed-bg-hover, var(--color-status-failed-bg));
}

/* the full-size fullscreen's content (the panel, header, × and Esc
 * are TorFullscreen's): the detail keeps its centered reading column */
.rp-fullsize-body {
  width: min(1100px, 100%);
  margin: 0 auto;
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

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal, ══
 * ══ lib/viewport's compact ceiling; the owner's mobile pass) ══
 * The space laws: the tree indents tighter (14px/level), the head's
 * rows diet, and the sticky filter cluster keeps its touch rows
 * (the quick/status strips above carry their own scroll + fades;
 * the status icon stays the glyph — the letter swap is retired;
 * TreeNodeRow owns the 30px rows and the end-truncated names). */
@media (max-width: 640px) {
  /* the compact indent comes from the registry ladder (tokens.css) */
  /* the status row IS the TorStatusCounts group now (its ov-scroll
   * owns the nowrap + scroller geometry at every width); the tier
   * adds only the swipe padding — the fades live in the coarse/640
   * block below (THE FADE LAW) */
  .rp-statusrow {
    scroll-padding-right: 24px;
  }
  /* THE PRIMITIVE'S COMPACT TIER, INTERIM for zone P (ui/TorPaneHeader
     and ui/TorFilterBar): the primitive took Cases' compact diet (a
     40px top row with a 2/4 padding, the verb at 28, the title at md on
     two lines; the filter bar's 8px row gap at every tier); the report's
     own 640 block read otherwise, and lane E's pixel gate (add-ui-page-
     anatomy task 4.E) holds the report to its own before. The four
     rules below are the report's hand rules, verbatim: (c) the top row
     stays 44px (the row IS the ghost buttons' hit room at the touch
     tier; the .tor-hit inset fills it, the buttons themselves stay 32px)
     with a 0/4 padding and a 4px gap; (d) the verbs diet to 32px with a
     2/8 padding; (e) the title reads sm on ONE line, 2px under it; (f)
     the filter cluster's compact gap is 4px */
  .rp-panehead :deep(.tor-pane-header-top) {
    min-height: 44px;
    padding: 0 var(--tor-space-1);
    gap: var(--tor-space-1);
  }
  .rp-panehead :deep(.tor-pane-header-verb) {
    min-height: 32px;
    padding: 2px 8px;
  }
  .rp-panehead :deep(.tor-pane-header-title) {
    font-size: var(--tor-text-sm);
    margin-bottom: 2px;
    -webkit-line-clamp: 1;
  }
  .rp-meta {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .rp-controls {
    padding: var(--tor-space-1) var(--tor-space-2);
    gap: var(--tor-space-1);
  }
  .rp-controls :deep(.tor-filter-bar) {
    gap: var(--tor-space-1);
  }
  .rp-qbtn,
  .rp-qclear {
    /* 32px visual at the touch tier (the .tor-hit inset reaches 44) */
    min-height: 32px;
  }
  .rp-search {
    min-height: 40px;
  }
  /* the pane tabs' compact padding lives in the shared PaneTabStrip's
   * own ≤640 block now (the strip is its component) */
  /* the flat list's wide-tier sort row folds at compact: the arrange
   * row's Sort dropdown (below) is the handle on this tier */
  .rp-flat-head {
    display: none;
  }
}

/* ── GROUP + SORT NEXT TO THE FILTER (fix-mobile-report-regressions task
 * 3, the owner: "The order and groupby menu should move down next to the
 * filter" — E1's ⋯ drills reverted): compact only (the row is v-if'd on
 * the tier). Two compact labeled dropdowns in the quick chips' ghost
 * language — the control's name, its CURRENT value in the primary ink,
 * the caret — over the sidebar's exposed seam. The value truncates
 * with an ellipsis on a 320px screen; the two buttons share the row's
 * slack equally (flex-shrink) so neither pushes the other out. */
.rp-arrange {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
/* THE HEAD'S ROOM, 1 of 2 (fix-a11y-leftovers D-R; the P16 cell's sweep,
 * the scratch probe: 6 of 34 controls short, all in this head). The status
 * chips' lower tap band is this cluster's (the later sibling eats it:
 * chips swept 33 and 42 tall): on a coarse pointer the cluster parts from
 * the status row by 11px more than today's 4px gap, so its buttons' band
 * starts at or below the chips' */
@media (pointer: coarse) {
  .rp-arrange {
    margin-top: 11px;
  }
}
.rp-arrange-btn {
  flex: 0 1 auto;
  min-width: 0;
}
.rp-arrange-name,
.rp-arrange-val {
  min-width: 0;
  white-space: nowrap;
}
.rp-arrange-val {
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--color-text-primary);
  font-weight: 500;
}
.rp-arrange-btn:hover:not(:disabled) .rp-arrange-val {
  color: var(--color-intent-primary-text);
}
/* ── fix-touch-floors, lot 2: the room the bands need ──────────────
 * The controls wear `.tor-hit`; what follows is the width of the two
 * icon triggers and the room between neighbours, so no band takes a
 * neighbour's tap (R3), and the let-through of the quick strip's
 * scroller, which clips its children's bands at its padding box (the
 * status row's technique above: padding, cancelled by margin). */
@media (pointer: coarse) {
  .rp-search-tags,
  .rp-sortbtn {
    min-width: 44px;
  }
  .rp-quick-scroll {
    padding-block: 9px;
    margin-block: -9px;
  }
  .rp-controls :deep(.tor-filter-bar) {
    gap: var(--tor-space-4);
  }
  .rp-flat-head {
    padding-block: var(--tor-space-3);
  }
  /* a pane's head under the scroller's edge: 8px, past the primitive's 6 */
  .rp-tabpane :deep(.tor-pane-header:not(.tor-pane-header-l2):not(.tor-pane-header-inset-none)) {
    padding-top: var(--tor-space-2);
  }
}
@media (pointer: coarse) and (min-width: 641px) {
  .rp-controls :deep(.tor-filter-bar) {
    gap: var(--tor-space-5);
  }
}
</style>

