<script setup lang="ts">
/**
 * Filter builder (openspec add-ui-nav, task 1.3): the chip-pair pattern
 * the user praised in the PoC + Allure TestOps — a quiet FIELD chip
 * (key + operator glyph) followed by bright VALUE chips, all inside the
 * input box; `+` opens the field picker; clicking a field chip opens the
 * condition popover (search + checkbox values + "No value" toggle + the
 * Filter-conditions operator submenu). Typing in the box suggests fields
 * and saved filters (★). The RSQL core stays lib/rsql: every change
 * re-serializes to one RSQL string through ONE update:filter event, so
 * URL state and saved filters keep working unchanged (single navigation
 * per change — the saved-filter clobber fix holds).
 *
 * Power mode (pencil): the raw RSQL text lane for grouping/OR — chips
 * cover the AND-of-conditions 95% case; `,` groups and `()` round-trip
 * as raw mono chips that the builder deliberately leaves verbatim.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type { SavedFilter, Suggestion } from '@/api/types'
import { OPS, fromRsql, isChip, toRsql, type Chip, type FilterToken, type Op } from '@/lib/rsql'
import { CASE_FIELDS } from '@/lib/caseFields'
import { useFilterEditStore } from '@/stores/filterEdit'
import TorIcon from './TorIcon.vue'
import FilterHelpDialog from './FilterHelpDialog.vue'

const props = defineProps<{ filter: string }>()
const emit = defineEmits<{ 'update:filter': [value: string] }>()

const editStore = useFilterEditStore()
const route = useRoute()

function caseFieldDef(key: string) {
  return CASE_FIELDS.find((f) => f.value === key)
}

const onCases = computed(() => route.name === 'cases')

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
const OP_HELP: Record<string, string> = {
  '==': 'equals one value',
  '!=': 'not equals',
  '=gt=': 'greater than',
  '=ge=': 'greater or equal',
  '=lt=': 'less than',
  '=le=': 'less or equal',
  '=in=': 'one of the selected values',
  '=out=': 'none of the selected values',
}
const opOptions = OPS.map((o) => ({ value: o, label: OP_SYMBOL[o] ?? o }))

// --- model ---------------------------------------------------------------------
//
// tokens: lib/rsql FilterToken[] straight from the URL filter. Chip
// tokens render as field+value pairs; anything the parser does not
// understand renders verbatim as a raw chip (the server stays the parser
// of record). A chip with an empty scalar value is the "No value"
// predicate (key==''); an =in=/=out= value is the comma-joined selection.

const tokens = computed<FilterToken[]>(() => fromRsql(props.filter))

/** values of one chip token (multi-select for in/out, single otherwise) */
function valuesOf(t: FilterToken): string[] {
  if (!isChip(t)) return []
  if (t.op === '=in=' || t.op === '=out=') return t.value.split(',').map((v) => v.trim()).filter(Boolean)
  return t.value === '' ? [] : [t.value]
}

function noValue(t: FilterToken): boolean {
  return isChip(t) && t.op === '==' && t.value === ''
}

function opOf(t: FilterToken): Op {
  return isChip(t) ? t.op : '=='
}

/** serialize a chip back; empty + not noValue = incomplete → null */
function chipOf(key: string, op: Op, values: string[], nv: boolean): Chip | null {
  if (nv) return { key, op: '==', value: '' }
  if (!values.length) return null
  if (values.length > 1) {
    // multi-select always reads as a list predicate, whatever the op was
    return { key, op: op === '=out=' ? '=out=' : '=in=', value: values.join(',') }
  }
  if (op === '=in=' || op === '=out=') return { key, op, value: values[0] }
  return { key, op, value: values[0] }
}

/** one update:filter per change — re-serialized from the full token list */
function update(mutate: (list: FilterToken[]) => void) {
  const list = [...tokens.value]
  mutate(list)
  emit('update:filter', toRsql(list))
}

function removeToken(i: number) {
  update((list) => void list.splice(i, 1))
}

function removeValue(i: number, v: string) {
  update((list) => {
    const t = list[i]
    if (!isChip(t)) return
    const vals = valuesOf(t).filter((x) => x !== v)
    const next = chipOf(t.key, opOf(t), vals, false)
    if (next) list.splice(i, 1, next)
    else list.splice(i, 1)
  })
}

// --- popovers -------------------------------------------------------------------
//
// Two popover surfaces, never both open:
//   'fields' — the + entry: field picker (search + list)
//   'cond'   — a condition: op submenu + value search/checkboxes + No value
// 'cond' with condIndex < 0 edits a NEW pending field (not yet committed).

