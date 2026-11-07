<script setup lang="ts">
/**
 * DashboardBuilder (M5): the grid builder — grid-layout-plus (the
 * maintained Vue 3 continuation of the spec-named vue-grid-layout; the
 * original's Vue 3 line is a 4-year-old beta — substitution noted in the
 * milestone report). 12 columns, drag + resize; the widget palette adds
 * any of the 6 aggregate types; per-widget guided config (title, source,
 * RSQL filter, groupBy/metric, window) in an inline panel; Save = the
 * whole-document PUT the API stores (the Grafana model).
 *
 * add-dashboard-refactoring §3.2/§3.3 (slice A, current 12-col grid):
 * edit mode is VISIBLE — the snap lattice paints behind the items
 * (--tor-grid-* tokens), every widget carries an always-on 32px edit bar
 * (grip + title + Configure/Duplicate/Remove; the bar is the drag
 * handle), resize grips are visible (right/bottom edge strips + a corner
 * grip, through grid-layout-plus resizeOption — the spike verified the
 * prop spreads AFTER the built-in edges, so our edge config wins), and
 * the drag/resize placeholder reads as a drop target with a live size
 * badge (8 × 5).
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { GridLayout, GridItem } from 'grid-layout-plus'
import { NSelect } from 'naive-ui'
import {
  KPI_METRICS,
  WIDGET_TYPES,
  fetchWidgetData,
  type WidgetFetchRequest,
} from '@/lib/dashboardCharts'
import TorIcon from '@/components/TorIcon.vue'
import WidgetRenderer from './WidgetRenderer.vue'
import type { DashboardDoc, Widget, WidgetDataResult, WidgetType } from '@/api/types'

const props = defineProps<{ project: string; doc: DashboardDoc }>()
const emit = defineEmits<{ save: [doc: DashboardDoc]; cancel: [] }>()

/** the working copy — edits never touch the stored doc until Save.
 *  dirty (exposed for the board-edit ROUTE guard, §2.1): the draft
 *  diverges from the stored doc; JSON compare catches every mutation
 *  (grid moves, config v-models, the name) without per-field wiring */
const draft = ref<DashboardDoc>(JSON.parse(JSON.stringify(props.doc)))
const original = JSON.stringify(props.doc)
const dirty = computed(() => JSON.stringify(draft.value) !== original)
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

function duplicateWidget(id: string) {
  const src = draft.value.widgets.find((w) => w.id === id)
  if (!src) return
  const nid = `w${Date.now().toString(36)}${(seq++).toString(36)}`
  const maxRow = Math.max(0, ...draft.value.widgets.map((w) => w.gridPos.y + w.gridPos.h))
  draft.value.widgets.push({
    ...JSON.parse(JSON.stringify(src)),
    id: nid,
    title: `${src.title || src.type} copy`,
    gridPos: { ...src.gridPos, y: maxRow },
  })
  selectedId.value = nid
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

function save(): DashboardDoc {
  // normalize: trim titles, drop empties (the server re-validates the doc)
  draft.value.name = draft.value.name.trim()
  for (const w of draft.value.widgets) {
    w.title = (w.title ?? '').trim()
    w.query.filters = (w.query.filters ?? '').trim() || undefined
    w.query.groupBy = (w.query.groupBy ?? '').trim() || undefined
  }
  const out = JSON.parse(JSON.stringify(draft.value)) as DashboardDoc
  emit('save', out)
  return out
}

// ── the visible grid (§3.2): lattice geometry from the live width ─────────

const COLS = 12
const ROW_H = 72
const GAP = 12

const wrapEl = ref<HTMLElement | null>(null)
const wrapWidth = ref(0)
let ro: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !wrapEl.value) return
  ro = new ResizeObserver((entries) => {
    for (const e of entries) wrapWidth.value = e.contentRect.width
  })
  ro.observe(wrapEl.value)
})
onBeforeUnmount(() => ro?.disconnect())

