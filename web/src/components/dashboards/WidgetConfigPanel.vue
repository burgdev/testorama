<script setup lang="ts">
/**
 * WidgetConfigPanel (add-dashboard-refactoring §3.4, slice C): the
 * per-widget guided config. Changes from the old inline panel:
 *
 * - Filter: TorFilter (the one filter component, block layout, with the
 *   RSQL text mode) instead of a bare RSQL input, plus the read-only
 *   "Also filtered by" line listing the dashboard's pinned filters so
 *   authors see the composition (§4).
 * - Group by: an NSelect fed by the testRun registry keys plus
 *   label.<kind> from the project's label-kinds API (never free text).
 * - Display (doc v2): the chart FORM (improve-dashboards design 3: the
 *   author's default, the viewer's switch wins over it), x-axis labels,
 *   run label, legend — stored as widget.display and read by the chart
 *   builders / lib/chartForms.ts.
 * - Every change emits `change` — the grid editor debounces the
 *   in-place preview re-fetch at 400ms (§3.4). The widget rides a
 *   defineModel (two-way): the panel mutates the DRAFT object the
 *   parent owns (the draft composable's working copy).
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { KPI_METRICS, runLabelSpec } from '@/lib/dashboardCharts'
import { chartAxisOf, familyOf, formChoices } from '@/lib/chartForms'
import type { DashboardFilterVar, LabelKind, Widget, WidgetDisplay } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorFilter from '@/components/filter/TorFilter.vue'

const widget = defineModel<Widget>({ required: true })

const props = defineProps<{
  /** the dashboard's pinned RSQL (§4: the read-only composition line) */
  pinnedFilters?: string
  quickVars?: DashboardFilterVar[]
}>()
const emit = defineEmits<{ change: [] }>()

// ── the TorFilter binding (block layout + picker) ────────────
const filter = computed({
  get: () => widget.value.query.filters ?? '',
  set: (v: string) => {
    widget.value.query.filters = v || undefined
    emit('change')
  },
})

/** pinned chips for the read-only composition line (§4) */
const pinnedChips = computed(() => (props.pinnedFilters ?? '').split(';').map((s) => s.trim()).filter(Boolean))

// ── group-by: registry keys + label kinds (never free text) ───────────

/** the chartable testRun registry keys (string/vocab kinds) */
const REGISTRY_KEYS = [
  { value: 'verdict', label: 'verdict' },
  { value: 'lifecycle', label: 'lifecycle' },
  { value: 'build_name', label: 'build.name' },
  { value: 'external_ref', label: 'external ref' },
  { value: 'group', label: 'project (group)' },
]

const route = useRoute()
const projectForKinds = computed(() => (route.params.project as string) ?? '')
const labelKinds = ref<LabelKind[]>([])
onMounted(async () => {
  try {
    const res = await api<{ data?: LabelKind[] }>(`/api/v1/projects/${encodeURIComponent(projectForKinds.value)}/settings/label-kinds`)
    labelKinds.value = (res.data ?? []).filter((k) => !k.hidden && k.status !== 'draft')
  } catch {
    /* the select falls back to the registry keys alone */
  }
})

const groupOptions = computed(() => {
  const isResults = widget.value.query.source === 'results'
  const kinds = labelKinds.value.map((k) => ({
    value: `label.${k.kind}`,
    label: k.displayName && k.displayName !== k.kind ? `${k.displayName} (label.${k.kind})` : `label.${k.kind}`,
  }))
  return isResults
    ? [{ type: 'group' as const, label: 'Label kinds', key: 'labels', children: kinds }]
    : [
        { type: 'group' as const, label: 'TestRun keys', key: 'reg', children: REGISTRY_KEYS.map((k) => ({ ...k })) },
        { type: 'group' as const, label: 'Label kinds (results source)', key: 'labels', children: kinds },
      ]
})

// ── display (doc v2, §3.4): the three display selects ─────────────────

const XLABEL_MODES = [
  { value: 'auto', label: 'Auto' },
  { value: 'horizontal', label: 'Horizontal' },
  { value: 'angled', label: 'Angled 45°' },
  { value: 'vertical', label: 'Vertical' },
]
const RUNLABEL_MODES = [
  { value: 'auto', label: 'Auto' },
  { value: 'name', label: 'Name (full title)' },
  { value: 'short-name', label: 'Short name (#N)' },
  { value: 'short-id', label: 'Short id (RUN-…)' },
  { value: 'sequence', label: 'Sequence (build #)' },
  { value: 'date', label: 'Date' },
]
const LEGEND_MODES = [
  { value: 'auto', label: 'Auto' },
  { value: 'show', label: 'Show' },
  { value: 'hide', label: 'Hide' },
]
const IGNORE_LAYERS: { value: IgnoreLayer; label: string }[] = [
  { value: 'vars', label: 'Quick filters' },
  { value: 'adhoc', label: 'Ad-hoc filter' },
  { value: 'time', label: 'Time range' },
]