type PopKind = null | 'fields' | 'cond'
const popKind = ref<PopKind>(null)
const condIndex = ref(-1)
const rootEl = ref<HTMLElement | null>(null)

const fieldSearch = ref('')
const fields = ref<Suggestion[]>([])
const fieldsLoading = ref(false)

// --- type-first picker (add-settings-ux P1: step 1 = groups/types, step 2
// = that type's fields — fixes label.*/env.* selection). Typing in the
// search box bypasses the two-step and filters a FLAT list (the old
// speedrun path stays).
const pickStep = ref<0 | 1>(0)
const pickType = ref('')

interface FieldGroup {
  key: string
  label: string
  hint: string
  fields: Suggestion[]
}

/** builtin testrun fields by family (the suggest keys not marked
 *  "(property)"; classification mirrors internal/query/fields.go) */
const BUILTIN_FAMILY: Record<string, string> = {
  verdict: 'status', broken: 'status', flaky: 'status', known_fails: 'status', new_fails: 'status',
  created: 'run', start: 'run', ended: 'run', duration: 'run', lifecycle: 'run', external_ref: 'run', title: 'run', group: 'run',
  build_name: 'build', build_order: 'build',
}

const GROUP_META: Record<string, { label: string; hint: string }> = {
  status: { label: 'Status & quality', hint: 'verdict, flaky, known fails' },
  run: { label: 'Test run', hint: 'lifecycle, timing, identity' },
  build: { label: 'Build', hint: 'build.name / build.order' },
  labels: { label: 'Labels', hint: 'result label kinds' },
  props: { label: 'Properties & env', hint: 'testrun properties' },
  other: { label: 'Other fields', hint: '' },
  caseStatus: { label: 'Status', hint: 'latest result, muted, flaky' },
  caseActivity: { label: 'Activity', hint: 'runs seen, first/last seen' },
  caseIdentity: { label: 'Identity', hint: 'ids and stable keys' },
  caseName: { label: 'Name', hint: 'case name and full name' },
}

/** the label-kind registry rows (useFacet kinds become label.* fields) */
const labelKindRows = ref<{ kind: string; displayName?: string; useFacet?: boolean; hidden?: boolean; status?: string }[]>([])

async function loadLabelKinds() {
  const p = projectForSuggest()
  if (!p) return
  try {
    const res = await api<{ data: typeof labelKindRows.value }>(`/api/v1/projects/${encodeURIComponent(p)}/settings/label-kinds`)
    // every non-hidden kind is offered — drafts included, marked: hiding a
    // draft behind useFacet made freshly-discovered kinds (the user's
    // label.platform) unselectable until registry confirmation
    labelKindRows.value = (res.data ?? []).filter((k) => !k.hidden)
  } catch {
    labelKindRows.value = [] // registry unreadable (scope/none) — Labels group stays absent
  }
}

/** all fields (flat) + the grouped view the picker renders */
const allFields = computed<Suggestion[]>(() => {
  const labelFields: Suggestion[] = labelKindRows.value.map((k) => ({
    kind: 'key' as const,
    value: `label.${k.kind}`,
    label: (k.displayName || k.kind) + (k.status === 'draft' ? ' (draft)' : ''),
  }))
  return [...fields.value, ...labelFields]
})

const fieldGroups = computed<FieldGroup[]>(() => {
  if (onCases.value) {
    const g = (key: string, keys: string[]): FieldGroup => ({
      key,
      label: GROUP_META[key]?.label ?? key,
      hint: GROUP_META[key]?.hint ?? '',
      fields: CASE_FIELDS.filter((f) => keys.includes(f.value)).map((f) => ({ kind: 'key', value: f.value, label: f.label })),
    })
    return [
      g('caseStatus', ['current_status', 'muted', 'flaky']),
      g('caseActivity', ['runs', 'first_seen', 'last_seen']),
      g('caseIdentity', ['id', 'stable_key', 'key_kind']),
      g('caseName', ['name', 'full_name']),
    ].filter((x) => x.fields.length)
  }
  const groups = new Map<string, Suggestion[]>()
  const labelKeys = new Set(labelKindRows.value.map((k) => `label.${k.kind}`))
  for (const f of allFields.value) {
    let fam: string
    if (labelKeys.has(f.value)) fam = 'labels'
    else if ((f.label ?? '').endsWith('(property)')) fam = 'props'
    else fam = BUILTIN_FAMILY[f.value] ?? 'other'
    const arr = groups.get(fam) ?? []
    arr.push(fam === 'labels' ? f : { ...f, label: f.label?.replace(/ \(property\)$/, '') ?? f.label })
    groups.set(fam, arr)
  }
 return ['status', 'run', 'build', 'labels', 'props', 'other']
    .filter((k) => groups.has(k))
    .map((k) => ({ key: k, label: GROUP_META[k]?.label ?? k, hint: GROUP_META[k]?.hint ?? '', fields: groups.get(k)! }))
})

