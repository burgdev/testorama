<script setup lang="ts">
/**
 * Filter bar (spec 04 + add-ui-complete review D5 — discoverability):
 * ONE bar carrying, left to right:
 *   [ + Filter ]  the discoverable entry point — opens a popover with the
 *                 project's filterable fields, operators, suggested values
 *                 (all from /query/suggest) and one-click example chips
 *   [ chips… ]    active filters, removable with x / Backspace
 *   [ RSQL input] the free-type lane — secondary mode for power users
 *                 (partial-RSQL aware server suggestions, same as before)
 * Chips are the primary rendering of the active filter for BOTH modes:
 * typed RSQL parses back into chips (lib/rsql), unknown shapes stay raw.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type { Suggestion } from '@/api/types'
import { OPS, fromRsql, isChip, toRsql, type FilterToken, type Op } from '@/lib/rsql'
import TorIcon from './TorIcon.vue'

const props = defineProps<{ filter: string }>()
const emit = defineEmits<{
  'update:filter': [value: string]
  /** true while the filter input has focus — the testruns table pauses
   *  live refetches so rows never churn under the cursor
   *  (openspec add-ui-complete). */
  editing: [value: boolean]
}>()

const tokens = computed<FilterToken[]>(() => fromRsql(props.filter))
const input = ref('')
const open = ref(false)
const items = ref<Suggestion[]>([])
const active = ref(-1)
const loading = ref(false)
const inputEl = ref<HTMLInputElement | null>(null)
let seq = 0

const OP_SYMBOL: Record<string, string> = {
  '==': '=',
  '!=': '≠',
  '=gt=': '>',
  '=ge=': '≥',
  '=lt=': '<',
  '=le=': '≤',
  '=in=': 'in',
  '=out=': 'not in',
}

// --- free-type RSQL lane (secondary mode; /query/suggest as before) -------

/** The suggest endpoint answers {data: {q, suggestions}} (spec 04); be
 *  liberal and also take a bare {suggestions} or array — the free-type
 *  dropdown silently no-op'd on the nested shape before this fix. */
function suggestionsOf(resp: unknown): Suggestion[] {
  const r = resp as { suggestions?: Suggestion[]; data?: { suggestions?: Suggestion[] } | Suggestion[] }
  if (Array.isArray(r?.suggestions)) return r.suggestions
  if (Array.isArray(r?.data)) return r.data
  if (Array.isArray(r?.data?.suggestions)) return r.data.suggestions
  return []
}

async function suggest() {
  const q = input.value
  const mySeq = ++seq
  loading.value = true
  try {
    const resp = await api<unknown>('/api/v1/query/suggest', {
      params: { q, project: projectForSuggest() },
    })
    if (seq === mySeq) {
      items.value = suggestionsOf(resp)
      active.value = items.value.length ? 0 : -1
      open.value = items.value.length > 0
    }
  } catch {
    if (seq === mySeq) {
      items.value = []
      open.value = false
    }
  } finally {
    if (seq === mySeq) loading.value = false
  }
}

/** current project from the URL (/p/<project>/…) — suggest scopes to it */
function projectForSuggest(): string {
  const m = window.location.pathname.match(/^\/p\/([^/]+)/)
  return m ? m[1] : ''
}

watch(input, (v) => {
  if (v.trim()) void suggest()
  else {
    open.value = false
    items.value = []
  }
})

function pick(s: Suggestion) {
  input.value = s.kind === 'key' ? `${s.value}==` : s.value
  open.value = false
  if (s.kind === 'value' || s.kind === 'operator') commitInput()
  else void nextTick(() => inputEl.value?.focus())
}

/** Commit the raw input as a token (Enter on non-suggestion text). */
function commitInput() {
  const v = input.value.trim()
  input.value = ''
  open.value = false
  if (!v) return
  emit('update:filter', toRsql([...tokens.value, ...fromRsql(v)]))
}

function removeToken(i: number) {
  const parts = fromRsql(props.filter)
  parts.splice(i, 1)
  emit('update:filter', toRsql(parts))
}

function removeLastEmpty() {
  if (!input.value && tokens.value.length) removeToken(tokens.value.length - 1)
}

function onKeydown(e: KeyboardEvent) {
  if (open.value && items.value.length) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      active.value = (active.value + 1) % items.value.length
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      active.value = (active.value - 1 + items.value.length) % items.value.length
    } else if (e.key === 'Enter') {
      e.preventDefault()
      if (active.value >= 0) pick(items.value[active.value])
      else commitInput()
    } else if (e.key === 'Escape') {
      open.value = false
    } else if (e.key === 'Tab') {
      open.value = false
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    commitInput()
  } else if (e.key === 'Backspace') {
    removeLastEmpty()
  }
}

function blurClose() {
  // click on suggestion happens before blur; give it a beat
  setTimeout(() => (open.value = false), 150)
}

