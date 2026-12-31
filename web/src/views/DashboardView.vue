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
 * the choice persists per user in the registered `projects_view` pref.
 *
 * ON THE LIST ANATOMY (openspec add-ui-page-anatomy, task 3.C; DESIGN.md
 * "Page anatomy", List): TorPageHeader (the page name, the count "4
 * projects" through `count`, the view toggle and the primary "New
 * project" in `actions`), then the body: at 1024 and up the pref's
 * form (the cards, the Cards form, each a TorListRow whose slots carry
 * the card's parts; or the table, each row a TorListRow as="tr"), and
 * below 1024 the two-line TorListRow rows (the List's narrow law: never
 * a sideways-scrolled table, R-U6). The state ladder stays
 * (TorSkeleton, TorErrorState, TorEmptyState: the count line reads
 * "0 projects" above it).
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { usePref } from '@/stores/prefs'
import { FIRST_SECTION } from '@/lib/nav'
import { api } from '@/api/client'
import type { ListEnvelope, ProjectItem, TestRunItem, VirtualProject } from '@/api/types'
import { passRatePct, projectRuns, rateSentence, relTime, EMPTY_VALUE, type ProjectRuns } from '@/lib/format'
import { pluralize } from '@/lib/plural'
import { reportRoutePath } from '@/lib/reportUrls'
import { safeHref } from '@/lib/safeUrl'
import { vpSpaceOf, vpSpaceLabel } from '@/lib/vpSpace'
import { spaceSegmentOf } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import type { RouteLocationRaw } from 'vue-router'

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
 *  table. add-settings-redesign R1: the registered `projects_view`
 *  pref (account-synced for login sessions — the local-first bucket
 *  keeps it working signed out; the legacy `tor-projects-view` key
 *  was migrated once). */
type ProjectsView = 'cards' | 'list'
const projectsViewPref = usePref('projects_view')
const view = computed<ProjectsView>(() => projectsViewPref.value.value)
function setView(v: ProjectsView) {
  projectsViewPref.set(v)
}

// ── the tier (lib/viewport: the one source): wide is the pref's form (the
// cards or the table); below 1024 the two-line rows. jsdom computes no
// media query and defaults wide ──
const { wide } = useViewport()

/** the row recipes (TorListRow's chapter: the host's order, the host's
 *  lines). THE CARD: the name over the ring on the first line, the
 *  description, the pass curve and the foot on the second (the meta
 *  part is the card's column). THE NARROW ROW: the verdict and the
 *  name on the first line, the description and the figures on the second */
const CARD_LINES: readonly (readonly TorListRowSlot[])[] = [['title', 'counts'], ['meta']]
const NARROW_LINES: readonly (readonly TorListRowSlot[])[] = [['status', 'title'], ['meta', 'counts']]

const loading = ref(true)
/** the project's recent runs, newest first (the trend source AND the
 *  latest-run probe — one fetch per project carries both: the last 12
 *  runs feed the pass curve, runs[0] is the latest verdict/counters) */
const TREND_RUNS = 12
/** each project's answered run read; no entry = unread, or the read
 *  failed (openspec fix-false-facts R11: that is silence, never "no runs") */
const runsByProject = ref<Record<string, TestRunItem[]>>({})
/** latest testrun per project id (runs[0]; a miss is an honest EMPTY_VALUE,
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
        runsByProject.value[p.id] = env.data ?? []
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
  return r === null ? EMPTY_VALUE : `${r}%`
}
/** what may be said of one project's runs (R11) */
function runsOf(p: ProjectItem): ProjectRuns<TestRunItem> {
  return projectRuns(p, runsByProject.value[p.id])
}
/** the narrow row's one figure (the counts slot): the card foot's sentence,
 *  nothing when there is no run to speak of */
function narrowRate(p: { id: string }): string {
  const l = latest.value[p.id]
  return l ? rateSentence('Latest run', l.counters) : ''
}
/** the number of runs, '' where the listing carries none (a virtual project) */
function runCount(p: ProjectItem): string {
  return p.kind === 'virtual' ? '' : pluralize(p.testruns, 'run')
}
/** the narrow row's figures after the description: the runs, the activity */
function rowFacts(p: ProjectItem): string {
  return [runCount(p), p.lastTestRunAt ? relTime(p.lastTestRunAt) : ''].filter(Boolean).join(' · ')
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
  /** latest pass rate (null = no run, or a run without results) */
  pct: number | null
  /** the ring's name where there is no latest run to draw (R11) */
  bare: string
  /** where the curve would stand: '' while nothing is known */
  noCurve: string
  /** the foot's facts: the latest run, the number of runs, the activity */
  facts: string[]
  trend: { polyline: string; dot: { x: number; y: number } | null }
  /** plotted runs behind the curve (aria truth) */
  n: number
}
const cards = computed<ProjectCard[]>(() =>
  projects.items.slice(0, 20).map((p) => {
    const known = runsOf(p)
    const run = known.state === 'run' ? known.run : undefined
    const pts = trendPts(p.id)
    const none = known.state === 'none'
    return {
      p,
      run,
      pct: run ? passRatePct(run.counters) : null,
      trend: trendGeom(pts),
      n: pts.length,
      bare: none ? 'no runs yet' : known.state === 'hidden' ? 'no visible run' : 'latest run not loaded',
      noCurve: none ? 'no runs yet' : run ? 'no results yet' : '',
      facts: [
        run ? rateSentence('Latest run', run.counters) : '',
        runCount(p),
        p.lastTestRunAt ? relTime(p.lastTestRunAt) : '',
      ],
    }
  }),
)

/** the ring's circumference (r=18): the arc length is pct% of it */
const RING_C = 2 * Math.PI * 18

/** the row's route: the project's opening section (§1.2), the space
 *  segment from the listing (the virtual-project binding) */
function projectRoute(id: string): RouteLocationRaw {
  return { name: FIRST_SECTION, params: { spaceId: spaceSegmentOf(id, projects.items), project: id } }
}

function open(id: string) {
  // "Open with dashboards": entering a project lands on the opening
  // section (§1.2), never a hard-coded one
  void router.push(projectRoute(id))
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
  <section
    class="landing"
    data-testid="projects-view"
  >
    <!-- THE LIST HEADER (the List anatomy): the page name, the count
         through `count` ("4 projects", "0 projects" over the empty state),
         the actions on the count line (the view toggle, then the primary
         last, at the right). The toggle is the wide tiers' only: below
         1024 the body is the two-line rows whatever the pref says -->
    <TorPageHeader
      title="Projects"
      :count="projects.loaded ? { n: projects.items.length, noun: 'project' } : undefined"
      :counting="!projects.loaded && !projects.errorCopy"
      :unread="!projects.loaded && !!projects.errorCopy"
    >
      <template #actions>
        <!-- the view toggle (item 1): cards (default) or the list table,
             persisted per user. Segmented control — one aria-pressed ON
             state, keyboard-native buttons. -->
        <div
          v-if="wide && projects.items.length"
          class="viewtoggle"
          role="group"
          aria-label="Projects view"
          data-testid="projects-view-toggle"
        >
          <button
            type="button"
            class="vt-btn tor-hit tor-ring-inset"
            :class="{ on: view === 'cards' }"
            :aria-pressed="view === 'cards'"
            title="Card view"
            data-testid="projects-view-cards"
            @click="setView('cards')"
          >
            <TorIcon
              name="grid"
              :size="16"
            />
            <span class="tor-sr">Card view</span>
          </button>
          <button
            type="button"
            class="vt-btn tor-hit tor-ring-inset"
            :class="{ on: view === 'list' }"
            :aria-pressed="view === 'list'"
            title="List view"
            data-testid="projects-view-list"
            @click="setView('list')"
          >
            <TorIcon
              name="rows"
              :size="16"
            />
            <span class="tor-sr">List view</span>
          </button>
        </div>
        <!-- New project (openspec add-project-create): the explicit-create
             door, admin-gated. Hidden entirely without the right (a viewer
             never sees a dead button). -->
        <button
          v-if="auth.canCreateProjects"
          type="button"
          class="tor-btn primary"
          data-testid="project-new"
          @click="openCreateDialog"
        >
          <TorIcon
            name="plus"
            :size="14"
          />
          New project
        </button>
      </template>
    </TorPageHeader>

    <!-- a retry of a failed first read is still before the first answer:
         the store's own loading holds the placeholder then. The shape of
         what lands: the card grid for the cards, else the table (its rows
         form below 1024) -->
    <TorSkeleton
      v-if="(loading || projects.loading) && !projects.loaded"
      :shape="wide && view === 'cards' ? 'cards' : 'table'"
    />
    <TorErrorState
      v-else-if="projects.errorCopy"
      :message="projects.errorCopy.message"
      :guidance="projects.errorCopy.guidance"
      :correlation-id="projects.errorCopy.correlationId"
      @retry="retry"
    />
    <TorEmptyState
      v-else-if="!projects.items.length"
      title="No projects yet"
      hint="Upload results for a project and it appears here: curl -F files=@results.zip <server>/api/v1/projects/<name>/uploads"
    />
    <template v-else>
      <!-- CARDS (owner round 2026-11-09; the Cards form, 1024 and up):
           ONLY project cards on the overview — the recent-runs rail is
           GONE ("I just wanna see the project cards, not recent run
           cards"). The NAME is the hero; the pass curve ("I prefer graph
           with pas courbe") and the verdict ring with the latest number
           carry the health story. Each card is a TorListRow (L30): the
           name and its marks in `title`, the ring in `counts` (the line's
           right end), the description, the curve and the foot in `meta`
           (the card's column); the row is the link (the project), the
           curve its own link (the latest run). The most recently active
           project keeps the raised emphasis the list's is-recent row has. -->
      <ul
        v-if="wide && view === 'cards'"
        class="pcards"
        data-testid="projects-cards"
      >
        <TorListRow
          v-for="c in cards"
          :key="c.p.id"
          class="pcard"
          :class="{ 'is-recent': c.p.id === recentId }"
          :lines="CARD_LINES"
          :href="projectRoute(c.p.id)"
          :title="`Open ${c.p.name || c.p.id}`"
          :data-testid="`project-card-${c.p.id}`"
        >
          <template #title>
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
          </template>
          <template #counts>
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
              <span class="ring-num tor-nums">{{ c.pct ?? EMPTY_VALUE }}</span>
            </span>
            <span
              v-else
              class="pc-ring empty"
              role="img"
              :aria-label="c.bare"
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
          </template>
          <template #meta>
            <span
              v-if="c.p.description"
              class="pc-desc"
            >{{ c.p.description }}</span>
            <!-- the pass curve (owner: graph preferred, a lone dot when
                 only one run plots); pure SVG polyline, stretched to the
                 card's width, non-scaling stroke. The curve is a LINK to
                 the latest run's report (owner round 3, item 9) — real
                 anchor (middle-click works), click stopped so the row's
                 own project-open stays quiet, Enter stopped at the anchor
                 so the row's link does not fire too -->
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
            >{{ c.noCurve }}</span>
            <!-- the foot breaks between facts and is never cut (R10) -->
            <span class="pc-meta tor-nums"><TorMetaLine :items="c.facts" /></span>
          </template>
        </TorListRow>
      </ul>

      <!-- LIST (1024 and up): the projects table (the pre-toggle
           presentation). Each row a TorListRow as="tr" (L30): the six
           cells through the default slot (the table's own columns) -->
      <div
        v-else-if="wide"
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
                Latest pass rate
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
            <TorListRow
              v-for="p in projects.items.slice(0, 20)"
              :key="p.id"
              as="tr"
              class="prow tor-ring-inset"
              :class="{ 'is-recent': p.id === recentId }"
              tabindex="0"
              :data-testid="`project-row-${p.id}`"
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
                <TorStatusLabel
                  v-if="latest[p.id]"
                  :status="latest[p.id]!.verdict || 'unknown'"
                />
                <span
                  v-else
                  class="none"
                >—</span>
              </td>
              <td>
                <TorCounterBar
                  v-if="latest[p.id]"
                  :counts="latest[p.id]!.counters"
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
                {{ p.kind === 'virtual' ? EMPTY_VALUE : p.testruns }}
              </td>
              <td class="muted tor-nums">
                {{ p.lastTestRunAt ? relTime(p.lastTestRunAt) : EMPTY_VALUE }}
              </td>
            </TorListRow>
          </tbody>
        </table>
      </div>

      <!-- BELOW 1024: the two-line rows (the List's narrow law, D4 and
           R-U6: never a sideways-scrolled table). The verdict and the
           name on the first line; the second line reads LEFT to right:
           the description (or the virtual project's binding), then the
           runs and the relative time in `meta`, and the pass rate as the
           one figure in `counts` at the right end (the opus UI review
           of record, items 10 and 11: the facts start at the left, never
           a lone right-aligned count across 820px; the pass rate the card
           and the table carry rides the row too). Hairlines through
           `separated`; the row is the link -->
      <ul
        v-else
        class="prows"
        data-testid="projects-rows"
      >
        <TorListRow
          v-for="p in projects.items.slice(0, 20)"
          :key="p.id"
          :lines="NARROW_LINES"
          separated
          :href="projectRoute(p.id)"
          :data-testid="`project-row-${p.id}`"
        >
          <template #status>
            <TorStatusLabel
              v-if="latest[p.id]"
              :status="latest[p.id]!.verdict || 'unknown'"
            />
            <span
              v-else-if="runsOf(p).state === 'none'"
              class="none"
            >no runs yet</span>
          </template>
          <template #title>
            <span class="pname-main">{{ p.name || p.id }}<template v-if="p.kind === 'virtual'"> <span
              class="pname-view"
              data-testid="project-list-viewmark"
            >(view)</span></template></span>
          </template>
          <template #meta>
            <span
              v-if="p.kind === 'virtual'"
              data-testid="project-list-space"
            >{{ vpSubline(p) }}</span>
            <span v-else-if="p.description">{{ p.description }}</span>
            <span
              v-if="(p.kind === 'virtual' || p.description) && rowFacts(p)"
              class="prow-sep"
              aria-hidden="true"
            >·</span>
            <span class="tor-nums">{{ rowFacts(p) }}</span>
          </template>
          <template #counts>
            <span
              v-if="narrowRate(p)"
              class="tor-nums"
            >{{ narrowRate(p) }}</span>
          </template>
        </TorListRow>
      </ul>
    </template>

    <!-- New project dialog (S6b: TorDialog — §7.8's "right rung, wrong
         engine" fixed; the stack owns Esc, focus and the mask tap) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: transient rides the tag line -->
    <TorDialog transient :open="dialogOpen" title="New project" :width="560" data-testid="project-create-dialog" @update:open="(v: boolean) => v || closeCreateDialog()">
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
            class="tor-ring-inset"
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
            class="tor-ring-inset"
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
            :size="14"
          />
          {{ createError }}
        </p>
        <div class="dialog-actions">
          <button
            type="button"
            class="tor-btn ghost"
            :disabled="creating"
            @click="closeCreateDialog"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="tor-btn primary"
            :disabled="creating || !newName.trim()"
            data-testid="project-create-submit"
          >
            {{ creating ? 'Creating…' : 'Create project' }}
          </button>
        </div>
      </form>
    </TorDialog>
  </section>
</template>

<style scoped>
.landing {
  display: flex;
  flex-direction: column;
}
/* the header owns the space below it (TorPageHeader: --tor-space-4); the
   primary door is the T1 `tor-btn primary` (no hand copy of the button) */

/* the create dialog's BODY (S6b: TorDialog owns the surface, the
 * header and the footer; the form grammar below stays) */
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
/* THE TWO ICONS UNDER A FINGER (openspec fix-touch-floors-rest, lot 5):
 * the band on each (tor-hit, base.css) and 44 wide by its own box, its
 * glyph centred; the frame let go of its clip, so the bands reach past
 * it; the end segments carry the frame's corners (TestRunsView's switch,
 * fix-touch-floors lot 3, is the same) */
@media (pointer: coarse) {
  .viewtoggle {
    overflow: visible;
  }
  .vt-btn {
    min-width: 44px;
    justify-content: center;
  }
  .vt-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .vt-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}

/* project cards (owner round 2026-11-09): the NAME is the hero —
 * lg/600 with the verdict ring beside it (the first line: TorListRow's
 * title and counts), the description, the pass curve and the meta line
 * in the second line's meta part (the card's column). No nested cards:
 * the curve and the ring are bare SVG atoms on the card's own surface.
 * The row IS the TorListRow (L30): the card frame rides its root, the
 * hover is the primitive's (background only) */
.pcards {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--tor-space-3);
}
.pcard {
  /* the grid stretches every card of a row to the tallest: the lines
     start at the top, so the names share one line (the primitive's
     default centers a shorter card's lines: the opus UI review of
     record, item 3) */
  justify-content: flex-start;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.pcard.is-recent {
  background: var(--color-bg-raised);
  box-shadow: inset 0 0 0 1px var(--color-accent-border);
}
/* the card's column: the meta part is the card's second line, stacked.
   The line takes the rest of the card's height and its part stretches
   with it, so the curve's own auto margin (below) carries the curve AND
   the foot to the card's bottom: the feet share one bottom line across
   a row, as the before's column had it */
.pcard :deep(.tor-list-row-line:last-child) {
  flex: 1 1 auto;
  align-items: stretch;
}
.pcard :deep(.tor-list-row-meta) {
  flex: 1 1 auto;
  flex-direction: column;
  align-items: stretch;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  white-space: normal;
  overflow: visible;
}
.pcard :deep(.tor-list-row-title) {
  align-items: center;
  gap: var(--tor-space-2);
}
.pcard :deep(.tor-list-row-counts) {
  align-items: center;
}
.pc-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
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
  stroke: var(--tor-status-unstable-text);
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
/* the pass curve (owner: "I prefer graph with pas courbe"): a bare
 * polyline atom stretched to the card's width — the MetricSparkline
 * geometry, unboxed (no nested card). The anchor (item 9) makes the
 * curve a link to the latest run's report: its own control above the
 * row's stretched link (the project), pointer cursor, quiet hover lift
 * of the stroke, the global focus ring */
.pc-trend-link {
  position: relative;
  z-index: 1;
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
/* the curve under a finger (openspec fix-touch-floors-rest, lot 5): the
 * link opens another page than its card (the latest run's report, not the
 * project), so it is no link exempt by its row: a 44 px box by its own
 * height, the card grows by the 12, the curve in the box's middle */
@media (pointer: coarse) {
  .pc-trend-link {
    display: flex;
    align-items: center;
    min-height: 44px;
  }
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
.pc-meta :deep(.tor-meta) {
  font-size: inherit;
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
.ptable tbody tr.prow {
  cursor: pointer;
}
/* teal hover row */
.ptable tbody tr:hover {
  background: var(--color-accent-bg-subtle);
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
/* BELOW 1024: the two-line rows' frame (the tablewrap's frame without
   the scroller), the rows the primitive's */
.prows {
  list-style: none;
  margin: 0;
  padding: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
}
.prows .pname-main {
  font-weight: 500;
}
/* THE DESCRIPTION GIVES WAY, never the pass-rate sentence (openspec
   fix-false-facts R10): the primitive's parts do not shrink, so a long
   description pushed the figure past the row, and the shell clipped it to
   a false one. Here the meta part shrinks, its first item (the description
   or the virtual project's line) ends in an ellipsis, and the runs and the
   activity stay whole */
.prows :deep(.tor-list-row-meta) {
  flex: 0 1 auto;
  min-width: 0;
}
.prows :deep(.tor-list-row-meta > span) {
  flex: none;
}
.prows :deep(.tor-list-row-meta > span:first-child:not(:only-child)) {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the narrow row's second line: the "·" between the description (or
   the binding) and the figures, TorMetaLine's separator (muted, 6px
   about; the part's own 4px gap sits on both sides of it) */
.prow-sep {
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
