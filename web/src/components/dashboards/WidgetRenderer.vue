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
 *
 * SLICE D (§5.1–5.2): `scale` multiplies every font (CSS through
 * --tor-dash-scale, canvas through the fontSize walk — TV mode reads
 * from across the room); `interactive` mounts the ⋯ menu (View larger /
 * Copy embed code) — view-mode chrome the parent gates (never in TV
 * mode, never on the solo embed).
 *
 * RUN LINKS (owner round 3, item 9: "In the dashboard and everywhere
 * else where we have trends I want them linked to the actual test run"):
 * a chart whose points plot runs navigates to the clicked point's run
 * report on click (echarts click → router push to the testrun-report
 * route, never a raw URL), shows the pointer cursor on linked series
 * and default on aggregates (the builders own that), and carries a
 * visually-hidden anchor list under the canvas as the keyboard/screen-
 * reader path (canvas is opaque to both). Requires `project` (absent
 * in the builder's preview cells — links simply stay off) and can be
 * switched off wholesale (`run-links=false`, TV mode: a kiosk board
 * must not navigate on a stray click).
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { NDropdown } from 'naive-ui'
import { VChart, CHART_TEXT_STYLE, useChartTheme } from '@/lib/echartsCore'
import { useTheme } from '@/composables/useTheme'
import { useViewport } from '@/lib/viewport'
import {
  countsBarOption,
  groupedPieOption,
  groupedQualityOption,
  groupedTrendOption,
  isGroupedWidgetData,
  kpiDisplay,
  metricLineOption,
  qualityStackOption,
  verdictPieOption,
  verdictTrendOption,
  widgetRunLinks,
  type WidgetRunLink,
} from '@/lib/dashboardCharts'
import { reportRoutePath } from '@/lib/reportUrls'
import { safeHref } from '@/lib/safeUrl'
import { useSpaceNav } from '@/lib/spaceNav'
import type { Widget, WidgetDataResult } from '@/api/types'
import { OptionUnsafeError, sanitizeOption } from '@/lib/metricCharts'
import { scaleFontSizes } from './tvScale'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = withDefaults(
  defineProps<{ widget: Widget; result?: WidgetDataResult; mark?: string; interactive?: boolean; scale?: number; project?: string; runLinks?: boolean }>(),
  { interactive: false, scale: 1, runLinks: true },
)

const emit = defineEmits<{
  'view-larger': []
  'copy-embed': []
}>()

const { resolved } = useTheme()
const { chartTheme } = useChartTheme()

const loading = computed(() => !props.result)
const error = computed(() => props.result?.error)

/** the chart body's measured width + height — the width feeds the
 * 0/45/90 label rotation, the height the tile budget
 * (fix-audit-cluster-3: a ~162px tile body takes the compact
 * axis law's flat/sampled labels on ANY viewport) */
const bodyEl = ref<HTMLElement | null>(null)
const bodyWidth = ref<number | undefined>(undefined)
const bodyHeight = ref<number | undefined>(undefined)
let ro: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !bodyEl.value) return
  ro = new ResizeObserver((entries) => {
    for (const e of entries) {
      bodyWidth.value = e.contentRect.width
      bodyHeight.value = e.contentRect.height
    }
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
  // (U1: the pipe is complete, no display mode is silently dropped).
  // I2 (audit cluster 2): the compact tier rides too — the category
  // axis never rotates its labels there, whatever the display mode
  const { compact } = useViewport()
  const ctx = { scheme: resolved.value, widthPx: bodyWidth.value, heightPx: bodyHeight.value, display: props.widget.display, compact: compact.value }
  switch (props.widget.type) {
    case 'verdict-trend':
      // fix-dashboards-grouping B1: a grouped answer (buckets) renders
      // the GROUP axis, never a per-run trend misread of bucket data
      return isGroupedWidgetData(d) ? groupedTrendOption(d, ctx) : verdictTrendOption((d ?? []) as never, ctx)
    case 'quality-stack':
      return isGroupedWidgetData(d) ? groupedQualityOption(d, ctx) : qualityStackOption((d ?? []) as never, ctx)
    case 'verdict-pie':
      return isGroupedWidgetData(d) ? groupedPieOption(d, ctx) : verdictPieOption((d ?? {}) as never, ctx)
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

// --- run links (item 9): click a plotted point → its run's report -----

const router = useRouter()
const { projectParams } = useSpaceNav()

/** the runs this widget's chart plots, in x-axis order — empty while
 *  loading, in error state, for aggregate charts, when the parent
 *  disabled links (TV), or without a project to route into (the
 *  builder's preview cells) */
const runLinks = computed<WidgetRunLink[]>(() => {
  if (!props.project || !props.runLinks || !props.result || props.result.error) return []
  return widgetRunLinks(props.widget.type, props.result.data)
})

/** the fallback list's rows: label + the route path (a same-origin
 *  /projects/… path by construction; the TEMPLATE routes it through
 *  safeHref at the href sink per the safe-url-binding law). Real
 *  anchors: middle-click and open-in-new-tab work. */
const runLinkItems = computed(() =>
  runLinks.value.map((l) => ({
    ...l,
    path: props.project ? reportRoutePath(props.project, l.testrunId, projectParams(props.project).spaceId) : '',
  })),
)

/** SPA navigation to the run report (named route + params — a route
 *  object, never a raw URL string) */
function openRun(testrunId: string) {
  if (!props.project) return
  void router.push({ name: 'testrun-report', params: { ...projectParams(props.project), testrunId } })
}

/** the echarts click: `dataIndex` indexes the run axis for the trend
 *  charts (every stacked series shares it); a single-link chart (the
 *  pie is one run's mix) opens its one run from any segment. Points
 *  without a run (aggregates) never reach here — their charts carry
 *  no links and the handler no-ops. */
function onChartClick(params: { dataIndex?: number }) {
  const links = runLinks.value
  if (!links.length) return
  const target = links.length === 1 ? links[0] : links[params.dataIndex ?? -1]
  if (target) openRun(target.testrunId)
}

/** the ⋯ menu options (§5.2): focus in place + the embed snippet */
const widgetMenu = [
  { key: 'view-larger', label: 'View larger' },
  { key: 'copy-embed', label: 'Copy embed code' },
]
function onWidgetMenu(key: string) {
  if (key === 'view-larger') emit('view-larger')
  else if (key === 'copy-embed') emit('copy-embed')
}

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
  const out: Record<string, unknown> = { ...base, textStyle: { ...CHART_TEXT_STYLE, ...(base as { textStyle?: object }).textStyle } }
  // the TV scale (§5.1): canvas text cannot read CSS vars, so every
  // fontSize in the freshly-built option multiplies here
  scaleFontSizes(out, props.scale)
  return out
})
</script>

<template>
  <div
    class="widget"
    :data-testid="`widget-${widget.id}`"
  >
    <header
      v-if="widget.title || mark || interactive"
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
      <!-- the ⋯ widget menu (§5.2): View larger + Copy embed code. Reveals
           on hover/focus-within but is always focusable in the tab order. -->
      <NDropdown
        v-if="interactive"
        trigger="click"
        placement="bottom-end"
        :options="widgetMenu"
        @select="onWidgetMenu"
      >
        <button
          class="wmenu"
          type="button"
          :aria-label="`Actions for ${widget.title || 'widget'}`"
          :data-testid="`widget-menu-${widget.id}`"
          @click.stop
        >
          <TorIcon
            name="more"
            :size="14"
          />
        </button>
      </NDropdown>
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
        @click="onChartClick"
      />
      <!-- the keyboard/screen-reader path (item 9): canvas charts are
           opaque to assistive tech and unreachable by keyboard, so a
           linked chart carries its run links as REAL anchors — visually
           clipped until focus (clip keeps them tabbable; hiding via
           display/visibility would drop them from the tab order), then
           a compact strip pinned over the chart's bottom edge (never
           shifts the canvas) -->
      <ul
        v-if="runLinkItems.length"
        class="wrunlinks"
        :aria-label="`Open a run shown in ${widget.title || widget.type}`"
        :data-testid="`widget-runlinks-${widget.id}`"
      >
        <li
          v-for="l in runLinkItems"
          :key="l.testrunId"
        >
          <a
            :href="safeHref(l.path)"
            :title="l.testrunId"
            @click.prevent="openRun(l.testrunId)"
          >{{ l.label }}</a>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
/* the TV scale (§5.1): --tor-dash-scale (1 by default from :root in
 * tokens.css, 1.25 under ?nav=0&tv=1 set on the board root at runtime)
 * multiplies the widget's text — titles, KPI values, marks — through
 * calc() on the type tokens */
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
  font-size: calc(var(--tor-text-sm) * var(--tor-dash-scale));
  font-weight: 600;
  color: var(--color-text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  /* R4 / B0-03: titles ellipsis honestly, never collapse — the
   * overflow:hidden already zeroes the flex min-size, the explicit
   * min-width keeps that intent legible at the compact pair's floor */
  min-width: 0;
}
.wmark {
  flex: none;
  margin-left: auto;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: calc(var(--tor-text-2xs) * var(--tor-dash-scale));
  color: var(--color-text-muted);
  white-space: nowrap;
}
.wmenu {
  align-self: center;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-left: auto;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out),
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
/* always reachable: hover/focus-within reveals, keyboard focus keeps it */
.widget:hover .wmenu,
.widget:focus-within .wmenu,
.wmenu:focus-visible {
  opacity: 1;
}
.wmenu:hover,
.wmenu:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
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
/* the run-link fallback strip (item 9): hidden by clip (focusable,
 * unlike display/visibility hiding), revealed on focus-within as an
 * overlay chip row pinned to the chart body's bottom-left corner */
.wrunlinks {
  position: absolute;
  left: var(--tor-space-2);
  bottom: var(--tor-space-2);
  z-index: 3;
  display: flex;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-2);
  margin: 0;
  padding: 3px var(--tor-space-2);
  list-style: none;
  max-width: calc(100% - var(--tor-space-4));
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  box-shadow: var(--tor-shadow-md);
  clip-path: inset(50%);
}
.wrunlinks:focus-within {
  clip-path: none;
}
.wrunlinks a {
  font-size: var(--tor-text-2xs);
  color: var(--color-link-text);
  text-decoration: none;
  white-space: nowrap;
  /* inline-block: the coarse-pointer floor (audit S-C5) can size a
   * block box, never a bare inline one — the chips are nowrap
   * anyway, so the flow is identical at fine pointers */
  display: inline-block;
}
.wrunlinks a:hover {
  text-decoration: underline;
}
.wrunlinks a:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
.wstate {
  margin: 0;
  padding: var(--tor-space-3);
  font-size: calc(var(--tor-text-sm) * var(--tor-dash-scale));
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
  /* R4 / B0-20: the tile is its own width context so the value can
   * scale with it — the 2-up compact pair and the promoted narrow
   * tiles feed the clamp below */
  container-type: inline-size;
  container-name: kpi-tile;
  min-width: 0;
}
.kpi-value {
  /* B0-20: a KPI value never clips on the left again — it scales with
   * the tile (cqw) between the text-lg floor and the kpi token (which
   * the TV scale still multiplies), and wraps rather than clips when
   * even the floor cannot fit one line */
  font-size: clamp(var(--tor-text-lg), 16cqw, calc(var(--tor-text-kpi) * var(--tor-dash-scale)));
  /* the type ladder (L13): 600 max, the tight tracking token */
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
  color: var(--color-text-primary);
  min-width: 0;
  max-width: 100%;
  text-align: center;
  overflow-wrap: anywhere;
}
.kpi-sub {
  font-size: calc(var(--tor-text-2xs) * var(--tor-dash-scale));
  color: var(--color-text-muted);
  min-width: 0;
  max-width: 100%;
  text-align: center;
  overflow-wrap: anywhere;
}
</style>