const shownFields = computed(() => {
  const q = fieldSearch.value.trim().toLowerCase()
  if (q) return allFields.value.filter(
    (f) => f.value.toLowerCase().includes(q) || (f.label ?? '').toLowerCase().includes(q),
  )
  if (pickStep.value === 1) return fieldGroups.value.find((g) => g.key === pickType.value)?.fields ?? []
  return [] // step 0 renders groups, not fields
})

const valueSearch = ref('')
const values = ref<Suggestion[]>([])
const valuesLoading = ref(false)
/** the working copy of the open condition */
const work = ref<{ key: string; op: Op; values: string[]; noValue: boolean } | null>(null)

let fseq = 0
let vseq = 0

function setEditing(on: boolean) {
  editStore.set(on)
}

function openFieldPicker() {
  closePopovers(true)
  popKind.value = 'fields'
  fieldSearch.value = ''
  pickStep.value = 0
  pickType.value = ''
  setEditing(true)
  void loadFields('')
  void loadLabelKinds()
  void nextTick(() => document.getElementById('filter-field-search')?.focus())
}

/** field search is SERVER-side: the suggest API prefixes and caps at 20
 *  (a busy project's properties push built-ins like `verdict` past the
 *  cap), so every keystroke re-queries — debounced 200ms. */
async function loadFields(q: string) {
  // cases context: the static, filterable set — client-side filtered
  if (onCases.value) {
    const needle = q.trim().toLowerCase()
    fields.value = CASE_FIELDS.filter(
      (f) => !needle || f.value.includes(needle) || f.label.toLowerCase().includes(needle),
    ).map((f) => ({ kind: 'key' as const, value: f.value, label: f.label }))
    fieldsLoading.value = false
    return
  }
  const mySeq = ++fseq
  fieldsLoading.value = true
  try {
    const items = await suggest(q)
    if (fseq !== mySeq) return
    fields.value = items.filter((s) => s.kind === 'key')
  } catch {
    if (fseq === mySeq) fields.value = []
  } finally {
    if (fseq === mySeq) fieldsLoading.value = false
  }
}

let fieldSearchTimer: ReturnType<typeof setTimeout> | null = null
watch(fieldSearch, () => {
  if (popKind.value !== 'fields') return
  if (fieldSearchTimer) clearTimeout(fieldSearchTimer)
  fieldSearchTimer = setTimeout(() => void loadFields(fieldSearch.value.trim()), 200)
})

/** open the condition popover for tokens[index], or a new field when -1 */
function openCondition(index: number, key: string) {
  closePopovers(true)
  popKind.value = 'cond'
  condIndex.value = index
  const t = index >= 0 ? tokens.value[index] : null
  work.value = {
    key,
    op: t ? opOf(t) : '==',
    values: t ? valuesOf(t) : [],
    noValue: t ? noValue(t) : false,
  }
  valueSearch.value = ''
  setEditing(true)
  // the cases context answers LOCALLY: closed vocabularies from the
  // static set, free-form fields offer no values — the suggest API is
  // testrun-driven and 400s on case fields (every popover open was a
  // wasted request); everything else asks it (q='key==' → values+counts)
  if (onCases.value) {
    const def = caseFieldDef(key)
    values.value = (def?.values ?? []).map((v) => ({ kind: 'value' as const, value: v }))
    valuesLoading.value = false
    void nextTick(() => document.getElementById('filter-value-search')?.focus())
    return
  }
  const mySeq = ++vseq
  valuesLoading.value = true
  void suggest(`${key}==`)
    .then((items) => {
      if (vseq !== mySeq) return
      values.value = items.filter((s) => s.kind === 'value')
    })
    .catch(() => {
      if (vseq === mySeq) values.value = []
    })
    .finally(() => {
      if (vseq === mySeq) valuesLoading.value = false
    })
  void nextTick(() => document.getElementById('filter-value-search')?.focus())
}

function closePopovers(keepEditing = false) {
  popKind.value = null
  condIndex.value = -1
  work.value = null
  suggestions.value = []
  if (!keepEditing && !inputFocused.value) setEditing(false)
}

function chooseField(f: Suggestion) {
  openCondition(-1, f.value)
}

/** checkbox toggle inside the condition popover — commits immediately;
 *  a second value promotes the operator to the list form and the select
 *  follows (chip and popover never disagree). */
