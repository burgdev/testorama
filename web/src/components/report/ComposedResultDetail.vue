<script setup lang="ts">
/**
 * ComposedResultDetail (openspec add-ui-refactor, web slice 2 / D0.3):
 * the single-test detail rendered BY US from the design system —
 * @allurereport/web-components atoms mounted per SECTION through
 * PreactIsland (StatusLabel verdict pill, Tag property chips, CodeViewer
 * error/trace), Vue recursion for the step rows, inline attachment
 * previews off the served per-result mount. One API fetch per selection:
 * the synthesized per-result doc (resultDoc.ts). No viewer boot per row.
 *
 * Section order mirrors the Allure single-test view: verdict header →
 * properties → error → steps → attachments → metrics (the Testorama
 * slot) → retries → history. The TestOps chrome (toolbar, ?r= deep-link,
 * 'open in full report') lives in the CONTAINER (ResultViewerPane, D0.2).
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { MetricRef, ResultDetail, ResultItem, SeriesResult } from '@/api/types'
import { absTime, humanDuration, relTime } from '@/lib/format'
import { normalizeGroups } from '@/lib/metricCharts'
import { PreactIsland } from '@/lib/preactIsland'
import { Heading, StatusLabel, Tag } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'
import { reapplyTheme } from '@/composables/useTheme'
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
})

// --- the metric slot (testorama block → case-scoped sparklines) --------------

interface MetricHistory {
  ref: MetricRef
  points: { t: number; v: number }[]
  highlightAt: number[]
}
const metricHistory = ref<MetricHistory[]>([])
let mseq = 0

/** fire-and-forget series fetches for the sparkline slot (add-metric-
 * history slice 2 contract) — seq-guarded so a slow fetch for result A
 * cannot land on result B's pane. */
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
  for (const l of d.labels) {
    out.push({ text: `${l.name}: ${l.value}`, kind: 'label', key: `${l.name}=${l.value}` })
  }
  for (const p of d.parameters ?? []) {
    out.push({ text: `${p.name}: ${String(p.value ?? '')}`, kind: 'param', key: `p:${p.name}` })
  }
  return out
})

const stepTree = computed(() => (doc.value?.steps ?? []).filter((s) => s.type !== 'attachment'))
const resultAttachments = computed(() => doc.value?.attachments ?? [])

function stepCount(steps: { steps?: unknown[] }[]): number {
  return steps.reduce((n, s) => n + 1 + stepCount((s.steps ?? []) as { steps?: unknown[] }[]), 0)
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

      <!-- properties: one Tag chip per label + parameter -->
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

      <!-- links (only http(s) become anchors) -->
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

      <!-- error: message + trace through CodeViewer -->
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

      <!-- the test body: recursive step rows -->
      <section
        class="sec"
        aria-label="Test steps"
        data-testid="composed-steps"
      >
        <h3 class="sec-title">
          Steps <span class="tor-nums sec-n">{{ stepCount(stepTree) }}</span>
        </h3>
        <StepRows
          v-if="stepTree.length"
          :steps="stepTree"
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

      <!-- result-level attachments: inline open via the served mount -->
      <section
        v-if="resultAttachments.length"
        class="sec"
        aria-label="Result attachments"
        data-testid="composed-attachments"
      >
        <h3 class="sec-title">
          Attachments <span class="tor-nums sec-n">{{ resultAttachments.length }}</span>
        </h3>
        <div class="atts">
          <AttachmentChip
            v-for="(a, i) in resultAttachments"
            :key="`${a.link.id}-${i}`"
            :testrun-id="testrunId"
            :result-id="result.id"
            :link="a.link"
          />
        </div>
      </section>

      <!-- metrics (the Testorama slot — survives blob pruning) -->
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

      <!-- retries: same-case attempts within this testrun -->
      <section
        v-if="doc.retries.length"
        class="sec"
        aria-label="Retries"
        data-testid="composed-retries"
      >
        <h3 class="sec-title">
          Retries <span class="tor-nums sec-n">{{ doc.retries.length }}</span>
        </h3>
        <ul class="rows">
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
      </section>

      <!-- history: prior testruns for this case -->
      <section
        v-if="doc.history.length"
        class="sec"
        aria-label="History"
        data-testid="composed-history"
      >
        <h3 class="sec-title">
          History <span class="tor-nums sec-n">{{ doc.history.length }}</span>
        </h3>
        <ul class="rows">
          <li
            v-for="h in doc.history"
            :key="h.id"
            class="row"
          >
            <PreactIsland
              :comp="StatusLabel"
              :island-props="{ status: h.status, children: h.status }"
            />
            <span class="row-main">
              <router-link
                class="row-link tor-mono"
                :to="{ name: 'testrun-detail', params: { project: project, testrunId: h.id } }"
              >{{ h.name || h.id.slice(0, 14) }}</router-link>
            </span>
            <span class="row-meta tor-nums">{{ humanDuration(h.duration) }} · {{ relTime(h.timestamp) }}</span>
          </li>
        </ul>
      </section>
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

.atts {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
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
.row-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
</style>
