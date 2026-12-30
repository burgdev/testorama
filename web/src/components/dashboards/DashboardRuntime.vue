<script setup lang="ts">
/**
 * DashboardRuntime (M5 → add-dashboard-refactoring §3.1/§4.2, slice C
 * + slice D): the read-only renderer — migrates the doc to v2 at load
 * (24 columns × 40px rows, gap 12), batches every widget's data through
 * the ONE widget-data surface (≤16 per request, chunked) with the
 * dashboard filter layers COMPOSED client-side into each request (§4.2:
 * composeWidgetQuery — pinned AND quick AND ad-hoc AND widget filter,
 * time mapped onto the window; the server boundary still ANDs on top,
 * so a filter can never widen it).
 *
 * On any filter change the batch re-fetches while widgets KEEP their
 * last data: cells dim to 0.6 with a 2px progress hairline in
 * --color-intent-primary-bg, instead of a loading replace (layout
 * stable, state change visible). Stale responses are dropped by the
 * request sequence id. Widgets that opt out of a layer carry its mark
 * in their header, so nothing is silent (§4.2).
 *
 * SLICE D (§5.1–5.2): the auto-refresh generation re-runs load()
 * through the SAME seq-guarded path (a trigger never fights the
 * stale-drop); `focus` renders one widget across the full board area
 * (in-place focus — the filter bar stays active in the parent view);
 * `solo` is the single-widget embed route (fetch ONE widget, edge to
 * edge); `tv` hides every interactive affordance (the ⋯ widget menus).
 *
 * THE CHART FORMS (improve-dashboards design 3): each renderer gets the
 * board id (the key of the viewer's `chart_forms` switch) and its
 * header marks name every grouping level ("grouped by verdict › run
 * ref") and, when the viewer's stored form differs from the document's,
 * "your view: <form>" — the same muted mark slot as the opt-outs.
 *
 * THE SOLO SURFACE (improve-dashboards-2 R7.2): `solo` reaches the
 * renderer, whose own title yields there — the widget page's title bar
 * names the widget once. The in-place focus surface keeps both (its
 * bar's title and the card's row, which carries the marks).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { fetchWidgetData, type WidgetFetchRequest } from '@/lib/dashboardCharts'
import { composeWidgetQuery, defaultSelection, GROUPABLE_RUN_WIDGETS, type FilterSelection } from '@/lib/dashboardFilters'
import { dimLabel, groupDims } from '@/lib/groupDims'
import { loadFieldRegistries } from '@/lib/filterContexts'
import { GAP, GRID_COLS, ROW_H, migrateDoc, narrowFlow, readingOrder, stackHeight } from '@/lib/dashboardLayout'
import { useViewport } from '@/lib/viewport'
import { markBoardRefreshed, useBoardRefreshState } from './boardRefresh'
import { usePref } from '@/stores/prefs'
import { chartFormKey, storedChartForm, viewMark } from '@/lib/chartForms'
import { TV_SCALE } from './tvScale'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import WidgetRenderer from './WidgetRenderer.vue'
import type { DashboardDoc, Widget, WidgetDataResult } from '@/api/types'

const props = defineProps<{
  project: string
  doc: DashboardDoc
  /** the viewer's filter selections (§4.1); absent = the board defaults */
  selection?: FilterSelection
  /** the board row id (the widget menu's Copy-embed-code URL; the
   *  ⋯ menu renders only when this is present) */
  dashboardId?: string
  /** in-place focus (§5.2): render this widget across the full board
   *  area (data for the whole board stays loaded — Esc returns free) */
  focus?: string
  /** the single-widget route (§5.2): render + fetch ONLY this widget */
  solo?: string
  /** TV/kiosk mode (§5.1): hide all interactive affordances */
  tv?: boolean
}>()

const emit = defineEmits<{
  'view-larger': [wid: string]
  'copy-embed': [wid: string]
  'exit-focus': []
}>()

/** the v2 doc (§3.1: migration at load, idempotent for v2 docs) */
const docV2 = computed(() => migrateDoc(props.doc))
const sel = computed<FilterSelection>(() => props.selection ?? defaultSelection(docV2.value))

const results = ref(new Map<string, WidgetDataResult>())
const refreshing = ref(false)
const loadError = ref('')
/** a batch has landed: until then the widgets' places are held */
const answered = ref(false)
/** the request sequence id: stale responses are dropped (§4.2) */
let fetchSeq = 0

/** one widget's composed request (§4.2) */
function requestFor(w: Widget): WidgetFetchRequest {
  return { ref: w.id, type: w.type, query: composeWidgetQuery(w, docV2.value, sel.value) }
}

