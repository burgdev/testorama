<script setup lang="ts">
/**
 * ResultReportPane (add-ui-complete, review round 2): the single-test
 * surface, rendered by Testorama — NOT the vendored full report. The
 * dataset is the same synthesized per-result detail the viewer mount
 * serves (testruns/…/report/data/test-results/{id}.json): one test, its
 * retry chain, steps, error, labels, attachments.
 *
 * Allure single-test layout: header (status + name + timing + badges),
 * tab bar Overview · History · Retries · Attachments; Overview is the
 * two-column body — facts left (full name, labels, parameters, links),
 * test body right (error message + stack trace, steps tree, inline
 * attachment links). External-report (link mode) testruns show the link
 * card instead (spec 06: external links are NEVER iframed).
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '@/api/client'
import type {
  AttachmentInfo,
  MetricRef,
  ResultDetail,
  ResultItem,
  SeriesResult,
  ViewerStep,
} from '@/api/types'
import { absTime, humanDuration, relTime } from '@/lib/format'
import { normalizeGroups } from '@/lib/metricCharts'
import AttachmentChips from './AttachmentChips.vue'
import MetricSparkline from './MetricSparkline.vue'
import StatusChip from './StatusChip.vue'
import StatusLabel from './StatusLabel.vue'
import TorIcon from './TorIcon.vue'
import StepTree from './StepTree.vue'

const props = defineProps<{
  project: string
  testrunId: string
  result: ResultItem
  /** report mode: 'embedded' renders the single-test view, 'link' the link card */
  reportMode: 'embedded' | 'link' | 'unknown'
  externalUrl?: string
}>()

const emit = defineEmits<{ close: [] }>()

// --- data: the synthesized per-result detail + the attachment listing ---

const detail = ref<ResultDetail | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
let dseq = 0

const attachments = ref<AttachmentInfo[]>([])
const attLoading = ref(false)

/** metric history for the case (add-metric-history slice 2): the
 *  testorama block on the result detail names this result's metrics; the
 *  sparklines plot the case-scoped series with this run highlighted. */
interface MetricHistory {
  ref: MetricRef
  points: { t: number; v: number }[]
  highlightAt: number[]
}
const metricHistory = ref<MetricHistory[]>([])

// Seq guard mirroring the detail-load one (metric-s2 review F2): the
// series fetches are fire-and-forget Promise.alls — without a sequence
// check, a slow fetch for result A would land after the pane switched to
// result B and overwrite B's sparklines with A's history.
let mseq = 0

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
  if (mySeq !== mseq) return // superseded by a newer result's metrics
  metricHistory.value = results
}

// Declared BEFORE the immediate watcher below: its callback resets tab
// during setup — a declaration below the watch is a TDZ throw once
// minified ("Cannot access 'h' before initialization").
type Tab = 'overview' | 'history' | 'retries' | 'attachments'
const tab = ref<Tab>('overview')

const viewerBase = computed(
  () => `/testruns/${props.testrunId}/results/${props.result.id}/report`,
)

async function load() {
  const mySeq = ++dseq
  detailLoading.value = true
  detailError.value = ''
  detail.value = null
  try {
    // Same-origin synthesized file; the client attaches the API key when
    // the server runs keyed (the viewer guard accepts Bearer auth).
    const data = await api<ResultDetail>(`${viewerBase.value}/data/test-results/${props.result.id}.json`)
    if (mySeq !== dseq) return
    detail.value = data
    void loadMetrics(data.testorama)
  } catch (err) {
    if (mySeq !== dseq) return
    detailError.value = (err as Error).message
  } finally {
    if (mySeq === dseq) detailLoading.value = false
  }
  // chips: the API listing carries honest missed flags + serving URLs
  attLoading.value = true
  try {
    const env = await api<{ data: AttachmentInfo[] }>(
      `/api/v1/projects/${props.project}/testruns/${props.testrunId}/results/${props.result.id}/attachments`,
    )
    if (mySeq === dseq) attachments.value = env.data
  } catch {
    /* chips are enhancement; the pane still renders */
  } finally {
    if (mySeq === dseq) attLoading.value = false
  }
}

