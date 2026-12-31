<script setup lang="ts">
/**
 * DashboardFilterBar (add-dashboard-refactoring §4, slice C): the
 * board's filter bar — the pinned chips (lock glyph, author-fixed), the
 * quick-filter dropdown chips (≤ 6 author-declared menus whose values
 * come from the facets query, scoped by the pinned filter), the + Filter
 * ad-hoc popover (the one TorFilter), the time-range picker, and Reset
 * when the viewer deviated from defaults.
 *
 * ON THE ANATOMY (openspec add-ui-page-anatomy, task 3.C, step 3; DESIGN
 * md "Page anatomy", Board): the component wraps ITSELF in a
 * TorFilterBar (the wrapper lives in this template, so the bar is one
 * bar in view mode under the TorPageHeader and in edit mode under the
 * builder's edit bar): the chips row, which carries the one TorFilter,
 * is the bar's SEARCH row (L28: a TorFilter sits inside a TorFilterBar),
 * and the board grouping (Group by) sits at that row's RIGHT END: the
 * bar is ONE row (the dashboards delta's letter, "as one row directly
 * under the header"; design 1's Board line), the way add-dashboard-
 * refactoring §4.1 had it. THE GROUPING MOVED TO THE QUICK SLOT
 * (improve-dashboards design 1; DESIGN.md "Page anatomy": Group by in
 * the `quick` slot): the level chips need the quick row's room (three
 * chips, the add button and the starred quick chips), so the search row
 * keeps the filters alone and the quick row carries TorGroupLevels —
 * the opus UI review's one-row ruling stands for the FILTERS, and the
 * grouping is the quick row's one tenant. The edit surface's own
 * pickers (the settings panel's search, the widget picker) are not page
 * filters and are not wrapped (design 9).
 *
 * THE BOARD'S OWN GROUPING (improve-dashboards design 1): a document may
 * declare `groupBy`, the author's default. The URL's non-empty
 * ?group_by= wins; removing the last level of a board that declares one
 * writes an EMPTY group_by (the quick vars' write law — an explicit
 * clear, a deviation, Reset returns to the document's) and `reset()`
 * alone deletes the key. Reset also clears the viewer's chart forms for
 * THIS board (design 3).
 *
 * Selections live in the URL (?v.<key>=, ?filter=, ?from/&to=) so a
 * filtered board is shareable; composition into widget queries happens
 * client-side in lib/dashboardFilters.ts (the server boundary still
 * ANDs on top — a filter can never widen it).
 *
 * The bar collapses to a single + Filter control when the board
 * declares nothing and nothing ad-hoc is applied (§4.1). In edit mode
 * (editable) the ad-hoc popover offers Pin to dashboard.
 *
 * THE THREE POPOVERS RIDE TorPopover (law L38,
 * fix-a11y-floors-and-popovers): a variable's values (a dialog named
 * "Values for <variable>", its values loading when it opens), the ad hoc
 * filter ("Add a filter") and the time range ("Time range"). Through the
 * primitive each answers the keyboard as every popover does (Escape
 * returns to the trigger, Tab in and out, focus leaving closes) and the
 * siblings-replace rule holds for the keyboard too (one of the bar's
 * popovers at a time: `openVar` names the one open variable). The
 * panels' surface is `.tor-pop`'s.
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import { usePref } from '@/stores/prefs'
import { chartFormKey, clearBoardForms, storedChartForm, viewMark } from '@/lib/chartForms'
import {
  deviatesFromDefault,
  MILESTONE_FILTER_KEY,
  MILESTONE_TOKEN_OPTIONS,
  selectionFromQuery,
  type FilterSelection,
  type MilestoneTokenOption,
} from '@/lib/dashboardFilters'
import { fromRsqlChains, isChip, toRsqlChains, tokenToRsql } from '@/lib/rsql'
import type { DashboardDoc, FacetValue } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import TorGroupLevels from '@/components/filter/TorGroupLevels.vue'

const props = defineProps<{
  project: string
  doc: DashboardDoc
  /** edit mode: the ad-hoc popover offers "Pin to dashboard" (§4.1) */
  editable?: boolean
  /** quick favorite chips in the row (fix-filter-unification §4.1);
   * off on the bare TV board (kiosk, no interaction) */
  quickChips?: boolean
}>()
const emit = defineEmits<{
  changed: [selection: FilterSelection]
  pin: [rsql: string]
}>()

const route = useRoute()
const router = useRouter()

