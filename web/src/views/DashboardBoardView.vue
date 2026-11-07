<script setup lang="ts">
/**
 * DashboardBoardView (M5 → add-dashboard-refactoring §2.1, slice B): ONE
 * custom dashboard under the shell — the same component serves both
 * nested children: `board` (view) and `board-edit` (the builder). Edit
 * is a ROUTE now (shareable URL, Back exits, and the leave guard owns
 * unsaved drafts: onBeforeRouteLeave raises the INLINE confirm bar,
 * never window.confirm). All data flows through the dashboards store
 * (the list is visibility-scoped and carries docs, so no per-board
 * fetch); the old ?edit=1 query (slice A's create flow) redirects onto
 * the edit route once, so old links keep working.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter, type RouteLocationNormalized } from 'vue-router'
import { NDropdown } from 'naive-ui'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import { selectionFromQuery, type FilterSelection } from '@/lib/dashboardFilters'
import TorIcon from '@/components/TorIcon.vue'
import DashboardRuntime from '@/components/dashboards/DashboardRuntime.vue'
import DashboardFilterBar from '@/components/dashboards/DashboardFilterBar.vue'
import DashboardBuilder from '@/components/dashboards/DashboardBuilder.vue'
import type { Dashboard } from '@/api/types'

const route = useRoute()
const router = useRouter()
const store = useDashboardsStore()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')
/** edit mode IS the route (§2.1) */
const editing = computed(() => route.name === 'board-edit')

const loading = computed(() => store.projects[project.value]?.loading ?? false)
const dashboard = computed<Dashboard | null>(() => store.board(project.value, dashboardId.value))
const saving = ref(false)

const canMaintain = computed(() => store.canMaintain(project.value))

/** editing a project board the caller cannot maintain forks it (§2.5):
 *  "Edit a copy" POSTs a personal copy and opens edit on THAT — the
 *  "editor saves personal, not project" scenario made visible. */
const editIsCopy = computed(() => dashboard.value?.scope === 'project' && !canMaintain.value)

async function load() {
  // HOT BUG GUARD: empty params never load (the URL would 404 on a
  // collapsed double-slash; better to show the honest not-found state)
  if (!project.value || !dashboardId.value) return
  await store.load(project.value)
}

onMounted(load)
watch([project, dashboardId], load)

/** the /edit ROUTE entry gate: a URL-visited edit of a project board
 *  the caller cannot maintain never mounts the builder (startEdit's
 *  fork is the UI gate, but the route itself must hold it too) — the
 *  visitor lands on the view, whose Edit button offers the fork */
watch(
  () => [editing.value, dashboard.value?.id, editIsCopy.value] as const,
  ([edits, , isCopy]) => {
    if (edits && isCopy && dashboard.value) {
      router.replace({ name: 'board', params: { project: project.value, dashboardId: dashboardId.value } })
    }
  },
  { immediate: true },
)

/** the slice A create flow pushed ?edit=1 — redirect onto the edit route
 *  once so old links keep working (consumed: a refresh opens view mode) */
onMounted(() => {
  if (route.name === 'board' && route.query.edit === '1') {
    router.replace({ name: 'board-edit', params: { project: project.value, dashboardId: dashboardId.value }, query: {} })
  }
})

async function startEdit() {
  if (!dashboard.value) return
  if (editIsCopy.value) {
    try {
      const copy = await store.makePersonalCopy(project.value, dashboard.value.id)
      if (copy) {
        toast.success('Your copy was created. Edits save there, the project board stays put')
        router.push({ name: 'board-edit', params: { project: project.value, dashboardId: copy.id } })
      }
    } catch (err) {
      toast.error(`Copy not created: ${(err as Error).message}`)
    }
    return
  }
  router.push({ name: 'board-edit', params: { project: project.value, dashboardId: dashboard.value.id } })
}

/** save the doc, then leave to the view route (or the guard's
 *  original target when the leave-confirm bar initiated the save) */
