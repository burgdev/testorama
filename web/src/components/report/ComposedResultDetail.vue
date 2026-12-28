<script setup lang="ts">
/**
 * ComposedResultDetail (milestone 2, Awesome parity rework): the
 * single-test detail composed to MATCH web-awesome's TestResult layout
 * (source: packages/web-awesome/src/components/TestResult — read before
 * this rework), using the design system's own atoms everywhere they
 * exist, our Vue wrappers where they don't:
 *
 *   TrInfo parity   name as its own h1 Heading island; a meta row of
 *                   icon+text status (TreeItemIcon — the exact atom
 *                   Awesome's TrStatus uses; replaces the old TorStatusLabel
 *                   pill whose failed skin rendered a flag "ribbon"),
 *                   severity + flaky Tag islands, bold duration with the
 *                   full-date tooltip, left-border separators.
 *   TrTabs parity   tab labels carry Counter islands (History/Retries/
 *                   Metrics/Attachments) — counts on every tab.
 *   TrOverview      top error block FIRST (status-tinted bg + 2px left
 *   parity          accent bar — TrError's exact treatment), then the
 *                   three stage groups as collapsible section headers
 *                   over Awesome-style step rows, then the Parameters.
 *
 * improve-test-view-results-first (results first, then metadata):
 *   TABS     Results (the default: error, stages, parameters) ·
 *            Metadata (ResultMetadata.vue: tags, description, labels,
 *            links, identity, environment) · Defects · History ·
 *            Matrix · Retries · Metrics · Attachments, in the shared
 *            pane strip (PaneTabStrip). The open tab rides ?tab= and
 *            belongs to its test; a detail beside another one keeps it
 *            to itself.
 *
 * add-report-refinements (lane D) → report-v3 item 1 sweep:
 *   ITEM 3   the top error block's title owns Download + Fullscreen
 *            (next to Copy; TracebackView stripActions=false), long
 *            traces clip behind a "…" row, and a wrap toggle rides the
 *            strip — all inside TracebackView.
 *   ITEM 7   content-less tabs are dimmed + native-disabled
 *            (keyboard-skip by construction) + aria-disabled, per-tab
 *            emptiness defined (Matrix only after its load lands).
 *   ITEM 8   severity mirrors the measured awesome treatment: a plain
 *            icon+text row, ONLY the icon colored (per-severity INTENT
 *            tokens — never a status hue, no chip box); tags breathe at
 *            8px. The ITEM 12 error item renders inside the Test body
 *            as the final numbered root row (stepExpansion store).
 *
 * D0.4 tabs stay ours beyond the meta set: History / Matrix / Retries /
 * Metrics / Attachments (History = case attempts across testruns with
 * the D6 dimension chips; Metrics = the case's series per metric ref,
 * echarts through the shared wrapper — THIS result highlighted). One
 * implementation, three mounts (D0.4): the results pane, the report
 * dialog, and the testorama report style render THIS component; the
 * compare page renders it inline as the embeddable surface.
 */
import { computed, inject, nextTick, onBeforeUnmount, onMounted, provide, reactive, ref, shallowRef, useId, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type {
  HistoryItem,
  ListEnvelope,
  MetricRef,
  ResultDetail,
  ResultItem,
  SeriesResult,
  ViewerAttachmentLink,
  ViewerStep,
} from '@/api/types'
import { absTime, humanDuration, relTime, stripAnsi, allureDuration } from '@/lib/format'

import { reportRoutePath } from '@/lib/reportUrls'
import { parseFs } from '@/composables/useOverlayRoute'
import { FS_BENEATH, FS_SHOWN } from '@/lib/attachmentTypes'
import { useSpaceNav } from '@/lib/spaceNav'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { normalizeGroups } from '@/lib/chartOption'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter, Heading, IconButton, StatusLabel, Tag, TreeItemIcon } from '@allurereport/web-components/core'
import { reapplyTheme } from '@/composables/useTheme'
import MetricPlot from '@/components/MetricPlot.vue'
import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import PaneTabStrip from './PaneTabStrip.vue'
import type { PaneTabDef } from './paneTabStrip.types'
import { fetchResultDoc } from './resultDoc'
import CompareButton from './compare/CompareButton.vue'
import ParamVariantTable from './compare/ParamVariantTable.vue'
import type { MatrixVariant } from './compare/matrixMode'
import AttachmentChip from './AttachmentChip.vue'
import MetadataSection from './MetadataSection.vue'
import StepRows from './StepRows.vue'
import TracebackView from './TracebackView.vue'
import ResultErrorBlock from './ResultErrorBlock.vue'
import ResultDefectsTab from './ResultDefectsTab.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import HistoryKeyPicker from './HistoryKeyPicker.vue'
import ResultMetadata from './ResultMetadata.vue'
import LastRunsStrip from '@/components/analytics/LastRunsStrip.vue'
import { parseHistoryColumnKey, useHistoryPrefs } from '@/stores/historyPrefs'
import { historyFilterHints, matchesHistory } from '@/lib/historyFilter'
import { collectExpandable, expansionOf, findStepPath, sharedFixturesHidden } from './stepExpansion'
import { ORIGIN_LABEL, resultAttachments, type AttachmentOrigin } from './resultAttachments'
import { stageHasFailure, stageSpanMs } from './stageTiming'
import { shortId } from '@/lib/entityId'
import { ENTITY_GLYPH } from '@/lib/glyphs'

// The /core import above evaluates the design system's theme module,
// which writes data-theme on <html> at import time (its own storage key,
// default light) — re-assert OUR theme so the app stays the single
// writer (useTheme.ts header). Module eval order: this body runs after
// the import side effect, so this wins the one-shot stomp.
reapplyTheme()

const router = useRouter()
const route = useRoute()
/** the fullscreen rungs (S6): `?fs=` is a global query grammar now —
 *  no provide/inject; the att reveal below reads the route directly. The
 *  detail beneath the full-size view reads none of it (openspec
 *  fix-attachment-viewer-ux, R1) */
const fsRef = computed(() => (props.beneath ? null : parseFs(route.query.fs)))
const attRung = computed(() => (fsRef.value?.kind === 'att' ? fsRef.value.key : ''))
const { projectParams } = useSpaceNav()

/** the session flags a compare-bound link must carry (the
 *  85a3f48 query-keep law, narrowed to the flags the compare page
 *  respects): ?nav=0 keeps a bare report bare on the round trip
 *  through compare and Back; ?show=hidden keeps the maintainer flag.
 *  Everything else in route.query belongs to the hosting view, not
 *  to the compare link. */
function sessionFlags(): Record<string, string> {
  const out: Record<string, string> = {}
  const nav = Array.isArray(route.query.nav) ? route.query.nav[0] : route.query.nav
  const show = Array.isArray(route.query.show) ? route.query.show[0] : route.query.show
  if (nav !== null && nav !== undefined) out.nav = String(nav)
  if (show !== null && show !== undefined) out.show = String(show)
  return out
}

/** the compare-link flags (fix-compare-unified item 3 / opus M7): the
 *  session flags PLUS the originating tab — the compare view's
 *  deterministic Back keeps every non-own query key, so ?tab= rides
 *  back and the report reopens on the SAME tab the compare came from
 *  (browser Back gets it from the replaced history entry either way). */
function compareFlags(): Record<string, string> {
  const out = sessionFlags()
  if (props.sideBySide) {
    // side by side the URL's tab is the way back's, not this detail's
    const tab = Array.isArray(route.query.tab) ? route.query.tab[0] : route.query.tab
    if (tab) out.tab = String(tab)
  } else if (activeTab.value !== 'results') out.tab = activeTab.value
  return out
}

const props = withDefaults(
  defineProps<{
    project: string
    testrunId: string
    result: ResultItem
    /** breadcrumb pager context (the vendored pane's header row — S1):
     *  supplied by list-aware hosts (the compare harness, the style view);
     *  absent in bare embeds */
    neighbors?: { prev?: ResultItem; next?: ResultItem; index: number; total: number }
    /** the page shows this detail beside another one (the comparison):
     *  the open tab is this detail's own, neither read from the URL nor
     *  written to it */
    sideBySide?: boolean
    /** offer the tag/label chips' Filter action (add-report-refinements
     *  item 11): the two-panel report passes true — its Filter composes
     *  the token into the search bar; bare embeds (external view, compare)
     *  get Copy-only popups */
    offerFilterTags?: boolean
    /** the test-name heading's tag (fix-one-shell M4, the h1 law): every
     *  split-view mount renders this detail in a RIGHT pane, so the
     *  default is h2 — the page's single h1 lives in the pane/frame that
     *  owns the page (the report's run title, the registry's "Defects").
     *  The one bare page that hosts this component as its primary
     *  heading (ReportExternalView) passes h1. */
    headingTag?: 'h1' | 'h2'
    /** this detail lies beneath the full-size view of the same result: it
     *  takes no part in the URL's `fs` (openspec fix-attachment-viewer-ux,
     *  R1) — no tab moves for it, and it opens no dialog of its own */
    beneath?: boolean
  }>(),
  { neighbors: undefined, offerFilterTags: false, headingTag: 'h2', beneath: false },
)
provide(FS_BENEATH, computed(() => props.beneath))
/** the key the error and description dialogs open under ('' none) */
const fsKey = computed(() => (props.beneath ? '' : props.result.id))

// --- the ONE doc fetch per selection ----------------------------------------

const doc = ref<ResultDetail | null>(null)
const loading = ref(false)
const error = ref('')
let seq = 0