const filters = computed(() => props.doc.filters ?? {})
const vars = computed(() => filters.value.vars ?? [])
const pinned = computed(() => (filters.value.pinned ?? '').trim())

/** the selection from the URL (with var defaults applied) */
const selection = computed<FilterSelection>(() => selectionFromQuery(route.query as Record<string, unknown>, props.doc))
/** Reset shows for a filter deviation OR a "your view" form (opus's G5):
 *  both return to the board's defaults */
const deviated = computed(() => deviatesFromDefault(selection.value, props.doc) || formsOverridden.value)

/** does the bar carry ANY content? (collapsed = only + Filter, §4.1) */
const hasContent = computed(
  () => Boolean(pinned.value || vars.value.length || filters.value.time || selection.value.adhoc || deviated.value),
)

watch(selection, (s) => emit('changed', s), { immediate: true, deep: true })

/** one URL write per change (router.replace keeps history clean) */
function setQuery(mutate: (q: Record<string, unknown>) => void) {
  const q: Record<string, unknown> = { ...route.query }
  mutate(q)
  // SAFETY: only strings/numbers/undefined are ever written into q
  void router.replace({ query: q as Record<string, string | number | undefined> })
}

/** THE BOARD GROUPING (overhaul-grouping task 5; improve-dashboards
 *  design 1): TorGroupLevels in the quick slot, writing ?group_by= — the
 *  groupable widgets re-bucket to follow it (composeWidgetQuery). */
const groupBy = computed(() => selection.value.groupBy ?? '')
function setGroupBy(v: string) {
  setQuery((q) => {
    if (v) q.group_by = v
    // the quick vars' write law: the last level leaving a board that
    // DECLARES a grouping is an explicit clear (Reset returns to it);
    // a board without one simply drops the key
    else if (docGroupBy.value) q.group_by = ''
    else delete q.group_by
  })
}
const docGroupBy = computed(() => (props.doc.groupBy ?? '').trim())

/** the viewer's chart-form switch (improve-dashboards design 3): read
 *  only in VIEW mode on a known board (opus's G2: the builder shows the
 *  author's forms; an unsaved draft has no row id) */
const dashboardId = computed(() => (route.params.dashboardId as string | undefined) ?? '')
const chartForms = dashboardId.value && !props.editable ? usePref('chart_forms') : null

/** opus's G5: Reset SHOWS while any widget of the board wears the "your
 *  view" mark — the viewer's stored form resolves differently from the
 *  document's — not only when the filters deviate. (The widget's axis
 *  is unknown before its data: a run trend's resting axis is time, the
 *  resolution the renderer starts from.) */
const formsOverridden = computed(() => {
  if (!chartForms || !props.project || !dashboardId.value) return false
  return (props.doc.widgets ?? []).some((w) =>
    !!viewMark(w, storedChartForm(chartForms.value.value, props.project, chartFormKey(dashboardId.value, w.id)), undefined, true),
  )
})

function reset() {
  // the board's forms return to their documents (design 3: Reset clears
  // the viewer's forms for THAT board only)
  if (chartForms && dashboardId.value) {
    chartForms.set(clearBoardForms(chartForms.value.value, props.project, dashboardId.value))
  }
  setQuery((q) => {
    for (const v of vars.value) delete q[`v.${v.key}`]
    delete q.filter
    delete q.group_by
    delete q.from
    delete q.to
  })
}

// ── pinned chips (§4.1): lock glyph, muted, never removable ────────────

interface PinnedChip { key: string; op: string; values: string; raw?: string }
const pinnedChips = computed<PinnedChip[]>(() => {
  if (!pinned.value) return []
  const chains = fromRsqlChains(pinned.value)
  const chips: PinnedChip[] = []
  for (const chain of chains) {
    for (const t of chain) {
      if (isChip(t)) chips.push({ key: t.key, op: t.op, values: t.value })
      else {
        const text = tokenToRsql(t) // brackets and unknown shapes ride verbatim
        chips.push({ key: text, op: '', values: '', raw: text })
      }
    }
  }
  return chips
})

// ── quick filters (§4.1): dropdown chips fed by the facets query ───────

const openVar = ref<string | null>(null)
/** the variable popover's v-model (one per var; the bar holds one open):
 *  opening names the variable and loads its values (the facets query),
 *  closing clears the name */
function setVarOpen(key: string, open: boolean) {
  openVar.value = open ? key : null
  if (open) void loadVarValues(key)
}
const varValues = ref<Record<string, FacetValue[]>>({})
const varLoading = ref<Record<string, boolean>>({})
const varError = ref<Record<string, string>>({})

