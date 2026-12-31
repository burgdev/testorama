<script setup lang="ts">
/**
 * DashboardSettingsPanel (add-dashboard-refactoring §3.4, slice C): the
 * edit-mode settings — the config area's mode when NO widget is
 * selected. Owns: name, visibility (scope §2.5), the dashboard filter
 * declarations (§4: pinned RSQL + quick-filter vars + the default time
 * range), the auto-refresh default (slice D reads it), the DEFAULT
 * GROUPING (improve-dashboards design 1: the board's own `groupBy`, set
 * through the same TorGroupLevels the viewers use), Set as project
 * default (maintainers), and Delete with an INLINE confirm row (never a
 * modal). The doc rides a defineModel: mutations hit the caller's draft
 * composable working copy.
 */
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { NSelect } from 'naive-ui'
import type { DashboardDoc, DashboardTimePreset } from '@/api/types'
import { MILESTONE_FILTER_KEY, MILESTONE_TOKEN_OPTIONS } from '@/lib/dashboardFilters'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorGroupLevels from '@/components/filter/TorGroupLevels.vue'

const doc = defineModel<DashboardDoc>({ required: true })
const route = useRoute()
const project = computed(() => (route.params.project as string) ?? '')

defineProps<{
  scope: 'project' | 'personal'
  canMaintain: boolean
  isProjectDefault: boolean
}>()
const emit = defineEmits<{ 'set-default': []; delete: []; change: [] }>()

// (visibility/scope is NOT a doc field: it rides the row PUT through
// the store's scope moves — the panel only SHOWS the current scope)

// ── the pinned filter (§4): TorFilter, the same surface viewers read ──
const pinned = computed({
  get: () => doc.value.filters?.pinned ?? '',
  set: (v: string) => {
    if (!doc.value.filters) doc.value.filters = {}
    doc.value.filters.pinned = v || undefined
    emit('change')
  },
})

// ── quick-filter vars (§4): ≤ 6 rows, each a facets key + label ───────
const vars = computed(() => doc.value.filters?.vars ?? [])
const MAX_VARS = 6
function addVar() {
  if (vars.value.length >= MAX_VARS) return
  if (!doc.value.filters) doc.value.filters = {}
  if (!doc.value.filters.vars) doc.value.filters.vars = []
  doc.value.filters.vars.push({ key: '', label: '' })
  emit('change')
}
function removeVar(i: number) {
  doc.value.filters?.vars?.splice(i, 1)
  emit('change')
}
function varChanged() {
  emit('change')
}

// ── the default time range (§4) ────────────────────────────────────────
const TIME_PRESETS: { value: string; label: string }[] = [
  { value: '', label: 'Each widget its own window' },
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d', label: 'Last 7 days' },
  { value: '30d', label: 'Last 30 days' },
  { value: '90d', label: 'Last 90 days' },
  { value: 'all', label: 'All time' },
]
const timePreset = computed({
  get: () => doc.value.filters?.time?.preset ?? '',
  set: (v: string) => {
    if (!doc.value.filters) doc.value.filters = {}
    if (v) doc.value.filters.time = { preset: v as DashboardTimePreset }
    else if (doc.value.filters.time?.from || doc.value.filters.time?.to) {
      // a custom range stays until its from/to are cleared
      const t = { ...doc.value.filters.time }
      delete t.preset
      doc.value.filters.time = t
    } else {
      delete doc.value.filters.time
    }
    emit('change')
  },
})

// ── the default grouping (improve-dashboards design 1) ─────────────────
const groupBy = computed({
  get: () => doc.value.groupBy ?? '',
  set: (v: string) => {
    doc.value.groupBy = v || undefined
    emit('change')
  },
})

// ── auto-refresh default (§5.1; slice D consumes) ──────────────────────
const REFRESH_OPTIONS = [
  { value: 0, label: 'Off' },
  { value: 30, label: 'Every 30 seconds' },
  { value: 60, label: 'Every minute' },
  { value: 300, label: 'Every 5 minutes' },
]
const refresh = computed({
  get: () => doc.value.refresh ?? 0,
  set: (v: number) => {
    doc.value.refresh = v || undefined
    emit('change')
  },
})

// ── delete: the INLINE confirm row (never a modal) ─────────────────────
const confirmDelete = ref(false)
function requestDelete() {
  confirmDelete.value = true
}
function doDelete() {
  confirmDelete.value = false
  emit('delete')
}
</script>

