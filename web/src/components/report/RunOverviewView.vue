<script setup lang="ts">
/**
 * RunOverviewView (redesign E — the Allure-style landing): a card grid
 * that opens when you visit a testrun, BEFORE the report view. Left:
 * summary donut + environment; right: trend + executor. A big Show
 * report button enters the browsing view.
 *
 * Data sources (all existing):
 *   - the testrun detail (counters, verdict, properties)
 *   - the dashboards verdict-trend aggregate (the chart helper is reused)
 *   - properties split into environment (declared env.*) vs executor
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import { useTheme } from '@/composables/useTheme'
import { absTime, humanDuration, passRatePct } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { VChart, CHART_TEXT_STYLE, useChartTheme } from '@/lib/echartsCore'
import { verdictTrendOption } from '@/lib/dashboardCharts'
import { STATUS_PALETTE } from '@/styles/statusPalette'
import type { TestRunDetail, TrendPoint } from '@/api/types'

const router = useRouter()
const { projectParams } = useSpaceNav()
const { resolved } = useTheme()
const { chartTheme } = useChartTheme()

const props = defineProps<{
  project: string
  testrunId: string
  /** embedded in the report's overview pane (report-ux-refinements
   *  item 2): drops the Show report button — the reader is already IN
   *  the report (Allure's own overview has no such exit; it IS the
   *  landing) */
  embedded?: boolean
}>()

const run = ref<TestRunDetail | null>(null)
const loading = ref(true)
const error = ref('')

// trend data (the dashboards aggregate)
const trendPoints = ref<TrendPoint[]>([])

/** the trend card's measured width — feeds the 0/45/90 axis-label
 *  rotation (§6.4); a ResizeObserver keeps it honest on resizes */
const trendEl = ref<HTMLElement | null>(null)
const trendWidth = ref<number | undefined>(undefined)
let trendRO: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !trendEl.value) return
  trendRO = new ResizeObserver((entries) => {
    for (const e of entries) trendWidth.value = e.contentRect.width
  })
  trendRO.observe(trendEl.value)
})
onBeforeUnmount(() => trendRO?.disconnect())

