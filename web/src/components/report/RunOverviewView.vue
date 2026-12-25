<script setup lang="ts">
/**
 * RunOverviewView (redesign E — the Allure-style landing): a card grid
 * that opens when you visit a testrun, BEFORE the report view. Left:
 * summary donut + environment; right: trend + executor. A big Show
 * report button enters the browsing view.
 *
 * Data sources (all existing):
 *   - the testrun detail (counters, verdict, properties): THE HOST'S READ,
 *     never its own (openspec fix-false-facts R2: the report's two panes
 *     state one run, through a switch and while a live run moves)
 *   - the dashboards verdict-trend aggregate (the chart helper is reused),
 *     the one read this view makes, again for each run id
 *   - properties split into environment (declared env.*) vs executor
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import { useTheme } from '@/composables/useTheme'
import { failText } from '@/lib/errorText'
import { absTime, humanDuration, runTimeFact } from '@/lib/format'
import { reportRoutePath } from '@/lib/reportUrls'
import { safeHref } from '@/lib/safeUrl'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorStatusCounts from '@/components/ui/TorStatusCounts.vue'
import StatusDonut from '@/components/report/StatusDonut.vue'

import { VChart, CHART_TEXT_STYLE, chartAnim, useChartTheme } from '@/lib/echartsCore'
import { verdictTrendOption } from '@/lib/dashboardCharts'
import type { TestRunDetail, TrendPoint } from '@/api/types'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const { resolved } = useTheme()
const { chartTheme } = useChartTheme()
const { compact } = useViewport()

const props = defineProps<{
  project: string
  testrunId: string
  /** the host's read of the test run */
  testrun?: TestRunDetail | null
  /** embedded in the report's overview pane (report-ux-refinements
   *  item 2): drops the Show report button — the reader is already IN
   *  the report (Allure's own overview has no such exit; it IS the
   *  landing) */
  embedded?: boolean
}>()

/** the host's run, and only when it is the one this address names: a
 *  switch never shows the previous run's facts under the new id */
const run = computed(() => (props.testrun?.id === props.testrunId ? props.testrun : null))

// trend data (the dashboards aggregate)
const trendPoints = ref<TrendPoint[]>([])
const trendError = ref('')
/** the run id whose trend read has answered */
const trendFor = ref('')
const loading = computed(() => !run.value || trendFor.value !== props.testrunId)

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
  // chartAnim is spread here EXPLICITLY (S1b fix round, review finding
  // 4): verdictTrendOption carries it through its own ANIM, but the
  // mount's option build owns the §6.4 contract too — a builder whose
  // mock (or future refactor) drops the spread must not put the trend
  // chart back on ECharts' 1000ms default.
  //
  // THE COMPACT TIER HAS NO LEGEND (fix-micro-2026-12-05; the report
  // head's UI review of record, P2-2): inside the run-summary sheet's
  // ~300px body the five verdict words wrap and the second row painted
  // over the plot's top y-axis label. The builder's own hide mode drops
  // the block (the chart language's legend rule; the dashboards' compact
  // law for the same builder): the run-totals card above the trend is
  // the colour key, the tap tooltip lists every series with its colour.
  // NOT `compact` in the context: that is the whole compact chart law,
  // whose label budget would cut the sheet's one full run label down to
  // two slot-width stubs. NOT a measured width threshold: a number tuned
  // to one font and five words is no token. The x labels do not move.
  return {
    textStyle: { ...CHART_TEXT_STYLE },
    ...chartAnim(),
    ...verdictTrendOption(trendPoints.value, {
      scheme: resolved.value,
      widthPx: trendWidth.value,
      display: compact.value ? { legend: 'hide' } : undefined,
    }),
  }
})

let trendSeq = 0
async function loadTrend() {
  const seq = ++trendSeq
  const id = props.testrunId
  trendFor.value = ''
  trendPoints.value = []
  trendError.value = ''
  try {
    const trend = await api<{ data?: { results?: { data?: TrendPoint[] }[] } }>(`/api/v1/projects/${encodeURIComponent(props.project)}/dashboards/data`, {
      method: 'POST',
      body: { queries: [{ ref: 't', type: 'verdict-trend', query: { source: 'runs', window: { limit: 20 } } }] },
    })
    if (seq !== trendSeq) return
    trendPoints.value = trend.data?.results?.[0]?.data ?? []
  } catch (err) {
    if (seq !== trendSeq) return
    trendError.value = failText('The trend could not be loaded', err)
  }
  trendFor.value = id
}

watch(() => [props.project, props.testrunId] as const, () => void loadTrend(), { immediate: true })

// --- summary numbers ---
const counters = computed(() => run.value?.counters)