async function load() {
  const mySeq = ++seq
  loading.value = true
  error.value = ''
  doc.value = null
  try {
    const data = await fetchResultDoc(props.project, props.testrunId, props.result.id)
    if (mySeq !== seq) return
    doc.value = data
    void loadMetrics(data.testorama)
  } catch (err) {
    if (mySeq !== seq) return
    error.value = (err as Error).message
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [props.project, props.testrunId, props.result.id],
  () => void load(),
  { immediate: true },
)
onBeforeUnmount(() => {
  seq++
  mseq++
  hseq++
  xseq++
  mdseq++
})

// --- tabs (D0.4; icons + emptiness: add-report-refinements items 7+14;
 // improve-test-view-results-first: Results (error, stages, parameters)
 // first, Metadata (what describes the test) second, then the data tabs
 // — the TrTabs parity counters ride the countable tabs

/** TAB ICONS (item 14): awesome's own tabs carry none — icons are the
 *  user's explicit order, so they wear the TorIcon registry: Allure's
 *  glyphs first (the icon law: one visual language with the embedded
 *  reports); the Lucide side where the allure set lacks the concept.
 *  fix-compare-unified M5: Matrix gets its OWN glyph (grid-3x3) —
 *  switch-vertical stays the SORT concept it already serves (one icon
 *  per concept; the collision was the review's finding). */
type TabDef = { key: Tab; label: string; icon?: string }
type Tab = 'results' | 'metadata' | 'defects' | 'history' | 'matrix' | 'retries' | 'metrics' | 'attachments'
const TABS: TabDef[] = [
  { key: 'results', label: 'Results', icon: 'list' },
  { key: 'metadata', label: 'Metadata', icon: 'info' },
  // THE TEST'S DEFECT TAB (fix-report-defects-ux task 3, the owner:
  // "I also want to see a defect tab when I open a test, I would
  // most time expect a defect for each test"): the per-test defect
  // surface sits right behind Results and Metadata — the owner expects
  // a defect on most failing tests, so the tab is always reachable
  { key: 'defects', label: 'Defects', icon: ENTITY_GLYPH.defects },
  { key: 'history', label: 'History', icon: 'clock' },
  { key: 'matrix', label: 'Matrix', icon: 'matrix-grid' },
  { key: 'retries', label: 'Retries', icon: 'refresh' },
  // FIX-ROUND RULING (opus review P1-2, DESIGN §2e): Metrics wears the
  // GAUGE, never the bar-chart square (the Dashboards entity source
  // — metrics ≠ dashboards); same ruling as CaseDetailView's tab
  { key: 'metrics', label: 'Metrics', icon: 'gauge' },
  { key: 'attachments', label: 'Attachments', icon: 'attachment' },
]

/** M7 (?tab= in the URL): the active tab rides route.query.tab — read
 *  on mount and on every landing that keeps the query (browser
 *  back/forward, the compare view's Back, the history-dot push); an
 *  unknown/absent value means Results (the default;
 *  the retired `summary` key included). A detail beside
 *  another one never reads it. */
function urlTab(): Tab {
  const raw = route.query.tab
  const v = (Array.isArray(raw) ? raw[0] : raw)?.toString()
  return v && TABS.some((t) => t.key === v) ? (v as Tab) : 'results'
}
const tabFromQuery = (): Tab => (props.sideBySide ? 'results' : urlTab())
const activeTab = ref<Tab>(tabFromQuery())

/** the query a link to this test in ANOTHER run carries: the flags of
 *  the page and the tab that is open here; a rung stays behind */
function sameTestQuery() {
  return {
    ...route.query,
    tab: activeTab.value === 'results' ? undefined : activeTab.value,
    fs: undefined,
    step: undefined,
  }
}

/** the page's query without the named keys */
function queryWithout(...keys: string[]): Record<string, string> {
  const query = new Map<string, string>()
  for (const [k, v] of Object.entries(route.query)) {
    if (keys.includes(k) || !isSafeQueryKey(k)) continue
    const first = Array.isArray(v) ? v[0] : v
    if (first !== null && first !== undefined) query.set(k, String(first))
  }
  return Object.fromEntries(query)
}

/** open a tab, and write it to the URL: REPLACE, never push (opus M7:
 *  a tab switch is not a history entry); Results = the ABSENT param
 *  (clean report URLs); the hash (the selection) and every other query
 *  flag (the `?fs=` rung included) ride along, but for the step link:
 *  another tab leaves it behind (R8). */
function openTab(tab: Tab) {
  activeTab.value = tab
  if (props.sideBySide || urlTab() === tab) return
  const query = queryWithout('tab', 'step')
  if (tab !== 'results') query.tab = tab
  void router.replace({ query, hash: route.hash })
}

/** the ids of this instance's tabs and panels: two details stand on
 *  the compare page */
const uid = useId()
const tabDomId = (key: Tab) => `${uid}-detail-tab-${key}`
const panelDomId = (key: Tab) => `${uid}-detail-panel-${key}`

/** TAB PERSISTENCE (fix-report-defects-ux task 2, the owner's ask 2:
 *  "Same for Meta, when I collapse something it should stay (at least
 *  as long I have this test open)"): every tab body mounts on FIRST
 *  visit and stays mounted (v-show) for this test's lifetime — a
 *  Results → History → Results round trip keeps the collapsed
 *  sections, the expanded steps, the scroll. The component is keyed
 *  per result in the report pane, so a NEW test starts fresh (the
 *  fresh-mount reset the owner expects). */
const tabVisited = reactive(new Set<string>())
watch(
  activeTab,
  (t) => {
    tabVisited.add(t)
  },
  { immediate: true },
)

/** URL → tab: browser back/forward between tab states and in-app
 *  landings that carry ?tab= restore the tab (vue-router re-renders
 *  this component's host without remounting it) */
watch(
  () => route.query.tab,
  () => {
    const t = tabFromQuery()
    if (t !== activeTab.value) activeTab.value = t
  },
)

/** fix-history-matrix (the badge/list agreement law): the badge
 *  counts the COLLAPSED set — ONE entry per testrun. The doc's
 *  history array carries one entry per PRIOR run (is_latest per run,
 *  the current run excluded server-side — synthesize.go), so the
 *  per-run total is the prior runs + THIS run's own entry (the case
 *  always has its viewed attempt there). Deduped by run id for
 *  safety; stable under the status chips (those filter the SERVER
 *  fetch — view state, not the tab's total content). */
const historyCount = computed(() => new Set((doc.value?.history ?? []).map((h) => h.id)).size + 1)
const retriesCount = computed(() => doc.value?.retries?.length ?? 0)
const attachmentsCount = computed(() => allAttachments.value.length)
const metricsCount = computed(() => doc.value?.testorama?.metrics?.length ?? 0)

/** the test's defect count (the ResultDefectsTab reports its own
 *  feeds; the badge shows when > 0) */
const defectsCount = ref(0)

function tabCount(key: Tab): number {
  switch (key) {
    case 'defects': return defectsCount.value
    case 'history': return historyCount.value
    // fix-history-matrix (the agreement law): the badge counts the
    // table's ROWS — the deduped combinations with the current
    // variant included (the owner's 2-combination case reads 2, the
    // table renders 2); zero siblings stays badge-less (the tab is
    // honestly empty — a lone current variant is not a matrix)
    case 'matrix': return matrixRows.value.length ? matrixRows.value.length + 1 : 0
    case 'retries': return retriesCount.value
    case 'metrics': return metricsCount.value
    case 'attachments': return attachmentsCount.value
    default: return 0
  }
}

/** ITEM 7 (empty-tab honesty): per-tab emptiness — a tab without
 *  content is dimmed, non-clickable (native disabled = keyboard-skip)
 *  and aria-disabled. Definitions per the amendment: Matrix 0 entries
 *  (only once loaded — pre-load the answer is honestly unknown),
 *  Retries 0, History 0, Metrics no-data, Attachments 0. The v3 meta
 *  sections never tab (item 1) — they simply do not render when empty.
 *  Results is never empty (error/steps/empty-state — it IS the
 *  fallback).
 *  M7: the doc-derived counts read UNKNOWN while a selection's doc
 *  swaps (loading/doc null ⇒ not empty) — the tab now PERSISTS across
 *  selections, and a transient zero must not heal it away mid-swap. */
const matrixLoaded = ref(false)
function tabEmpty(key: Tab): boolean {
  if (key === 'results' || key === 'metadata') return false
  if (loading.value || !doc.value) return false // unknown during the doc swap
  switch (key) {
    case 'history': return historyCount.value === 0
    case 'matrix': return matrixLoaded.value && matrixRows.value.length === 0
    case 'retries': return retriesCount.value === 0
    case 'metrics': return metricsCount.value === 0
    case 'attachments': return attachmentsCount.value === 0
    default: return false // results, metadata, defects: never empty
  }
}

/** M5: the disabled Matrix tab explains itself (opus wording: 'No
 *  parameter variants'); the other tabs stay wordless — their missing
 *  counter already says empty. The DEFECTS tab is never dimmed: a
 *  passing test can still carry an open defect from its history, and
 *  the surface's empty state explains itself in place. */
function tabEmptyTitle(key: Tab): string | undefined {
  if (key === 'matrix' && tabEmpty(key)) return 'No parameter variants'
  return undefined
}

const stripTabs = computed<PaneTabDef[]>(() =>
  TABS.map((t) => ({
    ...t,
    count: tabCount(t.key),
    disabled: tabEmpty(t.key),
    title: tabEmptyTitle(t.key),
  })),
)

/** a tab that EMPTIES while active (the Matrix case: fetch lands 0
 *  entries) falls back to Results — a disabled tab can never stay
 *  selected (the aria-selected/disabled contradiction). */
watch(
  () => [activeTab.value, tabEmpty(activeTab.value)] as const,
  ([tab, empty]) => {
    if (empty && tab !== 'results') openTab('results')
  },
)

// --- the metric slot (testorama block → case-scoped sparklines) --------------

interface MetricHistory {
  ref: MetricRef
  points: { t: number; v: number }[]
  highlightAt: number[]
}
const metricHistory = ref<MetricHistory[]>([])
let mseq = 0

/** fire-and-forget series fetches for the sparkline slot (add-metric-
 *  history slice 2 contract) — seq-guarded so a slow fetch for result A
 *  cannot land on result B's pane. */
async function loadMetrics(tor: ResultDetail['testorama']) {
  const mySeq = ++mseq
  if (!tor?.metrics?.length) {
    metricHistory.value = []
    return
  }
  const results = await Promise.all(
    tor.metrics.map(async (m) => {
      try {
        const env = await api<{ data: SeriesResult }>(
          `/api/v1/projects/${encodeURIComponent(props.project)}/metrics/series?` +
            new URLSearchParams({ name: m.name, case: tor.caseId, limit: '2000' }),
        )
        const pts = normalizeGroups(env.data.series).flatMap((g) => g.points)
        return {
          ref: m,
          points: pts
            .filter((p) => typeof p.value === 'number')
            .map((p) => ({ t: p.capturedAt, v: p.value as number }))
            .sort((a, b) => a.t - b.t),
          highlightAt: pts.filter((p) => p.resultId === props.result.id).map((p) => p.capturedAt),
        } as MetricHistory
      } catch {
        return { ref: m, points: [], highlightAt: [] } as MetricHistory
      }
    }),
  )
  if (mySeq !== mseq) return
  metricHistory.value = results
}

// --- derived: the TrInfo meta row + metadata sections --------------------------

const failed = computed(() => doc.value?.status === 'failed' || doc.value?.status === 'broken')

const heading = computed(() => doc.value?.name || props.result.name || props.result.stableKey)

/** the FULLNAME (fix-report-steps task 5, Allure parity): the RAW
 *  fullName string renders as the subtitle with a copy-first button —
 *  their test-result-fullname pattern. The old crumb TRAIL ("Report /
 *  …") is retired: the owner's screenshot showed module context where
 *  Allure shows the copyable full id. */
const fullName = computed(() => doc.value?.fullName || '')

const emit = defineEmits<{
  navigate: [resultId: string]
  /** a tag/label popup Filter action (item 11): the search token rides
   *  up to the host that owns a search bar (the two-panel report) */
  'filter-tag': [token: string]
  /** the test's defect data changed (a confirm/dismiss in the defect
   *  tab): the host's run-scoped defect feeds refetch */
  'defects-changed': []
}>()

/** TrStatus parity: icon + capitalized text, status-tinted */
const statusLabel = computed(() => {
  const s = doc.value?.status ?? 'unknown'
  return s.charAt(0).toUpperCase() + s.slice(1)
})

/** severity from the labels (Awesome: labels.find(severity) ?? 'normal') */
const severity = computed(() => doc.value?.groupedLabels?.severity?.[0] ?? '')

/**
 * The label-kind registry (bug-5 + bug-4f): non-hidden kinds — the SAME
 * registry the badge picker reads. Hidden kinds vanish from the
 * Metadata tab (ResultMetadata reads this map).
 */
const registryKinds = ref<Map<string, { hidden?: boolean }>>(new Map())
onMounted(async () => {
  try {
    const { api: apiFn } = await import('@/api/client')
    const res = await apiFn<{ data?: { kind: string; hidden?: boolean }[] }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds`,
    )
    registryKinds.value = new Map((res.data ?? []).map((k) => [k.kind, k]))
  } catch {
    registryKinds.value = new Map() // registry unreadable — nothing filtered
  }
})

/** TrSeverity parity: glyph + bold capitalized text — no box (the old
 * neutral-light Tag read as a debug marker; sonnet+opus critiques).
 * TorIcon registry names: the double chevrons bracket the singles —
 * one family, one source (fix-icon-consistency 2.5: these were raw
 * Allure icon-id strings fed to a SvgIcon island). */
const SEVERITY_ICONS: Record<string, string> = {
  blocker: 'chevron-up-double',
  critical: 'chevron-up',
  normal: 'equal',
  minor: 'chevron-down',
  trivial: 'chevron-down-double',
}
const severityIcon = computed(
  () => SEVERITY_ICONS[severity.value.toLowerCase()] ?? 'x',
)
const severityLabel = computed(() => severity.value.charAt(0).toUpperCase() + severity.value.slice(1))

/** prev-status DOTS (Awesome's TrPrevStatuses): the case's recent
 *  outcomes, oldest → newest, rightmost = latest. Rendered at the END of
 *  the meta row (user call — Awesome places them right after the status
 *  pill; ours read better as a trailing trend). */
/** stage durations (fix-report-steps): the WINDOW SPAN each stage's
 *  steps cover (max stop − min start across the subtree — stageTiming;
 *  never a recursive duration sum: nested children sit inside the
 *  parent's window and summing double-counts them; SHARED stage roots
 *  excluded by law — their one-time window is another result's cost,
 *  never this result's span, and the eye toggle does not flip it).
 *  Values render with the vendored formatter (allureDuration —
 *  "12s 340ms", "0s", honest "unknown" when the adapter wrote no
 *  timing). */
const setupMs = computed(() => stageSpanMs(doc.value?.setup ?? []))
const teardownMs = computed(() => stageSpanMs(doc.value?.teardown ?? []))
/** the body span; the doc's own duration stands in when the body steps
 *  carry no timings (the result window IS the honest body answer for
 *  classic allure2 arrays) */
const bodyMs = computed(() => {
  const span = stageSpanMs(doc.value?.steps ?? [])
  return span > 0 ? span : (doc.value?.duration ?? 0)
})
const setupDuration = computed(() => (setupMs.value > 0 ? allureDuration(setupMs.value) : ''))
const teardownDuration = computed(() =>
  teardownMs.value > 0 ? allureDuration(teardownMs.value) : '',
)
const bodyDuration = computed(() => allureDuration(bodyMs.value > 0 ? bodyMs.value : undefined))
/** the three-value composite needs at least ONE timed value to render
 *  (untimed classic docs keep the plain total) */
const hasStageTimings = computed(
  () => setupMs.value > 0 || stageSpanMs(doc.value?.steps ?? []) > 0 || teardownMs.value > 0,
)

const HISTORY_DOTS = 6
/** NAMED history dots (ux-overhaul P1-7): every dot carries its
 *  outcome, the run it came from, and when — not six identical
 *  "failed" titles. The id is the PRIOR RUN's id (the doc contract);
 *  the audit's label shape: `failed · run #19 · 4h ago` — the run
 *  reads shortRunId (add-run-identity-labels: prefix truncation is
 *  ambiguous for concurrent runs), the full id rides the parens. */
const historyDots = computed(() => {
  const h = [...(doc.value?.history ?? [])].sort((a, b) => a.timestamp - b.timestamp)
  return h.slice(-HISTORY_DOTS).map((x) => ({
    ...x,
    label: `${x.status} · run ${shortId('run', x.id)} · ${relTime(x.timestamp)} (${x.id})`,
  }))
})

/** history-dot deep link: the synthesized doc's history entries carry
 *  the PRIOR RUN's id as `id` (the vendored viewer's own contract — no
 *  result ids there), so the EXACT-test law needs one bounded fetch:
 *  the case's history, find the attempt in that run, deep-link it. */
let dotSeq = 0
async function goToHistoryDot(dot: { id: string }) {
  if (dot.id === props.result.id) return
  const mySeq = ++dotSeq
  const caseId = doc.value?.testorama?.caseId ?? props.result.caseId
  if (!caseId) return
  try {
    const env = await api<ListEnvelope<HistoryItem>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(caseId)}/results`,
      { params: { limit: 100, order: 'created:desc' } },
    )
    if (mySeq !== dotSeq) return
    const hit = env.data.find((h) => h.testrun?.id === dot.id)
    if (hit) {
      // the push keeps route.query — the back law's query-preservation
      // clause (?nav=0 bare embeds / ?show=hidden deep links survive
      // every selection navigation; a path-string location makes
      // vue-router re-derive the query and silently drop it)
      await router.push({
        path: reportRoutePath(props.project, hit.testrun!.id, projectParams(props.project).spaceId),
        hash: `#${encodeURIComponent(hit.id)}`,
        query: sameTestQuery(),
      })
    }
  } catch {
    /* the dot stays a trend indicator when the lookup fails */
  }
}

/** A new result on the same instance starts on Results (openTab drops
 *  ?tab=). Its Metadata counts as unvisited, the Matrix emptiness returns
 *  to honestly-unknown (item 7: pre-load the tab cannot dim on
 *  speculation), and the hydrated sibling docs and the stage collapse
 *  flags reset with it. */
watch(
  () => props.result.id,
  () => {
    // Owner ruling: a new test selection ALWAYS starts on the first tab
    // (the ?tab= URL still works for browser back).
    openTab('results')
    // the next test's Metadata is not visited until the reader goes
    // there: its test case is not asked before that
    tabVisited.delete('metadata')
    matrixLoaded.value = false
    matrixDocs.value = {}
    // fix-report-steps: the stage collapse flags reset — a new test
    // derives FRESH defaults (setup/teardown collapsed, the
    // first-failure rule), the previous test's manual toggles do not
    // leak into it
    setupTouched.value = null
    testTouched.value = null
    teardownTouched.value = null
  },
)

const timing = computed(() => {
  const d = doc.value
  if (!d) return ''
  return humanDuration(d.duration)
})
const fullDate = computed(() => {
  const d = doc.value
  if (!d) return ''
  const bits = [absTime(d.start)]
  if (d.stop && d.stop !== d.start) bits.push(`→ ${absTime(d.stop)}`)
  return bits.join(' ')
})

/** TrError parity note: Awesome ANSI-COLORS traces (ansiToHTML); prism
 *  has no traceback grammar and neither do we — we STRIP the escapes so
 *  ANSI-rich traces read clean instead of rendering escape garbage. */
const errorMessage = computed(() => stripAnsi(doc.value?.error?.message ?? ''))
const errorTrace = computed(() => stripAnsi(doc.value?.error?.trace ?? ''))

/** the traceback surface itself lives in TracebackView (slice 5): the
 *  language detection, syntax↔text toggle, fullscreen and download all
 *  shipped there — one component, every mount point. The TOP error
 *  block itself is ResultErrorBlock now (V3-0: extracted verbatim —
 *  tinted card + title actions + strip-actions=false traceback), so
 *  every defect surface renders exactly this anatomy. */

/** TrParameters parity: parameters as key → value rows */
const paramRows = computed(() =>
  (doc.value?.parameters ?? []).map((p) => ({ name: p.name, values: [String(p.value ?? '')] })),
)

// --- the three stage groups (D0.4: first-class, collapsible sections) ----------

/** the per-result expansion store (stepExpansion.ts — the awesome port):
 *  keyed by the RESULT's identity so state survives switching results */
const resultUid = computed(() => `${props.testrunId}:${props.result.id}`)
const expansion = computed(() => expansionOf(resultUid.value))

/** THE STAGE HEADER IS A BOOLEAN TOGGLE (fix-report-stage-toggle R1;
 *  the owner: "Set up and teardown step in a test run is not collabsable
 *  and open again"). Each header flips its section's flag and nothing
 *  else: `!sectionOpen` at the click. The fused tri-state cycle that rode
 *  this click (the drift) could never close a leaf-only stage and took
 *  four clicks on a nested one.
 *  OPENING WRITES NOTHING to the store: an untouched stage opens on
 *  isOpen's one default (closed unless a row leads to a failure) — the
 *  state a stage opened by the first-failure rule already shows. CLOSING WRITES
 *  NOTHING either: the v-if unmounts StepRows, the per-result store keeps
 *  every entry, and the reopen shows the reader's place. */

/** THE SUBTREE TRI-STATE (R2, the parity fold): the vendored report
 *  wears awesome's cycle (collapsed → first-level-only → all|none,
 *  alternating and remembered) on a SEPARATE ghost IconButton beside the
 *  stage header; ours rode the header's own click. The ghost is that
 *  control: a sibling of the head button in .steps-head-row, rendered for
 *  a stage with an expandable node — THE GUARD (the master's ruling):
 *  `collectExpandable(steps).length > 0`, a root row or a branch. A
 *  leaf-only stage (shape A) renders none (no control without an act);
 *  roots-only (B) and nested (C) stages render one, open or closed. Its
 *  click drives the store and OPENS a closed section, so the act is seen
 *  (the oracle's open, kept — design 2's row "The Section"); it never
 *  CLOSES a section: the header alone closes (R1). */
type StageId = 'setup' | 'body' | 'teardown'
type StageAct = 'first' | 'all' | 'none'
const STAGE_LABEL: Record<StageId, string> = {
  setup: 'Set up',
  body: 'Test body',
  teardown: 'Tear down',
}

/** THE GUARD: any expandable node among the stage's VISIBLE rows (a root
 *  row or a branch). The rows render the visible lists (with the shared
 *  fixtures hidden the shared stages are filtered out), so the guard
 *  reads them: a stage whose every expandable node is hidden renders no
 *  ghost (never a dead control — design 1), while the act itself keeps
 *  the FULL list and still reaches every node (the fix round's F1) */
function hasExpandableNode(steps: ViewerStep[]): boolean {
  return collectExpandable(steps).length > 0
}

/** a branch under a root: the stage's expandable nodes are not all roots */
function hasNestedNode(steps: ViewerStep[]): boolean {
  return collectExpandable(steps).some((n) => !n.isRoot)
}

