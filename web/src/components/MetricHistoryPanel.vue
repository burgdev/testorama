<script setup lang="ts">
/**
 * MetricHistoryPanel (add-metric-history slice 2): the plot page core —
 * metric picker, time window, dims multi-select, breakdown-by (the
 * point-context group keys: dim.* env.* label.* param.* and tag), a
 * status overlay strip (the case's run verdicts under the chart), and
 * deep links (?name=&from=&dims=&group_by= round-trip through the URL —
 * the spec's /testcases/{id}/metrics?dims=…&from=30d anatomy).
 *
 * The stored chart-pref option JSON (server: effective = stored or
 * auto-proposed default) is the PRESENTATION layer; composeOption injects
 * the series data and applies the render-sanitize pass (tooltip richText
 * — stored prefs are function-safe, NOT HTML-safe).
 *
 * THE SECTION GRAMMAR (openspec add-ui-page-anatomy, task 3.C; design 3,
 * L27): the plot's heading is a TorSection (an h3 at sm/600, sentence
 * case; the metric's name, "n points" as its count badge, the unit and
 * the breakdown as the facts line under it), the card frame where the
 * plot is one unit. The hand `.plot-title` rule (an h3 at md/600, a
 * title-named class: L27's finding) is retired.
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type {
  ChartView,
  HistoryItem,
  ListEnvelope,
  RegistryItem,
  SeriesResult,
} from '@/api/types'
import { normalizeGroups, OptionUnsafeError, composeOption } from '@/lib/metricCharts'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { runStripPoints } from '@/lib/caseHealth'
import MetricPlot from './MetricPlot.vue'
import TorSection from '@/components/ui/TorSection.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'

const props = defineProps<{
  project: string
  /** case-scoped panel (case view + embed iframe); absent = project-wide */
  caseId?: string
  /** compact chrome (iframe mount) */
  embed?: boolean
}>()

const route = useRoute()
const router = useRouter()

// --- state, URL-synced ------------------------------------------------------------

const WINDOWS = [
  { label: '24h', value: '1d', ms: 24 * 3600e3 },
  { label: '7d', value: '7d', ms: 7 * 24 * 3600e3 },
  { label: '30d', value: '30d', ms: 30 * 24 * 3600e3 },
  { label: '90d', value: '90d', ms: 90 * 24 * 3600e3 },
  { label: 'All time', value: 'all', ms: 0 },
] as const

const BREAKDOWNS = [
  { label: 'None', value: '' },
  { label: 'Tag', value: 'tag' },
  { label: 'Test env (label.env)', value: 'label.env' },
  { label: 'Severity (label.severity)', value: 'label.severity' },
  { label: 'Run property (env.…)', value: 'env.' },
  { label: 'Parameter (param.…)', value: 'param.' },
  { label: 'Attachment dim (dim.…)', value: 'dim.' },
] as const

const name = ref(String(route.query.name ?? ''))
const windowKey = ref(validWindow(String(route.query.from ?? '30d')))
const groupBy = ref(String(route.query.group_by ?? ''))
/** dims filters as "k=v" entries (the API's repeatable form) — initialized
 * from the deep link BEFORE any watcher runs, so the first fetch carries
 * them (no control flip, no double fetch). */
const dims = ref<string[]>(String(route.query.dims ?? '').split(',').filter(Boolean))
/** free-text completion for prefixed breakdown keys (env./label./param./dim.) */
const groupKeySuffix = ref(String(route.query.group_key ?? ''))

const registry = ref<RegistryItem[]>([])
const chart = ref<ChartView | null>(null)
const series = ref<SeriesResult | null>(null)
const history = ref<HistoryItem[]>([])
const loading = ref(false)
/** the read's failure, kept as THROWN (an ApiError carries its status): the
 *  error state's copy is derived BY FAILURE KIND through `useErrorCopy`
 *  (fix-error-copy-by-kind-everywhere) */
const { failure: error, copy: errorCopy } = useErrorCopy('Metrics unavailable')
let seq = 0
/** last-fetched query signature: load() is triggered by BOTH the
 * project watcher (immediate) and the control watcher (the deep-link
 * sync flips controls) — the guard collapses the redundant second fetch
 * the initial name-defaulting would otherwise fire. */
let lastSig = ''

function querySig(): string {
  return [props.project, props.caseId ?? '', name.value, windowKey.value, groupByFull.value, [...dims.value].sort().join(';')].join('|')
}

function validWindow(v: string): string {
  return WINDOWS.some((w) => w.value === v) ? v : '30d'
}

