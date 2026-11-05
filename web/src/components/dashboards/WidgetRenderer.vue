<script setup lang="ts">
/**
 * WidgetRenderer (M5): one widget's runtime render — the per-type ECharts
 * option builders (dashboardCharts, NATIVE stacking on the vendored
 * echartsCore) or the KPI tile; per-widget error slots render inline (a
 * bad query never blanks the board); option overrides apply last (the
 * stored raw option merge, deepest honesty: the override wins).
 */
import { computed } from 'vue'
import { VChart, CHART_TEXT_STYLE } from '@/lib/echartsCore'
import {
  countsBarOption,
  kpiDisplay,
  metricLineOption,
  qualityStackOption,
  verdictPieOption,
  verdictTrendOption,
} from '@/lib/dashboardCharts'
import type { Widget, WidgetDataResult } from '@/api/types'

const props = defineProps<{ widget: Widget; result?: WidgetDataResult }>()

const loading = computed(() => !props.result)
const error = computed(() => props.result?.error)

function deepMerge(base: Record<string, unknown>, over: unknown): Record<string, unknown> {
  if (!over || typeof over !== 'object') return base
  const out: Record<string, unknown> = { ...base }
  for (const [k, v] of Object.entries(over as Record<string, unknown>)) {
    const b = out[k]
    out[k] = b && typeof b === 'object' && !Array.isArray(b) && v && typeof v === 'object' && !Array.isArray(v)
      ? deepMerge(b as Record<string, unknown>, v)
      : v
  }
  return out
}

const option = computed<Record<string, unknown> | null>(() => {
  const r = props.result
  if (!r || r.error) return null
  const d = r.data
  switch (props.widget.type) {
    case 'verdict-trend':
      return verdictTrendOption((d ?? []) as never)
    case 'quality-stack':
      return qualityStackOption((d ?? []) as never)
    case 'verdict-pie':
      return verdictPieOption((d ?? {}) as never)
    case 'counts-bar':
      return countsBarOption((d ?? { buckets: [] }) as never)
    case 'metric-line':
      return metricLineOption((d ?? {}) as never)
    default:
      return null
  }
})

const kpi = computed(() => {
  if (props.widget.type !== 'kpi' || !props.result || props.result.error) return null
  return kpiDisplay(props.result.data as never)
})

/** the stored raw option override merges over the built option (last say) */
const finalOption = computed(() => {
  if (!option.value) return null
  const base = props.widget.option ? deepMerge(option.value, props.widget.option) : option.value
  // the UI font on every chart (ux-overhaul P2): canvas text = page text;
  // an option-level textStyle still wins key-by-key over the default
  return { ...base, textStyle: { ...CHART_TEXT_STYLE, ...(base as { textStyle?: object }).textStyle } }
})
</script>

<template>
  <div
    class="widget"
    :data-testid="`widget-${widget.id}`"
  >
    <header
      v-if="widget.title"
      class="wtitle"
    >
      {{ widget.title }}
    </header>
    <div class="wbody">
      <p
        v-if="loading"
        class="wstate"
      >
        loading…
      </p>
      <p
        v-else-if="error"
        class="wstate bad"
        :title="error.message"
        :data-testid="`widget-error-${widget.id}`"
      >
        {{ error.message }}
      </p>
      <div
        v-else-if="kpi"
        class="kpi"
      >
        <span class="kpi-value tor-nums">{{ kpi.text }}</span>
        <span class="kpi-sub">{{ kpi.sub }}</span>
      </div>
      <VChart
        v-else-if="finalOption"
        class="chart"
        :option="finalOption"
        autoresize
      />
    </div>
  </div>
</template>

<style scoped>
.widget {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  min-height: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
.wtitle {
  flex: none;
  padding: 8px 12px 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.wbody {
  flex: 1;
  min-height: 0;
  position: relative;
}
.chart {
  width: 100%;
  height: 100%;
}
.wstate {
  margin: 0;
  padding: var(--tor-space-3);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.wstate.bad {
  color: var(--color-status-failed-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kpi {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: var(--tor-space-2);
}
.kpi-value {
  font-size: 30px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--color-text-primary);
}
.kpi-sub {
  font-size: 11px;
  color: var(--color-text-muted);
}
</style>
