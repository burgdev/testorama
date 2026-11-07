<script setup lang="ts">
/**
 * DashboardRuntime (M5 → add-dashboard-refactoring §3.1/§4.2, slice C):
 * the read-only renderer — migrates the doc to v2 at load (24 columns ×
 * 40px rows, gap 12), batches every widget's data through the ONE
 * widget-data surface (≤16 per request, chunked) with the dashboard
 * filter layers COMPOSED client-side into each request (§4.2:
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
 */
import { computed, onMounted, ref, watch } from 'vue'
import { fetchWidgetData, type WidgetFetchRequest } from '@/lib/dashboardCharts'
import { composeWidgetQuery, defaultSelection, type FilterSelection } from '@/lib/dashboardFilters'
import { GAP, GRID_COLS, ROW_H, migrateDoc } from '@/lib/dashboardLayout'
import WidgetRenderer from './WidgetRenderer.vue'
import type { DashboardDoc, Widget, WidgetDataResult } from '@/api/types'

const props = defineProps<{
  project: string
  doc: DashboardDoc
  /** the viewer's filter selections (§4.1); absent = the board defaults */
  selection?: FilterSelection
}>()

/** the v2 doc (§3.1: migration at load, idempotent for v2 docs) */
const docV2 = computed(() => migrateDoc(props.doc))
const sel = computed<FilterSelection>(() => props.selection ?? defaultSelection(docV2.value))

const results = ref(new Map<string, WidgetDataResult>())
const refreshing = ref(false)
const loadError = ref('')
/** the request sequence id: stale responses are dropped (§4.2) */
let fetchSeq = 0

/** one widget's composed request (§4.2) */
function requestFor(w: Widget): WidgetFetchRequest {
  return { ref: w.id, type: w.type, query: composeWidgetQuery(w, docV2.value, sel.value) }
}

async function load() {
  const widgets = docV2.value.widgets ?? []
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
  } catch (err) {
    // visibility failures fail the WHOLE batch closed (the spec) — a
    // partially-unbounded dashboard must not render
    if (seq === fetchSeq) loadError.value = (err as Error).message
  } finally {
    if (seq === fetchSeq) refreshing.value = false
  }
}

onMounted(load)
watch([() => props.doc, sel], load, { deep: true })

const gridStyle = computed(() => {
  const rows = Math.max(
    ...docV2.value.widgets.map((w) => w.gridPos.y + w.gridPos.h),
    1,
  )
  return {
    'grid-template-columns': `repeat(${GRID_COLS}, minmax(0, 1fr))`,
    'grid-auto-rows': `${ROW_H}px`,
    'grid-template-rows': `repeat(${rows}, ${ROW_H}px)`,
    gap: `${GAP}px`,
  } as Record<string, string>
})

/** the opt-out mark for one widget's header (§4.2): "ignores time range" */
function markFor(w: Widget): string {
  const ig = w.query.ignoreDashboardFilters ?? []
  const parts: string[] = []
  if (ig.includes('vars')) parts.push('quick filters')
  if (ig.includes('adhoc')) parts.push('ad-hoc filter')
  if (ig.includes('time')) parts.push('time range')
  if (!parts.length) return ''
  return `Ignores ${parts.join(' and ')}`
}

/** a widget keeps its last data while refreshing (§4.2): dim + hairline */
function isStale(w: Widget): boolean {
  return refreshing.value && results.value.has(w.id)
}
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
    <p
      v-else-if="refreshing && !results.size"
      class="state"
    >
      Loading widgets…
    </p>
    <div
      v-else
      class="grid"
      :style="gridStyle"
      data-testid="dashboard-grid"
    >
      <div
        v-for="w in docV2.widgets"
        :key="w.id"
        class="cell"
        :class="{ stale: isStale(w) }"
        :style="{ gridColumn: `${w.gridPos.x + 1} / span ${w.gridPos.w}`, gridRow: `${w.gridPos.y + 1} / span ${w.gridPos.h}` }"
      >
        <WidgetRenderer
          :widget="w"
          :result="results.get(w.id)"
          :mark="markFor(w)"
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
</style>