/** the slice D refresh generation: a bump re-runs load() through the
 *  SAME seq-guarded path — the trigger never bypasses the stale-drop */
const { generation } = useBoardRefreshState()

/** focus (in-place) or solo (the widget route): the one widget shown */
const singleId = computed(() => props.solo || props.focus || '')
const singleWidget = computed(() =>
  singleId.value ? docV2.value.widgets.find((w) => w.id === singleId.value) ?? null : null,
)

/** the widgets a load asks for. Solo fetches ONE widget (an embed must
 *  not pay for the whole board); focus keeps the whole board loaded (Esc
 *  returns for free) */
const asked = computed(() =>
  props.solo ? docV2.value.widgets.filter((w) => w.id === props.solo) : docV2.value.widgets ?? [],
)
/** none of them has answered yet, from the first frame */
const awaiting = computed(() => !answered.value && asked.value.length > 0)

async function load() {
  const widgets = asked.value
  if (!widgets.length) return
  const seq = ++fetchSeq
  refreshing.value = true
  loadError.value = ''
  try {
    const queries: WidgetFetchRequest[] = widgets.map(requestFor)
    // ≤16 per batch (the API cap): chunk, keep order, merge maps
    const out = new Map<string, WidgetDataResult>()
    for (let i = 0; i < queries.length; i += 16) {
      const part = await fetchWidgetData(props.project, queries.slice(i, i + 16))
      for (const r of part) out.set(r.ref, r)
    }
    if (seq !== fetchSeq) return // a newer request superseded this one
    results.value = out
    answered.value = true
    markBoardRefreshed() // the bare header's "updated HH:MM" stamp
  } catch (err) {
    // visibility failures fail the WHOLE batch closed (the spec) — a
    // partially-unbounded dashboard must not render
    if (seq === fetchSeq) loadError.value = (err as Error).message
  } finally {
    if (seq === fetchSeq) refreshing.value = false
  }
}

onMounted(load)
watch([() => props.doc, sel, generation], load, { deep: true })
// entering/leaving the solo fetch scope re-loads (the request set
// changed); plain focus toggles do NOT (the data is already there)
watch(() => props.solo, load)

/** the viewer's chart-form switch: the store handle is created once per
 *  board (the board id is fixed at setup); WHERE it is read is live —
 *  the mark gate below answers "is this view mode on the board right
 *  now", so a tv toggle on these same instances (zen) shows and hides
 *  the mark with the wall (the code review's F3) */
const chartFormsPref = props.dashboardId ? usePref('chart_forms') : null

/** THE BOARD GROUPING MARK (overhaul-grouping task 5, widened by
 *  fix-dashboards-grouping B1/B3, one name per LEVEL since
 *  improve-dashboards): EVERY re-pointed groupable widget carries
 *  "grouped by <dim>" so the board dimension is never silent (the
 *  authored grouping visibly steps aside); a widget that CANNOT follow
 *  (kpi, results-source, metrics) carries nothing: the mark is the
 *  honest record of what the re-bucket did, and a scalar tile never
 *  re-buckets. Each level reads its own dimension label, joined "›". */
const boardGroupLabels = ref<string[]>([])
watch(
  () => [props.project, sel.value.groupBy] as const,
  async ([project, key]) => {
    const keys = (key ?? '').split(',').map((k) => k.trim()).filter(Boolean)
    if (!keys.length) {
      boardGroupLabels.value = []
      return
    }
    try {
      const registries = await loadFieldRegistries(project)
      const dims = groupDims('dashboard', registries)
      boardGroupLabels.value = keys.map((k) => dimLabel(dims, k))
    } catch {
      boardGroupLabels.value = keys
    }
  },
  { immediate: true },
)

/** "your view: <form>" (improve-dashboards design 3): the viewer's
 *  stored switch differs from what the document resolves to on this
 *  axis — and only where the trigger renders RIGHT NOW: the TV board
 *  (zen's tv flips live), the solo embed and a focused widget show the
 *  document's form (lib/chartForms.ts viewMark) */
function viewMarkOf(w: Widget): string {
  if (!chartFormsPref || !props.dashboardId || !props.project || props.tv || props.solo || singleId.value) return ''
  const stored = storedChartForm(chartFormsPref.value.value, props.project, chartFormKey(props.dashboardId, w.id))
  return viewMark(w, stored, results.value.get(w.id)?.data, true)
}

/** the header's marks for one widget (§4.2): the opt-out ("Ignores …"),
 *  the board grouping ("grouped by …"), the viewer's form ("your view: …") */
