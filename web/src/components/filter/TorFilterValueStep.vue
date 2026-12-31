<script setup lang="ts">
/**
 * TorFilterValueStep (fix-filter-unification design §6): the value
 * half of a condition — breadcrumb header, the operator submenu, the
 * value search + checkbox list, and No value. Embedded BOTH in the
 * two-pane picker (right pane swap on Enter) and in the condition
 * popover (clicking a field chip); the parent owns the work state and
 * the commit, this component is pure presentation + search filtering.
 *
 * THE LANDING (openspec fix-pickers-combobox-laws, design 3.3): the step
 * exposes `land()`, a focus on its BACK button, and lands ONLY when its
 * host asks: the two-pane picker (TorFilterPicker) asks on the tick after
 * it opens the step (Enter on the search, a click on a row); the condition
 * popover's host asks not, and its landing stays the engine's panel. NEVER
 * on mount by itself (design 7): a host that never asked would change its
 * landing by stealth, and the engine's K2 would take it back a tick later.
 * The Back button's NAME carries its visible text, the field's key.
 */
import { computed, ref } from 'vue'
import { NSelect } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import { OPS, type Op } from '@/lib/rsql'

const props = defineProps<{
  fieldKey: string
  values: { value: string; count?: number }[]
  loading?: boolean
  /** scalar comparators allowed for this kind (numeric/date) */
  scalar: boolean
  op: Op
  selected: string[]
  noValue: boolean
  /** free-form typed values may be added (no closed vocab) */
  freeform?: boolean
  /** the step edits a condition that stands in the query (the condition's
   *  card): it offers "Remove condition", drawn under a coarse pointer alone
   *  (openspec fix-touch-floors-rest, R6). The picker's step builds a new
   *  condition and offers none */
  removable?: boolean
}>()

const emit = defineEmits<{
  'set-op': [op: Op]
  toggle: [value: string, on: boolean]
  'no-value': [on: boolean]
  'add-free': [value: string]
  remove: []
  back: []
}>()

const OP_SYMBOL: Record<string, string> = {
  '==': '=',
  '!=': '≠',
  '=gt=': '>',
  '=ge=': '≥',
  '=lt=': '<',
  '=le=': '≤',
  '=in=': 'in',
  '=out=': 'not in',
  '~=': '~',
}
const OP_HELP: Record<string, string> = {
  '==': 'equals one value',
  '!=': 'not equals',
  '=gt=': 'greater than',
  '=ge=': 'greater or equal',
  '=lt=': 'less than',
  '=le=': 'less or equal',
  '=in=': 'one of the selected values',
  '=out=': 'none of the selected values',
  '~=': 'contains the text (full text)',
}
const SCALAR_OPS = new Set(['=gt=', '=ge=', '=lt=', '=le='])

const opOptions = computed(() =>
  OPS.map((o) => ({
    value: o,
    label: OP_SYMBOL[o] ?? o,
    disabled: SCALAR_OPS.has(o) && !props.scalar,
  })),
)

const search = ref(props.selected.length === 1 ? (props.selected[0] ?? '') : '')

const backEl = ref<HTMLButtonElement | null>(null)

/** THE LANDING: the Back button (the first control, the way up), taken when the host asks. Shift+Tab
 *  and Escape from it then close the card and return focus to the bar's input, as from any control
 *  of the card (on the tip focus fell to the body and Shift+Tab landed on the page BEHIND the open
 *  card: measured, design 1). */
function land(): void {
  backEl.value?.focus()
}
defineExpose({ land })

const shown = computed(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return props.values
  return props.values.filter((v) => v.value.toLowerCase().includes(q))
})

/** THE PREFILL (fix-report-defects-ux task 5, the owner's ask 7: "the
 *  current selected input should be prefilled"): a single current
 *  value seeds the search box (editable right there), and values of
 *  the current selection missing from the known list render as CHECKED
 *  rows anyway — an open picker never hides what is already set. */
const extras = computed(() => {
  const known = new Set(props.values.map((v) => v.value))
  return props.selected.filter((v) => !known.has(v)).map((value) => ({ value }))
})

function addFree() {
  const v = search.value.trim()
  if (!v) return
  search.value = ''
  emit('add-free', v)
}
</script>

