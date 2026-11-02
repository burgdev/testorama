<script setup lang="ts">
/**
 * ComposedResultDetail (openspec add-ui-refactor, web slice 2 / D0.3 +
 * D0.4): the single-test detail rendered BY US from the design system —
 * @allurereport/web-components atoms mounted per SECTION through
 * PreactIsland (StatusLabel verdict pill, Tag property chips, CodeViewer
 * error/trace), Vue recursion for the step rows, inline attachment
 * previews off the served per-result mount. One API fetch per selection:
 * the synthesized per-result doc (resultDoc.ts). No viewer boot per row.
 *
 * D0.4 tabs — Overview / History / Retries / Metrics / Attachments:
 *   Overview   verdict → properties → links → error → ALL THREE stage
 *              groups (SETUP = beforeStages, the run steps, TEARDOWN =
 *              afterStages — first-class sections, one steps recursion +
 *              attachment chips each) + the metric sparkline slot.
 *   History    OURS: the case's attempts across testruns (the case
 *              history API, filtered SERVER-SIDE through the results
 *              filter vocabulary) + the D6 dimension chips (the result's
 *              labels/params/env as context; the filterable subset is the
 *              supported filter vocabulary — status + testRun props —
 *              label-key filters land with the query-lane work, ledgered).
 *   Retries    the same-testrun attempt chain (doc.retries).
 *   Metrics    the case's series per metric ref (metrics API + the shared
 *              echarts wrapper — THIS result's points highlighted).
 *   Attachments every attachment of the result in one list: result-level
 *              + stage/step-nested, deduped by blob id, inline open via
 *              AttachmentChip.
 *
 * One implementation, three mounts (D0.4): the results pane, the report
 * dialog, and the testorama report style all render THIS component.
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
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
import { absTime, humanDuration, relTime } from '@/lib/format'
import { normalizeGroups } from '@/lib/metricCharts'
import { PreactIsland } from '@/lib/preactIsland'
import { Heading, StatusLabel, Tag } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { reapplyTheme } from '@/composables/useTheme'
import MetricPlot from '@/components/MetricPlot.vue'
import MetricSparkline from '@/components/MetricSparkline.vue'
import TorIcon from '@/components/TorIcon.vue'
import { fetchResultDoc } from './resultDoc'
import AttachmentChip from './AttachmentChip.vue'
import StepRows from './StepRows.vue'

// The /core import above evaluates the design system's theme module,
// which writes data-theme on <html> at import time (its own storage key,
// default light) — re-assert OUR theme so the app stays the single
// writer (useTheme.ts header). Module eval order: this body runs after
// the import side effect, so this wins the one-shot stomp.
reapplyTheme()

const props = defineProps<{
  project: string
  testrunId: string
  result: ResultItem
}>()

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
})

// --- tabs (D0.4) --------------------------------------------------------------

type Tab = 'overview' | 'history' | 'retries' | 'metrics' | 'attachments'
const TABS: { key: Tab; label: string }[] = [
  { key: 'overview', label: 'Overview' },
  { key: 'history', label: 'History' },
  { key: 'retries', label: 'Retries' },
  { key: 'metrics', label: 'Metrics' },
  { key: 'attachments', label: 'Attachments' },
]
const activeTab = ref<Tab>('overview')

/** tab presence: empty tabs never render (honest counts in the labels) */
const retriesCount = computed(() => doc.value?.retries?.length ?? 0)
const attachmentsCount = computed(() => allAttachments.value.length)
const metricsCount = computed(() => doc.value?.testorama?.metrics?.length ?? 0)