function markFor(w: Widget): string[] {
  const ig = w.query.ignoreDashboardFilters ?? []
  const parts: string[] = []
  if (ig.includes('vars')) parts.push('quick filters')
  if (ig.includes('adhoc')) parts.push('ad-hoc filter')
  if (ig.includes('time')) parts.push('time range')
  const out: string[] = []
  if (parts.length) out.push(`Ignores ${parts.join(' and ')}`)
  if (sel.value.groupBy && GROUPABLE_RUN_WIDGETS.has(w.type) && w.query.source === 'runs') {
    const names = boardGroupLabels.value.length ? boardGroupLabels.value.join(' › ') : sel.value.groupBy
    out.push(`grouped by ${names}`)
  }
  const view = viewMarkOf(w)
  if (view) out.push(view)
  return out
}

/** a widget keeps its last data while refreshing (§4.2): dim + hairline */
function isStale(w: Widget): boolean {
  return refreshing.value && results.value.has(w.id)
}

/** the ⋯ widget menu (§5.2): view-mode chrome only — never in TV mode
 *  (no interactive affordances) and never on a focused/solo surface
 *  (already larger; the bare embed owns its own chrome) */
function menuEnabled(): boolean {
  return !!props.dashboardId && !props.tv && !singleId.value
}

// ── THE MOBILE LAW (fable Block 0 §2.4, R4): the tier owns the grid ──
//
// wide   ≥1024  the doc's own 24-col geometry, byte-for-byte (the
//              1440 pair is pixel-stable — the gate)
// narrow 641–1023  the grid STAYS 24-col but sub-6-col widgets promote
//              to 6 and KPI tiles to 12 (tiles 2-up); promotion changes
//              spans so the positions re-flow (narrowFlow)
// compact ≤640  the grid UNSTACKS: a flowing column in (y,x) reading
//              order — every widget full width at its honest
//              h×ROW_H height, KPI tiles pairing 2-up on a 150px floor
//              (minmax(150px,1fr) as flex, so a tile never squeezes to
//              a letter; below ~312px the pair falls to 1-up, never
//              clips — B0-03)
const { compact, narrow } = useViewport()

/** narrow: id → the promoted, re-flowed GridPos; wide/compact: null
 * (wide renders the doc's own positions, compact places nothing) */
const flow = computed(() => (narrow.value ? narrowFlow(docV2.value.widgets) : null))

/** the rendered order: reading order in the stack, doc order on the
 * grid (the grid places absolutely; the stack flows) */
const ordered = computed(() => (compact.value ? readingOrder(docV2.value.widgets) : docV2.value.widgets))

/** one widget's placement for the active tier */
function cellStyle(w: Widget): Record<string, string> {
  // I2 (audit cluster 2): at compact a KPI tile's height drops to its
  // content — the 150px pairing floor (the .cell.kpi flex basis below)
  // owns it, so "Pass rate 0.0%" never sits in a 190px empty card; the
  // chart widgets keep their honest h×ROW_H stack heights
  if (compact.value) return w.type === 'kpi' ? {} : { height: `${stackHeight(w.gridPos.h)}px` }
  const p = flow.value?.get(w.id) ?? w.gridPos
  return { gridColumn: `${p.x + 1} / span ${p.w}`, gridRow: `${p.y + 1} / span ${p.h}` }
}

const gridStyle = computed(() => {
  const bottoms = docV2.value.widgets.map((w) => {
    const p = flow.value?.get(w.id) ?? w.gridPos
    return p.y + p.h
  })
  const rows = Math.max(...bottoms, 1)
  return {
    'grid-template-columns': `repeat(${GRID_COLS}, minmax(0, 1fr))`,
    'grid-auto-rows': `${ROW_H}px`,
    'grid-template-rows': `repeat(${rows}, ${ROW_H}px)`,
    gap: `${GAP}px`,
  } as Record<string, string>
})
</script>

