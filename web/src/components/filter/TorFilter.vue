<script setup lang="ts">
/**
 * TorFilter (fix-filter-unification): THE one filter component, every
 * surface. FilterBuilder's successor. The context prop (from
 * lib/filterContexts) selects which field groups apply — the component
 * NEVER infers context from the route (the old onCases hack is dead).
 *
 * Design law highlights (design.md):
 *  - §1.3 the one-height law: every bar child is exactly
 *    --tor-filter-token-h (24) with a declared height and the
 *    font:inherit reset; the bar is --tor-control-h (32). Gated by a
 *    component test in both themes + .tor-type-v1.
 *  - §2 multi-line: one line at rest with a +N overflow counter
 *    (measured, never horizontal scroll); focus-within grows an
 *    OVERLAY (host keeps a 32px slot) capped at 3 lines then scrolls
 *    with the input row pinned; the Expand dialog (opt-in) carries a
 *    block TorFilter + the two-way RSQL lane on a DRAFT.
 *  - §3 named tokens: a saved filter renders as bookmark + name +
 *    scope glyph; the URL keeps the FULL RSQL in ?filter= plus ?saved=
 *    annotations — shared links never break (a dead annotation degrades
 *    to plain tokens).
 *  - §5/§6 the two-pane picker with cross-group type-ahead, prefix
 *    scoping and the value step; settings-defined fields only.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type { FilterGroup, SavedFilter, Suggestion } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { useFilterEditStore } from '@/stores/filterEdit'
import { useAuthStore } from '@/stores/auth'
import { canMaintainProject } from '@/lib/collab'
import { builtinEnumValues, 
  contextNoun,
  filterContains,
  fieldOf,
  joinConnector,
  loadFieldRegistries,
  normalizeRsql,
  offeredKeys,
  pickerGroups,
  scopeIcon,
  scopeWords,
  type FieldRegistries,
  type FilterContext,
  type PickerGroup,
} from '@/lib/filterContexts'
import { CASE_FIELDS, scalarComparable } from '@/lib/caseFields'
import { fromRsqlChains, highlightRsql, isChip, toRsqlChains, type Chip, type FilterToken, type Op } from '@/lib/rsql'
import TorIcon from '@/components/TorIcon.vue'
import FilterHelpDialog from '@/components/FilterHelpDialog.vue'
import TorFilterPicker from './TorFilterPicker.vue'
import TorFilterValueStep from './TorFilterValueStep.vue'

const props = withDefaults(
  defineProps<{
    filter: string
    /** the filter context (lib/filterContexts); optional in text mode */
    context?: FilterContext
    /** ?saved= annotations (comma-joined filter ids) */
    saved?: string
    layout?: 'bar' | 'block'
    mode?: 'rsql' | 'text'
    placeholder?: string
    /** server error text (400 / parse): the danger border + inline line */
    error?: string
    /** project override (default: route.params.project) */
    project?: string
    /** testid prefix for the text-mode shell (input/clear suffixes) */
    testid?: string
    /** the text-mode input's accessible label (defaults to placeholder) */
    label?: string
    /** nested-in-a-dialog mode (fix 4): the picker + condition
     *  popovers render IN FLOW inside the dialog body — they never
     *  escape the dialog's scroll pane or cover its footer */
    pickersInline?: boolean
    /** EMBEDDED (fix-report-defects-ux task 7, the owner's ask 9): this
     *  bar renders INSIDE the expand dialog (or the named-card edit) —
     *  the dialog's own chrome carries Expand and Help (the footer's
     *  Help button), so the nested bar hides its fullscreen and
     *  question-mark actions (Save stays: it saves the DRAFT, which is
     *  this bar's own model). */
    embedded?: boolean
    /** grammar hook for free-typed input (fix 6b): the report's
     *  words/tags/messages grammar maps to RSQL before the commit —
     *  bare text still parses into chips */
    rawGrammar?: (text: string) => string
  }>(),
  { saved: '', context: 'testruns', layout: 'bar', mode: 'rsql', placeholder: '', error: '', project: '', testid: '', label: '', pickersInline: false, embedded: false, rawGrammar: undefined },
)

const emit = defineEmits<{
  'update:filter': [value: string]
  'update:saved': [value: string]
}>()

const route = useRoute() as ReturnType<typeof useRoute> | undefined
const toast = useToastStore()
const editStore = useFilterEditStore()
const auth = useAuthStore()

const project = computed(() => props.project || ((route?.params?.project as string) ?? ''))
const noun = computed(() => contextNoun(props.context))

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

// ── the model (OR-chains; the server grammar) ─────────────────────────

type Connector = 'and' | 'or'

const chains = computed<FilterToken[][]>(() => fromRsqlChains(props.filter))

interface TermRef { t: FilterToken; ci: number; ti: number }
interface Segment { named?: SavedFilter; terms: TermRef[] }

const annotatedIds = computed(() =>
  props.saved.split(',').map((s) => s.trim()).filter(Boolean),
)

const savedFilters = ref<SavedFilter[]>([])

/** candidates for named-token collapse: annotated ids first (they win),
 *  then every other visible filter */
const namedCandidates = computed<SavedFilter[]>(() => {
  const byId = new Map(savedFilters.value.map((f) => [f.id, f]))
  const out: SavedFilter[] = []
  const seen = new Set<string>()
  for (const id of annotatedIds.value) {
    const f = byId.get(id)
    if (f && !seen.has(f.id)) {
      seen.add(f.id)
      out.push(f)
    }
  }
  for (const f of savedFilters.value) {
    if (!seen.has(f.id)) {
      seen.add(f.id)
      out.push(f)
    }
  }
  return out
})

/** coords covered by one saved filter: the whole query, one whole
 *  chain, or a single parenthesized raw token (design §3.2) */
function coverOf(f: SavedFilter): TermRef[] | null {
  const target = normalizeRsql(f.filter)
  if (!f.filter || !target) return null
  if (normalizeRsql(props.filter) === target) {
    return chains.value.flatMap((chain, ci) => chain.map((t, ti) => ({ t, ci, ti })))
  }
  for (let ci = 0; ci < chains.value.length; ci++) {
    const chain = chains.value[ci]!
    const serialized = toRsqlChains([chain])
    if (normalizeRsql(serialized) === target) {
      return chain.map((t, ti) => ({ t, ci, ti }))
    }
  }
  // one parenthesized raw token ANYWHERE (a top-level AND-term within
  // a chain: verdict==failed;(os==linux) collapses the group token)
  for (let ci = 0; ci < chains.value.length; ci++) {
    for (let ti = 0; ti < chains.value[ci]!.length; ti++) {
      const t = chains.value[ci]![ti]!
      if (
        !isChip(t) &&
        t.raw.startsWith('(') && t.raw.endsWith(')') &&
        normalizeRsql(t.raw) === target
      ) {
        return [{ t, ci, ti }]
      }
    }
  }
  // ONE BARE CHIP of a chain (fix 5, the combine law's other half):
  // a single-predicate template applied beside other conditions lives
  // as os==linux;verdict==failed — the template's term stays covered,
  // the named chip keeps rendering beside the other condition and the
  // ?saved= annotation never dies mid-combine
  for (let ci = 0; ci < chains.value.length; ci++) {
    for (let ti = 0; ti < chains.value[ci]!.length; ti++) {
      const t = chains.value[ci]![ti]!
      if (isChip(t) && normalizeRsql(`${t.key}${t.op}${t.value}`) === target) {
        return [{ t, ci, ti }]
      }
    }
  }
  return null
}

/** the display segments: a named cover is ONE segment (its coords
 *  are contiguous: the whole query, one chain, or one paren token);
 *  every plain term is its own segment so the connector pills between
 *  conditions render (the design's token order) */
const segments = computed<Segment[]>(() => {
  const covered = new Map<string, SavedFilter>()
  for (const f of namedCandidates.value) {
    const hit = coverOf(f)
    if (!hit) continue
    const key = `${hit[0]!.ci}:${hit[0]!.ti}`
    if (covered.has(key)) continue
    covered.set(key, f)
  }
  const out: Segment[] = []
  chains.value.forEach((chain, ci) => {
    chain.forEach((t, ti) => {
      const key = `${ci}:${ti}`
      const f = covered.get(key)
      const last = out[out.length - 1]
      if (f && last?.named === f) {
        last.terms.push({ t, ci, ti })
        return
      }
      out.push(f ? { named: f, terms: [{ t, ci, ti }] } : { terms: [{ t, ci, ti }] })
    })
  })
  return out
})

