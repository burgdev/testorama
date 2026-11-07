<script setup lang="ts">
/**
 * DashboardsView (M5, slice 2; add-dashboard-refactoring §2.5): the top
 * menu — project dashboards (shared, maintainer-curated) + personal
 * (the caller's own), the New-dashboard popover (blank create + scope
 * chooser: the "cannot define project dashboards" fix — the API always
 * supported project scope, the UI never offered it), set-default per
 * project (stored on the project-plane settings seam, key
 * `default_dashboard`), and the scope-moving actions from the row
 * context menu (Publish to project / Make a personal copy). Empty state
 * lands on the template picker — a fresh server offers a helpful create
 * flow, never a blank page.
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDropdown, NPopover, NRadioGroup, NRadioButton, NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { useAuthStore } from '@/stores/auth'
import { relTime } from '@/lib/format'
import type { Dashboard, DashboardTemplate } from '@/api/types'
import { canMaintainProject } from '@/lib/collab'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()
const auth = useAuthStore()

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

/** can the caller write PROJECT dashboards here? The server gates on
 *  project-settings:write (SharedWrite) — this mirrors it for the UI:
 *  disabled options + hints instead of 403 surprises. */
const canMaintain = computed(() => canMaintainProject(auth.profile, project.value))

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

// ── create: from template (kept) + the New-dashboard popover (§2.5) ───────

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

const showNew = ref(false)

/** the popover's start-from options: Blank · templates · copy of the
 *  default board (the "current board" stand-in in the manage view) */
const startOptions = computed(() => {
  const opts: { label: string; value: string }[] = [{ label: 'Blank dashboard', value: 'blank' }]
  const defaultBoard = dashboards.value.find((d) => d.id === defaultId.value)
  if (defaultBoard) opts.push({ label: `Copy of ${defaultBoard.name}`, value: `copy:${defaultBoard.id}` })
  for (const t of templates.value) opts.push({ label: `Template: ${t.name}`, value: `tpl:${t.key}` })
  return opts
})

/** visible-to default (§2.5): project for a maintainer on a project with
 *  no project boards yet; otherwise personal */
const newForm = reactive({ name: '', start: 'blank', scope: 'personal' as 'project' | 'personal' })
function openNew() {
  newForm.name = ''
  newForm.start = 'blank'
  newForm.scope = canMaintain.value && projectBoards.value.length === 0 ? 'project' : 'personal'
  showNew.value = true
}