const trendOption = computed(() => {
  if (!trendPoints.value.length) return null
  return { textStyle: { ...CHART_TEXT_STYLE }, ...verdictTrendOption(trendPoints.value, { scheme: resolved.value, widthPx: trendWidth.value }) }
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [detail, trend] = await Promise.all([
      api<{ data?: TestRunDetail }>(`/api/v1/projects/${encodeURIComponent(props.project)}/testruns/${encodeURIComponent(props.testrunId)}`),
      api<{ data?: { results?: { data?: TrendPoint[] }[] } }>(`/api/v1/projects/${encodeURIComponent(props.project)}/dashboards/data`, {
        method: 'POST',
        body: { queries: [{ ref: 't', type: 'verdict-trend', query: { source: 'runs', window: { limit: 20 } } }] },
      }),
    ])
    run.value = detail.data ?? null
    trendPoints.value = trend.data?.results?.[0]?.data ?? []
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- summary numbers ---
const counters = computed(() => run.value?.counters)
const total = computed(() => counters.value?.total ?? 0)
const failed = computed(() => counters.value?.failed ?? 0)
const broken = computed(() => counters.value?.broken ?? 0)
/** THE pass rate (shared passRatePct): passed/total, both themes of
 *  every surface agree on it; skipped never counts as passed. */
const passRate = computed(() => {
  const c = counters.value
  return c ? passRatePct(c) : null
})

const donutOption = computed(() => {
  const c = counters.value
  if (!c) return null
  // ONE status palette (ux-overhaul P1-4): the donut reads the same
  // statusPalette.ts hexes as every other chart — passed is GREEN, never
  // the brand teal; broken stays the salmon override; skipped slate.
  const colors = STATUS_PALETTE[resolved.value === 'dark' ? 'dark' : 'light']
  return {
    textStyle: { ...CHART_TEXT_STYLE },
    series: [{
      type: 'pie' as const,
      radius: ['70%', '90%'],
      center: ['50%', '50%'],
      label: { show: false },
      silent: true,
      data: [
        { value: c.passed, itemStyle: { color: colors.passed } },
        { value: c.failed, itemStyle: { color: colors.failed } },
        { value: c.broken, itemStyle: { color: colors.broken } },
        { value: c.skipped, itemStyle: { color: colors.skipped } },
      ].filter((d) => d.value > 0),
    }],
  }
})

// --- properties split ---
/** ONE HOME PER DATUM (ux-overhaul P2, the three-ways fix): the
 *  overview cards own env.* (Environment) and executor./build.*
 *  (Executor); the detail strip below lists only the REST. */
const allProps = computed(() => {
  const props = run.value?.properties ?? {}
  return Object.entries(props).sort(([a], [b]) => a.localeCompare(b))
})
const executorProps = computed(() =>
  allProps.value.filter(([k]) => k.startsWith('executor.') || k.startsWith('build.')),
)
const envProps = computed(() =>
  allProps.value.filter(([k]) => k.startsWith('env.') || k.startsWith('environment.')),
)

const showAllProps = ref(false)
const displayedEnvProps = computed(() =>
  showAllProps.value ? envProps.value : envProps.value.slice(0, 8),
)

// --- navigation ---
/** Show report opens THE report (add-report-redesign URL law): the
 *  two-panel surface is a real route, not a view mode — navigating
 *  keeps the overview a back/forward step away. */
function showReport() {
  router.push({ name: 'testrun-report', params: { ...projectParams(props.project), testrunId: props.testrunId } })
}

const durationText = computed(() => {
  const r = run.value
  if (!r?.startedAt) return ''
  const end = r.endedAt ?? Date.now()
  return humanDuration(end - r.startedAt)
})
</script>

<template>
  <section class="overview">
    <p
      v-if="loading"
      class="state"
    >
      Loading run overview…
    </p>
    <p
      v-else-if="error"
      class="state bad"
      role="alert"
    >
      {{ error }}
    </p>
    <template v-else-if="run">
      <!-- NO breadcrumbs here (ux-overhaul P2, the duplicate-trail fix):
           this view lives UNDER the app shell, whose topbar already
           carries the Projects › project › run trail. A second in-pane
           trail said the same thing twice. -->
      <!-- the header: title + verdict + meta + the actions slot (the
           host page's run-management buttons: hide/unhide/delete live
           here on the overview, NOT in the report) -->
      <header class="ov-head">
        <h2 class="ov-title">
          {{ run.title || run.externalRef || testrunId }}
        </h2>
        <span
          class="ov-verdict"
          :class="run.verdict"
        >{{ run.verdict === 'no-results' ? 'No results' : (run.verdict || 'unknown') }}</span>
        <span class="ov-meta tor-nums">{{ absTime(run.createdAt) }} · {{ durationText }}</span>
        <slot name="actions" />
      </header>

      <!-- the card grid -->
      <div class="ov-grid">
        <!-- LEFT: summary donut -->
        <div class="ov-card ov-summary">
          <h2>Summary</h2>
          <div class="donut-wrap">
            <VChart
              v-if="donutOption"
              :option="donutOption"
              :theme="chartTheme"
              autoresize
              class="donut"
            />
            <div class="donut-center">
              <span class="donut-pct tor-nums">{{ passRate === null ? '—' : `${passRate}%` }}</span>
              <span class="donut-label">passed</span>
            </div>
          </div>
          <dl class="counts">
            <div class="count">
              <dt>Total</dt>
              <dd class="tor-nums">
                {{ total }}
              </dd>
            </div>
            <!-- failed and broken stay SEPARATE (ux-overhaul P1-3): one
                 merged red number erased the lightness distinction the
                 salmon override exists for -->
            <div class="count failed">
              <dt>Failed</dt>
              <dd class="tor-nums">
                {{ failed }}
              </dd>
            </div>
            <div class="count broken">
              <dt>Broken</dt>
              <dd class="tor-nums">
                {{ broken }}
              </dd>
            </div>
            <div
              v-if="counters?.flaky"
              class="count flaky"
            >
              <dt>Flaky</dt>
              <dd class="tor-nums">
                {{ counters.flaky }}
              </dd>
            </div>
          </dl>
        </div>

        <!-- RIGHT: trend chart -->
        <div
          ref="trendEl"
          class="ov-card ov-trend"
        >
          <h2>Trend</h2>
          <VChart
            v-if="trendOption"
            :option="trendOption"
            :theme="chartTheme"
            autoresize
            class="trend-chart"
          />
          <p
            v-else
            class="state"
          >
            No trend data
          </p>
        </div>

        <!-- LEFT: environment (env.* keys — one home per datum, P2) -->
        <div
          v-if="envProps.length"
          class="ov-card ov-env"
        >
          <h2>Environment</h2>
          <dl class="props">
            <div
              v-for="[k, v] in displayedEnvProps"
              :key="k"
              class="prop"
            >
              <dt class="tor-mono">
                {{ k.replace(/^env\.|^environment\./, '') }}
              </dt>
              <dd>{{ v }}</dd>
            </div>
          </dl>
          <button
            v-if="envProps.length > 8"
            class="show-all"
            type="button"
            @click="showAllProps = !showAllProps"
          >
            {{ showAllProps ? 'Show less' : `Show all (${envProps.length})` }}
          </button>
        </div>

        <!-- RIGHT: executor -->
        <div
          v-if="executorProps.length"
          class="ov-card ov-exec"
        >
          <h2>Executor</h2>
          <dl class="props">
            <div
              v-for="[k, v] in executorProps.slice(0, 8)"
              :key="k"
              class="prop"
            >
              <dt class="tor-mono">
                {{ k }}
              </dt>
              <dd>{{ v }}</dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- the BIG Show report button: the results list is one click away
           (never in embedded mode — the report is the host) -->
      <button
        v-if="!embedded"
        class="show-report"
        type="button"
        data-testid="show-report"
        @click="showReport"
      >
        Show report
      </button>
    </template>
  </section>
</template>

<style scoped>
.overview {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.state {
  margin: 0;
  padding: var(--tor-space-4) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.state.bad { color: var(--color-intent-danger-text); }

/* header (no in-pane breadcrumbs: the app shell's topbar owns the
 * trail — ux-overhaul P2, the duplicate-trail fix) */
.ov-head {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.ov-title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.ov-verdict {
  padding: 2px 10px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: capitalize;
}
/* the verdict pill wears the FILLED grammar (fix-status-styles, owner
 * round 2026-11-11; the ink law fix-b2-tokens B2-01): opaque status
 * fill + the per-status on-bg ink, both themes — the awesome anatomy;
 * the numeral takes whichever ink clears 4.5 on that fill (gated by
 * web/tests/statusContrast.spec.ts). */
.ov-verdict.passed { background: var(--color-status-passed-bg); color: var(--color-status-passed-on-bg); }
.ov-verdict.failed { background: var(--color-status-failed-bg); color: var(--color-status-failed-on-bg); }
.ov-verdict.broken { background: var(--color-status-broken-bg); color: var(--color-status-broken-on-bg); }
.ov-verdict.unstable { background: var(--tor-status-unstable-bg-subtle); color: var(--tor-status-unstable-text); }
/* no-results (fix-honest-verdicts, audit C1): neutral — no tinted fill,
 * muted text, and sentence case rides the word itself (capitalize
 * would read "No Results") */
.ov-verdict.no-results {
  text-transform: none;
  color: var(--color-text-muted);
  background: none;
  border: 1px solid var(--color-border-default);
}
.ov-meta { color: var(--color-text-muted); font-size: var(--tor-text-sm); }

/* card grid */
.ov-grid {
  display: grid;
  grid-template-columns: 1fr 1.4fr;
  gap: var(--tor-space-4);
  align-items: stretch;
}
.ov-card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-5);
}
.ov-card h2 {
  margin: 0 0 var(--tor-space-3);
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-secondary);
}

/* summary donut */
.ov-summary { display: flex; flex-direction: column; align-items: center; }
.donut-wrap { position: relative; width: 180px; height: 180px; }
.donut { width: 100%; height: 100%; }
.donut-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
}
.donut-pct { font-size: var(--tor-text-kpi); font-weight: 650; color: var(--color-text-primary); }
.donut-label { display: block; font-size: var(--tor-text-min); color: var(--color-text-muted); }

.counts {
  display: flex;
  gap: var(--tor-space-5);
  margin: var(--tor-space-3) 0 0;
}
.count dt { font-size: var(--tor-text-min); color: var(--color-text-muted); text-transform: uppercase; letter-spacing: 0.03em; }
.count dd { margin: 2px 0 0; font-size: var(--tor-text-lg); font-weight: 600; color: var(--color-text-primary); }
.count.failed dd { color: var(--color-status-failed-text); }
.count.broken dd { color: var(--color-status-broken-text); }
/* flaky is the amber unstable family — never a status red (P1-4) */
.count.flaky dd { color: var(--tor-status-unstable-text); }

/* trend */
.ov-trend { display: flex; flex-direction: column; }
.trend-chart { flex: 1; min-height: 220px; }

/* props (env + executor) */
.props {
  margin: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 6px var(--tor-space-4);
}
.prop dt { font-size: var(--tor-text-xs); color: var(--color-text-muted); }
.prop dd { margin: 0; font-size: var(--tor-text-sm); color: var(--color-text-primary); overflow-wrap: anywhere; }

.show-all {
  margin-top: var(--tor-space-2);
  border: none;
  background: none;
  padding: 0;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.show-all:hover { text-decoration: underline; }

/* the Show report entry (ux-overhaul P2, right-sized): a standard
 * primary control — the old 48px-padded 16px-font slab was the loudest
 * thing on the page */
.show-report {
  align-self: center;
  margin-top: var(--tor-space-3);
  min-height: 32px;
  padding: 0 20px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.show-report:hover { background: var(--color-intent-primary-bg-hover); }
.show-report:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

/* the tier line (Block 0 R1, lib/viewport.ts) — was 860px */
@media (max-width: 1023px) {
  .ov-grid { grid-template-columns: 1fr; }
}
</style>