/** flat display items + the connector gaps between them */
interface DisplayItem {
  id: string
  seg: Segment
  firstTerm: TermRef
}
const items = computed<{ items: DisplayItem[]; gaps: Connector[] }>(() => {
  const items: DisplayItem[] = []
  const gaps: Connector[] = []
  for (const seg of segments.value) {
    const firstTerm = seg.terms[0]!
    if (items.length) {
      const prev = items[items.length - 1]!
      gaps.push(prev.firstTerm.ci === firstTerm.ci ? 'and' : 'or')
    }
    items.push({ id: `${firstTerm.ci}:${firstTerm.ti}`, seg, firstTerm })
  }
  return { items, gaps }
})

/** the still-matching annotation ids (dead annotations drop out) */
const activeAnnotations = computed(() =>
  segments.value.filter((s) => s.named).map((s) => s.named!.id),
)
watch(
  () => [props.saved, activeAnnotations.value.join(',')] as const,
  ([propIds, active]) => {
    // a filterless deep link (?saved= with no ?filter=) is still being
    // resolved by the host (the id is the durable handle): dropping the
    // annotation now would kill the link before its RSQL lands
    if (propIds !== active && !(props.filter.trim() === '' && annotatedIds.value.length > 0)) {
      emit('update:saved', active)
    }
  },
  { immediate: true },
)

// ── edits: ONE update:filter per change ───────────────────────────────

function update(mutate: (list: FilterToken[][]) => void) {
  const list = chains.value.map((c) => [...c])
  mutate(list)
  emit('update:filter', toRsqlChains(list))
}

function removeCoords(coords: TermRef[]) {
  update((list) => {
    for (const { ci, ti } of [...coords].sort((a, b) => b.ci - a.ci || b.ti - a.ti)) {
      list[ci]?.splice(ti, 1)
      if (list[ci] && !list[ci]!.length) list.splice(ci, 1)
    }
  })
}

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
function chipOf(key: string, op: Op, values: string[], nv: boolean): Chip | null {
  if (nv) return { key, op: '==', value: '' }
  if (!values.length) return null
  if (values.length > 1) return { key, op: op === '=out=' ? '=out=' : '=in=', value: values.join(',') }
  if (op === '=in=' || op === '=out=') return { key, op, value: values[0]! }
  return { key, op, value: values[0]! }
}

const nextConn = ref<Connector>('and')

// ── the value pill's inline edit (fix-report-defects-ux task 5, ask 7:
//    "click the value itself which should make it editable; other
//    filters open the listview") — enum fields open the condition
//    popover (the listview, prefilled by openCondition); text, number
//    and date fields edit IN PLACE: the pill's text becomes an input
//    seeded with the current value. Enter/blur commit, Escape cancels.
const valueEdit = ref<{ ci: number; ti: number; v: string; input: string } | null>(null)

function onValueClick(term: TermRef, v: string) {
  if (isChip(term.t) && closedVocab(term.t.key)) {
    openCondition({ ci: term.ci, ti: term.ti }, term.t.key)
    return
  }
  valueEdit.value = { ci: term.ci, ti: term.ti, v, input: v }
  void nextTick(() => {
    const el = document.querySelector<HTMLInputElement>('[data-testid="filter-value-edit"]')
    el?.focus()
    el?.select()
  })
}

function commitValueEdit() {
  const w = valueEdit.value
  if (!w) return
  valueEdit.value = null
  const next = w.input.trim()
  if (next === w.v || !next) return
  update((list) => {
    const t = list[w.ci]?.[w.ti]
    if (!isChip(t)) return
    const vals = valuesOf(t).map((x) => (x === w.v ? next : x)).filter(Boolean)
    const chip = chipOf(t.key, t.op, vals, false)
    if (chip) list[w.ci]!.splice(w.ti, 1, chip)
    else {
      list[w.ci]!.splice(w.ti, 1)
      if (!list[w.ci]!.length) list.splice(w.ci, 1)
    }
  })
}

function cancelValueEdit() {
  valueEdit.value = null
  void nextTick(() => inputEl.value?.focus())
}

function addTerm(token: FilterToken, conn: Connector) {
  update((list) => {
    if (conn === 'and' && list.length) list[list.length - 1]!.push(token)
    else list.push([token])
  })
}

function toggleGap(i: number) {
  const its = items.value.items
  if (i < 0 || i >= its.length - 1) return
  const gap = items.value.gaps[i]
  update((list) => {
    const a = its[i]!.firstTerm
    const b = its[i + 1]!.firstTerm
    if (gap === 'and') {
      const head = list[a.ci]!.slice(0, a.ti + 1)
      const tail = list[a.ci]!.slice(a.ti + 1)
      list.splice(a.ci, 1, head, tail)
      void b
    } else {
      const merged = [...(list[a.ci] ?? []), ...(list[b.ci] ?? [])]
      const lo = Math.min(a.ci, b.ci)
      list.splice(lo, 2, merged)
    }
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

/** apply a saved filter as a named token: (<expr>) with the connector
 *  rule (same key set joins or, design §4.3) + its annotation.
 *  THE COMBINE LAW (fix 5): an expression already active (bare or
 *  wrapped) is annotated, never re-added — the bar keeps ONE named
 *  chip, no duplicate raw tokens beside it. */
function addSavedFilter(f: SavedFilter) {
  if (!annotatedIds.value.includes(f.id)) {
    emit('update:saved', [...annotatedIds.value, f.id].join(','))
  }
  if (filterContains(props.filter, f.filter)) return
  const conn = joinConnector(props.filter, f.filter)
  const raw = `(${f.filter})`
  update((list) => {
    if (conn === 'and' && list.length) list[list.length - 1]!.push({ raw })
    else list.push([{ raw }])
  })
}

// ── registries + picker groups ────────────────────────────────────────

const registries = ref<FieldRegistries>({ labelKinds: [], propertyKeys: [] })
const groups = computed<PickerGroup[]>(() => pickerGroups(props.context, registries.value))
const offered = computed(() => offeredKeys(groups.value))

onMounted(async () => {
  if (!project.value) return
  try {
    registries.value = await loadFieldRegistries(project.value)
  } catch {
    registries.value = { labelKinds: [], propertyKeys: [] }
  }
})

/** closed vocabularies: the CONTEXT's own fields answer FIRST (a
 *  context's enum self-describes on its field — the case-fields law
 *  extended to every builtin enum; one context's `status` is never
 *  another's: the defect states are not the result statuses), then
 *  the shared case-field vocabularies. */
function closedVocab(key: string): string[] | null {
  const own = fieldOf(groups.value, key)
  if (own?.values) return own.values
  return CASE_FIELDS.find((f) => f.value === key)?.values ?? null
}
const scalarCtx = computed<'testruns' | 'cases'>(() =>
  props.context === 'cases' ? 'cases' : 'testruns',
)
function scalarAllowed(key: string): boolean {
  return scalarComparable(key, scalarCtx.value)
}

/** value suggestions: the suggest API for the testrun grammar;
 *  result-context keys try it too (the server stays the oracle) */
let vseq = 0
async function valuesFor(key: string): Promise<{ value: string; count?: number }[]> {
  // built-in enums answer LOCALLY (schema knowledge — the suggest
  // endpoint has no vocabulary for them); data-driven keys fall through
  const local = builtinEnumValues(key)
  if (local) return local
  const mySeq = ++vseq
  try {
    const resp = await api<unknown>('/api/v1/query/suggest', {
      params: { q: `${key}==`, project: project.value },
    })
    if (mySeq !== vseq) return []
    const r = resp as { suggestions?: Suggestion[]; data?: { suggestions?: Suggestion[] } | Suggestion[] }
    const list = Array.isArray(r.suggestions) ? r.suggestions : Array.isArray(r.data) ? r.data : Array.isArray(r.data?.suggestions) ? r.data.suggestions : []
    return list.filter((s) => s.kind === 'value').map((s) => ({ value: s.value, count: s.count }))
  } catch {
    return []
  }
}

// ── popover state (never more than one open) ──────────────────────────

type PopKind = null | 'picker' | 'cond' | 'save' | 'named'
const popKind = ref<PopKind>(null)
const rootEl = ref<HTMLElement | null>(null)
const barEl = ref<HTMLElement | null>(null)
const tokensEl = ref<HTMLElement | null>(null)
const inputEl = ref<HTMLInputElement | null>(null)
/** focus-within the ROOT (input, tokens, popovers — never just the
 *  input). THE FOCUS LAW (fix 2): the editing overlay STAYS OPEN
 *  through in-bar interactions; only blur-outside or Esc collapses. */
const inputFocused = ref(false)
const dialogOpen = ref(false)

const editing = computed(() => inputFocused.value || popKind.value !== null || dialogOpen.value)
watch(editing, (on) => editStore.set(on), { immediate: true })

let collapseTimer: ReturnType<typeof setTimeout> | null = null
/** a pointerdown INSIDE the bar suppresses collapse for a grace
 *  window: browsers that do not focus buttons on click (Safari) blur
 *  the input first and open the token's popover only on click — the
 *  overlay must survive that gap (the owner's +N regression) */
let pointerGuardUntil = 0

function onRootPointerdown(e: PointerEvent) {
  if (rootEl.value?.contains(e.target as Node)) pointerGuardUntil = performance.now() + 400
}
function onRootFocusin() {
  if (collapseTimer) {
    clearTimeout(collapseTimer)
    collapseTimer = null
  }
  inputFocused.value = true
}
function onRootFocusout(e: FocusEvent) {
  const to = e.relatedTarget as Node | null
  if (to && rootEl.value?.contains(to)) return
  scheduleCollapse()
}
/** collapse only when focus truly left the bar: no popover open, no
 *  in-flight pointer interaction, activeElement outside the root */
function scheduleCollapse() {
  if (collapseTimer != null) return
  collapseTimer = setTimeout(() => {
    collapseTimer = null
    if (popKind.value || dialogOpen.value) return
    if (performance.now() < pointerGuardUntil) {
      scheduleCollapse()
      return
    }
    const active = document.activeElement
    if (active && rootEl.value?.contains(active)) return
    inputFocused.value = false
  }, 160)
}

function closePopovers(keepEditing = false) {
  popKind.value = null
  condWork.value = null
  namedCard.value = null
  if (!keepEditing) {
    scheduleCollapse()
    void nextTick(() => scheduleFit())
  }
}

/** the outside-click guard (naive-ui menus teleport to body) */
function onDocPointerdown(e: PointerEvent) {
  if (!popKind.value) return
  const t = e.target as Node | null
  if (t && rootEl.value?.contains(t)) return
  if (t instanceof Element && (t.closest('.n-base-select-menu') || t.closest('.v-binder-follower-container'))) return
  closePopovers()
}
onMounted(() => document.addEventListener('pointerdown', onDocPointerdown))
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocPointerdown)
  if (collapseTimer) clearTimeout(collapseTimer)
  editStore.set(false)
  if (ro) ro.disconnect()
})