async function saveDoc(doc: Dashboard['doc'], target?: RouteLocationNormalized | null) {
  if (!dashboard.value || !doc) return
  saving.value = true
  try {
    await store.saveDoc(project.value, dashboard.value.id, doc)
    toast.success('Dashboard saved')
    leaveBypass = true
    if (target) await router.push(target)
    else await router.push({ name: 'board', params: { project: project.value, dashboardId: dashboard.value.id } })
  } catch (err) {
    // §3.4: a 400 highlights the NAMED widget inline (no hint copy)
    const msg = (err as Error).message
    toast.error(`Not saved: ${msg}`)
    builder.value?.selectWidgetFromError(msg)
  } finally {
    saving.value = false
    leaveBypass = false
  }
}

// ── the unsaved-draft leave guard (§2.1): inline confirm, never modal ──

const builder = ref<InstanceType<typeof DashboardBuilder> | null>(null)
const confirmLeave = ref(false)
let leaveBypass = false
let pendingTo: RouteLocationNormalized | null = null

onBeforeRouteLeave((to) => {
  if (leaveBypass || !editing.value) return true
  if (!builder.value?.dirty) return true
  // block and raise the inline confirm bar (never window.confirm)
  pendingTo = to
  confirmLeave.value = true
  return false
})

function keepEditing() {
  confirmLeave.value = false
  pendingTo = null
}

async function discardAndLeave() {
  const to = pendingTo
  pendingTo = null
  confirmLeave.value = false
  leaveBypass = true
  try {
    if (to) await router.push(to)
    else await router.push({ name: 'board', params: { project: project.value, dashboardId: dashboardId.value } })
  } finally {
    leaveBypass = false
  }
}

async function saveAndLeave() {
  // the guard's Save runs the SAME normalized save the toolbar Save runs
  const doc = builder.value?.save()
  if (!doc) {
    void discardAndLeave()
    return
  }
  confirmLeave.value = false
  const to = pendingTo
  pendingTo = null
  await saveDoc(doc, to)
}

/** the builder's Cancel is an explicit discard: leave immediately */
function cancelEdit() {
  leaveBypass = true
  router.push({ name: 'board', params: { project: project.value, dashboardId: dashboardId.value } })
}

// ── the header menu: the scope moves (§2.5) ────────────────────────────

const boardMenu = computed(() => {
  const items: { key: string; label: string; disabled?: boolean }[] = []
  if (dashboard.value?.scope === 'personal') {
    items.push({ key: 'publish', label: 'Publish to project', disabled: !canMaintain.value })
  }
  if (dashboard.value?.scope === 'project') {
    items.push({ key: 'copy', label: 'Make a personal copy' })
  }
  return items
})

async function onBoardMenu(key: string) {
  const d = dashboard.value
  if (!d) return
  try {
    if (key === 'publish') {
      await store.publishToProject(project.value, d.id)
      toast.success(`"${d.doc?.name ?? d.name}" is now shared with the project`)
    } else if (key === 'copy') {
      const copy = await store.makePersonalCopy(project.value, d.id)
      if (copy) {
        toast.success(`Your copy of "${d.doc?.name ?? d.name}" was created`)
        router.push({ name: 'board', params: { project: project.value, dashboardId: copy.id } })
      }
    }
  } catch (err) {
    toast.error(`Not done: ${(err as Error).message}`)
  }
}

defineExpose({ startEdit, onBoardMenu, saveDoc, cancelEdit, editing })

// ── the filter bar (§4): the viewer's selections live in the URL — a
// filtered board is shareable; the runtime composes them client-side
const filterSelection = computed<FilterSelection>(() =>
  dashboard.value?.doc
    ? selectionFromQuery(route.query as Record<string, unknown>, dashboard.value.doc)
    : { vars: {}, adhoc: '' },
)
</script>