async function createNew() {
  const name = newForm.name.trim()
  if (!name) return
  creating.value = 'new'
  try {
    let doc: Dashboard['doc'] | undefined
    if (newForm.start === 'blank') {
      doc = { version: 1, name, widgets: [] }
    } else if (newForm.start.startsWith('copy:')) {
      const src = dashboards.value.find((d) => d.id === newForm.start.slice(5))
      doc = src?.doc ? JSON.parse(JSON.stringify(src.doc)) : undefined
      if (doc) doc.name = name
    } else if (newForm.start.startsWith('tpl:')) {
      const t = templates.value.find((x) => x.key === newForm.start.slice(4))
      if (t) doc = t.doc
    }
    const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards`, {
      method: 'POST',
      body: { name, scope: newForm.scope, doc },
    })
    toast.success(newForm.scope === 'project' ? `"${name}" published to the project` : `"${name}" created (yours)`)
    const boardId = res.data?.id ?? ''
    if (project.value && boardId) {
      showNew.value = false
      router.push({ name: 'board', params: { project: project.value, dashboardId: boardId }, query: { edit: '1' } })
    } else {
      void load()
    }
  } catch (err) {
    toast.error(`Not created: ${(err as Error).message}`)
  } finally {
    creating.value = ''
  }
}

// ── scope moves + delete: the row context menu (§2.5) ─────────────────────

async function publishToProject(d: Dashboard) {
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

async function makePersonalCopy(d: Dashboard) {
  try {
    const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project.value)}/dashboards`, {
      method: 'POST',
      body: { name: `${d.name} (copy)`, scope: 'personal', doc: d.doc },
    })
    toast.success(`Your copy of "${d.name}" was created`)
    void load()
    const boardId = res.data?.id ?? ''
    if (boardId) router.push({ name: 'board', params: { project: project.value, dashboardId: boardId } })
  } catch (err) {
    toast.error(`Not copied: ${(err as Error).message}`)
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

function rowMenu(d: Dashboard) {
  const items: { key: string; label: string; disabled?: boolean }[] = []
  if (d.scope === 'project' && defaultId.value !== d.id) {
    items.push({ key: 'default', label: 'Set as project default' })
  }
  if (d.scope === 'personal' && canMaintain.value) {
    items.push({ key: 'publish', label: 'Publish to project' })
  }
  if (d.scope === 'project') {
    items.push({ key: 'copy', label: 'Make a personal copy' })
  }
  if (items.length) items.push({ key: 'sep', label: '' })
  items.push({ key: 'delete', label: 'Delete' })
  return items.filter((i) => i.key !== 'sep' || items.length > 1)
}

async function onRowMenu(key: string, d: Dashboard) {
  if (key === 'default') void setDefault(d.id)
  if (key === 'publish') void publishToProject(d)
  if (key === 'copy') void makePersonalCopy(d)
  if (key === 'delete') void remove(d)
}

// the spec drives the portaled NDropdown through the handler (the
// TestRunReportView onMenu pattern — portal nodes are not clickable in jsdom)
defineExpose({ onRowMenu, canMaintain, createNew, newForm })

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
      <div class="head-row">
        <p class="sub">
          Project boards are shared (maintainers curate); personal boards are
          yours alone.
        </p>
        <NPopover
          v-model:show="showNew"
          trigger="click"
          placement="bottom-end"
          :show-arrow="false"
        >
          <template #trigger>
            <button
              class="primary"
              type="button"
              data-testid="new-dashboard"
              @click="openNew"
            >
              + New dashboard
            </button>
          </template>
          <!-- the §2.5 popover: an inline panel, never a modal -->
          <form
            class="new-pop"
            data-testid="new-dashboard-popover"
            @submit.prevent="createNew"
          >
            <h2 class="new-h">
              New dashboard
            </h2>
            <label class="nf">
              <span>Name</span>
              <input
                v-model="newForm.name"
                type="text"
                maxlength="80"
                placeholder="Nightly health"
                data-testid="new-dashboard-name"
                required
              >
            </label>
            <label class="nf">
              <span>Start from</span>
              <NSelect
                v-model:value="newForm.start"
                :options="startOptions"
                size="small"
                data-testid="new-dashboard-start"
              />
            </label>
            <div class="nf">
              <span>Visible to</span>
              <NRadioGroup
                v-model:value="newForm.scope"
                name="new-dashboard-scope"
                data-testid="new-dashboard-scope"
              >
                <NRadioButton value="personal">
                  Only me
                </NRadioButton>
                <NRadioButton
                  value="project"
                  :disabled="!canMaintain"
                >
                  Everyone in {{ project }}
                </NRadioButton>
              </NRadioGroup>
            </div>
            <p
              v-if="!canMaintain"
              class="nf-hint"
            >
              Project dashboards are curated by maintainers. Create it as
              yours, then ask a maintainer to publish it.
            </p>
            <div class="nf-actions">
              <button
                class="ghost"
                type="button"
                @click="showNew = false"
              >
                Cancel
              </button>
              <button
                class="primary"
                type="submit"
                :disabled="!newForm.name.trim() || creating === 'new'"
                data-testid="new-dashboard-create"
              >
                {{ creating === 'new' ? 'creating…' : 'Create' }}
              </button>
            </div>
          </form>
        </NPopover>
      </div>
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
          No shared boards yet: maintainers create them with New dashboard.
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
            <span
              v-if="defaultId === d.id"
              class="default-chip"
              title="The project home redirects here"
            >default</span>
            <NDropdown
              :options="rowMenu(d)"
              trigger="click"
              @select="(key: string) => onRowMenu(key, d)"
            >
              <button
                class="iconbtn"
                type="button"
                :aria-label="`Actions for ${d.name}`"
                :data-testid="`row-menu-${d.id}`"
              >
                ⋯
              </button>
            </NDropdown>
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
          None yet: create one with New dashboard or from a template below.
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
            <NDropdown
              :options="rowMenu(d)"
              trigger="click"
              @select="(key: string) => onRowMenu(key, d)"
            >
              <button
                class="iconbtn"
                type="button"
                :aria-label="`Actions for ${d.name}`"
                :data-testid="`row-menu-${d.id}`"
              >
                ⋯
              </button>
            </NDropdown>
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
  gap: var(--tor-space-2);
}
.head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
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
  line-height: var(--tor-lh-body);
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
  font-size: var(--tor-text-xs);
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
.row-open:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
  border-radius: var(--tor-radius-control);
}
.row-meta {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.default-chip {
  padding: 1px 8px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-pill);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
}
.iconbtn {
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-md);
  line-height: 1;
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

/* the New-dashboard popover (§2.5) — UNSCOPED: NPopover portals to body */
:global(.new-pop) {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  width: 300px;
  padding: var(--tor-space-3);
}
:global(.new-pop .new-h) {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
:global(.new-pop .nf) {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
:global(.new-pop .nf > span) {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
:global(.new-pop .nf input) {
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
:global(.new-pop .nf input:focus-visible) {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
:global(.new-pop .nf-hint) {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  line-height: var(--tor-lh-body);
}
:global(.new-pop .nf-actions) {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
}

.primary,
.ghost {
  height: 30px;
  padding: 0 14px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.primary:focus-visible,
.ghost:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.primary:disabled {
  opacity: 0.6;
  cursor: default;
}
.ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
</style>
