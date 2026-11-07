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
import type { FilterGroup, SavedFilter, Suggestion } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { OPS, fromRsqlChains, isChip, toRsqlChains, type Chip, type FilterToken, type Op } from '@/lib/rsql'
import { CASE_FIELDS, scalarComparable } from '@/lib/caseFields'
import { useFilterEditStore } from '@/stores/filterEdit'
import TorIcon from './TorIcon.vue'
import FilterHelpDialog from './FilterHelpDialog.vue'

const props = defineProps<{ filter: string }>()
const emit = defineEmits<{ 'update:filter': [value: string] }>()

const editStore = useFilterEditStore()
const route = useRoute()
const toast = useToastStore()

function caseFieldDef(key: string) {
  return CASE_FIELDS.find((f) => f.value === key)
}

const onCases = computed(() => route.name === 'cases')
/** which field registry gates comparators (testrun vs case kinds) */
const fieldContext = computed<'testruns' | 'cases'>(() => (onCases.value ? 'cases' : 'testruns'))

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

/** scalar comparators (>, >=, <, <=) read as ranges — they only make
 *  sense on numeric/date kinds (spec 4: disabled for non-numeric) */
const SCALAR_OPS = new Set(['=gt=', '=ge=', '=lt=', '=le='])

const condOpOptions = computed(() =>
  opOptions.map((o) => ({
    ...o,
    disabled: SCALAR_OPS.has(o.value) && !scalarComparable(work.value?.key ?? '', fieldContext.value),
  })),
)

// --- model ---------------------------------------------------------------------
//
// tokens live in OR-CHAINS (add-query-builder-v2): chains join with
// `,` (top-level OR, the server grammar: expr := andExpr (',' andExpr)*),
// terms within a chain with `;` (AND, binds tighter). Chips render as
// field+value pairs; anything the parser does not understand renders
// verbatim as a raw chip (the server stays the parser of record). A chip
// with an empty scalar value is the "No value" predicate (key=='');
// an =in=/=out= value is the comma-joined selection.

type Connector = 'and' | 'or'

const chains = computed<FilterToken[][]>(() => fromRsqlChains(props.filter))

/** flattened term list + the connector shown between consecutive terms
 *  (same chain = and, chain break = or — the pills the user toggles) */
const flat = computed<{ terms: { t: FilterToken; ci: number; ti: number }[]; gaps: Connector[] }>(() => {
  const terms: { t: FilterToken; ci: number; ti: number }[] = []
  const gaps: Connector[] = []
  chains.value.forEach((chain, ci) => {
    chain.forEach((t, ti) => {
      if (terms.length) gaps.push(ti === 0 ? 'or' : 'and')
      terms.push({ t, ci, ti })
    })
  })
  return { terms, gaps }
})

/** the connector the NEXT added term attaches with (pill before the +) */
const nextConn = ref<Connector>('and')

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

/** one update:filter per change — re-serialized from the full chain
 *  list (single navigation per change holds) */
function update(mutate: (list: FilterToken[][]) => void) {
  const list = chains.value.map((c) => [...c])
  mutate(list)
  emit('update:filter', toRsqlChains(list))
}

function removeTerm(ci: number, ti: number) {
  update((list) => {
    list[ci]?.splice(ti, 1)
    if (list[ci] && !list[ci].length) list.splice(ci, 1)
  })
}

function removeValue(ci: number, ti: number, v: string) {
  update((list) => {
    const t = list[ci]?.[ti]
    if (!isChip(t)) return
    const vals = valuesOf(t).filter((x) => x !== v)
    const next = chipOf(t.key, opOf(t), vals, false)
    if (next) list[ci]!.splice(ti, 1, next)
    else {
      list[ci]!.splice(ti, 1)
      if (!list[ci]!.length) list.splice(ci, 1)
    }
  })
}

/** toggle the connector between flat terms i and i+1: and→or splits the
 *  chain at that term, or→and merges the following chain in */
