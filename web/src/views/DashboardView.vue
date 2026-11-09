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
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { FIRST_SECTION } from '@/lib/nav'
import { api } from '@/api/client'
import type { ListEnvelope, ProjectItem, TestRunItem } from '@/api/types'
import { passRatePct, relTime } from '@/lib/format'
import { shortRunId } from '@/lib/runIdentity'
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
    await router.push({ name: FIRST_SECTION, params: { project: env.data.id } })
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
  // "Open with dashboards": entering a project lands on the opening
  // section (§1.2), never a hard-coded one
  void router.push({ name: FIRST_SECTION, params: { project: id } })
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
            :title="`Open ${r.run.externalRef || r.run.title ? `${r.run.externalRef || r.run.title} (${r.run.id})` : r.run.id}`"
            @click="openRun(r.projectId, r.run.id)"
            @keydown.enter.prevent="openRun(r.projectId, r.run.id)"
          >
            <div class="rc-head">
              <StatusLabel :status="r.run.verdict || 'unknown'" />
              <span class="rc-when tor-nums">{{ relTime(r.run.createdAt) }}</span>
            </div>
            <span class="rc-ref tor-mono">{{ r.run.externalRef || r.run.title || shortRunId(r.run.id) }}</span>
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
