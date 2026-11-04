<script setup lang="ts">
/**
 * DashboardRuntime (M5): the read-only renderer — loads the dashboard,
 * batches every widget's data through the ONE widget-data surface (≤16
 * per request, chunked), and renders the stored gridPos rectangles on a
 * 12-col CSS grid. No drag/resize here; edit mode mounts the builder.
 */
import { computed, onMounted, ref } from 'vue'
import { fetchWidgetData, type WidgetFetchRequest } from '@/lib/dashboardCharts'
import WidgetRenderer from './WidgetRenderer.vue'
import type { DashboardDoc, WidgetDataResult } from '@/api/types'

const props = defineProps<{ project: string; doc: DashboardDoc }>()

const results = ref(new Map<string, WidgetDataResult>())
const loading = ref(false)
const loadError = ref('')

async function load() {
  const widgets = props.doc.widgets ?? []
  if (!widgets.length) return
  loading.value = true
  loadError.value = ''
  try {
    const queries: WidgetFetchRequest[] = widgets.map((w) => ({ ref: w.id, type: w.type, query: w.query }))
    // ≤16 per batch (the API cap): chunk, keep order, merge maps
    const out = new Map<string, WidgetDataResult>()
    for (let i = 0; i < queries.length; i += 16) {
      const part = await fetchWidgetData(props.project, queries.slice(i, i + 16))
      for (const r of part) out.set(r.ref, r)
    }
    results.value = out
  } catch (err) {
    // visibility failures fail the WHOLE batch closed (the spec) — a
    // partially-unbounded dashboard must not render
    loadError.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(load)

const gridStyle = computed(() => {
  const rows = Math.max(
    ...props.doc.widgets.map((w) => w.gridPos.y + w.gridPos.h),
    1,
  )
  return {
    'grid-template-columns': 'repeat(12, 1fr)',
    'grid-auto-rows': '72px',
    'grid-template-rows': `repeat(${rows}, 72px)`,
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
    <p
      v-else-if="loading && !results.size"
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
        v-for="w in doc.widgets"
        :key="w.id"
        class="cell"
        :style="{ gridColumn: `${w.gridPos.x + 1} / span ${w.gridPos.w}`, gridRow: `${w.gridPos.y + 1} / span ${w.gridPos.h}` }"
      >
        <WidgetRenderer
          :widget="w"
          :result="results.get(w.id)"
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
  gap: var(--tor-space-3);
}
.cell {
  min-width: 0;
  min-height: 0;
}
</style>
