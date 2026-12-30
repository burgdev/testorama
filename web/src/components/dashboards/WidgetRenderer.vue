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
 *
 * THE CHART FORM (improve-dashboards design 3): the widget renders the
 * form lib/chartForms.ts resolves from its family, its axis (grouped
 * answers plot buckets), the viewer's stored switch (`chart_forms`,
 * keyed by the board id) and the document's `display.form`. Wherever
 * the `...` menu shows (`interactive`), a 24px trigger beside it — the
 * registered `chart-form` glyph and a chevron — opens a TorPopover menu of
 * the family's forms (roving focus, the current one checked) and a pick
 * autosaves the preference at once. The table form prints a real
 * <table> in the body (never an ECharts option). THE COMPACT LAW
 * (design 4, R4.1): useViewport is read ONCE at setup — inside a
 * computed its mount hook never registered and `compact` stayed false
 * (at 390 the trend's labels rotated and clipped).
 *
 * IMPROVE-DASHBOARDS-2: the form trigger is VISIBLE AT REST at every
 * tier and names itself in a `title` (R3.1); the header's marks sit in
 * ONE wrapper that takes its own row under the title by the TILE's
 * width — a container query on the card at 480 px, never a media
 * breakpoint (R3.2); on the `solo` surface the card's title yields to
 * the page's bar (R7.2); the table's verdict cells print through the
 * status anatomy (R6.4) and the compact key names its parents on a
 * second line (R6.5).
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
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
  widgetTable,
  type WidgetRunLink,
  type WidgetTableModel,
} from '@/lib/dashboardCharts'
import { chartAxisOf, chartFormKey, familyOf, formChoices, formLabel, storedChartForm, widgetForm, withChartForm } from '@/lib/chartForms'
import { reportRoutePath } from '@/lib/reportUrls'
import { safeHref } from '@/lib/safeUrl'
import { useSpaceNav } from '@/lib/spaceNav'
import { usePref } from '@/stores/prefs'
import type { ChartForm, Widget, WidgetDataResult } from '@/api/types'
import { OptionUnsafeError, sanitizeOption } from '@/lib/metricCharts'
import { scaleFontSizes } from './tvScale'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'

const props = withDefaults(
  defineProps<{
    widget: Widget
    result?: WidgetDataResult
    /** the header's marks (§4.2): "Ignores …", the board grouping's
     *  "grouped by …", "your view: <form>" (improve-dashboards design 3) */
    mark?: string | string[]
    interactive?: boolean
    scale?: number
    project?: string
    runLinks?: boolean
    /** the board row id: with `project` it keys the viewer's chart-form
     *  switch (improve-dashboards design 3); absent = no switch (the
     *  builder's preview cells) */
    dashboardId?: string
    /** the board grouping's level names, level 1 first (the table form's
     *  level columns read them) */
    levelLabels?: string[]
    /** the single-widget surface (improve-dashboards-2 R7.2): the page's
     *  title bar names the widget, so the card's own title yields (the
     *  marks stay: nothing is silent, §4.2) */
    solo?: boolean
    /** the title row renders (default true). THE BUILDER (R7.4, DSH-10):
     *  the edit bar is the tile's name and its verbs — the preview cell
     *  renders no title row at all, marks included */
    titleRow?: boolean
  }>(),
  { interactive: false, scale: 1, runLinks: true, solo: false, titleRow: true },
)

const emit = defineEmits<{
  'view-larger': []
  'copy-embed': []
}>()

const { resolved } = useTheme()
const { chartTheme } = useChartTheme()

const marks = computed<string[]>(() =>
  props.mark === undefined || props.mark === '' ? [] : Array.isArray(props.mark) ? props.mark.filter(Boolean) : [props.mark],
)

const loading = computed(() => !props.result)
const error = computed(() => props.result?.error)
const data = computed<unknown>(() => (props.result && !props.result.error ? props.result.data : undefined))

// ── the chart form (improve-dashboards design 3) ────────────────────────