function chipLabel(t: FilterToken): string {
  return isChip(t) ? `${t.key} ${OP_SYMBOL[t.op] ?? t.op} ${t.value}` : t.raw
}

const chipCount = computed(() => tokens.value.length)
defineExpose({ focus: () => inputEl.value?.focus() })
onBeforeUnmount(() => {
  seq++
  document.removeEventListener('mousedown', onDocMouseDown)
})

// --- + Filter popover (primary, discoverable mode) -------------------------
// Field → operator → value, all suggestions from /query/suggest; example
// chips give the one-click "what does this do" moment. Closing on outside
// click via a document listener (the popover is not a modal).

const popOpen = ref(false)
const fields = ref<Suggestion[]>([])
const fieldsLoading = ref(false)
const fieldSearch = ref('')
const field = ref('')
const op = ref<Op>('==')
const value = ref('')
const values = ref<Suggestion[]>([])
const valuesLoading = ref(false)
let fseq = 0
let vseq = 0

const EXAMPLES: { label: string; key: string; op: Op; value: string }[] = [
  { label: 'running now', key: 'lifecycle', op: '==', value: 'live' },
  { label: 'failing', key: 'verdict', op: '==', value: 'failed' },
  { label: 'broken', key: 'verdict', op: '==', value: 'broken' },
  { label: 'flaky', key: 'flaky', op: '==', value: '1' },
]

const shownFields = computed(() => {
  const q = fieldSearch.value.trim().toLowerCase()
  return q ? fields.value.filter((f) => f.value.toLowerCase().includes(q) || (f.label ?? '').toLowerCase().includes(q)) : fields.value
})

async function loadFields() {
  const mySeq = ++fseq
  fieldsLoading.value = true
  try {
    const resp = await api<unknown>('/api/v1/query/suggest', {
      params: { q: '', project: projectForSuggest() },
    })
    if (fseq !== mySeq) return
    fields.value = suggestionsOf(resp).filter((s) => s.kind === 'key')
  } catch {
    if (fseq === mySeq) fields.value = []
  } finally {
    if (fseq === mySeq) fieldsLoading.value = false
  }
}

async function loadValues() {
  if (!field.value) return
  const mySeq = ++vseq
  valuesLoading.value = true
  try {
    const resp = await api<unknown>('/api/v1/query/suggest', {
      params: { q: `${field.value}==`, project: projectForSuggest() },
    })
    if (vseq !== mySeq) return
    values.value = suggestionsOf(resp).filter((s) => s.kind === 'value')
  } catch {
    if (vseq === mySeq) values.value = []
  } finally {
    if (vseq === mySeq) valuesLoading.value = false
  }
}

function togglePopover() {
  popOpen.value = !popOpen.value
  if (popOpen.value) {
    field.value = ''
    op.value = '=='
    value.value = ''
    values.value = []
    void loadFields()
    void nextTick(() => document.getElementById('filter-field-search')?.focus())
  }
}

function chooseField(f: string) {
  field.value = f
  value.value = ''
  void loadValues()
  void nextTick(() => document.getElementById('filter-popover-value')?.focus())
}

const opOptions = OPS.map((o) => ({ value: o, label: OP_SYMBOL[o] ?? o }))

/** Add the composed predicate as a chip (merge with existing tokens). */
function addChip(key: string, o: Op, v: string) {
  if (!key || !v) return
  emit('update:filter', toRsql([...tokens.value, { key, op: o, value: v }]))
}

function addComposed() {
  addChip(field.value, op.value, value.value.trim())
  field.value = ''
  op.value = '=='
  value.value = ''
  values.value = []
  void nextTick(() => document.getElementById('filter-field-search')?.focus())
}

function addExample(ex: (typeof EXAMPLES)[number]) {
  addChip(ex.key, ex.op, ex.value)
}

const popRoot = ref<HTMLElement | null>(null)
function onDocMouseDown(e: MouseEvent) {
  if (!popOpen.value || !popRoot.value) return
  const t = e.target as Node | null
  if (t && popRoot.value.contains(t)) return
  // naive-ui menus (the operator NSelect here) teleport to document.body
  // (.v-binder-follower-container > .n-base-select-menu): a mousedown on
  // an option is 'outside' popRoot but belongs to the popover — closing
  // on it killed the pending option click, so changing = to ≠ silently
  // failed. Mousedowns there are inside the popover's surface.
  if (
    t instanceof Element &&
    (t.closest('.n-base-select-menu') || t.closest('.v-binder-follower-container'))
  ) {
    return
  }
  popOpen.value = false
}
document.addEventListener('mousedown', onDocMouseDown)

function onPopoverKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    popOpen.value = false
  } else if (e.key === 'Enter' && field.value && value.value.trim()) {
    e.preventDefault()
    addComposed()
  }
}
</script>