<template>
  <div
    class="vstep"
    data-testid="filter-value-step"
  >
    <div class="vstep-head">
      <!-- THE NAME carries the key, its visible text (WCAG 2.5.3, Label in Name: axe's
           label-content-name-mismatch read SERIOUS on the tip's "Back to the field list" beside
           the key it shows), and the landing makes this name the first a reader hears on the step.
           One component: the condition popover's Back button wears the name too. -->
      <button
        ref="backEl"
        class="vstep-back tor-hit"
        type="button"
        :aria-label="`Back to the field list: ${fieldKey}`"
        @click="emit('back')"
      >
        <TorIcon
          name="back"
          :size="14"
        />
        <span class="tor-mono vstep-key">{{ fieldKey }}</span>
      </button>
    </div>
    <div class="vstep-op">
      <span class="vstep-op-label">Filter conditions</span>
      <NSelect
        :value="op"
        :options="opOptions"
        size="small"
        :consistent-menu-width="false"
        style="width: 108px"
        aria-label="Filter conditions"
        data-testid="filter-value-op"
        @update:value="(o: string) => emit('set-op', o as Op)"
      />
    </div>
    <p class="vstep-note">
      {{ SCALAR_OPS.has(op) && !scalar ? `${fieldKey} is categorical: switch the operator or pick values` : OP_HELP[op] }}
    </p>
    <input
      v-model="search"
      class="vstep-search"
      type="text"
      placeholder="Search values…"
      spellcheck="false"
      data-testid="filter-value-search"
      @keydown.enter.prevent="addFree"
      @keydown.backspace="!search && emit('back')"
    >
    <p
      v-if="loading"
      class="vstep-note"
      aria-busy="true"
    >
      Suggesting values…
    </p>
    <ul
      v-else
      class="vstep-list"
    >
      <li v-if="freeform && search.trim() && !shown.some((v) => v.value === search.trim()) && !selected.includes(search.trim())">
        <button
          class="vstep-row"
          type="button"
          @click="addFree"
        >
          <span class="tor-mono">add “{{ search.trim() }}”…</span>
        </button>
      </li>
      <li
        v-for="v in extras"
        :key="`extra:${v.value}`"
      >
        <label class="vstep-check tor-hit">
          <input
            type="checkbox"
            class="checkbox"
            checked
            data-testid="filter-value-extra"
            @change="emit('toggle', v.value, ($event.target as HTMLInputElement).checked)"
          >
          <span class="tor-mono">{{ v.value }}</span>
        </label>
      </li>
      <li
        v-for="v in shown"
        :key="v.value"
      >
        <label class="vstep-check tor-hit">
          <input
            type="checkbox"
            class="checkbox"
            :checked="selected.includes(v.value)"
            @change="emit('toggle', v.value, ($event.target as HTMLInputElement).checked)"
          >
          <span class="tor-mono">{{ v.value }}</span>
          <span
            v-if="v.count !== undefined"
            class="vstep-count tor-nums"
          >{{ v.count }}</span>
        </label>
      </li>
      <li v-if="!shown.length && !extras.length && !search.trim()">
        <p class="vstep-note">
          No values known. Type one below and press Enter.
        </p>
      </li>
    </ul>
    <label class="vstep-novalue tor-hit">
      <span class="nv-glyph tor-mono">{ }</span>
      <span>No value</span>
      <input
        type="checkbox"
        class="switch"
        role="switch"
        :checked="noValue"
        data-testid="filter-no-value"
        @change="emit('no-value', ($event.target as HTMLInputElement).checked)"
      >
    </label>
    <!-- THE CARD'S QUIET VERB (openspec fix-touch-floors-rest, R6; the
         owner's ruling Q1): under a finger the crosses in the chips are not
         drawn, so the card takes the condition out. Drawn under a coarse
         pointer alone: with a mouse a chip's cross removes in one tap -->
    <button
      v-if="removable"
      class="vstep-remove tor-hit"
      type="button"
      data-testid="filter-cond-remove"
      @click="emit('remove')"
    >
      Remove condition
    </button>
  </div>
</template>

<style scoped>
.vstep {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.vstep-head {
  display: flex;
}
.vstep-back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  padding: 2px 6px 2px 2px;
  border-radius: var(--tor-radius-control);
  min-width: 0;
}
.vstep-back:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.vstep-key {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.vstep-op {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.vstep-op-label {
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.vstep-op :deep(.n-base-selection) {
  --n-height: 28px !important;
  border-radius: var(--tor-radius-control);
}
.vstep-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.vstep-search {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.vstep-list {
  list-style: none;
  margin: 0;
  padding: 0;
  max-height: 220px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.vstep-row {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  width: 100%;
  padding: 5px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.vstep-row:hover {
  background: var(--color-control-bg-hover);
}
.vstep-check {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 5px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.vstep-check:hover {
  background: var(--color-control-bg-hover);
}
.vstep-check .checkbox {
  accent-color: var(--color-intent-primary-bg);
}
.vstep-count {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.vstep-novalue {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-1);
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-2);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.nv-glyph {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.vstep-novalue .switch {
  margin-left: auto;
  accent-color: var(--color-intent-primary-bg);
}
/* the card's quiet verb (the named card's `.named-btn.danger` form): hidden
 * on a fine pointer, drawn under a coarse one */
.vstep-remove {
  display: none;
  align-self: flex-start;
  align-items: center;
  height: 24px;
  box-sizing: border-box;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-intent-danger-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.vstep-remove:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-intent-danger-text);
}
/* ── UNDER A FINGER (openspec fix-touch-floors-rest, R6): the card's Back
 * wears the band with 9 px round it; the value rows are stacked controls
 * and take the box floor, 44 each, with no gap between them (a later
 * row's band would eat an inset); the list holds six rows and scrolls;
 * "Remove condition" is drawn */
@media (pointer: coarse) {
  .vstep-back {
    margin-block: 9px;
  }
  .vstep-list {
    gap: 0;
    max-height: 264px;
  }
  .vstep-row,
  .vstep-check {
    min-height: 44px;
  }
  .vstep-remove {
    display: inline-flex;
    /* the "No value" line's band reaches 7 under its paint, the verb's 10
     * over its own: 18 between the two paints, the flex gap and 10 more */
    margin-top: 10px;
  }
}
</style>
