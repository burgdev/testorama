<script setup lang="ts">
/**
 * TestRun detail — THE OVERVIEW (openspec add-report-redesign): the
 * report is where a run OPENS now (the two-panel route); this page is
 * the run's management home — the identity cards (RunOverviewView: the
 * summary donut, trend, environment, executor + Show report), the
 * properties strip, and the results management table (per-result
 * hide/unhide, compare picks, status/flaky filters, search).
 *
 * The old ?view=/?r= view-mode + pane mechanics are GONE (URL law: the
 * report route's #<hash> replaces ?r=; the overview is a destination,
 * never an interstitial). A row click opens THE REPORT with that test
 * selected (hash deep-link).
 */
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
const RunOverview = defineAsyncComponent(() => import('@/components/report/RunOverviewView.vue'))
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { TestRunDetail, ListEnvelope, ResultItem } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import StatusLabel from '@/components/StatusLabel.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import { PreactIsland } from '@/lib/preactIsland'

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
/** flaky toolbar toggle: composes with the status filter via RSQL AND
 *  (';') — both apply at once. */
const flakyOnly = ref(false)
const visiblePage = ref(1)
const RESULTS_PAGE = 50
/** live client-side search over the loaded set */
const searchQuery = ref('')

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

// --- THE 3-DOT ACTIONS MENU (ux-overhaul P2, the report menu pattern) -------
const ovMenuOpen = ref(false)
const ovMenuBtn = ref<HTMLButtonElement | null>(null)
const ovMenuEl = ref<HTMLElement | null>(null)

function openOvMenu(from: 'first' | 'last') {
  ovMenuOpen.value = true
  void nextTick(() => {
    const items = ovMenuEl.value?.querySelectorAll<HTMLButtonElement>('.ov-menu-item:not([disabled])')
    if (!items?.length) return
    ;(from === 'first' ? items[0] : items[items.length - 1])!.focus()
  })
}

function onOvMenuKey(e: KeyboardEvent) {
  const menu = ovMenuEl.value
  const items = menu ? Array.from(menu.querySelectorAll<HTMLButtonElement>('.ov-menu-item:not([disabled])')) : []
  const idx = items.indexOf(document.activeElement as HTMLButtonElement)
  const move = (to: number) => {
    e.preventDefault()
    items[Math.max(0, Math.min(items.length - 1, to))]?.focus()
  }
  if (e.key === 'ArrowDown') move(idx < 0 ? 0 : idx + 1)
  else if (e.key === 'ArrowUp') move(idx < 0 ? items.length - 1 : idx - 1)
  else if (e.key === 'Escape') {
    e.preventDefault()
    ovMenuOpen.value = false
    ovMenuBtn.value?.focus()
  }
}

function onOvDocClick(e: MouseEvent) {
  if (ovMenuOpen.value && !(e.target as HTMLElement).closest('.ov-menuwrap')) ovMenuOpen.value = false
}

