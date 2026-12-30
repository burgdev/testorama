<script setup lang="ts">
/**
 * DashboardsManage (add-dashboard-refactoring §2.1, slice B): the full
 * dashboards list — the old DashboardsView content, promoted to the
 * shell's `manage` child (name 'dashboards-manage'). Project boards
 * (shared, maintainer-curated) + personal (the caller's own), the
 * New-dashboard popover (the §2.5 scope chooser), set-default, and the
 * scope-moving row actions. All data flows through the dashboards store
 * now (the ONE data home); delete is an INLINE confirm row (never
 * the native confirm — the impeccable law).
 *
 * ON THE LIST ANATOMY (openspec add-ui-page-anatomy, task 3.C; DESIGN.md
 * "Page anatomy", List): TorPageHeader (the page name, the count "n
 * dashboards" through `count`, the one-line description, the New
 * dashboard door in `actions`), then the body: the two groups' rows are
 * TorListRow (the row is the link to the board: the name in `title`,
 * the widget count and the updated stamp in `meta`, the default chip and
 * the row menu (or the inline confirm) in `actions`), and the empty
 * state is the one TorEmptyState with the template picker as its body
 * (L35: the hand empty section's paragraph is gone).
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDropdown } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import { relTime } from '@/lib/format'
import { pluralize } from '@/lib/plural'
import type { RouteLocationRaw } from 'vue-router'
import DashboardTemplatePicker from '@/components/dashboards/DashboardTemplatePicker.vue'
import DashboardNewPopover from '@/components/dashboards/DashboardNewPopover.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import { loadFailureCopy } from '@/lib/errorText'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import type { Dashboard, DashboardTemplate } from '@/api/types'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const dashboards = computed(() => store.projects[project.value]?.list ?? [])
/** the board list has answered (a later read keeps what stands): until then
 *  no count and no "No dashboards yet" (openspec fix-loading-states, R1) */
const answered = computed(() => !!store.projects[project.value]?.loaded || dashboards.value.length > 0)
const failure = computed(() => store.projects[project.value]?.error ?? '')
const errorCopy = computed(() =>
  !answered.value && failure.value ? loadFailureCopy(failure.value, 'Dashboards unavailable') : null)
const counting = computed(() => !answered.value && !errorCopy.value)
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

/** the row's route (the row is the link: TorListRow's href carries the
 *  board URL; both params come from the row and the route, never built
 *  without them) */
function boardRoute(d: Dashboard): RouteLocationRaw {
  return { name: 'board', params: { ...projectParams(project.value), dashboardId: d.id } }
}

/** the row's facts: the widget count (through the one pluralize helper,
 *  the header's: the opus UI review of record, item 14), the updated
 *  stamp (the old title-only hover fact, now a visible fact) */
function rowMeta(d: Dashboard): string[] {
  return [pluralize(d.doc?.widgets.length ?? 0, 'widget'), `updated ${relTime(d.updatedAt)}`]
}

</script>