<template>
  <div class="runtime">
    <p
      v-if="loadError"
      class="batch-error"
      role="alert"
      data-testid="dashboard-data-error"
    >
      Widget data refused: {{ loadError }}
    </p>
    <!-- the board's cards, the placeholder the board page came with
         (openspec fix-loading-states, R3); a single widget's embed is
         lines -->
    <TorSkeleton
      v-else-if="awaiting"
      :shape="props.solo ? 'lines' : 'board'"
      :rows="4"
      :titled="false"
    />
    <div
      v-else-if="singleWidget"
      class="focuswrap"
      :class="{ solo: !!props.solo }"
      data-testid="board-focus"
    >
      <!-- the in-place focus bar (§5.2): the focused widget's name + the
           visible exit (Esc and Back return too; an Esc-only exit is an
           a11y hole). The solo embed renders no chrome of its own. -->
      <div
        v-if="!props.solo"
        class="focus-bar"
      >
        <span class="focus-title">{{ singleWidget.title || singleWidget.type }}</span>
        <span class="focus-hint">Esc shows all widgets</span>
        <button
          class="focus-exit tor-hit"
          type="button"
          data-testid="focus-exit"
          @click="emit('exit-focus')"
        >
          Show all widgets
        </button>
      </div>
      <div class="focus-cell">
        <WidgetRenderer
          :widget="singleWidget"
          :result="results.get(singleWidget.id)"
          :mark="markFor(singleWidget)"
          :project="project"
          :dashboard-id="dashboardId"
          :level-labels="boardGroupLabels"
          :run-links="!tv"
          :solo="!!props.solo"
          :class="{ stale: isStale(singleWidget) }"
        />
      </div>
    </div>
    <!-- an unknown ?focus=/<solo> id never falls through to the full
         grid silently (review fix-first 4): the honest not-found state
         + the exit, like the standalone route -->
    <div
      v-else-if="singleId"
      class="focus-missing"
      data-testid="board-focus-missing"
    >
      <p class="state">
        Widget not found.
      </p>
      <button
        v-if="!props.solo"
        class="focus-exit tor-hit"
        type="button"
        data-testid="focus-exit"
        @click="emit('exit-focus')"
      >
        Show all widgets
      </button>
    </div>
    <div
      v-else
      class="grid"
      :class="{ stack: compact }"
      :style="gridStyle"
      data-testid="dashboard-grid"
    >
      <div
        v-for="w in ordered"
        :key="w.id"
        class="cell"
        :class="{ stale: isStale(w), kpi: compact && w.type === 'kpi' }"
        :style="cellStyle(w)"
      >
        <WidgetRenderer
          :widget="w"
          :result="results.get(w.id)"
          :mark="markFor(w)"
          :scale="props.tv ? TV_SCALE : 1"
          :interactive="menuEnabled()"
          :project="project"
          :dashboard-id="dashboardId"
          :level-labels="boardGroupLabels"
          :run-links="!props.tv"
          @view-larger="emit('view-larger', w.id)"
          @copy-embed="emit('copy-embed', w.id)"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.runtime {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.state {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.batch-error {
  margin: 0;
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-status-failed-border, var(--color-border-default));
  border-radius: var(--tor-radius-card);
  background: var(--color-status-failed-bg-subtle, var(--color-control-bg));
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-sm);
}
.grid {
  display: grid;
}
.cell {
  position: relative;
  min-width: 0;
  min-height: 0;
}
/* R4 (§2.4 compact): the 24-col grid becomes a stacked flow — every
 * widget full width in (y,x) reading order at its honest h×ROW_H
 * height; KPI tiles pair 2-up on a 150px floor (the law's
 * minmax(150px,1fr) as flex — the floor falls to 1-up only below
 * ~312px, it NEVER squeezes a tile to a letter, B0-03). The tier
 * comes from useViewport (the class exists only at compact); the
 * grid-template-* style bindings above are inert on a flex container */
.grid.stack {
  display: flex;
  flex-wrap: wrap;
  align-content: flex-start;
}
.grid.stack .cell {
  flex: 1 1 100%;
}
.grid.stack .cell.kpi {
  flex: 1 0 150px;
}
/* §4.2: keep last data, dim to 0.6, the 2px progress hairline on top —
 * never a loading replace (the layout stays stable) */
.cell.stale {
  opacity: 0.6;
}
.cell.stale::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: var(--color-intent-primary-bg);
  z-index: 2;
}
/* the in-place focus surface (§5.2): the widget spans the full board
 * area; the height rides --tor-focus-h (tokens.css default = the
 * normal shell's offset) so each surface sizes its own viewport — a
 * viewport-owning surface (the bare board) overrides it through a
 * runtime :style binding, never a component-local re-definition */
.focuswrap {
  height: var(--tor-focus-h);
  min-height: 420px;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.focuswrap.solo {
  height: auto;
  min-height: 0;
  flex: 1;
}
.focus-bar {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-height: 28px;
}
.focus-title {
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.focus-hint {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.focus-exit {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  flex: none;
}
.focus-exit:hover,
.focus-exit:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.focus-cell {
  flex: 1;
  min-height: 0;
  display: flex;
}
.focus-cell > * {
  flex: 1;
  min-width: 0;
}
.focuswrap .stale {
  opacity: 0.6;
}
/* the unknown-focus/solo id state (review fix-first 4): honest, with
 * the exit — never a silent fall-through to the full grid */
.focus-missing {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--tor-space-3);
  padding: var(--tor-space-6) var(--tor-space-4);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
}
.focus-missing .state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
</style>