function toggleValue(v: string, on: boolean) {
  const w = work.value
  if (!w) return
  const next = on ? [...w.values, v] : w.values.filter((x) => x !== v)
  w.values = next
  if (next.length > 1 && w.op !== '=out=') w.op = '=in='
  commitWork()
}

function setNoValue(nv: boolean) {
  const w = work.value
  if (!w) return
  w.noValue = nv
  commitWork()
}

function setOp(op: string) {
  const w = work.value
  if (!w) return
  w.op = op as Op
  commitWork()
}

/** push the working condition into the token list (single event) */
function commitWork() {
  const w = work.value
  if (!w) return
  const chip = chipOf(w.key, w.op, w.values, w.noValue)
  const i = condIndex.value
  if (!chip) {
    if (i >= 0) update((list) => void list.splice(i, 1))
    return // pending new condition with nothing chosen yet: stays open
  }
  if (i >= 0) update((list) => list.splice(i, 1, chip))
  else {
    condIndex.value = tokens.value.length // next commit edits this one
    update((list) => list.push(chip))
  }
}

const shownValues = computed(() => {
  const q = valueSearch.value.trim().toLowerCase()
  const items = values.value
  if (!q) return items
  return items.filter((v) => v.value.toLowerCase().includes(q))
})

/** free-form value add: typed text that matches nothing becomes a value */
function addFreeValue() {
  const w = work.value
  const v = valueSearch.value.trim()
  if (!w || !v) return
  valueSearch.value = ''
  if (!w.values.includes(v)) toggleValue(v, true)
}

// --- type-in-bar suggestions (fields + saved filters) ---------------------------

const input = ref('')
const inputEl = ref<HTMLInputElement | null>(null)
const inputFocused = ref(false)
const suggestions = ref<(Suggestion & { kind2?: 'saved' })[]>([])
const active = ref(-1)
const savedFilters = ref<SavedFilter[]>([])
let sseq = 0
let suggestTimer: ReturnType<typeof setTimeout> | null = null

async function suggest(q: string): Promise<Suggestion[]> {
  const resp = await api<unknown>('/api/v1/query/suggest', {
    params: { q, project: projectForSuggest() },
  })
  return suggestionsOf(resp)
}

function suggestionsOf(resp: unknown): Suggestion[] {
  const r = resp as { suggestions?: Suggestion[]; data?: { suggestions?: Suggestion[] } | Suggestion[] }
  if (Array.isArray(r?.suggestions)) return r.suggestions
  if (Array.isArray(r?.data)) return r.data
  if (Array.isArray(r?.data?.suggestions)) return r.data.suggestions
  return []
}

/** current project from the URL (/projects/<project>/…) — suggest scopes to it */
function projectForSuggest(): string {
  const m = window.location.pathname.match(/^\/projects\/([^/]+)/)
  return m ? m[1] : ''
}

async function loadSuggestions() {
  const q = input.value.trim()
  if (!q) {
    suggestions.value = []
    active.value = -1
    return
  }
  const mySeq = ++sseq
  const savedHits: Suggestion[] = savedFilters.value
    .filter((f) => f.name.toLowerCase().includes(q.toLowerCase()))
    .map((f) => ({ kind: 'saved-filter' as const, value: f.name, label: f.filter }))
  try {
    const items = await suggest(q)
    if (sseq !== mySeq) return
    suggestions.value = [...savedHits, ...items.filter((s) => s.kind === 'key')]
  } catch {
    if (sseq !== mySeq) return
    suggestions.value = savedHits
  }
  active.value = suggestions.value.length ? 0 : -1
}

async function loadSaved() {
  const project = projectForSuggest()
  if (!project) return
  try {
    const env = await api<{ data: SavedFilter[] }>(`/api/v1/projects/${project}/filters`)
    savedFilters.value = env.data
  } catch {
    savedFilters.value = []
  }
}

function pickSuggestion(s: Suggestion) {
  suggestions.value = []
  input.value = ''
  if (s.kind === 'saved-filter') {
    const f = savedFilters.value.find((x) => x.name === s.value)
    if (f) emit('update:filter', f.filter) // whole-expression replace, one event
    return
  }
  if (s.kind === 'key') openCondition(-1, s.value)
}

function commitRaw() {
  const v = input.value.trim()
  input.value = ''
  suggestions.value = []
  if (!v) return
  update((list) => list.push(...fromRsql(v)))
}

/** blur hides suggestions a beat late: a mousedown on one lands first */
function blurClose() {
  setTimeout(() => {
    suggestions.value = []
  }, 150)
}