/** whether the stage counts as closed: none of its roots is open (the
 *  store's own state; a reactive read — the Maps are tracked, so the
 *  glyph re-keys at every toggle) */
function stageRootsCollapsed(steps: ViewerStep[]): boolean {
  return expansion.value.rootsCollapsed(steps)
}

/** the glyph names the act the ghost performs NEXT, in the oracle's
 *  directions (down opens, up closes): the double chevron for all and
 *  none where a nested node exists; the SINGLE chevron where the
 *  expandable nodes are all roots (the oracle's `hasOnlyLeafResults`
 *  branch: one row a level, one chevron); and for the first-level act the
 *  single chevron the way it moves — down when the rows stand collapsed
 *  (it opens the roots), up when the subtree stands expanded (it closes
 *  the nested rows). Through the registry (L24); the header's caret is
 *  keyed by the STATE and is not this glyph's model. */
function stageActIcon(act: StageAct, steps: ViewerStep[]): string {
  const doubles = hasNestedNode(steps)
  if (act === 'all') return torAllureId(doubles ? 'chevron-down-double' : 'chevron-down')
  if (act === 'none') return torAllureId(doubles ? 'chevron-up-double' : 'chevron-up')
  return stageRootsCollapsed(steps) ? torAllureId('chevron-down') : torAllureId('chevron-up')
}

/** the ghost's name: the act and the stage, sentence case (design 4) */
function stageActLabel(act: StageAct, stageId: StageId): string {
  const stage = STAGE_LABEL[stageId]
  if (act === 'all') return `Expand all steps in ${stage}`
  if (act === 'none') return `Collapse all steps in ${stage}`
  return `Show the first level only in ${stage}`
}

/** THE STAGE DEFAULTS (fix-report-steps, the owner's ruling + the
 *  documented expansion rule):
 *    DEFAULT  the Test body starts EXPANDED; Set up and Tear down
 *             start COLLAPSED (the owner: "per default setup and
 *             teardown should be collapsed" — a RULING over the
 *             vendored report, which opens all three: its Set
 *             up/Tear down headers default to !collapsedTrees.has(id)
 *             with no failure awareness, measured in the dist).
 *    RULE     a stage starts expanded instead of collapsed iff it
 *             contains the FIRST failed/broken step in document order
 *             (setup → body → teardown) — a failure inside a collapsed
 *             stage (a broken fixture, a teardown crash) must reveal
 *             itself; with no failure anywhere the plain default
 *             holds. The body's own error item counts as a body
 *             failure. Deterministic: same doc, same start state.
 *  A NULL open flag means "untouched by the user" — the default derives
 *  from the doc DYNAMICALLY (the doc loads async; the derived default
 *  must not freeze at mount). An explicit user toggle wins and survives
 *  until the result switches (the selection watcher resets the flags). */
const firstFailureStage = computed<'setup' | 'body' | 'teardown' | null>(() => {
  if (stageHasFailure(setupSteps.value)) return 'setup'
  if (stageHasFailure(testSteps.value) || failed.value) return 'body'
  if (stageHasFailure(teardownSteps.value)) return 'teardown'
  return null
})

const setupTouched = ref<boolean | null>(null)
const testTouched = ref<boolean | null>(null)
const teardownTouched = ref<boolean | null>(null)

const setupOpen = computed(() => setupTouched.value ?? firstFailureStage.value === 'setup')
const testOpen = computed(() => testTouched.value ?? true)
const teardownOpen = computed(
  () => teardownTouched.value ?? firstFailureStage.value === 'teardown',
)

function onSetupToggle(open: boolean) {
  setupTouched.value = open
}
function onTestToggle(open: boolean) {
  testTouched.value = open
}
function onTeardownToggle(open: boolean) {
  teardownTouched.value = open
}

/** the ghost's click: a CLOSED section opens first (the stage's touched
 *  flag set true, so the act is seen), then the store's answer for the
 *  next state is applied to the subtree. An open section stays open: the
 *  ghost never closes one, the header alone does. */
function onSubtreeToggle(stageId: StageId, steps: ViewerStep[]): void {
  if (stageId === 'setup') setupTouched.value = true
  else if (stageId === 'body') testTouched.value = true
  else teardownTouched.value = true
  const next = expansion.value.nextStageState(stageId, steps)
  expansion.value.applyStage(stageId, steps, next)
}

/** the island's props, read on every render: the store's Maps are
 *  reactive, so a toggle (a caret, the ghost, a reopen) re-keys the
 *  glyph and the name. The box is the package's size s with iconSize s
 *  (24 px, the fine-pointer floor; its xs is 22 px). The coarse-pointer
 *  floor (44 px) is the shared `.tor-hit` extension (base.css), worn by
 *  the package's own <button> through its className so the ::before is
 *  the BUTTON's hit box — on the island host it would take the click. */
function subtreeToggleProps(stageId: StageId, steps: ViewerStep[]) {
  const act = expansion.value.nextStageState(stageId, steps)
  const label = stageActLabel(act, stageId)
  return {
    icon: stageActIcon(act, steps),
    style: 'ghost',
    size: 's',
    iconSize: 's',
    className: 'tor-hit',
    title: label,
    'aria-label': label,
    onClick: () => onSubtreeToggle(stageId, steps),
  }
}

const setupSteps = computed(() => doc.value?.setup ?? [])
/** the one reading of the result's attachments (resultAttachments.ts) */
const attachments = computed(() => resultAttachments(doc.value))
const testSteps = computed(() => attachments.value.bodyRows)
const teardownSteps = computed(() => doc.value?.teardown ?? [])

// --- the fixture fade (fix-report-steps task 3) ---------------------------------

/** shared stages in THIS result: the synthesis marked them (`shared:
 *  true` — a one-time window re-listed by ≥2 results of the run and
 *  lying outside this result's own window; verified against real
 *  allure-pytest output, see stageTiming.ts). Before stages: session/
 *  class fixtures re-listed per test; after stages: the symmetric
 *  teardown case (a class/session teardown whose one-time window lies
 *  in this result's future). */
const sharedSetupSteps = computed(() => setupSteps.value.filter((s) => s.shared === true))
const sharedTeardownSteps = computed(() => teardownSteps.value.filter((s) => s.shared === true))
const hasSharedStages = computed(
  () => sharedSetupSteps.value.length > 0 || sharedTeardownSteps.value.length > 0,
)
/** the sections render the filtered lists — the toggle (session-wide,
 *  stepExpansion.sharedFixturesHidden) hides them ENTIRELY */
const visibleSetupSteps = computed(() =>
  sharedFixturesHidden.value
    ? setupSteps.value.filter((s) => s.shared !== true)
    : setupSteps.value,
)
const visibleTeardownSteps = computed(() =>
  sharedFixturesHidden.value
    ? teardownSteps.value.filter((s) => s.shared !== true)
    : teardownSteps.value,
)

// --- the test-level error item (item 12, awesome parity) -----------------------

/** A SECTION COUNTS ITS OWN ROWS (the oracle's header counter): a step's
 *  nested steps are counted on the step's row, never twice.
 *
 *  Awesome renders the result's own error INSIDE the Test body as a
 *  FINAL numbered step row (their TrBodyItems appends an "error"-typed
 *  item after the steps; data-tr-focus-id `__test-error__:{resultId}`).
 *  The counter counts it too: attachment + error on the demo run reads
 *  "Test body 2". Root row, open by default when failed (Mr(policy,
 *  failed) under expand_failed_only), driven through the per-result
 *  expansion store so it survives result switches. */
const hasBodyError = computed(() => failed.value && Boolean(errorMessage.value || errorTrace.value))
const bodyCount = computed(() => testSteps.value.length + (hasBodyError.value ? 1 : 0))
const bodyErrorIndex = computed(() => testSteps.value.length + 1)
const errorTitle = computed(() => errorMessage.value.split('\n')[0] || 'Error')
const errorItemOpen = computed(() => expansion.value.errorItemOpen())
function toggleErrorItem() {
  expansion.value.toggleErrorItem()
}

// --- the attachments tab: EVERY attachment of the result, once per place -------

const allAttachments = computed(() => attachments.value.placed)
/** headed by origin when there is more than one: each row keeps the number
 *  it has in the whole list */
const attachmentGroups = computed(() => {
  const groups: { origin: AttachmentOrigin; rows: { link: ViewerAttachmentLink; index: number }[] }[] = []
  allAttachments.value.forEach(({ link, origin }, i) => {
    if (groups.at(-1)?.origin !== origin) groups.push({ origin, rows: [] })
    groups.at(-1)!.rows.push({ link, index: i + 1 })
  })
  return groups
})

/** THE ATTACHMENT RUNG (R9): opening an attachment never moves the reader,
 *  the fullscreen lies over the tab it was opened from. Only a rung with no
 *  row under it goes to Attachments, where the artifact has one:
 *  - ARRIVAL: the detail's document lands with a rung the page has not shown
 *    (a cold link, also when an open failed step mounts the same row): the
 *    tab opens beneath, with the row in view. An arrival is the page's, not
 *    the mount's: a later mount (the pane swapped for the sheet) moves no tab;
 *  - LATER: only when no mounted row claims it (a Forward after its step or
 *    section was closed).
 *  A foreign id, or a host without tabs → no-op. */
const rootEl = ref<HTMLElement | null>(null)
const isHeld = (att: string) => allAttachments.value.some((a) => a.link.id === att)
const rowsOf = (att: string) =>
  Array.from(rootEl.value?.querySelectorAll<HTMLElement>('[data-att-id]') ?? []).filter(
    (el) => el.dataset.attId === att,
  )
const hasRow = (att: string) => rowsOf(att).some((el) => !el.closest('details:not([open])'))
/** the attachment the page has shown (the report holds it; alone, this mount) */
const shownAtt = inject(FS_SHOWN, ref(''))

/** the row of an attachment opened on this page, for a mount that takes it
 *  over: the stage flags are each mount's own, so a Set up or a Tear down it
 *  was opened from is closed again. No row at all goes to Attachments, as
 *  LATER does */
async function keepRow(att: string) {
  await nextTick()
  await nextTick()
  if (hasRow(att)) return
  for (const { link, origin } of allAttachments.value) {
    if (link.id !== att) continue
    if (origin === 'setup') setupTouched.value = true
    if (origin === 'teardown') teardownTouched.value = true
  }
  await nextTick()
  await nextTick()
  if (!hasRow(att)) openTab('attachments')
}

watch(doc, async (landed) => {
  const att = attRung.value
  if (!landed || !att || !isHeld(att)) return
  if (shownAtt.value === att) {
    await keepRow(att)
    return
  }
  openTab('attachments')
  await nextTick()
  await nextTick()
  rowsOf(att)
    .find((el) => el.closest('[data-testid="detail-panel-attachments"]'))
    ?.scrollIntoView?.({ block: 'center' })
  // said once the arrival's rows stand: a row that mounts to find its file
  // shown already is taking over
  shownAtt.value = att
})

watch(
  attRung,
  (att) => {
    if (!att || !isHeld(att)) return
    shownAtt.value = att
    if (hasRow(att)) return
    openTab('attachments')
  },
  { flush: 'post' },
)

// --- the step link (R8): `?step=<stepId>` beside the selected test ----------

/** offered and read in the report and on the external page; a comparison
 *  puts two results on one URL, so it has none */
const linkable = computed(
  () => !props.sideBySide && (route.name === 'testrun-report' || route.name === 'report-external'),
)
const stepParam = computed(() => {
  const raw = linkable.value ? route.query.step : undefined
  return (Array.isArray(raw) ? raw[0] : raw)?.toString() ?? ''
})
const linkedStep = shallowRef<ViewerStep | null>(null)

/** the URL a row's "Copy link to this step" carries: the page, its session
 *  flags, the step, and on the report the selected test */
function stepLink(stepId: string): string {
  const query: Record<string, string> = {}
  for (const flag of ['nav', 'show']) {
    const v = route.query[flag]
    if (typeof v === 'string') query[flag] = v
  }
  query.step = stepId
  const hash = route.name === 'testrun-report' ? `#${props.result.id}` : ''
  return new URL(router.resolve({ path: route.path, query, hash }).href, window.location.origin).href
}

/** the arrival: Results, the step's stage and every step above it open, the
 *  row marked and in view. An id the result does not carry leaves the URL
 *  by a replace. Only the rows opened reach the remembered state. */
watch(
  [doc, stepParam],
  async ([landed, id]) => {
    if (!id) linkedStep.value = null
    if (!landed || !id) return
    const found = findStepPath(
      [['setup', setupSteps.value], ['body', testSteps.value], ['teardown', teardownSteps.value]],
      id,
    )
    if (!found) {
      linkedStep.value = null
      void router.replace({ query: queryWithout('step'), hash: route.hash })
      return
    }
    if (found.stage === 'setup') setupTouched.value = true
    else if (found.stage === 'body') testTouched.value = true
    else teardownTouched.value = true
    // a hidden shared fixture cannot be pointed at
    if (found.path[0]!.step.shared) sharedFixturesHidden.value = false
    for (const { step, index } of found.path.slice(0, -1)) expansion.value.reveal(step, index)
    linkedStep.value = found.path.at(-1)!.step
    activeTab.value = 'results'
    if (urlTab() !== 'results') void router.replace({ query: queryWithout('tab'), hash: route.hash })
    await nextTick()
    await nextTick()
    rootEl.value?.querySelector('li.row[data-linked]')?.scrollIntoView?.({ block: 'center' })
  },
  { immediate: true },
)

/** THE DESCRIPTION RUNG: a shared `?fs=desc:<id>` naming this result
 *  lands on Metadata, where the description and its dialog live */
watch(
  fsRef,
  (fs) => {
    if (fs?.kind === 'desc' && fs.key === props.result.id && activeTab.value !== 'metadata') openTab('metadata')
  },
  { immediate: true },
)

// --- the history tab (OURS; report-v3 item 5: dates + the client-side
// filter + the union picker over labels/properties) -------------------------

/** the history wire widened with the defect badge pairs
 *  (fix-defect-surfaces-2 B-data: each attempt carries defects
 *  {id, state}[] from the batched occurrence fill). The pair type
 *  lives here until api/types.ts takes it centrally — the Go seam
 *  ships it on the HistoryItem payload either way) */
interface HistoryDefectPair {
  id: string
  state: string
}
type HistoryWireItem = HistoryItem & { defects?: HistoryDefectPair[] }

const historyRows = ref<HistoryWireItem[]>([])
const historyLoading = ref(false)
const historyError = ref('')
const historyStatusFilter = ref<Set<string>>(new Set())
/** the CLIENT-SIDE token filter over the loaded attempts (report-v3
 *  2.2): same grammar as the filter bar (lib/rsql via lib/historyFilter),
 *  evaluated locally — label.<kind> and run properties, which the
 *  server's results grammar does not carry, are filterable here */
const historyText = ref('')
/** the active quick-chip token (a chosen label pair clicked on a row:
 *  `label.<kind>==<value>` — one at a time, toggled off by re-click) */
const historyQuick = ref('')
/** parse feedback for the input (a number/date field fed a bad literal) */
const historyHints = computed(() => historyFilterHints(historyText.value))
const historyPrefs = useHistoryPrefs()
let hseq = 0

const historyFilter = computed(() => {
  const statuses = [...historyStatusFilter.value]
  // RSQL grammar (internal/query/rsql.go): ';' ANDs (binds tighter), ','
  // ORs — a result has ONE status, so ANDing two statuses matches zero
  // rows. Multi-chip = OR (review F1: the ';' join silently emptied the
  // History list whenever two chips were active).
  return statuses.map((s) => `status==${s}`).join(',')
})

/** fix-history-matrix (the per-run collapse, owner ruling 2026-11-13):
 *  the History list shows ONE entry per testrun — the LATEST attempt
 *  of the case in that run (the fetch arrives created:desc, so the
 *  first attempt seen per run id is the newest) — with the run's
 *  attempt count as a marker. The owner refinement: the retries stay
 *  reachable IN PLACE — the count marker toggles the run's earlier
 *  attempts open/closed ("it should be possible to collapse out the
 *  retries, they might be sometimes from interest"); collapsed by
 *  default. Per-attempt DETAIL keeps its home in the Retries tab. */
