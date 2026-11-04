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
 *                   Awesome's TrStatus uses; replaces the old StatusLabel
 *                   pill whose failed skin rendered a flag "ribbon"),
 *                   severity + flaky Tag islands, bold duration with the
 *                   full-date tooltip, left-border separators.
 *   TrTabs parity   tab labels carry Counter islands (History/Retries/
 *                   Metrics/Attachments) — counts on every tab.
 *   TrOverview      top error block FIRST (status-tinted bg + 2px left
 *   parity          accent bar — TrError's exact treatment), then
 *                   Parameters and Labels as collapsible key-value
 *                   MetadataSections (NOT chips — the sonnet critique's
 *                   #2: solid info-blue pills dominated the panel), then
 *                   links, then the three stage groups as collapsible
 *                   section headers over Awesome-style step rows.
 *
 * D0.4 tabs stay ours: Overview / History / Retries / Metrics /
 * Attachments (History = case attempts across testruns with the D6
 * dimension chips; Metrics = the case's series per metric ref, echarts
 * through the shared wrapper — THIS result highlighted). One
 * implementation, three mounts (D0.4): the results pane, the report
 * dialog, and the testorama report style render THIS component; the
 * compare page renders it inline as the embeddable surface.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { h as ph } from 'preact'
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
import { absTime, humanDuration, relTime, stripAnsi } from '@/lib/format'
import { normalizeGroups } from '@/lib/metricCharts'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter, Heading, IconButton, StatusLabel, SvgIcon, Tag, TreeItemIcon, allureIcons } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { reapplyTheme } from '@/composables/useTheme'
import MetricPlot from '@/components/MetricPlot.vue'
import TorIcon from '@/components/TorIcon.vue'
import { fetchResultDoc } from './resultDoc'
import AttachmentChip from './AttachmentChip.vue'
import LangIcon from './LangIcon.vue'
import MetadataSection from './MetadataSection.vue'
import StepRows from './StepRows.vue'
import DescriptionSection from './DescriptionSection.vue'
import { expansionOf } from './stepExpansion'

// The /core import above evaluates the design system's theme module,
// which writes data-theme on <html> at import time (its own storage key,
// default light) — re-assert OUR theme so the app stays the single
// writer (useTheme.ts header). Module eval order: this body runs after
// the import side effect, so this wins the one-shot stomp.
reapplyTheme()

const props = withDefaults(
  defineProps<{
    project: string
    testrunId: string
    result: ResultItem
    /** breadcrumb pager context (the vendored pane's header row — S1):
     *  supplied by list-aware hosts (the compare harness, the style view);
     *  absent in bare embeds */
    neighbors?: { prev?: ResultItem; next?: ResultItem; index: number; total: number }
  }>(),
  { neighbors: undefined },
)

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
    const data = await fetchResultDoc(props.testrunId, props.result.id)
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
})

// --- tabs (D0.4) — Counter badges on every tab (TrTabs parity) ----------------

type Tab = 'overview' | 'history' | 'matrix' | 'retries' | 'metrics' | 'attachments'
const TABS: { key: Tab; label: string }[] = [
  { key: 'overview', label: 'Overview' },
  { key: 'history', label: 'History' },
  { key: 'matrix', label: 'Matrix' },
  { key: 'retries', label: 'Retries' },
  { key: 'metrics', label: 'Metrics' },
  { key: 'attachments', label: 'Attachments' },
]
const activeTab = ref<Tab>('overview')

const historyCount = computed(() => doc.value?.history?.length ?? 0)
const retriesCount = computed(() => doc.value?.retries?.length ?? 0)
const attachmentsCount = computed(() => allAttachments.value.length)
const metricsCount = computed(() => doc.value?.testorama?.metrics?.length ?? 0)

function tabCount(key: Tab): number {
  switch (key) {
    case 'history': return historyCount.value
    case 'matrix': return matrixRows.value.length
    case 'retries': return retriesCount.value
    case 'metrics': return metricsCount.value
    case 'attachments': return attachmentsCount.value
    default: return 0
  }
}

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

/** the FULLNAME breadcrumb (S1): suite#test — their header row carries it
 * with a one-click copy */
const fullName = computed(() => doc.value?.fullName || '')

/** the breadcrumb trail (round 14): Report › …crumbs — from the doc's
 *  breadcrumbs (falls back to the fullname's suite#test split) */
const breadcrumbTrail = computed(() => {
  const crumbs = (doc.value?.breadcrumbs ?? []).flat().filter(Boolean)
  if (crumbs.length) return ['Report', ...crumbs]
  if (fullName.value.includes('#')) return ['Report', ...fullName.value.split('#')]
  return fullName.value ? ['Report', fullName.value] : []
})
async function copyFullName() {
  try {
    if (fullName.value) await navigator.clipboard.writeText(fullName.value)
  } catch {
    /* clipboard unavailable — silent */
  }
}

const emit = defineEmits<{ navigate: [resultId: string] }>()

/** TrStatus parity: icon + capitalized text, status-tinted */
const statusLabel = computed(() => {
  const s = doc.value?.status ?? 'unknown'
  return s.charAt(0).toUpperCase() + s.slice(1)
})

/** severity from the labels (Awesome: labels.find(severity) ?? 'normal') */
const severity = computed(() => doc.value?.groupedLabels?.severity?.[0] ?? '')

/** TrSeverity parity: glyph + bold capitalized text — no box (the old
 * neutral-light Tag read as a debug marker; sonnet+opus critiques) */
