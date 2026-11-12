<script setup lang="ts">
/**
 * Projects landing (openspec add-ui-refactor; relabeled + view toggle
 * add-report-refinements item 1; owner round 2026-11-09 redesign): the
 * promoted projects overview — the app landing. CARDS ONLY (owner: "In
 * the project overview I just wanna see the project cards, not recent
 * run cards" — the recent-runs rail is GONE): the project NAME is the
 * hero ("The project name is the most important"), a small pass-rate
 * TREND CURVE per card ("I prefer graph with pas courve") derived
 * from the last runs (no /projects/{p}/trend endpoint exists; the
 * dashboards verdict-trend widget surface lacks the run verdict — the
 * runs list is the one fetch that carries both), and the CIRCLE with
 * the latest number ("And the circle with the latest number") — an
 * SVG ring whose arc is the latest pass rate and whose hue is the
 * latest run's verdict. The LIST view (the table) keeps its columns;
 * the choice persists per user in localStorage.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { FIRST_SECTION } from '@/lib/nav'
import { api } from '@/api/client'
import type { ListEnvelope, ProjectItem, TestRunItem, VirtualProject } from '@/api/types'
import { passRatePct, relTime } from '@/lib/format'
import { reportRoutePath } from '@/lib/reportUrls'
import { safeHref } from '@/lib/safeUrl'
import { vpSpaceOf, vpSpaceLabel } from '@/lib/vpSpace'
import { spaceSegmentOf } from '@/lib/spaceNav'
import StatusLabel from '@/components/StatusLabel.vue'
import CounterBar from '@/components/CounterBar.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'

const router = useRouter()
const projects = useProjectsStore()
const auth = useAuthStore()
const toast = useToastStore()

// --- New project (openspec add-project-create) ---------------------------------
//
// The explicit-create door on the landing: admin-gated (hidden without
// projects:write reach), name + optional description, creates and
// navigates to the (empty) project. With auto-create off this is the
// ONLY way to bring a project into existence.
const dialogOpen = ref(false)
const newName = ref('')
const newDescription = ref('')
const creating = ref(false)
const createError = ref('')
const nameInput = ref<HTMLInputElement>()

/** the slug the server will derive (preview only, mirror of the Go
 *  grammar: lowercase, outside [a-z0-9-] becomes a dash, edges trim) */
const previewSlug = computed(() =>
  newName.value.toLowerCase().replace(/[^a-z0-9-]+/g, '-').replace(/^-+|-+$/g, ''))

watch(dialogOpen, (open) => {
  if (open) {
    createError.value = ''
    void nextTick(() => nameInput.value?.focus())
  }
})

function openCreateDialog() {
  newName.value = ''
  newDescription.value = ''
  dialogOpen.value = true
}

function closeCreateDialog() {
  if (creating.value) return // a create in flight owns the dialog
  dialogOpen.value = false
}

/** honest error copy: what happened + what to do next (no em dashes) */
function createErrorMessage(err: unknown): string {
  const e = err as { status?: number; code?: string; message: string }
  if (e.status === 409 || e.code === 'project-name-taken')
    return 'A project with that name already exists. Pick another name.'
  if (e.status === 403)
    return 'This account cannot create projects. Ask an admin for the projects:write scope.'
  return e.message || 'Creating the project failed. Check the server and try again.'
}

async function createProject() {
  if (creating.value) return
  if (!newName.value.trim()) {
    createError.value = 'A name is required.'
    return
  }
  creating.value = true
  createError.value = ''
  try {
    const env = await api<{ data: ProjectItem }>('/api/v1/projects', {
      method: 'POST',
      body: { name: newName.value.trim(), description: newDescription.value.trim() || undefined },
    })
    dialogOpen.value = false
    toast.success(`Project ${env.data.name} created`)
    // keep the landing truthful behind us, then step into the project
    // (FIRST_SECTION = dashboards since add-dashboard-refactoring §1.2)
    void projects.load(true)
    await router.push({ name: FIRST_SECTION, params: { spaceId: spaceSegmentOf(env.data.id, projects.items), project: env.data.id } })
  } catch (err) {
    createError.value = createErrorMessage(err)
  } finally {
    creating.value = false
  }
}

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
/** the project's recent runs, newest first (the trend source AND the
 *  latest-run probe — one fetch per project carries both: the last 12
 *  runs feed the pass curve, runs[0] is the latest verdict/counters) */
