<script setup lang="ts">
/**
 * DashboardsManage (add-dashboard-refactoring §2.1, slice B): the full
 * dashboards list — the old DashboardsView content, promoted to the
 * shell's `manage` child (name 'dashboards-manage'). Project boards
 * (shared, maintainer-curated) + personal (the caller's own), the
 * New-dashboard popover (the §2.5 scope chooser), set-default, and the
 * scope-moving row actions. All data flows through the dashboards store
 * now (the ONE data home); delete is an INLINE confirm row (never
 * window.confirm — the impeccable law).
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDropdown } from 'naive-ui'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import { relTime } from '@/lib/format'
import DashboardTemplatePicker from '@/components/dashboards/DashboardTemplatePicker.vue'
import DashboardNewPopover from '@/components/dashboards/DashboardNewPopover.vue'
import type { Dashboard, DashboardTemplate } from '@/api/types'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const loading = computed(() => store.projects[project.value]?.loading ?? false)
const dashboards = computed(() => store.projects[project.value]?.list ?? [])
const templates = computed<DashboardTemplate[]>(() => store.projects[project.value]?.templates ?? [])
const defaultId = computed(() => store.projects[project.value]?.projectDefault ?? '')

onMounted(() => {
  if (project.value) void store.load(project.value)
})

const projectBoards = computed(() => dashboards.value.filter((d) => d.scope === 'project'))
const personalBoards = computed(() => dashboards.value.filter((d) => d.scope === 'personal'))
const canMaintain = computed(() => store.canMaintain(project.value))

// ── create: from template (personal copy) + the §2.5 popover ──────────

const creating = ref('')

async function createFromTemplate(t: DashboardTemplate) {
  creating.value = t.key
  try {
    const d = await store.create(project.value, { name: t.name, scope: 'personal', doc: t.doc })
    if (d) {
      toast.success(`"${t.name}" created (your personal copy)`)
      router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: d.id } })
    }
  } catch (err) {
    toast.error(`Not created: ${(err as Error).message}`)
  } finally {
    creating.value = ''
  }
}

// ── set default / scope moves / delete: the row context menu ──────────

async function setDefault(d: Dashboard) {
  try {
    await store.setProjectDefault(project.value, d.id)
    toast.success('Default dashboard set')
  } catch (err) {
    toast.error(`Not set: ${(err as Error).message}`)
  }
}

async function makePersonalCopy(d: Dashboard) {
  try {
    const copy = await store.makePersonalCopy(project.value, d.id)
    if (copy) {
      toast.success(`Your copy of "${d.doc?.name ?? d.name}" was created`)
      router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: copy.id } })
    }
  } catch (err) {
    toast.error(`Not copied: ${(err as Error).message}`)
  }
}

/** inline confirm (the impeccable law): the row becomes the confirm bar */
const confirmingDelete = ref('')

async function reallyRemove(d: Dashboard) {
  try {
    await store.remove(project.value, d.id)
    confirmingDelete.value = ''
    toast.success(`"${d.doc?.name ?? d.name}" deleted`)
  } catch (err) {
    toast.error(`Not deleted: ${(err as Error).message}`)
  }
}

/** one row-menu option: a labeled action or an NDropdown DIVIDER (a
 *  plain {label: ''} renders as a clickable empty option) */
type RowMenuOption = { key: string; label: string; disabled?: boolean } | { type: 'divider'; key: string }

function rowMenu(d: Dashboard): RowMenuOption[] {
  const head: RowMenuOption[] = []
  if (d.scope === 'project' && canMaintain.value && defaultId.value !== d.id) {
    head.push({ key: 'default', label: 'Set as project default' })
  }
  if (d.scope === 'personal' && canMaintain.value) {
    head.push({ key: 'publish', label: 'Publish to project' })
  }
  if (d.scope === 'project') {
    head.push({ key: 'copy', label: 'Make a personal copy' })
  }
  const items: RowMenuOption[] = [...head]
  if (head.length) items.push({ type: 'divider', key: 'd1' })
  items.push({ key: 'delete', label: 'Delete' })
  return items
}