const SEVERITY_ICONS: Record<string, string> = {
  blocker: 'line-arrows-chevron-up-double',
  critical: 'line-arrows-chevron-up',
  normal: 'line-general-equal',
  minor: 'line-arrows-chevron-down',
  trivial: 'line-arrows-chevron-down-double',
}
const severityIcon = computed(
  () => SEVERITY_ICONS[severity.value.toLowerCase()] ?? 'line-general-x-close',
)
const severityLabel = computed(() => severity.value.charAt(0).toUpperCase() + severity.value.slice(1))

/** prev-status DOTS (Awesome's TrPrevStatuses): the case's recent
 *  outcomes, oldest → newest, rightmost = latest. Rendered at the END of
 *  the meta row (user call — Awesome places them right after the status
 *  pill; ours read better as a trailing trend). */
/** stage durations: summed step timings WHEN the doc carries them (the
 *  current synthesis drops step start/stop — server pickup; renders
 *  nothing until then, exactly like Awesome's honest "unknown") */
function stageDuration(steps: ViewerStep[]): number {
  let total = 0
  for (const s of steps ?? []) {
    const st = (s as ViewerStep & { start?: number; stop?: number }).start
    const sp = (s as ViewerStep & { start?: number; stop?: number }).stop
    if (typeof st === 'number' && typeof sp === 'number' && sp > st) total += sp - st
    total += stageDuration(s.steps ?? [])
  }
  return total
}
const setupDuration = computed(() => {
  const ms = stageDuration(setupSteps.value)
  return ms > 0 ? humanDuration(ms) : ''
})
const teardownDuration = computed(() => {
  const ms = stageDuration(teardownSteps.value)
  return ms > 0 ? humanDuration(ms) : ''
})

const HISTORY_DOTS = 6
const historyDots = computed(() => {
  const h = [...(doc.value?.history ?? [])].sort((a, b) => a.timestamp - b.timestamp)
  return h.slice(-HISTORY_DOTS).map((x) => ({ id: x.id, status: x.status }))
})

/** a selection change resets the tab (opus #6: the tab used to persist
 * across results — a failed test could open on its empty Attachments
 * tab while its error block sat invisible on Overview) */
watch(
  () => props.result.id,
  () => {
    activeTab.value = 'overview'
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

/** ...and one step BETTER than Awesome (user call): when the trace's
 *  language is recognizable AND it carries no markup, prism-highlight it
 *  with its devicon glyph — a python traceback reads as python, a JS
 *  stack as javascript. Structural markers first, then file-extension
 *  frames (LangIcon carries the matching 18-glyph set). */
const traceOpen = ref(false)
/** syntax switch for the trace (user round 7: source button only where a
 * rendered view exists — for traces the toggle is highlight on/off) */
const traceHighlight = ref(true)
const traceModal = ref(false)
function openTraceModal() {
  traceOpen.value = true
  traceModal.value = true
}
async function copyTrace() {
  try {
    await navigator.clipboard.writeText(errorTrace.value)
  } catch {
    /* clipboard unavailable — silent */
  }
}
function onTraceModalKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && traceModal.value) traceModal.value = false
}
onMounted(() => window.addEventListener('keydown', onTraceModalKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onTraceModalKey))
const TRACE_STRUCTURAL: [re: RegExp, lang: string][] = [
  [/^\s*Traceback \(most recent call last\):/m, 'python'],
  [/^\s+File "[^"]+", line \d+/m, 'python'],
  [/^E\s+\S/m, 'python'], // pytest E-prefixed assertion lines
  [/^goroutine \d+ \[running\]:/m, 'go'],
  [/^thread '[^']+' panicked at/m, 'rust'],
  [/^\s*Caused by: /m, 'java'],
  [/^\s*Exception in thread/m, 'java'],
  [/^Unhandled exception\. .*\.cs:\d+/m, 'csharp'],
  [/^\s+at .* in .*:line \d+/m, 'csharp'],
]
const TRACE_BY_EXT: [re: RegExp, lang: string][] = [
  [/\.tsx?:\d+(?::\d+)?/m, 'typescript'],
  [/\.jsx?:\d+(?::\d+)?/m, 'javascript'],
  [/\.kt\b[^\n]*:\d+/m, 'kotlin'],
  [/\.swift:\d+:\d+/m, 'swift'],
  [/\.scala:\d+/m, 'scala'],
  [/\.rb:\d+:in /m, 'ruby'],
  [/\.php\(?\d+\)?:/m, 'php'],
  [/\.cs:line \d+/m, 'csharp'],
  [/\.go:\d+/m, 'go'],
  [/\.rs:\d+/m, 'rust'],
  [/\.py:\d+/m, 'python'],
  [/\.java:\d+/m, 'java'],
  [/\.(?:c|cc|cpp|h|hpp):\d+/m, 'cplusplus'],
  [/\.exs?:\d+/m, 'elixir'],
  [/\.pl line \d+/m, 'perl'],
  [/\.[rR]:\d+/m, 'r'],
  [/\.dart:\d+/m, 'dart'],
  [/^\s+at [\w$.<>]+\s+\([^)]+:\d+:\d+\)/m, 'javascript'],
  [/^\s+at [\w$]+\.[\w$.]+\([^)]*\.\w+:\d+\)/m, 'java'],
]
const traceLang = computed(() => {
  const t = errorTrace.value
  if (!t || /<[a-z!/]/i.test(t)) return '' // markup-ish: plain text only
  for (const [re, lang] of [...TRACE_STRUCTURAL, ...TRACE_BY_EXT]) if (re.test(t)) return lang
  return ''
})
const traceIslandProps = computed(() => ({
  children: ph(
    'code',
    { class: traceHighlight.value && traceLang.value ? `language-${traceLang.value}` : 'language-text' },
    errorTrace.value,
  ),
}))