/** one column's width at the measured container width (glp's own math:
 *  total minus inter-column margins, split by column count) */
const colW = computed(() => (wrapWidth.value > 0 ? (wrapWidth.value - (COLS - 1) * GAP) / COLS : 0))

/** lattice CSS vars (the repeating gradients consume them) + the 6
 *  spare rows below the last widget, so there is always room to drop */
const latticeStyle = computed(() => {
  const maxRow = Math.max(0, ...draft.value.widgets.map((w) => w.gridPos.y + w.gridPos.h))
  return {
    '--col-w': `${colW.value > 0 ? colW.value : 0}px`,
    '--row-h': `${ROW_H}px`,
    '--gap': `${GAP}px`,
    'min-height': `${(maxRow + 6) * (ROW_H + GAP)}px`,
  } as Record<string, string>
})

// ── gestures: the size badge (§3.3) ────────────────────────────────────────

/** live snap geometry during a drag or resize (grid units); null = idle */
const gesture = ref<{ x: number; y: number; w: number; h: number } | null>(null)

function onItemMove(i: string, x: number, y: number) {
  const it = draft.value.widgets.find((w) => w.id === i)
  if (it) gesture.value = { x, y, w: it.gridPos.w, h: it.gridPos.h }
}
function onItemResize(i: string, h: number, w: number) {
  const it = draft.value.widgets.find((w2) => w2.id === i)
  if (it) gesture.value = { x: it.gridPos.x, y: it.gridPos.y, w, h }
}
function clearGesture() {
  gesture.value = null
}

/** the badge overlays the placeholder's frame (same math glp positions
 *  items with — colW from the measured container, not a guess) */
const badgeStyle = computed(() => {
  const g = gesture.value
  if (!g || colW.value <= 0) return null
  const left = g.x * (colW.value + GAP)
  const top = g.y * (ROW_H + GAP)
  const width = g.w * colW.value + (g.w - 1) * GAP
  const height = g.h * ROW_H + (g.h - 1) * GAP
  return { left: `${left}px`, top: `${top}px`, width: `${width}px`, height: `${height}px` }
})

/** edge config through resizeOption (the §3.3 spike: the prop spreads
 *  AFTER grid-layout-plus's built-in edges, so this wins). The corner
 *  element carries BOTH classes — dragging it activates both edges. */
const RESIZE_EDGES = {
  edges: { right: '.tor-rz-r', bottom: '.tor-rz-b' },
} as const