// ── the +N overflow (§2.1): one line at rest, never scroll ────────────

const hiddenCount = ref(0)

/** hide order: plain tokens from the end first, named tokens last */
const hideOrder = computed<string[]>(() => {
  const plain: string[] = []
  const named: string[] = []
  for (const it of items.value.items) (it.seg.named ? named : plain).push(it.id)
  return [...plain.reverse(), ...named.reverse()]
})
const hiddenIds = computed(() => new Set(hideOrder.value.slice(0, hiddenCount.value)))

let fitScheduled = false
function scheduleFit() {
  if (fitScheduled) return
  fitScheduled = true
  requestAnimationFrame(() => {
    fitScheduled = false
    fit()
  })
}
function fit() {
  if (props.layout !== 'bar' || editing.value || props.mode === 'text') {
    hiddenCount.value = 0
    return
  }
  const el = tokensEl.value
  if (!el || typeof el.scrollWidth !== 'number') return
  const overflow = el.scrollWidth - el.clientWidth
  if (overflow > 1 && hiddenCount.value < hideOrder.value.length) {
    hiddenCount.value++
    void nextTick(() => scheduleFit())
  } else if (overflow <= -2 && hiddenCount.value > 0) {
    hiddenCount.value--
    void nextTick(() => scheduleFit())
  }
}

let ro: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined') return
  const observer = new ResizeObserver(() => scheduleFit())
  ro = observer
  watch(
    tokensEl,
    (el) => {
      observer.disconnect()
      if (el) observer.observe(el)
    },
    { immediate: true },
  )
})
watch([() => props.filter, () => props.layout, editing, hiddenCount], () => scheduleFit())

// ── the picker (§6) ───────────────────────────────────────────────────

function openPicker() {
  closePopovers(true)
  popKind.value = 'picker'
  void loadSaved()
  void nextTick(() => document.getElementById('filter-picker-search')?.focus())
}

function pickerApply(chip: Chip) {
  popKind.value = null
  addTerm(chip, nextConn.value)
  void nextTick(() => inputEl.value?.focus())
}

function pickerApplySaved(f: SavedFilter) {
  popKind.value = null
  addSavedFilter(f)
}

// ── the condition popover (a field chip's value step) ─────────────────

const condWork = ref<{ key: string; op: Op; values: string[]; noValue: boolean; at: { ci: number; ti: number } | null } | null>(null)
const condValues = ref<{ value: string; count?: number }[]>([])
const condLoading = ref(false)
let cseq = 0

async function openCondition(at: { ci: number; ti: number } | null, key: string) {
  closePopovers(true)
  popKind.value = 'cond'
  const t = at ? chains.value[at.ci]?.[at.ti] : null
  condWork.value = {
    key,
    op: t && isChip(t) ? t.op : '==',
    values: t ? valuesOf(t) : [],
    noValue: t ? noValue(t) : false,
    at,
  }
  condValues.value = []
  const vocab = closedVocab(key)
  if (vocab) {
    condValues.value = vocab.map((value) => ({ value }))
    condLoading.value = false
    return
  }
  const mySeq = ++cseq
  condLoading.value = true
  condValues.value = await valuesFor(key)
  if (mySeq !== cseq) return
  condLoading.value = false
}

function commitCond() {
  const w = condWork.value
  if (!w) return
  const chip = chipOf(w.key, w.op, w.values, w.noValue)
  if (!chip) {
    if (w.at) removeCoords([{ t: { raw: '' }, ci: w.at.ci, ti: w.at.ti }])
    return
  }
  if (w.at) {
    update((list) => (list[w.at!.ci] ? list[w.at!.ci]!.splice(w.at!.ti, 1, chip) : undefined))
  } else {
    addTerm(chip, nextConn.value)
  }
}

function condToggle(v: string, on: boolean) {
  const w = condWork.value
  if (!w) return
  w.values = on ? [...w.values, v] : w.values.filter((x) => x !== v)
  if (w.values.length > 1 && w.op !== '=out=') w.op = '=in='
  commitCond()
}

// ── named tokens (§3) + the named card popover ────────────────────────

const namedCard = ref<SavedFilter | null>(null)
const namedEditingExpr = ref(false)
const namedDraft = ref('')
const renaming = ref(false)
const renameValue = ref('')
const namedPanelEl = ref<HTMLElement | null>(null)

function openNamedCard(f: SavedFilter) {
  closePopovers(true)
  popKind.value = 'named'
  namedCard.value = f
  namedEditingExpr.value = false
  namedDraft.value = f.filter
  renaming.value = false
  void nextTick(() => namedPanelEl.value?.focus())
}

const maintainer = computed(() => canMaintainProject(auth.profile, project.value))

interface ScopeOption { value: 'personal' | 'group' | 'project'; disabled: boolean; reason: string }
const scopeOptions = computed<ScopeOption[]>(() => [
  { value: 'personal', disabled: false, reason: '' },
  { value: 'group', disabled: false, reason: '' },
  {
    value: 'project',
    disabled: !maintainer.value,
    reason: 'Needs maintainer access to share with the project',
  },
])

async function putFilter(id: string, body: Record<string, unknown>, okNote = 'Filter updated') {
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/filters/${id}`, {
      method: 'PUT',
      body,
    })
    await loadSaved()
    toast.success(okNote)
    return true
  } catch (err) {
    toast.error(`Filter not updated: ${(err as Error).message}`)
    return false
  }
}

async function updateNamedExpr() {
  const f = namedCard.value
  if (!f) return
  if (await putFilter(f.id, { filter: namedDraft.value }, `Updated "${f.name}"`)) {
    namedEditingExpr.value = false
    // the expression changed: the annotation stays, the tokens re-render
  }
}

async function saveNamedAsNew() {
  const f = namedCard.value
  if (!f) return
  try {
    const res = await api<{ data?: SavedFilter }>(`/api/v1/projects/${encodeURIComponent(project.value)}/filters`, {
      method: 'POST',
      body: { name: `${f.name} copy`, filter: namedDraft.value, favorite: false },
    })
    await loadSaved()
    toast.success(`Saved filter "${f.name} copy"`)
    if (res.data?.id && !annotatedIds.value.includes(res.data.id)) {
      emit('update:saved', [...annotatedIds.value, res.data.id].join(','))
    }
    namedEditingExpr.value = false
  } catch (err) {
    toast.error(`Save failed: ${(err as Error).message}`)
  }
}

async function commitRename() {
  const f = namedCard.value
  const name = renameValue.value.trim()
  renaming.value = false
  if (!f || !name || name === f.name) return
  await putFilter(f.id, { name }, 'Filter renamed')
}

async function setScope(scope: string) {
  const f = namedCard.value
  if (!f) return
  await putFilter(f.id, { scope }, 'Scope updated')
}

async function toggleFavorite() {
  const f = namedCard.value
  if (!f) return
  await putFilter(f.id, { favorite: !f.favorite }, f.favorite ? 'Removed from quick filters' : 'Shows as a quick filter now')
}

function removeNamed(seg: Segment) {
  namedCard.value = null
  popKind.value = null
  removeCoords(seg.terms)
}

/** the "edited" mark: the query drifted from the saved definition */
function namedDrifted(seg: Segment): boolean {
  const f = seg.named!
  return normalizeRsql(toRsqlChains([seg.terms.map((x) => x.t)])) !== normalizeRsql(f.filter)
}

// ── the save flow (§3.4) ──────────────────────────────────────────────

const saveName = ref('')
const saveScope = ref<'personal' | 'group' | 'project'>('personal')
const saveFolder = ref('')
const saveQuick = ref(true)
const saving = ref(false)
const filterGroups = ref<FilterGroup[]>([])

function openSave() {
  closePopovers(true)
  popKind.value = 'save'
  saveName.value = ''
  saveScope.value = 'personal'
  saveFolder.value = ''
  saveQuick.value = true
  void loadFilterGroups()
  void nextTick(() => document.querySelector<HTMLInputElement>('[data-testid="filter-save-name"]')?.focus())
}

async function loadFilterGroups() {
  if (!project.value) return
  try {
    const env = await api<{ data: FilterGroup[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/settings/filter-groups`)
    filterGroups.value = Array.isArray(env.data) ? env.data : []
  } catch {
    filterGroups.value = []
  }
}