<template>
  <div
    ref="popRoot"
    class="filterbar"
  >
    <div class="bar">
      <button
        class="add-btn"
        type="button"
        :aria-expanded="popOpen"
        aria-haspopup="dialog"
        data-testid="filter-add"
        @click="togglePopover"
      >
        <TorIcon
          name="search"
          :size="13"
        />
        Filter
      </button>

      <!-- active filters: chips INSIDE the bar, removable -->
      <div
        v-if="chipCount"
        class="chips"
        aria-label="Active filters"
      >
        <span
          v-for="(t, i) in tokens"
          :key="i"
          class="chip"
          :class="{ raw: !isChip(t) }"
        >
          <span class="chip-text">{{ chipLabel(t) }}</span>
          <button
            class="chip-x"
            type="button"
            :aria-label="`Remove filter ${chipLabel(t)}`"
            @click="removeToken(i)"
          >
            <TorIcon
              name="x"
              :size="11"
            />
          </button>
        </span>
      </div>

      <!-- free-type RSQL: the secondary lane for power users -->
      <div class="inputrow">
        <input
          id="testrun-filter"
          ref="inputEl"
          v-model="input"
          name="filter"
          class="filter-input"
          :class="{ bare: !chipCount }"
          type="text"
          role="combobox"
          :aria-expanded="open"
          aria-controls="filter-suggest"
          aria-autocomplete="list"
          placeholder="RSQL (e.g. branch==main;verdict==failed)"
          spellcheck="false"
          @keydown="onKeydown"
          @focus="emit('editing', true); input.trim() && void suggest()"
          @blur="blurClose(); emit('editing', false)"
        >
        <span
          v-if="loading"
          class="loading-dot"
          aria-hidden="true"
        />
        <ul
          v-if="open && items.length"
          id="filter-suggest"
          class="suggest"
          role="listbox"
          aria-label="Suggestions"
        >
          <li
            v-for="(s, i) in items"
            :key="s.kind + s.value"
            role="option"
            :aria-selected="i === active"
            class="suggest-item"
            :class="{ active: i === active, [s.kind]: true }"
            @mousedown.prevent="pick(s)"
            @mousemove="active = i"
          >
            <span
              class="suggest-kind"
              aria-hidden="true"
            >{{ s.kind }}</span>
            <span class="suggest-value">{{ s.value }}</span>
            <span
              v-if="s.label"
              class="suggest-label"
            >{{ s.label }}</span>
            <span
              v-if="s.count"
              class="suggest-count tor-nums"
            >{{ s.count }}</span>
          </li>
        </ul>
      </div>
    </div>

    <!-- + Filter popover: fields → operator → value (+ example chips) -->
    <div
      v-if="popOpen"
      class="popover"
      role="dialog"
      aria-label="Add a filter"
      data-testid="filter-popover"
      @keydown="onPopoverKeydown"
    >
      <template v-if="!field">
        <div class="pop-head">
          <p class="pop-title">
            Filter by field
          </p>
          <button
            class="pop-x"
            type="button"
            aria-label="Close filter picker"
            @click="popOpen = false"
          >
            <TorIcon
              name="x"
              :size="13"
            />
          </button>
        </div>
        <input
          id="filter-field-search"
          v-model="fieldSearch"
          class="pop-search"
          type="text"
          placeholder="Search fields…"
          spellcheck="false"
        >
        <p
          v-if="fieldsLoading"
          class="pop-note"
        >
          loading fields…
        </p>
        <ul
          v-else
          class="pop-fields"
        >
          <li
            v-for="f in shownFields"
            :key="f.value"
          >
            <button
              class="pop-field"
              type="button"
              @click="chooseField(f.value)"
            >
              <span class="tor-mono">{{ f.value }}</span>
              <span
                v-if="f.label"
                class="pop-field-label"
              >{{ f.label }}</span>
            </button>
          </li>
          <li v-if="!shownFields.length">
            <p class="pop-note">
              No matching field.
            </p>
          </li>
        </ul>
      </template>
      <template v-else>
        <div class="pop-head">
          <button
            class="pop-back"
            type="button"
            @click="field = ''"
          >
            <TorIcon
              name="back"
              :size="12"
            />
            fields
          </button>
          <p class="pop-title tor-mono">
            {{ field }}
          </p>
          <button
            class="pop-x"
            type="button"
            aria-label="Close filter picker"
            @click="popOpen = false"
          >
            <TorIcon
              name="x"
              :size="13"
            />
          </button>
        </div>
        <div class="pop-compose">
          <NSelect
            :value="op"
            :options="opOptions"
            size="small"
            :consistent-menu-width="false"
            style="width: 88px"
            aria-label="Operator"
            @update:value="(v: string) => (op = v as Op)"
          />
          <input
            id="filter-popover-value"
            v-model="value"
            class="pop-value"
            type="text"
            :placeholder="`value for ${field}`"
            spellcheck="false"
          >
          <button
            class="pop-add"
            type="button"
            :disabled="!value.trim()"
            @click="addComposed"
          >
            Add
          </button>
        </div>
        <p
          v-if="valuesLoading"
          class="pop-note"
        >
          suggesting values…
        </p>
        <div
          v-else-if="values.length"
          class="pop-values"
        >
          <button
            v-for="v in values.slice(0, 8)"
            :key="v.value"
            class="pop-val"
            type="button"
            @click="value = v.value"
          >
            <span class="tor-mono">{{ v.value }}</span>
            <span
              v-if="v.count !== undefined"
              class="tor-nums pop-val-count"
            >{{ v.count }}</span>
          </button>
        </div>
      </template>

      <div class="pop-examples">
        <p class="pop-note">
          One-click examples
        </p>
        <div class="pop-example-row">
          <button
            v-for="ex in EXAMPLES"
            :key="ex.label"
            class="pop-example"
            type="button"
            @click="addExample(ex)"
          >
            + {{ ex.label }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.filterbar {
  position: relative;
}
/* ONE bar: [+ Filter] [chips…] [RSQL input] — the entry point leads, the
 * chips live inside, free-type stays available but secondary. */
.bar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: var(--tor-control-h);
  padding: 3px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  background: var(--color-bg-primary);
  flex-wrap: wrap;
}
.add-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.add-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 1px 4px 1px 9px;
  border-radius: var(--tor-control-radius);
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  font-size: var(--tor-text-xs);
  color: var(--tor-chip-text);
  max-width: 320px;
}
.chip.raw {
  font-family: var(--tor-font-mono);
}
.chip-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chip-x {
  display: inline-flex;
  border: 0;
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
  padding: 3px;
  border-radius: 50%;
}
.chip-x:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.inputrow {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 180px;
}
.filter-input {
  width: 100%;
  height: 26px;
  padding: 0 26px 0 8px;
  border: 1px solid transparent;
  border-radius: var(--tor-control-radius);
  background: transparent;
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
}
.filter-input:focus {
  outline: none;
  border-color: var(--color-border-default);
  background: var(--color-control-bg);
}
.filter-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.filter-input::placeholder {
  font-family: var(--tor-font-ui);
  color: var(--color-text-muted);
}
.loading-dot {
  position: absolute;
  right: 10px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  border: 2px solid var(--color-border-default);
  border-top-color: var(--color-focus-ring);
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .loading-dot {
    animation: none;
  }
}
.suggest {
  position: absolute;
  z-index: 30;
  top: calc(100% + 6px);
  left: 0;
  right: 0;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  box-shadow: 0 6px 24px rgb(0 0 0 / 14%);
  max-height: 320px;
  overflow: auto;
}
.suggest-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 8px;
  border-radius: var(--tor-control-radius);
  cursor: pointer;
  font-size: var(--tor-text-sm);
}
.suggest-item.active {
  background: var(--color-control-bg-hover);
}
.suggest-kind {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  min-width: 76px;
}
.suggest-value {
  font-family: var(--tor-font-mono);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.suggest-label,
.suggest-count {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}

/* --- the + Filter popover -------------------------------------------------- */
.popover {
  position: absolute;
  z-index: 40;
  top: calc(100% + 6px);
  left: 0;
  width: 340px;
  max-width: calc(100vw - 48px);
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  box-shadow: 0 6px 24px rgb(0 0 0 / 14%);
  padding: var(--tor-space-3);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.pop-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.pop-title {
  margin: 0;
  flex: 1;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pop-x,
.pop-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  padding: 3px;
  border-radius: var(--tor-control-radius);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.pop-x:hover,
.pop-back:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.pop-search {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.pop-fields {
  list-style: none;
  margin: 0;
  padding: 0;
  max-height: 240px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.pop-field {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  width: 100%;
  padding: 5px 8px;
  border: 0;
  border-radius: var(--tor-control-radius);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.pop-field:hover {
  background: var(--color-control-bg-hover);
}
.pop-field-label {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.pop-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pop-compose {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.pop-compose :deep(.n-base-selection) {
  --n-height: 28px !important;
  border-radius: var(--tor-control-radius);
}
.pop-value {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
}
.pop-add {
  height: 28px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: var(--tor-control-radius);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.pop-add:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.pop-add:disabled {
  opacity: 0.5;
  cursor: default;
}
.pop-values {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.pop-val {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-control-radius);
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pop-val:hover {
  background: var(--color-control-bg-hover);
}
.pop-val-count {
  color: var(--color-text-muted);
}
.pop-examples {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.pop-example-row {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.pop-example {
  padding: 2px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pop-example:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
</style>