interface HistoryRunRow {
  /** '' when the wire row carries no testrun block */
  runId: string
  /** the run's LATEST attempt — the row's representative */
  latest: HistoryWireItem
  /** newest → oldest (the fetch order), latest included */
  attempts: HistoryWireItem[]
  /** the CURRENT testrun's own entry (the this-testrun marker) */
  isThisRun: boolean
}

const historyRunRows = computed<HistoryRunRow[]>(() => {
  const byRun = new Map<string, HistoryRunRow>()
  for (const h of historyRows.value) {
    const runId = h.testrun?.id ?? ''
    const row = byRun.get(runId)
    if (row) row.attempts.push(h)
    else byRun.set(runId, { runId, latest: h, attempts: [h], isThisRun: runId === props.testrunId })
  }
  return [...byRun.values()]
})

/** THE RUN'S DEFECT BADGES (fix-defect-surfaces-2 B, the owner: "Maybe
 *  also add it to the history as badge [(BUG ICON) dfc_01M7TM] use short
 *  defect id"): one badge per defect the run's attempts carried — the
 *  UNION over the run's attempts, deduped by defect id (a retry's
 *  occurrence answers the same defect; the run row is the run's
 *  truth, not the latest attempt's). First-seen order keeps the wire's
 *  id-ordered determinism. Three badges fit the row; the overflow
 *  links the registry scoped to this case. */
const RUN_BADGE_CAP = 3
function runDefectPairs(row: HistoryRunRow): HistoryDefectPair[] {
  const by = new Map<string, HistoryDefectPair>()
  for (const h of row.attempts) {
    for (const d of h.defects ?? []) {
      if (!by.has(d.id)) by.set(d.id, d)
    }
  }
  return [...by.values()]
}

/** the client-side view: quick chip AND text tokens over the COLLAPSED
 *  runs (the status chips stay server-side — they refetch); the latest
 *  attempt is the run's representative, so what renders is what
 *  filters. The composition is the spec's AND-with-the-status-RSQL. */
const visibleHistory = computed(() => {
  const parts = [historyQuick.value, historyText.value.trim()].filter(Boolean)
  const expr = parts.join(';')
  if (!expr) return historyRunRows.value
  return historyRunRows.value.filter((r) => matchesHistory(r.latest, expr))
})

/** in-place expansion state: which runs show their earlier attempts
 *  (per run id, off by default — the collapse is the default law) */
const expandedRuns = ref(new Set<string>())
function toggleRunAttempts(row: HistoryRunRow) {
  const next = new Set(expandedRuns.value)
  if (next.has(row.runId)) next.delete(row.runId)
  else next.add(row.runId)
  expandedRuns.value = next
}
function runExpanded(row: HistoryRunRow): boolean {
  return row.attempts.length > 1 && expandedRuns.value.has(row.runId)
}
/** the count toggle's sentence: its title, and its name after the shown "×N"
 *  (fix-result-a11y, label in name) */
function runToggleTitle(row: HistoryRunRow): string {
  const earlier = row.attempts.length - 1
  return runExpanded(row)
    ? `Hide this testrun's ${earlier} earlier attempts`
    : `Show this testrun's ${earlier} earlier attempts (the latest is shown)`
}
/** an attempt's ordinal from the run's START (the oldest attempt is 1);
 *  i is the index in attempts (0 = the latest) */
function attemptOrdinal(row: HistoryRunRow, i: number): number {
  return row.attempts.length - i
}

/** the chosen label/property columns for THIS project (the union
 *  picker's committed subset, persisted per user) */
const historyColumns = computed(() => historyPrefs.columnsFor(props.project))

/** per-attempt dims in chosen order: label pairs and run-property
 *  values present on THIS attempt (absent keys render nothing) */