function toggleGap(i: number) {
  const terms = flat.value.terms
  if (i < 0 || i >= terms.length - 1) return
  const gap = flat.value.gaps[i]
  update((list) => {
    const a = terms[i]
    const b = terms[i + 1]
    if (gap === 'and') {
      // split a's chain after a: everything after a.ti detaches into a
      // new chain (b is by construction in that tail)
      const head = list[a.ci]!.slice(0, a.ti + 1)
      const tail = list[a.ci]!.slice(a.ti + 1)
      list.splice(a.ci, 1, head, tail)
      void b
    } else {
      // merge b's chain into a's
      const merged = [...(list[a.ci] ?? []), ...(list[b.ci] ?? [])]
      const lo = Math.min(a.ci, b.ci)
      list.splice(lo, 2, merged)
    }
  })
}

/** append a term: 'and' extends the last chain, 'or' starts a new one */
function addTerm(token: FilterToken, conn: Connector) {
  update((list) => {
    if (conn === 'and' && list.length) list[list.length - 1]!.push(token)
    else list.push([token])
  })
}

// --- popovers -------------------------------------------------------------------
//
// Popover surfaces, never more than one open:
//   'fields' — the + entry: templates on top + field picker (search + list)
//   'cond'   — a condition: op submenu + value search/checkboxes + No value
//   'save'   — save the current query as a named template
// 'cond' with condAt = null edits a NEW pending field (not yet committed).

type PopKind = null | 'fields' | 'cond' | 'save'
const popKind = ref<PopKind>(null)
/** chain coordinates of the token being edited (null = pending new) */
const condAt = ref<{ ci: number; ti: number } | null>(null)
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
  void loadSaved()
  void loadFilterGroups()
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