watch(
  () => [props.project, props.testrunId, props.result.id],
  () => {
    tab.value = 'overview'
    void load()
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  dseq++
  mseq++
})

function retry() {
  void load()
}

// --- tab helpers ---------------------------------------------------------------

const tabs = computed(() => [
  { key: 'overview' as Tab, label: 'Overview' },
  { key: 'history' as Tab, label: 'History', n: detail.value?.history.length ?? 0 },
  { key: 'retries' as Tab, label: 'Retries', n: detail.value?.retries.length ?? 0 },
  { key: 'attachments' as Tab, label: 'Attachments', n: attachments.value.length },
])

// --- overview helpers -----------------------------------------------------------

const facts = computed(() => {
  const d = detail.value
  if (!d) return []
  const out: { label: string; value: string; mono?: boolean }[] = []
  if (d.fullName && d.fullName !== d.name) out.push({ label: 'Full name', value: d.fullName, mono: true })
  for (const [k, vs] of Object.entries(d.groupedLabels ?? {})) {
    out.push({ label: k, value: vs.join(' · ') })
  }
  for (const p of d.parameters ?? []) {
    out.push({ label: p.name, value: String(p.value ?? ''), mono: true })
  }
  return out
})

const links = computed(() => detail.value?.links ?? [])

/** Same guard the testrun props-strip uses: only http(s) links get an
 *  anchor — a javascript:/data: url from an ingested report must render
 *  as inert text, never as a :href. */
function isHttpUrl(u: string): boolean {
  return u.startsWith('http')
}

const failed = computed(
  () => detail.value?.status === 'failed' || detail.value?.status === 'broken',
)

const stepTree = computed(() => (detail.value?.steps ?? []).filter((s) => s.type !== 'attachment'))
const resultAttachments = computed(() =>
  (detail.value?.attachments ?? []).map((a) => ({
    name: a.link.name || a.link.originalFileName || 'attachment',
    mime: a.link.contentType ?? '',
    size: a.link.contentLength ?? 0,
    hash: a.link.id,
    missed: !!a.link.missed,
    url: `${viewerBase.value}/data/attachments/${a.link.id}`,
  })),
)

function stepCount(steps: ViewerStep[]): number {
  return steps.reduce((n, s) => n + 1 + stepCount(s.steps ?? []), 0)
}

/** roving tabindex (web-brand review 4.1): arrows move focus across the
 *  tab bar and focus follows selection, Home/End jump — the keyboard
 *  pattern the filter bar's suggestion list already uses. */
function onTablistKeydown(e: KeyboardEvent) {
  const keys = tabs.value.map((t) => t.key)
  const idx = keys.indexOf(tab.value)
  let next: number | null = null
  if (e.key === 'ArrowRight') next = (idx + 1) % keys.length
  else if (e.key === 'ArrowLeft') next = (idx - 1 + keys.length) % keys.length
  else if (e.key === 'Home') next = 0
  else if (e.key === 'End') next = keys.length - 1
  if (next === null) return
  e.preventDefault()
  tab.value = keys[next]
  void nextTick(() => document.getElementById(`rrp-tab-${keys[next!]}`)?.focus())
}
</script>