async function copyError() {
  try {
    await navigator.clipboard.writeText(errorTrace.value || errorMessage.value)
  } catch {
    /* clipboard unavailable (insecure context) — silent */
  }
}

/** the tag-kind labels — extracted from the metadata into TAG CHIPS
 *  near the title (awesome's tags row; user order: tags render as actual
 *  tags, not buried under Labels) */
const tags = computed(() => doc.value?.groupedLabels?.tag ?? [])

/** TrMetadata parity: grouped labels as key → values rows — minus the
 *  kinds promoted out of the metadata list (tag → chips, severity → its
 *  own header treatment) */
const labelRows = computed(() => {
  const g = doc.value?.groupedLabels ?? {}
  return Object.entries(g)
    .filter(([name]) => name !== 'tag' && name !== 'severity')
    .map(([name, values]) => ({ name, values }))
})

/** TrParameters parity: parameters as key → value rows */
const paramRows = computed(() =>
  (doc.value?.parameters ?? []).map((p) => ({ name: p.name, values: [String(p.value ?? '')] })),
)

/** only http(s) links become anchors (ingested link urls are user
 *  input — review F6: startsWith would admit httpx: schemes) */
function isHttpUrl(u: string): boolean {
  return /^https?:\/\//.test(u)
}

// --- the three stage groups (D0.4: first-class, collapsible sections) ----------

/** the per-result expansion store (stepExpansion.ts — the awesome port):
 *  keyed by the RESULT's identity so state survives switching results */
const resultUid = computed(() => `${props.testrunId}:${props.result.id}`)
const expansion = computed(() => expansionOf(resultUid.value))

/** the stage-header TRI-STATE (awesome's getNextSubtreeToggleState):
 *  collapsed → first-level-only → all|none (alternating, remembered) → …
 *  'none' closes the section; roots honor their failed-path defaults on 'first'.
 *  The SECTION is the stage root: while it is hidden the subtree reads
 *  collapsed-all, whatever the store remembers. */
function stageToggle(stageId: string, steps: ViewerStep[], sectionOpen: boolean): boolean {
  if (!sectionOpen) {
    expansion.value.applyStage(stageId, steps, 'first')
    return true
  }
  const next = expansion.value.nextStageState(stageId, steps)
  expansion.value.applyStage(stageId, steps, next)
  // the section stays open unless the cycle landed on 'none' (their
  // collapse-all includes the stage root)
  return next !== 'none'
}

const setupOpen = ref(false)
const testOpen = ref(false)
const teardownOpen = ref(false)

const setupSteps = computed(() => doc.value?.setup ?? [])
const testSteps = computed(() => doc.value?.steps ?? [])
const teardownSteps = computed(() => doc.value?.teardown ?? [])

function stepCount(steps: ViewerStep[]): number {
  return steps.reduce((n, s) => n + 1 + stepCount(s.steps ?? []), 0)
}

// --- the attachments tab: EVERY attachment of the result, one list ------------

interface FlatAttachment {
  link: ViewerAttachmentLink
  /** where the ref lives (grouping hint in the list) */
  origin: 'result' | 'setup' | 'steps' | 'teardown'
}

function walkAttachmentSteps(steps: ViewerStep[] | undefined, out: FlatAttachment[], origin: FlatAttachment['origin']) {
  for (const s of steps ?? []) {
    if (s.type === 'attachment' && s.link) out.push({ link: s.link, origin })
    walkAttachmentSteps(s.steps, out, origin)
  }
}

const allAttachments = computed<FlatAttachment[]>(() => {
  const out: FlatAttachment[] = []
  for (const a of doc.value?.attachments ?? []) out.push({ link: a.link, origin: 'result' })
  walkAttachmentSteps(doc.value?.setup, out, 'setup')
  walkAttachmentSteps(doc.value?.steps, out, 'steps')
  walkAttachmentSteps(doc.value?.teardown, out, 'teardown')
  const seen = new Set<string>()
  return out.filter((a) => {
    if (seen.has(a.link.id)) return false
    seen.add(a.link.id)
    return true
  })
})

// --- the history tab (OURS, D6 dimension chips, server-side filters) ----------

const historyRows = ref<HistoryItem[]>([])
const historyLoading = ref(false)
const historyError = ref('')
const historyStatusFilter = ref<Set<string>>(new Set())
let hseq = 0

/** the D6 dimension vocabulary of THIS result: labels + parameters + the
 *  env label — displayed as chips. The FILTERABLE subset drives the
 *  server-side filter (status — a first-class results filter key); label/
 *  param/env KEY filters are not in the results filter vocabulary yet
 *  (ledgered in tasks.md — needs internal/query work, another lane). */
const dimensionChips = computed(() => {
  const d = doc.value
  if (!d) return [] as { text: string; kind: 'label' | 'param' | 'env' }[]
  const out: { text: string; kind: 'label' | 'param' | 'env' }[] = []
  for (const l of d.labels ?? []) {
    if (l.name === 'env') out.push({ text: `env: ${l.value}`, kind: 'env' })
  }
  for (const l of d.labels ?? []) {
    if (l.name !== 'env') out.push({ text: `${l.name}: ${l.value}`, kind: 'label' })
  }
  for (const p of d.parameters ?? []) {
    out.push({ text: `${p.name}: ${String(p.value ?? '')}`, kind: 'param' })
  }
  return out
})

