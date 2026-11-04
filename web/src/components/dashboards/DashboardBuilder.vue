<script setup lang="ts">
/**
 * DashboardBuilder (M5): the grid builder — grid-layout-plus (the
 * maintained Vue 3 continuation of the spec-named vue-grid-layout; the
 * original's Vue 3 line is a 4-year-old beta — substitution noted in the
 * milestone report). 12 columns, drag + resize; the widget palette adds
 * any of the 6 aggregate types; per-widget guided config (title, source,
 * RSQL filter, groupBy/metric, window) in an inline panel; Save = the
 * whole-document PUT the API stores (the Grafana model).
 */
import { computed, ref } from 'vue'
import { GridLayout, GridItem } from 'grid-layout-plus'
import { NSelect } from 'naive-ui'
import {
  KPI_METRICS,
  WIDGET_TYPES,
  fetchWidgetData,
  type WidgetFetchRequest,
} from '@/lib/dashboardCharts'
import WidgetRenderer from './WidgetRenderer.vue'
import type { DashboardDoc, Widget, WidgetDataResult, WidgetType } from '@/api/types'

const props = defineProps<{ project: string; doc: DashboardDoc }>()
const emit = defineEmits<{ save: [doc: DashboardDoc]; cancel: [] }>()

/** the working copy — edits never touch the stored doc until Save */
const draft = ref<DashboardDoc>(JSON.parse(JSON.stringify(props.doc)))
const selectedId = ref<string | null>(null)
const savingHint = ref('')
const results = ref(new Map<string, WidgetDataResult>())

const selected = computed(() => draft.value.widgets.find((w) => w.id === selectedId.value) ?? null)

const layout = computed({
  get: () =>
    draft.value.widgets.map((w) => ({
      i: w.id,
      x: w.gridPos.x,
      y: w.gridPos.y,
      w: w.gridPos.w,
      h: w.gridPos.h,
    })),
  set(next: { i: string; x: number; y: number; w: number; h: number }[]) {
    for (const item of next) {
      const w = draft.value.widgets.find((x) => x.id === item.i)
      if (w) w.gridPos = { x: item.x, y: item.y, w: item.w, h: item.h }
    }
  },
})

let seq = 0
function addWidget(type: WidgetType) {
  const id = `w${Date.now().toString(36)}${(seq++).toString(36)}`
  const maxRow = Math.max(0, ...draft.value.widgets.map((w) => w.gridPos.y + w.gridPos.h))
  const defaults: Record<WidgetType, Partial<Widget>> = {
    kpi: { query: { source: 'runs', metric: 'pass_rate' } },
    'verdict-trend': { query: { source: 'runs', window: { limit: 30 } } },
    'verdict-pie': { query: { source: 'runs' } },
    'counts-bar': { query: { source: 'runs', groupBy: 'verdict' } },
    'metric-line': { query: { source: 'metrics' } },
    'quality-stack': { query: { source: 'runs', window: { limit: 60 } } },
  }
  draft.value.widgets.push({
    id,
    type,
    title: WIDGET_TYPES.find((t) => t.type === type)?.label ?? type,
    gridPos: { x: 0, y: maxRow, w: type === 'kpi' ? 3 : 6, h: type === 'kpi' ? 2 : 4 },
    query: { source: 'runs', ...defaults[type].query } as Widget['query'],
  })
  selectedId.value = id
}

function removeWidget(id: string) {
  draft.value.widgets = draft.value.widgets.filter((w) => w.id !== id)
  if (selectedId.value === id) selectedId.value = null
}

/** preview the CURRENT draft widgets (config edits reflect immediately) */
async function preview() {
  const widgets = draft.value.widgets
  if (!widgets.length) return
  savingHint.value = 'previewing…'
  try {
    const queries: WidgetFetchRequest[] = widgets.map((w) => ({ ref: w.id, type: w.type, query: w.query }))
    const out = new Map<string, WidgetDataResult>()
    for (let i = 0; i < queries.length; i += 16) {
      const part = await fetchWidgetData(props.project, queries.slice(i, i + 16))
      for (const r of part) out.set(r.ref, r)
    }
    results.value = out
  } catch (err) {
    savingHint.value = `preview refused: ${(err as Error).message}`
    return
  }
  savingHint.value = ''
}

function save() {
  // normalize: trim titles, drop empties (the server re-validates the doc)
  draft.value.name = draft.value.name.trim()
  for (const w of draft.value.widgets) {
    w.title = (w.title ?? '').trim()
    w.query.filters = (w.query.filters ?? '').trim() || undefined
    w.query.groupBy = (w.query.groupBy ?? '').trim() || undefined
  }
  emit('save', JSON.parse(JSON.stringify(draft.value)))
}
</script>

