<script setup lang="ts">
/**
 * Projects landing (openspec add-ui-refactor; relabeled + view toggle
 * add-report-refinements item 1): the promoted projects overview — the
 * app landing and first nav item ("Projects", formerly "Dashboard").
 * Health at a glance (last-run verdict, pass rate, result counters) in
 * CARDS (default) or LIST (the table), the choice persisted per user in
 * localStorage. A recent-runs card rail built from the same per-project
 * latest-run fetches sits above (the testruns API is project-scoped; the
 * cards are the newest run per project, newest first).
 */
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { api } from '@/api/client'
import type { ListEnvelope, TestRunItem } from '@/api/types'
import { passRatePct, relTime } from '@/lib/format'
import StatusLabel from '@/components/StatusLabel.vue'
import CounterBar from '@/components/CounterBar.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const router = useRouter()
const projects = useProjectsStore()

/** the projects presentation (item 1): cards (default) or the list
 *  table — persisted per user in localStorage (the amendment's letter:
 *  localStorage, not the server pref seam — this preference must
 *  survive even where the settings seam is unavailable). */
type ProjectsView = 'cards' | 'list'
const VIEW_KEY = 'tor-projects-view'
function readStoredView(): ProjectsView {
  try {
    return localStorage.getItem(VIEW_KEY) === 'list' ? 'list' : 'cards'
  } catch {
    return 'cards' // storage unreadable — the default stands
  }
}
const view = ref<ProjectsView>(readStoredView())
function setView(v: ProjectsView) {
  view.value = v
  try {
    localStorage.setItem(VIEW_KEY, v)
  } catch {
    /* keep the in-memory choice; persistence is best-effort */
  }
}

const loading = ref(true)
/** latest testrun per project id (parallel bounded fetches; a miss is an
 *  honest '—', never a blocker for the dashboard itself) */
const latest = ref<Record<string, TestRunItem>>({})

onMounted(async () => {
  await projects.load(true)
  loading.value = false
  // last run per project: limit 1, newest first (a few projects = a few
  // cheap parallel calls; the dashboard shows the first page only)
  await Promise.all(
    projects.items.slice(0, 20).map(async (p) => {
      try {
        const env = await api<ListEnvelope<TestRunItem>>(
          `/api/v1/projects/${p.id}/testruns`,
          { params: { limit: 1, order: 'created:desc' } },
        )
        if (env.data.length) latest.value[p.id] = env.data[0]
      } catch {
        /* no verdict column for this project — still listed */
      }
    }),
  )
})

const recentId = computed(() => {
  let best = ''
  let bestAt = 0
  for (const p of projects.items) {
    if ((p.lastTestRunAt ?? 0) > bestAt) {
      bestAt = p.lastTestRunAt ?? 0
      best = p.id
    }
  }
  return best
})

/** recent-runs rail: newest run per project that has one, newest first */
const recentRuns = computed(() =>
  Object.entries(latest.value)
    .map(([projectId, run]) => ({ projectId, run }))
    .sort((a, b) => (b.run.createdAt ?? 0) - (a.run.createdAt ?? 0))
    .slice(0, 6),
)

/** THE pass rate (shared passRatePct): passed/total — skipped never
 *  counts as passed; the report's summary and this column agree. */
function passRate(p: { id: string }): string {
  const l = latest.value[p.id]
  const r = l ? passRatePct(l.counters) : null
  return r === null ? '—' : `${r}%`
}

function open(id: string) {
  void router.push({ name: 'testruns', params: { project: id } })
}

function openRun(projectId: string, runId: string) {
  void router.push({ name: 'testrun-report', params: { project: projectId, testrunId: runId } })
}

function retry() {
  void projects.load(true)
}
</script>

