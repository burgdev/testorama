<script setup lang="ts">
/**
 * TestRun detail: identity header, properties/executor panel, results
 * table with status filter, report card (status endpoint → report dialog
 * or external link; openspec add-ui-refactor: the viewer opens IN-PLACE,
 * never navigates away — the runs context survives dialog open/close).
 */
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
const ResultsTree = defineAsyncComponent(() => import('@/components/report/ResultsTreeSidebar.vue'))
const RunOverview = defineAsyncComponent(() => import('@/components/report/RunOverviewView.vue'))
import { useRoute, useRouter } from 'vue-router'
import { NModal } from 'naive-ui'
import { api } from '@/api/client'
import type { TestRunDetail, ListEnvelope, ReportStatus, ResultItem } from '@/api/types'
import { absTime, humanDuration, relTime } from '@/lib/format'
import { canonicalReportUrl } from '@/lib/reportUrls'
import { readRunView, rememberRunView, type RunViewMode } from '@/lib/runView'
import { useToastStore } from '@/stores/toast'
import StatusChip from '@/components/StatusChip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import CounterBar from '@/components/CounterBar.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import { PreactIsland } from '@/lib/preactIsland'

// lazy per D3: the viewer components (dialog + pane) chunk separately —
// the main bundle never grows by the report surfaces
const ResultViewerPane = defineAsyncComponent(
  () => import('@/components/report/ResultViewerPane.vue'),
)
const ReportDialog = defineAsyncComponent(
  () => import('@/components/report/ReportDialog.vue'),
)

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const testrunId = computed(() => (route.params.testrunId as string) ?? '')

const testrun = ref<TestRunDetail | null>(null)
const loading = ref(false)
const error = ref<Error | null>(null)

// results
const results = ref<ResultItem[]>([])
const resultsTotal = ref(0)
const resultsLoading = ref(false)
const statusFilter = ref<string>('')
/** flaky toolbar toggle (critic P3-7): composes with the status filter
 *  via RSQL AND (';') — both apply at once. */
const flakyOnly = ref(false)
const visiblePage = ref(1)
const RESULTS_PAGE = 50
/** live client-side search over the loaded set (work order item 1) */
const searchQuery = ref('')
/** the grouping tabs (work order D): 'flat' = no grouping (the list);
 *  the fixed groupers = the tree sidebar's vocabulary */
const groupByMode = ref<'flat' | 'suite' | 'behaviors' | 'package' | 'file'>('flat')
/** the tree sidebar's group-by (flat mode → suite as the sensible default) */
const treeGroupBy = computed(() => {
  const g = groupByMode.value
  return g === 'flat' ? 'suite' : g
})
/** the tree sidebar echoes its own dropdown picks here (controlled
 *  binding, critic P1-2): the tabs and the sidebar stay ONE state. */
function onTreeGroupBy(g: string) {
  if (g !== 'flat') groupByMode.value = g as typeof groupByMode.value
}

/** the view mode (ladder 1): the OVERVIEW is the default landing; an
 *  explicit ?view= wins for the URL's life, and an explicit switch
 *  (Show report / Overview) is remembered for the session only. */
const viewMode = computed<RunViewMode>(() => {
  const q = route.query.view
  if (q === 'report') return 'report'
  if (q === 'overview') return 'overview'
  return readRunView() === 'report' ? 'report' : 'overview'
})
/** explicit switch: persists the choice (session) and puts it in the URL
 *  (shareable, back-button friendly via replace). */
function switchView(v: RunViewMode) {
  rememberRunView(v)
  void router.replace({ query: { ...route.query, view: v } })
}

const GROUPING_TABS = [
  { value: 'flat', label: 'Flat' },
  { value: 'suite', label: 'Suites' },
  { value: 'behaviors', label: 'Behaviors' },
  { value: 'package', label: 'Packages' },
  { value: 'file', label: 'Files' },
] as const

// report
const report = ref<ReportStatus | null>(null)
const reportError = ref('')

/** the report dialog target (add-ui-refactor): the wrapped viewer opens
 *  in-place — run-level 'Open report' and the pane's expand both land
 *  here. Null = closed; the route never changes, so the runs context
 *  (filters, selection, scroll) is exactly as it was on close. */
const reportDialog = ref<{
  testrunId: string
  layout: 'full' | 'single'
  resultId?: string
  title: string
  externalHref: string
} | null>(null)

let seq = 0
let rseq = 0