function onKeydown(e: KeyboardEvent) {
  if (suggestions.value.length) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      active.value = (active.value + 1) % suggestions.value.length
      return
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      active.value = (active.value - 1 + suggestions.value.length) % suggestions.value.length
      return
    }
    if (e.key === 'Enter') {
      e.preventDefault()
      if (active.value >= 0) pickSuggestion(suggestions.value[active.value])
      else commitRaw()
      return
    }
    if (e.key === 'Escape' || e.key === 'Tab') {
      suggestions.value = []
      return
    }
  }
  if (e.key === 'Escape') {
    closePopovers()
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    commitRaw()
  } else if (e.key === 'Backspace' && !input.value && tokens.value.length) {
    removeToken(tokens.value.length - 1)
  }
}

// --- power mode (raw RSQL lane) ---------------------------------------------------

const power = ref(false)
const powerText = ref('')
const powerEl = ref<HTMLInputElement | null>(null)

function togglePower() {
  if (!power.value) {
    powerText.value = props.filter
    power.value = true
    setEditing(true)
    void nextTick(() => powerEl.value?.focus())
  } else {
    power.value = false
    emit('update:filter', powerText.value.trim())
    setEditing(false)
    void nextTick(() => inputEl.value?.focus())
  }
}

// --- help dialog -------------------------------------------------------------------

const helpOpen = ref(false)

// --- outside-click guard ------------------------------------------------------------
//
// naive-ui menus (the operator NSelect here, the project switcher in the
// topbar) teleport to document.body (.v-binder-follower-container >
// .n-base-select-menu): a mousedown there is 'outside' the builder root
// but belongs to its popover — closing on it killed pending option
// clicks (the FilterBar regression, ported with its test).

function onDocMouseDown(e: MouseEvent) {
  if (!popKind.value && !suggestions.value.length) return
  const t = e.target as Node | null
  if (t && rootEl.value?.contains(t)) return
  if (
    t instanceof Element &&
    (t.closest('.n-base-select-menu') || t.closest('.v-binder-follower-container'))
  ) {
    return
  }
  closePopovers()
}
document.addEventListener('mousedown', onDocMouseDown)
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocMouseDown)
  if (suggestTimer) clearTimeout(suggestTimer)
  setEditing(false)
})

watch(input, () => {
  if (suggestTimer) clearTimeout(suggestTimer)
  // empty input hides immediately; typing waits out the 200ms debounce
  // (the field-picker cadence) so every keystroke does not become a
  // suggest round-trip
  if (!input.value.trim()) {
    suggestions.value = []
    active.value = -1
    return
  }
  suggestTimer = setTimeout(() => void loadSuggestions(), 200)
})
loadSaved()

defineExpose({ focus: () => (power.value ? powerEl.value?.focus() : inputEl.value?.focus()) })
</script>