<template>
  <section
    class="dashboards"
    data-testid="dashboards-manage"
  >
    <!-- THE LIST HEADER (the List anatomy): the page name, the count
         through `count` ("4 dashboards"; "0 dashboards" over the empty
         state), the description on one line, the New dashboard door (the
         §2.5 scope chooser) as the one primary action -->
    <TorPageHeader
      title="Dashboards"
      :count="answered ? { n: dashboards.length, noun: 'dashboard' } : undefined"
      :counting="counting"
      :unread="!!errorCopy"
    >
      <template #actions>
        <DashboardNewPopover :project="project" />
      </template>
      <template #description>
        Project boards are shared (maintainers curate); personal boards are
        yours alone.
      </template>
    </TorPageHeader>

    <TorSkeleton v-if="counting" />
    <TorErrorState
      v-else-if="errorCopy"
      class="unread-state"
      :message="errorCopy.message"
      :guidance="errorCopy.guidance"
      :correlation-id="errorCopy.correlationId"
      @retry="store.load(project, true)"
    />

    <!-- EMPTY STATE: the template picker (shared with the shell landing)
         as the one TorEmptyState's body (L35); `block` lets it span the
         state's width (the landing's twin) -->
    <TorEmptyState
      v-else-if="!dashboards.length"
      title="No dashboards yet"
      hint="Start from a default template: it creates your personal copy you can rearrange freely."
      block
      data-testid="dashboards-empty"
    >
      <div class="empty-body">
        <DashboardTemplatePicker
          class="empty-picker"
          :templates="templates"
          :creating="creating"
          @create="createFromTemplate"
        />
      </div>
    </TorEmptyState>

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
          class="notice"
        >
          No shared boards yet: maintainers create them with New dashboard.
        </p>
        <ul
          v-else
          class="list"
        >
          <!-- the row is the link to the board (TorListRow's href); the
               name in title, the facts in meta, the default chip and the
               menu (or the inline confirm) in actions -->
          <TorListRow
            v-for="d in projectBoards"
            :key="d.id"
            class="row"
            :href="boardRoute(d)"
            :data-testid="`dashboard-row-${d.id}`"
          >
            <template #title>
              <span class="row-name">{{ d.doc?.name ?? d.name }}</span>
            </template>
            <template #meta>
              <span class="tor-nums">{{ rowMeta(d).join(' · ') }}</span>
            </template>
            <template #actions>
              <span
                v-if="defaultId === d.id"
                class="default-chip"
                title="The project home opens here"
              >default</span>
              <!-- the inline confirm replaces the native confirm (the law) -->
              <span
                v-if="confirmingDelete === d.id"
                class="confirm"
                :data-testid="`confirm-delete-${d.id}`"
              >
                <span class="confirm-q">Delete?</span>
                <button
                  class="danger tor-hit"
                  type="button"
                  :data-testid="`confirm-delete-yes-${d.id}`"
                  @click="reallyRemove(d)"
                >
                  Delete
                </button>
                <button
                  class="ghost tor-hit"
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
                  class="iconbtn tor-hit"
                  type="button"
                  :aria-label="`Actions for ${d.doc?.name ?? d.name}`"
                  :data-testid="`row-menu-${d.id}`"
                >
                  ⋯
                </button>
              </NDropdown>
            </template>
          </TorListRow>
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
          class="notice"
        >
          None yet: create one with New dashboard or from a template below.
        </p>
        <ul
          v-else
          class="list"
        >
          <TorListRow
            v-for="d in personalBoards"
            :key="d.id"
            class="row"
            :href="boardRoute(d)"
            :data-testid="`dashboard-row-${d.id}`"
          >
            <template #title>
              <span class="row-name">{{ d.doc?.name ?? d.name }}</span>
            </template>
            <template #meta>
              <span class="tor-nums">{{ rowMeta(d).join(' · ') }}</span>
            </template>
            <template #actions>
              <span
                v-if="confirmingDelete === d.id"
                class="confirm"
                :data-testid="`confirm-delete-${d.id}`"
              >
                <span class="confirm-q">Delete?</span>
                <button
                  class="danger tor-hit"
                  type="button"
                  :data-testid="`confirm-delete-yes-${d.id}`"
                  @click="reallyRemove(d)"
                >
                  Delete
                </button>
                <button
                  class="ghost tor-hit"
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
                  class="iconbtn tor-hit"
                  type="button"
                  :aria-label="`Actions for ${d.doc?.name ?? d.name}`"
                  :data-testid="`row-menu-${d.id}`"
                >
                  ⋯
                </button>
              </NDropdown>
            </template>
          </TorListRow>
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
            class="tpl-chip tor-hit"
            type="button"
            :disabled="creating === t.key"
            :data-testid="`template-${t.key}`"
            :title="`${t.description}: creates your personal copy`"
            @click="createFromTemplate(t)"
          >
            <!-- the registered plus glyph (R7.3): never a text "+" -->
            <TorIcon
              name="plus"
              :size="12"
            />
            {{ creating === t.key ? 'creating…' : t.name }}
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
  /* the 920px column cap is GONE (R7.3, DSH-8): Manage spans the page
   * — the header's primary action sits at the page's right edge,
   * under the strip's */
}
/* the header owns the space below it (TorPageHeader: --tor-space-4); the
   page's gap starts with the first group, and its placeholder and its
   failed read's state stand where that group will (fix-loading-states R2) */
.dashboards > :deep(.tor-page-header) + .grp,
.dashboards > :deep(.tor-page-header) + .tor-skeleton,
.dashboards > :deep(.tor-page-header) + .unread-state {
  margin-top: calc(-1 * var(--tor-space-4));
}
/* the group's "none yet" line: `.notice`, never `.state` (the
   TorEmptyState root's class: a parent's scoped rule reaches the child's
   root, the landing's lesson) */
.notice {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
/* the empty state's body: the picker at the state's width (the state's
   slot is a centered row) */
.empty-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  min-width: 0;
}
/* the picker spans the state's content width (the column centers its
   items, which would shrink the grid to its own content: two columns at
   1440 instead of three, the opus UI review of record's item 4). THE
   FRAME (R7.3): the root's cap is gone, so the empty picker carries
   the measured 920px frame itself — three across at 1440, the landing's
   .empty cap's twin */
.empty-picker {
  width: 100%;
  max-width: 920px;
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
  /* the rows' own inset (TorListRow's 8px): the heading sits over the
     names, not 8px left of them (the opus UI review of record, item 12) */
  padding-inline-start: var(--tor-space-2);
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
/* the rows are TorListRow (the row is the link): the hairline between
   them, the name at the text size, no hand row rule (L30) */
.list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.row {
  border-bottom: 1px solid var(--color-border-subtle);
}
.row-name {
  min-width: 0;
  font-size: var(--tor-text-base);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.row:hover .row-name {
  color: var(--color-link-text);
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

/* the inline delete confirm (never the native confirm) */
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
/* under a finger (openspec fix-touch-floors-rest): a row's menu is 44 wide
 * by its box, and the templates' lines stand apart so their bands
 * (tor-hit) do not meet */
@media (pointer: coarse) {
  .iconbtn {
    min-width: 44px;
  }
  .tpl-row {
    row-gap: 18px;
  }
}
</style>
