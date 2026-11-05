<script setup lang="ts">
/**
 * DashboardsView (M5, slice 2): the top menu — project dashboards (shared,
 * maintainer-curated) + personal (the caller's own), create-from-template
 * (the backend's read-only code constants; create = an ordinary create
 * carrying the template's doc), set-default per project (stored on the
 * project-plane settings seam, key `default_dashboard` — the KV plane
 * accepts unknown JSON-string keys). Empty state lands on the template
 * picker — a fresh server offers a helpful create flow, never a blank
 * page.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import type { Dashboard, DashboardTemplate } from '@/api/types'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const dashboards = ref<Dashboard[]>([])
const templates = ref<DashboardTemplate[]>([])
const loading = ref(true)
const creating = ref('')

async function load() {
  loading.value = true
  try {
    const [list, tpl] = await Promise.all([
      api<{ data?: Dashboard[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards`),
      api<{ data?: DashboardTemplate[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards/templates`),
    ])
    dashboards.value = list.data ?? []
    templates.value = tpl.data ?? []
  } catch (err) {
    toast.error(`Dashboards failed to load: ${(err as Error).message}`)
  } finally {
    loading.value = false
  }
}
onMounted(load)

const projectBoards = computed(() => dashboards.value.filter((d) => d.scope === 'project'))
const personalBoards = computed(() => dashboards.value.filter((d) => d.scope === 'personal'))

/** the project-plane default (the KV seam; string dashboard id) */
const defaultId = ref('')
async function loadDefault() {
  try {
    const res = await api<{ data?: { key: string; value?: unknown }[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/settings`)
    const row = (res.data ?? []).find((e) => e.key === 'default_dashboard')
    defaultId.value = typeof row?.value === 'string' ? row.value : ''
  } catch {
    defaultId.value = ''
  }
}
onMounted(loadDefault)

async function setDefault(id: string) {
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/settings`, {
      method: 'PUT',
      body: { values: { default_dashboard: id } },
    })
    defaultId.value = id
    toast.success('Default dashboard set')
  } catch (err) {
    toast.error(`Not set: ${(err as Error).message}`)
  }
}

async function clearDefault() {
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/settings/default_dashboard`, { method: 'DELETE' })
    defaultId.value = ''
    toast.success('Default dashboard cleared')
  } catch {
    defaultId.value = ''
  }
}

/** create-from-template: an ordinary create carrying the template doc */
async function createFromTemplate(t: DashboardTemplate) {
  creating.value = t.key
  try {
    const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards`, {
      method: 'POST',
      body: { name: t.name, scope: 'personal', doc: t.doc },
    })
    toast.success(`"${t.name}" created (your personal copy)`)
    const boardId = res.data?.id ?? ''
    if (project.value && boardId) {
      router.push({ name: 'board', params: { project: project.value, dashboardId: boardId } })
    } else {
      // empty project or id — land on the list (never a broken URL)
      void load()
    }
  } catch (err) {
    toast.error(`Not created: ${(err as Error).message}`)
  } finally {
    creating.value = ''
  }
}