const metricOptions = computed(() =>
  registry.value.map((m) => ({
    label: `${m.name}${m.units?.length ? ` (${m.units.join('/')})` : ''}${m.quarantined ? ' ⚠' : ''}`,
    value: m.name,
  })),
)

const activeMetric = computed(
  () => registry.value.find((m) => m.name === name.value) ?? null,
)

const fromMs = computed(() => {
  const w = WINDOWS.find((x) => x.value === windowKey.value)
  return w && w.ms ? Date.now() - w.ms : 0
})

/** the effective group_by key (prefix + free-text suffix) */
const groupByFull = computed(() => {
  const base = groupBy.value
  if (!base) return ''
  if (base.endsWith('.')) return base + groupKeySuffix.value.trim()
  return base
})

/** dims observed on the CURRENT series response → multi-select options */
const dimOptions = computed(() => {
  const seen = new Map<string, number>()
  for (const g of normalizeGroups(series.value?.series)) {
    for (const p of g.points) {
      for (const [k, v] of Object.entries(p.dims ?? {})) {
        const kv = `${k}=${v}`
        seen.set(kv, (seen.get(kv) ?? 0) + 1)
      }
    }
  }
  return [...seen.entries()]
    .sort((a, b) => b[1] - a[1])
    .map(([kv, n]) => ({ label: `${kv} · ${n}`, value: kv }))
})

// --- fetching -----------------------------------------------------------------------

/** case-scoped default: a case produces only SOME of the project's
 *  metrics — when the defaulted pick shows zero points (and the user
 *  hasn't chosen one), advance to the next registry candidate that has
 *  data. Bounded by the registry size; an explicit ?name= or picker
 *  choice always sticks. */
const explicitName = ref(String(route.query.name ?? '') !== '')
const autoTried = new Set<string>()

function advanceIfEmpty() {
  if (!props.caseId || explicitName.value) return
  if (series.value && series.value.total > 0) return
  autoTried.add(name.value)
  const next = registry.value.find((m) => !autoTried.has(m.name))
  if (next) name.value = next.name
}

async function load() {
  // Phase 1 — registry (once per project/case scope): also defaults the
  // metric from the registry, which re-triggers the control watcher; the
  // signature guard below collapses that follow-up BEFORE any seq bump
  // (an early seq bump would abort the in-flight load as "stale").
  if (!registry.value.length) {
    const regSeq = ++seq
    loading.value = true
    error.value = null
    try {
      const reg = await api<{ data: RegistryItem[] }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/metrics`,
      )
      if (regSeq !== seq) return
      registry.value = reg.data
      if (!name.value && reg.data.length) name.value = reg.data[0].name
    } catch (err) {
      if (regSeq === seq) {
        error.value = err
        loading.value = false
      }
      return
    }
  }
  if (!name.value) {
    series.value = null
    loading.value = false
    return
  }
  // Phase 2 — series/chart/history: guarded by the query signature so a
  // redundant trigger (the name defaulting above, or a watcher echo)
  // returns without invalidating the in-flight fetch.
  const sig = querySig()
  if (sig === lastSig) return
  lastSig = sig
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const params = new URLSearchParams()
    params.set('name', name.value)
    if (props.caseId) params.set('case', props.caseId)
    if (fromMs.value) params.set('from', String(fromMs.value))
    if (groupByFull.value) params.set('group_by', groupByFull.value)
    for (const kv of dims.value) params.append('dims', kv)
    const [s, c] = await Promise.all([
      api<{ data: SeriesResult }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/metrics/series?${params.toString()}`,
      ),
      api<{ data: ChartView }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/metrics/${encodeURIComponent(name.value)}/chart`,
      ).catch(() => null),
    ])
    if (mySeq !== seq) return
    series.value = s.data
    chart.value = c?.data ?? null
    advanceIfEmpty()
    // case history rides along for the status overlay (case-scoped panels)
    if (props.caseId && !history.value.length) {
      const h = await api<ListEnvelope<HistoryItem>>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.caseId)}/results`,
        { params: { limit: 100, order: 'created:desc' } },
      ).catch(() => null)
      if (mySeq !== seq) return
      history.value = h?.data ?? []
    }
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [props.project, props.caseId],
  () => {
    registry.value = []
    history.value = []
    lastSig = '' // project/case changed: everything refetches
    void load()
  },
  { immediate: true },
)

// refetch on control changes (registry/chart/series together)
watch([name, windowKey, groupByFull, dims], () => void load())