<template>
  <div class="builder">
    <!-- the toolbar: name + palette + preview + save -->
    <div class="toolbar">
      <input
        v-model="draft.name"
        class="name-input"
        type="text"
        maxlength="80"
        aria-label="Dashboard name"
        data-testid="builder-name"
      >
      <div class="palette">
        <button
          v-for="t in WIDGET_TYPES"
          :key="t.type"
          class="pal-btn"
          type="button"
          :title="t.hint"
          :data-testid="`palette-${t.type}`"
          @click="addWidget(t.type)"
        >
          + {{ t.label }}
        </button>
      </div>
      <span class="spacer" />
      <button
        class="ghost"
        type="button"
        data-testid="builder-preview"
        @click="preview"
      >
        Preview data
      </button>
      <button
        class="ghost"
        type="button"
        @click="emit('cancel')"
      >
        Cancel
      </button>
      <button
        class="primary"
        type="button"
        data-testid="builder-save"
        @click="save"
      >
        Save
      </button>
    </div>
    <p
      v-if="savingHint"
      class="hint"
    >
      {{ savingHint }}
    </p>

    <div class="editor-layout">
      <!-- the grid -->
      <div class="gridwrap">
        <GridLayout
          v-model:layout="layout"
          :col-num="12"
          :row-height="72"
          :margin="[12, 12]"
          :is-draggable="true"
          :is-resizable="true"
          :vertical-compact="true"
          :use-css-transforms="true"
        >
          <GridItem
            v-for="item in layout"
            :key="item.i"
            :x="item.x"
            :y="item.y"
            :w="item.w"
            :h="item.h"
            :i="item.i"
            :class="{ selected: item.i === selectedId }"
            drag-allow-from=".wtitle, .drag-handle"
            @click="selectedId = item.i"
          >
            <WidgetRenderer
              :widget="draft.widgets.find(w => w.id === item.i)!"
              :result="results.get(item.i)"
            />
            <button
              class="rm"
              type="button"
              aria-label="Remove widget"
              :data-testid="`builder-rm-${item.i}`"
              @click.stop="removeWidget(item.i)"
            >
              ×
            </button>
            <span class="drag-handle">⋯</span>
          </GridItem>
        </GridLayout>
      </div>

      <!-- the config panel (per-widget guided config) -->
      <aside
        v-if="selected"
        class="config"
        data-testid="widget-config"
      >
        <h3>Widget</h3>
        <label class="f">
          <span>Title</span>
          <input
            v-model="selected.title"
            type="text"
            maxlength="80"
            data-testid="config-title"
          >
        </label>
        <label class="f">
          <span>Type</span>
          <code class="tor-mono">{{ selected.type }}</code>
        </label>
        <label class="f">
          <span>Filter (RSQL over the testRun grammar)</span>
          <input
            v-model="selected.query.filters"
            class="tor-mono"
            type="text"
            placeholder="verdict==failed"
            data-testid="config-filters"
          >
        </label>
        <label
          v-if="selected.type === 'counts-bar'"
          class="f"
        >
          <span>Group by (registry key, or label.&lt;kind&gt; for results)</span>
          <input
            v-model="selected.query.groupBy"
            class="tor-mono"
            type="text"
            placeholder="verdict | label.platform"
            data-testid="config-groupby"
          >
        </label>
        <label class="f">
          <span>Source</span>
          <NSelect
            :value="selected.query.source"
            :options="[
              { label: 'runs', value: 'runs' },
              { label: 'results', value: 'results', disabled: selected.type !== 'counts-bar' },
              { label: 'metrics', value: 'metrics', disabled: selected.type !== 'metric-line' },
            ]"
            size="small"
            data-testid="config-source"
            @update:value="(v: string) => selected && (selected.query.source = v as Widget['query']['source'])"
          />
        </label>
        <label
          v-if="selected.type === 'metric-line' || selected.type === 'kpi'"
          class="f"
        >
          <span>{{ selected.type === 'kpi' ? 'Metric' : 'Metric series name' }}</span>
          <input
            v-if="selected.type === 'metric-line'"
            v-model="selected.query.metric"
            class="tor-mono"
            type="text"
            placeholder="duration_ms"
            data-testid="config-metric"
          >
          <NSelect
            v-else
            :value="selected.query.metric"
            :options="KPI_METRICS"
            size="small"
            data-testid="config-kpi"
            @update:value="(v: string) => selected && (selected.query.metric = v)"
          />
        </label>
        <label class="f">
          <span>Window — last N runs</span>
          <input
            :value="selected.query.window?.limit ?? ''"
            type="number"
            min="1"
            max="500"
            placeholder="30"
            data-testid="config-limit"
            @input="selected.query.window = { ...selected.query.window, limit: Number(($event.target as HTMLInputElement).value) || undefined }"
          >
        </label>
        <p class="cfg-hint">
          The server validates the whole document at save (types, grid,
          RSQL, source mapping); a bad piece answers 400 naming it.
        </p>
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
.toolbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.name-input {
  height: 30px;
  width: 220px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
}
.palette {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.pal-btn {
  height: 28px;
  padding: 0 10px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pal-btn:hover {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
}
.spacer {
  flex: 1;
}
.hint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.editor-layout {
  display: grid;
  grid-template-columns: 1fr 260px;
  gap: var(--tor-space-4);
  align-items: start;
}
.gridwrap {
  min-width: 0;
}
:deep(.vgl-item) {
  position: relative;
}
:deep(.vgl-item.selected) {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: var(--tor-radius-card);
}
.rm {
  position: absolute;
  top: 4px;
  right: 4px;
  z-index: 5;
  width: 20px;
  height: 20px;
  border: 0;
  border-radius: 50%;
  background: var(--color-control-bg);
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
  opacity: 0;
}
:deep(.vgl-item:hover .rm) {
  opacity: 1;
}
.rm:hover {
  color: var(--color-status-failed-text);
  background: var(--color-status-failed-bg-subtle, var(--color-control-bg));
}
.drag-handle {
  position: absolute;
  top: 2px;
  left: 4px;
  z-index: 5;
  color: var(--color-text-muted);
  cursor: grab;
  opacity: 0;
  font-size: 11px;
  letter-spacing: 1px;
}
:deep(.vgl-item:hover .drag-handle) {
  opacity: 0.7;
}
/* the config panel */
.config {
  position: sticky;
  top: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.config h3 {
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
.f input,
.src {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.cfg-hint {
  margin: 0;
  font-size: 11px;
  color: var(--color-text-muted);
  line-height: 1.5;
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
.primary:hover {
  background: var(--color-intent-primary-bg-hover);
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
@media (max-width: 980px) {
  .editor-layout {
    grid-template-columns: 1fr;
  }
  .config {
    position: static;
  }
}
</style>
