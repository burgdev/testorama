<script setup lang="ts">
/**
 * DashboardBoardView (M5, slice 3): ONE custom dashboard — the read-only
 * runtime by default; Edit re-enters the builder (the API enforces scope
 * rights). Deep-linkable at /projects/{p}/dashboards/{id}. Named
 * BoardView to never collide with the promoted projects-overview
 * DashboardView (the app landing).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDropdown } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { useAuthStore } from '@/stores/auth'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/TorIcon.vue'
import DashboardRuntime from '@/components/dashboards/DashboardRuntime.vue'
import DashboardBuilder from '@/components/dashboards/DashboardBuilder.vue'
import type { Dashboard } from '@/api/types'
import { canMaintainProject } from '@/lib/collab'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()
const auth = useAuthStore()

const project = computed(() => (route.params.project as string) ?? '')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')

const dashboard = ref<Dashboard | null>(null)
const loading = ref(true)
const editing = ref(false)
const saving = ref(false)

/** can the caller edit THIS project board in place? Mirrors the
 *  server's SharedWrite gate (§2.5): a non-maintainer gets "Edit a
 *  copy" instead of a 403 on save. */
const canMaintain = computed(() => canMaintainProject(auth.profile, project.value))

/** editing a project board the caller cannot maintain forks it (§2.5):
 *  "Edit a copy" POSTs a personal copy and opens edit on THAT — the
 *  "editor saves personal, not project" scenario made visible. */
const editIsCopy = computed(() => dashboard.value?.scope === 'project' && !canMaintain.value)

async function startEdit() {
  if (!dashboard.value) return
  if (editIsCopy.value) {
    try {
      const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards`, {
        method: 'POST',
        body: { name: `${dashboard.value.name} (my copy)`, scope: 'personal', doc: dashboard.value.doc },
      })
      toast.success('Your copy was created. Edits save there, the project board stays put')
      const boardId = res.data?.id ?? ''
      if (boardId) {
        router.push({ name: 'board', params: { project: project.value, dashboardId: boardId }, query: { edit: '1' } })
      }
    } catch (err) {
      toast.error(`Copy not created: ${(err as Error).message}`)
    }
    return
  }
  editing.value = true
}

async function load() {
  // HOT BUG GUARD: empty params never fetch (the URL would 404 on a
  // collapsed double-slash; better to show the honest not-found state)
  if (!project.value || !dashboardId.value) {
    dashboard.value = null
    loading.value = false
    return
  }
  loading.value = true
  try {
    const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards/${encodeURIComponent(dashboardId.value)}`)
    dashboard.value = res.data ?? null
  } catch (err) {
    toast.error(`Dashboard not loaded: ${(err as Error).message}`)
    dashboard.value = null
  } finally {
    loading.value = false
  }
}
onMounted(load)
watch(dashboardId, load)

/** ?edit=1 opens the builder (the create + edit-a-copy flows land
 *  here); consumed once so a refresh opens view mode */
onMounted(() => {
  if (route.query.edit === '1') editing.value = true
})

async function saveDoc(doc: Dashboard['doc']) {
  if (!dashboard.value || !doc) return
  saving.value = true
  try {
    const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards/${encodeURIComponent(dashboard.value.id)}`, {
      method: 'PUT',
      body: { name: doc.name, scope: dashboard.value.scope, position: dashboard.value.position, doc },
    })
    dashboard.value = res.data ?? { ...dashboard.value, doc }
    editing.value = false
    if (route.query.edit === '1') router.replace({ query: {} })
    toast.success('Dashboard saved')
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
  } finally {
    saving.value = false
  }
}

// ── the header menu: the scope moves (§2.5) ────────────────────────────────

async function publishToProject() {
  const d = dashboard.value
  if (!d) return
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards/${encodeURIComponent(d.id)}`, {
      method: 'PUT',
      body: { name: d.name, scope: 'project', position: d.position, doc: d.doc },
    })
    toast.success(`"${d.name}" is now shared with the project`)
    void load()
  } catch (err) {
    toast.error(`Not published: ${(err as Error).message}`)
  }
}

async function makePersonalCopy() {
  const d = dashboard.value
  if (!d) return
  try {
    const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards`, {
      method: 'POST',
      body: { name: `${d.name} (copy)`, scope: 'personal', doc: d.doc },
    })
    toast.success(`Your copy of "${d.name}" was created`)
    const boardId = res.data?.id ?? ''
    if (boardId) router.push({ name: 'board', params: { project: project.value, dashboardId: boardId } })
  } catch (err) {
    toast.error(`Not copied: ${(err as Error).message}`)
  }
}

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
  if (key === 'publish') void publishToProject()
  if (key === 'copy') void makePersonalCopy()
}
</script>

<template>
  <section class="view">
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
      <router-link :to="{ name: 'dashboards', params: { project: project } }">
        Back to dashboards
      </router-link>
    </p>

    <template v-else-if="dashboard.doc">
      <DashboardRuntime
        v-if="!editing"
        :key="`rt-${dashboard.id}-${dashboard.updatedAt}`"
        :project="project"
        :doc="dashboard.doc"
      />
      <DashboardBuilder
        v-else
        :project="project"
        :doc="dashboard.doc"
        @save="saveDoc"
        @cancel="editing = false"
      />
    </template>
    <p class="foot-meta">
      {{ dashboard?.doc?.widgets.length ?? 0 }} widgets · updated {{ relTime(dashboard?.updatedAt) }}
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
.foot-meta {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