// the board-edit route's leave guard reads the live draft state
// (unsaved changes → the inline confirm bar, never window.confirm); the
// guard's Save button calls the SAME normalized save the toolbar runs
// (save() emits 'save' AND returns the normalized doc)
defineExpose({ dirty, save })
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
      <!-- the grid: the snap lattice is VISIBLE in edit mode (§3.2) -->
      <div
        ref="wrapEl"
        class="gridwrap editing"
        data-testid="builder-grid"
        :style="latticeStyle"
      >
        <GridLayout
          v-model:layout="layout"
          :col-num="COLS"
          :row-height="ROW_H"
          :margin="[GAP, GAP]"
          :is-draggable="true"
          :is-resizable="true"
          :vertical-compact="true"
          :use-css-transforms="true"
          @layout-updated="clearGesture"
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
            :aria-selected="item.i === selectedId ? 'true' : 'false'"
            drag-allow-from=".edit-bar"
            :resize-option="RESIZE_EDGES"
            @click="selectedId = item.i"
            @move="onItemMove"
            @moved="clearGesture"
            @resize="onItemResize"
            @resized="clearGesture"
          >
            <!-- the always-on edit bar (§3.3): the drag handle IS the
                 chrome — grip, title, and the per-widget actions -->
            <div class="edit-bar">
              <span
                class="grip"
                aria-hidden="true"
              ><TorIcon
                name="grip"
                :size="16"
              /></span>
              <span class="edit-title">{{ draft.widgets.find(w => w.id === item.i)?.title || item.i }}</span>
              <span class="edit-actions">
                <button
                  class="ebtn"
                  type="button"
                  title="Configure"
                  :aria-label="`Configure ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                  :data-testid="`builder-config-${item.i}`"
                  @click.stop="selectedId = item.i"
                >
                  <TorIcon
                    name="settings"
                    :size="14"
                  />
                </button>
                <button
                  class="ebtn"
                  type="button"
                  title="Duplicate"
                  :aria-label="`Duplicate ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                  :data-testid="`builder-duplicate-${item.i}`"
                  @click.stop="duplicateWidget(item.i)"
                >
                  <TorIcon
                    name="copy"
                    :size="14"
                  />
                </button>
                <button
                  class="ebtn danger"
                  type="button"
                  title="Remove"
                  :aria-label="`Remove ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                  :data-testid="`builder-rm-${item.i}`"
                  @click.stop="removeWidget(item.i)"
                >
                  <TorIcon
                    name="trash"
                    :size="14"
                  />
                </button>
              </span>
            </div>
            <div class="edit-body">
              <WidgetRenderer
                :widget="draft.widgets.find(w => w.id === item.i)!"
                :result="results.get(item.i)"
              />
            </div>
            <!-- the visible resize grips: corner (both classes = both
                 edges) + right/bottom edge strips -->
            <span class="tor-rz-e tor-rz-r" />
            <span class="tor-rz-e tor-rz-b" />
            <span class="tor-rz-c tor-rz-r tor-rz-b" />
          </GridItem>
        </GridLayout>
        <p
          v-if="!draft.widgets.length"
          class="empty-hint"
        >
          The grid is open: add a widget from the palette above.
        </p>
        <!-- the live size badge rides the placeholder's frame -->
        <div
          v-if="badgeStyle"
          class="size-badge tor-mono"
          :style="badgeStyle"
          data-testid="builder-size-badge"
        >
          <span>{{ gesture?.w }} × {{ gesture?.h }}</span>
        </div>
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
          <span>Window: last N runs</span>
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
.name-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.pal-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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

/* ── the visible lattice (§3.2) — lanes behind the items, fading in ───── */
.gridwrap {
  position: relative;
  min-width: 0;
  border-radius: var(--tor-radius-pane);
}
.gridwrap.editing {
  outline: 1px dashed var(--color-border-default);
  outline-offset: 6px;
  /* glp's gesture vars: the moving item reads at 0.92 with a lift */
  --vgl-item-dragging-opacity: 0.92;
  --vgl-item-resizing-opacity: 0.92;
  --vgl-item-dragging-z-index: 30;
  --vgl-item-resizing-z-index: 30;
}
.gridwrap.editing::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    repeating-linear-gradient(to right,
      var(--tor-grid-lane) 0 var(--col-w),
      transparent var(--col-w) calc(var(--col-w) + var(--gap))),
    repeating-linear-gradient(to bottom,
      transparent 0 var(--row-h),
      var(--tor-grid-line) var(--row-h) calc(var(--row-h) + 1px),
      transparent calc(var(--row-h) + 1px) calc(var(--row-h) + var(--gap)));
  border-radius: var(--tor-radius-pane);
  opacity: 1;
  transition: opacity var(--tor-motion-base) var(--tor-ease-out);
  z-index: 0;
}
/* the board visibly "unlocks": entering edit fades the lattice IN — the
 * pre-edit frame starts transparent via the same transition */
@starting-style {
  .gridwrap.editing::before {
    opacity: 0;
  }
}

:deep(.vgl-item) {
  position: relative;
}
/* neighbors reflow with a transform transition (200ms ease-out);
 * the gesturing item must NOT transition (it follows the pointer) */
:deep(.vgl-item:not(.vgl-item--dragging):not(.vgl-item--resizing)) {
  transition: transform var(--tor-motion-base) var(--tor-ease-out);
}
:deep(.vgl-item--dragging),
:deep(.vgl-item--resizing) {
  box-shadow: var(--tor-shadow-overlay);
}
:deep(.vgl-item.selected) {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
  border-radius: var(--tor-radius-card);
  z-index: 10;
}