const TREND_RUNS = 12
const runsByProject = ref<Record<string, TestRunItem[]>>({})
/** latest testrun per project id (runs[0]; a miss is an honest '—',
 *  never a blocker for the dashboard itself) */
const latest = computed<Record<string, TestRunItem>>(() => {
  const out: Record<string, TestRunItem> = {}
  for (const [id, runs] of Object.entries(runsByProject.value)) if (runs.length) out[id] = runs[0]
  return out
})

// ── virtual projects and their space (add-space-scope: the owner
// ruling 2026-11-09 "virtual projects are space bound") ──────────────
//
// The binding rides the wire now: the projects listing row itself
// carries spaceId/spaceName (read here FIRST: it needs no admin
// reach). Only rows the wire does not stamp (an old server, or an
// ungrouped / grandfathered mixed row) fall back to deriving from
// member ids, which needs the admin virtual-project list. The admin
// list is fetched only when such rows exist; a refusal (no admin
// reach) degrades those rows to no space shown, never to a guess.
// All one space = that space; several (fallback path only) = Mixed,
// the grandfathered shape.
const vpSpaces = ref<Record<string, string>>({})

onMounted(async () => {
  await projects.load(true)
  loading.value = false
  if (projects.items.some((p) => p.kind === 'virtual')) {
    const out: Record<string, string> = {}
    const unstamped: string[] = []
    for (const p of projects.items) {
      if (p.kind !== 'virtual') continue
      const sid = p.spaceId ?? ''
      if (sid) out[p.id] = p.spaceName || sid
      else unstamped.push(p.id)
    }
    if (unstamped.length) {
      try {
        const res = await api<{ data: VirtualProject[] }>('/api/v1/admin/virtual-projects')
        const index = new Map(projects.items.map((p) => [p.id, { spaceId: p.spaceId, spaceName: p.spaceName }]))
        const byId = new Map((res.data ?? []).map((vp) => [vp.id, vp]))
        for (const id of unstamped) {
          const vp = byId.get(id)
          if (vp) out[id] = vpSpaceLabel(vpSpaceOf(vp, index))
        }
      } catch {
        /* no admin reach and no wire field: no space for those rows */
      }
    }
    vpSpaces.value = out
  }
  // recent runs per project: newest first, capped at the trend length
  // (a few projects = a few cheap parallel calls; the dashboard shows
  // the first page only)
  await Promise.all(
    projects.items.slice(0, 20).map(async (p) => {
      try {
        const env = await api<ListEnvelope<TestRunItem>>(
          `/api/v1/projects/${p.id}/testruns`,
          { params: { limit: TREND_RUNS, order: 'created:desc' } },
        )
        if (env.data.length) runsByProject.value[p.id] = env.data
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

/** recent-runs rail: REMOVED (owner round 2026-11-09: "I just wanna
 *  see the project cards, not recent run cards") — the runs live in the
 *  testruns section; this view's health story is the card's curve +
 *  ring */

/** THE pass rate (shared passRatePct): passed/total — skipped never
 *  counts as passed; the report's summary and this column agree. */
function passRate(p: { id: string }): string {
  const r = passPctOf(p.id)
  return r === null ? '—' : `${r}%`
}
function passPctOf(id: string): number | null {
  const l = latest.value[id]
  return l ? passRatePct(l.counters) : null
}

/** one virtual project's space label ('' when not knowable: no wire
 *  binding, no admin reach for the fallback, or members proving no
 *  single space; never a guess) */
function vpSpace(id: string): string {
  return vpSpaces.value[id] ?? ''
}

/** the virtual LIST row's sub line: the binding when derivable, the
 *  honest member count always (the listing row carries it) */
function vpSubline(p: ProjectItem): string {
  const n = p.members ?? 0
  const members = `${n} member${n === 1 ? '' : 's'}`
  const s = vpSpace(p.id)
  if (s === 'Mixed' || s === 'No space') return `${s} · ${members}`
  return s ? `Space: ${s} · ${members}` : members
}

// ── the card's trend curve + verdict ring (owner round 2026-11-09) ──

/** pass-rate points per project, OLDEST → NEWEST (the runs list comes
 *  newest-first); runs with zero results never plot (passRatePct null) */
function trendPts(id: string): number[] {
  return (runsByProject.value[id] ?? [])
    .slice()
    .reverse()
    .map((r) => passRatePct(r.counters))
    .filter((v): v is number => v !== null)
}

/** the sparkline geometry — the MetricSparkline atom's shape (pure SVG
 *  polyline, viewBox stretched full-width, non-scaling stroke), sized
 *  for the card; a single point renders as a lone dot (owner: "graph
 *  with pas courve .. or dots") */
const TW = 160
const TH = 32
const TPAD = 3
function trendGeom(pts: number[]): { polyline: string; dot: { x: number; y: number } | null } {
  if (!pts.length) return { polyline: '', dot: null }
  if (pts.length === 1) return { polyline: '', dot: { x: TW / 2, y: TH / 2 } }
  const lo = Math.min(...pts)
  const hi = Math.max(...pts)
  const span = Math.max(hi - lo, 1)
  const coords = pts.map((v, i) => ({
    x: TPAD + (i / (pts.length - 1)) * (TW - TPAD * 2),
    y: TH - TPAD - ((v - lo) / span) * (TH - TPAD * 2),
  }))
  return {
    polyline: coords.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' '),
    dot: null,
  }
}

/** one card's model: project + ring (latest pass % / verdict) + curve */
interface ProjectCard {
  p: ProjectItem
  /** the latest run (drives the ring's verdict hue + the meta line) */
  run?: TestRunItem
  /** latest pass rate (null = no runs) */
  pct: number | null
  trend: { polyline: string; dot: { x: number; y: number } | null }
  /** plotted runs behind the curve (aria truth) */
  n: number
}
const cards = computed<ProjectCard[]>(() =>
  projects.items.slice(0, 20).map((p) => {
    const run = latest.value[p.id]
    const pts = trendPts(p.id)
    return { p, run, pct: run ? passRatePct(run.counters) : null, trend: trendGeom(pts), n: pts.length }
  }),
)

/** the ring's circumference (r=18): the arc length is pct% of it */
const RING_C = 2 * Math.PI * 18

function open(id: string) {
  // "Open with dashboards": entering a project lands on the opening
  // section (§1.2), never a hard-coded one
  void router.push({ name: FIRST_SECTION, params: { spaceId: spaceSegmentOf(id, projects.items), project: id } })
}

/** the pass curve links to its LATEST run's report (owner round 3,
 * item 9: "In the dashboard and everywhere else where we have trends I
 * want them linked to the actual test run"). The whole sparkline is
 * ONE link, not per-point hit areas: a 32px-tall decorative polyline
 * offers no honest per-point hover grammar, and per-point anchors
 * would add up to 12 tab stops per card (240 on a 20-project landing).
 * The full per-run navigation lives on the project's boards, where the
 * trend charts link every bar; the card's curve is the shortcut to
 * the newest run. stopPropagation keeps the card's own open() from
 * firing — the click means "this run", not "this project". */
function openLatestRun(id: string, run: TestRunItem) {
  void router.push({ name: 'testrun-report', params: { spaceId: spaceSegmentOf(id, projects.items), project: id, testrunId: run.id } })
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
      <!-- New project (openspec add-project-create): the explicit-create
           door, admin-gated. Sits before the view toggle; hidden entirely
           without the right (a viewer never sees a dead button). -->
      <div class="head-actions">
        <button
          v-if="auth.canCreateProjects"
          type="button"
          class="newproject"
          data-testid="project-new"
          @click="openCreateDialog"
        >
          <TorIcon
            name="plus"
            :size="14"
          />
          New project
        </button>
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
      <!-- CARDS (owner round 2026-11-09): ONLY project cards on the
           overview — the recent-runs rail is GONE ("I just wanna see
           the project cards, not recent run cards"). The NAME is the
           hero; the pass curve ("I prefer graph with pas courve") and
           the verdict ring with the latest number carry the health
           story. The most recently active project keeps the raised
           emphasis the list's is-recent row has. -->
      <ul
        v-if="view === 'cards'"
        class="pcards"
        data-testid="projects-cards"
      >
        <li
          v-for="c in cards"
          :key="c.p.id"
          class="pcard"
          :class="{ 'is-recent': c.p.id === recentId }"
          tabindex="0"
          :title="`Open ${c.p.name || c.p.id}`"
          @click="open(c.p.id)"
          @keydown.enter.prevent="open(c.p.id)"
        >
          <div class="pc-top">
            <span class="pc-name">{{ c.p.name || c.p.id }}</span>
            <!-- virtual projects (space bound, add-space-scope): the
                 (view) marker (the switcher's vocabulary) + the space
                 (the listing's wire binding; derived from members only
                 on the no-field fallback). No space shown when not
                 knowable: honest degradation, never a guess -->
            <span
              v-if="c.p.kind === 'virtual'"
              class="pc-kind"
              data-testid="project-card-kind"
            >
              <span
                class="pc-viewmark"
                data-testid="project-card-viewmark"
              >(view)</span>
              <span
                v-if="vpSpace(c.p.id)"
                class="pc-space"
                :class="{ dim: vpSpace(c.p.id) === 'Mixed' || vpSpace(c.p.id) === 'No space' }"
                data-testid="project-card-space"
              >{{ vpSpace(c.p.id) }}</span>
            </span>
            <!-- the circle with the latest number (owner): the arc is the
                 latest pass rate, the hue is the latest run's verdict —
                 color never the only signal (the aria-label names both) -->
            <span
              v-if="c.run"
              class="pc-ring"
              :class="`v-${c.run.verdict || 'unknown'}`"
              role="img"
              :aria-label="c.pct === null
                ? `latest run ${c.run.verdict || 'unknown'}`
                : `latest run ${c.run.verdict || 'unknown'}: ${c.pct}% pass`"
              data-testid="project-card-ring"
            >
              <svg
                viewBox="0 0 44 44"
                aria-hidden="true"
              >
                <circle
                  class="ring-track"
                  cx="22"
                  cy="22"
                  r="18"
                />
                <circle
                  class="ring-arc"
                  cx="22"
                  cy="22"
                  r="18"
                  :stroke-dasharray="`${((c.pct ?? 0) / 100) * RING_C} ${RING_C}`"
                />
              </svg>
              <span class="ring-num tor-nums">{{ c.pct ?? '—' }}</span>
            </span>
            <span
              v-else
              class="pc-ring empty"
              role="img"
              aria-label="no runs yet"
              data-testid="project-card-ring"
            >
              <svg
                viewBox="0 0 44 44"
                aria-hidden="true"
              >
                <circle
                  class="ring-track"
                  cx="22"
                  cy="22"
                  r="18"
                />
              </svg>
              <span class="ring-num tor-nums">—</span>
            </span>
          </div>
          <span
            v-if="c.p.description"
            class="pc-desc"
          >{{ c.p.description }}</span>
          <!-- the pass curve (owner: graph preferred, a lone dot when
               only one run plots); pure SVG polyline, stretched to the
               card's width, non-scaling stroke. The curve is a LINK to
               the latest run's report (owner round 3, item 9) — real
               anchor (middle-click works), click stopped so the card's
               own project-open stays quiet, Enter stopped at the anchor
               so the card's Enter handler does not fire too -->
          <a
            v-if="(c.trend.polyline || c.trend.dot) && c.run"
            class="pc-trend-link"
            :href="safeHref(reportRoutePath(c.p.id, c.run.id, spaceSegmentOf(c.p.id, projects.items)))"
            :title="`Open the latest run's report: ${c.run.title || c.run.id}`"
            :aria-label="`pass rate over the last ${c.n} run${c.n === 1 ? '' : 's'}${c.pct !== null ? `, latest ${c.pct}%` : ''}, opens the latest run's report`"
            data-testid="project-card-trend-link"
            @click.stop.prevent="openLatestRun(c.p.id, c.run)"
            @keydown.enter.stop
          >
            <svg
              class="pc-trend"
              viewBox="0 0 160 32"
              preserveAspectRatio="none"
              aria-hidden="true"
              data-testid="project-card-trend"
            >
              <polyline
                v-if="c.trend.polyline"
                :points="c.trend.polyline"
                fill="none"
                stroke="var(--color-intent-primary-bg)"
                stroke-width="1.5"
                stroke-linejoin="round"
                stroke-linecap="round"
                vector-effect="non-scaling-stroke"
              />
              <circle
                v-if="c.trend.dot"
                :cx="c.trend.dot.x"
                :cy="c.trend.dot.y"
                r="2.5"
                fill="var(--color-intent-primary-bg)"
              />
            </svg>
          </a>
          <span
            v-else
            class="pc-notrend"
          >no runs yet</span>
          <span class="pc-meta tor-nums">{{ c.pct !== null ? `${c.pct}% pass` : (c.run ? 'no results' : 'no runs') }} · {{ c.p.testruns }} run{{ c.p.testruns === 1 ? '' : 's' }}{{ c.p.lastTestRunAt ? ` · ${relTime(c.p.lastTestRunAt)}` : '' }}</span>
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
                <span class="pname-main">{{ p.name || p.id }}<template v-if="p.kind === 'virtual'"> <span
                  class="pname-view"
                  data-testid="project-list-viewmark"
                >(view)</span></template></span>
                <span
                  v-if="p.kind === 'virtual'"
                  class="pname-sub"
                  data-testid="project-list-space"
                >{{ vpSubline(p) }}</span>
                <span
                  v-else-if="p.description"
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

    <!-- New project dialog: the house backdrop/dialog vocabulary
         (FilterHelpDialog), the login form's field grammar. Esc closes,
         Enter submits (native form), focus starts in the name field. -->
    <div
      v-if="dialogOpen"
      class="backdrop"
      @click.self="closeCreateDialog"
      @keydown.esc="closeCreateDialog"
    >
      <div
        class="dialog"
        role="dialog"
        aria-modal="true"
        aria-label="Create project"
        data-testid="project-create-dialog"
      >
        <div class="dialog-head">
          <h3>New project</h3>
          <button
            class="dlg-x"
            type="button"
            aria-label="Close"
            :disabled="creating"
            @click="closeCreateDialog"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </div>
        <form
          class="dialog-body"
          @submit.prevent="createProject"
        >
          <label class="field">
            <span>Name</span>
            <input
              ref="nameInput"
              v-model="newName"
              type="text"
              maxlength="128"
              autocomplete="off"
              spellcheck="false"
              data-testid="project-create-name"
              :disabled="creating"
            >
          </label>
          <p
            v-if="previewSlug"
            class="slug-hint tor-mono"
          >
            id: {{ previewSlug }}
          </p>
          <label class="field">
            <span>Description <em>(optional)</em></span>
            <input
              v-model="newDescription"
              type="text"
              maxlength="1024"
              autocomplete="off"
              data-testid="project-create-description"
              :disabled="creating"
            >
          </label>
          <p
            v-if="createError"
            class="error"
            role="alert"
            data-testid="project-create-error"
          >
            <TorIcon
              name="alert"
              :size="13"
            />
            {{ createError }}
          </p>
          <div class="dialog-actions">
            <button
              type="button"
              class="ghost"
              :disabled="creating"
              @click="closeCreateDialog"
            >
              Cancel
            </button>
            <button
              type="submit"
              class="primary"
              :disabled="creating || !newName.trim()"
              data-testid="project-create-submit"
            >
              {{ creating ? 'Creating…' : 'Create project' }}
            </button>
          </div>
        </form>
      </div>
    </div>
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
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* header actions: the New project door + the view toggle side by side */
.head-actions {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
}

/* the primary door: quiet solid intent button, real hover/focus/active
 * states (impeccable: real affordance, visible focus) */
.newproject {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.newproject:hover {
  background: var(--color-intent-primary-bg-hover);
  border-color: var(--color-intent-primary-bg-hover);
}
.newproject:active {
  background: var(--color-intent-primary-bg-active);
  border-color: var(--color-intent-primary-bg-active);
}
.newproject:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}

/* the create dialog: the house backdrop/dialog vocabulary */
.backdrop {
  position: fixed;
  inset: 0;
  z-index: 90;
  background: color-mix(in oklab, var(--color-bg-canvas) 60%, transparent);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 8vh var(--tor-space-4) var(--tor-space-4);
}
.dialog {
  width: 440px;
  max-width: 100%;
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-overlay);
  padding: var(--tor-space-4);
  animation: dialog-rise 200ms var(--tor-ease-out);
}
@keyframes dialog-rise {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .dialog {
    animation: none;
  }
}
.dialog-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--tor-space-3);
}
.dialog-head h3 {
  margin: 0;
  font-size: var(--tor-text-lg);
}
.dlg-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-lg);
  cursor: pointer;
  padding: 2px 8px;
  border-radius: var(--tor-radius-control);
}
.dlg-x:hover {
  color: var(--color-text-primary);
  background: var(--color-row-bg-hover);
}
.dlg-x:focus-visible {
  outline: 2px solid var(--color-focus-ring);
}
.dialog-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.field > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.field em {
  font-style: normal;
  color: var(--color-text-muted);
}
.field input {
  padding: 7px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.field input:focus {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
  border-color: transparent;
}
.field input:disabled {
  opacity: 0.6;
}
.slug-hint {
  margin: -4px 0 0 2px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.error {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}
.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-1);
}
.primary {
  padding: 6px 14px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  border-color: var(--color-intent-primary-bg-hover);
}
.primary:disabled {
  opacity: 0.55;
  cursor: default;
}
.primary:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}
.ghost {
  padding: 6px 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ghost:hover:not(:disabled) {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.ghost:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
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

/* project cards (owner round 2026-11-09): the NAME is the hero —
 * lg/600 with the verdict ring beside it, the pass curve under, the
 * meta line pinned to the foot. No nested cards: the curve and the
 * ring are bare SVG atoms on the card's own surface */
.pcards {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--tor-space-3);
}
.pcard {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4);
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
/* the hero row: name grows, the ring rides the right edge */
.pc-top {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.pc-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
  letter-spacing: -0.01em;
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
/* virtual projects on the card: the (view) marker (the switcher's
 * vocabulary) + the derived space chip beside the name */
.pc-kind {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: none;
  min-width: 0;
}
.pc-viewmark {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.pc-space {
  font-size: var(--tor-text-xs);
  color: var(--color-nav-item-text-active);
  border: 1px solid var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 0 var(--tor-space-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 12rem;
}
.pc-space.dim {
  color: var(--color-text-muted);
  border-color: var(--color-border-default);
  background: none;
}
/* the circle with the latest number (owner): a 44px ring — track in
 * border-subtle, arc length = pass %, arc hue = the latest run's
 * verdict (status hues; the aria-label names the verdict so color is
 * never the only signal) */
.pc-ring {
  position: relative;
  flex: none;
  width: 44px;
  height: 44px;
}
.pc-ring svg {
  width: 100%;
  height: 100%;
  display: block;
}
.ring-track {
  fill: none;
  stroke: var(--color-border-default);
  stroke-width: 4;
}
.ring-arc {
  fill: none;
  stroke-width: 4;
  stroke-linecap: round;
  transform: rotate(-90deg);
  transform-origin: center;
}
.pc-ring.v-failed .ring-arc {
  stroke: var(--color-status-failed-text);
}
.pc-ring.v-broken .ring-arc {
  stroke: var(--color-status-broken-text);
}
.pc-ring.v-passed .ring-arc {
  stroke: var(--color-status-passed-text);
}
.pc-ring.v-skipped .ring-arc {
  stroke: var(--color-status-skipped-text);
}
.pc-ring.v-unknown .ring-arc {
  stroke: var(--color-status-unknown-text);
}
/* unstable (Testorama verdict): amber, the warning family — same
 * binding the status dots use */
.pc-ring.v-unstable .ring-arc {
  stroke: var(--tor-status-unstable-text, #b45309);
}
/* no-results (fix-honest-verdicts, audit C1): the arc never draws
 * (pass rate is null — dasharray 0), but the class law stays complete:
 * neutral stroke, and the number reads the muted em-dash like the
 * no-runs ring (an empty run is not a 0% pass) */
.pc-ring.v-no-results .ring-arc {
  stroke: var(--color-text-muted);
}
.pc-ring.v-no-results .ring-num {
  color: var(--color-text-muted);
  font-weight: 400;
}
.ring-num {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-primary);
}
.pc-ring.empty .ring-num {
  color: var(--color-text-muted);
  font-weight: 400;
}
/* the pass curve (owner: "I prefer graph with pas courve"): a bare
 * polyline atom stretched to the card's width — the MetricSparkline
 * geometry, unboxed (no nested card). The anchor (item 9) makes the
 * curve a link to the latest run's report: pointer cursor, quiet
 * hover lift of the stroke, visible focus ring (the card's own focus
 * ring stays for the project-open affordance) */
.pc-trend-link {
  display: block;
  margin-top: auto;
  border-radius: var(--tor-radius-control);
}
.pc-trend-link:hover .pc-trend polyline,
.pc-trend-link:hover .pc-trend circle {
  stroke: var(--color-link-text);
  fill: var(--color-link-text);
}
.pc-trend-link:hover .pc-trend polyline {
  fill: none;
}
.pc-trend-link:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}
.pc-trend {
  width: 100%;
  height: 32px;
  display: block;
}
.pc-notrend {
  margin-top: auto;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.pc-meta {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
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
.pname-view {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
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