/** the author's default form (improve-dashboards design 3): the forms
 *  the widget's family offers on its natural axis (a run trend's time
 *  axis here — the builder knows no board grouping; under one, the
 *  viewer's resolution falls to the default for an unoffered form) */
const formOptions = computed(() =>
  formChoices(familyOf(widget.value.type), chartAxisOf(widget.value.type, undefined)).map((c) => ({ value: c.form, label: c.label })),
)

function displayIsEmpty(d: WidgetDisplay): boolean {
  return !d.xLabels && !d.runLabel && !d.runLabelDate && !d.legend && !d.form
}

function setDisplay(key: keyof WidgetDisplay, v: string | null) {
  if (!widget.value.display) widget.value.display = {}
  widget.value.display[key] = (v ?? undefined) as never
  if (displayIsEmpty(widget.value.display)) {
    widget.value.display = undefined
  }
  emit('change')
}

// run label (add-run-identity-labels): the stored mode may be a legacy
// value (title/title+date) or the new identity vocabulary — the select
// always shows the normalized identity; the date checkbox composes
// ("#25 · Nov 8"). Auto and Date decide their own date handling, so
// picking them clears the checkbox.
const runLabelView = computed(() => runLabelSpec(widget.value.display?.runLabel)?.identity ?? null)
const runLabelDateView = computed(
  () =>
    !!(runLabelSpec(widget.value.display?.runLabel)?.withDate || widget.value.display?.runLabelDate) &&
    runLabelView.value !== null &&
    runLabelView.value !== 'date',
)
function setRunLabel(v: string | null) {
  setDisplay('runLabel', v)
  if (!v || v === 'auto' || v === 'date') setDisplay('runLabelDate', null)
}
function toggleRunLabelDate(e: Event) {
  if (!widget.value.display) widget.value.display = {}
  widget.value.display.runLabelDate = (e.target as HTMLInputElement).checked || undefined
  if (displayIsEmpty(widget.value.display)) {
    widget.value.display = undefined
  }
  emit('change')
}

/** the display value for an NSelect (null = Auto/unset) */
function dispVal(key: keyof WidgetDisplay): string | null {
  return (widget.value.display?.[key] as string | undefined) ?? null
}

type IgnoreLayer = 'vars' | 'adhoc' | 'time'
const ignores = computed<IgnoreLayer[]>(() => widget.value.query.ignoreDashboardFilters ?? [])
function toggleIgnore(layer: IgnoreLayer) {
  const cur = new Set<IgnoreLayer>(ignores.value)
  if (cur.has(layer)) cur.delete(layer)
  else cur.add(layer)
  widget.value.query.ignoreDashboardFilters = cur.size ? [...cur] : undefined
  emit('change')
}
</script>

