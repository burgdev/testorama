<script setup lang="ts">
/**
 * DashboardBuilder (add-dashboard-refactoring §3.4, slice C): now the
 * THIN ORCHESTRATOR of the split builder — the sticky edit bar
 * (`Editing "Name"` · Unsaved changes · + Add widget · Dashboard
 * settings · Cancel · Save), the DashboardGridEditor, and the right
 * panel that is the WidgetConfigPanel while a widget is selected and
 * the DashboardSettingsPanel otherwise (§3.4: "the panel's mode when no
 * widget is selected").
 *
 * The draft + undo history live in useDashboardDraft; the geometry and
 * gestures live in DashboardGridEditor. Preview re-fetches are debounced
 * 400ms IN PLACE on the grid (§3.4): config edits re-fetch the edited
 * widget only; the whole board re-fetches on filter changes. Ctrl/Cmd+S
 * saves and Ctrl/Cmd+Z / Shift+Z drive the history from anywhere in
 * edit mode.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import { fetchWidgetData, type WidgetFetchRequest } from '@/lib/dashboardCharts'
import { composeWidgetQuery, selectionFromQuery, type FilterSelection } from '@/lib/dashboardFilters'
import { useDashboardDraft } from '@/composables/useDashboardDraft'
import { installKeyRegistry, registerKey } from '@/components/ui/keys'
import type { DashboardDoc, WidgetDataResult } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import DashboardGridEditor from './DashboardGridEditor.vue'
import DashboardFilterBar from './DashboardFilterBar.vue'
import WidgetConfigPanel from './WidgetConfigPanel.vue'
import DashboardSettingsPanel from './DashboardSettingsPanel.vue'
import WidgetPalette from './WidgetPalette.vue'

const props = defineProps<{
  project: string
  doc: DashboardDoc
  dashboardId?: string
}>()
const emit = defineEmits<{ save: [doc: DashboardDoc]; cancel: [] }>()

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

// ── the draft (§3.3/§3.4): ONE composable home, v2 from the first frame ──
const d = useDashboardDraft(props.doc)
const { draft, dirty, checkpoint, undo, redo, normalized, announcement } = d

const results = ref(new Map<string, WidgetDataResult>())
const savingHint = ref('')
const selectedId = ref<string | null>(null)
const grid = ref<InstanceType<typeof DashboardGridEditor> | null>(null)

const selected = computed(() => draft.value.widgets.find((w) => w.id === selectedId.value) ?? null)
const canMaintain = computed(() => store.canMaintain(props.project))
const isProjectDefault = computed(() =>
  Boolean(props.dashboardId) && store.projects[props.project]?.projectDefault === props.dashboardId,
)

// the edit-mode filter bar (§4.1): the ad-hoc popover offers Pin to
// dashboard, which promotes the RSQL into the draft's pinned filters
const editSelection = ref<FilterSelection>(selectionFromQuery(route.query as Record<string, unknown>, draft.value))
function onEditFilterChanged(sel: FilterSelection) {
  editSelection.value = sel
  schedulePreviewAll()
}
function pinToDashboard(rsql: string) {
  checkpoint()
  if (!draft.value.filters) draft.value.filters = {}
  const cur = (draft.value.filters.pinned ?? '').trim()
  draft.value.filters.pinned = cur ? `${cur};${rsql}` : rsql
  toast.success('Filter pinned to the dashboard')
}

// ── preview: debounced 400ms in place (§3.4) ───────────────────────────

const PREVIEW_DEBOUNCE = 400
let previewTimer: ReturnType<typeof setTimeout> | undefined

/** the filter selection the preview composes (the URL drives it) */
function currentSelection(): FilterSelection {
  return selectionFromQuery(route.query as Record<string, unknown>, draft.value)
}

async function previewWidget(id: string) {
  const w = draft.value.widgets.find((x) => x.id === id)
  if (!w) return
  const sel = currentSelection()
  try {
    const [out] = await fetchWidgetData(props.project, [
      { ref: w.id, type: w.type, query: composeWidgetQuery(w, draft.value, sel) },
    ])
    if (out) {
      results.value = new Map(results.value).set(out.ref, out)
    }
  } catch (err) {
    savingHint.value = `preview refused: ${(err as Error).message}`
    return
  }
  savingHint.value = ''
}