<template>
  <div
    class="pane"
    data-testid="result-pane"
  >
    <header class="pane-head">
      <StatusChip :status="result.status" />
      <div class="pane-title">
        <span class="pane-name tor-mono">{{ result.name || result.fullName || result.stableKey }}</span>
        <span class="pane-meta tor-nums">
          <template v-if="result.flaky">flaky · </template>
          <template v-if="result.retryOf">retry · </template>
          <template v-if="!result.isLatest">superseded · </template>
          {{ humanDuration(result.duration) }} · {{ absTime(result.startMs || result.createdAt) }}
          · <span class="tor-mono">{{ result.id.slice(0, 12) }}</span>
        </span>
      </div>
      <a
        class="pane-standalone"
        :href="`${viewerBase}/`"
        target="_blank"
        rel="noopener"
        title="Open the single-test report standalone"
      >
        <TorIcon
          name="external"
          :size="13"
        />
        <span class="tor-sr">Open standalone report</span>
      </a>
      <button
        class="pane-close"
        type="button"
        aria-label="Close result pane"
        data-testid="result-pane-close"
        @click="emit('close')"
      >
        <TorIcon
          name="x"
          :size="14"
        />
      </button>
    </header>

    <!-- link-mode testruns: the external report card, never an iframe -->
    <div
      v-if="reportMode === 'link'"
      class="linkcard"
      data-testid="result-pane-link-card"
    >
      <TorIcon
        name="external"
        :size="18"
      />
      <div class="linkcard-body">
        <p class="linkcard-title">
          This testrun uses an external report
        </p>
        <p class="linkcard-note">
          Testorama does not proxy or embed third-party reports (link mode,
          spec 06) — open the testrun's own report for steps and attachments.
        </p>
        <a
          v-if="externalUrl"
          class="linkcard-open"
          :href="externalUrl"
          target="_blank"
          rel="noopener noreferrer"
        >Open external report</a>
      </div>
    </div>

    <template v-else>
      <!-- loading / error (B5: never an endless spinner) -->
      <div
        v-if="detailLoading"
        class="pane-state"
        aria-busy="true"
        data-testid="result-pane-loading"
      >
        <span class="tor-live-dot" /> loading report…
      </div>
      <div
        v-else-if="detailError"
        class="pane-state error"
        role="alert"
        data-testid="result-pane-error"
      >
        <TorIcon
          name="alert"
          :size="15"
        />
        <span>Report failed to load: {{ detailError }}</span>
        <button
          class="pane-retry"
          type="button"
          @click="retry"
        >
          Retry
        </button>
      </div>
      <p
        v-else-if="!detail"
        class="pane-state"
      >
        No report data for this result.
      </p>

      <template v-else>
        <!-- tab bar: roving tabindex + arrows (web-brand review 4.1) -->
        <div
          class="tabs"
          role="tablist"
          aria-label="Test report sections"
          @keydown="onTablistKeydown"
        >
          <button
            v-for="t in tabs"
            :id="`rrp-tab-${t.key}`"
            :key="t.key"
            class="tab"
            type="button"
            role="tab"
            :aria-selected="tab === t.key"
            :tabindex="tab === t.key ? 0 : -1"
            :aria-controls="`rrp-panel-${t.key}`"
            @click="tab = t.key"
          >
            {{ t.label }}<span
              v-if="t.n !== undefined"
              class="tab-n tor-nums"
            >{{ t.n }}</span>
          </button>
        </div>

        <!-- Overview: facts left, test body right -->
        <div
          v-if="tab === 'overview'"
          id="rrp-panel-overview"
          class="overview"
          role="tabpanel"
          aria-labelledby="rrp-tab-overview"
          tabindex="0"
        >
          <aside
            class="facts"
            aria-label="Test facts"
          >
            <dl>
              <div
                v-for="f in facts"
                :key="f.label"
                class="fact"
              >
                <dt>{{ f.label }}</dt>
                <dd :class="{ 'tor-mono': f.mono }">
                  {{ f.value }}
                </dd>
              </div>
            </dl>
            <section
              v-if="links.length"
              class="fact-links"
            >
              <h3>Links</h3>
              <template
                v-for="l in links"
                :key="l.url"
              >
                <a
                  v-if="isHttpUrl(l.url)"
                  :href="l.url"
                  target="_blank"
                  rel="noopener noreferrer"
                >{{ l.name || l.url }}</a>
                <span
                  v-else
                  class="fact-link-inert"
                  :title="'non-http link not made clickable'"
                >{{ l.name || l.url }}</span>
              </template>
            </section>
          </aside>

          <div class="body">
            <!-- error first: what failed -->
            <section
              v-if="failed && (detail.error?.message || detail.error?.trace)"
              class="err"
              aria-label="Error"
            >
              <h3 class="sec-title">
                <TorIcon
                  name="alert"
                  :size="13"
                /> Error
              </h3>
              <pre
                v-if="detail.error?.message"
                class="err-msg"
              >{{ detail.error.message }}</pre>
              <pre
                v-if="detail.error?.trace"
                class="err-trace tor-mono"
              >{{ detail.error.trace }}</pre>
            </section>

            <section
              class="steps-sec"
              aria-label="Test steps"
            >
              <h3 class="sec-title">
                Steps <span class="tor-nums sec-n">{{ stepCount(stepTree) }}</span>
              </h3>
              <StepTree
                v-if="stepTree.length"
                :steps="stepTree"
                :viewer-base="viewerBase"
              />
              <p
                v-else
                class="empty-note"
              >
                No test steps information available.
              </p>
            </section>

            <section
              v-if="metricHistory.length"
              class="metrics-sec"
              aria-label="Metric history"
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
                :to="{ name: 'case-metrics', params: { project: project, caseId: detail.testorama?.caseId ?? result.caseId } }"
              >View full series →</router-link>
            </section>

            <section
              v-if="resultAttachments.length"
              class="atts-sec"
              aria-label="Result attachments"
            >
              <h3 class="sec-title">
                Attachments <span class="tor-nums sec-n">{{ resultAttachments.length }}</span>
              </h3>
              <AttachmentChips
                :project="project"
                :testrun-id="testrunId"
                :attachments="resultAttachments"
                compact
              />
            </section>
          </div>
        </div>

        <!-- History: prior testruns for this case -->
        <ul
          v-else-if="tab === 'history'"
          id="rrp-panel-history"
          class="rows"
          role="tabpanel"
          aria-labelledby="rrp-tab-history"
          tabindex="0"
          data-testid="pane-history"
        >
          <li
            v-for="h in detail.history"
            :key="h.id"
            class="row"
          >
            <StatusLabel :status="h.status" />
            <span class="row-main">
              <router-link
                class="row-link tor-mono"
                :to="{ name: 'testrun-detail', params: { project: project, testrunId: h.id } }"
              >{{ h.name || h.id.slice(0, 14) }}</router-link>
            </span>
            <span class="row-meta tor-nums">{{ humanDuration(h.duration) }} · {{ relTime(h.timestamp) }}</span>
          </li>
          <li
            v-if="!detail.history.length"
            class="row empty-note"
          >
            No history retained for this case yet.
          </li>
        </ul>

        <!-- Retries: same-testrun attempts -->
        <ul
          v-else-if="tab === 'retries'"
          id="rrp-panel-retries"
          class="rows"
          role="tabpanel"
          aria-labelledby="rrp-tab-retries"
          tabindex="0"
          data-testid="pane-retries"
        >
          <li
            v-for="r in detail.retries"
            :key="r.id"
            class="row"
          >
            <StatusLabel :status="r.status" />
            <span class="row-main">{{ r.name || 'attempt' }}</span>
            <span class="row-meta tor-nums">{{ humanDuration(r.duration) }} · {{ relTime(r.start) }}</span>
          </li>
          <li
            v-if="!detail.retries.length"
            class="row empty-note"
          >
            No retries — this test ran once in this testrun.
          </li>
        </ul>

        <!-- Attachments: full chips (preview + download) -->
        <div
          v-else
          id="rrp-panel-attachments"
          class="atts-tab"
          role="tabpanel"
          aria-labelledby="rrp-tab-attachments"
          tabindex="0"
        >
          <p
            v-if="attLoading"
            class="empty-note"
          >
            loading…
          </p>
          <AttachmentChips
            v-else-if="attachments.length"
            :project="project"
            :testrun-id="testrunId"
            :attachments="attachments"
          />
          <p
            v-else
            class="empty-note"
          >
            No attachments on this result.
          </p>
        </div>
      </template>
    </template>
  </div>