<template>
  <section class="landing">
    <header class="head">
      <div>
        <h1 class="title">
          Projects
        </h1>
        <p
          v-if="projects.items.length"
          class="subtitle tor-nums"
        >
          {{ projects.items.length }} project{{ projects.items.length === 1 ? '' : 's' }}
        </p>
      </div>
      <!-- the view toggle (item 1): cards (default) or the list table,
           persisted per user. Segmented control — one aria-pressed ON
           state, keyboard-native buttons. -->
      <div
        v-if="projects.items.length"
        class="viewtoggle"
        role="group"
        aria-label="Projects view"
        data-testid="projects-view-toggle"
      >
        <button
          type="button"
          class="vt-btn"
          :class="{ on: view === 'cards' }"
          :aria-pressed="view === 'cards'"
          title="Card view"
          data-testid="projects-view-cards"
          @click="setView('cards')"
        >
          <TorIcon
            name="grid"
            :size="15"
          />
          <span class="tor-sr">Card view</span>
        </button>
        <button
          type="button"
          class="vt-btn"
          :class="{ on: view === 'list' }"
          :aria-pressed="view === 'list'"
          title="List view"
          data-testid="projects-view-list"
          @click="setView('list')"
        >
          <TorIcon
            name="rows"
            :size="15"
          />
          <span class="tor-sr">List view</span>
        </button>
      </div>
    </header>

    <LoadingSkeleton v-if="loading" />
    <ErrorState
      v-else-if="projects.error"
      :message="`Projects unavailable: ${projects.error}`"
      guidance="Check the server is reachable and your API key is valid (Settings)."
      @retry="retry"
    />
    <EmptyState
      v-else-if="!projects.items.length"
      title="No projects yet"
      hint="Upload results for a project and it appears here: curl -F files=@results.zip <server>/api/v1/projects/<name>/uploads"
    />
    <template v-else>
      <!-- recent runs: health at a glance (newest run per project).
           SINGLE-PROJECT COLLAPSE (ux-overhaul P3): with one project the
           rail duplicated the table row beneath it (same run, same
           counters): it renders only when there is more than one project
           to cross-compare. NOTE the class name: `.recent-runs`, NOT
           `.recent`: the projects table's highlighted row used to share
           the name and this flex-column block leaked into it (P1-1). -->
      <section
        v-if="recentRuns.length && projects.items.length > 1"
        class="recent-runs"
        aria-label="Recent runs"
      >
        <h2 class="recent-title">
          Recent runs
        </h2>
        <ul class="recent-rail">
          <li
            v-for="r in recentRuns"
            :key="r.run.id"
            class="recent-card"
            tabindex="0"
            :title="`Open ${r.run.externalRef || r.run.title || r.run.id}`"
            @click="openRun(r.projectId, r.run.id)"
            @keydown.enter.prevent="openRun(r.projectId, r.run.id)"
          >
            <div class="rc-head">
              <StatusLabel :status="r.run.verdict || 'unknown'" />
              <span class="rc-when tor-nums">{{ relTime(r.run.createdAt) }}</span>
            </div>
            <span class="rc-ref tor-mono">{{ r.run.externalRef || r.run.title || r.run.id.slice(0, 14) }}</span>
            <span class="rc-project">{{ projects.items.find((p) => p.id === r.projectId)?.name || r.projectId }}</span>
            <CounterBar
              class="rc-bar"
              :counts="r.run.counters"
              :numeric="false"
              bar-width="140px"
            />
          </li>
        </ul>
      </section>

      <!-- CARDS (item 1 default): one card per project — the recent-card
           anatomy (verdict + counters + age), the project's own stats. The
           most recently active project carries the same raised emphasis
           the list's is-recent row has. -->
      <ul
        v-if="view === 'cards'"
        class="pcards"
        data-testid="projects-cards"
      >
        <li
          v-for="p in projects.items.slice(0, 20)"
          :key="p.id"
          class="pcard"
          :class="{ 'is-recent': p.id === recentId }"
          tabindex="0"
          :title="`Open ${p.name || p.id}`"
          @click="open(p.id)"
          @keydown.enter.prevent="open(p.id)"
        >
          <div class="pc-head">
            <StatusLabel
              v-if="latest[p.id]"
              :status="latest[p.id]!.verdict || 'unknown'"
            />
            <span
              v-else
              class="pc-none"
            >no runs</span>
            <span class="pc-when tor-nums">{{ p.lastTestRunAt ? relTime(p.lastTestRunAt) : '' }}</span>
          </div>
          <span class="pc-name">{{ p.name || p.id }}</span>
          <span
            v-if="p.description"
            class="pc-desc"
          >{{ p.description }}</span>
          <CounterBar
            v-if="latest[p.id]"
            class="pc-bar"
            :counts="latest[p.id]!.counters"
            :numeric="false"
            bar-width="160px"
          />
          <span class="pc-meta tor-nums">{{ passRate(p) }} pass · {{ p.testruns }} run{{ p.testruns === 1 ? '' : 's' }}</span>
        </li>
      </ul>

      <!-- LIST: the projects table (the pre-toggle presentation) -->
      <div
        v-else
        class="tablewrap"
      >
        <table class="ptable">
          <thead>
            <tr>
              <th scope="col">
                Project
              </th>
              <th scope="col">
                Last run
              </th>
              <th scope="col">
                Results
              </th>
              <th
                scope="col"
                class="num"
              >
                Pass rate
              </th>
              <th
                scope="col"
                class="num"
              >
                Test runs
              </th>
              <th scope="col">
                Updated
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="p in projects.items.slice(0, 20)"
              :key="p.id"
              :class="{ 'is-recent': p.id === recentId }"
              tabindex="0"
              @click="open(p.id)"
              @keydown.enter.prevent="open(p.id)"
            >
              <td class="pname">
                <span class="pname-main">{{ p.name || p.id }}</span>
                <span
                  v-if="p.description"
                  class="pname-sub"
                >{{ p.description }}</span>
              </td>
              <td>
                <StatusLabel
                  v-if="latest[p.id]"
                  :status="latest[p.id]!.verdict || 'unknown'"
                />
                <span
                  v-else
                  class="none"
                >—</span>
              </td>
              <td>
                <CounterBar
                  v-if="latest[p.id]"
                  :counts="latest[p.id]!.counters"
                  :numeric="false"
                  bar-width="96px"
                />
                <span
                  v-else
                  class="none"
                >—</span>
              </td>
              <td class="tor-nums num">
                {{ passRate(p) }}
              </td>
              <td class="tor-nums num">
                {{ p.testruns }}
              </td>
              <td class="muted tor-nums">
                {{ p.lastTestRunAt ? relTime(p.lastTestRunAt) : '—' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </section>
</template>

<style scoped>
.landing {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--tor-space-4);
  flex-wrap: wrap;
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* the cards/list toggle (item 1): a quiet segmented control at the
 * header's right edge — the ON state carries the accent tint, both
 * states keep visible focus (impeccable: real state, real affordance) */
.viewtoggle {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-bg-primary);
}
.vt-btn {
  display: inline-flex;
  align-items: center;
  padding: 5px 9px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.vt-btn + .vt-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.vt-btn:hover {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.vt-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}
.vt-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}

/* project cards (item 1 default view): the recent-card anatomy applied
 * to the project itself — verdict pill + age, name, optional
 * description, counters, pass/runs meta pinned to the card's foot */
.pcards {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: var(--tor-space-3);
}
.pcard {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
  cursor: pointer;
  min-width: 0;
}
.pcard:hover {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border);
}
.pcard:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}
.pcard.is-recent {
  background: var(--color-bg-raised);
  box-shadow: inset 0 0 0 1px var(--color-accent-border);
}
.pc-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.pc-none {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pc-when {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pc-name {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pc-desc {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pc-bar {
  margin-top: auto;
}
.pc-meta {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}

/* recent-runs rail: one raised card per project's newest run.
 * Scoped-but-shared names are a trap: this block and the table's
 * highlighted row shared `.recent` once — flex-column met <tr> and the
 * row stacked (P1-1). Distinct names now. */
.recent-runs {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.recent-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.recent-rail {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: var(--tor-space-3);
}
.recent-card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
  cursor: pointer;
  min-width: 0;
}
.recent-card:hover {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border);
}
.recent-card:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}
.rc-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.rc-when {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rc-ref {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rc-project {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rc-bar {
  margin-top: auto;
}

.tablewrap {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  overflow-x: auto;
  background: var(--color-bg-primary);
  box-shadow: var(--tor-shadow-sm);
}
.ptable {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.ptable th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
/* numeric columns: headers align with their right-aligned values */
.ptable th.num {
  text-align: right;
}
.ptable td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  white-space: nowrap;
}
.ptable tbody tr:last-child td {
  border-bottom: 0;
}
.ptable tbody tr {
  cursor: pointer;
}
/* teal hover row */
.ptable tbody tr:hover {
  background: var(--color-accent-bg-subtle);
}
.ptable tbody tr:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the most recently active project: one distinct RAISED row */
.ptable tbody tr.is-recent {
  background: var(--color-bg-raised);
  box-shadow: inset 0 0 0 1px var(--color-accent-border);
}
.ptable tbody tr.is-recent:hover {
  background: color-mix(in oklab, var(--color-bg-raised) 88%, var(--color-accent-bg-subtle));
}
.pname {
  max-width: 360px;
}
.pname-main {
  display: block;
  color: var(--color-text-primary);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
}
.pname-sub {
  display: block;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
}
.none {
  color: var(--color-text-muted);
}
.muted {
  color: var(--color-text-muted);
  font-variant-numeric: tabular-nums;
}
.num {
  text-align: right;
}
</style>