/** the whole-board preview (mount, filter changes, manual refresh) */
async function previewAll() {
  const widgets = draft.value.widgets
  if (!widgets.length) return
  savingHint.value = ''
  const sel = currentSelection()
  const queries: WidgetFetchRequest[] = widgets.map((w) => ({
    ref: w.id,
    type: w.type,
    query: composeWidgetQuery(w, draft.value, sel),
  }))
  try {
    const out = new Map<string, WidgetDataResult>()
    for (let i = 0; i < queries.length; i += 16) {
      const part = await fetchWidgetData(props.project, queries.slice(i, i + 16))
      for (const r of part) out.set(r.ref, r)
    }
    results.value = out
  } catch (err) {
    savingHint.value = `preview refused: ${(err as Error).message}`
  }
}

function schedulePreviewAll() {
  clearTimeout(previewTimer)
  previewTimer = setTimeout(() => void previewAll(), PREVIEW_DEBOUNCE)
}

function schedulePreviewWidget(id: string) {
  clearTimeout(previewTimer)
  previewTimer = setTimeout(() => void previewWidget(id), PREVIEW_DEBOUNCE)
}

onMounted(() => void previewAll())
onBeforeUnmount(() => clearTimeout(previewTimer))

// ── the panel wiring: config (selected) ⇄ settings (no selection) ──────

function openConfig(id: string | null) {
  selectedId.value = id
}
function onConfigChange() {
  if (selectedId.value) schedulePreviewWidget(selectedId.value)
}
function onGridChange() {
  if (selectedId.value && !draft.value.widgets.some((w) => w.id === selectedId.value)) {
    selectedId.value = null
  }
}

// the settings-panel actions (through the store)
async function setProjectDefault() {
  if (!props.dashboardId) return
  try {
    await store.setProjectDefault(props.project, props.dashboardId)
    toast.success('Set as the project default')
  } catch (err) {
    toast.error(`Not set: ${(err as Error).message}`)
  }
}
async function deleteDashboard() {
  if (!props.dashboardId) return
  try {
    await store.remove(props.project, props.dashboardId)
    toast.success('Dashboard deleted')
    void router.push({ name: 'dashboards', params: projectParams(props.project) })
  } catch (err) {
    toast.error(`Not deleted: ${(err as Error).message}`)
  }
}

// ── save (§3.3: Ctrl/Cmd+S) + the global undo/redo keys ────────────────

function save(): DashboardDoc {
  const out = normalized()
  emit('save', out)
  return out
}

/** a save 400 highlights the named widget (§3.4: the hint copy is gone;
 *  the named widget and field surface inline) */
function selectWidgetFromError(message: string) {
  const m = /widget (\S+?):/.exec(message) ?? /widget (\S+)/.exec(message)
  if (m) selectedId.value = m[1]
}

// S6b (L15, the one key owner): the builder's Ctrl+S / Ctrl+Z / Ctrl+Shift+Z
// ride the registry as SURFACE bindings — modifier combos are never
// field-suppressed (the draft's Ctrl+Z / Ctrl+S work while typing too,
// the review's should-fix 8 preserved by the registry's own law)
installKeyRegistry()
const unregisterKeys = [
  registerKey({
    id: 'board-builder:save',
    key: 's',
    mod: true,
    scope: 'surface',
    label: 'Save the dashboard',
    run: () => save(),
  }),
  registerKey({
    id: 'board-builder:undo',
    key: 'z',
    mod: true,
    scope: 'surface',
    label: 'Undo the last edit',
    run: (ev) => {
      if (ev.shiftKey) redo()
      else undo()
    },
  }),
]
onBeforeUnmount(() => unregisterKeys.forEach((off) => off()))

defineExpose({ dirty, save, normalized, selectWidgetFromError })
</script>