/* the built-in corner resizer is replaced by the visible grips below */
:deep(.vgl-item__resizer) {
  display: none;
}

/* ── the always-on edit bar (§3.3) ─────────────────────────────────────── */
:deep(.vgl-item .edit-bar) {
  display: flex;
  align-items: center;
  gap: 6px;
  height: var(--tor-control-h);
  flex: none;
  padding: 0 6px;
  cursor: grab;
  background: var(--color-bg-raised);
  border-bottom: 1px solid var(--color-border-subtle);
}
:deep(.vgl-item--dragging .edit-bar) {
  cursor: grabbing;
}
:deep(.vgl-item) {
  display: flex;
  flex-direction: column;
}
.grip {
  display: inline-flex;
  color: var(--color-text-muted);
}
.edit-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.edit-actions {
  display: inline-flex;
  gap: 2px;
}
.ebtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.ebtn:hover,
.ebtn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ebtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ebtn.danger:hover,
.ebtn.danger:focus-visible {
  color: var(--color-status-failed-text);
  background: var(--color-status-failed-bg-subtle);
}
.edit-body {
  flex: 1;
  min-height: 0;
}

/* ── the visible resize grips (§3.3): edges + corner ──────────────────── */
/* edge strips: 6px hit zones, direction cursors, an accent line on hover */
.tor-rz-e {
  position: absolute;
  z-index: 6;
}
.tor-rz-e.tor-rz-r {
  top: 6px;
  bottom: 6px;
  right: -3px;
  width: 6px;
  cursor: col-resize;
}
.tor-rz-e.tor-rz-b {
  left: 6px;
  right: 6px;
  bottom: -3px;
  height: 6px;
  cursor: row-resize;
}
.tor-rz-e.tor-rz-r::after,
.tor-rz-e.tor-rz-b::after {
  content: '';
  position: absolute;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
  background: var(--color-focus-ring);
}
.tor-rz-e.tor-rz-r::after {
  top: 0;
  bottom: 0;
  right: 2px;
  width: 2px;
}
.tor-rz-e.tor-rz-b::after {
  left: 0;
  right: 0;
  bottom: 2px;
  height: 2px;
}
.tor-rz-e:hover::after,
.tor-rz-e:focus-visible::after {
  opacity: 1;
}
/* the corner: 20×20 hit area, a 12px diagonal grip (two strokes) */
.tor-rz-c {
  position: absolute;
  right: -4px;
  bottom: -4px;
  z-index: 7;
  width: 20px;
  height: 20px;
  cursor: nwse-resize;
}
.tor-rz-c::before,
.tor-rz-c::after {
  content: '';
  position: absolute;
  width: 12px;
  height: 1.5px;
  border-radius: 1px;
  background: color-mix(in oklab, var(--color-text-muted) 70%, transparent);
  right: 4px;
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.tor-rz-c::before {
  bottom: 7px;
  transform: rotate(-45deg);
}
.tor-rz-c::after {
  bottom: 4px;
  transform: rotate(-45deg);
}
.tor-rz-c:hover::before,
.tor-rz-c:hover::after,
.tor-rz-c:focus-visible::before,
.tor-rz-c:focus-visible::after {
  background: var(--color-intent-primary-text);
}

/* ── the drop target (§3.3): placeholder + size badge ─────────────────── */
:deep(.vgl-item--placeholder) {
  background: var(--tor-grid-target-bg);
  border: 1.5px dashed var(--tor-grid-target-border);
  border-radius: var(--tor-radius-card);
  z-index: 1;
}
.size-badge {
  position: absolute;
  z-index: 40;
  pointer-events: none;
  display: flex;
  justify-content: flex-end;
}
.size-badge > span {
  padding: 2px 8px;
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-sm);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
}
.empty-hint {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  pointer-events: none;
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
.f input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.primary:focus-visible,
.ghost:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