</template>

<style scoped>
.pane {
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  overflow-y: auto;
  /* no flex gap: content must scroll cleanly under the sticky raised
   * header — gaps between children would let it peek through */
}
/* header strip on the RAISED step: badge + mono test name, one strong
 * divider below (DESIGN.md v2 §2 — the pane reads as one surface with a
 * lifted header, not a stack of little cards). */
.pane-head {
  position: sticky;
  top: 0;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-strong);
  background: var(--color-bg-raised);
}
.pane-title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.pane-name {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.pane-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  flex-wrap: wrap;
}
.pane-standalone,
.pane-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.pane-standalone {
  width: 26px;
  height: 26px;
}
.pane-close {
  width: 26px;
  height: 26px;
}
.pane-standalone:hover,
.pane-close:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}

/* states */
.pane-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  min-height: 200px;
  margin: var(--tor-space-2);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.pane-state.error {
  color: var(--color-status-failed-text);
  background: var(--color-status-failed-bg-subtle);
  flex-wrap: wrap;
}
.pane-retry {
  height: 26px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}

/* tabs: underline tabs (never filled chips) — 2px accent underline on
 * the selected tab, muted inactive (DESIGN.md v2 §2) */
.tabs {
  display: flex;
  gap: var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  padding: 0 var(--tor-space-2);
  margin-top: var(--tor-space-2);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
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
}
.tab[aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  border-bottom-color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.tab-n {
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  background: var(--color-control-bg-hover);
  color: var(--color-text-muted);
}

/* Overview: facts left, body right (the pane itself scrolls) */
.overview {
  display: grid;
  grid-template-columns: minmax(200px, 2fr) 3fr;
  gap: var(--tor-space-3);
  min-height: 0;
  padding: var(--tor-space-3) var(--tor-space-2);
}
@media (max-width: 720px) {
  .overview {
    grid-template-columns: 1fr;
  }
}
.facts dl {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.fact dt {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
  margin-bottom: 1px;
}
.fact dd {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.fact-links h3 {
  margin: var(--tor-space-3) 0 var(--tor-space-1);
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.fact-links a {
  display: block;
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
/* non-http link values: text only — never a :href */
.fact-link-inert {
  display: block;
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
  color: var(--color-text-muted);
}

/* body: error, steps, attachments */
.body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.sec-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.sec-n {
  color: var(--color-text-secondary);
  font-weight: 400;
}
/* error block: a quoted panel, not a saturated slab — failed-bg-subtle,
 * 1px border, mono body (DESIGN.md v2 §2) */
.err {
  border: 1px solid var(--color-status-failed-border);
  border-radius: var(--tor-radius-card);
  background: var(--color-status-failed-bg-subtle);
  padding: var(--tor-space-3);
}
.err .sec-title {
  color: var(--color-status-failed-text);
}
.err-msg,
.err-trace {
  margin: 0 0 var(--tor-space-2);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-size: var(--tor-text-xs);
  font-family: var(--tor-font-mono);
}
.err-msg {
  font-weight: 500;
  color: var(--color-status-failed-text);
}
.err-trace {
  color: var(--color-text-secondary);
  max-height: 280px;
  overflow: auto;
}
.err-trace:last-child {
  margin-bottom: 0;
}
.empty-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* metric history cards */
.metrics-sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.metrics-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.metrics-open {
  align-self: flex-start;
  font-size: var(--tor-text-sm);
  color: var(--color-link-text);
}
/* history / retries rows */
.rows {
  list-style: none;
  margin: 0;
  padding: var(--tor-space-1) var(--tor-space-2);
  display: flex;
  flex-direction: column;
}.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.row:last-child {
  border-bottom: 0;
}
.row-main {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
.row-link {
  color: var(--color-link-text);
  text-decoration: none;
}
.row-link:hover {
  text-decoration: underline;
}
.row-meta {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.atts-tab {
  padding: var(--tor-space-2);
}

/* link-mode card */
.linkcard {
  display: flex;
  gap: var(--tor-space-3);
  margin: var(--tor-space-2);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
}
.linkcard-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.linkcard-title {
  margin: 0;
  font-weight: 500;
  color: var(--color-text-primary);
}
.linkcard-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  max-width: 44ch;
}
.linkcard-open {
  margin-top: var(--tor-space-1);
  align-self: flex-start;
  color: var(--color-link-text);
}
</style>