<template>
  <section class="view">
    <!-- the inline unsaved-changes confirm bar (replaces window.confirm) -->
    <div
      v-if="confirmLeave"
      class="leave-bar"
      data-testid="unsaved-confirm"
      role="alertdialog"
      aria-label="Unsaved changes"
    >
      <span class="leave-text">Unsaved changes on "{{ dashboard?.doc?.name ?? dashboard?.name }}"</span>
      <span class="leave-actions">
        <button
          class="ghost"
          type="button"
          data-testid="unsaved-keep"
          @click="keepEditing"
        >
          Keep editing
        </button>
        <button
          class="ghost"
          type="button"
          data-testid="unsaved-discard"
          @click="discardAndLeave"
        >
          Discard
        </button>
        <button
          class="primary"
          type="button"
          data-testid="unsaved-save"
          :disabled="saving"
          @click="saveAndLeave"
        >
          {{ saving ? 'saving…' : 'Save' }}
        </button>
      </span>
    </div>

    <header
      v-if="dashboard"
      class="head"
    >
      <div class="head-main">
        <h1 class="title">
          {{ dashboard.doc?.name ?? dashboard.name }}
        </h1>
        <!-- the scope mark (§2.5): icon + label, muted, no status hue -->
        <span
          class="scope-mark"
          :data-scope="dashboard.scope"
        >
          <TorIcon
            :name="dashboard.scope === 'project' ? 'users' : 'user'"
            :size="13"
          />
          {{ dashboard.scope === 'project' ? 'Shared with project' : 'Only you' }}
        </span>
      </div>
      <span
        v-if="saving"
        class="state"
      >saving…</span>
      <NDropdown
        v-if="boardMenu.length"
        :options="boardMenu"
        trigger="click"
        @select="onBoardMenu"
      >
        <button
          class="iconbtn"
          type="button"
          aria-label="Dashboard actions"
          data-testid="board-menu"
        >
          <TorIcon
            name="more"
            :size="16"
          />
        </button>
      </NDropdown>
      <button
        v-if="!editing"
        class="primary"
        type="button"
        data-testid="dashboard-edit"
        :title="editIsCopy ? 'Creates your personal copy and opens it in edit mode' : undefined"
        @click="startEdit"
      >
        {{ editIsCopy ? 'Edit a copy' : 'Edit' }}
      </button>
    </header>

    <p
      v-if="loading"
      class="state"
    >
      Loading dashboard…
    </p>
    <p
      v-else-if="!dashboard"
      class="state bad"
    >
      Dashboard not found.
      <router-link :to="{ name: 'dashboards', params: { project } }">
        Back to dashboards
      </router-link>
    </p>

    <template v-else-if="dashboard.doc">
      <DashboardRuntime
        v-if="!editing"
        :key="`rt-${dashboard.id}-${dashboard.updatedAt}`"
        :project="project"
        :doc="dashboard.doc"
        :selection="filterSelection"
      />
      <DashboardBuilder
        v-else-if="!editIsCopy"
        ref="builder"
        :project="project"
        :doc="dashboard.doc"
        :dashboard-id="dashboard.id"
        @save="(doc: Dashboard['doc']) => saveDoc(doc)"
        @cancel="cancelEdit"
      />
    </template>

    <!-- the filter bar (§4.1): one row directly under the tabs; collapses
         to a single + Filter when the board declares nothing. Edit mode
         mounts its own draft-bound bar inside the builder. -->
    <DashboardFilterBar
      v-if="dashboard?.doc && !editing"
      :project="project"
      :doc="dashboard.doc"
      data-testid="board-filter-bar"
    />
    <p
      v-if="dashboard && !editing"
      class="foot-meta"
    >
      {{ dashboard.doc?.widgets.length ?? 0 }} widgets · updated {{ relTime(dashboard.updatedAt) }}
    </p>
  </section>
</template>

<style scoped>
.view {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-width: 0;
}
/* the inline leave-confirm bar: part of the surface, never a modal */
.leave-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.leave-text {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  font-weight: 500;
}
.leave-actions {
  display: flex;
  gap: var(--tor-space-2);
}
.leave-actions .ghost,
.leave-actions .primary {
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.leave-actions .primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.leave-actions .primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.leave-actions .primary:disabled {
  opacity: 0.6;
  cursor: default;
}
.leave-actions .ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.leave-actions .ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.leave-actions .primary:focus-visible,
.leave-actions .ghost:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.head-main {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the scope mark (§2.5): icon + label, muted — scope is not a status,
 * never a hue */
.scope-mark {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.iconbtn:hover,
.iconbtn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}
.primary {
  height: 30px;
  padding: 0 14px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.primary:hover {
  background: var(--color-intent-primary-bg-hover);
}
.primary:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.foot-meta {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