function historyDims(h: HistoryItem): { lane: 'label' | 'prop'; key: string; value: string }[] {
  const out: { lane: 'label' | 'prop'; key: string; value: string }[] = []
  for (const token of historyColumns.value) {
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

/** quick filter chip: the chosen LABELS double as one-click filters
 *  (click platform=Elara → only Elara attempts); re-click clears */
function toggleQuickChip(kind: string, value: string) {
  const token = `label.${kind}==${value}`
  historyQuick.value = historyQuick.value === token ? '' : token
}

function clearClientFilter() {
  historyText.value = ''
  historyQuick.value = ''
}

async function loadHistory() {
  const mySeq = ++hseq
  // Gate on the doc being for the CURRENT result (the owner bug: the
  // stale/missing caseId produced 'No prior history' on a test with 8).
  if (!doc.value) {
    historyRows.value = []
    return
  }
  const caseId = doc.value?.testorama?.caseId ?? props.result.caseId
  if (!caseId) {
    historyRows.value = []
    return
  }
  historyLoading.value = true
  historyError.value = ''
  try {
    const env = await api<ListEnvelope<HistoryWireItem>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(caseId)}/results`,
      { params: { limit: 100, order: 'created:desc', filter: historyFilter.value || undefined } },
    )
    if (mySeq !== hseq) return
    historyRows.value = env.data
  } catch (err) {
    if (mySeq !== hseq) return
    historyError.value = (err as Error).message
  } finally {
    if (mySeq === hseq) historyLoading.value = false
  }
}

watch([activeTab, historyFilter, doc], ([tab]) => {
  // doc is a source: a fresh load with ?tab=history never CHANGES the
  // tab (it initializes to history), so the watch alone would not fire
  // until the doc arrives — and without it, the doc's arrival (the
  // caseId becoming available) also re-arms the load. Both the tab
  // switch and the doc landing trigger the fetch for the active tab.
  if (tab === 'history') {
    void historyPrefs.load()
    void loadHistory()
  }
})

function toggleStatusChip(status: string) {
  const next = new Set(historyStatusFilter.value)
  if (next.has(status)) next.delete(status)
  else next.add(status)
  historyStatusFilter.value = next
}

const STATUS_CHIPS = ['passed', 'failed', 'broken', 'skipped'] as const

// --- the matrix tab: same-testrun parameter siblings (add-result-compare) -----
// The pairing source the proposal calls "same-run param siblings": a
// matrix case runs N parameter combinations in ONE testrun and each
// combo lands as its own result (its own caseId — the backend keys by
// stable_key+params), so the honest sibling key inside a run is the
// shared fullName. Retries are NOT siblings (the Retries tab owns them).

const matrixRows = ref<ResultItem[]>([])
const matrixLoading = ref(false)
const matrixError = ref('')
let xseq = 0

/** quote a value for the RSQL filter grammar (rsql.go: backslash
 *  escapes inside '…'; backslash and quote are the two to escape) */
function rsqlQuote(v: string): string {
  return `'${v.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
}

/** M5 (the count before the click): the variant fetch fires the moment
 *  the test loads — on the selection change (the list row's fullName
 *  fallback) and re-keyed when the doc lands (its fullName is
 *  authoritative) — so the tab strip carries the count badge and the
 *  zero-variant dim WITHOUT the tab ever being opened. One fetch per
 *  identity: the fetched-key guard collapses the double trigger. */
let matrixFetchedFor = ''

async function loadMatrix() {
  const fullName = doc.value?.fullName || props.result.fullName
  const key = `${props.project}:${props.testrunId}:${props.result.id}:${fullName}`
  if (key === matrixFetchedFor) return
  matrixFetchedFor = key
  const mySeq = ++xseq
  if (!fullName) {
    if (mySeq !== xseq) return
    matrixRows.value = []
    matrixLoaded.value = true // honestly empty — the tab may dim (item 7)
    return
  }
  matrixLoading.value = true
  matrixError.value = ''
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/results`,
      // fields=parameters (fix-compare-unified M3's backend field): the
      // variant table's parameter values ride the LISTING — the
      // per-sibling doc fetches stay for LABELS only (the tab's picker
        // columns)
      { params: { limit: 100, order: 'created:desc', filter: `full_name==${rsqlQuote(fullName)}`, fields: 'parameters' } },
    )
    if (mySeq !== xseq) return
    // S5: the tab renders the SAME table the shell's matrix mode
    // renders — the CURRENT variant included and marked base; its
    // params merge the WIRE row with the viewed doc (doc wins
    // conflicts, wire keys fill gaps — the column set stays coherent)
    const selfWire = (Array.isArray(env.data) ? env.data : []).find((r) => r.id === props.result.id)
    const merged = paramsOfItem(selfWire ?? props.result)
    for (const p of doc.value?.parameters ?? []) merged[p.name] = String(p.value ?? '')
    matrixSelfParams.value = merged
    // the per-variant collapse: dedupe to the latest attempt per
    // combination, the base combination never duplicated
    matrixRows.value = dedupeVariantRows(Array.isArray(env.data) ? env.data : [], props.result.id, comboKey(merged))
  } catch (err) {
    if (mySeq !== xseq) return
    matrixError.value = (err as Error).message
  } finally {
    if (mySeq === xseq) {
      matrixLoading.value = false
      matrixLoaded.value = true
    }
  }
}

watch(
  () => [props.result.id, doc.value?.fullName] as const,
  () => void loadMatrix(),
  { immediate: true },
)

// --- the Matrix tab's parameter/label columns (item 1b) ----------------------
// PARAMETERS come from the listing wire now (fields=parameters — one
// fetch, no per-sibling documents); LABELS still hydrate per sibling
// from the synthesized docs (ETag-cached) for the HistoryKeyPicker
// columns. Rows render immediately from the list; the label chips fill
// in per row as its doc lands (seq-guarded so a fast selection switch
// can't land stale docs).

const matrixDocs = ref<Record<string, ResultDetail>>({})
let mdseq = 0

/** the CURRENT result's own parameters (wire row merged with the
 *  viewed doc — loadMatrix composes it) */
const matrixSelfParams = ref<Record<string, string>>({})

/** fix-history-matrix (the per-variant collapse): one row per
 *  PARAMETER COMBINATION — the LATEST attempt (the listing arrives
 *  created:desc, so the first row seen per combination wins), NEVER a
 *  duplicate of the base combination (the viewed variant IS that
 *  row). A retry whose wire row carries no parameters cannot name its
 *  combination — the retry linkage still drops it (attempts are the
 *  Retries tab's domain); retries that DO carry parameters dedupe by
 *  their combination like any other row. */
function comboKey(params: Record<string, string>): string {
  return Object.keys(params)
    .sort()
    .map((k) => `${k}=${params[k]}`)
    .join('\x00')
}

function dedupeVariantRows(rows: ResultItem[], selfId: string, selfKey: string): ResultItem[] {
  const byCombo = new Map<string, ResultItem>()
  for (const r of rows) {
    if (r.id === selfId) continue
    if (r.retryOf && !r.parameters?.length) continue
    const key = comboKey(paramsOfItem(r))
    if (key === selfKey) continue
    if (!byCombo.has(key)) byCombo.set(key, r)
  }
  return [...byCombo.values()]
}

function loadMatrixDocs() {
  const mySeq = ++mdseq
  const rows = matrixRows.value
  if (!rows.length) {
    matrixDocs.value = {}
    return
  }
  for (const r of rows) {
    void fetchResultDoc(props.project, props.testrunId, r.id)
      .then((d) => {
        if (mySeq !== mdseq) return
        matrixDocs.value = { ...matrixDocs.value, [r.id]: d }
      })
      .catch(() => {
        /* a sibling's doc failing leaves its row chipless, not broken */
      })
  }
}

/** one listing row's parameters as the wire now carries them
 *  (fields=parameters — M3's backend field; one fetch, no docs) */
function paramsOfItem(r: ResultItem): Record<string, string> {
  const out: Record<string, string> = {}
  for (const p of r.parameters ?? []) out[p.name] = String(p.value ?? '')
  return out
}

/** S5: the tab's table rows — the CURRENT variant included and marked
 *  base; its params merge the wire row with the viewed doc (doc wins
 *  conflicts, wire keys fill gaps — the column set stays coherent) */
const matrixVariants = computed<MatrixVariant[]>(() => [
  {
    rid: props.result.id,
    status: String(props.result.status),
    duration: props.result.duration,
    seq: props.result.seq,
    createdAt: props.result.createdAt,
    message: props.result.message,
    params: matrixSelfParams.value,
    isCurrent: true,
  },
  ...matrixRows.value.map((m) => ({
    rid: m.id,
    status: String(m.status),
    duration: m.duration,
    seq: m.seq,
    createdAt: m.createdAt,
    message: m.message,
    params: paramsOfItem(m),
    isCurrent: false,
  })),
])

/** per-row LABEL chips: the CHOSEN label columns — the SAME picker
 *  pattern the history tab has (historyPrefs, persisted per project) */
function matrixDims(m: ResultItem): { key: string; value: string }[] {
  const d = matrixDocs.value[m.id]
  if (!d) return []
  const out: { key: string; value: string }[] = []
  for (const token of historyColumns.value) {
    const p = parseHistoryColumnKey(token)
    if (p?.lane !== 'label') continue
    for (const l of d.labels ?? []) {
      if (l.name === p.key) out.push({ key: p.key, value: l.value })
    }
  }
  return out
}

/** the picker's UNION source (HistoryKeyPicker reads labels + the
 *  owning run): the hydrated sibling docs as picker rows — same
 * testrun, so the property lane stays empty by construction */
const matrixPickerRows = computed(() =>
  Object.values(matrixDocs.value).map((d) => ({
    labels: d.labels,
    testrun: { id: props.testrunId },
  })),
)

watch([activeTab, () => matrixRows.value], ([tab]) => {
  if (tab === 'matrix') {
    void historyPrefs.load()
    loadMatrixDocs()
  }
})

// --- the metrics tab: full plots per metric ref -------------------------------

/** minimal, sanitized line options (echarts via the shared wrapper —
 *  values are numbers/times only, never user markup) */
function plotOption(mh: MetricHistory): Record<string, unknown> {
  const hl = new Set(mh.highlightAt)
  return {
    grid: { left: 48, right: 16, top: 24, bottom: 28 },
    xAxis: { type: 'time', axisLabel: { hideOverlap: true } },
    yAxis: { type: 'value', scale: true, name: mh.ref.unit || undefined },
    tooltip: { trigger: 'axis' },
    series: [
      {
        type: 'line',
        showSymbol: false,
        data: mh.points.map((p) => [p.t, p.v]),
        lineStyle: { width: 1.5 },
        markPoint: {
          symbolSize: 7,
          data: mh.points
            .filter((p) => hl.has(p.t))
            .map((p) => ({ coord: [p.t, p.v], value: p.v })),
        },
      },
    ],
  }
}
</script>

<template>
  <div
    ref="rootEl"
    class="detail"
    data-testid="composed-result-detail"
  >
    <!-- loading / error states (never an endless spinner without
         words) — the loading state is the DETAIL's own shape (the
         owner's report 3: "at least show better loading .. (improve
         design)"): heading line, status chips, section blocks, all
         shimmer (static under reduced motion) -->
    <div
      v-if="loading"
      class="doc-skel"
      aria-busy="true"
      aria-label="Loading the test detail"
      data-testid="composed-loading"
    >
      <span class="doc-skel-h" />
      <div class="doc-skel-chips">
        <span class="doc-skel-chip" />
        <span class="doc-skel-chip w30" />
        <span class="doc-skel-chip w20" />
      </div>
      <span class="doc-skel-line w90" />
      <span class="doc-skel-line w75" />
      <span class="doc-skel-line w82" />
      <div class="doc-skel-sec">
        <span class="doc-skel-line w40" />
        <span class="doc-skel-line w90" />
        <span class="doc-skel-line w68" />
      </div>
      <div class="doc-skel-sec">
        <span class="doc-skel-line w30" />
        <span class="doc-skel-line w85" />
      </div>
    </div>
    <div
      v-else-if="error"
      class="state error"
      role="alert"
      data-testid="composed-error"
    >
      <TorIcon
        name="alert"
        :size="16"
      />
      <span>Detail failed to load: {{ error }}</span>
      <button
        class="state-btn"
        type="button"
        @click="load()"
      >
        Retry
      </button>
    </div>
    <p
      v-else-if="!doc"
      class="state"
    >
      No detail data for this result.
    </p>

    <template v-else>
      <!-- TrInfo parity: the name gets its own h1; the meta row beneath -->
      <header
        class="info"
        data-testid="composed-verdict"
      >
        <!-- S1 → fix-report-steps task 5 (ALLURE PARITY, measured in the
             vendored dist: data-testid test-result-fullname renders the
             COPY BUTTON FIRST, then the RAW fullName as ONE string —
             no home icon, no crumb splitting, no "Report" prefix. The
             old breadcrumb trail showed module context ("Report /
             Preferences" in the owner's screenshot) where Allure shows
             the copyable full id. Copy = click-to-clipboard, hover-
             revealed like their fullname-copy; mono like their Code
             style. -->
        <div
          v-if="fullName || neighbors"
          class="info-toprow"
        >
          <span
            v-if="fullName"
            class="info-fullname"
            data-testid="fullname-row"
          >
            <TorCopyButton
              class="info-copy"
              data-testid="fullname-copy"
              :text="fullName"
              icon-only
              label="Copy full name"
              aria-label="Copy full name to clipboard"
              title="Copy to clipboard"
            />
            <span
              class="info-fullname-text"
              :title="fullName"
            >{{ fullName }}</span>
          </span>
          <span
            v-if="neighbors"
            class="info-pager tor-nums"
          >
            <button
              type="button"
              class="info-pager-btn"
              :disabled="!neighbors.prev"
              title="Previous test"
              aria-label="Previous test"
              @click="neighbors.prev && emit('navigate', neighbors.prev.id)"
            >
              <TorIcon
                name="chevron-up"
                :size="12"
              />
            </button>
            <span class="info-pager-pos">{{ neighbors.index }} / {{ neighbors.total }}</span>
            <button
              type="button"
              class="info-pager-btn"
              :disabled="!neighbors.next"
              title="Next test"
              aria-label="Next test"
              @click="neighbors.next && emit('navigate', neighbors.next.id)"
            >
              <TorIcon
                name="chevron-down"
                :size="12"
              />
            </button>
          </span>
        </div>
        <PreactIsland
          class="info-name"
          :comp="Heading"
          :island-props="{ tag: headingTag, size: 's', children: heading }"
        />
        <div class="info-data">
          <span
            class="info-status"
            :data-testid="`info-status-${doc.status}`"
          >
            <PreactIsland
              :comp="StatusLabel"
              :island-props="{ status: doc.status, children: statusLabel }"
            />
          </span>
          <!-- history DIRECTLY after the status (user layout round 12):
               status | history | severity | durations -->
          <span
            v-if="historyDots.length"
            class="info-history"
            title="Recent outcomes (oldest → newest)"
          >
            <span
              v-for="(d, i) in historyDots"
              :key="d.id"
              class="info-history-item"
              :class="{ current: i === historyDots.length - 1 }"
              :title="d.label"
              :aria-label="d.label"
              role="link"
              tabindex="0"
              @click="i < historyDots.length - 1 && goToHistoryDot(d)"
              @keydown.enter.prevent="i < historyDots.length - 1 && goToHistoryDot(d)"
            >
              <span
                class="info-history-dot"
                :class="`hist-status-${d.status}`"
                aria-hidden="true"
              />
            </span>
          </span>
          <!-- ITEM 8 (awesome mirror, measured on the vendored dist + the
               live demo run): severity is NOT a chip — a plain icon+text
               row (their rjsNCUai: flex, gap 6, text-secondary, 12px
               bold label) where ONLY THE ICON carries a color, per
               severity, through INTENT tokens (blocker=danger,
               critical=warning, normal=icon-secondary, minor=primary,
               trivial=success — their severity-* classes). No dedicated
               severity ramp; never a status hue. -->
          <span
            v-if="severity"
            class="severity"
            :data-sev="severity.toLowerCase()"
            :title="`Severity: ${severity}`"
            data-testid="result-severity-chip"
          >
            <TorIcon
              class="severity-icon"
              :name="severityIcon"
              :size="16"
            />
            <span class="severity-name">{{ severityLabel }}</span>
          </span>
          <PreactIsland
            v-if="doc.flaky"
            :comp="Tag"
            :island-props="{ skin: 'warning-light', children: 'flaky' }"
          />
          <!-- tags moved below the title (work order A) -->
          <!-- THE HEADER DURATION ROW (fix-report-steps task 4, the
               owner's ruling): one clock icon + the three stage values
               "20ms · 12s · 2ms" — setup/teardown faded, the body BOLD
               (a composite; the total keeps the full-date tooltip). A
               doc without ANY stage timing keeps the plain bold total
               (classic arrays carry no fixture windows). Mobile (≤640)
               shows the BODY value only. -->
          <span
            v-if="hasStageTimings"
            class="info-duration tor-nums"
            :title="fullDate"
            data-testid="info-duration-row"
          >
            <TorIcon
              class="info-dur-icon"
              name="clock"
              :size="16"
            />
            <span
              v-if="setupDuration"
              class="dur-stage dur-faded"
              title="Set up"
            >{{ setupDuration }}</span>
            <span
              v-if="setupDuration && bodyDuration !== 'unknown'"
              class="dur-sep"
              aria-hidden="true"
            >·</span>
            <span
              class="dur-body"
              title="Test body"
            >{{ bodyDuration }}</span>
            <template v-if="teardownDuration">
              <span
                class="dur-sep"
                aria-hidden="true"
              >·</span>
              <span
                class="dur-stage dur-faded"
                title="Tear down"
              >{{ teardownDuration }}</span>
            </template>
          </span>
          <span
            v-else
            class="info-duration tor-nums"
            :title="fullDate"
          >{{ timing }}</span>
        </div>

        <!-- the tab strip (the shared pane strip): Counter badges, ICONS
             on every tab, and empty-tab honesty: a tab without content
             is native-disabled + aria-disabled + dimmed -->
        <PaneTabStrip
          class="detail-strip"
          :tabs="stripTabs"
          :model-value="activeTab"
          label="Test detail sections"
          id-prefix="detail-tab"
          panel-prefix="detail-panel"
          :uid="uid"
          @update:model-value="(key) => openTab(key as Tab)"
        />
      </header>

      <!-- RESULTS: the outcome alone — the error, the stages, the
           parameters (which variant this result is). What describes the
           test stands on Metadata -->
      <div
        v-show="activeTab === 'results'"
        :id="panelDomId('results')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('results')"
        data-testid="detail-panel-results"
      >
        <template v-if="tabVisited.has('results')">
          <!-- the top error block FIRST (TrOverview order): ResultErrorBlock
             (V3-0) — the extraction is VERBATIM (tinted card + the title's
             Copy/Download/Fullscreen + TracebackView strip-actions=false);
             `failed` stays here (the report mounts it for failed|broken
             results only), the message/trace presence guard lives inside
             the component. Zero visual change — the gate is the spec set
             passing unchanged + the before/after parity pair. -->
          <ResultErrorBlock
            v-if="failed"
            :status="doc!.status"
            :message="errorMessage"
            :trace="errorTrace"
            :fs-key="fsKey"
          />

          <!-- the three stage groups: collapsible section headers over
             Awesome-style step rows (attachments render inline).
             fix-report-steps: the headers carry the stage DURATION (the
             window span — a ruling; Allure's headers show only the
             count), setup/teardown start COLLAPSED (the owner's ruling;
             the first-failure rule above can open them), and shared
             fixture stages fade inside (with the hide toggle — a
             SIBLING of the head button in the steps-head-row wrapper,
             fix round: a button inside a button is invalid HTML and
             misbehaves in Firefox). -->
          <section
            v-if="setupSteps.length"
            class="sec steps-sec"
            aria-label="Set up"
            data-testid="composed-setup"
          >
            <div class="steps-head-row">
              <button
                type="button"
                class="steps-head tor-ring-inset"
                :aria-expanded="setupOpen"
                @click="onSetupToggle(!setupOpen)"
              >
                <span
                  class="steps-caret"
                  aria-hidden="true"
                  :class="{ closed: !setupOpen }"
                >
                  <TorIcon
                    name="chevron-down"
                    :size="16"
                  />
                </span>
                <TorIcon
                  class="steps-head-icon"
                  name="clock"
                  :size="16"
                />
                <span class="steps-title">Set up</span>
                <span
                  class="steps-head-arrow"
                  aria-hidden="true"
                >
                  <TorIcon
                    name="chevron-down"
                    :size="16"
                  />
                </span>
                <PreactIsland
                  :comp="Counter"
                  :island-props="{ count: setupSteps.length, size: 's' }"
                />
                <span
                  v-if="setupDuration"
                  class="steps-head-dur tor-nums"
                  title="Set up duration"
                >{{ setupDuration }}</span>
              </button>
              <!-- the stage's SUBTREE toggle (fix-report-stage-toggle R2):
                 Allure's own ghost IconButton, a SIBLING of the head
                 button (never its child), for a stage with an expandable
                 VISIBLE row (the guard reads the visible list, the act the
                 full one); it stays while the section is closed. The
                 package draws its box and its focus ring (L14) -->
              <PreactIsland
                v-if="hasExpandableNode(visibleSetupSteps)"
                class="stage-subtree-toggle"
                :comp="IconButton"
                :island-props="subtreeToggleProps('setup', setupSteps)"
                data-testid="stage-subtree-toggle-setup"
              />
              <!-- the shared-fixture toggle (fix-report-steps): present only
                 when this result actually CARRIES shared stages; hides them
                 across BOTH stages (session-wide state). A SIBLING of the
                 head button, never its child (fix round — invalid HTML) -->
              <button
                v-if="hasSharedStages"
                type="button"
                class="shared-toggle tor-ring-inset tor-hit"
                :aria-pressed="sharedFixturesHidden"
                :title="
                  sharedFixturesHidden
                    ? 'Show fixtures that ran outside this test'
                    : 'Hide fixtures that ran outside this test'
                "
                data-testid="shared-fixture-toggle"
                @click="sharedFixturesHidden = !sharedFixturesHidden"
              >
                <TorIcon
                  name="report-eye"
                  :size="16"
                />
              </button>
            </div>
            <div
              v-if="setupOpen"
              class="steps-body"
            >
              <StepRows
                v-if="visibleSetupSteps.length"
                :steps="visibleSetupSteps"
                :testrun-id="testrunId"
                :result-id="result.id"
                :result-uid="resultUid"
                :linked="linkedStep"
                :link-for="linkable ? stepLink : undefined"
              />
              <p
                v-else
                class="shared-all-hidden"
                data-testid="setup-all-shared"
              >
                All setup fixtures ran outside this test.
                <button
                  type="button"
                  class="shared-restore tor-ring-inset"
                  @click="sharedFixturesHidden = false"
                >
                  Show them
                </button>
              </p>
            </div>
          </section>

          <!-- Test body: the "Test body" header appears only when there IS a
             body — real steps, OR a failed test whose error stands in AS the
             body (user round 9). When fixtures carry the run the section is
             hidden; when the whole result is empty a centered empty state
             stands alone BELOW, with no section header (Awesome's
             TestStepsEmpty). -->
          <section
            v-if="testSteps.length || (failed && (errorMessage || errorTrace))"
            class="sec steps-sec"
            aria-label="Test steps"
            data-testid="composed-steps"
          >
            <!-- the header rides the steps-head-row wrapper its two
               siblings use (fix-report-stage-toggle): the row seats the
               subtree toggle beside it -->
            <div class="steps-head-row">
              <button
                type="button"
                class="steps-head tor-ring-inset"
                :aria-expanded="testOpen"
                @click="onTestToggle(!testOpen)"
              >
                <span
                  class="steps-caret"
                  aria-hidden="true"
                  :class="{ closed: !testOpen }"
                >
                  <TorIcon
                    name="chevron-down"
                    :size="16"
                  />
                </span>
                <TorIcon
                  class="steps-head-icon"
                  name="play-circle"
                  :size="16"
                />
                <span class="steps-title">Test body</span>
                <span
                  class="steps-head-arrow"
                  aria-hidden="true"
                >
                  <TorIcon
                    name="chevron-down"
                    :size="16"
                  />
                </span>
                <PreactIsland
                  v-if="bodyCount > 0"
                  :comp="Counter"
                  :island-props="{ count: bodyCount, size: 's' }"
                />
                <span
                  v-if="bodyDuration !== 'unknown'"
                  class="steps-head-dur tor-nums"
                  title="Test body duration"
                >{{ bodyDuration }}</span>
              </button>
              <!-- the stage's SUBTREE toggle (fix-report-stage-toggle R2):
                 the same sibling ghost as Set up and Tear down -->
              <PreactIsland
                v-if="hasExpandableNode(testSteps)"
                class="stage-subtree-toggle"
                :comp="IconButton"
                :island-props="subtreeToggleProps('body', testSteps)"
                data-testid="stage-subtree-toggle-body"
              />
            </div>
            <div
              v-if="testOpen"
              class="steps-body"
            >
              <StepRows
                v-if="testSteps.length"
                :steps="testSteps"
                :testrun-id="testrunId"
                :result-id="result.id"
                :result-uid="resultUid"
                :linked="linkedStep"
                :link-for="linkable ? stepLink : undefined"
              />
              <!-- ITEM 12 (awesome parity): the result's own error renders
                 INSIDE the Test body as the FINAL numbered step row — their
                 TrBodyItems appends an "error"-typed item after the steps
                 (data-tr-focus-id __test-error__:{resultId}), counted in the
                 header counter ("Test body 2" = attachment + error on the
                 demo run). Root row: caret + status icon + continuing index
                 + the message's first line; content = the shared traceback
                 block (message as the trace toggle). Renders for EVERY
                 failed/broken result with an error, steps or not — the old
                 v-else (error only when stepless) was the item-12 bug. -->
              <div
                v-if="hasBodyError"
                class="body-error"
                :class="`err-${doc.status}`"
                data-testid="body-error"
              >
                <button
                  type="button"
                  class="body-error-head tor-ring-inset"
                  :aria-expanded="errorItemOpen"
                  data-testid="body-error-head"
                  @click="toggleErrorItem"
                >
                  <span
                    class="body-error-caret"
                    aria-hidden="true"
                  >
                    <TorIcon
                      :name="errorItemOpen ? 'chevron-down' : 'chevron-right'"
                      :size="12"
                    />
                  </span>
                  <PreactIsland
                    class="body-error-icon"
                    :comp="TreeItemIcon"
                    :island-props="{ status: doc.status }"
                  />
                  <span class="body-error-index tor-nums">{{ bodyErrorIndex }}</span>
                  <span
                    class="body-error-name"
                    :title="errorMessage || 'Error'"
                  >{{ errorTitle }}</span>
                </button>
                <div
                  v-if="errorItemOpen"
                  class="body-error-content"
                >
                  <!-- oracle anatomy: the body item's content is the TRACE
                     STANDING OPEN (their test-result-error-trace pre — no
                     collapsed-message toggle; the message is the title
                     row). Empty message so TracebackView renders the
                     trace expanded, keeping our deliberate strip extras
                     (wrap / syntax toggles + in-strip download/fullscreen
                     — this nested mount is NOT the error block; only the
                     top block's title owns the moved actions, slice 5 +
                     v3 item 3) -->
                  <TracebackView
                    :message="''"
                    :trace="errorTrace || errorMessage"
                    variant="block"
                    testid="body-error-trace"
                    :fs-key="fsKey"
                  />
                </div>
              </div>
            </div>
          </section>

          <!-- truly empty result (no steps anywhere, no error to stand in as
             the body): Awesome's TestStepsEmpty — a big, centered message
             with NO "Test body" section header above it -->
          <div
            v-else-if="!setupSteps.length && !teardownSteps.length"
            class="steps-empty"
            data-testid="composed-steps-empty"
          >
            <div class="steps-empty-wrapper">
              <TorIcon
                class="steps-empty-icon"
                name="code-square"
                :size="24"
              />
              <span class="steps-empty-text">No test steps to display</span>
            </div>
          </div>

          <section
            v-if="teardownSteps.length"
            class="sec steps-sec"
            aria-label="Tear down"
            data-testid="composed-teardown"
          >
            <div class="steps-head-row">
              <button
                type="button"
                class="steps-head tor-ring-inset"
                :aria-expanded="teardownOpen"
                @click="onTeardownToggle(!teardownOpen)"
              >
                <span
                  class="steps-caret"
                  aria-hidden="true"
                  :class="{ closed: !teardownOpen }"
                >
                  <TorIcon
                    name="chevron-down"
                    :size="16"
                  />
                </span>
                <TorIcon
                  class="steps-head-icon"
                  name="flag"
                  :size="16"
                />
                <span class="steps-title">Tear down</span>
                <span
                  class="steps-head-arrow"
                  aria-hidden="true"
                >
                  <TorIcon
                    name="chevron-down"
                    :size="16"
                  />
                </span>
                <PreactIsland
                  :comp="Counter"
                  :island-props="{ count: teardownSteps.length, size: 's' }"
                />
                <span
                  v-if="teardownDuration"
                  class="steps-head-dur tor-nums"
                  title="Tear down duration"
                >{{ teardownDuration }}</span>
              </button>
              <!-- the stage's SUBTREE toggle (fix-report-stage-toggle R2):
                 the same sibling ghost as Set up: the guard reads the
                 visible list, the act the full one -->
              <PreactIsland
                v-if="hasExpandableNode(visibleTeardownSteps)"
                class="stage-subtree-toggle"
                :comp="IconButton"
                :island-props="subtreeToggleProps('teardown', teardownSteps)"
                data-testid="stage-subtree-toggle-teardown"
              />
              <!-- the shared-fixture toggle: SIBLING in the row (the same
                 pattern as Set up — never a button inside a button) -->
              <button
                v-if="hasSharedStages"
                type="button"
                class="shared-toggle tor-ring-inset tor-hit"
                :aria-pressed="sharedFixturesHidden"
                :title="
                  sharedFixturesHidden
                    ? 'Show fixtures that ran outside this test'
                    : 'Hide fixtures that ran outside this test'
                "
                data-testid="shared-fixture-toggle-teardown"
                @click="sharedFixturesHidden = !sharedFixturesHidden"
              >
                <TorIcon
                  name="report-eye"
                  :size="16"
                />
              </button>
            </div>
            <div
              v-if="teardownOpen"
              class="steps-body"
            >
              <StepRows
                v-if="visibleTeardownSteps.length"
                :steps="visibleTeardownSteps"
                :testrun-id="testrunId"
                :result-id="result.id"
                :result-uid="resultUid"
                :linked="linkedStep"
                :link-for="linkable ? stepLink : undefined"
              />
              <p
                v-else
                class="shared-all-hidden"
                data-testid="teardown-all-shared"
              >
                All teardown fixtures ran outside this test.
                <button
                  type="button"
                  class="shared-restore tor-ring-inset"
                  @click="sharedFixturesHidden = false"
                >
                  Show them
                </button>
              </p>
            </div>
          </section>

          <!-- the parameters: inputs, not outcome, so they follow the
             stages; collapsible, open, show-more over 8 -->
          <MetadataSection
            v-if="paramRows.length"
            title="Parameters"
            :rows="paramRows"
            data-testid="composed-parameters"
          />
        </template>
      </div>

      <!-- METADATA: mounted on the first visit, so the test case's
           description is read then -->
      <div
        v-show="activeTab === 'metadata'"
        :id="panelDomId('metadata')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('metadata')"
        data-testid="detail-panel-metadata"
      >
        <ResultMetadata
          v-if="tabVisited.has('metadata')"
          :key="result.id"
          :doc="doc"
          :project="project"
          :result-id="result.id"
          :testrun-id="testrunId"
          :case-id="doc.testorama?.caseId ?? result.caseId"
          :offer-filter-tags="offerFilterTags"
          :registry-kinds="registryKinds"
          @filter-tag="(token) => emit('filter-tag', token)"
        />
      </div>

      <!-- DEFECTS (fix-report-defects-ux task 3, the heart): the test's
           own defect surface — the same master-detail as the defects
           view, the case's full run history on the left, inline
           confirm/dismiss/add-issue without leaving the test -->
      <!-- EAGER (the owner's refinement 3d: the defect data loads when
           the test detail opens — the tab badge + counts visible
           immediately, never a lazy empty on first click): always
           mounted, v-show keeps it hidden until its tab -->
      <div
        v-show="activeTab === 'defects'"
        :id="panelDomId('defects')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('defects')"
        data-testid="detail-panel-defects"
      >
        <ResultDefectsTab
          :project="project"
          :testrun-id="testrunId"
          :result="result"
          @count="(n) => (defectsCount = n)"
          @defects-changed="emit('defects-changed')"
        />
      </div>

      <!-- HISTORY: the case's attempts across testruns (OURS) -->
      <div
        v-show="activeTab === 'history'"
        :id="panelDomId('history')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('history')"
        data-testid="detail-panel-history"
      >
        <template v-if="tabVisited.has('history')">
          <!-- the last-10 history strip (add-analytics-foundations §4),
             fetch mode, the viewed run's cell marked: how earlier runs
             went, so it stands here and not above this run's verdict -->
          <LastRunsStrip
            class="history-lastruns"
            :project="project"
            :case-id="doc.testorama?.caseId ?? result.caseId"
            :current-run-id="testrunId"
            data-testid="report-lastruns"
          />
          <div
            class="chipbar"
            aria-label="History filters"
          >
            <span class="chipbar-label">status:</span>
            <button
              v-for="s in STATUS_CHIPS"
              :key="s"
              class="fchip tor-hit"
              type="button"
              :class="{ active: historyStatusFilter.has(s), [s]: true }"
              :aria-pressed="historyStatusFilter.has(s)"
              :data-testid="`history-chip-${s}`"
              @click="toggleStatusChip(s)"
            >
              {{ s }}
            </button>
            <span
              class="chipbar-sep"
              aria-hidden="true"
            />
            <!-- report-v3 item 5: the client-side token filter over the
               LOADED attempts (same grammar as the filter bar; ANDs with
               the status chips above). fix-filter-unification: the ONE
               component's text-mode shell carries it. -->
            <TorFilter
              class="hfilter-torf"
              mode="text"
              testid="history-filter"
              label="Filter the loaded attempts"
              placeholder="filter: platform==Elara"
              :filter="historyText"
              @update:filter="historyText = $event"
            />
            <button
              v-if="historyQuick"
              class="hclear tor-hit"
              type="button"
              data-testid="history-filter-clear-all"
              @click="clearClientFilter"
            >
              clear
            </button>
            <HistoryKeyPicker
              :rows="historyRows"
              :project="project"
            />
          </div>
          <p
            v-if="historyHints.length"
            class="chipbar-note hints"
            data-testid="history-filter-hints"
          >
            {{ historyHints.join(' · ') }}
          </p>
          <p
            v-else-if="(historyQuick || historyText) && historyRows.length"
            class="chipbar-note"
            data-testid="history-filter-count"
          >
            {{ visibleHistory.length }} of {{ historyRunRows.length }} runs
          </p>
          <p
            v-if="historyLoading"
            class="empty-note"
            aria-busy="true"
          >
            loading history…
          </p>
          <p
            v-else-if="historyError"
            class="empty-note"
            role="alert"
          >
            History failed to load: {{ historyError }}
          </p>
          <ul
            v-else-if="historyRows.length && visibleHistory.length"
            class="rows"
            data-testid="composed-history"
          >
            <!-- fix-history-matrix: ONE row per testrun (the latest
               attempt), the earlier attempts expanding IN PLACE behind
               the count marker (owner refinement — collapsed by
               default; per-attempt detail stays in the Retries tab) -->
            <template
              v-for="run in visibleHistory"
              :key="run.runId || run.latest.id"
            >
              <li
                class="row"
                :class="{ current: run.isThisRun, 'tor-row-on': run.isThisRun }"
                :data-testid="`history-run-${run.runId || run.latest.id}`"
              >
                <!-- M6 (the compare affordance): the FIRST cell is the ONE
                   icon button — a real router-link (middle-click = new
                   tab), the git-compare glyph, 24px. THIS RUN's entry
                   carries the Base glyph in that slot (it is what every
                   other row compares against); the trailing 'vs' text is
                   gone. -->
                <CompareButton
                  v-if="!run.isThisRun"
                  :to="{
                    name: 'compare-mode',
                    params: { ...projectParams(project), mode: 'history' },
                    query: { run: testrunId, result: result.id, ...compareFlags() },
                    hash: `#${encodeURIComponent(run.latest.id)}`,
                  }"
                  label="Compare with this result"
                  :data-testid="`history-compare-${run.latest.id}`"
                />
                <CompareButton
                  v-else
                  base
                  :data-testid="`history-compare-base-${run.latest.id}`"
                />
                <span
                  class="row-icon"
                  role="img"
                  :title="run.latest.status"
                  :aria-label="run.latest.status"
                >
                  <PreactIsland
                    :comp="TreeItemIcon"
                    :island-props="{ status: run.latest.status }"
                  />
                </span>
                <span class="row-main">
                  <router-link
                    v-if="run.runId && !run.isThisRun"
                    class="row-link tor-mono tor-hit"
                    :to="{ path: reportRoutePath(project, run.runId, projectParams(project).spaceId), hash: '#' + encodeURIComponent(run.latest.id), query: sameTestQuery() }"
                    :title="`Open this exact test in ${run.latest.testrun?.title || run.latest.testrun?.externalRef || run.runId}`"
                  >{{ run.latest.testrun?.title || run.latest.testrun?.externalRef || shortId('run', run.runId) }}</router-link>
                  <span
                    v-else
                    class="row-link current-run"
                  >this testrun</span>
                </span>
                <!-- THE DEFECT BADGES (fix-defect-surfaces-2 B, carried to
                   the design system by S3): one per defect the run
                   carried — the state-toned bug glyph + DFC-<last 7>
                   (AGENTS.md rule 9), the full id in the title; hover
                   previews / click pins the entity card (§3.4/§3.5 —
                   DefectTooltip's replacement, its testids kept:
                   entity-id-defect-* on the trigger, entity-card* on
                   the card). Three fit; the overflow scopes the
                   registry to this case. -->
                <span
                  v-if="runDefectPairs(run).length"
                  class="row-defects"
                  data-testid="history-run-defects"
                >
                  <TorEntityId
                    v-for="d in runDefectPairs(run).slice(0, RUN_BADGE_CAP)"
                    :id="d.id"
                    :key="d.id"
                    kind="defect"
                    :state="d.state"
                    action="card"
                    variant="chip"
                    glyph
                    :project="project"
                  />
                  <router-link
                    v-if="runDefectPairs(run).length > RUN_BADGE_CAP"
                    class="row-defects-more tor-nums tor-hit"
                    :to="{ name: 'defects', params: projectParams(project), query: { filter: `testcase==${run.latest.caseId}` } }"
                    :title="`${runDefectPairs(run).length - RUN_BADGE_CAP} more: ${runDefectPairs(run).slice(RUN_BADGE_CAP).map((d) => `${d.id} (${d.state})`).join(', ')}. Open the case's defects in the registry`"
                    :data-testid="`history-run-defects-more-${run.runId || run.latest.id}`"
                  >+{{ runDefectPairs(run).length - RUN_BADGE_CAP }}</router-link>
                </span>
                <!-- the collapse/expand affordance (owner refinement): the
                   attempt-count marker IS the toggle — ×N with the
                   chevron, aria-expanded carrying the state -->
                <button
                  v-if="run.attempts.length > 1"
                  class="row-toggle tor-hit"
                  type="button"
                  :aria-expanded="runExpanded(run)"
                  :aria-label="`×${run.attempts.length}: ${runToggleTitle(run)}`"
                  :title="runToggleTitle(run)"
                  :data-testid="`history-run-toggle-${run.runId || run.latest.id}`"
                  @click="toggleRunAttempts(run)"
                >
                  <span
                    class="row-toggle-caret"
                    :class="{ open: runExpanded(run) }"
                    aria-hidden="true"
                  >
                    <TorIcon
                      name="chevron-down"
                      :size="12"
                    />
                  </span>
                  <span class="tor-nums">×{{ run.attempts.length }}</span>
                </button>
                <!-- item 5: DATES not "n times ago" — absolute, the relative
                   age as the tooltip -->
                <span
                  class="row-meta tor-nums"
                  :title="relTime(run.latest.createdAt)"
                  data-testid="history-row-date"
                >{{ humanDuration(run.latest.duration) }} · {{ absTime(run.latest.createdAt) }}</span>
                <!-- the chosen subset renders per run (the latest attempt's
                   values): LABELS as quick filter chips (click
                   platform=Elara → only Elara), run properties as quiet
                   chips -->
                <span class="row-dims">
                  <template
                    v-for="d in historyDims(run.latest)"
                    :key="`${d.lane}:${d.key}=${d.value}`"
                  >
                    <button
                      v-if="d.lane === 'label'"
                      class="dimchip quick"
                      type="button"
                      :class="{ active: historyQuick === `label.${d.key}==${d.value}` }"
                      :aria-pressed="historyQuick === `label.${d.key}==${d.value}`"
                      :title="`Filter to ${d.key}: ${d.value}`"
                      :data-testid="`history-dim-${d.key}`"
                      @click="toggleQuickChip(d.key, d.value)"
                    >({{ d.key }}|{{ d.value }})</button>
                    <span
                      v-else
                      class="dimchip prop"
                      :title="`run property ${d.key}`"
                      :data-testid="`history-prop-${d.key}`"
                    >{{ d.key }}={{ d.value }}</span>
                  </template>
                </span>
              </li>
              <!-- the run's EARLIER attempts (only while expanded): quiet
                 sub-rows — status icon, the attempt's ordinal, duration +
                 date; prior-run attempts deep-link their exact result -->
              <li
                v-for="(h, hi) in runExpanded(run) ? run.attempts.slice(1) : []"
                :key="h.id"
                class="row sub"
                :data-testid="`history-attempt-${h.id}`"
              >
                <span
                  class="row-icon"
                  role="img"
                  :title="h.status"
                  :aria-label="h.status"
                >
                  <PreactIsland
                    :comp="TreeItemIcon"
                    :island-props="{ status: h.status }"
                  />
                </span>
                <span class="row-main">
                  <router-link
                    v-if="run.runId && h.id !== result.id"
                    class="row-link tor-mono tor-hit"
                    :to="{ path: reportRoutePath(project, run.runId, projectParams(project).spaceId), hash: '#' + encodeURIComponent(h.id), query: sameTestQuery() }"
                    title="Open this exact attempt"
                  >attempt {{ attemptOrdinal(run, hi + 1) }}</router-link>
                  <span
                    v-else
                    class="row-link current-run"
                    title="This attempt is open"
                  >attempt {{ attemptOrdinal(run, hi + 1) }} · viewing</span>
                </span>
                <span
                  class="row-meta tor-nums"
                  :title="relTime(h.createdAt)"
                >{{ humanDuration(h.duration) }} · {{ absTime(h.createdAt) }}</span>
              </li>
            </template>
          </ul>
          <p
            v-else-if="historyRows.length"
            class="empty-note"
          >
            No attempts match the current filter.
            <button
              class="state-btn"
              type="button"
              data-testid="history-filter-clear-empty"
              @click="clearClientFilter"
            >
              Clear filter
            </button>
          </p>
          <p
            v-else
            class="empty-note"
          >
            No prior history for this case.
          </p>
        </template>
      </div>

      <!-- MATRIX: same-testrun parameter siblings (add-result-compare's
           "same-run param siblings" pairing — matrix combos share a
           fullName inside one run). fix-compare-unified item 1b: the
           test name is NEVER repeated (it is always the same) — each
           row IS its parameter values + the chosen label columns (the
           same picker pattern the history tab has). -->
      <div
        v-show="activeTab === 'matrix'"
        :id="panelDomId('matrix')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('matrix')"
        data-testid="detail-panel-matrix"
      >
        <template v-if="tabVisited.has('matrix')">
          <div
            class="chipbar"
            aria-label="Matrix columns"
          >
            <HistoryKeyPicker
              :rows="matrixPickerRows"
              :project="project"
            />
          </div>
          <p
            v-if="matrixLoading"
            class="empty-note"
            aria-busy="true"
          >
            Loading parameter siblings…
          </p>
          <p
            v-else-if="matrixError"
            class="empty-note"
            role="alert"
          >
            {{ matrixError }}
          </p>
          <!-- S5 (fix-compare-unified): the tab renders the SAME
             ParamVariantTable the shell's matrix mode renders — the
             current variant INCLUDED and marked base, the varying
             params as columns, the constants under the Shared caption.
             One component, two mounts: they cannot drift. -->
          <ParamVariantTable
            v-else-if="matrixRows.length"
            class="matrix-table"
            data-testid="composed-matrix"
            :variants="matrixVariants"
            :base-rid="result.id"
            base-label="current"
            :labels-of="(rid: string) => matrixDims(matrixRows.find((m) => m.id === rid) ?? ({ id: rid } as ResultItem))"
          >
            <template #lead="{ variant }">
              <CompareButton
                v-if="variant.rid !== result.id"
                :to="{
                  name: 'compare-mode',
                  params: { ...projectParams(project), mode: 'matrix' },
                  query: { run: testrunId, result: result.id, ...compareFlags() },
                  hash: `#${encodeURIComponent(variant.rid)}`,
                }"
                label="Compare with this variant"
                :data-testid="`matrix-compare-${variant.rid}`"
              />
            </template>
          </ParamVariantTable>
          <p
            v-else
            class="empty-note"
          >
            No other parameter combinations of this test in this testrun.
          </p>
        </template>
      </div>

      <!-- RETRIES: the same-testrun attempt chain -->
      <div
        v-show="activeTab === 'retries'"
        :id="panelDomId('retries')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('retries')"
        data-testid="detail-panel-retries"
      >
        <template v-if="tabVisited.has('retries')">
          <ul
            v-if="doc.retries.length"
            class="rows"
            data-testid="composed-retries"
          >
            <li
              v-for="r in doc.retries"
              :key="r.id"
              class="row"
            >
              <span
                class="row-icon"
                role="img"
                :title="r.status"
                :aria-label="r.status"
              >
                <PreactIsland
                  :comp="TreeItemIcon"
                  :island-props="{ status: r.status }"
                />
              </span>
              <span class="row-main">{{ r.name || 'attempt' }}</span>
              <span class="row-meta tor-nums">{{ humanDuration(r.duration) }} · {{ relTime(r.start) }}</span>
            </li>
          </ul>
          <p
            v-else
            class="empty-note"
          >
            No retried attempts for this test.
          </p>
        </template>
      </div>

      <!-- METRICS: full plots per metric ref -->
      <div
        v-show="activeTab === 'metrics'"
        :id="panelDomId('metrics')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('metrics')"
        data-testid="detail-panel-metrics"
      >
        <template v-if="tabVisited.has('metrics')">
          <template v-if="metricHistory.length">
            <section
              v-for="mh in metricHistory"
              :key="mh.ref.name"
              class="sec"
              :aria-label="`Metric ${mh.ref.name}`"
            >
              <h3 class="sec-title tor-mono">
                {{ mh.ref.name }}<template v-if="mh.ref.unit">
                  ({{ mh.ref.unit }})
                </template>
              </h3>
              <MetricPlot
                :option="plotOption(mh)"
                height="220px"
              />
            </section>
            <router-link
              class="metrics-open"
              :to="{ name: 'case-metrics', params: { ...projectParams(project), caseId: doc.testorama?.caseId ?? result.caseId } }"
            >View full series →</router-link>
          </template>
          <p
            v-else
            class="empty-note"
          >
            No metric series for this case.
          </p>
        </template>
      </div>

      <!-- ATTACHMENTS: every attachment of the result, one list -->
      <div
        v-show="activeTab === 'attachments'"
        :id="panelDomId('attachments')"
        class="tabpanel tor-ring-inset"
        role="tabpanel"
        tabindex="0"
        :aria-labelledby="tabDomId('attachments')"
        data-testid="detail-panel-attachments"
      >
        <template v-if="tabVisited.has('attachments')">
          <div
            v-if="allAttachments.length"
            class="atts"
            data-testid="composed-attachments"
          >
            <template
              v-for="group in attachmentGroups"
              :key="group.origin"
            >
              <h3
                v-if="attachmentGroups.length > 1"
                class="atts-origin"
                data-testid="att-origin"
              >
                {{ ORIGIN_LABEL[group.origin] }}
              </h3>
              <AttachmentChip
                v-for="row in group.rows"
                :key="`${row.index}:${row.link.id}:${row.link.name}`"
                :testrun-id="testrunId"
                :result-id="result.id"
                :link="row.link"
                :index="row.index"
              />
            </template>
          </div>
          <p
            v-else
            class="empty-note"
          >
            No attachments on this result.
          </p>
        </template>
      </div>
    </template>
  </div>
</template>

<style scoped src="../../styles/detail-chrome.css"></style>
<!-- ^ V3-0 shared detail chrome (tabs/tab/.tabpanel + .info-data): an
     ADDITIONAL scoped block so every rule compiles with THIS component's
     scope id (never a global sheet — the plain .tabs/.tab class names
     exist in DefectView/MilestonesView/ReportDefaultsForm with their own
     scoped skins). Loaded FIRST: both families sat before .tags-row/.sec
     in the original single block, and the families share no elements
     with the rules that follow, so the cascade is unchanged (proved by
     the compiled-CSS diff + the before/after parity pair). The defect
     view imports the same file in V3-A/B. -->
<style scoped>
/* TrInfo parity: the info block sits above the tabs, the body flows
 * beneath — sections separated by hairlines, generous padding like
 * Awesome's 20px 24px. */
.detail {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
/* the document fetch's skeleton: the DETAIL's own anatomy — heading
 * line, status chip row, description lines, two section blocks
 * (the owner's report 3: "at least show better loading"); shimmer
 * with static under reduced motion */
.doc-skel {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4) var(--tor-space-2) var(--tor-space-6);
}
.doc-skel-h {
  height: 18px;
  width: 55%;
  border-radius: var(--tor-radius-control);
  background: var(--color-border-subtle);
  animation: tor-shimmer var(--tor-motion-ambient) ease-in-out infinite;
}
.doc-skel-chips {
  display: flex;
  gap: 6px;
  margin-bottom: var(--tor-space-2);
}
.doc-skel-chip {
  height: 18px;
  width: 64px;
  border-radius: var(--tor-radius-control);
  background: var(--color-border-subtle);
  animation: tor-shimmer var(--tor-motion-ambient) ease-in-out infinite;
}
.doc-skel-chip.w30 {
  width: 44px;
}
.doc-skel-chip.w20 {
  width: 30px;
}
.doc-skel-line {
  height: 10px;
  border-radius: var(--tor-radius-control);
  background: var(--color-border-subtle);
  animation: tor-shimmer var(--tor-motion-ambient) ease-in-out infinite;
}
.doc-skel-line.w90 {
  width: 90%;
}
.doc-skel-line.w85 {
  width: 85%;
}
.doc-skel-line.w82 {
  width: 82%;
}
.doc-skel-line.w75 {
  width: 75%;
}
.doc-skel-line.w68 {
  width: 68%;
}
.doc-skel-line.w40 {
  width: 40%;
}
.doc-skel-line.w30 {
  width: 30%;
}
.doc-skel-sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-3);
  padding-top: var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
}
.state {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-6) var(--tor-space-4);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.state.error {
  color: var(--color-intent-danger-text);
}
.state-btn {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 2px 10px;
  cursor: pointer;
}
.state-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}