/** the viewer's switch: READ ONLY WHERE THE FORM TRIGGER RENDERS — view
 *  mode on a board (opus's G2): the TV board, the single-widget surface
 *  and the builder resolve the document's form, else the family default,
 *  whatever the viewer stored. THE GATE IS LIVE (the code review's F3):
 *  `interactive` flips with zen and the focus surface on these same
 *  instances, so `viewMode` is a computed — leaving a wall kept at tv=1
 *  applies the stored forms, entering zen drops them. Only the board id
 *  is read at setup (the builder's preview cells mount without one, and
 *  without a Pinia; the store handle itself is created once). */
const chartFormsPref = props.dashboardId ? usePref('chart_forms') : null
const viewMode = computed(() => !!props.dashboardId && props.interactive)
/** the stored switch's value (the preference map) */
const forms = computed(() => chartFormsPref?.value.value)
const family = computed(() => familyOf(props.widget.type))
const axis = computed(() => chartAxisOf(props.widget.type, data.value))
const offered = computed(() => formChoices(family.value, axis.value))
const formKey = computed(() => (props.dashboardId ? chartFormKey(props.dashboardId, props.widget.id) : ''))
const storedForm = computed(() =>
  viewMode.value && forms.value && formKey.value && props.project ? storedChartForm(forms.value, props.project, formKey.value) : undefined,
)
/** the RESOLVED form: the preference, else the document's, else the family
 *  default; an unoffered stored form falls to the default */
const form = computed<ChartForm>(() => widgetForm(props.widget, data.value, storedForm.value))
const formLabelNow = computed(() => formLabel(form.value, family.value))
/** the trigger shows exactly where the `...` menu does, and only for a
 *  family with more than one form */
const formTrigger = computed(() => props.interactive && offered.value.length > 1)

const formMenuOpen = ref(false)
const menuEl = ref<HTMLElement | null>(null)

/** the popover's trigger element: TorPopover gives it the panel id + "-t"
 *  (a template ref here would compete with the one v-bind carries) */
function triggerElement(): HTMLElement | null {
  const panelId = menuEl.value?.closest<HTMLElement>('.tor-pop')?.id
  return panelId ? document.getElementById(`${panelId}-t`) : null
}

/** ROVING FOCUS: opening the menu lands on the current form's row */
watch(formMenuOpen, async (open) => {
  if (!open) return
  await nextTick()
  await nextTick()
  focusRow(form.value)
})