/** a picker choice is explicit (stops the empty-result auto-advance) */
function onPickMetric(v: string | null) {
  explicitName.value = true
  name.value = v ?? ''
}

// deep-link sync: control state → URL (replace, no history spam).
// Foreign query keys SURVIVE: the case view's ?tab=metrics mounts this
// panel — wiping it would bounce the tab back to Overview (the tab is
// read from the same URL).
const METRIC_QUERY_KEYS = new Set(['name', 'from', 'group_by', 'group_key', 'dims'])
watch(
  [name, windowKey, groupBy, groupKeySuffix, dims],
  () => {
    const q = new Map<string, string>()
    for (const [k, v] of Object.entries(route.query)) {
      if (v !== undefined && v !== '' && !METRIC_QUERY_KEYS.has(k) && isSafeQueryKey(k)) {
        q.set(k, String(v))
      }
    }
    if (name.value) q.set('name', name.value)
    if (windowKey.value !== '30d') q.set('from', windowKey.value)
    if (groupBy.value) {
      q.set('group_by', groupByFull.value)
      if (groupBy.value.endsWith('.') && groupKeySuffix.value) q.set('group_key', groupKeySuffix.value)
    }
    if (dims.value.length) q.set('dims', dims.value.join(','))
    router.replace({ query: Object.fromEntries(q) })
  },
)

// deep-link entry: URL → control state happens at declaration (dims ride
// the same route.query read as name/from/group_by)

// --- composition -------------------------------------------------------------------

/** composed result: the final sanitized option + any fallback notice */
interface Composed {
  chart: Record<string, unknown> | null
  notice: string
}

const composed = computed<Composed>(() => {
  if (!series.value || !chart.value) return { chart: null, notice: '' }
  const m = series.value.metric
  const metric = {
    name: m.name,
    type: m.type,
    scalar: !!activeMetric.value?.scalar,
    unit: m.units?.[0],
  }
  for (const base of [chart.value.effective.option, chart.value.default.option]) {
    try {
      const notice = base === chart.value.effective.option
        ? ''
        : 'stored chart preference ignored (unsafe at load): default applied'
      return { chart: composeOption({ base, metric, groups: normalizeGroups(series.value.series) }), notice }
    } catch (err) {
      if (err instanceof OptionUnsafeError) {
        // stored pref no longer passes the client-side safety walk — try
        // the server's auto-proposed default (same contract as the chart
        // API's invalid=true path); if that fails too, render nothing
        if (base === chart.value.default.option) {
          return { chart: null, notice: `chart preference unusable: ${err.message}` }
        }
        continue
      }
      throw err
    }
  }
  return { chart: null, notice: '' }
})

const option = computed(() => composed.value.chart)
const prefNotice = computed(() => composed.value.notice)

/** the plot's facts line (TorMetaLine: the unit, the breakdown, the
 *  quarantined points; a hole drops). Two entries stand in for what the
 *  hand sub-line said before L27 (fix round 2, the opus UI re-review of
 *  record): "0 points" when the count badge hides zero (TorSection's
 *  law), and the notice when the server rejected the stored preference
 *  (ChartView.invalid: the default is in effect, and the reader is told
 *  why) — its last clause, dropped in the conversion */
const plotFacts = computed<(string | false)[]>(() => [
  series.value && series.value.total === 0 ? '0 points' : false,
  activeMetric.value?.units?.length ? `unit: ${activeMetric.value.units.join('/')}` : false,
  groupByFull.value ? `grouped by ${groupByFull.value}` : false,
  series.value?.metric.quarantined ? `⚠ ${series.value.metric.quarantined} quarantined (unit drift)` : false,
  chart.value?.invalid ? 'stored chart preference invalid: default applied' : false,
])

// --- status overlay ----------------------------------------------------------------

const strip = computed(() => runStripPoints(history.value))

function runStatusColor(status: string): string {
  return `var(--color-status-${status}-text)`
}
</script>