<template>
  <div
    ref="rootEl"
    class="fbuilder"
  >
    <!-- power mode: the raw RSQL lane -->
    <div
      v-if="power"
      class="bar power"
    >
      <TorIcon
        name="terminal"
        :size="13"
      />
      <input
        ref="powerEl"
        v-model="powerText"
        class="power-input"
        type="text"
        placeholder="RSQL (e.g. branch==main;(verdict==failed,verdict==broken))"
        spellcheck="false"
        aria-label="Raw RSQL filter"
        @keydown.enter.prevent="togglePower"
        @keydown.esc="power = false; setEditing(false)"
      >
      <button
        class="bar-btn on"
        type="button"
        title="Back to chips"
        aria-label="Switch to chip mode"
        @click="togglePower"
      >
        <TorIcon
          name="x"
          :size="12"
        />
      </button>
    </div>

    <!-- chip mode: everything lives inside one box -->
    <div
      v-else
      class="bar"
      @click.prevent="inputEl?.focus()"
    >
      <template
        v-for="(t, i) in tokens"
        :key="i"
      >
        <!-- raw token: kept verbatim (server is the parser of record) -->
        <span
          v-if="!isChip(t)"
          class="chip raw"
        >
          <span class="chip-text tor-mono">{{ t.raw }}</span>
          <button
            class="chip-x"
            type="button"
            :aria-label="`Remove filter ${t.raw}`"
            @click.stop="removeToken(i)"
          >
            <TorIcon
              name="x"
              :size="11"
            />
          </button>
        </span>
        <!-- chip pair: quiet field chip (key + op glyph) + bright value chips -->
        <template v-else>
          <button
            class="chip field"
            type="button"
            :aria-label="`Edit condition ${t.key} ${OP_SYMBOL[t.op] ?? t.op}`"
            :aria-expanded="popKind === 'cond' && condIndex === i"
            aria-haspopup="dialog"
            @click.stop="openCondition(i, t.key)"
          >
            <span class="chip-text">{{ t.key }}</span>
            <span class="chip-op">{{ OP_SYMBOL[t.op] ?? t.op }}</span>
          </button>
          <span
            v-if="noValue(t)"
            class="chip value"
          >no value
            <button
              class="chip-x"
              type="button"
              :aria-label="`Remove ${t.key} no-value`"
              @click.stop="removeValue(i, '')"
            >×</button>
          </span>
          <span
            v-for="v in valuesOf(t)"
            :key="v"
            class="chip value"
          >
            <span class="chip-text">{{ v }}</span>
            <button
              class="chip-x"
              type="button"
              :aria-label="`Remove value ${v} from ${t.key}`"
              @click.stop="removeValue(i, v)"
            >
              <TorIcon
                name="x"
                :size="11"
              />
            </button>
          </span>
          <span
            v-if="!valuesOf(t).length && !noValue(t)"
            class="chip value empty"
          >any value
            <button
              class="chip-x"
              type="button"
              :aria-label="`Remove condition ${t.key}`"
              @click.stop="removeToken(i)"
            >×</button>
          </span>
        </template>
        <span
          v-if="i < tokens.length - 1"
          class="and-sep"
          aria-hidden="true"
        >and</span>
      </template>

      <button
        class="add-btn"
        type="button"
        :aria-expanded="popKind === 'fields'"
        aria-haspopup="dialog"
        data-testid="filter-add"
        title="Add a filter condition"
        @click.stop="openFieldPicker"
      >
        <TorIcon
          name="plus"
          :size="13"
        />
        <span class="tor-sr">Add filter condition</span>
      </button>

      <div class="inputrow">
        <input
          ref="inputEl"
          v-model="input"
          class="fb-input"
          type="text"
          role="combobox"
          :aria-expanded="suggestions.length > 0"
          aria-controls="fb-suggest"
          aria-autocomplete="list"
          :placeholder="tokens.length ? 'Add field or saved filter…' : 'Filter: field, saved filter, or RSQL'"
          spellcheck="false"
          data-testid="filter-input"
          @keydown="onKeydown"
          @focus="inputFocused = true; setEditing(true); if (!input.trim() && !popKind) openFieldPicker()"
          @blur="inputFocused = false; blurClose(); if (!popKind) setEditing(false)"
        >
        <ul
          v-if="suggestions.length"
          id="fb-suggest"
          class="suggest"
          role="listbox"
          aria-label="Filter suggestions"
        >
          <li
            v-for="(s, i) in suggestions"
            :key="s.kind + s.value"
            role="option"
            :aria-selected="i === active"
            class="suggest-item"
            :class="{ active: i === active }"
            @mousedown.prevent="pickSuggestion(s)"
            @mousemove="active = i"
          >
            <span class="suggest-kind">{{ s.kind === 'saved-filter' ? '★ saved' : 'field' }}</span>
            <span class="suggest-value">{{ s.value }}</span>
            <span
              v-if="s.label && s.label !== s.value"
              class="suggest-label"
            >{{ s.label }}</span>
          </li>
        </ul>
      </div>

      <span class="bar-actions">
        <button
          class="bar-btn"
          type="button"
          :class="{ on: power }"
          title="Power mode: raw RSQL text"
          aria-label="Toggle raw RSQL mode"
          data-testid="filter-power"
          @click.stop="togglePower"
        >
          <TorIcon
            name="terminal"
            :size="12"
          />
        </button>
        <button
          class="bar-btn"
          type="button"
          title="Filter syntax help"
          aria-label="Filter syntax help"
          @click.stop="helpOpen = true"
        >
          <TorIcon
            name="help"
            :size="12"
          />
        </button>
      </span>
    </div>

    <!-- + field picker popover -->
    <div
      v-if="popKind === 'fields'"
      class="popover"
      role="dialog"
      aria-label="Pick a filter field"
      data-testid="filter-popover"
      @keydown.esc="closePopovers()"
    >
      <div class="pop-head">
        <p class="pop-title">
          Filter by field
        </p>
        <button
          class="pop-x"
          type="button"
          aria-label="Close field picker"
          @click="closePopovers()"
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
        placeholder="Search all fields…"
        spellcheck="false"
        @keydown.esc="pickStep === 1 && !fieldSearch ? (pickStep = 0) : closePopovers()"
      >
      <p
        v-if="fieldsLoading"
        class="pop-note"
      >
        loading fields…
      </p>

      <!-- TYPE-FIRST (add-settings-ux): step 1 = the groups/types; typing
           in the search jumps straight to a flat field list (the old path) -->
      <ul
        v-else-if="!fieldSearch.trim() && pickStep === 0"
        class="pop-list"
        data-testid="filter-type-list"
      >
        <li
          v-for="g in fieldGroups"
          :key="g.key"
        >
          <button
            class="pop-row group-row"
            type="button"
            @click="pickType = g.key; pickStep = 1"
          >
            <span class="group-name">{{ g.label }}</span>
            <span
              v-if="g.hint"
              class="pop-row-label"
            >{{ g.hint }}</span>
            <span class="group-count tor-nums">{{ g.fields.length }}</span>
            <TorIcon
              name="chevron-right"
              :size="13"
            />
          </button>
        </li>
        <li v-if="!fieldGroups.length">
          <p class="pop-note">
            No fields available for this context.
          </p>
        </li>
      </ul>

      <!-- step 2: the chosen type's fields (search overrides to flat) -->
      <template v-else>
        <button
          v-if="pickStep === 1 && !fieldSearch.trim()"
          class="pop-back"
          type="button"
          data-testid="filter-type-back"
          @click="pickStep = 0"
        >
          <TorIcon
            name="back"
            :size="13"
          />
          {{ fieldGroups.find(g => g.key === pickType)?.label ?? 'Types' }}
        </button>
        <ul
          v-if="!fieldsLoading"
          class="pop-list"
        >
          <li
            v-for="f in shownFields"
            :key="f.value"
          >
            <button
              class="pop-row"
              type="button"
              @click="chooseField(f)"
            >
              <span class="tor-mono">{{ f.value }}</span>
              <span
                v-if="f.label && f.label !== f.value"
                class="pop-row-label"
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
    </div>

    <!-- condition popover: operator submenu + values + No value -->
    <div
      v-if="popKind === 'cond' && work"
      class="popover"
      role="dialog"
      :aria-label="`Condition ${work.key}`"
      data-testid="filter-popover"
      @keydown.esc="closePopovers()"
    >
      <div class="pop-head">
        <p class="pop-title tor-mono">
          {{ work.key }}
        </p>
        <button
          class="pop-x"
          type="button"
          aria-label="Close condition editor"
          @click="closePopovers()"
        >
          <TorIcon
            name="x"
            :size="13"
          />
        </button>
      </div>

      <!-- Filter conditions submenu: the operator + what it means -->
      <div class="cond-op">
        <span
          id="fb-op-label"
          class="cond-op-label"
        >Filter conditions</span>
        <NSelect
          :value="work.op"
          :options="opOptions"
          size="small"
          :consistent-menu-width="false"
          style="width: 108px"
          aria-labelledby="fb-op-label"
          @update:value="setOp"
        />
      </div>
      <p class="pop-note">
        {{ OP_HELP[work.op] ?? work.op }}
      </p>

      <input
        id="filter-value-search"
        v-model="valueSearch"
        class="pop-search"
        type="text"
        placeholder="Search values…"
        spellcheck="false"
        data-testid="filter-value-search"
        @keydown.enter.prevent="addFreeValue"
        @keydown.esc="closePopovers()"
      >
      <p
        v-if="valuesLoading"
        class="pop-note"
      >
        suggesting values…
      </p>
      <ul
        v-else
        class="pop-list"
      >
        <li v-if="!shownValues.length && valueSearch.trim()">
          <button
            class="pop-row"
            type="button"
            @click="addFreeValue"
          >
            <span class="tor-mono">add “{{ valueSearch.trim() }}”…</span>
          </button>
        </li>
        <li
          v-for="v in shownValues"
          :key="v.value"
        >
          <label class="pop-check">
            <input
              type="checkbox"
              class="checkbox"
              :checked="work.values.includes(v.value)"
              @change="toggleValue(v.value, ($event.target as HTMLInputElement).checked)"
            >
            <span class="tor-mono">{{ v.value }}</span>
            <span
              v-if="v.count !== undefined"
              class="pop-count tor-nums"
            >{{ v.count }}</span>
          </label>
        </li>
      </ul>

      <!-- { } No value: match items where the field is empty/absent -->
      <label class="pop-check novalue">
        <span class="nv-glyph tor-mono">{ }</span>
        <span>No value</span>
        <input
          type="checkbox"
          class="switch"
          role="switch"
          :checked="work.noValue"
          data-testid="filter-no-value"
          @change="setNoValue(($event.target as HTMLInputElement).checked)"
        >
      </label>
    </div>

    <FilterHelpDialog
      v-if="helpOpen"
      @close="helpOpen = false"
    />
  </div>