/** the milestone var (add-analytics-foundations §4) serves the fixed
 *  @current/@previous token menu — the RSQL field is live (composed
 *  like every var layer in composeWidgetQuery) but its EXISTS shape
 *  cannot histogram through the facets endpoint, and milestone NAME
 *  lists would need the not-yet-mounted milestones routes. Tokens
 *  resolve server-side at apply time; names stay the builders'
 *  territory (the popover says so). */
const isMilestoneVar = (key: string) => key === MILESTONE_FILTER_KEY

async function loadVarValues(key: string) {
  if (isMilestoneVar(key) || varValues.value[key] || varLoading.value[key]) return
  varLoading.value = { ...varLoading.value, [key]: true }
  try {
    const params = new URLSearchParams({ facet: key })
    if (pinned.value) params.set('filter', pinned.value)
    const res = await api<{ data?: { values?: FacetValue[] } }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/facets?${params.toString()}`,
    )
    varValues.value = { ...varValues.value, [key]: res.data?.values ?? [] }
  } catch (err) {
    varError.value = { ...varError.value, [key]: (err as Error).message }
  } finally {
    varLoading.value = { ...varLoading.value, [key]: false }
  }
}

function toggleVarValue(key: string, value: string, multi: boolean) {
  const cur = selection.value.vars[key] ?? []
  let next: string[]
  if (multi) next = cur.includes(value) ? cur.filter((v) => v !== value) : [...cur, value]
  else next = cur.includes(value) ? [] : [value]
  setQuery((q) => {
    q[`v.${key}`] = next.join(',')
  })
}

function varLabel(v: { key: string; label?: string }): string {
  return v.label || v.key
}

/** the token menu's display name for a selected value ('@current' →
 *  'Current milestone') so the chip reads product copy, not wire text */
function milestoneTokenLabel(value: string): string {
  const t: MilestoneTokenOption | undefined = MILESTONE_TOKEN_OPTIONS.find((o) => o.value === value)
  return t?.label ?? value
}

/** the chip's value summary: tokens read their labels, everything else
 *  the raw selection */
function varSummary(v: { key: string; label?: string }): string {
  const sel = selection.value.vars[v.key] ?? []
  if (!sel.length) return 'All'
  if (isMilestoneVar(v.key)) return sel.map(milestoneTokenLabel).join(', ')
  return sel.join(', ')
}

// ── + Filter: the ad-hoc popover (the one TorFilter) ────────────────

const adhocOpen = ref(false)
const adhocDraft = ref('')
watch(adhocOpen, (open) => {
  if (open) adhocDraft.value = selection.value.adhoc
})
function applyAdhoc(rsql: string) {
  adhocDraft.value = rsql
}
function commitAdhoc() {
  adhocOpen.value = false
  setQuery((q) => {
    if (adhocDraft.value.trim()) q.filter = adhocDraft.value.trim()
    else delete q.filter
  })
}
function pinAdhoc() {
  if (adhocDraft.value.trim()) emit('pin', adhocDraft.value.trim())
  adhocOpen.value = false
}

// ── quick favorite chips (fix-filter-unification §4.1): inside the 40px
// row, behind a hairline divider, before + Filter — one filter row per
// board, no second row. The chips toggle against pinned + ad-hoc ANDed,
// but a click writes only the AD-HOC lane (the pinned filter is
// author-fixed and never widened by a viewer click).

const pinnedComposite = computed(() => {
  const parts = [pinned.value, selection.value.adhoc].filter(Boolean)
  return parts.join(';')
})
function applyQuickChip(v: string) {
  let next = v
  for (const chain of fromRsqlChains(pinned.value)) {
    const raw = toRsqlChains([chain])
    next = next.split(raw).join('')
  }
  next = next.replace(/^[;,]+|[;,]+$/g, '').replace(/;{2,}/g, ';').replace(/,{2,}/g, ',')
  setQuery((q) => {
    if (next.trim()) q.filter = next.trim()
    else delete q.filter
  })
}

// ── the time-range picker (§4.1) ───────────────────────────────────────

const timeOpen = ref(false)
const MS = { h24: 24 * 3600_000, d7: 7 * 24 * 3600_000, d30: 30 * 24 * 3600_000, d90: 90 * 24 * 3600_000 }
function setTimeRange(range: '24h' | '7d' | '30d' | '90d' | 'all') {
  timeOpen.value = false
  const now = Date.now()
  setQuery((q) => {
    if (range === 'all') {
      q.from = 0
      q.to = now
    } else {
      q.from = now - MS[range === '24h' ? 'h24' : range === '7d' ? 'd7' : range === '30d' ? 'd30' : 'd90']
      q.to = now
    }
  })
}
function setCustom(from?: string, to?: string) {
  const f = from ? new Date(from).getTime() : undefined
  const t = to ? new Date(to).getTime() : undefined
  setQuery((q) => {
    if (f) q.from = f
    else delete q.from
    if (t) q.to = t
    else delete q.to
  })
}

const timeSummary = computed(() => {
  const from = selection.value.from
  const to = selection.value.to
  if (!from && !to) return ''
  const fmt = (ms: number) => new Date(ms).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
  if (from && to) return `${fmt(from)} to ${fmt(to)}`
  if (from) return `since ${fmt(from)}`
  return `until ${fmt(to ?? Date.now())}`
})
</script>

<template>
  <TorFilterBar
    class="fbarwrap"
    :class="{ collapsed: !hasContent }"
    label="Board filters"
    data-testid="dashboard-filter-bar"
  >
    <!-- THE ONE ROW (the Board anatomy): the chips row, carrying the one
         TorFilter in its + Filter popover (L28: inside this bar), then
         Group by at the row's right end (no quick row: the delta's
         letter, "as one row directly under the header") -->
    <!-- THE QUICK SLOT (improve-dashboards design 1): the grouping in
         levels — the chips, the add button, the starred quick chips -->
    <template #quick>
      <TorGroupLevels
        :model-value="groupBy"
        context="dashboard"
        :project="project"
        testid="board-group-by"
        :compact="false"
        @update:model-value="setGroupBy"
      />
    </template>
    <template #search>
      <div class="fbar">
        <!-- pinned chips: lock glyph, muted, fixed by the author -->
        <span
          v-for="(c, i) in pinnedChips"
          :key="`p${i}`"
          class="chip pinned"
          title="Fixed by the dashboard author"
          data-testid="filter-pinned-chip"
        >
          <TorIcon
            name="lock"
            :size="12"
          />
          <span class="tor-mono">{{ c.raw || `${c.key} ${c.values}` }}</span>
        </span>

        <!-- quick-filter dropdown chips (≤ 6, values from the facets query) -->
        <TorPopover
          v-for="v in vars"
          :key="v.key"
          :open="openVar === v.key"
          kind="dialog"
          :label="`Values for ${varLabel(v)}`"
          placement="bottom-start"
          @update:open="(open: boolean) => setVarOpen(v.key, open)"
        >
          <template #trigger="{ props }">
            <button
              v-bind="props"
              class="chip qvar tor-hit"
              :class="{ active: (selection.vars[v.key] ?? []).length > 0 }"
              type="button"
              :data-testid="`filter-var-${v.key}`"
            >
              {{ varLabel(v) }}:
              <span class="qval">{{ varSummary(v) }}</span>
              <TorIcon
                name="chevron-down"
                :size="12"
              />
            </button>
          </template>
          <!-- the milestone var's token menu (§4): the fixed @current/@previous
               options — server-resolved at apply time; no facets call, no name
               list (names/aliases are the builders' RSQL, the hint says so) -->
          <div
            v-if="isMilestoneVar(v.key)"
            class="var-pop"
            :data-testid="`filter-var-pop-${v.key}`"
          >
            <p class="var-title">
              {{ varLabel(v) }}
            </p>
            <ul class="var-list">
              <li
                v-for="opt in MILESTONE_TOKEN_OPTIONS"
                :key="opt.value"
              >
                <label class="var-opt tor-hit">
                  <input
                    type="checkbox"
                    :checked="(selection.vars[v.key] ?? []).includes(opt.value)"
                    :data-testid="`filter-var-opt-${opt.value}`"
                    @change="toggleVarValue(v.key, opt.value, !!v.multi)"
                  >
                  <span class="var-name">{{ opt.label }}<span class="tor-mono var-token">&nbsp;{{ opt.value }}</span></span>
                </label>
                <p class="var-hint">
                  {{ opt.hint }}
                </p>
              </li>
            </ul>
            <p class="var-hint var-foot">
              Names and aliases filter through the pinned or ad-hoc builder
              (<code class="tor-mono">milestone==1.4.0</code>); unassigned runs read
              <code class="tor-mono">milestone.isnull==true</code>.
            </p>
          </div>
          <div
            v-else
            class="var-pop"
          >
            <p class="var-title">
              {{ varLabel(v) }}
            </p>
            <p
              v-if="varLoading[v.key]"
              class="var-state"
              aria-busy="true"
            >
              Loading values…
            </p>
            <p
              v-else-if="varError[v.key]"
              class="var-state bad"
            >
              {{ varError[v.key] }}
            </p>
            <ul
              v-else
              class="var-list"
            >
              <li v-if="!(varValues[v.key] ?? []).length">
                <span class="var-state">No values yet</span>
              </li>
              <li
                v-for="val in varValues[v.key] ?? []"
                :key="val.value"
              >
                <label class="var-opt tor-hit">
                  <input
                    type="checkbox"
                    :checked="(selection.vars[v.key] ?? []).includes(val.value)"
                    @change="toggleVarValue(v.key, val.value, !!v.multi)"
                  >
                  <span class="var-name">{{ val.value }}</span>
                  <span class="var-count tor-nums">{{ val.count }}</span>
                </label>
              </li>
            </ul>
          </div>
        </TorPopover>

        <!-- quick favorite chips (fix-filter-unification §4.1): inside the
         row, behind a hairline divider, BEFORE + Filter — one filter row
         per board, no second row. The chips' root renders at zero width
         when the project and the viewer have no chip (the opus UI review
         of record, item 9): an empty root is no flex item here, or the
         row's gap would set + Filter 6px inside the column edge -->
        <template v-if="quickChips">
          <span
            v-if="vars.length || pinned"
            class="quick-sep"
            aria-hidden="true"
          />
          <TorFilterQuickChips
            class="quick-chips"
            context="dashboard"
            :filter="pinnedComposite"
            :project="project"
            @update:filter="applyQuickChip"
          />
        </template>

        <!-- + Filter: the ad-hoc TorFilter popover (block layout, ?filter=) -->
        <TorPopover
          v-model:open="adhocOpen"
          kind="dialog"
          label="Add a filter"
          placement="bottom-start"
        >
          <template #trigger="{ props }">
            <button
              v-bind="props"
              class="chip add tor-hit"
              type="button"
              :class="{ active: !!selection.adhoc }"
              data-testid="filter-adhoc-trigger"
            >
              <TorIcon
                name="filter"
                :size="12"
              />
              Filter
            </button>
          </template>
          <div class="adhoc-pop">
            <TorFilter
              :filter="adhocDraft"
              context="dashboard"
              layout="block"
              :project="project"
              data-testid="filter-adhoc-builder"
              @update:filter="applyAdhoc"
            />
            <div class="adhoc-actions">
              <button
                v-if="editable && adhocDraft.trim()"
                class="pin-btn tor-hit"
                type="button"
                data-testid="filter-pin"
                @click="pinAdhoc"
              >
                <TorIcon
                  name="lock"
                  :size="12"
                />
                Pin to dashboard
              </button>
              <span class="spacer" />
              <button
                class="apply tor-hit"
                type="button"
                data-testid="filter-apply"
                @click="commitAdhoc"
              >
                Apply
              </button>
            </div>
          </div>
        </TorPopover>

        <span class="spacer" />

        <!-- the time-range picker (dashboard-wide, ?from/&to) — hidden in
         the collapsed state (§4.1: nothing declared = only + Filter) -->
        <TorPopover
          v-if="hasContent"
          v-model:open="timeOpen"
          kind="dialog"
          label="Time range"
          placement="bottom-end"
        >
          <template #trigger="{ props }">
            <button
              v-bind="props"
              class="chip time tor-hit"
              :class="{ active: !!timeSummary }"
              type="button"
              data-testid="filter-time-trigger"
            >
              <TorIcon
                name="clock"
                :size="12"
              />
              {{ timeSummary || 'Time range' }}
            </button>
          </template>
          <div class="time-pop">
            <button
              v-for="r in (['24h', '7d', '30d', '90d', 'all'] as const)"
              :key="r"
              class="time-opt tor-ring-inset"
              type="button"
              :data-testid="`filter-time-${r}`"
              @click="setTimeRange(r)"
            >
              {{ r === '24h' ? 'Last 24 hours' : r === '7d' ? 'Last 7 days' : r === '30d' ? 'Last 30 days' : r === '90d' ? 'Last 90 days' : 'All time' }}
            </button>
            <div class="time-custom">
              <span>Custom</span>
              <input
                type="date"
                aria-label="From date"
                @change="setCustom(($event.target as HTMLInputElement).value, undefined)"
              >
              <input
                type="date"
                aria-label="To date"
                @change="setCustom(undefined, ($event.target as HTMLInputElement).value)"
              >
            </div>
          </div>
        </TorPopover>

        <!-- Reset: only when the viewer deviated from the board's defaults -->
        <button
          v-if="deviated"
          class="chip reset tor-hit"
          type="button"
          data-testid="filter-reset"
          @click="reset"
        >
          Reset
        </button>

      </div>
    </template>
  </TorFilterBar>
</template>

<style scoped>
/* the chips row (the TorFilterBar's search row holds it): wraps per
   the filter geometry at the filter gap, each chip at the quick-chip
   height (the tokens: the opus UI review of record, item 9) */
.fbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  min-height: var(--tor-control-h);
  flex: 1 1 auto;
  min-width: 0;
  flex-wrap: wrap;
}
/* the quick chips' root at zero width (no chip for this project and
   viewer) is no flex item: the row's gap would otherwise set + Filter
   one gap inside the column edge (item 9). The chips themselves are
   TorFilterQuickChips' own (components/filter, S6b's) */
.fbar :deep(.quick-chips:empty) {
  display: none;
}
.spacer {
  flex: 1;
}
/* the hairline before the quick favorite chips (§4.1): 1px x 16px */
.quick-sep {
  flex: none;
  width: 1px;
  height: 16px;
  background: var(--color-border-subtle);
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  height: var(--tor-filter-quick-h);
  padding: 0 var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  cursor: default;
}
button.chip {
  cursor: pointer;
}
button.chip:hover,
button.chip:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
button.chip.active {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.chip.pinned {
  color: var(--color-text-secondary);
  border-style: dashed;
}
.chip.pinned .tor-mono {
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.qval {
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.chip.add {
  border-style: dashed;
}

/* the var popover */
.var-pop {
  min-width: 240px;
  max-height: 320px;
  overflow: auto;
}
.var-title {
  margin: 0 0 6px;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.var-state {
  margin: 0;
  padding: 6px 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.var-state.bad {
  color: var(--color-status-failed-text);
}
.var-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.var-opt {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 6px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.var-opt:hover {
  background: var(--color-control-bg-hover);
}
.var-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.var-count {
  color: var(--color-text-muted);
}
/* the milestone token menu: per-option explanation lines + the builder
 * pointer (tokens are relative — the hint is the affordance) */
.var-hint {
  margin: 0;
  padding: 0 6px 4px 30px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.var-token {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.var-foot {
  padding: 6px 6px 0;
  border-top: 1px solid var(--color-border-subtle);
  margin-top: 4px;
}

/* the ad-hoc popover */
.adhoc-pop {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 440px;
  max-width: 70vw;
}
.adhoc-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.pin-btn,
.apply {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pin-btn {
  border: 1px dashed var(--color-border-default);
  background: none;
  color: var(--color-text-secondary);
}
.pin-btn:hover,
.pin-btn:focus-visible {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  border-style: solid;
}
.apply {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.apply:hover {
  background: var(--color-intent-primary-bg-hover);
}

/* the time popover */
.time-pop {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 180px;
}
.time-opt {
  height: 30px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.time-opt:hover,
.time-opt:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.time-custom {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-top: 6px;
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.time-custom input {
  height: 24px;
  padding: 0 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-2xs);
}
/* under a finger (openspec fix-touch-floors-rest): the chips' bands (tor-hit)
 * have their room, so the filter row stands 44 and wrapped lines stand
 * apart; a choice in a chip's panel is itself the control and stands 44 */
@media (pointer: coarse) {
  .fbar {
    row-gap: 18px;
    padding-block: 8px;
  }
  .var-opt,
  .time-opt {
    min-height: 44px;
  }
  /* Apply's band reaches up toward the filter's own actions above it */
  .adhoc-actions {
    padding-top: var(--tor-space-1);
  }
  /* the Filter sheet at 390: the field's grip takes 44, and at 70vw a
   * condition's name and value stood a line each */
  .adhoc-pop {
    max-width: 80vw;
  }
}
</style>

<style>
/* UNSCOPED: the panel is TorPopover's own. Under a finger each chip's panel
 * opens clear of its trigger's band, 2px further than the engine sets it
 * (openspec fix-touch-floors-rest) */
@media (pointer: coarse) {
  .tor-pop:has(> .adhoc-pop),
  .tor-pop:has(> .time-pop),
  .tor-pop:has(> .var-pop) {
    /* 8px, not 2: it replaces the engine's own 6px margin (Naive's --n-space) */
    margin-block: var(--tor-space-2);
  }
}
</style>