function rows(): HTMLButtonElement[] {
  return [...(menuEl.value?.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]') ?? [])]
}

function focusRow(target: ChartForm) {
  const all = rows()
  const el = all.find((b) => b.dataset.form === target) ?? all[0]
  el?.focus()
}

/** the menu's arrow grammar: Down/Up cycle, Home/End jump; Enter and
 *  Space are the button's own click */
function onMenuKey(e: KeyboardEvent) {
  const all = rows()
  const i = all.indexOf(document.activeElement as HTMLButtonElement)
  const move = (to: number) => {
    e.preventDefault()
    all[(to + all.length) % all.length]?.focus()
  }
  if (e.key === 'ArrowDown') move(i + 1)
  else if (e.key === 'ArrowUp') move(i - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(all.length - 1)
}

/** focus leaving the menu (and its trigger) closes it — Tab never
 *  strands an open popover behind */
function onMenuFocusout(e: FocusEvent) {
  const next = e.relatedTarget as Node | null
  if (!next) return
  const trigger = triggerElement()
  if (menuEl.value?.contains(next) || trigger?.contains(next)) return
  formMenuOpen.value = false
}

/** the pick autosaves the preference at once (like every Preference);
 *  the popover closes and returns focus to the trigger */
function pickForm(f: ChartForm) {
  formMenuOpen.value = false
  if (!viewMode.value || !chartFormsPref || !formKey.value || !props.project || f === form.value) return
  chartFormsPref.set(withChartForm(forms.value, props.project, formKey.value, f))
}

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

/** a deep copy of a built option for the renderer's own walks (the TV
 *  scale, the stored override merge): plain objects and arrays copied,
 *  primitives and FUNCTIONS by reference. The builders hand out SHARED
 *  objects on purpose (the label render memo: equal input, the identical
 *  render) — a walk that mutated in place scaled the cached rich styles
 *  on every render and poisoned every later board of the session (the UI
 *  review's F2). */
function cloneOption(v: unknown): unknown {
  if (Array.isArray(v)) return v.map(cloneOption)
  if (v && typeof v === 'object') {
    const out: Record<string, unknown> = {}
    for (const [k, x] of Object.entries(v as Record<string, unknown>)) out[k] = cloneOption(x)
    return out
  }
  return v
}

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
  // axis never rotates its labels there, whatever the display mode.
  // R4.1 (improve-dashboards): useViewport lives at SETUP (below) —
  // called inside this computed its mount hook never registered
  const ctx = { scheme: resolved.value, widthPx: bodyWidth.value, heightPx: bodyHeight.value, display: props.widget.display, compact: compact.value, form: form.value }
  if (form.value === 'table') return null // a real <table> renders instead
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

/** THE COMPACT LAW AT SETUP (design 4, R4.1): the viewport tier is read
 *  once here, so its mount hook registers and `compact` reaches every
 *  builder through the context */
const { compact } = useViewport()

/** the table form's rows (design 3): null unless the resolved form is
 *  the table. The compact tier rides in (the re-check's N3): under levels
 *  its key is the last level, the one that tells the rows apart */
const table = computed<WidgetTableModel | null>(() =>
  form.value === 'table' && props.result && !props.result.error ? widgetTable(props.widget.type, props.result.data, { levelLabels: props.levelLabels, compact: compact.value }) : null,
)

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

/** the table form's run cell links (the same safeHref'd route path) */
function tableRunPath(testrunId: string): string {
  return props.project ? reportRoutePath(props.project, testrunId, projectParams(props.project).spaceId) : ''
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
  // the renderer's own copy: nothing below touches the builders' shared objects
  let base = cloneOption(option.value) as Record<string, unknown>
  if (props.widget.option) {
    try {
      // merged INTO the copy: deepMerge shares every branch the override
      // does not name, so a merge into option.value handed the TV walk
      // the builders' shared objects again
      base = deepMerge(base, sanitizeOption(props.widget.option))
    } catch (e) {
      if (!(e instanceof OptionUnsafeError)) throw e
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
      v-if="titleRow && (solo ? marks.length : (widget.title || marks.length || interactive))"
      class="wtitle"
      :class="{ tools: formTrigger || interactive }"
    >
      <!-- THE SOLO SURFACE (improve-dashboards-2 R7.2): the page's title
           bar names the widget; the card's own title yields -->
      <span
        v-if="!solo"
        class="wtitle-text"
      >{{ widget.title }}</span>
      <!-- the header's marks (§4.2 "Ignores time range", the board's
           "grouped by …", "your view: Lines") — muted, never a status hue;
           visible so nothing is silent. ONE WRAPPER (improve-dashboards-2
           R3.2): at 480 px of tile and up it is display: contents and the
           marks sit inline, yielding (a shrink budget, an ellipsis); under
           480 the tile's container query gives the wrapper its OWN ROW
           under the title, the marks whole (the compact tier's grammar) -->
      <span
        v-if="marks.length"
        class="wmarks"
        data-testid="widget-marks"
      >
        <span
          v-for="m in marks"
          :key="m"
          class="wmark"
          :title="m"
          data-testid="widget-filter-mark"
        >{{ m }}</span>
      </span>
      <!-- THE CHART FORM SWITCH (improve-dashboards design 3): beside the
           ⋯ menu, exactly where it shows. The chart-form glyph + a chevron;
           the popover is a menu of text rows, the current one checked;
           roving focus. VISIBLE AT REST at every tier since
           improve-dashboards-2 (R3.1), its `title` its label: a pointer
           hover names it as a screen reader does. -->
      <span
        v-if="formTrigger || interactive"
        class="wtools"
      >
        <TorPopover
          v-if="formTrigger"
          v-model:open="formMenuOpen"
          kind="menu"
          :label="`Chart forms for ${widget.title || widget.type}`"
          placement="bottom-end"
        >
          <template #trigger="{ props: tp }">
            <!-- ONE click handler (the popover's own — naive-ui calls the
                 trigger's onClick as a function): nothing else binds here -->
            <button
              v-bind="tp"
              type="button"
              class="wform tor-hit"
              :aria-label="`Chart form: ${formLabelNow}`"
              :title="`Chart form: ${formLabelNow}`"
              :data-testid="`widget-form-${widget.id}`"
            >
              <TorIcon
                name="chart-form"
                :size="14"
              />
              <TorIcon
                name="chevron-down"
                :size="12"
              />
            </button>
          </template>
          <div
            ref="menuEl"
            class="wform-menu"
            @keydown="onMenuKey"
            @focusout="onMenuFocusout"
          >
            <button
              v-for="c in offered"
              :key="c.form"
              type="button"
              role="menuitemradio"
              :aria-checked="c.form === form"
              :data-form="c.form"
              :data-testid="`widget-form-${widget.id}-${c.form}`"
              class="wform-item"
              :class="{ current: c.form === form }"
              tabindex="-1"
              @click="pickForm(c.form)"
            >
              <span class="wform-item-label">{{ c.label }}</span>
              <span
                v-if="c.form === form"
                class="wform-check"
                aria-hidden="true"
              ><TorIcon
                name="check"
                :size="12"
              /></span>
            </button>
          </div>
        </TorPopover>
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
            class="wmenu tor-hit"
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
      </span>
    </header>
    <div
      ref="bodyEl"
      class="wbody"
    >
      <p
        v-if="loading"
        class="wstate"
        aria-busy="true"
      >
        Loading the widget…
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
        <!-- R7.1: the scope and the relative time; the absolute rides the
             title. No run behind the value: an empty line, NO title -->
        <span
          class="kpi-sub"
          :title="kpi.title || undefined"
        >{{ kpi.sub }}</span>
      </div>
      <!-- the chart ↔ table swap crossfades at --tor-motion-fast (design
           3); the table wrapper is the body's absolute layer, so the
           leaving chart keeps its flow size under it -->
      <Transition
        v-else
        name="wswap"
      >
        <div
          v-if="table"
          class="wtable-wrap"
          :data-testid="`widget-table-${widget.id}`"
        >
          <table class="wtable">
            <thead>
              <tr>
                <th
                  v-for="c in table?.columns ?? []"
                  :key="c.key"
                  scope="col"
                  :class="{ keep: c.keep }"
                >
                  {{ c.label }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(r, ri) in table?.rows ?? []"
                :key="ri"
              >
                <td
                  v-for="(cell, ci) in r.cells"
                  :key="ci"
                  :class="{ keep: table?.columns[ci]?.keep, 'tor-nums': ci > 0, novalue: r.mutedCells?.includes(ci) }"
                  :title="ci === 0 ? r.cellTitle : undefined"
                >
                  <a
                    v-if="ci === 0 && r.testrunId && project && runLinks.length > 0"
                    :href="safeHref(tableRunPath(r.testrunId))"
                    :title="r.cellTitle"
                    @click.prevent="openRun(r.testrunId!)"
                  >{{ cell }}</a>
                  <!-- a verdict level's value prints through the status
                       anatomy (improve-dashboards-2 R6.4): the dot and the
                       word, never a bare value -->
                  <TorStatusLabel
                    v-else-if="r.statuses?.[ci]"
                    :status="r.statuses[ci]!"
                    :data-testid="`widget-table-status-${widget.id}`"
                  />
                  <template v-else>
                    {{ cell }}
                  </template>
                  <!-- the compact key's parent line (R6.5): the levels
                       above a last-level value that repeats on other rows.
                       A verdict level's part wears the house's status dot
                       before its muted word (improve-stacked-bars-axis-mark
                       design 5); the line is its OWN label (design 4): its
                       parts are the levels above the key, so a muted key
                       cell never mutes them -->
                  <span
                    v-if="ci === 0 && r.cellSub"
                    class="wcell-sub"
                    data-testid="widget-table-key-parents"
                  >
                    <template v-if="r.cellSubParts">
                      <template
                        v-for="(p, pi) in r.cellSubParts"
                        :key="pi"
                      >
                        <span v-if="pi > 0"> › </span>
                        <span class="wcell-part">
                          <span
                            v-if="p.status"
                            class="tor-status-dot"
                            :class="p.status"
                            aria-hidden="true"
                          />{{ p.label }}
                        </span>
                      </template>
                    </template>
                    <template v-else>{{ r.cellSub }}</template>
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <VChart
          v-else-if="finalOption"
          class="chart"
          :option="finalOption ?? undefined"
          :theme="chartTheme"
          autoresize
          @click="onChartClick"
        />
      </Transition>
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
  /* THE TILE IS A NAMED SIZE CONTAINER (improve-dashboards-2 R3.2; the
   * KPI tile's precedent below): the header's marks take their own row by
   * the TILE's inline width, a container query — never a media breakpoint
   * (L8's two tier lines are untouched) */
  container-type: inline-size;
  container-name: widget-tile;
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
  /* the title takes the free space (an empty one is the spacer), so the
   * marks and the tools sit together at the end. A FLOOR (the code
   * review's F7): the title never collapses under 3ch — the marks give
   * way first (their shrink weight is ten times the title's) */
  flex: 1 1 auto;
  min-width: 3ch;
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
/* THE MARKS' SHRINK BUDGET (the code review's F7): before this change a
   widget wore at most one mark; "Ignores …", "grouped by a › b › c" and
   "your view: …" stack now. Each mark may shrink to nothing (an
   ellipsis; the full text rides its title), ten times sooner than the
   title — so the marks never starve the title nor push the tools (flex:
   none) out of a half tile */
.wmark {
  flex: 0 10 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: calc(var(--tor-text-2xs) * var(--tor-dash-scale));
  color: var(--color-text-muted);
  white-space: nowrap;
}
/* the header's tools: the chart form trigger and the ⋯ menu, together
   at the end of the title row */
/* THE MARKS' WRAPPER (R3.2): at 480 px of tile and up it IS the title
   row — display: contents, so each mark is a flex item of the header with
   its shrink budget. The row by tile width sits at the bottom of this
   block, in the tile's container query. */
.wmarks {
  display: contents;
}
.wtools {
  flex: none;
  align-self: center;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  margin-left: 8px;
}
/* the ⋯ menu's reveal (improve-dashboards design 3): hidden at rest,
   shown on hover and focus-within from 1024 up; always visible below
   1024 (no hover on touch) — the rule at the bottom of this block. THE
   FORM TRIGGER SHARES THE BOX AND NOT THE REVEAL (improve-dashboards-2
   R3.1): visible at rest at every tier, opacity 1 — the owner's own ask
   was invisible on a board at rest from 1024 up (DSH-4). */
.wmenu,
.wform {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out),
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.wmenu {
  opacity: 0;
}
/* always reachable: hover/focus-within reveals, keyboard focus keeps it */
.widget:hover .wmenu,
.widget:focus-within .wmenu,
.wmenu:focus-visible {
  opacity: 1;
}
/* the form trigger wears TWO glyphs (the chart-form glyph and a chevron):
   the menu's 24px height, a width that fits both */
.wform {
  width: auto;
  min-width: 24px;
  padding: 0 3px;
  opacity: 1;
}
.wmenu:hover,
.wmenu:focus-visible,
.wform:hover,
.wform:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
@media (max-width: 1023px) {
  .wmenu {
    opacity: 1;
  }
}
/* THE STANDING FLOOR at coarse pointer (the UI review's F-3): an
   icon-only square trigger narrower than 44 stands 44 WIDE as well as
   44 tall (the STYLEGUIDE's a11y floors line; the grouping add
   trigger's precedent). Both controls wear .tor-hit — its inset spans
   the control's own width — so the BOX grows here and the hit follows:
   the pair sits 2px apart in .wtools as flex siblings, side by side,
   never overlapping. */
@media (pointer: coarse) {
  .wmenu,
  .wform {
    min-width: 44px;
    min-height: 44px;
  }
  /* the header's own 8px top padding clipped the control's upper inset
     (the card's overflow hides it) and the body, the header's next
     sibling, covered the lower: the 44px box takes the row's whole height
     from the card's edge, the title centred on it (the re-check's I3:
     the tap reached 32px, never 44). SCOPED to the headers that carry
     the tools row (`.tools`, the condition `.wtools` renders by): a
     tool-less header — the TV board's, the solo widget page's — has no
     44px box to make room for and keeps its landed 8px (the final
     review's F4: the TV title sat 1px from the card's top edge) */
  .wtitle.tools {
    padding-top: 0;
    align-items: center;
  }
}
/* THE MARKS' ROW BY TILE WIDTH (R3.2): under 480 px of tile the header is
   a two-column grid — the title and the tools on the first line, the
   marks' wrapper spanning both columns on the second — and the marks are
   whole (they wrap, never ellipsize; the full text rides each title).
   The row is the compact tier's grammar (the UI review's F8: two marks
   erased the title on a 364 px tile), now keyed on the TILE's width, not
   on the viewport: a six-column tile at 1440 measures 292 px (the
   spec's scenario) and takes the row there too. */
@container widget-tile (width < 480px) {
  .wtitle {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    column-gap: 8px;
    row-gap: 4px;
    align-items: center;
  }
  .wmarks {
    display: flex;
    grid-column: 1 / -1;
    grid-row: 2;
    flex-wrap: wrap;
    gap: 4px 6px;
  }
  .wmarks .wmark {
    flex: 0 0 auto;
    overflow: visible;
  }
}
/* the form menu's rows: text, one per form, the current one checked;
   focus rings come from base.css's rule (never a component ring) */
.wform-menu {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 168px;
}
.wform-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-4);
  min-height: 28px;
  padding: 0 var(--tor-space-2);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  cursor: pointer;
}
.wform-item:hover,
.wform-item:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.wform-item.current {
  color: var(--color-text-primary);
  font-weight: 600;
}
.wform-check {
  color: var(--color-text-muted);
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
/* the chart ↔ table swap (design 3): an opacity crossfade at the fast
   motion token (zeroed under reduced motion) */
.wswap-enter-active,
.wswap-leave-active {
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.wswap-enter-from,
.wswap-leave-to {
  opacity: 0;
}
/* THE TABLE FORM (design 3): a real table scrolling INSIDE the widget
   body (never the page); the key column stays put when it scrolls
   sideways, the header when it scrolls down */
.wtable-wrap {
  position: absolute;
  inset: 0;
  overflow: auto;
}
.wtable {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.wtable th,
.wtable td {
  padding: 2px var(--tor-space-3);
  text-align: right;
  white-space: nowrap;
}
/* the no value group's key cell: muted text that reads "no value" (never
   colour alone) */
.wtable td.novalue {
  color: var(--color-text-muted);
}
.wtable th:first-child,
.wtable td:first-child {
  position: sticky;
  left: 0;
  text-align: left;
  background: var(--color-bg-primary);
}
.wtable th {
  position: sticky;
  top: 0;
  z-index: 1;
  background: var(--color-bg-primary);
  color: var(--color-text-muted);
  /* the one form of a column head (openspec fix-tables-rest, R3; the size
     and the colour are the .wtable's and this rule's; the weight joins
     Milestones' 500): the padding, the band and the sticky are the host's */
  font-weight: 500;
}
.wtable th:first-child {
  z-index: 2;
}
.wtable a {
  color: var(--color-link-text);
  text-decoration: none;
}
.wtable a:hover {
  text-decoration: underline;
}
/* the compact key's parent line (improve-dashboards-2 R6.5): the levels
   above a repeating last-level value, muted, on the key's second line */
.wcell-sub {
  display: block;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
/* the parent line's parts (improve-stacked-bars-axis-mark design 5): a
   verdict level's part carries the house's status dot before its muted
   word, one house gap between them (the dot's own class keeps every
   status hue and the no-results ring) */
.wcell-part {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1);
}
/* below 640 the table keeps three columns: the key, the total, the rate */
@media (max-width: 640px) {
  .wtable th:not(.keep),
  .wtable td:not(.keep) {
    display: none;
  }
  /* the key stays WHOLE (under levels it is the last level, the one that
     tells the rows apart: the re-check's N3), so when the three columns run
     past the tile the two headers yield a line instead ("Test / runs",
     "Pass / rate"): a column takes its one-line width when the tile has
     room, and wraps only when it has not */
  .wtable th:not(:first-child) {
    white-space: normal;
  }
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