async function fetchDetail() {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    // A HIDDEN run loads only under the maintainer view (?show=hidden —
    // the server role-gates it); the deep link from the hidden-runs
    // toggle carries it, and the hide/unhide actions preserve it.
    const params: Record<string, string | number | undefined> = {}
    if ((route.query.show as string) === 'hidden') params.show = 'hidden'
    const env = await api<{ data: TestRunDetail }>(`/api/v1/projects/${project.value}/testruns/${testrunId.value}`, { params })
    if (mySeq !== seq) return
    testrun.value = env.data
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

// --- hide / unhide / delete (add-deletion-hiding) --------------------------
const hideBusy = ref(false)

// hideResult flips ONE result (Option A over the wire: the run's stored
// counters re-derive; the badge flips in place after refetch).
async function hideResult(r: ResultItem) {
  hideBusy.value = true
  try {
    await api(`/api/v1/projects/${project.value}/testruns/${testrunId.value}/results/${r.id}/${r.hidden ? 'unhide' : 'hide'}`, {
      method: 'POST',
      body: { reason: r.hidden ? 'unhidden from the run view' : 'hidden from the run view' },
    })
    toast.success(r.hidden ? 'Result unhidden — counters re-derived' : 'Result hidden — counters re-derived')
    await Promise.all([fetchDetail(), fetchResults()])
  } catch (err) {
    toast.error(((err as Error).message) || 'the action failed')
  } finally {
    hideBusy.value = false
  }
}

async function hideRun(hidden: boolean, purge = false) {
  if (!testrun.value) return
  if (purge && !window.confirm(
    'Delete this test run? It is hidden immediately; the retention GC removes its raw data and rows after the grace window. You can unhide before then to cancel.',
  )) return
  hideBusy.value = true
  try {
    await api(`/api/v1/projects/${project.value}/testruns/${testrunId.value}/${hidden ? 'hide' : 'unhide'}`, {
      method: 'POST',
      body: { reason: purge ? 'deleted from the run view' : 'hidden from the run view', purge },
    })
    toast.success(hidden ? (purge ? 'Run deleted (hidden; purge pending the GC window)' : 'Run hidden') : 'Run unhidden')
    if (!hidden) await router.replace({ query: { ...route.query, show: undefined } })
    await fetchDetail()
    void fetchResults()
  } catch (err) {
    toast.error(((err as Error).message) || 'the action failed')
  } finally {
    hideBusy.value = false
  }
}

async function fetchResults() {
  const mySeq = ++rseq
  resultsLoading.value = true
  try {
    const params: Record<string, string | number | undefined> = {
      limit: visiblePage.value * RESULTS_PAGE,
      order: 'seq:desc',
    }
    // status + flaky compose via RSQL AND (';') — both apply at once
    const clauses = [
      statusFilter.value ? `status==${statusFilter.value}` : '',
      flakyOnly.value ? 'flaky==true' : '',
    ].filter(Boolean)
    if (clauses.length) params.filter = clauses.join(';')
    if ((route.query.show as string) === 'hidden') params.show = 'hidden'
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${project.value}/testruns/${testrunId.value}/results`,
      { params },
    )
    if (mySeq !== rseq) return
    results.value = env.data
    resultsTotal.value = env.page?.total ?? env.data.length
  } catch (err) {
    if (mySeq !== rseq) return
    error.value = err as Error
  } finally {
    if (mySeq === rseq) resultsLoading.value = false
  }
}

async function fetchReport() {
  reportError.value = ''
  try {
    const env = await api<{ data: ReportStatus }>(
      `/api/v1/projects/${project.value}/testruns/${testrunId.value}/report`,
    )
    report.value = env.data
  } catch (err) {
    reportError.value = (err as Error).message
  }
}

function setStatusFilter(s: string) {
  statusFilter.value = statusFilter.value === s ? '' : s
  visiblePage.value = 1
  void fetchResults()
}

/** flaky toolbar toggle (critic P3-7): filters the list server-side
 *  (flaky==true); composes with the active status filter. */
function toggleFlaky() {
  flakyOnly.value = !flakyOnly.value
  visiblePage.value = 1
  void fetchResults()
}

watch(
  () => [project.value, testrunId.value],
  (_nv, ov) => {
    reportDialog.value = null
    // a testrun switch clears the compare picks (ids are run-scoped);
    // guarded by ov like the pane selection — the immediate run is mount
    if (ov) compareSel.value = []
    // Only an actual testrun CHANGE drops the pane selection (the old
    // testrun's ?r= must not leak into the new one). The immediate run is
    // the initial mount: a deep-linked ?r= is the payload, not a leak —
    // stripping it there was the deep-link bug (review B3).
    if (ov && route.query.r) closePane()
    void fetchDetail()
    void fetchResults()
    void fetchReport()
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  seq++
  rseq++
  pseq++
  paneMq?.removeEventListener('change', onPaneMq)
})

const STATUSES = ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const

// --- two-row compare selection (openspec add-result-compare): pick
// exactly two rows in the results list, Compare navigates to the
// side-by-side view. FIFO beyond two (the online-store pattern), and a
// testrun switch clears the picks — ids are run-scoped.
const compareSel = ref<string[]>([])
function toggleCompareSel(id: string) {
  const i = compareSel.value.indexOf(id)
  if (i >= 0) compareSel.value.splice(i, 1)
  else {
    compareSel.value.push(id)
    if (compareSel.value.length > 2) compareSel.value.shift()
  }
}
const compareReady = computed(() => compareSel.value.length === 2)
function compareSelected() {
  if (!compareReady.value) return
  const [left, right] = compareSel.value
  void router.push({
    name: 'compare-results',
    params: { project: project.value },
    query: { left, right, run: testrunId.value },
  })
}
const statusCounts = computed(() => {
  const c: Record<string, number> = {}
  if (testrun.value) {
    for (const s of STATUSES) c[s] = testrun.value.counters[s]
  }
  return c
})

const executorKeys = computed(() => {
  if (!testrun.value) return []
  return Object.keys(testrun.value.properties)
    .filter((k) => k === 'executor.type' || k.startsWith('build.') || k.startsWith('executor.'))
    .sort()
})
const otherProps = computed(() => {
  if (!testrun.value) return []
  return Object.keys(testrun.value.properties)
    .filter((k) => !executorKeys.value.includes(k))
    .sort()
})

/** The important few surfaced in the collapsed summary (review round 2):
 *  who ran it (executor/build name) and where it ran (build url) — enough
 *  context at a glance without opening the strip. */
const IMPORTANT_KEYS = ['executor.name', 'build.name', 'build.url', 'build.order', 'branch']
const importantProps = computed(() => {
  if (!testrun.value) return []
  return IMPORTANT_KEYS.filter((k) => testrun.value!.properties[k]).map((k) => ({
    k,
    v: String(testrun.value!.properties[k]).replace(/^https?:\/\/[^/]+\//, '…/').slice(0, 60),
  }))
})

const durationText = computed(() => {
  if (!testrun.value?.startedAt) return ''
  const end = testrun.value.endedAt ?? Date.now()
  return humanDuration(end - testrun.value.startedAt)
})

const searchedResults = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return results.value
  return results.value.filter(
    (r) =>
      (r.name ?? '').toLowerCase().includes(q) ||
      (r.fullName ?? '').toLowerCase().includes(q) ||
      (r.caseId ?? '').toLowerCase().includes(q) ||
      (r.stableKey ?? '').toLowerCase().includes(q),
  )
})
const shownResults = computed(() => searchedResults.value.slice(0, visiblePage.value * RESULTS_PAGE))
const canShowMore = computed(() => shownResults.value.length < searchedResults.value.length)

const reportHref = computed(() => {
  if (!report.value) return ''
  if (report.value.mode === 'link' && report.value.url) return report.value.url
  if (report.value.mode === 'embedded' && report.value.available && report.value.viewer) return report.value.viewer
  return ''
})
const reportIsExternal = computed(() => report.value?.mode === 'link')

/** run-level report dialog: the composed style view (tree + list +
 *  detail — D0.4: the dialog body is OUR report, not an iframe of the
 *  vendored app). The external-link button carries the canonical
 *  /report/ URL (same view, standalone). */
function openReportDialog() {
  if (!reportHref.value || reportIsExternal.value) return
  const title = testrun.value?.title || testrun.value?.externalRef || testrunId.value
  reportDialog.value = {
    testrunId: testrunId.value,
    layout: 'full',
    title,
    externalHref: canonicalReportUrl(testrunId.value),
  }
}

/** pane expand (per-result): the same dialog on the single-test layout —
 *  the composed detail standalone, full width. */
function openResultDialog(t: { testrunId: string; resultId: string; title: string; externalHref: string }) {
  reportDialog.value = { ...t, layout: 'single' }
}

// --- infinite scroll (work order item 1): the sentinel triggers the
// next page when it enters the viewport ------------------------------------
const loadMoreSentinel = ref<HTMLElement | null>(null)
let loadMoreObserver: IntersectionObserver | null = null

onMounted(() => {
  // jsdom (tests) lacks IntersectionObserver — guard, don't crash
  if (typeof IntersectionObserver === 'undefined') return
  loadMoreObserver = new IntersectionObserver(
    (entries) => {
      if (entries[0]?.isIntersecting && canShowMore.value && !resultsLoading.value) {
        visiblePage.value++
      }
    },
    { rootMargin: '200px' },
  )
  watch(loadMoreSentinel, (el) => {
    loadMoreObserver?.disconnect()
    if (el) loadMoreObserver?.observe(el)
  })
})
onBeforeUnmount(() => loadMoreObserver?.disconnect())

// --- per-result viewer pane (add-ui-refactor: one viewer, single-test
// route) ------------------------------------------------------------
// Deep-linkable: ?r={resultId} opens the wrapped viewer's single-test
// view as a right pane (>=1024px) or dialog (narrow). The pane keeps the
// list context — clicking rows only patches the query, never navigates.
const paneResultId = computed(() => (route.query.r as string) ?? '')
// Deep-linked ?r= can point at a result BEYOND the loaded pages (the
// list caps at 50/page): when it's not local, fetch that one row by id
// (the results endpoint filters on id==) instead of silently rendering
// no pane while the query sits in the URL. Empty answer = honest miss.
const paneExtra = ref<ResultItem | null>(null)
const paneLoading = ref(false)
const paneMissing = ref(false)
const paneError = ref('')
let pseq = 0
const paneResult = computed(() => {
  if (!paneResultId.value) return null
  return results.value.find((r) => r.id === paneResultId.value) ?? paneExtra.value
})
/** any ?r= in the URL opens the pane surface (even while resolving) */
const paneOpen = computed(() => !!paneResultId.value)

async function resolvePaneResult() {
  const id = paneResultId.value
  if (!id) {
    paneExtra.value = null
    paneMissing.value = false
    paneError.value = ''
    paneLoading.value = false
    return
  }
  if (resultsLoading.value) return // the list fetch re-triggers this watch when it lands
  if (results.value.some((r) => r.id === id)) {
    paneExtra.value = null
    paneMissing.value = false
    paneError.value = ''
    return
  }
  const mySeq = ++pseq
  paneLoading.value = true
  paneError.value = ''
  try {
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${project.value}/testruns/${testrunId.value}/results`,
      { params: { filter: `id==${id}`, limit: 1 } },
    )
    if (mySeq !== pseq || paneResultId.value !== id) return
    paneExtra.value = env.data[0] ?? null
    paneMissing.value = env.data.length === 0
  } catch (err) {
    if (mySeq !== pseq || paneResultId.value !== id) return
    paneExtra.value = null
    paneMissing.value = false
    paneError.value = (err as Error).message
  } finally {
    if (mySeq === pseq) paneLoading.value = false
  }
}
watch([paneResultId, results, resultsLoading], () => void resolvePaneResult())