async function onRowMenu(key: string, d: Dashboard) {
  if (key === 'default') void setDefault(d)
  if (key === 'publish') {
    try {
      await store.publishToProject(project.value, d.id)
      toast.success(`"${d.doc?.name ?? d.name}" is now shared with the project`)
    } catch (err) {
      toast.error(`Not published: ${(err as Error).message}`)
    }
  }
  if (key === 'copy') void makePersonalCopy(d)
  if (key === 'delete') confirmingDelete.value = d.id
}

// the spec drives the portaled NDropdown through the handler (the
// TestRunReportView onMenu pattern — portal nodes are not clickable in jsdom)
defineExpose({ onRowMenu, canMaintain, confirmingDelete, reallyRemove })

function open(d: Dashboard) {
  // HOT BUG GUARD: never build a board URL without both params
  if (!project.value || !d.id) return
  router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: d.id } })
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
        <DashboardNewPopover :project="project" />
      </div>
    </header>

    <p
      v-if="loading"
      class="state"
    >
      Loading dashboards…
    </p>

    <!-- EMPTY STATE: the template picker (shared with the shell landing) -->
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
      <DashboardTemplatePicker
        :templates="templates"
        :creating="creating"
        @create="createFromTemplate"
      />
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
              <span class="row-name">{{ d.doc?.name ?? d.name }}</span>
              <span class="row-meta">{{ d.doc?.widgets.length ?? 0 }} widgets</span>
            </button>
            <span
              v-if="defaultId === d.id"
              class="default-chip"
              title="The project home opens here"
            >default</span>
            <!-- the inline confirm replaces window.confirm (the law) -->
            <span
              v-if="confirmingDelete === d.id"
              class="confirm"
              :data-testid="`confirm-delete-${d.id}`"
            >
              <span class="confirm-q">Delete?</span>
              <button
                class="danger"
                type="button"
                :data-testid="`confirm-delete-yes-${d.id}`"
                @click="reallyRemove(d)"
              >
                Delete
              </button>
              <button
                class="ghost"
                type="button"
                @click="confirmingDelete = ''"
              >
                Keep
              </button>
            </span>
            <NDropdown
              v-else
              :options="rowMenu(d)"
              trigger="click"
              @select="(key: string) => onRowMenu(key, d)"
            >
              <button
                class="iconbtn"
                type="button"
                :aria-label="`Actions for ${d.doc?.name ?? d.name}`"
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
              <span class="row-name">{{ d.doc?.name ?? d.name }}</span>
              <span class="row-meta">{{ d.doc?.widgets.length ?? 0 }} widgets</span>
            </button>
            <span
              v-if="confirmingDelete === d.id"
              class="confirm"
              :data-testid="`confirm-delete-${d.id}`"
            >
              <span class="confirm-q">Delete?</span>
              <button
                class="danger"
                type="button"
                :data-testid="`confirm-delete-yes-${d.id}`"
                @click="reallyRemove(d)"
              >
                Delete
              </button>
              <button
                class="ghost"
                type="button"
                @click="confirmingDelete = ''"
              >
                Keep
              </button>
            </span>
            <NDropdown
              v-else
              :options="rowMenu(d)"
              trigger="click"
              @select="(key: string) => onRowMenu(key, d)"
            >
              <button
                class="iconbtn"
                type="button"
                :aria-label="`Actions for ${d.doc?.name ?? d.name}`"
                :data-testid="`row-menu-${d.id}`"
              >
                ⋯
              </button>
            </NDropdown>
          </li>
        </ul>
      </section>

      <!-- templates (always offered) — a QUIET INLINE ROW -->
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
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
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

/* the inline delete confirm (never window.confirm) */
.confirm {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 2px 8px;
  border: 1px solid var(--color-status-failed-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-status-failed-bg-subtle);
}
.confirm-q {
  font-size: var(--tor-text-xs);
  color: var(--color-status-failed-text);
}
.confirm .danger,
.confirm .ghost {
  height: 24px;
  padding: 0 10px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.confirm .danger {
  border: 1px solid var(--color-status-failed-border);
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.confirm .danger:hover {
  filter: brightness(0.95);
}
.confirm .ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.confirm .ghost:hover {
  background: var(--color-control-bg-hover);
}
.confirm .danger:focus-visible,
.confirm .ghost:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>
