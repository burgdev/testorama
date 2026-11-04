<script setup lang="ts">
/**
 * DashboardBoardView (M5, slice 3): ONE custom dashboard — the read-only
 * runtime by default; Edit re-enters the builder (the API enforces scope
 * rights). Deep-linkable at /projects/{p}/dashboards/{id}. Named
 * BoardView to never collide with the promoted projects-overview
 * DashboardView (the app landing).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import DashboardRuntime from '@/components/dashboards/DashboardRuntime.vue'
import DashboardBuilder from '@/components/dashboards/DashboardBuilder.vue'
import type { Dashboard } from '@/api/types'

const route = useRoute()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')

const dashboard = ref<Dashboard | null>(null)
const loading = ref(true)
const editing = ref(false)
const saving = ref(false)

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
    toast.success('Dashboard saved')
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
  } finally {
    saving.value = false
  }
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
        <span
          class="scope-chip"
          :class="dashboard.scope"
        >{{ dashboard.scope }}</span>
      </div>
      <span
        v-if="saving"
        class="state"
      >saving…</span>
      <button
        v-if="!editing"
        class="primary"
        type="button"
        data-testid="dashboard-edit"
        @click="editing = true"
      >
        Edit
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
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.scope-chip {
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: 999px;
  font-size: 11px;
  line-height: 16px;
  color: var(--color-text-muted);
  text-transform: capitalize;
}
.scope-chip.project {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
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
  font-size: 12px;
  color: var(--color-text-muted);
}
</style>