const donutCounts = computed(() => {
  const c = counters.value
  return c
    ? {
        passed: c.passed,
        failed: c.failed,
        broken: c.broken,
        skipped: c.skipped,
        ariaLabel: `${c.total} results: ${c.passed} passed, ${c.failed} failed, ${c.broken} broken, ${c.skipped} skipped`,
      }
    : null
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

/** ── THE TREND BARS ARE RUN LINKS (overhaul-test-detail, the owner:
 *  "In the test overview the trend bars should be clickable as well
 *  (same as dashboard)") — the dashboard's run-link interaction
 *  (WidgetRenderer + dashboardCharts' item-9 law): each x position is
 *  one run; the click opens that run's report through the NAMED route
 *  (never a raw URL), the session flags (?nav=0/?show=hidden — the
 *  backContract query-keep law) riding along; the pointer cursor and
 *  the visually-hidden anchor strip (canvas is opaque to keyboard and
 *  screen readers) are the same affordances the dashboard ships. */
function openRun(testrunId: string) {
  if (!testrunId) return
  void router.push({
    name: 'testrun-report',
    params: { ...projectParams(props.project), testrunId },
    query: { ...route.query },
  })
}

function onTrendClick(params: { dataIndex?: number }) {
  const target = trendPoints.value[params.dataIndex ?? -1]
  if (target) openRun(target.testrunId)
}

/** the a11y fallback list's rows: label + the route path (a
 *  same-origin /projects/… path by construction; the TEMPLATE routes
 *  it through safeHref at the href sink) — real anchors so
 *  middle-click and open-in-new-tab work */
const trendRunLinks = computed(() =>
  trendPoints.value.map((p) => ({
    testrunId: p.testrunId,
    label: p.title || p.testrunId,
    path: reportRoutePath(props.project, p.testrunId, projectParams(props.project).spaceId),
  })),
)

const durationText = computed(() => {
  const r = run.value
  if (!r?.startedAt) return ''
  const end = r.endedAt ?? Date.now()
  return humanDuration(end - r.startedAt)
})

/** "started …" and the duration; a run without a start reads "created" */
const metaText = computed(() => {
  const r = run.value
  if (!r) return ''
  const t = runTimeFact(r)
  return [`${t.word} ${absTime(t.at)}`, durationText.value].filter(Boolean).join(' · ')
})
/** the upload's own time, where it differs from the start: a title, never
 *  a second printed time */
const metaTitle = computed(() => {
  const r = run.value
  return r?.startedAt && r.createdAt !== r.startedAt ? `created ${absTime(r.createdAt)}` : undefined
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
        >{{ run.verdict === 'no-results' ? 'no results' : (run.verdict || 'unknown') }}</span>
        <span
          class="ov-meta tor-nums"
          :title="metaTitle"
        >{{ metaText }}</span>
        <slot name="actions" />
      </header>

      <!-- the card grid -->
      <div class="ov-grid">
        <!-- LEFT: the run totals (fix-run-totals-design →
             fix-report-overview §2b): the STACKED card — heading,
             the 144px donut centered, then the STAT number row
             beneath at full card width (Allure's anatomy: name above,
             the icon-disc swatch, bold count; the capsule row under
             the donut is retired from the overview — the row
             replaces it) — then the triage chips -->
        <div class="ov-card ov-summary">
          <h2>Run totals</h2>
          <!-- the SHARED donut (fix-case-view-parity P0-2, the
               overview ruling 2c): Allure's own ring at 144 — the
               center figure is the oracle's floor rule
               (formatPassShare) computed inside the component -->
          <StatusDonut
            v-if="donutCounts"
            :passed="donutCounts.passed"
            :failed="donutCounts.failed"
            :broken="donutCounts.broken"
            :skipped="donutCounts.skipped"
            :size="144"
            label="passed"
            :summary="donutCounts.ariaLabel"
          />
          <!-- THE STAT NUMBER ROW (ruling 2a/2b): Total leads with Σ,
             worst-first, the name ladder measured by the group —
             names on while they fit, all off together, compact
             truncated figures, then the 3-column grid -->
          <TorStatusCounts
            v-if="counters"
            class="ov-totals"
            :counts="counters"
            variant="stat"
            name="auto"
          />
          <!-- THE TRIAGE CHIPS (overhaul-test-detail): the retired
               Summary panel's flaky/untriaged/known figures ride the
               totals card — the counters story lives in ONE place, and
               the overview is that place since the tab layout law -->
          <div
            v-if="counters && (counters.flaky || counters.newFails || counters.knownFails)"
            class="ov-chips"
          >
            <span
              v-if="counters.flaky"
              class="ov-chip flaky"
              title="Cases whose retries disagreed within this testrun"
            ><TorIcon
              name="flaky"
              :size="12"
            /> flaky <b class="tor-nums">{{ counters.flaky }}</b></span>
            <span
              v-if="counters.newFails"
              class="ov-chip"
              title="Failures with no open-defect link at finish"
            ><TorIcon
              name="status-new"
              :size="12"
            /> untriaged <b class="tor-nums">{{ counters.newFails }}</b></span>
            <span
              v-if="counters.knownFails"
              class="ov-chip"
              title="Failures linked to open defects at finish"
            ><!-- ENTITY GLYPH (fix-defect-icon-system §2b.2): the
                 defect-linked chip reads ENTITY_GLYPH.defects through
                 TorIcon — never a raw id, never the entity drift -->
              <TorIcon
                :name="ENTITY_GLYPH.defects"
                :size="12"
              /> known <b class="tor-nums">{{ counters.knownFails }}</b></span>
          </div>
        </div>

        <!-- RIGHT: trend chart — every bar is a RUN LINK (the owner:
             "the trend bars should be clickable as well (same as
             dashboard)"); the hidden anchor strip is the keyboard/AT
             path (the canvas is opaque to both) -->
        <div
          ref="trendEl"
          class="ov-card ov-trend"
        >
          <h2>Trend</h2>
          <!-- KEYED BY THE TIER: ECharts merges a new option into the
               old one, so a legend already drawn would outlive the
               option that dropped it (a window narrowed across 640 with
               the sheet open); the flip re-mounts the chart clean -->
          <VChart
            v-if="trendOption"
            :key="compact ? 'trend-compact' : 'trend-wide'"
            :option="trendOption"
            :theme="chartTheme"
            autoresize
            class="trend-chart"
            @click="onTrendClick"
          />
          <p
            v-else-if="trendError"
            class="state bad"
            role="alert"
          >
            {{ trendError }}
          </p>
          <p
            v-else
            class="state"
          >
            No trend data
          </p>
          <ul
            v-if="trendRunLinks.length"
            class="trend-runlinks"
            aria-label="Open a run shown in the trend"
            data-testid="trend-runlinks"
          >
            <li
              v-for="l in trendRunLinks"
              :key="l.testrunId"
            >
              <a
                :href="safeHref(l.path)"
                :title="l.testrunId"
                @click.prevent="openRun(l.testrunId)"
              >{{ l.label }}</a>
            </li>
          </ul>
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
  /* the S6 fix round: the headline's tight tracking rides the token
   * (the raw -0.01em was the last L13 violator in-zone) */
  letter-spacing: var(--tor-tracking-tight);
}
.ov-verdict {
  padding: 2px 10px;
  border-radius: var(--tor-radius-pill);
  font-size: var(--tor-text-xs);
  font-weight: 600;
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
 * muted text; the word is the palette's lowercase "no results", like
 * every verdict word since fix-report-anatomy retired the capitalize */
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

/* run totals card (fix-report-overview §2b): the STACKED card —
 * the heading leads left like every ov-card, the 144px donut centers,
 * the STAT number row rides beneath at full card width (Allure's
 * widget row: left-aligned, 16px item gaps, the divider after
 * Total), the name ladder measured against the card's width */
.ov-summary {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.ov-summary h2 {
  align-self: flex-start;
}
.ov-totals {
  margin-top: var(--tor-space-4);
  align-self: stretch;
  max-width: 100%;
}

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

/* THE TRIAGE CHIPS: the retired Summary panel's figures — the same
 * quiet-chip anatomy (bordered pill, bold numeral), the amber unstable
 * family for flaky (DESIGN.md law — never a status hue) */
.ov-chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 6px;
  margin-top: var(--tor-space-2);
}
.ov-chip {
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
.ov-chip b {
  color: var(--color-text-primary);
}
.ov-chip.flaky {
  color: var(--tor-status-unstable-text);
  background: var(--tor-status-unstable-bg-subtle);
  border-color: var(--tor-status-unstable-border);
}
.ov-chip.flaky b {
  color: var(--tor-status-unstable-text);
}

/* THE TREND RUN LINKS (the a11y strip, the dashboard's pattern):\n * hidden by clip (focusable, unlike display/visibility hiding),
 * revealed on focus-within as an overlay chip row pinned to the
 * card's bottom edge */
.ov-trend {
  position: relative;
}
.trend-runlinks {
  position: absolute;
  left: var(--tor-space-2);
  bottom: var(--tor-space-2);
  z-index: 3;
  display: flex;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-2);
  margin: 0;
  padding: 3px var(--tor-space-2);
  list-style: none;
  max-width: calc(100% - var(--tor-space-4));
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  box-shadow: var(--tor-shadow-md);
  clip-path: inset(50%);
}
.trend-runlinks:focus-within {
  clip-path: none;
}
.trend-runlinks a {
  font-size: var(--tor-text-2xs);
  color: var(--color-link-text);
  text-decoration: none;
  white-space: nowrap;
  /* inline-block: the coarse-pointer floor (audit S-C5) can size a
   * block box, never a bare inline one — the chips are nowrap
   * anyway, so the flow is identical at fine pointers */
  display: inline-block;
}
.trend-runlinks a:hover {
  text-decoration: underline;
}
.trend-runlinks a:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}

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

/* the tier line (Block 0 R1, lib/viewport.ts) — was 860px */
@media (max-width: 1023px) {
  .ov-grid { grid-template-columns: 1fr; }
}
</style>