const WIDE_PANE = 1024
const paneWide = ref(true)
let paneMq: MediaQueryList | null = null
function onPaneMq() {
  paneWide.value = !!paneMq?.matches
}

function openResult(r: ResultItem) {
  if (paneResultId.value === r.id) return
  router.replace({ query: { ...route.query, r: r.id } })
}
function closePane() {
  const q = { ...route.query }
  delete q.r
  router.replace({ query: q })
}

onMounted(() => {
  paneMq = window.matchMedia(`(min-width: ${WIDE_PANE}px)`)
  paneWide.value = paneMq.matches
  paneMq.addEventListener('change', onPaneMq)
})
</script>

<template>
  <!-- the RUN OVERVIEW (redesign E): the default landing for a testrun;
       ?view=report enters the browsing view -->
  <RunOverview
    v-if="viewMode === 'overview'"
    :key="testrunId"
    :project="project"
    :testrun-id="testrunId"
  />

  <section
    v-if="viewMode === 'report'"
    class="detail"
  >
    <nav
      class="crumbs"
      aria-label="Breadcrumb"
    >
      <router-link
        class="back"
        :to="{ name: 'testruns', params: { project } }"
      >
        <TorIcon
          name="back"
          :size="13"
        /> Test runs
      </router-link>
      <TorIcon
        name="chevron-right"
        :size="12"
      />
      <span class="tor-mono crumb-ref">{{ testrun?.externalRef || testrunId }}</span>
      <span class="crumbs-spacer" />
      <!-- one click back to the overview (ladder 1): an explicit switch,
          remembered for the session -->
      <button
        type="button"
        class="view-switch"
        data-testid="view-overview-btn"
        title="Back to the run overview"
        @click="switchView('overview')"
      >
        Overview
      </button>
    </nav>

    <LoadingSkeleton v-if="loading && !testrun" />
    <ErrorState
      v-else-if="error && !testrun"
      :message="error.message"
      @retry="fetchDetail()"
    />
    <template v-else-if="testrun">
      <header class="head">
        <div class="head-main">
          <div class="head-line">
            <StatusChip :status="testrun.verdict || 'unknown'" />
            <span
              v-if="testrun.lifecycle === 'live'"
              class="livetag"
            ><span
              class="tor-live-dot"
              aria-hidden="true"
            /> live now</span>
            <span
              v-else
              class="lifecycle"
            >{{ testrun.lifecycle }}</span>
            <span
              v-if="testrun.finishReason"
              class="reason"
            >finished by {{ testrun.finishReason }}</span>
            <span
              v-if="testrun.hidden"
              class="reason"
              :title="`hidden by ${testrun.hiddenBy || 'unknown'}${testrun.hiddenReason ? ` — ${testrun.hiddenReason}` : ''}`"
            >{{ testrun.purge ? 'deleted — purge pending' : 'hidden' }}</span>
            <span
              v-if="testrun.hidden"
              class="head-actions"
            >
              <button
                type="button"
                class="unhide-btn"
                :disabled="hideBusy"
                @click="hideRun(false)"
              >Unhide</button>
            </span>
            <span
              v-else
              class="head-actions"
            >
              <button
                type="button"
                class="hide-btn"
                :disabled="hideBusy"
                title="Hide this run — it exits every list, statistic, dashboard and report; maintainers can unhide it under ?show=hidden"
                @click="hideRun(true)"
              >Hide</button>
              <button
                type="button"
                class="hide-btn danger"
                :disabled="hideBusy"
                title="Hide with purge intent — the retention GC removes raw and rows after the grace window"
                @click="hideRun(true, true)"
              >Delete</button>
            </span>
          </div>
          <h1 class="title">
            {{ testrun.title || testrun.externalRef || testrun.id }}
            <span
              v-if="testrun.title && testrun.externalRef && testrun.title !== testrun.externalRef"
              class="title-ref tor-mono"
            >{{ testrun.externalRef }}</span>
          </h1>
          <p class="meta tor-nums">
            started {{ absTime(testrun.startedAt || testrun.createdAt) }} ({{ relTime(testrun.startedAt || testrun.createdAt) }})
            <template v-if="durationText">
              · ran {{ durationText }}
            </template>
            <template v-if="testrun.finishedAt">
              · finished {{ relTime(testrun.finishedAt) }}
            </template>
          </p>
        </div>
        <CounterBar
          class="head-counters"
          :counts="testrun.counters"
          :bar-width="'160px'"
        />
      </header>

      <!-- report card: routing decision from the status endpoint. Embedded
           mode opens the wrapped viewer IN-PLACE (report dialog); link mode
           is an external anchor — never iframed (spec 06). -->
      <div
        class="report-card"
        data-testid="report-card"
      >
        <template v-if="report">
          <template v-if="reportHref">
            <a
              v-if="reportIsExternal"
              class="report-open"
              :href="reportHref"
              target="_blank"
              rel="noopener noreferrer"
              data-testid="report-link"
            >
              <TorIcon
                name="external"
                :size="14"
              />
              Open external report
            </a>
            <button
              v-else
              class="report-open"
              type="button"
              data-testid="report-open"
              @click="openReportDialog()"
            >
              <TorIcon
                name="play"
                :size="14"
              />
              Open report
            </button>
            <span class="report-meta">mode: {{ report.mode }}<template v-if="report.synthesis_ok && report.synthesis_ok !== 'n/a'"> · synthesis {{ report.synthesis_ok }}</template></span>
          </template>
          <p
            v-else
            class="report-none"
          >
            No report available yet{{ testrun.lifecycle === 'live' ? ' — it renders when the testrun finishes' : '' }}.
          </p>
        </template>
        <p
          v-else-if="reportError"
          class="report-none"
        >
          Report status unavailable: {{ reportError }}
        </p>
        <p
          v-else
          class="report-none"
        >
          Report status…
        </p>
      </div>

      <!-- Executor & properties: a collapsed strip ABOVE the results (review
           round 2) — the important ones surface in the summary, everything
           else one click away; the results table + report pane take full width. -->
      <details
        class="props-strip"
        data-testid="props-strip"
      >
        <summary>
          <TorIcon
            name="chevron-right"
            :size="12"
          />
          <span class="props-summary">Executor &amp; properties</span>
          <span
            v-if="importantProps.length"
            class="props-important"
          >
            <span
              v-for="p in importantProps"
              :key="p.k"
              class="prop-chip tor-mono"
            >{{ p.k }}={{ p.v }}</span>
          </span>
          <span
            v-else
            class="props-none"
          >none recorded</span>
        </summary>
        <div class="props-grid">
          <section aria-label="Executor and build">
            <h2>Executor</h2>
            <dl v-if="executorKeys.length">
              <template
                v-for="k in executorKeys"
                :key="k"
              >
                <dt>{{ k }}</dt>
                <dd>
                  <a
                    v-if="k.endsWith('.url') && testrun!.properties[k].startsWith('http')"
                    :href="testrun!.properties[k]"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="tor-mono proplink"
                  >{{ testrun!.properties[k] }}</a>
                  <span
                    v-else
                    class="tor-mono"
                  >{{ testrun!.properties[k] }}</span>
                </dd>
              </template>
            </dl>
            <p
              v-else
              class="none"
            >
              No executor metadata on this testrun.
            </p>
          </section>
          <section aria-label="TestRun properties">
            <h2>Properties</h2>
            <dl v-if="otherProps.length">
              <template
                v-for="k in otherProps"
                :key="k"
              >
                <dt>{{ k }}</dt>
                <dd><span class="tor-mono">{{ testrun!.properties[k] }}</span></dd>
              </template>
            </dl>
            <p
              v-else
              class="none"
            >
              No properties recorded.
            </p>
          </section>
        </div>
      </details>

      <div
        class="results"
        :class="{ 'with-pane': paneOpen && paneWide }"
      >
        <div class="results-main">
          <div class="results-head">
            <div class="results-title">
              <h2>Results <span class="tor-nums results-count">{{ resultsTotal.toLocaleString() }}</span></h2>
              <!-- the honest counts story (ladder 4): the list carries every
                   attempt; the run's counters count tests. Reconciled here
                   instead of two numbers silently disagreeing. -->
              <p
                v-if="testrun?.counters && resultsTotal !== testrun.counters.total"
                class="results-attempts tor-nums"
                data-testid="results-attempts"
              >
                {{ resultsTotal.toLocaleString() }} attempts across {{ testrun.counters.total }} tests — retries included
              </p>
            </div>
            <p
              v-if="paneOpen && paneWide"
              class="results-hint"
            >
              click a row to open its report · this pane follows
            </p>
            <!-- two-row compare pick: appears once a row is checked -->
            <div
              v-if="compareSel.length"
              class="cmp-pick"
              data-testid="compare-pick"
            >
              <span class="tor-nums cmp-pick-n">{{ compareSel.length }}/2 picked</span>
              <button
                type="button"
                class="cmp-go"
                data-testid="compare-go"
                :disabled="!compareReady"
                :title="compareReady ? 'Compare the two picked results' : 'Pick one more row to compare'"
                @click="compareSelected"
              >
                {{ compareReady ? 'Compare' : 'Pick one more' }}
              </button>
              <button
                type="button"
                class="cmp-clear"
                data-testid="compare-clear"
                @click="compareSel = []"
              >
                Clear
              </button>
            </div>
            <div
              class="grouping-tabs"
              role="tablist"
              aria-label="Grouping"
            >
              <button
                v-for="g in GROUPING_TABS"
                :key="g.value"
                class="gtab"
                type="button"
                role="tab"
                :aria-selected="groupByMode === g.value"
                :class="{ on: groupByMode === g.value }"
                :data-testid="`grouping-${g.value}`"
                @click="groupByMode = g.value"
              >
                {{ g.label }}
              </button>
            </div>
            <div
              class="status-filters"
              role="group"
              aria-label="Filter results by status"
            >
              <input
                v-model="searchQuery"
                class="search-input"
                type="text"
                placeholder="Search…"
                aria-label="Search results"
                data-testid="results-search"
                spellcheck="false"
              >
              <button
                v-for="s in STATUSES"
                :key="s"
                class="stfilter"
                :class="[s, { on: statusFilter === s }]"
                type="button"
                :aria-pressed="statusFilter === s"
                :disabled="!statusCounts[s]"
                @click="setStatusFilter(s)"
              >
                <span
                  class="tor-status-dot"
                  :class="s"
                  aria-hidden="true"
                />
                {{ s }} <span class="n tor-nums">{{ statusCounts[s] }}</span>
              </button>
              <!-- the flaky FILTER toggle (P3-7): Allure's ⟳ icon, filters
                   server-side; the new-fails chip is run-level only -->
              <button
                v-if="testrun?.counters?.flaky"
                type="button"
                class="stfilter marker-toggle"
                :class="{ on: flakyOnly }"
                :aria-pressed="flakyOnly"
                data-testid="flaky-toggle"
                title="Show only flaky results — retries disagreed within this testrun"
                @click="toggleFlaky"
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
                />
                flaky <span class="n tor-nums">{{ testrun.counters.flaky }}</span>
              </button>
              <span
                v-if="testrun?.counters?.newFails"
                class="stfilter marker-chip-static"
                title="New failures in this run (no open-defect link). Run-level counter — results do not carry a per-row new flag yet."
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineAlertsNew, size: 'xs' }"
                />
                new <span class="n tor-nums">{{ testrun.counters.newFails }}</span>
              </span>
            </div>
          </div>

          <!-- TREE MODE (v-if: mounts the lazy tree when toggled) -->
          <div
            v-if="groupByMode !== 'flat'"
            class="tree-container"
          >
            <component
              :is="ResultsTree"
              :project="project"
              :testrun-id="testrunId"
              :group-by="treeGroupBy"
              :hide-group-by="true"
              @update:group-by="onTreeGroupBy"
              @select="(node: unknown) => {
                const n = node as { type?: string; result?: { id?: string } } | null
                if (n?.type === 'result' && n.result?.id) {
                  router.replace({ query: { ...route.query, r: n.result.id } })
                }
              }"
            />
          </div>

          <!-- counts reconciliation (work order item 5): one story -->
          <p
            v-if="testrun?.counters && statusFilter"
            class="counts-recon"
            data-testid="counts-reconciliation"
          >
            {{ testrun.counters.total }} total
            <template v-if="statusFilter">
              · {{ statusCounts[statusFilter] || 0 }} shown (filtered by {{ statusFilter }})
            </template>
          </p>

          <!-- flaky + new markers (work order F → critic P3-7): toolbar
               toggles in Allure's spot — flaky FILTERS the list
               (flaky==true); new is run-level only (no per-result new
               flag exists server-side), so it stays an honest chip. -->
          <!-- FLAT MODE: hide via CSS class on the section, NOT a wrapper -->
          <p
            v-if="groupByMode === 'flat' && resultsLoading && !results.length"
            class="results-loading"
            aria-busy="true"
          >
            Loading results…
          </p>
          <EmptyState
            v-else-if="groupByMode === 'flat' && !results.length"
            :title="
              statusFilter
                ? `No ${statusFilter} results`
                : flakyOnly
                  ? 'No flaky results'
                  : 'Nothing here yet'
            "
            :hint="
              statusFilter
                ? 'Clear the status filter to see every attempt.'
                : flakyOnly
                  ? 'No result in this run carries the flaky flag. The run counter counts cases whose retries disagreed — the flag itself rides the results wire, which this run does not set.'
                  : 'This run has no results yet. Upload a results dir, or keep watching: live runs stream in here as attempts land.'
            "
          />
          <div
            v-else-if="groupByMode === 'flat'"
            class="rtablewrap"
          >
            <table
              class="rtable"
              data-testid="results-table"
            >
              <thead>
                <tr>
                  <th scope="col">
                    <span class="tor-sr">Pick to compare</span>
                  </th>
                  <th scope="col">
                    <span class="tor-sr">Status</span>
                  </th>
                  <th scope="col">
                    Test
                  </th>
                  <th scope="col">
                    Duration
                  </th>
                  <th
                    scope="col"
                    class="rwhen-h"
                  >
                    When
                  </th>
                  <th scope="col">
                    <span class="tor-sr">Badges</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="r in shownResults"
                  :key="r.id"
                  :data-result="r.id"
                  class="clickable"
                  :class="{ open: r.id === paneResultId }"
                  tabindex="0"
                  :aria-current="r.id === paneResultId ? 'true' : undefined"
                  title="Open this test's report"
                  @click="openResult(r)"
                  @keydown.enter.prevent="openResult(r)"
                >
                  <td class="rcbx">
                    <input
                      type="checkbox"
                      class="cmp-check"
                      :checked="compareSel.includes(r.id)"
                      :aria-label="`Pick ${r.name || r.id} for compare`"
                      :data-testid="`cmp-check-${r.id}`"
                      @click.stop
                      @change="toggleCompareSel(r.id)"
                    >
                  </td>
                  <td class="rstatus">
                    <StatusLabel :status="r.status" />
                    <!-- Allure's exact markers next to the status (ladder 3):
                         ⟳ flaky (retries disagreed) / ⟳ retry (of an
                         earlier attempt). NEW is run-level only — no
                         per-result flag ships on the wire yet. -->
                    <span
                      v-if="r.flaky"
                      class="row-marker flaky"
                      title="Flaky — retries disagreed within this testrun"
                      :data-testid="`marker-flaky-${r.id}`"
                    >
                      <PreactIsland
                        :comp="SvgIcon"
                        :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
                      />
                    </span>
                    <span
                      v-else-if="r.retryOf"
                      class="row-marker"
                      title="Retry of an earlier result"
                      :data-testid="`marker-retry-${r.id}`"
                    >
                      <PreactIsland
                        :comp="SvgIcon"
                        :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
                      />
                    </span>
                  </td>
                  <td class="rname">
                    <div class="rname-main">
                      {{ r.name || r.fullName || r.stableKey }}
                    </div>
                    <div
                      v-if="r.message"
                      class="rmsg"
                      :title="r.message"
                    >
                      {{ r.message }}
                    </div>
                  </td>
                  <td class="tor-mono rdur">
                    {{ humanDuration(r.duration) }}
                  </td>
                  <td class="tor-nums rwhen">
                    {{ relTime(r.startMs || r.createdAt) }}
                  </td>
                  <td class="badges">
                    <span
                      v-if="!r.isLatest"
                      class="badge old"
                      title="Superseded by a later retry of the same test"
                    >superseded</span>
                    <span
                      v-if="r.hidden"
                      class="badge old"
                      :title="`hidden by ${r.hiddenBy || 'unknown'}${r.hiddenReason ? ` — ${r.hiddenReason}` : ''}`"
                    >{{ r.purge ? 'deleted†' : 'hidden' }}</span>
                    <button
                      type="button"
                      class="badge hide-act"
                      :title="r.hidden ? 'Unhide this result (the run\u2019s counters re-derive back)' : 'Hide this result — the run\u2019s stored counters re-derive (the audited exception to the frozen snapshot)'"
                      @click.stop="hideResult(r)"
                    >
                      {{ r.hidden ? 'unhide' : 'hide' }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div
            v-if="canShowMore"
            class="rmore"
          >
            <button
              type="button"
              class="more-btn"
              @click="visiblePage++"
            >
              Show {{ Math.min(RESULTS_PAGE, results.length - shownResults.length) }} more
            </button>
          </div>
        </div>

        <!-- right pane (desktop): the wrapped viewer's single-test route
             beside the list. Renders for ANY ?r= — resolving (loading),
             honest miss (result pruned / stale link) and fetch error
             states included. -->
        <aside
          v-if="paneOpen && paneWide"
          class="result-pane"
          aria-label="Single-test report"
        >
          <ResultViewerPane
            v-if="paneResult"
            :project="project"
            :testrun-id="testrunId"
            :result="paneResult"
            :report-mode="report ? report.mode : 'unknown'"
            :external-url="report?.url"
            @close="closePane"
            @expand="openResultDialog"
          />
          <div
            v-else-if="paneLoading"
            class="pane-state"
            aria-busy="true"
          >
            Loading result…
          </div>
          <div
            v-else
            class="pane-state"
            data-testid="pane-missing"
          >
            <template v-if="paneError">
              <p class="pane-state-title">
                Result unavailable
              </p>
              <p class="pane-state-hint">
                {{ paneError }}
              </p>
              <button
                class="pane-state-btn"
                type="button"
                @click="resolvePaneResult()"
              >
                Retry
              </button>
            </template>
            <template v-else>
              <p class="pane-state-title">
                Result not found
              </p>
              <p class="pane-state-hint">
                This link points at a result that is not in this testrun — it may have
                been pruned, or the link is stale.
              </p>
            </template>
            <button
              class="pane-state-btn"
              type="button"
              @click="closePane"
            >
              Close
            </button>
          </div>
        </aside>
      </div>

      <!-- dialog (narrow): same pane, modal placement -->
      <NModal
        v-if="paneOpen && !paneWide"
        :show="true"
        class="result-pane-modal"
        @update:show="closePane"
      >
        <div
          class="modal-body"
          role="dialog"
          aria-label="Single-test report"
        >
          <ResultViewerPane
            v-if="paneResult"
            :project="project"
            :testrun-id="testrunId"
            :result="paneResult"
            :report-mode="report ? report.mode : 'unknown'"
            :external-url="report?.url"
            @close="closePane"
            @expand="openResultDialog"
          />
          <div
            v-else-if="paneLoading"
            class="pane-state"
            aria-busy="true"
          >
            Loading result…
          </div>
          <div
            v-else
            class="pane-state"
            data-testid="pane-missing"
          >
            <p class="pane-state-title">
              Result not found
            </p>
            <p class="pane-state-hint">
              This link points at a result that is not in this testrun.
            </p>
            <button
              class="pane-state-btn"
              type="button"
              @click="closePane"
            >
              Close
            </button>
          </div>
        </div>
      </NModal>

      <!-- the report dialog: run-level 'Open report' and pane-expand both
           render the wrapped viewer here, in-place (context preserved). -->
      <ReportDialog
        v-if="reportDialog"
        :testrun-id="reportDialog.testrunId"
        :layout="reportDialog.layout"
        :result-id="reportDialog.resultId"
        :title="reportDialog.title"
        :external-href="reportDialog.externalHref"
        @close="reportDialog = null"
      />
    </template>
  </section>
</template>

<style scoped>
.detail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.crumbs {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-link-text);
  text-decoration: none;
}
.back:hover {
  color: var(--color-link-text-hover);
}
.crumb-ref {
  color: var(--color-text-secondary);
}
.crumbs-spacer {
  flex: 1;
}
/* one click back to the overview (ladder 1) */
.view-switch {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 2px 10px;
  cursor: pointer;
}
.view-switch:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.view-switch:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--tor-space-6);
  flex-wrap: wrap;
}
.head-line {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  margin-bottom: var(--tor-space-2);
}
.livetag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--tor-live-pulse);
  font-weight: 500;
  font-size: var(--tor-text-sm);
}
.lifecycle,
.reason {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.head-actions {
  margin-left: 12px;
  display: inline-flex;
  gap: 6px;
}
.head-actions button {
  font-size: var(--tor-text-sm);
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border);
  background: transparent;
  color: var(--color-text-secondary);
  padding: 1px 10px;
  cursor: pointer;
}
.head-actions button:hover {
  color: var(--color-text-primary);
}
.head-actions button.danger {
  border-color: var(--color-status-failed-border);
  color: var(--color-status-failed-text);
}
.hide-act {
  cursor: pointer;
  background: transparent;
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.title-ref {
  font-size: var(--tor-text-sm);
  font-weight: 400;
  color: var(--color-text-muted);
}
.meta {
  margin: var(--tor-space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.head-counters {
  flex: none;
  padding-top: var(--tor-space-2);
}

.report-card {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 0;
  border: none;
  background: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  flex-wrap: wrap;
}
.report-open {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 14px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  text-decoration: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.report-open:hover {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.report-meta,
.report-none {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

/* Executor & properties strip (review round 2): collapsed above the
 * results — important chips in the summary, full grid one click away. */
.props-strip {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.props-strip summary {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: var(--tor-row-height);
  padding: 0 var(--tor-space-4);
  cursor: pointer;
  list-style: none;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  flex-wrap: wrap;
}
.props-strip summary::-webkit-details-marker {
  display: none;
}
.props-strip summary:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.props-strip[open] summary .tor-icon-chevron {
  transform: rotate(90deg);
}
.props-summary {
  font-weight: 500;
  color: var(--color-text-primary);
  white-space: nowrap;
}
.props-important {
  display: inline-flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  min-width: 0;
}
.prop-chip {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  font-size: 11px;
  color: var(--color-text-secondary);
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.props-none {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.props-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: var(--tor-space-6);
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-4);
  border-top: 1px solid var(--color-border-subtle);
}
.props-grid h2 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.props-grid dl {
  margin: 0;
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 4px var(--tor-space-3);
  font-size: var(--tor-text-xs);
}
.props-grid dt {
  color: var(--color-text-muted);
  white-space: nowrap;
}
.props-grid dd {
  margin: 0;
  min-width: 0;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.proplink {
  color: var(--color-link-text);
}
.none {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

.results-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.results-head h2 {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.results-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
/* the attempts-vs-tests reconciliation (ladder 4) */
.results-attempts {
  margin: 0;
  font-size: 11px;
  color: var(--color-text-muted);
}
.results-hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

/* --- two-row compare pick (add-result-compare) ------------------------- */
.cmp-pick {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 2px 6px 2px 10px;
  border: 1px solid var(--tor-chip-border);
  border-radius: 999px;
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-xs);
}
.cmp-pick-n {
  color: var(--color-text-secondary);
}
.cmp-go {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 2px 10px;
  cursor: pointer;
}
.cmp-go:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.cmp-go:disabled {
  opacity: 0.55;
  cursor: default;
}
.cmp-clear {
  border: 0;
  background: none;
  padding: 2px 4px;
  font: inherit;
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
  cursor: pointer;
}
.cmp-clear:hover {
  color: var(--color-link-text-hover);
}
.rcbx {
  width: 34px;
  text-align: center;
}
.cmp-check {
  accent-color: var(--color-accent-bg-subtle);
  cursor: pointer;
}

/* --- per-result pane layout (add-ui-complete) --------------------------- */
.results.with-pane {
  display: grid;
  /* User feedback: the pane needs MORE width, the list less — the pane is
   * the focus surface (steps/errors/attachments), the list only picks. */
  grid-template-columns: minmax(0, 1fr) minmax(480px, min(46%, 720px));
  gap: var(--tor-space-4);
  align-items: stretch;
  /* PER-PANE SCROLLING (work order): each side gets its own scroll
   * container — no scroll chaining, the panes never fight the page.
   * The grid fills the viewport minus the header; children overflow. */
  height: calc(100vh - 120px);
  overflow: hidden;
}
.results.with-pane > * {
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
/* the detail pane's sticky elements stay within ITS scroll container */
.results.with-pane > .viewer-pane {
  position: relative;
}
/* Reflow under the pane: the list gives up its widest discretionary column
 * (When — relative time is recoverable from the pane/context) instead of
 * clipping or overlapping it (review: pane overlapped the WHEN column). */
.results.with-pane .rwhen,
.results.with-pane .rwhen-h {
  display: none;
}
.results.with-pane .rname {
  max-width: 360px;
}
.results-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
/* The table shrinks (not overflows) under the pane: long assertion
 * messages scroll INSIDE the list box instead of pushing the grid wide
 * and crowding the pane (user report: overlap + no room). */
.rtablewrap {
  min-width: 0;
  overflow-x: auto;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
}
.rtablewrap .rtable {
  border: 0;
}
/* The pane box is a FIXED-HEIGHT column (per-pane scroll law, pinned by
 * tests/scrollLaw.spec.ts): the sticky offset (16) + topbar (48) + the
 * content pane's bottom padding (24) — the viewer document scrolls
 * inside its frame; neither this pane nor the document ever scrolls.
 * When the topbar grows (filter chips wrap) the excess shows as the
 * content pane's own scrollbar — a pane, never the document. */
.result-pane {
  position: sticky;
  top: var(--tor-space-4);
  height: calc(100dvh - 88px);
  display: flex;
  flex-direction: column;
  min-width: 0;
  /* One solid surface, never a floating overlay: the pane reads as a
   * panel of the page, opaque in both themes, lifting off the gutter
   * with the sm shadow (DESIGN.md v2 elevation). */
  padding: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
  overflow: hidden;
}
/* deep-link resolution states: loading / honest miss / fetch error */
.pane-state {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-6) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  align-items: flex-start;
}
.pane-state-title {
  margin: 0;
  font-weight: 600;
  color: var(--color-text-primary);
}
.pane-state-hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.pane-state-btn {
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 4px 12px;
  cursor: pointer;
}
.pane-state-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
@media (max-width: 1023px) {
  .results.with-pane {
    grid-template-columns: 1fr;
  }
}
.modal-body {
  margin: 6vh auto 0;
  width: min(920px, 94vw);
  height: 80dvh;
  padding: 0;
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.clickable {
  cursor: pointer;
}
.clickable:hover {
  background: var(--color-row-bg-hover);
}
.clickable:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
tr.open td {
  /* selection reads NEUTRAL on dark (--tor-row-selected, web-brand
   * review 4.2): the spring tint on a failed row read "passed-ish" */
  background: var(--tor-row-selected);
}
tr.open .rname-main {
  color: var(--color-intent-primary-text);
}
.results-count {
  color: var(--color-text-muted);
  font-weight: 400;
  margin-left: 4px;
}
.status-filters {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.stfilter {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.stfilter:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.stfilter:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.stfilter.on {
  border-color: var(--color-focus-ring);
  color: var(--color-text-primary);
  background: var(--color-nav-item-bg-active);
}
.stfilter.on.failed {
  border-color: var(--color-status-failed-border);
}
.stfilter.on.broken {
  border-color: var(--color-status-broken-border);
}
.stfilter.on.passed {
  border-color: var(--color-status-passed-border);
}
.stfilter.on.skipped {
  border-color: var(--color-status-skipped-border);
}
.stfilter.on.unknown {
  border-color: var(--color-status-unknown-border);
}
/* the count badge (critic P2-4): Allure's filled stadium — bold numeral
 * on the FILLED status color, per status, active or not. */
.stfilter .n {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 16px;
  padding: 0 5px;
  border-radius: var(--tor-radius-pill);
  font-size: 11px;
  font-weight: 600;
  line-height: 1;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.stfilter.failed .n {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.stfilter.broken .n {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-on-bg);
}
.stfilter.passed .n {
  background: var(--color-status-passed-bg);
  color: var(--color-status-passed-on-bg);
}
.stfilter.skipped .n,
.stfilter.unknown .n {
  background: var(--color-control-bg);
  color: var(--color-text-muted);
}
/* the flaky toggle + the new-fails chip share the filter anatomy; the
 * toggle's ON state carries the accent ring like the status filters */
.stfilter.marker-toggle .n {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-on-bg);
}
.stfilter.marker-toggle.on {
  border-color: var(--color-status-broken-border);
}
.stfilter.marker-chip-static {
  cursor: default;
}
.stfilter.marker-chip-static .n {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.stfilter :deep(.preact-island),
.stfilter :deep(svg) {
  display: inline-flex;
}
.results-loading {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  padding: var(--tor-space-4);
}
.rtable {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
  background: var(--color-bg-primary);
}
.rtable th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 8px 12px;
  background: var(--color-bg-canvas);
  border-bottom: 1px solid var(--color-border-subtle);
}
.rtable td {
  padding: 6px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: top;
}
.rtable tbody tr:last-child td {
  border-bottom: 0;
}
.rname {
  max-width: 480px;
}
.rname-main {
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.rmsg {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-status-failed-text);
  margin-top: 2px;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rdur,
.rwhen {
  color: var(--color-text-muted);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.badges {
  white-space: nowrap;
}
/* Allure's exact markers next to the status label (ladder 3): ⟳ flaky
 * (broken-tinted, matching the tree leaves) / ⟳ retry (muted) */
.rstatus {
  white-space: nowrap;
}
.row-marker {
  display: inline-flex;
  align-items: center;
  margin-left: 5px;
  color: var(--color-text-muted);
  vertical-align: middle;
}
.row-marker.flaky {
  color: var(--color-status-broken-text);
}
.row-marker :deep(.preact-island),
.row-marker :deep(svg) {
  display: inline-flex;
}
.badge {
  display: inline-block;
  padding: 0 7px;
  margin-left: 4px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-secondary);
}
.rmore {
  display: flex;
  justify-content: center;
  padding: var(--tor-space-3);
}
.more-btn {
  padding: 5px 16px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.more-btn:hover {
  background: var(--color-control-bg-hover);
}

/* live search (work order item 1) — NOTE: this tail sat AFTER the
 * style block's closing tag (a pre-existing SFC bug — every rule below
 * was dead until the tag moved to the file end, lane ladder round) */
.search-input {
  height: 28px;
  flex: 1;
  min-width: 160px;
  max-width: 280px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.search-input:focus {
  border-color: var(--color-focus-ring);
  outline: none;
}
/* infinite scroll sentinel: invisible, just tall enough to trigger */
.load-more-sentinel {
  height: 1px;
  width: 100%;
}

.grouping-tabs {
  display: inline-flex;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-subtle);
}
.gtab {
  padding: 6px 14px 8px;
  border: 0;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.gtab:hover { color: var(--color-text-primary); }
.gtab.on {
  color: var(--color-nav-item-text-active);
  border-bottom-color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.tree-container {
  min-height: 300px;
  max-height: calc(100vh - 200px);
  overflow-y: auto;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-2) 0;
}

/* the flaky + new toolbar chips (work order F → critic P3-7): Allure's
 * own icons, inline in the status filter row. The old standalone
 * marker row above the table is gone. */

/* counts reconciliation: one honest story */
.counts-recon {
  margin: 0;
  padding: 0 var(--tor-space-2);
  font-size: 11px;
  color: var(--color-text-muted);
  white-space: nowrap;
}
</style>