async function loadSaved() {
  if (!project.value) return
  try {
    const env = await api<{ data: SavedFilter[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/filters`)
    savedFilters.value = Array.isArray(env.data) ? env.data : []
  } catch {
    savedFilters.value = []
  }
}
onMounted(() => void loadSaved())

async function saveCurrent() {
  const name = saveName.value.trim()
  if (!project.value || !name || !props.filter.trim()) return
  saving.value = true
  try {
    const res = await api<{ data?: SavedFilter }>(`/api/v1/projects/${encodeURIComponent(project.value)}/filters`, {
      method: 'POST',
      body: {
        name,
        filter: props.filter,
        favorite: saveQuick.value,
        group: saveFolder.value,
        scope: saveScope.value,
      },
    })
    saveName.value = ''
    closePopovers()
    await loadSaved()
    toast.success(`Saved filter "${name}"`)
    if (res.data?.id) emit('update:saved', [...annotatedIds.value.filter((x) => x !== res.data!.id), res.data.id].join(','))
  } catch (err) {
    toast.error(`Save failed: ${(err as Error).message}`)
  } finally {
    saving.value = false
  }
}

// ── the expand dialog (§2.3) ──────────────────────────────────────────

const draft = ref('')
const dialogPanelEl = ref<HTMLElement | null>(null)
const rsqlLane = ref('')
/** EXPERT MODE (fix 3): the raw RSQL lane is hidden by default (the
 *  old power-mode law); switched on it renders syntax-highlighted
 *  (key muted, op distinct, value colored — tokens.css colors only) */
const expertMode = ref(false)
const rsqlSpans = computed(() => highlightRsql(rsqlLane.value))
const laneWrapEl = ref<HTMLElement | null>(null)

function openDialog() {
  draft.value = props.filter
  rsqlLane.value = props.filter
  expertMode.value = false
  dialogOpen.value = true
  popKind.value = null
  void nextTick(() => dialogPanelEl.value?.focus())
}

function syncLane() {
  rsqlLane.value = draft.value
}

/** the highlight overlay scrolls with the lane (never diverge) */
function onLaneScroll(e: Event) {
  const ta = e.target as HTMLTextAreaElement
  const pre = laneWrapEl.value?.querySelector<HTMLPreElement>('.torf-lane-hl')
  if (pre) {
    pre.scrollTop = ta.scrollTop
    pre.scrollLeft = ta.scrollLeft
  }
}

function applyDialog() {
  const value = rsqlLane.value.trim() || draft.value
  dialogOpen.value = false
  emit('update:filter', value)
}

/** the dialog kept the overlay up (dialogOpen is an editing state);
 *  when it closes, collapse unless focus already returned to the bar */
watch(dialogOpen, (open) => {
  if (!open) scheduleCollapse()
})

function onBarKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === 'f') {
    e.preventDefault()
    openDialog()
  }
}

// ── the input lane: raw RSQL typing preserved ─────────────────────────

const input = ref('')

function commitRaw() {
  const v = input.value.trim()
  input.value = ''
  if (!v) return
  const text = props.rawGrammar ? props.rawGrammar(v) : v
  const parsed = fromRsqlChains(text)
  if (!parsed.length) return
  update((list) => {
    parsed.forEach((chain, i) => {
      // 'and' folds the FIRST parsed chain into the last existing one
      // (its terms AND); later parsed chains keep their own OR chains
      if (nextConn.value === 'and' && i === 0 && list.length) list[list.length - 1]!.push(...chain)
      else list.push([...chain])
    })
  })
}

/** Backspace on the empty input focuses the last token; again removes */
function onInputKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (popKind.value) closePopovers()
    else inputEl.value?.blur()
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    commitRaw()
    return
  }
  if (e.key === 'Backspace' && !input.value) {
    const its = items.value.items
    const last = its[its.length - 1]
    if (!last) return
    e.preventDefault()
    const el = document.querySelector<HTMLElement>(`[data-tok="${last.id}"]`)
    if (el && document.activeElement === inputEl.value) el.focus()
    else removeSegment(last.seg)
  }
}

/** Backspace on a focused token removes it; arrows walk the tokens */
function onTokenKeydown(e: KeyboardEvent, id: string) {
  if (e.key === 'Backspace' || e.key === 'Delete') {
    e.preventDefault()
    const seg = items.value.items.find((i) => i.id === id)?.seg
    if (seg) removeSegment(seg)
    void nextTick(() => inputEl.value?.focus())
    return
  }
  if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
    const toks = Array.from(barEl.value?.querySelectorAll<HTMLElement>('[data-tok]') ?? [])
    const idx = toks.findIndex((t) => t.dataset.tok === id)
    const next = toks[idx + (e.key === 'ArrowLeft' ? -1 : 1)]
    if (next) {
      e.preventDefault()
      next.focus()
    }
  }
}

function removeSegment(seg: Segment) {
  if (seg.named) {
    removeCoords(seg.terms)
    return
  }
  removeCoords(seg.terms)
}

// ── the text mode shell (defects/milestones/space/manage) ─────────────

const textEl = ref<HTMLInputElement | null>(null)
function onTextKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.filter) {
    emit('update:filter', '')
  }
}

// ── the help dialog ───────────────────────────────────────────────────

const helpOpen = ref(false)

/** fallthrough attrs (aria-keyshortcuts, data-*) land on the TEXT
 * INPUT in text mode (the interactive element) and on the root in
 * rsql mode — hosts advertise keyboard shortcuts where they work */
defineOptions({ inheritAttrs: false })

defineExpose({
  focus: () => (props.mode === 'text' ? textEl.value?.focus() : inputEl.value?.focus()),
})
</script>

<template>
  <!-- TEXT MODE: the same 32px shell, a name/text search -->
  <div
    v-if="mode === 'text'"
    class="torf torf-text"
    data-testid="tor-filter"
  >
    <TorIcon
      name="search"
      :size="13"
      class="torf-searchicon"
    />
    <input
      ref="textEl"
      class="torf-textinput"
      type="text"
      :value="filter"
      :placeholder="placeholder || 'Search'"
      :aria-label="label || placeholder || 'Search'"
      :data-testid="testid ? `${testid}-input` : 'tor-filter-input'"
      v-bind="$attrs"
      @input="emit('update:filter', ($event.target as HTMLInputElement).value)"
      @keydown="onTextKeydown"
    >
    <button
      v-if="filter"
      class="torf-clear"
      type="button"
      aria-label="Clear the search"
      :data-testid="testid ? `${testid}-clear` : 'tor-filter-clear'"
      @click="emit('update:filter', ''); textEl?.focus()"
    >
      <TorIcon
        name="x"
        :size="12"
      />
    </button>
  </div>

  <!-- RSQL MODE: the one filter bar -->
  <div
    v-else
    ref="rootEl"
    class="torf"
    :class="{ block: layout === 'block' }"
    data-testid="tor-filter"
    v-bind="$attrs"
    @keydown="onBarKeydown"
    @focusin="onRootFocusin"
    @focusout="onRootFocusout"
    @pointerdown.capture="onRootPointerdown"
  >
    <!-- the host slot keeps 32px while the editing bar overlays (§2.2);
         AT REST the bar itself is the in-flow 32px row — the slot exists
         only while editing (fix 1: a permanent slot doubled the root to
         64px and hung the bar ~16px below the breadcrumb baseline) -->
    <div
      v-if="layout === 'bar' && editing"
      class="torf-slot"
      aria-hidden="true"
    />
    <div
      ref="barEl"
      class="torf-bar"
      :class="{
        editing: editing && layout === 'bar',
        block: layout === 'block',
        active: !!filter.trim(),
        haserror: !!error,
      }"
      data-testid="tor-filter-bar"
      @click.prevent="layout === 'block' || $event.target === barEl ? inputEl?.focus() : undefined"
    >
      <!-- tokens: one line at rest (overflow measured), wrapping in edit -->
      <!-- tokens: one line at rest (overflow measured), wrapping in edit.
           B0R2-03 (the one-height law): in BLOCK layout an EMPTY token
           lane renders NOTHING — the old reserved 24px band above the
           input read as a broken chip row on every filterable route at
           compact. The bar layout keeps the container unconditionally
           (fit() measures it for the +N overflow). -->
      <div
        v-if="layout === 'bar' || editing || items.items.length"
        ref="tokensEl"
        class="torf-tokens"
        :data-count="items.items.length"
      >
        <template
          v-for="(item, i) in items.items"
          :key="item.id"
        >
          <!-- the named token: bookmark + name + scope glyph (§3.1) -->
          <button
            v-if="item.seg.named && !hiddenIds.has(item.id)"
            class="tok named"
            type="button"
            :data-tok="item.id"
            :aria-label="`${item.seg.named.name}, ${scopeWords(item.seg.named.scope)}`"
            :title="`${item.seg.named.name}, ${scopeWords(item.seg.named.scope)}: ${item.seg.named.filter}`"
            data-testid="filter-named-token"
            @click.stop="openNamedCard(item.seg.named!)"
            @keydown="onTokenKeydown($event, item.id)"
          >
            <TorIcon
              name="bookmark"
              :size="12"
            />
            <span class="named-name">{{ item.seg.named.name }}</span>
            <span
              v-if="namedDrifted(item.seg)"
              class="named-edited"
            >edited</span>
            <TorIcon
              v-if="scopeIcon(item.seg.named.scope)"
              :name="scopeIcon(item.seg.named.scope)"
              :size="12"
            />
            <span
              class="tok-x"
              role="button"
              tabindex="-1"
              :aria-label="`Remove ${item.seg.named.name} from the query`"
              :data-testid="`filter-named-x-${item.seg.named.id}`"
              @click.stop="removeNamed(item.seg)"
              @keydown.stop.enter.prevent="removeNamed(item.seg)"
            >
              <TorIcon
                name="x"
                :size="11"
              />
            </span>
          </button>

          <!-- plain terms: raw chip or field+value pairs — NEVER inside a
               named segment (fix 5, image 3: the named chip is the ONE
               render of its covered terms; raw tokens beside it are the
               duplication bug) -->
          <template
            v-for="term in item.seg.terms"
            :key="`${term.ci}:${term.ti}`"
          >
            <span
              v-if="!item.seg.named && !isChip(term.t) && !hiddenIds.has(item.id)"
              class="tok raw"
              :data-tok="`${term.ci}:${term.ti}`"
            >
              <span class="tok-text tor-mono">{{ term.t.raw }}</span>
              <button
                class="tok-xbtn"
                type="button"
                :aria-label="`Remove filter ${term.t.raw}`"
                @click.stop="removeCoords([term])"
              >
                <TorIcon
                  name="x"
                  :size="11"
                />
              </button>
            </span>
            <template v-else-if="!item.seg.named && isChip(term.t) && !hiddenIds.has(item.id)">
              <button
                class="tok field"
                :class="{ unknown: !offered.has(term.t.key) }"
                type="button"
                :data-tok="`${term.ci}:${term.ti}`"
                :aria-label="`Edit condition ${term.t.key} ${OP_SYMBOL[term.t.op] ?? term.t.op}`"
                :aria-expanded="popKind === 'cond' && condWork?.at?.ci === term.ci && condWork?.at?.ti === term.ti"
                aria-haspopup="dialog"
                :title="offered.has(term.t.key) ? undefined : 'Not defined in project settings'"
                @click.stop="openCondition({ ci: term.ci, ti: term.ti }, term.t.key)"
                @keydown="onTokenKeydown($event, `${term.ci}:${term.ti}`)"
              >
                <span class="tok-text fieldkey">{{ term.t.key }}</span>
                <span class="tok-op">{{ OP_SYMBOL[term.t.op] ?? term.t.op }}</span>
                <TorIcon
                  v-if="!offered.has(term.t.key)"
                  name="help"
                  :size="12"
                  class="tok-unknown"
                />
              </button>
              <span
                v-if="noValue(term.t)"
                class="tok value emptyword"
              >no value
                <button
                  class="tok-xbtn"
                  type="button"
                  :aria-label="`Remove ${term.t.key} no-value`"
                  @click.stop="removeValue(term.ci, term.ti, '')"
                ><TorIcon
                  name="x"
                  :size="11"
                /></button>
              </span>
              <span
                v-for="v in valuesOf(term.t)"
                :key="v"
                class="tok value"
              >
                <!-- ask 7: the VALUE is editable in place — enum fields
                     open the listview (the condition popover), text and
                     scalar fields swap to this input -->
                <input
                  v-if="valueEdit && valueEdit.ci === term.ci && valueEdit.ti === term.ti && valueEdit.v === v"
                  v-model="valueEdit.input"
                  class="tok-value-edit"
                  type="text"
                  :style="{ width: `${Math.max(5, (valueEdit?.input.length ?? 8) + 2)}ch` }"
                  :aria-label="`Edit value ${v}`"
                  data-testid="filter-value-edit"
                  spellcheck="false"
                  @keydown.enter.prevent="commitValueEdit"
                  @keydown.esc.stop.prevent="cancelValueEdit"
                  @blur="commitValueEdit"
                >
                <button
                  v-else
                  class="tok-editbtn"
                  type="button"
                  :aria-label="`Edit value ${v} of ${term.t.key}`"
                  :title="closedVocab(term.t.key) ? `Pick ${term.t.key} values` : `Edit ${v}`"
                  @click.stop="onValueClick(term, v)"
                >
                  <span class="tok-text">{{ v }}</span>
                </button>
                <button
                  class="tok-xbtn"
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
                class="tok value emptyword"
              >any value
                <button
                  class="tok-xbtn"
                  type="button"
                  :aria-label="`Remove condition ${term.t.key}`"
                  @click.stop="removeCoords([term])"
                ><TorIcon
                  name="x"
                  :size="11"
                /></button>
              </span>
            </template>
          </template>

          <!-- the connector pill between items (toggles and/or) -->
          <button
            v-if="i < items.items.length - 1 && !hiddenIds.has(item.id) && !(items.items[i + 1] && hiddenIds.has(items.items[i + 1]!.id))"
            class="tok conn"
            :class="items.gaps[i]"
            type="button"
            :data-testid="`filter-conn-${i}`"
            :aria-label="items.gaps[i] === 'and'
              ? 'Combine with the next condition using AND (activate for OR)'
              : 'Combine with the next condition using OR (activate for AND)'"
            :title="items.gaps[i] === 'and' ? 'AND. Activate to switch to OR' : 'OR. Activate to switch to AND'"
            @click.stop="toggleGap(i)"
          >
            {{ items.gaps[i] }}
          </button>
        </template>

        <!-- the next-connector pill (how the next term attaches) -->
        <button
          v-if="items.items.length && editing"
          class="tok conn next"
          type="button"
          data-testid="filter-next-conn"
          :aria-label="nextConn === 'and'
            ? 'Next condition combines with AND (activate for OR)'
            : 'Next condition combines with OR (activate for AND)'"
          @click.stop="nextConn = nextConn === 'and' ? 'or' : 'and'"
        >
          {{ nextConn }}
        </button>

        <!-- the +N overflow counter (rest only). The pointerdown
             PREVENTS the button's own focus steal: focusing the INPUT
             opens the editing overlay, whose v-if REMOVES this button
             mid-click — a stolen focus would die with the unmounted
             button (focus → body) and the collapse timer would undo the
             open (the owner's +N regression, caught in the live pass) -->
        <button
          v-if="hiddenCount > 0 && !editing"
          class="tok more"
          type="button"
          :aria-label="`${hiddenCount} more conditions, show all`"
          data-testid="filter-overflow"
          @pointerdown.prevent="inputEl?.focus()"
          @click.stop="inputEl?.focus()"
        >
          +{{ hiddenCount }}
        </button>
      </div>

      <!-- + opens the two-pane picker -->
      <button
        class="tok add"
        type="button"
        :aria-expanded="popKind === 'picker'"
        aria-haspopup="dialog"
        data-testid="filter-add"
        title="Add a filter condition"
        @click.stop="openPicker"
      >
        <TorIcon
          name="plus"
          :size="13"
        />
        <span class="tor-sr">Add filter condition</span>
      </button>

      <!-- the input lane: raw RSQL typing still works -->
      <div class="inputrow">
        <input
          ref="inputEl"
          v-model="input"
          class="torf-input"
          type="text"
          :placeholder="editing ? 'Add field or saved filter...' : (placeholder || `Filter ${noun}`)"
          spellcheck="false"
          data-testid="filter-input"
          @keydown="onInputKeydown"
        >
      </div>

      <!-- actions: Save, Expand, Help (§1.2) -->
      <span class="torf-actions">
        <button
          class="torf-action"
          type="button"
          :disabled="!filter.trim()"
          :title="filter.trim() ? 'Save this query as a named filter' : 'Build a query first to save it'"
          aria-label="Save this query as a named filter"
          data-testid="filter-save"
          @click.stop="popKind === 'save' ? closePopovers() : openSave()"
        >
          <TorIcon
            name="save"
            :size="12"
          />
        </button>
        <button
          v-if="!embedded"
          class="torf-action"
          type="button"
          title="Expand: edit the full query in a dialog"
          aria-label="Expand the filter"
          data-testid="filter-expand"
          @click.stop="openDialog"
        >
          <TorIcon
            name="fullscreen"
            :size="12"
          />
        </button>
        <button
          v-if="!embedded"
          class="torf-action"
          type="button"
          title="Filter syntax help"
          aria-label="Filter syntax help"
          data-testid="filter-help"
          @click.stop="helpOpen = true"
        >
          <TorIcon
            name="help"
            :size="12"
          />
        </button>
      </span>
    </div>

    <!-- the error line: what happened + what to do (§7) -->
    <p
      v-if="error"
      class="torf-errorline"
      data-testid="filter-error"
    >
      <TorIcon
        name="alert"
        :size="12"
      />
      {{ error }}
    </p>

    <!-- the two-pane picker popover (IN FLOW when nested in a
         dialog — fix 4: contained by the dialog body, never over the
         footer) -->
    <div
      v-if="popKind === 'picker'"
      class="torf-pop"
      :class="{ inline: pickersInline }"
      data-testid="filter-popover"
      @keydown.esc="closePopovers()"
    >
      <TorFilterPicker
        :groups="groups"
        :saved-filters="savedFilters"
        :values-for="valuesFor"
        :closed-vocab="closedVocab"
        :scalar-allowed="scalarAllowed"
        @close="closePopovers()"
        @apply="pickerApply"
        @apply-saved="pickerApplySaved"
      />
    </div>

    <!-- the condition popover (a field chip's value step) -->
    <div
      v-else-if="popKind === 'cond' && condWork"
      class="torf-pop cond"
      :class="{ inline: pickersInline }"
      role="dialog"
      :aria-label="`Condition ${condWork.key}`"
      data-testid="filter-popover"
      @keydown.esc="closePopovers()"
    >
      <TorFilterValueStep
        :field-key="condWork.key"
        :values="condValues"
        :loading="condLoading"
        :scalar="scalarAllowed(condWork.key)"
        :op="condWork.op"
        :selected="condWork.values"
        :no-value="condWork.noValue"
        :freeform="!closedVocab(condWork.key)"
        @set-op="(o) => { condWork!.op = o; commitCond() }"
        @toggle="condToggle"
        @no-value="(on) => { condWork!.noValue = on; if (on) condWork!.values = []; commitCond() }"
        @add-free="(v) => condToggle(v, true)"
        @back="closePopovers(); inputEl?.focus()"
      />
    </div>

    <!-- the save popover (§3.4) -->
    <div
      v-else-if="popKind === 'save'"
      class="torf-pop save"
      role="dialog"
      aria-label="Save this query as a filter"
      data-testid="filter-save-popover"
      @keydown.esc="closePopovers()"
    >
      <p class="pop-title">
        Save this query
      </p>
      <p class="pop-note tor-mono torf-savepreview">
        {{ filter || '(empty)' }}
      </p>
      <input
        v-model="saveName"
        class="pop-input"
        type="text"
        placeholder="Filter name..."
        spellcheck="false"
        data-testid="filter-save-name"
        @keydown.enter.prevent="saveCurrent"
      >
      <div class="pop-row">
        <span class="pop-label">Scope</span>
        <span
          class="pop-seg"
          role="radiogroup"
          aria-label="Scope"
        >
          <button
            v-for="opt in scopeOptions"
            :key="opt.value"
            type="button"
            class="pop-segbtn"
            :class="{ on: saveScope === opt.value }"
            :disabled="opt.disabled"
            :title="opt.disabled ? opt.reason : undefined"
            :aria-pressed="saveScope === opt.value"
            @click="saveScope = opt.value"
          >{{ opt.value }}</button>
        </span>
      </div>
      <div class="pop-row">
        <span class="pop-label">Folder</span>
        <NSelect
          :value="saveFolder"
          :options="[
            { label: 'No folder', value: '' },
            ...filterGroups.map((g) => ({ label: g.name, value: g.name })),
          ]"
          size="small"
          :consistent-menu-width="false"
          style="width: 180px"
          aria-label="Folder"
          @update:value="(v: string) => (saveFolder = v)"
        />
      </div>
      <label class="pop-check">
        <input
          v-model="saveQuick"
          type="checkbox"
          class="checkbox"
        >
        <span>Show as quick filter</span>
      </label>
      <button
        class="pop-primary"
        type="button"
        :disabled="!saveName.trim() || !filter.trim() || saving"
        data-testid="filter-save-commit"
        @click="saveCurrent"
      >
        Save filter
      </button>
    </div>

    <!-- the named card (§3.3) -->
    <div
      v-else-if="popKind === 'named' && namedCard"
      ref="namedPanelEl"
      class="torf-pop named"
      role="dialog"
      tabindex="-1"
      :aria-label="`Saved filter ${namedCard.name}`"
      data-testid="filter-named-card"
      @keydown.esc="closePopovers()"
    >
      <p class="named-title">
        {{ namedCard.name }}
      </p>
      <p class="named-scope">
        {{ scopeWords(namedCard.scope) }}
      </p>
      <p class="named-rsql tor-mono">
        {{ namedCard.filter }}
      </p>

      <template v-if="!namedEditingExpr">
        <button
          class="named-btn"
          type="button"
          data-testid="filter-named-edit"
          @click="namedEditingExpr = true"
        >
          Edit expression
        </button>
        <div class="named-row">
          <button
            class="named-btn"
            type="button"
            @click="renaming = true; renameValue = namedCard.name"
          >
            Rename
          </button>
          <input
            v-if="renaming"
            v-model="renameValue"
            class="pop-input named-rename"
            type="text"
            aria-label="New name"
            data-testid="filter-named-rename"
            @keydown.enter.prevent="commitRename"
            @keydown.esc="renaming = false"
          >
        </div>
        <div class="pop-row">
          <span class="pop-label">Scope</span>
          <span
            class="pop-seg"
            role="radiogroup"
            aria-label="Scope"
          >
            <button
              v-for="opt in scopeOptions"
              :key="opt.value"
              type="button"
              class="pop-segbtn"
              :class="{ on: (namedCard.scope ?? 'project') === opt.value }"
              :disabled="opt.disabled"
              :title="opt.disabled ? opt.reason : undefined"
              @click="setScope(opt.value)"
            >{{ opt.value }}</button>
          </span>
        </div>
        <label class="pop-check">
          <input
            type="checkbox"
            class="checkbox"
            :checked="namedCard.favorite"
            @change="toggleFavorite()"
          >
          <span>Show as quick filter</span>
        </label>
        <button
          class="named-btn danger"
          type="button"
          data-testid="filter-named-remove"
          @click="removeNamed(items.items.find((i) => i.seg.named?.id === namedCard!.id)?.seg ?? { terms: [] })"
        >
          Remove from query
        </button>
      </template>

      <template v-else>
        <TorFilter
          :filter="namedDraft"
          :context="context"
          layout="block"
          :project="project"
          pickers-inline
          embedded
          @update:filter="(v) => (namedDraft = v)"
        />
        <div class="named-row">
          <button
            class="named-btn primary"
            type="button"
            data-testid="filter-named-update"
            @click="updateNamedExpr"
          >
            Update "{{ namedCard.name }}"
          </button>
          <button
            class="named-btn"
            type="button"
            data-testid="filter-named-save-new"
            @click="saveNamedAsNew"
          >
            Save as new...
          </button>
          <button
            class="named-btn"
            type="button"
            @click="namedDraft = namedCard.filter"
          >
            Revert
          </button>
        </div>
      </template>
    </div>

    <!-- the expand dialog (§2.3): a DRAFT, never auto-applied -->
    <Teleport to="body">
      <div
        v-if="dialogOpen"
        class="torf-backdrop"
        @pointerdown.self="dialogOpen = false"
      >
        <div
          ref="dialogPanelEl"
          class="torf-dialog"
          role="dialog"
          aria-modal="true"
          :aria-label="`Filter ${noun}`"
          tabindex="-1"
          data-testid="filter-dialog"
          @keydown.esc.stop="dialogOpen = false"
          @keydown.ctrl.enter.prevent="applyDialog"
          @keydown.meta.enter.prevent="applyDialog"
        >
          <div class="torf-dialog-head">
            <p class="pop-title">
              Filter {{ noun }}
            </p>
            <button
              class="torf-action"
              type="button"
              aria-label="Close"
              @click="dialogOpen = false"
            >
              <TorIcon
                name="x"
                :size="13"
              />
            </button>
          </div>
          <TorFilter
            :filter="draft"
            :context="context"
            layout="block"
            :project="project"
            pickers-inline
            embedded
            @update:filter="(v) => { draft = v; syncLane() }"
          />
          <!-- EXPERT MODE (fix 3): the raw RSQL lane is OFF by default
               (the old power-mode law); on = syntax-highlighted,
               two-way synced with the tokens above -->
          <div class="torf-expert">
            <label class="torf-expert-toggle">
              <input
                type="checkbox"
                class="switch"
                role="switch"
                :checked="expertMode"
                aria-label="Expert mode: edit the raw RSQL"
                data-testid="filter-dialog-expert"
                @change="expertMode = ($event.target as HTMLInputElement).checked"
              >
              <span class="torf-expert-label">Expert mode</span>
              <span class="torf-expert-note">Edit the raw RSQL</span>
            </label>
            <div
              v-if="expertMode"
              ref="laneWrapEl"
              class="torf-lanewrap"
              data-testid="filter-dialog-rsql-lane"
            >
              <pre
                class="torf-lane-hl tor-mono"
                aria-hidden="true"
              ><template
                 v-for="(s, i) in rsqlSpans"
                 :key="i"
               ><span :class="`hl-${s.kind}`">{{ s.text }}</span></template><br></pre>
              <textarea
                v-model="rsqlLane"
                class="torf-lane tor-mono"
                rows="4"
                aria-label="Raw RSQL"
                data-testid="filter-dialog-rsql"
                spellcheck="false"
                @input="draft = rsqlLane"
                @scroll="onLaneScroll"
              />
            </div>
          </div>
          <div class="torf-dialog-foot">
            <button
              class="named-btn"
              type="button"
              @click="helpOpen = true"
            >
              Help
            </button>
            <span class="torf-dialog-spacer" />
            <!-- the order semantics, in the dialog where the full query is
                 edited (fix-report-defects-ux task 8): one honest line —
                 the reader never has to open Help to learn why a;b,c
                 filters the way it does -->
            <span class="torf-dialog-order">AND (;) binds tighter than OR (,); parentheses group</span>
            <button
              class="named-btn"
              type="button"
              data-testid="filter-dialog-cancel"
              @click="dialogOpen = false"
            >
              Cancel
            </button>
            <button
              class="named-btn primary"
              type="button"
              data-testid="filter-dialog-apply"
              @click="applyDialog"
            >
              Apply
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <FilterHelpDialog
      v-if="helpOpen"
      @close="helpOpen = false"
    />
  </div>
</template>

<style scoped>
/* ── the one-height law (§1.3): every bar child exactly 24, the bar 32 ──
 * Heights are DECLARED (box-sizing border-box), sizes set AFTER the
 * font:inherit reset — the and/or drift cannot return. */
.torf-bar > *,
.torf-tokens > * {
  height: var(--tor-filter-token-h);
  box-sizing: border-box;
  line-height: 1;
  flex: none;
  font: inherit;
}
.torf {
  position: relative;
  flex: 1;
  min-width: 180px;
  max-width: var(--tor-filter-max-w);
}
.torf.block {
  max-width: none;
}
.torf-slot {
  height: var(--tor-control-h);
}
.torf-bar {
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: var(--tor-filter-gap);
  min-height: var(--tor-control-h);
  padding: var(--tor-filter-pad-y) var(--tor-filter-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  box-sizing: border-box;
  row-gap: var(--tor-filter-gap);
}
.torf-bar:hover {
  border-color: var(--color-border-strong);
}
.torf-bar.active:not(.editing) {
  border-color: var(--color-accent-border);
}
.torf-bar.haserror {
  border-color: var(--color-intent-danger-border);
}
/* the tokens lane: one line at rest; wraps only while editing/block */
.torf-tokens {
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: var(--tor-filter-gap);
  overflow: hidden;
  min-width: 0;
  flex: 0 1 auto;
}
.torf-bar.editing .torf-tokens,
.torf-bar.block .torf-tokens {
  flex-wrap: wrap;
  flex: 1 1 100%;
  overflow: visible;
  /* the lane is a bar CHILD (the 24px law hits it); wrapping states
   * escape the cap so rows grow — min-height keeps the empty lane
   * at one token height */
  height: auto;
  min-height: var(--tor-filter-token-h);
}
/* the editing overlay (§2.2): absolute over the 32px host slot.
 * THE FOCUS LAW (fix-b2-tokens B2-07): while editing, the bar takes
 * the FOCUS-RING border — the border swap every other app input uses.
 * border-strong was indistinguishable from :hover (the app's
 * most-used input had no distinguishable keyboard focus; WCAG 2.4.7).
 * .active:not(.editing) keeps the accent border (a pointer-driven
 * open with the input not focused). */
.torf-bar.editing {
  position: absolute;
  inset-inline: 0;
  top: 0;
  z-index: 40;
  background: var(--color-bg-overlay);
  border-color: var(--color-focus-ring);
  box-shadow: var(--tor-shadow-md);
  flex-wrap: wrap;
  max-height: var(--tor-filter-max-h);
  overflow-y: auto;
  animation: torf-reveal var(--tor-motion-fast) var(--tor-ease-out);
}
.torf-bar.editing .inputrow {
  position: sticky;
  bottom: 0;
  background: inherit;
  margin: calc(var(--tor-filter-gap) * -1) 0;
  padding: var(--tor-filter-gap) 0;
}
@keyframes torf-reveal {
  from {
    clip-path: inset(0 0 calc(100% - var(--tor-control-h)) 0);
  }
  to {
    clip-path: inset(0);
  }
}
/* the block layout (§2.4): in-flow wrap, 5 lines then scroll */
.torf-bar.block {
  position: static;
  flex-wrap: wrap;
  max-height: calc(var(--tor-control-h) + 4 * var(--tor-filter-line));
  overflow-y: auto;
}

/* ── tokens ─────────────────────────────────────────────────────────── */
.tok {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  max-width: var(--tor-filter-chip-max-w);
  border-radius: var(--tor-radius-control);
  cursor: default;
}
.tok:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tok-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the field chip: quiet, op glyph mono, 1px transparent border so the
 * box matches bordered chips */
.tok.field {
  border: 1px solid transparent;
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  padding: 0 6px 0 8px;
  cursor: pointer;
}
.tok.field:hover {
  background: var(--color-row-bg-hover);
}
.tok.field.unknown {
  border: 1px dashed var(--color-intent-danger-border);
}
.tok-unknown {
  color: var(--color-text-muted);
}
.tok-op {
  color: var(--color-text-muted);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-2xs);
}
/* the value chip: the accent pair */
.tok.value {
  border: 1px solid var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  padding: 0 2px 0 8px;
}
/* ask 7's editable value: the pill's text is a button (the inline-edit
 * affordance); the edit input replaces it in place — bare, the caret
 * carries the state, the pill keeps its tint */
.tok-editbtn {
  border: 0;
  background: none;
  padding: 0;
  min-width: 0;
  color: inherit;
  font: inherit;
  cursor: text;
  text-align: left;
  display: inline-flex;
  align-items: center;
}
.tok-editbtn .tok-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tok-editbtn:hover .tok-text,
.tok-editbtn:focus-visible .tok-text {
  text-decoration: underline dotted;
}
.tok-editbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
  border-radius: var(--tor-radius-control);
}
.tok-value-edit {
  border: 0;
  background: none;
  padding: 0;
  min-width: 5ch;
  max-width: 100%;
  color: inherit;
  font: inherit;
  font-size: var(--tor-text-xs);
  outline: none;
}
.tok.value.emptyword {
  border-color: var(--color-border-subtle);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
}
.tok.raw {
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  color: var(--tor-chip-text);
  font-size: var(--tor-text-xs);
  font-family: var(--tor-font-mono);
  padding: 0 2px 0 8px;
}
/* the connector: 13, weight 500, roman, Plex via font:inherit — same
 * box as every chip; OR carries the stronger border (a structural
 * break), AND stays transparent. Never color alone. */
.tok.conn {
  border: 1px solid transparent;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  font-weight: 500;
  padding: 0 6px;
  cursor: pointer;
}
.tok.conn.or {
  border-color: var(--color-border-default);
  color: var(--color-text-secondary);
}
.tok.conn:hover {
  background: var(--color-row-bg-hover);
  border-color: var(--color-border-strong);
}
.tok.conn.next {
  border: 1px dashed var(--color-border-default);
}
.tok.conn.next:hover {
  border-style: solid;
}
/* the named token: bookmark + name + scope glyph */
.tok.named {
  border: 1px solid var(--color-border-strong);
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  padding: 0 2px 0 6px;
  cursor: pointer;
  animation: torf-named-in var(--tor-motion-fast) var(--tor-ease-out);
}
@keyframes torf-named-in {
  from {
    opacity: 0.4;
  }
  to {
    opacity: 1;
  }
}
.named-name {
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.named-edited {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.tok.named :deep(svg) {
  color: var(--color-text-muted);
  flex: none;
}
/* the +N overflow counter */
.tok.more {
  border: 1px solid var(--color-border-subtle);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  font-variant-numeric: tabular-nums;
  padding: 0 8px;
  cursor: pointer;
}
/* the + add button */
.tok.add {
  width: var(--tor-filter-token-h);
  justify-content: center;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
  cursor: pointer;
}
.tok.add:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the x hit areas inside chips: 20x20, the glyph stays 11 */
.tok-xbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 0;
  background: none;
  color: inherit;
  opacity: 0.7;
  cursor: pointer;
  padding: 0;
  border-radius: var(--tor-radius-control);
  font: inherit;
}
.tok-xbtn:hover {
  opacity: 1;
  background: var(--color-control-bg-hover);
}
.tok-xbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tok.named .tok-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.tok.named .tok-x:hover {
  background: var(--color-control-bg-hover);
}

/* ── the input lane + actions ──────────────────────────────────────── */
.inputrow {
  position: relative;
  flex: 1;
  min-width: 96px;
  display: flex;
  align-items: center;
}
/* THE +N HONESTY (fix-report-defects-ux task 6, the owner's ask 8: the
 * overflow pill showed while the bar still had room): at rest with
 * tokens the input lane YIELDS its space — its 96px min-width used to
 * claim the slack while the shrinkable tokens lane took the squeeze,
 * so fit() hid a token that would have fit. The placeholder is
 * decorative at rest (the + button opens the picker); focus flips the
 * bar to the editing overlay, where min-width 140 applies and typing
 * happens. */
.torf-bar.active:not(.editing) .inputrow {
  flex: 0 1 24px;
  min-width: 24px;
}
.torf-bar.editing .inputrow,
.torf-bar.block .inputrow {
  min-width: 140px;
}
.torf-input {
  width: 100%;
  height: 100%;
  border: 0;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 0 4px;
}
.torf-input:focus {
  outline: none;
}
.torf-input::placeholder {
  color: var(--color-text-muted);
}
.torf-actions {
  display: inline-flex;
  gap: 2px;
}
.torf-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: var(--tor-filter-token-h);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
}
.torf-action:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.torf-action:disabled {
  cursor: default;
}

/* ── the error line (§7) ───────────────────────────────────────────── */
.torf-errorline {
  position: absolute;
  top: calc(100% + 2px);
  inset-inline: var(--tor-filter-pad-x);
  z-index: 39;
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: var(--tor-space-1) var(--tor-space-2);
  border: 1px solid var(--color-intent-danger-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
}

/* ── popovers ──────────────────────────────────────────────────────── */
.torf-pop {
  position: absolute;
  z-index: 41;
  top: calc(100% + 6px);
  left: 0;
  max-width: calc(100vw - 48px);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  box-shadow: var(--tor-shadow-md);
  padding: var(--tor-space-3);
  animation: torf-pop-in var(--tor-motion-fast) var(--tor-ease-out);
}
@keyframes torf-pop-in {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
.torf-pop.cond,
.torf-pop.save,
.torf-pop.named {
  width: 340px;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.torf-pop.save {
  width: 320px;
}
.torf-pop.named {
  width: 360px;
}
.pop-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.pop-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.torf-savepreview {
  max-height: 60px;
  overflow: hidden;
}
.pop-input {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.pop-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.pop-label {
  flex: none;
  width: 48px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.pop-seg {
  display: inline-flex;
  gap: 2px;
}
.pop-segbtn {
  height: 24px;
  box-sizing: border-box;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.pop-segbtn.on {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
}
.pop-segbtn:disabled {
  cursor: not-allowed;
  color: var(--color-text-muted);
}
.pop-select {
  flex: 1;
}
.pop-check {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.pop-check .checkbox {
  accent-color: var(--color-intent-primary-bg);
}
.pop-primary {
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
.pop-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* the named card */
.named-title {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.named-scope {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.named-rsql {
  margin: 0;
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  max-height: 72px;
  overflow: auto;
}
.named-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  align-self: flex-start;
  height: 24px;
  box-sizing: border-box;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.named-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.named-btn.primary {
  border-color: var(--color-accent-border);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
}
.named-btn.danger {
  color: var(--color-intent-danger-text);
}
.named-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.named-rename {
  flex: 1;
  min-width: 120px;
  height: 24px;
}

/* ── the inline popover variant (fix 4): nested in a dialog, the
 * picker/value-step render IN FLOW — the dialog body scrolls, the
 * footer is pushed down, never covered or clipped ── */
.torf-pop.inline {
  position: static;
  margin-top: var(--tor-space-2);
  box-shadow: none;
  animation: none;
  max-width: none;
}
.torf-pop.inline .tfp {
  width: 100%;
  max-width: none;
}

/* the expand dialog */
.torf-backdrop {
  position: fixed;
  inset: 0;
  z-index: 90;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 10vh var(--tor-space-4) var(--tor-space-4);
  background: color-mix(in oklab, var(--color-text-primary) 24%, transparent);
}
.torf-dialog {
  width: var(--tor-filter-dialog-w);
  max-width: calc(100vw - 48px);
  max-height: 80vh;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.torf-dialog-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.torf-lane {
  width: 100%;
  box-sizing: border-box;
  min-height: 72px;
  max-height: 220px;
  resize: vertical;
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}

/* ── EXPERT MODE (fix 3): a labeled switch; the lane is a textarea
 * over its highlight layer — identical font metrics (12px floor,
 * tokens.css colors only: key muted, op distinct, value colored) */
.torf-expert {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.torf-expert-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.torf-expert-toggle .switch {
  accent-color: var(--color-intent-primary-bg);
  width: 14px;
  height: 14px;
}
.torf-expert-toggle:focus-within {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
  border-radius: var(--tor-radius-control);
}
.torf-expert-label {
  color: var(--color-text-primary);
  font-weight: 500;
}
.torf-expert-note {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.torf-lanewrap {
  position: relative;
}
.torf-lanewrap .torf-lane {
  font-size: var(--tor-text-2xs);
  line-height: 1.5;
  min-height: 88px;
  /* the typed text is INVISIBLE: the highlight layer beneath paints
 * it; only the caret and selection show the lane is live */
  color: transparent;
  caret-color: var(--color-text-primary);
  resize: vertical;
}
.torf-lanewrap .torf-lane::selection {
  background: var(--color-accent-bg-subtle);
}
.torf-lane-hl {
  position: absolute;
  inset: 0;
  margin: 0;
  padding: var(--tor-space-2);
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  pointer-events: none;
  font-size: var(--tor-text-2xs);
  line-height: 1.5;
  white-space: pre-wrap;
  overflow-wrap: break-word;
  color: var(--color-text-secondary);
}
.hl-key {
  color: var(--color-text-muted);
}
.hl-op {
  color: var(--color-text-secondary);
  font-weight: 600;
}
.hl-val {
  color: var(--color-intent-primary-text);
}
.hl-grp,
.hl-sep {
  color: var(--color-text-muted);
}
.torf-dialog-foot {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.torf-dialog-spacer {
  flex: 1;
}
/* the order-semantics line (task 8): quiet, one line, beside the
 * footer's Help — the grammar's precedence in plain words */
.torf-dialog-order {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}

/* ── the text-mode shell ───────────────────────────────────────────── */
.torf-text {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: var(--tor-control-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
}
.torf-text:focus-within {
  border-color: var(--color-border-strong);
}
.torf-searchicon {
  color: var(--color-text-muted);
  flex: none;
}
.torf-textinput {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.torf-textinput:focus {
  outline: none;
}
.torf-textinput::placeholder {
  color: var(--color-text-muted);
}
.torf-clear {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.torf-clear:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}

@media (prefers-reduced-motion: reduce) {
  .torf-bar.editing,
  .torf-pop,
  .tok.named {
    animation: none;
  }
}
</style>