/* --- TrInfo: name, meta row, tabs -------------------------------------- */
.info {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
  padding: 20px 24px 0;
  position: sticky;
  top: 0;
  background: var(--color-bg-primary);
  z-index: 1;
}
.info-name {
  min-width: 0;
}
/* S1: the fullname + pager row (measured: 32px, sans, gap 4, copy on
 * hover like their fullname-copy) */
.info-toprow {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  min-height: 32px;
  min-width: 0;
}
.info-fullname {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
/* fix-report-steps task 5 (Allure parity, their test-result-fullname):
   the RAW fullName as ONE mono string after the copy button — no crumb
   trail, no separators. Mono like their Code style (their d.Cy). */
.info-fullname-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
/* the TorCopyButton primitive: revealed on hover/focus for a pointer
 * that can hover; a touch screen has no hover, so at (hover: none) it
 * RESTS visible (fix round P1-3 — the invisible 16px gap) */
.info-copy {
  flex: none;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.info-fullname:hover .info-copy,
.info-copy:focus-visible,
.info-copy:focus-within,
.info-copy[data-state='done'],
.info-copy[data-state='fail'] {
  opacity: 1;
}
@media (hover: none) {
  .info-copy {
    opacity: 1;
  }
}
.info-pager {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
}
.info-pager-btn {
  border: 0;
  background: none;
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  cursor: pointer;
  font-size: var(--tor-text-md);
}
.info-pager-btn:hover:not(:disabled) {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.info-pager-btn:disabled {
  opacity: 0.35;
  cursor: default;
}
.info-name :deep(h1),
.info-name :deep(.preact-island) {
  margin: 0;
  /* user round 15: title ONE LINE — truncate with ellipsis like Awesome */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* [V3-0] the .info-data family (the one-line fact row) moved VERBATIM
 * into ../../styles/detail-chrome.css — the shared detail chrome the
 * defect view adopts (DESIGN-DETAIL-V3 §8, the V3-0 row). */

/* tags row: GitHub-label chips — solid borders, filled, high contrast
 * (bug-4 rework: never dashed, never low-contrast, collapses +N) */
.tags-row {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  flex: 0 1 auto;
  overflow: hidden;
}
/* ITEM 8 (awesome mirror): severity is a plain icon+text row — the
 * chip skin is gone. Only the ICON carries color, per severity, via
 * INTENT tokens (their severity-* classes: blocker=danger-text,
 * critical=warning-text, normal=icon-secondary, minor=primary-text,
 * trivial=success-text). Label: 12px/600 secondary — their exact
 * treatment (measured on the vendored dist + live demo run). */
.severity {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-left: 12px; /* the separator from the status pill (their padding) */
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.severity-icon :deep(svg),
.severity-icon :deep(.preact-island) {
  display: inline-flex;
}
.severity[data-sev='blocker'] .severity-icon {
  color: var(--color-intent-danger-text);
}
.severity[data-sev='critical'] .severity-icon {
  color: var(--color-intent-warning-text);
}
.severity[data-sev='normal'] .severity-icon {
  color: var(--color-icon-secondary, var(--color-text-muted));
}
.severity[data-sev='minor'] .severity-icon {
  color: var(--color-intent-primary-text);
}
.severity[data-sev='trivial'] .severity-icon {
  color: var(--color-intent-success-text);
}
.severity-name {
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.info-duration {
  color: var(--color-text-secondary);
  font-weight: 600;
  font-size: var(--tor-text-sm);
  cursor: default;
}
/* THE HEADER DURATION COMPOSITE (fix-report-steps task 4, the owner's
 * ruling): clock icon + three values — the faded setup/teardown, the
 * BOLD body ("20ms · 12s · 2ms"). The plain bold total stays for docs
 * without any stage timing. */
.info-dur-icon {
  color: var(--color-text-secondary);
}
/* the island is display: contents (TorIcon): the glyph carries the gap */
.info-dur-icon :deep(svg) {
  display: inline-flex;
  margin-right: 2px;
}
.dur-body {
  color: var(--color-text-primary);
  font-weight: 600;
}
.dur-stage,
.dur-sep {
  color: var(--color-text-muted);
  font-weight: 400;
}
.dur-sep {
  padding: 0 2px;
}
/* TrSeverity parity: glyph + bold capitalized text, no box */
/* prev-status dots — Awesome's TrPrevStatuses layout (flex items, 8px/2px
 * connector in the padding gap), but CSS-circle dots instead of the
 * lineShapesDotCircle icon: the icon's stroked circle sat radius-3 in a
 * 24-unit viewBox, so the connector never reached it. Status-colored via
 * currentColor; our one addition is the thicker ring on the current dot. */
.info-history {
  display: flex;
  align-items: center;
  /* CRITICAL: the parent .info-data > * rule applies gap: 6px — this
   * adds 6px BETWEEN our dot items on top of the 8px padding, making
   * the dot-to-dot distance 14px while the connector is only 8px.
   * gap: 0 restores the connector to span the full gap. */
  gap: 0;
}
.info-history-item {
  position: relative;
  display: flex;
  align-items: center;
  cursor: pointer;
}
.info-history-item:not(:first-child) {
  padding-left: 8px;
}
/* the connector fills the padding gap exactly and TOUCHES both dots with
 * zero gap: a plain border-radius dot fills its own box (unlike the
 * lineShapesDotCircle icon, whose stroked circle sat radius-3 inside a
 * 24-unit viewBox — ~6px of built-in padding each side that the line
 * could never reach) */
.info-history-item:not(:first-child):before {
  content: '';
  width: 8px;
  position: absolute;
  height: 2px;
  left: 0;
  top: 0;
  bottom: 0;
  margin: auto;
  background: var(--color-border-medium, var(--color-border-strong));
}
/* the dot: Awesome's lineShapesDotCircle look — an outer RING with a
 * filled INNER DOT (radio-button), tinted by status via currentColor on
 * the hist-status-* classes. A CSS circle has zero internal padding (the
 * icon's stroked circle sat radius-3 in a 24-unit viewBox), so border-box
 * makes the ring's outer edge exactly its box edge and the connector line
 * meets it flush — no gap. */
.info-history-dot {
  box-sizing: border-box;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 2px solid currentColor;
  display: flex;
  align-items: center;
  justify-content: center;
}
/* the inner filled dot */
.info-history-dot::after {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}
/* status colors via currentColor — the ring border inherits */
.hist-status-passed {
  color: var(--color-status-passed-chart, var(--color-status-passed-chart-fill));
}
.hist-status-failed {
  color: var(--color-status-failed-chart, var(--color-status-failed-chart-fill));
}
.hist-status-broken {
  color: var(--color-status-broken-chart, var(--color-status-broken-chart-fill));
}
.hist-status-skipped {
  color: var(--color-status-skipped-chart, var(--color-status-skipped-chart-fill, var(--color-status-skipped-border)));
}
.hist-status-unknown {
  color: var(--color-status-unknown-chart, var(--color-text-muted));
}
/* OUR addition: the current (latest) dot draws a THICKER ring (user call:
 * "not active circle, just larger outer circle border width") */
.info-history-item.current .info-history-dot {
  border-width: 3px;
}

/* [V3-0] the .tabs/.tab/.tabpanel family moved VERBATIM into
 * ../../styles/detail-chrome.css (the shared detail chrome). */
/* the last-runs strip at History's top, a soft rule under it. It reads
 * on the tab's first visit, so its loaded height is held from the start:
 * the rows below never jump when it lands */
.history-lastruns {
  min-height: 101px;
  padding-bottom: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
@media (max-width: 640px) {
  .history-lastruns {
    min-height: 108px;
  }
}
/* the shared strip in the detail: it bleeds to the pane's edges, its
 * first label stands on the panels' own inset. Two classes, so the
 * strip's own rule never wins by load order */
.rp-pane-tabs.detail-strip {
  margin: 0 -24px;
  padding: 0 16px;
  background: transparent;
}
@media (max-width: 640px) {
  .rp-pane-tabs.detail-strip {
    margin: 0 -12px;
    padding: 0 6px;
  }
}

/* sections */
.sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.sec-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.empty-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  padding: 12px 0;
}
/* Awesome's TestStepsEmpty: a tall, centered empty state — big muted icon
 * over a single line, NO section header. Stands in when a result carries
 * no steps or error at all. */
.steps-empty {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  min-height: 320px;
}
.steps-empty-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}
.steps-empty-icon {
  display: inline-flex;
  color: var(--color-text-muted);
}
.steps-empty-icon :deep(.preact-island),
.steps-empty-icon :deep(svg) {
  display: inline-flex;
}
.steps-empty-text {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
/* the top error block (user round 7 redesign): ONE background — the
 * status tint; message and trace render FLAT on it (Awesome's TrError
 * has no inner boxes), compact paddings, the trace separated by its
 * language header strip and capped near the fold */
/* [V3-0] the TOP error block's styles (.err, .err-failed/broken,
 * .err-head, .err-title, the .err :deep() slab rules) moved VERBATIM
 * into ResultErrorBlock.vue — the one error renderer every defect
 * surface adopts (DESIGN-DETAIL-V3 §2). The .body-error legs below
 * stay: the synthetic in-body error step keeps its own mount of
 * TracebackView with the strip actions. */
.body-error :deep(.tbv-body) {
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.body-error :deep(.preact-island pre) {
  margin: 0;
  padding: 0;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs); /* measured: their message/trace is 12px mono */
  background: transparent;
}
/* item 3: the TRACE body is governed by TracebackView's LINE CLIP (~15
 * lines + the "…" row) — no stacked height cap (a scrollbar inside a
 * clipped slab reads as two clip affordances fighting). The MESSAGE
 * (the assert/exception line) keeps a generous containment cap. */
.body-error :deep(.tbv-message pre) {
  max-height: 200px;
}
.body-error :deep(.tbv-body pre) {
  max-height: none;
}
/* the message IS the toggle (TrError): whole block clickable, no button
 * chrome — it reads as the error text until you notice the cursor */
.err-message {
  display: block;
  border: 0;
  background: none;
  padding: 0;
  margin: 0;
  text-align: left;
  cursor: pointer;
  width: 100%;
  min-width: 0;
  border-radius: var(--tor-radius-control);
}
.err-message {
  position: relative;
}
.err-message:hover {
  background: color-mix(in oklab, var(--color-bg-primary) 50%, transparent);
}
.err-message-hint {
  position: absolute;
  right: 8px;
  top: 0;
  bottom: 0;
  display: inline-flex;
  align-items: center;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
  pointer-events: none;
}
.err-message:hover .err-message-hint {
  opacity: 1;
}
.info-pager-btn :deep(.preact-island),
.info-pager-btn :deep(svg) {
  display: inline-flex;
}
/* the trace's language header strip: the separator (user round 7) —
 * glyph + label + highlight/copy/expand actions, quiet, one line */
.err-trace {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.err-trace-head {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 4px;
  border-top: 1px solid var(--color-border-subtle);
  color: var(--color-text-secondary);
}
.err-trace-label {
  font-size: var(--tor-text-xs);
  font-weight: 500;
  white-space: nowrap;
}
.err-trace-actions {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.err-trace-actions :deep(.preact-island) {
  display: inline-flex;
}
/* the stage-group section headers (TrSetup/TrTeardown dropdown parity) */
.steps-sec {
  gap: 4px;
}
.steps-head {
  /* full-width hover/click + the hover arrow on the right (user round 12:
   * same affordance as step rows) */
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  padding: 6px 8px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  cursor: pointer;
  width: 100%;
  max-width: 100%;
}
.steps-head:hover {
  background: var(--tor-chip-bg);
}
.steps-caret {
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
}
.steps-caret :deep(.preact-island),
.steps-caret :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.steps-caret.closed :deep(svg) {
  transform: rotate(-90deg);
}
/* the stage glyph (Awesome: stopwatch / play / flag) */
.steps-head-icon {
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
}
.steps-head-icon :deep(.preact-island),
.steps-head-icon :deep(svg) {
  display: inline-flex;
}
.steps-head-arrow {
  margin-left: auto;
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.steps-head:hover .steps-head-arrow,
.steps-head:focus-visible .steps-head-arrow {
  opacity: 1;
}
.steps-head-arrow :deep(.preact-island),
.steps-head-arrow :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.steps-head[aria-expanded='false'] .steps-head-arrow :deep(svg) {
  transform: rotate(-90deg);
}

.steps-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
}
/* the stage DURATION in the section header (fix-report-steps — a ruling:
  Allure's headers carry only the count; the value uses the vendored
  formatter and reads muted, right of the counter) */
.steps-head-dur {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the header ROW (fix round): the head button + the shared-fixture
   toggle as FLEX SIBLINGS — a button inside a button is invalid HTML
   (interactive content) and Firefox misdispatches the clicks. The
   head keeps its full-width hover/click; the toggle rides the row's
   right edge, aligned with the head's own content. */
.steps-head-row {
  display: flex;
  align-items: center;
  gap: 4px;
}
.steps-head-row .steps-head {
  flex: 1;
  min-width: 0;
  width: auto;
  max-width: none;
}
/* the stage's SUBTREE toggle (fix-report-stage-toggle R2): Allure's own
   ghost IconButton as an island, a SIBLING of the head button — between
   the head and the shared-fixture toggle. The package draws its box (24
   px at size s, the fine-pointer floor) and its :focus-visible ring (L14:
   no ring of ours here); the coarse-pointer floor (44 px) is the shared
   .tor-hit extension on the package's own button (island props), never
   on this host. It stays while the section is closed (design 7), so the
   header row keeps one shape */
.stage-subtree-toggle {
  flex: none;
  display: inline-flex;
  align-items: center;
}
/* the shared-fixture toggle riding the header row (fix-report-steps):
   quiet icon button; pressed = the fixtures are hidden */
.shared-toggle {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.shared-toggle:hover {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.shared-toggle[aria-pressed='true'] {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.shared-toggle :deep(.preact-island),
.shared-toggle :deep(svg) {
  display: inline-flex;
}
/* the empty-state note when EVERY stage of the section is shared and
   hidden — honest, with the one-click restore */
.shared-all-hidden {
  margin: 0;
  padding: 6px 8px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.shared-restore {
  border: 0;
  background: none;
  padding: 0 2px;
  color: var(--color-intent-primary-text);
  text-decoration: underline;
  cursor: pointer;
  font: inherit;
  font-size: var(--tor-text-sm);
}
.steps-body {
  min-width: 0;
}
/* the synthetic body-error step (Awesome's test-level error item):
 * SAME restyle as the overview .err block — full 1px status border on
 * the subtle tint, no side-stripe (ux-overhaul P2). */
.body-error {
  border-radius: var(--tor-radius-control);
  padding: 6px 8px 8px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.body-error.err-failed {
  background: var(--color-status-failed-bg-subtle);
  border: 1px solid var(--color-status-failed-border);
}
.body-error.err-broken {
  background: var(--color-status-broken-bg-subtle);
  border: 1px solid var(--color-status-broken-border);
}
.body-error-head {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  width: 100%;
  border: 0;
  background: none;
  padding: 4px 2px;
  font: inherit;
  text-align: left;
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.body-error-head:hover {
  background: color-mix(in oklab, var(--color-bg-primary) 45%, transparent);
}
/* a decorative glyph in the step rows' 20px caret box: the row's button
 * is its one control */
.body-error-caret {
  flex: none;
  display: inline-flex;
  justify-content: center;
  width: 20px;
  color: var(--color-text-secondary);
}
.body-error-icon {
  flex: none;
  display: inline-flex;
  width: 24px;
  height: 20px;
  align-items: center;
  color: var(--color-text-primary);
}
.body-error-icon :deep(.preact-island),
.body-error-icon :deep(svg) {
  display: inline-flex;
}
/* their Code-size-s row index — same treatment as the step rows' */
.body-error-index {
  flex: none;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  min-width: 12px;
  text-align: center;
}
.body-error-content {
  min-width: 0;
}
.body-error-name {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.body-error :deep(.preact-island pre) {
  margin: 0;
  padding: 2px 6px;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
  background: transparent;
}
.body-error :deep(.tbv-message pre) {
  max-height: 200px;
}
.body-error :deep(.tbv-body pre) {
  max-height: none;
}
.body-error :deep(pre[class*='language-']),
.body-error :deep(pre[class*='language-'] code) {
  background: transparent;
  color: var(--color-text-primary);
}

/* history chip bar (filter + dims context) */
.chipbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}
.chipbar-label,
.chipbar-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.fchip {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 8px;
  cursor: pointer;
}
.fchip.active {
  color: var(--color-text-primary);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.fchip:not(.active):hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.chipbar-sep {
  flex: none;
  width: 1px;
  height: 16px;
  background: var(--color-border-default);
}
/* the client-side token filter (report-v3 item 5): the ONE component's
 * text-mode shell — mono input (it is a query language), grows to fill */
.hfilter-torf {
  flex: 1;
  min-width: 200px;
  max-width: none;
}
.hfilter-torf :deep(.torf-textinput) {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
}
.hfilter-torf :deep(.torf-textinput)::placeholder {
  font-family: var(--tor-font-ui);
  color: var(--color-text-muted);
  /* the pair critic's P2: a clipped placeholder cuts mid-token —
   * ellipsis keeps the hint honest on narrow panes */
  text-overflow: ellipsis;
}
.hclear {
  border: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 1px 4px;
  flex: none;
}
.hclear:hover {
  color: var(--color-link-text-hover);
}
.chipbar-note.hints {
  color: var(--color-text-secondary);
}
/* per-attempt dims (report-v3 item 5): the chosen subset — labels as
 * clickable quick-filter chips (accent when active), run properties as
 * quiet mono chips */
/* THE DEFECT BADGES (fix-defect-surfaces-2 B): the run row's badge
 * cluster — glyph + DFC-short id chips, quiet until hovered; the
 * overflow links the case-scoped registry */
.row-defects {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: 0 1 auto;
  flex-wrap: wrap;
  min-width: 0;
}
.row-defects-more {
  padding: 0 5px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  line-height: 18px;
  white-space: nowrap;
}
.row-defects-more:hover,
.row-defects-more:focus-visible {
  color: var(--color-link-text);
  background: var(--color-control-bg-hover);
}
.row-dims {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  justify-content: flex-end;
}
.dimchip {
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-min);
  line-height: 18px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 220px;
}
button.dimchip.quick {
  cursor: pointer;
}
button.dimchip.quick:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
button.dimchip.quick.active {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}

.atts {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.atts > :deep(*) + :deep(*) {
  border-top: 1px solid var(--color-border-subtle);
}
/* the origin headings of the list */
.atts-origin {
  margin: 0;
  padding: var(--tor-space-3) var(--tor-space-2) var(--tor-space-1);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
}

.metrics-open {
  align-self: flex-start;
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
}

/* retries / history rows */
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
  font-size: var(--tor-text-sm);
}
/* the current run's row wears the ONE shared list-activation style
 * (base.css .tor-row-on — the test-selection law). Review fix round 2:
 * NO private radius — the rounding cut the law's 2px left accent into
 * a curved corner; the row squares up like every law row (only the
 * padding stays, this list's own rhythm) */
.row.current {
  padding: 2px 6px;
}
/* fix-history-matrix: the per-run collapse's toggle — the attempt-count
 * marker (×N + chevron) is itself the affordance; quiet chip grammar */
.row-toggle {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex: none;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  padding: 0 7px;
  cursor: pointer;
  white-space: nowrap;
}
.row-toggle:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.row-toggle-caret {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.row-toggle-caret.open {
  transform: rotate(180deg);
}
/* the expanded earlier attempts: indented under the run's row (past
 * the compare-icon column), a hairline spine tying them to their run,
 * quieter than the run row itself */
.row.sub {
  margin-left: calc(24px + var(--tor-space-3));
  padding-left: var(--tor-space-2);
  border-left: 2px solid var(--color-border-subtle);
  color: var(--color-text-secondary);
}
.row-main {
  flex: 1;
  min-width: 0;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.row-link {
  color: var(--color-link-text);
  text-decoration: none;
}
.row-link:hover {
  color: var(--color-link-text-hover);
}
.row-link.current-run {
  color: var(--color-text-muted);
  cursor: default;
}
.row-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
/* a row with defect chips yields when its pane is too narrow for one
 * line: the later items take the next, and the run's label keeps its own
 * width (basis auto), so its words never stack letter by letter. A long
 * run name wraps inside the first line's room (the compare square and the
 * status icon, 24px each, and their two gaps), never below them */
.rows .row:has(> .row-defects) {
  flex-wrap: wrap;
}
.rows .row:has(> .row-defects) > .row-main {
  flex: 1 1 auto;
  max-width: calc(100% - 48px - 2 * var(--tor-space-3));
}
/* M6 (the compare affordance): the row-hover leg of the state ladder —
 * text-secondary when the ROW hovers (the button's own hover/focus
 * states live in CompareButton and outrank this by specificity) */
.row:hover :deep(.cmp-btn) {
  color: var(--color-text-secondary);
}
/* item 1b: parameter chips are the matrix row's IDENTITY — the same
 * mono chip body as the history dims, promoted to primary text (the
 * values ARE the row; the history dims stay secondary context) */
.dimchip.param {
  color: var(--color-text-primary);
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal) ══
 * The owner's history law ("History does not work, use 3 lines even?",
 * image 3): the one-line flex row squeezed its title column to ZERO
 * width and the run name wrapped per character (250px rows). The
 * compact row is THREE deliberate lines, wrap-based, in DOM order:
 *   line 1  [compare] [icon/letter] [run title …] [defects] [×N]
 *   line 2  duration · date (never squeezed, always readable)
 *   line 3  the label/property chips (when the run carries them)
 * The title clips at the END (ellipsis); the per-character wrap dies
 * (overflow-wrap: anywhere is the desktop nicety that collapsed
 * here). The status ICON stays the glyph here (task 7: the letter swap
 * is retired). */
@media (max-width: 640px) {
  .rows .row {
    flex-wrap: wrap;
    row-gap: 2px;
    column-gap: var(--tor-space-2);
  }
  .row-icon {
    width: 18px;
  }
  .row-main {
    flex: 1 1 50%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    overflow-wrap: normal;
  }
  /* the compact line 1 keeps its title beside the compare square */
  .rows .row:has(> .row-defects) > .row-main {
    flex: 1 1 50%;
    max-width: none;
  }
  .row-meta {
    flex-basis: 100%;
    order: 3;
    white-space: normal;
  }
  .row-dims {
    order: 4;
    flex-basis: 100%;
  }
  .row-toggle {
    order: 2;
  }
  .row.sub {
    margin-left: var(--tor-space-3);
    padding-left: var(--tor-space-1);
  }
  /* THE PADDING DIET (the owner: "too much padding for the test detail
   * view on mobile"): the 24px side rhythm halves, the info block's
   * 20px top drops, every section keeps its hairlines */
  .info {
    padding: 12px 12px 0;
  }
  .chipbar {
    gap: 4px;
  }
  .hfilter-torf {
    min-width: 0;
  }
  /* fix-report-steps task 4 (the owner: "Hide Severity text on mobile"
   * + "On mobile only show Test run duration"): the severity chip keeps
   * its colored icon, the label goes; the header duration composite
   * trims to the BODY value (the bold one) with the clock icon */
  .severity-name {
    display: none;
  }
  .dur-stage,
  .dur-sep {
    display: none;
  }
}

/* an attachment's info and verbs left a phone no room for its name (44
 * wide each under touch): they move to a second line before the name
 * drops under its basis; a row with room lays out on one line */
.detail :deep(.att-row) {
  flex-wrap: wrap;
  justify-content: flex-end;
  row-gap: 0;
}
.detail :deep(.att-main) {
  flex: 1 1 12rem;
}
.detail :deep(.att-row > .att-actions) {
  margin-left: 0;
}
/* ── the coarse pointer (openspec fix-touch-floors) ────────────────
 * The controls wear `.tor-hit`; these rules are the room their 44px
 * bands need, so none takes a neighbour's tap (R3): the rows that are
 * controls stand 44 tall, the lines of chips stand apart, and the list
 * stands off the filter bar (the "×2" toggle's band, and the filter
 * field's, reach into that gap). LAST in this style: the compact tier's
 * own gaps come before and must not undo these. */
@media (pointer: coarse) {
  .chipbar {
    row-gap: var(--tor-space-5);
  }
  .chipbar + .rows {
    margin-top: var(--tor-space-3);
  }
  /* on a phone a row's defect chips wrap to a line of their own, and past
   * two of them the ×N to the next. The chips' bands reach into the compare
   * square's and the run link's above them, and the ×N's into the chips:
   * the lines of a row with chips part by 24px, so each keeps its 44 (G) */
  .rows .row:has(> .row-defects) {
    row-gap: var(--tor-space-6);
  }
  /* no columns chosen: the empty dims' own line would take one gap more */
  .rows .row:has(> .row-defects) > .row-dims:empty {
    display: none;
  }
  /* chips that wrap among themselves: each line keeps its 44px band */
  .row-defects {
    row-gap: calc(var(--tor-space-6) + var(--tor-space-1));
  }
  .steps-head,
  .body-error-head,
  .rows .row {
    min-height: 44px;
  }
  .body-error {
    gap: var(--tor-space-2);
  }
  /* the run link's line: compact clips it for its ellipsis, so the clip
   * box takes the band in as padding and gives it back as margin */
  .row-main {
    padding-block: var(--tor-space-3);
    margin-block: calc(-1 * var(--tor-space-3));
  }
  /* the fixtures toggle and the subtree toggle stand side by side: each
   * 44 wide (R5) */
  .shared-toggle,
  .stage-subtree-toggle :deep(button) {
    min-width: 44px;
  }
  /* History's defect chip: the primitive's 13px is set from the padding
   * box, 16px tall inside the chip's 1px border, so it reaches 42 (measured
   * 43); 14px each way reaches 44 (the primitive's own cure is queued) */
  .rows :deep(.tor-eid-chip.tor-eid-btn)::before {
    inset: -14px -6px;
  }
}
</style>