/** open the condition popover for the term at (ci, ti), or a new field when null */
function openCondition(at: { ci: number; ti: number } | null, key: string) {
  closePopovers(true)
  popKind.value = 'cond'
  condAt.value = at
  const t = at ? chains.value[at.ci]?.[at.ti] : null
  work.value = {
    key,
    op: t && isChip(t) && scalarComparable(key, fieldContext.value) ? t.op : (t ? opOf(t) : '=='),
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
  condAt.value = null
  work.value = null
  suggestions.value = []
  if (!keepEditing && !inputFocused.value) setEditing(false)
}

function chooseField(f: Suggestion) {
  openCondition(null, f.value)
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

/** push the working condition into the chain list (single event) */
function commitWork() {
  const w = work.value
  if (!w) return
  const chip = chipOf(w.key, w.op, w.values, w.noValue)
  const at = condAt.value
  if (!chip) {
    if (at) {
      const ci = at.ci
      update((list) => {
        list[ci]?.splice(at.ti, 1)
        if (list[ci] && !list[ci].length) list.splice(ci, 1)
      })
    }
    return // pending new condition with nothing chosen yet: stays open
  }
  if (at) update((list) => (list[at.ci] ? list[at.ci]!.splice(at.ti, 1, chip) : undefined))
  else {
    // a new condition attaches with the trailing connector's choice.
    // chains.value is still the pre-emit snapshot here — compute the
    // landing address from it, then commit (the next render matches).
    const conn = nextConn.value
    const landed = conn === 'and' && chains.value.length
      ? { ci: chains.value.length - 1, ti: chains.value[chains.value.length - 1]!.length }
      : { ci: chains.value.length, ti: 0 }
    addTerm(chip, conn)
    condAt.value = landed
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
    savedFilters.value = Array.isArray(env.data) ? env.data : []
  } catch {
    savedFilters.value = []
  }
}

// --- templates on top (add-query-builder-v2 items 7 + 8) ------------------------
//
// Saved filters double as builder TEMPLATES: selectable as a starting
// point at the top of the field picker, organized into groups. Grouping
// edits (rename / new group / move) are SESSION-LOCAL by default — an
// ad-hoc layout for this query session; the explicit Save action writes
// them through (PATCH group entities, PUT each moved filter's group).

const filterGroups = ref<FilterGroup[]>([])
/** session-local overlay: original group name → display name */
const groupRenames = ref<Record<string, string>>({})
/** session-local groups that exist only in this session */
const newGroups = ref<string[]>([])
/** session-local moves: filter id → group name ('' = ungrouped) */
const filterMoves = ref<Record<string, string>>({})
const templatesOpen = ref(true)
const newGroupOpen = ref(false)
const renamingGroup = ref<string | null>(null)
const renameGroupValue = ref('')
const movingFilter = ref<SavedFilter | null>(null)
const newGroupName = ref('')
const savingTemplate = ref(false)
let tplSeq = 0

async function loadFilterGroups() {
  const project = projectForSuggest()
  if (!project) return
  const mySeq = ++tplSeq
  try {
    const env = await api<{ data: FilterGroup[] }>(`/api/v1/projects/${project}/settings/filter-groups`)
    if (mySeq === tplSeq) filterGroups.value = Array.isArray(env.data) ? env.data : []
  } catch {
    if (mySeq === tplSeq) filterGroups.value = [] // registry unreadable: flat list
  }
}

/** display name for a group (session rename applied) */
function groupLabel(name: string): string {
  return groupRenames.value[name] ?? name
}

/** groups in display order: named entities (position), then ad-hoc new
 *  groups (empty ones render too — the user just made them), then any
 *  stored group name without an entity, then Ungrouped last; every
 *  saved filter lands in exactly one (moves override the stored group) */
const templateGroups = computed<{ name: string; label: string; filters: SavedFilter[] }[]>(() => {
  const buckets = new Map<string, SavedFilter[]>()
  for (const f of savedFilters.value) {
    const g = f.id in filterMoves.value ? filterMoves.value[f.id]! : (f.group ?? '')
    const arr = buckets.get(g) ?? []
    arr.push(f)
    buckets.set(g, arr)
  }
  const entityNames = filterGroups.value.map((g) => g.name)
  const orderedNames = [
    ...entityNames,
    ...newGroups.value,
    ...[...buckets.keys()].filter(
      (n) => !entityNames.includes(n) && !newGroups.value.includes(n) && n !== '',
    ),
  ]
  const seen = new Set<string>()
  const out: { name: string; label: string; filters: SavedFilter[] }[] = []
  for (const name of orderedNames) {
    if (seen.has(name)) continue
    seen.add(name)
    out.push({ name, label: groupLabel(name), filters: buckets.get(name) ?? [] })
  }
  if (buckets.has('')) out.push({ name: '', label: 'Ungrouped', filters: buckets.get('')! })
  return out
})

const templateEditsDirty = computed(
  () => Object.keys(groupRenames.value).length > 0 || newGroups.value.length > 0 || Object.keys(filterMoves.value).length > 0,
)

/** apply a template: whole-expression replace, ONE update event (the
 *  single-navigation contract) — same as the type-in saved suggestion */
function applyTemplate(f: SavedFilter) {
  closePopovers()
  emit('update:filter', f.filter)
}

function startRenameGroup(name: string) {
  renamingGroup.value = name
  renameGroupValue.value = groupLabel(name)
}

/** rename stays session-local (the overlay), never an API call */
function commitRenameGroup() {
  const name = renamingGroup.value
  renamingGroup.value = null
  const next = renameGroupValue.value.trim()
  if (!name || !next || next === groupLabel(name)) return
  groupRenames.value = { ...groupRenames.value, [name]: next }
}

function startNewGroup() {
  newGroupOpen.value = true
  templatesOpen.value = true
  void nextTick(() => document.getElementById('template-group-name')?.focus())
}

function addSessionGroup() {
  const name = newGroupName.value.trim()
  newGroupName.value = ''
  newGroupOpen.value = false
  if (!name || templateGroups.value.some((g) => g.label === name)) return
  newGroups.value = [...newGroups.value, name]
  templatesOpen.value = true
}

/** move a filter into a group — session-local until persisted */
function moveFilter(f: SavedFilter, group: string) {
  movingFilter.value = null
  filterMoves.value = { ...filterMoves.value, [f.id]: group }
}

/** the explicit save action: write renames (PATCH the entities whose
 *  stored name matches — the server follows the filters along), create
 *  ad-hoc groups as entities, and PUT each moved filter's group. */
async function persistTemplateEdits() {
  const project = projectForSuggest()
  if (!project) return
  savingTemplate.value = true
  try {
    for (const [oldName, newName] of Object.entries(groupRenames.value)) {
      const entity = filterGroups.value.find((g) => g.name === oldName)
      if (entity) {
        await api(`/api/v1/projects/${project}/settings/filter-groups/${entity.id}`, {
          method: 'PATCH',
          body: { name: newName },
        })
      } else {
        await api(`/api/v1/projects/${project}/settings/filter-groups`, {
          method: 'POST',
          body: { name: newName, position: 0 },
        })
      }
    }
    for (const name of newGroups.value) {
      if (name in groupRenames.value) continue // created by the rename pass
      await api(`/api/v1/projects/${project}/settings/filter-groups`, {
        method: 'POST',
        body: { name, position: 0 },
      })
    }
    // moves follow renames: a filter moved into group "A" that this
    // save renames to "B" must PUT "B" — the PATCH has already retired
    // the old name (rename-follows-filters makes the entity the source
    // of truth; the PUT's string must land on the NEW name)
    for (const [id, group] of Object.entries(filterMoves.value)) {
      await api(`/api/v1/projects/${project}/filters/${id}`, {
        method: 'PUT',
        body: { group: groupRenames.value[group] ?? group },
      })
    }
    groupRenames.value = {}
    newGroups.value = []
    filterMoves.value = {}
    await Promise.all([loadFilterGroups(), loadSaved()])
  } finally {
    savingTemplate.value = false
  }
}

function openSavePopover() {
  closePopovers(true)
  popKind.value = 'save'
  setEditing(true)
  void loadFilterGroups()
  void nextTick(() => document.querySelector<HTMLInputElement>('[data-testid="filter-save-name"]')?.focus())
}

// --- save the current query as a template ---------------------------------------

const saveName = ref('')
const saveGroup = ref('')

async function saveCurrentAsTemplate() {
  const project = projectForSuggest()
  const name = saveName.value.trim()
  if (!project || !name || !props.filter.trim()) return
  savingTemplate.value = true
  try {
    await api(`/api/v1/projects/${project}/filters`, {
      method: 'POST',
      body: { name, filter: props.filter, favorite: false, group: saveGroup.value },
    })
    saveName.value = ''
    saveGroup.value = ''
    closePopovers()
    await loadSaved()
    toast.success(`Saved filter "${name}"`)
  } catch (err) {
    toast.error(`Save failed: ${(err as Error).message}`)
  } finally {
    savingTemplate.value = false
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
  if (s.kind === 'key') openCondition(null, s.value)
}

/** typed RSQL joins the current expression: with the trailing connector
 *  on 'and' a single parsed chain extends the last chain; every other
 *  parsed chain starts its own (top-level OR — the server grammar). */
function commitRaw() {
  const v = input.value.trim()
  input.value = ''
  suggestions.value = []
  if (!v) return
  const parsed = fromRsqlChains(v)
  if (!parsed.length) return
  update((list) => {
    for (const chain of parsed) {
      if (nextConn.value === 'and' && chain.length === 1 && list.length) {
        list[list.length - 1]!.push(...chain)
      } else {
        list.push([...chain])
      }
    }
  })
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
  } else if (e.key === 'Backspace' && !input.value && flat.value.terms.length) {
    const last = flat.value.terms[flat.value.terms.length - 1]!
    removeTerm(last.ci, last.ti)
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
        v-for="(term, i) in flat.terms"
        :key="`${term.ci}:${term.ti}`"
      >
        <!-- raw token: kept verbatim (server is the parser of record) -->
        <span
          v-if="!isChip(term.t)"
          class="chip raw"
        >
          <span class="chip-text tor-mono">{{ term.t.raw }}</span>
          <button
            class="chip-x"
            type="button"
            :aria-label="`Remove filter ${term.t.raw}`"
            @click.stop="removeTerm(term.ci, term.ti)"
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
            :aria-label="`Edit condition ${term.t.key} ${OP_SYMBOL[term.t.op] ?? term.t.op}`"
            :aria-expanded="popKind === 'cond' && condAt?.ci === term.ci && condAt?.ti === term.ti"
            aria-haspopup="dialog"
            @click.stop="openCondition({ ci: term.ci, ti: term.ti }, term.t.key)"
          >
            <span class="chip-text">{{ term.t.key }}</span>
            <span class="chip-op">{{ OP_SYMBOL[term.t.op] ?? term.t.op }}</span>
          </button>
          <span
            v-if="noValue(term.t)"
            class="chip value"
          >no value
            <button
              class="chip-x"
              type="button"
              :aria-label="`Remove ${term.t.key} no-value`"
              @click.stop="removeValue(term.ci, term.ti, '')"
            >×</button>
          </span>
          <span
            v-for="v in valuesOf(term.t)"
            :key="v"
            class="chip value"
          >
            <span class="chip-text">{{ v }}</span>
            <button
              class="chip-x"
              type="button"
              :aria-label="`Remove value ${v} from ${term.t.key}`"
              @click.stop="removeValue(term.ci, term.ti, v)"
            >
              <TorIcon
                name="x"
                :size="11"
              />
            </button>
          </span>
          <span
            v-if="!valuesOf(term.t).length && !noValue(term.t)"
            class="chip value empty"
          >any value
            <button
              class="chip-x"
              type="button"
              :aria-label="`Remove condition ${term.t.key}`"
              @click.stop="removeTerm(term.ci, term.ti)"
            >×</button>
          </span>
        </template>
        <!-- the chained builder's connector: and keeps the term in this
             chain, or breaks to a new one (the pill toggles; serialized
             as ; / , per the server grammar) -->
        <button
          v-if="i < flat.terms.length - 1"
          class="conn"
          type="button"
          :data-testid="`filter-conn-${i}`"
          :aria-label="
            flat.gaps[i] === 'and'
              ? `Combine with the next condition using AND (activate for OR)`
              : `Combine with the next condition using OR (activate for AND)`
          "
          :title="flat.gaps[i] === 'and' ? 'AND. Activate to switch to OR' : 'OR. Activate to switch to AND'"
          @click.stop="toggleGap(i)"
        >
          {{ flat.gaps[i] }}
        </button>
      </template>

      <!-- after a term, pick the connector, start again: this pill sets
           how the NEXT added term attaches (and extends the chain, or
           starts a new one) -->
      <button
        v-if="flat.terms.length"
        class="conn next"
        type="button"
        data-testid="filter-next-conn"
        :aria-label="
          nextConn === 'and'
            ? 'Next condition combines with AND (activate for OR)'
            : 'Next condition combines with OR (activate for AND)'
        "
        :title="nextConn === 'and' ? 'Next: AND. Activate for OR' : 'Next: OR. Activate for AND'"
        @click.stop="nextConn = nextConn === 'and' ? 'or' : 'and'"
      >
        {{ nextConn }}
      </button>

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
          :placeholder="flat.terms.length ? 'Add field or saved filter…' : 'Filter: field, saved filter, or RSQL'"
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
          :class="{ on: popKind === 'save' }"
          :disabled="!filter.trim()"
          :title="filter.trim() ? 'Save this query as a named filter' : 'Nothing to save yet — build a query first'"
          aria-label="Save this query as a named filter"
          data-testid="filter-save"
          @click.stop="popKind === 'save' ? closePopovers() : openSavePopover()"
        >
          <TorIcon
            name="save"
            :size="12"
          />
        </button>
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

    <!-- save-current popover: name the query, file it in a group -->
    <div
      v-if="popKind === 'save'"
      class="popover save-pop"
      role="dialog"
      aria-label="Save this query as a filter"
      data-testid="filter-save-popover"
      @keydown.esc="closePopovers()"
    >
      <div class="pop-head">
        <p class="pop-title">
          Save this query
        </p>
        <button
          class="pop-x"
          type="button"
          aria-label="Close save dialog"
          @click="closePopovers()"
        >
          <TorIcon
            name="x"
            :size="13"
          />
        </button>
      </div>
      <p class="pop-note tor-mono save-preview">
        {{ filter || '(empty)' }}
      </p>
      <input
        v-model="saveName"
        class="pop-search"
        type="text"
        placeholder="Filter name…"
        spellcheck="false"
        data-testid="filter-save-name"
        @keydown.enter.prevent="saveCurrentAsTemplate"
      >
      <div class="cond-op">
        <span class="cond-op-label">Group</span>
        <NSelect
          v-model:value="saveGroup"
          :options="[
            { label: 'No group', value: '' },
            ...templateGroups.filter((g) => g.name !== '').map((g) => ({ label: g.label, value: g.label })),
          ]"
          size="small"
          :consistent-menu-width="false"
          style="width: 168px"
          aria-label="Group for the saved filter"
        />
      </div>
      <button
        class="tpl-save-btn"
        type="button"
        :disabled="!saveName.trim() || !filter.trim() || savingTemplate"
        data-testid="filter-save-commit"
        @click="saveCurrentAsTemplate"
      >
        Save filter
      </button>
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

      <!-- TEMPLATES ON TOP (item 7): saved filters as starting points,
           grouped; ad-hoc regrouping/rename is session-local (item 8)
           until the explicit save. Hidden while searching fields. -->
      <div
        v-if="!fieldSearch.trim() && pickStep === 0"
        class="tpl"
        data-testid="filter-templates"
      >
        <div class="tpl-head">
          <button
            class="tpl-toggle"
            type="button"
            :aria-expanded="templatesOpen"
            @click="templatesOpen = !templatesOpen"
          >
            <TorIcon
              :name="templatesOpen ? 'chevron-down' : 'chevron-right'"
              :size="12"
            />
            Templates
            <span class="tpl-count tor-nums">{{ savedFilters.length }}</span>
          </button>
          <span class="tpl-actions">
            <button
              v-if="templateEditsDirty"
              class="tpl-chip-btn persist"
              type="button"
              data-testid="template-persist"
              :disabled="savingTemplate"
              title="Write the session's grouping changes to the server"
              @click="persistTemplateEdits"
            >Save changes</button>
            <span
              v-else-if="Object.keys(groupRenames).length || newGroups.length || Object.keys(filterMoves).length"
              class="tpl-saved-note"
            >saved</span>
            <button
              class="tpl-chip-btn"
              type="button"
              title="New template group (this session until saved)"
              data-testid="template-new-group"
              @click="startNewGroup"
            >
              <TorIcon
                name="plus"
                :size="11"
              />
              group
            </button>
          </span>
        </div>
        <div
          v-if="newGroupOpen"
          class="tpl-newgroup"
        >
          <input
            v-model="newGroupName"
            class="pop-search"
            type="text"
            placeholder="Group name…"
            spellcheck="false"
            data-testid="template-group-name"
            @keydown.enter.prevent="addSessionGroup"
            @keydown.esc="newGroupOpen = false"
          >
          <button
            class="tpl-chip-btn"
            type="button"
            @click="addSessionGroup"
          >
            Add
          </button>
        </div>
        <template v-if="templatesOpen">
          <div
            v-for="g in templateGroups"
            :key="g.name"
            class="tpl-group"
            data-testid="template-group"
          >
            <div class="tpl-group-head">
              <template v-if="renamingGroup === g.name">
                <input
                  v-model="renameGroupValue"
                  class="pop-search tpl-rename"
                  type="text"
                  aria-label="Rename group"
                  spellcheck="false"
                  @keydown.enter.prevent="commitRenameGroup"
                  @keydown.esc="renamingGroup = null"
                >
                <button
                  class="tpl-chip-btn"
                  type="button"
                  @click="commitRenameGroup"
                >
                  Rename
                </button>
              </template>
              <template v-else>
                <span class="tpl-group-name">{{ g.label }}</span>
                <span class="tpl-count tor-nums">{{ g.filters.length }}</span>
                <button
                  v-if="g.name !== ''"
                  class="tpl-icon-btn"
                  type="button"
                  :aria-label="`Rename group ${g.label}`"
                  title="Rename this group (this session until saved)"
                  @click="startRenameGroup(g.name)"
                >
                  <TorIcon
                    name="pencil"
                    :size="11"
                  />
                </button>
              </template>
            </div>
            <div
              v-for="f in g.filters"
              :key="f.id"
              class="tpl-row"
              :data-template="f.name"
            >
              <button
                class="tpl-apply"
                type="button"
                :title="`Apply “${f.name}” — ${f.filter}`"
                @click="applyTemplate(f)"
              >
                <TorIcon
                  :name="f.favorite ? 'star' : 'play'"
                  :size="11"
                  class="tpl-row-icon"
                />
                <span class="tpl-row-name">{{ f.name }}</span>
                <span class="tpl-row-filter tor-mono">{{ f.filter }}</span>
              </button>
              <span
                v-if="movingFilter?.id === f.id"
                class="tpl-move"
              >
                <button
                  v-for="opt in templateGroups"
                  :key="`mv-${opt.name}`"
                  class="tpl-chip-btn"
                  type="button"
                  :title="opt.name === '' ? 'Move out of any group' : `Move to ${opt.label}`"
                  @click="moveFilter(f, opt.name)"
                >{{ opt.label }}</button>
              </span>
              <button
                v-else
                class="tpl-icon-btn"
                type="button"
                :aria-label="`Move ${f.name} to another group`"
                title="Move to another group (this session until saved)"
                @click="movingFilter = f"
              >
                <TorIcon
                  name="tag"
                  :size="11"
                />
              </button>
            </div>
          </div>
          <p
            v-if="!savedFilters.length"
            class="pop-note"
          >
            No saved filters yet. Build a query, then save it with the save icon.
          </p>
        </template>
      </div>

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

      <!-- Filter conditions submenu: the operator + what it means.
           Scalar comparators are disabled for categorical kinds (labels,
           vocabularies, plain text) — the dropdown answers per kind. -->
      <div class="cond-op">
        <span
          id="fb-op-label"
          class="cond-op-label"
        >Filter conditions</span>
        <NSelect
          :value="work.op"
          :options="condOpOptions"
          size="small"
          :consistent-menu-width="false"
          style="width: 108px"
          aria-labelledby="fb-op-label"
          @update:value="setOp"
        />
      </div>
      <p class="pop-note">
        {{
          SCALAR_OPS.has(work.op) && !scalarComparable(work.key, fieldContext)
            ? `${work.key} is categorical: switch the operator or pick values`
            : (OP_HELP[work.op] ?? work.op)
        }}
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
  font-size: var(--tor-text-2xs);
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
/* connector pills: and keeps a term in the chain, or breaks to a new
 * one — serialized as ; / , (the server's AND/OR) */
.conn {
  display: inline-flex;
  align-items: center;
  padding: 1px 6px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  font-style: italic;
  cursor: pointer;
  flex: none;
}
.conn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.conn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.conn.next {
  border: 1px dashed var(--color-border-default);
}
.conn.next:hover {
  border-color: var(--color-border-strong);
  border-style: solid;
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

/* templates on top (the field picker's leading section) */
.tpl {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-bottom: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  margin-bottom: var(--tor-space-1);
}
.tpl-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.tpl-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 0;
  background: none;
  padding: 2px 4px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  cursor: pointer;
}
.tpl-toggle:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tpl-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: 999px;
  line-height: 15px;
  letter-spacing: 0;
  text-transform: none;
}
.tpl-actions {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.tpl-chip-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.tpl-chip-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tpl-chip-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.tpl-chip-btn.persist {
  border-color: var(--color-accent-border);
  color: var(--color-intent-primary-text);
}
.tpl-saved-note {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.tpl-newgroup {
  display: flex;
  gap: var(--tor-space-2);
  align-items: center;
}
.tpl-newgroup .pop-search {
  flex: 1;
}
.tpl-group {
  display: flex;
  flex-direction: column;
}
.tpl-group-head {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
}
.tpl-group-name {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  font-weight: 500;
}
.tpl-rename {
  flex: 1;
  height: 24px;
}
.tpl-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: none;
  padding: 3px;
  border-radius: var(--tor-radius-control);
  color: var(--color-icon-muted);
  cursor: pointer;
  visibility: hidden;
}
.tpl-row:hover .tpl-icon-btn,
.tpl-group-head:hover .tpl-icon-btn,
.tpl-icon-btn:focus-visible {
  visibility: visible;
}
.tpl-icon-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tpl-row {
  display: flex;
  align-items: center;
  gap: 4px;
  width: 100%;
  border-radius: var(--tor-radius-control);
}
.tpl-row:hover {
  background: var(--color-control-bg-hover);
}
.tpl-apply {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
  padding: 4px 8px;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.tpl-apply:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tpl-row-icon {
  color: var(--color-text-muted);
}
.tpl-row-name {
  flex: none;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tpl-row-filter {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tpl-move {
  display: inline-flex;
  gap: 4px;
  padding: 2px 8px 2px 0;
  flex-wrap: wrap;
  justify-content: flex-end;
}
.tpl-list {
  max-height: 200px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
/* save-current popover */
.save-pop {
  width: 300px;
}
.save-preview {
  margin: 0;
  max-height: 60px;
  overflow: hidden;
  font-size: var(--tor-text-xs);
}
.tpl-save-btn {
  align-self: flex-start;
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 0 14px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tpl-save-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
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