<template>
  <div
    class="builder"
    data-testid="dashboard-builder"
  >
    <!-- the sticky edit bar (§3.4): replaces the tab strip's right
         cluster while in board-edit -->
    <div
      class="editbar"
      data-testid="builder-editbar"
    >
      <span class="eb-name">
        Editing
        <strong>{{ draft.name || doc.name }}</strong>
      </span>
      <span
        v-if="dirty"
        class="eb-dirty"
        data-testid="builder-dirty"
        role="status"
      >● Unsaved changes</span>
      <WidgetPalette @add="grid?.addWidget($event)" />
      <button
        class="ghost tor-hit"
        type="button"
        :class="{ active: !selectedId }"
        data-testid="builder-settings"
        @click="selectedId = null"
      >
        <TorIcon
          name="settings"
          :size="14"
        />
        Dashboard settings
      </button>
      <span class="spacer" />
      <span
        v-if="d.canUndo.value || d.canRedo.value"
        class="eb-hint"
      >Ctrl+Z undo · Shift+Z redo</span>
      <button
        class="ghost tor-hit"
        type="button"
        data-testid="builder-preview"
        title="Re-fetch every widget"
        @click="previewAll"
      >
        Refresh data
      </button>
      <button
        class="ghost tor-hit"
        type="button"
        @click="emit('cancel')"
      >
        Cancel
      </button>
      <button
        class="primary tor-hit"
        type="button"
        data-testid="builder-save"
        title="Ctrl+S"
        @click="save"
      >
        Save
      </button>
    </div>
    <p
      v-if="savingHint"
      class="hint"
      role="status"
    >
      {{ savingHint }}
    </p>
    <!-- the live region rides the grid editor (§3.3) -->
    <span
      class="sr-hide"
      aria-live="polite"
    >{{ announcement?.text }}</span>

    <!-- the edit-mode filter bar (§4.1): bound to the DRAFT, pin-capable -->
    <DashboardFilterBar
      :project="project"
      :doc="draft"
      editable
      @changed="onEditFilterChanged"
      @pin="pinToDashboard"
    />

    <div class="editor-layout">
      <DashboardGridEditor
        ref="grid"
        :project="project"
        :draft="d"
        :results="results"
        @select="openConfig"
        @change="onGridChange"
        @save="save"
      />

      <aside class="panel">
        <WidgetConfigPanel
          v-if="selected"
          v-model="selected"
          :pinned-filters="draft.filters?.pinned"
          :quick-vars="draft.filters?.vars"
          @change="onConfigChange"
        />
        <DashboardSettingsPanel
          v-else
          v-model="draft"
          :scope="(store.board(project, dashboardId ?? '')?.scope ?? 'personal')"
          :can-maintain="canMaintain"
          :is-project-default="isProjectDefault"
          @set-default="setProjectDefault"
          @delete="deleteDashboard"
          @change="schedulePreviewAll"
        />
      </aside>
    </div>
  </div>
</template>

<style scoped>
.builder {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
/* the sticky edit bar (§3.4) */
.editbar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
}
.eb-name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 260px;
}
.eb-name strong {
  color: var(--color-text-primary);
  font-weight: 600;
}
.eb-dirty {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 22px;
  padding: 0 9px;
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}
.eb-hint {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.spacer {
  flex: 1;
}
.hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.sr-hide {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
}
.editor-layout {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: var(--tor-space-4);
  align-items: start;
}
.panel {
  position: sticky;
  top: 64px;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  max-height: calc(100vh - 140px);
  overflow: auto;
}
.primary,
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 14px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.primary:hover {
  background: var(--color-intent-primary-bg-hover);
}
.ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover,
.ghost:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost.active {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* under a finger the bar's verbs wear the band (openspec fix-touch-floors-rest,
   lot 4) and its wrapped lines stand 14 apart: each band reaches 7 px past
   its line, so one line's band ends where the next line's begins and no
   verb's paint answers to its neighbour */
@media (pointer: coarse) {
  .editbar {
    row-gap: 14px;
  }
}
/* the tier line (Block 0 R1, lib/viewport.ts) — was 980px */
@media (max-width: 1023px) {
  .editor-layout {
    grid-template-columns: 1fr;
  }
  .panel {
    position: static;
    max-height: none;
  }
}
</style>