<template>
  <div
    class="cfg"
    data-testid="widget-config"
  >
    <h3 class="cfg-title">
      Widget
      <span class="cfg-type tor-mono">{{ widget.type }}</span>
    </h3>

    <label class="f">
      <span>Title</span>
      <input
        v-model="widget.title"
        type="text"
        maxlength="80"
        data-testid="config-title"
        @change="emit('change')"
      >
    </label>

    <div class="f">
      <span>Filter (the dashboard layers compose on top)</span>
      <TorFilter
        :filter="filter"
        :context="widget.query.source === 'results' ? 'dashboard-results' : 'dashboard'"
        layout="block"
        :project="projectForKinds"
        data-testid="config-filters"
        @update:filter="filter = $event"
      />
    </div>
    <p
      v-if="pinnedChips.length"
      class="also"
      data-testid="config-pinned-line"
    >
      <TorIcon
        name="lock"
        :size="12"
      />
      Also filtered by
      <code
        v-for="c in pinnedChips"
        :key="c"
        class="tor-mono also-chip"
      >{{ c }}</code>
      (fixed by the dashboard author)
    </p>

    <label
      v-if="widget.type === 'counts-bar'"
      class="f"
    >
      <span>Group by</span>
      <NSelect
        :value="widget.query.groupBy ?? null"
        :options="groupOptions"
        size="small"
        :menu-props="{ class: 'tor-dashcfg-menu' }"
        filterable
        placeholder="Pick a key"
        data-testid="config-groupby"
        @update:value="(v: string) => { widget.query.groupBy = v; emit('change') }"
      />
    </label>

    <label class="f">
      <span>Source</span>
      <NSelect
        :value="widget.query.source"
        :options="[
          { label: 'runs', value: 'runs' },
          { label: 'results', value: 'results', disabled: widget.type !== 'counts-bar' },
          { label: 'metrics', value: 'metrics', disabled: widget.type !== 'metric-line' },
        ]"
        size="small"
        :menu-props="{ class: 'tor-dashcfg-menu' }"
        data-testid="config-source"
        @update:value="(v: string) => { widget.query.source = v as Widget['query']['source']; emit('change') }"
      />
    </label>

    <label
      v-if="widget.type === 'metric-line' || widget.type === 'kpi'"
      class="f"
    >
      <span>{{ widget.type === 'kpi' ? 'Metric' : 'Metric series name' }}</span>
      <input
        v-if="widget.type === 'metric-line'"
        v-model="widget.query.metric"
        class="tor-mono"
        type="text"
        maxlength="128"
        placeholder="duration_ms"
        data-testid="config-metric"
        @change="emit('change')"
      >
      <NSelect
        v-else
        :value="widget.query.metric"
        :options="KPI_METRICS"
        size="small"
        :menu-props="{ class: 'tor-dashcfg-menu' }"
        data-testid="config-kpi"
        @update:value="(v: string) => { widget.query.metric = v; emit('change') }"
      />
    </label>

    <label class="f">
      <span>Window: last N runs</span>
      <input
        :value="widget.query.window?.limit ?? ''"
        type="number"
        min="1"
        max="500"
        placeholder="30"
        data-testid="config-limit"
        @change="widget.query.window = { ...widget.query.window, limit: Number(($event.target as HTMLInputElement).value) || undefined }; emit('change')"
      >
    </label>

    <fieldset class="f display">
      <legend>Display</legend>
      <!-- THE FORM (improve-dashboards design 3): the author's default —
           the forms the widget's family offers; viewers switch it per
           board (the chart_forms preference) and their switch wins -->
      <label
        v-if="formOptions.length > 1"
        class="f"
      >
        <span>Form</span>
        <NSelect
          :value="widget.display?.form ?? null"
          :options="formOptions"
          size="small"
          :menu-props="{ class: 'tor-dashcfg-menu' }"
          clearable
          :placeholder="`Default (${formOptions[0]?.label ?? 'bars'})`"
          data-testid="config-form"
          @update:value="(v: string | null) => setDisplay('form', v)"
        />
      </label>
      <label class="f">
        <span>X-axis labels</span>
        <NSelect
          :value="dispVal('xLabels')"
          :options="XLABEL_MODES"
          size="small"
          :menu-props="{ class: 'tor-dashcfg-menu' }"
          data-testid="config-xlabels"
          @update:value="(v: string | null) => setDisplay('xLabels', v)"
        />
      </label>
      <label class="f">
        <span>Run label</span>
        <NSelect
          :value="runLabelView"
          :options="RUNLABEL_MODES"
          size="small"
          :menu-props="{ class: 'tor-dashcfg-menu' }"
          data-testid="config-runlabel"
          @update:value="setRunLabel"
        />
      </label>
      <div class="f runlabel-date">
        <span>Label composition</span>
        <label
          class="ignore-row tor-hit"
          :class="{ muted: runLabelView === null || runLabelView === 'date' }"
        >
          <input
            type="checkbox"
            :checked="runLabelDateView"
            :disabled="runLabelView === null || runLabelView === 'date'"
            data-testid="config-runlabel-date"
            @change="toggleRunLabelDate"
          >
          Append date/time ("#25 · Nov 8")
        </label>
      </div>
      <label class="f">
        <span>Legend</span>
        <NSelect
          :value="dispVal('legend')"
          :options="LEGEND_MODES"
          size="small"
          :menu-props="{ class: 'tor-dashcfg-menu' }"
          data-testid="config-legend"
          @update:value="(v: string | null) => setDisplay('legend', v)"
        />
      </label>
    </fieldset>

    <fieldset class="f display">
      <legend>Ignore dashboard filters</legend>
      <div
        class="ignore-rows"
        role="group"
        aria-label="Ignore dashboard filters"
      >
        <label
          v-for="l in IGNORE_LAYERS"
          :key="l.value"
          class="ignore-row tor-hit"
        >
          <input
            type="checkbox"
            :checked="ignores.includes(l.value)"
            :data-testid="`config-ignore-${l.value}`"
            @change="toggleIgnore(l.value)"
          >
          {{ l.label }}
        </label>
      </div>
      <p class="hint">
        Pinned filters cannot be ignored: they define what this board is.
      </p>
    </fieldset>
  </div>
</template>

<style scoped>
.cfg {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.cfg-title {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 8px;
}
.cfg-type {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  padding: 1px 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.f {
  display: flex;
  flex-direction: column;
  gap: 4px;
  border: 0;
  padding: 0;
  margin: 0;
}
.f > span,
.display legend {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.display {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
}
.display legend {
  padding: 0;
  font-weight: 600;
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
.also {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.also-chip {
  padding: 1px 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  color: var(--color-text-secondary);
}
.ignore-rows {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.ignore-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.hint {
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.runlabel-date .muted {
  color: var(--color-text-muted);
  cursor: default;
}
/* under a finger a checkbox's line is the control and takes the box floor,
   44 tall (openspec fix-touch-floors-rest, lot 4): the rows stand 4 px
   apart, and on a 34 px line the label's band reached 5 px into the next
   row's own, so each answered 38. The label keeps `tor-hit` (every
   checkbox's label wears it); on a 44 px box its band reaches nowhere */
@media (pointer: coarse) {
  .ignore-row {
    min-height: 44px;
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
  .tor-dashcfg-menu .n-base-select-option {
    min-height: 44px;
  }
}
</style>