</template>

<style scoped>
.fbuilder {
  position: relative;
  flex: 1;
  min-width: 220px;
  max-width: 560px;
}
/* ONE box: [field chip + value chips…] [+] [input] [power|help] */
.bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
  min-height: 32px;
  padding: 3px 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  row-gap: 3px;
}
.bar:focus-within {
  border-color: var(--color-border-strong);
}
.add-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
  cursor: pointer;
  flex: none;
}
.add-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.inputrow {
  position: relative;
  flex: 1;
  min-width: 140px;
  display: flex;
  align-items: center;
}
.fb-input {
  width: 100%;
  height: 24px;
  padding: 0 4px;
  border: 0;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.fb-input:focus {
  outline: none;
}
.fb-input::placeholder {
  color: var(--color-text-muted);
}
.bar-actions {
  display: inline-flex;
  gap: 2px;
  flex: none;
}
.bar-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
}
.bar-btn:hover,
.bar-btn.on {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}

/* chip pair: quiet field chip + bright value chips */
.chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 260px;
  font-size: var(--tor-text-xs);
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  color: var(--tor-chip-text);
}
.chip.field {
  border: 0;
  background: var(--color-control-bg-hover);
  cursor: pointer;
  font: inherit;
  padding: 2px 4px 2px 9px;
}
.chip.field:hover {
  background: var(--color-row-bg-hover);
}
.chip.field:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.chip-op {
  color: var(--color-text-muted);
  font-family: var(--tor-font-mono);
  font-size: 11px;
}
.chip.value {
  padding: 2px 4px 2px 9px;
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border);
  color: var(--color-intent-primary-text);
}
.chip.value.empty {
  background: var(--color-control-bg);
  border-color: var(--color-border-subtle);
  color: var(--color-text-muted);
}
.chip.raw {
  font-family: var(--tor-font-mono);
  padding: 2px 4px 2px 9px;
}
.chip-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chip-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: none;
  color: inherit;
  opacity: 0.7;
  cursor: pointer;
  padding: 2px 4px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  line-height: 1;
}
.chip-x:hover {
  opacity: 1;
  background: var(--color-control-bg-hover);
}
.and-sep {
  font-size: 11px;
  color: var(--color-text-muted);
  font-style: italic;
  flex: none;
}