function tabLabel(t: { key: Tab; label: string }): string {
  const n =
    t.key === 'retries' ? retriesCount.value : t.key === 'attachments' ? attachmentsCount.value : t.key === 'metrics' ? metricsCount.value : -1
  return n > 0 ? `${t.label} ${n}` : t.label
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

// --- derived sections ---------------------------------------------------------

const failed = computed(() => doc.value?.status === 'failed' || doc.value?.status === 'broken')

/** property chips: one Tag per label value (`name: value`) + parameters */
const propertyChips = computed(() => {
  const d = doc.value
  if (!d) return [] as { text: string; kind: 'label' | 'param'; key: string }[]
  const out: { text: string; kind: 'label' | 'param'; key: string }[] = []
  for (const l of d.labels ?? []) {
    out.push({ text: `${l.name}: ${l.value}`, kind: 'label', key: `${l.name}=${l.value}` })
  }
  for (const p of d.parameters ?? []) {
    out.push({ text: `${p.name}: ${String(p.value ?? '')}`, kind: 'param', key: `p:${p.name}` })
  }
  return out
})

// --- the three stage groups (D0.4: first-class sections) ----------------------

const setupSteps = computed(() => (doc.value?.setup ?? []).filter((s) => s.type !== 'attachment'))
const testSteps = computed(() => (doc.value?.steps ?? []).filter((s) => s.type !== 'attachment'))
const teardownSteps = computed(() => (doc.value?.teardown ?? []).filter((s) => s.type !== 'attachment'))

function stepCount(steps: ViewerStep[]): number {
  return steps.reduce((n, s) => n + 1 + stepCount(s.steps ?? []), 0)
}

/** the doc's timing line (start/stop come from the attempt itself) */
const timing = computed(() => {
  const d = doc.value
  if (!d) return ''
  const bits = [humanDuration(d.duration), absTime(d.start)]
  if (d.stop && d.stop !== d.start) bits.push(`→ ${absTime(d.stop)}`)
  return bits.join(' · ')
})

const heading = computed(() => doc.value?.name || props.result.name || props.result.stableKey)

/** only http(s) links become anchors (ingested link urls are user
 *  input — review F6: startsWith would admit httpx: schemes) */
function isHttpUrl(u: string): boolean {
  return /^https?:\/\//.test(u)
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
      <!-- verdict header: the design-system StatusLabel pill -->
      <header
        class="verdict"
        data-testid="composed-verdict"
      >
        <PreactIsland
          :comp="StatusLabel"
          :island-props="{ status: doc.status, children: doc.status }"
        />
        <PreactIsland
          class="verdict-name"
          :comp="Heading"
          :island-props="{ size: 's', children: heading }"
        />
        <span class="verdict-badges">
          <PreactIsland
            v-if="doc.flaky"
            :comp="Tag"
            :island-props="{ skin: 'warning', children: 'flaky' }"
          />
          <PreactIsland
            v-if="doc.retry"
            :comp="Tag"
            :island-props="{ skin: 'neutral', children: 'retry' }"
          />
        </span>
        <span class="verdict-meta tor-nums">{{ timing }}</span>
      </header>

      <!-- tab bar (D0.4) -->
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
          {{ tabLabel(t) }}
        </button>
      </div>

      <!-- OVERVIEW: properties, links, error, all three stage groups -->
      <div
        v-if="activeTab === 'overview'"
        class="tabpanel"
        role="tabpanel"
        data-testid="detail-panel-overview"
      >
        <section
          v-if="propertyChips.length"
          class="sec"
          aria-label="Properties"
          data-testid="composed-properties"
        >
          <h3 class="sec-title">
            Properties <span class="tor-nums sec-n">{{ propertyChips.length }}</span>
          </h3>
          <div class="chips">
            <PreactIsland
              v-for="chip in propertyChips"
              :key="chip.key"
              :comp="Tag"
              :island-props="{ skin: chip.kind === 'label' ? 'neutral' : 'secondary', children: chip.text }"
            />
          </div>
        </section>

        <section
          v-if="doc.links?.length"
          class="sec"
          aria-label="Links"
        >
          <h3 class="sec-title">
            Links <span class="tor-nums sec-n">{{ doc.links.length }}</span>
          </h3>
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

        <section
          v-if="failed && (doc.error?.message || doc.error?.trace)"
          class="sec"
          aria-label="Error"
          data-testid="composed-error-block"
        >
          <h3 class="sec-title err-title">
            <TorIcon
              name="alert"
              :size="13"
            /> Error
          </h3>
          <div
            v-if="doc.error?.message"
            class="code-block"
            data-testid="code-block"
          >
            <p class="code-label">
              Error message
            </p>
            <PreactIsland
              :comp="CodeViewer"
              :island-props="{ code: doc.error.message }"
            />
          </div>
          <div
            v-if="doc.error?.trace"
            class="code-block"
            data-testid="code-block"
          >
            <p class="code-label">
              Stack trace
            </p>
            <PreactIsland
              :comp="CodeViewer"
              :island-props="{ code: doc.error.trace }"
            />
          </div>
        </section>

        <!-- SETUP: beforeStages as a first-class section -->
        <section
          v-if="setupSteps.length"
          class="sec"
          aria-label="Set up"
          data-testid="composed-setup"
        >
          <h3 class="sec-title">
            Set up <span class="tor-nums sec-n">{{ stepCount(setupSteps) }}</span>
          </h3>
          <StepRows
            :steps="setupSteps"
            :testrun-id="testrunId"
            :result-id="result.id"
          />
        </section>

        <!-- the test body: recursive step rows -->
        <section
          class="sec"
          aria-label="Test steps"
          data-testid="composed-steps"
        >
          <h3 class="sec-title">
            Test body <span class="tor-nums sec-n">{{ stepCount(testSteps) }}</span>
          </h3>
          <StepRows
            v-if="testSteps.length"
            :steps="testSteps"
            :testrun-id="testrunId"
            :result-id="result.id"
          />
          <p
            v-else
            class="empty-note"
          >
            No test steps information available.
          </p>
        </section>

        <!-- TEARDOWN: afterStages as a first-class section -->
        <section
          v-if="teardownSteps.length"
          class="sec"
          aria-label="Tear down"
          data-testid="composed-teardown"
        >
          <h3 class="sec-title">
            Tear down <span class="tor-nums sec-n">{{ stepCount(teardownSteps) }}</span>
          </h3>
          <StepRows
            :steps="teardownSteps"
            :testrun-id="testrunId"
            :result-id="result.id"
          />
        </section>

        <!-- metrics sparkline slot (survives blob pruning) -->
        <section
          v-if="metricHistory.length"
          class="sec"
          aria-label="Metric history"
          data-testid="composed-metrics"
        >
          <h3 class="sec-title">
            Metrics <span class="tor-nums sec-n">{{ metricHistory.length }}</span>
          </h3>
          <div class="metrics-row">
            <MetricSparkline
              v-for="mh in metricHistory"
              :key="mh.ref.name"
              :name="mh.ref.name"
              :unit="mh.ref.unit"
              :points="mh.points"
              :highlight-at="mh.highlightAt"
            />
          </div>
          <router-link
            class="metrics-open"
            :to="{ name: 'case-metrics', params: { project: project, caseId: doc.testorama?.caseId ?? result.caseId } }"
          >View full series →</router-link>
        </section>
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
            <PreactIsland
              :comp="StatusLabel"
              :island-props="{ status: h.status, children: h.status }"
            />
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
          </li>
        </ul>
        <p
          v-else
          class="empty-note"
        >
          No prior history for this case.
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
            <PreactIsland
              :comp="StatusLabel"
              :island-props="{ status: r.status, children: r.status }"
            />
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
          <div
            v-for="a in allAttachments"
            :key="a.link.id"
            class="att-row"
          >
            <span class="att-origin">{{ a.origin }}</span>
            <AttachmentChip
              class="att-chip"
              :testrun-id="testrunId"
              :result-id="result.id"
              :link="a.link"
            />
          </div>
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
.detail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  padding: var(--tor-space-4);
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

/* verdict header */
.verdict {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
  min-width: 0;
}
.verdict-name {
  min-width: 0;
  overflow-wrap: anywhere;
}
.verdict-badges {
  display: inline-flex;
  gap: 6px;
}
.verdict-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  margin-left: auto;
  white-space: nowrap;
}

/* tab bar */
.tabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-subtle);
  overflow-x: auto;
  flex: none;
}
.tab {
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 6px 12px;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  white-space: nowrap;
}
.tab:hover {
  color: var(--color-text-primary);
  background: var(--tor-chip-bg);
}
.tab[aria-selected='true'] {
  color: var(--color-intent-primary-text);
  border-bottom-color: var(--color-intent-primary-bg);
}
.tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tabpanel {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-width: 0;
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
  display: flex;
  align-items: center;
  gap: 6px;
}
.err-title {
  color: var(--color-status-failed-text);
}
.sec-n {
  font-weight: 400;
}
.empty-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

/* code blocks (error message / trace / text attachments) */
.code-block {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
  overflow: hidden;
  min-width: 0;
}
.code-label {
  margin: 0;
  padding: 4px var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.code-block :deep(.preact-island pre) {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  max-height: 320px;
  overflow: auto;
  font-family: var(--tor-font-mono);
  font-size: 12px;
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
  gap: var(--tor-space-2);
}
.att-row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  min-width: 0;
}
.att-origin {
  flex: none;
  width: 58px;
  margin-top: 3px;
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
  text-align: right;
}
.att-chip {
  flex: 1;
  min-width: 0;
}

.metrics-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-3);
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
</style>
