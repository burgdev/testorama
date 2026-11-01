<script setup lang="ts">
/**
 * Launch detail: identity header, properties/executor panel, results
 * table with status filter, report card (status endpoint → link or
 * embedded viewer; spec 06 routing decision).
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { LaunchDetail, ListEnvelope, ReportStatus, ResultItem } from '@/api/types'
import { absTime, humanDuration, relTime } from '@/lib/format'
import StatusChip from '@/components/StatusChip.vue'
import CounterBar from '@/components/CounterBar.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const route = useRoute()

const project = computed(() => (route.params.project as string) ?? '')
const launchId = computed(() => (route.params.launchId as string) ?? '')

const launch = ref<LaunchDetail | null>(null)
const loading = ref(false)
const error = ref<Error | null>(null)

// results
const results = ref<ResultItem[]>([])
const resultsTotal = ref(0)
const resultsLoading = ref(false)
const statusFilter = ref<string>('')
const visiblePage = ref(1)
const RESULTS_PAGE = 50

// report
const report = ref<ReportStatus | null>(null)
const reportError = ref('')
const embeddedOpen = ref(false)

let seq = 0
let rseq = 0

async function fetchDetail() {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const env = await api<{ data: LaunchDetail }>(`/api/v1/projects/${project.value}/launches/${launchId.value}`)
    if (mySeq !== seq) return
    launch.value = env.data
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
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
    if (statusFilter.value) params.filter = `status==${statusFilter.value}`
    const env = await api<ListEnvelope<ResultItem>>(
      `/api/v1/projects/${project.value}/launches/${launchId.value}/results`,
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
      `/api/v1/projects/${project.value}/launches/${launchId.value}/report`,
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

watch(
  () => [project.value, launchId.value],
  () => {
    embeddedOpen.value = false
    void fetchDetail()
    void fetchResults()
    void fetchReport()
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  seq++
  rseq++
})

const STATUSES = ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const
const statusCounts = computed(() => {
  const c: Record<string, number> = {}
  if (launch.value) {
    for (const s of STATUSES) c[s] = launch.value.counters[s]
  }
  return c
})

const executorKeys = computed(() => {
  if (!launch.value) return []
  return Object.keys(launch.value.properties)
    .filter((k) => k === 'executor.type' || k.startsWith('build.') || k.startsWith('executor.'))
    .sort()
})
const otherProps = computed(() => {
  if (!launch.value) return []
  return Object.keys(launch.value.properties)
    .filter((k) => !executorKeys.value.includes(k))
    .sort()
})

const durationText = computed(() => {
  if (!launch.value?.startedAt) return ''
  const end = launch.value.endedAt ?? Date.now()
  return humanDuration(end - launch.value.startedAt)
})

const shownResults = computed(() => results.value.slice(0, visiblePage.value * RESULTS_PAGE))
const canShowMore = computed(() => shownResults.value.length < results.value.length)

const reportHref = computed(() => {
  if (!report.value) return ''
  if (report.value.mode === 'link' && report.value.url) return report.value.url
  if (report.value.mode === 'embedded' && report.value.available && report.value.viewer) return report.value.viewer
  return ''
})
const reportIsExternal = computed(() => report.value?.mode === 'link')
</script>

<template>
  <section class="detail">
    <nav
      class="crumbs"
      aria-label="Breadcrumb"
    >
      <router-link
        class="back"
        :to="{ name: 'launches', params: { project } }"
      >
        <TorIcon
          name="back"
          :size="13"
        /> Launches
      </router-link>
      <TorIcon
        name="chevron-right"
        :size="12"
      />
      <span class="tor-mono crumb-ref">{{ launch?.externalRef || launchId }}</span>
    </nav>

    <LoadingSkeleton v-if="loading && !launch" />
    <ErrorState
      v-else-if="error && !launch"
      :message="error.message"
      @retry="fetchDetail()"
    />
    <template v-else-if="launch">
      <header class="head">
        <div class="head-main">
          <div class="head-line">
            <StatusChip :status="launch.verdict || 'unknown'" />
            <span
              v-if="launch.lifecycle === 'live'"
              class="livetag"
            ><span
              class="tor-live-dot"
              aria-hidden="true"
            /> live now</span>
            <span
              v-else
              class="lifecycle"
            >{{ launch.lifecycle }}</span>
            <span
              v-if="launch.finishReason"
              class="reason"
            >finished by {{ launch.finishReason }}</span>
          </div>
          <h1 class="title">
            {{ launch.title || launch.externalRef || launch.id }}
            <span
              v-if="launch.title && launch.externalRef && launch.title !== launch.externalRef"
              class="title-ref tor-mono"
            >{{ launch.externalRef }}</span>
          </h1>
          <p class="meta tor-nums">
            started {{ absTime(launch.startedAt || launch.createdAt) }} ({{ relTime(launch.startedAt || launch.createdAt) }})
            <template v-if="durationText">
              · ran {{ durationText }}
            </template>
            <template v-if="launch.finishedAt">
              · finished {{ relTime(launch.finishedAt) }}
            </template>
          </p>
        </div>
        <CounterBar
          class="head-counters"
          :counts="launch.counters"
          :bar-width="'160px'"
        />
      </header>

      <!-- report card: routing decision from the status endpoint -->
      <div
        class="report-card"
        data-testid="report-card"
      >
        <template v-if="report">
          <template v-if="reportHref">
            <a
              class="report-open"
              :href="reportHref"
              :target="reportIsExternal ? '_blank' : undefined"
              :rel="reportIsExternal ? 'noopener noreferrer' : undefined"
              :data-testid="'report-link'"
            >
              <TorIcon
                name="external"
                :size="14"
              />
              {{ reportIsExternal ? 'Open external report' : 'Open report' }}
            </a>
            <button
              v-if="!reportIsExternal"
              class="report-inline"
              type="button"
              :aria-expanded="embeddedOpen"
              @click="embeddedOpen = !embeddedOpen"
            >
              {{ embeddedOpen ? 'Hide embedded view' : 'Show embedded view' }}
            </button>
            <span class="report-meta">mode: {{ report.mode }}<template v-if="report.synthesis_ok && report.synthesis_ok !== 'n/a'"> · synthesis {{ report.synthesis_ok }}</template></span>
          </template>
          <p
            v-else
            class="report-none"
          >
            No report available yet{{ launch.lifecycle === 'live' ? ' — it renders when the launch finishes' : '' }}.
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
      <div
        v-if="embeddedOpen && reportHref && !reportIsExternal"
        class="report-frame-wrap"
      >
        <iframe
          :src="reportHref"
          class="report-frame"
          title="Embedded Allure report"
          loading="lazy"
        />
      </div>

      <div class="columns">
        <aside class="props">
          <section
            class="prop-group"
            aria-label="Executor and build"
          >
            <h2>Executor</h2>
            <dl v-if="executorKeys.length">
              <template
                v-for="k in executorKeys"
                :key="k"
              >
                <dt>{{ k }}</dt>
                <dd>
                  <a
                    v-if="k.endsWith('.url') && launch!.properties[k].startsWith('http')"
                    :href="launch!.properties[k]"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="tor-mono proplink"
                  >{{ launch!.properties[k] }}</a>
                  <span
                    v-else
                    class="tor-mono"
                  >{{ launch!.properties[k] }}</span>
                </dd>
              </template>
            </dl>
            <p
              v-else
              class="none"
            >
              No executor metadata on this launch.
            </p>
          </section>
          <section
            class="prop-group"
            aria-label="Launch properties"
          >
            <h2>Properties</h2>
            <dl v-if="otherProps.length">
              <template
                v-for="k in otherProps"
                :key="k"
              >
                <dt>{{ k }}</dt>
                <dd><span class="tor-mono">{{ launch!.properties[k] }}</span></dd>
              </template>
            </dl>
            <p
              v-else
              class="none"
            >
              No properties recorded.
            </p>
          </section>
        </aside>

        <div class="results">
          <div class="results-head">
            <h2>Results <span class="tor-nums results-count">{{ resultsTotal.toLocaleString() }}</span></h2>
            <div
              class="status-filters"
              role="group"
              aria-label="Filter results by status"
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
                {{ s }} <span class="tor-nums">{{ statusCounts[s] }}</span>
              </button>
            </div>
          </div>
          <p
            v-if="resultsLoading && !results.length"
            class="results-loading"
            aria-busy="true"
          >
            Loading results…
          </p>
          <EmptyState
            v-else-if="!results.length"
            :title="statusFilter ? `No ${statusFilter} results` : 'No results'"
            :hint="statusFilter ? 'Clear the status filter to see all results.' : 'This launch has no ingested results.'"
          />
          <table
            v-else
            class="rtable"
            data-testid="results-table"
          >
            <thead>
              <tr>
                <th scope="col">
                  <span class="tor-sr">Status</span>
                </th>
                <th scope="col">
                  Test
                </th>
                <th scope="col">
                  Duration
                </th>
                <th scope="col">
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
              >
                <td>
                  <StatusChip
                    :status="r.status"
                    compact
                  />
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
                <td class="tor-nums rdur">
                  {{ humanDuration(r.duration) }}
                </td>
                <td class="tor-nums rwhen">
                  {{ relTime(r.startMs || r.createdAt) }}
                </td>
                <td class="badges">
                  <span
                    v-if="r.flaky"
                    class="badge flaky"
                    title="Retries disagreed within this launch"
                  >flaky</span>
                  <span
                    v-if="r.retryOf"
                    class="badge retry"
                    title="Retry of an earlier result"
                  >retry</span>
                  <span
                    v-if="!r.isLatest"
                    class="badge old"
                    title="Superseded by a later retry"
                  >latest: no</span>
                </td>
              </tr>
            </tbody>
          </table>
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
      </div>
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
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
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
  padding-top: var(--tor-space-2);
}

.report-card {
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
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.report-open:hover {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.report-inline {
  padding: 5px 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.report-inline:hover {
  background: var(--color-control-bg-hover);
}
.report-meta,
.report-none {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.report-frame-wrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  overflow: hidden;
  background: var(--color-bg-primary);
}
.report-frame {
  width: 100%;
  height: 640px;
  border: 0;
  display: block;
}

.columns {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: var(--tor-space-6);
  align-items: start;
}
@media (max-width: 1100px) {
  .columns {
    grid-template-columns: 1fr;
  }
}
.props {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.prop-group {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
}
.prop-group h2 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.prop-group dl {
  margin: 0;
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 4px var(--tor-space-3);
  font-size: var(--tor-text-xs);
}
.prop-group dt {
  color: var(--color-text-muted);
  white-space: nowrap;
}
.prop-group dd {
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
  border-radius: 999px;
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
.results-loading {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  padding: var(--tor-space-4);
}
.rtable {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  overflow: hidden;
}
.rtable th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 8px 12px;
  background: var(--color-bg-secondary);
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
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.badges {
  white-space: nowrap;
}
.badge {
  display: inline-block;
  padding: 0 7px;
  margin-left: 4px;
  border-radius: 999px;
  font-size: var(--tor-text-xs);
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-secondary);
}
.badge.flaky {
  color: var(--color-intent-primary-text);
  border-color: var(--color-intent-primary-text);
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
</style>