const historyFilter = computed(() => {
  const statuses = [...historyStatusFilter.value]
  // RSQL grammar (internal/query/rsql.go): ';' ANDs (binds tighter), ','
  // ORs — a result has ONE status, so ANDing two statuses matches zero
  // rows. Multi-chip = OR (review F1: the ';' join silently emptied the
  // History list whenever two chips were active).
  return statuses.map((s) => `status==${s}`).join(',')
})

async function loadHistory() {
  const mySeq = ++hseq
  const caseId = doc.value?.testorama?.caseId ?? props.result.caseId
  if (!caseId) {
    historyRows.value = []
    return
  }
  historyLoading.value = true
  historyError.value = ''
  try {
    const env = await api<ListEnvelope<HistoryItem>>(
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

watch([activeTab, historyFilter], ([tab]) => {
  if (tab === 'history') void loadHistory()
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

async function loadMatrix() {
  const mySeq = ++xseq
  const fullName = doc.value?.fullName || props.result.fullName
  if (!fullName) {
    matrixRows.value = []
    return
  }
  matrixLoading.value = true
  matrixError.value = ''
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}/results`,
      { params: { limit: 100, order: 'created:desc', filter: `full_name==${rsqlQuote(fullName)}` } },
    )
    if (mySeq !== xseq) return
    matrixRows.value = (env.data ?? []).filter((r) => r.id !== props.result.id && !r.retryOf)
  } catch (err) {
    if (mySeq !== xseq) return
    matrixError.value = (err as Error).message
  } finally {
    if (mySeq === xseq) matrixLoading.value = false
  }
}

watch([activeTab, () => [props.project, props.testrunId, props.result.id]], ([tab]) => {
  if (tab === 'matrix') void loadMatrix()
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
    class="detail"
    data-testid="composed-result-detail"
  >
    <!-- loading / error states (never an endless spinner without words) -->
    <div
      v-if="loading"
      class="state"
      aria-busy="true"
      data-testid="composed-loading"
    >
      <span
        class="tor-live-dot"
        aria-hidden="true"
      /> loading test detail…
    </div>
    <div
      v-else-if="error"
      class="state error"
      role="alert"
      data-testid="composed-error"
    >
      <TorIcon
        name="alert"
        :size="15"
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
        <!-- S1: the fullname breadcrumb + prev/next pager (the vendored
             pane's header row — hosts without list context omit the pager) -->
        <div
          v-if="fullName || neighbors"
          class="info-toprow"
        >
          <span
            v-if="fullName"
            class="info-fullname"
            :title="fullName"
          >
            <PreactIsland
              class="info-crumb-home"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineGeneralHomeLine, size: 's' }"
            />
            <template
              v-for="(crumb, ci) in breadcrumbTrail"
              :key="ci"
            >
              <span
                v-if="ci > 0"
                class="info-crumb-sep"
                aria-hidden="true"
              >/</span>
              <span
                class="info-crumb"
                :title="crumb"
              >{{ crumb }}</span>
            </template>
            <button
              type="button"
              class="info-copy"
              title="Copy full name"
              aria-label="Copy full name"
              data-testid="fullname-copy"
              @click="copyFullName"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineGeneralCopy3, size: 'xs' }"
              />
            </button>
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
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronUp, size: 'xs' }"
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
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 'xs' }"
              />
            </button>
          </span>
        </div>
        <PreactIsland
          class="info-name"
          :comp="Heading"
          :island-props="{ tag: 'h1', size: 's', children: heading }"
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
              :title="d.status"
              role="link"
              tabindex="0"
              @click="d.id !== result.id && $router.push({ name: 'testrun-detail', params: { project: project, testrunId: testrunId }, query: { result: d.id } })"
            >
              <span
                class="info-history-dot"
                :class="`hist-status-${d.status}`"
                aria-hidden="true"
              />
            </span>
          </span>
          <span
            v-if="severity"
            class="info-severity"
            :title="`Severity: ${severity}`"
          >
            <PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: severityIcon, size: 's' }"
            />
            <span class="info-severity-text">{{ severityLabel }}</span>
          </span>
          <PreactIsland
            v-if="doc.flaky"
            :comp="Tag"
            :island-props="{ skin: 'warning-light', children: 'flaky' }"
          />
          <!-- tags row (report-UX slice 4): the tag-kind labels as actual
               tag chips next to the title — awesome's placement, not buried
               in the metadata list -->
          <span
            v-if="tags.length"
            class="tags-row"
            data-testid="result-tags"
          >
            <PreactIsland
              v-for="t in tags"
              :key="t"
              :comp="Tag"
              :island-props="{ skin: 'neutral-light', children: t }"
            />
          </span>
          <span
            class="info-duration tor-nums"
            :title="fullDate"
          >{{ timing }}</span>
          <!-- stage durations (user layout): icon + dimmed time; rendered
               the moment the doc carries stage timings (server pickup —
               allure2 container stages have start/stop, the synthesized
               doc does not carry them yet) -->
          <span
            v-if="setupDuration"
            class="info-stage tor-nums"
            title="Set up duration"
          >
            <PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineTimeClockStopwatch, size: 's' }"
            />{{ setupDuration }}
          </span>
          <span
            v-if="teardownDuration"
            class="info-stage tor-nums"
            title="Tear down duration"
          >
            <PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineHelpersFlag, size: 's' }"
            />{{ teardownDuration }}
          </span>
        </div>

        <!-- the description (report-UX slice 3): free markdown under the
             title; clamp + fullscreen for long docs. Dark until the
             synthesized doc carries `description` (reports lane pickup). -->
        <DescriptionSection :description="doc?.description" />

        <!-- tab bar (D0.4) with Counter badges (TrTabs parity) -->
        <div
          class="tabs"
          role="tablist"
          aria-label="Test detail sections"
        >
          <button
            v-for="t in TABS"
            :key="t.key"
            class="tab"
            type="button"
            role="tab"
            :aria-selected="activeTab === t.key"
            :data-testid="`detail-tab-${t.key}`"
            @click="activeTab = t.key"
          >
            <span class="tab-label">{{ t.label }}</span>
            <PreactIsland
              v-if="tabCount(t.key) > 0"
              :comp="Counter"
              :island-props="{ count: tabCount(t.key), size: 's' }"
            />
          </button>
        </div>
      </header>

      <!-- OVERVIEW: error → parameters → labels → links → stage groups → metrics -->
      <div
        v-if="activeTab === 'overview'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-overview"
      >
        <!-- the top error block FIRST (TrOverview order) with TrError's
             interaction: header (bold status-colored title + copy), the
             MESSAGE is the toggle, the TRACE renders only once opened (or
             when there is no message) — prism-highlighted when its
             language is recognizable (one better than Awesome) -->
        <section
          v-if="failed && (errorMessage || errorTrace)"
          class="err"
          :class="`err-${doc.status}`"
          aria-label="Error"
          data-testid="composed-error-block"
        >
          <div class="err-head">
            <span
              class="err-title"
              :class="`err-title-${doc.status}`"
            >Error</span>
            <span class="err-head-actions">
              <span
                v-if="errorTrace"
                title="Copy error"
              >
                <PreactIsland
                  :comp="IconButton"
                  :island-props="{ icon: allureIcons.lineGeneralCopy3, style: 'ghost', size: 's', iconSize: 's', onClick: copyError }"
                />
              </span>
              <span
                v-if="errorTrace"
                title="Open error fullscreen (message + trace)"
              >
                <PreactIsland
                  :comp="IconButton"
                  :island-props="{ icon: allureIcons.lineLayoutsMaximize2, style: 'ghost', size: 's', iconSize: 's', onClick: openTraceModal }"
                />
              </span>
            </span>
          </div>
          <button
            v-if="errorMessage"
            type="button"
            class="err-message"
            :aria-expanded="traceOpen"
            data-testid="err-message-toggle"
            @click="traceOpen = !traceOpen"
          >
            <PreactIsland
              :comp="CodeViewer"
              :island-props="{ code: errorMessage }"
            />
            <span
              class="err-message-hint"
              aria-hidden="true"
            >{{ traceOpen ? '▾ hide trace' : '▸ show trace' }}</span>
          </button>
          <!-- the trace: flat on the tint (NO inner box — user round 7:
               one background only), separated by the compact LANGUAGE
               header strip carrying the glyph + copy + expand -->
          <div
            v-if="errorTrace && (traceOpen || !errorMessage)"
            class="err-trace"
            data-testid="code-block"
          >
            <div class="err-trace-head">
              <LangIcon
                v-if="traceLang"
                :lang="traceLang"
                :size="12"
              />
              <span class="err-trace-label">Stack trace<template v-if="traceLang">
                · {{ traceLang }}
              </template></span>
              <span
                class="err-trace-actions"
              >
                <span
                  v-if="traceLang"
                  :title="traceHighlight ? 'Syntax highlight on — click for plain text' : 'Plain text — click for syntax highlight'"
                >
                  <PreactIsland
                    :comp="IconButton"
                    :island-props="{ icon: allureIcons.lineDevCodeSquare, style: 'ghost', size: 's', iconSize: 's', isActive: traceHighlight, onClick: () => (traceHighlight = !traceHighlight) }"
                  />
                </span>
              </span>
            </div>
            <PreactIsland
              :comp="CodeViewer"
              :island-props="traceIslandProps"
            />
          </div>
        </section>

        <!-- trace fullscreen (same overlay pattern as attachments) -->
        <Teleport to="body">
          <div
            v-if="traceModal"
            class="att-modal"
            data-testid="trace-modal"
            role="dialog"
            aria-modal="true"
            aria-label="Stack trace"
            @click.self="traceModal = false"
          >
            <div class="att-modal-panel">
              <header class="att-modal-head">
                <LangIcon
                  v-if="traceLang"
                  :lang="traceLang"
                  :size="14"
                />
                <span class="att-modal-name">Stack trace · {{ heading }}</span>
                <span
                  v-if="traceLang"
                  class="att-mime"
                >{{ traceLang }}</span>
                <span class="att-modal-actions">
                  <span title="Copy stack trace">
                    <PreactIsland
                      :comp="IconButton"
                      :island-props="{ icon: allureIcons.lineGeneralCopy3, style: 'ghost', size: 's', iconSize: 's', onClick: copyTrace }"
                    />
                  </span>
                  <span title="Close (Esc)">
                    <PreactIsland
                      :comp="IconButton"
                      :island-props="{ icon: allureIcons.lineGeneralXClose, style: 'ghost', size: 's', iconSize: 's', onClick: () => (traceModal = false) }"
                    />
                  </span>
                </span>
              </header>
              <div class="att-modal-body">
                <PreactIsland
                  class="att-modal-code"
                  :comp="CodeViewer"
                  :island-props="traceIslandProps"
                />
              </div>
            </div>
          </div>
        </Teleport>

        <!-- parameters + labels: collapsible key-value sections -->
        <MetadataSection
          v-if="paramRows.length"
          title="Parameters"
          :rows="paramRows"
          data-testid="composed-parameters"
        />
        <MetadataSection
          v-if="labelRows.length"
          title="Labels"
          :rows="labelRows"
          data-testid="composed-properties"
        />

        <section
          v-if="doc.links?.length"
          class="sec links-sec"
          aria-label="Links"
        >
          <div class="chips">
            <template
              v-for="l in doc.links"
              :key="`${l.name}-${l.url}`"
            >
              <a
                v-if="isHttpUrl(l.url)"
                class="link-chip"
                :href="l.url"
                target="_blank"
                rel="noopener noreferrer"
              >{{ l.name || l.url }}</a>
              <span
                v-else
                class="link-chip inert"
                :title="'non-http link not made clickable'"
              >{{ l.name || l.url }}</span>
            </template>
          </div>
        </section>

        <!-- the three stage groups: collapsible section headers over
             Awesome-style step rows (attachments render inline) -->
        <section
          v-if="setupSteps.length"
          class="sec steps-sec"
          aria-label="Set up"
          data-testid="composed-setup"
        >
          <button
            type="button"
            class="steps-head"
            :aria-expanded="setupOpen"
            @click="setupOpen = stageToggle('setup', setupSteps, setupOpen)"
          >
            <span
              class="steps-caret"
              aria-hidden="true"
              :class="{ closed: !setupOpen }"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
              />
            </span>
            <PreactIsland
              class="steps-head-icon"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineTimeClockStopwatch, size: 's' }"
            />
            <span class="steps-title">Set up</span>
            <span
              class="steps-head-arrow"
              aria-hidden="true"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
              />
            </span>
            <PreactIsland
              :comp="Counter"
              :island-props="{ count: stepCount(setupSteps), size: 's' }"
            />
          </button>
          <div
            v-if="setupOpen"
            class="steps-body"
          >
            <StepRows
              :steps="setupSteps"
              :testrun-id="testrunId"
              :result-id="result.id"
              :result-uid="resultUid"
            />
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
          <button
            type="button"
            class="steps-head"
            :aria-expanded="testOpen"
            @click="testOpen = stageToggle('body', testSteps, testOpen)"
          >
            <span
              class="steps-caret"
              aria-hidden="true"
              :class="{ closed: !testOpen }"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
              />
            </span>
            <PreactIsland
              class="steps-head-icon"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineHelpersPlayCircle, size: 's' }"
            />
            <span class="steps-title">Test body</span>
            <span
              class="steps-head-arrow"
              aria-hidden="true"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
              />
            </span>
            <PreactIsland
              v-if="testSteps.length"
              :comp="Counter"
              :island-props="{ count: stepCount(testSteps), size: 's' }"
            />
          </button>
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
            />
            <!-- Awesome's TestLevelErrorItem (user round 9: a failed test
                 with no steps still shows Test body 1 — the error AS the
                 body, amber-left block) -->
            <div
              v-else
              class="body-error"
              :class="`err-${doc.status}`"
              data-testid="body-error"
            >
              <div class="body-error-head">
                <PreactIsland
                  :comp="TreeItemIcon"
                  :island-props="{ status: doc.status }"
                />
                <span class="body-error-name">{{ errorMessage || 'Error' }}</span>
              </div>
              <PreactIsland
                v-if="errorTrace"
                :comp="CodeViewer"
                :island-props="traceIslandProps"
              />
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
            <PreactIsland
              class="steps-empty-icon"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineDevCodeSquare, size: 'xl' }"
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
          <button
            type="button"
            class="steps-head"
            :aria-expanded="teardownOpen"
            @click="teardownOpen = stageToggle('teardown', teardownSteps, teardownOpen)"
          >
            <span
              class="steps-caret"
              aria-hidden="true"
              :class="{ closed: !teardownOpen }"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
              />
            </span>
            <PreactIsland
              class="steps-head-icon"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineHelpersFlag, size: 's' }"
            />
            <span class="steps-title">Tear down</span>
            <span
              class="steps-head-arrow"
              aria-hidden="true"
            >
              <PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
              />
            </span>
            <PreactIsland
              :comp="Counter"
              :island-props="{ count: stepCount(teardownSteps), size: 's' }"
            />
          </button>
          <div
            v-if="teardownOpen"
            class="steps-body"
          >
            <StepRows
              :steps="teardownSteps"
              :testrun-id="testrunId"
              :result-id="result.id"
              :result-uid="resultUid"
            />
          </div>
        </section>

        <!-- NOTE (user call): NO metrics section on the Overview — the
             Metrics TAB is the surface (attachment-driven custom metric
             cards land later); the tab badge carries the count -->
      </div>

      <!-- HISTORY: the case's attempts across testruns (OURS) -->
      <div
        v-else-if="activeTab === 'history'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-history"
      >
        <div
          class="chipbar"
          aria-label="History filters"
        >
          <span class="chipbar-label">filter:</span>
          <button
            v-for="s in STATUS_CHIPS"
            :key="s"
            class="fchip"
            type="button"
            :class="{ active: historyStatusFilter.has(s), [s]: true }"
            :aria-pressed="historyStatusFilter.has(s)"
            :data-testid="`history-chip-${s}`"
            @click="toggleStatusChip(s)"
          >
            {{ s }}
          </button>
          <span
            class="chipbar-note"
            title="label/param/env key filters are not in the results filter vocabulary yet — ledgered"
          >dims:</span>
          <span class="chips">
            <PreactIsland
              v-for="c in dimensionChips.slice(0, 8)"
              :key="c.text"
              :comp="Tag"
              :island-props="{ skin: c.kind === 'param' ? 'secondary' : 'neutral', children: c.text }"
            />
          </span>
        </div>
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
          v-else-if="historyRows.length"
          class="rows"
          data-testid="composed-history"
        >
          <li
            v-for="h in historyRows"
            :key="h.id"
            class="row"
            :class="{ current: h.id === result.id }"
          >
            <span
              class="row-icon"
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
                v-if="h.testrun?.id && h.id !== result.id"
                class="row-link tor-mono"
                :to="{ name: 'testrun-detail', params: { project: project, testrunId: h.testrun.id } }"
              >{{ h.testrun.title || h.testrun.externalRef || h.testrun.id.slice(0, 14) }}</router-link>
              <span
                v-else
                class="row-link current-run"
              >this testrun</span>
            </span>
            <span class="row-meta tor-nums">{{ humanDuration(h.duration) }} · {{ relTime(h.createdAt) }}</span>
            <router-link
              v-if="h.id !== result.id"
              class="row-compare"
              :to="{ name: 'compare-results', params: { project: project }, query: { left: result.id, leftRun: testrunId, right: h.id, rightRun: h.testrun?.id || testrunId } }"
              title="Compare this result with the current one"
            >vs</router-link>
          </li>
        </ul>
        <p
          v-else
          class="empty-note"
        >
          No prior history for this case.
        </p>
      </div>

      <!-- MATRIX: same-testrun parameter siblings (add-result-compare's
           "same-run param siblings" pairing — matrix combos share a
           fullName inside one run; each row's name carries its combo) -->
      <div
        v-else-if="activeTab === 'matrix'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-matrix"
      >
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
        <ul
          v-else-if="matrixRows.length"
          class="rows"
          data-testid="composed-matrix"
        >
          <li
            v-for="m in matrixRows"
            :key="m.id"
            class="row"
          >
            <span
              class="row-icon"
              :title="m.status"
              :aria-label="m.status"
            >
              <PreactIsland
                :comp="TreeItemIcon"
                :island-props="{ status: m.status }"
              />
            </span>
            <span class="row-main">
              <span class="row-link tor-mono">{{ m.name || m.fullName || m.id }}</span>
            </span>
            <span class="row-meta tor-nums">{{ humanDuration(m.duration) }} · seq {{ m.seq }}</span>
            <router-link
              class="row-compare"
              :to="{ name: 'compare-results', params: { project: project }, query: { left: result.id, right: m.id, run: testrunId } }"
              :title="`Compare this parameter combination with ${result.name || result.id}`"
              :data-testid="`matrix-vs-${m.id}`"
            >vs</router-link>
          </li>
        </ul>
        <p
          v-else
          class="empty-note"
        >
          No other parameter combinations of this test in this testrun.
        </p>
      </div>

      <!-- RETRIES: the same-testrun attempt chain -->
      <div
        v-else-if="activeTab === 'retries'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-retries"
      >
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
      </div>

      <!-- METRICS: full plots per metric ref -->
      <div
        v-else-if="activeTab === 'metrics'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-metrics"
      >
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
            :to="{ name: 'case-metrics', params: { project: project, caseId: doc.testorama?.caseId ?? result.caseId } }"
          >View full series →</router-link>
        </template>
        <p
          v-else
          class="empty-note"
        >
          No metric series for this case.
        </p>
      </div>

      <!-- ATTACHMENTS: every attachment of the result, one list -->
      <div
        v-else-if="activeTab === 'attachments'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-attachments"
      >
        <div
          v-if="allAttachments.length"
          class="atts"
          data-testid="composed-attachments"
        >
          <AttachmentChip
            v-for="(a, i) in allAttachments"
            :key="a.link.id"
            :testrun-id="testrunId"
            :result-id="result.id"
            :link="a.link"
            :index="i + 1"
          />
        </div>
        <p
          v-else
          class="empty-note"
        >
          No attachments on this result.
        </p>
      </div>
    </template>
  </div>
</template>

<style scoped>
/* TrInfo parity: the info block sits above the tabs, the body flows
 * beneath — sections separated by hairlines, generous padding like
 * Awesome's 20px 24px. */
.detail {
  display: flex;
  flex-direction: column;
  min-width: 0;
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
  color: var(--color-status-failed-text);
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
.info-crumb-home {
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
}
.info-crumb-home :deep(.preact-island),
.info-crumb-home :deep(svg) {
  display: inline-flex;
}
.info-crumb {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}
.info-crumb-sep {
  flex: none;
  color: var(--color-text-muted);
  font-size: 12px;
}
.info-copy {
  display: inline-flex;
  border: 0;
  background: none;
  padding: 2px;
  border-radius: 3px;
  color: var(--color-text-muted);
  cursor: pointer;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.info-fullname:hover .info-copy {
  opacity: 1;
}
.info-copy:focus-visible {
  opacity: 1;
  outline: 2px solid var(--color-focus-ring);
}
.info-copy :deep(.preact-island),
.info-copy :deep(svg) {
  display: inline-flex;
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
  font-size: 16px;
}
.info-pager-btn:hover:not(:disabled) {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.info-pager-btn:disabled {
  opacity: 0.35;
  cursor: default;
}
.info-pager-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
}
.info-name :deep(h1),
.info-name :deep(.preact-island) {
  margin: 0;
  /* user round 15: title ONE LINE — truncate with ellipsis like Awesome */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* Awesome's .test-result-info-data: flex row, 12px gaps, left-border
 * separators between items */
/* measured against the Awesome pane (per-section sweep S2): row gap 12px,
 * separators = border-left 1px + 12px LEFT pad on non-first items, no
 * right padding — their exact rhythm */
.info-data {
  /* round 14 (dual-verifier): ONE compact line — their row never wraps */
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 12px;
  min-width: 0;
  margin-bottom: 8px;
  overflow: hidden;
}
.info-data > * {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0;
  min-width: 0;
}
.info-data > *:not(:first-child) {
  border-left: 1px solid var(--color-border-default);
  padding-left: 12px;
}
/* tags row: quiet neutral chips beside the title (slice 4) */
.tags-row {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  min-width: 0;
}

.info-duration {
  color: var(--color-text-secondary);
  font-weight: 600;
  font-size: var(--tor-text-sm);
  cursor: default;
}
/* stage durations (user layout): dimmed, icon-led */
.info-stage {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* TrSeverity parity: glyph + bold capitalized text, no box */
.info-severity {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
}
.info-severity-text {
  font-weight: 600;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  white-space: nowrap;
}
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

/* tab bar */
/* tab bar — the overflow affordance must never grow a visible scrollbar
   (user round 7: a small scrollbar appeared on the right) */
.tabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-default);
  overflow-x: auto;
  scrollbar-width: none;
  flex: none;
  margin: 0 -24px;
  padding: 0 24px;
}
.tabs::-webkit-scrollbar {
  display: none;
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 8px 12px;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  white-space: nowrap;
  margin-bottom: -1px;
}
.tab:hover {
  color: var(--color-text-primary);
}
.tab[aria-selected='true'] {
  color: var(--color-intent-primary-text);
  border-bottom-color: var(--color-intent-primary-bg);
}
.tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tab-label {
  min-width: 0;
}
.tabpanel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
  padding: 12px 24px 24px;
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
  letter-spacing: 0.08em;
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
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

/* the top error block (user round 7 redesign): ONE background — the
 * status tint; message and trace render FLAT on it (Awesome's TrError
 * has no inner boxes), compact paddings, the trace separated by its
 * language header strip and capped near the fold */
.err {
  position: relative;
  border-radius: 8px;
  padding: 8px 8px 12px 16px; /* measured from the Awesome pane (S5) */
  overflow: hidden;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.err:before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  height: 100%;
  width: 3px;
}
.err-failed {
  background: var(--color-status-failed-bg-subtle);
}
.err-failed:before {
  background: var(--color-status-failed-chart-fill);
}
.err-broken {
  background: var(--color-status-broken-bg-subtle);
}
.err-broken:before {
  background: var(--color-status-broken-chart-fill);
}
.err :deep(.preact-island pre) {
  margin: 0;
  padding: 0;
  max-height: 200px;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: 12px; /* measured: their message/trace is 12px mono */
  /* ONE background: the tint (user round 7) — the prism pre's own slab
   * goes transparent so message/trace render flat like Awesome */
  background: transparent;
}
.err :deep(pre[class*='language-']),
.err :deep(pre[class*='language-'] code) {
  background: transparent;
  color: var(--color-text-primary);
}
/* the header row: bold status-colored title + actions (TrError) */
.err-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  min-width: 0;
}
.err-head-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.err-head-actions :deep(.preact-island) {
  display: inline-flex;
}
.err-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  padding-left: 8px; /* measured: their header sits 8px off the accent bar */
}
.err-title-failed {
  color: var(--color-status-failed-text);
}
.err-title-broken {
  color: var(--color-status-broken-text);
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
  border-radius: 4px;
}
.err-message:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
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
  font-size: 11px;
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
.link-chip {
  padding: 2px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-link-text);
  font-size: var(--tor-text-xs);
  text-decoration: none;
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.link-chip:hover {
  color: var(--color-link-text-hover);
}
.link-chip.inert {
  color: var(--color-text-muted);
  cursor: default;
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
.steps-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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
.steps-body {
  min-width: 0;
}
/* the synthetic body-error step: Awesome's test-level error item — flat
 * status-tinted block, left accent bar, icon + message head, trace below */
.body-error {
  position: relative;
  border-radius: 6px;
  padding: 6px 8px 8px 14px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.body-error:before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  height: 100%;
  width: 3px;
}
.body-error.err-failed {
  background: var(--color-status-failed-bg-subtle);
}
.body-error.err-failed:before {
  background: var(--color-status-failed-chart-fill);
}
.body-error.err-broken {
  background: var(--color-status-broken-bg-subtle);
}
.body-error.err-broken:before {
  background: var(--color-status-broken-chart-fill);
}
.body-error-head {
  display: flex;
  align-items: center;
  gap: 8px;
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
  max-height: 260px;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: 13px;
  background: transparent;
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
  letter-spacing: 0.06em;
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
.fchip:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

.atts {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.atts > :deep(*) + :deep(*) {
  border-top: 1px solid var(--color-border-subtle);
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
.row.current {
  background: var(--tor-row-selected);
  border-radius: var(--tor-radius-control);
  padding: 2px 6px;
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
.row-compare {
  flex: none;
  font-size: 10px;
  color: var(--color-link-text);
  text-decoration: none;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 4px;
}
.row-compare:hover {
  color: var(--color-link-text-hover);
  background: var(--tor-chip-bg);
}
</style>