<template>
  <div
    class="settings"
    data-testid="dashboard-settings"
  >
    <h3 class="s-title">
      Dashboard settings
    </h3>

    <label class="f">
      <span>Name</span>
      <input
        v-model="doc.name"
        type="text"
        maxlength="80"
        data-testid="settings-name"
        @change="emit('change')"
      >
    </label>

    <div class="f">
      <span>Visibility</span>
      <p class="scope-line">
        <TorIcon
          :name="scope === 'project' ? 'users' : 'user'"
          :size="12"
        />
        {{ scope === 'project' ? 'Shared with the project' : 'Only you' }}
      </p>
      <p class="hint">
        {{
          scope === 'project'
            ? 'Everyone in the project sees this board. Maintainers curate it.'
            : 'A personal board. Publish it to the project from the board menu when it is ready.'
        }}
      </p>
    </div>

    <div class="f">
      <span>Pinned filter (every widget, viewers cannot remove it)</span>
      <TorFilter
        :filter="pinned"
        context="dashboard"
        layout="block"
        data-testid="settings-pinned"
        @update:filter="pinned = $event"
      />
    </div>

    <!-- THE DEFAULT GROUPING (improve-dashboards design 1): the author's
         grouping — the same level chips the viewers get; a viewer's own
         grouping (the URL) wins and Reset returns here -->
    <div
      class="f"
      data-testid="settings-grouping"
    >
      <span>Default grouping</span>
      <TorGroupLevels
        :model-value="groupBy"
        context="dashboard"
        :project="project"
        testid="settings-group-levels"
        :quick-chips="false"
        @update:model-value="groupBy = $event"
      />
      <p class="hint">
        The board opens grouped this way. A viewer's own grouping wins for them; Reset returns here.
      </p>
    </div>

    <div class="f">
      <span>Quick filters ({{ vars.length }} of {{ MAX_VARS }})</span>
      <p
        v-if="!vars.length"
        class="hint"
      >
        No quick filters. Viewers only see the pinned filter.
      </p>
      <div
        v-for="(v, i) in vars"
        :key="i"
        class="var-row"
      >
        <div class="var-key-cell">
          <input
            v-model="v.key"
            class="tor-mono"
            type="text"
            maxlength="128"
            placeholder="key, e.g. label.platform"
            :aria-label="`Quick filter ${i + 1} key`"
            :data-testid="`settings-var-key-${i}`"
            @change="varChanged"
          >
          <!-- the milestone key serves the relative-token menu (§4):
               @current/@previous, resolved server-side at apply time -->
          <p
            v-if="v.key === MILESTONE_FILTER_KEY"
            class="var-key-hint"
            data-testid="settings-var-milestone-hint"
          >
            Serves the {{ MILESTONE_TOKEN_OPTIONS.map((t) => t.value).join(' / ') }}
            tokens (re-resolved every load, so the board re-targets as
            milestones roll); names and aliases work in the builders.
          </p>
        </div>
        <input
          v-model="v.label"
          type="text"
          maxlength="80"
          placeholder="Label"
          :aria-label="`Quick filter ${i + 1} label`"
          :data-testid="`settings-var-label-${i}`"
          @change="varChanged"
        >
        <input
          v-model="v.default"
          type="text"
          maxlength="256"
          placeholder="Default value"
          :aria-label="`Quick filter ${i + 1} default`"
          :data-testid="`settings-var-default-${i}`"
          @change="varChanged"
        >
        <label class="multi tor-hit">
          <input
            v-model="v.multi"
            type="checkbox"
            :data-testid="`settings-var-multi-${i}`"
            @change="varChanged"
          >
          multi
        </label>
        <button
          class="rm tor-hit"
          type="button"
          :aria-label="`Remove quick filter ${i + 1}`"
          :data-testid="`settings-var-rm-${i}`"
          @click="removeVar(i)"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </div>
      <button
        v-if="vars.length < MAX_VARS"
        class="add-var tor-hit"
        type="button"
        data-testid="settings-var-add"
        @click="addVar"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Add quick filter
      </button>
    </div>

    <label class="f">
      <span>Default time range</span>
      <NSelect
        :value="timePreset"
        :options="TIME_PRESETS"
        size="small"
        :menu-props="{ class: 'tor-dashset-menu' }"
        data-testid="settings-time"
        @update:value="(v: string) => timePreset = v"
      />
    </label>

    <label class="f">
      <span>Auto-refresh</span>
      <NSelect
        :value="refresh"
        :options="REFRESH_OPTIONS"
        size="small"
        :menu-props="{ class: 'tor-dashset-menu' }"
        data-testid="settings-refresh"
        @update:value="(v: number) => refresh = v"
      />
    </label>

    <div class="f">
      <span>Project default</span>
      <button
        class="ghost tor-hit"
        type="button"
        :disabled="!canMaintain || isProjectDefault"
        :title="canMaintain ? undefined : 'Maintainers set the project default'"
        data-testid="settings-set-default"
        @click="emit('set-default')"
      >
        {{ isProjectDefault ? 'This is the project default' : 'Set as project default' }}
      </button>
    </div>

    <div class="f danger-zone">
      <span>Delete this dashboard</span>
      <!-- the INLINE confirm row (never a modal) -->
      <div
        v-if="!confirmDelete"
        class="row"
      >
        <button
          class="ghost danger tor-hit"
          type="button"
          data-testid="settings-delete"
          @click="requestDelete"
        >
          <TorIcon
            name="trash"
            :size="14"
          />
          Delete
        </button>
      </div>
      <div
        v-else
        class="row confirm"
        data-testid="settings-delete-confirm"
      >
        <span>Delete "{{ doc.name }}" for good?</span>
        <button
          class="ghost tor-hit"
          type="button"
          data-testid="settings-delete-cancel"
          @click="confirmDelete = false"
        >
          Keep
        </button>
        <button
          class="primary danger tor-hit"
          type="button"
          data-testid="settings-delete-go"
          @click="doDelete"
        >
          Delete for good
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.s-title {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.f {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.f > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.f input {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.scope-line {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.hint {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.var-row {
  display: grid;
  grid-template-columns: 1fr 80px 90px auto auto;
  gap: 4px;
  align-items: center;
}
.var-key-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.var-key-hint {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.multi {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.rm {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.rm:hover,
.rm:focus-visible {
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.add-var {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  align-self: flex-start;
  height: 26px;
  padding: 0 10px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.add-var:hover,
.add-var:focus-visible {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
}
.ghost,
.primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover:not(:disabled),
.ghost:focus-visible:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost:disabled {
  opacity: 0.55;
  cursor: default;
}
.primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.danger-zone {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
}
.ghost.danger {
  color: var(--color-status-failed-text);
  border-color: var(--color-border-default);
}
.ghost.danger:hover,
.ghost.danger:focus-visible {
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.row.confirm {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 6px 8px;
  border: 1px solid var(--color-status-failed-border, var(--color-border-default));
  border-radius: var(--tor-radius-control);
  background: var(--color-status-failed-bg-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
.primary.danger {
  border-color: var(--color-status-failed-border, var(--color-border-default));
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}

/* ── a quick filter in the 300 px panel (openspec fix-reader-visible-defects,
   R13) ──────────────────────────────────────────────────────────────────
   From 1024 up, where the panel stands 300 px beside the board, one line
   cannot hold the key, the label, the default, the multi box and the cross:
   the key takes its own line, for every pointer. Under it the cross's column
   is its box: 22 with a mouse, the floor's 44 under a finger (below) */
@media (min-width: 1024px) {
  .var-row {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto auto;
    row-gap: var(--tor-space-2);
  }
  .var-key-cell {
    grid-column: 1 / -1;
  }
  /* two lines a filter: the next one stands further off than a key's own 8 */
  .var-row + .var-row {
    margin-top: var(--tor-space-2);
  }
}

/* ── under a finger (openspec fix-touch-floors-rest, lot 4) ──────────────
   The verbs wear the band (`tor-hit` in the markup); the cross, an icon
   beside the multi box, stands 44 WIDE by its box and keeps its height; Add
   quick filter's band reaches 9 px past its line, so it gets the room over
   the last quick-filter row. The layout follows the width (above), the floor
   the pointer */
@media (pointer: coarse) {
  .rm {
    width: 44px;
  }
  .add-var {
    margin-top: 6px;
  }
}
</style>

<style>
/* the panel's selects' menus under a finger (openspec fix-touch-floors-rest,
   lot 4): Naive's option rows stand 34 and carry no role, so no floor's
   selector and no sweep reach them; they take the box floor here, as the
   new popover's start-from select and the shell's switchers do. UNSCOPED:
   the menu portals to body, outside this panel's subtree */
@media (pointer: coarse) {
  .tor-dashset-menu .n-base-select-option {
    min-height: 44px;
  }
}
</style>
