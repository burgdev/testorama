<script setup lang="ts">
/**
 * WidgetRenderer (M5): one widget's runtime render — the per-type ECharts
 * option builders (dashboardCharts, NATIVE stacking on the vendored
 * echartsCore) or the KPI tile; per-widget error slots render inline (a
 * bad query never blanks the board); option overrides apply last (the
 * stored raw option merge, deepest honesty: the override wins).
 *
 * add-dashboard-refactoring §6.2/§6.4: the chart reads the registered
 * tor theme (`:theme` — canvas repixels on scheme flips) and the
 * builders receive the RESOLVED scheme + the body width measured here
 * (ResizeObserver), which drives axis-label rotation and status colors.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { VChart, CHART_TEXT_STYLE, useChartTheme } from '@/lib/echartsCore'
import { useTheme } from '@/composables/useTheme'
import {
  countsBarOption,
  kpiDisplay,
  metricLineOption,
  qualityStackOption,
  verdictPieOption,
  verdictTrendOption,
} from '@/lib/dashboardCharts'
import type { Widget, WidgetDataResult } from '@/api/types'
import { OptionUnsafeError, sanitizeOption } from '@/lib/metricCharts'

const props = defineProps<{ widget: Widget; result?: WidgetDataResult; mark?: string }>()

const { resolved } = useTheme()
const { chartTheme } = useChartTheme()

const loading = computed(() => !props.result)
const error = computed(() => props.result?.error)

/** the chart body's measured width — feeds the 0/45/90 label rotation */
const bodyEl = ref<HTMLElement | null>(null)
const bodyWidth = ref<number | undefined>(undefined)
let ro: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !bodyEl.value) return
  ro = new ResizeObserver((entries) => {
    for (const e of entries) bodyWidth.value = e.contentRect.width
  })
  ro.observe(bodyEl.value)
})
onBeforeUnmount(() => ro?.disconnect())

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
  // the scheme rides the context so status colors + rich label styles
  // recolor on a theme flip (reactive: resolved changes → new option);
  // the DISPLAY preferences (doc v2 §3.4) ride it too — xLabels /
  // runLabel / legend overrides reach the builders through ctx.display
  // (U1: the pipe is complete, no display mode is silently dropped)
  const ctx = { scheme: resolved.value, widthPx: bodyWidth.value, display: props.widget.display }
  switch (props.widget.type) {
    case 'verdict-trend':
      return verdictTrendOption((d ?? []) as never, ctx)
    case 'quality-stack':
      return qualityStackOption((d ?? []) as never, ctx)
    case 'verdict-pie':
      return verdictPieOption((d ?? {}) as never, ctx)
    case 'counts-bar':
      return countsBarOption((d ?? { buckets: [] }) as never, ctx)
    case 'metric-line':
      return metricLineOption((d ?? {}) as never, ctx)
    default:
      return null
  }
})

const kpi = computed(() => {
  if (props.widget.type !== 'kpi' || !props.result || props.result.error) return null
  return kpiDisplay(props.result.data as never)
})

/** the stored raw option override merges over the built option (last
 * say) — through the SAME render-sanitize pass stored metric prefs ride
 * (run-6: stored-option tooltip HTML injection). The override is
 * author-controlled (project-settings:write) and renders for every
 * viewer: sanitizeOption rejects function/eval-ish strings and
 * prototype-polluting keys BEFORE the merge, and forces every tooltip
 * object at any depth to renderMode 'richText' + confine — ECharts'
 * only HTML sink stays closed whichever stored lane supplied the
 * option. A hostile or stale override falls back to the safe built
 * option (the metric-pref fallback law) instead of blanking the
 * widget. */
const finalOption = computed(() => {
  if (!option.value) return null
  let base = option.value
  if (props.widget.option) {
    try {
      base = deepMerge(option.value, sanitizeOption(props.widget.option))
    } catch (e) {
      if (!(e instanceof OptionUnsafeError)) throw e
      base = option.value
    }
  }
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
      v-if="widget.title || mark"
      class="wtitle"
    >
      <span
        v-if="widget.title"
        class="wtitle-text"
      >{{ widget.title }}</span>
      <!-- the opt-out mark (§4.2): "ignores time range" — muted, never a
           status hue; visible so the opt-out is not silent -->
      <span
        v-if="mark"
        class="wmark"
        :title="mark"
        data-testid="widget-filter-mark"
      >{{ mark }}</span>
    </header>
    <div
      ref="bodyEl"
      class="wbody"
    >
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
        :theme="chartTheme"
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
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 8px 12px 0;
  min-width: 0;
}
.wtitle-text {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.wmark {
  flex: none;
  margin-left: auto;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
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
  font-size: var(--tor-text-kpi);
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--color-text-primary);
}
.kpi-sub {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
</style>