async function remove(d: Dashboard) {
  if (!window.confirm(`Delete "${d.name}" (${d.scope})? This cannot be undone.`)) return
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards/${encodeURIComponent(d.id)}`, { method: 'DELETE' })
    dashboards.value = dashboards.value.filter((x) => x.id !== d.id)
    if (defaultId.value === d.id) void clearDefault()
    toast.success(`"${d.name}" deleted`)
  } catch (err) {
    toast.error(`Not deleted: ${(err as Error).message}`)
  }
}

function open(d: Dashboard) {
  // HOT BUG GUARD: never build a board URL without both params
  if (!project.value || !d.id) return
  router.push({ name: 'board', params: { project: project.value, dashboardId: d.id } })
}
</script>

<template>
  <section class="dashboards">
    <header class="head">
      <h1 class="title">
        Dashboards
      </h1>
      <p class="sub">
        Project boards are shared (maintainers curate); personal boards are
        yours alone.
      </p>
    </header>

    <p
      v-if="loading"
      class="state"
    >
      Loading dashboards…
    </p>

    <!-- EMPTY STATE: the template picker IS the landing (never blank) -->
    <section
      v-else-if="!dashboards.length"
      class="empty"
      aria-label="Create your first dashboard"
    >
      <h2>No dashboards yet</h2>
      <p class="empty-hint">
        Start from a default template: it creates <strong>your personal
          copy</strong> you can rearrange freely.
      </p>
      <div class="tpl-grid">
        <button
          v-for="t in templates"
          :key="t.key"
          class="tpl"
          type="button"
          :disabled="creating === t.key"
          :data-testid="`template-${t.key}`"
          @click="createFromTemplate(t)"
        >
          <span class="tpl-name">{{ t.name }}</span>
          <span class="tpl-desc">{{ t.description }}</span>
          <span class="tpl-cta">{{ creating === t.key ? 'creating…' : `+ ${t.doc.widgets.length} widgets` }}</span>
        </button>
      </div>
    </section>

    <template v-else>
      <!-- PROJECT boards -->
      <section
        class="grp"
        aria-label="Project dashboards"
      >
        <h2 class="grp-h">
          Project
          <span class="tor-nums">{{ projectBoards.length }}</span>
        </h2>
        <p
          v-if="!projectBoards.length"
          class="state"
        >
          No shared boards: maintainers create them.
        </p>
        <ul
          v-else
          class="list"
        >
          <li
            v-for="d in projectBoards"
            :key="d.id"
            class="row"
          >
            <button
              class="row-open"
              type="button"
              :title="`updated ${relTime(d.updatedAt)}`"
              @click="open(d)"
            >
              <span class="row-name">{{ d.name }}</span>
              <span class="row-meta">{{ d.doc?.widgets.length ?? 0 }} widgets</span>
            </button>
            <button
              v-if="defaultId !== d.id"
              class="ghost"
              type="button"
              title="Land the project home redirect here"
              @click="setDefault(d.id)"
            >
              Set default
            </button>
            <span
              v-else
              class="default-chip"
              title="The project home redirects here"
            >default</span>
            <button
              class="iconbtn"
              type="button"
              :aria-label="`Delete ${d.name}`"
              @click="remove(d)"
            >
              ×
            </button>
          </li>
        </ul>
      </section>

      <!-- PERSONAL boards -->
      <section
        class="grp"
        aria-label="Personal dashboards"
      >
        <h2 class="grp-h">
          Personal
          <span class="tor-nums">{{ personalBoards.length }}</span>
        </h2>
        <p
          v-if="!personalBoards.length"
          class="state"
        >
          None yet: create one from a template below.
        </p>
        <ul
          v-else
          class="list"
        >
          <li
            v-for="d in personalBoards"
            :key="d.id"
            class="row"
          >
            <button
              class="row-open"
              type="button"
              :title="`updated ${relTime(d.updatedAt)}`"
              @click="open(d)"
            >
              <span class="row-name">{{ d.name }}</span>
              <span class="row-meta">{{ d.doc?.widgets.length ?? 0 }} widgets</span>
            </button>
            <button
              class="iconbtn"
              type="button"
              :aria-label="`Delete ${d.name}`"
              @click="remove(d)"
            >
              ×
            </button>
          </li>
        </ul>
      </section>

      <!-- templates (always offered) — a QUIET INLINE ROW (ux-overhaul
           P2: the old always-on card grid nested cards under cards; the
           full picker lives in the empty state above) -->
      <section
        class="grp"
        aria-label="Create from template"
      >
        <h2 class="grp-h">
          New from template
        </h2>
        <div class="tpl-row">
          <button
            v-for="t in templates"
            :key="t.key"
            class="tpl-chip"
            type="button"
            :disabled="creating === t.key"
            :data-testid="`template-${t.key}`"
            :title="`${t.description}: creates your personal copy`"
            @click="createFromTemplate(t)"
          >
            + {{ creating === t.key ? 'creating…' : t.name }}
          </button>
        </div>
      </section>
    </template>
  </section>
</template>

<style scoped>
.dashboards {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  max-width: 920px;
}
.head {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.sub {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.empty {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-6);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
}
.empty h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.empty-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.tpl-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: var(--tor-space-3);
}

/* the QUIET inline template row (ux-overhaul P2): chips, not cards —
 * the empty state keeps the full picker; a populated list gets one
 * quiet affordance row instead of nested card grids */
.tpl-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.tpl-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 26px;
  padding: 0 12px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tpl-chip:hover:not(:disabled) {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.tpl-chip:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tpl-chip:disabled {
  opacity: 0.6;
  cursor: default;
}
.tpl {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: var(--tor-space-4);
  text-align: left;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  cursor: pointer;
  font: inherit;
}
.tpl:hover:not(:disabled) {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.tpl-name {
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.tpl-desc {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  line-height: 1.5;
}
.tpl-cta {
  font-size: var(--tor-text-xs);
  color: var(--color-intent-primary-text);
}
.grp {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.grp-h {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-secondary);
  display: flex;
  gap: 8px;
  align-items: baseline;
}
.grp-h .tor-nums {
  font-size: 12px;
  color: var(--color-text-muted);
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.row-open {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.row-name {
  font-size: var(--tor-text-base);
  font-weight: 500;
  color: var(--color-text-primary);
}
.row-open:hover .row-name {
  color: var(--color-link-text);
  text-decoration: underline;
}
.row-meta {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.default-chip {
  padding: 1px 8px;
  border: 1px solid var(--color-accent-border);
  border-radius: 999px;
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: 11px;
  line-height: 16px;
}
.ghost {
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.ghost:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.iconbtn {
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: 50%;
  background: none;
  color: var(--color-text-muted);
  font-size: 15px;
  cursor: pointer;
}
.iconbtn:hover {
  background: var(--color-status-failed-bg-subtle, var(--color-control-bg-hover));
  color: var(--color-status-failed-text);
}
</style>