// hideResult flips ONE result (Option A over the wire: the run's stored
// counters re-derive; the badge flips in place after refetch).
async function hideResult(r: ResultItem) {
  hideBusy.value = true
  try {
    await api(`/api/v1/projects/${project.value}/testruns/${testrunId.value}/results/${r.id}/${r.hidden ? 'unhide' : 'hide'}`, {
      method: 'POST',
      body: { reason: r.hidden ? 'unhidden from the run view' : 'hidden from the run view' },
    })
    toast.success(r.hidden ? 'Result unhidden: counters re-derived' : 'Result hidden: counters re-derived')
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

function setStatusFilter(s: string) {
  statusFilter.value = statusFilter.value === s ? '' : s
  visiblePage.value = 1
  void fetchResults()
}

/** the flaky toolbar toggle: filters the list server-side
 *  (flaky==true); composes with the active status filter. */
function toggleFlaky() {
  flakyOnly.value = !flakyOnly.value
  visiblePage.value = 1
  void fetchResults()
}

watch(
  () => [project.value, testrunId.value],
  () => {
    void fetchDetail()
    void fetchResults()
  },
  { immediate: true },
)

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
// a testrun switch clears the compare picks (ids are run-scoped): the
// watcher fires immediately too — the guard keeps the FIRST mount clean
watch(
  () => [project.value, testrunId.value],
  (_nv, ov) => {
    if (ov) compareSel.value = []
  },
  { immediate: true },
)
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
  // ONE HOME PER DATUM (ux-overhaul P2): env.* and executor./build.*
  // live in the overview's Environment/Executor cards — never here
  return Object.keys(testrun.value.properties)
    .filter(
      (k) =>
        !executorKeys.value.includes(k) &&
        !k.startsWith('env.') &&
        !k.startsWith('environment.'),
    )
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

/** a row click opens THE REPORT (URL law): the two-panel surface with
 *  this test selected — the #<hash> IS the selection. */
function openResult(r: ResultItem) {
  void router.push({
    name: 'testrun-report',
    params: { project: project.value, testrunId: testrunId.value },
    hash: `#${r.id}`,
  })
}

// --- infinite scroll: the sentinel triggers the next page when it
// enters the viewport ------------------------------------
const loadMoreSentinel = ref<HTMLElement | null>(null)
let loadMoreObserver: IntersectionObserver | null = null

onMounted(() => {
  // the actions menu's click-outside closer (ux-overhaul P2)
  document.addEventListener('click', onOvDocClick)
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
onBeforeUnmount(() => {
  document.removeEventListener('click', onOvDocClick)
  loadMoreObserver?.disconnect()
})
</script>

<template>
  <!-- the identity cards + Show report live in the overview component;
       the management tail (props strip + results table) renders below -->
  <RunOverview
    :key="testrunId"
    :project="project"
    :testrun-id="testrunId"
  >
    <template #actions>
      <!-- THE 3-DOT MENU (ux-overhaul P2, was two bare buttons): the same
           menu pattern the report header uses — keyboard-complete, danger
           styling on the destructive entries, confirmations preserved. -->
      <span
        v-if="testrun"
        class="ov-menuwrap"
      >
        <button
          ref="ovMenuBtn"
          type="button"
          class="ov-menubtn"
          aria-label="Run actions menu"
          title="Run actions"
          :aria-haspopup="'menu'"
          :aria-expanded="ovMenuOpen"
          @click="ovMenuOpen = !ovMenuOpen"
          @keydown.down.prevent="openOvMenu('first')"
          @keydown.up.prevent="openOvMenu('last')"
        >
          <TorIcon
            name="more"
            :size="16"
          />
        </button>
        <div
          v-if="ovMenuOpen"
          ref="ovMenuEl"
          class="ov-menu"
          role="menu"
          aria-label="Run actions"
          @keydown="onOvMenuKey"
        >
          <button
            v-if="testrun.hidden"
            type="button"
            class="ov-menu-item"
            role="menuitem"
            data-testid="ov-menu-unhide"
            :disabled="hideBusy"
            @click="ovMenuOpen = false; hideRun(false)"
          >
            Unhide run
          </button>
          <template v-else>
            <button
              type="button"
              class="ov-menu-item"
              role="menuitem"
              data-testid="ov-menu-hide"
              :disabled="hideBusy"
              @click="ovMenuOpen = false; hideRun(true)"
            >
              Hide run
            </button>
            <button
              type="button"
              class="ov-menu-item danger"
              role="menuitem"
              data-testid="ov-menu-delete"
              :disabled="hideBusy"
              title="Hide with purge intent: the retention GC removes raw and rows after the grace window"
              @click="ovMenuOpen = false; hideRun(true, true)"
            >
              Delete run…
            </button>
          </template>
        </div>
      </span>
    </template>
  </RunOverview>

  <LoadingSkeleton v-if="loading && !testrun" />
  <ErrorState
    v-else-if="error && !testrun"
    :message="error.message"
    @retry="fetchDetail()"
  />
  <template v-else-if="testrun">
    <!-- OTHER properties (ux-overhaul P2, the three-ways fix): the
         overview cards above own env.* and executor./build.* — this
         strip lists ONLY what they do not carry; it hides entirely when
         there is nothing else. -->
    <details
      v-if="otherProps.length"
      class="props-strip"
      data-testid="props-strip"
    >
      <summary>
        <TorIcon
          name="chevron-right"
          :size="12"
        />
        <span class="props-summary">Other properties</span>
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
      <!-- one section only: the REST (env.* and executor./build.* live in
           the overview cards — ux-overhaul P2, one home per datum) -->
      <div class="props-grid">
        <section aria-label="Other properties">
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
            No other properties recorded.
          </p>
        </section>
      </div>
    </details>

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
            {{ resultsTotal.toLocaleString() }} attempts across {{ testrun.counters.total }} tests: retries included
          </p>
        </div>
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
          <!-- the flaky FILTER toggle: Allure's ⟳ icon, filters
               server-side; the new-fails chip is run-level only -->
          <button
            v-if="testrun?.counters?.flaky"
            type="button"
            class="stfilter marker-toggle"
            :class="{ on: flakyOnly }"
            :aria-pressed="flakyOnly"
            data-testid="flaky-toggle"
            title="Show only flaky results: retries disagreed within this testrun"
            @click="toggleFlaky"
          >
            <PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
            />
            flaky <span class="n tor-nums">{{ testrun.counters.flaky }}</span>
          </button>
          <span
            v-if="testrun?.counters?.newFails"
            class="stfilter marker-chip-static"
            title="New failures in this run (no open-defect link). Run-level counter: results do not carry a per-row new flag yet."
          >
            <PreactIsland
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineAlertsNew, size: 'xs' }"
            />
            new <span class="n tor-nums">{{ testrun.counters.newFails }}</span>
          </span>
        </div>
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

      <p
        v-if="resultsLoading && !results.length"
        class="results-loading"
        aria-busy="true"
      >
        Loading results…
      </p>
      <EmptyState
        v-else-if="!results.length"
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
              ? 'No result in this run carries the flaky flag. The run counter counts cases whose retries disagreed: the flag itself rides the results wire, which this run does not set.'
              : 'This run has no results yet. Upload a results dir, or keep watching: live runs stream in here as attempts land.'
        "
      />
      <div
        v-else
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
              tabindex="0"
              title="Open this test in the report"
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
                  title="Flaky: retries disagreed within this testrun"
                  :data-testid="`marker-flaky-${r.id}`"
                >
                  <PreactIsland
                    :comp="SvgIcon"
                    :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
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
                  :class="`rmsg-${r.status}`"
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
                  :title="`hidden by ${r.hiddenBy || 'unknown'}${r.hiddenReason ? `: ${r.hiddenReason}` : ''}`"
                >{{ r.purge ? 'deleted†' : 'hidden' }}</span>
                <button
                  type="button"
                  class="badge hide-act row-action"
                  :title="r.hidden ? 'Unhide this result (the run\u2019s counters re-derive back)' : 'Hide this result: the run\u2019s stored counters re-derive (the audited exception to the frozen snapshot)'"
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
        <div
          ref="loadMoreSentinel"
          class="load-more-sentinel"
          aria-hidden="true"
        />
      </div>
    </div>
  </template>
</template>

<style scoped>
.detail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
/* the actions slot rides the overview's header (RunOverviewView owns
 * the header markup): THE 3-DOT MENU (ux-overhaul P2) — same vocabulary
 * as the report header's menu */
.ov-menuwrap {
  position: relative;
  display: inline-flex;
  margin-left: 8px;
}
.ov-menubtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.ov-menubtn:hover:not(:disabled),
.ov-menubtn:focus-visible:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ov-menubtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ov-menu {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  z-index: 40;
  display: flex;
  flex-direction: column;
  padding: 4px;
  min-width: 170px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
}
.ov-menu-item {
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
.ov-menu-item:hover:not(:disabled),
.ov-menu-item:focus-visible:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.ov-menu-item:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.ov-menu-item:disabled {
  opacity: 0.45;
  cursor: default;
}
.ov-menu-item.danger {
  color: var(--color-status-failed-text);
}
.ov-menu-item.danger:hover:not(:disabled),
.ov-menu-item.danger:focus-visible:not(:disabled) {
  background: var(--color-status-failed-bg-subtle);
}
.hide-act {
  cursor: pointer;
  background: transparent;
}
/* PER-ROW ACTION (ux-overhaul P2, was a button on every row): the hide
 * affordance reveals on row hover/focus — quiet rows by default, the
 * action exactly when the cursor is already there. Keyboard focus on
 * the button itself always shows it. */
.rtable tbody tr .row-action {
  visibility: hidden;
}
.rtable tbody tr:hover .row-action,
.rtable tbody tr:focus-within .row-action,
.row-action:focus-visible {
  visibility: visible;
}

/* Executor & properties strip: collapsed above the results — important
 * chips in the summary, full grid one click away. */
.props-strip {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  margin-top: var(--tor-space-4);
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

.results-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  margin-top: var(--tor-space-4);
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
.results-attempts {
  margin: 0;
  font-size: 11px;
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
.rtablewrap {
  min-width: 0;
  overflow-x: auto;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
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
/* the message line follows the ROW's status (ux-overhaul P1-4): a
 * skip reason is never failed-red — failed/broken read their status
 * text, skipped reads the slate, anything else stays muted. */
.rmsg {
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  margin-top: 2px;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rmsg-failed {
  color: var(--color-status-failed-text);
}
.rmsg-broken {
  color: var(--color-status-broken-text);
}
.rmsg-skipped {
  color: var(--color-status-skipped-text);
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
  /* flaky is the amber unstable family — never a broken-red (P1-4) */
  color: var(--tor-status-unstable-text);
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
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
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
.load-more-sentinel {
  height: 1px;
  width: 100%;
}
.counts-recon {
  margin: 0;
  padding: 0 var(--tor-space-2);
  font-size: 11px;
  color: var(--color-text-muted);
  white-space: nowrap;
}
</style>