/* power mode */
.bar.power {
  gap: 6px;
  color: var(--color-text-muted);
}
.power-input {
  flex: 1;
  min-width: 120px;
  height: 24px;
  border: 0;
  background: transparent;
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
}
.power-input:focus {
  outline: none;
}

/* suggestions dropdown */
.suggest {
  position: absolute;
  z-index: 40;
  top: calc(100% + 6px);
  left: 0;
  right: 0;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-md);
  max-height: 300px;
  overflow: auto;
}
.suggest-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 8px;
  border-radius: var(--tor-radius-control);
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
  min-width: 64px;
  flex: none;
}
.suggest-value {
  font-family: var(--tor-font-mono);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.suggest-label {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 45%;
}

/* popovers (field picker + condition) */
.popover {
  position: absolute;
  z-index: 41;
  top: calc(100% + 6px);
  left: 0;
  width: 320px;
  max-width: calc(100vw - 48px);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-md);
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
.pop-x {
  display: inline-flex;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  padding: 3px;
  border-radius: var(--tor-radius-control);
}
.pop-x:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.pop-search {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.pop-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pop-list {
  list-style: none;
  margin: 0;
  padding: 0;
  max-height: 220px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.pop-row {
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
.pop-row:hover {
  background: var(--color-control-bg-hover);
}
.pop-row-label {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* type-first picker rows (add-settings-ux): group entries + the back button */
.group-row {
  align-items: center;
}
.group-name {
  font-weight: 500;
}
.group-row .pop-row-label {
  margin-left: 0;
  flex: 1;
}
.group-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  padding: 0 7px;
  border: 1px solid var(--color-border-subtle);
  border-radius: 999px;
  line-height: 16px;
}
.group-row :deep(svg) {
  color: var(--color-text-muted);
}
.pop-back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin: 2px 0 4px;
  padding: 3px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pop-back:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pop-check {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 5px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.pop-check:hover {
  background: var(--color-control-bg-hover);
}
.pop-check .checkbox {
  accent-color: var(--color-intent-primary-bg);
}
.pop-count {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.cond-op {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.cond-op-label {
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.cond-op :deep(.n-base-selection) {
  --n-height: 28px !important;
  border-radius: var(--tor-radius-control);
}
/* No value row: quiet, separated — the last word on the condition */
.pop-check.novalue {
  margin-top: var(--tor-space-1);
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-2);
  color: var(--color-text-secondary);
}
.nv-glyph {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pop-check.novalue .switch {
  margin-left: auto;
  accent-color: var(--color-intent-primary-bg);
}
</style>
