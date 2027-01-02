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
 *    to plain tokens). THE ANNOTATION IS THE LINK'S
 *    (fix-saved-deep-link-annotation-race): nothing is dropped before the
 *    saved list answers, and the annotation watch only subtracts.
 *  - §5/§6 the two-pane picker with cross-group type-ahead, prefix
 *    scoping and the value step; settings-defined fields only.
 */
import { computed, defineComponent, h, nextTick, onBeforeUnmount, onMounted, ref, watch, type SlotsType, type VNode } from 'vue'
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
import {
  cloneChains,
  fromRsqlChains,
  highlightRsql,
  isChip,
  isGroup,
  toRsqlChains,
  tokenToRsql,
  walkTerms,
  type Chip,
  type FilterToken,
  type Op,
  type TermHop,
} from '@/lib/rsql'
import TorIcon from '@/components/ui/TorIcon.vue'
import FilterHelpDialog from '@/components/FilterHelpDialog.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { FILTER_REFUSED_TITLE, readFilterRefusal } from '@/lib/errorText'
import TorFilterPicker from './TorFilterPicker.vue'
import TorFilterValueStep from './TorFilterValueStep.vue'
import TorFilterLane from './TorFilterLane.vue'
import type { FilterLaneOps, FilterLaneState } from './filterLaneTypes'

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
     *  the dialog's own chrome carries Help (the footer's button), so the
     *  nested bar hides its Expand action and its picker's syntax verb
     *  (Save stays, under the bar's own rule: it saves the DRAFT, which is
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

/** address helpers (fix-filter-blocks): a term's address is the hop
 *  path from the top chains down (one {ci, ti} per level); the KEY
 *  form ("0:0/1:0") rides the DOM (data-tok/data-grip/data-drop) */
const keyOf = (a: TermHop[]) => a.map((h) => `${h.ci}:${h.ti}`).join('/')
const hopsOf = (key: string): TermHop[] =>
  key ? key.split('/').map((p) => ({ ci: Number(p.split(':')[0]), ti: Number(p.split(':')[1]) })) : []

/** the chains container at a hop path (the top list, or a group body) */
function containerAt(list: FilterToken[][], hops: TermHop[]): FilterToken[][] | null {
  let cur = list
  for (const h of hops) {
    const t = cur[h.ci]?.[h.ti]
    if (!t || !isGroup(t)) return null
    cur = t.group
  }
  return cur
}
function resolveToken(list: FilterToken[][], addr: TermHop[]): FilterToken | undefined {
  const c = containerAt(list, addr.slice(0, -1))
  const h = addr[addr.length - 1]
  return c?.[h.ci]?.[h.ti]
}

/** nesting depth cap (the design's depth cap): brackets within
 *  brackets within brackets stop here */
const MAX_GROUP_DEPTH = 2
function treeDepth(chains: FilterToken[][]): number {
  let max = 0
  for (const chain of chains)
    for (const t of chain) if (isGroup(t)) max = Math.max(max, 1 + treeDepth(t.group))
  return max
}

interface TermRef { t: FilterToken; ci: number; ti: number }
interface Segment { named?: SavedFilter; terms: TermRef[] }

const annotatedIds = computed(() =>
  props.saved.split(',').map((s) => s.trim()).filter(Boolean),
)

/** the project's saved list: NULL until it has answered (an unloaded
 *  list is not an empty one: fix-saved-deep-link-annotation-race, Law A).
 *  Written by `loadSaved` alone; a list the API does not answer stays
 *  as it is, unloaded or loaded */
const savedFilters = ref<SavedFilter[] | null>(null)
/** the list as an array, for every reader that only iterates (the
 *  picker's `saved-filters` prop keeps its array) */
const savedList = computed<SavedFilter[]>(() => savedFilters.value ?? [])

/** candidates for named-token collapse: annotated ids first (they win),
 *  then every other visible filter */
const namedCandidates = computed<SavedFilter[]>(() => {
  const byId = new Map(savedList.value.map((f) => [f.id, f]))
  const out: SavedFilter[] = []
  const seen = new Set<string>()
  for (const id of annotatedIds.value) {
    const f = byId.get(id)
    if (f && !seen.has(f.id)) {
      seen.add(f.id)
      out.push(f)
    }
  }
  for (const f of savedList.value) {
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
  // one bracket group ANYWHERE (a top-level term of a chain):
  // a structured GroupChip or a raw paren token both match on their
  // serialized form
  for (let ci = 0; ci < chains.value.length; ci++) {
    for (let ti = 0; ti < chains.value[ci]!.length; ti++) {
      const t = chains.value[ci]![ti]!
      const text = isGroup(t) ? tokenToRsql(t) : !isChip(t) ? t.raw : ''
      if (text.startsWith('(') && text.endsWith(')') && normalizeRsql(text) === target) {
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

/** the still-matching annotation ids: those the named segments carry
 *  (dead annotations drop out). A fact about the tokens, never the
 *  emission itself: the watch below subtracts with it */
const activeAnnotations = computed(() =>
  segments.value.filter((s) => s.named).map((s) => s.named!.id),
)
// THE ANNOTATION IS THE LINK'S (fix-saved-deep-link-annotation-race,
// design 3): two laws, one watch.
//  A. NOTHING IS DROPPED BEFORE THE LIST ANSWERS. `savedFilters` is null
//     until the project's list is in memory; the callback returns at once
//     while unloaded, so the id outlives the host's RSQL landing in the
//     route (the race) and its own arrival with the query (the mount
//     door). A list the API does not answer is no verdict.
//  B. THE WATCH ONLY SUBTRACTS. The emission is the annotated ids that
//     still cover, in the annotation's own order, never the live set: an
//     id enters ?saved= by `addSavedFilter`, by a save, by the chips'
//     toggle or by the link itself. A saved filter whose text equals the
//     query may lend the token its name (the lens, archived
//     fix-filter-unification §3.2) without the URL being rewritten.
watch(
  () => [props.saved, activeAnnotations.value.join(','), savedFilters.value !== null] as const,
  ([propIds, active, loaded]) => {
    if (!loaded) return
    const live = new Set(active.split(',').filter(Boolean))
    const kept = annotatedIds.value.filter((id) => live.has(id)).join(',')
    // a filterless deep link (?saved= with no ?filter=) is still being
    // resolved by the host (the id is the durable handle): dropping the
    // annotation now would kill the link before its RSQL lands
    if (kept !== propIds && !(props.filter.trim() === '' && annotatedIds.value.length > 0)) {
      emit('update:saved', kept)
    }
  },
  { immediate: true },
)

// ── edits: ONE update:filter per change ───────────────────────────────

/** an edit of this bar: the edited tree, which still holds each untouched
 *  condition's own object (`cloneChains`), and the text it is emitted as */
interface Edit { list: FilterToken[][]; rsql: string }
const edited = (list: FilterToken[][]): Edit => ({ list, rsql: toRsqlChains(list) })

/** the conditions in reading order, brackets aside: writing and reading the
 *  text keep it, so a condition's rank survives the round trip */
function leavesOf(list: FilterToken[][]) {
  const leaves: { t: FilterToken; at: TermHop[] }[] = []
  walkTerms(list, (t, at) => {
    if (!isGroup(t)) leaves.push({ t, at })
  })
  return leaves
}

/** what `replaceTerm` put in a condition's place: still that condition */
const heirs = new WeakMap<FilterToken, FilterToken>()

/** THE CARD FOLLOWS ITS CONDITION (openspec fix-filter-card-and-chrome-rest,
 *  R1 to R3): where the last edit left the open card's condition, read once
 *  when the host's filter lands (the watch beside `condWork`) */
let carried: { rsql: string; rank: number; changed: boolean } | null = null

/** every edit of the conditions leaves by this one door */
function emitEdit(edit: Edit) {
  const w = condWork.value
  if (w?.at && !w.spent && edit.rsql !== props.filter) {
    // the condition itself, or what this edit put in its place
    const held = resolveToken(chains.value, w.at)!
    const leaves = leavesOf(edit.list)
    const kept = leaves.findIndex((l) => l.t === held)
    const rank = kept >= 0 ? kept : leaves.findIndex((l) => l.t === heirs.get(held))
    carried = { rsql: edit.rsql, rank, changed: kept < 0 }
  }
  emit('update:filter', edit.rsql)
}

function update(mutate: (list: FilterToken[][]) => void) {
  const list = cloneChains(chains.value)
  mutate(list)
  emitEdit(edited(list))
}

function removeCoords(coords: TermRef[]) {
  update((list) => {
    for (const { ci, ti } of [...coords].sort((a, b) => b.ci - a.ci || b.ti - a.ti)) {
      list[ci]?.splice(ti, 1)
      if (list[ci] && !list[ci]!.length) list.splice(ci, 1)
    }
  })
}

/** remove terms by ADDRESS (any depth — the lanes' inner chips) */
function removeTerms(addrs: TermHop[][]) {
  update((list) => {
    const sorted = [...addrs].sort((a, b) => {
      for (let i = 0; i < Math.max(a.length, b.length); i++) {
        const x = a[i]
        const y = b[i]
        if (!x) return 1
        if (!y) return -1
        if (x.ci !== y.ci) return y.ci - x.ci
        if (x.ti !== y.ti) return y.ti - x.ti
      }
      return 0
    })
    for (const addr of sorted) {
      const c = containerAt(list, addr.slice(0, -1))
      const h = addr[addr.length - 1]
      if (!c || !h) continue
      c[h.ci]?.splice(h.ti, 1)
      if (c[h.ci] && !c[h.ci]!.length) c.splice(h.ci, 1)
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
//    ADDRESS-KEYED (fix-filter-blocks): a value inside a bracket group
//    edits exactly like a top-level one.
const valueEdit = ref<{ addrKey: string; v: string; input: string } | null>(null)

function onValueClick(addr: TermHop[], v: string) {
  const t = resolveToken(chains.value, addr)
  if (isChip(t) && closedVocab(t.key)) {
    openCondition(addr, t.key)
    return
  }
  valueEdit.value = { addrKey: keyOf(addr), v, input: v }
  void nextTick(() => {
    const el = document.querySelector<HTMLInputElement>('[data-testid="filter-value-edit"]')
    el?.focus()
    el?.select()
  })
}

function editValueInput(v: string) {
  if (valueEdit.value) valueEdit.value = { ...valueEdit.value, input: v }
}

function commitValueEdit() {
  const w = valueEdit.value
  if (!w) return
  valueEdit.value = null
  const next = w.input.trim()
  if (next === w.v || !next) return
  update((list) => {
    const t = resolveToken(list, hopsOf(w.addrKey))
    if (!isChip(t)) return
    const vals = valuesOf(t).map((x) => (x === w.v ? next : x)).filter(Boolean)
    const chip = chipOf(t.key, t.op, vals, false)
    replaceTerm(list, hopsOf(w.addrKey), chip)
  })
}

function cancelValueEdit() {
  valueEdit.value = null
  void nextTick(() => inputEl.value?.focus())
}

/** the edit's own cancel is no layer close (Enter/blur commit, Escape cancels: a pinned road)
 *  and stays, behind the stack's TWO marks (openspec fix-house-picker-models-2, design 3; the code
 *  review's F1): an IME's Escape is the IME's (`isComposing`: the tip cancelled the edit under
 *  it, measured), and a key the stack CONSUMED closed or asked the top layer already
 *  (`defaultPrevented`): under a dirty dialog's ask the same key used to cancel the edit by its
 *  own hand and pull the focus off Keep editing, the typed value lost (measured on the landing).
 *  The binding carries NO `.prevent`: the modifier marks the key BEFORE this handler reads it,
 *  so a guard on the mark would never fire behind it; the key is marked here, once the guards let
 *  it through, and the cancel follows. Under the ask the edit's blur road commits the typed value
 *  into the draft the ask guards. */
function onValueEditEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  cancelValueEdit()
}

function onValueEditEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  commitValueEdit()
}

function onSaveEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void saveCurrent()
}

function onRenameEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void commitRename()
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

function removeValue(addr: TermHop[], v: string) {
  update((list) => {
    const t = resolveToken(list, addr)
    if (!isChip(t)) return
    const vals = valuesOf(t).filter((x) => x !== v)
    const next = chipOf(t.key, opOf(t), vals, false)
    replaceTerm(list, addr, next)
  })
}

/** replace (or remove, on null) the term at an address, pruning the
 *  empty chain above it; the container may be any depth */
function replaceTerm(list: FilterToken[][], addr: TermHop[], next: FilterToken | null) {
  const c = containerAt(list, addr.slice(0, -1))
  const h = addr[addr.length - 1]
  if (!c || !h) return
  if (next) {
    heirs.set(c[h.ci]![h.ti]!, next)
    c[h.ci]!.splice(h.ti, 1, next)
  } else {
    c[h.ci]!.splice(h.ti, 1)
    if (!c[h.ci]!.length) c.splice(h.ci, 1)
  }
}

/** the gap toggle for INNER lanes (fix-filter-blocks): the connector
 *  after the term at (hops, {ci, ti}) — a chain tail merges with the
 *  next chain (or → and), an inner boundary splits it (and → or) */
function toggleTermGap(hops: TermHop[], at: TermHop) {
  update((list) => {
    const c = containerAt(list, hops)
    if (!c) return
    const chain = c[at.ci]
    if (!chain) return
    if (at.ti >= chain.length - 1) {
      // the last term of its chain: merge with the NEXT chain (or → and)
      const next = c[at.ci + 1]
      if (!next) return
      c.splice(at.ci, 2, [...chain, ...next])
    } else {
      // inside a chain: split after this term (and → or)
      c.splice(at.ci, 1, chain.slice(0, at.ti + 1), chain.slice(at.ti + 1))
    }
  })
}

/** apply a saved filter as a named token: (<expr>) with the connector
 *  rule (same key set joins or, design §4.3) + its annotation.
 *  THE COMBINE LAW (fix 5): an expression already active (bare or
 *  wrapped) is annotated, never re-added — the bar keeps ONE named
 *  chip, no duplicate raw tokens beside it. The pushed term is the
 *  PARSED body (fix-filter-blocks): a multi-chain expression lands as
 *  a real bracket block, a single predicate as a bare chip — never a
 *  raw paren blob. */
function addSavedFilter(f: SavedFilter) {
  if (!annotatedIds.value.includes(f.id)) {
    emit('update:saved', [...annotatedIds.value, f.id].join(','))
  }
  if (filterContains(props.filter, f.filter)) return
  const conn = joinConnector(props.filter, f.filter)
  const body = fromRsqlChains(`(${f.filter})`)
  const terms = body.flatMap((chain) => chain)
  if (!terms.length) return
  update((list) => {
    if (conn === 'and' && list.length) list[list.length - 1]!.push(...terms)
    else list.push([...terms])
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
/** the engine's writable open flag (page surfaces): the content (`popKind`,
 *  `condWork`, `namedCard`) clears when the engine reports the close, after
 *  its fade, never at its start */
const popOpen = ref(false)
const rootEl = ref<HTMLElement | null>(null)
/** the open panel's content wrapper (`filter-popover` and its kin) */
const contentEl = ref<HTMLElement | null>(null)
const barEl = ref<HTMLElement | null>(null)
const tokensEl = ref<HTMLElement | null>(null)
const inputEl = ref<HTMLInputElement | null>(null)
/** focus-within the ROOT (input, tokens, popovers — never just the
 *  input). THE FOCUS LAW (fix 2): the editing overlay STAYS OPEN
 *  through in-bar interactions; only blur-outside or Esc collapses —
 *  and that collapse LINGERS 160 ms (`scheduleCollapse`: the pointer
 *  gap, the +N overlay's last fit) */
const inputFocused = ref(false)
/** the focus sits INSIDE the root, this instant and with no grace: the
 *  half of `editing` the page's keys never wait on (fix-registry-key-race) */
const rootFocused = ref(false)
const dialogOpen = ref(false)

const editing = computed(() => inputFocused.value || popKind.value !== null || dialogOpen.value)
watch(editing, (on) => editStore.set(on), { immediate: true })

/** the engine's card is fading out: its close has begun (`onPopClosing`) */
const popClosing = ref(false)
/** the focus sits in the card's layer container (`onCardFocusin`,
 *  `onCardFocusout`); read once more as a close begins */
const focusInCard = ref(false)
/** an open panel holds the keys; a closing one only while the focus is
 *  still in it (Escape leaves it in the panel's field through the fade) */
const panelHasKeys = computed(() => popKind.value !== null && (!popClosing.value || focusInCard.value))

/** THE BAR HAS THE KEYS: the focus in it, or one of its panels (their DOM
 *  lies outside the root) or its expand dialog open. Published beside the
 *  lingering `editing` (fix-registry-key-race): a reader who leaves the
 *  bar (Escape, a tap elsewhere) and presses j at once gets the walk —
 *  the keymap yields to THIS fact, never to the grace. Chromium fires
 *  focusout (no destination) when the focused control leaves the DOM
 *  too, so the fact cannot strand on a removed chip */
const hasKeys = computed(() => rootFocused.value || panelHasKeys.value || dialogOpen.value)
watch(hasKeys, (on) => editStore.setKeys(on), { immediate: true })

let collapseTimer: ReturnType<typeof setTimeout> | null = null
/** a pointerdown INSIDE the bar suppresses collapse for a grace
 *  window: browsers that do not focus buttons on click (Safari) blur
 *  the input first and open the token's popover only on click — the
 *  overlay must survive that gap (the owner's +N regression) */
let pointerGuardUntil = 0

function onRootPointerdown(e: PointerEvent) {
  if (rootEl.value?.contains(e.target as Node)) pointerGuardUntil = performance.now() + 400
}
/** A PRESS ON A RESTING CONDITION MOVES NOTHING (openspec fix-touch-rest, R1
 *  to R3). A press gives the pressed button the focus, the focus opens the
 *  editing bar, and its grips push every chip right before the release: the
 *  click landed on what had slid under the pointer. So on the resting bar a
 *  press takes no focus; a card or a value edit then opens the bar itself.
 *  `mousedown` and not `pointerdown`: the page's outside-press listeners still
 *  hear the press (another menu closes), and a field focused outside the bar
 *  loses the focus by hand, as the press's own default would have done. Shift
 *  keeps its road (selecting opens the bar); an open bar is untouched, so the
 *  press commits an open value edit */
function onRestingPress(e: MouseEvent) {
  if (props.layout !== 'bar' || editing.value || e.button !== 0 || e.shiftKey) return
  if (!(e.target instanceof Element) || !e.target.closest('button')) return
  e.preventDefault()
  const held = document.activeElement
  if (held instanceof HTMLElement && !rootEl.value?.contains(held)) held.blur()
}
function onRootFocusin() {
  if (collapseTimer) {
    clearTimeout(collapseTimer)
    collapseTimer = null
  }
  inputFocused.value = true
  rootFocused.value = true
}
function onRootFocusout(e: FocusEvent) {
  const to = e.relatedTarget as Node | null
  if (to && rootEl.value?.contains(to)) return
  rootFocused.value = false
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

function clearPanel() {
  popKind.value = null
  condWork.value = null
  namedCard.value = null
}

/** the panel the content wrapper sits in: the engine's `.tor-pop` on a
 *  page surface, the wrapper itself inline */
function panelHolder(): Element | null {
  return contentEl.value?.closest('.tor-pop') ?? contentEl.value
}

/** §3.4's focus return (the panel's DOM lies outside the root, so the
 *  stack's container check cannot see its focus): a close that orphaned
 *  PANEL focus onto <body> returns it to the bar's input. Focus that was
 *  already elsewhere (the input itself, plain body) is left exactly where
 *  it was: the collapse law reads body focus as "focus left the bar" */
function returnFocusFromPanel() {
  const panel = panelHolder()
  const wasInPanel = !!(panel && document.activeElement instanceof Node && panel.contains(document.activeElement))
  if (wasInPanel) {
    void nextTick(() => {
      if (document.activeElement === document.body) inputEl.value?.focus()
    })
  }
}

/** the close's tail, run once the content is gone */
function afterPanelClosed() {
  scheduleCollapse()
  void nextTick(() => scheduleFit())
}

/** every close, the component's own: through the engine on a page surface
 *  (it fades, then reports `update:open` false: `onPopUpdate`), at once
 *  inline (no engine) */
function closePopovers() {
  if (props.pickersInline) {
    returnFocusFromPanel()
    clearPanel()
    afterPanelClosed()
    return
  }
  // never a second path on a repeat request mid-fade (a programmatic
  // close and the engine's own may both ask): the content clears with
  // the engine's report, once
  popOpen.value = false
}

/** the engine's report: open (it opened) or closed (its fade ended, or a
 *  close of its own: outside, Escape, focus out, Back, route).
 *
 *  THE ROUTING (S6b's stack core, kept; the bar's one local outside
 *  listener, gone with its L4 waiver): the engine's ONE document
 *  pointerdown listener closes the card on a tap outside its layer
 *  container and the root (a tap on the bar is never outside); Escape,
 *  Back and every confirmed route change reach the card through the
 *  layer stack, as the engine's own `closeNow`; a focus move out is the
 *  engine's K6 */
function onPopUpdate(open: boolean) {
  if (open) {
    popOpen.value = true
    return
  }
  returnFocusFromPanel()
  popOpen.value = false
  clearPanel()
  afterPanelClosed()
}

/** a panel opens, or takes another's place: ONE engine layer throughout.
 *  An open (or closing) engine is re-asserted across a tick: false lands
 *  as the close, true on the next tick as the engine's RETAKE (an exit
 *  already started is cancelled before a paint), so the content swaps
 *  under the one card */
function showPanel(kind: Exclude<PopKind, null>) {
  // content present = open or mid-exit (the engine's own closes leave `popOpen` true until its report)
  const wasOpen = popKind.value !== null
  popKind.value = kind
  if (props.pickersInline) return
  if (wasOpen) {
    popOpen.value = false
    void nextTick(() => {
      popOpen.value = true
    })
  } else {
    popOpen.value = true
  }
}

/** THE LANDING outlives the engine's K2 (it focuses its own panel one tick
 *  after the open, and again after a retake): the landing waits a task, then
 *  for its element to be mounted */
async function landFocus(find: () => HTMLElement | null | undefined) {
  await new Promise<void>((resolve) => setTimeout(resolve, 0))
  for (let i = 0; i < 20; i++) {
    const el = find()
    if (el) {
      el.focus()
      return
    }
    await new Promise<void>((resolve) => setTimeout(resolve, 16))
  }
}

// THE BAR'S GUARD (the card rides the popover engine, whose trigger is the
// ROOT, where every bar control's focusout and keydown arrives; the engine's
// K6 compares a focus move's target with the trigger by equality and K5
// enters the card on any Tab): the component stops, in its own zone, what
// is no leave and no entry. A focusout whose destination lies inside the
// root is stopped before the engine's listeners hear it (on the root's side
// the row holding the bar and its actions; on the card's side a capture-phase
// listener on the card's layer container, the engine's panel itself included:
// a tap on its padding focuses it); a bar control's Tab is stopped below the
// root only while a next bar control remains (the browser walks on): the last
// control's Tab reaches the root, where K5 enters the card.
function onBarFocusout(e: FocusEvent) {
  const to = e.relatedTarget
  if (to instanceof Node && rootEl.value?.contains(to)) e.stopPropagation()
}

const BAR_TABBABLE = 'a[href], button, input, select, textarea, [tabindex]'
function barTabbables(row: HTMLElement): HTMLElement[] {
  return Array.from(row.querySelectorAll<HTMLElement>(BAR_TABBABLE)).filter(
    (el) => el.getAttribute('tabindex') !== '-1' && !el.matches(':disabled') && !el.closest('[inert], [hidden]'),
  )
}

function onBarTab(e: KeyboardEvent) {
  if (e.key !== 'Tab' || e.shiftKey) return
  const row = e.currentTarget as HTMLElement
  const list = barTabbables(row)
  const at = e.target instanceof HTMLElement ? list.indexOf(e.target) : -1
  if (at !== -1 && at < list.length - 1) e.stopPropagation()
}

let cardGuardEl: HTMLElement | null = null
function onCardFocusin() {
  focusInCard.value = true
}
function onCardFocusout(e: FocusEvent) {
  const to = e.relatedTarget
  if (!(to instanceof Node && cardGuardEl?.contains(to))) focusInCard.value = false
}
/** the engine's word on its exit fade (the state: `panelHasKeys`) */
function onPopClosing(closing: boolean) {
  if (closing) focusInCard.value = !!cardGuardEl?.contains(document.activeElement)
  popClosing.value = closing
}
function detachCardGuard() {
  cardGuardEl?.removeEventListener('focusout', onBarFocusout, true)
  cardGuardEl?.removeEventListener('focusin', onCardFocusin, true)
  cardGuardEl?.removeEventListener('focusout', onCardFocusout, true)
  cardGuardEl = null
}
watch(contentEl, (el) => {
  if (props.pickersInline) return
  const container = el?.closest('.tor-pop')?.closest<HTMLElement>('[data-tor-layer]') ?? null
  if (!container || container === cardGuardEl) return
  detachCardGuard()
  cardGuardEl = container
  container.addEventListener('focusout', onBarFocusout, true)
  container.addEventListener('focusin', onCardFocusin, true)
  container.addEventListener('focusout', onCardFocusout, true)
})

function setRoot(el: unknown, trig: Record<string, unknown> | null) {
  rootEl.value = el instanceof HTMLElement ? el : null
  ;(trig?.ref as ((el: unknown) => void) | undefined)?.(el)
}

/** the expand shortcut also works from inside the card (the card's DOM
 *  lies outside the root, so its keydown no longer bubbles to it) */
function onPanelKeydown(e: KeyboardEvent) {
  if (props.pickersInline) return
  // THE NAMED CARD IS NO MENU (fix-named-card-keyboard-walk). Its landing is the wrapper (`tabindex="-1"`, kept by
  // `landFocus`), the engine's panel child; the engine's K3 reads a non-tabbable child as a roving menu's item (the ARIA
  // menu pattern: Tab leaves) and closes the card, so the seven controls were reached by pointer alone (measured: Tab
  // closes it from the landing; so does a Tab after a click on the card's words). The card is a dialog's content
  // holding controls: a forward Tab on a part of it that is no control (the wrapper itself, the leading expression
  // block `.named-rsql`) is the BROWSER's own walk, so it is kept from the panel here (never prevented, never a focus
  // move of ours): the browser rests on the block where the platform makes it a stop, then Edit expression. Shift+Tab
  // (K4), Tab from the last control (K3), K5's entry, Escape and the shortcut stay the engine's and below. Order with
  // the switcher's step: the block's Tab never reaches the engine, so the two compose in either order.
  if (
    popKind.value === 'named' &&
    e.key === 'Tab' &&
    !e.shiftKey &&
    !e.defaultPrevented &&
    contentEl.value &&
    e.target instanceof HTMLElement &&
    contentEl.value.contains(e.target) &&
    !barTabbables(contentEl.value).includes(e.target)
  ) {
    e.stopPropagation()
  }
  onBarKeydown(e)
}

/** THE HOST of the bar: on a page surface ONE `TorPopover` (the engine:
 *  the card escapes the scroll container's clip, its hit area is whole)
 *  whose trigger is the root and whose content is the panels; inline (the
 *  expand dialog's nested bar) NO engine: the panels render in flow inside
 *  the root */
const TorFilterHost = defineComponent({
  name: 'TorFilterHost',
  props: {
    engine: { type: Boolean, default: false },
    open: { type: Boolean, default: false },
    label: { type: String, default: '' },
  },
  emits: { 'update:open': (_v: boolean) => true, closing: (_v: boolean) => true },
  slots: Object as SlotsType<{
    root: { trig: Record<string, unknown> | null; panels: (() => VNode[]) | null }
    panels: Record<string, never>
  }>,
  setup(hostProps, { slots, emit }) {
    return () =>
      hostProps.engine
        ? h(
            TorPopover,
            {
              open: hostProps.open,
              trigger: 'manual',
              kind: 'dialog',
              placement: 'bottom-start',
              label: hostProps.label,
              'onUpdate:open': (v: boolean) => emit('update:open', v),
              onClosing: (v: boolean) => emit('closing', v),
            },
            {
              trigger: ({ props: trig }: { props: Record<string, unknown> }) => slots.root({ trig, panels: null }),
              default: () => slots.panels({}),
            },
          )
        : slots.root({ trig: null, panels: slots.panels as () => VNode[] })
  },
})

/** the engine's accessible name follows the open panel */
const popLabel = computed(() => {
  if (popKind.value === 'save') return 'Save this query'
  if (popKind.value === 'cond' && condWork.value) return `Edit condition ${condWork.value.key} ${condWork.value.op}`
  if (popKind.value === 'named' && namedCard.value) return namedCard.value.name
  return 'Add filter condition'
})

onBeforeUnmount(() => {
  detachCardGuard()
  if (collapseTimer) clearTimeout(collapseTimer)
  editStore.set(false)
  editStore.setKeys(false)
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
// another filter is counted from nothing: `fit` can only add to the count (a
// browser's scrollWidth is never under its clientWidth), and a condition now
// leaves the RESTING bar (fix-touch-rest, R1), which would leave the ones that
// stay behind the +N
watch(
  () => props.filter,
  () => {
    hiddenCount.value = 0
  },
)

// ── the picker (§6) ───────────────────────────────────────────────────

/** the picker's foot verb: the input takes focus BEFORE the card closes, so
 *  it is the help dialog's opener and Escape returns there (openspec
 *  simplify-filter-field, R7) */
function openHelp() {
  inputEl.value?.focus()
  closePopovers()
  helpOpen.value = true
}

function openPicker() {
  condWork.value = null
  namedCard.value = null
  showPanel('picker')
  void loadSaved()
  void landFocus(() => document.querySelector<HTMLElement>('[data-testid="filter-picker-search"]'))
}

function pickerApply(chip: Chip) {
  closePopovers()
  addTerm(chip, nextConn.value)
  void nextTick(() => inputEl.value?.focus())
}

function pickerApplySaved(f: SavedFilter) {
  closePopovers()
  addSavedFilter(f)
}

// ── the condition popover (a field chip's value step) ─────────────────

/** at is an ADDRESS now (fix-filter-blocks): a chip inside a bracket
 *  group opens the same popover, prefilled from its own token */
const condWork = ref<{ key: string; op: Op; values: string[]; noValue: boolean; at: TermHop[] | null; spent?: boolean } | null>(null)
const condValues = ref<{ value: string; count?: number }[]>([])
const condLoading = ref(false)
let cseq = 0
const condAtKey = computed(() => (condWork.value?.at && !condWork.value.spent ? keyOf(condWork.value.at) : null))

async function openCondition(at: TermHop[] | null, key: string) {
  namedCard.value = null
  showPanel('cond')
  condWork.value = { key, ...condReading(at ? resolveToken(chains.value, at) : undefined), at }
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

/** what the card shows of a condition: operator, ticks, "No value" */
function condReading(t: FilterToken | undefined) {
  return {
    op: t ? opOf(t) : ('==' as Op),
    values: t ? valuesOf(t) : [],
    noValue: t ? noValue(t) : false,
  }
}

// the host's filter landed. After an edit of this bar the card takes its
// condition's new address, and reads it again where the edit changed it
// (R1, R2). With no condition to follow (removed, or the filter replaced
// from outside) it is spent and closes, writing nothing (R3)
watch(
  () => props.filter,
  (filter) => {
    const edit = carried
    carried = null
    const w = condWork.value
    if (!w?.at || w.spent) return
    const leaf = edit?.rsql === filter ? leavesOf(chains.value)[edit.rank] : undefined
    if (!leaf) {
      w.spent = true
      closePopovers()
      return
    }
    w.at = leaf.at
    if (edit!.changed) Object.assign(w, condReading(leaf.t))
  },
)

function commitCond() {
  const w = condWork.value
  if (!w || w.spent) return
  const chip = chipOf(w.key, w.op, w.values, w.noValue)
  if (!chip) {
    // nothing left of the condition: it goes by the card's own verb, which closes the card with it
    removeCondition()
    return
  }
  if (w.at) {
    update((list) => replaceTerm(list, w.at!, chip))
    // the card's own write: it holds this already, and keeps its operator
    if (carried) carried.changed = false
  } else {
    addTerm(chip, nextConn.value)
  }
}

/** THE CARD'S VERB (openspec fix-touch-floors-rest, R6; the owner's ruling
 *  Q1): under a finger the crosses in the chips are not drawn, and the card
 *  takes the whole condition out: one `update:filter`, the card closed by
 *  the Back button's own road, and the focus on the bar's input, where the
 *  reader goes on. Removing takes two taps there: the card, then this verb.
 *  THE CARD IS SPENT with its condition: the address now names the NEXT one,
 *  and a popover card still takes taps while it fades */
function removeCondition() {
  const w = condWork.value
  if (!w?.at || w.spent) return
  w.spent = true
  removeTerms([w.at])
  closePopovers()
  inputEl.value?.focus()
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
/** a bar of this component nested in a panel or the dialog (a recursive mount): what the parent reads off it */
type NestedBar = { panelDirty?: () => boolean }
/** the bar nested under the named card's edit step (its own typed values feed `panelDirty`) */
const exprBar = ref<NestedBar | null>(null)
const namedEditingExpr = ref(false)
const namedDraft = ref('')
const renaming = ref(false)
const renameValue = ref('')

function openNamedCard(f: SavedFilter) {
  condWork.value = null
  namedCard.value = f
  showPanel('named')
  namedEditingExpr.value = false
  namedDraft.value = f.filter
  renaming.value = false
  void landFocus(() => contentEl.value)
}

const maintainer = computed(() => canMaintainProject(auth.profile, project.value))

interface ScopeOption { value: 'personal' | 'group' | 'project'; disabled: boolean; reason: string }
const scopeOptions = computed<ScopeOption[]>(() => [
  { value: 'personal', disabled: false, reason: '' },
  // THE GROUP SCOPE WAITS FOR ITS CHOOSER (openspec fix-house-picker-models-2, design 6): the server
  // refuses `group` without a group id (its own 400, "group scope requires groupId") and the web reads
  // no group list, so no chooser can be filled; the option is DISABLED with its reason, the house's
  // own pattern for `project`, on both surfaces that read this one list. The chooser is queued as its
  // own change (add-filter-group-scope-chooser). An existing group-scoped filter's card keeps its
  // scope words and can move to either enabled scope.
  { value: 'group', disabled: true, reason: 'Needs an owning group, which this form cannot choose yet' },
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
  closePopovers()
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
  condWork.value = null
  namedCard.value = null
  showPanel('save')
  saveName.value = ''
  saveScope.value = 'personal'
  saveFolder.value = ''
  saveQuick.value = true
  void loadFilterGroups()
  void landFocus(() => document.querySelector<HTMLInputElement>('[data-testid="filter-save-name"]'))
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
    // a list the API does not answer is no verdict (Law A): the ref keeps
    // what it holds, unloaded or loaded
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
  closePopovers()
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

/** THE DIALOG's DIRTY CONTRACT (openspec fix-house-picker-models-2, design 3b; the house's dirty law: design-system
 *  "TorDialog mask taps close closable dialogs", web-ui-shell "Open, back and close", web/STYLEGUIDE.md "The dirty
 *  guard is every layer's"): the expand dialog holds unsaved input and DECLARES it. DIRTY when the draft drifted
 *  from the applied filter (NORMALIZED, as `namedDrifted` compares: quoting and ordering drift are no drift; the
 *  dialog's value is the lane's where it holds one, as `applyDialog` reads it), or a nested panel holds a typed
 *  value (`panelDirty`, read off the dialog's own bar). A STABLE function (the primitive registers the reference
 *  it is given at its open: it reads the state when the stack asks, never a captured value). */
const dialogBar = ref<NestedBar | null>(null)
function dialogDirty(): boolean {
  if (normalizeRsql(rsqlLane.value.trim() || draft.value) !== normalizeRsql(props.filter)) return true
  return dialogBar.value?.panelDirty?.() ?? false
}

/** the dialog kept the overlay up (dialogOpen is an editing state);
 *  when it closes, collapse unless focus already returned to the bar */
watch(dialogOpen, (open) => {
  if (!open) scheduleCollapse()
})

/** a dialog whose opener is gone (a filter emptied there takes Expand along)
 *  would leave focus on <body>. TorDialog reports its close BEFORE the layer
 *  leaves and returns focus, so the landing looks a tick later (openspec
 *  simplify-filter-field, R7) */
function landAfterDialog() {
  void nextTick(() => {
    const at = document.activeElement
    if (!at || at === document.body) inputEl.value?.focus()
  })
}

// ── a refused filter (openspec simplify-filter-field, R6) ─────────────

/** the reason when the host's error is the server refusing the filter text,
 *  else null: any other error shows as it is, without verbs */
const refusal = computed(() => (props.error ? readFilterRefusal(props.error) : null))

function editRefused() {
  inputEl.value?.focus()
}

/** Clear leaves with the line. By keyboard focus lands on the input; a
 *  pointer Clear focuses nothing (a phone would open its keyboard over the
 *  rows the reader asked for) */
function clearRefused(e: MouseEvent) {
  emit('update:filter', '')
  emit('update:saved', '')
  if (e.detail === 0) inputEl.value?.focus()
}

/** the BLOCK frame shows focus while the text input holds it (the bar
 *  layout's editing frame carries the focus colour already) */
const textFocused = ref(false)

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

/** Backspace on the empty input focuses the last token; again removes.
 *  ESCAPE HERE IS THE BLUR, the bar's own act with no layer for the stack to act on: the spec'd
 *  road that collapses the editing overlay (web-ui-query-builder "Named saved filters": only
 *  blur-outside or Escape collapses it). It is NOT struck (a spec'd road), and it stands down
 *  under BOTH of the stack's marks (openspec fix-house-picker-models-2, design 3, R1 and the
 *  round-3 review's find): `isComposing` (an IME's Escape is the IME's: the stack's own guard,
 *  layers.ts `onEsc`; the tip blurred the input under it) and `defaultPrevented` (a key the
 *  stack CONSUMED closed the top layer already: a panel open in either mount is a layer the
 *  stack answers first, so the input is never blurred under it; the tip's first branch closed
 *  the panel by its own hand here, the ELEVENTH site struck, and its else kept this blur off an
 *  open panel). With no layer the blur runs as spec'd. */
function onInputKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (e.isComposing || e.defaultPrevented) return
    e.preventDefault()
    inputEl.value?.blur()
    return
  }
  if (e.key === 'Enter') {
    if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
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

// ── block moves: brackets + drag/keyboard reordering (fix-filter-blocks) ──

/** a human summary for announcements and grip labels */
function tokenLabel(t: FilterToken): string {
  if (isChip(t)) return `${t.key} ${OP_SYMBOL[t.op] ?? t.op} ${t.value}`
  if (isGroup(t)) return `group (${toRsqlChains(t.group)})`
  return t.raw
}

/** the live region (WCAG 2.5.7): every move announces what moved and
 *  where it landed */
const moveLive = ref('')
function announceMove(token: FilterToken, hops: TermHop[], list: FilterToken[][]) {
  let pos = 0
  let total = 0
  let found = false
  walkTerms(list, (_t, addr) => {
    total++
    if (!found && keyOf(addr) === keyOf(hops)) {
      pos = total
      found = true
    }
  })
  moveLive.value = `${tokenLabel(token)}, position ${pos} of ${total}${hops.length > 1 ? ', inside brackets' : ''}`
}

/** THE MOVE (pointer and keyboard share it): lift the token at
 *  `from`, re-insert relative to the anchor by mode —
 *    before/after: an AND move inside the anchor's chain
 *    or:          a new chain after the anchor's chain (an OR move)
 *    into:        append at the end of the anchor group's last chain
 *  Returns the new RSQL, or null when refused (dropping a bracket
 *  into itself, past the depth cap, or onto its own slot). */
function moveTerm(from: TermHop[], anchor: TermHop[], mode: 'before' | 'after' | 'or' | 'into'): Edit | null {
  const same = keyOf(from) === keyOf(anchor)
  if (same) return null // onto its own slot (before/after) or a self-drop
  // (into/or): a clean no-op — the dragged block never swallows or
  // re-chains itself
  // the anchor inside the moved group (or the group itself) is a self-nest
  const inside =
    anchor.length >= from.length &&
    from.every((h, i) => anchor[i] && anchor[i]!.ci === h.ci && anchor[i]!.ti === h.ti) &&
    anchor.length > from.length
  if (inside) return null
  const list = cloneChains(chains.value)
  // lift (no pruning: emptied chains drop at serialize; a 1-chain
  // bracket body unwraps there too)
  const fromContainer = containerAt(list, from.slice(0, -1))
  const fh = from[from.length - 1]!
  if (!fromContainer) return null
  const token = fromContainer[fh.ci]?.[fh.ti]
  if (!token) return null
  fromContainer[fh.ci].splice(fh.ti, 1)
  // adjust the anchor when its route passes through the lifted
  // token's container: the lift shifts later terms down by one, and
  // the anchor's hop at THAT level must follow — the final hop for a
  // direct sibling, or the descent into a later sibling group at ANY
  // level of the path (the review's repro: a dragged past a bracket
  // left the anchor pointing one group too far)
  const anchorPath = anchor.slice(0, -1).map((h) => ({ ...h }))
  const a = { ...anchor[anchor.length - 1]! }
  const liftPrefix = from.slice(0, -1)
  const throughLift =
    anchorPath.length >= liftPrefix.length &&
    liftPrefix.every((h, i) => anchorPath[i]!.ci === h.ci && anchorPath[i]!.ti === h.ti)
  if (throughLift) {
    const hop = anchorPath.length > liftPrefix.length ? anchorPath[liftPrefix.length]! : a
    if (hop.ci === fh.ci && hop.ti > fh.ti) hop.ti--
  }
  // place
  const subtree = treeDepth([[token]])
  if (mode === 'into') {
    const g = resolveToken(list, [...anchorPath, a])
    if (!g || !isGroup(g)) return null
    // the token joins the group's body: its enclosing depth grows by one
    if (anchorPath.length + 1 + subtree > MAX_GROUP_DEPTH) return null
    if (g.group.length) g.group[g.group.length - 1]!.push(token)
    else g.group.push([token])
  } else {
    const c = containerAt(list, anchorPath)
    if (!c) return null
    if (anchorPath.length + subtree > MAX_GROUP_DEPTH) return null
    if (mode === 'or') {
      if (!c[a.ci]) return null
      c.splice(a.ci + 1, 0, [token])
    } else {
      const chain = c[a.ci]
      if (!chain) return null
      chain.splice(mode === 'after' ? a.ti + 1 : a.ti, 0, token)
    }
  }
  return edited(list)
}

/** attribute-value-safe form for [data-rsql="..."] selectors
 *  (CSS.escape is unavailable in jsdom) */
function attrSel(value: string): string {
  return value.replace(/["\\]/g, '\\$&')
}

/** the drag in flight; `overKey` is the active zone's data-drop value */
const drag = ref<{ from: TermHop[]; token: FilterToken; overKey: string | null } | null>(null)
const dragFromKey = computed(() => (drag.value ? keyOf(drag.value.from) : ''))
/** grips + zones render on the editing surfaces: the focus overlay
 * (bar layout) and the block layout (the design: drag happens there
 * and in the expand dialog, never in the resting one-line bar) */
const gripsOn = computed(() => editing.value || props.layout === 'block')
const dragZone = computed(() => !!drag.value && gripsOn.value)
/** the key of chain ci's LAST term (the OR zone's anchor) */
function chainLastKey(ci: number): string | null {
  const chain = chains.value[ci]
  if (!chain || !chain.length) return null
  return `${ci}:${chain.length - 1}`
}

/** the live RSQL the drop would produce (the preview line under the bar) */
const dragPreview = computed(() => {
  const d = drag.value
  if (!d || !d.overKey) return ''
  const [anchorKey, mode] = d.overKey.split('|') as [string, 'before' | 'after' | 'or' | 'into']
  return moveTerm(d.from, hopsOf(anchorKey), mode)?.rsql ?? ''
})

function zoneAt(e: PointerEvent): Element | null {
  // the FULL stack at the point: overlaying UI (the report's floating
  // controls) must not shadow a zone that is visually beneath it
  try {
    if (typeof document.elementsFromPoint === 'function') {
      const stack = document.elementsFromPoint(e.clientX, e.clientY)
      const z = stack.find((el) => el.closest?.('[data-drop]'))
      if (z) return z.closest('[data-drop]')
    }
  } catch {
    /* jsdom without layout: the event's own target answers */
  }
  const el = (e.target as Element | null) ?? null
  return el && el.closest ? el.closest('[data-drop]') : null
}

function onDragPointerMove(e: PointerEvent) {
  if (!drag.value) return
  const zone = zoneAt(e)
  drag.value = { ...drag.value, overKey: zone?.getAttribute('data-drop') ?? null }
}

function onDragPointerUp(e: PointerEvent) {
  const d = drag.value
  endDrag()
  if (!d) return
  const zone = zoneAt(e)
  const key = zone?.getAttribute('data-drop')
  if (!key) return
  applyDrop(d.from, key)
}

function endDrag() {
  drag.value = null
  window.removeEventListener('pointermove', onDragPointerMove)
  window.removeEventListener('pointerup', onDragPointerUp)
  window.removeEventListener('pointercancel', endDrag)
}

/** pointer twin: lift on grip pointerdown, drop on the zone under the
 *  pointer (pointer capture keeps the events flowing; the zones
 *  themselves stay decorative) */
function gripDown(e: PointerEvent, addr: TermHop[]) {
  if (!gripsOn.value || props.mode === 'text') return
  if (e.pointerType === 'mouse' && e.button !== 0) return
  const token = resolveToken(chains.value, addr)
  if (!token) return
  e.preventDefault()
  drag.value = { from: addr, token, overKey: null }
  try {
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  } catch {
    /* jsdom: capture unavailable; the window listeners carry it */
  }
  window.addEventListener('pointermove', onDragPointerMove)
  window.addEventListener('pointerup', onDragPointerUp)
  window.addEventListener('pointercancel', endDrag)
}

function applyDrop(from: TermHop[], key: string) {
  const [anchorKey, mode] = key.split('|') as [string, 'before' | 'after' | 'or' | 'into']
  const anchor = hopsOf(anchorKey)
  const move = moveTerm(from, anchor, mode)
  if (move === null) {
    moveLive.value = 'Cannot drop there'
    return
  }
  const next = move.rsql
  emitEdit(move)
  // re-locate the moved token (its serialized form survives the round
  // trip) to announce position and keep keyboard flow on its grip.
  // THE LANDED LIST IS THE EMITTED RSQL, never props.filter: URL-synced
  // parents apply the update on a router round trip — a tick LATER —
  // so re-parsing the prop can still show the PRE-move tree
  const token = resolveToken(chains.value, from)
  const label = token ? tokenToRsql(token) : ''
  const list = fromRsqlChains(next)
  let landed: TermHop[] | null = null
  walkTerms(list, (t, addr) => {
    if (!landed && tokenToRsql(t) === label) landed = addr
  })
  void nextTick(() => {
    grabGrip(label)?.focus()
    focusFollow.value = { label, rsql: next } // re-assert when the parent applies
    if (landed) announceMove(resolveToken(list, landed)!, landed, list)
  })
}

/** the keyboard twin (WCAG 2.5.7): Space/Enter arms the grip; ←/→
 *  walk siblings (AND moves); ↑/↓ cross brackets and chains (OR moves
 *  and bracket in/out); Escape disarms. Every move announces. */
const armedKey = ref<string | null>(null)

/** keep the moved token's grip focused across the parent's LATE apply:
 *  URL-synced parents land the new filter on a router round trip — a
 *  tick after the move — and the position-keyed lanes re-purpose the
 *  focused element into the displaced token's grip; when the emitted
 *  rsql finally arrives, hand focus back to the MOVED token */
const focusFollow = ref<{ label: string; rsql: string } | null>(null)
function grabGrip(label: string): HTMLElement | null {
  return barEl.value?.querySelector<HTMLElement>(`[data-grip][data-rsql="${attrSel(label)}"]`) ?? null
}
watch(
  () => props.filter,
  (f) => {
    const ff = focusFollow.value
    if (ff && f === ff.rsql) {
      focusFollow.value = null
      grabGrip(ff.label)?.focus()
    }
  },
  { flush: 'post' }, // AFTER the re-render — a pre-flush focus would grab the element before it is re-purposed
)

function keyboardTarget(addr: TermHop[], dir: 'left' | 'right' | 'up' | 'down'): { anchor: TermHop[]; mode: 'before' | 'after' | 'or' | 'into' } | { note: string } {
  const hops = addr.slice(0, -1)
  const h = addr[addr.length - 1]!
  const container = containerAt(chains.value, hops)
  if (!container) return { note: 'Nothing to move past' }
  const chain = container[h.ci]
  if (dir === 'left') {
    if (!chain || h.ti === 0) return { note: 'Start of the list' }
    return { anchor: [...hops, { ci: h.ci, ti: h.ti - 1 }], mode: 'before' }
  }
  if (dir === 'right') {
    if (!chain || h.ti >= chain.length - 1) return { note: 'End of the list' }
    return { anchor: [...hops, { ci: h.ci, ti: h.ti + 1 }], mode: 'after' }
  }
  if (dir === 'up') {
    if (hops.length > 0) {
      // pop out of the bracket: the sibling right before the group
      return { anchor: hops, mode: 'before' }
    }
    const chain = container[h.ci] ?? []
    if (h.ci === 0 && chain.length <= 1) return { note: 'First condition' }
    if (h.ti < chain.length - 1) {
      // inside its chain: split this term out as its own row — anchor
      // the chain's LAST term (never the term itself: self-anchors are
      // refused as clean no-ops)
      return { anchor: [...hops, { ci: h.ci, ti: chain.length - 1 }], mode: 'or' }
    }
    if (h.ci === 0) {
      // chain 0's last term: split it out ahead of the row's rest —
      // anchor the term before it (same refusal: never itself)
      return { anchor: [...hops, { ci: 0, ti: h.ti - 1 }], mode: 'or' }
    }
    const prev = container[h.ci - 1]!
    return { anchor: [...hops, { ci: h.ci - 1, ti: Math.max(prev.length - 1, 0) }], mode: 'or' }
  }
  // down
  const next = chain?.[h.ti + 1]
  if (next && isGroup(next)) return { anchor: [...hops, { ci: h.ci, ti: h.ti + 1 }], mode: 'into' }
  if (hops.length > 0 && h.ci === container.length - 1 && h.ti === (chain?.length ?? 1) - 1) {
    // the last term of the bracket's last chain: pop out below the group
    return { anchor: hops, mode: 'after' }
  }
  if (hops.length === 0 && container[h.ci + 1]) {
    return { anchor: [...hops, { ci: h.ci + 1, ti: 0 }], mode: 'before' }
  }
  return { note: 'Nothing below' }
}

function gripKey(e: KeyboardEvent, addr: TermHop[]) {
  const k = keyOf(addr)
  if (e.key === ' ' || e.key === 'Enter') {
    e.preventDefault()
    armedKey.value = armedKey.value === k ? null : k
    if (armedKey.value) moveLive.value = `${tokenLabel(resolveToken(chains.value, addr) ?? { raw: '' })} armed. Arrows move it, Escape releases.`
    return
  }
  if (e.key === 'Escape') {
    armedKey.value = null
    endDrag()
    return
  }
  const dirs: Record<string, 'left' | 'right' | 'up' | 'down'> = { ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'up', ArrowDown: 'down' }
  const dir = dirs[e.key]
  if (!dir) return
  e.preventDefault()
  if (armedKey.value !== k) {
    moveLive.value = 'Press Space to arm moving, then arrows'
    return
  }
  const target = keyboardTarget(addr, dir)
  if ('note' in target) {
    moveLive.value = target.note
    return
  }
  const move = moveTerm(addr, target.anchor, target.mode)
  if (move === null) {
    moveLive.value = 'Cannot move there'
    return
  }
  const next = move.rsql
  emitEdit(move)
  const token = resolveToken(chains.value, addr)
  const label = token ? tokenToRsql(token) : ''
  // THE LANDED ADDRESS comes from the EMITTED RSQL, never props.filter
  // (URL-synced parents apply a tick later — the review's two-arrow
  // scenario died on the stale re-parse); the armed state re-points
  // SYNCHRONOUSLY so the next arrow moves again without a re-arm,
  // and whatever token takes over the OLD address never shows pressed
  const list = fromRsqlChains(next)
  let landed: TermHop[] | null = null
  walkTerms(list, (t, a) => {
    if (!landed && tokenToRsql(t) === label) landed = a
  })
  armedKey.value = landed ? keyOf(landed) : null
  void nextTick(() => {
    grabGrip(label)?.focus()
    focusFollow.value = { label, rsql: next } // re-assert when the parent applies
    if (landed) announceMove(resolveToken(list, landed)!, landed, list)
  })
}

// ── selection + wrap/ungroup (the bracket authoring) ─────────────────

const selected = ref(new Set<string>())
function toggleSelect(addrKey: string) {
  const next = new Set(selected.value)
  if (next.has(addrKey)) next.delete(addrKey)
  else next.add(addrKey)
  selected.value = next
}
function clearSelection() {
  selected.value = new Set()
}

/** the wrap: selected terms become one bracketed block. Two shapes:
 *  same-chain selection → an OR group at the first slot (the preview
 *  title shows the connector flip); a contiguous run of ENTIRE chains
 *  → brackets around the or-run, semantics preserved exactly. */
function wrapSelection(): { edit: Edit | null; why: string } {
  const keys = [...selected.value]
  if (keys.length < 2) return { edit: null, why: 'Select two or more conditions to group' }
  const list = cloneChains(chains.value)
  const spots: Array<{ hops: TermHop[]; ci: number; ti: number; token: FilterToken }> = []
  walkTerms(list, (t, addr) => {
    if (selected.value.has(keyOf(addr))) spots.push({ hops: addr.slice(0, -1), ci: addr[addr.length-1]!.ci, ti: addr[addr.length-1]!.ti, token: t })
  })
  if (spots.length < 2) return { edit: null, why: 'Select two or more conditions to group' }
  // the depth cap: wrapping inside a bracket is depth 2 at most
  if (spots.some((s) => s.hops.length > 1)) return { edit: null, why: 'Brackets nest two levels deep at most' }
  const first = spots[0]!
  const allSameChain = spots.every((s) => keyOf(s.hops) === keyOf(first.hops) && s.ci === first.ci)
  if (allSameChain) {
    const c = containerAt(list, first.hops)
    if (!c) return { edit: null, why: 'Cannot group there' }
    const chain = c[first.ci]!
    const taken = new Set(spots.map((s) => s.ti))
    const tokens = spots.map((s) => s.token)
    chain.splice(first.ti, chain.length - first.ti, ...chain.slice(first.ti).filter((_, ti) => !taken.has(ti + first.ti)))
    chain.splice(first.ti, 0, { group: tokens.map((t) => [t]) })
    return { edit: edited(list), why: '' }
  }
  // cross-chain: the selected terms must cover ENTIRE contiguous chains
  const byChain = new Map<number, { hopsKey: string; chain: FilterToken[] }>()
  for (const s of spots) {
    const key = keyOf(s.hops)
    if (!byChain.has(s.ci)) {
      const c = containerAt(list, s.hops)
      if (!c) return { edit: null, why: 'Cannot group there' }
      byChain.set(s.ci, { hopsKey: key, chain: c[s.ci]! })
    }
  }
  const chainIdxs = [...byChain.keys()].sort((a, b) => a - b)
  const contiguous = chainIdxs.every((ci, i) => i === 0 || ci === chainIdxs[i - 1]! + 1)
  if (!contiguous) return { edit: null, why: 'Group needs conditions from one row or adjacent rows' }
  const c = containerAt(list, first.hops)
  if (!c) return { edit: null, why: 'Cannot group there' }
  for (const ci of chainIdxs) {
    const covered = spots.filter((s) => s.ci === ci).length
    if (covered !== byChain.get(ci)!.chain.length) {
      return { edit: null, why: 'Grouping across rows needs every condition of those rows selected' }
    }
  }
  const taken = new Set(spots.map((s) => `${keyOf(s.hops)}|${s.ci}`))
  const body = chainIdxs.map((ci) => byChain.get(ci)!.chain)
  const lo = chainIdxs[0]!
  c.splice(lo, chainIdxs.length, [{ group: body }])
  void taken
  return { edit: edited(list), why: '' }
}

const wrapResult = computed(() => (selected.value.size >= 2 ? wrapSelection() : { edit: null, why: '' }))

function applyWrap() {
  const { edit } = wrapResult.value
  if (!edit) return
  clearSelection()
  emitEdit(edit)
  moveLive.value = 'Grouped the selection with brackets'
}

/** ungroup: split the group's chains back into its container at the
 *  group's slot (the title previews the resulting RSQL) */
function ungroupAt(addr: TermHop[]) {
  const edit = ungroupEdit(addr)
  if (edit) emitEdit(edit)
}
function ungroupEdit(addr: TermHop[]): Edit | null {
  const list = cloneChains(chains.value)
  const hops = addr.slice(0, -1)
  const h = addr[addr.length - 1]!
  const c = containerAt(list, hops)
  const g = c?.[h.ci]?.[h.ti]
  if (!c || !isGroup(g)) return null
  const chain = c[h.ci]!
  const before = chain.slice(0, h.ti)
  const after = chain.slice(h.ti + 1)
  c.splice(h.ci, 1, ...[before, ...g.group, after].filter((ch) => ch.length > 0))
  return edited(list)
}
function ungroupTitle(addr: TermHop[]): string {
  const next = ungroupEdit(addr)?.rsql
  return next ? `Ungroup to ${next}` : 'Ungroup'
}

// ── the lane state + controller (TorFilterLane's world) ─────────────

const laneState = computed<FilterLaneState>(() => ({
  editing: gripsOn.value,
  offered: offered.value,
  opSymbol: (op: Op) => OP_SYMBOL[op] ?? op,
  valuesOf,
  noValue,
  closedVocab,
  valueEdit: valueEdit.value,
  condAtKey: condAtKey.value,
  selected: selected.value,
  drag: drag.value ? { fromKey: dragFromKey.value, overKey: drag.value.overKey } : null,
  armedKey: armedKey.value,
}))

const laneOps: FilterLaneOps = {
  openCondition,
  valueClick: onValueClick,
  editValueInput,
  commitValueEdit,
  cancelValueEdit,
  removeValue,
  removeTerms,
  toggleTermGap,
  tokenKeydown: onTokenKeydown,
  gripDown,
  gripKey,
  toggleSelect,
  ungroupAt,
  ungroupTitle,
}

// ── the text mode shell (defects/milestones/space/manage) ─────────────

const textEl = ref<HTMLInputElement | null>(null)
function onTextKeydown(e: KeyboardEvent) {
  // the clear is no layer close (a standing road) and stays, behind the stack's two guards:
  // an IME's Escape belongs to the IME and a consumed key must not double-act; an empty
  // filter returns unprevented per the filter law
  if (e.key !== 'Escape' || e.isComposing || e.defaultPrevented || !props.filter) return
  e.preventDefault()
  emit('update:filter', '')
}

// ── the help dialog ───────────────────────────────────────────────────

const helpOpen = ref(false)

/** fallthrough attrs (aria-keyshortcuts, data-*) land on the TEXT
 * INPUT in text mode (the interactive element) and on the root in
 * rsql mode — hosts advertise keyboard shortcuts where they work */
defineOptions({ inheritAttrs: false })

/** A NESTED PANEL's TYPED VALUE (the dialog's dirty contract, above): the save form's name, the named card's
 *  rename (typed and differing from the card's own name: `commitRename` keeps an unchanged name, so nothing is
 *  lost) or its edited expression (the draft drifted from the saved filter, NORMALIZED), and the like in a bar
 *  nested under the card's own edit step. Exposed to the dialog's predicate; false with no panel open. */
function panelDirty(): boolean {
  if (popKind.value === 'save') return saveName.value.trim() !== ''
  if (popKind.value === 'named' && namedCard.value) {
    const f = namedCard.value
    if (renaming.value && renameValue.value.trim() !== '' && renameValue.value.trim() !== f.name) return true
    if (namedEditingExpr.value && normalizeRsql(namedDraft.value) !== normalizeRsql(f.filter)) return true
  }
  return exprBar.value?.panelDirty?.() ?? false
}

defineExpose({
  focus: () => (props.mode === 'text' ? textEl.value?.focus() : inputEl.value?.focus()),
  panelDirty,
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
      :size="14"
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
      class="torf-clear tor-hit"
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
  <TorFilterHost
    v-else
    :engine="!pickersInline"
    :open="popOpen"
    :label="popLabel"
    @update:open="onPopUpdate"
    @closing="onPopClosing"
  >
    <template #root="{ trig, panels }">
      <div
        :ref="(el) => setRoot(el, trig)"
        class="torf"
        :class="{ block: layout === 'block', refused: refusal !== null }"
        data-testid="tor-filter"
        v-bind="$attrs"
        @keydown="onBarKeydown"
        @focusin="onRootFocusin"
        @focusout="onRootFocusout"
        @pointerdown.capture="onRootPointerdown"
      >
        <!-- THE FIELD + ITS ACTIONS (fix-mobile-report-regressions task 4 — the
         owner's 2nd image, the fused toolbar): the ring belongs to the
         INPUT. .torf-linerow is the one row: .torf-field (position:
         relative — the editing overlay anchors to IT, never to the whole
         toolbar) wraps the bar, and the action icons stand OUTSIDE it,
         right-aligned: focusing the input can no longer light the icon
         row up as one glowing blob. -->
        <div
          class="torf-linerow"
          @focusout="onBarFocusout"
          @keydown="onBarTab"
        >
          <div class="torf-field">
            <!-- the host slot keeps 32px while the editing bar overlays (§2.2);
         AT REST the bar itself is the in-flow 32px row — the slot exists
         only while editing (fix 1: a permanent slot doubled the root to
         64px and hung the bar ~16px below the breadcrumb baseline) -->
            <div
              v-if="layout === 'bar' && editing && refusal === null"
              class="torf-slot"
              aria-hidden="true"
            />
            <div
              ref="barEl"
              class="torf-bar"
              :class="{
                editing: editing && layout === 'bar',
                block: layout === 'block',
                focused: layout === 'block' && textFocused,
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
                @mousedown="onRestingPress"
              >
                <template
                  v-for="(item, i) in items.items"
                  :key="item.id"
                >
                  <!-- the leading drop zone (an AND move ahead of the very first term) -->
                  <span
                    v-if="i === 0 && dragZone"
                    class="torf-dropzone"
                    :class="{ on: drag?.overKey === `${item.id}|before` }"
                    :data-drop="`${item.id}|before`"
                    aria-hidden="true"
                  />
                  <!-- the named token: bookmark + name + scope glyph (§3.1) -->
                  <button
                    v-if="item.seg.named && !hiddenIds.has(item.id)"
                    class="tok named tor-hit"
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
                        :size="12"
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
                    <!-- THE GROUP (fix-filter-blocks): a full bracketed block
                 while editing (or in block layout); a compact chip in
                 the resting one-line bar. The +N overflow counts it as
                 ONE item either way. -->
                    <span
                      v-if="!item.seg.named && isGroup(term.t) && (editing || layout === 'block') && !hiddenIds.has(item.id)"
                      class="tok grp"
                      :class="{ dragging: dragFromKey === `${term.ci}:${term.ti}`, sel: selected.has(`${term.ci}:${term.ti}`) }"
                      :data-tok="`${term.ci}:${term.ti}`"
                      data-testid="filter-group"
                    >
                      <button
                        v-if="gripsOn"
                        class="tok-grip tor-hit"
                        type="button"
                        :data-grip="`${term.ci}:${term.ti}`"
                        :data-rsql="tokenToRsql(term.t)"
                        :aria-label="`Move group (${toRsqlChains(term.t.group)})`"
                        :aria-pressed="armedKey === `${term.ci}:${term.ti}`"
                        :title="`Group (${toRsqlChains(term.t.group)}). Drag, or focus and press Space to move with arrows`"
                        @pointerdown.stop="gripDown($event, [{ ci: term.ci, ti: term.ti }])"
                        @keydown.stop="gripKey($event, [{ ci: term.ci, ti: term.ti }])"
                      >
                        <TorIcon
                          name="grip"
                          :size="12"
                        />
                      </button>
                      <button
                        class="tok-xbtn grp-act tor-hit"
                        type="button"
                        data-testid="filter-ungroup"
                        :aria-label="`Ungroup (${toRsqlChains(term.t.group)})`"
                        :title="ungroupTitle([{ ci: term.ci, ti: term.ti }])"
                        @click.stop="ungroupAt([{ ci: term.ci, ti: term.ti }])"
                      >
                        <TorIcon
                          name="ungroup"
                          :size="12"
                        />
                      </button>
                      <button
                        class="tok-xbtn tor-hit"
                        type="button"
                        :aria-label="`Remove group (${toRsqlChains(term.t.group)})`"
                        @click.stop="removeCoords([term])"
                      >
                        <TorIcon
                          name="x"
                          :size="12"
                        />
                      </button>
                      <span
                        class="grp-bracket tor-mono"
                        aria-hidden="true"
                      >(</span>
                      <TorFilterLane
                        :chains="term.t.group"
                        :hops="[{ ci: term.ci, ti: term.ti }]"
                        :depth="1"
                        :state="laneState"
                        :ops="laneOps"
                      />
                      <span
                        class="grp-bracket tor-mono"
                        aria-hidden="true"
                      >)</span>
                    </span>
                    <button
                      v-else-if="!item.seg.named && isGroup(term.t) && !hiddenIds.has(item.id)"
                      class="tok grpcompact"
                      type="button"
                      :data-tok="`${term.ci}:${term.ti}`"
                      :aria-label="`Group (${toRsqlChains(term.t.group)}). Activate to edit its conditions`"
                      :title="`Group (${toRsqlChains(term.t.group)}). Click to edit`"
                      data-testid="filter-group-compact"
                      @click.stop="inputEl?.focus()"
                      @keydown="onTokenKeydown($event, `${term.ci}:${term.ti}`)"
                    >
                      <span class="tok-text tor-mono">({{ toRsqlChains(term.t.group) }})</span>
                    </button>
                    <span
                      v-else-if="!item.seg.named && !isChip(term.t) && !isGroup(term.t) && !hiddenIds.has(item.id)"
                      class="tok raw"
                      :class="{ dragging: dragFromKey === `${term.ci}:${term.ti}`, sel: selected.has(`${term.ci}:${term.ti}`) }"
                      :data-tok="`${term.ci}:${term.ti}`"
                    >
                      <button
                        v-if="gripsOn"
                        class="tok-grip tor-hit"
                        type="button"
                        :data-grip="`${term.ci}:${term.ti}`"
                        :data-rsql="term.t.raw"
                        :aria-label="`Move ${term.t.raw}`"
                        :aria-pressed="armedKey === `${term.ci}:${term.ti}`"
                        :title="`${term.t.raw}. Drag, or focus and press Space to move with arrows`"
                        @pointerdown.stop="gripDown($event, [{ ci: term.ci, ti: term.ti }])"
                        @keydown.stop="gripKey($event, [{ ci: term.ci, ti: term.ti }])"
                      >
                        <TorIcon
                          name="grip"
                          :size="12"
                        />
                      </button>
                      <span class="tok-text tor-mono">{{ term.t.raw }}</span>
                      <button
                        class="tok-xbtn tor-hit"
                        type="button"
                        :aria-label="`Remove filter ${term.t.raw}`"
                        @click.stop="removeCoords([term])"
                      >
                        <TorIcon
                          name="x"
                          :size="12"
                        />
                      </button>
                    </span>
                    <span
                      v-else-if="!item.seg.named && isChip(term.t) && !hiddenIds.has(item.id)"
                      class="tok-term"
                    >
                      <button
                        v-if="gripsOn"
                        class="tok-grip tor-hit"
                        type="button"
                        :data-grip="`${term.ci}:${term.ti}`"
                        :data-rsql="tokenToRsql(term.t)"
                        :aria-label="`Move ${term.t.key} ${OP_SYMBOL[term.t.op] ?? term.t.op} ${term.t.value}`"
                        :aria-pressed="armedKey === `${term.ci}:${term.ti}`"
                        :title="`${term.t.key}. Drag, or focus and press Space to move with arrows. Shift-click the chip to select for grouping`"
                        @pointerdown.stop="gripDown($event, [{ ci: term.ci, ti: term.ti }])"
                        @keydown.stop="gripKey($event, [{ ci: term.ci, ti: term.ti }])"
                      >
                        <TorIcon
                          name="grip"
                          :size="12"
                        />
                      </button>
                      <button
                        class="tok field tor-hit"
                        :class="{ unknown: !offered.has(term.t.key), dragging: dragFromKey === `${term.ci}:${term.ti}`, sel: selected.has(`${term.ci}:${term.ti}`) }"
                        type="button"
                        :data-tok="`${term.ci}:${term.ti}`"
                        :aria-label="`Edit condition ${term.t.key} ${OP_SYMBOL[term.t.op] ?? term.t.op}`"
                        :aria-expanded="condAtKey === `${term.ci}:${term.ti}`"
                        aria-haspopup="dialog"
                        :title="offered.has(term.t.key) ? `${term.t.key}. Shift-click to select for grouping` : 'Not defined in project settings'"
                        @click.stop.exact="openCondition([{ ci: term.ci, ti: term.ti }], term.t.key)"
                        @click.shift.prevent.stop="toggleSelect(`${term.ci}:${term.ti}`)"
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
                          @click.stop="removeValue([{ ci: term.ci, ti: term.ti }], '')"
                        ><TorIcon
                          name="x"
                          :size="12"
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
                          v-if="valueEdit && valueEdit.addrKey === `${term.ci}:${term.ti}` && valueEdit.v === v"
                          class="tok-value-edit"
                          type="text"
                          :value="valueEdit.input"
                          :style="{ width: `${Math.max(5, (valueEdit?.input.length ?? 8) + 2)}ch` }"
                          :aria-label="`Edit value ${v}`"
                          data-testid="filter-value-edit"
                          spellcheck="false"
                          @input="editValueInput(($event.target as HTMLInputElement).value)"
                          @keydown.enter="onValueEditEnter"
                          @keydown.esc.stop="onValueEditEsc"
                          @blur="commitValueEdit"
                        >
                        <button
                          v-else
                          class="tok-editbtn tor-ring-inset tor-hit"
                          type="button"
                          :aria-label="`Edit value ${v} of ${term.t.key}`"
                          :title="closedVocab(term.t.key) ? `Pick ${term.t.key} values` : `Edit ${v}`"
                          @click.stop.exact="onValueClick([{ ci: term.ci, ti: term.ti }], v)"
                          @click.shift.prevent.stop="toggleSelect(`${term.ci}:${term.ti}`)"
                        >
                          <span class="tok-text">{{ v }}</span>
                        </button>
                        <button
                          class="tok-xbtn"
                          type="button"
                          :aria-label="`Remove value ${v} from ${term.t.key}`"
                          @click.stop="removeValue([{ ci: term.ci, ti: term.ti }], v)"
                        >
                          <TorIcon
                            name="x"
                            :size="12"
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
                          :size="12"
                        /></button>
                      </span>
                    </span>
                  </template>

                  <!-- the connector pill between items (toggles and/or); while a
               drag is live the zones replace the pills (the OR zone IS
               the chain-boundary drop) -->
                  <template v-if="i < items.items.length - 1 && !dragZone && !hiddenIds.has(item.id) && !(items.items[i + 1] && hiddenIds.has(items.items[i + 1]!.id))">
                    <button
                      class="tok conn tor-hit"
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
                  <!-- the drop zones behind item i: AFTER it (an AND move) and,
           at a chain boundary, the OR move (a new chain between them) -->
                  <template v-if="dragZone && !hiddenIds.has(item.id)">
                    <span
                      class="torf-dropzone"
                      :class="{ on: drag?.overKey === `${item.id}|after` }"
                      :data-drop="`${item.id}|after`"
                      aria-hidden="true"
                    />
                    <span
                      v-if="items.gaps[i] === 'or' && chainLastKey(item.firstTerm.ci)"
                      class="torf-dropzone orz"
                      :class="{ on: drag?.overKey === `${chainLastKey(item.firstTerm.ci)}|or` }"
                      :data-drop="`${chainLastKey(item.firstTerm.ci)}|or`"
                      aria-hidden="true"
                    />
                  </template>
                </template>

                <!-- the next-connector pill (how the next term attaches) -->
                <button
                  v-if="items.items.length && editing"
                  class="tok conn next tor-hit"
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
                  class="tok more tor-hit"
                  type="button"
                  :aria-label="`${hiddenCount} more conditions, show all`"
                  data-testid="filter-overflow"
                  @pointerdown.prevent="inputEl?.focus()"
                  @click.stop="inputEl?.focus()"
                >
                  +{{ hiddenCount }}
                </button>
              </div>

              <!-- the grouping toolbar (fix-filter-blocks): a multi-term
           selection wraps into one bracketed block. The button's title
           carries the resulting RSQL — the consequence is visible
           BEFORE it lands (the design's honesty law). -->
              <div
                v-if="editing && selected.size >= 2"
                class="torf-wrapbar"
                data-testid="filter-wrapbar"
              >
                <span class="torf-wrapcount">{{ selected.size }} selected</span>
                <button
                  class="named-btn tor-hit primary"
                  type="button"
                  :disabled="!wrapResult.edit"
                  :title="wrapResult.edit ? `Group to ${wrapResult.edit.rsql}` : wrapResult.why"
                  data-testid="filter-group-wrap"
                  @click.stop="applyWrap"
                >
                  Group
                </button>
                <button
                  class="named-btn tor-hit"
                  type="button"
                  @click.stop="clearSelection"
                >
                  Clear
                </button>
              </div>

              <!-- + opens the two-pane picker: a LEADING ADORNMENT of the field,
           not a tile in it (task 4 — "the + shares the field's edge"): no
           border, no fill, so the field's own edge is the + 's edge (the
           old boxed tile read as a step inside the input) -->
              <!-- THE POINTERDOWN GUARD (fix-phone-tier-report-and-picker-
                   defects, item 3: the +N overflow counter's own landed
                   class, above): the root's @focusin flips the bar into its
                   ABSOLUTE editing overlay. A pointer press on this verb
                   would focus it first (the browser's default action), the
                   overlay would re-render UNDER the cursor mid-click, and
                   the click would land on the bar (which focuses the input):
                   the picker never opened by pointer — 8 of 8 on the tip,
                   Enter and the typed road fine. Preventing the pointerdown
                   keeps the focus where it was: the bar stays unflipped
                   until the verb's own click opens the picker. The keyboard
                   path is untouched: a canceled pointerdown prevents the
                   focus move alone, and Enter's click still fires. -->
              <button
                class="tok add tor-hit"
                type="button"
                :aria-expanded="popKind === 'picker'"
                aria-haspopup="dialog"
                data-testid="filter-add"
                title="Add a filter condition"
                @pointerdown.prevent
                @click.stop="openPicker"
              >
                <TorIcon
                  name="plus"
                  :size="14"
                />
                <span class="tor-sr">Add filter condition</span>
              </button>

              <!-- the input lane: raw RSQL typing still works -->
              <div class="inputrow">
                <input
                  ref="inputEl"
                  v-model="input"
                  class="torf-input tor-ring-framed"
                  type="text"
                  :placeholder="editing ? 'Add field or saved filter...' : filter.trim() ? '' : (placeholder || `Filter ${noun}`)"
                  :aria-label="label || placeholder || `Filter ${noun}`"
                  spellcheck="false"
                  data-testid="filter-input"
                  @focus="textFocused = true"
                  @blur="textFocused = false"
                  @keydown="onInputKeydown"
                >
              </div>
            </div>
          </div><!-- /.torf-field -->

          <!-- actions: Save, Expand (§1.2) — OUTSIDE the field (task 4: the
           ring scopes to the input; the icons right-align beside it). Quiet
           ghost icons at rest (the hover tint only); .tor-hit gives each the
           coarse-pointer floor without visual height. THEY STAND ONLY WITH
           SOMETHING TO ACT ON (openspec simplify-filter-field, R7): no
           filter, no icon and no reserved room; the syntax help is the
           picker's foot verb -->
          <span
            v-if="filter.trim()"
            class="torf-actions"
          >
            <button
              class="torf-action tor-hit"
              type="button"
              title="Save this query as a named filter"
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
              class="torf-action tor-hit"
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
          </span>
        </div>

        <!-- the drag preview (fix-filter-blocks): the RSQL the drop would
         produce, live under the bar — a bracket move's consequence is
         visible BEFORE it lands -->
        <p
          v-if="dragPreview"
          class="torf-dragprev tor-mono"
          data-testid="filter-drag-preview"
          aria-hidden="true"
        >
          {{ dragPreview }}
        </p>

        <!-- the move announcements (WCAG 2.5.7): every block move names
         the term and its landing position -->
        <span
          class="tor-sr"
          aria-live="polite"
          data-testid="filter-move-live"
        >{{ moveLive }}</span>

        <!-- the error line: what happened + what to do (§7). A REFUSED
         FILTER (openspec simplify-filter-field, R6) reads the lists' words
         and carries their two verbs; it stands in the flow. The verbs' press
         does not move focus: the line is inside the field's root, so a press
         that focused a verb would grow the field and drop the line before
         the button is up -->
        <p
          v-if="error"
          class="torf-errorline"
          data-testid="filter-error"
        >
          <TorIcon
            name="alert"
            :size="12"
          />
          <template v-if="refusal !== null">
            <span class="torf-errortext">{{ FILTER_REFUSED_TITLE }}. {{ refusal }}</span>
            <span class="torf-errorverbs">
              <button
                class="tor-verb"
                type="button"
                @pointerdown.prevent
                @click="editRefused"
              >
                Edit filter
              </button>
              <button
                class="tor-verb"
                type="button"
                @pointerdown.prevent
                @click="clearRefused"
              >
                Clear filter
              </button>
            </span>
          </template>
          <template v-else>
            {{ error }}
          </template>
        </p>

        <component
          :is="panels"
          v-if="panels"
        />

        <!-- the expand dialog (§2.3): a DRAFT, never auto-applied (S6b:
         TorDialog — the stack owns Esc, focus and the mask tap; the inline
         panels inside carry NO Escape handler of their own, struck with the
         eleven (openspec fix-house-picker-models-2, design 3: their
         `@keydown.esc` closed the save form and collapsed the rename form
         under an IME's Escape, which the stack leaves to the IME): a real
         Escape is the stack's, closing the dialog or, DIRTY, asking.
         THE DIRTY CONTRACT (design 3b): the dialog holds unsaved input and
         declares it: the draft drifted from the applied filter (NORMALIZED,
         as `namedDrifted` reads), or a nested panel's typed value (the save
         form's name, the named card's rename or edited expression), under a
         label naming what is lost. A dirty dialog's first Escape shows the
         inline ask and closes nothing; the footer's Cancel is the host's own
         discard and asks nothing; a clean dialog closes as before. -->
        <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: transient rides the tag line -->
        <TorDialog transient :open="dialogOpen" :title="`Filter ${noun}`" :width="640" :dirty="dialogDirty" dirty-label="Discard the unsaved filter changes?" data-testid="filter-dialog" @update:open="(v: boolean) => (dialogOpen = v)" @close="landAfterDialog">
          <div
            class="torf-dialog-body"
            @keydown.ctrl.enter.prevent="applyDialog"
            @keydown.meta.enter.prevent="applyDialog"
          >
            <TorFilter
              ref="dialogBar"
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
              <label class="torf-expert-toggle tor-hit">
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
          </div>
          <template #footer>
            <button
              class="named-btn tor-hit"
              type="button"
              @click="helpOpen = true"
            >
              Help
            </button>
            <!-- the order semantics, in the dialog where the full query is
             edited (fix-report-defects-ux task 8): one honest line —
             the reader never has to open Help to learn why a;b,c
             filters the way it does -->
            <span class="torf-dialog-order">AND (;) binds tighter than OR (,); parentheses group</span>
            <button
              class="named-btn tor-hit"
              type="button"
              data-testid="filter-dialog-cancel"
              @click="dialogOpen = false"
            >
              Cancel
            </button>
            <button
              class="named-btn tor-hit primary"
              type="button"
              data-testid="filter-dialog-apply"
              @click="applyDialog"
            >
              Apply
            </button>
          </template>
        </TorDialog>

        <FilterHelpDialog
          :open="helpOpen"
          @update:open="(v: boolean) => (helpOpen = v)"
        />
      </div>
    </template>

    <template #panels>
      <!-- the two-pane picker popover (IN FLOW when nested in a
         dialog — fix 4: contained by the dialog body, never over the
         footer) -->
      <div
        v-if="popKind === 'picker'"
        ref="contentEl"
        class="torf-pop"
        :class="{ inline: pickersInline }"
        data-testid="filter-popover"
        @keydown="onPanelKeydown"
      >
        <TorFilterPicker
          :groups="groups"
          :saved-filters="savedList"
          :values-for="valuesFor"
          :closed-vocab="closedVocab"
          :scalar-allowed="scalarAllowed"
          :help="!embedded"
          @apply="pickerApply"
          @apply-saved="pickerApplySaved"
          @help="openHelp"
        />
      </div>

      <!-- the condition popover (a field chip's value step) -->
      <div
        v-else-if="popKind === 'cond' && condWork"
        ref="contentEl"
        class="torf-pop cond"
        :class="{ inline: pickersInline }"
        data-testid="filter-popover"
        @keydown="onPanelKeydown"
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
          removable
          @set-op="(o) => { condWork!.op = o; commitCond() }"
          @toggle="condToggle"
          @no-value="(on) => { condWork!.noValue = on; if (on) condWork!.values = []; commitCond() }"
          @add-free="(v) => condToggle(v, true)"
          @remove="removeCondition"
          @back="closePopovers(); inputEl?.focus()"
        />
      </div>

      <!-- the save popover (§3.4) -->
      <div
        v-else-if="popKind === 'save'"
        ref="contentEl"
        class="torf-pop save"
        :class="{ inline: pickersInline }"
        data-testid="filter-save-popover"
        @keydown="onPanelKeydown"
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
          @keydown.enter="onSaveEnter"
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
              class="pop-segbtn tor-hit"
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
            data-testid="filter-save-folder"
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
        <label class="pop-check tor-hit">
          <input
            v-model="saveQuick"
            type="checkbox"
            class="checkbox"
          >
          <span>Show as quick filter</span>
        </label>
        <button
          class="pop-primary tor-hit"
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
        ref="contentEl"
        class="torf-pop named"
        :class="{ inline: pickersInline }"
        tabindex="-1"
        data-testid="filter-named-card"
        @keydown="onPanelKeydown"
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
            class="named-btn tor-hit"
            type="button"
            data-testid="filter-named-edit"
            @click="namedEditingExpr = true"
          >
            Edit expression
          </button>
          <div class="named-row">
            <button
              class="named-btn tor-hit"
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
              @keydown.enter="onRenameEnter"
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
                class="pop-segbtn tor-hit"
                :class="{ on: (namedCard.scope ?? 'project') === opt.value }"
                :disabled="opt.disabled"
                :title="opt.disabled ? opt.reason : undefined"
                @click="setScope(opt.value)"
              >{{ opt.value }}</button>
            </span>
          </div>
          <label class="pop-check tor-hit">
            <input
              type="checkbox"
              class="checkbox"
              :checked="namedCard.favorite"
              @change="toggleFavorite()"
            >
            <span>Show as quick filter</span>
          </label>
          <button
            class="named-btn tor-hit danger"
            type="button"
            data-testid="filter-named-remove"
            @click="removeNamed(items.items.find((i) => i.seg.named?.id === namedCard!.id)?.seg ?? { terms: [] })"
          >
            Remove from query
          </button>
        </template>

        <template v-else>
          <TorFilter
            ref="exprBar"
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
              class="named-btn tor-hit primary"
              type="button"
              data-testid="filter-named-update"
              @click="updateNamedExpr"
            >
              Update "{{ namedCard.name }}"
            </button>
            <button
              class="named-btn tor-hit"
              type="button"
              data-testid="filter-named-save-new"
              @click="saveNamedAsNew"
            >
              Save as new...
            </button>
            <button
              class="named-btn tor-hit"
              type="button"
              @click="namedDraft = namedCard.filter"
            >
              Revert
            </button>
          </div>
        </template>
      </div>
    </template>
  </TorFilterHost>
</template>

<style scoped>
/* ── the one-height law (§1.3): every bar child exactly 24, the bar 32 ──
 * Heights are DECLARED (box-sizing border-box), sizes set AFTER the
 * font:inherit reset — the and/or drift cannot return. */
.torf-bar > *,
.torf-tokens > *,
.tok-term > * {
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
/* THE ONE ROW (fix-mobile-report-regressions task 4): the field and its
 * action icons. The field is the RING OWNER — the editing overlay
 * (.torf-bar.editing, absolute) anchors to it, so a focused input lights
 * up the field alone; the actions stand beside it, outside any ring. */
.torf-linerow {
  display: flex;
  align-items: center;
  gap: var(--tor-filter-gap);
}
.torf-field {
  position: relative;
  flex: 1;
  min-width: 0;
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
/* FOCUS COSTS NO HEIGHT (openspec simplify-filter-field, R2): while the bar
 * wraps, the lane has no box of its own, so the conditions share the last
 * line with + and the input, and an empty lane takes no line at all.
 * A CONDITION'S PARTS STAY TOGETHER (openspec fix-touch-floors-rest, lot 3):
 * its grip, its name and its values are siblings (never nested interactive
 * content) inside one wrapper (`.tok-term`), and a wrapping line could part
 * them: a grip at the end of one line, its condition under it. The wrapper
 * is nothing to a fine pointer either (display: contents: the parts are the
 * lane's items, as today); under a coarse pointer, in a block field, where
 * the grips are drawn and lines wrap, it is the one item that wraps (below) */
.torf-bar.editing .torf-tokens,
.torf-bar.block .torf-tokens,
.tok-term {
  display: contents;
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
  animation: tor-fade-in var(--tor-motion-fast) var(--tor-ease-out);
}
/* under a refusal line the edited field is in the flow too: grown over the
 * line it would cover the reason just when the reader needs it (R6) */
.torf.refused .torf-bar.editing {
  position: static;
}
.torf-bar.editing .inputrow {
  position: sticky;
  bottom: 0;
  background: inherit;
  /* the row paints one gap above itself, over chips scrolled under it, and
   * takes one token of the line whether it shares that line or stands alone
   * (a negative margin below it let a lone row ride up over the chips) */
  height: calc(var(--tor-filter-token-h) + var(--tor-filter-gap));
  margin-top: calc(var(--tor-filter-gap) * -1);
  padding-top: var(--tor-filter-gap);
}
/* the block layout (§2.4): in-flow wrap, 5 lines then scroll */
.torf-bar.block {
  position: static;
  flex-wrap: wrap;
  max-height: calc(var(--tor-control-h) + 4 * var(--tor-filter-line));
  overflow-y: auto;
}
.torf-bar.block.focused {
  border-color: var(--color-focus-ring);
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
  color: var(--color-text-secondary);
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
  color: var(--color-text-secondary);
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
  animation: tor-fade-in var(--tor-motion-fast) var(--tor-ease-out);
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
/* the + add button: a borderless LEADING ADORNMENT of the field (task 4,
 * "the + shares the field's edge") — the old bordered control-bg tile
 * read as a box inside the input with a stepped edge; the field's own
 * edge is the + 's edge now. Hover is the control tint, the global ring
 * is the keyboard indicator. */
.tok.add {
  width: var(--tor-filter-token-h);
  justify-content: center;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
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
}
.tok-xbtn:hover {
  opacity: 1;
  background: var(--color-control-bg-hover);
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
.torf-input::placeholder {
  color: var(--color-text-muted);
}
.torf-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
}
/* the one-height law reaches the actions OUTSIDE the bar (they left the
 * `.torf-bar > *` rule with the restructure): declared here */
.torf-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: var(--tor-filter-token-h);
  height: var(--tor-filter-token-h);
  box-sizing: border-box;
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
/* THE FLOOR (fix-journey-preexisting-reds, D-B; STYLEGUIDE "A11y floors",
 * TorToolbarMore.vue's shape for the same rule): the + and the
 * actions are icon-only, and .tor-hit's band reaches up and down only —
 * never sideways into an adjacent inline target — so on a coarse pointer
 * they hit 24 wide. An icon-only trigger stands 44 WIDE under a coarse
 * pointer with its height kept: the box takes the width. A fine pointer
 * is untouched (the rule sits under the media). With a filter applied the
 * + and the two actions cost the input lane their widths; without one
 * only the + stands (openspec simplify-filter-field, R7). */
@media (pointer: coarse) {
  .tok.add,
  .torf-action {
    min-width: 44px;
  }
}

/* ── A CONDITION UNDER A FINGER (openspec fix-touch-floors-rest, R6 and
 * R7; the owner's ruling Q1) ────────────────────────────────────────────
 * The name and each value are the targets: each wears the band (tor-hit,
 * base.css), a value's button fills its chip, and the crosses inside a
 * condition's chips and a named filter's are NOT drawn (the card's Remove
 * condition takes the condition out; a single value is unticked there, as
 * today; removing takes two taps). An unparsed condition has no card and a
 * group none either: their crosses stay, 44 wide by their box, and so does
 * Ungroup. The grips are not drawn in the bar (its lane is one line at rest
 * and its overlay a finger cannot hold): in the dialog and the other block
 * fields they are drawn without a hover, 44 wide, with touch-action: none
 * (without it the browser takes a finger's drag for a scroll and cancels it
 * after one move). A group's block puts its verbs on a first line and its
 * conditions under them. The lane (TorFilterLane) keeps its own copy of the
 * token vocabulary, these rules with it.
 *
 * THE ROOM (R7): a field WITH conditions stands 7 px above the resting
 * field and 7 below, so its first line does not move; its lines stand 20 px
 * apart (a chip's band reaches 10 each way): 46 at one line, 134 at three,
 * and no scroll at three in the bar layout. An EMPTY field has nothing to
 * scroll: it keeps the resting 32, at rest and focused. A fine pointer sees
 * none of this. */
@media (pointer: coarse) {
  /* the +N pill's band: the resting lane clips at 44 instead of 24 and
   * gives the layout back its 24 (the bar stays 32) */
  .torf-bar:not(.editing):not(.block) .torf-tokens {
    height: 44px;
    margin-block: -10px;
  }
  /* the crosses that are not drawn */
  .tok.value > .tok-xbtn,
  .tok.named .tok-x {
    display: none;
  }
  .tok.named {
    padding-inline: 6px;
  }
  .tok.value.emptyword {
    padding-right: 8px;
  }
  /* a value's button fills its chip */
  .tok.value:has(> .tok-editbtn) {
    padding: 0;
  }
  .tok.value > .tok-editbtn {
    height: 22px;
    padding: 0 8px;
  }
  /* the crosses that stay: 44 wide by their box (the band gives the height) */
  .tok.raw > .tok-xbtn,
  .tok.grp > .tok-xbtn {
    min-width: 44px;
  }
  /* the grips: never in the bar, always in a block field */
  .torf-bar:not(.block) .tok-grip {
    display: none;
  }
  .torf-bar.block .tok-grip {
    min-width: 44px;
    opacity: 1;
    touch-action: none;
  }
  /* the room */
  .torf-bar.editing,
  .torf-bar.block {
    --torf-room: 7px;
    padding-block: calc(var(--tor-filter-pad-y) + var(--torf-room));
    row-gap: 20px;
    min-height: calc(var(--tor-control-h) + 2 * var(--torf-room));
  }
  .torf-bar.editing {
    top: calc(var(--torf-room) * -1);
    /* three lines: one field's height and two lines of 44 */
    max-height: calc(var(--tor-control-h) + 2 * var(--torf-room) + 2 * 44px);
  }
  .torf-bar.block {
    /* the block layout's five lines */
    max-height: calc(var(--tor-control-h) + 2 * var(--torf-room) + 4 * 44px);
  }
  /* a group's block is the dialog's shape and brings its own box: a field with
   * a group in it takes six lines and a field's height (its verbs a line, its
   * padding and border a box), and the bar's overlay no longer covers the
   * group's conditions with its input row (the lane's decision where the spec
   * is silent: three conditions stand 134, a group stands taller) */
  .torf-bar:is(.editing, .block):has(.tok.grp) {
    max-height: calc(2 * var(--tor-control-h) + 2 * var(--torf-room) + 5 * 44px);
  }
  /* an empty field keeps the resting 32: it has nothing to scroll, so it
   * does not clip (the + and the input's bands pass through its box) */
  .torf-bar:is(.editing, .block):not(.active) {
    padding-block: var(--tor-filter-pad-y);
    min-height: var(--tor-control-h);
    overflow: visible;
  }
  .torf-bar.editing:not(.active) {
    top: 0;
  }
  /* nothing lies under the empty field's input row, and the field no longer
   * clips: without its pull the row stays inside the border (pulled, its
   * ground painted the top border out) */
  .torf-bar.editing:not(.active) .inputrow {
    height: var(--tor-filter-token-h);
    margin-top: 0;
    padding-top: 0;
  }
  /* a condition wraps whole in a block field, where its grip is drawn and
   * must stay on its name's line (in the bar's overlay the grip is not drawn
   * and the parts wrap as they do today: three conditions keep three lines) */
  .torf-bar.block .tok-term {
    display: inline-flex;
    flex: 0 1 auto;
    flex-wrap: wrap;
    align-items: center;
    column-gap: var(--tor-filter-gap);
    row-gap: 20px;
    height: auto;
    min-width: 0;
    max-width: 100%;
  }
  /* a group's block: its verbs on a first line, its conditions under them
   * (the closing bracket keeps a place at the right of the conditions). Its
   * lane keeps the line's whole width: inline, the verbs (44 wide under a
   * finger) squeezed it to a word a line */
  .torf-bar:is(.editing, .block) .tok.grp {
    flex-wrap: wrap;
    max-width: 100%;
    height: auto;
    padding-block: 10px;
    row-gap: 20px;
  }
  .torf-bar:is(.editing, .block) .tok.grp > .torf-lane {
    flex: 1 1 calc(100% - 24px);
  }
  /* the card's forms: a line of two bands stands 52, and the commit verb
   * keeps 8 px of the checkbox's band */
  .torf-pop.save .pop-row {
    min-height: 52px;
  }
  .pop-primary {
    margin-block: 8px;
  }
  /* the text search's clear stands 44 wide, its height kept and its glyph
   * where it stood: the 10 px each side lie outside the layout (grown into
   * the field, it drew the glyph over the compare bar's `/` hint) */
  .torf-clear {
    min-width: 44px;
    margin-inline: -10px;
  }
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
/* A REFUSED FILTER's line stands in the flow, under the field: it covers
 * neither the quick row nor the counts (openspec simplify-filter-field, R6) */
.torf.refused .torf-errorline {
  position: static;
  flex-wrap: wrap;
  column-gap: var(--tor-space-3);
  margin: 2px var(--tor-filter-pad-x) 0;
}
.torf-errortext {
  flex: 1 1 200px;
  min-width: 0;
  overflow-wrap: anywhere;
}
.torf-errorverbs {
  display: inline-flex;
  gap: var(--tor-space-3);
}
/* the fine-pointer floor (STYLEGUIDE "A11y floors"); 44 by touch below */
.torf-errorverbs > button {
  min-height: 24px;
}
@media (pointer: coarse) {
  .torf-errorverbs > button {
    min-height: 44px;
  }
}

/* ── popovers ────────────────────────────────────────────────────────
 * The card is the popover ENGINE's panel (.tor-pop: surface, border,
 * radius, padding, the overlay shadow, the enter and exit motion; it
 * escapes the tab pane's clip through its layer); this wrapper keeps the
 * content's own width and layout. One ruled move from the hand-rolled
 * card (DESIGN §3.6): the overlay shadow (it floats above the page now);
 * the 6px gap stays, the engine's own (Naive's --n-space). The narrow law
 * stays: the card never passes the viewport (the engine's padding and
 * border come off the wrapper's room). */
.torf-pop {
  max-width: calc(100vw - 48px - 2 * (var(--tor-space-3) + 1px));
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
  letter-spacing: var(--tor-tracking-caps);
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

/* ── the inline popover variant (fix 4): nested in a dialog, every
 * panel renders IN FLOW (the picker, the value step, the save form and
 * the named card) — the dialog body scrolls, the footer is pushed
 * down, never covered or clipped ── */
.torf-pop.inline {
  margin-top: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  max-width: none;
}
.torf-pop.inline .tfp {
  width: 100%;
  max-width: none;
}

/* the expand dialog's BODY (S6b: TorDialog owns the surface, the
 * header and the footer bar; these are the dialog's inner layout) */
.torf-dialog-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.torf-dialog-order {
  flex: 1 1 auto;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* ── the inline popover variant (fix 4): nested in a dialog, every
 * panel renders IN FLOW (the picker, the value step, the save form and
 * the named card) — the dialog body scrolls, the footer is pushed
 * down, never covered or clipped ── */
.torf-pop.inline {
  margin-top: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  max-width: none;
}
.torf-pop.inline .tfp {
  width: 100%;
  max-width: none;
}

/* the expand dialog (S6b): TorDialog owns the surface, header and
 * footer bar — only the inner lane/expert styles remain */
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

/* ── bracket blocks + block moves (fix-filter-blocks) ───────────── */
/* the full group block: the bracket chrome + the recursive inner
 * lane. The one-height law caps the RESTING bar's chips; the block
 * escapes it exactly like the wrapping lane does (editing/block). */
.torf-tokens > .tok.grp {
  height: auto;
  min-height: var(--tor-filter-token-h);
  align-self: stretch;
}
.tok.grp {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  animation: tor-fade-in var(--tor-motion-fast) var(--tor-ease-out);
}
.grp-bracket {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.grp-act {
  color: var(--color-text-muted);
}
.grp-act:hover {
  color: var(--color-text-primary);
}
/* the compact group chip (the resting one-line bar): ONE item, the
 * +N overflow counts it once */
.tok.grpcompact {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  font-family: var(--tor-font-mono);
  padding: 0 6px;
  cursor: pointer;
}
.tok.grpcompact:hover {
  border-color: var(--color-border-strong);
  color: var(--color-text-primary);
}
/* the drag handles: visible on hover/focus-within their token, always
 * in the a11y tree (opacity only) */
.tok-grip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: grab;
  padding: 0;
  font: inherit;
  opacity: 0;
}
.tok:hover .tok-grip,
.tok-grip:focus-visible,
.tok-grip:hover {
  opacity: 1;
}
.tok-grip[aria-pressed='true'] {
  opacity: 1;
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* selection + drag ghost states (the ghost keeps its slot) */
.tok.sel,
.tok.value.sel {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.tok.dragging {
  opacity: 0.4;
}
/* drop zones: thin carets between terms; the OR zone (the chain
 * boundary) is pill-wide; the active zone carries the focus hue */
.torf-dropzone {
  width: 6px;
  min-width: 6px;
  align-self: stretch;
  border-radius: 0;
  background: var(--color-border-subtle);
  /* S6b (L10/L11): the caret's growth is LAYOUT during a drag — it
   * snaps 1:1 with the pointer (§6.3's splitter law); only the
   * highlight color animates, on the token duration */
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.torf-dropzone.orz {
  width: 18px;
  min-width: 18px;
}
.torf-dropzone.on {
  width: 10px;
  background: var(--color-focus-ring);
}
/* the grouping toolbar */
.torf-wrapbar {
  flex: 1 1 100%;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: auto;
}
.torf-wrapcount {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  font-variant-numeric: tabular-nums;
}
/* the drag preview: one quiet mono line under the bar */
.torf-dragprev {
  position: absolute;
  top: calc(100% + 2px);
  inset-inline: var(--tor-filter-pad-x);
  z-index: 39;
  margin: 0;
  padding: 2px var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  max-width: calc(100% - 2 * var(--tor-filter-pad-x));
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (prefers-reduced-motion: reduce) {
  .torf-bar.editing,
  .tok.named,
  .tok.grp,
  .torf-dropzone {
    animation: none;
    transition: none;
  }
}
</style>