<template>
  <section
    class="mhp"
    :class="{ embed }"
    data-testid="metric-history-panel"
  >
    <TorSkeleton
      v-if="loading && !series"
      shape="lines"
    />
    <TorErrorState
      v-else-if="errorCopy"
      :message="errorCopy.message"
      :guidance="errorCopy.guidance"
      :correlation-id="errorCopy.correlationId"
      @retry="load()"
    />
    <TorEmptyState
      v-else-if="!registry.length"
      title="No metrics extracted"
      hint="Upload attachments carrying metrics (long/wide CSV or JSON envelope) and enable extraction in the project's metrics settings."
    />
    <template v-else>
      <div class="controls">
        <label class="ctl">
          <span class="ctl-label">Metric</span>
          <NSelect
            :value="name"
            :options="metricOptions"
            size="small"
            :menu-props="{ class: 'tor-metrics-menu' }"
            data-testid="metric-picker"
            @update:value="onPickMetric"
          />
        </label>
        <label class="ctl">
          <span class="ctl-label">Window</span>
          <NSelect
            v-model:value="windowKey"
            :options="WINDOWS.map((w) => ({ label: w.label, value: w.value }))"
            size="small"
            data-testid="metric-window"
          />
        </label>
        <label class="ctl">
          <span class="ctl-label">Breakdown by</span>
          <div class="ctl-pair">
            <NSelect
              v-model:value="groupBy"
              :options="BREAKDOWNS.map((b) => ({ label: b.label, value: b.value }))"
              size="small"
              data-testid="metric-groupby"
            />
            <input
              v-if="groupBy.endsWith('.')"
              v-model="groupKeySuffix"
              type="text"
              class="gkey tor-mono"
              :placeholder="groupBy === 'env.' ? 'serial_number' : 'key'"
              data-testid="metric-group-key"
            >
          </div>
        </label>
        <label class="ctl">
          <span class="ctl-label">Dims</span>
          <NSelect
            v-model:value="dims"
            :options="dimOptions"
            multiple
            clearable
            size="small"
            max-tag-count="responsive"
            placeholder="observed dims"
            data-testid="metric-dims"
          />
        </label>
      </div>

      <!-- THE PLOT as one unit (the section grammar): TorSection card,
           the metric's name the heading, "n points" the count badge, the
           unit and the breakdown the facts line -->
      <TorSection
        class="plotcard"
        :title="name"
        :count="series ? { n: series.total, noun: 'point' } : undefined"
        card
        data-testid="metric-history-plot"
      >
        <TorMetaLine
          v-if="plotFacts.some(Boolean)"
          class="plot-facts"
          :items="plotFacts"
        />
        <p
          v-if="prefNotice"
          class="pref-note"
        >
          {{ prefNotice }}
        </p>
        <MetricPlot
          v-if="option"
          :option="option"
          :height="embed ? '300px' : '380px'"
          :loading="loading"
        />
        <TorEmptyState
          v-else-if="series && series.total === 0"
          title="No points in this window"
          hint="Widen the time window or clear the dim filters."
        />
        <!-- status overlay: the case's run verdicts under the time axis -->
        <div
          v-if="strip.length > 1"
          class="status-strip"
          data-testid="metric-status-strip"
        >
          <span class="strip-label">runs</span>
          <span class="strip-dots">
            <span
              v-for="(p, i) in strip"
              :key="p.run.id"
              class="strip-dot"
              :style="{ background: runStatusColor(p.run.status) }"
              :title="`${p.run.status} · ${relTimeOf(p.run.createdAt)}`"
              :data-status="p.run.status"
              :data-i="i"
            />
          </span>
        </div>
      </TorSection>
    </template>
  </section>
</template>

<script lang="ts">
// template helper (non-reactive import kept out of setup for clarity)
function relTimeOf(ts: number): string {
  const d = Date.now() - ts
  if (d < 60e3) return 'just now'
  if (d < 3600e3) return `${Math.round(d / 60e3)}m ago`
  if (d < 86400e3) return `${Math.round(d / 3600e3)}h ago`
  return `${Math.round(d / 86400e3)}d ago`
}
export default { name: 'MetricHistoryPanel' }
</script>

<style scoped>
.mhp {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.mhp.embed {
  gap: var(--tor-space-2);
}
.controls {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-3);
  align-items: flex-end;
}
.ctl {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 150px;
}
.ctl-label {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.ctl-pair {
  display: flex;
  gap: 6px;
  align-items: center;
}
.gkey {
  width: 130px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
/* the plot is one unit: TorSection's card frame is its own (no hand
   frame, no shadow: DESIGN.md, cards sit on the surface ramp) */
.plotcard {
  min-width: 0;
}
.plot-facts {
  display: block;
  margin-bottom: var(--tor-space-2);
}
.pref-note {
  margin: 0 0 var(--tor-space-2);
  color: var(--color-intent-warning-text);
  font-size: var(--tor-text-xs);
}
.status-strip {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-2);
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.strip-label {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.strip-dots {
  display: flex;
  gap: 5px;
  align-items: center;
  flex-wrap: wrap;
}
.strip-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}
</style>
